package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/moneyout"
	"github.com/israel-duff/taskiem/engine/wd"
)

// The money guard (security audit, findings PAY-1, AUTHZ-2, ENG-2): the
// rules for who may pay lived in the payment routes, and the engine had
// none, so a workflow with a paying step paid for whoever could publish
// or start it. The worker now holds every step that sends money out
// (engine/moneyout) to one rule, here, before the step's intent is
// recorded and anything is sent. The step is sent only when
//
//	(a) the run is of a version Taskiem itself wrote for the business (a
//	    managed workflow, managed_workflow_versions: Pay one person and
//	    the like, whose own steps hold the payment to a confirmed one), or
//	(b) the step sits behind an approval of this run that was approved,
//	    whose approvers were shown what the step sends (the amount and
//	    where it goes), and that an owner, or someone who may pay
//	    (money.pay) that much in one payment, approved with a passkey.
//
// Taskiem's own wallet (a platform connection) is paid from under (a)
// only. However the run was started (the API, a key, a chat, a schedule,
// a webhook, another workflow), the rule is the same, and what is not
// known to be safe is refused.

// managedRun reports whether version of wf is one Taskiem wrote for the
// business: recorded when it was written, with the digest it still has.
func managedRun(ctx context.Context, tx pgx.Tx, wf uuid.UUID, version int) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM managed_workflow_versions m JOIN workflow_versions wv ON wv.workflow_id = m.workflow_id AND wv.version = m.version
		WHERE m.workflow_id = $1 AND m.version = $2 AND wv.digest = m.digest)`, wf, version).Scan(&ok)
	return ok, err
}

// passkeyManaged are the templates of the workflows Taskiem keeps whose
// payment is approved by a person on the approvals screens, with no
// confirmation of its own before it (paying a linked supplier's bill,
// finding PAY-4): their approval is voted with a passkey. The others
// (Pay one person, Buy a bill) are approved by the payment's own confirm,
// which asks for the payer's proof itself.
var passkeyManaged = []string{"pay-linked-bill"}

// managedAsksPasskey reports whether version of a managed workflow was
// made from a template of passkeyManaged.
func managedAsksPasskey(ctx context.Context, tx pgx.Tx, wf uuid.UUID, version int) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM workflow_versions WHERE workflow_id = $1 AND version = $2 AND template_id = ANY($3))`,
		wf, version, passkeyManaged).Scan(&ok)
	return ok, err
}

// MoneyScope reads what the rule for steps that reach outside
// (moneyout.Classify) needs of a business: the connectors its owner marked
// as moving no money, and its allow-list of outside hosts in env (every
// environment's when env is "", for a version not yet deployed anywhere).
func MoneyScope(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env string) (moneyout.Scope, error) {
	sc := moneyout.Scope{NoMoney: map[string]string{}, EgressKnown: true}
	rows, err := tx.Query(ctx, `SELECT connector, digest FROM connector_no_money WHERE tenant_id = $1`, tenant)
	if err != nil {
		return sc, err
	}
	var id, digest string
	if _, err := pgx.ForEachRow(rows, []any{&id, &digest}, func() error {
		sc.NoMoney[id] = digest
		return nil
	}); err != nil {
		return sc, err
	}
	hosts, err := tx.Query(ctx, `SELECT DISTINCT host FROM egress_rules WHERE tenant_id = $1 AND ($2 = '' OR environment = $2) ORDER BY host`, tenant, env)
	if err != nil {
		return sc, err
	}
	sc.Egress, err = pgx.CollectRows(hosts, pgx.RowTo[string])
	return sc, err
}

// sentNow is what the run knows of the step p is about to send, for the
// rule: the connector version the run holds and its action, or an http
// step's address as decide worked it out. An address read from a secret
// is not known until it is sent (doHTTP looks again).
func sentNow(p *plan) *moneyout.Sent {
	if p.conn != nil {
		return &moneyout.Sent{Manifest: p.conn.Manifest, Action: p.action}
	}
	if p.stepType != "http" {
		return nil
	}
	in, _ := p.sched.Input.(map[string]any)
	url, _ := in["url"].(string)
	return &moneyout.Sent{URL: url, URLHidden: slices.Contains(secretPlaces(p), "/url")}
}

// moneyGuard is why the step p is about to send may not be sent, or "".
// It sets p.tier, and p.held when the refusal waits on an address the run
// does not know yet.
func (w *Worker) moneyGuard(ctx context.Context, tx pgx.Tx, p *plan, def *wd.Definition, wf uuid.UUID, version int) (string, error) {
	if p.step == nil && p.conn == nil {
		return "", nil
	}
	// What the business said and set is read only for the steps the rule
	// asks it of: a connector Taskiem did not ship, a container.
	var sc moneyout.Scope
	if p.stepType == "container" || p.conn != nil && !connector.BuiltIn(p.conn.Manifest.ID) {
		var err error
		if sc, err = MoneyScope(ctx, tx, p.c.tenant, p.env); err != nil {
			return "", err
		}
	}
	st := p.step
	if st == nil {
		st = &wd.Step{Type: "connector"}
	}
	sent := sentNow(p)
	p.tier = moneyout.Classify(st, moneyout.In(emptyLookup{}, sc), sent)
	if p.tier == moneyout.None {
		return "", nil
	}
	// A workflow Taskiem keeps is as Taskiem wrote it.
	managed, err := managedRun(ctx, tx, wf, version)
	if err != nil || managed {
		p.cleared = managed
		return "", err
	}
	if p.tier != moneyout.Money {
		return "", nil
	}
	why, err := w.unapproved(ctx, tx, p, def)
	if err != nil {
		return "", err
	}
	if why == "" {
		p.cleared = true
		return "", nil
	}
	if sent != nil && sent.URLHidden {
		// Whether the address is a payment provider's is known only once
		// its secret is read: the refusal waits for that (doHTTP).
		p.held = why
		return "", nil
	}
	return why, nil
}

// unapproved is why a step that sends money out was not approved to, or "".
func (w *Worker) unapproved(ctx context.Context, tx pgx.Tx, p *plan, def *wd.Definition) (string, error) {
	if p.conn != nil {
		var platform bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM connections WHERE environment = $1 AND connector = $2 AND status = 'active'
			AND ($3 = '' OR name = $3) AND platform IS NOT NULL)`, p.env, p.conn.Manifest.ID, p.sched.Connection).Scan(&platform); err != nil {
			return "", err
		}
		if platform {
			return "This step pays from your Taskiem wallet, and only Taskiem's own workflows do that (Pay, Bills, Withdraw): nothing was sent.", nil
		}
	}
	what := "This step sends money out"
	if p.conn == nil {
		what = "This step sends one of your keys to a payment provider, which can be a payment,"
	} else if !moneyout.Action(p.conn.Manifest, p.action) {
		what = "This step writes through a connector Taskiem did not make, which can be a payment,"
	}
	facts := w.moneyFacts(p)
	prefix, id := history.SplitInstance(p.c.step)
	behind := moneyout.Behind(def, id)
	if len(behind) == 0 {
		return what + " and no approval comes before it: a payment needs an approval, with a passkey, by the owner or someone who may pay that much. Nothing was sent.", nil
	}
	why := ""
	for _, approval := range behind {
		ok, reason, err := w.approvedToPay(ctx, tx, p, prefix, approval, facts)
		if err != nil {
			return "", err
		}
		if ok {
			return "", nil
		}
		if why == "" {
			why = reason
		}
	}
	return why + " Nothing was sent.", nil
}

// emptyLookup finds no connector: the worker hands the rule the version
// the run holds (moneyout.Sent) instead of looking one up.
type emptyLookup struct{}

func (emptyLookup) Get(string) (*connector.Connector, bool) { return nil, false }
func (emptyLookup) List() []*connector.Connector            { return nil }
func (emptyLookup) Pins() map[string]string                 { return nil }

// moneyFacts are what the step sends: its capability's input when it
// stands for one, else the action's own input. For an http step, its
// request, less the places that read a secret: no approver is shown a key.
func (w *Worker) moneyFacts(p *plan) moneyout.Facts {
	if p.sched.Capability != nil && p.step != nil && p.step.Capability != nil {
		resolved, _ := p.sched.Capability.Input.(map[string]any)
		return moneyout.FactsOf(p.sched.Capability.Uses, p.step.Capability.Input, resolved)
	}
	resolved, _ := p.sched.Input.(map[string]any)
	var authored map[string]any
	if p.step != nil {
		authored = p.step.Input
		switch {
		case strings.HasPrefix(p.c.step, history.CompensationPrefix) && p.step.Compensate != nil:
			authored = p.step.Compensate.Input
		case p.stepType == "http" && p.step.HTTP != nil:
			authored = moneyout.HTTPAuthored(p.step.HTTP)
			var sent any = maps.Clone(resolved)
			for _, at := range secretPlaces(p) {
				if v, err := expr.SetAt(sent, at, nil); err == nil {
					sent = v
				}
			}
			resolved, _ = sent.(map[string]any)
			// How it is sent is not what is sent.
			delete(resolved, "class")
		}
	}
	return moneyout.FactsOf("", authored, resolved)
}

// approvedToPay reports whether approval step (in the paying step's own
// scope, or one around it) allows the payment: approved in this run, its
// subject showing what is sent, and approved with a passkey by an owner
// or someone who may pay the amount.
func (w *Worker) approvedToPay(ctx context.Context, tx pgx.Tx, p *plan, prefix, approval string, facts moneyout.Facts) (bool, string, error) {
	// The approval's instance: in the paying step's scope or an enclosing one.
	candidates := []string{approval}
	for i := 0; i < len(prefix); i++ {
		if prefix[i] == '.' {
			candidates = append(candidates, prefix[:i+1]+approval)
		}
	}
	var inst, status string
	rows, err := tx.Query(ctx, `SELECT step_id, status FROM approvals WHERE run_id = $1 AND step_id = ANY ($2) ORDER BY length(step_id) DESC LIMIT 1`, p.c.run, candidates)
	if err != nil {
		return false, "", err
	}
	for rows.Next() {
		if err := rows.Scan(&inst, &status); err != nil {
			rows.Close()
			return false, "", err
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, "", err
	}
	if status != "approved" {
		return false, "This step sends money out and the approval before it was not given.", nil
	}
	// What the approvers were shown, opened as the step's own input is.
	raw, err := stepHistory(ctx, tx, p.c.run, inst)
	if err != nil {
		return false, "", err
	}
	hist, _, err := w.Store.openHistoryInto(ctx, tx, p.c.tenant, raw, p.taint)
	if err != nil {
		return false, "", err
	}
	var subject map[string]any
	for _, e := range hist {
		if e.Type == history.ApprovalRequested && e.StepID == inst {
			var req history.ApprovalRequestedPayload
			if err := json.Unmarshal(e.Payload, &req); err != nil {
				return false, "", err
			}
			subject = req.Subject
		}
	}
	if field := moneyout.Shown(subject, facts); field != "" {
		return false, fmt.Sprintf("This step sends money out, and the approval before it did not show its approver what is sent (%s): an approval shows the amount and where the money goes.", field), nil
	}
	voters, err := tx.Query(ctx, `SELECT user_id FROM approval_decisions WHERE run_id = $1 AND step_id = $2 AND decision = 'approved' AND step_up = $3`, p.c.run, inst, StepUpPasskey)
	if err != nil {
		return false, "", err
	}
	people, err := pgx.CollectRows(voters, pgx.RowTo[uuid.UUID])
	if err != nil {
		return false, "", err
	}
	if len(people) == 0 {
		return false, "This step sends money out, and the approval before it was not given with a passkey.", nil
	}
	for _, person := range people {
		ok, err := MayPay(ctx, tx, p.c.tenant, person, facts.Kobo, facts.Known)
		if err != nil {
			return false, "", err
		}
		if ok {
			return true, "", nil
		}
	}
	return false, "This step sends money out, and nobody who approved it may pay that much: the owner, or someone who may pay within their limit, approves a payment.", nil
}

// MayPay reports whether a member may pay kobo in one payment: an owner
// any amount; anyone else when a role of theirs holds money.pay and
// their roles' limit for one payment (pay_limits) covers it. An amount
// Taskiem cannot read (known false) is an owner's alone.
func MayPay(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, kobo int64, known bool) (bool, error) {
	rows, err := tx.Query(ctx, `SELECT role FROM memberships WHERE tenant_id = $1 AND user_id = $2`, tenant, user)
	if err != nil {
		return false, err
	}
	roles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return false, err
	}
	if slices.Contains(roles, "owner") {
		return true, nil
	}
	if !known || len(roles) == 0 {
		return false, nil
	}
	holds := slices.ContainsFunc(roles, func(r string) bool { return slices.Contains(access.Roles[r], access.MoneyPay) })
	if !holds {
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM roles WHERE tenant_id = $1 AND name = ANY ($2) AND $3 = ANY (permissions))`,
			tenant, roles, access.MoneyPay).Scan(&holds); err != nil {
			return false, err
		}
	}
	if !holds {
		return false, nil
	}
	var one int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(max(one_kobo), 0) FROM pay_limits WHERE tenant_id = $1 AND role = ANY ($2)`, tenant, roles).Scan(&one); err != nil {
		return false, err
	}
	return kobo <= one, nil
}

// gatesMoney reports whether approval step id of def stands before a step
// that sends money out: an approval the money guard will look to. Its
// votes then need a passkey, whatever its policy asks (applyEffects).
func gatesMoney(def *wd.Definition, reg connector.Lookup, id string) bool {
	steps := moneyout.Steps(def, reg)
	// A request whose address only the run knows may turn out to pay: an
	// approval before it is voted as one a payment waits behind.
	def.Walk(func(st *wd.Step) {
		if moneyout.Unsettled(st) {
			steps = append(steps, st.ID)
		}
	})
	return slices.ContainsFunc(steps, func(step string) bool { return slices.Contains(moneyout.Behind(def, step), id) })
}

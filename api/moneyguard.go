package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/moneyout"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/templates"
)

// Who may publish a workflow that pays, and who may start a run by hand
// (security audit, findings PAY-1, AUTHZ-2, ENG-2, ENG-3; the founder's
// decisions of 11 and 21 December 2026). The worker holds each paying step
// to an approval (engine/runtime/moneyguard.go); these are the rules before
// it:
//
//   - a version with a step that sends money out, or one that sends one of
//     the business's keys to an outside service, is published only by an
//     owner, a person, who confirms it with a passkey asked for that
//     version (anyone who may edit can save it as a draft); the workflows
//     Taskiem keeps are Taskiem's to publish (publishToTx, whoever calls);
//   - a step that sends money out must sit behind an approval, and may not
//     pay from Taskiem's own wallet: said at publish, held again by the
//     worker;
//   - a run is started by hand only of a workflow that starts on demand
//     (or on a schedule), never of one Taskiem keeps, and a tool's care
//     holds however it is started (handStartRefusal).
//
// Which steps those are is one rule, moneyout.Classify, asked here of the
// version as written and by the worker of what a run is about to send.

// stepUpOpPublish is the passkey step-up for publishing a workflow that
// pays; its target is "<workflow>/<version>".
const stepUpOpPublish = "workflow.publish"

// errOwnerPublishes refuses a publish of a version that pays, or sends a
// key outward, without an owner's passkey.
var errOwnerPublishes = fmt.Errorf("%w: this workflow sends money out, or sends one of your keys to an outside service, so only an owner publishes it, confirming with a passkey on the web or in the app; anyone who may edit can save it as a draft", errForbidden)

type ownerPublishKey struct{}

type ownerPublished struct {
	wf     uuid.UUID
	digest string // of the version confirmed; "" for a version made of it in this request
}

// ownerPublish marks ctx: an owner confirmed publishing the version of wf
// with this digest with a passkey in this request.
func ownerPublish(ctx context.Context, wf uuid.UUID, digest string) context.Context {
	return context.WithValue(ctx, ownerPublishKey{}, ownerPublished{wf, digest})
}

func isOwnerPublish(ctx context.Context, wf uuid.UUID, digest string) bool {
	got, ok := ctx.Value(ownerPublishKey{}).(ownerPublished)
	return ok && got.wf == wf && (got.digest == "" || got.digest == digest)
}

// tenantLookup is the connectors a business can use, with what its owner
// said of them and its allow-list of outside hosts in env (every
// environment's when env is ""): what moneyout.Classify reads.
func (s *Server) tenantLookup(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env string) (connector.Lookup, error) {
	reg, err := s.Registry.For(connector.ManifestsOnly(ctx), tenant.String())
	if err != nil {
		return nil, err
	}
	sc, err := runtime.MoneyScope(ctx, tx, tenant, env)
	if err != nil {
		return nil, err
	}
	return moneyout.In(reg, sc), nil
}

// moneySteps are the steps of a saved version that send money out or send
// a key outward, with the definition its template steps were expanded to
// and the business's connectors.
func (s *Server) moneySteps(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, v int, doc []byte) (*wd.Definition, []moneyout.Found, connector.Lookup, error) {
	// A version is deployed to every environment that takes it: the hosts
	// any of them allows count.
	reg, err := s.tenantLookup(ctx, tx, tenant, "")
	if err != nil {
		return nil, nil, nil, err
	}
	def, err := wd.Load(doc)
	if err != nil {
		return nil, nil, nil, nil // not a definition: its check says so
	}
	if def.HasTemplates() {
		find, _, err := runtime.PinnedTemplates(ctx, tx, wf, v, runtime.Callables(ctx, tx, templates.Default()))
		if err != nil {
			return nil, nil, nil, err
		}
		expanded, _, err := expansion.ExpandTemplates(doc, find)
		if err != nil {
			return nil, nil, nil, nil // its check says why
		}
		if def, err = wd.Load(expanded); err != nil {
			return nil, nil, nil, nil
		}
	}
	return def, moneyout.Held(def, reg), reg, nil
}

// moneyPublishable holds a version about to be published to the rules for
// one that pays or sends a key outward: nothing for a version that does
// neither, or one Taskiem wrote. Problems are for the author to put right;
// an error refuses the publisher.
func (s *Server) moneyPublishable(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, v int, doc []byte, digest string) ([]problem, error) {
	def, held, reg, err := s.moneySteps(ctx, tx, tenant, wf, v, doc)
	if err != nil || len(held) == 0 {
		return nil, err
	}
	if ok, err := managedIntact(ctx, tx, wf, v); err != nil || ok {
		return nil, err
	}
	var probs []problem
	for _, h := range held {
		if h.Tier != moneyout.Money {
			continue // it sends a key outward: an owner's to publish, no more
		}
		id := h.ID
		st := def.Step(id)
		path := "/steps/" + id
		if st.Origin != nil {
			path = "/steps/" + st.Origin.Step
		}
		if len(moneyout.Behind(def, id)) == 0 {
			what, plain := payingWords(st, reg)
			probs = append(probs, problem{Path: path, Message: "this step " + what + " and no approval comes before it: put an approval step before it (in its needs) that shows the amount and where the money goes",
				Plain: stepWords(st) + " " + plain})
		}
		platform, err := platformConnection(ctx, tx, st)
		if err != nil {
			return nil, err
		}
		if platform {
			probs = append(probs, problem{Path: path + "/connection", Message: "this step pays from the Taskiem wallet, and only Taskiem's own workflows do that (Pay, Bills, Withdraw)",
				Plain: stepWords(st) + " pays from your Taskiem wallet. Only Taskiem's own Pay, Bills and Withdraw do that: pay from an account of your own, or use Pay."})
		}
	}
	if len(probs) > 0 {
		return probs, nil
	}
	if !isOwnerPublish(ctx, wf, digest) {
		return nil, errOwnerPublishes
	}
	return nil, nil
}

// payingWords say why a step with no approval before it is taken to send
// money out, and what its author does about it: for the builder (what)
// and in plain words (plain, after the step's name).
func payingWords(st *wd.Step, reg connector.Lookup) (what, plain string) {
	const rest = "dd an approval before it that shows the amount and the account: the owner, or someone who may pay that much, approves each payment with a passkey."
	const ask, askAfter = "A" + rest, "a" + rest
	switch st.Type {
	case "http":
		if st.HTTP != nil && expr.IsExpr(st.HTTP.URL) {
			return "writes with one of the business's secrets to an address that is not known until it runs, which can be a payment,",
				"sends one of your keys to an address Taskiem cannot read until it runs, which could be a payment provider. Write the address in the step itself if it is not one. If it pays, " + askAfter
		}
		return "writes to a payment provider with one of the business's secrets, which is a payment by another name,",
			"sends one of your keys to a payment provider, which can be a payment, and nothing asks a person first. " + ask
	case "container":
		return "runs a program that may reach a payment provider, which can be a payment,",
			"runs a program that may reach a payment provider, which can be a payment, and nothing asks a person first. Name only the hosts it needs, or " + askAfter
	case "connector":
		if c, ok := reg.Get(st.Connector); ok && !moneyout.Action(c.Manifest, st.Action) && (st.Compensate == nil || !moneyout.Action(c.Manifest, st.Compensate.Action)) {
			return "writes through a connector Taskiem did not make (" + c.Manifest.Name + "), which can be a payment,",
				"writes through " + c.Manifest.Name + ", a connector Taskiem did not make, so it could be a payment, and nothing asks a person first. If " + c.Manifest.Name +
					" moves no money, an owner can say so under Connections. If it does, " + askAfter
		}
	}
	return "sends money out", "sends money out, and nothing asks a person first. " + ask
}

func stepWords(st *wd.Step) string {
	if st.Name != "" {
		return "The step " + st.Name
	}
	return "The step " + st.ID
}

// platformConnection reports whether a step names Taskiem's own wallet
// connection in any environment (or names none while the business has
// one for the step's connector).
func platformConnection(ctx context.Context, tx pgx.Tx, st *wd.Step) (bool, error) {
	if st.Connection == secrets.PlatformName {
		return true, nil
	}
	if st.Type != "connector" {
		return false, nil
	}
	id, _, _ := cutVersion(st.Connector)
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM connections WHERE connector = $1 AND status = 'active' AND platform IS NOT NULL AND ($2 = '' OR name = $2))`,
		id, st.Connection).Scan(&ok)
	return ok, err
}

func cutVersion(ref string) (id, version string, ok bool) {
	for i := len(ref) - 1; i >= 0; i-- {
		if ref[i] == '@' {
			return ref[:i], ref[i+1:], true
		}
	}
	return ref, "", false
}

// payingVersion reports how version v of wf reaches outside, when it is
// not one Taskiem wrote: it sends money out, or sends a key outward
// (publishing either takes an owner's passkey), or neither. With the
// version's digest.
func (s *Server) payingVersion(r *http.Request, wf uuid.UUID, v int) (digest string, tier moneyout.Tier, err error) {
	err = s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		var doc []byte
		if err := tx.QueryRow(ctx, `SELECT definition, encode(digest, 'hex') FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, v).Scan(&doc, &digest); err != nil {
			return err
		}
		_, held, _, err := s.moneySteps(ctx, tx, principalFrom(ctx).TenantID, wf, v, doc)
		if err != nil || len(held) == 0 {
			return err
		}
		managed, err := managedIntact(ctx, tx, wf, v)
		if err != nil || managed {
			return err
		}
		for _, h := range held {
			tier = max(tier, h.Tier)
		}
		return nil
	})
	return digest, tier, err
}

// publishTarget is what a passkey that publishes a paying version is asked
// for: the version and its digest, so it confirms that definition only.
func publishTarget(wf uuid.UUID, v int, digest string) string {
	return fmt.Sprintf("%s/%d/%s", wf, v, digest)
}

// ownerPublishProof checks the passkey given to publish version v of wf.
// With no passkey, or a version that sends no money out, it does nothing:
// publishToTx refuses a paying version, and refuseOwnerPublish says what
// to do. Otherwise the caller must be an owner, a person, and the passkey
// one asked for this version: it answers the request and reports false
// when not, and returns the request marked as an owner's publish when so
// (of any version made of this one in the request, with derived).
func (s *Server) ownerPublishProof(w http.ResponseWriter, r *http.Request, proof stepUpProof, wf uuid.UUID, v int, derived bool) (*http.Request, bool) {
	if proof.Passkey == nil {
		return r, true
	}
	digest, tier, err := s.payingVersion(r, wf, v)
	if err != nil {
		s.fail(w, r, err)
		return r, false
	}
	if tier == moneyout.None {
		return r, true
	}
	if !ownerPerson(principalFrom(r.Context())) {
		s.refuseOwnerPublish(w, r, wf, v)
		return r, false
	}
	what, doing := "Workflows that pay", "publishing a workflow that pays"
	if tier == moneyout.Credential {
		what, doing = "Workflows that send a key to an outside service", "publishing a workflow that sends a key to an outside service"
	}
	method, ok := s.personStepUp(w, r, stepUpProof{Passkey: proof.Passkey}, stepUpOpPublish, publishTarget(wf, v, digest), what, doing)
	if !ok {
		return r, false
	}
	if method != "passkey" {
		s.refuseOwnerPublish(w, r, wf, v)
		return r, false
	}
	if derived {
		digest = ""
	}
	return r.WithContext(ownerPublish(r.Context(), wf, digest)), true
}

func ownerPerson(p *Principal) bool {
	return p.UserID != uuid.Nil && p.KeyID == uuid.Nil && p.EndUser == nil && isOwnerOf(p)
}

// refuseOwnerPublish answers a publish that had no owner's passkey, of a
// version that pays or sends a key outward: an owner is told to confirm
// with one (and for what), and anyone else that an owner publishes it.
// why names which it is: money_out or key_out.
func (s *Server) refuseOwnerPublish(w http.ResponseWriter, r *http.Request, wf uuid.UUID, v int) {
	target := fmt.Sprintf("%s/%d", wf, v)
	digest, tier, err := s.payingVersion(r, wf, v)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	why, does := "money_out", "sends money out"
	if tier == moneyout.Credential {
		why, does = "key_out", "sends one of your keys to an outside service"
	}
	_ = s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "workflow.publish.refused", target, map[string]any{"why": "it " + does + ": an owner publishes it with a passkey"})
	})
	if !ownerPerson(principalFrom(r.Context())) {
		writeJSON(w, http.StatusForbidden, map[string]any{"code": "owner_publishes", "why": why,
			"error": "this workflow " + does + ", so only an owner publishes it, confirming with a passkey on the web or in the app; it stays saved as a draft"})
		return
	}
	writeJSON(w, http.StatusForbidden, map[string]any{"code": "owner_publishes", "why": why, "error": "this workflow " + does + ": confirm publishing it with your passkey",
		"step_up": "required", "methods": []string{"passkey"}, "operation": stepUpOpPublish, "target": publishTarget(wf, v, digest)})
}

// handStartRefusal is why p may not start version of wf by hand through
// the run API with input, or nil. Started by hand, a run's trigger is
// whatever the caller wrote, so:
//
//   - a workflow Taskiem keeps is started by its own screen, which holds
//     the run to a confirmed payment (findings AUTHZ-7, PAY-4);
//   - a workflow that starts on a webhook, a provider's event, a form or
//     a message is not started with a body made up by hand (ENG-3), save
//     in dev by someone who may publish, to try it;
//   - a tool keeps its care: one that asks (yes, or a passkey), for this
//     input or by the owner's always ask, is started as the tool, where a
//     person answers (ENG-2).
func (s *Server) handStartRefusal(ctx context.Context, tx pgx.Tx, p *Principal, wf uuid.UUID, version int, env string, def []byte, input any) error {
	if err := notByHand(ctx, tx, p, wf, env, def); err != nil {
		return err
	}
	care, err := s.handStartCare(ctx, tx, wf, version, env, def, input)
	if err != nil || care == wdcheck.CareAnswers {
		return err
	}
	return fmt.Errorf("%w: %s is a tool that asks before it runs: start it as the tool (in the app, on the web or in a chat), where a person answers", errForbidden, defName(def))
}

// notByHand refuses a hand start of a workflow Taskiem keeps, or of one
// that starts on something other than a person or a schedule.
func notByHand(ctx context.Context, tx pgx.Tx, p *Principal, wf uuid.UUID, env string, def []byte) error {
	name, err := managedName(ctx, tx, wf)
	if err != nil {
		return err
	}
	if name != "" {
		return fmt.Errorf("%w: Taskiem keeps %q for your business and starts it itself, from where it is used (Pay, Bills, Riders, Payments): it is not started by hand", errForbidden, name)
	}
	var head struct {
		Trigger struct {
			Type string `json:"type"`
		} `json:"trigger"`
	}
	if err := json.Unmarshal(def, &head); err != nil {
		return err
	}
	// An owner may try what their own business hears; anyone else who may
	// publish tries it in dev.
	if t := head.Trigger.Type; t != "manual" && t != "schedule" && !ownerPerson(p) && !(env == "dev" && p.Can(PermWorkflowPublish)) {
		return fmt.Errorf("%w: %s starts on its own (%s), with what that sends: it is not started by hand with a body written in (an owner can try it; in dev, so can someone who may publish)", errForbidden, defName(def), t)
	}
	return nil
}

func defName(def []byte) string {
	var head struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(def, &head)
	return head.Name
}

// handStartCare is the care a hand start of version of wf with input
// meets: answers for a workflow that is not a tool, else the tool's care
// for that input, with the owner's always ask.
func (s *Server) handStartCare(ctx context.Context, tx pgx.Tx, wf uuid.UUID, version int, env string, def []byte, input any) (string, error) {
	var head struct {
		Tool json.RawMessage `json:"tool"`
	}
	if err := json.Unmarshal(def, &head); err != nil {
		return "", err
	}
	if len(head.Tool) == 0 || string(head.Tool) == "null" {
		return wdcheck.CareAnswers, nil
	}
	t, err := s.toolCareOf(ctx, tx, wf, version, env)
	if err != nil {
		return "", err
	}
	in, _ := input.(map[string]any)
	return t.AsksFor(in), nil
}

// toolCareOf is the care of version of tool wf, with the owner's always
// ask in env: as published, or worked out now for a version published
// before care was kept.
func (s *Server) toolCareOf(ctx context.Context, tx pgx.Tx, wf uuid.UUID, version int, env string) (toolRow, error) {
	var t toolRow
	var care, def []byte
	var tenant uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT tenant_id, tool_care, definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, version).Scan(&tenant, &care, &def); err != nil {
		return t, err
	}
	if care == nil {
		d, err := wd.Load(def)
		if err != nil {
			return t, err
		}
		if err := s.storeToolCare(ctx, tx, tenant, wf, version, def, d); err != nil {
			return t, err
		}
		if err := tx.QueryRow(ctx, `SELECT tool_care FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, version).Scan(&care); err != nil {
			return t, err
		}
	}
	if err := json.Unmarshal(care, &t.Care); err != nil {
		return t, err
	}
	err := tx.QueryRow(ctx, `SELECT always_ask FROM workflow_tools WHERE workflow_id = $1 AND environment = $2`, wf, env).Scan(&t.AlwaysAsk)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return t, err
}

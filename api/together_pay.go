package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/templates"
)

// Paying a unit's share of a bill a group pays together, from a person's own
// wallet into the group's (docs/spec/pay-together.md §5.4): a payment on You
// like any other, confirmed with the PIN, the fingerprint or a passkey, under
// every limit, of the kind together (you_pays.go). What is its own here:
//
//   - a group's wallet has no account number, so it is prepared and sent by
//     the wallet's id, in its own managed workflow (pay-group), with no name
//     to check and no bank to fall back to;
//   - its line in the group's money log is counted towards the share with the
//     bill held (togetherPaidTx). It is kept for the share, or it came too
//     late (the bill ended, or the share was paid) and goes back by itself.
//     Each payment is counted once, whoever hears of it first.

const (
	payGroupTemplate = "pay-group"
	// payGroupShape is the pay-group workflow's version a person's is made
	// from: another one remakes it.
	payGroupShape = 1
	// A group's wallet where a payment says its bank and account.
	groupWalletBank = "Taskiem"
	groupWalletCode = "taskiem"
)

// youPaysTogether is the share of a unit (unit_id) of a bill (id) a group
// (group_id) pays together. Any member pays for any unit.
type youPaysTogether struct {
	GroupID uuid.UUID `json:"group_id"`
	ID      uuid.UUID `json:"id"`
	UnitID  uuid.UUID `json:"unit_id"`
	// share: the very share, when it is read again as it is confirmed.
	share uuid.UUID
}

// togetherReference is what a payment keeps of the share it pays
// (you_pays.reference): the bill and the share.
func togetherReference(bill, share uuid.UUID) string { return bill.String() + ":" + share.String() }

func togetherPaysOf(group *uuid.UUID, reference string) *youPaysTogether {
	bill, share, _ := strings.Cut(reference, ":")
	out := &youPaysTogether{GroupID: idOf(group)}
	out.ID, _ = uuid.Parse(bill)
	out.share, _ = uuid.Parse(share)
	return out
}

var errPaysTogetherEnded = refusePays(http.StatusConflict, "closed", "you.pays.together_ended")

// youPaysTogetherOf reads a unit's share as it is now: what it is, and the
// group's wallet it goes into. The person is in the group now.
func (s *Server) youPaysTogetherOf(ctx context.Context, person uuid.UUID, in youPaysTogether) (youPaysTarget, error) {
	t := youPaysTarget{kind: "together"}
	if !s.togetherOn() {
		return t, errTogetherOff
	}
	var space uuid.UUID
	if err := s.peopleTx(ctx, person, func(tx pgx.Tx) error {
		g, err := groupTx(ctx, tx, person, in.GroupID.String(), false)
		if err != nil {
			return err
		}
		if !g.current() {
			return errDoorNone
		}
		if err := g.open(); err != nil {
			return err
		}
		if space, _, err = groupSpaceTx(ctx, tx, g.ID, nil); err == nil && space == uuid.Nil {
			err = errDoorNone
		}
		return err
	}); err != nil {
		return t, err
	}
	err := s.groupMoneyTx(ctx, person, space, func(tx pgx.Tx) error {
		b, err := togetherTx(ctx, tx, space, in.ID, false)
		if err != nil {
			return err
		}
		wl, err := groupWalletTx(ctx, tx, space)
		if err != nil {
			return err
		}
		var share uuid.UUID
		var state string
		var label *string
		var people []uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT h.id, h.amount_kobo, h.state, u.label, ARRAY(SELECT p.person_id FROM group_unit_people p WHERE p.unit_id = u.id ORDER BY p.person_id)
			FROM together_shares h JOIN group_units u ON u.id = h.unit_id
			WHERE h.together_id = $1 AND CASE WHEN $3 <> '00000000-0000-0000-0000-000000000000'::uuid THEN h.id = $3 ELSE h.unit_id = $2 END
			ORDER BY h.state = 'asked' DESC, h.round DESC LIMIT 1`, b.ID, in.UnitID, in.share).Scan(&share, &t.amount, &state, &label, &people); err != nil {
			return err
		}
		switch {
		case b.State == togetherReturning || b.State == togetherReturned || state == shareLeftOut:
			return errPaysTogetherEnded
		case state != shareAsked || !b.takes():
			return errPaysPaid
		}
		if err := wl.ready(s.receiveMode()); err != nil {
			return err
		}
		// Theirs, or someone else's they pay for, by name.
		whose := "Your share"
		if !slices.Contains(people, person) {
			name := deref(label)
			if name == "" && len(people) > 0 {
				names, _, err := s.groupNamesTx(ctx, tx, person, people[:1])
				if err != nil {
					return err
				}
				name = names[people[0]]
			}
			whose = "A share"
			if name != "" {
				whose = "Share for " + name
			}
		}
		group := in.GroupID
		t.key, t.reference = "together:"+share.String(), togetherReference(b.ID, share)
		t.business, t.group = &space, &group
		t.title = clipRunes(whose+": "+b.Title, 200)
		t.note = clipRunes(t.title, 80)
		t.number, t.bank, t.wallet, t.app = wl.Wallet, groupWalletBank, true, wl.Name
		return nil
	})
	return t, err
}

// youTogetherPrepare prepares the payment of a unit's share from the
// person's wallet (p, as the owner of their money space), with what it pays
// beside it, in one transaction.
func (s *Server) youTogetherPrepare(ctx context.Context, p *Principal, req youPaysTogether, asked int64, from, where string) (payment, error) {
	t, err := s.youPaysResolve(ctx, p.UserID, youPaysReq{Together: &req}, true, false)
	if err != nil {
		return payment{}, err
	}
	if asked != 0 && asked != t.amount {
		return payment{}, refusePays(http.StatusConflict, "amount_changed", "you.pays.amount_changed", "amount", invoicing.Naira(t.amount))
	}
	if !slices.Contains([]string{"tools", "chat", "message", "card"}, from) {
		return payment{}, refusePay(http.StatusBadRequest, "from", "That is not where a payment starts.")
	}
	rl, err := s.payRail(ctx, p.TenantID)
	if err != nil {
		return payment{}, err
	}
	if rl == nil || !isTaskiemWallet(*rl) || !rl.Maps("pay_wallet") {
		return payment{}, errNoWallet
	}
	var balance *int64
	if n, ok := s.payBalance(ctx, p.TenantID, *rl); ok {
		balance = &n
		if t.amount > n {
			return payment{}, refusePay(http.StatusConflict, "short", shortWords(n, t.amount, new(int64)))
		}
	}
	diary, err := s.diaryWhere(ctx, p.TenantID, p.UserID, where)
	if err != nil {
		return payment{}, err
	}
	var x payment
	err = s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		busy, err := youPaysBusyTx(ctx, tx, t.key)
		if err != nil {
			return err
		}
		switch busy {
		case "paid":
			return errPaysPaidWallet
		case "live":
			return errPaysBusy
		}
		// Its own wallet in the same mode as the group's.
		var mode string
		if err := tx.QueryRow(ctx, `SELECT mode FROM receive_money WHERE tenant_id = $1 AND environment = 'prod'`, p.TenantID).Scan(&mode); err != nil {
			return err
		}
		if mode != s.receiveMode() {
			return errTogetherOff
		}
		if err := youPayFitsTx(ctx, tx, p.TenantID, payment{AmountKobo: t.amount, Route: "wallet", Pays: &paymentPays{Kind: t.kind}}); err != nil {
			return err
		}
		sealed, err := s.Store.PII.SealTx(ctx, tx, p.TenantID, "account_number", t.number)
		if err != nil {
			return err
		}
		id := uuid.Must(uuid.NewV7())
		if _, err := tx.Exec(ctx, `INSERT INTO payments (id, tenant_id, personal, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, purpose_note,
			started_from, prepared_by, provider_channel, fee_quote_kobo, route, to_wallet, tell_payee, diary_where)
			VALUES ($1, $2, false, $3, $4, $5, $6, '', $7, 'other', $8, $9, $10, $11, 0, 'wallet', $12, false, $13)`,
			id, p.TenantID, t.app, groupWalletBank, groupWalletCode, sealed, t.amount, t.note, from, p.Actor(), rl.Channel(), t.number, diary); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO you_pays (payment_id, tenant_id, person_id, kind, target, business_id, reference, group_id, to_wallet, title, amount_kobo)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, $9, $10)`, id, p.TenantID, p.UserID, t.kind, t.key, t.business, t.reference, t.group, t.title, t.amount); err != nil {
			return err
		}
		x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id))
		x.BalanceKobo = balance
		return err
	})
	return x, err
}

// sendGroupPayRun starts the run that pays share payment x: the person's own
// pay-group workflow, made or remade first.
func (s *Server) sendGroupPayRun(r *http.Request, x payment, rl invoicing.Rail, needs string, p *Principal) (runtime.RunRef, error) {
	ctx := r.Context()
	var wf uuid.UUID
	var version int
	if x.toWallet == nil || !isTaskiemWallet(rl) {
		return runtime.RunRef{}, providerChanged
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if wf, err = s.groupPayWorkflowTx(r, tx, rl); err != nil {
			return err
		}
		version, err = deployedVersion(ctx, tx, wf, "prod")
		if errors.Is(err, pgx.ErrNoRows) {
			return refusePay(http.StatusConflict, "waiting_publish", "Paying a group waits for a second person to approve publishing it.")
		}
		return err
	}); err != nil {
		return runtime.RunRef{}, err
	}
	ref, _, err := s.Store.StartRun(ctx, runtime.StartRequest{TenantID: p.TenantID, WorkflowID: wf, Version: version, Environment: "prod",
		Trigger: map[string]any{"type": "manual", "body": map[string]any{"payment_id": x.ID.String(), "payee": clipRunes(x.Payee, 120), "bank_code": x.bankCode, "wallet_id": *x.toWallet,
			"amount_kobo": x.AmountKobo, "narration": clipRunes("Taskiem: "+x.PurposeNote, 100), "needs_ok": needs != "", "needs": needs}},
		StartedBy: p.Actor(), TriggerID: "payments/pay", Pays: true, DedupKey: "payment:" + x.ID.String()})
	return ref, payHeld(err)
}

// groupPayWorkflowTx is the person's pay-group workflow on their wallet, as
// payWorkflowTx keeps their pay-person one.
func (s *Server) groupPayWorkflowTx(r *http.Request, tx pgx.Tx, rl invoicing.Rail) (uuid.UUID, error) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var have *uuid.UUID
	var conn, funding, wallet string
	var shape int
	if err := tx.QueryRow(ctx, `SELECT workflow_id, connection, funding_account, shape FROM group_pay_settings WHERE tenant_id = $1`, p.TenantID).Scan(&have, &conn, &funding, &shape); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	if err := tx.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1 AND environment = 'prod'`, p.TenantID).Scan(&wallet); err != nil {
		return uuid.Nil, err
	}
	if have != nil && conn == rl.Connection && funding == wallet && shape == payGroupShape {
		return *have, nil
	}
	tpl, ok := templates.Default().Get(payGroupTemplate)
	if !ok {
		return uuid.Nil, errTogetherOff
	}
	raw, err := tpl.Instantiate(map[string]any{"rail_connection": rl.Connection, "funding_account": wallet}, "Pay a group")
	if err != nil {
		return uuid.Nil, err
	}
	var def map[string]any
	if err := json.Unmarshal(raw, &def); err != nil {
		return uuid.Nil, err
	}
	steps, _ := def["steps"].([]any)
	for _, st := range steps {
		if m, _ := st.(map[string]any); m["type"] == "approval" {
			if cfg, ok := m["config"].(map[string]any); ok {
				cfg["policy"] = payPolicy
			}
		}
	}
	patched, err := json.Marshal(def)
	if err != nil {
		return uuid.Nil, err
	}
	doc, err := canonical(patched)
	if err != nil {
		return uuid.Nil, err
	}
	g, err := governanceTx(ctx, tx)
	if err != nil {
		return uuid.Nil, err
	}
	fourEyes, err := publishNeedsApproval(ctx, tx, g, nil)
	if err != nil {
		return uuid.Nil, err
	}
	if err := writePayPolicyTx(r, tx, p.TenantID, fourEyes, p.Actor()); err != nil {
		return uuid.Nil, err
	}
	wf, _, err := s.managedWorkflowTx(r, tx, managedWorkflow{Name: "Pay a group", Template: payGroupTemplate, What: "how your share of a group's bill is paid"}, doc, have, fourEyes)
	if err != nil {
		return uuid.Nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO group_pay_settings (tenant_id, workflow_id, connection, funding_account, shape, updated_by) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tenant_id) DO UPDATE SET workflow_id = $2, connection = $3, funding_account = $4, shape = $5, updated_by = $6, updated_at = now()`,
		p.TenantID, wf, rl.Connection, wallet, payGroupShape, p.Actor())
	return wf, err
}

// togetherPaidTx counts a payment's line (entry) in the group's money log
// towards the share it pays (tx: in the group's money space), once, with the
// bill held: kept, and the bill waiting for its yeses with the last of them; or
// going_back, when the bill ended or the share was paid meanwhile, with the
// return to send. Two last shares at once complete the bill once.
func (s *Server) togetherPaidTx(ctx context.Context, tx pgx.Tx, space uuid.UUID, y youPaysRow, entry uuid.UUID, amount int64) ([]uuid.UUID, string, error) {
	pays := togetherPaysOf(y.group, y.reference)
	b, err := togetherTx(ctx, tx, space, pays.ID, true)
	if err != nil {
		return nil, "", err
	}
	// Heard of before: as it was counted then.
	var in, back bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM together_moves WHERE payment_id = $1 AND direction = 'in'), EXISTS (SELECT 1 FROM together_backs WHERE payment_id = $1 AND reason IN ('late', 'twice'))`,
		y.payment).Scan(&in, &back); err != nil {
		return nil, "", err
	}
	if in {
		if back {
			return nil, "going_back", nil
		}
		return nil, "kept", nil
	}
	var state string
	var due int64
	if err := tx.QueryRow(ctx, `SELECT state, amount_kobo FROM together_shares WHERE id = $1 AND together_id = $2`, pays.share, b.ID).Scan(&state, &due); err != nil {
		return nil, "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO together_moves (id, tenant_id, together_id, direction, amount_kobo, share_id, payment_id, entry_id) VALUES ($1, $2, $3, 'in', $4, $5, $6, $7)`,
		uuid.Must(uuid.NewV7()), space, b.ID, amount, pays.share, y.payment, entry); err != nil {
		return nil, "", err
	}
	if err := matching.MatchedTx(ctx, tx, space, entry); err != nil {
		return nil, "", err
	}
	if !b.takes() || state != shareAsked || due != amount {
		reason := "late"
		if (b.open() || b.State == togetherSending || b.State == togetherDone) && state == sharePaid {
			reason = "twice"
		}
		person := y.person
		id, err := oweTogetherBackTx(ctx, tx, space, togetherBack{Together: b.ID, Share: pays.share, Payment: y.payment, Person: &person, To: y.space, Amount: amount, Reason: reason})
		if err != nil {
			return nil, "", err
		}
		return []uuid.UUID{id}, "going_back", nil
	}
	if _, err := tx.Exec(ctx, `UPDATE together_shares SET state = 'paid', payment_id = $2, paid_from = $3, paid_by = $4, paid_at = now() WHERE id = $1`, pays.share, y.payment, y.space, y.person); err != nil {
		return nil, "", err
	}
	if err := togetherNewsTx(ctx, tx, space, b.ID, "paid", &y.person, &pays.share); err != nil {
		return nil, "", err
	}
	tag, err := tx.Exec(ctx, `UPDATE togethers SET state = 'waiting_yes', state_since = now() WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM together_shares WHERE together_id = $1 AND state = 'asked')`, b.ID)
	if err == nil && tag.RowsAffected() > 0 {
		err = togetherNewsTx(ctx, tx, space, b.ID, "needs_yes", nil, nil)
	}
	return nil, "kept", err
}

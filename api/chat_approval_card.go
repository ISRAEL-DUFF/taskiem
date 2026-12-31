package api

// The approval card of the Taskiem chat (docs/spec/mobile-app-look.md,
// "The approval card"; 11 December 2026): an approval request sent to the
// person on a chat app is kept in their Taskiem conversation with the
// approval it asks for (migration 01490), and each time the chat is read it
// is given the approval as it stands: what it is, whether only they can
// approve it, when it expires, and, for the shop's own order workflow, the
// order's lines and total and whether it is paid; or, decided, what they
// decided. The app and the web draw it as a card with Approve and Reject
// (POST /v1/approvals/{run}/{step}) in place of the request's raw words.

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// TaskiemApproval is an approval request's card as it stands now.
type TaskiemApproval struct {
	RunID    uuid.UUID `json:"run_id"`
	StepID   string    `json:"step_id"`
	StepName string    `json:"step_name"`
	Workflow string    `json:"workflow"`
	// State is open (waiting, and the person may decide it now), approved
	// or rejected (what the person decided), or closed (decided by
	// someone else, expired or cancelled).
	State string `json:"state"`
	// SoleApprover: nobody else can decide it.
	SoleApprover bool `json:"sole_approver,omitempty"`
	// NotYours is why the person cannot decide it while it is open, as on
	// the Approvals page; no buttons then.
	NotYours string `json:"not_yours,omitempty"`
	// FirstPayment: it pays an account the business has not paid before.
	FirstPayment bool `json:"first_payment,omitempty"`
	// AskedBy is who asked, "Obi (operator)", while it is open.
	AskedBy string `json:"asked_by,omitempty"`
	// StepUp is the confirmation deciding it asks for (totp or passkey).
	StepUp    *string    `json:"step_up,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Subject is what it is about, opened and masked as the Approvals page
	// shows it, while it is open or once the person decided it.
	Subject any `json:"subject,omitempty"`
	// Order is the order it accepts or declines, on the shop's own order
	// workflow, for a person who works the orders.
	Order *TaskiemApprovalOrder `json:"order,omitempty"`
	// Reorder is the orders it sends to suppliers, on an approval that
	// carries them (chat_approval_reorder.go).
	Reorder *TaskiemApprovalReorder `json:"reorder,omitempty"`
}

// TaskiemApprovalOrder is the order on an approval card.
type TaskiemApprovalOrder struct {
	Reference string `json:"reference"`
	// Customer is the customer's first name for those who may see
	// customers' details, else masked as the Orders list has it.
	Customer     string             `json:"customer,omitempty"`
	Lines        []TaskiemOrderLine `json:"lines"`
	DeliveryKobo int64              `json:"delivery_kobo,omitempty"`
	TotalKobo    int64              `json:"total_kobo"`
	Paid         bool               `json:"paid"`
	// LeftKobo is what is still to pay, its deposit paid.
	LeftKobo int64 `json:"left_kobo,omitempty"`
}

// TaskiemOrderLine is one line of the order on an approval card.
type TaskiemOrderLine struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	// Unit is what Quantity counts when it is time ("day", "hour").
	Unit     string `json:"unit,omitempty"`
	LineKobo int64  `json:"line_kobo"`
}

type approvalKey struct {
	run  uuid.UUID
	step string
}

// attachApprovalCards gives each approval request kept in the chat its
// approval as it stands now: one card per approval (16 December 2026). An
// approval goes to every chat app the person linked, and each send is
// kept; the card is drawn on the first of them only (the one the person's
// history keeps first, on whatever page it is), and on none where the
// order's page order card carries it (its decide step); every other send
// reads as a plain line, "Sent to Telegram". Rows kept before this are
// shown by the same rule.
func (s *Server) attachApprovalCards(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	all := map[approvalKey][]int{}
	for i, m := range msgs {
		if m.approvalRun != nil && m.approvalStep != nil {
			k := approvalKey{*m.approvalRun, *m.approvalStep}
			all[k] = append(all[k], i)
		}
	}
	if len(all) == 0 || p.UserID == uuid.Nil {
		return nil
	}
	primary, err := approvalPrimaries(ctx, tx, p, all)
	if err != nil {
		return err
	}
	_, onCards, err := pageOrderShown(ctx, tx, p)
	if err != nil {
		return err
	}
	want := map[approvalKey][]int{}
	for k, idx := range all {
		for _, i := range idx {
			if k.step == "decide" && onCards[k.run] || msgs[i].ID != primary[k] {
				msgs[i].Text, msgs[i].Buttons = approvalSentLine(msgs[i].Channel), nil
				continue
			}
			want[k] = append(want[k], i)
		}
	}
	if len(want) == 0 {
		return nil
	}
	open := map[approvalKey]approvalItem{}
	var raws map[approvalKey][]byte
	if p.mayDecideAny() || p.Can(PermOrders) {
		items, rs, err := s.openApprovalsTx(ctx, tx, p)
		if err != nil {
			return err
		}
		raws = map[approvalKey][]byte{}
		for i, a := range items {
			k := approvalKey{a.RunID, a.StepID}
			if _, ok := want[k]; ok {
				open[k], raws[k] = a, rs[i]
			}
		}
	}
	for k, idx := range want {
		var c TaskiemApproval
		var subject []byte
		var status string
		var mine *string
		var shop bool
		var ref string
		err := tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(taskiem_step_name(wv.definition, a.step_id), ''), a.step_id), w.name, a.status, a.timeout_at, a.subject,
				(SELECT d.decision FROM approval_decisions d WHERE d.run_id = a.run_id AND d.step_id = a.step_id AND d.user_id = $3 ORDER BY d.decided_at DESC LIMIT 1),
				r.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order') AND a.step_id = 'decide',
				COALESCE((SELECT o.reference FROM storefront_orders o WHERE o.run_id = a.run_id LIMIT 1), '')
			FROM approvals a JOIN runs r ON r.id = a.run_id JOIN workflows w ON w.id = r.workflow_id
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
			WHERE a.run_id = $1 AND a.step_id = $2`, k.run, k.step, p.UserID).Scan(&c.StepName, &c.Workflow, &status, &c.ExpiresAt, &subject, &mine, &shop, &ref)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // the request's words stand alone
		}
		if err != nil {
			return err
		}
		c.RunID, c.StepID = k.run, k.step
		a, isOpen := open[k]
		switch {
		case isOpen:
			c.State, c.SoleApprover, c.StepUp, c.StepName, c.ExpiresAt = "open", a.SoleApprover, a.StepUp, a.StepName, a.TimeoutAt
			subject = raws[k]
			if c.NotYours, err = s.notYoursTx(ctx, tx, p, a); err != nil {
				return err
			}
			if c.AskedBy, err = runAsker(ctx, tx, p.TenantID, k.run); err != nil {
				return err
			}
		case mine != nil:
			c.State = *mine
		default:
			c.State, subject = "closed", nil
		}
		if c.State != "open" {
			c.ExpiresAt = nil
		}
		if len(subject) > 0 {
			var v any
			if err := json.Unmarshal(subject, &v); err != nil {
				return err
			}
			opened, err := pii.Open(ctx, s.Store.PII, tx, p.TenantID, v, pii.Taint{})
			if err != nil && !errors.Is(err, pii.ErrErased) {
				return err
			}
			if err == nil {
				if isOpen {
					if c.FirstPayment, err = s.firstPayment(ctx, tx, p.TenantID, a.Environment, opened); err != nil {
						return err
					}
				}
				c.Subject = maskSubjectAccounts(opened)
				if c.Reorder, err = reorderTx(ctx, tx, p, k.run, opened); err != nil {
					return err
				}
			}
		}
		if shop && ref != "" && p.Can(PermOrders) && s.Orders != nil {
			o, err := s.Orders.GetOrder(ctx, tx, p.TenantID, ref)
			switch {
			case errors.Is(err, storefront.ErrNoOrder):
			case err != nil:
				return err
			default:
				c.Order = approvalOrderOf(o, p.Can(PermPIIReveal))
			}
		}
		for _, i := range idx {
			card := c
			msgs[i].Approval = &card
		}
	}
	return nil
}

// approvalPrimaries are, of the approvals some of msgs ask for, the
// message each one's card is drawn on: the first the person's history
// keeps of it.
func approvalPrimaries(ctx context.Context, tx pgx.Tx, p *Principal, all map[approvalKey][]int) (map[approvalKey]uuid.UUID, error) {
	runs, steps := make([]uuid.UUID, 0, len(all)), make([]string, 0, len(all))
	for k := range all {
		runs, steps = append(runs, k.run), append(steps, k.step)
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (h.approval_run, h.approval_step) h.approval_run, h.approval_step, h.id FROM chat_history h
		JOIN unnest($3::uuid[], $4::text[]) AS k (run, step) ON k.run = h.approval_run AND k.step = h.approval_step
		WHERE h.tenant_id = $1 AND h.user_id = $2 AND h.expires_at > now()
		ORDER BY h.approval_run, h.approval_step, h.created_at, h.id`, p.TenantID, p.UserID, runs, steps)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[approvalKey]uuid.UUID{}
	for rows.Next() {
		var k approvalKey
		var id uuid.UUID
		if err := rows.Scan(&k.run, &k.step, &id); err != nil {
			return nil, err
		}
		out[k] = id
	}
	return out, rows.Err()
}

// approvalSentLine is an approval request's send that is not its card:
// "Sent to Telegram".
func approvalSentLine(channel string) string {
	name := map[string]string{"whatsapp": "WhatsApp", "telegram": "Telegram", "slack": "Slack"}[channel]
	if name == "" {
		name = channel
	}
	return tr(lang.EN, "chat.approval.sent_on", "channel", name)
}

// approvalOrderOf is an order as its approval card shows it.
func approvalOrderOf(o storefront.Order, reveal bool) *TaskiemApprovalOrder {
	out := &TaskiemApprovalOrder{Reference: o.Reference, Customer: pageOrderCustomer(o.Customer, reveal), Lines: []TaskiemOrderLine{},
		DeliveryKobo: o.DeliveryKobo, TotalKobo: o.TotalKobo, Paid: o.PaidAt != nil, LeftKobo: o.LeftKobo()}
	for _, l := range o.Basket {
		kobo := l.LineKobo
		if kobo == 0 {
			kobo = l.PriceKobo * int64(l.Quantity)
		}
		out.Lines = append(out.Lines, TaskiemOrderLine{Name: l.LineWords(), Quantity: l.Quantity, Unit: l.Unit, LineKobo: kobo})
	}
	return out
}

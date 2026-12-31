package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Finding an order by its whole number (docs/operator-console.md#find-an-order):
// where it stands, its payments, its delivery and its workflow, so that
// Support can say why it was not sent. Never who ordered, what they
// ordered, where it goes, or anything anyone wrote about it.

func (s *Server) opsOrderRoutes(r chi.Router) {
	r.Get("/orders/{reference}", s.opsOrder)
	r.Get("/refunds", s.opsRefunds)
	r.Post("/tenants/{id}/refunds/remind", s.opsRefundsRemind)
}

// opsOrderView is one order. A booking, a hire, tickets and a trade order
// between two linked businesses are orders too.
type opsOrderView struct {
	Reference    string     `json:"reference"`
	Kind         string     `json:"kind"`
	Status       string     `json:"status"`
	Stage        string     `json:"stage"`
	CreatedAt    time.Time  `json:"created_at"`
	ExpiresAt    *time.Time `json:"expires_at"`
	DecidedAt    *time.Time `json:"decided_at"`
	ByItself     bool       `json:"by_itself"` // its place accepts every order
	CompletedAt  *time.Time `json:"completed_at"`
	StartsAt     *time.Time `json:"starts_at"` // a booking's or a hire's
	ReturnedAt   *time.Time `json:"returned_at"`
	Waitlist     bool       `json:"waitlist"`
	PriceChanged bool       `json:"price_changed"` // the customer is asked about new prices
	InApp        bool       `json:"in_app"`
	Fulfilment   string     `json:"fulfilment"`
	Forgotten    bool       `json:"forgotten"` // its customer's details are gone

	Payment      string     `json:"payment"` // at_order, after_accept, on_delivery or none
	TotalKobo    int64      `json:"total_kobo"`
	DepositKobo  *int64     `json:"deposit_kobo"`
	ExtraKobo    int64      `json:"extra_kobo"`
	PaidKobo     int64      `json:"paid_kobo"`
	PaidAt       *time.Time `json:"paid_at"`
	HasLink      bool       `json:"has_link"` // a payment page was made
	RefundedAt   *time.Time `json:"refunded_at"`
	PartRefunded int64      `json:"part_refunded_kobo"`
	// RefundKobo is what is still to be sent back, for the whole order.
	RefundKobo int64 `json:"refund_kobo"`

	Payments   []opsOrderPayment  `json:"payments"`
	Refunds    []opsOrderRefund   `json:"refunds"`
	Shares     opsOrderShares     `json:"shares"`
	Deliveries []opsOrderDelivery `json:"deliveries"`
	Steps      []opsOrderStep     `json:"steps"`
	Desk       *opsOrderDesk      `json:"desk"`
	Trade      *opsOrderTrade     `json:"trade"`
	Messages   []opsOrderMessage  `json:"messages"`
	Run        *opsRun            `json:"run"`
	// RunGone is that it had a run, which is no longer kept.
	RunGone bool `json:"run_gone"`
}

// opsOrderPayment is money counted towards it.
type opsOrderPayment struct {
	At     time.Time `json:"at"`
	Kobo   int64     `json:"kobo"`
	How    string    `json:"how"`
	Undone bool      `json:"undone"`
}

// opsOrderRefund is money sent, or to be sent, back: for an item taken off
// it, or by a payment the business made to its customer.
type opsOrderRefund struct {
	At     time.Time  `json:"at"`
	Kobo   int64      `json:"kobo"`
	Kind   string     `json:"kind"` // item or payment
	Status string     `json:"status"`
	How    string     `json:"how"`
	DoneAt *time.Time `json:"done_at"`
}

// opsOrderShares are the parts of an order people pay together.
type opsOrderShares struct {
	Count     int64 `json:"count"`
	Paid      int64 `json:"paid"`
	LateCount int64 `json:"late_count"` // paid when it could no longer be taken
	LateKobo  int64 `json:"late_kobo"`
}

// opsOrderDelivery is one rider's turn with it. The rider is not named.
type opsOrderDelivery struct {
	Status      string     `json:"status"`
	OfferedAt   *time.Time `json:"offered_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	AcceptedAt  *time.Time `json:"accepted_at"`
	PickedUpAt  *time.Time `json:"picked_up_at"`
	ArrivedAt   *time.Time `json:"arrived_at"`
	DeliveredAt *time.Time `json:"delivered_at"`
	FinishedAt  *time.Time `json:"finished_at"`
	FailedAt    *time.Time `json:"failed_at"`
	Why         string     `json:"why"`
	Fee         *int64     `json:"fee_kobo"`
	PaidHow     string     `json:"paid_how"`
	Proof       bool       `json:"proof"`
}

// opsOrderStep is a status it came to.
type opsOrderStep struct {
	Status string    `json:"status"`
	At     time.Time `json:"at"`
	// By is who: person (one of the business's), customer, or itself.
	By string `json:"by"`
}

// opsOrderDesk is where it is with the business's order desk.
type opsOrderDesk struct {
	State      string     `json:"state"`
	Given      bool       `json:"given"`
	Attempts   int        `json:"attempts"`
	CallAt     *time.Time `json:"call_at"`
	CallWhy    string     `json:"call_why"`
	Hold       string     `json:"hold"`
	Delivery   string     `json:"delivery"`
	RetryAt    *time.Time `json:"retry_at"`
	AnsweredAt *time.Time `json:"answered_at"`
}

// opsOrderTrade is an order between two linked businesses.
type opsOrderTrade struct {
	ReadyAt     *time.Time `json:"ready_at"`
	PickedUpAt  *time.Time `json:"picked_up_at"`
	DeliveredAt *time.Time `json:"delivered_at"`
	ReceiptAt   *time.Time `json:"receipt_at"`
	ShortAt     *time.Time `json:"short_at"`
	CancelAsked *time.Time `json:"cancel_asked_at"`
	OverLimitAt *time.Time `json:"over_limit_at"`
}

// opsOrderMessage is an SMS or email to its customer since it was made.
type opsOrderMessage struct {
	Channel  string        `json:"channel"`
	Status   string        `json:"status"`
	Attempts int           `json:"attempts"`
	At       time.Time     `json:"at"`
	DoneAt   *time.Time    `json:"done_at"`
	Fault    *opsFaultKind `json:"fault"`
}

// opsOrder is GET /orders/{reference}. Each look is in the platform's
// record with the order's number and its business.
func (s *Server) opsOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ref := strings.ToUpper(strings.TrimSpace(chi.URLParam(r, "reference")))
	if len(ref) == 8 && !strings.Contains(ref, "-") {
		ref = ref[:2] + "-" + ref[2:] // AK7QX4KD, as people type AK-7QX4KD
	}
	var tenant, id uuid.UUID
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT tenant_id, order_id FROM taskiem_ops_order_of($1)`, ref).Scan(&tenant, &id)
	})
	if errors.Is(err, pgx.ErrNoRows) || len(ref) > 60 {
		writeErr(w, http.StatusNotFound, "no order has that number: type all of it, as it is on the order")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	business, err := s.opsTenantRow(ctx, tenant)
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var x *opsOrderView
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		x, err = opsOrderTx(ctx, tx, tenant, id)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var asked *time.Time
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_nudged($1, 'refunds')`, tenant).Scan(&asked); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, operatorFrom(ctx).Actor(), "order.view", x.Reference, map[string]any{"tenant": tenant})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": business, "order": x, "refund_asked_at": asked, "at": time.Now()})
}

func opsOrderTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (*opsOrderView, error) {
	x := &opsOrderView{}
	var run *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT reference, kind, status, COALESCE(stage, ''), created_at, expires_at, decided_at, COALESCE(accepted_by_itself, false), completed_at, starts_at, returned_at,
			waitlist, price_change IS NOT NULL AND status = 'price_changed', person_id IS NOT NULL OR kind = 'app', COALESCE(fulfilment, ''), forgotten_at IS NOT NULL,
			payment, total_kobo, deposit_kobo, extra_kobo, paid_kobo, paid_at, payment_url IS NOT NULL, refunded_at, part_refunded_kobo,
			CASE WHEN status = 'refund_due' THEN GREATEST(COALESCE(NULLIF(paid_kobo, 0), deposit_kobo, total_kobo) - part_refunded_kobo, 0) ELSE 0 END, run_id
		FROM storefront_orders WHERE tenant_id = $1 AND id = $2`, tenant, id).
		Scan(&x.Reference, &x.Kind, &x.Status, &x.Stage, &x.CreatedAt, &x.ExpiresAt, &x.DecidedAt, &x.ByItself, &x.CompletedAt, &x.StartsAt, &x.ReturnedAt,
			&x.Waitlist, &x.PriceChanged, &x.InApp, &x.Fulfilment, &x.Forgotten,
			&x.Payment, &x.TotalKobo, &x.DepositKobo, &x.ExtraKobo, &x.PaidKobo, &x.PaidAt, &x.HasLink, &x.RefundedAt, &x.PartRefunded, &x.RefundKobo, &run); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `SELECT count(*), count(paid_at), count(refund_due_at), COALESCE(sum(amount_kobo) FILTER (WHERE refund_due_at IS NOT NULL), 0)
		FROM storefront_order_share_links WHERE tenant_id = $1 AND order_id = $2`, tenant, id).Scan(&x.Shares.Count, &x.Shares.Paid, &x.Shares.LateCount, &x.Shares.LateKobo); err != nil {
		return nil, err
	}
	var err error
	if x.Payments, err = opsRows[opsOrderPayment](ctx, tx, `SELECT p.created_at, p.amount_kobo, p.how, EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)
		FROM storefront_order_payments p WHERE p.tenant_id = $1 AND p.order_id = $2 AND p.undoes IS NULL ORDER BY p.created_at LIMIT 100`, tenant, id); err != nil {
		return nil, err
	}
	if x.Refunds, err = opsRows[opsOrderRefund](ctx, tx, `SELECT created_at, amount_kobo, 'item', status, how, done_at FROM order_part_refunds WHERE tenant_id = $1 AND order_id = $2
		UNION ALL SELECT created_at, amount_kobo, 'payment', status, '', finished_at FROM payments WHERE tenant_id = $1 AND refund_order = $3 AND NOT personal
		ORDER BY 1 LIMIT 100`, tenant, id, x.Reference); err != nil {
		return nil, err
	}
	if x.Deliveries, err = opsRows[opsOrderDelivery](ctx, tx, `SELECT status, offered_at, expires_at, accepted_at, picked_up_at, arrived_at, delivered_at, finished_at, failed_at, COALESCE(failed_reason, ''),
			fee_kobo, COALESCE(paid_how, ''), proof IS NOT NULL OR proof_signature IS NOT NULL OR EXISTS (SELECT 1 FROM delivery_proofs f WHERE f.delivery_id = deliveries.id)
		FROM deliveries WHERE tenant_id = $1 AND (order_id = $2 OR link_order_id = $2) ORDER BY COALESCE(offered_at, created_at) DESC LIMIT 20`, tenant, id); err != nil {
		return nil, err
	}
	if x.Steps, err = opsRows[opsOrderStep](ctx, tx, `SELECT status, at, CASE WHEN by LIKE 'user:%' OR by LIKE 'member:%' OR by LIKE 'key:%' THEN 'person' WHEN by LIKE 'customer%' OR by LIKE 'person:%' THEN 'customer'
			WHEN COALESCE(by, '') = '' THEN '' ELSE 'itself' END
		FROM storefront_order_steps WHERE tenant_id = $1 AND order_id = $2 ORDER BY at, id LIMIT 100`, tenant, id); err != nil {
		return nil, err
	}
	desk, err := opsRows[opsOrderDesk](ctx, tx, `SELECT state, holder IS NOT NULL, attempts, call_at, call_why, CASE WHEN released_at IS NULL THEN hold ELSE '' END, delivery, retry_at, answered_at
		FROM desk_orders WHERE tenant_id = $1 AND order_id = $2`, tenant, id)
	if err != nil {
		return nil, err
	}
	if len(desk) > 0 {
		x.Desk = &desk[0]
	}
	trade, err := opsRows[opsOrderTrade](ctx, tx, `SELECT ready_at, picked_up_at, delivered_at, receipt_at, short_at, cancel_asked_at, over_limit_at FROM link_orders WHERE tenant_id = $1 AND order_id = $2`, tenant, id)
	if err != nil {
		return nil, err
	}
	if len(trade) > 0 {
		x.Trade = &trade[0]
	}
	// A message has no order's number: those to its customer since it was made.
	rows, err := tx.Query(ctx, `SELECT m.channel, m.status, m.attempts, m.created_at, m.finished_at, COALESCE(m.last_error, '') FROM platform_messages m
		JOIN storefront_orders o ON o.tenant_id = m.tenant_id AND o.subject_id = m.subject_id
		WHERE m.tenant_id = $1 AND o.id = $2 AND o.subject_id <> '' AND m.created_at >= o.created_at ORDER BY m.created_at DESC LIMIT 20`, tenant, id)
	if err != nil {
		return nil, err
	}
	x.Messages, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (m opsOrderMessage, err error) {
		var said string
		err = row.Scan(&m.Channel, &m.Status, &m.Attempts, &m.At, &m.DoneAt, &said)
		if m.Status != "sent" && m.Status != "dropped" {
			m.Fault = opsTextFault(said)
		}
		return m, err
	})
	if err != nil {
		return nil, err
	}
	x.Messages = nonNil(x.Messages)
	if run != nil {
		if x.Run, err = opsRunTx(ctx, tx, *run); err != nil {
			return nil, err
		}
		x.RunGone = x.Run == nil
	}
	return x, nil
}

// --- refunds businesses owe ---

const opsRefundsPage = 50

type opsRefundsOwed struct {
	Tenant  uuid.UUID  `json:"tenant_id"`
	Name    string     `json:"tenant_name"`
	Status  string     `json:"tenant_status"`
	Owed    int64      `json:"owed"`
	Kobo    int64      `json:"kobo"`
	Oldest  time.Time  `json:"oldest"`
	Orders  []string   `json:"orders"` // up to 20
	AskedAt *time.Time `json:"asked_at"`
}

// opsRefunds is the businesses that owe a customer money back.
func (s *Server) opsRefunds(w http.ResponseWriter, r *http.Request) {
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if r.URL.Query().Get("offset") != "" && (err != nil || offset < 0) {
		writeErr(w, http.StatusBadRequest, "offset is a number")
		return
	}
	var list []opsRefundsOwed
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[opsRefundsOwed](r.Context(), tx, `SELECT * FROM taskiem_ops_refunds_owed($1, $2)`, opsRefundsPage+1, offset)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"businesses": nonNil(list[:min(len(list), opsRefundsPage)]), "has_more": len(list) > opsRefundsPage})
}

// opsNudgeEvery is how long staff wait before asking a business again.
const opsNudgeEvery = 24 * time.Hour

// opsRefundsRemind tells the people who settle a business's orders that
// customers wait for their money: how many, and how much. Taskiem sends no
// refund for a business.
func (s *Server) opsRefundsRemind(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var owed, kobo int64
	var business uuid.UUID
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.refunds.remind", chi.URLParam(r, "id"), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		ctx, o := r.Context(), operatorFrom(r.Context())
		business = tenant
		if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(k), 0)::bigint FROM (
				SELECT GREATEST(COALESCE(NULLIF(paid_kobo, 0), deposit_kobo, total_kobo) - part_refunded_kobo, 0) AS k FROM storefront_orders WHERE tenant_id = $1 AND status = 'refund_due'
				UNION ALL SELECT amount_kobo FROM order_part_refunds WHERE tenant_id = $1 AND status <> 'refunded') x`, tenant).Scan(&owed, &kobo); err != nil {
			return err
		}
		if owed == 0 {
			return fmt.Errorf("%w: it owes no refund now", errConflict)
		}
		if err := opsNudgeTx(ctx, tx, tenant, "refunds", o.Actor()); err != nil {
			return err
		}
		detail["owed"], detail["kobo"] = owed, kobo
		return tenantAudit(r, tx, tenant, o.Actor(), "staff.refunds_reminder", tenant.String(), map[string]any{"reason": detail["reason"], "owed": owed, "kobo": kobo})
	}) {
		return
	}
	s.background(r.Context(), "refund reminder", func(ctx context.Context) {
		amount := storefront.FormatNaira(kobo)
		s.tellHolders(ctx, business, []string{PermStorefrontManage}, "refunds:reminder:"+time.Now().UTC().Format(time.DateOnly), "/storefront/orders?status=refund_due", func(l lang.Tag) (string, string) {
			return tr(l, "order.refund_remind.title", "paid", amount), tr(l, "order.refund_remind.body", "count", strconv.FormatInt(owed, 10))
		})
	})
	writeJSON(w, http.StatusOK, map[string]any{"owed": owed, "kobo": kobo})
}

// opsNudgeTx notes that staff asked a business something, and refuses to
// ask it twice in a day.
func opsNudgeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, what, by string) error {
	var first bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_nudge($1, $2, $3, $4)`, tenant, what, by, opsNudgeEvery).Scan(&first); err != nil {
		return err
	}
	if !first {
		return fmt.Errorf("%w: it was asked less than a day ago: give it time", errConflict)
	}
	return nil
}

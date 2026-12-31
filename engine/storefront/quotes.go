package storefront

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// Quotes (docs/spec/fronts.md §6, F7): a request for a price. The owner
// prices it (Quote); the order then waits for the customer as a changed
// price does (price_changed, with the quote as its basket and total), and
// the status page asks them to accept or decline it. Accepting takes the
// deposit at once (the order is paid at order from then on); declining
// cancels it; a quote not answered in time expires. The run waiting on
// the quote is told by the QuoteSignal.

// QuoteSignal tells a quote's run its price is set.
const QuoteSignal = "storefront.quote"

// ErrQuoteNoWayToPay is a price for a business that cannot take money
// online: accepted, it could not be paid, so it is not sent.
var ErrQuoteNoWayToPay = fmt.Errorf("%w: the customer could not pay it online. Connect Paystack, or set up your Taskiem wallet to receive money (Money), then send the price", ErrDecision)

// QuoteTerms is what a price would ask of the customer: the total, what
// they pay to accept it (all of it, or the deposit), and until when it
// stands.
type QuoteTerms struct {
	TotalKobo, DepositKobo int64
	Until                  time.Time
}

// PayKobo is what is paid to accept the price.
func (q QuoteTerms) PayKobo() int64 {
	if q.DepositKobo > 0 {
		return q.DepositKobo
	}
	return q.TotalKobo
}

// QuoteTermsTx reads what pricing a quote request at priceKobo would ask,
// or refuses as Quote would: not a quote request, priced already, a price
// out of bounds, or no way for the customer to pay.
func (o *Orders) QuoteTermsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, priceKobo int64) (Order, QuoteTerms, error) {
	var q QuoteTerms
	if priceKobo < 100 || priceKobo > 100_000_000_00 {
		return Order{}, q, fmt.Errorf("%w: a quote is ₦1 to ₦100,000,000", ErrInvalid)
	}
	ord, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, tenant, reference))
	if err != nil {
		return ord, q, err
	}
	switch {
	case ord.Kind != "quote":
		return ord, q, fmt.Errorf("%w: %s is not a quote request", ErrDecision, reference)
	case ord.Status == "price_changed":
		return ord, q, fmt.Errorf("%w: its price was sent already, and the customer has not answered yet. A price is sent once", ErrDecision)
	case ord.Status != "received":
		return ord, q, fmt.Errorf("%w: it is no longer waiting for a price. A price is sent once, to a request waiting for one", ErrDecision)
	}
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT options FROM storefront_actions WHERE id = $1`, ord.action).Scan(&raw); err != nil {
		return ord, q, err
	}
	var opts ActionOptions
	_ = json.Unmarshal(raw, &opts)
	if o.TakesMoney != nil {
		if _, ok, err := WayToPayTx(ctx, tx, opts.Connection); err != nil {
			return ord, q, err
		} else if !ok {
			return ord, q, ErrQuoteNoWayToPay
		}
	}
	days := opts.QuoteDays
	if days <= 0 {
		days = 7
	}
	q.TotalKobo, q.Until = priceKobo, o.now().Add(time.Duration(days)*24*time.Hour)
	if d := opts.Deposit(priceKobo); d > 0 && d < priceKobo {
		q.DepositKobo = d
	}
	return ord, q, nil
}

// Quote prices a quote request: priceKobo for the work, the action's
// deposit share paid on acceptance, standing for its quote_days.
func (o *Orders) Quote(ctx context.Context, tenant uuid.UUID, reference string, priceKobo int64, actor string) (Order, error) {
	var ord Order
	var until time.Time
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		var q QuoteTerms
		if ord, q, err = o.QuoteTermsTx(ctx, tx, tenant, reference, priceKobo); err != nil {
			return err
		}
		until = q.Until
		if o.TakesMoney != nil {
			// A form turned on before the Taskiem wallet took money, with no
			// connection of its own: it is paid into the wallet from now on.
			if err := o.formPaysTx(ctx, tx, ord.action); err != nil {
				return err
			}
		}
		pc := PriceChange{Basket: []Line{{ID: "quote", Name: "Quote " + reference, Quantity: 1, PriceKobo: priceKobo, LineKobo: priceKobo}}, TotalKobo: priceKobo, DepositKobo: q.DepositKobo}
		change, _ := json.Marshal(pc)
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'price_changed', price_change = $3, payment = 'at_order', expires_at = $4, decided_by = $5,
			decided_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID, change, until, actor); err != nil {
			return err
		}
		if err := audit(ctx, tx, tenant, "storefront.quote_sent", reference, map[string]any{"by": actor, "total_kobo": priceKobo, "deposit_kobo": pc.DepositKobo}); err != nil {
			return err
		}
		ord, err = o.GetOrder(ctx, tx, tenant, reference)
		return err
	})
	if err != nil {
		return ord, err
	}
	waits := o.resumeQuote(ctx, tenant, &ord)
	pay := QuoteTerms{TotalKobo: ord.PriceChange.TotalKobo, DepositKobo: ord.PriceChange.DepositKobo}.PayKobo()
	if !waits && o.Messages != nil {
		// Nothing is waiting for the price (no workflow, or one that ended
		// and cannot go on): the customer is sent it from here.
		if _, err := o.NotifySay(ctx, tenant, reference, "quote_sent", "quote:"+reference, "reference", reference,
			"total", FormatNaira(ord.PriceChange.TotalKobo), "now", FormatNaira(pay), "until", Day(until)); err != nil {
			return ord, err
		}
		return ord, nil
	}
	if o.Signal != nil {
		if _, _, err := o.Signal(ctx, tenant, "prod", QuoteSignal, reference, "quote:"+reference,
			map[string]any{"reference": reference, "status": "quoted", "total_kobo": ord.PriceChange.TotalKobo, "total": FormatNaira(ord.PriceChange.TotalKobo),
				"pay_now_kobo": pay, "pay_now": FormatNaira(pay), "until": Day(until)}); err != nil {
			return ord, err
		}
	}
	return ord, nil
}

// formPaysTx sets the connection a form that names none is paid with
// (WayToPayTx), as turning it on does.
func (o *Orders) formPaysTx(ctx context.Context, tx pgx.Tx, action uuid.UUID) error {
	var was string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(options->>'connection', '') FROM storefront_actions WHERE id = $1`, action).Scan(&was); err != nil {
		return err
	}
	now, ok, err := WayToPayTx(ctx, tx, was)
	if err != nil || !ok || now == was {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE storefront_actions SET options = jsonb_set(COALESCE(options, '{}'), '{connection}', to_jsonb($2::text)) WHERE id = $1`, action, now)
	return err
}

// resumeQuote makes sure a run waits for the price: the request's own, or,
// where that failed (nobody priced it in the time it waits), one that goes
// on from where it stopped, with what it did kept (runtime.Fork), so the
// customer is sent the quote, and later asked for the balance, as ever.
// False when none does.
func (o *Orders) resumeQuote(ctx context.Context, tenant uuid.UUID, ord *Order) bool {
	if ord.RunID == nil {
		return false
	}
	var status, env string
	var wf uuid.UUID
	var version int
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT status, environment, workflow_id, version FROM runs WHERE id = $1`, *ord.RunID).Scan(&status, &env, &wf, &version)
	}); err != nil {
		o.log().Warn("storefront: reading a quote's run", "reference", ord.Reference, "err", err)
		return false
	}
	switch status {
	case "completed", "cancelled":
		return false
	case "failed":
	default:
		return true
	}
	if o.Start == nil {
		return false
	}
	st, err := o.Start(ctx, runtime.StartRequest{TenantID: tenant, WorkflowID: wf, Version: version, Environment: env, StartedBy: "storefront:" + ord.Reference,
		TriggerID: "storefront/quote-resume", DedupKey: ord.RunID.String(), Fork: &runtime.Fork{Parent: *ord.RunID}})
	if err != nil {
		o.log().Warn("storefront: resuming a quote's run", "reference", ord.Reference, "err", err)
		return false
	}
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE storefront_orders SET run_id = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID, st.Ref.ID)
		return err
	}); err != nil {
		o.log().Warn("storefront: a quote's resumed run", "reference", ord.Reference, "err", err)
	}
	ord.RunID = &st.Ref.ID
	return true
}

// QuoteRequests are the quotes waiting for a price, oldest first.
func (o *Orders) QuoteRequests(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Order, error) {
	rows, err := tx.Query(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND kind = 'quote' AND status = 'received'
		ORDER BY created_at LIMIT 20`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Order, error) { return scanOrder(r) })
}

// QuoteDetails is what a quote request asks, from its answers.
func (o *Orders) QuoteDetails(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ord Order) (string, string) {
	rec, err := o.recordOf(ctx, tx, tenant, ord)
	if err != nil {
		return "", ""
	}
	details, _ := rec.answers["details"].(string)
	by, _ := rec.answers["needed_by"].(string)
	return details, by
}

// Custom fronts (fronts §6, F7): any front can take a form beyond its
// kind's: a question, a call-back, a quote request, or a blank form whose
// questions the owner writes. They are plain-question forms, the ones that
// need no list.

// AddableKinds are the forms AddFrontAction makes; "form" is a blank one
// (a question form with no questions of its own yet).
var AddableKinds = []string{"form", "enquiry", "callback", "quote"}

// AddFrontAction adds a form to a front, off.
func AddFrontAction(ctx context.Context, tx pgx.Tx, tenant, front uuid.UUID, kind, label string) (Action, error) {
	if !contains(AddableKinds, kind) {
		return Action{}, fmt.Errorf("%w: a front can take a blank form, a question, a call-back or a quote request", ErrInvalid)
	}
	var sf uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT storefront_id FROM storefront_fronts WHERE id = $1`, front).Scan(&sf); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Action{}, ErrNotFound
		}
		return Action{}, err
	}
	form := []byte(nil)
	slugBase := kind
	if kind == "form" {
		kind, form = "enquiry", []byte(`{"type":"object","properties":{}}`)
	}
	if label == "" {
		label = defaultLabels[kind]
		if slugBase == "form" {
			label = "Send"
		}
	}
	if r := []rune(label); len(r) > 40 || hasLink(label) {
		return Action{}, fmt.Errorf("%w: a form's label is up to 40 characters, with no links", ErrInvalid)
	}
	payment := "none"
	opts := ActionOptions{}
	if kind == "quote" {
		payment, opts = "after_accept", ActionOptions{DepositPercent: 50, QuoteDays: 7}
	}
	raw, _ := json.Marshal(opts)
	var taken []string
	rows, err := tx.Query(ctx, `SELECT slug FROM storefront_actions WHERE front_id = $1`, front)
	if err != nil {
		return Action{}, err
	}
	if taken, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		return Action{}, err
	}
	slug := slugBase
	for n := 2; contains(taken, slug); n++ {
		slug = fmt.Sprintf("%s-%d", slugBase, n)
	}
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO storefront_actions (id, storefront_id, front_id, tenant_id, kind, slug, builtin, enabled, label, payment, options, form, position)
		SELECT $1, $2, $3, $4, $5, $6, false, false, $7, $8, $9, $10, COALESCE(max(position), 0) + 1 FROM storefront_actions WHERE front_id = $3`,
		id, sf, front, tenant, kind, slug, label, payment, raw, form); err != nil {
		return Action{}, err
	}
	return Action{ID: &id, Slug: slug, FrontID: &front, Kind: kind, Label: label, Payment: payment, Options: opts}, nil
}

// SetActionForm sets a plain-question form's own questions (a JSON Schema
// object, as forms are written); nil puts back its kind's. A published
// page is checked when it is published again, so a question a live
// workflow reads cannot be dropped (§5.3).
func SetActionForm(ctx context.Context, tx pgx.Tx, id uuid.UUID, form []byte) error {
	var kind string
	if err := tx.QueryRow(ctx, `SELECT kind FROM storefront_actions WHERE id = $1`, id).Scan(&kind); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if kind != "enquiry" && kind != "callback" && kind != "quote" {
		return fmt.Errorf("%w: only a question, call-back or quote form takes questions of its own", ErrInvalid)
	}
	if len(form) > 64<<10 {
		return fmt.Errorf("%w: a form is up to 64 KB", ErrInvalid)
	}
	if err := CheckForm(form); err != nil {
		return err
	}
	for _, w := range Widgets {
		if HasWidget(form, w) {
			return fmt.Errorf("%w: a %s field needs a list; this form takes plain questions", ErrInvalid, w)
		}
	}
	var arg any
	if len(form) > 0 {
		arg = form
	}
	_, err := tx.Exec(ctx, `UPDATE storefront_actions SET form = $2 WHERE id = $1`, id, arg)
	return err
}

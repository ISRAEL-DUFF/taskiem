package storefront_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// fakePay is a payment provider that pays what the test says.
type fakePay struct {
	mu      sync.Mutex
	created map[string]storefront.PaymentRequest
	paid    map[string]bool
	// refunded counts refunds per payment; refuse makes them fail.
	refunded map[string]int
	refuse   string
	// parts are the part refunds asked for, per payment; partErr makes
	// them fail so.
	parts   map[string][]int64
	partErr error
}

func (f *fakePay) RefundPart(_ context.Context, _ uuid.UUID, _ string, ref string, kobo int64, _ string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.refuse != "" {
		return "", fmt.Errorf("paystack: %s: %w", f.refuse, effects.ErrFatal)
	}
	if f.partErr != nil {
		return "", f.partErr
	}
	if f.parts == nil {
		f.parts = map[string][]int64{}
	}
	f.parts[ref] = append(f.parts[ref], kobo)
	return "pending", nil
}

func (f *fakePay) Create(_ context.Context, _ uuid.UUID, _ string, r storefront.PaymentRequest) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.created[r.Reference] = r
	return "https://checkout.paystack.test/" + r.Reference, r.Reference, nil
}

func (f *fakePay) Verify(_ context.Context, _ uuid.UUID, _ string, ref string) (string, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.paid[ref] {
		return "paid", f.created[ref].AmountKobo, nil
	}
	return "pending", 0, nil
}

func (f *fakePay) pay(ref string) { f.mu.Lock(); f.paid[ref] = true; f.mu.Unlock() }

func (f *fakePay) Refund(_ context.Context, _ uuid.UUID, _ string, ref, _ string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.refuse != "" {
		return "", fmt.Errorf("paystack: %s: %w", f.refuse, effects.ErrFatal)
	}
	if f.refunded == nil {
		f.refunded = map[string]int{}
	}
	f.refunded[ref]++
	if f.refunded[ref] > 1 {
		return "already", nil
	}
	return "pending", nil
}

type world struct {
	t      *testing.T
	env    *rt.Env
	orders *storefront.Orders
	pay    *fakePay
	sf     storefront.Storefront
	wfs    map[string]uuid.UUID
	key    []byte
	keys   map[string]string // status keys by reference
	// payment is what book submits a booking's as ("" none).
	payment string
}

func (w *world) in(fn func(pgx.Tx) error) {
	w.t.Helper()
	if err := db.InTenantTx(context.Background(), w.env.DB.App, []uuid.UUID{w.env.Tenant}, fn); err != nil {
		w.t.Fatal(err)
	}
}

func newWorld(t *testing.T) *world {
	env := rt.New(t)
	ctx := context.Background()
	w := &world{t: t, env: env, pay: &fakePay{created: map[string]storefront.PaymentRequest{}, paid: map[string]bool{}}, wfs: map[string]uuid.UUID{}, keys: map[string]string{}}
	master := bytes.Repeat([]byte{4}, 32)
	w.key, _ = storefront.InboxKey(master)
	w.orders = &storefront.Orders{Pool: env.DB.App, Vault: env.Vault, InboxKey: w.key, Payments: w.pay, PreviewDomain: "shops.test",
		Messages: &sender.Queue{Vault: env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)},
		Start:    env.Store.Start, Signal: env.Store.DeliverSignalOnce}
	if err := env.Registry.Register(sfconn.New(w.orders)); err != nil {
		t.Fatal(err)
	}
	lib := templates.Default()
	for _, kind := range []string{"order", "enquiry"} {
		tpl, ok := lib.Get("storefront-" + kind)
		if !ok {
			t.Fatalf("no storefront-%s template", kind)
		}
		def, err := tpl.Instantiate(map[string]any{}, "Storefront "+kind)
		if err != nil {
			t.Fatal(err)
		}
		wf := env.Publish(t, string(def))
		w.wfs[kind] = wf
		w.in(func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action) VALUES ($1, $2, $3, 1, 'prod', 'storefront', $4)`,
				uuid.New(), env.Tenant, wf, kind)
			return err
		})
	}
	w.in(func(tx pgx.Tx) error {
		if _, err := storefront.Save(ctx, tx, env.Tenant, "ada-kitchen", storefront.Card{Name: "Ada's Kitchen"}, nil, storefront.Columns{}, "user:ada"); err != nil {
			return err
		}
		if _, err := storefront.SaveAction(ctx, tx, env.Tenant, storefront.Action{Kind: "order", Enabled: true, Payment: "after_accept"}); err != nil {
			return err
		}
		if _, err := storefront.SaveAction(ctx, tx, env.Tenant, storefront.Action{Kind: "enquiry", Enabled: true}); err != nil {
			return err
		}
		var err error
		w.sf, err = storefront.Publish(ctx, tx, env.Tenant, "shops.test", "user:ada", false)
		return err
	})
	return w
}

// submit writes a submission to the inbox as the public host does.
func (w *world) submit(kind, payment string, total int64) string {
	w.t.Helper()
	ref := storefront.NewReference("ada-kitchen")
	key, hash := storefront.NewStatusKey()
	w.keys[ref] = key
	sub := storefront.Submission{Kind: kind, Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567", Email: "bola@example.com"},
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 2, PriceKobo: total / 2, LineKobo: total}}, TotalKobo: total,
		Fulfilment: "pickup", Payment: payment, Channel: "direct", Submitted: time.Now(), StatusKey: key}
	return w.send(ref, hash, sub)
}

// send puts a submission in the inbox as the public host does.
func (w *world) send(ref string, hash []byte, sub storefront.Submission) string {
	w.t.Helper()
	kind := sub.Kind
	ct, err := storefront.SealSubmission(w.key, w.sf.ID, ref, sub)
	if err != nil {
		w.t.Fatal(err)
	}
	idem := make([]byte, 32)
	copy(idem, ref)
	var got *string
	if err := w.env.DB.PublicPool(w.t, 1).QueryRow(context.Background(), `SELECT taskiem_public_submit($1, $2, $3, $4, $5, $6)`,
		w.sf.ID, kind, ref, idem, hash, ct).Scan(&got); err != nil || got == nil || *got != ref {
		w.t.Fatalf("submit: %v %v", got, err)
	}
	return ref
}

func (w *world) order(ref string) storefront.Order {
	w.t.Helper()
	var o storefront.Order
	w.in(func(tx pgx.Tx) error {
		var err error
		o, err = w.orders.GetOrder(context.Background(), tx, w.env.Tenant, ref)
		return err
	})
	return o
}

func (w *world) decide(ref, step, decision string) {
	w.t.Helper()
	o := w.order(ref)
	if o.RunID == nil {
		w.t.Fatalf("%s has no run", ref)
	}
	if err := w.env.Store.DecideApproval(context.Background(), runRef(w, *o.RunID), step, decision, "owner", "whatsapp"); err != nil {
		w.t.Fatalf("decide %s %s: %v", ref, step, err)
	}
	w.env.Drain(w.t)
}

func runRef(w *world, id uuid.UUID) runtime.RunRef {
	return runtime.RunRef{ID: id, TenantID: w.env.Tenant}
}

func (w *world) messages(ref string) int {
	w.t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM platform_messages WHERE dedup_key LIKE '%:sms'`).Scan(&n); err != nil {
		w.t.Fatal(err)
	}
	return n
}

func TestOrderPaidAfterAcceptance(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	ref := w.submit("order", "after_accept", 300000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	o := w.order(ref)
	if o.Status != "received" || o.RunID == nil || o.Customer.Phone != "+2348031234567" || o.TotalKobo != 300000 {
		t.Fatalf("recorded: %+v", o)
	}
	// The customer's details are sealed at rest.
	var raw string
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT customer::text FROM storefront_orders WHERE reference = $1`, ref).Scan(&raw)
	if bytes.Contains([]byte(raw), []byte("8031234567")) || bytes.Contains([]byte(raw), []byte("Bola")) {
		t.Fatalf("customer in the clear: %s", raw)
	}
	var inbox int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM storefront_inbox`).Scan(&inbox)
	if inbox != 0 {
		t.Fatal("the inbox kept the submission")
	}
	w.env.Drain(t)

	w.decide(ref, "decide", "approved")
	o = w.order(ref)
	if o.Status != "awaiting_payment" || o.PaymentURL == "" || o.DecidedAt == nil {
		t.Fatalf("after accepting: %+v", o)
	}
	if n := w.messages(ref); n != 1 {
		t.Fatalf("the payment link was not texted: %d messages", n)
	}
	w.pay.pay(storefront.PaymentKey(o.ID))
	if err := w.orders.CheckPayments(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	if o = w.order(ref); o.Status != "paid" || o.PaidAt == nil {
		t.Fatalf("after paying: %+v", o)
	}
	w.decide(ref, "done_paid", "approved")
	if o = w.order(ref); o.Status != "completed" {
		t.Fatalf("after delivery: %+v", o)
	}
	// The link, the confirmation, and collected (busy day phase 6: a
	// step told where messages cannot change).
	if n := w.messages(ref); n != 3 {
		t.Fatalf("messages: %d, want the link, the confirmation and collected", n)
	}
}

func TestOrderDeclinedAndPaidAtOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()

	// Declined: the customer is told.
	ref := w.submit("order", "after_accept", 150000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	w.decide(ref, "decide", "rejected")
	if o := w.order(ref); o.Status != "declined" {
		t.Fatalf("%+v", o)
	}

	// Paid at once: no run until paid; then accepted and confirmed.
	w.in(func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.env.Tenant, storefront.Action{Kind: "order", Enabled: true, Payment: "at_order"})
		return err
	})
	ref = w.submit("order", "at_order", 200000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	o := w.order(ref)
	if o.Status != "awaiting_payment" || o.RunID != nil || o.ExpiresAt == nil {
		t.Fatalf("before paying: %+v", o)
	}
	req := w.pay.created[storefront.PaymentKey(o.ID)]
	if req.AmountKobo != 200000 || req.Email != "bola@example.com" || req.CallbackURL == "" || !bytes.Contains([]byte(req.CallbackURL), []byte("https://ada-kitchen.shops.test/o/"+ref+"?k=")) {
		t.Fatalf("payment page: %+v", req)
	}
	if err := w.orders.CheckPayments(ctx); err != nil {
		t.Fatal(err)
	}
	if o = w.order(ref); o.Status != "awaiting_payment" {
		t.Fatal("an unpaid order moved on")
	}
	w.pay.pay(storefront.PaymentKey(o.ID))
	if err := w.orders.CheckPayments(ctx); err != nil {
		t.Fatal(err)
	}
	if o = w.order(ref); o.Status != "received" || o.RunID == nil || o.PaidAt == nil {
		t.Fatalf("after paying: %+v", o)
	}
	w.env.Drain(t)
	w.decide(ref, "decide", "approved")
	if o = w.order(ref); o.Status != "accepted" {
		t.Fatalf("accepted: %+v", o)
	}

	// Declining an order already paid leaves a refund due.
	ref = w.submit("order", "at_order", 100000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	w.pay.pay(storefront.PaymentKey(w.order(ref).ID))
	if err := w.orders.CheckPayments(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	w.decide(ref, "decide", "rejected")
	if o = w.order(ref); o.Status != "refund_due" {
		t.Fatalf("declined after paying: %+v", o)
	}
	// The owner is asked; approving refunds it through the provider.
	w.decide(ref, "ask_refund", "approved")
	if o = w.order(ref); o.Status != "refunded" || w.pay.refunded[storefront.PaymentKey(o.ID)] != 1 {
		t.Fatalf("refunded: %+v %v", o, w.pay.refunded)
	}

	// Unpaid past its time: expired, and no run.
	ref = w.submit("order", "at_order", 100000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET expires_at = now() - interval '1 minute' WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if err := w.orders.CheckPayments(ctx); err != nil {
		t.Fatal(err)
	}
	if o = w.order(ref); o.Status != "expired" || o.RunID != nil {
		t.Fatalf("expired: %+v", o)
	}
}

func TestEnquiryAndTheConnectorsBoundaries(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	ref := w.submit("enquiry", "none", 0)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	if n := w.messages(ref); n != 1 {
		t.Fatalf("the enquiry was not acknowledged: %d", n)
	}
	w.decide(ref, "answered", "approved")
	if o := w.order(ref); o.Status != "completed" || o.Payment != "none" {
		t.Fatalf("%+v", o)
	}

	// One turned down is closed, never left New for good.
	no := w.submit("enquiry", "none", 0)
	w.drain()
	w.decide(no, "answered", "rejected")
	if o := w.order(no); o.Status != "declined" {
		t.Fatalf("a question turned down: %+v", o)
	}

	// The connector acts only inside a run, and only for the run's tenant.
	conn := sfconn.New(w.orders)
	in := map[string]any{"reference": ref, "decision": "cancel"}
	if _, err := conn.Actions["decide"].Execute(ctx, connector.Request{Input: in}); err == nil {
		t.Fatal("a decision outside a run")
	}
	other := w.env.AddTenant(t)
	octx := connector.WithCaller(ctx, connector.Caller{Tenant: other, Run: uuid.New(), Step: "x", Environment: "prod"})
	if _, err := conn.Actions["decide"].Execute(octx, connector.Request{Input: in}); !errors.Is(err, storefront.ErrNoOrder) {
		t.Fatalf("another tenant reached the order: %v", err)
	}
	if _, err := conn.Actions["notify_customer"].Execute(octx, connector.Request{Input: map[string]any{"reference": ref, "text": "hi"}}); !errors.Is(err, storefront.ErrNoOrder) {
		t.Fatalf("another tenant messaged the customer: %v", err)
	}

	// A reference an order already has is refused as taken, so the public
	// host draws another.
	_, h2 := storefront.NewStatusKey()
	ct2, _ := storefront.SealSubmission(w.key, w.sf.ID, ref, storefront.Submission{Kind: "enquiry"})
	_, err := w.env.DB.PublicPool(t, 1).Exec(ctx, `SELECT taskiem_public_submit($1, 'enquiry', $2, $3, $4, $5)`, w.sf.ID, ref, bytes.Repeat([]byte{2}, 32), h2, ct2)
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "23505" || pe.ConstraintName != "storefront_inbox_reference_key" {
		t.Fatalf("a taken reference: %v", err)
	}

	// A disabled form takes nothing.
	w.in(func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.env.Tenant, storefront.Action{Kind: "enquiry", Enabled: false})
		return err
	})
	var got *string
	key, hash := storefront.NewStatusKey()
	_ = key
	ct, _ := storefront.SealSubmission(w.key, w.sf.ID, "AD-XXXXXX", storefront.Submission{Kind: "enquiry"})
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_submit($1, 'enquiry', 'AD-XXXXXX', $2, $3, $4)`,
		w.sf.ID, bytes.Repeat([]byte{1}, 32), hash, ct).Scan(&got); err != nil || got != nil {
		t.Fatalf("a disabled form took a submission: %v %v", got, err)
	}
}

func (w *world) statusKey(ref string) string { return w.keys[ref] }

// An order delivered to one of the form's areas keeps the area and its
// fee, in its total and its run's summary (dispatch D1); the form's areas
// are named once each.
func TestOrderToADeliveryArea(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.in(func(tx pgx.Tx) error {
		if _, err := storefront.SaveAction(ctx, tx, w.env.Tenant, storefront.Action{Kind: "order", Enabled: true, Payment: "after_accept",
			Options: storefront.ActionOptions{Delivery: true, Zones: []storefront.Zone{{Name: "Yaba", FeeKobo: 200000}, {Name: "yaba", FeeKobo: 1}}}}); !errors.Is(err, storefront.ErrInvalid) {
			t.Errorf("an area twice: %v", err)
		}
		a, err := storefront.SaveAction(ctx, tx, w.env.Tenant, storefront.Action{Kind: "order", Enabled: true, Payment: "after_accept",
			Options: storefront.ActionOptions{Delivery: true, Zones: []storefront.Zone{{Name: "  Lekki  Phase 1 ", FeeKobo: 150000}, {Name: "Yaba", FeeKobo: 200000}}}})
		if err != nil {
			return err
		}
		if a.Options.Zones[0].Name != "Lekki Phase 1" {
			t.Errorf("areas %+v", a.Options.Zones)
		}
		zones, err := storefront.Zones(ctx, tx, w.env.Tenant)
		if len(zones) != 2 || zones[1].FeeKobo != 200000 {
			t.Errorf("zones %+v", zones)
		}
		return err
	})
	ref := storefront.NewReference("ada-kitchen")
	key, hash := storefront.NewStatusKey()
	w.keys[ref] = key
	w.send(ref, hash, storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567", Address: "12 Herbert Macaulay Way"},
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 2, PriceKobo: 250000, LineKobo: 500000}}, TotalKobo: 700000, Zone: "Yaba", DeliveryKobo: 200000,
		Fulfilment: "delivery", Payment: "after_accept", Channel: "direct", Submitted: time.Now(), StatusKey: key})
	var body map[string]any
	start := w.orders.Start
	w.orders.Start = func(ctx context.Context, req runtime.StartRequest) (runtime.Started, error) {
		body, _ = req.Trigger.(map[string]any)["body"].(map[string]any)
		return start(ctx, req)
	}
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	o := w.order(ref)
	if o.Zone != "Yaba" || o.DeliveryKobo != 200000 || o.TotalKobo != 700000 || o.RunID == nil {
		t.Fatalf("order %+v", o)
	}
	if body["summary"] != "2 × Jollof rice, delivery to Yaba ₦2,000" || body["zone"] != "Yaba" || body["delivery_fee"] != "₦2,000" {
		t.Errorf("body %v", body)
	}
}

// Fronts F1c (§5.3): the public host submits to an action by its id, the
// inbox and the order keep it, and the run starts from the workflow whose
// trigger names that action; a trigger deployed before its storefront had
// the action is linked to it when the action is made. An unknown action
// takes nothing.
func TestSubmitToAnActionByID(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	var action uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM storefront_actions WHERE tenant_id = $1 AND kind = 'order' AND builtin`, w.env.Tenant).Scan(&action); err != nil {
		t.Fatal(err)
	}
	var linked *uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT storefront_action_id FROM triggers WHERE workflow_id = $1`, w.wfs["order"]).Scan(&linked); err != nil ||
		linked == nil || *linked != action {
		t.Fatalf("the trigger deployed first: %v %v", linked, err)
	}
	// The published snapshot's home front names its actions by id (F1d).
	var home uuid.UUID
	var top *string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (model->'fronts'->0->'actions'->0->>'id')::uuid, model->'actions'->0->>'id' FROM storefront_snapshots
		WHERE tenant_id = $1 ORDER BY version DESC LIMIT 1`, w.env.Tenant).Scan(&home, &top); err != nil || home != action || top != nil {
		t.Fatalf("the snapshot's actions: %v %v %v", home, top, err)
	}
	submit := func(to uuid.UUID, ref string) *string {
		t.Helper()
		key, hash := storefront.NewStatusKey()
		sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
			Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 1, PriceKobo: 150000, LineKobo: 150000}}, TotalKobo: 150000,
			Fulfilment: "pickup", Payment: "after_accept", Channel: "direct", Submitted: time.Now(), StatusKey: key}
		ct, err := storefront.SealSubmission(w.key, w.sf.ID, ref, sub)
		if err != nil {
			t.Fatal(err)
		}
		idem := make([]byte, 32)
		copy(idem, ref)
		var got *string
		if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_submit_action($1, $2, $3, $4, $5)`, to, ref, idem, hash, ct).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := submit(uuid.New(), "AD-NOWHER"); got != nil {
		t.Fatalf("an unknown action took %q", *got)
	}
	ref := "AD-BYID01"
	if got := submit(action, ref); got == nil || *got != ref {
		t.Fatalf("submit: %v", got)
	}
	var inbox uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT action_id FROM storefront_inbox WHERE reference = $1`, ref).Scan(&inbox); err != nil || inbox != action {
		t.Fatalf("the inbox's action: %v %v", inbox, err)
	}
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	var kept uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT action_id FROM storefront_orders WHERE reference = $1`, ref).Scan(&kept); err != nil || kept != action {
		t.Fatalf("the order's action: %v %v", kept, err)
	}
	if o := w.order(ref); o.Status != "received" || o.RunID == nil {
		t.Fatalf("recorded: %+v", o)
	}
}

// Fronts F1e (§5.5): the answers to the action's own questions reach the
// run as trigger.answers, only the questions its form asks, sealed at
// rest; Taskiem's record of the submission is trigger.submission, and
// trigger.body is as before. The storefront's publish refuses a form that
// no longer asks what a deployed workflow reads, or names a question like
// one of Taskiem's fields.
func TestAnswersReachTheRunApart(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	var got map[string]any
	start := w.orders.Start
	w.orders.Start = func(ctx context.Context, req runtime.StartRequest) (runtime.Started, error) {
		got, _ = req.Trigger.(map[string]any)
		return start(ctx, req)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_actions SET form = '{"type": "object", "properties": {"size": {"type": "string"}}}'
		WHERE tenant_id = $1 AND kind = 'order'`, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	key, hash := storefront.NewStatusKey()
	sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola Ade", Phone: "+2348031234567"},
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 1, PriceKobo: 150000, LineKobo: 150000}}, TotalKobo: 150000,
		Fulfilment: "pickup", Payment: "after_accept", Channel: "direct", Submitted: time.Now(), StatusKey: key,
		Answers: map[string]any{"size": "large", "total": "1"}}
	ref := w.send("AD-ANSWER", hash, sub)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("no run started")
	}
	if a, _ := got["answers"].(map[string]any); len(a) != 1 || a["size"] != "large" {
		t.Fatalf("trigger.answers: %v", got["answers"])
	}
	s, _ := got["submission"].(map[string]any)
	action, _ := s["action"].(map[string]any)
	front, _ := s["front"].(map[string]any)
	customer, _ := s["customer"].(map[string]any)
	if s["reference"] != ref || action["kind"] != "order" || action["slug"] != "order" || front["slug"] != "" || customer["name"] != "Bola" ||
		customer["phone"] != "•••4567" || s["total_kobo"] != float64(150000) || !strings.Contains(s["status_link"].(string), ref) {
		t.Fatalf("trigger.submission: %v", s)
	}
	if b, _ := got["body"].(map[string]any); b["total_kobo"] != float64(150000) || b["size"] != nil {
		t.Fatalf("trigger.body: %v", b)
	}
	var raw string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT answers::text FROM storefront_orders WHERE reference = $1`, ref).Scan(&raw); err != nil || strings.Contains(raw, "large") {
		t.Fatalf("answers at rest: %q %v", raw, err)
	}

	// A workflow deployed in dev reads a question the form does not ask.
	wf := w.env.Publish(t, `{"schema":"wd/v1","id":"wf_colours","version":1,"name":"Colours","trigger":{"type":"storefront","config":{"action":"order"}},
		"steps":[{"id":"c","type":"transform","config":{"output":{"c":"=trigger.answers.colour"}}}]}`)
	w.in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action) VALUES ($1, $2, $3, 1, 'dev', 'storefront', 'order')`,
			uuid.New(), w.env.Tenant, wf)
		return err
	})
	publish := func() error {
		return db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
			_, err := storefront.Publish(ctx, tx, w.env.Tenant, "shops.test", "user:ada", false)
			return err
		})
	}
	var inUse *storefront.QuestionInUse
	if err := publish(); !errors.As(err, &inUse) || inUse.Question != "colour" || inUse.Workflow != wf || !errors.Is(err, storefront.ErrInvalid) {
		t.Fatalf("a form without the question a workflow reads: %v", err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_actions SET form = '{"type": "object", "properties": {"colour": {"type": "string"}, "total": {"type": "string"}}}'
		WHERE tenant_id = $1 AND kind = 'order'`, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	if err := publish(); err == nil || !errors.Is(err, storefront.ErrInvalid) || !strings.Contains(err.Error(), `"total"`) {
		t.Fatalf("a question named total: %v", err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_actions SET form = '{"type": "object", "properties": {"colour": {"type": "string"}}}'
		WHERE tenant_id = $1 AND kind = 'order'`, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	if err := publish(); err != nil {
		t.Fatalf("the form asks it now: %v", err)
	}
}

// Fronts F2: a copy of the order action, made for a second workflow, is
// off until switched on, which needs a workflow deployed for it; once on
// and published it is on the home front with its own slug, and a
// submission to it starts its own workflow, not the built-in form's.
func TestCopiedActionStartsItsOwnWorkflow(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	var order uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM storefront_actions WHERE tenant_id = $1 AND kind = 'order' AND builtin`, w.env.Tenant).Scan(&order); err != nil {
		t.Fatal(err)
	}
	var c storefront.CopiedAction
	w.in(func(tx pgx.Tx) error {
		var err error
		c, err = storefront.CopyAction(ctx, tx, order)
		return err
	})
	if c.Slug != "order-2" || c.Kind != "order" {
		t.Fatalf("the copy: %+v", c)
	}
	on := storefront.Action{ID: &c.ID, Enabled: true, Label: "Food delivery", Payment: "after_accept", Options: storefront.ActionOptions{Pickup: true}}
	err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.env.Tenant, on)
		return err
	})
	if !errors.Is(err, storefront.ErrNoWorkflow) {
		t.Fatalf("switched on with no workflow: %v", err)
	}
	tpl, _ := templates.Default().Get("storefront-order")
	def, err := tpl.Instantiate(map[string]any{}, "Food delivery")
	if err != nil {
		t.Fatal(err)
	}
	wf := w.env.Publish(t, string(def))
	w.in(func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action, storefront_action_id)
			VALUES ($1, $2, $3, 1, 'prod', 'storefront', 'order', $4)`, uuid.New(), w.env.Tenant, wf, c.ID); err != nil {
			return err
		}
		a, err := storefront.SaveAction(ctx, tx, w.env.Tenant, on)
		if err != nil {
			return err
		}
		if a.Builtin || !a.Enabled || a.Workflow == nil || *a.Workflow != wf || a.Slug != "order-2" {
			return fmt.Errorf("saved: %+v", a)
		}
		list, err := storefront.Actions(ctx, tx, w.env.Tenant)
		if err != nil {
			return err
		}
		if n := len(list); n != len(storefront.BuiltinKinds)+1 || list[n-1].Slug != "order-2" {
			return fmt.Errorf("the list: %+v", list)
		}
		_, err = storefront.Publish(ctx, tx, w.env.Tenant, "shops.test", "user:ada", false)
		return err
	})
	var slugs string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT string_agg(a->>'slug', ',') FROM storefront_snapshots s, jsonb_array_elements(s.model->'fronts'->0->'actions') a
		WHERE s.tenant_id = $1 AND s.version = (SELECT max(version) FROM storefront_snapshots WHERE tenant_id = $1)`, w.env.Tenant).Scan(&slugs); err != nil ||
		slugs != "order,enquiry,order-2" {
		t.Fatalf("the snapshot's actions: %q %v", slugs, err)
	}
	key, hash := storefront.NewStatusKey()
	sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 1, PriceKobo: 150000, LineKobo: 150000}}, TotalKobo: 150000,
		Fulfilment: "pickup", Payment: "after_accept", Channel: "direct", Submitted: time.Now(), StatusKey: key}
	ct, err := storefront.SealSubmission(w.key, w.sf.ID, "AD-COPY01", sub)
	if err != nil {
		t.Fatal(err)
	}
	var got *string
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_submit_action($1, 'AD-COPY01', $2, $3, $4)`, c.ID, bytes.Repeat([]byte{9}, 32), hash, ct).
		Scan(&got); err != nil || got == nil {
		t.Fatalf("submit to the copy: %v %v", got, err)
	}
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	var started uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT r.workflow_id FROM storefront_orders o JOIN runs r ON r.id = o.run_id WHERE o.reference = 'AD-COPY01'`).
		Scan(&started); err != nil || started != wf {
		t.Fatalf("the run's workflow: %v (want %v) %v", started, wf, err)
	}
	// A booking is not copied.
	var booking uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `INSERT INTO storefront_actions (storefront_id, kind, tenant_id, enabled, label, payment) VALUES ($1, 'booking', $2, false, 'Book', 'none') RETURNING id`,
		w.sf.ID, w.env.Tenant).Scan(&booking); err != nil {
		t.Fatal(err)
	}
	err = db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
		_, err := storefront.CopyAction(ctx, tx, booking)
		return err
	})
	if !errors.Is(err, storefront.ErrInvalid) {
		t.Fatalf("a booking copied: %v", err)
	}
}

// Submissions are kept for the business's retention (default 12 months)
// and then their customer's details erased (docs/spec/storefronts.md,
// Privacy): an ended order past it reads with no customer; a recent one,
// or one still open, keeps them.
func TestOrdersPastRetentionAreForgotten(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	old, recent, open := w.submit("enquiry", "none", 0), w.submit("enquiry", "none", 0), w.submit("enquiry", "none", 0)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	w.decide(old, "answered", "approved")
	w.decide(recent, "answered", "approved")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET updated_at = now() - interval '366 days' WHERE reference = ANY ($1)`, []string{old, open}); err != nil {
		t.Fatal(err)
	}
	if err := w.orders.ForgetExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if o := w.order(old); o.Customer.Phone != "" || o.Customer.Name != "" || o.Status != "completed" {
		t.Fatalf("an order past retention: %+v", o)
	}
	for _, ref := range []string{recent, open} {
		if o := w.order(ref); o.Customer.Phone != "+2348031234567" {
			t.Fatalf("%s lost its customer: %+v", ref, o)
		}
	}
	// The status link no longer opens it.
	var hash []byte
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT status_hash FROM storefront_orders WHERE reference = $1`, old).Scan(&hash)
	if len(hash) != 0 {
		t.Errorf("status hash kept: %x", hash)
	}
	// A shorter retention takes the recent one too.
	w.in(func(tx pgx.Tx) error { return storefront.SetRetention(ctx, tx, w.env.Tenant, 30) })
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET updated_at = now() - interval '31 days' WHERE reference = $1`, recent); err != nil {
		t.Fatal(err)
	}
	if err := w.orders.ForgetExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if o := w.order(recent); o.Customer.Phone != "" {
		t.Fatalf("past a 30-day retention: %+v", o)
	}
	w.in(func(tx pgx.Tx) error {
		if err := storefront.SetRetention(ctx, tx, w.env.Tenant, 7); !errors.Is(err, storefront.ErrInvalid) {
			t.Errorf("a retention of a week: %v", err)
		}
		return nil
	})
}

// On an unpaid plan an order from the page always goes on to its run, a
// campaign link's too, even one the page took just before it closed; one
// from another tool only until orders stop, and it says why not.
func TestOrdersOnAnUnpaidPlan(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.env.Store.Billing = true
	cfg, err := billing.LoadConfig("../../deploy/plans.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.Store(ctx, w.env.DB.App, cfg, "test"); err != nil {
		t.Fatal(err)
	}
	if err := (&billing.Service{Pool: w.env.DB.App, Store: w.env.Store, Config: cfg, Enabled: true}).Ensure(ctx, w.env.Tenant, "test"); err != nil {
		t.Fatal(err)
	}
	unpaid := func(days int) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE subscriptions SET status = 'degraded', past_due_since = now() - make_interval(days => $2) WHERE tenant_id = $1`, w.env.Tenant, days); err != nil {
			t.Fatal(err)
		}
		w.env.Store.ForgetLimits(w.env.Tenant)
	}
	outside := func(ref string) storefront.Order {
		t.Helper()
		var ord storefront.Order
		w.in(func(tx pgx.Tx) error {
			var err error
			ord, _, err = w.orders.PlaceOutsideTx(ctx, tx, w.env.Tenant, storefront.OutsideOrder{Source: "website", Ref: ref, Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"},
				Lines: []storefront.Line{{Name: "Jollof rice", Quantity: 1, PriceKobo: 150000}}}, "key:test")
			return err
		})
		if err := w.orders.StartOutside(ctx, w.env.Tenant, ord); err != nil {
			t.Fatal(err)
		}
		return w.order(ord.Reference)
	}
	page := func() storefront.Order {
		t.Helper()
		ref := w.submit("order", "after_accept", 300000)
		if err := w.orders.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		return w.order(ref)
	}
	unpaid(20)
	if o := page(); o.RunID == nil {
		t.Errorf("day 20, the page's order: %q", o.Note)
	}
	if o := outside("W-1"); o.RunID == nil {
		t.Errorf("day 20, the website's order: %q", o.Note)
	}
	unpaid(31)
	late := page()
	if late.RunID == nil {
		t.Errorf("day 31, an order the page took: %q", late.Note)
	}
	w.env.Drain(t)
	w.decide(late.Reference, "decide", "approved") // handed on to someone, who acts on it
	refused := outside("W-2")
	if refused.RunID != nil || refused.Note != "Not started: your Taskiem plan is unpaid." {
		t.Errorf("day 31, the website's order: %v %q", refused.RunID, refused.Note)
	}
	// Paid: the same order sent again starts, and the note goes.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE subscriptions SET status = 'active', past_due_since = NULL WHERE tenant_id = $1`, w.env.Tenant); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(w.env.Tenant)
	if err := w.orders.StartOutside(ctx, w.env.Tenant, refused); err != nil {
		t.Fatal(err)
	}
	if o := w.order(refused.Reference); o.RunID == nil || o.Note != "" {
		t.Errorf("once paid: %v %q", o.RunID, o.Note)
	}
}

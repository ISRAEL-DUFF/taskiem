package api

// Finishing a shop order (24 December 2026): what an accepted order needs
// next, one thing at a time, and never "delivered" before somebody took it
// out (engine/storefront/finish.go). An order for delivery is given to a
// rider, or the business says it is delivering it itself; one to collect
// is ready, then collected. The order workflow's last approval ("Mark it
// delivered or collected") is not asked as an Approve and Reject any more:
// each person who works the orders gets the order's card in their Taskiem
// chat (chat_page_order.go), which changes in place, and the chat apps get
// what to do next.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// finishSteps are the order workflow's approvals that finish an order.
var finishSteps = []string{"done", "done_paid"}

// offerStep is the classes workflow's approval that offers a place to
// someone on a full class's waiting list.
const offerStep = "w_ask"

func isFinishStep(step string) bool { return slices.Contains(finishSteps, step) }

// notOutSQL is the condition for an order (alias o) for delivery that
// nobody took out yet, as storefront.CanFinishTx has it.
const notOutSQL = `(o.kind IN ('order', 'app', 'chat') AND o.fulfilment = 'delivery'
	AND NOT EXISTS (SELECT 1 FROM deliveries d WHERE d.tenant_id = o.tenant_id AND d.order_id = o.id AND d.status IN ('picked_up', 'arrived', 'delivered'))
	AND NOT (o.stage = 'on_the_way' AND NOT EXISTS (SELECT 1 FROM deliveries d WHERE d.tenant_id = o.tenant_id AND d.order_id = o.id AND d.status IN ('offered', 'accepted'))))`

// finishOrderTx is the order a run's finish step is of, on the shop's own
// order workflow; nil for any other approval.
func (s *Server) finishOrderTx(ctx context.Context, tx pgx.Tx, tenant, run uuid.UUID, step string) (*storefront.Order, error) {
	if s.Orders == nil || !isFinishStep(step) {
		return nil, nil
	}
	var ref string
	err := tx.QueryRow(ctx, `SELECT o.reference FROM storefront_orders o JOIN runs r ON r.id = o.run_id
		WHERE o.tenant_id = $1 AND o.run_id = $2 AND o.kind IN ('order', 'app', 'chat')
		  AND r.workflow_id IN (SELECT t.workflow_id FROM triggers t WHERE t.type = 'storefront' AND t.storefront_action = 'order')`, tenant, run).Scan(&ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	o, err := s.Orders.GetOrder(ctx, tx, tenant, ref)
	return &o, err
}

// mayFinish refuses to approve an order's finish step while nobody has
// taken it out (a NotOutError naming the rider), whichever way the vote
// comes: the Approvals page, a button on a chat app sent before, a PIN
// form or a link.
func (s *Server) mayFinish(ctx context.Context, tenant, run uuid.UUID, step, decision string) error {
	if decision == "approved" && step == offerStep {
		// A place in a class that is still full is not offered: approving it
		// would end the request with nobody told.
		return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return storefront.CanOfferTx(ctx, tx, tenant, run)
		})
	}
	if decision != "approved" || !isFinishStep(step) || s.Orders == nil {
		return nil
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		o, err := s.finishOrderTx(ctx, tx, tenant, run, step)
		if err != nil || o == nil {
			return err
		}
		return s.nameRiderTx(ctx, tx, tenant, o.ID, storefront.CanFinishTx(ctx, tx, tenant, *o))
	})
}

// nameRiderTx gives a NotOutError the rider's name.
func (s *Server) nameRiderTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, err error) error {
	var no *storefront.NotOutError
	if !errors.As(err, &no) || no.Why == storefront.NeedsTaking || no.Why == storefront.NeedsAccepting || no.Rider != "" || !s.Dispatch.Ready() {
		return err
	}
	if d, derr := s.Dispatch.HeldTx(ctx, tx, tenant, order); derr == nil {
		no.Rider = d.Rider
	}
	return no
}

// nameRider is nameRiderTx for a refusal met outside a transaction.
func (s *Server) nameRider(ctx context.Context, tenant uuid.UUID, ref string, err error) *storefront.NotOutError {
	var no *storefront.NotOutError
	if !errors.As(err, &no) {
		return nil
	}
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		o, err := s.Orders.GetOrder(ctx, tx, tenant, ref)
		if err != nil {
			return err
		}
		_ = s.nameRiderTx(ctx, tx, tenant, o.ID, no)
		return nil
	})
	return no
}

// notOutSay is a refusal in a chat's language, with what to say instead.
func notOutSay(l lang.Tag, no *storefront.NotOutError) string {
	rider := whatsapp.SafeText(no.Rider)
	if rider == "" {
		rider = tr(l, "wa.finish.the_rider")
	}
	return tr(l, "wa.finish.not_out_"+no.Why, "ref", no.Reference, "rider", rider)
}

// finishedOrder ends an order's run after a person finished the order
// itself: its approval, still open, is answered with it.
func (s *Server) finishedOrder(ctx context.Context, tenant uuid.UUID, ref, by string) {
	if s.Store == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	var run *uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT run_id FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, ref).Scan(&run)
	}); err != nil || run == nil {
		return
	}
	for _, step := range finishSteps {
		if err := s.Store.DecideApproval(ctx, runtime.RunRef{ID: *run, TenantID: tenant}, step, "approved", by, "orders"); err != nil && !errors.Is(err, runtime.ErrNotFound) {
			s.Logger.Warn("orders: ending a finished order's run", "tenant", tenant, "reference", ref, "err", err)
		}
	}
}

// --- "I'll deliver it myself" ---

// selfError is why a business cannot take an order out itself now.
type selfError struct {
	// why: pickup, trade, asked or held (a rider's), closed, unpaid, out
	// (already).
	why, rider, status string
}

func (e *selfError) Error() string {
	who := e.rider
	if who == "" {
		who = "A rider"
	}
	switch e.why {
	case "pickup":
		return "It is for pickup."
	case "trade":
		return "It is a linked business's order: mark it on the way instead."
	case "asked":
		return who + " has been asked to take it: take it back first."
	case "held":
		return who + " has it: take it back first."
	case "out":
		return "It is already on the way."
	case "unpaid":
		return "It is not paid yet."
	}
	return "It is " + strings.ReplaceAll(e.status, "_", " ") + "."
}

// deliverSelfTx puts an order for delivery on the way with the business
// itself: no rider has it. The person taking it out is on it.
func (s *Server) deliverSelfTx(ctx context.Context, tx pgx.Tx, p *Principal, ref string) error {
	// The order first, as an offer to a rider locks it: one of the two.
	if err := tx.QueryRow(ctx, `SELECT 1 FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, p.TenantID, ref).Scan(new(int)); err != nil {
		return err
	}
	o, err := s.Orders.GetOrder(ctx, tx, p.TenantID, ref)
	if err != nil {
		return err
	}
	switch {
	case o.Kind == "trade":
		return &selfError{why: "trade"}
	case !storefront.TakenOut(o):
		return &selfError{why: "pickup"}
	}
	if err := s.noRiderTx(ctx, tx, p.TenantID, o.ID); err != nil {
		return err
	}
	if o.Status != "accepted" && o.Status != "paid" {
		return &selfError{why: "closed", status: o.Status}
	}
	if dispatch.ReadyReason(o) != "" {
		return &selfError{why: "unpaid"}
	}
	if o.Stage == orderqueue.OnTheWay {
		return &selfError{why: "out"}
	}
	if _, err := orderqueue.TakeTx(ctx, tx, p.TenantID, ref, p.UserID); err != nil {
		return err
	}
	_, err = orderqueue.MoveTx(ctx, tx, p.TenantID, ref, orderqueue.OnTheWay, p.UserID, false)
	return err
}

// noRiderTx refuses (a selfError) an order a rider was asked to take, or
// has.
func (s *Server) noRiderTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) error {
	if !s.Dispatch.Ready() {
		return nil
	}
	d, err := s.Dispatch.HeldTx(ctx, tx, tenant, order)
	switch {
	case errors.Is(err, dispatch.ErrNoDelivery):
		return nil
	case err != nil:
		return err
	case d.Status == "offered":
		return &selfError{why: "asked", rider: d.Rider}
	}
	return &selfError{why: "held", rider: d.Rider}
}

// --- what an order needs next ---

// What the card asks, one at a time.
const (
	nextGiveRider   = "give_rider"
	nextDeliverSelf = "deliver_self"
	nextReady       = "ready"
	// nextTellReady is the Orders tab's, for an order to collect whose
	// customer was not told, where no move to Ready would tell them: the
	// business does not use Ready, or the order is shown in it already.
	nextTellReady = "tell_ready"
	nextCollected = "collected"
	nextDelivered = "delivered"
	alsoAddRider  = "add_rider"
	alsoGiveOther = "give_other"
	alsoPayFee    = "pay_fee"
	// alsoForRider: marking it delivered for the rider who has it.
	alsoForRider = "delivered_for_rider"
)

// orderWants is what an order needs next, and what else can be done.
type orderWants struct {
	next string
	also []string
	self bool
}

// wantsOf is what an accepted order needs now: d the delivery it has (nil
// for none), riders whether the business has active riders to give it to,
// manages whether the person runs the storefront (the riders, their fees).
func wantsOf(o storefront.Order, d *dispatch.Delivery, riders, manages bool, set orderqueue.Settings) orderWants {
	var w orderWants
	if o.Kind != "order" && o.Kind != "app" && o.Kind != "chat" {
		return w
	}
	open := o.Status == "accepted" || o.Status == "paid"
	if !storefront.TakenOut(o) {
		switch {
		case !open:
		case o.Stage != orderqueue.Ready && o.ReadyToldAt == nil:
			// Told by the business even where Ready is not a stage it uses:
			// accepting the order promised the customer so.
			w.next = nextReady
		default:
			w.next = nextCollected
		}
		return w
	}
	if d != nil {
		switch d.Status {
		case "offered", "accepted":
			w.also = []string{alsoGiveOther}
		case "picked_up", "arrived":
			w.also = []string{alsoForRider}
		case "delivered":
			if manages && d.ConfirmedAt == nil && d.FeePaid == "" && d.FeeKobo > 0 {
				w.also = []string{alsoPayFee}
			}
		}
		return w
	}
	switch {
	case !open || dispatch.ReadyReason(o) != "":
	case o.Stage == orderqueue.OnTheWay:
		w.self, w.next = true, nextDelivered
		if riders {
			w.also = []string{nextGiveRider}
		}
	case riders:
		w.next, w.also = nextGiveRider, []string{nextDeliverSelf}
	default:
		// No rider to give it to: the business takes it out, or adds one.
		w.next = nextDeliverSelf
		if manages {
			w.also = []string{alsoAddRider}
		}
	}
	return w
}

// activeRidersTx reports whether the business has riders to give orders to.
func (s *Server) activeRidersTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	if !s.Dispatch.Ready() {
		return false, nil
	}
	var any bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM riders WHERE tenant_id = $1 AND retired_at IS NULL AND active)`, tenant).Scan(&any)
	return any, err
}

// orderWantsTx reads what one order needs next.
func (s *Server) orderWantsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, o storefront.Order, manages bool) (orderWants, *dispatch.Delivery, bool, error) {
	set, err := orderqueue.SettingsTx(ctx, tx, tenant)
	if err != nil {
		return orderWants{}, nil, false, err
	}
	riders, err := s.activeRidersTx(ctx, tx, tenant)
	if err != nil {
		return orderWants{}, nil, false, err
	}
	var d *dispatch.Delivery
	if s.Dispatch.Ready() {
		x, err := s.Dispatch.HeldTx(ctx, tx, tenant, o.ID)
		switch {
		case errors.Is(err, dispatch.ErrNoDelivery):
		case err != nil:
			return orderWants{}, nil, false, err
		default:
			d = &x
		}
	}
	return wantsOf(o, d, riders, manages, set), d, riders, nil
}

// --- the card, when an order comes to its finish step ---

// finishCard writes the order's card in the person's Taskiem chat, once,
// when their order comes to be finished: only for those who work the
// orders, at a business with chat tools on.
func (s *Server) finishCard(ctx context.Context, tenant uuid.UUID, t approvalTarget) error {
	if !isFinishStep(t.step) || s.Orders == nil {
		return nil
	}
	var ord *storefront.Order
	fresh := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		on, err := chatToolsOn(ctx, tx, tenant)
		if err != nil || !on {
			return err
		}
		if ord, err = s.finishOrderTx(ctx, tx, tenant, t.run, t.step); err != nil || ord == nil {
			return err
		}
		people, err := orderHandlers(ctx, tx, tenant)
		if err != nil || !slices.Contains(people, t.user) {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO page_order_cards (tenant_id, order_id, user_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tenant, ord.ID, t.user)
		fresh = err == nil && tag.RowsAffected() == 1
		return err
	})
	if err != nil || !fresh {
		return err
	}
	return s.keepOrderCard(ctx, tenant, *ord, t.user)
}

// finishNotice is the bell's line for an order that came to be finished:
// what it needs, opening the order. "" for any other approval.
func (s *Server) finishNotice(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, t approvalTarget) (title, body, link string, err error) {
	o, err := s.finishOrderTx(ctx, tx, tenant, t.run, t.step)
	if err != nil || o == nil {
		return "", "", "", err
	}
	w, d, _, err := s.orderWantsTx(ctx, tx, tenant, *o, false)
	if err != nil {
		return "", "", "", err
	}
	is := "is accepted"
	if o.PaidAt != nil && o.LeftKobo() == 0 {
		is = "is paid"
	}
	link = "/storefront/orders/" + o.Reference
	switch {
	case d != nil:
		return o.Reference + " " + is, d.Rider + " has been asked to take it.", link, nil
	case w.next == nextGiveRider:
		return o.Reference + " " + is + " and needs a rider", "Give it to a rider, or say you will deliver it yourself.", link, nil
	case storefront.TakenOut(*o):
		return o.Reference + " " + is + " and is for delivery", "Say when you take it out.", link, nil
	}
	return o.Reference + " " + is + " and is to be collected", "Say when it is ready.", link, nil
}

// newOrderNotice is the bell's line for an order waiting to be accepted:
// which it is and what it comes to, opening the order. "" for any other
// approval.
func (s *Server) newOrderNotice(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, t approvalTarget) (title, body, link string, err error) {
	var ref string
	var total int64
	err = tx.QueryRow(ctx, `SELECT reference, total_kobo FROM storefront_orders WHERE tenant_id = $1 AND run_id = $2 AND status = 'received'`, tenant, t.run).Scan(&ref, &total)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", nil
	}
	if err != nil {
		return "", "", "", err
	}
	return "New order " + ref + " · " + storefront.FormatNaira(total), "Open it to accept or decline.", "/storefront/orders/" + ref, nil
}

// finishMessage is what a chat app is sent when an order comes to be
// finished, in place of an Approve and Reject: what it needs next, with
// the words (and a button) that do it. False for any other approval.
func (s *Server) finishMessage(ctx context.Context, tx pgx.Tx, tenant tenantRef, t approvalTarget, l lang.Tag, prefix string) (whatsapp.Message, bool, error) {
	o, err := s.finishOrderTx(ctx, tx, tenant.ID, t.run, t.step)
	if err != nil || o == nil {
		return whatsapp.Message{}, false, err
	}
	w, d, riders, err := s.orderWantsTx(ctx, tx, tenant.ID, *o, false)
	if err != nil {
		return whatsapp.Message{}, false, err
	}
	ref := o.Reference
	kv := []string{"ref", ref, "items", whatsapp.SafeText(pageOrderItems(o.Basket)), "total", storefront.FormatNaira(o.TotalKobo)}
	var text string
	var buttons []whatsapp.Button
	cmd := "order " + strings.ToLower(ref)
	switch {
	case d != nil:
		text = tr(l, "wa.finish.with_rider", append(kv, "rider", whatsapp.SafeText(d.Rider))...)
	case w.self:
		text = tr(l, "wa.shop.on_way_sent", "ref", ref)
	case storefront.TakenOut(*o):
		id := "wa.finish.no_riders"
		if riders {
			id = "wa.finish.needs_rider"
		}
		text = tr(l, id, kv...)
		buttons = []whatsapp.Button{{ID: cmd + " on the way", Title: tr(l, "button.deliver_self")}}
	case w.next == nextCollected:
		text = tr(l, "wa.finish.collect", kv...)
		buttons = []whatsapp.Button{{ID: cmd + " collected", Title: tr(l, "button.collected")}}
	default:
		text = tr(l, "wa.finish.pickup", kv...)
		buttons = []whatsapp.Button{{ID: cmd + " ready", Title: tr(l, "button.order_ready")}}
	}
	switch left := o.LeftKobo(); {
	case left > 0:
		text += "\n\n" + tr(l, "wa.finish.part_paid", "left", storefront.FormatNaira(left))
	case o.PaidAt != nil:
		text += "\n\n" + tr(l, "wa.finish.paid")
	default:
		text += "\n\n" + tr(l, "wa.finish.not_paid")
	}
	title, _, link, err := s.finishNotice(ctx, tx, tenant.ID, t)
	if err != nil {
		return whatsapp.Message{}, false, err
	}
	tpl := whatsapp.TplAlert
	return whatsapp.Message{Text: prefix + text, Buttons: buttons, Template: &tpl, Tenant: tenant.ID,
		Vars: map[string]string{"tenant": tenant.Name, "title": title + ".", "link": strings.TrimRight(s.PublicURL, "/") + link}}, true, nil
}

// finishRequestCards turns, for a person who works the orders, the
// requests to finish an order kept in their chat (sent to them on a chat
// app) into the order's card: the first of them, unless the order has a
// card already; every other send reads "Sent to WhatsApp". So an order
// that was waiting on the old Approve and Reject has the card too.
func (s *Server) finishRequestCards(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	if s.Orders == nil || p.UserID == uuid.Nil || !p.Can(PermOrders) {
		return nil
	}
	asks := map[approvalKey][]int{}
	for i, m := range msgs {
		if m.approvalRun != nil && m.approvalStep != nil && isFinishStep(*m.approvalStep) {
			k := approvalKey{*m.approvalRun, *m.approvalStep}
			asks[k] = append(asks[k], i)
		}
	}
	if len(asks) == 0 {
		return nil
	}
	primary, err := approvalPrimaries(ctx, tx, p, asks)
	if err != nil {
		return err
	}
	_, carded, err := pageOrderShown(ctx, tx, p)
	if err != nil {
		return err
	}
	for k, idx := range asks {
		o, err := s.finishOrderTx(ctx, tx, p.TenantID, k.run, k.step)
		if errors.Is(err, storefront.ErrNoOrder) {
			continue
		}
		if err != nil {
			return err
		}
		if o == nil {
			continue
		}
		for _, i := range idx {
			m := &msgs[i]
			m.Buttons, m.approvalRun, m.approvalStep = nil, nil, nil
			if carded[k.run] || m.ID != primary[k] {
				m.Text = approvalSentLine(m.Channel)
				continue
			}
			b, _ := json.Marshal(pageOrderCard{Reference: o.Reference})
			m.Kind, m.Text = "page_order", string(b)
		}
	}
	return nil
}

// finishRefused answers a vote mayFinish refused.
func (s *Server) finishRefused(w http.ResponseWriter, r *http.Request, err error) {
	var no *storefront.NotOutError
	if errors.As(err, &no) {
		s.fail(w, r, fmt.Errorf("%w: %s", errConflict, no.Words()))
		return
	}
	s.fail(w, r, err)
}

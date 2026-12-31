package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Linked orders, business links L2 (docs/spec/business-links.md §7): a
// purchase order to a supplier that is a linked business becomes an order
// in the seller's business, and the seller's steps flow back to it. The
// seller's door is /trade-orders; the buyer's is its purchase orders
// (cancel, accept the change, All came, Not all came). The worker writes
// sent orders into sellers' businesses, raises their invoices (which L1
// mirrors as bills), and settles receipts a day after delivery.

func (s *Server) linkOrderRoutes(r chi.Router) {
	manage := s.need(PermStorefrontManage)
	// Working an order that came in is a cashier's too (order.handle);
	// placing one for a buyer is the storefront's.
	orders := s.need(PermOrders)
	r.With(orders).Get("/trade-orders", s.listTradeOrders)
	r.With(orders, s.inMyPlaces("id")).Get("/trade-orders/{id}", s.getTradeOrder)
	r.With(manage, s.tenantWide).Post("/trade-orders", s.placeTradeOrder)
	r.With(orders, s.tenantWide, s.inMyPlaces("id")).Post("/trade-orders/{id}/{step}", s.tradeOrderStep)
	r.With(manage, s.tenantWide).Put("/trade-orders/{id}/lines/{line}/item", s.setTradeLineItem)
	r.With(s.need(PermLinkManage)).Get("/links/{id}/trade", s.getLinkTrade)
	r.With(s.need(PermLinkManage), s.tenantWide).Put("/links/{id}/trade", s.putLinkTrade)
	r.With(s.need(PermLinkManage)).Get("/pay-later", s.listPayLater) // link_pay_later.go
	r.With(s.need(PermInvoiceRead)).Get("/links/{id}/statement", s.linkStatement)
	r.With(manage, s.tenantWide).Put("/stock/suppliers/{id}/link", s.linkSupplier)
	r.With(manage).Get("/stock/deliver-to", s.getDeliverTo)
	r.With(manage, s.tenantWide).Put("/stock/deliver-to", s.putDeliverTo)
	r.With(manage).Get("/stock/purchases/{id}/deliver-to", s.getPurchaseDeliverTo)
	r.With(manage, s.tenantWide).Put("/stock/purchases/{id}/deliver-to", s.putPurchaseDeliverTo)
	r.With(manage, s.tenantWide).Post("/stock/purchases/{id}/accept-change", s.acceptPurchaseChange)
	r.With(manage, s.tenantWide).Post("/stock/purchases/{id}/confirm-proposed", s.confirmProposed)
	r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/purchases/{id}/all-came", s.allCame)
	r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/purchases/{id}/not-all-came", s.notAllCame)
}

// orderErr answers a linked order's refusals with their reasons.
func orderErr(err error) error {
	if errors.Is(err, links.ErrNotFound) {
		return pgx.ErrNoRows
	}
	return billErr(err)
}

type tradeOrdersOut struct {
	Orders []links.Order `json:"orders"`
}

// listTradeOrders is GET /v1/trade-orders (?open=true for those still
// needing the business).
func (s *Server) listTradeOrders(w http.ResponseWriter, r *http.Request) {
	var out tradeOrdersOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Orders, err = links.ListOrdersTx(r.Context(), tx, r.URL.Query().Get("open") == "true", 200)
		if err != nil {
			return err
		}
		// One limited to places lists their places' orders (phase 7): an
		// order to the business at another place is left out.
		p := principalFrom(r.Context())
		if err := links.FillWaitsTx(r.Context(), tx, p.TenantID, out.Orders); err != nil {
			return err
		}
		mine, err := myPlacesTx(r.Context(), tx, p)
		if err != nil || mine == nil || len(out.Orders) == 0 {
			return err
		}
		ids := make([]uuid.UUID, 0, len(out.Orders))
		for _, o := range out.Orders {
			ids = append(ids, o.ID)
		}
		rows, err := tx.Query(r.Context(), `SELECT id FROM storefront_orders WHERE tenant_id = $1 AND id = ANY ($2) AND NOT place_id = ANY ($3)`, p.TenantID, ids, mine)
		if err != nil {
			return err
		}
		away, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		out.Orders = slices.DeleteFunc(out.Orders, func(o links.Order) bool { return slices.Contains(away, o.ID) })
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// A delivery's cash to collect and photo waited for, as on one.
	if err := s.riderOrdersFill(r.Context(), principalFrom(r.Context()).TenantID, out.Orders); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type tradeOrderOut struct {
	Order links.Order `json:"order"`
	// Said: a delivery's steps said by voice (voice_riders.go).
	Said []RiderSaidLine `json:"said,omitempty"`
}

func (s *Server) getTradeOrder(w http.ResponseWriter, r *http.Request) {
	var out tradeOrderOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.Order, err = links.GetOrderTx(r.Context(), tx, chi.URLParam(r, "id"), false); err != nil {
			return err
		}
		if out.Order.Waits, err = links.WaitsTx(r.Context(), tx, principalFrom(r.Context()).TenantID, out.Order); err != nil {
			return err
		}
		if err = links.FillLaterTx(r.Context(), tx, principalFrom(r.Context()).TenantID, &out.Order); err != nil {
			return err
		}
		if l, err := links.GetTx(r.Context(), tx, out.Order.LinkID); err == nil {
			out.Order.Connected = &l.Connected
		} else if !errors.Is(err, links.ErrNotFound) {
			return err
		}
		if out.Order.Delivery != nil && s.Store != nil {
			if out.Said, err = s.riderSaidTx(r.Context(), tx, principalFrom(r.Context()).TenantID, out.Order.ID); err != nil {
				return err
			}
		}
		if d := out.Order.Delivery; d != nil {
			// The customer last said not home: the card it left.
			if err := tx.QueryRow(r.Context(), `SELECT max(created_at) FROM link_messages WHERE tenant_id = $1 AND kind = 'card'
				AND card->>'event' = 'not_home' AND card->>'id' = $2`, principalFrom(r.Context()).TenantID, out.Order.ID.String()).Scan(&d.NotHomeAt); err != nil {
				return err
			}
		}
		// Who is on it ("I'm on it", busy day).
		if on, err := orderqueue.OnItTx(r.Context(), tx, principalFrom(r.Context()).TenantID, out.Order.OrderReference, principalFrom(r.Context()).UserID); err != nil {
			return err
		} else if on != nil {
			out.Order.OnIt = on
		}
		if err := tx.QueryRow(r.Context(), `SELECT stage FROM storefront_orders WHERE id = $1`, out.Order.ID).Scan(&out.Order.Stage); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// A delivery's customer, for the rider while they hold it.
		return s.openHeld(r.Context(), tx, principalFrom(r.Context()), &out.Order)
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	// The cash to collect at the door, and the photo waited for, while held.
	one := []links.Order{out.Order}
	if err := s.riderOrdersFill(r.Context(), principalFrom(r.Context()).TenantID, one); err != nil {
		s.fail(w, r, err)
		return
	}
	out.Order = one[0]
	writeJSON(w, http.StatusOK, out)
}

// cashierSteps are the steps working an order takes (order.handle): no
// price is set or agreed in them.
var cashierSteps = map[string]bool{links.StepAccept: true, links.StepDecline: true, links.StepReady: true, links.StepDispatched: true, links.StepDelivered: true}

// orderStepAllowed refuses, to those who work the orders without the
// storefront's say over prices (a cashier), a step that sets or agrees a
// price: a change, a cancel or keep, a short count agreed, or accepting
// lines the buyer priced.
func orderStepAllowed(p *Principal, step string, o links.Order) error {
	if p.Can(PermStorefrontManage) {
		return nil
	}
	if !cashierSteps[step] && (step != links.StepChange || !links.IsOffer(o.Lines)) {
		return fmt.Errorf("%w: %s needs %s", errForbidden, strings.ReplaceAll(step, "_", " "), PermStorefrontManage)
	}
	// A deal (phase 7): an offer is theirs to accept or counter, within
	// the floor (dealGate, before the step); a buyer's last costs are not.
	if step == links.StepAccept && !links.SellerPriced(o.Lines) && !links.IsOffer(o.Lines) {
		return fmt.Errorf("%w: the buyer priced some lines; someone who sets prices accepts it", errForbidden)
	}
	return nil
}

// tradeOrderStep is POST /v1/trade-orders/{id}/{step}: the seller accepts,
// declines, changes, readies, dispatches, delivers or cancels an order,
// keeps it when asked to cancel, or agrees the buyer's count of a short
// delivery. The buyer's purchase order follows at once.
func (s *Server) tradeOrderStep(w http.ResponseWriter, r *http.Request) {
	step := chi.URLParam(r, "step")
	// A delivery for a linked business (docs/spec/chat-riders.md): the
	// rider's steps run on the business's delivery through the door.
	if _, ok := deliveryOrderSteps[step]; ok {
		var ref links.DeliveryRef
		err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			ref, err = links.DeliveryRefTx(r.Context(), tx, chi.URLParam(r, "id"))
			return err
		})
		switch {
		case err == nil:
			s.deliveryStep(w, r, ref, step)
			return
		case !errors.Is(err, links.ErrNotFound):
			s.fail(w, r, orderErr(err))
			return
		}
	}
	if !slices.Contains(links.SellerSteps, step) {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in links.StepIn
	if r.ContentLength != 0 {
		if err := decodeBody(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	p := principalFrom(r.Context())
	if in.KeepDays > 0 && (step != links.StepAccept || !p.Can(PermStorefrontManage)) {
		s.fail(w, r, fmt.Errorf("%w: keeping a price for a buyer is for those who set prices, on accepting", errForbidden))
		return
	}
	// A counter as one total (phase 7): spread over the order's lines.
	if in.TotalKobo > 0 {
		if step != links.StepChange || len(in.Lines) > 0 {
			s.fail(w, r, fmt.Errorf("%w: a total is for a change, without lines", errBadRequest))
			return
		}
		var cur links.Order
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			cur, err = links.GetOrderTx(r.Context(), tx, chi.URLParam(r, "id"), false)
			return err
		}); err != nil {
			s.fail(w, r, orderErr(err))
			return
		}
		spread, err := links.CounterIn(cur, in.TotalKobo, in.Note)
		if err != nil {
			s.fail(w, r, orderErr(err))
			return
		}
		in = spread
	}
	// The floor (phase 7): staff below it wait for the owner, or are told.
	if err := s.dealGate(r.Context(), p, chi.URLParam(r, "id"), step, in); err != nil {
		if why, ok := isOwnerAsked(err); ok {
			writeJSON(w, http.StatusAccepted, map[string]any{"waiting": "owner", "why": why})
			return
		}
		s.fail(w, r, orderErr(err))
		return
	}
	var who string
	_ = s.tx(r, func(tx pgx.Tx) error { who = personName(r.Context(), tx, p); return nil })
	in.Who = who
	offer := false
	o, short, err := s.sellerStep(r.Context(), p.TenantID, chi.URLParam(r, "id"), step, in, actorOf(p), p.Actor(), func(tx pgx.Tx, o links.Order) error {
		if err := orderStepAllowed(p, step, o); err != nil {
			return err
		}
		offer = links.IsOffer(o.Lines)
		return auditTx(r, tx, "trade_order."+step, o.Reference, map[string]any{"order_id": o.ID, "buyer": o.Buyer})
	})
	if err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	if step == links.StepAccept && offer {
		s.diaryOrder(r.Context(), p, o.OrderReference, step, fmt.Sprintf("Agreed %s with %s on %s", invoicing.Naira(orderTotal(o.Lines)), o.BuyerName, o.OrderReference))
		if err := s.keepDealPrices(r.Context(), p, o, in.KeepDays); err != nil {
			s.Logger.Warn("deals: keeping a price", "err", err)
		}
	} else {
		s.diaryOrder(r.Context(), p, o.OrderReference, step, orderStepWords(step, o.OrderReference, o.BuyerName))
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": o, "short": short})
}

// sellerStep takes a seller's step on an order from a linked business (the
// web, the API, chat, and accepting by itself): the linked order's own
// fields and the order's own move (the storefront order's decision: its
// status, its delivery, its run) in one transaction, with audit (the
// caller's own record, which may refuse the step); then its stock lowered
// on acceptance (noted on the worker's list first, so a failure is tried
// again), and the order mirrored to the buyer at once. It answers the
// order, and the items there was too little stock of on accepting.
func (s *Server) sellerStep(ctx context.Context, tenant uuid.UUID, ref, step string, in links.StepIn, by links.Actor, actor string,
	audit func(tx pgx.Tx, o links.Order) error) (links.Order, []string, error) {
	if s.Orders == nil {
		return links.Order{}, nil, errors.New("storefront orders are not configured")
	}
	var o links.Order
	var decide string
	became := false
	var amended invoicing.Invoice
	toPay := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if step == links.StepCancel || step == links.StepAgree || step == links.StepDelivered {
			if err := links.LockPayInvoiceTx(ctx, tx, tenant, ref); err != nil {
				return err
			}
		}
		cur, err := links.GetOrderTx(ctx, tx, ref, true)
		if err != nil {
			return err
		}
		toPay = cur.Status == links.OrderToPay
		if step == links.StepAccept {
			// One order of a link is accepted at a time: a credit check
			// made for another of its orders counts this one, or waits
			// for it (links.LockCreditTx).
			if err := links.LockCreditTx(ctx, tx, tenant, cur.LinkID); err != nil {
				return err
			}
		}
		if audit != nil {
			if err := audit(tx, cur); err != nil {
				return err
			}
		}
		// What was billed and did not come, once the seller says fewer were
		// delivered or agrees the buyer's count: of an order paid before it
		// went it goes back; of any other it comes off what is still owed,
		// and what was paid already goes back.
		// Once: a count agreed already was counted then, or its invoice was
		// raised for it.
		paidNow := cur.Pay != nil && cur.Pay.PaidAt != nil
		missing := func() error {
			var err error
			if o, err = links.GetOrderTx(ctx, tx, cur.ID.String(), false); err != nil {
				return err
			}
			if paidNow {
				return links.MissingRefundsTx(ctx, tx, tenant, o)
			}
			amended, became, err = s.missingLaterTx(ctx, tx, tenant, o, actor)
			return err
		}
		if o, decide, err = links.DecideTx(ctx, tx, tenant, cur.ID.String(), step, in, by); err != nil {
			return err
		}
		if decide == "" {
			if step == links.StepAgree && cur.ShortAgreedAt == nil {
				return missing()
			}
			return nil
		}
		_, accepted, err := s.Orders.DecideTx(ctx, tx, tenant, o.OrderReference, decide, "", actor)
		if errors.Is(err, storefront.ErrDecision) {
			return fmt.Errorf("%w: %s", links.ErrState, strings.TrimPrefix(err.Error(), storefront.ErrDecision.Error()+": "))
		}
		if err != nil {
			return err
		}
		if accepted != nil {
			return links.DueStockTx(ctx, tx, tenant, o.ID)
		}
		if step == links.StepDelivered {
			return missing()
		}
		return nil
	})
	if err != nil {
		return o, nil, err
	}
	if decide == links.DecideCancel && toPay {
		// A payment of it waiting for someone's approval at the buyer's is
		// for nothing now.
		if _, err := s.withdrawPayment(ctx, o.Buyer, o.Purchase, "system:link-orders"); err != nil {
			s.warn("links: withdrawing the payment of a cancelled order", "buyer", o.Buyer, "err", err)
		}
		if o.InvoiceID != nil {
			if _, err := s.mirrorInvoice(ctx, tenant, *o.InvoiceID); err != nil {
				s.warn("links: the bill of a cancelled order (the worker tries again)", "tenant", tenant, "err", err)
			}
		}
	}
	if became {
		if err := s.Invoices.Paid(ctx, tenant, amended); err != nil {
			s.Logger.Warn("links: an invoice paid by agreeing a count", "err", err)
		}
	}
	short := []string{}
	if decide == links.DecideAccept {
		short = s.lowerLinkedStock(ctx, tenant, o.ID, o.OrderReference)
	}
	return s.mirrorLinkedOrder(ctx, tenant, o.ID), short, nil
}

// lowerLinkedStock lowers the seller's stock for a linked order accepted a
// moment ago (DecideTx, AcceptChangeTx, ConfirmProposedTx, which noted it
// on the worker's list), and takes it off the list; a failure leaves it
// there for the worker. It answers the items there was too little of.
func (s *Server) lowerLinkedStock(ctx context.Context, seller, id uuid.UUID, reference string) []string {
	short, err := s.Orders.LowerStock(ctx, seller, reference)
	if err != nil {
		s.Logger.Warn("links: lowering stock for an accepted order (the worker tries again)", "tenant", seller, "err", err)
		return []string{}
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		return links.Undue(ctx, tx, seller, "stock", id)
	}); err != nil {
		s.Logger.Warn("links: an accepted order's stock, done", "tenant", seller, "err", err)
	}
	if short == nil {
		short = []string{}
	}
	return short
}

// lowerLinkedStockLater is the worker's: the stock of an accepted linked
// order that was not lowered when it was accepted.
func (s *Server) lowerLinkedStockLater(ctx context.Context, seller, id uuid.UUID) error {
	if s.Orders == nil {
		return errors.New("storefront orders are not configured")
	}
	var o links.Order
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, err = links.GetOrderTx(ctx, tx, id.String(), false)
		if errors.Is(err, links.ErrNotFound) {
			return links.Undue(ctx, tx, seller, "stock", id)
		}
		return err
	})
	if err != nil || o.ID == uuid.Nil {
		return err
	}
	if _, err := s.Orders.LowerStock(ctx, seller, o.OrderReference); err != nil {
		return err
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		return links.Undue(ctx, tx, seller, "stock", id)
	})
}

// mirrorLinkedOrder mirrors a seller's order to its buyer's purchase order
// now (the worker would, in a few seconds), tells the buyer, and answers
// the order as it now is.
func (s *Server) mirrorLinkedOrder(ctx context.Context, seller, id uuid.UUID) links.Order {
	s.billToPay(ctx, seller, id) // to be paid now: its bill is there as it is told accepted
	var told *links.Told
	if err := s.closeBuyers(ctx, seller, id); err != nil {
		s.Logger.Warn("links: the buyer's side of a cancelled order whose link ended (the worker tries again)", "tenant", seller, "err", err)
	} else if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		told, err = links.MirrorOrderTx(ctx, tx, seller, id)
		return err
	}); err != nil {
		s.Logger.Warn("links: mirroring an order (the worker tries again)", "tenant", seller, "err", err)
	}
	s.tellOrder(ctx, told, links.StepIn{})
	var o links.Order
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, err = links.GetOrderTx(ctx, tx, id.String(), false)
		return err
	})
	return o
}

// acceptedByBuyer moves a seller's order the buyer's step accepted (its
// change, or the seller's draft) as an acceptance moves any order: its
// stock lowered (noted on the worker's list by the step, so a failure
// here is tried again), and the order mirrored.
func (s *Server) acceptedByBuyer(ctx context.Context, told *links.Told) {
	if told == nil || s.Orders == nil {
		return
	}
	var ref string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{told.Tenant}, func(tx pgx.Tx) error {
		o, err := links.GetOrderTx(ctx, tx, told.Order.String(), false)
		ref = o.OrderReference
		return err
	}); err != nil {
		s.Logger.Warn("links: reading an accepted order (the worker lowers its stock)", "err", err)
		return
	}
	s.lowerLinkedStock(ctx, told.Tenant, told.Order, ref)
	s.mirrorLinkedOrder(ctx, told.Tenant, told.Order)
}

func actorOf(p *Principal) links.Actor {
	if p.Run != uuid.Nil {
		return links.Actor{Type: "system", ID: p.Actor()}
	}
	t, id, _ := strings.Cut(p.Actor(), ":")
	if id == "" {
		return links.Actor{Type: "user", ID: t}
	}
	return links.Actor{Type: t, ID: id}
}

func (s *Server) getLinkTrade(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var out linkTradeOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		out, err = linkTradeTx(r.Context(), tx, principalFrom(r.Context()).TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// linkSupplier is PUT /v1/stock/suppliers/{id}/link: the supplier is a
// linked business (link_id), or no longer (null).
func (s *Server) linkSupplier(w http.ResponseWriter, r *http.Request) {
	if !s.purchasesReady(w) {
		return
	}
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		LinkID *uuid.UUID `json:"link_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x stock.Supplier
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.Purchases.LinkSupplierTx(r.Context(), tx, p.TenantID, id, in.LinkID, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "supplier.link", x.Name, map[string]any{"supplier_id": x.ID, "link": in.LinkID})
	}); err != nil {
		s.purchaseFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"supplier": x})
}

// purchaseAfter answers with the purchase order as it now is, read again
// in the business's own scope (the step's transaction ended in the
// other's).
func (s *Server) purchaseAfter(w http.ResponseWriter, r *http.Request, id uuid.UUID, extra map[string]any) {
	var x stock.Purchase
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = stock.PurchaseTx(r.Context(), tx, principalFrom(r.Context()).TenantID, id, false)
		if err != nil {
			return err
		}
		return stock.WaysTx(r.Context(), tx, principalFrom(r.Context()).TenantID, &x)
	}); err != nil {
		s.purchaseFail(w, r, err)
		return
	}
	out := map[string]any{"purchase": x}
	for k, v := range extra {
		out[k] = v
	}
	writeJSON(w, http.StatusOK, out)
}

// cancelLinkedPurchase cancels an order sent to a linked supplier: on both
// sides before the seller accepts it, else as a request the seller answers.
func (s *Server) cancelLinkedPurchase(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	p := principalFrom(r.Context())
	var how string
	var told *links.Told
	toPay := false
	if err := s.tx(r, func(tx pgx.Tx) error {
		x, err := stock.PurchaseTx(r.Context(), tx, p.TenantID, id, false)
		toPay = err == nil && x.SellerStatus != nil && *x.SellerStatus == links.OrderToPay
		return err
	}); err != nil {
		s.purchaseFail(w, r, err)
		return
	}
	if toPay {
		// Accepted and not paid yet: cancelled at once on both sides.
		audit := func(tx pgx.Tx) error {
			return auditTx(r, tx, "purchase.cancel", id.String(), map[string]any{"purchase_id": id, "linked": true, "to_pay": true})
		}
		var told *links.Told
		ended, err := s.closeEnded(r.Context(), p.TenantID, id, p.Actor(), audit)
		if err == nil && !ended {
			told, err = s.closeToPay(r.Context(), p.TenantID, id, false, actorOf(p), p.Actor(), audit)
		}
		if errors.Is(err, links.ErrPaying) {
			err = fmt.Errorf("%w: your payment for this order is on its way. Once it is paid you can ask to cancel, and the money comes back", errConflict)
		}
		if err != nil {
			s.fail(w, r, orderErr(err))
			return
		}
		s.tellOrder(r.Context(), told, links.StepIn{})
		s.purchaseAfter(w, r, id, map[string]any{"cancel": links.CancelDone})
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		x, err := stock.PurchaseTx(r.Context(), tx, p.TenantID, id, true)
		if err != nil {
			return err
		}
		if err := auditTx(r, tx, "purchase.cancel", x.Reference, map[string]any{"purchase_id": x.ID, "linked": true}); err != nil {
			return err
		}
		how, told, err = links.CancelOrderTx(r.Context(), tx, p.TenantID, id, actorOf(p))
		return err
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	s.tellOrder(r.Context(), told, links.StepIn{})
	s.purchaseAfter(w, r, id, map[string]any{"cancel": how})
}

// acceptPurchaseChange is POST /v1/stock/purchases/{id}/accept-change: the
// linked supplier's change taken, and the order accepted as it proposed.
func (s *Server) acceptPurchaseChange(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var told *links.Told
	if err := s.tx(r, func(tx pgx.Tx) error {
		x, err := stock.PurchaseTx(r.Context(), tx, p.TenantID, id, true)
		if err != nil {
			return err
		}
		if err := auditTx(r, tx, "purchase.accept_change", x.Reference, map[string]any{"purchase_id": x.ID}); err != nil {
			return err
		}
		told, err = links.AcceptChangeTx(r.Context(), tx, p.TenantID, id, actorOf(p))
		return err
	}); err != nil {
		s.purchaseOrOrderFail(w, r, err)
		return
	}
	s.acceptedByBuyer(r.Context(), told)
	s.tellOrder(r.Context(), told, links.StepIn{})
	s.purchaseAfter(w, r, id, nil)
}

func (s *Server) purchaseOrOrderFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, stock.ErrNoPurchase) || errors.Is(err, stock.ErrPurchase) {
		s.purchaseFail(w, r, err)
		return
	}
	s.fail(w, r, orderErr(err))
}

// allCame is POST /v1/stock/purchases/{id}/all-came: what a linked
// supplier delivered came, recorded as received, and the supplier told.
func (s *Server) allCame(w http.ResponseWriter, r *http.Request) {
	s.receiptStep(w, r, false)
}

// notAllCame is POST /v1/stock/purchases/{id}/not-all-came: what came of
// each line, by the buyer's count, recorded as received, and the
// supplier told, who agrees the count or talks to the buyer.
func (s *Server) notAllCame(w http.ResponseWriter, r *http.Request) {
	s.receiptStep(w, r, true)
}

func (s *Server) receiptStep(w http.ResponseWriter, r *http.Request, short bool) {
	if !s.purchasesReady(w) {
		return
	}
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Counts []int64 `json:"counts"`
	}
	if short {
		if err := decodeBody(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
		if in.Counts == nil {
			s.fail(w, r, fmt.Errorf("%w: say how many came of each item", errBadRequest))
			return
		}
	}
	p := principalFrom(r.Context())
	var reference, supplier string
	told, err := s.settleReceipt(r.Context(), p.TenantID, id, in.Counts, actorOf(p), p.Actor(), func(tx pgx.Tx, ref string) error {
		reference = ref
		if x, err := stock.PurchaseTx(r.Context(), tx, p.TenantID, id, false); err == nil {
			supplier = x.Supplier
		}
		return auditTx(r, tx, map[bool]string{false: "purchase.all_came", true: "purchase.not_all_came"}[short], ref, map[string]any{"purchase_id": id})
	})
	if err != nil {
		s.purchaseOrOrderFail(w, r, err)
		return
	}
	s.tellOrder(r.Context(), told, links.StepIn{Delivered: in.Counts})
	s.diaryChange(r.Context(), p, buyerStepWords(map[bool]string{false: "all_came", true: "not_all_came"}[short], reference, supplier, 0))
	s.purchaseAfter(w, r, id, nil)
}

// settleReceipt records what came of a delivered linked order (the
// seller's count, or the buyer's when short is given) and settles the
// receipt with the seller, with its stock movements, in one transaction.
// audit writes the business's own record of who did it, before
// the transaction enters the seller's side.
func (s *Server) settleReceipt(ctx context.Context, tenant, id uuid.UUID, short []int64, by links.Actor, actor string, audit func(tx pgx.Tx, ref string) error) (*links.Told, error) {
	var told *links.Told
	key := stock.LinkReceiptKey + id.String()
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		got, ref, err := links.ToReceive(ctx, tx, id, short)
		if err != nil {
			return err
		}
		if audit != nil {
			if err := audit(tx, ref); err != nil {
				return err
			}
		}
		if len(got) > 0 {
			if _, _, err = stock.ReceiveTx(ctx, tx, tenant, id, got, actor, key); err != nil {
				return err
			}
		}
		told, err = links.ReceiptTx(ctx, tx, tenant, id, links.Receipt{Short: short}, by)
		return err
	})
	if err != nil {
		return nil, err
	}
	return told, nil
}

// --- the worker ---

// LinkOrdersTick does the linked-order work due: orders to write into
// sellers' businesses, invoices to raise, receipts to settle after a day.
// It reports how many it did; one that cannot be done yet stays due.
func (s *Server) LinkOrdersTick(ctx context.Context) (int, error) {
	list, err := links.ClaimOrders(ctx, s.Store.Pool, 50)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range list {
		var err error
		switch d.Kind {
		case "order":
			err = s.writeLinkedOrder(ctx, d.Tenant, d.ID)
		case "mirror":
			s.billToPay(ctx, d.Tenant, d.ID)
			if err = s.closeBuyers(ctx, d.Tenant, d.ID); err != nil {
				break
			}
			err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.Tenant}, func(tx pgx.Tx) error {
				told, err := links.MirrorOrderTx(ctx, tx, d.Tenant, d.ID)
				if err == nil {
					defer s.tellOrder(ctx, told, links.StepIn{})
				}
				return err
			})
		case "invoice":
			err = s.raiseOrderInvoice(ctx, d.Tenant, d.ID)
		case "receipt":
			err = s.settleReceiptLater(ctx, d.Tenant, d.ID)
		case "prices":
			err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.Tenant}, func(tx pgx.Tx) error {
				return links.MirrorPricesTx(ctx, tx, d.Tenant, d.ID)
			})
		case "credit":
			err = s.creditAgain(ctx, d.Tenant, d.ID)
		case "start":
			err = s.startLinkRun(ctx, d.Tenant, d.ID)
		case "stock":
			err = s.lowerLinkedStockLater(ctx, d.Tenant, d.ID)
		case "adjust":
			err = s.adjustShort(ctx, d.Tenant, d.ID)
		case "unpaid":
			err = s.closeUnpaid(ctx, d.Tenant, d.ID)
		case "refund":
			err = s.sendOrderRefund(ctx, d.Tenant, d.ID)
		case "accept":
			err = s.acceptWaiting(ctx, d.Tenant, d.ID)
		case "blocked":
			err = s.settleBlocked(ctx, d.Tenant, d.ID)
		case "switch":
			err = s.tellOneSwitch(ctx, d.Tenant)
		}
		if err != nil {
			s.Logger.Warn("links: linked-order work", "kind", d.Kind, "tenant", d.Tenant, "id", d.ID, "err", err)
			s.copyFailed(ctx, d.Tenant, `UPDATE link_orders_due SET last_error = $1, failing_since = `+failingSince+` WHERE tenant_id = $2 AND kind = $3 AND object_id = $4`, err, d.Tenant, d.Kind, d.ID)
			continue
		}
		n++
	}
	return n, nil
}

func (s *Server) writeLinkedOrder(ctx context.Context, buyer, id uuid.UUID) error {
	if s.Orders == nil {
		return errors.New("storefront orders are not configured")
	}
	var told *links.Told
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
		var err error
		told, err = links.WriteOrderTx(ctx, tx, s.Vault, buyer, id)
		return err
	})
	if err != nil || told == nil {
		return err
	}
	// In the seller's own scope: its lines matched to its items (and its
	// prices); accepted by itself where it set that for the link; and its
	// order workflow started, as for any order.
	s.orderArrived(ctx, told, s.matchTradeItems(ctx, told.Tenant, told.Order))
	return nil
}

// readTradeOrder is a seller's order, in its scope; nil when it cannot be
// read.
func (s *Server) readTradeOrder(ctx context.Context, seller, id uuid.UUID) *links.Order {
	var o links.Order
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, err = links.GetOrderTx(ctx, tx, id.String(), false)
		return err
	}); err != nil {
		s.Logger.Warn("links: reading an order", "tenant", seller, "err", err)
		return nil
	}
	return &o
}

// orderArrived is what a new order at the seller comes to: weighed against
// the buyer's limit, accepted by itself where that is set, its workflow
// started, and the seller's people told. o is nil when it could not be read.
func (s *Server) orderArrived(ctx context.Context, told *links.Told, o *links.Order) {
	seller := told.Tenant
	// Over the buyer's credit limit (L5), it waits: flagged, not accepted
	// by itself. A check that could not be made is not a pass: the order
	// waits for a person, and says so.
	var credit links.Credit
	checked := false
	if o != nil {
		var co *links.Order
		if credit, co, _ = s.creditCheck(ctx, seller, o.OrderReference); co != nil {
			checked = true
		} else {
			s.creditUnchecked(ctx, seller, *o)
		}
	}
	if o != nil && checked && !credit.Over {
		if event := s.acceptByItself(ctx, seller, *o); event != "" {
			told.Event = event
		}
	}
	note := ""
	if o != nil {
		note = s.orderNews(ctx, seller, *o)
		if err := s.Orders.StartTrade(ctx, seller, o.OrderReference); err != nil {
			s.Logger.Warn("links: starting the order workflow", "tenant", seller, "err", err)
		}
	}
	s.tellOrder(ctx, told, links.StepIn{Note: note})
}

// orderNews is an order's items and what they come to, as the seller is
// told of it.
func (s *Server) orderNews(ctx context.Context, seller uuid.UUID, o links.Order) string {
	return linesWords(o.Lines, s.sizeParents(ctx, seller)) + ", " + storefront.FormatNaira(linesKobo(o.Lines))
}

func linesKobo(lines []links.OrderLine) int64 {
	var t int64
	for _, l := range lines {
		t += l.Quantity * l.PriceKobo
	}
	return t
}

// linesWords says an order's lines: "10 bags Rice, 5 cartons Indomie".
// A product's sizes and colours (named "Air Max 90 – 42, Black") are told
// together: "36 pairs Air Max 90 in 7 sizes and colours". parents is each
// size's product (sizeParents): only lines of one product's sizes are
// grouped, never items that merely share the start of their names.
func linesWords(lines []links.OrderLine, parents map[string]string) string {
	type group struct {
		name, full, unit string
		qty              int64
		n                int
		sized            bool
	}
	var order []string
	byKey := map[string]*group{}
	for _, l := range lines {
		key, name, sized := "\x01"+l.Item, l.Item, false
		if product := parents[l.ItemID]; product != "" && l.ItemID != "" {
			key, sized = "\x00"+product, true
			if i := strings.Index(l.Item, " – "); i > 0 {
				name = l.Item[:i]
			}
		}
		g := byKey[key]
		if g == nil {
			g = &group{name: name, full: l.Item, unit: l.Unit, sized: sized}
			byKey[key] = g
			order = append(order, key)
		}
		g.qty += l.Quantity
		g.n++
	}
	parts := make([]string, 0, len(order))
	for _, k := range order {
		g := byKey[k]
		w := (stock.Item{Unit: g.unit}).Quantity(g.qty) + " " + g.full
		if g.sized && g.n > 1 {
			w = (stock.Item{Unit: g.unit}).Quantity(g.qty) + " " + g.name + " in " + strconv.Itoa(g.n) + " " + sizesWord(g.n)
		}
		parts = append(parts, w)
	}
	return strings.Join(parts, ", ")
}

// sellerItems are a business's own catalogue items, for matching an
// order's lines; none when it keeps no stock on Taskiem.
func (s *Server) sellerItems(ctx context.Context, tenant uuid.UUID) []links.SellerItem {
	if s.Stock == nil || !s.Stock.Ready() {
		return nil
	}
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		return nil
	}
	out := make([]links.SellerItem, len(items))
	for i, it := range items {
		out[i] = links.SellerItem{ID: it.ID, Name: it.Name, Unit: it.Unit, PriceKobo: it.PriceKobo}
	}
	return out
}

// matchTradeItems matches a new order's lines to the seller's own items
// and answers the order (nil when it cannot be read).
func (s *Server) matchTradeItems(ctx context.Context, seller, order uuid.UUID) *links.Order {
	items := s.sellerItems(ctx, seller)
	var o links.Order
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, _, err = links.MatchItemsTx(ctx, tx, order.String(), items)
		return err
	})
	if err != nil {
		s.Logger.Warn("links: matching an order's items", "tenant", seller, "err", err)
		return nil
	}
	return &o
}

// raiseOrderInvoice raises the invoice for a linked order, in the seller's
// scope, to the buyer as a linked customer (so it mirrors as a bill), and
// sends it; one raised and not yet sent is sent again under the same key.
func (s *Server) raiseOrderInvoice(ctx context.Context, seller, id uuid.UUID) error {
	if s.Invoices == nil {
		return errors.New("invoices are not configured")
	}
	var invoice *uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		o, err := links.GetOrderTx(ctx, tx, id.String(), true)
		if errors.Is(err, links.ErrNotFound) {
			return links.Undue(ctx, tx, seller, "invoice", id)
		}
		if err != nil {
			return err
		}
		if o.InvoiceID != nil {
			invoice = o.InvoiceID
			return nil
		}
		if o.Status == links.OrderCancelled || o.Status == links.OrderDeclined {
			return links.Undue(ctx, tx, seller, "invoice", id)
		}
		var lines []invoicing.Line
		for _, l := range o.InvoiceLines() {
			if l.PriceKobo < 1 {
				// An invoice cannot charge a line with no price: not tried
				// again; the seller is told to raise it by hand.
				if err := links.Undue(ctx, tx, seller, "invoice", id); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET note = $2, updated_at = now() WHERE id = $1`, o.ID,
					"No invoice was raised: "+l.Item+" has no price. Raise it by hand."); err != nil {
					return err
				}
				_, err := alerts.Notify(ctx, tx, seller, alerts.Alert{Kind: alertOrderInvoice, Dedup: o.ID.String(),
					Title: "No invoice for order " + o.Reference + " from " + o.BuyerName,
					Body:  l.Item + " has no price, so the order's invoice could not be raised. Raise it by hand from the order's page.",
					Link:  "/trade-orders/" + o.ID.String()})
				return err
			}
			d := l.Item
			if l.Unit != "" {
				d += " (" + l.Unit + ")"
			}
			lines = append(lines, invoicing.Line{Description: d, Quantity: l.Quantity, UnitKobo: l.PriceKobo})
		}
		if len(lines) == 0 {
			return links.Undue(ctx, tx, seller, "invoice", id)
		}
		// The delivery the buyer chose, at the fee of its area.
		if o.DeliveryKobo > 0 {
			d := "Delivery"
			if o.Zone != "" {
				d += " to " + o.Zone
			}
			lines = append(lines, invoicing.Line{Description: d, Quantity: 1, UnitKobo: o.DeliveryKobo})
		}
		name := o.BuyerName
		if len([]rune(name)) > 120 {
			name = string([]rune(name)[:120])
		}
		d := invoicing.Draft{Customer: invoicing.Customer{Name: name, Key: links.KeyPrefix + o.Buyer.String()},
			Lines: lines, Note: "For order " + o.Reference + "."}
		if o.Status == links.OrderToPay && o.Pay != nil {
			// To be paid now: whole, by its day, never a debt.
			parts := false
			d.PayBy, d.AllowPartPayments = o.Pay.By, &parts
		}
		x, err := s.Invoices.CreateOnce(ctx, tx, seller, "link-order:"+o.ID.String(), d, "system:link-orders")
		if err != nil {
			return err
		}
		invoice = &x.ID
		return links.NoteInvoiceTx(ctx, tx, o, x.ID)
	})
	if err != nil || invoice == nil {
		return err
	}
	if _, err := s.Invoices.Send(ctx, seller, invoice.String(), "system:link-orders", "link-order:"+id.String()); err != nil && !errors.Is(err, invoicing.ErrState) {
		return err
	}
	// Fewer came than it charged, said before it was sent: that comes off now.
	var less invoicing.Invoice
	became := false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		if err := links.SetInvoiceTx(ctx, tx, seller, id, *invoice); err != nil {
			return err
		}
		if err := links.LockPayInvoiceTx(ctx, tx, seller, id.String()); err != nil {
			return err
		}
		o, err := links.GetOrderTx(ctx, tx, id.String(), true)
		if err != nil || o.Pay != nil {
			return err
		}
		less, became, err = s.missingLaterTx(ctx, tx, seller, o, "system:link-orders")
		return err
	}); err != nil {
		return err
	}
	if became {
		if err := s.Invoices.Paid(ctx, seller, less); err != nil {
			s.Logger.Warn("links: an invoice paid as what did not come was taken off it", "err", err)
		}
	}
	return nil
}

// alertOrderInvoice is the alert when a linked order's invoice could not
// be raised.
const alertOrderInvoice = "link.order_invoice"

// adjustShort is the worker's: in the buyer's scope, what it received of
// a delivery above its own count, once the seller agreed the count after
// the day (§17), taken off its stock and the order.
func (s *Server) adjustShort(ctx context.Context, buyer, id uuid.UUID) error {
	if s.Purchases == nil {
		return errors.New("purchases are not configured")
	}
	key := "link-short-" + id.String()
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
		if err := links.Undue(ctx, tx, buyer, "adjust", id); err != nil {
			return err
		}
		var short []byte
		var agreed *time.Time
		err := tx.QueryRow(ctx, `SELECT short, short_agreed_at FROM purchase_orders WHERE id = $1`, id).Scan(&short, &agreed)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (short == nil || agreed == nil) {
			return nil
		}
		if err != nil {
			return err
		}
		var counts []int64
		if err := json.Unmarshal(short, &counts); err != nil {
			return err
		}
		_, _, err = stock.AdjustShortTx(ctx, tx, buyer, id, counts, "system:link-orders", key)
		return err
	})
	if err != nil {
		return err
	}
	return nil
}

// settleReceiptLater settles a delivery's receipt from the seller's count,
// a day after it, when the buyer said neither All came nor Not all came.
func (s *Server) settleReceiptLater(ctx context.Context, buyer, id uuid.UUID) error {
	told, err := s.settleReceipt(ctx, buyer, id, nil, links.Actor{Type: "system", ID: "link-orders"}, "system:link-orders", nil)
	if errors.Is(err, links.ErrState) || errors.Is(err, links.ErrNotFound) {
		return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
			return links.Undue(ctx, tx, buyer, "receipt", id)
		})
	}
	if err != nil {
		return err
	}
	if told != nil {
		told.ByItself = true
	}
	s.tellOrder(ctx, told, links.StepIn{})
	s.tellTakenByItself(ctx, buyer, id)
	return nil
}

// tellTakenByItself tells the buyer's people that their supplier's count of
// a delivery was taken, as nobody said what came within the day: they may
// still say that not all of it did.
func (s *Server) tellTakenByItself(ctx context.Context, buyer, id uuid.UUID) {
	s.background(ctx, "linked order taken by itself", func(ctx context.Context) {
		var x stock.Purchase
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
			var err error
			x, err = stock.PurchaseTx(ctx, tx, buyer, id, false)
			return err
		}); err != nil {
			s.Logger.Warn("links: reading an order taken by itself", "tenant", buyer, "err", err)
			return
		}
		args := []string{"reference", x.Reference, "supplier", whatsapp.SafeText(x.Supplier)}
		// Who records what came, as when it was delivered.
		s.tellHolders(ctx, buyer, []string{PermTableEdit}, "order:"+x.Reference+":taken", "/purchases/"+id.String(), func(l lang.Tag) (string, string) {
			return tr(l, "order.link.taken_title", args...), tr(l, "order.link.taken", args...)
		})
	})
}

// --- telling people ---

// tellOrder tells the other side's people what a step did to an order, in
// the bell and in chat, in their own scope.
func (s *Server) tellOrder(ctx context.Context, t *links.Told, in links.StepIn) {
	if t == nil {
		return
	}
	link := "/purchases/" + t.Purchase.String()
	if sellerTold(t.Event) {
		link = "/trade-orders/" + t.Order.String()
	}
	told := *t
	s.background(ctx, "linked order", func(ctx context.Context) {
		var sent func(channel, addr, id string)
		if card := s.orderCards(ctx, told); card != uuid.Nil {
			sent = s.keepSent(ctx, told.Tenant, told.Link, card)
		}
		note := in.Note
		if note == "" || told.Event == "change" || told.Event == "delivered" || told.Event == "short" {
			note = s.orderNote(ctx, told, in)
		}
		// The seller's side is told whoever works the orders (a cashier
		// too); the buyer's purchasing stays the storefront's.
		perms := []string{PermStorefrontManage}
		if sellerTold(told.Event) {
			perms = []string{PermOrders}
		}
		if told.Event == "delivered" {
			perms = []string{PermTableEdit} // who records what came
		}
		// The seller's counter to an offer (phase 7) is told as a deal.
		words := "order.link." + told.Event
		// To be paid now: its payment's own words, and the other side told
		// too where it is news to both (link_pay_now.go).
		pay := s.payNowTold(ctx, told)
		words = pay.words(told.Event, words)
		if told.Event == "change" {
			if deal, ok := s.sellerCounterNote(ctx, told); ok {
				words, note = "order.link.seller_countered", deal
			}
		}
		if told.ByItself && words == "order.link.received" {
			words = "order.link.received_auto" // nobody there said so
		}
		if words == "order.link.to_pay" {
			s.tellToPay(ctx, told, pay, link, sent) // chat_order_pay.go
			return
		}
		s.tellHoldersSent(ctx, told.Tenant, perms, "order:"+told.Reference+":"+told.Event, link, func(l lang.Tag) (string, string) {
			n := whatsapp.SafeText(note)
			if told.Event == "ordered" && pay != nil {
				// The message puts its own full stop after the note.
				n = strings.TrimSuffix(strings.TrimSpace(n+". "+tr(l, "order.link.pays_now_note")), ".")
			}
			body := strings.TrimSpace(tr(l, words, pay.args(l, "from", whatsapp.SafeText(told.From), "reference", told.Reference, "note", n)...))
			if pay.missingBack(told.Event) {
				body += " " + tr(l, "order.link.missing_back_note", pay.args(l)...)
			}
			return tr(l, pay.title(words), pay.args(l, "from", told.From, "reference", told.Reference)...), body
		}, func(l lang.Tag) []whatsapp.Button { return orderButtons(l, told) }, sent)
		s.tellPayNowOther(ctx, told, pay)
	})
}

// orderPrefix starts a linked order's buttons in chat: lo:<step>:<id>,
// the seller's order for accept and decline, the buyer's purchase order
// for all_came.
const orderPrefix = "lo:"

// orderButtons are the buttons a linked order's message carries: Accept
// and Decline on a new order, All came on a delivery.
func orderButtons(l lang.Tag, t links.Told) []whatsapp.Button {
	switch t.Event {
	case "ordered", "offered", "countered":
		return []whatsapp.Button{
			{ID: orderPrefix + links.StepAccept + ":" + t.Order.String(), Title: tr(l, "order.link.button_accept")},
			{ID: orderPrefix + links.StepDecline + ":" + t.Order.String(), Title: tr(l, "order.link.button_decline")},
		}
	case "change":
		// The seller's price (a counter, phase 7): accepted with a tap, or
		// answered with "counter 750k".
		return []whatsapp.Button{{ID: orderPrefix + "accept_change:" + t.Purchase.String(), Title: tr(l, "order.link.button_accept_change")}}
	case "delivered":
		return []whatsapp.Button{{ID: orderPrefix + "all_came:" + t.Purchase.String(), Title: tr(l, "order.link.button_all_came")}}
	}
	return nil
}

// waOrderPress takes a linked order's button: Accept or Decline on a new
// order, by the seller's people; All came on a delivery, by the buyer's;
// for whichever of the person's businesses holds it.
func (s *Server) waOrderPress(ctx context.Context, c *chat, reply string) error {
	step, idText, _ := strings.Cut(strings.TrimPrefix(reply, orderPrefix), ":")
	id, err := uuid.Parse(idText)
	if err != nil || !slices.Contains([]string{links.StepAccept, links.StepDecline, "all_came", "accept_change", payByTransfer, payFromWallet}, step) {
		return c.say(ctx, s, c.t("order.link.gone"))
	}
	tenants := append([]tenantRef{c.tenant}, slices.DeleteFunc(slices.Clone(c.tenants), func(t tenantRef) bool { return t.ID == c.tenant.ID })...)
	for _, t := range tenants {
		var ref string
		var bought stock.Purchase
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
			if step != links.StepAccept && step != links.StepDecline {
				var err error
				bought, err = stock.PurchaseTx(ctx, tx, t.ID, id, false)
				ref = bought.Reference
				return err
			}
			o, err := links.GetOrderTx(ctx, tx, id.String(), false)
			ref = o.Reference
			return err
		}); errors.Is(err, links.ErrNotFound) || errors.Is(err, stock.ErrNoPurchase) {
			continue
		} else if err != nil {
			return err
		}
		if step == payByTransfer || step == payFromWallet {
			return s.waOrderPayPress(ctx, c, t, step, bought) // chat_order_pay.go
		}
		perm := PermOrders
		switch step {
		case "all_came":
			perm = PermTableEdit
		case "accept_change":
			perm = PermStorefrontManage // as POST /v1/stock/purchases/{id}/accept-change
		}
		p, err := s.principalOf(ctx, t.ID, c.p.UserID)
		if err != nil || !p.Can(perm) {
			return c.say(ctx, s, c.t("order.link.denied", "org", t.Name))
		}
		var told *links.Told
		switch step {
		case "accept_change":
			err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
				if err := waAudit(ctx, tx, c.ch.Name(), p, "purchase.accept_change", ref, map[string]any{"purchase_id": id}); err != nil {
					return err
				}
				var err error
				told, err = links.AcceptChangeTx(ctx, tx, t.ID, id, actorOf(p))
				return err
			})
			if err == nil {
				s.acceptedByBuyer(ctx, told)
			}
		case "all_came":
			told, err = s.settleReceipt(ctx, t.ID, id, nil, actorOf(p), p.Actor(), func(tx pgx.Tx, ref string) error {
				return waAudit(ctx, tx, c.ch.Name(), p, "purchase.all_came", ref, map[string]any{"purchase_id": id})
			})
		default:
			// The floor (phase 7): an accept below it waits for the owner.
			if err := s.dealGate(ctx, p, id.String(), step, links.StepIn{}); err != nil {
				if _, ok := isOwnerAsked(err); ok {
					return c.say(ctx, s, c.t("deal.owner_asked", "reference", ref))
				}
				return err
			}
			_, _, err = s.sellerStep(ctx, t.ID, id.String(), step, links.StepIn{}, actorOf(p), p.Actor(), func(tx pgx.Tx, o links.Order) error {
				if err := orderStepAllowed(p, step, o); err != nil {
					return err
				}
				return waAudit(ctx, tx, c.ch.Name(), p, "trade_order."+step, o.Reference, map[string]any{"order_id": id})
			})
		}
		switch {
		case errors.Is(err, errForbidden):
			return c.say(ctx, s, c.t("order.link.denied", "org", t.Name))
		case errors.Is(err, links.ErrState):
			return c.say(ctx, s, c.t("order.link.gone"))
		case errors.Is(err, links.ErrInvalid):
			return c.say(ctx, s, c.t("order.link.open", "reason", strings.TrimPrefix(err.Error(), links.ErrInvalid.Error()+": ")))
		case err != nil:
			return err
		}
		s.tellOrder(ctx, told, links.StepIn{})
		return c.say(ctx, s, c.t("order.link.done_"+step, "reference", ref))
	}
	return c.say(ctx, s, c.t("order.link.gone"))
}

// sellerTold reports whether an event is told to the seller (else to the
// buyer).
func sellerTold(event string) bool {
	switch event {
	case "ordered", "auto_accepted", "auto_changed", "cancelled_by_buyer", "cancelled_to_pay", "unpaid", "cancel_asked", "change_accepted", "received", "short", "confirmed", "offered", "countered":
		return true
	}
	return false
}

// orderNote says, for a change, a delivery or a short count, what the
// told side's own record now says, read in its own scope.
func (s *Server) orderNote(ctx context.Context, t links.Told, in links.StepIn) string {
	var note string
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.Tenant}, func(tx pgx.Tx) error {
		if sellerTold(t.Event) {
			o, err := links.GetOrderTx(ctx, tx, t.Order.String(), false)
			if err != nil {
				return err
			}
			if t.Event == "offered" || t.Event == "countered" {
				note = dealNote(o)
				return nil
			}
			var parts []string
			for i, l := range o.Lines {
				if i < len(o.Short) {
					parts = append(parts, fmt.Sprintf("%d %s", o.Short[i], l.Item))
				}
			}
			note = strings.Join(parts, ", ")
			return nil
		}
		x, err := stock.PurchaseTx(ctx, tx, t.Tenant, t.Purchase, false)
		if err != nil {
			return err
		}
		word := ""
		if x.SellerNote != nil {
			word = *x.SellerNote
		}
		switch t.Event {
		case "change":
			if x.Counter != nil {
				note = *x.Counter
			}
		case "delivered":
			var parts []string
			for _, l := range x.Lines {
				if l.Delivered != nil {
					parts = append(parts, fmt.Sprintf("%d %s", *l.Delivered, l.Item))
				}
			}
			note = strings.Join(parts, ", ")
			if word != "" {
				note += ". " + word
			}
		case "proposed":
			note = in.Note
		default:
			note = word
		}
		return nil
	})
	return note
}

// TradeNotify tells a linked business what the seller's order workflow
// says to the order's customer (storefront.Orders.TradeNotify): in the
// bell and chat of the buyer's people, never by SMS.
func (s *Server) TradeNotify(ctx context.Context, seller uuid.UUID, ord storefront.Order, text string) error {
	var o links.Order
	var from string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		if o, err = links.GetOrderTx(ctx, tx, ord.ID.String(), false); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, seller).Scan(&from)
	}); err != nil {
		return err
	}
	s.background(ctx, "linked order message", func(ctx context.Context) {
		s.tellHolders(ctx, o.Buyer, []string{PermStorefrontManage}, "order:"+o.Reference+":message:"+fmt.Sprint(len(text))+text[:min(len(text), 40)],
			"/purchases/"+o.Purchase.String(), func(l lang.Tag) (string, string) {
				return tr(l, "order.link.message_title", "from", from, "reference", o.Reference), whatsapp.SafeText(text)
			})
	})
	return nil
}

// deliverTo is GET and PUT /v1/stock/deliver-to: where linked suppliers
// deliver the business's orders (the address, and the number a rider
// calls); an empty address, picked up.
func (s *Server) getDeliverTo(w http.ResponseWriter, r *http.Request) {
	var d links.DeliverTo
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		d, err = links.DeliverToTx(r.Context(), tx, s.Vault, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// getPurchaseDeliverTo is GET /v1/stock/purchases/{id}/deliver-to: where
// one purchase is delivered, its own place (own true) or the business's
// default (saved objects S2).
func (s *Server) getPurchaseDeliverTo(w http.ResponseWriter, r *http.Request) {
	if !s.purchasesReady(w) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var d links.DeliverTo
	var own bool
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		d, own, err = links.PurchaseDeliverToTx(r.Context(), tx, s.Vault, principalFrom(r.Context()).TenantID, id)
		return err
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		s.fail(w, r, orderErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"address": d.Address, "phone": d.Phone, "own": own})
}

// putPurchaseDeliverTo is PUT /v1/stock/purchases/{id}/deliver-to
// {address, phone}: where one purchase from a linked supplier is delivered
// (a saved place, on the web and in the app), only before the supplier has
// it (409 after).
func (s *Server) putPurchaseDeliverTo(w http.ResponseWriter, r *http.Request) {
	if !s.purchasesReady(w) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var d links.DeliverTo
	if err := decodeBody(r, &d); err != nil {
		s.fail(w, r, err)
		return
	}
	e164, err := s.Purchases.Book.Phone(d.Phone)
	if err != nil {
		s.fail(w, r, doorPhoneErr(d.Phone))
		return
	}
	d.Phone = e164
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := links.SetPurchaseDeliverToTx(r.Context(), tx, s.Vault, p.TenantID, id, d); err != nil {
			return err
		}
		return auditTx(r, tx, "purchase.deliver_to", id.String(), map[string]any{"own": true})
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		s.fail(w, r, orderErr(err))
		return
	}
	s.getPurchaseDeliverTo(w, r)
}

func (s *Server) putDeliverTo(w http.ResponseWriter, r *http.Request) {
	if !s.purchasesReady(w) {
		return
	}
	var d links.DeliverTo
	if err := decodeBody(r, &d); err != nil {
		s.fail(w, r, err)
		return
	}
	if strings.TrimSpace(d.Address) != "" {
		e164, err := s.Purchases.Book.Phone(d.Phone)
		if err != nil {
			s.fail(w, r, doorPhoneErr(d.Phone))
			return
		}
		d.Phone = e164
	} else {
		d = links.DeliverTo{}
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := links.SetDeliverToTx(r.Context(), tx, s.Vault, p.TenantID, d, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "stock.deliver_to", p.TenantID.String(), map[string]any{"delivered": d.Address != ""})
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	s.getDeliverTo(w, r)
}

// itemsByID are a business's own catalogue items, by row id.
func (s *Server) itemsByID(ctx context.Context, tenant uuid.UUID) (map[string]stock.Item, error) {
	if s.Stock == nil || !s.Stock.Ready() {
		return nil, fmt.Errorf("%w: keep your stock on Taskiem to choose your items", errConflict)
	}
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		return nil, err
	}
	out := make(map[string]stock.Item, len(items))
	for _, it := range items {
		out[it.ID] = it
	}
	return out, nil
}

// setTradeLineItem is PUT /v1/trade-orders/{id}/lines/{line}/item: which
// of our items a new order's line is, remembered for the link's next
// orders (§17), the line taking our price.
func (s *Server) setTradeLineItem(w http.ResponseWriter, r *http.Request) {
	line, err := strconv.Atoi(chi.URLParam(r, "line"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		ItemID string `json:"item_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	items, err := s.itemsByID(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	it, ok := items[in.ItemID]
	if !ok {
		s.fail(w, r, fmt.Errorf("%w: that is not one of your items", errBadRequest))
		return
	}
	var out tradeOrderOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.Order, err = links.SetLineItemTx(r.Context(), tx, chi.URLParam(r, "id"), line, links.SellerItem{ID: it.ID, Name: it.Name, Unit: it.Unit,
			PriceKobo: it.PriceKobo}, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "trade_order.item", out.Order.Reference, map[string]any{"order_id": out.Order.ID, "line": line, "item_id": it.ID})
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// placeTradeOrder is POST /v1/trade-orders: an order we draft for a
// linked business that buys from us (a phone order, §7). It reaches the
// buyer as a purchase order to us waiting for its Confirm. Each line is
// one of our items (item_id, at its price unless one is given) or named
// with its price. With an Idempotency-Key, the same request again answers
// the order it made, and the buyer is not told twice.
func (s *Server) placeTradeOrder(w http.ResponseWriter, r *http.Request) {
	key, err := optionalKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Link  uuid.UUID `json:"link"`
		Lines []struct {
			ItemID    string `json:"item_id"`
			Item      string `json:"item"`
			Unit      string `json:"unit"`
			Quantity  int64  `json:"quantity"`
			PriceKobo *int64 `json:"price_kobo"`
		} `json:"lines"`
		Note string `json:"note"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var items map[string]stock.Item
	lines := make([]links.OrderLine, len(in.Lines))
	for i, l := range in.Lines {
		x := links.OrderLine{Item: l.Item, Unit: l.Unit, Quantity: l.Quantity}
		if l.PriceKobo != nil {
			x.PriceKobo = *l.PriceKobo
		}
		if l.ItemID != "" {
			if items == nil {
				var err error
				if items, err = s.itemsByID(r.Context(), p.TenantID); err != nil {
					s.stockFail(w, r, err)
					return
				}
			}
			it, ok := items[l.ItemID]
			if !ok {
				s.fail(w, r, fmt.Errorf("%w: line %d is not one of your items", errBadRequest, i+1))
				return
			}
			x.Item, x.Unit, x.ItemID, x.Matched = it.Name, it.Unit, it.ID, "linked"
			if l.PriceKobo == nil && it.PriceKobo != nil {
				x.PriceKobo = *it.PriceKobo
			}
		}
		lines[i] = x
	}
	var out tradeOrderOut
	var told *links.Told
	if err := s.tx(r, func(tx pgx.Tx) error {
		if key != "" {
			if o, ok, err := links.PlacedOrderTx(r.Context(), tx, p.TenantID, in.Link, key); err != nil || ok {
				out.Order = o
				return err
			}
		}
		if err := auditTx(r, tx, "trade_order.place", in.Link.String(), map[string]any{"lines": len(lines)}); err != nil {
			return err
		}
		var err error
		out.Order, told, err = links.PlaceOrderTx(r.Context(), tx, s.Vault, p.TenantID, in.Link, lines, in.Note, actorOf(p), key)
		return err
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	if told != nil {
		s.tellOrder(r.Context(), told, links.StepIn{Note: linesWords(out.Order.Lines, s.sizeParents(r.Context(), p.TenantID)) + ", " + storefront.FormatNaira(out.Order.TotalKobo)})
	}
	writeJSON(w, http.StatusCreated, out)
}

// confirmProposed is POST /v1/stock/purchases/{id}/confirm-proposed: an
// order a linked supplier drafted for us, confirmed. How each line is
// treated (what a business buys §6): lines, in order, each a treatment
// (null: as remembered or suggested), or items, in order, each one of our
// items whose stock the line adds to; neither: every line as it is. A
// line we had no memory of is remembered as confirmed. pay is how it is
// paid, now or later: confirmed to be paid now it waits for its payment,
// later it is accepted on both sides (links.ConfirmProposedTx).
func (s *Server) confirmProposed(w http.ResponseWriter, r *http.Request) {
	if !s.purchasesReady(w) {
		return
	}
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Items []string            `json:"items"`
		Lines []*stock.LineChoice `json:"lines"`
		// Pay is now or later; unsaid, as any order nobody said it of.
		Pay string `json:"pay"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var byID map[string]stock.Item
	if len(in.Items) > 0 {
		var err error
		if byID, err = s.itemsByID(r.Context(), p.TenantID); err != nil {
			s.stockFail(w, r, err)
			return
		}
		for i, x := range in.Items {
			if _, ok := byID[x]; !ok {
				s.fail(w, r, fmt.Errorf("%w: line %d is not one of your items", errBadRequest, i+1))
				return
			}
		}
	}
	var told *links.Told
	var x stock.Purchase
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = stock.PurchaseTx(r.Context(), tx, p.TenantID, id, true)
		if err != nil {
			return err
		}
		if err := auditTx(r, tx, "purchase.confirm_proposed", x.Reference, map[string]any{"purchase_id": x.ID}); err != nil {
			return err
		}
		choices := in.Lines
		if len(in.Items) > 0 {
			if len(in.Items) != len(x.Lines) {
				return fmt.Errorf("%w: say which of your items each of the %d lines is", links.ErrInvalid, len(x.Lines))
			}
			choices = make([]*stock.LineChoice, len(in.Items))
			for i, item := range in.Items {
				l, err := stock.LineOf(r.Context(), tx, p.TenantID, byID[item], x.Lines[i].Quantity, &x.Lines[i].CostKobo, p.Actor())
				if err != nil {
					return err
				}
				choices[i] = &stock.LineChoice{Treatment: l.Treatment, StockItemID: l.StockItemID, Uses: l.Uses, LabelID: x.Lines[i].LabelID}
			}
		}
		told, err = links.ConfirmProposedTx(r.Context(), tx, s.Vault, p.TenantID, id, choices, in.Pay, p.Actor(), actorOf(p))
		return err
	}); err != nil {
		s.purchaseOrOrderFail(w, r, err)
		return
	}
	if told.Event == "ordered" {
		// Neither paid now nor within a limit: the seller answers it, as an
		// order we placed ourselves.
		s.orderArrived(r.Context(), told, s.readTradeOrder(r.Context(), told.Tenant, told.Order))
	} else {
		s.acceptedByBuyer(r.Context(), told)
		s.tellOrder(r.Context(), told, links.StepIn{})
	}
	s.diaryChange(r.Context(), p, buyerStepWords("confirm", x.Reference, x.Supplier, x.TotalKobo))
	s.purchaseAfter(w, r, id, nil)
}

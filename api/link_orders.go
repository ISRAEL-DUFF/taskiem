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
	r.With(orders).Get("/trade-orders/{id}", s.getTradeOrder)
	r.With(manage, s.tenantWide).Post("/trade-orders", s.placeTradeOrder)
	r.With(orders, s.tenantWide).Post("/trade-orders/{id}/{step}", s.tradeOrderStep)
	r.With(manage, s.tenantWide).Put("/trade-orders/{id}/lines/{line}/item", s.setTradeLineItem)
	r.With(s.need(PermLinkManage)).Get("/links/{id}/trade", s.getLinkTrade)
	r.With(s.need(PermLinkManage), s.tenantWide).Put("/links/{id}/trade", s.putLinkTrade)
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
		return err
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
	var who string
	_ = s.tx(r, func(tx pgx.Tx) error { who = personName(r.Context(), tx, p); return nil })
	in.Who = who
	offer := false
	// The floor (phase 7): staff below it wait for the owner, or are
	// told. Weighed in the step's own transaction (dealFloor).
	floor := s.dealFloor(r.Context(), p, step, in)
	o, short, err := s.sellerStep(r.Context(), p.TenantID, chi.URLParam(r, "id"), step, in, actorOf(p), p.Actor(), func(tx pgx.Tx, o links.Order) error {
		if err := floor(tx, o); err != nil {
			return err
		}
		if err := orderStepAllowed(p, step, o); err != nil {
			return err
		}
		offer = links.IsOffer(o.Lines)
		return auditTx(r, tx, "trade_order."+step, o.Reference, map[string]any{"order_id": o.ID, "buyer": o.Buyer})
	}, personLeave(r.Context(), actorOf(p)))
	if why, ok := isOwnerAsked(err); ok {
		s.ownerAsked(r.Context(), p, err)
		writeJSON(w, http.StatusAccepted, map[string]any{"waiting": "owner", "why": why})
		return
	}
	if err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	if step == links.StepAccept && o.Status == links.OrderChanged {
		// At prices the buyer did not propose, the accept went to the
		// buyer as the seller's change (links.AcceptTx).
		s.diaryChange(r.Context(), p, orderStepWords(links.StepChange, o.OrderReference, o.BuyerName))
	} else if step == links.StepAccept && offer {
		s.diaryChange(r.Context(), p, fmt.Sprintf("Agreed %s with %s on %s", invoicing.Naira(orderTotal(o.Lines)), o.BuyerName, o.OrderReference))
		if err := s.keepDealPrices(r.Context(), p, o, in.KeepDays); err != nil {
			s.Logger.Warn("deals: keeping a price", "err", err)
		}
	} else {
		s.diaryChange(r.Context(), p, orderStepWords(step, o.OrderReference, o.BuyerName))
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
//
// Accepting needs the leave to (leave, asked once audit has passed, in
// the same transaction): the person's door for a person deciding
// (personLeave), the checks for an order accepted with no person
// otherwise (unattendedLeave). No other step asks for one.
func (s *Server) sellerStep(ctx context.Context, tenant uuid.UUID, ref, step string, in links.StepIn, by links.Actor, actor string,
	audit func(tx pgx.Tx, o links.Order) error, leave func(tx pgx.Tx, o links.Order) (links.Leave, error)) (links.Order, []string, error) {
	if s.Orders == nil {
		return links.Order{}, nil, errors.New("storefront orders are not configured")
	}
	var o links.Order
	var decide string
	var waits error
	became := false
	var amended invoicing.Invoice
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		cur, err := links.GetOrderTx(ctx, tx, ref, true)
		if err != nil {
			return err
		}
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
				if _, ok := isOwnerAsked(err); ok {
					// Put to the owner (dealFloor): the asking is kept
					// and the step not taken.
					o, waits = cur, err
					return nil
				}
				return err
			}
		}
		// Agreeing a short count of an order invoiced already takes what
		// was billed and did not come off the invoice.
		if step == links.StepAgree && cur.InvoiceID != nil && cur.ShortAgreedAt == nil && cur.ShortAt != nil && cur.ShortKobo() > 0 && s.Invoices != nil {
			a, err := s.Invoices.Amend(ctx, tx, tenant, cur.InvoiceID.String(), invoicing.AmendmentIn{Kind: invoicing.AmendDiscount,
				Description: "Not all came: " + cur.Reference, AmountKobo: cur.ShortKobo(), Reason: "Agreed with " + cur.BuyerName + "'s count of what came"}, actor)
			if err != nil && !errors.Is(err, invoicing.ErrState) {
				return err
			}
			became, amended = a.Became, a.Invoice
		}
		// The step's own rules, then the leave it answers for the order's
		// own move: nothing else moves a linked order.
		var moves links.Leave
		if step == links.StepAccept {
			if leave == nil {
				return fmt.Errorf("%w: an order is accepted with a leave to accept it", links.ErrState)
			}
			may, err := leave(tx, cur)
			if err != nil {
				return err
			}
			o, moves, err = links.AcceptTx(ctx, tx, tenant, may, by)
			if err != nil {
				return err
			}
		} else if o, moves, err = links.DecideTx(ctx, tx, tenant, cur.ID.String(), step, in, by); err != nil {
			return err
		}
		if decide = moves.Decision(); decide == "" {
			return nil
		}
		_, accepted, err := s.Orders.DecideTradeTx(ctx, tx, tenant, o.OrderReference, decide, "", actor, moves.Trade())
		if errors.Is(err, storefront.ErrDecision) {
			return fmt.Errorf("%w: %s", links.ErrState, strings.TrimPrefix(err.Error(), storefront.ErrDecision.Error()+": "))
		}
		if err != nil {
			return err
		}
		if accepted != nil {
			return links.DueStockTx(ctx, tx, tenant, o.ID)
		}
		return nil
	})
	if err != nil {
		return o, nil, err
	}
	if waits != nil {
		return o, nil, waits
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

// shopStockTries is how often the worker tries to take an accepted shop
// order's stock before it stops holding that stock for it.
const shopStockTries = 6

// alertShopStock is the alert when an accepted order's stock could not
// be lowered.
const alertShopStock = "stock.order_not_taken"

// lowerShopStockLater is the worker's: the stock of an accepted order
// from the business's own shop, chat or app that its accept did not
// lower. Until it is taken the order holds its stock against linked
// orders accepted with no person (links' check of what is left). A
// failure is tried again; after the last try the order is marked taken,
// with a note, and the business alerted to count the items, so an order
// whose stock cannot be lowered does not hold it for ever.
func (s *Server) lowerShopStockLater(ctx context.Context, tenant, id uuid.UUID) error {
	if s.Orders == nil {
		return errors.New("storefront orders are not configured")
	}
	var reference, status string
	var taken bool
	var tries int
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT o.reference, o.status, o.stock_taken_at IS NOT NULL,
			COALESCE((SELECT d.tries FROM link_orders_due d WHERE d.tenant_id = o.tenant_id AND d.kind = 'shop_stock' AND d.object_id = o.id), 0)
			FROM storefront_orders o WHERE o.tenant_id = $1 AND o.id = $2`, tenant, id).Scan(&reference, &status, &taken, &tries)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (taken || status != "accepted" && status != "paid") {
			reference = ""
			return links.Undue(ctx, tx, tenant, "shop_stock", id)
		}
		return err
	})
	if err != nil || reference == "" {
		return err
	}
	_, lowerErr := s.Orders.LowerStock(ctx, tenant, reference)
	if lowerErr != nil && tries < shopStockTries {
		return lowerErr
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if lowerErr != nil {
			if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET stock_taken_at = COALESCE(stock_taken_at, now()),
				note = 'Its stock could not be lowered: count the items.', updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, id); err != nil {
				return err
			}
			if _, err := alerts.Notify(ctx, tx, tenant, alerts.Alert{Kind: alertShopStock, Dedup: id.String(),
				Title: "Stock not lowered for order " + reference,
				Body:  "Order " + reference + " was accepted, and its stock could not be lowered after several tries. Count its items and correct your stock.",
				Link:  "/storefront/orders"}); err != nil {
				return err
			}
			s.Logger.Error("stock: an accepted order's stock could not be lowered", "tenant", tenant, "order", id, "err", lowerErr)
		}
		return links.Undue(ctx, tx, tenant, "shop_stock", id)
	})
}

// mirrorLinkedOrder mirrors a seller's order to its buyer's purchase order
// now (the worker would, in a few seconds), tells the buyer, and answers
// the order as it now is.
func (s *Server) mirrorLinkedOrder(ctx context.Context, seller, id uuid.UUID) links.Order {
	var told *links.Told
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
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

// personLeave is the leave for a person at the seller to accept an order
// (links.PersonTx), for sellerStep: the caller's audit applied the
// person's own rules first.
func personLeave(ctx context.Context, by links.Actor) func(tx pgx.Tx, o links.Order) (links.Leave, error) {
	return func(tx pgx.Tx, o links.Order) (links.Leave, error) {
		return links.PersonTx(ctx, tx, o.ID.String(), by)
	}
}

// tableNow is what reads a seller's catalogue table as it is now, for
// the prices an order is accepted at with no person
// (links.ReadTablePrices): nil where this deployment cannot read it, and
// such an order waits.
func (s *Server) tableNow() storefront.Live {
	if s.CatalogueNow != nil {
		return s.CatalogueNow
	}
	if s.Orders == nil {
		return nil
	}
	return s.Orders.Live
}

// TableNow is tableNow, for what is wired beside the server
// (links.TradePrepare).
func (s *Server) TableNow() storefront.Live { return s.tableNow() }

// unattendedLeave is the leave to accept an order with no person at the
// seller (links.UnattendedTx), for sellerStep.
func unattendedLeave(ctx context.Context, seller uuid.UUID, ask links.Ask) func(tx pgx.Tx, o links.Order) (links.Leave, error) {
	return func(tx pgx.Tx, o links.Order) (links.Leave, error) {
		return links.UnattendedTx(ctx, tx, seller, o.ID.String(), ask)
	}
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
	var out links.Trade
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := links.GetTx(r.Context(), tx, id); err != nil {
			return err
		}
		out, err = links.TradeTx(r.Context(), tx, principalFrom(r.Context()).TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// putLinkTrade is PUT /v1/links/{id}/trade: how the business trades with
// this linked business's orders: when it raises their invoice (accepted
// or delivered), and whether it accepts them by themselves. A PUT changes
// only what it names.
func (s *Server) putLinkTrade(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		InvoiceAt  *string `json:"invoice_at"`
		AutoAccept *bool   `json:"auto_accept"`
		// Terms and the limit (L5): a number sets them, null clears them,
		// absent leaves them.
		TermsDays       json.RawMessage `json:"terms_days"`
		CreditLimitKobo json.RawMessage `json:"credit_limit_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var t links.Trade
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if t, err = links.TradeTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		if in.InvoiceAt != nil {
			t.InvoiceAt = *in.InvoiceAt
		}
		if in.AutoAccept != nil {
			t.AutoAccept = *in.AutoAccept
		}
		if len(in.TermsDays) > 0 {
			t.TermsDays = nil
			if string(in.TermsDays) != "null" {
				if err := json.Unmarshal(in.TermsDays, &t.TermsDays); err != nil {
					return fmt.Errorf("%w: terms_days is a number of days", links.ErrInvalid)
				}
			}
		}
		if len(in.CreditLimitKobo) > 0 {
			t.CreditLimitKobo = nil
			if string(in.CreditLimitKobo) != "null" {
				if err := json.Unmarshal(in.CreditLimitKobo, &t.CreditLimitKobo); err != nil {
					return fmt.Errorf("%w: credit_limit_kobo is an amount in kobo", links.ErrInvalid)
				}
			}
		}
		if err := links.SetTradeTx(r.Context(), tx, p.TenantID, id, t, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "link.trade_settings", id.String(), map[string]any{"invoice_at": t.InvoiceAt, "auto_accept": t.AutoAccept,
			"terms_days": t.TermsDays, "credit_limit_kobo": t.CreditLimitKobo})
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	// The buyer sees its terms and limit (with its prices).
	s.mirrorPrices(r.Context(), p.TenantID, []uuid.UUID{id})
	writeJSON(w, http.StatusOK, t)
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
		return err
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
	// The change the person saw, by its version (the purchase order's
	// change_version): another since is not taken. A client that sends no
	// body takes the one on the order as it is kept here, which must still
	// be the supplier's.
	var in struct {
		ChangeVersion string `json:"change_version"`
	}
	if r.ContentLength != 0 {
		if err := decodeBody(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	p := principalFrom(r.Context())
	told, err := s.acceptChange(r.Context(), p.TenantID, id, actorOf(p), in.ChangeVersion, func(tx pgx.Tx) error {
		x, err := stock.PurchaseTx(r.Context(), tx, p.TenantID, id, true)
		if err != nil {
			return err
		}
		return auditTx(r, tx, "purchase.accept_change", x.Reference, map[string]any{"purchase_id": x.ID})
	})
	if err != nil {
		s.purchaseOrOrderFail(w, r, err)
		return
	}
	s.tellOrder(r.Context(), told, links.StepIn{})
	s.purchaseAfter(w, r, id, nil)
}

// acceptChange takes the seller's change on a purchase order for the
// buyer (the web, the API, chat), after audit in the same transaction,
// and moves the seller's order as an acceptance does. No person at the
// seller is there, so the seller's side checks the change still stands
// (links.UnattendedTx). A change Taskiem made itself that no longer
// does is withdrawn: the order waits for a person at the seller, its
// buyer's order says why, and the refusal is answered.
func (s *Server) acceptChange(ctx context.Context, buyer, id uuid.UUID, by links.Actor, seen string, audit func(tx pgx.Tx) error) (*links.Told, error) {
	var told *links.Told
	err := s.onceFresh(ctx, func(table *links.TablePrices) error {
		return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
			if audit != nil {
				if err := audit(tx); err != nil {
					return err
				}
			}
			var err error
			told, err = links.AcceptChangeTx(ctx, tx, buyer, id, by, table, seen)
			return err
		})
	})
	var w *links.WaitsError
	if errors.As(err, &w) && w.Withdrawn {
		s.withdrawChange(ctx, w)
	}
	if err != nil {
		return nil, err
	}
	s.acceptedByBuyer(ctx, told)
	return told, nil
}

// withdrawChange withdraws the change Taskiem made on an order once the
// seller's side no longer stands by it (the refusal says which order):
// the order is new again and waits for a person at the seller, the
// buyer's order says so, and over the buyer's credit limit it is flagged
// and both sides told as any order over it is.
func (s *Server) withdrawChange(ctx context.Context, w *links.WaitsError) {
	l := lang.EN
	if tc, err := s.tenantChannel(ctx, w.Seller); err == nil && lang.Valid(tc.Default) {
		l = tc.Default
	}
	withdrawn := false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{w.Seller}, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, w.Seller).Scan(&name); err != nil {
			return err
		}
		var err error
		withdrawn, err = links.WithdrawChangeTx(ctx, tx, w.Seller, w.Order.String(), tr(l, "order.link.change_withdrawn_note", "business", name))
		return err
	}); err != nil {
		s.Logger.Warn("links: withdrawing a change that no longer stands", "tenant", w.Seller, "err", err)
		return
	}
	if !withdrawn {
		return
	}
	if w.Why == links.WaitsCredit {
		if c, o := s.creditCheck(ctx, w.Seller, w.Order.String()); o != nil && c.Over && !c.Changed {
			s.creditTold(ctx, w.Seller, *o, c)
		}
	}
	s.mirrorLinkedOrder(ctx, w.Seller, w.Order)
}

func (s *Server) purchaseOrOrderFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, stock.ErrNoPurchase) || errors.Is(err, stock.ErrPurchase) || errors.Is(err, stock.ErrSecondApproval) {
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
		case "shop_stock":
			err = s.lowerShopStockLater(ctx, d.Tenant, d.ID)
		case "adjust":
			err = s.adjustShort(ctx, d.Tenant, d.ID)
		}
		if err != nil {
			s.Logger.Warn("links: linked-order work", "kind", d.Kind, "tenant", d.Tenant, "id", d.ID, "err", err)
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
	seller := told.Tenant
	// The catalogue's prices are read from its copy: one behind the
	// catalogue's table is refreshed first.
	s.freshCatalogue(ctx, seller)
	o := s.matchTradeItems(ctx, seller, told.Order)
	// Over the buyer's credit limit (L5), it waits: flagged, not accepted
	// by itself. A check that could not be made is not a pass: the order
	// waits for a person, and says so.
	checked := false
	if o != nil {
		if _, co := s.creditCheck(ctx, seller, o.OrderReference); co != nil {
			checked = true
		} else {
			s.creditUnchecked(ctx, seller, *o)
		}
	}
	if o != nil && checked {
		if event := s.acceptOrOffer(ctx, seller, *o); event != "" {
			told.Event = event
		}
	}
	note := ""
	if o != nil {
		note = linesWords(o.Lines, s.sizeParents(ctx, seller)) + ", " + storefront.FormatNaira(linesKobo(o.Lines))
		if err := s.Orders.StartTrade(ctx, seller, o.OrderReference); err != nil {
			s.Logger.Warn("links: starting the order workflow", "tenant", seller, "err", err)
		}
	}
	s.tellOrder(ctx, told, links.StepIn{Note: note})
	return nil
}

// acceptOrOffer does for a new order what Taskiem does by itself where
// the seller set that for the link (on arrival, and when the hourly
// credit work finds it within the limit again): it is accepted when
// every check for an order accepted with no person holds
// (links.UnattendedTx); when all hold but the price is not the one the
// buyer proposed, it goes back to the buyer as the seller's change, "Our
// prices", for the buyer to take. Otherwise it waits for a person. It
// answers what happened: "auto_accepted", "auto_changed" or "".
func (s *Server) acceptOrOffer(ctx context.Context, seller uuid.UUID, o links.Order) string {
	by := links.Actor{Type: "system", ID: "link-orders"}
	err := s.acceptWithinCredit(ctx, seller, o)
	if err == nil {
		return "auto_accepted"
	}
	var w *links.WaitsError
	if !errors.As(err, &w) {
		s.Logger.Warn("links: accepting an order by itself", "tenant", seller, "err", err)
		return ""
	}
	if w.Why != links.WaitsProposal {
		return "" // it waits for a person
	}
	if _, _, err := s.sellerStep(ctx, seller, o.ID.String(), links.StepChange, links.StepIn{Lines: o.Lines, Note: links.SystemChangeNote}, by,
		"system:link-orders", nil, nil); err != nil {
		s.Logger.Warn("links: changing an order to our prices by itself", "tenant", seller, "err", err)
		return ""
	}
	return "auto_changed"
}

// onceFresh runs accept, and once more when it was refused only because
// the seller's copy of its catalogue is behind the catalogue's table:
// the copy is read again first (freshCatalogue). Refused again, the
// order waits for a person.
//
// Where a line is at the catalogue's price, the refusal also names the
// items to read from the seller's table itself (links.WaitsError.Table):
// the table is read, outside any transaction, and accept is asked again
// with what it said (table). The table decides; the copy only answers
// first.
func (s *Server) onceFresh(ctx context.Context, accept func(table *links.TablePrices) error) error {
	var table *links.TablePrices
	err := accept(table)
	for range 2 {
		var w *links.WaitsError
		if !errors.As(err, &w) || w.Why != links.WaitsCatalogue {
			return err
		}
		switch {
		case len(w.Table) > 0:
			table = links.ReadTablePrices(ctx, s.tableNow(), w.Seller, w.Table)
		case table == nil:
			s.freshCatalogue(ctx, w.Seller)
		default:
			return err
		}
		err = accept(table)
	}
	return err
}

// freshCatalogue refreshes the seller's copy of its catalogue when it is
// behind the catalogue's table (storefront.CatalogueBehindTx), before an
// order is priced from it. A refresh that fails leaves the copy behind:
// nothing is accepted by itself at its prices.
func (s *Server) freshCatalogue(ctx context.Context, seller uuid.UUID) {
	behind := false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		behind, err = storefront.CatalogueBehindTx(ctx, tx, seller)
		return err
	}); err != nil || !behind {
		return
	}
	if err := s.SyncStorefront(ctx, seller); err != nil && !errors.Is(err, storefront.ErrNotFound) {
		s.Logger.Warn("links: refreshing the catalogue before pricing an order", "tenant", seller, "err", err)
	}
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
		out[i] = links.SellerItem{ID: it.ID, Name: it.Name, Unit: it.Unit}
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

// An order's invoice is made by Taskiem itself, under the order's key.
const (
	orderInvoiceKey = "link-order:"
	orderInvoiceBy  = "system:link-orders"
)

// ordersOwnInvoice reports whether an invoice is the one Taskiem raised
// for an order: made by Taskiem itself, to the order's buyer as the
// linked customer, charging the order's lines, each quantity at its
// price.
func ordersOwnInvoice(ctx context.Context, tx pgx.Tx, x invoicing.Invoice, o links.Order, lines []invoicing.Line) (bool, error) {
	var customer string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(customer_key, '') FROM customer_invoices WHERE id = $1`, x.ID).Scan(&customer); err != nil {
		return false, err
	}
	if x.CreatedBy != orderInvoiceBy || customer != links.KeyPrefix+o.Buyer.String() || len(x.Lines) != len(lines) {
		return false, nil
	}
	for i, l := range lines {
		if x.Lines[i].Quantity != l.Quantity || x.Lines[i].UnitKobo != l.UnitKobo || x.Lines[i].Description != strings.TrimSpace(l.Description) {
			return false, nil
		}
	}
	return true, nil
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
		name := o.BuyerName
		if len([]rune(name)) > 120 {
			name = string([]rune(name)[:120])
		}
		// The order's invoice is the one made here, for this order: an
		// invoice found under the order's key that Taskiem did not make for
		// this buyer at these lines (one a person made under that key
		// before request keys were kept apart) is not it, and the right one
		// is raised beside it. The buyer's bill is the accepted order.
		draft := invoicing.Draft{
			Customer: invoicing.Customer{Name: name, Key: links.KeyPrefix + o.Buyer.String()},
			Lines:    lines, Note: "For order " + o.Reference + ".",
		}
		var x invoicing.Invoice
		for _, key := range []string{orderInvoiceKey + o.ID.String(), orderInvoiceKey + o.ID.String() + ":own"} {
			if x, err = s.Invoices.CreateOnce(ctx, tx, seller, key, draft, orderInvoiceBy); err != nil {
				return err
			}
			own, err := ordersOwnInvoice(ctx, tx, x, o, lines)
			if err != nil {
				return err
			}
			if own {
				invoice = &x.ID
				return links.NoteInvoiceTx(ctx, tx, o.ID, x.ID)
			}
		}
		return fmt.Errorf("links: the invoice under order %s's key is not the order's", o.Reference)
	})
	if err != nil || invoice == nil {
		return err
	}
	if _, err := s.Invoices.Send(ctx, seller, invoice.String(), orderInvoiceBy, orderInvoiceKey+id.String()); err != nil && !errors.Is(err, invoicing.ErrState) {
		return err
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		return links.SetInvoiceTx(ctx, tx, seller, id, *invoice)
	})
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
	s.tellOrder(ctx, told, links.StepIn{})
	return nil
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
		if told.Event == "change" {
			if deal, ok := s.sellerCounterNote(ctx, told); ok {
				words, note = "order.link.seller_countered", deal
			}
		}
		s.tellHoldersSent(ctx, told.Tenant, perms, "order:"+told.Reference+":"+told.Event, link, func(l lang.Tag) (string, string) {
			return tr(l, words+"_title", "from", told.From, "reference", told.Reference),
				strings.TrimSpace(tr(l, words, "from", whatsapp.SafeText(told.From), "reference", told.Reference, "note", whatsapp.SafeText(note)))
		}, func(l lang.Tag) []whatsapp.Button { return orderButtons(l, told) }, sent)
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
		// The button takes the change it was sent with, by its version: a
		// tap on an older message takes no newer change unseen.
		id := orderPrefix + "accept_change:" + t.Purchase.String()
		if t.ChangeVersion != "" {
			id += ":" + t.ChangeVersion
		}
		return []whatsapp.Button{{ID: id, Title: tr(l, "order.link.button_accept_change")}}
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
	idText, seen, _ := strings.Cut(idText, ":")
	id, err := uuid.Parse(idText)
	if err != nil || !slices.Contains([]string{links.StepAccept, links.StepDecline, "all_came", "accept_change"}, step) {
		return c.say(ctx, s, c.t("order.link.gone"))
	}
	tenants := append([]tenantRef{c.tenant}, slices.DeleteFunc(slices.Clone(c.tenants), func(t tenantRef) bool { return t.ID == c.tenant.ID })...)
	for _, t := range tenants {
		var ref string
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
			if step == "all_came" || step == "accept_change" {
				x, err := stock.PurchaseTx(ctx, tx, t.ID, id, false)
				ref = x.Reference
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
			told, err = s.acceptChange(ctx, t.ID, id, actorOf(p), seen, func(tx pgx.Tx) error {
				return waAudit(ctx, tx, c.ch.Name(), p, "purchase.accept_change", ref, map[string]any{"purchase_id": id})
			})
		case "all_came":
			told, err = s.settleReceipt(ctx, t.ID, id, nil, actorOf(p), p.Actor(), func(tx pgx.Tx, ref string) error {
				return waAudit(ctx, tx, c.ch.Name(), p, "purchase.all_came", ref, map[string]any{"purchase_id": id})
			})
		default:
			// The floor (phase 7): an accept below it waits for the owner.
			// Weighed in the step's own transaction (dealFloor).
			floor := s.dealFloor(ctx, p, step, links.StepIn{})
			var now links.Order
			now, _, err = s.sellerStep(ctx, t.ID, id.String(), step, links.StepIn{}, actorOf(p), p.Actor(), func(tx pgx.Tx, o links.Order) error {
				if err := floor(tx, o); err != nil {
					return err
				}
				if err := orderStepAllowed(p, step, o); err != nil {
					return err
				}
				return waAudit(ctx, tx, c.ch.Name(), p, "trade_order."+step, o.Reference, map[string]any{"order_id": id})
			}, personLeave(ctx, actorOf(p)))
			if err == nil && step == links.StepAccept && now.Status == links.OrderChanged {
				// At prices the buyer did not propose, the accept went to
				// the buyer as the seller's change (links.AcceptTx).
				return c.say(ctx, s, c.t("order.link.done_accept_changed", "reference", ref))
			}
		}
		if _, ok := isOwnerAsked(err); ok {
			s.ownerAsked(ctx, p, err)
			return c.say(ctx, s, c.t("deal.owner_asked", "reference", ref))
		}
		switch {
		case errors.Is(err, errForbidden):
			return c.say(ctx, s, c.t("order.link.denied", "org", t.Name))
		case errors.Is(err, links.ErrState):
			return c.say(ctx, s, c.t("order.link.gone"))
		case errors.Is(err, links.ErrInvalid):
			return c.say(ctx, s, c.t("order.link.open", "reason", strings.TrimPrefix(err.Error(), links.ErrInvalid.Error()+": ")))
		case errors.Is(err, stock.ErrSecondApproval):
			// Above the buyer's own limit: another person takes it.
			return c.say(ctx, s, c.t("order.link.open", "reason", strings.TrimPrefix(err.Error(), stock.ErrSecondApproval.Error()+": ")))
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
	case "ordered", "auto_accepted", "auto_changed", "cancelled_by_buyer", "cancel_asked", "change_accepted", "received", "short", "confirmed", "offered", "countered":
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
		s.fail(w, r, fmt.Errorf("%w: %s is not a mobile number Taskiem can reach (like 0803 123 4567)", errBadRequest, strings.TrimSpace(d.Phone)))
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
			s.fail(w, r, fmt.Errorf("%w: %s is not a mobile number Taskiem can reach (like 0803 123 4567)", errBadRequest, strings.TrimSpace(d.Phone)))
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
		if out.Order, err = links.SetLineItemTx(r.Context(), tx, chi.URLParam(r, "id"), line, links.SellerItem{ID: it.ID, Name: it.Name, Unit: it.Unit}, p.Actor()); err != nil {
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
// line we had no memory of is remembered as confirmed. It is then
// accepted on both sides.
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
		told, err = links.ConfirmProposedTx(r.Context(), tx, s.Vault, p.TenantID, id, choices, p.Actor(), actorOf(p))
		return err
	}); err != nil {
		s.purchaseOrOrderFail(w, r, err)
		return
	}
	s.acceptedByBuyer(r.Context(), told)
	s.tellOrder(r.Context(), told, links.StepIn{})
	s.diaryChange(r.Context(), p, buyerStepWords("confirm", x.Reference, x.Supplier, x.TotalKobo))
	s.purchaseAfter(w, r, id, nil)
}

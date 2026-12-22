package links

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Orders (L2, docs/spec/business-links.md §7): a purchase order to a
// supplier that is a linked business becomes an order in the seller's
// business: a storefront order of the kind trade, the buyer its customer,
// so it is on the seller's Orders page, starts its order workflow and is
// delivered by its riders like any order. What a linked order has beyond
// a storefront order (its lines with units and what was delivered, the
// seller's change, the buyer's cancel request and count, the invoice) is
// in link_orders beside it, and the order's basket and total are kept
// from its lines.
//
// The send is noted by a trigger and written by the worker (WriteOrderTx).
// The buyer's steps write the buyer's record, then the seller's through
// EnterTx, in one transaction. The seller's order moves by many paths (its
// steps here, the Orders page, a workflow, a rider), so each change to it
// is noted by a trigger and mirrored to the purchase order by the worker
// (MirrorOrderTx), which also says who to tell.

// Order statuses, as either side says them (the seller's order's status
// read through TradeStatus).
const (
	OrderProposed   = "proposed" // drafted by the seller for the buyer, waiting for its Confirm
	OrderReceived   = "received"
	OrderChanged    = "changed"
	OrderAccepted   = "accepted"
	OrderReady      = "ready"
	OrderDispatched = "dispatched"
	OrderDelivered  = "delivered"
	OrderDeclined   = "declined"
	OrderCancelled  = "cancelled"
)

// TradeStatus is a storefront order's status as a linked order says it:
// a rider's on the way and at the door are dispatched; completed is
// delivered; an accepted order the seller has ready is ready.
func TradeStatus(status string, ready bool) string {
	switch status {
	case "accepted", "paid":
		if ready {
			return OrderReady
		}
		return OrderAccepted
	case "dispatched", "on_the_way", "arrived":
		return OrderDispatched
	case "completed":
		return OrderDelivered
	case "declined":
		return OrderDeclined
	case "cancelled", "refund_due", "refunded", "expired", "no_show":
		return OrderCancelled
	}
	return status // proposed, received, changed
}

// live reports whether an order is accepted and not yet delivered.
func live(status string) bool {
	return status == OrderAccepted || status == OrderReady || status == OrderDispatched
}

// The seller's steps on an order.
const (
	StepAccept     = "accept"
	StepDecline    = "decline"
	StepChange     = "change"
	StepReady      = "ready"
	StepDispatched = "dispatched"
	StepDelivered  = "delivered"
	StepCancel     = "cancel" // the seller's own cancel, a withdrawn draft, or yes to the buyer's request
	StepKeep       = "keep"   // no to the buyer's request to cancel
	StepAgree      = "agree"  // the buyer's count of a short delivery agreed
)

// SellerSteps are the steps a seller may take, in the API's words.
var SellerSteps = []string{StepAccept, StepDecline, StepChange, StepReady, StepDispatched, StepDelivered, StepCancel, StepKeep, StepAgree}

// When an order's invoice is raised (trade_settings.invoice_at).
const (
	InvoiceAtAccepted  = "accepted"
	InvoiceAtDelivered = "delivered"
)

// ReceiptAfter is how long after a delivery the buyer's receipt settles by
// itself from the seller's count, when the buyer neither confirmed it nor
// said Not all came.
const ReceiptAfter = 24 * time.Hour

// OrderLine is one item of a linked order, as the seller sees it.
type OrderLine struct {
	Item      string `json:"item"`
	Unit      string `json:"unit,omitempty"`
	Quantity  int64  `json:"quantity"`
	PriceKobo int64  `json:"price_kobo"`
	// Delivered is what the seller delivered of it, once it has.
	Delivered *int64 `json:"delivered,omitempty"`
	// ItemID is the seller's own catalogue row it is, when matched:
	// Matched says how, by a link the seller confirmed ("linked") or by
	// the same name, for the seller to confirm ("name").
	ItemID  string `json:"item_id,omitempty"`
	Matched string `json:"matched,omitempty"`
	// ProposedKobo is the price the buyer proposed (its last cost); it
	// is never the order's price. PricedBy says whose price PriceKobo is:
	// the price list shared with the buyer ("list"), the seller's own
	// catalogue ("catalogue"), the seller itself ("seller": its change,
	// or an order it drafted); "" is the buyer's proposal, which the
	// seller accepts knowingly or changes, and is never accepted by
	// itself.
	ProposedKobo int64  `json:"proposed_kobo,omitempty"`
	PricedBy     string `json:"priced_by,omitempty"`
	// ShownKobo is the price the buyer was shown for a line it named no
	// price for (ProposedKobo 0): the seller's price for it in the buyer's
	// own copy of the seller's prices when it sent the order. It is what
	// such a line asks for, kept as the order arrives and never changed
	// after; 0 when the buyer was shown none.
	ShownKobo int64 `json:"shown_kobo,omitempty"`
	// AskedItemID is the seller's own item the buyer ordered, or was shown
	// the line's price for, and AskedUnit the unit the seller counted it in
	// then, as the buyer's copy of the seller's prices had them
	// (purchase_lines.shown_item_id, shown_unit): kept as the order
	// arrives and never changed after. A line that is another item, or in
	// another unit, when the order is accepted is the seller's change,
	// whatever its price (ProposedByBuyer). "" on a line written by hand
	// that was shown no price: the seller says which of its items it is.
	AskedItemID string `json:"asked_item_id,omitempty"`
	AskedUnit   string `json:"asked_unit,omitempty"`
	// ListKobo is the seller's own price for the line when an offer was
	// made (chat tools phase 7): what the offer is against ("was").
	ListKobo int64 `json:"list_kobo,omitempty"`
}

// Whose price a line carries (OrderLine.PricedBy).
const (
	PricedByList      = "list"
	PricedByCatalogue = "catalogue"
	PricedBySeller    = "seller"
)

// SellerPriced reports whether the seller's side priced every line: by
// its list, its catalogue or itself, never the buyer's proposal alone,
// and never a price the buyer offered (PricedByOffer): an offer is the
// buyer's price until a person on the seller's side agrees it, so it is
// not accepted by itself.
func SellerPriced(lines []OrderLine) bool {
	for _, l := range lines {
		if l.PriceKobo < 1 || l.PricedBy == "" || l.PricedBy == PricedByOffer {
			return false
		}
	}
	return true
}

// AsProposed reports whether every line is at the price the buyer
// proposed: an order accepted by itself at another price is a change the
// buyer accepts instead.
func AsProposed(lines []OrderLine) bool {
	for _, l := range lines {
		if l.PriceKobo != l.ProposedKobo {
			return false
		}
	}
	return true
}

// linkPrices is the price list the seller in scope shares with a link, by
// the seller's item: what a linked buyer's order is priced at first. With
// no list shared, a line is priced at the seller's catalogue (MatchItemsTx),
// which is the storefront's price the buyer was shown (ShopPricesTx).
//
// It is nil when no list is shared with the link, and not nil (though it
// may be empty) when one is: a shared list is all the seller offers that
// buyer, so priceLine prices nothing off it from the catalogue.
func linkPrices(ctx context.Context, tx pgx.Tx, seller, link uuid.UUID) (map[string]PriceItem, error) {
	_, items, ok, err := LinkPricesTx(ctx, tx, seller, link)
	if err != nil || !ok {
		return nil, err
	}
	return priced(items), nil
}

// priced is a list's items by the item an order names (a product, or a
// size of one), each with a price. A size's minimum is its product's,
// its sizes counted together (together): priceLine holds each line to it.
func priced(items []PriceItem) map[string]PriceItem {
	products := map[string]int{}
	for _, it := range items {
		products[it.ItemID] = it.MinQuantity
	}
	out := map[string]PriceItem{}
	for id, it := range Flat(items) {
		if it.PriceKobo > 0 {
			if it.VariantOf != "" {
				it.MinQuantity = products[it.VariantOf]
			}
			out[id] = it
		}
	}
	return out
}

// ShownPricesTx is the price of one of each line of a purchase order that the
// linked supplier shows the business in scope now: the price in the
// business's own copy of the supplier's prices (its shared list at the
// link's prices, else its storefront; MirrorPricesTx), on the list's own
// terms as the supplier's side prices an order when it arrives
// (priceLine): the item available, at least its minimum, its quantity
// price counting a product's sizes together.
//
// A line said to be one of the supplier's items is shown that item's
// price. A line written by hand is shown the price of the one item in
// that copy with its name, as the supplier's side would match it by name
// (MatchItemsTx); two of that name, or none, show it no price. 0 is a
// line shown no price: no item of the supplier's, or outside those terms.
//
// It is what an order that names no price asks for (stock.Purchases.Shown).
//
// With the price goes the item it is for and the unit the supplier
// counts it in. A line written by hand whose own unit is not that unit
// is shown no price: "3 cartons" is not priced at the price of a sachet.
// A line said to be one of the supplier's items is the buyer's own word
// for it, in the buyer's own unit, and is shown the item's price.
func ShownPricesTx(ctx context.Context, tx pgx.Tx, buyer, link uuid.UUID, lines []stock.PurchaseLine) ([]stock.Shown, error) {
	out := make([]stock.Shown, len(lines))
	rows, err := tx.Query(ctx, `SELECT item_id, name, unit, category, description, price_kobo, min_quantity, available, breaks, sizes, photo
		FROM supplier_prices WHERE tenant_id = $1 AND link_id = $2`, buyer, link)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, scanSupplierPrice)
	if err != nil {
		return nil, err
	}
	list := priced(items)
	byName := map[string]string{}
	for id, it := range list {
		k := nameKey(it.Name)
		if _, twice := byName[k]; twice {
			byName[k] = "" // two of that name: neither is the one
			continue
		}
		byName[k] = id
	}
	want := make([]OrderLine, len(lines))
	for i, l := range lines {
		want[i] = OrderLine{ItemID: l.SellerItemID, Quantity: l.Quantity}
		if want[i].ItemID == "" {
			if id := byName[nameKey(l.Item)]; id != "" && sameUnit(l.Unit, list[id].Unit) {
				want[i].ItemID = id
			}
		}
	}
	qty := together(want, list)
	for i := range want {
		if want[i].ItemID == "" {
			continue
		}
		it, listed := list[want[i].ItemID]
		if priceLine(&want[i], list, nil, qty) {
			out[i] = stock.Shown{Kobo: want[i].PriceKobo, ItemID: want[i].ItemID, Unit: it.Unit}
		} else if lines[i].SellerItemID != "" {
			// The item the buyer said it is, shown no price: still that item.
			out[i].ItemID = want[i].ItemID
			if listed {
				out[i].Unit = it.Unit
			}
		}
	}
	return out, nil
}

// sameUnit reports whether two units are the same word: letters' case,
// spaces around and a plural s aside.
func sameUnit(a, b string) bool {
	norm := func(s string) string {
		return strings.TrimSuffix(strings.ToLower(strings.Join(strings.Fields(s), " ")), "s")
	}
	return norm(a) == norm(b)
}

// asSellersItem gives a line that is one of the seller's own items the
// seller's name and unit for it: what the seller reads on the order, its
// invoice and its delivery, whatever the buyer calls the item and counts
// it in. The buyer's own order keeps the buyer's words.
func asSellersItem(l *OrderLine, name, unit string) bool {
	if strings.TrimSpace(name) == "" || l.Item == name && l.Unit == unit {
		return false
	}
	l.Item, l.Unit = name, unit
	return true
}

// together is how many of each listed product an order's lines take, its
// sizes and colours together: what its quantity prices count.
func together(lines []OrderLine, list map[string]PriceItem) map[string]int64 {
	out := map[string]int64{}
	for _, l := range lines {
		if it, ok := list[l.ItemID]; ok {
			out[ProductOf(it)] += l.Quantity
		}
	}
	return out
}

// repriceTogether prices again, at the order's totals, the lines priced
// from the list: matching a line can bring a product's sizes together to
// a quantity break, which every one of its lines then has, not only the
// one matched. An offer's lines keep their prices; what they are against
// follows. It reports whether a line changed.
func repriceTogether(lines []OrderLine, list map[string]PriceItem) bool {
	qty := together(lines, list)
	changed := false
	for i := range lines {
		l := &lines[i]
		if _, ok := list[l.ItemID]; !ok {
			continue
		}
		switch l.PricedBy {
		case PricedByList:
			if priceLine(l, list, nil, qty) {
				changed = true
			}
		case PricedByOffer:
			tmp := *l
			tmp.PriceKobo, tmp.PricedBy = 0, ""
			priceLine(&tmp, list, nil, qty)
			if tmp.PriceKobo > 0 && tmp.PriceKobo != l.ListKobo {
				l.ListKobo = tmp.PriceKobo
				changed = true
			}
		}
	}
	return changed
}

// priceLine prices a line matched to one of the seller's items: the
// link's list when one is shared with it, else the catalogue's price;
// neither leaves it as it was. It reports whether the line's price
// changed. qty is the order's quantity of each product, its sizes
// together (together).
//
// The list prices a line only on the list's own terms, whichever way the
// order came: the item available now, and at least its minimum. A line
// of a listed item outside them, or of an item that is not on the shared
// list at all, is priced by no one here (not by the catalogue either:
// the list is what the seller offers this buyer), so the order waits for
// a person at the seller.
//
// catalogue is the price the seller offers the item at as itself with no
// list shared (offeredTx), and is read only then (list is nil): it is
// what the seller's storefront shows the buyer.
func priceLine(l *OrderLine, list map[string]PriceItem, catalogue *int64, qty map[string]int64) bool {
	if it, ok := list[l.ItemID]; ok && it.PriceKobo > 0 {
		// The quantity's price: a quantity break once reached (phase 7),
		// counting a product's sizes and colours together (phase 4).
		n := l.Quantity
		if qty[ProductOf(it)] > n {
			n = qty[ProductOf(it)]
		}
		if !it.Available || l.Quantity < 1 || n < int64(it.MinQuantity) {
			return false
		}
		p := PriceAt(it, n)
		changed := l.PriceKobo != p || l.PricedBy != PricedByList
		l.PriceKobo, l.PricedBy = p, PricedByList
		return changed
	}
	if list == nil && catalogue != nil && *catalogue > 0 {
		changed := l.PriceKobo != *catalogue || l.PricedBy != PricedByCatalogue
		l.PriceKobo, l.PricedBy = *catalogue, PricedByCatalogue
		return changed
	}
	return false
}

// Order is an order from a linked business, as the seller sees it.
type Order struct {
	// ID is the storefront order's; OrderReference its reference (the
	// buyer's reference unless another order had it).
	ID             uuid.UUID `json:"id"`
	OrderReference string    `json:"order_reference"`
	// Purchase is the buyer's purchase order it mirrors (its id, in the
	// buyer's business).
	Purchase  uuid.UUID   `json:"-"`
	LinkID    uuid.UUID   `json:"link"`
	Buyer     uuid.UUID   `json:"buyer"`
	BuyerName string      `json:"buyer_name"`
	Reference string      `json:"reference"`
	Lines     []OrderLine `json:"lines"`
	TotalKobo int64       `json:"total_kobo"`
	Note      string      `json:"note,omitempty"`
	// Status is the order's as a linked order says it; OrderStatus the
	// storefront order's own.
	Status      string      `json:"status"`
	OrderStatus string      `json:"order_status"`
	Fulfilment  string      `json:"fulfilment,omitempty"`
	Change      []OrderLine `json:"change,omitempty"`
	// ChangeVersion names the change (ChangeVersion): what the buyer says
	// it saw when it takes or counters it.
	ChangeVersion string `json:"change_version,omitempty"`
	SellerNote    string `json:"seller_note,omitempty"`
	// ChangeBy is who made the change: a person at the seller, or
	// Taskiem itself ("system:link-orders", the order at our prices).
	ChangeBy string `json:"-"`
	// ApprovedToKobo is the most the buyer's own rules let the order be
	// accepted at with no new step of the buyer's: the greater of its
	// purchase limit and what the order was approved at when it was sent,
	// as the order arrived (WriteOrderTx). An accept above it is put to
	// the buyer as the seller's change (AcceptTx). nil when the buyer has
	// no limit, and on an order the seller drafted. Never shown.
	ApprovedToKobo *int64 `json:"-"`
	// Mirrored from the buyer: a cancel asked after acceptance; Not all
	// came, with what it counted of each line; its receipt settled.
	CancelAskedAt *time.Time `json:"cancel_asked_at,omitempty"`
	Short         []int64    `json:"short,omitempty"`
	ShortAt       *time.Time `json:"short_at,omitempty"`
	ReceiptAt     *time.Time `json:"receipt_at,omitempty"`
	ShortAgreedAt *time.Time `json:"short_agreed_at,omitempty"`
	InvoiceID     *uuid.UUID `json:"invoice_id,omitempty"`
	InvoiceAt     string     `json:"invoice_at"`
	AutoAccept    bool       `json:"auto_accept"`
	// PlacedBySeller: we drafted it for the buyer (proposed until it
	// confirms).
	PlacedBySeller bool       `json:"placed_by_seller"`
	DecidedBy      string     `json:"decided_by,omitempty"`
	AcceptedAt     *time.Time `json:"accepted_at,omitempty"`
	ReadyAt        *time.Time `json:"ready_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	// OverLimitAt: the order takes the buyer past the credit limit set for
	// the link (L5); it waits for payment or the seller's own accept.
	OverLimitAt *time.Time `json:"over_limit_at,omitempty"`
	// A deal (phase 7): its offers and counters, newest last; when the
	// latest lapses; staff accepted it below the floor, waiting for the
	// owner since, and who.
	DealHistory []DealStep `json:"deal_history,omitempty"`
	DealUntil   *time.Time `json:"deal_until,omitempty"`
	DealOwnerAt *time.Time `json:"deal_owner_at,omitempty"`
	DealOwnerBy string     `json:"deal_owner_by,omitempty"`
	// Delivery: the order is a delivery for the linked business, by a
	// rider that is a business on Taskiem (docs/spec/chat-riders.md).
	Delivery *Delivery `json:"delivery,omitempty"`
	// NeedsPhoto: a delivered said by voice waits for the photo the
	// business asks for (NeedsPhotoCommand, its voice command), whatever
	// the status (filled by the API: docs/spec/voice.md §33).
	NeedsPhoto        bool       `json:"needs_photo,omitempty"`
	NeedsPhotoCommand *uuid.UUID `json:"needs_photo_command,omitempty"`
}

// Told is the business a step tells, and what happened, for its people
// to be told in its own scope once the transaction commits.
type Told struct {
	Tenant    uuid.UUID
	Event     string // a seller's step, or "ordered", "auto_accepted", "proposed", "confirmed", "cancel_asked", "cancelled_by_buyer", "change_accepted", "received", "short", "cancel_agreed"
	Reference string
	From      string // the business that acted
	// Order is the seller's order, Purchase the buyer's: what the told
	// side opens.
	Order    uuid.UUID
	Purchase uuid.UUID
	// Link is the link it went through, FromTenant the business that
	// acted: the conversation both sides' cards go in (L3).
	Link       uuid.UUID
	FromTenant uuid.UUID
	// ChangeVersion names the seller's change a "change" tells of: the
	// buttons that take it carry it.
	ChangeVersion string
}

const orderCols = `s.id, s.reference, o.source_id, o.link_id, o.buyer_tenant, o.buyer_name, o.purchase_reference, o.lines, s.total_kobo, o.note,
	s.status, o.ready_at IS NOT NULL, COALESCE(s.fulfilment, ''), o.change, COALESCE(o.seller_note, ''), o.cancel_asked_at, o.short, o.short_at, o.receipt_at,
	o.short_agreed_at, o.invoice_id,
	COALESCE((SELECT t.invoice_at FROM trade_settings t WHERE t.tenant_id = o.tenant_id AND t.link_id = o.link_id), 'delivered'),
	COALESCE((SELECT t.auto_accept FROM trade_settings t WHERE t.tenant_id = o.tenant_id AND t.link_id = o.link_id), false), o.placed_by_seller,
	COALESCE(s.decided_by, ''), CASE WHEN s.status IN ('accepted', 'paid', 'dispatched', 'on_the_way', 'arrived', 'completed') THEN s.decided_at END,
	o.ready_at, o.delivered_at, s.created_at, GREATEST(o.updated_at, s.updated_at), o.over_limit_at,
	o.deal_history, o.deal_until, o.deal_owner_at, COALESCE(o.deal_owner_by, ''),
	o.delivery_id, COALESCE(o.pickup, ''), COALESCE(o.pickup_link, ''), COALESCE(o.drop_area, ''), o.proof_required, o.door_payment, o.expires_at, o.picked_up_at, o.arrived_at,
	COALESCE(o.change_by, ''), o.approved_to_kobo`

const orderFrom = ` FROM link_orders o JOIN storefront_orders s ON s.id = o.order_id`

func scanOrder(r pgx.Row) (Order, error) {
	var o Order
	var ready bool
	var lines, change, short, deal []byte
	var deliveryID *uuid.UUID
	var dl Delivery
	err := r.Scan(&o.ID, &o.OrderReference, &o.Purchase, &o.LinkID, &o.Buyer, &o.BuyerName, &o.Reference, &lines, &o.TotalKobo, &o.Note,
		&o.OrderStatus, &ready, &o.Fulfilment, &change, &o.SellerNote, &o.CancelAskedAt, &short, &o.ShortAt, &o.ReceiptAt,
		&o.ShortAgreedAt, &o.InvoiceID, &o.InvoiceAt, &o.AutoAccept, &o.PlacedBySeller,
		&o.DecidedBy, &o.AcceptedAt, &o.ReadyAt, &o.DeliveredAt, &o.CreatedAt, &o.UpdatedAt, &o.OverLimitAt,
		&deal, &o.DealUntil, &o.DealOwnerAt, &o.DealOwnerBy,
		&deliveryID, &dl.Pickup, &dl.PickupLink, &dl.DropArea, &dl.ProofRequired, &dl.DoorPayment, &dl.ExpiresAt, &dl.PickedUpAt, &dl.ArrivedAt,
		&o.ChangeBy, &o.ApprovedToKobo)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, fmt.Errorf("%w: no such order", ErrNotFound)
	}
	if err != nil {
		return o, err
	}
	o.Status = TradeStatus(o.OrderStatus, ready)
	if deliveryID != nil {
		dl.DeliveryID = *deliveryID
		o.Delivery = &dl
		if o.OrderStatus == OrderArrived {
			o.Status = OrderArrived
		}
	}
	for _, f := range []struct {
		raw []byte
		to  any
	}{{lines, &o.Lines}, {change, &o.Change}, {short, &o.Short}, {deal, &o.DealHistory}} {
		if f.raw != nil {
			if err := json.Unmarshal(f.raw, f.to); err != nil {
				return o, err
			}
		}
	}
	o.ChangeVersion = ChangeVersion(o.Change)
	return o, nil
}

// ListOrdersTx is the business in scope's orders from linked businesses,
// those still needing it first, then the newest.
func ListOrdersTx(ctx context.Context, tx pgx.Tx, open bool, limit int) ([]Order, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := tx.Query(ctx, `SELECT `+orderCols+orderFrom+`
		WHERE NOT $1 OR s.status IN ('proposed', 'received', 'changed', 'accepted', 'paid', 'dispatched', 'on_the_way', 'arrived')
		   OR (s.status = 'completed' AND o.short_at IS NOT NULL AND o.short_agreed_at IS NULL)
		ORDER BY s.status IN ('completed', 'declined', 'cancelled', 'refund_due', 'refunded', 'expired'), s.created_at DESC LIMIT $2`, open, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Order, error) { return scanOrder(r) })
	if out == nil {
		out = []Order{}
	}
	return out, err
}

// GetOrderTx is one of the business in scope's orders from linked
// businesses: by id, by the order's own reference (unique here), or by
// the buyer's reference (P-7QX4KD), which two buyers' orders may share:
// that is an error, naming the ids to use instead.
func GetOrderTx(ctx context.Context, tx pgx.Tx, ref string, lock bool) (Order, error) {
	q := `SELECT ` + orderCols + orderFrom + ` WHERE `
	forUpdate := ""
	if lock {
		forUpdate = ` FOR UPDATE OF o, s`
	}
	if id, err := uuid.Parse(ref); err == nil {
		return scanOrder(tx.QueryRow(ctx, q+`s.id = $1`+forUpdate, id))
	}
	ref = strings.ToUpper(strings.TrimSpace(ref))
	o, err := scanOrder(tx.QueryRow(ctx, q+`s.reference = $1`+forUpdate, ref))
	if !errors.Is(err, ErrNotFound) {
		return o, err
	}
	rows, err := tx.Query(ctx, q+`o.purchase_reference = $1 ORDER BY s.created_at DESC LIMIT 2`+forUpdate, ref)
	if err != nil {
		return o, err
	}
	found, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Order, error) { return scanOrder(r) })
	switch {
	case err != nil:
		return o, err
	case len(found) == 0:
		return o, fmt.Errorf("%w: no such order", ErrNotFound)
	case len(found) > 1:
		return o, fmt.Errorf("%w: more than one order is %s (from %s and %s); open it by its own reference or id", ErrInvalid, ref,
			found[0].BuyerName, found[1].BuyerName)
	}
	return found[0], nil
}

// Trade is how the business in scope trades with a linked business that
// buys from it: when an order's invoice is raised (at acceptance, or once
// the delivery is received), and whether its orders are accepted by
// themselves when they arrive priced.
type Trade struct {
	InvoiceAt  string `json:"invoice_at"`
	AutoAccept bool   `json:"auto_accept"`
	// TermsDays is how long the buyer has to pay an invoice (its due date,
	// unless the invoice names one); CreditLimitKobo what it may owe
	// before its new orders wait (L5). Nil: none.
	TermsDays       *int   `json:"terms_days"`
	CreditLimitKobo *int64 `json:"credit_limit_kobo"`
}

// SetTradeTx sets how the business in scope trades with a link's orders.
func SetTradeTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, t Trade, by string) error {
	if t.InvoiceAt != InvoiceAtAccepted && t.InvoiceAt != InvoiceAtDelivered {
		return fmt.Errorf("%w: the invoice is raised when an order is accepted or delivered", ErrInvalid)
	}
	if _, err := GetTx(ctx, tx, link); err != nil {
		return err
	}
	if t.TermsDays != nil && (*t.TermsDays < 0 || *t.TermsDays > 365) {
		return fmt.Errorf("%w: terms are 0 to 365 days", ErrInvalid)
	}
	if t.CreditLimitKobo != nil && (*t.CreditLimitKobo <= 0 || *t.CreditLimitKobo > 100000000000) {
		return fmt.Errorf("%w: a credit limit is more than ₦0", ErrInvalid)
	}
	// An accept with no person that reads these at this moment ends
	// first, or waits and reads them as set here (LockLinkTx).
	if err := LockLinkTx(ctx, tx, link, false); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO trade_settings (tenant_id, link_id, invoice_at, auto_accept, terms_days, credit_limit_kobo, updated_by) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (tenant_id, link_id) DO UPDATE SET invoice_at = EXCLUDED.invoice_at, auto_accept = EXCLUDED.auto_accept,
			terms_days = EXCLUDED.terms_days, credit_limit_kobo = EXCLUDED.credit_limit_kobo, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		tenant, link, t.InvoiceAt, t.AutoAccept, t.TermsDays, t.CreditLimitKobo, by); err != nil {
		return err
	}
	// The buyer sees its terms as a mirror, written with its prices.
	return dueTx(ctx, tx, tenant, "prices", link, 0)
}

// TradeTx is how the business in scope trades with a link's orders.
func TradeTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) (Trade, error) {
	t := Trade{InvoiceAt: InvoiceAtDelivered}
	err := tx.QueryRow(ctx, `SELECT invoice_at, auto_accept, terms_days, credit_limit_kobo FROM trade_settings WHERE tenant_id = $1 AND link_id = $2`, tenant, link).
		Scan(&t.InvoiceAt, &t.AutoAccept, &t.TermsDays, &t.CreditLimitKobo)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return t, err
}

// --- where a buyer's orders are delivered ---

// Vault seals and opens personal data (secrets.Vault).
type Vault interface {
	SealTx(ctx context.Context, tx pgx.Tx, t uuid.UUID, category string, value any) (map[string]any, error)
	SealUnderTx(ctx context.Context, tx pgx.Tx, t uuid.UUID, subject, category string, value any) (map[string]any, error)
	OpenTx(ctx context.Context, tx pgx.Tx, t uuid.UUID, env map[string]any) (any, error)
}

// DeliverTo is where a linked supplier delivers a business's orders: the
// address, and the number its rider calls at the door (E.164).
type DeliverTo struct {
	Address string `json:"address"`
	Phone   string `json:"phone"`
}

// DeliverToTx reads where the business in scope has its orders delivered;
// empty when it has said nothing (its suppliers' orders are then picked
// up).
func DeliverToTx(ctx context.Context, tx pgx.Tx, v Vault, tenant uuid.UUID) (DeliverTo, error) {
	var d DeliverTo
	var env map[string]any
	err := tx.QueryRow(ctx, `SELECT deliver_to FROM stock_settings WHERE tenant_id = $1`, tenant).Scan(&env)
	if errors.Is(err, pgx.ErrNoRows) || env == nil {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	got, err := v.OpenTx(ctx, tx, tenant, env)
	if errors.Is(err, pii.ErrErased) {
		return d, nil // erased: as if never said
	}
	if err != nil {
		return d, err
	}
	raw, _ := json.Marshal(got)
	_ = json.Unmarshal(raw, &d)
	return d, nil
}

// SetDeliverToTx says where the business in scope has its orders
// delivered (an empty address: picked up), sealed.
func SetDeliverToTx(ctx context.Context, tx pgx.Tx, v Vault, tenant uuid.UUID, d DeliverTo, by string) error {
	d.Address = strings.Join(strings.Fields(d.Address), " ")
	if len([]rune(d.Address)) > 300 {
		return fmt.Errorf("%w: an address is up to 300 characters", ErrInvalid)
	}
	var env map[string]any
	if d.Address != "" {
		if d.Phone == "" {
			return fmt.Errorf("%w: give the number a rider calls at the door", ErrInvalid)
		}
		var err error
		if env, err = v.SealTx(ctx, tx, tenant, "deliver_to", d); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `INSERT INTO stock_settings (tenant_id, deliver_to, updated_by) VALUES ($1, $2, $3)
		ON CONFLICT (tenant_id) DO UPDATE SET deliver_to = EXCLUDED.deliver_to, updated_by = EXCLUDED.updated_by, updated_at = now()`, tenant, env, by)
	return err
}

// purchaseDeliverToTx is where a purchase is delivered: its own place
// (SetPurchaseDeliverToTx), else the business's default.
func purchaseDeliverToTx(ctx context.Context, tx pgx.Tx, v Vault, buyer, id uuid.UUID) (DeliverTo, error) {
	d, _, err := PurchaseDeliverToTx(ctx, tx, v, buyer, id)
	return d, err
}

// PurchaseDeliverToTx is where a purchase is delivered, and whether it is
// its own place (own) rather than the business's default.
func PurchaseDeliverToTx(ctx context.Context, tx pgx.Tx, v Vault, buyer, id uuid.UUID) (DeliverTo, bool, error) {
	var env map[string]any
	if err := tx.QueryRow(ctx, `SELECT deliver_to FROM purchase_orders WHERE tenant_id = $1 AND id = $2`, buyer, id).Scan(&env); err != nil {
		return DeliverTo{}, false, err
	}
	if env == nil {
		d, err := DeliverToTx(ctx, tx, v, buyer)
		return d, false, err
	}
	got, err := v.OpenTx(ctx, tx, buyer, env)
	if errors.Is(err, pii.ErrErased) {
		d, err := DeliverToTx(ctx, tx, v, buyer)
		return d, false, err
	}
	if err != nil {
		return DeliverTo{}, false, err
	}
	var d DeliverTo
	raw, _ := json.Marshal(got)
	_ = json.Unmarshal(raw, &d)
	return d, true, nil
}

// SetPurchaseDeliverToTx says where one purchase from a linked supplier is
// delivered (saved objects S2: "deliver order P-7QX4KD to @warehouse"),
// sealed: only while it has not reached the supplier (drafted, or sent
// and not yet received), since what the supplier holds is its own copy.
func SetPurchaseDeliverToTx(ctx context.Context, tx pgx.Tx, v Vault, tenant, id uuid.UUID, d DeliverTo) error {
	d.Address = strings.Join(strings.Fields(d.Address), " ")
	switch {
	case d.Address == "":
		return fmt.Errorf("%w: give the address", ErrInvalid)
	case len([]rune(d.Address)) > 300:
		return fmt.Errorf("%w: an address is up to 300 characters", ErrInvalid)
	case d.Phone == "":
		return fmt.Errorf("%w: give the number a rider calls at the door", ErrInvalid)
	}
	p, err := purchaseTx(ctx, tx, id)
	if err != nil {
		return err
	}
	// A drafted order takes its supplier's link when it is sent.
	linked := p.Link != nil
	if !linked {
		if err := tx.QueryRow(ctx, `SELECT s.link_id IS NOT NULL FROM purchase_orders o JOIN suppliers s ON s.tenant_id = o.tenant_id AND s.id = o.supplier_id
			WHERE o.tenant_id = $1 AND o.id = $2`, tenant, id).Scan(&linked); err != nil {
			return err
		}
	}
	if !linked {
		return fmt.Errorf("%w: %s is to a supplier who is not linked: tell them where in your message to them", ErrState, p.Reference)
	}
	if p.Status != "drafted" && (p.Status != "sent" || p.SellerStatus != "") {
		return fmt.Errorf("%w: %s has reached the supplier already: tell them in your conversation with them", ErrState, p.Reference)
	}
	env, err := v.SealTx(ctx, tx, tenant, "deliver_to", d)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE purchase_orders SET deliver_to = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, id, env)
	return err
}

// --- the buyer's purchase order, as the link reads it ---

// purchaseLine is a line of the buyer's purchase order (purchase_lines,
// stock.LinesTx): the seller's steps change its quantity, price and what
// was delivered, never how the buyer treats it.
type purchaseLine = stock.PurchaseLine

// changeLine is a line of what the seller proposes instead, kept on the
// purchase order (purchase_orders.change, by the lines' positions).
type changeLine struct {
	ItemID   string `json:"item_id"`
	Item     string `json:"item"`
	Unit     string `json:"unit,omitempty"`
	Quantity int64  `json:"quantity"`
	CostKobo int64  `json:"cost_kobo"`
	// The seller's own item and unit the line would be, when that is not
	// the item or the unit the buyer asked for: the buyer sees it before
	// it takes the change.
	SellerItemID string `json:"seller_item_id,omitempty"`
	SellerItem   string `json:"seller_item,omitempty"`
	SellerUnit   string `json:"seller_unit,omitempty"`
}

type purchase struct {
	ID           uuid.UUID
	Reference    string
	Link         *uuid.UUID
	Lines        []purchaseLine
	Total        int64
	Note         string
	Status       string
	SellerStatus string
	Change       []changeLine
	// ChangeVersion names the change as the seller's side made it
	// (ChangeVersion), mirrored with it.
	ChangeVersion string
	DeliveredAt   *time.Time
	CancelAskedAt *time.Time
	ShortAt       *time.Time
	ShortAgreedAt *time.Time
	// Short is the buyer's own count of what came of each line (Not all
	// came); InvoicedAt when the seller raised the order's invoice
	// (mirrored).
	Short      []int64
	InvoicedAt *time.Time
	// Offer: sent at the buyer's own prices, a deal (phase 7).
	Offer bool
	// DraftedBy is who drafted it, as the purchase order keeps them, and
	// CreatedAt when.
	DraftedBy string
	CreatedAt time.Time
	// Approved is what the order was weighed at against the buyer's
	// purchase limit when it was sent (stock.Purchases.SendTx); nil on an
	// order sent before that was kept, whose total stands for it.
	Approved *int64
}

// approved is what the buyer's order was approved at when it was sent.
func (p purchase) approved() int64 {
	if p.Approved != nil {
		return *p.Approved
	}
	return p.Total
}

func purchaseTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (purchase, error) {
	var p purchase
	var change, short []byte
	err := tx.QueryRow(ctx, `SELECT id, reference, link_id, total_kobo, note, status, COALESCE(seller_status, ''), change, delivered_at, cancel_asked_at,
		short_at, short_agreed_at, short, invoiced_at, offer, drafted_by, approved_kobo, COALESCE(change_version, ''), created_at FROM purchase_orders WHERE id = $1 FOR UPDATE`, id).Scan(&p.ID, &p.Reference, &p.Link, &p.Total, &p.Note, &p.Status,
		&p.SellerStatus, &change, &p.DeliveredAt, &p.CancelAskedAt, &p.ShortAt, &p.ShortAgreedAt, &short, &p.InvoicedAt, &p.Offer, &p.DraftedBy, &p.Approved, &p.ChangeVersion, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, fmt.Errorf("%w: no such purchase order", ErrNotFound)
	}
	if err != nil {
		return p, err
	}
	for _, f := range []struct {
		raw []byte
		to  any
	}{{change, &p.Change}, {short, &p.Short}} {
		if f.raw != nil {
			if err := json.Unmarshal(f.raw, f.to); err != nil {
				return p, err
			}
		}
	}
	p.Lines, err = stock.LinesTx(ctx, tx, p.ID)
	return p, err
}

// settled reports whether the buyer's receipt of a delivery was settled
// (its tap, or the day's end from the seller's count): something was
// received on the order.
func (p purchase) settled() bool {
	for _, l := range p.Lines {
		if l.Received > 0 {
			return true
		}
	}
	return false
}

func linesTotal(lines []OrderLine) int64 {
	var t int64
	for _, l := range lines {
		t += l.Quantity * l.PriceKobo
	}
	return t
}

// active reports whether the business in scope's link is still active: a
// mirror goes through only then (EnterTx would abort the transaction).
func active(ctx context.Context, tx pgx.Tx, link uuid.UUID) (bool, error) {
	l, err := GetTx(ctx, tx, link)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil && l.State == Active, err
}

func businessName(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (string, error) {
	var name string
	err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name)
	return name, err
}

// --- the seller's order ---

// basket is an order's lines as the storefront order's basket: its own
// item (the catalogue row stock is lowered from), or none.
func basket(lines []OrderLine) []storefront.Line {
	out := make([]storefront.Line, len(lines))
	for i, l := range lines {
		name := l.Item
		if l.Unit != "" {
			name += " (" + l.Unit + ")"
		}
		out[i] = storefront.Line{ID: l.ItemID, Name: name, Quantity: int(l.Quantity), PriceKobo: l.PriceKobo, LineKobo: l.Quantity * l.PriceKobo}
	}
	return out
}

// putLines writes an order's lines, and its basket and total from them.
func putLines(ctx context.Context, tx pgx.Tx, order uuid.UUID, lines []OrderLine) error {
	raw, _ := json.Marshal(lines)
	b, _ := json.Marshal(basket(lines))
	if _, err := tx.Exec(ctx, `UPDATE link_orders SET lines = $2, updated_at = now() WHERE order_id = $1`, order, raw); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE storefront_orders SET basket = $2, total_kobo = $3, updated_at = now() WHERE id = $1`, order, b, linesTotal(lines))
	return err
}

// sealCustomer seals the buyer as the order's customer, in the seller's
// scope: its name, and where it has its orders delivered. Its subject is
// the delivery number's, or the buyer business's own.
func sealCustomer(ctx context.Context, tx pgx.Tx, v Vault, seller, buyer uuid.UUID, name string, d DeliverTo) (map[string]any, string, error) {
	var env map[string]any
	var err error
	if d.Phone != "" {
		env, err = v.SealTx(ctx, tx, seller, "phone", d.Phone)
	} else {
		env, err = v.SealTx(ctx, tx, seller, "business", KeyPrefix+buyer.String())
	}
	if err != nil {
		return nil, "", err
	}
	subject, _ := env["subject"].(string)
	c, err := v.SealUnderTx(ctx, tx, seller, subject, "customer", storefront.Customer{Name: name, Phone: d.Phone, Address: d.Address})
	return c, subject, err
}

func fulfilment(d DeliverTo) string {
	if d.Address != "" {
		return "delivery"
	}
	return "pickup"
}

// orderIn is a new order in the seller's business.
type orderIn struct {
	seller, link, buyer, source uuid.UUID
	buyerName, reference, note  string
	status                      string // received, or proposed
	placed                      bool
	lines                       []OrderLine
	deliver                     DeliverTo
	// approvedTo is the most the buyer's own rules let the order be
	// accepted at with no new step of the buyer's; nil is no such rule.
	approvedTo *int64
}

// insertOrder writes a linked order into the seller's business (in its
// scope): the storefront order, under the buyer's reference unless
// another order has it, and its link_orders row. An order already written
// for the purchase order answers its id.
func insertOrder(ctx context.Context, tx pgx.Tx, v Vault, in orderIn) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT order_id FROM link_orders WHERE link_id = $1 AND source_id = $2`, in.link, in.source).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	// The seller's storefront, and the built-in order action of its home
	// front (fronts §5.5): the order names them, so it starts the order
	// workflow as an order from the page does. A seller without a
	// storefront takes the order under its own name, with no action.
	var sf, action, front *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT s.id, a.id, a.front_id FROM storefronts s
		LEFT JOIN storefront_actions a ON a.storefront_id = s.id AND a.kind = 'order' AND a.builtin WHERE s.tenant_id = $1`, in.seller).Scan(&sf, &action, &front); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	customer, subject, err := sealCustomer(ctx, tx, v, in.seller, in.buyer, in.buyerName, in.deliver)
	if err != nil {
		return id, err
	}
	_, hash := storefront.NewStatusKey() // no status page: the buyer follows its purchase order
	b, _ := json.Marshal(basket(in.lines))
	id = uuid.Must(uuid.NewV7())
	ref := in.reference
	for try := 0; ; try++ {
		tag, err := tx.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, basket,
			total_kobo, fulfilment, payment, action_id, front_id) VALUES ($1, $2, $3, 'trade', $4, $5, $6, $7, $8, $9, $10, $11, 'none', $12, $13)
			ON CONFLICT (reference) DO NOTHING`, id, in.seller, sf, ref, hash, in.status, customer, subject, b, linesTotal(in.lines), fulfilment(in.deliver), action, front)
		if err != nil {
			return id, err
		}
		if tag.RowsAffected() == 1 {
			break
		}
		if try == 4 {
			return id, errors.New("links: no free reference for the order")
		}
		ref = in.reference + "-" + newReference()[2:4]
	}
	raw, _ := json.Marshal(in.lines)
	_, err = tx.Exec(ctx, `INSERT INTO link_orders (order_id, tenant_id, link_id, buyer_tenant, buyer_name, source_id, purchase_reference, lines, note, placed_by_seller,
		approved_to_kobo) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, id, in.seller, in.link, in.buyer, in.buyerName, in.source, in.reference, raw, in.note, in.placed,
		in.approvedTo)
	return id, err
}

// WriteOrderTx is the worker's: a purchase order sent to a linked
// supplier, written into the supplier's business as an order. In the
// buyer's scope it takes the order off the list, reads where the buyer has
// its orders delivered and marks it received by the seller, then enters
// the seller's side. It tells no one when there is nothing to write
// (cancelled before it went, or the link no longer active: the order stays
// sent, unanswered, and says so).
func WriteOrderTx(ctx context.Context, tx pgx.Tx, v Vault, buyer, id uuid.UUID) (*Told, error) {
	if err := Undue(ctx, tx, buyer, "order", id); err != nil {
		return nil, err
	}
	p, err := purchaseTx(ctx, tx, id)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil || p.Link == nil || p.Status != "sent" || p.SellerStatus != "" {
		return nil, err
	}
	ok, err := active(ctx, tx, *p.Link)
	if err != nil {
		return nil, err
	}
	if !ok {
		_, err := tx.Exec(ctx, `UPDATE purchase_orders SET seller_note = 'The link with this supplier ended before the order reached it: cancel it, or send it again by chat.',
			updated_at = now() WHERE id = $1`, id)
		return nil, err
	}
	name, err := businessName(ctx, tx, buyer)
	if err != nil {
		return nil, err
	}
	deliver, err := purchaseDeliverToTx(ctx, tx, v, buyer, id)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET seller_status = 'received', updated_at = now() WHERE id = $1`, id); err != nil {
		return nil, err
	}
	// The buyer's own rule for what it orders goes with the order: the
	// most it may be accepted at with no new step of the buyer's is its
	// purchase limit, or what the order was approved at when sent if that
	// is more. Read here, in the buyer's scope; no limit, no such rule.
	var approvedTo *int64
	var set stock.Settings
	if set.PurchaseLimitKobo, err = stock.LimitForTx(ctx, tx, buyer, p.DraftedBy, p.CreatedAt); err != nil {
		return nil, err
	}
	if set.PurchaseLimitKobo != nil {
		most := max(*set.PurchaseLimitKobo, p.approved())
		approvedTo = &most
	}
	// A line of one of the seller's own items (ordered from its price
	// list or its shop) reaches the seller as that item: no name matching.
	// Only what the seller would see goes through the door: never how the
	// buyer treats the line, its stock item or its label (§7).
	lines := make([]OrderLine, len(p.Lines))
	for i, l := range p.Lines {
		lines[i] = OrderLine{Item: l.Item, Unit: l.Unit, Quantity: l.Quantity, PriceKobo: l.CostKobo, ProposedKobo: l.CostKobo}
		// A line that names no price asks for the price the buyer was
		// shown when it sent the order (stock.Purchases.SendTx), read here
		// from the buyer's own order: nothing the seller does after moves it.
		if l.CostKobo == 0 && !p.Offer {
			lines[i].ShownKobo = l.ShownKobo
		}
		if l.SellerItemID != "" {
			lines[i].ItemID, lines[i].Matched = l.SellerItemID, "linked"
		}
		// The seller's item the line was ordered as, or shown a price for,
		// and its unit then: what the line asks for, with its price.
		lines[i].AskedItemID, lines[i].AskedUnit = l.SellerItemID, ""
		if l.ShownItemID != "" && (l.SellerItemID == "" || l.SellerItemID == l.ShownItemID) {
			lines[i].AskedItemID, lines[i].AskedUnit = l.ShownItemID, l.ShownUnit
		}
	}
	detail, _ := json.Marshal(map[string]any{"reference": p.Reference})
	seller, err := EnterTx(ctx, tx, *p.Link, "link.order.sent", detail, Actor{Type: "system", ID: "link-orders"})
	if err != nil {
		return nil, err
	}
	// A linked line is priced by the seller's side, never by the buyer:
	// the list shared with the buyer, else its catalogue (MatchItemsTx,
	// which has the catalogue), else nothing until the seller says.
	list, err := linkPrices(ctx, tx, seller, *p.Link)
	if err != nil {
		return nil, err
	}
	qty := together(lines, list)
	for i := range lines {
		// The seller's item it is said to be, on the list: the seller reads
		// its own name and unit for it, never the buyer's (one not on the
		// list is named from the catalogue, MatchItemsTx).
		if it, ok := list[lines[i].ItemID]; ok {
			asSellersItem(&lines[i], it.Name, it.Unit)
		}
		if p.Offer {
			// An offer (phase 7): the buyer's own prices stand, against the
			// seller's for the same quantity.
			lines[i].PricedBy = PricedByOffer
			if lines[i].ItemID != "" {
				tmp := lines[i]
				tmp.PriceKobo, tmp.PricedBy = 0, ""
				if priceLine(&tmp, list, nil, qty) || tmp.PriceKobo > 0 {
					lines[i].ListKobo = tmp.PriceKobo
				}
			}
			continue
		}
		// Priced by the list, on the list's terms (priceLine); a line
		// outside them has no price until the seller's side gives one, so
		// the order is not accepted by itself (SellerPriced).
		if lines[i].ItemID != "" {
			lines[i].PriceKobo, lines[i].PricedBy = 0, ""
			priceLine(&lines[i], list, nil, qty)
		}
	}
	order, err := insertOrder(ctx, tx, v, orderIn{seller: seller, link: *p.Link, buyer: buyer, source: p.ID, buyerName: name, reference: p.Reference,
		note: p.Note, status: "received", lines: lines, deliver: deliver, approvedTo: approvedTo})
	if err != nil {
		return nil, err
	}
	if p.Offer {
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET deal_history = $2, deal_until = now() + $3 * interval '1 second' WHERE order_id = $1`,
			order, withStep(nil, dealStep("buyer", "", lines, false, p.Note)), int64(OfferFor/time.Second)); err != nil {
			return nil, err
		}
	}
	// For the seller's workflows (L6): a linked buyer's order.
	if err := QueueEventTx(ctx, tx, seller, EventOrderReceived, order.String(), map[string]any{"link": *p.Link, "business": name,
		"reference": p.Reference, "total_kobo": linesTotal(lines), "lines": lines, "note": p.Note}); err != nil {
		return nil, err
	}
	event := "ordered"
	if p.Offer {
		event = "offered"
	}
	return &Told{Tenant: seller, Event: event, Reference: p.Reference, From: name, Order: order, Purchase: p.ID, Link: *p.Link, FromTenant: buyer}, nil
}

// StepIn is what a step carries: the lines a change proposes, what was
// delivered of each line, and a word for the other side.
type StepIn struct {
	Lines     []OrderLine `json:"lines,omitempty"`
	Delivered []int64     `json:"delivered,omitempty"`
	Note      string      `json:"note,omitempty"`
	// AsTotal: a change that is a total, spread over the lines (phase 7);
	// Who: the person, as the deal's history names them.
	AsTotal bool   `json:"as_total,omitempty"`
	Who     string `json:"-"`
	// KeepDays keeps an accepted offer's prices for the buyer that many
	// days (the API's; 7, 14 or 30).
	KeepDays int `json:"keep_days,omitempty"`
	// TotalKobo: a seller's counter as one total, spread over the order's
	// lines by the API (CounterIn) before the step is taken.
	TotalKobo int64 `json:"total_kobo,omitempty"`
}

// Decisions DecideTx leaves to the storefront order's own Decide, once
// its transaction commits: accept, decline, cancel and complete move the
// order as any order moves (its stock, its rider, its run).
const (
	DecideAccept   = "accept"
	DecideDecline  = "decline"
	DecideCancel   = "cancel"
	DecideComplete = "complete"
)

// AcceptTx accepts an order from a linked business, in the seller's
// scope, with the leave to (PersonTx, UnattendedTx: gate.go). It answers
// the leave for the storefront order's own move (DecideAccept: its
// status, its stock, its run); a leave that carries no decision when the
// order is accepted already, or when the accept became the seller's
// change. A leave for another order, or made in another transaction,
// accepts nothing.
//
// The buyer is bound only to what it proposed. Where a line the seller's
// side priced is not at the price the buyer proposed, the accept is put
// to the buyer as the seller's change at those prices (as Taskiem's own
// "Our prices" is), whoever accepts: the order is accepted when the buyer
// takes it, by the buyer's own rules.
func AcceptTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, leave Leave, by Actor) (Order, Leave, error) {
	none := Leave{}
	if leave.order == uuid.Nil || !leave.accept {
		return Order{}, none, fmt.Errorf("%w: no leave to accept the order", ErrState)
	}
	o, err := GetOrderTx(ctx, tx, leave.order.String(), true)
	if err != nil {
		return o, none, err
	}
	if !leave.LeaveFor(tx, o.ID) {
		return o, none, fmt.Errorf("%w: no leave to accept %s", ErrState, o.Reference)
	}
	switch {
	case live(o.Status) || o.Status == OrderDelivered:
		return o, none, nil
	case o.Status != OrderReceived:
		return o, none, fmt.Errorf("%w: %s is %s", ErrState, o.Reference, o.Status)
	}
	for _, l := range o.Lines {
		if l.PriceKobo < 1 {
			return o, none, fmt.Errorf("%w: %s has no price; change the order to give it yours", ErrInvalid, l.Item)
		}
	}
	// An offer stands OfferFor (phase 7): a lapsed one is countered.
	if lapsed(o) {
		return o, none, fmt.Errorf("%w: their offer on %s has lapsed; send them your price instead", ErrState, o.Reference)
	}
	if !ProposedByBuyer(o.Lines) || o.aboveApproved() {
		note := SystemChangeNote
		if err := putChange(ctx, tx, o, o.Lines, StepIn{Note: note}, by); err != nil {
			return o, none, err
		}
		if err := orderAudit(ctx, tx, seller, "trade_order."+StepChange, o.Reference, o.ID, by); err != nil {
			return o, none, err
		}
		o, err = GetOrderTx(ctx, tx, o.ID.String(), false)
		return o, none, err
	}
	if o.DealOwnerAt != nil {
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET deal_owner_at = NULL, deal_owner_by = NULL WHERE order_id = $1`, o.ID); err != nil {
			return o, none, err
		}
	}
	// Over the buyer's limit, a person's accept is the seller's own call
	// (L5): the flag goes with it. With no person the gate refused it.
	if o.OverLimitAt != nil {
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET over_limit_at = NULL WHERE order_id = $1`, o.ID); err != nil {
			return o, none, err
		}
		if err := Undue(ctx, tx, seller, "credit", o.ID); err != nil {
			return o, none, err
		}
	}
	if err := orderAudit(ctx, tx, seller, "trade_order."+StepAccept, o.Reference, o.ID, by); err != nil {
		return o, none, err
	}
	o, err = GetOrderTx(ctx, tx, o.ID.String(), false)
	return o, decides(tx, o.ID, DecideAccept), err
}

// aboveApproved reports whether the order comes to more than the buyer's
// own rules let it be accepted at with no new step of the buyer's
// (ApprovedToKobo): above the buyer's purchase limit, and above what the
// order was approved at when it was sent.
func (o Order) aboveApproved() bool {
	return o.ApprovedToKobo != nil && linesTotal(o.Lines) > *o.ApprovedToKobo
}

// ProposedByBuyer reports whether every line the seller's side priced
// (its list, its catalogue, the seller itself) is at the price the buyer
// proposed. A line at the buyer's own price (its proposal, its offer) is
// what the buyer proposed. A line the buyer named no price for asks for
// the price it was shown when it sent the order (ShownKobo), and only
// that: the seller's price for it now, where it differs (the list or an
// item's price changed since, a price for this link alone, another item
// said for the line), is the seller's, and so is any price for a line
// the buyer was shown none for.
//
// The price is for an item: a line the buyer ordered as one of the
// seller's items, or was shown a price for, asks for that item in the
// unit the seller counted it in then (AskedItemID, AskedUnit). The line
// as another item, or in another unit, is the seller's, whatever its
// price and whoever priced it.
func ProposedByBuyer(lines []OrderLine) bool {
	for _, l := range lines {
		if l.PricedBy != "" && l.PricedBy != PricedByOffer && l.PriceKobo != asked(l) {
			return false
		}
		if !asAsked(l) {
			return false
		}
	}
	return true
}

// asAsked reports whether a line is still the seller's item the buyer
// asked for, in the unit it was counted in then; a line that asked for
// none is.
func asAsked(l OrderLine) bool {
	if l.AskedItemID == "" {
		return true
	}
	return l.ItemID == l.AskedItemID && (l.AskedUnit == "" || sameUnit(l.Unit, l.AskedUnit))
}

// asked is the price of one a line asks for: the buyer's own, else the
// one it was shown; 0 is none.
func asked(l OrderLine) int64 {
	if l.ProposedKobo != 0 {
		return l.ProposedKobo
	}
	return l.ShownKobo
}

// ChangeVersion names a seller's change by its lines: each line's place,
// the seller's item and unit, the quantity and the price. Two changes of
// the same lines are the same change; any other is another. It goes to
// the buyer with the change (MirrorOrderTx), and the buyer's side says
// which one its person saw when it takes or counters it (sameChange).
// "" is no change.
func ChangeVersion(change []OrderLine) string {
	if len(change) == 0 {
		return ""
	}
	h := sha256.New()
	for i, l := range change {
		fmt.Fprintf(h, "%d|%q|%q|%q|%d|%d\n", i, l.ItemID, l.Item, l.Unit, l.Quantity, l.PriceKobo)
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// sameChange reports whether the seller's change on its order is the one
// the buyer's side holds and its person saw: the version the person saw
// (seen; "" where the client sent none) is the version on the buyer's
// copy, that is the seller's change now, and each line of the copy is the
// seller's line, quantity for quantity and price for price. The seller's
// side is read in the same transaction, so what is weighed and applied
// on the buyer's side is what is applied on the seller's.
func sameChange(o Order, p purchase, seen string) bool {
	if o.Change == nil || len(o.Change) != len(p.Change) {
		return false
	}
	now := ChangeVersion(o.Change)
	if seen != "" && seen != now {
		return false
	}
	// A copy mirrored before versions were kept has none: its lines decide.
	if p.ChangeVersion != "" && p.ChangeVersion != now {
		return false
	}
	for i, l := range o.Change {
		if l.Quantity != p.Change[i].Quantity || l.PriceKobo != p.Change[i].CostKobo {
			return false
		}
	}
	return true
}

// putChange writes the seller's change on an order: lines, by the
// order's own lines' positions, each a quantity and a price. The order
// is changed, for the buyer to take within OfferFor.
func putChange(ctx context.Context, tx pgx.Tx, o Order, lines []OrderLine, in StepIn, by Actor) error {
	change := make([]OrderLine, len(o.Lines))
	for i, l := range o.Lines {
		change[i] = OrderLine{Item: l.Item, Unit: l.Unit, Quantity: lines[i].Quantity, PriceKobo: lines[i].PriceKobo, ItemID: l.ItemID, Matched: l.Matched,
			ProposedKobo: l.ProposedKobo, ShownKobo: l.ShownKobo, AskedItemID: l.AskedItemID, AskedUnit: l.AskedUnit, PricedBy: PricedBySeller}
	}
	// The seller's counter (phase 7): its prices against its own list.
	for i := range change {
		if change[i].ListKobo == 0 {
			change[i].ListKobo = o.Lines[i].ListKobo
		}
	}
	raw, _ := json.Marshal(change)
	hist := withStep(o.DealHistory, dealStep("seller", in.Who, change, in.AsTotal, in.Note))
	if _, err := tx.Exec(ctx, `UPDATE link_orders SET change = $2, seller_note = NULLIF($3, ''), deal_history = $4, deal_until = now() + $5 * interval '1 second',
		deal_owner_at = NULL, deal_owner_by = NULL, change_by = $6, updated_at = now() WHERE order_id = $1`, o.ID, raw, in.Note, hist, int64(OfferFor/time.Second),
		by.Type+":"+by.ID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'changed', updated_at = now() WHERE id = $1`, o.ID)
	return err
}

// DecideTx takes a seller's step on an order from a linked business, in
// the seller's scope: what is the linked order's own (a change, what was
// delivered, ready, a word, the buyer's request kept, its count agreed) is
// written here; it answers the leave for the decision that moves the
// order itself (DecideDecline and the rest), one that carries no
// decision when there is none. A step the order has already taken
// changes nothing. Accepting is AcceptTx's, which needs the leave to.
// The buyer's purchase order follows by the mirror.
//
// The rules for the order's status are here, for whoever takes the step:
// declined only while new or changed, cancelled only before anything is
// delivered, delivered only once accepted. A workflow run takes a step
// only while it is live in prod (decidesFor); a person's own rules are
// the caller's.
func DecideTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, ref, step string, in StepIn, by Actor) (Order, Leave, error) {
	none := Leave{}
	o, err := GetOrderTx(ctx, tx, ref, true)
	if err != nil {
		return o, none, err
	}
	if err := decidesFor(ctx, tx, seller, o, by); err != nil {
		return o, none, err
	}
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > 500 {
		return o, none, fmt.Errorf("%w: a word for them is up to 500 characters", ErrInvalid)
	}
	refuse := func() (Order, Leave, error) {
		return o, none, fmt.Errorf("%w: %s is %s", ErrState, o.Reference, o.Status)
	}
	note := func() error {
		if in.Note == "" {
			return nil
		}
		_, err := tx.Exec(ctx, `UPDATE link_orders SET seller_note = $2, updated_at = now() WHERE order_id = $1`, o.ID, in.Note)
		return err
	}
	decide := ""
	switch step {
	case StepAccept:
		// Accepting needs a leave (AcceptTx): the person's door, or the
		// checks for an order accepted with no person (gate.go).
		return o, none, fmt.Errorf("%w: an order is accepted with a leave to accept it", ErrState)
	case StepDecline:
		switch o.Status {
		case OrderDeclined:
			return o, none, nil
		case OrderReceived, OrderChanged:
		default:
			return refuse()
		}
		if err := note(); err != nil {
			return o, none, err
		}
		decide = DecideDecline
	case StepChange:
		if o.Status != OrderReceived && o.Status != OrderChanged {
			return refuse()
		}
		if err := checkChange(o.Lines, in.Lines); err != nil {
			return o, none, err
		}
		if err := putChange(ctx, tx, o, in.Lines, in, by); err != nil {
			return o, none, err
		}
	case StepReady:
		switch {
		case o.Status == OrderReady || o.Status == OrderDispatched || o.Status == OrderDelivered:
			return o, none, nil
		case o.Status != OrderAccepted:
			return refuse()
		}
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET ready_at = now(), seller_note = COALESCE(NULLIF($2, ''), seller_note), updated_at = now() WHERE order_id = $1`,
			o.ID, in.Note); err != nil {
			return o, none, err
		}
	case StepDispatched:
		switch {
		case o.Status == OrderDispatched || o.Status == OrderDelivered:
			return o, none, nil
		case o.Status != OrderAccepted && o.Status != OrderReady:
			return refuse()
		}
		if err := note(); err != nil {
			return o, none, err
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'dispatched', updated_at = now() WHERE id = $1`, o.ID); err != nil {
			return o, none, err
		}
	case StepDelivered:
		switch {
		case o.Status == OrderDelivered:
			return o, none, nil
		case !live(o.Status):
			return refuse()
		}
		got := in.Delivered
		if got == nil {
			got = make([]int64, len(o.Lines))
			for i, l := range o.Lines {
				got[i] = l.Quantity
			}
		}
		if len(got) != len(o.Lines) {
			return o, none, fmt.Errorf("%w: say what was delivered of each of the %d items", ErrInvalid, len(o.Lines))
		}
		some := false
		for i, n := range got {
			if n < 0 || n > 1_000_000 {
				return o, none, fmt.Errorf("%w: what was delivered of %s is a whole number", ErrInvalid, o.Lines[i].Item)
			}
			if n > o.Lines[i].Quantity {
				// More than was agreed is a change the buyer accepts, never a
				// delivery (and never billed).
				return o, none, fmt.Errorf("%w: %d %s is more than the %d ordered; change the order first", ErrInvalid, n, o.Lines[i].Item, o.Lines[i].Quantity)
			}
			o.Lines[i].Delivered = &got[i]
			some = some || n > 0
		}
		if !some {
			return o, none, fmt.Errorf("%w: nothing delivered is a cancel, not a delivery", ErrInvalid)
		}
		raw, _ := json.Marshal(o.Lines)
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET lines = $2, delivered_at = now(), seller_note = COALESCE(NULLIF($3, ''), seller_note), updated_at = now()
			WHERE order_id = $1`, o.ID, raw, in.Note); err != nil {
			return o, none, err
		}
		decide = DecideComplete
	case StepCancel:
		switch {
		case o.Status == OrderCancelled:
			return o, none, nil
		case !live(o.Status) && o.Status != OrderProposed:
			return refuse()
		}
		if err := note(); err != nil {
			return o, none, err
		}
		decide = DecideCancel
	case StepKeep:
		if o.CancelAskedAt == nil || !live(o.Status) {
			return o, none, fmt.Errorf("%w: %s was not asked to be cancelled", ErrState, o.Reference)
		}
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET cancel_asked_at = NULL, seller_note = NULLIF($2, ''), updated_at = now() WHERE order_id = $1`,
			o.ID, in.Note); err != nil {
			return o, none, err
		}
	case StepAgree:
		if o.Status != OrderDelivered || o.ShortAt == nil {
			return o, none, fmt.Errorf("%w: %s has no count of a short delivery to agree", ErrState, o.Reference)
		}
		if o.ShortAgreedAt != nil {
			return o, none, nil
		}
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET short_agreed_at = now(), seller_note = 'Agreed to your count of what came.', updated_at = now()
			WHERE order_id = $1`, o.ID); err != nil {
			return o, none, err
		}
		if o.InvoiceAt == InvoiceAtDelivered && o.InvoiceID == nil {
			if err := dueTx(ctx, tx, seller, "invoice", o.ID, 0); err != nil {
				return o, none, err
			}
		}
	default:
		return o, none, fmt.Errorf("%w: a step is one of %s", ErrInvalid, strings.Join(SellerSteps, ", "))
	}
	if err := orderAudit(ctx, tx, seller, "trade_order."+step, o.Reference, o.ID, by); err != nil {
		return o, none, err
	}
	o, err = GetOrderTx(ctx, tx, o.ID.String(), false)
	return o, decides(tx, o.ID, decide), err
}

func orderAudit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, action, ref string, id uuid.UUID, by Actor) error {
	raw, _ := json.Marshal(map[string]any{"order_id": id, "by": by.Type + ":" + by.ID})
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'storefront', $2, $3, $4)`, tenant, action, ref, raw)
	return err
}

// --- the mirror ---

// MirrorOrderTx is the worker's: the seller's order, as it now is,
// mirrored to the buyer's purchase order. In the seller's scope it takes
// the order off the list (and puts an invoice raised at acceptance on it),
// then enters the buyer's side and writes the seller's status, word,
// change, what was delivered and the agreed prices; it answers who to
// tell of what changed, nil when nothing the buyer sees did.
func MirrorOrderTx(ctx context.Context, tx pgx.Tx, seller, id uuid.UUID) (*Told, error) {
	if err := Undue(ctx, tx, seller, "mirror", id); err != nil {
		return nil, err
	}
	o, err := GetOrderTx(ctx, tx, id.String(), false)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if o.Delivery != nil {
		// A delivery for a linked business has no purchase order to
		// mirror to, and no invoice until phase 4: dispatch keeps both
		// sides in step itself (deliveries.go).
		return nil, nil
	}
	if (live(o.Status) || o.Status == OrderDelivered) && o.InvoiceAt == InvoiceAtAccepted && o.InvoiceID == nil {
		if err := dueTx(ctx, tx, seller, "invoice", o.ID, 0); err != nil {
			return nil, err
		}
	}
	ok, err := active(ctx, tx, o.LinkID)
	if err != nil || !ok {
		return nil, err
	}
	name, err := businessName(ctx, tx, seller)
	if err != nil {
		return nil, err
	}
	detail, _ := json.Marshal(map[string]any{"reference": o.Reference, "status": o.Status})
	buyer, err := EnterTx(ctx, tx, o.LinkID, "link.order.mirror", detail, Actor{Type: "system", ID: "link-orders"})
	if err != nil {
		return nil, err
	}
	p, err := purchaseTx(ctx, tx, o.Purchase)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	was := p.SellerStatus
	now := o.Status
	// The lines: the agreed prices once accepted, and what came once
	// delivered (all of each, when a rider delivered it).
	accepted := live(now) || now == OrderDelivered
	var total int64
	for i := range p.Lines {
		if i >= len(o.Lines) {
			break
		}
		if accepted {
			p.Lines[i].CostKobo = o.Lines[i].PriceKobo
		}
		if now == OrderDelivered {
			n := o.Lines[i].Quantity
			if o.Lines[i].Delivered != nil {
				n = *o.Lines[i].Delivered
			}
			p.Lines[i].Delivered = &n
		}
	}
	for _, l := range p.Lines {
		total += l.Quantity * l.CostKobo
	}
	var change []byte
	version := ""
	if now == OrderChanged && len(o.Change) == len(p.Lines) {
		version = o.ChangeVersion
		pl := make([]changeLine, len(p.Lines))
		for i, l := range p.Lines {
			pl[i] = changeLine{ItemID: l.ItemID, Item: l.Item, Unit: l.Unit, Quantity: o.Change[i].Quantity, CostKobo: o.Change[i].PriceKobo}
			if c := o.Change[i]; !asAsked(c) {
				pl[i].SellerItemID, pl[i].SellerItem, pl[i].SellerUnit = c.ItemID, c.Item, c.Unit
			}
		}
		change, _ = json.Marshal(pl)
	}
	if err := stock.SaveLinesTx(ctx, tx, p.ID, p.Lines); err != nil {
		return nil, err
	}
	counter := ""
	// A change, and each change after it: the buyer is told of the one
	// that now stands, never left reading an older one.
	another := now == OrderChanged && (was != OrderChanged || version != p.ChangeVersion)
	if another {
		counter = changeWords(o.Lines, o.Change, o.SellerNote)
	}
	status := p.Status
	switch {
	case accepted && p.Status == "sent":
		status = "confirmed"
	case (now == OrderDeclined || now == OrderCancelled) && (p.Status == "sent" || p.Status == "confirmed" || p.Status == "drafted"):
		status = "cancelled"
	}
	keepAsk := o.CancelAskedAt != nil && live(now)
	if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET seller_status = $2, seller_note = NULLIF($3, ''), change = $4,
		total_kobo = CASE WHEN $5 THEN $6 ELSE total_kobo END, status = $7,
		confirmed_at = CASE WHEN $7 = 'confirmed' THEN COALESCE(confirmed_at, now()) ELSE confirmed_at END,
		confirmed_how = CASE WHEN $7 = 'confirmed' THEN COALESCE(confirmed_how, 'supplier') ELSE confirmed_how END,
		cancelled_at = CASE WHEN $7 = 'cancelled' THEN COALESCE(cancelled_at, now()) ELSE cancelled_at END,
		delivered_at = CASE WHEN $8 THEN COALESCE(delivered_at, now()) ELSE delivered_at END,
		cancel_asked_at = CASE WHEN $9 THEN cancel_asked_at END,
		short_agreed_at = $10,
		counter = CASE WHEN $11 <> '' THEN $11 ELSE counter END, counter_at = CASE WHEN $11 <> '' THEN now() ELSE counter_at END,
		invoiced_at = CASE WHEN $12 THEN COALESCE(invoiced_at, now()) ELSE invoiced_at END,
		deal_history = $13, deal_until = $14, change_version = NULLIF($15, ''),
		updated_at = now() WHERE id = $1`,
		p.ID, now, o.SellerNote, change, accepted, total, status, now == OrderDelivered, keepAsk, o.ShortAgreedAt, counter, o.InvoiceID != nil,
		dealJSON(o.DealHistory), o.DealUntil, version); err != nil {
		return nil, err
	}
	// The seller agreed the buyer's count of a short delivery: what the
	// buyer received above its count (the seller's count, taken after the
	// day) is adjusted off its stock by the worker (kind adjust), tried
	// again until it is.
	if o.ShortAgreedAt != nil && p.ShortAgreedAt == nil && p.ShortAt != nil && p.settled() {
		if err := dueTx(ctx, tx, buyer, "adjust", p.ID, 0); err != nil {
			return nil, err
		}
	}
	if now == OrderDelivered && p.DeliveredAt == nil {
		if err := dueTx(ctx, tx, buyer, "receipt", p.ID, ReceiptAfter); err != nil {
			return nil, err
		}
		// For the buyer's workflows (L6): its order delivered.
		var supplier string
		if err := tx.QueryRow(ctx, `SELECT s.name FROM purchase_orders p JOIN suppliers s ON s.id = p.supplier_id WHERE p.id = $1`, p.ID).Scan(&supplier); err != nil {
			return nil, err
		}
		// The buyer's own lines (its items), never the seller's catalogue rows.
		if err := QueueEventTx(ctx, tx, buyer, EventOrderDelivered, p.ID.String(), map[string]any{"link": o.LinkID, "business": supplier,
			"reference": p.Reference, "purchase_id": p.ID, "total_kobo": total, "lines": p.Lines}); err != nil {
			return nil, err
		}
	}
	event := ""
	switch {
	case now != was:
		switch now {
		case OrderChanged:
			event = StepChange
		case OrderAccepted:
			if was != OrderChanged && was != OrderProposed {
				event = StepAccept
			}
		case OrderReady:
			event = StepReady
		case OrderDispatched:
			event = StepDispatched
		case OrderDelivered:
			event = StepDelivered
		case OrderDeclined:
			event = StepDecline
		case OrderCancelled:
			switch {
			case p.Status == "cancelled": // the buyer cancelled it
			case p.CancelAskedAt != nil:
				event = "cancel_agreed"
			default:
				event = StepCancel
			}
		}
	case another:
		event = StepChange
	case p.CancelAskedAt != nil && !keepAsk && live(now):
		event = StepKeep
	case o.ShortAgreedAt != nil && p.ShortAgreedAt == nil:
		event = StepAgree
	}
	if event == "" {
		return nil, nil
	}
	return &Told{Tenant: buyer, Event: event, Reference: o.Reference, From: name, Order: o.ID, Purchase: p.ID, Link: o.LinkID, FromTenant: seller,
		ChangeVersion: version}, nil
}

// checkChange checks the lines a seller proposes: one per line of the
// order, in its order, each a quantity from 0 (cannot supply) and a price,
// with something left to supply.
func checkChange(cur, next []OrderLine) error {
	if len(next) != len(cur) {
		return fmt.Errorf("%w: a change gives each of the %d items a quantity and a price", ErrInvalid, len(cur))
	}
	var total int64
	some := false
	for i, l := range next {
		if l.Quantity < 0 || l.Quantity > 1_000_000 {
			return fmt.Errorf("%w: how many %s is a whole number from 0", ErrInvalid, cur[i].Item)
		}
		if l.PriceKobo < 0 || l.PriceKobo > 10_000_000_000 || (l.Quantity > 0 && l.PriceKobo < 1) {
			return fmt.Errorf("%w: give %s a price", ErrInvalid, cur[i].Item)
		}
		total += l.Quantity * l.PriceKobo
		some = some || l.Quantity > 0
	}
	if !some {
		return fmt.Errorf("%w: a change that supplies nothing is a decline", ErrInvalid)
	}
	if total > 10_000_000_000 {
		return fmt.Errorf("%w: an order is at most ₦100,000,000", ErrInvalid)
	}
	return nil
}

// changeWords says a change in words, for the purchase order's counter
// (what an unlinked supplier's Change says too).
func changeWords(cur, next []OrderLine, note string) string {
	var parts []string
	for i, l := range next {
		if i >= len(cur) {
			break
		}
		was := cur[i]
		if !asAsked(l) && l.Quantity > 0 {
			// Another item than the one asked for, or in another unit.
			as := l.Item
			if l.Unit != "" {
				as += " (" + l.Unit + ")"
			}
			parts = append(parts, fmt.Sprintf("%d %s at %s, in place of what you ordered", l.Quantity, as, naira(l.PriceKobo)))
			continue
		}
		switch {
		case l.Quantity == 0:
			parts = append(parts, "no "+was.Item)
		case l.Quantity != was.Quantity && l.PriceKobo != was.PriceKobo:
			parts = append(parts, fmt.Sprintf("%d %s at %s", l.Quantity, was.Item, naira(l.PriceKobo)))
		case l.Quantity != was.Quantity:
			parts = append(parts, fmt.Sprintf("%d %s", l.Quantity, was.Item))
		case l.PriceKobo != was.PriceKobo:
			parts = append(parts, fmt.Sprintf("%s at %s", was.Item, naira(l.PriceKobo)))
		}
	}
	w := strings.Join(parts, ", ")
	if w == "" {
		w = "the same items"
	}
	if note != "" {
		w += ". " + note
	}
	if len([]rune(w)) > 1000 {
		w = string([]rune(w)[:1000])
	}
	return w
}

func naira(kobo int64) string {
	n := kobo / 100
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if k := kobo % 100; k != 0 {
		return fmt.Sprintf("₦%s.%02d", s, k)
	}
	return "₦" + s
}

// dueTx puts linked-order work on the list of the business in scope.
func dueTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, kind string, id uuid.UUID, after time.Duration) error {
	_, err := tx.Exec(ctx, `INSERT INTO link_orders_due (tenant_id, kind, object_id, due_at) VALUES ($1, $2, $3, now() + $4 * interval '1 second')
		ON CONFLICT (tenant_id, kind, object_id) DO UPDATE SET due_at = EXCLUDED.due_at, tries = 0`, tenant, kind, id, int64(after/time.Second))
	return err
}

// Undue takes linked-order work off the list of the business in scope.
func Undue(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, kind string, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM link_orders_due WHERE tenant_id = $1 AND kind = $2 AND object_id = $3`, tenant, kind, id)
	return err
}

// Due is linked-order work the worker claimed.
type Due struct {
	Tenant uuid.UUID
	Kind   string
	ID     uuid.UUID
}

// ClaimOrders claims linked-order work due, across businesses.
func ClaimOrders(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, limit int) ([]Due, error) {
	rows, err := q.Query(ctx, `SELECT tenant_id, kind, object_id FROM taskiem_link_orders_claim($1)`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Due, error) {
		var d Due
		return d, r.Scan(&d.Tenant, &d.Kind, &d.ID)
	})
}

// --- the buyer's steps ---

// Buyer's answers to a cancel.
const (
	CancelDone  = "cancelled" // cancelled on both sides
	CancelAsked = "asked"     // accepted already: the seller is asked
)

// orderOf is the seller's order for a purchase order, in the seller's
// scope, locked.
func orderOf(ctx context.Context, tx pgx.Tx, link, source uuid.UUID) (Order, error) {
	return scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+orderFrom+` WHERE o.link_id = $1 AND o.source_id = $2 FOR UPDATE OF o, s`, link, source))
}

// CancelOrderTx cancels a purchase order sent to a linked supplier, in the
// buyer's scope: before the seller accepts it (or while it is a draft the
// seller proposed), on both sides; after, it asks the seller, who answers
// (StepCancel or StepKeep). Once anything is delivered or received,
// neither side cancels.
func CancelOrderTx(ctx context.Context, tx pgx.Tx, buyer, id uuid.UUID, by Actor) (string, *Told, error) {
	p, err := purchaseTx(ctx, tx, id)
	if err != nil {
		return "", nil, err
	}
	if p.Link == nil {
		return "", nil, fmt.Errorf("%w: %s did not go to a linked business", ErrInvalid, p.Reference)
	}
	if p.Status == "cancelled" {
		return CancelDone, nil, nil
	}
	proposed := p.Status == "drafted" && p.SellerStatus == OrderProposed
	if p.Status != "sent" && p.Status != "confirmed" && !proposed {
		return "", nil, fmt.Errorf("%w: %s has goods received on it", ErrState, p.Reference)
	}
	how := CancelDone
	switch p.SellerStatus {
	case "", OrderReceived, OrderChanged, OrderProposed:
		if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET status = 'cancelled', cancelled_at = now(), seller_status = CASE WHEN seller_status IS NULL THEN NULL ELSE 'cancelled' END,
			change = NULL, change_version = NULL, updated_at = now() WHERE id = $1`, id); err != nil {
			return "", nil, err
		}
		if err := Undue(ctx, tx, buyer, "order", id); err != nil {
			return "", nil, err
		}
	case OrderAccepted, OrderReady, OrderDispatched:
		if p.CancelAskedAt != nil {
			return CancelAsked, nil, nil
		}
		how = CancelAsked
		if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET cancel_asked_at = now(), updated_at = now() WHERE id = $1`, id); err != nil {
			return "", nil, err
		}
	default:
		return "", nil, fmt.Errorf("%w: %s was delivered", ErrState, p.Reference)
	}
	words := map[string]string{CancelDone: "cancelled", CancelAsked: "cancel_asked"}[how]
	if err := stockAuditTx(ctx, tx, buyer, "purchase."+words, p.Reference, id, by); err != nil {
		return "", nil, err
	}
	if p.SellerStatus == "" {
		return how, nil, nil // not yet in the seller's business: the worker finds it cancelled
	}
	ok, err := active(ctx, tx, *p.Link)
	if err != nil || !ok {
		return how, nil, err
	}
	name, err := businessName(ctx, tx, buyer)
	if err != nil {
		return "", nil, err
	}
	detail, _ := json.Marshal(map[string]any{"reference": p.Reference})
	seller, err := EnterTx(ctx, tx, *p.Link, "link.order."+words, detail, by)
	if err != nil {
		return "", nil, err
	}
	o, err := orderOf(ctx, tx, *p.Link, p.ID)
	if err != nil {
		return "", nil, err
	}
	if how == CancelDone {
		if o.Status != OrderReceived && o.Status != OrderChanged && o.Status != OrderProposed && o.Status != OrderCancelled {
			// Accepted a moment ago: the whole cancel is undone, and asked again.
			return "", nil, fmt.Errorf("%w: %s accepted %s a moment ago; ask again to cancel it", ErrState, name, p.Reference)
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'cancelled', decided_by = COALESCE(decided_by, $2), decided_at = COALESCE(decided_at, now()),
			updated_at = now() WHERE id = $1 AND status IN ('received', 'changed', 'proposed')`, o.ID, "link:"+name); err != nil {
			return "", nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET change = NULL, updated_at = now() WHERE order_id = $1`, o.ID); err != nil {
			return "", nil, err
		}
	} else {
		// Asked of an order the buyer's copy says is accepted and on its
		// way: the seller's own order says so too, or nothing is asked (it
		// was delivered, or ended, a moment ago).
		if !live(o.Status) {
			return "", nil, fmt.Errorf("%w: %s is %s with %s now; look again", ErrState, p.Reference, o.Status, name)
		}
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET cancel_asked_at = now(), updated_at = now() WHERE order_id = $1`, o.ID); err != nil {
			return "", nil, err
		}
	}
	event := map[string]string{CancelDone: "cancelled_by_buyer", CancelAsked: "cancel_asked"}[how]
	return how, &Told{Tenant: seller, Event: event, Reference: p.Reference, From: name, Order: o.ID, Purchase: p.ID, Link: *p.Link, FromTenant: buyer}, nil
}

// AcceptChangeTx takes the seller's change on a purchase order, in the
// buyer's scope: its lines become the seller's (quantities and prices),
// and the order is accepted on both sides, as the seller proposed it.
// The seller's stock is lowered once it commits (the caller's).
//
// table is the seller's catalogue table as read for this accept, for a
// change Taskiem made at the catalogue's prices (Ask.Table): nil the
// first time, and the refusal names what to read.
//
// seen is the version of the change the person saw (ChangeVersion), as
// the client sent it; "" where it sent none, and the version on the
// buyer's own copy stands for it. Either way the change is taken only
// when it is the seller's change now, line for line (sameChange): one the
// seller made since, not yet mirrored, is never taken unseen.
func AcceptChangeTx(ctx context.Context, tx pgx.Tx, buyer, id uuid.UUID, by Actor, table *TablePrices, seen string) (*Told, error) {
	p, err := purchaseTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if p.Link == nil || p.SellerStatus != OrderChanged || p.Change == nil {
		return nil, fmt.Errorf("%w: %s has no change to accept", ErrState, p.Reference)
	}
	if seen != "" && seen != p.ChangeVersion {
		return nil, fmt.Errorf("%w: their answer on %s changed; look again", ErrState, p.Reference)
	}
	if p.Status != "sent" && p.Status != "confirmed" {
		return nil, fmt.Errorf("%w: %s is %s", ErrState, p.Reference, p.Status)
	}
	// A line the change makes another of the seller's items (or the item
	// in another unit): the buyer's line is that item from here on, and
	// how the buyer treats it is asked again, never taken from the item it
	// ordered.
	type swap struct {
		line uuid.UUID
		item string
	}
	var swapped []swap
	var lines []purchaseLine
	var total int64
	for i, l := range p.Lines {
		if i >= len(p.Change) || p.Change[i].Quantity == 0 {
			continue
		}
		l.Quantity, l.CostKobo = p.Change[i].Quantity, p.Change[i].CostKobo
		if p.Change[i].SellerItem != "" {
			swapped = append(swapped, swap{l.ID, p.Change[i].SellerItemID})
		}
		lines = append(lines, l)
		total += l.Quantity * l.CostKobo
	}
	if len(lines) == 0 {
		// Nothing of it can come: a confirmed order of no lines is no
		// order. Cancel it instead.
		return nil, fmt.Errorf("%w: their answer leaves nothing on %s; cancel it instead", ErrState, p.Reference)
	}
	// The buyer's own rule for what it orders (stock.SendTx): a change
	// that takes the order above the business's limit, and above what
	// was approved when it was sent, is approved by a person who did not
	// draft the order.
	if err := secondApproval(ctx, tx, buyer, p, total, by); err != nil {
		return nil, err
	}
	if err := stock.SaveLinesTx(ctx, tx, id, lines); err != nil {
		return nil, err
	}
	for _, s := range swapped {
		if _, err := tx.Exec(ctx, `UPDATE purchase_lines SET seller_item_id = NULLIF($2, ''), treatment = 'record', stock_item_id = NULL, uses = 1, to_confirm = true
			WHERE id = $1 AND received = 0`, s.line, s.item); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET total_kobo = $2, status = 'confirmed', confirmed_at = now(), confirmed_how = 'supplier',
		seller_status = 'accepted', change = NULL, change_version = NULL, updated_at = now() WHERE id = $1`, id, total); err != nil {
		return nil, err
	}
	if err := stockAuditTx(ctx, tx, buyer, "purchase.change_accepted", p.Reference, id, by); err != nil {
		return nil, err
	}
	ok, err := active(ctx, tx, *p.Link)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: the link with this supplier has ended", ErrState)
	}
	name, err := businessName(ctx, tx, buyer)
	if err != nil {
		return nil, err
	}
	detail, _ := json.Marshal(map[string]any{"reference": p.Reference})
	seller, err := EnterTx(ctx, tx, *p.Link, "link.order.change_accepted", detail, by)
	if err != nil {
		return nil, err
	}
	o, err := orderOf(ctx, tx, *p.Link, p.ID)
	if err != nil {
		return nil, err
	}
	if o.Status != OrderChanged || !sameChange(o, p, seen) {
		return nil, fmt.Errorf("%w: their answer on %s changed; look again", ErrState, p.Reference)
	}
	// No person at the seller is here: the change is taken only while
	// the seller's side still stands by it (gate.go).
	leave, err := unattended(ctx, tx, seller, o, Ask{Way: ByBuyer, Table: table})
	if err != nil {
		return nil, buyersWords(err, o)
	}
	if !leave.LeaveFor(tx, o.ID) {
		return nil, fmt.Errorf("%w: no leave to accept %s", ErrState, o.Reference)
	}
	var kept []OrderLine
	for _, l := range o.Change {
		if l.Quantity > 0 {
			kept = append(kept, l)
		}
	}
	if err := putLines(ctx, tx, o.ID, kept); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE link_orders SET change = NULL, change_by = NULL, updated_at = now() WHERE order_id = $1`, o.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'accepted', decided_by = $2, decided_at = now(), updated_at = now() WHERE id = $1`,
		o.ID, "link:"+name); err != nil {
		return nil, err
	}
	if err := DueStockTx(ctx, tx, seller, o.ID); err != nil {
		return nil, err
	}
	return &Told{Tenant: seller, Event: "change_accepted", Reference: p.Reference, From: name, Order: o.ID, Purchase: p.ID, Link: *p.Link, FromTenant: buyer}, nil
}

// secondApproval applies the buyer in scope's purchase limit to a
// seller's change it takes: the order was approved at what it was
// weighed at when sent (its own prices, and the prices it was shown for
// the lines that named none); taking it higher, above the limit, is a
// new approval. A person signed in themselves gives it, who is not the
// person behind the draft (their own, their API key's, a run they
// started: stock.SecondPersonTx); never a workflow, a key or Taskiem
// itself (stock.ErrSecondApproval).
func secondApproval(ctx context.Context, tx pgx.Tx, buyer uuid.UUID, p purchase, total int64, by Actor) error {
	var set stock.Settings
	var err error
	if set.PurchaseLimitKobo, err = stock.LimitForTx(ctx, tx, buyer, p.DraftedBy, p.CreatedAt); err != nil {
		return err
	}
	if set.PurchaseLimitKobo == nil || total <= *set.PurchaseLimitKobo || total <= p.approved() {
		return nil
	}
	limit := storefront.FormatNaira(*set.PurchaseLimitKobo)
	if by.Type != "user" || !stock.SignedIn(by.ID) {
		return fmt.Errorf("%w: their answer takes %s to %s, above your limit of %s, so a person approves it", stock.ErrSecondApproval, p.Reference, storefront.FormatNaira(total), limit)
	}
	_, drafter, err := stock.SecondPersonTx(ctx, tx, by.ID, p.DraftedBy)
	if err != nil {
		return err
	}
	if drafter {
		return fmt.Errorf("%w: their answer takes %s to %s, above your limit of %s, and you drafted it", stock.ErrSecondApproval, p.Reference, storefront.FormatNaira(total), limit)
	}
	return nil
}

// DueStockTx puts an accepted order's stock on the seller in scope's
// list: lowered once the acceptance commits (the caller's, at once, or
// the worker's, tried again), never forgotten.
func DueStockTx(ctx context.Context, tx pgx.Tx, seller, order uuid.UUID) error {
	return dueTx(ctx, tx, seller, "stock", order, 0)
}

// Receipt is the buyer's word on a delivery: all came (Short nil), or Not
// all came, with what came of each line.
type Receipt struct {
	Short []int64
}

// ToReceive is what a delivered purchase order still has to receive, by
// item, from the seller's count: what the buyer's tap or the day's end
// records (stock.ReceiveTx). Short counts instead give what the buyer
// counted, less what it already recorded. After the day (the seller's
// count received already), Not all came moves no stock: it is a dispute
// the seller's agreement settles, with the adjustment (§17).
func ToReceive(ctx context.Context, tx pgx.Tx, id uuid.UUID, short []int64) (map[string]int64, string, error) {
	p, err := purchaseTx(ctx, tx, id)
	if err != nil {
		return nil, "", err
	}
	if p.Link == nil || p.SellerStatus != OrderDelivered {
		return nil, p.Reference, fmt.Errorf("%w: %s is not delivered yet", ErrState, p.Reference)
	}
	if p.ShortAt != nil {
		return nil, p.Reference, fmt.Errorf("%w: you said what came of %s already", ErrState, p.Reference)
	}
	if short != nil && len(short) != len(p.Lines) {
		return nil, p.Reference, fmt.Errorf("%w: say what came of each of the %d items", ErrInvalid, len(p.Lines))
	}
	got := map[string]int64{}
	for i, l := range p.Lines {
		n := int64(0)
		if l.Delivered != nil {
			n = *l.Delivered
		}
		if short != nil {
			if short[i] < 0 || short[i] > l.Quantity {
				return nil, p.Reference, fmt.Errorf("%w: what came of %s is a whole number up to the %d ordered", ErrInvalid, l.Item, l.Quantity)
			}
			n = short[i]
		}
		if n > l.Received && (short == nil || !p.settled()) {
			got[l.ItemID] = n - l.Received
		}
	}
	return got, p.Reference, nil
}

// ReceiptTx settles the buyer's receipt of a delivery, in the buyer's
// scope, after what came was recorded (stock.ReceiveTx, the same
// transaction): the day's wait taken off, Not all came kept, and the
// seller told through the door, where an invoice raised on delivery comes
// due (what came when it was all, or once the seller agrees the count).
func ReceiptTx(ctx context.Context, tx pgx.Tx, buyer, id uuid.UUID, r Receipt, by Actor) (*Told, error) {
	p, err := purchaseTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if p.Link == nil || p.SellerStatus != OrderDelivered || p.ShortAt != nil {
		return nil, fmt.Errorf("%w: %s has no delivery to settle", ErrState, p.Reference)
	}
	// The day's wait, put on the list at delivery, is what is settled:
	// gone, the receipt was settled already (All came, or the day's end
	// from the seller's count). Not all came after that is still a
	// dispute on the order's card (§17): the count is kept, no stock
	// moves, and the seller's agreement brings the adjustment and the
	// credit.
	tag, err := tx.Exec(ctx, `DELETE FROM link_orders_due WHERE tenant_id = $1 AND kind = 'receipt' AND object_id = $2`, buyer, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 && (r.Short == nil || !p.settled()) {
		return nil, fmt.Errorf("%w: you said what came of %s already", ErrState, p.Reference)
	}
	event := "received"
	if r.Short != nil {
		event = "short"
		if len(r.Short) != len(p.Lines) {
			return nil, fmt.Errorf("%w: say what came of each of the %d items", ErrInvalid, len(p.Lines))
		}
		raw, _ := json.Marshal(r.Short)
		if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET short = $2, short_at = now(), updated_at = now() WHERE id = $1`, id, raw); err != nil {
			return nil, err
		}
	}
	ok, err := active(ctx, tx, *p.Link)
	if err != nil || !ok {
		return nil, err
	}
	name, err := businessName(ctx, tx, buyer)
	if err != nil {
		return nil, err
	}
	detail, _ := json.Marshal(map[string]any{"reference": p.Reference})
	seller, err := EnterTx(ctx, tx, *p.Link, "link.order."+event, detail, by)
	if err != nil {
		return nil, err
	}
	o, err := orderOf(ctx, tx, *p.Link, p.ID)
	if err != nil {
		return nil, err
	}
	if r.Short != nil {
		raw, _ := json.Marshal(r.Short)
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET short = $2, short_at = now(), updated_at = now() WHERE order_id = $1`, o.ID, raw); err != nil {
			return nil, err
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE link_orders SET receipt_at = now(), updated_at = now() WHERE order_id = $1`, o.ID); err != nil {
			return nil, err
		}
		if o.InvoiceAt == InvoiceAtDelivered && o.InvoiceID == nil {
			if err := dueTx(ctx, tx, seller, "invoice", o.ID, 0); err != nil {
				return nil, err
			}
		}
	}
	return &Told{Tenant: seller, Event: event, Reference: p.Reference, From: name, Order: o.ID, Purchase: p.ID, Link: *p.Link, FromTenant: buyer}, nil
}

// InvoiceLines is what an order's invoice charges: what was agreed when it
// is raised at acceptance; what came when raised on delivery (the
// seller's count, or the buyer's once agreed); never more than was
// agreed.
func (o Order) InvoiceLines() []OrderLine {
	var out []OrderLine
	for i, l := range o.Lines {
		n := l.Quantity
		if o.InvoiceAt == InvoiceAtDelivered {
			if l.Delivered != nil {
				n = *l.Delivered
			}
			if o.ShortAgreedAt != nil && i < len(o.Short) {
				n = o.Short[i]
			}
		}
		n = min(n, l.Quantity)
		if n > 0 {
			out = append(out, OrderLine{Item: l.Item, Unit: l.Unit, Quantity: n, PriceKobo: l.PriceKobo})
		}
	}
	return out
}

// billed is what the order's invoice charged of a line: what was agreed
// when raised at acceptance, else what the seller delivered.
func (o Order) billed(l OrderLine) int64 {
	n := l.Quantity
	if o.InvoiceAt == InvoiceAtDelivered && l.Delivered != nil {
		n = *l.Delivered
	}
	return min(n, l.Quantity)
}

// ShortKobo is what a short delivery the seller agreed takes off an order
// already invoiced (at acceptance, or on delivery from the seller's count
// after the day): the agreed price of what was billed and did not come.
func (o Order) ShortKobo() int64 {
	var t int64
	for i, l := range o.Lines {
		if b := o.billed(l); i < len(o.Short) && o.Short[i] < b {
			t += (b - o.Short[i]) * l.PriceKobo
		}
	}
	return t
}

// SetInvoiceTx records the invoice raised for an order, in the seller's
// scope, and takes the work off the list.
func SetInvoiceTx(ctx context.Context, tx pgx.Tx, seller, order, invoice uuid.UUID) error {
	if _, err := tx.Exec(ctx, `UPDATE link_orders SET invoice_id = $2, updated_at = now() WHERE order_id = $1 AND invoice_id IS NULL`, order, invoice); err != nil {
		return err
	}
	return Undue(ctx, tx, seller, "invoice", order)
}

// NoteInvoiceTx keeps an invoice raised for an order before it is sent,
// so a retry sends the same one.
func NoteInvoiceTx(ctx context.Context, tx pgx.Tx, order, invoice uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE link_orders SET invoice_id = $2, updated_at = now() WHERE order_id = $1 AND invoice_id IS NULL`, order, invoice)
	return err
}

func stockAuditTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, action, ref string, id uuid.UUID, by Actor) error {
	raw, _ := json.Marshal(map[string]any{"purchase_id": id, "by": by.Type + ":" + by.ID})
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'stock', $2, $3, $4)`, tenant, action, ref, raw)
	return err
}

// --- the seller's own items ---

// SellerItem is one of the seller's catalogue items, as matching reads
// it: which item a line is, under what name and in what unit. Its price
// is not read from here (offeredTx).
type SellerItem struct {
	ID   string
	Name string
	Unit string
}

// offeredTx is what the seller in scope offers a linked buyer it shares
// no price list with, by the item an order line names: its price, or nil
// for an item it does not offer as itself. It is the offer the buyer is
// shown (ShopPricesTx: storefrontItemsTx, by Flat), so an order is
// priced by the catalogue only for what the buyer could have picked
// there, at the price shown. A product sold in sizes is offered as its
// sizes, never as itself; a service, an item with options to pick, an
// event, and an item hidden, off sale or with no price are not offered
// at all. A line for any of those is priced by no one here and waits
// for a person.
//
// With a list shared (list is not nil) the list is all the seller
// offers that buyer, and nothing is read.
func offeredTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, list map[string]PriceItem) (func(item string) *int64, error) {
	none := func(string) *int64 { return nil }
	if list != nil {
		return none, nil
	}
	items, err := storefrontItemsTx(ctx, tx, seller)
	if err != nil {
		return none, err
	}
	shop := Flat(items)
	return func(item string) *int64 {
		it, ok := shop[item]
		if !ok || !it.Available || it.PriceKobo <= 0 {
			return nil
		}
		return &it.PriceKobo
	}, nil
}

// nameKey is an item's name as a link remembers it: lowered, its spaces
// collapsed.
func nameKey(s string) string {
	k := strings.ToLower(strings.Join(strings.Fields(s), " "))
	if r := []rune(k); len(r) > 120 {
		k = string(r[:120])
	}
	return k
}

// sellerOf is the seller of an order: link_orders' tenant.
func sellerOf(ctx context.Context, tx pgx.Tx, order uuid.UUID) (uuid.UUID, error) {
	var seller uuid.UUID
	err := tx.QueryRow(ctx, `SELECT tenant_id FROM link_orders WHERE order_id = $1`, order).Scan(&seller)
	return seller, err
}

// MatchItemsTx matches a new order's lines to the seller's own items, in
// the seller's scope (§17): an item the seller said a name is, for this
// link, else its item of the same name, for the seller to confirm. A
// line matched to the seller's item (here, or linked by the buyer) is
// priced by the seller's side: the list shared with the buyer, or with
// no list shared the price the buyer is offered the item at as itself
// (offeredTx); never the buyer's proposal. An item the seller does not
// offer this buyer as itself (off the shared list; or off sale, a
// product sold in sizes, a service, an item with options, an event) is
// priced by no one here: the order
// waits for a person, and the buyer is told no price for it. It reports
// whether anything changed.
func MatchItemsTx(ctx context.Context, tx pgx.Tx, ref string, items []SellerItem) (Order, bool, error) {
	o, err := GetOrderTx(ctx, tx, ref, true)
	if err != nil || o.Status != OrderReceived {
		return o, false, err
	}
	seller, err := sellerOf(ctx, tx, o.ID)
	if err != nil {
		return o, false, err
	}
	list, err := linkPrices(ctx, tx, seller, o.LinkID)
	if err != nil {
		return o, false, err
	}
	offered, err := offeredTx(ctx, tx, seller, list)
	if err != nil {
		return o, false, err
	}
	byID, byName := map[string]SellerItem{}, map[string]SellerItem{}
	for _, it := range items {
		byID[it.ID] = it
		if _, twice := byName[nameKey(it.Name)]; twice {
			byName[nameKey(it.Name)] = SellerItem{} // two of that name: none is the one
			continue
		}
		byName[nameKey(it.Name)] = it
	}
	rows, err := tx.Query(ctx, `SELECT name_key, item_id FROM trade_item_links WHERE link_id = $1`, o.LinkID)
	if err != nil {
		return o, false, err
	}
	linked := map[string]string{}
	for rows.Next() {
		var k, id string
		if err := rows.Scan(&k, &id); err != nil {
			rows.Close()
			return o, false, err
		}
		linked[k] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return o, false, err
	}
	changed := false
	qty := together(o.Lines, list)
	for i, l := range o.Lines {
		if l.ItemID != "" {
			// Linked by the buyer, or matched before: the seller's own item,
			// under its name and in its unit, and priced by the seller's side
			// when it is not yet. One that is no item of the seller's (not in
			// its catalogue, nor on the list) is no longer said to be: it is
			// matched by its name below, or by a person.
			it, known := byID[l.ItemID]
			_, listed := list[l.ItemID]
			switch {
			case known:
				if asSellersItem(&o.Lines[i], it.Name, it.Unit) {
					changed = true
				}
			case !listed:
				o.Lines[i].ItemID, o.Lines[i].Matched = "", ""
				if l.PricedBy != PricedByOffer {
					o.Lines[i].PriceKobo, o.Lines[i].PricedBy = l.ProposedKobo, ""
				}
				l, changed = o.Lines[i], true
			}
			if l.ItemID != "" {
				if l.PricedBy == "" && priceLine(&o.Lines[i], list, offered(it.ID), qty) {
					changed = true
				}
				continue
			}
		}
		it, how := SellerItem{}, ""
		if id, ok := linked[nameKey(l.Item)]; ok && byID[id].ID != "" {
			it, how = byID[id], "linked"
		} else if x := byName[nameKey(l.Item)]; x.ID != "" {
			it, how = x, "name"
		}
		if it.ID == "" {
			continue
		}
		o.Lines[i].ItemID, o.Lines[i].Matched = it.ID, how
		asSellersItem(&o.Lines[i], it.Name, it.Unit)
		if l.PricedBy == PricedByOffer {
			// An offer keeps the buyer's price: the seller's is what it is
			// against (phase 7).
			tmp := o.Lines[i]
			tmp.PriceKobo, tmp.PricedBy = 0, ""
			priceLine(&tmp, list, offered(it.ID), qty)
			o.Lines[i].ListKobo = tmp.PriceKobo
			changed = true
			continue
		}
		o.Lines[i].PriceKobo, o.Lines[i].PricedBy = 0, ""
		priceLine(&o.Lines[i], list, offered(it.ID), qty)
		changed = true
	}
	if repriceTogether(o.Lines, list) {
		changed = true
	}
	if !changed {
		return o, false, nil
	}
	o.TotalKobo = linesTotal(o.Lines)
	return o, true, putLines(ctx, tx, o.ID, o.Lines)
}

// How long the seller's table is waited for to answer with its prices,
// and how long what it answered stands for an accept. Past either, the
// order waits for a person.
const (
	tableReadWait = 5 * time.Second
	tableReadFor  = 20 * time.Second
)

// TablePrices is the seller's catalogue table as it was read for an
// accept: which items were asked for, what the table said of each, and
// when. Only ReadTablePrices makes one.
type TablePrices struct {
	seller uuid.UUID
	at     time.Time
	asked  map[string]bool
	items  map[string]storefront.Item
	// read is false when the table did not answer.
	read bool
}

// CatalogueItems are the seller's items of the lines the catalogue
// priced: those whose prices an accept with no person reads from the
// seller's table.
func CatalogueItems(lines []OrderLine) []string {
	var ids []string
	for _, l := range lines {
		if l.PricedBy == PricedByCatalogue && l.ItemID != "" && !slices.Contains(ids, l.ItemID) {
			ids = append(ids, l.ItemID)
		}
	}
	return ids
}

// ReadTablePrices reads the seller's catalogue table now for items of
// the seller's, once, for an accept with no person (Ask.Table). It is
// called outside any transaction: the table is the seller's own
// database, read over the network, and an accept holds its locks for no
// longer than its own checks take. A table that does not answer in
// tableReadWait, or no reader, gives a reading that passes nothing.
func ReadTablePrices(ctx context.Context, live storefront.Live, seller uuid.UUID, ids []string) *TablePrices {
	t := &TablePrices{seller: seller, at: time.Now(), asked: map[string]bool{}}
	for _, id := range ids {
		t.asked[id] = true
	}
	if live == nil || len(ids) == 0 {
		return t
	}
	rctx, cancel := context.WithTimeout(ctx, tableReadWait)
	defer cancel()
	items, err := live.Items(rctx, seller, storefront.Source{}, ids)
	if err != nil {
		return t
	}
	t.items, t.read, t.at = items, true, time.Now()
	return t
}

// pricesStand reports whether a new order's prices are still the prices
// the seller's side gives it: each line the list or the catalogue priced
// has the same price, from the same place, on the same terms, now.
//
// A list's price is Taskiem's own record. A catalogue's price is the
// seller's table's, of which Taskiem keeps a copy: the copy says first
// (cheaply) whether the price moved, and then the table itself, read
// once for the order's items for this accept (table), decides. A write
// to the table that Taskiem made no note of (the business's own access
// to its database, a function in it) leaves the copy behind with nothing
// to say so, and money is not taken on the copy's word.
//
// fresh is false when the catalogue's price cannot be said to stand: the
// copy is behind the table or could not be read last time
// (storefront.CatalogueBehindTx), or the table was not read for these
// items, not lately, or did not answer. The order then waits for a
// person. need names the items to read the table for, when reading it
// (again) may answer.
func pricesStand(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order, table *TablePrices) (stand, fresh bool, need []string, err error) {
	list, err := linkPrices(ctx, tx, seller, o.LinkID)
	if err != nil {
		return false, false, nil, err
	}
	offered, err := offeredTx(ctx, tx, seller, list)
	if err != nil {
		return false, false, nil, err
	}
	qty := together(o.Lines, list)
	fromCatalogue := false
	for _, l := range o.Lines {
		switch l.PricedBy {
		case PricedBySeller:
		case PricedByList, PricedByCatalogue:
			fromCatalogue = fromCatalogue || l.PricedBy == PricedByCatalogue
			now := l
			now.PriceKobo, now.PricedBy = 0, ""
			priceLine(&now, list, offered(l.ItemID), qty)
			// The same price from the same place: a line the list priced
			// does not stand on the catalogue's price once the list no
			// longer offers it, though the number is the same.
			if now.PricedBy != l.PricedBy || now.PriceKobo != l.PriceKobo {
				return false, true, nil, nil
			}
		default:
			return false, true, nil, nil
		}
	}
	if !fromCatalogue {
		return true, true, nil, nil
	}
	behind, err := storefront.CatalogueBehindTx(ctx, tx, seller)
	if err != nil {
		return false, false, nil, err
	}
	if behind {
		return false, false, nil, nil
	}
	stand, fresh, need = tablePrices(seller, o.Lines, table)
	return stand, fresh, need, nil
}

// tablePrices reports whether each line the catalogue priced is still on
// sale in the seller's table, as it was read for this accept, at the
// price the line carries.
func tablePrices(seller uuid.UUID, lines []OrderLine, table *TablePrices) (stand, fresh bool, need []string) {
	ids := CatalogueItems(lines)
	for _, l := range lines {
		if l.PricedBy == PricedByCatalogue && l.ItemID == "" {
			return false, true, nil // no item of the table's to read
		}
	}
	if table == nil || table.seller != seller || time.Since(table.at) > tableReadFor {
		return false, false, ids
	}
	for _, id := range ids {
		if !table.asked[id] {
			return false, false, ids
		}
	}
	if !table.read {
		return false, false, nil // it did not answer: no pass, and no asking again
	}
	for _, l := range lines {
		if l.PricedBy != PricedByCatalogue {
			continue
		}
		it, ok := table.items[l.ItemID]
		if !ok || !it.Available || it.PriceKobo == nil || *it.PriceKobo != l.PriceKobo {
			return false, true, nil
		}
	}
	return true, true, nil
}

// SetLineItemTx says which of the seller's own items a line of a new
// order is, in the seller's scope, and remembers it for the link's next
// orders. The line takes the price the seller's side offers this buyer
// for the item (priceLine); with none, a person prices it.
func SetLineItemTx(ctx context.Context, tx pgx.Tx, ref string, line int, it SellerItem, by string) (Order, error) {
	o, err := GetOrderTx(ctx, tx, ref, true)
	if err != nil {
		return o, err
	}
	if o.Status != OrderReceived {
		return o, fmt.Errorf("%w: %s is %s; its items are matched while it is new", ErrState, o.Reference, o.Status)
	}
	if line < 0 || line >= len(o.Lines) || it.ID == "" || strings.TrimSpace(it.Name) == "" {
		return o, fmt.Errorf("%w: no such line or item", ErrInvalid)
	}
	seller, err := sellerOf(ctx, tx, o.ID)
	if err != nil {
		return o, err
	}
	list, err := linkPrices(ctx, tx, seller, o.LinkID)
	if err != nil {
		return o, err
	}
	l := &o.Lines[line]
	// Remembered under the name the buyer wrote; the line itself then
	// reads as the seller's item, in its unit.
	key := nameKey(l.Item)
	l.ItemID, l.Matched = it.ID, "linked"
	asSellersItem(l, it.Name, it.Unit)
	l.PriceKobo, l.PricedBy = 0, ""
	offered, err := offeredTx(ctx, tx, seller, list)
	if err != nil {
		return o, err
	}
	priceLine(l, list, offered(it.ID), together(o.Lines, list))
	repriceTogether(o.Lines, list)
	name := it.Name
	if r := []rune(name); len(r) > 120 {
		name = string(r[:120])
	}
	if _, err := tx.Exec(ctx, `INSERT INTO trade_item_links (tenant_id, link_id, name_key, item_id, item, updated_by)
		SELECT tenant_id, link_id, $2, $3, $4, $5 FROM link_orders WHERE order_id = $1
		ON CONFLICT (tenant_id, link_id, name_key) DO UPDATE SET item_id = EXCLUDED.item_id, item = EXCLUDED.item, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		o.ID, key, it.ID, name, by); err != nil {
		return o, err
	}
	o.TotalKobo = linesTotal(o.Lines)
	return o, putLines(ctx, tx, o.ID, o.Lines)
}

// --- orders the seller places for the buyer ---

const refChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// newReference is a purchase order reference, P-7QX4KD.
func newReference() string {
	id := uuid.New()
	b := make([]byte, 6)
	for i := range b {
		b[i] = refChars[int(id[i])%len(refChars)]
	}
	return "P-" + string(b)
}

// placedSource is the id of the buyer's purchase order for an order the
// seller placed with a request key: the same for the same key on a link.
func placedSource(seller, link uuid.UUID, key string) uuid.UUID {
	return uuid.NewSHA1(link, []byte("placed by "+seller.String()+" with "+key))
}

// PlacedOrderTx is the order the seller in scope placed on a link with
// this request key, when it did.
func PlacedOrderTx(ctx context.Context, tx pgx.Tx, seller, link uuid.UUID, key string) (Order, bool, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT order_id FROM link_orders WHERE tenant_id = $1 AND link_id = $2 AND source_id = $3 AND placed_by_seller`,
		seller, link, placedSource(seller, link, key)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, false, nil
	}
	if err != nil {
		return Order{}, false, err
	}
	o, err := GetOrderTx(ctx, tx, id.String(), false)
	return o, err == nil, err
}

// PlaceOrderTx drafts an order for a linked business that buys from us
// (a sales rep's phone order, §7), in the seller's scope: it is proposed
// here, and mirrors to the buyer as a purchase order to us awaiting its
// Confirm, going no further until then. The buyer must have marked us as
// its supplier (its supplier record names the link).
//
// key, when not "", is the request's (its Idempotency-Key): the order is
// known by it (placedSource), so the same request again finds the order
// with PlacedOrderTx instead of making another, and two at the same
// moment make one (the second is refused by the order's uniqueness).
func PlaceOrderTx(ctx context.Context, tx pgx.Tx, v Vault, seller, link uuid.UUID, lines []OrderLine, note string, by Actor, key string) (Order, *Told, error) {
	l, err := GetTx(ctx, tx, link)
	if err != nil {
		return Order{}, nil, err
	}
	if l.State != Active || l.Role == RoleSupplier {
		return Order{}, nil, fmt.Errorf("%w: %s does not buy from you on Taskiem", ErrState, l.Name)
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 500 {
		return Order{}, nil, fmt.Errorf("%w: a note is up to 500 characters", ErrInvalid)
	}
	if len(lines) == 0 || len(lines) > 50 {
		return Order{}, nil, fmt.Errorf("%w: an order has 1 to 50 items", ErrInvalid)
	}
	for i := range lines {
		x := &lines[i]
		x.Item = strings.Join(strings.Fields(x.Item), " ")
		x.Delivered = nil
		x.ProposedKobo, x.PricedBy = x.PriceKobo, PricedBySeller
		if x.Item == "" || len([]rune(x.Item)) > 120 {
			return Order{}, nil, fmt.Errorf("%w: each line names an item", ErrInvalid)
		}
		if x.Quantity < 1 || x.Quantity > 1_000_000 {
			return Order{}, nil, fmt.Errorf("%w: how many %s is a whole number from 1", ErrInvalid, x.Item)
		}
		if x.PriceKobo < 1 || x.PriceKobo > 10_000_000_000 {
			return Order{}, nil, fmt.Errorf("%w: give %s a price", ErrInvalid, x.Item)
		}
	}
	total := linesTotal(lines)
	if total > 10_000_000_000 {
		return Order{}, nil, fmt.Errorf("%w: an order is at most ₦100,000,000", ErrInvalid)
	}
	name, err := businessName(ctx, tx, seller)
	if err != nil {
		return Order{}, nil, err
	}
	po, ref := uuid.Must(uuid.NewV7()), newReference()
	if key != "" {
		po = placedSource(seller, link, key)
	}
	id, err := insertOrder(ctx, tx, v, orderIn{seller: seller, link: link, buyer: l.Business, source: po, buyerName: l.Name, reference: ref,
		note: note, status: OrderProposed, placed: true, lines: lines})
	if err != nil {
		return Order{}, nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET decided_by = $2 WHERE id = $1`, id, by.Type+":"+by.ID); err != nil {
		return Order{}, nil, err
	}
	o, err := GetOrderTx(ctx, tx, id.String(), false)
	if err != nil {
		return o, nil, err
	}
	detail, _ := json.Marshal(map[string]any{"reference": ref})
	buyer, err := EnterTx(ctx, tx, link, "link.order.proposed", detail, by)
	if err != nil {
		return o, nil, err
	}
	var supplier uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM suppliers WHERE link_id = $1 AND retired_at IS NULL`, link).Scan(&supplier)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, nil, fmt.Errorf("%w: %s has not marked you as its supplier on Taskiem yet; they do it under Suppliers, On Taskiem", ErrState, l.Name)
	}
	if err != nil {
		return o, nil, err
	}
	// The buyer's lines, each treated as it remembers the seller's item,
	// else as suggested: the buyer confirms them (ConfirmProposedTx).
	pl := make([]purchaseLine, len(lines))
	for i, x := range lines {
		pl[i] = purchaseLine{Item: x.Item, Unit: x.Unit, Quantity: x.Quantity, CostKobo: x.PriceKobo, SellerItemID: x.ItemID}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO purchase_orders (id, tenant_id, reference, supplier_id, total_kobo, note, drafted_by, key, link_id, seller_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'proposed')`,
		po, buyer, ref, supplier, total, note, "link:"+name, "link-proposed:"+id.String(), link); err != nil {
		return o, nil, err
	}
	if err := stock.PutPlacedLinesTx(ctx, tx, buyer, po, supplier, pl, "link:"+name); err != nil {
		return o, nil, err
	}
	return o, &Told{Tenant: buyer, Event: "proposed", Reference: ref, From: name, Order: id, Purchase: po, Link: link, FromTenant: seller}, nil
}

// ConfirmProposedTx confirms an order a linked supplier drafted for us, in
// the buyer's scope: how each line is treated, one choice per line (nil:
// as remembered or suggested; choices nil: all so), every line the buyer
// had no memory of remembered as confirmed (stock.ConfirmLinesTx); and the
// order is accepted on both sides, as the supplier proposed it, with where
// we have orders delivered. The seller's stock is lowered once it commits
// (the caller's).
func ConfirmProposedTx(ctx context.Context, tx pgx.Tx, v Vault, buyer, id uuid.UUID, choices []*stock.LineChoice, approver string, by Actor) (*Told, error) {
	p, err := purchaseTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if p.Link == nil || p.SellerStatus != OrderProposed || p.Status != "drafted" {
		return nil, fmt.Errorf("%w: %s is not waiting for your Confirm", ErrState, p.Reference)
	}
	if choices != nil && len(choices) != len(p.Lines) {
		return nil, fmt.Errorf("%w: say how to treat each of the %d lines", ErrInvalid, len(p.Lines))
	}
	// The buyer's own rule for what it orders (stock.SendTx). No one at
	// the buyer drafted this order, so whoever may confirm an order may
	// confirm it; above the limit that is a person, never a workflow or
	// Taskiem itself, as sending an order above the limit is.
	set, err := stock.SettingsTx(ctx, tx, buyer)
	if err != nil {
		return nil, err
	}
	if set.PurchaseLimitKobo != nil && p.Total > *set.PurchaseLimitKobo && (by.Type != "user" || !stock.SignedIn(by.ID)) {
		return nil, fmt.Errorf("%w: %s comes to %s, above your limit of %s, so a person confirms it", stock.ErrSecondApproval, p.Reference, storefront.FormatNaira(p.Total),
			storefront.FormatNaira(*set.PurchaseLimitKobo))
	}
	if _, err := stock.ConfirmLinesTx(ctx, tx, buyer, id, choices, approver); err != nil {
		return nil, err
	}
	deliver, err := purchaseDeliverToTx(ctx, tx, v, buyer, id)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET status = 'confirmed', approved_by = $2, sent_at = now(), confirmed_at = now(),
		confirmed_how = 'supplier', seller_status = 'accepted', updated_at = now() WHERE id = $1`, id, approver); err != nil {
		return nil, err
	}
	if err := stockAuditTx(ctx, tx, buyer, "purchase.confirmed", p.Reference, id, by); err != nil {
		return nil, err
	}
	ok, err := active(ctx, tx, *p.Link)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: the link with this supplier has ended", ErrState)
	}
	name, err := businessName(ctx, tx, buyer)
	if err != nil {
		return nil, err
	}
	detail, _ := json.Marshal(map[string]any{"reference": p.Reference})
	seller, err := EnterTx(ctx, tx, *p.Link, "link.order.confirmed", detail, by)
	if err != nil {
		return nil, err
	}
	o, err := orderOf(ctx, tx, *p.Link, p.ID)
	if err != nil {
		return nil, err
	}
	if o.Status != OrderProposed {
		return nil, fmt.Errorf("%w: %s withdrew it", ErrState, o.BuyerName)
	}
	// What is confirmed, and weighed against the limit above, is the
	// buyer's copy of the draft: it is the seller's draft now, line for
	// line, or nothing is confirmed.
	if len(o.Lines) != len(p.Lines) {
		return nil, fmt.Errorf("%w: the order %s drafted changed; look again", ErrState, o.BuyerName)
	}
	for i, l := range o.Lines {
		if l.Quantity != p.Lines[i].Quantity || l.PriceKobo != p.Lines[i].CostKobo {
			return nil, fmt.Errorf("%w: the order %s drafted changed; look again", ErrState, o.BuyerName)
		}
	}
	// The seller's draft is its standing offer: taken with no person
	// there while the link is active and the buyer within its credit.
	leave, err := unattended(ctx, tx, seller, o, Ask{Way: ByBuyer})
	if err != nil {
		return nil, buyersWords(err, o)
	}
	if !leave.LeaveFor(tx, o.ID) {
		return nil, fmt.Errorf("%w: no leave to accept %s", ErrState, o.Reference)
	}
	customer, subject, err := sealCustomer(ctx, tx, v, seller, buyer, name, deliver)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'accepted', customer = $2, subject_id = $3, fulfilment = $4, decided_at = now(), updated_at = now()
		WHERE id = $1`, o.ID, customer, subject, fulfilment(deliver)); err != nil {
		return nil, err
	}
	if err := DueStockTx(ctx, tx, seller, o.ID); err != nil {
		return nil, err
	}
	return &Told{Tenant: seller, Event: "confirmed", Reference: p.Reference, From: name, Order: o.ID, Purchase: p.ID, Link: *p.Link, FromTenant: buyer}, nil
}

package api

import (
	"context"
	"crypto/sha256"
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
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The tools a customer has in a conversation (docs/spec/taskiem-for-
// everyone.md §8.3, §8.4), each through the customer door: their shop
// (the published catalogue at its prices, in sizes and colours, with
// stock where the page shows it), Book (services and free times), the
// person's own orders and bookings with the business, placing an order
// or a booking, and paying. An order placed here is a storefront order of
// the kind app, linked to the person, sealed under the business's subject
// for their phone, and goes through the business's order workflow as any
// order from its page does (the same inbox and worker).

// fewLeft is the stock at or under which the page says how few are left:
// the only stock a customer is shown.
const fewLeft = 5

// shopItem is an item of their shop as the customer sees it.
type shopItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceKobo   *int64 `json:"price_kobo,omitempty"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"`
	Photo       string `json:"photo,omitempty"`
	Available   bool   `json:"available"`
	// FewLeft is how many are left when the page says so (5 or fewer).
	FewLeft *int64 `json:"few_left,omitempty"`
	// Sizes are a product's sizes and colours on sale: an order names one.
	Sizes []shopSize `json:"sizes,omitempty"`
	// Options are its groups of choices (a size to pick, extras that take
	// any number, up to a number, or none), each choice's price in kobo;
	// a line names its picks (orderLine.Options).
	Options []storefront.ItemOption `json:"options,omitempty"`
}

type shopSize struct {
	ID        string            `json:"id"`
	Variant   map[string]string `json:"variant"`
	PriceKobo *int64            `json:"price_kobo,omitempty"`
	Available bool              `json:"available"`
	FewLeft   *int64            `json:"few_left,omitempty"`
}

func fewOf(stock *int64) *int64 {
	if stock != nil && *stock > 0 && *stock <= fewLeft {
		return stock
	}
	return nil
}

func available(it storefront.Item) bool {
	return it.Available && (it.Stock == nil || *it.Stock > 0)
}

// theirShop is what the business's shop offers for ordering in the app.
type theirShop struct {
	Items []shopItem `json:"items"`
	// Open: orders are taken in the app now; Closed says why not.
	Open   bool   `json:"open"`
	Closed string `json:"closed,omitempty"`
	// How an order is had: pickup, delivery (to one of Zones, its fee
	// added), and when it is paid (at_order: at once, by its pay link;
	// after_accept: once they accept it; none).
	Pickup   bool              `json:"pickup"`
	Delivery bool              `json:"delivery"`
	Zones    []storefront.Zone `json:"zones"`
	// PickupPlaces: where an order is collected (phase 7): two or more to
	// choose from (an order names one), or the one place, with no address
	// when the business has said none.
	PickupPlaces []pickupPlace `json:"pickup_places,omitempty"`
	Payment      string        `json:"payment"`
	action       *uuid.UUID
	card         bool // paid by card through Taskiem's pay links
	slug         string
	sf           uuid.UUID
	all          []storefront.Item
}

// theirShopTx reads the business's shop, in its scope (through the door).
func theirShopTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, name string) (theirShop, error) {
	shop := theirShop{Items: []shopItem{}, Zones: []storefront.Zone{}, Payment: "none"}
	sf, err := storefront.Get(ctx, tx, tenant)
	if errors.Is(err, storefront.ErrNotFound) {
		shop.Closed = name + " has no shop in Taskiem yet. Ask them here in the chat."
		return shop, nil
	}
	if err != nil {
		return shop, err
	}
	if sf.Status != "published" {
		shop.Closed = name + " has no shop online right now. Ask them here in the chat."
		return shop, nil
	}
	shop.sf, shop.slug = sf.ID, sf.Slug
	if sf.PublishedSlug != nil && *sf.PublishedSlug != "" {
		shop.slug = *sf.PublishedSlug
	}
	items, err := storefront.Catalogue(ctx, tx, tenant)
	if err != nil {
		return shop, err
	}
	// Every item an order's line may name: the products, and each one's
	// sizes and colours as items of their own (the copy keeps them on
	// their product only).
	shop.all = storefront.WithSizes(items)
	for _, it := range items {
		if it.VariantOf != "" || it.DurationMinutes > 0 {
			continue
		}
		x := shopItem{ID: it.ID, Name: it.Name, PriceKobo: it.PriceKobo, Description: it.Description, Category: it.Category, Photo: it.Photo.Near(800),
			Available: available(it), FewLeft: fewOf(it.Stock), Options: it.Options}
		for _, sz := range it.Sizes {
			price := sz.PriceKobo
			if price == nil {
				price = it.PriceKobo
			}
			x.Sizes = append(x.Sizes, shopSize{ID: sz.ID, Variant: sz.Variant, PriceKobo: price, Available: sz.Stock == nil || *sz.Stock > 0, FewLeft: fewOf(sz.Stock)})
		}
		shop.Items = append(shop.Items, x)
	}
	var id uuid.UUID
	var on bool
	var payment string
	var raw []byte
	err = tx.QueryRow(ctx, `SELECT a.id, a.enabled AND COALESCE(f.enabled, false), a.payment, a.options FROM storefront_actions a
		LEFT JOIN storefront_fronts f ON f.id = a.front_id WHERE a.storefront_id = $1 AND a.kind = 'order' AND a.builtin`, sf.ID).Scan(&id, &on, &payment, &raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return shop, err
	}
	if err == nil && on && sf.OrdersPaused == nil {
		var opts storefront.ActionOptions
		_ = json.Unmarshal(raw, &opts)
		shop.action, shop.Open, shop.Payment = &id, true, payment
		shop.Pickup, shop.Delivery = opts.Pickup, opts.Delivery
		shop.card = storefront.PaysByCard(opts.Connection)
		if opts.Delivery && opts.Zones != nil {
			shop.Zones = opts.Zones
		}
		if opts.Pickup {
			if shop.PickupPlaces, err = pickupPlacesTx(ctx, tx, sf.ID); err != nil {
				return shop, err
			}
		}
	}
	if !shop.Open {
		shop.Closed = name + " does not take orders in the app right now. Ask them here in the chat."
	}
	return shop, nil
}

// doorShop is GET /v1/me/chats/{id}/shop: their shop.
// doorShopPhoto is GET /v1/me/chats/{id}/photo?item=&w=: an item's photo
// in the business's shop, read from its storage and sent from Taskiem's
// own address, so a browser shows it (the web app shows pictures of its
// own address only) and keeps it a day. Its width the nearest the shop
// has to w (800 when not said).
func (s *Server) doorShopPhoto(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if s.Media == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	item := r.URL.Query().Get("item")
	width, _ := strconv.Atoi(r.URL.Query().Get("w"))
	if width <= 0 {
		width = 800
	}
	var business uuid.UUID
	src := ""
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.shop", nil, func(tx pgx.Tx, c personChat) error {
		business = c.Business
		items, err := storefront.Catalogue(r.Context(), tx, c.Business)
		if err != nil {
			return err
		}
		for _, it := range items {
			if it.ID == item {
				src = it.Photo.Near(width)
			}
		}
		return nil
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if src == "" {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	data, ctype, err := s.Media.FetchPublic(r.Context(), business, src)
	if err != nil {
		// Their storage gone or not answering: no picture, the item shows
		// its letter.
		s.Logger.Debug("door: a shop's photo", "err", err)
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(data) //nolint:gosec // a JPEG or PNG by its bytes (FetchPublic), sent as that type with nosniff
}

func (s *Server) doorShop(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var shop theirShop
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.shop", nil, func(tx pgx.Tx, c personChat) error {
		if err := nameOneTx(r.Context(), tx, &c); err != nil {
			return err
		}
		var err error
		shop, err = theirShopTx(r.Context(), tx, c.Business, c.Name)
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, shop)
}

// doorServices is GET /v1/me/chats/{id}/services: the services they
// book, as their page shows them, and whether they take bookings now.
func (s *Server) doorServices(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var b theirBooking
	var pay bookingPay
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.book", nil, func(tx pgx.Tx, c personChat) error {
		if err := nameOneTx(r.Context(), tx, &c); err != nil {
			return err
		}
		var err error
		if b, err = theirBookingTx(r.Context(), tx, c.Business, c.Name); err != nil || b.action == nil {
			return err
		}
		pay, err = s.bookingPayTx(r.Context(), tx, *b.action)
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	out := map[string]any{"services": []linkService{}, "open": b.open && s.bookingsRecorded()}
	list := []linkService{}
	for _, it := range b.services {
		x := serviceOut(it)
		x.Pays = pay.words(b.name, x.PriceKobo)
		list = append(list, x)
	}
	out["services"] = list
	if out["open"] != true {
		out["closed"] = b.name + " does not take bookings in the app right now. Ask them here in the chat."
	}
	writeJSON(w, http.StatusOK, out)
}

// bookingPay is how a business's bookings are paid for: its booking
// form's payment and deposit, and whether it can take money online now.
type bookingPay struct {
	payment string
	options storefront.ActionOptions
	takes   bool
}

// bookingPayTx reads it, in the business's scope.
func (s *Server) bookingPayTx(ctx context.Context, tx pgx.Tx, action uuid.UUID) (bookingPay, error) {
	p := bookingPay{takes: true}
	var opts []byte
	if err := tx.QueryRow(ctx, `SELECT payment, options FROM storefront_actions WHERE id = $1`, action).Scan(&p.payment, &opts); err != nil {
		return p, err
	}
	if err := json.Unmarshal(opts, &p.options); err != nil {
		return p, err
	}
	var err error
	if s.Orders != nil && s.Orders.TakesMoney != nil {
		p.takes, err = s.Orders.TakesMoney(ctx, tx, p.options.Connection)
	}
	return p, err
}

// words say it to the person before they book, as the business's own page
// does (publicweb's payWords); a service with no price is paid on the day.
func (p bookingPay) words(business string, price *int64) string {
	if p.payment == "none" || price == nil || *price < storefront.MinDepositKobo {
		return "You pay " + business + " at the appointment, or as you agree with them."
	}
	now, rest := p.options.Deposit(*price), "."
	if now < *price {
		rest = ", and the rest at the appointment."
	}
	switch {
	case !p.takes: // paid when booking too: it is taken as one paid after (storefront's record)
		return "You pay once " + business + " accepts your booking. They will tell you how to pay."
	case p.payment == "at_order":
		return "You pay " + storefront.FormatNaira(now) + " after you book, to keep the time" + rest
	}
	return "You pay " + storefront.FormatNaira(now) + " once " + business + " accepts your booking" + rest
}

// doorServiceTimes is GET /v1/me/chats/{id}/services/{service}/times?day=:
// the days with a free time, and one day's free times; never whose.
func (s *Server) doorServiceTimes(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	day := r.URL.Query().Get("day")
	if day != "" {
		if _, err := time.ParseInLocation(time.DateOnly, day, storefront.Lagos); err != nil {
			writeErr(w, http.StatusBadRequest, "day is a date like 2026-11-13")
			return
		}
	}
	id := chi.URLParam(r, "service")
	out := linkTimesOut{Days: []string{}, Times: []time.Time{}}
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.book", map[string]any{"service": id}, func(tx pgx.Tx, c personChat) error {
		b, err := theirBookingTx(r.Context(), tx, c.Business, "")
		if err != nil {
			return err
		}
		got, ok, err := serviceTimesTx(r.Context(), tx, b, id, day, time.Now())
		if err == nil && !ok {
			err = errDoorNone
		}
		out = got
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// doorOrder is one of the person's orders or bookings with the business.
type doorOrder struct {
	Reference   string     `json:"reference"`
	Kind        string     `json:"kind"` // order or booking
	Status      string     `json:"status"`
	Summary     string     `json:"summary"`
	TotalKobo   int64      `json:"total_kobo"`
	DueKobo     int64      `json:"due_kobo"`
	ServiceName string     `json:"service_name,omitempty"`
	StartsAt    *time.Time `json:"starts_at,omitempty"`
	// Pay: something is due now; GET .../orders/{reference}/pay is its link.
	Pay bool `json:"pay"`
	// PayHow says, in place of Pay, how something still due is paid
	// (payHowTx).
	PayHow string `json:"pay_how,omitempty"`
	// PayFromWallet: Pay, and the person's Taskiem wallet can pay it
	// (opened, not on hold or closed; its limits are checked as it is
	// prepared): POST /v1/me/payments {order}.
	PayFromWallet bool `json:"pay_from_wallet"`
	// Delivery: the rider's progress, once a rider has taken it.
	Delivery *deliveryProgress `json:"delivery,omitempty"`
	// PriceNotes say each line charged other than the app showed it
	// ("Jollof rice is now ₦2,500"), as the order placed answers it.
	PriceNotes []string `json:"price_notes,omitempty"`
	// Invoice: the order was invoiced (orderInvoiceTx); it is paid through
	// its invoice, so Pay and PayFromWallet are false.
	Invoice   *orderInvoice `json:"invoice,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
}

// deliveryProgress is a delivery as its customer follows it: the rider's
// step (accepted, picked_up, arrived, delivered), in words, with when each
// step was reached. Nothing of the rider is shown.
type deliveryProgress struct {
	Status      string     `json:"status"`
	Line        string     `json:"line"`
	AcceptedAt  *time.Time `json:"accepted_at,omitempty"`
	PickedUpAt  *time.Time `json:"picked_up_at,omitempty"`
	ArrivedAt   *time.Time `json:"arrived_at,omitempty"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
}

// deliveryLines are the rider's steps in a customer's words.
var deliveryLines = map[string]string{
	"accepted":  "A rider is going to collect it",
	"picked_up": "On its way to you",
	"arrived":   "The rider is at your address",
	"delivered": "Delivered",
}

// deliveryProgressTx is an order's delivery as its customer follows it,
// nil until a rider holds it; the business (or the door into it) in scope.
func deliveryProgressTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) (*deliveryProgress, error) {
	var d deliveryProgress
	err := tx.QueryRow(ctx, `SELECT status, accepted_at, picked_up_at, arrived_at, delivered_at FROM deliveries
		WHERE tenant_id = $1 AND order_id = $2 AND status IN ('accepted', 'picked_up', 'arrived', 'delivered')`, tenant, order).
		Scan(&d.Status, &d.AcceptedAt, &d.PickedUpAt, &d.ArrivedAt, &d.DeliveredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.Line = deliveryLines[d.Status]
	return &d, nil
}

func doorOrderOf(o storefront.Order) doorOrder {
	kind := "order"
	if o.Kind == "booking" {
		kind = "booking"
	}
	x := doorOrder{Reference: o.Reference, Kind: kind, Status: o.Status, Summary: storefront.Summary(o.Basket), TotalKobo: o.DueKobo(), DueKobo: o.BalanceKobo(),
		ServiceName: o.ServiceName, StartsAt: o.StartsAt, CreatedAt: o.CreatedAt}
	if kind == "booking" {
		x.Summary = o.ServiceName
	}
	x.Pay = o.PayableNow()
	return x
}

// doorOrders is GET /v1/me/chats/{id}/orders: the person's own orders and
// bookings with the business, placed in the app, newest first.
func (s *Server) doorOrders(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if s.Orders == nil {
		writeJSON(w, http.StatusOK, map[string]any{"orders": []doorOrder{}})
		return
	}
	out := []doorOrder{}
	var business uuid.UUID
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.orders", nil, func(tx pgx.Tx, c personChat) error {
		business = c.Business
		rows, err := tx.Query(r.Context(), `SELECT reference FROM storefront_orders WHERE tenant_id = $1 AND person_id = $2 ORDER BY created_at DESC LIMIT 50`, c.Business, person)
		if err != nil {
			return err
		}
		refs, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		hows, err := s.payHowTx(r.Context(), tx, c.Business, refs)
		if err != nil {
			return err
		}
		for _, ref := range refs {
			o, err := s.Orders.GetOrder(r.Context(), tx, c.Business, ref)
			if err != nil {
				return err
			}
			x := doorOrderOf(o)
			if o.Fulfilment == "delivery" {
				if x.Delivery, err = deliveryProgressTx(r.Context(), tx, c.Business, o.ID); err != nil {
					return err
				}
			}
			// Invoiced: paid through its invoice, never on its own.
			if x.Invoice, err = orderInvoiceTx(r.Context(), tx, c.Business, o.ID); err != nil {
				return err
			}
			if x.Pay, x.PayHow = hows[ref].with(x.Pay); x.Invoice != nil {
				x.Pay, x.PayHow = false, ""
			}
			out = append(out, x)
		}
		return nil
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	keys := make([]string, len(out))
	for i, o := range out {
		if o.Pay {
			keys[i] = youOrderKey(business, o.Reference, o.DueKobo)
		}
	}
	for i, offer := range s.youPaysOffer(r.Context(), person, keys) {
		out[i].PayFromWallet = offer
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": out})
}

// doorPay is GET /v1/me/chats/{id}/orders/{reference}/pay: the pay link
// of one of the person's orders or bookings, while something is due.
func (s *Server) doorPay(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if s.Orders == nil {
		s.personFail(w, r, errDoorNone)
		return
	}
	ref := chi.URLParam(r, "reference")
	var link string
	var due, left int64
	var business uuid.UUID
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"reference": ref}, func(tx pgx.Tx, c personChat) error {
		var mine bool
		business = c.Business
		if err := tx.QueryRow(r.Context(), `SELECT person_id IS NOT DISTINCT FROM $3, GREATEST(total_kobo + extra_kobo - paid_kobo, 0) FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`,
			c.Business, ref, person).Scan(&mine, &left); err != nil {
			return err
		}
		if !mine {
			return errDoorNone
		}
		var err error
		link, due, err = s.payLinkTx(r.Context(), tx, c.Business, ref)
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	offer, busy := s.youOrderLinkOffer(r.Context(), person, business, ref, due > 0, left)
	writeJSON(w, http.StatusOK, map[string]any{"reference": ref, "url": link, "due_kobo": due, "pay_from_wallet": offer, "wallet_paying": busy})
}

// errOrderClosed is what a person is told for a pay link of an order that
// can no longer be paid (cancelled, declined, expired, refunded, done).
const errOrderClosed = "This order is closed."

// payLinkTx is the pay link of one of the person's orders or bookings
// with business (the door into it open), while something is due and it
// can be paid in the app; refused in plain words otherwise.
func (s *Server) payLinkTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, ref string) (string, int64, error) {
	o, err := s.Orders.GetOrder(ctx, tx, business, ref)
	if errors.Is(err, storefront.ErrNoOrder) {
		return "", 0, errDoorNone
	}
	if err != nil {
		return "", 0, err
	}
	// The one rule Orders on You's Pay follows (storefront.PayableNow,
	// taskiem_order_payable_now): a closed order is handed no link, and
	// each other refusal says why.
	// Invoiced: paid through its invoice, never by a link of its own.
	if inv, err := orderInvoiceTx(ctx, tx, business, o.ID); err != nil {
		return "", 0, err
	} else if inv != nil {
		return "", 0, errOrderInvoiced(inv)
	}
	due := o.BalanceKobo()
	switch {
	case o.PaidInShares && slices.Contains(storefront.PayableStatuses, o.Status):
		// Ordered together, each paying their share: its own link would
		// take the whole of it again. Shares are paid from the basket.
		return "", 0, customerSendErr{http.StatusConflict, "Each pays their own share of this order: pay from the basket in your chat or group."}
	case o.PayableNow():
	case o.Status == "price_changed":
		return "", 0, customerSendErr{http.StatusConflict, "This order waits for you to confirm a new price. Ask them here in the chat."}
	case !slices.Contains(storefront.PayableStatuses, o.Status):
		return "", 0, customerSendErr{http.StatusConflict, errOrderClosed}
	case due <= 0:
		return "", 0, customerSendErr{http.StatusConflict, "Nothing is due on this order."}
	case o.Payment == "none":
		return "", 0, customerSendErr{http.StatusConflict, "They take payment for this outside the app. Ask them here how to pay."}
	default: // received, to be paid once accepted
		return "", 0, customerSendErr{http.StatusConflict, "You pay once they accept your order. They will tell you here."}
	}
	// No way to take it in the app: the page would only say to wait.
	if hows, err := s.payHowTx(ctx, tx, business, []string{ref}); err != nil {
		return "", 0, err
	} else if !hows[ref].pay {
		return "", 0, customerSendErr{http.StatusConflict, "They take payment for this outside the app. Ask them here how to pay."}
	}
	link, err := s.Orders.ChatStatusLink(ctx, tx, business, o)
	if err != nil {
		return "", 0, err
	}
	if link == "" {
		return "", 0, customerSendErr{http.StatusConflict, "This order cannot be paid in the app. Ask them here in the chat."}
	}
	return link, due, nil
}

// orderLine is a line of an order placed in the app: an item, or one of a
// product's sizes and colours, and how many.
type orderLine struct {
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
	// SeenPriceKobo is the price the app showed for one (docs/spec/
	// storefronts.md, "Prices at once"): charged when it was the item's
	// price within the last two hours, unless the price now is lower.
	SeenPriceKobo *int64 `json:"seen_price_kobo,omitempty"`
	// Options are the choices picked, by group then by number, as the
	// shop's items list them: one in a group of one (its first when none
	// is given), any number up to the group's most in a group of any.
	// SeenPriceKobo is then one with them.
	Options [][]int `json:"options,omitempty"`
}

// errAppOrdersClosed refuses an order placed in the app.
var errAppOrdersClosed = errors.New("orders closed")

// doorPlaceOrder is POST /v1/me/chats/{id}/orders, with an
// Idempotency-Key: {lines, fulfilment, zone, address, note}. The order is
// priced from their shop as it is now, and goes into their storefront's
// inbox as an order of the kind app, linked to the person, under the
// person's name and phone; their order workflow takes it from there. A
// repeat of the same key answers the first order. The conversation shows
// the order as a card, to both sides.
func (s *Server) doorPlaceOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Lines      []orderLine `json:"lines"`
		Fulfilment string      `json:"fulfilment"`
		Zone       string      `json:"zone"`
		Address    string      `json:"address"`
		Landmark   string      `json:"landmark"`
		// AddressID: one of the person's saved addresses (§13), copied
		// into the order in place of address and landmark.
		AddressID *uuid.UUID `json:"address_id"`
		Note      string     `json:"note"`
		// PickupPlaceID: for pickup, the pickup point chosen, one of the
		// shop's pickup_places (phase 7).
		PickupPlaceID *uuid.UUID `json:"pickup_place_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Address, in.Landmark, in.Note = strings.TrimSpace(in.Address), strings.TrimSpace(in.Landmark), strings.TrimSpace(in.Note)
	switch {
	case len(in.Lines) == 0 || len(in.Lines) > 50:
		writeErr(w, http.StatusBadRequest, "an order has 1 to 50 lines")
		return
	case len([]rune(in.Address)) > 300, len([]rune(in.Landmark)) > 300, len([]rune(in.Note)) > 500:
		writeErr(w, http.StatusBadRequest, "the address and landmark are up to 300 characters each, a note up to 500")
		return
	}
	to := deliverTo{Address: in.Address, Landmark: in.Landmark}
	if in.AddressID != nil {
		// Read in the person's own scope, before any door opens: the
		// business is given the copy on its order, never the saved list.
		a, err := s.savedAddress(ctx, person, *in.AddressID)
		if err != nil {
			s.personFail(w, r, err)
			return
		}
		to = a.deliverTo()
	}
	to.PickupPlace = in.PickupPlaceID
	if s.Orders == nil || len(s.Orders.InboxKey) == 0 {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Orders cannot be placed here yet.", "code": "orders_closed"})
		return
	}
	var phone *string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_of($1)`, person).Scan(&phone); err != nil {
		s.fail(w, r, err)
		return
	}
	if phone == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Add your phone number first: the business needs it for your order.", "code": "phone_needed"})
		return
	}
	var out doorOrder
	var first bool
	for range 3 {
		out, first, err = s.placeAppOrder(ctx, person, chi.URLParam(r, "id"), key, *phone, in.Lines, in.Fulfilment, in.Zone, to, in.AddressID != nil, in.Note, false)
		if !errors.Is(err, errReferenceTaken) {
			break
		}
	}
	var se customerSendErr
	switch {
	case errors.Is(err, errAppOrdersClosed):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "They do not take orders in the app right now. Ask them here in the chat.", "code": "orders_closed"})
		return
	case errors.As(err, &se):
		writeJSON(w, se.code, map[string]string{"error": se.msg, "code": "order_refused"})
		return
	case err != nil:
		s.personFail(w, r, err)
		return
	}
	code := http.StatusCreated
	if !first {
		code = http.StatusOK
	}
	writeJSON(w, code, map[string]any{"order": out})
}

// placeAppOrder places an order in one transaction through the door: the
// shop read as it is now, the lines priced, the sealed submission into
// the inbox, and the order's card in both copies of the conversation.
func (s *Server) placeAppOrder(ctx context.Context, person uuid.UUID, chatID, key, phone string, lines []orderLine, fulfilment, zone string, to deliverTo, saved bool, note string, inShares bool) (doorOrder, bool, error) {
	var out doorOrder
	first := false
	address, landmark := to.Address, to.Landmark
	detail := map[string]any{"key": key}
	if saved {
		detail["saved_address"] = true
	}
	// Priced from the products as they are now: the shop's copy brought up
	// to the table when it is behind, and the lines read from the table
	// itself where it answers (docs/spec/storefronts.md, "Prices at once").
	live := s.liveOrderPrices(ctx, person, chatID, lines)
	var notes []string
	err := s.doorOnce(ctx, person, chatID, "customer.order", detail, func(tx pgx.Tx, c personChat) error {
		// One request of a key at a time: a repeat sent at once waits for
		// the first, then finds its order.
		if err := idemLockTx(ctx, tx, "app-order:"+person.String()+":"+c.Business.String()+":"+key); err != nil {
			return err
		}
		// The same request again: the order it placed, by its card.
		if again, err := personRepeat(ctx, tx, person, c.ID, "order:"+key); err != nil || again != nil {
			if again != nil && again.Card != nil {
				out = doorOrder{Reference: again.Card.Reference, Kind: "order", Status: "sent", Summary: again.Card.Line, CreatedAt: again.CreatedAt}
				if again.Card.TotalKobo != nil {
					out.TotalKobo = *again.Card.TotalKobo
				}
			}
			return err
		}
		if err := nameOneTx(ctx, tx, &c); err != nil {
			return err
		}
		if err := unblockedTx(ctx, tx, c, "order"); err != nil {
			return err
		}
		shop, err := theirShopTx(ctx, tx, c.Business, c.Name)
		if err != nil {
			return err
		}
		if !shop.Open || shop.action == nil {
			return errAppOrdersClosed
		}
		byID := map[string]storefront.Item{}
		parent := map[string]storefront.Item{}
		for _, it := range shop.all {
			byID[it.ID] = it
		}
		for _, it := range shop.all {
			if it.VariantOf != "" {
				parent[it.ID] = byID[it.VariantOf]
			}
		}
		basket := make([]storefront.Line, 0, len(lines))
		wanted := map[string]int64{}
		var total int64
		for _, l := range lines {
			it, ok := byID[l.ItemID]
			if !ok || it.DurationMinutes > 0 || it.Variants > 0 {
				return customerSendErr{http.StatusUnprocessableEntity, "One of the items is not in their shop now (choose a size where there are sizes)."}
			}
			if l.Quantity < 1 || l.Quantity > 99 {
				return customerSendErr{http.StatusBadRequest, "Each line is 1 to 99 of an item."}
			}
			price := it.PriceKobo
			if lv, ok := live[it.ID]; ok {
				price = &lv
			}
			name := it.Name
			if p, ok := parent[it.ID]; ok {
				if price == nil {
					price = p.PriceKobo
					if lv, ok := live[p.ID]; ok {
						price = &lv
					}
				}
				if name == "" || name == p.Name {
					var vs []string
					for _, v := range it.Variant {
						vs = append(vs, v)
					}
					name = strings.TrimSpace(p.Name + " " + strings.Join(vs, " "))
				}
			}
			if !available(it) || price == nil || *price < 1 {
				return customerSendErr{http.StatusUnprocessableEntity, name + " is not available now."}
			}
			// Its choices, priced from the shop's copy as the shop's page
			// prices them (a size's are its product's).
			opts, add, ok := it.ChooseAll(l.Options)
			if !ok {
				return customerSendErr{http.StatusUnprocessableEntity, "Choose from the options for " + name + "."}
			}
			seen := l.SeenPriceKobo
			if seen != nil && add > 0 {
				base := *seen - add
				seen = &base
			}
			// The same item on two lines counts as one.
			wanted[it.ID] += int64(l.Quantity)
			if it.Stock != nil && wanted[it.ID] > *it.Stock {
				return customerSendErr{http.StatusUnprocessableEntity, fmt.Sprintf("Only %d of %s left.", *it.Stock, name)}
			}
			// The price they were shown, kept when it was the item's in the
			// last two hours; a lower price now wins.
			was := false
			if seen != nil && *seen > 0 && *seen < *price {
				if was, err = storefront.PriceWas(ctx, tx, c.Business, it.ID, *seen, storefront.SeenPriceKept); err != nil {
					return err
				}
			}
			charge, changed := storefront.SeenPrice(seen, *price, was)
			unit := charge + add
			if changed {
				notes = append(notes, name+" is now "+storefront.FormatNaira(unit))
			}
			line := storefront.Line{ID: it.ID, Name: name, Quantity: l.Quantity, PriceKobo: unit, LineKobo: int64(l.Quantity) * unit, Kept: charge != *price, Options: opts}
			basket = append(basket, line)
			total += line.LineKobo
		}
		var fee int64
		var pickup string
		switch {
		case fulfilment == "delivery" && shop.Delivery:
			if address == "" {
				return customerSendErr{http.StatusBadRequest, "Give the address to deliver to."}
			}
			if len(shop.Zones) > 0 {
				found := false
				for _, z := range shop.Zones {
					if z.Name == zone {
						fee, found = z.FeeKobo, true
					}
				}
				if !found {
					return customerSendErr{http.StatusBadRequest, "Choose one of the areas they deliver to."}
				}
			} else {
				zone = ""
			}
		case fulfilment == "pickup" && shop.Pickup:
			zone, address, landmark = "", "", ""
			switch {
			case to.PickupPlace != nil:
				if !slices.ContainsFunc(shop.PickupPlaces, func(x pickupPlace) bool { return x.ID == *to.PickupPlace }) {
					return customerSendErr{http.StatusBadRequest, "Choose one of the places they hand orders over."}
				}
				if len(shop.PickupPlaces) > 1 {
					pickup = to.PickupPlace.String()
				}
			case len(shop.PickupPlaces) > 1:
				// Two or more places to collect from: the customer says which.
				return customerSendErr{http.StatusBadRequest, "Choose where you'll pick it up."}
			}
		case fulfilment == "" && !shop.Pickup && !shop.Delivery:
		default:
			return customerSendErr{http.StatusBadRequest, "Choose pickup or delivery, as they offer it."}
		}
		total += fee
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, person).Scan(&name); err != nil {
			return err
		}
		ref := storefront.NewReference(shop.slug)
		statusKey, hash := storefront.NewStatusKey()
		if len(notes) > 0 {
			// A note on the order: what it is charged other than shown.
			note = strings.TrimSpace(note + "\n" + strings.Join(notes, ". ") + ".")
		}
		sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: name, Phone: phone, Address: address, Landmark: landmark, Message: note},
			Basket: basket, TotalKobo: total, Fulfilment: fulfilment, Zone: zone, DeliveryKobo: fee, Payment: shop.Payment, Channel: "app",
			PersonID: person.String(), StatusKey: statusKey, Submitted: time.Now().UTC(), InShares: inShares, PickupPlace: pickup}
		payload, err := storefront.SealSubmission(s.Orders.InboxKey, shop.sf, ref, sub)
		if err != nil {
			return err
		}
		idem := sha256.Sum256([]byte("app-order:" + person.String() + ":" + c.Business.String() + ":" + key))
		var got *string
		err = tx.QueryRow(ctx, `SELECT taskiem_customer_order($1, $2, $3, $4, $5)`, *shop.action, ref, idem[:], hash, payload).Scan(&got)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "storefront_inbox_reference_key" {
			return errReferenceTaken
		}
		if err != nil {
			return err
		}
		if got == nil {
			return errAppOrdersClosed
		}
		out = doorOrder{Reference: *got, Kind: "order", Status: "sent", Summary: storefront.Summary(basket), TotalKobo: total, CreatedAt: time.Now().UTC(), PriceNotes: notes}
		first = *got == ref
		if !first {
			return nil
		}
		return s.doorCardTx(ctx, tx, c, person, "order:"+key, customerCard{Type: "order", Reference: ref, Title: "Order " + ref,
			Line: storefront.Summary(basket), Status: "received", TotalKobo: &total})
	})
	return out, first, err
}

// liveOrderPrices are the prices of an order's items now, by id: the
// prices in the business's shop copy are made current first when its
// products changed after it was copied (shopPricesNow, with no moderation
// to wait on), and the lines (and their products) read from the table
// where the orders can (storefront.Orders.Live). Anything not read is
// priced from the copy. Never an error: the order goes ahead.
func (s *Server) liveOrderPrices(ctx context.Context, person uuid.UUID, chatID string, lines []orderLine) map[string]int64 {
	out := map[string]int64{}
	var business uuid.UUID
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		c, err := personChatTx(ctx, tx, person, chatID)
		business = c.Business
		return err
	}); err != nil || business == uuid.Nil {
		return out
	}
	var behind bool
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{business}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM storefronts s JOIN data_tables d ON d.id = s.catalogue_table
			JOIN table_row_changes c ON c.tenant_id = s.tenant_id AND c.table_name = d.name
			WHERE s.tenant_id = $1 AND c.changed_at > COALESCE(s.catalogue_synced_at, '-infinity'))`, business).Scan(&behind)
	}); err != nil {
		s.Logger.Warn("storefront: is the copy behind", "tenant", business, "err", err)
	}
	// Behind: its prices only, never the full refresh (moderation can
	// take minutes); that is left to the background.
	if behind {
		if err := s.shopPricesNow(ctx, business); err != nil {
			s.Logger.Warn("storefront: the copy's prices before an order", "tenant", business, "err", err)
		}
	}
	if s.Orders == nil || s.Orders.Live == nil || len(lines) == 0 {
		return out
	}
	ids := make([]string, 0, len(lines))
	for _, l := range lines {
		ids = append(ids, l.ItemID)
	}
	got, err := s.Orders.Live.Items(ctx, business, storefront.Source{}, ids)
	if err != nil {
		s.Logger.Warn("storefront: an order's prices from the table", "tenant", business, "err", err)
		return out
	}
	var parents []string
	for id, it := range got {
		if it.PriceKobo != nil {
			out[id] = *it.PriceKobo
		} else if it.VariantOf != "" {
			parents = append(parents, it.VariantOf)
		}
	}
	if len(parents) > 0 {
		if more, err := s.Orders.Live.Items(ctx, business, storefront.Source{}, parents); err == nil {
			for id, it := range more {
				if it.PriceKobo != nil {
					out[id] = *it.PriceKobo
				}
			}
		}
	}
	return out
}

// idemLockTx holds an Idempotency-Key until the transaction ends.
func idemLockTx(ctx context.Context, tx pgx.Tx, key string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key)
	return err
}

// doorCardTx writes a card the person's own action made (an order, a
// booking) into both copies of the conversation, the door open.
func (s *Server) doorCardTx(ctx context.Context, tx pgx.Tx, c personChat, person uuid.UUID, clientID string, card customerCard) error {
	var thread uuid.UUID
	var subject string
	if err := tx.QueryRow(ctx, `SELECT id, subject_id FROM customer_conversations WHERE tenant_id = $1 AND person_id = $2 AND line = 'app'`,
		c.Business, person).Scan(&thread, &subject); err != nil {
		return err
	}
	if again, err := personRepeat(ctx, tx, person, c.ID, clientID); err != nil || again != nil {
		return err
	}
	text := card.Title
	if card.Line != "" {
		text += ": " + card.Line
	}
	_, _, err := s.writeAppMessageTx(ctx, tx, appMessage{id: uuid.Must(uuid.NewV7()), tenant: c.Business, thread: thread, subject: subject, person: person,
		fromPerson: true, kind: "card", text: text, card: &card, clientID: clientID})
	return err
}

// doorBook is POST /v1/me/chats/{id}/bookings, with an Idempotency-Key:
// {service_id, start, note} books one of their services at a free time,
// as their page's booking would, under the person's name and phone, and
// linked to them. A repeat of the key answers the first booking.
func (s *Server) doorBook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		ServiceID string    `json:"service_id"`
		Start     time.Time `json:"start"`
		Note      string    `json:"note"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > 500 {
		writeErr(w, http.StatusBadRequest, "a note is at most 500 characters")
		return
	}
	if !s.bookingsRecorded() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Bookings cannot be made here yet.", "code": "bookings_closed"})
		return
	}
	var phone *string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_of($1)`, person).Scan(&phone); err != nil {
		s.fail(w, r, err)
		return
	}
	if phone == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Add your phone number first: the business needs it for your booking.", "code": "phone_needed"})
		return
	}
	var got linkBooking
	var first bool
	for range 3 {
		got, first, err = s.bookInApp(ctx, person, chi.URLParam(r, "id"), key, *phone, in.ServiceID, in.Start, in.Note)
		if !errors.Is(err, errReferenceTaken) {
			break
		}
	}
	var pe *pgconn.PgError
	switch {
	case errors.As(err, &pe) && pe.Code == "23P01", errors.Is(err, errBookingTaken):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "That time was just taken. Please choose another.", "code": "slot_taken"})
		return
	case errors.Is(err, errBookingTime):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Please choose one of the times shown.", "code": "pick_time"})
		return
	case errors.Is(err, errBookingClosed):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "They do not take bookings in the app right now. Ask them here in the chat.", "code": "bookings_closed"})
		return
	case err != nil:
		s.personFail(w, r, err)
		return
	}
	code := http.StatusCreated
	if !first {
		code = http.StatusOK
	}
	writeJSON(w, code, map[string]any{"booking": got})
}

// bookInApp books through the door in one transaction: the service and
// the time checked against their calendar as it is now, the slot held and
// the sealed booking into their inbox (taskiem_link_book, which acts for
// the business in scope), and the booking's card in the conversation.
func (s *Server) bookInApp(ctx context.Context, person uuid.UUID, chatID, key, phone, serviceID string, start time.Time, note string) (linkBooking, bool, error) {
	var got linkBooking
	first := false
	err := s.doorOnce(ctx, person, chatID, "customer.booking", map[string]any{"key": key, "service": serviceID}, func(tx pgx.Tx, c personChat) error {
		// One request of a key at a time: a repeat sent at once waits for
		// the first, then finds its booking (rather than its slot taken).
		if err := idemLockTx(ctx, tx, "app-booking:"+person.String()+":"+c.Business.String()+":"+key); err != nil {
			return err
		}
		// The same request again: the booking it made, by its card.
		if again, err := personRepeat(ctx, tx, person, c.ID, "booking:"+key); err != nil || again != nil {
			if again != nil && again.Card != nil {
				got = linkBooking{Reference: again.Card.Reference, ServiceID: again.Card.ServiceID, PriceKobo: again.Card.TotalKobo}
			}
			return err
		}
		if err := unblockedTx(ctx, tx, c, "book"); err != nil {
			return err
		}
		idem := sha256.Sum256([]byte("app-booking:" + person.String() + ":" + c.Business.String() + ":" + key))
		b, err := theirBookingTx(ctx, tx, c.Business, "")
		if err != nil {
			return err
		}
		it, svc, ok := findLinkService(b.services, serviceID)
		if !ok {
			return errDoorNone
		}
		if !b.open || b.action == nil {
			return errBookingClosed
		}
		now := time.Now()
		if !b.avail.Offers(svc, start, now, nil) {
			return errBookingTime
		}
		pay, err := s.bookingPayTx(ctx, tx, *b.action)
		if err != nil {
			return err
		}
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, person).Scan(&name); err != nil {
			return err
		}
		r := storefront.NewReference(b.slug)
		got = linkBooking{Reference: r, ServiceID: it.ID, ServiceName: it.Name, StartsAt: start.UTC(), EndsAt: start.Add(svc.Duration).UTC()}
		if it.PriceKobo != nil && *it.PriceKobo > 0 {
			got.PriceKobo = it.PriceKobo
		}
		statusKey, hash := storefront.NewStatusKey()
		sub := storefront.Submission{Kind: "booking", Customer: storefront.Customer{Name: name, Phone: phone, Message: note}, Payment: pay.payment, Channel: "app",
			PersonID: person.String(), StatusKey: statusKey, Submitted: now.UTC(),
			Booking: &storefront.Booked{ServiceID: it.ID, ServiceName: it.Name, Start: start.UTC(), End: start.Add(svc.Duration).UTC(),
				Until: start.Add(svc.Duration + svc.Buffer).UTC(), Capacity: svc.Capacity}}
		if got.PriceKobo != nil {
			sub.TotalKobo = *got.PriceKobo
			// The deposit the business asks, as its page's form does.
			if pay.options.DepositPercent > 0 && pay.payment != "none" {
				sub.DepositKobo = pay.options.Deposit(sub.TotalKobo)
			}
		}
		payload, err := storefront.SealSubmission(s.Orders.InboxKey, b.storefront, r, sub)
		if err != nil {
			return err
		}
		var booked *string
		err = tx.QueryRow(ctx, `SELECT taskiem_link_book($1, $2, $3, $4, $5, $6, $7, $8, $9)`, *b.action, r, idem[:], hash, payload,
			it.ID, sub.Booking.Start, sub.Booking.Until, svc.Capacity).Scan(&booked)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "storefront_inbox_reference_key" {
			return errReferenceTaken
		}
		if err != nil {
			return err
		}
		if booked == nil {
			return errBookingClosed
		}
		if *booked != r {
			// The same request again: the first booking stands.
			got.Reference = *booked
			return nil
		}
		first = true
		when := start.In(storefront.Lagos)
		return s.doorCardTx(ctx, tx, c, person, "booking:"+key, customerCard{Type: "booking", Reference: r, Title: "Booking " + r,
			Line: it.Name + ", " + when.Format("Mon 2 Jan") + " at " + when.Format("15:04"), Status: "received", ServiceID: it.ID, TotalKobo: got.PriceKobo})
	})
	return got, first, err
}

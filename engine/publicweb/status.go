package publicweb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The customer's status page, GET /o/{reference}?k={status key}: what has
// happened to what they sent, and the payment link when there is one. It
// shows nothing personal, so a link passed on or left in a browser's
// history gives nothing away but the order's state.

// statusData is the status template's input; the change pages use it too.
type statusData struct {
	pageData
	Business  string
	Reference string
	Headline  string
	Error     string
	Lines     []string
	Refresh   bool
	PayURL    string
	PayLabel  string
	NewTab    bool // embedded: payment opens outside the frame
	// Transfer is Pay by bank transfer (N3); RefreshAfter refreshes the
	// page after that many seconds while an account is coming or open.
	Transfer     *transferView
	RefreshAfter int
	// Rate asks how a delivered order's delivery was (dispatch D5).
	Rate *rateView
	// pay is the waiting order's transfer, read before the words.
	pay *OrderPayment
	// now is the page's time, for a held time's day.
	now  time.Time
	Home string
	// Buttons post a change (each a form with Token); Links go to the
	// change pages, or back.
	Buttons  []changeButton
	Links    []statusLinkView
	Token    string
	Honeypot string
	// Embed, Origins and Sent: a frame tells its verified website the
	// action and the reference once, when it is sent (Sent, the action's
	// address), and nothing of the customer (forms-that-sell §5.5).
	Embed   bool
	Origins string
	Sent    string
	// Receipt is what was ordered and how it is had (shopping plan P5);
	// Whats and Phone are the business, for a question; Shop is back to
	// the shop, the front it was ordered from.
	Receipt *receiptView
	Whats   string
	Phone   string
	Shop    string
}

// receiptView is an order's receipt on its status page.
type receiptView struct {
	// Title is what the list is: "What you ordered", "What you are
	// hiring" (shopping plan P6d).
	Title                     string
	Lines                     []receiptLine
	Subtotal, Delivery, Total string
	// Discount is what a code, or the shop it was made in, took off; ""
	// for none.
	Discount string
	// Way is how it is had: "Pickup from …" or "Delivery to …".
	Way string
	// Held is when it is had: a hire's days and its return, a space's
	// times, an event's or a class's start; Tickets a paid ticket order's
	// codes.
	Held    []string
	Tickets []ticketView
}

// ticketView is one seat's code on the status page.
type ticketView struct {
	Code, Event, When string
	In                bool
}

type receiptLine struct {
	Qty                          int
	Name, Choices, Amount, Small string
}

type changeButton struct {
	Action, Do, Label string
	Primary           bool
	// Date is a day the change asks for (a hire's move).
	Date *dateField
}

type statusLinkView struct {
	Href, Label string
}

func (s *Server) serveStatus(w http.ResponseWriter, r *http.Request, site Site, ref string, embed bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		s.page(w, r, http.StatusMethodNotAllowed, "notfound", pageData{Title: "Page not found"})
		return
	}
	key := r.URL.Query().Get("k")
	o, ok := s.statusOf(w, r, site, ref, key)
	if !ok {
		return
	}
	d, err := s.statusPage(r.Context(), site, ref, key, o, embed)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: booking status", "storefront", site.ID, "err", err)
		}
		s.page(w, r, http.StatusServiceUnavailable, "unavailable", pageData{Title: "Try again shortly"})
		return
	}
	if embed {
		if origins, err := s.embedOrigins(r.Context(), site.Tenant); err == nil {
			d.Embed, d.Origins = true, strings.Join(origins, " ")
		}
		if sent := r.URL.Query().Get("sent"); actionRef.MatchString(sent) {
			d.Sent = sent
		}
	}
	// Sent from this browser, its cart is emptied (cart.js).
	d.CartSent = o.Kind == "order"
	s.renderPrivate(w, r, http.StatusOK, "status.html", d)
}

// statusOf reads the submission behind a status link, answering the
// request itself when there is none to show.
func (s *Server) statusOf(w http.ResponseWriter, r *http.Request, site Site, ref, key string) (OrderState, bool) {
	if s.OrderStatus == nil || ref == "" || len(ref) > 20 || key == "" || len(key) > 64 {
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
		return OrderState{}, false
	}
	o, ok, err := s.OrderStatus(r.Context(), ref, storefront.StatusHash(key))
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: order status", "storefront", site.ID, "err", err)
		}
		s.page(w, r, http.StatusServiceUnavailable, "unavailable", pageData{Title: "Try again shortly"})
		return OrderState{}, false
	}
	// Another storefront's order answers as unknown on this host.
	if !ok || o.Storefront != site.ID {
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
		return OrderState{}, false
	}
	return o, true
}

// statusHead is a status or change page's frame: the business's name and
// colour, and the way home.
func (s *Server) statusHead(ctx context.Context, site Site, ref string, embed bool) (statusData, StorefrontPage) {
	d := statusData{pageData: pageData{Lang: "en"}, Business: "the business", Reference: ref, NewTab: embed, Home: "/", Honeypot: formguard.HoneypotField}
	if embed {
		d.Home = ""
	}
	p, ok, err := s.storefrontPage(ctx, site)
	if err == nil && ok {
		c := p.Model.Card
		d.Business = c.Name
		if c.Language != "" {
			d.Lang = c.Language
		}
		d.Look = s.lookFor(ctx, site.Tenant, c.Name)
	}
	return d, p
}

// statusPage builds a status page: the plain words for where the
// submission is and, for a booking or new prices, what the customer may
// change.
func (s *Server) statusPage(ctx context.Context, site Site, ref, key string, o OrderState, embed bool) (statusData, error) {
	d, p := s.statusHead(ctx, site, ref, embed)
	prefix := ""
	if embed {
		prefix = "/embed"
	}
	// A later step asks for more on an order paid before (fronts F5).
	step := o.AskedKobo > 0 && o.Status != "awaiting_payment"
	if (o.Status == "awaiting_payment" || step) && s.OrderPay != nil {
		p, ok, err := s.OrderPay.Payment(ctx, ref, storefront.StatusHash(key))
		if err != nil {
			return d, err
		}
		if ok {
			d.pay, d.now = &p, s.now()
		}
	}
	another := false
	switch {
	case o.Status == "price_changed":
		if err := s.priceWords(ctx, &d, site, ref, key, o, prefix); err != nil {
			return d, err
		}
	case o.Kind == "booking" && o.Status == "processing":
		d.Headline, d.Refresh = "We have your booking "+ref, true
		d.Lines = []string{"This page will update in a moment."}
	case o.Kind == "booking" && s.Booking != nil:
		b, ok, err := s.Booking(ctx, ref, storefront.StatusHash(key))
		if err != nil {
			return d, err
		}
		if !ok {
			statusWords(&d, o)
			break
		}
		bookingWords(&d, b)
		if b.Status == "cancelled" && o.PaidKobo > 0 {
			d.Lines = append(d.Lines, "You paid "+storefront.FormatNaira(o.PaidKobo)+". It is not refunded. Contact "+d.Business+" if you have questions.")
		}
		// Another visit, another day: the form again (shopping plan F17).
		another = liveBooking(b.Status) && s.bookingsOpen()
		if !liveBooking(b.Status) || !s.changesOpen() {
			break
		}
		cutoff, ok := s.cutoff(ctx, site, p)
		switch {
		case !ok:
		case changeable(b.Start, cutoff, s.now()):
			d.Links = append(d.Links, statusLinkView{Href: statusLink(prefix, ref, key, "move"), Label: "Move to another time"},
				statusLinkView{Href: statusLink(prefix, ref, key, "cancel"), Label: "Cancel booking"})
		default:
			d.Lines = append(d.Lines, tooLate(d.Business))
		}
	default:
		statusWords(&d, o)
	}
	if another {
		d.Links = append(d.Links, statusLinkView{Href: prefix + "/a/booking", Label: "Book another time"})
	}
	moneyWords(&d, o, step)
	if o.Status == "awaiting_payment" || step {
		s.payByTransfer(&d, ref, key, prefix)
	}
	if (o.Kind == "order" || o.Kind == "chat" || o.Kind == "app") && o.Status == "completed" {
		if err := s.rateDelivery(ctx, &d, ref, key, prefix); err != nil {
			return d, err
		}
	}
	if err := s.receipt(ctx, &d, p, ref, key, o, embed); err != nil {
		return d, err
	}
	d.Title = d.Headline
	return d, nil
}

// receipt gives an order's status page what was ordered, how it is had and
// the way back to its shop and to the business (shopping plan P5): read
// once it is an order, not while it waits in the inbox. Nothing of the
// customer: the link may be passed on.
func (s *Server) receipt(ctx context.Context, d *statusData, p StorefrontPage, ref, key string, o OrderState, embed bool) error {
	if !embed {
		d.Whats, d.Phone, d.Shop = p.Model.WhatsLink, p.Model.Card.Phone, d.Home
	}
	// Not while it waits in the inbox, nor while a new price waits on the
	// customer (the basket and total are the old ones until it is taken).
	if s.Receipt == nil || o.Status == "processing" || o.Status == "price_changed" || !receiptKinds[o.Kind] {
		return nil
	}
	r, ok, err := s.Receipt(ctx, ref, storefront.StatusHash(key))
	if err != nil {
		// The receipt is extra: the page, and its Pay, without it.
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: order receipt", "err", err)
		}
		return nil
	}
	if !ok || len(r.Basket) == 0 {
		return nil
	}
	items, actions := p.Items, p.Model.Home().Actions
	if r.FrontSlug != "" {
		if f, found := frontOf(p, r.FrontSlug); found {
			items, actions = p.Lists[f.ListTable()], f.Actions
			if !embed {
				d.Shop, d.Home = "/"+f.Slug, "/"+f.Slug
			}
		}
	}
	photos := map[string]string{}
	for _, it := range items {
		photos[it.ID] = it.Photo.Near(320)
	}
	// A line from a Food or Shop front, in the shop's one order (shopping
	// plan P6c): its photo from that front's list.
	for _, l := range r.Basket {
		if f, found := frontOf(p, l.Front); found && l.Front != "" {
			for _, it := range p.Lists[f.ListTable()] {
				if it.ID == l.ID {
					photos[l.Key()] = it.Photo.Near(320)
				}
			}
		}
	}
	v := &receiptView{}
	var sub int64
	for _, l := range r.Basket {
		var choices []string
		for _, c := range l.Options {
			choices = append(choices, c.Choice)
		}
		// A hire's line counts its days, a space's its hours or days: the
		// receipt says how many are hired, and for how long.
		qty := l.Quantity
		switch {
		case o.Kind == "hire" && r.Starts != nil && r.Ends != nil:
			if days := int(r.Ends.Sub(*r.Starts).Hours()/24 + 0.5); days > 1 && qty%days == 0 {
				qty /= days
			}
		case o.Kind == "space" && l.Unit != "":
			unit := l.Unit
			if qty != 1 {
				unit += "s"
			}
			choices = append(choices, fmt.Sprintf("%d %s", qty, unit))
			qty = 1
		}
		// No line's note: the link may be passed on, and a note may say
		// what is the customer's own ("gate code 4471"); the business and
		// the signed-in buyer see it (P7 review).
		v.Lines = append(v.Lines, receiptLine{Qty: qty, Name: l.Name, Choices: strings.Join(choices, ", "), Amount: storefront.FormatNaira(l.LineKobo), Small: photos[l.Key()]})
		sub += l.LineKobo
	}
	v.Subtotal, v.Total = storefront.FormatNaira(sub), storefront.FormatNaira(o.TotalKobo)
	v.Title, v.Tickets = receiptTitle(o.Kind), ticketViews(r)
	if len(v.Tickets) > 0 && o.Status == "paid" {
		// Their codes are here: nothing more is confirmed.
		d.Headline = "Your tickets are ready"
		d.Lines = []string{"Your payment has been received.", "Show the code of each ticket at the door."}
	}
	// The days or times held, while they are: an order ended holds none.
	switch o.Status {
	case "cancelled", "refund_due", "declined", "expired":
	default:
		v.Held = heldWords(o.Kind, r)
	}
	prefix := ""
	if embed {
		prefix = "/embed"
	}
	s.heldLinks(d, o, r, prefix, ref, key)
	switch r.Fulfilment {
	case "pickup":
		v.Way = "Pickup"
		if r.PlaceName != "" {
			v.Way = "Pickup from " + r.PlaceName
			if r.PlaceAddress != "" {
				v.Way += ", " + r.PlaceAddress
			}
		}
	case "delivery":
		// Named only when it is one of the business's areas: an area the
		// customer typed is theirs, and the link may be passed on.
		v.Way = "Delivery"
		if isZone(actions, r.Zone) {
			v.Way = "Delivery to " + r.Zone
		}
		switch {
		case r.DeliveryKobo != nil:
			v.Delivery = storefront.FormatNaira(*r.DeliveryKobo)
		case freeZone(actions, r.Zone):
			v.Delivery = "Free"
		default:
			v.Delivery = "Confirmed by " + d.Business
		}
	}
	// What a code took off (ecommerce §9.4), so the sum adds up.
	if o.Kind == "order" && o.TotalKobo > 0 {
		off := sub - o.TotalKobo
		if r.DeliveryKobo != nil {
			off += *r.DeliveryKobo
		}
		if off > 0 {
			v.Discount = storefront.FormatNaira(off)
		}
	}
	d.Receipt = v
	// The total is the receipt's now, not a line of its own.
	kept := d.Lines[:0]
	for _, l := range d.Lines {
		if !strings.HasPrefix(l, "Total: ") {
			kept = append(kept, l)
		}
	}
	d.Lines = kept
	return nil
}

// receiptKinds have a receipt: an order, a quote, and what a front holds
// for its days, times or seats (shopping plan P6d).
var receiptKinds = map[string]bool{"order": true, "quote": true, "hire": true, "space": true, "tickets": true, "class": true}

// receiptTitle heads an order's lines by what it is.
func receiptTitle(kind string) string {
	switch kind {
	case "hire":
		return "What you are hiring"
	case "space":
		return "What you booked"
	case "tickets":
		return "Your tickets"
	case "class":
		return "Your places"
	}
	return "What you ordered"
}

// heldWords say when an order is had (shopping plan P6d): a hire's days
// and the day it is due back, a space's times, each event's or class's
// start.
func heldWords(kind string, r OrderReceipt) []string {
	switch kind {
	case "hire":
		if r.Starts == nil || r.Ends == nil {
			return nil
		}
		last := r.Ends.Add(-time.Minute)
		days := int(r.Ends.Sub(*r.Starts).Hours()/24 + 0.5)
		when := "On " + storefront.Day(*r.Starts) + ", 1 day"
		if days > 1 {
			when = fmt.Sprintf("From %s to %s, %d days", storefront.Day(*r.Starts), storefront.Day(last), days)
		}
		return []string{when, "Due back by the end of " + storefront.Day(last)}
	case "space":
		if r.Starts == nil || r.Ends == nil {
			return nil
		}
		if len(r.Basket) > 0 && r.Basket[0].Unit == "day" {
			if last := r.Ends.Add(-time.Minute); storefront.Day(last) != storefront.Day(*r.Starts) {
				return []string{"From " + storefront.Day(*r.Starts) + " to " + storefront.Day(last)}
			}
			return []string{"On " + storefront.Day(*r.Starts)}
		}
		return []string{storefront.When(*r.Starts) + " to " + r.Ends.In(storefront.Lagos).Format("15:04")}
	case "tickets", "class":
		var out []string
		for _, l := range r.Basket {
			if l.Starts != nil {
				w := storefront.When(*l.Starts)
				if len(r.Basket) > 1 {
					w = l.Name + ": " + w
				}
				out = append(out, w)
			}
		}
		if len(out) == 0 && r.Starts != nil {
			out = []string{storefront.When(*r.Starts)}
		}
		return out
	}
	return nil
}

// ticketViews are a paid ticket order's codes, each with its line's event
// and when it starts.
func ticketViews(r OrderReceipt) []ticketView {
	var out []ticketView
	for _, t := range r.Tickets {
		v := ticketView{Code: t.Code, In: t.In}
		for _, l := range r.Basket {
			if l.ID == t.ItemID || (t.ItemID == "" && len(r.Basket) == 1) {
				v.Event = l.Name
				if l.Starts != nil {
					v.When = storefront.When(*l.Starts)
				}
			}
		}
		if v.When == "" && r.Starts != nil {
			v.When = storefront.When(*r.Starts)
		}
		out = append(out, v)
	}
	return out
}

// kindWord is what a submission is called to the customer.
func kindWord(kind string) string {
	switch kind {
	case "quote":
		return "quote"
	case "hire":
		return "hire"
	case "space":
		return "booking"
	case "tickets":
		return "tickets"
	case "class":
		return "place"
	}
	return "order"
}

// isZone: zone is one of the order form's areas.
func isZone(actions []storefront.PublicAction, zone string) bool {
	if a, ok := findAction(actions, "order"); ok && zone != "" {
		for _, z := range a.Zones {
			if z.Name == zone {
				return true
			}
		}
	}
	return false
}

// freeZone: zone is one of the order form's areas, delivered free.
func freeZone(actions []storefront.PublicAction, zone string) bool {
	if a, ok := findAction(actions, "order"); ok && zone != "" {
		for _, z := range a.Zones {
			if z.Name == zone && z.FeeKobo == 0 {
				return true
			}
		}
	}
	return false
}

// cutoff is how close to a booking's start it may still be changed; ok is
// false when the services cannot be read.
func (s *Server) cutoff(ctx context.Context, site Site, p StorefrontPage) (int, bool) {
	sp, ok, err := s.services(ctx, site.ID)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: services", "storefront", site.ID, "err", err)
		}
		return 0, false
	}
	if !ok {
		return 0, false
	}
	return sp.Availability.Effective(p.Model.Card.Hours).CutoffMinutes, true
}

func tooLate(business string) string {
	return "It is too close to the time to change or cancel online. Please contact " + business + " directly."
}

// bookingWords says where a booking is, in plain sentences.
func bookingWords(d *statusData, b BookingState) {
	bn := d.Business
	what := b.ServiceName + ", " + storefront.When(b.Start)
	price := ""
	if b.TotalKobo > 0 {
		price = "Price: " + storefront.FormatNaira(b.TotalKobo)
	}
	switch b.Status {
	case "awaiting_payment":
		amount := b.TotalKobo
		if b.DepositKobo > 0 && b.DepositKobo < amount {
			amount = b.DepositKobo
		}
		if u := payLink(b.PaymentURL); u != "" {
			d.Headline = "Pay to book " + d.Reference
			d.PayURL, d.PayLabel = u, "Pay "+storefront.FormatNaira(amount)
			d.Lines = []string{what, d.heldLine(true), "You pay " + bn + " through their payment provider. Never share a PIN or one-time code with anyone."}
			return
		}
		if d.transferOnly() {
			d.Headline = "Pay to book " + d.Reference
			d.Lines = []string{what, d.heldLine(true), "Pay " + storefront.FormatNaira(amount) + " by bank transfer to the account number " + bn + " gives you here."}
			return
		}
		d.Headline, d.Refresh = "We have your booking "+d.Reference, true
		d.Lines = []string{what, "We are preparing your payment. This page will update in a moment."}
		return
	case "received":
		d.Headline = "Waiting for " + bn + " to confirm"
		d.Lines = []string{what, "You will get an SMS when they do."}
	case "accepted", "paid":
		d.Headline = "Your booking is confirmed"
		d.Lines = []string{what}
		if b.Status == "paid" {
			d.Lines = append(d.Lines, "Your payment has been received.")
		}
	case "declined":
		d.Headline = "Your booking was declined"
		d.Lines = []string{what, bn + " could not take this booking. Contact them directly if you have questions."}
	case "cancelled":
		d.Headline = "Your booking was cancelled"
		d.Lines = []string{what, "You can book another time."}
		price = ""
	case "refund_due":
		d.Headline = "Your booking was cancelled"
		d.Lines = []string{what, "Your payment will be refunded."}
		price = ""
	case "refunded":
		d.Headline = "Your payment was refunded"
		d.Lines = []string{what, "This booking was cancelled, and " + bn + " has sent your money back. If you do not see it, contact them directly."}
		price = ""
	case "expired":
		d.Headline = "Your booking expired"
		d.Lines = []string{what, "It was not confirmed or paid for in time. You can book again."}
		price = ""
	case "completed":
		d.Headline = "Thank you for visiting"
		d.Lines = []string{what, "Thank you for booking with " + bn + "."}
		price = ""
	case "no_show":
		d.Headline = "Your booking was missed"
		d.Lines = []string{what, "Contact " + bn + " if you would like to book again."}
		price = ""
	default:
		d.Headline = "Your booking " + d.Reference
		d.Lines = []string{what, bn + " will be in touch."}
	}
	if price != "" {
		d.Lines = append(d.Lines, price)
	}
}

// statusWords says where a submission is, in plain sentences.
func statusWords(d *statusData, o OrderState) {
	b := d.Business
	switch o.Kind {
	case "enquiry":
		switch o.Status {
		case "processing":
			d.Headline, d.Refresh = "Sending your question", true
		case "completed":
			d.Headline = "Your question was answered"
		case "declined", "cancelled", "expired":
			d.Headline = "Your question was closed"
			d.Lines = []string{"Contact " + b + " directly if you still need an answer."}
		default:
			d.Headline = "Your question was sent"
			d.Lines = []string{b + " has your question and will reply with a message or a call.", "Keep this page: it says when they have answered."}
		}
		return
	case "quote":
		// A quote request (fronts F7) until it is priced; once accepted it
		// is paid and done as an order is.
		switch o.Status {
		case "processing":
			d.Headline, d.Refresh = "Sending your request", true
			return
		case "received":
			if o.PriceTaken {
				// The price was taken; its payment is being prepared.
				d.Headline, d.Refresh = "You accepted the price", true
				d.Lines = []string{"This page will update in a moment."}
				return
			}
			d.Headline = "Your request was sent"
			d.Lines = []string{b + " will send you a price in a message, with a link to accept it here."}
			return
		case "declined", "cancelled", "expired":
			d.Headline = "Your request was closed"
			d.Lines = []string{"Contact " + b + " directly if you still want a price."}
			return
		}
	case "callback":
		switch o.Status {
		case "processing":
			d.Headline, d.Refresh = "Sending your request", true
		case "completed":
			d.Headline = b + " has called you back"
		case "declined", "cancelled", "expired":
			d.Headline = "Your call back request was closed"
			d.Lines = []string{"Contact " + b + " directly if you still need to talk."}
		default:
			d.Headline = "We'll call you back"
			d.Lines = []string{b + " has your request and will call you."}
		}
		return
	}
	total := ""
	if o.TotalKobo > 0 {
		total = storefront.FormatNaira(o.TotalKobo)
	}
	switch o.Status {
	case "processing":
		d.Headline, d.Refresh = "We have your order "+d.Reference, true
		d.Lines = []string{"This page will update in a moment."}
	case "awaiting_payment":
		// By transfer, what is left of it once part was paid (fronts F5).
		pay := total
		if o.AskedKobo > 0 {
			pay = storefront.FormatNaira(o.AskedKobo)
		}
		// A deposit is said as one, with what is left (shopping plan D4).
		// A class's first part is an instalment, the rest paid in parts
		// later (fronts F5), never a deposit.
		// A commitment (ecommerce §9.3): this part now, the rest at the door.
		commits := o.Payment == "on_delivery" && o.AskedKobo > 0 && o.AskedKobo < o.TotalKobo
		deposit := o.AskedKobo > 0 && o.PaidKobo == 0 && o.AskedKobo < o.DueKobo
		rest, word := "", " deposit"
		if deposit {
			rest = "The rest, " + storefront.FormatNaira(o.DueKobo-o.AskedKobo) + " of " + storefront.FormatNaira(o.DueKobo) + ", is paid when it is ready."
			if o.Kind == "class" {
				rest, word = "The rest, "+storefront.FormatNaira(o.DueKobo-o.AskedKobo)+" of "+storefront.FormatNaira(o.DueKobo)+", is paid in your later instalments.", ", the first instalment"
			}
			if commits {
				rest = "This confirms your order. You pay the rest, " + storefront.FormatNaira(o.TotalKobo-o.PaidKobo-o.AskedKobo) + " of " + storefront.FormatNaira(o.DueKobo) + ", when it is delivered."
			}
		}
		if o.Payment == "shares" {
			// Ordered together, each paying their share (people-chatting 5b
			// C2): no page for the whole of it here, so no one pays it twice.
			d.Headline = "Your order " + d.Reference + " is waiting for its shares"
			d.Lines = []string{"Each person pays their own share from the basket in Taskiem. " + b + " gets the order once every share is paid."}
		} else if u := payLink(o.PaymentURL); u != "" {
			d.Headline = "Pay for your " + kindWord(o.Kind) + " " + d.Reference
			// The card page charges what it was made for: the deposit, when
			// the order has one.
			d.PayURL, d.PayLabel = u, "Pay "+pay
			d.Lines = []string{d.heldLine(false), "You pay " + b + " through their payment provider. Never share a PIN or one-time code with anyone."}
			if deposit {
				d.PayLabel += word
				d.Lines = append(d.Lines, rest)
			}
		} else if d.transferOnly() {
			d.Headline = "Pay for your " + kindWord(o.Kind) + " " + d.Reference
			d.Lines = []string{d.heldLine(false), "Pay " + pay + " by bank transfer to the account number " + b + " gives you here."}
			if deposit {
				d.Lines[1] = "Pay " + pay + word + ", by bank transfer to the account number " + b + " gives you here."
				d.Lines = append(d.Lines, rest)
			}
		} else {
			d.Headline, d.Refresh = "We have your order "+d.Reference, true
			d.Lines = []string{"We are preparing your payment. This page will update in a moment."}
		}
		if commits && !slices.Contains(d.Lines, rest) {
			d.Lines = append(d.Lines, "This confirms your order. You pay the rest, "+storefront.FormatNaira(o.TotalKobo-o.PaidKobo-o.AskedKobo)+", when it is delivered.")
		}
	case "received", "paid":
		d.Headline = "Order received"
		d.Lines = []string{b + " will send you a message to confirm."}
		if o.Status == "paid" {
			d.Lines = append([]string{"Your payment has been received."}, d.Lines...)
		}
		if o.Waitlist {
			d.Headline = "You are on the waiting list"
			d.Lines = []string{"This class is full, so you do not have a place yet. " + b + " will send you a message if one is free for you."}
		}
	case "accepted":
		d.Headline = "Your order was accepted"
		d.Lines = []string{b + " is preparing it and will send you a message."}
		if o.Payment == "after_accept" {
			// Its way to pay is on its way (the page updates itself), or
			// the business could not send one: they tell the customer how.
			d.Refresh = true
			d.Lines = []string{b + " will send you a way to pay here, or contact you about paying. This page will update by itself."}
		}
	case "declined":
		d.Headline = "Your order was declined"
		d.Lines = []string{b + " could not take this order. Contact them directly if you have questions."}
	case "dispatched":
		d.Headline = "A rider has your order"
		d.Lines = []string{"You will get a message when it is on its way."}
	case "on_the_way":
		d.Headline = "Your order is on its way"
		d.Lines = []string{"The rider will be at your door soon."}
	case "arrived":
		d.Headline = "Your rider is at the door"
		d.Lines = []string{"Collect your order from the rider."}
		if o.Payment == "on_delivery" {
			d.Lines = []string{"Pay the rider's account number by transfer (it is in your message too), or pay in cash, then collect your order."}
		}
	case "completed":
		d.Headline = "Your order is complete"
		d.Lines = []string{"Thank you for ordering from " + b + "."}
	case "expired":
		d.Headline = "Your order expired"
		d.Lines = []string{"It was not paid for in time, so it was not sent to " + b + ". You can order again."}
		if o.Payment == "after_accept" {
			// Accepted, its way to pay let go unpaid.
			d.Lines = []string{b + " accepted it, but it was not paid for in time. You can order again, or contact " + b + "."}
		}
	case "cancelled":
		d.Headline = "Your order was cancelled"
		if o.Kind == "hire" || o.Kind == "space" {
			// A hire or a space is cancelled by its customer too (P6d):
			// said as theirs, with no blame.
			d.Headline = "Your " + heldWord(o.Kind) + " was cancelled"
		}
		d.Lines = []string{"Contact " + b + " directly if you have questions."}
	case "refund_due":
		d.Headline = "Your payment will be refunded"
		d.Lines = []string{b + " could not take this order, so your payment is being returned."}
		if o.Kind == "hire" || o.Kind == "space" {
			d.Lines = []string{"Your " + heldWord(o.Kind) + " was cancelled, so your payment is being returned."}
		}
	case "refunded":
		d.Headline = "Your payment was refunded"
		d.Lines = []string{b + " has sent your money back. If you do not see it, contact them directly."}
	case "no_show":
		d.Headline = "You were marked as not coming"
		d.Lines = []string{"Contact " + b + " directly if this is a mistake."}
	default:
		d.Headline = "Your order " + d.Reference
		d.Lines = []string{b + " will be in touch."}
	}
	if o.Ready && (o.Status == "accepted" || o.Status == "paid") {
		d.Headline, d.Refresh = "Your order is ready to collect", false
		d.Lines = []string{"Show this order's number, " + d.Reference + ", when you come for it."}
	}
	if total != "" && d.PayURL == "" && o.Status != "processing" && (o.Status != "awaiting_payment" || !d.transferOnly()) {
		d.Lines = append(d.Lines, "Total: "+total)
	}
}

// moneyWords says what is paid and what is due on an order paid in parts
// (fronts F5), and gives a later step's Pay button: nothing for an order
// paid in full, or not paid at all.
func moneyWords(d *statusData, o OrderState, step bool) {
	if o.PaidKobo > 0 && o.PaidKobo < o.DueKobo {
		d.Lines = append(d.Lines, "Paid "+storefront.FormatNaira(o.PaidKobo)+" of "+storefront.FormatNaira(o.DueKobo)+".")
	}
	if !step {
		return
	}
	asked := storefront.FormatNaira(o.AskedKobo)
	d.Lines = append(d.Lines, asked+" is due now.")
	if u := payLink(o.PaymentURL); u != "" && d.PayURL == "" {
		d.PayURL, d.PayLabel = u, "Pay the balance, "+asked
		if o.AskedKobo < o.DueKobo-o.PaidKobo {
			d.PayLabel = "Pay " + asked
		}
	}
}

// payLink is a payment URL fit for a link: https only. It is the
// provider's page, made by the workflow; the page never frames it.
func payLink(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return ""
	}
	return u.String()
}

package publicweb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The storefront's forms (docs/spec/storefronts.md 5.2, 6.3, 6.4 and 7.5):
// GET /a/{kind} shows one, POST /a/{kind} checks it, seals it for the inbox
// and sends the customer to their status page. They work without
// JavaScript; order.js only adds a live total.

// Limits on what a form takes.
const (
	maxFormBody   = 32 << 10
	maxName       = 80
	maxAddress    = 200
	maxArea       = 40
	maxLandmark   = 120
	maxOrderNote  = 500
	maxLineNote   = 80   // a line's note ("no pepper"; shopping plan P7)
	noteField     = "n." // + the line's key
	maxEnquiry    = 1000
	maxBestTime   = 60
	maxQuantity   = 20
	maxLines      = 50
	tokenField    = "token"
	quantityField = "q." // + the item's id
	// SubmissionLimiterSize bounds the addresses tracked for submission
	// limits.
	SubmissionLimiterSize = 50000
)

// phoneCountries are where a customer's phone may be: SMS reaches them.
var phoneCountries = []string{"234"}

// formID is the formguard form id of a storefront's form: a token for one
// form or storefront is refused by every other.
func formID(sf uuid.UUID, kind string) string { return "sf:" + sf.String() + "/" + kind }

// statusKey is the secret of a submission's status link. It is derived
// from the token's idempotency key under the form key, not drawn at
// random, so a repeat of the same submission (a double tap, a retry on a
// bad connection), which the database answers with the first reference,
// also gets the first status key, whose hash is the one stored. The idem
// is stored too, so the derivation is keyed: reading the inbox is not
// enough to make a status link.
func (s *Server) statusKey(idem [32]byte) string {
	m := hmac.New(sha256.New, s.FormKey)
	m.Write([]byte("storefront status key\x00"))
	m.Write(idem[:])
	return statusEncoding.EncodeToString(m.Sum(nil)[:18])
}

// statusEncoding is storefront.NewStatusKey's alphabet.
var statusEncoding = base32.NewEncoding("abcdefghijkmnpqrstuvwxyz23456789").WithPadding(base32.NoPadding)

// ipHashKey keys formguard.HashIP, apart from the token and status keys.
func (s *Server) ipHashKey() []byte {
	m := hmac.New(sha256.New, s.FormKey)
	m.Write([]byte("storefront client address"))
	return m.Sum(nil)
}

// formData is the form template's input.
type formData struct {
	// products are the page's products sold in sizes and colours, whose
	// picks become their sizes' lines (sizes.go).
	products []storefront.Item
	// pickError is why a product's pick was not taken into the bag (a
	// size sold out, or none of those values): kept so a submission is
	// refused with it rather than sent without the line.
	pickError string
	// basketOnly are the rows the form's basket names (nil: every row):
	// the only ones a submission may order, whatever the browser posts.
	basketOnly []string
	// joint are the fronts whose items the shop's order takes too
	// (shopping plan P6c); later says, of each closed now by its own
	// hours, when its items are made (F10), by its slug.
	joint []storefront.PublicFront
	later map[string]string
	// catalogue is the name of the table the home page's catalogue lists,
	// "" for none: a joint front of it offers the same rows (rowOf).
	catalogue string
	// notes is whether the form's own lines take a note, jointNotes the
	// joint fronts' (shopping plan P7), by slug.
	notes      bool
	jointNotes map[string]bool
	pageData
	Business string
	Kind     string
	// Hire is a hire's dates-and-quantity field (fronts F5).
	Hire     *hireView
	Label    string
	Action   string // where the form posts
	Home     string // the storefront page; empty when embedded
	Token    string
	Honeypot string
	// Src is the link's source word (?src=), sent back with the form.
	Src     string
	Error   string
	Purpose string // why the business gets the details
	form    string // the formguard form id

	Name, Phone, Email, Message, BestTime, Address, Fulfilment string

	Items        []formItem
	Pickup       bool
	Delivery     bool
	DeliveryNote string
	// Zones are the delivery areas to choose from, with fees; Zone the
	// one chosen (dispatch D1).
	Zones []zoneItem
	Zone  string
	// PickupPlaces are the pickup points to choose from, when there are
	// two or more (phase 7); PickupPlace the one chosen.
	PickupPlaces []pickupItem
	// PickupAt is the one place, shown and not chosen; with no address
	// when the business has said none.
	PickupAt    *pickupItem
	PickupPlace string
	// Area (no areas set), Landmark and Pin say where a delivery goes;
	// PayOnDelivery offers paying at the door, PayLater is it chosen
	// (dispatch D2, D4).
	Area, Landmark, Pin     string
	PayOnDelivery, PayLater bool
	// Questions are the action's own questions (fronts F1): its form's
	// fields but the basket and time, drawn as hosted forms' fields.
	Questions []*field
	// Step is where an order is in its two pages: "bag" (what is in it,
	// to change or confirm), "details" (who and where, with the bag as a
	// summary), or empty (one page, with the whole menu to choose from).
	// Nothing is kept between them: the bag travels in the address and
	// the form, so the page has no cookies and works without a script.
	Step     string
	Bag      []bagLine
	BagCount int
	Subtotal string
	// DepositPercent is the part of an order paid online when it takes a
	// deposit; Deposit and Balance are that part of the bag and the rest.
	DepositPercent   int
	Deposit, Balance string
	// MoreHref is where to add more to the bag, ChangeHref where the
	// bag is changed from the details page.
	MoreHref, ChangeHref string
	// PayNow is true when the order is paid as it is sent (the details
	// step's button says how much); Whats is the business's WhatsApp.
	PayNow bool
	Whats  string
	// PayFirst: the form is paid for once sent (its button says so, not
	// Send); Wait is a note that the form was sent a moment too soon.
	PayFirst bool
	Wait     string
	// Forms that sell (forms-that-sell §5): One is the product a form
	// sells, drawn at the top; Packages its packages field (pkgField as
	// published, which prices it); Notice the warning line above the
	// button.
	One      *oneView
	Packages *packagesView
	pkgField storefront.PackagesField
	// More on the form (ecommerce §9): the extra offered under the
	// packages, the code a buyer typed, and what paying on delivery pays
	// when ordering.
	Extra      *extraView
	Codes      bool
	Code       string
	Commitment string
	Notice     string
	// Embed and Origins: a frame on the business's verified websites,
	// which is told the page's height and, once sent, the action and the
	// reference (storefront:height, storefront:submitted).
	Embed   bool
	Origins string
	Ref     string
	// Forms left half-filled (forms-that-sell §6): the consent line under
	// the contact, and where and with what token the page sends a keep;
	// both only on an order form that follows up.
	Consent string
	Keep    *keepView
	// WAOptIn is the box a buyer ticks to have the follow-up on WhatsApp,
	// where its template is a marketing one (L4); "" offers none.
	WAOptIn string
}

type keepView struct {
	URL, Token string
	// WhatsApp: the form names WhatsApp, and its keeps say so.
	WhatsApp bool
}

type zoneItem struct {
	Name     string
	Fee      string // "₦1,500 delivery", or "free delivery"
	FeeKobo  int64
	Selected bool
}

type formItem struct {
	N  int
	ID string
	// Size is a line of a product's size or colour, shown once it is in
	// the bag; Choose is, on a product sold in sizes and colours, its own
	// page, where they are picked.
	Size   bool
	Choose string
	// Key names the line's fields: the item's id for its first line in a
	// bag, <id>~2 to ~9 for the same item with other choices.
	Key       string
	Name      string
	Price     string
	PriceKobo int64
	Qty       int
	Max       int // the most one order may take: maxQuantity, or the stock left
	Orderable bool
	SoldOut   bool
	// SoldOutToday: sold out for today alone (back tomorrow).
	SoldOutToday bool
	// Small is the item's thumbnail, for the bag.
	Small string
	// Options are a Food dish's groups, a choice each (fronts F3), or in a
	// group of any several or none (shopping plan P7).
	Options []formOption
	// NoteOK is whether the line takes the buyer's note, Note the note
	// (shopping plan P7).
	NoteOK bool
	Note   string
	// More are the bag's other lines of this item, each with its own
	// choices (Key <id>~2 and on).
	More []formItem
}

// maxVariants is how many lines one item may have in a bag, each with
// different choices.
const maxVariants = 9

// lineKey is the key of an item's k-th line in a bag (k from 1).
func lineKey(id string, k int) string {
	if k <= 1 {
		return id
	}
	return id + "~" + strconv.Itoa(k)
}

// formOption is one group of a dish's choices as the form asks it: one,
// or with Any up to Most of them, or none (shopping plan P7).
type formOption struct {
	Input, Name string
	Choices     []formChoice
	Any         bool
	Most        int
}

// Pick says what a group of any asks: "Choose up to 2", "Choose any".
func (o formOption) Pick() string {
	if o.Most > 0 && o.Most < len(o.Choices) {
		return "Choose up to " + strconv.Itoa(o.Most)
	}
	return "Choose any"
}

// pickedValues are a group's choices sent: each field of its name, each
// split at commas (a group of any carries "0,2" as one field).
func pickedValues(v url.Values, input string) []string {
	var out []string
	for _, raw := range v[input] {
		for _, x := range strings.Split(raw, ",") {
			if x = strings.TrimSpace(x); x != "" {
				out = append(out, x)
			}
		}
	}
	return out
}

type formChoice struct {
	Value, Label string
	// Name is the choice on its own, PriceKobo what it adds.
	Name      string
	PriceKobo int64
	Selected  bool
	// Plus is what the choice adds, "+₦500" ("" for nothing), for its chip.
	Plus string
}

// optionInput is the name of a dish's choice in one of its groups.
func optionInput(id string, group int) string { return fmt.Sprintf("o.%s.%d", id, group) }

// formOptions are an item's groups for the form, under the line's key,
// the first choice of each taken.
func formOptions(it storefront.Item, key string) []formOption {
	var out []formOption
	for gi, g := range it.Options {
		o := formOption{Input: optionInput(key, gi), Name: g.Name, Any: g.Any}
		if g.Any {
			o.Most = g.Limit()
		}
		for ci, c := range g.Choices {
			label := c.Name
			if c.PriceKobo > 0 {
				label += " (+" + storefront.FormatNaira(c.PriceKobo) + ")"
			}
			plus := ""
			if c.PriceKobo > 0 {
				plus = "+" + storefront.FormatNaira(c.PriceKobo)
			}
			o.Choices = append(o.Choices, formChoice{Value: strconv.Itoa(ci), Label: label, Name: c.Name, PriceKobo: c.PriceKobo, Selected: ci == 0 && !g.Any, Plus: plus})
		}
		out = append(out, o)
	}
	return out
}

// closedData is the page a form answers with when it takes nothing.
type closedData struct {
	pageData
	Business string
	Message  string
	Home     string
}

var purposes = map[string]string{"order": "handle your order", "enquiry": "answer your question", "callback": "call you back", "booking": "handle your booking",
	"hire": "handle your hire", "space": "handle your booking", "tickets": "send your tickets", "class": "handle your enrolment", "quote": "send you a price"}

func findAction(list []storefront.PublicAction, ref string) (storefront.PublicAction, bool) {
	for _, a := range list {
		if a.Ref() == ref {
			return a, true
		}
	}
	return storefront.PublicAction{}, false
}

// orderable reports whether an item can be put in a basket: available,
// priced and not sold out. A product with sizes and colours is not, until
// the page lets a customer pick one (phase 4 of the variants plan): an
// order on the product itself would take stock from a row that keeps none.
func orderable(it storefront.Item) bool {
	return it.Available && it.PriceKobo != nil && it.ID != "" && !it.SoldOut() && it.Variants == 0
}

// most is how many of an item one order may take.
func most(it storefront.Item) int {
	if it.Stock != nil && *it.Stock < maxQuantity {
		return int(*it.Stock)
	}
	return maxQuantity
}

// serveForm serves an action's form: one of the home page's at /a/<ref>,
// or one of a front's at /<front>/a/<ref> (fronts F3).
func (s *Server) serveForm(w http.ResponseWriter, r *http.Request, site Site, ref string, embed bool) {
	s.serveFrontForm(w, r, site, "", ref, embed)
}

func (s *Server) serveFrontForm(w http.ResponseWriter, r *http.Request, site Site, frontSlug, ref string, embed bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, HEAD, POST")
		s.page(w, r, http.StatusMethodNotAllowed, "notfound", pageData{Title: "Page not found"})
		return
	}
	p, ok, err := s.storefrontPage(r.Context(), site)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: storefront", "storefront", site.ID, "err", err)
		}
		s.page(w, r, http.StatusServiceUnavailable, "unavailable", pageData{Title: "Try again shortly"})
		return
	}
	actions, base := p.Model.Home().Actions, ""
	notes := p.Model.Home().Notes
	var cal *storefront.Calendar
	if frontSlug != "" {
		f, found := frontOf(p, frontSlug)
		if !found {
			s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
			return
		}
		// A front's basket draws on its own list.
		actions, base = f.Actions, "/"+f.Slug
		notes = f.Notes
		cal = f.ListCalendar()
		p.Items = p.Lists[f.ListTable()]
		p.Model.HasServices = false
	}
	act, enabled := findAction(actions, ref)
	kind := act.Kind
	if !ok || !enabled || (kind == "booking" && !p.Model.HasServices) || (kind == "space" && cal == nil) {
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
		return
	}
	// One order across the shop and its Food and Shop fronts (shopping
	// plan P6c): a front's bag is the shop's, and the shop's order form
	// offers the fronts' items too.
	var joint []storefront.PublicFront
	if kind == "order" && frontSlug != "" && !embed && r.Method != http.MethodPost {
		if _, isJoint := jointFront(p, frontSlug); isJoint {
			to := homeOrder
			if q := jointQuery(frontSlug, r.URL.Query()).Encode(); q != "" {
				to += "?" + q
			}
			http.Redirect(w, r, to, http.StatusSeeOther)
			return
		}
	}
	if kind == "order" && frontSlug == "" {
		joint = jointFronts(p)
		p.Items = withJoint(p, joint)
	}
	f := formView(p, act, site, embed, base, s.now())
	f.joint = joint
	f.catalogue = catalogueTable(p.Model)
	// Which lines take the buyer's note (shopping plan P7): the form's own
	// list's, and each joint front's by its own setting.
	f.notes = notes
	for _, fr := range joint {
		if f.jointNotes == nil {
			f.jointNotes = map[string]bool{}
		}
		f.jointNotes[fr.Slug] = fr.Notes
	}
	f.allowNotes()
	for _, fr := range joint {
		if fr.Hours == nil {
			continue
		}
		if w := laterWords(*fr.Hours, s.now()); w != "" {
			if f.later == nil {
				f.later = map[string]string{}
			}
			f.later[fr.Slug] = fr.Name + ": w" + strings.TrimPrefix(w, "W")
		}
	}
	s.withPickups(r.Context(), &f, site)
	switch act.Kind {
	case "hire":
		f.Hire = hireField(p.Items, s.now(), act.DepositPercent)
		if act.ID != nil && s.Taken != nil {
			f.Hire.action, f.Hire.Free = *act.ID, f.Action
		}
		// What is free for the dates being chosen (shopping plan F8),
		// asked by the form's script.
		if r.Method == http.MethodGet && r.URL.Query().Get("free") == "1" {
			s.serveFree(w, r, f.Hire)
			return
		}
	case "space":
		f.Hire = spaceField(p.Items, *cal, s.now(), act.DepositPercent)
	case "tickets", "class":
		f.Hire = countField(p.Items, act, s.now(), s.taken(r.Context(), act, alwaysFrom, alwaysUntil), f.Action)
		// Free events and classes are not paid for: the button says Send.
		free := true
		for _, it := range p.Items {
			if it.PriceKobo != nil && *it.PriceKobo > 0 {
				free = false
			}
		}
		f.PayFirst = f.PayFirst && !free
	}
	f.Look = s.lookFor(r.Context(), site.Tenant, f.Business)
	refuse := http.StatusOK
	if r.Method == http.MethodPost {
		refuse = http.StatusConflict
	}
	switch {
	case p.Status == "closed":
		msg := p.Model.Card.Name + " is closed right now."
		if p.ClosedMessage != "" {
			msg += " " + p.ClosedMessage
		}
		s.renderPrivate(w, r, refuse, "formclosed.html", closedData{pageData: pageData{Title: "Closed", Lang: f.Lang, Look: f.Look}, Business: f.Business, Message: msg, Home: f.Home})
		return
	case p.OrdersPaused && (kind == "order" || kind == "booking"), p.Unpaid:
		// The plan's month, or the unverified daily limit
		// (docs/moderation.md); or, for every form, a plan unpaid too long.
		what := map[string]string{"order": "orders", "enquiry": "messages", "callback": "messages", "quote": "requests"}[kind]
		if what == "" {
			what = "bookings"
		}
		s.renderPrivate(w, r, refuse, "formclosed.html", closedData{pageData: pageData{Title: "Paused", Lang: f.Lang, Look: f.Look}, Business: f.Business,
			Message: f.Business + " is not taking " + what + " online right now. Please contact them directly.", Home: f.Home})
		return
	case !s.formsOpen() || (kind == "booking" && !s.bookingsOpen()):
		// Without TASKIEM_PUBLIC_KEY; the server warns once, at start.
		what := "Orders"
		if kind == "booking" {
			what = "Bookings"
		}
		s.renderPrivate(w, r, http.StatusServiceUnavailable, "formclosed.html", closedData{pageData: pageData{Title: "Not open yet", Lang: f.Lang, Look: f.Look}, Business: f.Business,
			Message: what + " are not open yet. Please try again later, or contact " + f.Business + " directly.", Home: f.Home})
		return
	case kind == "booking":
		s.serveBooking(w, r, site, p, act, embed)
		return
	}
	if embed {
		// A frame is told where it may post its height and its reference.
		origins, err := s.embedOrigins(r.Context(), site.Tenant)
		if err == nil {
			f.Embed, f.Origins = true, strings.Join(origins, " ")
		}
	}
	follows := act.ID != nil && p.Followups[*act.ID] && act.Kind == "order" && s.FormKeys != nil && s.Keeps != nil
	if follows {
		var named bool
		f.Consent, f.WAOptIn, named = s.followupWords(p, f.Lang)
		s.keepFor(&f, named)
	}
	if r.Method != http.MethodPost {
		f.stepFor(r.URL.Query())
		if embed && f.Step != "" {
			f.fromShop(strings.TrimSuffix(strings.TrimSuffix(f.Action, "/a/"+act.Ref()), "/"))
		}
		f.Packages.choose(r.URL.Query())
		// Opened from an item's page or card (fronts F4): that item chosen,
		// one of it; a full class's, its waiting list.
		if item := r.URL.Query().Get(oneItemQuery); item != "" && f.Hire != nil {
			if r.URL.Query().Get("waitlist") == "1" && act.WaitingList && f.Hire.waitFor(item) {
				f.PayFirst = false
			}
			for i := range f.Hire.Items {
				x := &f.Hire.Items[i]
				x.Selected = x.ID == item
				if x.Selected && !x.Full && x.Max > 0 {
					x.Qty = 1
				}
			}
		}
		// A hire's dates, kept in the link: what is free for them.
		if f.Hire != nil && act.Kind == "hire" {
			f.Hire.From, f.Hire.To = r.URL.Query().Get("from"), r.URL.Query().Get("to")
		}
		if z := r.URL.Query().Get("zone"); z != "" {
			for i := range f.Zones {
				f.Zones[i].Selected = f.Zones[i].Name == z
			}
		}

		f.Src = storefront.CleanSource(r.URL.Query().Get("src"))
		if visitStep(r, f.Action) {
			s.countVisit(r, site, act, f.Src)
		}
		// A follow-up's link brings its whole basket back (restoreURL).
		if q := r.URL.Query(); f.Kind == "order" && f.Step == "" && f.One == nil && hasLines(q) {
			f.keepBasket(q)
		}
		if item := r.URL.Query().Get(oneItemQuery); item != "" && f.One == nil {
			for i := range f.Items {
				if f.Items[i].ID == item && f.Items[i].Orderable {
					f.Items[i].Qty = 1
					break
				}
			}
		}
		s.showForm(w, r, http.StatusOK, f, "")
		return
	}
	s.submitForm(w, r, site, p, act, f, embed)
}

// hasLines reports whether an address names items and how many of each.
func hasLines(q url.Values) bool {
	for k := range q {
		if strings.HasPrefix(k, quantityField) {
			return true
		}
	}
	return false
}

func (s *Server) formsOpen() bool {
	return s.guard != nil && len(s.InboxKey) == 32 && s.Submit != nil
}

// ways sets how an order or a hire is had: pickup, delivery to the
// business's areas with their fees, or both to choose from.
func (f *formData) ways(act storefront.PublicAction) {
	f.Pickup, f.Delivery, f.DeliveryNote = act.Pickup, act.Delivery, act.DeliveryNote
	if act.Delivery {
		for _, z := range act.Zones {
			fee := "free delivery"
			if z.FeeKobo > 0 {
				fee = storefront.FormatNaira(z.FeeKobo) + " delivery"
			}
			f.Zones = append(f.Zones, zoneItem{Name: z.Name, Fee: fee, FeeKobo: z.FeeKobo})
		}
	}
	switch {
	case f.Pickup && !f.Delivery:
		f.Fulfilment = "pickup"
	case f.Delivery && !f.Pickup:
		f.Fulfilment = "delivery"
	}
}

// laterWords say a Food front is closed now and when its orders are made;
// "" while it is open, or its hours are not set.
func laterWords(h storefront.Hours, now time.Time) string {
	open, known := h.OpenNow(now)
	if !known || open {
		return ""
	}
	if at, ok := h.NextOpen(now); ok {
		return "We are closed now. Orders sent now are made when we open, " + storefront.OpensWords(at, now) + "."
	}
	return "We are closed now. Orders sent now are made when we open."
}

func formView(p StorefrontPage, act storefront.PublicAction, site Site, embed bool, base string, now time.Time) formData {
	c := p.Model.Card
	f := formData{pageData: pageData{Title: act.Label, Lang: c.Language}, Business: c.Name, Kind: act.Kind, Label: act.Label,
		Action: base + "/a/" + act.Ref(), Home: "/", Honeypot: formguard.HoneypotField, Purpose: purposes[act.Kind], Ref: act.Ref(),
		form: formID(site.ID, strings.TrimPrefix(base+"/"+act.Ref(), "/"))}
	if base != "" {
		f.Home = base
	}
	if f.Lang == "" {
		f.Lang = "en"
	}
	if embed {
		f.Action, f.Home = "/embed"+base+"/a/"+act.Ref(), ""
	}
	// The page is drawn from the action's form (fronts F1): the basket
	// where it has one, then its questions.
	f.PayFirst = act.Payment == "at_order" && act.Kind != "order"
	form := storefront.EffectiveForm(act.Form, act.Kind)
	f.Questions = questions(form)
	if act.Kind == "hire" {
		f.ways(act)
	}
	if act.Kind == "order" {
		f.ways(act)
		f.PayOnDelivery = act.Delivery && act.PayOnDelivery && act.Payment != "none"
		f.PayNow, f.Whats = act.Payment == "at_order", p.Model.WhatsLink
		if !embed {
			f.BagHref = f.Action
		}
		if act.Payment != "none" && act.DepositPercent > 0 && act.DepositPercent < 100 {
			f.DepositPercent = act.DepositPercent
		}
		if storefront.HasWidget(form, "packages") {
			f.Packages, f.pkgField = packagesFieldView(form, storefront.WithSizes(p.Items))
		}
		if f.Packages != nil {
			f.Extra = extraOfferView(act.Extra, p.Items)
		}
		f.Codes = act.Codes
		if act.PayOnDelivery && act.CommitmentKobo >= storefront.MinDepositKobo {
			f.Commitment = storefront.FormatNaira(act.CommitmentKobo)
		}
		// One product, pre-chosen at the top (§5.3), with Secure checkout
		// where it is paid through the payment page.
		if one := storefront.OneItem(form); one != "" {
			if it, ok := findItem(p.Items, one); ok {
				f.One = oneItemView(it, act.Checkout)
			}
		}
		f.Notice = storefront.NoticeFor(storefront.ActionOptions{Notice: act.Notice}, f.One != nil)
		// A Food front closed now by its own hours takes orders to make
		// when it opens (shopping plan F10), and says so.
		if fr, ok := frontOf(p, strings.TrimPrefix(base, "/")); ok && base != "" && fr.Hours != nil {
			if later := laterWords(*fr.Hours, now); later != "" {
				f.Notice = strings.TrimSpace(later + " " + f.Notice)
			}
		}
		if storefront.HasWidget(form, "basket") {
			f.basketOnly = storefront.BasketItems(form)
			f.Items = onlyItems(basketItems(storefront.WithSizes(p.Items)), f.basketOnly)
			for _, it := range p.Items {
				if len(it.Sizes) > 0 && storefront.OnForm(it, f.basketOnly) {
					f.products = append(f.products, it)
				}
			}
			for i := range f.Items {
				if f.Items[i].Choose != "" {
					f.Items[i].Choose = base + "/i/" + f.Items[i].ID
				}
			}
		}
	}
	return f
}

// showForm renders a form with a token: a fresh one unless token is given
// (a refused submission keeps a token that verified, so sending it again
// stays one submission).
func (s *Server) showForm(w http.ResponseWriter, r *http.Request, status int, f formData, token string) {
	if token == "" {
		t, err := s.guard.Issue(f.form, s.now(), 0)
		if err != nil {
			s.Logger.Error("public host: form token", "err", err)
			s.page(w, r, http.StatusInternalServerError, "unavailable", pageData{Title: "Try again shortly"})
			return
		}
		token = string(t)
	}
	f.Token = token
	if f.Hire != nil {
		s.hireFree(r.Context(), f.Hire)
	}
	if f.Keep != nil {
		// The page's keep token is its submit token's twin (§6.1).
		k, err := s.guard.Twin(formguard.Token(token), f.form+keepSuffix)
		if err != nil {
			f.Keep = nil
		} else {
			f.Keep.Token = string(k)
		}
	}
	if r.Method == http.MethodPost {
		f.detailsAgain()
	}
	f.laterNotice()
	s.renderPrivate(w, r, status, "form.html", f)
}

func (s *Server) submitForm(w http.ResponseWriter, r *http.Request, site Site, p StorefrontPage, act storefront.PublicAction, f formData, embed bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBody)
	if err := r.ParseForm(); err != nil {
		f.Error = "This form could not be read. Please check your details and send again."
		s.showForm(w, r, http.StatusBadRequest, f, "")
		return
	}
	v := r.PostForm
	f.keep(v)
	f.Src = storefront.CleanSource(v.Get("src"))
	ip := formguard.HashIP(s.ipHashKey(), s.ClientIP(r), s.now())
	if !s.Submissions.Allow(hex.EncodeToString(ip[:])) {
		w.Header().Set("Retry-After", "60")
		f.Error = "Too many forms have been sent from this connection. Please wait a few minutes and send again."
		s.showForm(w, r, http.StatusTooManyRequests, f, v.Get(tokenField))
		return
	}
	if formguard.HoneypotTripped(v) {
		f.Error = "This form could not be sent. Please check your details and send again."
		s.showForm(w, r, http.StatusBadRequest, f, "")
		return
	}
	claims, err := s.guard.Verify(v.Get(tokenField), f.form, s.now())
	switch {
	case errors.Is(err, formguard.ErrTooFast):
		// A fast typist must not lose an order: the same token works in a
		// moment. Nothing is wrong with what they typed, so it is said as
		// a note, not an error (shopping plan C8).
		f.Wait = "Just a moment, then send again."
		s.showForm(w, r, http.StatusUnprocessableEntity, f, v.Get(tokenField))
		return
	case errors.Is(err, formguard.ErrExpired):
		f.Error = "This page was open for a long time. Please check your details and send again."
		s.showForm(w, r, http.StatusUnprocessableEntity, f, "")
		return
	case err != nil:
		f.Error = "This form could not be sent. Please check your details and send again."
		s.showForm(w, r, http.StatusBadRequest, f, "")
		return
	}
	sub, msg := f.check(v, storefront.WithSizes(p.Items))
	splitJoint(sub.Basket, f.joint)
	switch {
	case msg != "":
	case act.Kind == "hire":
		msg = checkHire(v, p.Items, act, s.now(), &sub)
	case act.Kind == "space" && f.Hire != nil:
		msg = checkSpace(v, p.Items, act, f.Hire.cal, s.now(), &sub)
	case act.Kind == "tickets" || act.Kind == "class":
		msg = checkCount(v, p.Items, act, s.now(), &sub)
		// A waiting list is for a class that is full, as the counts say
		// (keep took it only then): one with places left is booked.
		if msg == "" && sub.Waitlist && (f.Hire == nil || !f.Hire.Waitlist) {
			msg = "That class still has places. Book a place instead of joining its waiting list."
		}
	}
	if msg != "" {
		f.Error = msg
		s.showForm(w, r, http.StatusUnprocessableEntity, f, v.Get(tokenField))
		return
	}
	// The buyer's code comes off before anything is asked for the order.
	if msg, err := s.useCode(r.Context(), site.ID, &f, &sub); err != nil {
		s.Logger.Error("public: a discount code could not be checked", "err", err)
		f.Error = "Your code could not be checked just now. Please send again."
		s.showForm(w, r, http.StatusServiceUnavailable, f, v.Get(tokenField))
		return
	} else if msg != "" {
		f.Error = msg
		s.showForm(w, r, http.StatusUnprocessableEntity, f, v.Get(tokenField))
		return
	}
	idem := claims.IdempotencyKey()
	sub.StatusKey = s.statusKey(idem)
	if sub.Payment != "on_delivery" {
		sub.Payment = act.Payment
	}
	// An order that takes a deposit pays that part online, the rest being
	// the order's balance (paid in parts, fronts F5).
	// One under a naira is not taken: the order is paid in full.
	if act.Kind == "order" && sub.Payment != "on_delivery" && sub.Payment != "none" {
		sub.DepositKobo = storefront.ActionOptions{DepositPercent: act.DepositPercent}.OrderDeposit(sub.TotalKobo)
	}
	sub.Source = f.Src
	sub.Channel = "direct"
	if embed {
		sub.Channel = "embed"
	}
	sub.Submitted = s.now().UTC()
	record := s.record
	// A name on a full class's waiting list holds no place, so it is
	// sent as a plain submission.
	if (act.Kind == "hire" || act.Kind == "space" || act.Kind == "tickets" || act.Kind == "class") && !sub.Waitlist {
		record = s.recordHire
	}
	ref, ok, err := record(r.Context(), site.ID, p.Model.Slug, act, idem, sub)
	if errors.Is(err, ErrNotFree) {
		// The whole order is refused, nothing taken; the line that is
		// short is named (shopping plan P6b).
		f.Error = "Not that many are free for those days. Choose other days, or fewer."
		switch act.Kind {
		case "space":
			f.Error = "That space is booked for some of that time. Choose another time."
		case "tickets":
			f.Error = "Not that many tickets are left. Choose fewer, or another event."
		case "class":
			f.Error = "Not that many places are left in that class. Choose fewer, or another class."
		}
		var nf NotFree
		if errors.As(err, &nf) && act.Kind != "space" {
			f.Error = notFreeMsg(nf, p.Items, act.Kind)
		}
		// A class of its own that is full (none free, not merely fewer
		// than asked): its waiting list, sent again.
		if act.Kind == "class" && act.WaitingList && f.Hire != nil && sub.Hire != nil && len(sub.Hire.Claims()) == 1 &&
			errors.As(err, &nf) && nf.Free == 0 {
			f.Error = "That class is full. You can join its waiting list, and we will tell you when a place is free."
			f.Hire.Waitlist, f.PayFirst = true, false
		}
		s.showForm(w, r, http.StatusConflict, f, v.Get(tokenField))
		return
	}
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: submit", "storefront", site.ID, "kind", act.Kind, "err", err)
		}
		f.Error = "Something went wrong on our side. Please send again."
		s.showForm(w, r, http.StatusServiceUnavailable, f, v.Get(tokenField))
		return
	}
	if !ok {
		// Closed or the form turned off since the page was cached.
		s.renderPrivate(w, r, http.StatusConflict, "formclosed.html", closedData{pageData: pageData{Title: "Closed", Lang: f.Lang, Look: f.Look}, Business: f.Business,
			Message: f.Business + " is not taking this form right now.", Home: f.Home})
		return
	}
	prefix, sent := "", ""
	if embed {
		// The frame's status page tells the website once which action
		// was sent, and the reference.
		prefix, sent = "/embed", "&sent="+url.QueryEscape(act.Ref())
	}
	http.Redirect(w, r, prefix+"/o/"+url.PathEscape(ref)+"?k="+url.QueryEscape(sub.StatusKey)+sent, http.StatusSeeOther)
}

// record seals a submission and records it, with a new reference if the
// one drawn is taken. A repeat of idem answers with its first reference.
func (s *Server) record(ctx context.Context, sf uuid.UUID, slug string, act storefront.PublicAction, idem [32]byte, sub storefront.Submission) (string, bool, error) {
	hash := storefront.StatusHash(sub.StatusKey)
	for range 3 {
		ref := storefront.NewReference(slug)
		payload, err := storefront.SealSubmission(s.InboxKey, sf, ref, sub)
		if err != nil {
			return "", false, err
		}
		got, ok, err := s.Submit(ctx, sf, act.ID, act.Kind, ref, idem[:], hash, payload)
		if errors.Is(err, ErrReferenceTaken) {
			continue
		}
		return got, ok, err
	}
	return "", false, ErrReferenceTaken
}

// keep copies what was sent back into the form, so a refusal loses
// nothing the customer typed.
func (f *formData) keep(v url.Values) {
	// A full class's waiting list sent and shown again: still that list,
	// that class alone, nothing paid (shopping plan F8).
	if f.Hire != nil && v.Get("waitlist") == "1" {
		for _, x := range f.Hire.Items {
			if x.Full && x.Waitlist != "" && (strings.TrimSpace(v.Get(hireQty+x.ID)) != "" || v.Get("hire_item") == x.ID) {
				if f.Hire.waitFor(x.ID) {
					f.PayFirst = false
				}
				break
			}
		}
	}
	if f.Hire != nil {
		f.Hire.keep(v)
		f.Hire.keepCount(v)
	}
	f.Name, f.Phone, f.Email = v.Get("name"), v.Get("phone"), v.Get("email")
	f.Message, f.BestTime, f.Address = v.Get("message"), v.Get("best_time"), v.Get("address")
	if fl := v.Get("fulfilment"); f.Pickup && f.Delivery && (fl == "pickup" || fl == "delivery") {
		f.Fulfilment = fl
	}
	f.chooseZone(v.Get("zone"))
	f.choosePickup(v.Get("pickup_place"))
	f.Area, f.Landmark, f.Pin = v.Get("area"), v.Get("landmark"), v.Get("pin")
	f.PayLater = f.PayOnDelivery && v.Get("pay") == "on_delivery"
	for _, q := range f.Questions {
		q.show(v)
	}
	f.Packages.choose(v)
	if f.Extra != nil {
		f.Extra.Checked = !f.Extra.Short && v.Get(extraField) == "1"
	}
	if f.Codes {
		f.Code = strings.TrimSpace(v.Get(codeField))
	}
	f.keepBasket(v)
}

// keepBasket takes the quantities and the choices a form (or an address)
// names: an item's first line under its id, its others under <id>~k.
// A product's pick becomes its size's line first, once: what it could
// not take is kept in pickError for check.
func (f *formData) keepBasket(v url.Values) {
	if msg := f.takeSizePicks(v); msg != "" {
		f.pickError = msg
		if f.Error == "" {
			f.Error = msg
		}
	}
	for i := range f.Items {
		it := &f.Items[i]
		base := *it
		base.Qty, base.More = 0, nil
		it.More = nil
		f.keepLine(it, v)
		for k := 2; k <= maxVariants; k++ {
			key := lineKey(it.ID, k)
			if v.Get(quantityField+key) == "" {
				continue
			}
			x := base
			x.Key = key
			x.Options = make([]formOption, len(base.Options))
			for gi, o := range base.Options {
				x.Options[gi] = formOption{Input: optionInput(key, gi), Name: o.Name, Choices: append([]formChoice(nil), o.Choices...), Any: o.Any, Most: o.Most}
				for c := range x.Options[gi].Choices {
					x.Options[gi].Choices[c].Selected = c == 0 && !o.Any
				}
			}
			if f.keepLine(&x, v) {
				it.More = append(it.More, x)
			}
		}
	}
}

// keepLine takes one line's quantity and choices; false when it has none.
// A choice the item no longer offers takes the line out, saying so,
// rather than putting another choice in its place. More than one order
// may take is brought down to the most, saying so, rather than the line
// left out.
func (f *formData) keepLine(x *formItem, v url.Values) bool {
	n, err := strconv.Atoi(strings.TrimSpace(v.Get(quantityField + x.Key)))
	if err != nil || n <= 0 || x.Max <= 0 || !x.Orderable {
		return false
	}
	if n > x.Max {
		if f.Error == "" {
			f.Error = tooMany(x.Max, x.Name)
		}
		n = x.Max
	}
	for _, o := range x.Options {
		picked := pickedValues(v, o.Input)
		if len(picked) == 0 {
			continue
		}
		if !o.Any {
			picked = picked[:1]
		}
		on := map[string]bool{}
		for _, p := range picked {
			found := false
			for c := range o.Choices {
				if o.Choices[c].Value == p {
					found = true
				}
			}
			if !found {
				f.Error = "The choices for " + x.Name + " have changed. Please choose again."
				return false
			}
			on[p] = true
		}
		for c := range o.Choices {
			o.Choices[c].Selected = on[o.Choices[c].Value]
		}
	}
	if x.NoteOK {
		raw := v.Get(noteField + x.Key)
		if note, bad := text(raw, maxLineNote, false); !bad {
			x.Note = note
		} else {
			// A note too long or with hidden characters (an edited link)
			// stays in its box, cleaned, with what to fix: sent as it is,
			// it is refused again (basket).
			x.Note = shownNote(raw)
			if f.Error == "" {
				f.Error = noteProblem(raw, x.Name)
			}
		}
		// A card number, BVN or NIN is never kept, shown again or put in
		// the page's links: cleared, as the form's other fields are.
		if sensitive(x.Note) {
			x.Note = ""
			if f.Error == "" || !strings.HasPrefix(f.Error, "Please do not put") {
				f.Error = "Please do not put card numbers, BVNs or NINs in this form. " + f.Business + " will never ask for them here."
			}
		}
	}
	x.Qty = n
	return true
}

// fulfilment reads how an order or a hire is had: pickup (from which
// place) or delivery (to which area, with its fee added to the total, and
// where); msg says what to fix.
func (f *formData) fulfilment(v url.Values, sub *storefront.Submission) string {
	c := &sub.Customer
	var bad bool
	switch {
	case f.Pickup && f.Delivery:
		sub.Fulfilment = v.Get("fulfilment")
		if sub.Fulfilment != "pickup" && sub.Fulfilment != "delivery" {
			return "Please choose pickup or delivery."
		}
	default:
		sub.Fulfilment = f.Fulfilment
	}
	if sub.Fulfilment == "pickup" && len(f.PickupPlaces) > 0 {
		if !f.choosePickup(v.Get("pickup_place")) {
			return "Please choose where you will pick it up."
		}
		sub.PickupPlace = f.PickupPlace
	}
	if sub.Fulfilment == "delivery" {
		if len(f.Zones) > 0 {
			z, ok := f.chooseZone(v.Get("zone"))
			if !ok {
				return "Please choose the area you want it delivered to."
			}
			sub.Zone, sub.DeliveryKobo = z.Name, z.FeeKobo
			sub.TotalKobo += z.FeeKobo
		}
		if c.Address, bad = text(v.Get("address"), maxAddress, true); bad || c.Address == "" {
			f.Address = ""
			return "Please enter the delivery address (up to 200 characters)."
		}
		if len(f.Zones) == 0 {
			if sub.Zone, bad = text(v.Get("area"), maxArea, false); bad {
				f.Area = ""
				return "Please keep the area to 40 characters."
			}
		}
		if c.Landmark, bad = text(v.Get("landmark"), maxLandmark, false); bad {
			f.Landmark = ""
			return "Please keep the landmark to 120 characters."
		}
		if c.Pin, bad = mapsPin(v.Get("pin")); bad {
			f.Pin = ""
			return "Please paste a link from your maps app, or leave the map pin empty."
		}
		if f.PayOnDelivery && v.Get("pay") == "on_delivery" {
			sub.Payment = "on_delivery"
		}
	}
	return ""
}

// check validates a submission and builds it, pricing the basket from the
// catalogue copy. On a refusal msg says why in plain words and the field
// at fault is cleared from the form.
func (f *formData) check(v url.Values, items []storefront.Item) (sub storefront.Submission, msg string) {
	sub.Kind = f.Kind
	c := &sub.Customer
	var bad bool
	if c.Name, bad = text(v.Get("name"), maxName, false); bad || c.Name == "" {
		f.Name = ""
		return sub, "Please enter your name (up to 80 characters)."
	}
	phone, err := sender.NormalisePhone(v.Get("phone"), phoneCountries)
	if err != nil {
		f.Phone = ""
		return sub, "Please enter a Nigerian mobile number, like 0803 123 4567."
	}
	c.Phone = phone
	if e := strings.TrimSpace(v.Get("email")); e != "" {
		if c.Email, err = sender.NormaliseEmail(e); err != nil {
			f.Email = ""
			return sub, "Please check your email address, or leave it empty."
		}
	}
	switch f.Kind {
	case "order":
		if c.Message, bad = text(v.Get("message"), maxOrderNote, true); bad {
			f.Message = ""
			return sub, "Please keep your message to 500 characters."
		}
		// keep took the picks into the bag; one it could not take
		// refuses the order, never leaves the line out unsaid.
		if f.pickError != "" {
			return sub, f.pickError
		}
		if f.Packages != nil {
			if msg := f.packageLines(v, items, &sub); msg != "" {
				return sub, msg
			}
			if msg := f.extraLine(v, items, &sub); msg != "" {
				return sub, msg
			}
		} else if msg := f.basket(v, items, &sub); msg != "" {
			return sub, msg
		}
		if msg := f.fulfilment(v, &sub); msg != "" {
			return sub, msg
		}
	case "hire":
		// A hire is picked up or delivered, as an order is (shopping plan
		// F6), with a message.
		if c.Message, bad = text(v.Get("message"), maxOrderNote, true); bad {
			f.Message = ""
			return sub, "Please keep your message to 500 characters."
		}
		if msg := f.fulfilment(v, &sub); msg != "" {
			return sub, msg
		}
	case "enquiry":
		// A form with questions of its own (a blank form, fronts F7) asks
		// those; the message is then optional.
		if c.Message, bad = text(v.Get("message"), maxEnquiry, true); bad || (c.Message == "" && len(f.Questions) == 0) {
			if bad {
				f.Message = ""
			}
			return sub, "Please write your question, in up to 1000 characters."
		}
	case "callback":
		if c.BestTime, bad = text(v.Get("best_time"), maxBestTime, false); bad {
			f.BestTime = ""
			return sub, "Please keep the best time to call to 60 characters."
		}
	}
	for _, x := range []struct {
		val   string
		clear *string
	}{{c.Name, &f.Name}, {c.Message, &f.Message}, {c.Address, &f.Address}, {c.BestTime, &f.BestTime}, {c.Landmark, &f.Landmark}} {
		if sensitive(x.val) {
			*x.clear = ""
			return sub, "Please do not put card numbers, BVNs or NINs in this form. " + f.Business + " will never ask for them here."
		}
	}
	answers, msg := readAnswers(f.Questions, v)
	if msg != "" {
		return sub, msg
	}
	sub.Answers = answers
	return sub, ""
}

// questions are a form's questions as fields, in order.
func questions(form []byte) []*field {
	var schema map[string]any
	if json.Unmarshal(form, &schema) != nil {
		return nil
	}
	all := fields(schema)
	var out []*field
	for _, name := range storefront.FormFields(form) {
		if f, ok := all[name]; ok && !f.Hidden && f.Widget != "file" {
			out = append(out, f)
		}
	}
	return out
}

// readAnswers reads the questions' answers; msg is the first refusal, the
// field at fault marked.
func readAnswers(qs []*field, v url.Values) (map[string]any, string) {
	var answers map[string]any
	for _, q := range qs {
		q.show(v)
		val, present, msg := q.parse(v)
		if msg != "" {
			q.Error = msg
			return nil, msg
		}
		if present {
			if s, ok := val.(string); ok && sensitive(s) {
				q.Value, q.Error = "", "Please do not put card numbers, BVNs or NINs here."
				return nil, q.Error
			}
			if answers == nil {
				answers = map[string]any{}
			}
			answers[q.Name] = val
		}
	}
	return answers, ""
}

// basket builds the order's lines. Quantities come from the form; ids,
// names and prices from the catalogue copy, never from the browser. An
// item may have several lines (<id>~k), each with its own choices; their
// quantities together are held to what is left.
func (f *formData) basket(v url.Values, items []storefront.Item, sub *storefront.Submission) string {
	seen := map[string]bool{}
	// What is taken of each row: a front listing the catalogue's own
	// table offers the shop's products again under its own keys, and one
	// order holds to what is left of the row, whichever way it came.
	taken := map[string]int{}
	for _, it := range items {
		if seen[it.ID] || !storefront.OnForm(it, f.basketOnly) {
			continue
		}
		seen[it.ID] = true
		row := f.rowOf(it.ID)
		for k := 1; k <= maxVariants; k++ {
			key := lineKey(it.ID, k)
			raw := strings.TrimSpace(v.Get(quantityField + key))
			if raw == "" || raw == "0" {
				continue
			}
			n, err := strconv.Atoi(raw)
			if err != nil || n < 0 {
				f.clearQty(it.ID)
				return fmt.Sprintf("Please choose from 0 to %d of %s.", maxQuantity, it.Name)
			}
			if n == 0 {
				continue
			}
			if it.SoldOut() {
				f.clearQty(it.ID)
				if it.SoldOutToday {
					return it.Name + " is sold out today. Please choose something else."
				}
				return it.Name + " is sold out. Please choose something else."
			}
			if !orderable(it) {
				f.clearQty(it.ID)
				return it.Name + " is not available right now. Please choose something else."
			}
			if taken[row] += n; taken[row] > most(it) {
				f.clearQty(it.ID)
				return tooMany(most(it), it.Name)
			}
			if len(sub.Basket) == maxLines {
				return fmt.Sprintf("An order can have up to %d different items.", maxLines)
			}
			// A dish's choices, one per group or several in a group of any
			// (shopping plan P7), priced from the copy.
			picked := make([][]int, len(it.Options))
			for gi, g := range it.Options {
				vals := pickedValues(v, optionInput(key, gi))
				if !g.Any && len(vals) > 1 {
					vals = vals[:1]
				}
				for _, raw := range vals {
					i, err := strconv.Atoi(raw)
					if err != nil {
						i = -1
					}
					picked[gi] = append(picked[gi], i)
				}
			}
			opts, add, ok := it.ChooseAll(picked)
			if !ok {
				// Too many of a group of any is said as its limit; any other
				// refusal (a choice gone, one twice) as choosing again.
				for gi, g := range it.Options {
					if g.Any && len(picked[gi]) > g.Limit() {
						return fmt.Sprintf("Please choose up to %d of %s for %s.", g.Limit(), strings.ToLower(g.Name), it.Name)
					}
				}
				return "Please choose from the options for " + it.Name + "."
			}
			// The buyer's note on the line, where its list asks for one.
			note := ""
			if f.noteOK(it.ID) {
				var bad bool
				if note, bad = text(v.Get(noteField+key), maxLineNote, false); bad {
					return noteProblem(v.Get(noteField+key), it.Name)
				}
				if sensitive(note) {
					return "Please do not put card numbers, BVNs or NINs in this form. " + f.Business + " will never ask for them here."
				}
			}
			unit := *it.PriceKobo + add
			line := storefront.Line{ID: it.ID, Name: it.Name, Quantity: n, PriceKobo: unit, LineKobo: unit * int64(n), Options: opts, Note: note}
			sub.Basket = append(sub.Basket, line)
			sub.TotalKobo += line.LineKobo
		}
	}
	if len(sub.Basket) == 0 {
		return "Please choose at least one item."
	}
	return ""
}

// tooMany says an order asked more of an item than it may take: the
// stock left, or the most one order takes.
func tooMany(most int, name string) string {
	if most < maxQuantity {
		return fmt.Sprintf("Only %d of %s left. Please choose fewer.", most, name)
	}
	return fmt.Sprintf("Please choose from 0 to %d of %s.", maxQuantity, name)
}

// mapsPin reads a map pin: a link from a maps app, or "latitude,longitude"
// (what the browser's location gives), as a maps link; "" for none. bad
// when it is neither.
func mapsPin(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	if m := latLong.FindStringSubmatch(s); m != nil {
		lat, err1 := strconv.ParseFloat(m[1], 64)
		lng, err2 := strconv.ParseFloat(m[2], 64)
		if err1 != nil || err2 != nil || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
			return "", true
		}
		return fmt.Sprintf("https://www.google.com/maps?q=%.6f,%.6f", lat, lng), false
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || len(s) > 300 || u.User != nil || u.Port() != "" {
		return "", true
	}
	// The exact host of a maps app, and on a host that serves other
	// things too only its maps paths: staff and riders open this link,
	// so it must not be any page (sites.google.com) or a redirect
	// (google.com/url?q=) that happens to be Google's.
	paths, ok := mapHosts[strings.ToLower(u.Hostname())]
	if !ok {
		return "", true
	}
	if len(paths) == 0 {
		return u.String(), false
	}
	for _, p := range paths {
		if p == "/" && (u.Path == "" || u.Path == "/") || p != "/" && (u.Path == p || strings.HasPrefix(u.Path, p+"/")) {
			return u.String(), false
		}
	}
	return "", true
}

var latLong = regexp.MustCompile(`^(-?\d{1,2}(?:\.\d+)?)\s*,\s*(-?\d{1,3}(?:\.\d+)?)$`)

// mapHosts are the hosts a map pin's link may be on, each with the paths
// taken there (none: any path). What the maps apps' own Share gives:
// maps.app.goo.gl and goo.gl/maps (Google Maps), www.google.com/maps
// (its address bar, and what Taskiem makes of a shared location),
// maps.google.com, maps.apple.com, and OpenStreetMap's and Waze's links.
var mapHosts = map[string][]string{
	"maps.app.goo.gl":       nil,
	"goo.gl":                {"/maps"},
	"www.google.com":        {"/maps"},
	"google.com":            {"/maps"},
	"maps.google.com":       {"/", "/maps", "/place", "/dir", "/search"},
	"maps.apple.com":        nil,
	"www.openstreetmap.org": nil,
	"openstreetmap.org":     nil,
	"osm.org":               nil,
	"waze.com":              {"/ul", "/live-map"},
	"www.waze.com":          {"/ul", "/live-map"},
	"ul.waze.com":           {"/ul"},
}

// chooseZone marks the delivery area named (exactly as offered) chosen;
// false when it is none of them.
func (f *formData) chooseZone(name string) (zoneItem, bool) {
	var got zoneItem
	ok := false
	f.Zone = ""
	for i := range f.Zones {
		f.Zones[i].Selected = name != "" && f.Zones[i].Name == name
		if f.Zones[i].Selected {
			got, ok, f.Zone = f.Zones[i], true, name
		}
	}
	return got, ok
}

func (f *formData) clearQty(id string) {
	for i := range f.Items {
		if f.Items[i].ID == id {
			f.Items[i].Qty, f.Items[i].More = 0, nil
		}
	}
}

// text cleans a free-text field: trimmed, valid UTF-8, no control
// characters (newlines only where multiline), at most max characters. bad
// is true when it cannot be taken as it is.
func text(s string, max int, multiline bool) (string, bool) {
	if !utf8.ValidString(s) {
		return "", true
	}
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	for _, r := range s {
		if unicode.IsControl(r) && (!multiline || (r != '\n' && r != '\t')) {
			return "", true
		}
	}
	if utf8.RuneCountInString(s) > max {
		return "", true
	}
	return s, false
}

// noteProblem says what is wrong with a line's note that text refused:
// too long, or not plain words.
func noteProblem(raw, name string) string {
	if utf8.ValidString(raw) && utf8.RuneCountInString(strings.TrimSpace(raw)) > maxLineNote {
		return fmt.Sprintf("Please keep the note for %s to %d characters.", name, maxLineNote)
	}
	return "Please write the note for " + name + " as plain words."
}

// shownNote is a refused note as its box shows it again: valid text,
// hidden characters made spaces, so the buyer can put it right.
func shownNote(raw string) string {
	raw = strings.ToValidUTF8(raw, "")
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, raw))
}

// sensitive reports whether free text holds what a storefront never
// collects (storefronts 6.3, 7.3): a card number or an 11-digit BVN or NIN
// that is not a phone, by the PII detector's own rules.
func sensitive(s string) bool {
	if s == "" {
		return false
	}
	red := pii.Redact(s)
	for _, m := range []string{"[card]", "[bvn]", "[nin]"} {
		if strings.Count(red, m) > strings.Count(s, m) {
			return true
		}
	}
	return false
}

// basketItems are the catalogue's items as the basket shows them, each once.
func basketItems(items []storefront.Item) []formItem {
	var out []formItem
	seen := map[string]bool{}
	for _, it := range items {
		if seen[it.ID] {
			continue
		}
		seen[it.ID] = true
		x := formItem{N: len(out), ID: it.ID, Key: it.ID, Name: it.Name, Max: most(it), Orderable: orderable(it), SoldOut: it.SoldOut(), SoldOutToday: it.SoldOutToday, Options: formOptions(it, it.ID), Small: it.Photo.Near(320),
			Size: it.VariantOf != ""}
		if len(it.Sizes) > 0 && it.Available && !it.SoldOut() {
			x.Choose = it.ID
		}
		if it.PriceKobo != nil {
			x.PriceKobo, x.Price = *it.PriceKobo, storefront.FormatNaira(*it.PriceKobo)
		}
		out = append(out, x)
	}
	return out
}

// laterNotice says, in the shop's one order, when the items of a Food
// front closed now by its own hours are made (shopping plan F10), once the
// bag holds one of them.
func (f *formData) laterNotice() {
	for slug, words := range f.later {
		has := false
		for _, x := range f.Items {
			for _, y := range append([]formItem{x}, x.More...) {
				if y.Qty > 0 && strings.HasPrefix(y.Key, slug+storefront.FrontSep) {
					has = true
				}
			}
		}
		if has && !strings.Contains(f.Notice, words) {
			f.Notice = strings.TrimSpace(words + " " + f.Notice)
		}
	}
}

// rowOf is the catalogue row an item's key names: a front's item of the
// catalogue's own table ("shoes:20") is the shop's product 20; any other
// key is its own.
func (f *formData) rowOf(id string) string {
	if slug, base, ok := strings.Cut(id, storefront.FrontSep); ok && f.catalogue != "" {
		for _, fr := range f.joint {
			if fr.Slug == slug && fr.ListTable() == f.catalogue {
				return base
			}
		}
	}
	return id
}

// noteOK reports whether a line of the item with this id takes the
// buyer's note: its front's setting (shopping plan P7).
func (f *formData) noteOK(id string) bool {
	if slug, _, ok := strings.Cut(id, storefront.FrontSep); ok {
		if n, joint := f.jointNotes[slug]; joint {
			return n
		}
	}
	return f.notes
}

// allowNotes marks the lines that take a note.
func (f *formData) allowNotes() {
	for i := range f.Items {
		f.Items[i].NoteOK = f.noteOK(f.Items[i].ID)
	}
}

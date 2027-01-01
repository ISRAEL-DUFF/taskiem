package api

// Which order, booking or rider is meant (docs/spec/voice.md §44, VT5):
// found among those the person may see, by whose it is, by what was
// ordered, or as the last or the only one it can be; then the sentence
// (chat_named.go) is the chat's own command with its number. Two that fit
// are asked, never guessed. A name only like the one said is asked too.

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// namedOut is what a sentence came to: a command, a question, or what is
// said back.
type namedOut struct {
	Cmd string
	// Kind and Action are how voice takes it (voiceKind).
	Kind, Action string
	// About is which one it is, in short: "Bola · 2 × Jollof rice".
	About string
	// Ask is asked when it is not sure which, Choices those it may be.
	Ask     string
	Choices []namedChoice
	// More: what is asked is missing from the words, and added to them.
	More bool
	// Tell is said, and nothing done.
	Tell string
	// Open is the page it is done on, opened from what is told (VT7).
	Open *chatPage
	// Values are the action's, for one whose command acts with no question:
	// typed in the person's own words, it is asked first (waCommand).
	Values map[string]string
}

// namedChoice is one of those it may be, and the words said with it.
type namedChoice struct{ Label, Say string }

const (
	// namedAsked is the most asked about at once.
	namedAsked = 5
	// namedRead is how many are looked through.
	namedReadMax = 200
	// noShowDays is how long after a booking its customer may be said not
	// to have come.
	noShowDays = 3
)

// namedActions are each deed's command, as voice takes it.
var namedActions = map[string]struct{ kind, order, booking string }{
	namedShow:      {"read", "orders.one", "bookings.today"},
	namedReady:     {"held", "orders.move", ""},
	namedDelivered: {"held", "orders.move", ""},
	namedGot:       {"waiting", "orders.collected", ""},
	namedPaid:      {"waiting", "orders.paid", "orders.paid"},
	namedRefund:    {"held", "orders.refund", "orders.refund"},
	namedAccept:    {"waiting", "orders.accept", ""},
	namedDecline:   {"waiting", "orders.decline", ""},
	namedCancel:    {"waiting", "orders.cancel", "bookings.cancel"},
	namedGive:      {"held", "riders.give", ""},
	namedBack:      {"waiting", "riders.back", ""},
	namedMove:      {"waiting", "", "bookings.move"},
	namedNoShow:    {"waiting", "", "bookings.noshow"},
}

// namedCommands are the chat's commands with a number in them already:
// left to be read as they are.
var namedCommands = []*regexp.Regexp{orderCmd, offerCmd, releaseCmd, confirmCmd, orderPaidCmd, orderCashUndoCmd, bookingCancel, bookingMove, orderRefund, orderRefunded, bookingOff}

// namedOne is an order or a booking, with the delivery it is on.
type namedOne struct {
	o storefront.Order
	d *dispatch.Delivery
}

// namedScore is how a name said fits one: 3 each word of it is theirs, 1
// each is or is a letter off, else 0.
func namedScore(said, name string) int {
	if nameMatch(said, name) == 0 {
		return 0
	}
	of := strings.Fields(schoolFold(name))
	for _, w := range strings.Fields(schoolFold(said)) {
		if !slices.Contains(of, w) {
			return 1
		}
	}
	return 3
}

// namedUnits are words of a thing ordered that do not say which.
var namedUnits = regexp.MustCompile(`(?i)^(?:\d+|the|of|bags?|plates?|packs?|cartons?|pieces?|bottles?|cups?|wraps?|portions?|boxe?s?|x|×)$`)

// namedItem reports whether what was said is a thing of the order: each
// word of it in one line's name.
func namedItem(said string, o storefront.Order) bool {
	var words []string
	for _, w := range strings.Fields(schoolFold(said)) {
		if !namedUnits.MatchString(w) {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return false
	}
	names := []string{o.ServiceName}
	for _, l := range o.Basket {
		names = append(names, l.LineWords())
	}
	return slices.ContainsFunc(names, func(name string) bool {
		of := strings.Fields(schoolFold(name))
		return len(of) > 0 && !slices.ContainsFunc(words, func(w string) bool {
			return !slices.ContainsFunc(of, func(x string) bool {
				return tokenSame(w, x) || strings.TrimSuffix(w, "s") == strings.TrimSuffix(x, "s")
			})
		})
	})
}

// fits is how surely one is what the terms say, 0 not at all.
func (x namedOne) fits(terms []string) int {
	best := 3
	for _, t := range terms {
		n := namedScore(t, x.o.Customer.Name)
		if n < 3 && namedItem(t, x.o) {
			n = 3
		}
		best = min(best, n)
	}
	return best
}

// may reports whether a deed can be done to one as it stands: what it is
// taken to be said of when more than one is.
func (x namedOne) may(do string) bool {
	st := x.o.Status
	in := func(list ...string) bool { return slices.Contains(list, st) }
	switch do {
	case namedReady:
		return in("accepted", "paid")
	case namedDelivered:
		return in("accepted", "paid", "dispatched", "on_the_way", "arrived")
	case namedGot:
		return x.d != nil && x.d.Status == "accepted"
	case namedPaid:
		return x.o.AskedKobo() > 0 && x.o.Matchable()
	case namedRefund:
		return in("refund_due")
	case namedAccept, namedDecline:
		return in("received")
	case namedCancel:
		return !in("refund_due", "proposed", "changed") && (x.o.Kind != "trade" || in("received"))
	case namedGive:
		return dispatch.ReadyReason(x.o) == ""
	case namedBack:
		return x.d != nil
	case namedNoShow:
		return in("accepted", "paid")
	}
	return true
}

// about is one in short, for who is asked: whose, and what. The customer's
// name is masked, as every list of orders has it, but for the words of it
// the person said themselves.
func (x namedOne) about(terms []string) string {
	var p []string
	name := maskName(x.o.Customer.Name)
	for _, t := range terms {
		if namedScore(t, x.o.Customer.Name) < 3 {
			continue
		}
		said := strings.Fields(schoolFold(t))
		name = strings.Join(slices.DeleteFunc(strings.Fields(x.o.Customer.Name), func(w string) bool { return !slices.Contains(said, schoolFold(w)) }), " ")
	}
	if name != "" {
		p = append(p, whatsapp.SafeText(name))
	}
	what := storefront.Summary(x.o.Basket)
	if x.o.Kind == "booking" {
		what = x.o.ServiceName
		if x.o.StartsAt != nil {
			what += ", " + storefront.When(*x.o.StartsAt)
		}
	}
	if what != "" {
		p = append(p, voiceClip(whatsapp.SafeText(what), 60))
	}
	return strings.Join(p, refSep)
}

// command is a deed as the chat's own command, for one of them.
func (n namedSaid) command(x namedOne, now time.Time) string {
	ref := x.o.Reference
	if x.o.Kind == "booking" {
		switch n.Do {
		case namedCancel:
			return "booking " + ref + " cancel"
		case namedNoShow:
			return "booking " + ref + " no show"
		case namedMove:
			if x.o.StartsAt != nil {
				if at, ok := namedWhen(n.When, *x.o.StartsAt, now); ok {
					return "move " + ref + " to " + at.In(storefront.Lagos).Format("2006-01-02 15:04")
				}
			}
			return "move " + ref + " to " + n.When
		}
	}
	switch n.Do {
	case namedReady, namedDelivered:
		return "order " + ref + " " + n.Do
	case namedGot:
		return "order " + ref + " picked up"
	case namedPaid:
		return strings.TrimSpace("order " + ref + " paid " + n.How)
	case namedRefund:
		return "refund " + ref
	case namedAccept, namedDecline:
		return n.Do + " order " + ref
	case namedCancel:
		if x.o.Status == "received" {
			return "decline order " + ref // not taken yet: turned down
		}
		return "cancel order " + ref
	case namedGive:
		return "give order " + ref + " to " + n.Rider
	case namedBack:
		return "release " + ref
	}
	return "order " + ref
}

// namedRiders are the riders a name said may be, the surest only.
func namedRiders(list []riders.Rider, said string) (found []riders.Rider, sure bool) {
	best := 1
	for _, r := range list {
		switch n := namedScore(said, r.Name); {
		case n > best:
			found, best = []riders.Rider{r}, n
		case n == best:
			found = append(found, r)
		}
	}
	return found, best == 3
}

// named reads a sentence of an order, a rider or a booking, and finds the
// one meant; false when it is none, and is read as before. said: by voice,
// where one that is not found is asked about.
func (s *Server) named(ctx context.Context, c *chat, text string, said bool) (namedOut, bool, error) {
	if s.Orders == nil || c.p == nil || c.tenant.ID == uuid.Nil || c.p.you {
		return namedOut{}, false, nil
	}
	cmd := normalizeCommand(text)
	if slices.ContainsFunc(namedCommands, func(re *regexp.Regexp) bool { return re.MatchString(cmd) }) {
		return namedOut{}, false, nil
	}
	n, ok := readNamed(text)
	if !ok {
		return namedOut{}, false, nil
	}
	on := s.chatAreas(ctx, c)
	if !on.On(areas.Storefront) {
		return namedOut{}, false, nil
	}
	if n.NeedsBookings && !n.Sure && !s.takesBookings(ctx, c) {
		return namedOut{}, false, nil
	}
	aboutRiders := n.NeedsRiders || n.Do == namedAdd || strings.HasPrefix(n.Action, "riders.")
	if aboutRiders && !s.Riders.Ready() || n.Action == "riders.auto" && !s.Dispatch.Ready() {
		return namedOut{}, false, nil
	}
	if n.Do == namedPaid && nmPartOf.MatchString(text) {
		return namedOut{Tell: c.t("wa.named.part_paid")}, true, nil
	}
	switch n.Do {
	case namedSay:
		return namedOut{Cmd: n.Say, Kind: n.Kind, Action: n.Action}, true, nil
	case namedAdd:
		out := namedOut{Kind: "waiting", Action: "riders.add"}
		out.Values = givenValues("name", n.Rider, "areas", n.Areas)
		if n.Phone == "" {
			out.Ask, out.More = c.t("wa.named.rider_phone", "name", whatsapp.SafeText(n.Rider)), true
			return out, true, nil
		}
		out.Values = map[string]string{"name": n.Rider, "phone": n.Phone, "areas": n.Areas}
		out.Cmd = strings.TrimSpace("add rider " + n.Rider + " " + n.Phone + " " + n.Areas)
		return out, true, nil
	case namedBook:
		// A booking made for a customer is not something Taskiem does yet
		// (build-plan-voice-top-notch.md, D6): said, never offered.
		out := namedOut{Ask: c.t("wa.named.no_booking_for", "name", whatsapp.SafeText(n.Who))}
		if sf, err := s.shopOf(ctx, c); err == nil && sf.PublishedVersion > 0 && sf.ServicesTable != nil {
			out.Ask += " " + c.t("wa.named.book_on_page", "link", s.shopLink(sf))
		}
		return out, true, nil
	}
	if act, ok := namedActions[n.Do]; ok && (n.Of.Booking && act.booking == "" || !n.Of.Booking && act.order == "" && n.Of.Ref == "") {
		return namedOut{}, false, nil // not done to a booking, or to an order
	}
	need, denied := PermOrders, c.t("wa.shop.denied", "org", c.tenant.Name)
	if n.Of.Booking || n.Do == namedRefund {
		need, denied = PermStorefrontManage, c.t("wa.booking.denied")
	}
	if !c.p.Can(need) {
		if !n.Sure {
			return namedOut{}, false, nil
		}
		return namedOut{Tell: denied}, true, nil
	}
	return s.namedFind(ctx, c, n, said)
}

// namedSupplier is the supplier of that very name; "" when there is none,
// or the person may not see them.
func (s *Server) namedSupplier(ctx context.Context, c *chat, name string) string {
	if !s.Purchases.Ready() || !c.p.Can(PermStorefrontManage) || !s.chatAreas(ctx, c).On(areas.Stock) {
		return ""
	}
	list, err := s.chatSuppliers(ctx, c)
	if err != nil {
		return ""
	}
	x, _, err := stock.FindSupplier(list, name)
	if err != nil {
		return ""
	}
	return x.Name
}

// nmPartOf is some of an order paid for.
var nmPartOf = regexp.MustCompile(`(?i)\b(?:part|half|some)\s+(?:of|for|payment)\b|\bdeposit\b`)

// takesBookings reports whether the business has services to book.
func (s *Server) takesBookings(ctx context.Context, c *chat) bool {
	sf, err := s.shopOf(ctx, c)
	return err == nil && sf.ServicesTable != nil
}

// namedFind finds the one a sentence is of, and makes its command.
func (s *Server) namedFind(ctx context.Context, c *chat, n namedSaid, said bool) (namedOut, bool, error) {
	now := s.chatNow(c)
	var all []namedOne
	var folk []riders.Rider
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if s.Riders.Ready() && (n.Rider != "" || n.Do == namedGot) {
			if folk, err = s.Riders.ListTx(ctx, tx, c.tenant.ID, riders.Filter{ActiveOnly: true}); err != nil {
				return err
			}
		}
		if n.Do == namedRider {
			return nil
		}
		all, err = s.namedAllTx(ctx, tx, c, n, now)
		return err
	})
	if err != nil {
		return namedOut{}, false, err
	}
	var rider *riders.Rider
	who := n.Rider
	if n.Do == namedGot && who == "" {
		who = n.Who
	}
	if who != "" && who != "any rider" {
		found, sure := namedRiders(folk, who)
		// A rider and a customer of one name: the rider when an order is
		// with them, else whose order it is.
		if n.Do == namedGot && !slices.ContainsFunc(all, func(x namedOne) bool {
			return x.d != nil && slices.ContainsFunc(found, func(r riders.Rider) bool { return r.ID == x.d.RiderID })
		}) && slices.ContainsFunc(all, func(x namedOne) bool { return x.fits([]string{who}) == 3 }) {
			found = nil
		}
		switch {
		case len(found) == 0 && n.Do == namedRider:
			return namedOut{}, false, nil // "where is my phone"
		case len(found) == 0 && n.Do == namedGot:
			// A customer has it: handed over.
			n.Do, n.Of.Terms = namedDelivered, append([]string{who}, n.Of.Terms...)
		case len(found) == 0 && n.Do == namedDelivered:
			// Someone else took it there: whose it is is what matters.
		case len(found) == 0:
			return namedOut{Ask: c.t("wa.dispatch.no_such_rider", "name", whatsapp.SafeText(who)), Action: namedActions[n.Do].order}, true, nil
		case len(found) == 1 && (sure || n.Do != namedGive):
			rider, n.Rider = &found[0], found[0].Name
		case n.Do == namedRider || n.Do == namedGive && (n.Of.Ref != "" || len(all) == 1):
			out := namedOut{Action: "riders.list"}
			out.Ask = c.t("wa.named.which_rider")
			for _, r := range found[:min(len(found), namedAsked)] {
				say := "rider " + r.Name
				if n.Do == namedGive {
					ref := n.Of.Ref
					if ref == "" {
						ref = all[0].o.Reference
					}
					say, out.Action = "give order "+ref+" to "+r.Name, "riders.give"
				}
				out.Choices = append(out.Choices, namedChoice{r.Name, say})
			}
			return out, true, nil
		}
	}
	if n.Do == namedRider {
		return namedOut{Cmd: "rider " + rider.Name, Kind: "read", Action: "riders.list"}, true, nil
	}
	holds := func(x namedOne) bool { return rider != nil && x.d != nil && x.d.RiderID == rider.ID }
	if n.Do == namedDelivered && !slices.ContainsFunc(all, holds) {
		rider = nil // taken there without being offered it here
	}
	// Those it may be.
	var fit, otherDay []namedOne
	var onDay *time.Time
	if d, ok := namedDay(n.Of.Day, now); ok && n.Of.Day != "" {
		l := now.In(storefront.Lagos)
		if at, ok := parseDay(strings.Fields(d), time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, storefront.Lagos)); ok {
			onDay = &at
		}
	}
	best := 1
	for _, x := range all {
		if n.Of.Today && !sameDay(x.o, now) {
			continue
		}
		if x.fits(n.Of.Terms) > 0 && onDay != nil && !sameDay(x.o, *onDay) {
			otherDay = append(otherDay, x) // theirs, but not the day said
			continue
		}
		if rider != nil && n.Do != namedGive && !holds(x) {
			continue
		}
		score := 3
		if n.Of.Ref == "" {
			score = x.fits(n.Of.Terms)
		} else if x.o.Reference != n.Of.Ref {
			continue
		}
		switch {
		case score > best:
			fit, best = []namedOne{x}, score
		case score == best && score > 0:
			fit = append(fit, x)
		}
	}
	can := slices.DeleteFunc(slices.Clone(fit), func(x namedOne) bool { return !x.may(n.Do) })
	none := ""
	switch {
	case len(can) > 0:
		fit = can
	case len(fit) > 1:
		// Several, and it can be done to none of them: nothing to choose
		// between.
		fit, none = nil, "wa.named.none_fit"
	}
	if len(fit) == 0 && (n.Do == namedAccept || n.Do == namedDecline) && n.Of.bare() {
		none = "wa.named.none_new"
	}
	act := namedActions[n.Do]
	out := namedOut{Kind: act.kind, Action: act.order}
	if n.Of.Booking {
		out.Action = act.booking
	}
	if len(fit) > 1 && (n.Of.Newest || n.Of.Oldest) {
		slices.SortStableFunc(fit, func(a, b namedOne) int { return b.o.CreatedAt.Compare(a.o.CreatedAt) })
		if n.Of.Oldest {
			slices.Reverse(fit)
		}
		fit = fit[:1]
	}
	choose := func(from []namedOne) {
		for _, x := range from[:min(len(from), namedAsked)] {
			label := x.o.Reference
			a := x.about(n.Of.Terms)
			if a != "" {
				label += refSep + a
			}
			if slices.ContainsFunc(from, func(y namedOne) bool { return y.o.Reference != x.o.Reference && y.about(n.Of.Terms) == a }) {
				// The same name and the same things: when it came, and how much.
				label += refSep + naira(x.o.TotalKobo) + ", " + x.o.CreatedAt.In(storefront.Lagos).Format("Mon 15:04")
			}
			out.Choices = append(out.Choices, namedChoice{label, n.command(x, now)})
		}
	}
	switch {
	case len(fit) == 1 && best == 3:
		x := fit[0]
		out.Cmd = n.command(x, now)
		if x.o.Kind == "booking" {
			out.Action = act.booking
		}
		switch n.Do {
		case namedGive:
			if why := offerWaits(c, x.o); why != "" {
				return namedOut{Action: out.Action, Ask: why}, true, nil // at once, not after a Yes
			}
			out.Cmd = "order " + x.o.Reference + " to " + strings.ToLower(n.Rider)
			out.Values = map[string]string{"ref": x.o.Reference, "rider": n.Rider}
		case namedBack:
			out.Values = map[string]string{"ref": x.o.Reference}
		}
		if n.Do == namedCancel && strings.HasPrefix(out.Cmd, "decline") {
			out.Action = "orders.decline"
		}
		if out.Kind != "read" {
			out.About = x.about(n.Of.Terms)
		}
		return out, true, nil
	case len(fit) > 0:
		out.Ask = c.t("wa.named.which_order")
		switch {
		case n.Of.Booking:
			out.Ask = c.t("wa.named.which_booking")
		case n.Do == namedGive && n.Rider != "any rider":
			out.Ask = c.t("wa.named.which_order_for", "name", whatsapp.SafeText(n.Rider))
		}
		if best < 3 {
			// Only like the name said: asked, though it is the only one.
			out.Ask = c.t("wa.named.like", "name", whatsapp.SafeText(n.Of.Terms[0]))
		}
		choose(fit)
		return out, true, nil
	}
	// None.
	if len(otherDay) > 0 && (n.Sure || !s.namedOurs(ctx, c, n.Who)) {
		out.Ask = c.t("wa.named.no_booking_on", "name", whatsapp.SafeText(n.Of.Terms[0]), "day", daySaid(n.Of.Day))
		choose(otherDay)
		return out, true, nil
	}
	if !n.Of.Booking && len(n.Of.Terms) > 0 {
		if name := s.namedSupplier(ctx, c, n.Of.Terms[0]); name != "" {
			out.Tell = c.t("wa.named.supplier_order", "name", whatsapp.SafeText(name))
			return out, true, nil
		}
	}
	switch {
	case !said && !n.Sure:
		return namedOut{}, false, nil
	case !n.Sure && s.namedOurs(ctx, c, n.Who):
		return namedOut{}, false, nil // "Tunde didn't come": the staff
	case n.Of.Ref != "":
		out.Tell = c.t("wa.shop.no_order", "ref", n.Of.Ref)
		return out, true, nil
	case rider != nil:
		out.Ask = c.t("wa.named.rider_none", "name", whatsapp.SafeText(rider.Name))
		return out, true, nil
	case none != "":
		out.Ask = c.t(none)
		return out, true, nil
	case n.Of.bare() && len(all) == 0 && !n.Of.Booking:
		return namedOut{}, false, nil // no order there is to speak of
	}
	who = ""
	if len(n.Of.Terms) > 0 {
		who = whatsapp.SafeText(n.Of.Terms[0])
	}
	can = slices.DeleteFunc(slices.Clone(all), func(x namedOne) bool { return !x.may(n.Do) })
	key := "wa.named.no_order"
	switch {
	case n.Do == namedNoShow:
		key = "wa.named.no_past_booking"
	case n.Of.Booking:
		key = "wa.named.no_booking"
	}
	if who != "" {
		key += "_of"
	}
	out.Ask = c.t(key, "name", who, "days", strconv.Itoa(noShowDays))
	if len(can) > 0 {
		out.Ask += " " + c.t("wa.named.one_of_these")
		choose(can)
	}
	return out, true, nil
}

// sameDay: an order that came today, or a booking of today.
func sameDay(o storefront.Order, now time.Time) bool {
	at := o.CreatedAt
	if o.Kind == "booking" && o.StartsAt != nil {
		at = *o.StartsAt
	}
	return riders.SameDay(at, now)
}

// namedAllTx are those a sentence may be of: the open orders the person
// may see, the newest first, with the delivery each is on; or the bookings
// to come, or just past.
func (s *Server) namedAllTx(ctx context.Context, tx pgx.Tx, c *chat, n namedSaid, now time.Time) ([]namedOne, error) {
	var list []storefront.Order
	var err error
	switch {
	case n.Of.Ref != "":
		o, err := s.Orders.GetOrder(ctx, tx, c.tenant.ID, n.Of.Ref)
		if errors.Is(err, storefront.ErrNoOrder) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		list = []storefront.Order{o}
	case n.Do == namedNoShow:
		if list, err = s.Orders.Bookings(ctx, tx, c.tenant.ID, now.AddDate(0, 0, -noShowDays), now); err != nil {
			return nil, err
		}
	case n.Of.Booking && n.Do == namedRefund:
		if list, err = s.Orders.ListOrders(ctx, tx, c.tenant.ID, "refund_due", "booking", namedReadMax); err != nil {
			return nil, err
		}
	case n.Of.Booking:
		// From this morning: one just begun can still be called off.
		day := now.In(storefront.Lagos)
		from := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, storefront.Lagos)
		if list, err = s.Orders.Bookings(ctx, tx, c.tenant.ID, from, from.AddDate(1, 0, 0)); err != nil {
			return nil, err
		}
	default:
		if list, err = s.Orders.ListOrders(ctx, tx, c.tenant.ID, "open", "", namedReadMax); err != nil {
			return nil, err
		}
		if n.Do == namedShow && !slices.ContainsFunc(list, func(o storefront.Order) bool { return isOrder(o) && (namedOne{o: o}).fits(n.Of.Terms) == 3 }) {
			// Asked after, and none open: one done lately.
			if list, err = s.Orders.ListOrdersPage(ctx, tx, c.tenant.ID, 100, 0); err != nil {
				return nil, err
			}
		}
		// "Refund Bisi": a booking's money too.
		list = slices.DeleteFunc(list, func(o storefront.Order) bool { return !isOrder(o) && (n.Do != namedRefund || o.Kind != "booking") })
	}
	mine, err := myPlacesTx(ctx, tx, c.p)
	if err != nil {
		return nil, err
	}
	with := map[uuid.UUID]*dispatch.Delivery{}
	if s.Dispatch.Ready() && !n.Of.Booking {
		out, err := s.Dispatch.ListTx(ctx, tx, c.tenant.ID, dispatch.ListFilter{Open: true})
		if err != nil {
			return nil, err
		}
		for i := range out {
			if with[out[i].OrderID] == nil {
				with[out[i].OrderID] = &out[i]
			}
		}
	}
	var all []namedOne
	for _, o := range list {
		if mine != nil && o.PlaceID != uuid.Nil && !slices.Contains(mine, o.PlaceID) {
			continue // another place's (phase 7)
		}
		all = append(all, namedOne{o, with[o.ID]})
	}
	return all, nil
}

// isOrder: ordered, not booked or asked after.
func isOrder(o storefront.Order) bool {
	return o.Kind == "order" || o.Kind == "chat" || o.Kind == "app" || o.Kind == "trade"
}

// namedOurs reports whether a name is of someone who works there, or the
// business is a school: who did not come may be them.
func (s *Server) namedOurs(ctx context.Context, c *chat, who string) bool {
	if who == "" {
		return false
	}
	if s.chatAreas(ctx, c).On(areas.Schools) {
		return true
	}
	var names []string
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT u.name FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $1`, c.tenant.ID)
		if err != nil {
			return err
		}
		names, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	}); err != nil {
		return false
	}
	return slices.ContainsFunc(names, func(name string) bool { return namedScore(who, name) == 3 })
}

// namedTyped is a message typed that is of an order, a rider or a booking
// by name (waCommand).
func (s *Server) namedTyped(ctx context.Context, c *chat) (namedOut, bool, error) {
	// Never someone else's words sent on.
	if c.said || c.plain || c.in.Forwarded || c.state != stateIdle || c.in.Reply != "" || c.in.Quoted != "" || c.in.Type != "" && c.in.Type != "text" {
		return namedOut{}, false, nil
	}
	if _, _, ok, err := s.schoolRead(ctx, c, c.in.Text, false); ok || err != nil {
		return namedOut{}, false, err // the school's words are the school's to read
	}
	return s.ownWords(ctx, c, c.in.Text, false)
}

// namedSays asks which one is meant, or tells what cannot be done: each
// choice is the command for it, pressed.
func (s *Server) namedSays(ctx context.Context, c *chat, n namedOut) error {
	if n.Ask == "" {
		if n.Open != nil {
			n.Tell += s.linkLine(c, n.Open.path)
		}
		return c.say(ctx, s, n.Tell)
	}
	if len(n.Choices) == 0 {
		return c.say(ctx, s, n.Ask)
	}
	if name, ok := strings.CutPrefix(n.Choices[0].Say, stopAutoSay); ok && len(n.Choices) == 1 {
		// Yes, typed, is its button.
		if err := s.saveSession(ctx, c, stateConfirming, chatData{StopAuto: name}, waPendingTTL); err != nil {
			return err
		}
	}
	if c.ch.Name() == "whatsapp" {
		// Its buttons hold twenty letters: a list, which holds the rest too.
		l := &whatsapp.List{Button: c.t("menu.choose"), Sections: []whatsapp.ListSection{{}}}
		for _, x := range n.Choices {
			ref, rest, _ := strings.Cut(x.Label, refSep)
			l.Sections[0].Rows = append(l.Sections[0].Rows, whatsapp.ListRow{ID: x.Say, Title: voiceClip(ref, 24), Description: voiceClip(rest, 72)})
		}
		_, err := c.ch.Send(ctx, c.addr, whatsapp.Message{Text: c.ch.Prefix(c.tenant.Name) + n.Ask, List: l})
		return err
	}
	var bs []whatsapp.Button
	for _, x := range n.Choices {
		bs = append(bs, whatsapp.Button{ID: x.Say, Title: x.Label})
	}
	return c.say(ctx, s, n.Ask, bs...)
}

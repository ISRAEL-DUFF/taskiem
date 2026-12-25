package api

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// The Taskiem chat reads with the understanding engine first
// (docs/spec/understanding.md, phase 3). A message no command recognised
// is read by the engine before any model: the words that say an action
// ("send", "owes", "invoice", "cash in") pick it among the person's own
// actions, and the engine's readers fill its fields (an account number,
// a bank, money, a name, one of the person's saved things). When the
// words name one action and every value it needs is read with no doubt,
// it is done as the menu's row would be, with no model: at once for what
// only shows something, after the person's Yes for what changes
// something, and a payment never without their PIN or passkey. When some
// value is missing, the model is asked as before, and the engine's values
// stand beside its answer; with no model, the action is asked for the
// rest.
//
// Whatever the model answers for an action is checked by the engine
// against the message (groundModel): an account number must be among its
// digits, a bank one it names, money it says, a saved thing one it
// names. A value the message does not hold is left out, and asked for.

// chatIntent is how the words say an action is meant.
type chatIntent struct {
	// Words: one of these said says the action; Not: one of these says
	// it is not ("who owes me" is the list, not a debt).
	Words, Not []string
	// Weight: a word that says more than another ("balance" in "send Ada
	// her balance" over "send").
	Weight int
	// Needs are the fields that must be read for the words to say this
	// action: an account number for pay.account, a saved payee for
	// pay.person.
	Needs []string
	// After reads a free-words field as the words after one of its cue
	// words ("spent 12k on diesel": on).
	After map[string][]string
	// Who is a field of a person's name, typed or saved.
	Who string
	// Items is the field that takes the things the message lists ("3
	// bag of rice, 2 carton of indomie"), read by the engine's item
	// reader with no catalogue (phase 4); One the field of the one thing
	// a count is corrected for, and By its change, a minus for less.
	Items, One, By string
	// Money is the field of the money said besides how many of each
	// thing ("3 bread … 12k"); only when one of MoneyCue is said, when
	// given ("at 8,500 each").
	Money    string
	MoneyCue []string
	// Total: the money is the whole of it; said for each one ("at 45,000
	// each"), it is times how many.
	Total bool
	// Pays: the owner pays someone; "Chidi should send me 5k" is not that.
	Pays bool
	// Said fills a field with a value when one of its words is said ("got
	// spoilt", "expired": why, spoilt).
	Said map[string]map[string][]string
	// Credit is the field of how a sale was paid: "on credit" said, it is
	// "credit to <who>", the customer named in the words ("to Mama Tunde
	// on credit"), whom the sale's debt is written against.
	Credit string
	// Asks are needed fields the action's own command asks for or fills
	// by itself (a sale's amount from the catalogue's prices, cash when
	// no way of paying is said): the engine is sure without them.
	Asks []string
	// Also: one of these must be said too ("move" says a booking only
	// with "booking", "appointment"…).
	Also []string
	// When is the field of the time a message says ("to Saturday 11am"),
	// written as the action's command reads it; Day of the day alone.
	When, Day string
	// Booking: its "ref" is the booking the words point to, by the
	// customer's name or its time, found among the business's bookings
	// (waEngine, findBooking).
	Booking bool
	// Ref is the field of an order's reference said ("TK-A1B2C3").
	Ref string
	// Asked: read when asked too ("how many indomie do we have?",
	// "where is TK-A1B2C3?"): an action that only shows something.
	Asked bool
	// OnlyAsked: read only when asked ("how much came in today?"), never
	// when told ("12 crates came in today").
	OnlyAsked bool
	// WhoIs are the kinds of the business's own people the Who field is
	// first found among (a customer in the book, one of the team); WhoOnly:
	// only among them, never any name written.
	WhoIs   []string
	WhoOnly bool
	// WhoAt: the Who field may be a saved thing named with "@", where the
	// words send it ("send a 50k invoice to @ade"): kept with its "@", so
	// the action's command finds the saved thing.
	WhoAt bool
	// PriceSaid: the action's words say its money ("now costs 3000"),
	// so a plain number is its money when it is the only one.
	PriceSaid bool
	// Detail is the field of what is asked of a saved thing ("mum's phone
	// number": phone number).
	Detail string
	// NoAt: not read when a saved thing is named with "@": the saved
	// things' own commands read those.
	NoAt bool
	// AfterAll: a free-words field read after its cue takes the rest of
	// the sentence, times and all (a task's "count the float by 7am").
	AfterAll bool
	// WhoAfter: the one of the business's own named (WhoIs) is said after
	// the action's word, as the one it is done to: "I paid Dangote", never
	// "Dangote paid me".
	WhoAfter bool
	// WhoNext: the one named comes right after the action's word ("tell
	// Tunde to…", a please between at most), as written, never theirs
	// ("tell Tunde's wife"), with the free words' cue right after the name;
	// "remind me to call Tunde" is not a task for Tunde.
	WhoNext bool
	// NoMoney: never read when money is said ("send 5k to Kunle for
	// TK-A1B2C3" pays someone; it gives no order to a rider).
	NoMoney bool
	// RefState: the order's new state is said of it as a change: "mark
	// TK-A1B2C3 delivered", "TK-A1B2C3 is ready", "TK-A1B2C3 don ready";
	// never "TK-A1B2C3 will be ready tomorrow".
	RefState bool
}

// orderRefRe is an order's reference as the business's orders have it
// ("TK-A1B2C3", "ma-9xk2pq"): two letters, a dash and six letters and
// digits (storefront.NewReference). Read only as orderRefSpans keeps it.
var orderRefRe = regexp.MustCompile(`(?i)\b[a-z]{2}-[a-z0-9]{6}\b`)

// orderRefSpans are where the message says an order's reference: one
// with a digit in it, or written in capitals as the business's orders
// show it ("TK-ABCDEF"); a word with a dash in it ("my co-worker") is
// none. A reference of letters alone (about one in six) written in small
// letters is not read; the model or the menus read it.
func orderRefSpans(text string) [][]int {
	var out [][]int
	for _, m := range orderRefRe.FindAllStringIndex(text, -1) {
		ref := text[m[0]:m[1]]
		if strings.ContainsAny(ref[3:], "0123456789") || ref == strings.ToUpper(ref) {
			out = append(out, m)
		}
	}
	return out
}

// orderRefs are the order references the message says, in capitals.
func orderRefs(text string) []string {
	var out []string
	for _, m := range orderRefSpans(text) {
		out = append(out, strings.ToUpper(text[m[0]:m[1]]))
	}
	return out
}

// refStateRe is an order's new state said of it as a change: "mark
// TK-A1B2C3 (as) delivered", "TK-A1B2C3 (is, is now, don, has been)
// ready"; the reference as orderRefRe reads it.
var refStateRe = regexp.MustCompile(`(?i)\bmark(?:\s+(?:the\s+)?order)?\s+([a-z]{2}-[a-z0-9]{6})\b|\b([a-z]{2}-[a-z0-9]{6})\s+(?:(?:is|now|don|has|have|been|e)\s+){0,3}(?:ready|delivered)\b`)

// refStateSaid reports whether the message says an order's new state as a
// change (refStateRe), of a reference it says (orderRefs).
func refStateSaid(text string) bool {
	refs := orderRefs(text)
	for _, m := range refStateRe.FindAllStringSubmatch(text, -1) {
		if slices.Contains(refs, strings.ToUpper(m[1]+m[2])) {
			return true
		}
	}
	return false
}

// bookingWords say a booking is meant.
var bookingWords = []string{"booking", "bookings", "appointment", "appointments", "appt", "session", "slot", "reschedule"}

// creditWords say a sale is on credit.
var creditWords = []string{"on credit", "credit", "on account", "go pay later", "will pay later", "pay me later"}

// itemsSelfConfirm are the actions whose command shows what it will do
// and asks Yes itself (a sale, stock in, a correction): done from the
// engine's reading with no "Shall I" before it.
var itemsSelfConfirm = map[string]bool{"sales.sell": true, "stock.add": true, "stock.adjust": true}

// payWords say to pay, in English, Pidgin, Yoruba, Hausa and Igbo.
var payWords = []string{"send", "sending", "pay", "paying", "transfer", "transferring", "wire", "remit", "dash",
	"san", "ranse", "tura", "biya", "aika", "zitere", "zigara", "kwuo", "nye"}

// chatIntents are the actions the engine reads by themselves.
var chatIntents = map[string]chatIntent{
	"pay.account": {Words: payWords, Needs: []string{"number"}, Weight: 1, Pays: true},
	"pay.person":  {Words: payWords, Needs: []string{"who", "amount"}, Pays: true},
	"money.invoice": {Words: []string{"invoice", "bill him", "bill her", "bill them"}, Weight: 2, Who: "who", WhoIs: customers, WhoAt: true,
		After: map[string][]string{"for": {"for"}}, Needs: []string{"who"}},
	"owe.add": {Words: []string{"owes", "owe", "owing", "dey owe"}, Not: []string{"who owes", "who owe", "how much", "people owing", "customers owing",
		"who is owing"},
		Who: "who", WhoIs: customers, After: map[string][]string{"for": {"for"}}, Needs: []string{"who"}},
	"owe.paid": {Words: []string{"paid", "don pay", "has paid"}, Not: []string{"i paid", "we paid", "i have paid", "we have paid",
		"i don pay", "we don pay", "i just paid", "we just paid", "i already paid", "we already paid", "i've paid", "we've paid"},
		Who: "who", WhoIs: customers, Needs: []string{"who", "amount"}},
	"owe.send": {Words: []string{"balance", "what she owes", "what he owes", "what they owe"}, Weight: 3, Who: "who", WhoIs: customers,
		Needs: []string{"who"}},
	"money.spent": {Words: []string{"spent", "spend", "spending"}, After: map[string][]string{"what": {"on", "for"}}, Needs: []string{"amount"}},
	"money.cash":  {Words: []string{"cash in", "cash out"}, Weight: 2, Needs: []string{"amount"}},
	// Bookings (phase 4): moved, cancelled, a day off, in the owner's words;
	// the booking found by its customer's name or its time.
	"bookings.move": {Words: []string{"move", "shift", "reschedule", "push", "change"}, Also: bookingWords, Weight: 2, When: "when", Booking: true,
		Needs: []string{"when"}},
	"bookings.cancel": {Words: []string{"cancel"}, Also: bookingWords, Weight: 2, Booking: true},
	"bookings.off": {Words: []string{"day off", "i'm off", "i am off", "off on", "won't be working", "will not be working", "not working on",
		"we're closed", "we are closed", "closed on", "no bookings on", "won't work"}, Weight: 2, Day: "day", Needs: []string{"day"}},
	// Things (phase 4): a sale, stock that came in, a count corrected.
	"sales.sell": {Words: []string{"sold", "sell", "sale", "selling", "don sell"}, Weight: 1, Items: "what", Money: "amount", Total: true, Credit: "paid",
		Asks: []string{"amount", "paid"},
		Not:  []string{"how much", "sold out", "do you sell", "what did", "how many", "how did", "show", "today's sales", "sales today", "price", "prices"}, Needs: []string{"what"}},
	"stock.add": {Words: []string{"came in", "come in", "arrived", "received", "restocked", "restock", "stock in", "supplied"}, Weight: 1,
		Items: "what", Money: "cost", MoneyCue: []string{"each", "per", "@", "at"}, Not: []string{"how many", "has it"}, Needs: []string{"what"}},
	"stock.adjust": {Words: []string{"spoilt", "spoiled", "spoil", "damaged", "expired", "missing", "stolen", "broken", "got lost"}, Weight: 1,
		One: "item", By: "by", Needs: []string{"item"}, Said: map[string]map[string][]string{
			"why": {"spoilt": {"spoilt", "spoiled", "spoil", "damaged", "expired", "broken"}, "missing": {"missing", "stolen", "got lost"}}}},
	// The business's own (phase 3, the rest): its riders, orders, stock,
	// products, team and saved things, by their names.
	"stock.one": {Words: []string{"how many", "left", "remaining", "remain", "in stock", "do we have", "do i have", "we get", "stock of", "count of"},
		Asked: true, Not: []string{"sold", "sell", "sale", "spent", "spend", "owe", "owes", "owing", "made", "paid", "pay", "price", "cost", "costs",
			"missing", "spoilt", "booking", "bookings", "order", "orders", "deliveries", "customers", "today", "this week"},
		Needs: []string{"item"}},
	// Today's money, asked (§27): "how much came in today?", "what did we
	// make today?".
	"sales.today": {Words: []string{"came in today", "come in today", "made today", "make today", "today's sales", "todays sales",
		"sales today", "sales for today", "money today", "sold today"}, Asked: true, OnlyAsked: true, Weight: 2,
		Not: []string{"how many", "spent", "spend", "owe", "owes"}},
	"riders.give": {Words: []string{"give", "send", "assign", "hand", "dispatch", "pass"}, Weight: 2, Ref: "ref", Needs: []string{"ref"},
		Not: []string{"back"}, NoMoney: true},
	"riders.back": {Words: []string{"release", "take back", "take it back", "collect it back", "unassign", "back"}, Weight: 2, Ref: "ref",
		Also: []string{"release", "take", "collect", "unassign"}, Needs: []string{"ref"}},
	"orders.move": {Words: []string{"ready", "delivered", "mark"}, Weight: 1, Ref: "ref", Needs: []string{"ref", "to"}, RefState: true,
		Not:  []string{"will be", "go be", "complained", "complain", "complaint", "late", "not yet"},
		Said: map[string]map[string][]string{"to": {"ready": {"ready"}, "delivered": {"delivered"}}}},
	"orders.one": {Words: []string{"order", "where is", "where's", "status", "check", "track", "find", "paid"}, Asked: true, Ref: "ref",
		// Said paid ("TK-A1B2C3 has paid", "mark it as paid") is orders.paid;
		// asked ("has TK-A1B2C3 been paid?") is still the order shown.
		Not: []string{"don pay", "has paid", "have paid", "as paid", "paid in", "paid by", "paid cash", "paid with", "paid for"}, Needs: []string{"ref"}},
	// An order paid, by its number ("mark TK-A1B2C3 as paid", the
	// tester's; chat_order_paid.go): how it was paid asked when not said.
	"orders.paid": {Words: []string{"paid", "don pay", "has paid", "have paid"}, Weight: 2, Ref: "ref", NoMoney: true,
		Not: []string{"how much", "who paid", "has it been paid", "is it paid"}, Needs: []string{"ref"},
		Said: map[string]map[string][]string{"how": {"cash": {"cash"}, "transfer": {"transfer", "transferred", "bank"}}}},
	"products.price": {Words: []string{"price", "costs", "cost"}, Weight: 1,
		Also: []string{"change", "new", "now", "set", "make", "increase", "reduce", "raise", "drop", "update", "to"},
		Not: []string{"price list", "prices", "how much", "sold", "sell", "market", "went up", "gone up", "go up", "went down", "gone down",
			"for the price of"}, PriceSaid: true, Needs: []string{"name", "price"}},
	"products.hide": {Words: []string{"hide", "unhide", "take off", "put back", "bring back"}, Weight: 1, Not: []string{"stock", "count"},
		Needs: []string{"do", "name"}, Said: map[string]map[string][]string{"do": {"hide": {"hide", "take off"}, "show": {"unhide", "put back", "bring back"}}}},
	"staff.give": {Words: []string{"tell", "ask", "remind", "get"}, Weight: 1, Who: "who", WhoIs: []string{knownStaff}, WhoOnly: true, WhoNext: true,
		After: map[string][]string{"what": {"to"}}, AfterAll: true, Needs: []string{"who", "what"}},
	"saved.ask": {Words: []string{"what's", "what is", "whats", "wetin be", "wetin", "tell me"}, Asked: true, NoAt: true, Detail: "what",
		Needs: []string{"name"}},
	// Suppliers, by their names: a payment made to one, an order to one.
	// The owner paying a supplier: the supplier said after "paid" ("I
	// paid Dangote"), never a supplier paying the owner back.
	"buying.pay": {Words: []string{"paid", "settled", "don pay", "have paid", "has paid"}, Weight: 1, Who: "who", WhoIs: []string{knownSupplier},
		Not:     []string{"paid me", "paid us", "pay me", "pay us", "refund", "refunded", "back"},
		WhoOnly: true, WhoAfter: true, Needs: []string{"who", "amount"},
		Said: map[string]map[string][]string{"how": {"cash": {"cash"}, "transfer": {"transfer", "transferred"}}}},
	"buying.order": {Words: []string{"order", "reorder", "restock", "buy"}, Also: []string{"from"}, Weight: 1, Who: "who",
		WhoIs: []string{knownSupplier}, WhoOnly: true, Needs: []string{"who"}},
	"saved.remind": {Words: []string{"remind me"}, Weight: 1, NoAt: true, Needs: []string{"name"}},
}

// customers are the kinds a customer's name is found among: the book's.
var customers = []string{knownCustomer}

// knownKinds are the business's own things that fill a field of a kind.
var knownKinds = map[string][]string{
	"payee":   {"payee"},
	"saved":   {"payee", "person", "place", "saved"},
	"rider":   {knownRider},
	"product": {knownProduct, knownItem},
	"item":    {knownItem, knownProduct},
}

// engineField is an action's field as the engine reads it: the kind of
// entity that fills it, if any.
func engineField(a chatAction, fl chatField) (understanding.Field, bool) {
	in := chatIntents[a.ID]
	fd := understanding.Field{Name: fl.Key, Required: !fl.Optional, Choices: fl.Choices, Known: knownKinds[fl.Kind]}
	switch {
	case fl.Key == in.Who && in.Who != "":
		fd.Kind = understanding.KindName
	case fl.Kind == "choice" && slices.Contains(fl.Choices, "stock bought"):
		// What a payment is for: read from "for …".
		fd.Kind = understanding.KindPurpose
	default:
		k, ok := fieldKinds[fl.Kind]
		// Riders and products are not passed in yet: not read.
		if !ok || k == understanding.KindKnown && fd.Known == nil {
			return understanding.Field{}, false
		}
		fd.Kind = k
	}
	fd.Anchor = fd.Kind == understanding.KindAccount
	return fd, true
}

// engineFrame is an action as the engine's frame, with its fields' kinds.
func engineFrame(a chatAction) understanding.Frame {
	f := understanding.Frame{Type: a.ID}
	for _, fl := range a.Fields {
		if fd, ok := engineField(a, fl); ok {
			f.Fields = append(f.Fields, fd)
		}
	}
	return f
}

// engineReading is what the engine makes of a message among the person's
// actions.
type engineReading struct {
	// Action is the one action the words say; "" when none, or two as
	// likely (Others).
	Action string
	Others []string
	// Values are its values, as its fields take them; Missing its needed
	// fields not read; Unsure those read in doubt.
	Values  map[string]string
	Missing []string
	Unsure  []string
	// Sure: every value it needs read, none in doubt: done with no model.
	Sure bool
	// conf is how sure its values are, at the least.
	conf float64
	// forwarded: someone else's words, sent on; never done by the engine.
	forwarded bool
	an        *understanding.Analysis
	// known are the person's own things read for the message, of the
	// business's kinds knownKinds: the model's answer is checked against
	// them with no second read.
	known      []understanding.Known
	knownKinds []string
}

// engineSaid are the actions whose words the message says as meant,
// whether or not their values are read: what a question asks is only
// what shows something; an action's other words said too (Also), an
// order's reference, no "@" for the saved things' own words, no "not", no
// money to the owner. Read before anything of the business's is looked
// up, so only the kinds these actions take are.
func engineSaid(an *understanding.Analysis, actions []chatAction) []chatAction {
	var said []chatAction
	// "Should I pay Chidi 5k?", "what is Ada's balance?": asked, not
	// told; the model or the menus answer it. Only what shows something
	// is read when asked ("how many indomie do we have?").
	asked := isQuestion(an.Text)
	for _, a := range actions {
		in, ok := chatIntents[a.ID]
		if !ok || !an.Says(in.Words...) || an.Says(in.Not...) || asked && !in.Asked || !asked && in.OnlyAsked {
			continue
		}
		if len(in.Also) > 0 && !an.Says(in.Also...) {
			continue
		}
		if in.Ref != "" && len(orderRefSpans(an.Text)) == 0 {
			// An order's action with no order said ("send me 5k").
			continue
		}
		if in.RefState && !refStateSaid(an.Text) {
			// "TK-A1B2C3 will be ready tomorrow": said of it, not a change.
			continue
		}
		if in.NoMoney && moneySaid(an) > 0 {
			// "send 5k to Kunle for TK-A1B2C3": money, not a rider.
			continue
		}
		if in.NoAt && strings.Contains(an.Text, "@") {
			// "what is @mum's phone?": the saved things' own words read it.
			continue
		}
		if a.ID == "owe.add" && iOwe(an.Text) {
			// "We owe Bisi 40,000": the business's debt, never Bisi's.
			continue
		}
		if a.ID == "stock.add" {
			// "Received 50,000 from Bisi": money, never goods.
			if _, _, _, ok := moneyFrom(an.Text); ok {
				continue
			}
		}
		if saidNot(an, in.Words) || in.WhoAt && saidNot(an, []string{"send", "make", "create", "raise"}) {
			// "Don't pay Chidi", "Ada hasn't paid", "don't send a 50k
			// invoice to @ade": not this.
			continue
		}
		if in.Pays && paysOwner(an, in.Words) {
			// "Chidi should send me 5k": money to the owner, not from them.
			continue
		}
		said = append(said, a)
	}
	return said
}

// engineRead reads a message for the person's actions (those they may
// use), with the business's own things.
func engineRead(text string, actions []chatAction, opt understanding.Options) engineReading {
	an := understanding.Read(text, opt)
	out := engineReading{an: an}
	type cand struct {
		a      chatAction
		values map[string]string
		miss   []string
		unsure []string
		conf   float64
		weight int
	}
	var cands []cand
	// said are the actions whose words are said as meant, whether or not
	// their values are read.
	said := engineSaid(an, actions)
	for _, a := range said {
		in := chatIntents[a.ID]
		values, miss, unsure, conf := engineValues(an, a)
		needed := true
		for _, n := range in.Needs {
			if values[n] == "" && !slices.Contains(unsure, n) {
				needed = false
			}
		}
		if !needed {
			continue
		}
		cands = append(cands, cand{a, values, miss, unsure, conf, in.Weight})
	}
	if len(cands) == 0 {
		return out
	}
	// The weightiest words, then the fullest reading; two as good: neither.
	better := func(x, y cand) int {
		if x.weight != y.weight {
			return y.weight - x.weight
		}
		return len(x.miss) - len(y.miss)
	}
	slices.SortStableFunc(cands, better)
	if len(cands) > 1 && better(cands[0], cands[1]) == 0 {
		for _, c := range cands {
			if better(c, cands[0]) == 0 {
				out.Others = append(out.Others, c.a.ID)
			}
		}
		return out
	}
	best := cands[0]
	// Words of a weightier action said, though its values were not all
	// read ("send Chidi an invoice for 5k": an invoice, not a payment):
	// that action, asked for the rest; never the lighter one done. Only a
	// word weightier by two or more says so (an invoice, a balance, a
	// booking): "Funke has paid 3,000 transfer" is not a payment to make.
	var heavier []chatAction
	top := best.weight
	for _, a := range said {
		in := chatIntents[a.ID]
		if in.Weight < best.weight+2 || !saysOwn(an, in.Words, chatIntents[best.a.ID].Words) {
			continue
		}
		switch {
		case in.Weight > top:
			heavier, top = []chatAction{a}, in.Weight
		case in.Weight == top:
			heavier = append(heavier, a)
		}
	}
	switch {
	case len(heavier) > 1:
		for _, a := range heavier {
			out.Others = append(out.Others, a.ID)
		}
		return out
	case len(heavier) == 1:
		values, miss, unsure, conf := engineValues(an, heavier[0])
		out.Action, out.Values, out.Missing, out.Unsure, out.conf = heavier[0].ID, values, miss, unsure, conf
		return out
	}
	out.Action, out.Values, out.Missing, out.Unsure, out.conf = best.a.ID, best.values, best.miss, best.unsure, best.conf
	// What the action's command asks for or fills by itself is not missing
	// to the engine (a sale's amount from the catalogue's prices).
	if asks := chatIntents[best.a.ID].Asks; len(asks) > 0 {
		best.miss = slices.DeleteFunc(slices.Clone(best.miss), func(m string) bool { return slices.Contains(asks, m) })
	}
	// The action's own words say what its values are ("Ada paid 2,000
	// cash": the money is what was paid), so a value read at the readers'
	// least (0.5: money with no naira, a name left over) is enough, when
	// it is the only one of its kind.
	out.Sure = len(best.miss) == 0 && len(best.unsure) == 0 && best.conf >= 0.5
	return out
}

// saysOwn reports whether the message says one of an action's words that
// another's are not ("invoice" beside "send"; "send" says both payments).
func saysOwn(an *understanding.Analysis, words, others []string) bool {
	for _, w := range words {
		if !slices.Contains(others, w) && an.Says(w) {
			return true
		}
	}
	return false
}

// notWords, said up to four words before an action's word, say it is
// not meant: "don't pay Chidi", "Ada hasn't paid", "I didn't sell", "I'm
// not off"; Hausa kar, kada, ban ("kar ka biya"), Igbo ejela and the
// other e…la forms ("ejela nye"). notNext only right before it, or with
// one helper word between: Pidgin "no send", "I no go pay", Yoruba "má
// san", "má ṣe san". The words of Hausa, Igbo and Yoruba are drafts.
var (
	notWords = map[string]bool{"don't": true, "dont": true, "never": true, "not": true, "didn't": true, "didnt": true, "hasn't": true,
		"hasnt": true, "haven't": true, "havent": true, "wasn't": true, "wasnt": true, "won't": true, "wont": true, "can't": true,
		"cant": true, "cannot": true, "shouldn't": true, "shouldnt": true, "doesn't": true, "doesnt": true, "isn't": true, "stop": true,
		"cancel": true, "kar": true, "kada": true, "ban": true, "bai": true, "ejela": true, "enyela": true, "ezitela": true,
		"ezigala": true, "ezila": true, "akwula": true, "anaghi": true}
	notNext    = map[string]bool{"no": true, "ma": true}
	notHelpers = map[string]bool{"go": true, "fit": true, "dey": true, "se": true, "ka": true, "ki": true}
)

// saidNot reports whether one of the words is said with a word of not
// before it in its clause; an order's reference counts as one word ("I
// don't want TK-A1B2C3 marked ready").
func saidNot(an *understanding.Analysis, words []string) bool {
	refs := orderRefSpans(an.Text)
	inRef := func(w understanding.Word) int {
		for i, m := range refs {
			if w.Span.Start >= m[0] && w.Span.End <= m[1] {
				return i
			}
		}
		return -1
	}
	for _, s := range an.Saying(16, words...) {
		var before []understanding.Word
		last := -1
		for _, w := range s.Before {
			r := inRef(w)
			if r >= 0 && r == last {
				continue
			}
			last = r
			before = append(before, w)
		}
		for i, w := range before[:min(len(before), 4)] {
			if notWords[w.Fold] || notNext[w.Fold] && (i == 0 || i == 1 && notHelpers[s.Before[0].Fold]) {
				return true
			}
		}
	}
	return false
}

// toOwner are the words for the owner as the one paid: "send me", Igbo
// "nye m", Yoruba "san mi", Hausa "min", "mana", Igbo "anyi" (us).
var toOwner = map[string]bool{"me": true, "m": true, "us": true, "mi": true, "min": true, "mini": true, "mana": true, "anyi": true}

// othersPay are the words between a payer named and the word of paying
// when someone else is to pay ("Chidi should send", "tell Chidi to pay").
var othersPay = map[string]bool{"should": true, "go": true, "to": true, "will": true, "must": true, "shall": true, "would": true,
	"has": true, "have": true, "need": true, "needs": true, "wan": true, "fit": true}

// paysOwner reports whether a word of paying says money to the owner,
// not from them: "send me 5k", "nye m 5k", "send 5k to me", "Chidi
// should send 5k".
func paysOwner(an *understanding.Analysis, words []string) bool {
	for _, s := range an.Saying(6, words...) {
		if len(s.After) > 0 && toOwner[s.After[0].Fold] {
			return true
		}
		for i := 0; i+1 < len(s.After); i++ {
			if s.After[i].Fold == "to" && toOwner[s.After[i+1].Fold] && s.After[i+1].Fold != "m" {
				return true
			}
		}
		if len(s.Before) >= 2 && othersPay[s.Before[0].Fold] && saysName(an, s.Before[1]) {
			return true
		}
	}
	return false
}

// saysName reports whether a word is part of a name the message says: a
// person's name read, or one of the business's own things.
func saysName(an *understanding.Analysis, w understanding.Word) bool {
	for _, k := range []understanding.Kind{understanding.KindName, understanding.KindKnown} {
		for _, e := range an.All(k) {
			if w.Span.Start >= e.Span.Start && w.Span.End <= e.Span.End {
				return true
			}
		}
	}
	return slices.ContainsFunc(an.NameRuns(), func(r string) bool { return wordIn(r, w.Text) })
}

// wordIn reports whether words are in a run of words, as whole words,
// case and a possessive aside.
func wordIn(run, words string) bool {
	norm := func(s string) string {
		return " " + strings.ToLower(strings.Join(strings.Fields(noPossessive(s)), " ")) + " "
	}
	w := strings.TrimSpace(norm(words))
	return w != "" && strings.Contains(norm(run), " "+w+" ")
}

// writtenIn reports whether a name is written word for word in the
// message and is none of the action's own words ("invoice", "owes").
func writtenIn(text, name string, actionWords []string) bool {
	name = strings.TrimPrefix(strings.TrimSpace(name), "@")
	if name == "" || !wordIn(text, name) {
		return false
	}
	return !slices.ContainsFunc(actionWords, func(w string) bool { return strings.EqualFold(strings.TrimSpace(w), noPossessive(name)) })
}

// noPossessive is a name without the 's people put after it ("Ada's
// balance": Ada).
func noPossessive(s string) string {
	s = strings.TrimSpace(s)
	for _, cut := range []string{"'s", "’s", "'S"} {
		if t := strings.TrimSuffix(s, cut); t != s {
			return strings.TrimSpace(t)
		}
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(s, "'"), "’"))
}

// questionWords start a question.
var questionWords = map[string]bool{"how": true, "what": true, "which": true, "when": true, "where": true, "who": true, "why": true,
	"is": true, "are": true, "do": true, "does": true, "did": true, "has": true, "have": true, "should": true, "shall": true,
	"was": true, "were": true}

// requestWords start a polite request as often as a question ("can you
// move Ada's booking to Saturday?").
var requestWords = map[string]bool{"can": true, "could": true, "will": true, "would": true}

// pleaseWords may come first in a request ("pls can you…").
var pleaseWords = map[string]bool{"pls": true, "please": true, "plz": true, "abeg": true, "biko": true, "kindly": true}

// isQuestion reports whether a message asks something: it starts with a
// question word, or ends with "?"; never "can you…", a request, nor "do
// not…", which says not to.
func isQuestion(text string) bool {
	f := strings.Fields(strings.ToLower(strings.TrimSpace(text)))
	for i := range f {
		f[i] = strings.Trim(f[i], ",.!?")
	}
	for len(f) > 0 && pleaseWords[f[0]] {
		f = f[1:]
	}
	if len(f) == 0 {
		return false
	}
	if requestWords[f[0]] && len(f) > 1 && (f[1] == "you" || f[1] == "u" || f[1] == "una") {
		return false
	}
	if f[0] == "do" && len(f) > 1 && f[1] == "not" {
		return false
	}
	return questionWords[f[0]] || strings.HasSuffix(strings.TrimSpace(text), "?")
}

// engineValues are an action's values the analysis gives, as its fields
// take them; its needed fields not read, those in doubt, and how sure.
func engineValues(an *understanding.Analysis, a chatAction) (map[string]string, []string, []string, float64) {
	in := chatIntents[a.ID]
	f := engineFrame(a)
	r := an.Fill(f)
	values := map[string]string{}
	conf := 1.0
	preset, unsure := itemValues(an, in)
	unsure = append(unsure, r.Unsure...)
	doubt := func(key string) {
		if !slices.Contains(unsure, key) {
			unsure = append(unsure, key)
		}
	}
	if in.WhoAt {
		if at, some := whoAt(an, in); some {
			preset[in.Who] = at
		}
	}
	for _, fl := range a.Fields {
		if v, ok := preset[fl.Key]; ok {
			if v != "" {
				values[fl.Key] = v
			}
			continue
		}
		v, ok := r.Values[fl.Key]
		if fl.Key == in.Who && in.Who != "" && len(in.WhoIs) > 0 {
			// One of the business's own people the words name, as they
			// write them ("Mama Tunde" in the book, Tunde on the team).
			var cues []string
			for _, cs := range in.After {
				cues = append(cues, cs...)
			}
			if e, said, found := knownOneBefore(an, in.WhoIs, cues); found && whoPlaced(an, in, e) {
				values[fl.Key] = said
				if in.WhoNext && in.After != nil {
					// What they are to do: all after "<name> to".
					for key := range in.After {
						if w := an.Rest(said + " to"); w != "" {
							preset[key] = w
						}
					}
				}
				conf = min(conf, e.Confidence)
				if e.How == "known-fuzzy" {
					doubt(fl.Key)
				}
				continue
			}
			if in.WhoOnly {
				continue
			}
		}
		switch {
		case fl.Kind == "money" && in.PriceSaid:
			// "now costs 3000", "price to 2,800": the one amount said, as
			// money, right after the word that says it is the price; never
			// a lone small number ("now costs 3", "2 plates for the price
			// of 1").
			if all := an.All(understanding.KindAmount); len(all) == 1 && priceSaid(an, all[0]) {
				if kobo, err := strconv.ParseInt(all[0].Value, 10, 64); err == nil && kobo > 0 {
					values[fl.Key] = nairaWords(kobo)
					conf = min(conf, 0.5)
				}
			}
			continue
		case in.After[fl.Key] != nil && !ok:
			w := an.After(6, in.After[fl.Key]...)
			if in.AfterAll {
				w = an.Rest(in.After[fl.Key]...)
			}
			if strings.HasPrefix(preset[in.Who], "@") {
				// "for cleaning to @ade": what it is for ends before the to.
				w = strings.TrimSpace(strings.TrimSuffix(w, " to"))
			}
			if w != "" {
				values[fl.Key] = w
				conf = min(conf, 0.7)
			}
			continue
		case fl.Key == in.Who && in.Who != "" && (!ok || v.Value == ""):
			// A name no reader placed, written as one ("remind Ngozi of
			// what she owes"): one, or none.
			if runs := an.NameRuns(append(in.Words, "remind", "tell", "make", "record", "write")...); len(runs) == 1 {
				values[fl.Key] = noPossessive(runs[0])
				conf = min(conf, 0.5)
			}
			continue
		case !ok || v.Value == "":
			continue
		case fl.Key == in.Who && in.Who != "":
			v.Value = noPossessive(an.TitleBefore(v.Value, v.Span))
		}
		if v.How == "known-fuzzy" {
			// One of the person's saved things one letter off ("pay emeke"
			// for @emeka): read, never sure.
			doubt(fl.Key)
		}
		conf = min(conf, v.Confidence)
		val := v.Value
		switch fl.Kind {
		case "money":
			val = nairaWords(v.Kobo)
			if moneySaid(an) > 1 {
				// "5k or 10k", "50k, sorry I mean 5k": which is meant is
				// for the model, or the person, to say.
				doubt(fl.Key)
			}
		case "choice":
			if fd, _ := engineField(a, fl); fd.Kind == understanding.KindPurpose {
				p, other, note := readPurpose(v.Value)
				val = paymentPurposeWords(p)
				if p == "other" {
					note = strings.TrimSpace(other + " " + note)
				}
				if purposeNote(note) && slices.ContainsFunc(a.Fields, func(x chatField) bool { return x.Key == "note" }) && values["note"] == "" {
					values["note"] = note
				}
				if !slices.Contains(fl.Choices, val) {
					continue
				}
			}
		}
		values[fl.Key] = val
	}
	if in.Detail != "" && values[in.Detail] == "" {
		// What is asked of a saved thing, by the words about it.
		if name, ok := r.Values["name"]; ok && name.Value != "" {
			if d := savedDetail(an, name); d != "" {
				values[in.Detail] = d
			}
		}
	}
	var miss []string
	for _, fl := range a.Fields {
		if !fl.Optional && values[fl.Key] == "" {
			miss = append(miss, fl.Key)
		}
	}
	return values, miss, unsure, conf
}

var (
	// whoAtRe is a saved thing's name where words send something: "to
	// @ade", "for @ade", "send @ade", "invoice @ade".
	whoAtRe = regexp.MustCompile(`(?i)\b(to|for|send|give|invoice|bill|make|write|raise|create)\s+(@[a-z0-9][a-z0-9_-]{0,31})\b`)
	// whoAtMoreRe is a second word of a name right after it, as a linked
	// business's or a customer's has ("@Dangote Stores"), or what is theirs
	// ("@ade's trip"): not a saved thing's name by itself.
	whoAtMoreRe = regexp.MustCompile(`^(?:['’]s\b|[ \t]+\p{Lu}\p{Ll})`)
)

// whoAt is the saved name ("@ade") the words send something to; false
// when they name none so, and "" with true when they name two, to be
// asked. "for @ade" counts only when no "to" or verb names another ("a 50k
// invoice to Bisi for the trip with @ade" is Bisi's).
func whoAt(an *understanding.Analysis, in chatIntent) (string, bool) {
	var sent, meant []string
	for _, m := range whoAtRe.FindAllStringSubmatchIndex(an.Text, -1) {
		if whoAtMoreRe.MatchString(an.Text[m[5]:]) {
			return "", false
		}
		name := an.Text[m[4]:m[5]]
		if strings.EqualFold(an.Text[m[2]:m[3]], "for") {
			meant = append(meant, name)
		} else {
			sent = append(sent, name)
		}
	}
	if len(sent) == 0 && len(meant) > 0 {
		// Another named in the words is who it is for.
		if _, _, found := knownOneBefore(an, in.WhoIs, nil); found {
			return "", false
		}
		sent = meant
	}
	if len(sent) == 0 {
		return "", false
	}
	for _, n := range sent[1:] {
		if !strings.EqualFold(n, sent[0]) {
			return "", true
		}
	}
	return sent[0], true
}

// moneySaid is how many amounts of money the message says.
func moneySaid(an *understanding.Analysis) int {
	n := 0
	for _, e := range an.All(understanding.KindAmount) {
		if e.Confidence >= 0.5 {
			n++
		}
	}
	return n
}

// whoPlaced reports whether one of the business's own the message names
// is where the action's words want them (WhoAfter, WhoNext).
func whoPlaced(an *understanding.Analysis, in chatIntent, e understanding.Entity) bool {
	if in.WhoAfter && !slices.ContainsFunc(an.Saying(0, in.Words...), func(s understanding.Said) bool { return s.Span.End <= e.Span.Start }) {
		// "Dangote paid me 50k": the supplier paid, not paid.
		return false
	}
	if !in.WhoNext {
		return true
	}
	// "tell Tunde to…": the name right after the word (a please between at
	// most), never theirs ("tell Tunde's wife to…"), and "to" right after.
	written := an.Text[e.Span.Start:e.Span.End]
	rest := an.Text[e.Span.End:]
	if noPossessive(written) != strings.TrimSpace(written) || strings.HasPrefix(rest, "'") || strings.HasPrefix(rest, "’") {
		return false
	}
	if after := an.Beside(e.Span, 1).After; len(after) == 0 || after[0].Fold != "to" {
		return false
	}
	for _, s := range an.Saying(2, in.Words...) {
		next := s.After
		if len(next) > 0 && pleaseWords[next[0].Fold] {
			next = next[1:]
		}
		if len(next) > 0 && next[0].Span.Start == e.Span.Start {
			return true
		}
	}
	return false
}

// priceWords say the money right after them is a price ("costs 3000",
// "price to 2,800", "at ₦2,500").
var priceWords = map[string]bool{"to": true, "costs": true, "cost": true, "price": true, "at": true}

// priceSaid reports whether an amount is said as a price: right after a
// word of price, written as money (₦ or N before it, k or m after it, or
// three digits or more), never a lone small number ("now costs 3").
func priceSaid(an *understanding.Analysis, m understanding.Entity) bool {
	written := strings.TrimSpace(an.Text[m.Span.Start:m.Span.End])
	low := strings.ToLower(written)
	digits := 0
	for _, r := range written {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	money := digits >= 3 || strings.ContainsAny(written, "₦#") || strings.HasPrefix(low, "n") ||
		strings.HasSuffix(low, "k") || strings.HasSuffix(low, "m")
	if !money {
		return false
	}
	before := an.Beside(m.Span, 2).Before
	if len(before) > 0 && (before[0].Text == "₦" || before[0].Text == "#" || before[0].Fold == "n") {
		before = before[1:]
	}
	return len(before) > 0 && priceWords[before[0].Fold]
}

// noteFiller are words that say nothing of what a payment is for ("for
// delivery o", "for delivery and 3k…").
var noteFiller = map[string]bool{"and": true, "the": true, "for": true, "with": true, "then": true, "also": true, "now": true, "abeg": true,
	"please": true, "pls": true, "sha": true, "too": true, "thanks": true, "but": true, "plus": true, "biko": true, "jare": true, "oo": true,
	"ooo": true, "oh": true, "pay": true, "send": true, "him": true, "her": true, "them": true, "today": true}

// purposeNote reports whether words after a payment's purpose read as more
// of what it is for, not a stray word.
func purposeNote(note string) bool {
	for _, w := range strings.Fields(strings.ToLower(note)) {
		w = strings.Trim(w, ",.!?;:")
		if len([]rune(w)) >= 3 && !noteFiller[w] {
			return true
		}
	}
	return false
}

// eachWords after money say it is for one of the things ("45,000 each",
// "45k per bag", "45k a bag"); before it, "@ 45k", "each at 45k".
var (
	eachAfter  = map[string]bool{"each": true, "per": true, "apiece": true}
	eachBefore = map[string]bool{"@": true, "each": true, "per": true}
	eachUnits  = map[string]bool{"piece": true, "one": true, "bag": true, "carton": true, "crate": true, "pack": true, "packet": true,
		"tin": true, "bottle": true, "box": true, "sachet": true, "dozen": true, "kg": true, "kilo": true, "litre": true, "tuber": true,
		"basket": true, "keg": true, "plate": true, "unit": true, "set": true, "pair": true, "roll": true, "yard": true, "tray": true, "sack": true}
)

// forEach reports whether money said is for one of the things, not all.
func forEach(an *understanding.Analysis, sp understanding.Span) bool {
	b := an.Beside(sp, 2)
	if len(b.After) > 0 && eachAfter[b.After[0].Fold] {
		return true
	}
	if len(b.After) > 1 && (b.After[0].Fold == "a" || b.After[0].Fold == "one") && eachUnits[strings.TrimSuffix(b.After[1].Fold, "s")] {
		return true
	}
	for _, w := range b.Before {
		if eachBefore[w.Fold] || w.Text == "@" {
			return true
		}
	}
	return false
}

var (
	// smallPriceRe is a price too small to be read as money by itself, where
	// a sale's price goes: "for 45 cash", "45 cash", "for 45 on credit to Bisi".
	smallPriceRe = regexp.MustCompile(`(?i)\b(for\s+|at\s+)?(\d{1,2})(?:\s+each)?(?:(?:\s+(?:to|for)\s+[^\d]{1,60}?)?[\s,]+(?:in\s+|by\s+|on\s+|with\s+)?(cash|transfer|pos|card|credit(?:\s+(?:to|for)\s+[^\d]{1,60})?))?[\s.!]*$`)
	smallEach    = regexp.MustCompile(`(?i)\d\s+each\b`)
)

// smallPrice is a sale's price of under ₦100 as said, in naira; 0 for
// none. Never dropped: the item's own price would be recorded in its
// place, and what was said lost ("I sold 1 bag of rice for 45 cash" was
// ₦45,000). Said with no "for" ("1 iphone 13 cash") it may be the
// thing's name: not sure, so asked.
func smallPrice(text string) (n int64, sure bool) {
	m := smallPriceRe.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil || m[1] == "" && m[3] == "" {
		return 0, false
	}
	n, _ = strconv.ParseInt(m[2], 10, 64)
	return n, m[1] != ""
}

// itemValues are an action's fields its things fill: the things listed,
// the one corrected and by how many, the money besides them, the words
// that say why; and those read in doubt. A field of these with nothing
// read is "" (not read by the frame either).
func itemValues(an *understanding.Analysis, in chatIntent) (map[string]string, []string) {
	out := map[string]string{}
	var unsure []string
	if in.When != "" || in.Day != "" {
		// The time said, as the booking commands read it: "2026-12-05
		// 11:00", or the day alone.
		for _, f := range []string{in.When, in.Day} {
			if f != "" {
				out[f] = ""
			}
		}
		if d, ok := an.Best(understanding.KindDate); ok {
			switch {
			case in.When != "" && len(d.Value) > 10:
				if at, err := time.Parse(time.RFC3339, d.Value); err == nil {
					out[in.When] = at.In(understanding.Lagos).Format("2006-01-02 15:04")
				}
			case in.Day != "":
				out[in.Day] = d.Value[:min(10, len(d.Value))]
			}
		}
	}
	if in.Ref != "" {
		// The order's reference: one said, as the order commands take it.
		out[in.Ref] = ""
		if refs := slices.Compact(slices.Sorted(slices.Values(orderRefs(an.Text)))); len(refs) == 1 {
			out[in.Ref] = refs[0]
		} else if len(refs) > 1 {
			unsure = append(unsure, in.Ref)
		}
	}
	if in.Items == "" && in.One == "" && in.Said == nil && in.Credit == "" {
		return out, unsure
	}
	var lines []understanding.ItemLine
	if in.Items != "" || in.One != "" {
		lines = an.Items(in.Words)
	}
	if in.Items != "" {
		var w []string
		for _, l := range lines {
			w = append(w, l.String())
		}
		out[in.Items] = strings.Join(w, ", ")
	}
	if in.One != "" {
		out[in.One], out[in.By] = "", ""
		if len(lines) == 1 {
			// By how many, in the unit said ("2 cartons indomie spoilt":
			// -2 carton), as the correction's words take it after the
			// number.
			n := max(lines[0].Quantity, 1)
			out[in.One], out[in.By] = lines[0].Name, strings.TrimSpace("-"+strconv.FormatInt(n, 10)+" "+lines[0].Unit)
		}
	}
	if in.Money != "" {
		out[in.Money] = ""
		if in.MoneyCue == nil || an.Says(in.MoneyCue...) {
			each, doubtful := an.MoneyByLine(lines)
			switch {
			case doubtful, each != nil && !in.Total:
				// Several amounts that do not pair with the lines ("2 rice
				// and 3 beans 5k 2k"), or a cost for each of several things
				// (one cost is kept): which is whose is asked.
				unsure = append(unsure, in.Money)
			case each != nil:
				// Each line its own ("2 rice 5k and 3 beans 2k"): the sale
				// is all of them; at so much each, times the line's count.
				var kobo int64
				for i, m := range each {
					k := m.Kobo
					if in.Total && forEach(an, m.Span) {
						k *= max(lines[i].Quantity, 1)
					}
					kobo += k
				}
				out[in.Money] = nairaWords(kobo)
			}
			if m, ok := an.MoneyBesides(lines); ok && each == nil && !doubtful {
				kobo := m.Kobo
				if in.Total && forEach(an, m.Span) {
					// "3 bags of rice at 45,000 each": 135,000 in all; of
					// several things, each one's is not known.
					if len(lines) == 1 {
						kobo *= max(lines[0].Quantity, 1)
					} else {
						kobo = 0
						unsure = append(unsure, in.Money)
					}
				}
				if kobo > 0 {
					out[in.Money] = nairaWords(kobo)
				}
			}
			if in.Total && out[in.Money] == "" && !slices.Contains(unsure, in.Money) {
				n, sure := smallPrice(an.Text)
				switch {
				case n > 0 && !sure:
					unsure = append(unsure, in.Money)
				case n > 0:
					if len(lines) == 1 && smallEach.MatchString(an.Text) {
						n *= max(lines[0].Quantity, 1)
					}
					out[in.Money] = nairaWords(n * 100)
				}
			}
		}
	}
	if in.Credit != "" && an.Says(creditWords...) {
		// On credit: to whom, as the words call them; no one named, who is
		// asked, never a sale for cash.
		out[in.Credit] = "credit"
		who := ""
		if n, ok := an.Best(understanding.KindName); ok && n.Confidence >= 0.5 {
			who = an.TitleBefore(n.Value, n.Span)
		} else if runs := an.NameRuns(append(in.Words, "credit", "account")...); len(runs) == 1 {
			who = runs[0]
		}
		// No one named: "credit" stays (never dropped for cash); the sale
		// command asks who it is to before anything is recorded.
		if who = noPossessive(who); who != "" {
			out[in.Credit] = "credit to " + who
		}
	}
	for field, byValue := range in.Said {
		// The one value whose words are said; two ("TK-A1B2C3 ready,
		// delivered by 5", "hide jollof, bring back fried rice"): which is
		// meant is asked, never one picked.
		var hits []string
		for v, words := range byValue {
			if an.Says(words...) {
				hits = append(hits, v)
			}
		}
		out[field] = ""
		switch len(hits) {
		case 1:
			out[field] = hits[0]
		case 0:
		default:
			unsure = append(unsure, field)
		}
	}
	return out, unsure
}

// chatKnown are the person's own things the engine may find by name: the
// saved things they reach (their own, not on a business's own app, and
// their business's), with a saved account's title and checked name as
// other names for it ("pay Chidi Okeke" is @chidi); and the business's
// own of these kinds.
func (s *Server) chatKnown(ctx context.Context, c *chat, kinds []string) []understanding.Known {
	if c.p == nil || c.p.UserID == uuid.Nil {
		return nil
	}
	business := s.businessKnown(ctx, c, kinds)
	var out []understanding.Known
	seen := map[string]bool{}
	read := func(o savedOwner) {
		err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
			where, owner := ownerWhere(o)
			rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` ORDER BY updated_at DESC LIMIT $2`, owner, maxSavedNamed)
			if err != nil {
				return err
			}
			defer rows.Close()
			var smarts []savedRow
			for rows.Next() {
				x, err := scanSaved(rows)
				if err != nil {
					return err
				}
				if seen[x.Name] {
					continue
				}
				seen[x.Name] = true
				if x.Kind == saved.KindSmart {
					smarts = append(smarts, x)
					continue
				}
				kind := map[string]string{saved.KindBankAccount: "payee", saved.KindPerson: "person", saved.KindPlace: "place"}[x.Kind]
				if kind == "" {
					kind = "saved"
				}
				k := understanding.Known{ID: x.Name, Kind: kind, Name: x.Name}
				for _, n := range []string{x.Title, deref(x.CheckedName)} {
					if n = strings.TrimSpace(n); n != "" && !strings.EqualFold(n, x.Name) {
						k.Nicknames = append(k.Nicknames, n)
					}
				}
				out = append(out, k)
			}
			if err := rows.Err(); err != nil {
				return err
			}
			rows.Close()
			// A Smarto is known as each kind its parts give (§6.6): "pay
			// adeyemi" a payee, "deliver to adeyemi" a place; the server
			// takes the part.
			var ids []uuid.UUID
			for _, x := range smarts {
				ids = append(ids, x.ID)
			}
			parts, err := partsOfTx(ctx, tx, ids)
			if err != nil {
				return err
			}
			for _, x := range smarts {
				kinds := map[string]bool{}
				for _, p := range parts[x.ID] {
					ep := p.enginePart()
					for need, kind := range map[string]string{saved.NeedAccount: "payee", saved.NeedPerson: "person", saved.NeedPlace: "place"} {
						if ep.Gives(need) && !kinds[kind] {
							kinds[kind] = true
							k := understanding.Known{ID: x.Name, Kind: kind, Name: x.Name}
							if t := strings.TrimSpace(x.Title); t != "" && !strings.EqualFold(t, x.Name) {
								k.Nicknames = append(k.Nicknames, t)
							}
							out = append(out, k)
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			s.Logger.Warn("chat understanding: reading saved things", "err", err)
		}
	}
	if !ownAppChat(c) {
		read(savedOwner{person: c.p.UserID, by: c.p.UserID})
	}
	if c.tenant.ID != uuid.Nil {
		read(savedOwner{tenant: c.tenant.ID, by: c.p.UserID})
	}
	return append(out, business...)
}

// chatActionsFor are every action the person may use here.
func (s *Server) chatActionsFor(ctx context.Context, c *chat) []chatAction {
	on := s.chatAreas(ctx, c)
	var out []chatAction
	for _, a := range chatActions {
		if s.mayAct(c, on, a) {
			out = append(out, a)
		}
	}
	return out
}

// waEngine reads a message no command recognised with the engine: an
// action it is sure of is done (true); else its reading is kept on the
// chat for the model's answer to stand beside (false).
func (s *Server) waEngine(ctx context.Context, c *chat, text string) (bool, error) {
	// Read once a message: the model first may have read it already.
	er := c.engine
	if er == nil || c.engineText != text {
		er = s.engineReadChat(ctx, c, text)
		c.engineText = text
	}
	if er == nil {
		return false, nil
	}
	c.engine = er
	if er.Action == "" || !er.Sure {
		return false, nil
	}
	s.Logger.Info("chat understanding: done by the engine", "action", er.Action)
	if a, ok := chatActionByID(er.Action); ok && itemsSelfConfirm[a.ID] && a.Make != nil {
		// Its command shows the things and asks Yes itself.
		s.actionUsed(ctx, c, a.ID)
		return true, s.waUnderstood(ctx, c, a.Make(er.Values))
	}
	return true, s.modelPicked(ctx, c, understand.Result{Kind: understand.Action, ID: er.Action, Values: er.Values})
}

// engineReadChat is the engine's reading of a message among the person's
// actions, with the business's own things; nil when its words say none of
// them. Nothing is done from it here.
func (s *Server) engineReadChat(ctx context.Context, c *chat, text string) *engineReading {
	if c.p == nil || strings.TrimSpace(text) == "" {
		return nil
	}
	actions := s.chatActionsFor(ctx, c)
	plain := understanding.Read(text, understanding.Options{})
	said := engineSaid(plain, actions)
	if len(said) == 0 {
		return nil
	}
	// The business's own names, of the kinds the actions said as meant
	// take: nothing is read for a question, a "don't", a word said
	// without the others its action needs.
	kinds := knownKindsFor(said)
	known := s.chatKnown(ctx, c, kinds)
	er := engineRead(text, actions, understanding.Options{Known: known})
	er.known, er.knownKinds = known, kinds
	if in := chatIntents[er.Action]; in.Booking && er.Values["ref"] == "" {
		// The booking the words point to, among the business's.
		if ref := s.findBooking(ctx, c, er.an, er.Action); ref != "" {
			er.Values["ref"] = ref
			er.Missing = slices.DeleteFunc(er.Missing, func(m string) bool { return m == "ref" })
			er.Sure = len(er.Missing) == 0 && len(er.Unsure) == 0 && er.conf >= 0.5
		}
	}
	if c.in.Forwarded {
		// Someone else's words sent on ("pay Chidi 5k" forwarded is not the
		// owner asking): never done from the engine's reading.
		er.Sure, er.forwarded = false, true
	}
	return &er
}

// waEngineRest does the engine's action when the model could not help: it
// asks for what the words did not give (false when the engine read none).
func (s *Server) waEngineRest(ctx context.Context, c *chat) (bool, error) {
	er := c.engine
	if er == nil || er.Action == "" || er.forwarded {
		return false, nil
	}
	c.engine = nil
	return true, s.modelPicked(ctx, c, understand.Result{Kind: understand.Action, ID: er.Action, Values: sureValues(er.Values, er.Unsure)})
}

// sureValues are values without those read in doubt, which are asked
// instead ("don't pay Chidi, pay Emeka 5k": who is asked, not Chidi).
func sureValues(values map[string]string, unsure []string) map[string]string {
	out := map[string]string{}
	for k, v := range values {
		if !slices.Contains(unsure, k) {
			out[k] = v
		}
	}
	return out
}

// groundModel checks the model's values for an action against the
// message (the engine's reading of it): a value of a field the engine
// reads must be one the message holds, in the form the field takes, or it
// is left out to be asked; a needed value the model left out that the
// engine read for the same action is added. Free words pass as they are.
// It answers the values and the fields refused.
func (s *Server) groundModel(ctx context.Context, c *chat, text string, a chatAction, given map[string]string) (map[string]string, []string) {
	kinds := knownKindsFor([]chatAction{a})
	if er := c.engine; er != nil && er.an != nil && !slices.ContainsFunc(kinds, func(k string) bool { return !slices.Contains(er.knownKinds, k) }) {
		// What the engine read for this message holds every kind the
		// action takes: not read again.
		return groundValues(er.an, a, given, er.known)
	}
	known := s.chatKnown(ctx, c, kinds)
	return groundValues(understanding.Read(text, understanding.Options{Known: known}), a, given, known)
}

// groundValues is groundModel on an analysis, with the person's saved
// things.
func groundValues(an *understanding.Analysis, a chatAction, given map[string]string, known []understanding.Known) (map[string]string, []string) {
	out := map[string]string{}
	var refused []string
	// What the engine read in doubt is never put in for the model's.
	read, _, unsure, _ := engineValues(an, a)
	mine := sureValues(read, unsure)
	for _, fl := range a.Fields {
		said := strings.TrimSpace(given[fl.Key])
		fd, reads := engineField(a, fl)
		if said == "" {
			if v := mine[fl.Key]; v != "" && reads {
				out[fl.Key] = v
			}
			continue
		}
		defer func(key string, fd understanding.Field) {
			// Refused: asked, never replaced by the engine's guess of who
			// (the model decides; the rules only check it: "Taskiem" in
			// what an invoice is for is never its customer). A value the
			// message says in one way only (its one amount) stands.
			if _, ok := out[key]; !ok && reads && mine[key] != "" && fd.Kind != understanding.KindName && fd.Kind != understanding.KindKnown {
				out[key] = mine[key]
			}
		}(fl.Key, fd)
		if !reads && fl.Kind != "choice" && an != nil && !numbersHeld(an, said) {
			// Free words with a number the message does not hold (an
			// order's number, a note with an amount or an account): never
			// the model's own, asked instead. Words may be the model's
			// ("wetin be mama number": phone).
			refused = append(refused, fl.Key)
			continue
		}
		if !reads || fd.Kind == understanding.KindPurpose || fd.Kind == understanding.KindChoice {
			out[fl.Key] = said
			continue
		}
		if fd.Kind == understanding.KindKnown {
			// One of the person's saved things of the field's kinds, though
			// the message may call it otherwise ("wetin be mama number?" is
			// @mum): never a thing they do not have.
			// A payee is paid only when the message names it, by its name,
			// a nickname or one letter off ("send 5k to my guy" is not
			// @emeka, "pay Ada" not @adaeze).
			name := strings.TrimPrefix(said, "@")
			if fl.Kind != "payee" && fl.Kind != "saved" {
				// A rider, a product, a thing counted: the business's own,
				// by its name or one the message names ("Musa" is Musa
				// Bello); the list not read, as the model said.
				if id, ok := businessThing(an, known, fd.Known, name); ok {
					out[fl.Key] = id
				} else {
					refused = append(refused, fl.Key)
				}
				continue
			}
			if slices.ContainsFunc(known, func(k understanding.Known) bool {
				return slices.Contains(fd.Known, k.Kind) && strings.EqualFold(k.ID, name)
			}) && (fl.Kind != "payee" || knownNamed(an, name)) {
				out[fl.Key] = said
			} else {
				refused = append(refused, fl.Key)
			}
			continue
		}
		v, ok := an.Check(fd, said)
		if !ok && fl.Kind == "money" && an != nil {
			// A bare number the person wrote ("bill ispend for the
			// cleaner, 1500"): theirs, though not written as money. Only
			// one number written as it is in the message, digits and
			// commas alone: never two joined ("1 500"), nor a "k" the
			// person did not write.
			if n := strings.TrimSpace(said); bareNumber.MatchString(n) && numberWritten(an.Text, n) {
				if kobo, isMoney := parseKobo(strings.ReplaceAll(n, ",", "")); isMoney {
					v, ok = understanding.Value{Value: n, Kobo: kobo}, true
				}
			}
		}
		if fd.Kind == understanding.KindName {
			// A person's name the message holds, written as a name (never
			// "owes"), or one of the person's saved things it names
			// ("@acme").
			words := chatIntents[a.ID].Words
			switch {
			case ok && nameSaid(an, v.Value, words):
			case nameSaid(an, said, words):
				v, ok = understanding.Value{Value: noPossessive(said)}, true
			case an != nil && writtenIn(an.Text, said, words):
				// Written word for word in the message, as people write a
				// business's name ("invoice ismarty"), not capitalised:
				// the model's reading of who, never an action's own word.
				v, ok = understanding.Value{Value: noPossessive(said)}, true
			default:
				v, ok = an.Check(understanding.Field{Kind: understanding.KindKnown}, said)
			}
		}
		if !ok {
			refused = append(refused, fl.Key)
			continue
		}
		switch fl.Kind {
		case "money":
			out[fl.Key] = nairaWords(v.Kobo)
		case "person":
			out[fl.Key] = said
		default:
			out[fl.Key] = v.Value
		}
	}
	return out, refused
}

// saidNumbers are the numbers in free words, and a number's placeholder.
var saidNumbers = regexp.MustCompile(`\[[A-Z]+_\d+[^\]]*\]|\d[\d,.]*`)

// bareNumber is one number in digits, its thousands with commas or not.
var bareNumber = regexp.MustCompile(`^[0-9]{1,3}(?:,[0-9]{3})+$|^[0-9]+$`)

// numberWritten reports whether the message holds n as a number of its
// own ("…cleaner, 1500.": 1500), not a part of a longer one.
func numberWritten(text, n string) bool {
	return regexp.MustCompile(`(?:^|[^0-9,.])` + regexp.QuoteMeta(n) + `(?:[^0-9,]|[.,][^0-9]|[.,]?$)`).MatchString(text)
}

// numbersHeld reports whether every number in free words the model gave
// is one the message holds ("20 yards of ankara fabric" for "ankara, 20
// yards": the words may be the model's, the 20 is the message's).
func numbersHeld(an *understanding.Analysis, said string) bool {
	nums := saidNumbers.FindAllString(said, -1)
	return len(nums) == 0 || groundText(an, strings.Join(nums, " "))
}

// businessThing is the business's own thing of these kinds a model's
// value names: by its name or another name, or the one whose name has it
// as a word ("Musa" for Musa Bello); always one the message names itself
// (businessNamed), never one only the model says ("give TK-A1B2C3 to the
// new guy" is no rider). With none of these kinds read, the value as it
// is.
func businessThing(an *understanding.Analysis, known []understanding.Known, kinds []string, name string) (string, bool) {
	var ofKind []understanding.Known
	for _, k := range known {
		if slices.Contains(kinds, k.Kind) {
			ofKind = append(ofKind, k)
		}
	}
	if len(ofKind) == 0 {
		return name, true
	}
	var fits []string
	for _, k := range ofKind {
		nick := slices.ContainsFunc(k.Nicknames, func(n string) bool { return strings.EqualFold(n, name) })
		same := strings.EqualFold(k.ID, name) || strings.EqualFold(k.Name, name)
		if (same || nick || wordIn(k.Name, name)) && !slices.Contains(fits, k.ID) {
			fits = append(fits, k.ID)
		}
	}
	fits = slices.DeleteFunc(fits, func(id string) bool { return !businessNamed(an, ofKind, id) })
	if len(fits) == 1 {
		return fits[0], true
	}
	return "", false
}

// businessNamed reports whether the message names one of the business's
// own things itself, among others of its kinds: found as that one alone
// (not as one of two the words fit as well, "Musa" of two Musas), or by a
// word of its name no other of them has ("Bello").
func businessNamed(an *understanding.Analysis, ofKind []understanding.Known, id string) bool {
	for _, e := range an.All(understanding.KindKnown) {
		if len(e.Others) == 0 && strings.EqualFold(e.Value, id) {
			return true
		}
	}
	var name string
	for _, k := range ofKind {
		if k.ID == id {
			name = k.Name
		}
	}
	said := " " + strings.Join(strings.FieldsFunc(strings.ToLower(an.Text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ") + " "
	for _, w := range strings.Fields(strings.ToLower(name)) {
		if len([]rune(w)) < 3 || understanding.IsTitle(w) || !strings.Contains(said, " "+w+" ") {
			continue
		}
		if !slices.ContainsFunc(ofKind, func(k understanding.Known) bool { return k.ID != id && wordIn(k.Name, w) }) {
			return true
		}
	}
	return false
}

// knownNamed reports whether the message names one of the person's saved
// things, as the readers found it: by its name, a nickname, or one letter
// off.
func knownNamed(an *understanding.Analysis, id string) bool {
	for _, e := range an.All(understanding.KindKnown) {
		if strings.EqualFold(e.Value, id) || slices.ContainsFunc(e.Others, func(o string) bool { return strings.EqualFold(o, id) }) {
			return true
		}
	}
	return false
}

// nameSaid reports whether words are a name the message writes as one: a
// person's name read, or a run of words written as a name, never the
// action's own words.
func nameSaid(an *understanding.Analysis, name string, except []string) bool {
	name = strings.TrimPrefix(strings.TrimSpace(name), "@")
	for _, e := range an.All(understanding.KindName) {
		if wordIn(e.Value, name) || wordIn(an.Text[e.Span.Start:e.Span.End], name) {
			return true
		}
	}
	return slices.ContainsFunc(an.NameRuns(except...), func(r string) bool { return wordIn(r, name) })
}

// engineHint is the engine's reading as the model is told it, beside the
// catalogue: the action its words say, or those as likely, and the values
// it read, an account's number left out (the model sees the message's
// own). Every value is shown as the model is shown the message: its long
// numbers (a phone, an account number in a task's words) behind the same
// placeholders as there (hintMasked). "" when it read nothing.
func engineHint(er *engineReading) string {
	if er == nil || er.Action == "" && len(er.Others) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nTaskiem's own reading of the message (it may be wrong; the message decides): ")
	if er.Action == "" {
		b.WriteString("one of the actions " + strings.Join(er.Others, ", "))
		return b.String() + ".\n"
	}
	b.WriteString("the action " + er.Action)
	a, _ := chatActionByID(er.Action)
	message := maskForModel("")
	if er.an != nil {
		message = maskForModel(er.an.Text)
	}
	var vs []string
	for _, fl := range a.Fields {
		if v := er.Values[fl.Key]; v != "" && fl.Kind != "account" {
			vs = append(vs, fl.Key+" "+hintMasked(message, v))
		}
	}
	if len(vs) > 0 {
		b.WriteString(", with " + strings.Join(vs, "; "))
	}
	if len(er.Missing) > 0 {
		b.WriteString("; not read: " + strings.Join(er.Missing, ", "))
	}
	return b.String() + ".\n"
}

// hintMasked is a value of the engine's reading with its long numbers
// hidden as the message shown to the model hides them: the same
// placeholder for the same digits; digits the message's placeholders do
// not hold are left out ("[NUMBER]"), never shown.
func hintMasked(message understanding.Masked, v string) string {
	own := maskForModel(v)
	if len(own.Numbers) == 0 {
		return v
	}
	byDigits := map[string]string{}
	for ph, d := range message.Numbers {
		byDigits[d] = ph
	}
	var pairs []string
	for ph, d := range own.Numbers {
		to, ok := byDigits[d]
		if !ok {
			to = "[NUMBER]"
		}
		pairs = append(pairs, ph, to)
	}
	return strings.NewReplacer(pairs...).Replace(own.Text)
}

// findBooking is the reference of the one booking the words point to: by
// its customer's name ("move Ada's booking to Saturday 11am"), and, to
// cancel, by its day or time too; "" when none, or several.
func (s *Server) findBooking(ctx context.Context, c *chat, an *understanding.Analysis, action string) string {
	if s.Orders == nil || an == nil || c.tenant.ID == uuid.Nil {
		return ""
	}
	who := ""
	if n, ok := an.Best(understanding.KindName); ok && n.Confidence >= 0.5 {
		who = n.Value
	} else if runs := an.NameRuns(append(chatIntents[action].Words, bookingWords...)...); len(runs) == 1 {
		who = runs[0]
	}
	var at *time.Time
	whole := false
	if action == "bookings.cancel" {
		if d, ok := an.Best(understanding.KindDate); ok {
			if t, err := time.Parse(time.RFC3339, d.Value); err == nil {
				at, whole = &t, true
			} else if t, err := time.ParseInLocation("2006-01-02", d.Value, understanding.Lagos); err == nil {
				at = &t
			}
		}
	}
	if who == "" && at == nil {
		return ""
	}
	now := time.Now().In(understanding.Lagos)
	var list []storefront.Order
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		list, err = s.Orders.Bookings(ctx, tx, c.tenant.ID, now.Add(-12*time.Hour), now.AddDate(0, 2, 0))
		return err
	}); err != nil {
		s.Logger.Warn("chat understanding: reading bookings", "err", err)
		return ""
	}
	// "Bola's booking": the name, without the 's, as whole words of the
	// customer's ("Ada" is not Adaeze, "Ola" not Bola).
	name := noPossessive(who)
	var found []string
	for _, b := range list {
		if b.StartsAt == nil {
			continue
		}
		if name != "" && !wordIn(b.Customer.Name, name) {
			continue
		}
		if at != nil {
			st := b.StartsAt.In(understanding.Lagos)
			if whole && !st.Equal(at.In(understanding.Lagos)) || !whole && st.Format("2006-01-02") != at.Format("2006-01-02") {
				continue
			}
		}
		found = append(found, b.Reference)
	}
	if len(found) != 1 {
		return ""
	}
	return found[0]
}

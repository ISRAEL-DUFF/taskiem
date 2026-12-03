// Package understanding reads what a message says, the same way for every
// feature (docs/spec/understanding.md): the words are cleaned and cut into
// tokens (normalise.go), recognisers find the things in them, each checked
// and not only matched (an account number, a bank, an amount, a phone, an
// email, a date, a person's name, one of the business's own things), and a
// frame (frames.go) puts them together into a typed reading: a bank account
// to pay, with its number, bank, name, amount and what it is for, how sure
// the reading is and what it lacks.
//
// The rules read everything by themselves. When they are unsure of a
// message that looks like something to do, a model may be asked
// (model.go), through engine/ai and redacted, with the numbers masked; and
// what it answers is checked again by the same recognisers, so it can only
// point at what the message holds: it cannot make up a bank or an account
// number.
//
// Like engine/ai, it holds no database, vault or principal: the API passes
// in what the business has (its payments provider's banks, its customers,
// staff, riders, suppliers, saved payees and products), and gets readings
// back.
package understanding

import (
	"slices"
	"time"
	"unicode/utf8"
)

// Kind is what an entity is.
type Kind string

// The kinds of entity.
const (
	KindAccount Kind = "account_number" // a Nigerian bank account number: 10 digits
	KindBank    Kind = "bank"           // a bank, by its full name
	KindAmount  Kind = "amount"         // money, in kobo
	KindPhone   Kind = "phone"          // a phone number, E.164
	KindEmail   Kind = "email"
	KindDate    Kind = "date"    // a day (2026-12-04) or a time (2026-12-04T15:00:00+01:00), in Lagos time
	KindName    Kind = "name"    // a person's or a business's name
	KindKnown   Kind = "known"   // one of the business's own things (Options.Known), by its id
	KindPurpose Kind = "purpose" // what a payment is for ("for rent")
	KindRef     Kind = "reference"
	// KindRef is a number a word says is a reference (an order, an
	// invoice, a tracking number): read so that it is not taken for an
	// account.
	KindChoice Kind = "choice" // one of a field's choices (frames only)
	KindText   Kind = "text"   // free words (frames only)
)

// Span is where an entity is: byte offsets into Analysis.Text.
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Entity is one thing a recogniser found.
type Entity struct {
	Kind Kind `json:"kind"`
	// Value is the thing as Taskiem keeps it: an account's 10 digits, a
	// bank's full name, an amount's kobo, a phone in E.164, an email in
	// lower case, a date in ISO 8601, a name as written, a known thing's id.
	Value string `json:"value"`
	// Text is the words it was read from, as written.
	Text string `json:"text"`
	Span Span   `json:"span"`
	Line int    `json:"line"`
	// Confidence is between 0 and 1: how sure the recogniser is.
	Confidence float64 `json:"confidence"`
	// How it knew: "label" ("Account name:"), "layout" (a line of its
	// own), "elimination" (what is left of a line), "alias" (a bank's
	// usual name), "fuzzy" (a bank's name misspelt), "currency", "nuban"…
	How string `json:"how"`
	// Others are the other values it could be, when it is not sure which
	// (two banks a misspelling is as close to): Value is then "".
	Others []string `json:"others,omitempty"`
	// Code is a bank's code in the provider's list (Options.Banks), or
	// else its CBN code; a known thing's kind.
	Code string `json:"code,omitempty"`
	// Listed is the bank's name in the provider's list, when matched.
	Listed string `json:"listed,omitempty"`
	// Kobo is an amount's value.
	Kobo int64 `json:"kobo,omitempty"`
}

// ListedBank is a bank in a payments provider's list (list_banks).
type ListedBank struct {
	Name string
	Code string
}

// Known is one of the business's own things, to be found by its name: a
// customer, a member of staff, a supplier, a rider, a saved payee, a
// product.
type Known struct {
	ID   string
	Kind string // customer, staff, supplier, rider, payee, product…
	Name string
	// Nicknames are other names it goes by ("mama put", "@mum").
	Nicknames []string
}

// Options are what a reading may use besides the words.
type Options struct {
	// Now is the time dates are read from ("tomorrow"); time.Now when zero.
	Now time.Time
	// Banks is the payments provider's list of banks, when the business
	// has one: banks Taskiem's own list does not know are found by their
	// listed names, and the banks read carry the provider's code.
	Banks []ListedBank
	// Known are the business's own things, to find by name.
	Known []Known
	// Paying says the words are known to be about paying (a list of people
	// to pay): ten digits are an account unless a word says they are a
	// reference.
	Paying bool
}

// Lagos is the time zone dates are read in: West Africa Time, which has no
// daylight saving.
var Lagos = time.FixedZone("WAT", 60*60)

// MaxText is the most of a message that is read.
const MaxText = 4000

// Analysis is a message read: its cleaned text and the entities in it.
type Analysis struct {
	// Text is the message cleaned (curly quotes straightened, WhatsApp's
	// stars set aside, line ends made one): spans point into it.
	Text     string   `json:"text"`
	Entities []Entity `json:"entities"`

	doc  *doc
	opt  Options
	used []bool // tokens explained by an entity, a label or a filler word
}

// Cut is text cut to MaxText bytes, at the start of a letter: a letter
// written in more than one byte (₦, an accent) is not cut in half.
func Cut(text string) string {
	if len(text) <= MaxText {
		return text
	}
	n := MaxText
	for n > 0 && !utf8.RuneStart(text[n]) {
		n--
	}
	return text[:n]
}

// Read reads text for every kind of entity.
func Read(text string, opt Options) *Analysis {
	text = Cut(text)
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	d := tokenise(clean(text))
	a := &Analysis{Text: d.text, doc: d, opt: opt, used: make([]bool, len(d.toks))}
	a.readEmails()
	a.readPhones()
	a.readBanks()
	a.readAccounts()
	a.readDates()
	a.readAmounts()
	a.readKnown()
	a.readPurposes()
	a.readNames()
	slices.SortStableFunc(a.Entities, func(x, y Entity) int { return x.Span.Start - y.Span.Start })
	return a
}

// All are the entities of kind k, in the order they are written.
func (a *Analysis) All(k Kind) []Entity {
	var out []Entity
	for _, e := range a.Entities {
		if e.Kind == k {
			out = append(out, e)
		}
	}
	return out
}

// Best is the entity of kind k the recognisers are surest of (the first
// written, between equals); ok is false when there is none.
func (a *Analysis) Best(k Kind) (Entity, bool) {
	var best Entity
	found := false
	for _, e := range a.Entities {
		if e.Kind == k && (!found || e.Confidence > best.Confidence) {
			best, found = e, true
		}
	}
	return best, found
}

func (a *Analysis) add(e Entity) {
	e.Confidence = clamp(e.Confidence)
	if e.Text == "" && e.Span.End > e.Span.Start {
		e.Text = a.Text[e.Span.Start:e.Span.End]
	}
	a.Entities = append(a.Entities, e)
}

func clamp(f float64) float64 {
	switch {
	case f < 0:
		return 0
	case f > 1:
		return 1
	}
	return float64(int(f*100+0.5)) / 100
}

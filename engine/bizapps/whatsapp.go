package bizapps

import (
	"regexp"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What of a company's app WhatsApp is not shown (docs/spec/business-apps.md
// §6.7): Meta lets nobody lend or collect a debt there, nor write out a
// whole account, card or identity number. Everywhere else an app has both.

var (
	// lendRe are words of lending. It is narrower than loanRe: savings earn
	// interest, and are no loan.
	lendRe = regexp.MustCompile(`(^|[^a-z0-9])(loans?|borrow(s|ed|ing|er)?|lend(s|ing|er)?|repay(s|ing|ment|ments)?|credit limit|overdrafts?|debts?|(salary|pay ?day|cash|wage) advances?|advance (on|of) (your )?(salary|wages?|pay)|buy now,? pay later|owo elewe|gbese|bashi)($|[^a-z0-9])`)
	// numberRe are words that ask for a whole account, card or identity
	// number.
	numberRe = regexp.MustCompile(`(^|[^a-z0-9])(nuban|bvn|nin|(account|acct|card|passport|licen[cs]e|identity|id|national id) ?(number|numbers|no|num|digits))($|[^a-z0-9])`)
	// longNumberRe is a run of digits, also one written in groups.
	longNumberRe = regexp.MustCompile(`\+?[0-9](?:[ -]?[0-9]){9,18}`)
)

func reads(re *regexp.Regexp, words ...string) bool {
	return slices.ContainsFunc(words, func(w string) bool {
		return re.MatchString(lang.Fold(strings.NewReplacer("_", " ", "-", " ").Replace(w)))
	})
}

// Lends reports whether words are of a loan or a debt.
func Lends(words ...string) bool { return reads(lendRe, words...) }

// Lends reports whether the command lends, or is about a loan.
func (c Command) Lends() bool {
	return Lends(append([]string{c.Name, c.Title, c.About}, c.Says...)...)
}

// Lends reports whether any of the answer is of a loan or a debt. Its
// buttons are not part of it: one that leads to a loan is left out by
// itself.
func (a *Answer) Lends() bool {
	return a != nil && (a.Terms != nil && a.Terms.Loan != nil || Lends(a.words()...))
}

// words are all the words of an answer but its buttons'.
func (a *Answer) words() []string {
	out := []string{}
	a.each(func(s *string) { out = append(out, *s) })
	return out
}

// each visits every word of an answer that is shown.
func (a *Answer) each(do func(s *string)) {
	pairs := func(ps []Pair) {
		for i := range ps {
			do(&ps[i].Label)
			do(&ps[i].Value)
		}
	}
	state := func(s *State) {
		if s != nil {
			do(&s.Text)
		}
	}
	do(&a.Title)
	do(&a.Sub)
	do(&a.Text)
	do(&a.Empty)
	state(a.State)
	pairs(a.Pairs)
	for i := range a.Rows {
		r := &a.Rows[i]
		do(&r.Title)
		do(&r.Sub)
		do(&r.Value)
		state(r.State)
	}
	for i := range a.Steps {
		do(&a.Steps[i].Title)
		do(&a.Steps[i].Sub)
	}
	for i := range a.Tiles {
		t := &a.Tiles[i]
		do(&t.Label)
		do(&t.Value)
		do(&t.Sub)
	}
	for i := range a.People {
		do(&a.People[i].Name)
		do(&a.People[i].Sub)
	}
	if p := a.Progress; p != nil {
		do(&p.Value)
		do(&p.Target)
	}
	if t := a.Terms; t != nil {
		one := []Pair{t.Get, t.Give}
		pairs(one)
		t.Get, t.Give = one[0], one[1]
		if t.Document != nil {
			do(&t.Document.Label)
		}
	}
}

// AsksNumber is the title of the first field that asks for a whole
// account, card or identity number; "" when none does.
func AsksNumber(fields []whatsapp.Field) string {
	for _, f := range fields {
		if reads(numberRe, f.Name, f.Title, f.Description) {
			return f.Title
		}
	}
	return ""
}

// HideNumbers leaves the last four digits of a whole account or card
// number (10 digits, or 16 to 19) and of an identity number (11 that are
// no phone number). A phone number and a sum of money stay.
func HideNumbers(s string) string {
	at, out := 0, ""
	for _, m := range longNumberRe.FindAllStringIndex(s, -1) {
		w := s[m[0]:m[1]]
		only := strings.NewReplacer(" ", "", "-", "").Replace(w)
		before, after := s[:m[0]], s[m[1]:]
		n := len(only)
		switch {
		case strings.HasPrefix(w, "+"), n != 10 && n != 11 && n < 16,
			n == 11 && strings.HasPrefix(only, "0"),
			strings.HasSuffix(strings.TrimSpace(before), "₦"), strings.HasSuffix(strings.TrimSpace(before), "NGN"), // money
			len(after) > 0 && (after[0] >= '0' && after[0] <= '9'):
			continue
		}
		out += s[at:m[0]] + "••" + only[n-4:]
		at = m[1]
	}
	return out + s[at:]
}

// ForWhatsApp is the answer as WhatsApp may show it: the lines about a
// loan or a debt left out, and no whole account, card or identity number.
// ok is false when the answer is about a loan altogether. The answer itself
// is left as it is.
func (a *Answer) ForWhatsApp() (out *Answer, ok bool) {
	if a == nil {
		return nil, true
	}
	b := *a
	b.Pairs = slices.DeleteFunc(slices.Clone(a.Pairs), func(p Pair) bool { return Lends(p.Label, p.Value) })
	b.Rows = slices.DeleteFunc(slices.Clone(a.Rows), func(r Row) bool { return Lends(r.Title, r.Sub, r.Value) || r.State != nil && Lends(r.State.Text) })
	b.Tiles = slices.DeleteFunc(slices.Clone(a.Tiles), func(t Tile) bool { return Lends(t.Label, t.Value, t.Sub) })
	b.Steps, b.People = slices.Clone(a.Steps), slices.Clone(a.People)
	for i := range b.Rows {
		b.Rows[i].State = copied(b.Rows[i].State)
	}
	b.State, b.Progress, b.Terms = copied(a.State), copied(a.Progress), copied(a.Terms)
	if b.Terms != nil {
		b.Terms.Document = copied(b.Terms.Document)
	}
	if b.Lends() || len(a.Pairs)+len(a.Rows)+len(a.Tiles) > 0 && len(b.Pairs)+len(b.Rows)+len(b.Tiles) == 0 {
		return nil, false
	}
	b.each(func(s *string) { *s = HideNumbers(*s) })
	return &b, true
}

func copied[T any](p *T) *T {
	if p == nil {
		return nil
	}
	x := *p
	return &x
}

package bizapps

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repeated payments (docs/contracts/app-v1.md, "Repeated payments"; spec
// §14.5): a person agrees once, with their Taskiem PIN, to payments that
// come again, and each later one goes by itself within what they agreed.
// Each company chooses who starts a payment: Taskiem, on its date, always
// the same amount; or the company's own system, which asks each time, up to
// the most the person agreed.

// Who starts each payment.
const (
	ByDate = "date"
	ByAsk  = "ask"
)

// How often. A term is three months.
const (
	EveryWeek  = "week"
	EveryMonth = "month"
	EveryTerm  = "term"
)

// What the first payment is, when everyone pays on the same day.
const (
	FirstFull     = "full"
	FirstDaysLeft = "days_left"
)

// Limits of a repeated payment.
const (
	MaxPlans = 12
	// MaxRepeatMonths is how long a person agrees for at most.
	MaxRepeatMonths = 12
	// RepeatNotice is how long before each payment the person is told.
	RepeatNotice = 24 * time.Hour
	// RepeatTries is how long one that could not be paid is tried again.
	RepeatTries = 48 * time.Hour
	// RepeatAhead is how far ahead a company may ask for a payment.
	RepeatAhead = 14
	// RepeatPriceNotice is the least time from asking for a new price to
	// the first payment of it, in days.
	RepeatPriceNotice = 7
	maxPriceWhy       = 60
	// maxAgreeRef leaves room for a payment's day after it (DayRef).
	maxAgreeRef = 50
)

// RepeatTerms are what a person agrees to: what for, how much, how often
// and for how long.
type RepeatTerms struct {
	// For is what it is for: "Monthly plan".
	For string `json:"for,omitempty"`
	// By is who starts each payment: date (Taskiem, always the same amount)
	// or ask (the company's system, up to AmountKobo).
	By         string `json:"by,omitempty"`
	AmountKobo int64  `json:"amount_kobo,omitempty"`
	// Every is week, month or term.
	Every string `json:"every,omitempty"`
	// Months is for how long, 12 at most.
	Months int `json:"months,omitempty"`
	// Day is the day everyone pays on: of the month (31 is the last of a
	// shorter one), or of the week, 1 a Monday. 0 is the day each joined.
	Day int `json:"day,omitempty"`
	// First is what joining between two of those days costs: full, or only
	// the days left.
	First string `json:"first,omitempty"`
	// FirstKobo is the payment made as they agree, when the company says it.
	// Of by ask, there is none unless it does.
	FirstKobo int64 `json:"first_kobo,omitempty"`
}

// Plan is a repeated payment an app offers, in its document.
type Plan struct {
	Name string `json:"name"`
	RepeatTerms
}

// AgreeAsk asks a person to agree to a repeated payment: one of the
// document's plans, what is given beside it in place of the plan's own; or
// terms of its own.
type AgreeAsk struct {
	Plan string `json:"plan,omitempty"`
	// Ref is the company's own number for what they join.
	Ref string `json:"ref"`
	RepeatTerms
	// Wait is how long they have to agree, as "20m" or "3h".
	Wait string `json:"wait,omitempty"`
}

// Until is when a request to agree that starts now is over.
func (a AgreeAsk) Until(now time.Time) time.Time { return PayAsk{Wait: a.Wait}.Until(now) }

// Plan is the document's plan by name.
func (d *Document) Plan(name string) (Plan, bool) {
	i := slices.IndexFunc(d.Plans, func(p Plan) bool { return p.Name == name })
	if i < 0 {
		return Plan{}, false
	}
	return d.Plans[i], true
}

// over puts what t says in place of base's.
func (t RepeatTerms) over(base RepeatTerms) RepeatTerms {
	return RepeatTerms{For: cmp.Or(t.For, base.For), By: cmp.Or(t.By, base.By), AmountKobo: cmp.Or(t.AmountKobo, base.AmountKobo), Every: cmp.Or(t.Every, base.Every),
		Months: cmp.Or(t.Months, base.Months), Day: cmp.Or(t.Day, base.Day), First: cmp.Or(t.First, base.First), FirstKobo: cmp.Or(t.FirstKobo, base.FirstKobo)}
}

// Problems are what is wrong with terms, each with the field it is about.
func (t RepeatTerms) Problems() []Problem {
	var out []Problem
	bad := func(path, format string, args ...any) {
		out = append(out, Problem{Path: path, Message: fmt.Sprintf(format, args...)})
	}
	switch f := strings.TrimSpace(t.For); {
	case f == "":
		bad("/for", "Write what the payments are for, as the person reads it.")
	case len([]rune(f)) > maxPayFor:
		bad("/for", "Make what it is for shorter: %d letters at most.", maxPayFor)
	case f != cleanLine(t.For):
		bad("/for", "Write what it is for as plain words on one line.")
	case taskiemWord.MatchString(f):
		bad("/for", "Take the word Taskiem out of what it is for: your app is yours, not Taskiem's.")
	case Lends(f):
		bad("/for", "A loan cannot be paid back by repeated payments. Ask for each one, and the person says yes to each.")
	}
	if t.By != ByDate && t.By != ByAsk {
		bad("/by", "Choose who starts each payment: date (Taskiem, on its date) or ask (your system).")
	}
	if t.AmountKobo < MinPayKobo || t.AmountKobo > MaxPayKobo {
		bad("/amount_kobo", "Say how much, in kobo, from %d (₦1) to %d.", MinPayKobo, int64(MaxPayKobo))
	}
	if !slices.Contains([]string{EveryWeek, EveryMonth, EveryTerm}, t.Every) {
		bad("/every", "Choose how often: week, month or term (three months).")
	}
	if t.Months < 1 || t.Months > MaxRepeatMonths {
		bad("/months", "Say for how many months, from 1 to %d.", MaxRepeatMonths)
	} else if t.Every == EveryTerm && t.Months%3 != 0 {
		bad("/months", "A term is three months, so it is for 3, 6, 9 or 12.")
	}
	if most := map[bool]int{true: 7, false: 31}[t.Every == EveryWeek]; t.Day < 0 || t.Day > most {
		bad("/day", "The day everyone pays on is from 1 to %d.", most)
	}
	switch {
	case t.First != "" && t.First != FirstFull && t.First != FirstDaysLeft:
		bad("/first", "Choose what the first payment is: full or days_left.")
	case t.First == FirstDaysLeft && (t.Day == 0 || t.By == ByAsk):
		bad("/first", "Only the days left are paid when everyone pays on the same day, and Taskiem starts each payment.")
	}
	switch {
	case t.FirstKobo == 0:
	case t.FirstKobo < MinPayKobo || t.FirstKobo > MaxPayKobo:
		bad("/first_kobo", "The first payment is in kobo, from %d (₦1) to %d.", MinPayKobo, int64(MaxPayKobo))
	case t.By == ByAsk && t.FirstKobo > t.AmountKobo:
		bad("/first_kobo", "The first payment is over the most you may ask for each time.")
	}
	return out
}

var planNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{1,23}$`)

func (d *Document) planProblems(bad func(path, format string, args ...any)) {
	if len(d.Plans) > 0 && !d.Pays {
		bad("/plans", "Repeated payments need your app to take payments. Turn that on first.")
	}
	if len(d.Plans) > MaxPlans {
		bad("/plans", "Keep to %d repeated payments.", MaxPlans)
	}
	seen := map[string]bool{}
	for i, p := range d.Plans {
		at := fmt.Sprintf("/plans/%d", i)
		switch {
		case !planNameRe.MatchString(p.Name):
			bad(at+"/name", "A repeated payment's name is 2 to 24 small letters, digits or dashes, starting with a letter.")
		case seen[p.Name]:
			bad(at+"/name", "Two repeated payments are called %s.", p.Name)
		}
		seen[p.Name] = true
		for _, x := range p.Problems() {
			bad(at+x.Path, "%s", x.Message)
		}
	}
}

// agree reads a request to agree, with its plan's own terms where it says
// none.
func (r *reader) agree(a *AgreeAsk) {
	if r.doc == nil || !r.doc.Pays {
		r.fail("it asks to be paid again and again, and your app does not say it takes payments (Connection)")
		return
	}
	if a.Plan != "" {
		p, ok := r.doc.Plan(a.Plan)
		if !ok {
			r.fail("agree.plan is %q, which is not one of your app's repeated payments", a.Plan)
			return
		}
		a.RepeatTerms = a.over(p.RepeatTerms)
	}
	a.For = cleanLine(a.For)
	for _, x := range a.Problems() {
		r.fail("agree.%s: %s", strings.TrimPrefix(x.Path, "/"), x.Message)
	}
	a.For = r.text("agree.for", a.For, maxPayFor, true)
	if !GoodPayRef(a.Ref) || len(a.Ref) > maxAgreeRef {
		r.fail("agree.ref is your own number for what they join: up to %d letters, digits, dots, dashes, colons, slashes or underscores", maxAgreeRef)
	}
	if a.Wait != "" {
		if d, err := time.ParseDuration(a.Wait); err != nil || d < minWait || d > maxWait {
			r.fail("agree.wait is %q; say how long as \"20m\" or \"3h\", from a minute to a day", a.Wait)
		}
	}
}

// --- its dates ---

// day0 is the day of t, as a date with no time.
func day0(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// monthDay is a day of the month n months after m's, the last one of a
// month that has no such day.
func monthDay(m time.Time, n, day int) time.Time {
	first := time.Date(m.Year(), m.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 0, min(day, first.AddDate(0, 1, -1).Day())-1)
}

// weekday is t's day of the week, 1 a Monday.
func weekday(t time.Time) int { return (int(t.Weekday())+6)%7 + 1 }

// at is the day of the nth payment of who joined on a day: the day itself,
// then the dates after it.
func (t RepeatTerms) at(joined time.Time, n int) time.Time {
	joined = day0(joined)
	if n <= 0 {
		return joined
	}
	if t.Every == EveryWeek {
		from := joined
		if t.Day > 0 {
			from = joined.AddDate(0, 0, -((weekday(joined) - t.Day + 7) % 7))
		}
		return from.AddDate(0, 0, 7*n)
	}
	step := map[bool]int{true: 3, false: 1}[t.Every == EveryTerm]
	if t.Day == 0 {
		return monthDay(joined, step*n, joined.Day())
	}
	from := 0 // the month of the date before they joined, or of that day
	if monthDay(joined, 0, t.Day).After(joined) {
		from = -1
	}
	return monthDay(joined, from+step*n, t.Day)
}

// Dates are the days of every payment of who joins on a day, theirs the
// first.
func (t RepeatTerms) Dates(joined time.Time) []time.Time {
	n := t.Months
	switch t.Every {
	case EveryTerm:
		n = (t.Months + 2) / 3
	case EveryWeek:
		end := monthDay(day0(joined), t.Months, joined.Day())
		for n = 1; t.at(joined, n).Before(end); n++ { //nolint:revive // counting
		}
	}
	out := make([]time.Time, 0, max(n, 1))
	for i := range max(n, 1) {
		out = append(out, t.at(joined, i))
	}
	return out
}

// Ends is the last day of it: of the last payment Taskiem starts, or, when
// the company asks each time, of the last payment's own month; never past
// the months they agreed to.
func (t RepeatTerms) Ends(joined time.Time) time.Time {
	dates := t.Dates(joined)
	if t.By == ByAsk {
		last := t.Covers(joined, len(dates)-1)
		if end := monthDay(day0(joined), t.Months, joined.Day()).AddDate(0, 0, -1); end.Before(last) {
			return end
		}
		return last
	}
	return dates[len(dates)-1]
}

// Covers is the last day the nth payment pays for.
func (t RepeatTerms) Covers(joined time.Time, n int) time.Time {
	return t.at(joined, n+1).AddDate(0, 0, -1)
}

// Period is which payment a day belongs to; -1 before the first and after
// its end.
func (t RepeatTerms) Period(joined, on time.Time) int {
	on = day0(on)
	dates := t.Dates(joined)
	if on.After(t.Ends(joined)) {
		return -1
	}
	for i := len(dates) - 1; i >= 0; i-- {
		if !dates[i].After(on) {
			return i
		}
	}
	return -1
}

// FirstPayment is what is paid as they agree, 0 when nothing is.
func (t RepeatTerms) FirstPayment(joined time.Time) int64 {
	joined = day0(joined)
	switch {
	case t.FirstKobo > 0:
		return t.FirstKobo
	case t.By == ByAsk:
		return 0
	case t.First != FirstDaysLeft || t.Day == 0:
		return t.AmountKobo
	}
	next := t.at(joined, 1)
	var from time.Time
	switch t.Every {
	case EveryWeek:
		from = next.AddDate(0, 0, -7)
	case EveryTerm:
		from = monthDay(next, -3, t.Day)
	default:
		from = monthDay(next, -1, t.Day)
	}
	left, all := int64(next.Sub(joined).Hours()/24), int64(next.Sub(from).Hours()/24)
	if left >= all {
		return t.AmountKobo
	}
	// Never more than the days are worth: down to a whole ₦100, or a whole
	// naira of a small one.
	part := t.AmountKobo * left / all
	if part >= 1000_00 {
		return part / 100_00 * 100_00
	}
	return max(part/100*100, MinPayKobo)
}

// Ordinal is 1st, 2nd, 3rd…
func Ordinal(n int) string {
	end := "th"
	if n%100 < 11 || n%100 > 13 {
		end = map[int]string{1: "st", 2: "nd", 3: "rd"}[n%10]
		if end == "" {
			end = "th"
		}
	}
	return strconv.Itoa(n) + end
}

// payDay is the day of the month, or of the week, later payments fall on.
func (t RepeatTerms) payDay(joined time.Time) int {
	if t.Day > 0 {
		return t.Day
	}
	if t.Every == EveryWeek {
		return weekday(joined)
	}
	return joined.Day()
}

var weekdays = []string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

// How says when its payments are, in words.
type How struct {
	// Often: Every month; Every Friday; Once a month, of by ask.
	Often string
	// On: on the 15th; "" of a week, and of by ask.
	On string
}

// Words say how often, and on which day.
func (t RepeatTerms) Words(joined time.Time) How {
	if t.By == ByAsk {
		return How{Often: "Once a " + t.Every}
	}
	if t.Every == EveryWeek {
		return How{Often: "Every " + weekdays[t.payDay(joined)]}
	}
	return How{Often: "Every " + t.Every, On: "on the " + Ordinal(t.payDay(joined))}
}

// --- what a company is told ---

// What became of an agreement, in a request of kind agreement.
const (
	AgreedYes = "agreed"
	// AgreedPrice: they agreed to the new price.
	AgreedPrice   = "new_price"
	AgreedSkipped = "skipped"
	AgreedBack    = "not_skipped"
	AgreedUnpaid  = "unpaid"
	AgreedEnded   = "ended"
)

// Why an agreement ended.
const (
	EndedPerson  = "stopped"   // the person pressed stop
	EndedRemoved = "removed"   // they removed the app
	EndedPrice   = "new_price" // they did not agree to the new price
	EndedDone    = "finished"  // its last payment is over
	EndedCompany = "company"   // the company ended it
	EndedClosed  = "closed"    // the app closed
)

// Agreement tells a company's system what became of one.
type Agreement struct {
	ID   string `json:"id"`
	Ref  string `json:"ref"`
	Plan string `json:"plan,omitempty"`
	What string `json:"what"`
	// Why is of ended; of unpaid, no_money or not_possible.
	Why        string `json:"why,omitempty"`
	AmountKobo int64  `json:"amount_kobo"`
	// On is the day of the payment it is about, and Last of the last one.
	On   string    `json:"on,omitempty"`
	Last string    `json:"last,omitempty"`
	At   time.Time `json:"at"`
	// PaymentRef is the company's own number for the payment, when it asked
	// for it.
	PaymentRef string `json:"payment_ref,omitempty"`
}

// DayRef is the number of one payment Taskiem started: the company's own
// for what they joined, and its day.
func DayRef(ref string, on time.Time) string { return ref + ":" + on.Format(time.DateOnly) }

// AgreementID is an agreement's number as a company sees it.
func AgreementID(id uuid.UUID) string { return "agr_" + strings.ReplaceAll(id.String(), "-", "") }

// ParseAgreementID reads an agreement's number back.
func ParseAgreementID(s string) (uuid.UUID, bool) {
	hexes, ok := strings.CutPrefix(s, "agr_")
	if !ok || len(hexes) != 32 {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(hexes)
	return id, err == nil
}

// CleanWhy is a company's reason for a new price, as it is shown; "" when
// it cannot be.
func CleanWhy(s string) (string, bool) {
	r := reader{}
	s = r.text("why", s, maxPriceWhy, false)
	return s, r.wrong == ""
}

// CleanFor is what one payment is for, as the person reads it; false when
// it cannot be shown. Empty is fine: the agreement's own words are used.
func CleanFor(s string) (string, bool) {
	r := reader{}
	s = r.text("for", s, maxPayFor, false)
	return s, r.wrong == "" && !Lends(s)
}

package schools

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// A family's own questions, answered at once (docs/spec/voice.md §9.4,
// §35, §36; V7): "how much I still owe for Ada", "has Ada result come
// out", "when do I pay". Read the same way on the family page (asked by
// voice or typed) and from a parent on the school's WhatsApp number, and
// answered from that family's children only: a name that is not one of
// theirs is never looked up, and the answer says whom it can answer
// about. Nothing is recorded by a question; a promise to pay ("I go pay
// half Friday, the rest next week") is read into instalments for the
// bursar to record (ReadPromise), never recorded on its own.

// AskChild is one of the family's children as an answer uses them: what
// the family page shows of them, and no more.
type AskChild struct {
	ID   uuid.UUID
	Name string
	// Terms are the child's open fees, by term, the current first.
	Terms []AskTerm
	// Account is the child's own account number, Bank its bank and
	// AccountName the name a transfer shows; PayLink an open invoice's
	// page when there is no account.
	Account, Bank, AccountName string
	PayLink                    string
	// Result is the latest published term, nil when none is.
	Result *AskResult
}

// AskTerm is one term's open fees.
type AskTerm struct {
	Term     string
	OwedKobo int64
	DueOn    *time.Time
}

// AskResult is a published term's result as the family page shows it:
// held (ready, but kept back) says nothing of the figures.
type AskResult struct {
	Term    string
	Held    bool
	Since   string // FamilyResult.Since
	Average string // "69.6%", "" when not shown
	Place   string // "2nd of 32", "" when not shown
	CardURL string
}

// OwedKobo is what is still owed for the child.
func (c AskChild) OwedKobo() int64 {
	var n int64
	for _, t := range c.Terms {
		n += t.OwedKobo
	}
	return n
}

// DueOn is the earliest due date of the child's open fees, nil for none.
func (c AskChild) DueOn() *time.Time {
	var due *time.Time
	for _, t := range c.Terms {
		if t.OwedKobo > 0 && t.DueOn != nil && (due == nil || t.DueOn.Before(*due)) {
			due = t.DueOn
		}
	}
	return due
}

// FirstName is the child's first name.
func (c AskChild) FirstName() string {
	if f := strings.Fields(c.Name); len(f) > 0 {
		return f[0]
	}
	return c.Name
}

// Ask kinds: what a question asked.
const (
	AskOwe     = "owe"         // how much is still owed
	AskResults = "result"      // has the result come out
	AskWhen    = "when"        // when the fees are due
	AskOther   = "other_child" // about a child not on the link
	AskNone    = ""            // not a question this answers
)

// FamilyAnswer is a question answered: its kind, the children it is
// about, and the words.
type FamilyAnswer struct {
	Kind     string
	Children []AskChild
	// Lines are the answer's lines, the first its heading.
	Lines []string
	// Named is a name asked about that is not one of the family's.
	Named string
}

// Text is the answer in one message.
func (a FamilyAnswer) Text() string { return strings.Join(a.Lines, "\n") }

// askWords are the words of each kind of question, English and Pidgin.
var (
	askOweWords    = []string{"owe", "owing", "balance", "remain", "remaining", "outstanding", "how much", "wetin remain", "still pay", "fees", "fee", "school fees"}
	askResultWords = []string{"result", "results", "report card", "report", "position", "average", "grade", "grades", "exam", "exams", "score", "scores"}
	askWhenWords   = []string{"when", "due", "deadline", "last day"}
	askPayWords    = []string{"pay", "paying", "payment"}
)

// askNotNames are words a question has that are not a child's name.
var askNotNames = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`i me my we our us you your una he she they them him her his hers their it its this that these those
		a an the and or but for of to in on at by with from about as so if is are was were be been being am do does did done don dey go
		has have had get got how much many what wetin when where which who whom why abeg please sir ma madam mummy daddy mum dad
		still yet now today tomorrow week month term session year fees fee school result results report card exam position average
		owe owing balance remain remaining outstanding pay paid paying payment due deadline last day come out out ready released
		children child kids kid pikin pikins both all each every one two three first second third child's my own na e no not
		tell know check see want need fit can could would will shall should`) {
		askNotNames[w] = true
	}
}

// ReadFamilyAsk reads a family's question against its children. A name
// that is not one of theirs is answered with whom it can answer about.
func ReadFamilyAsk(words string, children []AskChild, now time.Time) FamilyAnswer {
	text := " " + askNormal(words) + " "
	kind := AskNone
	switch {
	case askHas(text, askResultWords):
		kind = AskResults
	case askHas(text, askWhenWords) && (askHas(text, askPayWords) || askHas(text, askOweWords)):
		kind = AskWhen
	case askHas(text, askOweWords):
		kind = AskOwe
	}
	if kind == AskNone {
		return FamilyAnswer{}
	}
	named, other := askWho(words, children)
	if len(named) == 0 && other != "" {
		return FamilyAnswer{Kind: AskOther, Named: other, Lines: []string{"I can answer about " + askNames(children) + ". For anything else, ask the school."}}
	}
	if len(named) == 0 {
		named = children
	}
	a := FamilyAnswer{Kind: kind, Children: named}
	for _, c := range named {
		switch kind {
		case AskOwe, AskWhen:
			a.Lines = append(a.Lines, oweLines(c, kind == AskWhen)...)
		case AskResults:
			a.Lines = append(a.Lines, resultLine(c))
		}
	}
	return a
}

func oweLines(c AskChild, when bool) []string {
	owed := c.OwedKobo()
	if owed <= 0 {
		return []string{"Nothing is owed for " + c.FirstName() + "."}
	}
	line := invoicing.Naira(owed) + " still to pay for " + c.FirstName()
	if due := c.DueOn(); due != nil {
		line += ", due " + askDay(*due)
	}
	out := []string{line + "."}
	if len(c.Terms) > 1 && !when {
		for _, t := range c.Terms {
			if t.OwedKobo > 0 {
				out = append(out, t.Term+": "+invoicing.Naira(t.OwedKobo))
			}
		}
	}
	switch {
	case c.Account != "":
		acct := "Pay into " + c.FirstName() + "'s account: " + c.Account
		if c.Bank != "" {
			acct += " (" + c.Bank + ")"
		}
		if c.AccountName != "" {
			acct += ", " + c.AccountName
		}
		out = append(out, acct)
	case c.PayLink != "":
		out = append(out, "Pay: "+c.PayLink)
	}
	return out
}

func resultLine(c AskChild) string {
	r := c.Result
	switch {
	case r == nil:
		return c.FirstName() + "'s result has not come out yet."
	case r.Since == SinceCorrected:
		return "Yes, " + c.FirstName() + "'s " + r.Term + " result is out. It was put right after this link was sent: ask for a new link to see it as it is now."
	case r.Since == SinceReleased:
		return "Yes, " + c.FirstName() + "'s " + r.Term + " result is out. The school released it after this link was sent: ask for a new link to see it."
	case r.Held:
		return c.FirstName() + "'s " + r.Term + " result is ready; the school will release it. Ask the school."
	}
	line := "Yes, " + c.FirstName() + "'s " + r.Term + " result is out"
	var parts []string
	if r.Average != "" {
		parts = append(parts, r.Average+" average")
	}
	if r.Place != "" {
		parts = append(parts, r.Place)
	}
	if len(parts) > 0 {
		line += ": " + strings.Join(parts, ", ")
	}
	line += "."
	if r.CardURL != "" {
		line += " See " + c.FirstName() + "'s report card: " + r.CardURL
	}
	return line
}

// askNames says the children's first names: "Ada and Tolu".
func askNames(children []AskChild) string {
	var names []string
	for _, c := range children {
		names = append(names, c.FirstName())
	}
	switch len(names) {
	case 0:
		return "your children"
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// AskNames says whom a family's answers are about: "Ada and Tolu".
func AskNames(children []AskChild) string { return askNames(children) }

// AskWho are the family's children words name (none when it names none
// of them).
func AskWho(words string, children []AskChild) []AskChild {
	named, _ := askWho(words, children)
	return named
}

// askWho finds the children a question names, by any of their names; or
// a name that is none of theirs.
func askWho(words string, children []AskChild) ([]AskChild, string) {
	toks := askTokens(words)
	var named []AskChild
	matched := map[string]bool{}
	for _, c := range children {
		for _, n := range strings.Fields(strings.ToLower(c.Name)) {
			n = strings.Trim(n, ".,'")
			if len(n) < 2 {
				continue
			}
			for _, t := range toks {
				if t.lower == n || strings.TrimSuffix(t.lower, "'s") == n || strings.TrimSuffix(t.lower, "s") == n && len(n) > 3 {
					if !slices.ContainsFunc(named, func(x AskChild) bool { return x.ID == c.ID }) {
						named = append(named, c)
					}
					matched[t.lower] = true
				}
			}
		}
	}
	if len(named) > 0 {
		return named, ""
	}
	// A name: a word written with a capital (as the speech service writes
	// names) that is not the first and not a common word, or the word
	// after "for".
	for i, t := range toks {
		base := strings.TrimSuffix(t.lower, "'s")
		if askNotNames[base] || matched[t.lower] || len([]rune(base)) < 2 || !askLetters(base) {
			continue
		}
		if (i > 0 && t.capital) || (i > 0 && toks[i-1].lower == "for") {
			return nil, strings.TrimSuffix(t.raw, "'s")
		}
	}
	return nil, ""
}

type askToken struct {
	raw, lower string
	capital    bool
}

func askTokens(words string) []askToken {
	var out []askToken
	for _, f := range strings.FieldsFunc(words, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '’'
	}) {
		f = strings.ReplaceAll(strings.Trim(f, "'’"), "’", "'")
		if f == "" {
			continue
		}
		r := []rune(f)
		out = append(out, askToken{raw: f, lower: strings.ToLower(f), capital: unicode.IsUpper(r[0])})
	}
	return out
}

func askLetters(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && r != '\'' {
			return false
		}
	}
	return true
}

// askNormal is words lower-cased, with their marks made spaces.
func askNormal(words string) string {
	var b strings.Builder
	for _, t := range askTokens(words) {
		b.WriteString(strings.TrimSuffix(t.lower, "'s"))
		b.WriteByte(' ')
	}
	return strings.TrimSpace(b.String())
}

// askHas reports whether text (spaced at both ends) has one of the words.
func askHas(text string, words []string) bool {
	for _, w := range words {
		if strings.Contains(text, " "+w+" ") {
			return true
		}
	}
	return false
}

// --- a promise to pay ---

// askLagos is where a promise's days are counted.
var askLagos = func() *time.Location {
	l, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		return time.FixedZone("WAT", 3600)
	}
	return l
}()

// ReadPromise reads a promise to pay ("I go pay half Friday, the rest next
// week"; "I will pay 20,000 tomorrow and the balance on Monday") into
// instalments, against what is owed; ok is false when it is not one, or
// when any part lacks an amount or a day. Parts: "half", "all", "the
// rest" (what is left), or a figure; days: today, tomorrow, a weekday,
// next week, month end.
func ReadPromise(words string, owedKobo int64, now time.Time) ([]Instalment, bool) {
	text := " " + askNormal(understanding.SpokenNumbers(words)) + " "
	if !askHas(text, []string{"pay", "go pay", "will pay", "send", "bring", "balance"}) {
		return nil, false
	}
	// A question is never a promise.
	if askHas(text, []string{"how much", "wetin", "when", "has", "is"}) && strings.Contains(words, "?") {
		return nil, false
	}
	parts := promiseParts(words)
	if len(parts) == 0 || len(parts) > 6 {
		return nil, false
	}
	today := now.In(askLagos)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, askLagos)
	var out []Instalment
	var sum int64
	for _, p := range parts {
		pt := " " + askNormal(understanding.SpokenNumbers(p)) + " "
		day, ok := promiseDay(pt, today)
		if !ok {
			return nil, false
		}
		var amount int64
		switch {
		case askHas(pt, []string{"rest", "remaining", "remain", "balance", "the remaining"}):
			amount = owedKobo - sum
		case askHas(pt, []string{"half"}):
			amount = owedKobo / 2
		case askHas(pt, []string{"all", "everything", "full", "complete"}):
			amount = owedKobo - sum
		default:
			amount = promiseAmount(understanding.SpokenNumbers(p))
		}
		if amount <= 0 {
			return nil, false
		}
		sum += amount
		out = append(out, Instalment{AmountKobo: amount, DueOn: day.Format(time.DateOnly)})
	}
	slices.SortStableFunc(out, func(a, b Instalment) int { return strings.Compare(a.DueOn, b.DueOn) })
	return out, true
}

// promiseParts cuts a promise at its joins: "and", "then", a comma, "the
// rest", "balance".
func promiseParts(words string) []string {
	s := " " + strings.ToLower(words) + " "
	for _, j := range []string{",", ";", " and ", " then ", " plus "} {
		s = strings.ReplaceAll(s, j, "|")
	}
	for _, j := range []string{" the rest ", " the balance ", " the remaining ", " remaining "} {
		s = strings.ReplaceAll(s, j, "|"+j)
	}
	var out []string
	for _, p := range strings.Split(s, "|") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	// A part with no day takes the next one's ("half and the rest on
	// Friday" is two parts on Friday only if each says it): kept as said.
	return out
}

// promiseAmount is a figure said as money in a part: "20,000", "20k",
// "₦20,000", "20 thousand".
func promiseAmount(p string) int64 {
	if k := understanding.AmountIn(p); k > 0 {
		return k
	}
	for _, f := range strings.Fields(strings.NewReplacer(",", "", "₦", "", "naira", "").Replace(strings.ToLower(p))) {
		mult := int64(1)
		switch {
		case strings.HasSuffix(f, "k"):
			f, mult = strings.TrimSuffix(f, "k"), 1000
		case strings.HasSuffix(f, "m"):
			f, mult = strings.TrimSuffix(f, "m"), 1000000
		}
		if n, err := strconv.ParseFloat(f, 64); err == nil && n > 0 {
			return int64(n * float64(mult) * 100)
		}
	}
	return 0
}

var promiseWeekdays = map[string]time.Weekday{"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday,
	"thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday}

// promiseDay is the day a part names, from today on.
func promiseDay(pt string, today time.Time) (time.Time, bool) {
	switch {
	case askHas(pt, []string{"today", "now", "this evening"}):
		return today, true
	case askHas(pt, []string{"tomorrow", "tomorrow morning", "tmrw"}):
		return today.AddDate(0, 0, 1), true
	case askHas(pt, []string{"next week"}):
		// Monday of next week.
		d := today.AddDate(0, 0, 7-(int(today.Weekday())+6)%7)
		return d, true
	case askHas(pt, []string{"month end", "end of the month", "end of month", "end month"}):
		return time.Date(today.Year(), today.Month()+1, 0, 0, 0, 0, 0, askLagos), true
	case askHas(pt, []string{"next month"}):
		return time.Date(today.Year(), today.Month()+1, 1, 0, 0, 0, 0, askLagos), true
	}
	for name, wd := range promiseWeekdays {
		if askHas(pt, []string{name, name[:3]}) {
			ahead := (int(wd) - int(today.Weekday()) + 7) % 7
			if ahead == 0 {
				ahead = 7
			}
			if askHas(pt, []string{"next " + name}) && ahead < 7 {
				ahead += 7
			}
			return today.AddDate(0, 0, ahead), true
		}
	}
	return time.Time{}, false
}

// PromiseLine says instalments in a line: "₦22,500 by Fri 12 Dec, ₦22,500
// by Mon 15 Dec".
func PromiseLine(list []Instalment) string {
	var parts []string
	for _, in := range list {
		d, err := time.Parse(time.DateOnly, in.DueOn)
		if err != nil {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s by %s", invoicing.Naira(in.AmountKobo), d.Format("Mon 2 Jan")))
	}
	return strings.Join(parts, ", ")
}

// --- the record's side (the api role) ---

// GuardianFamily is the family a guardian's subject (their phone's) is
// in, uuid.Nil for none.
func GuardianFamily(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, subject string) (uuid.UUID, error) {
	var fam uuid.UUID
	err := tx.QueryRow(ctx, `SELECT family_id FROM school_guardians WHERE tenant_id = $1 AND subject_id = $2`, tenant, subject).Scan(&fam)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return fam, err
}

// AskChildren are a family's children as its answers use them, read from
// the record as the family page shows them: open fees by term, the
// account on the school's issuing connection, and the latest published
// result. page is the family page's link (with its token), from which a
// card's link is made; "" for none.
func (s *Schools) AskChildren(ctx context.Context, tx pgx.Tx, tenant, family uuid.UUID, page string) ([]AskChild, error) {
	view, err := s.familyView(ctx, tx, tenant, family)
	if err != nil {
		return nil, err
	}
	students, err := s.listStudents(ctx, tx, tenant, `s.family_id = $2`, &family)
	if err != nil {
		return nil, err
	}
	var channel *string
	if err := tx.QueryRow(ctx, `SELECT issuing_channel FROM school_settings WHERE tenant_id = $1`, tenant).Scan(&channel); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	var out []AskChild
	for _, st := range students {
		if st.Status != "active" {
			continue
		}
		c := AskChild{ID: st.ID, Name: view.Names[st.ID.String()], AccountName: view.AccountNames[st.ID.String()]}
		if c.Name == "" || c.Name == Erased {
			continue
		}
		accounts, err := s.StudentAccounts(ctx, tx, tenant, st.ID)
		if err != nil {
			return nil, err
		}
		for _, a := range accounts {
			if a.Status == "issued" && a.AccountNumber != "" && (channel == nil || a.Connection == *channel) {
				c.Account, c.Bank = a.AccountNumber, a.BankName
				break
			}
		}
		rows, err := tx.Query(ctx, `SELECT i.id, t.name || ' ' || ss.label, i.total_kobo - i.paid_kobo, i.due_on FROM school_term_invoices ti
			JOIN customer_invoices i ON i.id = ti.invoice_id AND i.sent_at IS NOT NULL
			JOIN school_terms t ON t.id = ti.term_id JOIN school_sessions ss ON ss.id = t.session_id
			WHERE ti.tenant_id = $1 AND ti.student_id = $2 AND i.status IN ('sent', 'part_paid', 'overdue')
			ORDER BY t.current DESC, t.starts_on DESC`, tenant, st.ID)
		if err != nil {
			return nil, err
		}
		type open struct {
			id    uuid.UUID
			term  AskTerm
			dueOn *time.Time
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (open, error) {
			var o open
			err := r.Scan(&o.id, &o.term.Term, &o.term.OwedKobo, &o.dueOn)
			o.term.DueOn = o.dueOn
			return o, err
		})
		if err != nil {
			return nil, err
		}
		for _, o := range list {
			if o.term.OwedKobo <= 0 {
				continue
			}
			c.Terms = append(c.Terms, o.term)
			if c.Account == "" && c.PayLink == "" {
				c.PayLink = view.InvoiceLinks[o.id.String()]
			}
		}
		if rs := view.Results[st.ID.String()]; len(rs) > 0 {
			c.Result = AskResultOf(rs[0], page)
		}
		out = append(out, c)
	}
	return out, nil
}

// AskResultOf is a published term as an answer says it; page is the
// family page's link, for the card's ("" for none).
func AskResultOf(x FamilyResult, page string) *AskResult {
	r := &AskResult{Term: x.Term, Held: x.Held, Since: x.Since}
	if x.Held || x.Since != "" {
		return r
	}
	if x.Average != nil {
		r.Average = strconv.FormatFloat(*x.Average, 'f', 1, 64) + "%"
	}
	if x.Positions && x.Position > 0 && x.Of > 0 {
		r.Place = Ordinal(x.Position)
		if x.Tied {
			r.Place += " (tied)"
		}
		r.Place += " of " + strconv.Itoa(x.Of)
	}
	if page != "" && x.Key != "" && x.CardID != uuid.Nil {
		r.CardURL = page + "/card/" + x.CardID.String()
	}
	return r
}

// askDay is a day as an answer says it: "7 Sep", with its year when it is
// not this year's.
func askDay(d time.Time) string {
	if d.Year() != time.Now().In(askLagos).Year() {
		return d.Format("2 Jan 2006")
	}
	return d.Format("2 Jan")
}

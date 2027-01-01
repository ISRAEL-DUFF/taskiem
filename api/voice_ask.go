package api

// Asking, not sorting (docs/spec/voice.md §25.3): what Taskiem could not
// finish it asks about in a sentence, one question each, the smallest
// thing needed, with likely answers as taps where there are some:
//
//   - amount: "How much were the 3 Indomie?" (the usual price as a tap);
//   - customer: "Who is Bisi?" (the closest names);
//   - confirm: "₦150,000 for 2 bags of rice: is that right?" (Yes, It was
//     ₦15,000); a held message, "Send Kemi her invoice for ₦18,500?"; a
//     payment, "Pay Chidi Okeke ₦45,000?";
//   - again: "I didn't catch that one. Play it and tell me?";
//   - words: what the chat itself asked, answered in words.
//
// POST …/{id}/answer {value | words}, or a recording (Answer by voice),
// finishes what was said: the answer is put in the place of what was
// missing, and the whole is read again, as if said so.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// VoiceChoice is one of a question's taps: its words, and the answer it
// gives.
type VoiceChoice struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// voiceReading is what the reader made of the words: the action, its
// values, what is missing or in doubt.
type voiceReading struct {
	er engineReading
	a  chatAction
	ok bool
}

// voiceQuestion is what is asked, its kind and its taps.
type voiceQuestion struct {
	ask, text string
	choices   []VoiceChoice
	// pay: a payment waiting for one thing (pay_ask.go); its answer goes
	// in the place of what was missing.
	pay *payAsk
}

const (
	voiceAskAgainHeard = "I didn't catch that one. Play it and tell me?"
	voiceAskAgainOver  = "I kept this but couldn't read it this month. Play it and tell me what to do?"
	voiceAskAgainDay   = "I kept this but couldn't read more today. Play it and tell me what to do?"
	voiceAskAgain      = "I couldn't read this one. Play it and tell me what you said?"
)

// voiceAgain asks for a recording with no words read.
func voiceAgain(reason string) voiceQuestion {
	switch reason {
	case "Nothing was heard":
		return voiceQuestion{ask: "again", text: voiceAskAgainHeard}
	case voiceOverMonth:
		return voiceQuestion{ask: "again", text: voiceAskAgainOver}
	case voiceOverDay:
		return voiceQuestion{ask: "again", text: voiceAskAgainDay}
	}
	return voiceQuestion{ask: "again", text: voiceAskAgain}
}

// voiceMoneyField is an action's money field: the one an amount fills.
func voiceMoneyField(a chatAction) string {
	for _, f := range a.Fields {
		if f.Kind == "money" {
			return f.Key
		}
	}
	return ""
}

// voiceUms are the sounds said while thinking: never a thing sold.
var voiceUms = regexp.MustCompile(`(?i)[\s,]*\b(?:uh+|um+|er+m?|ehm|hmm+)\b[,]?`)

// voiceUnUm takes the ums out of what was said.
func voiceUnUm(s string) string {
	return strings.Join(strings.Fields(voiceUms.ReplaceAllString(s, " ")), " ")
}

// voiceAskFor is the question a command that waits asks, from what the
// reader made of its words.
func (s *Server) voiceAskFor(ctx context.Context, j voiceJob, e voiceEnd, rd voiceReading) voiceQuestion {
	v := map[string]string{}
	if rd.ok {
		for k, x := range rd.er.Values {
			v[k] = strings.Trim(voiceUnUm(x), " ,.")
		}
	}
	money := ""
	if rd.ok {
		money = voiceMoneyField(rd.a)
	}
	amount := func() string {
		if k, ok := parseKobo(v[money]); ok && money != "" {
			return naira(k)
		}
		return ""
	}
	switch e.state {
	case "held":
		who, much := strings.TrimSpace(v["who"]), amount()
		switch {
		case e.action == "auto.run":
			return voiceQuestion{ask: "confirm", text: "Run this?"}
		case rd.a.ID == "money.invoice" && who != "" && much != "":
			return voiceQuestion{ask: "confirm", text: "Send " + who + " the invoice for " + much + "?"}
		case e.reminder != nil && e.reminder.Families <= 1 && e.reminder.Guardian != nil && e.reminder.Guardian.Name != "":
			// To the parent, never "to Ike Okafor", who is the child.
			return voiceQuestion{ask: "confirm", text: "Send it to " + e.reminder.Guardian.Name + "?"}
		case e.reminder != nil && e.reminder.Families > 1:
			return voiceQuestion{ask: "confirm", text: "Send them?"}
		case who != "":
			return voiceQuestion{ask: "confirm", text: "Send it to " + who + "?"}
		}
		return voiceQuestion{ask: "confirm", text: "Send this?"}
	case "ready_to_pay":
		// Read back as the bank and the line have it (VC2): who the bank
		// says the account is, the bank, the account masked, how much and
		// what for; a big amount said so.
		if what, ok := strings.CutPrefix(voiceFirstLine(e.line), "Ready to pay "); ok {
			q := voiceQuestion{ask: "confirm", text: "Pay " + strings.TrimSuffix(strings.TrimSpace(what), ".") + "?"}
			if k, ok := parseKobo(v[money]); ok && money != "" {
				if big, _ := s.voiceBigFigure(ctx, j.tenant); big > 0 && k > big {
					q.text += " It is a big amount: check it was heard right."
				}
			}
			return q
		}
		who, much := strings.TrimSpace(v["who"]), amount()
		if who != "" && much != "" {
			return voiceQuestion{ask: "confirm", text: "Pay " + who + " " + much + "?"}
		}
		// A purchase (VC1): what it buys, as its line says it.
		if what, ok := strings.CutPrefix(voiceFirstLine(e.line), "Ready to buy "); ok {
			return voiceQuestion{ask: "confirm", text: "Buy " + strings.TrimSuffix(strings.TrimSpace(what), ".") + "?"}
		}
		return voiceQuestion{ask: "confirm", text: "Pay this?"}
	case "waiting":
		q := voiceQuestion{ask: "confirm", choices: []VoiceChoice{{Label: "Yes", Value: "yes"}}}
		k, _ := parseKobo(v[money])
		what := strings.TrimSpace(v["what"])
		switch {
		case k > 0 && what != "":
			q.text = naira(k) + " for " + voiceMany(what) + ": is that right?"
		case k > 0:
			q.text = naira(k) + ": is that right?"
		default:
			q.text = "Shall I do it?"
		}
		// A big figure is most often a nought too many.
		if k >= 1000 && strings.Contains(e.reason, "big amount") {
			q.choices = append(q.choices, VoiceChoice{Label: "It was " + naira(k/10), Value: strconv.FormatInt(k/10, 10)})
		}
		return q
	case "unsorted":
	default:
		return voiceQuestion{}
	}
	if j.words == "" {
		return voiceAgain(e.reason)
	}
	if rd.ok {
		missing := append(slices.Clone(rd.er.Missing), rd.er.Unsure...)
		for _, f := range rd.a.Fields {
			if !slices.Contains(missing, f.Key) {
				continue
			}
			switch {
			case f.Kind == "money":
				q := voiceQuestion{ask: "amount", text: f.Ask}
				if what := strings.TrimSpace(v["what"]); what != "" && rd.a.ID == "sales.sell" {
					q.text = "How much " + voiceWasWere(what) + " " + voiceThe(voiceMany(what)) + "?"
					q.choices = s.voiceUsualPrices(ctx, j.tenant, what)
				}
				return q
			case f.Key == "who":
				name := strings.TrimSpace(v["who"])
				if name == "" {
					return voiceQuestion{ask: "customer", text: f.Ask}
				}
				return voiceQuestion{ask: "customer", text: "Who is " + name + "?", choices: s.voiceCloseNames(ctx, j, name)}
			default:
				return voiceQuestion{ask: "words", text: f.Ask}
			}
		}
	}
	// What the chat itself asked, answered in words.
	if q := strings.TrimSpace(e.reason); strings.HasSuffix(q, "?") {
		return voiceQuestion{ask: "words", text: q}
	}
	return voiceQuestion{ask: "words", text: voiceUnsure}
}

// voiceNotNow is what is asked when reading the words failed.
const voiceNotNow = "I couldn't read this just now. Tell me again what you said?"

// voiceUnsure is what is asked when nothing better is known to ask.
const voiceUnsure = "I wasn't sure what to do with this. What did you mean?"

// voiceNewCustomer is the question when the chat found no customer of
// the name said, or only others like it, and may make one (B2 "Someone
// new", VF9): "Who is Bisi?", the closest names in the book as taps, and
// *Someone new*, which makes them as said, with no phone yet. false when
// the chat asks nothing of the kind.
func (s *Server) voiceNewCustomer(ctx context.Context, j voiceJob, c *chat) (voiceQuestion, bool) {
	d := c.data.Debt
	if d == nil || c.state == stateIdle || d.Name == "" || d.Phase != "phone" && (d.Phase != "pick" || d.Op != "owes") {
		return voiceQuestion{}, false
	}
	q := voiceQuestion{ask: "customer", text: "Who is " + d.Name + "? They're not in your customers yet.", choices: s.voiceCloseNames(ctx, j, d.Name)}
	q.choices = append(q.choices, VoiceChoice{Label: "Someone new", Value: voiceSomeoneNew})
	return q, true
}

// voiceCreditWho is the question for a sale on credit to a name that is
// no customer's own: the customers found by it (found, one known only by
// an invoice too), then the closest names in the book, three at most, and
// Someone new.
func (s *Server) voiceCreditWho(ctx context.Context, j voiceJob, name string, found []string) voiceQuestion {
	q := voiceQuestion{ask: "customer", text: "Who is " + name + "? They're not in your customers by that name."}
	add := func(n string) {
		if len(q.choices) < 3 && !slices.ContainsFunc(q.choices, func(c VoiceChoice) bool { return strings.EqualFold(c.Value, n) }) {
			q.choices = append(q.choices, VoiceChoice{Label: n, Value: n})
		}
	}
	for _, n := range found {
		add(n)
	}
	for _, c := range s.voiceCloseNames(ctx, j, name) {
		add(c.Value)
	}
	q.choices = append(q.choices, VoiceChoice{Label: "Someone new", Value: voiceSomeoneNew})
	return q
}

// voiceTellSomeone is a task given to nobody by name yet.
var voiceTellSomeone = regexp.MustCompile(`(?i)^(\s*(?:(?:please|abeg)[\s,]+)?(?:tell|ask|remind|get)\s+)(?:someone|somebody|anyone|anybody)(\s+(?:to|say|make)\b.*)$`)

// voicePaidFirst is "paid Tunde 5,000" with no one said before "paid":
// Tunde paid you, or you paid Tunde.
var voicePaidFirst = regexp.MustCompile(`(?i)^\s*paid\s+`)

// voiceWhich is the question when two readings are as likely (B2 "Which",
// VF9): "paid Tunde 5,000" is read by the chat as Tunde paying you, but
// may be you paying Tunde. Each tap is the words said the one way ("Tunde
// paid 5000", "paid 5000 to Tunde"), read again as if said so. false when
// the words are not of that kind.
func voiceWhich(words string, rd voiceReading) (voiceQuestion, bool) {
	if !rd.ok || rd.a.ID != "owe.paid" || !voicePaidFirst.MatchString(words) {
		return voiceQuestion{}, false
	}
	who := strings.Trim(voiceUnUm(rd.er.Values["who"]), " ,.")
	k, ok := parseKobo(rd.er.Values["amount"])
	if who == "" || !ok {
		return voiceQuestion{}, false
	}
	much, figure := naira(k), strconv.FormatInt(k/100, 10)
	how := strings.TrimSpace(rd.er.Values["how"])
	in := who + " paid " + figure
	if how != "" {
		in += " " + how
	}
	return voiceQuestion{ask: "which", text: "Did " + who + " pay you, or did you pay " + who + "?", choices: []VoiceChoice{
		{Label: who + " paid you " + much, Value: in},
		// Money that went out, as the chat records it ("paid 5000 to
		// Tunde" would be read as Tunde paying again).
		{Label: "You paid " + who + " " + much, Value: "spent " + figure + " on " + who},
	}}, true
}

var (
	// voicePaidIn: the money came in ("he paid me", "Tunde paid", "they did").
	voicePaidIn = regexp.MustCompile(`(?i)\bpaid\s+(?:me|us)\b|\b(?:he|she|they|him|her|them)\s+(?:paid|did)\b|\bfrom\s+(?:him|her|them)\b`)
	// voicePaidOut: the money went out ("I paid him", "we did", "to him").
	voicePaidOut = regexp.MustCompile(`(?i)\b(?:i|we)\s+(?:paid|did|gave)\b|\bto\s+(?:him|her|them)\b`)
)

// voicePaidWay reads which way an answer in words says the money went:
// "in" (they paid you), "out" (you paid them), or "" when it says neither
// or both. who's own name counts as "he" ("Tunde paid me", "Tunde did").
func voicePaidWay(answer, who string) string {
	a := answer
	if who != "" {
		a = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(who)+`\b`).ReplaceAllString(a, "he")
	}
	in, out := voicePaidIn.MatchString(a), voicePaidOut.MatchString(a)
	switch {
	case in && !out:
		return "in"
	case out && !in:
		return "out"
	}
	return ""
}

// voiceFirstLine is a line's first part: before a new line or " · ".
func voiceFirstLine(line string) string {
	line, _, _ = strings.Cut(line, "\n")
	line, _, _ = strings.Cut(line, " · ")
	return strings.TrimSpace(line)
}

// voiceSomeoneNew is the answer that makes the customer said, new.
const voiceSomeoneNew = "new"

// voiceNewKey marks a reading answered with Someone new: the chat's ask
// for the new customer's phone is skipped for the person.
type voiceNewKey struct{}

// voiceWasWere: "How much was the rice?", "How much were the 3 Indomie?".
func voiceWasWere(what string) string {
	if n, _ := voiceQuantity(what); n > 1 {
		return "were"
	}
	return "was"
}

// voiceThe puts "the" before what was sold, as said.
func voiceThe(what string) string {
	if strings.HasPrefix(strings.ToLower(what), "the ") {
		return what
	}
	return "the " + what
}

var voiceSmallNumbers = map[string]int64{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7,
	"eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "twenty": 20}

// voiceQuantity reads the count at the start of what was sold: 3, or
// three; and the rest, the thing.
func voiceQuantity(what string) (int64, string) {
	f := strings.Fields(what)
	if len(f) == 0 {
		return 0, ""
	}
	if n, err := strconv.ParseInt(f[0], 10, 64); err == nil && n > 0 {
		return n, strings.Join(f[1:], " ")
	}
	if n, ok := voiceSmallNumbers[strings.ToLower(f[0])]; ok {
		return n, strings.Join(f[1:], " ")
	}
	return 1, what
}

// voiceUsualPrices are the taps for how much: the catalogue's price for
// what was sold, times how many.
func (s *Server) voiceUsualPrices(ctx context.Context, tenant uuid.UUID, what string) []VoiceChoice {
	n, thing := voiceQuantity(what)
	thing = strings.ToLower(strings.TrimSpace(thing))
	if thing == "" {
		return nil
	}
	var price int64
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		items, err := storefront.Catalogue(ctx, tx, tenant)
		for _, it := range items {
			name := strings.ToLower(it.Name)
			if it.PriceKobo == nil || *it.PriceKobo <= 0 || name == "" {
				continue
			}
			if name == thing || strings.Contains(thing, name) || strings.Contains(name, strings.TrimSuffix(thing, "s")) {
				price = *it.PriceKobo
				break
			}
		}
		return err
	})
	if price <= 0 {
		return nil
	}
	out := []VoiceChoice{{Label: naira(price * n), Value: strconv.FormatInt(price*n, 10)}}
	if n > 1 {
		out[0].Label = naira(price*n) + " (" + strconv.FormatInt(n, 10) + " at " + naira(price) + ")"
	}
	return out
}

// voiceCloseNames are the business's customers whose names are closest
// to the one said, three at most: only for one who may see the customer
// book (invoice.manage), who said it and who sorts it, else none.
func (s *Server) voiceCloseNames(ctx context.Context, j voiceJob, said string) []VoiceChoice {
	if p, err := s.voicePrincipal(ctx, j); err != nil || !p.Can(PermInvoiceManage) {
		return nil
	}
	if j.by != uuid.Nil && j.by != j.user {
		by, err := s.principalOf(ctx, j.tenant, j.by)
		if err != nil || !by.Can(PermInvoiceManage) {
			return nil
		}
	}
	heard := said
	said = strings.ToLower(said)
	type near struct {
		name string
		d    int
	}
	var all []near
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT search FROM invoice_customers WHERE tenant_id = $1 AND search <> '' AND search <> '(erased)' AND merged_into IS NULL LIMIT 2000`, j.tenant)
		if err != nil {
			return err
		}
		names, err := pgx.CollectRows(rows, pgx.RowTo[string])
		for _, n := range names {
			lower := strings.ToLower(n)
			first := strings.Fields(lower)
			d := voiceDistance(said, lower)
			if len(first) > 0 {
				d = min(d, voiceDistance(said, first[0]))
			}
			if strings.HasPrefix(lower, said) || len(said) >= 3 && strings.HasPrefix(first[0], said[:3]) {
				d = min(d, 1)
			}
			// Or it sounds like it ("BC" for Bisi, VT10).
			if _, ok := voice.SoundApart(heard, lower); ok {
				d = min(d, 1)
			} else if len(first) > 0 {
				if _, ok := voice.SoundApart(heard, first[0]); ok {
					d = min(d, 1)
				}
			}
			if d <= 2 {
				all = append(all, near{voiceTitle(n), d})
			}
		}
		return err
	})
	slices.SortStableFunc(all, func(a, b near) int { return a.d - b.d })
	var out []VoiceChoice
	for _, n := range all {
		if len(out) == 3 {
			break
		}
		out = append(out, VoiceChoice{Label: n.name, Value: n.name})
	}
	return out
}

// voiceDistance is the edit distance between two short words.
func voiceDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for i := range prev {
		prev[i] = i
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for k := 1; k <= len(rb); k++ {
			cost := 1
			if ra[i-1] == rb[k-1] {
				cost = 0
			}
			cur[k] = min(prev[k]+1, cur[k-1]+1, prev[k-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// voiceFiller is what trails half-said words: "for", "uh", a comma.
var voiceFiller = regexp.MustCompile(`(?i)(?:[\s,.]+|\b(?:for|at|to|uh|um|er|and)\b)+$`)

// voiceMoneyWord is the money's own word after an amount.
var voiceMoneyWord = regexp.MustCompile(`(?i)\s*\bnaira\b[\s.]*(?:only)?[\s.]*$`)

// voiceAnswered is the words read again once a question is answered: the
// answer in the place of what was missing. yes: a Yes, for the person.
func (s *Server) voiceAnswered(ctx context.Context, j voiceJob, ask, value, words string) (string, bool, error) {
	answer := strings.TrimSpace(value)
	if answer == "" {
		answer = strings.TrimSpace(words)
	}
	if answer == "" {
		return "", false, fmt.Errorf("%w: answer with a choice, words or a recording", errBadRequest)
	}
	if ask == "again" || j.words == "" {
		return answer, false, nil
	}
	// A rider's question: which delivery, or the cash (voice_riders.go).
	if ask == "delivery" || ask == "cash" {
		return s.voiceRiderAnswered(ctx, j, ask, value, answer), false, nil
	}
	// The words as kept, with the numbers said in words as figures, as
	// when first read ("spent twelve k" is ₦12,000 once the rest is said).
	j.words = voiceToRead(j.words)
	if ask == "confirm" && (strings.EqualFold(answer, "yes") || value == "" && voiceYesWords.MatchString(answer)) {
		return j.words, true, nil
	}
	if m := voiceTellSomeone.FindStringSubmatch(j.words); m != nil && value == "" && (ask == "words" || ask == "customer") {
		// "Tell someone to call the caterer", asked who: who it is takes
		// the place of "someone".
		if who, ok := officeWho(answer); ok {
			return m[1] + who + m[2], false, nil
		}
	}
	if (ask == "words" || ask == "pick") && value == "" {
		if said, ok := voiceNamedAnswer(j.words, answer); ok {
			return said, false, nil // whose order, rider or booking (VT5)
		}
	}
	if ask == "pick" {
		// A tap is the words said with the choice (a bill's company or
		// plan); words given are added to what was said.
		if value != "" {
			return value, false, nil
		}
		return voiceFiller.ReplaceAllString(j.words, "") + " " + answer, false, nil
	}
	if ask == "which" {
		// One of the two readings, never other words in their place: a
		// tap's value, or words that say which way the money went ("he
		// paid me", "I paid him"). A tap is the person's Yes: the amount
		// was on it.
		_, _, _, rd := s.voiceKind(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id))
		q, ok := voiceWhich(j.words, rd)
		if !ok {
			return "", false, fmt.Errorf("%w: this can no longer be answered this way: change the words instead", errConflict)
		}
		for _, c := range q.choices {
			if value != "" && value == c.Value {
				return c.Value, true, nil
			}
		}
		if value == "" {
			switch voicePaidWay(answer, strings.TrimSpace(rd.er.Values["who"])) {
			case "in":
				return q.choices[0].Value, false, nil
			case "out":
				return q.choices[1].Value, false, nil
			}
		}
		return "", false, fmt.Errorf("%w: tap one of the two, or say who paid whom (\"he paid me\", \"I paid him\")", errBadRequest)
	}
	_, _, _, rd := s.voiceKind(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id))
	set := func(key, to string) (string, bool) {
		if !rd.ok || rd.a.Make == nil || key == "" {
			return "", false
		}
		v := map[string]string{}
		for k, x := range rd.er.Values {
			v[k] = strings.Trim(voiceUnUm(x), " ,.")
		}
		v[key] = to
		out := strings.TrimSpace(rd.a.Make(v))
		return out, out != ""
	}
	// An amount: a tap's kobo, or one said or typed.
	kobo := func() (int64, bool) {
		if value != "" {
			k, err := strconv.ParseInt(value, 10, 64)
			return k, err == nil && k > 0
		}
		for _, en := range understanding.Read(answer, understanding.Options{}).Entities {
			if en.Kind == understanding.KindAmount {
				k, err := strconv.ParseInt(en.Value, 10, 64)
				return k, err == nil && k > 0
			}
		}
		if k, ok := parseKobo(answer); ok && k > 0 {
			return k, true
		}
		// "one thousand naira" is ₦1,000.
		if k, ok := parseKobo(voiceMoneyWord.ReplaceAllString(voiceToRead(answer), "")); ok && k > 0 {
			return k, true
		}
		return 0, false
	}
	switch ask {
	case "amount", "confirm":
		if k, ok := kobo(); ok {
			naira := strconv.FormatInt(k/100, 10)
			if k%100 != 0 {
				naira = fmt.Sprintf("%d.%02d", k/100, k%100)
			}
			if out, ok := set(voiceMoneyField(rd.a), naira); ok {
				return out, ask == "confirm", nil
			}
			if m := payNoAmount.FindStringSubmatch(j.words); m != nil {
				// "Pay Bayo", asked how much (voice_pay_words.go).
				return "pay " + m[1] + " " + naira, false, nil
			}
			return voiceFiller.ReplaceAllString(j.words, "") + " for " + naira, false, nil
		}
		if ask == "amount" && !strings.ContainsAny(voiceToRead(answer), "0123456789") && !creditWordRe.MatchString(" "+answer) {
			// No amount in it: asked again, never put with what was said.
			return "", false, fmt.Errorf("%w: that has no amount in it: answer with how much, like 2,000", errBadRequest)
		}
	case "customer":
		if out := s.voiceCreditTo(ctx, j, answer); out != "" {
			return out, false, nil
		}
		if voiceOnCredit(rd) {
			// Who a sale on credit is to. Its price was settled before who
			// was asked, so it is not asked about again.
			if out, ok := set("paid", "credit to "+answer); ok {
				return out, true, nil
			}
		}
		// Which student, by the class said ("the one in JSS 2").
		if who := strings.TrimSpace(rd.er.Values["who"]); value == "" && who != "" && strings.HasPrefix(rd.a.ID, "school.") {
			answer, j.words = schoolWhich(who, answer), schoolClassSaid(j.words)
		}
		if out, ok := set("who", answer); ok {
			return out, false, nil
		}
		if said := strings.TrimSpace(rd.er.Values["who"]); said != "" {
			if i := strings.Index(strings.ToLower(j.words), strings.ToLower(said)); i >= 0 {
				return j.words[:i] + answer + j.words[i+len(said):], false, nil
			}
		}
	}
	// The first thing still missing, filled with the words given.
	if rd.ok {
		for _, f := range rd.a.Fields {
			if slices.Contains(rd.er.Missing, f.Key) {
				if out, ok := set(f.Key, answer); ok {
					return out, false, nil
				}
				break
			}
		}
	}
	return voiceFiller.ReplaceAllString(j.words, "") + " " + answer, false, nil
}

// voiceAnswer is POST …/{id}/answer: {value} (a tap), {words} (typed),
// or a multipart form with a file (Answer by voice; its own microphone, so
// the answer is never taken for a new command). Only one who may sort the
// command answers it, checked before any answer by voice is heard; its
// seconds count in the allowance as a recording's do. The answer is read
// as who said the command, with their rights.
func (s *Server) voiceAnswer(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		Value string `json:"value"`
		Words string `json:"words"`
	}
	var heard *voiceHeldAudio
	seconds := 0
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		a, n, err := s.voiceAnswerAudio(w, r)
		if err != nil {
			s.voiceFail(w, r, err)
			return
		}
		heard, seconds = &a, n
	} else if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if utf8.RuneCountInString(in.Words) > voiceMaxTranscript || len(in.Value) > 200 {
		s.fail(w, r, fmt.Errorf("%w: an answer is %d characters at most", errBadRequest, voiceMaxTranscript))
		return
	}
	limit := 0
	if heard != nil {
		if !s.limiter("voice-answer:"+p.TenantID.String()+":"+p.UserID.String(), time.Minute, voiceAnswersAMinute).Allow() {
			s.voiceFail(w, r, &voiceError{status: http.StatusTooManyRequests, code: "voice_limit", msg: "Too many answers by voice at once: wait a minute, or type it"})
			return
		}
		if limit, err = s.voiceMonthLimit(r.Context(), p.TenantID); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	var j voiceJob
	var ask string
	var offered []VoiceChoice
	var pay *payAsk
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if j, err = s.voiceSortable(r, tx, id, "unsorted", "waiting"); err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `SELECT coalesce(ask, '') FROM voice_commands WHERE tenant_id = $1 AND id = $2`, p.TenantID, id).Scan(&ask); err != nil {
			return err
		}
		// The taps the question offered: a tap answers only with one of them.
		said, err := s.voiceSaidTx(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		offered, pay = said.Choices, said.PayAsk
		if heard == nil {
			return nil
		}
		// Heard only within the allowance: the day's words when over the
		// day, the month's when over the month.
		set, over, _, err := voiceAllowanceTx(r.Context(), tx, p.TenantID, p.UserID, seconds, limit)
		switch {
		case err != nil:
			return err
		case !set.On:
			return fmt.Errorf("%w: voice is off for this business: type your answer", errConflict)
		case over == voiceOverDay:
			return fmt.Errorf("%w: no more voice can be read today: type your answer", errConflict)
		case over != "":
			return fmt.Errorf("%w: no more voice can be read this month: type your answer", errConflict)
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO voice_answers_heard (tenant_id, user_id, command_id, seconds) VALUES ($1, $2, $3, $4)`,
			p.TenantID, p.UserID, id, seconds)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// A choice typed as it is shown is that choice, as tapped: those a chat
	// has no button for are listed to be answered so.
	if in.Value == "" && heard == nil && ask != "again" && ask != "confirm" {
		for _, c := range offered {
			if c.Value != voiceContinue && strings.EqualFold(strings.Trim(in.Words, " ."), c.Label) {
				in.Value, in.Words = c.Value, ""
				break
			}
		}
	}
	// Which of several things said to undo or change (VT4).
	if ask == "follow" && j.follow != nil {
		id, all, ok := voiceFollowPick(offered, in.Value, in.Words)
		if !ok {
			s.fail(w, r, fmt.Errorf("%w: tap one of them", errBadRequest))
			return
		}
		f := *j.follow
		if !all {
			f.target = id
		}
		f.All = all
		r = r.WithContext(context.WithValue(r.Context(), voiceFollowKey{}, &f))
		s.voiceSortAndReadAs(w, r, "", f.Op == followUndo, true, "unsorted", "waiting")
		return
	}
	notSure := false // of what was said for an answer
	// Neither of the deliveries asked about: nothing to do.
	if ask == "delivery" && strings.EqualFold(strings.TrimSpace(in.Value), "neither") {
		s.voiceMark(w, r, "nothing", false, "unsorted", "waiting")
		return
	}
	if heard != nil {
		words, unsure, why := s.voiceTranscribe(r.Context(), p.TenantID, p.UserID, heard.data, heard.mime)
		if words == "" {
			s.fail(w, r, fmt.Errorf("%w: %s", errConflict, strings.ToLower(why[:1])+why[1:]))
			return
		}
		words, _ = voiceNoPin(words)
		in.Words = words
		notSure = voiceUnsureOf("- "+words, unsure, voiceReading{}) != ""
		r = r.WithContext(context.WithValue(r.Context(), voiceUnsureKey{}, append(voiceSettled(j.unsure, ask, words), unsure...)))
	} else {
		r = r.WithContext(context.WithValue(r.Context(), voiceUnsureKey{}, voiceSettled(j.unsure, ask, in.Words+" "+in.Value)))
	}
	if in.Value == voiceContinue && j.words != "" && slices.ContainsFunc(offered, func(c VoiceChoice) bool { return c.Value == voiceContinue }) {
		// Option B (VC0): what was said goes on in the person's chat with
		// Taskiem.
		s.voiceContinueChat(w, r, j, pay)
		return
	}
	if f := j.follow; f != nil && f.As == "" {
		if f.Op == followUndo {
			if in.Value != "yes" && !voiceYesWords.MatchString(in.Words) {
				s.fail(w, r, fmt.Errorf("%w: say yes to undo it, or just keep it", errBadRequest))
				return
			}
			s.voiceSortAndReadAs(w, r, "", true, true, "unsorted", "waiting")
			return
		}
		// What should change, said: read as a correction of that one.
		words := strings.TrimSpace(in.Words)
		if words == "" {
			s.fail(w, r, fmt.Errorf("%w: say what should change", errBadRequest))
			return
		}
		if _, ok := readVoiceFix(words); !ok {
			words = "no, " + words
		}
		s.voiceSortAndReadAs(w, r, words, false, true, "unsorted", "waiting")
		return
	}
	if in.Value == voiceAsHeard && j.words != "" && slices.ContainsFunc(offered, func(c VoiceChoice) bool { return c.Value == voiceAsHeard }) {
		// Not the name it was taken for (VT10): read as it was heard.
		r = r.WithContext(context.WithValue(r.Context(), voiceAsHeardKey{}, true))
		s.voiceSortAndReadAs(w, r, voiceToRead(j.words), false, true, "unsorted", "waiting")
		return
	}
	if ask == "name" && j.words != "" && in.Value != voiceContinue {
		if in.Value != "" && !slices.ContainsFunc(offered, func(c VoiceChoice) bool { return c.Value == in.Value }) {
			s.fail(w, r, fmt.Errorf("%w: tap one of the names, or say the name", errBadRequest))
			return
		}
		words, err := s.voiceNamePicked(r.Context(), j, in.Value, in.Words)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), voiceNamePickedKey{}, true))
		s.voiceSortAndReadAs(w, r, words, false, true, "unsorted", "waiting")
		return
	}
	j.asRead()
	if j.ai != "" {
		j.words = j.ai // read by the model: its reading is what is completed
	}
	if ask == "chat" && j.words != "" {
		// The chat's question (VC0): a tap is its button or menu number,
		// words its reply, pressed or typed after the words are said again.
		reply := in.Value
		if reply != "" && !slices.ContainsFunc(offered, func(c VoiceChoice) bool { return c.Value == reply }) {
			// Only a button the question offered is pressed (review of VC0).
			s.fail(w, r, fmt.Errorf("%w: tap one of the choices, or type your answer", errBadRequest))
			return
		}
		if reply == "" {
			reply = "t:" + strings.TrimSpace(in.Words)
		}
		if !strings.HasPrefix(reply, "r:") && !strings.HasPrefix(reply, "t:") || len(reply) < 3 {
			s.fail(w, r, fmt.Errorf("%w: tap one of the choices, or type your answer", errBadRequest))
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), voiceReplyKey{}, reply))
		s.voiceSortAndReadAs(w, r, voiceToRead(j.words), false, true, "unsorted", "waiting")
		return
	}
	if ask == "customer" && in.Value == voiceSomeoneNew && j.words != "" {
		// Someone new: the words read again as said, the new customer
		// made from them.
		r = r.WithContext(context.WithValue(r.Context(), voiceNewKey{}, true))
		words := voiceToRead(j.words)
		dj := j
		dj.words, _, _ = voiceDay(words, j.saidAt)
		_, _, _, rd := s.voiceKind(r.Context(), dj, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id))
		// Who a sale on credit is to is asked once its price is settled.
		s.voiceSortAndReadAs(w, r, words, voiceOnCredit(rd) || j.foundDoes == "sales.sell", true, "unsorted", "waiting")
		return
	}
	if pay != nil && ask == "pick" && heard != nil {
		// Heard while the same question was answered another way: that
		// answer stands.
		var now voiceSaid
		if err := s.tx(r, func(tx pgx.Tx) (err error) {
			now, err = s.voiceSaidTx(r.Context(), tx, p.TenantID, id)
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if now.PayAsk == nil || now.PayAsk.ID != pay.ID {
			s.fail(w, r, fmt.Errorf("%w: this was answered already: look at it again", errConflict))
			return
		}
	}
	if pay != nil && ask == "pick" {
		// What the payment needed, put with the rest (§39).
		got, ok := s.payAskAnswered(r.Context(), p.TenantID, *pay, cmp.Or(in.Value, in.Words))
		if !ok {
			why := map[string]string{payNeedAmount: "say or type an amount, like 500", payNeedBank: "that is not a bank Taskiem knows: choose it from the list",
				payNeedChoice: "tap one of the choices, or say its whole name"}[pay.Need]
			if pay.Need == payNeedNumber {
				why = "say or type the 10 digits of the account number"
				if pay.Category != "" {
					why = "say or type the whole " + buyNumberWhat(pay.Category)
				}
			}
			s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, why))
			return
		}
		// Prepared from its parts, or asked what is still missing: the
		// words stay as heard.
		r = r.WithContext(payGoWith(r.Context(), got))
		s.voiceSortAndReadAs(w, r, "", false, true, "unsorted", "waiting")
		return
	}
	// The day it was said to be of is kept through the answer ("yesterday
	// I sold… for 45": ₦45,000, yesterday).
	day := ""
	if ask == "amount" || ask == "confirm" || ask == "customer" {
		if rest, phrase, _ := voiceDay(voiceToRead(j.words), j.saidAt); phrase != "" {
			j.words, day = rest, " "+phrase
		}
	}
	if ask == "delivery" || ask == "cash" {
		r = r.WithContext(context.WithValue(r.Context(), riderHeardKey{}, j.words))
	}
	words, yes, err := s.voiceAnswered(r.Context(), j, ask, in.Value, in.Words)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	words += day
	if j.follow != nil && ask != "confirm" {
		yes = false // a change is shown before it is made
	}
	yes = yes && !notSure
	if utf8.RuneCountInString(words) > voiceMaxTranscript {
		words = string([]rune(words)[:voiceMaxTranscript])
	}
	s.voiceSortAndReadAs(w, r, words, yes, true, "unsorted", "waiting")
}

// voiceSettled is what is still not sure of the words heard once a question
// of them is answered: an amount said again settles the figures, a name
// the names, and any word said again itself.
func voiceSettled(unsure []string, ask, answer string) []string {
	said := voiceTokens(answer)
	return slices.DeleteFunc(slices.Clone(unsure), func(u string) bool {
		w := strings.TrimFunc(u, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if w == "" {
			return true
		}
		figure := strings.ContainsFunc(w, unicode.IsDigit) || voiceNumberWord.MatchString(w)
		switch ask {
		case "amount", "confirm":
			if figure {
				return true
			}
		case "customer", "name":
			if !figure && unicode.IsUpper([]rune(w)[0]) {
				return true
			}
		}
		t := voiceTokens(w)
		return len(t) > 0 && slices.Contains(said, t[0])
	})
}

// voiceAnswersAMinute is how many answers by voice one person has heard a
// minute.
const voiceAnswersAMinute = 10

// voiceAnswerAudio takes a spoken answer's recording, checked as a voice
// command's is (voiceMeasure), not yet heard: its seconds counted.
func (s *Server) voiceAnswerAudio(w http.ResponseWriter, r *http.Request) (voiceHeldAudio, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, voiceMaxBytes+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // bounded by MaxBytesReader above
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return voiceHeldAudio{}, 0, voiceTooBig
		}
		return voiceHeldAudio{}, 0, fmt.Errorf("%w: send the answer as a multipart form with a file field", errBadRequest)
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	f, _, err := r.FormFile("file")
	if err != nil {
		return voiceHeldAudio{}, 0, fmt.Errorf("%w: the form has no file", errBadRequest)
	}
	data, err := io.ReadAll(io.LimitReader(f, voiceMaxBytes+1))
	_ = f.Close()
	if err != nil || len(data) == 0 {
		return voiceHeldAudio{}, 0, fmt.Errorf("%w: the recording could not be read", errBadRequest)
	}
	mime, seconds, err := s.voiceMeasure(data, r.FormValue("seconds"))
	if err != nil {
		return voiceHeldAudio{}, 0, err
	}
	return voiceHeldAudio{data: data, mime: mime}, seconds, nil
}

// voiceContinueChat goes on with what was said in the person's chat with
// Taskiem (VC0, option B): the words said there as if typed, its
// questions then answered there; the chat it came from (WhatsApp,
// Telegram), else the Taskiem chat in the app and on the web. Only who
// said it, in their own chat; never while that chat waits on another
// question, nor for one that made something (undo or keep it first).
func (s *Server) voiceContinueChat(w http.ResponseWriter, r *http.Request, j voiceJob, pay *payAsk) {
	p := principalFrom(r.Context())
	if p.UserID != j.user {
		s.fail(w, r, fmt.Errorf("%w: only who said it can go on with it, in their own chat", errForbidden))
		return
	}
	if j.madeID != nil {
		s.fail(w, r, fmt.Errorf("%w: this made something already: undo it, or keep it", errConflict))
		return
	}
	ctx := r.Context()
	ch, addr, _, fromChat := s.voiceFromChat(ctx, j.tenant, j.id)
	if fromChat && ch.Name() == "whatsapp" && time.Since(j.saidAt) > whatsapp.Window-time.Hour {
		// WhatsApp's 24 hours may have passed: what Taskiem says there
		// would not arrive. The Taskiem chat has no such window (review of
		// VC0).
		fromChat = false
	}
	where := "web"
	if fromChat {
		where = ch.Name()
	} else {
		ch, addr = &webChannel{s: s, tenant: j.tenant}, webAddr(j.user)
	}
	line := "Continued in your Taskiem chat"
	if fromChat {
		line = "Continued in this chat"
	}
	// Still to sort, and the chat free: checked before anything is said.
	err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := s.voiceSortable(r, tx, j.id, "unsorted", "waiting"); err != nil {
			return err
		}
		var busy bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM chat_sessions WHERE tenant_id = $1 AND number = $2 AND user_id = $3 AND expires_at > now() AND state <> $4)`,
			j.tenant, addr, j.user, stateIdle).Scan(&busy); err != nil {
			return err
		}
		if busy {
			return fmt.Errorf("%w: your chat with Taskiem is waiting on another question: answer or cancel it there first", errConflict)
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Said in the chat first; the command marked continued only once it
	// is there, so a failure leaves it to sort, to continue again.
	in := whatsapp.Inbound{Type: "text", Text: voiceToRead(j.words)}
	on := context.WithoutCancel(ctx)
	if pay != nil {
		// What was answered already is kept: only what it still needs is
		// asked there.
		on = payGoWith(on, *pay)
	}
	if fromChat {
		err = s.converse(on, &chat{ch: ch, addr: addr, in: in}, j.user)
	} else {
		_, err = s.taskiemRun(on, p, in, nil, uuid.Nil)
	}
	if err != nil {
		s.Logger.Warn("voice: going on in the chat", "err", err)
		s.fail(w, r, fmt.Errorf("%w: it could not go on in the chat just now: try again", errConflict))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'answered', ask = NULL, sorted_by = $3, sorted_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2 AND state IN ('unsorted', 'waiting')`, j.tenant, j.id, p.UserID); err != nil {
			return err
		}
		return s.voiceSetSaidTx(ctx, tx, j.tenant, j.id, voiceSaid{Line: line, Continued: where})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	v, err := s.voiceLoad(ctx, j.tenant, j.id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// voiceOnCredit reports whether a reading is of a sale on credit.
func voiceOnCredit(rd voiceReading) bool {
	return rd.ok && rd.a.ID == "sales.sell" && strings.HasPrefix(rd.er.Values["paid"], "credit")
}

var voiceHowMany = regexp.MustCompile(`^(\d[\d,]*)\s+([a-z]+)\s+of\s`)

// voiceMany is what was sold with its unit for how many of it: "2 bag of
// rice" is 2 bags of rice.
func voiceMany(what string) string {
	m := voiceHowMany.FindStringSubmatchIndex(what)
	if m == nil {
		return what
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(what[m[2]:m[3]], ",", ""), 10, 64)
	if unit := what[m[4]:m[5]]; err == nil && understanding.UnitOne(unit) != "" {
		return what[:m[4]] + unitWords(n, unit) + what[m[5]:]
	}
	return what
}

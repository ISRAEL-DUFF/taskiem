package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The debtor book in chat (docs/spec/no-sheet-needed.md §6.4; decision
// 0060, R5). Money customers owe is kept as invoices (engine/invoicing
// book.go): "Ada owes 5,000" records a notebook debt, an invoice of kind
// credit that is open and owed but never sent; "Ada paid 2,000 cash"
// counts a payment towards Ada's open lines oldest first along the one
// path a customer's money takes (matching.Matcher.CountCustomer), the rest
// kept as her credit; "who owes me?" lists who owes what; "balance Ada"
// is her statement; "credit terms 14 days" sets how long customers have
// to pay ("credit terms 1 day by 5pm" with a time of the day; "Ada owes
// 5,000 by 5pm today" says it for one debt). Each change is read back and written after yes, under a key from
// the conversation, so a yes delivered twice writes once.
//
// The credit terms are the owner's: the first debt recorded by a person
// who may change the invoice settings asks them, with no default; anyone
// else's debt is recorded with no due date until they are set.
//
// A transfer is counted by where the money went. Into a connected account
// (a rail whose credits Taskiem reads), nothing is posted: the rail's
// report is the record, and matching counts it when it arrives. Into any
// other account, it is entered now under that account's statement channel
// name, chosen from the business's statement channels or named once.

// chatDebt is a debt or a payment being recorded.
type chatDebt struct {
	// Op: owes, paid, terms or send.
	Op string `json:"op"`
	// Phase: pick (which customer), phone (a new customer's), terms (the
	// owner's credit terms), apply (the terms to open lines), how (cash or
	// transfer), account (which), account_name (a new one), confirm.
	Phase string `json:"phase"`
	// Name is the customer as written; Key the one chosen, as
	// BookCustomer.Ref names them ("" for a new one), and Customer who they
	// are as their invoices group; Pick the refs offered, numbered from 1.
	Name     string   `json:"name"`
	Key      string   `json:"key,omitempty"`
	Customer string   `json:"customer,omitempty"`
	Pick     []string `json:"pick,omitempty"`
	// Phone is a new customer's phone, sealed.
	Phone       map[string]any `json:"phone,omitempty"`
	AmountKobo  int64          `json:"amount_kobo,omitempty"`
	Description string         `json:"description,omitempty"`
	// How: cash or transfer; Channel the account a transfer went into, and
	// Rail when that is a connected one.
	How      string   `json:"how,omitempty"`
	Channel  string   `json:"channel,omitempty"`
	Rail     bool     `json:"rail,omitempty"`
	Accounts []string `json:"accounts,omitempty"`
	// DueOn and DueTime are when it is due, when the words said ("by 5pm
	// today"); else the credit terms say.
	DueOn   string `json:"due_on,omitempty"`
	DueTime string `json:"due_time,omitempty"`
	Nonce   string `json:"nonce,omitempty"`
	// Link is the linked business the customer is (or whose private record
	// it is), and Invoiceable whether it buys from this one, so may be sent
	// an invoice instead of a private debt.
	Link        string `json:"link,omitempty"`
	Invoiceable bool   `json:"invoiceable,omitempty"`
}

// use makes f the customer the conversation is about.
func (d *chatDebt) use(f invoicing.BookCustomer) {
	d.Key, d.Customer, d.Name = f.Ref(), f.CustomerID, f.Name
}

var (
	owesRe     = regexp.MustCompile(`(?i)^(.{1,60}?)\s+(?:owes|owe|dey owe|go pay)(?:\s+me)?\s+(\S+)(?:\s+(?:for\s+)?(.{1,100}))?$`)
	custPaidRe = regexp.MustCompile(`(?i)^(.{1,60}?)\s+(?:paid|has paid|don pay)\s+(\S+)(?:\s+(cash|transfer|bank))?$`)
	whoOwesRe  = regexp.MustCompile(`(?i)^(?:who\s+(?:owes|owe|dey owe|don owe)\s+me|(?:my\s+)?debtors|people\s+who\s+owe\s+me|customers\s+who\s+owe(?:\s+me)?)$`)
	balanceRe  = regexp.MustCompile(`(?i)^(?:balance|statement)\s+(?:for\s+|of\s+)?(.{1,60})$`)
	termsRe    = regexp.MustCompile(`(?i)^credit\s+terms?\s+((?:(?:\d{1,4}|an?|one)\s*(?:days?|weeks?|months?)?|(?:the\s+)?same\s+day|today)` + byClock + `|none|no fixed time|off)$`)
	// timeRe is a length of time as said, and a time of its last day: "1
	// day", "5", "2 weeks", "a month", "1 day by 5pm", "same day 17:30".
	timeRe    = regexp.MustCompile(`(?i)^(?:(\d{1,4}|an?|one)\s*(days?|weeks?|months?)?|(?:the\s+)?same\s+day|today)` + byClock + `$`)
	sendBalRe = regexp.MustCompile(`(?i)^send\s+(?:(.{1,60}?)\s+(?:her|his|their)\s+balance|(.{1,60}?)'s\s+balance|(?:the\s+)?balance\s+to\s+(.{1,60}))$`)
	custNumRe = regexp.MustCompile(`(?i)^(.{1,60}?)(?:'s)?\s+(?:number|phone(?:\s+number)?)\s+(?:is\s+)?(\+?[\d][\d\s-]{6,20})$`)
	// notACustomer are words a sentence about the business itself starts
	// with: "I paid 5,000" is not a customer called I.
	notACustomer = map[string]bool{"i": true, "we": true, "me": true, "you": true, "he": true, "she": true, "they": true, "who": true}
)

var (
	// iOweRe is what the business owes someone ("we owe Bisi 40,000", "I
	// dey owe Bisi 2k", "Bisi, I owe her 3,000"): not a debt to it.
	iOweRe = regexp.MustCompile(`(?i)(?:^|\b(?:and|so|but|that|say|says|said|claims?)\s+|,\s*)(?:[\p{L}'’]+\s+)?(?:i|we|na\s+(?:me|we|us)|(?:the|my|our|this)\s+(?:shop|store|business|company|school|salon))(?:['’](?:m|re|ve))?(?:\s+(?:am|are|have|been|still|also|now|dey|don|just|really|actually|currently))*\s+(?:owes?|owing)\s+.*\d`)
	// moneyFromRe is money that came from someone, with nothing else said
	// to have come: "received 50,000 from Bisi", "got 2k from Bisi cash".
	moneyFromRe = regexp.MustCompile(`(?i)^(?:(?:i|we)(?:['’]ve)?\s+)?(?:(?:have|don|just)\s+)*(?:received|receive|got|get|gotten|collected|collect)\s+((?:₦\s*)?\d[\d,.]*\s?k?)(\s+naira)?(?:\s+(cash|transfer))?\s+from\s+(.{1,60}?)(?:[\s,]+(?:by\s+|in\s+|as\s+|via\s+)?(cash|transfer|bank))?$`)
)

// iOwe reports whether words say what the business owes, with how much.
func iOwe(text string) bool { return iOweRe.MatchString(strings.TrimSpace(text)) }

// moneyFrom reads money that came from someone: who, how much and how, as
// far as said. A small bare figure is more likely how many of something
// ("received 100 from Dangote"), unless it is said to be money.
func moneyFrom(text string) (who string, kobo int64, how string, ok bool) {
	m := moneyFromRe.FindStringSubmatch(strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), "?!.")))
	if m == nil || notACustomer[strings.ToLower(m[4])] {
		return "", 0, "", false
	}
	kobo, ok = parseKobo(strings.ReplaceAll(m[1], " ", ""))
	how = strings.ToLower(m[3] + m[5])
	if !ok || kobo < 100000 && !strings.HasPrefix(m[1], "₦") && m[2] == "" && how == "" {
		return "", 0, "", false
	}
	if how == "bank" {
		how = "transfer"
	}
	return m[4], kobo, how, true
}

// isMoneyFrom reports whether words say money came from someone, not
// goods.
func isMoneyFrom(text string) bool {
	_, _, _, ok := moneyFrom(text)
	return ok
}

// debtWho is who a debt sentence names, without the words people put
// between a name and "owes" ("Ada still owes me 5k": Ada).
func debtWho(name string) string {
	w := strings.Fields(name)
	for len(w) > 1 && debtFiller[strings.ToLower(w[len(w)-1])] {
		w = w[:len(w)-1]
	}
	return strings.Join(w, " ")
}

// debtFiller are the words between a name and "owes" or "paid".
var debtFiller = map[string]bool{"still": true, "also": true, "now": true, "just": true, "really": true, "actually": true, "already": true,
	"is": true, "has": true, "have": true, "had": true, "dey": true, "don": true, "sef": true, "too": true, "finally": true}

// debtWords are the debtor book's words in Yoruba, Hausa and Igbo, as they
// read once folded (lang.Fold: lower case, no accents or tone marks), as
// patterns: who (the first group), how much, and what for or how. Drafts
// written without a speaker, like the other words in these languages
// (docs/languages.md): unreviewed.
//
// In Yoruba and Igbo the one who owes comes first, as in English. In Hausa
// the one who is owed does: "ina bin Ade" (I follow Ade for a debt) is Ade
// owing me, and "Ade yana bina" is me owing Ade.
type debtLang struct{ owes, iOwe, paid, who, whomIOwe *regexp.Regexp }

var debtWords = map[lang.Tag]debtLang{
	lang.YO: {
		owes: regexp.MustCompile(`^(?P<who>.{1,60}?)\s+(?:ti\s+)?je\s+mi\s+(?:ni\s+)?(\S+)(?:\s+(?:fun|for)\s+(.{1,100}))?$`),
		iOwe: regexp.MustCompile(`^(?:mo|a|awa|emi)\s+(?:n\s+|si\s+|ti\s+)*je\s+.*\d`),
		paid: regexp.MustCompile(`^(?P<who>.{1,60}?)\s+(?:ti\s+)?san\s+(\S+)(?:\s+(cash|transfer|bank))?$`),
		who:  regexp.MustCompile(`^(?:ta lo je mi|awon ti o je mi|tani o je mi)$`),
	},
	lang.HA: {
		owes:     regexp.MustCompile(`^(?:ina|muna)\s+bin\s+(?P<who>.{1,60}?)\s+(?:bashin?\s+)?(?:naira\s+)?(\S+)(?:\s+(?:don|for)\s+(.{1,100}))?$`),
		iOwe:     regexp.MustCompile(`^.{1,60}?\s+(?:yana|tana|suna|na|ke)\s+(?:bina|bin\s+mu)\s+.*\d`),
		paid:     regexp.MustCompile(`^(?P<who>.{1,60}?)\s+(?:ya|ta)\s+biya\s+(\S+)(?:\s+(cash|transfer|bank))?$`),
		who:      regexp.MustCompile(`^(?:su\s+)?(?:wa|wane|wane ne|wadanda)\s+(?:nake|muke)\s+bi(?:\s+bashi)?$`),
		whomIOwe: regexp.MustCompile(`^(?:su\s+)?(?:wa|wane ne|wadanda)\s+(?:ke|yake|suke)\s+(?:bina|bin\s+mu)(?:\s+bashi)?$`),
	},
	lang.IG: {
		owes: regexp.MustCompile(`^(?P<who>.{1,60}?)\s+ji\s+m\s+(?:ugwo\s+)?(\S+)(?:\s+(?:maka|for)\s+(.{1,100}))?$`),
		iOwe: regexp.MustCompile(`^(?:eji\s+m|e\s+ji\s+m|anyi\s+ji)\s+.*\d`),
		paid: regexp.MustCompile(`^(?P<who>.{1,60}?)\s+(?:akwuola|kwuru|kwuola)\s+(\S+)(?:\s+(cash|transfer|bank))?$`),
		who:  regexp.MustCompile(`^(?:onye|ndi) ji m ugwo$`),
	},
}

// debtNotName are the words for I, we, he, she and they: "mo ti san 2,000"
// is the business paying, not a customer called mo.
var debtNotName = map[lang.Tag][]string{
	lang.YO: {"mo", "a", "emi", "awa", "o", "won"},
	lang.HA: {"na", "mun", "ni", "mu", "ka", "ki", "sun", "shi", "ita", "su"},
	lang.IG: {"m", "a", "anyi", "ha", "o", "mu"},
}

// asWritten is folded[from:to] as text has it.
func asWritten(text, folded string, from, to int) string {
	if from < 0 {
		return ""
	}
	w := strings.Fields(text)
	i := min(len(strings.Fields(folded[:from])), len(w))
	return strings.Join(w[i:min(i+len(strings.Fields(folded[from:to])), len(w))], " ")
}

// firstWords is the first n words of s, as written.
func firstWords(s string, n int) string {
	f := strings.Fields(s)
	return strings.Join(f[:min(n, len(f))], " ")
}

// waDebtLanguage reads the debtor book's words in the person's language
// when it is Yoruba, Hausa or Igbo; false for text that is none of them.
// The customer's name and what it was for are taken as written.
func (s *Server) waDebtLanguage(ctx context.Context, c *chat, text string) (bool, error) {
	w, ok := debtWords[c.lang.Tag]
	if !ok {
		return false, nil
	}
	f := lang.Fold(text)
	switch {
	case w.who.MatchString(f):
		return true, s.waWhoOwes(ctx, c)
	case w.whomIOwe != nil && w.whomIOwe.MatchString(f):
		return s.waWhatIOwe(ctx, c, "")
	case w.iOwe.MatchString(f):
		return true, c.say(ctx, s, c.t("wa.debt.i_owe"))
	}
	for _, re := range []*regexp.Regexp{w.owes, w.paid} {
		m := re.FindStringSubmatchIndex(f)
		if m == nil {
			continue
		}
		who := asWritten(text, f, m[2], m[3])
		if fw := strings.Fields(f[m[2]:m[3]]); len(fw) > 0 && slices.Contains(debtNotName[c.lang.Tag], fw[0]) {
			return false, nil
		}
		kobo, ok := parseKobo(f[m[4]:m[5]])
		if !ok {
			return false, nil
		}
		last := asWritten(text, f, m[6], m[7])
		if re == w.owes {
			return true, s.waOwes(ctx, c, who, kobo, last)
		}
		how := strings.ToLower(last)
		if how == "bank" {
			how = "transfer"
		}
		return true, s.waCustomerPaid(ctx, c, who, kobo, how)
	}
	return false, nil
}

// creditChoices are the credit terms offered, in days (0: no fixed time).
var creditChoices = []int{7, 14, 30, 0}

// byClock is a time of day after a length of time: "by 5pm", ", 17:30".
const byClock = `(?:\s*,?\s+(?:(?:by|at|before)\s+)?(\d{1,2}(?:[:.]\d{2})?\s*(?:am|pm|a\.m|p\.m)\.?|\d{1,2}:\d{2}|noon|midday))?`

var clockSaidRe = regexp.MustCompile(`(?i)^(\d{1,2})(?:[:.](\d{2}))?\s*(am|pm|a\.m|p\.m)?\.?$`)

// readClock is a time of day as said ("5pm", "5.30 pm", "17:30", "noon")
// as HH:MM.
func readClock(said string) (string, bool) {
	said = strings.ToLower(strings.TrimSpace(said))
	if said == "noon" || said == "midday" {
		return "12:00", true
	}
	m := clockSaidRe.FindStringSubmatch(said)
	if m == nil || m[2] == "" && m[3] == "" {
		return "", false
	}
	h, _ := strconv.Atoi(m[1])
	mins, _ := strconv.Atoi(m[2])
	if m[3] != "" {
		if h < 1 || h > 12 {
			return "", false
		}
		h %= 12
		if m[3][0] == 'p' {
			h += 12
		}
	}
	return fmt.Sprintf("%02d:%02d", h, mins), h < 24 && mins < 60
}

// creditTerms are how long customers have to pay: days (0 the same day),
// and a time of the last one ("" for its end); or no fixed time.
type creditTerms struct {
	Days int
	None bool
	At   string
}

// readTerms reads credit terms as said, with or without "credit terms"
// before them: a number is days, a month 30 of them, "none" no fixed
// time; a time of day may follow ("1 day by 5pm"), after a bare number
// only the model reads it. ok is false for anything else, and for more
// than 365 days.
func readTerms(text string) (creditTerms, bool) {
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), "?!."))
	if m := termsRe.FindStringSubmatch(t); m != nil {
		t = m[1]
	}
	switch strings.ToLower(t) {
	case "none", "no fixed time", "off":
		return creditTerms{None: true}, true
	}
	m := timeRe.FindStringSubmatch(t)
	if m == nil {
		return creditTerms{}, false
	}
	var out creditTerms
	if m[3] != "" {
		var ok bool
		if out.At, ok = readClock(m[3]); !ok || m[1] != "" && m[2] == "" {
			return creditTerms{}, false
		}
	}
	if m[1] == "" {
		return out, true // the same day
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		if m[2] == "" {
			return creditTerms{}, false // "a", "one": of what is not said
		}
		n = 1
	}
	switch unit := strings.ToLower(m[2]); {
	case strings.HasPrefix(unit, "week"):
		n *= 7
	case strings.HasPrefix(unit, "month"):
		n *= 30
	}
	out.Days = n
	return out, (n >= 1 || m[2] != "") && n <= 365
}

// termsAnswers are the credit terms question's answers, as the model is
// told them (chat_understand.go modelAnswer): what readTerms reads.
var termsAnswers = []string{"credit terms 14 days (any number of days, 1 to 365)", "credit terms 1 day by 5pm (days, and a time of the last one)",
	"credit terms same day by 5pm (due the day it is recorded; the time may be left out)", "credit terms none (no fixed time)"}

// dueWordsRe is what comes before when a debt is due, in what follows its
// amount: "by 5pm today", "for rice, due Friday", "to pay in 3 days".
var dueWordsRe = regexp.MustCompile(`(?i)(?:^|[\s,])(?:(?:to\s+pay|to\s+be\s+paid|payable|due)(?:\s+(?:by|on|before|at))?|by|before|till|until|latest)\s+`)

// dueSaid takes when a debt is due off the end of what was said after its
// amount: rest is what it is for, on its day and at its time ("" for the
// day's end). ok is false when the words end with no day or time: "for
// rice by the bag" is all what it is for.
func dueSaid(said string, now time.Time) (rest, on, at string, ok bool) {
	said = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(said), "?!.,"))
	for _, loc := range dueWordsRe.FindAllStringIndex(said, -1) {
		tail := strings.TrimSpace(said[loc[1]:])
		var dates []understanding.Entity
		for _, e := range understanding.Read(tail, understanding.Options{Now: now}).Entities {
			if e.Kind == understanding.KindDate {
				dates = append(dates, e)
			}
		}
		if len(dates) != 1 || strings.TrimSpace(tail[:dates[0].Span.Start]) != "" || strings.TrimSpace(tail[dates[0].Span.End:]) != "" {
			continue
		}
		rest = strings.TrimRight(strings.TrimSpace(said[:loc[0]]), ", ")
		if t, err := time.Parse(time.RFC3339, dates[0].Value); err == nil {
			t = t.In(lagosTZ)
			if t.Hour() == 0 && t.Minute() == 0 {
				// Midnight ends a day: "by midnight today" is today's end, and
				// so is midnight alone, read as the one to come.
				if len(strings.Fields(tail)) == 1 {
					t = t.AddDate(0, 0, -1)
				}
				return rest, t.Format(time.DateOnly), "", true
			}
			return rest, t.Format(time.DateOnly), t.Format("15:04"), true
		}
		return rest, dates[0].Value, "", true
	}
	return said, "", "", false
}

// dueAnswers are the shapes the model gives a day in, for when a debt is
// due in words dueSaid does not read ("by weekend", "by Monday morning").
var dueAnswers = []string{"by 2026-12-25 (a day, YYYY-MM-DD)", "by 2026-12-25 17:00 (a day and a time of it, when they said one)"}

var dueAnswerRe = regexp.MustCompile(`^by (\d{4}-\d{2}-\d{2})(?: (\d{2}:\d{2}))?$`)

// debtDue is dueSaid, and the model's reading of an end like "by weekend"
// that it does not read; what it is for and no day for the rest.
func (s *Server) debtDue(ctx context.Context, c *chat, said string) (rest, on, at string) {
	now := time.Now().In(lagosTZ)
	rest, on, at, ok := dueSaid(said, now)
	locs := dueWordsRe.FindAllStringIndex(rest, -1)
	if ok || len(locs) == 0 {
		return rest, on, at
	}
	last := locs[len(locs)-1]
	m := dueAnswerRe.FindStringSubmatch(s.modelAnswer(ctx, c, strings.TrimSpace(rest[last[0]:]),
		"By when must this debt be paid? Today is "+now.Format("Monday 2006-01-02, 15:04")+" in Lagos.", dueAnswers))
	if m == nil {
		return rest, "", ""
	}
	if _, err := time.Parse(time.DateOnly, m[1]); err != nil || m[1] < now.Format(time.DateOnly) || m[2] != "" && !invoicing.ValidDueTime(m[2]) {
		return rest, "", ""
	}
	return strings.TrimRight(strings.TrimSpace(rest[:last[0]]), ", "), m[1], m[2]
}

// waDebtCommand reads the debtor book's words in English; false for text
// that is none of them.
func (s *Server) waDebtCommand(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	if s.Invoices == nil {
		return false, nil
	}
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), "?!."))
	if iOwe(t) && !isQuestion(text) {
		return true, c.say(ctx, s, c.t("wa.debt.i_owe"))
	}
	if who, kobo, how, ok := moneyFrom(t); ok {
		return true, s.waCustomerPaid(ctx, c, who, kobo, how)
	}
	switch {
	case whoOwesRe.MatchString(t):
		return true, s.waWhoOwes(ctx, c)
	case termsRe.MatchString(t):
		terms, ok := readTerms(t)
		if !ok {
			return true, c.say(ctx, s, c.t("wa.debt.terms_bad"))
		}
		return true, s.waCreditTerms(ctx, c, terms)
	case balanceRe.MatchString(t):
		return true, s.waStatement(ctx, c, balanceRe.FindStringSubmatch(t)[1])
	case sendBalRe.MatchString(t):
		m := sendBalRe.FindStringSubmatch(t)
		return true, s.waSendBalance(ctx, c, m[1]+m[2]+m[3])
	}
	if m := custNumRe.FindStringSubmatch(t); m != nil && !notACustomer[strings.ToLower(m[1])] {
		return true, s.waCustomerPhone(ctx, c, m[1], m[2])
	}
	if m := owesRe.FindStringSubmatch(t); m != nil && !notACustomer[strings.ToLower(m[1])] {
		kobo, ok := parseKobo(m[2])
		if !ok {
			return false, nil
		}
		return true, s.waOwes(ctx, c, debtWho(m[1]), kobo, m[3])
	}
	if m := custPaidRe.FindStringSubmatch(t); m != nil && !notACustomer[strings.ToLower(m[1])] {
		kobo, ok := parseKobo(m[2])
		if !ok {
			return false, nil
		}
		how := strings.ToLower(m[3])
		if how == "bank" {
			how = "transfer"
		}
		return true, s.waCustomerPaid(ctx, c, debtWho(m[1]), kobo, how)
	}
	return s.waDebtLanguage(ctx, c, t)
}

// waBookIn runs fn in the tenant's transaction.
func (s *Server) waBookIn(ctx context.Context, c *chat, fn func(pgx.Tx) error) error {
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, fn)
}

// owedBy is what a customer owes on their open lines and invoices, and
// how many there are.
func owedBy(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer string) (int64, int, error) {
	var due int64
	var n int
	err := tx.QueryRow(ctx, `SELECT COALESCE(sum(total_kobo - paid_kobo), 0), count(*) FROM customer_invoices
		WHERE tenant_id = $1 AND customer_id = $2 AND status IN ('recorded', 'sent', 'part_paid', 'overdue')`, tenant, customer).Scan(&due, &n)
	return due, n, err
}

// pickedCustomerRe is a customer as a form's picker names them, by the id
// their invoices carry (Invoice.CustomerID): a phone's or an email's, or
// the book's own.
var pickedCustomerRe = regexp.MustCompile(`^(?:(?:phone|email):[0-9a-f]{32}(?:~[0-9]{1,3})?|key:book:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)

// waFindDebtor finds the customers a name names: the book's, and the
// customers of invoices sent to a phone or an email (the tester's ispend,
// docs/spec/app-finishing-touches.md, item 3), matched as the picker
// matches them (invoicing.SearchCustomers: a letter or two off still
// finds them). best is how well the best of them matches
// (invoicing.NameScore: 100 the name itself), so one may be taken without
// asking; else they are offered as "Which …?". A customer a form's picker
// chose, by their id, is found as they are (100).
func (s *Server) waFindDebtor(ctx context.Context, c *chat, name string) (found []invoicing.BookCustomer, best int, err error) {
	err = s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		if id := strings.TrimSpace(name); pickedCustomerRe.MatchString(id) {
			f, err := s.pickedCustomer(ctx, tx, c.tenant.ID, id)
			if errors.Is(err, invoicing.ErrNotFound) {
				return nil
			}
			found, best = []invoicing.BookCustomer{f}, invoicing.ScoreExact
			return err
		}
		got, err := s.Invoices.SearchCustomers(ctx, tx, c.tenant.ID, name)
		if err != nil {
			return err
		}
		for _, m := range got.Matches {
			// A key's customer (a school's student, a linked business) is
			// who their key says: not a debt of the book's.
			if strings.HasPrefix(m.CustomerID, "key:") && m.Book == "" {
				continue
			}
			if got.Exact && m.Score < invoicing.ScoreExact {
				break
			}
			// As the book keeps them (or as their invoice was sent), to act on.
			f, err := s.pickedCustomer(ctx, tx, c.tenant.ID, m.CustomerID)
			if errors.Is(err, invoicing.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if len(found) == 0 {
				best = m.Score
			}
			found = append(found, f)
		}
		return nil
	})
	return found, best, err
}

// takeOne is whether the one customer found may be taken without asking:
// the name itself, or, where what follows reads the name back before
// anything is done (a payment, a reminder, a balance), a name the words
// typed start (invoicing.ScoreSure). A debt for "Kemi" asks which Kemi,
// with Someone new: another Kemi may be meant.
func takeOne(found []invoicing.BookCustomer, best int, newPossible bool) bool {
	if len(found) != 1 {
		return false
	}
	if newPossible {
		return best >= invoicing.ScoreExact
	}
	return best >= invoicing.ScoreSure
}

// pickedCustomerName is the name of the customer a form's picker chose,
// to show what was asked; "a customer" when they cannot be read.
func (s *Server) pickedCustomerName(ctx context.Context, tenant uuid.UUID, id string) string {
	name := "a customer"
	if s.Invoices == nil {
		return name
	}
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if f, err := s.pickedCustomer(ctx, tx, tenant, id); err == nil && f.Name != "" {
			name = f.Name
		}
		return nil
	})
	return name
}

// pickedCustomer is the customer an id names: the book's record, or the
// customer of an invoice sent to them.
func (s *Server) pickedCustomer(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id string) (invoicing.BookCustomer, error) {
	if key, ok := strings.CutPrefix(id, "key:"); ok {
		return s.Invoices.BookCustomerByKey(ctx, tx, tenant, key)
	}
	if f, err := s.Invoices.BookCustomerByCustomer(ctx, tx, tenant, id); err == nil || !errors.Is(err, invoicing.ErrNotFound) {
		return f, err
	}
	return s.Invoices.BookCustomerByRef(ctx, tx, tenant, invoicing.SentRefPrefix+id)
}

// pickList numbers the customers offered, with what each owes, then
// "someone new" when a new one may be made.
func (s *Server) pickList(ctx context.Context, c *chat, found []invoicing.BookCustomer, withNew bool) (string, error) {
	var lines []string
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		for i, f := range found {
			due, _, err := owedBy(ctx, tx, c.tenant.ID, f.CustomerID)
			if err != nil {
				return err
			}
			line := fmt.Sprintf("%d. %s", i+1, whatsapp.SafeText(f.Name))
			// Where one not yet in the book was found, to tell two of a
			// name apart.
			var from []string
			switch {
			case strings.HasPrefix(f.Key, whoLinkPrefix):
				from = append(from, c.t("wa.debt.from_link"))
			case strings.HasPrefix(f.Key, whoChatPrefix):
				from = append(from, c.t("wa.debt.from_chat"))
			case strings.HasPrefix(f.Key, whoSavedPrefix):
				from = append(from, c.t("wa.debt.from_saved"))
			}
			if f.Phone != "" {
				from = append(from, whatsapp.MaskValue("phone", f.Phone))
			}
			if len(from) > 0 {
				line += " (" + strings.Join(from, ", ") + ")"
			}
			lines = append(lines, line+": "+c.t("wa.debt.owes_short", "amount", invoicing.Naira(due)))
		}
		return nil
	})
	if withNew {
		lines = append(lines, fmt.Sprintf("%d. %s", len(found)+1, c.t("wa.debt.someone_new")))
	}
	return strings.Join(lines, "\n"), err
}

func (s *Server) saveDebt(ctx context.Context, c *chat, d *chatDebt) error {
	return s.saveSession(ctx, c, stateCollecting, chatData{Debt: d}, waPendingTTL)
}

// --- owes ---

// waOwes answers "Ada owes 5,000".
func (s *Server) waOwes(ctx context.Context, c *chat, name string, kobo int64, desc string) error {
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	d := &chatDebt{Op: "owes", Name: strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(name), "@")), " "), AmountKobo: kobo}
	d.Description, d.DueOn, d.DueTime = s.debtDue(ctx, c, desc)
	found, best, err := s.waFindWho(ctx, c, d.Name)
	if err != nil {
		return err
	}
	switch {
	case len(found) == 0:
		// Someone new: their name as the book keeps one typed.
		d.Name = tidyName(d.Name)
		d.Phase = "phone"
		if err := s.saveDebt(ctx, c, d); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.debt.ask_phone", "name", whatsapp.SafeText(d.Name)))
	case takeOne(found, best, true):
		d.use(found[0])
		return s.waOwesTerms(ctx, c, d)
	}
	return s.waDebtPick(ctx, c, d, found, true)
}

// waDebtPick offers the customers a name matches, by number.
func (s *Server) waDebtPick(ctx context.Context, c *chat, d *chatDebt, found []invoicing.BookCustomer, withNew bool) error {
	d.Phase, d.Pick = "pick", nil
	for _, f := range found {
		d.Pick = append(d.Pick, f.Ref())
	}
	if err := s.saveDebt(ctx, c, d); err != nil {
		return err
	}
	list, err := s.pickList(ctx, c, found, withNew)
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.debt.which", "name", whatsapp.SafeText(d.Name), "list", list))
}

// waOwesTerms asks the owner's credit terms once, before the first debt,
// of a person who may set them; else goes on to the read-back. A debt
// whose own words said when it is due does not wait for them.
func (s *Server) waOwesTerms(ctx context.Context, c *chat, d *chatDebt) error {
	var st invoicing.Settings
	if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		st, err = invoicing.GetSettings(ctx, tx, c.tenant.ID)
		return err
	}); err != nil {
		return err
	}
	if d.DueOn == "" && st.CreditTermsAt == nil && c.p.Can(PermInvoiceManage) {
		d.Phase = "terms"
		if err := s.saveDebt(ctx, c, d); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.debt.ask_terms", "list", termsList(c)))
	}
	return s.waOwesConfirm(ctx, c, d, st)
}

// termsList numbers the credit terms offered.
func termsList(c *chat) string {
	lines := make([]string, len(creditChoices))
	for i, days := range creditChoices {
		lines[i] = strconv.Itoa(i+1) + ". " + termsWords(c, creditTerms{Days: days, None: days == 0})
	}
	return strings.Join(lines, "\n")
}

func termsWords(c *chat, terms creditTerms) string {
	words := ""
	switch {
	case terms.None:
		return c.t("wa.debt.no_fixed_time")
	case terms.Days == 0:
		words = c.t("wa.debt.same_day")
	case terms.Days == 1:
		words = c.t("wa.debt.one_day")
	default:
		words = c.t("wa.debt.days", "days", strconv.Itoa(terms.Days))
	}
	if terms.At != "" {
		return c.t("wa.debt.terms_by", "terms", words, "time", invoicing.ClockWords(terms.At))
	}
	return words
}

// waOwesConfirm reads the debt back: the customer, the amount, when it is
// due, and what they will owe in all.
func (s *Server) waOwesConfirm(ctx context.Context, c *chat, d *chatDebt, st invoicing.Settings) error {
	d.Phase, d.Nonce = "confirm", uuid.NewString()
	if err := s.debtLink(ctx, c, d); err != nil {
		return err
	}
	var before, credit int64
	if d.Key != "" || d.Phone != nil {
		if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
			customer := d.Customer
			if d.Key == "" {
				// Someone new with a phone is that phone's customer: what
				// invoices sent to it are owed counts too.
				v, err := s.Store.PII.OpenTx(ctx, tx, c.tenant.ID, d.Phone)
				if err != nil {
					return err
				}
				phone, _ := v.(string)
				if customer, err = s.Invoices.Vault.SubjectForTx(ctx, tx, c.tenant.ID, "phone", phone); err != nil {
					return err
				}
			}
			var err error
			if before, _, err = owedBy(ctx, tx, c.tenant.ID, customer); err != nil {
				return err
			}
			// Money they paid before and no line took counts towards it.
			credit, err = invoicing.CreditOf(ctx, tx, c.tenant.ID, customer)
			return err
		}); err != nil {
			return err
		}
	}
	if err := s.saveDebt(ctx, c, d); err != nil {
		return err
	}
	due := c.t("wa.debt.no_due")
	on, at := d.DueOn, d.DueTime
	if on == "" {
		on, at = invoicing.CreditDue(st, time.Now())
	}
	switch {
	case on != "":
		due = c.t("wa.debt.due_on", "date", dueDate(c, on, at))
	case st.CreditTermsAt == nil:
		due = c.t("wa.debt.no_terms_yet")
	}
	total := invoicing.Naira(before + d.AmountKobo - min(credit, d.AmountKobo))
	switch {
	case d.Link != "" && d.Invoiceable:
		return c.say(ctx, s, c.t("wa.debt.confirm_owes_linked", "name", whatsapp.SafeText(d.Name), "amount", invoicing.Naira(d.AmountKobo), "due", due,
			"total", total), tableYesButtons(c)...)
	case d.Link != "":
		return c.say(ctx, s, c.t("wa.debt.confirm_owes_private", "name", whatsapp.SafeText(d.Name), "amount", invoicing.Naira(d.AmountKobo), "due", due,
			"total", total), tableYesButtons(c)...)
	}
	return c.say(ctx, s, c.t("wa.debt.confirm_owes", "name", whatsapp.SafeText(d.Name), "amount", invoicing.Naira(d.AmountKobo), "due", due,
		"total", total), tableYesButtons(c)...)
}

// humanDate is a date as a message shows it: 13 Nov 2026.
func humanDate(on string) string {
	t, err := time.Parse(time.DateOnly, on)
	if err != nil {
		return on
	}
	return t.Format("2 Jan 2006")
}

// dueDate is when a debt is due as a message shows it: with a time of day,
// near days by name ("today, 5:00 pm", "Fri 25 Dec, 5:00 pm"); with none,
// the date (13 Nov 2026).
func dueDate(c *chat, on, at string) string {
	d, err := time.Parse(time.DateOnly, on)
	clock := invoicing.ClockWords(at)
	if err != nil || clock == "" {
		return humanDate(on)
	}
	now := time.Now().In(lagosTZ)
	day := d.Format("Mon 2 Jan")
	switch {
	case on == now.Format(time.DateOnly):
		day = c.t("wa.debt.today")
	case on == now.AddDate(0, 0, 1).Format(time.DateOnly):
		day = c.t("wa.debt.tomorrow")
	case d.Year() != now.Year():
		day = d.Format("Mon 2 Jan 2006")
	}
	return day + ", " + clock
}

// waOwesNow records the debt agreed: a new customer first when there is
// one, then the line, under the read-back's key.
func (s *Server) waOwesNow(ctx context.Context, c *chat, d *chatDebt) error {
	var x invoicing.Invoice
	var total int64
	key := "chat:" + d.Nonce
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var found uuid.UUID
		err := tx.QueryRow(ctx, `SELECT id FROM customer_invoices WHERE tenant_id = $1 AND created_key = $2`, c.tenant.ID, key).Scan(&found)
		if err == nil {
			// Recorded already (a yes delivered twice).
			if x, err = s.Invoices.Get(ctx, tx, c.tenant.ID, found.String()); err != nil {
				return err
			}
			total, _, err = owedBy(ctx, tx, c.tenant.ID, x.CustomerID())
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var cust invoicing.BookCustomer
		if d.Key == "" {
			phone := ""
			if d.Phone != nil {
				v, err := s.Store.PII.OpenTx(ctx, tx, c.tenant.ID, d.Phone)
				if err != nil {
					return err
				}
				phone, _ = v.(string)
			}
			if cust, err = s.Invoices.NewBookCustomer(ctx, tx, c.tenant.ID, d.Name, phone, c.p.Actor()); err != nil {
				return err
			}
		} else if isWhoRef(d.Key) {
			// Someone who chatted, a saved person or a linked business: in
			// the book from now on (a linked business's record private).
			if cust, err = s.whoBook(ctx, tx, c.tenant.ID, d.Key, c.p.Actor()); err != nil {
				return err
			}
		} else if strings.HasPrefix(d.Key, invoicing.SentRefPrefix) {
			// A customer of a sent invoice, in the book from now on.
			if cust, err = s.Invoices.AdoptCustomer(ctx, tx, c.tenant.ID, d.Customer, c.p.Actor()); err != nil {
				return err
			}
		} else if cust, err = s.Invoices.BookCustomerByKey(ctx, tx, c.tenant.ID, d.Key); err != nil {
			return err
		}
		if x, err = s.Invoices.RecordCredit(ctx, tx, c.tenant.ID, key, cust, invoicing.CreditDraft{AmountKobo: d.AmountKobo, Description: d.Description, DueOn: d.DueOn, DueTime: d.DueTime}, c.p.Actor()); err != nil {
			return err
		}
		total, _, err = owedBy(ctx, tx, c.tenant.ID, x.CustomerID())
		return err
	})
	if errors.Is(err, invoicing.ErrInvalid) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.debt.refused", "reason", whatsapp.SafeText(strings.TrimPrefix(err.Error(), "invoicing: invalid: "))))
	}
	if err != nil {
		return err
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if c.made != nil {
		c.made("debt", x.ID)
	}
	if x.Status == "paid" {
		// Paid from their credit as it was recorded.
		if err := s.Invoices.Paid(ctx, c.tenant.ID, x); err != nil {
			return err
		}
	}
	return c.say(ctx, s, c.t("wa.debt.recorded", "name", whatsapp.SafeText(d.Name), "amount", invoicing.Naira(d.AmountKobo), "number", x.Number,
		"total", invoicing.Naira(total)))
}

// --- paid ---

// waCustomerPaid answers "Ada paid 2,000 [cash|transfer]".
func (s *Server) waCustomerPaid(ctx context.Context, c *chat, name string, kobo int64, how string) error {
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	d := &chatDebt{Op: "paid", Name: strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(name), "@")), " "), AmountKobo: kobo, How: how}
	found, best, err := s.waFindWho(ctx, c, d.Name)
	if err != nil {
		return err
	}
	switch {
	case len(found) == 0:
		return c.say(ctx, s, c.t("wa.debt.no_one", "name", whatsapp.SafeText(d.Name)))
	case takeOne(found, best, false):
		d.use(found[0])
		return s.waPaidHow(ctx, c, d)
	}
	return s.waDebtPick(ctx, c, d, found, false)
}

// waPaidHow asks how they paid when the words did not say.
func (s *Server) waPaidHow(ctx context.Context, c *chat, d *chatDebt) error {
	switch d.How {
	case "cash":
		return s.waPaidConfirm(ctx, c, d)
	case "transfer":
		return s.waPaidAccount(ctx, c, d)
	}
	d.Phase = "how"
	if err := s.saveDebt(ctx, c, d); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.debt.ask_how", "name", whatsapp.SafeText(d.Name)))
}

// accountChoices are the accounts a transfer may have gone into: the
// connected ones (rail:<connector>/<connection>), then the statement
// channels the business has, then a new one.
func (s *Server) accountChoices(ctx context.Context, c *chat) ([]string, []string, error) {
	var keys, names []string
	if rails := s.accountRails(); rails != nil {
		list, err := rails.Capable(ctx, c.tenant.ID, "list_credits")
		if err != nil {
			s.Logger.Warn("chat: listing connected accounts", "err", err)
		}
		for _, r := range list {
			keys = append(keys, "rail:"+r.Connector+"/"+r.Connection)
			names = append(names, c.t("wa.debt.account_connected", "name", whatsapp.SafeText(r.Name), "connection", whatsapp.SafeText(r.Connection)))
		}
	}
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT channel FROM money_statement_formats WHERE tenant_id = $1 ORDER BY channel LIMIT 8`, c.tenant.ID)
		if err != nil {
			return err
		}
		chans, err := pgx.CollectRows(rows, pgx.RowTo[string])
		for _, ch := range chans {
			keys = append(keys, ch)
			names = append(names, whatsapp.SafeText(ch))
		}
		return err
	})
	return keys, names, err
}

// waPaidAccount asks which account a transfer went into.
func (s *Server) waPaidAccount(ctx context.Context, c *chat, d *chatDebt) error {
	keys, names, err := s.accountChoices(ctx, c)
	if err != nil {
		return err
	}
	d.Phase, d.Accounts = "account", keys
	if err := s.saveDebt(ctx, c, d); err != nil {
		return err
	}
	lines := make([]string, 0, len(names)+1)
	for i, n := range names {
		lines = append(lines, strconv.Itoa(i+1)+". "+n)
	}
	lines = append(lines, strconv.Itoa(len(names)+1)+". "+c.t("wa.debt.account_new"))
	return c.say(ctx, s, c.t("wa.debt.ask_account", "name", whatsapp.SafeText(d.Name), "list", strings.Join(lines, "\n")))
}

// waPaidConfirm reads the payment back: what they owe after it, and what
// will be kept as their credit.
func (s *Server) waPaidConfirm(ctx context.Context, c *chat, d *chatDebt) error {
	if err := s.debtLink(ctx, c, d); err != nil {
		return err
	}
	var owed int64
	if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		owed, _, err = owedBy(ctx, tx, c.tenant.ID, d.Customer)
		return err
	}); err != nil {
		return err
	}
	d.Phase, d.Nonce = "confirm", uuid.NewString()
	if err := s.saveDebt(ctx, c, d); err != nil {
		return err
	}
	how := c.t("wa.debt.how_cash")
	if d.How == "transfer" {
		how = c.t("wa.debt.how_transfer", "account", whatsapp.SafeText(d.Channel))
	}
	msg := c.t("wa.debt.confirm_paid", "name", whatsapp.SafeText(d.Name), "amount", invoicing.Naira(d.AmountKobo), "how", how,
		"total", invoicing.Naira(max(owed-d.AmountKobo, 0)))
	if extra := d.AmountKobo - owed; extra > 0 {
		msg += "\n" + c.t("wa.debt.extra_credit", "amount", invoicing.Naira(extra))
	}
	if d.Link != "" {
		// Their Taskiem invoices are theirs to pay from their bills.
		msg += "\n" + c.t("wa.debt.paid_private", "name", whatsapp.SafeText(d.Name))
	}
	return c.say(ctx, s, msg, tableYesButtons(c)...)
}

// waPaidNow posts the payment agreed as a money log entry (cash, or a
// transfer entered under its account's channel), makes it the customer's
// money and counts it towards their open lines oldest first, the rest
// their credit.
func (s *Server) waPaidNow(ctx context.Context, c *chat, d *chatDebt) error {
	var paid debtPaid
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		if isWhoRef(d.Key) {
			// Paid by someone not yet in the book: in it from now on.
			cust, err := s.whoBook(ctx, tx, c.tenant.ID, d.Key, c.p.Actor())
			if err != nil {
				return err
			}
			d.use(cust)
		}
		var err error
		paid, err = s.recordDebtPayment(ctx, tx, c.tenant.ID, debtPayment{Customer: d.Customer, Name: d.Name, AmountKobo: d.AmountKobo, How: d.How,
			Channel: d.Channel, Key: "chat:" + d.Nonce, By: c.p.Actor(), Reason: "recorded in chat"})
		return err
	})
	if errors.Is(err, errBadRequest) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.debt.refused", "reason", whatsapp.SafeText(strings.TrimPrefix(err.Error(), errBadRequest.Error()+": "))))
	}
	if err != nil {
		return err
	}
	parts, owed, credit, paidEntry := paid.Parts, paid.OwedKobo, paid.CreditKobo, paid.Entry
	m := s.matcher()
	if c.made != nil && paidEntry != uuid.Nil {
		c.made("debt_payment", paidEntry)
	}
	if err := m.TellPaid(ctx, c.tenant.ID, parts); err != nil {
		s.Logger.Warn("chat: telling a payment", "err", err)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	msg := c.t("wa.debt.paid_recorded", "name", whatsapp.SafeText(d.Name), "amount", invoicing.Naira(d.AmountKobo), "total", invoicing.Naira(owed))
	if credit > 0 {
		msg += "\n" + c.t("wa.debt.credit_held", "amount", invoicing.Naira(credit))
	}
	if err := c.say(ctx, s, msg); err != nil {
		return err
	}
	if c.tools || c.cards() {
		s.keepDebtCard(ctx, c, "debt_paid", debtPaidCardOf(paid, d.Customer, d.Name, d.AmountKobo, d.How))
	}
	return nil
}

// debtCardKind reports whether a kept message is a Debtors card:
// Taskiem's own JSON (amounts, ids), kept as it is.
func debtCardKind(kind string) bool { return kind == "debtors" || kind == "debt_paid" }

// debtorsCard is a debtors row's body: what was owed when asked. The card
// reads the list live (GET /v1/debtors).
type debtorsCard struct {
	TotalKobo int64 `json:"total_kobo"`
	Count     int   `json:"count"`
}

// debtPaidCard is a debt_paid row's body: a payment recorded, the invoices
// it paid, what the customer still owes, and what of this payment was kept
// as their credit (not credit they held before).
type debtPaidCard struct {
	EntryID    uuid.UUID  `json:"entry_id"`
	CustomerID string     `json:"customer_id"`
	Name       string     `json:"name"`
	AmountKobo int64      `json:"amount_kobo"`
	How        string     `json:"how"` // cash or transfer
	Parts      []paidPart `json:"parts"`
	OwedKobo   int64      `json:"owed_kobo"`
	CreditKobo int64      `json:"credit_kobo"`
	// Undone is filled in as the chat is read (attachDebtUndone), never kept.
	Undone bool `json:"undone,omitempty"`
}

// attachDebtUndone marks each payment recorded card whose payment was taken
// back since, so it does not say Paid when the chat is read again.
func attachDebtUndone(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	cards := map[int]debtPaidCard{}
	var ids []uuid.UUID
	for i, m := range msgs {
		if m.Kind != "debt_paid" {
			continue
		}
		var c debtPaidCard
		if json.Unmarshal([]byte(m.Text), &c) != nil || c.EntryID == uuid.Nil {
			continue
		}
		cards[i] = c
		ids = append(ids, c.EntryID)
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT corrects FROM money_entries WHERE tenant_id = $1 AND corrects = ANY ($2)`, p.TenantID, ids)
	if err != nil {
		return err
	}
	undone, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for i, c := range cards {
		if slices.Contains(undone, c.EntryID) {
			c.Undone = true
			b, _ := json.Marshal(c)
			msgs[i].Text = string(b)
		}
	}
	return nil
}

func debtPaidCardOf(paid debtPaid, customer, name string, amount int64, how string) debtPaidCard {
	if how == "" {
		how = "cash"
	}
	card := debtPaidCard{EntryID: paid.Entry, CustomerID: customer, Name: name, AmountKobo: amount, How: how, Parts: []paidPart{}, OwedKobo: paid.OwedKobo}
	kept := amount
	for _, x := range paid.Parts {
		card.Parts = append(card.Parts, paidPart{InvoiceID: x.Invoice.ID, Number: x.Invoice.Number, AmountKobo: x.AmountKobo, Paid: x.Became})
		kept -= x.AmountKobo
	}
	card.CreditKobo = max(kept, 0)
	return card
}

// keepDebtCard keeps a Debtors card in the person's Taskiem
// conversation, and, on the web, in the answer to the message.
func (s *Server) keepDebtCard(ctx context.Context, c *chat, kind string, body any) {
	if c.p == nil {
		return
	}
	b, err := json.Marshal(body)
	if err != nil {
		return
	}
	id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, "web", false, kind, string(b), nil)
	if live := liveOf(ctx); live != nil && live.user == c.p.UserID {
		if id == uuid.Nil {
			id = uuid.Must(uuid.NewV7())
		}
		live.add(TaskiemMessage{ID: id, Channel: "web", Kind: kind, Text: string(b), CreatedAt: time.Now().UTC()})
	}
}

// --- the replies ---

// waDebtReply takes a message while a debt or payment is recorded.
func (s *Server) waDebtReply(ctx context.Context, c *chat, text, cmd string) error {
	d := c.data.Debt
	if !c.p.Can(PermInvoiceManage) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	num := func() (int, bool) {
		n, err := strconv.Atoi(strings.TrimSpace(text))
		return n, err == nil
	}
	switch d.Phase {
	case "pick":
		n, ok := num()
		switch {
		case ok && n >= 1 && n <= len(d.Pick):
			if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
				cust, err := s.whoByRef(ctx, tx, c.tenant.ID, d.Pick[n-1])
				d.use(cust)
				return err
			}); err != nil {
				return err
			}
			switch d.Op {
			case "paid":
				return s.waPaidHow(ctx, c, d)
			case "send":
				return s.waSendConfirm(ctx, c, d)
			}
			return s.waOwesTerms(ctx, c, d)
		case ok && n == len(d.Pick)+1 && d.Op == "owes":
			d.Key, d.Customer, d.Phase, d.Name = "", "", "phone", tidyName(d.Name)
			if err := s.saveDebt(ctx, c, d); err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.debt.ask_phone", "name", whatsapp.SafeText(d.Name)))
		}
		return c.say(ctx, s, c.t("wa.rows.pick_again", "max", strconv.Itoa(len(d.Pick)+boolInt(d.Op == "owes"))))
	case "phone":
		if !isSkip(text) {
			p, err := sender.NormalisePhone(strings.TrimSpace(text), s.smsCountries())
			if err != nil {
				return c.say(ctx, s, c.t("wa.debt.phone_bad"))
			}
			if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
				env, err := s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "phone", p)
				d.Phone = env
				return err
			}); err != nil {
				return err
			}
		}
		return s.waOwesTerms(ctx, c, d)
	case "terms":
		// One of the list by its number, or any time of their own; the
		// answer says back what was set.
		if n, ok := num(); ok && n >= 1 && n <= len(creditChoices) {
			return s.waSetTerms(ctx, c, d, creditTerms{Days: creditChoices[n-1], None: creditChoices[n-1] == 0})
		}
		terms, ok := readTerms(text)
		if !ok && !timeRe.MatchString(strings.TrimSpace(text)) {
			// In other words ("give them till weekend"): the model's reading.
			terms, ok = readTerms(s.modelAnswer(ctx, c, text, c.t("wa.debt.ask_terms", "list", termsList(c)), termsAnswers))
		}
		if !ok {
			return c.say(ctx, s, c.t("wa.debt.terms_again", "list", termsList(c)))
		}
		return s.waSetTerms(ctx, c, d, terms)
	case "apply":
		switch cmd {
		case "yes", "y", "ok", "okay":
			var n int
			if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
				var err error
				n, err = invoicing.ApplyCreditTerms(ctx, tx, c.tenant.ID, c.p.Actor())
				return err
			}); err != nil {
				return err
			}
			if err := c.say(ctx, s, c.t("wa.debt.applied", "count", strconv.Itoa(n))); err != nil {
				return err
			}
		case "no", "n":
			if err := c.say(ctx, s, c.t("wa.debt.apply_no")); err != nil {
				return err
			}
		default:
			return c.say(ctx, s, c.t("wa.rows.reminder"), tableYesButtons(c)...)
		}
		if d.Op == "owes" {
			return s.waOwesTerms(ctx, c, d)
		}
		return s.saveSession(ctx, c, stateIdle, chatData{}, 0)
	case "how":
		switch n, ok := num(); {
		case ok && n == 1, cmd == "cash":
			d.How = "cash"
		case ok && n == 2, cmd == "transfer", cmd == "bank":
			d.How = "transfer"
		default:
			return c.say(ctx, s, c.t("wa.debt.ask_how", "name", whatsapp.SafeText(d.Name)))
		}
		return s.waPaidHow(ctx, c, d)
	case "account":
		n, ok := num()
		switch {
		case ok && n >= 1 && n <= len(d.Accounts):
			acct := d.Accounts[n-1]
			if rail, isRail := strings.CutPrefix(acct, "rail:"); isRail {
				// The rail's report is the record: nothing is posted.
				_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
				return c.say(ctx, s, c.t("wa.debt.transfer_rail", "name", whatsapp.SafeText(d.Name), "account", whatsapp.SafeText(rail)))
			}
			d.Channel = acct
			return s.waPaidConfirm(ctx, c, d)
		case ok && n == len(d.Accounts)+1:
			d.Phase = "account_name"
			if err := s.saveDebt(ctx, c, d); err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.debt.ask_account_name"))
		}
		return c.say(ctx, s, c.t("wa.rows.pick_again", "max", strconv.Itoa(len(d.Accounts)+1)))
	case "account_name":
		ch := strings.ToLower(strings.TrimSpace(text))
		if !moneylog.ValidChannel(ch) {
			return c.say(ctx, s, c.t("wa.debt.account_name_bad"))
		}
		d.Channel = ch
		return s.waPaidConfirm(ctx, c, d)
	case "confirm":
		switch cmd {
		case "yes", "y", "ok", "okay", "record", "send":
			switch d.Op {
			case "paid":
				return s.waPaidNow(ctx, c, d)
			case "send":
				return s.waSendNow(ctx, c, d)
			}
			return s.waOwesNow(ctx, c, d)
		case "no", "n":
			_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
			return c.say(ctx, s, c.t("wa.debt.not_recorded"))
		case "invoice", "invoice them", "bill", "bill them":
			if d.Op == "owes" && d.Link != "" && d.Invoiceable {
				return s.waDebtToInvoice(ctx, c, d)
			}
		}
		return c.say(ctx, s, c.t("wa.rows.reminder"), tableYesButtons(c)...)
	}
	return s.saveSession(ctx, c, stateIdle, chatData{}, 0)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- credit terms ---

// waCreditTerms answers "credit terms 14 days", "credit terms 1 day by 5pm".
func (s *Server) waCreditTerms(ctx context.Context, c *chat, terms creditTerms) error {
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	return s.waSetTerms(ctx, c, &chatDebt{Op: "terms"}, terms)
}

// waSetTerms keeps the terms and offers them to the open lines already
// recorded, if there are any.
func (s *Server) waSetTerms(ctx context.Context, c *chat, d *chatDebt, terms creditTerms) error {
	var open int
	// untimed: the terms had a time of day and have none now, said.
	untimed := false
	if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		was, err := invoicing.GetSettings(ctx, tx, c.tenant.ID)
		if err != nil {
			return err
		}
		untimed = was.CreditTime != "" && terms.At == "" && !terms.None
		var p *int
		if !terms.None {
			p = &terms.Days
		}
		if err := invoicing.SetCreditTerms(ctx, tx, c.tenant.ID, p, terms.At, c.p.Actor()); err != nil {
			return err
		}
		open, err = invoicing.OpenCreditLines(ctx, tx, c.tenant.ID)
		return err
	}); err != nil {
		return err
	}
	msg := c.t("wa.debt.terms_set", "terms", termsWords(c, terms))
	switch {
	case terms.None:
		msg = c.t("wa.debt.terms_none_note")
	case untimed:
		msg = c.t("wa.debt.terms_set_end", "terms", termsWords(c, terms))
	}
	if open > 0 {
		d.Phase = "apply"
		if err := s.saveDebt(ctx, c, d); err != nil {
			return err
		}
		return c.say(ctx, s, msg+"\n\n"+c.t("wa.debt.ask_apply", "count", strconv.Itoa(open)), tableYesButtons(c)...)
	}
	if err := c.say(ctx, s, msg); err != nil {
		return err
	}
	if d.Op == "owes" {
		return s.waOwesTerms(ctx, c, d)
	}
	return s.saveSession(ctx, c, stateIdle, chatData{}, 0)
}

// --- reading ---

// waWhoOwes answers "who owes me?": customers with open lines and
// invoices, largest balance first, ten at most, with the total.
func (s *Server) waWhoOwes(ctx context.Context, c *chat) error {
	if !c.p.Can(PermInvoiceRead) {
		return c.say(ctx, s, c.t("wa.debt.denied_read", "org", c.tenant.Name))
	}
	type owing struct {
		customer string
		due      int64
		lines    int
		oldest   string
		at       string
		invoice  uuid.UUID
	}
	var list []owing
	var total int64
	var count int
	var names []string
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(total_kobo - paid_kobo), 0), count(DISTINCT customer_id) FROM customer_invoices
			WHERE tenant_id = $1 AND status IN ('recorded', 'sent', 'part_paid', 'overdue')`, c.tenant.ID).Scan(&total, &count); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT customer_id, sum(total_kobo - paid_kobo), count(*),
			COALESCE(to_char((array_agg(due_on ORDER BY due_on NULLS LAST, due_time NULLS LAST))[1], 'YYYY-MM-DD'), ''),
			COALESCE(to_char((array_agg(due_time ORDER BY due_on NULLS LAST, due_time NULLS LAST))[1], 'HH24:MI'), ''),
			(array_agg(id ORDER BY created_at DESC))[1]
			FROM customer_invoices WHERE tenant_id = $1 AND status IN ('recorded', 'sent', 'part_paid', 'overdue')
			GROUP BY customer_id ORDER BY 2 DESC, 1 LIMIT 10`, c.tenant.ID)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (owing, error) {
			var o owing
			return o, r.Scan(&o.customer, &o.due, &o.lines, &o.oldest, &o.at, &o.invoice)
		})
		if err != nil {
			return err
		}
		for _, o := range list {
			x, err := s.Invoices.Get(ctx, tx, c.tenant.ID, o.invoice.String())
			if err != nil {
				return err
			}
			names = append(names, x.Customer.Name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(list) == 0 {
		return c.say(ctx, s, c.t("wa.debt.nobody"))
	}
	if c.tools || c.cards() {
		// The Taskiem chat shows them as the Debtors card, read live
		// (GET /v1/debtors): the late first, each to tap.
		if err := c.say(ctx, s, c.t("wa.debt.who_head", "total", invoicing.Naira(total), "count", strconv.Itoa(count))); err != nil {
			return err
		}
		s.keepDebtCard(ctx, c, "debtors", debtorsCard{TotalKobo: total, Count: count})
		return nil
	}
	lines := []string{c.t("wa.debt.who_head", "total", invoicing.Naira(total), "count", strconv.Itoa(count))}
	for i, o := range list {
		line := c.t("wa.debt.who_line", "n", strconv.Itoa(i+1), "name", whatsapp.SafeText(names[i]), "amount", invoicing.Naira(o.due), "lines", strconv.Itoa(o.lines))
		if o.oldest != "" {
			line += " " + c.t("wa.debt.who_due", "date", dueDate(c, o.oldest, o.at))
		}
		lines = append(lines, line)
	}
	if count > len(list) {
		lines = append(lines, c.t("wa.debt.who_more", "count", strconv.Itoa(count-len(list))))
	}
	lines = append(lines, "", c.t("wa.debt.who_tail"))
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// waStatement answers "balance Ada": what she owes, line by line, her last
// payment and her credit.
func (s *Server) waStatement(ctx context.Context, c *chat, name string) error {
	if !c.p.Can(PermInvoiceRead) {
		return c.say(ctx, s, c.t("wa.debt.denied_read", "org", c.tenant.Name))
	}
	found, _, err := s.waFindDebtor(ctx, c, name)
	if err != nil {
		return err
	}
	switch {
	case len(found) == 0:
		return c.say(ctx, s, c.t("wa.debt.no_one", "name", whatsapp.SafeText(name)))
	case len(found) == 1:
		// One found, however near: the answer names them.
	default:
		list, err := s.pickList(ctx, c, found, false)
		if err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.debt.which_balance", "list", list))
	}
	cust := found[0]
	customer := cust.CustomerID
	var open []invoicing.Invoice
	var credit int64
	var last *invoicing.Payment
	var lastKobo int64
	err = s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		if open, err = s.Invoices.OpenInvoicesOf(ctx, tx, c.tenant.ID, customer); err != nil {
			return err
		}
		if credit, err = invoicing.CreditOf(ctx, tx, c.tenant.ID, customer); err != nil {
			return err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `SELECT p.invoice_id FROM customer_invoice_payments p JOIN customer_invoices i ON i.id = p.invoice_id
			WHERE i.tenant_id = $1 AND i.customer_id = $2 AND p.undoes IS NULL ORDER BY p.created_at DESC LIMIT 1`, c.tenant.ID, customer).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		x, err := s.Invoices.Get(ctx, tx, c.tenant.ID, id.String())
		if err != nil {
			return err
		}
		for i := range x.Payments {
			p := x.Payments[i]
			if p.Undoes == nil && p.UndoneBy == nil && (last == nil || p.CreatedAt.After(last.CreatedAt)) {
				last = &p
			}
		}
		if last == nil {
			return nil
		}
		// One payment may have been shared over several of their debts: all
		// of it they paid is said, not the last part.
		lastKobo = last.AmountKobo
		if last.EntryID != nil {
			return tx.QueryRow(ctx, `SELECT COALESCE(sum(p.amount_kobo), 0)::bigint FROM customer_invoice_payments p JOIN customer_invoices i ON i.id = p.invoice_id
				WHERE i.tenant_id = $1 AND i.customer_id = $2 AND p.entry_id = $3 AND p.undoes IS NULL
				AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)`, c.tenant.ID, customer, *last.EntryID).Scan(&lastKobo)
		}
		return nil
	})
	if err != nil {
		return err
	}
	var owed int64
	lines := []string{}
	for _, x := range open {
		owed += x.DueKobo
		line := "• " + x.Number + ": " + invoicing.Naira(x.DueKobo)
		if x.DueOn != "" {
			line += " " + c.t("wa.debt.who_due", "date", dueDate(c, x.DueOn, x.DueTime))
		}
		lines = append(lines, line)
	}
	msg := c.t("wa.debt.statement_head", "name", whatsapp.SafeText(cust.Name), "amount", invoicing.Naira(owed))
	if len(lines) > 0 {
		msg += "\n" + strings.Join(lines, "\n")
	}
	if last != nil {
		msg += "\n" + c.t("wa.debt.statement_last", "amount", invoicing.Naira(lastKobo), "date", last.CreatedAt.Format("2 Jan 2006"))
	}
	if credit > 0 {
		msg += "\n" + c.t("wa.debt.credit_held", "amount", invoicing.Naira(credit))
	}
	return c.say(ctx, s, msg)
}

// waCustomerPhone answers "Ada's number is 0803…": the phone on her record
// and her lines not yet sent.
func (s *Server) waCustomerPhone(ctx context.Context, c *chat, name, phone string) error {
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	p, err := sender.NormalisePhone(strings.TrimSpace(phone), s.smsCountries())
	if err != nil {
		return c.say(ctx, s, c.t("wa.debt.phone_bad"))
	}
	found, _, err := s.waFindDebtor(ctx, c, name)
	if err != nil {
		return err
	}
	// One found, however near: the answer names whose number it is.
	if len(found) != 1 {
		if len(found) == 0 {
			return c.say(ctx, s, c.t("wa.debt.no_one", "name", whatsapp.SafeText(name)))
		}
		list, err := s.pickList(ctx, c, found, false)
		if err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.debt.which_balance", "list", list))
	}
	err = s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		_, err := s.Invoices.SetBookPhone(ctx, tx, c.tenant.ID, found[0], p, c.p.Actor())
		return err
	})
	if errors.Is(err, invoicing.ErrInvalid) {
		return c.say(ctx, s, c.t("wa.debt.refused", "reason", whatsapp.SafeText(strings.TrimPrefix(err.Error(), "invoicing: invalid: "))))
	}
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.debt.phone_set", "name", whatsapp.SafeText(found[0].Name), "phone", whatsapp.MaskValue("phone", p)))
}

// --- send a customer their balance ---

// waSendBalance answers "send Ada her balance": one message to Ada with
// what she owes and one way to pay it (invoicing.SendBalance), read back
// first.
func (s *Server) waSendBalance(ctx context.Context, c *chat, name string) error {
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.debt.denied", "org", c.tenant.Name))
	}
	d := &chatDebt{Op: "send", Name: strings.Join(strings.Fields(name), " ")}
	found, best, err := s.waFindDebtor(ctx, c, d.Name)
	if err != nil {
		return err
	}
	switch {
	case len(found) == 0:
		return c.say(ctx, s, c.t("wa.debt.no_one", "name", whatsapp.SafeText(d.Name)))
	case takeOne(found, best, false):
		d.use(found[0])
		return s.waSendConfirm(ctx, c, d)
	}
	return s.waDebtPick(ctx, c, d, found, false)
}

// waSendConfirm reads the message back: what the customer owes, where it
// goes and how they can pay.
func (s *Server) waSendConfirm(ctx context.Context, c *chat, d *chatDebt) error {
	customer := d.Customer
	var open []invoicing.Invoice
	var own bool
	if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		if open, err = s.Invoices.OpenInvoicesOf(ctx, tx, c.tenant.ID, customer); err != nil {
			return err
		}
		accts, err := s.Invoices.AccountsOf(ctx, tx, c.tenant.ID, customer)
		own = len(accts) > 0
		return err
	}); err != nil {
		return err
	}
	name := whatsapp.SafeText(d.Name)
	if len(open) == 0 {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.debt.owes_nothing", "name", name))
	}
	last := open[len(open)-1].Customer
	to := maskContact(last.Phone)
	if to == "" {
		to = maskContact(last.Email)
	}
	if to == "" {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.debt.send_no_address", "name", name))
	}
	var due int64
	var numbers []string
	recorded := 0
	for _, x := range open {
		due += x.DueKobo
		numbers = append(numbers, x.Number)
		if x.SentAt == nil {
			recorded++
		}
	}
	if len(numbers) > 5 {
		numbers = append(numbers[:5], "…")
	}
	pay := c.t("wa.debt.send_pay_none")
	switch {
	case own:
		pay = c.t("wa.debt.send_pay_account")
	case s.Invoices.PageBase != "":
		pay = c.t("wa.debt.send_pay_link")
	}
	sent := ""
	if recorded > 0 {
		sent = "\n" + c.t("wa.debt.send_recorded", "count", strconv.Itoa(recorded))
	}
	d.Phase, d.Nonce = "confirm", uuid.NewString()
	if err := s.saveDebt(ctx, c, d); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.debt.send_confirm", "name", name, "amount", invoicing.Naira(due), "lines", strings.Join(numbers, ", "), "to", to,
		"pay", pay)+sent, tableYesButtons(c)...)
}

// waSendNow sends it, once for the read-back's key.
func (s *Server) waSendNow(ctx context.Context, c *chat, d *chatDebt) error {
	var out invoicing.BalanceSent
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		out, err = s.Invoices.SendBalance(ctx, tx, c.tenant.ID, d.Customer, c.p.Actor(), "chat:"+d.Nonce)
		return err
	})
	if errors.Is(err, invoicing.ErrInvalid) || errors.Is(err, invoicing.ErrState) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		c.notSent = true
		return c.say(ctx, s, c.t("wa.debt.send_refused", "reason", whatsapp.SafeText(strings.TrimPrefix(strings.TrimPrefix(err.Error(), "invoicing: invalid: "), "invoicing: "))))
	}
	if err != nil {
		return err
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	name := whatsapp.SafeText(d.Name)
	if len(out.Queued) == 0 {
		c.notSent = true
		return c.say(ctx, s, c.t("wa.debt.sent_nothing", "name", name))
	}
	channels := make([]string, len(out.Queued))
	for i, ch := range out.Queued {
		channels[i] = map[string]string{"sms": "SMS"}[ch]
		if channels[i] == "" {
			channels[i] = ch
		}
	}
	return c.say(ctx, s, c.t("wa.debt.sent", "name", name, "amount", invoicing.Naira(out.DueKobo), "channels", strings.Join(channels, " + ")))
}

// maskContact shows a phone or email as a message may: its last three
// digits, or the email's first letter and domain.
func maskContact(v string) string {
	if v == "" {
		return ""
	}
	if user, domain, ok := strings.Cut(v, "@"); ok {
		return maskName(user) + "@" + domain
	}
	if len(v) <= 3 {
		return "•••"
	}
	return "•••" + v[len(v)-3:]
}

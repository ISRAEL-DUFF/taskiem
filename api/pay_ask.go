package api

// A payment or a purchase said with one thing missing or in doubt
// (docs/spec/voice.md §39): "recharge this MTN number 0803…" with no
// amount, an account number with no bank, a number with a digit lost, or
// one its bank does not have. Only that is asked, everything else kept:
// in the chat with buttons, by voice with a sheet of its own (pay_ask on
// the command). The answer, tapped, typed or said, goes in the place of
// what was missing and the whole is prepared from its parts, never from
// words read a second time. Nothing is paid here.

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What a payAsk needs.
const (
	payNeedAmount = "amount"
	payNeedBank   = "bank"
	payNeedNumber = "number"
	payNeedChoice = "choice" // a purchase's company or plan, in the chat
)

// Why a number is asked for.
const (
	payWhyDigits = "digits" // not 10 digits
	payWhyBank   = "bank"   // its check digit does not fit the bank
	payWhyNone   = "none"   // the bank has no such account
)

// payAsk is a payment or a purchase waiting for one thing.
type payAsk struct {
	Need string `json:"need"`
	Why  string `json:"why,omitempty"`
	// Category is a purchase's (airtime, electricity); "" for a transfer.
	Category   string `json:"category,omitempty"`
	AmountKobo int64  `json:"amount_kobo,omitempty"`
	// Number is the account number as heard, digits only, whole or not; a
	// purchase's phone or meter.
	Number string `json:"number,omitempty"`
	Bank   string `json:"bank,omitempty"`
	// Network is a phone's, said or by its prefix.
	Network string `json:"network,omitempty"`
	// For is what it is for, as said.
	For string `json:"for,omitempty"`
	// Buy is the purchase as read so far; BuyTitle and BuySmart, the saved
	// thing its number came from.
	Buy      *billIn       `json:"buy,omitempty"`
	BuyTitle string        `json:"buy_title,omitempty"`
	BuySmart *paymentSmart `json:"buy_smart,omitempty"`
	// Banks are those the number is saved with, when it is with several.
	Banks []string `json:"banks,omitempty"`
	// Problem is why the last answer could not be prepared, in words.
	Problem string `json:"problem,omitempty"`
	// Choices are the answers offered; Question, a choice's own words;
	// Biller, that the choice is of a company; IDs, what each choice is to
	// the provider.
	Choices  []VoiceChoice `json:"choices,omitempty"`
	Question string        `json:"question,omitempty"`
	Biller   bool          `json:"biller,omitempty"`
	IDs      []string      `json:"ids,omitempty"`
	Tries    int           `json:"tries,omitempty"`
	// ID is the asking's own, in its buttons: one tapped under an earlier
	// question never answers a later one.
	ID string `json:"id,omitempty"`
}

// VoicePayAsk is what a payment said by voice still needs, for the app to
// ask on a sheet of its own (§39).
type VoicePayAsk struct {
	Need       string `json:"need"`
	Why        string `json:"why,omitempty"`
	Category   string `json:"category,omitempty"`
	AmountKobo int64  `json:"amount_kobo,omitempty"`
	Number     string `json:"number,omitempty"`
	Bank       string `json:"bank,omitempty"`
	Network    string `json:"network,omitempty"`
	Problem    string `json:"problem,omitempty"`
}

// shown is the question for the app's sheet; nil for a choice, which is
// asked with its choices.
func (p *payAsk) shown() *VoicePayAsk {
	if p == nil || p.Need == payNeedChoice {
		return nil
	}
	return &VoicePayAsk{Need: p.Need, Why: p.Why, Category: p.Category, AmountKobo: p.AmountKobo, Number: p.Number, Bank: p.Bank, Network: p.Network, Problem: p.Problem}
}

// payQuick are the amounts offered for a purchase, in naira.
var payQuick = map[string][]int64{
	"airtime":     {100, 200, 500, 1000, 2000},
	"electricity": {1000, 2000, 5000, 10000, 20000},
}

// payRun is a run of digits long enough to be meant for an account number.
var payRun = regexp.MustCompile(`\d[\d -]{4,18}\d`)

// nineBank is 9 Payment Service Bank as said: its 9 is never a digit of the
// number before it.
var nineBank = regexp.MustCompile(`(?i)\b9\s*(?:mobile\s+)?(?:psb\b|payment\s+service\s+bank\b)`)

const nineBankName = "9 Payment Service Bank"

// accountRun is the run of digits in the words that was meant for an
// account number, whole or not: seven digits or more, and not those of not
// (the amount).
func accountRun(words string, not ...string) string {
	for _, m := range payRun.FindAllString(nineBank.ReplaceAllString(words, " , "), -1) {
		if d := digitsOf(m); len(d) >= 7 && !slices.Contains(not, d) {
			return d
		}
	}
	return ""
}

// grouped is an account number or a phone as people read one out: 0123
// 456 784, 0803 123 4567.
func grouped(d string) string {
	if len(d) <= 4 {
		return d
	}
	if len(d) <= 7 {
		return d[:4] + " " + d[4:]
	}
	return d[:4] + " " + d[4:7] + " " + d[7:]
}

// payAskOf is what a transfer still needs; ok false when it has it all.
func payAskOf(p payAsk) (payAsk, bool) {
	p.Need, p.Why = "", ""
	switch {
	case len(p.Number) != 10:
		p.Need = payNeedNumber
		if p.Number != "" {
			p.Why = payWhyDigits
		}
	case p.Bank == "":
		p.Need = payNeedBank
	case p.AmountKobo <= 0:
		p.Need = payNeedAmount
	}
	return p, p.Need != ""
}

// The figures people write with a scale after them: "2 million", "5
// thousand", "1.5m".
var (
	scaledFigure = regexp.MustCompile(`(?i)(\d[\d,]*(?:\.\d+)?)\s*(k|hundred|thousand|million|mil|m|billion)\b`)
	scaledMore   = regexp.MustCompile(`^\s+(?:and\s+)?(\d{1,6}(?:\.\d+)?)(?:\s*(hundred|thousand))?\b`)
	figureScale  = map[string]float64{"k": 1e3, "hundred": 100, "thousand": 1e3, "million": 1e6, "mil": 1e6, "m": 1e6, "billion": 1e9}
	// figureOf are the words that make a figure a count of something else
	// than money.
	figureOf = regexp.MustCompile(`(?i)^(?:days?|weeks?|months?|years?|hours?|minutes?|times|gb|mb|%|percent|am|pm|dollars?|pounds?|euros?|hundreds?|thousands?|millions?|billions?)\b`)
)

// wholeFigures writes the figures said with a scale in full: "5 thousand 5
// hundred" is 5500, "1.5 million" 1500000.
func wholeFigures(text string) string {
	for range 3 {
		var b strings.Builder
		rest, did := text, false
		for {
			m := scaledFigure.FindStringSubmatchIndex(rest)
			if m == nil {
				break
			}
			scale := strings.ToLower(rest[m[4]:m[5]])
			n, err := strconv.ParseFloat(strings.ReplaceAll(rest[m[2]:m[3]], ",", ""), 64)
			if err != nil || n*figureScale[scale] > 1e13 {
				b.WriteString(rest[:m[1]])
				rest = rest[m[1]:]
				continue
			}
			n *= figureScale[scale]
			end := m[1]
			if len(scale) > 2 {
				// "5 thousand 5 hundred", "2 hundred and 50".
				if x := scaledMore.FindStringSubmatchIndex(rest[end:]); x != nil {
					more, _ := strconv.ParseFloat(rest[end+x[2]:end+x[3]], 64)
					if x[4] >= 0 {
						more *= figureScale[strings.ToLower(rest[end+x[4]:end+x[5]])]
					}
					if more < figureScale[scale] {
						n, end = n+more, end+x[1]
					}
				}
			}
			out := strconv.FormatFloat(n, 'f', 2, 64)
			b.WriteString(rest[:m[0]] + strings.TrimSuffix(out, ".00"))
			rest, did = rest[end:], true
		}
		text = b.String() + rest
		if !did {
			break
		}
	}
	return text
}

// payAmountIn is the amount an answer says ("500", "2k", "five hundred
// naira", "2 million").
func payAmountIn(answer string) (int64, bool) {
	t := strings.TrimSpace(wholeFigures(understanding.SpokenNumbers(answer)))
	if k, ok := parseKobo(strings.TrimRight(t, " .!")); ok {
		return k, true
	}
	var got []int64
	words := strings.Fields(t)
	for i, w := range words {
		if strings.HasPrefix(w, "0") {
			continue // a phone or an account number, never an amount
		}
		if k, ok := parseKobo(strings.Trim(w, ".,;:!?")); ok {
			if i+1 < len(words) && figureOf.MatchString(words[i+1]) {
				return 0, false // "3 days"
			}
			got = append(got, k)
		}
	}
	if len(got) == 1 {
		return got[0], true
	}
	return 0, false
}

// payAskAnswered puts an answer in the place of what was missing, nothing
// needed then (payAskGo asks for what still is); ok false when it is not
// one.
func (s *Server) payAskAnswered(ctx context.Context, tenant uuid.UUID, p payAsk, answer string) (payAsk, bool) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return p, false
	}
	got := p
	got.Need, got.Why, got.Problem, got.Question, got.Tries, got.ID = "", "", "", "", 0, ""
	got.Choices, got.IDs = nil, nil
	if p.Buy != nil {
		buy := *p.Buy
		got.Buy = &buy
	} else if p.Category != "" {
		return p, false
	}
	switch p.Need {
	case payNeedAmount:
		k, ok := payAmountIn(answer)
		if !ok {
			return p, false
		}
		got.AmountKobo = k
		if got.Buy != nil {
			got.Buy.AmountKobo = k
		}
		return got, true
	case payNeedBank:
		b := ""
		for _, c := range p.Choices {
			if strings.EqualFold(c.Value, answer) {
				b = c.Value // tapped: that bank, by the name it was shown with
			}
		}
		if b == "" {
			b = s.payBankAnswer(ctx, tenant, answer)
		}
		if b == "" {
			return p, false
		}
		got.Bank = b
		return got, true
	case payNeedNumber:
		spoken := understanding.SpokenNumbers(answer)
		if got.Buy != nil {
			n, ok := buyNumberIn(spoken, p.Category)
			if !ok {
				return p, false
			}
			got.Buy.Customer, got.Number = n, n
			got.BuyTitle, got.BuySmart = "", nil
			if p.Category == "airtime" || p.Category == "data" {
				got.Network = ""
			}
			return got, true
		}
		d := accountRun(spoken)
		if d == "" && strings.Trim(spoken, "0123456789 -") == "" {
			d = digitsOf(spoken)
		}
		// Another bank said, with the number or alone: the bank was the
		// one misheard.
		b := ""
		if nineBank.MatchString(spoken) {
			b = nineBankName
		} else {
			b = s.payBankAnswer(ctx, tenant, payRun.ReplaceAllString(spoken, " "))
		}
		if d == "" && b == "" {
			return p, false
		}
		if d != "" {
			got.Number = d
		}
		if b != "" {
			got.Bank = b
		}
		return got, true
	case payNeedChoice:
		i, ok := choiceSaid(p.Choices, answer)
		if !ok || got.Buy == nil {
			return p, false
		}
		id := ""
		if i < len(p.IDs) {
			id = p.IDs[i]
		}
		if p.Biller {
			got.Buy.BillerID, got.Buy.Provider = id, p.Choices[i].Value
		} else {
			got.Buy.ProductCode, got.Buy.ProductWords = id, p.Choices[i].Value
		}
		return got, true
	}
	return p, false
}

// choiceSaid is the choice an answer is: tapped, or the only one whose
// words it has, or that has its words ("Ikeja" for Ikeja Electric).
func choiceSaid(choices []VoiceChoice, answer string) (int, bool) {
	at, n := 0, 0
	for i, c := range choices {
		if strings.EqualFold(c.Value, answer) || strings.EqualFold(c.Label, answer) {
			return i, true
		}
	}
	a := " " + normalizeCommand(answer) + " "
	for i, c := range choices {
		if v := " " + normalizeCommand(c.Value) + " "; len(a) > 4 && (strings.Contains(v, a) || strings.Contains(a, v)) {
			at, n = i, n+1
		}
	}
	if n > 1 {
		// "compact" is DStv Compact, not DStv Compact Plus: the only one
		// that is no more than what was said and what all of them say.
		want, hit := choiceOwnWords(choices, answer), 0
		for i, c := range choices {
			if want != "" && choiceOwnWords(choices, c.Value) == want {
				at, hit = i, hit+1
			}
		}
		return at, hit == 1
	}
	return at, n == 1
}

// choiceOwnWords are words without those every choice has ("DStv").
func choiceOwnWords(choices []VoiceChoice, s string) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(normalizeCommand(s)), func(w string) bool {
		return !slices.ContainsFunc(choices, func(c VoiceChoice) bool {
			return !slices.Contains(strings.Fields(normalizeCommand(c.Value)), w)
		})
	}), " ")
}

// buyNumberIn is the phone, meter or smartcard number an answer says,
// digits only; whether it is a whole one is prepareBill's to say.
func buyNumberIn(spoken, category string) (string, bool) {
	if category == "airtime" || category == "data" {
		if m := airtimePhone.FindStringSubmatch(spoken); m != nil {
			return billNumber(m[1])
		}
	}
	for _, m := range payRun.FindAllString(spoken, -1) {
		if d := digitsOf(m); len(d) >= 7 {
			return d, true
		}
	}
	return "", false
}

// payBankNamed is the bank the words name: one of the payments account's
// own list by its whole name first ("Sterling Mobile" is not Sterling
// Bank), else one Taskiem knows; "" for none.
func (s *Server) payBankNamed(ctx context.Context, tenant uuid.UUID, words string) string {
	words = strings.Join(strings.Fields(strings.Trim(words, " .,!?")), " ")
	if words == "" {
		return ""
	}
	known := saved.BankNamed(words)
	rl, err := s.payRail(ctx, tenant)
	if err != nil || rl == nil {
		return known
	}
	banks, err := s.savedBanks(ctx, tenant, *rl)
	if err != nil {
		return known
	}
	items := bankItems(banks)
	name := ""
	if m, ok := matchBank(items, words); ok {
		name = m.Name
	} else {
		// Said among other words: the longest name of two words or more.
		in := " " + strings.ToLower(words) + " "
		for _, b := range items {
			if n := strings.ToLower(b.Name); strings.Contains(n, " ") && len(n) > len(name) && strings.Contains(in, " "+n+" ") {
				name = b.Name
			}
		}
	}
	if name == "" {
		if known == "" {
			// Misspelt or misheard: the bank it is nearest to, when it
			// stands out.
			known = understanding.BankMeant(words).Name
		}
		return known
	}
	if _, same := matchBank([]bankItem{{Code: "-", Name: name}}, known); same {
		return known // "Wema Bank Plc" by the name Taskiem knows
	}
	return name
}

// notThatBank are words that make an answer something else than a bank's
// name: "I don't have access to it", "is it fidelity or access".
var notThatBank = regexp.MustCompile(`(?i)\b(?:not|no|never|none|or|don'?t|don’t|isn'?t|isn’t)\b`)

// payBankAnswer is the bank an answer to "which bank?" names: one, and
// said as an answer, not in passing.
func (s *Server) payBankAnswer(ctx context.Context, tenant uuid.UUID, answer string) string {
	b := s.payBankNamed(ctx, tenant, answer)
	if b == "" || strings.EqualFold(strings.TrimSpace(answer), b) {
		return b
	}
	if notThatBank.MatchString(answer) {
		return ""
	}
	name := " " + strings.ToLower(b) + " "
	var rest []string
	for _, w := range strings.Fields(answer) {
		if !strings.Contains(name, " "+strings.ToLower(strings.Trim(w, ".,!?'’"))+" ") {
			rest = append(rest, w)
		}
	}
	if len(rest) > 5 {
		return ""
	}
	if other := saved.BankNamed(strings.Join(rest, " ")); other != "" && !sameBankName(other, b) {
		return ""
	}
	return b
}

// sameBankName reports whether two names are one bank's.
func sameBankName(a, b string) bool {
	if strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) {
		return true
	}
	_, ok := matchBank([]bankItem{{Code: "-", Name: a}}, b)
	return ok
}

// oneBank reports whether two names of a provider's list are one bank by
// Taskiem's own directory.
func oneBank(a, b string) bool {
	x, okX := understanding.DirectoryBank(a)
	y, okY := understanding.DirectoryBank(b)
	return okX && okY && x.Name == y.Name || sameBankName(a, b)
}

// payLikelyBanks are the banks an account number can be at, the ones the
// business pays most first, four at most.
func (s *Server) payLikelyBanks(ctx context.Context, tenant uuid.UUID, number string) []string {
	var out []string
	// pays reports whether the wallet pays to a bank: any, while its list
	// is not known.
	pays := func(string) bool { return true }
	if rl, err := s.payRail(ctx, tenant); err == nil && rl != nil {
		if items, err := s.payBanks(ctx, tenant, *rl, number); err == nil {
			if len(items) > 0 {
				pays = func(b string) bool {
					return slices.ContainsFunc(items, func(x bankItem) bool { return oneBank(x.Name, b) })
				}
			}
			for _, b := range items {
				// A list may have one bank twice (OPay as "OPay" and by its
				// full name): offered once.
				if b.Likely && len(out) < 4 && !slices.ContainsFunc(out, func(x string) bool { return oneBank(x, b.Name) }) {
					out = append(out, b.Name)
				}
			}
		}
	}
	if len(out) == 0 {
		for _, b := range understanding.LikelyBanks(number) {
			if pays(b) {
				out = append(out, b)
			}
		}
	}
	return out[:min(len(out), 4)]
}

// payAskWords are the question, and its answers as taps.
func (s *Server) payAskWords(ctx context.Context, c *chat, p payAsk) (string, []VoiceChoice) {
	switch p.Need {
	case payNeedAmount:
		if p.Category == "" {
			return c.t("menu.pay.account.ask.amount"), nil
		}
		var out []VoiceChoice
		for _, n := range payQuick[p.Category] {
			out = append(out, VoiceChoice{Label: invoicing.Naira(n * 100), Value: nairaWords(n * 100)})
		}
		return c.t("wa.bill.how_much", "what", billWhatShort(p.Category)), out
	case payNeedBank:
		var out []VoiceChoice
		banks := p.Banks
		if len(banks) < 2 {
			// None like what was said, or one that may not be it: those the
			// number can be at too.
			for _, b := range s.payLikelyBanks(ctx, c.tenant.ID, p.Number) {
				if len(banks) < 4 && !slices.ContainsFunc(banks, func(x string) bool { return oneBank(x, b) }) {
					banks = append(slices.Clone(banks), b)
				}
			}
		}
		for _, b := range banks {
			out = append(out, VoiceChoice{Label: b, Value: b})
		}
		return c.t("wa.pay.which_bank", "number", grouped(p.Number)), out
	case payNeedNumber:
		if p.Category != "" {
			return c.t("wa.bill.which_number", "what", buyNumberWhat(p.Category)), nil
		}
		switch p.Why {
		case payWhyDigits:
			return c.t("wa.pay.digits", "count", strconv.Itoa(len(p.Number))), nil
		case payWhyBank:
			return c.t("wa.pay.not_that_bank", "number", grouped(p.Number), "bank", whatsapp.SafeText(p.Bank)), nil
		case payWhyNone:
			return c.t("wa.pay.no_account", "number", grouped(p.Number), "bank", whatsapp.SafeText(p.Bank)), nil
		}
		return c.t("menu.pay.account.ask.number"), nil
	}
	return p.Question, p.Choices
}

// buyNumberWhat is what a purchase's number is.
func buyNumberWhat(category string) string {
	switch category {
	case "electricity":
		return "meter number"
	case "tv":
		return "smartcard number"
	}
	return "phone number"
}

// askPay asks for the one thing p needs, with why the last answer could
// not be prepared.
func (s *Server) askPay(ctx context.Context, c *chat, p payAsk) error {
	text, choices := s.payAskWords(ctx, c, p)
	if p.Problem != "" {
		text = p.Problem + " " + text
	}
	p.Choices, p.ID = choices, newAsk()
	if voiceAsk(c, voiceQuestion{ask: "pick", text: text, choices: choices, pay: &p}) {
		return c.say(ctx, s, text)
	}
	if err := s.saveSession(ctx, c, stateCollecting, chatData{PayAsk: &p}, waPendingTTL); err != nil {
		return err
	}
	if len(choices) > 0 {
		text += " " + c.t("wa.pay.or_type")
	}
	return s.sayTaps(ctx, c, text, p.ID, choices)
}

// payGoKey carries a payment asked about to the next message read in this
// context (payGoWith): its question answered, or to be asked in the chat it
// goes on in.
type payGoKey struct{}

type payGo struct {
	ask  payAsk
	done atomic.Bool
}

func payGoWith(ctx context.Context, p payAsk) context.Context {
	return context.WithValue(ctx, payGoKey{}, &payGo{ask: p})
}

// payGoOf is the payment carried, once.
func payGoOf(ctx context.Context) (payAsk, bool) {
	g, ok := ctx.Value(payGoKey{}).(*payGo)
	if !ok || g.done.Swap(true) {
		return payAsk{}, false
	}
	return g.ask, true
}

// payAskGo goes on with a payment asked about: what it still needs asked,
// or, with all of it known, prepared from its own parts.
func (s *Server) payAskGo(ctx context.Context, c *chat, p payAsk) error {
	if c.p == nil || c.p.UserID == uuid.Nil || c.tenant.ID == uuid.Nil || !c.p.Can(PermMoneyPay) || c.p.youHeld != "" || p.Category != "" && p.Buy == nil {
		return c.say(ctx, s, c.t("wa.pay.who_dropped"))
	}
	if p.Category != "" {
		in := *p.Buy
		in.title, in.smart, in.asked = p.BuyTitle, p.BuySmart, true
		if p.Need != "" {
			return s.askPay(ctx, c, p)
		}
		return s.sayBillPrepared(ctx, c, in)
	}
	if p.Need != "" {
		return s.askPay(ctx, c, p)
	}
	if next, more := payAskOf(p); more {
		return s.askPay(ctx, c, next)
	}
	cmd := payCommand{AmountKobo: p.AmountKobo, AccountNumber: p.Number, BankName: p.Bank, For: p.For, asked: true}
	cmd.Purpose, cmd.PurposeNote, cmd.Note = readPurpose(p.For)
	// Saved already, at that bank: paid as that saved account (the only
	// way staff pay).
	have, err := s.savedAccountsWith(ctx, chatOwner(c), p.Number)
	if err != nil {
		return err
	}
	for _, x := range have {
		if sameBankName(x.bank, p.Bank) {
			cmd.Payee, cmd.AccountNumber, cmd.BankName = x.name, "", ""
			break
		}
	}
	if cmd.Payee == "" && !payOwner(c) {
		return c.say(ctx, s, c.t("wa.pay.fwd.staff"))
	}
	_, err = s.waPayPrepare(ctx, c, cmd, "")
	return err
}

// payAnsPrefix is an answer's button: pans:<the asking>:<the answer>.
const payAnsPrefix = "pans:"

// payAnsStale answers a button of a question no longer waiting: false for
// anything else.
func (s *Server) payAnsStale(ctx context.Context, c *chat) (bool, error) {
	v, ok := strings.CutPrefix(c.in.Reply, payAnsPrefix)
	if !ok {
		return false, nil
	}
	id, _, _ := strings.Cut(v, ":")
	switch {
	case c.state == stateIdle:
		return true, c.say(ctx, s, c.t("wa.yes_stale_none"))
	case c.data.PayAsk == nil:
		return true, c.say(ctx, s, c.t("wa.yes_stale"))
	case c.data.PayAsk.ID != id:
		// Another question waits: that one again.
		return true, s.askPay(ctx, c, *c.data.PayAsk)
	}
	return false, nil
}

// sayTaps says a question with its answers as buttons, each naming the
// asking (id); on WhatsApp, which shows three with short words of their
// own, a list beyond that (ten at most).
func (s *Server) sayTaps(ctx context.Context, c *chat, ask, id string, choices []VoiceChoice) error {
	at := payAnsPrefix + id + ":"
	long := len(choices) > 3
	titles := map[string]bool{}
	for _, o := range choices {
		t := clipTitle(o.Label)
		long = long || titles[t] // two that would read the same
		titles[t] = true
	}
	if c.ch.Name() == "whatsapp" && long {
		l := &whatsapp.List{Button: c.t("menu.choose"), Sections: []whatsapp.ListSection{{}}}
		for _, o := range choices[:min(len(choices), 10)] {
			row := whatsapp.ListRow{ID: clipRunes(at+o.Value, 200), Title: clipRunes(o.Label, 24)}
			if row.Title != o.Label {
				row.Description = clipRunes(o.Label, 72)
			}
			l.Sections[0].Rows = append(l.Sections[0].Rows, row)
		}
		if c.note != "" {
			ask, c.note = c.note+"\n\n"+ask, ""
		}
		_, err := c.ch.Send(ctx, c.addr, whatsapp.Message{Text: c.ch.Prefix(c.tenant.Name) + ask, List: l})
		return err
	}
	var bs []whatsapp.Button
	for _, o := range choices {
		bs = append(bs, whatsapp.Button{ID: at + o.Value, Title: clipTitle(o.Label)})
	}
	return c.say(ctx, s, ask, bs...)
}

// waPayAskReply takes the answer to what a payment needed. Another whole
// command, or words that are no answer where the model can read them, are
// a new message.
func (s *Server) waPayAskReply(ctx context.Context, c *chat, text, cmd string) error {
	p := *c.data.PayAsk
	answer, pressed := strings.CutPrefix(c.in.Reply, payAnsPrefix+p.ID+":")
	if !pressed {
		answer = text
		switch cmd {
		case "cancel", "stop", "no":
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.pay.who_dropped"))
		}
	}
	// An account number and its bank answer "which number?", so they are
	// not a message of their own there.
	_, whole := readPayWords(text)
	if !pressed && (whole || airtimeNoAmount(text) || p.Need != payNeedNumber && s.wholeCommand(ctx, c, text)) {
		return s.payAskLetGo(ctx, c)
	}
	got, ok := s.payAskAnswered(ctx, c.tenant.ID, p, answer)
	if !ok {
		if can, _ := s.modelCanRead(ctx, c); can && !pressed {
			return s.payAskLetGo(ctx, c)
		}
		if p.Tries++; p.Tries > 2 {
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.pay.who_dropped"))
		}
		return s.askPay(ctx, c, p)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	c.state, c.data = stateIdle, chatData{}
	if err := s.payAskGo(ctx, c, got); err != nil {
		return err
	}
	if c.state == stateIdle {
		s.clearWindow(ctx, c)
	}
	return nil
}

// payAskLetGo lets the question go and reads the message as a new one, the
// model told what was waiting.
func (s *Server) payAskLetGo(ctx context.Context, c *chat) error {
	c.waitingWas = s.waitingWords(c)
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	return s.waCommand(ctx, c)
}

// payAskFromAction is a transfer an action's values and the words say in
// part (the engine's or the model's reading): what is there kept, Need the
// first thing to ask, "" when nothing is. ok false when the words hold
// nothing of one yet.
func payAskFromAction(text string, values map[string]string) (payAsk, bool) {
	p := payAsk{Number: digitsOf(values["number"]), Bank: saved.BankNamed(values["bank"]), For: payForWords(values)}
	if p.Bank == "" {
		p.Bank = strings.TrimSpace(values["bank"])
	}
	if k, ok := parseKobo(strings.TrimSpace(values["amount"])); ok {
		p.AmountKobo = k
	}
	if p.Number == "" {
		p.Number = accountRun(understanding.SpokenNumbers(text), strconv.FormatInt(p.AmountKobo/100, 10))
	}
	if p.Number == "" {
		return payAsk{}, false
	}
	if p.Bank == "" {
		// Named, but not as it is written: the bank it is nearest to, or
		// the few nearest, to pick from.
		g := understanding.BankMeant(payBankPlace(understanding.SpokenNumbers(text), p.Number))
		p.Bank, p.Banks = g.Name, g.Near
	}
	p, _ = payAskOf(p)
	return p, true
}

// payAskOrGo asks for what a payment still needs, or prepares it.
func (s *Server) payAskOrGo(ctx context.Context, c *chat, p payAsk) error {
	if p.Need != "" {
		return s.askPay(ctx, c, p)
	}
	return s.payAskGo(ctx, c, p)
}

// payForWord starts what a payment is for.
var payForWord = regexp.MustCompile(`(?i)\s+for\s`)

// payBankPlace are the words where the bank is said: those after the
// account number, up to what the payment is for; or, with none, those
// between "to" and the number ("to my OPay account 0123456789").
func payBankPlace(text, number string) string {
	for _, at := range payRun.FindAllStringIndex(text, -1) {
		if digitsOf(text[at[0]:at[1]]) != number {
			continue
		}
		after := text[at[1]:]
		if i := payForWord.FindStringIndex(after); i != nil {
			after = after[:i[0]]
		}
		if strings.IndexFunc(after, unicode.IsLetter) >= 0 {
			return after
		}
		before := strings.ToLower(text[:at[0]])
		if i := strings.LastIndex(before, " to "); i >= 0 {
			return before[i+4:]
		}
		return ""
	}
	return ""
}

// payNumberAsk is the question for an account the bank does not have: its
// number to check, the bank kept. ok false for any other refusal.
func payNumberAsk(pr payRefused, cmd payCommand) (payAsk, bool) {
	if cmd.AccountNumber == "" || pr.code != "no_account" && pr.code != "name_not_checked" {
		return payAsk{}, false
	}
	p := payAsk{Need: payNeedNumber, Why: payWhyNone, AmountKobo: cmd.AmountKobo, Number: cmd.AccountNumber, Bank: cmd.BankName, For: cmd.For}
	// The number's own check digit says it cannot be this bank's.
	if fits, known := saved.NUBANFits(saved.CBNCode("", cmd.BankName), cmd.AccountNumber); known && !fits {
		p.Why = payWhyBank
	} else if pr.code != "no_account" {
		return payAsk{}, false
	}
	return p, true
}

// savedAccount is a saved account's name and bank.
type savedAccount struct{ name, bank string }

// savedAccountsWith are the saved accounts with this number, of o's: the
// same number can be at two banks.
func (s *Server) savedAccountsWith(ctx context.Context, o savedOwner, number string) ([]savedAccount, error) {
	var out []savedAccount
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		where, who := ownerWhere(o)
		rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND kind = $2 AND details->>'last4' = $3 ORDER BY name`, who, saved.KindBankAccount, saved.Last4(number))
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedRow, error) { return scanSaved(r) })
		if err != nil {
			return err
		}
		for _, x := range list {
			n, err := s.openSaved(ctx, tx, o, x.ID, x.Sealed)
			if err != nil {
				return err
			}
			if n == number {
				bank, _ := x.Details["bank_name"].(string)
				out = append(out, savedAccount{name: x.Name, bank: bank})
			}
		}
		return nil
	})
	return out, err
}

// voiceSaveOffer adds, to a payment said to an account number, the name to
// keep the account by (save_as): for one who may keep the business's saved
// things, the account not among them yet.
func (s *Server) voiceSaveOffer(ctx context.Context, p *Principal, x *payment) {
	if x.Voice == nil || x.Kind == "bill" || x.Voice.Account == "" || x.AccountName == nil || *x.AccountName == "" || p.UserID == uuid.Nil || !p.Can(PermSavedManage) {
		return
	}
	o := savedOwner{tenant: p.TenantID, by: p.UserID}
	have, err := s.savedAccountsWith(ctx, o, x.Voice.Account)
	if err == nil && !slices.ContainsFunc(have, func(h savedAccount) bool { return sameBankName(h.bank, x.BankName) }) {
		var names map[string]bool
		if err = s.savedTx(ctx, o, func(tx pgx.Tx) (err error) {
			names, err = savedNamesTx(ctx, tx, o)
			return err
		}); err == nil {
			x.Voice.SaveAs = accountSaveName(*x.AccountName, func(n string) bool { return names[n] })
		}
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		s.Logger.Warn("voice: offering to save an account paid", "err", err)
	}
}

// chatOwner is whose saved things the chat reads: the person's own on
// You, else the business's.
func chatOwner(c *chat) savedOwner {
	if c.p.you {
		return savedOwner{person: c.p.UserID, by: c.p.UserID}
	}
	return savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
}

// payOwner reports whether the person may pay an account number at all:
// staff pay saved accounts only.
func payOwner(c *chat) bool { return slices.Contains(c.p.Roles, "owner") }

// airtimeNoAmount reports whether a recharge in words says no amount
// anywhere: no figure but who it is for, in figures or in words.
func airtimeNoAmount(text string) bool {
	a, ok := readAirtime(text)
	if !ok || a.Data || a.AmountKobo > 0 {
		return false
	}
	rest := airtimeNet.ReplaceAllString(strings.Replace(strings.TrimSpace(text), a.To, " ", 1), " ")
	return digitsOf(rest) == "" && understanding.SpokenNumbers(rest) == rest
}

package api

// A payment or a purchase said with one thing missing or in doubt
// (docs/spec/voice.md §39): "recharge this MTN number 0803…" with no
// amount, an account number with no bank, a number with a digit lost, or
// one its bank does not have. Only that is asked, everything else kept:
// in the chat with buttons, by voice with a sheet of its own (pay_ask on
// the command). The answer, tapped, typed or said, is put with the rest and
// the whole is read again as if said so. Nothing is paid here.

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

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
	// Words are a purchase's own, the answer put in them; Biller, that the
	// choice is of a company.
	Words  string `json:"words,omitempty"`
	Biller bool   `json:"biller,omitempty"`
	// Choices are the answers offered; Question, a choice's own words.
	Choices  []VoiceChoice `json:"choices,omitempty"`
	Question string        `json:"question,omitempty"`
	Tries    int           `json:"tries,omitempty"`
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
}

func (p *payAsk) shown() *VoicePayAsk {
	if p == nil {
		return nil
	}
	return &VoicePayAsk{Need: p.Need, Why: p.Why, Category: p.Category, AmountKobo: p.AmountKobo, Number: p.Number, Bank: p.Bank, Network: p.Network}
}

// payQuick are the amounts offered for a purchase, in naira.
var payQuick = map[string][]int64{
	"airtime":     {100, 200, 500, 1000, 2000},
	"electricity": {1000, 2000, 5000, 10000, 20000},
}

// payRun is a run of digits long enough to be meant for an account number.
var payRun = regexp.MustCompile(`\d[\d -]{4,18}\d`)

// accountRun is the run of digits in the words that was meant for an
// account number, whole or not: seven digits or more.
func accountRun(words string) string {
	for _, m := range payRun.FindAllString(words, -1) {
		if d := digitsOf(m); len(d) >= 7 {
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

// words are the whole, as said in one go.
func (p payAsk) words() string {
	out := "send " + nairaWords(p.AmountKobo) + " to " + p.Number + " " + p.Bank
	if p.For != "" {
		out += " for " + p.For
	}
	return out
}

// payAmountIn is the amount an answer says ("500", "2k", "five hundred
// naira").
func payAmountIn(answer string) (int64, bool) {
	t := strings.TrimSpace(understanding.SpokenNumbers(answer))
	if k, ok := parseKobo(strings.TrimRight(t, " .!")); ok {
		return k, true
	}
	var got []int64
	for _, w := range strings.Fields(t) {
		if strings.HasPrefix(w, "0") {
			continue // a phone or an account number, never an amount
		}
		if k, ok := parseKobo(strings.Trim(w, ".,;:!?")); ok {
			got = append(got, k)
		}
	}
	if len(got) == 1 {
		return got[0], true
	}
	return 0, false
}

// answered puts an answer with the rest; ok false when it is not one.
func (s *Server) payAskAnswered(ctx context.Context, tenant uuid.UUID, p payAsk, answer string) (payAsk, bool) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return p, false
	}
	switch p.Need {
	case payNeedAmount:
		k, ok := payAmountIn(answer)
		p.AmountKobo = k
		if ok && p.Category != "" {
			p.Words = payWordsWith(p.Words, p.Category, nairaWords(k))
		}
		return p, ok
	case payNeedBank:
		b := s.payBankNamed(ctx, tenant, answer)
		if b == "" {
			return p, false
		}
		p.Bank = b
		return p, true
	case payNeedNumber:
		spoken := understanding.SpokenNumbers(answer)
		d := accountRun(spoken)
		if d == "" && strings.Trim(spoken, "0123456789 -") == "" {
			d = digitsOf(spoken)
		}
		// Another bank said, with the number or alone: the bank was the
		// one misheard.
		b := s.payBankNamed(ctx, tenant, payRun.ReplaceAllString(spoken, " "))
		if d == "" && b == "" {
			return p, false
		}
		if d != "" {
			p.Number = d
		}
		if b != "" {
			p.Bank = b
		}
		return p, true
	case payNeedChoice:
		for _, c := range p.Choices {
			if strings.EqualFold(c.Value, answer) || strings.EqualFold(c.Label, answer) {
				p.Words = billWordsWith(p.Words, p.Biller, c.Value)
				return p, true
			}
		}
		return p, false
	}
	return p, false
}

// payWordsWith puts an amount in a purchase's words, before who it is for,
// where the words are read for one.
func payWordsWith(words, category, amount string) string {
	words = strings.TrimSpace(words)
	if category == "airtime" {
		for _, re := range []*regexp.Regexp{airtimeTo, airtimeLast} {
			if loc := re.FindStringIndex(words); loc != nil {
				return strings.TrimSpace(words[:loc[0]]) + " " + amount + " " + strings.TrimSpace(words[loc[0]:])
			}
		}
	}
	return billWordsWith(words, false, amount)
}

// payBankNamed is the bank the words name: one Taskiem knows, else one of
// the payments account's own list by its whole name; "" for none.
func (s *Server) payBankNamed(ctx context.Context, tenant uuid.UUID, words string) string {
	words = strings.Join(strings.Fields(strings.Trim(words, " .,!?")), " ")
	if words == "" {
		return ""
	}
	list := func() []bankItem {
		rl, err := s.payRail(ctx, tenant)
		if err != nil || rl == nil {
			return nil
		}
		banks, err := s.savedBanks(ctx, tenant, *rl)
		if err != nil {
			return nil
		}
		return bankItems(banks)
	}
	if b := saved.BankNamed(words); b != "" {
		return b
	}
	for _, b := range list() {
		if strings.EqualFold(b.Name, words) {
			return b.Name
		}
	}
	return ""
}

// payLikelyBanks are the banks an account number can be at, the ones the
// business pays most first, four at most.
func (s *Server) payLikelyBanks(ctx context.Context, tenant uuid.UUID, number string) []string {
	var out []string
	if rl, err := s.payRail(ctx, tenant); err == nil && rl != nil {
		if items, err := s.payBanks(ctx, tenant, *rl, number); err == nil {
			for _, b := range items {
				if b.Likely && len(out) < 4 {
					out = append(out, b.Name)
				}
			}
		}
	}
	if len(out) == 0 {
		out = understanding.LikelyBanks(number)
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
		for _, b := range s.payLikelyBanks(ctx, c.tenant.ID, p.Number) {
			out = append(out, VoiceChoice{Label: b, Value: b})
		}
		return c.t("wa.pay.which_bank", "number", grouped(p.Number)), out
	case payNeedNumber:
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

// askPay asks for the one thing p needs.
func (s *Server) askPay(ctx context.Context, c *chat, p payAsk) error {
	text, choices := s.payAskWords(ctx, c, p)
	p.Choices = choices
	if voiceAsk(c, voiceQuestion{ask: "pick", text: text, choices: choices, pay: &p}) {
		return c.say(ctx, s, text)
	}
	if err := s.saveSession(ctx, c, stateCollecting, chatData{PayAsk: &p}, waPendingTTL); err != nil {
		return err
	}
	if len(choices) > 0 {
		text += " " + c.t("wa.pay.or_type")
	}
	return s.sayTaps(ctx, c, text, choices)
}

// voicePayKey carries, on a reading again, a payment said whose answer
// still leaves something to ask.
type voicePayKey struct{}

// voicePayAsks is the next thing asked of a payment said, nothing read
// again: the words stay as heard.
func (s *Server) voicePayAsks(ctx context.Context, j voiceJob, ch chatChannel, addr string, end voiceEnd) (voiceEnd, bool) {
	p, ok := ctx.Value(voicePayKey{}).(payAsk)
	if !ok {
		return end, false
	}
	c, ok := s.voiceChatOf(ctx, j, ch, addr, j.words)
	if !ok {
		return end, false
	}
	text, choices := s.payAskWords(ctx, c, p)
	p.Choices = choices
	end.state, end.reason, end.action, end.payKobo = "unsorted", text, "pay.account", p.AmountKobo
	end.q = voiceQuestion{ask: "pick", text: text, choices: append(slices.Clone(choices), VoiceChoice{Label: "Continue in chat", Value: voiceContinue}), pay: &p}
	return end, true
}

// sayTaps says a question with its answers as buttons; on WhatsApp, which
// shows three, a list beyond that (ten at most).
func (s *Server) sayTaps(ctx context.Context, c *chat, ask string, choices []VoiceChoice) error {
	if c.ch.Name() == "whatsapp" && len(choices) > 3 {
		l := &whatsapp.List{Button: c.t("menu.choose"), Sections: []whatsapp.ListSection{{}}}
		for _, o := range choices[:min(len(choices), 10)] {
			l.Sections[0].Rows = append(l.Sections[0].Rows, whatsapp.ListRow{ID: ansPrefix + o.Value, Title: clipRunes(o.Label, 24)})
		}
		if c.note != "" {
			ask, c.note = c.note+"\n\n"+ask, ""
		}
		_, err := c.ch.Send(ctx, c.addr, whatsapp.Message{Text: c.ch.Prefix(c.tenant.Name) + ask, List: l})
		return err
	}
	var bs []whatsapp.Button
	for _, o := range choices {
		bs = append(bs, whatsapp.Button{ID: ansPrefix + o.Value, Title: clipTitle(o.Label)})
	}
	return c.say(ctx, s, ask, bs...)
}

// waPayAskReply takes the answer to what a payment needed. Another whole
// command, or words that are no answer where the model can read them, are
// a new message.
func (s *Server) waPayAskReply(ctx context.Context, c *chat, text, cmd string) error {
	p := *c.data.PayAsk
	answer, pressed := strings.CutPrefix(c.in.Reply, ansPrefix)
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
	if got.Category == "" {
		if next, more := payAskOf(got); more {
			return s.askPay(ctx, c, next)
		}
		got.Words = got.words()
	}
	return s.waUnderstood(ctx, c, got.Words)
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
// part (the engine's or the model's reading): what is there kept, the rest
// to ask. ok false when the words hold nothing of one yet.
func payAskFromAction(text string, values map[string]string) (payAsk, bool) {
	p := payAsk{Number: digitsOf(values["number"]), Bank: saved.BankNamed(values["bank"]), For: payForWords(values)}
	if p.Bank == "" {
		p.Bank = strings.TrimSpace(values["bank"])
	}
	if k, ok := parseKobo(strings.TrimSpace(values["amount"])); ok {
		p.AmountKobo = k
	}
	if p.Number == "" {
		p.Number = accountRun(understanding.SpokenNumbers(text))
	}
	if p.Number == "" {
		return payAsk{}, false
	}
	return payAskOf(p)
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

// savedAccountWith is the name of the saved account with this number, of
// o's, or "".
func (s *Server) savedAccountWith(ctx context.Context, o savedOwner, number string) (string, error) {
	name := ""
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		where, who := ownerWhere(o)
		rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND kind = $2 AND details->>'last4' = $3`, who, saved.KindBankAccount, saved.Last4(number))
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
				name = x.Name
				return nil
			}
		}
		return nil
	})
	return name, err
}

// voiceSaveOffer adds, to a payment said to an account number, the name to
// keep the account by (save_as): for one who may keep the business's saved
// things, the account not among them yet.
func (s *Server) voiceSaveOffer(ctx context.Context, p *Principal, x *payment) {
	if x.Voice == nil || x.Voice.Account == "" || x.AccountName == nil || *x.AccountName == "" || p.UserID == uuid.Nil || !p.Can(PermSavedManage) {
		return
	}
	o := savedOwner{tenant: p.TenantID, by: p.UserID}
	have, err := s.savedAccountWith(ctx, o, x.Voice.Account)
	if err == nil && have == "" {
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

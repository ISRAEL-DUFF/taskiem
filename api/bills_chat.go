package api

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Bills in words (docs/spec/bills-airtime.md §7): "pay light bill for
// @shop 10k", "buy 5k electricity for meter 45012345678", "renew DStv
// compact for @home", "pay GOtv for 7027123456". The number is a saved
// account's with the provider (a Smarto's part of that type, the one on the
// provider said) or typed; the purchase is prepared and answered with its
// card (the pay_ready card in the app's and the web's chat, the words and
// the link elsewhere); a missing piece (which company, which bouquet, how
// much) is asked. Airtime and data are airtime_chat.go's, the same way.

var (
	billLightWords = regexp.MustCompile(`(?i)\b(light\s+bill|electricity|nepa|power\s+bill|prepaid\s+meter|postpaid\s+meter|meter|disco)\b`)
	billTVWords    = regexp.MustCompile(`(?i)\b(dstv|gotv|startimes|showmax|cable\s+tv)\b`)
	billAt         = regexp.MustCompile(`@[a-zA-Z0-9][a-zA-Z0-9_-]{0,31}`)
	billLongDigits = regexp.MustCompile(`\+?\d[\d\s-]{7,18}\d`)
	billDiscos     = regexp.MustCompile(`(?i)\b(ikeja|eko|abuja|ibadan|enugu|kano|jos|kaduna|benin|yola|port\s+harcourt|aba)\b`)
	billTVName     = regexp.MustCompile(`(?i)\b(dstv|gotv|startimes|showmax)\b`)
	billProductAt  = regexp.MustCompile(`(?i)\b(?:dstv|gotv|startimes|showmax)\s+([a-z][a-z +]*?)\s*(?:\bfor\b|\bto\b|\bon\b|@|\d|[,;.]|$)`)
)

// billAsk is what the words ask to buy.
type billAsk struct {
	Category  string // electricity, tv
	To        string // @name, or the number
	Provider  string // "ikeja", "DStv"
	Product   string // "compact"
	MeterType string
	Kobo      int64
}

// readBillWords reads an electricity or TV purchase; ok false when the
// words are not one.
func readBillWords(text string) (billAsk, bool) {
	t := strings.TrimSpace(text)
	lead := strings.ToLower(strings.Fields(t + " x")[0])
	switch lead {
	case "pay", "buy", "renew", "recharge", "top", "topup", "subscribe", "load", "get":
	default:
		return billAsk{}, false
	}
	var a billAsk
	switch {
	case billTVWords.MatchString(t):
		a.Category = "tv"
		if m := billTVName.FindStringSubmatch(t); m != nil {
			a.Provider = m[1]
		}
		if m := billProductAt.FindStringSubmatch(t); m != nil {
			if p := strings.TrimSpace(m[1]); p != "" && p != "bill" && p != "subscription" && p != "sub" {
				a.Product = p
			}
		}
	case billLightWords.MatchString(t):
		a.Category = "electricity"
		if m := billDiscos.FindStringSubmatch(t); m != nil {
			a.Provider = strings.ToLower(m[1])
		}
	default:
		return billAsk{}, false
	}
	lower := strings.ToLower(t)
	switch {
	case strings.Contains(lower, "postpaid"):
		a.MeterType = "postpaid"
	case strings.Contains(lower, "prepaid"):
		a.MeterType = "prepaid"
	}
	number := ""
	if at := billAt.FindString(t); at != "" {
		a.To = at
	} else if d := billLongDigits.FindString(t); d != "" {
		number = d
		a.To = strings.TrimSpace(d)
	} else {
		return billAsk{}, false
	}
	if a.Category == "electricity" {
		rest := strings.Replace(t, number, " ", 1)
		for _, tok := range strings.Fields(rest) {
			if strings.HasPrefix(tok, "@") {
				continue
			}
			if k, ok := parseKobo(strings.Trim(tok, ".,;:")); ok && k > 0 {
				a.Kobo = k
				break
			}
		}
	}
	return a, true
}

// waBuyBillCommand answers an electricity or TV purchase in words; false
// when the words are not one.
func (s *Server) waBuyBillCommand(ctx context.Context, c *chat, text string) (bool, error) {
	a, ok := readBillWords(text)
	if !ok || c.p == nil || c.p.UserID == uuid.Nil || c.tenant.ID == uuid.Nil || !c.p.Can(PermMoneyPay) {
		return false, nil
	}
	in := billIn{Category: a.Category, Provider: a.Provider, ProductWords: a.Product, AmountKobo: a.Kobo, MeterType: a.MeterType, From: "chat", Where: "taskiem"}
	if strings.HasPrefix(a.To, "@") {
		name, err := saved.Name(a.To)
		if err != nil {
			return false, nil //nolint:nilerr // not a saved thing's name: not this
		}
		pick := chatSavedPick{Kind: "bill", Text: text, Name: name}
		got, err := s.savedFind(ctx, c, name)
		if err != nil {
			return true, err
		}
		if len(got) == 0 {
			return true, c.say(ctx, s, c.t("wa.saved.share_none", "name", name))
		}
		one, ok, err := s.savedPickOne(ctx, c, pick, got)
		if !ok || err != nil {
			return true, err
		}
		if a.Provider != "" {
			said := strings.ToLower(a.Provider)
			c.smartPrefer = func(p saved.Part) bool {
				v, _ := p.Details["provider"].(string)
				return strings.Contains(strings.ToLower(v), said) || strings.Contains(strings.ToLower(p.Label), said)
			}
		}
		smart := one.row
		if one, ok, err = s.smartFor(ctx, c, one, billNeed[a.Category], text, pick); !ok || err != nil {
			return true, err
		}
		str := func(k string) string { v, _ := one.row.Details[k].(string); return v }
		if one.row.Kind != saved.KindProviderAccount || str("type") != a.Category {
			return true, c.say(ctx, s, c.t("wa.smart.none_"+billNeed[a.Category], "name", name))
		}
		in.Customer, in.title = str("number"), "@"+name
		if in.Provider == "" {
			in.Provider = str("provider")
		}
		if smart.Kind == saved.KindSmart {
			if sm, err := s.billSmartLabel(ctx, c, one, smart.ID, name); err == nil {
				in.smart = sm
			}
		}
	} else {
		in.Customer = a.To
	}
	return true, s.sayBillPrepared(ctx, c, in)
}

// billSmartLabel is the Smarto part a purchase's number came from, as a
// payment's card shows it.
func (s *Server) billSmartLabel(ctx context.Context, c *chat, part savedFound, smart uuid.UUID, name string) (*paymentSmart, error) {
	o := savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
	if part.mine {
		o = savedOwner{person: c.p.UserID, by: c.p.UserID}
	}
	var out *paymentSmart
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		var err error
		out, err = smartLabelTx(ctx, tx, smart, name, part.row.ID)
		return err
	})
	return out, err
}

// sayBillPrepared prepares the purchase and answers with its card, or
// asks what is missing.
func (s *Server) sayBillPrepared(ctx context.Context, c *chat, in billIn) error {
	if rl, err := s.billRail(ctx, c.tenant.ID); err != nil || rl == nil {
		if err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.bill.not_yet"))
	}
	x, err := s.prepareBill(ctx, c.tenant.ID, c.p.UserID, in, c.p.Actor())
	var pr payRefused
	if errors.As(err, &pr) {
		return s.sayBillAsk(ctx, c, in, pr)
	}
	if err != nil {
		return err
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "payment.prepare", x.ID.String(),
			map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "kind": "bill", "biller": x.bankCode})
	}); err != nil {
		return err
	}
	if c.cards() {
		if ok, err := s.sayPayReady(ctx, c, x); ok || err != nil {
			return err
		}
	}
	if err := c.say(ctx, s, s.payPreparedWords(c, x)); err != nil {
		return err
	}
	return s.waOfferPayPin(ctx, c, x)
}

// sayBillAsk asks for what a purchase misses (which company, which plan or
// bouquet, how much) with the choices as taps, the rest kept (pay_ask.go);
// or says why it was not prepared.
func (s *Server) sayBillAsk(ctx context.Context, c *chat, in billIn, pr payRefused) error {
	var choices []VoiceChoice
	switch v := pr.options.(type) {
	case []biller:
		for _, b := range v {
			choices = append(choices, VoiceChoice{Label: b.short(), Value: b.short()})
		}
	case []billProduct:
		for _, p := range v {
			label := p.Name
			if p.AmountKobo > 0 {
				label += " " + invoicing.Naira(p.AmountKobo)
			}
			choices = append(choices, VoiceChoice{Label: label, Value: p.Name})
		}
	}
	words := billWordsPart(c.in.Text, in.smart)
	switch pr.code {
	case "which_biller", "which_product":
		biller := pr.code == "which_biller"
		var names []string
		// Said by voice: asked with a tap each, the words said with it.
		q := voiceQuestion{ask: "pick", text: pr.msg}
		for _, ch := range choices {
			names = append(names, ch.Label)
			q.choices = append(q.choices, VoiceChoice{Label: ch.Label, Value: billWordsWith(words, biller, ch.Value)})
		}
		text := c.t("wa.bill.which", "question", pr.msg, "choices", strings.Join(names, "; "))
		if voiceAsk(c, q) || len(choices) == 0 {
			return c.say(ctx, s, text)
		}
		p := payAsk{Need: payNeedChoice, Category: in.Category, Words: words, Biller: biller, Question: text, Choices: choices}
		if err := s.saveSession(ctx, c, stateCollecting, chatData{PayAsk: &p}, waPendingTTL); err != nil {
			return err
		}
		return s.sayTaps(ctx, c, text, choices)
	case "amount":
		if in.AmountKobo > 0 {
			break // too little or too much: said why
		}
		number, _ := billNumber(in.Customer)
		network := in.Provider
		if network == "" && in.Category == "airtime" {
			network = saved.Network(number)
		}
		return s.askPay(ctx, c, payAsk{Need: payNeedAmount, Category: in.Category, Words: words, Number: number, Network: network})
	}
	return c.say(ctx, s, c.t("wa.pay.not", "reason", pr.msg))
}

// billWordsPart are a purchase's words with which of a Smarto's numbers it
// is for said in them ("@adeyemi MTN"), so it is not asked twice.
func billWordsPart(words string, smart *paymentSmart) string {
	if smart == nil || smart.Label == "" || strings.Contains(strings.ToLower(words), strings.ToLower(smart.Label)) {
		return words
	}
	at := "@" + smart.Name
	if i := strings.Index(strings.ToLower(words), at); i >= 0 {
		return words[:i+len(at)] + " " + smart.Label + words[i+len(at):]
	}
	return words
}

// billWordsWith are a purchase's words with the choice asked for put in:
// a company said after them ("… for meter 4501… Ikeja Electric"); a plan
// before who it is for ("buy MTN data 1GB for 0803…"), as the words are
// read.
func billWordsWith(words string, biller bool, choice string) string {
	words = strings.TrimSpace(words)
	if biller {
		return words + " " + choice
	}
	if loc := billWhoAt.FindStringIndex(words); loc != nil && loc[0] > 0 {
		return strings.TrimSpace(words[:loc[0]]) + " " + choice + " " + strings.TrimSpace(words[loc[0]:])
	}
	return words + " " + choice
}

// billWhoAt is where who a purchase is for starts in its words.
var billWhoAt = regexp.MustCompile(`(?i)\s(?:for|to|on)\s`)

// billWho is who a purchase is for, as its words say it: the saved
// thing's name, or the number masked; with a Smarto's part's label.
func billWho(x payment) string {
	who := x.Payee
	if x.Smart != nil && x.Smart.Label != "" {
		who = "@" + x.Smart.Name + " · " + x.Smart.Label
	}
	return who
}

// billPreparedWords say a prepared purchase: what, for whom, the biller
// and the number masked, the name the biller found (as a bank's name is
// shown), a meter's address, a network guessed, the balance after, and
// where to confirm it.
func (s *Server) billPreparedWords(c *chat, x payment) string {
	lines := []string{c.t("wa.bill.prepared", "what", billWhat(x), "who", whatsapp.SafeText(billWho(x)), "biller", x.BankName, "number", x.Account)}
	if billWho(x) == x.Account {
		// A number typed: said once.
		lines[0] = c.t("wa.bill.prepared_to", "what", billWhat(x), "biller", x.BankName, "number", x.Account)
	}
	if x.AccountName != nil && *x.AccountName != "" {
		lines = append(lines, c.t("wa.bill.name", "name", whatsapp.SafeText(strings.ToUpper(*x.AccountName))))
	}
	if x.Bill != nil && x.Bill.Address != nil && *x.Bill.Address != "" {
		lines = append(lines, c.t("wa.bill.address", "address", whatsapp.SafeText(*x.Bill.Address)))
	}
	if x.Bill != nil && x.Bill.NetworkGuess != nil {
		lines = append(lines, c.t("wa.airtime.network_guess", "network", *x.Bill.NetworkGuess))
	}
	if x.Bill != nil && x.Bill.FeeOnTop {
		// Electricity and TV: the provider's fee comes on top.
		// Said only when known: no fee is spoken of until the provider
		// gives one (iswallet charges none today).
		if x.FeeQuoteKobo != nil && *x.FeeQuoteKobo > 0 {
			lines = append(lines, c.t("wa.bill.fee_of", "amount", invoicing.Naira(*x.FeeQuoteKobo)))
		}
	}
	if x.BalanceKobo != nil {
		after := *x.BalanceKobo - x.AmountKobo
		if x.FeeQuoteKobo != nil {
			after -= *x.FeeQuoteKobo
		}
		lines = append(lines, c.t("wa.pay.balance_after", "amount", invoicing.Naira(after)))
	}
	if x.Again {
		lines = append(lines, c.t("wa.bill.again"))
	}
	return strings.Join(append(lines, s.payConfirmLine(c, x)), "\n")
}

// billDiaryText is a purchase's diary line.
func billDiaryText(x payment) string {
	return fmt.Sprintf("Bought %s for %s · %s %s", billWhat(x), billWho(x), x.BankName, x.Account)
}

// billEndWords say how a purchase ended, with a prepaid meter's token
// when it is open (x.Bill.Token).
func billEndWords(l lang.Tag, x payment) string {
	what, who := billWhat(x), billWho(x)
	reason := ""
	if x.Reason != nil {
		reason = strings.TrimSpace(*x.Reason)
	}
	switch x.Status {
	case "paid":
		out := tr(l, "wa.bill.result.paid", "what", what, "who", who)
		if x.Bill != nil && x.Bill.Token != nil && *x.Bill.Token != "" {
			units := ""
			if u := strings.TrimSpace(deref(x.Bill.Units)); u != "" {
				units = " (" + u + ")"
			}
			out += " " + tr(l, "wa.bill.result.token", "token", *x.Bill.Token, "units", units)
		}
		return out
	case "rejected":
		return tr(l, "wa.bill.result.rejected", "what", what, "who", who)
	case "reversed":
		return tr(l, "wa.bill.result.reversed", "what", what, "who", who)
	}
	if reason == "" {
		reason = tr(l, "wa.pay.result.no_reason")
	}
	return tr(l, "wa.bill.result.failed", "what", what, "who", who, "reason", reason)
}

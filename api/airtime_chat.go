package api

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Airtime and data to a saved phone (docs/spec/saved-smart-objects.md §9,
// phase 3): "recharge N500 MTN airtime to @adeyemi", "buy 1GB data for
// @adeyemi", "send 1k airtime to 08031234567", or with the one recharged
// said first, "recharge @adeyemi N500 MTN airtime". The words are read and the
// number taken (a Smarto's phone, the one on the network said when he has
// two); the confirmation says the network and the number, a guess from the
// number's prefix never bought on alone. With a payments account that sells
// airtime (pay_bill; bills_buy.go) it is prepared as a purchase and answered
// with its card; until one is connected, the answer says what it would buy
// and that it cannot yet.

var (
	airtimeWords = regexp.MustCompile(`(?i)\b(airtime|recharge|credit|data|top\s*-?\s*up)\b`)
	airtimeAt    = regexp.MustCompile(`(?i)\b(?:to|for|on)\s+(@[a-z0-9][a-z0-9_-]{0,31})`)
	// A phone number, wherever it is said: a Nigerian number's shape (0 or
	// +234, then ten digits, spaced or not), so a figure said before it or
	// after it is never taken into it ("recharge airtime 500 08031234567",
	// "airtime for 08031234567 500").
	airtimePhone = regexp.MustCompile(`(?:^|[^\d+])((?:\+?234[\s-]?0?|0)[\s-]?[789][\s-]?[01](?:[\s-]?\d){8})\b`)
	// A number meant for a phone that is not a whole one: asked for again.
	airtimeRun = regexp.MustCompile(`(?i)(?:^|[^\d+])(\+?(?:234|0)(?:[\s-]?\d){6,16})\b|\b(?:to|for|on)\s+(\+?\d(?:\s?\d){7,16})\b`)
	// The one recharged said first, right after the verb ("recharge @ade
	// N500 MTN airtime"): who, then the rest. A number said first is found
	// as any other (airtimePhone).
	airtimeFirst = regexp.MustCompile(`(?is)^(recharge|top\s*-?\s*up|buy|send|load|get)\s+(@[a-z0-9][a-z0-9_-]{0,31})(?:['’]s)?(?:\s+(.*))?$`)
	// Airtime or data named by itself; "recharge" and "credit" may be of
	// other things ("recharge @shop light 5k").
	airtimeSaid = regexp.MustCompile(`(?i)\b(airtime|data)\b`)
	airtimeData = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s*(gb|mb)\b`)
	// A purpose said ("5k for data") is a payment's, not a recharge's.
	airtimeFor = regexp.MustCompile(`(?i)\bfor\b`)
	// A please before the verb is not a word of the command.
	airtimePlease = regexp.MustCompile(`(?i)^(?:(?:please|pls|abeg|kindly)[\s,]+)+`)
	// Light, as people call electricity.
	billLight  = regexp.MustCompile(`(?i)\blight\b`)
	airtimeNet = regexp.MustCompile(`(?i)\b(mtn|airtel|glo|9mobile|etisalat)\b`)
)

// airtimeAsk is what the words ask to buy.
type airtimeAsk struct {
	Data       bool
	Size       string // "1GB"
	AmountKobo int64
	Network    string // as said: "MTN"
	To         string // @name or a phone
}

// readAirtime reads a recharge; ok false when the words are not one.
func readAirtime(text string) (airtimeAsk, bool) {
	t := airtimePlease.ReplaceAllString(strings.TrimSpace(text), "")
	lead := strings.ToLower(strings.Fields(t + " x")[0])
	switch lead {
	case "recharge", "buy", "send", "top", "topup", "load", "get":
	default:
		return airtimeAsk{}, false
	}
	if !airtimeWords.MatchString(t) {
		return airtimeAsk{}, false
	}
	if (billLightWords.MatchString(t) || billLight.MatchString(t) || billTVWords.MatchString(t)) && !airtimeSaid.MatchString(t) {
		// "recharge 5k light for @shop": a light bill, never airtime.
		return airtimeAsk{}, false
	}
	if a, ok := readAirtimeFirst(t); ok {
		return a, true
	}
	var a airtimeAsk
	var before, after string
	if m := airtimeAt.FindStringSubmatchIndex(t); m != nil {
		a.To, before = t[m[2]:m[3]], t[:m[0]]
	} else {
		m := airtimePhone.FindStringSubmatchIndex(t)
		if m == nil {
			m = airtimeRun.FindStringSubmatchIndex(t)
		}
		if m == nil {
			return airtimeAsk{}, false
		}
		if m[2] < 0 {
			m[2], m[3] = m[4], m[5]
		}
		a.To, before, after = strings.TrimSpace(t[m[2]:m[3]]), t[:m[2]], t[m[3]:]
	}
	a.Network = airtimeNetwork(t)
	a.read(before + " , " + after)
	return a, true
}

// read takes how much airtime, or how big a data plan, from the words
// that say it.
func (a *airtimeAsk) read(rest string) {
	if d := airtimeData.FindStringSubmatch(rest); d != nil {
		a.Data, a.Size = true, d[1]+strings.ToUpper(d[2])
	} else if strings.Contains(strings.ToLower(rest), "data") {
		a.Data = true
	}
	if !a.Data {
		// The first word that is an amount ("N500", "₦1,000", "1k", "500").
		for _, tok := range strings.Fields(wholeFigures(rest)) {
			if k, ok := parseKobo(strings.Trim(tok, ".,;:")); ok && k > 0 {
				a.AmountKobo = k
				break
			}
		}
	}
}

// readAirtimeFirst reads a recharge whose person comes right after the
// verb: "recharge @ade N500 MTN airtime", "top up @ade 1k", "send @ade 500
// airtime". Words that say someone else, or a purpose ("send @ade 5k for
// data": a payment), are not one.
func readAirtimeFirst(t string) (airtimeAsk, bool) {
	m := airtimeFirst.FindStringSubmatch(t)
	if m == nil || strings.Contains(m[3], "@") || airtimePhone.MatchString(m[3]) || airtimeRun.MatchString(m[3]) || airtimeFor.MatchString(m[3]) {
		return airtimeAsk{}, false
	}
	a := airtimeAsk{To: m[2], Network: airtimeNetwork(m[3])}
	a.read(m[3])
	switch strings.ToLower(m[1]) {
	case "buy", "send", "load", "get":
		// Verbs of many things: airtime or data by name, and how much.
		if !airtimeSaid.MatchString(m[3]) || a.AmountKobo == 0 && a.Size == "" {
			return airtimeAsk{}, false
		}
	}
	return a, true
}

// airtimeNetwork is the network the words say, as shown; "" when none.
func airtimeNetwork(t string) string {
	n := airtimeNet.FindStringSubmatch(t)
	if n == nil {
		return ""
	}
	return map[string]string{"mtn": "MTN", "airtel": "Airtel", "glo": "Glo", "9mobile": "9mobile", "etisalat": "9mobile"}[strings.ToLower(n[1])]
}

// waAirtimeCommand answers a recharge in words; false when they are not one.
func (s *Server) waAirtimeCommand(ctx context.Context, c *chat, text string) (bool, error) {
	a, ok := readAirtime(text)
	if !ok || c.p == nil || c.p.UserID == uuid.Nil || c.tenant.ID == uuid.Nil {
		return false, nil
	}
	if !c.p.Can(PermMoneyPay) {
		return false, nil
	}
	// The number: a phone typed, or a saved thing's (a Smarto's phone, the
	// one on the network said).
	who, phone := a.To, ""
	var smart *paymentSmart
	if strings.HasPrefix(a.To, "@") {
		name, err := saved.Name(a.To)
		if err != nil {
			return false, nil //nolint:nilerr // not a saved thing's name: not this
		}
		got, err := s.savedFind(ctx, c, name)
		if err != nil {
			return true, err
		}
		if len(got) == 0 {
			return true, c.say(ctx, s, c.t("wa.saved.share_none", "name", name))
		}
		one, ok, err := s.savedPickOne(ctx, c, chatSavedPick{Kind: "airtime", Text: text, Name: name}, got)
		if !ok || err != nil {
			return true, err
		}
		if a.Network != "" {
			net := a.Network
			c.smartPrefer = func(p saved.Part) bool { return strings.EqualFold(p.Label, net) || partNetwork(p) == net }
		}
		whole := one.row
		if one, ok, err = s.smartFor(ctx, c, one, saved.NeedPhone, text, chatSavedPick{Kind: "airtime", Text: text, Name: name}); !ok || err != nil {
			return true, err
		}
		if whole.Kind == saved.KindSmart {
			if sm, err := s.billSmartLabel(ctx, c, one, whole.ID, name); err == nil {
				smart = sm
			}
		}
		str := func(k string) string { v, _ := one.row.Details[k].(string); return v }
		phone = str("phone")
		if one.row.Kind == saved.KindProviderAccount {
			phone = str("number")
		}
		if phone == "" {
			return true, c.say(ctx, s, c.t("wa.smart.none_phone", "name", name))
		}
		who = "@" + name
	} else {
		phone = a.To
	}
	rails, err := s.airtimeRails(ctx, c.tenant.ID)
	if err != nil {
		return true, err
	}
	if rails {
		// Bought as a purchase (bills_buy.go): its card, or what is missing
		// asked (how much, which plan).
		cat := "airtime"
		if a.Data {
			cat = "data"
		}
		in := billIn{Category: cat, Provider: a.Network, ProductWords: a.Size, AmountKobo: a.AmountKobo, Customer: phone, From: "chat", Where: "taskiem", smart: smart}
		if strings.HasPrefix(who, "@") {
			in.title = who
		}
		return true, s.sayBillPrepared(ctx, c, in)
	}
	network := saved.Network(phone)
	shown := network
	if a.Network != "" {
		shown = a.Network
	}
	what := c.t("wa.airtime.airtime", "amount", nairaOr(a.AmountKobo))
	if a.Data {
		what = c.t("wa.airtime.data", "size", a.Size)
	}
	lines := []string{c.t("wa.airtime.would", "what", what, "who", whatsapp.SafeText(who), "network", shown, "number", saved.MaskValue(phone))}
	if a.Network != "" && network != "" && network != a.Network {
		lines = append(lines, c.t("wa.airtime.network_guess", "network", network))
	}
	// No payments account that sells airtime: said what it would buy, and
	// that it cannot yet.
	lines = append(lines, c.t("wa.airtime.not_yet"))
	return true, s.sayNoRail(ctx, c, strings.Join(lines, "\n"))
}

// partNetwork is a phone part's network by its number's prefix.
func partNetwork(p saved.Part) string {
	for _, k := range []string{"phone", "number"} {
		if v, _ := p.Details[k].(string); v != "" {
			return saved.Network(v)
		}
	}
	return ""
}

// airtimeRails says whether a provider the business connected sells
// airtime: buy_airtime, as phase 3a asked it, is pay_bill for the airtime
// and data billers (docs/spec/bills-airtime.md §5).
func (s *Server) airtimeRails(ctx context.Context, tenant uuid.UUID) (bool, error) {
	rl, err := s.billRail(ctx, tenant)
	return rl != nil, err
}

// nairaOr is an amount in naira, or "" when none was said.
func nairaOr(kobo int64) string {
	if kobo <= 0 {
		return ""
	}
	return invoicing.Naira(kobo)
}

// smartPart is a Smarto's part as a request's preference reads it.
type smartPart = saved.Part

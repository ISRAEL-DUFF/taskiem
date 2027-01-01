package api

// What a payment said by voice is never made of (docs/spec/voice.md §38):
// one already sent ("I don send 5k give Bayo"), one not wanted, an amount
// in another country's money, a day still to come, two payments heard as
// one, or a role that may not pay. Each is told in words, and nothing is
// made ready.

import (
	"context"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/understanding"
)

var (
	// payDone is someone of the business saying they sent money already: a
	// done form ("sent", "gave"), or a plain one after "don", "have" or
	// "already". What they sent it as follows.
	payDone = regexp.MustCompile(`(?i)^\W*(?:(?:please|abeg|oga|and|so|then|ok|okay|yes|no)[\s,.]+)*(?:(?:i|we)(?:['’]ve)?\s+)?` +
		`(?:(?:(?:have|has|had|don|done|just|also|already|even|finally)\s+)+(?:sent|send|gave|give|given|transferred|transfer|wired|wire|remitted|remit|dashed|dash)|(?:sent|gave|transferred|wired|remitted|dashed))\s+(.+)$`)
	// payDoneTo is "5k to Bayo", "5k give Bayo"; payDoneWho, "Bayo 5k".
	payDoneTo  = regexp.MustCompile(`(?i)^(₦?\d[\d,.]*\s?k?)(?:\s+naira)?(?:\s+already)?\s+(?:to|give|for)\s+(@?\p{L}[\p{L}'’-]*(?:\s+\p{L}[\p{L}'’-]*){0,2}?)((?:\s+for\s+.+?)?)(?:\s+(?:already|just\s+now|now|today|by\s+transfer))*\W*$`)
	payDoneWho = regexp.MustCompile(`(?i)^(@?\p{L}[\p{L}'’-]*(?:\s+\p{L}[\p{L}'’-]*){0,2}?)\s+(₦?\d[\d,.]*\s?k?)(?:\s+naira)?((?:\s+for\s+.+?)?)(?:\s+(?:already|just\s+now|now|today|by\s+transfer))*\W*$`)
	// payUnwanted is money the person says not to send.
	payUnwanted = regexp.MustCompile(`(?i)\b(?:don['’]?t|do\s+not|never|not|no)\s+(?:(?:want|wan|wish|need|go|fit|gonna|going)\s+)?(?:to\s+)?(?:send|pay|transfer|give|buy|recharge|wire)\b|\b(?:cannot|can['’]?t|won['’]?t|will\s+not|didn['’]?t|did\s+not|haven['’]?t|have\s+not|never)\s+(?:send|sent|pay|paid|transfer|transferred|give|given|buy|bought)\b`)
	// payForeign is an amount in another country's money.
	payForeign = regexp.MustCompile(`(?i)[$£€]\s*\d|\d[\d,.]*\s?k?\s*(?:(?:u\.?s\.?|american|british)\s+)?(?:dollars?|usd|euros?|eur|gbp|pounds?|cedis?|rands?|cfa)\b`)
	payWeight  = regexp.MustCompile(`(?i)\bpounds?\s+of\b`)
	// payDay is a day or a time still to come. A weekday only after a word
	// that makes it one: Sunday and Friday are people's names too.
	payDay = regexp.MustCompile(`(?i)\b(?:tomorrow|(?:the\s+)?day\s+after|next\s+(?:day|week|month|year|time|tomorrow|(?:mon|tues|wednes|thurs|fri|satur|sun)day)|(?:on|by|this|before|till|until|come|every)\s+(?:mon|tues|wednes|thurs|fri|satur|sun)day|` +
		`later(?:\s+(?:today|on|tonight))?|tonight|(?:at|by)?\s*month\s*[- ]?end|end\s+of\s+(?:the\s+)?(?:month|week)|in\s+(?:a|an|one|two|three|\d+)\s+(?:hours?|days?|weeks?|months?)|on\s+the\s+\d{1,2}(?:st|nd|rd|th)?|this\s+(?:afternoon|evening|night)|(?:at|by)\s+\d{1,2}(?::\d\d)?\s*(?:am|pm|o['’]?\s*clock)|(?:when|once|after|if)\s+(?:he|she|it|they|the|my|i|we)\b.*)`)
	// payDayOf is a day that says what the payment is for ("for Friday
	// delivery", "for tomorrow's rice").
	payDayOf = regexp.MustCompile(`(?i)\bfor\s+(?:the\s+)?(?:tomorrow|tonight|next\s+(?:week|month)|this\s+month|(?:mon|tues|wednes|thurs|fri|satur|sun)day)(?:['’]s)?\s+\p{L}+`)
	// payNoAmount is someone to pay with no amount said ("pay Bayo").
	payNoAmount = regexp.MustCompile(`(?i)^\W*(?:(?:please|pls|abeg|kindly|i|we|want|wan|need|to|help|me)\s+)*(?:pay|send\s+(?:some\s+)?money\s+(?:to|give)|transfer\s+(?:to|give))\s+(@?\p{L}[\p{L}'’-]*(?:\s+\p{L}[\p{L}'’-]*){0,2})\W*$`)
	// payOut is a verb of money sent; payBuy, of something bought.
	payOut = regexp.MustCompile(`(?i)\b(?:send|pay|transfer|give|wire|remit)\s+(?:₦?\d|\S+\s+₦?\d|@)`)
	payBuy = regexp.MustCompile(`(?i)\b(?:buy|recharge|load|top\s*-?\s*up|subscribe|renew)\b`)
	// payBuyThing is what is bought, whatever the verb; paySum, a sum said
	// (never a phone or account number); payTwice, two sums to two people.
	payBuyThing = regexp.MustCompile(`(?i)\b(?:airtime|data|light|nepa|electricity|power|dstv|gotv|startimes|showmax)\b`)
	paySum      = regexp.MustCompile(`(?i)(?:^|[\s₦])(\d[\d,]*(?:\.\d+)?)\s?(k\b|gb\b|mb\b|months?\b)?`)
	payTwice    = regexp.MustCompile(`(?i)\d\s?k?\s+(?:naira\s+)?(?:to|give)\s+@?\p{L}.*?(?:,|\band\b)\s*₦?\d[\d,.]*\s?k?\s+(?:naira\s+)?(?:to|give)\s+@?\p{L}|^\W*(?:(?:please|pls|abeg|kindly)\s+)?(?:pay|send|give|transfer)\s+@?\p{L}[\p{L}'’-]*(?:\s+\p{L}[\p{L}'’-]*)?\s+₦?\d[\d,.]*\s?k?(?:\s+naira)?\s*(?:,|\band\b)\s*(?:(?:and|pay|send|give|transfer)\s+)*@?\p{L}[\p{L}'’-]*(?:\s+\p{L}[\p{L}'’-]*)?\s+₦?\d[\d,.]*\s?k?(?:\s+naira)?\W*$`)
	payPhone    = regexp.MustCompile(`(?:\+?234|0)[789][01]\d{8}\b`)
	payLeadIn   = regexp.MustCompile(`(?i)^\W*(?:(?:please|pls|abeg|kindly|and|then|also|i|we|want|wan|need|to|would|like|help|me|can|could|you|oga)[\s,]+)*(?:send|pay|transfer|give|wire|remit|buy|recharge|load|top\s*-?\s*up)\b`)
)

// voiceSentAlready reads money said to be sent already as money paid ("I
// paid Bayo 5k"), the words that are recorded, never a payment. told: it
// is one, and who or how much cannot be made out.
func voiceSentAlready(words string) (paid string, sent bool) {
	m := payDone.FindStringSubmatch(words)
	if m == nil || voiceIsQuestion(words) || !strings.ContainsAny(m[1], "0123456789") || payNotMoney.MatchString(words) {
		return "", false
	}
	rest := m[1]
	if x := payDoneTo.FindStringSubmatch(rest); x != nil {
		return "I paid " + x[2] + " " + strings.TrimSpace(x[1]) + x[3], true
	}
	if x := payDoneWho.FindStringSubmatch(rest); x != nil {
		return "I paid " + x[1] + " " + strings.TrimSpace(x[2]) + x[3], true
	}
	return "", payOutKind(words)
}

// payNotMoney are things sent that are no money.
var payNotMoney = regexp.MustCompile(`(?i)\b(?:invoice|receipt|reminder|message|statement|order|rider|bags?|cartons?|pieces?|packs?|plates?|crates?|bottles?|litres?|kg|[a-z]{2}-[a-z0-9]{6})\b`)

// payOutKind reports whether words that say something was sent are read as
// a payment to make all the same.
func payOutKind(words string) bool {
	if _, ok := readPayWords(words); ok {
		return true
	}
	return len(engineSaid(understanding.Read(words, understanding.Options{}), payActions())) > 0
}

// payActions are the chat's own payments to someone.
func payActions() []chatAction {
	var out []chatAction
	for _, id := range []string{"pay.person", "pay.account"} {
		if a, ok := chatActionByID(id); ok {
			out = append(out, a)
		}
	}
	return out
}

// voiceAsksToPay reports whether the words ask for money to be sent, or
// airtime, light or TV bought, whoever says them.
func voiceAsksToPay(words string) bool {
	t := strings.TrimSpace(words)
	if voiceIsQuestion(t) || !payLeadIn.MatchString(t) || payNotMoney.MatchString(t) {
		return false
	}
	if _, ok := readAirtime(t); ok {
		return true
	}
	if _, ok := readBillWords(t); ok || mineSaid(t) != "" {
		return true
	}
	return payOutKind(t)
}

// voiceTwoPayments reports whether each of two pieces of what was said is a
// payment or a purchase of its own: a transfer beside a purchase, or two
// purchases that each say what and for which number.
func voiceTwoPayments(cur, nxt string) bool {
	kind := func(t string) (string, bool) {
		t = strings.Trim(voiceToRead(t), " .,;")
		if a, ok := readAirtime(t); ok {
			return "buy", a.To != "" && (a.AmountKobo > 0 || a.Size != "")
		}
		if _, ok := readBillWords(t); ok {
			return "buy", true
		}
		if w := mineSaid(t); w == "airtime" || w == "light" || w == "tv" {
			return "buy", false
		}
		if payOut.MatchString(t) && payLeadIn.MatchString(t) && !payNotMoney.MatchString(t) && payOutKind(t) {
			return "send", true
		}
		return "", false
	}
	a, wholeA := kind(cur)
	b, wholeB := kind(nxt)
	return a != "" && b != "" && (a != b || wholeA && wholeB)
}

// payMixed reports whether two payments stand in one piece of what was
// said, as one payment they are not: a transfer and a purchase, sums to
// two people, or a purchase for two numbers.
func payMixed(words string) bool {
	if payTwice.MatchString(words) {
		return true
	}
	buy, out := payBuy.FindStringIndex(words), payOut.FindStringIndex(words)
	if buy != nil && out != nil {
		if at := max(buy[0], out[0]); at > 0 && voiceTwoPayments(words[:at], words[at:]) {
			return true
		}
	}
	if !payBuyThing.MatchString(words) && buy == nil {
		return false
	}
	phones := map[string]bool{}
	for _, p := range payPhone.FindAllString(words, -1) {
		phones[p[len(p)-10:]] = true
	}
	return len(phones) > 1 || out != nil && paySums(words) > 1
}

// paySums is how many sums of money are said.
func paySums(words string) int {
	n := 0
	for _, m := range paySum.FindAllStringSubmatch(words, -1) {
		d := strings.ReplaceAll(m[1], ",", "")
		unit := strings.ToLower(m[2])
		if unit == "k" || unit == "" && len(d) >= 3 && len(d) < 9 {
			n++
		}
	}
	return n
}

// payStops is why a payment said or typed is not made ready, as the
// message that says so; "" when nothing in its words is against it.
func payStops(words string) string {
	switch {
	case payForeign.MatchString(payWeight.ReplaceAllString(words, " ")):
		return "wa.pay.stop.naira"
	case payDay.MatchString(payDayOf.ReplaceAllString(words, " ")):
		return "wa.pay.stop.later"
	case payMixed(words):
		return "wa.pay.stop.two"
	}
	return ""
}

// voicePayStops is why a payment said is not made ready, as what the
// command comes to; false when there is nothing against it. heard is the
// words as heard, their signs of money kept; kind is what they were read
// as.
func (s *Server) voicePayStops(ctx context.Context, j voiceJob, ch chatChannel, addr, heard, kind, action string, end voiceEnd) (voiceEnd, bool) {
	if j.forwarded || voiceNoteLead.MatchString(j.words) || strings.HasPrefix(action, "school.") {
		return end, false
	}
	if pays := kind == "pay" && (action == "pay.person" || action == "pay.account" || action == "bills.buy"); !pays && !voiceAsksToPay(j.words) {
		return end, false
	}
	c, ok := s.voiceChatOf(ctx, j, ch, addr, j.words)
	if !ok {
		return end, false
	}
	if payUnwanted.MatchString(j.words) {
		end.action = ""
		end = s.voiceKeep(ctx, j, end, true)
		end.line += " · " + c.t("wa.pay.stop.none")
		return end, true
	}
	end.state, end.action = "answered", ""
	if !c.p.Can(PermMoneyPay) {
		end.line = c.t("wa.pay.stop.role", "owner", s.ownerFirstName(ctx, c))
		return end, true
	}
	id := payStops(j.words)
	if id == "" && voiceOtherMoney(heard) {
		id = "wa.pay.stop.naira"
	}
	if id == "" {
		return end, false
	}
	end.line = c.t(id)
	return end, true
}

// voicePayFixWords is what to do about a payment said wrong ("no, 2,400"):
// its amount is never changed by what follows it.
func voicePayFixWords(state string) string {
	if state == "ready_to_pay" {
		return "I can't change a payment by voice. It was not sent: say it again with the right amount, like “send 2,400 to Bayo”, then open the first one and cancel it."
	}
	return "I can't change a payment by voice. Open it to see where it stands."
}

// waPayStops tells a person who typed a payment that is never made ready
// why it was not; false when the words are none, and pass on.
func (s *Server) waPayStops(ctx context.Context, c *chat, text string) (bool, error) {
	if c.said || c.p == nil || !c.p.Can(PermMoneyPay) {
		return false, nil
	}
	if _, sent := voiceSentAlready(text); sent && payOutKind(text) {
		return true, c.say(ctx, s, c.t("wa.pay.stop.sent"))
	}
	if !voiceAsksToPay(text) || payUnwanted.MatchString(text) {
		return false, nil
	}
	if id := payStops(text); id != "" {
		return true, c.say(ctx, s, c.t(id))
	}
	return false, nil
}

// ownerFirstName is who to ask, as staff call them.
func (s *Server) ownerFirstName(ctx context.Context, c *chat) string {
	owner := "the owner"
	_ = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var n string
		if err := tx.QueryRow(ctx, `SELECT u.name FROM memberships m JOIN users u ON u.id = m.user_id
			WHERE m.tenant_id = $1 AND m.role = 'owner' AND u.name <> '' ORDER BY m.created_at LIMIT 1`, c.tenant.ID).Scan(&n); err == nil {
			if f := strings.Fields(n); len(f) > 0 {
				owner = f[0]
			}
		}
		return nil
	})
	return owner
}

package api

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/spend"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Cash and expenses from chat (spec 7.4, T6): "spent 12,000 on diesel at
// Total", "paid 15,000 diesel", "expense 5000 fuel", "cash in 20,000
// till", "cash out 3,000 float". An expense is labelled by what it was
// for, in the business's own words (what a business buys §5.4, §6):
// "paid 15,000 diesel" is labelled Diesel, the label found (without
// case) or made when it is recorded. Members with invoice.manage only, as for the API's
// POST /v1/money/entries. The entry is shown and recorded on Yes, once:
// its key is the confirmation's nonce, so a Yes delivered twice records
// one entry. Money moves through "cash" (the log's default channel).
// The other languages' words ("mo ná 12,000 fún epo") are draft lists in
// engine/lang intents/<tag>.json; English's work in every language.

// chatMoney is cash or an expense waiting for Yes, or what money in was
// (kind explain, chat_money_in.go).
type chatMoney struct {
	Kind        string `json:"kind"`      // cash, expense or explain
	Direction   string `json:"direction"` // in or out
	AmountKobo  int64  `json:"amount_kobo"`
	Description string `json:"description"`
	Vendor      string `json:"vendor,omitempty"`
	// Label is an expense's label: what it was for, with a capital
	// (spend.NameFrom), or the business's own spelling of a label it has.
	Label string `json:"label,omitempty"`
	// Reason is what cash in was when its words say (a loan, the owner's
	// money; docs/spec/money-in-not-for-an-invoice.md §3.5), or what a
	// reply to a money-in message said; Words are Other's, Note what
	// followed the reason's words ("from Ade").
	Reason string `json:"reason,omitempty"`
	Words  string `json:"words,omitempty"`
	Note   string `json:"note,omitempty"`
	// Entry is the money in a reply or Other… is about (kind explain);
	// AskWords that Other's words are asked for; When when it came, as
	// shown.
	Entry    *uuid.UUID `json:"entry,omitempty"`
	AskWords bool       `json:"ask_words,omitempty"`
	When     string     `json:"when,omitempty"`
	// Day is the day an expense or cash typed was said to be of
	// ("yesterday"): kept under it. Zero for today.
	Day time.Time `json:"day,omitzero"`
	// inCash: said to be paid in cash.
	inCash bool
}

// parseKobo reads an amount as chat writes it: "12,000", "₦12,000.50",
// "N2500", "12k".
func parseKobo(tok string) (int64, bool) {
	m := invoiceAmount.FindStringSubmatch(tok)
	if m == nil {
		return 0, false
	}
	var kobo int64
	for _, d := range strings.ReplaceAll(m[1], ",", "") {
		kobo = kobo*10 + int64(d-'0')
		if kobo > invoicing.MaxTotalKobo {
			return 0, false
		}
	}
	kobo *= 100
	if m[2] != "" {
		frac := m[2]
		if len(frac) == 1 {
			frac += "0"
		}
		kobo += int64(frac[0]-'0')*10 + int64(frac[1]-'0')
	}
	if m[3] != "" {
		kobo *= 1000
	}
	if kobo < 100 || kobo > invoicing.MaxTotalKobo {
		return 0, false
	}
	return kobo, true
}

// parseMoneyCommand reads "spent|paid <amount> [on|for] <what> [at <vendor>]",
// "expense <amount> [on|for] <what> [at <vendor>]" and "cash in|out
// <amount> [<what>]". command is false for text that is none of them;
// ok is false for one of them that cannot be read.
//
// "bought|I bought|we bought|buy <what> [for] <amount>" (or the amount
// first) is an expense too, labelled as paid's is: "I bought snacks for
// 8,000" is ₦8,000 labelled Snacks; "we bought from Dangote 425,000" is
// asked about Dangote's open order (waMoneyOwed). Only an amount makes
// one a command; a quantity in a unit ("bought 10 bags of rice at 1,500")
// is stock counted in (stock.ParseCountIn), never an expense.
//
// Cash in may say what it was (cashInReason), in English's words and
// those of the languages given (the person's).
func parseMoneyCommand(text string, tags ...lang.Tag) (m chatMoney, command, ok bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return m, false, false
	}
	if rest, bought := boughtWords(fields); bought {
		m.Kind, m.Direction = "expense", "out"
		return parseBoughtArgs(m, rest, nil)
	}
	var rest []string
	switch w := strings.ToLower(fields[0]); {
	case w == "spent" || w == "paid" || w == "expense":
		m.Kind, m.Direction, rest = "expense", "out", fields[1:]
	case w == "cash" && len(fields) > 1 && (strings.EqualFold(fields[1], "in") || strings.EqualFold(fields[1], "out")):
		m.Kind, m.Direction, rest = "cash", strings.ToLower(fields[1]), fields[2:]
	default:
		return m, false, false
	}
	if len(rest) == 0 {
		return m, true, false
	}
	m, isAmount, ok := parseMoneyArgs(m, rest, nil)
	if isAmount && ok && m.Kind == "cash" && m.Direction == "in" {
		m = cashInReason(m, rest[1:], nil, append(slices.DeleteFunc(slices.Clone(tags), func(t lang.Tag) bool { return t == lang.EN }), lang.EN))
	}
	if !isAmount {
		// "expense report every Friday" is not an expense.
		// Nor is "paid Ada's invoice": "paid" is an expense only with
		// an amount.
		return m, m.Kind != "expense" || strings.ToLower(fields[0]) == "spent", false
	}
	return m, true, ok
}

// parseMoneyWords reads an expense or cash from another language's
// command words (engine/lang intents/<tag>.json): "mo ná 12,000 fún epo".
// Only an amount right after the words makes it a command, so ordinary
// chat that starts with them ("I spend the whole day…") is left alone.
func parseMoneyWords(mm lang.Match) (m chatMoney, command, ok bool) {
	switch mm.Intent {
	case lang.IntentExpense:
		// Spent and bought alike ("i buy snacks for 8,000"): the amount
		// first or last, and a quantity in a unit is not spending.
		m.Kind, m.Direction = "expense", "out"
		return parseBoughtArgs(m, strings.Fields(mm.Arg), lang.ForWords(mm.Language))
	case lang.IntentCashIn:
		m.Kind, m.Direction = "cash", "in"
	case lang.IntentCashOut:
		m.Kind, m.Direction = "cash", "out"
	default:
		return m, false, false
	}
	fields, forWords := strings.Fields(mm.Arg), lang.ForWords(mm.Language)
	m, command, ok = parseMoneyArgs(m, fields, forWords)
	if command && ok && m.Direction == "in" {
		m = cashInReason(m, fields[1:], forWords, []lang.Tag{mm.Language, lang.EN})
	}
	return m, command, ok
}

// cashInReason reads what cash in was from the words after its amount
// (docs/spec/money-in-not-for-an-invoice.md §3.5): a reason when they
// start with its words ("loan from Ade" is a loan, its note "from Ade";
// "my money", "sale", "from our account", "sent by mistake"), else Other
// in the words after "for" ("for POS settlement"). Without such words
// cash in is as it always was.
func cashInReason(m chatMoney, words, forWords []string, tags []lang.Tag) chatMoney {
	hadFor := len(words) > 0 && (strings.EqualFold(words[0], "for") || isForWord(words[0], forWords))
	if hadFor {
		words = words[1:]
	}
	if len(words) == 0 {
		return m
	}
	x, ask, ok := moneyInAnswer(strings.Join(words, " "), tags)
	switch {
	case ok && !ask:
		m.Reason, m.Words, m.Note = x.Reason, x.Words, x.Note
	case hadFor:
		words := strings.Join(words, " ")
		if r := []rune(words); len(r) > matching.MaxWords {
			words = strings.TrimSpace(string(r[:matching.MaxWords]))
		}
		m.Reason, m.Words = matching.ReasonOther, words
	}
	return m
}

// parseMoneyArgs reads "<amount> [on|for] <what> [at <vendor>]" into m;
// isAmount is false when it does not start with an amount. forWords are
// another language's words for "for", folded.
func parseMoneyArgs(m chatMoney, rest, forWords []string) (_ chatMoney, isAmount, ok bool) {
	if len(rest) == 0 {
		return m, false, false
	}
	kobo, isAmount := parseKobo(rest[0])
	if !isAmount {
		return m, false, false
	}
	m.AmountKobo, rest = kobo, rest[1:]
	if len(rest) > 1 && strings.EqualFold(rest[0], "naira") {
		rest = rest[1:] // "5,000 naira on fuel"
	}
	if len(rest) > 0 && (strings.EqualFold(rest[0], "on") || isForWord(rest[0], forWords)) {
		rest = rest[1:]
	}
	for i := len(rest) - 1; i > 0; i-- {
		if strings.EqualFold(rest[i], "at") && i+1 < len(rest) {
			m.Vendor = strings.Join(rest[i+1:], " ")
			rest = rest[:i]
			break
		}
	}
	m.Description = strings.TrimSpace(strings.Join(rest, " "))
	m, ok = finishMoney(m)
	return m, true, ok
}

// finishMoney labels an expense read and checks what it says; false when
// it cannot be recorded.
func finishMoney(m chatMoney) (chatMoney, bool) {
	if m.Kind == "expense" {
		if m.Description == "" {
			return m, false
		}
		if d := expenseHow.ReplaceAllString(m.Description, "$1"); !strings.EqualFold(d, "petty") && d != m.Description {
			m.inCash = strings.HasSuffix(strings.ToLower(m.Description), "cash")
			m.Description = d
		}
		// When in the day it was is not what it was on ("fuel this morning").
		if d := strings.TrimSpace(voiceInTheDay.ReplaceAllString(m.Description, "$1$2")); d != "" {
			m.Description = d
		}
		m.Label = labelFrom(m.Description)
	} else if m.Description == "" {
		m.Description = "Cash " + m.Direction
	}
	if len(m.Description) > 200 || len(m.Vendor) > 120 {
		return m, false
	}
	return m, true
}

// expenseHow is how an expense was paid, said after what it was for
// ("fuel cash"): not part of what it was for. "Petty cash" is.
var expenseHow = regexp.MustCompile(`(?i)^(.*?[^\s,])[\s,]+(?:(?:in|by|with|via|through|on)\s+(?:cash|transfer|pos|card)|cash|transfer|pos)$`)

// labelFrom is the label what an expense was for reads as: its words
// with a capital, less a leading "a", "an", "the", "some" or "worth of"
// ("a birthday gift for Ada" is labelled Birthday gift for Ada; "15,000
// worth of fuel", Fuel).
func labelFrom(what string) string {
	f := strings.Fields(what)
	if len(f) > 2 && strings.EqualFold(f[0], "worth") && strings.EqualFold(f[1], "of") {
		f = f[2:]
	}
	if len(f) > 1 && slices.Contains([]string{"a", "an", "the", "some"}, strings.ToLower(f[0])) {
		f = f[1:]
	}
	return spend.NameFrom(strings.Join(f, " "))
}

// boughtWords is what follows "bought", "I bought", "we bought" or "buy";
// false when the words start with none of them.
func boughtWords(fields []string) ([]string, bool) {
	switch w := strings.ToLower(fields[0]); {
	case w == "bought" || w == "buy":
		return fields[1:], true
	case (w == "i" || w == "we") && len(fields) > 1 && strings.EqualFold(fields[1], "bought"):
		return fields[2:], true
	}
	return nil, false
}

// parseBoughtArgs reads what was bought and for how much: the amount
// first, as parseMoneyArgs reads it ("8,000 snacks"), or last ("snacks for
// 8,000", "a birthday gift for Ada 15,000", "rice at Shoprite 5,000", "from
// Dangote 425,000"); who it was bought from ("from Dangote") is the
// vendor. command is false with no amount at either end, and for a
// quantity in a unit ("10 bags of rice at 1,500"), which is stock counted
// in (stock.ParseBought), not spending.
func parseBoughtArgs(m chatMoney, rest, forWords []string) (_ chatMoney, command, ok bool) {
	if len(rest) == 0 {
		return m, false, false
	}
	if _, isStock := stock.ParseBought(strings.Join(rest, " ")); isStock {
		return m, false, false
	}
	words, vendor := rest, ""
	if _, isAmount := parseKobo(words[len(words)-1]); !isAmount {
		// "rice for 5,000 from Dangote": who from, after the amount.
		if i := lastFold(words, "from"); i > 0 && i+1 < len(words) {
			words, vendor = words[:i], strings.Join(words[i+1:], " ")
		}
	}
	kobo, last := parseKobo(words[len(words)-1])
	if !last || len(words) < 2 {
		if k, isAmount := parseKobo(words[0]); isAmount && k < 100*100 && len(words) > 1 && strings.Trim(words[0], "0123456789") == "" {
			// "bought 5 snacks": a count, not ₦5.
			return m, false, false
		}
		m, isAmount, ok := parseMoneyArgs(m, words, forWords)
		if isAmount && m.Vendor == "" && vendor != "" {
			m.Vendor = vendor
			m, ok = finishMoney(m)
		}
		return m, isAmount, ok
	}
	m.AmountKobo, words = kobo, words[:len(words)-1]
	// "snacks for 8,000", "rice at 1,500".
	if k := len(words) - 1; k >= 0 && (slices.Contains([]string{"for", "on", "at", "@", "=", "-", "of"}, strings.ToLower(words[k])) || isForWord(words[k], forWords)) {
		words = words[:k]
	}
	if vendor == "" {
		if i := lastFold(words, "from"); i >= 0 && i+1 < len(words) {
			words, vendor = words[:i], strings.Join(words[i+1:], " ")
		} else if i := lastFold(words, "at"); i > 0 && i+1 < len(words) {
			words, vendor = words[:i], strings.Join(words[i+1:], " ")
		}
	}
	if len(words) > 0 && (strings.EqualFold(words[0], "on") || isForWord(words[0], forWords)) {
		words = words[1:]
	}
	m.Vendor, m.Description = vendor, strings.TrimSpace(strings.Join(words, " "))
	if m.Description == "" {
		// "we bought from Dangote 425,000": what for is who from, as in
		// "paid 425,000 Dangote".
		m.Description, m.Vendor = m.Vendor, ""
	}
	m, ok = finishMoney(m)
	return m, true, ok
}

// lastFold is the index of the last of words that is w, without case; -1
// when none is.
func lastFold(words []string, w string) int {
	for i := len(words) - 1; i >= 0; i-- {
		if strings.EqualFold(words[i], w) {
			return i
		}
	}
	return -1
}

// waMoneyCommand starts cash or an expense from an idle chat; false when
// the text is not one.
func (s *Server) waMoneyCommand(ctx context.Context, c *chat, text string) (bool, error) {
	m, command, ok := parseMoneyCommand(text, c.lang.Match()...)
	if rest, phrase, on := voiceDay(text, time.Now()); command && ok && !c.said && phrase != "" && !on.IsZero() {
		// "spent 5,000 on fuel yesterday": of that day, not fuel yesterday.
		if dm, dc, dok := parseMoneyCommand(rest, c.lang.Match()...); dc && dok {
			dm.Day = on
			m = dm
		}
	}
	return s.waMoneyStart(ctx, c, m, command, ok)
}

// waMoneyWords is waMoneyCommand for another language's command words.
func (s *Server) waMoneyWords(ctx context.Context, c *chat, mm lang.Match) (bool, error) {
	m, command, ok := parseMoneyWords(mm)
	return s.waMoneyStart(ctx, c, m, command, ok)
}

func (s *Server) waMoneyStart(ctx context.Context, c *chat, m chatMoney, command, ok bool) (bool, error) {
	if !command {
		return false, nil
	}
	if !c.p.Can(PermInvoiceManage) {
		return true, c.say(ctx, s, c.t("wa.money.denied", "org", c.tenant.Name))
	}
	if !ok {
		return true, c.say(ctx, s, c.t("wa.money.how"))
	}
	if m.Kind == "expense" {
		// "paid 425,000 Dangote": money owed to a supplier is paid on its
		// order or bill, not as an expense of its own, which the order's
		// payment would count again.
		if done, err := s.waMoneyOwed(ctx, c, m); done || err != nil {
			return true, err
		}
	}
	var labelID *uuid.UUID
	if m.Kind == "expense" {
		// A label the business has already reads in its own spelling.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			l, err := spend.FindTx(ctx, tx, c.tenant.ID, m.Label)
			if err == nil {
				m.Label, labelID = l.Name, &l.ID
			} else if errors.Is(err, spend.ErrNoLabel) || errors.Is(err, spend.ErrLabel) {
				err = nil
			}
			return err
		}); err != nil {
			return true, err
		}
		// In the Taskiem chat on the web and in the app: a card to check,
		// changed and saved there (chat_expense.go).
		if c.cards() {
			if shown, err := s.sayExpenseCard(ctx, c, m, labelID); shown || err != nil {
				return true, err
			}
		}
	}
	if m.Kind == "cash" && m.Direction == "in" && m.Reason != "" {
		// Shown as it will be recorded: "for POS settlement" is a payout
		// of the sales in the log.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			x, err := matching.Meant(ctx, tx, c.tenant.ID, "cash", time.Now(), m.AmountKobo, matching.Explain{Reason: m.Reason, Words: m.Words, Note: m.Note})
			m.Reason, m.Words, m.Note = x.Reason, x.Words, x.Note
			return err
		}); err != nil {
			return true, err
		}
	}
	data := chatData{Money: &m, Nonce: uuid.NewString()}
	if err := s.saveSession(ctx, c, stateConfirming, data, waPendingTTL); err != nil {
		return true, err
	}
	return true, c.say(ctx, s, moneyConfirmText(c, m), moneyButtons(c)...)
}

// waMoneyOwed answers an expense whose words name a supplier owed money
// (PR review fix): its vendor ("at Dangote"), else what it was for ("paid
// 425,000 Dangote"). A supplier with an order not paid up is asked about
// paying the oldest, as "paid Dangote 425,000" is (waPaidSupplier); a
// linked supplier with an open bill is shown the bill, which is paid from
// Bills. false when the words name neither: the expense goes on.
func (s *Server) waMoneyOwed(ctx context.Context, c *chat, m chatMoney) (bool, error) {
	names := []string{}
	for _, n := range []string{m.Vendor, m.Description} {
		if n = strings.TrimSpace(n); n != "" {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return false, nil
	}
	if s.Purchases.Ready() && s.Stock.Ready() {
		list, err := s.chatSuppliers(ctx, c)
		if err != nil {
			return true, err
		}
		for _, n := range names {
			sup, _, ferr := stock.FindSupplier(list, n)
			if ferr != nil {
				continue
			}
			if n != strings.TrimSpace(m.Vendor) && !evCapital.MatchString(n) && !strings.HasPrefix(strings.ToLower(sup.Name), strings.ToLower(n)) {
				continue // "5,000 on rice" is the rice, not Bayo Rice Mills
			}
			var orders []stock.Purchase
			if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
				var err error
				orders, err = stock.UnpaidOfTx(ctx, tx, c.tenant.ID, sup.ID)
				return err
			}); err != nil {
				return true, err
			}
			i := slices.IndexFunc(orders, func(x stock.Purchase) bool { return x.TotalKobo > x.PaidKobo })
			if i < 0 {
				continue
			}
			if !c.p.Can(PermStorefrontManage) {
				return true, c.say(ctx, s, c.t("wa.supplier.denied", "org", c.tenant.Name))
			}
			return true, s.askPaySupplier(ctx, c, sup, orders[i], m.AmountKobo, map[bool]string{true: stock.Cash, false: stock.Transfer}[m.inCash])
		}
	}
	if !c.p.Can(PermInvoiceRead) {
		return false, nil
	}
	var bills []links.Bill
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		bills, err = links.ListBillsTx(ctx, tx, "open", 50)
		return err
	}); err != nil {
		return true, err
	}
	for _, n := range names {
		n = strings.ToLower(strings.Join(strings.Fields(n), " "))
		for _, test := range []func(string) bool{
			func(x string) bool { return x == n },
			func(x string) bool { return strings.HasPrefix(x, n) },
			func(x string) bool { return strings.Contains(x, n) },
		} {
			if i := slices.IndexFunc(bills, func(b links.Bill) bool { return b.DueKobo > 0 && test(strings.ToLower(b.SupplierName)) }); i >= 0 {
				return true, c.say(ctx, s, billDetail(c.lang.Tag, bills[i]))
			}
		}
	}
	return false, nil
}

func moneyConfirmText(c *chat, m chatMoney) string {
	t := moneyConfirmOf(c, m)
	if !m.Day.IsZero() {
		t += " " + c.t("wa.money.of_day", "day", m.Day.In(storefront.Lagos).Format("02/01/2006"))
	}
	return t
}

func moneyConfirmOf(c *chat, m chatMoney) string {
	amount, what := invoicing.Naira(m.AmountKobo), whatsapp.SafeText(m.Description)
	switch {
	case m.Kind == "cash" && m.Direction == "in" && m.Reason != "":
		return c.t("wa.money.confirm_cash_in_reason", "amount", amount, "what", what, "said", saidWords(c.lang.Tag, m.Reason, m.Words))
	case m.Kind == "cash" && m.Direction == "in":
		return c.t("wa.money.confirm_cash_in", "amount", amount, "what", what)
	case m.Kind == "cash":
		return c.t("wa.money.confirm_cash_out", "amount", amount, "what", what)
	case m.Vendor != "":
		return c.t("wa.money.confirm_expense_at", "amount", amount, "what", what, "vendor", whatsapp.SafeText(m.Vendor), "category", whatsapp.SafeText(m.Label))
	}
	return c.t("wa.money.confirm_expense", "amount", amount, "what", what, "category", whatsapp.SafeText(m.Label))
}

func moneyButtons(c *chat) []whatsapp.Button {
	return []whatsapp.Button{{ID: "yes", Title: c.t("button.yes")}, {ID: "no", Title: c.t("button.no")}}
}

// waMoneyReply records the entry on Yes, once for the confirmation; cash
// in with what it was is explained in the same transaction, so the
// journal credits the reason's account, not Owner's cash movements.
func (s *Server) waMoneyReply(ctx context.Context, c *chat, text, cmd string) error {
	m := c.data.Money
	if m.Kind == "explain" {
		return s.waExplainReply(ctx, c, text, cmd)
	}
	switch cmd {
	case "yes", "y", "confirm", "record":
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.money.not_recorded"))
	default:
		return c.say(ctx, s, c.t("wa.money.confirm_reminder"), moneyButtons(c)...)
	}
	if !c.p.Can(PermInvoiceManage) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.money.denied", "org", c.tenant.Name))
	}
	in := moneylog.Entered{Kind: m.Kind, Direction: m.Direction, AmountKobo: m.AmountKobo, Description: m.Description, Vendor: m.Vendor,
		Key: "chat:" + c.data.Nonce, When: c.on}
	if in.When.IsZero() {
		in.When = m.Day
	}
	category := "cash"
	var entry uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		if m.Kind == "expense" && m.Label != "" {
			// The label found or made at Yes: one typed by someone else
			// in between is the same label.
			l, _, err := spend.FindOrMakeTx(ctx, tx, c.tenant.ID, m.Label, c.p.Actor())
			if err != nil {
				return err
			}
			in.LabelID, in.Category, category = &l.ID, l.Name, l.Name
		}
		id, made, err := s.moneyLog().EnterTx(ctx, tx, c.tenant.ID, c.p.Actor(), in)
		entry = id
		if err != nil || !made {
			return err
		}
		if err := waAudit(ctx, tx, c.ch.Name(), c.p, "money.entry_added", id.String(), map[string]any{"kind": m.Kind, "direction": m.Direction, "amount_kobo": in.AmountKobo}); err != nil {
			return err
		}
		if m.Reason == "" || m.Kind != "cash" || m.Direction != "in" {
			return nil
		}
		x, err := matching.ExplainTx(ctx, tx, c.tenant.ID, id, matching.Explain{Reason: m.Reason, Words: m.Words, Note: m.Note}, c.p.Actor(), time.Now())
		if err != nil {
			return err
		}
		m.Reason, m.Words = x.Reason, x.Words // what the log took it as
		return auditChatExplained(ctx, tx, c.p, c.ch.Name(), x)
	})
	if err == nil && c.made != nil {
		c.made("money", entry)
	}
	var ref *matching.Refusal
	if errors.As(err, &ref) || errors.Is(err, invoicing.ErrInvalid) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		reason := strings.TrimPrefix(err.Error(), invoicing.ErrInvalid.Error()+": ")
		return c.say(ctx, s, c.t("wa.money.refused", "reason", reason))
	}
	if errors.Is(err, moneylog.ErrInvalid) || errors.Is(err, spend.ErrLabel) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		reason := strings.TrimPrefix(strings.TrimPrefix(err.Error(), "moneylog: invalid entry: "), "spend: label: ")
		return c.say(ctx, s, c.t("wa.money.refused", "reason", reason))
	}
	if err != nil {
		return err
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	id := "wa.money.recorded_out"
	if m.Direction == "in" && m.Reason != "" {
		return c.say(ctx, s, c.t("wa.money.recorded_in_reason", "amount", invoicing.Naira(m.AmountKobo), "said", saidWords(c.lang.Tag, m.Reason, m.Words)))
	}
	if m.Direction == "in" {
		id = "wa.money.recorded_in"
	}
	return c.say(ctx, s, c.t(id, "amount", invoicing.Naira(m.AmountKobo), "category", whatsapp.SafeText(category)))
}

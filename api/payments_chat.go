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
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Paying from the chat (P1; docs/spec/chat-pay-people.md, "On WhatsApp,
// Telegram and Slack"): "send 45k to @bayo for a delivery", or "transfer
// 45k to 0123456789 gtbank for stock bought", prepares a payment, as the
// Pay topic's forms do (pay.person, pay.account). Nothing pays on words:
// the answer says who and how much (the bank's name for the account when it
// is known) and links to the payment, to confirm with a passkey.

var (
	// "send|pay|transfer <amount> to <who> [for <what>]"
	payToWords = regexp.MustCompile(`(?is)^\s*(?:send|pay|transfer)\s+(\S+)\s+to\s+(.+?)(?:\s+for\s+(.+?))?\s*$`)
	// "pay|send|transfer @who <amount> [for <what>]"
	payNameWords = regexp.MustCompile(`(?is)^\s*(?:pay|send|transfer)\s+(@\S+)\s+(\S+)(?:\s+for\s+(.+?))?\s*$`)
	// "pay Chidi 5k [for <what>]", "pay Chidi Okeke 5,000": a name as said,
	// one or two words, then the amount (VC2); "give Bayo 5k" too.
	payPlainWords = regexp.MustCompile(`(?is)^\s*(?:pay|give)\s+([\p{L}][\p{L}'’-]*(?:\s+[\p{L}][\p{L}'’-]*)?)\s+(\S+)(?:\s+for\s+(.+?))?\s*$`)
	// payHundreds is "15 hundred" as an amount: only when nothing more of the
	// number may follow ("2 hundred and fifty").
	payHundreds = regexp.MustCompile(`(?i)\b([1-9]\d?)\s+hundred(?:\s+naira)?(\s+(?:to|for)\s|\s*[.!]?\s*$)`)
	// payAccountOf is "Bayo's account": Bayo.
	payAccountOf = regexp.MustCompile(`(?i)^(@?[\p{L}][\p{L}'’ -]*?)['’]s\s+(?:bank\s+)?(?:account|acct)(?:\s+number)?$`)
	payUBA       = regexp.MustCompile(`(?i)\bunited bank for africa\b`)
)

// payNotNames are words after "pay" that are a thing paid for, never
// someone's name.
var payNotNames = map[string]bool{"rent": true, "tax": true, "taxes": true, "fees": true, "fee": true, "school": true, "salary": true, "salaries": true,
	"staff": true, "wages": true, "bill": true, "bills": true, "levy": true, "dues": true, "light": true, "water": true, "the": true, "my": true,
	"our": true, "for": true, "back": true, "me": true, "us": true, "him": true, "her": true, "them": true, "it": true, "off": true, "in": true,
	"supplier": true, "suppliers": true, "invoice": true, "invoices": true, "shop": true, "store": true, "savings": true, "account": true,
	"wallet": true, "bank": true, "customer": true, "customers": true, "a": true, "an": true, "this": true, "that": true, "his": true,
	"their": true, "your": true, "order": true, "debt": true, "loan": true}

// payCommand is what the words say to pay.
type payCommand struct {
	AmountKobo    int64
	Payee         string // a saved account's name
	AccountNumber string
	BankName      string
	Purpose       string
	PurposeNote   string
	Note          string
	// Said is the name as said when it is not a saved account's own
	// ("Chidi", "Chidi Okeke"); For the words after "for", as said.
	Said, For string
	// Digits are an account number said with a digit lost or too many
	// (AccountNumber then ""); BankWords what stands with a number: its
	// bank, as said.
	Digits, BankWords string
	// asked: it answers a question already asked (pay_ask.go).
	asked bool
}

// readPayWords reads a payment from the words; ok false when they are not
// one.
func readPayWords(text string) (payCommand, bool) {
	text = payUBA.ReplaceAllString(text, "UBA") // its "for" is not what the payment is for
	text = payHundreds.ReplaceAllString(text, "${1}00$2")
	var amount, who, what string
	plain := false
	if m := payNameWords.FindStringSubmatch(text); m != nil {
		amount, who, what = m[2], m[1], m[3]
	} else if m := payToWords.FindStringSubmatch(text); m != nil {
		amount, who, what = m[1], m[2], m[3]
	} else if m := payPlainWords.FindStringSubmatch(text); m != nil {
		amount, who, what, plain = m[2], m[1], m[3], true
	} else {
		return payCommand{}, false
	}
	kobo, ok := parseKobo(amount)
	if !ok {
		return payCommand{}, false
	}
	x := payCommand{AmountKobo: kobo, For: strings.TrimSpace(what)}
	if plain && (airtimeWords.MatchString(text) || billLightWords.MatchString(text) || billTVWords.MatchString(text) || payNotNames[strings.ToLower(strings.Fields(who)[0])]) {
		// A bill or a thing paid for, not someone ("pay electricity 5k
		// for meter …", "pay rent 50k"): left to what reads those.
		return payCommand{}, false
	}
	if plain {
		// A name as said, found among the saved accounts by waPayCommand.
		x.Said = strings.TrimSpace(who)
		x.Purpose, x.PurposeNote, x.Note = readPurpose(what)
		return x, true
	}
	who = strings.TrimSpace(strings.TrimRight(who, ".!?"))
	if m := payAccountOf.FindStringSubmatch(who); m != nil {
		who = m[1]
	}
	nine := nineBank.MatchString(who)
	if nine {
		who = strings.TrimSpace(nineBank.ReplaceAllString(who, " "))
	}
	if d := payRun.FindString(who); len(digitsOf(d)) >= 7 && !strings.HasPrefix(who, "@") {
		x.BankWords = strings.Join(strings.Fields(strings.Replace(who, d, " ", 1)), " ")
		if nine {
			x.BankWords = nineBankName
		}
		x.BankName = saved.BankNamed(x.BankWords)
		n, err := saved.AccountNumber(d)
		switch {
		case err == nil:
			x.AccountNumber = n
		case len(digitsOf(d)) > 10 && x.BankName == "":
			// A phone number, or something else: not an account's.
			return payCommand{}, false
		default:
			x.Digits = digitsOf(d)
		}
	} else {
		// "@adeyemi opay", "@adeyemi's gtb", "@adeyemi ending 5485": the
		// name, the rest saying which of a Smarto's accounts (saved.Pick
		// reads them from the whole message).
		if strings.HasPrefix(who, "@") {
			if i := strings.IndexAny(who, " ,'’"); i > 0 {
				who = who[:i]
			}
		}
		name, err := saved.Name(who)
		if !strings.HasPrefix(who, "@") && payNotNames[strings.ToLower(strings.Fields(who + " x")[0])] {
			// "send 5k to the shop", "transfer 50k to savings": a thing,
			// not someone (VC2 review).
			return payCommand{}, false
		}
		switch {
		case !strings.HasPrefix(who, "@") && (err != nil || strings.Contains(who, " ")) && len(strings.Fields(who)) <= 2:
			// "send 5k to Chidi Okeke": a name as said.
			x.Said = who
		case err != nil || strings.Contains(strings.TrimPrefix(who, "@"), " ") || strings.Trim(name, "0123456789") == "":
			return payCommand{}, false
		default:
			x.Payee = name
			if !strings.HasPrefix(who, "@") {
				x.Said = who
			}
		}
	}
	x.Purpose, x.PurposeNote, x.Note = readPurpose(what)
	return x, true
}

// purposeWords are the words that say what a payment is for, as the
// catalogue's choices and as people write them.
var purposeWords = map[string]string{
	"bill": "bill", "bills": "bill",
	"wages": "wages", "wage": "wages", "salary": "wages", "salaries": "wages",
	"delivery": "delivery", "deliveries": "delivery", "transport": "delivery", "dispatch": "delivery",
	"refund": "refund", "refunds": "refund",
	"stock": "stock", "goods": "stock", "restock": "stock",
	"other": "other",
}

// readPurpose reads "for <what>": a purpose by its first word ("a
// delivery", "stock bought"), the rest the note; or other, the words its
// own ("for the generator").
func readPurpose(what string) (purpose, purposeNote, note string) {
	what = strings.TrimSpace(strings.TrimRight(what, ".!?"))
	if what == "" {
		return "other", "", ""
	}
	if i := strings.Index(what, ":"); i >= 0 {
		what, note = strings.TrimSpace(what[:i]), strings.TrimSpace(what[i+1:])
	}
	words := strings.Fields(what)
	if len(words) > 1 && slices.Contains([]string{"a", "an", "the", "his", "her", "their", "my", "our"}, strings.ToLower(words[0])) {
		words = words[1:]
	}
	if p, ok := purposeWords[strings.ToLower(words[0])]; ok {
		rest := words[1:]
		if p == "stock" && len(rest) > 0 && strings.EqualFold(rest[0], "bought") {
			rest = rest[1:]
		}
		if len(rest) > 0 && note == "" {
			note = strings.Join(rest, " ")
		}
		return p, "", clipRunes(note, 100)
	}
	return "other", clipRunes(what, 80), clipRunes(note, 100)
}

func clipRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// waPayCommand prepares a payment from the words; false when they are not
// a payment, or the person may not pay here (the words then pass on).
func (s *Server) waPayCommand(ctx context.Context, c *chat, text string) (bool, error) {
	if c.p == nil || c.p.UserID == uuid.Nil || c.tenant.ID == uuid.Nil || !c.p.Can(PermMoneyPay) {
		return false, nil
	}
	cmd, ok := readPayWords(text)
	if !ok {
		return false, nil
	}
	if cmd.BankWords != "" {
		// The payments account's own list first: it has banks Taskiem does
		// not know, some with a known one's name in theirs.
		cmd.BankName = s.payBankNamed(ctx, c.tenant.ID, cmd.BankWords)
	}
	if cmd.Digits != "" || cmd.AccountNumber != "" && cmd.BankName == "" {
		// Only what is missing is asked, the rest kept (pay_ask.go).
		var banks []string
		if cmd.AccountNumber != "" && !bankWord.MatchString(cmd.BankWords) {
			have, err := s.savedAccountsWith(ctx, chatOwner(c), cmd.AccountNumber)
			if err != nil {
				return true, err
			}
			if len(have) == 1 {
				cmd.Payee, cmd.AccountNumber = have[0].name, ""
			} else {
				// The same number saved at two banks: which.
				for _, x := range have {
					banks = append(banks, x.bank)
				}
			}
		}
		if cmd.Payee == "" {
			if !payOwner(c) && len(banks) == 0 {
				return true, c.say(ctx, s, c.t("wa.pay.fwd.staff"))
			}
			if cmd.BankName == "" && len(banks) == 0 {
				banks = understanding.BankMeant(cmd.BankWords).Near // the nearest to what was said
			}
			p, _ := payAskOf(payAsk{AmountKobo: cmd.AmountKobo, Number: cmd.AccountNumber + cmd.Digits, Bank: cmd.BankName, Banks: banks, For: cmd.For})
			return true, s.askPay(ctx, c, p)
		}
	}
	if cmd.Said != "" && cmd.AccountNumber == "" {
		// Words another action reads ("pay supplier Dangote 50k"): that
		// action's, never "Who is …?" (VC2 review), as voice does.
		if a := engineRead(text, s.chatActionsFor(ctx, c), understanding.Options{}).Action; a != "" && !strings.HasPrefix(a, "pay.") {
			return false, nil
		}
		// A name as said (VC2): the saved account it surely is, or asked.
		like, exact, err := s.payAccountsLike(ctx, c, cmd.Said)
		if err != nil {
			return true, err
		}
		exactName := cmd.Payee != "" && slices.ContainsFunc(like, func(x savedRow) bool { return x.Name == cmd.Payee })
		switch {
		case exactName:
		case exact:
			cmd.Payee = like[0].Name
		default:
			return true, s.waAskPayWho(ctx, c, cmd.Said, cmd.AmountKobo, cmd.For, like)
		}
	}
	return s.waPayPrepare(ctx, c, cmd, text)
}

// bankWord is a word that says a bank was named, known or not.
var bankWord = regexp.MustCompile(`(?i)\b(?:bank|mfb|psb|microfinance)\b`)

// waPayPrepare prepares a payment whose parts are all known and says so.
func (s *Server) waPayPrepare(ctx context.Context, c *chat, cmd payCommand, text string) (bool, error) {
	in := payIn{Payee: cmd.Payee, PayeeWords: text, AccountNumber: cmd.AccountNumber, BankName: cmd.BankName, AmountKobo: cmd.AmountKobo,
		Purpose: cmd.Purpose, PurposeNote: cmd.PurposeNote, Note: cmd.Note, From: "chat", Where: "taskiem"}
	owner := slices.Contains(c.p.Roles, "owner")
	// A Smarto: its account settled first (the one said, the main one, or
	// asked which; docs/spec/saved-smart-objects.md §6.2).
	if cmd.Payee != "" {
		if part, ok, done, err := s.payeeSmartPart(ctx, c, cmd.Payee, text, owner); done || err != nil {
			return true, err
		} else if ok {
			in.Payee, in.Mine, in.smartOf = part.row.Name, part.mine, part.smart
		}
	}
	x, err := s.preparePayment(ctx, c.tenant.ID, c.p.UserID, owner, in, c.p.Actor())
	var pr payRefused
	if errors.As(err, &pr) && pr.code == "no_payee" && owner && cmd.Payee != "" {
		// An owner's own saved account, by its name.
		in.Mine = true
		x, err = s.preparePayment(ctx, c.tenant.ID, c.p.UserID, owner, in, c.p.Actor())
	}
	if errors.As(err, &pr) {
		if p, ok := payNumberAsk(pr, cmd); ok {
			return true, s.askPay(ctx, c, p)
		}
		if cmd.asked && cmd.AccountNumber != "" {
			// The answer could not be prepared: asked again, with why.
			p := payAsk{Problem: pr.msg, AmountKobo: cmd.AmountKobo, Number: cmd.AccountNumber, Bank: cmd.BankName, For: cmd.For}
			switch pr.code {
			case "short", "amount":
				p.Need, p.AmountKobo = payNeedAmount, 0
				return true, s.askPay(ctx, c, p)
			case "bank_unknown":
				p.Need, p.Bank = payNeedBank, ""
				return true, s.askPay(ctx, c, p)
			}
		}
		return true, c.say(ctx, s, c.t("wa.pay.not", "reason", pr.msg))
	}
	if err != nil {
		return true, err
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "payment.prepare", x.ID.String(),
			map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "payee": x.Payee, "personal": x.Personal})
	}); err != nil {
		return true, err
	}
	if c.cards() && c.p.UserID != uuid.Nil {
		// The app's and the web's own Taskiem chat: the payment as a card
		// with Check and pay (its Confirm, the PIN on the phone), not a link
		// to a web page (the founder, 4 December 2026).
		if ok, err := s.sayPayReady(ctx, c, x); ok || err != nil {
			return true, err
		}
	}
	if err := c.say(ctx, s, s.payPreparedWords(c, x)); err != nil {
		return true, err
	}
	return true, s.waOfferPayPin(ctx, c, x)
}

// sayPayReady puts a prepared payment in the person's own Taskiem chat as
// a card that carries the payment (kind pay_ready): its words without the
// link, and Check and pay on the card. False when it could not be kept
// (the words with the link are said instead).
func (s *Server) sayPayReady(ctx context.Context, c *chat, x payment) (bool, error) {
	text := s.payReadyWords(c, x)
	if c.note != "" {
		text, c.note = c.note+"\n\n"+text, ""
	}
	id := uuid.Must(uuid.NewV7())
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		env, err := s.sealMemberText(ctx, tx, c.tenant.ID, c.p.UserID, text)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO chat_history (id, tenant_id, user_id, channel, inbound, kind, body, buttons, expires_at, payment_id)
			VALUES ($1, $2, $3, 'web', false, 'pay_ready', $4, '{}', now() + $5::interval, $6)`,
			id, c.tenant.ID, c.p.UserID, env, s.chatHistoryTTL().String(), x.ID)
		return err
	}); err != nil {
		s.Logger.Warn("chat: a payment card not kept; its link said instead", "err", err)
		return false, nil
	}
	if live := liveOf(ctx); live != nil && live.user == c.p.UserID {
		pid := x.ID
		live.add(TaskiemMessage{ID: id, Channel: "web", Kind: "pay_ready", Text: text, Payment: &pid, PaymentStatus: x.Status, PaymentKind: x.Kind, CreatedAt: time.Now().UTC()})
	}
	return true, nil
}

// payReadyWords are a prepared payment's words on its card: what it is and
// what to know, without where to confirm it (the card's button says).
func (s *Server) payReadyWords(c *chat, x payment) string {
	// The card shows the Smarto's part itself, with Change: not twice.
	x.Smart = nil
	lines := strings.Split(s.payPreparedWords(c, x), "\n")
	return strings.Join(lines[:len(lines)-1], "\n")
}

// payPreparedWords say a prepared payment, with what the person confirming
// should know, and where to confirm it.
func (s *Server) payPreparedWords(c *chat, x payment) string {
	if x.Kind == "bill" {
		return s.billPreparedWords(c, x)
	}
	to := x.Payee
	if x.AccountName != nil && *x.AccountName != "" && !strings.EqualFold(*x.AccountName, x.Payee) {
		to += " (" + *x.AccountName + ")"
	}
	// From a Smarto: which of its accounts ("@adeyemi · GTB"), so a main
	// one forgotten is seen before paying.
	if x.Smart != nil {
		to += " · @" + x.Smart.Name + " " + x.Smart.Label
	}
	what := paymentPurposeWords(x.Purpose)
	if x.PurposeNote != "" {
		what = x.PurposeNote
	}
	lines := []string{c.t("wa.pay.prepared", "amount", invoicing.Naira(x.AmountKobo), "to", whatsapp.SafeText(to), "bank", x.BankName, "account", x.Account, "for", whatsapp.SafeText(what))}
	if x.Purpose == "other" && x.PurposeNote == "" {
		// Not said what for, and not asked: not spoken of.
		lines[0] = c.t("wa.pay.prepared_plain", "amount", invoicing.Naira(x.AmountKobo), "to", whatsapp.SafeText(to), "bank", x.BankName, "account", x.Account)
	}
	// The fee and the balance after, before it is confirmed (Settled 4),
	// and the route when it is wallet to wallet (Settled 7).
	var fee int64
	switch {
	case x.Route == "wallet":
		lines = append(lines, c.t("wa.pay.wallet"))
	case x.FeeQuoteKobo != nil:
		fee = *x.FeeQuoteKobo
		lines = append(lines, c.t("wa.pay.fee", "amount", invoicing.Naira(x.AmountKobo), "fee", invoicing.Naira(fee)))
	default:
		lines = append(lines, c.t("wa.pay.fee_after"))
	}
	if x.BalanceKobo != nil {
		lines = append(lines, c.t("wa.pay.balance_after", "amount", invoicing.Naira(*x.BalanceKobo-x.AmountKobo-fee)))
	}
	return strings.Join(append(append(lines, payWarnings(c.lang.Tag, x)...), s.payConfirmLine(c, x)), "\n")
}

// payWarnings are what the person confirming a payment is warned of, typed
// or said by voice.
func payWarnings(l lang.Tag, x payment) []string {
	var lines []string
	if x.Kind == "bill" {
		if x.Again {
			lines = append(lines, tr(l, "wa.bill.again"))
		}
		return lines
	}
	name := strings.TrimSpace(deref(x.AccountName))
	switch {
	case name == "":
		lines = append(lines, tr(l, "wa.pay.unnamed"))
	case x.SavedID != nil && (x.FirstPayment || x.ChangedAccount) && !saved.SharesWord(x.Payee, name):
		// Saved under one name, the bank's another: said until it is paid.
		lines = append(lines, tr(l, "wa.pay.other_name", "saved", whatsapp.SafeText(x.Payee), "name", whatsapp.SafeText(name)))
	}
	if x.FirstPayment {
		lines = append(lines, tr(l, "wa.pay.first"))
	}
	if x.ChangedAccount {
		lines = append(lines, tr(l, "wa.pay.changed"))
	}
	if x.Again {
		lines = append(lines, tr(l, "wa.pay.again"))
	}
	return lines
}

// payConfirmLine says where a prepared payment is confirmed: the last line
// of its words, which its card leaves out.
func (s *Server) payConfirmLine(c *chat, x payment) string {
	if s.PublicURL != "" && c.ch.Name() == "web" {
		// The app's (or the web's) own Taskiem chat: the link opens the
		// payment there, confirmed with the PIN on the phone, the passkey on
		// the web (the founder, 2 December 2026).
		return c.t("wa.pay.confirm_tap", "link", strings.TrimRight(s.PublicURL, "/")+"/payments/"+x.ID.String())
	} else if s.PublicURL != "" {
		return c.t("wa.pay.confirm_link", "link", strings.TrimRight(s.PublicURL, "/")+"/payments/"+x.ID.String())
	}
	return c.t("wa.pay.confirm_app")
}

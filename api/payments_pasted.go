package api

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Account details sent in the Taskiem chat with nothing else (the founder,
// 6 December 2026): "9128940507 / Folami aliat motunrayo / Monie point",
// pasted or typed, in any order, are a bank account, as a forwarded
// message's are (payments_forward.go): the name is checked with the bank
// and Taskiem asks how much and for what, or offers to keep the account
// in Saved. Nothing pays on words: the payment is still prepared, shown
// on its Ready to pay card and confirmed with the PIN or a passkey.

// pastedNotWords say a message with a number and a bank in it is about
// something else: a phone to call or keep, a rider, a debt.
var pastedNotWords = []string{"save", "keep", "call", "phone", "whatsapp", "text", "sms", "add", "rider", "riders", "customer", "customers",
	"supplier", "suppliers", "staff", "owes", "owe", "paid", "received", "remind", "invoice", "sold", "bought", "order", "number is"}

// pastedAccount reads a message that is only account details: an account
// number and its bank, a name maybe and a label or two, with no amount,
// no question and no word saying it is something else. ok is false for
// anything more.
func pastedAccount(text string) (saved.Reading, bool) {
	text = strings.TrimSpace(text)
	if text == "" || strings.Contains(text, "?") || strings.Contains(text, "@") {
		return saved.Reading{}, false
	}
	an := understanding.Read(text, understanding.Options{})
	rd := an.Fill(understanding.PayAccount)
	number, bank := rd.Get("account_number"), rd.Get("bank")
	if !rd.Found || number == "" || bank == "" || rd.Get("amount") != "" || slices.Contains(rd.Unsure, "account_number") || slices.Contains(rd.Unsure, "bank") {
		return saved.Reading{}, false
	}
	if an.Says(pastedNotWords...) || len(an.All(understanding.KindPhone)) > 0 || len(an.All(understanding.KindAccount)) > 1 {
		return saved.Reading{}, false
	}
	// A few words no reader placed (a name the readers did not take, a
	// label): more is a sentence about something else.
	if len(an.Leftover()) > 3 {
		return saved.Reading{}, false
	}
	r := saved.Read(text)
	if r.Kind != saved.KindBankAccount || r.Details["account_number"] != number {
		r = saved.Reading{Kind: saved.KindBankAccount, Details: map[string]string{}}
		r.Details["account_number"] = number
	}
	if r.Details["bank_name"] == "" {
		r.Details["bank_name"] = bank
	}
	return r, true
}

// waPayPastedAccount answers account details sent with nothing else: the
// name checked with the bank, and how much and what for asked, with
// keeping it in Saved offered; false for anything else, or for someone who
// may not pay here (the words then pass on).
func (s *Server) waPayPastedAccount(ctx context.Context, c *chat, text string) (bool, error) {
	if c.p == nil || c.in.Reply != "" || c.in.Forwarded || c.state != stateIdle || !c.p.Can(PermMoneyPay) {
		return false, nil
	}
	r, ok := pastedAccount(text)
	if !ok {
		return false, nil
	}
	return true, s.payAskWith(ctx, c, r, "wa.pay.pasted.ask")
}

// pasteSaveWords answer "how much?" after account details with keeping
// the account instead: "save", "save it as aliat", "save @aliat".
var pasteSaveWords = regexp.MustCompile(`(?i)^\s*(?:save|keep)(?:\s+(?:it|this|this account|them))?(?:\s+as)?(?:\s+@?([\p{L}\p{N}_.'-]+))?\s*[.!]*\s*$`)

// pastedSaveName is the name a Saved account is offered under, from the
// bank's name for it ("ALIAT MOTUNRAYO FOLAMI": aliat).
func pastedSaveName(name string) string {
	if f := strings.Fields(name); len(f) > 0 {
		if n, err := saved.Name(f[0]); err == nil && strings.Trim(n, "0123456789") != "" {
			return n
		}
	}
	return ""
}

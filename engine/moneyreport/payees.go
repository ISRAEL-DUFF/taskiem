package moneyreport

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/israel-duff/taskiem/engine/moneylog"
)

// Who a payout paid and what it was for (docs/spec/transactions-page.md,
// "Who was paid"). A rail's event says neither, and a failed one not even
// the amount, but Taskiem made the payout: a payment to a person or a
// purchase (payments, payment_bills), or a linked supplier's bill
// (bill_payments), each keeping the payout's reference; or a person's own
// withdrawal on You (money_space_spends), whose key its narration has.

// Payees says what of that the reader may see. The zero value reads none
// of it: the movements are then what the log alone says.
type Payees struct {
	// On: what each payout was for (its label in the log says as much), and the amount of one the rail gave
	// none for.
	On bool
	// Names: who was paid too (those who may pay people).
	Names bool
	// Personal: an owner's own payments too, which only owners see.
	Personal bool
}

// withdrawalWords is what a withdrawal's narration starts with, before its
// key ("Withdrawal wd-mybactc7…"), and what the payout was for.
const withdrawalWords = "Withdrawal"

// payeeSQL is the payment that movement r is the payout of, as a query of
// at most one row: who, whether that is a name as a bank writes it, where
// ("Opay ••5485"), what it was for, and the amount. $1 is the tenant.
func (p Payees) payeeSQL() string {
	own := " AND NOT p.personal"
	if p.Personal {
		own = ""
	}
	return `(SELECT t.who, t.bank_name_of, t.into_what, t.what_for, t.amount_kobo FROM (
	  SELECT CASE WHEN p.kind = 'bill' THEN CASE WHEN p.payee_title LIKE '••%' THEN p.bank_name || ' ' || p.payee_title ELSE p.payee_title END
	              ELSE COALESCE(NULLIF(btrim(p.account_name), ''), p.payee_title) END AS who,
	         p.kind <> 'bill' AND btrim(COALESCE(p.account_name, '')) <> '' AS bank_name_of,
	         btrim(concat_ws(' ', NULLIF(p.bank_name, ''), CASE WHEN p.last4 <> '' THEN '••' || p.last4 END)) AS into_what,
	         CASE WHEN p.kind = 'bill' AND b.category = 'data' THEN 'Data'
	              ELSE CASE p.purpose WHEN 'bill' THEN 'Bill' WHEN 'wages' THEN 'Wages' WHEN 'delivery' THEN 'Delivery' WHEN 'refund' THEN 'Refund'
	                WHEN 'stock' THEN 'Stock' WHEN 'airtime' THEN 'Airtime' WHEN 'utilities' THEN 'Electricity' WHEN 'subscriptions' THEN 'TV'
	                ELSE p.purpose_note END END AS what_for,
	         p.amount_kobo, p.created_at
	    FROM payments p LEFT JOIN payment_bills b ON b.payment_id = p.id AND b.tenant_id = $1
	   WHERE r.kind = 'payout' AND r.reference <> '' AND p.tenant_id = $1 AND p.provider_channel = r.channel AND p.payout_ref = r.reference` + own + `
	  UNION ALL
	  SELECT l.supplier_name, false, '', 'Bill', p.amount_kobo, p.created_at
	    FROM bill_payments p JOIN bills l ON l.id = p.bill_id AND l.tenant_id = $1
	   WHERE r.kind = 'payout' AND r.reference <> '' AND p.tenant_id = $1 AND p.payout_ref = r.reference
	  UNION ALL
	  SELECT w.whereto, false, w.whereto, '` + withdrawalWords + `', w.amount_kobo, w.at
	    FROM (SELECT s.*, btrim(concat_ws(' ', s.to_bank_name, '••' || right(s.to_account_number, 4))) AS whereto FROM money_space_spends s WHERE s.tenant_id = $1) w
	   WHERE r.kind = 'payout' AND r.description LIKE '` + withdrawalWords + ` %' AND w.key = 'withdraw:' || substr(r.description, ` + strconv.Itoa(len(withdrawalWords)+2) + `)
	) t ORDER BY t.created_at DESC LIMIT 1)`
}

// FeeWordsSQL is words, the description of the money entry m, without who an
// owner's own payment paid: its fee's line said so until 27 December 2026
// ("Fee: Paid <name> …"), and the log is never rewritten. For readers who
// are not owners, and files whose reader is not known. $1 is the tenant.
func FeeWordsSQL(m, words string) string {
	return `CASE WHEN ` + m + `.kind = 'fee' AND ` + words + ` LIKE 'Fee: %' AND EXISTS (SELECT 1 FROM payments own WHERE own.tenant_id = $1
		AND own.personal AND own.provider_channel = ` + m + `.channel AND own.payout_ref = ` + m + `.reference) THEN '` + moneylog.PersonalFee + `' ELSE ` + words + ` END`
}

// feeWords is FeeWordsSQL for who may not see an owner's own payments.
func (p Payees) feeWords(m, words string) string {
	if p.Personal {
		return words
	}
	return FeeWordsSQL(m, words)
}

// payeeWords is who was paid as a list says it: a name the bank wrote all
// in capitals ("ISRAEL DUFF SATURDAY") in ordinary letters, any other as
// it was written.
func payeeWords(who string, bank bool) string {
	who = strings.Join(strings.Fields(who), " ")
	if !bank || who != strings.ToUpper(who) {
		return who
	}
	words := strings.Split(who, " ")
	for i, w := range words {
		words[i] = nameWord(w)
	}
	return strings.Join(words, " ")
}

// BankName is a name as the bank gave it, as a list says it.
func BankName(who string) string { return payeeWords(who, true) }

// nameWord is one word of a name in capitals as it is written: "ADEBAYO-
// WILLIAMS" is "Adebayo-Williams", "O'NEIL" is "O'Neil", "MAMA'S" is
// "Mama's"; initials with no vowel ("MTN", "GTB") are kept.
func nameWord(w string) string {
	if w == "LTD" {
		return "Ltd"
	}
	if r := []rune(w); len(r) <= 3 && !strings.ContainsAny(w, "AEIOUY") {
		return w
	}
	out := []rune(strings.ToLower(w))
	start := true
	for i, r := range out {
		switch {
		case unicode.IsLetter(r):
			if start {
				out[i] = unicode.ToUpper(r)
			}
			start = false
		case r == '\'' || r == '’':
			start = len(out)-i > 2
		default:
			start = !unicode.IsDigit(r)
		}
	}
	return string(out)
}

// firstUpper is words typed ("diesel") as a line starts with them.
func firstUpper(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 0 {
		return ""
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

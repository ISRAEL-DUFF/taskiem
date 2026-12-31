package builtin

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/payouts"
)

// Every action that sends money out is one that a hold on payments out
// stops (engine/payouts). One named like it that sends none is listed here,
// with what it does.
func TestHoldsKnowWhatSendsMoney(t *testing.T) {
	sendsNone := map[string]string{
		"bills finish_bill_payment":         "records how one ended",
		"link pay_bill":                     "starts a run that pays, whose step is held",
		"mono debit_mandate":                "takes from a customer, for the business",
		"mono initiate_payment":             "a customer pays the business",
		"mtnmomo request_to_pay":            "a customer pays the business",
		"moniepoint_pos request_payment":    "a customer pays at the terminal",
		"opay close_payment":                "ends a customer's payment page",
		"opay create_bank_transfer_payment": "a customer pays the business",
		"app ask_to_pay":                    "a customer pays the business",
		"opay create_cashier_payment":       "a customer pays the business",
		"opay_business request_payment":     "a customer pays at the terminal",
		"paystack pay_with_transfer":        "a customer pays the business",
		"payrolla create_payslip_link":      "a payslip",
		"quickbooks create_payment":         "bookkeeping",
		"riders finish_payouts":             "records how they ended",
		"riders prepare_payouts":            "works out who is owed what",
		"storefront payment_link":           "a customer pays the business",
		"storefront refund":                 "the order's own refund asks (engine/storefront/refunds.go)",
		"zoho_books record_payment":         "bookkeeping",
	}
	noAccount := map[string]string{
		"anchor book_transfer":        "between accounts at Anchor",
		"breet withdraw_crypto":       "to a crypto wallet",
		"breet withdraw_to_bank":      "to an account saved at Breet, by its id",
		"iswallet pay_bill":           "a bill",
		"iswallet transfer":           "between Taskiem wallets",
		"mpesa b2c_payment":           "to a phone",
		"mtnmomo transfer":            "to a phone",
		"paystack refund_transaction": "back the way it came",
		"paystack transfer":           "to a recipient, whose step before it names the account",
	}
	accountField := regexp.MustCompile(`"(account_number|bank_account_no|nuban)"`)
	named := regexp.MustCompile(`transfer|pay|refund|withdraw|disburse|debit|cash_?out|send_money`)
	r := connector.NewRegistry()
	if err := Register(r, Options{}); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, c := range r.List() {
		m := c.Manifest
		for name, a := range m.Actions {
			key := m.ID + " " + name
			sends := payouts.Sends(m, name)
			if sends {
				seen++
			}
			_, none := sendsNone[key]
			if sends && noAccount[key] == "" {
				in, _ := json.Marshal(a.Input)
				if !accountField.Match(in) {
					t.Errorf("%s names no account a freeze would find (numberKeys in engine/payouts/accounts.go); if it pays none, list it here", key)
				}
			}
			if sends && none {
				t.Errorf("%s is listed as sending none, and is held", key)
			}
			if a.Class.IsWrite() && named.MatchString(name) && !sends && !none {
				t.Errorf("%s: does it send money out? If so, a hold must stop it (engine/payouts); if not, list it here", key)
			}
		}
	}
	if seen < 16 {
		t.Errorf("only %d actions are held", seen)
	}
}

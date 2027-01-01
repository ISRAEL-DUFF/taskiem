package api

import (
	"strings"
	"testing"
)

// Account details sent alone are read as an account to pay or keep; a
// message that says more (a phone to call, a rider, an amount, a question)
// is not.
func TestPastedAccount(t *testing.T) {
	for _, text := range []string{
		"9128940507\nFolami aliat motunrayo\nMonie point",
		"9128940507\nMonie point\nFolami aliat motunrayo",
		"Number: 9128940507\nBank: Moniepoint\nName: Folami Aliat",
		"0123456789 GTBank Chidi Okeke",
	} {
		r, ok := pastedAccount(text)
		if !ok || r.Details["account_number"] == "" || r.Details["bank_name"] == "" {
			t.Errorf("%q: not read as account details: %v", text, r)
		}
	}
	for _, text := range []string{
		"call me on 9128940507",
		"save this number 9128940507 moniepoint",
		"add rider Tunde 9128940507 moniepoint",
		"9128940507 moniepoint 5k",
		"is 9128940507 moniepoint?",
		"Send 22k to 9128940507\nMonie point",
		"Tunde owes 5k, his account is 9128940507 moniepoint",
		"9128940507",
	} {
		if _, ok := pastedAccount(text); ok {
			t.Errorf("%q: read as account details alone", text)
		}
	}
}

// Account details with how much: read as "send" that much to them would be.
func TestPastedAsSend(t *testing.T) {
	for text, want := range map[string]string{
		"0912345678 GTBank Sade Bello 3k":           "send 3k to 0912345678 GTBank Sade Bello",
		"9128940507\nMoniepoint\n22,000\nFolami":    "send 22,000 to 9128940507\nMoniepoint\n\nFolami",
		"9128940507 moniepoint 5k for a delivery":   "send 5k to 9128940507 moniepoint for a delivery",
		"9128940507 moniepoint ₦5,000 Folami Aliat": "send ₦5,000 to 9128940507 moniepoint Folami Aliat",
	} {
		got, ok := pastedAsSend(text)
		if !ok || got != want {
			t.Errorf("%q: %q %v", text, got, ok)
		}
		if cmd, ok := readPayWords(got); !ok || cmd.AccountNumber == "" || cmd.AmountKobo == 0 || cmd.BankName == "" {
			t.Errorf("%q: %+v %v", got, cmd, ok)
		}
	}
	if got, ok := pastedAsSend("9128940507 moniepoint Folami"); ok {
		t.Errorf("no amount: %q", got)
	}
	if got, ok := pastedAsSend("9128940507 moniepoint 2 boys 3k"); ok {
		t.Errorf("two that could be the amount: %q", got)
	}
}

// What a payment's command says it is for: the choice and its note; other
// with words of its own is those words.
func TestPayForWords(t *testing.T) {
	for _, c := range []struct{ what, note, want string }{
		{"a delivery", "", "a delivery"},
		{"a delivery", "rice", "a delivery: rice"},
		{"other", "Taskiem survey", "Taskiem survey"},
		{"other", "delivery of chairs", "other: delivery of chairs"},
		{"", "", ""},
	} {
		if got := payForWords(map[string]string{"for": c.what, "note": c.note}); got != c.want {
			t.Errorf("%q %q: %q, want %q", c.what, c.note, got, c.want)
		}
		p, pn, _ := readPurpose(payForWords(map[string]string{"for": "other", "note": "Taskiem survey"}))
		if p != "other" || pn != "Taskiem survey" {
			t.Errorf("read back: %q %q", p, pn)
		}
	}
}

// The model is told account details are an account, behind the same
// placeholder as the message it is shown, never the digits.
func TestAccountHint(t *testing.T) {
	text := "9128940507\nFolami aliat motunrayo\nMonie point"
	m := maskForModel(text)
	h := accountHint(m, text)
	if !strings.Contains(h, "[NUMBER_1 (10 digits)] is a bank account number at Moniepoint Microfinance Bank, not a phone") || strings.Contains(h, "9128940507") {
		t.Fatalf("the hint: %q", h)
	}
	if h := accountHint(maskForModel("call me on 9128940507"), "call me on 9128940507"); h != "" {
		t.Fatalf("a phone's hint: %q", h)
	}
}

package api

import (
	"regexp"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// longDigits is a long number left in words a model reads.
var longDigits = regexp.MustCompile(`\d{3}[\d\s.,/()\-]{5,}\d`)

// Any words before the model have their long numbers masked: a message,
// a short value, a hint put with the message under the same placeholders.
func TestMaskForModelValues(t *testing.T) {
	if m := maskForModel("call 08031234567"); m.Text != "call [PHONE_1]" || m.Numbers["[PHONE_1]"] != "08031234567" {
		t.Fatalf("a phone in a value: %+v", m)
	}
	for _, text := range []string{
		"received 50k from 0123456789, call 08031234567",
		"pay 0123. 456. 789 gtb", "pay (0123) 456-789 gtb", "pay 0,123,456,789 gtb", "pay ０１２３４５６７８９ gtb",
	} {
		if m := maskForModel(text); longDigits.MatchString(strings.NewReplacer("10 digits", "", "11 digits", "").Replace(m.Text)) {
			t.Errorf("%q: %q", text, m.Text)
		}
	}
	m := maskForModel("send 5k to 0123456789 gtb")
	hint := m.Hide("the action pay_account, with account 0123456789; phone 08031234567")
	if hint != "the action pay_account, with account [NUMBER_1 (10 digits)]; phone [PHONE_1]" {
		t.Fatalf("a hint: %q", hint)
	}
	if m.Unmask("[PHONE_1]") != "08031234567" {
		t.Fatalf("the hint's number is not unmasked: %v", m.Numbers)
	}
}

// The model's answer is unmasked however it wrote a placeholder; a
// placeholder not the mask's is never shown nor used, and a reference
// put into a command as an account is refused.
func TestUnmaskModelResult(t *testing.T) {
	m := maskForModel("send 5k to 0123456789 gtb")
	res, ok := unmaskResult(m, understand.Result{Kind: understand.Command, Command: "pay [NUMBER_1] gtb 5k"})
	if !ok || res.Command != "pay 0123456789 gtb 5k" {
		t.Fatalf("a shortened placeholder: %q %v", res.Command, ok)
	}
	if _, ok := unmaskResult(m, understand.Result{Kind: understand.Command, Command: "pay [NUMBER_2] gtb 5k"}); ok {
		t.Fatal("a command with a placeholder not the mask's")
	}
	res, _ = unmaskResult(m, understand.Result{Kind: understand.Action, Values: map[string]string{"account": "NUMBER_1 (10 digits)", "note": "[NUMBER_7]"},
		Reply: "Pay [NUMBER_7]?"})
	if res.Values["account"] != "0123456789" || res.Values["note"] != "" || strings.Contains(res.Reply, "NUMBER") {
		t.Fatalf("values: %v, reply %q", res.Values, res.Reply)
	}
	ref := maskForModel("ref 0123456789 gtb 5k")
	if _, ok := unmaskResult(ref, understand.Result{Kind: understand.Command, Command: "pay [NUMBER_1 (10 digits)] gtb 5k"}); ok {
		t.Fatal("a reference put in as an account")
	}
	if _, ok := unmaskResult(ref, understand.Result{Kind: understand.Command, Command: "find order [NUMBER_1]"}); !ok {
		t.Fatal("a reference as a reference refused")
	}
	phone := maskForModel("call me on 08031234567 abeg")
	// A phone the message said to call is not a wallet's account to pay.
	if _, ok := unmaskResult(phone, understand.Result{Kind: understand.Command, Command: "pay [PHONE_1] opay 5k"}); ok {
		t.Fatal("a phone put in as a wallet's account")
	}
	if _, ok := unmaskResult(phone, understand.Result{Kind: understand.Command, Command: "add customer Ada [PHONE_1]"}); !ok {
		t.Fatal("a phone as a phone refused")
	}
	// The message's own wallet account stays one.
	wallet := maskForModel("palmpay 08031234567 Chidi")
	if _, ok := unmaskResult(wallet, understand.Result{Kind: understand.Command, Command: "pay [PHONE_1] palmpay 5k"}); !ok {
		t.Fatal("a wallet's account refused")
	}
}

func TestGroundText(t *testing.T) {
	an := understanding.Read("remind Ada to bring the blue fabric tomorrow", understanding.Options{})
	if !groundText(an, "bring the blue fabric") || groundText(an, "bring the red shoes") || groundText(an, "[NUMBER_1]") || groundText(nil, "x") {
		t.Fatal("free text not held to the message")
	}
}

// A list's line never takes ten digits cut from a code.
func TestWholeDigitRuns(t *testing.T) {
	if got := wholeDigitRuns("FT2611305566 Chidi GTB 5000"); len(got) != 0 {
		t.Fatalf("a code: %q", got)
	}
	if got := wholeDigitRuns("Chidi 0123 456 789 GTB"); len(got) != 1 || got[0] != "0123 456 789" {
		t.Fatalf("a spaced number: %q", got)
	}
}

package understanding

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/ai"
)

// digitRunRe is three digits or more together: what a masked message must
// not hold of a long number.
var digitRunRe = regexp.MustCompile(`\d[\d\s.,/()\-]{8,}\d`)

// Every long number reaches a model hidden, however its groups are
// written; money said as money is not hidden.
func TestMaskEveryLongNumber(t *testing.T) {
	for _, text := range []string{
		"received 50k from 0123456789, call 08031234567",
		"pay 0123. 456. 789 gtb",
		"pay 0123 , 456 , 789 gtb",
		"pay (0123) 456-789 gtb",
		"pay 0123/456/789 gtb",
		"pay 0123  -  456  -  789 gtb",
		"pay ０１２３４５６７８９ gtb",
		"pay 0,123,456,789 gtb",
		"call 08031234567",
	} {
		m := Read(text, Options{}).Mask()
		if digitRunRe.MatchString(strings.NewReplacer("10 digits", "", "11 digits", "").Replace(m.Text)) {
			t.Errorf("%q: masked as %q", text, m.Text)
		}
		if len(m.Numbers) == 0 {
			t.Errorf("%q: nothing masked", text)
		}
	}
	if m := Read("call 08031234567", Options{}).Mask(); m.Text != "call [PHONE_1]" {
		t.Errorf("a phone alone: %q", m.Text)
	}
	// Money stays for the model to read.
	for text, want := range map[string]string{
		"send ₦ 45 000 000 to 0123456789 gtb": "45 000 000",
		"send N45000000 to 0123456789 gtb":    "N45000000",
		"send 45,000,000 to 0123456789 gtb":   "45,000,000",
	} {
		m := Read(text, Options{}).Mask()
		if !strings.Contains(m.Text, want) || strings.Contains(m.Text, "0123456789") {
			t.Errorf("%q: masked as %q", text, m.Text)
		}
	}
	// A date is not a long number.
	if m := Read("pay 0123456789 gtb on 12/05/2026", Options{}).Mask(); !strings.Contains(m.Text, "12/05/2026") {
		t.Errorf("a date: %q", m.Text)
	}
}

// A placeholder the model cut short is still the number; one that is not
// the mask's is never left for a person to read.
func TestUnmaskShortened(t *testing.T) {
	m := Read("pay 0123456789 gtb, call 08031234567", Options{}).Mask()
	for _, s := range []string{"[NUMBER_1 (10 digits)]", "[NUMBER_1]", "NUMBER_1 (10 digits)", "NUMBER_1", "[NUMBER_1 (10 digit)]"} {
		if got, ok := m.Unmasked(s); got != "0123456789" || !ok {
			t.Errorf("%q: %q %v", s, got, ok)
		}
	}
	if got := m.Unmask("call PHONE_1 now"); got != "call 08031234567 now" {
		t.Errorf("phone: %q", got)
	}
	if got, ok := m.Unmasked("pay [NUMBER_2] gtb"); ok || strings.Contains(got, "NUMBER") {
		t.Errorf("unknown placeholder: %q %v", got, ok)
	}
	if m.Kinds["[NUMBER_1 (10 digits)]"] != KindAccount || m.Kinds["[PHONE_1]"] != KindPhone {
		t.Errorf("kinds: %v", m.Kinds)
	}
	a := Read("send 5k to 0123456789 gtb", Options{})
	r := a.Fill(PayAccount)
	r.Values = map[string]Value{}
	for _, said := range []string{"[NUMBER_1]", "NUMBER_1 (10 digits)"} {
		got, err := a.Ground(PayAccount, r, answer(t, map[string]string{"account_number": said}), a.Mask())
		if err != nil || got.Get("account_number") != "0123456789" {
			t.Errorf("%q: %+v %v", said, got.Values["account_number"], err)
		}
	}
}

func answer(t *testing.T, values map[string]string) *ai.Response {
	t.Helper()
	b, err := json.Marshal(Answer{Fits: true, Values: values})
	if err != nil {
		t.Fatal(err)
	}
	return &ai.Response{JSON: b}
}

// A model's value is held to the message: no greeting for a name, no
// everyday word for a bank, no word of paying for what it is for.
func TestModelValuesChecked(t *testing.T) {
	name := Field{Name: "name", Kind: KindName}
	for text, said := range map[string]string{
		"Good Morning, 0123456789 gtb or zenith": "Good Morning",
		"abeg 0123456789 gtb":                    "abeg",
		"Oga, 0123456789 gtb":                    "Oga",
		"Thank You Sir 0123456789 gtb":           "Thank You Sir",
	} {
		if v, ok := Read(text, Options{}).Check(name, said); ok {
			t.Errorf("%q: name %q taken: %+v", text, said, v)
		}
	}
	if _, ok := Read("0123456789 gtb Chidi Okeke", Options{}).Check(name, "Chidi Okeke"); !ok {
		t.Error("a name refused")
	}
	bank := Field{Name: "bank", Kind: KindBank}
	a := Read("I dont have access to my app, send 5k to 0123456789 chidi", Options{})
	for _, said := range []string{"access", "Access Bank", "Access"} {
		if v, ok := a.Check(bank, said); ok {
			t.Errorf("bank %q taken: %+v", said, v)
		}
	}
	if _, ok := Read("0123456789 access chidi", Options{}).Check(bank, "access"); !ok {
		t.Error("access beside the number refused")
	}
	purpose := Field{Name: "purpose", Kind: KindPurpose}
	a = Read("pay 0123456789 gtb 5k for rent", Options{})
	for _, said := range []string{"pay", "Pay", "send it"} {
		if _, ok := a.Check(purpose, said); ok {
			t.Errorf("purpose %q taken", said)
		}
	}
	if _, ok := a.Check(purpose, "rent"); !ok {
		t.Error("purpose rent refused")
	}
	amount := Field{Name: "amount", Kind: KindAmount}
	for _, text := range []string{"send ₦ 45 000 000 to 0123456789 gtb", "send N45000000 to 0123456789 gtb"} {
		if v, ok := Read(text, Options{}).Check(amount, "₦45,000,000"); !ok || v.Kobo != 4500000000 {
			t.Errorf("%q: amount %+v %v", text, v, ok)
		}
	}
}

// Free text a model read is held to the message's words.
func TestHolds(t *testing.T) {
	a := Read("remind Ada to bring the blue fabric tomorrow, ref 0123456789", Options{})
	for s, want := range map[string]bool{
		"bring the blue fabric": true,
		"bring the blue fabrik": true,
		"0123456789":            true,
		"bring the red fabric":  false,
		"[NUMBER_1]":            false,
		"":                      false,
	} {
		if got := a.Holds(s); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
}

func TestReadingFixes(t *testing.T) {
	// Two accounts the words do not tell apart: in doubt, the model asked.
	r := ReadPayment("send 5k to 0123456789 or 0987654321 gtb", Options{})
	if !slices.Contains(r.Unsure, "account_number") || !r.AskModel {
		t.Errorf("two accounts: unsure %v, ask %v, confidence %v", r.Unsure, r.AskModel, r.Confidence)
	}
	// A label on one tells them apart.
	r = ReadPayment("Account Number: 0123456789\nGTB\nOld one was 0987654321", Options{})
	if r.Get("account_number") != "0123456789" {
		t.Errorf("labelled: %+v", r.Values["account_number"])
	}
	for text, want := range map[string]int64{
		"send ₦45 000.50 to 0123456789 gtb": 4500050,
		"send ₦45 000 to 0123456789 gtb":    4500000,
	} {
		if got := ReadPayment(text, Options{}).Values["amount"].Kobo; got != want {
			t.Errorf("%q: amount %d, want %d", text, got, want)
		}
	}
	if got := Read("Chidi GTB 0123456789 45 000", Options{Paying: true}).Fill(PayAccount); got.Values["amount"].Kobo != 4500000 {
		t.Errorf("a list's line: %+v", got.Values["amount"])
	}
	for text, bank := range map[string]string{
		"acct0123456789 gtb":   "Guaranty Trust Bank",
		"a/c0123456789 access": "Access Bank",
		"pay ０１２３４５６７８９ gtb":   "Guaranty Trust Bank",
	} {
		r := ReadPayment(text, Options{})
		if r.Get("account_number") != "0123456789" || r.Get("bank") != bank {
			t.Errorf("%q: %v", text, Got(r))
		}
	}
	// A code stays a code.
	if r := ReadPayment("FT2611305566 Chidi GTB 5000", Options{}); r.Get("account_number") != "" {
		t.Errorf("a code read as an account: %v", Got(r))
	}
}

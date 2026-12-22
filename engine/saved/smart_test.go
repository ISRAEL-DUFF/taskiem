package saved

import (
	"slices"
	"testing"
)

func smartParts() []Part {
	return []Part{
		{ID: "a", Name: "adeyemi-gtb", Kind: KindBankAccount, Label: "GTB", Main: true, Details: map[string]any{"bank_name": "Guaranty Trust Bank", "last4": "6789"}},
		{ID: "b", Name: "adeyemi-opay", Kind: KindBankAccount, Label: "Opay", Details: map[string]any{"bank_name": "OPay", "last4": "5485"}},
		{ID: "c", Name: "adeyemi-phone", Kind: KindPerson, Label: "MTN", Main: true, Details: map[string]any{"phone": "+2348031234567", "address": "4 Allen Avenue, Ikeja"}},
		{ID: "d", Name: "adeyemi-office", Kind: KindPlace, Label: "office", Details: map[string]any{"line": "12 Admiralty Way"}},
	}
}

// The part a request needs: the one said or hinted, the only one; two or
// more that fit, none said: asked, never the main one taken in silence.
func TestPick(t *testing.T) {
	ps := smartParts()
	for _, c := range []struct {
		need, words string
		want        string
		choices     int
	}{
		{NeedAccount, "send 20k to @adeyemi", "", 2},                  // two accounts, none said: asked
		{NeedAccount, "send 20k to @adeyemi opay", "b", 0},            // a label said
		{NeedAccount, "send 20k to @adeyemi ending 5485", "b", 0},     // last digits
		{NeedAccount, "send 20k to @adeyemi for opay charges", "", 2}, // a label not after the name names none: asked
		{NeedAccount, "send 20k to his opay", "b", 0},                 // after "his"
		{NeedAccount, "send 20k to @adeyemi's opay", "b", 0},
		{NeedAccount, "send 20k to his opay or his gtb", "", 2}, // two said: asked
		{NeedPhone, "recharge the 0803 number of @adeyemi", "c", 0},
		{NeedPhone, "recharge @adeyemi", "c", 0},  // the only phone
		{NeedPlace, "deliver to @adeyemi", "", 2}, // his address and the office, no main place: asked
		{NeedPlace, "deliver to @adeyemi office", "d", 0},
		{NeedPerson, "invoice @adeyemi", "c", 0},
	} {
		got := Pick(ps, c.need, "adeyemi", c.words)
		switch {
		case c.want != "" && (got.Part == nil || got.Part.ID != c.want):
			t.Errorf("%s %q: %+v, want %s", c.need, c.words, got, c.want)
		case c.want == "" && (got.Part != nil || len(got.Choices) != c.choices):
			t.Errorf("%s %q: %+v, want %d choices", c.need, c.words, got, c.choices)
		}
	}
	// None of the kind.
	if got := Pick(ps[:2], NeedPlace, "adeyemi", "deliver to @adeyemi"); got.Part != nil || len(got.Choices) != 0 {
		t.Errorf("none: %+v", got)
	}
	// Two accounts, no main one: asked.
	two := []Part{ps[1], {ID: "e", Kind: KindBankAccount, Label: "Access", Details: map[string]any{"last4": "1111"}}}
	if got := Pick(two, NeedAccount, "adeyemi", "pay @adeyemi"); got.Part != nil || len(got.Choices) != 2 {
		t.Errorf("no main: %+v", got)
	}
	// Two phones, none said or hinted: asked, the main one never taken.
	phones := []Part{ps[2], {ID: "f", Kind: KindProviderAccount, Label: "Glo", Main: true, Details: map[string]any{"type": "phone", "number": "09051234567"}}}
	if got := Pick(phones, NeedPhone, "adeyemi", "recharge @adeyemi"); got.Part != nil || len(got.Choices) != 2 {
		t.Errorf("two phones: %+v", got)
	}
	// What the request points to: an MTN recharge, two phones.
	if got := PickFor(phones, Ask{Need: NeedPhone, Name: "adeyemi", Words: "recharge @adeyemi", Prefer: func(p Part) bool { return p.Label == "MTN" }}); got.Part == nil || got.Part.ID != "c" {
		t.Errorf("prefer: %+v", got)
	}
}

func TestLabelsAndNetworks(t *testing.T) {
	for _, c := range []struct {
		kind, title string
		d           map[string]any
		want        string
	}{
		{KindBankAccount, "Adeyemi", map[string]any{"bank_name": "Guaranty Trust Bank"}, "GTB"},
		{KindBankAccount, "Adeyemi", map[string]any{"bank_name": "Providus Bank"}, "Providus"},
		{KindPerson, "Adeyemi", map[string]any{"phone": "+2348031234567"}, "MTN"},
		{KindPerson, "Adeyemi", map[string]any{"phone": "+2348021234567"}, "Airtel"},
		{KindPerson, "Adeyemi", map[string]any{"email": "a@b.ng"}, "details"},
		{KindPlace, "Lekki office", map[string]any{}, "Lekki office"},
		{KindPlace, "Home", map[string]any{"default": true}, "home"},
	} {
		if got := Label(c.kind, c.title, c.d); got != c.want {
			t.Errorf("%s %v: %q, want %q", c.kind, c.d, got, c.want)
		}
	}
	if LabelName("Lekki office") != "lekki-office" || LabelName("GTB") != "gtb" {
		t.Error("label names")
	}
	if Network("0905 123 4567") != "Glo" || Network("09091234567") != "9mobile" || Network("12345") != "" {
		t.Error("networks")
	}
}

// A network's prefixes, by its name or a biller's (the app picks a
// number's network by them).
func TestNetworkPrefixes(t *testing.T) {
	mtn := NetworkPrefixes("MTN Airtime")
	if !slices.Contains(mtn, "0803") || !slices.Contains(mtn, "07025") {
		t.Fatalf("MTN: %v", mtn)
	}
	for _, p := range mtn {
		if Network(p+"1234567"[:11-len(p)]) != "MTN" {
			t.Fatalf("%s is not MTN's", p)
		}
	}
	if g := NetworkPrefixes("glo"); len(g) != 7 {
		t.Fatalf("Glo: %v", g)
	}
	if NetworkPrefixes("Ikeja Electric") != nil || NetworkPrefixes("DStv") != nil {
		t.Fatal("prefixes for a biller that is not a phone network")
	}
}

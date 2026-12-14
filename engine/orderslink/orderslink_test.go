package orderslink

import (
	"testing"

	"github.com/google/uuid"
)

func TestTokensNamesAndHints(t *testing.T) {
	a, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewToken()
	if !TokenRe.MatchString(a) || a == b || len(TokenHash(a)) != 32 || string(TokenHash(a)) == string(TokenHash(b)) {
		t.Fatalf("tokens %q %q", a, b)
	}
	// Not a family link's (32) nor an invoice page's.
	if TokenRe.MatchString("abcdefghijklmnopqrstuvwxyz012345") {
		t.Fatal("a 32-character token is not a link's")
	}
	for in, want := range map[string]string{"Chidi Okafor": "Chidi O.", "chidi": "chidi", "  Ada  Bello  Eze ": "Ada E.", "": "", "Ade 'Tunde": "Ade T."} {
		if got := ShortName(in); got != want {
			t.Errorf("ShortName(%q) = %q, want %q", in, got, want)
		}
	}
	if Hint(WhatsApp, "+2348031112222") != "2222" || Hint(Telegram, "tg:12345678") != "" || Hint(SMS, "+234") != "" {
		t.Fatal("hints")
	}
	s := Sale{Ordered: true, Steps: []Step{{Doc: &Doc{What: "receipt/" + uuid.Nil.String()}}}}
	if !s.Has("all") || !s.Has("order") || !s.Has("receipt/"+uuid.Nil.String()) || s.Has("credit/"+uuid.Nil.String()) || (Sale{}).Has("order") {
		t.Fatal("Has")
	}
	if !WhatRe.MatchString("invoice/"+uuid.NewString()) || WhatRe.MatchString("invoice/../x") || WhatRe.MatchString("pdf") {
		t.Fatal("WhatRe")
	}
}

func TestTokenShape(t *testing.T) {
	tok, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if !TokenShape(tok) {
		t.Fatalf("a new token %q is not of its own shape", tok)
	}
	for _, bad := range []string{"", tok[:26], tok + "a", "/evil.example.com/aaaaaaaaaa", "aaaaaaaaaaaaaaaaaaaaaaaaa%2", `aaaaaaaaaaaaaaaaaaaaaaaaa\a`} {
		if TokenShape(bad) {
			t.Errorf("%q passed as a token", bad)
		}
	}
}

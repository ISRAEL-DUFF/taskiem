package bizapps_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

func pinDoc(t *testing.T) (*bizapps.Document, *ecdh.PrivateKey) {
	t.Helper()
	own, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &bizapps.Document{App: bizapps.Version, Handle: "gorro", Name: "Gorro", About: "Savings", Connection: &bizapps.Connection{URL: "https://api.gorro.example/t"},
		Commands: []bizapps.Command{{Name: "withdraw", About: "Take money out"}, {Name: "reset", About: "A new PIN"}}, Help: bizapps.Help{Phone: "+2348031234567"},
		Pin: &bizapps.Pin{Why: "To take money out", Digits: 4, Key: bizapps.PinKeyOf(own.PublicKey()), Forgot: &bizapps.Forgot{Command: "reset"}}, Accounts: true, Pays: true}, own
}

// The company's PIN opens at the company, for that request, and nowhere
// else.
func TestPINLocked(t *testing.T) {
	d, own := pinDoc(t)
	if p := d.Problems(); len(p) > 0 {
		t.Fatal(p)
	}
	id := uuid.Must(uuid.NewV7())
	req := bizapps.TurnID(id, false, 2)
	jwe, err := bizapps.LockPIN("4821", d.Pin.Key, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := bizapps.CheckPIN(jwe, d.Pin.Key, req); err != nil {
		t.Fatal(err)
	}
	if pin, err := bizapps.OpenPIN(jwe, own, req); err != nil || pin != "4821" {
		t.Fatalf("%q %v", pin, err)
	}
	other, _ := pinDoc(t)
	for name, err := range map[string]error{
		"another request":    bizapps.CheckPIN(jwe, d.Pin.Key, bizapps.TurnID(id, false, 3)),
		"another company":    bizapps.CheckPIN(jwe, other.Pin.Key, req),
		"in the clear":       bizapps.CheckPIN("4821", d.Pin.Key, req),
		"opened for another": func() error { _, err := bizapps.OpenPIN(jwe, own, bizapps.TurnID(id, false, 3)); return err }(),
	} {
		if !errors.Is(err, bizapps.ErrPIN) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got, ok := bizapps.ParseRequestID(req); !ok || got != id {
		t.Fatalf("%s: %v", req, got)
	}
}

func TestPINInDocument(t *testing.T) {
	for want, change := range map[string]func(p *bizapps.Pin){
		"/pin/digits":         func(p *bizapps.Pin) { p.Digits = 3 },
		"/pin/key":            func(p *bizapps.Pin) { p.Key.X = "AAAA" },
		"/pin/why":            func(p *bizapps.Pin) { p.Why = "" },
		"/pin/forgot":         func(p *bizapps.Pin) { p.Forgot.Link = "https://gorro.example" },
		"/pin/forgot/command": func(p *bizapps.Pin) { p.Forgot.Command = "nothing" },
	} {
		d, _ := pinDoc(t)
		change(d.Pin)
		if p := d.Problems(); len(p) != 1 || p[0].Path != want {
			t.Errorf("%s: %v", want, p)
		}
	}
}

func TestRepliesThatGoOn(t *testing.T) {
	d, _ := pinDoc(t)
	bare := *d
	bare.Pin, bare.Pays = nil, false
	for _, c := range []struct {
		name, body, wrong string
		doc               *bizapps.Document
		good              func(r bizapps.Reply) bool
	}{
		{name: "choices", body: `{"ask":{"text":"Which savings?","field":{"name":"from","choices":[{"value":"rent","label":"Rent","sub":"₦40,000","note":"₦50 fee"},{"value":"any","label":"Everyday"}]}}}`,
			good: func(r bizapps.Reply) bool {
				return r.Ask != nil && !r.Ends() && len(r.Ask.Field.Problems("rent")) == 0 && len(r.Ask.Field.Problems("car")) == 1 && r.Ask.Field.Said("any") == "Everyday"
			}},
		{name: "typed", body: `{"ask":{"text":"How much?","field":{"name":"amount","schema":{"type":"number","minimum":100}}}}`,
			good: func(r bizapps.Reply) bool {
				return r.Ask != nil && r.Ask.Field.Form() != nil && len(r.Ask.Field.Problems(500.0)) == 0 && len(r.Ask.Field.Problems(5.0)) == 1 && r.Ask.Field.Said(1000000.0) == "1000000"
			}},
		{name: "money typed", body: `{"ask":{"text":"How much?","field":{"name":"amount","schema":{"type":"number","x-form":{"unit":"naira"}}}}}`,
			good: func(r bizapps.Reply) bool {
				return r.Ask != nil && r.Ask.Field.Said(1500000.5) == "₦1,500,000.50"
			}},
		{name: "a secret asked", body: `{"ask":{"text":"What is your PIN?","field":{"name":"p","schema":{"type":"string"}}}}`, wrong: "asks the person for a PIN"},
		{name: "nothing to choose", body: `{"ask":{"text":"Which?","field":{"name":"from"}}}`, wrong: "neither choices nor a schema"},
		{name: "customer", body: `{"ask":{"text":"Who?","field":{"name":"customer","schema":{"type":"string"}}}}`, wrong: "cannot be a field's name"},
		{name: "pin", body: `{"pin":{"for":"Withdraw ₦5,000","pairs":[{"label":"From","value":"Everyday"}]}}`, good: func(r bizapps.Reply) bool { return r.Pin != nil && len(r.Pin.Pairs) == 1 }},
		{name: "wrong pin", body: `{"pin":{"error":"wrong","tries_left":2}}`, good: func(r bizapps.Reply) bool { return r.Pin != nil && *r.Pin.TriesLeft == 2 }},
		{name: "none left", body: `{"pin":{"error":"wrong","tries_left":0}}`, wrong: "answer sorry"},
		{name: "no pin in the app", body: `{"pin":{"for":"Withdraw"}}`, doc: &bare, wrong: "does not say it has one"},
		{name: "wait", body: `{"wait":{"text":"Looking for a rider","for":"20m"}}`, good: func(r bizapps.Reply) bool {
			now := time.Now()
			return r.Wait != nil && r.Wait.Until(now).Equal(now.Add(20*time.Minute))
		}},
		{name: "wait a week", body: `{"wait":{"text":"Looking","for":"168h"}}`, wrong: "from a minute to a day"},
		{name: "link", body: `{"link":true}`, good: func(r bizapps.Reply) bool { return r.Link && !r.Ends() }},
		{name: "pay", body: `{"pay":{"amount_kobo":500000,"for":"Rent savings","ref":"sv_201","wait":"3h"}}`, good: func(r bizapps.Reply) bool { return r.Pay != nil && !r.Ends() && r.Pay.Ref == "sv_201" }},
		{name: "pay, and what it does", body: `{"pay":{"amount_kobo":500000,"for":"Rent savings","ref":"sv_201"},"answer":{"type":"text","text":"Into Rent"}}`, good: func(r bizapps.Reply) bool { return r.Pay != nil && r.Answer != nil }},
		{name: "pay nothing", body: `{"pay":{"amount_kobo":50,"for":"Rent","ref":"a"}}`, wrong: "in kobo"},
		{name: "pay for what", body: `{"pay":{"amount_kobo":500,"ref":"a"}}`, wrong: "pay.for is empty"},
		{name: "pay with no number", body: `{"pay":{"amount_kobo":500,"for":"Rent"}}`, wrong: "your own number"},
		{name: "pay too long", body: `{"pay":{"amount_kobo":500,"for":"Rent","ref":"a","wait":"30h"}}`, wrong: "to a day"},
		{name: "pay and no", body: `{"pay":{"amount_kobo":500,"for":"Rent","ref":"a"},"sorry":{"text":"No"}}`, wrong: "together"},
		{name: "no pay in the app", body: `{"pay":{"amount_kobo":500,"for":"Rent","ref":"a"}}`, doc: &bare, wrong: "does not say it does"},
	} {
		doc := c.doc
		if doc == nil {
			doc = d
		}
		r, err := bizapps.ReadReply([]byte(c.body), doc, nil)
		switch {
		case c.wrong != "" && (err == nil || !strings.Contains(err.Error(), c.wrong)):
			t.Errorf("%s: %v", c.name, err)
		case c.wrong == "" && (err != nil || !c.good(r)):
			t.Errorf("%s: %+v %v", c.name, r, err)
		}
		if err == nil {
			// Kept and read again, it is the same.
			raw, _ := json.Marshal(r)
			var again bizapps.Reply
			if json.Unmarshal(raw, &again) != nil || string(again.Canonical()) != string(r.Canonical()) {
				t.Errorf("%s: kept as %s", c.name, raw)
			}
		}
	}
	for body, ok := range map[string]bool{
		`{"link":{"sent_to":"t•••@gmail.com","pairs":[{"label":"Account","value":"GR••• 4471"}]}}`: true,
		`{"link":{"error":"wrong","tries_left":1}}`:                                                true, `{"account":"GR4471"}`: true, `{"sorry":{"text":"No account"}}`: true,
		`{"account":"<b>"}`: false, `{"answer":{"type":"text","text":"Hi"}}`: false, `{"link":{}}`: false,
	} {
		if _, err := bizapps.ReadLink([]byte(body), d, nil); (err == nil) != ok {
			t.Errorf("%s: %v", body, err)
		}
	}
}

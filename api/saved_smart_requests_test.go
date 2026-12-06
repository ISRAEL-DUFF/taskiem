package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Smartos in requests (docs/spec/saved-smart-objects.md, phase 2): "send
// 20k to @adeyemi for baby snacks" prepares the payment to his main
// account, its card saying which ("@adeyemi GTB"); Change moves it to his
// other account, prepared again; two said asks which by a numbered list,
// answered "2"; the same part chosen twice is offered as the main one.
func TestSmartosInRequests(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.AccountRails = payRails{}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Guaranty Trust Bank", "code": "058"}, {"name": "OPay", "code": "999992"}}, nil
	}
	owner := w.tenant(t, "Ada Foods", "ada@smartpay.test")
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "Guaranty Trust Bank", "account_number": "0123456789"})
	owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"kind": "person", "title": "Adeyemi",
		"details": map[string]any{"phone": "08031234567", "address": "4 Allen Avenue, Ikeja", "birthday": "1990-05-12"}}})
	g := owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"title": "Adeyemi", "bank_name": "OPay", "account_number": "2222225485"}})
	var opay string
	for _, p := range g["saved"].(map[string]any)["parts"].([]any) {
		if p.(map[string]any)["label"] == "Opay" {
			opay = p.(map[string]any)["id"].(string)
		}
	}
	if opay == "" {
		t.Fatalf("grouped: %v", g)
	}

	latest := func() (string, string) {
		t.Helper()
		var id, last4 string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text, last4 FROM payments WHERE status = 'prepared' ORDER BY created_at DESC LIMIT 1`).Scan(&id, &last4); err != nil {
			t.Fatal(err)
		}
		return id, last4
	}

	// taken is the latest prepared payment's account and the Smarto's part
	// it was taken as ("GTB"), as its card shows them.
	taken := func() (string, string) {
		t.Helper()
		var last4, label string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT last4, smart_label FROM payments WHERE status = 'prepared' ORDER BY created_at DESC LIMIT 1`).Scan(&last4, &label); err != nil {
			t.Fatal(err)
		}
		return last4, label
	}

	// Nothing said: the main account, the card saying which.
	got := taskiemSays(t, owner, "send 20k to @adeyemi for baby snacks")
	if l4, label := taken(); l4 != "6789" || label != "GTB" || !strings.Contains(got, "••6789") {
		t.Fatalf("paid the main one: %q (%s %s)", got, l4, label)
	}
	id, last4 := latest()
	if last4 != "6789" {
		t.Fatalf("prepared to ••%s", last4)
	}
	ch := owner.must(200, "GET", "/v1/payments/"+id+"/choices", nil)
	if cs := ch["choices"].([]any); len(cs) != 2 || cs[0].(map[string]any)["taken"] != true {
		t.Fatalf("choices: %v", ch)
	}

	// Change: to his Opay, prepared again; the first let go.
	changed := owner.must(200, "POST", "/v1/payments/"+id+"/change", map[string]any{"saved_id": opay})
	x := changed["payment"].(map[string]any)
	// The card's words follow, in the person's language, kept so.
	if ct, _ := changed["card_text"].(string); !strings.Contains(ct, "••5485") || strings.Contains(ct, "6789") {
		t.Fatalf("the card's words: %v", changed["card_text"])
	}
	kept := ""
	for _, m := range owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if mm := m.(map[string]any); mm["kind"] == "pay_ready" && mm["payment"] == x["id"] {
			kept, _ = mm["text"].(string)
		}
	}
	if !strings.Contains(kept, "••5485") {
		t.Fatalf("the card kept: %q", kept)
	}
	if x["account"] != "••5485" || x["smart"].(map[string]any)["label"] != "Opay" || x["id"] == id {
		t.Fatalf("changed: %v", x)
	}
	if was := owner.must(200, "GET", "/v1/payments/"+id, nil); stringOf(was) == "" || !strings.Contains(stringOf(was), "cancelled") {
		t.Fatalf("the first: %v", was)
	}
	// Only one of its own accounts.
	other := owner.must(201, "POST", "/v1/saved", map[string]any{"name": "bola", "title": "Bola", "bank_name": "Guaranty Trust Bank", "account_number": "0123456700"})["saved"].(map[string]any)
	owner.must(400, "POST", "/v1/payments/"+x["id"].(string)+"/change", map[string]any{"saved_id": other["id"]})

	// A label said, its card says so.
	if got := taskiemSays(t, owner, "send 5k to @adeyemi opay"); !strings.Contains(got, "••5485") {
		t.Fatalf("said: %q", got)
	}
	// A label not after the name says nothing: the main one.
	if got := taskiemSays(t, owner, "send 5k to @adeyemi for opay charges"); !strings.Contains(got, "••6789") {
		t.Fatalf("not said: %q", got)
	}

	// Two said: asked which, answered by number.
	got = taskiemSays(t, owner, "send 3k to @adeyemi's gtb or his opay")
	if !strings.Contains(got, "Which account for @adeyemi?") || !strings.Contains(got, "1. GTB") || !strings.Contains(got, "2. Opay") {
		t.Fatalf("which: %q", got)
	}
	got = taskiemSays(t, owner, "2")
	if !strings.Contains(got, "••5485") {
		t.Fatalf("answered 2: %q", got)
	}
	// Opay chosen twice (said, then answered): offered as the main one.
	if !strings.Contains(got, "You chose Opay for @adeyemi twice") {
		t.Fatalf("main offered: %q", got)
	}
	var yes map[string]any
	msgs := owner.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any)
	for _, m := range msgs {
		for _, b := range asSlice(m.(map[string]any)["buttons"]) {
			if bb := b.(map[string]any); strings.HasPrefix(stringOf(bb["id"]), "smain:yes:") {
				yes = bb
			}
		}
	}
	if yes == nil {
		t.Fatalf("no Yes on the offer: %v", msgs)
	}
	done := owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"reply": yes["id"], "text": yes["title"]})["messages"].([]any)
	if !strings.Contains(stringOf(done), "Opay is @adeyemi's main one now") {
		t.Fatalf("made main: %v", done)
	}
	if got := taskiemSays(t, owner, "send 1k to @adeyemi"); !strings.Contains(got, "••5485") {
		t.Fatalf("the new main one: %q", got)
	}

	// A question about a part's field: the one said, else each that has it,
	// masked.
	got = taskiemSays(t, owner, "what's @adeyemi's opay account number?")
	if !strings.Contains(got, "@adeyemi-opay") || !strings.Contains(got, "••5485") || strings.Contains(got, "6789") {
		t.Fatalf("the one said: %q", got)
	}
	got = taskiemSays(t, owner, "what's @adeyemi's account number?")
	if !strings.Contains(got, "••5485") || !strings.Contains(got, "••6789") {
		t.Fatalf("both: %q", got)
	}
	if got = taskiemSays(t, owner, "what's @adeyemi's phone?"); !strings.Contains(got, "4567") || strings.Contains(got, "08031234567") {
		t.Fatalf("his phone: %q", got)
	}
	// A reminder of his birthday: his person part's.
	if got = taskiemSays(t, owner, "remind me of @adeyemi's birthday"); !strings.Contains(strings.ToLower(got), "birthday") || strings.Contains(got, "has no") {
		t.Fatalf("his birthday: %q", got)
	}
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}

package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Smartos (docs/spec/saved-smart-objects.md, phase 1): saving a phone as
// @adeyemi when an account is @adeyemi already offers to group them; on
// grouping, the account is @adeyemi-gtb, the phone @adeyemi-mtn, and
// @adeyemi a Smarto that lists both, masked. A payment to @adeyemi pays
// its main account, one said by label pays that one; the words group,
// add, remove and ungroup; the last part left takes the name back.
func TestSmartos(t *testing.T) {
	w := newWAWorld(t)
	w.srv.AccountRails = payRails{}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Guaranty Trust Bank", "code": "058"}, {"name": "Access Bank", "code": "044"}}, nil
	}
	owner := w.tenant(t, "Ada Foods", "ada@smart.test")
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "Guaranty Trust Bank", "account_number": "0123456789"})

	// The name taken: offered to group.
	phone := map[string]any{"kind": "person", "name": "adeyemi", "title": "Adeyemi", "details": map[string]any{"phone": "08031234567"}}
	e := owner.must(409, "POST", "/v1/saved", phone)
	offer, _ := e["group_offer"].(map[string]any)
	if e["name_taken"] != true || offer == nil || offer["holder_name"] != "adeyemi-gtb" || offer["new_name"] != "adeyemi-mtn" {
		t.Fatalf("offer: %v", e)
	}
	g := owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "adeyemi", "saved": phone})["saved"].(map[string]any)
	parts, _ := g["parts"].([]any)
	if g["kind"] != "smart" || g["name"] != "adeyemi" || len(parts) != 2 {
		t.Fatalf("grouped: %v", g)
	}
	p0, p1 := parts[0].(map[string]any), parts[1].(map[string]any)
	if p0["name"] != "adeyemi-gtb" || p0["label"] != "GTB" || p0["main"] != true || p1["name"] != "adeyemi-mtn" || p1["label"] != "MTN" {
		t.Fatalf("parts: %v", parts)
	}
	if strings.Contains(stringOf(g), "0123456789") || strings.Contains(stringOf(g), "08031234567") {
		t.Fatalf("in full: %v", g)
	}

	// @adeyemi alone lists both, masked.
	got := taskiemSays(t, owner, "@adeyemi")
	for _, want := range []string{"GTB:", "@adeyemi-gtb", "MTN:", "@adeyemi-mtn"} {
		if !strings.Contains(got, want) {
			t.Fatalf("@adeyemi: %q lacks %q", got, want)
		}
	}
	if strings.Contains(got, "0123456789") || strings.Contains(got, "08031234567") {
		t.Fatalf("@adeyemi in full: %q", got)
	}

	// What a need takes from it.
	picked := func(q string) string {
		t.Helper()
		m := owner.must(200, "GET", "/v1/saved/resolve?name=adeyemi&"+q, nil)["matches"].([]any)
		if len(m) != 1 {
			t.Fatalf("resolve %s: %v", q, m)
		}
		if p, ok := m[0].(map[string]any)["picked"].(map[string]any); ok {
			return p["name"].(string)
		}
		return ""
	}
	if p := picked("need=account"); p != "adeyemi-gtb" {
		t.Fatalf("account: %q", p)
	}
	if p := picked("need=phone"); p != "adeyemi-mtn" {
		t.Fatalf("phone: %q", p)
	}
	if p := picked("need=place"); p != "" {
		t.Fatalf("place: %q", p)
	}

	// Airtime to the group: its phone, never asked which part (the
	// founder's "Recharge @israel 100 airtime MTN" goes through the model,
	// evals/understanding/chat/real.jsonl).
	if got := taskiemSays(t, owner, "recharge 100 MTN to @adeyemi"); strings.Contains(got, "Which") || !strings.Contains(got, "MTN") || !strings.Contains(got, "4567") {
		t.Fatalf("airtime to the group: %q", got)
	}
	taskiemSays(t, owner, "cancel")

	// Paid: its main account.
	pay := owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "@adeyemi", "amount_kobo": 2000000, "purpose": "delivery"})["payment"].(map[string]any)
	if pay["account"] != "••6789" {
		t.Fatalf("paid: %v", pay)
	}

	// A second account in words: grouped on Save; the one said by its label
	// is paid.
	if got := taskiemSays(t, owner, "save @adeyemi: Access Bank 2222222222"); !strings.Contains(got, "group them under @adeyemi") {
		t.Fatalf("save in words: %q", got)
	}
	if got := taskiemSays(t, owner, "yes"); !strings.Contains(got, "Grouped under @adeyemi") || !strings.Contains(got, "@adeyemi-access (Access)") {
		t.Fatalf("grouped in words: %q", got)
	}
	// Two accounts, none said: none picked, asked (the main one is never
	// taken in silence).
	if p := picked("need=account"); p != "" {
		t.Fatalf("two accounts, none said: %q", p)
	}
	if p := picked("need=account&words=" + "@adeyemi%20access"); p != "adeyemi-access" {
		t.Fatalf("said: %q", p)
	}
	pay = owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "adeyemi", "payee_words": "@adeyemi access", "amount_kobo": 2000000, "purpose": "delivery"})["payment"].(map[string]any)
	if pay["account"] != "••2222" {
		t.Fatalf("paid the one said: %v", pay)
	}

	// Staff who may only use them are told whose they are, and change none.
	clerk := w.member(t, owner, "clerk@smart.test", "shift_manager")
	if got := taskiemSays(t, clerk, "make @adeyemi-access main"); !strings.Contains(got, "Those are Ada Foods's saved things. Only its owners and admins change them.") {
		t.Fatalf("staff change a business's: %q", got)
	}
	// Made main in words.
	if got := taskiemSays(t, owner, "make @adeyemi-access main"); !strings.Contains(got, "Done") {
		t.Fatalf("main: %q", got)
	}
	// Made main: still asked between two (main decides nothing now).
	if p := picked("need=account"); p != "" {
		t.Fatalf("made main, still asked: %q", p)
	}

	// Removed in words, one by one: the last left is offered the name.
	if got := taskiemSays(t, owner, "remove @adeyemi-access from @adeyemi"); !strings.Contains(got, "Done") {
		t.Fatalf("remove: %q", got)
	}
	if p := picked("need=account"); p != "adeyemi-gtb" {
		t.Fatalf("main after removing: %q", p)
	}
	if got := taskiemSays(t, owner, "remove @adeyemi-mtn from @adeyemi"); !strings.Contains(got, "Only @adeyemi-gtb is left in @adeyemi") {
		t.Fatalf("name back asked: %q", got)
	}
	if got := taskiemSays(t, owner, "yes"); !strings.Contains(got, "@adeyemi-gtb is @adeyemi again") {
		t.Fatalf("name back: %q", got)
	}
	m := owner.must(200, "GET", "/v1/saved/resolve?name=adeyemi", nil)["matches"].([]any)
	if len(m) != 1 || m[0].(map[string]any)["kind"] != "bank_account" {
		t.Fatalf("@adeyemi again: %v", m)
	}

	// Grouped in words, then ungrouped: the parts stay.
	if got := taskiemSays(t, owner, "group @adeyemi and @adeyemi-mtn as @adeyemi"); !strings.Contains(got, "Grouped under @adeyemi") {
		t.Fatalf("group in words: %q", got)
	}
	if got := taskiemSays(t, owner, "ungroup @adeyemi"); !strings.Contains(got, "@adeyemi is ungrouped") {
		t.Fatalf("ungroup: %q", got)
	}
	l := owner.must(200, "GET", "/v1/saved", nil)["saved"].([]any)
	var names []string
	for _, x := range l {
		names = append(names, x.(map[string]any)["name"].(string))
	}
	if strings.Contains(strings.Join(names, ","), "smart") || len(l) != 3 {
		t.Fatalf("after ungrouping: %v", names)
	}

	// Made by the API; a part removed tells the name back.
	var ids []string
	for _, x := range l {
		if n := x.(map[string]any)["name"]; n == "adeyemi-gtb" || n == "adeyemi-mtn" {
			ids = append(ids, x.(map[string]any)["id"].(string))
		}
	}
	sm := owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "smart", "name": "ade", "title": "Ade",
		"parts": []map[string]any{{"id": ids[0]}, {"id": ids[1], "label": "Home phone"}}})["saved"].(map[string]any)
	if len(sm["parts"].([]any)) != 2 {
		t.Fatalf("made: %v", sm)
	}
	owner.must(400, "POST", "/v1/saved", map[string]any{"kind": "smart", "name": "ade2", "title": "Ade", "parts": []map[string]any{{"id": sm["id"]}}})
	back := owner.must(200, "DELETE", "/v1/saved/"+ids[1], nil)
	if nb, _ := back["name_back"].([]any); len(nb) != 1 || nb[0].(map[string]any)["name"] != "ade" {
		t.Fatalf("name back: %v", back)
	}
	owner.must(204, "POST", "/v1/saved/"+sm["id"].(string)+"/ungroup", map[string]any{"name_to": ids[0]})
	if m := owner.must(200, "GET", "/v1/saved/resolve?name=ade", nil)["matches"].([]any); len(m) != 1 || m[0].(map[string]any)["id"] != ids[0] {
		t.Fatalf("ade: %v", m)
	}

	// A person's own: their list shows their phone, a message never does.
	owner.must(201, "POST", "/v1/me/saved", map[string]any{"name": "tolu", "title": "Tolu", "bank_name": "Guaranty Trust Bank", "account_number": "0123456780"})
	owner.must(201, "POST", "/v1/me/saved/group", map[string]any{"name": "tolu", "saved": map[string]any{"kind": "person", "title": "Tolu", "details": map[string]any{"phone": "08021234567"}}})
	if got := taskiemSays(t, owner, "@tolu"); !strings.Contains(got, "@tolu-airtel") || strings.Contains(got, "08021234567") || strings.Contains(got, "2348021234567") {
		t.Fatalf("@tolu: %q", got)
	}
}

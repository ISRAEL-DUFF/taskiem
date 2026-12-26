package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// namedRails is payRails whose bank names each account by its number.
type namedRails struct {
	payRails
	names map[string]string
}

func (n namedRails) Call(_ context.Context, _ uuid.UUID, _ invoicing.Rail, capability string, in map[string]any, _ effects.KeyInput) (map[string]any, error) {
	if capability == "resolve_account" {
		if name, ok := n.names[stringOf(in["account_number"])]; ok {
			return map[string]any{"account_name": name}, nil
		}
		return map[string]any{"account_name": "BAYO RICE MILLS"}, nil
	}
	return map[string]any{}, nil
}

func suggestionsOf(t *testing.T, c *client, path string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, x := range c.must(200, "GET", path, nil)["suggestions"].([]any) {
		out = append(out, x.(map[string]any))
	}
	return out
}

func partNames(v map[string]any) []string {
	var out []string
	for _, p := range asSlice(v["parts"]) {
		out = append(out, stringOf(p.(map[string]any)["name"])+"/"+stringOf(p.(map[string]any)["label"]))
	}
	return out
}

// Smartos phase 4, suggestions (docs/spec/saved-smart-objects.md, "As
// built: phase 4"): a business's saved things whose titles name the same
// person are offered for grouping; two people of one first name are not;
// Not now is remembered; Group makes the Smarto (only the one that had the
// name renamed, as §5.1; every old @name still pays) or adds to the one
// there; a stale offer is refused; each is in the business's audit.
func TestSavedSuggestions(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.AccountRails = payRails{}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Guaranty Trust Bank", "code": "058"}, {"name": "Access Bank", "code": "044"}, {"name": "Wema Bank", "code": "035"}}, nil
	}
	owner := w.tenant(t, "Ada Foods", "ada@suggest.test")
	biz := tenantOf(t, owner)
	save := func(body map[string]any) {
		t.Helper()
		owner.must(201, "POST", "/v1/saved", body)
	}
	save(map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "Guaranty Trust Bank", "account_number": "0123456789"})
	save(map[string]any{"name": "ade-opay", "title": "Adeyemi Access", "bank_name": "Access Bank", "account_number": "2222222222"})
	save(map[string]any{"kind": "person", "name": "mum", "title": "Mum", "details": map[string]any{"phone": "08031234567"}})
	save(map[string]any{"kind": "place", "name": "mum-house", "title": "Mum home", "details": map[string]any{"line": "4 Allen Avenue", "area": "Ikeja"}})
	// Two people of one first name, and that name alone: never guessed.
	save(map[string]any{"name": "bola-okafor", "title": "Bola Okafor", "bank_name": "Access Bank", "account_number": "3333333333"})
	save(map[string]any{"name": "bola-musa", "title": "Bola Musa", "bank_name": "Access Bank", "account_number": "4444444444"})
	save(map[string]any{"kind": "person", "name": "bola", "title": "Bola", "details": map[string]any{"phone": "08051234567"}})
	// A place named first is a place, not a person.
	save(map[string]any{"kind": "place", "name": "office", "title": "Office (Lekki)", "details": map[string]any{"line": "1 Admiralty Way", "area": "Lekki"}})
	// The person's own (Mine) are never offered with the business's.
	owner.must(201, "POST", "/v1/me/saved", map[string]any{"name": "adeyemi-wema", "title": "Adeyemi Wema", "bank_name": "Wema Bank", "account_number": "5555555555"})

	sg := suggestionsOf(t, owner, "/v1/saved/suggestions")
	if len(sg) != 2 {
		t.Fatalf("suggestions: %v", sg)
	}
	ade, mum := sg[0], sg[1]
	if ade["name"] != "adeyemi" || ade["into"] != nil || len(asSlice(ade["things"])) != 2 ||
		ade["words"] != "Adeyemi Access and Adeyemi look like the same person. Group them under @adeyemi?" {
		t.Fatalf("adeyemi: %v", ade)
	}
	if mum["name"] != "mum" || mum["words"] != "Mum and Mum home look like the same person. Group them under @mum?" {
		t.Fatalf("mum: %v", mum)
	}
	if strings.Contains(stringOf(sg), "0123456789") || strings.Contains(stringOf(sg), "08031234567") {
		t.Fatalf("in full: %v", sg)
	}
	// Mine has one thing only: nothing offered there.
	if mine := suggestionsOf(t, owner, "/v1/me/saved/suggestions"); len(mine) != 0 {
		t.Fatalf("Mine: %v", mine)
	}

	// Not now: remembered, and asked again it changes nothing.
	owner.must(204, "POST", "/v1/saved/suggestions/dismiss", map[string]any{"key": mum["key"]})
	owner.must(204, "POST", "/v1/saved/suggestions/dismiss", map[string]any{"key": mum["key"]})
	if sg := suggestionsOf(t, owner, "/v1/saved/suggestions"); len(sg) != 1 || sg[0]["name"] != "adeyemi" {
		t.Fatalf("after Not now: %v", sg)
	}
	owner.must(400, "POST", "/v1/saved/suggestions/dismiss", map[string]any{"key": "nonsense"})

	// Group: @adeyemi is a Smarto now; only the one that had the name is
	// renamed, by its label (§5.1); the other keeps its own.
	g := owner.must(201, "POST", "/v1/saved/suggestions/group", map[string]any{"key": ade["key"]})["saved"].(map[string]any)
	if g["kind"] != "smart" || g["name"] != "adeyemi" || g["title"] != "Adeyemi" ||
		strings.Join(partNames(g), " ") != "adeyemi-gtb/GTB ade-opay/Access" {
		t.Fatalf("grouped: %v %v", g, partNames(g))
	}
	// Every old name still pays: @adeyemi asks which of its two accounts,
	// and pays the one named; @ade-opay its own (phase 4 review, bug 1).
	if e := owner.must(409, "POST", "/v1/payments", map[string]any{"payee": "@adeyemi", "amount_kobo": 100000, "purpose": "other"}); e["code"] != "which_account" {
		t.Fatalf("two accounts, none said: %v", e)
	}
	if pay := owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "@adeyemi", "payee_words": "@adeyemi gtb", "amount_kobo": 100000, "purpose": "other"})["payment"].(map[string]any); pay["account"] != "••6789" {
		t.Fatalf("paid by the old name: %v", pay)
	}
	if pay := owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "@ade-opay", "amount_kobo": 100000, "purpose": "other"})["payment"].(map[string]any); pay["account"] != "••2222" {
		t.Fatalf("paid by a part's old name: %v", pay)
	}
	// And in words, in the chat.
	if got := taskiemSays(t, owner, "send 2k to @ade-opay"); !strings.Contains(got, "••2222") {
		t.Fatalf("the chat, by a part's old name: %q", got)
	}
	// Done: offered no more; the same offer again is stale.
	if sg := suggestionsOf(t, owner, "/v1/saved/suggestions"); len(sg) != 0 {
		t.Fatalf("after grouping: %v", sg)
	}
	if e := owner.must(409, "POST", "/v1/saved/suggestions/group", map[string]any{"key": ade["key"]}); e["code"] != "changed" {
		t.Fatalf("stale: %v", e)
	}

	// A new one of his: offered into the Smarto there.
	save(map[string]any{"name": "yemi-wema", "title": "Adeyemi Wema", "bank_name": "Wema Bank", "account_number": "6666666666"})
	sg = suggestionsOf(t, owner, "/v1/saved/suggestions")
	if len(sg) != 1 || sg[0]["into"] == nil || sg[0]["words"] != "Adeyemi Wema looks like one of Adeyemi's. Add it to @adeyemi?" {
		t.Fatalf("into: %v", sg)
	}
	g = owner.must(201, "POST", "/v1/saved/suggestions/group", map[string]any{"key": sg[0]["key"]})["saved"].(map[string]any)
	if strings.Join(partNames(g), " ") != "adeyemi-gtb/GTB ade-opay/Access yemi-wema/Wema" {
		t.Fatalf("added: %v", partNames(g))
	}

	// Audit: the grouping, the renames, Not now.
	if a := auditDetails(t, w.world, biz, "saved.suggestion_dismissed"); len(a) != 2 {
		t.Fatalf("Not now's audit: %v", a)
	}
	var grouped int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'saved.changed' AND detail->>'from' = 'suggestion'`, biz).Scan(&grouped); err != nil || grouped != 2 {
		t.Fatalf("grouped audit: %d %v", grouped, err)
	}
	if a := auditDetails(t, w.world, biz, "saved.changed"); !strings.Contains(strings.Join(a, " "), `"was": "adeyemi"`) || strings.Contains(strings.Join(a, " "), `"was": "ade-opay"`) {
		t.Fatalf("the rename's audit: %v", a)
	}

	// A staff member who may not manage saved things is offered nothing.
	viewer := w.member(t, owner, "viewer@suggest.test", "viewer")
	viewer.must(403, "GET", "/v1/saved/suggestions", nil)
	viewer.must(403, "POST", "/v1/saved/suggestions/group", map[string]any{"key": sg[0]["key"]})
}

// Suggestions on You (Mine), and the owner's limits: a Smarto that holds
// 5 accounts is offered only what is not an account.
func TestSavedSuggestionsMineAndLimits(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Bola Stores", "bola@suggest-mine.test")
	owner.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "person", "name": "mum", "title": "Mum", "details": map[string]any{"phone": "08031234567"}})
	owner.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "place", "name": "mum-home", "title": "Mum home", "details": map[string]any{"line": "4 Allen Avenue", "area": "Ikeja"}})
	sg := suggestionsOf(t, owner, "/v1/me/saved/suggestions")
	if len(sg) != 1 || sg[0]["name"] != "mum" {
		t.Fatalf("Mine: %v", sg)
	}
	// The business has none of these.
	if b := suggestionsOf(t, owner, "/v1/saved/suggestions"); len(b) != 0 {
		t.Fatalf("the business's: %v", b)
	}
	g := owner.must(201, "POST", "/v1/me/saved/suggestions/group", map[string]any{"key": sg[0]["key"]})["saved"].(map[string]any)
	if g["owner"] != "mine" || strings.Join(partNames(g), " ") != "mum-mtn/MTN mum-home/Mum home" {
		t.Fatalf("Mine grouped: %v %v", g, partNames(g))
	}

	// Five accounts in a Smarto: a sixth is not offered, a place is.
	var parts []map[string]any
	for i, n := range []string{"1111111111", "2222222222", "3333333333", "4444444444", "5555555555"} {
		x := owner.must(201, "POST", "/v1/me/saved", map[string]any{"name": "tolu-" + string(rune('a'+i)), "title": "Tolu " + string(rune('A'+i)), "bank_name": "Access Bank", "account_number": n})["saved"].(map[string]any)
		parts = append(parts, map[string]any{"id": x["id"]})
	}
	owner.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "smart", "name": "tolu", "title": "Tolu", "parts": parts})
	owner.must(201, "POST", "/v1/me/saved", map[string]any{"name": "tolu-kuda", "title": "Tolu Kuda", "bank_name": "Kuda Microfinance Bank", "account_number": "6666666666"})
	if sg := suggestionsOf(t, owner, "/v1/me/saved/suggestions"); len(sg) != 0 {
		t.Fatalf("over the limit: %v", sg)
	}
	owner.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "place", "name": "tolu-shop", "title": "Tolu shop", "details": map[string]any{"line": "2 Market Road", "area": "Yaba"}})
	sg = suggestionsOf(t, owner, "/v1/me/saved/suggestions")
	if len(sg) != 1 || len(asSlice(sg[0]["things"])) != 1 || asSlice(sg[0]["things"])[0].(map[string]any)["name"] != "tolu-shop" {
		t.Fatalf("within the limit: %v", sg)
	}
	// Not now on You is remembered too.
	owner.must(204, "POST", "/v1/me/saved/suggestions/dismiss", map[string]any{"key": sg[0]["key"]})
	if sg := suggestionsOf(t, owner, "/v1/me/saved/suggestions"); len(sg) != 0 {
		t.Fatalf("Not now on You: %v", sg)
	}
}

// "Add this account to @adeyemi?" after paying a new account (Smartos
// phase 4): offered once it has gone, when the bank's name for it names
// one saved thing or Smarto of the business's; never for a saved account,
// one only prepared, or a name that is nobody's; Yes adds it labelled by
// its bank; No is remembered for that account; in the chat it goes with
// how the payment ended, with Yes and No.
func TestAddPaidAccountToSmarto(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	names := map[string]string{}
	w.srv.AccountRails = namedRails{names: names}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Guaranty Trust Bank", "code": "058"}, {"name": "Access Bank", "code": "044"}}, nil
	}
	owner := w.tenant(t, "Ada Foods", "ada@addto.test")
	biz := tenantOf(t, owner)
	gtb, acc := fitting(t, "058", "012345678"), fitting(t, "044", "022222222")
	names[gtb], names[acc] = "ADEYEMI BELLO", "BELLO ADEYEMI"
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "Guaranty Trust Bank", "account_number": gtb})
	g := owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"kind": "person", "title": "Adeyemi", "details": map[string]any{"phone": "08051234567"}}})["saved"].(map[string]any)
	if g["kind"] != "smart" {
		t.Fatalf("a Smarto: %v", g)
	}

	paid := func(number, bank string) string {
		t.Helper()
		x := owner.must(201, "POST", "/v1/payments", map[string]any{"account_number": number, "bank_name": bank, "amount_kobo": 500000, "purpose": "other"})["payment"].(map[string]any)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payments SET status = 'paid', finished_at = now() WHERE id = $1`, x["id"]); err != nil {
			t.Fatal(err)
		}
		return x["id"].(string)
	}
	offerOf := func(id string) map[string]any {
		t.Helper()
		o, _ := owner.must(200, "GET", "/v1/payments/"+id+"/add-to-saved", nil)["offer"].(map[string]any)
		return o
	}

	// Only prepared: nothing yet.
	pre := owner.must(201, "POST", "/v1/payments", map[string]any{"account_number": acc, "bank_name": "Access Bank", "amount_kobo": 500000, "purpose": "other"})["payment"].(map[string]any)
	if o := offerOf(pre["id"].(string)); o != nil {
		t.Fatalf("prepared: %v", o)
	}
	owner.do("POST", "/v1/payments/"+pre["id"].(string)+"/cancel", nil)
	// The saved account typed: saved already, nothing to add.
	if o := offerOf(paid(gtb, "Guaranty Trust Bank")); o != nil {
		t.Fatalf("a saved account: %v", o)
	}
	// "BELLO ADEYEMI" paid at Access: offered into @adeyemi.
	id := paid(acc, "Access Bank")
	o := offerOf(id)
	if o == nil || o["words"] != "Add this account to @adeyemi?" || o["smart"] != true || o["label"] != "Access" || o["new_name"] != "adeyemi-access" ||
		o["sub"] != "As @adeyemi-access, beside Adeyemi's other things." {
		t.Fatalf("offer: %v", o)
	}
	if strings.Contains(stringOf(o), acc) {
		t.Fatalf("the number in full: %v", o)
	}
	// A viewer who may not manage saved things is offered nothing.
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay"}})
	clerk := w.member(t, owner, "clerk@addto.test", "payer")
	if o, _ := clerk.must(200, "GET", "/v1/payments/"+id+"/add-to-saved", nil)["offer"].(map[string]any); o != nil {
		t.Fatalf("a payer who does not manage saved things: %v", o)
	}
	owner.must(400, "POST", "/v1/payments/"+id+"/add-to-saved", map[string]any{"answer": "maybe"})
	// Yes: a part labelled by its bank; offered no more.
	got := owner.must(201, "POST", "/v1/payments/"+id+"/add-to-saved", map[string]any{"answer": "yes"})
	sm := got["saved"].(map[string]any)
	if !strings.Contains(strings.Join(partNames(sm), " "), "adeyemi-access/Access") || got["added"].(map[string]any)["title"] != "BELLO ADEYEMI" {
		t.Fatalf("added: %v", got)
	}
	if o := offerOf(id); o != nil {
		t.Fatalf("after yes: %v", o)
	}
	owner.must(409, "POST", "/v1/payments/"+id+"/add-to-saved", map[string]any{"answer": "yes"})
	if a := auditDetails(t, w.world, biz, "saved.added_from_payment"); len(a) != 1 || !strings.Contains(a[0], id) {
		t.Fatalf("audit: %v", a)
	}

	// A single saved thing: grouped with it into a Smarto; No remembered.
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "musa", "title": "Musa", "details": map[string]any{"phone": "08091234567"}})
	musa := fitting(t, "044", "033333333")
	names[musa] = "MUSA IBRAHIM"
	mid := paid(musa, "Access Bank")
	o = offerOf(mid)
	if o == nil || o["smart"] != false || o["holder_name"] != "musa-9mobile" || o["new_name"] != "musa-access" {
		t.Fatalf("a single thing: %v", o)
	}
	owner.must(204, "POST", "/v1/payments/"+mid+"/add-to-saved", map[string]any{"answer": "no"})
	if o := offerOf(mid); o != nil {
		t.Fatalf("after no: %v", o)
	}
	// The same account paid again: still remembered.
	if o := offerOf(paid(musa, "Access Bank")); o != nil {
		t.Fatalf("no, for the account: %v", o)
	}
	// A name that is nobody's.
	other := fitting(t, "044", "044444444")
	names[other] = "TOLU ADEWALE"
	if o := offerOf(paid(other, "Access Bank")); o != nil {
		t.Fatalf("nobody's: %v", o)
	}

	// In the chat: how it ended, with the offer and Yes.
	on := "+2348031117001"
	w.bind(t, owner, on)
	w.say(t, on, "hi")
	chidi := fitting(t, "044", "055555555")
	names[chidi] = "CHIDI OKEKE"
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "chidi", "title": "Chidi", "details": map[string]any{"phone": "08031112222"}})
	x := owner.must(201, "POST", "/v1/payments", map[string]any{"account_number": chidi, "bank_name": "Access Bank", "amount_kobo": 250000, "purpose": "other"})["payment"].(map[string]any)
	run := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payments SET status = 'sending', run_id = $2, started_from = 'chat', prepared_by = $3 WHERE id = $1`,
		x["id"], run, userID(t, owner).String()); err != nil {
		t.Fatal(err)
	}
	before := len(w.graph.Sent(on))
	if _, err := w.srv.PaymentsOps().Finish(ctx, uuid.MustParse(biz), run, uuid.MustParse(x["id"].(string)), "paid", "CHIDI OKEKE", "po9", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	w.tick(t)
	sent := w.graph.Sent(on)[before:]
	if len(sent) != 1 || !strings.Contains(sent[0].Text, "Received by the bank.") || !strings.Contains(sent[0].Text, "Add this account to @chidi? It would be @chidi-access.") ||
		len(sent[0].Buttons) != 2 {
		t.Fatalf("told: %+v", sent)
	}
	reply := w.press(t, on, sent[0].Buttons[0].ID)
	if len(reply) != 1 || !strings.Contains(reply[0].Text, "Added: @chidi holds this account now, as @chidi-access.") {
		t.Fatalf("yes in the chat: %+v", reply)
	}
	if reply := w.press(t, on, sent[0].Buttons[1].ID); len(reply) != 1 || !strings.Contains(reply[0].Text, "That is not offered any more.") {
		t.Fatalf("answered twice: %+v", reply)
	}
}

// On You: a payment from the wallet to a new account offers to add it to
// the person's own saved thing (Mine).
func TestAddPaidAccountOnYou(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, toluID, _, _ := w.person(t, "+2348031119102")
	w.pin(t, toluID)
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "person", "name": "mum", "title": "Mum", "details": map[string]any{"phone": "08031234567"}})
	n := fitting(t, "044", "012345678")
	w.sv.Names[n] = "FOLAKE ADEBAYO"
	x := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": n, "bank_name": "Access Bank", "amount_kobo": 100_000, "purpose": "other"})["payment"].(map[string]any)
	if p := w.paid(t, tolu, x["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	// The bank's name is not Mum's: nothing.
	if o, _ := tolu.must(200, "GET", "/v1/me/payments/"+x["id"].(string)+"/add-to-saved", nil)["offer"].(map[string]any); o != nil {
		t.Fatalf("not mum's: %v", o)
	}
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"kind": "person", "name": "folake", "title": "Folake", "details": map[string]any{"phone": "08051234567"}})
	o, _ := tolu.must(200, "GET", "/v1/me/payments/"+x["id"].(string)+"/add-to-saved", nil)["offer"].(map[string]any)
	if o == nil || o["into"].(map[string]any)["name"] != "folake" || o["new_name"] != "folake-access" {
		t.Fatalf("on You: %v", o)
	}
	got := tolu.must(201, "POST", "/v1/me/payments/"+x["id"].(string)+"/add-to-saved", map[string]any{"answer": "yes"})
	if sm := got["saved"].(map[string]any); sm["owner"] != "mine" || sm["kind"] != "smart" || strings.Join(partNames(sm), " ") != "folake-glo/Glo folake-access/Access" {
		t.Fatalf("Mine grouped: %v", got)
	}
}

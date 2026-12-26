package api_test

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// "Add this account to @adeyemi?", the phase 4 review fixes
// (docs/spec/saved-smart-objects.md, "Phase 4 review fixes"): offered only
// once paid, matched on the bank's checked name only, never for a payment
// from the wallet on You's pays or wallet to wallet; Yes all in one go
// (two at once: one saved, the other 409); No for the full number, kept
// once grouped; the same number at another bank is another account; the
// chat's buttons need what the REST answer needs.
func TestAddPaidAccountReviewFixes(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	names := map[string]string{}
	w.srv.AccountRails = namedRails{names: names}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Guaranty Trust Bank", "code": "058"}, {"name": "Access Bank", "code": "044"}}, nil
	}
	owner := w.tenant(t, "Ada Foods", "ada@addto-review.test")
	biz := tenantOf(t, owner)
	gtb := fitting(t, "058", "012345678")
	names[gtb] = "ADEYEMI BELLO"
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "adeyemi", "title": "Adeyemi", "bank_name": "Guaranty Trust Bank", "account_number": gtb})

	prepare := func(c *client, number, bank string) string {
		t.Helper()
		return c.must(201, "POST", "/v1/payments", map[string]any{"account_number": number, "bank_name": bank, "amount_kobo": 500000, "purpose": "other"})["payment"].(map[string]any)["id"].(string)
	}
	set := func(id, sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE payments SET `+sql+` WHERE id = $1`, append([]any{id}, args...)...); err != nil {
			t.Fatal(err)
		}
	}
	offerOf := func(c *client, id string) map[string]any {
		t.Helper()
		o, _ := c.must(200, "GET", "/v1/payments/"+id+"/add-to-saved", nil)["offer"].(map[string]any)
		return o
	}

	// The bank's checked name only: typed "adeyemi", the bank's "BOLA
	// MUSA": nothing.
	bola := fitting(t, "044", "011111111")
	names[bola] = "BOLA MUSA"
	id := prepare(owner, bola, "Access Bank")
	set(id, `status = 'paid', payee_title = 'adeyemi'`)
	if o := offerOf(owner, id); o != nil {
		t.Fatalf("matched by the typed name: %v", o)
	}

	// Offered only once paid: not while sending; gone when it fails, and
	// Yes then is refused.
	acc := fitting(t, "044", "022222222")
	names[acc] = "BELLO ADEYEMI"
	id = prepare(owner, acc, "Access Bank")
	set(id, `status = 'sending'`)
	if o := offerOf(owner, id); o != nil {
		t.Fatalf("while sending: %v", o)
	}
	set(id, `status = 'paid'`)
	if o := offerOf(owner, id); o == nil {
		t.Fatal("paid: no offer")
	}
	set(id, `status = 'failed'`)
	if o := offerOf(owner, id); o != nil {
		t.Fatalf("failed: %v", o)
	}
	if e := owner.must(409, "POST", "/v1/payments/"+id+"/add-to-saved", map[string]any{"answer": "yes"}); e["code"] != "changed" {
		t.Fatalf("yes to a failed payment: %v", e)
	}

	// Wallet to wallet, and a payment of an order, invoice or share (a
	// you_pays row): nothing.
	set(id, `status = 'paid', route = 'wallet'`)
	if o := offerOf(owner, id); o != nil {
		t.Fatalf("wallet to wallet: %v", o)
	}
	set(id, `route = 'bank'`)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO you_pays (payment_id, tenant_id, person_id, kind, target, reference, to_wallet, title, amount_kobo, state)
		VALUES ($1::uuid, $2, $3, 'share', 'share:x:' || $1::text, 'm1', false, 'A share', 500000, 'paid')`, id, biz, userID(t, owner)); err != nil {
		t.Fatal(err)
	}
	if o := offerOf(owner, id); o != nil {
		t.Fatalf("a share paid: %v", o)
	}

	// Two Yeses at once: one adds it, the other is told it changed.
	two := fitting(t, "044", "033333333")
	names[two] = "ADEYEMI BELLO"
	id = prepare(owner, two, "Access Bank")
	set(id, `status = 'paid'`)
	if o := offerOf(owner, id); o == nil || o["holder_name"] != "adeyemi-gtb" {
		t.Fatalf("offer: %v", o)
	}
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = owner.do("POST", "/v1/payments/"+id+"/add-to-saved", map[string]any{"answer": "yes"})
		}()
	}
	wg.Wait()
	if codes[0]+codes[1] != 201+409 || codes[0] != 201 && codes[1] != 201 {
		t.Fatalf("two yeses: %v", codes)
	}
	var accounts, smarts int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE details->>'last4' = $2), count(*) FILTER (WHERE kind = 'smart') FROM saved_objects WHERE tenant_id = $1`,
		biz, two[6:]).Scan(&accounts, &smarts); err != nil || accounts != 1 || smarts != 1 {
		t.Fatalf("saved: %d accounts, %d Smartos, %v", accounts, smarts, err)
	}
	if a := auditDetails(t, w.world, biz, "saved.added_from_payment"); len(a) != 1 {
		t.Fatalf("audit: %v", a)
	}

	// The same number at another bank is another account: offered.
	// (No ten digits fit both banks' check digit: the saved one is moved
	// to GTB by hand.)
	both := fitting(t, "044", "077777777")
	names[both] = "ADEYEMI BELLO"
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "ade-work", "title": "Ade work", "bank_name": "Access Bank", "account_number": both})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE saved_objects SET details = details || '{"bank_name": "Guaranty Trust Bank", "bank_code": "058"}' WHERE tenant_id = $1 AND name = 'ade-work'`, biz); err != nil {
		t.Fatal(err)
	}
	id = prepare(owner, both, "Access Bank")
	set(id, `status = 'paid'`)
	if o := offerOf(owner, id); o == nil {
		t.Fatal("the same number at another bank: not offered")
	}

	// No: for that number only; another of the bank with the same last
	// four is still offered, and No stays once grouped.
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "musa", "title": "Musa", "details": map[string]any{"phone": "08091234567"}})
	m1 := fitting(t, "044", "055555555")
	names[m1] = "MUSA IBRAHIM"
	id1 := prepare(owner, m1, "Access Bank")
	set(id1, `status = 'paid'`)
	owner.must(204, "POST", "/v1/payments/"+id1+"/add-to-saved", map[string]any{"answer": "no"})
	owner.must(409, "POST", "/v1/payments/"+id1+"/add-to-saved", map[string]any{"answer": "no"})
	var m2 string
	for i := 1; i < 2000 && m2 == ""; i++ {
		if n := fitting(t, "044", strconv.Itoa(600000+i)+"555"); n != m1 && n[6:] == m1[6:] {
			m2 = n
		}
	}
	if m2 == "" {
		t.Fatal("no other number with the same last four")
	}
	names[m2] = "MUSA IBRAHIM"
	id2 := prepare(owner, m2, "Access Bank")
	set(id2, `status = 'paid'`)
	if o := offerOf(owner, id2); o == nil {
		t.Fatal("another account with the same last four: not offered")
	}
	// Grouped into a Smarto: the No stays.
	owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "musa", "saved": map[string]any{"kind": "place", "title": "Musa home", "details": map[string]any{"line": "2 Market Road", "area": "Yaba"}}})
	if o := offerOf(owner, id1); o != nil {
		t.Fatalf("no, once grouped: %v", o)
	}

	// The chat's buttons need what the REST answer needs: money.pay,
	// saved.manage, and to have prepared it (or be an owner).
	owner.must(201, "PUT", "/v1/roles/keeper", map[string]any{"permissions": []string{"saved.manage"}})
	owner.must(201, "PUT", "/v1/roles/payer2", map[string]any{"permissions": []string{"money.pay", "saved.manage"}})
	keeper := w.member(t, owner, "keeper@addto-review.test", "keeper")
	payer := w.member(t, owner, "payer@addto-review.test", "payer2")
	chidi := fitting(t, "044", "044444444")
	names[chidi] = "CHIDI OKEKE"
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "chidi", "title": "Chidi", "details": map[string]any{"phone": "08031112222"}})
	cid := prepare(owner, chidi, "Access Bank")
	set(cid, `status = 'paid'`)
	for i, c := range []*client{keeper, payer} {
		on := []string{"+2348031117011", "+2348031117012"}[i]
		w.bind(t, c, on)
		w.say(t, on, "hi")
		if i == 1 {
			if o, _ := c.must(200, "GET", "/v1/payments/"+cid+"/add-to-saved", nil)["offer"].(map[string]any); o != nil {
				t.Fatalf("one who did not prepare it: %v", o)
			}
		}
		if reply := w.press(t, on, "addto:yes:"+cid); len(reply) != 1 || !strings.Contains(reply[0].Text, "That is not offered any more.") {
			t.Fatalf("pressed by %d: %+v", i, reply)
		}
	}
	// Prepared by the payer (staff pay only saved accounts by hand; one
	// from a workflow or a list may not be: set here): theirs to answer.
	pid := prepare(owner, chidi, "Access Bank")
	set(pid, `status = 'paid', prepared_by = $2`, userID(t, payer).String())
	if reply := w.press(t, "+2348031117012", "addto:yes:"+pid); len(reply) != 1 || !strings.Contains(reply[0].Text, "Added: @chidi") {
		t.Fatalf("the payer's own: %+v", reply)
	}
}

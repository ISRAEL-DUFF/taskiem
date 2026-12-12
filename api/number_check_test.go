package api_test

import (
	"context"
	"testing"
)

// unused makes an account look last used the given days ago: its phone,
// and every session it has (ended, as a session that old would be).
func unused(t *testing.T, w *world, number string, days int) {
	t.Helper()
	ctx := context.Background()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE user_phones SET verified_at = now() - make_interval(days => $2), last_signin_at = now() - make_interval(days => $2) WHERE number = $1`,
		number, days); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE sessions s SET created_at = now() - make_interval(days => $2), last_used_at = NULL, revoked_at = now()
		FROM user_phones p WHERE p.number = $1 AND s.user_id = p.user_id`, number, days); err != nil {
		t.Fatal(err)
	}
}

// A recycled number's code does not open the personal side (security
// review AUTH-3, taskiem-for-everyone §5.4): phone companies give a number
// unused for months to someone else. An account not used for 180 days is
// held when a code signs in to it; with no second proof to give, it opens
// only after the person says the number is still theirs and a wait.
func TestRecycledNumberOpensNothing(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	const tolu = "+2348031231701"
	first, _ := phoneIn(t, w, sms, tolu, appDevice("0192f000-0000-7000-8000-00000000a701"))
	first.must(200, "GET", "/v1/me/chats", nil)

	// Used lately: a new phone opens it, as before.
	unused(t, w, tolu, 100)
	lately, _ := phoneIn(t, w, sms, tolu, appDevice("0192f000-0000-7000-8000-00000000a702"))
	if me := lately.must(200, "GET", "/v1/me", nil); me["number_check"].(map[string]any)["required"] != false {
		t.Fatalf("held after 100 days: %v", me["number_check"])
	}
	lately.must(200, "GET", "/v1/me/chats", nil)

	// Seven months on, the number is someone else's.
	unused(t, w, tolu, 200)
	holder, out := phoneIn(t, w, sms, tolu, appDevice("0192f000-0000-7000-8000-00000000a703"))
	if out["status"] != "signed_in" {
		t.Fatalf("the code: %v", out)
	}
	me := holder.must(200, "GET", "/v1/me", nil)
	if nc := me["number_check"].(map[string]any); nc["required"] != true || nc["answered"] != false {
		t.Fatalf("number_check: %v", me["number_check"])
	}
	for _, c := range []struct {
		method, path string
		body         any
	}{
		{"GET", "/v1/me/chats", nil}, {"GET", "/v1/me/wallet", nil}, {"GET", "/v1/me/transactions", nil}, {"GET", "/v1/me/addresses", nil}, {"GET", "/v1/me/orders", nil},
		{"GET", "/v1/me/saved", nil}, {"GET", "/v1/me/contacts", nil}, {"GET", "/v1/me/pin", nil}, {"POST", "/v1/me/pin/code", map[string]any{}},
		{"POST", "/v1/me/start", map[string]any{"kind": "business", "name": "Tolu Foods"}},
		{"POST", "/v1/me/phone/start", map[string]any{"phone": "+2348031231799"}}, {"GET", "/v1/me/businesses", nil},
	} {
		if st, o := holder.do(c.method, c.path, c.body); st != 403 || o["number_check_required"] != true {
			t.Fatalf("%s %s opened to a code on a number unused for 200 days: %d %v", c.method, c.path, st, o)
		}
	}
	// Signing in again changes nothing: the hold is the account's.
	again, _ := phoneIn(t, w, sms, tolu, appDevice("0192f000-0000-7000-8000-00000000a704"))
	if st, o := again.do("GET", "/v1/me/chats", nil); st != 403 || o["number_check_required"] != true {
		t.Fatalf("a second sign-in lifted the hold: %d %v", st, o)
	}
	// "It's still mine", with nothing else to prove it: a wait.
	ans := again.must(200, "POST", "/v1/me/number-check", map[string]any{"answer": "mine"})
	if ans["required"] != true || ans["answered"] != true || ans["opens_at"] == nil {
		t.Fatalf("mine: %v", ans)
	}
	if st, o := again.do("GET", "/v1/me/chats", nil); st != 403 || o["opens_at"] == nil {
		t.Fatalf("opened at once on saying mine: %d %v", st, o)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE number_holds SET mine_at = now() - interval '31 days'`); err != nil {
		t.Fatal(err)
	}
	again.must(200, "GET", "/v1/me/chats", nil)
	if me := again.must(200, "GET", "/v1/me", nil); me["number_check"].(map[string]any)["required"] != false {
		t.Fatalf("after the wait: %v", me["number_check"])
	}
}

// A held account with a second proof opens on that proof, on the device
// that gave it, and never on a wait; a session made with the password is
// not held, for it did not rest on the number.
func TestHeldNumberOpensOnASecondProof(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	acme := tenantOf(t, owner)
	const num = "+2348031231711"
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO user_phones (user_id, number) SELECT id, $1 FROM users WHERE email = 'owner@acme.test'`, num); err != nil {
		t.Fatal(err)
	}
	unused(t, w, num, 200)
	you, _ := phoneIn(t, w, sms, num, appDevice("0192f000-0000-7000-8000-00000000a711"))
	if st, o := you.do("GET", "/v1/me/chats", nil); st != 403 || o["number_check_required"] != true || o["ways"].(map[string]any)["password"] != true {
		t.Fatalf("held: %d %v", st, o)
	}
	if ans := you.must(200, "POST", "/v1/me/number-check", map[string]any{"answer": "mine"}); ans["opens_at"] != nil {
		t.Fatalf("a wait offered to an account with a second proof: %v", ans)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE number_holds SET mine_at = now() - interval '31 days'`); err != nil {
		t.Fatal(err)
	}
	if st, _ := you.do("GET", "/v1/me/chats", nil); st != 403 {
		t.Fatalf("a wait opened an account with a second proof: %d", st)
	}
	// The password signs in unheld.
	w.login(t, "owner@acme.test", testPassword).must(200, "GET", "/v1/workflows", nil)
	// The second proof on this device opens it, and the business after.
	you.must(200, "POST", "/v1/auth/second-proof/password", map[string]any{"password": testPassword})
	you.must(200, "GET", "/v1/me/chats", nil)
	you.must(200, "POST", "/v1/me/switch", map[string]any{"tenant_id": acme})
}

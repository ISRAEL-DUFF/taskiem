package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The PIN's lock and what the PIN may open (the security audit of 11
// December 2026: AUTH-5, PAY-7, DATA-9, PAY-6, MOB-11, SQLB-2).

// pinLockLeft is how long the person's PIN is still locked for.
func pinLockLeft(t *testing.T, w *waWorld, user uuid.UUID) time.Duration {
	t.Helper()
	var secs *float64
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT extract(epoch FROM locked_until - now())::float8 FROM whatsapp_pins WHERE user_id = $1`, user).Scan(&secs); err != nil {
		t.Fatal(err)
	}
	if secs == nil {
		return 0
	}
	return time.Duration(*secs * float64(time.Second))
}

// pinLockOver lets the PIN's lock run out.
func pinLockOver(t *testing.T, w *waWorld, user uuid.UUID) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE whatsapp_pins SET locked_until = now() - interval '1 second' WHERE user_id = $1`, user); err != nil {
		t.Fatal(err)
	}
}

// Five wrong PINs lock it for 15 minutes, five more for an hour, five more
// for a day, and five more switch the PIN off: twenty guesses in all, and
// then the right PIN opens nothing until it is set again behind a passkey.
func TestPinLockLengthensAndThenThePinIsOff(t *testing.T) {
	ctx := context.Background()
	w, owner := payPinWorld(t)
	me := userID(t, owner)
	id := owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "bayo", "amount_kobo": 10000_00, "purpose": "delivery"})["payment"].(map[string]any)["id"].(string)
	guess := 0
	wrong := func() map[string]any {
		t.Helper()
		guess++
		st, e := owner.do("POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": fmt.Sprintf("%04d", 1000+guess)})
		if st != 403 {
			t.Fatalf("guess %d: %d %v", guess, st, e)
		}
		return e
	}
	for round, want := range []time.Duration{15 * time.Minute, time.Hour, 24 * time.Hour} {
		for i := range 4 {
			if e := wrong(); e["code"] != "pin_wrong" || !strings.Contains(fmt.Sprint(e["error"]), fmt.Sprintf("%d tries left", 4-i)) {
				t.Fatalf("round %d, wrong %d: %v", round, i, e)
			}
		}
		if e := wrong(); e["code"] != "pin_locked" {
			t.Fatalf("round %d, the fifth: %v", round, e)
		}
		if left := pinLockLeft(t, w, me); left < want-time.Minute || left > want+time.Minute {
			t.Fatalf("round %d: locked for %v, want %v", round, left, want)
		}
		// Locked, the right PIN is refused and nothing is counted.
		if _, e := owner.do("POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "4829"}); e["code"] != "pin_locked" {
			t.Fatalf("round %d: locked, the right PIN: %v", round, e)
		}
		pinLockOver(t, w, me)
	}
	for i := range 4 {
		if e := wrong(); e["code"] != "pin_wrong" {
			t.Fatalf("the last round, wrong %d: %v", i, e)
		}
	}
	if e := wrong(); e["code"] != "pin_off" {
		t.Fatalf("the twentieth guess: %v", e)
	}
	if guess != 20 {
		t.Fatalf("%d guesses", guess)
	}
	// Off: the right PIN pays nothing, whatever time passes.
	pinLockOver(t, w, me)
	if st, e := owner.do("POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "4829"}); st != 403 || e["code"] != "pin_off" {
		t.Fatalf("off, the right PIN: %d %v", st, e)
	}
	if got := owner.must(200, "GET", "/v1/me/pin", nil); got["set"] != true || got["switched_off"] != true {
		t.Fatalf("the PIN's page: %v", got)
	}
	// The first lock and the switching off were each told to the person
	// and written in the business's records.
	w.srv.WaitBackground()
	audit := toJSON(owner.must(200, "GET", "/v1/audit", nil))
	for _, a := range []string{`"pin.locked"`, `"pin.off"`} {
		if !strings.Contains(audit, a) {
			t.Errorf("audit lacks %s", a)
		}
	}
	var told int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'pin.locked'`).Scan(&told); err != nil || told != 1 {
		t.Errorf("the first lock was recorded %d times (%v)", told, err)
	}
	// Set again behind a passkey, it pays at once.
	key := addPasskey(t, owner, "Phone")
	if got := owner.must(200, "PUT", "/v1/me/pin", map[string]any{"pin": "7205", "passkey": stepUp(t, owner, key, "account.reauth", "pin.set")}); got["switched_off"] != nil {
		t.Fatalf("set again: %v", got)
	}
	owner.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "7205"})
}

// A PIN set after only a code to the phone pays nothing for 24 hours; one
// set behind a passkey pays at once.
func TestPinSetByAPhoneCodeWaitsADayToPay(t *testing.T) {
	ctx := context.Background()
	w, owner := payPinWorld(t)
	me := userID(t, owner)
	sms := &fakeSMS{}
	w.srv.CodeSMS = sms
	const phone = "+2348010000078"
	if _, err := w.env.DB.Admin.Exec(ctx, `SELECT taskiem_auth_phone_claim($1, $2)`, me, phone); err != nil {
		t.Fatal(err)
	}
	owner.must(202, "POST", "/v1/me/pin/code", map[string]any{"via": "sms"})
	got := owner.must(200, "PUT", "/v1/me/pin", map[string]any{"pin": "5903", "code": sms.code(t, phone)})
	if got["set"] != true || got["pays_from"] == nil {
		t.Fatalf("set by a code: %v", got)
	}
	id := owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "bayo", "amount_kobo": 10000_00, "purpose": "delivery"})["payment"].(map[string]any)["id"].(string)
	if st, e := owner.do("POST", "/v1/payments/"+id+"/confirm", map[string]any{}); st != 403 || e["pin_why"] != "pin_held" {
		t.Fatalf("the PIN offered inside its wait: %d %v", st, e)
	}
	if st, e := owner.do("POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "5903"}); st != 403 || e["code"] != "pin_held" {
		t.Fatalf("paid inside the wait: %d %v", st, e)
	}
	// The wait is not a wrong try.
	var failures int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT failures FROM whatsapp_pins WHERE user_id = $1`, me).Scan(&failures); err != nil || failures != 0 {
		t.Fatalf("failures: %d %v", failures, err)
	}
	// A day on, it pays.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE whatsapp_pins SET pays_from = now() - interval '1 minute' WHERE user_id = $1`, me); err != nil {
		t.Fatal(err)
	}
	owner.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "5903"})

	// Behind a passkey there is no wait.
	key := addPasskey(t, owner, "Phone")
	if got := owner.must(200, "PUT", "/v1/me/pin", map[string]any{"pin": "7205", "passkey": stepUp(t, owner, key, "account.reauth", "pin.set")}); got["pays_from"] != nil {
		t.Fatalf("set behind a passkey: %v", got)
	}
	id = owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "bayo", "amount_kobo": 12000_00, "purpose": "delivery"})["payment"].(map[string]any)["id"].(string)
	owner.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "7205"})
}

// Paying by fingerprint is turned on with a passkey only: the PIN and a
// code to the phone, each weaker than what the key then pays, turn on
// nothing.
func TestFingerprintIsNotTurnedOnByThePinOrACode(t *testing.T) {
	ctx := context.Background()
	w, owner := payPinWorld(t)
	me := userID(t, owner)
	sms := &fakeSMS{}
	w.srv.CodeSMS = sms
	if _, err := w.env.DB.Admin.Exec(ctx, `SELECT taskiem_auth_phone_claim($1, $2)`, me, "+2348010000079"); err != nil {
		t.Fatal(err)
	}
	k := newPhoneKey(t)
	// The request no longer has a place for them: each is refused whole.
	for _, proof := range []map[string]any{{"pin": "4829"}, {"code": "123456"}, {"totp": "123456"}} {
		if st, e := owner.do("POST", "/v1/me/fingerprint", k.body(t, proof)); st != 400 {
			t.Fatalf("turned on with %v: %d %v", proof, st, e)
		}
	}
	// And with nothing: the passkey is asked for, which they do not have.
	if st, e := owner.do("POST", "/v1/me/fingerprint", k.body(t, nil)); st != 403 || e["code"] != "proof_needed" {
		t.Fatalf("turned on with no proof: %d %v", st, e)
	}
	if got := owner.must(200, "GET", "/v1/me/fingerprint", nil); len(got["devices"].([]any)) != 0 || stringOf(got["proofs"]) != stringOf([]any{}) {
		t.Fatalf("after: %v", got)
	}
	key := addPasskey(t, owner, "Phone")
	if got := owner.must(200, "GET", "/v1/me/fingerprint", nil); stringOf(got["proofs"]) != stringOf([]any{"passkey"}) {
		t.Fatalf("with a passkey: %v", got)
	}
	owner.must(201, "POST", "/v1/me/fingerprint", k.body(t, map[string]any{"passkey": stepUp(t, owner, key, "account.reauth", "fingerprint.add")}))
}

// The PIN's, the pay keys' and the chat bindings' functions answer only
// the person the session is scoped to, and none hands the PIN's hash out.
func TestPinAndPayKeyFunctionsCheckTheCaller(t *testing.T) {
	ctx := context.Background()
	w, owner := payPinWorld(t)
	me := userID(t, owner)
	app := w.env.DB.App
	for _, q := range []string{
		`SELECT taskiem_pay_keys($1)`,
		`SELECT taskiem_pay_key_remove($1, gen_random_uuid())`,
		`SELECT taskiem_wa_pin_remove($1)`,
		`SELECT taskiem_wa_unbind($1)`,
		`SELECT taskiem_tg_unbind($1)`,
		`SELECT taskiem_tg_code_issue($1, sha256('x'), interval '5 minutes', 5)`,
		`SELECT taskiem_wa_otp_issue($1, '+2348010000080', '123456', interval '5 minutes', 5)`,
		`SELECT taskiem_wa_otp_verify($1, '123456', 5)`,
	} {
		if _, err := app.Exec(ctx, q, me); err == nil {
			t.Errorf("answered with no person in scope: %s", q)
		}
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM whatsapp_pins WHERE user_id = $1`, me).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the PIN went: %d %v", n, err)
	}
	// Nothing the application may call returns the PIN as it is kept.
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM pg_proc p
		WHERE has_function_privilege('taskiem_app', p.oid, 'EXECUTE') AND p.pronamespace = 'public'::regnamespace
		  AND (pg_get_function_result(p.oid) ILIKE '%pin_hash%' OR pg_get_function_result(p.oid) ILIKE '%pin_mac%')`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d functions hand the kept PIN to the application (%v)", n, err)
	}
	// And what is kept is keyed: not the PIN's digest, nor a hash that can
	// be tried offline with the table alone.
	var kept string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT to_jsonb(p)::text FROM whatsapp_pins p WHERE user_id = $1`, me).Scan(&kept); err != nil || strings.Contains(kept, "argon2") {
		t.Errorf("the PIN is kept unkeyed: %v", err)
	}
}

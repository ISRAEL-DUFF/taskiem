package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
)

// An authenticator being set up is not confirmed by guessing (security
// review AUTH-11): wrong codes for the pending secret are limited, so its
// million codes do not fall to patience.
func TestConfirmingAnAuthenticatorIsLimited(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(200, "POST", "/v1/me/totp", map[string]any{"password": testPassword})
	for i := 0; i < 5; i++ {
		if st, o := owner.do("POST", "/v1/me/totp/confirm", map[string]any{"code": "000000"}); st != 422 {
			t.Fatalf("wrong code %d: %d %v", i, st, o)
		}
	}
	if st, o := owner.do("POST", "/v1/me/totp/confirm", map[string]any{"code": "000000"}); st != 429 {
		t.Fatalf("a sixth guess was taken: %d %v", st, o)
	}
}

// Codes asked for one number at once are each counted (AUTH-11): a number
// is sent three while a code lives, however the requests arrive.
func TestAppSignupCodesAskedTogetherAreCounted(t *testing.T) {
	w := newWAWorld(t)
	chatSignupOn(w.world, "whatsapp", "app")
	anon := &client{t: t, base: w.base}
	const ada = "+2348031239951"
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			anon.do("POST", "/v1/signup/app/code", map[string]any{"phone": ada})
		}()
	}
	wg.Wait()
	if sent := len(w.graph.Sent(ada)); sent != 3 {
		t.Fatalf("%d codes sent to one number; it gets three", sent)
	}
}

// Password sign-in locks the account, slowly (AUTH-11): four wrong
// passwords are free; from the fifth the next try waits, the right
// password too; the wait is the same for an email with no account; and a
// right password clears the count.
func TestWrongPasswordsMakeTheAccountWait(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.srv.LoginBurst = 1000 // the lock under test is the account's own, not the bucket
	w.tenant(t, "Acme", "owner@acme.test")
	try := func(email, password string) (int, string) {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"email": email, "password": password, "bearer": true})
		resp, err := http.Post(w.base+"/v1/auth/login", "application/json", bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode, resp.Header.Get("Retry-After")
	}
	for _, email := range []string{"owner@acme.test", "nobody@acme.test"} {
		for i := 0; i < 5; i++ {
			if st, _ := try(email, "not the password"); st != 401 {
				t.Fatalf("%s, wrong password %d: %d", email, i+1, st)
			}
		}
		st, after := try(email, "not the password")
		if st != 429 || after == "" {
			t.Fatalf("%s: a sixth guess was checked: %d (Retry-After %q)", email, st, after)
		}
	}
	// The right password waits too.
	if st, _ := try("owner@acme.test", testPassword); st != 429 {
		t.Fatalf("the right password during the wait: %d", st)
	}
	// The wait grows: a wrong password after the first wait makes a longer one.
	var first, second int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT extract(epoch FROM locked_until - last_at)::int FROM login_failures ORDER BY last_at LIMIT 1`).Scan(&first); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE login_failures SET locked_until = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if st, _ := try("owner@acme.test", "not the password"); st != 401 {
		t.Fatalf("after the wait: %d", st)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT max(extract(epoch FROM locked_until - last_at))::int FROM login_failures`).Scan(&second); err != nil {
		t.Fatal(err)
	}
	if first != 30 || second != 60 {
		t.Fatalf("the waits: %d then %d seconds", first, second)
	}
	// Over, the right password signs in and clears the count.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE login_failures SET locked_until = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if st, _ := try("owner@acme.test", testPassword); st != 200 {
		t.Fatalf("the right password after the wait: %d", st)
	}
	var left int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM login_failures`).Scan(&left); err != nil || left != 1 {
		t.Fatalf("counts left: %d %v", left, err)
	}
}

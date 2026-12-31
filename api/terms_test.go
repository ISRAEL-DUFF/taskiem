package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// People agree to the versions they were shown (docs/onboarding.md#the-terms).

var laterTerms = api.TermsConfig{URL: "https://taskiem.test/terms", Version: "2026-12", PrivacyVersion: "2026-10p"}

// agreedTo are the versions the person has agreed to, oldest first.
func agreedTo(t *testing.T, w *world, email string) string {
	t.Helper()
	var out string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT COALESCE(string_agg(a.document || ' ' || a.version || ' ' || a.channel, ', ' ORDER BY a.version, a.document), '')
		FROM terms_acceptances a JOIN users u ON u.id = a.user_id WHERE u.email = $1 AND a.accepted_at IS NOT NULL`, email).Scan(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func withMore(m map[string]any, more ...any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	for i := 0; i < len(more); i += 2 {
		out[more[i].(string)] = more[i+1]
	}
	return out
}

func TestTermsAnswerIsToTheVersionsShown(t *testing.T) {
	w := newWorld(t)
	w.srv.LoginBurst = 100
	before := w.tenant(t, "Older Shop", "older@shop.test")
	w.srv.Terms = testTerms
	anon := &client{t: t, base: w.base}
	old := []any{"terms_version", testTerms.Version, "privacy_version", testTerms.PrivacyVersion}
	now := []any{"terms_version", laterTerms.Version, "privacy_version", laterTerms.PrivacyVersion}
	changed := func(c *client, path string, body map[string]any) {
		t.Helper()
		st, out := c.do("POST", path, body)
		terms, _ := out["terms"].(map[string]any)
		if st != 409 || out["terms_changed"] != true || terms["terms_version"] != laterTerms.Version || !strings.Contains(fmt.Sprint(out["error"]), "changed") {
			t.Errorf("POST %s %v: %d %v", path, body, st, out)
		}
	}
	// A number's ticket, taken before the change.
	sms := &fakeSMS{}
	w.srv.CodeSMS = sms
	const tolu = "+2348031230901"
	anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": tolu})
	ticket := anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": tolu, "code": sms.code(t, tolu)})["ticket"]
	person := map[string]any{"ticket": ticket, "name": "Tolu Ade", "adult": true, "terms": true, "bearer": true}
	form := map[string]any{"tenant": "New Shop", "email": "new@shop.test", "password": testPassword, "accept_terms": true}

	w.srv.Terms = laterTerms
	// Yes or not now to the old ones: nothing recorded, and still asked.
	changed(before, "/v1/me/terms", withMore(map[string]any{"accept": true}, old...))
	changed(before, "/v1/me/terms", withMore(map[string]any{"accept": false}, old...))
	changed(before, "/v1/me/terms", map[string]any{"accept": true, "terms_version": laterTerms.Version})
	if got := agreedTo(t, w, "older@shop.test"); got != "" || before.must(200, "GET", "/v1/me", nil)["terms"] == nil {
		t.Fatalf("recorded %q", got)
	}
	before.must(200, "POST", "/v1/me/terms", withMore(map[string]any{"accept": true}, now...))
	if got := agreedTo(t, w, "older@shop.test"); got != "privacy 2026-10p web, terms 2026-12 web" {
		t.Errorf("recorded %q", got)
	}
	// Signing up, by email and by phone, whose ticket stays good.
	changed(anon, "/v1/signup", withMore(form, old...))
	anon.must(201, "POST", "/v1/signup", withMore(form, now...))
	changed(anon, "/v1/auth/phone/create", withMore(person, old...))
	anon.must(201, "POST", "/v1/auth/phone/create", withMore(person, now...))

	// Clients that say no versions: taken once the ones in force have stood
	// longer than their screen can have.
	other := w.tenant(t, "Other Shop", "other@shop.test")
	w.srv.Terms.Since = time.Now().Add(-10 * time.Minute)
	changed(anon, "/v1/signup", withMore(form, "email", "second@shop.test", "tenant", "Second"))
	w.srv.Terms.Since = time.Now().Add(-2 * time.Hour)
	anon.must(201, "POST", "/v1/signup", withMore(form, "email", "second@shop.test", "tenant", "Second"))
	changed(other, "/v1/me/terms", map[string]any{"accept": true})
	w.srv.Terms.Since = time.Now().Add(-25 * time.Hour)
	other.must(200, "POST", "/v1/me/terms", map[string]any{"accept": true})
}

func TestTermsInChatAreTheVersionsShown(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Bola Stores", "bola@stores.test")
	const bola = "+2348031230444"
	w.bind(t, owner, bola)
	w.srv.Terms = testTerms
	asked := func(got []whatsapptest.Sent) whatsapp.Button {
		t.Helper()
		for _, m := range got {
			if strings.Contains(m.Text, "reply *I agree*") && len(m.Buttons) == 1 {
				return m.Buttons[0]
			}
		}
		t.Fatalf("not asked: %+v", got)
		return whatsapp.Button{}
	}
	first := asked(w.send(t, bola, whatsapptest.Text("help")))
	w.srv.Terms = laterTerms
	// The button of the old ones, then the words: both before the new were shown.
	got := w.press(t, bola, first.ID)
	if again := asked(got); again.ID == first.ID || !strings.Contains(got[0].Text, "changed since then") {
		t.Fatalf("the old button: %+v", got)
	}
	if v := agreedTo(t, w.world, "bola@stores.test"); v != "" {
		t.Fatalf("recorded %q", v)
	}
	w.srv.Terms.Version = "2026-13"
	if got := w.send(t, bola, whatsapptest.Text("I agree")); !strings.Contains(got[0].Text, "changed since then") {
		t.Fatalf("typed: %+v", got)
	}
	// Now they were shown: the words, and a button from before it had a mark.
	if got := w.say(t, bola, "i agree"); !strings.Contains(got, "agreement is recorded") {
		t.Fatalf("typed once shown: %q", got)
	}
	if v := agreedTo(t, w.world, "bola@stores.test"); v != "privacy 2026-10p whatsapp, terms 2026-13 whatsapp" {
		t.Fatalf("recorded %q", v)
	}
	w.srv.Terms.Version = "2026-14"
	if got := w.press(t, bola, "terms:agree"); !strings.Contains(got[0].Text, "changed since then") {
		t.Fatalf("a button with no versions: %+v", got)
	}
	if got := w.press(t, bola, "terms:agree"); !strings.Contains(got[0].Text, "agreement is recorded") {
		t.Fatalf("a button with no versions, once shown: %+v", got)
	}
}

// A sign-up in chat: the terms changing before Yes, or between Yes and the
// last answer, asks them again, and what was answered is kept.
func TestChatSignupTermsChange(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	chatSignupOn(w.world, "whatsapp")
	const ada = "+2348031230501"
	first := w.send(t, ada, whatsapptest.Text("start"))
	w.srv.Terms = laterTerms
	for _, answer := range []func() []whatsapptest.Sent{
		func() []whatsapptest.Sent { return w.send(t, ada, whatsapptest.Text("yes")) },
		func() []whatsapptest.Sent { return w.press(t, ada, first[0].Buttons[0].ID) },
	} {
		if got := answer(); len(got) != 1 || !strings.Contains(got[0].Text, "changed since then") || len(got[0].Buttons) != 2 {
			t.Fatalf("yes to the old ones: %+v", got)
		}
	}
	for _, m := range []string{"yes", "business", "Ada Foods", "Ada Obi", "1"} {
		w.say(t, ada, m)
	}
	w.srv.Terms.PrivacyVersion = "2026-12p"
	if got := w.say(t, ada, "1"); !strings.Contains(got, "changed since then") {
		t.Fatalf("the last answer: %q", got)
	}
	if u, _ := w.wa.UserOf(ctx, ada); u != uuid.Nil {
		t.Fatal("made before they agreed")
	}
	if got := w.say(t, ada, "yes"); !strings.Contains(got, "Done") || !strings.Contains(got, "Ada Foods") {
		t.Fatalf("made: %q", got)
	}
	user, _ := w.wa.UserOf(ctx, ada)
	var versions string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT string_agg(version, ' ' ORDER BY version) FROM terms_acceptances WHERE user_id = $1`, user).Scan(&versions); err != nil || versions != "2026-12 2026-12p" {
		t.Fatalf("recorded %q %v", versions, err)
	}
}

// Someone joining by an invitation agrees the same way.
func TestInviteTermsChange(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const ownerNumber, ada = "+2348031230601", "+2348031230602"
	w.bind(t, owner, ownerNumber)
	w.say(t, ownerNumber, "invite "+ada+" as viewer")
	w.say(t, ownerNumber, "yes")
	w.srv.Terms = testTerms
	terms := w.press(t, ada, w.graph.Last(t, ada).Payloads[0])
	w.srv.Terms = laterTerms
	again := w.press(t, ada, terms[0].Buttons[0].ID)
	if len(again) != 1 || !strings.Contains(again[0].Text, "changed since then") || !strings.HasPrefix(again[0].Buttons[0].ID, "inv:yes:") {
		t.Fatalf("yes to the old ones: %+v", again)
	}
	if u, _ := w.wa.UserOf(ctx, ada); u != uuid.Nil {
		t.Fatal("joined before they agreed")
	}
	if got := w.press(t, ada, again[0].Buttons[0].ID); len(got) != 1 || !strings.Contains(got[0].Text, "You are in Acme") {
		t.Fatalf("joined: %+v", got)
	}
}

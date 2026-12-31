package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/db"
)

func (w *world) dataRequest(t *testing.T, kind, from string) int64 {
	t.Helper()
	id, due, err := api.AddDataRequest(context.Background(), w.env.Store.Pool, kind, from, "wrote to us", time.Time{}, "cli:ada")
	if err != nil {
		t.Fatal(err)
	}
	if days := time.Until(due).Hours() / 24; days < 28 || days > 31 {
		t.Fatalf("due in %.1f days", days)
	}
	return id
}

// refusedFor fails unless err says why.
func refusedFor(t *testing.T, err error, why string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), why) {
		t.Fatalf("%v, want it to say %q", err, why)
	}
}

// Deleting an account for a person who cannot sign in: its owner is
// written to, three days pass with it unused, and then it goes as if they
// had deleted it themselves; the request is closed with it.
func TestDeleteAccountForItsPerson(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	mail := mailWorld(t, w)
	const tolu = "+2348031230931"
	c, made := phoneIn(t, w, sms, tolu, appDevice(uuid.NewString()))
	id := made["user_id"].(string)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET email = 'tolu@example.test', email_verified_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	waited := func(d string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE data_requests SET warned_at = warned_at - $1::interval`, d); err != nil {
			t.Fatal(err)
		}
	}
	alive := func() int {
		return w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND status = 'active' AND deleted_at IS NULL`, id)
	}
	del := func(req int64, though bool) error {
		return w.srv.DeleteAccountFor(ctx, "0803 123 0931", req, "wrote from the account's email", "cli:ada", though)
	}

	a, err := w.srv.FindAccount(ctx, "TOLU@example.test", "cli:ada")
	if err != nil || a.Person.String() != id || a.Number == nil || *a.Number != tolu || !a.EmailConfirmed || len(a.Stops) != 0 {
		t.Fatalf("found: %+v %v", a, err)
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'account.look' AND target = $1 AND actor_id = 'cli:ada'`, id); n != 1 {
		t.Fatal("looking at an account was not recorded")
	}
	_, err = w.srv.FindAccount(ctx, "0803 123 0999", "cli:ada")
	refusedFor(t, err, "on no account")

	other := w.dataRequest(t, "copy", tolu)
	_, _, err = w.srv.WarnDeletion(ctx, tolu, other, "cli:ada")
	refusedFor(t, err, "not to delete")
	req := w.dataRequest(t, "delete", "tolu@example.test")
	refusedFor(t, del(req, false), "not written to")
	refusedFor(t, del(req, true), "not written to")

	before := len(mail.all())
	sent, from, err := w.srv.WarnDeletion(ctx, tolu, req, "cli:ada")
	if err != nil || len(sent) != 2 || strings.Contains(sent[0], "3123") || !strings.HasPrefix(sent[1], "t•••@") {
		t.Fatalf("warned: %v %v", sent, err)
	}
	if h := time.Until(from).Hours(); h < 71 || h > 73 {
		t.Fatalf("the wait is %.1f hours", h)
	}
	if n := len(sentTo(t, w, mail, before, "tolu@example.test")); n != 1 {
		t.Fatalf("%d emails", n)
	}
	sms.mu.Lock()
	text := sms.sent[tolu][len(sms.sent[tolu])-1]
	sms.mu.Unlock()
	if !strings.Contains(text, "delete your account") {
		t.Fatalf("texted %q", text)
	}
	waited("2 days 23 hours")
	refusedFor(t, del(req, true), "less than three days")
	waited("2 hours")

	// Its owner opens Taskiem: it stays, until the warning is given again.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE sessions SET last_used_at = now() WHERE user_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	refusedFor(t, del(req, false), "it was used since")
	if alive() != 1 {
		t.Fatal("deleted while refused")
	}
	if _, _, err := w.srv.WarnDeletion(ctx, tolu, req, "cli:ada"); err != nil {
		t.Fatal(err)
	}
	waited("4 days")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE sessions SET created_at = now() - interval '9 days', last_used_at = now() - interval '9 days' WHERE user_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`UPDATE users SET created_at = now() - interval '9 days' WHERE id = $1`,
		`UPDATE user_phones SET verified_at = now() - interval '9 days', last_signin_at = now() - interval '9 days', last_used_at = NULL WHERE user_id = $1`,
		`UPDATE user_devices SET last_signin_at = now() - interval '9 days' WHERE user_id = $1`} {
		if _, err := w.env.DB.Admin.Exec(ctx, q, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := del(req, false); err != nil {
		t.Fatal(err)
	}
	if alive() != 0 {
		t.Fatal("not deleted")
	}
	if st, _ := c.do("GET", "/v1/me", nil); st != 401 {
		t.Fatalf("its session still answers: %d", st)
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'account.delete' AND target = $1 AND detail->>'how' = 'asked'`, id); n != 1 {
		t.Fatal("the deletion was not recorded as asked for")
	}
	if n := w.one(t, `SELECT count(*) FROM data_requests WHERE id = $1 AND outcome = 'done' AND closed_by = 'cli:ada' AND contact = 't•••@example.test'`, req); n != 1 {
		t.Fatal("the request was not closed, or keeps where it came from")
	}
	refusedFor(t, del(req, false), "no open request")
}

// What keeps a person from deleting their account keeps staff from it: a
// business, an authority's open request. One used since the warning goes
// only when the command says so. Nobody told, no wait begun.
func TestDeleteAccountForStops(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	const ada, bisi = "+2348031230941", "+2348031230942"
	person := func(n string) uuid.UUID {
		_, made := phoneIn(t, w, sms, n, nil)
		return uuid.MustParse(made["user_id"].(string))
	}
	adaID, bisiID := person(ada), person(bisi)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	req := w.dataRequest(t, "delete", ada)

	exec(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'viewer')`, w.env.Tenant, adaID)
	_, _, err := w.srv.WarnDeletion(ctx, ada, req, "cli:ada")
	refusedFor(t, err, "part of a business")
	exec(`UPDATE memberships SET role = 'owner' WHERE user_id = $1`, adaID)
	_, _, err = w.srv.WarnDeletion(ctx, ada, req, "cli:ada")
	refusedFor(t, err, "own a business")
	exec(`DELETE FROM memberships WHERE user_id = $1`, adaID)

	// Nothing to write with: no wait.
	w.srv.CodeSMS = nil
	_, _, err = w.srv.WarnDeletion(ctx, ada, req, "cli:ada")
	refusedFor(t, err, "nobody could be written to")
	if w.one(t, `SELECT count(*) FROM data_requests WHERE warned_at IS NOT NULL`) != 0 {
		t.Fatal("the wait began with nobody told")
	}
	w.srv.CodeSMS = sms
	if _, _, err := w.srv.WarnDeletion(ctx, ada, req, "cli:ada"); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE data_requests SET warned_at = now() - interval '4 days'`)

	// The wait is one account's: not another's, by the same request.
	refusedFor(t, w.srv.DeleteAccountFor(ctx, bisi, req, "note", "cli:ada", true), "not written to")
	// A request of the police that came meanwhile.
	exec(`INSERT INTO lawful_requests (id, authority, reference, legal_basis, person_id, scope_from, scope_to, received_at, recorded_by)
		VALUES (gen_random_uuid(), 'Police', 'R1', 'Order', $1, now() - interval '9 days', now(), now(), 'x')`, adaID)
	refusedFor(t, w.srv.DeleteAccountFor(ctx, ada, req, "note", "cli:ada", true), "authority's request")
	exec(`UPDATE lawful_requests SET state = 'refused', refused_reason = 'x'`)

	refusedFor(t, w.srv.DeleteAccountFor(ctx, ada, req, "note", "cli:ada", false), "it was used since")
	if err := w.srv.DeleteAccountFor(ctx, ada, req, "proved it is theirs", "cli:ada", true); err != nil {
		t.Fatal(err)
	}
	if w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND deleted_at IS NULL`, adaID) != 0 || w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND deleted_at IS NULL`, bisiID) != 1 {
		t.Fatal("not the one account")
	}
}

// Once warned, whatever the person does while signed in keeps the account,
// though they used it minutes before the warning: on a phone, in a browser
// and in a chat.
func TestAnyUseAfterTheWarningCounts(t *testing.T) {
	ctx := context.Background()
	w, sms := phoneWorld(t)
	const tolu = "+2348031230943"
	app, made := phoneIn(t, w, sms, tolu, appDevice(uuid.NewString()))
	id := made["user_id"].(string)
	browser, _ := phoneIn(t, w, sms, tolu, nil)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO whatsapp_bindings (user_id, number) VALUES ($1, $2)`, id, tolu); err != nil {
		t.Fatal(err)
	}
	req := w.dataRequest(t, "delete", tolu)
	for name, use := range map[string]func(){
		"the app":   func() { app.must(200, "GET", "/v1/me", nil) },
		"a browser": func() { browser.must(200, "GET", "/v1/me", nil) },
		"WhatsApp": func() {
			if _, err := w.env.Store.Pool.Exec(ctx, `SELECT taskiem_binding_touch('whatsapp', $1, 90)`, id); err != nil {
				t.Fatal(err)
			}
		},
	} {
		use()
		if _, _, err := w.srv.WarnDeletion(ctx, tolu, req, "cli:ada"); err != nil {
			t.Fatal(err)
		}
		used := func() int {
			return w.one(t, `SELECT count(*) FROM data_requests WHERE taskiem_person_last_used(person_id) > warned_at`)
		}
		if used() != 0 {
			t.Fatalf("%s: used before anything was done", name)
		}
		use()
		if used() != 1 {
			t.Errorf("%s: used after the warning, and it does not count", name)
		}
	}
	// A browser's session ends when it was going to.
	if n := w.one(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND device_id IS NULL AND last_used_at IS NOT NULL AND expires_at < now() + interval '13 hours'`, id); n != 1 {
		t.Error("a browser's session is renewed by use")
	}
}

// The log is for Taskiem's own staff: a business's transaction reads none
// of it, and finds no one's account.
func TestDataRequestsAreThePlatforms(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.dataRequest(t, "copy", "tolu@example.test")
	for _, q := range []string{`SELECT count(*) FROM taskiem_ops_data_requests(true)`, `SELECT count(*) FROM taskiem_ops_account(NULL, 'tolu@example.test', NULL)`,
		`SELECT count(*) FROM taskiem_ops_data_request_add('copy', 'a@b.test', 'x', current_date, 'x')`, `SELECT count(taskiem_ops_data_request_close(1, 'done', 'x', 'xxx', 'x'))`,
		`SELECT count(taskiem_ops_data_request_warned(1, gen_random_uuid()))`, `SELECT count(taskiem_ops_data_request_hold(1, gen_random_uuid(), '1 day'))`, `SELECT count(*) FROM data_requests`} {
		err := db.InTenantTx(ctx, w.env.Store.Pool, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
			var n int
			return tx.QueryRow(ctx, q).Scan(&n)
		})
		if err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("%s: %v", q, err)
		}
	}
	if _, _, err := api.AddDataRequest(ctx, w.env.Store.Pool, "copy", "Tolu", "x", time.Time{}, "cli:ada"); err == nil {
		t.Error("a request with nowhere to answer")
	}
	if _, _, err := api.AddDataRequest(ctx, w.env.Store.Pool, "copy", "a@b.test", "x", time.Now().AddDate(0, 0, 2), "cli:ada"); err == nil {
		t.Error("a request received the day after tomorrow")
	}
}

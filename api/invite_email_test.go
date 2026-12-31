package api_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/alerts"
)

type deadMail struct{}

func (deadMail) Send(context.Context, string, []string, []byte) error { return errors.New("refused") }

// Inviting someone emails them (docs/governance.md, Members and
// invitations): someone new gets a link that makes their account and lets
// them in; someone with an account is asked to sign in and accept; someone
// added with a password is told; giving a member a role emails nobody.
func TestInvitingEmailsThePerson(t *testing.T) {
	w := passkeyWorld(t)
	w.srv.RequireAdminPasskeys = false
	mail := mailWorld(t, w)
	acme := w.tenant(t, "Acme Foods", "owner@acme.test")
	beta := w.tenant(t, "Beta", "owner@beta.test")
	// to is what the last request sent an address.
	to := func(before int, email string) string {
		t.Helper()
		w.srv.WaitBackground()
		sent := mail.all()[before:]
		if len(sent) != 1 || !strings.Contains(sent[0], "To: "+email) {
			t.Fatalf("emails for %s: %d\n%s", email, len(sent), strings.Join(sent, "\n---\n"))
		}
		return sent[0]
	}

	// Someone new, no password: invited, by a link that lets them in.
	n := len(mail.all())
	out := acme.must(201, "POST", "/v1/members", map[string]any{"email": "ada@new.test", "name": "Ada", "roles": []string{"viewer"}})
	if out["delivery"] != "email" {
		t.Fatalf("answer: %v", out)
	}
	msg := to(n, "ada@new.test")
	link := invitationLink.FindStringSubmatch(msg)
	if link == nil || !strings.Contains(msg, "Acme Foods") || strings.Contains(msg, "through") {
		t.Fatalf("the invitation:\n%s", msg)
	}
	if l := acme.must(200, "GET", "/v1/invitations", nil)["invitations"].([]any); len(l) != 1 {
		t.Fatalf("pending: %v", l)
	}
	if l := acme.must(200, "GET", "/v1/members", nil)["members"].([]any); len(l) != 1 {
		t.Fatalf("a member before accepting: %v", l)
	}

	// Sent again: a new link, and the old one stops.
	ada := out["user_id"].(string)
	beta.must(404, "POST", "/v1/invitations/"+ada+"/send", nil)
	n = len(mail.all())
	if again := acme.must(200, "POST", "/v1/invitations/"+ada+"/send", nil); again["delivery"] != "email" {
		t.Fatalf("again: %v", again)
	}
	second := invitationLink.FindStringSubmatch(to(n, "ada@new.test"))
	anon := &client{t: t, base: w.base}
	anon.must(400, "POST", "/v1/auth/invitation/options", map[string]any{"token": link[1]})
	in, _, _ := acceptLink(t, w, second[1], 200)
	in.must(200, "GET", "/v1/workflows", nil)
	acme.must(404, "POST", "/v1/invitations/"+ada+"/send", nil)

	// Someone with an account elsewhere: the same answer, sign in and accept.
	n = len(mail.all())
	if out := acme.must(201, "POST", "/v1/members", map[string]any{"email": "owner@beta.test", "roles": []string{"viewer"}}); out["delivery"] != "email" {
		t.Fatalf("answer: %v", out)
	}
	if m := to(n, "owner@beta.test"); strings.Contains(m, "#token=") || !strings.Contains(m, "https://app.taskiem.test/login") {
		t.Fatalf("an account holder's invitation:\n%s", m)
	}

	// Added with a password: in at once, and told, never the password.
	n = len(mail.all())
	acme.must(201, "POST", "/v1/members", map[string]any{"email": "bisi@new.test", "password": testPassword, "roles": []string{"viewer"}})
	if m := to(n, "bisi@new.test"); !strings.Contains(m, "You were added to Acme Foods") || strings.Contains(m, testPassword) {
		t.Fatalf("added:\n%s", m)
	}
	w.login(t, "bisi@new.test", testPassword)

	// A role for a member: no email, and no word of one.
	n = len(mail.all())
	if out := acme.must(201, "POST", "/v1/members", map[string]any{"email": "bisi@new.test", "roles": []string{"builder"}}); out["delivery"] != nil {
		t.Fatalf("answer: %v", out)
	}
	w.srv.WaitBackground()
	if got := mail.all()[n:]; len(got) != 0 {
		t.Fatalf("a role emailed: %v", got)
	}

	// An address is emailed only so often.
	st := 0
	for range 8 {
		st, _ = acme.do("POST", "/v1/members", map[string]any{"email": "many@new.test", "roles": []string{"viewer"}})
	}
	if st != 429 {
		t.Fatalf("eight invitations to one address: %d", st)
	}

	// The mail server refusing: the inviter is told, the invitation stands.
	w.srv.Alerts = &alerts.Alerter{Mailer: deadMail{}, From: "no-reply@taskiem.test"}
	if out := acme.must(201, "POST", "/v1/members", map[string]any{"email": "chi@new.test", "roles": []string{"viewer"}}); out["delivery"] != "failed" {
		t.Fatalf("answer: %v", out)
	}
	// No mail server at all: said too.
	w.srv.Alerts = nil
	if out := acme.must(201, "POST", "/v1/members", map[string]any{"email": "dan@new.test", "password": testPassword, "roles": []string{"viewer"}}); out["delivery"] != "none" {
		t.Fatalf("answer: %v", out)
	}
}

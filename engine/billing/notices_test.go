package billing_test

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/billing"
)

// pickyMail refuses some addresses, and counts what each other one got.
type pickyMail struct {
	refuse map[string]bool
	got    map[string]int
	tried  map[string]int
}

func (m *pickyMail) Send(_ context.Context, _ string, to []string, _ []byte) error {
	for _, a := range to {
		m.tried[a]++
	}
	for _, a := range to {
		if m.refuse[a] || m.refuse["*"] {
			return errors.New("550 no such mailbox")
		}
	}
	for _, a := range to {
		m.got[a]++
	}
	return nil
}

// owners gives a tenant on its trial owners who have these addresses, and
// answers what its emails go through.
func (w *world) owners(t *testing.T, tenant uuid.UUID, emails ...string) *pickyMail {
	t.Helper()
	for _, e := range emails {
		if _, err := w.e.DB.Admin.Exec(ctx, `WITH u AS (INSERT INTO users (id, email, name) VALUES (gen_random_uuid(), $2, 'x') RETURNING id)
			INSERT INTO memberships (tenant_id, user_id, role) SELECT $1, id, 'owner' FROM u`, tenant, e); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.svc.Ensure(ctx, tenant, "test"); err != nil {
		t.Fatal(err)
	}
	m := &pickyMail{refuse: map[string]bool{}, got: map[string]int{}, tried: map[string]int{}}
	w.svc.Mailer = m
	return m
}

func (w *world) tick(t *testing.T) {
	t.Helper()
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
}

// An unpaid plan is in the owners' bell, which pushes it, one item until it
// is paid: not paid, then paused, then gone.
func TestAnUnpaidPlanIsInTheBell(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	w.owners(t, tenant, "ada@acme.test")
	told := func() string {
		t.Helper()
		var s *string
		if err := w.e.DB.Admin.QueryRow(ctx, `SELECT string_agg(n.title || ' | ' || n.body || ' | ' || n.link, '; ') FROM notifications n JOIN users u ON u.id = n.user_id
			WHERE n.tenant_id = $1 AND n.group_key = 'plan:unpaid' AND n.read_at IS NULL AND u.email = 'ada@acme.test'`, tenant).Scan(&s); err != nil {
			t.Fatal(err)
		}
		if s == nil {
			return ""
		}
		return *s
	}
	w.tick(t)
	if got := told(); got != "" {
		t.Fatalf("on the trial: %q", got)
	}
	w.clock.set(w.sub(t, tenant).TrialEnd.Add(time.Minute))
	w.tick(t)
	if got := told(); !strings.HasPrefix(got, "Your Taskiem plan was not paid | Pay by ") || !strings.HasSuffix(got, ", or your reports and automations pause. | /settings/billing") {
		t.Fatalf("not paid: %q", got)
	}
	for _, d := range []int{3, 2, 3} {
		w.clock.add(time.Duration(d) * 24 * time.Hour)
		w.tick(t)
	}
	if got := told(); got != "Your reports and automations are paused | Your Taskiem plan is not paid. Pay it to turn them back on. | /settings/billing" {
		t.Fatalf("paused: %q", got)
	}
	w.checkoutAndPay(t, tenant, "")
	if got := told(); got != "" {
		t.Fatalf("paid: %q", got)
	}
	// Ended, then a plan chosen again.
	if _, err := w.svc.Cancel(ctx, tenant, false, "user:u1"); err != nil {
		t.Fatal(err)
	}
	w.clock.set(w.sub(t, tenant).PeriodEnd.Add(time.Minute))
	w.tick(t)
	if got := told(); w.sub(t, tenant).Status != billing.StatusCancelled || !strings.HasPrefix(got, "Your Taskiem plan has ended | ") {
		t.Fatalf("ended: %q", got)
	}
	w.checkoutAndPay(t, tenant, "starter")
	if got := told(); got != "" {
		t.Fatalf("chosen again: %q", got)
	}
}

// An owner's address that fails is tried again alone, and given up in the
// end; the others hear once.
func TestAPlanEmailThatFailsIsTriedAgain(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	m := w.owners(t, tenant, "good@acme.test", "bad@acme.test", "234@phone.taskiem.invalid")
	m.refuse["bad@acme.test"] = true
	w.clock.set(w.sub(t, tenant).TrialEnd.Add(time.Minute))
	w.tick(t)
	if want := map[string]int{"good@acme.test": 1}; !maps.Equal(m.got, want) || m.tried["bad@acme.test"] != 1 || m.tried["234@phone.taskiem.invalid"] != 0 {
		t.Fatalf("first: got %v, tried %v", m.got, m.tried)
	}
	w.tick(t)
	if m.tried["bad@acme.test"] != 1 {
		t.Error("tried again at once")
	}
	w.clock.add(11 * time.Minute)
	w.tick(t)
	if m.got["good@acme.test"] != 1 || m.tried["bad@acme.test"] != 2 {
		t.Fatalf("later: got %v, tried %v", m.got, m.tried)
	}
	m.refuse = map[string]bool{}
	w.clock.add(21 * time.Minute)
	w.tick(t)
	w.tick(t)
	if want := map[string]int{"good@acme.test": 1, "bad@acme.test": 1}; !maps.Equal(m.got, want) {
		t.Fatalf("in the end: %v", m.got)
	}
	var n int
	var done bool
	if err := w.e.DB.Admin.QueryRow(ctx, `SELECT sent_n, send_at IS NULL AND body IS NULL AND left_to IS NULL FROM billing_notices WHERE tenant_id = $1`, tenant).Scan(&n, &done); err != nil || n != 2 || !done {
		t.Errorf("kept: to %d, done %v (%v)", n, done, err)
	}

	// One that never works is given up, without the others hearing again.
	m.refuse["bad@acme.test"] = true
	w.clock.add(3 * 24 * time.Hour)
	w.tick(t)
	if _, err := w.e.DB.Admin.Exec(ctx, `UPDATE subscriptions SET next_action_at = NULL WHERE tenant_id = $1`, tenant); err != nil { // and nothing new to say
		t.Fatal(err)
	}
	good, tried := m.got["good@acme.test"], m.tried["bad@acme.test"]
	for range 40 {
		w.clock.add(100 * time.Minute)
		w.tick(t)
	}
	if n := m.tried["bad@acme.test"] - tried; n < 5 || n > 14 || m.got["good@acme.test"] != good {
		t.Errorf("tried %d times more; the other heard %d times, was %d", n, m.got["good@acme.test"], good)
	}
	if err := w.e.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM billing_notices WHERE send_at IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d are still tried (%v)", n, err)
	}
}

// The one warning that orders stop is not lost when the mail server is down
// that minute; and nobody is asked to pay for what they paid meanwhile.
func TestAPlanEmailWaitsForTheMailServer(t *testing.T) {
	w := newWorld(t)
	tenant := w.e.Tenant
	m := w.owners(t, tenant, "ada@acme.test")
	w.svc.Mailer = nil
	w.clock.set(w.sub(t, tenant).TrialEnd.Add(time.Minute))
	for range 25 { // to seven days before orders stop, saying nothing
		w.tick(t)
		if s := w.sub(t, tenant); s.Status == billing.StatusDegraded {
			w.clock.set(*s.NextActionAt)
			break
		}
		w.clock.add(24 * time.Hour)
	}
	w.svc.Mailer = m
	m.refuse["*"] = true
	w.tick(t)
	if m.got["ada@acme.test"] != 0 || w.sub(t, tenant).NextActionAt != nil {
		t.Fatalf("before: %v, %v", m.got, w.sub(t, tenant).NextActionAt)
	}
	m.refuse = map[string]bool{}
	w.clock.add(11 * time.Minute)
	w.tick(t)
	if m.got["ada@acme.test"] != 1 {
		t.Fatalf("when the mail server is back: %v", m.got)
	}

	other := w.e.AddTenant(t)
	m = w.owners(t, other, "bisi@bisi.test")
	m.refuse["*"] = true
	w.clock.set(w.sub(t, other).TrialEnd.Add(time.Minute))
	w.tick(t)
	if m.tried["bisi@bisi.test"] != 1 {
		t.Fatalf("not reminded: %v", m.tried)
	}
	res, err := w.svc.Checkout(ctx, other, billing.CheckoutRequest{}, "user:x")
	if err != nil {
		t.Fatal(err)
	}
	w.pay.pay(res.Reference, res.Invoice.TotalKobo)
	m.refuse = map[string]bool{}
	if err := w.svc.HandleWebhook(ctx, "paystack", signed(chargeSuccess(res.Reference, res.Invoice.TotalKobo)), chargeSuccess(res.Reference, res.Invoice.TotalKobo)); err != nil {
		t.Fatal(err)
	}
	w.clock.add(11 * time.Minute)
	w.tick(t)
	var sent int
	if err := w.e.DB.Admin.QueryRow(ctx, `SELECT sent_n FROM billing_notices WHERE tenant_id = $1 AND kind = 'past_due'`, other).Scan(&sent); err != nil || sent != 0 {
		t.Errorf("asked to pay for what was paid: %d (%v)", sent, err)
	}
}

package alerts

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

type mailbox struct {
	sent []string
	err  error
}

func (m *mailbox) Send(_ context.Context, _ string, to []string, msg []byte) error {
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, strings.Join(to, ",")+"\n"+string(msg))
	return nil
}

// Setup problems, by email (Settings > Notifications): sent once to an owner
// with no chat linked, never to an address nobody confirmed or to a person
// who turned it off, and tried again when the mail server refuses.
func TestSetupProblemsByEmail(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	tenant := d.SeedTenant(t, nil).ID
	owner := func(email string, confirmed bool) uuid.UUID {
		t.Helper()
		id := uuid.Must(uuid.NewV7())
		if _, err := d.Admin.Exec(ctx, `INSERT INTO users (id, email, status, email_verified_at) VALUES ($1, $2, 'active', CASE WHEN $3 THEN now() END)`, id, email, confirmed); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Admin.Exec(ctx, `INSERT INTO memberships (user_id, tenant_id, role) VALUES ($1, $2, 'owner')`, id, tenant); err != nil {
			t.Fatal(err)
		}
		return id
	}
	owner("ada@foods.test", true)
	owner("mistyped@foods.test", false)
	off := owner("bola@foods.test", true)
	if _, err := d.Admin.Exec(ctx, `INSERT INTO notification_settings (tenant_id, user_id, kind, chat, email) VALUES ($1, $2, 'setup', true, false)`, tenant, off); err != nil {
		t.Fatal(err)
	}
	al := Alert{Kind: "stock.old_columns", Dedup: "x", Title: "Your stock needs a look", Body: "Open Stock.", Link: "/stock"}
	if err := db.InTenantTx(ctx, d.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := TellOwners(ctx, tx, tenant, al)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	box := &mailbox{err: errors.New("421 later")}
	a := &Alerter{Pool: d.App, Mailer: box, From: "taskiem@demo.test", PublicURL: "https://app.taskiem.test"}
	if err := a.Emails(ctx); err != nil || len(box.sent) != 0 {
		t.Fatalf("refused: %v %v", err, box.sent)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE alert_emails SET claimed_until = now() - interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	box.err = nil
	for range 2 {
		if err := a.Emails(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(box.sent) != 1 || !strings.HasPrefix(box.sent[0], "ada@foods.test\n") || !strings.Contains(box.sent[0], "Your stock needs a look") || !strings.Contains(box.sent[0], "https://app.taskiem.test/stock") {
		t.Fatalf("sent: %q", box.sent)
	}
}

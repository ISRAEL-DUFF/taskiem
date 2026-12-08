package db

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01300 (customers by voice, the review's fixes) puts right the app
// threads whose number moved before it: subject_id becomes the subject of
// the number the thread shows. A thread marked apart as a phone that
// changed hands keeps its mark; a WhatsApp thread, and an app thread with
// no number shown, are left. It goes down (the subjects stay put right)
// and up again.
func TestCustomerVoiceFixesMigrationBackfill(t *testing.T) {
	dsn := emptyDatabase(t)
	ctx := context.Background()
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB := stdlib.OpenDB(*cfg)
	defer func() { _ = sqlDB.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, mustSub(migrations, "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, 1290); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()

	tenant := uuid.New()
	moved, marked, whatsapp, none := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	markedSubject := "subject-old-2:" + marked.String()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// The tenant and people the rows belong to are not made: their
	// foreign keys are not checked for this.
	if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		id      uuid.UUID
		line    string
		subject string
		who     string
	}{
		{moved, "app", "subject-old", `{"number": {"subject": "subject-now"}}`},
		{marked, "app", markedSubject, `{"number": {"subject": "subject-now-2"}}`},
		{whatsapp, "whatsapp", "subject-wa", `{"number": {"subject": "subject-other"}}`},
		{none, "app", "subject-none", `{}`},
	} {
		number := "app"
		if r.line == "whatsapp" {
			number = "pn-1"
		}
		if _, err := tx.Exec(ctx, `INSERT INTO customer_conversations (id, tenant_id, phone_number_id, subject_id, who, line, person_id)
			VALUES ($1, $2, $3, $4, $5::jsonb, $6, CASE WHEN $6 = 'app' THEN gen_random_uuid() END)`, r.id, tenant, number, r.subject, r.who, r.line); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	check := func(when string) {
		t.Helper()
		for id, want := range map[uuid.UUID]string{moved: "subject-now", marked: markedSubject, whatsapp: "subject-wa", none: "subject-none"} {
			var got string
			if err := conn.QueryRow(ctx, `SELECT subject_id FROM customer_conversations WHERE id = $1`, id).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("%s: thread's subject %q, want %q", when, got, want)
			}
		}
	}
	if _, err := p.UpTo(ctx, 1300); err != nil {
		t.Fatal(err)
	}
	check("up")
	if _, err := p.DownTo(ctx, 1290); err != nil {
		t.Fatal(err)
	}
	check("down")
	if _, err := p.UpTo(ctx, 1300); err != nil {
		t.Fatal(err)
	}
	check("up again")
}

package publicweb

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/schools"
)

// The family page's question check through the database, as the public
// role (docs/spec/voice.md §36): a link minted with the school's voice
// minutes takes 20 questions a day; voice counts its seconds in the
// school's month, and is refused over it, with voice off, or with the
// school's voice notes switch off; a link with no minutes has no voice;
// an unknown token nothing.
func TestFamilyQuestionsThroughTheDatabase(t *testing.T) {
	env := rt.New(t)
	ctx := context.Background()
	minutes := 1
	inv := &invoicing.Invoices{Pool: env.DB.App, Vault: env.Vault, PageBase: "https://" + formHost}
	s := &schools.Schools{Pool: env.DB.App, Vault: env.Vault, Invoices: inv, VoiceMinutes: func(context.Context, uuid.UUID) (int, error) { return minutes, nil }}
	var fam schools.Family
	mint := func() []byte {
		t.Helper()
		var link schools.FamilyLinkMinted
		if err := db.InTenantTx(ctx, env.DB.App, []uuid.UUID{env.Tenant}, func(tx pgx.Tx) error {
			var err error
			link, err = s.MintFamilyLink(ctx, tx, env.Tenant, fam.ID, "message", "user:ada")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return schools.FamilyTokenHash(link.URL[strings.LastIndex(link.URL, "/")+1:])
	}
	if err := db.InTenantTx(ctx, env.DB.App, []uuid.UUID{env.Tenant}, func(tx pgx.Tx) error {
		if _, err := schools.SetEnabled(ctx, tx, env.Tenant, true, "user:ada"); err != nil {
			return err
		}
		var err error
		fam, err = s.AddFamily(ctx, tx, env.Tenant, []schools.GuardianIn{{Name: "Ngozi Eze", Phone: "08031234567"}}, "user:ada")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	h := mint()
	v := DBFamilyVoices{Pool: env.DB.PublicPool(t, 2)}
	ask := func(h []byte, kind string, seconds int, record bool) string {
		t.Helper()
		got, err := v.Question(ctx, h, kind, seconds, record)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	// The school's voice notes switch (Languages): never set, or off, no
	// Ask by voice; typed still asked.
	if got := ask(h, "voice", 0, false); got != "off" {
		t.Fatalf("voice notes never set: %q", got)
	}
	if _, err := env.DB.Admin.Exec(ctx, `INSERT INTO tenant_channel_settings (tenant_id, voice_notes, updated_by) VALUES ($1, false, 'user:ada')`, env.Tenant); err != nil {
		t.Fatal(err)
	}
	if got := ask(h, "voice", 0, false); got != "off" {
		t.Fatalf("voice notes off: %q", got)
	}
	if got := ask(h, "typed", 0, false); got != "ok" {
		t.Fatalf("typed with voice notes off: %q", got)
	}
	if _, err := env.DB.Admin.Exec(ctx, `UPDATE tenant_channel_settings SET voice_notes = true WHERE tenant_id = $1`, env.Tenant); err != nil {
		t.Fatal(err)
	}
	if got := ask(h, "voice", 0, false); got != "ok" {
		t.Fatalf("may ask: %q", got)
	}
	if got := ask(h, "voice", 40, true); got != "ok" {
		t.Fatalf("by voice: %q", got)
	}
	var heard int
	if err := env.DB.Admin.QueryRow(ctx, `SELECT COALESCE(sum(seconds), 0) FROM voice_answers_heard WHERE tenant_id = $1 AND user_id IS NULL`, env.Tenant).Scan(&heard); err != nil || heard != 40 {
		t.Fatalf("counted: %d %v", heard, err)
	}
	// Over the school's minute: refused by voice, typed still asked.
	if got := ask(h, "voice", 30, true); got != "over" {
		t.Fatalf("over: %q", got)
	}
	for i := 0; i < 19; i++ {
		if got := ask(h, "typed", 0, true); got != "ok" {
			t.Fatalf("typed %d: %q", i, got)
		}
	}
	if got := ask(h, "typed", 0, true); got != "limited" {
		t.Fatalf("the 21st: %q", got)
	}
	// Voice off for the school.
	if _, err := env.DB.Admin.Exec(ctx, `INSERT INTO tenant_voice_settings (tenant_id, voice_on) VALUES ($1, false)`, env.Tenant); err != nil {
		t.Fatal(err)
	}
	minutes = 0 // no limit, on a fresh link
	h2 := mint()
	if got := ask(h2, "voice", 5, false); got != "off" {
		t.Fatalf("voice off: %q", got)
	}
	if _, err := env.DB.Admin.Exec(ctx, `UPDATE tenant_voice_settings SET voice_on = true WHERE tenant_id = $1`, env.Tenant); err != nil {
		t.Fatal(err)
	}
	if got := ask(h2, "voice", 5, true); got != "ok" {
		t.Fatalf("no limit: %q", got)
	}
	// A link minted with no voice; a token nobody minted.
	s.VoiceMinutes = nil
	if got := ask(mint(), "voice", 5, false); got != "off" {
		t.Fatalf("no voice on the link: %q", got)
	}
	if got := ask(schools.FamilyTokenHash(strings.Repeat("A", 32)), "typed", 0, true); got != "" {
		t.Fatalf("unknown: %q", got)
	}
	if _, err := env.DB.Admin.Exec(ctx, `UPDATE school_family_links SET expires_at = now() - interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	if got := ask(h, "typed", 0, true); got != "expired" {
		t.Fatalf("expired: %q", got)
	}
}

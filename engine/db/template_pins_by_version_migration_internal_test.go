package db

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01670 (template pins by version): a version that is not a draft and
// lacks a pin for a workflow its template steps use, at any depth, is
// pinned to that workflow's published version; a pin already written
// learns which version it copied and keeps it; a draft, a workflow with
// no published version and another business's workflow are left alone.
// It goes down and up again.
func TestTemplatePinsByVersionMigration(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 1669); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := conn.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	id := func(kind string, n int) string { return fmt.Sprintf("00000000-0000-0000-0000-%04s%08d", kind, n) }
	const acme, other = 1, 2
	exec(`INSERT INTO tenants (id, name, plan_id) VALUES ($1, 'Acme', gen_random_uuid()), ($2, 'Other', gen_random_uuid())`, id("aaaa", acme), id("aaaa", other))
	workflow := func(tenant, n int) string {
		exec(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES ($1, $2, $3, gen_random_uuid())`, id("bbbb", n), id("aaaa", tenant), fmt.Sprintf("Workflow %d", n))
		return id("bbbb", n)
	}
	// uses is a definition whose template steps name the workflows given,
	// the second inside a branch; with outputs it is callable.
	uses := func(note string, outputs bool, callables ...string) string {
		def := `{"schema":"wd/v1","name":"` + note + `","trigger":{"type":"manual"},"steps":[{"id":"first","type":"transform","config":{"output":{"a":1}}}`
		for i, c := range callables {
			step := fmt.Sprintf(`{"id":"use%d","type":"template","workflow":"%s"}`, i, c)
			if i > 0 {
				step = fmt.Sprintf(`{"id":"if%d","type":"branch","config":{"then":[%s]}}`, i, step)
			}
			def += "," + step
		}
		def += `]`
		if outputs {
			def += `,"outputs":[{"name":"a","type":"integer","value":"=steps.first.output.a"}]`
		}
		return def + `}`
	}
	version := func(tenant int, wf string, v int, state, def string) {
		exec(`INSERT INTO workflow_versions (workflow_id, version, tenant_id, definition, digest, state) VALUES ($1, $2, $3, $4::text::jsonb, sha256($4::text::bytea), $5)`,
			wf, v, id("aaaa", tenant), def, state)
		if state == "published" {
			exec(`UPDATE workflows SET active_version = $2 WHERE id = $1`, wf, v)
		}
	}
	inner, callable, unpublished, plain := workflow(acme, 1), workflow(acme, 2), workflow(acme, 3), workflow(acme, 4)
	version(acme, inner, 1, "published", uses("inner", true))
	version(acme, callable, 1, "deprecated", uses("callable, first", true))
	version(acme, callable, 2, "published", uses("callable, second", true, inner))
	version(acme, unpublished, 1, "draft", uses("never published", true))
	version(acme, plain, 1, "published", uses("no outputs", false))

	late, early, draft, stuck, theirs := workflow(acme, 10), workflow(acme, 11), workflow(acme, 12), workflow(acme, 13), workflow(other, 14)
	// Published with no pin: saved before its callable workflow was.
	version(acme, late, 1, "published", uses("late", false, callable))
	// Pinned when saved, to the callable workflow's first version.
	version(acme, early, 1, "deprecated", uses("early", false, callable))
	exec(`INSERT INTO workflow_template_pins (tenant_id, workflow_id, version, template_id, digest, template)
		VALUES ($1, $2, 1, $3, '\x00', jsonb_build_object('id', $3::text, 'definition', $4::jsonb))`, id("aaaa", acme), early, callable, uses("callable, first", true))
	version(acme, draft, 1, "draft", uses("draft", false, callable))
	version(acme, stuck, 1, "published", uses("stuck", false, unpublished, plain))
	version(other, theirs, 1, "published", uses("theirs", false, callable))

	pins := func(wf string) string {
		t.Helper()
		var got string
		if err := conn.QueryRow(ctx, `SELECT coalesce(string_agg(right(template_id, 1) || '@' || coalesce(source_version::text, '?') || CASE WHEN template IS NULL THEN '' ELSE ' copied' END, ', ' ORDER BY template_id), '')
			FROM workflow_template_pins WHERE workflow_id = $1`, wf).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	check := func() {
		t.Helper()
		for wf, want := range map[string]string{late: "1@1, 2@2", early: "2@1 copied", draft: "", stuck: "", theirs: ""} {
			if got := pins(wf); got != want {
				t.Errorf("workflow %s pins %q, want %q", wf[len(wf)-2:], got, want)
			}
		}
	}
	if _, err := p.UpTo(ctx, 1670); err != nil {
		t.Fatal(err)
	}
	check()
	var forced int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_class WHERE relname IN ('workflow_template_pins', 'workflow_versions', 'workflows') AND relforcerowsecurity`).Scan(&forced); err != nil || forced != 3 {
		t.Errorf("row-level security is forced on %d of the 3 tables (%v)", forced, err)
	}
	if _, err := p.DownTo(ctx, 1669); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM workflow_template_pins`).Scan(&left); err != nil || left != 1 {
		t.Errorf("after going down %d pins are left, want the one copied (%v)", left, err)
	}
	if _, err := p.UpTo(ctx, 1670); err != nil {
		t.Fatal(err)
	}
	check()
}

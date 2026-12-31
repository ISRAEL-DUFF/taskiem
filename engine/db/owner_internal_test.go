package db

import (
	"context"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
)

// TestMigrateAsAPlainOwner: a schema owner with CREATEROLE and nothing more
// (a Xenibase project's owner) applies every migration, and again finds
// nothing to do; the functions left as the owner's still see through row
// security, by the owner's membership.
func TestMigrateAsAPlainOwner(t *testing.T) {
	dsn := emptyDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(context.Background()) }()
	exec := func(sql string) {
		t.Helper()
		if _, err := admin.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	owned, owner := plainOwner(t, dsn)
	if done, err := Migrate(ctx, owned); err != nil || len(done) == 0 {
		t.Fatalf("applied %d: %v", len(done), err)
	}
	// Forced since, as a release from before this left them: put right.
	exec("ALTER TABLE status_incidents FORCE ROW LEVEL SECURITY")
	if done, err := Migrate(ctx, owned); err != nil || len(done) != 0 {
		t.Fatalf("again, applied %d: %v", len(done), err)
	}
	// The functions that stay the owner's work as they do for a superuser's.
	exec("SELECT taskiem_status_open('incident', 'Down', '{api}', NULL, NULL, 'investigating', 'major_outage', 'We are looking.', 'test')")
	// The app's role is held to row security all the same.
	var secured, forced, all int
	if err := admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE relrowsecurity), count(*) FILTER (WHERE relforcerowsecurity), count(*)
		FROM pg_class WHERE relname IN ('tenants', 'runs', 'secrets', 'status_incidents')`).Scan(&secured, &forced, &all); err != nil || secured != 4 || forced != 0 || all != 4 {
		t.Fatalf("row security on %d of %d, forced on %d: %v", secured, all, forced, err)
	}
	exec("INSERT INTO tenants (id, name, plan_id) VALUES (gen_random_uuid(), 'Ada', gen_random_uuid())")
	exec("SET ROLE taskiem_app")
	var seen int
	if err := admin.QueryRow(ctx, "SELECT count(*) FROM tenants").Scan(&seen); err != nil || seen != 0 {
		t.Fatalf("with no tenant in scope the app sees %d: %v", seen, err)
	}
	exec("RESET ROLE")
	var inherits bool
	if err := admin.QueryRow(ctx, `SELECT pg_has_role($1, 'taskiem_dispatch', 'USAGE') AND pg_has_role($1, 'taskiem_safety', 'USAGE')`, owner).Scan(&inherits); err != nil || !inherits {
		t.Fatalf("the owner inherits its definers' roles: %v, %v", inherits, err)
	}
}

// plainOwner gives an empty database to a new role that is no superuser,
// and returns its URL as that role, and the role.
func plainOwner(t *testing.T, dsn string) (string, string) {
	t.Helper()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := strings.TrimPrefix(u.Path, "/")
	owner := name + "_owner"
	admin, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(context.Background()) }()
	exec := func(sql string) {
		t.Helper()
		if _, err := admin.Exec(context.Background(), sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec("CREATE ROLE " + owner + " LOGIN CREATEROLE PASSWORD 'pw'")
	t.Cleanup(func() {
		ctx := context.Background()
		c, err := pgx.Connect(ctx, os.Getenv("TASKIEM_TEST_DATABASE_URL"))
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = c.Close(ctx) }()
		// The database first: then the role is left with its memberships.
		for _, sql := range []string{"DROP DATABASE " + name + " WITH (FORCE)", "DROP OWNED BY " + owner + " CASCADE", "DROP ROLE " + owner} {
			if _, err := c.Exec(ctx, sql); err != nil {
				t.Errorf("%s: %v", sql, err)
			}
		}
	})
	exec("ALTER DATABASE " + name + " OWNER TO " + owner)
	// Roles are the whole server's, and other tests have made these: the
	// owner gets what Postgres gives who creates a role, and no more.
	for _, r := range migrationRoles {
		exec("DO $$ BEGIN CREATE ROLE " + r.name + " NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL; END $$")
		exec("GRANT " + r.name + " TO " + owner + " WITH ADMIN TRUE, INHERIT FALSE, SET FALSE")
	}
	u.User = url.UserPassword(owner, "pw")
	return u.String(), owner
}

// What the migrations bring in from the busiest tables is found by an owner
// of either kind, with those tables' row security left alone.
func TestBackfillsFindWhatIsThere(t *testing.T) {
	upTo := func(last string) fs.FS {
		all, out := mustSub(migrations, "migrations"), fstest.MapFS{}
		paths, err := fs.Glob(all, "*.sql")
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			if p[:5] <= last {
				b, err := fs.ReadFile(all, p)
				if err != nil {
					t.Fatal(err)
				}
				out[p] = &fstest.MapFile{Data: b}
			}
		}
		return out
	}
	for _, plain := range []bool{false, true} {
		ctx := context.Background()
		dsn := emptyDatabase(t)
		admin, err := pgx.Connect(ctx, dsn)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = admin.Close(ctx) }()
		as := dsn
		if plain {
			as, _ = plainOwner(t, dsn)
		}
		// As `taskiem migrate` does for each.
		run := func(last string) {
			t.Helper()
			held, err := prepareOwner(ctx, as, DefaultLockTimeout)
			if err != nil || held != plain {
				t.Fatalf("plain %v: held %v (%v)", plain, held, err)
			}
			fsys := upTo(last)
			if held {
				if fsys, err = unforced(fsys); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := migrate(ctx, as, DefaultLockTimeout, fsys); err != nil {
				t.Fatal(err)
			}
		}
		run("01902")
		const tenant = "00000000-0000-0000-0000-0000000000a1"
		if _, err := admin.Exec(ctx, `SET session_replication_role = replica;
			INSERT INTO audit_log (tenant_id, chain_seq, actor_type, actor_id, action, target, detail, prev_hash, hash, at)
				VALUES ('`+tenant+`', 1, 'system', 's', 'billing.payment.unapplied', 'tkm-1', '{"amount_kobo": 1500}', decode(repeat('00', 32), 'hex'), decode(repeat('00', 32), 'hex'), now());
			INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo, done_at, outcome) VALUES ('`+tenant+`', 'T1', 'W-9', 700, now(), 'dropped');
			INSERT INTO ai_interactions (id, tenant_id, round, kind, actor, provider, model, system_digest, messages, outcome, input_tokens, total_tokens)
				VALUES (gen_random_uuid(), '`+tenant+`', 1, 'draft', 'x', 'fake', 'one', 'd', '[]', 'valid', 90, 100);
			INSERT INTO platform_messages (id, tenant_id, channel, purpose, dedup_key, subject_id, sender_name, status, provider, segments, finished_at)
				VALUES (gen_random_uuid(), '`+tenant+`', 'sms', 'code', 'k', 's', 'Ada', 'sent', 'termii', 2, now());
			SET session_replication_role = origin`); err != nil {
			t.Fatal(err)
		}
		run("02270")
		var alarms, used string
		if err := admin.QueryRow(ctx, `SELECT (SELECT string_agg(kind || ' ' || amount_kobo, ', ' ORDER BY kind) FROM money_alarms),
			(SELECT string_agg(kind || ' ' || item || ' ' || units, ', ' ORDER BY kind) FROM platform_usage)`).Scan(&alarms, &used); err != nil {
			t.Fatalf("plain %v: %v", plain, err)
		}
		if alarms != "charged_twice 1500, no_owner 700" || used != "ai fake/one 90, sms termii 2" {
			t.Errorf("plain %v: %q and %q", plain, alarms, used)
		}
	}
}

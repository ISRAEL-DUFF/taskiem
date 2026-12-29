package db

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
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
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := strings.TrimPrefix(u.Path, "/")
	owner := name + "_owner"
	exec := func(sql string) {
		t.Helper()
		if _, err := admin.Exec(ctx, sql); err != nil {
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
	if done, err := Migrate(ctx, u.String()); err != nil || len(done) == 0 {
		t.Fatalf("applied %d: %v", len(done), err)
	}
	// Forced since, as a release from before this left them: put right.
	exec("ALTER TABLE status_incidents FORCE ROW LEVEL SECURITY")
	if done, err := Migrate(ctx, u.String()); err != nil || len(done) != 0 {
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

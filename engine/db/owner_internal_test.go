package db

import (
	"context"
	"net/url"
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
		c, err := pgx.Connect(ctx, dsn)
		if err != nil {
			return
		}
		defer func() { _ = c.Close(ctx) }()
		_, _ = c.Exec(ctx, "DROP OWNED BY "+owner+" CASCADE")
		_, _ = c.Exec(ctx, "REASSIGN OWNED BY "+owner+" TO CURRENT_USER")
		if _, err := c.Exec(ctx, "DROP ROLE "+owner); err != nil {
			t.Errorf("drop the owner: %v", err)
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
	if done, err := Migrate(ctx, u.String()); err != nil || len(done) != 0 {
		t.Fatalf("again, applied %d: %v", len(done), err)
	}
	var inherits bool
	if err := admin.QueryRow(ctx, `SELECT pg_has_role($1, 'taskiem_dispatch', 'USAGE') AND pg_has_role($1, 'taskiem_safety', 'USAGE')`, owner).Scan(&inherits); err != nil || !inherits {
		t.Fatalf("the owner inherits its definers' roles: %v, %v", inherits, err)
	}
}

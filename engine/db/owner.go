package db

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
)

// migrationRoles are the group roles the migrations make. Those that
// define functions are handed them with ALTER FUNCTION … OWNER TO.
var migrationRoles = []struct {
	name    string
	defines bool
}{{"taskiem_app", false}, {"taskiem_dispatch", true}, {"taskiem_public", false}, {"taskiem_safety", true}, {"taskiem_closing", true}, {"taskiem_revenue", true}}

// prepareOwner lets a schema owner who is not a superuser (a Xenibase
// project's, with CREATEROLE) apply the migrations, which hand functions
// to roles they make. Postgres 16 and later ask two things for that, of
// everyone but a superuser: that the owner can SET ROLE to the new owner,
// where creating a role gives only the right to administer it, and that
// the new owner may create in the schema. The owner also inherits the
// roles, so the row policies for taskiem_dispatch cover the few functions
// that stay the owner's. What is already so is left alone.
//
// It reports whether the owner is held to the row security of its own
// tables: neither a superuser nor BYPASSRLS. Those functions, and the
// migrations that change rows already there, are written for an owner who
// is not (they are what a superuser would run), so such an owner's tables
// have row security without FORCE, which holds nobody but a table's owner
// to it: see unforced. The logins Taskiem runs as own nothing, and are
// held to it as ever.
func prepareOwner(ctx context.Context, dsn string, lockTimeout time.Duration) (held bool, err error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return false, err
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return false, err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	var super bool
	var version int
	if err := conn.QueryRow(ctx, `SELECT rolsuper, NOT rolsuper AND NOT rolbypassrls, current_setting('server_version_num')::int
		FROM pg_roles WHERE rolname = current_user`).Scan(&super, &held, &version); err != nil {
		return false, err
	}
	if _, err := conn.Exec(ctx, "SELECT set_config('lock_timeout', $1, false)", strconv.FormatInt(lockTimeout.Milliseconds(), 10)); err != nil {
		return false, err
	}
	if held {
		if err := unforceTables(ctx, conn); err != nil {
			return false, err
		}
	}
	if super || version < 160000 {
		return held, nil
	}
	return held, pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		// Two runs at once take turns; the lock ends with the transaction.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7342020)`); err != nil {
			return err
		}
		for _, r := range migrationRoles {
			var exists bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)`, r.name).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				if _, err := tx.Exec(ctx, "CREATE ROLE "+r.name+" NOLOGIN NOBYPASSRLS"); err != nil {
					return fmt.Errorf("create the role %s (the schema owner needs CREATEROLE): %w", r.name, err)
				}
			}
			if !r.defines {
				continue
			}
			var can, creates bool
			if err := tx.QueryRow(ctx, `SELECT pg_has_role(current_user, $1, 'SET'), has_schema_privilege($1, 'public', 'CREATE')`, r.name).Scan(&can, &creates); err != nil {
				return err
			}
			if !can {
				if _, err := tx.Exec(ctx, "GRANT "+r.name+" TO CURRENT_USER WITH INHERIT TRUE, SET TRUE"); err != nil {
					return fmt.Errorf("make the schema owner a member of %s: %w", r.name, err)
				}
			}
			if !creates {
				if _, err := tx.Exec(ctx, "GRANT USAGE, CREATE ON SCHEMA public TO "+r.name); err != nil {
					return fmt.Errorf("let %s own functions in the schema: %w", r.name, err)
				}
			}
		}
		return nil
	})
}

// force is what makes a table's row security hold its owner too, in the
// migrations as statements and as text they format.
var force = regexp.MustCompile(`(?i)\b(NO\s+)?FORCE\s+ROW\s+LEVEL\s+SECURITY\b`)

// unforced is the migrations for an owner who is held to row security:
// each FORCE ROW LEVEL SECURITY is a NO FORCE one.
func unforced(fsys fs.FS) (fs.FS, error) {
	paths, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, err
	}
	out := fstest.MapFS{}
	for _, p := range paths {
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil, err
		}
		out[p] = &fstest.MapFile{Data: force.ReplaceAll(b, []byte("NO FORCE ROW LEVEL SECURITY")), Mode: 0o444}
	}
	return out, nil
}

// unforceTables does the same for the owner's tables that have it already:
// migrated by a release from before this, or as a superuser, and then
// given to this owner.
func unforceTables(ctx context.Context, conn *pgx.Conn) error {
	rows, err := conn.Query(ctx, `SELECT relname FROM pg_class
		WHERE relnamespace = 'public'::regnamespace AND relkind IN ('r', 'p') AND relforcerowsecurity
		  AND relowner = (SELECT oid FROM pg_roles WHERE rolname = current_user) ORDER BY 1`)
	if err != nil {
		return err
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, t := range tables {
		if _, err := conn.Exec(ctx, "ALTER TABLE public."+pgx.Identifier{t}.Sanitize()+" NO FORCE ROW LEVEL SECURITY"); err != nil { //nolint:misspell // pgx API
			return fmt.Errorf("row security of %s: %w", t, err)
		}
	}
	return nil
}

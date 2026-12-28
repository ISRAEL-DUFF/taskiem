package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// migrationRoles are the group roles the migrations make. Those that
// define functions are handed them with ALTER FUNCTION … OWNER TO.
var migrationRoles = []struct {
	name    string
	defines bool
}{{"taskiem_app", false}, {"taskiem_dispatch", true}, {"taskiem_public", false}, {"taskiem_safety", true}}

// prepareOwner lets a schema owner who is not a superuser (a Xenibase
// project's, with CREATEROLE) apply the migrations, which hand functions
// to roles they make. Postgres 16 and later ask two things for that, of
// everyone but a superuser: that the owner can SET ROLE to the new owner,
// where creating a role gives only the right to administer it, and that
// the new owner may create in the schema. The owner also inherits the
// roles, so the row policies for taskiem_dispatch cover the few functions
// that stay the owner's. What is already so is left alone.
func prepareOwner(ctx context.Context, dsn string) error {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return err
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	var super bool
	var version int
	if err := conn.QueryRow(ctx, `SELECT rolsuper, current_setting('server_version_num')::int FROM pg_roles WHERE rolname = current_user`).Scan(&super, &version); err != nil {
		return err
	}
	if super || version < 160000 {
		return nil
	}
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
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

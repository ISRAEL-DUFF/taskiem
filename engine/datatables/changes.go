package datatables

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
)

// Rows changed (pages §9, migration 00564): a table's rows are kept by
// Xenibase, so Taskiem records when it writes them, for an open page
// over the table to be told (api/pages_live.go) and for the storefront's
// copy of the catalogue to be known behind (storefront.CatalogueBehindTx).
// One row a table, in a short transaction of its own; never a row's
// values.
//
// The mark is written before the write is sent and again after it. The
// first is the one that must not be missed: a write that cannot be
// marked is not sent (the caller's error), so no write of Taskiem's
// leaves a table changed with nothing saying so. The second moves the
// time past the write.
//
// The marks cover Taskiem's own writes only. The business's own access
// to its database does not pass here, so nothing that matters for money
// rests on them alone: an order accepted with no person reads the table
// itself (links.pricesStand).

// MarkRowsChanged records that the tenant's table name had its rows
// written now. tx must have the tenant in scope.
func MarkRowsChanged(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, name string) error {
	if name == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO table_row_changes (tenant_id, table_name, changed_at) VALUES ($1, $2, clock_timestamp())
		ON CONFLICT (tenant_id, table_name) DO UPDATE SET changed_at = clock_timestamp()`, tenant, name)
	return err
}

// MarkStepRowsChanged is MarkRowsChanged for a xenibase@1 step that
// writes rows, in its own transaction. A step that names its table marks
// that table. One that names none (call_function, which can write
// anything) marks every table of the tenant: which it wrote is not
// known, and a table marked that did not change is only read again.
func MarkStepRowsChanged(ctx context.Context, pool *pgxpool.Pool, tenant uuid.UUID, action string, input map[string]any) error {
	if !WritesRows(action) {
		return nil
	}
	name := stepTable(input)
	return db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if name != "" {
			return MarkRowsChanged(ctx, tx, tenant, name)
		}
		_, err := tx.Exec(ctx, `INSERT INTO table_row_changes (tenant_id, table_name, changed_at)
			SELECT tenant_id, name, clock_timestamp() FROM data_tables WHERE tenant_id = $1
			ON CONFLICT (tenant_id, table_name) DO UPDATE SET changed_at = clock_timestamp()`, tenant)
		return err
	})
}

// RowsChanged are when the tenant's tables named last had their rows
// written, by name (a table never written is not there). tx must have
// the tenant in scope.
func RowsChanged(ctx context.Context, tx pgx.Tx, names []string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	if len(names) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT table_name, changed_at FROM table_row_changes WHERE table_name = ANY($1)`, names)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		var at time.Time
		if err := rows.Scan(&n, &at); err != nil {
			return nil, err
		}
		out[n] = at
	}
	return out, rows.Err()
}

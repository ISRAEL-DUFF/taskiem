package db_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// leadingIndex reports whether a valid index of table leads with column
// and, when partial is empty, covers every row; otherwise its predicate
// must be exactly partial (as pg_get_expr prints it).
func leadingIndex(t *testing.T, d *dbtest.DB, table, column, partial string) bool {
	t.Helper()
	var ok bool
	if err := d.Admin.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_index i
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = i.indkey[0]
		WHERE i.indrelid = $1::regclass AND a.attname = $2 AND i.indisvalid
		  AND COALESCE(pg_get_expr(i.indpred, i.indrelid), '') = $3)`, table, column, partial).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	return ok
}

// The retention purge (taskiem_purge_run) deletes a run's timers by
// run_id, and deleting the run checks timers' foreign key: without an
// index on timers.run_id each purged run scanned every timer kept for
// every retained run, twice (F35).
func TestTimersAreIndexedByRun(t *testing.T) {
	d := dbtest.New(t)
	if !leadingIndex(t, d, "timers", "run_id", "") {
		t.Error("no index on timers (run_id): the retention purge scans every timer per run")
	}
}

// A sale's page finds the message each document came in by the card's
// reference or invoice id (engine/sales messageOf): indexed, never a scan
// of the chat's messages per step (01500).
func TestSaleCardsAreIndexed(t *testing.T) {
	d := dbtest.New(t)
	for _, c := range []struct{ table, column, partial string }{
		{"customer_messages", "tenant_id", "(card IS NOT NULL)"},
		{"person_messages", "person_id", "(card IS NOT NULL)"},
		{"link_messages", "tenant_id", "(kind = 'card'::text)"},
	} {
		if !leadingIndex(t, d, c.table, c.column, c.partial) {
			t.Errorf("no card index on %s", c.table)
		}
	}
	tx, err := d.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`SELECT id FROM customer_messages WHERE tenant_id = gen_random_uuid() AND conversation_id = ANY (ARRAY[gen_random_uuid()])
		   AND (card IS NOT NULL AND card->>'reference' = 'P-1' AND card->>'type' IN ('order', 'pay') OR client_id = 'order:' || 'P-1') ORDER BY created_at, id LIMIT 1`,
		`SELECT id FROM person_messages WHERE person_id = gen_random_uuid() AND conversation_id = gen_random_uuid()
		   AND card IS NOT NULL AND card->>'invoice_id' = 'x' AND card->>'type' = 'invoice' ORDER BY created_at, id LIMIT 1`,
	} {
		rows, err := tx.Query(ctx, `EXPLAIN (FORMAT TEXT) `+q)
		if err != nil {
			t.Fatal(err)
		}
		var all []string
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			all = append(all, line)
		}
		rows.Close()
		if p := strings.Join(all, "\n"); !strings.Contains(p, "_card_") {
			t.Errorf("not by an index:\n%s", p)
		}
	}
}

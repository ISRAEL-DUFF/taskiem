package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"log/slog"
	"testing"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// Every role but the public host and the mail role runs on the one store
// newEngine builds, and any of them that runs steps (a worker, the
// orchestrator) may reach a customers' tool's subflow step. The store
// must be able to say what such a run may run before any API handler is
// built: a process that serves no API has none.
func TestTheEnginesStoreChecksWhatACustomersToolRuns(t *testing.T) {
	d := dbtest.New(t)
	t.Setenv("TASKIEM_DATABASE_URL", d.DSN)
	t.Setenv("TASKIEM_LOCAL_KMS_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("TASKIEM_PUBLIC_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	t.Setenv("TASKIEM_ARCHIVE_DIR", t.TempDir())
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("the server does not start: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	e, err := newEngine(ctx, cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("the server does not start: %v", err)
	}
	t.Cleanup(func() { e.pool.Close(); e.connectors.Pool.Close() })
	for role := range roles {
		if role == "public" || role == "mail" {
			continue // their own database login, and no runs
		}
		// The role's store is the engine's: serve builds no other.
		if e.store.CustomersChild == nil {
			t.Errorf("role %s: the store cannot say what a customers' tool's run may run, so every such subflow step fails", role)
		}
		if e.orders != nil && e.orders.TradeGate == nil {
			t.Errorf("role %s: a workflow's storefront step cannot be checked before it accepts a linked business's order", role)
		}
		if e.store.Saved == nil {
			t.Errorf("role %s: the store cannot read saved things", role)
		}
	}
}

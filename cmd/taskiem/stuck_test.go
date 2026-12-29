package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
)

// The server's own check says what waits, which service fails and which key
// ends, in lines that stay the same while it lasts.
func TestAlarmsSayWhatIsStuck(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	tn := d.SeedTenant(t, nil).ID
	check := func() string {
		t.Helper()
		run, err := parseAlarms([]string{"check"})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := run(ctx, d.App, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	for _, sql := range []string{
		`INSERT INTO form_file_deletions (tenant_id, storage_key, queued_at) VALUES ('` + tn.String() + `', 'k1', now() - interval '3 days')`,
		`INSERT INTO connector_calls (connector, at, failed, failed_for, fault) VALUES ('paystack', now(), 8, '{1,2,3}', 'http 503')`,
	} {
		if _, err := d.Admin.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		stuckwatch.Checked(ctx, d.App, nil, stuckwatch.RootKey, errors.New("no"), nil, "")
	}
	first := check()
	for _, want := range []string{"file", "paystack", "does not work"} {
		if !strings.Contains(first, want) {
			t.Errorf("lacks %q: %s", want, first)
		}
	}
	if _, err := d.Admin.Exec(ctx, `INSERT INTO form_file_deletions (tenant_id, storage_key, queued_at) SELECT $1, 'k2', queued_at FROM form_file_deletions`, tn); err != nil {
		t.Fatal(err)
	}
	if again := check(); again != first {
		t.Errorf("the same trouble is told anew: %s\nthen %s", first, again)
	}
	// One that began to wait on a later day is news.
	if _, err := d.Admin.Exec(ctx, `INSERT INTO form_file_deletions (tenant_id, storage_key, queued_at) VALUES ($1, 'k3', now() - interval '2 days')`, tn); err != nil {
		t.Fatal(err)
	}
	if later := check(); later == first {
		t.Errorf("a new one is hidden behind the old: %s", later)
	}
	run, _ := parseAlarms(nil)
	var out bytes.Buffer
	if err := run(ctx, d.App, &out); err != nil || !strings.Contains(out.String(), "paystack") {
		t.Errorf("the list: %s %v", out.String(), err)
	}
}

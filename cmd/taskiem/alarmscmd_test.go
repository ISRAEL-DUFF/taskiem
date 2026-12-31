package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// taskiem alarms: lists what is open, closes one only with a note, and its
// check says nothing once all are dealt with.
func TestAlarmsCmd(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	do := func(args ...string) (string, error) {
		t.Helper()
		run, err := parseAlarms(args)
		if err != nil {
			return "", err
		}
		var out bytes.Buffer
		err = run(ctx, d.App, &out)
		return out.String(), err
	}
	if out, err := do("check"); err != nil || out != "" {
		t.Fatalf("a check with nothing up: %q %v", out, err)
	}
	if out, err := do(); err != nil || !strings.Contains(out, "No money alarm is open.") || !strings.Contains(out, "No background job has run here yet.") {
		t.Fatalf("nothing open: %q %v", out, err)
	}
	tenant, kobo := uuid.New(), int64(1_500_000)
	if err := moneywatch.Raise(ctx, d.App, moneywatch.Alarm{Kind: moneywatch.ChargedTwice, Ref: "tkm-1", Tenant: &tenant, AmountKobo: &kobo, Detail: map[string]string{"invoice": "TK-7"}}); err != nil {
		t.Fatal(err)
	}
	jobwatch.Beat(ctx, d.App, nil, jobwatch.Matching)
	out, err := do()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"A business is owed a payment back:", "₦15,000", "ref tkm-1", "tenant " + tenant.String(), "invoice TK-7", "matching", "runs"} {
		if !strings.Contains(out, want) {
			t.Errorf("the list lacks %q: %s", want, out)
		}
	}
	if out, err := do("check"); err != nil || !strings.HasPrefix(out, "money: a business is owed a payment back (latest ") {
		t.Fatalf("the check: %q %v", out, err)
	}
	// A job that stopped, money's or not, and a queue nobody works.
	if _, err := d.Admin.Exec(ctx, `INSERT INTO background_jobs (job, last_ok_at) VALUES ('push', now() - interval '3 hours'), ('poller', now() - interval '3 hours'), ('backup', now() - interval '9 days')`); err != nil {
		t.Fatal(err)
	}
	if out, err := do("check"); err != nil || strings.Count(out, "a job has stopped") != 2 || !strings.Contains(out, "jobs: a job has stopped, sending notifications") || !strings.Contains(out, "money: a job has stopped, asking payment companies") {
		t.Fatalf("the check with jobs stopped (a backup is the server's own to say): %q %v", out, err)
	}
	if out, err := do(); err != nil || strings.Count(out, "STOPPED") != 3 {
		t.Fatalf("the list with jobs stopped: %q %v", out, err)
	}
	if _, err := d.Admin.Exec(ctx, `DELETE FROM background_jobs WHERE last_ok_at < now() - interval '1 hour'`); err != nil {
		t.Fatal(err)
	}
	open, err := moneywatch.Open(ctx, d.App)
	if err != nil || len(open) != 1 {
		t.Fatal(open, err)
	}
	id := open[0].ID.String()
	for _, args := range [][]string{{"close"}, {"close", id}, {"close", id, "--note", " "}, {"close", "7", "--note", "x"}, {"check", "x"}, {"what"}} {
		if _, err := do(args...); err == nil {
			t.Errorf("taken: %v", args)
		}
	}
	if out, err := do("close", id, "--note", "Refunded on Paystack"); err != nil || out != "Closed.\n" {
		t.Fatalf("closing: %q %v", out, err)
	}
	if out, err := do("check"); err != nil || out != "" {
		t.Fatalf("a check once dealt with: %q %v", out, err)
	}
}

// taskiem ran: only the server's own jobs, and why one failed.
func TestParseRan(t *testing.T) {
	if name, failed, err := parseRan([]string{"backup"}); err != nil || name != "backup" || failed != nil {
		t.Fatal(name, failed, err)
	}
	if name, failed, err := parseRan([]string{"server_check", "--failed", "the disk is full"}); err != nil || name != "server_check" || failed == nil || failed.Error() != "the disk is full" {
		t.Fatal(name, failed, err)
	}
	for _, args := range [][]string{nil, {"billing"}, {"what"}, {"backup", "x"}, {"backup", "--why"}} {
		if _, _, err := parseRan(args); err == nil {
			t.Errorf("taken: %v", args)
		}
	}
}

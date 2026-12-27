package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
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
	if out, err := do(); err != nil || !strings.Contains(out, "No money alarm is open.") || !strings.Contains(out, "No money job has run here yet.") {
		t.Fatalf("nothing open: %q %v", out, err)
	}
	tenant, kobo := uuid.New(), int64(1_500_000)
	if err := moneywatch.Raise(ctx, d.App, moneywatch.Alarm{Kind: moneywatch.ChargedTwice, Ref: "tkm-1", Tenant: &tenant, AmountKobo: &kobo, Detail: map[string]string{"invoice": "TK-7"}}); err != nil {
		t.Fatal(err)
	}
	moneywatch.Beat(ctx, d.App, nil, moneywatch.JobMatching)
	out, err := do()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"A business was charged twice:", "₦15,000", "ref tkm-1", "tenant " + tenant.String(), "invoice TK-7", "matching", "runs"} {
		if !strings.Contains(out, want) {
			t.Errorf("the list lacks %q: %s", want, out)
		}
	}
	if out, err := do("check"); err != nil || !strings.HasPrefix(out, "money: a business was charged twice (latest ") {
		t.Fatalf("the check: %q %v", out, err)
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

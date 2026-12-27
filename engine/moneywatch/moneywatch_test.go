package moneywatch_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

// An alarm is raised once, stays open until someone says how it was dealt
// with, and is then never raised again for the same thing; closing it is in
// the platform's audit chain.
func TestAlarmsStayUntilDealtWith(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	kobo := int64(5000)
	a := moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:c1", AmountKobo: &kobo, Detail: map[string]string{"wallet": "W-1"}}
	for range 2 {
		if err := moneywatch.Raise(ctx, d.App, a); err != nil {
			t.Fatal(err)
		}
	}
	if err := moneywatch.Raise(ctx, d.App, moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "iswallet:c2"}); err != nil {
		t.Fatal(err)
	}
	open, err := moneywatch.Open(ctx, d.App)
	if err != nil || len(open) != 2 || open[0].Detail["wallet"] != "W-1" || open[1].AmountKobo != nil {
		t.Fatalf("open: %+v %v", open, err)
	}
	if p, err := moneywatch.Problems(ctx, d.App); err != nil || len(p) != 1 || !strings.HasPrefix(p[0], "money: 2 payments came in for wallets with no owner") {
		t.Fatalf("problems: %q %v", p, err)
	}
	if err := moneywatch.Close(ctx, d.App, open[0].ID, " ", "cli:ada"); err == nil {
		t.Fatal("closed without a word")
	}
	if err := moneywatch.Close(ctx, d.App, open[0].ID, "Sent back by iswallet", "cli:ada"); err != nil {
		t.Fatal(err)
	}
	if err := moneywatch.Close(ctx, d.App, open[0].ID, "again", "cli:ada"); !errors.Is(err, moneywatch.ErrNoAlarm) {
		t.Fatalf("closed twice: %v", err)
	}
	if err := moneywatch.Raise(ctx, d.App, a); err != nil {
		t.Fatal(err)
	}
	alarms, _, err := moneywatch.Read(ctx, d.App)
	if err != nil || alarms[moneywatch.NoOwner] != 1 || alarms[moneywatch.ChargedTwice] != 0 {
		t.Fatalf("figures: %v %v", alarms, err)
	}
	if _, there := alarms[moneywatch.ClosedWallet]; !there {
		t.Fatal("a kind with none is not said to have none")
	}
	var note string
	if err := d.Admin.QueryRow(ctx, `SELECT detail->>'note' FROM audit_log WHERE tenant_id = $1 AND action = 'money.alarm.close' AND target = $2 AND actor_id = 'cli:ada'`,
		ops.PlatformChain, open[0].ID.String()).Scan(&note); err != nil || note != "Sent back by iswallet" {
		t.Fatalf("audited: %q %v", note, err)
	}
	// The application reads and writes them only so.
	if _, err := d.App.Exec(ctx, `UPDATE money_alarms SET note = 'x'`); err == nil {
		t.Fatal("the application writes the alarms itself")
	}
}

// A money job is stopped once it has finished no round for its time,
// whether it is stuck or fails every round; a round in which only some
// businesses' work failed is a finished one.
func TestMoneyJobsThatStop(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	idle := func(job string) {
		t.Helper()
		if _, err := d.Admin.Exec(ctx, `UPDATE money_jobs SET last_ok_at = now() - interval '2 hours' WHERE job = $1`, job); err != nil {
			t.Fatal(err)
		}
	}
	state := func(job string) moneywatch.JobState {
		t.Helper()
		all, err := moneywatch.States(ctx, d.App)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range all {
			if s.Name == job {
				return s
			}
		}
		t.Fatalf("%s is not known", job)
		return moneywatch.JobState{}
	}
	if all, err := moneywatch.States(ctx, d.App); err != nil || len(all) != 0 {
		t.Fatalf("jobs that never ran: %v %v", all, err)
	}
	// Stuck in its first round ever.
	moneywatch.Began(ctx, d.App, nil, moneywatch.JobMatching)
	if state(moneywatch.JobMatching).Stopped {
		t.Fatal("stopped as it began")
	}
	idle(moneywatch.JobMatching)
	// Starting again finishes nothing, and nor does a round that fails.
	moneywatch.Began(ctx, d.App, nil, moneywatch.JobMatching)
	moneywatch.Beat(ctx, d.App, nil, moneywatch.JobMatching, nil, errors.New("the database said no"))
	if s := state(moneywatch.JobMatching); !s.Stopped || s.Error != "the database said no" {
		t.Fatalf("a job that finishes nothing: %+v", s)
	}
	if p, err := moneywatch.Problems(ctx, d.App); err != nil || len(p) != 1 || !strings.Contains(p[0], "counting money towards invoices (matching)") {
		t.Fatalf("problems: %q %v", p, err)
	}
	if _, stopped, err := moneywatch.Read(ctx, d.App); err != nil || !stopped[moneywatch.JobMatching] {
		t.Fatalf("figures: %v %v", stopped, err)
	}
	// One business's failure is not the job's.
	moneywatch.Beat(ctx, d.App, nil, moneywatch.JobMatching, errors.Join(nil, errors.New("one business's connection")))
	if s := state(moneywatch.JobMatching); s.Stopped || s.Error != "" {
		t.Fatalf("a job that goes on: %+v", s)
	}
	// A round cut short by stopping says nothing.
	idle(moneywatch.JobMatching)
	over, cancel := context.WithCancel(ctx)
	cancel()
	moneywatch.Beat(over, d.App, nil, moneywatch.JobMatching)
	if !state(moneywatch.JobMatching).Stopped {
		t.Fatal("a round cut short counts as finished")
	}
}

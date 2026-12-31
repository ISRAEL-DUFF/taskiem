package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
)

type fakeStuck struct {
	check   api.StuckCheck
	settled []string
	err     error
}

func (f *fakeStuck) StuckPayments(context.Context) ([]api.StuckPayment, error) {
	return []api.StuckPayment{f.check.StuckPayment}, nil
}

func (f *fakeStuck) CheckStuckPayment(context.Context, uuid.UUID) (*api.StuckCheck, error) {
	return &f.check, nil
}

func (f *fakeStuck) SettleStuckPayment(_ context.Context, run uuid.UUID, note, by, told string) (*api.StuckCheck, error) {
	f.settled = append(f.settled, strings.Join([]string{run.String(), note, by, told}, "|"))
	return &f.check, f.err
}

// taskiem payments: its words are the person's, and nothing is settled
// without a note.
func TestPaymentsCmd(t *testing.T) {
	run := uuid.MustParse("0193a3c1-7f0e-7a51-8c55-0a4ef1d0c001")
	f := &fakeStuck{check: api.StuckCheck{StuckPayment: api.StuckPayment{Run: run, State: "parked", Kind: "withdrawal", AmountKobo: 500_000, To: "GTBank ••6789",
		At: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)}, Verdict: api.StuckPaid, Says: "iswallet paid it (out_1)"}}
	do := func(args ...string) (string, error) {
		t.Helper()
		run, err := parsePayments(args)
		if err != nil {
			return "", err
		}
		var out bytes.Buffer
		err = run(context.Background(), f, "cli:ada", &out)
		return out.String(), err
	}
	for _, bad := range [][]string{{}, {"stuck", "x"}, {"check"}, {"check", "12"}, {"settle", run.String()}, {"settle", run.String(), "--note", " "},
		{"settle", run.String(), "--note", "why", "--iswallet-told-us", "maybe"}, {"settle", run.String(), "--note", "why", "extra"}} {
		if _, err := do(bad...); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Errorf("%v: %v", bad, err)
		}
	}
	if out, err := do("stuck"); err != nil || !strings.Contains(out, "₦5,000") || !strings.Contains(out, "it may or may not have left") {
		t.Errorf("stuck: %q %v", out, err)
	}
	if out, err := do("check", run.String()); err != nil || !strings.Contains(out, "iswallet paid it") || !strings.Contains(out, "Nothing was changed") || len(f.settled) != 0 {
		t.Errorf("check: %q %v %v", out, err, f.settled)
	}
	if out, err := do("settle", run.String(), "--note", "ticket 12", "--iswallet-told-us", "not-paid"); err != nil || !strings.Contains(out, "Settled: it was paid") ||
		f.settled[0] != run.String()+"|ticket 12|cli:ada|not_paid" {
		t.Errorf("settle: %q %v %v", out, err, f.settled)
	}
	f.err = errors.New("not settled: why")
	if out, err := do("settle", run.String(), "--note", "ticket 12"); err == nil || strings.Contains(out, "Settled") {
		t.Errorf("refused: %q %v", out, err)
	}
}

package api

import "testing"

// The payrolls of the tests are of 2026, whatever year they run in.
func init() { payrollYear = func() int { return 2026 } }

func TestPayrollDayWords(t *testing.T) {
	for in, want := range map[string]string{"2026-11-30": "30 Nov", "2027-01-29": "29 Jan 2027", "2025-12-31": "31 Dec 2025", "soon": "soon"} {
		if got := dayWords(in); got != want {
			t.Errorf("dayWords(%q) = %q, not %q", in, got, want)
		}
	}
}

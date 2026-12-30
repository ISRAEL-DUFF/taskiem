package dispatch

import "testing"

func TestLowStockWords(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 7: "7", 999: "999", 1190: "1,190", 1234567: "1,234,567", -1500: "-1,500"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
	if got := unitsWords(1190, "bottle"); got != "1,190 bottles" {
		t.Errorf("units: %q", got)
	}
	if got := runsOutWords("Hair Growth Oil", 0, 0); got != "Hair Growth Oil has run out" {
		t.Errorf("none: %q", got)
	}
	if got := runsOutWords("Hair Growth Oil", 3, 0); got != "Hair Growth Oil runs out today" {
		t.Errorf("today: %q", got)
	}
	if got := runsOutWords("Hair Growth Oil", 30, 1); got != "Hair Growth Oil runs out in 1 day" {
		t.Errorf("one day: %q", got)
	}
}

package api

import "testing"

// A run partly paid or failed goes back to paying when its failed
// payments are sent again: that is news, not a late event; its cards are
// kept until it is paid in full or cancelled.
func TestRunRetriedAndOver(t *testing.T) {
	for _, c := range []struct {
		prev, st string
		retried  bool
	}{{"PARTIALLY_COMPLETED", "DISBURSING", true}, {"FAILED", "DISBURSING", true}, {"COMPLETED", "DISBURSING", false},
		{"PARTIALLY_COMPLETED", "LOCKED", false}, {"LOCKED", "DISBURSING", false}} {
		if got := runRetried(c.prev, c.st); got != c.retried {
			t.Errorf("%s then %s: retried %v", c.prev, c.st, got)
		}
	}
	for st, over := range map[string]bool{"COMPLETED": true, "CANCELLED": true, "PARTIALLY_COMPLETED": false, "FAILED": false, "DISBURSING": false} {
		if runOver(st) != over {
			t.Errorf("%s: over %v", st, !over)
		}
	}
}

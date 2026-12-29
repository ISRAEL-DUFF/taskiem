package api

import (
	"errors"
	"fmt"
	"testing"

	"github.com/israel-duff/taskiem/engine/billing"
)

// A plan's refusal is said in its own words to the Owner whose request
// waited a day, and nothing of any other error is.
func TestOpsFaultSaysWhy(t *testing.T) {
	for want, err := range map[string]error{
		"it was given back already":                              fmt.Errorf("%w: it was given back already", billing.ErrConflict),
		"say how much":                                           fmt.Errorf("%w: say how much", billing.ErrInvalid),
		"the wallet is empty":                                    refuse("the wallet is empty"),
		"something went wrong on our side":                       errors.New("dial tcp 10.0.0.1: refused"),
		"the Shop plan is smaller than what this tenant uses: x": &billing.DowngradeError{Plan: "Shop", Blockers: []billing.Blocker{{Remove: "x"}}},
		"invoice: not found":                                     fmt.Errorf("invoice: %w", billing.ErrNotFound),
	} {
		if got := opsFault(err); got != want {
			t.Errorf("%v: %q, want %q", err, got, want)
		}
	}
}

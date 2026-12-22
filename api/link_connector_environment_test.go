package api_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	linkconn "github.com/israel-duff/taskiem/connectors/link"
	"github.com/israel-duff/taskiem/engine/effects"
)

// link@1 writes to a linked business in prod alone. A caller whose
// environment is not said is not in prod, as for every other connector
// that acts on the business's own records.
func TestLinkWritesAreRefusedWhenTheEnvironmentIsNotSaid(t *testing.T) {
	w := newWorld(t)
	for _, action := range []string{"pay_bill", "place_order", "order_step", "reply"} {
		for _, env := range []string{"", "dev", "staging"} {
			_, err := w.srv.LinkAction(context.Background(), linkconn.Call{Tenant: uuid.New(), Run: uuid.New(), Step: "s", Action: action, Key: "k", Environment: env,
				Input: map[string]any{"reference": "P-AAAAAA", "step": "accept"}})
			if err == nil || !errors.Is(err, effects.ErrFatal) || !strings.Contains(err.Error(), "acts only in prod") {
				t.Errorf("%s from a run in %q: %v", action, env, err)
			}
		}
	}
}

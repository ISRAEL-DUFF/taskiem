package builtin

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

// The connectors that act on Taskiem's own records for the business have
// no connection of an environment between a run and those records. Each
// of their actions that changes something acts in prod alone; a run in
// another environment reads. What is left open is named here, with why.
func TestPlatformConnectorsChangeTheBusinessInProdOnly(t *testing.T) {
	reg := connector.NewRegistry()
	if err := Register(reg, Options{}); err != nil {
		t.Fatal(err)
	}
	// anywhere: writes a run makes in any environment.
	anywhere := map[string]string{
		"notify@1 tell":  "reaches only the business's own people",
		"form@1 respond": "answers the person who filled in the run's own form",
	}
	// own: connectors with their own rule for the same thing.
	own := map[string]bool{"link@1": true}
	checked := 0
	for _, c := range reg.List() {
		// A connector that takes a connection acts through it, and each
		// environment has its own.
		if c.Manifest.Auth.Type != "none" || len(c.Manifest.Auth.Fields) > 0 || c.Manifest.Auth.OAuth2 != nil {
			continue
		}
		ref := c.Ref()
		checked++
		for name, act := range c.Actions {
			spec := c.Manifest.Actions[name]
			for _, env := range []string{"dev", "staging", ""} {
				ctx := connector.WithCaller(context.Background(), connector.Caller{Tenant: uuid.New(), Run: uuid.New(), Step: "s", Environment: env})
				_, err := act.Execute(ctx, connector.Request{Input: map[string]any{}})
				refused := err != nil && errors.Is(err, effects.ErrFatal) && strings.Contains(err.Error(), "acts only in prod")
				_, open := anywhere[ref+" "+name]
				switch {
				case own[ref]:
				case spec.Class == effects.Read || open:
					if refused {
						t.Errorf("%s %s in %q: refused: %v", ref, name, env, err)
					}
				case !refused:
					t.Errorf("%s %s changes the business's records from a run in %q: %v", ref, name, env, err)
				}
			}
		}
	}
	if checked < 11 {
		t.Errorf("%d connectors without a connection were checked; storefront, invoices, stock, riders, payments, schools, bills, notify, form, link and email are eleven", checked)
	}
}

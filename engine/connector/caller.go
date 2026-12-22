package connector

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/effects"
)

// Caller is who a connector action runs for: the run's tenant, the run,
// the step and the environment. The worker attaches it to every action's
// context. Provider connectors have no use for it; platform connectors,
// which act on Taskiem's own records (the storefront's orders), act only
// for this tenant and never one named in their input.
type Caller struct {
	Tenant      uuid.UUID
	Run         uuid.UUID
	Step        string
	Environment string
}

type callerKey struct{}

// WithCaller attaches c to ctx.
func WithCaller(ctx context.Context, c Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, c)
}

// CallerFrom returns the caller the worker attached; ok is false outside a
// run (a test call, the API).
func CallerFrom(ctx context.Context) (Caller, bool) {
	c, ok := ctx.Value(callerKey{}).(Caller)
	return c, ok && c.Tenant != uuid.Nil
}

// ProdOnly makes every action of a platform connector that changes
// something act in prod alone, but for those named in anywhere.
//
// A platform connector acts on Taskiem's own records for the business
// (its orders, invoices, stock, riders, payments, the people it writes
// to). There is one set of them, the real ones, whatever environment a
// run is in: no connection or secret of the environment stands between a
// run and them, as one does for a provider. So a run reads them in any
// environment and changes them in prod alone, where what runs is what
// the business put there by its own rules. A run elsewhere would act on
// real customers and real money with a version nobody let into prod.
// The refusal is fatal: no retry changes it. A caller whose environment
// is not said is not in prod. A call with no caller at all is left to
// the action, which refuses it.
func ProdOnly(c *Connector, anywhere ...string) *Connector {
	keep := map[string]bool{}
	for _, name := range anywhere {
		keep[name] = true
	}
	for name, act := range c.Actions {
		spec, ok := c.Manifest.Actions[name]
		if keep[name] || (ok && spec.Class == effects.Read) {
			continue
		}
		c.Actions[name] = ActionFunc(func(ctx context.Context, req Request) (Response, error) {
			if who, ok := CallerFrom(ctx); ok && who.Environment != "prod" {
				env := who.Environment
				if env == "" {
					env = "test"
				}
				return Response{}, fmt.Errorf("%s %s acts only in prod: a %s run reads the business's records but does not change them: %w",
					c.Ref(), name, env, effects.ErrFatal)
			}
			return act.Execute(ctx, req)
		})
	}
	return c
}

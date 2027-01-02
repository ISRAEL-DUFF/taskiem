// Package app is the app platform connector (app@1): what a workflow that
// answers a command of the business's app does on the way
// (docs/spec/business-apps.md §9.5). The API server does the work
// (api/person_apps_steps.go); this package holds the manifest and hands
// each action to it with the run's caller.
package app

import (
	"context"
	_ "embed"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

//go:embed manifest.yaml
var manifest []byte

// Call is one action called by a run's step.
type Call struct {
	Tenant uuid.UUID
	Run    uuid.UUID
	Step   string
	Action string
	Input  map[string]any
	// Key is the same each time the step is tried again.
	Key string
	// Environment is the run's: a person's command runs in prod.
	Environment string
}

// Ops does the actions. A refusal the run cannot change by trying again is
// wrapped with effects.ErrFatal.
type Ops interface {
	AppAction(ctx context.Context, c Call) (map[string]any, error)
}

// Actions are the connector's actions.
var Actions = []string{"call", "ask_pin", "ask_to_pay", "payment", "collect"}

// New returns the connector; ops nil makes every action fail plainly.
func New(ops Ops) *connector.Connector {
	acts := map[string]connector.Action{}
	for _, name := range Actions {
		acts[name] = connector.ActionFunc(func(ctx context.Context, req connector.Request) (connector.Response, error) {
			return call(ctx, ops, name, req)
		})
	}
	return &connector.Connector{Manifest: connector.MustParse(manifest), Actions: acts}
}

const unavailable = "business apps are not available on this deployment"

func call(ctx context.Context, ops Ops, action string, req connector.Request) (connector.Response, error) {
	c, ok := connector.CallerFrom(ctx)
	if !ok {
		return connector.Response{}, fmt.Errorf("your app's steps run only in a workflow run: %w", effects.ErrFatal)
	}
	if ops == nil {
		return connector.Response{}, fmt.Errorf("%s: %w", unavailable, effects.ErrFatal)
	}
	in := map[string]any{}
	for k, v := range req.Input {
		if k != "idempotency_key" {
			in[k] = v
		}
	}
	key := req.IdempotencyKey
	if key == "" {
		key = c.Run.String() + ":" + c.Step
	}
	out, err := ops.AppAction(ctx, Call{Tenant: c.Tenant, Run: c.Run, Step: c.Step, Action: action, Input: in, Key: key, Environment: c.Environment})
	if err != nil {
		return connector.Response{}, err
	}
	return connector.Response{Output: out}, nil
}

// Late is Ops set after the connector is registered: the registry is built
// before the server that does the work.
type Late struct {
	mu  sync.RWMutex
	ops Ops
}

// Set binds the operations.
func (l *Late) Set(ops Ops) { l.mu.Lock(); l.ops = ops; l.mu.Unlock() }

// AppAction hands the call to the bound operations.
func (l *Late) AppAction(ctx context.Context, c Call) (map[string]any, error) {
	l.mu.RLock()
	ops := l.ops
	l.mu.RUnlock()
	if ops == nil {
		return nil, fmt.Errorf("%s: %w", unavailable, effects.ErrFatal)
	}
	return ops.AppAction(ctx, c)
}

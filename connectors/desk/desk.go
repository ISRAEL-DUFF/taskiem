// Package desk is the desk platform connector (docs/spec/ecommerce.md §5,
// decision 0075): what a workflow does with the order desk of the
// E-commerce area. Its one action gives an order to a sales person; the
// person's answer comes back to the workflow as the desk.answered signal
// (engine/desk.AnsweredSignal). Like the other platform connectors it acts
// on Taskiem's own records, for the tenant of the run calling it
// (connector.CallerFrom), never one named in its input, and it has no
// action that answers for a person.
package desk

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/effects"
)

//go:embed manifest.yaml
var manifest []byte

// Ops is what the action calls: *desk.Desk.
type Ops interface {
	Give(ctx context.Context, tenant uuid.UUID, reference string, to *uuid.UUID, by string) (desk.Entry, error)
}

// New returns the connector; ops nil makes the action fail plainly.
func New(ops Ops) *connector.Connector {
	a := &actions{ops: ops}
	return &connector.Connector{Manifest: connector.MustParse(manifest), Actions: map[string]connector.Action{
		"give": connector.ActionFunc(a.give),
	}}
}

type actions struct{ ops Ops }

const unavailable = "the order desk is not available on this deployment"

func (a *actions) give(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ok := connector.CallerFrom(ctx)
	if !ok {
		return connector.Response{}, fmt.Errorf("desk actions run only in a workflow run: %w", effects.ErrFatal)
	}
	if a.ops == nil {
		return connector.Response{}, fmt.Errorf("%s: %w", unavailable, effects.ErrFatal)
	}
	ref, _ := req.Input["reference"].(string)
	if ref == "" {
		return connector.Response{}, fmt.Errorf("a reference is required: %w", effects.ErrFatal)
	}
	var to *uuid.UUID
	if s, ok := req.Input["to"].(string); ok && s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			return connector.Response{}, fmt.Errorf("to is a member's id: %w", effects.ErrFatal)
		}
		to = &id
	}
	e, err := a.ops.Give(ctx, c.Tenant, ref, to, "workflow:"+c.Run.String())
	if err != nil {
		return connector.Response{}, classify(err)
	}
	return connector.Response{Output: map[string]any{"reference": e.Reference, "status": status(e), "person": e.HolderName}}, nil
}

// status says where the order stands on the desk, in the action's words.
func status(e desk.Entry) string {
	switch {
	case e.State != desk.StateNew:
		return e.State
	case e.Holder == nil:
		return "nobody"
	}
	return "given"
}

// classify makes refusals fatal: retrying an order the tenant does not
// have, or a person who does not work the desk, cannot help.
func classify(err error) error {
	if errors.Is(err, desk.ErrNoOrder) || errors.Is(err, desk.ErrInvalid) {
		return fmt.Errorf("%w: %w", err, effects.ErrFatal)
	}
	return err
}

// Late is Ops set after the connector is registered: the registry is built
// before the database the desk needs.
type Late struct {
	mu  sync.RWMutex
	ops Ops
}

// Set binds the operations.
func (l *Late) Set(ops Ops) { l.mu.Lock(); l.ops = ops; l.mu.Unlock() }

func (l *Late) Give(ctx context.Context, tenant uuid.UUID, reference string, to *uuid.UUID, by string) (desk.Entry, error) {
	l.mu.RLock()
	ops := l.ops
	l.mu.RUnlock()
	if ops == nil {
		return desk.Entry{}, fmt.Errorf("%s: %w", unavailable, effects.ErrFatal)
	}
	return ops.Give(ctx, tenant, reference, to, by)
}

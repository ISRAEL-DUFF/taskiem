package desk_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	conn "github.com/israel-duff/taskiem/connectors/desk"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/effects"
)

type ops struct {
	tenant uuid.UUID
	ref    string
	to     *uuid.UUID
	by     string
	entry  desk.Entry
	err    error
}

func (o *ops) Give(_ context.Context, tenant uuid.UUID, reference string, to *uuid.UUID, by string) (desk.Entry, error) {
	o.tenant, o.ref, o.to, o.by = tenant, reference, to, by
	return o.entry, o.err
}

// give acts for the run's tenant, names the run as who gave it, and says
// where the order stands in the action's words.
func TestGive(t *testing.T) {
	bisi := uuid.New()
	o := &ops{entry: desk.Entry{Reference: "AK-7QX4KD", State: desk.StateNew, Holder: &bisi, HolderName: "Bisi"}}
	c := conn.New(o)
	tenant, run := uuid.New(), uuid.New()
	ctx := connector.WithCaller(context.Background(), connector.Caller{Tenant: tenant, Run: run, Step: "give"})
	res, err := c.Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{"reference": "AK-7QX4KD"}})
	if err != nil {
		t.Fatal(err)
	}
	if o.tenant != tenant || o.ref != "AK-7QX4KD" || o.to != nil || o.by != "workflow:"+run.String() {
		t.Fatalf("give: %+v", o)
	}
	if m := out(res); m["status"] != "given" || m["person"] != "Bisi" || m["reference"] != "AK-7QX4KD" {
		t.Errorf("given: %v", m)
	}

	// To a person named.
	if _, err := c.Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{"reference": "AK-7QX4KD", "to": bisi.String()}}); err != nil || o.to == nil || *o.to != bisi {
		t.Fatalf("to a person: %v %+v", err, o.to)
	}
	if _, err := c.Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{"reference": "AK-7QX4KD", "to": "bisi"}}); !errors.Is(err, effects.ErrFatal) {
		t.Errorf("to is an id: %v", err)
	}

	// Nobody to give it to, and an order answered already.
	o.entry = desk.Entry{Reference: "AK-7QX4KD", State: desk.StateNew}
	if res, _ = c.Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{"reference": "AK-7QX4KD"}}); out(res)["status"] != "nobody" {
		t.Errorf("nobody: %v", res.Output)
	}
	o.entry = desk.Entry{Reference: "AK-7QX4KD", State: desk.StateConfirmed, Holder: &bisi}
	if res, _ = c.Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{"reference": "AK-7QX4KD"}}); out(res)["status"] != "confirmed" {
		t.Errorf("answered: %v", res.Output)
	}

	// Refusals are fatal: an order the business does not have, no
	// reference, outside a run, and a deployment with no desk.
	o.err = desk.ErrNoOrder
	if _, err := c.Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{"reference": "AK-NOPE"}}); !errors.Is(err, effects.ErrFatal) || !errors.Is(err, desk.ErrNoOrder) {
		t.Errorf("no order: %v", err)
	}
	if _, err := c.Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{}}); !errors.Is(err, effects.ErrFatal) {
		t.Errorf("no reference: %v", err)
	}
	if _, err := c.Actions["give"].Execute(context.Background(), connector.Request{Input: map[string]any{"reference": "AK-7QX4KD"}}); !errors.Is(err, effects.ErrFatal) {
		t.Errorf("outside a run: %v", err)
	}
	if _, err := conn.New(nil).Actions["give"].Execute(ctx, connector.Request{Input: map[string]any{"reference": "AK-7QX4KD"}}); !errors.Is(err, effects.ErrFatal) {
		t.Errorf("no desk: %v", err)
	}
	late := &conn.Late{}
	if _, err := late.Give(ctx, tenant, "AK-7QX4KD", nil, "x"); !errors.Is(err, effects.ErrFatal) {
		t.Errorf("late, unset: %v", err)
	}
	o.err = nil
	late.Set(o)
	if _, err := late.Give(ctx, tenant, "AK-7QX4KD", nil, "x"); err != nil {
		t.Errorf("late, set: %v", err)
	}
}

func out(r connector.Response) map[string]any { m, _ := r.Output.(map[string]any); return m }

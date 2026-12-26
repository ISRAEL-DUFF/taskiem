package invoicing_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// listedRails answers Resolve from named and lists its connections, as
// RegistryRails does.
type listedRails struct {
	named map[string]invoicing.Rail
	all   []invoicing.Rail
	err   error // Resolve's error when not ErrNoRail
}

func (l *listedRails) Resolve(_ context.Context, _ uuid.UUID, connection string) (invoicing.Rail, error) {
	if l.err != nil {
		return invoicing.Rail{}, l.err
	}
	if rl, ok := l.named[connection]; ok {
		return rl, nil
	}
	return invoicing.Rail{}, fmt.Errorf("%w: no connection named %q", invoicing.ErrNoRail, connection)
}

func (l *listedRails) Capable(_ context.Context, _ uuid.UUID, capability string) ([]invoicing.Rail, error) {
	var out []invoicing.Rail
	for _, rl := range l.all {
		if capability == "collect_transfer" && rl.Transfer != nil || capability == "collect_link" && rl.Link {
			out = append(out, rl)
		}
	}
	return out, nil
}

func (l *listedRails) Call(context.Context, uuid.UUID, invoicing.Rail, string, map[string]any, effects.KeyInput) (map[string]any, error) {
	return nil, nil
}

func (l *listedRails) Key(invoicing.Rail, string, effects.KeyInput) (string, error) { return "", nil }

// unlistedRails cannot list its connections.
type unlistedRails struct{ listedRails }

func (u *unlistedRails) Rails() invoicing.Rails {
	return struct{ invoicing.Rails }{&u.listedRails}
}

// An invoice naming a connection the business does not have (or that
// cannot take payments) is paid on the business's one connection that
// can, such as Taskiem's wallet; with several, or none, Taskiem does not
// choose; a named connection that answers is always the one.
func TestPayRail(t *testing.T) {
	ctx := context.Background()
	facts := &connector.TransferFacts{MinMinutes: 1, MaxMinutes: 1440}
	wallet := invoicing.Rail{Connector: "iswallet", Connection: "taskiem", Transfer: facts}
	paystack := invoicing.Rail{Connector: "paystack", Connection: "shop", Transfer: facts, Link: true}
	moniepoint := invoicing.Rail{Connector: "moniepoint", Connection: "main", Link: true}
	cases := []struct {
		name       string
		rails      invoicing.Rails
		connection string
		kind       string
		want       string // the rail's channel; "" ErrNoRail
	}{
		{"only the wallet", &listedRails{all: []invoicing.Rail{wallet}}, "main", "transfer", "iswallet/taskiem"},
		{"only the wallet, a card link", &listedRails{all: []invoicing.Rail{wallet}}, "main", "link", ""},
		{"the wallet and another", &listedRails{all: []invoicing.Rail{wallet, paystack}}, "main", "transfer", ""},
		{"the one that makes links", &listedRails{all: []invoicing.Rail{wallet, paystack}}, "main", "link", "paystack/shop"},
		{"named answers", &listedRails{named: map[string]invoicing.Rail{"main": moniepoint}, all: []invoicing.Rail{wallet, moniepoint}}, "main", "transfer", "moniepoint/main"},
		{"named answers, one other", &listedRails{named: map[string]invoicing.Rail{"shop": paystack}, all: []invoicing.Rail{wallet, paystack}}, "shop", "transfer", "paystack/shop"},
		{"nothing at all", &listedRails{}, "main", "transfer", ""},
		{"cannot list", (&unlistedRails{listedRails{all: []invoicing.Rail{wallet}}}).Rails(), "main", "transfer", ""},
	}
	for _, c := range cases {
		rl, err := invoicing.PayRail(ctx, c.rails, uuid.New(), c.connection, c.kind)
		switch {
		case c.want == "" && !errors.Is(err, invoicing.ErrNoRail):
			t.Errorf("%s: %v %v, want ErrNoRail", c.name, rl.Channel(), err)
		case c.want != "" && (err != nil || rl.Channel() != c.want):
			t.Errorf("%s: %v %v, want %s", c.name, rl.Channel(), err, c.want)
		}
	}
	// Another failure is not a missing connection: no fallback.
	down := errors.New("database down")
	if _, err := invoicing.PayRail(ctx, &listedRails{all: []invoicing.Rail{wallet}, err: down}, uuid.New(), "main", "transfer"); !errors.Is(err, down) {
		t.Errorf("a failure: %v", err)
	}
}

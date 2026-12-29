// Package switches says what Taskiem's staff switched off for everyone in an
// emergency (decision 0091, docs/operator-console.md#emergency-switches): new
// accounts, publishing, AI, or one connected service. Payments out have holds
// of their own (engine/payouts).
package switches

import (
	"cmp"
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/effects"
)

// What can be off.
const (
	Signup     = "signup"
	Publishing = "publishing"
	AI         = "ai"
	Connector  = "connector"
)

// Code is what an answer refused by a switch carries.
const Code = "switched_off"

// PausedAI says it to whoever asked for AI.
const PausedAI = "Taskiem has paused AI for everyone for now. Try again later."

// Switch is one thing that can be off; Name is a connector's id.
type Switch struct{ What, Name string }

// OffError refuses what is switched off, in words for whoever asked.
type OffError struct {
	Switch
	Label string // the connector's name, when it is known
}

func (e *OffError) Error() string {
	switch e.What {
	case Publishing:
		return "Taskiem has paused publishing for everyone for now. What is live goes on, and your changes are kept. Try again later."
	case AI:
		return PausedAI
	case Connector:
		return "Taskiem has paused " + cmp.Or(e.Label, e.Name) + " for everyone for now. Nothing was sent to it. Try again later."
	}
	return "Taskiem has paused this for everyone for now. Try again later."
}

// Is lets what asks a model or a service treat it as they treat one that is
// not there: without AI Taskiem goes on as where none is set up, and to a
// service nothing was sent.
func (e *OffError) Is(target error) bool {
	return e.What == AI && target == ai.ErrNotConfigured || e.What == Connector && target == effects.ErrNotSent
}

// Querier is a pool or a transaction.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Off is everything that is off now.
func Off(ctx context.Context, q Querier) (map[Switch]bool, error) {
	rows, err := q.Query(ctx, `SELECT what, name FROM taskiem_switched_off()`)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Switch])
	if err != nil {
		return nil, err
	}
	out := make(map[Switch]bool, len(list))
	for _, s := range list {
		out[s] = true
	}
	return out, nil
}

// Check is an *OffError when s is off.
func Check(ctx context.Context, q Querier, s Switch) error {
	off, err := Off(ctx, q)
	if err != nil {
		return err
	}
	if off[s] {
		return &OffError{Switch: s}
	}
	return nil
}

const (
	watchEvery = 5 * time.Second
	watchWait  = 2 * time.Second
)

// Watch remembers what is off for a few seconds, for what is asked too often
// to look each time. When the database cannot say, what it said last stands.
// A nil one has nothing off.
type Watch struct {
	Pool *pgxpool.Pool
	Log  *slog.Logger

	mu  sync.Mutex
	off map[Switch]bool
	at  time.Time
}

// Check is an *OffError when s is off.
func (w *Watch) Check(ctx context.Context, s Switch) error {
	if w == nil || w.Pool == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if time.Since(w.at) >= watchEvery {
		// Whoever asks may be about to give up; the answer is for all.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), watchWait)
		off, err := Off(ctx, w.Pool)
		cancel()
		w.at = time.Now()
		if err == nil {
			w.off = off
		} else if w.Log != nil {
			w.Log.Warn("switches: reading what is off", "err", err)
		}
	}
	if w.off[s] {
		return &OffError{Switch: s}
	}
	return nil
}

// AI is an error while AI is off.
func (w *Watch) AI(ctx context.Context) error { return w.Check(ctx, Switch{What: AI}) }

// AIOff is whether AI is off.
func (w *Watch) AIOff(ctx context.Context) bool { return w.AI(ctx) != nil }

// Purpose is an error while the connector that a call through the egress
// guard is for ("connector:paystack", "picker:paystack") is off.
func (w *Watch) Purpose(ctx context.Context, purpose string) error {
	kind, id, ok := strings.Cut(purpose, ":")
	if !ok || kind != "connector" && kind != "picker" {
		return nil // Taskiem's own calls, and keeping a connection signed in
	}
	id, _, _ = strings.Cut(id, ":")
	return w.Check(ctx, Switch{Connector, id})
}

// Forget makes the next question look again: once this process changed a
// switch itself, and in tests.
func (w *Watch) Forget() {
	if w != nil {
		w.mu.Lock()
		w.at = time.Time{}
		w.mu.Unlock()
	}
}

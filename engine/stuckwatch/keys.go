package stuckwatch

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The keys and models the server itself runs on.
const (
	RootKey     = "root_key"     // seals every business's secrets
	DataTables  = "data_tables"  // makes data tables in Xenibase
	SpeechModel = "speech_model" // hears voice notes
)

var keyLabels = map[string]string{
	RootKey:     "The key that seals every secret",
	DataTables:  "The Xenibase key for data tables",
	SpeechModel: "The model that hears voice notes",
}

const (
	// EndsSoon is how long before one ends staff are told, and EndsNow how
	// long before it is urgent.
	EndsSoon  = 30 * 24 * time.Hour
	EndsNow   = 7 * 24 * time.Hour
	badChecks = 2
)

// Key is how one of them is now.
type Key struct {
	Name, Label    string
	CheckedAt      time.Time
	OKAt, BadSince *time.Time
	Error, Note    string
	EndsAt         *time.Time
	// Bad is that it does not work, or ends within a week; Warns, that it
	// ends within a month.
	Down, Bad, Warns bool
	now              time.Time
}

// Checked says what checking one came to, when it ends (nil: never, or not
// known), and what it is in a few words ("" for what was known).
func Checked(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, name string, failed error, ends *time.Time, note string) {
	var why, n *string
	if failed != nil {
		w := Words(failed)
		why = &w
	}
	if note != "" {
		n = &note
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, `SELECT taskiem_platform_key_checked($1, $2, $3, $4)`, name, why, ends, n); err != nil && log != nil {
		log.Warn("the server's own keys: writing down how one is", "err", err)
	}
}

// Gone forgets one that the server no longer has.
func Gone(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, name string) {
	if _, err := pool.Exec(ctx, `SELECT taskiem_platform_key_gone($1)`, name); err != nil && ctx.Err() == nil && log != nil {
		log.Warn("the server's own keys: forgetting one", "err", err)
	}
}

// Keys are those the server has.
func Keys(ctx context.Context, pool *pgxpool.Pool) ([]Key, error) {
	rows, err := pool.Query(ctx, `SELECT name, at, checked_at, ok_at, fails, bad_since, COALESCE(error, ''), ends_at, COALESCE(note, '') FROM taskiem_platform_keys()`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Key, error) {
		var k Key
		var at time.Time
		var fails int
		err := r.Scan(&k.Name, &at, &k.CheckedAt, &k.OKAt, &fails, &k.BadSince, &k.Error, &k.EndsAt, &k.Note)
		k.now, k.Label = at, keyLabels[k.Name]
		k.Down = fails >= badChecks
		k.Bad = k.Down || k.EndsAt != nil && k.EndsAt.Sub(at) < EndsNow
		k.Warns = !k.Bad && k.EndsAt != nil && k.EndsAt.Sub(at) < EndsSoon
		return k, err
	})
}

// KeyProblems says each in a line that stays the same while it lasts.
func KeyProblems(keys []Key) []string {
	const open = ": open Connected services in the staff console"
	var out []string
	for _, k := range keys {
		switch {
		case k.Down:
			out = append(out, "keys: "+k.Label+" does not work"+open)
		case k.Bad || k.Warns:
			ends := " ends on "
			if !k.EndsAt.After(k.now) {
				ends = " ended on "
			}
			out = append(out, "keys: "+k.Label+ends+k.EndsAt.Format("2 January 2006")+open)
		}
	}
	return out
}

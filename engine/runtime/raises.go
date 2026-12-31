package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/jobwatch"
)

// A limit Taskiem's staff raise for a business until a date
// (docs/operator-console.md#plans-trials-and-limits). It is written as the
// business's own limit, as `taskiem tenants limits` writes one, so all that
// reads limits sees it; EndRaises puts back what was there.

// SmallRaiseDays is the longest a small raise lasts.
const SmallRaiseDays = 31

// MaxRaiseDays is the longest any raise lasts.
const MaxRaiseDays = 366

// ErrRaise is a raise that cannot be made, and why.
var ErrRaise = errors.New("that cannot be raised")

// Raise is a limit raised until a date.
type Raise struct {
	ID       uuid.UUID `json:"id"`
	Key      string    `json:"key"`
	Value    float64   `json:"value"`
	Before   *float64  `json:"-"` // the business's own value it goes back to
	Until    time.Time `json:"until"`
	Reason   string    `json:"reason"`
	RaisedBy string    `json:"raised_by"`
	RaisedAt time.Time `json:"raised_at"`
}

// zeroIsLess are the limits whose 0 is neither "no limit" nor off but a
// default, less than a raised one.
var zeroIsLess = map[string]bool{"container_concurrency": true, "ingest_burst": true, "ingest_ceiling_burst": true}

// CanLift reports whether a limit can be lifted altogether (raised to 0).
func CanLift(key string) bool { return !zeroIsLess[key] && !zeroIsOff[key] }

func plain(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

// RaisedIn is what a limit allowed at most from one time to another, given
// what it is now: a raise in force in that time counts, though it ended.
func RaisedIn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, key string, now int64, from, to time.Time) (int64, error) {
	if now == 0 {
		return 0, nil
	}
	var most float64
	var lifted bool
	err := tx.QueryRow(ctx, `SELECT COALESCE(max(value), 0), COALESCE(bool_or(value = 0), false) FROM limit_raises
		WHERE tenant_id = $1 AND limit_key = $2 AND raised_at < $4 AND COALESCE(ended_at, until) > $3`, tenant, key, from, to).Scan(&most, &lifted)
	if lifted {
		return 0, err
	}
	return max(now, int64(most)), err
}

// SmallRaise reports whether raising a limit of now to value, for so long,
// is small enough for one person: at most twice as much, for at most a
// month, and never "no limit".
func SmallRaise(now, value float64, lasts time.Duration) bool {
	return now > 0 && value > 0 && value <= 2*now && lasts <= SmallRaiseDays*24*time.Hour
}

// openRaises are a tenant's raises that have not ended.
func openRaises(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Raise, error) {
	rows, err := tx.Query(ctx, `SELECT id, limit_key, value, before, until, reason, raised_by, raised_at FROM limit_raises
		WHERE tenant_id = $1 AND ended_at IS NULL ORDER BY until, limit_key`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Raise])
}

// OwnLimits reads the limits set for a tenant itself as they are without
// what is raised only until a date, and those raises.
func OwnLimits(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (map[string]any, []Raise, error) {
	over, err := overrides(ctx, tx, tenant)
	if err != nil {
		return nil, nil, err
	}
	raises, err := openRaises(ctx, tx, tenant)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range raises {
		if v, ok := over[r.Key].(float64); !ok || v != r.Value {
			continue // set to something else since
		}
		if delete(over, r.Key); r.Before != nil {
			over[r.Key] = *r.Before
		}
	}
	return over, raises, nil
}

// UnraisedTx is a tenant's limits, by key, as they are without its raises:
// what a raise is measured against. And the raises.
func (s *Store) UnraisedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (map[string]float64, []Raise, error) {
	over, raises, err := OwnLimits(ctx, tx, tenant)
	if err != nil {
		return nil, nil, err
	}
	l, err := s.effective(ctx, tx, tenant, over)
	if err != nil {
		return nil, nil, err
	}
	return l.numbers(), raises, nil
}

func (l Limits) numbers() map[string]float64 {
	out := map[string]float64{}
	for k, v := range l.toMap() {
		if n, ok := v.(float64); ok {
			out[k] = n
		}
	}
	return out
}

// CheckRaiseTx refuses a raise that would do nothing or lower the limit,
// and returns what the limit is without one. The value is as ParseLimit
// read it.
func (s *Store) CheckRaiseTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, key string, value float64, until time.Time) (float64, error) {
	limits, raises, err := s.UnraisedTx(ctx, tx, tenant)
	if err != nil {
		return 0, err
	}
	now := limits[key]
	for _, r := range raises {
		if r.Key == key && r.Value != value && value != 0 && (r.Value == 0 || value < r.Value) {
			return now, fmt.Errorf("%w: it is raised higher already: end that first", ErrRaise)
		}
	}
	lasts := time.Until(until)
	switch {
	case lasts <= 0:
		return now, fmt.Errorf("%w: the end date has passed", ErrRaise)
	case lasts > MaxRaiseDays*24*time.Hour:
		return now, fmt.Errorf("%w: a raise lasts at most a year", ErrRaise)
	case value == 0 && !CanLift(key):
		return now, fmt.Errorf("%w: it cannot be lifted altogether: give a number", ErrRaise)
	case now == 0 && !zeroIsOff[key]:
		return now, fmt.Errorf("%w: it has no limit already", ErrRaise)
	case value <= now && value != 0:
		return now, fmt.Errorf("%w: it is %s already", ErrRaise, plain(now))
	}
	// Under a partner, its limit holds whatever a sub-tenant's own says.
	over, _, err := OwnLimits(ctx, tx, tenant)
	if err != nil {
		return now, err
	}
	over[key] = value
	l, err := s.effective(ctx, tx, tenant, over)
	if err != nil {
		return now, err
	}
	if got := l.numbers()[key]; got != value {
		return now, fmt.Errorf("%w: its partner allows %s: raise the partner's", ErrRaise, plain(got))
	}
	return now, nil
}

// RaiseLimitTx raises a limit until a date, in tx (the tenant in scope),
// and returns what it was. The caller audits it, and calls ForgetLimits
// once it is committed.
func (s *Store) RaiseLimitTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, key string, value float64, until time.Time, reason, by string) (float64, error) {
	now, err := s.CheckRaiseTx(ctx, tx, tenant, key, value, until)
	if err != nil {
		return now, err
	}
	_, err = tx.Exec(ctx, `SELECT taskiem_ops_raise_limit($1, $2, $3, $4, $5, $6, $7)`, uuid.New(), tenant, key, value, until, reason, by)
	return now, err
}

// EndRaiseTx ends a tenant's raise now; ErrNotFound when there is none open
// by that id.
func (s *Store) EndRaiseTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, how, by string) (Raise, error) {
	raises, err := openRaises(ctx, tx, tenant)
	if err != nil {
		return Raise{}, err
	}
	for _, r := range raises {
		if r.ID != id {
			continue
		}
		var ended bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_end_raise($1, $2, $3, $4)`, tenant, id, how, by).Scan(&ended); err != nil {
			return r, err
		}
		if ended {
			return r, nil
		}
	}
	return Raise{}, fmt.Errorf("the raise: %w", ErrNotFound)
}

// EndRaises ends every raise whose date has come, and every one the
// business's plan has caught up with: left alone, it would hold a business
// that moved to a bigger plan to less than it pays for.
func (s *Store) EndRaises(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, `SELECT tenant_id, id FROM taskiem_open_raises()`)
	if err != nil {
		return err
	}
	type open struct{ Tenant, ID uuid.UUID }
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[open])
	if err != nil {
		return err
	}
	var failed error
	for _, o := range list {
		ended := false
		err := dbTx(ctx, s, o.Tenant, func(tx pgx.Tx) error {
			limits, raises, err := s.UnraisedTx(ctx, tx, o.Tenant)
			if err != nil {
				return err
			}
			for _, r := range raises {
				if r.ID != o.ID {
					continue
				}
				now, how := limits[r.Key], ""
				switch {
				case !time.Now().Before(r.Until):
					how = "over"
				case now == 0 && !zeroIsOff[r.Key], r.Value != 0 && now >= r.Value:
					how = "outgrown"
				default:
					return nil
				}
				if _, err := s.EndRaiseTx(ctx, tx, o.Tenant, r.ID, how, "limits"); errors.Is(err, ErrNotFound) {
					return nil // another scheduler did
				} else if err != nil {
					return err
				}
				ended = true
				raw, _ := json.Marshal(map[string]any{"limit": r.Key, "from": r.Value, "to": now, "why": how})
				_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'limits', 'limits.raise.end', $2, $3)`, o.Tenant, r.Key, raw)
				return err
			}
			return nil
		})
		if ended && err == nil {
			s.ForgetLimits(o.Tenant)
		}
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("tenant %s: %w", o.Tenant, err))
		}
	}
	return failed
}

// RaiseEnder ends raises, looking every minute.
type RaiseEnder struct {
	Store  *Store
	Logger *slog.Logger
}

// Run runs until ctx ends.
func (e *RaiseEnder) Run(ctx context.Context) error {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	jobwatch.Began(ctx, e.Store.Pool, e.Logger, jobwatch.Limits)
	for {
		err := e.Store.EndRaises(ctx)
		if err != nil && ctx.Err() == nil {
			e.Logger.Error("limits: ending raises", "err", err)
		}
		jobwatch.Beat(ctx, e.Store.Pool, e.Logger, jobwatch.Limits, err)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

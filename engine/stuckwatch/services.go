package stuckwatch

import (
	"context"
	"errors"
	"hash/crc32"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/effects"
)

// A connected service fails when, over the last hour, at least failsAtLeast
// calls got no answer, for more than one business, and those are half of all
// calls or more; and it has not come back in the last minutes.
const (
	failsAtLeast = 4
	flushAfter   = 20 * time.Second
	writeTimeout = 5 * time.Second
)

// Result is what a call to a connected service came to.
type Result int

const (
	Answered Result = iota
	Refused         // it answered no: to what was asked, or to the key
	Failed          // it did not answer, or could not
)

type calls struct {
	ok, refused, failed int64
	who                 map[int32]bool
	fault               string
}

// Recorder counts calls, and writes them down every few seconds while there
// are any: a worker makes many. What was counted in the last seconds before
// the process ends is lost. A nil one counts nothing.
type Recorder struct {
	Pool *pgxpool.Pool
	Log  *slog.Logger

	mu  sync.Mutex
	got map[string]*calls
}

// Called counts one call for a business to a service that comes with Taskiem
// ("paystack@1"). words is the error, of which its kind alone is kept.
func (r *Recorder) Called(tenant uuid.UUID, connector string, res Result, words string) {
	if r == nil || r.Pool == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.got == nil {
		r.got = map[string]*calls{}
		time.AfterFunc(flushAfter, r.Flush)
	}
	name, _, _ := strings.Cut(connector, "@")
	c := r.got[name]
	if c == nil {
		c = &calls{who: map[int32]bool{}}
		r.got[name] = c
	}
	switch res {
	case Answered:
		c.ok++
	case Refused:
		c.refused++
	default:
		c.failed++
		c.who[int32(crc32.ChecksumIEEE(tenant[:]))] = true //nolint:gosec // any 32 bits tell businesses apart
		c.fault = FaultOf(words)
	}
}

// Error counts one call by the error it came to.
func (r *Recorder) Error(tenant uuid.UUID, connector string, err error) {
	switch {
	case r == nil:
	case err == nil:
		r.Called(tenant, connector, Answered, "")
	case effects.Classify(err) == effects.KindFatal:
		r.Called(tenant, connector, Refused, "")
	default:
		r.Called(tenant, connector, Failed, err.Error())
	}
}

// Flush writes down what was counted.
func (r *Recorder) Flush() {
	if r == nil {
		return
	}
	r.mu.Lock()
	got := r.got
	r.got = nil
	r.mu.Unlock()
	if len(got) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	for name, c := range got {
		var fault *string
		if c.fault != "" {
			fault = &c.fault
		}
		if _, err := r.Pool.Exec(ctx, `SELECT taskiem_connector_called($1, $2, $3, $4, $5, $6)`, name, c.ok, c.refused, c.failed, slices.Collect(maps.Keys(c.who)), fault); err != nil {
			if r.Log != nil && !errors.Is(err, context.Canceled) {
				r.Log.Warn("connected services: writing down what calls came to", "err", err)
			}
			return
		}
	}
}

var httpStatus = regexp.MustCompile(`\b(429|5\d\d)\b`)

// FaultOf is the kind of an error: "http 503", "too slow", "no answer".
func FaultOf(words string) string {
	if m := httpStatus.FindString(words); m != "" {
		return "http " + m
	}
	l := strings.ToLower(words)
	if strings.Contains(l, "timeout") || strings.Contains(l, "deadline exceeded") || strings.Contains(l, "timed out") {
		return "too slow"
	}
	return "no answer"
}

// Service is how one connected service answers.
type Service struct {
	Connector                       string
	OK, Refused, Failed             int64 // in the last hour
	Businesses                      int   // it failed for
	NowOK, NowFailed                int64 // in the last minutes
	DayOK, DayRefused, DayFailed    int64
	LastOK, LastFailed, FailingFrom *time.Time
	Fault                           *string
}

// Failing is that it is the service, and not a business's own key or
// request.
func (s Service) Failing() bool {
	return s.Failed >= failsAtLeast && s.Businesses > 1 && s.Failed >= s.OK+s.Refused && !s.back()
}

// Look is that some calls got no answer.
func (s Service) Look() bool { return !s.Failing() && s.Failed > 0 && !s.back() }

func (s Service) back() bool { return s.NowOK > s.NowFailed }

// Services are those called in the last week.
func Services(ctx context.Context, pool *pgxpool.Pool) ([]Service, error) {
	rows, err := pool.Query(ctx, `SELECT connector, ok, refused, failed, businesses, now_ok, now_failed, day_ok, day_refused, day_failed, last_ok, last_failed, failing_since, fault FROM taskiem_connector_health()`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Service])
}

// ServiceProblems says each that fails, in a line that stays the same while
// it lasts.
func ServiceProblems(list []Service) []string {
	var out []string
	for _, s := range list {
		if s.Failing() {
			out = append(out, "services: "+s.Connector+" does not answer: open Connected services in the staff console")
		}
	}
	return out
}

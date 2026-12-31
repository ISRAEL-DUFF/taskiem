package api

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/support"
)

// Moderation figures (docs/operator-console.md#moderation-figures): how much
// comes into the review queues, how fast it is decided and by whom, and what
// the checks that run by themselves said. Times and counts only, never what
// was reviewed.

// figuresMost is how many reviews one answer counts: past it the page says
// that it is not all of them.
const figuresMost = 100_000

// figureQueues are the queues, in the order they are shown.
var figureQueues = []string{"storefront", "page", "badge", "page_appeal", "person", "customer", "held", "appeal"}

type opsReviewTime struct {
	Queue   string
	Came    time.Time
	Done    *time.Time
	Outcome string
	By      string
}

type opsQueueFigures struct {
	Queue   string `json:"queue"`
	Came    int    `json:"came"`
	Decided int    `json:"decided"`
	// Itself is how many of Decided no person decided. The times are of the
	// others: Typical is half of them, Slow nine in ten, in minutes.
	Itself  int `json:"itself"`
	Typical int `json:"typical"`
	Slow    int `json:"slow"`
	// InTime is how many were decided within four support hours.
	InTime   int            `json:"in_time"`
	Outcomes map[string]int `json:"outcomes"`
	Waiting  int            `json:"waiting"`
	Late     int            `json:"late"`
	Oldest   *time.Time     `json:"oldest"`
	took     []time.Duration
}

type opsReviewerFigures struct {
	Who     string `json:"who"`
	Decided int    `json:"decided"`
	Typical int    `json:"typical"`
	InTime  int    `json:"in_time"`
	took    []time.Duration
}

// tookMinutes is the time that part (0 to 1) of them took at most.
func tookMinutes(took []time.Duration, part float64) int {
	if len(took) == 0 {
		return 0
	}
	slices.Sort(took)
	i := int(part * float64(len(took)-1))
	return int(took[i].Round(time.Minute) / time.Minute)
}

// moderationFigures works out the figures of what came or was decided since
// from, or waits at now.
func moderationFigures(times []opsReviewTime, from, now time.Time) ([]opsQueueFigures, []opsReviewerFigures) {
	queues := make([]opsQueueFigures, len(figureQueues))
	for i, k := range figureQueues {
		queues[i] = opsQueueFigures{Queue: k, Outcomes: map[string]int{}}
	}
	people := map[string]*opsReviewerFigures{}
	for _, x := range times {
		i := slices.Index(figureQueues, x.Queue)
		if i < 0 {
			continue
		}
		q := &queues[i]
		if !x.Came.Before(from) {
			q.Came++
		}
		due := support.Due(x.Came, reviewLate)
		if x.Done == nil {
			q.Waiting++
			q.Late += btoi(now.After(due))
			if q.Oldest == nil || x.Came.Before(*q.Oldest) {
				came := x.Came
				q.Oldest = &came
			}
			continue
		}
		if x.Done.Before(from) {
			continue
		}
		q.Decided++
		q.Outcomes[x.Outcome]++
		who, staff := strings.CutPrefix(x.By, "operator:")
		if !staff {
			q.Itself++
			continue
		}
		took, in := x.Done.Sub(x.Came), btoi(!x.Done.After(due))
		q.took, q.InTime = append(q.took, took), q.InTime+in
		p := people[who]
		if p == nil {
			p = &opsReviewerFigures{Who: who}
			people[who] = p
		}
		p.Decided++
		p.InTime += in
		p.took = append(p.took, took)
	}
	for i := range queues {
		queues[i].Typical, queues[i].Slow = tookMinutes(queues[i].took, .5), tookMinutes(queues[i].took, .9)
	}
	out := []opsReviewerFigures{}
	for _, p := range people {
		p.Typical = tookMinutes(p.took, .5)
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b opsReviewerFigures) int {
		return cmp.Or(cmp.Compare(b.Decided, a.Decided), cmp.Compare(a.Who, b.Who))
	})
	return queues, out
}

type opsCheckCount struct {
	What    string `json:"what"`
	Verdict string `json:"verdict"`
	Count   int64  `json:"count"`
}

type opsActionCount struct {
	Action string `json:"action"`
	Count  int64  `json:"count"`
	Lifted int64  `json:"lifted"`
}

// opsModerationFigures is GET /v1/ops/moderation-figures?days=: the last 7,
// 30 or 90 days. Messages held are kept no longer.
func (s *Server) opsModerationFigures(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(cmp.Or(r.URL.Query().Get("days"), "30"))
	if days != 7 && days != 30 && days != 90 {
		writeErr(w, http.StatusBadRequest, "days is 7, 30 or 90")
		return
	}
	ctx, now := r.Context(), time.Now()
	from := now.AddDate(0, 0, -days)
	var times []opsReviewTime
	var checks []opsCheckCount
	var actions []opsActionCount
	more := false
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		for _, fn := range []string{"taskiem_ops_review_times", "taskiem_ops_review_times_people"} {
			list, err := opsRows[opsReviewTime](ctx, tx, `SELECT queue, came, done, outcome, decided_by FROM `+fn+`($1, $2)`, from, figuresMost+1)
			if err != nil {
				return err
			}
			more = more || len(list) > figuresMost
			times = append(times, list...)
		}
		if checks, err = opsRows[opsCheckCount](ctx, tx, `SELECT what, verdict, n FROM taskiem_ops_check_counts($1)`, from); err != nil {
			return err
		}
		actions, err = opsRows[opsActionCount](ctx, tx, `SELECT action, n, lifted FROM taskiem_ops_people_action_counts($1)`, from)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	queues, people := moderationFigures(times, from, now)
	writeJSON(w, http.StatusOK, map[string]any{"days": days, "queues": queues, "people": people, "checks": checks, "actions": actions, "not_all": more})
}

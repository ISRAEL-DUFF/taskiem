package api

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/status"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
	"github.com/israel-duff/taskiem/engine/totals"
)

// The first page of the console (docs/operator-console.md#home): how the
// platform is doing, and what waits for the person looking.

// totalsLate is how long without a count means the job has stopped: it
// counts every hour.
const totalsLate = 3 * time.Hour

// opsHomeTotals is the platform's figures over 7 or 30 full days against as
// many before. It reads the daily totals only, never a business.
func (s *Server) opsHomeTotals(w http.ResponseWriter, r *http.Request) {
	days := 30
	switch r.URL.Query().Get("days") {
	case "", "30":
	case "7":
		days = 7
	default:
		writeErr(w, http.StatusBadRequest, "days is 7 or 30")
		return
	}
	now := time.Now()
	rep, err := totals.ReadReport(r.Context(), s.Store.Pool, days, now)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		*totals.Report
		// Late is that the figures have not been counted for some hours.
		Late bool `json:"late"`
	}{rep, rep.CountedAt != nil && now.Sub(*rep.CountedAt) > totalsLate})
}

// opsNeed is one kind of thing that waits: how many, and since when. It
// names nobody.
type opsNeed struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
	// More is that there may be others: Count is as many as its list shows.
	More   bool       `json:"more"`
	Oldest *time.Time `json:"oldest"`
	// Late is how many of them are past the day they were due.
	Late int64 `json:"late"`
}

// opsNeedLists are the queues that are counted from the function their own
// page lists them with, so that the two agree: a count and the oldest.
// Any one of may sees it; most is how many rows the function gives. With
// byThem, $1 is the person looking, whose own work another must decide.
var opsNeedLists = []struct {
	key    string
	may    []ops.Permission
	most   int64
	sql    string
	byThem bool
}{
	{"storefront_reviews", []ops.Permission{ops.Trust}, 1000, `SELECT count(*), min(created_at) FROM taskiem_ops_storefront_reviews('pending', NULL, NULL, 1000, 0)`, false},
	{"business_apps", []ops.Permission{ops.Trust}, 200, `SELECT count(*), min(published_at) FROM taskiem_ops_apps(true)`, false},
	{"app_listings", []ops.Permission{ops.Trust}, 200, `SELECT count(*), min(sent_at) FROM taskiem_ops_app_listings(true)`, false},
	{"page_reports", []ops.Permission{ops.Trust}, 1000, `SELECT count(*), min(created_at) FROM taskiem_ops_page_reports('open', NULL, NULL, 1000, 0)`, false},
	{"people_reports", []ops.Permission{ops.Trust}, 1000, `SELECT count(*), min(created_at) FROM taskiem_ops_people_reports('open', NULL, NULL, 1000, 0)`, false},
	{"customer_reports", []ops.Permission{ops.Trust}, 1000, `SELECT count(*), min(created_at) FROM taskiem_ops_customer_reports('open', NULL, NULL, 1000, 0)`, false},
	{"held", []ops.Permission{ops.Trust}, 1000, `SELECT count(*), min(created_at) FROM taskiem_ops_people_held('held', NULL, NULL, 1000, 0)`, false},
	{"appeals", []ops.Permission{ops.Trust}, 1000, `SELECT count(*), min(created_at) FROM taskiem_ops_people_appeals('open', NULL, NULL, 1000, 0) WHERE operator <> $1`, true},
	{"photos", []ops.Permission{ops.Trust}, 1000, `SELECT count(*), min(created_at) FROM taskiem_ops_photos('unreviewed', NULL, 1000, 0)`, false},
	// Those that stopped by themselves in the last week: staff look whether it
	// is right.
	{"contact_stops", []ops.Permission{ops.Trust}, 200, `SELECT count(*), min(stopped_at) FROM taskiem_ops_stops(NULL) WHERE stopped_by = 'system' AND stopped_at > now() - interval '7 days'`, false},
	// Payment companies that do not say what they paid out, or a terminal's sales.
	{"payout_reads", []ops.Permission{ops.PayoutReads}, 0, `SELECT count(*), min(last_ok_at) FROM taskiem_ops_payout_reads() WHERE failures >= 3 OR terminals_failing > 0`, false},
	{"closures", []ops.Permission{ops.Trust}, 500, `SELECT count(*), min(since) FROM taskiem_ops_people_closure_waits(NULL)`, false},
	{"lawful", []ops.Permission{ops.Lawful}, 500, `SELECT count(*), min(received_at) FROM taskiem_ops_lawful_requests(NULL) WHERE state = 'approved' OR state = 'recorded' AND recorded_by <> $1`, true},
	{"accounts_locked", []ops.Permission{ops.AccountLock}, 500, `SELECT count(*), min(locked_at) FROM taskiem_ops_account_locks(NULL)`, false},
	// Those that wait for staff: the new number is on another account, or has
	// not said yes though its day came.
	{"recoveries", []ops.Permission{ops.PersonHelp, ops.AccountRecover}, 500, `SELECT count(*), min(started_at) FROM taskiem_ops_recoveries(NULL) WHERE problem IS NOT NULL OR confirmed_at IS NULL AND ends_at < now()`, false},
	{"closings_held", []ops.Permission{ops.BusinessClose}, 200, `SELECT count(*), min(closed_at) FROM taskiem_ops_closings(NULL) WHERE held IS NOT NULL`, false},
	{"switches", []ops.Permission{ops.HealthView}, 100, `SELECT count(*), min(off_at) FROM taskiem_ops_switches(false)`, false}, // until all is on again
	{"refunds", []ops.Permission{ops.WorkHelp}, 0, `SELECT owed, oldest FROM taskiem_ops_refunds_waiting('3 days')`, false},
	{"rider_pay", []ops.Permission{ops.WalletHelp}, 501, `SELECT count(*), min(oldest) FROM taskiem_ops_rider_pay(501, 0) WHERE stopped > 0`, false},
	{"unpaid", []ops.Permission{ops.Revenue}, 500, `SELECT count(*), NULL::timestamptz FROM taskiem_ops_find_businesses('', NULL, NULL, '', '', 'unpaid', 500, 0)`, false},
	{"payments_back", []ops.Permission{ops.RefundAsk}, 500, `SELECT count(*), min(at) FROM taskiem_ops_payments('back', NULL, NULL, '', 500, 0) WHERE owed_kobo > 0`, false},
	{"months_open", []ops.Permission{ops.BillingManage}, 0, `SELECT count(*), min(ended_at) FROM taskiem_ops_months_open()`, false},
	// Content writes to businesses on trial: how many, not which.
	{"trials_ending", []ops.Permission{ops.TrialExtend, ops.FeaturedRow}, 500, `SELECT count(*), NULL::timestamptz FROM taskiem_ops_find_businesses('', NULL, NULL, '', '', 'ending', 500, 0)`, false},
	{"trials_stuck", []ops.Permission{ops.TrialExtend, ops.FeaturedRow}, 500, `SELECT count(*), NULL::timestamptz FROM taskiem_ops_find_businesses('', NULL, NULL, '', '', 'stuck', 500, 0)`, false},
	{"featured_ending", []ops.Permission{ops.FeaturedRow}, 0, `SELECT count(*), NULL::timestamptz FROM taskiem_ops_featured() WHERE ended_at IS NULL AND until > now() AND until <= now() + interval '7 days'`, false},
	{"featured_hidden", []ops.Permission{ops.FeaturedRow}, 0, `SELECT count(*), NULL::timestamptz FROM taskiem_ops_featured() WHERE ended_at IS NULL AND starts_at <= now() AND until > now() AND NOT shown`, false},
}

// opsHomeNeeds is what waits for someone with this person's roles, and
// nothing that does not.
func (s *Server) opsHomeNeeds(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	o := operatorFrom(ctx)
	may := func(p ops.Permission) bool { return ops.Can(o.Roles, p) }
	out := []opsNeed{}
	add := func(n opsNeed) {
		if n.Count > 0 {
			out = append(out, n)
		}
	}
	steps := []struct {
		on bool
		fn func(context.Context) error
	}{
		{true, func(ctx context.Context) error {
			list, err := ops.Requests(ctx, s.Store.Pool, true)
			if err != nil {
				return err
			}
			st, err := ops.StandingOf(ctx, s.Store.Pool, o.ID)
			if err != nil {
				return err
			}
			n := opsNeed{Key: "requests", More: len(list) >= 300}
			for _, q := range list { // the oldest first
				if opsRequestFor(o, st, q).Decides {
					if n.Count++; n.Oldest == nil {
						n.Oldest = &q.AskedAt
					}
				}
			}
			add(n)
			return nil
		}},
		{true, func(ctx context.Context) error {
			// Only the reviewer list decides, whatever their roles.
			is, err := s.opsReviewer(ctx, o.Email)
			if err != nil || !is {
				return err
			}
			n := opsNeed{Key: "connectors"}
			if err := s.Store.Pool.QueryRow(ctx, `SELECT count(*), min(submitted_at) FROM taskiem_catalogue_queue(ARRAY['in_review'])`).Scan(&n.Count, &n.Oldest); err != nil {
				return err
			}
			add(n)
			return nil
		}},
		{slices.Contains(o.Roles, ops.Owner), func(ctx context.Context) error {
			// Nobody may be there to bring an Owner back.
			keys, err := ops.Passkeys(ctx, s.Store.Pool, o.ID)
			if err != nil {
				return err
			}
			left, _, err := ops.CodesLeft(ctx, s.Store.Pool, o.ID)
			if err != nil {
				return err
			}
			if len(keys) < 2 && left == 0 {
				add(opsNeed{Key: "no_spare", Count: 1})
			}
			return nil
		}},
		{may(ops.CostsManage), func(ctx context.Context) error {
			n, err := s.opsPricesMissing(ctx)
			add(opsNeed{Key: "prices", Count: int64(n)})
			return err
		}},
		{may(ops.MoneyAlarms), func(ctx context.Context) error {
			list, err := moneywatch.Open(ctx, s.Store.Pool)
			if err != nil {
				return err
			}
			n := opsNeed{Key: "money_alarms", Count: int64(len(list))}
			if len(list) > 0 {
				n.Oldest = &list[0].At
			}
			add(n)
			stuck, err := s.StuckPayments(ctx)
			if err != nil {
				return err
			}
			n = opsNeed{Key: "money_stuck", Count: int64(len(stuck))}
			if len(stuck) > 0 {
				n.Oldest = &stuck[0].At
			}
			add(n)
			return nil
		}},
		{may(ops.WalletView), func(ctx context.Context) error {
			list, err := s.opsWalletProblems(ctx)
			if err != nil {
				return err
			}
			n := opsNeed{Key: "wallets", More: len(list) >= 500}
			for _, x := range list { // no_number, which only its owner may be able to put right, comes last
				if x.What == "no_number" {
					continue
				}
				if n.Count++; n.Oldest == nil {
					n.Oldest = &x.Since
				}
			}
			add(n)
			// Payments out on hold stay in sight until they are back on.
			return platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
				holds, err := opsHoldsTx(ctx, tx, false)
				if err != nil {
					return err
				}
				n := opsNeed{Key: "payouts_held"}
				for i := len(holds) - 1; i >= 0; i-- {
					if holds[i].Tenant != nil && holds[i].Name == nil && !ops.Can(o.Roles, ops.MoneyAlarms) {
						continue
					}
					if n.Count++; n.Oldest == nil {
						n.Oldest = &holds[i].HeldAt
					}
				}
				billers, err := s.opsBillers(ctx, tx)
				if err != nil {
					return err
				}
				b := opsNeed{Key: "billers"}
				for _, x := range billers {
					if x.failing() {
						b.Count++
					}
				}
				add(b)
				add(n)
				return nil
			})
		}},
		{may(ops.HealthManage), func(ctx context.Context) error {
			jobs, err := jobwatch.States(ctx, s.Store.Pool)
			if err != nil {
				return err
			}
			n := opsNeed{Key: "jobs"}
			for _, j := range jobs {
				if j.Stopped {
					if n.Count++; n.Oldest == nil || j.LastOK.Before(*n.Oldest) {
						n.Oldest = &j.LastOK
					}
				}
			}
			add(n)
			queues, err := jobwatch.Queues(ctx, s.Store.Pool)
			if err != nil {
				return err
			}
			q := opsNeed{Key: "queues"}
			for _, x := range queues {
				if x.Behind() {
					q.Count++
				}
			}
			add(q)
			channels, err := channelwatch.States(ctx, s.Store.Pool)
			if err != nil {
				return err
			}
			c := opsNeed{Key: "channels"}
			for _, x := range channels {
				if !x.Bad() && !x.Warns() {
					continue
				}
				if c.Count++; x.Since != nil && (c.Oldest == nil || x.Since.Before(*c.Oldest)) {
					c.Oldest = x.Since
				}
			}
			add(c)
			counts, err := stuckwatch.Counts(ctx, s.Store.Pool)
			if err != nil {
				return err
			}
			st := opsNeed{Key: "stuck"}
			for _, x := range counts {
				if x.N > 0 && x.Alarm != stuckwatch.None {
					if st.Count += x.N; x.Oldest != nil && (st.Oldest == nil || x.Oldest.Before(*st.Oldest)) {
						st.Oldest = x.Oldest
					}
				}
			}
			add(st)
			services, err := stuckwatch.Services(ctx, s.Store.Pool)
			if err != nil {
				return err
			}
			sv := opsNeed{Key: "services"}
			for _, x := range services {
				if x.Failing() {
					sv.Count++
				}
			}
			add(sv)
			keys, err := stuckwatch.Keys(ctx, s.Store.Pool)
			if err != nil {
				return err
			}
			ky := opsNeed{Key: "server_keys"}
			for _, x := range keys {
				if x.Bad || x.Warns {
					ky.Count++
				}
			}
			add(ky)
			// People's details are kept past their time.
			if slices.ContainsFunc(jobs, func(j jobwatch.State) bool { return j.Name == jobwatch.RunCleanUp && j.Off == nil }) {
				old, err := jobwatch.OldRuns(ctx, s.Store.Pool)
				if err != nil {
					return err
				}
				if old.Behind() {
					add(opsNeed{Key: "old_runs", Count: old.Runs})
				}
			}
			return nil
		}},
		{may(ops.StatusManage), func(ctx context.Context) error {
			list, err := status.Incidents(ctx, s.Store.Pool, time.Now().AddDate(0, 0, -90), true)
			if err != nil {
				return err
			}
			n := opsNeed{Key: "incidents"}
			for _, i := range list {
				if !i.Closed {
					if n.Count++; n.Oldest == nil || i.CreatedAt.Before(*n.Oldest) {
						n.Oldest = &i.CreatedAt
					}
				}
			}
			add(n)
			return nil
		}},
		{may(ops.CaseManage), func(ctx context.Context) error {
			n := opsNeed{Key: "cases"}
			if err := s.Store.Pool.QueryRow(ctx, `SELECT waiting, late, oldest FROM taskiem_ops_cases_waiting()`).Scan(&n.Count, &n.Late, &n.Oldest); err != nil {
				return err
			}
			add(n)
			return nil
		}},
		{may(ops.DataRequests), func(ctx context.Context) error {
			n := opsNeed{Key: "data_requests"}
			var first *time.Time
			if err := s.Store.Pool.QueryRow(ctx, `SELECT due, late, first_due FROM taskiem_ops_data_requests_due($1::date, $2)`, dayInLagos(time.Now()), dataRequestSoon).Scan(&n.Count, &n.Late, &first); err != nil {
				return err
			}
			add(n)
			return nil
		}},
	}
	for _, st := range steps {
		if st.on {
			if err := st.fn(ctx); err != nil {
				s.fail(w, r, err)
				return
			}
		}
	}
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		for _, l := range opsNeedLists {
			if !slices.ContainsFunc(l.may, may) {
				continue
			}
			n := opsNeed{Key: l.key}
			var args []any
			if l.byThem {
				args = append(args, o.Actor())
			}
			if err := tx.QueryRow(ctx, l.sql, args...).Scan(&n.Count, &n.Oldest); err != nil {
				return err
			}
			if n.More = l.most > 0 && n.Count >= l.most; n.More {
				n.Oldest = nil // some lists give the newest only
			}
			add(n)
		}
		return nil
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"needs": out, "at": time.Now()})
}

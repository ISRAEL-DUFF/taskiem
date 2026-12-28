package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
)

// A school, for the staff who help it (docs/operator-console.md#a-school):
// what of its set-up is missing, its students' account numbers, and
// whether its money was placed. Counts, days and kinds of error: never a
// pupil, a parent, a score or an amount.

// opsSchoolSetup is what a school does before a term runs, as counts: the
// page says which are missing.
type opsSchoolSetup struct {
	Classes  int64   `json:"classes"`
	Term     *string `json:"term"`
	TermEnds *string `json:"term_ends"`
	TermOver bool    `json:"term_over"`
	Fees     int64   `json:"fees"` // items charged this term
	Pupils   int64   `json:"pupils"`
	// NoParent are pupils with nobody to write to.
	NoParent int64 `json:"no_parent"`
	Enrolled int64 `json:"enrolled"`
	Invoiced int64 `json:"invoiced"` // of those enrolled this term
	Accounts bool  `json:"accounts"` // it chose where account numbers come from
	Results  bool  `json:"results"`
	Teachers int64 `json:"teachers"` // classes with a teacher this session
}

type opsSchoolAccounts struct {
	Status string        `json:"status"` // issuing, issued, failed, unknown
	Retry  bool          `json:"retry"`  // tried again by itself
	Count  int64         `json:"count"`
	LastAt time.Time     `json:"last_at"`
	Fault  *opsFaultKind `json:"fault"`
}

type opsSchoolClose struct {
	Day        string    `json:"day"`
	RanAt      time.Time `json:"ran_at"`
	Reconciles bool      `json:"reconciles"`
	Problems   int       `json:"problems"`
	Unmatched  int64     `json:"unmatched"` // payments no invoice counts, as of it
}

type opsSchoolView struct {
	Setup    opsSchoolSetup      `json:"setup"`
	Accounts []opsSchoolAccounts `json:"accounts"`
	Close    *opsSchoolClose     `json:"close"`
	Claims   opsWaiting          `json:"claims"`  // families who say they paid
	Pending  opsWaiting          `json:"pending"` // waiting for a second person
}

// opsSchool serves GET /v1/ops/tenants/{id}/school.
func (s *Server) opsSchool(w http.ResponseWriter, r *http.Request) {
	t, err := s.opsPlanBusiness(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var v opsSchoolView
	on := false
	if err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
		state, err := areas.Load(r.Context(), tx, t.ID)
		if err != nil {
			return err
		}
		if on = state.On(areas.Schools); !on {
			return nil
		}
		v, err = opsSchoolTx(r.Context(), tx, t.ID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !on {
		writeErr(w, http.StatusNotFound, "it has no Schools area")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": t, "school": v, "at": time.Now()})
}

func opsSchoolTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (v opsSchoolView, err error) {
	x := &v.Setup
	if err = tx.QueryRow(ctx, `WITH term AS (SELECT * FROM school_terms WHERE tenant_id = $1 AND current LIMIT 1),
		  pupil AS (SELECT * FROM school_students WHERE tenant_id = $1 AND status = 'active')
		SELECT (SELECT count(*) FROM school_classes WHERE tenant_id = $1 AND deleted_at IS NULL),
		  (SELECT t.name || ' ' || s.label FROM term t JOIN school_sessions s ON s.tenant_id = $1 AND s.id = t.session_id),
		  (SELECT ends_on::text FROM term), COALESCE((SELECT ends_on < (now() AT TIME ZONE 'Africa/Lagos')::date FROM term), false),
		  (SELECT count(*) FROM school_fee_items f JOIN term t ON f.term_id = t.id WHERE f.tenant_id = $1),
		  (SELECT count(*) FROM pupil),
		  (SELECT count(*) FROM pupil p WHERE NOT EXISTS (SELECT 1 FROM school_guardians g WHERE g.tenant_id = $1 AND g.family_id = p.family_id)),
		  (SELECT count(*) FROM school_enrollments e JOIN term t ON e.term_id = t.id WHERE e.tenant_id = $1),
		  (SELECT count(*) FROM school_enrollments e JOIN term t ON e.term_id = t.id WHERE e.tenant_id = $1
		     AND EXISTS (SELECT 1 FROM school_term_invoices i WHERE i.tenant_id = $1 AND i.term_id = e.term_id AND i.student_id = e.student_id)),
		  EXISTS (SELECT 1 FROM school_settings WHERE tenant_id = $1 AND COALESCE(issuing_channel, '') <> ''),
		  EXISTS (SELECT 1 FROM school_results_setup WHERE tenant_id = $1),
		  (SELECT count(DISTINCT c.class_id) FROM school_class_teachers c JOIN term t ON c.session_id = t.session_id
		     JOIN school_classes k ON k.tenant_id = $1 AND k.id = c.class_id AND k.deleted_at IS NULL WHERE c.tenant_id = $1)`, id).
		Scan(&x.Classes, &x.Term, &x.TermEnds, &x.TermOver, &x.Fees, &x.Pupils, &x.NoParent, &x.Enrolled, &x.Invoiced, &x.Accounts, &x.Results, &x.Teachers); err != nil {
		return v, err
	}
	// Accounts, with the reasons grouped by kind: one provider's words for
	// a refusal differ by the pupil's name in them.
	type row struct {
		Status string
		Retry  bool
		Error  string
		Count  int64
		LastAt time.Time
	}
	rows, err := opsRows[row](ctx, tx, `SELECT a.status, a.retry, COALESCE(a.error, ''), count(*), max(a.updated_at) FROM school_student_accounts a
		JOIN school_students p ON p.tenant_id = $1 AND p.id = a.student_id AND p.status = 'active'
		WHERE a.tenant_id = $1 GROUP BY 1, 2, 3 ORDER BY 1, 2, 5 DESC LIMIT 2000`, id)
	if err != nil {
		return v, err
	}
	v.Accounts = []opsSchoolAccounts{}
	type kind struct {
		status, class string
		http          int
		retry         bool
	}
	at := map[kind]int{}
	for _, a := range rows {
		k, fault := kind{status: a.Status, retry: a.Retry}, (*opsFaultKind)(nil)
		if a.Status != "issued" && a.Status != "issuing" {
			if fault = opsTextFault(a.Error); fault != nil {
				k.class, k.http = fault.Class, fault.HTTP
			}
		}
		i, ok := at[k]
		if !ok {
			i = len(v.Accounts)
			at[k] = i
			v.Accounts = append(v.Accounts, opsSchoolAccounts{Status: a.Status, Retry: a.Retry, LastAt: a.LastAt, Fault: fault})
		}
		v.Accounts[i].Count += a.Count
		if a.LastAt.After(v.Accounts[i].LastAt) {
			v.Accounts[i].LastAt = a.LastAt
		}
	}
	closes, err := opsRows[opsSchoolClose](ctx, tx, `SELECT day::text, ran_at, reconciles, problems, COALESCE((report->'unmatched'->>'count')::bigint, 0)
		FROM school_daily_closes WHERE tenant_id = $1 ORDER BY day DESC LIMIT 1`, id)
	if err != nil {
		return v, err
	}
	if len(closes) > 0 {
		v.Close = &closes[0]
	}
	err = tx.QueryRow(ctx, `SELECT c.n, c.oldest, p.n, p.oldest FROM
		(SELECT count(*) AS n, min(created_at) AS oldest FROM school_payment_claims WHERE tenant_id = $1 AND status = 'open') c,
		(SELECT count(*) AS n, min(requested_at) AS oldest FROM school_pending_postings WHERE tenant_id = $1 AND status = 'pending') p`, id).
		Scan(&v.Claims.Count, &v.Claims.Oldest, &v.Pending.Count, &v.Pending.Oldest)
	return v, err
}

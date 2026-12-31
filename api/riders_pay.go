package api

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/templates"
)

// Paying riders (docs/dispatch.md D5): Riders > Pay shows what each rider
// is due (their fees since the last payout, less the cash they owe),
// keeps their bank accounts, sets up the weekly payout from the
// pay-riders-weekly template, and starts it now.

const payRidersTemplate = "pay-riders-weekly"

type ridersPayView struct {
	Lines []dispatch.PayLine `json:"lines"`
	// WorkflowID is the pay-riders workflow, once set up.
	WorkflowID *uuid.UUID        `json:"workflow_id"`
	Payouts    []dispatch.Payout `json:"payouts"`
	// PayDay (0 is Sunday) and PayTime ("17:00", Lagos time) are when the
	// weekly payout starts, as last set; left out until it is set up, or
	// when its schedule was changed to something else in Automation.
	PayDay  *int   `json:"pay_day,omitempty"`
	PayTime string `json:"pay_time,omitempty"`
}

// weeklyCron is the pay-riders template's schedule: "0 17 * * 5".
var weeklyCron = regexp.MustCompile(`^([0-5]?[0-9]) ([01]?[0-9]|2[0-3]) \* \* ([0-6])$`)

// payWhen reads the weekly payout's day and time out of its workflow's
// schedule.
func payWhen(cron string) (day *int, at string) {
	m := weeklyCron.FindStringSubmatch(strings.TrimSpace(cron))
	if m == nil {
		return nil, ""
	}
	minute, _ := strconv.Atoi(m[1])
	hour, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	return &d, fmt.Sprintf("%02d:%02d", hour, minute)
}

// getRidersPay is GET /v1/riders/pay.
func (s *Server) getRidersPay(w http.ResponseWriter, r *http.Request) {
	if !s.dispatchReady(w, r) {
		return
	}
	p := principalFrom(r.Context())
	var out ridersPayView
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.Lines, err = s.Dispatch.PayLinesTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		if out.Payouts, err = s.Dispatch.PayoutsTx(r.Context(), tx, p.TenantID, 50); err != nil {
			return err
		}
		err = tx.QueryRow(r.Context(), `SELECT payout_workflow_id FROM dispatch_settings WHERE tenant_id = $1`, p.TenantID).Scan(&out.WorkflowID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil || out.WorkflowID == nil {
			return err
		}
		var cron string
		err = tx.QueryRow(r.Context(), `SELECT COALESCE(definition->'trigger'->'config'->>'cron', '') FROM workflow_versions
			WHERE workflow_id = $1 ORDER BY version DESC LIMIT 1`, *out.WorkflowID).Scan(&cron)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		out.PayDay, out.PayTime = payWhen(cron)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// riderOpBank is the step-up operation for a rider's bank account, bound
// to the rider.
const riderOpBank = "rider.bank"

// putRiderBank is PUT /v1/riders/{id}/bank: the account a rider's payouts
// go to; their bank confirms the name at the first payout. Where riders'
// money goes, so the person changing it confirms it is them (a passkey or
// authenticator code), and an API key cannot.
func (s *Server) putRiderBank(w http.ResponseWriter, r *http.Request) {
	if !s.dispatchReady(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		dispatch.Bank
		stepUpProof
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	// The account is checked and the rider found first, so nobody is asked
	// to confirm a change that would be refused.
	if _, err := in.Clean(); err != nil {
		s.dispatchFail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		_, err := s.Riders.GetTx(r.Context(), tx, p.TenantID, id)
		return err
	}); err != nil {
		s.dispatchFail(w, r, err)
		return
	}
	method, ok := s.personStepUp(w, r, in.stepUpProof, riderOpBank, id.String(), "changes to a rider's bank account", "changing a rider's bank account")
	if !ok {
		return
	}
	var shown string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		shown, err = s.Dispatch.SetBankTx(r.Context(), tx, p.TenantID, id, in.Bank, p.Actor(), method)
		return err
	}); err != nil {
		s.dispatchFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bank": shown})
}

// payoutNotPaid is POST /v1/riders/payouts/{id}/not-paid: the owner, having
// checked their bank, says a payout stuck being paid was not paid; its
// deliveries are paid in the next payout. Refused while its run is going.
func (s *Server) payoutNotPaid(w http.ResponseWriter, r *http.Request) {
	if !s.dispatchReady(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		return s.Dispatch.MarkNotPaidTx(r.Context(), tx, p.TenantID, id, p.Actor())
	}); err != nil {
		s.dispatchFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "failed"})
}

var payTime = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// setupRidersPay is PUT /v1/riders/pay/setup: the weekly payout's day,
// time and payments account (the business's Taskiem wallet unless another
// is chosen), made (or a new version) from the pay-riders-weekly template
// and published, under the business's publishing rules.
func (s *Server) setupRidersPay(w http.ResponseWriter, r *http.Request) {
	if !s.dispatchReady(w, r) {
		return
	}
	var in struct {
		PayDay         int    `json:"pay_day"`
		PayTime        string `json:"pay_time"`
		RailConnection string `json:"rail_connection"`
		FundingAccount string `json:"funding_account"`
		ApproverRole   string `json:"approver_role"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	switch {
	case in.PayDay < 0 || in.PayDay > 6:
		s.fail(w, r, fmt.Errorf("%w: the day is 0 (Sunday) to 6 (Saturday)", errBadRequest))
		return
	case !payTime.MatchString(in.PayTime):
		s.fail(w, r, fmt.Errorf("%w: the time is like 17:00", errBadRequest))
		return
	}
	if in.ApproverRole == "" {
		in.ApproverRole = "owner"
	}
	tpl, ok := templates.Default().Get(payRidersTemplate)
	if !ok {
		s.fail(w, r, fmt.Errorf("%w: paying riders is not available here", errConflict))
		return
	}
	p := principalFrom(r.Context())
	var wf uuid.UUID
	var version int
	var waiting bool
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		// With no payments account chosen, riders are paid from the
		// business's Taskiem wallet.
		if in.RailConnection == "" || in.RailConnection == secrets.PlatformName {
			var wallet *string
			err := tx.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, p.TenantID).Scan(&wallet)
			if errors.Is(err, pgx.ErrNoRows) || err == nil && (wallet == nil || *wallet == "") {
				return fmt.Errorf("%w: choose the payments account riders are paid from, or turn on receiving money with Taskiem", errConflict)
			}
			if err != nil {
				return err
			}
			in.RailConnection, in.FundingAccount = secrets.PlatformName, *wallet
		}
		doc, err := tpl.Instantiate(map[string]any{"pay_day": in.PayDay, "pay_time": in.PayTime, "rail_connection": in.RailConnection,
			"funding_account": in.FundingAccount, "approver_role": in.ApproverRole}, "Pay riders")
		if err != nil {
			return fmt.Errorf("%w: %s", errBadRequest, err.Error())
		}
		if _, err := tx.Exec(ctx, `INSERT INTO dispatch_settings (tenant_id) VALUES ($1) ON CONFLICT DO NOTHING`, p.TenantID); err != nil {
			return err
		}
		var have *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT payout_workflow_id FROM dispatch_settings WHERE tenant_id = $1 FOR UPDATE`, p.TenantID).Scan(&have); err != nil {
			return err
		}
		g, err := governanceTx(ctx, tx)
		if err != nil {
			return err
		}
		// A second person publishes it when any environment it deploys to
		// needs one (four-eyes for all, or per environment).
		if waiting, err = publishNeedsApproval(ctx, tx, g, nil); err != nil {
			return err
		}
		if wf, version, err = s.managedWorkflowTx(r, tx, managedWorkflow{Name: "Pay riders", Template: payRidersTemplate, What: "how riders are paid"},
			doc, have, waiting); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE dispatch_settings SET payout_workflow_id = $2, updated_at = now() WHERE tenant_id = $1`, p.TenantID, wf)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Under four-eyes publishing, it runs once a second person approves.
	writeJSON(w, http.StatusOK, map[string]any{"workflow_id": wf, "version": version, "waiting": waiting})
}

// payRiders is POST /v1/riders/pay: the payout now, as the weekly one
// runs; the approver approves it in Approvals or chat. One payout is open
// at a time: while a payout's run has not ended (waiting to be approved,
// being paid), a second is refused, and the same request sent again (its
// Idempotency-Key, after a timeout) answers the payout it started. Two
// requests at the same moment start one run: the run is keyed by the
// payout before it.
func (s *Server) payRiders(w http.ResponseWriter, r *http.Request) {
	if !s.dispatchReady(w, r) {
		return
	}
	p := principalFrom(r.Context())
	key, err := optionalKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	const trigger = "riders/pay"
	var wf *uuid.UUID
	var version int
	var batch uuid.UUID
	var again *uuid.UUID
	err = s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		err := tx.QueryRow(ctx, `SELECT payout_workflow_id FROM dispatch_settings WHERE tenant_id = $1`, p.TenantID).Scan(&wf)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && wf == nil {
			return fmt.Errorf("%w: set up paying riders first", errConflict)
		}
		if err != nil {
			return err
		}
		if key != "" {
			// The same request again: the payout it started.
			var run uuid.UUID
			var dedup string
			err := tx.QueryRow(ctx, `SELECT b.run_id, b.dedup_key FROM trigger_receipts k JOIN trigger_receipts b
				ON b.tenant_id = k.tenant_id AND b.trigger_id = k.trigger_id AND b.run_id = k.run_id AND b.dedup_key LIKE 'riders-pay:%'
				WHERE k.tenant_id = $1 AND k.trigger_id = $2 AND k.dedup_key = $3`, p.TenantID, trigger, "riders-pay-key:"+key).Scan(&run, &dedup)
			if err == nil {
				if batch, err = uuid.Parse(strings.TrimPrefix(dedup, "riders-pay:")); err != nil {
					return err
				}
				again = &run
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		version, err = deployedVersion(ctx, tx, *wf, "prod")
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: paying riders waits to be published", errConflict)
		}
		if err != nil {
			return err
		}
		// The payout before this one, and whether it is still open.
		var last *uuid.UUID
		var open bool
		err = tx.QueryRow(ctx, `SELECT id, ended_at IS NULL FROM runs WHERE tenant_id = $1 AND workflow_id = $2 AND environment = 'prod'
			ORDER BY ended_at IS NULL DESC, started_at DESC, id DESC LIMIT 1`, p.TenantID, *wf).Scan(&last, &open)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if open {
			return fmt.Errorf("%w: your riders are already being paid: approve or decline that payout first, in Approvals or in chat", errConflict)
		}
		after := "none"
		if last != nil {
			after = last.String()
		}
		batch = uuid.NewSHA1(*wf, []byte("riders-pay after "+after))
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if again != nil {
		writeJSON(w, http.StatusAccepted, map[string]any{"run_id": *again, "batch_id": batch})
		return
	}
	ref, _, err := s.Store.StartRun(r.Context(), runtime.StartRequest{TenantID: p.TenantID, WorkflowID: *wf, Version: version, Environment: "prod",
		Trigger: map[string]any{"type": "manual", "body": map[string]any{"batch_id": batch.String()}}, StartedBy: p.Actor(), TriggerID: trigger, Pays: true,
		DedupKey: "riders-pay:" + batch.String()})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if key != "" {
		// The request's key names the run, so the same request again finds
		// it. Should this not be kept, the request again is refused while
		// the payout is open: never a second payout.
		if err := s.tx(r, func(tx pgx.Tx) error {
			_, err := tx.Exec(r.Context(), `INSERT INTO trigger_receipts (tenant_id, trigger_id, dedup_key, run_id) VALUES ($1, $2, $3, $4)
				ON CONFLICT DO NOTHING`, p.TenantID, trigger, "riders-pay-key:"+key, ref.ID)
			return err
		}); err != nil {
			s.Logger.Warn("riders: keeping a payout request's key", "tenant", p.TenantID, "err", err)
		}
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"run_id": ref.ID, "batch_id": batch})
}

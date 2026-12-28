package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lookback"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/payouts"
)

// Wallets (docs/operator-console.md#wallets): how Taskiem's wallets do as a
// whole, a business's one by one, and a person's from their account. States,
// times, counts and kinds of error; never a balance, who paid or was paid,
// or an account number. Asking iswallet for a number again and reading
// missed payments back move no money.

func (s *Server) opsWalletRoutes(r chi.Router) {
	r.Get("/money/health", s.opsMoneyHealth)
	r.Get("/money/wallets", s.opsWalletTrouble)
	r.Get("/tenants/{id}/wallet", s.opsWallet)
	r.Post("/tenants/{id}/wallet/number", s.opsWalletNumber)
	r.Post("/tenants/{id}/wallet/read-back", s.opsWalletReadBack)
}

// opsWalletState is a wallet: a business's, or a person's.
type opsWalletState struct {
	// Held is whose hold stops payments out of it now: "one", its own, or
	// "everyone"; empty when none does (ops_holds.go).
	Held      string    `json:"payouts_held"`
	Mode      string    `json:"mode"`
	OpenedAt  time.Time `json:"opened_at"`
	Tier      *string   `json:"tier"`
	HasNumber bool      `json:"has_number"`
	Bank      *string   `json:"bank"` // the bank its number is at
	// Problem is iswallet's code for why it gave no number ("KYC_REQUIRED"),
	// "OTHER" when it said none; empty when nothing is wrong.
	Problem string `json:"problem"`
	BankSet bool   `json:"bank_set"` // where withdrawals go is given
	// Two is that a withdrawal above some amount takes two people.
	Two     bool             `json:"two_approvers"`
	Changed bool             `json:"change_waiting"` // a change to withdrawals waits for someone in the business
	Sweep   string           `json:"sweep"`          // off, weekly or above
	Day     *string          `json:"sweep_day"`
	Time    *string          `json:"sweep_time"`
	Read    *opsWalletRead   `json:"read_back"`
	Out     opsWaiting       `json:"withdrawals_waiting"`
	Failed  int64            `json:"withdrawals_failed"` // in 30 days
	Sent    []opsWalletSent  `json:"withdrawals"`
	Trouble []opsWalletFault `json:"trouble"`

	withdraw, sweep *uuid.UUID
	says            *string
}

// opsWalletRead is reading its payments back from iswallet.
type opsWalletRead struct {
	OKAt     *time.Time    `json:"last_ok_at"`
	Failures int           `json:"failures"`
	Fault    *opsFaultKind `json:"fault"`
	Found    int64         `json:"found"`
	MissedOn *string       `json:"missed_on"`
}

type opsWalletSent struct {
	Status     string    `json:"status"`
	At         time.Time `json:"at"`
	AmountKobo *int64    `json:"amount_kobo"`
}

// opsWalletFault is a withdrawal or sweep that failed, or stopped.
type opsWalletFault struct {
	Run     uuid.UUID     `json:"run_id"`
	Sweep   bool          `json:"sweep"`
	Status  string        `json:"status"`
	Started time.Time     `json:"started_at"`
	Fault   *opsFaultKind `json:"fault"`
}

var walletCode = regexp.MustCompile(`\b[A-Z]{3,}(_[A-Z]+)*\b`)

// walletProblem is the kind of a reason iswallet gave: its own words may
// quote what it was sent.
func walletProblem(says *string) string {
	if says == nil || *says == "" {
		return ""
	}
	for _, c := range walletCode.FindAllString(*says, -1) {
		if c != "BVN" && c != "NIN" {
			return c
		}
	}
	return "OTHER"
}

// opsWalletTx reads a wallet in its own scope; nil when there is none.
func opsWalletTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*opsWalletState, error) {
	var x opsWalletState
	err := tx.QueryRow(ctx, `SELECT mode, created_at, tier, account_number IS NOT NULL, bank_name, account_problem, payout_account_number IS NOT NULL,
		two_approvers_above_kobo > 0, sweep_mode, sweep_day, sweep_time, withdraw_workflow_id, sweep_workflow_id FROM receive_money WHERE tenant_id = $1`, id).
		Scan(&x.Mode, &x.OpenedAt, &x.Tier, &x.HasNumber, &x.Bank, &x.says, &x.BankSet, &x.Two, &x.Sweep, &x.Day, &x.Time, &x.withdraw, &x.sweep)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !x.HasNumber {
		x.Problem = walletProblem(x.says)
	}
	held, err := payouts.Check(ctx, tx, id, true)
	if err != nil {
		return nil, err
	}
	x.Held = held.Whose()
	var rb opsWalletRead
	var said string
	switch err := tx.QueryRow(ctx, `SELECT last_ok_at, failures, COALESCE(last_error, ''), found, missed_on::text FROM money_lookbacks WHERE tenant_id = $1 AND channel = $2 ORDER BY created_at DESC LIMIT 1`, id, moneylog.WalletChannel).
		Scan(&rb.OKAt, &rb.Failures, &said, &rb.Found, &rb.MissedOn); {
	case err == nil:
		rb.Fault = opsTextFault(said)
		x.Read = &rb
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, err
	}
	err = tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'pending'), min(at) FILTER (WHERE status = 'pending'),
		count(*) FILTER (WHERE status IN ('failed', 'reversed') AND at >= now() - interval '30 days')
		FROM (`+moneylog.WalletPayoutsSQL+`) p`, id, moneylog.WalletChannel).Scan(&x.Out.Count, &x.Out.Oldest, &x.Failed)
	return &x, err
}

// opsWalletOutTx adds a business's withdrawals and sweeps, one by one.
func (x *opsWalletState) opsWalletOutTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (err error) {
	for _, wf := range []*uuid.UUID{x.withdraw, x.sweep} {
		w, err := workflowWaiting(ctx, tx, wf, "", "")
		if err != nil {
			return err
		}
		x.Changed = x.Changed || w != ""
	}
	if x.Sent, err = opsRows[opsWalletSent](ctx, tx, `SELECT status, at, amount_kobo FROM (`+moneylog.WalletPayoutsSQL+`) p ORDER BY at DESC LIMIT 20`, id, moneylog.WalletChannel); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id, workflow_id = $3, status, started_at FROM runs
		WHERE tenant_id = $1 AND workflow_id IN ($2, $3) AND environment = 'prod' AND status IN ('failed', 'needs_reconciliation') AND started_at >= now() - interval '30 days'
		ORDER BY started_at DESC LIMIT 20`, id, orNil(x.withdraw), orNil(x.sweep))
	if err != nil {
		return err
	}
	x.Trouble, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (t opsWalletFault, err error) {
		return t, row.Scan(&t.Run, &t.Sweep, &t.Status, &t.Started)
	})
	x.Trouble = nonNil(x.Trouble)
	for i := range x.Trouble {
		t := &x.Trouble[i]
		if err == nil {
			t.Fault, err = opsFaultTx(ctx, tx, t.Run, t.Started, t.Status)
		}
	}
	return err
}

func orNil(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return *id
}

// opsWallet is GET /tenants/{id}/wallet: a business's.
func (s *Server) opsWallet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t, err := s.opsPlanBusiness(ctx, chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	x, err := s.opsWalletNow(ctx, t.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var bought []*opsPurchaseView
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) (err error) {
		bought, err = opsPurchasesTx(ctx, tx, t.ID, nil)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": t, "wallet": x, "purchases": bought, "at": time.Now()})
}

func (s *Server) opsWalletNow(ctx context.Context, id uuid.UUID) (x *opsWalletState, err error) {
	return x, db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{id}, func(tx pgx.Tx) (err error) {
		if x, err = opsWalletTx(ctx, tx, id); err != nil || x == nil {
			return err
		}
		return x.opsWalletOutTx(ctx, tx, id)
	})
}

// opsWalletAct checks an action on a business's wallet: its reason and
// passkey, and that it has one.
func (s *Server) opsWalletAct(w http.ResponseWriter, r *http.Request, reason *string, step *opsStepUp, op, target string) (*opsTenantRow, *receiveMoney) {
	why, ok := opsReason(w, *reason)
	if !ok || !s.checkOpsStepUp(w, r, step, op, target) {
		return nil, nil
	}
	*reason = why
	t, err := s.opsPlanBusiness(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return nil, nil
	}
	m, err := s.receiveMoneyOf(r.Context(), t.ID)
	if err != nil {
		s.fail(w, r, err)
		return nil, nil
	}
	if m == nil {
		writeErr(w, http.StatusConflict, "it has no Taskiem wallet")
		return nil, nil
	}
	return &t, m
}

// opsWalletRecord records an action on a wallet in the platform chain and
// the business's own, with what came of it: it is done by then.
func (s *Server) opsWalletRecord(r *http.Request, id uuid.UUID, op, action string, detail map[string]any) error {
	r = r.WithContext(context.WithoutCancel(r.Context()))
	actor := operatorFrom(r.Context()).Actor()
	return s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(id); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, id, actor, action, id.String(), detail); err != nil {
			return err
		}
		return ops.AuditTx(r.Context(), tx, actor, op, id.String(), detail)
	})
}

// opsWalletNumber asks iswallet again for the account number a business's
// wallet has none of. Its reference is the same, so there is never a second.
func (s *Server) opsWalletNumber(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	t, m := s.opsWalletAct(w, r, &req.Reason, req.StepUp, "ops.wallet.number", chi.URLParam(r, "id"))
	if t == nil {
		return
	}
	if m.AccountNumber != nil {
		writeErr(w, http.StatusConflict, "it has an account number already")
		return
	}
	ctx := r.Context()
	reg, err := s.Registry.For(ctx, t.ID.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, ok := connectorByID(reg, receiveConnector)
	if !ok {
		writeErr(w, http.StatusConflict, "wallets are not available on this Taskiem")
		return
	}
	asked := s.issueAccountNumber(ctx, t.ID, c, t.Name)
	x, err := s.opsWalletNow(context.WithoutCancel(ctx), t.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	came := "issued"
	switch {
	case x != nil && x.HasNumber:
	case asked != nil:
		came = "no_answer"
	default:
		came = "refused"
	}
	detail := map[string]any{"reason": req.Reason, "came": came}
	if x != nil && x.Problem != "" {
		detail["problem"] = x.Problem
	}
	if err := s.opsWalletRecord(r, t.ID, "ops.wallet.number", "wallet.number.ask", detail); err != nil {
		s.fail(w, r, err)
		return
	}
	if came == "no_answer" {
		s.Logger.Warn("ops: asking for a wallet's number", "tenant", t.ID, "err", asked)
		writeErr(w, http.StatusBadGateway, "iswallet did not answer: ask again in a few minutes")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"came": came, "problem": x.Problem})
}

// opsReadBackDays is as far back as staff may read at once.
const opsReadBackDays = 90

// opsWalletReadBack records payments into a business's wallet that iswallet
// lists and Taskiem never heard of, as far back as asked. What is recorded
// already is left as it is.
func (s *Server) opsWalletReadBack(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Days   int        `json:"days"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Days < 1 || req.Days > opsReadBackDays {
		writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("read back between 1 and %d days", opsReadBackDays))
		return
	}
	t, m := s.opsWalletAct(w, r, &req.Reason, req.StepUp, "ops.wallet.read_back", chi.URLParam(r, "id")+"/"+strconv.Itoa(req.Days))
	if t == nil {
		return
	}
	looker := s.looker()
	if looker == nil {
		writeErr(w, http.StatusConflict, "payments are not read back on this Taskiem")
		return
	}
	// Within what the console's request may take.
	ctx, cancel := context.WithTimeout(r.Context(), 100*time.Second)
	defer cancel()
	res, readErr := looker.ReadBack(ctx, lookback.Target{Tenant: t.ID, Channel: moneylog.WalletChannel, Account: m.WalletID}, time.Now().AddDate(0, 0, -req.Days))
	some := errors.Is(readErr, lookback.ErrMore)
	if readErr != nil && !some {
		s.Logger.Warn("ops: reading a wallet back", "tenant", t.ID, "err", readErr)
	}
	detail := map[string]any{"reason": req.Reason, "days": req.Days, "read": res.Read, "found": res.Found, "all": readErr == nil && res.Ran}
	if err := s.opsWalletRecord(r, t.ID, "ops.wallet.read_back", "wallet.read_back", detail); err != nil {
		s.fail(w, r, err)
		return
	}
	switch {
	case readErr != nil && !some:
		writeErr(w, http.StatusBadGateway, "iswallet did not answer for all of it, so nothing was recorded: try again, or fewer days")
		return
	case !res.Ran:
		writeErr(w, http.StatusConflict, "iswallet cannot list this wallet's payments")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"read": res.Read, "found": res.Found, "all": !some})
}

// opsPersonWalletTx is a person's own wallet from their account, for
// Finance: its state and dates, and nothing of what is in it.
func opsPersonWalletTx(ctx context.Context, tx pgx.Tx, widen func(uuid.UUID) error, person uuid.UUID) (map[string]any, error) {
	var space *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_money_space($1)`, person).Scan(&space); err != nil || space == nil {
		return nil, err
	}
	if err := widen(*space); err != nil {
		return nil, err
	}
	x, err := opsWalletTx(ctx, tx, *space)
	if err != nil || x == nil {
		return nil, err
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, *space).Scan(&status); err != nil {
		return nil, err
	}
	return map[string]any{"space": space, "status": status, "mode": x.Mode, "payouts_held": x.Held, "opened_at": x.OpenedAt, "tier": x.Tier, "has_number": x.HasNumber, "problem": x.Problem,
		"read_back": x.Read, "withdrawals_waiting": x.Out, "withdrawals_failed": x.Failed}, nil
}

// opsWalletProblem is one business whose wallet does not do what it should.
type opsWalletProblem struct {
	Business uuid.UUID `json:"business"`
	Name     string    `json:"business_name"`
	What     string    `json:"what"` // no_number, not_read, failed or waiting (02110)
	Since    time.Time `json:"since"`
}

func (s *Server) opsWalletProblems(ctx context.Context) (out []opsWalletProblem, err error) {
	return out, platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		out, err = opsRows[opsWalletProblem](ctx, tx, `SELECT tenant_id, name, what, since FROM taskiem_ops_wallet_trouble()`)
		return err
	})
}

func (s *Server) opsWalletTrouble(w http.ResponseWriter, r *http.Request) {
	list, err := s.opsWalletProblems(r.Context())
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"wallets": list, "more": len(list) >= 500})
}

// opsWalletHealth is whether money into wallets is being recorded.
type opsWalletHealth struct {
	Wallets  int64      `json:"wallets"`
	LastIn   *time.Time `json:"last_in_at"`
	Day      int64      `json:"in_day"`
	Before   int64      `json:"in_day_before"`
	ReadBack int64      `json:"read_back"` // of the last day's, those iswallet never told us of
	NotRead  int64      `json:"not_read"`  // wallets that cannot be read back
}

// opsMoneyHealth is GET /money/health: Taskiem's own connection to
// iswallet, whether money is being recorded, and how many payments from
// wallets are late, by kind.
func (s *Server) opsMoneyHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var h []opsWalletHealth
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		h, err = opsRows[opsWalletHealth](ctx, tx, `SELECT wallets, last_in, in_day, in_day_before, read_back, not_read FROM taskiem_ops_wallet_health()`)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	jobs, err := moneywatch.States(ctx, s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	type job struct {
		Stopped bool  `json:"stopped"`
		Idle    int64 `json:"idle_seconds"`
		Failing bool  `json:"failing"`
	}
	var asks, back *job // null where it does not run
	for _, j := range jobs {
		v := &job{Stopped: j.Stopped, Idle: int64(j.Idle.Seconds()), Failing: j.Error != ""}
		switch j.Name {
		case moneywatch.JobIswallet:
			asks = v
		case moneywatch.JobLookBack:
			back = v
		}
	}
	stuck, err := s.StuckPayments(ctx)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	late := map[string]int{}
	for _, x := range stuck {
		late[x.Kind]++
	}
	writeJSON(w, http.StatusOK, map[string]any{"iswallet": asks, "reading_back": back, "wallets": h[0], "late": late})
}

// --- Taskiem's own connection to iswallet ---

// walletRailEvery is how often iswallet is asked whether it answers.
const walletRailEvery = 5 * time.Minute

// runWalletRail asks iswallet, with Taskiem's own key, for something that
// costs nothing, so that a key it refuses or a day it is down raises an
// alarm (moneywatch.JobIswallet) before a business writes in.
func (s *Server) runWalletRail(ctx context.Context) {
	if s.receiveMode() == "" {
		return
	}
	s.moneyJobBegan(ctx, moneywatch.JobIswallet)
	tick := time.NewTicker(walletRailEvery)
	defer tick.Stop()
	for {
		s.moneyJobBeat(ctx, moneywatch.JobIswallet, s.AskIswallet(ctx))
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// AskIswallet is one such call: nil when iswallet answered it.
func (s *Server) AskIswallet(ctx context.Context) error {
	reg, err := s.Registry.For(ctx, ops.PlatformChain.String())
	if err != nil {
		return err
	}
	c, ok := connectorByID(reg, receiveConnector)
	if !ok {
		return errors.New("this Taskiem has no iswallet connector")
	}
	_, err = s.runAction(ctx, uuid.Nil, c, s.platformKeys(s.receiveMode()), "list_providers", "receive_money.health", map[string]any{}, "")
	if err != nil {
		return errors.New(plainConnectorError(err))
	}
	return nil
}

// platformKeys are Taskiem's own keys at iswallet, for a call that is not
// a business's and so is not kept to its wallets.
func (s *Server) platformKeys(mode string) map[string]string {
	keys, _ := s.Vault.Platform.For(receiveConnector, mode)
	creds := map[string]string{}
	for k, v := range keys {
		if k != "shared_client" {
			creds[k] = v
		}
	}
	return withMode(creds, mode)
}

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/templates"
)

// Paying bills from the wallet, on for everyone with no setup
// (docs/spec/invoices-and-money-log.md §6.7, "Pay from wallet, wallet to
// wallet"; the founder's drawing "Paying bills, on for everyone"). A
// business with a Taskiem wallet is offered Pay from wallet on its linked
// suppliers' bills before it ever set paying bills up. The first Pay from
// wallet sets it up with the usual choices (the Taskiem wallet; the owner,
// or anyone allowed to pay, approves with their PIN), or upgrades a setup
// made before wallet to wallet, keeping its account and approver, and
// then pays; the answer says it was turned on (turned_on), so the app can
// say where to change it: Money › Bills, whose "Paying bills" section
// reads and changes the settings (GET and PUT /v1/bills/pay/settings).
//
// Setting it up makes or changes the managed pay-linked-bill workflow,
// under the business's governance as any payout workflow: where publishing
// needs a second person, the first Pay from wallet asks for it and pays
// nothing (state setup_approval); the bill says who it waits for, and once
// they approve (Approvals, as any publish), Pay from wallet works for
// every bill.
//
// A business that never pays from the wallet, nor changes the settings,
// keeps its settings as they are: reading a bill changes nothing.

// billPayChange is a change to how bills are paid; nil leaves it as is.
type billPayChange struct {
	On             *bool
	Connection     *string
	FundingAccount string
	ApproverRole   *string
}

// errBillPayOff refuses paying from Taskiem while it is turned off.
var errBillPayOff = fmt.Errorf("%w: paying bills from your wallet is turned off. Turn it on in Money › Bills, or pay by transfer", errConflict)

// walletOfTx is the business's own Taskiem wallet in prod, or "".
func walletOfTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (string, error) {
	var wallet string
	err := tx.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1 AND environment = 'prod'`, tenant).Scan(&wallet)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return wallet, err
}

// billPaysOnTx says whether bills offer paying from Taskiem: set up, or
// never set up and the business has a Taskiem wallet (the first payment
// sets it up); never while turned off.
func billPaysOnTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, st billPaySettings) (bool, error) {
	if st.Off {
		return false, nil
	}
	if st.WorkflowID != nil {
		return true, nil
	}
	wallet, err := walletOfTx(ctx, tx, tenant)
	return wallet != "", err
}

// billPayAsUsed is st as the first payment will make it: never set up,
// the Taskiem wallet; set up from the wallet before wallet to wallet, the
// wallet shape. So the bill tells the way it will go (pay_now) before the
// first tap makes it so.
func (s *Server) billPayAsUsed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, st billPaySettings) (billPaySettings, error) {
	if st.Off || st.Waiting {
		return st, nil
	}
	if st.WorkflowID == nil {
		wallet, err := walletOfTx(ctx, tx, tenant)
		if err != nil || wallet == "" {
			return st, err
		}
		st.Connection, st.FundingAccount = secrets.PlatformName, wallet
		if st.ApproverRole == "" {
			st.ApproverRole = "owner"
		}
	}
	if st.Connection == secrets.PlatformName && st.Shape < billWalletShape && s.billPaysWallets(ctx, tenant) {
		st.Shape = billWalletShape
	}
	return st, nil
}

// billPayDoc is the pay-linked-bill workflow for conn and role: from the
// Taskiem wallet, with its wallet to wallet branch where the wallet can
// pay wallets (shape 2).
func (s *Server) billPayDoc(ctx context.Context, tenant uuid.UUID, conn, funding, role string) ([]byte, int, error) {
	tpl, ok := templates.Default().Get(payLinkedBillTemplate)
	if !ok {
		return nil, 0, fmt.Errorf("%w: paying bills is not available here", errConflict)
	}
	doc, err := tpl.Instantiate(map[string]any{"rail_connection": conn, "funding_account": funding, "approver_role": role}, "Pay bills from linked suppliers")
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %s", errBadRequest, err.Error())
	}
	if conn != secrets.PlatformName || !s.billPaysWallets(ctx, tenant) {
		return doc, 1, nil
	}
	var def map[string]any
	if err := json.Unmarshal(doc, &def); err != nil {
		return nil, 0, err
	}
	if err := billWalletSteps(def); err != nil {
		return nil, 0, err
	}
	raw, err := json.Marshal(def)
	if err != nil {
		return nil, 0, err
	}
	if doc, err = canonical(raw); err != nil {
		return nil, 0, err
	}
	return doc, billWalletShape, nil
}

// ensureBillPay makes paying bills ready to use, at the current shape,
// with ch applied: on first use with the usual choices, an older setup
// upgraded keeping its account and approver, a turned-down change asked
// for again. One at a time per business (a transaction lock): two first
// taps at once make one setup, the second finding the first's. It answers
// the settings after, and whether it was turned on by this call (set up
// or upgraded and in use at once). Turned off (and not turned on by ch),
// it answers errBillPayOff, unless only reading the off settings is meant
// (allowOff).
func (s *Server) ensureBillPay(r *http.Request, ch billPayChange, allowOff bool) (billPaySettings, bool, error) {
	var st billPaySettings
	var turnedOn bool
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		st, turnedOn, err = s.ensureBillPayTx(r, tx, ch, allowOff)
		return err
	})
	return st, turnedOn, err
}

func (s *Server) ensureBillPayTx(r *http.Request, tx pgx.Tx, ch billPayChange, allowOff bool) (billPaySettings, bool, error) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('bill-pay-setup:' || $1::text, 1))`, p.TenantID); err != nil {
		return billPaySettings{}, false, err
	}
	have, err := billPaySettingsTx(ctx, tx)
	if err != nil {
		return have, false, err
	}
	hasRow := have.WorkflowID != nil || have.Connection != "" || have.Off
	if !hasRow {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM bill_pay_settings`).Scan(&n); err != nil {
			return have, false, err
		}
		hasRow = n > 0
	}
	want := have
	if ch.On != nil {
		want.Off = !*ch.On
	}
	if want.Off && !allowOff {
		return have, false, errBillPayOff
	}
	if ch.ApproverRole != nil && strings.TrimSpace(*ch.ApproverRole) != "" {
		want.ApproverRole = strings.TrimSpace(*ch.ApproverRole)
	}
	if want.ApproverRole == "" {
		want.ApproverRole = "owner"
	}
	if ch.Connection != nil {
		want.Connection, want.FundingAccount = *ch.Connection, ch.FundingAccount
	}
	// With no payments account chosen, bills are paid from the business's
	// Taskiem wallet.
	if want.Connection == "" || want.Connection == secrets.PlatformName {
		wallet, err := walletOfTx(ctx, tx, p.TenantID)
		if err != nil {
			return have, false, err
		}
		if wallet == "" && !want.Off {
			return have, false, fmt.Errorf("%w: choose the payments account bills are paid from, or turn on receiving money with Taskiem", errConflict)
		}
		want.Connection, want.FundingAccount = secrets.PlatformName, wallet
	}
	choices := want.Connection != have.Connection || want.FundingAccount != have.FundingAccount || want.ApproverRole != have.ApproverRole
	upgrade := have.WorkflowID != nil && want.Connection == secrets.PlatformName && have.Shape < billWalletShape && s.billPaysWallets(ctx, p.TenantID)
	build := !want.Off && (have.WorkflowID == nil || choices || upgrade || have.rejected)
	if want.Off && have.WorkflowID != nil && choices {
		// Changed while off: the workflow follows, for when it is on.
		build = true
	}
	shape := have.Shape
	if shape == 0 {
		shape = 1
	}
	wf := have.WorkflowID
	fourEyes := false
	if build {
		doc, sh, err := s.billPayDoc(ctx, p.TenantID, want.Connection, want.FundingAccount, want.ApproverRole)
		if err != nil {
			return have, false, err
		}
		g, err := governanceTx(ctx, tx)
		if err != nil {
			return have, false, err
		}
		if fourEyes, err = publishNeedsApproval(ctx, tx, g, nil); err != nil {
			return have, false, err
		}
		made, _, err := s.managedWorkflowTx(r, tx, managedWorkflow{Name: "Pay bills from linked suppliers", Template: payLinkedBillTemplate, What: "how bills are paid", Kept: true},
			doc, have.WorkflowID, fourEyes)
		if err != nil {
			return have, false, err
		}
		wf, shape = &made, sh
	}
	if build || choices || want.Off != have.Off || !hasRow {
		if _, err := tx.Exec(ctx, `INSERT INTO bill_pay_settings (tenant_id, workflow_id, connection, funding_account, approver_role, updated_by, shape, off)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (tenant_id) DO UPDATE SET workflow_id = $2, connection = $3, funding_account = $4,
			approver_role = $5, updated_by = $6, updated_at = now(), shape = $7, off = $8`,
			p.TenantID, wf, want.Connection, want.FundingAccount, want.ApproverRole, p.Actor(), shape, want.Off); err != nil {
			return have, false, err
		}
		detail := map[string]any{"on": !want.Off, "connection": want.Connection, "approver_role": want.ApproverRole, "shape": shape, "waiting": fourEyes}
		if have.WorkflowID == nil && build {
			detail["first_use"] = true
		}
		if err := auditTx(r, tx, "bill_pay.settings", p.TenantID.String(), detail); err != nil {
			return have, false, err
		}
	}
	st, err := billPaySettingsTx(ctx, tx)
	if err != nil {
		return st, false, err
	}
	turnedOn := build && !want.Off && !st.Waiting && (have.WorkflowID == nil || upgrade && shape >= billWalletShape)
	return st, turnedOn, nil
}

// billSetupWait is a change to paying bills waiting for a second person to
// approve publishing it: who may approve (first names), since when.
type billSetupWait struct {
	Approvers []string  `json:"approvers"`
	Since     time.Time `json:"since"`
}

// billSetupWaitOf is st's wait for a second person, or nil: those who may
// publish workflows, but not who asked.
func (s *Server) billSetupWaitOf(ctx context.Context, tx pgx.Tx, st billPaySettings) (*billSetupWait, error) {
	if !st.Waiting || st.waitSince == nil {
		return nil, nil
	}
	ids, err := holdersTx(ctx, tx, PermWorkflowPublish)
	if err != nil {
		return nil, err
	}
	out := &billSetupWait{Approvers: []string{}, Since: *st.waitSince}
	for _, id := range ids {
		if st.waitBy != nil && id == *st.waitBy {
			continue
		}
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, id).Scan(&name); err == nil && firstWord(name) != "" {
			out.Approvers = append(out.Approvers, firstWord(name))
		}
	}
	slices.Sort(out.Approvers)
	return out, nil
}

// billPayAccount is an account bills can be paid from.
type billPayAccount struct {
	Connection string `json:"connection"`
	Name       string `json:"name"`
	// Wallet: the business's own Taskiem wallet (free to suppliers on
	// Taskiem).
	Wallet bool `json:"wallet"`
}

// billPaySettingsOut is GET /v1/bills/pay/settings.
type billPaySettingsOut struct {
	On           bool             `json:"on"`
	Account      *billPayAccount  `json:"account"`
	ApproverRole string           `json:"approver_role"`
	Roles        []string         `json:"roles"`
	Accounts     []billPayAccount `json:"accounts"`
	Shape        int              `json:"shape"`
	// SetUp: used or changed once (a workflow made); never set up is on
	// all the same.
	SetUp   bool           `json:"set_up"`
	Waiting *billSetupWait `json:"waiting,omitempty"`
}

// billPayAccounts are the accounts bills can be paid from: the Taskiem
// wallet first, then the payments accounts that pay to banks.
func (s *Server) billPayAccounts(ctx context.Context, tenant uuid.UUID, wallet string) []billPayAccount {
	out := []billPayAccount{}
	if wallet != "" {
		out = append(out, billPayAccount{Connection: secrets.PlatformName, Name: "Taskiem wallet", Wallet: true})
	}
	rails := s.accountRails()
	if rails == nil {
		return out
	}
	list, err := rails.Capable(ctx, tenant, "pay_bank")
	if err != nil {
		s.warn("bills: the accounts bills are paid from", "err", err)
		return out
	}
	for _, rl := range list {
		if rl.Connection == secrets.PlatformName {
			continue
		}
		name := rl.Name
		if name == "" {
			name = rl.Connector
		}
		if rl.Connection != "main" {
			name += " · " + rl.Connection
		}
		out = append(out, billPayAccount{Connection: rl.Connection, Name: name})
	}
	return out
}

// billPayRolesTx are the roles that may approve paying bills: the owner,
// the built-in roles that decide approvals, and the business's own roles.
func billPayRolesTx(ctx context.Context, tx pgx.Tx) ([]string, error) {
	out := []string{"owner"}
	for _, r := range holdingAll(access.ApprovalDecide) {
		if r != "owner" {
			out = append(out, r)
		}
	}
	rows, err := tx.Query(ctx, `SELECT name FROM roles ORDER BY name`)
	if err != nil {
		return nil, err
	}
	own, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, r := range own {
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out, nil
}

// billPaySettingsView is the settings as Money › Bills shows them.
func (s *Server) billPaySettingsView(r *http.Request, st billPaySettings) (billPaySettingsOut, error) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var out billPaySettingsOut
	var wallet string
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if wallet, err = walletOfTx(ctx, tx, p.TenantID); err != nil {
			return err
		}
		if out.On, err = billPaysOnTx(ctx, tx, p.TenantID, st); err != nil {
			return err
		}
		if out.Roles, err = billPayRolesTx(ctx, tx); err != nil {
			return err
		}
		out.Waiting, err = s.billSetupWaitOf(ctx, tx, st)
		return err
	})
	if err != nil {
		return out, err
	}
	// Turned off is off; never set up with no wallet is off too (nothing
	// to pay from), and turning it on asks for an account.
	out.ApproverRole, out.Shape, out.SetUp = st.ApproverRole, st.Shape, st.WorkflowID != nil
	if out.ApproverRole == "" {
		out.ApproverRole = "owner"
	}
	if !slices.Contains(out.Roles, out.ApproverRole) {
		out.Roles = append(out.Roles, out.ApproverRole)
	}
	out.Accounts = s.billPayAccounts(ctx, p.TenantID, wallet)
	conn := st.Connection
	if conn == "" && wallet != "" {
		conn = secrets.PlatformName
	}
	for i := range out.Accounts {
		if out.Accounts[i].Connection == conn {
			out.Account = &out.Accounts[i]
		}
	}
	if out.Account == nil && conn != "" {
		a := billPayAccount{Connection: conn, Name: conn, Wallet: conn == secrets.PlatformName}
		if a.Wallet {
			a.Name = "Taskiem wallet"
		}
		out.Account = &a
	}
	if out.Shape == 0 {
		out.Shape = billWalletShape
		if !s.billPaysWallets(ctx, p.TenantID) {
			out.Shape = 1
		}
	}
	return out, nil
}

// getBillPaySettings is GET /v1/bills/pay/settings: whether paying bills
// from Taskiem is on, the account bills are paid from, who approves, the
// choices for each, and a change waiting for a second person.
func (s *Server) getBillPaySettings(w http.ResponseWriter, r *http.Request) {
	var st billPaySettings
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		st, err = billPaySettingsTx(r.Context(), tx)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := s.billPaySettingsView(r, st)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type billPaySettingsIn struct {
	On *bool `json:"on"`
	// Account is the connection bills are paid from ("taskiem": the
	// Taskiem wallet).
	Account        *string `json:"account"`
	FundingAccount string  `json:"funding_account"`
	ApproverRole   *string `json:"approver_role"`
}

// putBillPaySettings is PUT /v1/bills/pay/settings {on?, account?,
// approver_role?}: one who may pay money (the owner holds it) turns paying
// bills from Taskiem on or off, or changes the account or who approves.
// Turned on (or changed), the workflow is made ready as the first payment
// would; turned off, bills offer transfer only.
func (s *Server) putBillPaySettings(w http.ResponseWriter, r *http.Request) {
	var in billPaySettingsIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if !p.Can(PermMoneyPay) {
		s.fail(w, r, fmt.Errorf("%w: only someone who may pay money changes how bills are paid", errForbidden))
		return
	}
	if in.ApproverRole != nil {
		role := strings.TrimSpace(*in.ApproverRole)
		var known bool
		if err := s.tx(r, func(tx pgx.Tx) error {
			roles, err := billPayRolesTx(r.Context(), tx)
			known = slices.Contains(roles, role)
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if !known {
			s.fail(w, r, fmt.Errorf("%w: no role is called %q", errBadRequest, role))
			return
		}
	}
	st, _, err := s.ensureBillPay(r, billPayChange{On: in.On, Connection: in.Account, FundingAccount: in.FundingAccount, ApproverRole: in.ApproverRole}, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := s.billPaySettingsView(r, st)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

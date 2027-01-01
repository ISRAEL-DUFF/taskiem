package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What Payrolla's employee events do in Taskiem (P4b-2), heard on the
// connection's own subscription:
//
//   - employee.created, .updated and .terminated: screens read Payrolla
//     when they open, so nothing is kept to refresh; a name that changed
//     (changed_fields) is the name kept with a linked staff member.
//   - employee.bank_change_requested: the linked approvers other than
//     whoever asked are told it is waiting, with the bank's name for the
//     new account and its last four digits (read from Payrolla, not the
//     event, which carries no account), and Approve on Telegram and
//     WhatsApp for those who may approve. The employee's earlier changes
//     it replaced (no longer waiting in Payrolla) are decided REPLACED
//     (payroll_bank_cards_live.go).
//   - employee.bank_change_approved and _rejected: whoever asked in
//     Taskiem is told, and a linked employee gets a line in their own
//     chat (Payrolla texts and emails them itself). The decision is kept
//     once, with approval.recorded about a bank change (who and where),
//     and the change's messages on Telegram and Slack are changed in
//     place (payroll_bank_cards_live.go).

// HeardAll is each of fns told every event, in order.
func HeardAll(fns ...func(context.Context, ingest.HeardEvent)) func(context.Context, ingest.HeardEvent) {
	return func(ctx context.Context, e ingest.HeardEvent) {
		for _, fn := range fns {
			if fn != nil {
				fn(ctx, e)
			}
		}
	}
}

// PayrollaTeamHeard reacts to Payrolla's employee events. It reads
// Payrolla on the connection the event came on (reg, vault and guard as a
// connector's call uses them), after the delivery is answered: Heard is
// told on the webhook's request, which Payrolla waits on.
func PayrollaTeamHeard(pool *pgxpool.Pool, vault *secrets.Vault, reg *connector.Registry, guard *egress.Guard, log *slog.Logger) *TeamHeard {
	return &TeamHeard{pool: pool, vault: vault, reg: reg, guard: guard, log: log, slots: make(chan struct{}, teamHeardAtOnce)}
}

// teamHeardAtOnce is how many employee events read Payrolla at once;
// teamHeardFor is how long one may take, waiting for its turn included.
const (
	teamHeardAtOnce = 4
	teamHeardFor    = 2 * time.Minute
)

// TeamHeard is PayrollaTeamHeard's reaction: Heard is ingest's Heard;
// Wait waits for the reactions reading Payrolla to finish.
type TeamHeard struct {
	pool  *pgxpool.Pool
	vault *secrets.Vault
	reg   *connector.Registry
	guard *egress.Guard
	log   *slog.Logger
	slots chan struct{}
	wg    sync.WaitGroup
}

// Wait waits until every reaction started so far is done.
func (h *TeamHeard) Wait() { h.wg.Wait() }

// later runs fn off the delivery's request: past its end (the reaction is
// idempotent, its alert told once a change), within teamHeardFor, at most
// teamHeardAtOnce at once.
func (h *TeamHeard) later(ctx context.Context, what string, fn func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), teamHeardFor)
	h.wg.Go(func() {
		defer cancel()
		select {
		case h.slots <- struct{}{}:
			defer func() { <-h.slots }()
		case <-ctx.Done():
			h.log.Warn("payrolla: an employee event waited too long", "type", what)
			return
		}
		if err := fn(ctx); err != nil {
			h.log.Warn("payrolla: an employee event", "type", what, "err", err)
		}
	})
}

// Heard reacts to one event; what needs Payrolla is done later.
func (h *TeamHeard) Heard(ctx context.Context, e ingest.HeardEvent) {
	if e.Connector != payrollaID {
		return
	}
	if ap, ok := payrolla.ReadBankChangeApproval(e.Body); ok {
		// Who decided a held change, and where: kept once; its messages
		// changed in place by the outbox.
		if err := h.approvalHeard(ctx, e, ap); err != nil {
			h.log.Warn("payrolla: a bank change's approval", "err", err)
		}
		return
	}
	ev, ok := payrolla.ReadEmployeeEvent(e.Body)
	if !ok {
		return
	}
	var err error
	switch ev.Type {
	case "employee.updated":
		if slices.Contains(ev.ChangedFields, "first_name") || slices.Contains(ev.ChangedFields, "last_name") {
			err = db.InTenantTx(ctx, h.pool, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE staff_profiles SET payrolla_name = $3 WHERE tenant_id = $1 AND payrolla_employee_id = $2`,
					e.Tenant, ev.Employee.ID, clipRunes(ev.Employee.Name(), payrollaNameMax))
				return err
			})
		}
	case "employee.bank_change_requested":
		h.later(ctx, ev.Type, func(ctx context.Context) error { return h.requested(ctx, e, ev) })
	case "employee.bank_change_approved", "employee.bank_change_rejected":
		err = h.decided(ctx, e, ev)
	}
	if err != nil {
		h.log.Warn("payrolla: an employee event", "type", ev.Type, "err", err)
	}
}

// client reads Payrolla on the event's connection, as Taskiem.
func (h *TeamHeard) client(ctx context.Context, e ingest.HeardEvent) (*payrolla.Client, error) {
	lookup, err := h.reg.For(ctx, e.Tenant.String())
	if err != nil {
		return nil, err
	}
	c, ok := connectorByID(lookup, payrollaID)
	if !ok {
		return nil, errors.New("payrolla: not available")
	}
	use := secrets.WithUse(ctx, secrets.Use{Kind: secrets.KindConnection, Purpose: "payrolla.employee_event"})
	creds, err := h.vault.Credentials(use, e.Tenant, e.Environment, payrollaID, e.Connection)
	if err != nil {
		return nil, err
	}
	hc := h.guard.Client(egress.Policy{Tenant: e.Tenant.String(), Hosts: c.Manifest.HostsFor(creds), Purpose: "connector:" + payrollaID}, 20*time.Second)
	tenant, env, name := e.Tenant, e.Environment, e.Connection
	return payrolla.NewClient(c, creds, hc, func(ctx context.Context, fn connector.RotateFunc) (map[string]string, error) {
		return h.vault.RotateCredentials(use, tenant, env, payrollaID, name, fn)
	}), nil
}

// linkedStaffTx is the active staff member linked to an employee, or Nil.
func linkedStaffTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, employee string) (uuid.UUID, error) {
	var u uuid.UUID
	err := tx.QueryRow(ctx, `SELECT sp.user_id FROM staff_profiles sp JOIN memberships m ON m.tenant_id = sp.tenant_id AND m.user_id = sp.user_id
		WHERE sp.tenant_id = $1 AND sp.payrolla_employee_id = $2 LIMIT 1`, tenant, employee).Scan(&u)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return u, err
}

func (h *TeamHeard) requested(ctx context.Context, e ingest.HeardEvent, ev payrolla.EmployeeEvent) error {
	cl, err := h.client(ctx, e)
	if err != nil {
		return err
	}
	changes, err := cl.BankChanges(ctx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(changes, func(c payrolla.BankChange) bool { return c.ID == ev.ChangeID })
	if i < 0 {
		return nil // decided already
	}
	c := changes[i]
	// Payrolla has it waiting, so the employee's earlier ones that are not
	// were replaced by it (Payrolla sends no event for that): their
	// messages say so.
	keep := make([]string, 0, len(changes))
	for _, x := range changes {
		keep = append(keep, x.ID)
	}
	if err := db.InTenantTx(ctx, h.pool, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
		_, err := payrollBankReplacedTx(ctx, tx, e.Tenant, c.EmployeeID, keep, ev.Employee.Name())
		return err
	}); err != nil {
		return err
	}
	approvers, err := cl.Approvers(ctx)
	if err != nil {
		return err
	}
	return db.InTenantTx(ctx, h.pool, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
		asked := map[string]payrollStaffRef{}
		if err := askedByTx(ctx, tx, e.Tenant, []string{bankChangeTarget(c.ID)}, asked); err != nil {
			return err
		}
		asker, inTaskiem := asked[c.ID]
		employee, err := linkedStaffTx(ctx, tx, e.Tenant, c.EmployeeID)
		if err != nil {
			return err
		}
		var to []uuid.UUID
		linked := false
		for _, a := range approvers {
			u := a.LinkedUser()
			if u == uuid.Nil || !a.CanApprove {
				continue
			}
			linked = true
			if u != asker.UserID && u != employee {
				to = append(to, u)
			}
		}
		by := "Asked in Payrolla."
		switch {
		case ev.RequestedVia == "employee":
			by = "Asked by " + firstName(ev.Employee.Name()) + " themselves."
		case inTaskiem:
			by = "Asked by " + firstName(asker.Name) + " in Taskiem."
		case ev.RequestedVia == "connect":
			by = "Asked in Taskiem."
		}
		body := fmt.Sprintf("%s's salary account change is waiting: %s, %s ••%s. %s", ev.Employee.Name(), c.AccountName, bankName(c.BankCode), c.Last4, by)
		if !linked {
			// Nobody can approve it in Taskiem yet: those who may are told to
			// link themselves first.
			holders, err := holdersTx(ctx, tx, PermPayrollApprove)
			if err != nil {
				return err
			}
			holders = slices.DeleteFunc(holders, func(u uuid.UUID) bool { return u == employee })
			_, _, err = alerts.TellPeople(ctx, tx, e.Tenant, holders, alerts.Alert{Kind: "payroll_bank_change_no_link", Dedup: c.ID, Title: "Account change waiting",
				Body: body + " Nobody here has linked their Payrolla account, so it can't be approved in Taskiem yet. Link yours under Payroll settings, or approve it in Payrolla.", Link: "/payroll/settings"})
			return err
		}
		// The detail names whose (for Approve's words) and Payrolla's id of
		// them (to find what a newer change replaces): never an account.
		_, _, err = alerts.TellPeople(ctx, tx, e.Tenant, to, alerts.Alert{Kind: "payroll_bank_change", Dedup: c.ID, Title: "Account change waiting",
			Body: body, Link: "/payroll/account-changes", Detail: map[string]any{"employee": ev.Employee.Name(), "employee_id": c.EmployeeID}})
		return err
	})
}

func firstName(n string) string {
	if f := strings.Fields(n); len(f) > 0 {
		return f[0]
	}
	return n
}

// approvalHeard keeps approval.recorded about a bank change: approved or
// rejected, by whom and where.
func (h *TeamHeard) approvalHeard(ctx context.Context, e ingest.HeardEvent, ap payrolla.BankChangeApproval) error {
	m := bankMove{Change: ap.ChangeID, By: ap.By}
	switch ap.Action {
	case "approved":
		m.Status = bankApproved
	case "rejected":
		m.Status = bankRejected
	default:
		return nil
	}
	if ap.Via == "payrolla" {
		m.Via = "Payrolla"
	} else {
		m.Via = ap.AppName
	}
	return db.InTenantTx(ctx, h.pool, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
		_, err := payrollBankDecidedTx(ctx, tx, e.Tenant, m)
		return err
	})
}

func (h *TeamHeard) decided(ctx context.Context, e ingest.HeardEvent, ev payrolla.EmployeeEvent) error {
	approved := ev.Type == "employee.bank_change_approved"
	return db.InTenantTx(ctx, h.pool, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
		st := bankApproved
		if !approved {
			st = bankRejected
		}
		if _, err := payrollBankDecidedTx(ctx, tx, e.Tenant, bankMove{Change: ev.ChangeID, Status: st, Employee: ev.Employee.Name()}); err != nil {
			return err
		}
		asked := map[string]payrollStaffRef{}
		if err := askedByTx(ctx, tx, e.Tenant, []string{bankChangeTarget(ev.ChangeID)}, asked); err != nil {
			return err
		}
		employee, err := linkedStaffTx(ctx, tx, e.Tenant, ev.Employee.ID)
		if err != nil {
			return err
		}
		name := ev.Employee.Name()
		decision, title := "approved", "Account change approved"
		if !approved {
			decision, title = "rejected", "Account change rejected"
		}
		// Why, when it was rejected in Taskiem: Payrolla's event has no note.
		why := ""
		if !approved {
			if err := tx.QueryRow(ctx, `SELECT note FROM payroll_run_changes WHERE tenant_id = $1 AND kind = 'bank_change' AND subject_id = $2 AND status = $3`,
				e.Tenant, ev.ChangeID, bankRejected).Scan(&why); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			why = strings.TrimRight(whatsapp.SafeText(why), ". ")
		}
		if a, ok := asked[ev.ChangeID]; ok && a.UserID != employee {
			body := fmt.Sprintf("The change to %s's salary account was approved. Payrolla pays them into the new account from now on.", name)
			if !approved {
				body = fmt.Sprintf("The change to %s's salary account was rejected. They're still paid into their current account.", name)
				if why != "" {
					body += " Why: " + why + "."
				}
			}
			if _, _, err := alerts.TellPeople(ctx, tx, e.Tenant, []uuid.UUID{a.UserID}, alerts.Alert{Kind: "payroll_bank_change_" + decision, Dedup: ev.ChangeID,
				Title: title, Body: body, Link: "/payroll/team"}); err != nil {
				return err
			}
		}
		if employee == uuid.Nil {
			return nil
		}
		body := "Your new salary account was approved. You're paid into it from now on."
		if !approved {
			body = "Your salary account change was not approved. You're still paid into your current account. Ask your employer why."
			if why != "" {
				body = "Your salary account change was not approved. You're still paid into your current account. Why: " + why + "."
			}
		}
		_, _, err = alerts.TellPeople(ctx, tx, e.Tenant, []uuid.UUID{employee}, alerts.Alert{Kind: "payroll_my_bank_change_" + decision, Dedup: ev.ChangeID,
			Title: title, Body: body, Link: "/payroll/me"})
		return err
	})
}

// askEndLeaverTx asks the owners whether a staff member who just left the
// business, and was linked to a Payrolla employee, should leave Payrolla
// too: Taskiem never ends someone's employment by itself.
func askEndLeaverTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, name string) error {
	var emp *string
	err := tx.QueryRow(ctx, `SELECT payrolla_employee_id FROM staff_profiles WHERE tenant_id = $1 AND user_id = $2`, tenant, user).Scan(&emp)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && emp == nil {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = alerts.TellOwners(ctx, tx, tenant, alerts.Alert{Kind: "payrolla_leaver", Dedup: user.String() + ":" + *emp, Title: "Still in Payrolla",
		Body: name + " left the business in Taskiem. End their employment in Payrolla too?", Link: "/payroll/team?employee=" + *emp})
	return err
}

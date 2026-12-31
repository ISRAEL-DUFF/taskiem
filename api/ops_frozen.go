package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Freezing a bank account (docs/operator-console.md#freeze-a-bank-account):
// one a thief had money sent to, or a taken-over account pays out to. One
// of the staff freezes it at once, and Taskiem pays nothing to it for
// anyone; unfreezing is for two. No account number is kept or shown.

func (s *Server) opsFrozenRoutes(r chi.Router) {
	r.Get("/money/frozen", s.opsFrozenList)
	r.Post("/money/frozen", s.opsFreeze)
}

type opsFrozen struct {
	ID       uuid.UUID  `json:"id"`
	Last4    string     `json:"last4"`
	Bank     string     `json:"bank"`
	Tenant   *uuid.UUID `json:"tenant"` // the business it was frozen from
	Name     *string    `json:"name"`
	Person   *uuid.UUID `json:"person"` // or the person
	Reason   string     `json:"reason"`
	FrozenBy string     `json:"frozen_by"`
	FrozenAt time.Time  `json:"frozen_at"`
	LiftedBy *string    `json:"lifted_by"`
	Why      *string    `json:"lifted_why"`
	LiftedAt *time.Time `json:"lifted_at"`
	// Asked is that unfreezing it waits for a second person in Requests.
	Asked bool `json:"asked"`
}

func (f opsFrozen) title() string {
	return strings.TrimSpace(f.Bank + " account ending " + f.Last4)
}

func opsFrozenTx(ctx context.Context, tx pgx.Tx, past bool) ([]opsFrozen, error) {
	return opsRows[opsFrozen](ctx, tx, `SELECT id, last4, bank, tenant_id, name, person, reason, frozen_by, frozen_at, lifted_by, lifted_why, lifted_at, false FROM taskiem_ops_frozen_accounts($1)`, past)
}

// opsFrozenList is GET /money/frozen: those that are, and the last that were.
func (s *Server) opsFrozenList(w http.ResponseWriter, r *http.Request) {
	var now, past []opsFrozen
	err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		if now, err = opsFrozenTx(r.Context(), tx, false); err != nil {
			return err
		}
		past, err = opsFrozenTx(r.Context(), tx, true)
		return err
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, q := range asked {
		for i := range now {
			if q.Kind == "account.unfreeze" && q.Target == now[i].ID.String() {
				now[i].Asked = true
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"frozen": now, "past": past, "ready": s.PayAccounts.Ready()})
}

var tenDigits = regexp.MustCompile(`^[0-9]{10}$`)

// opsFreeze freezes an account, at once: the one with this number, or the
// one a person's or a business's money goes to, which staff do not see.
func (s *Server) opsFreeze(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number string     `json:"account_number"`
		Bank   string     `json:"bank"`
		Person string     `json:"person"`
		Tenant string     `json:"tenant"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.PayAccounts.Ready() {
		writeErr(w, http.StatusConflict, "accounts cannot be frozen on this Taskiem: its message hash key is not set")
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok {
		return
	}
	number, bank := strings.Join(strings.Fields(req.Number), ""), strings.TrimSpace(req.Bank)
	f := opsFrozen{}
	var target string
	switch {
	case req.Person != "" && req.Tenant == "" && number == "":
		id, err := uuid.Parse(req.Person)
		if err != nil {
			s.opsDataFail(w, r, errOpsNotFound)
			return
		}
		f.Person, target = &id, "person/"+id.String()
	case req.Tenant != "" && req.Person == "" && number == "":
		id, err := uuid.Parse(req.Tenant)
		if err != nil {
			s.opsPlanFail(w, r, errNotFoundTenant)
			return
		}
		if t, err := s.opsTenantRow(r.Context(), id); err != nil || t.Kind == "personal" {
			if err == nil {
				err = errNotFoundTenant
			}
			s.opsPlanFail(w, r, err)
			return
		}
		f.Tenant, target = &id, "business/"+id.String()
	case number != "" && req.Person == "" && req.Tenant == "":
		if !tenDigits.MatchString(number) {
			writeErr(w, http.StatusUnprocessableEntity, "an account number has 10 digits")
			return
		}
		if len(bank) > 100 {
			writeErr(w, http.StatusUnprocessableEntity, "the bank's name is too long")
			return
		}
		target = "number/" + number[6:]
	default:
		writeErr(w, http.StatusUnprocessableEntity, "say which account: its number, or whose")
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.payouts.freeze", target) {
		return
	}
	if number == "" {
		var err error
		if number, bank, err = s.paidOutTo(r.Context(), f.Person, f.Tenant); err != nil {
			s.opsDataFail(w, r, err)
			return
		}
		if !tenDigits.MatchString(number) {
			writeErr(w, http.StatusConflict, "no bank account is saved there")
			return
		}
	}
	f.Last4, f.Bank = number[6:], bank
	actor := operatorFrom(r.Context()).Actor()
	err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_account_freeze($1, $2, $3, $4, $5, $6, $7)`,
			s.PayAccounts.Digest(number), f.Last4, f.Bank, f.Tenant, f.Person, reason, actor).Scan(&f.ID); err != nil {
			return err
		}
		return f.audits(r, tx, widen, actor, "payouts.freeze", map[string]any{"reason": reason})
	})
	if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23505" {
		writeErr(w, http.StatusConflict, "this account is frozen already")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	s.background(r.Context(), "a frozen bank account", func(ctx context.Context) { s.tellFrozen(ctx, f, true) })
	writeJSON(w, http.StatusCreated, map[string]any{"id": f.ID, "last4": f.Last4, "bank": f.Bank})
}

// audits writes what was done in the platform's log and, when it was
// frozen from a business's page, in the business's own.
func (f opsFrozen) audits(r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, actor, action string, detail map[string]any) error {
	detail["account"] = f.title()
	target := f.ID.String()
	switch {
	case f.Tenant != nil:
		if err := widen(*f.Tenant); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, *f.Tenant, actor, action, target, detail); err != nil {
			return err
		}
		detail["tenant"] = f.Tenant
	case f.Person != nil:
		detail["person"] = f.Person
	}
	return ops.AuditTx(r.Context(), tx, actor, "ops."+action, target, detail)
}

// paidOutTo is the bank account a person's or a business's money goes to,
// "" without one.
func (s *Server) paidOutTo(ctx context.Context, person, tenant *uuid.UUID) (number, bank string, err error) {
	if person != nil {
		err = db.InPersonTx(ctx, s.Store.Pool, *person, func(tx pgx.Tx) error {
			a, err := s.payoutAccountTx(ctx, tx, *person)
			if a != nil {
				number, bank = a.AccountNumber, a.Bank
			}
			return err
		})
		return number, bank, err
	}
	return s.businessPaidTo(ctx, *tenant)
}

// opsUnfreeze lets payments go to a frozen account again, with a second
// person's yes.
var opsUnfreeze = opsRequestKind{title: "Unfreeze a bank account", ask: ops.PayoutsHold, approve: ops.PayoutsHold,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		var f *opsFrozen
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			f, err = opsFrozenOne(r.Context(), tx, target)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		detail := map[string]any{"frozen_for": f.Reason, "frozen_by": f.FrozenBy, "frozen_at": f.FrozenAt}
		if f.Tenant != nil {
			detail["tenant"] = f.Tenant
		}
		return f.ID.String(), f.title(), detail, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		f, err := opsFrozenOne(r.Context(), tx, q.Target)
		if err != nil {
			return nil, err
		}
		actor := operatorFrom(r.Context()).Actor()
		var stood bool
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_account_unfreeze($1, $2, $3)`, f.ID, q.Reason, actor).Scan(&stood); err != nil {
			return nil, err
		}
		if !stood {
			return nil, errThawed
		}
		if err := f.audits(r, tx, widen, actor, "payouts.unfreeze", map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID}); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.background(r.Context(), "a frozen bank account", func(ctx context.Context) { s.tellFrozen(ctx, *f, false) })
		}, nil
	}}

var errThawed = fmt.Errorf("%w: it is not frozen any more", errConflict)

func opsFrozenOne(ctx context.Context, tx pgx.Tx, id string) (*opsFrozen, error) {
	list, err := opsFrozenTx(ctx, tx, false)
	if err != nil {
		return nil, err
	}
	for _, f := range list {
		if f.ID.String() == id {
			return &f, nil
		}
	}
	return nil, errThawed
}

// businessPaidTo is where a business's withdrawals go, else the account of
// its own its invoices are paid into.
func (s *Server) businessPaidTo(ctx context.Context, tenant uuid.UUID) (number, bank string, err error) {
	err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT COALESCE(payout_account_number, ''), COALESCE(payout_bank_name, '') FROM receive_money WHERE tenant_id = $1`, tenant).Scan(&number, &bank)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) || number != "" {
			return err
		}
		b, err := bankAccountTx(ctx, tx, tenant)
		if b != nil {
			number, bank = b.AccountNumber, b.BankName
		}
		return err
	})
	return number, bank, err
}

// tellFrozen tells those whose page an account was frozen from: a
// business's owners, or the person. For one frozen by its number nobody is
// known to tell.
func (s *Server) tellFrozen(ctx context.Context, f opsFrozen, on bool) {
	key := "ops.account.unfrozen"
	if on {
		key = "ops.account.frozen"
	}
	group := "frozen:" + f.ID.String()
	words := func(l lang.Tag) (string, string) {
		return tr(l, key+".title"), tr(l, key+".body", "last4", f.Last4)
	}
	switch {
	case f.Tenant != nil:
		s.tellPeopleSent(ctx, *f.Tenant, func(tx pgx.Tx) ([]uuid.UUID, error) { return ownersTx(ctx, tx) }, group, "/money", words, nil, nil)
	case f.Person != nil:
		title, body := words(lang.EN)
		s.tellYou(ctx, *f.Person, title, body, "/wallet", group)
		s.sendOwnChats(ctx, *f.Person, linkPhoneMessage(uuid.Nil, "", whatsapp.SafeText(title), whatsapp.SafeText(body), nil))
	}
}

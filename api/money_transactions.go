package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/pii"
)

// The Transactions page (docs/spec/transactions-page.md): the money log
// one movement to a row, filtered, searched and summed up, and each
// movement on its own page. invoice.read, as the rest of the money log.

// movementFilter reads the Transactions page's filters: direction (in,
// out), channel, from and to (Lagos days, to inclusive), matched (yes,
// no), status (settled, pending, failed, reversed) and q (words or an
// amount).
func movementFilter(r *http.Request) (moneyreport.Filter, error) {
	q := r.URL.Query()
	f := moneyreport.Filter{Direction: q.Get("direction"), Channel: strings.TrimSpace(q.Get("channel")), Matched: q.Get("matched"), Search: q.Get("q"), Status: q.Get("status"),
		Reason: q.Get("reason"), Sales: q.Get("sales"), Payees: payeesFor(principalFrom(r.Context()))}
	if v := q.Get("from"); v != "" {
		t, err := moneyreport.ParseDay(v)
		if err != nil {
			return f, fmt.Errorf("%w: from is a date like 2026-10-01", errBadRequest)
		}
		f.From = &t
	}
	if v := q.Get("to"); v != "" {
		t, err := moneyreport.ParseDay(v)
		if err != nil {
			return f, fmt.Errorf("%w: to is a date like 2026-10-31", errBadRequest)
		}
		t = t.AddDate(0, 0, 1)
		f.To = &t
	}
	if f.From != nil && f.To != nil && !f.To.After(*f.From) {
		return f, fmt.Errorf("%w: to is on or after from", errBadRequest)
	}
	return f, nil
}

// payeesFor is what p may see of who the business's payouts paid: what
// each was for as the log has it; the names, who may pay people; an
// owner's own payments, owners (as GET /v1/payments).
func payeesFor(p *Principal) moneyreport.Payees {
	return moneyreport.Payees{On: true, Names: p.Can(PermMoneyPay), Personal: isOwnerOf(p)}
}

// badFilter words a filter the list refused as a 400.
func badFilter(err error) error {
	if errors.Is(err, moneyreport.ErrBadFilter) {
		return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), moneyreport.ErrBadFilter.Error()+": "))
	}
	return err
}

// listMovements serves GET /v1/money/entries?movements=true: the money
// log one movement to a row (its latest status, as the Money page and
// the log export count it), newest first by when it happened, filtered
// and searched, limit at a time (50 unless asked, 200 at most), the next
// page from ?cursor= (the next the last page gave). The first page
// carries the totals for the whole filter and the channels the log has.
func (s *Server) listMovements(w http.ResponseWriter, r *http.Request) {
	f, err := movementFilter(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var after *moneyreport.Cursor
	if c := r.URL.Query().Get("cursor"); c != "" {
		x, err := moneyreport.ParseCursor(c)
		if err != nil {
			s.fail(w, r, badFilter(err))
			return
		}
		after = &x
	}
	tenant := principalFrom(r.Context()).TenantID
	out := map[string]any{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if f.Payers, err = s.paidBy(r, tx, f); err != nil {
			return err
		}
		list, next, err := moneyreport.Movements(r.Context(), tx, tenant, f, after, limit)
		if err != nil {
			return err
		}
		if err := s.ownMoney(r.Context(), tenant, list); err != nil {
			return err
		}
		out["entries"] = list
		if next != nil {
			out["next"] = next.String()
		}
		if after != nil {
			return nil
		}
		if out["totals"], err = moneyreport.SumMovements(r.Context(), tx, tenant, f); err != nil {
			return err
		}
		out["channels"], err = moneyreport.MovementChannels(r.Context(), tx, tenant)
		return err
	}); err != nil {
		s.fail(w, r, badFilter(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ownMoney takes out of a person's own movements (You) what is a
// business's: nothing there waits to be matched to an invoice, and none of
// it is "not counted yet" (docs/spec/personal-money.md §7).
func (s *Server) ownMoney(ctx context.Context, tenant uuid.UUID, list []moneyreport.Movement) error {
	you, err := s.inMoneySpace(ctx, tenant)
	if err != nil || !you {
		return err
	}
	for i := range list {
		list[i].ToMatch, list[i].LeftKobo = false, nil
	}
	return nil
}

// maxPayersRead is how many payments a search by the payer's name reads,
// the newest first.
const maxPayersRead = 3000

// paidBy is the money in, in the filter's days, of a payer whose name has
// the words searched for: names are kept sealed, so they are read here.
// Only for those who may see who paid (pii.reveal): for others a search
// would tell them.
func (s *Server) paidBy(r *http.Request, tx pgx.Tx, f moneyreport.Filter) ([]uuid.UUID, error) {
	p := principalFrom(r.Context())
	q := strings.ToLower(strings.Join(strings.Fields(f.Search), " "))
	if len([]rune(q)) < 2 || !strings.ContainsFunc(q, unicode.IsLetter) || s.Store.PII == nil || !p.Can(PermPIIReveal) || f.Direction == "out" {
		return nil, nil
	}
	rows, err := tx.Query(r.Context(), `SELECT COALESCE(e.corrects, e.id), e.payer FROM money_entries e
		WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.payer IS NOT NULL
		  AND ($2::timestamptz IS NULL OR COALESCE(e.occurred_at, e.recorded_at) >= $2) AND ($3::timestamptz IS NULL OR COALESCE(e.occurred_at, e.recorded_at) < $3)
		ORDER BY e.recorded_at DESC LIMIT $4`, p.TenantID, f.From, f.To, maxPayersRead)
	if err != nil {
		return nil, err
	}
	type paid struct {
		id    uuid.UUID
		payer map[string]any
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (x paid, err error) {
		err = row.Scan(&x.id, &x.payer)
		return x, err
	})
	if err != nil {
		return nil, err
	}
	var out []uuid.UUID
	for _, x := range list {
		v, err := s.Store.PII.OpenTx(r.Context(), tx, p.TenantID, x.payer)
		if errors.Is(err, pii.ErrErased) {
			continue
		}
		if err != nil {
			return nil, err
		}
		m, _ := v.(map[string]any)
		name, _ := m["name"].(string)
		if strings.Contains(strings.ToLower(strings.Join(strings.Fields(name), " ")), q) {
			out = append(out, x.id)
		}
	}
	return out, nil
}

// getMoneyEntry serves GET /v1/money/entries/{id}: one movement of the
// log on its own (any of its entries finds it), with every status it had,
// what it counts towards, and who paid as the rail said, masked unless
// someone with pii.reveal asks with ?reveal=true, which is audited.
func (s *Server) getMoneyEntry(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	tenant := principalFrom(r.Context()).TenantID
	var d moneyreport.Detail
	var payer, account string
	var explained []matching.Explanation
	var removable, asked, canLabel bool
	var purchase *purchasePaid
	if err := s.tx(r, func(tx pgx.Tx) error {
		var found bool
		if d, found, err = moneyreport.MovementOf(r.Context(), tx, tenant, id, payeesFor(principalFrom(r.Context()))); err != nil {
			return err
		}
		if !found {
			return pgx.ErrNoRows
		}
		one := []moneyreport.Movement{d.Movement}
		if err = s.ownMoney(r.Context(), tenant, one); err != nil {
			return err
		}
		d.Movement = one[0]
		if removable, err = moneylog.Removable(r.Context(), tx, tenant, d.MovementID); err != nil {
			return err
		}
		if !removable {
			// A payment of a supplier's order is taken out with the order's.
			if purchase, err = supplierPaymentOf(r.Context(), tx, tenant, d.MovementID); err != nil {
				return err
			}
			removable = purchase != nil
		}
		if canLabel, err = moneylog.CanLabel(r.Context(), tx, tenant, d.MovementID); err != nil {
			return err
		}
		if asked, err = moneylog.Asked(r.Context(), tx, tenant, d.MovementID); err != nil {
			return err
		}
		// What it was, when someone said it was not for an invoice.
		if explained, err = matching.ExplanationsOf(r.Context(), tx, tenant, d.MovementID); err != nil {
			return err
		}
		if d.Payer == nil || s.Store.PII == nil {
			return nil
		}
		v, err := s.Store.PII.OpenTx(r.Context(), tx, tenant, d.Payer)
		if errors.Is(err, pii.ErrErased) {
			return nil
		}
		if err != nil {
			return err
		}
		if m, ok := v.(map[string]any); ok {
			payer, _ = m["name"].(string)
			account, _ = m["account"].(string)
		}
		if !reveal || payer == "" && account == "" {
			return nil
		}
		return auditTx(r, tx, "pii.reveal", "money_entry", map[string]any{"entry": d.MovementID})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !reveal {
		payer, account = maskName(payer), maskAccount(account)
	}
	out := map[string]any{"entry": d, "explanations": explained, "revealed": reveal, "removable": removable, "ask_again": asked, "can_label": canLabel}
	if purchase != nil {
		out["purchase"] = purchase
	}
	if payer != "" {
		out["payer"] = payer
	}
	if account != "" {
		out["payer_account"] = account
	}
	writeJSON(w, http.StatusOK, out)
}

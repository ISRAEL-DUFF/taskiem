package api

import (
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/stock"
)

// handReference is a waiting payment's reference as a person reads it: for
// one recorded by hand, whose it was said to be (masked unless revealed),
// not the record's own code.
func handReference(x matching.Payment, reveal bool) string {
	if x.PaidBy == "" {
		return x.Reference
	}
	name := x.PaidBy
	if !reveal {
		name = maskName(name)
	}
	return "recorded by hand, paid by " + name
}

// listUnmatched serves GET /v1/money/unmatched: money received that
// matching left for a person, to match by hand, and the storefront orders
// it can be matched to (customers masked unless revealed, as suggestions).
// Each payment says whether it could be owed, and why; money explained as
// not ours and not yet sent back is listed apart (to_send_back), and so is
// money marked as other income that reads as payouts of sales already
// counted (counted_twice), to ask about once.
func (s *Server) listUnmatched(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	p := principalFrom(r.Context())
	tenant := p.TenantID
	var list []matching.Payment
	var orders []matching.OpenOrder
	claims := []matching.Claim{}
	var back []matching.ToSendBack
	var twice *matching.CountedTwice
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if list, err = matching.Unmatched(r.Context(), tx, tenant, 100); err != nil {
			return err
		}
		// Where the business keeps stock, a sale recorded that day waiting
		// for money of this amount is offered beside it (docs/spec/
		// money-in-not-for-an-invoice.md 4.4).
		if s.Stock.Ready() {
			on, err := areas.Enabled(r.Context(), tx, tenant, areas.Stock)
			if err != nil {
				return err
			}
			for i := range list {
				if !on {
					break
				}
				if list[i].Currency != "" {
					continue
				}
				if list[i].OfferedSale, err = stock.OfferedSaleTx(r.Context(), tx, tenant, list[i].EntryID); err != nil {
					return err
				}
			}
		}
		// What Taskiem recognises each payment as, offered (docs/spec/
		// money-in-not-for-an-invoice.md 4.4, Q6).
		if err := s.matcher().Suggest(r.Context(), tx, tenant, list); err != nil {
			return err
		}
		// Money that was not ours, to send back (docs/spec/
		// money-in-not-for-an-invoice.md 3.2).
		if back, err = matching.ToSendBackList(r.Context(), tx, tenant, 100); err != nil {
			return err
		}
		if twice, err = matching.CountedTwiceTx(r.Context(), tx, tenant); err != nil {
			return err
		}
		if orders, err = s.matcher().OpenOrders(r.Context(), tx, tenant, 100); err != nil {
			return err
		}
		// A school's "I have paid" claims, beside the money (B6): for those
		// who may see the school, not everyone who sees money (a cashier).
		if p.Can(PermSchoolRead) {
			if claims, err = s.matcher().OpenClaims(r.Context(), tx, tenant, 100); err != nil {
				return err
			}
		}
		if !reveal {
			return nil
		}
		return auditTx(r, tx, "pii.reveal", "money_unmatched", nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	for i := range list {
		list[i].Reference = handReference(list[i], reveal)
	}
	if !reveal {
		for i := range orders {
			orders[i].Customer = maskName(orders[i].Customer)
		}
		for i := range claims {
			claims[i].Name = schoolName(claims[i].Name)
		}
	}
	out := map[string]any{"payments": list, "orders": orders, "claims": claims, "to_send_back": back, "revealed": reveal}
	if twice != nil {
		out["counted_twice"] = twice
	}
	writeJSON(w, http.StatusOK, out)
}

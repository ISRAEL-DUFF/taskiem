package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/stock"
)

// The counter (docs/spec/counter.md §5, §6; decision 0076), phases C0 and
// C1: what the Sell screen opens with, the customers a sale on credit may
// name, and an item by its barcode. A sale itself is the Stock page's:
// POST /v1/stock/sales, with via "counter" (stock_sales.go).

// counterTopDays is how far back the most sold items are counted: long
// enough that a shop's morning opens on yesterday's and last week's.
const counterTopDays = 14

// counterTop is how many most sold items the Sell screen's buttons are.
const counterTop = 12

// counterMay is what the person at the counter may do beyond selling at
// the listed price.
type counterMay struct {
	// Price: change a line's price (sale.price).
	Price bool `json:"price"`
	// Credit: sell on credit (invoice.manage, or a seller where the owner
	// lets them).
	Credit bool `json:"credit"`
	// AddItem: add an item the shop does not keep yet, with its price.
	AddItem bool `json:"add_item"`
}

// counterAccount is the shop's account a buyer transfers to, read out at
// the counter.
type counterAccount struct {
	Name   string `json:"name"`
	Number string `json:"number"`
	Bank   string `json:"bank"`
}

// getCounter is GET /v1/counter: the items to sell (as GET /v1/stock
// lists them, every one with its barcode), the ids of the most sold, what
// the person may do, and the account for a transfer when the shop has one.
func (s *Server) getCounter(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	_, items, err := s.stockItems(r.Context(), p.TenantID)
	if errors.Is(err, errStockOff) {
		writeJSON(w, http.StatusOK, map[string]any{"keeps_stock": false, "items": []any{}, "top": []string{}, "may": counterMay{}})
		return
	}
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	credit, err := s.mayCredit(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	may := counterMay{Price: p.Can(PermSalePrice), Credit: credit && s.Invoices != nil, AddItem: p.Can(PermSalePrice)}
	sellable := make([]stock.Item, 0, len(items))
	known := map[string]bool{}
	for _, it := range items {
		if it.Material || !it.Available {
			continue // counted and not sold, or taken off sale
		}
		// Cost and who supplies it are not the counter's to show (§5.4).
		it.CostKobo, it.Supplier, it.SupplierID, it.Reorder, it.Target = nil, "", nil, nil, nil
		sellable = append(sellable, it)
		known[it.ID] = true
	}
	top := []string{}
	var account *counterAccount
	if err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT l->>'item_id' FROM stock_sales x, jsonb_array_elements(x.lines) l
			WHERE x.tenant_id = $1 AND x.sold_at >= $2 AND x.undone_at IS NULL
			GROUP BY 1 ORDER BY sum((l->>'quantity')::bigint) DESC, 1 LIMIT 40`, p.TenantID, time.Now().AddDate(0, 0, -counterTopDays))
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, id := range ids {
			if known[id] && len(top) < counterTop {
				top = append(top, id)
			}
		}
		m, err := loadReceiveMoney(r.Context(), tx, p.TenantID)
		if err != nil || m == nil || m.AccountNumber == nil || *m.AccountNumber == "" {
			return err
		}
		account = &counterAccount{Number: *m.AccountNumber}
		if m.BankName != nil {
			account.Bank = *m.BankName
		}
		if m.AccountName != nil {
			account.Name = *m.AccountName
		}
		if account.Name != "" {
			return nil
		}
		return tx.QueryRow(r.Context(), `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&account.Name)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"keeps_stock": true, "items": sellable, "top": top, "may": may}
	if account != nil {
		out["account"] = account
	}
	writeJSON(w, http.StatusOK, out)
}

// counterCustomer is a customer a sale on credit may name, with what they
// owe now.
type counterCustomer struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	Phone    string `json:"phone,omitempty"`
	OwesKobo int64  `json:"owes_kobo"`
}

// counterCustomers is GET /v1/counter/customers?q=: the customers of the
// book a name finds (at most nine), each with what they owe. For those who
// may sell on credit.
func (s *Server) counterCustomers(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ok, err := s.mayCredit(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok || s.Invoices == nil {
		writeErr(w, http.StatusForbidden, "only a manager can sell on credit here")
		return
	}
	out := []counterCustomer{}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) > 120 {
		writeErr(w, http.StatusBadRequest, "q is up to 120 characters")
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		found, err := s.Invoices.FindBookCustomers(r.Context(), tx, p.TenantID, q)
		if err != nil {
			return err
		}
		for _, c := range found {
			due, _, err := owedBy(r.Context(), tx, p.TenantID, c.CustomerID)
			if err != nil {
				return err
			}
			out = append(out, counterCustomer{Key: c.Ref(), Name: c.Name, Phone: maskedPhone(c.Phone), OwesKobo: due})
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"customers": out})
}

// maskedPhone shows a phone's last four digits, enough to tell two Adas
// apart at the counter.
func maskedPhone(p string) string {
	if len(p) < 4 {
		return ""
	}
	return "…" + p[len(p)-4:]
}

// lookupStockCode is GET /v1/stock/lookup?code=: the item a barcode is,
// for a client that does not hold the whole list; 404 when the shop knows
// no such code.
func (s *Server) lookupStockCode(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" || len(code) > 64 {
		writeErr(w, http.StatusBadRequest, "code is a barcode, up to 64 characters")
		return
	}
	p := principalFrom(r.Context())
	_, items, err := s.stockItems(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	// A code is its stock item's: the product that uses one of it is what
	// a scan sells (§6.5), the first listed when two do.
	var found *stock.Item
	for i := range items {
		it := &items[i]
		if !sameCode(it.Code, code) || it.Material || it.HasSizes() || !it.Available {
			continue
		}
		if found == nil || (it.Uses <= 1 && found.Uses > 1) {
			found = it
		}
	}
	if found == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no item has that barcode", "code": "code_unknown"})
		return
	}
	out := *found
	out.CostKobo, out.Supplier, out.SupplierID, out.Reorder, out.Target = nil, "", nil, nil, nil
	writeJSON(w, http.StatusOK, map[string]any{"item": out})
}

// sameCode says whether a code read is an item's: whatever its case, as
// codes are kept apart, and a 12-digit UPC-A as the 13 digits some
// readers give it (a 0 in front).
func sameCode(have, read string) bool {
	if have == "" {
		return false
	}
	norm := func(c string) string {
		c = strings.ToLower(strings.TrimSpace(c))
		if len(c) == 13 && c[0] == '0' && strings.Trim(c, "0123456789") == "" {
			return c[1:]
		}
		return c
	}
	return norm(have) == norm(read)
}

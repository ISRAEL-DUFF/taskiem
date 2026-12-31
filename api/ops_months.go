package api

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/csvsafe"
	"github.com/israel-duff/taskiem/engine/ops"
)

// A month of what Taskiem invoiced and was paid, with its VAT: seen,
// exported for the accountant, and closed (docs/operator-console.md#month-end,
// decision 0095).

func (s *Server) opsMonthRoutes(r chi.Router) {
	r.Get("/months/{month}", s.opsMonth)
	r.Get("/months/{month}/{file}", s.opsMonthFile)
	r.Post("/months/{month}/close", s.opsMonthClose)
}

// opsSale is an invoice, a cancelled one or a credit note, with its sign.
type opsSale struct {
	What         string
	At           time.Time
	Number       string
	OfInvoice    *string
	Tenant       uuid.UUID
	Name         string
	Plan         string
	Interval     string
	IssuedAt     time.Time
	PaidAt       *time.Time
	PlanKobo     int64
	ExtraKobo    int64
	CreditKobo   int64
	SubtotalKobo int64
	VATRateBP    int
	VATKobo      int64
	TotalKobo    int64
}

// opsTaking is a payment or a refund, with its sign.
type opsTaking struct {
	What      string
	At        time.Time
	Tenant    uuid.UUID
	Name      string
	Invoice   string
	Provider  string
	Reference string
	Way       string
	Currency  string
	Kobo      int64
}

// opsSum is some papers together; those that take away are below zero.
type opsSum struct {
	N            int   `json:"n"`
	SubtotalKobo int64 `json:"subtotal_kobo"`
	VATKobo      int64 `json:"vat_kobo"`
	TotalKobo    int64 `json:"total_kobo"`
}

func (a *opsSum) add(x opsSale) {
	a.N++
	a.SubtotalKobo += x.SubtotalKobo
	a.VATKobo += x.VATKobo
	a.TotalKobo += x.TotalKobo
}

// opsSales is a period's papers by what they are, and all of them.
type opsSales struct {
	Invoices  opsSum `json:"invoices"`
	Cancelled opsSum `json:"cancelled"`
	Notes     opsSum `json:"notes"`
	All       opsSum `json:"all"`
}

func sumSales(list []opsSale) (out opsSales) {
	for _, x := range list {
		switch x.What {
		case "cancelled":
			out.Cancelled.add(x)
		case "credit_note":
			out.Notes.add(x)
		default:
			out.Invoices.add(x)
		}
		out.All.add(x)
	}
	return out
}

// opsTakings is what one payment company took and sent back, in one
// currency. What was sent back by hand did not go through it.
type opsTakings struct {
	Provider string `json:"provider"`
	Currency string `json:"currency"`
	In       int    `json:"in"`
	InKobo   int64  `json:"in_kobo"`
	Back     int    `json:"back"`
	BackKobo int64  `json:"back_kobo"`
}

func sumTakings(list []opsTaking) []opsTakings {
	by := map[[2]string]*opsTakings{}
	out := []opsTakings{}
	for _, x := range list {
		k := [2]string{x.Provider, x.Currency}
		if x.What == "refund" && x.Way == "hand" {
			k[0] = "hand"
		}
		t := by[k]
		if t == nil {
			t = &opsTakings{Provider: k[0], Currency: k[1]}
			by[k] = t
		}
		if x.What == "refund" {
			t.Back++
			t.BackKobo += x.Kobo
		} else {
			t.In++
			t.InKobo += x.Kobo
		}
	}
	for _, t := range by {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := out[i].Currency == "NGN", out[j].Currency == "NGN"; a != b {
			return a
		}
		return out[i].Currency+"/"+out[i].Provider < out[j].Currency+"/"+out[j].Provider
	})
	return out
}

// opsFigures is a month as it is closed.
type opsFigures struct {
	Issued  opsSales     `json:"issued"`
	Paid    opsSales     `json:"paid"`
	Takings []opsTakings `json:"takings"`
}

func opsSalesTx(ctx context.Context, tx pgx.Tx, from, to time.Time, by string) ([]opsSale, error) {
	return opsRows[opsSale](ctx, tx, `SELECT * FROM taskiem_ops_sales($1, $2, $3)`, from, to, by)
}

func opsTakingsTx(ctx context.Context, tx pgx.Tx, from, to time.Time) ([]opsTaking, error) {
	return opsRows[opsTaking](ctx, tx, `SELECT * FROM taskiem_ops_takings($1, $2)`, from, to)
}

func opsFiguresTx(ctx context.Context, tx pgx.Tx, from, to time.Time) (out opsFigures, err error) {
	issued, err := opsSalesTx(ctx, tx, from, to, "issued")
	if err != nil {
		return out, err
	}
	paid, err := opsSalesTx(ctx, tx, from, to, "paid")
	if err != nil {
		return out, err
	}
	took, err := opsTakingsTx(ctx, tx, from, to)
	return opsFigures{Issued: sumSales(issued), Paid: sumSales(paid), Takings: sumTakings(took)}, err
}

type opsMonthClosing struct {
	Month   time.Time       `json:"-"`
	Figures json.RawMessage `json:"figures"`
	Note    string          `json:"note"`
	By      string          `json:"by"`
	At      time.Time       `json:"at"`
}

func opsMonthClosingsTx(ctx context.Context, tx pgx.Tx, month time.Time) ([]opsMonthClosing, error) {
	return opsRows[opsMonthClosing](ctx, tx, `SELECT * FROM taskiem_ops_month_closings($1)`, month.Format("2006-01-02"))
}

// sameFigures reports whether a month still has the figures it had.
func sameFigures(then json.RawMessage, now opsFigures) bool {
	var was opsFigures
	if json.Unmarshal(then, &was) != nil {
		return false
	}
	a, errA := json.Marshal(was)
	b, errB := json.Marshal(now)
	return errA == nil && errB == nil && bytes.Equal(a, b)
}

// opsMonthOf reads the month in the address, and answers one that is not.
func opsMonthOf(w http.ResponseWriter, r *http.Request) (name string, from, to time.Time, ok bool) {
	name = chi.URLParam(r, "month")
	from, to, err := lagosMonth(name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "month is a year and a month, such as 2026-12")
		return name, from, to, false
	}
	return name, from, to, true
}

// opsMonth is GET /v1/ops/months/{month}.
func (s *Server) opsMonth(w http.ResponseWriter, r *http.Request) {
	name, from, to, ok := opsMonthOf(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	out := map[string]any{"month": name, "ended": !time.Now().Before(to)}
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		f, err := opsFiguresTx(ctx, tx, from, to)
		if err != nil {
			return err
		}
		closings, err := opsMonthClosingsTx(ctx, tx, from)
		if err != nil {
			return err
		}
		out["figures"], out["closings"] = f, closings
		out["changed"] = len(closings) > 0 && !sameFigures(closings[0].Figures, f)
		// Those of the last months that nobody closed.
		var open []string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(array_agg(to_char(month, 'YYYY-MM') ORDER BY month), '{}') FROM taskiem_ops_months_open()`).Scan(&open); err != nil {
			return err
		}
		out["open"] = open
		// What a careful person looks at before closing.
		var back, going int
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE owed_kobo > 0), count(*) FILTER (WHERE owed_kobo = 0) FROM taskiem_ops_payments('back', NULL, NULL, '', 500, 0)`).Scan(&back, &going); err != nil {
			return err
		}
		out["to_send_back"], out["refunds_going"] = back, going
		issuer, err := opsIssuerTx(ctx, tx)
		if err != nil {
			return err
		}
		out["tax_number"] = issuer != nil && issuer.TIN != ""
		return nil
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// opsMonthClose writes down that Finance has closed a month, with its
// figures. It stops nothing: it says what they were.
func (s *Server) opsMonthClose(w http.ResponseWriter, r *http.Request) {
	name, from, to, ok := opsMonthOf(w, r)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
		// Figures are those the person looked at.
		Figures json.RawMessage `json:"figures"`
		StepUp  *opsStepUp      `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	note, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.month.close", name) {
		return
	}
	if time.Now().Before(to) {
		writeErr(w, http.StatusConflict, "the month has not ended")
		return
	}
	ctx, by := r.Context(), operatorFrom(r.Context()).Actor()
	day := from.Format("2006-01-02")
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_month_lock($1)`, day); err != nil {
			return err
		}
		f, err := opsFiguresTx(ctx, tx, from, to)
		if err != nil {
			return err
		}
		if !sameFigures(req.Figures, f) {
			return refuse("its figures have changed since you opened this page: open it again and look at them")
		}
		closings, err := opsMonthClosingsTx(ctx, tx, from)
		if err != nil {
			return err
		}
		if len(closings) > 0 && sameFigures(closings[0].Figures, f) {
			return refuse("it is closed already, with the same figures")
		}
		raw, err := json.Marshal(f)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_month_close($1, $2, $3, $4)`, day, raw, note, by); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.month.close", name, map[string]any{"reason": note, "vat_kobo": f.Issued.All.VATKobo, "total_kobo": f.Issued.All.TotalKobo, "again": len(closings) > 0})
	})
	if errors.Is(err, errConflict) {
		s.fail(w, r, err)
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"month": name})
}

// --- the files ---

// nairaCell is an amount for a spreadsheet: a plain number.
func nairaCell(kobo int64) string {
	sign := ""
	if kobo < 0 {
		sign, kobo = "-", -kobo
	}
	return fmt.Sprintf("%s%d.%02d", sign, kobo/100, kobo%100)
}

func dayCell(t *time.Time) string {
	if t == nil {
		return ""
	}
	return dayInLagos(*t).Format("2006-01-02")
}

var paperWords = map[string]string{"invoice": "Invoice", "cancelled": "Invoice cancelled", "credit_note": "Credit note"}

func salesFile(list []opsSale) [][]string {
	rows := [][]string{{"Date", "What", "Number", "For invoice", "Business", "Plan", "Paid by the", "Issued on", "Paid on", "Plan (NGN)", "Extra use (NGN)", "Credit (NGN)", "Before VAT (NGN)", "VAT rate (%)", "VAT (NGN)", "Total (NGN)"}}
	for _, x := range list {
		of, by := "", "month"
		if x.OfInvoice != nil {
			of = *x.OfInvoice
		}
		if x.Interval == billing.IntervalAnnual {
			by = "year"
		}
		rows = append(rows, []string{dayCell(&x.At), paperWords[x.What], x.Number, of, csvsafe.Text(x.Name), csvsafe.Text(x.Plan), by, dayCell(&x.IssuedAt), dayCell(x.PaidAt),
			nairaCell(x.PlanKobo), nairaCell(x.ExtraKobo), nairaCell(x.CreditKobo), nairaCell(x.SubtotalKobo), billing.Percent(x.VATRateBP), nairaCell(x.VATKobo), nairaCell(x.TotalKobo)})
	}
	all := sumSales(list).All
	return append(rows, []string{"", "Total", strconv.Itoa(all.N), "", "", "", "", "", "", "", "", "", nairaCell(all.SubtotalKobo), "", nairaCell(all.VATKobo), nairaCell(all.TotalKobo)})
}

func takingsFile(list []opsTaking) [][]string {
	rows := [][]string{{"Date", "What", "Business", "For invoice", "Payment company", "Reference", "How", "Currency", "Amount"}}
	for _, x := range list {
		what := "Paid to Taskiem"
		if x.What == "refund" {
			what = "Sent back"
		}
		how := x.Way
		switch how {
		case "provider":
			how = "by the payment company"
		case "hand":
			how = "by hand"
		}
		rows = append(rows, []string{dayCell(&x.At), what, csvsafe.Text(x.Name), x.Invoice, x.Provider, x.Reference, csvsafe.Text(how), x.Currency, nairaCell(x.Kobo)})
	}
	return rows
}

// opsMonthFile is GET /v1/ops/months/{month}/{file}: invoiced.csv, paid.csv
// or money.csv.
func (s *Server) opsMonthFile(w http.ResponseWriter, r *http.Request) {
	_, from, to, ok := opsMonthOf(w, r)
	if !ok {
		return
	}
	ctx, file := r.Context(), chi.URLParam(r, "file")
	var rows [][]string
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		switch file {
		case "invoiced.csv", "paid.csv":
			by := "issued"
			if file == "paid.csv" {
				by = "paid"
			}
			list, err := opsSalesTx(ctx, tx, from, to, by)
			rows = salesFile(list)
			return err
		case "money.csv":
			list, err := opsTakingsTx(ctx, tx, from, to)
			rows = takingsFile(list)
			return err
		}
		return errOpsNotFound
	}); errors.Is(err, errOpsNotFound) {
		writeErr(w, http.StatusNotFound, "no such file")
		return
	} else if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	var buf bytes.Buffer
	buf.WriteString("\uFEFF") // without it Excel garbles names such as Ọlá
	if err := csv.NewWriter(&buf).WriteAll(rows); err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="taskiem-`+from.Format("2006-01")+"-"+file+`"`)
	_, _ = w.Write(buf.Bytes())
}

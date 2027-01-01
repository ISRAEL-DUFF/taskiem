package api

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneyreport"
)

// The Money page's summary and the exports (decision 0045, T7;
// docs/money-reports.md): a period's money, and its money log, invoices
// and accounting journal as CSV.

func (s *Server) moneyReportRoutes(r chi.Router) {
	read := s.need(PermInvoiceRead)
	r.With(read).Get("/money/summary", s.moneySummary)
	r.With(read).Get("/money/spending", s.moneySpending)
	r.With(read).Get("/money/exports/{kind}", s.moneyExport)
	s.moneyAccountantRoutes(r) // money_accountant.go
}

// period reads ?from= and ?to= (Lagos days, to inclusive), or ?month=
// (2026-10); with none, today. At most 400 days.
func period(r *http.Request) (time.Time, time.Time, error) {
	q := r.URL.Query()
	if m := q.Get("month"); m != "" {
		t, err := time.ParseInLocation("2006-01", m, moneyreport.Lagos)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: month is like 2026-10", errBadRequest)
		}
		from, to := moneyreport.Month(t)
		return from, to, nil
	}
	from, to := moneyreport.Day(time.Now())
	if f := q.Get("from"); f != "" {
		t, err := moneyreport.ParseDay(f)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: from is a date like 2026-10-01", errBadRequest)
		}
		from, to = t, t.AddDate(0, 0, 1)
	}
	if v := q.Get("to"); v != "" {
		t, err := moneyreport.ParseDay(v)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: to is a date like 2026-10-31", errBadRequest)
		}
		to = t.AddDate(0, 0, 1)
	}
	if !to.After(from) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: to is on or after from", errBadRequest)
	}
	if to.Sub(from) > 400*24*time.Hour {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: a period is at most 400 days", errBadRequest)
	}
	return from, to, nil
}

func (s *Server) moneySummary(w http.ResponseWriter, r *http.Request) {
	from, to, err := period(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Riders' days (dispatch D4): deliveries, cash at the door, what each
	// owes; left out with no riders' activity.
	var out struct {
		moneyreport.Summary
		Riders []dispatch.RiderDay `json:"riders,omitempty"`
		// Money in To match that could not be owed, now (docs/spec/
		// money-in-not-for-an-invoice.md 5.2): never a leak.
		NotExplained     int   `json:"not_explained"`
		NotExplainedKobo int64 `json:"not_explained_kobo"`
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		tenant := principalFrom(r.Context()).TenantID
		var err error
		if out.Summary, err = moneyreport.Summarise(r.Context(), tx, tenant, from, to); err != nil {
			return err
		}
		if out.NotExplained, out.NotExplainedKobo, err = matching.NotExplained(r.Context(), tx, tenant); err != nil {
			return err
		}
		if s.Dispatch != nil {
			out.Riders, err = s.Dispatch.RiderDaysTx(r.Context(), tx, tenant, from, to)
		}
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// moneyExport serves GET /v1/money/exports/{log|invoices|journal} as a
// CSV download. The invoices export names customers only for people with
// pii.reveal who ask with ?reveal=true, which is audited. The log takes
// the Transactions page's filters (direction, channel, status, matched,
// q), and ?format=pdf makes it a statement (money_statement.go).
func (s *Server) moneyExport(w http.ResponseWriter, r *http.Request) {
	s.moneyExportOf(w, r, nil)
}

// statementAccount is the account a statement is of, printed at its top:
// a person's own wallet on You (a landlord asks for the number, the bank
// and the name). A business's statement has none.
type statementAccount struct {
	Name, Number, Bank string
}

// lines are the account in words: "Account 8800000001, Wema Bank", and
// the name on it.
func (a *statementAccount) lines() []string {
	if a == nil || a.Number == "" {
		return nil
	}
	l := "Account " + a.Number
	if a.Bank != "" {
		l += ", " + a.Bank
	}
	out := []string{l}
	if a.Name != "" {
		out = append(out, "In the name of "+a.Name)
	}
	return out
}

// moneyExportOf is moneyExport, with the account the statement is of
// printed at its top (the PDF's header; the CSV's first rows, then a
// blank row, then the table) when acct is given.
func (s *Server) moneyExportOf(w http.ResponseWriter, r *http.Request, acct *statementAccount) {
	kind := chi.URLParam(r, "kind")
	switch kind {
	case "log", "invoices", "journal":
	default:
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	from, to, err := period(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	q := r.URL.Query()
	format := q.Get("format")
	if format != "" && format != "csv" && (format != "pdf" || kind != "log") {
		s.fail(w, r, fmt.Errorf("%w: format is csv, or pdf for the log", errBadRequest))
		return
	}
	var f moneyreport.Filter
	if kind == "log" {
		f = moneyreport.Filter{Direction: q.Get("direction"), Channel: strings.TrimSpace(q.Get("channel")), Matched: q.Get("matched"), Search: q.Get("q"), Status: q.Get("status"),
			Reason: q.Get("reason"), Sales: q.Get("sales"), Payees: payeesFor(principalFrom(r.Context()))}
	} else {
		for _, k := range []string{"direction", "channel", "matched", "q", "status", "reason", "sales"} {
			if q.Has(k) {
				s.fail(w, r, fmt.Errorf("%w: %s is for the log", errBadRequest, k))
				return
			}
		}
	}
	p := principalFrom(r.Context())
	reveal := kind == "invoices" && q.Get("reveal") == "true"
	if reveal && !p.Can(PermPIIReveal) {
		writeErr(w, http.StatusForbidden, "requires "+PermPIIReveal)
		return
	}
	var buf bytes.Buffer
	var out []byte
	if err := s.tx(r, func(tx pgx.Tx) error {
		switch {
		case kind == "log" && format == "pdf":
			sf := f
			sf.From, sf.To = &from, &to
			business, totals, rows, err := statementOf(r.Context(), tx, p.TenantID, sf)
			if err != nil {
				return err
			}
			if acct != nil {
				if err = s.ownStatementWords(r.Context(), tx, p.TenantID, rows); err != nil {
					return err
				}
			}
			if out, err = renderMoneyStatement(business, acct.lines(), from, to, f, totals, rows, time.Now()); err != nil {
				return err
			}
		case kind == "log":
			if acct != nil && acct.Number != "" {
				cw := csv.NewWriter(&buf)
				_ = cw.WriteAll([][]string{{"Statement of", acct.Name}, {"Account number", acct.Number}, {"Bank", acct.Bank},
					{"Period", from.In(lagosTZ).Format("2006-01-02") + " to " + to.AddDate(0, 0, -1).In(lagosTZ).Format("2006-01-02")}, {}})
				if err = cw.Error(); err != nil {
					return err
				}
			}
			var words map[uuid.UUID]string
			if acct != nil {
				sf := f
				sf.From, sf.To = &from, &to
				if words, err = s.ownStatementLines(r.Context(), tx, p.TenantID, sf); err != nil {
					return err
				}
			}
			err = moneyreport.ExportLogSaying(r.Context(), tx, p.TenantID, from, to, f, words, &buf)
		case kind == "journal":
			err = moneyreport.ExportJournal(r.Context(), tx, p.TenantID, from, to, &buf)
		default:
			var name func(uuid.UUID) string
			if reveal && s.Invoices != nil {
				name = func(id uuid.UUID) string {
					x, err := s.Invoices.Get(r.Context(), tx, p.TenantID, id.String())
					if err != nil {
						return ""
					}
					return x.Customer.Name
				}
			}
			err = moneyreport.ExportInvoices(r.Context(), tx, p.TenantID, from, to, name, &buf)
		}
		if err != nil {
			return err
		}
		detail := map[string]any{"from": from.Format("2006-01-02"), "to": to.AddDate(0, 0, -1).Format("2006-01-02"), "reveal": reveal}
		if format == "pdf" {
			detail["format"] = "pdf"
		}
		if f.Narrowed() {
			// What narrowed it, never the words searched (they may name someone).
			detail["filtered"] = map[string]any{"direction": f.Direction, "channel": f.Channel, "status": f.Status, "matched": f.Matched, "reason": f.Reason, "search": strings.TrimSpace(f.Search) != ""}
		}
		return auditTx(r, tx, "money.export", kind, detail)
	}); err != nil {
		s.fail(w, r, badFilter(err))
		return
	}
	// The log's file is named as the page that saves it is.
	if kind == "log" {
		kind = "transactions"
	}
	stem := fmt.Sprintf("%s-to-%s", from.Format("2006-01-02"), to.AddDate(0, 0, -1).Format("2006-01-02"))
	w.Header().Set("Cache-Control", "no-store")
	if format == "pdf" {
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="statement-`+stem+`.pdf"`)
		_, _ = w.Write(out) //nolint:gosec // a PDF made here from the business's own money log, sent as application/pdf with nosniff
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+kind+"-"+stem+`.csv"`)
	_, _ = w.Write(buf.Bytes())
}

// moneySpending serves GET /v1/money/spending: a period's spending by
// label, what it bought (to sell or make with, to keep, running costs),
// and profit, which leaves out what was bought to keep
// (docs/spec/what-a-business-buys.md §5.4).
func (s *Server) moneySpending(w http.ResponseWriter, r *http.Request) {
	from, to, err := period(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var out moneyreport.Spending
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = moneyreport.SpendingOf(r.Context(), tx, principalFrom(r.Context()).TenantID, from, to)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

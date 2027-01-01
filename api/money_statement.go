package api

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/pdf"
	"github.com/israel-duff/taskiem/engine/pii"
)

// The statement (docs/spec/transactions-page.md, "Export"): the money log
// of a period, filtered as the Transactions page is, as a PDF to send an
// accountant, a lender or a landlord: the business, the period and the
// filters, money in, money out and what is left, then each movement, by
// when it moved. GET /v1/money/exports/log?format=pdf, invoice.read,
// audited as the CSV is. Who paid is never on it (it is sealed).

// statementMost is the most movements one statement holds; more is a 400
// that says to choose a shorter period or take the CSV.
const statementMost = 2000

// errStatementTooLong is a statement with more movements than one holds.
var errStatementTooLong = fmt.Errorf("%w: more than %d transactions for one statement; choose a shorter period or download the CSV", errBadRequest, statementMost)

// statementOf reads what a statement shows: the business's name, the
// totals for the filter and every movement it finds, oldest first.
func statementOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f moneyreport.Filter) (business string, t moneyreport.Totals, rows []moneyreport.Movement, err error) {
	if err = tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
		return
	}
	if t, err = moneyreport.SumMovements(ctx, tx, tenant, f); err != nil {
		return
	}
	if t.Count > statementMost {
		err = errStatementTooLong
		return
	}
	var after *moneyreport.Cursor
	for {
		var page []moneyreport.Movement
		var next *moneyreport.Cursor
		if page, next, err = moneyreport.Movements(ctx, tx, tenant, f, after, 200); err != nil {
			return
		}
		rows = append(rows, page...)
		if next == nil || len(rows) > statementMost {
			break
		}
		after = next
	}
	if len(rows) > statementMost {
		err = errStatementTooLong
		return
	}
	// Oldest first, as a bank's statement reads.
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return
}

// statementFilterWords says what narrows the statement, or "".
func statementFilterWords(f moneyreport.Filter) string {
	var w []string
	switch f.Direction {
	case "in":
		w = append(w, "Money in only")
	case "out":
		w = append(w, "Money out only")
	}
	if f.Status != "" {
		w = append(w, map[string]string{"settled": "Successful", "pending": "Pending", "failed": "Failed", "reversed": "Reversed"}[f.Status]+" only")
	}
	if f.Channel != "" {
		w = append(w, "Account: "+statementChannel(f.Channel))
	}
	switch f.Matched {
	case "yes":
		w = append(w, "Matched only")
	case "no":
		w = append(w, "Not matched only")
	}
	if f.Sales == "all" {
		w = append(w, "Sales only")
	}
	if q := strings.TrimSpace(f.Search); q != "" {
		w = append(w, fmt.Sprintf("Search: %q", q))
	}
	return strings.Join(w, " · ")
}

// statementChannel is an account as an owner says it.
func statementChannel(ch string) string {
	switch ch {
	case "":
		return ""
	case "iswallet/taskiem":
		return "Taskiem wallet"
	case "cash":
		return "Cash"
	}
	service, name, _ := strings.Cut(ch, "/")
	if service == "" {
		return ch
	}
	s := strings.ToUpper(service[:1]) + service[1:]
	if name == "" {
		return s
	}
	return s + " (" + name + ")"
}

// statementWhat is a row's words: what was typed, the vendor, else its
// kind, with the reference when it is the rail's own.
func statementWhat(m moneyreport.Movement) string {
	what := m.Description
	if what == "" {
		what = m.Vendor
	}
	if what == "" {
		what = map[string]string{"payment": "Payment", "account_credit": "Transfer to an account", "payout": "Paid out", "refund": "Refund",
			"pos_sale": "Card sale", "pos_withdrawal": "Cash withdrawn at a terminal", "fee": "Fee", "statement": "From a statement", "cash": "Cash", "expense": "Expense", "correction": "Correction"}[m.Kind]
	}
	if what == "" {
		what = strings.ReplaceAll(m.Kind, "_", " ")
	}
	return what
}

// ownStatementWords says on a person's own statement (You) who each payment
// came from, where the bank said, and where each one went: it is what a
// landlord or a visa office asks. A business's says neither (names are
// sealed there, and seeing one is recorded).
func (s *Server) ownStatementWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rows []moneyreport.Movement) error {
	at := map[uuid.UUID]*moneyreport.Movement{}
	in := []uuid.UUID{}
	for i := range rows {
		m := &rows[i]
		switch {
		case m.Direction == "out" && m.PaidTo != "":
			m.Description = "Paid " + m.PaidTo
			if m.PaidFor != "" {
				m.Description = m.PaidFor + " to " + m.PaidTo
			}
			if m.PaidInto != "" {
				m.Description += ", " + m.PaidInto
			}
		case m.Direction == "in" && m.Description == "":
			m.Description = "Money in"
			at[m.MovementID], in = m, append(in, m.MovementID)
		}
	}
	if len(in) == 0 || s.Store.PII == nil {
		return nil
	}
	list, err := tx.Query(ctx, `SELECT COALESCE(corrects, id), payer FROM money_entries
		WHERE tenant_id = $1 AND payer IS NOT NULL AND COALESCE(corrects, id) = ANY($2) ORDER BY recorded_at, id`, tenant, in)
	if err != nil {
		return err
	}
	type paid struct {
		id    uuid.UUID
		payer map[string]any
	}
	who, err := pgx.CollectRows(list, func(row pgx.CollectableRow) (x paid, err error) {
		err = row.Scan(&x.id, &x.payer)
		return
	})
	if err != nil {
		return err
	}
	for _, x := range who {
		v, err := s.Store.PII.OpenTx(ctx, tx, tenant, x.payer)
		if errors.Is(err, pii.ErrErased) {
			continue
		}
		if err != nil {
			return err
		}
		m, _ := v.(map[string]any)
		if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
			at[x.id].Description = "Money in from " + moneyreport.BankName(name)
		}
	}
	return nil
}

// ownStatementLines are ownStatementWords of every movement f finds, by movement: the
// person's own CSV says what their PDF does.
func (s *Server) ownStatementLines(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f moneyreport.Filter) (map[uuid.UUID]string, error) {
	words := map[uuid.UUID]string{}
	var after *moneyreport.Cursor
	for {
		page, next, err := moneyreport.Movements(ctx, tx, tenant, f, after, 200)
		if err != nil {
			return nil, err
		}
		if err := s.ownStatementWords(ctx, tx, tenant, page); err != nil {
			return nil, err
		}
		for _, m := range page {
			words[m.MovementID] = m.Description
		}
		if next == nil {
			return words, nil
		}
		after = next
	}
}

// statementRef is the reference as a person sees it (empty for Taskiem's own
// keys, as the app's shownReference).
func statementRef(ref string) string {
	if k, _, ok := strings.Cut(ref, ":"); ok {
		switch k {
		case "entered", "chat", "sale", "rider-fee", "remittance", "posting", "delivery", "delivery-fee", "tnt", "payment", "payments", "purchase", "thing-sale", "withdraw":
			return ""
		}
	}
	return ref
}

// statementNaira is naira with an ASCII minus, which every font has.
func statementNaira(kobo int64) string {
	if kobo < 0 {
		return "-" + invoicing.Naira(-kobo)
	}
	return invoicing.Naira(kobo)
}

// renderMoneyStatement draws the statement on A4 pages, with the account
// it is of under the name when one is given (a wallet on You).
func renderMoneyStatement(business string, account []string, from, to time.Time, f moneyreport.Filter, t moneyreport.Totals, rows []moneyreport.Movement, now time.Time) ([]byte, error) {
	period := from.In(lagosTZ).Format("2 Jan 2006") + " to " + to.AddDate(0, 0, -1).In(lagosTZ).Format("2 Jan 2006")
	d, err := pdf.New("Statement " + period)
	if err != nil {
		return nil, err
	}
	d.PageWidth, d.PageHeight = 595.28, 841.89
	const left, right = 40.0, 595.28 - 40.0
	const bottom = 841.89 - 50.0
	// The columns: date, what (wrapped), status, amount.
	const colWhat, colStatus = left + 70, right - 170
	whatWidth := colStatus - colWhat - 10
	page := 1
	foot := func() {
		d.Gray(0.4)
		d.Text(left, 841.89-28, 8, fmt.Sprintf("%s · statement for %s · made %s with Taskiem", business, period, now.In(lagosTZ).Format("2 Jan 2006, 15:04")), false)
		d.TextRight(right, 841.89-28, 8, fmt.Sprintf("Page %d", page), false)
		d.Gray(0)
	}
	head := func(y float64) float64 {
		d.Gray(0.4)
		d.Text(left, y, 8, "DATE", true)
		d.Text(colWhat, y, 8, "DETAILS", true)
		d.Text(colStatus, y, 8, "STATUS", true)
		d.TextRight(right, y, 8, "AMOUNT", true)
		d.Gray(0)
		y += 6
		d.Line(left, y, right, y, 0.6)
		return y + 14
	}
	y := 56.0
	for _, l := range d.Wrap(business, 18, true, right-left-160) {
		d.Text(left, y, 18, l, true)
		y += 22
	}
	for _, l := range account {
		d.Text(left, y, 11, l, false)
		y += 15
	}
	d.Text(left, y, 11, "Statement of transactions", false)
	d.TextRight(right, 56, 10, period, true)
	y += 16
	if w := statementFilterWords(f); w != "" {
		d.Gray(0.35)
		for _, l := range d.Wrap(w, 9, false, right-left) {
			d.Text(left, y, 9, l, false)
			y += 12
		}
		d.Gray(0)
	}
	y += 8
	d.Line(left, y, right, y, 0.8)
	y += 24
	// The totals, four across.
	totals := [][2]string{
		{"MONEY IN", statementNaira(t.InSettled)},
		{"MONEY OUT", statementNaira(-t.OutSettled)},
		{"NET", statementNaira(t.InSettled - t.OutSettled)},
		{"FEES", statementNaira(t.FeesKobo)},
	}
	cell := (right - left) / 4
	for i, x := range totals {
		d.Gray(0.4)
		d.Text(left+cell*float64(i), y, 8, x[0], true)
		d.Gray(0)
		d.Text(left+cell*float64(i), y+18, 13, x[1], true)
	}
	y += 34
	var aside []string
	if t.InPending > 0 || t.OutPending > 0 {
		aside = append(aside, fmt.Sprintf("Pending, not in these sums: %s in, %s out.", statementNaira(t.InPending), statementNaira(t.OutPending)))
	}
	if t.PayoutsKobo > 0 {
		aside = append(aside, "Payouts of sales already counted, not in these sums: "+statementNaira(t.PayoutsKobo)+".")
	}
	if t.WithdrawnKobo > 0 {
		aside = append(aside, "Cash customers withdrew at a terminal, not in these sums: "+statementNaira(t.WithdrawnKobo)+".")
	}
	if t.Other > 0 {
		aside = append(aside, fmt.Sprintf("%d in another currency, not in these sums.", t.Other))
	}
	aside = append(aside, fmt.Sprintf("%d transactions. Successful money only is counted.", t.Count))
	d.Gray(0.35)
	for i, l := range d.Wrap(strings.Join(aside, " "), 9, false, right-left) {
		if i > 0 {
			y += 12
		}
		d.Text(left, y, 9, l, false)
	}
	d.Gray(0)
	y += 26
	y = head(y)
	if len(rows) == 0 {
		d.Text(left, y, 10, "No money moved in this period with these filters.", false)
	}
	for _, m := range rows {
		what := statementWhat(m)
		sub := []string{}
		if c := statementChannel(m.Channel); c != "" {
			sub = append(sub, c)
		}
		if r := statementRef(m.Reference); r != "" && r != what {
			sub = append(sub, "Ref "+r)
		}
		if m.Towards != "" {
			sub = append(sub, m.Towards)
		}
		lines := d.Wrap(what, 10, false, whatWidth)
		subLines := []string{}
		if len(sub) > 0 {
			subLines = d.Wrap(strings.Join(sub, " · "), 8, false, whatWidth)
		}
		h := float64(len(lines))*13 + float64(len(subLines))*11 + 8
		if y+h > bottom {
			foot()
			d.NewPage()
			page++
			y = head(50)
		}
		d.Text(left, y, 9, m.When.In(lagosTZ).Format("2 Jan 2006"), false)
		d.Gray(0.4)
		d.Text(left, y+12, 8, m.When.In(lagosTZ).Format("15:04"), false)
		d.Gray(0)
		status := map[string]string{"settled": "Successful", "pending": "Pending", "failed": "Failed", "reversed": "Reversed"}[m.Status]
		if status == "" {
			status = m.Status
		}
		d.Text(colStatus, y, 9, status, false)
		amount := "No amount"
		if m.AmountKobo != nil {
			k := *m.AmountKobo
			if m.Direction == "out" {
				k = -k
			}
			if m.Currency != "" {
				amount = fmt.Sprintf("%s %s", m.Currency, moneyreport.Naira(k))
			} else {
				amount = statementNaira(k)
				if k > 0 {
					amount = "+" + amount
				}
			}
		}
		d.TextRight(right, y, 10, amount, true)
		ly := y
		for _, l := range lines {
			d.Text(colWhat, ly, 10, l, false)
			ly += 13
		}
		d.Gray(0.4)
		for _, l := range subLines {
			d.Text(colWhat, ly-2, 8, l, false)
			ly += 11
		}
		d.Gray(0)
		y += h
		d.Gray(0.85)
		d.Line(left, y-10, right, y-10, 0.3)
		d.Gray(0)
		y += 4
	}
	foot()
	return d.Bytes()
}

package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/pdf"
)

// Issuer is who Taskiem's invoices are from, as its staff gave it
// (docs/operator-console.md#invoices). Each invoice keeps the one it was
// issued with.
type Issuer struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	TIN     string `json:"tin,omitempty"`
	Email   string `json:"email,omitempty"`
}

// CurrentIssuer is who the next invoice is from; nil until staff said.
func CurrentIssuer(ctx context.Context, tx pgx.Tx) (*Issuer, error) {
	var i Issuer
	err := tx.QueryRow(ctx, `SELECT name, address, tin, email FROM taskiem_invoice_issuer()`).Scan(&i.Name, &i.Address, &i.TIN, &i.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &i, err
}

// Issuer is who the invoice was from when it was issued; nil when nobody
// had said.
func (in Invoice) Issuer() *Issuer {
	raw, ok := in.Meta["issuer"]
	if !ok {
		return nil
	}
	var i Issuer
	b, err := json.Marshal(raw)
	if err != nil || json.Unmarshal(b, &i) != nil || i.Name == "" {
		return nil
	}
	return &i
}

// Percent is a rate in basis points as people write it: 750 is "7.5".
func Percent(bp int) string { return strconv.FormatFloat(float64(bp)/100, 'f', -1, 64) }

// paper is what a document of Taskiem's prints.
type paper struct {
	title, number, state string
	dates                []string
	issuer               *Issuer
	billTo               map[string]any
	lines                []Line
	subtotal, vat, total int64
	vatBP                int
	notes                []string
}

// PDF renders an invoice as it stands now.
func (in Invoice) PDF() ([]byte, error) {
	day := func(t time.Time) string { return t.In(lagos).Format("2 Jan 2006") }
	p := paper{title: "Invoice", number: in.Number, issuer: in.Issuer(), billTo: in.BillTo, lines: in.Lines,
		subtotal: in.SubtotalKobo, vat: in.VATKobo, total: in.TotalKobo, vatBP: in.VATRateBP,
		dates: []string{"Issued " + day(in.IssuedAt), "Due " + day(in.DueAt)},
		notes: []string{"For " + day(in.PeriodStart) + " to " + day(in.PeriodEnd) + "."}}
	if p.issuer != nil && p.issuer.TIN != "" {
		p.title = "Tax invoice"
	}
	switch in.Status {
	case "paid":
		p.state = "PAID"
		if in.PaidAt != nil {
			p.dates[1] = "Paid " + day(*in.PaidAt)
		}
	case "void":
		p.state = "CANCELLED"
		p.notes = append(p.notes, "This invoice was cancelled. Nothing is owed for it.")
	}
	return p.pdf()
}

func (p paper) pdf() ([]byte, error) {
	d, err := pdf.New(p.title + " " + p.number)
	if err != nil {
		return nil, err
	}
	const left, right = 36.0, pdf.A5Width - 36.0
	width := right - left
	y := 54.0
	// para prints text at y, wrapped, and moves below it.
	para := func(text string, size float64, bold bool, w float64) {
		for _, part := range strings.Split(strings.TrimSpace(text), "\n") {
			for _, l := range d.Wrap(strings.TrimSpace(part), size, bold, w) {
				d.Text(left, y, size, l, bold)
				y += size * 1.35
			}
		}
	}
	from := p.issuer
	if from == nil {
		from = &Issuer{Name: "Taskiem"}
	}
	para(from.Name, 15, true, width-140)
	if from.Address != "" {
		para(from.Address, 9, false, width-140)
	}
	if from.TIN != "" {
		para("TIN "+from.TIN, 9, false, width-140)
	}
	if from.Email != "" {
		para(from.Email, 9, false, width-140)
	}
	ry := 54.0
	d.TextRight(right, ry, 11, p.title, true)
	d.TextRight(right, ry+15, 10, p.number, false)
	ry += 31
	for _, s := range p.dates {
		d.TextRight(right, ry, 9, s, false)
		ry += 13
	}
	if p.state != "" {
		d.Gray(0.35)
		d.TextRight(right, ry+5, 12, p.state, true)
		d.Gray(0)
		ry += 18
	}
	y = max(y, ry) + 6
	d.Line(left, y, right, y, 0.8)
	y += 18
	d.Text(left, y, 9, "To", false)
	y += 15
	name, _ := p.billTo["name"].(string)
	para(name, 12, true, width)
	if email, _ := p.billTo["email"].(string); email != "" {
		para(email, 9, false, width)
	}
	y += 8
	d.Line(left, y, right, y, 0.5)
	y += 16
	for _, l := range p.lines {
		ws := d.Wrap(l.Description, 9.5, false, width-90)
		if y+13*float64(len(ws)) > pdf.A5Height-60 {
			d.NewPage()
			y = 54
		}
		d.TextRight(right, y, 9.5, Naira(l.AmountKobo), false)
		for _, w := range ws {
			d.Text(left, y, 9.5, w, false)
			y += 13
		}
		if l.Quantity > 1 && l.Kind != "ai_overage" {
			d.Text(left, y, 8.5, fmt.Sprintf("%d at %s", l.Quantity, Naira(l.UnitKobo)), false)
			y += 12
		}
		y += 2
	}
	if y > pdf.A5Height-130 {
		d.NewPage()
		y = 54
	}
	y += 4
	d.Line(left+width/2, y, right, y, 0.5)
	for _, r := range []struct {
		what string
		kobo int64
		bold bool
	}{{"Before VAT", p.subtotal, false}, {"VAT at " + Percent(p.vatBP) + "%", p.vat, false}, {"Total", p.total, true}} {
		y += 15
		d.Text(left+width/2, y, 10, r.what, r.bold)
		d.TextRight(right, y, 10, Naira(r.kobo), r.bold)
	}
	y += 28
	for _, n := range p.notes {
		para(n, 9, false, width)
		y += 3
	}
	return d.Bytes()
}

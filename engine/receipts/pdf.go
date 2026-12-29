package receipts

import (
	"fmt"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/israel-duff/taskiem/engine/pdf"
)

// The receipt's and the credit note's PDF (docs/spec/invoices-and-money-log.md
// §6.7), in the school receipt's style (engine/schools/receiptpdf.go): A5,
// the embedded font so the naira sign prints anywhere, the business and
// its address, the number, Paid in full or what is still to pay, whom it
// was received from, the date, how it was paid, the invoice and the order
// it was for, the lines, and a QR code of the check link. Made on demand
// from the record; nothing is kept on disk.

// Line is one line of what was paid for.
type Line struct {
	Description string
	AmountKobo  int64
}

// Paper is what a receipt's or credit note's PDF shows beyond its own row.
type Paper struct {
	Business string
	Address  string
	// From is the customer's name ("" when erased or not known).
	From  string
	Lines []Line
	Now   time.Time
}

// MethodWords is how a method reads on a receipt ("Bank transfer, Wema Bank").
func MethodWords(method, detail string) string {
	w := map[string]string{Transfer: "Bank transfer", Wallet: "Taskiem wallet", Card: "Card", Cash: "Cash", Credit: "Your credit with the business", Other: "Payment"}[method]
	if w == "" {
		w = "Payment"
	}
	if detail != "" && method == Transfer {
		w += ", " + detail
	}
	return w
}

// ReasonWords is why a credit note's money was kept.
func ReasonWords(reason string) string {
	switch reason {
	case PaidTwice:
		return "A transfer that arrived after the invoice was paid"
	case WalletAfterPaid:
		return "A wallet payment that arrived after the invoice was paid"
	}
	return "Paid more than was due on the invoice"
}

// PDF draws a receipt.
func PDF(r Receipt, p Paper) ([]byte, error) {
	d, err := pdf.New("Receipt " + r.Number)
	if err != nil {
		return nil, err
	}
	Draw(d, r, p)
	return d.Bytes()
}

// Draw draws a receipt on d's page (A5).
func Draw(d *pdf.Doc, r Receipt, p Paper) {
	const left, right = 36.0, pdf.A5Width - 36.0
	width := right - left
	l := lagos()
	y := head(d, p, "Receipt", r.Number, "Issued "+r.IssuedAt.In(l).Format("2 Jan 2006, 15:04"), r.Voided)

	if r.LeftKobo == 0 {
		d.Text(left, y, 12, "Paid in full", true)
	} else {
		d.Text(left, y, 12, Naira(r.LeftKobo)+" still to pay", true)
	}
	y += 22
	rows := [][2]string{}
	from := p.From
	if from == "" {
		from = "(not named)"
	}
	rows = append(rows, [2]string{"Received from", from}, [2]string{"Date", r.PaidAt.In(l).Format("2 Jan 2006, 15:04")},
		[2]string{"Paid by", MethodWords(r.Method, r.MethodDetail)})
	if r.InvoiceNumber != "" {
		rows = append(rows, [2]string{"For invoice", r.InvoiceNumber})
	}
	if r.OrderRef != "" {
		rows = append(rows, [2]string{"For order", r.OrderRef})
	}
	for _, row := range rows {
		d.Text(left, y, 9, row[0], false)
		for i, w := range d.Wrap(row[1], 10, false, width-120) {
			d.TextRight(right, y+float64(i)*12, 10, w, false)
			if i > 0 {
				y += 12
			}
		}
		y += 16
	}
	d.Line(left, y, right, y, 0.5)
	y += 18
	y = lines(d, p.Lines, y, left, right, width)
	d.Line(left, y, right, y, 0.5)
	y += 18
	d.Text(left, y, 11, "Paid", true)
	d.TextRight(right, y, 11, Naira(r.AmountKobo), true)
	y += 16
	d.Text(left, y, 10, "Still to pay", false)
	d.TextRight(right, y, 10, Naira(r.LeftKobo), false)
	y += 16
	if r.Voided {
		why := "This receipt was voided"
		if r.VoidReason != "" {
			why += ": " + r.VoidReason
		}
		d.Text(left, y, 9, why+".", true)
	}
	foot(d, r.Link, "receipt", "Receipt "+r.Number, p.Now)
}

// CreditPDF draws a credit note.
func CreditPDF(c CreditNote, p Paper) ([]byte, error) {
	d, err := pdf.New("Credit note " + c.Number)
	if err != nil {
		return nil, err
	}
	DrawCredit(d, c, p)
	return d.Bytes()
}

// DrawCredit draws a credit note on d's page (A5).
func DrawCredit(d *pdf.Doc, c CreditNote, p Paper) {
	const left, right = 36.0, pdf.A5Width - 36.0
	width := right - left
	l := lagos()
	y := head(d, p, "Credit note", c.Number, "Issued "+c.IssuedAt.In(l).Format("2 Jan 2006, 15:04"), false)
	d.Text(left, y, 12, "Credit with "+cut(p.Business, 60), true)
	y += 22
	from := p.From
	if from == "" {
		from = "(not named)"
	}
	for _, row := range [][2]string{{"For", from}, {"Date", c.IssuedAt.In(l).Format("2 Jan 2006, 15:04")}, {"From invoice", c.InvoiceNumber},
		{"Paid by", MethodWords(c.Method, "")}} {
		d.Text(left, y, 9, row[0], false)
		d.TextRight(right, y, 10, row[1], false)
		y += 16
	}
	for _, w := range d.Wrap(ReasonWords(c.Reason)+". It is kept as credit and pays the next invoice from "+p.Business+". To have it back instead, ask them for a refund.", 9.5, false, width) {
		d.Text(left, y, 9.5, w, false)
		y += 12
	}
	y += 8
	d.Line(left, y, right, y, 0.5)
	y += 18
	d.Text(left, y, 12, "Credit", true)
	d.TextRight(right, y, 12, Naira(c.AmountKobo), true)
	foot(d, c.Link, "credit note", "Credit note "+c.Number, p.Now)
}

// head draws the business, its address, the document's kind, number and
// when it was issued; it answers where the body starts.
func head(d *pdf.Doc, p Paper, kind, number, issued string, voided bool) float64 {
	const left, right = 36.0, pdf.A5Width - 36.0
	y := 54.0
	for _, l := range d.Wrap(p.Business, 16, true, right-left-140) {
		d.Text(left, y, 16, l, true)
		y += 20
	}
	if p.Address != "" {
		for _, l := range d.Wrap(p.Address, 9, false, right-left-140) {
			d.Text(left, y, 9, l, false)
			y += 12
		}
	}
	d.Text(left, y, 10, kind, false)
	d.TextRight(right, 54, 12, number, true)
	d.TextRight(right, 70, 9, issued, false)
	if voided {
		d.Gray(0.35)
		d.TextRight(right, 88, 14, "VOIDED", true)
		d.Gray(0)
	}
	y += 14
	d.Line(left, y, right, y, 0.8)
	return y + 24
}

// lines draws what was paid for; it answers where it ended.
func lines(d *pdf.Doc, ls []Line, y, left, right, width float64) float64 {
	shown := 0
	for _, l := range ls {
		if y > pdf.A5Height-190 {
			d.Text(left, y, 9, fmt.Sprintf("… and %d more lines", len(ls)-shown), false)
			y += 12
			break
		}
		ws := d.Wrap(l.Description, 9, false, width-110)
		if len(ws) == 0 {
			ws = []string{""}
		}
		d.Text(left, y, 9, ws[0], false)
		d.TextRight(right, y, 9, Naira(l.AmountKobo), false)
		y += 12
		for _, w := range ws[1:] {
			d.Text(left, y, 9, w, false)
			y += 12
		}
		shown++
	}
	return y + 4
}

// foot draws the QR of the check link and the footer.
func foot(d *pdf.Doc, link, what, name string, now time.Time) {
	const left, right = 36.0, pdf.A5Width - 36.0
	qy := pdf.A5Height - 136
	if link != "" {
		if code, err := qr.Encode(link, qr.M); err == nil {
			d.QR(right-96, qy, 96, code.Size, code.Black)
		}
		// Nothing voids a credit note.
		answers := "Valid or Voided"
		if what == "credit note" {
			answers = "Valid"
		}
		for i, l := range d.Wrap("Check this "+what+" at "+strings.TrimPrefix(strings.TrimPrefix(link, "https://"), "http://")+
			". It answers "+answers+", the business, the amount and the date.", 8.5, false, right-left-110) {
			d.Text(left, qy+14+float64(i)*11, 8.5, l, false)
		}
	}
	if now.IsZero() {
		now = time.Now()
	}
	d.Gray(0.4)
	d.Text(left, pdf.A5Height-30, 7.5, name+" · made "+now.In(lagos()).Format("2 Jan 2006 15:04")+" · Taskiem made this for the business", false)
	d.Gray(0)
}

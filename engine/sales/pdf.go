package sales

import (
	"fmt"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/pdf"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// An order's PDF, in the invoice's and the receipt's style (A5, the
// embedded font so the naira sign prints anywhere): the business, the
// order's reference and date, whom it is for, its lines and total, what
// was paid and is left, and the statuses it took with their times. A
// sale's "Download all" is one PDF of all its documents, a page each
// (the order, its invoices, each receipt and credit note).

// OrderPaper is what an order's PDF prints.
type OrderPaper struct {
	// Title is "Order" (the seller's) or "Purchase order" (a buyer's).
	Title     string
	Business  string
	For       string
	Reference string
	Status    string
	At        time.Time
	Lines     []Line
	TotalKobo int64
	PaidKobo  int64
	Progress  []Progress
	Now       time.Time
}

// OrderPDF draws an order alone.
func OrderPDF(p OrderPaper) ([]byte, error) {
	d, err := pdf.New(p.Title + " " + p.Reference)
	if err != nil {
		return nil, err
	}
	DrawOrder(d, p)
	return d.Bytes()
}

// statusWords are an order's statuses as its PDF prints them.
var statusWords = map[string]string{
	"received": "Placed", "placed": "Placed", "sent": "Placed", "awaiting_payment": "Waiting for payment", "paid": "Paid", "accepted": "Accepted",
	"dispatched": "Dispatched", "on_the_way": "On the way", "arrived": "Arrived", "ready": "Ready", "delivered": "Delivered",
	"completed": "Completed", "received_goods": "Received", "cancelled": "Cancelled", "declined": "Declined", "refund_due": "Refund due",
	"refunded": "Refunded", "no_show": "Did not come", "changed": "Changed", "price_changed": "Price changed", "proposed": "Proposed",
	"expired": "Expired", "offered": "Offered", "countered": "Countered", "change": "Changed", "placed_by_seller": "Placed",
}

// StatusWords is how an order's status reads ("On the way").
func StatusWords(s string) string {
	if w, ok := statusWords[s]; ok {
		return w
	}
	if s == "" {
		return ""
	}
	r := []rune(s)
	return strings.ToUpper(string(r[:1])) + strings.ReplaceAll(string(r[1:]), "_", " ")
}

// DrawOrder draws an order on d's page.
func DrawOrder(d *pdf.Doc, p OrderPaper) {
	const left, right = 36.0, pdf.A5Width - 36.0
	width := right - left
	l := lagos()
	if p.Title == "" {
		p.Title = "Order"
	}
	y := 54.0
	for _, w := range d.Wrap(p.Business, 16, true, width-140) {
		d.Text(left, y, 16, w, true)
		y += 20
	}
	d.Text(left, y, 10, p.Title, false)
	d.TextRight(right, 54, 12, p.Reference, true)
	d.TextRight(right, 70, 9, "Placed "+p.At.In(l).Format("2 Jan 2006, 15:04"), false)
	if w := StatusWords(p.Status); w != "" {
		d.Gray(0.35)
		d.TextRight(right, 88, 11, strings.ToUpper(w), true)
		d.Gray(0)
	}
	y += 14
	d.Line(left, y, right, y, 0.8)
	y += 22
	if p.For != "" {
		d.Text(left, y, 9, "For", false)
		y += 15
		for _, w := range d.Wrap(p.For, 13, true, width) {
			d.Text(left, y, 13, w, true)
			y += 16
		}
		y += 6
		d.Line(left, y, right, y, 0.5)
		y += 18
	}
	d.Text(left, y, 9, "Item", false)
	d.TextRight(right, y, 9, "Amount", false)
	y += 15
	shown := 0
	for _, ln := range p.Lines {
		if y > pdf.A5Height-190 {
			d.Text(left, y, 9, fmt.Sprintf("… and %d more lines", len(p.Lines)-shown), false)
			y += 12
			break
		}
		ws := d.Wrap(ln.Text, 9.5, false, width-110)
		if len(ws) == 0 {
			ws = []string{""}
		}
		d.Text(left, y, 9.5, ws[0], false)
		d.TextRight(right, y, 9.5, receipts.Naira(ln.AmountKobo), false)
		y += 13
		for _, w := range ws[1:] {
			d.Text(left, y, 9.5, w, false)
			y += 13
		}
		shown++
	}
	y += 6
	d.Line(left+width/2, y, right, y, 0.5)
	y += 16
	d.Text(left+width/2, y, 10, "Total", true)
	d.TextRight(right, y, 10, receipts.Naira(p.TotalKobo), true)
	if p.PaidKobo > 0 {
		y += 15
		d.Text(left+width/2, y, 10, "Paid", false)
		d.TextRight(right, y, 10, receipts.Naira(p.PaidKobo), false)
		y += 15
		d.Text(left+width/2, y, 11, "Left to pay", true)
		d.TextRight(right, y, 11, receipts.Naira(max(p.TotalKobo-p.PaidKobo, 0)), true)
	}
	if len(p.Progress) > 0 {
		y += 28
		d.Text(left, y, 9, "What happened", false)
		y += 14
		for _, pr := range p.Progress {
			if y > pdf.A5Height-50 {
				break
			}
			d.Text(left, y, 9.5, StatusWords(pr.Status), false)
			d.TextRight(right, y, 9.5, pr.At.In(l).Format("2 Jan 2006, 15:04"), false)
			y += 13
		}
	}
	now := p.Now
	if now.IsZero() {
		now = time.Now()
	}
	d.Gray(0.4)
	d.Text(left, pdf.A5Height-30, 7.5, p.Title+" "+p.Reference+" · made "+now.In(l).Format("2 Jan 2006 15:04")+" · Taskiem", false)
	d.Gray(0)
}

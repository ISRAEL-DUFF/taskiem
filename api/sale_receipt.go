package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/pdf"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/stock"
)

// A sale's receipt (docs/spec/counter.md §7; C2): what was sold, for how
// much, how it was paid and who sold it. It is shown after Sold, is a PDF
// in the narrow shape of a till roll, and is at a link of its own, signed
// for that sale alone, which the seller sends to a buyer who wants one. No
// receipt is forced on a sale, and the buyer's number is kept nowhere but
// in the message sent to it (sealed, as every message to a customer is).

// saleReceiptLinkDays is how long a receipt's link works after the sale:
// long enough to be sent and looked at again, not for ever.
const saleReceiptLinkDays = 90

// saleReceiptLine is a line of a receipt.
type saleReceiptLine struct {
	Item      string `json:"item"`
	Quantity  int64  `json:"quantity"`
	Unit      string `json:"unit,omitempty"`
	PriceKobo int64  `json:"price_kobo"`
	LineKobo  int64  `json:"line_kobo"`
}

// saleReceipt is a sale's receipt.
type saleReceipt struct {
	Business  string            `json:"business"`
	Reference string            `json:"reference"`
	SoldAt    time.Time         `json:"sold_at"`
	Lines     []saleReceiptLine `json:"lines"`
	Amount    int64             `json:"amount_kobo"`
	PaidHow   string            `json:"paid_how"`
	// Paid says where the money is: paid (cash, or its money came in),
	// waiting (a transfer or the terminal, not seen yet) or credit (owed).
	Paid     string `json:"paid"`
	Tendered *int64 `json:"tendered_kobo,omitempty"`
	Change   *int64 `json:"change_kobo,omitempty"`
	// SoldBy is the seller by name, when they have one.
	SoldBy string `json:"sold_by,omitempty"`
}

// saleReceiptOf is sale x's receipt, sold by business.
func saleReceiptOf(business, soldBy string, x stock.CounterSale) saleReceipt {
	rc := saleReceipt{Business: business, Reference: x.Reference, SoldAt: x.SoldAt, Amount: x.AmountKobo, PaidHow: x.PaidHow, SoldBy: soldBy, Paid: "paid"}
	switch x.Status {
	case "waiting":
		rc.Paid = "waiting"
	case stock.Credit:
		rc.Paid = "credit"
	}
	for _, l := range x.Lines {
		rc.Lines = append(rc.Lines, saleReceiptLine{Item: l.Item, Quantity: l.Quantity, Unit: l.Unit, PriceKobo: l.PriceKobo, LineKobo: l.LineKobo})
	}
	if x.TenderedKobo != nil {
		t, change := *x.TenderedKobo, *x.TenderedKobo-x.AmountKobo
		rc.Tendered, rc.Change = &t, &change
	}
	return rc
}

// saleHowWords is how a sale was paid, as its receipt says it.
func saleHowWords(how string) string {
	switch how {
	case stock.Cash:
		return "Cash"
	case stock.Transfer:
		return "Transfer"
	case stock.POS:
		return "Card, on the terminal"
	case stock.Credit:
		return "On credit"
	}
	return how
}

// salePaidWords say where a sale's money is, for a receipt.
func salePaidWords(rc saleReceipt) string {
	switch rc.Paid {
	case "waiting":
		return "Waiting for the money"
	case "credit":
		return "To be paid"
	}
	return "Paid"
}

// saleReceiptTx reads sale id's receipt in tenant's scope. A sale undone
// has none.
func (s *Server) saleReceiptTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (saleReceipt, error) {
	x, err := stock.SaleTx(ctx, tx, tenant, id)
	if err != nil {
		return saleReceipt{}, err
	}
	if x.UndoneAt != nil {
		return saleReceipt{}, pgx.ErrNoRows
	}
	var business string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(name, ''), 'A business on Taskiem') FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
		return saleReceipt{}, err
	}
	by := ""
	if strings.HasPrefix(x.Actor, "user:") {
		by = matching.ActorName(ctx, tx, tenant, x.Actor)
		if strings.HasPrefix(by, "user:") {
			by = ""
		}
	}
	return saleReceiptOf(business, by, x), nil
}

// saleReceiptToken is the link's token for a sale's receipt: the business
// and the sale, signed.
func (s *Server) saleReceiptToken(tenant, id uuid.UUID) string {
	key := s.chatSigner().Key
	if len(key) < 32 {
		return ""
	}
	body := append(tenant[:], id[:]...)
	m := hmac.New(sha256.New, key)
	m.Write([]byte("sale-receipt:"))
	m.Write(body)
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil)[:16])
}

// saleReceiptURL is the link to a sale's receipt page; "" without a public
// address or a key to sign it with.
func (s *Server) saleReceiptURL(tenant, id uuid.UUID) string {
	tok := s.saleReceiptToken(tenant, id)
	if tok == "" || s.PublicURL == "" {
		return ""
	}
	return strings.TrimRight(s.PublicURL, "/") + "/receipt/" + tok
}

// saleFromReceiptToken reads a receipt link's token: the business and the
// sale, when its signature holds.
func (s *Server) saleFromReceiptToken(tok string) (tenant, id uuid.UUID, ok bool) {
	body, mac, found := strings.Cut(tok, ".")
	if !found {
		return uuid.Nil, uuid.Nil, false
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(body)
	if err != nil || len(b) != 32 {
		return uuid.Nil, uuid.Nil, false
	}
	copy(tenant[:], b[:16])
	copy(id[:], b[16:])
	want := s.saleReceiptToken(tenant, id)
	if want == "" || subtle.ConstantTimeCompare([]byte(want), []byte(body+"."+mac)) != 1 {
		return uuid.Nil, uuid.Nil, false
	}
	return tenant, id, true
}

// saleIDParam reads {id} as a sale's id; not found otherwise.
func saleIDParam(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return uuid.Nil, false
	}
	return id, true
}

// getSaleReceipt is GET /v1/stock/sales/{id}/receipt: the receipt, and
// the link to send it by.
func (s *Server) getSaleReceipt(w http.ResponseWriter, r *http.Request) {
	id, ok := saleIDParam(w, r)
	if !ok {
		return
	}
	p := principalFrom(r.Context())
	var rc saleReceipt
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		rc, err = s.saleReceiptTx(r.Context(), tx, p.TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"receipt": rc, "url": s.saleReceiptURL(p.TenantID, id)})
}

// getSaleReceiptPDF is GET /v1/stock/sales/{id}/receipt/pdf.
func (s *Server) getSaleReceiptPDF(w http.ResponseWriter, r *http.Request) {
	id, ok := saleIDParam(w, r)
	if !ok {
		return
	}
	var rc saleReceipt
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		rc, err = s.saleReceiptTx(r.Context(), tx, principalFrom(r.Context()).TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeSaleReceiptPDF(w, r, rc)
}

// publicSaleReceiptOf reads the receipt a signed link names, for anyone:
// while the sale stands, for saleReceiptLinkDays after it.
func (s *Server) publicSaleReceiptOf(w http.ResponseWriter, r *http.Request) (saleReceipt, string, bool) {
	tok := chi.URLParam(r, "token")
	tenant, id, ok := s.saleFromReceiptToken(tok)
	if !ok {
		writeErr(w, http.StatusNotFound, "not found")
		return saleReceipt{}, "", false
	}
	if !s.limiter("sale-receipt:"+clientIP(r), time.Minute, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "slow down")
		return saleReceipt{}, "", false
	}
	var rc saleReceipt
	err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		rc, err = s.saleReceiptTx(r.Context(), tx, tenant, id)
		return err
	})
	if err == nil && time.Since(rc.SoldAt) > saleReceiptLinkDays*24*time.Hour {
		err = pgx.ErrNoRows
	}
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not found")
		return saleReceipt{}, "", false
	}
	if err != nil {
		s.fail(w, r, err)
		return saleReceipt{}, "", false
	}
	return rc, tok, true
}

// publicSaleReceipt is GET /v1/sale-receipts/{token}: a receipt by its
// signed link, with no session. It answers the receipt and nothing else of
// the business's.
func (s *Server) publicSaleReceipt(w http.ResponseWriter, r *http.Request) {
	rc, tok, ok := s.publicSaleReceiptOf(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"receipt": rc, "pdf": "/v1/sale-receipts/" + tok + "/pdf"})
}

// publicSaleReceiptPDF is GET /v1/sale-receipts/{token}/pdf.
func (s *Server) publicSaleReceiptPDF(w http.ResponseWriter, r *http.Request) {
	rc, _, ok := s.publicSaleReceiptOf(w, r)
	if !ok {
		return
	}
	s.writeSaleReceiptPDF(w, r, rc)
}

func (s *Server) writeSaleReceiptPDF(w http.ResponseWriter, r *http.Request, rc saleReceipt) {
	out, err := renderSaleReceipt(rc)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="receipt-`+rc.Reference+`.pdf"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(out)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out) //nolint:gosec // a PDF made here from the sale's own record, sent as application/pdf with nosniff
}

// SaleReceiptPDF draws a receipt (for tests of its shape).
func SaleReceiptPDF(business string, x stock.CounterSale) ([]byte, error) {
	return renderSaleReceipt(saleReceiptOf(business, "", x))
}

// tillWidth is a till roll's width in points: 80 mm.
const tillWidth = 226.77

// renderSaleReceipt draws a sale's receipt in the narrow shape of a till
// roll: one page 80 mm wide, as long as the sale needs.
func renderSaleReceipt(rc saleReceipt) ([]byte, error) {
	// Measured first with a throwaway document, so the page is as long as
	// its lines and no longer.
	draw := func(d *pdf.Doc) float64 {
		const left, right = 14.0, tillWidth - 14.0
		width := right - left
		y := 26.0
		for _, l := range d.Wrap(rc.Business, 12, true, width) {
			d.TextCenter(tillWidth/2, y, 12, l, true)
			y += 15
		}
		d.TextCenter(tillWidth/2, y, 8, "Receipt "+rc.Reference, false)
		y += 11
		d.TextCenter(tillWidth/2, y, 8, rc.SoldAt.In(lagosTZ).Format("2 Jan 2006, 15:04"), false)
		y += 10
		d.Line(left, y, right, y, 0.5)
		y += 14
		for _, l := range rc.Lines {
			name := l.Item
			for i, part := range d.Wrap(name, 9, false, width-62) {
				d.Text(left, y, 9, part, false)
				if i == 0 {
					d.TextRight(right, y, 9, invoicing.Naira(l.LineKobo), false)
				}
				y += 11
			}
			d.Gray(0.35)
			d.Text(left, y, 7.5, fmt.Sprintf("%d × %s", l.Quantity, invoicing.Naira(l.PriceKobo)), false)
			d.Gray(0)
			y += 12
		}
		d.Line(left, y-4, right, y-4, 0.5)
		y += 10
		d.Text(left, y, 11, "Total", true)
		d.TextRight(right, y, 11, invoicing.Naira(rc.Amount), true)
		y += 16
		rows := [][2]string{{"Paid by", saleHowWords(rc.PaidHow)}}
		if rc.Tendered != nil && rc.Change != nil {
			rows = append(rows, [2]string{"Given", invoicing.Naira(*rc.Tendered)}, [2]string{"Change", invoicing.Naira(*rc.Change)})
		}
		rows = append(rows, [2]string{"Status", salePaidWords(rc)})
		if rc.SoldBy != "" {
			rows = append(rows, [2]string{"Sold by", rc.SoldBy})
		}
		for _, row := range rows {
			d.Text(left, y, 8.5, row[0], false)
			d.TextRight(right, y, 8.5, row[1], false)
			y += 12
		}
		y += 6
		d.Gray(0.35)
		d.TextCenter(tillWidth/2, y, 7.5, "Thank you.", false)
		d.Gray(0)
		return y + 20
	}
	probe, err := pdf.NewSized("Receipt "+rc.Reference, tillWidth, 4000)
	if err != nil {
		return nil, err
	}
	height := draw(probe)
	d, err := pdf.NewSized("Receipt "+rc.Reference, tillWidth, height)
	if err != nil {
		return nil, err
	}
	draw(d)
	return d.Bytes()
}

// saleReceiptText is the short message a receipt is sent as.
func saleReceiptText(rc saleReceipt, link string) string {
	return fmt.Sprintf("Your receipt from %s: %s, %s. %s", sender.CleanName(rc.Business), invoicing.Naira(rc.Amount), rc.SoldAt.In(lagosTZ).Format("2 Jan"), link)
}

// sendSaleReceipt is POST /v1/stock/sales/{id}/receipt/send {phone, how}:
// the receipt's link sent to a buyer who asked for it. how "sms" queues a
// text message from the business; how "whatsapp" sends nothing and answers
// a link that opens WhatsApp on the seller's own device with the message
// written, to that number. The number is checked, is kept only in the
// message queued to it (sealed), and is in the audit log masked.
func (s *Server) sendSaleReceipt(w http.ResponseWriter, r *http.Request) {
	id, ok := saleIDParam(w, r)
	if !ok {
		return
	}
	var in struct {
		Phone string `json:"phone"`
		How   string `json:"how"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.How != "sms" && in.How != "whatsapp" {
		s.fail(w, r, fmt.Errorf("%w: how is sms or whatsapp", errBadRequest))
		return
	}
	phone, err := sender.NormalisePhone(strings.TrimSpace(in.Phone), s.smsCountries())
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the phone number is a mobile number, like 0803 123 4567", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	link := s.saleReceiptURL(p.TenantID, id)
	if link == "" {
		s.fail(w, r, fmt.Errorf("%w: receipts cannot be sent from this Taskiem: it has no public address", errConflict))
		return
	}
	if in.How == "sms" && s.Messages == nil {
		s.fail(w, r, fmt.Errorf("%w: text messages are not set up on this Taskiem. Send it on WhatsApp, or copy the link", errConflict))
		return
	}
	var rc saleReceipt
	var refused error
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if rc, err = s.saleReceiptTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		if in.How == "sms" {
			// One text a sale and a number: asked again, nothing more is sent.
			_, err := s.Messages.Enqueue(r.Context(), tx, sender.Message{Tenant: p.TenantID, Channel: sender.SMS, Purpose: sender.PurposeLink, To: phone,
				SenderName: rc.Business, Text: saleReceiptText(rc, link),
				Key: fmt.Sprintf("sale-receipt:%s:%x", id, s.Messages.ContactHash(sender.SMS, phone)[:8])})
			switch {
			case errors.Is(err, sender.ErrAllowance):
				refused = fmt.Errorf("%w: this month's text messages are used up. Send it on WhatsApp, or copy the link", errConflict)
				return nil
			case errors.Is(err, sender.ErrRecipientLimit):
				refused = fmt.Errorf("%w: that number has had many messages in the last hour. Try again later, or send it on WhatsApp", errConflict)
				return nil
			case errors.Is(err, sender.ErrInvalid):
				refused = fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "sender: invalid message: "))
				return nil
			case err != nil:
				return err
			}
		}
		return auditTx(r, tx, "stock.receipt_send", rc.Reference, map[string]any{"sale_id": id, "how": in.How, "to": reach.MaskPhone(phone)})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if refused != nil {
		s.fail(w, r, refused)
		return
	}
	out := map[string]any{"sent": in.How, "to": reach.MaskPhone(phone)}
	if in.How == "whatsapp" {
		out["open"] = "https://wa.me/" + strings.TrimPrefix(phone, "+") + "?text=" + url.QueryEscape(saleReceiptText(rc, link))
	}
	writeJSON(w, http.StatusOK, out)
}

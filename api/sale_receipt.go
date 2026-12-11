package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/sender"
)

// A sale's receipt sent to a buyer's number (docs/spec/counter.md §7;
// C2). The receipt itself, its signed link, its page and its PDF are the
// Sale card's (stock_sale_card.go): this adds only the sending, for a
// counter with no share menu and a buyer who gives a number. No receipt is
// forced on a sale, and the number is kept nowhere but in the message
// queued to it (sealed, as every message to a customer is).

// saleReceiptText is the short message a receipt is sent as.
func saleReceiptText(business string, amountKobo int64, when, link string) string {
	return fmt.Sprintf("Your receipt from %s: %s, %s. %s", sender.CleanName(business), invoicing.Naira(amountKobo), when, link)
}

// sendSaleReceipt is POST /v1/stock/sales/{id}/receipt/send {phone, how}:
// the receipt's link sent to a buyer who asked for it. how "sms" queues a
// text message from the business; how "whatsapp" sends nothing and answers
// a link that opens WhatsApp on the seller's own device with the message
// written, to that number. The number is checked, is kept only in the
// message queued to it (sealed), and is in the audit log masked.
func (s *Server) sendSaleReceipt(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such sale")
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
	x, err := s.Stock.GetSale(r.Context(), p.TenantID, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && x.UndoneAt != nil) {
		writeErr(w, http.StatusNotFound, "no such sale")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	link := s.saleReceiptURL(p.TenantID, id)
	if link == "" {
		s.fail(w, r, fmt.Errorf("%w: receipts cannot be sent from this Taskiem: it has no public address", errConflict))
		return
	}
	if in.How == "sms" && s.Messages == nil {
		s.fail(w, r, fmt.Errorf("%w: text messages are not set up on this Taskiem. Send it on WhatsApp, or copy the link", errConflict))
		return
	}
	var text string
	var refused error
	if err := s.tx(r, func(tx pgx.Tx) error {
		var business string
		if err := tx.QueryRow(r.Context(), `SELECT COALESCE(NULLIF(name, ''), 'A business on Taskiem') FROM tenants WHERE id = $1`, p.TenantID).Scan(&business); err != nil {
			return err
		}
		text = saleReceiptText(business, x.AmountKobo, x.SoldAt.In(lagosTZ).Format("2 Jan"), link)
		if in.How == "sms" {
			// One text a sale and a number: asked again, nothing more is sent.
			_, err := s.Messages.Enqueue(r.Context(), tx, sender.Message{Tenant: p.TenantID, Channel: sender.SMS, Purpose: sender.PurposeLink, To: phone,
				SenderName: business, Text: text, Key: fmt.Sprintf("sale-receipt:%s:%x", id, s.Messages.ContactHash(sender.SMS, phone)[:8])})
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
		return auditTx(r, tx, "stock.receipt_send", x.Reference, map[string]any{"sale_id": id, "how": in.How, "to": reach.MaskPhone(phone)})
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
		out["open"] = "https://wa.me/" + strings.TrimPrefix(phone, "+") + "?text=" + url.QueryEscape(text)
	}
	writeJSON(w, http.StatusOK, out)
}

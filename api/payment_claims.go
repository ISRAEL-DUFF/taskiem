package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/matching"
)

// Confirming a payment made outside Taskiem (docs/spec/business-links.md
// §6.2, §6.3; docs/spec/invoices-and-money-log.md §6.10). A linked business
// says it paid a bill some other way (POST /v1/bills/{id}/declare), or a
// person says so of their invoice in their chat with the business (POST
// /v1/me/chats/{id}/invoices/{invoice}/declare, "I paid another way"):
// the seller keeps it as a claim on its invoice (payment_claims), shown
// as a "Paid, they say" card in the chat and under "They say they paid"
// on the invoice. Nothing counts until the seller confirms it:
//
//   - POST /v1/invoices/{id}/claims/{claim}/confirm {amount_kobo, how,
//     paid_on, entry_id?, same_entry_id?, apart?}: counted through matching
//     (money already waiting in To match, entry_id, or a new money log
//     entry), or closed with a payment counted already (same_entry_id),
//     counting nothing. Where one of those could be it and the request
//     says none (nor apart), it is refused (409), so nothing counts twice.
//     A school's at or above its cash threshold waits for a second person
//     (202 needs_approval). So paid_kobo, the
//     receipt, the buyer's bill, the sales lists and the money log follow;
//     once per claim (confirming it again answers it as it was);
//   - POST /v1/invoices/{id}/claims/{claim}/decline {words}: not received,
//     nothing counted, the words sent to them in the chat; it may still be
//     confirmed later.
//
// GET /v1/invoices/{id}/claims lists an invoice's claims, each still open
// with the money in To match that could be it (waiting; never matched by
// itself). Confirming and declining need invoice.manage, as every route
// that changes an invoice does.

func (s *Server) paymentClaimRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/invoices/{id}/claims", s.listPaymentClaims)
	r.With(read).Get("/invoices/{id}/claims/{claim}", s.getPaymentClaim)
	r.With(manage, s.tenantWide).Post("/invoices/{id}/claims/{claim}/confirm", s.confirmPaymentClaim)
	r.With(manage, s.tenantWide).Post("/invoices/{id}/claims/{claim}/decline", s.declinePaymentClaim)
}

// claimFrom fills in who said a person's claim: the invoice's customer,
// masked as the invoice's own name is unless revealed.
func claimFrom(c *matching.PaidClaim, x invoicing.Invoice, reveal bool) {
	if c.Source != matching.ClaimFromPerson {
		return
	}
	c.From = x.Customer.Name
	if !reveal {
		c.From = maskName(c.From)
	}
}

// claimsOfTx reads an invoice's claims (one, when id is set), with the
// money that could be each one still to confirm.
func (s *Server) claimsOfTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ref string, id *uuid.UUID, reveal bool) (invoicing.Invoice, []matching.PaidClaim, error) {
	x, err := s.Invoices.Get(ctx, tx, tenant, ref)
	if err != nil {
		return x, nil, invoiceErr(err)
	}
	var list []matching.PaidClaim
	if id != nil {
		c, err := matching.PaidClaimTx(ctx, tx, tenant, *id, &x.ID, false)
		if err != nil {
			return x, nil, invoiceErr(err)
		}
		list = []matching.PaidClaim{c}
	} else if list, err = matching.PaidClaimsOfTx(ctx, tx, tenant, x.ID); err != nil {
		return x, nil, err
	}
	m := s.matcher()
	for i := range list {
		c := &list[i]
		claimFrom(c, x, true) // the payer's name is compared whole
		if c.Status != matching.ClaimConfirmed && x.Status != "void" {
			if c.Waiting, err = m.WaitingFor(ctx, tx, tenant, *c); err != nil {
				return x, nil, err
			}
			if c.Counted, err = m.CountedFor(ctx, tx, tenant, *c, nil); err != nil {
				return x, nil, err
			}
		}
		claimFrom(c, x, reveal)
	}
	return x, list, nil
}

func claimParam(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "claim"))
	if err != nil {
		return uuid.Nil, pgx.ErrNoRows
	}
	return id, nil
}

// listPaymentClaims is GET /v1/invoices/{id}/claims.
func (s *Server) listPaymentClaims(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	p := principalFrom(r.Context())
	var list []matching.PaidClaim
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		_, list, err = s.claimsOfTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"), nil, reveal)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"claims": list})
}

// getPaymentClaim is GET /v1/invoices/{id}/claims/{claim}: one claim, as
// the confirm sheet opens.
func (s *Server) getPaymentClaim(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := claimParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	p := principalFrom(r.Context())
	var list []matching.PaidClaim
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		_, list, err = s.claimsOfTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"), &id, reveal)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list[0])
}

type claimConfirmIn struct {
	AmountKobo int64  `json:"amount_kobo"`
	How        string `json:"how"`
	PaidOn     string `json:"paid_on"`
	// EntryID is the money waiting in To match that it is, SameID the
	// payment counted already that it is, and Apart says it is neither.
	EntryID *uuid.UUID `json:"entry_id"`
	SameID  *uuid.UUID `json:"same_entry_id"`
	Apart   bool       `json:"apart"`
}

// confirmPaymentClaim is POST /v1/invoices/{id}/claims/{claim}/confirm.
func (s *Server) confirmPaymentClaim(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := claimParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in claimConfirmIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var paidOn time.Time
	if in.PaidOn != "" {
		if paidOn, err = time.Parse(time.RFC3339, in.PaidOn); err != nil {
			if paidOn, err = time.ParseInLocation("2006-01-02", in.PaidOn, lagos()); err != nil {
				s.fail(w, r, fmt.Errorf("%w: paid_on is a date (2026-12-15) or a time (RFC 3339)", errBadRequest))
				return
			}
			if now := time.Now(); paidOn.Format("2006-01-02") == now.In(lagos()).Format("2006-01-02") {
				paidOn = now // today: now, so the receipt says when
			} else {
				paidOn = paidOn.Add(12 * time.Hour)
			}
		}
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	m := s.matcher()
	var c matching.PaidClaim
	var fresh bool
	var after func(context.Context) error
	var held *matching.Held
	err = s.tx(r, func(tx pgx.Tx) error {
		x, err := s.Invoices.Get(ctx, tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return invoiceErr(err)
		}
		if err := auditTx(r, tx, "invoice.claim.confirm", x.Number, map[string]any{"claim": id, "amount_kobo": in.AmountKobo, "how": in.How}); err != nil {
			return err
		}
		c, fresh, after, err = m.ConfirmPaidClaimTx(ctx, tx, p.TenantID, x.ID, id, matching.ClaimConfirm{AmountKobo: in.AmountKobo, How: in.How, PaidOn: paidOn,
			Entry: in.EntryID, Same: in.SameID, Apart: in.Apart, Log: s.moneyLog()}, p.Actor())
		if errors.As(err, &held) {
			return nil // the request for a second person is kept
		}
		if err != nil {
			return err
		}
		claimFrom(&c, x, false)
		return nil
	})
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	if held != nil {
		s.matchHeld(w, r, held)
		return
	}
	if after != nil {
		if err := after(ctx); err != nil {
			s.warn("claims: after counting a claim", "err", err)
		}
	}
	if fresh {
		s.claimTold(ctx, p, c)
		if c.Same {
			s.diaryChange(ctx, p, "Said the payment they told us about on "+c.InvoiceNumber+" was counted already")
		} else {
			s.diaryChange(ctx, p, fmt.Sprintf("Counted %s on %s, paid outside Taskiem", naira(*c.CountedKobo), c.InvoiceNumber))
		}
	}
	writeJSON(w, http.StatusOK, c)
}

type claimDeclineIn struct {
	Words string `json:"words"`
}

// declineWords are the words sent when the seller says nothing of its own.
func declineWords(c matching.PaidClaim) string {
	return fmt.Sprintf("We haven't received %s for %s yet. Please send the transfer receipt.", naira(c.AmountKobo), c.InvoiceNumber)
}

// declinePaymentClaim is POST /v1/invoices/{id}/claims/{claim}/decline.
func (s *Server) declinePaymentClaim(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := claimParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in claimDeclineIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Words = strings.TrimSpace(in.Words)
	if len([]rune(in.Words)) > 1000 {
		s.fail(w, r, fmt.Errorf("%w: the words are up to 1,000 characters", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	var c matching.PaidClaim
	var fresh bool
	err = s.tx(r, func(tx pgx.Tx) error {
		x, err := s.Invoices.Get(ctx, tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return invoiceErr(err)
		}
		if c, err = matching.PaidClaimTx(ctx, tx, p.TenantID, id, &x.ID, false); err != nil {
			return invoiceErr(err)
		}
		if in.Words == "" {
			in.Words = declineWords(c)
		}
		if err := auditTx(r, tx, "invoice.claim.decline", x.Number, map[string]any{"claim": id}); err != nil {
			return err
		}
		c, fresh, err = matching.DeclinePaidClaimTx(ctx, tx, p.TenantID, x.ID, id, in.Words, p.Actor(), time.Now())
		if err != nil {
			return err
		}
		claimFrom(&c, x, false)
		return nil
	})
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	told := true
	if fresh {
		told = s.claimDeclineSent(ctx, p, c, in.Words)
		s.claimTold(ctx, p, c)
	}
	writeJSON(w, http.StatusOK, map[string]any{"claim": c, "told": told})
}

// claimDeclineSent sends the seller's words to whoever said they paid: a
// message in the linked chat, quoting the claim's card, or in the
// person's chat with the business. False when it could not be sent.
func (s *Server) claimDeclineSent(ctx context.Context, p *Principal, c matching.PaidClaim, words string) bool {
	switch {
	case c.Source == matching.ClaimFromLink && c.LinkID != nil:
		reply := c.ID
		if _, err := s.sendLink(ctx, p, *c.LinkID, words, links.SendOpts{ReplyTo: &reply}); err != nil {
			s.warn("claims: telling the buyer it did not come", "err", err)
			return false
		}
	case c.ThreadID != nil:
		sender := ""
		if p.UserID != uuid.Nil {
			_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
				var name string
				err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, p.UserID).Scan(&name)
				sender = firstWord(name)
				return err
			})
		}
		if _, _, err := s.sendCustomer(ctx, p.TenantID, c.ThreadID.String(), customerSend{Text: words, ClientID: "claim-no:" + c.ID.String(),
			SenderID: p.Actor(), SenderName: sender, Line: lineApp}); err != nil {
			s.warn("claims: telling the customer it did not come", "err", err)
			return false
		}
	default:
		return false
	}
	return true
}

// claimTold tells a linked buyer's chat where its claim stands: both
// sides' cards of it say so, and, counted, the seller's chat has a line
// of what it did. A person's card is read as it stands (liveCardsTx).
func (s *Server) claimTold(ctx context.Context, p *Principal, c matching.PaidClaim) {
	if c.Source != matching.ClaimFromLink || c.LinkID == nil {
		return
	}
	card := links.ClaimCard{ID: c.ID.String(), Status: c.Status, AmountKobo: c.AmountKobo, How: c.How, At: c.DecidedAt, By: c.DecidedByName}
	if c.Status == matching.ClaimConfirmed {
		left := c.LeftKobo
		card.CountedKobo, card.LeftKobo = c.CountedKobo, &left
		if c.CountedHow != "" {
			card.How = c.CountedHow
		}
	}
	err := db.InTenantTx(context.WithoutCancel(ctx), s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		if c.Status == matching.ClaimConfirmed {
			name := ""
			if p.UserID != uuid.Nil {
				_ = tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, p.UserID).Scan(&name)
			}
			line := fmt.Sprintf("You counted %s on %s · %s left", naira(*c.CountedKobo), c.InvoiceNumber, naira(c.LeftKobo))
			switch {
			case c.Same:
				line = fmt.Sprintf("You said their %s on %s was counted already · %s left", naira(c.AmountKobo), c.InvoiceNumber, naira(c.LeftKobo))
			case c.LeftKobo == 0:
				line = fmt.Sprintf("You counted %s on %s · paid in full", naira(*c.CountedKobo), c.InvoiceNumber)
			}
			if _, err := links.DiaryTx(ctx, tx, p.TenantID, *c.LinkID, line, links.Sender{ID: p.Actor(), FirstName: firstWord(name)}); err != nil {
				return err
			}
		}
		return links.ClaimCardsTx(ctx, tx, p.TenantID, *c.LinkID, card, links.Actor{Type: p.ActorType(), ID: p.Actor()})
	})
	if err != nil {
		s.warn("claims: the cards of a claim", "err", err)
	}
}

// --- a person: "I paid another way" ---

type personDeclareIn struct {
	AmountKobo int64  `json:"amount_kobo"`
	How        string `json:"how"`
	Note       string `json:"note"`
	ClientID   string `json:"client_id"`
}

// declarePersonPaid is POST /v1/me/chats/{id}/invoices/{invoice}/declare:
// the person says they paid their invoice another way (transfer, cash or
// other, with a note). A "Paid, they say" card goes into both copies of
// their chat, the business's with Confirm and I didn't get it; nothing is
// counted until the business confirms it. A client_id sent again answers
// the first.
func (s *Server) declarePersonPaid(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var in personDeclareIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	switch {
	case in.AmountKobo <= 0:
		s.personFail(w, r, customerSendErr{http.StatusBadRequest, "Say how much you paid."})
		return
	case !matching.ClaimHow(in.How):
		s.personFail(w, r, customerSendErr{http.StatusBadRequest, "Say how you paid: transfer, cash or other."})
		return
	case len([]rune(in.Note)) > 500:
		s.personFail(w, r, customerSendErr{http.StatusBadRequest, "The note is up to 500 characters."})
		return
	case len(in.ClientID) > 80:
		s.personFail(w, r, customerSendErr{http.StatusBadRequest, "client_id is up to 80 characters."})
		return
	}
	invoice := chi.URLParam(r, "invoice")
	amount := in.AmountKobo
	card := &customerCard{Type: "claim", InvoiceID: invoice, Title: "Paid, they say", TotalKobo: &amount}
	m, fresh, err := s.personSendWith(r.Context(), person, chi.URLParam(r, "id"), "", in.ClientID, nil, card, nil,
		func(tx pgx.Tx, tenant, thread, message uuid.UUID) error {
			x, err := s.customerInvoiceTx(r.Context(), tx, personChat{Business: tenant}, person, invoice)
			if err != nil {
				return err
			}
			if !x.Payable() || x.DueKobo <= 0 {
				return customerSendErr{http.StatusConflict, "Nothing is left to pay on this invoice."}
			}
			if err := matching.AddPaidClaimTx(r.Context(), tx, tenant, matching.PaidClaim{ID: message, InvoiceID: x.ID, Source: matching.ClaimFromPerson,
				PersonID: &person, ThreadID: &thread, AmountKobo: amount, How: in.How, Note: in.Note}); err != nil {
				return err
			}
			card.InvoiceID, card.Reference, card.Line = x.ID.String(), x.Number, in.Note
			card.Claim = &claimCardView{ID: message.String(), Status: matching.ClaimOpen, AmountKobo: amount, How: in.How, Note: in.Note,
				InvoiceID: x.ID.String(), InvoiceNumber: x.Number}
			return nil
		})
	if err != nil {
		s.personFail(w, r, doorErr(err))
		return
	}
	code := http.StatusCreated
	if !fresh {
		code = http.StatusOK
	}
	writeJSON(w, code, m)
}

// claimCardView is a claim on its card in a person's chat with the
// business (both copies), as it stands now (liveCardsTx): By, who
// confirmed it, on the business's side only.
type claimCardView struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	AmountKobo    int64      `json:"amount_kobo"`
	How           string     `json:"how"`
	Note          string     `json:"note,omitempty"`
	InvoiceID     string     `json:"invoice_id"`
	InvoiceNumber string     `json:"invoice_number"`
	CountedKobo   *int64     `json:"counted_kobo,omitempty"`
	LeftKobo      *int64     `json:"left_kobo,omitempty"`
	By            string     `json:"by,omitempty"`
	At            *time.Time `json:"at,omitempty"`
	ReceiptNumber string     `json:"receipt_number,omitempty"`
}

// liveClaimsTx sets claim cards as their claims stand, in the business's
// scope; person: the person's copy (no member named).
func liveClaimsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, cards []*customerCard, person bool) error {
	var ids []uuid.UUID
	for _, c := range cards {
		if c != nil && c.Type == "claim" && c.Claim != nil {
			if id, err := uuid.Parse(c.Claim.ID); err == nil {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	got, err := matching.PaidClaimsTx(ctx, tx, tenant, ids)
	if err != nil {
		return err
	}
	for _, c := range cards {
		if c == nil || c.Type != "claim" || c.Claim == nil {
			continue
		}
		id, _ := uuid.Parse(c.Claim.ID)
		x, ok := got[id]
		if !ok {
			continue
		}
		left := x.LeftKobo
		c.Status, c.Claim.Status, c.Claim.CountedKobo, c.Claim.LeftKobo, c.Claim.At, c.Claim.ReceiptNumber = x.Status, x.Status, x.CountedKobo, &left, x.DecidedAt, x.ReceiptNumber
		if x.CountedHow != "" {
			c.Claim.How = x.CountedHow
		}
		c.Claim.By = ""
		if !person {
			c.Claim.By = x.DecidedByName
		}
	}
	return nil
}

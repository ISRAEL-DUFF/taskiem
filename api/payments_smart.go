package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/saved"
)

// A payment to a Smarto (docs/spec/saved-smart-objects.md §6.3): its card
// says which account was taken ("Adeyemi · GTB ••6789"); Change lists the
// Smarto's other accounts and prepares the payment to the one chosen, the
// first let go. Every check of a payment is made again for the new one.

// smartPaymentTx is a prepared payment taken from a Smarto, which the
// person may change: who prepared it, or an owner.
func (s *Server) smartPaymentTx(r *http.Request, tx pgx.Tx, id uuid.UUID) (payment, error) {
	p := principalFrom(r.Context())
	owner := isOwnerOf(p)
	x, err := scanPayment(tx.QueryRow(r.Context(), `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND (NOT personal OR $2)`, id, owner))
	if err != nil {
		return x, err
	}
	if !owner && x.PreparedBy != p.Actor() {
		return x, refusePay(http.StatusForbidden, "not_yours", "Only who prepared this payment, or an owner, changes it.")
	}
	if x.Smart == nil {
		return x, refusePay(http.StatusConflict, "not_smart", "This payment's account was not taken from a group of saved things.")
	}
	if x.Kind == "bill" {
		// A purchase's number is changed by buying for another: Change
		// offers bank accounts.
		return x, refusePay(http.StatusConflict, "not_smart", "A purchase's number is not changed here: cancel it and buy for the other one.")
	}
	return x, nil
}

// paymentOwner is whose saved things a payment's Smarto is.
func paymentOwner(r *http.Request, x payment) savedOwner {
	p := principalFrom(r.Context())
	if x.Personal {
		return savedOwner{person: p.UserID, by: p.UserID}
	}
	return savedOwner{tenant: p.TenantID, by: p.UserID}
}

// paymentChoices is GET /v1/payments/{id}/choices: the accounts of the
// Smarto a payment's account was taken from, masked, the one taken said.
func (s *Server) paymentChoices(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var x payment
	if err := s.tx(r, func(tx pgx.Tx) error {
		x, err = s.smartPaymentTx(r, tx, id)
		return err
	}); err != nil {
		s.payFail(w, r, err)
		return
	}
	choices := []map[string]any{}
	o := paymentOwner(r, x)
	if err := s.savedTx(r.Context(), o, func(tx pgx.Tx) error {
		ps, err := partsOfTx(r.Context(), tx, []uuid.UUID{x.Smart.ID})
		for _, p := range ps[x.Smart.ID] {
			if p.view.Kind != saved.KindBankAccount {
				continue
			}
			choices = append(choices, map[string]any{"part": p.view, "taken": x.SavedID != nil && *x.SavedID == p.view.ID})
		}
		return err
	}); err != nil {
		s.payFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"smart": x.Smart, "choices": choices})
}

// changePaymentPart is POST /v1/payments/{id}/change {saved_id}: the
// payment, not sent yet, goes to another account of its Smarto instead:
// prepared again (the bank's name, the warnings, the fee), the first let
// go and its card moved to the new one.
func (s *Server) changePaymentPart(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var body struct {
		SavedID uuid.UUID `json:"saved_id"`
	}
	if err := decodeBody(r, &body); err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	owner := isOwnerOf(p)
	var was payment
	if err := s.tx(r, func(tx pgx.Tx) error {
		was, err = s.smartPaymentTx(r, tx, id)
		if err != nil {
			return err
		}
		if was.Status != "prepared" {
			return refusePay(http.StatusConflict, "not_prepared", "Only a payment not sent yet goes to another account.")
		}
		return nil
	}); err != nil {
		s.payFail(w, r, err)
		return
	}
	if was.SavedID != nil && *was.SavedID == body.SavedID {
		writeJSON(w, http.StatusOK, map[string]any{"payment": was})
		return
	}
	smart := was.Smart.ID
	in := payIn{SavedID: &body.SavedID, smartOf: &smart, Mine: was.Personal, AmountKobo: was.AmountKobo, Purpose: was.Purpose,
		PurposeNote: was.PurposeNote, Note: was.Note, From: was.StartedFrom, TellPayee: &was.TellPayee, SendReceipt: was.SendReceipt,
		Where: deref(was.diaryWhere), OrderReference: deref(was.RefundOrder)}
	if in.From == "workflow" {
		in.From = "tools"
	}
	x, err := s.preparePayment(ctx, p.TenantID, p.UserID, owner, in, p.Actor())
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	var cardText string
	if err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', reason = 'changed', finished_at = now() WHERE id = $1 AND status = 'prepared'`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// Confirmed meanwhile: the new one goes instead.
			if _, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', reason = 'changed', finished_at = now() WHERE id = $1`, x.ID); err != nil {
				return err
			}
			return refusePay(http.StatusConflict, "not_prepared", "It was confirmed meanwhile: it goes to the account it was confirmed for.")
		}
		if err := voicePaymentReplacedTx(ctx, tx, id, &x, false); err != nil {
			return err
		}
		// The card follows the new payment, its words written again for
		// the account now taken, in the language its reader is spoken to in.
		rows, err := tx.Query(ctx, `SELECT id, user_id FROM chat_history WHERE payment_id = $1 AND kind = 'pay_ready'`, id)
		if err != nil {
			return err
		}
		type card struct{ id, user uuid.UUID }
		cards, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (card, error) {
			var c card
			return c, r.Scan(&c.id, &c.user)
		})
		if err != nil {
			return err
		}
		for _, cd := range cards {
			c := &chat{ch: &webChannel{s: s, tenant: p.TenantID}, addr: webAddr(cd.user), p: p, tenant: tenantRef{ID: p.TenantID}}
			c.lang = s.chooseLang(ctx, p.TenantID, c.addr, "")
			words := s.payReadyWords(c, x)
			if cd.user == p.UserID {
				cardText = words
			}
			env, err := s.sealMemberText(ctx, tx, p.TenantID, cd.user, words)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE chat_history SET payment_id = $2, body = $3 WHERE id = $1`, cd.id, x.ID, env); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE chat_history SET payment_id = $2 WHERE payment_id = $1`, id, x.ID); err != nil {
			return err
		}
		if x.WillWait, err = payNeedsTx(ctx, tx, p, isOwnerOf(p), x); err != nil {
			return err
		}
		return auditTx(r, tx, "payment.prepare", x.ID.String(), map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "changed_from": id})
	}); err != nil {
		s.payFail(w, r, err)
		return
	}
	out := map[string]any{"payment": x}
	if cardText != "" {
		out["card_text"] = cardText
	}
	writeJSON(w, http.StatusOK, out)
}

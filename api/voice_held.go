package api

// Held by voice (docs/spec/voice.md D12, §7): what would message someone
// else is held. An invoice is made at once, as said, and only its sending
// waits for Send (or Send all checked, for a day's held messages at
// once); Don't send keeps it, unsent. Other held commands (a debt
// reminder, an order to a rider) wait whole, and Send reads them again
// with the person's Yes.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
)

// voiceHeldLine says what a held command made: "Invoice INV-0012, Ada,
// ₦25,000: made, not sent".
func (s *Server) voiceHeldLine(ctx context.Context, tenant uuid.UUID, kind string, id uuid.UUID) string {
	if kind != "invoice" {
		return "Made, not sent yet"
	}
	var x invoicing.Invoice
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		x, err = s.Invoices.Get(ctx, tx, tenant, id.String())
		return err
	})
	if err != nil {
		return "Invoice made, not sent yet"
	}
	return fmt.Sprintf("Invoice %s, %s, %s: made, not sent", x.Number, x.Customer.Name, invoicing.Naira(x.TotalKobo))
}

// voiceSendMade sends the message a held command's record waits with,
// and marks the command sent. ok is false when it made nothing to send
// (it waits whole: Send reads it again). The command is claimed first
// (held to sending), so two Sends never send it twice; it is sent only
// when who said it may still send invoices, and goes back to held when
// the sending fails.
func (s *Server) voiceSendMade(r *http.Request, id uuid.UUID) (ok bool, err error) {
	p := principalFrom(r.Context())
	var invoice uuid.UUID
	claim := uuid.New()
	err = s.tx(r, func(tx pgx.Tx) error {
		j, err := s.voiceSortable(r, tx, id, "held")
		if err != nil {
			return err
		}
		if j.madeKind != "invoice" || j.madeID == nil {
			return nil
		}
		invoice, ok = *j.madeID, true
		if !p.Can(PermInvoiceManage) {
			return fmt.Errorf("%w: your role can't send invoices: ask the owner", errForbidden)
		}
		speaker, err := s.voiceSpeaker(r.Context(), j)
		if err != nil {
			return err
		}
		if !speaker.Can(PermInvoiceManage) {
			return fmt.Errorf("%w: who said it may no longer send invoices", errForbidden)
		}
		tag, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'sending', claim = $3, claimed_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2 AND state = 'held'`, p.TenantID, id, claim)
		if err == nil && tag.RowsAffected() != 1 {
			return fmt.Errorf("%w: it changed meanwhile: look at it again", errConflict)
		}
		return err
	})
	if err != nil || !ok {
		return ok, err
	}
	// Finished even when the one who tapped goes.
	ctx := context.WithoutCancel(r.Context())
	back := func(why string) {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
			if why != "" {
				// Said where Send is, so it is seen it did not go.
				said, err := s.voiceSaidTx(ctx, tx, p.TenantID, id)
				if err != nil {
					return err
				}
				said.Question, said.Reason = why, why
				if err := s.voiceSetSaidTx(ctx, tx, p.TenantID, id, said); err != nil {
					return err
				}
			}
			_, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'held', claim = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2 AND state = 'sending' AND claim = $3`,
				p.TenantID, id, claim)
			return err
		}); err != nil {
			s.Logger.Error("voice: putting back a held command not sent", "command", id, "err", err)
		}
	}
	sent, err := s.Invoices.Send(ctx, p.TenantID, invoice.String(), p.Actor(), "voice:"+id.String())
	switch {
	case errors.Is(err, invoicing.ErrState):
		back("")
		return true, fmt.Errorf("%w: the invoice can't be sent as it is now; open it", errConflict)
	case err != nil:
		back("")
		return true, err
	}
	if went, err := s.voiceInvoiceWent(ctx, p.TenantID, id, sent); err != nil {
		back("")
		return true, err
	} else if !went {
		why := tr(lang.EN, "wa.debt.sent_nothing", "name", sent.Invoice.Customer.Name)
		if s.Invoices.Messages == nil {
			why = "Nothing went: messages to customers are not set up. Open the invoice and share its link."
		} else if sent.Invoice.Customer.Phone == "" && sent.Invoice.Customer.Email == "" {
			why = "Nothing went: Taskiem has no phone number or email for " + sent.Invoice.Customer.Name + ". Add one, then Send."
		}
		back(why)
		return true, nil
	}
	line := fmt.Sprintf("Invoice %s sent to %s", sent.Invoice.Number, sent.Invoice.Customer.Name)
	return true, db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'sent', claim = NULL, sorted_by = $3, sorted_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2 AND state = 'sending' AND claim = $4`, p.TenantID, id, p.UserID, claim)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			s.Logger.Warn("voice: a sent invoice's command was taken meanwhile", "command", id)
			return nil
		}
		if err := s.voiceSetSaidTx(ctx, tx, p.TenantID, id, voiceSaid{Line: line}); err != nil {
			return err
		}
		return auditTx(r.WithContext(ctx), tx, "voice.send", id.String(), map[string]any{"invoice": invoice.String()})
	})
}

// voiceInvoiceWent reports whether an invoice's Send reached anything: a
// message queued now, or by an earlier Send of this command that did not
// finish; a linked business sees it in its own Taskiem.
func (s *Server) voiceInvoiceWent(ctx context.Context, tenant, command uuid.UUID, sent invoicing.Sent) (bool, error) {
	if len(sent.Queued) > 0 || strings.HasPrefix(sent.Invoice.Customer.Key, "link:") {
		return true, nil
	}
	key := "invoice:" + sent.Invoice.ID.String() + ":voice:" + command.String()
	var went bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM platform_messages WHERE tenant_id = $1 AND dedup_key IN ($2 || ':sms', $2 || ':email'))
			OR EXISTS (SELECT 1 FROM whatsapp_outbox WHERE tenant_id = $1 AND dedup_key = $2 || ':chat')`, tenant, key).Scan(&went)
	})
	return went, err
}

// voiceSend is POST …/send: a held command's message sent; one that
// waits whole (or for a tap) made as said, the chat's Yes said for the
// person who taps (§7).
func (s *Server) voiceSend(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	ok, err := s.voiceSendMade(r, id)
	if err != nil && !errors.Is(err, errConflict) || ok {
		if err != nil {
			s.fail(w, r, err)
			return
		}
		got, err := s.voiceGet(r, id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
		return
	}
	s.voiceSortAndRead(w, r, "", true, "held", "waiting")
}

// voiceSendAll is POST /v1/voice/commands/send {ids}: Send all checked
// (§7), each held command's message sent in turn; what could not be sent
// is said, and the rest go.
func (s *Server) voiceSendAll(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(in.IDs) == 0 || len(in.IDs) > 100 {
		s.fail(w, r, fmt.Errorf("%w: 1 to 100 ids", errBadRequest))
		return
	}
	type result struct {
		ID    uuid.UUID     `json:"id"`
		Sent  bool          `json:"sent"`
		Error string        `json:"error,omitempty"`
		Now   *VoiceCommand `json:"command,omitempty"`
	}
	out := struct {
		Results []result `json:"results"`
		Sent    int      `json:"sent"`
	}{Results: []result{}}
	for _, id := range in.IDs {
		res := result{ID: id}
		if got, gerr := s.voiceGet(r, id); gerr == nil && got.Action == "auto.run" {
			// A run of an automation waits for its own Run (VC5, VD4),
			// never sent with the messages.
			res.Error, res.Now = "A run waits for its own Run tap.", &got
			out.Results = append(out.Results, res)
			continue
		}
		ok, err := s.voiceSendMade(r, id)
		if err == nil && !ok {
			err = s.voiceSendWhole(r, id)
		}
		if err != nil {
			res.Error = voiceErrWords(err)
		}
		if got, gerr := s.voiceGet(r, id); gerr == nil {
			res.Now = &got
			res.Sent = got.State == "sent" || got.State == "recorded"
			if !res.Sent && res.Error == "" {
				res.Error = voiceOr(got.Reason, got.Question)
			}
		}
		if res.Sent {
			out.Sent++
		}
		out.Results = append(out.Results, res)
	}
	writeJSON(w, http.StatusOK, out)
}

// voiceSendWhole sends a held command that waits whole: read again with
// the Yes said.
func (s *Server) voiceSendWhole(r *http.Request, id uuid.UUID) error {
	p := principalFrom(r.Context())
	var j voiceJob
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if j, err = s.voiceSortable(r, tx, id, "held"); err != nil {
			return err
		}
		if j.words == "" {
			return fmt.Errorf("%w: nothing was heard to read", errConflict)
		}
		if _, err := s.voiceSpeaker(r.Context(), j); err != nil {
			return err
		}
		return voiceClaimTx(r.Context(), tx, &j)
	})
	if err != nil {
		return err
	}
	// Read as who said it, with their rights; who sent it is kept.
	j.by, j.yes = p.UserID, true
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), voiceReadTimeout)
	defer cancel()
	s.voiceReadWords(ctx, j)
	return nil
}

// voiceErrWords says why one of Send all's commands was not sent, in
// words for people; nothing of the server's own errors.
func voiceErrWords(err error) string {
	switch {
	case errors.Is(err, errConflict), errors.Is(err, errBadRequest):
		msg := err.Error()
		if i := strings.Index(msg, ": "); i >= 0 {
			return msg[i+2:]
		}
		return "It can't be sent as it is now"
	case errors.Is(err, errForbidden):
		return "You may not send it"
	case errors.Is(err, pgx.ErrNoRows):
		return "Not found"
	}
	return "Could not be sent just now: try again"
}

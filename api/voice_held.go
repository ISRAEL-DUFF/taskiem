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
// (it waits whole: Send reads it again).
func (s *Server) voiceSendMade(r *http.Request, id uuid.UUID) (ok bool, err error) {
	p := principalFrom(r.Context())
	var invoice uuid.UUID
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := s.voiceSortable(r, tx, id, "held"); err != nil {
			return err
		}
		var kind *string
		var made *uuid.UUID
		if err := tx.QueryRow(r.Context(), `SELECT made_kind, made_id FROM voice_commands WHERE tenant_id = $1 AND id = $2`, p.TenantID, id).Scan(&kind, &made); err != nil {
			return err
		}
		if kind != nil && *kind == "invoice" && made != nil {
			invoice, ok = *made, true
		}
		return nil
	})
	if err != nil || !ok {
		return ok, err
	}
	if !p.Can(PermInvoiceManage) {
		return true, errForbidden
	}
	sent, err := s.Invoices.Send(r.Context(), p.TenantID, invoice.String(), p.Actor(), "voice:"+id.String())
	switch {
	case errors.Is(err, invoicing.ErrState):
		return true, fmt.Errorf("%w: the invoice can't be sent as it is now; open it", errConflict)
	case err != nil:
		return true, err
	}
	line := fmt.Sprintf("Invoice %s sent to %s", sent.Invoice.Number, sent.Invoice.Customer.Name)
	if len(sent.Queued) == 0 && sent.Invoice.Status != "sent" {
		line = fmt.Sprintf("Invoice %s saved: messages to customers are not set up", sent.Invoice.Number)
	}
	return true, s.tx(r, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'sent', line = $3, reason = '', sorted_by = $4, sorted_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2 AND state = 'held'`, p.TenantID, id, voiceLine(line), p.UserID)
		if err != nil {
			return err
		}
		return auditTx(r, tx, "voice.send", id.String(), map[string]any{"invoice": invoice.String()})
	})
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
		_, err = tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'heard', claimed_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2`, p.TenantID, id)
		return err
	})
	if err != nil {
		return err
	}
	if j.words == "" {
		return fmt.Errorf("%w: nothing was heard to read", errConflict)
	}
	j.user, j.by, j.yes = p.UserID, p.UserID, true
	s.voiceReadWords(r.Context(), j)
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

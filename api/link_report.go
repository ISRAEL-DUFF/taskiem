package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/peoplesafety"
)

// reportLinkChat is POST /v1/link-chats/{link}/report {reason, note,
// consent}: a member reports the other business to Taskiem's moderators,
// with the last 20 messages of this side's copy, which go only with their
// consent. It joins the reports customers make from their chats
// (reportBusiness), with the business it was made for. Nobody on the other
// side is told.
func (s *Server) reportLinkChat(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in chatReport
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if msg := in.check(); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	person := p.Human()
	if person == uuid.Nil || p.KeyID != uuid.Nil {
		writeErr(w, http.StatusForbidden, "a person of the business makes a report, not a key")
		return
	}
	if !s.limiter("person-report:"+person.String(), 2*time.Hour, 12).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You have sent many reports. Try again later.")
		return
	}
	var about uuid.UUID
	var msgs []reportedMessage
	if err := s.tx(r, func(tx pgx.Tx) error {
		l, err := links.GetTx(ctx, tx, link)
		if err != nil {
			return linkErr(err)
		}
		about = l.Business
		rows, err := tx.Query(ctx, `SELECT mine, COALESCE(attachment ->> 'kind', kind), body, false, created_at FROM link_messages
			WHERE tenant_id = $1 AND link_id = $2 AND kind = 'text' AND hidden_at IS NULL ORDER BY created_at DESC LIMIT 20`, p.TenantID, link)
		if err != nil {
			return err
		}
		msgs, err = pgx.CollectRows(rows, pgx.RowToStructByPos[reportedMessage])
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	id := uuid.Must(uuid.NewV7())
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		return s.keepReportTx(ctx, tx, id, person, about, &p.TenantID, in, msgs)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "link.report", link.String(), map[string]any{"reason": in.Reason})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "messages_sent": len(msgs) > 0,
		"said": "Thank you. Taskiem's moderators will look at this conversation. If you want no more messages from this business, end the link."})
}

// chatReport is what someone says when they report a business.
type chatReport struct {
	Reason  string `json:"reason"`
	Note    string `json:"note"`
	Consent bool   `json:"consent"`
}

// check tidies it, and says what is wrong with it.
func (c *chatReport) check() string {
	switch c.Reason {
	case "spam", "scam", "abuse", "other":
	default:
		return "reason is spam, scam, abuse or other"
	}
	c.Note = strings.TrimSpace(c.Note)
	if len([]rune(c.Note)) > 1000 {
		return "a note is up to 1,000 characters"
	}
	if !c.Consent {
		return "A report sends the last 20 messages to Taskiem's moderators: agree to send them (consent) to report."
	}
	return ""
}

// reportedMessage is one message as a report keeps it.
type reportedMessage struct {
	FromYou bool      `json:"from_customer"`
	Kind    string    `json:"kind"`
	Body    string    `json:"body"`
	Offer   bool      `json:"offer,omitempty"`
	At      time.Time `json:"at"`
}

// keepReportTx keeps a report of a business, in the reporter's own scope:
// sealed under its own key, as a people report is; plain only on a server
// with no key service (none seals then).
func (s *Server) keepReportTx(ctx context.Context, tx pgx.Tx, id, person, about uuid.UUID, from *uuid.UUID, in chatReport, msgs []reportedMessage) error {
	raw, err := json.Marshal(nonNil(msgs))
	if err != nil {
		return err
	}
	if s.Vault == nil {
		_, err = tx.Exec(ctx, `INSERT INTO customer_reports (id, person_id, tenant_id, reason, note, consent, messages, from_tenant) VALUES ($1, $2, $3, $4, $5, true, $6, $7)`,
			id, person, about, in.Reason, in.Note, raw, from)
		return err
	}
	box, err := peoplesafety.NewBox(ctx, s.Vault, peoplesafety.CustomerReportPurpose(id), id)
	if err != nil {
		return err
	}
	sealed, err := box.Seal(peoplesafety.MessagesRow, raw)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO customer_reports (id, person_id, tenant_id, reason, note, consent, messages, sealed, box_key, kms_key, message_count, from_tenant)
		VALUES ($1, $2, $3, $4, $5, true, '[]', $6, $7, $8, $9, $10)`, id, person, about, in.Reason, in.Note, sealed, box.Sealed, box.KMSKey, len(msgs), from)
	return err
}

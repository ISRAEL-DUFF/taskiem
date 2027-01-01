package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/support"
)

// Help from a person at Taskiem, for whoever asks
// (docs/operator-console.md#support-cases): their questions, what was
// answered, and writing again. They never see staff's notes, or which of
// the staff wrote.

// supportPersonRoutes are the routes of this file, which a personal session
// may call too (personal.go).
var supportPersonRoutes = regexp.MustCompile(`^(GET|POST) /v1/me/support(/[^/]+)?$`)

// personSupport is how long a message of theirs may be.
const personSupport = 3000

// mySupport is GET /v1/me/support, and with an id, one of them.
func (s *Server) mySupport(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var id *int64
	if v := chi.URLParam(r, "id"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			writeErr(w, http.StatusNotFound, "no such question")
			return
		}
		id = &n
	}
	list, err := s.supportOf(r.Context(), person, id)
	switch {
	case err != nil:
		s.fail(w, r, err)
	case id == nil:
		writeJSON(w, http.StatusOK, map[string]any{"cases": nonNil(list), "email": s.SupportEmail})
	case len(list) == 0:
		writeErr(w, http.StatusNotFound, "no such question")
	default:
		writeJSON(w, http.StatusOK, list[0])
	}
}

// supportCase is one as its person sees it.
type supportCase struct {
	ID         int64            `json:"id"`
	Subject    string           `json:"subject"`
	About      string           `json:"about"`
	State      string           `json:"state"` // open, waiting (for them), closed
	OpenedAt   time.Time        `json:"opened_at"`
	At         time.Time        `json:"at"`
	ReplyDueAt *time.Time       `json:"reply_due_at"` // the first answer, while there is none
	Last       supportLast      `json:"last"`
	Messages   []supportMessage `json:"messages,omitempty"`
}

type supportLast struct {
	Mine bool   `json:"mine"`
	Text string `json:"text"`
}

type supportMessage struct {
	ID   uuid.UUID `json:"id"`
	At   time.Time `json:"at"`
	Mine bool      `json:"mine"`
	Text string    `json:"text"`
}

func (s *Server) supportOf(ctx context.Context, person uuid.UUID, id *int64) ([]supportCase, error) {
	var raw []byte
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_support_mine($1)`, id).Scan(&raw)
	}); err != nil {
		return nil, err
	}
	var kept []struct {
		supportCase
		Ref     uuid.UUID `json:"ref"`
		Box     uuid.UUID `json:"box_id"`
		Sealed  hexBytes  `json:"sealed"`
		Entries []struct {
			supportMessage
			Box    uuid.UUID `json:"box_id"`
			Sealed hexBytes  `json:"sealed"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &kept); err != nil {
		return nil, err
	}
	list := []supportCase{}
	for _, k := range kept {
		c := k.supportCase
		h, err := s.openCaseHead(ctx, k.Box, k.Ref, k.Sealed)
		if err != nil {
			return nil, err
		}
		c.Subject = h.Subject
		var said []supportMessage
		for _, e := range k.Entries {
			m := e.supportMessage
			if m.Text, err = s.openSupportText(ctx, e.Box, m.ID, e.Sealed); err != nil {
				return nil, err
			}
			said = append(said, m)
		}
		if n := len(said); n > 0 {
			c.Last = supportLast{Mine: said[n-1].Mine, Text: cutRunes(said[n-1].Text, 200)}
		}
		if id != nil {
			c.Messages = said
		}
		list = append(list, c)
	}
	return list, nil
}

// askSupport is POST /v1/me/support: a new question.
func (s *Server) askSupport(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var req struct {
		About string `json:"about"`
		Text  string `json:"text"`
		// From is "app" from the phone app.
		From   string    `json:"from"`
		Client uuid.UUID `json:"client_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.From != "app" {
		req.From = "web"
	}
	tenant := principalFrom(r.Context()).TenantID
	id, due, err := s.openSupport(r.Context(), person, tenant, req.Client, req.About, req.From, req.Text)
	if err != nil {
		s.supportFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "reply_due_at": due})
}

// openSupport opens a case for its person, and tells the staff. One sent
// twice, by client, opens nothing and gives the first.
func (s *Server) openSupport(ctx context.Context, person, tenant, client uuid.UUID, about, from, text string) (id int64, due time.Time, err error) {
	if about == "" {
		about = "other"
	}
	if !slices.Contains(support.About, about) {
		return 0, due, refuse("say what it is about")
	}
	if text, err = support.Text(text, "what you need help with", personSupport); err != nil {
		return 0, due, refuse("%s", err)
	}
	var business *uuid.UUID
	if tenant != uuid.Nil {
		business = &tenant
	}
	due = support.Due(time.Now(), support.FirstReply)
	box, b, err := s.supportBox(ctx, uuid.Nil)
	if err != nil {
		return 0, due, err
	}
	made := false
	if err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) (err error) {
		id, due, made, err = openCaseTx(ctx, tx, box, b, newCase{entry: entryID(client), head: caseHead{Subject: support.Subject(text)}, said: text, about: about, source: from, person: &person, tenant: business, due: due, by: "person"})
		return err
	}); err != nil {
		return 0, due, err
	}
	if made {
		s.tellCaseStaff(ctx, id, "")
	}
	return id, due, nil
}

// writeSupport is POST /v1/me/support/{id}: they write again, which opens
// it again when it was closed.
func (s *Server) writeSupport(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such question")
		return
	}
	var req struct {
		Text   string    `json:"text"`
		Client uuid.UUID `json:"client_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.addSupport(r.Context(), person, id, req.Client, req.Text); err != nil {
		s.supportFail(w, r, err)
		return
	}
	list, err := s.supportOf(r.Context(), person, &id)
	if err != nil || len(list) == 0 {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list[0])
}

func (s *Server) addSupport(ctx context.Context, person uuid.UUID, id int64, client uuid.UUID, text string) error {
	text, err := support.Text(text, "your message", personSupport)
	if err != nil {
		return refuse("%s", err)
	}
	entry := entryID(client)
	box, sealed, err := s.sealSupportAs(ctx, entry, text)
	if err != nil {
		return err
	}
	var was string
	var assignee *string
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT was, assignee_email FROM taskiem_support_write($1, $2, $3, $4)`, entry, id, box, sealed).Scan(&was, &assignee)
	}); err != nil {
		return err
	}
	if was != "open" { // one email for what waits, not one for each line
		to := ""
		if assignee != nil {
			to = *assignee
		}
		s.tellCaseStaff(ctx, id, to)
	}
	return nil
}

// supportFail answers a refusal in its words: ours, or the database's. The
// person reads them as they are, so they start as a sentence does.
func (s *Server) supportFail(w http.ResponseWriter, r *http.Request, err error) {
	var said refusal
	if errors.As(err, &said) {
		writeErr(w, http.StatusUnprocessableEntity, upperFirst(said.Error()))
		return
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "55000" {
		writeErr(w, http.StatusConflict, upperFirst(pe.Message)+".")
		return
	}
	s.opsDBFail(w, r, err)
}

// tellCaseStaff emails whoever looks after a case that it waits for them;
// with nobody, those in Support, or, with none, the Owners. What was
// written is in the console only.
func (s *Server) tellCaseStaff(ctx context.Context, id int64, assignee string) {
	to := []string{assignee}
	if assignee == "" {
		staff, err := s.caseStaff(ctx)
		if err != nil {
			s.Logger.Error("cannot tell staff of a support case", "case", id, "err", err)
			return
		}
		to = nil
		for _, role := range []ops.Role{ops.Support, ops.Owner} {
			for _, x := range staff {
				if slices.Contains(x.Roles, role) {
					to = append(to, x.Email)
				}
			}
			if len(to) > 0 {
				break
			}
		}
	}
	s.mailStaff(ctx, to, fmt.Sprintf("Support case %d waits for an answer", id), fmt.Sprintf("Someone wrote to Taskiem for help.\n\nOpen it: %s", s.opsCaseURL(id)))
}

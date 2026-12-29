package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/support"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Support cases and staff's notes, in the console
// (docs/operator-console.md#support-cases). What a person sees of theirs is
// in support.go.

// opsCase is a case in the list.
type opsCase struct {
	ID            int64      `json:"id"`
	Ref           uuid.UUID  `json:"-"`
	Box           uuid.UUID  `json:"-"`
	Sealed        []byte     `json:"-"`
	About         string     `json:"about"`
	Source        string     `json:"source"`
	Person        *uuid.UUID `json:"person_id"`
	PersonName    string     `json:"person_name"`
	Tenant        *uuid.UUID `json:"tenant_id"`
	TenantName    *string    `json:"tenant_name"`
	State         string     `json:"state"`
	Assignee      *uuid.UUID `json:"assignee"`
	AssigneeEmail *string    `json:"assignee_email"`
	OpenedAt      time.Time  `json:"opened_at"`
	ReplyDueAt    time.Time  `json:"reply_due_at"`
	RepliedAt     *time.Time `json:"replied_at"`
	WaitingSince  *time.Time `json:"waiting_since"`
	UpdatedAt     time.Time  `json:"updated_at"`
	ClosedAt      *time.Time `json:"closed_at"`
	// Late is that nobody has answered in the time we promise.
	Late    bool   `json:"late"`
	Subject string `json:"subject" db:"-"`
	Contact string `json:"contact" db:"-"`
}

const (
	opsCasesPage = 50
	// caseReply is how long a reply may be: a WhatsApp message holds it.
	caseReply = 3000
)

func (s *Server) opsCases(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	state, mine := q.Get("state"), (*uuid.UUID)(nil)
	switch state {
	case "":
		state = "open"
	case "mine":
		state, mine = "all", &operatorFrom(r.Context()).ID
	case "open", "waiting", "closed", "unassigned", "all":
	default:
		writeErr(w, http.StatusBadRequest, "state is open, unassigned, mine, waiting, closed or all")
		return
	}
	var about [2]*uuid.UUID
	for i, k := range []string{"person", "tenant"} {
		if v := q.Get(k); v != "" {
			id, err := uuid.Parse(v)
			if err != nil {
				writeErr(w, http.StatusBadRequest, k+" is an id")
				return
			}
			about[i] = &id
		}
	}
	offset, err := strconv.Atoi(q.Get("offset"))
	if q.Get("offset") != "" && (err != nil || offset < 0) {
		writeErr(w, http.StatusBadRequest, "offset is a number")
		return
	}
	list := []opsCase{}
	err = platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT *, replied_at IS NULL AND state = 'open' AND reply_due_at < now() FROM taskiem_ops_cases($1, $2, $3, $4, $5, $6)`,
			state, mine, about[0], about[1], opsCasesPage+1, offset)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, pgx.RowToStructByPos[opsCase])
		return err
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	for i := range list {
		c := &list[i]
		h, err := s.openCaseHead(r.Context(), c.Box, c.Ref, c.Sealed)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		c.Subject, c.Contact = h.Subject, h.Contact
	}
	more := len(list) > opsCasesPage
	writeJSON(w, http.StatusOK, map[string]any{"cases": nonNil(list[:min(len(list), opsCasesPage)]), "has_more": more})
}

// opsCaseID is a case's number in the address.
func opsCaseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusNotFound, "no such case")
		return 0, false
	}
	return id, true
}

// opsCaseFull is one case, with all that was said in it.
type opsCaseFull struct {
	ID            int64           `json:"id"`
	Subject       string          `json:"subject"`
	Contact       string          `json:"contact"`
	About         string          `json:"about"`
	Source        string          `json:"source"`
	Person        *uuid.UUID      `json:"person_id"`
	PersonName    string          `json:"person_name"`
	Tenant        *uuid.UUID      `json:"tenant_id"`
	TenantName    *string         `json:"tenant_name"`
	State         string          `json:"state"`
	Assignee      *uuid.UUID      `json:"assignee"`
	AssigneeEmail *string         `json:"assignee_email"`
	OpenedAt      time.Time       `json:"opened_at"`
	ReplyDueAt    time.Time       `json:"reply_due_at"`
	RepliedAt     *time.Time      `json:"replied_at"`
	ClosedAt      *time.Time      `json:"closed_at"`
	Late          bool            `json:"late"`
	Entries       []*opsCaseEntry `json:"entries"`
}

// opsCaseEntry is a message of theirs, a reply, a note, or what happened.
type opsCaseEntry struct {
	ID     uuid.UUID `json:"id"`
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`
	By     string    `json:"by"`
	Text   string    `json:"text"`
	SentTo []string  `json:"sent_to"` // a reply: null while it is not known
}

func (s *Server) opsCaseRow(ctx context.Context, id int64) (*opsCaseFull, error) {
	var raw []byte
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_ops_case($1)`, id).Scan(&raw)
	}); err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, errOpsNotFound
	}
	c := &opsCaseFull{}
	var kept struct {
		Ref     uuid.UUID `json:"ref"`
		Box     uuid.UUID `json:"box_id"`
		Sealed  hexBytes  `json:"sealed"`
		Entries []struct {
			By     string    `json:"written_by"`
			Box    uuid.UUID `json:"box_id"`
			Sealed hexBytes  `json:"sealed"`
			Event  string    `json:"event"`
		} `json:"entries"`
	}
	if err := errors.Join(json.Unmarshal(raw, c), json.Unmarshal(raw, &kept)); err != nil {
		return nil, err
	}
	h, err := s.openCaseHead(ctx, kept.Box, kept.Ref, kept.Sealed)
	if err != nil {
		return nil, err
	}
	c.Subject, c.Contact = h.Subject, h.Contact
	c.Late = c.State == "open" && c.RepliedAt == nil && c.ReplyDueAt.Before(time.Now())
	for i, e := range c.Entries {
		k := kept.Entries[i]
		if e.By, e.Text = k.By, k.Event; e.Kind != "event" {
			if e.Text, err = s.openSupportText(ctx, k.Box, e.ID, k.Sealed); err != nil {
				return nil, err
			}
		}
	}
	return c, nil
}

func (s *Server) opsCase(w http.ResponseWriter, r *http.Request) {
	id, ok := opsCaseID(w, r)
	if !ok {
		return
	}
	c, err := s.opsCaseRow(r.Context(), id)
	if errors.Is(err, errOpsNotFound) {
		writeErr(w, http.StatusNotFound, "no such case")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	out := map[string]any{"case": c}
	// Who it can be given to, for those who may.
	if ops.Can(operatorFrom(r.Context()).Roles, ops.CaseManage) {
		staff, err := s.caseStaff(r.Context())
		if err != nil {
			s.fail(w, r, err)
			return
		}
		to := []map[string]any{}
		for _, x := range staff {
			to = append(to, map[string]any{"id": x.ID, "name": x.Name, "email": x.Email})
		}
		out["staff"] = to
	}
	writeJSON(w, http.StatusOK, out)
}

// caseStaff is who may look after a case.
func (s *Server) caseStaff(ctx context.Context) ([]ops.Operator, error) {
	list, err := ops.List(ctx, s.Store.Pool)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(list, func(x ops.Operator) bool { return x.Status != "active" || !ops.Can(x.Roles, ops.CaseManage) }), nil
}

// opsCaseOpen writes down what someone asked by phone, email or in person.
// The first message is what they said.
func (s *Server) opsCaseOpen(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Person  *uuid.UUID `json:"person"`
		Contact string     `json:"contact"` // for someone with no account
		Tenant  *uuid.UUID `json:"tenant"`
		About   string     `json:"about"`
		Subject string     `json:"subject"`
		Said    string     `json:"said"`
		Client  uuid.UUID  `json:"client_id"`
		StepUp  *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	said, err := support.Text(req.Said, "what they asked", 4000)
	subject := support.Subject(said)
	if err == nil && strings.TrimSpace(req.Subject) != "" {
		subject, err = support.Text(req.Subject, "the subject", 150)
	}
	contact := ""
	if err == nil && req.Person == nil {
		contact, err = caseContact(req.Contact)
	}
	if err == nil && !slices.Contains(support.About, req.About) {
		err = errors.New("say what it is about")
	}
	if err == nil && req.Person != nil && strings.TrimSpace(req.Contact) != "" {
		err = errors.New("a case is someone with an account, or where they wrote from: not both")
	}
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.case.open", "new") {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if req.Person != nil {
		p, err := s.opsPersonBrief(ctx, *req.Person)
		if err != nil {
			s.opsDBFail(w, r, err)
			return
		}
		if p.Status == "" || p.Status == "deleted" {
			writeErr(w, http.StatusNotFound, "no such person")
			return
		}
	}
	box, b, err := s.supportBox(ctx, uuid.Nil)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var id int64
	err = platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		made := false
		if id, _, made, err = openCaseTx(ctx, tx, box, b, newCase{entry: entryID(req.Client), head: caseHead{Subject: subject, Contact: contact}, said: said, about: req.About, source: "staff", person: req.Person, tenant: req.Tenant,
			due: support.Due(time.Now(), support.FirstReply), by: o.Actor(), assignee: &o.ID}); err != nil || !made {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.case.open", fmt.Sprint(id), caseDetail(req.Tenant, map[string]any{"person": req.Person, "about": req.About}))
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func caseDetail(tenant *uuid.UUID, d map[string]any) map[string]any {
	if tenant != nil {
		d["tenant"] = tenant
	}
	return d
}

// caseContact is where someone with no account can be answered: an email
// or a whole phone number.
func caseContact(s string) (string, error) {
	s = strings.TrimSpace(s)
	if a, err := mail.ParseAddress(s); err == nil && a.Address == s && len(s) <= 200 {
		return s, nil
	}
	if _, n := opsTyped(s); n != "" {
		return n, nil
	}
	return "", errors.New("say where they wrote from: their email, or their whole phone number")
}

// opsCaseReply writes to the person: in their cases on Taskiem, and to
// each way they can be reached by. With close, nothing more is expected.
// One sent twice (client_id) is written and sent once.
func (s *Server) opsCaseReply(w http.ResponseWriter, r *http.Request) {
	id, ok := opsCaseID(w, r)
	if !ok {
		return
	}
	var req struct {
		Text   string     `json:"text"`
		Close  bool       `json:"close"`
		Client uuid.UUID  `json:"client_id"`
		Seen   uuid.UUID  `json:"seen"` // the last thing they saw in the case
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	text, err := support.Text(req.Text, "your answer", caseReply)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.case.reply", fmt.Sprint(id)) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	entry := entryID(req.Client)
	box, sealed, err := s.sealSupportAs(ctx, entry, text)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	fresh := false
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_case_add($1, $2, 'reply', $3, $4, $5, $6, $7, $8)`, entry, id, box, sealed, o.ID, o.Actor(), req.Close, req.Seen).Scan(&fresh); err != nil || !fresh {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.case.reply", fmt.Sprint(id), map[string]any{"closed": req.Close})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	// It is written down: that it does not reach a phone is said, not
	// refused.
	sent := []string{}
	if c, err := s.opsCaseRow(ctx, id); err != nil {
		s.Logger.Error("a support reply was not sent", "case", id, "err", err)
	} else if !fresh { // sent already: how the first went, null while not known
		if i := slices.IndexFunc(c.Entries, func(e *opsCaseEntry) bool { return e.ID == entry }); i >= 0 {
			sent = c.Entries[i].SentTo
		}
	} else {
		sent = s.sendCaseReply(ctx, id, c, text)
		if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT taskiem_ops_case_sent($1, $2)`, entry, sent)
			return err
		}); err != nil {
			s.Logger.Error("how a support reply went was not kept", "case", id, "err", err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent_to": sent})
}

// opsCaseNote leaves a note in a case, for staff alone.
func (s *Server) opsCaseNote(w http.ResponseWriter, r *http.Request) {
	id, ok := opsCaseID(w, r)
	if !ok {
		return
	}
	var req struct {
		Text   string     `json:"text"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	text, err := support.Text(req.Text, "the note", 1000)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.case.note", fmt.Sprint(id)) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	entry, box, sealed, err := s.sealSupport(ctx, text)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_case_add($1, $2, 'note', $3, $4, $5, $6, false, NULL)`, entry, id, box, sealed, o.ID, o.Actor()); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.case.note", fmt.Sprint(id), nil)
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// opsCaseAssign gives a case to someone who may look after it, or, with
// nobody, leaves it for anyone.
func (s *Server) opsCaseAssign(w http.ResponseWriter, r *http.Request) {
	id, ok := opsCaseID(w, r)
	if !ok {
		return
	}
	var req struct {
		To     *uuid.UUID `json:"to"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	target, email := "nobody", ""
	if req.To != nil {
		staff, err := s.caseStaff(r.Context())
		if err != nil {
			s.fail(w, r, err)
			return
		}
		i := slices.IndexFunc(staff, func(x ops.Operator) bool { return x.ID == *req.To })
		if i < 0 {
			writeErr(w, http.StatusUnprocessableEntity, "their role does not answer cases")
			return
		}
		target, email = req.To.String(), staff[i].Email
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.case.assign", fmt.Sprintf("%d/%s", id, target)) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	changed := false
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_case_assign($1, $2, $3)`, id, req.To, o.Actor()).Scan(&changed); err != nil || !changed {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.case.assign", fmt.Sprint(id), map[string]any{"to": email})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if changed && email != "" && *req.To != o.ID {
		s.mailStaff(ctx, []string{email}, fmt.Sprintf("Support case %d is yours", id), fmt.Sprintf("%s gave you support case %d.\n\n%s", o.Name, id, s.opsCaseURL(id)))
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) opsCaseURL(id int64) string {
	return fmt.Sprintf("%s/ops/cases/%d", strings.TrimRight(s.PublicURL, "/"), id)
}

// opsCaseState closes a case with nothing said, or opens it again.
func (s *Server) opsCaseState(closed bool) http.HandlerFunc {
	op := "ops.case.reopen"
	if closed {
		op = "ops.case.close"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := opsCaseID(w, r)
		if !ok {
			return
		}
		var req struct {
			Seen   uuid.UUID  `json:"seen"` // the last thing they saw in the case
			StepUp *opsStepUp `json:"step_up,omitempty"`
		}
		if err := decodeBody(r, &req); err != nil {
			s.fail(w, r, err)
			return
		}
		if !s.checkOpsStepUp(w, r, req.StepUp, op, fmt.Sprint(id)) {
			return
		}
		ctx, o := r.Context(), operatorFrom(r.Context())
		if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
			var changed bool
			if err := tx.QueryRow(ctx, `SELECT taskiem_ops_case_state($1, $2, $3, $4)`, id, closed, o.Actor(), req.Seen).Scan(&changed); err != nil || !changed {
				return err
			}
			return ops.AuditTx(ctx, tx, o.Actor(), op, fmt.Sprint(id), nil)
		}); err != nil {
			s.opsDBFail(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// --- notes about a business or a person ---

// opsNote is one, and whether who looks may take it away.
type opsNote struct {
	ID   uuid.UUID `json:"id"`
	At   time.Time `json:"at"`
	By   string    `json:"by"`
	Mine bool      `json:"mine"`
	Text string    `json:"text"`
}

// opsNoteAbout is what a note is about, from the address, for someone who
// may see that kind of page.
func opsNoteAbout(w http.ResponseWriter, r *http.Request) (tenant, person *uuid.UUID, ok bool) {
	id, ok := opsID(w, r, "id", "one")
	if !ok {
		return nil, nil, false
	}
	need := ops.BusinessView
	switch chi.URLParam(r, "kind") {
	case "business":
		tenant = &id
	case "person":
		person, need = &id, ops.PersonView
	default:
		writeErr(w, http.StatusNotFound, "notes are about a business or a person")
		return nil, nil, false
	}
	if !ops.Can(operatorFrom(r.Context()).Roles, need) {
		writeErr(w, http.StatusForbidden, "your role does not include this")
		return nil, nil, false
	}
	return tenant, person, true
}

func (s *Server) opsNotes(w http.ResponseWriter, r *http.Request) {
	tenant, person, ok := opsNoteAbout(w, r)
	if !ok {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	var kept []sealedNote
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		kept, err = sealedNotesTx(ctx, tx, `SELECT id, at, written_by, $3 OR written_by = $4, box_id, sealed FROM taskiem_ops_notes($1, $2)`, tenant, person, slices.Contains(o.Roles, ops.Owner), o.Actor())
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	list, err := s.openNotes(ctx, kept)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": list})
}

// sealedNote is a note as it is kept.
type sealedNote struct {
	opsNote
	box    uuid.UUID
	sealed []byte
}

func sealedNotesTx(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]sealedNote, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (k sealedNote, err error) {
		return k, row.Scan(&k.ID, &k.At, &k.By, &k.Mine, &k.box, &k.sealed)
	})
}

func (s *Server) openNotes(ctx context.Context, kept []sealedNote) ([]opsNote, error) {
	list := []opsNote{}
	for _, k := range kept {
		text, err := s.openSupportText(ctx, k.box, k.ID, k.sealed)
		if err != nil {
			return nil, err
		}
		k.Text = text
		list = append(list, k.opsNote)
	}
	return list, nil
}

func (s *Server) opsNoteAdd(w http.ResponseWriter, r *http.Request) {
	tenant, person, ok := opsNoteAbout(w, r)
	if !ok {
		return
	}
	var req struct {
		Text   string     `json:"text"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	text, err := support.Text(req.Text, "the note", 1000)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	about := chi.URLParam(r, "id")
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.note.add", about) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	id, box, sealed, err := s.sealSupport(ctx, text)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_note_add($1, $2, $3, $4, $5, $6)`, id, tenant, person, box, sealed, o.Actor()); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.note.add", about, caseDetail(tenant, map[string]any{"note": id}))
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// opsNoteRemove takes away one's own note, or, for an Owner, anyone's.
func (s *Server) opsNoteRemove(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "note")
	if !ok {
		return
	}
	var req struct {
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.note.remove", id.String()) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		var tenant, person *uuid.UUID
		var by string
		if err := tx.QueryRow(ctx, `SELECT * FROM taskiem_ops_note_remove($1, $2, $3)`, id, o.Actor(), slices.Contains(o.Roles, ops.Owner)).Scan(&tenant, &person, &by); err != nil {
			return err
		}
		about := person
		if tenant != nil {
			about = tenant
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.note.remove", about.String(), caseDetail(tenant, map[string]any{"note": id, "written_by": by}))
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "that note is gone, or is someone else's")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- reaching who asked ---

// sendCaseReply sends a reply by every way its person can be reached:
// their own devices, the chats they linked, and a confirmed email; or, for
// someone with no account, the email they wrote from. It returns the ways
// that took it.
func (s *Server) sendCaseReply(ctx context.Context, id int64, c *opsCaseFull, text string) []string {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	sent := []string{}
	mailTo := func(addr, how string) {
		if !s.mailOn() {
			return
		}
		if err := s.sendMail(ctx, addr, fmt.Sprintf("Re: %s [%d]", strings.Join(strings.Fields(c.Subject), " "), id), text+"\n\n"+how); err != nil {
			s.Logger.Warn("a support reply by email", "case", id, "err", err)
			return
		}
		sent = append(sent, "email")
	}
	if c.Person == nil {
		if strings.Contains(c.Contact, "@") {
			how := "Taskiem support"
			if s.SupportEmail != "" {
				how += "\nTo answer, write to " + s.SupportEmail + " and keep the number " + fmt.Sprint(id) + " in the subject."
			}
			mailTo(c.Contact, how)
		}
		return sent
	}
	person := *c.Person
	path := fmt.Sprintf("/you/help/%d", id)
	link := strings.TrimRight(s.PublicURL, "/") + path
	if s.tellYou(ctx, person, "Taskiem support answered you", text, path, "support-"+fmt.Sprint(id)) {
		sent = append(sent, "app")
	}
	tpl := whatsapp.TplAlert
	// What staff wrote goes as they wrote it: an email, a number or an
	// amount in it is part of the answer.
	said, how := "Taskiem support, about “"+whatsapp.SafeText(c.Subject)+"”:\n\n"+text, "To answer: "+link
	msg := whatsapp.Message{Text: said + "\n\n" + how, Template: &tpl,
		Vars: map[string]string{"tenant": "Taskiem", "title": "Taskiem support answered you", "link": link}}
	// Their next words are added to it (chat_support.go).
	buttons := []whatsapp.Button{{ID: supportPrefix + strconv.FormatInt(id, 10), Title: "Answer"}}
	long := len([]rune(msg.Text)) > whatsapp.MaxButtonText
	if long { // a message with a button would cut it
		msg.Text = said
	} else {
		msg.Buttons = buttons
	}
	ways := s.sendOwnChats(ctx, person, msg)
	if long && len(ways) > 0 {
		s.sendOwnChats(ctx, person, whatsapp.Message{Text: how, Buttons: buttons})
	}
	sent = append(sent, ways...)
	if a, err := s.opsPersonBrief(ctx, person); err != nil {
		s.Logger.Warn("a support reply's email", "case", id, "err", err)
	} else if a.EmailConfirmed && realEmail(a.Email) != "" {
		how := "Taskiem support\nTo answer, open " + link
		if s.SupportEmail != "" { // what they wrote about may be signing in
			how += "\nIf you cannot sign in, write to " + s.SupportEmail + " and keep the number " + fmt.Sprint(id) + " in the subject."
		}
		mailTo(a.Email, how)
	}
	return sent
}

// personBrief is what a case needs to know of a person's account.
type personBrief struct {
	Status         string `json:"status"`
	Email          string `json:"email"`
	EmailConfirmed bool   `json:"email_confirmed"`
}

func (s *Server) opsPersonBrief(ctx context.Context, person uuid.UUID) (p personBrief, err error) {
	var raw []byte
	err = platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_ops_person($1)`, person).Scan(&raw)
	})
	if err == nil && len(raw) > 0 {
		err = json.Unmarshal(raw, &p)
	}
	return p, err
}

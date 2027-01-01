package schools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/notices"
)

// Checking, approving and publishing a class's results, and corrections
// after (docs/spec/school-results.md 8; step R5).
//
// A class's state is worked out from the subjects in (not started,
// collecting, ready) until it is approved; a school_class_results row then
// holds it: approved, published, or sent back (collecting again, with
// why). An approved class takes no sheet, score or comment until it is sent
// back; a published one changes only by a correction, which a second person
// who approves results agrees to.
//
// The second-person rule: whoever brought in any of a class's scores may
// not approve it while someone else in the school approves results.

// Upload kinds: a sheet, a score changed in Taskiem before approving, and a
// correction approved after publishing.
const (
	UploadSheet      = "sheet"
	UploadEdit       = "edit"
	UploadCorrection = "correction"
)

// Class result states after checking.
const (
	ResultApproved  = "approved"
	ResultPublished = "published"
	ResultSentBack  = "sent_back"
)

// Correction kinds, states and decisions.
const (
	CorrectionScore    = "score"
	CorrectionSheet    = "sheet"
	CorrectionWaiting  = "waiting"
	CorrectionApproved = "approved"
	CorrectionDeclined = "declined"
)

// ErrPeopleOnly refuses an API key approving a class or deciding a
// correction: the second-person rule is about people.
var ErrPeopleOnly = errors.New("schools: results are approved by people, not API keys")

// MaxReason is the longest reason a send-back or correction may give.
const MaxReason = 500

// Approval is who checked a class and when: set once it is approved,
// published or sent back.
type Approval struct {
	State          string     `json:"state"` // approved, published or sent_back
	ApprovedBy     string     `json:"approved_by"`
	ApprovedAt     *time.Time `json:"approved_at"`
	PublishedBy    string     `json:"published_by"`
	PublishedAt    *time.Time `json:"published_at"`
	SentBackBy     string     `json:"sent_back_by"`
	SentBackAt     *time.Time `json:"sent_back_at"`
	SentBackReason string     `json:"sent_back_reason"`
}

// settled is approved or published: the class is locked.
func (a *Approval) settled() bool {
	return a != nil && (a.State == ResultApproved || a.State == ResultPublished)
}

// stateWith is a class's state: its approval's when settled, else worked
// out from the subjects in.
func stateWith(a *Approval, in, of int) string {
	if a.settled() {
		return a.State
	}
	return stateOf(in, of)
}

const approvalCols = `class_id, state, approved_by, approved_at, published_by, published_at, sent_back_by, sent_back_at, sent_back_reason`

func scanApproval(r pgx.Row) (uuid.UUID, Approval, error) {
	var id uuid.UUID
	var a Approval
	err := r.Scan(&id, &a.State, &a.ApprovedBy, &a.ApprovedAt, &a.PublishedBy, &a.PublishedAt, &a.SentBackBy, &a.SentBackAt, &a.SentBackReason)
	return id, a, err
}

// approvals are a term's classes' approvals, by class.
func approvals(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID) (map[uuid.UUID]*Approval, error) {
	rows, err := tx.Query(ctx, `SELECT `+approvalCols+` FROM school_class_results WHERE tenant_id = $1 AND term_id = $2`, tenant, term)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID]*Approval{}
	for rows.Next() {
		id, a, err := scanApproval(rows)
		if err != nil {
			return nil, err
		}
		out[id] = &a
	}
	return out, rows.Err()
}

// approvalOf is a class's approval, nil when it has none; for update locks
// the row, so two people approving at once are taken one at a time.
func approvalOf(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, forUpdate bool) (*Approval, error) {
	q := `SELECT ` + approvalCols + ` FROM school_class_results WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3`
	if forUpdate {
		q += ` FOR UPDATE`
	}
	_, a, err := scanApproval(tx.QueryRow(ctx, q, tenant, term, class))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func lockedBy(a *Approval, class string) error {
	switch {
	case a == nil:
		return nil
	case a.State == ResultApproved:
		return refused("%s's results are approved: send them back to change them", class)
	case a.State == ResultPublished:
		return refused("%s's results are published: ask for a correction to change them", class)
	}
	return nil
}

// lockClass takes a class's term for the rest of the transaction: every
// change to its scores and records, and approving, sending back, publishing
// and deciding a correction, wait for each other, so nothing lands between
// a check and an approval.
func lockClass(ctx context.Context, tx pgx.Tx, term, class uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem school results ' || $1::text || ' ' || $2::text, 0))`, term, class)
	return err
}

// locked takes the class (lockClass) and refuses a change to it when it is
// approved or published.
func locked(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, className string) error {
	if err := lockClass(ctx, tx, term, class); err != nil {
		return err
	}
	a, err := approvalOf(ctx, tx, tenant, term, class, false)
	if err != nil {
		return err
	}
	return lockedBy(a, className)
}

// Published reports whether a class's term is published (the read-only
// viewer's test).
func published(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID) (bool, error) {
	a, err := approvalOf(ctx, tx, tenant, term, class, false)
	return a != nil && a.State == ResultPublished, err
}

func userName(ctx context.Context, tx pgx.Tx, id uuid.UUID) string {
	var n string
	_ = tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(btrim(name), ''), email, '') FROM users WHERE id = $1`, id).Scan(&n)
	return n
}

// whoIs is the viewer's name as a page shows it: their user's, else who
// the request says acted (a key or a workflow).
func whoIs(ctx context.Context, tx pgx.Tx, v Viewer, by string) string {
	if v.UserID != uuid.Nil {
		if n := userName(ctx, tx, v.UserID); n != "" {
			return n
		}
	}
	return by
}

// namesOf are a class's students' names by id (names are sealed, so they
// are read with the students, never kept beside a score or correction).
func namesOf(students []enrolledStudent) map[uuid.UUID]string {
	out := make(map[uuid.UUID]string, len(students))
	for _, st := range students {
		out[st.ID] = st.Name
	}
	return out
}

func classLink(term, class uuid.UUID) string {
	return "/schools/results/" + term.String() + "/" + class.String()
}

// tellApprovers gives everyone who approves results a notice, but the
// person who caused it.
func tellApprovers(ctx context.Context, tx pgx.Tx, tenant, not uuid.UUID, n notices.Notice) error {
	users, err := Holders(ctx, tx, tenant, access.SchoolResultsApprove)
	if err != nil {
		return err
	}
	users = slices.DeleteFunc(users, func(u uuid.UUID) bool { return u == not })
	if len(users) == 0 {
		return nil
	}
	return notices.AddTx(ctx, tx, tenant, users, n)
}

// tellReady tells those who approve results that a class is ready to
// check, when a sheet has just brought its last subject in; or, of a class
// sent back with every subject in already, that it was changed since.
func tellReady(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f sheetFor, before map[uuid.UUID]subjectIn, user uuid.UUID, by string) error {
	if len(f.class.Subjects) == 0 {
		return nil
	}
	if allIn(f.class.Subjects, before) {
		return tellPutRight(ctx, tx, tenant, f.term, f.class, user, by)
	}
	now, err := subjectsIn(ctx, tx, tenant, f.term.ID, f.class.ClassID)
	if err != nil || !allIn(f.class.Subjects, now) {
		return err
	}
	return tellApprovers(ctx, tx, tenant, uuid.Nil, notices.Notice{Kind: "school_results_ready", Level: notices.Info,
		Title: f.class.Class + "'s results are ready to check",
		Body:  "Every subject's scores are in for " + f.term.Label() + ". Check them, type the head's comments and approve.",
		Link:  classLink(f.term.ID, f.class.ClassID), Group: "results_ready:" + f.term.ID.String() + ":" + f.class.ClassID.String()})
}

// tellNotReady tells those told that a class was ready to check, but
// whoever took the scores back, that it waits for scores again.
func tellNotReady(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f sheetFor, before map[uuid.UUID]subjectIn, user uuid.UUID) error {
	if len(f.class.Subjects) == 0 || !allIn(f.class.Subjects, before) {
		return nil
	}
	now, err := subjectsIn(ctx, tx, tenant, f.term.ID, f.class.ClassID)
	if err != nil || allIn(f.class.Subjects, now) {
		return err
	}
	return tellApprovers(ctx, tx, tenant, user, notices.Notice{Kind: "school_results_ready", Level: notices.Info,
		Title: f.class.Class + "'s results are not ready to check any more",
		Body:  "Scores read aloud in " + f.subject.Name + " were taken back for " + f.term.Label() + ". You are told again when every subject's scores are in.",
		Link:  classLink(f.term.ID, f.class.ClassID), Group: "results_not_ready:" + f.term.ID.String() + ":" + f.class.ClassID.String()})
}

// tellPutRight tells those who approve results, but whoever made it, of a
// change to a class sent back, once every subject is in: it is ready to
// check again. While one such notice is unread, more changes are counted
// on it.
func tellPutRight(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, t ResultTerm, cs ClassSubjects, user uuid.UUID, by string) error {
	a, err := approvalOf(ctx, tx, tenant, t.ID, cs.ClassID, false)
	if err != nil || a == nil || a.State != ResultSentBack || len(cs.Subjects) == 0 {
		return err
	}
	in, err := subjectsIn(ctx, tx, tenant, t.ID, cs.ClassID)
	if err != nil || !allIn(cs.Subjects, in) {
		return err
	}
	return tellApprovers(ctx, tx, tenant, user, notices.Notice{Kind: "school_results_ready", Level: notices.Info,
		Title: cs.Class + "'s results were changed since they were sent back",
		Many:  cs.Class + "'s results were changed {n} times since they were sent back",
		Body:  whoIs(ctx, tx, Viewer{UserID: user}, by) + " made the last change, for " + t.Label() + ". Check them again, then approve them when they are right.",
		Link:  classLink(t.ID, cs.ClassID), Group: "results_put_right:" + t.ID.String() + ":" + cs.ClassID.String()})
}

func allIn(subjects []ClassSubject, in map[uuid.UUID]subjectIn) bool {
	for _, s := range subjects {
		if _, ok := in[s.SubjectID]; !ok {
			return false
		}
	}
	return true
}

// approveBlocked is why the viewer may not approve a class by the
// second-person rule, or "": they brought in some of its scores and someone
// else approves results.
func approveBlocked(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, user uuid.UUID) (string, error) {
	if user == uuid.Nil {
		return "", nil
	}
	var brought bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_score_uploads WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3 AND uploaded_by_user = $4)`,
		tenant, term, class, user).Scan(&brought); err != nil || !brought {
		return "", err
	}
	others, err := Holders(ctx, tx, tenant, access.SchoolResultsApprove)
	if err != nil {
		return "", err
	}
	others = slices.DeleteFunc(others, func(u uuid.UUID) bool { return u == user })
	if len(others) == 0 {
		return "", nil
	}
	names := make([]string, 0, len(others))
	for _, o := range others {
		if n := userName(ctx, tx, o); n != "" {
			names = append(names, n)
		}
	}
	who := "someone else who approves results"
	if len(names) > 0 {
		who = orList(names)
	}
	return "You brought in some of these scores, so " + who + " checks and approves them.", nil
}

func orList(xs []string) string {
	if len(xs) > 3 {
		xs = append(xs[:3:3], "others")
	}
	if len(xs) == 1 {
		return xs[0]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " or " + xs[len(xs)-1]
}

// --- approving, sending back, publishing ---

// ClassChecked is what approving, sending back or publishing did.
type ClassChecked struct {
	ClassID uuid.UUID `json:"class_id"`
	Class   string    `json:"class"`
	State   string    `json:"state"`
	// Comments is how many head's comments approving filled in from the
	// templates.
	Comments int `json:"comments"`
}

// Approve approves a class's results: every subject in, and not by its
// only checker when they brought in its scores. Blank head's comments are
// filled in from the school's templates.
func (s *Schools) Approve(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, v Viewer, by string) (ClassChecked, error) {
	if !v.Approve {
		return ClassChecked{}, ErrNotYours
	}
	if v.UserID == uuid.Nil {
		return ClassChecked{}, ErrPeopleOnly
	}
	// The class is taken before its scores are read, so no sheet, score or
	// record saved at the same moment lands after the check.
	if err := lockClass(ctx, tx, termID, class); err != nil {
		return ClassChecked{}, err
	}
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return ClassChecked{}, err
	}
	out := ClassChecked{ClassID: class, Class: c.cs.Class}
	a, err := approvalOf(ctx, tx, tenant, c.term.ID, class, true)
	if err != nil {
		return out, err
	}
	switch {
	case a != nil && a.State == ResultApproved:
		return out, refused("%s's results are approved already", c.cs.Class)
	case a != nil && a.State == ResultPublished:
		return out, refused("%s's results are published already", c.cs.Class)
	}
	if len(c.students) == 0 {
		return out, refused("no student is in %s for %s", c.cs.Class, c.term.Label())
	}
	in, err := subjectsIn(ctx, tx, tenant, c.term.ID, class)
	if err != nil {
		return out, err
	}
	var waiting []string
	for _, sub := range c.cs.Subjects {
		if _, ok := in[sub.SubjectID]; !ok {
			waiting = append(waiting, sub.Name)
		}
	}
	if len(c.cs.Subjects) == 0 || len(waiting) > 0 {
		return out, refused("%s isn't ready to approve: %s still to come in", c.cs.Class, andList(waiting))
	}
	why, err := approveBlocked(ctx, tx, tenant, c.term.ID, class, v.UserID)
	if err != nil {
		return out, err
	}
	if why != "" {
		return out, refused("%s", why)
	}
	if out.Comments, err = fillHeadComments(ctx, tx, tenant, c, by); err != nil {
		return out, err
	}
	name := whoIs(ctx, tx, v, by)
	var user *uuid.UUID
	if v.UserID != uuid.Nil {
		user = &v.UserID
	}
	// The results keep the subjects they are approved with (subjectsFor).
	kept := make([]uuid.UUID, 0, len(c.cs.Subjects))
	for _, sub := range c.cs.Subjects {
		kept = append(kept, sub.SubjectID)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO school_class_results (tenant_id, term_id, class_id, state, approved_by_user, approved_by, approved_at, subjects)
		VALUES ($1, $2, $3, 'approved', $4, $5, now(), $6)
		ON CONFLICT (term_id, class_id) DO UPDATE SET state = 'approved', approved_by_user = EXCLUDED.approved_by_user,
			approved_by = EXCLUDED.approved_by, approved_at = now(), updated_at = now(), subjects = EXCLUDED.subjects`, tenant, c.term.ID, class, user, name, kept); err != nil {
		return out, err
	}
	out.State = ResultApproved
	return out, nil
}

func andList(xs []string) string {
	switch len(xs) {
	case 0:
		return "its subjects"
	case 1:
		return xs[0]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}

// fillHeadComments fills each blank head's comment from the school's
// templates by the student's average, and works out again those it filled
// in the last time the class was approved: the average may have moved
// since. One the head typed is kept.
func fillHeadComments(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, by string) (int, error) {
	if _, err := tx.Exec(ctx, `UPDATE school_student_terms SET head_comment = '', head_from_template = false
		WHERE tenant_id = $1 AND term_id = $2 AND student_id = ANY($3) AND head_from_template`, tenant, c.term.ID, c.ids()); err != nil {
		return 0, err
	}
	now, err := resultsSetup(ctx, tx, tenant)
	if err != nil || len(now.CommentTemplates) == 0 {
		return 0, err
	}
	ids, texts := []uuid.UUID{}, []string{}
	for _, st := range c.work.students {
		if t := now.Template(st.Average); t != "" {
			ids, texts = append(ids, st.StudentID), append(texts, t)
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	tag, err := tx.Exec(ctx, `INSERT INTO school_student_terms (tenant_id, term_id, student_id, head_comment, updated_by, head_from_template)
		SELECT $1, $2, x.s, x.t, $5, true FROM unnest($3::uuid[], $4::text[]) AS x(s, t)
		ON CONFLICT (term_id, student_id) DO UPDATE SET head_comment = EXCLUDED.head_comment, updated_by = EXCLUDED.updated_by, updated_at = now(), head_from_template = true
		WHERE btrim(school_student_terms.head_comment) = ''`, tenant, c.term.ID, ids, texts, by)
	return int(tag.RowsAffected()), err
}

func checkReason(reason, what string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return reason, invalid("say why %s", what)
	}
	if utf8.RuneCountInString(reason) > MaxReason {
		return reason, invalid("the reason can be up to %d characters", MaxReason)
	}
	return reason, nil
}

// classOf is a class's name, for those who approve results.
func (s *Schools) classOf(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID) (ResultTerm, ClassSubjects, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return ResultTerm{}, ClassSubjects{}, err
	}
	t, err := resultTerm(ctx, tx, tenant, &termID)
	if err != nil {
		return t, ClassSubjects{}, err
	}
	cs, err := s.ClassSubjectsOf(ctx, tx, tenant, class, &t.SessionID)
	return t, cs, err
}

// Reopen sends an approved class back to collecting, with why; those who
// brought in its scores are told, and the class teacher, whose comments,
// attendance and ratings it may be for.
func (s *Schools) Reopen(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, reason string, v Viewer, by string) (ClassChecked, error) {
	if !v.Approve {
		return ClassChecked{}, ErrNotYours
	}
	t, cs, err := s.classOf(ctx, tx, tenant, termID, class)
	if err != nil {
		return ClassChecked{}, err
	}
	out := ClassChecked{ClassID: class, Class: cs.Class}
	if reason, err = checkReason(reason, "it goes back"); err != nil {
		return out, err
	}
	if err := lockClass(ctx, tx, t.ID, class); err != nil {
		return out, err
	}
	a, err := approvalOf(ctx, tx, tenant, t.ID, class, true)
	if err != nil {
		return out, err
	}
	switch {
	case a != nil && a.State == ResultPublished:
		return out, refused("%s's results are published: ask for a correction instead", cs.Class)
	case a == nil || a.State != ResultApproved:
		return out, refused("%s's results aren't approved: there is nothing to send back", cs.Class)
	}
	name := whoIs(ctx, tx, v, by)
	if _, err := tx.Exec(ctx, `UPDATE school_class_results SET state = 'sent_back', sent_back_by = $4, sent_back_at = now(), sent_back_reason = $5, updated_at = now()
		WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3`, tenant, t.ID, class, name, reason); err != nil {
		return out, err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT uploaded_by_user FROM school_score_uploads WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3 AND uploaded_by_user IS NOT NULL AND uploaded_by_user <> $4`,
		tenant, t.ID, class, v.UserID)
	if err != nil {
		return out, err
	}
	users, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return out, err
	}
	if ct := cs.ClassTeacher; ct != nil && ct.UserID != v.UserID && !slices.Contains(users, ct.UserID) {
		users = append(users, ct.UserID)
	}
	if len(users) > 0 {
		if err := notices.AddTx(ctx, tx, tenant, users, notices.Notice{Kind: "school_results_sent_back", Level: notices.Warning,
			Title: cs.Class + "'s results were sent back", Body: name + ": " + reason, Link: classLink(t.ID, class)}); err != nil {
			return out, err
		}
	}
	in, err := subjectsIn(ctx, tx, tenant, t.ID, class)
	if err != nil {
		return out, err
	}
	n := 0
	for _, sub := range cs.Subjects {
		if _, ok := in[sub.SubjectID]; ok {
			n++
		}
	}
	out.State = stateOf(n, len(cs.Subjects))
	return out, nil
}

// Publish publishes an approved class's results: they are final, and
// change only by a correction.
func (s *Schools) Publish(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, v Viewer, by string) (ClassChecked, error) {
	if !v.Approve {
		return ClassChecked{}, ErrNotYours
	}
	t, cs, err := s.classOf(ctx, tx, tenant, termID, class)
	if err != nil {
		return ClassChecked{}, err
	}
	out := ClassChecked{ClassID: class, Class: cs.Class}
	if err := lockClass(ctx, tx, t.ID, class); err != nil {
		return out, err
	}
	a, err := approvalOf(ctx, tx, tenant, t.ID, class, true)
	if err != nil {
		return out, err
	}
	switch {
	case a != nil && a.State == ResultPublished:
		return out, refused("%s's results are published already", cs.Class)
	case a == nil || a.State != ResultApproved:
		return out, refused("%s's results aren't approved yet: approve them before publishing", cs.Class)
	}
	if _, err := tx.Exec(ctx, `UPDATE school_class_results SET state = 'published', published_by = $4, published_at = now(), updated_at = now()
		WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3`, tenant, t.ID, class, whoIs(ctx, tx, v, by)); err != nil {
		return out, err
	}
	// Publishing makes each student's report card (cards.go).
	if _, err := s.makeClassCards(ctx, tx, tenant, t.ID, class, v.UserID, CardPublished, by); err != nil {
		return out, err
	}
	// And tells the families (resultsfamily.go).
	if _, err := s.tellClassFamilies(ctx, tx, tenant, t.ID, class, by); err != nil {
		return out, err
	}
	if err := s.addToLaterCards(ctx, tx, tenant, t.ID, class, v.UserID, by); err != nil {
		return out, err
	}
	out.State = ResultPublished
	return out, nil
}

// addToLaterCards makes again the session's last term's cards, published
// before this earlier term was, with its scores now in their session
// figures. Their families are told of this term just now, with a link
// that shows both: no second message goes.
func (s *Schools) addToLaterCards(ctx context.Context, tx pgx.Tx, tenant, term, class, user uuid.UUID, by string) error {
	list, err := laterCards(ctx, tx, tenant, term, class)
	if err != nil {
		return err
	}
	for _, x := range list {
		if _, err := s.makeClassCards(ctx, tx, tenant, x.term, x.class, user, CardCorrection, by); err != nil {
			return err
		}
	}
	return nil
}

// PublishedTerm is what publishing every approved class did.
type PublishedTerm struct {
	Term    ResultTerm `json:"term"`
	Classes []string   `json:"classes"`
}

// PublishAll publishes every approved class in a term.
func (s *Schools) PublishAll(ctx context.Context, tx pgx.Tx, tenant, termID uuid.UUID, v Viewer, by string) (PublishedTerm, error) {
	if !v.Approve {
		return PublishedTerm{}, ErrNotYours
	}
	if err := need(ctx, tx, tenant); err != nil {
		return PublishedTerm{}, err
	}
	t, err := resultTerm(ctx, tx, tenant, &termID)
	if err != nil {
		return PublishedTerm{}, err
	}
	out := PublishedTerm{Term: t, Classes: []string{}}
	rows, err := tx.Query(ctx, `UPDATE school_class_results r SET state = 'published', published_by = $3, published_at = now(), updated_at = now()
		FROM school_classes c WHERE c.id = r.class_id AND r.tenant_id = $1 AND r.term_id = $2 AND r.state = 'approved'
		RETURNING r.class_id, c.name, c.arm, c.class_order`, tenant, t.ID, whoIs(ctx, tx, v, by))
	if err != nil {
		return out, err
	}
	type cls struct {
		id    uuid.UUID
		name  string
		order int
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (cls, error) {
		var c cls
		var name, arm string
		err := r.Scan(&c.id, &name, &arm, &c.order)
		c.name = Label(name, arm)
		return c, err
	})
	if err != nil {
		return out, err
	}
	if len(list) == 0 {
		return out, refused("no class's results are approved in %s yet", t.Label())
	}
	slices.SortFunc(list, func(a, b cls) int {
		if a.order != b.order {
			return a.order - b.order
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	for _, c := range list {
		if _, err := s.makeClassCards(ctx, tx, tenant, t.ID, c.id, v.UserID, CardPublished, by); err != nil {
			return out, err
		}
		if _, err := s.tellClassFamilies(ctx, tx, tenant, t.ID, c.id, by); err != nil {
			return out, err
		}
		if err := s.addToLaterCards(ctx, tx, tenant, t.ID, c.id, v.UserID, by); err != nil {
			return out, err
		}
		out.Classes = append(out.Classes, c.name)
	}
	return out, nil
}

// --- the head's comments ---

// HeadComment is a head's comment typed for a student.
type HeadComment struct {
	StudentID uuid.UUID `json:"student_id"`
	Comment   string    `json:"comment"`
}

// HeadCommentsEdit is a save from the head's comments page.
type HeadCommentsEdit struct {
	Students []HeadComment `json:"students"`
}

// SaveHeadComments saves the head's comments typed for a class, by those
// who approve results, before it is approved.
func (s *Schools) SaveHeadComments(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, edit HeadCommentsEdit, v Viewer, by string) (SavedRecords, error) {
	if !v.Approve {
		return SavedRecords{}, ErrNotYours
	}
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return SavedRecords{}, err
	}
	if err := locked(ctx, tx, tenant, c.term.ID, class, c.cs.Class); err != nil {
		return SavedRecords{}, err
	}
	if len(edit.Students) > 1000 {
		return SavedRecords{}, invalid("up to 1000 students at once")
	}
	names := map[uuid.UUID]string{}
	for _, st := range c.work.students {
		names[st.StudentID] = st.Name
	}
	ids := c.ids()
	recs, err := loadRecords(ctx, tx, tenant, c.term.ID, ids)
	if err != nil {
		return SavedRecords{}, err
	}
	untypedHeads(recs)
	seen := map[uuid.UUID]bool{}
	for i := range edit.Students {
		e := &edit.Students[i]
		name, ok := names[e.StudentID]
		if !ok {
			return SavedRecords{}, invalid("a student given isn't in %s this term", c.cs.Class)
		}
		if seen[e.StudentID] {
			return SavedRecords{}, invalid("%s is given twice", name)
		}
		seen[e.StudentID] = true
		e.Comment = strings.TrimSpace(e.Comment)
		if utf8.RuneCountInString(e.Comment) > MaxComment {
			return SavedRecords{}, invalid("%s: the head's comment can be up to %d characters", name, MaxComment)
		}
	}
	out := SavedRecords{ClassID: class, Class: c.cs.Class, DaysOpen: classDaysOpen(recs)}
	for _, e := range edit.Students {
		r := recs[e.StudentID]
		if r.head == e.Comment {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_student_terms (tenant_id, term_id, student_id, head_comment, updated_by) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (term_id, student_id) DO UPDATE SET head_comment = EXCLUDED.head_comment, updated_by = EXCLUDED.updated_by, updated_at = now(), head_from_template = false`,
			tenant, c.term.ID, e.StudentID, e.Comment, by); err != nil {
			return out, err
		}
		r.head = e.Comment
		recs[e.StudentID] = r
		out.Students++
	}
	out.Filled = countRecords(ids, recs, c.setup.Ratings)
	return out, nil
}

// --- a score changed in Taskiem ---

// ScoresEdit is one subject's scores for a student, by assessment (null:
// blank).
type ScoresEdit struct {
	SubjectID uuid.UUID  `json:"subject_id"`
	Scores    []*float64 `json:"scores"`
}

// ScoreMove is one assessment's score changed.
type ScoreMove struct {
	Assessment string   `json:"assessment"`
	Was        *float64 `json:"was"`
	Now        *float64 `json:"now"`
}

// ResultChange is what a change does to one student's subject.
type ResultChange struct {
	StudentID   uuid.UUID   `json:"student_id"`
	Student     string      `json:"student"`
	SubjectID   uuid.UUID   `json:"subject_id"`
	Subject     string      `json:"subject"`
	Scores      []ScoreMove `json:"scores"`
	WasTotal    *float64    `json:"was_total"` // null: no scores
	NowTotal    *float64    `json:"now_total"`
	WasGrade    string      `json:"was_grade"`
	NowGrade    string      `json:"now_grade"`
	WasPosition int         `json:"was_position"` // in the class; 0 when not ranked or not shown
	NowPosition int         `json:"now_position"`
	NowTied     bool        `json:"now_tied"`
}

// ChangeSummary is what a change does to a class: each student's subject
// changed (the first 50), and how many students' positions move.
type ChangeSummary struct {
	Changes   []ResultChange `json:"changes"`
	More      int            `json:"more"`
	Students  int            `json:"students"`  // students with a subject changed
	Positions int            `json:"positions"` // students whose position moves
	// Records are the students whose days, class teacher's comment or
	// ratings a class sheet changes (the first 50), and how many.
	Records        []RecordChange `json:"records"`
	RecordStudents int            `json:"record_students"`
}

// RecordChange is what a class sheet changes in one student's record.
type RecordChange struct {
	StudentID uuid.UUID `json:"student_id"`
	Student   string    `json:"student"`
	// What: recordDaysIn and the rest.
	What []string `json:"what"`
}

// What of a student's record a class sheet carries.
const (
	recordDaysIn   = "days present"
	recordDaysOpen = "days open"
	recordComment  = "class teacher's comment"
	recordRatings  = "ratings"
)

// recordChanges are what a sheet's rows change in the stored records:
// only the columns it carries, as saveSheet saves them.
func recordChanges(rows []sheetRow, cols sheetCols, recs map[uuid.UUID]storedRecord) ([]RecordChange, int) {
	out, n := []RecordChange{}, 0
	sameInt := func(a, b *int) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
	for _, r := range rows {
		old := recs[r.student.ID]
		var what []string
		if cols.daysIn >= 0 && !sameInt(old.daysPresent, r.daysIn) {
			what = append(what, recordDaysIn)
		}
		if cols.daysOpen >= 0 && !sameInt(old.daysOpen, r.daysOpen) {
			what = append(what, recordDaysOpen)
		}
		if cols.comment >= 0 {
			c := ""
			if r.comment != nil {
				c = *r.comment
			}
			if c != old.comment {
				what = append(what, recordComment)
			}
		}
		if len(cols.ratings) > 0 && !maps.Equal(old.ratings, r.ratings) && (len(old.ratings) > 0 || len(r.ratings) > 0) {
			what = append(what, recordRatings)
		}
		if len(what) == 0 {
			continue
		}
		n++
		if len(out) < 50 {
			out = append(out, RecordChange{StudentID: r.student.ID, Student: r.student.Name, What: what})
		}
	}
	return out, n
}

// basedOn is a fingerprint of the scores (and, for a class sheet carrying
// them, the records) a correction covers, as they are now: a correction is
// applied only while they are as it was asked against.
func basedOn(was termScores, recs map[uuid.UUID]storedRecord, students, subjects []uuid.UUID) string {
	students, subjects = slices.Clone(students), slices.Clone(subjects)
	slices.SortFunc(students, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	slices.SortFunc(subjects, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	h := sha256.New()
	for _, st := range students {
		fmt.Fprintf(h, "s:%s;", st)
		for _, sub := range subjects {
			v, _ := json.Marshal(hundredthsOf(was[st][sub]))
			fmt.Fprintf(h, "%s=%s;", sub, v)
		}
		if recs != nil {
			r := recs[st]
			keys := slices.Sorted(maps.Keys(r.ratings))
			days, _ := json.Marshal([]*int{r.daysPresent, r.daysOpen})
			fmt.Fprintf(h, "r:%s:%q:", days, r.comment)
			for _, k := range keys {
				fmt.Fprintf(h, "%q=%d,", k, r.ratings[k])
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// sheetTarget is the students and subjects a sheet's rows carry scores for.
func sheetTarget(rows []sheetRow) ([]uuid.UUID, []uuid.UUID) {
	var students []uuid.UUID
	subs := map[uuid.UUID]bool{}
	for _, r := range rows {
		students = append(students, r.student.ID)
		for sc := range r.scores {
			subs[sc.subject.SubjectID] = true
		}
	}
	return students, slices.Collect(maps.Keys(subs))
}

func carriesRecords(cols sheetCols) bool {
	return cols.daysIn >= 0 || cols.daysOpen >= 0 || cols.comment >= 0 || len(cols.ratings) > 0
}

// actorUser is the person behind a change: the viewer, else the person
// whose key or workflow made it.
func actorUser(ctx context.Context, tx pgx.Tx, userID uuid.UUID, by string) (*uuid.UUID, error) {
	if userID != uuid.Nil {
		return &userID, nil
	}
	return personOf(ctx, tx, by)
}

// scoreValues reads one subject's scores as typed, against the set-up.
func scoreValues(scores []*float64, setup ResultsSetup) ([]*int64, error) {
	if len(scores) != len(setup.Assessments) {
		return nil, invalid("give a score for each of %d assessments (blank for none)", len(setup.Assessments))
	}
	out := make([]*int64, len(scores))
	for i, v := range scores {
		if v == nil {
			continue
		}
		a := setup.Assessments[i]
		n := *v
		switch {
		case math.IsNaN(n) || math.IsInf(n, 0) || n < 0:
			return nil, invalid("%s can't be below 0", a.Name)
		case n > float64(a.Max)+1e-9:
			return nil, invalid("%s is out of %d", a.Name, a.Max)
		case math.Abs(math.Round(n*100)/100-n) > 1e-9:
			return nil, invalid("%s: up to two decimal places", a.Name)
		}
		out[i] = ptr(int64(math.Round(n * 100)))
	}
	return out, nil
}

func hundredthsOf(xs []*int64) []*float64 {
	out := make([]*float64, len(xs))
	for i, x := range xs {
		if x != nil {
			out[i] = ptr(hundredths(*x))
		}
	}
	return out
}

// sameHundredths: an exam not brought in yet (loadScores) is as blank.
func sameHundredths(a, b []*int64) bool {
	n := max(len(a), len(b))
	a, b = append(slices.Clone(a), make([]*int64, n-len(a))...), append(slices.Clone(b), make([]*int64, n-len(b))...)
	for i := range a {
		if (a[i] == nil) != (b[i] == nil) || (a[i] != nil && *a[i] != *b[i]) {
			return false
		}
	}
	return true
}

func blankAll(xs []*int64) bool {
	for _, x := range xs {
		if x != nil {
			return false
		}
	}
	return true
}

// summarise is what new scores do to a class: worked out with and without.
func summarise(c classTerm, was, now termScores) ChangeSummary {
	before := work(c.setup, c.cs.Subjects, c.students, was)
	after := work(c.setup, c.cs.Subjects, c.students, now)
	pos := func(r termResult) map[uuid.UUID]StudentResult {
		m := map[uuid.UUID]StudentResult{}
		for _, st := range r.students {
			m[st.StudentID] = st
		}
		return m
	}
	b, a := pos(before), pos(after)
	out := ChangeSummary{Changes: []ResultChange{}, Records: []RecordChange{}}
	for _, st := range after.students {
		old := b[st.StudentID]
		if c.setup.ShowPositions && old.Position != st.Position {
			out.Positions++
		}
		changed := false
		for _, sub := range c.cs.Subjects {
			o, n := was[st.StudentID][sub.SubjectID], now[st.StudentID][sub.SubjectID]
			if sameHundredths(o, n) || (o == nil && blankAll(n)) || (n == nil && blankAll(o)) {
				continue
			}
			changed = true
			if len(out.Changes) >= 50 {
				out.More++
				continue
			}
			x := ResultChange{StudentID: st.StudentID, Student: st.Name, SubjectID: sub.SubjectID, Subject: sub.Name, Scores: []ScoreMove{}}
			for i, as := range c.setup.Assessments {
				var ov, nv *int64
				if i < len(o) {
					ov = o[i]
				}
				if i < len(n) {
					nv = n[i]
				}
				if sameHundredths([]*int64{ov}, []*int64{nv}) {
					continue
				}
				m := ScoreMove{Assessment: as.Name}
				if ov != nil {
					m.Was = ptr(hundredths(*ov))
				}
				if nv != nil {
					m.Now = ptr(hundredths(*nv))
				}
				x.Scores = append(x.Scores, m)
			}
			for _, ss := range old.Subjects {
				if ss.SubjectID == sub.SubjectID {
					x.WasTotal, x.WasGrade = ptr(ss.Total), ss.Grade
				}
			}
			for _, ss := range a[st.StudentID].Subjects {
				if ss.SubjectID == sub.SubjectID {
					x.NowTotal, x.NowGrade = ptr(ss.Total), ss.Grade
				}
			}
			if c.setup.ShowPositions {
				x.WasPosition, x.NowPosition, x.NowTied = old.Position, st.Position, st.Tied
			}
			out.Changes = append(out.Changes, x)
		}
		if changed {
			out.Students++
		}
	}
	return out
}

func copyScores(in termScores) termScores {
	out := termScores{}
	for st, subs := range in {
		out[st] = map[uuid.UUID][]*int64{}
		for sub, xs := range subs {
			out[st][sub] = slices.Clone(xs)
		}
	}
	return out
}

func (c classTerm) scoresNow(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (termScores, error) {
	ids := make([]uuid.UUID, len(c.students))
	for i, st := range c.students {
		ids[i] = st.ID
	}
	return loadScores(ctx, tx, tenant, c.term.ID, c.setup, ids)
}

// scoreTarget finds a student's class this term and the subject.
func (s *Schools) scoreTarget(ctx context.Context, tx pgx.Tx, tenant, termID, student, subject uuid.UUID, v Viewer) (classTerm, enrolledStudent, ClassSubject, error) {
	var c classTerm
	if err := need(ctx, tx, tenant); err != nil {
		return c, enrolledStudent{}, ClassSubject{}, err
	}
	var class uuid.UUID
	err := tx.QueryRow(ctx, `SELECT class_id FROM school_enrollments WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`, tenant, termID, student).Scan(&class)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, enrolledStudent{}, ClassSubject{}, ErrNotFound
	}
	if err != nil {
		return c, enrolledStudent{}, ClassSubject{}, err
	}
	if c, err = s.workClass(ctx, tx, tenant, termID, class, v); err != nil {
		return c, enrolledStudent{}, ClassSubject{}, err
	}
	var st enrolledStudent
	for _, x := range c.students {
		if x.ID == student {
			st = x
		}
	}
	for _, sub := range c.cs.Subjects {
		if sub.SubjectID == subject {
			return c, st, sub, nil
		}
	}
	return c, st, ClassSubject{}, invalid("%s does not take that subject in %s", c.cs.Class, c.term.Session)
}

// writeScores replaces one student's subject scores, as an upload of its
// own kind so the class's history shows it. A blank typed for an
// assessment nobody in the class has yet is not saved as absent: its scores
// are still to come in.
func writeScores(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, st enrolledStudent, sub ClassSubject, vals []*int64, isNew bool, kind, note string, userID uuid.UUID, by string) error {
	setup, _ := json.Marshal(c.setup)
	if _, err := tx.Exec(ctx, `INSERT INTO school_term_results_setup (tenant_id, term_id, setup) VALUES ($1, $2, $3) ON CONFLICT (term_id) DO NOTHING`, tenant, c.term.ID, setup); err != nil {
		return err
	}
	user, err := actorUser(ctx, tx, userID, by)
	if err != nil {
		return err
	}
	h := sha256.New()
	scores, _ := json.Marshal(hundredthsOf(vals))
	fmt.Fprintf(h, "%s:%s:%s:%s", c.term.ID, st.ID, sub.SubjectID, scores)
	changes, _ := json.Marshal([]SubjectChange{{Subject: sub.Name, Changed: 1, New: isNew}})
	upload := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO school_score_uploads (id, tenant_id, term_id, class_id, subject_id, file_name, file_hash, subjects, students, changes, uploaded_by_user, created_by, kind, note, student_id)
		VALUES ($1, $2, $3, $4, $5, '', $6, $7, 1, $8, $9, $10, $11, $12, $13)`, upload, tenant, c.term.ID, c.cs.ClassID, sub.SubjectID,
		hex.EncodeToString(h.Sum(nil))[:32], []uuid.UUID{sub.SubjectID}, changes, user, by, kind, note, st.ID); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT assessment FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = $3 AND student_id = ANY($4)`, tenant, c.term.ID, sub.SubjectID, c.ids())
	if err != nil {
		return err
	}
	begun, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = $3 AND student_id = $4`, tenant, c.term.ID, sub.SubjectID, st.ID); err != nil {
		return err
	}
	batch := &pgx.Batch{}
	for i, a := range c.setup.Assessments {
		if kind == UploadEdit && vals[i] == nil && !blankAll(vals) && !slices.Contains(begun, a.Name) {
			continue
		}
		var v *float64
		if vals[i] != nil {
			v = ptr(hundredths(*vals[i]))
		}
		batch.Queue(`INSERT INTO school_scores (tenant_id, term_id, student_id, subject_id, assessment, value, upload_id) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			tenant, c.term.ID, st.ID, sub.SubjectID, a.Name, v, upload)
	}
	return tx.SendBatch(ctx, batch).Close()
}

// ChangedScores is what a score change did.
type ChangedScores struct {
	ClassID uuid.UUID     `json:"class_id"`
	Class   string        `json:"class"`
	Changed bool          `json:"changed"`
	Summary ChangeSummary `json:"summary"`
}

// EditScores changes one student's scores in a subject before the class is
// approved: by those who set results up, or the subject's teacher.
func (s *Schools) EditScores(ctx context.Context, tx pgx.Tx, tenant, termID, student uuid.UUID, edit ScoresEdit, v Viewer, by string) (ChangedScores, error) {
	c, st, sub, err := s.scoreTarget(ctx, tx, tenant, termID, student, edit.SubjectID, v)
	if err != nil {
		return ChangedScores{}, err
	}
	if !v.Manage && !c.who.subjects[sub.SubjectID] {
		return ChangedScores{}, ErrNotYours
	}
	if err := locked(ctx, tx, tenant, c.term.ID, c.cs.ClassID, c.cs.Class); err != nil {
		return ChangedScores{}, err
	}
	vals, err := scoreValues(edit.Scores, c.setup)
	if err != nil {
		return ChangedScores{}, err
	}
	out := ChangedScores{ClassID: c.cs.ClassID, Class: c.cs.Class}
	was, err := c.scoresNow(ctx, tx, tenant)
	if err != nil {
		return out, err
	}
	now := copyScores(was)
	if now[st.ID] == nil {
		now[st.ID] = map[uuid.UUID][]*int64{}
	}
	old, had := was[st.ID][sub.SubjectID]
	now[st.ID][sub.SubjectID] = vals
	if out.Summary = summarise(c, was, now); had && sameHundredths(old, vals) {
		return out, nil
	}
	before, err := subjectsIn(ctx, tx, tenant, c.term.ID, c.cs.ClassID)
	if err != nil {
		return out, err
	}
	if err := writeScores(ctx, tx, tenant, c, st, sub, vals, !had, UploadEdit, "", v.UserID, by); err != nil {
		return out, err
	}
	out.Changed = true
	// A student a reading skipped may have been all the class waited for.
	return out, tellReady(ctx, tx, tenant, sheetFor{term: c.term, class: c.cs}, before, v.UserID, by)
}

// --- corrections after publishing ---

// CorrectionAsk asks for a correction to a published class: one student's
// subject scores, or a sheet (a subject's, or the class's when subject_id
// is left out). Without confirm it is checked and what it would change
// shown; with confirm, the check's hash, it is asked.
type CorrectionAsk struct {
	Kind      string     `json:"kind"`
	ClassID   *uuid.UUID `json:"class_id"`
	StudentID *uuid.UUID `json:"student_id"`
	SubjectID *uuid.UUID `json:"subject_id"`
	Scores    []*float64 `json:"scores"`
	FileName  string     `json:"file_name"`
	File      []byte     `json:"file"`
	Reason    string     `json:"reason"`
	Confirm   string     `json:"confirm"`
}

// Correction is a correction asked for, as the class's page lists it.
type Correction struct {
	ID             uuid.UUID     `json:"id"`
	Kind           string        `json:"kind"`
	ClassID        uuid.UUID     `json:"class_id"`
	Student        string        `json:"student"`
	Subject        string        `json:"subject"`
	FileName       string        `json:"file_name"`
	Summary        ChangeSummary `json:"summary"`
	Reason         string        `json:"reason"`
	State          string        `json:"state"`
	AskedBy        string        `json:"asked_by"`
	AskedAt        time.Time     `json:"asked_at"`
	DecidedBy      string        `json:"decided_by"`
	DecidedAt      *time.Time    `json:"decided_at"`
	DecisionReason string        `json:"decision_reason"`
	// MayDecide: the viewer approves results and did not ask for it.
	MayDecide bool `json:"may_decide"`
	// Effect is what approving it does (decision "check") or just did
	// (decision "approve"); null otherwise.
	Effect  *CorrectionEffect `json:"effect"`
	askedBy *uuid.UUID
}

// CorrectionEffect is what approving a correction does: the report cards
// it makes again (in the class, and in the session's last term where it is
// published), and the families messaged at once: those whose own child's
// result changed. Unreached are the families there is no way to message.
type CorrectionEffect struct {
	Cards     int `json:"cards"`
	Families  int `json:"families"`
	Unreached int `json:"unreached"`
}

// CorrectionPlan is a correction checked: what it changes, and the hash to
// ask with; Correction is set once it is asked.
type CorrectionPlan struct {
	Class      string        `json:"class"`
	Summary    ChangeSummary `json:"summary"`
	Hash       string        `json:"hash"`
	Correction *Correction   `json:"correction"`
	Sheet      *SheetPlan    `json:"sheet,omitempty"`
}

// published class: a correction needs one.
func (s *Schools) correctionClass(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm) error {
	a, err := approvalOf(ctx, tx, tenant, c.term.ID, c.cs.ClassID, false)
	if err != nil {
		return err
	}
	if a == nil || a.State != ResultPublished {
		return refused("%s's results aren't published: change them directly, no correction is needed", c.cs.Class)
	}
	return nil
}

// AskCorrection checks a correction and, confirmed, asks for it: those who
// approve results (but the asker) are told.
func (s *Schools) AskCorrection(ctx context.Context, tx pgx.Tx, tenant, termID uuid.UUID, ask CorrectionAsk, v Viewer, by string) (CorrectionPlan, error) {
	if !v.Manage && !v.Approve {
		return CorrectionPlan{}, ErrNotYours
	}
	reason, err := checkReason(ask.Reason, "the correction is needed")
	if err != nil && ask.Confirm != "" {
		return CorrectionPlan{}, err
	}
	asker, err := actorUser(ctx, tx, v.UserID, by)
	if err != nil {
		return CorrectionPlan{}, err
	}
	deciders, err := Holders(ctx, tx, tenant, access.SchoolResultsApprove)
	if err != nil {
		return CorrectionPlan{}, err
	}
	if asker != nil {
		deciders = slices.DeleteFunc(deciders, func(u uuid.UUID) bool { return u == *asker })
	}
	if len(deciders) == 0 {
		return CorrectionPlan{}, refused("no one else approves results here, so no one could decide this correction: give a second person the Head teacher role under Members first")
	}
	full := Viewer{UserID: v.UserID, Manage: true, Approve: v.Approve}
	var (
		based     string
		c         classTerm
		plan      CorrectionPlan
		student   *uuid.UUID
		subject   *uuid.UUID
		scoresRaw []byte
		file      []byte
		fileName  string
		names     [2]string
	)
	h := sha256.New()
	switch ask.Kind {
	case CorrectionScore:
		if ask.StudentID == nil || ask.SubjectID == nil {
			return plan, invalid("give the student and the subject")
		}
		var st enrolledStudent
		var sub ClassSubject
		if c, st, sub, err = s.scoreTarget(ctx, tx, tenant, termID, *ask.StudentID, *ask.SubjectID, full); err != nil {
			return plan, err
		}
		if err := s.correctionClass(ctx, tx, tenant, c); err != nil {
			return plan, err
		}
		vals, err := scoreValues(ask.Scores, c.setup)
		if err != nil {
			return plan, err
		}
		was, err := c.scoresNow(ctx, tx, tenant)
		if err != nil {
			return plan, err
		}
		if old, ok := was[st.ID][sub.SubjectID]; (ok && sameHundredths(old, vals)) || (!ok && blankAll(vals)) {
			return plan, invalid("these are %s's %s scores already", st.Name, sub.Name)
		}
		now := copyScores(was)
		if now[st.ID] == nil {
			now[st.ID] = map[uuid.UUID][]*int64{}
		}
		now[st.ID][sub.SubjectID] = vals
		plan.Summary = summarise(c, was, now)
		based = basedOn(was, nil, []uuid.UUID{st.ID}, []uuid.UUID{sub.SubjectID})
		student, subject, names = &st.ID, &sub.SubjectID, [2]string{st.Name, sub.Name}
		scoresRaw, _ = json.Marshal(hundredthsOf(vals))
		fmt.Fprintf(h, "score:%s:%s:%s", st.ID, sub.SubjectID, scoresRaw)
	case CorrectionSheet:
		if ask.ClassID == nil {
			return plan, invalid("give the class")
		}
		if c, err = s.workClass(ctx, tx, tenant, termID, *ask.ClassID, full); err != nil {
			return plan, err
		}
		if err := s.correctionClass(ctx, tx, tenant, c); err != nil {
			return plan, err
		}
		fileName = strings.TrimSpace(ask.FileName)
		if fileName == "" || len(fileName) > 200 {
			return plan, invalid("give the file's name, such as jss1-first-term.xlsx")
		}
		f, err := s.sheetFor(ctx, tx, tenant, c.term.ID, c.cs.ClassID, ask.SubjectID, full)
		if err != nil {
			return plan, err
		}
		sp, rows, cols, err := s.readSheet(ctx, tx, tenant, f, fileName, ask.File)
		if err != nil {
			return plan, err
		}
		was, err := c.scoresNow(ctx, tx, tenant)
		if err != nil {
			return plan, err
		}
		plan.Summary = summarise(c, was, sheetScores(was, rows, c.setup))
		var recs map[uuid.UUID]storedRecord
		if f.subject == nil && carriesRecords(cols) {
			if recs, err = loadRecords(ctx, tx, tenant, c.term.ID, c.ids()); err != nil {
				return plan, err
			}
			plan.Summary.Records, plan.Summary.RecordStudents = recordChanges(rows, cols, recs)
		}
		if plan.Summary.Students == 0 && plan.Summary.RecordStudents == 0 {
			return plan, invalid("the sheet changes no score or record: there is nothing to correct")
		}
		students, subjects := sheetTarget(rows)
		based = basedOn(was, recs, students, subjects)
		plan.Sheet = &sp
		subject, file = ask.SubjectID, ask.File
		if f.subject != nil {
			names[1] = f.subject.Name
		}
		fmt.Fprintf(h, "sheet:%s", sp.Hash)
	default:
		return plan, invalid("a correction is a score or a sheet")
	}
	if err := oneCorrection(ctx, tx, tenant, c, plan.Summary); err != nil {
		return plan, err
	}
	plan.Class = c.cs.Class
	plan.Hash = hex.EncodeToString(h.Sum(nil))[:32]
	if ask.Confirm == "" {
		return plan, nil
	}
	if ask.Confirm != plan.Hash {
		return plan, refused("the correction is not the one checked: check it again before asking")
	}
	stored := plan.Summary
	stored.Changes = slices.Clone(stored.Changes)
	for i := range stored.Changes {
		stored.Changes[i].Student = ""
	}
	stored.Records = slices.Clone(stored.Records)
	for i := range stored.Records {
		stored.Records[i].Student = ""
	}
	summary, _ := json.Marshal(stored)
	askerName := whoIs(ctx, tx, v, by)
	id := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO school_results_corrections (id, tenant_id, term_id, class_id, kind, student_id, subject_id, scores, file_name, file, summary, reason, asked_by_user, asked_by, based_on)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`, id, tenant, c.term.ID, c.cs.ClassID, ask.Kind, student, subject,
		scoresRaw, fileName, file, summary, reason, asker, askerName, based); err != nil {
		return plan, err
	}
	what := names[0] + "'s " + names[1]
	if ask.Kind == CorrectionSheet {
		what = "a sheet (" + fileName + ")"
	}
	not := uuid.Nil
	if asker != nil {
		not = *asker
	}
	if err := tellApprovers(ctx, tx, tenant, not, notices.Notice{Kind: "school_results_correction", Level: notices.Warning,
		Title: "A correction to " + c.cs.Class + "'s results is waiting",
		Body:  askerName + " asks to change " + what + ": " + reason, Link: classLink(c.term.ID, c.cs.ClassID)}); err != nil {
		return plan, err
	}
	list, err := corrections(ctx, tx, tenant, c.term.ID, c.cs.ClassID, v, &id, namesOf(c.students))
	if err != nil || len(list) == 0 {
		return plan, err
	}
	plan.Correction = &list[0]
	return plan, nil
}

// oneCorrection refuses a correction to a score another one waiting
// already changes: approving either would leave the other to be declined.
// It looks at the changes kept with each (the first 50); one missed is
// still refused when it is decided, the scores having changed.
func oneCorrection(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, s ChangeSummary) error {
	rows, err := tx.Query(ctx, `SELECT summary FROM school_results_corrections WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3 AND state = 'waiting'`, tenant, c.term.ID, c.cs.ClassID)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return err
	}
	type score struct{ student, subject uuid.UUID }
	open := map[score]bool{}
	for _, raw := range list {
		var x ChangeSummary
		if err := json.Unmarshal(raw, &x); err != nil {
			return err
		}
		for _, k := range x.Changes {
			open[score{k.StudentID, k.SubjectID}] = true
		}
	}
	for _, k := range s.Changes {
		if open[score{k.StudentID, k.SubjectID}] {
			return refused("a correction to %s's %s is waiting already: it is approved or declined first", k.Student, k.Subject)
		}
	}
	return nil
}

// sheetScores is the class's scores with a sheet's put in.
func sheetScores(was termScores, rows []sheetRow, setup ResultsSetup) termScores {
	at := map[string]int{}
	for i, a := range setup.Assessments {
		at[a.Name] = i
	}
	now := copyScores(was)
	for _, r := range rows {
		if now[r.student.ID] == nil {
			now[r.student.ID] = map[uuid.UUID][]*int64{}
		}
		fresh := map[uuid.UUID]bool{}
		for sc, v := range r.scores {
			sub := sc.subject.SubjectID
			if !fresh[sub] {
				now[r.student.ID][sub] = make([]*int64, len(setup.Assessments))
				fresh[sub] = true
			}
			if i, ok := at[sc.assessment.Name]; ok && v != nil {
				now[r.student.ID][sub][i] = ptr(int64(math.Round(*v * 100)))
			}
		}
	}
	return now
}

// corrections are a class's corrections, newest first (one, given id).
func corrections(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, v Viewer, id *uuid.UUID, names map[uuid.UUID]string) ([]Correction, error) {
	rows, err := tx.Query(ctx, `SELECT k.id, k.kind, k.class_id, k.student_id, COALESCE(sub.name, ''), k.file_name, k.summary, k.reason, k.state,
			k.asked_by, k.asked_at, k.decided_by, k.decided_at, k.decision_reason, k.asked_by_user
		FROM school_results_corrections k LEFT JOIN school_subjects sub ON sub.id = k.subject_id
		WHERE k.tenant_id = $1 AND k.term_id = $2 AND k.class_id = $3 AND ($4::uuid IS NULL OR k.id = $4)
		ORDER BY (k.state = 'waiting') DESC, k.asked_at DESC LIMIT 50`, tenant, term, class, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Correction, error) {
		var k Correction
		var summary []byte
		var student *uuid.UUID
		if err := r.Scan(&k.ID, &k.Kind, &k.ClassID, &student, &k.Subject, &k.FileName, &summary, &k.Reason, &k.State,
			&k.AskedBy, &k.AskedAt, &k.DecidedBy, &k.DecidedAt, &k.DecisionReason, &k.askedBy); err != nil {
			return k, err
		}
		k.MayDecide = k.State == CorrectionWaiting && v.Approve && (k.askedBy == nil || *k.askedBy != v.UserID)
		if err := json.Unmarshal(summary, &k.Summary); err != nil {
			return k, err
		}
		if k.Summary.Changes == nil {
			k.Summary.Changes = []ResultChange{}
		}
		if k.Summary.Records == nil {
			k.Summary.Records = []RecordChange{}
		}
		for i := range k.Summary.Records {
			k.Summary.Records[i].Student = names[k.Summary.Records[i].StudentID]
		}
		if student != nil {
			k.Student = names[*student]
		}
		for i := range k.Summary.Changes {
			k.Summary.Changes[i].Student = names[k.Summary.Changes[i].StudentID]
		}
		return k, nil
	})
}

// CorrectionDecision approves or declines a correction.
type CorrectionDecision struct {
	// Decision is approve or decline; or check, which changes nothing and
	// answers what approving it would do (Correction.Effect).
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// DecideCorrection approves a correction (its change is made) or declines
// it, by someone who approves results and did not ask for it.
func (s *Schools) DecideCorrection(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, d CorrectionDecision, v Viewer, by string) (Correction, error) {
	if !v.Approve {
		return Correction{}, ErrNotYours
	}
	if v.UserID == uuid.Nil {
		return Correction{}, ErrPeopleOnly
	}
	if err := need(ctx, tx, tenant); err != nil {
		return Correction{}, err
	}
	var (
		based               string
		term, class         uuid.UUID
		kind, state, reason string
		student, subject    *uuid.UUID
		scoresRaw, file     []byte
		fileName            string
		asker               *uuid.UUID
	)
	err := tx.QueryRow(ctx, `SELECT term_id, class_id, kind, state, reason, student_id, subject_id, scores, file, file_name, asked_by_user, based_on
		FROM school_results_corrections WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id).
		Scan(&term, &class, &kind, &state, &reason, &student, &subject, &scoresRaw, &file, &fileName, &asker, &based)
	if errors.Is(err, pgx.ErrNoRows) {
		return Correction{}, ErrNotFound
	}
	if err != nil {
		return Correction{}, err
	}
	if state != CorrectionWaiting {
		return Correction{}, refused("this correction is %s already", state)
	}
	if asker != nil && *asker == v.UserID {
		return Correction{}, refused("you asked for this correction: someone else who approves results decides it")
	}
	why := strings.TrimSpace(d.Reason)
	if utf8.RuneCountInString(why) > MaxReason {
		return Correction{}, invalid("the reason can be up to %d characters", MaxReason)
	}
	if d.Decision == "decline" {
		if why, err = checkReason(why, "it is declined"); err != nil {
			return Correction{}, err
		}
	}
	// Corrections to a class are decided one at a time, and wait for any
	// other change to it.
	if err := lockClass(ctx, tx, term, class); err != nil {
		return Correction{}, err
	}
	changed := refused("the scores this correction changes were changed since it was asked: decline it and ask again against the results as they are now")
	var effect *CorrectionEffect
	apply := func(tx pgx.Tx) error {
		full := Viewer{UserID: v.UserID, Manage: true, Approve: true}
		if kind == CorrectionScore {
			c, st, sub, err := s.scoreTarget(ctx, tx, tenant, term, *student, *subject, full)
			if err != nil {
				return err
			}
			var vals []*float64
			if err := json.Unmarshal(scoresRaw, &vals); err != nil {
				return err
			}
			hv, err := scoreValues(vals, c.setup)
			if err != nil {
				return refused("the correction no longer fits the term's assessments: ask for it again")
			}
			was, err := c.scoresNow(ctx, tx, tenant)
			if err != nil {
				return err
			}
			if based != "" && basedOn(was, nil, []uuid.UUID{st.ID}, []uuid.UUID{sub.SubjectID}) != based {
				return changed
			}
			_, had := was[st.ID][sub.SubjectID]
			if err := writeScores(ctx, tx, tenant, c, st, sub, hv, !had, UploadCorrection, reason, v.UserID, by); err != nil {
				return err
			}
		} else {
			f, err := s.sheetFor(ctx, tx, tenant, term, class, subject, full)
			if err != nil {
				return err
			}
			plan, rows, cols, err := s.readSheet(ctx, tx, tenant, f, fileName, file)
			if err != nil {
				var se *SheetError
				if errors.As(err, &se) {
					return refused("the corrected sheet no longer fits the class: decline it and ask again")
				}
				return err
			}
			if based != "" {
				c, err := s.workClass(ctx, tx, tenant, term, class, full)
				if err != nil {
					return err
				}
				was, err := c.scoresNow(ctx, tx, tenant)
				if err != nil {
					return err
				}
				var recs map[uuid.UUID]storedRecord
				if f.subject == nil && carriesRecords(cols) {
					if recs, err = loadRecords(ctx, tx, tenant, term, c.ids()); err != nil {
						return err
					}
				}
				students, subjects := sheetTarget(rows)
				if basedOn(was, recs, students, subjects) != based {
					return changed
				}
			}
			if err := s.saveSheet(ctx, tx, tenant, f, &plan, rows, cols, fileName, UploadCorrection, reason, v.UserID, by); err != nil {
				return err
			}
		}
		return nil
	}
	switch d.Decision {
	case "check":
		// Made, looked at, and taken back: nothing is kept or sent.
		sp, err := tx.Begin(ctx)
		if err != nil {
			return Correction{}, err
		}
		err = apply(sp)
		if err == nil {
			effect, err = s.correctionEffect(ctx, sp, tenant, term, class, v.UserID)
		}
		if rb := sp.Rollback(ctx); err == nil {
			err = rb
		}
		if err != nil {
			return Correction{}, err
		}
		return s.oneOf(ctx, tx, tenant, term, class, id, v, effect)
	case "approve":
		if err := apply(tx); err != nil {
			return Correction{}, err
		}
		if effect, err = s.correctCards(ctx, tx, tenant, term, class, v.UserID, by); err != nil {
			return Correction{}, err
		}
		state = CorrectionApproved
	case "decline":
		state = CorrectionDeclined
	default:
		return Correction{}, invalid("the decision is approve or decline")
	}
	var user *uuid.UUID
	if v.UserID != uuid.Nil {
		user = &v.UserID
	}
	name := whoIs(ctx, tx, v, by)
	if _, err := tx.Exec(ctx, `UPDATE school_results_corrections SET state = $3, decided_by_user = $4, decided_by = $5, decided_at = now(), decision_reason = $6, file = NULL
		WHERE tenant_id = $1 AND id = $2`, tenant, id, state, user, name, why); err != nil {
		return Correction{}, err
	}
	if asker != nil {
		n := notices.Notice{Kind: "school_results_correction_decided", Level: notices.Success, Title: "Your correction was approved", Link: classLink(term, class)}
		if state == CorrectionDeclined {
			n.Level, n.Title = notices.Warning, "Your correction was declined"
		}
		n.Body = name
		if why != "" {
			n.Body += ": " + why
		}
		if effect != nil {
			n.Body += ". " + effect.Words()
		}
		if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{*asker}, n); err != nil {
			return Correction{}, err
		}
	}
	return s.oneOf(ctx, tx, tenant, term, class, id, v, effect)
}

// oneOf is one correction as the class's page lists it, with what
// approving it does.
func (s *Schools) oneOf(ctx context.Context, tx pgx.Tx, tenant, term, class, id uuid.UUID, v Viewer, effect *CorrectionEffect) (Correction, error) {
	students, err := s.enrolled(ctx, tx, tenant, term, class)
	if err != nil {
		return Correction{}, err
	}
	list, err := corrections(ctx, tx, tenant, term, class, v, &id, namesOf(students))
	if err != nil {
		return Correction{}, err
	}
	if len(list) == 0 {
		return Correction{}, ErrNotFound
	}
	list[0].Effect = effect
	return list[0], nil
}

// Words say what a correction did: "2 new report cards were made and 1
// family was messaged."
func (e CorrectionEffect) Words() string {
	cards, families := "No report card changed", "no family was messaged"
	switch {
	case e.Cards == 1:
		cards = "1 new report card was made"
	case e.Cards > 1:
		cards = fmt.Sprintf("%d new report cards were made", e.Cards)
	}
	switch {
	case e.Families == 1:
		families = "1 family was messaged"
	case e.Families > 1:
		families = fmt.Sprintf("%d families were messaged", e.Families)
	}
	out := cards + " and " + families
	switch {
	case e.Unreached == 1:
		out += "; 1 family could not be reached"
	case e.Unreached > 1:
		out += fmt.Sprintf("; %d families could not be reached", e.Unreached)
	}
	return out + "."
}

// correctedClasses are the published classes a correction to class in term
// makes cards again for: itself, and at the session's last term those its
// students are in now.
func correctedClasses(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID) ([]termClassOf, error) {
	out := []termClassOf{}
	pub, err := published(ctx, tx, tenant, term, class)
	if err != nil {
		return nil, err
	}
	if pub {
		out = append(out, termClassOf{term, class})
	}
	later, err := laterCards(ctx, tx, tenant, term, class)
	return append(out, later...), err
}

// correctCards makes again the cards a correction changed, and tells the
// families whose own child's result it changed.
func (s *Schools) correctCards(ctx context.Context, tx pgx.Tx, tenant, term, class, user uuid.UUID, by string) (*CorrectionEffect, error) {
	list, err := correctedClasses(ctx, tx, tenant, term, class)
	if err != nil {
		return nil, err
	}
	out, told := &CorrectionEffect{}, toldFamilies{}
	for _, x := range list {
		made, err := s.makeClassCards(ctx, tx, tenant, x.term, x.class, user, CardCorrection, by)
		if err != nil {
			return nil, err
		}
		out.Cards += len(made)
		// Families sent the result are told it was corrected; a student
		// whose first card this is (no result at publishing) is told as on
		// publishing.
		a, err := s.tellCorrected(ctx, tx, tenant, x.term, made, by)
		if err != nil {
			return nil, err
		}
		b, err := s.tellClassFamilies(ctx, tx, tenant, x.term, x.class, by)
		if err != nil {
			return nil, err
		}
		told.add(a)
		told.add(b)
	}
	out.Families, out.Unreached = told.counts()
	return out, nil
}

// correctionEffect is what correctCards would do, making and sending
// nothing.
func (s *Schools) correctionEffect(ctx context.Context, tx pgx.Tx, tenant, term, class, user uuid.UUID) (*CorrectionEffect, error) {
	list, err := correctedClasses(ctx, tx, tenant, term, class)
	if err != nil {
		return nil, err
	}
	out, told := &CorrectionEffect{}, toldFamilies{}
	for _, x := range list {
		c, err := s.workClass(ctx, tx, tenant, x.term, x.class, Viewer{UserID: user, Manage: true, Approve: true})
		if err != nil {
			return nil, err
		}
		diffs, err := s.cardDiffs(ctx, tx, tenant, c)
		if err != nil {
			return nil, err
		}
		out.Cards += len(diffs)
		ids := []uuid.UUID{}
		for _, d := range diffs {
			if d.own {
				ids = append(ids, d.card.StudentID)
			}
		}
		nobody, err := s.unreachable(ctx, tx, tenant, ids)
		if err != nil {
			return nil, err
		}
		// Held: told nothing new, unless this is their first card.
		rows, err := tx.Query(ctx, `SELECT s.id, s.family_id FROM school_students s
			WHERE s.tenant_id = $1 AND s.id = ANY($2) AND NOT EXISTS (SELECT 1 FROM school_result_notices n WHERE n.term_id = $3 AND n.student_id = s.id AND n.state = 'held')`, tenant, ids, x.term)
		if err != nil {
			return nil, err
		}
		targets, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (noticeTarget, error) {
			var y noticeTarget
			return y, r.Scan(&y.student, &y.family)
		})
		if err != nil {
			return nil, err
		}
		for _, y := range targets {
			told.note(y, !nobody[y.student])
		}
	}
	out.Families, out.Unreached = told.counts()
	return out, nil
}

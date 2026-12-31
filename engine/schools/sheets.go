package schools

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/workbook"
)

// Results, step R2 (docs/spec/school-results.md 5): score sheet templates
// for a class and term, and sheets brought back in. A sheet is read and
// checked in full before anything is saved, as the student import is: it
// answers a plan (what it holds, what changes), or every problem by row and
// column and nothing saved. Rows are matched by admission number, never by
// name; columns by their heading ("Mathematics CA1", "Maths CA 1"). A blank
// exam is absent, by the school's setting, but a subject's exam column left
// blank for everyone is an exam not in yet; any other blank score counts as
// 0. A blank day, comment or rating leaves what is saved.

// ErrNotYours is a sheet or class the person neither manages results for
// nor teaches.
var ErrNotYours = errors.New("schools: only those who set up results, or the class's own teachers, may do this")

const (
	// MaxSheetBytes bounds a sheet brought in.
	MaxSheetBytes = 2 << 20
	// maxSheetRows bounds its rows (a class is far smaller).
	maxSheetRows = 600
	// MaxSheetProblems is how many problems a refused sheet lists.
	MaxSheetProblems = 50
)

// sheetCodePrefix marks the cell (in a hidden column of the template's
// first row) naming the class, term and subject a template was made for.
const sheetCodePrefix = "taskiem-results:"

// ResultTerm is a term as the results pages name it.
type ResultTerm struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	SessionID uuid.UUID `json:"session_id"`
	Session   string    `json:"session"`
	Current   bool      `json:"current"`
	startsOn  time.Time
	endsOn    time.Time
	// last: the session's last term (lastOfSessionSQL).
	last bool
}

// Label is "First term 2026/2027".
func (t ResultTerm) Label() string { return t.Name + " " + t.Session }

const resultTermCols = `t.id, t.name, t.session_id, ss.label, t.current, t.starts_on, t.ends_on, ` + lastOfSessionSQL

func scanResultTerm(r pgx.Row) (ResultTerm, error) {
	var t ResultTerm
	err := r.Scan(&t.ID, &t.Name, &t.SessionID, &t.Session, &t.Current, &t.startsOn, &t.endsOn, &t.last)
	return t, err
}

// resultTerm is the term asked for, else the current term, else the one
// that started last, else the latest.
func resultTerm(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id *uuid.UUID) (ResultTerm, error) {
	q := `SELECT ` + resultTermCols + ` FROM school_terms t JOIN school_sessions ss ON ss.id = t.session_id WHERE t.tenant_id = $1`
	var t ResultTerm
	var err error
	if id != nil {
		t, err = scanResultTerm(tx.QueryRow(ctx, q+` AND t.id = $2`, tenant, *id))
	} else {
		t, err = scanResultTerm(tx.QueryRow(ctx, q+` ORDER BY t.current DESC, (t.started_at IS NOT NULL) DESC, t.starts_on DESC LIMIT 1`, tenant))
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if id != nil {
			return t, ErrNotFound
		}
		return t, refused("add a session and its terms first, under Classes and terms")
	}
	return t, err
}

// daysOpen counts the weekdays of a term, for the template's Days open.
func (t ResultTerm) daysOpen() int {
	n := 0
	for d := t.startsOn; !d.After(t.endsOn); d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			n++
		}
	}
	return n
}

// termSetup is the set-up a term is scored with: the one it was first
// scored with, else the school's now.
func termSetup(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID) (ResultsSetup, error) {
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT setup FROM school_term_results_setup WHERE tenant_id = $1 AND term_id = $2`, tenant, term).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return resultsSetup(ctx, tx, tenant)
	}
	if err != nil {
		return ResultsSetup{}, err
	}
	var x ResultsSetup
	return x, json.Unmarshal(raw, &x)
}

// enrolledStudent is a student of a class in a term.
type enrolledStudent struct {
	ID        uuid.UUID
	Admission string
	Name      string
}

// enrolled are the class's students this term, by name.
func (s *Schools) enrolled(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID) ([]enrolledStudent, error) {
	rows, err := tx.Query(ctx, `SELECT st.id, st.admission_number, st.details FROM school_enrollments e JOIN school_students st ON st.id = e.student_id
		WHERE e.tenant_id = $1 AND e.term_id = $2 AND e.class_id = $3`, tenant, term, class)
	if err != nil {
		return nil, err
	}
	type row struct {
		st      enrolledStudent
		details map[string]any
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.st.ID, &x.st.Admission, &x.details)
	})
	if err != nil {
		return nil, err
	}
	out := make([]enrolledStudent, 0, len(list))
	for _, x := range list {
		var sd studentSealed
		erased, err := s.open(ctx, tx, tenant, x.details, &sd)
		if err != nil {
			return nil, err
		}
		x.st.Name = sd.Name
		if erased {
			x.st.Name = Erased
		}
		out = append(out, x.st)
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name); a != b {
			return a < b
		}
		return out[i].Admission < out[j].Admission
	})
	return out, nil
}

// Viewer is who asks: their user (zero for a key) and whether they set up
// results (school.results.manage), check them (school.results.approve), or
// see the school (school.read: published results only).
type Viewer struct {
	UserID  uuid.UUID
	Manage  bool
	Approve bool
	Read    bool
}

// teaching is what a person teaches in a class in a session.
type teaching struct {
	classTeacher bool
	subjects     map[uuid.UUID]bool
}

func (t teaching) any() bool { return t.classTeacher || len(t.subjects) > 0 }

func teachingOf(ctx context.Context, tx pgx.Tx, tenant, class, session, user uuid.UUID) (teaching, error) {
	t := teaching{subjects: map[uuid.UUID]bool{}}
	if user == uuid.Nil {
		return t, nil
	}
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_class_teachers WHERE tenant_id = $1 AND class_id = $2 AND session_id = $3 AND user_id = $4)`,
		tenant, class, session, user).Scan(&t.classTeacher)
	if err != nil {
		return t, err
	}
	rows, err := tx.Query(ctx, `SELECT subject_id FROM school_class_subjects WHERE tenant_id = $1 AND class_id = $2 AND session_id = $3 AND teacher_user_id = $4`,
		tenant, class, session, user)
	if err != nil {
		return t, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	for _, id := range ids {
		t.subjects[id] = true
	}
	return t, err
}

// Teaches reports whether the person teaches any class in a session that
// has a term (the web app's Results entry for teachers).
func Teaches(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) (bool, error) {
	var yes bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_class_teachers WHERE tenant_id = $1 AND user_id = $2)
		OR EXISTS (SELECT 1 FROM school_class_subjects WHERE tenant_id = $1 AND teacher_user_id = $2)`, tenant, user).Scan(&yes)
	return yes, err
}

// --- what each class has in ---

// Class result states before checking (R5 adds approved and published).
const (
	ResultNotStarted = "not_started"
	ResultCollecting = "collecting"
	ResultReady      = "ready"
)

// subjectIn is a subject's latest upload in a class and term.
type subjectIn struct {
	by         string
	at         time.Time
	classSheet bool
}

// subjectsIn are a class's subjects whose scores are in: brought by a sheet
// or a reading (one undone does not count), with every assessment of the
// term there, as a score or absent, for each student who was in the class
// then, or has a score in the subject. So one CA read aloud, or a student
// skipped, leaves the subject waiting; one who joins later does not.
func subjectsIn(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID) (map[uuid.UUID]subjectIn, error) {
	rows, err := tx.Query(ctx, `WITH latest AS (
			SELECT DISTINCT ON (x.s) x.s, u.created_at AS at, u.subject_id IS NULL AS whole, COALESCE(NULLIF(btrim(us.name), ''), us.email, '') AS by
			FROM school_score_uploads u CROSS JOIN LATERAL unnest(u.subjects) AS x(s) LEFT JOIN users us ON us.id = u.uploaded_by_user
			WHERE u.tenant_id = $1 AND u.term_id = $2 AND u.class_id = $3 AND u.kind <> 'edit'
			  AND NOT EXISTS (SELECT 1 FROM school_readings r WHERE r.upload_id = u.id AND r.state = 'undone')
			ORDER BY x.s, u.created_at DESC),
		e AS (SELECT student_id, updated_at FROM school_enrollments WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3),
		a AS (SELECT jsonb_array_elements(setup->'assessments')->>'name' AS name FROM school_term_results_setup WHERE tenant_id = $1 AND term_id = $2),
		sc AS (SELECT c.subject_id, c.student_id, c.assessment FROM school_scores c JOIN e ON e.student_id = c.student_id WHERE c.tenant_id = $1 AND c.term_id = $2)
		SELECT l.s, l.at, l.whole, l.by FROM latest l
		WHERE EXISTS (SELECT 1 FROM sc WHERE sc.subject_id = l.s)
		  AND NOT EXISTS (SELECT 1 FROM e CROSS JOIN a
			WHERE (e.updated_at <= l.at OR EXISTS (SELECT 1 FROM sc WHERE sc.subject_id = l.s AND sc.student_id = e.student_id))
			  AND NOT EXISTS (SELECT 1 FROM sc WHERE sc.subject_id = l.s AND sc.student_id = e.student_id AND sc.assessment = a.name))`, tenant, term, class)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]subjectIn{}
	for rows.Next() {
		var id uuid.UUID
		var x subjectIn
		if err := rows.Scan(&id, &x.at, &x.classSheet, &x.by); err != nil {
			rows.Close()
			return nil, err
		}
		out[id] = x
	}
	return out, rows.Err()
}

// anyScores is whether any score of the class's students, in the subjects
// it takes, is in: with no subject complete yet, it is collecting.
func anyScores(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, subjects []ClassSubject) (bool, error) {
	ids := make([]uuid.UUID, len(subjects))
	for i, x := range subjects {
		ids[i] = x.SubjectID
	}
	var yes bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_scores sc JOIN school_enrollments e ON e.term_id = sc.term_id AND e.student_id = sc.student_id
		WHERE sc.tenant_id = $1 AND sc.term_id = $2 AND e.class_id = $3 AND sc.subject_id = ANY($4))`, tenant, term, class, ids).Scan(&yes)
	return yes, err
}

func stateOf(in, of int) string {
	switch {
	case in == 0:
		return ResultNotStarted
	case in >= of:
		return ResultReady
	}
	return ResultCollecting
}

// ResultsClassRow is a class on the Results page.
type ResultsClassRow struct {
	ClassID  uuid.UUID `json:"class_id"`
	Class    string    `json:"class"`
	Students int       `json:"students"`
	Subjects int       `json:"subjects"`
	In       int       `json:"in"`
	Waiting  []string  `json:"waiting"`
	// Yours is the viewer's own subjects of Waiting: those they teach,
	// still to come in (a teacher's tab asks for these).
	Yours []string `json:"yours"`
	State string   `json:"state"`
	// Approval is who checked it (R5): set once approved, published or
	// sent back; Corrections is how many wait for a decision.
	Approval    *Approval `json:"approval"`
	Corrections int       `json:"corrections"`
}

// ResultsTerm is the Results page: a term's classes and what each has in.
type ResultsTerm struct {
	Term    ResultTerm        `json:"term"`
	Terms   []ResultTerm      `json:"terms"`
	Classes []ResultsClassRow `json:"classes"`
	// Approved is how many classes are approved and not yet published;
	// MayPublish is whether the viewer may publish them.
	Approved   int  `json:"approved"`
	MayPublish bool `json:"may_publish"`
	// PublishFamilies is, for one who may publish, how many families are
	// messaged when every approved class is published.
	PublishFamilies int `json:"publish_families"`
}

// ResultsClasses lists a term's classes and what each has in: every class
// for those who set results up or check them, a teacher's own classes for
// a teacher, published classes for those who see the school; anyone else
// is refused (ErrNotYours).
func (s *Schools) ResultsClasses(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, term *uuid.UUID, v Viewer) (ResultsTerm, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return ResultsTerm{}, err
	}
	t, err := resultTerm(ctx, tx, tenant, term)
	if err != nil {
		return ResultsTerm{}, err
	}
	out := ResultsTerm{Term: t, Terms: []ResultTerm{}, Classes: []ResultsClassRow{}}
	rows, err := tx.Query(ctx, `SELECT `+resultTermCols+` FROM school_terms t JOIN school_sessions ss ON ss.id = t.session_id WHERE t.tenant_id = $1 ORDER BY t.starts_on DESC`, tenant)
	if err != nil {
		return out, err
	}
	if out.Terms, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ResultTerm, error) { return scanResultTerm(r) }); err != nil {
		return out, err
	}
	all := v.Manage || v.Approve
	rows, err = tx.Query(ctx, `SELECT c.id, c.name, c.arm,
			(SELECT count(*) FROM school_enrollments e WHERE e.term_id = $2 AND e.class_id = c.id)
		FROM school_classes c WHERE c.tenant_id = $1 AND c.deleted_at IS NULL
		AND ($4 OR ($6 AND EXISTS (SELECT 1 FROM school_class_results r WHERE r.term_id = $2 AND r.class_id = c.id AND r.state = 'published')) OR EXISTS (SELECT 1 FROM school_class_teachers ct WHERE ct.class_id = c.id AND ct.session_id = $3 AND ct.user_id = $5)
			OR EXISTS (SELECT 1 FROM school_class_subjects cs WHERE cs.class_id = c.id AND cs.session_id = $3 AND cs.teacher_user_id = $5))
		ORDER BY c.class_order, lower(c.name), lower(c.arm)`, tenant, t.ID, t.SessionID, all, v.UserID, v.Read)
	if err != nil {
		return out, err
	}
	type cls struct {
		id        uuid.UUID
		name, arm string
		students  int
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (cls, error) {
		var c cls
		return c, r.Scan(&c.id, &c.name, &c.arm, &c.students)
	})
	if err != nil {
		return out, err
	}
	if !all && !v.Read && len(list) == 0 {
		return out, ErrNotYours
	}
	checked, err := approvals(ctx, tx, tenant, t.ID)
	if err != nil {
		return out, err
	}
	waiting := map[uuid.UUID]int{}
	rows, err = tx.Query(ctx, `SELECT class_id, count(*) FROM school_results_corrections WHERE tenant_id = $1 AND term_id = $2 AND state = 'waiting' GROUP BY class_id`, tenant, t.ID)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var id uuid.UUID
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return out, err
		}
		waiting[id] = n
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	var approved []uuid.UUID
	for _, c := range list {
		cs, err := s.subjectsFor(ctx, tx, tenant, c.id, t)
		if err != nil {
			return out, err
		}
		in, err := subjectsIn(ctx, tx, tenant, t.ID, c.id)
		if err != nil {
			return out, err
		}
		row := ResultsClassRow{ClassID: c.id, Class: Label(c.name, c.arm), Students: c.students, Subjects: len(cs.Subjects), Waiting: []string{}, Yours: []string{}}
		for _, sub := range cs.Subjects {
			if _, ok := in[sub.SubjectID]; ok {
				row.In++
			} else {
				row.Waiting = append(row.Waiting, sub.Name)
				if sub.Teacher != nil && sub.Teacher.UserID == v.UserID {
					row.Yours = append(row.Yours, sub.Name)
				}
			}
		}
		row.Approval, row.Corrections = checked[c.id], waiting[c.id]
		if row.State = stateWith(row.Approval, row.In, row.Subjects); row.State == ResultNotStarted {
			some, err := anyScores(ctx, tx, tenant, t.ID, c.id, cs.Subjects)
			if err != nil {
				return out, err
			}
			if some {
				row.State = ResultCollecting
			}
		}
		if row.State == ResultApproved {
			out.Approved++
			approved = append(approved, c.id)
		}
		out.Classes = append(out.Classes, row)
	}
	if out.MayPublish = v.Approve && out.Approved > 0; out.MayPublish {
		if out.PublishFamilies, err = s.familiesOfClasses(ctx, tx, tenant, t.ID, approved); err != nil {
			return out, err
		}
	}
	return out, nil
}

// SubjectSheet is a class's subject on its results page: in (who brought
// its scores in, and when) or waiting.
type SubjectSheet struct {
	SubjectID    uuid.UUID  `json:"subject_id"`
	Name         string     `json:"name"`
	Teacher      *Teacher   `json:"teacher"`
	In           bool       `json:"in"`
	By           string     `json:"by,omitempty"`
	At           *time.Time `json:"at,omitempty"`
	InClassSheet bool       `json:"in_class_sheet"`
	MayUpload    bool       `json:"may_upload"`
	// Assessments is what each of the subject's assessments has in
	// (voice V4: the subject's page says "Scores in").
	Assessments []AssessmentIn `json:"assessments"`
}

// AssessmentIn is one assessment of a class's subject: how many of the
// class's students have a score in it (a value or ABS) and where the
// latest came from (sheet, voice, edit or correction; "" for none yet);
// ReadingID is the viewer's own reading of it still open (a draft).
type AssessmentIn struct {
	Name      string     `json:"name"`
	Max       int        `json:"max"`
	In        int        `json:"in"`
	Of        int        `json:"of"`
	From      string     `json:"from"`
	At        *time.Time `json:"at"`
	ReadingID *uuid.UUID `json:"reading_id"`
}

// SubjectChange is what a sheet changed in one subject.
type SubjectChange struct {
	Subject string `json:"subject"`
	Changed int    `json:"changed"`
	New     bool   `json:"new"`
}

// SheetUpload is a sheet brought in, as the class's page lists it.
type SheetUpload struct {
	ID       uuid.UUID       `json:"id"`
	Subject  *string         `json:"subject"` // nil: a class sheet
	Subjects []string        `json:"subjects"`
	FileName string          `json:"file_name"`
	By       string          `json:"by"`
	At       time.Time       `json:"at"`
	Students int             `json:"students"`
	Changes  []SubjectChange `json:"changes"`
	// Kind is sheet, edit (a score changed in Taskiem) or correction; Note
	// is the student an edit was for, or a correction's reason.
	Kind    string `json:"kind"`
	Note    string `json:"note"`
	Student string `json:"student"`
	// ReadingID and Seconds: a reading read aloud (kind voice), and its
	// length.
	ReadingID *uuid.UUID `json:"reading_id"`
	Seconds   int        `json:"seconds"`
	// Playable: a reading's recording may be played by the viewer (its
	// reader, or those who set results up or approve them) and is still
	// kept. CanUndo: the viewer may undo the reading now (UndoReading:
	// the sheets open, nothing changed since, theirs to change).
	Playable bool `json:"playable"`
	CanUndo  bool `json:"can_undo"`
}

// ClassResult is a class's results page for a term (R2: its sheets).
type ClassResult struct {
	Term           ResultTerm     `json:"term"`
	ClassID        uuid.UUID      `json:"class_id"`
	Class          string         `json:"class"`
	Students       int            `json:"students"`
	State          string         `json:"state"`
	In             int            `json:"in"`
	Subjects       []SubjectSheet `json:"subjects"`
	Uploads        []SheetUpload  `json:"uploads"`
	MayUploadClass bool           `json:"may_upload_class"`
	// View is class (the whole class) or subjects (a subject teacher's
	// own); Results are worked out from the scores in so far.
	View    string       `json:"view"`
	Results *ClassScores `json:"results"`
	// Records is how much of the comments, attendance and ratings are
	// filled in, for those who see the whole class; MayEditRecords is
	// whether the viewer may type them (R4).
	Records        *RecordCounts `json:"records"`
	MayEditRecords bool          `json:"may_edit_records"`
	// Checking (R5): who approved, published or sent it back; whether the
	// viewer may approve it (and, when the second-person rule stops them,
	// why), publish it or send it back; its corrections after publishing,
	// and whether the viewer may ask for one; whether they type the head's
	// comments.
	Approval       *Approval    `json:"approval"`
	MayApprove     bool         `json:"may_approve"`
	ApproveBlocked string       `json:"approve_blocked"`
	MayPublish     bool         `json:"may_publish"`
	Corrections    []Correction `json:"corrections"`
	MayCorrect     bool         `json:"may_correct"`
	MayHead        bool         `json:"may_head"`
	// Cards are the class's report cards once published (R6), for those
	// who see the whole class.
	Cards *ClassCards `json:"cards"`
	// Families is what a published class's families were told, and
	// FamiliesPlan what publishing an approved one would tell them (R7),
	// for those who manage, approve or read the school's records.
	Families     *ClassFamilies `json:"families"`
	FamiliesPlan *FamiliesPlan  `json:"families_plan"`
	// Session is the class's session at its last term (R8), for those who
	// see the whole class; null at any other term.
	Session *ClassSession `json:"session"`
}

// ClassResultOf is a class's results page: for those who set results up or
// check them, and the class's own teachers.
func (s *Schools) ClassResultOf(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, v Viewer) (ClassResult, error) {
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return ClassResult{}, err
	}
	t, cs, who := c.term, c.cs, c.who
	out := ClassResult{Term: t, ClassID: class, Class: cs.Class, Subjects: []SubjectSheet{}, Uploads: []SheetUpload{}, MayUploadClass: v.Manage}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM school_enrollments WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3`, tenant, t.ID, class).Scan(&out.Students); err != nil {
		return out, err
	}
	in, err := subjectsIn(ctx, tx, tenant, t.ID, class)
	if err != nil {
		return out, err
	}
	for _, sub := range cs.Subjects {
		x := SubjectSheet{SubjectID: sub.SubjectID, Name: sub.Name, Teacher: sub.Teacher, MayUpload: v.Manage || who.subjects[sub.SubjectID]}
		if u, ok := in[sub.SubjectID]; ok {
			at := u.at
			x.In, x.By, x.At, x.InClassSheet = true, u.by, &at, u.classSheet
			out.In++
		}
		out.Subjects = append(out.Subjects, x)
	}
	if err := assessmentsIn(ctx, tx, tenant, c, v, out.Subjects); err != nil {
		return out, err
	}
	if out.Approval, err = approvalOf(ctx, tx, tenant, t.ID, class, false); err != nil {
		return out, err
	}
	if out.State = stateWith(out.Approval, out.In, len(cs.Subjects)); out.State == ResultNotStarted {
		for _, sub := range out.Subjects {
			for _, a := range sub.Assessments {
				if a.In > 0 {
					out.State = ResultCollecting
				}
			}
		}
	}
	settled := out.Approval.settled()
	if settled {
		out.MayUploadClass = false
		for i := range out.Subjects {
			out.Subjects[i].MayUpload = false
		}
	}
	out.MayApprove = v.Approve && out.State == ResultReady && out.Students > 0
	if out.MayApprove {
		if out.ApproveBlocked, err = approveBlocked(ctx, tx, tenant, t.ID, class, v.UserID); err != nil {
			return out, err
		}
	}
	out.MayPublish = v.Approve && out.State == ResultApproved
	out.MayHead = v.Approve && !settled
	out.Corrections = []Correction{}
	if out.State == ResultPublished && c.whole(v) {
		if out.Corrections, err = corrections(ctx, tx, tenant, t.ID, class, v, nil, namesOf(c.students)); err != nil {
			return out, err
		}
		out.MayCorrect = v.Manage || v.Approve
		if out.Cards, err = classCards(ctx, tx, tenant, t.ID, class); err != nil {
			return out, err
		}
		if v.Manage || v.Approve || v.Read {
			if out.Families, err = s.classFamilies(ctx, tx, tenant, c, v.Read); err != nil {
				return out, err
			}
		}
	}
	if out.State == ResultApproved && (v.Manage || v.Approve || v.Read) {
		if out.FamiliesPlan, err = s.familiesPlan(ctx, tx, tenant, c); err != nil {
			return out, err
		}
	}
	out.View, out.Results = c.scores(v)
	if c.whole(v) {
		ids := c.ids()
		recs, err := loadRecords(ctx, tx, tenant, t.ID, ids)
		if err != nil {
			return out, err
		}
		if !settled {
			untypedHeads(recs)
		}
		n := countRecords(ids, recs, c.setup.Ratings)
		out.Records, out.MayEditRecords = &n, c.mayEditRecords(v) && !settled
		cs, err := s.sessionOfClass(ctx, tx, tenant, c)
		if err != nil {
			return out, err
		}
		if cs != nil {
			out.Session = &cs.class
		}
	}
	rows, err := tx.Query(ctx, `SELECT u.id, sub.name, u.file_name, COALESCE(NULLIF(btrim(us.name), ''), us.email, ''), u.created_at, u.students, u.changes, u.kind, u.note, u.student_id, u.reading_id, u.seconds,
			ARRAY(SELECT x.name FROM unnest(u.subjects) WITH ORDINALITY AS a(s, n) JOIN school_subjects x ON x.id = a.s ORDER BY a.n)
		FROM school_score_uploads u LEFT JOIN school_subjects sub ON sub.id = u.subject_id LEFT JOIN users us ON us.id = u.uploaded_by_user
		WHERE u.tenant_id = $1 AND u.term_id = $2 AND u.class_id = $3 ORDER BY u.created_at DESC LIMIT 50`, tenant, t.ID, class)
	if err != nil {
		return out, err
	}
	names := namesOf(c.students)
	out.Uploads, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (SheetUpload, error) {
		var u SheetUpload
		var changes []byte
		var student *uuid.UUID
		if err := r.Scan(&u.ID, &u.Subject, &u.FileName, &u.By, &u.At, &u.Students, &changes, &u.Kind, &u.Note, &student, &u.ReadingID, &u.Seconds, &u.Subjects); err != nil {
			return u, err
		}
		if student != nil {
			u.Student = names[*student]
		}
		return u, json.Unmarshal(changes, &u.Changes)
	})
	if err != nil {
		return out, err
	}
	for i := range out.Uploads {
		if err := s.uploadReading(ctx, tx, tenant, &out.Uploads[i], v); err != nil {
			return out, err
		}
	}
	return out, nil
}

// uploadReading fills a read-aloud upload's Playable and CanUndo for the
// viewer.
func (s *Schools) uploadReading(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, u *SheetUpload, v Viewer) error {
	if u.Kind != UploadVoice || u.ReadingID == nil {
		return nil
	}
	rec, err := s.loadReading(ctx, tx, tenant, *u.ReadingID, v, false)
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrNotYours) || errors.Is(err, ErrInvalid) || errors.Is(err, ErrState) {
		return nil // not the viewer's to play or undo
	}
	if err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_reading_parts WHERE tenant_id = $1 AND reading_id = $2 AND audio_path IS NOT NULL)`,
		tenant, rec.id).Scan(&u.Playable); err != nil {
		return err
	}
	if rec.uploadID == nil || *rec.uploadID != u.ID {
		return nil
	}
	_, err = s.undoable(ctx, tx, tenant, rec, v)
	var refusal *ReadingRefusal
	switch {
	case err == nil:
		u.CanUndo = true
	case errors.As(err, &refusal), errors.Is(err, ErrNotYours), errors.Is(err, ErrNotFound), errors.Is(err, ErrInvalid), errors.Is(err, ErrState):
	default:
		return err
	}
	return nil
}

// assessmentsIn fills each subject's assessments: how many of the class's
// students have a score in each, where the latest came from, and the
// viewer's own reading of it still open.
func assessmentsIn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, v Viewer, subjects []SubjectSheet) error {
	type key struct {
		sub uuid.UUID
		a   string
	}
	type got struct {
		n    int
		at   time.Time
		kind string
	}
	have := map[key]got{}
	rows, err := tx.Query(ctx, `SELECT sc.subject_id, sc.assessment, count(*), max(u.created_at), (array_agg(u.kind ORDER BY u.created_at DESC))[1]
		FROM school_scores sc JOIN school_score_uploads u ON u.id = sc.upload_id
		WHERE sc.tenant_id = $1 AND sc.term_id = $2 AND sc.student_id = ANY($3) GROUP BY 1, 2`, tenant, c.term.ID, c.ids())
	if err != nil {
		return err
	}
	for rows.Next() {
		var k key
		var g got
		if err := rows.Scan(&k.sub, &k.a, &g.n, &g.at, &g.kind); err != nil {
			rows.Close()
			return err
		}
		have[k] = g
	}
	if err := rows.Err(); err != nil {
		return err
	}
	drafts := map[key]uuid.UUID{}
	if v.UserID != uuid.Nil {
		rows, err := tx.Query(ctx, `SELECT subject_id, assessment, id FROM school_readings WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3 AND user_id = $4 AND state = 'draft'`,
			tenant, c.term.ID, c.cs.ClassID, v.UserID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var k key
			var id uuid.UUID
			if err := rows.Scan(&k.sub, &k.a, &id); err != nil {
				rows.Close()
				return err
			}
			drafts[k] = id
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	for i := range subjects {
		subjects[i].Assessments = make([]AssessmentIn, 0, len(c.setup.Assessments))
		for _, a := range c.setup.Assessments {
			k := key{subjects[i].SubjectID, a.Name}
			x := AssessmentIn{Name: a.Name, Max: a.Max, Of: len(c.students)}
			if g, ok := have[k]; ok {
				at := g.at
				x.In, x.From, x.At = g.n, g.kind, &at
			}
			if id, ok := drafts[k]; ok {
				x.ReadingID = &id
			}
			subjects[i].Assessments = append(subjects[i].Assessments, x)
		}
	}
	return nil
}

// --- templates ---

// Template is a file to download.
type Template struct {
	Name        string
	ContentType string
	Body        []byte
}

// sheetFor is what a sheet covers: its class and term, the set-up, the
// class's subjects (one, for a subject sheet), and its students.
type sheetFor struct {
	term     ResultTerm
	class    ClassSubjects
	subject  *ClassSubject // nil: a class sheet
	setup    ResultsSetup
	students []enrolledStudent
	school   string
	// manage: the viewer may bring in a class sheet.
	manage bool
	// recs are what is saved of the students' days, comments and ratings
	// (a class sheet's).
	recs map[uuid.UUID]storedRecord
}

func (s *Schools) sheetFor(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, subject *uuid.UUID, v Viewer) (sheetFor, error) {
	var f sheetFor
	if err := need(ctx, tx, tenant); err != nil {
		return f, err
	}
	var err error
	if f.term, err = resultTerm(ctx, tx, tenant, &termID); err != nil {
		return f, err
	}
	if f.class, err = s.subjectsFor(ctx, tx, tenant, class, f.term); err != nil {
		return f, err
	}
	who, err := teachingOf(ctx, tx, tenant, class, f.term.SessionID, v.UserID)
	if err != nil {
		return f, err
	}
	if subject == nil {
		if !v.Manage {
			return f, ErrNotYours
		}
		if len(f.class.Subjects) == 0 {
			return f, refused("%s has no subjects for %s yet: add them under Results > Set-up", f.class.Class, f.term.Session)
		}
	} else {
		for i := range f.class.Subjects {
			if f.class.Subjects[i].SubjectID == *subject {
				f.subject = &f.class.Subjects[i]
			}
		}
		if f.subject == nil {
			return f, invalid("%s does not take that subject in %s", f.class.Class, f.term.Session)
		}
		if !v.Manage && !who.subjects[*subject] {
			return f, ErrNotYours
		}
	}
	if f.setup, err = termSetup(ctx, tx, tenant, f.term.ID); err != nil {
		return f, err
	}
	if f.students, err = s.enrolled(ctx, tx, tenant, f.term.ID, class); err != nil {
		return f, err
	}
	if len(f.students) == 0 {
		return f, refused("no student is in %s for %s: start the term under Classes and terms first", f.class.Class, f.term.Label())
	}
	f.manage = v.Manage
	if f.subject == nil {
		ids := make([]uuid.UUID, len(f.students))
		for i, st := range f.students {
			ids[i] = st.ID
		}
		if f.recs, err = loadRecords(ctx, tx, tenant, f.term.ID, ids); err != nil {
			return f, err
		}
	}
	_ = tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&f.school)
	return f, nil
}

func (f sheetFor) subjects() []ClassSubject {
	if f.subject != nil {
		return []ClassSubject{*f.subject}
	}
	return f.class.Subjects
}

// blankCounts says what a blank score means on a sheet, in the term's own
// assessments: only the last, the exam, is missed.
func (f sheetFor) blankCounts() string {
	n := len(f.setup.Assessments)
	exam := f.setup.Assessments[n-1].Name
	missed := "A blank " + exam + " is absent."
	if f.setup.MissedExam == MissedExamCountZero {
		missed = "A blank " + exam + " is absent, and counts as 0."
	}
	if n == 1 {
		return missed
	}
	names := make([]string, n-1)
	for i, a := range f.setup.Assessments[:n-1] {
		names[i] = a.Name
	}
	return missed + " A blank " + orList(names) + " counts as 0."
}

func (f sheetFor) code() string {
	sub := "class"
	if f.subject != nil {
		sub = f.subject.SubjectID.String()
	}
	return sheetCodePrefix + f.class.ClassID.String() + ":" + f.term.ID.String() + ":" + sub
}

// Column headings a template writes.
const (
	colAdmission  = "Admission no."
	colStudent    = "Name"
	colDaysIn     = "Days present"
	colDaysOpen   = "Days open"
	colComment    = "Teacher's comment"
	ratingsSuffix = " (1 to 5)"
)

func scoreHeading(subject, assessment string, max int) string {
	return fmt.Sprintf("%s %s (%d)", subject, assessment, max)
}

func fileSlug(s string) string {
	return strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// Template makes a class's or a subject's score sheet for a term: its
// students filled in, a column for each subject's assessment, and on a
// class sheet the days, comment and ratings columns, with what is saved of
// them already. format is xlsx or csv.
func (s *Schools) Template(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, subject *uuid.UUID, format string, v Viewer) (Template, error) {
	f, err := s.sheetFor(ctx, tx, tenant, termID, class, subject, v)
	if err != nil {
		return Template{}, err
	}
	heads := []string{colAdmission, colStudent}
	type check struct {
		max   float64
		whole bool
		what  string
	}
	var checks []check
	for _, sub := range f.subjects() {
		for i, a := range f.setup.Assessments {
			heads = append(heads, scoreHeading(sub.Name, a.Name, a.Max))
			blank := "Left blank, it counts as 0."
			if i == len(f.setup.Assessments)-1 {
				blank = "Leave it blank if the student was absent."
			}
			checks = append(checks, check{float64(a.Max), false, fmt.Sprintf("%s %s is a number from 0 to %d. %s", sub.Name, a.Name, a.Max, blank)})
		}
	}
	days := f.term.daysOpen()
	if d := classDaysOpen(f.recs); d != nil {
		days = *d
	}
	if f.subject == nil {
		heads = append(heads, colDaysIn, colDaysOpen, colComment)
		checks = append(checks, check{float64(days), true, fmt.Sprintf("Days present is a whole number from 0 to %d.", days)}, check{366, true, "Days open is a whole number."}, check{})
		for _, r := range f.setup.Ratings {
			heads = append(heads, r+ratingsSuffix)
			checks = append(checks, check{5, true, r + " is a whole number from 1 to 5."})
		}
	}
	what := f.class.Class
	if f.subject != nil {
		what += " " + f.subject.Name
	}
	title := strings.TrimSpace(f.school+" · "+what+" · "+f.term.Label()) + " · Results"
	note := fmt.Sprintf("Type the scores only. %s Days open this term: %d. Taskiem works out totals, grades and positions.", f.blankCounts(), days)
	base := fileSlug(what + " " + f.term.Label())
	// What is saved of each student's days, comment and ratings, in their
	// columns: nil for a column with nothing saved.
	at := 2 + len(f.subjects())*len(f.setup.Assessments)
	saved := func(st enrolledStudent) []any {
		if f.subject != nil {
			return nil
		}
		r := f.recs[st.ID]
		out := make([]any, 3+len(f.setup.Ratings))
		if r.daysPresent != nil {
			out[0] = *r.daysPresent
		}
		out[1] = days
		if r.daysOpen != nil {
			out[1] = *r.daysOpen
		}
		if r.comment != "" {
			out[2] = r.comment
		}
		for i, t := range f.setup.Ratings {
			if n := r.ratings[t]; n > 0 {
				out[3+i] = n
			}
		}
		return out
	}
	if format == "csv" {
		var b bytes.Buffer
		w := csv.NewWriter(&b)
		first := make([]string, len(heads)+1)
		first[0], first[len(heads)] = title, f.code()
		_ = w.Write(first)
		_ = w.Write([]string{note})
		_ = w.Write(heads)
		for _, st := range f.students {
			row := make([]string, len(heads))
			row[0], row[1] = st.Admission, st.Name
			for i, x := range saved(st) {
				if x != nil {
					row[at+i] = fmt.Sprint(x)
				}
			}
			_ = w.Write(row)
		}
		w.Flush()
		return Template{Name: base + ".csv", ContentType: "text/csv; charset=utf-8", Body: b.Bytes()}, w.Error()
	}
	codeCol := len(heads) + 1
	rows := [][]workbook.Cell{make([]workbook.Cell, codeCol+1), {{Text: note, Style: workbook.Note}}, {}}
	rows[0][0] = workbook.Cell{Text: title, Style: workbook.Title}
	rows[0][codeCol] = workbook.Cell{Text: f.code(), Style: workbook.Note}
	for _, h := range heads {
		rows[2] = append(rows[2], workbook.Cell{Text: h, Style: workbook.Heading})
	}
	for _, st := range f.students {
		row := []workbook.Cell{{Text: st.Admission, Style: workbook.Locked}, {Text: st.Name, Style: workbook.Locked}}
		for range heads[2:] {
			row = append(row, workbook.Cell{Style: workbook.Plain})
		}
		for i, x := range saved(st) {
			switch x := x.(type) {
			case int:
				row[at+i] = workbook.Cell{Num: float64(x), IsNum: true, Style: workbook.Plain}
			case string:
				row[at+i] = workbook.Cell{Text: x, Style: workbook.Plain}
			}
		}
		rows = append(rows, row)
	}
	first, last := 4, 3+len(f.students)
	widths := []float64{16, 26}
	var xc []workbook.Check
	for i, k := range checks {
		col := workbook.ColName(2 + i)
		w := math.Max(12, math.Min(22, float64(len(heads[2+i]))*0.9))
		if heads[2+i] == colComment {
			w = 40
		}
		widths = append(widths, w)
		if k.what == "" {
			continue
		}
		min := 0.0
		if strings.HasSuffix(heads[2+i], ratingsSuffix) {
			min = 1
		}
		xc = append(xc, workbook.Check{Ref: fmt.Sprintf("%s%d:%s%d", col, first, col, last), Min: min, Max: k.max, Whole: k.whole, Message: k.what})
	}
	scores := workbook.Sheet{Name: "Scores", Rows: rows, Widths: widths, Hidden: []int{codeCol}, Checks: xc, Protect: true, Freeze: 3}
	grading := workbook.Sheet{Name: "Grading", Rows: [][]workbook.Cell{{{Text: "How totals are graded", Style: workbook.Title}}, {{Text: "From", Style: workbook.Heading}, {Text: "To", Style: workbook.Heading}, {Text: "Grade", Style: workbook.Heading}, {Text: "", Style: workbook.Heading}}}, Widths: []float64{8, 8, 8, 16}}
	for _, b := range f.setup.Scale {
		grading.Rows = append(grading.Rows, []workbook.Cell{{Num: float64(b.From), IsNum: true, Style: workbook.Locked}, {Num: float64(b.To), IsNum: true, Style: workbook.Locked}, {Text: b.Grade, Style: workbook.Locked}, {Text: b.Word, Style: workbook.Locked}})
	}
	grading.Rows = append(grading.Rows, []workbook.Cell{}, []workbook.Cell{{Text: fmt.Sprintf("Pass mark: %d", f.setup.PassMark), Style: workbook.Note}})
	body, err := workbook.Write(scores, grading)
	return Template{Name: base + ".xlsx", ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Body: body}, err
}

// --- reading a sheet ---

// SheetProblem is one thing on a sheet that cannot be taken.
type SheetProblem struct {
	Row    string `json:"row"`    // "Row 12", "Column K", or "" for the sheet
	Column string `json:"column"` // the column's heading, or what is missing
	Why    string `json:"why"`
	// AddSubject offers to add to the class a subject the school has but
	// the class does not take (a class sheet).
	AddSubject *uuid.UUID `json:"add_subject,omitempty"`
}

// SheetError refuses a sheet: nothing was saved.
type SheetError struct {
	Problems []SheetProblem
	Total    int
	Message  string
}

func (e *SheetError) Error() string { return e.Message }

// HeadingRead is a heading Taskiem read as something else.
type HeadingRead struct {
	Heading string `json:"heading"`
	As      string `json:"as"`
}

// SubjectAbsent counts a subject's students with a blank exam (absent), or
// with another assessment blank.
type SubjectAbsent struct {
	Subject  string `json:"subject"`
	Students int    `json:"students"`
}

// SheetPlan is a sheet read and checked: what it holds and what saving it
// changes. Saved when it was confirmed and saved.
type SheetPlan struct {
	Hash     string          `json:"hash"`
	FileName string          `json:"file_name"`
	Class    string          `json:"class"`
	Term     string          `json:"term"`
	Subject  *string         `json:"subject"`
	Students int             `json:"students"`
	Subjects []string        `json:"subjects"`
	Changes  []SubjectChange `json:"changes"`
	// Absent are those with a blank exam; Blank those with another
	// assessment blank, which counts as 0; MissedExam is how a missed exam
	// counts (absent: left out of the average; zero).
	Absent []SubjectAbsent `json:"absent"`
	Blank  []SubjectAbsent `json:"blank"`
	// ExamBlank are the subjects whose whole exam column is blank: the exam
	// is not on this sheet, so none is taken as absent and what is saved of
	// it stays.
	ExamBlank  []string      `json:"exam_blank"`
	MissedExam string        `json:"missed_exam_counts"`
	Read       []HeadingRead `json:"read"`
	Ignored    []string      `json:"ignored"`
	Extras     []string      `json:"extras"` // the days, comment and ratings columns it carries
	// Records is what saving it changes in them: a blank cell changes
	// nothing.
	Records []RecordsChanged `json:"records"`
	Saved   bool             `json:"saved"`
}

// RecordsChanged is how many students' days present, days open, class
// teacher's comments or ratings a class sheet changes: Added where nothing
// was saved, Replaced where something was.
type RecordsChanged struct {
	What     string `json:"what"`
	Added    int    `json:"added"`
	Replaced int    `json:"replaced"`
}

// norm is a heading or value as compared: lower case, without a maximum
// in brackets, dots, apostrophes and repeated spaces.
func norm(s string) string {
	s = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(s, "\uFEFF")))
	s = regexp.MustCompile(`\([^)]*\)`).ReplaceAllString(s, " ")
	s = strings.NewReplacer(".", " ", "'", "", "’", "", "_", " ", "-", " ", ":", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// squash is norm without spaces: "CA 1" and "CA1" are one.
func squash(s string) string { return strings.ReplaceAll(norm(s), " ", "") }

// subjectAliases are short forms schools commonly write, by the subject
// name they stand for.
var subjectAliases = map[string][]string{
	"mathematics":                   {"maths", "math", "mth", "gen maths", "general mathematics"},
	"english language":              {"english", "eng", "eng lang"},
	"basic science":                 {"basic sci", "b sci", "bsc"},
	"basic technology":              {"basic tech", "b tech"},
	"civic education":               {"civic", "civic edu", "civics"},
	"business studies":              {"bus studies", "business", "bus stud"},
	"computer studies":              {"computer", "ict", "computer science"},
	"agricultural science":          {"agric", "agric science", "agric sci", "agriculture"},
	"christian religious studies":   {"crs", "c r s"},
	"islamic religious studies":     {"irs", "i r s"},
	"social studies":                {"social", "soc studies"},
	"physical and health education": {"phe", "p h e"},
	"home economics":                {"home econs", "home econ"},
	"cultural and creative arts":    {"cca", "c c a"},
	"french":                        {"french language"},
	"further mathematics":           {"further maths", "f maths"},
	"economics":                     {"econs"},
	"literature in english":         {"literature", "lit", "lit in eng"},
	"physics":                       {"phy"},
	"chemistry":                     {"chem"},
	"biology":                       {"bio"},
	"geography":                     {"geog"},
	"government":                    {"govt"},
}

func assessmentAliases(a string) []string {
	out := []string{squash(a)}
	switch squash(a) {
	case "exam":
		out = append(out, "examination", "exams")
	case "ca1":
		out = append(out, "1stca", "firstca", "test1")
	case "ca2":
		out = append(out, "2ndca", "secondca", "test2")
	case "ca3":
		out = append(out, "3rdca", "thirdca", "test3")
	}
	return out
}

// ignoredHeadings are columns a sheet may have that Taskiem works out or
// does not need.
var ignoredHeadings = map[string]bool{"total": true, "totals": true, "grade": true, "grades": true, "position": true, "pos": true, "average": true, "avg": true,
	"remark": true, "remarks": true, "sn": true, "s n": true, "no": true, "serial": true, "class": true, "gender": true, "sex": true, "rank": true}

var admissionHeadings = map[string]bool{"admission no": true, "admission number": true, "admission": true, "adm no": true, "admission num": true, "reg no": true}
var nameHeadings = map[string]bool{"name": true, "student": true, "student name": true, "students name": true, "full name": true, "names": true}

// scoreCol is a column of scores.
type scoreCol struct {
	subject    ClassSubject
	assessment Assessment
}

// sheetCols is how a sheet's columns were read.
type sheetCols struct {
	admission, name           int
	daysIn, daysOpen, comment int
	ratings                   map[int]string
	scores                    map[int]scoreCol
}

type schoolSubject struct {
	id    uuid.UUID
	name  string
	short string
}

// subjectNames are the forms a subject's name is matched by, longest first.
func subjectNames(name, short string) []string {
	forms := []string{squash(name)}
	if short != "" {
		forms = append(forms, squash(short))
	}
	for _, a := range subjectAliases[norm(name)] {
		forms = append(forms, squash(a))
	}
	sort.Slice(forms, func(i, j int) bool { return len(forms[i]) > len(forms[j]) })
	return forms
}

// readColumns reads a sheet's heading row.
func (f sheetFor) readColumns(heads []string, school []schoolSubject, plan *SheetPlan, problem func(SheetProblem)) sheetCols {
	c := sheetCols{admission: -1, name: -1, daysIn: -1, daysOpen: -1, comment: -1, ratings: map[int]string{}, scores: map[int]scoreCol{}}
	seen := map[string]int{}
	ratings := map[string]string{}
	for _, r := range f.setup.Ratings {
		ratings[squash(r)] = r
	}
	taken := map[uuid.UUID]bool{}
	for _, sub := range f.class.Subjects {
		taken[sub.SubjectID] = true
	}
	for i, h := range heads {
		n := norm(h)
		col := "Column " + workbook.ColName(i)
		if n == "" {
			continue
		}
		key := ""
		switch {
		case admissionHeadings[n]:
			c.admission, key = i, "admission"
		case nameHeadings[n]:
			c.name, key = i, "name"
		case ignoredHeadings[n]:
			plan.Ignored = append(plan.Ignored, strings.TrimSpace(h))
			continue
		case f.subject == nil && (n == "days present" || n == "present" || n == "attendance"):
			c.daysIn, key = i, "days present"
		case f.subject == nil && (n == "days open" || n == "school days" || n == "days school opened" || n == "times school opened"):
			c.daysOpen, key = i, "days open"
		case f.subject == nil && (n == "teachers comment" || n == "comment" || n == "comments" || n == "class teachers comment" || n == "teacher comment"):
			c.comment, key = i, "comment"
		case f.subject == nil && ratings[squash(h)] != "":
			c.ratings[i], key = ratings[squash(h)], "rating:"+ratings[squash(h)]
		}
		if key == "" {
			sc, why, add := f.scoreColumn(h, school, taken)
			if why != "" {
				problem(SheetProblem{Row: col, Column: strings.TrimSpace(h), Why: why, AddSubject: add})
				continue
			}
			c.scores[i] = sc
			key = sc.subject.SubjectID.String() + "/" + sc.assessment.Name
			if canon := sc.subject.Name + " " + sc.assessment.Name; norm(h) != norm(canon) && norm(h) != norm(sc.assessment.Name) {
				plan.Read = append(plan.Read, HeadingRead{Heading: strings.TrimSpace(h), As: canon})
			}
		}
		if j, dup := seen[key]; dup {
			problem(SheetProblem{Row: col, Column: strings.TrimSpace(h), Why: fmt.Sprintf("the same as column %s", workbook.ColName(j))})
			continue
		}
		seen[key] = i
	}
	if c.admission < 0 {
		problem(SheetProblem{Column: colAdmission, Why: "the sheet has no Admission no. column: rows are matched by admission number"})
	}
	return c
}

// scoreColumn reads a heading as a subject's assessment; why says why it
// cannot be, and add offers a subject the school has that the class does
// not take.
func (f sheetFor) scoreColumn(h string, school []schoolSubject, taken map[uuid.UUID]bool) (scoreCol, string, *uuid.UUID) {
	sq := squash(h)
	assess := func(rest string) (Assessment, bool) {
		for _, a := range f.setup.Assessments {
			for _, al := range assessmentAliases(a.Name) {
				if rest == al {
					return a, true
				}
			}
		}
		return Assessment{}, false
	}
	// A subject sheet may name the assessment alone.
	if f.subject != nil {
		if a, ok := assess(sq); ok {
			return scoreCol{*f.subject, a}, "", nil
		}
	}
	var names []string
	for _, a := range f.setup.Assessments {
		names = append(names, a.Name)
	}
	for _, sub := range f.subjects() {
		for _, form := range subjectNames(sub.Name, sub.ShortName) {
			if rest, ok := strings.CutPrefix(sq, form); ok && rest != "" {
				if a, ok := assess(rest); ok {
					return scoreCol{sub, a}, "", nil
				}
				return scoreCol{}, fmt.Sprintf("the school's assessments are %s", strings.Join(names, ", ")), nil
			}
		}
	}
	for _, sub := range school {
		for _, form := range subjectNames(sub.name, sub.short) {
			if rest, ok := strings.CutPrefix(sq, form); ok && rest != "" {
				if _, ok := assess(rest); !ok {
					continue
				}
				if f.subject != nil {
					return scoreCol{}, fmt.Sprintf("this is a sheet for %s only", f.subject.Name), nil
				}
				if !taken[sub.id] {
					id := sub.id
					return scoreCol{}, fmt.Sprintf("%s does not take %s", f.class.Class, sub.name), &id
				}
			}
		}
	}
	return scoreCol{}, "Taskiem does not know this column: name it as a subject and assessment, such as Mathematics CA1", nil
}

// readScore reads a score cell: nil for a blank or ABS (absent).
func readScore(v string, max int) (*float64, string) {
	t := strings.TrimSpace(v)
	switch strings.ToLower(t) {
	case "", "abs", "absent", "-", "–", "—":
		return nil, ""
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(t, ",", "."), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return nil, fmt.Sprintf("%q is not a number", t)
	}
	if n < 0 {
		return nil, fmt.Sprintf("%s is below 0", t)
	}
	if n > float64(max)+1e-9 {
		return nil, fmt.Sprintf("%s is over %d", t, max)
	}
	if r := math.Round(n*100) / 100; math.Abs(r-n) > 1e-9 {
		return nil, fmt.Sprintf("%s has more than two decimal places", t)
	}
	return &n, ""
}

func readWhole(v string, lo, hi int) (*int, string) {
	t := strings.TrimSpace(v)
	if t == "" {
		return nil, ""
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil || f != math.Trunc(f) {
		return nil, fmt.Sprintf("%q is not a whole number", t)
	}
	n := int(f)
	if n < lo || n > hi {
		return nil, fmt.Sprintf("%d is not from %d to %d", n, lo, hi)
	}
	return &n, ""
}

// sheetRow is a student's row as read.
type sheetRow struct {
	student  enrolledStudent
	scores   map[scoreCol]*float64
	daysIn   *int
	daysOpen *int
	comment  *string
	ratings  map[string]int
}

// readSheet reads and checks a sheet in full.
func (s *Schools) readSheet(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f sheetFor, fileName string, data []byte) (SheetPlan, []sheetRow, sheetCols, error) {
	plan := SheetPlan{FileName: fileName, Class: f.class.Class, Term: f.term.Label(), Read: []HeadingRead{}, Ignored: []string{}, Extras: []string{},
		Subjects: []string{}, Changes: []SubjectChange{}, Absent: []SubjectAbsent{}, Blank: []SubjectAbsent{}, ExamBlank: []string{}, MissedExam: f.setup.MissedExam, Records: []RecordsChanged{}}
	if f.subject != nil {
		plan.Subject = &f.subject.Name
	}
	var problems []SheetProblem
	total := 0
	problem := func(p SheetProblem) {
		total++
		if len(problems) < MaxSheetProblems {
			problems = append(problems, p)
		}
	}
	refuse := func(msg string) error {
		return &SheetError{Message: msg, Problems: []SheetProblem{}}
	}
	if len(data) > MaxSheetBytes {
		return plan, nil, sheetCols{}, refuse("The file is too big: up to 2 MB.")
	}
	kind := datatables.FileKind(fileName, "")
	if kind == "" {
		return plan, nil, sheetCols{}, refuse("Upload the sheet as Excel (.xlsx) or CSV.")
	}
	recs, err := datatables.ReadRawFile(kind, data, maxSheetRows)
	var tooMany datatables.TooManyRows
	switch {
	case errors.As(err, &tooMany):
		return plan, nil, sheetCols{}, refuse(fmt.Sprintf("The sheet has more than %d rows.", maxSheetRows))
	case errors.Is(err, datatables.ErrFile):
		return plan, nil, sheetCols{}, refuse(strings.TrimPrefix(err.Error(), datatables.ErrFile.Error()+": ") + ".")
	case err != nil:
		return plan, nil, sheetCols{}, err
	}
	// The template's own mark: the class, term and subject it was made for.
	for _, rec := range recs[:min(len(recs), 5)] {
		for _, cell := range rec {
			code, ok := strings.CutPrefix(strings.TrimSpace(cell), sheetCodePrefix)
			if !ok {
				continue
			}
			parts := strings.Split(code, ":")
			if len(parts) != 3 {
				continue
			}
			if parts[0] != f.class.ClassID.String() || parts[1] != f.term.ID.String() {
				return plan, nil, sheetCols{}, refuse(fmt.Sprintf("This sheet was made for another class or term, not %s %s. Download the template for %s and use that.", f.class.Class, f.term.Label(), f.class.Class))
			}
			if f.subject != nil && parts[2] != f.subject.SubjectID.String() {
				switch name := f.subject.Name; {
				case parts[2] != "class":
					return plan, nil, sheetCols{}, refuse(fmt.Sprintf("This sheet was made for another subject, not %s. Download the %s template and use that.", name, name))
				case f.manage:
					return plan, nil, sheetCols{}, refuse(fmt.Sprintf("This is the class sheet, not the %s sheet. Upload it as the class sheet, or download the %s template.", name, name))
				default:
					return plan, nil, sheetCols{}, refuse(fmt.Sprintf("This is the sheet for the whole class, which those who set results up bring in. Download the %s template and type your scores in it.", name))
				}
			}
		}
	}
	// The heading row: the first with an admission number column.
	header := -1
	for i, rec := range recs[:min(len(recs), 12)] {
		for _, cell := range rec {
			if admissionHeadings[norm(cell)] {
				header = i
				break
			}
		}
		if header >= 0 {
			break
		}
	}
	if header < 0 {
		return plan, nil, sheetCols{}, refuse("Taskiem cannot find the heading row: it needs a column called Admission no. Download the template and use that.")
	}
	rows, err := tx.Query(ctx, `SELECT id, name, short_name FROM school_subjects WHERE tenant_id = $1 AND deleted_at IS NULL`, tenant)
	if err != nil {
		return plan, nil, sheetCols{}, err
	}
	school, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (schoolSubject, error) {
		var x schoolSubject
		return x, r.Scan(&x.id, &x.name, &x.short)
	})
	if err != nil {
		return plan, nil, sheetCols{}, err
	}
	cols := f.readColumns(recs[header], school, &plan, problem)
	// Each subject on the sheet has every assessment.
	covered := map[uuid.UUID]map[string]bool{}
	for _, sc := range cols.scores {
		if covered[sc.subject.SubjectID] == nil {
			covered[sc.subject.SubjectID] = map[string]bool{}
		}
		covered[sc.subject.SubjectID][sc.assessment.Name] = true
	}
	var subs []ClassSubject
	for _, sub := range f.subjects() {
		have := covered[sub.SubjectID]
		if have == nil {
			continue
		}
		subs = append(subs, sub)
		for _, a := range f.setup.Assessments {
			if !have[a.Name] {
				problem(SheetProblem{Column: sub.Name + " " + a.Name, Why: "the sheet has no column for it"})
			}
		}
	}
	if len(cols.scores) == 0 && total == 0 {
		problem(SheetProblem{Why: "the sheet has no score columns, such as Mathematics CA1"})
	}
	if cols.daysIn >= 0 || cols.daysOpen >= 0 {
		plan.Extras = append(plan.Extras, "days present")
	}
	if cols.comment >= 0 {
		plan.Extras = append(plan.Extras, "teacher's comments")
	}
	if len(cols.ratings) > 0 {
		plan.Extras = append(plan.Extras, "ratings")
	}
	byAdmission := map[string]enrolledStudent{}
	for _, st := range f.students {
		byAdmission[strings.ToUpper(st.Admission)] = st
	}
	days := f.term.daysOpen()
	classDays := classDaysOpen(f.recs)
	seen := map[uuid.UUID]int{}
	var out []sheetRow
	typed := map[scoreCol]bool{} // columns with something in them, ABS too
	if cols.admission >= 0 {
		for i := header + 1; i < len(recs); i++ {
			rec := recs[i]
			cell := func(c int) string {
				if c < 0 || c >= len(rec) {
					return ""
				}
				return strings.TrimSpace(rec[c])
			}
			blank := true
			for _, v := range rec {
				blank = blank && strings.TrimSpace(v) == ""
			}
			if blank {
				continue
			}
			rowName := fmt.Sprintf("Row %d", i+1)
			adm := cell(cols.admission)
			if adm == "" {
				problem(SheetProblem{Row: rowName, Column: colAdmission, Why: "no admission number"})
				continue
			}
			st, ok := byAdmission[strings.ToUpper(adm)]
			if !ok {
				problem(SheetProblem{Row: rowName, Column: colAdmission, Why: fmt.Sprintf("%s is not in %s this term", adm, f.class.Class)})
				continue
			}
			if j, dup := seen[st.ID]; dup {
				problem(SheetProblem{Row: rowName, Column: colAdmission, Why: fmt.Sprintf("%s is on row %d too", adm, j)})
				continue
			}
			seen[st.ID] = i + 1
			r := sheetRow{student: st, scores: map[scoreCol]*float64{}, ratings: map[string]int{}}
			for c, sc := range cols.scores {
				v, why := readScore(cell(c), sc.assessment.Max)
				if why != "" {
					problem(SheetProblem{Row: rowName, Column: sc.subject.Name + " " + sc.assessment.Name, Why: why})
					continue
				}
				r.scores[sc] = v
				typed[sc] = typed[sc] || cell(c) != ""
			}
			if cols.daysOpen >= 0 {
				v, why := readWhole(cell(cols.daysOpen), 0, 366)
				if why != "" {
					problem(SheetProblem{Row: rowName, Column: colDaysOpen, Why: why})
				}
				r.daysOpen = v
			}
			// What is saved stays where the sheet has nothing: a blank cell,
			// or the term's weekdays a template was made with, once the
			// class's days open are typed.
			old := f.recs[st.ID]
			if r.daysOpen == nil || (classDays != nil && *r.daysOpen == days) {
				r.daysOpen = old.daysOpen
			}
			hi := days
			if r.daysOpen != nil {
				hi = *r.daysOpen
			} else if classDays != nil {
				hi = *classDays
			}
			if cols.daysIn >= 0 {
				v, why := readWhole(cell(cols.daysIn), 0, hi)
				if why != "" {
					problem(SheetProblem{Row: rowName, Column: colDaysIn, Why: why})
				}
				r.daysIn = v
			}
			if r.daysIn == nil {
				r.daysIn = old.daysPresent
				if r.daysIn != nil && *r.daysIn > hi && (old.daysOpen == nil || *old.daysOpen != hi) {
					problem(SheetProblem{Row: rowName, Column: colDaysOpen, Why: fmt.Sprintf("%d is less than the %d days present saved for %s", hi, *r.daysIn, st.Name)})
				}
			}
			if cols.comment >= 0 {
				v := cell(cols.comment)
				if len([]rune(v)) > 500 {
					problem(SheetProblem{Row: rowName, Column: colComment, Why: "longer than 500 letters"})
				}
				if v == "" {
					v = old.comment
				}
				r.comment = &v
			}
			maps.Copy(r.ratings, old.ratings)
			for c, name := range cols.ratings {
				v, why := readWhole(cell(c), 1, 5)
				if why != "" {
					problem(SheetProblem{Row: rowName, Column: name, Why: why})
				} else if v != nil {
					r.ratings[name] = *v
				}
			}
			out = append(out, r)
		}
		for _, st := range f.students {
			if _, ok := seen[st.ID]; !ok {
				problem(SheetProblem{Column: "Missing", Why: fmt.Sprintf("%s (%s) is not on the sheet", st.Name, st.Admission)})
			}
		}
	}
	if total > 0 {
		word := "things"
		if total == 1 {
			word = "thing"
		}
		return plan, nil, cols, &SheetError{Message: fmt.Sprintf("Nothing was saved: %d %s to fix.", total, word), Problems: problems, Total: total}
	}
	// What saving it changes, and who is absent.
	plan.Students = len(out)
	exam := f.setup.Assessments[len(f.setup.Assessments)-1]
	for _, sub := range subs {
		plan.Subjects = append(plan.Subjects, sub.Name)
		noExam := !typed[scoreCol{sub, exam}]
		if noExam {
			plan.ExamBlank = append(plan.ExamBlank, sub.Name)
			for _, r := range out {
				delete(r.scores, scoreCol{sub, exam})
			}
		}
		old := map[string]*float64{}
		rows, err := tx.Query(ctx, `SELECT student_id, assessment, value::float8 FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = $3 AND student_id = ANY($4)`,
			tenant, f.term.ID, sub.SubjectID, slices.Collect(maps.Keys(seen)))
		if err != nil {
			return plan, nil, cols, err
		}
		for rows.Next() {
			var st uuid.UUID
			var a string
			var v *float64
			if err := rows.Scan(&st, &a, &v); err != nil {
				rows.Close()
				return plan, nil, cols, err
			}
			old[st.String()+"/"+a] = v
		}
		if err := rows.Err(); err != nil {
			return plan, nil, cols, err
		}
		ch := SubjectChange{Subject: sub.Name, New: len(old) == 0}
		absent, blank := 0, 0
		for _, r := range out {
			gap := false
			for i, a := range f.setup.Assessments {
				if noExam && a == exam {
					continue
				}
				v := r.scores[scoreCol{sub, a}]
				switch {
				case v != nil:
				case i == len(f.setup.Assessments)-1:
					absent++
				default:
					gap = true
				}
				if was, ok := old[r.student.ID.String()+"/"+a.Name]; !ch.New && (!ok || !sameScore(was, v)) {
					ch.Changed++
				}
			}
			if gap {
				blank++
			}
		}
		plan.Changes = append(plan.Changes, ch)
		if absent > 0 {
			plan.Absent = append(plan.Absent, SubjectAbsent{Subject: sub.Name, Students: absent})
		}
		if blank > 0 {
			plan.Blank = append(plan.Blank, SubjectAbsent{Subject: sub.Name, Students: blank})
		}
	}
	if f.subject == nil {
		plan.Records = recordsChanged(out, cols, f.recs)
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00", f.code(), fileName)
	h.Write(data)
	plan.Hash = hex.EncodeToString(h.Sum(nil))[:32]
	return plan, out, cols, nil
}

// recordsChanged counts what a class sheet changes in the students' days,
// comments and ratings (recordChanges says whose).
func recordsChanged(rows []sheetRow, cols sheetCols, recs map[uuid.UUID]storedRecord) []RecordsChanged {
	n := map[string]*RecordsChanged{}
	for _, r := range rows {
		old := recs[r.student.ID]
		list, _ := recordChanges([]sheetRow{r}, cols, recs)
		for _, x := range list {
			for _, what := range x.What {
				if n[what] == nil {
					n[what] = &RecordsChanged{What: what}
				}
				had := map[string]bool{recordDaysIn: old.daysPresent != nil, recordDaysOpen: old.daysOpen != nil, recordComment: old.comment != "", recordRatings: len(old.ratings) > 0}
				if had[what] {
					n[what].Replaced++
				} else {
					n[what].Added++
				}
			}
		}
	}
	out := []RecordsChanged{}
	for _, what := range []string{recordDaysIn, recordDaysOpen, recordComment, recordRatings} {
		if n[what] != nil {
			out = append(out, *n[what])
		}
	}
	return out
}

func sameScore(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return math.Abs(*a-*b) < 0.005
}

// Sheet reads and checks a sheet for a class and term (a subject's, when
// subject is given). Without confirm, or with a confirm that is not the
// plan's hash, nothing is saved (a stale confirm is refused); with the
// plan's hash, its scores replace what it covers. A sheet with any problem
// answers a *SheetError and saves nothing.
func (s *Schools) Sheet(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, subject *uuid.UUID, fileName string, data []byte, confirm string, v Viewer, by string) (SheetPlan, error) {
	f, err := s.sheetFor(ctx, tx, tenant, termID, class, subject, v)
	if err != nil {
		return SheetPlan{}, err
	}
	if err := locked(ctx, tx, tenant, f.term.ID, class, f.class.Class); err != nil {
		return SheetPlan{}, err
	}
	fileName = strings.TrimSpace(fileName)
	if fileName == "" || len(fileName) > 200 {
		return SheetPlan{}, invalid("give the file's name, such as jss1-first-term.xlsx")
	}
	plan, rows, cols, err := s.readSheet(ctx, tx, tenant, f, fileName, data)
	if err != nil || confirm == "" {
		return plan, err
	}
	if confirm != plan.Hash {
		return plan, refused("the sheet is not the one checked: check it again before saving")
	}
	before, err := subjectsIn(ctx, tx, tenant, f.term.ID, class)
	if err != nil {
		return plan, err
	}
	if err := s.saveSheet(ctx, tx, tenant, f, &plan, rows, cols, fileName, UploadSheet, "", v.UserID, by); err != nil {
		return plan, err
	}
	return plan, tellReady(ctx, tx, tenant, f, before, v.UserID, by)
}

// saveSheet saves a sheet read and checked: its scores, and on a class
// sheet the columns of the record it carries. kind is a sheet, or a
// correction's sheet approved.
func (s *Schools) saveSheet(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f sheetFor, plan *SheetPlan, rows []sheetRow, cols sheetCols, fileName, kind, note string, userID uuid.UUID, by string) error {
	class := f.class.ClassID
	// The term keeps the set-up of its first upload.
	setup, _ := json.Marshal(f.setup)
	if _, err := tx.Exec(ctx, `INSERT INTO school_term_results_setup (tenant_id, term_id, setup) VALUES ($1, $2, $3) ON CONFLICT (term_id) DO NOTHING`, tenant, f.term.ID, setup); err != nil {
		return err
	}
	var subs []uuid.UUID
	noExam := []uuid.UUID{}
	for _, sub := range f.subjects() {
		if slices.Contains(plan.Subjects, sub.Name) {
			subs = append(subs, sub.SubjectID)
		}
		if slices.Contains(plan.ExamBlank, sub.Name) {
			noExam = append(noExam, sub.SubjectID)
		}
	}
	var subjectID *uuid.UUID
	if f.subject != nil {
		subjectID = &f.subject.SubjectID
	}
	user, err := actorUser(ctx, tx, userID, by)
	if err != nil {
		return err
	}
	changes, _ := json.Marshal(plan.Changes)
	upload := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO school_score_uploads (id, tenant_id, term_id, class_id, subject_id, file_name, file_hash, subjects, students, changes, uploaded_by_user, created_by, kind, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`, upload, tenant, f.term.ID, class, subjectID, fileName, plan.Hash, subs, plan.Students, changes, user, by, kind, note); err != nil {
		return err
	}
	students := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		students = append(students, r.student.ID)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = ANY($3) AND student_id = ANY($4)
		AND NOT (subject_id = ANY($5) AND assessment = $6)`, tenant, f.term.ID, subs, students, noExam, f.setup.Assessments[len(f.setup.Assessments)-1].Name); err != nil {
		return err
	}
	batch := &pgx.Batch{}
	for _, r := range rows {
		for sc, v := range r.scores {
			batch.Queue(`INSERT INTO school_scores (tenant_id, term_id, student_id, subject_id, assessment, value, upload_id) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				tenant, f.term.ID, r.student.ID, sc.subject.SubjectID, sc.assessment.Name, v, upload)
		}
		if f.subject == nil && (cols.daysIn >= 0 || cols.daysOpen >= 0 || cols.comment >= 0 || len(cols.ratings) > 0) {
			ratings, _ := json.Marshal(r.ratings)
			comment := ""
			if r.comment != nil {
				comment = *r.comment
			}
			// Only what the sheet carries is changed.
			batch.Queue(`INSERT INTO school_student_terms (tenant_id, term_id, student_id, days_present, days_open, teacher_comment, ratings, updated_by)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				ON CONFLICT (term_id, student_id) DO UPDATE SET
					days_present = CASE WHEN $9 THEN EXCLUDED.days_present ELSE school_student_terms.days_present END,
					days_open = CASE WHEN $10 THEN EXCLUDED.days_open ELSE school_student_terms.days_open END,
					teacher_comment = CASE WHEN $11 THEN EXCLUDED.teacher_comment ELSE school_student_terms.teacher_comment END,
					ratings = CASE WHEN $12 THEN EXCLUDED.ratings ELSE school_student_terms.ratings END,
					updated_by = EXCLUDED.updated_by, updated_at = now()`,
				tenant, f.term.ID, r.student.ID, r.daysIn, r.daysOpen, comment, ratings, by, cols.daysIn >= 0, cols.daysOpen >= 0, cols.comment >= 0, len(cols.ratings) > 0)
		}
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return err
	}
	plan.Saved = true
	return nil
}

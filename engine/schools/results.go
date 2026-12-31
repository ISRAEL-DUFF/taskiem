package schools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
)

// Results, step R1 (docs/spec/school-results.md 4, 12): the school's
// results set-up, its subjects, and each class's subjects and teachers for
// a session. Scores, sheets and report cards come in later steps (R2 on).

// Assessment is one scored part of a subject's term (CA1, Exam) and its
// maximum.
type Assessment struct {
	Name string `json:"name"`
	Max  int    `json:"max"`
}

// Band is one grade of the scale: a total from From to To (inclusive)
// gets Grade and Word.
type Band struct {
	From  int    `json:"from"`
	To    int    `json:"to"`
	Grade string `json:"grade"`
	Word  string `json:"word"`
}

// How positions are shown when students tie, and how a missed exam counts.
const (
	TiesSkip            = "skip"   // 1st, 2nd, 2nd, 4th
	TiesDense           = "dense"  // 1st, 2nd, 2nd, 3rd
	MissedExamAbsent    = "absent" // left out of the average, marked ABS
	MissedExamCountZero = "zero"   // counted as zero
)

// ResultsSetup is how a school scores and reports a term.
type ResultsSetup struct {
	Assessments   []Assessment `json:"assessments"`
	Scale         []Band       `json:"scale"`
	PassMark      int          `json:"pass_mark"`
	Ratings       []string     `json:"ratings"`
	ShowPositions bool         `json:"show_positions"`
	Ties          string       `json:"ties"`
	MissedExam    string       `json:"missed_exam"`
	// Withhold keeps a published result from a family whose student is not
	// cleared for the term (told to see the bursar instead).
	Withhold bool `json:"withhold"`
	// CommentTemplates fill a blank head's comment by the student's average
	// when a class is approved (R5).
	CommentTemplates []CommentTemplate `json:"comment_templates"`
	// Saved is false while the school has never saved its own: these are
	// the defaults.
	Saved     bool       `json:"saved"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// CommentTemplate is the head's comment for averages From to To
// (inclusive, whole numbers).
type CommentTemplate struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Text string `json:"text"`
}

// MaxTemplates is how many comment templates a school may have.
const MaxTemplates = 10

// DefaultTemplates are the head's comments a school starts from.
func DefaultTemplates() []CommentTemplate {
	return []CommentTemplate{
		{70, 100, "An excellent result. Keep it up."}, {60, 69, "A very good result. Well done."},
		{50, 59, "A good result. Aim higher next term."}, {40, 49, "A fair result. More effort is needed."},
		{0, 39, "A weak result. Work harder; we will help."},
	}
}

// Template is the head's comment template for an average, or "".
func (in ResultsSetup) Template(average *float64) string {
	if average == nil {
		return ""
	}
	whole := int(*average + 0.5)
	for _, t := range in.CommentTemplates {
		if whole >= t.From && whole <= t.To {
			return t.Text
		}
	}
	return ""
}

// DefaultResultsSetup is the set-up a school starts from: three CAs of 10
// and an exam of 70, the common WAEC-style scale, a pass mark of 40.
func DefaultResultsSetup() ResultsSetup {
	return ResultsSetup{
		Assessments: []Assessment{{"CA1", 10}, {"CA2", 10}, {"CA3", 10}, {"Exam", 70}},
		Scale: []Band{
			{70, 100, "A", "Excellent"}, {60, 69, "B", "Very good"}, {50, 59, "C", "Good"},
			{45, 49, "D", "Fair"}, {40, 44, "E", "Pass"}, {0, 39, "F", "Fail"},
		},
		PassMark:         40,
		Ratings:          []string{},
		ShowPositions:    true,
		Ties:             TiesSkip,
		MissedExam:       MissedExamAbsent,
		Withhold:         true,
		CommentTemplates: DefaultTemplates(),
	}
}

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

// check tidies a set-up and says what is wrong with it, plainly.
func (in *ResultsSetup) check() error {
	if len(in.Assessments) == 0 || len(in.Assessments) > 6 {
		return invalid("a subject has 1 to 6 assessments, such as CA1, CA2, CA3 and Exam")
	}
	sum := 0
	seen := map[string]bool{}
	for i := range in.Assessments {
		a := &in.Assessments[i]
		a.Name = clean(a.Name)
		switch {
		case a.Name == "" || len(a.Name) > 20:
			return invalid("each assessment needs a name of up to 20 characters, such as CA1 or Exam")
		case seen[strings.ToLower(a.Name)]:
			return invalid("two assessments are called %s: give each its own name", a.Name)
		case a.Max < 1 || a.Max > 100:
			return invalid("%s's maximum is 1 to 100", a.Name)
		}
		seen[strings.ToLower(a.Name)] = true
		sum += a.Max
	}
	if sum != 100 {
		return invalid("the assessments' maximums add up to %d: they must add up to 100", sum)
	}
	if len(in.Scale) == 0 || len(in.Scale) > 12 {
		return invalid("the grading scale has 1 to 12 grades, such as A to F")
	}
	bands := slices.Clone(in.Scale)
	slices.SortFunc(bands, func(a, b Band) int { return b.From - a.From })
	next := 100
	grades := map[string]bool{}
	for i := range bands {
		b := &bands[i]
		b.Grade, b.Word = clean(b.Grade), clean(b.Word)
		switch {
		case b.Grade == "" || len(b.Grade) > 3:
			return invalid("each grade has a letter of up to 3 characters, such as A or B2")
		case grades[strings.ToUpper(b.Grade)]:
			return invalid("the scale has grade %s twice", b.Grade)
		case len(b.Word) > 20:
			return invalid("grade %s's word has up to 20 characters, such as Excellent", b.Grade)
		case b.From < 0 || b.To > 100 || b.From > b.To:
			return invalid("grade %s runs from %d to %d: a grade runs from a lower total to a higher one, within 0 to 100", b.Grade, b.From, b.To)
		case b.To != next:
			if b.To > next {
				return invalid("grade %s overlaps the grade above it: totals %d to %d are in both", b.Grade, next+1, b.To)
			}
			return invalid("totals %d to %d have no grade: the scale has a gap above grade %s", b.To+1, next, b.Grade)
		}
		grades[strings.ToUpper(b.Grade)] = true
		next = b.From - 1
	}
	if next != -1 {
		return invalid("totals 0 to %d have no grade: the lowest grade must start at 0", next)
	}
	in.Scale = bands
	if in.PassMark < 0 || in.PassMark > 100 {
		return invalid("the pass mark is 0 to 100")
	}
	if len(in.Ratings) > 12 {
		return invalid("up to 12 ratings, such as Punctuality and Neatness")
	}
	rated := map[string]bool{}
	out := make([]string, 0, len(in.Ratings))
	for _, r := range in.Ratings {
		r = clean(r)
		if r == "" || len(r) > 30 {
			return invalid("each rating has a name of up to 30 characters, such as Punctuality")
		}
		if rated[strings.ToLower(r)] {
			return invalid("%s is rated twice", r)
		}
		rated[strings.ToLower(r)] = true
		out = append(out, r)
	}
	in.Ratings = out
	if in.Ties != TiesSkip && in.Ties != TiesDense {
		return invalid("ties are shown skip (1st, 2nd, 2nd, 4th) or dense (1st, 2nd, 2nd, 3rd)")
	}
	if in.MissedExam != MissedExamAbsent && in.MissedExam != MissedExamCountZero {
		return invalid("a missed exam is absent (left out of the average) or zero (counted as 0)")
	}
	if in.CommentTemplates == nil {
		in.CommentTemplates = []CommentTemplate{}
	}
	if len(in.CommentTemplates) > MaxTemplates {
		return invalid("up to %d head's comment templates", MaxTemplates)
	}
	ts := slices.Clone(in.CommentTemplates)
	slices.SortFunc(ts, func(a, b CommentTemplate) int { return b.From - a.From })
	for i := range ts {
		t := &ts[i]
		t.Text = clean(t.Text)
		switch {
		case t.Text == "" || len(t.Text) > 300:
			return invalid("each head's comment template has words, up to 300 characters")
		case t.From < 0 || t.To > 100 || t.From > t.To:
			return invalid("the template \"%s\" runs from %d to %d: averages run from a lower to a higher one, within 0 to 100", t.Text, t.From, t.To)
		case i > 0 && t.To >= ts[i-1].From:
			return invalid("two head's comment templates both cover an average of %d", t.To)
		}
	}
	in.CommentTemplates = ts
	return nil
}

// Grade is the scale's grade for a total.
func (in ResultsSetup) Grade(total int) Band {
	for _, b := range in.Scale {
		if total >= b.From && total <= b.To {
			return b
		}
	}
	return Band{}
}

// ResultsSetupOf reads a school's results set-up, or the defaults.
func (s *Schools) ResultsSetupOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (ResultsSetup, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return ResultsSetup{}, err
	}
	return resultsSetup(ctx, tx, tenant)
}

func resultsSetup(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (ResultsSetup, error) {
	var x ResultsSetup
	var assessments, scale, ratings, templates []byte
	var at time.Time
	err := tx.QueryRow(ctx, `SELECT assessments, scale, pass_mark, ratings, show_positions, ties, missed_exam, withhold, comment_templates, updated_at
		FROM school_results_setup WHERE tenant_id = $1`, tenant).Scan(&assessments, &scale, &x.PassMark, &ratings, &x.ShowPositions, &x.Ties, &x.MissedExam, &x.Withhold, &templates, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultResultsSetup(), nil
	}
	if err != nil {
		return x, err
	}
	for _, j := range []struct {
		b []byte
		v any
	}{{assessments, &x.Assessments}, {scale, &x.Scale}, {ratings, &x.Ratings}, {templates, &x.CommentTemplates}} {
		if err := json.Unmarshal(j.b, j.v); err != nil {
			return x, err
		}
	}
	if x.Ratings == nil {
		x.Ratings = []string{}
	}
	if x.CommentTemplates == nil {
		x.CommentTemplates = []CommentTemplate{}
	}
	x.Saved, x.UpdatedAt = true, &at
	return x, nil
}

// SaveResultsSetup saves a school's results set-up; it answers it as saved
// and whether it was the school's first.
func (s *Schools) SaveResultsSetup(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in ResultsSetup, by string) (ResultsSetup, bool, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return ResultsSetup{}, false, err
	}
	before, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return ResultsSetup{}, false, err
	}
	if in.CommentTemplates == nil {
		// Left out: the templates stay as they are.
		in.CommentTemplates = before.CommentTemplates
	}
	if err := in.check(); err != nil {
		return ResultsSetup{}, false, err
	}
	a, _ := json.Marshal(in.Assessments)
	sc, _ := json.Marshal(in.Scale)
	ra, _ := json.Marshal(in.Ratings)
	ct, _ := json.Marshal(in.CommentTemplates)
	if _, err := tx.Exec(ctx, `INSERT INTO school_results_setup (tenant_id, assessments, scale, pass_mark, ratings, show_positions, ties, missed_exam, withhold, updated_by, comment_templates)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (tenant_id) DO UPDATE SET assessments = $2, scale = $3, pass_mark = $4, ratings = $5, show_positions = $6, ties = $7,
			missed_exam = $8, withhold = $9, updated_by = $10, comment_templates = $11, updated_at = now()`,
		tenant, a, sc, in.PassMark, ra, in.ShowPositions, in.Ties, in.MissedExam, in.Withhold, by, ct); err != nil {
		return ResultsSetup{}, false, err
	}
	// No longer withholding: every result held for fees goes now (R7).
	if before.Withhold && !in.Withhold {
		if _, err := s.releaseHeld(ctx, tx, tenant, nil, by); err != nil {
			return ResultsSetup{}, false, err
		}
	}
	out, err := resultsSetup(ctx, tx, tenant)
	return out, !before.Saved, err
}

// --- subjects ---

// Subject is one of the school's subjects; Classes is how many classes take
// it now, in the current session or a later one. A past session's results
// keep it when it is removed.
type Subject struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	ShortName string    `json:"short_name"`
	Classes   int       `json:"classes"`
}

// SubjectIn is a subject to add or change.
type SubjectIn struct {
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
}

func (in *SubjectIn) check() error {
	in.Name, in.ShortName = clean(in.Name), clean(in.ShortName)
	switch {
	case in.Name == "" || len(in.Name) > 60:
		return invalid("a subject needs a name of up to 60 characters, such as Mathematics")
	case len(in.ShortName) > 20:
		return invalid("a subject's short name has up to 20 characters, such as Maths")
	}
	return nil
}

const subjectCols = `x.id, x.name, x.short_name, (SELECT count(DISTINCT c.class_id) FROM school_class_subjects c JOIN school_sessions ss ON ss.id = c.session_id JOIN school_classes cl ON cl.id = c.class_id AND cl.deleted_at IS NULL
	WHERE c.subject_id = x.id AND ss.label >= COALESCE((SELECT s2.label FROM school_terms t JOIN school_sessions s2 ON s2.id = t.session_id WHERE t.tenant_id = x.tenant_id AND t.current LIMIT 1),
		(SELECT max(s3.label) FROM school_sessions s3 WHERE s3.tenant_id = x.tenant_id), ''))`

func scanSubject(r pgx.Row) (Subject, error) {
	var x Subject
	err := r.Scan(&x.ID, &x.Name, &x.ShortName, &x.Classes)
	return x, err
}

// Subjects lists the school's subjects by name.
func (s *Schools) Subjects(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Subject, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT `+subjectCols+` FROM school_subjects x WHERE x.tenant_id = $1 AND x.deleted_at IS NULL ORDER BY lower(x.name)`, tenant)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Subject, error) { return scanSubject(r) })
	if out == nil {
		out = []Subject{}
	}
	return out, err
}

func subject(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (Subject, error) {
	x, err := scanSubject(tx.QueryRow(ctx, `SELECT `+subjectCols+` FROM school_subjects x WHERE x.tenant_id = $1 AND x.id = $2 AND x.deleted_at IS NULL`, tenant, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Subject{}, ErrNotFound
	}
	return x, err
}

func subjectTaken(err error, name string) error {
	if code, constraint := pgCode(err); code == "23505" && constraint == "school_subjects_name" {
		return refused("the school has a subject called %s already", name)
	}
	return err
}

// AddSubject adds a subject.
func (s *Schools) AddSubject(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in SubjectIn, by string) (Subject, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return Subject{}, err
	}
	if err := in.check(); err != nil {
		return Subject{}, err
	}
	id := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO school_subjects (id, tenant_id, name, short_name, created_by) VALUES ($1, $2, $3, $4, $5)`,
		id, tenant, in.Name, in.ShortName, by); err != nil {
		return Subject{}, subjectTaken(err, in.Name)
	}
	return subject(ctx, tx, tenant, id)
}

// ChangeSubject renames a subject; the classes that take it keep it.
func (s *Schools) ChangeSubject(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, in SubjectIn) (Subject, Subject, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return Subject{}, Subject{}, err
	}
	if err := in.check(); err != nil {
		return Subject{}, Subject{}, err
	}
	before, err := subject(ctx, tx, tenant, id)
	if err != nil {
		return Subject{}, Subject{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE school_subjects SET name = $3, short_name = $4 WHERE tenant_id = $1 AND id = $2`, tenant, id, in.Name, in.ShortName); err != nil {
		return Subject{}, Subject{}, subjectTaken(err, in.Name)
	}
	after, err := subject(ctx, tx, tenant, id)
	return before, after, err
}

// RemoveSubject removes a subject no class takes now.
func (s *Schools) RemoveSubject(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (Subject, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return Subject{}, err
	}
	x, err := subject(ctx, tx, tenant, id)
	if err != nil {
		return Subject{}, err
	}
	if x.Classes > 0 {
		n := "1 class"
		if x.Classes > 1 {
			n = fmt.Sprintf("%d classes", x.Classes)
		}
		return Subject{}, refused("%s is taken by %s: take it off there first, under Classes, subjects and teachers", x.Name, n)
	}
	_, err = tx.Exec(ctx, `UPDATE school_subjects SET deleted_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, id)
	return x, err
}

// --- a class's subjects and teachers ---

// Teacher is a member of the business teaching a class or subject.
type Teacher struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
}

// ClassSubject is a subject a class takes in a session, with its teacher.
type ClassSubject struct {
	SubjectID uuid.UUID `json:"subject_id"`
	Name      string    `json:"name"`
	ShortName string    `json:"short_name"`
	Teacher   *Teacher  `json:"teacher,omitempty"`
}

// ClassSubjects is a class's subjects and teachers for a session.
type ClassSubjects struct {
	ClassID      uuid.UUID      `json:"class_id"`
	Class        string         `json:"class"`
	SessionID    uuid.UUID      `json:"session_id"`
	Session      string         `json:"session"`
	ClassTeacher *Teacher       `json:"class_teacher,omitempty"`
	Subjects     []ClassSubject `json:"subjects"`
}

// ClassSubjectsIn sets a class's subjects (in order, each with its teacher
// or none) and its class teacher for a session.
type ClassSubjectsIn struct {
	ClassTeacher *uuid.UUID `json:"class_teacher_user_id"`
	Subjects     []struct {
		SubjectID uuid.UUID  `json:"subject_id"`
		Teacher   *uuid.UUID `json:"teacher_user_id"`
	} `json:"subjects"`
}

// sessionFor is the session asked for, else the current term's, else the
// latest.
func sessionFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id *uuid.UUID) (uuid.UUID, string, error) {
	var sid uuid.UUID
	var label string
	var err error
	if id != nil {
		err = tx.QueryRow(ctx, `SELECT id, label FROM school_sessions WHERE tenant_id = $1 AND id = $2`, tenant, *id).Scan(&sid, &label)
		if errors.Is(err, pgx.ErrNoRows) {
			return sid, "", ErrNotFound
		}
		return sid, label, err
	}
	err = tx.QueryRow(ctx, `SELECT ss.id, ss.label FROM school_sessions ss
		LEFT JOIN school_terms t ON t.session_id = ss.id AND t.current
		WHERE ss.tenant_id = $1 ORDER BY (t.id IS NOT NULL) DESC, ss.label DESC LIMIT 1`, tenant).Scan(&sid, &label)
	if errors.Is(err, pgx.ErrNoRows) {
		return sid, "", refused("add a session first, such as 2026/2027: a class's subjects are set for a session")
	}
	return sid, label, err
}

func teacherOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, user *uuid.UUID) (*Teacher, error) {
	if user == nil {
		return nil, nil
	}
	var t Teacher
	err := tx.QueryRow(ctx, `SELECT u.id, CASE WHEN btrim(u.name) = '' THEN u.email ELSE u.name END FROM users u
		WHERE u.id = $2 AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = u.id)`, tenant, *user).Scan(&t.UserID, &t.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, invalid("a teacher must be a member of the business: add them under Members first")
	}
	return &t, err
}

// ClassSubjectsOf reads a class's subjects and teachers for a session (the
// current one when none is given).
func (s *Schools) ClassSubjectsOf(ctx context.Context, tx pgx.Tx, tenant, class uuid.UUID, session *uuid.UUID) (ClassSubjects, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return ClassSubjects{}, err
	}
	c, err := s.Class(ctx, tx, tenant, class)
	if err != nil {
		return ClassSubjects{}, err
	}
	sid, label, err := sessionFor(ctx, tx, tenant, session)
	if err != nil {
		return ClassSubjects{}, err
	}
	out := ClassSubjects{ClassID: c.ID, Class: c.Label, SessionID: sid, Session: label, Subjects: []ClassSubject{}}
	var ct *uuid.UUID
	err = tx.QueryRow(ctx, `SELECT user_id FROM school_class_teachers WHERE class_id = $1 AND session_id = $2`, class, sid).Scan(&ct)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	if out.ClassTeacher, err = teacherOf(ctx, tx, tenant, ct); err != nil && !errors.Is(err, ErrInvalid) {
		return out, err
	}
	rows, err := tx.Query(ctx, `SELECT x.id, x.name, x.short_name, c.teacher_user_id FROM school_class_subjects c JOIN school_subjects x ON x.id = c.subject_id
		WHERE c.tenant_id = $1 AND c.class_id = $2 AND c.session_id = $3 ORDER BY c.position, lower(x.name)`, tenant, class, sid)
	if err != nil {
		return out, err
	}
	type row struct {
		cs ClassSubject
		t  *uuid.UUID
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		err := r.Scan(&x.cs.SubjectID, &x.cs.Name, &x.cs.ShortName, &x.t)
		return x, err
	})
	if err != nil {
		return out, err
	}
	for _, x := range list {
		if x.cs.Teacher, err = teacherOf(ctx, tx, tenant, x.t); err != nil && !errors.Is(err, ErrInvalid) {
			return out, err
		}
		out.Subjects = append(out.Subjects, x.cs)
	}
	return out, nil
}

// SetClassSubjects sets a class's subjects, their teachers and its class
// teacher for a session: subjects left out are taken off the class, unless
// its results hold them (subjectsMayChange). Those newly named are told.
func (s *Schools) SetClassSubjects(ctx context.Context, tx pgx.Tx, tenant, class uuid.UUID, session *uuid.UUID, in ClassSubjectsIn, by string) (ClassSubjects, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return ClassSubjects{}, err
	}
	if _, err := s.Class(ctx, tx, tenant, class); err != nil {
		return ClassSubjects{}, err
	}
	sid, _, err := sessionFor(ctx, tx, tenant, session)
	if err != nil {
		return ClassSubjects{}, err
	}
	if len(in.Subjects) > 40 {
		return ClassSubjects{}, invalid("a class takes up to 40 subjects")
	}
	before, err := s.ClassSubjectsOf(ctx, tx, tenant, class, &sid)
	if err != nil {
		return ClassSubjects{}, err
	}
	want := make([]uuid.UUID, 0, len(in.Subjects))
	for _, x := range in.Subjects {
		want = append(want, x.SubjectID)
	}
	if err := subjectsMayChange(ctx, tx, tenant, class, sid, before, want); err != nil {
		return ClassSubjects{}, err
	}
	seen := map[uuid.UUID]bool{}
	keep := make([]uuid.UUID, 0, len(in.Subjects))
	for i, x := range in.Subjects {
		if seen[x.SubjectID] {
			return ClassSubjects{}, invalid("a subject is listed twice for the class")
		}
		seen[x.SubjectID] = true
		if _, err := subject(ctx, tx, tenant, x.SubjectID); err != nil {
			if errors.Is(err, ErrNotFound) {
				return ClassSubjects{}, invalid("one of the subjects is not the school's")
			}
			return ClassSubjects{}, err
		}
		if _, err := teacherOf(ctx, tx, tenant, x.Teacher); err != nil {
			return ClassSubjects{}, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_class_subjects (tenant_id, class_id, session_id, subject_id, teacher_user_id, position, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (class_id, session_id, subject_id) DO UPDATE SET teacher_user_id = $5, position = $6`,
			tenant, class, sid, x.SubjectID, x.Teacher, i, by); err != nil {
			return ClassSubjects{}, err
		}
		keep = append(keep, x.SubjectID)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM school_class_subjects WHERE tenant_id = $1 AND class_id = $2 AND session_id = $3 AND NOT (subject_id = ANY ($4))`,
		tenant, class, sid, keep); err != nil {
		return ClassSubjects{}, err
	}
	if in.ClassTeacher == nil {
		if _, err := tx.Exec(ctx, `DELETE FROM school_class_teachers WHERE class_id = $1 AND session_id = $2`, class, sid); err != nil {
			return ClassSubjects{}, err
		}
	} else {
		if _, err := teacherOf(ctx, tx, tenant, in.ClassTeacher); err != nil {
			return ClassSubjects{}, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_class_teachers (tenant_id, class_id, session_id, user_id, created_by) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (class_id, session_id) DO UPDATE SET user_id = $4`, tenant, class, sid, *in.ClassTeacher, by); err != nil {
			return ClassSubjects{}, err
		}
	}
	after, err := s.ClassSubjectsOf(ctx, tx, tenant, class, &sid)
	if err != nil {
		return after, err
	}
	return after, tellNamed(ctx, tx, tenant, []classChange{{before, after}}, by)
}

// Staff are the business's members who may be named a subject or class
// teacher, by name (the gate's own sign-ins left out), for the set-up's
// pickers: those who set results up need not manage members to see them.
func (s *Schools) Staff(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Teacher, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT u.id, CASE WHEN btrim(u.name) = '' THEN u.email ELSE u.name END AS name FROM users u
		WHERE EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = u.id AND m.role <> $2)
		ORDER BY lower(CASE WHEN btrim(u.name) = '' THEN u.email ELSE u.name END), u.id`, tenant, access.Gate)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Teacher, error) {
		var t Teacher
		return t, r.Scan(&t.UserID, &t.Name)
	})
}

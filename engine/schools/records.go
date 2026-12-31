package schools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Comments, attendance and ratings typed in Taskiem (docs/spec/
// school-results.md 7; step R4): the class teacher's comment, days present
// of days open and the school's ratings, for one student or the whole class
// at once. They also come from the class sheet's optional columns (R2),
// which change only the columns a sheet carries.
//
// The class teacher types them for their class, and so may anyone who sets
// results up (school.results.manage). Days open is the class's: set once,
// it is kept on every student's record (a sheet may give it per student).

const (
	MaxComment  = 500
	MaxDaysOpen = 366
)

// RecordCounts is how much of a class's records are filled in.
type RecordCounts struct {
	Students int `json:"students"`
	Days     int `json:"days"`     // with days present
	Comments int `json:"comments"` // with a comment
	Ratings  int `json:"ratings"`  // rated on every trait (0 when the school rates none)
	Done     int `json:"done"`     // all of these
	Traits   int `json:"traits"`   // the ratings the school uses
	Head     int `json:"head"`     // with a head's comment (R5)
	// HeadTyped is how many of them the head typed; the rest came from the
	// school's templates.
	HeadTyped int `json:"head_typed"`
}

// StudentRecord is one student's record on the whole-class page.
type StudentRecord struct {
	StudentID   uuid.UUID      `json:"student_id"`
	Name        string         `json:"name"`
	Admission   string         `json:"admission_number"`
	Average     *float64       `json:"average"`
	Position    int            `json:"position,omitempty"`
	DaysPresent *int           `json:"days_present"`
	Comment     string         `json:"comment"`
	Ratings     map[string]int `json:"ratings"`
	Done        bool           `json:"done"`
	// The head's comment, and the school's template for the student's
	// average (R5).
	HeadComment  string `json:"head_comment"`
	HeadTemplate string `json:"head_template"`
}

// ClassRecords is the whole-class page: every student's record, in the
// class page's order.
type ClassRecords struct {
	Term         ResultTerm      `json:"term"`
	ClassID      uuid.UUID       `json:"class_id"`
	Class        string          `json:"class"`
	ClassTeacher string          `json:"class_teacher"`
	Traits       []string        `json:"traits"` // the ratings, in the set-up's order
	DaysOpen     *int            `json:"days_open"`
	Filled       RecordCounts    `json:"filled"`
	Students     []StudentRecord `json:"students"`
	// MayEdit: the viewer types the class teacher's part; MayHead: the
	// head's comments (R5). State is the class's: neither is typed once it
	// is approved. Templates are the school's head's comment templates.
	MayEdit   bool              `json:"may_edit"`
	MayHead   bool              `json:"may_head"`
	State     string            `json:"state"`
	Templates []CommentTemplate `json:"templates"`
}

// RecordEdit is one student's record as typed: it replaces what it gives.
// Ratings left out are cleared.
type RecordEdit struct {
	StudentID   uuid.UUID      `json:"student_id"`
	DaysPresent *int           `json:"days_present"`
	Comment     string         `json:"comment"`
	Ratings     map[string]int `json:"ratings"`
}

// ClassRecordsEdit is a save from the whole-class page: the class's days
// open (nil: unchanged) and the students changed.
type ClassRecordsEdit struct {
	DaysOpen *int         `json:"days_open"`
	Students []RecordEdit `json:"students"`
}

type storedRecord struct {
	daysPresent, daysOpen *int
	comment               string
	ratings               map[string]int
	head                  string // the head's comment (R5)
	// headFilled: the head's comment came from the school's templates on
	// approving, and is worked out again on approving again.
	headFilled bool
}

// headTyped is the head's comment as it stands before approving: one
// filled in from the templates the last time is not there yet.
func (r storedRecord) headTyped() string {
	if r.headFilled {
		return ""
	}
	return r.head
}

// untypedHeads leaves out, of a class not approved, the head's comments
// the templates filled in before it was sent back.
func untypedHeads(recs map[uuid.UUID]storedRecord) {
	for id, r := range recs {
		r.head = r.headTyped()
		recs[id] = r
	}
}

func loadRecords(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, students []uuid.UUID) (map[uuid.UUID]storedRecord, error) {
	rows, err := tx.Query(ctx, `SELECT student_id, days_present, days_open, teacher_comment, ratings, head_comment, head_from_template FROM school_student_terms
		WHERE tenant_id = $1 AND term_id = $2 AND student_id = ANY($3)`, tenant, term, students)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID]storedRecord{}
	for rows.Next() {
		var id uuid.UUID
		var x storedRecord
		var raw []byte
		if err := rows.Scan(&id, &x.daysPresent, &x.daysOpen, &x.comment, &raw, &x.head, &x.headFilled); err != nil {
			return nil, err
		}
		x.ratings = map[string]int{}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &x.ratings); err != nil {
				return nil, err
			}
		}
		out[id] = x
	}
	return out, rows.Err()
}

// classDaysOpen is the days open most of the class's records give (the
// larger on a tie); nil when none does.
func classDaysOpen(recs map[uuid.UUID]storedRecord) *int {
	n := map[int]int{}
	for _, r := range recs {
		if r.daysOpen != nil {
			n[*r.daysOpen]++
		}
	}
	var best *int
	for d, k := range n {
		if best == nil || k > n[*best] || (k == n[*best] && d > *best) {
			best = ptr(d)
		}
	}
	return best
}

// done is whether a record has everything: days present, a comment and
// every trait rated.
func (r storedRecord) done(traits []string) bool {
	if r.daysPresent == nil || strings.TrimSpace(r.comment) == "" {
		return false
	}
	return rated(r.ratings, traits)
}

func rated(got map[string]int, traits []string) bool {
	for _, t := range traits {
		if got[t] == 0 {
			return false
		}
	}
	return true
}

func countRecords(students []uuid.UUID, recs map[uuid.UUID]storedRecord, traits []string) RecordCounts {
	c := RecordCounts{Students: len(students), Traits: len(traits)}
	for _, id := range students {
		r, ok := recs[id]
		if !ok {
			continue
		}
		if r.daysPresent != nil {
			c.Days++
		}
		if strings.TrimSpace(r.comment) != "" {
			c.Comments++
		}
		if len(traits) > 0 && rated(r.ratings, traits) {
			c.Ratings++
		}
		if r.done(traits) {
			c.Done++
		}
		if strings.TrimSpace(r.head) != "" {
			c.Head++
			if !r.headFilled {
				c.HeadTyped++
			}
		}
	}
	return c
}

// mayEditRecords: those who set results up, and the class teacher.
func (c classTerm) mayEditRecords(v Viewer) bool { return v.Manage || c.who.classTeacher }

func (c classTerm) ids() []uuid.UUID {
	ids := make([]uuid.UUID, len(c.work.students))
	for i, st := range c.work.students {
		ids[i] = st.StudentID
	}
	return ids
}

// ClassRecordsOf is the whole-class page, for those who may type it: the
// class teacher's part, or the head's comments.
func (s *Schools) ClassRecordsOf(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, v Viewer) (ClassRecords, error) {
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return ClassRecords{}, err
	}
	if !c.mayEditRecords(v) && !v.Approve {
		return ClassRecords{}, ErrNotYours
	}
	ids := c.ids()
	recs, err := loadRecords(ctx, tx, tenant, c.term.ID, ids)
	if err != nil {
		return ClassRecords{}, err
	}
	a, err := approvalOf(ctx, tx, tenant, c.term.ID, class, false)
	if err != nil {
		return ClassRecords{}, err
	}
	if !a.settled() {
		untypedHeads(recs)
	}
	in, err := subjectsIn(ctx, tx, tenant, c.term.ID, class)
	if err != nil {
		return ClassRecords{}, err
	}
	now, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return ClassRecords{}, err
	}
	out := ClassRecords{Term: c.term, ClassID: class, Class: c.cs.Class, Traits: c.setup.Ratings, DaysOpen: classDaysOpen(recs),
		Filled: countRecords(ids, recs, c.setup.Ratings), Students: make([]StudentRecord, 0, len(ids))}
	if out.Traits == nil {
		out.Traits = []string{}
	}
	n := 0
	for _, sub := range c.cs.Subjects {
		if _, ok := in[sub.SubjectID]; ok {
			n++
		}
	}
	out.State = stateWith(a, n, len(c.cs.Subjects))
	out.MayEdit, out.MayHead = c.mayEditRecords(v) && !a.settled(), v.Approve && !a.settled()
	out.Templates = now.CommentTemplates
	if out.Templates == nil {
		out.Templates = []CommentTemplate{}
	}
	if c.cs.ClassTeacher != nil {
		out.ClassTeacher = c.cs.ClassTeacher.Name
	}
	for _, st := range c.work.students {
		r := recs[st.StudentID]
		x := StudentRecord{StudentID: st.StudentID, Name: st.Name, Admission: st.Admission, Average: st.Average, Position: st.Position,
			DaysPresent: r.daysPresent, Comment: r.comment, Ratings: map[string]int{}, Done: r.done(c.setup.Ratings),
			HeadComment: r.head, HeadTemplate: now.Template(st.Average)}
		for _, t := range c.setup.Ratings {
			if n := r.ratings[t]; n > 0 {
				x.Ratings[t] = n
			}
		}
		out.Students = append(out.Students, x)
	}
	return out, nil
}

// checkEdit checks one student's record as typed, against the days open
// it will have, and tidies it.
func checkEdit(e *RecordEdit, name string, daysOpen *int, traits []string) error {
	if e.DaysPresent != nil {
		switch {
		case *e.DaysPresent < 0:
			return invalid("%s: days present can't be less than 0", name)
		case daysOpen != nil && *e.DaysPresent > *daysOpen:
			return invalid("%s: days present can't be more than the %d days open", name, *daysOpen)
		case daysOpen == nil && *e.DaysPresent > MaxDaysOpen:
			return invalid("%s: days present can be up to %d", name, MaxDaysOpen)
		}
	}
	e.Comment = strings.TrimSpace(e.Comment)
	if utf8.RuneCountInString(e.Comment) > MaxComment {
		return invalid("%s: the comment can be up to %d characters", name, MaxComment)
	}
	known := map[string]bool{}
	for _, t := range traits {
		known[t] = true
	}
	for t, n := range e.Ratings {
		if !known[t] {
			return invalid("%s: the school doesn't rate %q", name, t)
		}
		if n < 1 || n > 5 {
			return invalid("%s: %s is rated 1 to 5", name, t)
		}
	}
	if e.Ratings == nil {
		e.Ratings = map[string]int{}
	}
	return nil
}

func checkDaysOpen(d *int) error {
	if d != nil && (*d < 1 || *d > MaxDaysOpen) {
		return invalid("days open is 1 to %d", MaxDaysOpen)
	}
	return nil
}

// writeRecord saves a student's days present, days open, comment and
// ratings.
func writeRecord(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, e RecordEdit, daysOpen *int, by string) error {
	ratings, err := json.Marshal(e.Ratings)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO school_student_terms (tenant_id, term_id, student_id, days_present, days_open, teacher_comment, ratings, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (term_id, student_id) DO UPDATE SET days_present = EXCLUDED.days_present, days_open = EXCLUDED.days_open,
			teacher_comment = EXCLUDED.teacher_comment, ratings = EXCLUDED.ratings, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		tenant, term, e.StudentID, e.DaysPresent, daysOpen, e.Comment, ratings, by)
	return err
}

// SavedRecords is what a save changed.
type SavedRecords struct {
	ClassID  uuid.UUID    `json:"class_id"`
	Class    string       `json:"class"`
	Students int          `json:"students"` // records changed
	DaysOpen *int         `json:"days_open"`
	Filled   RecordCounts `json:"filled"`
}

// SaveClassRecords saves the whole-class page: the class's days open, set
// on every student's record, and each student changed.
func (s *Schools) SaveClassRecords(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, edit ClassRecordsEdit, v Viewer, by string) (SavedRecords, error) {
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return SavedRecords{}, err
	}
	if !c.mayEditRecords(v) {
		return SavedRecords{}, ErrNotYours
	}
	if err := locked(ctx, tx, tenant, c.term.ID, class, c.cs.Class); err != nil {
		return SavedRecords{}, err
	}
	out, err := s.saveRecords(ctx, tx, tenant, c, edit, by)
	if err != nil {
		return out, err
	}
	return out, tellPutRight(ctx, tx, tenant, c.term, c.cs, v.UserID, by)
}

func (s *Schools) saveRecords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, edit ClassRecordsEdit, by string) (SavedRecords, error) {
	if err := checkDaysOpen(edit.DaysOpen); err != nil {
		return SavedRecords{}, err
	}
	if len(edit.Students) > 1000 {
		return SavedRecords{}, invalid("up to 1000 students at once")
	}
	ids := c.ids()
	names := map[uuid.UUID]string{}
	for _, st := range c.work.students {
		names[st.StudentID] = st.Name
	}
	recs, err := loadRecords(ctx, tx, tenant, c.term.ID, ids)
	if err != nil {
		return SavedRecords{}, err
	}
	open := classDaysOpen(recs)
	if edit.DaysOpen != nil {
		open = edit.DaysOpen
	}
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
		if err := checkEdit(e, name, open, c.setup.Ratings); err != nil {
			return SavedRecords{}, err
		}
	}
	// A new days open may not leave anyone present more days than it.
	if edit.DaysOpen != nil {
		for _, id := range ids {
			if r, ok := recs[id]; ok && !seen[id] && r.daysPresent != nil && *r.daysPresent > *open {
				return SavedRecords{}, invalid("%s was present %d days, more than %d days open", names[id], *r.daysPresent, *open)
			}
		}
	}
	changed := 0
	for _, e := range edit.Students {
		r := recs[e.StudentID]
		d := r.daysOpen
		if open != nil {
			d = open
		}
		if r.ratings == nil {
			r.ratings = map[string]int{}
		}
		if same(r, e, d) {
			continue
		}
		if err := writeRecord(ctx, tx, tenant, c.term.ID, e, d, by); err != nil {
			return SavedRecords{}, err
		}
		changed++
		recs[e.StudentID] = storedRecord{daysPresent: e.DaysPresent, daysOpen: d, comment: e.Comment, ratings: e.Ratings}
	}
	if edit.DaysOpen != nil {
		// Every student's record takes the class's days open.
		if _, err := tx.Exec(ctx, `INSERT INTO school_student_terms (tenant_id, term_id, student_id, days_open, updated_by)
			SELECT $1, $2, x, $4, $5 FROM unnest($3::uuid[]) x
			ON CONFLICT (term_id, student_id) DO UPDATE SET days_open = EXCLUDED.days_open, updated_by = EXCLUDED.updated_by, updated_at = now()
			WHERE school_student_terms.days_open IS DISTINCT FROM EXCLUDED.days_open`, tenant, c.term.ID, ids, *edit.DaysOpen, by); err != nil {
			return SavedRecords{}, err
		}
		for _, id := range ids {
			r := recs[id]
			r.daysOpen = edit.DaysOpen
			recs[id] = r
		}
	}
	return SavedRecords{ClassID: c.cs.ClassID, Class: c.cs.Class, Students: changed, DaysOpen: open, Filled: countRecords(ids, recs, c.setup.Ratings)}, nil
}

func same(r storedRecord, e RecordEdit, daysOpen *int) bool {
	eq := func(a, b *int) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
	if !eq(r.daysPresent, e.DaysPresent) || !eq(r.daysOpen, daysOpen) || r.comment != e.Comment || len(r.ratings) != len(e.Ratings) {
		return false
	}
	for k, v := range e.Ratings {
		if r.ratings[k] != v {
			return false
		}
	}
	return true
}

// SaveStudentRecord saves one student's record (the student page's
// Change); the student's class this term is looked up. A days open given
// is the student's own.
func (s *Schools) SaveStudentRecord(ctx context.Context, tx pgx.Tx, tenant, termID, student uuid.UUID, e RecordEdit, daysOpen *int, v Viewer, by string) (SavedRecords, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return SavedRecords{}, err
	}
	var class uuid.UUID
	err := tx.QueryRow(ctx, `SELECT class_id FROM school_enrollments WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`, tenant, termID, student).Scan(&class)
	if errors.Is(err, pgx.ErrNoRows) {
		return SavedRecords{}, ErrNotFound
	}
	if err != nil {
		return SavedRecords{}, err
	}
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return SavedRecords{}, err
	}
	if !c.mayEditRecords(v) {
		return SavedRecords{}, ErrNotYours
	}
	if err := locked(ctx, tx, tenant, c.term.ID, class, c.cs.Class); err != nil {
		return SavedRecords{}, err
	}
	if err := checkDaysOpen(daysOpen); err != nil {
		return SavedRecords{}, err
	}
	e.StudentID = student
	recs, err := loadRecords(ctx, tx, tenant, c.term.ID, []uuid.UUID{student})
	if err != nil {
		return SavedRecords{}, err
	}
	if daysOpen == nil {
		daysOpen = recs[student].daysOpen
		if daysOpen == nil {
			all, err := loadRecords(ctx, tx, tenant, c.term.ID, c.ids())
			if err != nil {
				return SavedRecords{}, err
			}
			daysOpen = classDaysOpen(all)
		}
	}
	name := ""
	for _, st := range c.work.students {
		if st.StudentID == student {
			name = st.Name
		}
	}
	if err := checkEdit(&e, name, daysOpen, c.setup.Ratings); err != nil {
		return SavedRecords{}, err
	}
	out := SavedRecords{ClassID: class, Class: c.cs.Class, DaysOpen: daysOpen}
	r := recs[student]
	if r.ratings == nil {
		r.ratings = map[string]int{}
	}
	if !same(r, e, daysOpen) {
		if err := writeRecord(ctx, tx, tenant, c.term.ID, e, daysOpen, by); err != nil {
			return out, err
		}
		out.Students = 1
	}
	all, err := loadRecords(ctx, tx, tenant, c.term.ID, c.ids())
	if err != nil {
		return out, err
	}
	out.Filled = countRecords(c.ids(), all, c.setup.Ratings)
	return out, tellPutRight(ctx, tx, tenant, c.term, c.cs, v.UserID, by)
}

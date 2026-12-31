package schools

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"math/big"
	"sort"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Reading worked-out results (docs/spec/school-results.md 6, 14; step
// R3): a class's students ranked and its subjects summed up, one student's
// term, and at the session's last term the session's figures.
//
// Who sees what before publishing (spec 2, decision 11): those who set
// results up or check them, and the class teacher, see the whole class; a
// subject teacher sees their own subjects' scores only.

// Class page views.
const (
	ViewClass    = "class"    // the whole class
	ViewSubjects = "subjects" // a subject teacher: their subjects only
)

// ClassScores is a class's worked-out term on its page.
type ClassScores struct {
	Assessments []Assessment     `json:"assessments"`
	PassMark    int              `json:"pass_mark"`
	Positions   bool             `json:"positions"`
	Average     *float64         `json:"average"`    // the students' averages' average
	Ranked      int              `json:"ranked"`     // students with an average
	PassedAll   int              `json:"passed_all"` // passed every subject counted
	MissedExam  int              `json:"missed_exam"`
	Students    []StudentResult  `json:"students"`
	Subjects    []SubjectSummary `json:"subjects"`
}

// loadScores reads a term's scores for students, as hundredths, by the
// set-up's assessments (a score for an assessment no longer in it is left
// out). A subject whose exam no sheet or reading has brought in yet has no
// place for it: it is waited for, not missed.
func loadScores(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, setup ResultsSetup, students []uuid.UUID) (termScores, error) {
	at := map[string]int{}
	for i, a := range setup.Assessments {
		at[a.Name] = i
	}
	rows, err := tx.Query(ctx, `SELECT student_id, subject_id, assessment, round(value * 100)::bigint FROM school_scores
		WHERE tenant_id = $1 AND term_id = $2 AND student_id = ANY($3)`, tenant, term, students)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := termScores{}
	exam := len(setup.Assessments) - 1
	type taken struct{ student, subject uuid.UUID }
	examIn := map[taken]bool{}
	for rows.Next() {
		var st, sub uuid.UUID
		var name string
		var v *int64
		if err := rows.Scan(&st, &sub, &name, &v); err != nil {
			return nil, err
		}
		if out[st] == nil {
			out[st] = map[uuid.UUID][]*int64{}
		}
		if out[st][sub] == nil {
			out[st][sub] = make([]*int64, len(setup.Assessments))
		}
		if i, ok := at[name]; ok {
			out[st][sub][i] = v
			examIn[taken{st, sub}] = examIn[taken{st, sub}] || i == exam
		}
	}
	for st, subs := range out {
		for sub := range subs {
			if exam >= 0 && !examIn[taken{st, sub}] {
				subs[sub] = subs[sub][:exam]
			}
		}
	}
	return out, rows.Err()
}

// classTerm is everything a class's worked-out term is made from.
type classTerm struct {
	term     ResultTerm
	cs       ClassSubjects
	setup    ResultsSetup
	students []enrolledStudent
	work     termResult
	who      teaching
	// shown: a viewer who sees the school only, at a published class.
	shown bool
}

// workClass works a class's term out, for a viewer allowed to see it.
func (s *Schools) workClass(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, v Viewer) (classTerm, error) {
	var c classTerm
	if err := need(ctx, tx, tenant); err != nil {
		return c, err
	}
	t, err := resultTerm(ctx, tx, tenant, &termID)
	if err != nil {
		return c, err
	}
	c.term = t
	if c.cs, err = s.subjectsFor(ctx, tx, tenant, class, t); err != nil {
		return c, err
	}
	if c.who, err = teachingOf(ctx, tx, tenant, class, t.SessionID, v.UserID); err != nil {
		return c, err
	}
	if !v.Manage && !v.Approve && !c.who.any() {
		if !v.Read {
			return c, ErrNotYours
		}
		if c.shown, err = published(ctx, tx, tenant, t.ID, class); err != nil {
			return c, err
		}
		if !c.shown {
			return c, ErrNotYours
		}
	}
	if c.setup, err = termSetup(ctx, tx, tenant, t.ID); err != nil {
		return c, err
	}
	if c.students, err = s.enrolled(ctx, tx, tenant, t.ID, class); err != nil {
		return c, err
	}
	c.work, err = workTerm(ctx, tx, tenant, t.ID, c.setup, c.cs.Subjects, c.students)
	return c, err
}

func workTerm(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, setup ResultsSetup, subjects []ClassSubject, students []enrolledStudent) (termResult, error) {
	ids := make([]uuid.UUID, len(students))
	for i, st := range students {
		ids[i] = st.ID
	}
	scores, err := loadScores(ctx, tx, tenant, term, setup, ids)
	if err != nil {
		return termResult{}, err
	}
	return work(setup, subjects, students, scores), nil
}

// whole is whether the viewer sees the whole class.
func (c classTerm) whole(v Viewer) bool {
	return v.Manage || v.Approve || c.who.classTeacher || c.shown
}

// scores is the class's worked-out term as the viewer may see it: all of
// it, or a subject teacher's own subjects.
func (c classTerm) scores(v Viewer) (string, *ClassScores) {
	x := &ClassScores{Assessments: c.setup.Assessments, PassMark: c.setup.PassMark, Positions: c.setup.ShowPositions,
		Ranked: c.work.ranked, Students: c.work.students, Subjects: c.work.subjects}
	if c.whole(v) {
		if c.work.average != nil {
			x.Average = ptr(round1(c.work.average))
		}
		for _, st := range c.work.students {
			if st.Counted > 0 && st.Passed == st.Counted {
				x.PassedAll++
			}
			if len(st.MissedExam) > 0 {
				x.MissedExam++
			}
		}
		return ViewClass, x
	}
	// A subject teacher: their subjects' scores, and no one's average or
	// position in the class.
	mine := c.who.subjects
	x.Ranked = 0
	x.Subjects = []SubjectSummary{}
	for _, sm := range c.work.subjects {
		if mine[sm.SubjectID] {
			x.Subjects = append(x.Subjects, sm)
		}
	}
	x.Students = make([]StudentResult, 0, len(c.work.students))
	for _, st := range c.work.students {
		y := StudentResult{StudentID: st.StudentID, Name: st.Name, Admission: st.Admission, Subjects: []SubjectScore{}, Grades: []GradeCount{}, MissedExam: []string{}}
		for _, sub := range st.Subjects {
			if mine[sub.SubjectID] {
				y.Subjects = append(y.Subjects, sub)
				if sub.MissedExam {
					y.MissedExam = append(y.MissedExam, sub.Name)
				}
			}
		}
		x.Students = append(x.Students, y)
		if len(y.MissedExam) > 0 {
			x.MissedExam++
		}
	}
	return ViewSubjects, x
}

// --- one student ---

// StudentLink is a student to go to next or back to.
type StudentLink struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// Rating is one trait a student was rated on, 1 to 5.
type Rating struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// TermRecord is what a student's term record holds beside their scores.
type TermRecord struct {
	DaysPresent  *int     `json:"days_present"`
	DaysOpen     *int     `json:"days_open"`
	Comment      string   `json:"comment"`
	ClassTeacher string   `json:"class_teacher"`
	Ratings      []Rating `json:"ratings"`
	// HeadComment is the head's; HeadTemplate is the school's template
	// for the student's average, which approving fills in when it is blank
	// (R5).
	HeadComment  string `json:"head_comment"`
	HeadTemplate string `json:"head_template"`
}

// SessionSubject is a subject across the session's terms.
type SessionSubject struct {
	SubjectID  uuid.UUID  `json:"subject_id"`
	Name       string     `json:"name"`
	Totals     []*float64 `json:"totals"`      // by term; null: not taken that term
	MissedExam []bool     `json:"missed_exam"` // by term
	Average    *float64   `json:"average"`     // of the terms counted
	avg        *big.Rat
	counted    []bool // by term: in the session average
}

// SessionResult is a student's session so far, shown at its last term.
type SessionResult struct {
	Terms    []string         `json:"terms"`    // the term names, in order
	Averages []*float64       `json:"averages"` // the student's average each term
	Subjects []SessionSubject `json:"subjects"`
	Average  *float64         `json:"average"` // of the subjects' session averages
	Position int              `json:"position,omitempty"`
	Tied     bool             `json:"tied,omitempty"`
	Of       int              `json:"of"`
	// Waiting are the earlier terms the student has scores in that are not
	// approved yet: they are left out until they are.
	Waiting []string `json:"waiting"`
}

// StudentTerm is one student's page.
type StudentTerm struct {
	Term        ResultTerm     `json:"term"`
	ClassID     uuid.UUID      `json:"class_id"`
	Class       string         `json:"class"`
	Result      StudentResult  `json:"result"`
	Of          int            `json:"of"` // students ranked
	Assessments []Assessment   `json:"assessments"`
	Scale       []Band         `json:"scale"`
	PassMark    int            `json:"pass_mark"`
	Positions   bool           `json:"positions"`
	MissedExam  string         `json:"missed_exam_counts"` // absent or zero
	Record      TermRecord     `json:"record"`
	Prev        *StudentLink   `json:"prev"`
	Next        *StudentLink   `json:"next"`
	Session     *SessionResult `json:"session"`
	// Traits are the school's ratings; MayEdit is whether the viewer may
	// type the record (R4); Done is whether it is all filled in.
	Traits  []string `json:"traits"`
	MayEdit bool     `json:"may_edit"`
	Done    bool     `json:"done"`
	// State is the class's (R5); ScoreSubjects are the subjects whose
	// scores the viewer may change for this student, before approving.
	State         string      `json:"state"`
	ScoreSubjects []uuid.UUID `json:"score_subjects"`
	// Cards are the student's report cards for the term, newest first
	// (R6): each with its code, and whether it is the current one.
	Cards []CardRow `json:"cards"`
	// Family is what the student's family was told of the published term
	// (R7), for those who manage, approve or read the school's records.
	Family *FamilyNotice `json:"family"`
}

// StudentTermOf is one student's term in a class, for those who see the
// whole class.
func (s *Schools) StudentTermOf(ctx context.Context, tx pgx.Tx, tenant, termID, class, student uuid.UUID, v Viewer) (StudentTerm, error) {
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return StudentTerm{}, err
	}
	if !c.whole(v) {
		return StudentTerm{}, ErrNotYours
	}
	i := -1
	for k, st := range c.work.students {
		if st.StudentID == student {
			i = k
		}
	}
	if i < 0 {
		return StudentTerm{}, ErrNotFound
	}
	out := StudentTerm{Term: c.term, ClassID: class, Class: c.cs.Class, Result: c.work.students[i], Of: c.work.ranked,
		Assessments: c.setup.Assessments, Scale: c.setup.Scale, PassMark: c.setup.PassMark, Positions: c.setup.ShowPositions, MissedExam: c.setup.MissedExam}
	if i > 0 {
		p := c.work.students[i-1]
		out.Prev = &StudentLink{p.StudentID, p.Name}
	}
	if i+1 < len(c.work.students) {
		n := c.work.students[i+1]
		out.Next = &StudentLink{n.StudentID, n.Name}
	}
	if c.cs.ClassTeacher != nil {
		out.Record.ClassTeacher = c.cs.ClassTeacher.Name
	}
	recs, err := loadRecords(ctx, tx, tenant, c.term.ID, c.ids())
	if err != nil {
		return out, err
	}
	r := recs[student]
	out.Record.DaysPresent, out.Record.DaysOpen, out.Record.Comment = r.daysPresent, r.daysOpen, r.comment
	if out.Record.DaysOpen == nil {
		// The class's days open, when this student's record has none.
		out.Record.DaysOpen = classDaysOpen(recs)
	}
	out.Record.Ratings = []Rating{}
	for _, t := range c.setup.Ratings {
		if n, ok := r.ratings[t]; ok {
			out.Record.Ratings = append(out.Record.Ratings, Rating{t, n})
		}
	}
	a, err := approvalOf(ctx, tx, tenant, c.term.ID, class, false)
	if err != nil {
		return out, err
	}
	in, err := subjectsIn(ctx, tx, tenant, c.term.ID, class)
	if err != nil {
		return out, err
	}
	n := 0
	for _, sub := range c.cs.Subjects {
		if _, ok := in[sub.SubjectID]; ok {
			n++
		}
	}
	out.State = stateWith(a, n, len(c.cs.Subjects))
	if !a.settled() {
		r.head = r.headTyped()
	}
	out.ScoreSubjects = []uuid.UUID{}
	if !a.settled() {
		for _, sub := range c.cs.Subjects {
			if v.Manage || c.who.subjects[sub.SubjectID] {
				out.ScoreSubjects = append(out.ScoreSubjects, sub.SubjectID)
			}
		}
	}
	now, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return out, err
	}
	out.Record.HeadComment, out.Record.HeadTemplate = r.head, now.Template(out.Result.Average)
	out.Traits, out.MayEdit, out.Done = c.setup.Ratings, c.mayEditRecords(v) && !a.settled(), r.done(c.setup.Ratings)
	if out.Traits == nil {
		out.Traits = []string{}
	}
	if out.Session, err = s.sessionOf(ctx, tx, tenant, c, student); err != nil {
		return out, err
	}
	if out.Cards, err = s.StudentCards(ctx, tx, tenant, c.term.ID, c.cs.ClassID, student); err != nil {
		return out, err
	}
	if out.State == ResultPublished && (v.Manage || v.Approve || v.Read) {
		list, err := s.notices(ctx, tx, tenant, c.term.ID, nil, &student, namesOf(c.students), v.Read)
		if err != nil {
			return out, err
		}
		if len(list) > 0 {
			out.Family = &list[0]
		}
	}
	return out, nil
}

// SessionStudent is one student's line in the class's session (R8).
type SessionStudent struct {
	StudentID uuid.UUID  `json:"student_id"`
	Name      string     `json:"name"`
	Averages  []*float64 `json:"averages"` // by term; null: no average that term
	Average   *float64   `json:"average"`
	Position  int        `json:"position,omitempty"`
	Tied      bool       `json:"tied,omitempty"`
}

// SessionSubjectSummary is a subject's session average across the class:
// the average of its students' session averages in it.
type SessionSubjectSummary struct {
	SubjectID uuid.UUID `json:"subject_id"`
	Average   *float64  `json:"average"`
}

// ClassSession is a class's session at its last term (R8): the students
// ranked by session average, and each subject's.
type ClassSession struct {
	Terms    []string                `json:"terms"`
	Average  *float64                `json:"average"` // the students' session averages' average
	Ranked   int                     `json:"ranked"`
	Students []SessionStudent        `json:"students"` // ranked when positions are shown, else by name
	Subjects []SessionSubjectSummary `json:"subjects"`
	// Waiting are the earlier terms with scores in that are not approved
	// yet for some of the class: those scores count nowhere until they are.
	Waiting []string `json:"waiting"`
}

// classSess is a class's session worked out: each student's, and the
// class's.
type classSess struct {
	terms []ResultTerm
	each  map[uuid.UUID]*SessionResult
	class ClassSession
}

// isLastTerm is whether t is its session's last term (marked so, or
// its third), of two or more, with the session's terms up to it.
func isLastTerm(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, t ResultTerm) ([]ResultTerm, bool, error) {
	if !t.last {
		return nil, false, nil
	}
	// The session's terms up to this one, in order (a term after the last
	// is not of the session's results).
	rows, err := tx.Query(ctx, `SELECT `+resultTermCols+` FROM school_terms t JOIN school_sessions ss ON ss.id = t.session_id
		WHERE t.tenant_id = $1 AND t.session_id = $2 AND (t.starts_on, t.id) <= ($3, $4) ORDER BY t.starts_on, t.id`, tenant, t.SessionID, t.startsOn, t.ID)
	if err != nil {
		return nil, false, err
	}
	terms, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ResultTerm, error) { return scanResultTerm(r) })
	if err != nil {
		return nil, false, err
	}
	return terms, len(terms) >= 2, nil
}

// sessionOfClass works out a class's session at its last term (third
// term), with each student's position among the class; nil at any other
// term. Each earlier term is worked out for the class's students as they
// are now: their scores follow them. A student's earlier term counts only
// once the class they were in that term is approved, so no card shows a
// score nobody has checked; what is left out is said (Waiting).
func (s *Schools) sessionOfClass(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm) (*classSess, error) {
	terms, last, err := isLastTerm(ctx, tx, tenant, c.term)
	if err != nil || !last {
		return nil, err
	}
	works := make([]termResult, len(terms))
	for i, t := range terms {
		if t.ID == c.term.ID {
			works[i] = c.work
			continue
		}
		setup, err := termSetup(ctx, tx, tenant, t.ID)
		if err != nil {
			return nil, err
		}
		if works[i], err = workTerm(ctx, tx, tenant, t.ID, setup, c.cs.Subjects, c.students); err != nil {
			return nil, err
		}
	}
	ids := make([]uuid.UUID, len(c.students))
	for i, st := range c.students {
		ids[i] = st.ID
	}
	settled, err := settledTerms(ctx, tx, tenant, terms, ids)
	if err != nil {
		return nil, err
	}
	waits := map[uuid.UUID][]string{}
	waiting := []string{}
	// Each term's result by student.
	byTerm := make([]map[uuid.UUID]*StudentResult, len(terms))
	for i, w := range works {
		byTerm[i] = map[uuid.UUID]*StudentResult{}
		left := false
		for k := range w.students {
			st := &w.students[k]
			if terms[i].ID != c.term.ID && !settled[studentTerm{terms[i].ID, st.StudentID}] {
				if st.Taken > 0 {
					waits[st.StudentID] = append(waits[st.StudentID], terms[i].Name)
					left = true
				}
				continue
			}
			byTerm[i][st.StudentID] = st
		}
		if left {
			waiting = append(waiting, terms[i].Name)
		}
	}
	names := make([]string, len(terms))
	for i, t := range terms {
		names[i] = t.Name
	}
	out := &classSess{terms: terms, each: map[uuid.UUID]*SessionResult{}, class: ClassSession{Terms: names, Students: []SessionStudent{}, Subjects: []SessionSubjectSummary{}, Waiting: waiting}}
	avgs := map[uuid.UUID]*big.Rat{}
	subSum := map[uuid.UUID]*big.Rat{}
	subN := map[uuid.UUID]int{}
	for _, st := range c.students {
		x := &SessionResult{Terms: names, Subjects: []SessionSubject{}, Averages: make([]*float64, len(terms)), Waiting: waits[st.ID]}
		if x.Waiting == nil {
			x.Waiting = []string{}
		}
		sum, n := big.NewRat(0, 1), 0
		for _, sub := range c.cs.Subjects {
			y := SessionSubject{SubjectID: sub.SubjectID, Name: sub.Name, Totals: make([]*float64, len(terms)), MissedExam: make([]bool, len(terms)), counted: make([]bool, len(terms))}
			tot, k := big.NewRat(0, 1), 0
			for i := range works {
				r := byTerm[i][st.ID]
				if r == nil {
					continue
				}
				for _, sc := range r.Subjects {
					if sc.SubjectID == sub.SubjectID {
						y.Totals[i], y.MissedExam[i] = ptr(sc.Total), sc.MissedExam
						if sc.Counted {
							tot.Add(tot, big.NewRat(sc.total, 100))
							k++
							y.counted[i] = true
						}
					}
				}
			}
			if k == 0 && !anyTotal(y.Totals) {
				continue
			}
			if k > 0 {
				y.avg = tot.Quo(tot, big.NewRat(int64(k), 1))
				y.Average = ptr(round1(y.avg))
				sum.Add(sum, y.avg)
				n++
				if subSum[sub.SubjectID] == nil {
					subSum[sub.SubjectID] = big.NewRat(0, 1)
				}
				subSum[sub.SubjectID].Add(subSum[sub.SubjectID], y.avg)
				subN[sub.SubjectID]++
			}
			x.Subjects = append(x.Subjects, y)
		}
		for i := range works {
			if r := byTerm[i][st.ID]; r != nil {
				x.Averages[i] = r.Average
			}
		}
		if n > 0 {
			avgs[st.ID] = sum.Quo(sum, big.NewRat(int64(n), 1))
			x.Average = ptr(round1(avgs[st.ID]))
		}
		out.each[st.ID] = x
	}
	ids = ids[:0]
	for _, st := range c.students {
		if avgs[st.ID] != nil {
			ids = append(ids, st.ID)
		}
	}
	pos := rank(len(ids), func(a, b int) int { return avgs[ids[a]].Cmp(avgs[ids[b]]) }, c.setup.Ties)
	place := map[uuid.UUID]int{}
	count := map[int]int{}
	for k, id := range ids {
		place[id] = pos[k]
		count[pos[k]]++
	}
	all := big.NewRat(0, 1)
	for _, id := range ids {
		all.Add(all, avgs[id])
		x := out.each[id]
		x.Of = len(ids)
		if c.setup.ShowPositions {
			x.Position, x.Tied = place[id], count[place[id]] > 1
		}
	}
	for _, st := range c.students {
		if x := out.each[st.ID]; x != nil && x.Of == 0 {
			x.Of = len(ids)
		}
	}
	out.class.Ranked = len(ids)
	if len(ids) > 0 {
		out.class.Average = ptr(round1(all.Quo(all, big.NewRat(int64(len(ids)), 1))))
	}
	for _, sub := range c.cs.Subjects {
		if subN[sub.SubjectID] > 0 {
			a := new(big.Rat).Quo(subSum[sub.SubjectID], big.NewRat(int64(subN[sub.SubjectID]), 1))
			out.class.Subjects = append(out.class.Subjects, SessionSubjectSummary{SubjectID: sub.SubjectID, Average: ptr(round1(a))})
		}
	}
	// The students: ranked by session average when positions are shown
	// (those with none last, by name), else in the class's order.
	for _, st := range c.students {
		x := out.each[st.ID]
		out.class.Students = append(out.class.Students, SessionStudent{StudentID: st.ID, Name: st.Name, Averages: x.Averages, Average: x.Average, Position: x.Position, Tied: x.Tied})
	}
	if c.setup.ShowPositions {
		sort.SliceStable(out.class.Students, func(i, j int) bool {
			a, b := out.class.Students[i], out.class.Students[j]
			if (a.Position == 0) != (b.Position == 0) {
				return b.Position == 0
			}
			return a.Position < b.Position
		})
	}
	return out, nil
}

// sessionOf is a student's session at its last term (third term), with
// their position among the class; nil at any other term.
func (s *Schools) sessionOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, student uuid.UUID) (*SessionResult, error) {
	cs, err := s.sessionOfClass(ctx, tx, tenant, c)
	if err != nil || cs == nil {
		return nil, err
	}
	return cs.each[student], nil
}

// studentTerm is a student in a term.
type studentTerm struct{ term, student uuid.UUID }

// settledTerms are the students' terms whose class (the one they were in
// that term) is approved or published.
func settledTerms(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, terms []ResultTerm, students []uuid.UUID) (map[studentTerm]bool, error) {
	ids := make([]uuid.UUID, len(terms))
	for i, t := range terms {
		ids[i] = t.ID
	}
	rows, err := tx.Query(ctx, `SELECT e.term_id, e.student_id FROM school_enrollments e
		JOIN school_class_results r ON r.tenant_id = e.tenant_id AND r.term_id = e.term_id AND r.class_id = e.class_id AND r.state IN ('approved', 'published')
		WHERE e.tenant_id = $1 AND e.term_id = ANY($2) AND e.student_id = ANY($3)`, tenant, ids, students)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[studentTerm]bool{}
	for rows.Next() {
		var x studentTerm
		if err := rows.Scan(&x.term, &x.student); err != nil {
			return nil, err
		}
		out[x] = true
	}
	return out, rows.Err()
}

func anyTotal(xs []*float64) bool {
	for _, x := range xs {
		if x != nil {
			return true
		}
	}
	return false
}

// --- a class's results as a file ---

func showNum(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// Ordinal is 1st, 2nd, 3rd, 11th, 22nd.
func Ordinal(n int) string {
	suf := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suf = "st"
		case 2:
			suf = "nd"
		case 3:
			suf = "rd"
		}
	}
	return strconv.Itoa(n) + suf
}

// ClassResultsCSV is a class's worked-out term as a CSV file: a line per
// student, each subject's total and grade, the average and position.
func (s *Schools) ClassResultsCSV(ctx context.Context, tx pgx.Tx, tenant, termID, class uuid.UUID, v Viewer) (Template, error) {
	c, err := s.workClass(ctx, tx, tenant, termID, class, v)
	if err != nil {
		return Template{}, err
	}
	if !c.whole(v) {
		return Template{}, ErrNotYours
	}
	head := []string{colAdmission, colStudent}
	for _, sub := range c.cs.Subjects {
		head = append(head, sub.Name+" total", sub.Name+" grade")
	}
	head = append(head, "Subjects", "Passed", "Total", "Average")
	if c.setup.ShowPositions {
		head = append(head, "Position")
	}
	// At the session's last term (R8): each subject's session average, each
	// term's average, the session average and position.
	year, err := s.sessionOfClass(ctx, tx, tenant, c)
	if err != nil {
		return Template{}, err
	}
	if year != nil {
		for _, sub := range c.cs.Subjects {
			head = append(head, sub.Name+" session average")
		}
		for _, t := range year.class.Terms {
			head = append(head, t+" average")
		}
		head = append(head, "Session average")
		if c.setup.ShowPositions {
			head = append(head, "Session position")
		}
	}
	var b bytes.Buffer
	b.WriteString("\uFEFF")
	w := csv.NewWriter(&b)
	_ = w.Write(head)
	for _, st := range c.work.students {
		line := []string{st.Admission, st.Name}
		for _, sub := range c.cs.Subjects {
			tot, grade := "", ""
			for _, x := range st.Subjects {
				if x.SubjectID == sub.SubjectID {
					tot, grade = showNum(x.Total), x.Grade
					if x.MissedExam {
						grade = "ABS"
						if x.Counted {
							grade = x.Grade + " (ABS)"
						}
					}
				}
			}
			line = append(line, tot, grade)
		}
		avg := ""
		if st.Average != nil {
			avg = strconv.FormatFloat(*st.Average, 'f', 1, 64)
		}
		line = append(line, strconv.Itoa(st.Counted), strconv.Itoa(st.Passed), showNum(st.Total), avg)
		if c.setup.ShowPositions {
			p := ""
			if st.Position > 0 {
				p = Ordinal(st.Position)
			}
			line = append(line, p)
		}
		if year != nil {
			line = append(line, yearCells(year.each[st.StudentID], c, c.setup.ShowPositions)...)
		}
		_ = w.Write(line)
	}
	w.Flush()
	name := fmt.Sprintf("%s-results.csv", fileSlug(c.cs.Class+" "+c.term.Label()))
	return Template{Name: name, ContentType: "text/csv; charset=utf-8", Body: b.Bytes()}, w.Error()
}

// yearCells are a student's session cells in the results file.
func yearCells(y *SessionResult, c classTerm, positions bool) []string {
	one := func(v *float64) string {
		if v == nil {
			return ""
		}
		return strconv.FormatFloat(*v, 'f', 1, 64)
	}
	var out []string
	for _, sub := range c.cs.Subjects {
		v := ""
		for _, x := range y.Subjects {
			if x.SubjectID == sub.SubjectID {
				v = one(x.Average)
			}
		}
		out = append(out, v)
	}
	for _, a := range y.Averages {
		out = append(out, one(a))
	}
	out = append(out, one(y.Average))
	if positions {
		p := ""
		if y.Position > 0 {
			p = Ordinal(y.Position)
		}
		out = append(out, p)
	}
	return out
}

// termClassOf is a class's results in one term.
type termClassOf struct{ term, class uuid.UUID }

// laterCards are the published classes of the session's last term whose
// cards carry the session figures of students who were in class in term,
// an earlier term of the session: theirs and no other's are made again
// when that class's results change (a correction, or publishing it late).
func laterCards(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID) ([]termClassOf, error) {
	rows, err := tx.Query(ctx, `SELECT l.id, r.class_id FROM school_terms e
		JOIN school_terms l ON l.session_id = e.session_id AND l.id <> e.id AND (l.starts_on, l.id) > (e.starts_on, e.id)
		JOIN school_class_results r ON r.tenant_id = l.tenant_id AND r.term_id = l.id AND r.state = 'published'
		WHERE e.tenant_id = $1 AND e.id = $2 AND EXISTS (SELECT 1 FROM school_enrollments was JOIN school_enrollments now ON now.student_id = was.student_id
			WHERE was.tenant_id = $1 AND was.term_id = e.id AND was.class_id = $3 AND now.tenant_id = $1 AND now.term_id = l.id AND now.class_id = r.class_id)
		ORDER BY l.starts_on, r.class_id`, tenant, term, class)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (termClassOf, error) {
		var x termClassOf
		return x, r.Scan(&x.term, &x.class)
	})
	if err != nil {
		return nil, err
	}
	out := []termClassOf{}
	for _, x := range list {
		t, err := resultTerm(ctx, tx, tenant, &x.term)
		if err != nil {
			return nil, err
		}
		if t.last {
			out = append(out, x)
		}
	}
	return out, nil
}

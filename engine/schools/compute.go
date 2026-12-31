package schools

import (
	"math/big"
	"sort"

	"github.com/google/uuid"
)

// What Taskiem works out from a term's raw scores and the set-up it was
// scored with (docs/spec/school-results.md 6): each subject's total, grade
// and pass; each student's average and position; each subject's summary.
// Nothing here is stored: results are worked out when read, as clearance
// is. Scores are kept in hundredths and averages as exact fractions, and
// rounded only for showing, so the same scores always give the same
// results.
//
// The exam is the set-up's last assessment. A blank exam is a missed exam:
// by the school's setting the subject is left out of the average and
// ranked nowhere (absent), or counted with the exam as zero. A blank
// continuous assessment counts as zero. An exam not brought in yet is not
// missed: the subject waits, with no grade and out of the average.

// termScores are a term's scores: student, subject, then one per
// assessment of the set-up (nil: blank), without the exam while it is not
// in yet. A subject a student has no scores for is missing.
type termScores map[uuid.UUID]map[uuid.UUID][]*int64

// SubjectScore is one student's result in one subject.
type SubjectScore struct {
	SubjectID uuid.UUID  `json:"subject_id"`
	Name      string     `json:"name"`
	Scores    []*float64 `json:"scores"` // by assessment; null is blank (ABS on the exam)
	Total     float64    `json:"total"`
	Grade     string     `json:"grade"`
	Word      string     `json:"word"`
	Passed    bool       `json:"passed"`
	// MissedExam: the exam is blank. Counted is false when the school
	// leaves a missed exam out of the average.
	MissedExam bool `json:"missed_exam"`
	Counted    bool `json:"counted"`
	// ExamWaiting: the exam's scores have not come in yet.
	ExamWaiting bool `json:"exam_waiting"`
	Position    int  `json:"position,omitempty"` // in the subject, among those counted
	total       int64
}

// GradeCount is how many of a grade a student has.
type GradeCount struct {
	Grade string `json:"grade"`
	N     int    `json:"n"`
}

// StudentResult is one student's term: their subjects, average and
// position.
type StudentResult struct {
	StudentID  uuid.UUID      `json:"student_id"`
	Name       string         `json:"name"`
	Admission  string         `json:"admission_number"`
	Subjects   []SubjectScore `json:"subjects"`
	Taken      int            `json:"taken"`   // subjects with scores
	Counted    int            `json:"counted"` // of them, in the average
	Passed     int            `json:"passed"`  // of those counted
	Total      float64        `json:"total"`   // of the counted subjects' totals
	Average    *float64       `json:"average"` // one decimal place; null with nothing counted
	Position   int            `json:"position,omitempty"`
	Tied       bool           `json:"tied,omitempty"`
	Grades     []GradeCount   `json:"grades"`
	MissedExam []string       `json:"missed_exam"` // subjects whose exam is blank
	avg        *big.Rat
}

// SubjectSummary is one subject across the class.
type SubjectSummary struct {
	SubjectID uuid.UUID `json:"subject_id"`
	Name      string    `json:"name"`
	Students  int       `json:"students"` // counted
	Average   *float64  `json:"average"`
	Highest   *float64  `json:"highest"`
	Lowest    *float64  `json:"lowest"`
	Passed    int       `json:"passed"`
}

// termResult is a class's worked-out term.
type termResult struct {
	students []StudentResult // ranked when positions are shown, else by name
	subjects []SubjectSummary
	average  *big.Rat
	ranked   int // students with an average
}

func hundredths(h int64) float64 { return float64(h) / 100 }

// round1 shows an exact fraction to one decimal place, halves up.
func round1(r *big.Rat) float64 {
	x := new(big.Rat).Mul(r, big.NewRat(10, 1))
	x.Add(x, big.NewRat(1, 2))
	n := new(big.Int).Quo(x.Num(), x.Denom())
	f, _ := new(big.Rat).SetFrac(n, big.NewInt(10)).Float64()
	return f
}

func ptr[T any](v T) *T { return &v }

// rank gives positions by value, highest first; ties share a position and
// the next is skipped or not by the set-up. less-is-tied is by Cmp == 0.
func rank(n int, cmp func(i, j int) int, ties string) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return cmp(order[a], order[b]) > 0 })
	pos := make([]int, n)
	p, distinct := 0, 0
	for k, i := range order {
		if k == 0 || cmp(order[k-1], i) != 0 {
			distinct++
			p = k + 1
			if ties == TiesDense {
				p = distinct
			}
		}
		pos[i] = p
	}
	return pos
}

// work works a class's term out: its students (in the order given) and
// its subjects (those the class takes), from the scores.
func work(setup ResultsSetup, subjects []ClassSubject, students []enrolledStudent, scores termScores) termResult {
	exam := len(setup.Assessments) - 1
	out := termResult{students: make([]StudentResult, 0, len(students))}
	for _, st := range students {
		r := StudentResult{StudentID: st.ID, Name: st.Name, Admission: st.Admission, Subjects: []SubjectScore{}, Grades: []GradeCount{}, MissedExam: []string{}}
		sum := big.NewRat(0, 1)
		grades := map[string]int{}
		for _, sub := range subjects {
			raw, ok := scores[st.ID][sub.SubjectID]
			if !ok {
				continue
			}
			x := SubjectScore{SubjectID: sub.SubjectID, Name: sub.Name, Scores: make([]*float64, len(setup.Assessments))}
			for i, v := range raw {
				if i < len(x.Scores) && v != nil {
					x.Scores[i] = ptr(hundredths(*v))
					x.total += *v
				}
			}
			x.Total = hundredths(x.total)
			x.ExamWaiting = exam >= 0 && exam >= len(raw)
			x.MissedExam = exam >= 0 && !x.ExamWaiting && raw[exam] == nil
			x.Counted = !x.ExamWaiting && (!x.MissedExam || setup.MissedExam == MissedExamCountZero)
			if whole := int((x.total + 50) / 100); !x.ExamWaiting {
				b := setup.Grade(whole)
				x.Grade, x.Word, x.Passed = b.Grade, b.Word, whole >= setup.PassMark
			}
			r.Taken++
			if x.MissedExam {
				r.MissedExam = append(r.MissedExam, sub.Name)
			}
			if x.Counted {
				r.Counted++
				sum.Add(sum, big.NewRat(x.total, 100))
				grades[x.Grade]++
				if x.Passed {
					r.Passed++
				}
			}
			r.Subjects = append(r.Subjects, x)
		}
		r.Total, _ = sum.Float64()
		if r.Counted > 0 {
			r.avg = new(big.Rat).Quo(sum, big.NewRat(int64(r.Counted), 1))
			r.Average = ptr(round1(r.avg))
		}
		for _, b := range setup.Scale {
			if n := grades[b.Grade]; n > 0 {
				r.Grades = append(r.Grades, GradeCount{b.Grade, n})
			}
		}
		out.students = append(out.students, r)
	}

	// Positions in the class, by average, among those with one.
	var withAvg []int
	for i, r := range out.students {
		if r.avg != nil {
			withAvg = append(withAvg, i)
		}
	}
	out.ranked = len(withAvg)
	pos := rank(len(withAvg), func(a, b int) int { return out.students[withAvg[a]].avg.Cmp(out.students[withAvg[b]].avg) }, setup.Ties)
	seen := map[int]int{}
	for k, i := range withAvg {
		out.students[i].Position = pos[k]
		seen[pos[k]]++
	}
	classSum := big.NewRat(0, 1)
	for _, i := range withAvg {
		out.students[i].Tied = seen[out.students[i].Position] > 1
		classSum.Add(classSum, out.students[i].avg)
	}
	if len(withAvg) > 0 {
		out.average = classSum.Quo(classSum, big.NewRat(int64(len(withAvg)), 1))
	}

	// Each subject: its summary and each student's position in it.
	for _, sub := range subjects {
		type at struct{ s, k int }
		var in []at
		for si, r := range out.students {
			for k, x := range r.Subjects {
				if x.SubjectID == sub.SubjectID && x.Counted {
					in = append(in, at{si, k})
				}
			}
		}
		sm := SubjectSummary{SubjectID: sub.SubjectID, Name: sub.Name, Students: len(in)}
		if len(in) > 0 {
			var total, hi, lo int64
			lo = -1
			for _, a := range in {
				x := out.students[a.s].Subjects[a.k]
				total += x.total
				hi = max(hi, x.total)
				if lo < 0 || x.total < lo {
					lo = x.total
				}
				if x.Passed {
					sm.Passed++
				}
			}
			sm.Average = ptr(round1(big.NewRat(total, int64(100*len(in)))))
			sm.Highest, sm.Lowest = ptr(hundredths(hi)), ptr(hundredths(lo))
			p := rank(len(in), func(a, b int) int {
				x, y := out.students[in[a].s].Subjects[in[a].k].total, out.students[in[b].s].Subjects[in[b].k].total
				switch {
				case x > y:
					return 1
				case x < y:
					return -1
				}
				return 0
			}, setup.Ties)
			for j, a := range in {
				out.students[a.s].Subjects[a.k].Position = p[j]
			}
		}
		out.subjects = append(out.subjects, sm)
	}

	if setup.ShowPositions {
		sort.SliceStable(out.students, func(i, j int) bool {
			a, b := out.students[i], out.students[j]
			if (a.Position == 0) != (b.Position == 0) {
				return a.Position != 0
			}
			return a.Position < b.Position
		})
	} else {
		for i := range out.students {
			out.students[i].Position, out.students[i].Tied = 0, false
			for k := range out.students[i].Subjects {
				out.students[i].Subjects[k].Position = 0
			}
		}
	}
	return out
}

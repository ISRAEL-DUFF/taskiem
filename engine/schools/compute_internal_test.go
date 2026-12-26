package schools

import (
	"testing"

	"github.com/google/uuid"
)

// The worked-out results (docs/spec/school-results.md 6): totals, grades,
// averages to one decimal place, positions with ties either way, a missed
// exam either way, and each subject's summary.
func TestWork(t *testing.T) {
	maths, eng := uuid.New(), uuid.New()
	subjects := []ClassSubject{{SubjectID: maths, Name: "Mathematics"}, {SubjectID: eng, Name: "English"}}
	ada, bayo, chi, dayo := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	students := []enrolledStudent{{ada, "A/1", "Ada"}, {bayo, "A/2", "Bayo"}, {chi, "A/3", "Chi"}, {dayo, "A/4", "Dayo"}}
	h := func(vs ...float64) []*int64 {
		out := make([]*int64, len(vs))
		for i, v := range vs {
			if v >= 0 {
				out[i] = ptr(int64(v*100 + 0.5))
			}
		}
		return out
	}
	scores := termScores{
		ada:  {maths: h(8, 9, 10, 51), eng: h(9, 8, 9, 60)},       // 78, 86: 82.0
		bayo: {maths: h(10, 10, 10, 60), eng: h(9, 9, 9, 47)},     // 90, 74: 82.0, tied with Ada
		chi:  {maths: h(5, 4, -1, 30), eng: h(7, 6, 8, -1)},       // 39 (CA3 blank: 0), English exam missed
		dayo: {maths: h(6.5, 7, 7, 49), eng: h(8, 7.25, 7, 41.5)}, // 69.5 (grades A), 63.75
	}
	setup := DefaultResultsSetup()
	r := work(setup, subjects, students, scores)
	got := map[string]StudentResult{}
	for _, s := range r.students {
		got[s.Name] = s
	}
	if a := got["Ada"]; *a.Average != 82 || a.Position != 1 || !a.Tied || a.Passed != 2 || len(a.Grades) != 1 || a.Grades[0] != (GradeCount{"A", 2}) {
		t.Fatalf("Ada: %+v", a)
	}
	if b := got["Bayo"]; b.Position != 1 || !b.Tied {
		t.Fatalf("Bayo: %+v", b)
	}
	d := got["Dayo"]
	if d.Position != 3 || *d.Average != 66.6 || d.Subjects[0].Total != 69.5 || d.Subjects[0].Grade != "A" || d.Subjects[1].Total != 63.75 {
		t.Fatalf("Dayo (1st, 1st, 3rd; 69.5 grades as 70; 66.625 shows 66.6): %+v", d)
	}
	c := got["Chi"]
	if c.Counted != 1 || c.Taken != 2 || *c.Average != 39 || c.Passed != 0 || c.Position != 4 || len(c.MissedExam) != 1 || c.MissedExam[0] != "English" ||
		c.Subjects[1].Counted || c.Subjects[1].Position != 0 || c.Subjects[0].Grade != "F" || c.Subjects[0].Scores[2] != nil {
		t.Fatalf("Chi: missed exam left out: %+v", c)
	}
	if r.students[0].Name != "Ada" || r.students[3].Name != "Chi" {
		t.Fatalf("ranked order: %v", r.students)
	}
	m := r.subjects[0]
	if m.Students != 4 || *m.Average != 69.1 || *m.Highest != 90 || *m.Lowest != 39 || m.Passed != 3 {
		t.Fatalf("Mathematics summary: %+v (avg 276.5/4 = 69.125)", m)
	}
	if e := r.subjects[1]; e.Students != 3 || got["Ada"].Subjects[1].Position != 1 || got["Bayo"].Subjects[1].Position != 2 {
		t.Fatalf("English: %+v", e)
	}
	if round1(r.average) != 67.4 { // (82 + 82 + 39 + 66.625) / 4 = 67.40625
		t.Fatalf("class average %v", round1(r.average))
	}

	// Dense ties, and a missed exam counted as zero.
	setup.Ties, setup.MissedExam = TiesDense, MissedExamCountZero
	r = work(setup, subjects, students, scores)
	for _, s := range r.students {
		got[s.Name] = s
	}
	if got["Dayo"].Position != 2 || got["Chi"].Counted != 2 || *got["Chi"].Average != 30 || got["Chi"].Subjects[1].Total != 21 || !got["Chi"].Subjects[1].MissedExam {
		t.Fatalf("dense and zero: Dayo %+v, Chi %+v", got["Dayo"], got["Chi"])
	}

	// Positions not shown: by name, no positions anywhere.
	setup.ShowPositions = false
	r = work(setup, subjects, students, scores)
	if r.students[0].Name != "Ada" || r.students[1].Name != "Bayo" || r.students[0].Position != 0 || r.students[0].Subjects[0].Position != 0 {
		t.Fatalf("no positions: %+v", r.students)
	}
	if Ordinal(1) != "1st" || Ordinal(2) != "2nd" || Ordinal(3) != "3rd" || Ordinal(11) != "11th" || Ordinal(22) != "22nd" || Ordinal(113) != "113th" {
		t.Fatal("ordinals")
	}
}

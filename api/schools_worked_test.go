package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/schools"
)

// Results, step R3 (docs/spec/school-results.md 6): a class's results
// worked out from its scores (averages, positions with ties, a missed exam
// left out, each subject's summary); a subject teacher sees their own
// subject's scores only; one student's term; the class as a CSV file; and
// at the session's last term, the session's figures.
func TestSchoolResultsWorked(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Hillside", "proprietor@hillside.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	tunde := addMember(t, w, owner, "tunde", "viewer")
	tid := userID(t, tunde).String()
	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})["id"].(string)
	terms := []string{}
	for _, x := range [][3]string{{"First term", "2026-09-14", "2026-12-11"}, {"Second term", "2027-01-11", "2027-04-09"}, {"Third term", "2027-04-26", "2027-07-23"}} {
		terms = append(terms, owner.must(201, "POST", "/v1/schools/sessions/"+sess+"/terms",
			map[string]any{"name": x[0], "starts_on": x[1], "ends_on": x[2], "fees_due_on": x[1]})["id"].(string))
	}
	students := "Name,Admission number,Class,Guardian name,Phone\n" +
		"Ada Obi,HS/001,JSS 1 A,Ijeoma Obi,08061112222\n" +
		"Bayo Ade,HS/002,JSS 1 A,Kemi Ade,08061113333\n" +
		"Chi Eze,HS/003,JSS 1 A,Ngozi Eze,08031234567\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	sub := func(name string) string {
		return owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": name})["id"].(string)
	}
	maths, eng := sub("Mathematics"), sub("English Language")
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"subjects": []any{
		map[string]any{"subject_id": maths, "teacher_user_id": tid}, map[string]any{"subject_id": eng}}})
	save := func(term, body string) {
		t.Helper()
		path := "/v1/schools/results/terms/" + term + "/classes/" + j1 + "/sheets"
		p := owner.must(200, "POST", path, map[string]any{"file_name": "jss1a.csv", "file": []byte(body)})
		owner.must(200, "POST", path, map[string]any{"file_name": "jss1a.csv", "file": []byte(body), "confirm": p["hash"]})
	}
	head := "Admission no.,Name,Mathematics CA1,Mathematics CA2,Mathematics CA3,Mathematics Exam,English Language CA1,English Language CA2,English Language CA3,English Language Exam,Days present,Teacher's comment\n"

	// First term: Ada and Bayo tie on 82.0; Chi misses the English exam.
	owner.must(200, "POST", "/v1/schools/terms/"+terms[0]+"/start", nil)
	save(terms[0], head+
		"HS/001,Ada,8,9,10,51,9,8,9,60,58,A hardworking student\n"+
		"HS/002,Bayo,10,10,10,60,9,9,9,47,60,\n"+
		"HS/003,Chi,5,4,,30,7,6,8,,50,\n")
	base := "/v1/schools/results/terms/" + terms[0] + "/classes/" + j1
	c := owner.must(200, "GET", base, nil)
	res := c["results"].(map[string]any)
	sts := res["students"].([]any)
	st := func(i int) map[string]any { return sts[i].(map[string]any) }
	if c["view"] != "class" || res["average"] != 67.7 || res["ranked"] != float64(3) || res["passed_all"] != float64(2) || res["missed_exam"] != float64(1) ||
		st(0)["name"] != "Ada Obi" || st(0)["position"] != float64(1) || st(0)["tied"] != true || st(0)["average"] != float64(82) ||
		st(1)["position"] != float64(1) || st(2)["name"] != "Chi Eze" || st(2)["position"] != float64(3) || st(2)["counted"] != float64(1) || fmt.Sprint(st(2)["missed_exam"]) != "[English Language]" {
		t.Fatalf("class results: %v", res)
	}
	if m := res["subjects"].([]any)[0].(map[string]any); m["name"] != "Mathematics" || m["highest"] != float64(90) || m["lowest"] != float64(39) || m["passed"] != float64(2) || m["average"] != float64(69) {
		t.Fatalf("Mathematics summary: %v", m)
	}

	// Tunde teaches Mathematics: its scores only, no one's average.
	tc := tunde.must(200, "GET", base, nil)
	tr := tc["results"].(map[string]any)
	if tc["view"] != "subjects" || tr["average"] != nil || len(tr["subjects"].([]any)) != 1 || strings.Contains(fmt.Sprint(tr["students"]), "English") ||
		tr["students"].([]any)[0].(map[string]any)["average"] != nil {
		t.Fatalf("a subject teacher's view: %v", tr)
	}
	ada := st(0)["student_id"].(string)
	tunde.must(403, "GET", base+"/students/"+ada, nil)
	tunde.must(403, "GET", base+"?format=csv", nil)

	// One student.
	one := owner.must(200, "GET", base+"/students/"+ada, nil)
	r := one["result"].(map[string]any)
	rec := one["record"].(map[string]any)
	if one["of"] != float64(3) || r["position"] != float64(1) || one["prev"] != nil || one["next"].(map[string]any)["name"] != "Bayo Ade" || one["session"] != nil ||
		rec["days_present"] != float64(58) || rec["comment"] != "A hardworking student" ||
		fmt.Sprint(r["subjects"].([]any)[0].(map[string]any)["scores"]) != "[8 9 10 51]" || r["subjects"].([]any)[1].(map[string]any)["position"] != float64(1) {
		t.Fatalf("one student: %v", one)
	}
	owner.must(404, "GET", base+"/students/"+j1, nil)

	// The class as a file.
	code, hdr, body := owner.getRaw(t, base+"?format=csv")
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(string(body), "\uFEFF")), "\n")
	if code != 200 || !strings.Contains(hdr.Get("Content-Disposition"), "jss-1-a-first-term-2026-2027-results.csv") || len(lines) != 4 ||
		lines[0] != "Admission no.,Name,Mathematics total,Mathematics grade,English Language total,English Language grade,Subjects,Passed,Total,Average,Position" ||
		lines[1] != "HS/001,Ada Obi,78,A,86,A,2,2,164,82.0,1st" || lines[3] != "HS/003,Chi Eze,39,F,21,ABS,1,0,39,39.0,3rd" {
		t.Fatalf("csv: %d %v\n%s", code, hdr, body)
	}

	// Second and third terms: at the third, the session.
	for i, rows := range []string{
		"HS/001,Ada,7,8,9,50,8,8,8,50,,\nHS/002,Bayo,9,9,9,55,9,9,9,55,,\nHS/003,Chi,6,6,6,40,6,6,6,40,,\n",
		"HS/001,Ada,9,9,9,60,9,9,9,,,\nHS/002,Bayo,8,8,8,50,8,8,8,50,,\nHS/003,Chi,7,7,7,45,7,7,7,45,,\n",
	} {
		owner.must(200, "POST", "/v1/schools/terms/"+terms[i+1]+"/start", nil)
		save(terms[i+1], head+rows)
	}
	third := "/v1/schools/results/terms/" + terms[2] + "/classes/" + j1
	// The first two terms' scores count in the session only once approved:
	// until then the class says which are waiting.
	if s := owner.must(200, "GET", third, nil)["session"].(map[string]any); fmt.Sprint(s["waiting"]) != "[First term Second term]" ||
		fmt.Sprint(s["students"].([]any)[0].(map[string]any)["averages"]) != "[<nil> <nil> 87]" {
		t.Fatalf("a session of terms not approved: %v", s)
	}
	if s := owner.must(200, "GET", third+"/students/"+ada, nil)["session"].(map[string]any); fmt.Sprint(s["waiting"]) != "[First term Second term]" || s["average"] != float64(87) {
		t.Fatalf("a student's session of terms not approved: %v", s)
	}
	owner.must(200, "POST", base+"/approve", nil)
	owner.must(200, "POST", strings.Replace(third, terms[2], terms[1], 1)+"/approve", nil)
	s3 := owner.must(200, "GET", third+"/students/"+ada, nil)["session"].(map[string]any)
	ss := s3["subjects"].([]any)
	eng3 := ss[1].(map[string]any)
	// Ada: Maths 78, 74, 87 = 79.666…; English 86, 74, then the exam missed (27, left out) = 80.0.
	if fmt.Sprint(s3["terms"]) != "[First term Second term Third term]" || ss[0].(map[string]any)["average"] != 79.7 ||
		fmt.Sprint(eng3["totals"]) != "[86 74 27]" || fmt.Sprint(eng3["missed_exam"]) != "[false false true]" || eng3["average"] != float64(80) ||
		s3["average"] != 79.8 || s3["position"] != float64(1) || s3["of"] != float64(3) || fmt.Sprint(s3["averages"]) != "[82 74 87]" || len(s3["waiting"].([]any)) != 0 {
		t.Fatalf("the session: %v", s3)
	}

	// Step R8: the class's session at its last term, ranked; none before.
	if owner.must(200, "GET", base, nil)["session"] != nil {
		t.Fatal("a first term has a session")
	}
	cs := owner.must(200, "GET", third, nil)["session"].(map[string]any)
	top := cs["students"].([]any)[0].(map[string]any)
	if fmt.Sprint(cs["terms"]) != "[First term Second term Third term]" || cs["ranked"] != float64(3) || len(cs["students"].([]any)) != 3 ||
		top["name"] != "Ada Obi" || top["average"] != 79.8 || top["position"] != float64(1) || fmt.Sprint(top["averages"]) != "[82 74 87]" ||
		len(cs["subjects"].([]any)) != 2 || cs["average"] == nil {
		t.Fatalf("the class's session: %v", cs)
	}
	// The results file at the third term adds the session's columns.
	_, _, body = owner.getRaw(t, third+"?format=csv")
	lines = strings.Split(strings.TrimSpace(strings.TrimPrefix(string(body), "\uFEFF")), "\n")
	if !strings.HasSuffix(lines[0], ",Mathematics session average,English Language session average,First term average,Second term average,Third term average,Session average,Session position") ||
		!strings.HasSuffix(lines[1], ",79.7,80.0,82.0,74.0,87.0,79.8,1st") {
		t.Fatalf("csv at the third term:\n%s", body)
	}

	// Published at the third term, each card carries the session; its
	// check shows the session average.
	setup := owner.must(200, "GET", "/v1/schools/results/setup", nil)["setup"].(map[string]any)
	same := map[string]any{}
	for _, k := range []string{"assessments", "scale", "pass_mark", "ratings", "show_positions", "ties", "missed_exam", "withhold"} {
		same[k] = setup[k]
	}
	owner.must(200, "PUT", "/v1/schools/results/setup", same)
	headTeacher := addMember(t, w, owner, "adeyemi", "head_teacher")
	headTeacher.must(200, "POST", base+"/publish", nil)
	headTeacher.must(200, "POST", third+"/approve", nil)
	headTeacher.must(200, "POST", third+"/publish", nil)
	var raw []byte
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT card FROM school_report_cards WHERE term_id = $1 AND student_id = $2 AND replaced_at IS NULL`, terms[2], ada).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var card schools.CardData
	if err := json.Unmarshal(raw, &card); err != nil {
		t.Fatal(err)
	}
	if y := card.Year; y == nil || *y.Average != 79.8 || y.Position != 1 || y.Of != 3 || fmt.Sprint(y.Terms) != "[First term Second term Third term]" ||
		*card.Subjects[1].SessionAverage != 80 || fmt.Sprint(card.Subjects[1].Left) != "[false false true]" || *card.Subjects[1].Terms[0] != 86 {
		t.Fatalf("the third term's card: %+v %+v", card.Year, card.Subjects)
	}
	code, _, pdf := owner.getRaw(t, third+"/students/"+ada+"/report-card")
	if code != 200 || !strings.HasPrefix(string(pdf), "%PDF-") {
		t.Fatalf("the card: %d", code)
	}
	// A school of two terms a session marks its second as the last: its
	// results then show the session, and the third's do not.
	tpath := "/v1/schools/terms/" + terms[1]
	second := map[string]any{"name": "Second term", "ends_session": true}
	for _, x := range owner.must(200, "GET", "/v1/schools/sessions", nil)["sessions"].([]any)[0].(map[string]any)["terms"].([]any) {
		if x := x.(map[string]any); x["id"] == terms[1] {
			second["starts_on"], second["ends_on"], second["fees_due_on"] = x["starts_on"], x["ends_on"], x["fees_due_on"]
		} else if x["id"] == terms[2] && x["last_of_session"] != true {
			t.Fatalf("the third term is not the last by default: %v", x)
		}
	}
	if got := owner.must(200, "PUT", tpath, second); got["last_of_session"] != true || got["ends_session"] != true {
		t.Fatalf("the second term marked last: %v", got)
	}
	second2 := "/v1/schools/results/terms/" + terms[1] + "/classes/" + j1
	if cs := owner.must(200, "GET", second2, nil)["session"].(map[string]any); fmt.Sprint(cs["terms"]) != "[First term Second term]" {
		t.Fatalf("the second term's session: %v", cs)
	}
	if owner.must(200, "GET", third, nil)["session"] != nil {
		t.Fatal("a term after the session's last has a session")
	}
	second["name"] = "2nd term"
	if st, body := owner.do("PUT", tpath, second); st != 409 || !strings.Contains(fmt.Sprint(body), "past and read-only") {
		t.Fatalf("a past term renamed: %d %v", st, body)
	}
	second["name"], second["ends_session"] = "Second term", false
	owner.must(200, "PUT", tpath, second)
	if owner.must(200, "GET", third, nil)["session"] == nil {
		t.Fatal("the third term is not the last again")
	}

	// A correction to the first term changes the session: Ada's third
	// term card is made again, with the new session average.
	corr := "/v1/schools/results/terms/" + terms[0] + "/corrections"
	ask := map[string]any{"kind": "score", "student_id": ada, "subject_id": maths, "scores": []any{10, 10, 10, 60}, "reason": "Exam added up wrongly"}
	ask["confirm"] = owner.must(200, "POST", corr, ask)["hash"]
	k := owner.must(200, "POST", corr, ask)["correction"].(map[string]any)
	headTeacher.must(200, "POST", "/v1/schools/results/corrections/"+k["id"].(string), map[string]any{"decision": "approve"})
	var reason string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT card, reason FROM school_report_cards WHERE term_id = $1 AND student_id = $2 AND replaced_at IS NULL`, terms[2], ada).Scan(&raw, &reason); err != nil {
		t.Fatal(err)
	}
	var again schools.CardData
	if err := json.Unmarshal(raw, &again); err != nil {
		t.Fatal(err)
	}
	if reason != "correction" || again.Year == nil || *again.Year.Average == *card.Year.Average || *again.Year.Averages[0] != 88 {
		t.Fatalf("the third term's card after the first term's correction: %s %+v", reason, again.Year)
	}

	// A student's card comes only from the class it was made in.
	j2 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 2", "arm": "A", "order": 8})["id"].(string)
	if code, _, _ := owner.getRaw(t, strings.Replace(third, j1, j2, 1)+"/students/"+ada+"/report-card"); code == 200 {
		t.Fatal("a student's card is given out under another class")
	}

	// Erasing the student empties what their cards hold outside the
	// vault: the public check's view and the family copy.
	ctx := context.Background()
	var tenant uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT tenant_id FROM school_report_cards WHERE student_id = $1 LIMIT 1`, ada).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	subjects, err := w.env.Vault.SubjectsFor(ctx, tenant, "student", ada)
	if err != nil {
		t.Fatal(err)
	}
	forget := func() int {
		var n int
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			n, err = schools.ForgetCards(ctx, tx, subjects)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := forget(); n != 4 {
		t.Fatalf("forgot %d cards, want two a term, each corrected", n)
	}
	var left, others int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE student_id = $1 AND (length(check_view) > 0 OR family_pdf IS NOT NULL)),
		count(*) FILTER (WHERE student_id <> $1 AND length(check_view) > 0) FROM school_report_cards WHERE tenant_id = $2`, ada, tenant).Scan(&left, &others); err != nil {
		t.Fatal(err)
	}
	if left != 0 || others == 0 || forget() != 0 {
		t.Fatalf("after erasure: %d of the student's cards still checkable, %d others", left, others)
	}
}

// A last-term card shows only approved scores of the earlier terms, and an
// earlier term approved and published late, or corrected, makes again only
// the cards of the class it belongs to.
func TestSchoolResultsSessionApproved(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Hillside", "proprietor@hillside.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	owner.must(200, "PUT", "/v1/schools/results/setup", map[string]any{
		"assessments": []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 60}},
		"scale":       []any{map[string]any{"from": 50, "to": 100, "grade": "P", "word": "Pass"}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": "Fail"}},
		"pass_mark":   50, "ratings": []any{}, "show_positions": true, "ties": "skip", "missed_exam": "absent", "withhold": false,
	})
	head := addMember(t, w, owner, "adeyemi", "head_teacher")
	maths := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "Mathematics"})["id"].(string)
	classes := []string{}
	for i, arm := range []string{"A", "B"} {
		id := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": arm, "order": 7 + i})["id"].(string)
		classes = append(classes, id)
	}
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})["id"].(string)
	terms := []string{}
	for _, x := range [][3]string{{"First term", "2026-09-14", "2026-12-11"}, {"Third term", "2027-04-26", "2027-07-23"}} {
		terms = append(terms, owner.must(201, "POST", "/v1/schools/sessions/"+sess+"/terms",
			map[string]any{"name": x[0], "starts_on": x[1], "ends_on": x[2], "fees_due_on": x[1], "ends_session": x[0] == "Third term"})["id"].(string))
	}
	students := "Name,Admission number,Class,Guardian name,Phone\n" +
		"Ada Obi,HS/001,JSS 1 A,Ijeoma Obi,08061112222\nBayo Ade,HS/002,JSS 1 A,Kemi Ade,08061113333\nChi Eze,HS/003,JSS 1 B,Ngozi Eze,08031234567\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	at := func(term, class int) string {
		return "/v1/schools/results/terms/" + terms[term] + "/classes/" + classes[class]
	}
	for i := range terms {
		for j, rows := range []string{"HS/001,Ada,30,40\nHS/002,Bayo,20,40\n", "HS/003,Chi,30,30\n"} {
			if i == 0 {
				owner.must(200, "PUT", "/v1/schools/results/classes/"+classes[j]+"/subjects", map[string]any{"subjects": []any{map[string]any{"subject_id": maths}}})
			}
			if j == 0 {
				owner.must(200, "POST", "/v1/schools/terms/"+terms[i]+"/start", nil)
			}
			req := map[string]any{"file_name": "a.csv", "file": []byte("Admission no.,Name,Mathematics CA,Mathematics Exam\n" + rows), "subject_id": maths}
			req["confirm"] = owner.must(200, "POST", at(i, j)+"/sheets", req)["hash"]
			owner.must(200, "POST", at(i, j)+"/sheets", req)
		}
	}
	// Both classes' third term goes out while no first term is approved.
	for j := range classes {
		head.must(200, "POST", at(1, j)+"/approve", nil)
		head.must(200, "POST", at(1, j)+"/publish", nil)
	}
	type kept struct {
		cards int
		first *float64
	}
	third := func(class int) kept {
		t.Helper()
		var out kept
		rows, err := w.env.DB.Admin.Query(context.Background(), `SELECT card, replaced_at IS NULL FROM school_report_cards WHERE term_id = $1 AND class_id = $2`, terms[1], classes[class])
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var raw []byte
			var now bool
			if err := rows.Scan(&raw, &now); err != nil {
				t.Fatal(err)
			}
			var d schools.CardData
			if err := json.Unmarshal(raw, &d); err != nil {
				t.Fatal(err)
			}
			out.cards++
			if now && d.Year == nil {
				t.Fatalf("a last term's card with no session: %+v", d)
			}
			if now {
				out.first = d.Year.Averages[0]
			}
		}
		return out
	}
	if a, b := third(0), third(1); a.cards != 2 || a.first != nil || b.cards != 1 || b.first != nil {
		t.Fatalf("cards with a term nobody approved: %+v %+v", a, b)
	}
	// Class A's first term, approved and published late: its third term's
	// cards are made again with it, and class B's are left alone.
	head.must(200, "POST", at(0, 0)+"/approve", nil)
	head.must(200, "POST", at(0, 0)+"/publish", nil)
	if a, b := third(0), third(1); a.cards != 4 || a.first == nil || b.cards != 1 || b.first != nil {
		t.Fatalf("cards after class A's first term: %+v %+v", a, b)
	}
	// So does a correction to it: Ada's alone.
	ada := owner.must(200, "GET", at(0, 0)+"/records", nil)["students"].([]any)[0].(map[string]any)["student_id"].(string)
	corr := "/v1/schools/results/terms/" + terms[0] + "/corrections"
	ask := map[string]any{"kind": "score", "student_id": ada, "subject_id": maths, "scores": []any{32, 40}, "reason": "Added up wrongly"}
	ask["confirm"] = owner.must(200, "POST", corr, ask)["hash"]
	k := owner.must(200, "POST", corr, ask)["correction"].(map[string]any)["id"].(string)
	if e := head.must(200, "POST", "/v1/schools/results/corrections/"+k, map[string]any{"decision": "approve"})["effect"].(map[string]any); e["cards"] != float64(2) {
		t.Fatalf("a first term's correction: %v", e)
	}
	if a, b := third(0), third(1); a.cards != 5 || b.cards != 1 {
		t.Fatalf("cards after the correction: %+v %+v", a, b)
	}
}

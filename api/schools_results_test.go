package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// Results, step R1 (docs/spec/school-results.md 4, 11): the set-up starts
// from the defaults and is checked plainly (assessments add up to 100, the
// scale covers 0 to 100 with no gap or overlap); its first save adds the
// results roles; subjects are the school's, unique by name, removed only
// when no class takes them; a class's subjects and teachers are set for a
// session, teachers being members; the head and anyone who sees the school
// read them, and only results.manage changes them.
func TestSchoolResultsSetUp(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Greenfield", "proprietor@greenfield.test")
	owner.must(409, "GET", "/v1/schools/results/setup", nil) // the area is off
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	viewer := addMember(t, w, owner, "vic", "viewer")
	operator := addMember(t, w, owner, "ola", "operator")
	teacher := addMember(t, w, owner, "tunde", "viewer")

	// The defaults, until the school saves its own.
	got := viewer.must(200, "GET", "/v1/schools/results/setup", nil)
	setup := got["setup"].(map[string]any)
	if setup["saved"] != false || setup["pass_mark"] != float64(40) || len(setup["assessments"].([]any)) != 4 || setup["ties"] != "skip" || setup["missed_exam"] != "absent" {
		t.Fatalf("the defaults: %v", setup)
	}

	// Checked plainly.
	in := func(edit func(map[string]any)) map[string]any {
		x := map[string]any{
			"assessments":    []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 60}},
			"scale":          []any{map[string]any{"from": 50, "to": 100, "grade": "P", "word": "Pass"}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": "Fail"}},
			"pass_mark":      50,
			"ratings":        []any{"Punctuality", " Neatness "},
			"show_positions": false,
			"ties":           "dense",
			"missed_exam":    "zero",
			"withhold":       false,
		}
		if edit != nil {
			edit(x)
		}
		return x
	}
	for _, c := range []struct {
		edit func(map[string]any)
		say  string
	}{
		{func(x map[string]any) {
			x["assessments"] = []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 50}}
		}, "add up to 90"},
		{func(x map[string]any) {
			x["assessments"] = []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "ca", "max": 60}}
		}, "two assessments are called"},
		{func(x map[string]any) {
			x["scale"] = []any{map[string]any{"from": 60, "to": 100, "grade": "P", "word": ""}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": ""}}
		}, "totals 50 to 59 have no grade"},
		{func(x map[string]any) {
			x["scale"] = []any{map[string]any{"from": 40, "to": 100, "grade": "P", "word": ""}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": ""}}
		}, "overlaps"},
		{func(x map[string]any) { x["ties"] = "random" }, "ties are shown"},
	} {
		if st, e := owner.do("PUT", "/v1/schools/results/setup", in(c.edit)); st != 400 || !strings.Contains(fmt.Sprint(e["error"]), c.say) {
			t.Errorf("%q: %d %v", c.say, st, e)
		}
	}

	// Saved: the results roles added once.
	viewer.must(403, "PUT", "/v1/schools/results/setup", in(nil))
	saved := operator.must(200, "PUT", "/v1/schools/results/setup", in(nil))
	if fmt.Sprint(saved["roles_added"]) != "[exam_officer head_teacher teacher]" {
		t.Fatalf("roles: %v", saved)
	}
	s := saved["setup"].(map[string]any)
	if s["saved"] != true || s["ties"] != "dense" || fmt.Sprint(s["ratings"]) != "[Punctuality Neatness]" || s["withhold"] != false {
		t.Fatalf("saved: %v", s)
	}
	if again := owner.must(200, "PUT", "/v1/schools/results/setup", in(nil)); len(again["roles_added"].([]any)) != 0 {
		t.Fatalf("roles added twice: %v", again)
	}
	if n := schoolAudits(t, w, "Greenfield", "school.results.setup"); n != 2 {
		t.Errorf("audited %d times", n)
	}

	// Subjects.
	maths := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": " Mathematics ", "short_name": "Maths"})
	eng := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "English Language", "short_name": "Eng"})
	owner.must(409, "POST", "/v1/schools/results/subjects", map[string]any{"name": "mathematics"})
	owner.must(400, "POST", "/v1/schools/results/subjects", map[string]any{"name": ""})
	viewer.must(403, "POST", "/v1/schools/results/subjects", map[string]any{"name": "French"})
	if l := viewer.must(200, "GET", "/v1/schools/results/subjects", nil)["subjects"].([]any); len(l) != 2 || l[0].(map[string]any)["name"] != "English Language" {
		t.Fatalf("subjects: %v", l)
	}
	owner.must(200, "PUT", "/v1/schools/results/subjects/"+eng["id"].(string), map[string]any{"name": "English", "short_name": "Eng"})

	// A class's subjects and teachers, for the current session.
	jss1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})
	path := "/v1/schools/results/classes/" + jss1["id"].(string) + "/subjects"
	owner.must(409, "GET", path, nil) // no session yet
	owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	if cs := owner.must(200, "GET", path, nil); cs["session"] != "2026/2027" || len(cs["subjects"].([]any)) != 0 || cs["class_teacher"] != nil {
		t.Fatalf("an empty class: %v", cs)
	}
	tid := userID(t, teacher).String()
	viewer.must(403, "GET", "/v1/schools/results/staff", nil)
	if staff := fmt.Sprint(operator.must(200, "GET", "/v1/schools/results/staff", nil)["staff"]); !strings.Contains(staff, tid) {
		t.Fatalf("staff: %v", staff)
	}
	set := map[string]any{"class_teacher_user_id": tid, "subjects": []any{
		map[string]any{"subject_id": maths["id"], "teacher_user_id": tid},
		map[string]any{"subject_id": eng["id"]},
	}}
	viewer.must(403, "PUT", path, set)
	cs := operator.must(200, "PUT", path, set)
	subs := cs["subjects"].([]any)
	if len(subs) != 2 || subs[0].(map[string]any)["name"] != "Mathematics" || subs[0].(map[string]any)["teacher"].(map[string]any)["user_id"] != tid ||
		subs[1].(map[string]any)["teacher"] != nil || cs["class_teacher"].(map[string]any)["user_id"] != tid {
		t.Fatalf("set: %v", cs)
	}
	// A teacher must be a member of the business.
	if st, e := owner.do("PUT", path, map[string]any{"subjects": []any{map[string]any{"subject_id": maths["id"], "teacher_user_id": "01a237e3-5865-777e-a3fa-8b8573743501"}}}); st != 400 || !strings.Contains(fmt.Sprint(e["error"]), "member") {
		t.Fatalf("a stranger as teacher: %d %v", st, e)
	}
	// A subject a class takes is not removed; one taken off it is.
	owner.must(409, "DELETE", "/v1/schools/results/subjects/"+eng["id"].(string), nil)
	cs = owner.must(200, "PUT", path, map[string]any{"subjects": []any{map[string]any{"subject_id": maths["id"]}}})
	if len(cs["subjects"].([]any)) != 1 || cs["class_teacher"] != nil {
		t.Fatalf("taken off: %v", cs)
	}
	owner.must(204, "DELETE", "/v1/schools/results/subjects/"+eng["id"].(string), nil)
	if n := schoolAudits(t, w, "Greenfield", "school.class.subjects"); n != 2 {
		t.Errorf("class subjects audited %d times", n)
	}
}

// What holds a class's results together: a class approved or published keeps
// its subjects (8.1), though its teachers may change; a term keeps the
// set-up of its first scores, and takes the school's new one only when
// asked, while no class is approved (4); a person named a teacher is told
// once for one save (9); a new session starts from the last one's subjects
// and teachers, whose results keep theirs.
func TestSchoolResultsSetUpKept(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Kept", "proprietor@kept.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	setup := func(pass int, assessments ...any) map[string]any {
		return map[string]any{"assessments": assessments, "scale": []any{map[string]any{"from": 50, "to": 100, "grade": "P", "word": "Pass"}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": "Fail"}},
			"pass_mark": pass, "ratings": []any{}, "show_positions": true, "ties": "skip", "missed_exam": "absent", "withhold": false}
	}
	ca, exam := map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 60}
	if x := owner.must(200, "PUT", "/v1/schools/results/setup", setup(50, ca, exam)); x["this_term"] != nil {
		t.Fatalf("no term yet: %v", x["this_term"])
	}
	head := addMember(t, w, owner, "adeyemi", "head_teacher")
	kemi := addMember(t, w, owner, "kemi", "viewer")
	kid := userID(t, kemi).String()
	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	j2 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 2", "arm": "A", "order": 8})["id"].(string)
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})["id"].(string)
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2026-12-11", "fees_due_on": "2026-09-14"})["id"].(string)
	students := "Name,Admission number,Class,Guardian name,Phone\nAda Obi,HS/001,JSS 1 A,Ijeoma Obi,08061112222\nBayo Ade,HS/002,JSS 2 A,Kemi Ade,08061113333\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+term+"/start", nil)
	sub := func(name string) string {
		return owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": name})["id"].(string)
	}
	maths, eng, art := sub("Mathematics"), sub("English Language"), sub("Fine Art")
	say := func(c *client, status int, method, path string, body any, want string) {
		t.Helper()
		if got := c.must(status, method, path, body); !strings.Contains(fmt.Sprint(got["error"]), want) {
			t.Fatalf("%s %s: %v, want %q", method, path, got["error"], want)
		}
	}
	told := func() string {
		t.Helper()
		rows, err := w.env.DB.Admin.Query(context.Background(), `SELECT title || ' | ' || body FROM notifications WHERE kind = 'school_teaching' AND user_id = $1 ORDER BY created_at, id`, kid)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := ""
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out += s + "\n"
		}
		return out
	}

	// Named for the class and two subjects in one save: told once; saved
	// again as it is: not again.
	path := "/v1/schools/results/classes/" + j1 + "/subjects"
	kemis := func(ids ...string) map[string]any {
		subs := []any{}
		for _, id := range ids {
			subs = append(subs, map[string]any{"subject_id": id, "teacher_user_id": kid})
		}
		return map[string]any{"class_teacher_user_id": kid, "subjects": subs}
	}
	owner.must(200, "PUT", path, kemis(maths, eng))
	owner.must(200, "PUT", path, kemis(maths, eng))
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j2+"/subjects", map[string]any{"subjects": []any{map[string]any{"subject_id": maths}}})
	first := "You are JSS 1 A's class teacher, and teach Mathematics and English Language there | For the 2026/2027 session. Bring in your scores under Results. A class teacher fills in the comments, days present and ratings there.\n"
	if got := told(); got != first {
		t.Fatalf("a teacher told: %q", got)
	}

	// The first scores keep the set-up for the term.
	base := "/v1/schools/results/terms/" + term + "/classes/"
	sheet := func(class, body string) {
		t.Helper()
		req := map[string]any{"file_name": "class.csv", "file": []byte(body)}
		req["confirm"] = owner.must(200, "POST", base+class+"/sheets", req)["hash"]
		owner.must(200, "POST", base+class+"/sheets", req)
	}
	sheet(j1, "Admission no.,Name,Mathematics CA,Mathematics Exam,English Language CA,English Language Exam\nHS/001,Ada,20,25,30,40\n")
	now := setup(40, map[string]any{"name": "Test", "max": 30}, map[string]any{"name": "Exam", "max": 70})
	x := owner.must(200, "PUT", "/v1/schools/results/setup", now)["this_term"].(map[string]any)
	if x["may_use"] != true || x["term"] != "First term 2026/2027" ||
		fmt.Sprint(x["differs"]) != "[map[keeps:true now:Test 30, Exam 70 term:CA 40, Exam 60 what:Assessments] map[keeps:false now:40 term:50 what:Pass mark]]" {
		t.Fatalf("the term's own set-up: %v", x)
	}
	passed := func() any {
		t.Helper()
		r := owner.must(200, "GET", base+j1, nil)["results"].(map[string]any)
		return r["students"].([]any)[0].(map[string]any)["passed"]
	}
	if got := passed(); got != float64(1) {
		t.Fatalf("subjects passed at 50: %v", got)
	}
	kemi.must(403, "POST", "/v1/schools/results/setup/this-term", nil)
	x = owner.must(200, "POST", "/v1/schools/results/setup/this-term", nil)["this_term"].(map[string]any)
	if fmt.Sprint(x["differs"]) != "[map[keeps:true now:Test 30, Exam 70 term:CA 40, Exam 60 what:Assessments]]" || x["may_use"] != false || passed() != float64(2) {
		t.Fatalf("the new set-up for this term: %v, passed %v", x, passed())
	}

	// Approved: which subjects it takes can't change, for anyone; its
	// teachers can. Nor may the term's set-up.
	head.must(200, "POST", base+j1+"/approve", nil)
	say(owner, 409, "PUT", path, kemis(maths), "JSS 1 A's First term results are approved: send them back first")
	say(owner, 409, "PUT", path, kemis(maths, eng, art), "send them back first")
	owner.must(200, "PUT", path, map[string]any{"subjects": []any{map[string]any{"subject_id": eng}, map[string]any{"subject_id": maths, "teacher_user_id": kid}}})
	owner.must(200, "PUT", "/v1/schools/results/setup", setup(45, ca, exam))
	say(owner, 409, "POST", "/v1/schools/results/setup/this-term", nil, "results are approved or published already this term (JSS 1 A)")
	head.must(200, "POST", base+j1+"/publish", nil)
	say(owner, 409, "PUT", path, kemis(maths), "published with English Language in them")
	owner.must(200, "PUT", path, kemis(maths, eng, art)) // no scores in it, so nothing of theirs changes
	c := owner.must(200, "GET", base+j1, nil)
	if c["state"] != "published" || len(c["subjects"].([]any)) != 2 || passed() != float64(2) {
		t.Fatalf("published, then a subject added: %v %v", c["state"], c["subjects"])
	}

	// A new session: every class starts from the last one's, once.
	if l := owner.must(200, "GET", "/v1/schools/results/subjects", nil); l["last_session"] != nil {
		t.Fatalf("nothing to start from: %v", l["last_session"])
	}
	next := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2027/2028"})["id"].(string)
	t2 := owner.must(201, "POST", "/v1/schools/sessions/"+next+"/terms",
		map[string]any{"name": "First term", "starts_on": "2027-09-13", "ends_on": "2027-12-10", "fees_due_on": "2027-09-13"})["id"].(string)
	owner.must(200, "POST", "/v1/schools/terms/"+t2+"/start", nil)
	if l := owner.must(200, "GET", "/v1/schools/results/subjects", nil); fmt.Sprint(l["last_session"]) != "map[classes:2 from:2026/2027 session:2027/2028]" {
		t.Fatalf("the last session's subjects offered: %v", l["last_session"])
	}
	kemi.must(403, "POST", "/v1/schools/results/subjects/from-last-session", nil)
	before := strings.Count(told(), "\n")
	owner.must(200, "POST", "/v1/schools/results/subjects/from-last-session", nil)
	cs := owner.must(200, "GET", path, nil)
	if s := cs["subjects"].([]any); cs["session"] != "2027/2028" || len(s) != 3 || s[0].(map[string]any)["teacher"].(map[string]any)["user_id"] != kid || cs["class_teacher"].(map[string]any)["user_id"] != kid {
		t.Fatalf("started from the last session: %v", cs)
	}
	if n := strings.Count(told(), "\n"); n != before+1 {
		t.Fatalf("told %d times for one press", n-before)
	}
	say(owner, 409, "POST", "/v1/schools/results/subjects/from-last-session", nil, "every class has its subjects")

	// Taken off a class, its teacher is told once; saved again as it is, not
	// again.
	bare := map[string]any{"subjects": []any{map[string]any{"subject_id": maths}, map[string]any{"subject_id": eng, "teacher_user_id": kid}, map[string]any{"subject_id": art}}}
	before = strings.Count(told(), "\n")
	owner.must(200, "PUT", path, bare)
	owner.must(200, "PUT", path, bare)
	if got := told(); strings.Count(got, "\n") != before+1 || !strings.HasSuffix(got, "You are no longer JSS 1 A's class teacher | You no longer teach Mathematics and Fine Art in JSS 1 A. For the 2027/2028 session. Scores you brought in stay as they are.\n") {
		t.Fatalf("a teacher taken off: %q", got)
	}

	// Taken off this session, a subject may go; the last session's results
	// keep it.
	owner.must(200, "PUT", path, kemis(eng))
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j2+"/subjects", map[string]any{"subjects": []any{}})
	owner.must(204, "DELETE", "/v1/schools/results/subjects/"+maths, nil)
	if c := owner.must(200, "GET", base+j1, nil); len(c["subjects"].([]any)) != 2 || passed() != float64(2) {
		t.Fatalf("last session's results without a subject: %v", c["subjects"])
	}
}

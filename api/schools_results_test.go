package api_test

import (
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

package api_test

import (
	"fmt"
	"strings"
	"testing"
)

// Results, step R4 (docs/spec/school-results.md 7): comments, attendance
// and ratings typed in Taskiem, for the whole class at once and one student
// at a time; by the class teacher and those who set results up, not a
// subject teacher; checked plainly, nothing saved when anything is wrong;
// and a later sheet changing only the columns it carries.
func TestSchoolResultsRecords(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Hillside", "proprietor@hillside.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	owner.must(200, "PUT", "/v1/schools/results/setup", map[string]any{
		"assessments":    []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 60}},
		"scale":          []any{map[string]any{"from": 50, "to": 100, "grade": "P", "word": "Pass"}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": "Fail"}},
		"pass_mark":      50,
		"ratings":        []any{"Punctuality", "Neatness"},
		"show_positions": true,
		"ties":           "skip",
		"missed_exam":    "absent",
		"withhold":       false,
	})
	bello := addMember(t, w, owner, "bello", "viewer") // the class teacher
	kemi := addMember(t, w, owner, "kemi", "viewer")   // teaches Mathematics
	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})["id"].(string)
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2026-12-11", "fees_due_on": "2026-09-14"})["id"].(string)
	students := "Name,Admission number,Class,Guardian name,Phone\n" +
		"Ada Obi,HS/001,JSS 1 A,Ijeoma Obi,08061112222\n" +
		"Bayo Ade,HS/002,JSS 1 A,Kemi Ade,08061113333\n" +
		"Chi Eze,HS/003,JSS 1 A,Ngozi Eze,08031234567\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	maths := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "Mathematics"})["id"].(string)
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"class_teacher_user_id": userID(t, bello).String(),
		"subjects": []any{map[string]any{"subject_id": maths, "teacher_user_id": userID(t, kemi).String()}}})
	owner.must(200, "POST", "/v1/schools/terms/"+term+"/start", nil)
	base := "/v1/schools/results/terms/" + term + "/classes/" + j1
	sheet := func(body string) {
		t.Helper()
		p := owner.must(200, "POST", base+"/sheets", map[string]any{"file_name": "jss1a.csv", "file": []byte(body)})
		owner.must(200, "POST", base+"/sheets", map[string]any{"file_name": "jss1a.csv", "file": []byte(body), "confirm": p["hash"]})
	}
	// The sheet brings Ada's punctuality only.
	sheet("Admission no.,Name,Mathematics CA (40),Mathematics Exam (60),Punctuality (1 to 5)\n" +
		"HS/001,Ada,30,50,4\nHS/002,Bayo,20,40,\nHS/003,Chi,10,20,\n")

	// The class page: how much is in, and who may type it.
	c := owner.must(200, "GET", base, nil)
	if c["may_edit_records"] != true || fmt.Sprint(c["records"]) != "map[comments:0 days:0 done:0 head:0 head_typed:0 ratings:0 students:3 traits:2]" {
		t.Fatalf("the class page's records: %v %v", c["may_edit_records"], c["records"])
	}
	if b := bello.must(200, "GET", base, nil); b["view"] != "class" || b["may_edit_records"] != true {
		t.Fatalf("the class teacher's class page: %v", b["may_edit_records"])
	}
	if k := kemi.must(200, "GET", base, nil); k["records"] != nil || k["may_edit_records"] != false {
		t.Fatalf("a subject teacher's class page: %v", k["records"])
	}
	kemi.must(403, "GET", base+"/records", nil)
	kemi.must(403, "PUT", base+"/records", map[string]any{"days_open": 62})

	// The whole class, by the class teacher, in the class page's order.
	rs := bello.must(200, "GET", base+"/records", nil)
	list := rs["students"].([]any)
	row := func(i int) map[string]any { return list[i].(map[string]any) }
	ada, bayo, chi := row(0)["student_id"].(string), row(1)["student_id"].(string), row(2)["student_id"].(string)
	if rs["class"] != "JSS 1 A" || fmt.Sprint(rs["traits"]) != "[Punctuality Neatness]" || rs["days_open"] != nil || len(list) != 3 ||
		row(0)["name"] != "Ada Obi" || row(0)["position"] != float64(1) || fmt.Sprint(row(0)["ratings"]) != "map[Punctuality:4]" || row(0)["done"] != false {
		t.Fatalf("the class's records: %v", rs)
	}

	// Checked plainly, and nothing saved when anything is wrong.
	for _, x := range []struct {
		body map[string]any
		say  string
	}{
		{map[string]any{"days_open": 62, "students": []any{map[string]any{"student_id": ada, "days_present": 61}, map[string]any{"student_id": bayo, "days_present": 63}}}, "Bayo Ade: days present can't be more than the 62 days open"},
		{map[string]any{"days_open": 0}, "days open is 1 to 366"},
		{map[string]any{"students": []any{map[string]any{"student_id": ada, "ratings": map[string]any{"Sports": 3}}}}, `the school doesn't rate "Sports"`},
		{map[string]any{"students": []any{map[string]any{"student_id": ada, "ratings": map[string]any{"Neatness": 6}}}}, "Neatness is rated 1 to 5"},
		{map[string]any{"students": []any{map[string]any{"student_id": ada, "comment": strings.Repeat("a", 501)}}}, "the comment can be up to 500 characters"},
		{map[string]any{"students": []any{map[string]any{"student_id": j1}}}, "isn't in JSS 1 A this term"},
		{map[string]any{"students": []any{map[string]any{"student_id": ada}, map[string]any{"student_id": ada}}}, "Ada Obi is given twice"},
	} {
		got := bello.must(400, "PUT", base+"/records", x.body)
		if !strings.Contains(fmt.Sprint(got["error"]), x.say) {
			t.Fatalf("%v: %v, want %q", x.body, got["error"], x.say)
		}
	}
	if again := owner.must(200, "GET", base+"/records", nil); again["days_open"] != nil || again["students"].([]any)[0].(map[string]any)["days_present"] != nil {
		t.Fatalf("saved after a refusal: %v", again)
	}

	saved := bello.must(200, "PUT", base+"/records", map[string]any{"days_open": 62, "students": []any{
		map[string]any{"student_id": ada, "days_present": 61, "comment": "  A brilliant term. ", "ratings": map[string]any{"Punctuality": 5, "Neatness": 4}},
		map[string]any{"student_id": bayo, "days_present": 47},
	}})
	if saved["students"] != float64(2) || saved["days_open"] != float64(62) || fmt.Sprint(saved["filled"]) != "map[comments:1 days:2 done:1 head:0 head_typed:0 ratings:1 students:3 traits:2]" {
		t.Fatalf("the class saved: %v", saved)
	}
	// Saving the same again changes nothing.
	if same := bello.must(200, "PUT", base+"/records", map[string]any{"students": []any{
		map[string]any{"student_id": bayo, "days_present": 47}}}); same["students"] != float64(0) {
		t.Fatalf("an unchanged save: %v", same)
	}
	// Days open may not drop below anyone's days present.
	if got := owner.must(400, "PUT", base+"/records", map[string]any{"days_open": 50}); !strings.Contains(fmt.Sprint(got["error"]), "Ada Obi was present 61 days, more than 50 days open") {
		t.Fatalf("days open below days present: %v", got["error"])
	}

	// One student, from their page.
	one := "/v1/schools/results/terms/" + term + "/students/" + chi
	kemi.must(403, "PUT", one, map[string]any{"comment": "Good"})
	if got := owner.must(400, "PUT", one, map[string]any{"days_present": 63}); !strings.Contains(fmt.Sprint(got["error"]), "Chi Eze: days present can't be more than the 62 days open") {
		t.Fatalf("one student over days open: %v", got["error"])
	}
	owner.must(404, "PUT", "/v1/schools/results/terms/"+term+"/students/"+j1, map[string]any{"comment": "Good"})
	if x := owner.must(200, "PUT", one, map[string]any{"days_present": 55, "comment": "Can do better.", "ratings": map[string]any{"Neatness": 3}}); x["students"] != float64(1) || x["days_open"] != float64(62) {
		t.Fatalf("one student saved: %v", x)
	}
	p := owner.must(200, "GET", base+"/students/"+chi, nil)
	rec := p["record"].(map[string]any)
	if rec["days_present"] != float64(55) || rec["days_open"] != float64(62) || rec["comment"] != "Can do better." || rec["class_teacher"] == "" ||
		fmt.Sprint(rec["ratings"]) != "[map[name:Neatness value:3]]" || p["may_edit"] != true || p["done"] != false || fmt.Sprint(p["traits"]) != "[Punctuality Neatness]" {
		t.Fatalf("the student's record: %v", p)
	}
	if a := bello.must(200, "GET", base+"/students/"+ada, nil); a["done"] != true || a["record"].(map[string]any)["comment"] != "A brilliant term." {
		t.Fatalf("Ada's record: %v", a["record"])
	}

	// A later sheet with scores only keeps what was typed; one with the
	// comment column changes the comments only.
	sheet("Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nHS/001,Ada,31,50\nHS/002,Bayo,20,40\nHS/003,Chi,10,20\n")
	sheet("Admission no.,Name,Mathematics CA (40),Mathematics Exam (60),Teacher's comment\nHS/001,Ada,31,50,Well done\nHS/002,Bayo,20,40,\nHS/003,Chi,10,20,\n")
	after := owner.must(200, "GET", base+"/records", nil)
	a0 := after["students"].([]any)[0].(map[string]any)
	if a0["name"] != "Ada Obi" || a0["comment"] != "Well done" || a0["days_present"] != float64(61) || fmt.Sprint(a0["ratings"]) != "map[Neatness:4 Punctuality:5]" || after["days_open"] != float64(62) {
		t.Fatalf("after later sheets: %v", after)
	}
}

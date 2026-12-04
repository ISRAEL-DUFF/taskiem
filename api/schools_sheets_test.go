package api_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/datatables"
)

// Results, step R2 (docs/spec/school-results.md 5): templates for a class
// and term, sheets read and checked in full (every problem by row and
// column, nothing saved), the plan (headings read, columns ignored, blanks
// absent, what changes), saving on the plan's hash, and who may do what: a
// class sheet is the results staff's, a subject's sheet also its teacher's,
// and nobody else sees a class's results before publishing.
func TestSchoolResultsSheets(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Greenfield", "proprietor@greenfield.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	viewer := addMember(t, w, owner, "vic", "viewer")
	tunde := addMember(t, w, owner, "tunde", "viewer")
	tid := userID(t, tunde).String()

	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	j2 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 2", "arm": "A", "order": 8})["id"].(string)
	owner.must(409, "GET", "/v1/schools/results/classes", nil) // no term yet
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess["id"].(string)+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2026-12-11", "fees_due_on": "2026-09-07"})["id"].(string)
	students := "Name,Admission number,Class,Guardian name,Phone\n" +
		"Ebube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567\n" +
		"Musa Bello,GCA/003,JSS 1 A,Aisha Bello,08051112222\n" +
		"Ada Obi,GCA/004,JSS 1 A,Ijeoma Obi,08061112222\n" +
		"Chidi Eze,GCA/002,JSS 2 A,Ngozi Eze,08031234567\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+term+"/start", nil)

	sub := func(name, short string) string {
		return owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": name, "short_name": short})["id"].(string)
	}
	maths, eng, agric := sub("Mathematics", "Maths"), sub("English Language", "English"), sub("Agricultural Science", "Agric")
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"subjects": []any{
		map[string]any{"subject_id": maths, "teacher_user_id": tid}, map[string]any{"subject_id": eng}}})
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j2+"/subjects", map[string]any{"subjects": []any{map[string]any{"subject_id": maths}}})
	base := "/v1/schools/results/terms/" + term + "/classes/"

	// The term's classes: all for the staff, a teacher's own for a teacher.
	list := owner.must(200, "GET", "/v1/schools/results/classes", nil)
	if cs := list["classes"].([]any); len(cs) != 2 || cs[0].(map[string]any)["state"] != "not_started" || cs[0].(map[string]any)["students"] != float64(3) ||
		fmt.Sprint(cs[0].(map[string]any)["waiting"]) != "[Mathematics English Language]" || list["term"].(map[string]any)["id"] != term {
		t.Fatalf("classes: %v", list)
	}
	// One who sees the school sees published classes only (R5): none yet.
	if cs := viewer.must(200, "GET", "/v1/schools/results/classes", nil)["classes"].([]any); len(cs) != 0 {
		t.Fatalf("a viewer's classes before publishing: %v", cs)
	}
	viewer.must(403, "GET", base+j1, nil)
	if cs := tunde.must(200, "GET", "/v1/schools/results/classes", nil)["classes"].([]any); len(cs) != 1 || cs[0].(map[string]any)["class"] != "JSS 1 A" ||
		fmt.Sprint(cs[0].(map[string]any)["yours"]) != "[Mathematics]" {
		t.Fatalf("a teacher's classes (theirs waiting: Mathematics): %v", cs)
	}
	if cs := list["classes"].([]any); fmt.Sprint(cs[0].(map[string]any)["yours"]) != "[]" {
		t.Fatalf("the owner teaches nothing waiting: %v", cs[0])
	}
	tunde.must(403, "GET", base+j2, nil)
	if me := tunde.must(200, "GET", "/v1/me", nil); me["teaches"] != true {
		t.Fatalf("me: %v", me)
	}

	// Templates.
	code, hdr, xlsx := owner.getRaw(t, base+j1+"/template")
	if code != 200 || !strings.Contains(hdr.Get("Content-Disposition"), "jss-1-a-first-term-2026-2027.xlsx") {
		t.Fatalf("template: %d %v", code, hdr)
	}
	recs, err := datatables.ReadRawFile("xlsx", xlsx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if h := strings.Join(recs[2], "|"); !strings.HasPrefix(h, "Admission no.|Name|Mathematics CA1 (10)|Mathematics CA2 (10)|Mathematics CA3 (10)|Mathematics Exam (70)|English Language CA1 (10)") ||
		!strings.HasSuffix(h, "Days present|Days open|Teacher's comment") || len(recs) != 6 || recs[3][0] != "GCA/004" || recs[3][1] != "Ada Obi" {
		t.Fatalf("template rows: %q", recs)
	}
	tunde.must(403, "GET", base+j1+"/template", nil)
	tunde.must(403, "GET", base+j1+"/template?subject="+eng, nil)
	if code, _, csv := tunde.getRaw(t, base+j1+"/template?subject="+maths+"&format=csv"); code != 200 || !strings.Contains(string(csv), "Admission no.,Name,Mathematics CA1 (10),Mathematics CA2 (10),Mathematics CA3 (10),Mathematics Exam (70)\n") {
		t.Fatalf("subject template: %d %s", code, csv)
	}
	owner.must(400, "GET", base+j1+"/template?subject="+agric, nil) // JSS 1 A does not take it

	sheet := func(c *client, want int, class, name, body string, extra map[string]any) map[string]any {
		t.Helper()
		req := map[string]any{"file_name": name, "file": []byte(body)}
		for k, v := range extra {
			req[k] = v
		}
		return c.must(want, "POST", base+class+"/sheets", req)
	}

	// A template for another class is refused whole.
	if e := sheet(owner, 422, j2, "jss1.xlsx", string(xlsx), nil); !strings.Contains(e["error"].(string), "another class or term") {
		t.Fatalf("another class's sheet: %v", e)
	}
	// Every problem, by row and column, and nothing saved.
	bad := "Admission no.,Name,Maths CA1,Maths CA2,Maths CA3,Maths Exam,English CA1,English CA2,English CA3,English Exam,Agric CA1\n" +
		"GCA/001,Ebube,8,14,9,50,7,8,9,60,5\n" +
		"GCA/003,Musa,7,8,9,7O,7,8,9,60,5\n" +
		"GCA/099,Nobody,7,8,9,50,7,8,9,60,5\n"
	e := sheet(owner, 422, j1, "bad.csv", bad, nil)
	probs := e["problems"].([]any)
	got := []string{}
	for _, p := range probs {
		m := p.(map[string]any)
		got = append(got, fmt.Sprintf("%s|%s|%s", m["row"], m["column"], m["why"]))
	}
	want := []string{
		"Column K|Agric CA1|JSS 1 A does not take Agricultural Science",
		"Row 2|Mathematics CA2|14 is over 10",
		`Row 3|Mathematics Exam|"7O" is not a number`,
		"Row 4|Admission no.|GCA/099 is not in JSS 1 A this term",
		"|Missing|Ada Obi (GCA/004) is not on the sheet",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") || e["total"] != float64(5) || e["error"] != "Nothing was saved: 5 things to fix." ||
		probs[0].(map[string]any)["add_subject"] != agric {
		t.Fatalf("problems:\n%s\n%v", strings.Join(got, "\n"), e)
	}
	if c := owner.must(200, "GET", base+j1, nil); c["in"] != float64(0) {
		t.Fatalf("a refused sheet saved: %v", c)
	}

	// A good class sheet: the plan, then saved on its hash.
	good := "Admission no.,Name,Maths CA 1,Maths CA 2,Maths CA 3,Maths Exam,Eng CA1,Eng CA2,Eng CA3,Eng Exam,Total,Days present,Teacher's comment\n" +
		"GCA/001,Ebube,8,9,9,60,7,8,9,60,,58,A good term\n" +
		"gca/003,Musa,7,8,9,,7,8,9,55.5,,60,\n" +
		"GCA/004,Ada,ABS,8,9,50,7,8,9,60,,61,Well done\n"
	p := sheet(owner, 200, j1, "jss1a.csv", good, nil)
	if p["saved"] != false || p["students"] != float64(3) || fmt.Sprint(p["subjects"]) != "[Mathematics English Language]" ||
		fmt.Sprint(p["ignored"]) != "[Total]" || fmt.Sprint(p["extras"]) != "[days present teacher's comments]" ||
		fmt.Sprint(p["absent"]) != "[map[students:2 subject:Mathematics]]" || !strings.Contains(fmt.Sprint(p["read"]), "map[as:Mathematics CA1 heading:Maths CA 1]") ||
		fmt.Sprint(p["changes"]) != "[map[changed:0 new:true subject:Mathematics] map[changed:0 new:true subject:English Language]]" {
		t.Fatalf("plan: %v", p)
	}
	viewer.must(403, "POST", base+j1+"/sheets", map[string]any{"file_name": "jss1a.csv", "file": []byte(good)})
	tunde.must(403, "POST", base+j1+"/sheets", map[string]any{"file_name": "jss1a.csv", "file": []byte(good)}) // a class sheet is the staff's
	sheet(owner, 409, j1, "jss1a.csv", good, map[string]any{"confirm": "not-the-hash"})
	if s := sheet(owner, 200, j1, "jss1a.csv", good, map[string]any{"confirm": p["hash"]}); s["saved"] != true {
		t.Fatalf("saved: %v", s)
	}
	c := owner.must(200, "GET", base+j1, nil)
	subs := c["subjects"].([]any)
	if c["state"] != "ready" || c["in"] != float64(2) || subs[0].(map[string]any)["in_class_sheet"] != true || subs[0].(map[string]any)["by"] != "proprietor@greenfield.test" && subs[0].(map[string]any)["by"] == "" {
		t.Fatalf("class after the sheet: %v", c)
	}
	if n := schoolAudits(t, w, "Greenfield", "school.results.sheet"); n != 1 {
		t.Errorf("sheets audited %d times", n)
	}

	// The subject's teacher brings in their own sheet: what it changes.
	mathsSheet := "Admission no.,Name,CA1,CA2,CA3,Exam\nGCA/001,Ebube,8,9,9,62\nGCA/003,Musa,7,8,9,40\nGCA/004,Ada,ABS,8,9,50\n"
	mp := sheet(tunde, 200, j1, "maths.csv", mathsSheet, map[string]any{"subject_id": maths})
	if fmt.Sprint(mp["changes"]) != "[map[changed:2 new:false subject:Mathematics]]" || mp["subject"] != "Mathematics" {
		t.Fatalf("maths plan: %v", mp)
	}
	sheet(tunde, 403, j1, "eng.csv", "Admission no.,CA1,CA2,CA3,Exam\nGCA/001,1,1,1,1\n", map[string]any{"subject_id": eng})
	if e := sheet(tunde, 422, j1, "maths.csv", "Admission no.,Name,CA1,CA2,CA3,Exam,English CA1\nGCA/001,E,8,9,9,62,1\nGCA/003,M,7,8,9,40,1\nGCA/004,A,1,8,9,50,1\n", map[string]any{"subject_id": maths}); !strings.Contains(fmt.Sprint(e["problems"]), "this is a sheet for Mathematics only") {
		t.Fatalf("another subject on a subject sheet: %v", e)
	}
	sheet(tunde, 200, j1, "maths.csv", mathsSheet, map[string]any{"subject_id": maths, "confirm": mp["hash"]})
	ups := tunde.must(200, "GET", base+j1, nil)["uploads"].([]any)
	if len(ups) != 2 || ups[0].(map[string]any)["subject"] != "Mathematics" || ups[0].(map[string]any)["by"] != "tunde" && !strings.Contains(fmt.Sprint(ups[0]), "tunde") {
		t.Fatalf("uploads: %v", ups)
	}

	// The empty template read back: every score blank, so absent.
	_, _, j2x := owner.getRaw(t, base+j2+"/template")
	if p := sheet(owner, 200, j2, "jss2.xlsx", string(j2x), nil); fmt.Sprint(p["absent"]) != "[map[students:1 subject:Mathematics]]" || p["students"] != float64(1) {
		t.Fatalf("the empty template: %v", p)
	}
	if e := sheet(owner, 422, j1, "notes.txt", "hello", nil); !strings.Contains(e["error"].(string), "Excel (.xlsx) or CSV") {
		t.Fatalf("a text file: %v", e)
	}
}

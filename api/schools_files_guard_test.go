package api_test

import (
	"strings"
	"testing"
)

// A student's name is words someone typed. In the score sheet and the
// results file a cell that starts like a formula is written as text (a
// leading apostrophe), as every other export does. The score sheet comes
// back in with scores filled, guard and all, and is read as before.
func TestSchoolSheetAndResultsFilesWriteNamesAsText(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Greenfield", "proprietor@greenfield.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess["id"].(string)+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2026-12-11", "fees_due_on": "2026-09-07"})["id"].(string)
	students := "Name,Admission number,Class,Guardian name,Phone\n" +
		"=SUM(A1),GCA/001,JSS 1 A,Ngozi Eze,08031234567\n" +
		"Musa Bello,GCA/003,JSS 1 A,Aisha Bello,08051112222\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+term+"/start", nil)
	maths := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "Mathematics", "short_name": "Maths"})["id"].(string)
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"subjects": []any{map[string]any{"subject_id": maths}}})
	base := "/v1/schools/results/terms/" + term + "/classes/" + j1

	code, _, raw := owner.getRaw(t, base+"/template?subject="+maths+"&format=csv")
	if code != 200 {
		t.Fatalf("the score sheet: %d %s", code, raw)
	}
	sheet := string(raw)
	if !strings.Contains(sheet, "\nGCA/001,'=SUM(A1),") || strings.Contains(sheet, ",=SUM(A1)") {
		t.Errorf("the score sheet writes a name a spreadsheet would run:\n%s", sheet)
	}
	// Filled in and brought back, guard and all.
	filled := strings.Replace(strings.Replace(sheet, "GCA/001,'=SUM(A1),,,,", "GCA/001,'=SUM(A1),8,9,9,60", 1), "GCA/003,Musa Bello,,,,", "GCA/003,Musa Bello,7,8,9,50", 1)
	if filled == sheet {
		t.Fatalf("the sheet's rows are not as expected:\n%s", sheet)
	}
	p := owner.must(200, "POST", base+"/sheets", map[string]any{"file_name": "maths.csv", "file": []byte(filled), "subject_id": maths})
	if p["students"] != float64(2) {
		t.Fatalf("the sheet read back: %v", p)
	}
	if s := owner.must(200, "POST", base+"/sheets", map[string]any{"file_name": "maths.csv", "file": []byte(filled), "subject_id": maths, "confirm": p["hash"]}); s["saved"] != true {
		t.Fatalf("saved: %v", s)
	}
	code, _, raw = owner.getRaw(t, base+"?format=csv")
	if code != 200 {
		t.Fatalf("the results file: %d %s", code, raw)
	}
	if results := string(raw); !strings.Contains(results, "\nGCA/001,'=SUM(A1),") || strings.Contains(results, ",=SUM(A1)") {
		t.Errorf("the results file writes a name a spreadsheet would run:\n%s", results)
	}
}

// A grade's label is the school's own word too: one that starts like a
// formula is written as text in the results file.
func TestSchoolResultsFileWritesGradeLabelsAsText(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Greenfield", "proprietor@greenfield.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess["id"].(string)+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2026-12-11", "fees_due_on": "2026-09-07"})["id"].(string)
	students := "Name,Admission number,Class,Guardian name,Phone\nMusa Bello,GCA/003,JSS 1 A,Aisha Bello,08051112222\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+term+"/start", nil)
	owner.must(200, "PUT", "/v1/schools/results/setup", map[string]any{
		"assessments": []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 60}},
		"scale":       []any{map[string]any{"from": 50, "to": 100, "grade": "=P", "word": "Pass"}, map[string]any{"from": 0, "to": 49, "grade": "-F", "word": "Fail"}},
		"pass_mark":   50, "ratings": []any{}, "show_positions": true, "ties": "skip", "missed_exam": "absent", "withhold": false,
	})
	maths := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "Mathematics", "short_name": "Maths"})["id"].(string)
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"subjects": []any{map[string]any{"subject_id": maths}}})
	base := "/v1/schools/results/terms/" + term + "/classes/" + j1
	req := map[string]any{"file_name": "jss1a.csv", "file": []byte("Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nGCA/003,Musa Bello,35,50\n"), "subject_id": maths}
	p := owner.must(200, "POST", base+"/sheets", req)
	req["confirm"] = p["hash"]
	owner.must(200, "POST", base+"/sheets", req)
	code, _, raw := owner.getRaw(t, base+"?format=csv")
	if code != 200 {
		t.Fatalf("the results file: %d %s", code, raw)
	}
	if results := string(raw); !strings.Contains(results, ",85,'=P,") || strings.Contains(results, ",=P") {
		t.Errorf("the results file writes a grade a spreadsheet would run:\n%s", results)
	}
}

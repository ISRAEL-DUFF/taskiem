package api_test

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strings"
	"testing"
)

// Results, step R5 (docs/spec/school-results.md 8): a class approved only
// once every subject is in, and not by its only checker when they brought
// its scores in while someone else approves; locked once approved, sent
// back with why; published, and seen then by those who see the school;
// after that a score changes only by a correction a second person decides.
func TestSchoolResultsApproval(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Hillside", "proprietor@hillside.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	owner.must(200, "PUT", "/v1/schools/results/setup", map[string]any{
		"assessments":    []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 60}},
		"scale":          []any{map[string]any{"from": 50, "to": 100, "grade": "P", "word": "Pass"}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": "Fail"}},
		"pass_mark":      50,
		"ratings":        []any{},
		"show_positions": true,
		"ties":           "skip",
		"missed_exam":    "absent",
		"withhold":       false,
		"comment_templates": []any{map[string]any{"from": 70, "to": 100, "text": "Excellent."},
			map[string]any{"from": 0, "to": 69, "text": "Work harder."}},
	})
	musa := addMember(t, w, owner, "musa", "exam_officer")
	head := addMember(t, w, owner, "adeyemi", "head_teacher")
	kemi := addMember(t, w, owner, "kemi", "viewer") // teaches Mathematics
	vic := addMember(t, w, owner, "vic", "viewer")   // sees the school
	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})["id"].(string)
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2026-12-11", "fees_due_on": "2026-09-14"})["id"].(string)
	students := "Name,Admission number,Class,Guardian name,Phone\n" +
		"Ada Obi,HS/001,JSS 1 A,Ijeoma Obi,08061112222\n" +
		"Bayo Ade,HS/002,JSS 1 A,Kemi Ade,08061113333\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	maths := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "Mathematics"})["id"].(string)
	english := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "English Language"})["id"].(string)
	cteacher := addMember(t, w, owner, "ngozi", "viewer") // the class teacher
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"class_teacher_user_id": userID(t, cteacher).String(), "subjects": []any{
		map[string]any{"subject_id": maths, "teacher_user_id": userID(t, kemi).String()}, map[string]any{"subject_id": english}}})
	owner.must(200, "POST", "/v1/schools/terms/"+term+"/start", nil)
	base := "/v1/schools/results/terms/" + term + "/classes/" + j1
	sheet := func(c *client, subject, body string) {
		t.Helper()
		req := map[string]any{"file_name": "jss1a.csv", "file": []byte(body), "subject_id": subject}
		p := c.must(200, "POST", base+"/sheets", req)
		req["confirm"] = p["hash"]
		c.must(200, "POST", base+"/sheets", req)
	}
	errOf := func(c *client, status int, method, path string, body any, say string) {
		t.Helper()
		if got := c.must(status, method, path, body); !strings.Contains(fmt.Sprint(got["error"]), say) {
			t.Fatalf("%s %s: %v, want %q", method, path, got["error"], say)
		}
	}
	sheet(musa, maths, "Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nHS/001,Ada,35,50\nHS/002,Bayo,20,25\n")

	// Not ready: a subject still to come in.
	errOf(head, 409, "POST", base+"/approve", nil, "English Language still to come in")
	if c := head.must(200, "GET", base, nil); c["state"] != "collecting" || c["may_approve"] != false || c["may_head"] != true || c["approval"] != nil {
		t.Fatalf("collecting: %v %v %v", c["state"], c["may_approve"], c["approval"])
	}

	// The head types a comment; a subject's teacher changes one of their
	// scores (and not another subject's), kept as a change of its own.
	rs := head.must(200, "GET", base+"/records", nil)
	ada := rs["students"].([]any)[0].(map[string]any)
	bayo := rs["students"].([]any)[1].(map[string]any)["student_id"].(string)
	if ada["name"] != "Ada Obi" || ada["head_template"] != "Excellent." || rs["may_head"] != true || rs["may_edit"] != true || len(rs["templates"].([]any)) != 2 {
		t.Fatalf("the head's records page: %v", rs)
	}
	head.must(200, "PUT", base+"/head-comments", map[string]any{"students": []any{map[string]any{"student_id": ada["student_id"], "comment": " A star. "}}})
	musa.must(403, "PUT", base+"/head-comments", map[string]any{"students": []any{}})
	score := "/v1/schools/results/terms/" + term + "/students/" + bayo + "/scores"
	kemi.must(403, "PUT", score, map[string]any{"subject_id": english, "scores": []any{10, 10}})
	errOf(kemi, 400, "PUT", score, map[string]any{"subject_id": maths, "scores": []any{41, 25}}, "CA is out of 40")
	ch := kemi.must(200, "PUT", score, map[string]any{"subject_id": maths, "scores": []any{22, 30}})
	if c := ch["summary"].(map[string]any)["changes"].([]any)[0].(map[string]any); ch["changed"] != true || c["was_total"] != float64(45) || c["now_total"] != float64(52) ||
		c["was_grade"] != "F" || c["now_grade"] != "P" {
		t.Fatalf("a score changed: %v", ch)
	}
	if again := kemi.must(200, "PUT", score, map[string]any{"subject_id": maths, "scores": []any{22, 30}}); again["changed"] != false {
		t.Fatalf("the same scores again: %v", again)
	}
	c := owner.must(200, "GET", base, nil)
	if u := c["uploads"].([]any)[0].(map[string]any); u["kind"] != "edit" || u["student"] != "Bayo Ade" {
		t.Fatalf("the change in the class's history: %v", u)
	}

	// English comes in; the exam officer who brought scores in does not
	// approve results, so the head may.
	sheet(musa, english, "Admission no.,Name,English Language CA (40),English Language Exam (60)\nHS/001,Ada,30,40\nHS/002,Bayo,20,30\n")
	hc := head.must(200, "GET", base, nil)
	if hc["state"] != "ready" || hc["may_approve"] != true || hc["approve_blocked"] != "" {
		t.Fatalf("ready: %v %v %v", hc["state"], hc["may_approve"], hc["approve_blocked"])
	}
	musa.must(403, "POST", base+"/approve", nil)
	ap := head.must(200, "POST", base+"/approve", nil)
	if ap["state"] != "approved" || ap["comments"] != float64(1) { // Bayo's from the template; Ada's typed
		t.Fatalf("approved: %v", ap)
	}
	errOf(head, 409, "POST", base+"/approve", nil, "approved already")
	rs = head.must(200, "GET", base+"/records", nil)
	if a, b := rs["students"].([]any)[0].(map[string]any), rs["students"].([]any)[1].(map[string]any); a["head_comment"] != "A star." || b["head_comment"] != "Work harder." || rs["may_head"] != false || rs["state"] != "approved" {
		t.Fatalf("head's comments after approving: %v", rs)
	}
	c = musa.must(200, "GET", base, nil)
	if c["state"] != "approved" || c["may_upload_class"] != false || c["may_edit_records"] != false || c["approval"].(map[string]any)["approved_by"] == "" {
		t.Fatalf("approved class page: %v", c)
	}

	// Locked: no sheet, record, score or head's comment.
	errOf(musa, 409, "POST", base+"/sheets", map[string]any{"file_name": "x.csv", "file": []byte("Admission no.\n")}, "approved: send them back")
	errOf(owner, 409, "PUT", base+"/records", map[string]any{"days_open": 60}, "approved: send them back")
	errOf(kemi, 409, "PUT", score, map[string]any{"subject_id": maths, "scores": []any{23, 30}}, "approved: send them back")
	errOf(head, 409, "PUT", base+"/head-comments", map[string]any{"students": []any{}}, "approved: send them back")

	// Sent back, with why; then the second-person rule: the owner brings a
	// sheet in, and the head approves results too.
	errOf(head, 400, "POST", base+"/reopen", map[string]any{"reason": " "}, "say why")
	if rb := head.must(200, "POST", base+"/reopen", map[string]any{"reason": "Maths CA was for JSS 2"}); rb["state"] != "ready" { // every subject is in still
		t.Fatalf("sent back: %v", rb)
	}
	// The class teacher is told too: what is wrong may be theirs.
	told := func(c *client, kind, like string) int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM notifications WHERE user_id = $1 AND kind = $2 AND title LIKE $3`, userID(t, c), kind, like).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := told(cteacher, "school_results_sent_back", "%"); n != 1 || told(head, "school_results_sent_back", "%") != 0 {
		t.Fatalf("the class teacher told of a class sent back: %d", n)
	}
	c = owner.must(200, "GET", base, nil)
	if c["state"] != "ready" || c["approval"].(map[string]any)["sent_back_reason"] != "Maths CA was for JSS 2" {
		t.Fatalf("sent back class page: %v %v", c["state"], c["approval"])
	}
	sheet(owner, maths, "Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nHS/001,Ada,36,50\nHS/002,Bayo,22,30\n")
	// Put right: those who approve are told to check it again, but not who
	// put it right.
	if n := told(head, "school_results_ready", "%changed since they were sent back"); n != 1 || told(owner, "school_results_ready", "%changed since they were sent back") != 0 {
		t.Fatalf("told of a class put right: %d", n)
	}
	c = owner.must(200, "GET", base, nil)
	if c["may_approve"] != true || !strings.Contains(fmt.Sprint(c["approve_blocked"]), "adeyemi") {
		t.Fatalf("the second-person rule: %v", c["approve_blocked"])
	}
	errOf(owner, 409, "POST", base+"/approve", nil, "You brought in some of these scores")
	head.must(200, "POST", base+"/approve", nil)

	// A head's comment from the templates is worked out again when the class
	// is approved again with another average; one the head typed is kept.
	comments := func() string {
		t.Helper()
		x := head.must(200, "GET", base+"/records", nil)
		s := x["students"].([]any)
		return fmt.Sprint(s[0].(map[string]any)["head_comment"], "/", s[1].(map[string]any)["head_comment"], "/", x["filled"].(map[string]any)["head_typed"])
	}
	if got := comments(); got != "A star./Work harder./1" {
		t.Fatalf("head's comments, approved: %q", got)
	}
	head.must(200, "POST", base+"/reopen", map[string]any{"reason": "Bayo's exam"})
	sheet(musa, maths, "Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nHS/001,Ada,36,50\nHS/002,Bayo,40,60\n")
	if got := comments(); got != "A star.//1" {
		t.Fatalf("head's comments, sent back: %q", got)
	}
	head.must(200, "POST", base+"/approve", nil)
	if got := comments(); got != "A star./Excellent./1" {
		t.Fatalf("head's comments, approved again: %q", got)
	}
	head.must(200, "POST", base+"/reopen", map[string]any{"reason": "It was right before"})
	sheet(musa, maths, "Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nHS/001,Ada,36,50\nHS/002,Bayo,22,30\n")
	head.must(200, "POST", base+"/approve", nil)

	// Report cards (R6): the set-up, a signature, a sample and the class's
	// preview before publishing, which has no code.
	owner.must(200, "PUT", "/v1/schools/results/cards/setup", map[string]any{"address": " 4 Hill  Road, Jos ", "head_name": "Mrs A. Adeyemi", "head_title": "Head teacher"})
	if cs := head.must(200, "GET", "/v1/schools/results/cards/setup", nil); cs["address"] != "4 Hill Road, Jos" || cs["signature"] != false || cs["look"].(map[string]any)["name"] != "Hillside" {
		t.Fatalf("the card set-up: %v", cs)
	}
	errOf(owner, 400, "PUT", "/v1/schools/results/cards/setup", map[string]any{"address": strings.Repeat("x", 201), "head_name": "", "head_title": ""}, "up to 200")
	kemi.must(403, "PUT", "/v1/schools/results/cards/setup", map[string]any{"address": "", "head_name": "", "head_title": ""})
	if st, _ := putBytes(t, owner, "/v1/schools/results/cards/signature", []byte("not a picture")); st != 400 {
		t.Fatalf("a signature that is no picture: %d", st)
	}
	if st, body := putBytes(t, owner, "/v1/schools/results/cards/signature", signaturePNG(t)); st != 200 || !strings.Contains(body, `"signature":true`) {
		t.Fatalf("a signature kept: %d %s", st, body)
	}
	if st, h, _ := owner.rawGet(t, "/v1/schools/results/cards/signature"); st != 200 || h.Get("Content-Type") != "image/png" {
		t.Fatalf("the signature: %d %v", st, h)
	}
	if st, h, body := head.rawGet(t, "/v1/schools/results/cards/sample"); st != 200 || h.Get("Content-Type") != "application/pdf" || !strings.HasPrefix(body, "%PDF-") || !strings.Contains(body, "/Subtype /Image") {
		t.Fatalf("the sample card: %d %v", st, h)
	}
	if st, h, body := head.rawGet(t, base+"/report-cards/preview"); st != 200 || !strings.HasPrefix(body, "%PDF-") || !strings.Contains(h.Get("Content-Disposition"), "Report%20card%20preview") {
		t.Fatalf("the class's preview: %d %v", st, h)
	}
	if st, _, _ := head.rawGet(t, base+"/report-cards"); st != 409 {
		t.Fatalf("cards before publishing: %d", st)
	}
	kemi.must(403, "GET", base+"/report-cards/preview", nil)

	// Published: those who see the school see it then, and only then.
	if cs := vic.must(200, "GET", "/v1/schools/results/classes?term="+term, nil)["classes"].([]any); len(cs) != 0 {
		t.Fatalf("unpublished, to a viewer: %v", cs)
	}
	vic.must(403, "GET", base, nil)
	list := head.must(200, "GET", "/v1/schools/results/classes?term="+term, nil)
	if list["approved"] != float64(1) || list["may_publish"] != true {
		t.Fatalf("the list before publishing: %v", list)
	}
	if pt := head.must(200, "POST", "/v1/schools/results/terms/"+term+"/publish", nil); fmt.Sprint(pt["classes"]) != "[JSS 1 A]" {
		t.Fatalf("published the term: %v", pt)
	}
	errOf(head, 409, "POST", "/v1/schools/results/terms/"+term+"/publish", nil, "no class's results are approved")
	// Publishing made a card for each student, each with its own code.
	if cc := head.must(200, "GET", base, nil)["cards"].(map[string]any); cc["made"] != float64(2) || cc["remade"] != float64(0) || len(cc["students"].(map[string]any)) != 2 {
		t.Fatalf("the class's cards: %v", cc)
	}
	bayoCards := head.must(200, "GET", base+"/students/"+bayo, nil)["cards"].([]any)
	first := bayoCards[0].(map[string]any)
	if len(bayoCards) != 1 || first["current"] != true || first["reason"] != "published" || len(first["code"].(string)) != 9 || first["position"] != float64(2) || first["of"] != float64(2) {
		t.Fatalf("Bayo's card: %v", bayoCards)
	}
	if st, h, body := head.rawGet(t, base+"/students/"+bayo+"/report-card"); st != 200 || !strings.HasPrefix(body, "%PDF-") || !strings.Contains(h.Get("Content-Disposition"), "Bayo%20Ade") {
		t.Fatalf("Bayo's card's PDF: %d %v", st, h)
	}
	// Published, the class's cards are there: no preview.
	if st, _, _ := head.rawGet(t, base+"/report-cards/preview"); st != 409 {
		t.Fatalf("a preview once published: %d", st)
	}
	// A card keeps the look it was made in: with the signature taken off
	// since, Bayo's card still shows it; the sample, in today's look, not.
	owner.must(200, "DELETE", "/v1/schools/results/cards/signature", nil)
	if _, _, body := head.rawGet(t, base+"/students/"+bayo+"/report-card"); !strings.Contains(body, "/Subtype /Image") {
		t.Fatal("the card lost the signature it was made with")
	}
	if _, _, body := head.rawGet(t, "/v1/schools/results/cards/sample"); strings.Contains(body, "/Subtype /Image") {
		t.Fatal("the sample still shows a signature taken off")
	}
	if st, _, body := head.rawGet(t, base+"/report-cards"); st != 200 || !strings.Contains(body, "/Count 2") {
		t.Fatalf("the class's cards in one PDF: %d", st)
	}
	if st, h, body := head.rawGet(t, base+"/report-cards?format=zip"); st != 200 || h.Get("Content-Type") != "application/zip" {
		t.Fatalf("the class's cards as a zip: %d %v", st, h)
	} else if z, err := zip.NewReader(bytes.NewReader([]byte(body)), int64(len(body))); err != nil || len(z.File) != 2 || !strings.HasPrefix(z.File[0].Name, "Ada Obi - JSS 1 A") {
		t.Fatalf("the zip: %v %v", err, z)
	}
	kemi.must(403, "GET", base+"/report-cards", nil)
	errOf(head, 409, "POST", base+"/reopen", map[string]any{"reason": "x"}, "ask for a correction instead")
	if cs := vic.must(200, "GET", "/v1/schools/results/classes?term="+term, nil)["classes"].([]any); len(cs) != 1 || cs[0].(map[string]any)["state"] != "published" {
		t.Fatalf("published, to a viewer: %v", cs)
	}
	if v := vic.must(200, "GET", base, nil); v["view"] != "class" || v["may_correct"] != false {
		t.Fatalf("a viewer's published class: %v %v", v["view"], v["may_correct"])
	}
	errOf(kemi, 409, "PUT", score, map[string]any{"subject_id": maths, "scores": []any{23, 30}}, "published: ask for a correction")

	// A correction: checked, asked, and decided by a second person.
	corr := "/v1/schools/results/terms/" + term + "/corrections"
	ask := map[string]any{"kind": "score", "student_id": bayo, "subject_id": maths, "scores": []any{22, 38}, "reason": "Added up wrongly"}
	kemi.must(403, "POST", corr, ask)
	pv := musa.must(200, "POST", corr, ask)
	if s := pv["summary"].(map[string]any); pv["correction"] != nil || s["students"] != float64(1) ||
		fmt.Sprint(s["changes"].([]any)[0].(map[string]any)["scores"]) != "[map[assessment:Exam now:38 was:30]]" {
		t.Fatalf("a correction checked: %v", pv)
	}
	ask["confirm"] = "stale"
	errOf(musa, 409, "POST", corr, ask, "not the one checked")
	ask["confirm"] = pv["hash"]
	k := musa.must(200, "POST", corr, ask)["correction"].(map[string]any)
	if k["state"] != "waiting" || k["may_decide"] != false || k["student"] != "Bayo Ade" {
		t.Fatalf("a correction asked: %v", k)
	}
	c = head.must(200, "GET", base, nil)
	if cs := c["corrections"].([]any); len(cs) != 1 || cs[0].(map[string]any)["may_decide"] != true || c["may_correct"] != true {
		t.Fatalf("the class's corrections: %v", c["corrections"])
	}
	if cl := head.must(200, "GET", "/v1/schools/results/classes?term="+term, nil)["classes"].([]any)[0].(map[string]any); cl["corrections"] != float64(1) {
		t.Fatalf("corrections waiting on the list: %v", cl)
	}
	musa.must(403, "POST", "/v1/schools/results/corrections/"+k["id"].(string), map[string]any{"decision": "approve"})
	if d := head.must(200, "POST", "/v1/schools/results/corrections/"+k["id"].(string), map[string]any{"decision": "approve"}); d["state"] != "approved" {
		t.Fatalf("approved: %v", d)
	}
	errOf(owner, 409, "POST", "/v1/schools/results/corrections/"+k["id"].(string), map[string]any{"decision": "decline"}, "approved already")
	st := owner.must(200, "GET", base+"/students/"+bayo, nil)
	for _, sub := range st["result"].(map[string]any)["subjects"].([]any) {
		if s := sub.(map[string]any); s["name"] == "Mathematics" && s["total"] != float64(60) {
			t.Fatalf("Bayo's Mathematics after the correction: %v", s)
		}
	}
	if u := owner.must(200, "GET", base, nil)["uploads"].([]any)[0].(map[string]any); u["kind"] != "correction" || u["note"] != "Added up wrongly" {
		t.Fatalf("the correction in the class's history: %v", u)
	}
	// The correction made Bayo's card again, with a new code; the old one
	// is replaced. Ada's card, unchanged, is kept.
	bayoCards = st["cards"].([]any)
	if now, was := bayoCards[0].(map[string]any), bayoCards[1].(map[string]any); len(bayoCards) != 2 || now["current"] != true || now["reason"] != "correction" ||
		was["current"] != false || was["code"] != first["code"] || now["code"] == first["code"] {
		t.Fatalf("Bayo's cards after the correction: %v", bayoCards)
	}
	if cc := owner.must(200, "GET", base, nil)["cards"].(map[string]any); cc["made"] != float64(2) || cc["remade"] != float64(1) {
		t.Fatalf("the class's cards after the correction: %v", cc)
	}
	if st, _, _ := owner.rawGet(t, base+"/students/"+bayo+"/report-card?card="+first["id"].(string)); st != 200 {
		t.Fatalf("Bayo's card before: %d", st)
	}

	// The asker never decides their own; a sheet may correct too.
	sh := map[string]any{"kind": "sheet", "class_id": j1, "subject_id": english, "file_name": "english.csv", "reason": "Wrong exam column",
		"file": []byte("Admission no.,Name,English Language CA (40),English Language Exam (60)\nHS/001,Ada,30,45\nHS/002,Bayo,20,30\n")}
	sp := head.must(200, "POST", corr, sh)
	if s := sp["summary"].(map[string]any); s["students"] != float64(1) || sp["sheet"] == nil {
		t.Fatalf("a sheet correction checked: %v", sp)
	}
	sh["confirm"] = sp["hash"]
	ks := head.must(200, "POST", corr, sh)["correction"].(map[string]any)
	errOf(head, 409, "POST", "/v1/schools/results/corrections/"+ks["id"].(string), map[string]any{"decision": "approve"}, "you asked for this correction")
	if d := owner.must(200, "POST", "/v1/schools/results/corrections/"+ks["id"].(string), map[string]any{"decision": "decline", "reason": "Check the script first"}); d["state"] != "declined" || d["decision_reason"] != "Check the script first" {
		t.Fatalf("declined: %v", d)
	}

	// Declining needs a reason; keys neither approve nor decide.
	askScore := func(exam int) map[string]any {
		t.Helper()
		q := map[string]any{"kind": "score", "student_id": bayo, "subject_id": maths, "scores": []any{22, exam}, "reason": "The script says so"}
		q["confirm"] = musa.must(200, "POST", corr, q)["hash"]
		return musa.must(200, "POST", corr, q)["correction"].(map[string]any)
	}
	k1 := askScore(39)
	// A second correction of the same score waits its turn; one of another
	// student's may be asked meanwhile.
	errOf(musa, 409, "POST", corr, map[string]any{"kind": "score", "student_id": bayo, "subject_id": maths, "scores": []any{22, 40}, "reason": "x"}, "Bayo Ade's Mathematics is waiting already")
	q2 := map[string]any{"kind": "sheet", "class_id": j1, "subject_id": maths, "file_name": "maths.csv", "reason": "Ada's CA",
		"file": []byte("Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nHS/001,Ada,37,50\nHS/002,Bayo,22,38\n")}
	q2["confirm"] = musa.must(200, "POST", corr, q2)["hash"]
	k2 := musa.must(200, "POST", corr, q2)["correction"].(map[string]any)
	errOf(owner, 400, "POST", "/v1/schools/results/corrections/"+k1["id"].(string), map[string]any{"decision": "decline", "reason": " "}, "say why")
	key := keyFor(t, owner, "", "school.results.approve", "school.read")
	errOf(key, 403, "POST", "/v1/schools/results/corrections/"+k1["id"].(string), map[string]any{"decision": "approve"}, "by people, not API keys")
	errOf(key, 403, "POST", base+"/approve", nil, "by people, not API keys")

	// A correction asked against scores another has changed since is
	// refused, not applied over it.
	head.must(200, "POST", "/v1/schools/results/corrections/"+k1["id"].(string), map[string]any{"decision": "approve"})
	errOf(head, 409, "POST", "/v1/schools/results/corrections/"+k2["id"].(string), map[string]any{"decision": "approve"}, "changed since it was asked")
	head.must(200, "POST", "/v1/schools/results/corrections/"+k2["id"].(string), map[string]any{"decision": "decline", "reason": "Asked again"})

	// A class sheet's records changes are shown, and a sheet changing only
	// records may correct them.
	cs := map[string]any{"kind": "sheet", "class_id": j1, "file_name": "jss1a.csv", "reason": "Ada's comment was another child's",
		"file": []byte("Admission no.,Name,Mathematics CA (40),Mathematics Exam (60),English Language CA (40),English Language Exam (60),Teacher's comment\n" +
			"HS/001,Ada,36,50,30,40,A careful worker.\nHS/002,Bayo,22,39,20,30,\n")}
	cp := musa.must(200, "POST", corr, cs)
	if s := cp["summary"].(map[string]any); s["students"] != float64(0) || s["record_students"] != float64(1) ||
		fmt.Sprint(s["records"]) != fmt.Sprintf("[map[student:Ada Obi student_id:%s what:[class teacher's comment]]]", ada["student_id"]) {
		t.Fatalf("a records-only sheet correction: %v", cp["summary"])
	}
	cs["confirm"] = cp["hash"]
	kr := musa.must(200, "POST", corr, cs)["correction"].(map[string]any)
	head.must(200, "POST", "/v1/schools/results/corrections/"+kr["id"].(string), map[string]any{"decision": "approve"})
	if r := owner.must(200, "GET", base+"/records", nil)["students"].([]any)[0].(map[string]any); r["comment"] != "A careful worker." {
		t.Fatalf("Ada's comment after the correction: %v", r)
	}

	// With no one but the asker approving results, no one could decide a
	// correction: it is refused up front.
	owner.must(204, "DELETE", "/v1/members/"+userID(t, head).String()+"/roles/head_teacher", nil)
	errOf(owner, 409, "POST", corr, map[string]any{"kind": "score", "student_id": bayo, "subject_id": maths, "scores": []any{22, 41}, "reason": "x"}, "no one else approves results")
}

// putBytes PUTs a body as it is (a picture), answering the status and body.
func putBytes(t *testing.T, c *client, path string, body []byte) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPut, c.base+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "image/png")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out bytes.Buffer
	_, _ = out.ReadFrom(resp.Body)
	return resp.StatusCode, out.String()
}

// signaturePNG is a small picture of a stroke on white.
func signaturePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 120, 40))
	for x := range 120 {
		for y := range 40 {
			img.Set(x, y, color.White)
		}
		img.Set(x, 20+x%7, color.Black)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

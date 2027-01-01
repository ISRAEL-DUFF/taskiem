package api_test

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// readingPart sends one part of a score reading as the app does.
func (c *client) readingPart(t *testing.T, reading string, seq int, data []byte) (int, map[string]any) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("file", "part.ogg")
	_, _ = fw.Write(data)
	_ = mw.WriteField("seq", fmt.Sprint(seq))
	_ = mw.WriteField("said_at", time.Now().UTC().Format(time.RFC3339))
	_ = mw.Close()
	return c.rawPost(t, "/v1/schools/results/readings/"+reading+"/parts", mw.FormDataContentType(), b.Bytes())
}

// Scores read aloud (docs/spec/voice.md §29): a draft opened by the
// subject's teacher only, while sheets are open; parts heard and merged
// (the same part twice stored once; too long refused), names matched to
// the register on the server and never sent to the speech service; doubts
// settled; submit puts in that one assessment only, as an upload of kind
// voice; undo puts it back; a draft discarded; parts played, then deleted
// after the keeping time; the seconds counted in the voice allowance.
func TestSchoolReadings(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.srv.Media = newProjectStorage(t).service()
	owner := w.tenant(t, "Greenfield", "proprietor@readings.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	tunde := addMember(t, w, owner, "tunde", "viewer")
	musa := addMember(t, w, owner, "musa", "viewer")

	var mu sync.Mutex
	said := map[string]string{}
	var prompts []string
	recording := func(n int, words string) []byte {
		data := voice.TestOgg(3, 60+n)
		mu.Lock()
		said[string(data)] = words
		mu.Unlock()
		return data
	}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		defer mu.Unlock()
		prompts = append(prompts, a.Prompt)
		return voice.Transcript{Text: said[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}

	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})["id"].(string)
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess["id"].(string)+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2026-12-11", "fees_due_on": "2026-09-07"})["id"].(string)
	students := "Name,Admission number,Class,Guardian name,Phone\n" +
		"Amina Yusuf,GCA/001,JSS 1 A,Hauwa Yusuf,08031234567\n" +
		"Bola Ade,GCA/002,JSS 1 A,Tayo Ade,08051112222\n" +
		"Kelechi Umeh,GCA/003,JSS 1 A,Ada Umeh,08061112222\n" +
		"Ebube Eze,GCA/004,JSS 1 A,Ngozi Eze,08071112222\n" +
		"Dayo Ojo,GCA/005,JSS 1 A,Femi Ojo,08081112222\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": students, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+term+"/start", nil)
	sub := func(name, short string) string {
		return owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": name, "short_name": short})["id"].(string)
	}
	maths, eng := sub("Mathematics", "Maths"), sub("English Language", "English")
	owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"subjects": []any{
		map[string]any{"subject_id": maths, "teacher_user_id": userID(t, tunde).String()},
		map[string]any{"subject_id": eng, "teacher_user_id": userID(t, musa).String()}}})
	base := "/v1/schools/results/terms/" + term + "/classes/" + j1

	// Mathematics is in from a sheet: every assessment, CA2 5 for all.
	sheet := "Admission no.,Name,Mathematics CA1 (10),Mathematics CA2 (10),Mathematics CA3 (10),Mathematics Exam (70)\n" +
		"GCA/001,Amina Yusuf,6,5,7,50\nGCA/002,Bola Ade,6,5,7,50\nGCA/003,Kelechi Umeh,6,5,7,50\nGCA/004,Ebube Eze,6,5,7,50\nGCA/005,Dayo Ojo,6,5,7,50\n"
	req := map[string]any{"file_name": "maths.csv", "file": []byte(sheet), "subject_id": maths}
	p := tunde.must(200, "POST", base+"/sheets", req)
	req["confirm"] = p["hash"]
	tunde.must(200, "POST", base+"/sheets", req)
	scores := func(assessment string) string {
		t.Helper()
		rows, err := w.env.DB.Admin.Query(ctx, `SELECT st.admission_number, coalesce(sc.value::text, 'ABS') FROM school_scores sc JOIN school_students st ON st.id = sc.student_id
			WHERE sc.subject_id = $1 AND sc.assessment = $2 ORDER BY st.admission_number`, maths, assessment)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var a, v string
			if err := rows.Scan(&a, &v); err != nil {
				t.Fatal(err)
			}
			out = append(out, a+"="+v)
		}
		return strings.Join(out, " ")
	}
	if got := scores("CA2"); got != "GCA/001=5.00 GCA/002=5.00 GCA/003=5.00 GCA/004=5.00 GCA/005=5.00" {
		t.Fatalf("CA2 from the sheet: %s", got)
	}

	// Who may open: the subject's teacher, not another subject's.
	open := map[string]any{"subject_id": maths, "assessment": "ca2"}
	if code, out := musa.do("POST", base+"/readings", open); code != 403 || out["code"] != "not_yours" {
		t.Fatalf("another subject's teacher: %d %v", code, out)
	}
	tunde.must(400, "POST", base+"/readings", map[string]any{"subject_id": maths, "assessment": "CA9"})
	rd := tunde.must(200, "POST", base+"/readings", open)
	id := rd["id"].(string)
	if rd["state"] != "draft" || rd["assessment"] != "CA2" || rd["max"] != float64(10) || len(rd["rows"].([]any)) != 5 || rd["can_submit"] != false ||
		rd["class"] != "JSS 1 A" || rd["subject"] != "Mathematics" || rd["by"].(map[string]any)["id"] != userID(t, tunde).String() {
		t.Fatalf("opened: %v", rd)
	}
	if again := tunde.must(200, "POST", base+"/readings", open); again["id"] != id {
		t.Fatalf("the open draft again: %v", again["id"])
	}
	musa.must(404, "GET", "/v1/schools/results/readings/"+id, nil)
	owner.must(200, "GET", "/v1/schools/results/readings/"+id, nil) // results staff
	// The subject's page shows the draft.
	cls := tunde.must(200, "GET", base, nil)
	for _, s := range cls["subjects"].([]any) {
		s := s.(map[string]any)
		if s["subject_id"] != maths {
			continue
		}
		ca2 := s["assessments"].([]any)[1].(map[string]any)
		if ca2["name"] != "CA2" || ca2["in"] != float64(5) || ca2["of"] != float64(5) || ca2["from"] != "sheet" || ca2["reading_id"] != id {
			t.Fatalf("CA2 on the subject's page: %v", ca2)
		}
	}

	// Parts.
	part1 := recording(1, "CA2. Amina Yusuf eight, Bola Ade twelve")
	code, rd := tunde.readingPart(t, id, 1, part1)
	if code != 200 || rd["scores"] != float64(2) || len(rd["parts"].([]any)) != 1 {
		t.Fatalf("part 1: %d %v", code, rd)
	}
	// Sent again (the phone did not hear the answer): nothing twice.
	if code, again := tunde.readingPart(t, id, 1, recording(9, "Dayo Ojo two")); code != 200 || again["scores"] != float64(2) || len(again["parts"].([]any)) != 1 {
		t.Fatalf("part 1 again: %d %v", code, again)
	}
	if code, out := tunde.readingPart(t, id, 2, voice.TestOgg(75, 1)); code != 400 || out["code"] != "too_long" {
		t.Fatalf("too long: %d %v", code, out)
	}
	if code, _ := musa.readingPart(t, id, 2, recording(2, "Dayo two")); code != 404 {
		t.Fatalf("another's draft: %d", code)
	}
	code, rd = tunde.readingPart(t, id, 2, recording(3, "Chinedu six. Kelechi Umeh absent"))
	if code != 200 || rd["scores"] != float64(3) {
		t.Fatalf("part 2: %d %v", code, rd)
	}
	rows := map[string]map[string]any{}
	for _, r := range rd["rows"].([]any) {
		r := r.(map[string]any)
		rows[r["name"].(string)] = r
	}
	if r := rows["Amina Yusuf"]; r["value"] != float64(8) || r["heard"] != "eight" || r["doubt"] != false {
		t.Errorf("Amina: %v", r)
	}
	if r := rows["Bola Ade"]; r["value"] != float64(12) || r["doubt"] != true {
		t.Errorf("Bola: %v", r)
	}
	if r := rows["Kelechi Umeh"]; r["absent"] != true || r["value"] != nil {
		t.Errorf("Kelechi: %v", r)
	}
	ds := rd["doubts"].([]any)
	if len(ds) != 2 {
		t.Fatalf("doubts: %v", ds)
	}
	over, name := ds[0].(map[string]any), ds[1].(map[string]any)
	if over["kind"] != "over_max" || over["title"] != "Bola Ade: 12?" || over["sub"] != "CA2 is out of 10 · heard “twelve”" ||
		fmt.Sprint(over["choices"]) != "[map[label:1.2 value:1.2] map[label:10 value:10]]" {
		t.Errorf("over max: %v", over)
	}
	ebube := rows["Ebube Eze"]["student_id"].(string)
	if name["kind"] != "name" || name["title"] != "“Chinedu”: not in JSS 1 A" || name["value"] != float64(6) || name["student_id"] != nil ||
		len(name["choices"].([]any)) != 3 || name["choices"].([]any)[2].(map[string]any)["value"] != "none" {
		t.Errorf("name: %v", name)
	}
	// Nothing names a student in what was sent to the speech service.
	mu.Lock()
	for _, pr := range prompts {
		if !strings.Contains(pr, "CA2") || !strings.Contains(pr, "JSS 1 A") || !strings.Contains(pr, "Mathematics") ||
			strings.Contains(pr, "Amina") || strings.Contains(pr, "Yusuf") || strings.Contains(pr, "Eze") {
			t.Errorf("prompt: %q", pr)
		}
	}
	mu.Unlock()
	// The allowance counts each part heard once.
	var n, secs int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), coalesce(sum(seconds), 0) FROM voice_answers_heard WHERE user_id = $1`, userID(t, tunde)).Scan(&n, &secs); err != nil || n != 2 || secs != 6 {
		t.Fatalf("allowance: %d parts, %d seconds, %v", n, secs, err)
	}
	if rd["seconds"] != float64(6) {
		t.Errorf("seconds: %v", rd["seconds"])
	}

	// Submit waits for the doubts.
	if code, out := tunde.do("POST", "/v1/schools/results/readings/"+id+"/submit", nil); code != 409 || out["code"] != "doubts" {
		t.Fatalf("submit with doubts: %d %v", code, out)
	}
	tunde.must(400, "POST", "/v1/schools/results/readings/"+id+"/doubts/"+over["id"].(string), map[string]any{"value": "12"})
	tunde.must(200, "POST", "/v1/schools/results/readings/"+id+"/doubts/"+over["id"].(string), map[string]any{"value": "1.2"})
	rd = tunde.must(200, "POST", "/v1/schools/results/readings/"+id+"/doubts/"+name["id"].(string), map[string]any{"value": ebube})
	if len(rd["doubts"].([]any)) != 0 || rd["can_submit"] != true || rd["scores"] != float64(4) {
		t.Fatalf("settled: %v", rd)
	}
	amina := rows["Amina Yusuf"]["student_id"].(string)
	tunde.must(400, "PUT", "/v1/schools/results/readings/"+id+"/rows/"+amina, map[string]any{"value": 11})
	rd = tunde.must(200, "PUT", "/v1/schools/results/readings/"+id+"/rows/"+amina, map[string]any{"value": 7.5})
	// The last heard is Kelechi Umeh, last in the register: no one after.
	if nx := rd["next_student_id"]; nx != nil {
		t.Errorf("next: %v", nx)
	}

	// In: only CA2, only those read.
	rd = tunde.must(200, "POST", "/v1/schools/results/readings/"+id+"/submit", nil)
	if rd["state"] != "submitted" || rd["upload_id"] == nil || rd["submitted_at"] == nil {
		t.Fatalf("submitted: %v", rd)
	}
	if got := scores("CA2"); got != "GCA/001=7.50 GCA/002=1.20 GCA/003=ABS GCA/004=6.00 GCA/005=5.00" {
		t.Fatalf("CA2 after: %s", got)
	}
	if got := scores("CA1"); got != "GCA/001=6.00 GCA/002=6.00 GCA/003=6.00 GCA/004=6.00 GCA/005=6.00" {
		t.Fatalf("CA1 untouched: %s", got)
	}
	cls = tunde.must(200, "GET", base, nil)
	up := cls["uploads"].([]any)[0].(map[string]any)
	if up["kind"] != "voice" || up["file_name"] != "CA2, read aloud" || up["reading_id"] != id || up["seconds"] != float64(6) ||
		up["students"] != float64(4) || fmt.Sprint(up["subjects"]) != "[Mathematics]" || up["id"] != rd["upload_id"] {
		t.Fatalf("the upload: %v", up)
	}
	if code, out := tunde.readingPart(t, id, 3, recording(4, "Dayo two")); code != 409 || out["code"] != "not_draft" {
		t.Fatalf("a part after submit: %d %v", code, out)
	}

	// Played.
	if code, hdr, body := tunde.getRaw(t, "/v1/schools/results/readings/"+id+"/parts/1/audio"); code != 200 || len(body) == 0 || !strings.HasPrefix(hdr.Get("Content-Type"), "audio/") {
		t.Fatalf("play: %d %v", code, hdr)
	}

	// The upload row (V4): Play and Undo for the reader and those who set
	// results up; neither for another of the class's teachers.
	uploadOf := func(c *client, reading string) map[string]any {
		t.Helper()
		for _, x := range c.must(200, "GET", base, nil)["uploads"].([]any) {
			if u := x.(map[string]any); u["kind"] == "voice" && u["reading_id"] == reading {
				return u
			}
		}
		t.Fatalf("no upload of reading %s", reading)
		return nil
	}
	if u := uploadOf(tunde, id); u["playable"] != true || u["can_undo"] != true {
		t.Fatalf("the reader's upload row: %v", u)
	}
	if u := uploadOf(owner, id); u["playable"] != true || u["can_undo"] != true {
		t.Fatalf("results staff's upload row: %v", u)
	}
	if u := uploadOf(musa, id); u["playable"] != false || u["can_undo"] != false {
		t.Fatalf("another teacher's upload row: %v", u)
	}
	// The subject no longer the reader's: Undo is not theirs (as Submit).
	teach := func(mathsTeacher *client) {
		t.Helper()
		owner.must(200, "PUT", "/v1/schools/results/classes/"+j1+"/subjects", map[string]any{"subjects": []any{
			map[string]any{"subject_id": maths, "teacher_user_id": userID(t, mathsTeacher).String()},
			map[string]any{"subject_id": eng, "teacher_user_id": userID(t, musa).String()}}})
	}
	teach(musa)
	if code, out := tunde.do("POST", "/v1/schools/results/readings/"+id+"/undo", nil); code != 403 || out["code"] != "not_yours" {
		t.Fatalf("undo once not the subject's teacher: %d %v", code, out)
	}
	if u := uploadOf(owner, id); u["can_undo"] != true {
		t.Fatalf("results staff may still undo: %v", u)
	}
	teach(tunde)

	// Undo: CA2 back as it was, as an edit.
	rd = tunde.must(200, "POST", "/v1/schools/results/readings/"+id+"/undo", nil)
	if rd["state"] != "undone" {
		t.Fatalf("undone: %v", rd)
	}
	if got := scores("CA2"); got != "GCA/001=5.00 GCA/002=5.00 GCA/003=5.00 GCA/004=5.00 GCA/005=5.00" {
		t.Fatalf("CA2 undone: %s", got)
	}
	if up := tunde.must(200, "GET", base, nil)["uploads"].([]any)[0].(map[string]any); up["kind"] != "edit" || up["note"] != "Read aloud undone" {
		t.Fatalf("undo's upload: %v", up)
	}

	// Read again, then a sheet over it: undo refused.
	again := tunde.must(200, "POST", base+"/readings", open)["id"].(string)
	if again == id {
		t.Fatal("a new draft after submitting")
	}
	tunde.readingPart(t, again, 1, recording(5, "Dayo Ojo nine"))
	tunde.must(200, "POST", "/v1/schools/results/readings/"+again+"/submit", nil)
	if got := scores("CA2"); !strings.HasSuffix(got, "GCA/005=9.00") || !strings.HasPrefix(got, "GCA/001=5.00") {
		t.Fatalf("CA2 read again: %s", got)
	}
	delete(req, "confirm")
	p = tunde.must(200, "POST", base+"/sheets", req)
	req["confirm"] = p["hash"]
	tunde.must(200, "POST", base+"/sheets", req)
	if code, out := tunde.do("POST", "/v1/schools/results/readings/"+again+"/undo", nil); code != 409 || out["code"] != "changed" {
		t.Fatalf("undo after a sheet: %d %v", code, out)
	}

	// One assessment read aloud is not a subject's results (7.1): English
	// waits, says what it has, no one missed its exam, and no one who
	// approves is told. Undone, it is as it was.
	engOf := func() (map[string]any, map[string]any) {
		t.Helper()
		c := musa.must(200, "GET", base, nil)
		for _, x := range c["subjects"].([]any) {
			if x := x.(map[string]any); x["subject_id"] == eng {
				return c, x
			}
		}
		t.Fatal("no English")
		return nil, nil
	}
	ready := func() (n int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE kind = 'school_results_ready'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	e1 := musa.must(200, "POST", base+"/readings", map[string]any{"subject_id": eng, "assessment": "CA1"})["id"].(string)
	musa.readingPart(t, e1, 1, recording(8, "Amina Yusuf eight, Bola Ade seven, Kelechi Umeh six, Ebube Eze five, Dayo Ojo four"))
	musa.must(200, "POST", "/v1/schools/results/readings/"+e1+"/submit", nil)
	if c, x := engOf(); c["state"] != "collecting" || x["in"] != false || ready() != 0 {
		t.Fatalf("English after CA1 alone: %v %v, told %d", c["state"], x, ready())
	}
	owner.must(409, "POST", base+"/approve", nil)
	st := fmt.Sprint(owner.must(200, "GET", base+"/students/"+amina, nil))
	if !strings.Contains(st, "exam_waiting:true") || strings.Contains(st, "missed_exam:true") {
		t.Fatalf("a student whose exam is not read yet: %s", st)
	}
	musa.must(200, "POST", "/v1/schools/results/readings/"+e1+"/undo", nil)
	if _, x := engOf(); x["in"] != false || x["assessments"].([]any)[0].(map[string]any)["in"] != float64(0) {
		t.Fatalf("English after undo: %v", x)
	}
	// Every assessment read: the class is ready to check, and those who
	// approve are told. The last one undone: they are told it is not.
	last := ""
	for i, a := range []string{"CA1", "CA2", "CA3", "Exam"} {
		last = musa.must(200, "POST", base+"/readings", map[string]any{"subject_id": eng, "assessment": a})["id"].(string)
		musa.readingPart(t, last, 1, recording(20+i, "Amina Yusuf eight, Bola Ade seven, Kelechi Umeh six, Ebube Eze five, Dayo Ojo four"))
		musa.must(200, "POST", "/v1/schools/results/readings/"+last+"/submit", nil)
	}
	if _, x := engOf(); x["in"] != true || ready() != 1 {
		t.Fatalf("English all read: %v, told %d", x, ready())
	}
	musa.must(200, "POST", "/v1/schools/results/readings/"+last+"/undo", nil)
	var title, body string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT title, body FROM notifications WHERE kind = 'school_results_ready' ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}
	if ready() != 2 || title != "JSS 1 A's results are not ready to check any more" || body != "Scores read aloud in English Language were taken back for First term 2026/2027. You are told again when every subject's scores are in." {
		t.Fatalf("told %d after the undo: %q %q", ready(), title, body)
	}

	// A draft discarded.
	d := tunde.must(200, "POST", base+"/readings", map[string]any{"subject_id": maths, "assessment": "CA3"})["id"].(string)
	tunde.readingPart(t, d, 1, recording(6, "Amina eight"))
	tunde.must(200, "POST", "/v1/schools/results/readings/"+d+"/submit", nil)
	d2 := tunde.must(200, "POST", base+"/readings", map[string]any{"subject_id": maths, "assessment": "Exam"})["id"].(string)
	if code, out := tunde.do("POST", "/v1/schools/results/readings/"+d2+"/submit", nil); code != 409 || out["code"] != "empty" {
		t.Fatalf("submit empty: %d %v", code, out)
	}
	tunde.readingPart(t, d2, 1, recording(7, "Bola forty"))
	tunde.must(204, "DELETE", "/v1/schools/results/readings/"+d2, nil)
	tunde.must(404, "GET", "/v1/schools/results/readings/"+d2, nil)

	// The keeping time: a part's sound past it is deleted by the sweep.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE school_reading_parts SET audio_until = now() - interval '1 minute' WHERE reading_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	_ = w.srv.WhatsAppTick(ctx)
	if code, _, _ := tunde.getRaw(t, "/v1/schools/results/readings/"+id+"/parts/1/audio"); code != 404 {
		t.Fatalf("played after the keeping time: %d", code)
	}
	if u := uploadOf(tunde, id); u["playable"] != false {
		t.Fatalf("Play after the keeping time: %v", u)
	}

	// Sheets closed: no reading opened.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO school_class_results (tenant_id, term_id, class_id, state, approved_by, approved_at)
		SELECT tenant_id, $1, id, 'approved', 'Head', now() FROM school_classes WHERE id = $2`, term, j1); err != nil {
		t.Fatal(err)
	}
	if code, out := tunde.do("POST", base+"/readings", map[string]any{"subject_id": maths, "assessment": "CA1"}); code != 409 || out["code"] != "locked" {
		t.Fatalf("locked: %d %v", code, out)
	}
}

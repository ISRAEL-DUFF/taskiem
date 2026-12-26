package api_test

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/schools"
)

// Results, step R7 (docs/spec/school-results.md 10): publishing tells each
// family once, the result or "see the bursar" while the school withholds
// and the student isn't cleared; what an approved class would tell them is
// shown before; a held result goes by itself when the student is cleared
// (an override, a payment counted); the family page's view carries a
// cleared child's result and the key to their card, and nothing of a held
// one's.
func TestSchoolResultsFamilies(t *testing.T) {
	w := newWorld(t)
	owner, ids, term, class := clearanceSchool(t, w)
	tenant := uuid.MustParse(tenantOf(t, owner))
	owner.must(200, "PUT", "/v1/schools/results/setup", map[string]any{
		"assessments": []any{map[string]any{"name": "CA", "max": 40}, map[string]any{"name": "Exam", "max": 60}},
		"scale":       []any{map[string]any{"from": 50, "to": 100, "grade": "P", "word": "Pass"}, map[string]any{"from": 0, "to": 49, "grade": "F", "word": "Fail"}},
		"pass_mark":   50, "ratings": []any{}, "show_positions": true, "ties": "skip", "missed_exam": "absent", "withhold": true,
	})
	head := addMember(t, w, owner, "adeyemi", "head_teacher")
	teacher := addMember(t, w, owner, "kemi", "viewer")
	maths := owner.must(201, "POST", "/v1/schools/results/subjects", map[string]any{"name": "Mathematics"})["id"].(string)
	owner.must(200, "PUT", "/v1/schools/results/classes/"+class+"/subjects", map[string]any{"subjects": []any{
		map[string]any{"subject_id": maths, "teacher_user_id": userID(t, teacher).String()}}})
	base := "/v1/schools/results/terms/" + term + "/classes/" + class
	req := map[string]any{"file_name": "jss1a.csv", "file": []byte("Admission no.,Name,Mathematics CA (40),Mathematics Exam (60)\nGCA/001,Ebube,35,50\nGCA/002,Chidi,20,25\nGCA/003,Tolu,30,40\n"), "subject_id": maths}
	p := owner.must(200, "POST", base+"/sheets", req)
	req["confirm"] = p["hash"]
	owner.must(200, "POST", base+"/sheets", req)
	head.must(200, "POST", base+"/approve", nil)

	// Before publishing: what it would tell families.
	c := head.must(200, "GET", base, nil)
	if fp, ok := c["families_plan"].(map[string]any); !ok || fp["withhold"] != true || fp["get"] != float64(1) || fp["held"] != float64(2) || fp["nobody"] != float64(0) || c["families"] != nil {
		t.Fatalf("families plan: %v %v", c["families_plan"], c["families"])
	}

	// Published: Ebube (paid) is sent the result; Chidi and Tolu are held.
	head.must(200, "POST", base+"/publish", nil)
	c = owner.must(200, "GET", base, nil)
	fam := c["families"].(map[string]any)
	if fam["sent"] != float64(1) || fam["held"] != float64(2) || fam["released"] != float64(0) || fam["nobody"] != float64(0) || len(fam["rows"].([]any)) != 2 || c["families_plan"] != nil {
		t.Fatalf("families told: %v", fam)
	}
	for _, r := range fam["rows"].([]any) {
		x := r.(map[string]any)
		if x["state"] != "held" || x["reason"] != "balance" || x["channels"].(map[string]any)["sms"] != float64(1) {
			t.Fatalf("a held row: %v", x)
		}
		if x["name"] == "Chidi Eze" && x["balance_kobo"] != float64(6_000_000) {
			t.Fatalf("Chidi's balance: %v", x)
		}
	}
	st := owner.must(200, "GET", base+"/students/"+ids["GCA/002"], nil)
	if f := st["family"].(map[string]any); f["state"] != "held" || f["balance_kobo"] != float64(6_000_000) {
		t.Fatalf("a held student's family: %v", f)
	}
	if f := owner.must(200, "GET", base+"/students/"+ids["GCA/001"], nil)["family"].(map[string]any); f["state"] != "sent" || f["balance_kobo"] != nil {
		t.Fatalf("a sent student's family: %v", f)
	}
	if n := familyMessages(t, w, tenant, "result"); n != 3 {
		t.Fatalf("%d result messages, want 3", n)
	}
	// Publishing again tells nobody twice.
	if n := familyMessages(t, w, tenant, "result"); n != 3 {
		t.Fatalf("%d result messages", n)
	}

	// The family page (Ebube and Chidi share a family): Ebube's result with
	// its card's key; Chidi's held, with nothing of it.
	svc := w.srv.Invoices
	rec := &schools.Schools{Pool: w.env.DB.App, Vault: w.env.Vault, Invoices: svc}
	view := familyViewOf(t, w, rec, tenant, ids["GCA/001"])
	eb, ch := view.Results[ids["GCA/001"]], view.Results[ids["GCA/002"]]
	if len(eb) != 1 || eb[0].Held || eb[0].Key == "" || eb[0].Average == nil || eb[0].Term != "First term 2026/2027" || eb[0].Class != "JSS 1 A" || eb[0].Position != 1 || eb[0].Of != 3 {
		t.Fatalf("Ebube's result in the view: %+v", eb)
	}
	if len(ch) != 1 || !ch[0].Held || ch[0].Key != "" || ch[0].Average != nil || ch[0].CardID != uuid.Nil || ch[0].Position != 0 {
		t.Fatalf("Chidi's held result in the view: %+v", ch)
	}
	// The card's family copy opens with the view's key, and is a PDF.
	var sealed []byte
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT family_pdf FROM school_report_cards WHERE id = $1`, eb[0].CardID).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if pdf, err := schools.OpenFamilyPDF(eb[0].CardID, eb[0].Key, sealed); err != nil || string(pdf[:5]) != "%PDF-" {
		t.Fatalf("the family copy: %v", err)
	}
	if _, err := schools.OpenFamilyPDF(eb[0].CardID, base64.RawURLEncoding.EncodeToString(make([]byte, 32)), sealed); err == nil {
		t.Fatal("the family copy opens with another key")
	}

	// Tolu is cleared by an override: the result goes by itself.
	owner.must(201, "POST", "/v1/schools/students/GCA%2F003/clearance-override", map[string]any{"reason": "Scholarship pending"})
	// Chidi's balance is paid: so does his.
	owner.must(201, "POST", "/v1/schools/payments", map[string]any{"student": "GCA/002", "amount_kobo": 6_000_000, "how": "cash"}, "Idempotency-Key", "pay-3")
	fam = owner.must(200, "GET", base, nil)["families"].(map[string]any)
	if fam["sent"] != float64(1) || fam["held"] != float64(0) || fam["released"] != float64(2) {
		t.Fatalf("after clearing: %v", fam)
	}
	reasons := map[string]string{}
	for _, r := range fam["rows"].([]any) {
		x := r.(map[string]any)
		reasons[x["name"].(string)] = x["released_reason"].(string)
		if x["released_at"] == nil || x["balance_kobo"] != nil {
			t.Fatalf("a released row: %v", x)
		}
	}
	if reasons["Tolu Ade"] != "override" || reasons["Chidi Eze"] != "paid" {
		t.Fatalf("released why: %v", reasons)
	}
	if n := familyMessages(t, w, tenant, "result"); n != 5 {
		t.Fatalf("%d result messages after releasing, want 5", n)
	}
	// Nothing more to release, and the check says so.
	if got := owner.must(200, "POST", "/v1/schools/chasing/check", nil); got["results_released"] != float64(0) {
		t.Fatalf("the check: %v", got)
	}
	view = familyViewOf(t, w, rec, tenant, ids["GCA/002"])
	if ch := view.Results[ids["GCA/002"]]; len(ch) != 1 || ch[0].Held || ch[0].Key == "" || ch[0].Average == nil {
		t.Fatalf("Chidi's released result in the view: %+v", ch)
	}
	// Withdrawing the override takes nothing back: Tolu's family has it.
	if f := owner.must(200, "GET", base+"/students/"+ids["GCA/003"], nil)["family"].(map[string]any); f["state"] != "released" {
		t.Fatalf("Tolu's family: %v", f)
	}
	// A family nobody reached (say, no phone then) is told again by the
	// hourly check once someone can be, and only once a day.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE school_result_notices SET nobody = true, channels = '{}' WHERE student_id = $1`, ids["GCA/003"]); err != nil {
		t.Fatal(err)
	}
	if got := owner.must(200, "POST", "/v1/schools/chasing/check", nil); got["results_retold"] != float64(1) {
		var tr int
		var nb bool
		_ = w.env.DB.Admin.QueryRow(context.Background(), `SELECT tries, nobody FROM school_result_notices WHERE student_id = $1`, ids["GCA/003"]).Scan(&tr, &nb)
		t.Fatalf("the check told again: %v (%d %v)", got, tr, nb)
	}
	if n := familyMessages(t, w, tenant, "result"); n != 6 {
		t.Fatalf("%d result messages after telling again, want 6", n)
	}
	var tries int
	var nobody bool
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT tries, nobody FROM school_result_notices WHERE student_id = $1`, ids["GCA/003"]).Scan(&tries, &nobody); err != nil || tries != 1 || nobody {
		t.Fatalf("after telling again: %d tries, nobody %v, %v", tries, nobody, err)
	}
	if got := owner.must(200, "POST", "/v1/schools/chasing/check", nil); got["results_retold"] != float64(0) {
		t.Fatalf("told again twice: %v", got)
	}
}

// familyMessages counts the messages of a purpose sent a school's families.
func familyMessages(t *testing.T, w *world, tenant uuid.UUID, purpose string) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM school_family_messages WHERE tenant_id = $1 AND purpose = $2`, tenant, purpose).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// familyViewOf mints a link to a student's family's page and opens its view.
func familyViewOf(t *testing.T, w *world, s *schools.Schools, tenant uuid.UUID, student string) schools.FamilyView {
	t.Helper()
	var family uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT family_id FROM school_students WHERE id = $1`, student).Scan(&family); err != nil {
		t.Fatal(err)
	}
	var v schools.FamilyView
	if err := s.In(context.Background(), tenant, func(tx pgx.Tx) error {
		l, err := s.MintFamilyLink(context.Background(), tx, tenant, family, "test", "test")
		if err != nil {
			return err
		}
		var sealed []byte
		if err := tx.QueryRow(context.Background(), `SELECT view FROM school_family_links WHERE id = $1`, l.ID).Scan(&sealed); err != nil {
			return err
		}
		v, err = schools.OpenFamilyView(l.Token, l.ID, sealed)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return v
}

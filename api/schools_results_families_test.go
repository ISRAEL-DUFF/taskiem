package api_test

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/publicweb"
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
	if fp, ok := c["families_plan"].(map[string]any); !ok || fp["withhold"] != true || fp["get"] != float64(1) || fp["held"] != float64(2) || fp["nobody"] != float64(0) || fp["families"] != float64(2) || c["families"] != nil {
		t.Fatalf("families plan: %v %v", c["families_plan"], c["families"])
	}
	// Two families, not three: Ebube and Chidi share one.
	if l := head.must(200, "GET", "/v1/schools/results/classes?term="+term, nil); l["may_publish"] != true || l["publish_families"] != float64(2) {
		t.Fatalf("publishing every approved class: %v %v", l["may_publish"], l["publish_families"])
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

	// What turning "hold until fees are cleared" off would send.
	if h := owner.must(200, "GET", "/v1/schools/results/setup", nil)["held"].(map[string]any); h["results"] != float64(2) || h["families"] != float64(2) || h["unreached"] != float64(0) {
		t.Fatalf("held now: %v", h)
	}

	// These cards were made without the key their codes are checked with,
	// as the app made them once: the public check does not find them until
	// the hourly check has made their hashes again from their own codes.
	pub := w.env.DB.PublicPool(t, 1)
	cardKey, err := schools.CardKey([]byte("a public key of 32 bytes or more"))
	if err != nil {
		t.Fatal(err)
	}
	found := func(student string) bool {
		t.Helper()
		code := owner.must(200, "GET", base+"/students/"+student, nil)["cards"].([]any)[0].(map[string]any)["code"].(string)
		norm, ok := schools.CardCode(code)
		if !ok {
			t.Fatalf("a card's code %q", code)
		}
		_, ok, err := publicweb.DBReportCards(pub)(context.Background(), schools.CardCodeHash(cardKey, norm))
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if found(ids["GCA/001"]) {
		t.Fatal("a card made without the key is found with it")
	}
	w.srv.SchoolCardKey = cardKey
	if got := owner.must(200, "POST", "/v1/schools/chasing/check", nil); got["cards_keyed"] != float64(3) {
		t.Fatalf("the cards put right: %v", got)
	}
	if !found(ids["GCA/001"]) || !found(ids["GCA/002"]) {
		t.Fatal("a card put right is not found")
	}
	if got := owner.must(200, "POST", "/v1/schools/chasing/check", nil); got["cards_keyed"] != float64(0) {
		t.Fatalf("the cards put right twice: %v", got)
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

	// Links sent now, opened after what follows.
	pages := publicweb.DBFamilies{Pool: pub}
	since := func(token, student string) publicweb.FamilyResultNow {
		t.Helper()
		list, err := pages.Results(context.Background(), schools.FamilyTokenHash(token))
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range list {
			if x.Student.String() == student {
				return x
			}
		}
		t.Fatalf("no result of %s in %+v", student, list)
		return publicweb.FamilyResultNow{}
	}
	older, _ := familyLinkOf(t, w, rec, tenant, ids["GCA/002"])
	if x := since(older, ids["GCA/002"]); x.State != "held" || x.Card != nil {
		t.Fatalf("a held result as it is now: %+v", x)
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
	// Only fees paid are thanked for: an override says what is still owed is
	// on the page.
	texts := familyTexts(t, w, rec, tenant, "result")
	if tolu := texts[len(texts)-2]; !strings.Contains(tolu, "The school has released Tolu") || !strings.Contains(tolu, "any fees still owed") || strings.Contains(tolu, "cleared") {
		t.Fatalf("released by an override: %q", tolu)
	}
	if chidi := texts[len(texts)-1]; !strings.Contains(chidi, "fees are cleared, thank you") {
		t.Fatalf("released by paying: %q", chidi)
	}
	if x := since(older, ids["GCA/002"]); x.State != "released" || x.Card == nil {
		t.Fatalf("a released result as it is now: %+v", x)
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

	// A correction is looked at first (nothing changes), then approved: only
	// the family whose own child's result it changes is messaged, and both
	// the one deciding and the one who asked are told how many.
	type effect struct{ cards, families, unreached float64 }
	correct := func(admission string, ca, exam int, want effect, words string) {
		t.Helper()
		path := "/v1/schools/results/terms/" + term + "/corrections"
		ask := map[string]any{"kind": "score", "student_id": ids[admission], "subject_id": maths, "scores": []any{ca, exam}, "reason": "The script says so"}
		ask["confirm"] = owner.must(200, "POST", path, ask)["hash"]
		id := owner.must(200, "POST", path, ask)["correction"].(map[string]any)["id"].(string)
		// One correction of a score at a time.
		delete(ask, "confirm")
		ask["scores"] = []any{1, 1}
		if got := owner.must(409, "POST", path, ask); !strings.Contains(got["error"].(string), "is waiting already") {
			t.Fatalf("a second correction of one score: %v", got)
		}
		// As on another day: a phone takes only so many messages a day.
		if _, err := w.env.DB.Admin.Exec(context.Background(), `DELETE FROM platform_message_recipients`); err != nil {
			t.Fatal(err)
		}
		was := familyMessages(t, w, tenant, "result")
		same := func(x map[string]any, state string) {
			t.Helper()
			e, _ := x["effect"].(map[string]any)
			if x["state"] != state || e == nil || e["cards"] != want.cards || e["families"] != want.families || e["unreached"] != want.unreached {
				t.Fatalf("%s: %v %v, want %+v", admission, x["state"], x["effect"], want)
			}
		}
		same(head.must(200, "POST", "/v1/schools/results/corrections/"+id, map[string]any{"decision": "check"}), "waiting")
		if n := familyMessages(t, w, tenant, "result"); n != was {
			t.Fatalf("checking a correction sent %d messages", n-was)
		}
		same(head.must(200, "POST", "/v1/schools/results/corrections/"+id, map[string]any{"decision": "approve"}), "approved")
		if n := familyMessages(t, w, tenant, "result"); n != was+int(want.families) {
			t.Fatalf("%s: %d messages, want %v", admission, n-was, want.families)
		}
		var body string
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT body FROM notifications WHERE tenant_id = $1 AND kind = 'school_results_correction_decided' ORDER BY created_at DESC LIMIT 1`, tenant).Scan(&body); err != nil || !strings.Contains(body, words) {
			t.Fatalf("the asker's notice: %q %v", body, err)
		}
	}
	older, _ = familyLinkOf(t, w, rec, tenant, ids["GCA/002"])
	held := since(older, ids["GCA/002"]).Card
	correct("GCA/002", 20, 30, effect{1, 1, 0}, "1 new report card was made and 1 family was messaged.")
	if texts = familyTexts(t, w, rec, tenant, "result"); !strings.Contains(texts[len(texts)-1], "Chidi") {
		t.Fatalf("told of the correction: %q", texts[len(texts)-1])
	}
	// The link sent before it no longer matches the card there is now, and
	// the new card is found by its code at once.
	if x := since(older, ids["GCA/002"]); x.Card == nil || *x.Card == *held {
		t.Fatalf("a corrected result as it is now: %+v", x)
	}
	if !found(ids["GCA/002"]) {
		t.Fatal("a card made with the key is not found")
	}
	// Tolu goes past Ebube, whose place changes: both families.
	correct("GCA/003", 30, 60, effect{2, 2, 0}, "2 new report cards were made and 2 families were messaged.")
	// Tolu's family can't be reached: it is recorded so, and told of the
	// correction, not of the result it has, once it can be.
	var toluGuardian, toluFamily string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT g.id, g.family_id FROM school_guardians g JOIN school_students s ON s.family_id = g.family_id WHERE s.id = $1`, ids["GCA/003"]).Scan(&toluGuardian, &toluFamily); err != nil {
		t.Fatal(err)
	}
	move := func(family string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE school_guardians SET family_id = $2 WHERE id = $1`, toluGuardian, family); err != nil {
			t.Fatal(err)
		}
	}
	var other string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT family_id FROM school_students WHERE id = $1`, ids["GCA/001"]).Scan(&other); err != nil {
		t.Fatal(err)
	}
	move(other)
	correct("GCA/003", 30, 58, effect{1, 0, 1}, "no family was messaged; 1 family could not be reached.")
	tolu := func() map[string]any {
		return owner.must(200, "GET", base+"/students/"+ids["GCA/003"], nil)["family"].(map[string]any)
	}
	if f := tolu(); f["nobody"] != true || f["correction_untold"] != true || f["no_phone"] != true {
		t.Fatalf("a correction nobody was told of: %v", f)
	}
	move(toluFamily)
	if f := tolu(); f["nobody"] != true || f["no_phone"] != false {
		t.Fatalf("a phone since: %v", f)
	}
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE school_result_notices SET retried_at = now() - interval '25 hours' WHERE student_id = $1`, ids["GCA/003"]); err != nil {
		t.Fatal(err)
	}
	if got := owner.must(200, "POST", "/v1/schools/chasing/check", nil); got["results_retold"] != float64(1) {
		t.Fatalf("a correction told again: %v", got)
	}
	if texts = familyTexts(t, w, rec, tenant, "result"); !strings.Contains(texts[len(texts)-1], "corrected") || !strings.Contains(texts[len(texts)-1], "Tolu") {
		t.Fatalf("a correction told again: %q", texts[len(texts)-1])
	}
	if f := tolu(); f["nobody"] != false || f["correction_untold"] != false {
		t.Fatalf("a correction told since: %v", f)
	}
}

// familyTexts are the messages of a purpose sent a school's families,
// oldest first.
func familyTexts(t *testing.T, w *world, s *schools.Schools, tenant uuid.UUID, purpose string) []string {
	t.Helper()
	var out []string
	if err := s.In(context.Background(), tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(context.Background(), `SELECT text FROM school_family_messages WHERE tenant_id = $1 AND purpose = $2 ORDER BY created_at, xmin::text::bigint, ctid`, tenant, purpose)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
		if err != nil {
			return err
		}
		for _, env := range list {
			v, err := w.env.Vault.OpenTx(context.Background(), tx, tenant, env)
			if err != nil {
				return err
			}
			m, _ := v.(map[string]any)
			text, _ := m["text"].(string)
			out = append(out, text)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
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
	_, v := familyLinkOf(t, w, s, tenant, student)
	return v
}

// familyLinkOf mints a link to a student's family's page: its token and
// its view.
func familyLinkOf(t *testing.T, w *world, s *schools.Schools, tenant uuid.UUID, student string) (string, schools.FamilyView) {
	t.Helper()
	var token string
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
		token = l.Token
		var sealed []byte
		if err := tx.QueryRow(context.Background(), `SELECT view FROM school_family_links WHERE id = $1`, l.ID).Scan(&sealed); err != nil {
			return err
		}
		v, err = schools.OpenFamilyView(l.Token, l.ID, sealed)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return token, v
}

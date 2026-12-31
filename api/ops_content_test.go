package api_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/content"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/workbook"
	"github.com/israel-duff/taskiem/templates"
)

// contentWorld is opsWorld with what staff set for everyone watched, and put
// back after: it is the process's, not one server's.
func contentWorld(t *testing.T) *world {
	t.Helper()
	w := opsWorld(t)
	w.srv.Content = &content.Watch{Pool: w.env.Store.Pool}
	t.Cleanup(func() {
		templates.Hide(nil)
		if _, err := lang.Use(nil); err != nil {
			t.Error(err)
		}
	})
	return w
}

func recorded(t *testing.T, w *world, action string) {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = $1`, action).Scan(&n); err != nil || n != 1 {
		t.Errorf("%s is recorded %d times (%v)", action, n, err)
	}
}

func page(t *testing.T, url string) (int, string, string) {
	t.Helper()
	cl := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := cl.Get(url) //nolint:noctx // a test server's own page
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(b), res.Header.Get("Location")
}

// filled is a downloaded sheet with some of its rows answered.
func filled(t *testing.T, file []byte, answers map[string][2]string) string {
	t.Helper()
	recs, err := datatables.ReadRawFile("xlsx", file, 9000)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]workbook.Cell
	for _, rec := range recs {
		row := make([]workbook.Cell, 7)
		for i, c := range rec {
			row[i].Text = c
		}
		if a, ok := answers[row[0].Text]; ok {
			row[4].Text, row[5].Text = a[0], a[1]
		}
		rows = append(rows, row)
	}
	b, err := workbook.Write(workbook.Sheet{Name: "x", Rows: rows})
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func TestANativeSpeakersSheetIsLoadedAndTakenBack(t *testing.T) {
	w := contentWorld(t)
	con, ck := enrolOperator(t, w, "con@taskiem.test", ops.Content)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	sup.must(403, "GET", "/v1/ops/translations", nil)
	sup.must(403, "GET", "/v1/ops/translations/yo/sheet.xlsx", nil)

	yoruba := func() map[string]any {
		t.Helper()
		for _, l := range con.must(200, "GET", "/v1/ops/translations", nil)["languages"].([]any) {
			if l := l.(map[string]any); l["tag"] == "yo" {
				return l
			}
		}
		t.Fatal("no Yoruba")
		return nil
	}
	start := yoruba()
	if start["name"] != "Yoruba" || start["texts"].(float64) < 3000 || start["lists"].(float64) < 50 {
		t.Fatalf("Yoruba: %v", start)
	}
	con.must(404, "GET", "/v1/ops/translations/en/sheet.xlsx", nil)
	con.must(404, "GET", "/v1/ops/translations/fr/sheet.xlsx", nil)
	res, err := con.http.Get(con.base + "/v1/ops/translations/yo/sheet.xlsx") //nolint:noctx // a test server
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(res.Body)
	if _ = res.Body.Close(); err != nil || res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Disposition"), "Yoruba to check") {
		t.Fatalf("the sheet: %d %v (%v)", res.StatusCode, res.Header, err)
	}
	sheet := filled(t, raw, map[string][2]string{"lang.switched": {"yes", ""}, "button.undo": {"no", "Dá a padà"}, "button.cancel": {"no", ""}, "button.approve": {"", "Ọ̀rọ̀ tó gùn jù fún bọ́tìnì"}})
	read := con.must(200, "POST", "/v1/ops/translations/yo/check", map[string]any{"name": "yo.xlsx", "file": sheet})
	if read["agreed"] != 1.0 || read["better"] != 1.0 || len(read["not_right"].([]any)) != 1 || len(read["faults"].([]any)) != 1 {
		t.Fatalf("read %v", read)
	}
	if got := yoruba(); got["reviewed"] != start["reviewed"] {
		t.Error("looking at a sheet loaded it")
	}
	before := lang.Default().Text(lang.YO, "button.undo")
	load := func(want int, tag, file, who string) {
		t.Helper()
		con.must(want, "POST", "/v1/ops/translations/"+tag+"/load", map[string]any{"name": `C:\x\yo.xlsx`, "file": file, "reviewer": who, "step_up": con.stepUp(ck, "ops.translation.load", tag)})
	}
	load(422, "yo", sheet, " ")
	load(422, "yo", "", "Mrs Adeyemi")
	load(422, "ha", sheet, "Mrs Adeyemi") // another language's sheet
	con.must(403, "POST", "/v1/ops/translations/yo/load", map[string]any{"name": "yo.xlsx", "file": sheet, "reviewer": "Mrs Adeyemi"})
	load(200, "yo", sheet, "Mrs  Adeyemi")
	if got := lang.Default().Text(lang.YO, "button.undo"); got != "Dá a padà" {
		t.Errorf("said %q", got)
	}
	if got := yoruba(); got["reviewed"].(float64) != start["reviewed"].(float64)+2 {
		t.Errorf("reviewed %v, was %v", got["reviewed"], start["reviewed"])
	}
	one := con.must(200, "GET", "/v1/ops/translations", nil)["loads"].([]any)[0].(map[string]any)
	if one["reviewer"] != "Mrs Adeyemi" || one["file"] != "yo.xlsx" || one["agreed"] != 1.0 || one["better"] != 1.0 {
		t.Errorf("the load: %v", one)
	}
	recorded(t, w, "ops.translation.load")

	// The English changes in a release after: what no longer fits is left out,
	// and the log says so.
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE translation_entries SET english = 'before' WHERE id = 'button.undo'`); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if err := (&content.Watch{Pool: w.env.Store.Pool, Log: slog.New(slog.NewTextHandler(&log, nil))}).Look(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := log.String(); !strings.Contains(got, "count=1") || !strings.Contains(got, "yo button.undo: its English changed") {
		t.Errorf("the log says %q", got)
	}

	id := one["id"].(string)
	undo := func(want int) {
		t.Helper()
		con.must(want, "POST", "/v1/ops/translations/loads/"+id+"/undo", map[string]any{"reason": "Wrong file", "step_up": con.stepUp(ck, "ops.translation.undo", id)})
	}
	undo(204)
	undo(409)
	if got := lang.Default().Text(lang.YO, "button.undo"); got != before {
		t.Errorf("after it was taken back: %q, was %q", got, before)
	}
	if got := yoruba(); got["reviewed"] != start["reviewed"] {
		t.Errorf("reviewed %v after, was %v", got["reviewed"], start["reviewed"])
	}
}

func TestABrokenReadyWorkflowIsTakenDown(t *testing.T) {
	w := contentWorld(t)
	eng, ek := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	ada := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	const id = "daily-reminder"
	start := func(want int) map[string]any {
		t.Helper()
		return ada.must(want, "POST", "/v1/templates/"+id+"/instantiate", map[string]any{"name": "Remind us", "params": map[string]any{"message": "Open the shop"}})
	}
	start(201)
	one := func() map[string]any {
		t.Helper()
		for _, x := range eng.must(200, "GET", "/v1/ops/workflow-templates", nil)["templates"].([]any) {
			if x := x.(map[string]any); x["id"] == id {
				return x
			}
		}
		t.Fatal("it is not listed")
		return nil
	}
	if o := one(); o["workflows"] != 1.0 || o["businesses"] != 1.0 || o["lately"] != 1.0 || o["live"] != 0.0 || o["runs"] != 0.0 || o["hidden"] != nil {
		t.Errorf("used %v", o)
	}
	set := func(want int, how, id string) {
		t.Helper()
		eng.must(want, "POST", "/v1/ops/workflow-templates/"+id+"/"+how, map[string]any{"reason": "It sends twice", "step_up": eng.stepUp(ek, "ops.workflow_template."+how, id)})
	}
	set(404, "hide", "no-such")
	set(409, "show", id)
	set(204, "hide", id)
	set(409, "hide", id)
	recorded(t, w, "ops.workflow_template.hide")
	if o := one(); o["hidden"] == nil || o["hidden"].(map[string]any)["reason"] != "It sends twice" {
		t.Errorf("taken down: %v", o)
	}
	if out := start(409); !strings.Contains(fmt.Sprint(out["error"]), "down for now") {
		t.Errorf("starting from it says %v", out)
	}
	ada.must(409, "GET", "/v1/templates/"+id, nil)
	if list := ada.raw(t, "GET", "/v1/templates"); strings.Contains(list, `"`+id+`"`) {
		t.Error("it is still offered")
	}
	for _, m := range templates.Default().Match("remind my team every day in the morning, daily reminder", 0) {
		if m.Template.ID == id {
			t.Error("the assistant still suggests it")
		}
	}
	set(204, "show", id)
	start(201)
}

func TestTermsArePublishedByTwoFromADay(t *testing.T) {
	ctx := context.Background()
	w := contentWorld(t)
	w.srv.PublicURL = "https://app.taskiem.test"
	w.srv.Terms = testTerms
	con, _ := enrolOperator(t, w, "con@taskiem.test", ops.Content)
	boss, bk := enrolOperator(t, w, "boss@taskiem.test", ops.Owner)
	two, tk := enrolOperator(t, w, "two@taskiem.test", ops.Owner)
	con.must(403, "GET", "/v1/ops/legal", nil)
	if code, _, to := page(t, w.base+"/terms"); code != 302 || to != testTerms.URL {
		t.Errorf("before anything is published: %d %q", code, to)
	}
	words := "## Who we are\r\n\r\nTaskiem runs **your** work.\n\n<script>alert(1)</script>\n\n[bad](javascript:alert(1)) [good](https://taskiem.test)\n\n" + strings.Repeat("You agree to be fair. ", 20)
	text := func(day string) map[string]any { return map[string]any{"starts_on": day, "words": words} }
	boss.askTo(bk, 409, "legal.publish", "terms", "New", text(inDays(1)))
	boss.askTo(bk, 409, "legal.publish", "terms", "New", text(inDays(400)))
	boss.askTo(bk, 400, "legal.publish", "cookies", "New", text(inDays(3)))
	boss.askTo(bk, 400, "legal.publish", "terms", "New", map[string]any{"starts_on": inDays(3), "words": "Too short"})
	q := boss.askTo(bk, 201, "legal.publish", "terms", "The lawyer's text", text(inDays(3)))
	two.decide(tk, 200, q, "approve", "")
	boss.askTo(bk, 409, "legal.publish", "terms", "Same day", text(inDays(3)))
	p := boss.askTo(bk, 201, "legal.publish", "privacy", "The lawyer's text", text(inDays(4)))
	two.decide(tk, 200, p, "approve", "")

	texts := func() []any { return boss.must(200, "GET", "/v1/ops/legal", nil)["texts"].([]any) }
	if n := len(texts()); n != 2 {
		t.Fatalf("%d texts", n)
	}
	// Nothing before the day; then the page, and what people agree to.
	if code, _, _ := page(t, w.base+"/terms?version="+inDays(3)); code != 404 {
		t.Errorf("read before its day: %d", code)
	}
	now := func() map[string]any { return boss.must(200, "GET", "/v1/ops/legal", nil)["now"].(map[string]any) }
	start := func(document string, days int) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE legal_texts SET starts_on = $2 WHERE document = $1 AND withdrawn_at IS NULL`, document, inDays(days)); err != nil {
			t.Fatal(err)
		}
		if err := w.srv.Content.Look(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// Signed up before: in a new text's first hour a sign-up names its versions.
	ada := w.tenant(t, "Ada Stores", "ada@stores.test")
	start("terms", -1)
	if n := now(); n["terms"] != testTerms.Version || n["url"] != testTerms.URL {
		t.Errorf("only one is published, and people are asked for %v", n)
	}
	start("privacy", 0)
	if n := now(); n["terms"] != inDays(-1) || n["privacy"] != inDays(0) || n["url"] != "https://app.taskiem.test/terms" {
		t.Errorf("both are, and people are asked for %v", n)
	}
	// They came into force today: an answer that names no versions may be to
	// the ones before.
	if st, out := ada.do("POST", "/v1/me/terms", map[string]any{"accept": true}); st != 409 || out["terms_changed"] != true {
		t.Errorf("no versions, on the day: %d %v", st, out)
	}
	ada.must(200, "POST", "/v1/me/terms", map[string]any{"accept": true, "terms_version": inDays(-1), "privacy_version": inDays(0)})
	code, html, _ := page(t, w.base+"/terms")
	if code != 200 || !strings.Contains(html, "<h2>Who we are</h2>") || !strings.Contains(html, "<strong>your</strong>") || !strings.Contains(html, `href="/privacy"`) ||
		strings.Contains(html, "<script") || strings.Contains(html, "javascript:") {
		t.Errorf("the page: %d\n%s", code, html)
	}

	// The next is asked for, and one Owner takes it back before it starts.
	q = boss.askTo(bk, 201, "legal.publish", "terms", "Clearer", text(inDays(5)))
	two.decide(tk, 200, q, "approve", "")
	var next, old string
	for _, x := range texts() {
		if x := x.(map[string]any); x["starts_on"] == inDays(5) {
			next = x["id"].(string)
		} else if x["document"] == "terms" {
			old = x["id"].(string)
		}
	}
	back := func(want int, id string) {
		t.Helper()
		two.must(want, "POST", "/v1/ops/legal/"+id+"/withdraw", map[string]any{"reason": "A mistake in it", "step_up": two.stepUp(tk, "ops.legal.withdraw", id)})
	}
	back(409, old)
	back(204, next)
	back(409, next)
	recorded(t, w, "ops.legal.withdraw")
	// The record has which, and never the whole text.
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%be fair%'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d records hold the text (%v)", n, err)
	}
	if w.srv.Content = nil; now()["terms"] != testTerms.Version {
		t.Error("without a watch, what the server was set up with")
	}
}

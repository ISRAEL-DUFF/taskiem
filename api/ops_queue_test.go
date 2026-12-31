package api_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// A queue is read a page at a time however long it is, says what is late and
// who has what, and keeps the staff's notes on a thing as long as the thing.
func TestOpsReviewQueues(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	mail := mailWorld(t, w)
	owner := w.tenant(t, "Busy Shop", "busy@shop.test")
	biz := tenantOf(t, owner)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", "moderator")
	two, tk := enrolOperator(t, w, "two@taskiem.test", "moderator")
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", "support")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// More than the 200 the lists stopped at.
	exec(`INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, ip_hash, created_at)
		SELECT gen_random_uuid(), $1, 'form', gen_random_uuid(), 'scam', sha256(n::text::bytea), now() - (n || ' hours')::interval FROM generate_series(1, 210) n`, biz)

	page := func(c *opsClient, query string) ([]any, bool) {
		t.Helper()
		out := c.must(200, "GET", "/v1/ops/reports?"+query, nil)
		return out["reports"].([]any), out["more"].(bool)
	}
	first, more := page(mod, "")
	if len(first) != 50 || !more || first[0].(map[string]any)["late"] != true {
		t.Fatalf("the first page: %d, more %v", len(first), more)
	}
	last, more := page(mod, "page=5")
	if len(last) != 10 || more {
		t.Fatalf("the last page: %d, more %v", len(last), more)
	}
	if a, b := first[0].(map[string]any)["created_at"].(string), last[9].(map[string]any)["created_at"].(string); a >= b {
		t.Errorf("what waits is not the oldest first: %s, %s", a, b)
	}
	for _, n := range mod.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
		if n := n.(map[string]any); n["key"] == "page_reports" && (n["count"] != float64(210) || n["more"] != false || n["oldest"] == nil) {
			t.Errorf("Home counts them: %v", n)
		}
	}

	id := last[9].(map[string]any)["id"].(string)
	at := "/v1/ops/review-work/page/" + id
	do := func(c *opsClient, want int, action string) map[string]any {
		t.Helper()
		k := mk
		if c == two {
			k = tk
		}
		return c.must(want, "POST", at+"/"+action, map[string]any{"step_up": c.stepUp(k, "ops.review."+action, "page/"+id)})
	}
	sup.must(403, "GET", at, nil)
	mod.must(404, "GET", "/v1/ops/review-work/else/"+id, nil)
	mod.must(403, "POST", at+"/take", map[string]any{})
	do(mod, 409, "leave")
	do(mod, 204, "take")
	if l, _ := page(mod, "who=mine"); len(l) != 1 || l[0].(map[string]any)["taken_by"] != "operator:mod@taskiem.test" {
		t.Errorf("mine: %v", l)
	}
	if l, _ := page(mod, "who=nobody&page=5"); len(l) != 9 {
		t.Errorf("nobody's: %d", len(l))
	}
	do(two, 409, "leave") // not theirs
	w.srv.WaitBackground()
	before := len(mail.all())
	do(two, 204, "take")
	if got := sentTo(t, w, mail, before, "mod@taskiem.test"); len(got) != 1 || !strings.Contains(got[0], "took over") {
		t.Errorf("whoever had it was told: %v", got)
	}

	note := func(c *opsClient, k int, text string) map[string]any {
		t.Helper()
		key := mk
		if c == two {
			key = tk
		}
		return c.must(k, "POST", at+"/note", map[string]any{"text": text, "step_up": c.stepUp(key, "ops.review.note", "page/"+id)})
	}
	note(two, 422, " ")
	n := note(two, 201, "Asked the bank about it")["id"].(string)
	got := mod.must(200, "GET", at, nil)
	if l := got["notes"].([]any); got["waits"] != true || got["mine"] != false || len(l) != 1 || l[0].(map[string]any)["text"] != "Asked the bank about it" || l[0].(map[string]any)["mine"] != false {
		t.Errorf("who has it, and the note: %v", got)
	}
	if w.one(t, `SELECT count(*) FROM staff_notes WHERE position('Asked'::bytea IN sealed) > 0`) != 0 {
		t.Error("a note is kept in the clear")
	}
	remove := func(c *opsClient, want int) {
		t.Helper()
		k := mk
		if c == two {
			k = tk
		}
		c.must(want, "POST", "/v1/ops/review-note/"+n+"/remove", map[string]any{"step_up": c.stepUp(k, "ops.review.note_remove", n)})
	}
	remove(mod, 404) // someone else's
	remove(two, 204)
	note(two, 201, "It is settled")

	// One past the first 200 is decided as any other, and is no longer to take.
	mod.must(200, "POST", "/v1/ops/reports/"+id+"/dismiss", map[string]any{"step_up": mod.stepUp(mk, "ops.report.dismiss", id)})
	do(mod, 409, "take")
	if got := mod.must(200, "GET", at, nil); got["waits"] != false || got["taken_by"] != "operator:two@taskiem.test" {
		t.Errorf("decided: %v", got)
	}
	exec(`DELETE FROM page_reports WHERE id = $1`, id)
	if w.one(t, `SELECT (SELECT count(*) FROM review_work) + (SELECT count(*) FROM staff_notes)`) != 0 {
		t.Error("what was kept about a report outlived it")
	}

	// Reports from chats and from the page know of each other.
	exec(`INSERT INTO customer_reports (id, person_id, tenant_id, reason, note, consent, messages)
		SELECT gen_random_uuid(), user_id, $1, 'scam', '', true, '[]' FROM memberships WHERE tenant_id = $1 LIMIT 1`, biz)
	if l, _ := page(mod, ""); l[0].(map[string]any)["chat_reports"] != float64(1) {
		t.Errorf("a page's report: %v", l[0])
	}
	if l := mod.must(200, "GET", "/v1/ops/customer-reports", nil)["reports"].([]any); len(l) != 1 || l[0].(map[string]any)["page_reports"] != float64(209) || l[0].(map[string]any)["late"] != false {
		t.Errorf("a report from a chat: %v", l)
	}
	for _, p := range []string{"storefront-reviews", "people/reports", "people/held", "people/appeals"} {
		if out := mod.must(200, "GET", "/v1/ops/"+p+"?who=mine&page=2", nil); out["more"] != false {
			t.Errorf("%s: %v", p, out)
		}
	}
}

// A photo is taken down everywhere it shows, and can be allowed again.
func TestOpsPhotos(t *testing.T) {
	w := newTablesWorld(t)
	mail := mailWorld(t, w.world)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	w.srv.PublicHosts = []string{"shops.taskiem.test"}
	store := fakeStorage(t)
	w.srv.Media = &media.Service{
		Credentials: func(context.Context, uuid.UUID) (map[string]string, error) {
			return map[string]string{"token": "xb_tok", "project_id": "prj_1", "base_url": store.URL, "api_url": store.URL}, nil
		},
		Guard: &egress.Guard{Blocked: func(netip.Addr) bool { return false }},
	}
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	biz := tenantOf(t, owner)
	verifyPhone(t, w.world, owner, "phone", "business")
	table := owner.must(201, "POST", "/v1/tables", menuTable)["id"].(string)
	row := jsonNum(owner.must(201, "POST", "/v1/tables/"+table+"/rows", map[string]any{"row": map[string]any{"name": "Jollof rice", "price": "1500", "available": "yes"}}, "Idempotency-Key", "r1")["rows"].([]any)[0].(map[string]any)["id"])
	put := func(n int) string {
		t.Helper()
		s, m := owner.rawPost(t, "/v1/storefront/media", "image/jpeg", photoN(t, n))
		if s != 201 {
			t.Fatalf("photo: %d %v", s, m)
		}
		return m["id"].(string)
	}
	card := map[string]any{"name": "Ada's Kitchen", "phone": "0803 123 4567", "template": "bold", "accent": "orange"}
	shop := map[string]any{"slug": "ada-kitchen", "draft": card, "catalogue_table": table, "catalogue_columns": map[string]any{"name": "name", "price": "price", "photo": "photo", "available": "available"}}
	owner.must(200, "PUT", "/v1/storefront", shop)
	logo, dish := put(1), put(2)
	card["logo"] = logo
	owner.must(200, "PUT", "/v1/storefront", shop)
	if s, m := owner.rawPost(t, "/v1/storefront/catalogue/rows/"+row+"/photo", "image/jpeg", photoN(t, 2)); s != 200 || m["id"] != dish {
		t.Fatalf("the dish's photo: %d %v", s, m)
	}
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	owner.must(200, "PUT", "/v1/settings/brand", map[string]any{"theme": "bold", "color": "#ff6600", "logo": logo, "cover": dish})
	shows := func() (string, string, string) {
		t.Helper()
		var model, brand, items string
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT (SELECT n.model::text FROM storefront_snapshots n JOIN storefronts s ON s.id = n.storefront_id AND s.published_version = n.version WHERE s.tenant_id = $1),
			(SELECT brand::text FROM tenants WHERE id = $1), (SELECT string_agg(item::text, ' ') FROM storefront_catalogue WHERE tenant_id = $1)`, biz).Scan(&model, &brand, &items); err != nil {
			t.Fatal(err)
		}
		return model, brand, items
	}
	if m, b, i := shows(); !strings.Contains(m, logo) || !strings.Contains(b, logo) || !strings.Contains(b, dish) || !strings.Contains(i, dish) {
		t.Fatalf("they show: %s %s %s", m, b, i)
	}

	mod, k := enrolOperator(t, w.world, "mod@taskiem.test", "moderator")
	list := func(state string) []any {
		t.Helper()
		return mod.must(200, "GET", "/v1/ops/photos?state="+state, nil)["photos"].([]any)
	}
	l := list("unreviewed")
	if len(l) != 2 || l[0].(map[string]any)["id"] != logo || l[0].(map[string]any)["business"] != "Ada's Kitchen" {
		t.Fatalf("new photos: %v", l)
	}
	src := l[0].(map[string]any)["urls"].(map[string]any)["320"].(string)
	if s, body := (moderator{mod, k}).raw("/v1/ops/photos/" + logo + "/image?src=" + url.QueryEscape(src)); s != 200 || len(body) == 0 {
		t.Errorf("the photo itself: %d", s)
	}
	if s, _ := (moderator{mod, k}).raw("/v1/ops/photos/" + logo + "/image?src=" + url.QueryEscape("http://169.254.169.254/x")); s != 400 {
		t.Errorf("an address that is not theirs: %d", s)
	}
	act := func(want int, id, action, reason string) {
		t.Helper()
		mod.must(want, "POST", "/v1/ops/photos/"+id+"/"+action, map[string]any{"reason": reason, "step_up": mod.stepUp(k, "ops.photo."+action, id)})
		w.srv.WaitBackground()
	}
	act(422, logo, "reject", "")
	act(409, logo, "restore", "Never rejected")
	before := len(mail.all())
	act(204, logo, "reject", "It is another brand's logo.")
	act(204, dish, "reject", "It is not food.")
	act(409, dish, "reject", "Twice")
	if m, b, i := shows(); strings.Contains(m, logo) || strings.Contains(b, logo) || strings.Contains(b, dish) || strings.Contains(i, dish) || !strings.Contains(i, "Jollof rice") || !strings.Contains(b, "ff6600") {
		t.Errorf("they show still: %s %s %s", m, b, i)
	}
	_ = before
	// The page can be published again as it is, without the logo.
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	if l := list("rejected"); len(l) != 2 || l[0].(map[string]any)["reason"] == nil {
		t.Errorf("taken down: %v", l)
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'photo.reject'`, biz) != 2 {
		t.Error("the business's record does not have it")
	}
	act(204, dish, "restore", "It is their dish after all")
	if _, _, i := shows(); !strings.Contains(i, dish) {
		t.Errorf("allowed again, it does not show: %s", i)
	}

	// Those that are fine leave the list; the passkey is for exactly those.
	third, fourth := put(3), put(4)
	both := manyTarget(third, fourth)
	mod.must(403, "POST", "/v1/ops/photos/seen", map[string]any{"ids": []string{third, fourth, dish}, "step_up": mod.stepUp(k, "ops.photo.seen", both)})
	if out := mod.must(200, "POST", "/v1/ops/photos/seen", map[string]any{"ids": []string{third, fourth}, "step_up": mod.stepUp(k, "ops.photo.seen", both)}); fmt.Sprint(out["marked"]) != "2" {
		t.Errorf("marked: %v", out)
	}
	// A whole page of them, however long their list: the passkey is taken,
	// and some of these are not there.
	page := []string{third, fourth}
	for len(page) < 50 {
		page = append(page, uuid.NewString())
	}
	mod.must(404, "POST", "/v1/ops/photos/seen", map[string]any{"ids": page, "step_up": mod.stepUp(k, "ops.photo.seen", manyTarget(page...))})
	if l := list("unreviewed"); len(l) != 0 {
		t.Errorf("still new: %v", l)
	}
	mod.must(422, "POST", "/v1/ops/photos/seen", map[string]any{"ids": []string{}})
	fin, _ := enrolOperator(t, w.world, "fin@taskiem.test", "finance")
	fin.must(403, "GET", "/v1/ops/photos", nil)
}

// manyTarget is what the console asks a passkey for when it is for many
// things at once (web/src/ops/client.ts).
func manyTarget(ids ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(ids, ",")))
	return hex.EncodeToString(sum[:])
}

// Closing someone's account takes a second person.
func TestOpsCloseAPersonsAccountTakesTwo(t *testing.T) {
	w := newPeopleWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	_, id := w.person(t, "+2348031137701", "Bola Ade")
	mod, two := newModerator(t, w, "mod@taskiem.test"), newModerator(t, w, "two@taskiem.test")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE operators SET approves_from = now() - interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	p := id.String()
	mod.must(422, "POST", "/v1/ops/people/persons/"+p+"/actions", map[string]any{"action": "close", "reason": "Scams"})
	mod.askTo(mod.key, 404, "person.close", uuid.NewString(), "Scams", nil)
	mod.askTo(mod.key, 400, "person.close", p, "Scams", map[string]any{"report": uuid.NewString()})
	q := mod.askTo(mod.key, 201, "person.close", p, "Repeated scams", nil)
	closing := func() int {
		t.Helper()
		return w.one(t, `SELECT count(*) FROM people_moderation WHERE person_id = $1 AND action = 'close' AND reason = 'Repeated scams' AND until > now() + interval '29 days'`, p)
	}
	mod.decide(mod.key, 403, q, "approve", "")
	if closing() != 0 {
		t.Fatal("closed by one person")
	}
	if out := two.decide(two.key, 200, q, "approve", ""); out["action"] == nil || closing() != 1 {
		t.Fatalf("approved: %v", out)
	}
	mod.askTo(mod.key, 409, "person.close", p, "Again", nil)
}

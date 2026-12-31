package api_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

func caps(max, day, month int, extras ...string) map[string]any {
	if extras == nil {
		extras = []string{}
	}
	return map[string]any{"max_children": max, "runs_per_day": day, "runs_per_month": month, "capabilities": extras}
}

// An Owner makes a business a partner, switches it off, and two put it back
// with what it had; its caps stand over its businesses all the while.
func TestAPartnerIsMadeSwitchedOffAndPutBack(t *testing.T) {
	w := contentWorld(t)
	one, ok1 := enrolOperator(t, w, "one@taskiem.test", ops.Owner)
	two, ok2 := enrolOperator(t, w, "two@taskiem.test", ops.Owner)
	con, _ := enrolOperator(t, w, "con@taskiem.test", ops.Content)
	owner := w.tenant(t, "Wagely", "owner@wagely.test")
	id := tenantOf(t, owner)

	con.must(403, "GET", "/v1/ops/partners", nil)
	con.must(403, "GET", "/v1/ops/partners/"+id, nil)
	if got := one.must(200, "GET", "/v1/ops/partners/"+id, nil); got["partner"] != nil || got["business"].(map[string]any)["name"] != "Wagely" {
		t.Fatalf("before: %v", got)
	}
	one.askTo(ok1, 400, "partner.set", id, "Pilot", caps(-1, 0, 0))
	one.askTo(ok1, 400, "partner.set", id, "Pilot", caps(2_000_000_000, 0, 0))
	one.askTo(ok1, 400, "partner.set", id, "Pilot", caps(1, 0, 0, "free_money"))
	req := one.askTo(ok1, 201, "partner.set", id, "Pilot", caps(1, 100, 2000, "white_label", "white_label"))
	if got := one.must(200, "GET", "/v1/ops/partners/"+id, nil); len(got["asked"].([]any)) != 1 || got["partner"] != nil {
		t.Errorf("while it waits: %v", got)
	}
	two.decide(ok2, 200, req, "approve", "")
	one.askTo(ok1, 409, "partner.set", id, "Again", caps(1, 100, 2000, "white_label"))
	w.srv.WaitBackground()

	key := owner.must(201, "POST", "/v1/api-keys", map[string]any{"name": "server", "permissions": []string{"partner.read", "partner.manage"}})["key"].(string)
	p := &partner{id: uuid.MustParse(id), owner: owner, key: &client{t: t, base: w.base, token: key}}
	sub := p.sub(t, "Shop A", nil)
	p.key.must(429, "POST", "/v1/partner/sub-tenants", map[string]any{"name": "Shop B"})
	app, _ := p.app(t, map[string]any{"name": "web", "allowed_origins": []string{"https://wagely.test"}, "white_label": true})
	user := p.endUser(t, w, app, sub, "u1", "https://wagely.test", "workflow.read")
	user.call(200, "GET", "/workflows", nil)
	one.askTo(ok1, 409, "partner.set", sub, "A child", caps(1, 0, 0))

	got := one.must(200, "GET", "/v1/ops/partners/"+id, nil)
	row, a := got["partner"].(map[string]any), got["apps"].([]any)[0].(map[string]any)
	if row["children"] != 1.0 || row["apps"] != 1.0 || row["runs_per_day"] != 100.0 || row["off_at"] != nil || a["people"] != 1.0 || a["last_used"] == nil || a["name"] != "web" ||
		got["children"].([]any)[0].(map[string]any)["name"] != "Shop A" {
		t.Fatalf("the partner: %v", got)
	}

	// One app off: only it stops, and the partner cannot put it back on.
	con.must(403, "POST", "/v1/ops/embed-apps/"+app+"/off", map[string]any{"reason": "x"})
	one.must(403, "POST", "/v1/ops/embed-apps/"+app+"/off", map[string]any{"reason": "No passkey"})
	one.change(ok1, 404, "/v1/ops/embed-apps/"+sub+"/off", "ops.embed_app.off", sub, map[string]any{"reason": "No such app"})
	one.change(ok1, 204, "/v1/ops/embed-apps/"+app+"/off", "ops.embed_app.off", app, map[string]any{"reason": "It asks for PINs"})
	one.change(ok1, 409, "/v1/ops/embed-apps/"+app+"/off", "ops.embed_app.off", app, map[string]any{"reason": "Twice"})
	user.call(401, "GET", "/workflows", nil)
	put := map[string]any{"name": "web2", "allowed_origins": []string{"https://wagely.test"}, "status": "active"}
	if got := p.key.must(200, "PUT", "/v1/partner/embed-apps/"+app, put); got["app"].(map[string]any)["status"] != "disabled" || got["app"].(map[string]any)["stopped"] != "It asks for PINs" {
		t.Errorf("the partner put it back on: %v", got)
	}
	p.key.must(409, "POST", "/v1/partner/embed-apps/"+app+"/tokens", map[string]any{"end_user_id": "u1", "sub_tenant": sub, "permissions": []string{"workflow.read"}})
	req = two.askTo(ok2, 201, "partner.app.on", app, "They fixed it", nil)
	one.decide(ok1, 200, req, "approve", "")
	user.call(200, "GET", "/workflows", nil)
	one.askTo(ok1, 409, "partner.app.on", app, "It is on", nil)

	// The partner off: everything stops, and its caps still stand.
	limits := func() (day int64) {
		if err := db.InTenantTx(t.Context(), w.env.DB.App, []uuid.UUID{uuid.MustParse(sub)}, func(tx pgx.Tx) error {
			return tx.QueryRow(t.Context(), `SELECT runs_per_day FROM taskiem_parent_limits($1)`, sub).Scan(&day)
		}); err != nil {
			t.Fatal(err)
		}
		return day
	}
	if limits() != 100 {
		t.Fatalf("a cap of %d", limits())
	}
	one.change(ok1, 204, "/v1/ops/partners/"+id+"/off", "ops.partner.off", id, map[string]any{"reason": "Not paid"})
	one.change(ok1, 409, "/v1/ops/partners/"+id+"/off", "ops.partner.off", id, map[string]any{"reason": "Twice"})
	user.call(401, "GET", "/workflows", nil)
	p.key.must(403, "GET", "/v1/partner/embed-apps", nil)
	if limits() != 100 {
		t.Error("switched off, its businesses have no cap")
	}
	list := one.must(200, "GET", "/v1/ops/partners", nil)["partners"].([]any)
	if row := list[0].(map[string]any); len(list) != 1 || row["off_for"] != "Not paid" || row["runs_per_month"] != 2000.0 || row["children"] != 1.0 {
		t.Errorf("switched off: %v", list)
	}
	// Put back with what it had, though a request from before no longer fits.
	req = one.askTo(ok1, 201, "partner.set", id, "They paid", caps(1, 100, 2000, "white_label"))
	w.raw(t, `UPDATE partner_stops SET max_subtenants = 7`)
	two.decide(ok2, 409, req, "approve", "")
	w.raw(t, `UPDATE partner_stops SET max_subtenants = 1`)
	two.decide(ok2, 200, req, "approve", "")
	user.call(200, "GET", "/workflows", nil)
	var kept int
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT count(*) FROM partner_stops`).Scan(&kept); err != nil || kept != 0 {
		t.Errorf("%d stops are kept once it is back: %v", kept, err)
	}

	for _, action := range []string{"ops.partner.off", "ops.embed_app.off", "ops.embed_app.on"} {
		recorded(t, w, action)
	}
	for action, n := range map[string]int{"partner.enable": 2, "partner.disable": 1, "embed_app.off": 1, "embed_app.on": 1} {
		if got := auditCount(t, w, id, action); got != n {
			t.Errorf("%s is %d times in the business's log, want %d", action, got, n)
		}
	}
	w.srv.WaitBackground()
	var told int
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = ANY ($2)`, id,
		[]string{"Your partner access is on", "Your partner access is off", "Your app web is off", "Your app web2 is back"}).Scan(&told); err != nil || told != 5 {
		t.Errorf("the owner was told %d times: %v", told, err)
	}
}

// An approval that came just as a partner is switched off does not put it back.
func TestAnApprovalNeverUndoesASwitchOff(t *testing.T) {
	w := contentWorld(t)
	one, ok1 := enrolOperator(t, w, "one@taskiem.test", ops.Owner)
	two, ok2 := enrolOperator(t, w, "two@taskiem.test", ops.Owner)
	id := tenantOf(t, w.tenant(t, "Wagely", "owner@wagely.test"))
	two.decide(ok2, 200, one.askTo(ok1, 201, "partner.set", id, "Pilot", caps(1, 0, 0)), "approve", "")
	more := one.askTo(ok1, 201, "partner.set", id, "More", caps(5, 0, 0))
	step := two.stepUp(ok2, "ops.request.approve", more)
	status := make(chan int, 1)
	if err := db.InTenantTx(t.Context(), w.env.DB.App, []uuid.UUID{ops.PlatformChain}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `SELECT pg_advisory_xact_lock(hashtextextended('partner:' || $1, 0))`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(t.Context(), `SELECT taskiem_ops_partner_stop($1, 'Not paid', 'operator:one@taskiem.test')`, id); err != nil {
			return err
		}
		go func() {
			got, _ := two.do("POST", "/v1/ops/requests/"+more+"/approve", map[string]any{"note": "", "step_up": step})
			status <- got
		}()
		time.Sleep(500 * time.Millisecond) // it reads what is there, and waits for this
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := <-status; got != 409 {
		t.Errorf("the approval answered %d", got)
	}
	if got := one.must(200, "GET", "/v1/ops/partners/"+id, nil)["partner"].(map[string]any); got["off_at"] == nil {
		t.Error("the partner is on again")
	}
}

// Past the most that one answer counts, what waits is counted first.
func TestModerationFiguresKeepWhatWaits(t *testing.T) {
	w := contentWorld(t)
	id := tenantOf(t, w.tenant(t, "Ada Kitchen", "ada@kitchen.test"))
	w.raw(t, `INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, ip_hash, status, handled_by, handled_at)
		SELECT gen_random_uuid(), $1, 'form', gen_random_uuid(), 'scam', sha256('x'), CASE WHEN n = 5 THEN 'open' ELSE 'actioned' END,
		       CASE WHEN n < 5 THEN 'system' END, CASE WHEN n < 5 THEN now() END FROM generate_series(1, 5) n`, id)
	var waits bool
	if err := db.InTenantTx(t.Context(), w.env.DB.App, []uuid.UUID{ops.PlatformChain}, func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(), `SELECT bool_or(done IS NULL) FROM taskiem_ops_review_times(now() - interval '1 day', 2)`).Scan(&waits)
	}); err != nil || !waits {
		t.Errorf("what waits was left out: %v", err)
	}
}

// What came and was decided is counted by queue and by who decided, with
// waits against support hours; the checks' own decisions are apart.
func TestModerationFigures(t *testing.T) {
	w := contentWorld(t)
	own, _ := enrolOperator(t, w, "own@taskiem.test", ops.Owner)
	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	mod.must(403, "GET", "/v1/ops/moderation-figures", nil)
	own.must(400, "GET", "/v1/ops/moderation-figures?days=1000", nil)
	id := tenantOf(t, w.tenant(t, "Ada Kitchen", "ada@kitchen.test"))
	now := time.Now()
	report := func(came time.Time, took time.Duration, by string) {
		t.Helper()
		status, at, who := "open", any(nil), any(nil)
		if took > 0 {
			status, at, who = "actioned", came.Add(took), by
		}
		w.raw(t, `INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, ip_hash, status, handled_by, handled_at, created_at)
			VALUES (gen_random_uuid(), $1, 'form', gen_random_uuid(), 'scam', sha256('x'), $2, $3, $4, $5)`, id, status, who, at, came)
	}
	// Late is counted in support hours, so the late ones took longer than any
	// run of holidays and Sundays, whatever day this runs.
	at := now.AddDate(0, 0, -15)
	report(at, 10*time.Minute, "operator:mod@taskiem.test")
	report(at, 20*time.Minute, "operator:mod@taskiem.test")
	report(at, 10*24*time.Hour, "operator:ann@taskiem.test")
	report(at, time.Second, "system")
	report(now.AddDate(0, 0, -20), 0, "")                                        // waits, late
	report(now.AddDate(0, 0, -40), 24*time.Hour, "operator:mod@taskiem.test")    // before the 30 days
	report(now.AddDate(0, 0, -31), 12*24*time.Hour, "operator:mod@taskiem.test") // came before, decided in them
	w.raw(t, `INSERT INTO people_reports (id, reason, consent, messages, created_at) VALUES (gen_random_uuid(), 'scam', true, '[]', now())`)
	w.raw(t, `INSERT INTO moderation_checks (tenant_id, hash, verdict, checker) VALUES ($1, sha256('a'), 'allowed', 'words'), ($1, sha256('b'), 'blocked', 'model')`, id)

	got := own.must(200, "GET", "/v1/ops/moderation-figures", nil)
	q := map[string]map[string]any{}
	for _, x := range got["queues"].([]any) {
		q[x.(map[string]any)["queue"].(string)] = x.(map[string]any)
	}
	page := q["page"]
	for k, want := range map[string]float64{"came": 5, "decided": 5, "itself": 1, "typical": 20, "slow": 14400, "in_time": 2, "waiting": 1, "late": 1} {
		if page[k] != want {
			t.Errorf("%s is %v, want %v: %v", k, page[k], want, page)
		}
	}
	if page["outcomes"].(map[string]any)["actioned"] != 5.0 || q["person"]["came"] != 1.0 || q["person"]["waiting"] != 1.0 || q["person"]["late"] != 0.0 {
		t.Errorf("the queues: %v", q)
	}
	first := got["people"].([]any)[0].(map[string]any)
	if first["who"] != "mod@taskiem.test" || first["decided"] != 3.0 || first["typical"] != 20.0 || got["not_all"] != false {
		t.Errorf("by person: %v", got["people"])
	}
	if s := toJSON(got["checks"]); !strings.Contains(s, `"verdict":"blocked"`) || !strings.Contains(s, `"what":"words"`) {
		t.Errorf("the checks: %s", s)
	}
	if got := own.must(200, "GET", "/v1/ops/moderation-figures?days=7", nil); toJSON(got) == "" || got["days"] != 7.0 {
		t.Errorf("7 days: %v", got)
	}
}

// Content reads who joined the waiting list or wrote from Taskiem's website,
// in Taskiem's own tables and nobody else's, and says who was followed up.
func TestTheWaitingListAndMessagesAreFollowedUp(t *testing.T) {
	w := newTablesWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	con, ck := enrolOperator(t, w.world, "con@taskiem.test", ops.Content)
	sup, _ := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	taskiem := w.tenant(t, "Taskiem", "founder@taskiem.test")
	other := w.tenant(t, "Other Ltd", "other@other.test")
	cols := []map[string]any{{"name": "reference", "type": "text"}, {"name": "name", "title": "Name", "type": "text"}, {"name": "phone", "type": "phone"}, {"name": "message", "type": "text"}, {"name": "status", "type": "text"}}
	ids := map[*client]string{}
	for _, c := range []*client{taskiem, other} {
		ids[c] = c.must(201, "POST", "/v1/tables", map[string]any{"name": "website_messages", "title": "Messages", "columns": cols})["id"].(string)
	}
	add := func(c *client, name string) {
		t.Helper()
		c.must(201, "POST", "/v1/tables/"+ids[c]+"/rows", map[string]any{"rows": []map[string]any{{"name": name, "phone": "+2348031234567", "message": "Hello <b>", "status": "new"}}})
	}
	add(taskiem, "Ada")
	add(taskiem, "Bola")
	add(other, "Secret customer")

	read := func(list, query, missing string) []any {
		t.Helper()
		got := con.must(200, "GET", "/v1/ops/website/"+list+query, nil)
		if got["missing"] != missing {
			t.Fatalf("missing %v, want %q", got["missing"], missing)
		}
		return got["rows"].([]any)
	}
	sup.must(403, "GET", "/v1/ops/website/messages", nil)
	con.must(404, "GET", "/v1/ops/website/debtors", nil)
	con.must(400, "GET", "/v1/ops/website/messages?state=secret", nil)
	w.srv.OwnSites = []string{"taskiem.ng", "www.taskiem.ng"}
	read("messages", "", "site")
	// Another business that says it is another site, or has not proved ours.
	w.raw(t, `INSERT INTO embed_sites (id, tenant_id, origin, method, token, created_by, verified_at) VALUES
		(gen_random_uuid(), $1, 'https://other.ng', 'file', 'taskiem-site-verify=' || repeat('1', 32), 'x', now()), (gen_random_uuid(), $1, 'https://taskiem.ng', 'file', 'taskiem-site-verify=' || repeat('2', 32), 'x', NULL)`, tenantOf(t, other))
	read("messages", "", "site")
	w.raw(t, `INSERT INTO embed_sites (id, tenant_id, origin, method, token, created_by, verified_at) VALUES (gen_random_uuid(), $1, 'https://www.taskiem.ng', 'file', 'taskiem-site-verify=' || repeat('3', 32), 'x', now())`, tenantOf(t, taskiem))
	read("waiting-list", "", "table")

	rows := read("messages", "", "")
	if s := toJSON(rows); len(rows) != 2 || !strings.Contains(s, "Bola") || strings.Contains(s, "Secret customer") || strings.Contains(s, `"new"`) || strings.Contains(s, "reference") {
		t.Fatalf("the messages: %s", s)
	}
	set := func(want int, row, what, reason string) {
		t.Helper()
		con.change(ck, want, "/v1/ops/website/messages/"+row+"/"+what, "ops.website."+what, "messages/"+row, map[string]any{"reason": reason})
	}
	set(422, "1", "done", " ")
	set(404, "99", "done", "Not there")
	set(409, "1", "undo", "Not yet")
	set(204, "1", "done", "Called back, wants a shop page")
	set(409, "1", "done", "Twice")
	if rows := read("messages", "", ""); len(rows) != 1 || !strings.Contains(toJSON(rows), "Bola") {
		t.Errorf("left to follow up: %v", rows)
	}
	if rows := read("messages", "?state=done", ""); len(rows) != 1 || rows[0].(map[string]any)["done"].(map[string]any)["note"] != "Called back, wants a shop page" {
		t.Errorf("followed up: %v", rows)
	}
	set(204, "1", "undo", "Wrong one")
	if rows := read("messages", "?state=all", ""); len(rows) != 2 {
		t.Errorf("all: %v", rows)
	}
	recorded(t, w.world, "ops.website.done")
	recorded(t, w.world, "ops.website.undo")
	// When the store does not answer, it says so and does not break.
	w.pg.Fail(xenibasetest.Failure{Method: "POST", PathPrefix: "/edge/", Status: 503})
	if status, got := con.do("GET", "/v1/ops/website/messages", nil); status != 503 || got["error"] == nil {
		t.Errorf("not answered: %d %v", status, got)
	}
}

package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/ops"
)

func announced(c *client) map[string]any {
	c.t.Helper()
	m, _ := c.must(200, "GET", "/v1/me/announcement", nil)["announcement"].(map[string]any)
	return m
}

// An announcement takes two of the staff, shows to those it is for until
// they close it, counts the businesses it reached, and one person takes it
// down.
func TestAnAnnouncementReachesEveryBusiness(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	mail := &fakeMail{}
	w.srv.Alerts = &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	ada, bola := w.tenant(t, "Ada Obi Stores", "ada@obi.test"), w.tenant(t, "Bola Foods", "bola@foods.test")
	con, ck := enrolOperator(t, w, "con@taskiem.test", ops.Content)
	boss, bk := enrolOperator(t, w, "boss@taskiem.test", ops.Owner)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)

	a := func(more map[string]any) map[string]any {
		d := map[string]any{"title": "New  prices", "words": "From 1 February,\nplans cost more.", "link": "https://taskiem.test/prices", "audience": "owners", "until": inDays(3)}
		for k, v := range more {
			d[k] = v
		}
		return d
	}
	sup.askTo(sk, 403, "announcement.post", "new", "Prices", a(nil))
	sup.must(403, "GET", "/v1/ops/announcements", nil)
	for why, d := range map[string]map[string]any{
		"title": a(map[string]any{"title": strings.Repeat("x", 61)}), "none": a(map[string]any{"title": " "}), "words": a(map[string]any{"words": strings.Repeat("x", 401)}),
		"hidden": a(map[string]any{"words": "ab\u202ecd"}), "who": a(map[string]any{"audience": "all"}), "http": a(map[string]any{"link": "http://taskiem.test"}),
		"user": a(map[string]any{"link": "https://taskiem.test@evil.test"}), "day": a(map[string]any{"until": "soon"}),
	} {
		if out := con.must(400, "POST", "/v1/ops/requests", map[string]any{"kind": "announcement.post", "target": "new", "reason": "Prices", "detail": d, "step_up": con.stepUp(ck, "ops.request.ask", "announcement.post/new")}); out["error"] == "" {
			t.Errorf("%s: no words", why)
		}
	}
	con.askTo(ck, 409, "announcement.post", "new", "Prices", a(map[string]any{"until": inDays(-1)}))
	con.askTo(ck, 409, "announcement.post", "new", "Prices", a(map[string]any{"until": inDays(61)}))
	con.askTo(ck, 409, "announcement.post", "new", "Prices", a(map[string]any{"from": inDays(4)}))

	// However its scheme was typed, it can be posted, and is kept in small
	// letters.
	q := con.askTo(ck, 201, "announcement.post", "new", "Prices", a(map[string]any{"link": "HTTPS://taskiem.test/Prices"}))
	con.askTo(ck, 409, "announcement.post", "new", "Again", a(nil))
	con.decide(ck, 403, q, "approve", "")
	if m := announced(ada); m != nil {
		t.Fatalf("shown before anyone agreed: %v", m)
	}
	boss.decide(bk, 200, q, "approve", "")

	m := announced(ada)
	if m == nil || m["title"] != "New prices" || m["words"] != "From 1 February, plans cost more." || m["link"] != "https://taskiem.test/Prices" || m["seen"] != false {
		t.Fatalf("shown %v", m)
	}
	id := m["id"].(string)
	one := func() map[string]any {
		t.Helper()
		return con.must(200, "GET", "/v1/ops/announcements", nil)["announcements"].([]any)[0].(map[string]any)
	}
	if o := one(); o["reached"] != 0.0 || o["businesses"] != 3.0 || o["people"] != 0.0 || o["asked_by"] != "operator:con@taskiem.test" || o["approved_by"] != "operator:boss@taskiem.test" {
		t.Errorf("before anyone saw it: %v", o)
	}
	see := func(c *client, want int, closed bool) {
		c.t.Helper()
		c.must(want, "POST", "/v1/me/announcement/"+id, map[string]any{"closed": closed})
	}
	see(ada, 204, false)
	see(ada, 204, false)
	if m := announced(ada); m == nil || m["seen"] != true {
		t.Errorf("seen: %v", m)
	}
	see(ada, 204, true)
	see(ada, 204, false) // an older tab says it saw it: still closed
	if m := announced(ada); m != nil {
		t.Errorf("closed, and shown again: %v", m)
	}
	if o := one(); o["reached"] != 1.0 || o["people"] != 1.0 || o["closed"] != 1.0 {
		t.Errorf("after one saw it: %v", o)
	}
	see(bola, 204, false)
	if o := one(); o["reached"] != 2.0 || o["closed"] != 1.0 {
		t.Errorf("after both saw it: %v", o)
	}

	// Someone who only works there is not an owner; nor is a key anyone.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE memberships SET role = 'viewer' WHERE tenant_id = $1`, tenantOf(t, bola)); err != nil {
		t.Fatal(err)
	}
	if m := announced(bola); m != nil {
		t.Errorf("shown to someone it is not for: %v", m)
	}
	see(bola, 404, false)
	if o := one(); o["reached"] != 1.0 {
		t.Errorf("reached by someone it is not for: %v", o)
	}

	// One at a time, and down at once by one person.
	con.askTo(ck, 409, "announcement.post", "new", "More", a(map[string]any{"from": inDays(2), "until": inDays(9)}))
	later := con.askTo(ck, 201, "announcement.post", "new", "More", a(map[string]any{"title": "Later", "audience": "team", "from": inDays(4), "until": inDays(9)}))
	boss.decide(bk, 200, later, "approve", "")
	con.change(ck, 422, "/v1/ops/announcements/"+id+"/stop", "ops.announcement.stop", id, map[string]any{"reason": " "})
	con.change(ck, 204, "/v1/ops/announcements/"+id+"/stop", "ops.announcement.stop", id, map[string]any{"reason": "A wrong date"})
	con.change(ck, 409, "/v1/ops/announcements/"+id+"/stop", "ops.announcement.stop", id, map[string]any{})
	see(ada, 404, true)
	w.srv.WaitBackground()
	told := false
	for _, m := range mail.all() {
		told = told || strings.Contains(m, "A wrong date") && strings.Contains(m, "taken down")
	}
	if !told {
		t.Error("nobody was told it came down")
	}
	if m := announced(bola); m != nil {
		t.Errorf("shown before its first day: %v", m)
	}
	// Its first day comes.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE announcements SET starts_at = now() - interval '1 minute' WHERE title = 'Later'`); err != nil {
		t.Fatal(err)
	}
	if m := announced(bola); m == nil || m["title"] != "Later" {
		t.Errorf("its first day came: %v", m)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action IN ('ops.announcement.post', 'ops.announcement.stop') AND tenant_id = $1`, ops.PlatformChain).Scan(&n); err != nil || n != 3 {
		t.Errorf("%d in the record, %v", n, err)
	}
	// Approved after its last day: refused, in words.
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM announcements`); err != nil {
		t.Fatal(err)
	}
	q = con.askTo(ck, 201, "announcement.post", "new", "Late", a(map[string]any{"title": "Late"}))
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE operator_requests SET detail = jsonb_set(detail, '{until}', to_jsonb($2::text)) WHERE id = $1`, q, time.Now().AddDate(0, 0, -2).Format("2006-01-02")); err != nil {
		t.Fatal(err)
	}
	if out := boss.decide(bk, 409, q, "approve", ""); !strings.Contains(out["error"].(string), "last day has passed") {
		t.Errorf("refused with %v", out)
	}
}

// One for everyone is shown on a person's own side; a white-label
// partner's business is shown none, and is not counted.
func TestAnnouncementsOnOnesOwnSideAndForPartners(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	partner, sub := w.tenant(t, "Wagely", "ada@wagely.test"), w.tenant(t, "Bola Foods", "bola@foods.test")
	boss, bk := enrolOperator(t, w, "boss@taskiem.test", ops.Owner)
	// The only Owner: at once.
	boss.askTo(bk, 201, "announcement.post", "new", "Hello", map[string]any{"title": "Hello", "words": "Hello to all.", "audience": "everyone", "until": inDays(0)})
	if announced(sub) == nil {
		t.Fatal("not shown on its last day")
	}
	own := &client{t: t, base: w.base, token: sub.must(200, "POST", "/v1/me/switch", map[string]any{"personal": true})["token"].(string)}
	m := announced(own)
	if m == nil {
		t.Fatal("not shown on one's own side")
	}
	own.must(204, "POST", "/v1/me/announcement/"+m["id"].(string), map[string]any{"closed": false})
	for _, q := range []string{
		`ALTER TABLE tenants DISABLE TRIGGER USER`, // a parent is set once, by the partner's own route
		`UPDATE tenants SET parent_id = (SELECT id FROM tenants WHERE name = 'Wagely') WHERE name = 'Bola Foods'`,
		`INSERT INTO partners (tenant_id, updated_by, capabilities) SELECT id, 'test', '{white_label}' FROM tenants WHERE name = 'Wagely'`,
		`INSERT INTO embed_apps (id, tenant_id, name, created_by, white_label) SELECT gen_random_uuid(), id, 'Pay', 'test', true FROM tenants WHERE name = 'Wagely'`,
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	bola := w.login(t, "bola@foods.test", "correct horse battery")
	if m := announced(bola); m != nil {
		t.Errorf("a white-label partner's business is shown %v", m)
	}
	if announced(partner) == nil {
		t.Error("the partner itself is not shown it")
	}
	if o := boss.must(200, "GET", "/v1/ops/announcements", nil)["announcements"].([]any)[0].(map[string]any); o["businesses"] != 2.0 {
		t.Errorf("counted %v", o["businesses"])
	}
}

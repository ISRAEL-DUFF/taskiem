package api_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/ops"
)

// The record is searched by who, what and which business; Finance finds
// money changes in it and nothing else, whatever they ask for.
func TestSearchingTheRecord(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := tenantOf(t, w.tenant(t, "Acme Foods", "owner@acme.test"))
	zen := tenantOf(t, w.tenant(t, "Zen Spa", "owner@zen.test"))
	owner, _ := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	add := func(actor, action, target string, detail map[string]any) {
		t.Helper()
		if err := ops.Audit(ctx, w.env.Store.Pool, actor, action, target, detail); err != nil {
			t.Fatal(err)
		}
	}
	add("operator:Bola@taskiem.test", "ops.tenant.suspend", acme, map[string]any{"reason": "one"})
	add("operator:bola@taskiem.test", "ops.report.action", "a-report", map[string]any{"tenant": acme, "note": "two"})
	add("operator:ada@taskiem.test", "catalogue.revoke", "x/y@1", map[string]any{"publisher_tenant": zen, "note": "three"})
	add("cli:root", "payment.settle", zen, map[string]any{"note": "four"})
	add("cli:root", "money.alarm.close", "an-alarm", map[string]any{"tenant": acme, "note": "five"})
	add("cli:root", "operator.disable", "bola@taskiem.test", map[string]any{"reason": "six"})

	find := func(c *opsClient, query map[string]string) string {
		t.Helper()
		v := url.Values{}
		for k, x := range query {
			v.Set(k, x)
		}
		var got []string
		for _, e := range c.must(200, "GET", "/v1/ops/audit?"+v.Encode(), nil)["entries"].([]any) {
			d := e.(map[string]any)["detail"].(map[string]any)
			for _, k := range []string{"reason", "note"} {
				if x, ok := d[k].(string); ok {
					got = append(got, x)
				}
			}
		}
		return strings.Join(got, " ")
	}
	const changes = "ops.tenant.,ops.report.,catalogue.,payment.,money.,operator.disable"
	for _, x := range []struct {
		who   *opsClient
		query map[string]string
		want  string
	}{
		{owner, map[string]string{"action": changes}, "six five four three two one"},
		{owner, map[string]string{"by": "BOLA", "action": changes}, "two one"},
		{owner, map[string]string{"by": "cli:root"}, "six five four"},
		{owner, map[string]string{"action": "ops.tenant."}, "one"},
		{owner, map[string]string{"about": "acme"}, "five two one"},
		{owner, map[string]string{"about": strings.ToUpper(acme)}, "five two one"},
		{owner, map[string]string{"about": zen, "by": "ada"}, "three"},
		{owner, map[string]string{"about": "Bola@taskiem.test"}, "six"},
		{owner, map[string]string{"about": "no such business"}, ""},
		{owner, map[string]string{"about": "%"}, ""},
		{owner, map[string]string{"action": "ops_tenant"}, ""},
		{fin, nil, "five four"},
		{fin, map[string]string{"action": "ops.,operator."}, ""},
		{fin, map[string]string{"action": "", "about": "acme"}, "five"},
	} {
		if got := find(x.who, x.query); got != x.want {
			t.Errorf("%v: %q, want %q", x.query, got, x.want)
		}
	}
	sup.must(403, "GET", "/v1/ops/audit", nil)
	fin.must(403, "GET", "/v1/ops/audit/export", nil)
	fin.must(403, "GET", "/v1/ops/audit/verify", nil)

	// A page at a time, with nothing missed or shown twice.
	seen, before := "", ""
	for range 10 {
		out := owner.must(200, "GET", "/v1/ops/audit?limit=2&action="+changes+"&before="+before, nil)
		for _, e := range out["entries"].([]any) {
			m := e.(map[string]any)
			before = fmt.Sprintf("%.0f", m["seq"].(float64))
			seen += " " + m["action"].(string)
		}
		if out["has_more"] != true {
			break
		}
	}
	if seen != " operator.disable money.alarm.close payment.settle catalogue.revoke ops.report.action ops.tenant.suspend" {
		t.Errorf("pages: %s", seen)
	}

	// A name that fits too many says so.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), 'Shop ' || n, (SELECT plan_id FROM tenants WHERE id = $1) FROM generate_series(1, 21) n`, acme); err != nil {
		t.Fatal(err)
	}
	owner.must(422, "GET", "/v1/ops/audit?about=shop", nil)
	for _, bad := range []string{"by=%00", "about=%00", "action=%ff", "about=%ff"} {
		owner.must(400, "GET", "/v1/ops/audit?"+bad, nil)
	}
}

package api_test

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
)

// opsRoutes is every route of the console, "GET /tenants/{id}", but the
// sign-in ones, which have no operator yet.
func opsRoutes(t *testing.T, w *world) []string {
	t.Helper()
	var out []string
	err := chi.Walk(w.srv.Handler().(chi.Routes), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		route = strings.ReplaceAll(route, "/*/", "/")
		if p, ok := strings.CutPrefix(route, "/v1/ops"); ok && (!strings.HasPrefix(p, "/auth/") || p == "/auth/logout" || p == "/auth/lock" || strings.HasPrefix(p, "/auth/unlock")) {
			out = append(out, method+" "+p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

// A page or an action nobody gave to a role is a mistake waiting: every
// route says what it needs, and the table names no route there is not.
func TestEveryOpsRouteNamesItsPermission(t *testing.T) {
	w := opsWorld(t)
	routes := opsRoutes(t, w)
	if len(routes) < 60 {
		t.Fatalf("only %d console routes found", len(routes))
	}
	named := api.OpsPermissions()
	for _, r := range routes {
		if named[r] == "" {
			t.Errorf("%s names no permission in api/ops_roles.go: say which roles may use it", r)
		}
		delete(named, r)
	}
	for r := range named {
		t.Errorf("api/ops_roles.go names %s, which is not a route", r)
	}
}

// What each role may do, whole: a change to it is a change here too. The
// table is docs/operator-console.md#roles.
func TestRolesPermissions(t *testing.T) {
	want := map[ops.Role]string{
		ops.Support:   "account.freeze account.lock billing.remind business.inside business.suspend.ask business.view case.manage case.view data.requests growth.view health.view home limit.raise person.help person.view refund.ask revenue.view signed status.view trial.extend wallet.help wallet.view work.help work.view",
		ops.Finance:   "account.freeze audit.money billing.manage billing.remind business.suspend.ask business.view case.manage case.view costs.manage costs.view health.view holidays home money.alarms payouts.hold payouts.reads person.view plan.change refund refund.ask revenue.view signed status.view trial.extend wallet.help wallet.view work.view",
		ops.Moderator: "account.lock business.suspend business.view case.view connectors.manage connectors.view health.view home person.view signed status.view trust work.view",
		ops.Engineer:  "app.versions business.inside business.view case.view costs.view health.manage health.view home keys limit.approve limit.raise signed status.manage status.view templates work.help work.view",
		ops.Content:   "announce featured growth.view home signed templates translate website",
		ops.ReadOnly:  "home signed",
		ops.Owner:     "account.freeze account.lock account.recover announce app.versions audit audit.money billing.manage billing.remind business.close business.inside business.suspend business.suspend.ask business.view case.manage case.view connectors.manage connectors.view costs.manage costs.view data.requests featured growth.view health.manage health.view holidays home keys lawful legal limit.approve limit.raise moderation.figures money.alarms partners payouts.hold payouts.reads person.help person.view plan.change refund refund.ask revenue.view signed staff status.manage status.view templates translate trial.extend trust wallet.help wallet.view website work.help work.view",
	}
	for _, r := range ops.Roles {
		var got []string
		for _, p := range ops.Permissions([]ops.Role{r}) {
			got = append(got, string(p))
		}
		if strings.Join(got, " ") != want[r] {
			t.Errorf("%s may: %s", r, strings.Join(got, " "))
		}
	}
	if ops.Can(nil, ops.StatusView) || ops.Can([]ops.Role{ops.Support}, "") || !ops.Can([]ops.Role{ops.Owner}, "") {
		t.Error("no role may do nothing, and what names no permission is Owners' only")
	}
}

// The phase's check: each role reaches what it is given and nothing else,
// asked of every route the console has, not of the table alone.
func TestRolesHoldOnEveryRoute(t *testing.T) {
	w := opsWorld(t)
	routes := opsRoutes(t, w)
	perms := api.OpsPermissions()
	path := strings.NewReplacer("{id}", "11111111-1111-4111-8111-111111111111", "{tenant}", "11111111-1111-4111-8111-111111111111",
		"{message}", "11111111-1111-4111-8111-111111111111", "{run}", "11111111-1111-4111-8111-111111111111", "{kind}", "business", "{slug}", "acme", "{reference}", "AK-7QX4KD", "{connection}", "11111111-1111-4111-8111-111111111111", "{domain}", "11111111-1111-4111-8111-111111111111", "{form}", "11111111-1111-4111-8111-111111111111", "{access}", "11111111-1111-4111-8111-111111111111", "{part}", "orders", "{what}", "links", "{item}", "AK-7QX4KD", "{action}", "suspend", "{decision}", "approve")
	owner, _ := enrolOperator(t, w, "owner@taskiem.test")
	for _, role := range ops.Roles[1:] {
		c, _ := enrolOperator(t, w, string(role)+"@taskiem.test", role)
		for _, r := range routes {
			method, p, _ := strings.Cut(r, " ")
			if p == "/auth/logout" || p == "/auth/lock" {
				continue // nothing after it would be answered
			}
			var body any
			if method != "GET" {
				body = map[string]any{}
			}
			st, out := c.do(method, "/v1/ops"+path.Replace(p), body)
			refused := st == 403 && out["needs"] != nil
			if may := ops.Can([]ops.Role{role}, perms[r]); refused == may {
				t.Errorf("%s, %s: %d %v", role, r, st, out)
			}
		}
	}
	// What was refused is on the record, for an Owner to read.
	var refused int
	for _, e := range owner.must(200, "GET", "/v1/ops/audit?limit=500&action=ops.refused&by=support@taskiem.test", nil)["entries"].([]any) {
		if x := e.(map[string]any); x["action"] == "ops.refused" && x["actor_id"] == "operator:support@taskiem.test" {
			refused++
		}
	}
	if refused == 0 {
		t.Error("no refusal in the platform's audit")
	}
}

// Roles are read with every request: more or less from the next click, and
// a connector reviewer reviews whatever their roles.
func TestRolesChangeAtOnce(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	pool := w.env.Store.Pool
	c, _ := enrolOperator(t, w, "bola@taskiem.test", ops.Support)
	me := c.must(200, "GET", "/v1/ops/me", nil)
	if r := toJSON(me["operator"].(map[string]any)["roles"]); r != `["support"]` {
		t.Errorf("me: %v", me)
	}
	if can := toJSON(me["can"]); strings.Contains(can, "trust") || !strings.Contains(can, "business.view") {
		t.Errorf("can: %s", can)
	}
	c.must(200, "GET", "/v1/ops/tenants", nil)
	c.must(403, "GET", "/v1/ops/reports", nil)
	c.must(403, "GET", "/v1/ops/catalogue/queue", nil)
	if err := ops.SetRoles(ctx, pool, "Bola@taskiem.test", []ops.Role{ops.Moderator, ops.Content}, "cli:test"); err != nil {
		t.Fatal(err)
	}
	c.must(200, "GET", "/v1/ops/reports", nil)
	c.must(200, "GET", "/v1/ops/explore/featured", nil)
	if err := ops.SetRoles(ctx, pool, "bola@taskiem.test", []ops.Role{ops.ReadOnly}, "cli:test"); err != nil {
		t.Fatal(err)
	}
	c.must(403, "GET", "/v1/ops/tenants", nil)
	c.must(403, "GET", "/v1/ops/reports", nil)
	if err := ops.SetRoles(ctx, pool, "bola@taskiem.test", nil, "cli:test"); err == nil {
		t.Error("no roles at all was taken")
	}

	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO catalogue_reviewers (email, added_by) VALUES ($1, $2)`, "bola@taskiem.test", "cli:test"); err != nil {
		t.Fatal(err)
	}
	c.must(200, "GET", "/v1/ops/catalogue/queue", nil)
	c.must(403, "GET", "/v1/ops/catalogue/publishers", nil)
	if can := toJSON(c.must(200, "GET", "/v1/ops/me", nil)["can"]); !strings.Contains(can, "connectors.view") {
		t.Errorf("a reviewer can: %s", can)
	}
}

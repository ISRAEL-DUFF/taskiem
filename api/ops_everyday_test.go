package api_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/holidays"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/settlements"
)

// raw changes the database as nothing in the app does.
func (w *world) raw(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}

// Finance gives a day the government declared: a payout due before it is not
// late for it, and it can be taken off again.
func TestAPublicHolidayIsGiven(t *testing.T) {
	w := contentWorld(t)
	t.Cleanup(func() { holidays.Set(nil); holidays.SetServer(nil) })
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	eng, _ := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)

	// A working day nothing is known of, some weeks from now.
	day, err := time.Parse(time.DateOnly, inDays(30))
	if err != nil {
		t.Fatal(err)
	}
	for !holidays.Working(day) || !holidays.Working(day.AddDate(0, 0, 1)) || !holidays.Working(day.AddDate(0, 0, -1)) {
		day = day.AddDate(0, 0, 1)
	}
	d := day.Format(time.DateOnly)
	set := func(want int, day, what string, body map[string]any) map[string]any {
		t.Helper()
		return fin.change(fk, want, "/v1/ops/holidays/"+day+"/"+what, "ops.holiday."+what, day, body)
	}
	eng.must(403, "GET", "/v1/ops/holidays", nil)
	set(422, d, "add", map[string]any{"name": " "})
	set(409, time.Now().AddDate(1, 0, 0).Format("2006")+"-12-25", "add", map[string]any{"name": "Christmas"})
	set(422, inDays(-20), "add", map[string]any{"name": "Long ago"})
	set(422, "2090-03-01", "add", map[string]any{"name": "Far off"})
	set(404, "yesterday", "add", map[string]any{"name": "What day"})
	set(409, d, "remove", map[string]any{})
	fin.must(403, "POST", "/v1/ops/holidays/"+d+"/add", map[string]any{"name": "Eid"})

	next := day.AddDate(0, 0, 1).Add(9 * time.Hour)
	if got := settlements.LateBefore(next); !got.Equal(day) {
		t.Fatalf("before: late before %v", got)
	}
	set(204, d, "add", map[string]any{"name": "  Eid  al-Fitr "})
	if got := settlements.LateBefore(next); !got.Equal(day.AddDate(0, 0, -1)) {
		t.Errorf("a payout due the day before a holiday is late the day after it: %v", got)
	}
	set(409, d, "add", map[string]any{"name": "Again"})
	recorded(t, w, "ops.holiday.add")

	// The list has it, what is worked out, and the server's.
	server, _ := holidays.Parse(day.AddDate(0, 0, 1).Format(time.DateOnly))
	holidays.SetServer(server)
	from := map[string]string{}
	last := ""
	for _, x := range fin.must(200, "GET", "/v1/ops/holidays", nil)["holidays"].([]any) {
		h := x.(map[string]any)
		from[h["name"].(string)] = h["from"].(string)
		if h["day"].(string) < last {
			t.Errorf("%s is after %s", h["day"], last)
		}
		last = h["day"].(string)
	}
	if from["Eid al-Fitr"] != "staff" || from["Christmas Day"] != "known" || from["Easter Monday"] != "known" || from["Public holiday"] != "server" {
		t.Errorf("the list: %v", from)
	}
	set(422, d, "remove", map[string]any{"reason": " "})
	set(204, d, "remove", map[string]any{"reason": "The government moved it"})
	if holidays.On(day) != "" {
		t.Error("it is still a holiday")
	}
	recorded(t, w, "ops.holiday.remove")
}

var timesAndIDs = regexp.MustCompile(`\d{4}-\d\d-\d\dT[0-9:.]+Z|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}`)

// A company whose payouts cannot be read, or a terminal's sales, is shown by
// whose it is and what kind of fault, never what was answered.
func TestPayoutReadsThatFail(t *testing.T) {
	w := opsWorld(t)
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	sup.must(403, "GET", "/v1/ops/payout-reads", nil)
	if fin.needs()["payout_reads"] {
		t.Error("Home tells of payouts that cannot be read, with none")
	}
	add := func(name, channel, status string, failures int, said any) string {
		t.Helper()
		id := tenantOf(t, w.tenant(t, name, strings.ToLower(strings.Fields(name)[0])+"@reads.test"))
		connector, account, _ := strings.Cut(channel, "/")
		w.raw(t, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, mode) VALUES (gen_random_uuid(), $1, 'prod', $2, $3, 'api_key', $4, 'live')`, id, connector, account, status)
		w.raw(t, `INSERT INTO money_settlement_reads (tenant_id, channel, name, last_run_at, last_ok_at, failures, last_error) VALUES ($1, $2, 'Its name', now(), now() - interval '2 days', $3, $4)`, id, channel, failures, said)
		return id
	}
	add("Fine Foods", "paystack/main", "active", 0, nil)
	add("Hiccup Stores", "paystack/main", "active", 2, "http 503: later")
	add("Gone Stores", "paystack/main", "disabled", 9, "http 401: bad key")
	broken := add("Broken Shop", "paystack/main", "active", 3, "paystack: http 401: Invalid key for Ada, balance 5000")
	pos := add("Till Shop", "moniepoint_pos/shop", "active", 0, nil)
	for serial, failures := range map[string]int{"2070AAA": 0, "2070BBB": 4} {
		var why any
		if failures > 0 {
			why = "http 404: terminal 2070BBB unknown"
		}
		w.raw(t, `INSERT INTO money_terminal_reads (tenant_id, channel, terminal, last_ok_at, failures, last_error) VALUES ($1, 'moniepoint_pos/shop', $2, now(), $3, $4)`, pos, serial, failures, why)
	}
	out := fin.must(200, "GET", "/v1/ops/payout-reads", nil)
	seen := map[string]map[string]any{}
	for _, x := range out["failing"].([]any) {
		seen[x.(map[string]any)["tenant"].(map[string]any)["id"].(string)] = x.(map[string]any)
	}
	if len(seen) != 2 || seen[broken] == nil || seen[pos] == nil {
		t.Fatalf("failing: %v", toJSON(out))
	}
	if f, _ := seen[broken]["fault"].(map[string]any); f["class"] != "credential" || f["connector"] != "paystack" || f["http"] != 401.0 {
		t.Errorf("the kind of fault: %v", seen[broken])
	}
	if x := seen[pos]; x["terminals"] != 2.0 || x["terminals_failing"] != 1.0 || x["fault"] != nil || x["terminal_fault"] == nil {
		t.Errorf("the terminals: %v", x)
	}
	// Times and ids aside: a clock at 17.207008 is no terminal's number.
	if s := timesAndIDs.ReplaceAllString(toJSON(out), ""); strings.Contains(s, "5000") || strings.Contains(s, "2070") || strings.Contains(s, "Gone") {
		t.Errorf("more than staff may read: %s", s)
	}
	for _, x := range out["companies"].([]any) {
		c := x.(map[string]any)
		if c["connector"] == "paystack" && (c["read"] != 3.0 || c["failing"] != 1.0) {
			t.Errorf("paystack: %v", c)
		}
	}
	if !fin.needs()["payout_reads"] {
		t.Error("Home does not tell of them")
	}
}

// Phones are counted once each by the version their app says it is; two raise
// the lowest served, never above what is in the stores, and one lowers it.
func TestTheLowestAppVersion(t *testing.T) {
	ctx := context.Background()
	w := contentWorld(t)
	w.tenant(t, "Ada Foods", "ada@apps.test")
	anon := &client{t: t, base: w.base}
	phone := func(platform, version string) *client {
		t.Helper()
		var hdr []string
		if version != "" {
			hdr = []string{"X-Taskiem-App", version}
		}
		out := anon.must(200, "POST", "/v1/auth/login", map[string]any{"email": "ada@apps.test", "password": "correct horse battery", "bearer": true,
			"device": map[string]any{"id": uuid.NewString(), "name": "Tecno", "platform": platform}})
		c := &client{t: t, base: w.base, token: out["token"].(string)}
		// A sign-in is itself a use: an hour later the app is heard again.
		w.raw(t, `UPDATE sessions SET last_used_at = now() - interval '2 hours' WHERE token_hash = sha256($1::bytea)`, []byte(c.token))
		c.must(200, "GET", "/v1/me", nil, hdr...)
		return c
	}
	eng, ek := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	two, tk := enrolOperator(t, w, "two@taskiem.test", ops.Engineer)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	sup.must(403, "GET", "/v1/ops/app-versions", nil)
	minimum := func() string { return anon.must(200, "GET", "/v1/app/config", nil)["min_version"].(string) }
	raise := func(want int, v string) string {
		t.Helper()
		return eng.askTo(ek, want, "app.minimum", "app", "It loses drafts", map[string]any{"version": v})
	}
	raise(409, "1.1.0") // no phone at all: nothing says it is in the stores
	phone("android", "")
	phone("android", "1.0.0")
	phone("android", "1.10.0+ab12cd")
	phone("android", "1.2.0")
	phone("ios", "1.2.0")
	phone("ios", "9.9.9'; DROP")

	seen := map[any][2]float64{}
	var order []any
	for _, x := range eng.must(200, "GET", "/v1/ops/app-versions", nil)["versions"].([]any) {
		v := x.(map[string]any)
		seen[v["version"]] = [2]float64{v["android"].(float64), v["ios"].(float64)}
		order = append(order, v["version"])
	}
	if seen["1.10.0"] != [2]float64{1, 0} || seen["1.2.0"] != [2]float64{1, 1} || seen[nil] != [2]float64{1, 1} || len(seen) != 4 || order[0] != "1.10.0" || order[3] != nil {
		t.Fatalf("versions: %v in %v", seen, order)
	}

	raise(400, "2")
	raise(409, "0.0.1")  // below the lowest served
	raise(409, "1.10.0") // no iPhone has it
	raise(409, "3.0.0")
	q := raise(201, "1.2.0")
	raise(409, "1.2.0") // it waits already
	if out := eng.must(200, "GET", "/v1/ops/app-versions", nil); out["asked"] != "Version 1.2.0" {
		t.Errorf("asked: %v", out["asked"])
	}
	if d := two.requests("waiting")[0].(map[string]any)["detail"].(map[string]any); d["older"] != 3.0 || d["phones"] != 6.0 || d["was"] != "0.1.0" {
		t.Errorf("what the second person reads: %v", d)
	}
	eng.decide(ek, 403, q, "approve", "")
	if minimum() != "0.1.0" {
		t.Error("asking raised it")
	}
	two.decide(tk, 200, q, "approve", "")
	if got := minimum(); got != "1.2.0" {
		t.Errorf("the lowest served is %s", got)
	}
	recorded(t, w, "ops.app.minimum")

	// One lowers it at once; what was asked against the old one falls.
	lower := func(want int, v string) {
		t.Helper()
		two.change(tk, want, "/v1/ops/app-versions/lower", "ops.app.lower", v, map[string]any{"version": v})
	}
	w.raw(t, `UPDATE sessions SET app_version = '1.10.0' WHERE device_platform = 'ios' AND app_version IS NOT NULL`)
	q = raise(201, "1.10.0")
	lower(409, "1.2.0")
	lower(422, "one")
	lower(204, "1.0.0")
	if got := minimum(); got != "1.0.0" {
		t.Errorf("lowered to %s", got)
	}
	two.decide(tk, 409, q, "approve", "")
	recorded(t, w, "ops.app.lower")
	past := eng.must(200, "GET", "/v1/ops/app-versions", nil)["past"].([]any)
	if len(past) != 2 || past[0].(map[string]any)["was"] != "1.2.0" {
		t.Errorf("what it was before: %v", past)
	}

	// Signing in says it at once, and going to another side keeps it.
	version := func(tok string) (v *string) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT app_version FROM sessions WHERE token_hash = sha256($1::bytea)`, []byte(tok)).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	in := anon.must(200, "POST", "/v1/auth/login", map[string]any{"email": "ada@apps.test", "password": "correct horse battery", "bearer": true,
		"device": map[string]any{"id": uuid.NewString(), "name": "Tecno", "platform": "android"}}, "X-Taskiem-App", "1.10.0")
	if v := version(in["token"].(string)); v == nil || *v != "1.10.0" {
		t.Errorf("signing in kept %v", v)
	}
	var moved string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT taskiem_auth_session_move(sha256($1::bytea), sha256('moved'::bytea), NULL, '')::text`, []byte(in["token"].(string))).Scan(&moved); err != nil || moved != "true" {
		t.Fatalf("moved: %s %v", moved, err)
	}
	if v := version("moved"); v == nil || *v != "1.10.0" {
		t.Errorf("going to the person's own side kept %v", v)
	}

	// A phone unused for a month counts no more, and the same phone in two
	// accounts is one.
	w.raw(t, `UPDATE sessions SET last_used_at = now() - interval '31 days' WHERE app_version = '1.2.0'`)
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(DISTINCT device_id) FROM sessions WHERE true AND last_used_at > now() - interval '30 days'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	got := 0.0
	for _, x := range eng.must(200, "GET", "/v1/ops/app-versions", nil)["versions"].([]any) {
		got += x.(map[string]any)["android"].(float64) + x.(map[string]any)["ios"].(float64)
	}
	if got != float64(n) {
		t.Errorf("%v phones, not %d", got, n)
	}
}

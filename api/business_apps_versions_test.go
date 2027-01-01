package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// A version for some people first (docs/spec/business-apps.md §9.7): the
// business's own people have it, the same few of the rest, then everyone;
// and back to an earlier one with one press.
func TestBusinessAppSomeFirst(t *testing.T) {
	w := newAppWorld(t)
	w.owner.must(409, "POST", "/v1/app/rollout", map[string]any{"to": "none"})
	w.live(t)
	add := func(n int) (*client, string) {
		c, _, _, _ := w.person(t, fmt.Sprintf("+23480311191%02d", n))
		c.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{}})
		return c, ""
	}
	var people []*client
	for i := range 8 {
		c, _ := add(i)
		people = append(people, c)
	}
	put := func(about, to string, want int) map[string]any {
		t.Helper()
		d := w.gorro.Document()
		d["about"] = about
		w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": w.owner.must(200, "GET", "/v1/app", nil)["rev"]})
		return w.owner.must(want, "POST", "/v1/app/publish", map[string]any{"to": to})
	}
	about := func(c *client) string {
		t.Helper()
		return c.must(200, "GET", "/v1/me/apps/gorro", nil)["app"].(map[string]any)["about"].(string)
	}
	have := func(words string) (n int) {
		t.Helper()
		for _, c := range people {
			if about(c) == words {
				n++
			}
		}
		return n
	}
	was := about(people[0])

	put("Second", "few", 400)
	out := put("Second", "team", 200)
	if out["some"].(map[string]any)["version"] != float64(2) || out["live"].(map[string]any)["version"] != float64(1) || out["some_to"] != "team" || out["changed"] != false {
		t.Fatalf("for the team only: %v", out)
	}
	if n := have("Second"); n != 0 {
		t.Fatalf("%d who are not of the business have it", n)
	}
	// One of the business's own people, in their own chat, has it.
	var one uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT person_id FROM app_customers WHERE tenant_id = $1 ORDER BY added_at LIMIT 1`, w.tenant).Scan(&one); err != nil {
		t.Fatal(err)
	}
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'viewer')`, w.tenant, one)
	if n := have("Second"); n != 1 {
		t.Fatalf("%d of the business's own people have it", n)
	}
	w.exec(t, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`, w.tenant, one)

	w.owner.must(200, "POST", "/v1/app/rollout", map[string]any{"to": "half"})
	n := have("Second")
	if want := w.count(t, `SELECT count(*) FROM app_customers WHERE tenant_id = $1 AND taskiem_app_version_of($1, 1, 2, 50, person_id) = 2`, w.tenant); n != want {
		t.Fatalf("%d have it, not the %d it was given to", n, want)
	}
	if of := w.count(t, `SELECT count(*) FROM generate_series(1, 2000) i WHERE taskiem_app_version_of($1, 1, 2, 10, md5(i::text)::uuid) = 2`, w.tenant); of < 120 || of > 280 {
		t.Fatalf("one in ten of 2,000: %d", of)
	}
	for _, c := range people {
		saysApp(t, c, "/gorro balance", "sorry")
	}
	v := w.owner.must(200, "GET", "/v1/app/versions", nil)
	some := v["some"].(map[string]any)
	if some["people"] != float64(n) || some["of"] != float64(8) || some["to"] != "half" || some["asked"] != float64(n) || some["live_asked"] != float64(8-n) {
		t.Fatalf("how it does (%d have it): %v", n, some)
	}
	if s := toJSON(v["versions"]); !strings.Contains(s, "How it looks changed") || !strings.Contains(s, "The first version") {
		t.Fatalf("the versions: %s", s)
	}
	w.owner.must(409, "POST", "/v1/app/back", map[string]any{"version": 2})
	w.owner.must(200, "POST", "/v1/app/rollout", map[string]any{"to": "none"})
	if have(was) != 8 {
		t.Fatal("taken back, and some still have it")
	}

	// Another given to one in ten, then to everyone.
	put("Third", "some", 200)
	out = w.owner.must(200, "POST", "/v1/app/rollout", map[string]any{"to": "everyone"})
	if out["live"].(map[string]any)["version"] != float64(3) || out["some"] != nil || have("Third") != 8 {
		t.Fatalf("for everyone: %v", out)
	}
	// Back to the first: 2 was never everyone's.
	w.owner.must(409, "POST", "/v1/app/back", map[string]any{"version": 2})
	out = w.owner.must(200, "POST", "/v1/app/back", map[string]any{"version": 1})
	if out["live"].(map[string]any)["version"] != float64(1) || out["changed"] != true || have(was) != 8 {
		t.Fatalf("back: %v", out)
	}
	saysApp(t, people[0], "/gorro balance", "sorry")
	// The next one published counts on from the last.
	if out = put("Fourth", "", 200); out["live"].(map[string]any)["version"] != float64(4) {
		t.Fatalf("after going back: %v", out["live"])
	}
	// One with an older address is not gone back to with a press.
	d := w.gorro.Document()
	d["connection"].(map[string]any)["url"] = d["connection"].(map[string]any)["url"].(string) + "?v=2"
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": w.owner.must(200, "GET", "/v1/app", nil)["rev"]})
	if out = w.owner.must(200, "POST", "/v1/app/publish", nil); out["live"].(map[string]any)["version"] != float64(5) {
		t.Fatalf("another address on the same host: %v", out)
	}
	w.owner.must(409, "POST", "/v1/app/back", map[string]any{"version": 4})
	if s := toJSON(w.owner.must(200, "GET", "/v1/app/versions", nil)); !strings.Contains(s, "Older address") {
		t.Fatalf("why not: %s", s)
	}
}

// A day it closes: people are told when it is set and a week before, each
// once, told again when it is not to close, and it closes by itself.
func TestBusinessAppClosesOnADay(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	lagos, _ := time.LoadLocation("Africa/Lagos")
	d := time.Now().In(lagos)
	clock := time.Date(d.Year(), d.Month(), d.Day(), 6, 0, 0, 0, lagos)
	w.srv.AppNow = func() time.Time { return clock }
	tolu, _, _, _ := w.person(t, "+2348031119150")
	ada, _, _, _ := w.person(t, "+2348031119151")
	for _, c := range []*client{tolu, ada} {
		c.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{}})
	}
	round := func(want int) {
		t.Helper()
		if n, err := w.srv.RunAppClosings(t.Context()); err != nil || n != want {
			t.Fatalf("told %d, want %d: %v", n, want, err)
		}
	}
	cards := func(c *client, view string) (n int) {
		t.Helper()
		for _, x := range appCards(t, c.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
			if x["view"] == view {
				n++
			}
		}
		return n
	}
	day := func(n int) string { return clock.AddDate(0, 0, n).Format(time.DateOnly) }
	w.owner.must(422, "PUT", "/v1/app/closing", map[string]any{"on": day(0), "totp": w.code()})
	w.owner.must(403, "PUT", "/v1/app/closing", map[string]any{"on": day(20)})
	if out := w.owner.must(200, "PUT", "/v1/app/closing", map[string]any{"on": day(20), "totp": w.code()}); out["closes_on"] != day(20) {
		t.Fatalf("the day: %v", out)
	}
	round(0) // 6 am: nobody is woken
	clock = clock.Add(3 * time.Hour)
	round(2)
	round(0)
	if cards(tolu, "closing") != 1 {
		t.Fatal("told once")
	}
	if c := saysApp(t, tolu, "/gorro balance", "sorry"); c["closes_on"] != day(20) {
		t.Fatalf("a card until then: %v", c)
	}
	if a := tolu.must(200, "GET", "/v1/me/apps/gorro", nil)["app"].(map[string]any); a["closes_on"] != day(20) {
		t.Fatalf("the app: %v", a)
	}
	w.owner.must(200, "PUT", "/v1/app/closing", map[string]any{"on": ""})
	round(2)
	round(0)
	// Told that it stays; and the card that said it closes says so no more.
	if s, c := cards(ada, "staying"), cards(ada, "closing"); s != 2 || c != 0 {
		t.Fatalf("told that it stays: %d, still closing: %d", s, c)
	}
	last := day(20)
	w.owner.must(200, "PUT", "/v1/app/closing", map[string]any{"on": last, "totp": w.code()})
	round(2)
	// Someone who adds it now is shown the day as they do, and not told again.
	kemi, _, _, _ := w.person(t, "+2348031119152")
	kemi.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{}})
	round(0)
	if l := (&client{t: t, base: w.base}).must(200, "GET", "/v1/app-links/gorro", nil); l["closes_on"] != last {
		t.Fatalf("the link: %v", l)
	}
	kemi.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	clock = clock.AddDate(0, 0, 13)
	ada.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	round(1)
	clock = clock.AddDate(0, 0, 7) // the last day itself
	round(0)
	saysApp(t, tolu, "/gorro balance", "sorry")
	clock = clock.AddDate(0, 0, 1)
	round(0)
	if c := saysApp(t, tolu, "/gorro balance", "trouble"); c["trouble"] != "closed" {
		t.Fatalf("closed: %v", c)
	}
	if out := w.owner.must(200, "GET", "/v1/app", nil); out["status"] != "closed" || out["closes_on"] != nil {
		t.Fatalf("closed: %v", out)
	}
	w.owner.must(409, "GET", "/v1/app/qr", nil)
}

// Another word waits for Taskiem while an earlier version is given to
// everyone, or gone back to: one word at a time is the business's.
func TestBusinessAppWordWaits(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119160")
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": []string{}})
	publish := func(change map[string]any, body any) map[string]any {
		t.Helper()
		d := w.gorro.Document()
		for k, v := range change {
			d[k] = v
		}
		w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": w.owner.must(200, "GET", "/v1/app", nil)["rev"]})
		return w.owner.must(200, "POST", "/v1/app/publish", body)
	}
	publish(map[string]any{"about": "Second"}, nil)
	publish(map[string]any{"about": "Third"}, map[string]any{"to": "half"})
	w.owner.must(409, "POST", "/v1/app/rollout", map[string]any{"to": "everyone", "version": 2})
	w.exec(t, `UPDATE app_handles SET live_at = now() - interval '400 days' WHERE tenant_id = $1`, w.tenant)
	if out := publish(map[string]any{"handle": "gorrosave"}, map[string]any{"totp": w.code()}); out["waiting"] == nil {
		t.Fatalf("another word waits: %v", out)
	}
	if out := w.owner.must(200, "GET", "/v1/app", nil); out["some"] != nil {
		w.owner.must(409, "POST", "/v1/app/rollout", map[string]any{"to": "everyone", "version": 3})
	}
	out := w.owner.must(200, "POST", "/v1/app/back", map[string]any{"version": 1})
	if out["live"].(map[string]any)["version"] != float64(1) || out["waiting"] != nil {
		t.Fatalf("back: %v", out)
	}
	saysApp(t, tolu, "/gorro balance", "sorry")
	if n := w.count(t, `SELECT count(*) FROM business_app_versions WHERE tenant_id = $1 AND state = 'withdrawn' AND document ->> 'handle' = 'gorrosave'`, w.tenant); n != 1 {
		t.Fatalf("%d taken back", n)
	}
	publish(map[string]any{"about": "Fifth"}, nil)
}

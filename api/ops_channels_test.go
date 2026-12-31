package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// channelsWorld is a WhatsApp world with the staff console on.
func channelsWorld(t *testing.T) *waWorld {
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	w.srv.Channels = &channelwatch.Recorder{Pool: w.env.Store.Pool}
	return w
}

func (w *waWorld) channel(t *testing.T, c *opsClient, name string) map[string]any {
	t.Helper()
	for _, x := range c.must(200, "GET", "/v1/ops/health/channels", nil)["channels"].([]any) {
		if m := x.(map[string]any); m["channel"] == name {
			return m
		}
	}
	return nil
}

func (w *waWorld) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// WhatsApp is switched off at Meta: an Engineer sees it on the page and on
// Home, with what Meta answered, before anyone reports it.
func TestWhatsAppSwitchedOffIsSeen(t *testing.T) {
	ctx := context.Background()
	w := channelsWorld(t)
	eng, key := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	content, _ := enrolOperator(t, w.world, "con@taskiem.test", ops.Content)
	check := []channelwatch.Check{{Channel: channelwatch.WhatsApp, Ask: func(ctx context.Context) (channelwatch.Found, error) {
		h, err := w.wa.Client.Health(ctx)
		return channelwatch.Found{Note: h.Note()}, err
	}}}
	need := func() float64 {
		t.Helper()
		for _, n := range eng.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
			if m := n.(map[string]any); m["key"] == "channels" {
				return m["count"].(float64)
			}
		}
		return 0
	}
	w.srv.Channels.Round(ctx, check)
	if c := w.channel(t, eng, "whatsapp"); c["state"] != "ok" || need() != 0 {
		t.Fatalf("before: %v", c)
	}
	w.graph.SetHealth(waPNID, "CONNECTED", "RED")
	w.srv.Channels.Round(ctx, check)
	if c := w.channel(t, eng, "whatsapp"); c["state"] != "look" || need() != 1 {
		t.Errorf("poor quality: %v", c)
	}

	w.graph.Revoke(waPNID)
	for range 2 {
		w.srv.Channels.Round(ctx, check)
		w.exec(t, `UPDATE channel_health SET check_bad_since = check_bad_since - interval '2 minutes'`)
	}
	if c := w.channel(t, eng, "whatsapp"); c["state"] != "down" || c["error"] == nil || need() != 1 {
		t.Errorf("switched off: %v", c)
	}
	if c := w.channel(t, sup, "whatsapp"); c["state"] != "down" || c["error"] != nil {
		t.Errorf("to Support: %v", c)
	}
	content.must(403, "GET", "/v1/ops/health/channels", nil)

	// Taken off on purpose: only once nothing checks it.
	const off = "/v1/ops/health/channels/whatsapp/off"
	body := func(c *opsClient, reason, target string) map[string]any {
		k := key
		if c == sup {
			k = sk
		}
		return map[string]any{"reason": reason, "step_up": c.stepUp(k, "ops.channel.off", target)}
	}
	sup.must(403, "POST", off, body(sup, "x", "whatsapp"))
	eng.must(403, "POST", off, map[string]any{"reason": "x"})
	eng.must(403, "POST", off, body(eng, "x", "email"))
	eng.must(422, "POST", off, body(eng, " ", "whatsapp"))
	eng.must(404, "POST", "/v1/ops/health/channels/pigeon/off", map[string]any{"reason": "x"})
	eng.must(409, "POST", off, body(eng, "x", "whatsapp"))
	w.exec(t, `UPDATE channel_health SET checked_at = now() - interval '1 hour'`)
	if c := w.channel(t, eng, "whatsapp"); c["state"] != "gone" {
		t.Errorf("not checked: %v", c)
	}
	eng.must(204, "POST", off, body(eng, "We moved to another number", "whatsapp"))
	if c := w.channel(t, eng, "whatsapp"); c["state"] != "off" || c["off_why"] != "We moved to another number" || need() != 0 {
		t.Errorf("taken off: %v", c)
	}
	if c := w.channel(t, sup, "whatsapp"); c["off_why"] != nil || c["off_by"] != nil {
		t.Errorf("taken off, to Support: %v", c)
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.channel.off' AND target = 'whatsapp' AND detail->>'reason' = 'We moved to another number'`) != 1 {
		t.Error("not in the record")
	}
}

// What becomes of the shared number's messages says whether WhatsApp takes
// them; a person's own reason, or a business's own number, does not.
func TestStatusesSayHowWhatsAppIs(t *testing.T) {
	w := channelsWorld(t)
	status := func(pnid, status string, code int) {
		t.Helper()
		body := `{"object":"whatsapp_business_account","entry":[{"id":"1","changes":[{"field":"messages","value":{"messaging_product":"whatsapp",` +
			`"metadata":{"display_phone_number":"15550001111","phone_number_id":"` + pnid + `"},"statuses":[{"id":"wamid.x","status":"` + status + `","recipient_id":"2348031112222"`
		if code != 0 {
			body += `,"errors":[{"code":` + itoa(code) + `,"title":"no"}]`
		}
		body += `}]}}]}]}`
		if got := w.deliver(t, []byte(body), whatsapp.Sign(waSecret, []byte(body))); got != 200 {
			t.Fatalf("delivery: %d", got)
		}
		w.srv.WaitBackground()
	}
	fails := func() int {
		t.Helper()
		return w.one(t, `SELECT COALESCE(max(send_fails), 0) FROM channel_health WHERE channel = 'whatsapp'`)
	}
	status(waPNID, "failed", 131026) // not on WhatsApp
	if fails() != 0 {
		t.Error("a person's reason counts")
	}
	status(waPNID, "failed", 131042)
	status(waPNID, "failed", 131042)
	if fails() != 2 {
		t.Errorf("not paid for: %d", fails())
	}
	status("999999999", "delivered", 0)
	if fails() != 2 {
		t.Error("another number's message counts")
	}
	status(waPNID, "delivered", 0)
	if fails() != 0 {
		t.Error("one that went through does not end it")
	}
}

// A business's own number that is abused: one person switches it off at
// once, and a second is needed to put it on again.
func TestABusinesssOwnNumberSwitchedOff(t *testing.T) {
	ctx := context.Background()
	w := channelsWorld(t)
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	w.graph.AddNumber(pnB, tokB, "+234 800 000 0002")
	alpha, beta := w.tenant(t, "Alpha", "owner@alpha.test"), w.tenant(t, "Beta", "owner@beta.test")
	number := func(pnid, waba, tok string) map[string]any {
		return map[string]any{"phone_number_id": pnid, "waba_id": waba, "access_token": tok, "own_app": false}
	}
	alpha.must(200, "PUT", "/v1/whatsapp/number", number(pnA, "300000000000001", tokA))
	id := tenantID(t, alpha)
	eng, key := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	two, tk := enrolOperator(t, w.world, "two@taskiem.test", ops.Engineer)
	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	one := func(c *opsClient) map[string]any {
		t.Helper()
		l := c.must(200, "GET", "/v1/ops/health/numbers", nil)["numbers"].([]any)
		if len(l) != 1 {
			t.Fatalf("numbers: %v", l)
		}
		return l[0].(map[string]any)
	}
	own := func() bool {
		t.Helper()
		p, err := w.wa.ForTenant(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return p.Own()
	}

	// Asked every hour: what Meta answers is on the page, and on the business's.
	w.graph.SetHealth(pnA, "RESTRICTED", "RED")
	_ = w.wa.PollTemplates(ctx)
	if n := one(eng); n["status"] != "restricted" || n["quality"] != "red" || !strings.Contains(n["error"].(string), "restricted") || n["business"] != "Alpha" {
		t.Errorf("restricted: %v", n)
	}
	if n := one(sup); n["error"] != "" {
		t.Errorf("restricted, to Support: %v", n)
	}
	if v := alpha.must(200, "GET", "/v1/whatsapp/number", nil); !strings.Contains(v["problem"].(string), "restricted") || v["stopped"] != false {
		t.Errorf("the business's page: %v", v)
	}
	w.graph.SetHealth(pnA, "CONNECTED", "GREEN")
	_ = w.wa.PollTemplates(ctx)
	if n := one(eng); n["error"] != nil || n["ok_at"] == nil {
		t.Errorf("works again: %v", n)
	}

	path := "/v1/ops/health/numbers/" + id.String() + "/stop"
	sup.must(403, "POST", path, map[string]any{"reason": "x", "step_up": sup.stepUp(sk, "ops.whatsapp.stop", id.String())})
	eng.must(403, "POST", path, map[string]any{"reason": "x"})
	eng.askTo(key, 409, "whatsapp.start", id.String(), "It is not off", nil)
	if !own() {
		t.Fatal("not its own number")
	}
	eng.must(204, "POST", path, map[string]any{"reason": "It sends scams", "step_up": eng.stepUp(key, "ops.whatsapp.stop", id.String())})
	if own() {
		t.Error("still sends from its own number")
	}
	eng.must(409, "POST", path, map[string]any{"reason": "x", "step_up": eng.stepUp(key, "ops.whatsapp.stop", id.String())})
	if n := one(eng); n["stop_reason"] != "It sends scams" || n["stopped_by"] != "operator:eng@taskiem.test" {
		t.Errorf("stopped: %v", n)
	}
	if n := one(sup); n["stopped_at"] == nil || n["stop_reason"] != nil {
		t.Errorf("stopped, to Support: %v", n)
	}
	// The business cannot connect any, nor can another connect that one, and
	// taking it out does not lift it.
	if v := alpha.must(200, "GET", "/v1/whatsapp/number", nil); v["stopped"] != true {
		t.Errorf("the business's page: %v", v)
	}
	alpha.must(403, "PUT", "/v1/whatsapp/number", number(pnB, "300000000000002", tokB))
	alpha.must(204, "DELETE", "/v1/whatsapp/number", nil)
	alpha.must(403, "PUT", "/v1/whatsapp/number", number(pnA, "300000000000001", tokA))
	beta.must(403, "PUT", "/v1/whatsapp/number", number(pnA, "300000000000001", tokA))
	if n := one(eng); n["connected_at"] != nil || n["number"] == "" {
		t.Errorf("disconnected since: %v", n)
	}
	w.srv.WaitBackground()
	if w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'whatsapp.number.stop' AND detail->>'reason' = 'It sends scams'`, id) != 1 ||
		w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.whatsapp.stop' AND target = $1`, id.String()) != 1 {
		t.Error("not in both records")
	}
	if w.one(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title LIKE '%WhatsApp number is switched off%' AND body NOT LIKE '%scams%'`, id) != 1 {
		t.Error("its owner was not told")
	}

	q := eng.askTo(key, 201, "whatsapp.start", id.String(), "They put it right", nil)
	if n := one(two); n["asked"] != true {
		t.Errorf("asked: %v", n)
	}
	eng.decide(key, 403, q, "approve", "")
	two.decide(tk, 200, q, "approve", "")
	alpha.must(200, "PUT", "/v1/whatsapp/number", number(pnA, "300000000000001", tokA))
	if !own() {
		t.Error("lifted, and it cannot use its own number")
	}
	// Still connected when it is lifted: on again by itself.
	eng.must(204, "POST", path, map[string]any{"reason": "Again", "step_up": eng.stepUp(key, "ops.whatsapp.stop", id.String())})
	two.decide(tk, 200, eng.askTo(key, 201, "whatsapp.start", id.String(), "Right again", nil), "approve", "")
	if !own() || one(eng)["stopped_at"] != nil {
		t.Error("lifted, and still off")
	}
	w.srv.WaitBackground()
}

// An Engineer sees the shared number's templates, asks Meta, and submits
// those it does not have; Meta's refusal is shown.
func TestStaffSubmitTemplates(t *testing.T) {
	const waba = "300000000000099"
	w := channelsWorld(t)
	eng, key := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	sup, _ := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	submit := func(want int, name string) map[string]any {
		t.Helper()
		return eng.must(want, "POST", "/v1/ops/health/templates/"+name+"/submit", map[string]any{"reason": "New one", "step_up": eng.stepUp(key, "ops.template.submit", name)})
	}
	if v := eng.must(200, "GET", "/v1/ops/health/templates", nil); v["tracked"] != false || v["whatsapp"] != true {
		t.Errorf("no account known: %v", v)
	}
	refuses(t, submit(409, "all"), "TASKIEM_WHATSAPP_WABA_ID")
	refuses(t, eng.must(409, "POST", "/v1/ops/health/templates/check", nil), "TASKIEM_WHATSAPP_WABA_ID")

	w.wa.WABA = waba
	w.graph.StrictTemplates(waba)
	of := func(v map[string]any, name string) map[string]any {
		t.Helper()
		for _, x := range v["templates"].([]any) {
			if m := x.(map[string]any); m["name"] == name {
				return m
			}
		}
		t.Fatalf("no %s", name)
		return nil
	}
	sup.must(403, "POST", "/v1/ops/health/templates/check", nil)
	if v := eng.must(200, "POST", "/v1/ops/health/templates/check", nil); v["tracked"] != true || of(v, "taskiem_invoice")["status"] != "not_submitted" {
		t.Errorf("checked: %v", v)
	}
	eng.must(403, "POST", "/v1/ops/health/templates/taskiem_invoice/submit", map[string]any{"reason": "x"})
	submit(404, "nope")
	if v := submit(200, "taskiem_invoice"); of(v, "taskiem_invoice")["status"] != "pending" {
		t.Errorf("submitted: %v", of(v, "taskiem_invoice"))
	}
	refuses(t, submit(409, "taskiem_invoice"), "Meta has this template already")
	w.graph.SetTemplateStatus(waba, "taskiem_invoice", "REJECTED", "INVALID_FORMAT")
	eng.must(200, "POST", "/v1/ops/health/templates/check", nil)
	if m := of(sup.must(200, "GET", "/v1/ops/health/templates", nil), "taskiem_invoice"); m["status"] != "rejected" || m["reason"] != "INVALID_FORMAT" {
		t.Errorf("rejected: %v", m)
	}
	v := submit(200, "all")
	for _, x := range v["templates"].([]any) {
		if m := x.(map[string]any); m["status"] == "not_submitted" {
			t.Errorf("not submitted with all: %v", m["name"])
		}
	}
	refuses(t, submit(409, "all"), "submitted already")
	if w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.template.submit' AND detail->>'reason' = 'New one'`) != 2 {
		t.Error("not in the record")
	}
	// The token ends: Meta's words are shown.
	w.graph.Revoke(waPNID)
	w.wa.Client.Token = "madeup-token"
	refuses(t, eng.must(409, "POST", "/v1/ops/health/templates/check", nil), "Meta refused")
}

// A USSD caller who is answered shows that it works.
func TestCallersSayHowUSSDIs(t *testing.T) {
	r := newUSSDRig(t, 1)
	r.edges[0].Channels = &channelwatch.Recorder{Pool: r.w.env.Store.Pool}
	if st, body := r.dial(t, 0, "s1", "+2348031234567", "*384*1#", ""); st != 200 || body == "" {
		t.Fatalf("%d %s", st, body)
	}
	r.edges[0].WaitBackground()
	if r.w.one(t, `SELECT count(*) FROM channel_health WHERE channel = 'ussd' AND came_at IS NOT NULL AND sent_ok_at IS NOT NULL AND send_fails = 0 AND checked_at IS NULL`) != 1 {
		t.Error("the caller is not seen")
	}
}

package api_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/costs"
	"github.com/israel-duff/taskiem/engine/ops"
)

// What was used is priced as staff say, from the day they say; codes by way
// and country; AI by business, with people's own spaces never named.
func TestCostsAndPrices(t *testing.T) {
	w := channelsWorld(t)
	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	eng, ek := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	sup, _ := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	biz := tenantID(t, w.tenant(t, "Alpha", "owner@alpha.test")).String()
	own := tenantID(t, w.tenant(t, "Ada Secret", "ada@own.test")).String()
	w.exec(t, `UPDATE tenants SET kind = 'personal' WHERE id = $1`, own)
	lagos, _ := time.LoadLocation("Africa/Lagos")
	now := time.Now().In(lagos)
	month, first := now.Format("2006-01"), now.Format("2006-01")+"-01"
	last := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0).Format("2006-01")
	w.exec(t, `DELETE FROM platform_usage`)
	w.exec(t, `INSERT INTO platform_usage (day, kind, item, use, country, done, failed, units, output) VALUES
		($1, 'ai', 'anthropic/m', '', '', 5, 1, 3000000, 1000000), ($1, 'sms', 'termii', 'code', '234', 10, 2, 10, 0), ($1, 'sms', 'termii', '', '234', 1, 0, 3, 0),
		($1, 'telegram', 'message', 'code', '', 4, 0, 4, 0), ($2, 'sms', 'termii', '', '234', 1, 0, 7, 0)`, first, last+"-15")
	for _, x := range []struct {
		tenant string
		in     int
	}{{biz, 1000000}, {own, 500000}} {
		w.exec(t, `INSERT INTO ai_interactions (id, tenant_id, round, kind, actor, provider, model, system_digest, messages, outcome, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_tokens, created_at)
			VALUES (gen_random_uuid(), $1, 0, 'intent', 'x', 'anthropic', 'm', 'd', '[]', 'answer', $2, 0, 0, 0, $2, ($3::date + time '12:00') AT TIME ZONE 'Africa/Lagos')`, x.tenant, x.in, first)
	}

	needs := func() string {
		raw, _ := json.Marshal(fin.must(200, "GET", "/v1/ops/home/needs", nil))
		return string(raw)
	}
	if !strings.Contains(needs(), `"prices"`) {
		t.Errorf("Home does not ask for prices: %s", needs())
	}
	d := fin.must(200, "GET", "/v1/ops/costs", nil)
	if d["month"] != month || d["whole"] != false || d["naira"] != 0.0 || len(d["things"].([]any)) != 2 {
		t.Fatalf("with no prices: %v", d)
	}

	set := func(c *opsClient, want int, kind, item, country, from, currency string, prices map[string]any) map[string]any {
		t.Helper()
		k := fk
		if c == eng {
			k = ek
		}
		return c.must(want, "POST", "/v1/ops/costs/prices", map[string]any{"kind": kind, "item": item, "country": country, "from": from, "currency": currency, "prices": prices, "reason": "The price list",
			"step_up": c.stepUp(k, "ops.price.set", strings.Join([]string{kind, item, country, from}, "/"))})
	}
	unit := func(v any) map[string]any { return map[string]any{"unit": v} }
	four := map[string]any{"input": 1, "output": 2, "cache_write": 1.25, "cache_read": 0.1}
	set(fin, 204, "rate", "USD", "", first, "NGN", unit(1000))
	set(fin, 204, "ai", "anthropic/m", "", first, "USD", four)
	set(fin, 204, "sms", "termii", "", last+"-01", "NGN", unit(9))
	set(fin, 204, "sms", "termii", "", last+"-01", "NGN", unit(4)) // in place of it
	set(fin, 204, "sms", "termii", "234", first, "NGN", unit(5))
	d = fin.must(200, "GET", "/v1/ops/costs", nil)
	// 3m in at $1 and 1m out at $2, and 13 parts at ₦5; last month 7 at ₦4.
	if d["naira"] != 5065.0 || d["whole"] != true {
		t.Fatalf("the month: %v %v", d["naira"], d["whole"])
	}
	months := d["months"].([]any)
	if len(months) != 12 || months[1].(map[string]any)["naira"] != 28.0 || months[1].(map[string]any)["month"] != last {
		t.Errorf("the months: %v", months[:2])
	}
	codes, _ := json.Marshal(d["codes"])
	if len(d["codes"].([]any)) != 2 || !strings.Contains(string(codes), `"country":"234","done":10,"failed":2,"naira":50,"output":0,"units":10,"way":"sms"`) {
		t.Errorf("the codes: %s", codes)
	}
	b := d["businesses"].([]any)
	if len(b) != 1 || b[0].(map[string]any)["name"] != "Alpha" || b[0].(map[string]any)["naira"] != 1000.0 || d["people"].(map[string]any)["naira"] != 500.0 || d["own"].(map[string]any)["naira"] != 3500.0 {
		t.Errorf("whose: %v people %v own %v", b, d["people"], d["own"])
	}
	if raw, _ := json.Marshal(d); strings.Contains(string(raw), "Ada Secret") || strings.Contains(string(raw), own) {
		t.Error("a person's own space is named")
	}
	if strings.Contains(needs(), `"prices"`) {
		t.Errorf("Home still asks: %s", needs())
	}
	if got := fin.must(200, "GET", "/v1/ops/costs?month="+last, nil); got["naira"] != 28.0 || got["month"] != last {
		t.Errorf("last month: %v", got["naira"])
	}
	fin.must(400, "GET", "/v1/ops/costs?month=2020-01", nil)
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.price.set' AND detail->'before'->'prices'->>'unit' = '9' AND detail->'prices'->>'unit' = '4' AND detail->>'reason' = 'The price list'`); n != 1 {
		t.Error("the record does not have what it was before")
	}

	// Taken away: any country's holds again. Twice is once.
	set(fin, 204, "sms", "termii", "234", first, "NGN", map[string]any{})
	if got := fin.must(200, "GET", "/v1/ops/costs", nil)["naira"]; got != 5052.0 {
		t.Errorf("without its own price: %v", got)
	}
	refuses(t, set(fin, 409, "sms", "termii", "234", first, "NGN", map[string]any{}), "no price from that day")

	// What cannot be a price.
	for _, bad := range []struct {
		kind, item, country, from, currency string
		prices                              map[string]any
	}{
		{"rate", "USD", "", first, "NGN", unit(0)}, {"rate", "GBP", "", first, "NGN", unit(5)}, {"email", "x", "", first, "NGN", unit(5)},
		{"ai", "anthropic/m", "", first, "USD", unit(5)}, {"ai", "anthropic/m", "234", first, "USD", four}, {"sms", "termii", "abc", first, "NGN", unit(5)},
		{"sms", "termii", "", "soon", "NGN", unit(5)}, {"sms", "termii", "", "2199-01-01", "NGN", unit(5)}, {"sms", "termii", "", first, "EUR", unit(5)},
		{"sms", "termii", "", first, "NGN", unit(-1)}, {"sms", "termii", "", first, "NGN", unit(0.0000001)}, {"sms", "termii", "", first, "NGN", unit(1e12)},
	} {
		fin.must(422, "POST", "/v1/ops/costs/prices", map[string]any{"kind": bad.kind, "item": bad.item, "country": bad.country, "from": bad.from, "currency": bad.currency, "prices": bad.prices, "reason": "x"})
	}
	refuses(t, set(fin, 409, "sms", "never-used", "", first, "NGN", unit(5)), "nothing of that name")
	fin.must(422, "POST", "/v1/ops/costs/prices", map[string]any{"kind": "sms", "item": "termii", "from": first, "currency": "NGN", "prices": unit(5), "reason": " "})

	// An Engineer sees it and gives no price; Support sees none of it.
	eng.must(200, "GET", "/v1/ops/costs", nil)
	set(eng, 403, "sms", "termii", "", first, "NGN", unit(1))
	sup.must(403, "GET", "/v1/ops/costs", nil)
}

// A price that begins in the middle of a month splits whose AI it was, too.
func TestABusinessCostsWhatItsDaysDid(t *testing.T) {
	w := channelsWorld(t)
	fin, _ := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	biz := tenantID(t, w.tenant(t, "Alpha", "owner@alpha.test")).String()
	m := time.Now().UTC().AddDate(0, 0, -time.Now().UTC().Day()) // the last day of last month
	month := m.Format("2006-01")
	for i, day := range []string{month + "-05", month + "-20"} {
		w.exec(t, `INSERT INTO platform_prices (kind, item, part, from_day, currency, price, set_by) VALUES ('ai', 'a/m', 'input', $1, 'NGN', $2, 'x')`, day, 10*(i+1))
		w.exec(t, `INSERT INTO ai_interactions (id, tenant_id, round, kind, actor, provider, model, system_digest, messages, outcome, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_tokens, created_at)
			VALUES (gen_random_uuid(), $1, 0, 'intent', 'x', 'a', 'm', 'd', '[]', 'answer', 1000000, 0, 0, 0, 1000000, ($2::date + time '00:30') AT TIME ZONE 'Africa/Lagos')`, biz, day)
	}
	b := fin.must(200, "GET", "/v1/ops/costs?month="+month, nil)["businesses"].([]any)
	if len(b) != 1 || b[0].(map[string]any)["naira"] != 30.0 {
		t.Errorf("whose: %v", b)
	}
}

// A sign-in code is counted by the way it went.
func TestCodesAreCounted(t *testing.T) {
	w := channelsWorld(t)
	rec := &costs.Recorder{Pool: w.env.DB.App}
	w.srv.WhatsApp.Costs = rec
	(&client{t: t, base: w.base}).must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": "+2348012345678"})
	rec.Flush()
	if n := w.one(t, `SELECT count(*) FROM platform_usage WHERE kind = 'whatsapp' AND item = 'authentication' AND use = 'code' AND country = '234' AND done = 1`); n != 1 {
		t.Error("the code is not counted")
	}
}

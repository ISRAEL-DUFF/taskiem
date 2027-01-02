package api_test

import (
	"strings"
	"testing"
)

const previewFlow = `{"schema":"wd/v1","id":"wf_myorder","version":1,"name":"My order","trigger":{"type":"manual"},
	"inputs":{"schema":{"type":"object","properties":{"stage":{"type":"string","title":"Stage"}}}},
	"outputs":[
	  {"name":"item","type":"string","title":"Item","description":"Item","public":true,"value":"=steps.look.output.item"},
	  {"name":"stage","type":"string","title":"Stage","description":"Stage","public":true,"value":"=steps.look.output.stage"},
	  {"name":"paid_kobo","type":"integer","title":"Paid","description":"Paid","public":true,"value":"=steps.look.output.paid"},
	  {"name":"members","type":"list","title":"Members","description":"Members","public":true,"value":"=steps.look.output.members"},
	  {"name":"card_no","type":"string","title":"Member number","description":"Number","public":true,"x-pii":"account_number","value":"=steps.look.output.no"},
	  {"name":"cost","type":"string","title":"Cost","description":"Cost","value":"=steps.look.output.cost"}],
	"tool":{"name":"My order","command":"my-order","about":"Where it is","answer":{"type":"text","text":"=outputs.stage"}},
	"steps":[{"id":"look","type":"transform","config":{"output":{"item":"Agbada","stage":"=trigger.body.stage","paid":6000000,"no":"MEMBER-77123","cost":"it cost us 400",
	  "members":[{"name":"Ada","status":"Paid","turn":true},{"name":"Bola","status":"Not yet"}]}}}]}`

func outputsOf(change map[string]map[string]any) []any {
	out := []any{}
	for _, o := range []map[string]any{
		{"name": "item", "type": "string", "title": "Item", "public": true},
		{"name": "stage", "type": "string", "title": "Stage", "public": true},
		{"name": "paid_kobo", "type": "integer", "title": "Paid", "public": true},
		{"name": "members", "type": "list", "title": "Members", "public": true},
		{"name": "card_no", "type": "string", "title": "Member number", "public": true, "x-pii": "account_number"},
		{"name": "cost", "type": "string", "title": "Cost"},
	} {
		o["description"], o["value"] = o["title"], "=steps.look.output."+o["name"].(string)
		for k, v := range change[o["name"].(string)] {
			o[k] = v
		}
		out = append(out, o)
	}
	return out
}

// The picture beside "What should it say back?": made-up values before the
// first run, then the last run's, drawn as the customer would see it and
// never showing more than they or the one asking may see.
func TestAnswerPreview(t *testing.T) {
	w := newDoorShopWorld(t)
	wf := publishFlow(t, w.owner, previewFlow)
	at := "/v1/workflows/" + wf + "/answer-preview"
	steps := map[string]any{"type": "steps", "title": "=outputs.item", "stages": []any{"Measured", "Cutting", "Ready"}, "now": "=outputs.stage"}
	see := func(c *client, answer map[string]any, change map[string]map[string]any) (map[string]any, string) {
		t.Helper()
		got := c.must(200, "POST", at, map[string]any{"answer": answer, "outputs": outputsOf(change), "name": "My order", "for": "customers"})
		return got, toJSON(got)
	}

	// Never run: a whole picture, and nothing says it is real.
	got, raw := see(w.owner, steps, nil)
	if got["run_at"] != nil || got["note"] != nil || !strings.Contains(raw, `{"state":"now","title":"Cutting"}`) {
		t.Errorf("made up steps: %s", raw)
	}
	for _, a := range []map[string]any{
		{"type": "people", "title": "Week 4", "from": "members", "item": map[string]any{"name": "=item.name", "state": "=item.status", "turn": "=item.turn"}, "states": map[string]any{"Paid": "done", "Owing": "late"}},
		{"type": "progress", "title": "Paid", "value": "=outputs.paid_kobo", "target": "10000000", "money": true},
		{"type": "home", "tiles": []any{map[string]any{"label": "Paid", "amount": "=outputs.paid_kobo"}}},
		{"type": "list", "from": "members", "item": map[string]any{"title": "=item.name", "amount": "=item.fee"}},
	} {
		if got, raw := see(w.owner, a, nil); got["note"] != nil || got["answer"].(map[string]any)["type"] != a["type"] {
			t.Errorf("made up %s: %s", a["type"], raw)
		}
	}

	runs := w.owner.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{"stage": "Cutting"}})
	w.env.Drain(t)
	if runs["run_id"] == nil && runs["id"] == nil {
		t.Fatalf("no run: %v", runs)
	}
	got, raw = see(w.owner, steps, nil)
	if got["run_at"] == nil || !strings.Contains(raw, `"title":"Agbada"`) || !strings.Contains(raw, `{"state":"done","title":"Measured"}`) {
		t.Errorf("the last run's: %s", raw)
	}
	people := map[string]any{"type": "people", "title": "Week 4", "from": "members", "item": map[string]any{"name": "=item.name", "state": "=item.status"}, "states": map[string]any{"Paid": "done"}}
	got, raw = see(w.owner, people, nil)
	if note, _ := got["note"].(string); !strings.Contains(note, "“Not yet”") || toJSON(got["parts"]) != `["name","status","turn"]` || toJSON(got["words"]) != `["Paid","Not yet"]` {
		t.Errorf("its rows: %s", raw)
	}

	// Only what is marked public, and what is personal stays masked even
	// where the draft says it is not.
	line := func(name string) map[string]any {
		return map[string]any{"type": "card", "title": "T", "lines": []any{map[string]any{"label": "L", "value": "=outputs." + name}}}
	}
	if _, raw = see(w.owner, line("cost"), nil); strings.Contains(raw, "400") {
		t.Errorf("not public: %s", raw)
	}
	if got, raw = see(w.owner, line("card_no"), map[string]map[string]any{"card_no": {"x-pii": ""}}); got["run_at"] == nil || strings.Contains(raw, "MEMBER") {
		t.Errorf("personal: %s", raw)
	}
	// What asks for a secret is shown to nobody, and it says so.
	if got, raw = see(w.owner, map[string]any{"type": "text", "text": "Reply with your PIN"}, nil); got["answer"] != nil || got["note"] == nil {
		t.Errorf("a secret: %s", raw)
	}
	// An output newer than the run, or someone who may not read runs: made up.
	if got, raw = see(w.owner, line("colour"), nil); got["run_at"] != nil {
		t.Errorf("newer than the run: %s", raw)
	}
	blind := keyFor(t, w.owner, "", "workflow.edit", "workflow.read")
	if got, raw = see(blind, steps, nil); got["run_at"] != nil || strings.Contains(raw, "Agbada") {
		t.Errorf("without leave to read runs: %s", raw)
	}
	other := w.world.tenant(t, "Other Stores", "owner@otherstores.test")
	other.must(404, "POST", at, map[string]any{"answer": steps, "outputs": outputsOf(nil), "name": "My order"})
}

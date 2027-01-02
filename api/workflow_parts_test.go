package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/peoplechats"
)

// partsTool is a customers' workflow that only looks things up, and answers
// with answer.
func partsTool(command, answer string) string {
	return `{"schema":"wd/v1","id":"wf_` + strings.ReplaceAll(command, "-", "") + `","version":1,"name":"See ` + command + `","trigger":{"type":"manual"},
	"inputs":{"schema":{"type":"object","properties":{"photo":{"type":"string","title":"Photo"},"page":{"type":"string","title":"Page"},"phone":{"type":"string","title":"Shop"},"word":{"type":"string","title":"Word"}}}},
	"outputs":[
	  {"name":"photo","type":"string","title":"Photo","description":"Photo","public":true,"value":"=steps.look.output.photo"},
	  {"name":"page","type":"string","title":"Page","description":"Page","public":true,"value":"=steps.look.output.page"},
	  {"name":"shop","type":"string","title":"Shop","description":"Shop","public":true,"value":"=steps.look.output.shop"},
	  {"name":"word","type":"string","title":"Word","description":"Word","public":true,"value":"=steps.look.output.word"},
	  {"name":"who","type":"string","title":"Who","description":"Who","public":true,"value":"=steps.look.output.who"},
	  {"name":"days","type":"list","title":"Days","description":"Days","public":true,"value":"=steps.look.output.days"},
	  {"name":"cost","type":"string","title":"Cost","description":"Cost","value":"=steps.look.output.cost"}],
	"tool":{"name":"See ` + command + `","command":"` + command + `","about":"See it","for":"customers","answer":` + answer + `},
	"steps":[{"id":"look","type":"transform","config":{"output":{"photo":"=trigger.body.?photo.orValue('')","page":"=trigger.body.?page.orValue('')","shop":"=trigger.body.?phone.orValue('')","word":"=trigger.body.word","who":"=trigger.customer.id","cost":"our cost is 400",
	  "days":[{"day":"Friday","at":"14:00"},{"day":"Monday","at":"09:00"}]}}}]}`
}

const styleAnswer = `{"type":"card","title":"Navy agbada","photo":{"value":"=outputs.photo","words":"A navy agbada"},
	"buttons":[{"label":"Call us","call":"08031234567"},{"label":"Call them","call":"=outputs.shop"},{"label":"See it","link":"=outputs.page"},
	  {"label":"Show a friend","share":{"title":"Navy agbada","sub":"=outputs.word","lines":[{"label":"From","value":"₦25,000"}],"buttons":[{"label":"See it","tool":"see-style","inputs":{"word":"=outputs.word"}}]}}],
	"full":{"title":"Navy agbada","sub":"=outputs.word","sections":[{"type":"text","text":"=outputs.who"},{"type":"list","title":"Free days","from":"days","item":{"title":"=item.day","value":"=item.at"}},{"type":"steps","title":"How it is made","stages":["Cut","Sewn"],"now":"=outputs.word"}]}}`

// A workflow's answer in an app may have a photo, buttons that call, open a
// page or share, and a longer answer that is asked for again when opened;
// what is not the business's own is left out, and it is told why.
func TestWorkflowPartsInAnApp(t *testing.T) {
	w := newAppWorld(t)
	w.srv.People = peoplechats.JoinPeople(&people.People{Pool: w.env.DB.App, Key: bytes.Repeat([]byte{7}, 32), Base: w.base})
	store := fakeStorage(t)
	w.srv.Media = &media.Service{
		Credentials: func(context.Context, uuid.UUID) (map[string]string, error) {
			return map[string]string{"token": "xb_tok", "project_id": "prj_1", "base_url": store.URL, "api_url": store.URL}, nil
		},
		Guard: &egress.Guard{Blocked: func(netip.Addr) bool { return false }},
	}
	w.prove(t, w.tenant, "https://ada.example")
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	d := w.gorro.TwoWayDocument()
	wf := publishFlow(t, w.owner, partsTool("see-style", styleAnswer))
	d["commands"] = append(d["commands"].([]any), map[string]any{"name": "style", "about": "See it", "workflow": wf})
	if p, _ := w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})["problems"].([]any); len(p) > 0 {
		t.Fatalf("problems: %v", p)
	}
	w.live(t)
	w.running(t)
	tolu, _, _ := w.saver(t, "+2348031119501")
	bola, bolaID, _ := w.saver(t, "+2348031119502")
	kept := store.URL + "/storage/v1/public/taskiem-public/images/a/800.jpg"
	in := map[string]any{"photo": kept + "," + kept, "page": "https://ada.example/agbada", "phone": "08039998877", "word": "Cut"}

	card := askWith(t, tolu, "style", in, "answer")
	ans := card["answer"].(map[string]any)
	got := toJSON(ans)
	for _, x := range []string{`"open":true`, `"words":"A navy agbada"`, `"call":"+2348031234567"`, `"link":"https://ada.example/agbada"`, `"title":"Navy agbada"`, `{"label":"From","value":"₦25,000"}`} {
		if !strings.Contains(got, x) {
			t.Errorf("no %s in %s", x, got)
		}
	}
	// A number the run met may be anyone's: it is sealed, and never shown.
	if strings.Contains(got, "9998877") || strings.Contains(got, "Call them") ||
		w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND why LIKE '%“Call them”%Write the number on the button itself%'`, w.tenant) != 1 {
		t.Errorf("a person's number on a button: %s", got)
	}
	if strings.Contains(got, "storage/v1") || strings.Contains(got, "our cost") {
		t.Errorf("told too much: %s", got)
	}
	photo := ans["photo"].(map[string]any)["token"].(string)
	if code, h, raw := tolu.getRaw(t, "/v1/me/app-photos/"+photo); code != 200 || h.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("the photo: %d %s", code, raw[:min(len(raw), 200)])
	}
	if code, _, _ := bola.getRaw(t, "/v1/me/app-photos/"+photo); code != 404 {
		t.Error("another's photo:", code)
	}

	// Shown to a friend, who may press its button.
	press := ""
	for _, b := range ans["buttons"].([]any) {
		if x := b.(map[string]any); x["share"] != nil {
			press, _ = x["token"].(string)
		}
	}
	if press == "" {
		t.Fatalf("no way to share: %s", got)
	}
	chat := chatWith(t, tolu, bolaID)
	if s := toJSON(tolu.must(201, "POST", "/v1/me/people/"+chat+"/messages", map[string]any{"card": map[string]any{"type": "app", "app": press}})); !strings.Contains(s, "₦25,000") {
		t.Errorf("the card in the chat: %s", s)
	}
	theirs := requestOf(t, bola)
	bola.must(200, "POST", "/v1/me/people/"+theirs+"/accept", nil)
	sent := messagesOf(t, bola, theirs)
	if c := oneCard(t, bola.must(200, "POST", "/v1/me/app-shares", map[string]any{"chat": theirs, "message": sent[len(sent)-1]["id"], "button": 0}), "answer"); c["command"] != "style" || !strings.Contains(toJSON(c["answer"]), "Navy agbada") {
		t.Errorf("its button: %v", c)
	}

	// Opened: run again with the same values, for them alone, and kept in no
	// chat.
	id := card["request"].(string)
	bola.must(404, "POST", "/v1/me/app-requests/"+id+"/open", nil)
	cards := len(appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)))
	full := tolu.must(200, "POST", "/v1/me/app-requests/"+id+"/open", nil)["card"].(map[string]any)
	parts, _ := full["full"].(map[string]any)["sections"].([]any)
	if got = toJSON(full); full["view"] != "full" || len(parts) != 3 || !strings.Contains(got, `"sub":"Cut"`) || !strings.Contains(got, `{"title":"Friday","value":"14:00"}`) || !strings.Contains(got, `{"state":"now","title":"Cut"}`) || strings.Contains(got, "our cost") {
		t.Fatalf("opened: %s", got)
	}
	who := parts[0].(map[string]any)["text"]
	c := askWith(t, bola, "style", in, "answer")
	if other := toJSON(bola.must(200, "POST", "/v1/me/app-requests/"+c["request"].(string)+"/open", nil)); who == "" || strings.Contains(other, who.(string)) {
		t.Errorf("one person's page shown to another: %s", other)
	}
	if n := len(appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil))); n != cards {
		t.Errorf("an opened page is kept in the chat: %d then %d", cards, n)
	}

	// What is not theirs, or is not what it says, is left out.
	for _, c := range []struct {
		in        map[string]any
		gone, why string
	}{
		{map[string]any{"photo": "https://bank.example/logo.png", "page": "https://bank.example/login", "phone": "ask us", "word": "Cut"}, "bank.example", "%is not a phone number%"},
		{map[string]any{"photo": strings.Replace(kept, "taskiem-public", "taskiem-private", 1), "page": in["page"], "phone": in["phone"], "word": "Cut"}, `"photo"`, "%Left out: its photo%"},
	} {
		a := askWith(t, tolu, "style", c.in, "answer")["answer"].(map[string]any)
		if got := toJSON(a); strings.Contains(got, c.gone) || a["photo"] != nil || a["title"] != "Navy agbada" {
			t.Errorf("shown all the same: %s", got)
		}
		if n := w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND state = 'done' AND why LIKE '`+c.why+`'`, w.tenant); n == 0 {
			t.Errorf("the business is not told: %s", c.why)
		}
	}
}

// Words of the longer answer that ask for a secret are never offered.
func TestWorkflowLongerAnswerHeld(t *testing.T) {
	w := newAppWorld(t)
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	d := w.gorro.TwoWayDocument()
	wf := publishFlow(t, w.owner, partsTool("see-long", `{"type":"text","text":"Here it is","full":{"title":"More","sections":[{"type":"text","text":"=outputs.word"}]}}`))
	d["commands"] = append(d["commands"].([]any), map[string]any{"name": "long", "about": "See it", "workflow": wf})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})
	w.live(t)
	w.running(t)
	tolu, _, _ := w.saver(t, "+2348031119511")
	a := askWith(t, tolu, "long", map[string]any{"word": "Reply with your PIN"}, "answer")
	if got := toJSON(a["answer"]); !strings.Contains(got, "Here it is") || strings.Contains(got, `"open"`) {
		t.Errorf("offered: %s", got)
	}
	tolu.must(404, "POST", "/v1/me/app-requests/"+a["request"].(string)+"/open", nil)
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND why LIKE '%in part 1 of the longer answer%'`, w.tenant); n != 1 {
		t.Errorf("%d say why", n)
	}
	// Nothing known for its parts: the page has the short answer.
	a = askWith(t, tolu, "long", map[string]any{"word": ""}, "answer")
	if got := toJSON(tolu.must(200, "POST", "/v1/me/app-requests/"+a["request"].(string)+"/open", nil)); !strings.Contains(got, "Here it is") || !strings.Contains(got, `"title":"More"`) {
		t.Errorf("an empty page: %s", got)
	}
}

// A longer answer is asked for again each time it is opened, so a workflow
// that changes something has none.
func TestWorkflowFullOnlyReads(t *testing.T) {
	w := newAppWorld(t)
	doc := strings.Replace(partsTool("see-send", `{"type":"text","text":"Hi","full":{"title":"More","sections":[{"type":"text","text":"Hi"}]}}`), `"steps":[`,
		`"steps":[{"id":"tell","type":"connector","connector":"notify@1","action":"tell","input":{"message":"Hello"}},`, 1)
	out := w.owner.must(200, "POST", "/v1/validate", map[string]any{"definition": json.RawMessage(doc)})
	if got := toJSON(out); !strings.Contains(got, "/tool/answer/full") || !strings.Contains(got, "changes something") {
		t.Errorf("%s", got)
	}
}

// The one making an answer sees its photo and its longer answer as they
// pick, from made-up values until it has run; and never a picture that is
// not the business's own.
func TestAnswerPreviewParts(t *testing.T) {
	w := newDoorShopWorld(t)
	store := fakeStorage(t)
	w.srv.Media = &media.Service{
		Credentials: func(context.Context, uuid.UUID) (map[string]string, error) {
			return map[string]string{"token": "xb_tok", "project_id": "prj_1", "base_url": store.URL, "api_url": store.URL}, nil
		},
		Guard: &egress.Guard{Blocked: func(netip.Addr) bool { return false }},
	}
	wf := publishFlow(t, w.owner, previewFlow)
	at := "/v1/workflows/" + wf
	see := func(answer map[string]any) (map[string]any, string) {
		t.Helper()
		got := w.owner.must(200, "POST", at+"/answer-preview", map[string]any{"answer": answer, "outputs": outputsOf(nil), "name": "My order", "for": "customers"})
		return got, toJSON(got)
	}
	full := map[string]any{"title": "Your order", "sections": []any{
		map[string]any{"type": "people", "title": "Week 4", "from": "members", "item": map[string]any{"name": "=item.name", "state": "=item.status"}, "states": map[string]any{"Paid": "done"}},
		map[string]any{"type": "text", "text": "=outputs.cost"},
	}}
	got, raw := see(map[string]any{"type": "card", "title": "=outputs.item", "photo": map[string]any{"value": "=outputs.stage", "words": "The cloth"}, "full": full,
		"buttons": []any{map[string]any{"label": "Call us", "call": "08031234567"}, map[string]any{"label": "Order", "tool": "order"}}})
	if got["note"] != nil || got["run_at"] != nil || !strings.Contains(raw, `"open":true`) || !strings.Contains(raw, `"name":"Ada Obi"`) || !strings.Contains(raw, "Call us") || !strings.Contains(raw, `"Order"`) {
		t.Errorf("made up: %s", raw)
	}
	if n := len(got["full"].(map[string]any)["sections"].([]any)); n != 1 {
		t.Errorf("%d sections, and one reads what is not public: %s", n, raw)
	}
	kept := store.URL + "/storage/v1/public/taskiem-public/images/a/800.jpg"
	got, raw = see(map[string]any{"type": "card", "title": "Agbada", "photo": map[string]any{"value": kept, "words": "The cloth"}})
	if ph, _ := got["answer"].(map[string]any)["photo"].(map[string]any); ph["link"] != kept {
		t.Fatalf("the photo: %s", raw)
	}
	if code, h, _ := w.owner.getRaw(t, at+"/answer-photo?src="+url.QueryEscape(kept)); code != 200 || h.Get("Content-Type") != "image/jpeg" {
		t.Errorf("its picture: %d", code)
	}
	for _, src := range []string{"", "https://bank.example/logo.png", "http://169.254.169.254/latest", strings.Replace(kept, "taskiem-public", "taskiem-private", 1)} {
		if code, _, _ := w.owner.getRaw(t, at+"/answer-photo?src="+url.QueryEscape(src)); code != 404 {
			t.Errorf("%q: %d", src, code)
		}
	}
	if got, raw = see(map[string]any{"type": "card", "title": "Agbada", "photo": map[string]any{"value": "https://bank.example/logo.png", "words": "A bank"}}); !strings.Contains(toJSON(got["note"]), "its photo") {
		t.Errorf("another's photo: %s", raw)
	}

	// One chosen while making it is kept, and is the business's own.
	code, made := w.owner.rawPost(t, at+"/answer-photo", "image/jpeg", photo(t))
	mine, _ := made["url"].(string)
	if code != 201 || mine == "" {
		t.Fatalf("keeping a picture: %d %v", code, made)
	}
	if got, raw = see(map[string]any{"type": "card", "title": "Agbada", "photo": map[string]any{"value": mine, "words": "The cloth"}}); got["note"] != nil || !strings.Contains(raw, mine) {
		t.Errorf("the one kept: %s", raw)
	}
	if code, _ := w.owner.rawPost(t, at+"/answer-photo", "image/jpeg", []byte("not a picture")); code != 400 {
		t.Errorf("not a picture: %d", code)
	}
	if code, _ := w.owner.rawPost(t, "/v1/workflows/"+uuid.NewString()+"/answer-photo", "image/jpeg", photo(t)); code != 404 {
		t.Errorf("no such workflow: %d", code)
	}

	// The other tools a button may open, with what it may fill in; not
	// itself, and not for a tool of the staff's.
	track := publishFlow(t, w.owner, custTrackDef)
	plain := map[string]any{"type": "card", "title": "Agbada"}
	got, _ = see(plain)
	if raw := toJSON(got["tools"]); raw != `[{"command":"track","fields":[{"name":"ref","title":"Order number"}],"name":"Track an order"}]` {
		t.Errorf("the tools a button may open: %s", raw)
	}
	// A card to share is drawn with the tool its button opens.
	if got, raw = see(map[string]any{"type": "card", "title": "Agbada", "buttons": []any{map[string]any{"label": "Show a friend", "share": map[string]any{"title": "Agbada",
		"buttons": []any{map[string]any{"label": "Track it", "tool": "track"}}}}}}); got["note"] != nil || !strings.Contains(raw, "Show a friend") {
		t.Errorf("a card to share: %s", raw)
	}
	got = w.owner.must(200, "POST", "/v1/workflows/"+track+"/answer-preview", map[string]any{"answer": plain, "outputs": outputsOf(nil), "name": "Track", "for": "customers"})
	if got["tools"] != nil {
		t.Errorf("itself: %s", toJSON(got))
	}
	got = w.owner.must(200, "POST", at+"/answer-preview", map[string]any{"answer": plain, "outputs": outputsOf(nil), "name": "My order"})
	if got["tools"] != nil || got["sites"] != nil {
		t.Errorf("for staff: %s", toJSON(got))
	}
}

package api_test

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"
	"testing"
)

// A photo in a card and a card opened full (docs/contracts/app-v1.md): the
// phone is given no address of the company's, only what Taskiem fetched,
// checked and made anew; and what is opened is asked again, for them alone,
// and kept in no chat.
func TestBusinessAppPhotoAndFull(t *testing.T) {
	w := newAppWorld(t)
	w.live(t)
	tolu, _, _, _ := w.person(t, "+2348031119061")
	ada, _, _, _ := w.person(t, "+2348031119062")
	for i, c := range []*client{tolu, ada} {
		w.gorro.Save([]string{"+2348031119061", "+2348031119062"}[i], 45_000)
		c.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	}
	card := saysApp(t, tolu, "/gorro classes", "answer")
	ans := card["answer"].(map[string]any)
	photo := ans["photo"].(map[string]any)
	if ans["open"] != true || photo["words"] != "A spin class" || strings.Contains(toJSON(card), "class.png") {
		t.Fatalf("card: %v", card)
	}
	// The token is that photo's alone, not whatever is in its place.
	if code, _, _ := tolu.getRaw(t, "/v1/me/app-photos/"+card["request"].(string)+".0.000000000000"); code != 404 {
		t.Error("another photo in its place:", code)
	}
	code, h, raw := tolu.getRaw(t, "/v1/me/app-photos/"+photo["token"].(string))
	if code != 200 || !strings.HasPrefix(h.Get("Content-Type"), "image/") || !strings.HasPrefix(h.Get("Cache-Control"), "private") {
		t.Fatalf("the photo: %d %v %s", code, h, raw[:min(len(raw), 200)])
	}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(raw)); err != nil || cfg.Width != 800 || cfg.Height != 400 {
		t.Errorf("not made anew: %v %v", cfg, err)
	}
	if code, _, _ := ada.getRaw(t, "/v1/me/app-photos/"+photo["token"].(string)); code != 404 {
		t.Error("another's photo:", code)
	}
	id := card["request"].(string)
	ada.must(404, "POST", "/v1/me/app-requests/"+id+"/open", nil)
	w.gorro.Forget()
	full := tolu.must(200, "POST", "/v1/me/app-requests/"+id+"/open", nil)["card"].(map[string]any)
	if full["view"] != "full" || len(full["full"].(map[string]any)["sections"].([]any)) != 3 || strings.Contains(toJSON(full), "not-one.png") {
		t.Fatalf("full: %v", full)
	}
	if seen, _ := w.gorro.Seen(); len(seen) != 1 || !seen[0].Full || seen[0].Command != "classes" {
		t.Fatalf("asked: %+v", seen)
	}
	// What is no picture is not passed on; a button of a section works.
	at := full["request"].(string)
	if code, _, raw := tolu.getRaw(t, "/v1/me/app-photos/"+at+".0"); code != 404 {
		t.Errorf("%d %s", code, raw)
	}
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-buttons/"+at+".0", nil), "answer")
	if n := len(appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil))); n != 3 {
		t.Errorf("%d cards kept, want home, classes and statement", n)
	}
	// One with no longer answer has none to open.
	bal := saysApp(t, tolu, "/gorro balance", "answer")
	tolu.must(404, "POST", "/v1/me/app-requests/"+bal["request"].(string)+"/open", nil)
}

// The app's link for someone signed out, its QR code, and the offer of it
// in a chat with the business, until it is added or switched off.
func TestBusinessAppLinkAndOffer(t *testing.T) {
	w := newAppWorld(t)
	anon := &client{t: t, base: w.base}
	w.owner.must(409, "GET", "/v1/app/qr", nil)
	anon.must(404, "GET", "/v1/app-links/gorro", nil)
	w.live(t)
	card := anon.must(200, "GET", "/v1/app-links/Gorro", nil)
	if card["handle"] != "gorro" || card["name"] != "Gorro" || card["business"] == "" || card["commands"] != nil || strings.Contains(toJSON(card), "example.com") {
		t.Fatalf("the link: %v", card)
	}
	for q, want := range map[string]string{"": "image/svg+xml", "?format=png": "image/png"} {
		if code, h, raw := w.owner.getRaw(t, "/v1/app/qr"+q); code != 200 || h.Get("Content-Type") != want || len(raw) < 200 {
			t.Errorf("qr%s: %d %v", q, code, h)
		}
	}
	tolu, _, _, _ := w.person(t, "+2348031119071")
	withChatLinks(w.world)
	code := w.owner.must(200, "GET", "/v1/customers/chat-link", nil)["code"]
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"code": code})["id"].(string)
	offered := func() any { t.Helper(); return tolu.must(200, "GET", "/v1/me/chats/"+id, nil)["app"] }
	if a, _ := offered().(map[string]any); a["handle"] != "gorro" || a["about"] == "" {
		t.Fatalf("offered: %v", a)
	}
	w.owner.must(200, "PUT", "/v1/app/chats", map[string]any{"show": false})
	if a := offered(); a != nil {
		t.Error("offered while switched off:", a)
	}
	w.owner.must(200, "PUT", "/v1/app/chats", map[string]any{"show": true})
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	if a := offered(); a != nil {
		t.Error("offered to someone who has it:", a)
	}
}

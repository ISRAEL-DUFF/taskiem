package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// drawnLines are the messages a drawn notification shows: "Musa: Good
// morning", or the words alone in a chat with one person.
func drawnLines(t *testing.T, d map[string]any) []string {
	t.Helper()
	raw, _ := d["lines"].(string)
	var ls []struct {
		From string `json:"from"`
		Text string `json:"text"`
		At   int64  `json:"at"`
	}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &ls); err != nil {
			t.Fatal(err)
		}
	}
	var out []string
	for i, l := range ls {
		if l.At == 0 || (i > 0 && l.At < ls[i-1].At) {
			t.Errorf("the lines are not oldest first: %v", ls)
		}
		if l.From != "" {
			l.Text = l.From + ": " + l.Text
		}
		out = append(out, l.Text)
	}
	return out
}

func lastDrawn(t *testing.T, fb *fakeFirebase, token string) map[string]any {
	t.Helper()
	got := fb.to(token)
	if len(got) == 0 {
		t.Fatal("nothing sent")
	}
	m := got[len(got)-1]
	if m["notification"] != nil {
		t.Errorf("a notification the phone would draw itself, beside the app's: %v", m["notification"])
	}
	return dataOf(m)
}

// drawsOn registers c's phone as an app that draws its notifications.
func drawsOn(t *testing.T, c *client, token string) string {
	t.Helper()
	return c.must(200, "PUT", "/v1/me/push", map[string]any{"kind": "fcm", "token": token, "platform": "android", "draws": 1})["added"].(string)
}

// asPhone makes c's session one of a phone's app, as signing in there does.
func asPhone(t *testing.T, w *world, user uuid.UUID) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE sessions SET device_id = $2, device_name = 'Tecno', device_platform = 'android' WHERE user_id = $1`, user, uuid.New()); err != nil {
		t.Fatal(err)
	}
}

func signsPushes(srv *api.Server) {
	srv.ChatLinks = &chatlinks.Links{Pool: srv.Store.Pool, Key: bytes.Repeat([]byte{8}, 32), Base: waPublicURL}
}

// An app that draws its notifications is sent a chat's unread messages
// together, for which business, with a token its own Reply and Mark as read
// use; one that does not is sent words, as before.
func TestPushDrawnBusinessChat(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.LoginBurst = 1000
	signsPushes(w.srv)
	seller, buyer, _, buyerID := linkedPair(t, w)
	link := buyer.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	const token, old = "fGx1:APA91bH_drawn-aaaaaaaaaaaaaaaaa", "fGx1:APA91bH_older-app-aaaaaaaaaaaaa"
	phone := phoneSession(t, w, "ada@bills.test")
	dev := drawsOn(t, phone, token)
	phoneSession(t, w, "ada@bills.test").must(200, "PUT", "/v1/me/push", map[string]any{"kind": "fcm", "token": old, "platform": "android"})
	send := func(text string) {
		seller.must(201, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{"text": text})
	}
	send("Good morning")
	send("Your *rice* is ready")
	pushSettle(t, w.srv)
	d := lastDrawn(t, fb, token)
	var name string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, buyerID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	ls := drawnLines(t, d)
	if d["title"] != "Dangote Stores" || d["in"] != name || d["group"] != "1" || len(ls) != 2 || !strings.HasSuffix(ls[0], ": Good morning") || !strings.HasSuffix(ls[1], ": Your rice is ready") {
		t.Fatalf("drawn: %v", d)
	}
	face, act := d["face"].(string), d["act"].(string)
	if ti, b := wordsOf(fb.to(old)[0]); ti != "Dangote Stores" || !strings.HasSuffix(b, "Your rice is ready") || dataOf(fb.to(old)[0])["lines"] != nil {
		t.Errorf("an older app: %q %q", ti, b)
	}

	// Its picture: no logo, so none (their letters are shown); a made-up
	// address the same.
	anon := &client{t: t, base: w.base}
	anon.must(404, "GET", face, nil)
	anon.must(404, "GET", "/v1/push/face/"+strings.Repeat("A", 119), nil)

	// Answered from the notification, with nobody signed in: said by the
	// person, once however often it is sent, and what was unread is read.
	id := uuid.NewString()
	reply := map[string]any{"token": act, "do": "reply", "text": "Send 10 bags", "id": id}
	anon.must(204, "POST", "/v1/push/act", reply)
	anon.must(204, "POST", "/v1/push/act", reply)
	said := 0
	for _, m := range buyer.must(200, "GET", "/v1/link-chats/"+link+"/messages", nil)["messages"].([]any) {
		if x := m.(map[string]any); x["body"] == "Send 10 bags" {
			said++
			if x["mine"] != true || x["sender_name"] == "" || x["sender_name"] == nil {
				t.Errorf("the reply: %v", x)
			}
		}
	}
	if said != 1 {
		t.Errorf("the reply was said %d times", said)
	}
	unread := func() float64 {
		return buyer.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["unread"].(float64)
	}
	if unread() != 0 {
		t.Error("answered, and still unread")
	}
	// Mark as read.
	send("And beans")
	pushSettle(t, w.srv)
	d = lastDrawn(t, fb, token)
	if ls := drawnLines(t, d); len(ls) != 1 || !strings.HasSuffix(ls[0], ": And beans") {
		t.Errorf("only what is unread: %v", ls)
	}
	anon.must(204, "POST", "/v1/push/act", map[string]any{"token": d["act"], "do": "read"})
	if unread() != 0 {
		t.Error("marked as read, and still unread")
	}

	// A picture's token answers nothing, nor one changed, nor a request
	// with nothing to do.
	bad := func(want int, body map[string]any) {
		t.Helper()
		anon.must(want, "POST", "/v1/push/act", body)
	}
	bad(401, map[string]any{"token": strings.TrimPrefix(face, "/v1/push/face/"), "do": "read"})
	bad(401, map[string]any{"token": "B" + act[1:], "do": "read"})
	bad(400, map[string]any{"token": act, "do": "pay"})
	bad(400, map[string]any{"token": act, "do": "reply", "text": "  ", "id": id})

	// The words hidden: only that the business wrote, and nothing to answer.
	phone.must(200, "PATCH", "/v1/me/push/"+dev, map[string]any{"preview": false})
	send("The code is 4412")
	pushSettle(t, w.srv)
	d = lastDrawn(t, fb, token)
	if d["title"] != "Dangote Stores" || d["body"] != "New message" || d["lines"] != nil || d["act"] != nil || d["in"] != nil {
		t.Errorf("the words hidden: %v", d)
	}

	// Signed out of the phone, its notification answers no more.
	phone.must(204, "POST", "/v1/auth/logout", nil)
	bad(401, map[string]any{"token": act, "do": "read"})
	bad(401, reply)
}

// A customer's name and words are opened as the notification is sent, and
// kept in neither the queue nor the bell.
func TestPushDrawnCustomerChat(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.LoginBurst = 1000
	signsPushes(w.srv)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	owner.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	const token, customer = "fGx1:APA91bH_customer-aaaaaaaaaaaaaaa", "+2348031112222"
	drawsOn(t, phoneSession(t, w, "owner@acme.test"), token)
	for _, text := range []string{"Do you deliver to Yaba?", "I want 2 bags"} {
		w.sendTo(t, "/channels/whatsapp", pnA, waSecret, customer, whatsapptest.Text(text))
	}
	var kept string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT string_agg(o::text, ' ') || (SELECT string_agg(n::text, ' ') FROM notifications n) FROM push_outbox o`).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(kept, "Yaba") || strings.Contains(kept, "bags") || strings.Contains(kept, "8031112222") {
		t.Errorf("a customer's words or number kept in the clear: %s", kept)
	}
	pushSettle(t, w.srv)
	d := lastDrawn(t, fb, token)
	if ls := drawnLines(t, d); d["title"] != "Someone" || len(ls) != 2 || ls[1] != "I want 2 bags" || d["group"] != nil || d["who"] != "Someone" { // the name they gave WhatsApp
		t.Fatalf("drawn: %v", d)
	}
	anon := &client{t: t, base: w.base}
	anon.must(204, "POST", "/v1/push/act", map[string]any{"token": d["act"], "do": "reply", "text": "Yes, we do", "id": uuid.New()})
	c := owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)
	if c["last"] != "Yes, we do" || c["last_mine"] != true || c["unread"] != float64(0) {
		t.Errorf("after the reply: %v", c)
	}
}

// People's and groups' messages, drawn and answered on the person's own side.
func TestPushDrawnPeople(t *testing.T) {
	w := newJoinedWorld(t)
	signsPushes(w.srv)
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	ada, adaID := w.many(t, "+2348039990081", "Ada Obi")
	bola, bolaID := w.many(t, "+2348039990082", "Bola Ade")
	adds(t, ada, bola)
	adds(t, bola, ada)
	const token = "fGx1:APA91bH_people-aaaaaaaaaaaaaaaaa"
	asPhone(t, w.world, bolaID)
	drawsOn(t, bola, token)
	anon := &client{t: t, base: w.base}

	chat := chatWith(t, ada, bolaID)
	send(t, ada, chat, "Hello Bola")
	send(t, ada, chat, "Are you home?")
	pushSettle(t, w.srv)
	d := lastDrawn(t, fb, token)
	if ls := drawnLines(t, d); d["title"] != "Ada Obi" || d["in"] != "You" || d["group"] != nil || strings.Join(ls, "|") != "Hello Bola|Are you home?" {
		t.Fatalf("a person's: %v", d)
	}
	anon.must(404, "GET", d["face"].(string), nil) // no photo
	anon.must(204, "POST", "/v1/push/act", map[string]any{"token": d["act"], "do": "reply", "text": "Yes, come", "id": uuid.New()})
	mine := bola.must(200, "POST", "/v1/me/people", map[string]any{"person_id": adaID})["id"].(string)
	last := bola.must(200, "GET", "/v1/me/people/"+mine+"/messages", nil)["messages"].([]any)
	if b := string(jsonOf(t, last)); !strings.Contains(b, "Yes, come") {
		t.Errorf("the reply is not there: %s", b)
	}

	gid, _ := newGroup(t, ada, "Trip", bolaID)
	gsend(t, ada, gid, "Bus at 6")
	gsend(t, ada, gid, "Bring water")
	pushSettle(t, w.srv)
	d = lastDrawn(t, fb, token)
	if ls := drawnLines(t, d); d["title"] != "Trip" || d["group"] != "1" || strings.Join(ls, "|") != "Ada Obi: Bus at 6|Ada Obi: Bring water" {
		t.Fatalf("a group's: %v", d)
	}
	anon.must(204, "POST", "/v1/push/act", map[string]any{"token": d["act"], "do": "reply", "text": "Okay", "id": uuid.New()})
	if b := gbodies(t, ada, gid); b[len(b)-1] != "Okay" {
		t.Errorf("the group: %v", b)
	}
	gsend(t, ada, gid, "Thanks")
	pushSettle(t, w.srv)
	d = lastDrawn(t, fb, token)
	if ls := drawnLines(t, d); strings.Join(ls, "|") != "Ada Obi: Thanks" {
		t.Errorf("answered is read: %v", ls)
	}
	anon.must(204, "POST", "/v1/push/act", map[string]any{"token": d["act"], "do": "read"})
	// Gone from the group: nothing said there any more.
	ada.must(204, "DELETE", "/v1/me/groups/"+gid+"/members/"+bolaID.String(), nil)
	if s, _ := anon.do("POST", "/v1/push/act", map[string]any{"token": d["act"], "do": "reply", "text": "Still here?", "id": uuid.New()}); s < 400 {
		t.Errorf("said in a group they left: %d", s)
	}
}

// A business's message to its customer in Taskiem: the business's face and
// name, on You.
func TestPushDrawnShopChat(t *testing.T) {
	w := newDoorShopWorld(t)
	withChatLinks(w.world)
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	w.srv.Answered = &chatlinks.Tell{Pool: w.env.DB.App, Links: w.srv.ChatLinks, Push: w.srv.PersonPusher()}
	tolu, _ := w.personIn(t, "+2348031110042")
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "Hello", "client_id": "h1"})
	thread := w.owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
	const token = "fGx1:APA91bH_shop-aaaaaaaaaaaaaaaaaaa"
	asPhone(t, w.world, userID(t, tolu))
	drawsOn(t, tolu, token)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"text": "Your jollof rice is ready", "client_id": "a1"})
	pushSettle(t, w.srv)
	d := lastDrawn(t, fb, token)
	if ls := drawnLines(t, d); d["title"] != "Mama's Kitchen" || d["in"] != "You" || len(ls) != 1 || !strings.HasSuffix(ls[0], "Your jollof rice is ready") {
		t.Fatalf("a shop's: %v", d)
	}
	anon := &client{t: t, base: w.base}
	anon.must(404, "GET", d["face"].(string), nil) // no logo
	anon.must(204, "POST", "/v1/push/act", map[string]any{"token": d["act"], "do": "reply", "text": "Coming now", "id": uuid.New()})
	if c := w.owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any); c["last"] != "Coming now" {
		t.Errorf("the business reads: %v", c)
	}
}

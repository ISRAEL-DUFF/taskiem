package api_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Chat tools, phase 1 (docs/spec/chat-tools.md): with the switch on, a
// message's recipients decide who gets it. Linked businesses it names get
// it, read by no command; "@Taskiem", or naming none, is Taskiem's; "..."
// still works. Off, nothing changes.
func TestChatToolsRouting(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	dangote, buyer, _, _ := linkedPair(t, w.waWorld)
	const buyerOn = "+2348010000721"
	w.bind(t, buyer, buyerOn)
	w.say(t, buyerOn, "links")
	link := func(c *client, other string) string {
		t.Helper()
		for _, x := range c.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any) {
			if m := x.(map[string]any); other == "" || m["name"] == other {
				return m["link"].(string)
			}
		}
		t.Fatalf("no conversation with %q", other)
		return ""
	}
	bua := w.tenant(t, "BUA Foods Plc", "b@tools.test")
	bua.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	buyer.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, bua), "role": "supplier"})
	bua.must(200, "POST", "/v1/links/"+bua.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)+"/accept", nil)
	w.srv.WaitBackground()
	bodies := func(c *client) []string {
		t.Helper()
		var out []string
		for _, x := range c.must(200, "GET", "/v1/link-chats/"+link(c, "")+"/messages", nil)["messages"].([]any) {
			if m := x.(map[string]any); m["kind"] != "card" {
				out = append(out, m["body"].(string))
			}
		}
		return out
	}
	notSent := func(text string) string {
		t.Helper()
		n, m := len(bodies(dangote)), len(bodies(bua))
		r := w.say(t, buyerOn, text)
		w.srv.WaitBackground()
		if strings.Contains(r, "Sent to") || len(bodies(dangote)) != n || len(bodies(bua)) != m {
			t.Fatalf("%q went to a business: %q", text, r)
		}
		return r
	}
	sent := func(text, want string) {
		t.Helper()
		if r := w.say(t, buyerOn, text); !strings.Contains(r, "✓ Sent to") || !strings.Contains(r, want) {
			t.Fatalf("%q: %q", text, r)
		}
		w.srv.WaitBackground()
	}

	// Off until turned on; only someone who manages members turns it on.
	if got := buyer.must(200, "GET", "/v1/settings/chat-tools", nil)["chat_tools"]; got != false {
		t.Fatalf("off at first: %v", got)
	}
	viewer := addMember(t, w.world, buyer, "vic", "viewer")
	viewer.must(403, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	if r := notSent("@Dangote how much is a bag of cement?"); !strings.Contains(r, "start it with *...*") {
		t.Fatalf("off, read as before: %q", r)
	}
	buyer.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	if got := viewer.must(200, "GET", "/v1/settings/chat-tools", nil)["chat_tools"]; got != true {
		t.Fatalf("on for everyone: %v", got)
	}

	// A business named: straight to it, no marker.
	sent("@Dangote how much is a bag of cement?", "*Dangote Stores*")
	sent("Hi @dangote, is the depot open\ntoday?", "*Dangote Stores*")
	sent("@Dangote @BUA price of cement this week?", "*Dangote Stores*, *BUA Foods Plc*")
	sent("... @Dangote the marker still works", "*Dangote Stores*")
	want := []string{"how much is a bag of cement?", "Hi dangote, is the depot open\ntoday?", "price of cement this week?", "the marker still works"}
	if got := bodies(dangote); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("what Dangote received: %q", got)
	}
	if got := bodies(bua); len(got) != 1 || got[0] != "price of cement this week?" {
		t.Fatalf("what BUA received: %q", got)
	}

	// Taskiem's: "@Taskiem" (anywhere, any case), naming no one, or naming
	// what is no linked business.
	notSent("@Taskiem @Dangote how much is a bag of cement?")
	notSent("what does @dangote charge, @taskiem?")
	notSent("links")
	notSent("@Nobody hello")
	notSent("cement @4500")
	if r := notSent("@Taskiem"); r == "" {
		t.Fatal("a lone @Taskiem is answered")
	}

	// Two businesses that "Dangote" could be: asked about, nothing sent.
	sugar := w.tenant(t, "Dangote Sugar", "s@tools.test")
	sugar.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	buyer.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, sugar), "role": "supplier"})
	sugar.must(200, "POST", "/v1/links/"+sugar.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)+"/accept", nil)
	w.srv.WaitBackground()
	if r := notSent("@Dangote price?"); !strings.Contains(r, "could be more than one") {
		t.Fatalf("ambiguous: %q", r)
	}

	// Someone who may not write to linked businesses sends nothing.
	const viewerOn = "+2348010000722"
	w.bind(t, viewer, viewerOn)
	w.say(t, viewerOn, "links")
	n := len(bodies(dangote))
	if r := w.say(t, viewerOn, "@Dangote Stores hello"); strings.Contains(r, "Sent to") || len(bodies(dangote)) != n {
		t.Fatalf("a viewer: %q", r)
	}

	// The web's Taskiem conversation follows the same rule.
	buyer.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "@Dangote Stores from the web"})
	w.srv.WaitBackground()
	if got := bodies(dangote); got[len(got)-1] != "from the web" {
		t.Fatalf("from the web's Taskiem conversation: %q", got[len(got)-1])
	}

	// A conversation with a business on the web: "@Taskiem" goes to the
	// person's own Taskiem conversation and to no business.
	dl, bl := link(buyer, "Dangote Stores"), link(buyer, "BUA Foods Plc")
	n = len(bodies(dangote))
	// What Taskiem answered stays here as a note only this side sees, and
	// a send repeated with its client id (its answer lost on the way, the
	// phone's outbox trying again) answers the same note, never asking
	// Taskiem again (the loop of 21 November 2026).
	asked := func() int {
		h := buyer.must(200, "GET", "/v1/taskiem-chat", nil)
		ms, _ := h["messages"].([]any)
		return len(ms)
	}
	before := asked()
	const client = "6f1d8b0e-0a5b-4d3e-9c1f-2b7a4e5d6c01"
	out := buyer.must(201, "POST", "/v1/link-chats/"+dl+"/messages", map[string]any{"text": "@Taskiem status", "client_id": client})
	if ms, _ := out["messages"].([]any); len(ms) == 0 {
		t.Fatalf("Taskiem's answer: %v", out)
	}
	note, _ := out["message"].(map[string]any)
	if note["kind"] != "taskiem" || note["asked"] != "@Taskiem status" || note["body"] == "" || note["mine"] != true {
		t.Fatalf("the note: %v", note)
	}
	after := asked()
	if after <= before {
		t.Fatalf("Taskiem's conversation: %d, was %d", after, before)
	}
	again := buyer.must(200, "POST", "/v1/link-chats/"+dl+"/messages", map[string]any{"text": "@Taskiem status", "client_id": client})
	if again["message"].(map[string]any)["id"] != note["id"] {
		t.Fatalf("a repeat made another note: %v", again)
	}
	if got := asked(); got != after {
		t.Fatalf("a repeat asked Taskiem again: %d, was %d", got, after)
	}
	conv := buyer.must(200, "GET", "/v1/link-chats/"+dl+"/messages", nil)
	ms, _ := conv["messages"].([]any)
	if last := ms[len(ms)-1].(map[string]any); last["id"] != note["id"] || last["kind"] != "taskiem" {
		t.Fatalf("the note in the conversation: %v", last)
	}
	// Not a message to reply to or react to.
	buyer.must(400, "POST", "/v1/link-chats/"+dl+"/messages", map[string]any{"text": "about that", "reply_to": note["id"]})
	if got := len(bodies(dangote)); got != n {
		t.Fatalf("Dangote was sent @Taskiem: %d, was %d", got, n)
	}
	// Another business named gets its own copy.
	m := len(bodies(bua))
	out = buyer.must(201, "POST", "/v1/link-chats/"+dl+"/messages", map[string]any{
		"text": "@BUA Foods Plc can you match this?", "mentions": []any{map[string]any{"kind": "business", "link": bl}}})
	also, _ := out["also"].([]any)
	if len(also) != 1 || also[0].(map[string]any)["name"] != "BUA Foods Plc" || also[0].(map[string]any)["sent"] != true {
		t.Fatalf("also: %v", out)
	}
	w.srv.WaitBackground()
	if got := bodies(bua); len(got) != m+1 || got[len(got)-1] != "@BUA Foods Plc can you match this?" {
		t.Fatalf("what BUA received: %q", got)
	}
	if got := len(bodies(dangote)); got != n+1 {
		t.Fatalf("Dangote got the message: %d, was %d", got, n)
	}

	// Off again: as before.
	buyer.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": false})
	notSent("@Dangote Stores off again")
	out = buyer.must(201, "POST", "/v1/link-chats/"+dl+"/messages", map[string]any{"text": "@BUA Foods Plc is just words"})
	if _, ok := out["also"]; ok {
		t.Fatalf("no also when off: %v", out)
	}
	// "@Taskiem" stays the person's own with the switch off too: the other
	// business never gets it.
	n = len(bodies(dangote))
	out = buyer.must(201, "POST", "/v1/link-chats/"+dl+"/messages", map[string]any{"text": "@Taskiem how much does Dangote owe us?"})
	w.srv.WaitBackground()
	if note := out["message"].(map[string]any); note["kind"] != "taskiem" {
		t.Fatalf("@Taskiem, switch off: %v", out)
	}
	if got := bodies(dangote); len(got) != n {
		t.Fatalf("Dangote got our question to Taskiem: %q", got[len(got)-1])
	}
}

// A photo captioned with a linked business goes to it, with chat tools on,
// no marker needed; with "@Taskiem" it is Taskiem's.
// A question about a linked business is not sent to it: a message naming it
// that is not plainly said to it is asked about first.
func TestChatToolsAsksBeforeSending(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	dangote, buyer, _, _ := linkedPair(t, w.waWorld)
	const buyerOn, other = "+2348010000727", "+2348010000728"
	w.bind(t, buyer, buyerOn)
	w.bind(t, addMember(t, w.world, buyer, "adm", "admin"), other)
	w.say(t, buyerOn, "links")
	w.say(t, other, "links")
	buyer.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	theirs := dangote.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	got := func() (out []string) {
		w.srv.WaitBackground()
		for _, m := range dangote.must(200, "GET", "/v1/link-chats/"+theirs+"/messages", nil)["messages"].([]any) {
			if m := m.(map[string]any); m["kind"] != "card" {
				out = append(out, m["body"].(string))
			}
		}
		return out
	}
	had := len(got())
	from := buyerOn
	notSent := func(text string) string {
		t.Helper()
		r := w.say(t, from, text)
		if strings.Contains(r, "Sent to") || len(got()) != had {
			t.Fatalf("%q went to a business: %q", text, r)
		}
		return r
	}
	for _, text := range []string{"what is @Dangote Stores owed", "what does @Dangote Stores sell", "@Dangote Stores did they pay us"} {
		if r := notSent(text); !strings.Contains(r, "Is this message for *Dangote Stores*, or for me?") {
			t.Fatalf("%q: %q", text, r)
		}
		if r := notSent("no"); strings.Contains(r, "Is this message for") {
			t.Fatalf("%q, then no: %q", text, r)
		}
		w.say(t, from, "cancel")
	}
	from = other
	notSent("tell @Dangote Stores we are coming")
	if r := notSent("links"); !strings.Contains(r, "Dangote Stores") {
		t.Fatalf("a command while it was asked: %q", r)
	}
	notSent("tell @Dangote Stores we are coming")
	if r := w.say(t, from, "yes"); !strings.Contains(r, "✓ Sent to *Dangote Stores*") {
		t.Fatalf("yes: %q", r)
	}
	if all := got(); len(all) != had+1 || !slices.Contains(all, "tell Dangote Stores we are coming") {
		t.Fatalf("sent at yes: %q", all)
	}
}

func TestChatToolsFiles(t *testing.T) {
	w := newWAWorld(t)
	store := newProjectStorage(t)
	w.srv.Media = store.service()
	w.srv.Media.Scanner = chatScanner{}
	_, buyer, _, _ := linkedPair(t, w)
	const buyerOn = "+2348010000723"
	w.bind(t, buyer, buyerOn)
	w.say(t, buyerOn, "links")
	buyer.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	reply := func(msg map[string]any) string {
		t.Helper()
		got := w.send(t, buyerOn, msg)
		if len(got) == 0 {
			t.Fatal("no reply")
		}
		w.srv.WaitBackground()
		return got[len(got)-1].Text
	}
	w.graph.AddMedia("img-1", "image/jpeg", photo(t), 0)
	if r := reply(whatsapptest.Image("img-1", "image/jpeg", "@Dangote the torn bags")); !strings.Contains(r, "✓ Sent to *Dangote Stores*") {
		t.Fatalf("a photo: %q", r)
	}
	if r := reply(whatsapptest.Image("img-1", "image/jpeg", "@Taskiem @Dangote the torn bags")); strings.Contains(r, "Sent to") {
		t.Fatalf("a photo for Taskiem: %q", r)
	}
	if r := reply(whatsapptest.Image("img-1", "image/jpeg", "receipt from @Dangote")); strings.Contains(r, "✓") || !strings.Contains(r, "I sent nothing to *Dangote Stores*") {
		t.Fatalf("a photo that only speaks of a business: %q", r)
	}
	if r := reply(whatsapptest.Image("img-1", "image/jpeg", "new bags")); strings.Contains(r, "Sent to") {
		t.Fatalf("a photo naming no one: %q", r)
	}
}

// A service of our own tagged in a conversation (chat tools): the message
// carries it with its price and how long it takes, on both sides; one that
// is not ours is refused.
func TestServiceMention(t *testing.T) {
	w := shopWorld(t)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	verifyPhone(t, w.world, seller, "phone", "business")
	// The business's id as letters no protected name is spelt from: its
	// hex once held "efcc", which a storefront's address rightly refuses.
	slug := strings.Map(func(r rune) rune {
		if i := strings.IndexRune("0123456789abcdef", r); i >= 0 {
			return rune("qxzjvwkyhgmbdptr"[i])
		}
		return -1
	}, strings.ToLower(tenantOf(t, seller)))[:12]
	seller.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mill-" + slug, "draft": map[string]any{"name": "The mill"}})
	svc := seller.must(201, "POST", "/v1/storefront/catalogue/make", map[string]any{"kind": "services"})
	seller.must(201, "POST", "/v1/tables/"+svc["table_id"].(string)+"/rows", map[string]any{"row": map[string]any{"name": "Rice milling", "price": 2500, "duration_minutes": 30}})
	seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	id := seller.must(200, "GET", "/v1/storefront/services", nil)["items"].([]any)[0].(map[string]any)["id"].(string)
	link := seller.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)

	msg := seller.must(201, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{
		"text": "@Rice milling is free this afternoon", "mentions": []any{map[string]any{"kind": "service", "service_id": id}}})["message"].(map[string]any)
	ms, _ := msg["mentions"].([]any)
	if len(ms) != 1 {
		t.Fatalf("mentions: %v", msg)
	}
	m := ms[0].(map[string]any)
	if m["kind"] != "service" || m["name"] != "Rice milling" || m["minutes"] != float64(30) || m["price_kobo"] != float64(250000) {
		t.Fatalf("the service: %v", m)
	}
	w.srv.WaitBackground()
	bl := buyer.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	got := buyer.must(200, "GET", "/v1/link-chats/"+bl+"/messages", nil)["messages"].([]any)
	if theirs := got[len(got)-1].(map[string]any)["mentions"].([]any)[0].(map[string]any); theirs["kind"] != "service" || theirs["minutes"] != float64(30) {
		t.Fatalf("their copy: %v", theirs)
	}
	// Not one of ours.
	seller.must(400, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{
		"text": "@Rice milling", "mentions": []any{map[string]any{"kind": "service", "service_id": "nope"}}})
}

// What is asked of Taskiem is never sent to a linked business whose name
// an "@" starts: paying, a list with account numbers, airtime, a reminder;
// nor words naming a saved thing by its own name.
func TestChatToolsKeepsPrivateWords(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	dangote, buyer, _, _ := linkedPair(t, w.waWorld)
	const buyerOn = "+2348010000725"
	w.bind(t, buyer, buyerOn)
	w.say(t, buyerOn, "links")
	theirs := dangote.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	count := func() int {
		t.Helper()
		n := 0
		for _, m := range dangote.must(200, "GET", "/v1/link-chats/"+theirs+"/messages", nil)["messages"].([]any) {
			if m.(map[string]any)["kind"] != "card" {
				n++
			}
		}
		return n
	}
	had := count()
	kept := func(text, want string) {
		t.Helper()
		r := w.say(t, buyerOn, text)
		w.srv.WaitBackground()
		if n := count(); strings.Contains(r, "Sent to") || n != had || !strings.Contains(r, want) {
			t.Fatalf("%q: %d messages (had %d), said %q, want %q", text, n, had, r, want)
		}
	}
	buyer.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	// No saved thing of the name: a payment is still never a message.
	for _, text := range []string{"pay @dangote 5k for rice", "send 45k to @dangote", "please pay @Dangote Stores 50k", "recharge @dangote 200 MTN airtime",
		"pay these\n@dangote 45k\nChidi 0123456789 GTBank 20k", "remind me when @dangote insurance is due", "share @dangote with @Dangote Stores"} {
		kept(text, "")
		w.say(t, buyerOn, "cancel") // whatever it asked
	}
	buyer.must(201, "POST", "/v1/saved", map[string]any{"name": "dangote", "title": "Dangote's account", "kind": "bank_account", "bank_name": "Access Bank", "account_number": "0123456789"})
	kept("show @dangote", "Access Bank")
	kept("@dangote?", "Access Bank")
	// Words for no one in particular: asked, not sent; the full name, and
	// "...", are the business.
	kept("@dangote my new number is 08030000000", "is something you saved, and also the start of *Dangote Stores*")
	for _, text := range []string{"@Dangote Stores is the depot open?", "... @dangote is the depot open?"} {
		if r := w.say(t, buyerOn, text); !strings.Contains(r, "✓ Sent to *Dangote Stores*") {
			t.Fatalf("%q: %q", text, r)
		}
	}
}

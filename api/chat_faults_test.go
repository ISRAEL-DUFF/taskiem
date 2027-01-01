package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Asked for an account number for an order where the business has no
// payments connection, the business is told, once, as for an invoice. The
// areas offered for a new rider are the order form's own.
func TestCustomerOrderTransferUnavailable(t *testing.T) {
	w := newDoorShopWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.Invoices.PayUnavailable = w.srv.InvoicePayUnavailable
	tolu, _ := w.personIn(t, "+2348031110044")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	me := personID(t, tolu)
	o := w.placeByPhone(t, w.biz, "+2348031110044", storefront.ChatPayLater, &me)
	path := "/v1/me/chats/" + chat + "/orders/" + o.Reference + "/transfer"
	tolu.must(409, "POST", path, map[string]any{})
	tolu.must(409, "POST", path, map[string]any{})
	w.srv.WaitBackground()
	told := 0
	for _, raw := range w.owner.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any) {
		if n := raw.(map[string]any); n["title"] == "A customer could not pay online" && strings.Contains(n["body"].(string), o.Reference) {
			told++
		}
	}
	if told != 1 {
		t.Fatalf("told %d times, want once", told)
	}

	book := &reach.Book{Pool: w.env.Store.Pool, Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}
	w.srv.Riders = &riders.Riders{Pool: w.env.DB.App, Vault: w.env.Vault, Book: book, PageBase: "https://" + reachFormHost}
	if got := w.owner.must(200, "GET", "/v1/chat/actions/riders.add/choices", nil)["fields"].(map[string]any)["areas"]; toJSON(got) != `["Yaba"]` {
		t.Fatalf("areas offered: %v", got)
	}
}

// A tool started in the chat with Taskiem on the web says its answer where
// no WhatsApp, Telegram or Slack is set up.
func TestWebToolAnswersWithNoChatApps(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@webtool.test")
	def := json.RawMessage(`{"schema":"wd/v1","id":"wf_leave","version":1,"name":"Leave left","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["who"],"properties":{"who":{"type":"string","title":"Whose leave"}}}},
		"outputs":[{"name":"who","type":"string","title":"Who","description":"Who","value":"=steps.look.output.who"}],
		"tool":{"name":"Leave left","command":"leave-left","about":"Days of leave left","answer":{"type":"text","text":"=outputs.who + ' has 12 days left'"}},
		"steps":[{"id":"look","type":"transform","config":{"output":{"who":"=trigger.body.who"}}}]}`)
	wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Leave left", "definition": def})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	w.srv.WhatsApp, w.srv.Telegram, w.srv.Slack = nil, nil, nil
	// The question's own name, not the answer's inside one.
	if r := taskiemSays(t, owner, "leave-left Musa"); !strings.Contains(r, "Starting Leave left with:") || !strings.Contains(r, "Whose leave: Musa") {
		t.Fatalf("started: %q", r)
	}
	w.env.Drain(t)
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.srv.RunWhatsApp(ctx) }()
	said := func() bool {
		for _, m := range historyTexts(t, owner) {
			if x, _ := m["text"].(string); strings.Contains(x, "Musa has 12 days left") {
				return true
			}
		}
		return false
	}
	for i := 0; i < 100 && !said(); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !said() {
		t.Fatal("the tool's answer was never said")
	}
}

// What people type in the chat with Taskiem that was not understood, or was
// answered with something else.
func TestChatWordsUnderstood(t *testing.T) {
	g := saidRig(t, "words@understood.test")
	o := g.owner
	has := func(said string, want ...string) {
		t.Helper()
		got := taskiemSays(t, o, said)
		for _, x := range want {
			if !strings.Contains(got, x) {
				t.Errorf("%q: %q has no %q", said, got, x)
			}
		}
	}
	sales := func() int { return g.count(t, `SELECT count(*) FROM stock_sales`) }
	before := sales()
	has("sold two rice cash", "Rice", "₦90,000", "in cash?")
	if sales() != before {
		t.Fatal("recorded before Yes")
	}
	// "ok" is not a yes to a sale; "yes please" is.
	has("ok", "Reply *yes*")
	if sales() != before {
		t.Fatal("recorded on ok")
	}
	has("yes please", "Recorded")
	if sales() != before+1 {
		t.Fatal("not recorded on yes please")
	}
	has("price of rice", "Rice", "₦45,000")
	has("invoice Chidi 0803 123 4999 25,000 for rice", "Send Chidi (•••4999) an invoice for ₦25,000")
	if got := taskiemSays(t, o, "cancel"); strings.Contains(got, "Nothing to cancel") {
		t.Errorf("the invoice was not waiting for Yes: %q", got)
	}
	// An expense card not saved: cancel is its no.
	entries := g.count(t, `SELECT count(*) FROM money_entries`)
	taskiemSays(t, o, "spent 12,000 on diesel")
	has("cancel", "Not recorded")
	if got := taskiemSays(t, o, "yes"); strings.Contains(got, "Recorded") || g.count(t, `SELECT count(*) FROM money_entries`) != entries {
		t.Errorf("a cancelled card saved: %q", got)
	}
	has("cancel", "Nothing to cancel")
	// Words with nothing of the inside in them.
	cashier := g.w.member(t, o, "cash@understood.test", "cashier")
	if got := taskiemSays(t, cashier, "status"); !strings.Contains(got, "An owner can give it to you") || strings.Contains(got, "run.read") {
		t.Errorf("status refused: %q", got)
	}
	// Staff are shown only the steps of getting started that they can do.
	var steps []string
	for _, x := range cashier.must(200, "GET", "/v1/onboarding", nil)["items"].([]any) {
		steps = append(steps, x.(map[string]any)["id"].(string))
	}
	if strings.Join(steps, " ") != "verify_email chat" {
		t.Errorf("a cashier's steps: %v", steps)
	}
	if n := len(o.must(200, "GET", "/v1/onboarding", nil)["items"].([]any)); n != 8 {
		t.Errorf("the owner's steps: %d", n)
	}
}

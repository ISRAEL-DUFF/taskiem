package api_test

import (
	"strings"
	"testing"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A form that is on is never left with nobody to take what it brings: the
// automation behind it is not stopped in chat, one booking or order to
// call off is asked for by its number, and a stopped one is put back by
// turning orders on again.
func TestChatFormKeepsItsAutomation(t *testing.T) {
	w := shopWorld(t)
	w.srv.Orders = &storefront.Orders{Pool: w.env.DB.App, Vault: w.env.Vault}
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Ada's Kitchen", "ada@ada.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	const on = "+2348010000071"
	w.bind(t, owner, on)
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-kitchen", "draft": map[string]any{"name": "Ada's Kitchen"}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	orders := func() (enabled bool, wf string) {
		for _, a := range owner.must(200, "GET", "/v1/storefront/actions", nil)["actions"].([]any) {
			if m := a.(map[string]any); m["kind"] == "order" {
				wf, _ = m["workflow_id"].(string)
				return m["enabled"].(bool), wf
			}
		}
		return false, ""
	}
	w.say(t, on, "turn on orders")
	if r := w.yes(t, on); !strings.Contains(r, "Orders are on") {
		t.Fatalf("turned on: %q", r)
	}
	is, wf := orders()
	if !is || wf == "" {
		t.Fatalf("orders: %v %q", is, wf)
	}
	if r := w.say(t, on, "turn off orders"); !strings.Contains(r, "Close your shop?") {
		t.Errorf("turn off orders: %q", r)
	}
	w.say(t, on, "no")
	if r := w.say(t, on, "stop storefront orders"); !strings.Contains(r, "still on") || !strings.Contains(r, "close shop") {
		t.Errorf("stop the form's automation: %q", r)
	}
	for said, list := range map[string]string{"cancel a booking": "*bookings*", "cancel an order": "*orders*"} {
		if r := w.say(t, on, said); !strings.Contains(r, "Which one? Send "+list) {
			t.Errorf("%s: %q", said, r)
		}
	}
	if is, at := orders(); !is || at != wf {
		t.Fatalf("after: %v %q", is, at)
	}
	// The home page's questions form is its own, not the orders'.
	if r := w.say(t, on, "turn on questions for Ada's Kitchen"); !strings.Contains(r, "Ask a question") {
		t.Errorf("turn on questions: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "takes questions now") {
		t.Errorf("questions on: %q", r)
	}
	// Changes saved in the app and not published are said when chat
	// publishes them with something else.
	if owner.must(200, "GET", "/v1/storefront", nil)["waiting_changes"] != false {
		t.Error("waiting changes on a page as it was published")
	}
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "ada-kitchen", "draft": map[string]any{"name": "Ada's Kitchen", "tagline": "Hot food"}})
	if owner.must(200, "GET", "/v1/storefront", nil)["waiting_changes"] != true {
		t.Error("no waiting changes after a saved draft")
	}
	// Stopped in the app, it is put back, not made a second time.
	for _, again := range []string{"publish Storefront orders", "turn on orders"} {
		owner.must(200, "DELETE", "/v1/workflows/"+wf+"/deployments/prod", nil)
		if _, at := orders(); at != "" {
			t.Fatalf("stopped: %q", at)
		}
		w.say(t, on, again)
		r := w.yes(t, on)
		if is, at := orders(); !is || at != wf {
			t.Fatalf("%s: %q leaves %v %q, want %q", again, r, is, at, wf)
		}
	}
}

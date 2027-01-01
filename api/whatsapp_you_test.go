package api_test

import (
	"bytes"
	"fmt"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// waApps is Gorro's world with Taskiem's WhatsApp number.
type waApps struct {
	*appWorld
	wa *waWorld
}

func newWAApps(t *testing.T) *waApps {
	t.Helper()
	y := newAppWorld(t)
	g := whatsapptest.New(t, waPNID, waToken)
	p := whatsapp.New(y.env.Store.Pool, whatsapp.Config{PhoneNumberID: waPNID, AccessToken: waToken, AppSecret: waSecret, VerifyToken: waVerify,
		TokenKey: waKey, GraphURL: g.URL, Hosts: whatsapp.Hosts{App: waPublicURL}, FlowKey: whatsapp.NewFlowKey(waFlowKey())}, y.env.Egress, slog.New(slog.DiscardHandler))
	y.srv.PublicURL = waPublicURL
	hooks := httptest.NewServer(http.StripPrefix("/channels/whatsapp", y.srv.WhatsAppHooks()))
	t.Cleanup(hooks.Close)
	return &waApps{appWorld: y, wa: &waWorld{world: y.world, graph: g, wa: p, hook: hooks.URL + "/channels/whatsapp"}}
}

func (w *waApps) onWhatsApp(t *testing.T, on bool) {
	t.Helper()
	w.owner.must(200, "PUT", "/v1/app/whatsapp", map[string]any{"on": on})
}

// link links a person's number. Taskiem's number is on from here, so that
// signing in before it is by SMS.
func (w *waApps) link(t *testing.T, person uuid.UUID, number string) {
	t.Helper()
	w.srv.WhatsApp = w.wa.wa
	w.exec(t, `INSERT INTO whatsapp_bindings (user_id, number) VALUES ($1, $2)`, person, number)
}

// sends delivers a message and gives all that came back, also what was
// finished in the background.
func (w *waApps) sends(t *testing.T, from string, msg map[string]any) []whatsapptest.Sent {
	t.Helper()
	w.srv.WaitBackground()
	before := len(w.wa.graph.Sent(from))
	w.wa.send(t, from, msg)
	w.srv.WaitBackground()
	return w.wa.graph.Sent(from)[before:]
}

func (w *waApps) one(t *testing.T, from string, msg map[string]any) whatsapptest.Sent {
	t.Helper()
	got := w.sends(t, from, msg)
	if len(got) != 1 {
		t.Fatalf("%v: %d answers: %s", msg, len(got), waBrief(got))
	}
	return got[0]
}

func waBrief(ss []whatsapptest.Sent) string {
	var out []string
	for _, s := range ss {
		b := []string{}
		for _, x := range s.Buttons {
			b = append(b, x.Title)
		}
		for _, x := range s.List {
			b = append(b, "- "+x.Title+" ("+x.Description+")")
		}
		if s.Link != nil {
			b = append(b, "-> "+s.Link.Title+" "+s.Link.URL)
		}
		if s.Flow != "" {
			b = append(b, "form "+s.Flow+"/"+s.FlowScreen)
		}
		out = append(out, fmt.Sprintf("picture %v: %s [%s]", len(s.Picture) > 0, s.Text, strings.Join(b, " | ")))
	}
	return strings.Join(out, "\n")
}

func (w *waApps) taps(t *testing.T, from string, s whatsapptest.Sent, words string) []whatsapptest.Sent {
	t.Helper()
	for _, b := range s.Buttons {
		if b.Title == words {
			return w.sends(t, from, whatsapptest.ButtonReply(b.ID, b.Title))
		}
	}
	for _, r := range s.List {
		if r.Title == words {
			return w.sends(t, from, whatsapptest.ListReply(r.ID, r.Title))
		}
	}
	t.Fatalf("no %q on %s", words, waBrief([]whatsapptest.Sent{s}))
	return nil
}

func (w *waApps) tap(t *testing.T, from string, s whatsapptest.Sent, words string) whatsapptest.Sent {
	t.Helper()
	got := w.taps(t, from, s, words)
	if len(got) != 1 {
		t.Fatalf("%s: %d answers: %s", words, len(got), waBrief(got))
	}
	return got[0]
}

func drawn(t *testing.T, s whatsapptest.Sent) {
	t.Helper()
	if _, err := png.Decode(bytes.NewReader(s.Picture)); err != nil {
		t.Fatalf("no picture (%v): %s", err, waBrief([]whatsapptest.Sent{s}))
	}
}

// fills sends a page of a form; the screen it goes to and its data.
func (w *waApps) fills(t *testing.T, f whatsapptest.Sent, screen string, data map[string]any) (string, map[string]any) {
	t.Helper()
	w.srv.WaitBackground()
	st, out := w.wa.flowCall(t, "/channels/whatsapp/flows", waSecret, "data_exchange", screen, f.FlowToken, data)
	if st != 200 {
		t.Fatalf("the form: %d", st)
	}
	d, _ := out["data"].(map[string]any)
	return out["screen"].(string), d
}

func (w *waApps) since(from string, n int) []whatsapptest.Sent {
	w.srv.WaitBackground()
	return w.wa.graph.Sent(from)[n:]
}

func hasLink(t *testing.T, s whatsapptest.Sent, path string) {
	t.Helper()
	if s.Link == nil || s.Link.URL != waPublicURL+path {
		t.Fatalf("no button to %s: %s", path, waBrief([]whatsapptest.Sent{s}))
	}
}

// waLoans puts a loan and a full account number among what Gorro does.
func (w *waApps) waLoans(t *testing.T) {
	t.Helper()
	doc := w.gorro.TwoWayDocument()
	rev := w.owner.must(200, "GET", "/v1/app", nil)["rev"]
	doc["commands"] = append(doc["commands"].([]any),
		map[string]any{"name": "repay", "title": "Repay loan", "about": "Pay back what you borrowed", "answers_at_once": true},
		map[string]any{"name": "send", "about": "Send to a bank", "input": map[string]any{"required": []any{"account"}, "properties": map[string]any{
			"account": map[string]any{"type": "string", "title": "Account number"}}}})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": rev})
	if out := w.owner.must(200, "POST", "/v1/app/publish", nil); out["waiting"] != nil {
		w.approve(t)
	}
}

// The whole of the drawing: /gorro as a picture with three buttons, More,
// the form, the Taskiem PIN in it, and the paid card.
func TestWhatsAppApp(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118102"
	w.twoWay(t, "+2348031118101")
	c, person, wallet := w.saver(t, on)
	w.link(t, person, on)

	// Not before its company says so, and the company is not asked.
	w.gorro.Forget()
	off := w.one(t, on, whatsapptest.Text("/gorro"))
	if !strings.Contains(off.Text, "does not answer on WhatsApp yet") {
		t.Fatalf("off: %s", waBrief([]whatsapptest.Sent{off}))
	}
	hasLink(t, off, "/you/apps/gorro")
	w.onWhatsApp(t, true)

	home := w.one(t, on, whatsapptest.Text("/gorro"))
	drawn(t, home)
	if !strings.HasPrefix(home.Text, "*Gorro* · Checked by Taskiem") || len(home.Buttons) != 3 || home.Buttons[2].Title != "More" {
		t.Fatalf("home: %s", waBrief([]whatsapptest.Sent{home}))
	}
	more := w.tap(t, on, home, "More")
	if len(more.List) < 5 || more.List[len(more.List)-1].Title != "Another app" || !strings.Contains(waBrief([]whatsapptest.Sent{more}), "Take savings out") {
		t.Fatalf("more: %s", waBrief([]whatsapptest.Sent{more}))
	}
	apps := w.tap(t, on, more, "Another app")
	if len(apps.List) != 1 || apps.ListButton != "Choose" || !strings.Contains(apps.Text, "one app") {
		t.Fatalf("apps: %s", waBrief([]whatsapptest.Sent{apps}))
	}
	drawn(t, w.tap(t, on, apps, "Gorro"))
	if got := w.one(t, on, whatsapptest.Text("apps")); len(got.List) != 1 {
		t.Fatalf("apps, written: %s", waBrief([]whatsapptest.Sent{got}))
	}

	// Saving: the form, what is wrong with it, then the page with the PIN.
	form := w.one(t, on, whatsapptest.Text("/gorro save"))
	if form.Flow != whatsapp.FlowApp || form.FlowScreen != "DETAILS" || form.FlowData["n1_on"] != true || form.FlowData["n1_label"] != "How much" || !strings.Contains(form.Text, "a few details") {
		t.Fatalf("the form: %s %v", waBrief([]whatsapptest.Sent{form}), form.FlowData)
	}
	if screen, d := w.fills(t, form, "DETAILS", map[string]any{"n1": "0"}); screen != "DETAILS" || !strings.Contains(fmt.Sprint(d["error"]), "1 or more") {
		t.Fatalf("too little: %s %v", screen, d["error"])
	}
	before := len(w.wa.graph.Sent(on))
	screen, d := w.fills(t, form, "DETAILS", map[string]any{"n1": "5000"})
	lines := fmt.Sprint(d["lines"])
	if screen != "CHECK" || d["title"] != "₦5,000.00" && d["title"] != "₦5,000" || d["label"] != "Your Taskiem PIN" || d["digits"] != "4" ||
		!strings.Contains(lines, "To: Gorro Savings Limited") || !strings.Contains(lines, "Fee: Free") || !strings.Contains(lines, "Taskiem wallet, ₦") {
		t.Fatalf("check and pay: %s %v\n%s", screen, d, waBrief(w.since(on, before)))
	}
	if screen, d := w.fills(t, form, "CHECK", map[string]any{"pin": "0000"}); screen != "CHECK" || !strings.Contains(fmt.Sprint(d["error"]), "4 tries left") {
		t.Fatalf("a wrong PIN: %s %v", screen, d)
	}
	had := w.sv.Balance(wallet)
	if screen, _ := w.fills(t, form, "CHECK", map[string]any{"pin": fpPin}); screen != "SUCCESS" {
		t.Fatalf("paid: %s", screen)
	}
	// Sent again: nothing is paid twice, and the form is over.
	if st, _ := w.wa.flowCall(t, "/channels/whatsapp/flows", waSecret, "data_exchange", "CHECK", form.FlowToken, map[string]any{"pin": fpPin}); st == 200 {
		t.Fatal("a form that is over was taken")
	}
	if got := w.sends(t, on, whatsapptest.FlowCompleted(form.FlowToken)); len(got) != 0 {
		t.Fatalf("the form closed: %s", waBrief(got))
	}
	w.env.Drain(t)
	w.settle(t)
	w.round(t)
	if n := had - w.sv.Balance(wallet); n != 500000 {
		t.Fatalf("%d left the wallet", n)
	}
	said := w.since(on, before)
	if len(said) != 1 {
		t.Fatalf("paid: %s", waBrief(said))
	}
	drawn(t, said[0])
	hasLink(t, w.tap(t, on, said[0], "Receipt"), "/you/payments/"+payment(t, c))
	drawn(t, w.tap(t, on, said[0], "See my savings"))

	// No PIN is anywhere in what is kept.
	if n := w.count(t, `SELECT count(*) FROM whatsapp_flows WHERE data::text LIKE '%'||$1||'%'`, fpPin); n != 0 {
		t.Fatal("a PIN is in a form's row")
	}
}

func payment(t *testing.T, c *client) string {
	t.Helper()
	for _, x := range appCards(t, c.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if p, ok := x["pay"].(map[string]any); ok && p["payment"] != nil {
			return p["payment"].(string)
		}
	}
	t.Fatal("no payment")
	return ""
}

// The company's own PIN: asked in the form, locked for the company, and a
// wrong one is asked again there.
func TestWhatsAppAppCompanyPIN(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118202"
	w.twoWay(t, "+2348031118201")
	c, person, _ := w.saver(t, on)
	w.link(t, person, on)
	w.onWhatsApp(t, true)

	form := w.one(t, on, whatsapptest.Text("/gorro withdraw"))
	before := len(w.wa.graph.Sent(on))
	screen, d := w.fills(t, form, "DETAILS", map[string]any{"n1": "1000"})
	if screen != "DONE" || !strings.Contains(fmt.Sprint(d["text"]), "in the chat") {
		t.Fatalf("sent: %s %v", screen, d)
	}
	if screen, _ := w.fills(t, form, "DONE", map[string]any{"done": "yes"}); screen != "SUCCESS" {
		t.Fatalf("closed: %s", screen)
	}
	ask := w.since(on, before)
	if len(ask) != 1 || !strings.Contains(ask[0].Text, "Which savings?") || !strings.Contains(waBrief(ask), "Any time") {
		t.Fatalf("one more question: %s", waBrief(ask))
	}
	yes := w.tap(t, on, ask[0], "Everyday")
	drawn(t, yes)
	pin := w.tap(t, on, yes, "Yes")
	if pin.Flow != whatsapp.FlowAppPin || pin.FlowScreen != "CHECK" || pin.FlowData["label"] != "Your Gorro PIN" || pin.FlowData["title"] != "Withdraw ₦1,000" || !strings.Contains(pin.Text, "never in the chat") {
		t.Fatalf("the PIN: %s %v", waBrief([]whatsapptest.Sent{pin}), pin.FlowData)
	}

	// Typed in the chat: not used, not kept, and the form is offered.
	for _, words := range []string{"4821", "gorro pin 4821"} {
		typed := w.one(t, on, whatsapptest.Text(words))
		if !strings.Contains(typed.Text, "delete that message") || len(typed.Buttons) != 1 {
			t.Fatalf("typed: %s", waBrief([]whatsapptest.Sent{typed}))
		}
		if again := w.tap(t, on, typed, "Open the form"); again.Flow != whatsapp.FlowAppPin {
			t.Fatalf("the form again: %s", waBrief([]whatsapptest.Sent{again}))
		}
	}
	if all := toJSON(c.must(200, "GET", "/v1/me/taskiem-chat", nil)); strings.Contains(all, "4821") {
		t.Fatal("a PIN was kept")
	}

	if screen, d := w.fills(t, pin, "CHECK", map[string]any{"pin": "1111"}); screen != "CHECK" || !strings.Contains(fmt.Sprint(d["error"]), "Tries left: 2") {
		t.Fatalf("a wrong one: %s %v", screen, d)
	}
	before = len(w.wa.graph.Sent(on))
	if screen, _ := w.fills(t, pin, "CHECK", map[string]any{"pin": "4821"}); screen != "SUCCESS" {
		t.Fatalf("the right one: %s", screen)
	}
	if got := w.since(on, before); len(got) != 1 || !strings.Contains(got[0].Text, "1,000") {
		t.Fatalf("taken out: %s", waBrief(got))
	}
	if w.keeps(t, "4821") {
		t.Fatal("a PIN was kept with a request")
	}
}

// Choices that depend on another field are asked for on a second page.
func TestWhatsAppAppSecondPage(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118302"
	w.twoWay(t, "+2348031118301")
	_, person, _ := w.saver(t, on)
	w.link(t, person, on)
	w.onWhatsApp(t, true)

	form := w.one(t, on, whatsapptest.Text("/gorro visit"))
	if form.FlowData["r1_label"] != "Day" || form.FlowData["r2_on"] != false {
		t.Fatalf("the first page: %v", form.FlowData)
	}
	screen, d := w.fills(t, form, "DETAILS", map[string]any{"r1": "0"})
	if screen != "MORE" || d["r1_label"] != "Time" {
		t.Fatalf("the second: %s %v", screen, d)
	}
	before := len(w.wa.graph.Sent(on))
	if screen, _ := w.fills(t, form, "MORE", map[string]any{"r1": "0"}); screen != "DONE" {
		t.Fatalf("sent: %s", screen)
	}
	got := w.since(on, before)
	if len(got) != 1 || len(got[0].Buttons) != 2 || got[0].Buttons[0].Title != "Yes" {
		t.Fatalf("asked first: %s", waBrief(got))
	}

	// WhatsApp does not take the form: the page in Taskiem.
	w.wa.wa.Config.FlowKey = nil
	hasLink(t, w.one(t, on, whatsapptest.Text("/gorro visit")), "/you/taskiem")
}

// Nothing of a loan, and no form for a whole account number, is on
// WhatsApp; in Taskiem both are.
func TestWhatsAppAppNoLoans(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118402"
	w.twoWay(t, "+2348031118401")
	c, person, _ := w.saver(t, on)
	w.link(t, person, on)
	w.waLoans(t)
	w.onWhatsApp(t, true)
	if !strings.Contains(toJSON(c.must(200, "GET", "/v1/me/apps/gorro", nil)), "Repay loan") {
		t.Fatal("the loan is not in Taskiem")
	}

	home := w.one(t, on, whatsapptest.Text("/gorro"))
	more := w.tap(t, on, home, "More")
	if strings.Contains(strings.ToLower(waBrief([]whatsapptest.Sent{home, more})), "loan") {
		t.Fatalf("a loan on WhatsApp: %s", waBrief([]whatsapptest.Sent{home, more}))
	}
	w.gorro.Forget()
	for _, msg := range []map[string]any{whatsapptest.Text("/gorro repay"), whatsapptest.Text("gorro repay loan"), whatsapptest.ListReply("ap:x:gorro:repay", "Repay loan")} {
		got := w.one(t, on, msg)
		if !strings.Contains(got.Text, "is not on WhatsApp") || strings.Contains(strings.ToLower(got.Text), "loan") {
			t.Fatalf("%v: %s", msg, waBrief([]whatsapptest.Sent{got}))
		}
	}
	got := w.one(t, on, whatsapptest.Text("/gorro send"))
	hasLink(t, got, "/you/taskiem")
	if got.Flow != "" {
		t.Fatal("a form asks for an account number")
	}
}

// What comes later goes to WhatsApp when the app was last used there, and
// only within its day.
func TestWhatsAppAppLater(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118502"
	w.twoWay(t, "+2348031118501")
	_, person, _ := w.saver(t, on)
	w.link(t, person, on)
	w.onWhatsApp(t, true)
	key := keyFor(t, w.owner, "", "app.answer")

	rider := func() string {
		t.Helper()
		got := w.one(t, on, whatsapptest.Text("/gorro rider"))
		got = w.tap(t, on, got, "Yes")
		if len(got.Buttons) == 0 || got.Buttons[0].Title != "Look again" {
			t.Fatalf("waiting: %s", waBrief([]whatsapptest.Sent{got}))
		}
		var id string
		if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT id::text FROM app_requests WHERE state = 'waiting' ORDER BY created_at DESC LIMIT 1`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return "req_" + strings.ReplaceAll(id, "-", "")
	}
	answer := map[string]any{"answer": map[string]any{"type": "card", "title": "Musa is 4 minutes away", "pairs": []any{map[string]any{"label": "Bike", "value": "Red Bajaj"}}}}
	id := rider()
	before := len(w.wa.graph.Sent(on))
	key.must(204, "POST", "/v1/app/answers/"+id, answer)
	if got := w.since(on, before); len(got) != 1 || !strings.Contains(got[0].Text, "answered you") {
		t.Fatalf("later: %s", waBrief(got))
	} else {
		drawn(t, got[0])
	}

	id = rider()
	w.exec(t, `UPDATE whatsapp_contacts SET last_inbound_at = now() - interval '25 hours' WHERE number = $1`, on)
	before = len(w.wa.graph.Sent(on))
	key.must(204, "POST", "/v1/app/answers/"+id, answer)
	if got := w.since(on, before); len(got) != 0 {
		t.Fatalf("outside the day: %s", waBrief(got))
	}
}

// Someone in a business: an app's words are the app's, the rest is the
// business's.
func TestWhatsAppAppInBusiness(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118602"
	w.twoWay(t, "+2348031118601")
	_, person, _ := w.saver(t, on)
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'member')`, w.tenant, person)
	w.link(t, person, on)
	w.onWhatsApp(t, true)
	drawn(t, w.one(t, on, whatsapptest.Text("gorro balance")))
	if got := w.sends(t, on, whatsapptest.Text("help")); strings.Contains(waBrief(got), "Gorro has") || len(got) == 0 {
		t.Fatalf("the business's: %s", waBrief(got))
	}
	if n := w.count(t, `SELECT count(*) FROM whatsapp_contacts WHERE number = $1 AND current_tenant = $2`, on, w.tenant); n != 1 {
		t.Fatal("the number no longer speaks to its business")
	}
}

// A company slower than WhatsApp waits: the form ends, and what was to be
// on it is in the chat.
func TestWhatsAppAppSlow(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118702"
	w.twoWay(t, "+2348031118701")
	_, person, wallet := w.saver(t, on)
	w.link(t, person, on)
	w.onWhatsApp(t, true)
	t.Cleanup(api.SetWaAppWait(0))

	form := w.one(t, on, whatsapptest.Text("/gorro save"))
	before := len(w.wa.graph.Sent(on))
	if screen, d := w.fills(t, form, "DETAILS", map[string]any{"n1": "5000"}); screen != "DONE" || !strings.Contains(fmt.Sprint(d["text"]), "chat") {
		t.Fatalf("too slow: %s %v", screen, d)
	}
	got := w.since(on, before)
	if len(got) != 1 || !strings.Contains(got[0].Text, "enter your PIN in the form") {
		t.Fatalf("in the chat: %s", waBrief(got))
	}
	pay := w.tap(t, on, got[0], "Open the form")
	if pay.Flow != whatsapp.FlowAppPin || pay.FlowData["label"] != "Your Taskiem PIN" {
		t.Fatalf("the PIN: %s %v", waBrief([]whatsapptest.Sent{pay}), pay.FlowData)
	}
	// Both forms hold a payment made ready; a wrong PIN comes too late to be
	// said in the form, and one payment goes.
	before = len(w.wa.graph.Sent(on))
	if screen, _ := w.fills(t, pay, "CHECK", map[string]any{"pin": "0000"}); screen != "SUCCESS" {
		t.Fatal(screen)
	}
	got = w.since(on, before)
	if len(got) != 1 || !strings.Contains(got[0].Text, "4 tries left") {
		t.Fatalf("wrong, late: %s", waBrief(got))
	}
	pay = w.tap(t, on, got[0], "Open the form")
	had := w.sv.Balance(wallet)
	w.fills(t, pay, "CHECK", map[string]any{"pin": fpPin})
	w.srv.WaitBackground()
	w.env.Drain(t)
	w.settle(t)
	w.round(t)
	if n := had - w.sv.Balance(wallet); n != 500000 {
		t.Fatalf("%d left the wallet", n)
	}

	// Choices that came too late: nothing was sent, and it is said.
	form = w.one(t, on, whatsapptest.Text("/gorro visit"))
	before = len(w.wa.graph.Sent(on))
	w.fills(t, form, "DETAILS", map[string]any{"r1": "0"})
	if got := w.since(on, before); len(got) != 1 || !strings.Contains(got[0].Text, "nothing was sent") {
		t.Fatalf("late choices: %s", waBrief(got))
	}
}

// Back from the page with the PIN, to change the amount: what was asked
// for first is let go, and the new amount is what is paid.
func TestWhatsAppAppBack(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118802"
	w.twoWay(t, "+2348031118801")
	_, person, wallet := w.saver(t, on)
	w.link(t, person, on)
	w.onWhatsApp(t, true)

	form := w.one(t, on, whatsapptest.Text("/gorro save"))
	if screen, _ := w.fills(t, form, "DETAILS", map[string]any{"n1": "5000"}); screen != "CHECK" {
		t.Fatal(screen)
	}
	screen, d := w.fills(t, form, "DETAILS", map[string]any{"n1": "2000"})
	if screen != "CHECK" || !strings.HasPrefix(fmt.Sprint(d["title"]), "₦2,000") {
		t.Fatalf("changed: %s %v", screen, d["error"])
	}
	if n := w.count(t, `SELECT count(*) FROM app_payments WHERE person_id = $1 AND state = 'asked'`, person); n != 1 {
		t.Fatalf("%d payments still ask", n)
	}
	had := w.sv.Balance(wallet)
	if screen, _ := w.fills(t, form, "CHECK", map[string]any{"pin": fpPin}); screen != "SUCCESS" {
		t.Fatal(screen)
	}
	w.env.Drain(t)
	w.settle(t)
	w.round(t)
	if n := had - w.sv.Balance(wallet); n != 200000 {
		t.Fatalf("%d left the wallet", n)
	}
}

// Its company turned WhatsApp off while a question waited: Yes does
// nothing there.
func TestWhatsAppAppOffMeanwhile(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031118902"
	w.twoWay(t, "+2348031118901")
	_, person, _ := w.saver(t, on)
	w.link(t, person, on)
	w.onWhatsApp(t, true)
	ask := w.one(t, on, whatsapptest.Text("/gorro rider"))
	w.onWhatsApp(t, false)
	w.gorro.Forget()
	got := w.tap(t, on, ask, "Yes")
	if !strings.Contains(got.Text, "does not answer on WhatsApp yet") {
		t.Fatalf("off: %s", waBrief([]whatsapptest.Sent{got}))
	}
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE person_id = $1 AND state = 'waiting'`, person); n != 0 {
		t.Fatal("it was done all the same")
	}
}

// Someone with Taskiem, in no business, whose WhatsApp is not linked:
// "/gorro" has their own Taskiem ask them, and their Yes links it.
func TestWhatsAppJoin(t *testing.T) {
	w := newWAApps(t)
	const on = "+2348031119001"
	c := w.twoWay(t, on)
	w.onWhatsApp(t, true)
	other, _, _, _ := w.person(t, "+2348031119002")
	w.srv.WhatsApp = w.wa.wa

	ask := func() string {
		t.Helper()
		hasLink(t, w.one(t, on, whatsapptest.Text("/gorro")), "/you/taskiem")
		id := ""
		for _, m := range c.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any) {
			x := m.(map[string]any)
			if text, _ := x["text"].(string); strings.Contains(text, "from your phone number") && len(x["buttons"].([]any)) > 0 {
				id, _ = x["buttons"].([]any)[0].(map[string]any)["id"].(string)
			}
		}
		if id == "" {
			t.Fatal("not asked in Taskiem")
		}
		return id
	}
	says := func(who *client, id string) string {
		t.Helper()
		return toJSON(who.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"reply": id}))
	}
	links := func() int { return w.count(t, `SELECT count(*) FROM whatsapp_bindings`) }

	// No, and a No is final for that question.
	id := ask()
	if out := says(c, strings.Replace(id, "jw:y:", "jw:n:", 1)); !strings.Contains(out, "Nothing was linked") {
		t.Fatal(out)
	}
	if out := says(c, id); !strings.Contains(out, "too long ago") || links() != 0 {
		t.Fatalf("yes after no: %s", out)
	}
	// Another person's yes is nothing.
	id = ask()
	says(other, id)
	if links() != 0 {
		t.Fatal("another person's yes linked it")
	}
	n := len(w.wa.graph.Sent(on))
	if out := says(c, id); !strings.Contains(out, "is linked to your Taskiem") {
		t.Fatal(out)
	}
	got := w.since(on, n)
	if len(got) != 1 || !strings.Contains(got[0].Text, "That is you, *Tolu*") || len(got[0].List) != 1 {
		t.Fatalf("greeted: %s", waBrief(got))
	}
	drawn(t, w.tap(t, on, got[0], "Gorro"))
	// In no business: other words show the apps, not how to start one.
	if hi := w.one(t, on, whatsapptest.Text("hello")); len(hi.List) != 1 {
		t.Fatalf("hello: %s", waBrief([]whatsapptest.Sent{hi}))
	}
	// Settings on You: linked there, and unlinked.
	if b := c.must(200, "GET", "/v1/me/whatsapp", nil); b["number"] != on || b["enabled"] != true {
		t.Fatalf("settings: %v", b)
	}
	c.must(204, "DELETE", "/v1/me/whatsapp", nil)
	hasLink(t, w.one(t, on, whatsapptest.Text("apps")), "/you/taskiem")
	// A number no account has is offered nothing of the kind.
	for _, s := range w.sends(t, "+2348031119099", whatsapptest.Text("/gorro")) {
		if strings.Contains(s.Text, "Found you") {
			t.Fatal(s.Text)
		}
	}
}

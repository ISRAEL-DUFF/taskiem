package api_test

import (
	"context"
	"encoding/json"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/connectors/payrolla/payrollatest"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// The account number every test here types, and its last four digits.
const (
	addAccount = "0123456789"
	addBank    = "058" // Guaranty Trust Bank
)

// accountKept counts the places Taskiem keeps what a chat said, did or
// sent that hold value in the clear: the history's rows (sealed, so
// never), the sessions, the Flows' rows, the audit, the outbox and the
// alerts.
func accountKept(t *testing.T, w *payrollaWorld, value string) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM chat_history WHERE body::text LIKE '%' || $1 || '%') +
		(SELECT count(*) FROM chat_sessions WHERE data::text LIKE '%' || $1 || '%') +
		(SELECT count(*) FROM whatsapp_flows WHERE data::text LIKE '%' || $1 || '%') +
		(SELECT count(*) FROM audit_log WHERE detail::text LIKE '%' || $1 || '%' OR target LIKE '%' || $1 || '%') +
		(SELECT count(*) FROM whatsapp_outbox o WHERE row_to_json(o)::text LIKE '%' || $1 || '%')`, value).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// historyTexts is the person's Taskiem conversation as the web shows it.
func historyTexts(t *testing.T, c *client) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		out = append(out, m.(map[string]any))
	}
	return out
}

// addWorld is a business with Payrolla connected, a preparer (Tunde), a
// cashier and a staff member not yet in Payrolla (Musa Ali); the bank
// knows Musa's account.
func addWorld(t *testing.T) (*payrollaWorld, *payrollatest.Team, *client, *client, *client) {
	t.Helper()
	w := newPayrollaWorld(t)
	team := payrollatest.NewTeam(w.fake)
	team.AddAccount(addBank, addAccount, "MUSA I. ALI")
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	w.connect(t, owner, map[string]any{"mode": "test"})
	owner.must(201, "PUT", "/v1/roles/preparer", map[string]any{"permissions": []string{"payroll.prepare"}})
	tunde := namedMember(t, w, owner, "tunde@amara.test", "Tunde Bayo", "preparer")
	musa := namedMember(t, w, owner, "musa@amara.test", "Musa Ali", "cashier")
	return w, team, owner, tunde, musa
}

// employeeAdds counts Payrolla's adds that were not replays.
func employeeAdds(f *payrollatest.Fake) int {
	n := 0
	for _, wr := range f.Writes() {
		if wr.Method == "POST" && strings.HasSuffix(wr.Path, "/employees") && !wr.Replayed {
			n++
		}
	}
	return n
}

func addBody(key string, extra map[string]any) map[string]any {
	b := map[string]any{"key": key, "first_name": "Musa", "last_name": "Ali", "phone": "08011112201", "start_date": "2026-12-01",
		"pay": map[string]any{"gross_kobo": 30000000}, "bank": map[string]any{"bank_code": addBank, "account_number": addAccount}}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

// On the web (and in the app, the same conversation): "add musa to
// payroll" is a card holding the staff member's id and the name; the form
// saved from it with the card makes it the done card, holding Payrolla's
// id for them and nothing else; someone new, someone already in Payrolla
// and a person who may not are answered as before.
func TestPayrollAddCardInTaskiemChat(t *testing.T) {
	ctx := context.Background()
	w, team, owner, tunde, musa := addWorld(t)

	last := func(c *client, text string) map[string]any {
		t.Helper()
		got := c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
		return got[len(got)-1].(map[string]any)
	}
	card := last(tunde, "add musa to payroll")
	var m struct{ Staff, Name, Employee string }
	if card["kind"] != "payroll_add" || json.Unmarshal([]byte(card["text"].(string)), &m) != nil || m.Staff != personID(t, musa).String() || m.Name != "Musa Ali" || m.Employee != "" {
		t.Fatalf("card: %v", card)
	}
	if n := last(tunde, "add Kemi Ade to payroll"); n["kind"] != "payroll_add" || !strings.Contains(n["text"].(string), `"staff":"new"`) || !strings.Contains(n["text"].(string), "Kemi Ade") {
		t.Fatalf("someone new: %v", n)
	}
	if n := last(musa, "add musa to payroll"); n["kind"] != "text" || !strings.Contains(n["text"].(string), "You can't do that to the payroll here.") {
		t.Fatalf("a cashier: %v", n)
	}

	// Saved from the card: the done card keeps only Payrolla's id.
	out := tunde.must(201, "POST", "/v1/payroll/team", addBody("card-musa", map[string]any{"staff_user": personID(t, musa), "card": card["id"]}))
	emp := out["employee"].(map[string]any)
	if b := emp["bank"].(map[string]any); b["last4"] != "6789" || b["account_name"] != "MUSA I. ALI" {
		t.Fatalf("added: %v", emp)
	}
	var kept map[string]any
	for _, h := range historyTexts(t, tunde) {
		if h["id"] == card["id"] {
			kept = h
		}
		if strings.Contains(h["text"].(string), addAccount) {
			t.Fatalf("the account in the history: %v", h)
		}
	}
	if kept == nil || kept["text"] != `{"staff":"`+personID(t, musa).String()+`","name":"Musa Ali","employee":"`+emp["id"].(string)+`"}` {
		t.Fatalf("done card: %v", kept)
	}
	// The done card reads the rest from Payrolla when shown.
	if got := tunde.must(200, "GET", "/v1/payroll/team/"+emp["id"].(string), nil)["employee"].(map[string]any)["bank"].(map[string]any); got["bank"] != "Guaranty Trust Bank" {
		t.Fatalf("read again: %v", got)
	}
	// Someone else's card is not another person's to change: the owner
	// adds Kemi giving Tunde's card, and the card stays as it was.
	other := last(tunde, "add Kemi Ade to payroll")
	team.AddAccount("044", "2222222222", "KEMI ADE")
	owner.must(201, "POST", "/v1/payroll/team", addBody("kemi", map[string]any{"first_name": "Kemi", "last_name": "Ade", "phone": "08011112202", "card": other["id"],
		"bank": map[string]any{"bank_code": "044", "account_number": "2222222222"}}))
	for _, h := range historyTexts(t, tunde) {
		if h["id"] == other["id"] && strings.Contains(h["text"].(string), "employee") {
			t.Fatalf("another's card changed: %v", h)
		}
	}

	// Now on payroll: said so, as before.
	if n := last(tunde, "add musa to payroll"); n["kind"] != "text" || !strings.HasPrefix(n["text"].(string), "Musa Ali is already on payroll.") {
		t.Fatalf("already: %v", n)
	}
	var via int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'payroll.employee_add' AND detail->>'via' = 'chat_card'`).Scan(&via)
	if via != 2 || accountKept(t, w, addAccount) != 0 {
		t.Fatalf("audit: %d from a card, %d places keep the account", via, accountKept(t, w, addAccount))
	}
}

// The shared add: the same form's key makes one Payrolla write however
// often it is sent; another key for the same staff member is "already in
// Payrolla"; a refused account comes back in words.
func TestPayrollAddOnce(t *testing.T) {
	w, team, _, tunde, musa := addWorld(t)
	body := addBody("once", map[string]any{"staff_user": personID(t, musa)})
	first := tunde.must(201, "POST", "/v1/payroll/team", body)["employee"].(map[string]any)["id"]
	if again := tunde.must(201, "POST", "/v1/payroll/team", body)["employee"].(map[string]any)["id"]; again != first {
		t.Fatalf("twice: %v %v", first, again)
	}
	if out := tunde.must(409, "POST", "/v1/payroll/team", addBody("once-more", map[string]any{"staff_user": personID(t, musa), "phone": "08011112203"})); out["code"] != "already_in_payrolla" || out["employee_id"] != first {
		t.Fatalf("again with another key: %v", out)
	}
	if out := tunde.must(422, "POST", "/v1/payroll/team", addBody("bad", map[string]any{"first_name": "Bisi", "phone": "08011112204",
		"bank": map[string]any{"bank_code": addBank, "account_number": "9999999999"}})); out["error"] == "" {
		t.Fatalf("unknown account: %v", out)
	}
	// The first, and the refused one (Payrolla was asked; the bank said no).
	_ = team
	if adds := employeeAdds(w.fake); adds != 3 {
		t.Fatalf("%d adds", adds)
	}
}

// WhatsApp, with Flows set up: "add musa to payroll" sends the Add
// someone form filled in from Musa; each screen is checked at the
// endpoint, the bank's screen named by the bank, Save adds him once as
// Tunde; the account number waits sealed and is forgotten; the history
// says "Sent the form"; the thread is told "Added …". Without Flows (or a
// Flows key), the link as before; a person no longer allowed is refused
// in the form.
func TestPayrollAddWhatsAppForm(t *testing.T) {
	ctx := context.Background()
	w, team, owner, tunde, musa := addWorld(t)
	const num = "+2348031119301"
	w.bind(t, tunde, num)

	// No Flows key: the link.
	if s := said(t, w, num, "add musa to payroll"); !strings.HasPrefix(s, "Add Musa Ali to payroll in this form") || !strings.Contains(s, "/payroll/team?add=") {
		t.Fatalf("without Flows: %q", s)
	}

	w.flows()
	got := w.send(t, num, whatsapptest.Text("add musa to payroll"))
	if len(got) != 1 || got[0].Flow != whatsapp.FlowPayrollAdd || got[0].FlowScreen != whatsapp.ScreenAddPerson || got[0].FlowAction != "navigate" ||
		!strings.Contains(got[0].Text, "Add Musa Ali to payroll in this form: their pay, then their bank account.") {
		t.Fatalf("form: %+v", got)
	}
	f := got[0]
	if f.FlowData["first"] != "Musa" || f.FlowData["last"] != "Ali" || f.FlowData["title"] != "Add Musa Ali to payroll" || f.FlowData["pensionable"] != true {
		t.Fatalf("filled in: %v", f.FlowData)
	}
	const ep = "/channels/whatsapp/flows"
	person := map[string]any{"first": "Musa", "last": "Ali", "phone": "08011112201", "email": "", "start": "2026-12-01", "department": "Kitchen",
		"gross": "300,000", "basic": "", "housing": "", "transport": "", "pensionable": true}
	call := func(screen string, data map[string]any) map[string]any {
		t.Helper()
		st, resp := w.flowCall(t, ep, waSecret, "data_exchange", screen, f.FlowToken, data)
		if st != 200 {
			t.Fatalf("%s: %d", screen, st)
		}
		return resp
	}
	// The person: a pay that is not an amount, then a split over the pay.
	bad := map[string]any{}
	for k, v := range person {
		bad[k] = v
	}
	bad["gross"] = "lots"
	if r := call(whatsapp.ScreenAddPerson, bad); r["screen"] != whatsapp.ScreenAddPerson || screenData(t, r)["error"] != "Give their monthly pay." || screenData(t, r)["first"] != "Musa" {
		t.Fatalf("no pay: %v", r)
	}
	bad["gross"], bad["basic"] = "300000", "400000"
	if r := call(whatsapp.ScreenAddPerson, bad); screenData(t, r)["error"] != "Basic, housing and transport can't add up to more than the monthly pay." {
		t.Fatalf("split: %v", r)
	}
	r := call(whatsapp.ScreenAddPerson, person)
	if r["screen"] != whatsapp.ScreenAddBank || screenData(t, r)["who"] != "Musa Ali · ₦300,000 a month from 1 December 2026" || len(screenData(t, r)["banks"].([]any)) < 10 {
		t.Fatalf("bank screen: %v", r)
	}
	// The bank: nine digits, then the account, named before Save.
	if r := call(whatsapp.ScreenAddBank, map[string]any{"bank": addBank, "account": "012345678"}); r["screen"] != whatsapp.ScreenAddBank || screenData(t, r)["error"] != "An account number is 10 digits." {
		t.Fatalf("nine digits: %v", r)
	}
	r = call(whatsapp.ScreenAddBank, map[string]any{"bank": addBank, "account": addAccount})
	if d := screenData(t, r); r["screen"] != whatsapp.ScreenAddConfirm || !strings.HasPrefix(d["line"].(string), "Guaranty Trust Bank ••6789 · Musa Ali · ₦300,000 a month") {
		t.Fatalf("confirm: %v", r)
	}
	// Waiting sealed: nowhere in the clear.
	if n := accountKept(t, w, addAccount); n != 0 {
		t.Fatalf("the account kept in the clear in %d places", n)
	}
	var sealed bool
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT data ? 'sealed' FROM whatsapp_flows WHERE kind = 'payroll_add'`).Scan(&sealed)
	if !sealed {
		t.Fatal("not sealed in the row")
	}
	if employeeAdds(w.fake) != 0 {
		t.Fatal("written before Save")
	}

	// Save: added once, as Tunde; the row keeps only the outcome.
	if tok := flowToken(t, call(whatsapp.ScreenAddConfirm, map[string]any{"save": "yes"})); tok != f.FlowToken {
		t.Fatalf("done: %s", tok)
	}
	if st, _ := w.flowCall(t, ep, waSecret, "data_exchange", whatsapp.ScreenAddConfirm, f.FlowToken, map[string]any{"save": "yes"}); st != 427 {
		t.Fatalf("saved twice: %d", st)
	}
	if n := employeeAdds(w.fake); n != 1 {
		t.Fatalf("%d adds", n)
	}
	var data string
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT data::text FROM whatsapp_flows WHERE kind = 'payroll_add'`).Scan(&data)
	if strings.Contains(data, "sealed") || !strings.Contains(data, "Added Musa Ali") {
		t.Fatalf("row after Save: %s", data)
	}
	// The form closes in the chat: the outcome.
	done := w.send(t, num, whatsapptest.FlowCompleted(f.FlowToken))
	if len(done) != 1 || done[0].Text != "[Amara Foods] Added Musa Ali — Guaranty Trust Bank ••6789" {
		t.Fatalf("told: %+v", done)
	}
	sentForm := false
	for _, h := range historyTexts(t, tunde) {
		sentForm = sentForm || h["inbound"] == true && h["kind"] == "form" && h["text"] == "Sent the form"
	}
	if !sentForm {
		t.Fatal("the history says nothing of the form")
	}
	for _, m := range w.graph.Sent(num) {
		if strings.Contains(m.Text, addAccount) {
			t.Fatalf("the account sent: %q", m.Text)
		}
	}
	var via int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'payroll.employee_add' AND detail->>'via' = 'whatsapp_flow'`).Scan(&via)
	if via != 1 || accountKept(t, w, addAccount) != 0 {
		t.Fatalf("audit %d; the account kept in %d places", via, accountKept(t, w, addAccount))
	}
	added := tunde.must(200, "GET", "/v1/payroll/team", nil)["team"].([]any)[0].(map[string]any)
	if e := team.Employee(added["id"].(string)); e.AccountNumber != addAccount || e.ExternalRef == "" || e.Department != "Kitchen" || e.Pay.Gross != 30000000 {
		t.Fatalf("in Payrolla: %+v", e)
	}

	// No longer allowed: refused in the form, nothing written.
	got = w.send(t, num, whatsapptest.Text("add Kemi Ade to payroll"))
	if len(got) != 1 || got[0].Flow != whatsapp.FlowPayrollAdd || got[0].FlowData["first"] != "Kemi" || got[0].FlowData["last"] != "Ade" {
		t.Fatalf("someone new: %+v", got)
	}
	owner.must(200, "PUT", "/v1/roles/preparer", map[string]any{"permissions": []string{"payroll.read"}})
	st, resp := w.flowCall(t, ep, waSecret, "data_exchange", whatsapp.ScreenAddPerson, got[0].FlowToken, person)
	if st != 200 || screenData(t, resp)["error"] != "You can no longer add people to payroll in this business." {
		t.Fatalf("not allowed: %d %v", st, resp)
	}
	if st, _ := w.flowCall(t, ep, waSecret, "data_exchange", whatsapp.ScreenAddPerson, got[0].FlowToken, person); st != 427 {
		t.Fatalf("closed: %d", st)
	}
	// A form past its time is deleted with the chat's retention sweep,
	// whatever it held.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE whatsapp_flows SET expires_at = now() - interval '1 minute' WHERE kind = 'payroll_add'`); err != nil {
		t.Fatal(err)
	}
	w.tick(t)
	var left int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM whatsapp_flows WHERE kind = 'payroll_add'`).Scan(&left)
	if left != 0 {
		t.Fatalf("%d forms left", left)
	}
	_ = musa
}

// Telegram: "add musa to payroll" is a button opening the Add someone
// form as a Mini App; its calls are taken only with Telegram's signed
// initData for a linked account whose person may add people in that
// business; saved, the bot says so in the chat.
func TestPayrollAddTelegramMiniApp(t *testing.T) {
	w := newTGWorld(t)
	w.srv.Egress = &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	f := payrollatest.New(payrollatest.Client{ID: "pyc", Secret: "pys"})
	t.Cleanup(f.Close)
	f.ServeRuns()
	team := payrollatest.NewTeam(f)
	team.AddAccount(addBank, addAccount, "MUSA I. ALI")
	if err := w.env.Registry.Register(payrolla.New(payrolla.Options{BaseURL: f.API(), TestURL: f.API(), LiveURL: f.API()})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	key := f.AddKey("payroll:read", "employees:read", "employees:write", "payroll:write")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "payrolla@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"api_key": key}})
	owner.must(201, "PUT", "/v1/roles/preparer", map[string]any{"permissions": []string{"payroll.prepare"}})
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "tunde@amara.test", "name": "Tunde Bayo", "password": testPassword, "roles": []string{"preparer"}})
	tunde := w.login(t, "tunde@amara.test", testPassword)
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "musa@amara.test", "name": "Musa Ali", "password": testPassword, "roles": []string{"cashier"}})
	musa := w.login(t, "musa@amara.test", testPassword)
	const tundeTG, musaTG = int64(7301), int64(7302)
	w.link(t, tunde, tundeTG, "tunde")
	w.link(t, musa, musaTG, "musa")

	got := w.say(t, tundeTG, "add musa to payroll")
	var link string
	for _, row := range got.Keyboard {
		for _, b := range row {
			if b.WebApp && b.Text == "Add to payroll" {
				link = b.URL
			}
		}
	}
	u, err := url.Parse(link)
	tenant := tenantID(t, tunde).String()
	if err != nil || u.Path != "/tg/payroll-add/"+tenant || u.Query().Get("add") != personID(t, musa).String() || u.Query().Get("name") != "Musa Ali" ||
		!strings.Contains(got.Text, "Add Musa Ali to payroll in this form") {
		t.Fatalf("Mini App button: %+v", got)
	}

	page := func(method, path string, body any, init string) (int, map[string]any) {
		t.Helper()
		return (&client{t: t, base: w.base}).do(method, "/v1/telegram/payroll/"+tenant+path, body, "X-Telegram-Init-Data", init)
	}
	signed := func(account int64) string { return telegram.SignInitData(tgToken, account, time.Now()) }
	open := "/add?add=" + personID(t, musa).String()
	if st, _ := page("GET", open, nil, ""); st != 403 {
		t.Fatalf("no initData: %d", st)
	}
	if st, _ := page("GET", open, nil, telegram.SignInitData("other:token", tundeTG, time.Now())); st != 403 {
		t.Fatalf("signed for another bot: %d", st)
	}
	if st, _ := page("GET", open, nil, telegram.SignInitData(tgToken, tundeTG, time.Now().Add(-2*time.Hour))); st != 403 {
		t.Fatalf("old: %d", st)
	}
	if st, _ := page("GET", open, nil, signed(9999)); st != 403 {
		t.Fatalf("an account not linked: %d", st)
	}
	if st, _ := page("GET", open, nil, signed(musaTG)); st != 403 {
		t.Fatalf("a cashier: %d", st)
	}
	st, out := page("GET", open, nil, signed(tundeTG))
	if st != 200 || out["business"] != "Amara Foods" || out["staff"].(map[string]any)["name"] != "Musa Ali" || len(out["banks"].([]any)) < 10 {
		t.Fatalf("open: %d %v", st, out)
	}
	if st, out := page("POST", "/name-check", map[string]any{"bank_code": addBank, "account_number": addAccount}, signed(tundeTG)); st != 200 || out["checked"] != false {
		t.Fatalf("name check: %d %v", st, out)
	}
	before := len(w.bot.Sent(tundeTG))
	st, out = page("POST", "/team", addBody("tg-musa", map[string]any{"staff_user": personID(t, musa)}), signed(tundeTG))
	if st != 201 || out["employee"].(map[string]any)["bank"].(map[string]any)["last4"] != "6789" {
		t.Fatalf("added: %d %v", st, out)
	}
	told := w.bot.Sent(tundeTG)[before:]
	if len(told) != 1 || told[0].Text != "[Amara Foods] Added Musa Ali — Guaranty Trust Bank ••6789" && told[0].Text != "Added Musa Ali — Guaranty Trust Bank ••6789" {
		t.Fatalf("told: %+v", told)
	}
	var via, kept int
	_ = w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'payroll.employee_add' AND detail->>'via' = 'telegram_mini_app'`).Scan(&via)
	_ = w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%' || $1 || '%'`, addAccount).Scan(&kept)
	if via != 1 || kept != 0 {
		t.Fatalf("audit: %d, the account in %d", via, kept)
	}
	// Adding oneself is not done on the Telegram account alone.
	if st, out := page("POST", "/team", addBody("tg-self", map[string]any{"staff_user": personID(t, tunde)}), signed(tundeTG)); st != 403 || out["code"] != "own_pay" {
		t.Fatalf("added himself from the Mini App: %d %v", st, out)
	}
	// Another business's path: not a member there.
	other := w.tenant(t, "Other Foods", "bola@other.test")
	if st, _ := (&client{t: t, base: w.base}).do("GET", "/v1/telegram/payroll/"+tenantID(t, other).String()+"/add", nil, "X-Telegram-Init-Data", signed(tundeTG)); st != 403 {
		t.Fatalf("another business: %d", st)
	}
}

// The WhatsApp form's Save is keyed on what it sends: a Save refused for
// the account and sent again unchanged is the same write (Payrolla
// answers it again, no second add), and one corrected after the refusal
// is a write of its own, which adds them, rather than the refused one's
// key reused with another body.
func TestPayrollAddWhatsAppFormSavedAfterRefusal(t *testing.T) {
	w, team, _, tunde, _ := addWorld(t)
	const num = "+2348031119302"
	w.bind(t, tunde, num)
	w.flows()
	got := w.send(t, num, whatsapptest.Text("add Kemi Ade to payroll"))
	if len(got) != 1 || got[0].Flow != whatsapp.FlowPayrollAdd {
		t.Fatalf("form: %+v", got)
	}
	tok := got[0].FlowToken
	const ep = "/channels/whatsapp/flows"
	call := func(screen string, data map[string]any) map[string]any {
		t.Helper()
		st, resp := w.flowCall(t, ep, waSecret, "data_exchange", screen, tok, data)
		if st != 200 {
			t.Fatalf("%s: %d", screen, st)
		}
		return resp
	}
	call(whatsapp.ScreenAddPerson, map[string]any{"first": "Kemi", "last": "Ade", "phone": "08011112299", "email": "", "start": "2026-12-01", "department": "",
		"gross": "200,000", "basic": "", "housing": "", "transport": "", "pensionable": true})
	// An account the bank doesn't have: refused on Save, twice the same.
	call(whatsapp.ScreenAddBank, map[string]any{"bank": addBank, "account": "0123456780"})
	for i := range 2 {
		r := call(whatsapp.ScreenAddConfirm, map[string]any{"save": "yes"})
		if r["screen"] != whatsapp.ScreenAddConfirm || screenData(t, r)["error"] == "" {
			t.Fatalf("refused %d: %v", i, r)
		}
	}
	if n := employeeAdds(w.fake); n != 1 {
		t.Fatalf("the same Save, sent again: %d writes", n)
	}
	// Corrected: added, with a key of its own.
	call(whatsapp.ScreenAddBank, map[string]any{"bank": addBank, "account": addAccount})
	if r := call(whatsapp.ScreenAddConfirm, map[string]any{"save": "yes"}); flowToken(t, r) != tok {
		t.Fatalf("corrected Save: %v", r)
	}
	if n := employeeAdds(w.fake); n != 2 {
		t.Fatalf("%d writes", n)
	}
	list := tunde.must(200, "GET", "/v1/payroll/team", nil)["team"].([]any)
	if len(list) != 1 || team.Employee(list[0].(map[string]any)["id"].(string)).AccountNumber != addAccount {
		t.Fatalf("added: %v", list)
	}
	if done := w.send(t, num, whatsapptest.FlowCompleted(tok)); len(done) != 1 || !strings.Contains(done[0].Text, "Added Kemi Ade") {
		t.Fatalf("told: %+v", done)
	}
}

// Someone already in Payrolla, saved in the WhatsApp form: the form
// closes (nothing more can be done in it), and the thread is told why.
func TestPayrollAddWhatsAppFormAlreadyIn(t *testing.T) {
	w, _, _, tunde, musa := addWorld(t)
	const num = "+2348031119303"
	w.bind(t, tunde, num)
	w.flows()
	got := w.send(t, num, whatsapptest.Text("add musa to payroll"))
	if len(got) != 1 || got[0].Flow != whatsapp.FlowPayrollAdd {
		t.Fatalf("form: %+v", got)
	}
	// Added on the web while the form is open.
	tunde.must(201, "POST", "/v1/payroll/team", addBody("web", map[string]any{"staff_user": personID(t, musa), "phone": "08011112277"}))
	tok := got[0].FlowToken
	const ep = "/channels/whatsapp/flows"
	call := func(screen string, data map[string]any) map[string]any {
		t.Helper()
		st, resp := w.flowCall(t, ep, waSecret, "data_exchange", screen, tok, data)
		if st != 200 {
			t.Fatalf("%s: %d", screen, st)
		}
		return resp
	}
	call(whatsapp.ScreenAddPerson, map[string]any{"first": "Musa", "last": "Ali", "phone": "08011112288", "email": "", "start": "2026-12-01", "department": "",
		"gross": "300,000", "basic": "", "housing": "", "transport": "", "pensionable": true})
	call(whatsapp.ScreenAddBank, map[string]any{"bank": addBank, "account": addAccount})
	if r := call(whatsapp.ScreenAddConfirm, map[string]any{"save": "yes"}); flowToken(t, r) != tok {
		t.Fatalf("already in Payrolla: the form stays open: %v", r)
	}
	if done := w.send(t, num, whatsapptest.FlowCompleted(tok)); len(done) != 1 || done[0].Text != "[Amara Foods] Musa Ali is already in Payrolla." {
		t.Fatalf("told: %+v", done)
	}
}

package api_test

import (
	"bytes"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
)

// tgApps is Gorro's world with the Telegram bot.
type tgApps struct {
	*appWorld
	bot *telegramtest.Bot
	in  string
	seq atomic.Int64
}

func newTGApps(t *testing.T) *tgApps {
	t.Helper()
	w := &tgApps{appWorld: newAppWorld(t), bot: telegramtest.New(t, tgToken)}
	w.bot.Username = tgBot
	w.srv.Telegram = telegram.New(w.env.Store.Pool, telegram.Config{BotToken: tgToken, WebhookSecret: tgSecret, BotUsername: tgBot, APIURL: w.bot.URL}, w.env.Egress, slog.New(slog.DiscardHandler))
	hooks := httptest.NewServer(w.srv.TelegramHooks())
	t.Cleanup(hooks.Close)
	w.in = hooks.URL
	return w
}

// send delivers an update and gives all the bot said to the account since.
func (w *tgApps) send(t *testing.T, acct int64, build func(id int64) []byte) []telegramtest.Call {
	t.Helper()
	w.srv.WaitBackground()
	before := len(w.bot.Said(acct))
	req, _ := http.NewRequest("POST", w.in, bytes.NewReader(build(w.seq.Add(1))))
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", tgSecret)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	w.srv.WaitBackground()
	return w.bot.Said(acct)[before:]
}

func (w *tgApps) says(t *testing.T, acct int64, text string) []telegramtest.Call {
	t.Helper()
	return w.send(t, acct, func(id int64) []byte { return telegramtest.Message(id, acct, "tolu", text) })
}

// one is says, answered by one message.
func (w *tgApps) one(t *testing.T, acct int64, text string) telegramtest.Call {
	t.Helper()
	got := w.says(t, acct, text)
	if len(got) != 1 {
		t.Fatalf("%q: %d answers: %s", text, len(got), brief(got))
	}
	return got[0]
}

func brief(cs []telegramtest.Call) string {
	var out []string
	for _, c := range cs {
		var bs []string
		for _, r := range c.Keyboard {
			for _, b := range r {
				bs = append(bs, b.Text)
			}
		}
		out = append(out, c.Method+": "+c.Text+" ["+strings.Join(bs, " | ")+"]")
	}
	return strings.Join(out, "\n")
}

func tgButton(t *testing.T, c telegramtest.Call, words string) telegram.InlineButton {
	t.Helper()
	for _, r := range c.Keyboard {
		for _, b := range r {
			if b.Text == words {
				return b
			}
		}
	}
	t.Fatalf("no button %q: %s", words, brief([]telegramtest.Call{c}))
	return telegram.InlineButton{}
}

func (w *tgApps) tap(t *testing.T, acct int64, c telegramtest.Call, words string) []telegramtest.Call {
	t.Helper()
	b := tgButton(t, c, words)
	if b.Data == "" {
		t.Fatalf("%q opens a page: %+v", words, b)
	}
	return w.send(t, acct, func(id int64) []byte { return telegramtest.Callback(id, acct, c.MessageID, "q", b.Data) })
}

func (w *tgApps) shares(t *testing.T, acct int64, phone string) []telegramtest.Call {
	t.Helper()
	return w.send(t, acct, func(id int64) []byte { return telegramtest.ContactMessage(id, acct, phone, acct) })
}

// bind links an account as linking from Account does.
func (w *tgApps) bind(t *testing.T, person uuid.UUID, acct int64) {
	t.Helper()
	w.exec(t, `INSERT INTO telegram_bindings (user_id, telegram_id, username, verified_at) VALUES ($1, $2, 'tolu', now())`, person, acct)
}

// page is a client as a page opened inside Telegram is.
func (w *tgApps) page(t *testing.T, acct int64) func(want int, method, path string, body any) map[string]any {
	c := &client{t: t, base: w.base}
	return func(want int, method, path string, body any) map[string]any {
		t.Helper()
		return c.must(want, method, path, body, "X-Telegram-Init-Data", telegram.SignInitData(tgToken, acct, time.Now()))
	}
}

// reach is what a call from a page answers, its body aside.
func (w *tgApps) reach(t *testing.T, acct int64, method, path string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("X-Telegram-Init-Data", telegram.SignInitData(tgToken, acct, time.Now()))
	rec := httptest.NewRecorder()
	w.srv.Handler().ServeHTTP(rec, req)
	return rec.Code
}

func pagePath(t *testing.T, b telegram.InlineButton) string {
	t.Helper()
	p, ok := strings.CutPrefix(b.URL, waPublicURL)
	if !ok || !b.WebApp {
		t.Fatalf("not a page: %+v", b)
	}
	return p
}

func isPicture(t *testing.T, c telegramtest.Call) {
	t.Helper()
	if _, err := png.Decode(bytes.NewReader(c.Picture)); c.Method != "sendPhoto" || err != nil {
		t.Fatalf("not a picture (%v): %s", err, brief([]telegramtest.Call{c}))
	}
}

// Joining: the number is shared, the owner says Yes in Taskiem, and only
// there; the chat then has the person's apps.
func TestTelegramJoinByNumber(t *testing.T) {
	w := newTGApps(t)
	const acct = int64(7001)
	c := w.twoWay(t, "+2348031117001")

	hi := w.one(t, acct, "/start")
	if !hi.AskContact || !strings.Contains(hi.Text, "Use your Taskiem here too") || !strings.Contains(hi.Text, waPublicURL+"/account") {
		t.Fatalf("the welcome: %+v", hi)
	}
	// Somebody else's card proves nothing.
	got := w.send(t, acct, func(id int64) []byte { return telegramtest.ContactMessage(id, acct, "+2348031117001", 99) })
	if len(got) != 1 || !strings.Contains(got[0].Text, "not your own number") {
		t.Fatalf("someone else's: %s", brief(got))
	}
	got = w.shares(t, acct, "+2348031117001")
	if len(got) != 2 || !strings.Contains(got[0].Text, "say *Yes*") && !strings.Contains(got[0].Text, "say Yes") {
		t.Fatalf("shared: %s", brief(got))
	}
	if n := w.count(t, `SELECT count(*) FROM telegram_bindings`); n != 0 {
		t.Fatal("linked before anyone said yes")
	}
	msgs := c.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any)
	var ask map[string]any
	for _, m := range msgs {
		if x := m.(map[string]any); strings.Contains(x["text"].(string), "Is that you?") {
			ask = x
		}
	}
	if ask == nil || !strings.Contains(ask["text"].(string), "from Telegram") {
		t.Fatalf("not asked in Taskiem: %v", msgs)
	}
	yes := ask["buttons"].([]any)[0].(map[string]any)["id"].(string)
	// The id of a Yes is no use to anyone else.
	other, _, _, _ := w.person(t, "+2348031117002")
	other.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"reply": yes})
	if n := w.count(t, `SELECT count(*) FROM telegram_bindings`); n != 0 {
		t.Fatal("another person's yes linked it")
	}
	before := len(w.bot.Said(acct))
	out := c.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"reply": yes})
	if !strings.Contains(toJSON(out), "is linked to your Taskiem") {
		t.Fatalf("said yes: %v", out)
	}
	w.srv.WaitBackground()
	said := w.bot.Said(acct)[before:]
	if len(said) != 1 || !strings.Contains(said[0].Text, "That is you, Tolu") || !strings.Contains(said[0].Text, "one app") {
		t.Fatalf("greeted: %s", brief(said))
	}
	tgButton(t, said[0], "Gorro")
	if p := pagePath(t, tgButton(t, said[0], "Find more apps")); p != "/tg/apps?find=1" {
		t.Fatal(p)
	}
	menus := w.bot.Calls("setChatMenuButton")
	if len(menus) != 1 || menus[0].Menu.URL != waPublicURL+"/tg/apps" {
		t.Fatalf("the menu button: %+v", menus)
	}
	isPicture(t, w.tap(t, acct, said[0], "Gorro")[0])
	// Said again: it is over.
	if out := c.must(200, "POST", "/v1/me/taskiem-chat", map[string]any{"reply": yes}); !strings.Contains(toJSON(out), "too long ago") {
		t.Fatalf("yes twice: %v", out)
	}
	// Another Telegram with the same number: the account has one.
	if got := w.shares(t, 7002, "+2348031117001"); len(got) != 1 || !strings.Contains(got[0].Text, "another Telegram linked") {
		t.Fatalf("a second one: %s", brief(got))
	}
	// Settings on You has it, with Unlink.
	if b := c.must(200, "GET", "/v1/me/telegram", nil); b["linked"] != true {
		t.Fatalf("settings: %v", b)
	}
	c.must(204, "DELETE", "/v1/me/telegram", nil)
	if n := w.count(t, `SELECT count(*) FROM telegram_bindings`); n != 0 {
		t.Fatal("still linked")
	}
}

// Joining with a code: only someone a code signs in to, in no business.
func TestTelegramJoinByCode(t *testing.T) {
	w := newTGApps(t)
	const acct = int64(7101)
	w.twoWay(t, "+2348031117101")
	got := w.shares(t, acct, "+2348031117101")
	got = w.tap(t, acct, got[1], "Send me a code")
	if len(got) != 1 || !strings.Contains(got[0].Text, "6-digit code") {
		t.Fatalf("a code: %s", brief(got))
	}
	code := w.sms.code(t, "+2348031117101")
	if got := w.one(t, acct, "000000"); !strings.Contains(got.Text, "not right") {
		t.Fatalf("a wrong code: %s", got.Text)
	}
	got = w.says(t, acct, code)
	if len(got) != 1 || !strings.Contains(got[0].Text, "That is you, Tolu") {
		t.Fatalf("the code: %s", brief(got))
	}
	// Typed codes are over: the next number is only words.
	if n := w.count(t, `SELECT count(*) FROM telegram_bindings WHERE telegram_id = $1`, acct); n != 1 {
		t.Fatal("not linked")
	}

	// A person in a business: asked in Taskiem, never a code.
	const boss = int64(7102)
	_, id, _, _ := w.person(t, "+2348031117102")
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'member')`, w.tenant, id)
	if got := w.shares(t, boss, "+2348031117102"); len(got) != 1 || !strings.Contains(got[0].Text, "Found you") {
		t.Fatalf("in a business: %s", brief(got))
	}
	// Nobody's number.
	if got := w.shares(t, 7103, "+2348031117199"); len(got) != 2 || !strings.Contains(got[0].Text, "No Taskiem account") {
		t.Fatalf("nobody's: %s", brief(got))
	}
}

// /gorro in the bot: its card as a picture with its buttons, a form and a
// PIN on pages, choices as buttons, and a payment.
func TestTelegramApp(t *testing.T) {
	w := newTGApps(t)
	const acct = int64(7201)
	w.twoWay(t, "+2348031117201")
	c, person, wallet := w.saver(t, "+2348031117202")
	w.bind(t, person, acct)
	page := w.page(t, acct)

	home := w.one(t, acct, "/gorro")
	isPicture(t, home)
	if !strings.HasPrefix(home.Text, "Gorro") || !strings.Contains(home.Text, "Checked by Taskiem") {
		t.Fatalf("the caption: %q", home.Text)
	}
	if p := pagePath(t, tgButton(t, home, "Open Gorro")); p != "/tg/app/gorro" {
		t.Fatal(p)
	}
	got := w.tap(t, acct, home, "Balance")
	if len(got) != 1 || !strings.Contains(got[0].Text, "Gorro balance") {
		t.Fatalf("balance: %s", brief(got))
	}
	isPicture(t, got[0])
	// In words, as in Taskiem's own chat; and it is the same chat.
	if got := w.one(t, acct, "gorro balance"); !strings.Contains(got.Text, "Gorro balance") {
		t.Fatalf("in words: %s", got.Text)
	}
	if n := len(appCards(t, c.must(200, "GET", "/v1/me/taskiem-chat", nil))); n != 4 { // added, then three here
		t.Fatalf("%d cards in the Taskiem chat", n)
	}

	// Something it changes is asked about first; No leaves it.
	yes := w.tap(t, acct, home, "Move ₦500")
	if len(yes) != 1 {
		t.Fatalf("moving: %s", brief(yes))
	}
	if got := w.tap(t, acct, yes[0], "No"); len(got) != 1 || !strings.Contains(got[0].Text, "Nothing was done") {
		t.Fatalf("no: %s", brief(got))
	}
	if got := w.tap(t, acct, yes[0], "Yes"); len(got) != 1 || got[0].Method == "sendPhoto" {
		t.Fatalf("yes after no: %s", brief(got))
	}
	yes = w.tap(t, acct, home, "Move ₦500")
	if got := w.tap(t, acct, yes[0], "Yes"); len(got) != 1 || strings.Contains(got[0].Text, "Nothing was done") {
		t.Fatalf("yes: %s", brief(got))
	}
	// Words it does not know: what it can do, each a button.
	pick := w.one(t, acct, "/gorro abracadabra")
	if got := w.tap(t, acct, pick, "Statement"); len(got) != 1 {
		t.Fatalf("picked: %s", brief(got))
	}

	// A form is filled in on its page.
	form := w.one(t, acct, "/gorro save")
	p := pagePath(t, tgButton(t, form, "Fill it in"))
	id, ok := strings.CutPrefix(p, "/tg/card/")
	if !ok {
		t.Fatal(p)
	}
	card := page(200, "GET", "/v1/me/app-cards/"+id, nil)["message"].(map[string]any)
	if card["kind"] != "app" || !strings.Contains(card["text"].(string), `"view":"form"`) {
		t.Fatalf("the form: %v", card)
	}
	asked := oneCard(t, page(200, "POST", "/v1/me/apps/gorro/commands/save", map[string]any{"input": map[string]any{"amount": 5000}}), "pay")

	// A PIN typed in the chat meanwhile: deleted, not kept, not tried.
	gone := len(w.bot.Calls("deleteMessage"))
	if got := w.one(t, acct, "4829"); !strings.Contains(got.Text, "deleted it") {
		t.Fatalf("a PIN alone: %s", got.Text)
	}
	if got := w.one(t, acct, "my gorro pin is 4829"); !strings.Contains(got.Text, "deleted it") {
		t.Fatalf("a PIN named: %s", got.Text)
	}
	if n := len(w.bot.Calls("deleteMessage")) - gone; n != 2 {
		t.Fatalf("%d deleted", n)
	}
	// On its own, not as digits of an id or of a time.
	pin := regexp.MustCompile(`(^|[^0-9a-f.-])4829([^0-9a-f-]|$)`)
	if !pin.MatchString(`{"text":"my gorro pin is 4829"}`) || !pin.MatchString(`"4829"`) {
		t.Fatal("a PIN would not be seen")
	}
	if at := pin.FindString(toJSON(c.must(200, "GET", "/v1/me/taskiem-chat", nil))); at != "" {
		t.Fatalf("a PIN was kept: %q", at)
	}

	// The payment, on the page, with the Taskiem PIN; its end in the chat.
	made := page(201, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(asked)}})["payment"].(map[string]any)
	// Nothing but what an app asked for is paid there.
	bank := map[string]any{"account_number": "0123456789", "bank_name": "GTBank", "amount_kobo": 100000}
	if e := page(403, "POST", "/v1/me/payments", bank); e["code"] != "in_taskiem" {
		t.Fatalf("a payment to anyone: %v", e)
	}
	if own, ok := c.must(201, "POST", "/v1/me/payments", bank)["payment"].(map[string]any); ok {
		page(404, "GET", "/v1/me/payments/"+own["id"].(string), nil)
		page(404, "POST", "/v1/me/payments/"+own["id"].(string)+"/confirm", map[string]any{"pin": fpPin})
		page(404, "POST", "/v1/me/payments/"+own["id"].(string)+"/cancel", nil)
	}
	had := w.sv.Balance(wallet)
	before := len(w.bot.Said(acct))
	page(202, "POST", "/v1/me/payments/"+made["id"].(string)+"/confirm", map[string]any{"pin": fpPin})
	w.env.Drain(t)
	w.settle(t)
	w.round(t)
	if d := had - w.sv.Balance(wallet); d != 500000 {
		t.Fatalf("%d left the wallet", d)
	}
	said := w.bot.Said(acct)[before:]
	var paid telegramtest.Call
	for _, x := range said {
		if x.Method == "sendPhoto" {
			paid = x
		}
	}
	isPicture(t, paid)
	if !strings.Contains(paid.Text, "₦5,000") {
		t.Fatalf("paid: %s", brief(said))
	}
	pagePath(t, tgButton(t, paid, "Receipt"))
	isPicture(t, w.tap(t, acct, paid, "See my savings")[0])

	// Taking out: choices as buttons, then the company's PIN on a page.
	oneCard(t, page(200, "POST", "/v1/me/apps/gorro/commands/withdraw", map[string]any{"input": map[string]any{"amount": 1000}}), "ask")
}

// Pages inside Telegram reach what they need and no more.
func TestTelegramPageReach(t *testing.T) {
	w := newTGApps(t)
	const acct = int64(7301)
	c := w.twoWay(t, "+2348031117301")
	id := userID(t, c)
	page := w.page(t, acct)
	page(401, "GET", "/v1/me/apps", nil) // linked to no one
	w.bind(t, id, acct)
	if out := page(200, "GET", "/v1/me/apps", nil); len(out["apps"].([]any)) != 1 {
		t.Fatalf("apps: %v", out)
	}
	for _, x := range [][2]string{{"DELETE", "/v1/me/apps/gorro"}, {"PATCH", "/v1/me/apps/gorro"}, {"GET", "/v1/me"}, {"PUT", "/v1/me/pin"}, {"GET", "/v1/me/taskiem-chat"},
		{"POST", "/v1/me/switch"}, {"GET", "/v1/me/devices"}, {"POST", "/v1/me/payments/name-check"}, {"POST", "/v1/me/wallet/withdraw"}} {
		if st := w.reach(t, acct, x[0], x[1]); st != 401 {
			t.Errorf("%s %s: %d", x[0], x[1], st)
		}
	}
	bad := &client{t: t, base: w.base, token: c.token}
	bad.must(401, "GET", "/v1/me/apps", nil, "X-Telegram-Init-Data", telegram.SignInitData("1:other", acct, time.Now()))
	bad.must(401, "GET", "/v1/me/apps", nil, "X-Telegram-Init-Data", telegram.SignInitData(tgToken, acct, time.Now().Add(-2*time.Hour)))
	// Another person's card.
	other, _, _, _ := w.person(t, "+2348031117302")
	w.gorro.Save("+2348031117302", 10_000)
	other.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	theirs := askWith(t, other, "balance", nil, "answer")
	page(404, "GET", "/v1/me/app-cards/"+theirs["message"].(string), nil)

	resp, err := http.Get(w.base + "/tg/apps")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if p := resp.Header.Get("Content-Security-Policy"); !strings.Contains(p, "frame-ancestors https://web.telegram.org") || resp.Header.Get("X-Frame-Options") != "" {
		t.Fatalf("framed by Telegram: %s", p)
	}
}

// Someone in a business: "/gorro" and an app's name go to their own chat,
// the rest to the business.
func TestTelegramAppInBusiness(t *testing.T) {
	w := newTGApps(t)
	const acct = int64(7401)
	c := w.twoWay(t, "+2348031117401")
	id := userID(t, c)
	w.bind(t, id, acct)
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, w.tenant, id)
	home := w.one(t, acct, "/gorro@"+tgBot)
	isPicture(t, home)
	isPicture(t, w.one(t, acct, "gorro"))
	isPicture(t, w.tap(t, acct, home, "Balance")[0])
	if got := w.one(t, acct, "/apps"); !strings.Contains(got.Text, "one app") {
		t.Fatalf("/apps: %s", got.Text)
	}
	if got := w.says(t, acct, "help"); len(got) == 0 || strings.Contains(brief(got), "one app") {
		t.Fatalf("help is the business's: %s", brief(got))
	}
	// A pin that is sold is not a PIN.
	gone := len(w.bot.Calls("deleteMessage"))
	w.says(t, acct, "safety pin 2000")
	if len(w.bot.Calls("deleteMessage")) != gone {
		t.Fatal("deleted what was not a PIN")
	}
}

// What a company says later comes to the chat its app was last used in.
func TestTelegramAppLater(t *testing.T) {
	w := newTGApps(t)
	const acct = int64(7501)
	c := w.twoWay(t, "+2348031117501")
	w.bind(t, userID(t, c), acct)
	ask := w.one(t, acct, "/gorro rider")
	wait := w.tap(t, acct, ask, "Yes")
	if len(wait) != 1 || !strings.Contains(wait[0].Text, "looking for a rider") {
		t.Fatalf("waiting: %s", brief(wait))
	}
	if again := w.tap(t, acct, wait[0], "Look again"); len(again) != 1 || !strings.Contains(again[0].Text, "looking for a rider") {
		t.Fatalf("looked at: %s", brief(again))
	}
	tgButton(t, wait[0], "Stop looking")
	own := keyFor(t, w.owner, "", "app.answer")
	found := map[string]any{"answer": map[string]any{"type": "card", "title": "Musa is coming", "pairs": []any{map[string]any{"label": "Bike", "value": "LAG 123"}}, "buttons": []any{map[string]any{"label": "Call Musa", "call": "+2348031110000"}}}}
	before := len(w.bot.Said(acct))
	own.must(204, "POST", "/v1/app/answers/"+w.gorro.Waits()[0], found)
	w.srv.WaitBackground()
	said := w.bot.Said(acct)[before:]
	if len(said) != 1 || !strings.Contains(said[0].Text, "answered you") {
		t.Fatalf("later: %s", brief(said))
	}
	isPicture(t, said[0])
	if got := w.tap(t, acct, said[0], "Call Musa"); len(got) != 1 || got[0].Phone != "+2348031110000" {
		t.Fatalf("called: %+v", got)
	}
	// Used in the app since: only told there.
	onRequest(t, c, askWith(t, c, "rider", nil, "confirm"), "confirm", nil, "waiting")
	before = len(w.bot.Said(acct))
	own.must(204, "POST", "/v1/app/answers/"+w.gorro.Waits()[1], found)
	w.srv.WaitBackground()
	if n := len(w.bot.Said(acct)) - before; n != 0 {
		t.Fatalf("%d sent to Telegram for the app", n)
	}
}

// Paying what an app asks for, on a page inside Telegram: with the person's
// Taskiem PIN and never a passkey, and what came of it goes to the chat.
func TestTelegramPagePay(t *testing.T) {
	const acct = int64(7306)
	w := newTGApps(t)
	w.twoWay(t, "+2348031117311")
	_, person, wallet := w.saver(t, "+2348031117312")
	w.bind(t, person, acct)
	page := w.page(t, acct)

	card := oneCard(t, page(200, "POST", "/v1/me/apps/gorro/commands/save", map[string]any{"input": map[string]any{"amount": 5000}}), "pay")
	x := page(201, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(card)}})["payment"].(map[string]any)
	confirm := "/v1/me/payments/" + x["id"].(string) + "/confirm"
	if e := page(403, "POST", confirm, map[string]any{}); toJSON(e["methods"]) != `["pin"]` {
		t.Fatalf("how: %v", e)
	}
	// No PIN to give: said, with where it can be paid, and never a passkey.
	w.exec(t, `UPDATE whatsapp_pins SET locked_until = now() + interval '10 minutes' WHERE user_id = $1`, person)
	if e := page(403, "POST", confirm, map[string]any{}); e["code"] != "in_taskiem" || strings.Contains(e["error"].(string), "passkey") || !strings.Contains(e["error"].(string), "locked") {
		t.Fatalf("locked: %v", e)
	}
	w.exec(t, `UPDATE whatsapp_pins SET locked_until = NULL WHERE user_id = $1`, person)
	page(403, "POST", confirm, map[string]any{"pin": "0000"})
	had, before := w.sv.Balance(wallet), len(w.bot.Said(acct))
	page(202, "POST", confirm, map[string]any{"pin": fpPin})
	w.env.Drain(t)
	w.settle(t)
	w.round(t)
	if d := had - w.sv.Balance(wallet); d != 500_000 {
		t.Fatalf("%d left the wallet", d)
	}
	now := page(200, "GET", "/v1/me/app-cards/"+card["message"].(string), nil)["message"].(map[string]any)
	if !strings.Contains(now["text"].(string), `"state":"paid"`) {
		t.Fatalf("its card: %v", now)
	}
	said := w.bot.Said(acct)[before:]
	if len(said) != 1 {
		t.Fatalf("told in the chat: %s", brief(said))
	}
	isPicture(t, said[0])
	tgButton(t, said[0], "Receipt")
}

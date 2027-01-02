package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// beeShop is a business that adds another company's app: its owner, and one of
// its people.
type beeShop struct {
	id           uuid.UUID
	owner, staff *client
	ownerID      uuid.UUID
	staffID      uuid.UUID
	phone        string
	key          *webauthntest.Authenticator
}

// shop makes Mama Bee Foods, whose own WhatsApp line is phone (its owner
// signs in with another, which no company is told), with Chika at work
// in it, and has Gorro open to businesses.
func (w *appWorld) shop(t *testing.T, doc map[string]any, phone string) *beeShop {
	t.Helper()
	doc["for"] = []any{"people", "businesses"}
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": 1})
	w.live(t)
	s := &beeShop{phone: phone}
	s.owner = w.world.tenant(t, "Mama Bee Foods", "bee@bee.test")
	s.id = w.id(t, "Mama Bee Foods")
	w.world.tenant(t, "Chika's own", "chika@bee.test")
	for mail, to := range map[string]*uuid.UUID{"bee@bee.test": &s.ownerID, "chika@bee.test": &s.staffID} {
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT id FROM users WHERE email = $1`, mail).Scan(to); err != nil {
			t.Fatal(err)
		}
	}
	w.exec(t, `UPDATE users SET name = 'Chika Obi' WHERE id = $1`, s.staffID)
	w.exec(t, `INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348099990001')`, s.ownerID)
	w.exec(t, `INSERT INTO whatsapp_numbers (phone_number_id, tenant_id, waba_id, display_number, created_by) VALUES ('100100100100', $1, '100100100101', $2, 'x')`, s.id, phone)
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'operator')`, s.id, s.staffID)
	w.exec(t, `DELETE FROM memberships WHERE user_id = $1 AND tenant_id <> $2`, s.staffID, s.id)
	s.staff = w.login(t, "chika@bee.test", "correct horse battery")
	return s
}

func shopSays(t *testing.T, c *client, text, view string) map[string]any {
	t.Helper()
	return oneCard(t, c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text}), view)
}

func shopAsks(t *testing.T, c *client, command string, in map[string]any, view string) map[string]any {
	t.Helper()
	return oneCard(t, c.must(200, "POST", "/v1/business/apps/gorro/commands/"+command, map[string]any{"input": in}), view)
}

// A business adds another company's app: the company has one customer, the
// business, and is told who of it asked by name alone.
func TestBusinessAppInside(t *testing.T) {
	w := newAppWorld(t)
	b := w.shop(t, w.gorro.Document(), "+2348031119301")
	w.gorro.Save(b.phone, 45_000)

	// Before it is added: staff see who can, and the owner the sheet.
	if c := shopSays(t, b.staff, "/gorro", "not_yours"); c["trouble"] != "owner" {
		t.Fatalf("staff: %v", c)
	}
	b.staff.must(403, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees})
	b.staff.must(204, "POST", "/v1/business/apps/gorro/ask-owner", nil)
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND link = '/a/gorro'`, b.id, b.ownerID); n != 1 {
		t.Fatalf("the owner was told %d times, where to add it", n)
	}
	add := shopSays(t, b.owner, "/gorro", "add")
	if a := toJSON(add["app"]); !strings.Contains(a, `"businesses"`) {
		t.Fatalf("the add sheet: %s", a)
	}
	if p := toJSON(b.owner.must(200, "GET", "/v1/business/apps/gorro/people", nil)); !strings.Contains(p, "Chika Obi") {
		t.Fatalf("who to choose from: %s", p)
	}
	w.gorro.Forget()
	home := oneCard(t, b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees}), "answer")
	if !strings.Contains(toJSON(home["answer"]), "₦45,000") {
		t.Fatalf("home: %v", home)
	}
	w.srv.WaitBackground()
	seen, _ := w.gorro.Seen()
	for _, q := range seen {
		if q.Customer.Type != bizapps.CustomerBusiness || q.Customer.Name != "Mama Bee Foods" || q.Customer.Phone != b.phone || q.Customer.Email != "" {
			t.Fatalf("what was sent: %+v", q)
		}
	}
	if len(seen) < 2 || seen[0].AskedBy == nil && seen[1].AskedBy == nil {
		t.Fatalf("who asked: %+v", seen)
	}

	// Chika is not chosen yet: nothing reaches the company, by any way.
	w.gorro.Forget()
	if c := shopSays(t, b.staff, "/gorro balance", "not_yours"); c["trouble"] != "staff" {
		t.Fatalf("not chosen: %v", c)
	}
	b.staff.must(403, "POST", "/v1/business/apps/gorro/commands/balance", nil)
	b.staff.must(403, "GET", "/v1/business/apps/gorro/home", nil)
	b.staff.must(403, "GET", "/v1/business/apps/gorro/people", nil)
	b.staff.must(403, "DELETE", "/v1/business/apps/gorro", nil)
	if got, _ := w.gorro.Seen(); len(got) != 0 {
		t.Fatalf("sent for one who may not: %+v", got)
	}
	// They ask the owner, who is told once.
	b.staff.must(204, "POST", "/v1/business/apps/gorro/ask-owner", nil)
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND title = 'Chika Obi asks to use Gorro' AND link = '/apps/gorro'`, b.id, b.ownerID); n != 1 {
		t.Fatalf("the owner was told %d times", n)
	}

	// Chosen: they ask, and the company knows them by name and an id of its own.
	b.owner.must(200, "PUT", "/v1/business/apps/gorro/people", map[string]any{"people": []any{map[string]any{"id": b.staffID}}})
	if c := shopSays(t, b.staff, "/gorro balance", "answer"); !strings.Contains(toJSON(c["answer"]), "₦45,000") {
		t.Fatalf("chosen: %v", c)
	}
	seen, _ = w.gorro.Seen()
	q := seen[len(seen)-1]
	if q.AskedBy == nil || q.AskedBy.Name != "Chika Obi" || !strings.HasPrefix(q.AskedBy.ID, "mem_") || strings.Contains(toJSON(seen), b.staffID.String()) || strings.Contains(toJSON(seen), "chika@") {
		t.Fatalf("who asked: %+v", q)
	}
	// The same company knows the owner on their own side as another customer.
	if ids := w.count(t, `SELECT count(DISTINCT person_id) FROM app_customers WHERE tenant_id = $1 AND for_business`, w.tenant); ids != 1 {
		t.Fatalf("%d customers", ids)
	}

	// What Chika asked is Chika's to say yes to, and the owner's; the card is
	// in Chika's chat alone.
	c := shopAsks(t, b.staff, "move", map[string]any{"amount": 1000, "to": "Rent"}, "confirm")
	if cards := appCards(t, b.owner.must(200, "GET", "/v1/taskiem-chat", nil)); strings.Contains(toJSON(cards), c["request"].(string)) {
		t.Fatal("in the owner's chat too")
	}
	done := oneCard(t, b.staff.must(200, "POST", "/v1/business/app-requests/"+c["request"].(string)+"/confirm", nil), "answer")
	if !strings.Contains(toJSON(done), "44,000") {
		t.Fatalf("moved: %v", done)
	}
	own := shopAsks(t, b.owner, "move", map[string]any{"amount": 1000, "to": "Rent"}, "confirm")
	b.staff.must(404, "POST", "/v1/business/app-requests/"+own["request"].(string)+"/confirm", nil)
	sent := toJSON(b.owner.must(200, "GET", "/v1/business/apps/gorro/sent", nil))
	if !strings.Contains(sent, `"by":"Chika Obi"`) {
		t.Fatalf("who asked what: %s", sent)
	}
	if s := toJSON(b.staff.must(200, "GET", "/v1/business/apps/gorro/sent", nil)); strings.Contains(s, own["request"].(string)) {
		t.Fatalf("staff see the owner's: %s", s)
	}

	// Chika leaves the business, and comes back: chosen no more.
	w.exec(t, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`, b.id, b.staffID)
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'operator')`, b.id, b.staffID)
	if c := shopSays(t, b.staff, "/gorro balance", "not_yours"); c["trouble"] != "staff" {
		t.Fatalf("back again: %v", c)
	}

	// Removed: told once, and nobody uses it.
	b.owner.must(204, "DELETE", "/v1/business/apps/gorro", nil)
	w.srv.WaitBackground()
	seen, _ = w.gorro.Seen()
	if last := seen[len(seen)-1]; last.Kind != bizapps.KindRemoved || last.Customer.Type != bizapps.CustomerBusiness {
		t.Fatalf("not told of the removal: %+v", last)
	}
	shopSays(t, b.owner, "/gorro balance", "add")
}

// The company's own PIN is the business's one account there: the owner, and
// whom they choose for it.
func TestBusinessAppInsidePIN(t *testing.T) {
	w := newAppWorld(t)
	b := w.shop(t, w.gorro.TwoWayDocument(), "+2348031119302")
	w.gorro.Save(b.phone, 10_000)
	b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees, "people": []any{map[string]any{"id": b.staffID}}})
	toPIN := func(c *client, view string) map[string]any {
		t.Helper()
		ask := shopAsks(t, c, "withdraw", map[string]any{"amount": 500}, "ask")
		value := ask["ask"].(map[string]any)["choices"].([]any)[0].(map[string]any)["value"]
		card := oneCard(t, c.must(200, "POST", "/v1/business/app-requests/"+ask["request"].(string)+"/answer", map[string]any{"value": value}), "confirm")
		return oneCard(t, c.must(200, "POST", "/v1/business/app-requests/"+card["request"].(string)+"/confirm", nil), view)
	}
	card := toPIN(b.staff, "not_yours")
	if card["trouble"] != "pin" || card["pin"] != nil {
		t.Fatalf("a PIN not theirs: %v", card)
	}
	// Looked at again, the same.
	for _, x := range appCards(t, b.staff.must(200, "GET", "/v1/taskiem-chat", nil)) {
		if x["view"] == "pin" {
			t.Fatalf("a PIN not theirs, in the chat: %v", x)
		}
	}
	b.staff.must(403, "POST", "/v1/business/app-requests/"+card["request"].(string)+"/pin", map[string]any{"pin": "x"})
	b.owner.must(200, "PUT", "/v1/business/apps/gorro/people", map[string]any{"people": []any{map[string]any{"id": b.staffID, "pin": true}}})
	// Added again, who uses it stays as it was, unless the owner says.
	added := map[string]any{"handle": "gorro", "sees": allSees}
	b.owner.must(200, "POST", "/v1/business/apps", added)
	card = toPIN(b.staff, "pin")
	out := oneCard(t, b.staff.must(200, "POST", "/v1/business/app-requests/"+card["request"].(string)+"/pin", map[string]any{"pin": lockFor(t, w, card, "4821")}), "answer")
	if w.gorro.Taken() != 500 {
		t.Fatalf("taken: %d %v", w.gorro.Taken(), out)
	}
	added["people"] = []any{}
	b.owner.must(200, "POST", "/v1/business/apps", added)
	if c := shopSays(t, b.staff, "/gorro balance", "not_yours"); c["trouble"] != "staff" {
		t.Fatalf("chosen no more: %v", c)
	}
	// Somebody not of the business: refused, and not half added.
	b.owner.must(204, "DELETE", "/v1/business/apps/gorro", nil)
	added["people"] = []any{map[string]any{"id": uuid.New()}}
	b.owner.must(409, "POST", "/v1/business/apps", added)
	if n := w.count(t, `SELECT count(*) FROM person_apps WHERE person_id = $1`, b.id); n != 0 {
		t.Fatal("added all the same")
	}
}

// A message from the company is for all who use its app; the answer it gives
// later, for the one who asked.
func TestBusinessAppInsideTold(t *testing.T) {
	w := newAppWorld(t)
	// Noon, whenever the test runs: messages wait from 9 at night to 7.
	lagos, _ := time.LoadLocation("Africa/Lagos")
	d := time.Now().In(lagos)
	noon := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, lagos)
	w.srv.AppNow = func() time.Time { return noon }
	b := w.shop(t, w.gorro.Document(), "+2348031119303")
	w.gorro.Save(b.phone, 10_000)
	b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees, "people": []any{map[string]any{"id": b.staffID}}})
	var cust string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT customer_id FROM app_customers WHERE person_id = $1`, b.id).Scan(&cust); err != nil {
		t.Fatal(err)
	}
	keyFor(t, w.owner, "", "app.answer").must(204, "POST", "/v1/app/tell", map[string]any{"id": "m-1", "customer": cust, "kind": "done", "answer": map[string]any{"type": "card", "title": "Your rent is paid."}})
	w.srv.WaitBackground()
	for who, c := range map[string]*client{"the owner": b.owner, "Chika": b.staff} {
		if !strings.Contains(toJSON(appCards(t, c.must(200, "GET", "/v1/taskiem-chat", nil))), "Your rent is paid.") {
			t.Errorf("%s was not told", who)
		}
	}
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = 'Gorro has a message for you'`, b.id); n != 2 {
		t.Errorf("%d notices", n)
	}
}

// An app for people only is not added to a business, nor one for businesses
// only to a person's own chat; what they have they keep.
func TestBusinessAppInsideFor(t *testing.T) {
	w := newAppWorld(t)
	b := w.shop(t, w.gorro.Document(), "+2348031119304")
	w.gorro.Save(b.phone, 10_000)
	b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees})
	doc := w.gorro.Document()
	rev := 2
	for _, whom := range []string{"people", "businesses"} {
		doc["for"] = []any{whom}
		w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": rev})
		w.owner.must(200, "POST", "/v1/app/publish", nil)
		rev++
		tolu, _, _, _ := w.person(t, map[string]string{"people": "+2348031119305", "businesses": "+2348031119306"}[whom])
		shopSays(t, b.owner, "/gorro balance", "answer") // theirs already
		if whom == "businesses" {
			tolu.must(409, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
			if c := saysApp(t, tolu, "/gorro", "not_yours"); c["trouble"] != "businesses" {
				t.Errorf("on You: %v", c)
			}
			continue
		}
		other := w.world.tenant(t, "Bola Bakes", "bola@bola.test")
		if c := shopSays(t, other, "/gorro", "not_yours"); c["trouble"] != "people" {
			t.Errorf("for people only: %v", c)
		}
		other.must(409, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees})
	}
	// Its own app is not added to itself.
	w.owner.must(409, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees})
}

// A tool of the business's own by an app's name opens first; the app opens
// from the list. An app's workflow is told who of the business asked.
func TestBusinessAppInsideNames(t *testing.T) {
	w := newAppWorld(t)
	d := w.gorro.Document()
	const where = `{"schema":"wd/v1","id":"wf_where","version":1,"name":"My card","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{}}},
		"outputs":[{"name":"who","type":"string","title":"Who","description":"Who","value":"=steps.look.output.who","public":true}],
		"tool":{"name":"My card","command":"my-card","about":"Where your card is","for":"customers","answer":{"type":"text","text":"='Asked by ' + outputs.who"}},
		"steps":[{"id":"look","type":"transform","config":{"output":{"who":"=trigger.customer.type + (trigger.customer.asked_by.name == 'Chika Obi' ? ', Chika' : ', nobody')"}}}]}`
	d["commands"] = append(d["commands"].([]any), map[string]any{"name": "card", "about": "Where your card is", "workflow": publishFlow(t, w.owner, where)})
	b := w.shop(t, d, "+2348031119307")
	w.gorro.Save(b.phone, 10_000)
	b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees, "people": []any{map[string]any{"id": b.staffID}}})
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
				w.env.Drain(t)
			}
		}
	}()
	defer func() { close(stop); <-stopped }()
	if c := shopSays(t, b.staff, "/gorro card", "answer"); !strings.Contains(toJSON(c["answer"]), "Asked by business, Chika") {
		t.Errorf("a workflow is told: %v", c)
	}

	own := strings.NewReplacer("wf_where", "wf_own", "my-card", "gorro", "My card", "Our Gorro", `"for":"customers"`, `"for":"members"`, "=trigger.customer.type + (trigger.customer.asked_by.name == 'Chika Obi' ? ', Chika' : ', nobody')", "us").Replace(where)
	publishFlow(t, b.owner, own)
	if c := appCards(t, b.owner.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "/gorro"})); len(c) != 0 {
		t.Errorf("the app's card, not the business's own tool: %v", c)
	}
	if a := toJSON(b.owner.must(200, "GET", "/v1/business/apps", nil)); !strings.Contains(a, `"own_word":true`) {
		t.Errorf("told apart in the list: %s", a)
	}
	oneCard(t, b.owner.must(200, "POST", "/v1/business/apps/gorro/open", nil), "pick")
}

// A business removed for good takes what it did in others' apps with it.
func TestBusinessAppInsideRemoved(t *testing.T) {
	w := newAppWorld(t)
	b := w.shop(t, w.gorro.Document(), "+2348031119308")
	w.gorro.Save(b.phone, 10_000)
	b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees, "people": []any{map[string]any{"id": b.staffID}}})
	shopSays(t, b.staff, "/gorro balance", "answer")
	w.exec(t, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, b.id)
	w.exec(t, `INSERT INTO tenant_closings (tenant_id, reason, closed_by, reminded_at, remove_at, try_at) VALUES ($1, 'They stopped trading', 'boss@taskiem.test', now(), now() - interval '1 minute', now() - interval '1 minute')`, b.id)
	if err := w.srv.ClosingSweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	for _, q := range []string{`person_apps WHERE person_id`, `business_app_people WHERE tenant_id`, `app_customers WHERE removed_at IS NULL AND person_id`} {
		if n := w.count(t, `SELECT count(*) FROM `+q+` = $1`, b.id); n != 0 {
			t.Errorf("%s: %d left", q, n)
		}
	}
}

// Words after an app's name are read as on a person's own side: the model
// chooses among that app's commands alone, and is not told what it answered.
func TestBusinessAppInsideWords(t *testing.T) {
	w := newAppWorld(t)
	b := w.shop(t, w.gorro.Document(), "+2348031119309")
	w.gorro.Save(b.phone, 45_321)
	b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees, "people": []any{map[string]any{"id": b.staffID}}})
	var prompts []string
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		p := ai.PromptText(req)
		prompts = append(prompts, p)
		if !strings.Contains(p, "gorro.balance") {
			return &ai.Response{Text: `{"kind":"cannot","id":"","pick":"","values":[],"command":"","reply":"I cannot do that."}`}, nil
		}
		return &ai.Response{Text: `{"kind":"tool","id":"gorro.balance","pick":"","values":[],"command":"","reply":""}`}, nil
	}}}
	if c := shopSays(t, b.staff, "/gorro abeg how much we don keep so far", "answer"); !strings.Contains(toJSON(c["answer"]), "₦45,321") {
		t.Fatalf("its own words: %v", c)
	}
	if len(prompts) != 1 || strings.Contains(prompts[0], "45,321") {
		t.Fatalf("the model was asked: %v", prompts)
	}
}

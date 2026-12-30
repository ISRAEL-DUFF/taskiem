package api_test

import (
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/xenibase"
	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
)

// stockTables gives the world stock, kept in the business's tables.
func stockTables(t *testing.T, w *billsWorld) {
	t.Helper()
	pg := xenibasetest.New(t)
	pg.AddToken(xenibasetest.Token{Secret: tablesPlatformToken, Name: "platform", Scopes: []string{"read", "write", "admin"}, ExpiresAt: time.Now().Add(365 * 24 * time.Hour)})
	if err := w.env.Registry.Register(xenibase.New(xenibase.Options{BaseURL: pg.URL})); err != nil {
		t.Fatal(err)
	}
	w.srv.Tables = &datatables.Service{Pool: w.env.DB.App, Vault: w.env.Vault, Egress: w.env.Egress, Logger: w.srv.Logger,
		Platform: datatables.Platform{URL: pg.URL, Token: tablesPlatformToken, Org: pg.OrgID}, ConnectorURL: pg.URL, PollInterval: time.Millisecond}
	withStock(w.world)
}

// After the model asks a question, Taskiem's own reading looks at the next
// message first (chat_understand.go, wholeCommand): a whole command it
// recognises runs as a new message, the question let go, and the model is
// not asked; anything else (a word, a value, a command missing what it
// needs) is the answer, sent to the model with the message it asked about.
func TestChatPendingQuestionLetsCommandsThrough(t *testing.T) {
	w := newBillsWorld(t, "Ada Foods")
	stockTables(t, w)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test"}
	const asked = "I need the thing for the survey people"
	// The model asks about the first message; anything else it is given
	// (the answer, run together with it) it cannot help with.
	var said []string
	fake := &ai.Fake{Respond: func(req ai.Request) (*ai.Response, error) {
		p := ai.PromptText(req)
		msg := p[strings.Index(p, "<message>\n")+len("<message>\n") : strings.Index(p, "\n</message>")]
		said = append(said, msg)
		if msg == asked {
			return &ai.Response{Text: `{"kind":"ask","command":"","reply":"What is it for?"}`}, nil
		}
		return &ai.Response{Text: `{"kind":"cannot","command":"","reply":"Nothing for that."}`}, nil
	}}
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN}, Model: fake}
	owner := w.owner
	owner.must(200, "POST", "/v1/stock/setup", nil)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 40, "unit": "bag", "price_kobo": 1500000},
		"Idempotency-Key", "rice")
	ask := func(c *client) {
		t.Helper()
		if r, _ := w.say(t, c, asked); !strings.Contains(r, "What is it for?") {
			t.Fatalf("the model's question: %q", r)
		}
	}

	// Whole commands: each read as itself, the model not asked. Spread
	// over two people of the business, under the chat's pace.
	admin := addMember(t, w.world, owner, "adm", "admin")
	for _, c := range []struct {
		by         *client
		text, want string
	}{
		{owner, "add 10 bags of rice to stock", "Add 10 bags to *Rice* (40 bags → 50 bags)?"},
		{owner, "invoice Ada 50k for rice", "What is Ada's phone number or email?"},
		{owner, "record a sale of 2 bags of rice 30k", "Sold 2 bags Rice for ₦30,000, in cash?"},
		{admin, "sold 2 bags of rice 30k", "Sold 2 bags Rice for ₦30,000, in cash?"},
		{owner, "buy 1k airtime for 08031234567", "Ready to buy ₦1,000"},
		{admin, "spent 12k on diesel", `"what":"diesel","label":"Diesel","channel":"cash"`}, // the expense card (chat_expense.go)
		{owner, "cash in 50,000 loan from Ade", "Record ₦50,000 cash in: loan from Ade, as a loan?"},
		{admin, "cash in 30k for POS settlement", "as other income: POS settlement?"},
		{admin, "balance", "Your Taskiem wallet holds ₦500,000 now."},
		{admin, "my account number", "Your account number with Taskiem:"},
		{owner, "send 5k to 0123456789 access bank for a delivery", "Ready to pay ₦5,000"},
	} {
		ask(c.by)
		n := len(said)
		if r, _ := w.say(t, c.by, c.text); !strings.Contains(r, c.want) {
			t.Errorf("%q after the model's question: %q, want %q", c.text, r, c.want)
		}
		if len(said) != n {
			t.Errorf("%q went to the model: %q", c.text, said[n:])
		}
		w.say(t, c.by, "cancel")
	}

	// On WhatsApp the same: the chat apps read the reply to the model's
	// question as the app's chat does.
	const on = "+2348010000931"
	w.bind(t, admin, on)
	if r := w.waWorld.say(t, on, asked); !strings.Contains(r, "What is it for?") {
		t.Fatalf("the model's question on WhatsApp: %q", r)
	}
	n := len(said)
	if r := w.waWorld.say(t, on, "balance"); !strings.Contains(r, "Your Taskiem wallet holds ₦500,000 now.") || len(said) != n {
		t.Fatalf("balance on WhatsApp: %q, the model given %q", r, said[n:])
	}
	w.waWorld.say(t, on, asked)
	if n = len(said); w.waWorld.say(t, on, "for stock") == "" || len(said) != n+1 || said[n] != asked+"\nfor stock" {
		t.Fatalf("an answer on WhatsApp: the model given %q", said[n:])
	}

	// Answers, and a command missing what it needs ("add rice"): run
	// together with the message asked about, for the model; in another
	// business's chat, under the model's hourly limit.
	other := w.tenant(t, "Bayo Foods", "bayo@pending.test")
	otherAdmin := addMember(t, w.world, other, "bayo-adm", "admin")
	for i, a := range []string{"stock", "yes", "other", "for stock", "22k", "Ada", "for the survey", "tomorrow", "2", "the first one", "gtbank", "add rice", "invoice Ada",
		"recharge airtime for @ada"} {
		by := other
		if i%2 == 1 {
			by = otherAdmin
		}
		ask(by)
		n := len(said)
		r, _ := w.say(t, by, a)
		if len(said) != n+1 || said[n] != asked+"\n"+a {
			t.Fatalf("%q: the model was given %q, not the answer with the question's message", a, said[n:])
		}
		if !strings.Contains(r, "Nothing for that.") {
			t.Fatalf("%q: %q", a, r)
		}
	}
}

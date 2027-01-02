package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// publishTicketTools publishes "assign-ticket" (takes a ref, answers
// "Yours: <ref>") and "open-tickets", a list of n tickets whose rows each
// have a once "Assign to me".
func publishTicketTools(t *testing.T, owner *client, n int) {
	t.Helper()
	var tickets []map[string]any
	for i := 1; i <= n; i++ {
		tickets = append(tickets, map[string]any{"ref": fmt.Sprintf("T-%d", i), "title": fmt.Sprintf("Ticket %d", i)})
	}
	list, _ := json.Marshal(tickets)
	for _, def := range []string{
		`{"schema":"wd/v1","id":"wf_assign","version":1,"name":"Assign a ticket","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","required":["ref"],"properties":{"ref":{"type":"string","title":"Ticket"}}}},
		"outputs":[{"name":"ref","type":"string","title":"Ticket","description":"The ticket","value":"=steps.take.output.ref"}],
		"tool":{"name":"Assign a ticket","command":"assign-ticket","about":"Take a ticket","answer":{"type":"text","text":"='Yours: ' + outputs.ref"}},
		"steps":[{"id":"take","type":"transform","config":{"output":{"ref":"=trigger.body.ref"}}}]}`,
		`{"schema":"wd/v1","id":"wf_open","version":1,"name":"Open tickets","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","properties":{}}},
		"outputs":[{"name":"tickets","type":"list","title":"Tickets","description":"Open ones","value":"=steps.find.output.tickets"}],
		"tool":{"name":"Open tickets","command":"open-tickets","about":"The open tickets",
		        "answer":{"type":"list","from":"tickets","title":"Open tickets","item":{"title":"=item.title","sub":"=item.ref"},
		                  "actions":[{"label":"Assign to me","tool":"assign-ticket","inputs":{"ref":"=item.ref"},"once":true}]}},
		"steps":[{"id":"find","type":"transform","config":{"output":{"tickets":` + string(list) + `}}}]}`,
	} {
		var head struct {
			Name string `json:"name"`
		}
		_ = json.Unmarshal([]byte(def), &head)
		wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": head.Name, "definition": json.RawMessage(def)})["id"].(string)
		owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	}
}

// A list answer in WhatsApp (made tools §7, M2): a list message of its
// first ten rows and "and N more" with the link; a row chosen offers its
// buttons; pressed, the assign tool opens filled in and runs. Another
// person choosing the row is refused.
func TestToolListRowsWhatsApp(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@rows.test")
	publishTicketTools(t, owner, 12)
	ada := w.member(t, owner, "ada@rows.test", "operator")
	bo := w.member(t, owner, "bo@rows.test", "operator")
	const adaOn, boOn = "+2348010000061", "+2348010000062"
	w.bind(t, ada, adaOn)
	w.bind(t, bo, boOn)

	if r := w.say(t, adaOn, "open-tickets"); !strings.Contains(r, "Starting Open tickets") {
		t.Fatalf("echo: %q", r)
	}
	w.env.Drain(t)
	w.tick(t)
	last := w.graph.Last(t, adaOn)
	if last.Type != "interactive" || len(last.List) != 10 || last.List[1].Title != "Ticket 2" || last.List[1].Description != "T-2" ||
		!strings.HasPrefix(last.List[1].ID, "tr:") || last.ListButton != "Choose" {
		t.Fatalf("list message: %+v", last)
	}
	if !strings.Contains(last.Text, "Open tickets") || !strings.Contains(last.Text, "and 2 more: see them all in the app") || !strings.Contains(last.Text, waPublicURL+"/runs/") {
		t.Errorf("list words: %q", last.Text)
	}

	// Another person choosing a row of it: refused.
	if got := w.send(t, boOn, whatsapptest.ListReply(last.List[1].ID, "Ticket 2")); len(got) != 1 || !strings.Contains(got[0].Text, "sent to someone else") {
		t.Fatalf("someone else's row: %+v", got)
	}
	// A row that is not there.
	if got := w.send(t, adaOn, whatsapptest.ListReply("tr:nonsense", "x")); len(got) != 1 || !strings.Contains(got[0].Text, "not available") {
		t.Fatalf("no row: %+v", got)
	}

	// The row chosen: its buttons.
	got := w.send(t, adaOn, whatsapptest.ListReply(last.List[1].ID, "Ticket 2"))
	if len(got) != 1 || !strings.Contains(got[0].Text, "Ticket 2") || len(got[0].Buttons) != 1 ||
		got[0].Buttons[0].Title != "Assign to me" || !strings.HasPrefix(got[0].Buttons[0].ID, "tb:") {
		t.Fatalf("row chosen: %+v", got)
	}
	press := got[0].Buttons[0].ID
	// Chosen again, the same button.
	if again := w.send(t, adaOn, whatsapptest.ListReply(last.List[1].ID, "Ticket 2")); len(again) != 1 || len(again[0].Buttons) != 1 || again[0].Buttons[0].ID != press {
		t.Fatalf("chosen twice: %+v", again)
	}

	// Pressed: the assign tool, filled in; it only reads, so it runs.
	got = w.send(t, adaOn, whatsapptest.ButtonReply(press, "Assign to me"))
	if len(got) != 1 || !strings.Contains(got[0].Text, "Starting Assign a ticket") || !strings.Contains(got[0].Text, "T-2") {
		t.Fatalf("pressed: %+v", got)
	}
	w.env.Drain(t)
	w.tick(t)
	if last := w.graph.Last(t, adaOn); !strings.Contains(last.Text, "Yours: T-2") {
		t.Errorf("assigned: %+v", last)
	}
	// Once: the button, pressed by someone else, says who took it.
	if got := w.send(t, boOn, whatsapptest.ButtonReply(press, "Assign to me")); len(got) != 1 || !strings.Contains(got[0].Text, "Already done") {
		t.Errorf("taken: %+v", got)
	}

	// Outside the 24-hour window: the run-outcome template with Open, no
	// list.
	w.say(t, adaOn, "open-tickets")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE whatsapp_contacts SET last_inbound_at = now() - interval '25 hours' WHERE number = $1`, adaOn); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	w.tick(t)
	if last := w.graph.Last(t, adaOn); last.Template != "taskiem_run_completed" || len(last.List) != 0 || len(last.Buttons) != 0 {
		t.Errorf("outside the window: %+v", last)
	}
}

// A list answer in Telegram: one message, the rows as lines and a button
// for each row's action; pressed, the assign tool opens filled in and
// runs.
func TestToolListRowsTelegram(t *testing.T) {
	w := newTGWorld(t)
	owner := w.tenant(t, "Acme", "owner@tgrows.test")
	publishTicketTools(t, owner, 3)
	ada := w.member(t, owner, "ada@tgrows.test", "operator")
	const on = int64(7201)
	w.link(t, ada, on, "ada")

	if m := w.say(t, on, "open-tickets"); !strings.Contains(m.Text, "Starting Open tickets") {
		t.Fatalf("echo: %+v", m)
	}
	w.env.Drain(t)
	w.tick(t)
	m := w.bot.Last(t, on)
	if !strings.Contains(m.Text, "Ticket 3 · T-3") || len(m.Keyboard) != 3 || m.Keyboard[1][0].Text != "Ticket 2 · Assign to me" {
		t.Fatalf("list: %+v", m)
	}
	got := w.update(t, on, func(id int64) []byte { return telegramtest.Callback(id, on, m.MessageID, "q1", m.Keyboard[1][0].Data) })
	said := ""
	for _, c := range got {
		if c.Method == "sendMessage" {
			said += c.Text
		}
	}
	if !strings.Contains(said, "Starting Assign a ticket") || !strings.Contains(said, "T-2") {
		t.Fatalf("pressed: %+v", got)
	}
	w.env.Drain(t)
	w.tick(t)
	if last := w.bot.Last(t, on); !strings.Contains(last.Text, "Yours: T-2") {
		t.Errorf("assigned: %+v", last)
	}
}

// publishEveryButton publishes a list tool whose answer has buttons of its own and rows
// with a number to call, and a card tool with four buttons.
func publishEveryButton(t *testing.T, owner *client) {
	t.Helper()
	publishTicketTools(t, owner, 1)
	tool := func(name, command, answer string) {
		def := `{"schema":"wd/v1","id":"wf_` + strings.ReplaceAll(command, "-", "") + `","version":1,"name":"` + name + `","trigger":{"type":"manual"},
		"inputs":{"schema":{"type":"object","properties":{}}},
		"outputs":[{"name":"styles","type":"list","title":"Styles","description":"Styles","value":"=steps.find.output.styles"}],
		"tool":{"name":"` + name + `","command":"` + command + `","about":"See them","answer":` + answer + `},
		"steps":[{"id":"find","type":"transform","config":{"output":{"styles":[{"ref":"T-1","title":"Agbada"},{"ref":"T-2","title":"Kaftan"}]}}}]}`
		wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": name, "definition": json.RawMessage(def)})["id"].(string)
		owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	}
	open := `"tool":"assign-ticket","inputs":{"ref":"T-9"}}`
	tool("Styles", "styles", `{"type":"list","from":"styles","title":"Our styles","item":{"title":"=item.title"},
		"actions":[{"label":"Take it","tool":"assign-ticket","inputs":{"ref":"=item.ref"}},{"label":"Ask","call":"08031234567"}],
		"buttons":[{"label":"Take all",`+open+`,{"label":"Call us","call":"08039998877"}]}`)
	tool("My day", "my-day", `{"type":"card","title":"My day","lines":[{"label":"Late","value":"2"}],
		"buttons":[{"label":"One",`+open+`,{"label":"Two",`+open+`,{"label":"Three",`+open+`,{"label":"Four",`+open+`]}`)
}

// On WhatsApp an answer's own buttons come after its list, a fourth button
// in a message of its own, and a row chosen says its number beside its
// button.
func TestToolAnswerEveryButtonWhatsApp(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@every.test")
	publishEveryButton(t, owner)
	ada := w.member(t, owner, "ada@every.test", "operator")
	const on = "+2348010000071"
	w.bind(t, ada, on)
	ask := func(say string) []whatsapptest.Sent {
		t.Helper()
		w.say(t, on, say)
		before := len(w.graph.Sent(on))
		w.env.Drain(t)
		w.tick(t)
		return w.graph.Sent(on)[before:]
	}
	got := ask("styles")
	if len(got) != 2 || len(got[0].List) != 2 || !strings.Contains(got[0].Text, "Call us: +2348039998877") || len(got[1].Buttons) != 1 || got[1].Buttons[0].Title != "Take all" {
		t.Fatalf("a list and its buttons: %+v", got)
	}
	row := w.send(t, on, whatsapptest.ListReply(got[0].List[1].ID, "Kaftan"))
	if len(row) != 1 || len(row[0].Buttons) != 1 || !strings.Contains(row[0].Text, "Ask: +2348031234567") {
		t.Errorf("a row: %+v", row)
	}
	got = ask("my-day")
	if len(got) != 2 || len(got[0].Buttons) != 3 || len(got[1].Buttons) != 1 || got[1].Buttons[0].Title != "Four" || got[1].Text == "" {
		t.Errorf("four buttons: %+v", got)
	}
}

// On Telegram one message has them all.
func TestToolAnswerEveryButtonTelegram(t *testing.T) {
	w := newTGWorld(t)
	owner := w.tenant(t, "Acme", "owner@tgevery.test")
	publishEveryButton(t, owner)
	ada := w.member(t, owner, "ada@tgevery.test", "operator")
	const on = int64(7301)
	w.link(t, ada, on, "ada")
	for say, want := range map[string][]string{"styles": {"Take all", "Agbada · Take it", "Kaftan · Take it"}, "my-day": {"One", "Two", "Three", "Four"}} {
		w.say(t, on, say)
		w.env.Drain(t)
		w.tick(t)
		m := w.bot.Last(t, on)
		var names []string
		for _, r := range m.Keyboard {
			for _, b := range r {
				names = append(names, b.Text)
			}
		}
		if strings.Join(names, "|") != strings.Join(want, "|") {
			t.Errorf("%s: %q, want %q", say, names, want)
		}
		if say == "styles" && !strings.Contains(m.Text, "Agbada · Ask: +2348031234567") {
			t.Errorf("a row's number: %q", m.Text)
		}
	}
}

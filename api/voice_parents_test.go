package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// Parents on WhatsApp to a school's own number (docs/spec/voice.md §36):
// known by their phone as a guardian; what they owe, when, and whether a
// result is out answered at once from their own children only; another
// child's name never answered; a promise to pay a card the bursar records
// as a plan; a phone the school does not know comes to staff.
func TestParentsByVoice(t *testing.T) {
	ctx := context.Background()
	w := newWATablesWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.Messages = w.srv.Invoices.Messages
	rec := &schools.Schools{Pool: w.env.DB.App, Vault: w.env.Vault, Invoices: w.srv.Invoices}
	schools.WireReceipts(w.srv.Invoices, rec)
	w.srv.OrderReadInline = true
	w.graph.AddNumber(pnA, tokA, "+234 800 000 0001")
	owner := w.tenant(t, "Greenfield", "proprietor@greenfield.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	owner.must(200, "PUT", "/v1/whatsapp/number", map[string]any{"phone_number_id": pnA, "waba_id": "300000000000001", "access_token": tokA, "own_app": false})
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	viewer := w.member(t, owner, "viewer@greenfield.test", "viewer")

	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	term := owner.must(201, "POST", "/v1/schools/sessions/"+sess["id"].(string)+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2099-12-11", "fees_due_on": "2099-09-07"})
	tid := term["id"].(string)
	csv := "Name,Admission number,Class,Guardian name,Phone\nEbube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567\nChidi Eze,GCA/002,JSS 1 A,Ngozi Eze,08031234567\n" +
		"Tunde Bello,GCA/003,JSS 1 A,Kemi Bello,08035550000\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+tid+"/start", nil)
	owner.must(200, "PUT", "/v1/schools/terms/"+tid+"/fees/"+j1["id"].(string), map[string]any{"items": []any{
		map[string]any{"name": "Tuition", "amount_kobo": 10_000_000, "kind": "required"}}})
	p := owner.must(200, "POST", "/v1/schools/terms/"+tid+"/invoice", map[string]any{})["plan"].(map[string]any)
	owner.must(200, "POST", "/v1/schools/terms/"+tid+"/invoice", map[string]any{"confirm": p["hash"], "send": true})
	ebube := owner.must(200, "GET", "/v1/schools/students/GCA%2F001", nil)["student"].(map[string]any)["id"].(string)

	heard := map[int]string{}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		d, _ := voice.Duration(a.Data, a.MimeType)
		return voice.Transcript{Text: heard[int(d.Round(time.Second)/time.Second)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}, Retention: time.Hour}
	owner.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{}, "voice_notes": true})
	say := func(from string, seconds int, words string) []whatsapptest.Sent {
		t.Helper()
		heard[seconds] = words
		id := "pv-" + uuid.NewString()
		w.graph.AddMedia(id, "audio/ogg; codecs=opus", voice.TestOgg(seconds, 100), 0)
		return w.sendTo(t, "/channels/whatsapp", pnA, waSecret, from, whatsapptest.Audio(id, "audio/ogg; codecs=opus", true))
	}
	const ngozi = "+2348031234567"

	// What the parent owes for Ebube: his term, the figure, the date.
	got := say(ngozi, 3, "How much I still owe for Ebube?")
	if len(got) != 1 || !strings.Contains(got[0].Text, "₦100,000") || !strings.Contains(got[0].Text, "Ebube") || strings.Contains(got[0].Text, "Chidi") || strings.Contains(got[0].Text, "Tunde") {
		t.Fatalf("owe: %+v", got)
	}
	// Results: not out yet.
	if got := say(ngozi, 4, "Has Ebube result come out?"); len(got) != 1 || !strings.Contains(got[0].Text, "Ebube") || strings.Contains(got[0].Text, "Tunde") {
		t.Fatalf("result: %+v", got)
	}
	// Another family's child, by name: never answered about.
	got = say(ngozi, 5, "How much does Tunde owe?")
	if len(got) != 1 || strings.Contains(got[0].Text, "₦") || !strings.Contains(got[0].Text, "I can answer about Ebube and Chidi. For anything else, ask the school.") {
		t.Fatalf("another child: %+v", got)
	}
	chat := owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)

	// A promise to pay: nothing said, nothing recorded; a card.
	if got := say(ngozi, 6, "I go pay half for Ebube on Friday, the rest next week"); len(got) != 0 {
		t.Fatalf("a promise answered: %+v", got)
	}
	var m map[string]any
	for _, x := range owner.must(200, "GET", "/v1/customer-chats/"+chat+"/messages", nil)["messages"].([]any) {
		if x := x.(map[string]any); x["mine"] != true {
			m = x
		}
	}
	sp, ok := m["suggested_plan"].(map[string]any)
	if !ok || sp["student_id"] != ebube || len(sp["parts"].([]any)) != 2 || sp["parts"].([]any)[0].(map[string]any)["amount_kobo"] != float64(5_000_000) {
		t.Fatalf("the promise: %s", toJSON(m))
	}
	var plans int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM school_plan_requests`).Scan(&plans); err != nil || plans != 0 {
		t.Fatalf("recorded on its own: %d %v", plans, err)
	}
	msg := m["id"].(string)
	viewer.must(403, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/record_plan", nil)
	rp := owner.must(200, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/record_plan", nil)
	if pl := rp["plan"].(map[string]any); pl["status"] != "approved" || pl["student_id"] != ebube {
		t.Fatalf("recorded: %s", toJSON(rp))
	}
	owner.must(409, "POST", "/v1/customer-chats/"+chat+"/messages/"+msg+"/record_plan", nil)
	for _, x := range owner.must(200, "GET", "/v1/customer-chats/"+chat+"/messages", nil)["messages"].([]any) {
		if x := x.(map[string]any); x["id"] == msg && x["suggested_plan"].(map[string]any)["made"] == nil {
			t.Fatalf("made: %s", toJSON(x))
		}
	}

	// Answering off: a question comes to staff, unanswered; a promise is
	// still read for the bursar.
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"customers": map[string]any{"answer_at_once": false}})
	if got := say(ngozi, 8, "How much I still owe for Ebube?"); len(got) != 0 {
		t.Fatalf("answered with answering off: %+v", got)
	}
	if got := say(ngozi, 9, "I go pay half for Chidi on Friday, the rest next week"); len(got) != 0 {
		t.Fatalf("a promise answered: %+v", got)
	}
	msgs := owner.must(200, "GET", "/v1/customer-chats/"+chat+"/messages", nil)["messages"].([]any)
	if sp, _ := msgs[len(msgs)-1].(map[string]any)["suggested_plan"].(map[string]any); sp == nil || sp["student_name"] != "Chidi Eze" {
		t.Fatalf("the promise with answering off: %s", toJSON(msgs[len(msgs)-1]))
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"customers": map[string]any{"answer_at_once": true}})

	// A phone the school does not know: to staff, nothing said.
	if got := say("+2348030000001", 7, "How much I still owe for Ebube?"); len(got) != 0 {
		t.Fatalf("a stranger: %+v", got)
	}
}

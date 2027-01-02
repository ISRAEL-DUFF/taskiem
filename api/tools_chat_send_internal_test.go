package api

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// An answer's messages: one on Telegram, and on WhatsApp as many as hold
// every button, with nothing of its words cut.
func TestAnswerMessages(t *testing.T) {
	bs := func(n int) (out []whatsapp.Button) {
		for i := range n {
			out = append(out, whatsapp.Button{ID: fmt.Sprintf("tb:%d", i), Title: fmt.Sprint(i)})
		}
		return out
	}
	list := &whatsapp.List{Button: "Choose", Sections: []whatsapp.ListSection{{Rows: []whatsapp.ListRow{{ID: "tr:1", Title: "A"}}}}}
	long := strings.Repeat("₦", whatsapp.MaxButtonText) + "\n\nCall us: +2348031234567"
	tpl := whatsapp.TplAlert
	for name, x := range map[string]struct {
		channel string
		m       whatsapp.Message
		want    string
	}{
		"words":                          {"whatsapp", whatsapp.Message{Text: long}, "long"},
		"three buttons":                  {"whatsapp", whatsapp.Message{Text: "Hi", Buttons: bs(3)}, "Hi 0 1 2"},
		"four":                           {"whatsapp", whatsapp.Message{Text: "Hi", Buttons: bs(4)}, "Hi 0 1 2 | More 3"},
		"four on Telegram":               {"telegram", whatsapp.Message{Text: "Hi", Buttons: bs(4)}, "Hi 0 1 2 3"},
		"long with buttons":              {"whatsapp", whatsapp.Message{Text: long, Buttons: bs(4)}, "long | Choose 0 1 2 | More 3"},
		"long on Telegram":               {"telegram", whatsapp.Message{Text: long, Buttons: bs(1)}, "long 0"},
		"a list":                         {"whatsapp", whatsapp.Message{Text: "Hi", List: list}, "Hi list"},
		"a list with buttons of its own": {"whatsapp", whatsapp.Message{Text: "Hi", List: list, Buttons: bs(1)}, "Hi list | More 0"},
		"a long list with buttons":       {"whatsapp", whatsapp.Message{Text: long, List: list, Buttons: bs(1)}, "long | Choose list | More 0"},
	} {
		x.m.Tenant, x.m.Template = uuid.New(), &tpl
		var said []string
		for i, got := range answerMessages(lang.EN, x.channel, x.m) {
			s := strings.Replace(got.Text, long, "long", 1)
			if got.List != nil {
				s += " list"
			}
			for _, b := range got.Buttons {
				s += " " + b.Title
			}
			// Only the first can go outside the 24 hours, as its template.
			if got.Tenant != x.m.Tenant || (got.Template != nil) != (i == 0) {
				t.Errorf("%s: message %d: %+v", name, i, got)
			}
			said = append(said, s)
		}
		if got := strings.Join(said, " | "); got != x.want {
			t.Errorf("%s: %s, want %s", name, got, x.want)
		}
	}
}

// A row's number and page are said when it is chosen, or by its name where
// the whole list is one message.
func TestRowReach(t *testing.T) {
	a := madeAnswer{Type: "list", Rows: []answerRow{{Title: "Agbada", Actions: []answerBtn{{Label: "Call", Call: "+2348031234567"}, {Label: "Order", Token: "t"}}}, {Title: "Kaftan", Actions: []answerBtn{{Label: "See it", Link: "https://ada.example/k"}}}}}
	if got := withReach("*Styles*", "", rowReach(a)); got != "*Styles*\n\nAgbada · Call: +2348031234567\nKaftan · See it: https://ada.example/k" {
		t.Errorf("rows: %q", got)
	}
	a.Rows = a.Rows[1:]
	if !rowsPressable(a) {
		t.Error("a row with a page is not to be chosen")
	}
}

// The business's own people are shown their own words: a step that says
// BVN, an account to pay. A customer never is.
func TestStaffScreensKeepTheirWords(t *testing.T) {
	a := madeAnswer{Type: "steps", Title: "Opening an account", Steps: []wd.DrawnStep{{Title: "Enter your BVN", State: "now"}, {Title: "Pay to account number 0123456789", State: "next"}}}
	if _, why := appScreen(a, false, false); why == "" {
		t.Error("a customer is asked for a BVN")
	}
	out, why := appScreen(a, false, true)
	if why != "" || out == nil || out.Steps[0].Title != "Enter your BVN" || out.Steps[1].Title != "Pay to account number 0123456789" {
		t.Errorf("staff: %q %+v", why, out)
	}
	// Still held to the shape.
	for range 12 {
		a.Steps = append(a.Steps, wd.DrawnStep{Title: "More", State: "next"})
	}
	if _, why := appScreen(a, false, true); why == "" {
		t.Error("fourteen steps")
	}
	p := madeAnswer{Type: "people", Title: "Week 4", People: []wd.DrawnPerson{{Name: "Ada", State: "done", Word: "Paid"}}}
	if out, _ := appScreen(p, false, true); out == nil || out.People[0].Word != "Paid" {
		t.Errorf("their own word: %+v", out)
	}
	if out, _ := appScreen(p, false, false); out == nil || out.People[0].Word != "" {
		t.Errorf("an app's person: %+v", out)
	}
}

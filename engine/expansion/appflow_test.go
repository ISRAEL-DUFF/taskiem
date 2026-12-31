package expansion_test

import (
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/wd"
)

func flow(t *testing.T, steps string) *wd.Definition {
	t.Helper()
	d, err := wd.Load([]byte(`{"schema":"wd/v1","id":"wf_f","version":1,"name":"F","trigger":{"type":"manual"},"steps":[` + steps + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func ask(id, action, more string) string {
	in := map[string]string{"ask_pin": `{"for":"X"}`, "ask_to_pay": `{"amount_kobo":100000,"for":"X","ref":"` + id + `","wait":"2h"}`, "call": `{"ask":"x"}`}[action]
	return `{"id":"` + id + `","type":"connector","connector":"app@1","action":"` + action + `","input":` + in + more + `}`
}

// One thing is asked of the person at a time, and a payment last.
func TestAppAskClashes(t *testing.T) {
	for name, c := range map[string]struct {
		steps string
		at    []string
	}{
		"in turn":            {ask("pin", "ask_pin", "") + "," + ask("pay", "ask_to_pay", `,"needs":["pin"]`), nil},
		"in turn, far apart": {ask("pin", "ask_pin", "") + "," + ask("c", "call", `,"needs":["pin"]`) + "," + ask("pay", "ask_to_pay", `,"needs":["c"]`), nil},
		"at once":            {ask("a", "ask_pin", "") + "," + ask("b", "ask_pin", ""), []string{"b"}},
		"one or the other":   {ask("a", "ask_pin", `,"when":"=trigger.body.x"`) + "," + ask("b", "ask_pin", `,"when":"=!trigger.body.x"`), nil},
		"after a payment":    {ask("pay", "ask_to_pay", "") + "," + ask("pin", "ask_pin", `,"needs":["pay"]`), []string{"pin"}},
		"written later":      {ask("pin", "ask_pin", `,"needs":["pay"]`) + "," + ask("pay", "ask_to_pay", ""), []string{"pin"}},
		"two payments":       {ask("a", "ask_to_pay", "") + "," + ask("b", "ask_to_pay", `,"needs":["a"]`), []string{"b"}},
	} {
		var at []string
		for _, x := range expansion.AppAskClashes(flow(t, c.steps)) {
			at = append(at, x.Step)
		}
		if strings.Join(at, " ") != strings.Join(c.at, " ") {
			t.Errorf("%s: %v, want %v", name, at, c.at)
		}
	}
	if d := expansion.AppAskLongest(flow(t, ask("pay", "ask_to_pay", ""))); d != 2*time.Hour+expansion.PayGrace {
		t.Errorf("waits %s", d)
	}
}

// The company's system is asked for hours once the person has paid, unless
// the step says how long itself; before that as any step.
func TestAppCallAfterPayment(t *testing.T) {
	d, _, err := expand(t, `{"schema":"wd/v1","id":"wf_f","version":1,"name":"F","trigger":{"type":"manual"},"steps":[`+
		ask("before", "call", "")+","+ask("pay", "ask_to_pay", `,"needs":["before"]`)+","+ask("after", "call", `,"needs":["pay"]`)+","+ask("own", "call", `,"needs":["pay"],"retry":{"max":2}`)+`]}`)
	if err != nil {
		t.Fatal(err)
	}
	if s := d.Step("before"); s.Retry != nil {
		t.Errorf("before: %+v", s.Retry)
	}
	if s := d.Step("after"); s.Retry == nil || s.Retry.Max != 15 {
		t.Errorf("after: %+v", s.Retry)
	}
	if s := d.Step("own"); s.Retry == nil || s.Retry.Max != 2 {
		t.Errorf("its own: %+v", s.Retry)
	}
}

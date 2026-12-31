package expansion_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/expansion"
)

const appDoc = `{"schema":"wd/v1","id":"wf_app","version":1,"name":"Take","trigger":{"type":"manual"},"steps":[
 {"id":"pin","type":"connector","connector":"app@1","action":"ask_pin","input":{"for":"Withdraw"}},
 {"id":"took","type":"connector","connector":"app@1","action":"call","needs":["pin"],"when":"=steps.pin.output.given","input":{"ask":"take","pin":"=steps.pin.output.pin"}},
 {"id":"pay","type":"connector","connector":"app@1","action":"ask_to_pay","needs":["took"],"input":{"amount_kobo":100000,"for":"Braids","ref":"BK-1","wait":"2h"}}]}`

// A step that asks the person becomes the asking, the wait and what came of
// it, under its own id; asking the company's system stays one step.
func TestExpandAppAsks(t *testing.T) {
	d, _, err := expand(t, appDoc)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range d.Steps {
		ids = append(ids, s.ID)
	}
	if got := strings.Join(ids, " "); got != "pin__ask pin__wait pin took pay__ask pay__wait pay" {
		t.Fatalf("steps: %s", got)
	}
	if s := d.Step("pay"); s.Action != "payment" || s.Name != "Ask them to pay" {
		t.Errorf("what came of a payment is looked up: %+v", s)
	}
	if s := d.Step("pay__deadline"); s == nil || s.Origin != nil {
		t.Errorf("the deadline: %+v", s)
	}
	// Expanded once, it is not expanded again.
	if !d.Expanded || expansion.Has(d) {
		t.Error("an expansion still asks to be expanded")
	}
}

func TestAppAskRefused(t *testing.T) {
	for wait, ok := range map[string]bool{"1m": true, "24h": true, "25h": false, "10s": false, "=trigger.body.wait": false} {
		_, _, err := expand(t, strings.Replace(appDoc, `"wait":"2h"`, `"wait":"`+wait+`"`, 1))
		var ref *expansion.Refusal
		if ok != (err == nil) || err != nil && !errors.As(err, &ref) {
			t.Errorf("wait %s: %v", wait, err)
		}
	}
}

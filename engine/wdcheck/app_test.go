package wdcheck_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/wdcheck"
)

// A balance kept in a table by a workflow that sends money is said, though
// it stops nothing; either alone is not.
func TestNotesKeptBalance(t *testing.T) {
	const doc = `{"schema":"wd/v1","id":"wf_b","version":1,"name":"B","trigger":{"type":"manual"},"steps":[
	 {"id":"keep","type":"connector","connector":"xenibase@1","action":"update_rows","input":{"table":"savers","set":{"balance_kobo":5}}},
	 {"id":"send","type":"connector","connector":"paystack@1","action":"transfer","needs":["keep"],"input":{"amount_kobo":100,"recipient":"RCP_1"}}]}`
	reg := registry(t)
	if n := wdcheck.Notes([]byte(doc), reg, nil); len(n) != 1 || n[0].Path != "/steps/keep" {
		t.Fatalf("not said: %v", n)
	}
	for _, d := range []string{strings.Replace(doc, "balance_kobo", "last_seen", 1), strings.Replace(doc, `"action":"transfer"`, `"action":"verify_transaction"`, 1)} {
		if n := wdcheck.Notes([]byte(d), reg, nil); len(n) != 0 {
			t.Errorf("said for nothing: %v", n)
		}
	}
}

// Two asks one after the other need the time of both.
func TestAppWaitsAddUp(t *testing.T) {
	reg := registry(t)
	check := func(timeout, needs string) string {
		t.Helper()
		doc := fmt.Sprintf(`{"schema":"wd/v1","id":"wf_w","version":1,"name":"W","trigger":{"type":"manual"},"settings":{"timeout":%q},
			"tool":{"name":"W","command":"take-out","about":"x","for":"customers"},"steps":[
			{"id":"pin","type":"connector","connector":"app@1","action":"ask_pin","input":{"for":"X"}},
			{"id":"pay","type":"connector","connector":"app@1","action":"ask_to_pay","input":{"amount_kobo":100000,"for":"X","ref":"a"},"needs":[%s]}]}`, timeout, needs)
		var out []string
		for _, p := range wdcheck.Check([]byte(doc), reg) {
			if p.Path == "/settings/timeout" {
				out = append(out, p.Message)
			}
		}
		return strings.Join(out, "; ")
	}
	if got := check("45m", `"pin"`); got == "" {
		t.Error("45 minutes for a PIN and then a payment, of half an hour each")
	}
	if got := check("70m", `"pin"`); got != "" {
		t.Errorf("long enough: %s", got)
	}
}

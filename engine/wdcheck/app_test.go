package wdcheck_test

import (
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

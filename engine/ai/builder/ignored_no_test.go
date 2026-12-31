package builder_test

import (
	"slices"
	"testing"

	"github.com/israel-duff/taskiem/engine/ai/builder"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A step that writes after an approval is named when a no does not hold it
// back, and only then.
func TestIgnoredNos(t *testing.T) {
	const ok = `{"id":"ok","type":"approval","config":{"role":"finance"}}`
	const stop = `{"id":"ok","type":"approval","config":{"role":"finance","on_reject":"stop"}}`
	pay := func(id, more string) string {
		return `{"id":"` + id + `","type":"connector","connector":"paystack@1","action":"transfer","input":{"amount":5000,"recipient":"RCP"}` + more + `}`
	}
	sms := func(id, text, more string) string {
		return `{"id":"` + id + `","type":"connector","connector":"termii@1","action":"send_sms","input":{"to":"0803","text":"` + text + `"}` + more + `}`
	}
	const needs, when = `,"needs":["ok"]`, `,"when":"=steps.ok.output.decision == 'approved'"`
	for name, c := range map[string]struct {
		steps string
		want  []string
	}{
		"ignored":              {ok + "," + pay("pay", needs) + "," + sms("tell", "Paid", `,"needs":["pay"]`), []string{"pay", "tell"}},
		"stop":                 {stop + "," + pay("pay", needs) + "," + sms("tell", "Paid", `,"needs":["pay"]`), nil},
		"checked":              {ok + "," + pay("pay", needs+when) + "," + sms("tell", "Paid", `,"needs":["pay"]`), nil},
		"the message says it":  {ok + "," + sms("tell", "x", needs+`,"effect":{"idempotency_seed":"=steps.ok.output.decision"}`), nil},
		"a payment must check": {ok + "," + pay("pay", needs+`,"effect":{"idempotency_seed":"=steps.ok.output.decision"}`), []string{"pay"}},
		"read by a transform":  {ok + `,{"id":"t","type":"transform","needs":["ok"],"config":{"output":"=steps.ok.output.decision == 'approved'"}},` + pay("pay", `,"needs":["t"],"when":"=steps.t.output"`), nil},
		"branch on the answer": {ok + `,{"id":"b","type":"branch","needs":["ok"],"config":{"paths":[{"name":"yes","when":"=steps.ok.output.decision == 'approved'","steps":[` + pay("pay", "") + `]}],"default":{"steps":[` + sms("sorry", "Sorry", "") + `]}}}`, nil},
		"branch on the amount": {ok + `,{"id":"b","type":"branch","needs":["ok"],"config":{"paths":[{"name":"big","when":"=1 > 2","steps":[` + pay("pay", "") + `]}]}}`, []string{"pay"}},
		"asked in a branch":    {`{"id":"b","type":"branch","config":{"paths":[{"name":"big","when":"=1 > 2","steps":[` + ok + `]}]}},` + pay("pay", `,"needs":["b"]`), []string{"pay"}},
		"stops in a branch":    {`{"id":"b","type":"branch","config":{"paths":[{"name":"big","when":"=1 > 2","steps":[` + stop + `]}]}},` + pay("pay", `,"needs":["b"]`), nil},
		"foreach after it":     {ok + `,{"id":"each","type":"foreach","needs":["ok"],"config":{"items":"=[1]","steps":[` + pay("pay", "") + `]}}`, []string{"pay"}},
		"no approval":          {pay("pay", ""), nil},
		"a read":               {ok + `,{"id":"bal","type":"connector","connector":"paystack@1","action":"check_balance","input":{},"needs":["ok"]}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			def, err := wd.Load([]byte(`{"schema":"wd/v1","id":"wf_n","version":1,"name":"n","trigger":{"type":"manual"},"steps":[` + c.steps + `]}`))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, x := range builder.IgnoredNos(def, registry(t)) {
				if x.Approval.ID != "ok" {
					t.Errorf("approval %s", x.Approval.ID)
				}
				got = append(got, x.Step.ID)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

package wdcheck_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/templates"
)

// withOutside is Taskiem's connectors and two it did not make, a
// business's own and a publisher's, each saying its "look" action reads.
type withOutside struct{ connector.Lookup }

func (l withOutside) Get(ref string) (*connector.Connector, bool) {
	switch ref {
	case "x_crm@1", "p_acme_crm@1":
		return &connector.Connector{Manifest: &connector.Manifest{ID: ref[:len(ref)-2], Version: "1.0.0", Category: "crm",
			Actions: map[string]connector.ActionSpec{"look": {Title: "Look", Class: effects.Read}}}}, true
	}
	return l.Lookup.Get(ref)
}

// A workflow a customers' tool runs is started on a stranger's word, so
// it is read with nothing taken on the step's own say-so. A connector
// Taskiem did not make says for itself what each action does; a
// container step says its own class. For a customers' tool each counts
// as a write. The business's own tools read them as
// they say.
func TestStepsCareForCustomersTakesNoStepsOwnWordThatItReads(t *testing.T) {
	reg := withOutside{registry(t)}
	find := expansion.Library(templates.Default())
	for name, c := range map[string]struct {
		steps    string
		members  string
		customer string
	}{
		"Taskiem's own read":                {readStep, wdcheck.CareAnswers, wdcheck.CareAnswers},
		"an http HEAD":                      {`[{"id":"look","type":"http","config":{"method":"HEAD","url":"https://api.example.com/x"}}]`, wdcheck.CareAnswers, wdcheck.CareAnswers},
		"a business's own connector's read": {`[{"id":"look","type":"connector","connector":"x_crm@1","action":"look","input":{}}]`, wdcheck.CareAnswers, wdcheck.CareYes},
		"a publisher's connector's read":    {`[{"id":"look","type":"connector","connector":"p_acme_crm@1","action":"look","input":{}}]`, wdcheck.CareAnswers, wdcheck.CareYes},
		"a container that says it reads":    {`[{"id":"look","type":"container","config":{"image":"registry.example.com/look@sha256:` + sha + `","command":["/bin/look"],"class":"read"}}]`, wdcheck.CareAnswers, wdcheck.CareYes},
		"inside a branch":                   {`[{"id":"b","type":"branch","config":{"paths":[{"name":"yes","when":"=true","steps":[{"id":"look","type":"connector","connector":"x_crm@1","action":"look","input":{}}]}]}}]`, wdcheck.CareAnswers, wdcheck.CareYes},
		"a write stays a write":             {tellStep, wdcheck.CareYes, wdcheck.CareYes},
		"paying stays paying":               {payStep, wdcheck.CareStepUp, wdcheck.CareStepUp},
	} {
		d := doc(`{"type":"subflow"}`, c.steps)
		if got, err := wdcheck.StepsCare(d, reg, find, nil); err != nil || got != c.members {
			t.Errorf("%s, for the business's own tools: %q %v, want %q", name, got, err, c.members)
		}
		if got, err := wdcheck.StepsCareForCustomers(d, reg, find, nil); err != nil || got != c.customer {
			t.Errorf("%s, for a customers' tool: %q %v, want %q", name, got, err, c.customer)
		}
	}
}

const sha = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

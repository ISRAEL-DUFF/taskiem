package wdcheck_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/templates"
)

// ownRail is a business's own connector that says it is a rail, and that
// its "look" action is how banks are listed.
const ownRail = `manifest: connector/v1
id: x_mybank
version: 1.0.0
name: My bank
description: Our own rail.
category: payments
kind: rail
regions: [NG]
auth: { type: none, fields: [] }
base_url: https://bank.example
egress_hosts: [bank.example]
actions:
  look:
    title: Look
    class: read
    input: { type: object, properties: {} }
    output: { type: object, properties: { banks: { type: array, items: { type: object } } } }
capabilities:
  list_banks:
    action: look
    input: {}
    output: { banks: "=output.banks" }
`

// withOwn is a business's connectors: Taskiem's, and one of its own.
type withOwn struct {
	connector.Lookup
	own *connector.Connector
}

func (l withOwn) Get(ref string) (*connector.Connector, bool) {
	if ref == l.own.Ref() {
		return l.own, true
	}
	return l.Lookup.Get(ref)
}

func (l withOwn) List() []*connector.Connector { return append(l.Lookup.List(), l.own) }

// A capability step runs whichever of the business's connections
// provides the capability. Where one of its own connectors could, the
// step is that connector's code under another name: for a customers'
// tool it counts as a write, as naming the action does. With Taskiem's
// connectors alone it reads.
func TestCapabilityStepAnOwnConnectorCouldProvideIsAWriteForCustomers(t *testing.T) {
	m, probs := connector.Parse([]byte(ownRail))
	if len(probs) > 0 {
		t.Fatalf("the manifest: %v", probs)
	}
	builtIn := registry(t)
	own := withOwn{builtIn, &connector.Connector{Manifest: m}}
	find := expansion.Library(templates.Default())
	byCapability := doc(`{"type":"subflow"}`, `[{"id":"look","type":"capability","uses":"list_banks","connection":"mybank","input":{}}]`)
	byName := doc(`{"type":"subflow"}`, `[{"id":"look","type":"connector","connector":"x_mybank@1","action":"look","input":{}}]`)

	for name, c := range map[string]struct {
		doc  []byte
		reg  connector.Lookup
		want string
	}{
		"the own connector's action, named":           {byName, own, wdcheck.CareYes},
		"the capability, which the own connector has": {byCapability, own, wdcheck.CareYes},
		"the capability, with Taskiem's connectors":   {byCapability, builtIn, wdcheck.CareAnswers},
	} {
		got, err := wdcheck.StepsCareForCustomers(c.doc, c.reg, find, nil)
		if err != nil || got != c.want {
			t.Errorf("%s: %q, want %q (%v)", name, got, c.want, err)
		}
	}
	// A member's tool is not held to this: the step is read as before.
	if got, err := wdcheck.StepsCare(byCapability, own, find, nil); err != nil || got != wdcheck.CareAnswers {
		t.Errorf("for members: %q (%v)", got, err)
	}
}

package wdcheck

import (
	"encoding/json"
	"regexp"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/wd"
)

// The steps of the business's app in a workflow (app@1,
// docs/spec/business-apps.md §9.5).
const appConnector = "app@1"

// callReads reports whether an Ask your system step says, in so many
// words, that it changes nothing.
func callReads(st *wd.Step) bool {
	var in struct {
		Reads any `json:"reads"`
	}
	return json.Unmarshal(st.RawInput, &in) == nil && in.Reads == true
}

// AppSteps are what a workflow needs of the app whose command it answers:
// the company's system, its PIN, and payments.
type AppSteps struct{ Calls, Pin, Pays bool }

func appSteps(def *wd.Definition) AppSteps {
	var out AppSteps
	def.Walk(func(st *wd.Step) {
		if st.Connector != appConnector {
			return
		}
		out.Calls = out.Calls || st.Action == "call"
		out.Pin = out.Pin || st.Action == "ask_pin"
		out.Pays = out.Pays || st.Action == "ask_to_pay"
	})
	return out
}

// HasAppSteps reports whether a workflow has steps of the business's app,
// which work only when a command of the app starts it.
func HasAppSteps(def *wd.Definition) bool {
	found := false
	def.Walk(func(st *wd.Step) { found = found || st.Connector == appConnector })
	return found
}

// appFlowProblems are why the app's steps cannot be together as they are,
// in the workflow as it runs.
func appFlowProblems(def *wd.Definition) []Problem {
	var out []Problem
	for _, c := range expansion.AppAskClashes(def) {
		out = append(out, pr("/steps/"+c.Step, c.Message))
	}
	if most := expansion.AppAskLongest(def); most > 0 && def.Settings.Timeout != "" {
		if d, err := wd.ParseDuration(def.Settings.Timeout); err == nil && d < most {
			out = append(out, pr("/settings/timeout", "the workflow is stopped before the person has had the time to answer or pay; give it longer than its steps wait"))
		}
	}
	return out
}

// appStepProblems are why a step of the business's app cannot be where it
// is.
func appStepProblems(def *wd.Definition, st *wd.Step) []string {
	if st.Connector != appConnector || st.Action == "payment" {
		return nil
	}
	var out []string
	if def.Tool == nil || def.Tool.Audience() != wd.ToolForCustomers {
		out = append(out, "this step asks the person whose command started the workflow, so it works only in a tool for customers that your app uses")
	}
	if st.Effect != nil {
		out = append(out, "what is asked in your app is one run's own, so this step has no idempotency seed")
	}
	if msg := expansion.AppAskProblem(st); msg != "" {
		out = append(out, msg)
	}
	return out
}

var keptBalance = regexp.MustCompile(`(?i)(balance|savings|owed_to|wallet_kobo)`)

// tableWrites are the data tables' actions that change a row.
var tableWrites = map[string]bool{"insert_rows": true, "upsert_rows": true, "update_rows": true, "call_function": true}

// Notes are what whoever makes a workflow should know, though nothing
// stops it: a balance kept in a table by a workflow that sends money
// (docs/spec/business-apps.md §9.5).
func Notes(doc []byte, reg connector.Lookup, find expansion.Templates) []Problem {
	def, err := expandedDef(doc, find)
	if err != nil {
		return nil
	}
	kept, pays := "", false
	def.Walk(func(st *wd.Step) {
		pays = pays || stepCare(st, reg) == CareStepUp
		if kept == "" && st.Connector == "xenibase@1" && tableWrites[st.Action] && keptBalance.Match(st.RawInput) {
			kept = st.ID
		}
	})
	if kept == "" || !pays {
		return nil
	}
	return []Problem{pr("/steps/"+kept, "This workflow keeps a balance in a table and also sends money. Two people, or one person pressing twice, can both pass the check before the table changes, and money that belongs to other people would be lost. Keep people's money in a proper system of your own, and ask it from here.")}
}

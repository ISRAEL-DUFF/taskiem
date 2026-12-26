package main

// The understanding suite (evals/understanding; docs/spec/understanding.md):
// messages people send to be paid, each with the reading it must give
// (number, bank, name, amount). Every message is read by the rules alone,
// then, where the rules ask for it (and for every case with a recorded
// model answer), through the model path: offline, the fake provider gives
// the case's recorded answer (or nothing usable), so what is measured is
// the grounding, that a model's invented bank or number is refused; with
// -provider anthropic, the real model. Scored per field by precision and
// recall, with messages that hold no account read as one counted apart.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// UnderstandingFields are one path's per-field scores.
type UnderstandingFields map[string]UnderstandingField

// UnderstandingField is one field's score.
type UnderstandingField struct {
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
	Right     int     `json:"right"`
	Read      int     `json:"read"`
	There     int     `json:"there"`
}

// UnderstandingResult is one case.
type UnderstandingResult struct {
	ID      string   `json:"id"`
	Tags    []string `json:"tags,omitempty"`
	Rules   bool     `json:"rules"`           // every field right by the rules alone
	Final   bool     `json:"final"`           // every field right after the model path
	Asked   bool     `json:"asked,omitempty"` // the model was asked
	Refused []string `json:"refused,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// UnderstandingReport is a run.
type UnderstandingReport struct {
	Kind               string                `json:"kind"`
	Suite              string                `json:"suite"`
	Provider           string                `json:"provider"`
	Model              string                `json:"model"`
	Cases              int                   `json:"cases"`
	Rules              UnderstandingFields   `json:"rules"`
	Final              UnderstandingFields   `json:"final"`
	RulesFalseAccounts int                   `json:"rules_false_accounts"`
	FinalFalseAccounts int                   `json:"final_false_accounts"`
	ModelCalls         int                   `json:"model_calls"`
	Refused            int                   `json:"refused"`
	Errors             int                   `json:"errors"`
	Usage              ai.Usage              `json:"usage"`
	Results            []UnderstandingResult `json:"results"`
}

func loadUnderstanding(path string) ([]understanding.Case, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	files := []string{path}
	if fi.IsDir() {
		files, err = filepath.Glob(filepath.Join(path, "*.jsonl"))
		if err != nil {
			return nil, err
		}
		sort.Strings(files)
	}
	var out []understanding.Case
	for _, f := range files {
		cs, err := understanding.LoadCases(f)
		if err != nil {
			return nil, err
		}
		out = append(out, cs...)
	}
	return out, nil
}

func scoreFields(s understanding.Scores) UnderstandingFields {
	out := UnderstandingFields{}
	for f, x := range s.Fields {
		out[f] = UnderstandingField{Precision: x.Precision(), Recall: x.Recall(), Right: x.Right, Read: x.Read, There: x.There}
	}
	return out
}

// allRight reports whether a reading gives every field the case wants.
func allRight(c understanding.Case, r understanding.Reading) bool {
	got, want := understanding.Got(r), c.Wanted()
	for _, f := range understanding.Fields {
		if !c.Scored(f) {
			continue
		}
		if !strings.EqualFold(strings.Join(strings.Fields(got[f]), " "), strings.Join(strings.Fields(want[f]), " ")) {
			return false
		}
	}
	return true
}

func runUnderstandingSuite(o options, stdout io.Writer) error {
	cases, err := loadUnderstanding(o.suite)
	if err != nil {
		return err
	}
	cases = filter(cases, func(c understanding.Case) []string { return c.Tags }, o.tags, o.limit)
	if len(cases) == 0 {
		return errors.New("no cases")
	}
	var real ai.Provider
	name, model := "fake", "recorded"
	if o.provider != "fake" {
		if real, err = providerFor(o.provider, o.model, nil, ""); err != nil {
			return err
		}
		if real == nil {
			return errors.New("no model provider is configured")
		}
		name, model = real.Name(), real.Model()
	}
	rep := UnderstandingReport{Kind: "understanding", Suite: o.suite, Provider: name, Model: model, Cases: len(cases)}
	rules := map[string]understanding.Reading{}
	final := map[string]understanding.Reading{}
	for _, c := range cases {
		an := understanding.Read(c.Text, understanding.Options{Now: time.Date(2026, 12, 2, 10, 0, 0, 0, understanding.Lagos)})
		rd := an.Fill(understanding.PayAccount)
		rules[c.ID] = rd
		res := UnderstandingResult{ID: c.ID, Tags: c.Tags, Rules: allRight(c, rd)}
		out := rd
		prov := real
		if prov == nil {
			// Offline: the case's recorded answer, or one that fits nothing.
			answer := `{"fits": false, "values": {}}`
			if len(c.Model) > 0 {
				answer = string(c.Model)
			}
			prov = &ai.Fake{Script: []ai.Response{{Text: answer}}, Models: "recorded"}
		}
		if rd.AskModel || len(c.Model) > 0 && real == nil {
			res.Asked = true
			rep.ModelCalls++
			ctx, cancel := context.WithTimeout(context.Background(), o.caseTimeout)
			got, resp, err := (&understanding.Helper{Provider: prov}).Ask(ctx, an, understanding.PayAccount, rd)
			cancel()
			if resp != nil {
				rep.Usage = rep.Usage.Add(resp.Usage)
			}
			switch {
			case errors.Is(err, understanding.ErrUnusable):
			case err != nil:
				res.Error = err.Error()
				rep.Errors++
			default:
				out = got
				res.Refused = got.Refused
				rep.Refused += len(got.Refused)
			}
		}
		final[c.ID] = out
		res.Final = allRight(c, out)
		rep.Results = append(rep.Results, res)
	}
	rs := understanding.Score(cases, func(c understanding.Case) understanding.Reading { return rules[c.ID] })
	fs := understanding.Score(cases, func(c understanding.Case) understanding.Reading { return final[c.ID] })
	rep.Rules, rep.Final = scoreFields(rs), scoreFields(fs)
	rep.RulesFalseAccounts, rep.FinalFalseAccounts = rs.FalseAccounts, fs.FalseAccounts
	fmt.Fprintf(stdout, "understanding %s %s, %d cases; model asked %d times, %d values refused, %d errors\n", rep.Provider, rep.Model, rep.Cases, rep.ModelCalls, rep.Refused, rep.Errors)
	for _, f := range understanding.Fields {
		fmt.Fprintf(stdout, "  %-14s rules: precision %s recall %s   with the model: precision %s recall %s\n", f,
			pct(rep.Rules[f].Precision), pct(rep.Rules[f].Recall), pct(rep.Final[f].Precision), pct(rep.Final[f].Recall))
	}
	fmt.Fprintf(stdout, "  messages with no account read as one: rules %d, with the model %d\n", rep.RulesFalseAccounts, rep.FinalFalseAccounts)
	if o.verbose {
		for _, m := range fs.Misses {
			fmt.Fprintf(stdout, "  %-30s %-14s got %q want %q\n", m.ID, m.Field, m.Got, m.Want)
		}
	}
	if err := writeOutputs(o, rep, understandingMarkdown(rep), func() any { return rep }); err != nil {
		return err
	}
	if o.compare != "" {
		var base UnderstandingReport
		if err := readReport(o.compare, &base); err != nil {
			return err
		}
		if base.Kind != "understanding" {
			return fmt.Errorf("%s is not an understanding baseline", o.compare)
		}
		regs, lost := compareUnderstanding(base, rep, o.tolerance)
		printComparison(stdout, regs, lost, o.tolerance)
		if len(regs) > 0 || len(lost) > 0 {
			return errRegression
		}
	}
	return nil
}

// compareUnderstanding: any field's precision or recall more than tol
// below the baseline, on either path, or more messages read as an account
// that hold none, is a regression; so is a case right in the baseline and
// wrong now.
func compareUnderstanding(base, cur UnderstandingReport, tol float64) ([]Regression, []string) {
	var regs []Regression
	for _, path := range []struct {
		name      string
		base, cur UnderstandingFields
	}{{"rules", base.Rules, cur.Rules}, {"final", base.Final, cur.Final}} {
		for _, f := range understanding.Fields {
			b, c := path.base[f], path.cur[f]
			if c.Precision < b.Precision-tol {
				regs = append(regs, Regression{path.name + " " + f + " precision", b.Precision, c.Precision})
			}
			if c.Recall < b.Recall-tol {
				regs = append(regs, Regression{path.name + " " + f + " recall", b.Recall, c.Recall})
			}
		}
	}
	if cur.RulesFalseAccounts > base.RulesFalseAccounts {
		regs = append(regs, Regression{"rules false accounts", float64(base.RulesFalseAccounts), float64(cur.RulesFalseAccounts)})
	}
	if cur.FinalFalseAccounts > base.FinalFalseAccounts {
		regs = append(regs, Regression{"final false accounts", float64(base.FinalFalseAccounts), float64(cur.FinalFalseAccounts)})
	}
	was := map[string]UnderstandingResult{}
	for _, r := range base.Results {
		was[r.ID] = r
	}
	var lost []string
	for _, r := range cur.Results {
		if b, ok := was[r.ID]; ok && (b.Rules && !r.Rules || b.Final && !r.Final) {
			lost = append(lost, r.ID)
		}
	}
	return regs, lost
}

func understandingMarkdown(rep UnderstandingReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Understanding: %s %s, %d messages\n\n", rep.Provider, rep.Model, rep.Cases)
	b.WriteString("| Field | Rules precision | Rules recall | With the model: precision | recall |\n| --- | --- | --- | --- | --- |\n")
	for _, f := range understanding.Fields {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", f, pct(rep.Rules[f].Precision), pct(rep.Rules[f].Recall), pct(rep.Final[f].Precision), pct(rep.Final[f].Recall))
	}
	fmt.Fprintf(&b, "\nMessages with no account read as one: rules %d, with the model %d. Model asked %d times; %d values refused; %d errors.\n",
		rep.RulesFalseAccounts, rep.FinalFalseAccounts, rep.ModelCalls, rep.Refused, rep.Errors)
	return b.String()
}

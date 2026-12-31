package builder

import (
	"slices"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/wd"
)

// IgnoredNo is a step that does something outside (pays, messages, changes
// a record) after an approval, and does it whatever the answer is.
type IgnoredNo struct {
	Step, Approval *wd.Step
}

// IgnoredNos are the steps of def, its template steps already expanded,
// that write after an approval whose no does not hold them back: the
// approval does not say on_reject: stop, and neither the step's when, nor
// that of a step before or around it, reads the answer. A step other than a
// payment that reads the decision in its own input (a message giving the
// answer) knows about it, and is left out. A person is told of these before
// publishing; it is never refused.
func IgnoredNos(def *wd.Definition, reg connector.Lookup) []IgnoredNo {
	var out []IgnoredNo
	// reads reports whether what src reads leads to the approval's output,
	// through the steps between them.
	reads := func(ids []string, approval string) bool {
		seen := map[string]bool{}
		for len(ids) > 0 {
			id := ids[0]
			ids = ids[1:]
			if id == approval {
				return true
			}
			if st := def.Step(id); st != nil && !seen[id] {
				seen[id] = true
				ids = append(ids, stepsRead(st)...)
			}
		}
		return false
	}
	var walk func(steps []*wd.Step, before, held []*wd.Step)
	walk = func(steps []*wd.Step, before, held []*wd.Step) {
		byID := map[string]*wd.Step{}
		for _, st := range steps {
			byID[st.ID] = st
		}
		type gates struct{ before, held []*wd.Step }
		memo := map[string]*gates{}
		var of func(st *wd.Step) *gates
		of = func(st *wd.Step) *gates {
			if g := memo[st.ID]; g != nil {
				return g
			}
			g := &gates{before: slices.Clone(before), held: slices.Clone(held)}
			memo[st.ID] = g // set first: needs that form a cycle are the checks'
			for _, id := range st.Needs {
				n := byID[id]
				if n == nil {
					continue
				}
				ng := of(n)
				g.before = append(g.before, ng.before...)
				g.held = append(g.held, ng.held...)
				for _, a := range approvalsIn(n) {
					g.before = append(g.before, a)
					if a.Approval.OnReject == "stop" {
						g.held = append(g.held, a)
					}
				}
			}
			for _, a := range g.before {
				if reads(exprSteps(st.When), a.ID) {
					g.held = append(g.held, a)
				}
			}
			return g
		}
		for _, st := range steps {
			g := of(st)
			if writesOutside(reg, st) {
				pays := moneyMoving(reg, st) || st.Type == "capability" && capabilityMovesMoney(st.Uses)
				for _, a := range g.before {
					if !slices.Contains(g.held, a) && (pays || !slices.Contains(stepsRead(st), a.ID)) {
						out = append(out, IgnoredNo{Step: st, Approval: a})
						break
					}
				}
			}
			inner := slices.Clone(g.held)
			if st.Branch != nil {
				// Every path, the last one too, is chosen by what the rules read.
				for _, p := range st.Branch.Paths {
					for _, a := range g.before {
						if reads(exprSteps(p.When), a.ID) {
							inner = append(inner, a)
						}
					}
				}
			}
			for _, sub := range st.Children() {
				walk(sub, g.before, inner)
			}
		}
	}
	walk(def.Steps, nil, nil)
	return out
}

// approvalsIn are the approvals a step asks before what needs it goes on:
// itself, or those in a branch's or parallel's paths. A foreach's are about
// its items.
func approvalsIn(st *wd.Step) []*wd.Step {
	if st.Type == "approval" {
		return []*wd.Step{st}
	}
	var out []*wd.Step
	if st.Branch != nil || st.Parallel != nil {
		for _, sub := range st.Children() {
			for _, c := range sub {
				out = append(out, approvalsIn(c)...)
			}
		}
	}
	return out
}

// exprSteps are the steps an expression reads.
func exprSteps(src string) []string {
	var out []string
	for _, m := range stepRef.FindAllStringSubmatch(src, -1) {
		out = append(out, m[1])
	}
	return out
}

// writesOutside reports whether a step changes something outside the run.
func writesOutside(reg connector.Lookup, st *wd.Step) bool {
	switch st.Type {
	case "connector":
		c, ok := reg.Get(st.Connector)
		if !ok {
			return false
		}
		a, ok := c.Manifest.Actions[st.Action]
		return ok && a.Class.IsWrite()
	case "capability":
		return capabilityMovesMoney(st.Uses)
	case "http":
		return st.HTTP != nil && st.HTTP.Method != "GET" && st.HTTP.Method != "HEAD"
	case "subflow":
		return true
	}
	return false
}

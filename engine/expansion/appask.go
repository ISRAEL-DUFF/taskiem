package expansion

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/wd"
)

// Asking a person in the business's own app (docs/spec/business-apps.md
// §9.5). An app@1 step that asks the person something becomes three: the
// asking, the wait for their answer raced against a deadline, and what
// came of it, which keeps the step's id.

// The signals an answer wakes a run with, correlated by the ask's id.
const (
	SignalPinGiven = "app.pin_given"
	SignalPaid     = "app.paid"
)

const (
	appConnector = "app@1"
	askSuffix    = "__ask"
	// PinWait is how long a person has to give their PIN: as long as a
	// company's system waits for one.
	PinWait = 30 * time.Minute
	// PayGrace: a payment made in the last moment is still on its way when
	// the time is over.
	PayGrace = 2 * time.Minute
)

// isAppAsk reports whether a step waits for the person of an app.
func isAppAsk(typ, ref, action, id string) bool {
	return typ == "connector" && ref == appConnector && (action == "ask_pin" || action == "ask_to_pay") && !strings.HasSuffix(id, askSuffix)
}

func stepAsks(s *wd.Step) bool { return isAppAsk(s.Type, s.Connector, s.Action, s.ID) }

func rawAsks(st map[string]any) bool {
	str := func(k string) string { s, _ := st[k].(string); return s }
	return isAppAsk(str("type"), str("connector"), str("action"), str("id"))
}

// PayWait is how long an ask_to_pay step waits, said in its input; an
// error says why it cannot.
func PayWait(input map[string]any) (time.Duration, error) {
	w, ok := input["wait"]
	if !ok || w == "" {
		return 30 * time.Minute, nil
	}
	s, _ := w.(string)
	d, err := time.ParseDuration(s)
	if err != nil || d < time.Minute || d > 24*time.Hour {
		return 0, errors.New("say how long to wait as 30m or 3h, from 1m to 24h; it is not worked out when it runs")
	}
	return d, nil
}

// AppAskProblem says why a step that asks the person cannot be expanded;
// "" when it can, or asks nobody.
func AppAskProblem(s *wd.Step) string {
	switch {
	case !stepAsks(s):
		return ""
	case s.Effect != nil:
		return "a step that asks a person is always one run's own, so it has no idempotency seed"
	case len(s.ID) > wd.MaxCapabilityStepID:
		return fmt.Sprintf("a step that asks a person has an id of at most %d characters", wd.MaxCapabilityStepID)
	case s.OnError != nil:
		return "a step that asks a person says how it ended in its output, so it has no steps of its own for when it fails"
	}
	if s.Action == "ask_to_pay" {
		var in map[string]any
		_ = json.Unmarshal(s.RawInput, &in)
		if _, err := PayWait(in); err != nil {
			return err.Error()
		}
	}
	return ""
}

// asks reports whether a step asks the person something, written or
// expanded.
func asks(s *wd.Step) bool {
	return s.Type == "connector" && s.Connector == appConnector && (s.Action == "ask_pin" || s.Action == "ask_to_pay")
}

// asksIn are the steps in s, itself among them, that ask the person.
func asksIn(s *wd.Step) []*wd.Step {
	var out []*wd.Step
	if asks(s) {
		out = append(out, s)
	}
	for _, sub := range s.Children() {
		for _, c := range sub {
			out = append(out, asksIn(c)...)
		}
	}
	return out
}

// after is, for each step of one scope, those of it that come before.
func after(list []*wd.Step) map[*wd.Step]map[*wd.Step]bool {
	byID, out := map[string]*wd.Step{}, map[*wd.Step]map[*wd.Step]bool{}
	for _, s := range list {
		byID[s.ID] = s
	}
	var of func(s *wd.Step) map[*wd.Step]bool
	of = func(s *wd.Step) map[*wd.Step]bool {
		if got, ok := out[s]; ok {
			return got
		}
		got := map[*wd.Step]bool{}
		out[s] = got
		for _, n := range s.Needs {
			if b := byID[n]; b != nil {
				got[b] = true
				for x := range of(b) {
					got[x] = true
				}
			}
		}
		return got
	}
	for _, s := range list {
		of(s)
	}
	return out
}

// AskClash is a step that asks the person when it cannot.
type AskClash struct{ Step, Message string }

// AppAskClashes are the steps that ask the person of an app something when
// a workflow has asked them to pay, or is asking something else: one thing
// is asked at a time, and a payment is the last.
func AppAskClashes(d *wd.Definition) []AskClash {
	var out []AskClash
	said := map[string]bool{}
	add := func(s *wd.Step, msg string) {
		id := strings.TrimSuffix(s.ID, askSuffix)
		if !said[id] {
			said[id] = true
			out = append(out, AskClash{id, msg})
		}
	}
	const atOnce = "a workflow asks the person one thing at a time; have this step need the one before it"
	var check func(list []*wd.Step)
	check = func(list []*wd.Step) {
		before := after(list)
		for i, a := range list {
			for _, b := range list[i+1:] {
				x, y := a, b
				if before[a][b] {
					x, y = b, a
				}
				if x.When != "" && y.When != "" {
					continue // one or the other, as far as can be told
				}
				first, then := asksIn(x), asksIn(y)
				if len(first) == 0 || len(then) == 0 {
					continue
				}
				if !before[y][x] {
					add(then[0], atOnce)
					continue
				}
				for _, f := range first {
					if f.Action == "ask_to_pay" {
						add(then[0], "a workflow asks for a payment last: after one it asks the person for nothing else")
					}
				}
			}
		}
		for _, s := range list {
			subs := s.Children()
			if s.Foreach != nil && len(asksIn(s)) > 0 {
				add(asksIn(s)[0], "a step that asks the person is not repeated: move it out of the loop")
			}
			if s.Parallel != nil {
				n := 0
				for _, b := range s.Parallel.Branches {
					for _, c := range b.Steps {
						if got := asksIn(c); len(got) > 0 {
							if n++; n > 1 {
								add(got[0], atOnce)
							}
							break
						}
					}
				}
			}
			for _, sub := range subs {
				check(sub)
			}
		}
	}
	check(d.Steps)
	return out
}

// AppAskLongest is the longest a workflow waits for the person in one step.
func AppAskLongest(d *wd.Definition) time.Duration {
	var most time.Duration
	d.Walk(func(s *wd.Step) {
		if !asks(s) {
			return
		}
		wait := PinWait
		if s.Action == "ask_to_pay" {
			var in map[string]any
			_ = json.Unmarshal(s.RawInput, &in)
			d, err := PayWait(in)
			if err != nil {
				return
			}
			wait = d + PayGrace
		}
		most = max(most, wait)
	})
	return most
}

// paidRetry is how an Ask your system step that comes after a payment is
// tried again, unless it says: the money is with the business, so its
// system is asked for hours, not seconds.
func paidRetry() map[string]any {
	return map[string]any{"max": 15, "backoff": "exponential", "initial": "5s", "max_delay": "30m"}
}

// paidCalls are the Ask your system steps that come after a payment.
func paidCalls(d *wd.Definition) map[string]bool {
	out := map[string]bool{}
	var walk func(list []*wd.Step, paid bool)
	walk = func(list []*wd.Step, paid bool) {
		before := after(list)
		for _, s := range list {
			now := paid
			for b := range before[s] {
				for _, a := range asksIn(b) {
					now = now || a.Action == "ask_to_pay"
				}
			}
			if now && s.Connector == appConnector && s.Action == "call" {
				out[s.ID] = true
			}
			for _, sub := range s.Children() {
				walk(sub, now)
			}
		}
	}
	walk(d.Steps, false)
	return out
}

func (x *expander) appAsk(st map[string]any) ([]any, error) {
	id, action := st["id"].(string), st["action"].(string)
	if msg := AppAskProblem(x.def.Step(id)); msg != "" {
		return nil, &Refusal{Step: id, Message: msg}
	}
	askID, waitID := id+askSuffix, id+"__wait"
	in, _ := st["input"].(map[string]any)
	event, wait, waits := SignalPinGiven, PinWait, "Wait for their PIN"
	if action == "ask_to_pay" {
		d, err := PayWait(in)
		if err != nil {
			return nil, &Refusal{Step: id, Message: err.Error()}
		}
		event, wait, waits = SignalPaid, d+PayGrace, "Wait until they pay"
	}
	ask := map[string]any{}
	for k, v := range st {
		ask[k] = v
	}
	ask["id"] = askID
	timeout := fmt.Sprintf("%ds", int(wait.Seconds()))
	corr := "=steps." + askID + ".output.ask"
	if action == "ask_to_pay" {
		corr = "=steps." + askID + ".output.payment"
	}
	race := map[string]any{"id": waitID, "type": "parallel", "name": waits, "needs": []any{askID}, "config": map[string]any{"join": "any", "branches": []any{
		map[string]any{"name": "answered", "steps": []any{map[string]any{"id": id + "__answered", "type": "signal", "name": "Their answer",
			"config": map[string]any{"event": event, "correlation": corr, "timeout": timeout}}}},
		map[string]any{"name": "deadline", "steps": []any{map[string]any{"id": id + "__deadline", "type": "wait", "name": "Deadline", "config": map[string]any{"duration": timeout}}}},
	}}}
	// What came of a payment is read from what Taskiem kept of it, never
	// from the signal, which only wakes the run.
	result := map[string]any{"id": id, "type": "connector", "connector": appConnector, "action": "payment", "needs": []any{waitID}, "input": map[string]any{"payment": corr}}
	if action == "ask_pin" {
		got := "steps." + waitID + ".output.?answered.?" + id + "__answered"
		result = map[string]any{"id": id, "type": "transform", "needs": []any{waitID},
			"config": map[string]any{"output": "={'given': " + got + ".?given.orValue(false), 'ask': steps." + askID + ".output.ask, ?'pin': " + got + ".?pin}"}}
	}
	name, _ := st["name"].(string)
	if name == "" {
		name = map[string]string{"ask_pin": "Ask for their PIN", "ask_to_pay": "Ask them to pay"}[action]
	}
	result["name"] = name
	if v, ok := st["description"]; ok {
		result["description"] = v
	}
	return []any{ask, race, result}, nil
}

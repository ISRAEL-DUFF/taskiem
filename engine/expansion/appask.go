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

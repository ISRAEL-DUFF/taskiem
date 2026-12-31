// Package decide is the orchestrator's pure function (spec 4.2):
//
//	Decide(definition, history) -> new events
//
// It reads no clock, randomness, or external state. Time enters only through
// the recorded_at of events, so replaying a history always yields the same
// events, byte for byte (the determinism suite checks this).
package decide

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/policy"
	"github.com/israel-duff/taskiem/engine/wd"
)

var engine = expr.MustNew()

// NewEvent is an event decide wants appended, in order.
type NewEvent struct {
	Type    string `json:"type"`
	StepID  string `json:"step_id,omitempty"`
	Attempt int    `json:"attempt,omitempty"`
	Payload any    `json:"payload,omitempty"`
}

// MaxPasses bounds the fixpoint loop; each pass can only move steps forward.
const MaxPasses = 10_000

// Decide returns the events that follow from the history. A run that has
// ended yields nothing.
func Decide(def *wd.Definition, h []history.Event) ([]NewEvent, error) {
	st, err := Fold(def, h)
	if err != nil {
		return nil, err
	}
	return st.Decide()
}

// facts are what the history says about one step instance.
type facts struct {
	scheduled    map[int]history.ScheduledPayload // by attempt
	firstSchedAt time.Time
	lastAttempt  int
	outcome      map[int]string // attempt -> StepCompleted | StepFailed
	failures     map[int]history.Error
	retries      map[int]bool // attempt -> RetryScheduled for it
	completed    bool
	output       any
	skipped      bool
	cancelled    bool
	intents      map[int]bool // attempts that recorded EffectIntent
	// exposed: a write of this step may have taken effect at the provider
	// and nothing has yet said whether it did. Set by a failure that may
	// have been applied, or that asks for a reconcile; cleared when the
	// worker moves to a new key (group) or a failure settles it.
	exposed       bool
	group         int // highest attempt group an intent was recorded for
	control       *history.ControlStartedPayload
	winner        string
	timerFired    []timerFact
	signal        *history.SignalPayload
	approvalReqs  []history.ApprovalRequestedPayload
	approvalReqAt []int64
	approval      *history.ApprovalDecidedPayload
	finalFailure  *history.Error // failure decided by decide itself, or a worker failure with next=fail
	lastSeq       int64
}

type timerFact struct {
	kind string
	seq  int64
}

type decider struct {
	def                   *wd.Definition
	facts                 map[string]*facts
	order                 []string // instances in first-seen order, for deterministic compensation
	complSeq              map[string]int64
	now                   time.Time
	seq                   int64 // seq of the last loaded or emitted event, for ordering
	started               history.RunStartedPayload
	trigger               any
	env                   map[string]any
	saved                 map[string]any
	runInfo               map[string]any
	policies              map[string]snapshot
	terminal              bool
	runTimeout            bool
	cancel                *history.CancelPayload // a person cancelled the run, reversing it
	compStarted, compDone bool
	out                   []NewEvent
	// fault is the first event this pass could not record (a payload that
	// cannot be written as JSON, or one that does not apply). It is not
	// possible for the engine's own types; if it happens the decision is
	// an error, not a crash: nothing it decided is recorded.
	fault error

	// stopping is set while decide looks again at steps that will start
	// nothing more: those of a failing scope, or of a run that timed out.
	// A retry that was due there is not scheduled; the step is given up,
	// or, if an attempt may have taken effect, settled (taskProgress).
	stopping bool

	memo map[string]status
}

func (d *decider) f(inst string) *facts {
	f, ok := d.facts[inst]
	if !ok {
		f = &facts{scheduled: map[int]history.ScheduledPayload{}, outcome: map[int]string{}, failures: map[int]history.Error{}, retries: map[int]bool{}, intents: map[int]bool{}}
		d.facts[inst] = f
		d.order = append(d.order, inst)
	}
	return f
}

func (d *decider) load(h []history.Event) error {
	for _, e := range h {
		if err := d.apply(e.Type, e.StepID, e.Attempt, e.Payload, e.Seq); err != nil {
			return fmt.Errorf("decide: event %d (%s): %w", e.Seq, e.Type, err)
		}
		d.now = e.RecordedAt.UTC()
	}
	return nil
}

// apply folds one event into the facts. It is used both for loaded history
// and for events decide emits, so a pass sees its own output.
func (d *decider) apply(typ, inst string, attempt int, raw json.RawMessage, seq int64) error {
	d.seq = seq
	switch typ {
	case history.RunStarted:
		if err := json.Unmarshal(raw, &d.started); err != nil {
			return err
		}
		v, err := expr.DecodeJSON(raw)
		if err != nil {
			return err
		}
		m := v.(map[string]any)
		d.trigger = m["trigger"]
		d.env, _ = m["env"].(map[string]any)
		if d.env == nil {
			d.env = map[string]any{}
		}
		d.saved, _ = m["saved"].(map[string]any)
		if d.saved == nil {
			d.saved = map[string]any{}
		}
		d.runInfo, _ = m["run"].(map[string]any)
		d.policies = map[string]snapshot{}
		for name, ps := range d.started.Policies {
			doc, err := policy.Parse(ps.Document)
			if err != nil {
				return fmt.Errorf("policy %s: %w", name, err)
			}
			d.policies[name] = snapshot{version: ps.Version, doc: doc}
		}
		return nil
	case history.RunCompleted, history.RunFailed, history.RunCancelled:
		d.terminal = true
		return nil
	case history.CancelRequested:
		var p history.CancelPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return err
		}
		d.cancel = &p
		return nil
	case history.CompensationStarted:
		d.compStarted = true
		return nil
	case history.CompensationCompleted:
		d.compDone = true
		return nil
	}
	if typ == history.TimerFired && inst == "" {
		var p history.TimerPayload
		_ = json.Unmarshal(raw, &p)
		if p.Kind == "run_timeout" {
			d.runTimeout = true
		}
		return nil
	}
	if inst == "" {
		return nil
	}
	f := d.f(inst)
	f.lastSeq = seq
	switch typ {
	case history.StepScheduled:
		var p history.ScheduledPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return err
		}
		if attempt == 0 {
			attempt = 1
		}
		if len(f.scheduled) == 0 {
			f.firstSchedAt = d.now
		}
		f.scheduled[attempt] = p
		if attempt > f.lastAttempt {
			f.lastAttempt = attempt
		}
	case history.StepStarted:
		var p history.ControlStartedPayload
		if len(raw) > 0 && json.Unmarshal(raw, &p) == nil {
			switch {
			case p.Winner != nil:
				f.winner = *p.Winner
			case p.Path != nil || p.Count != nil:
				f.control = &p
			}
		}
	case history.EffectIntent:
		f.intents[attempt] = true
		// A new key is sent only once the one before is known not to have
		// taken effect (a reconcile found nothing, or an operator said so).
		var p history.IntentPayload
		if json.Unmarshal(raw, &p) == nil && p.AttemptGroup > f.group {
			f.group, f.exposed = p.AttemptGroup, false
		}
	case history.StepCancelled:
		f.cancelled = true
	case history.StepCompleted:
		if f.completed {
			return nil // a late duplicate after reconciliation; the first wins
		}
		v, err := expr.DecodeJSON(raw)
		if err != nil {
			return err
		}
		m, _ := v.(map[string]any)
		f.completed = true
		f.output = m["output"]
		f.outcome[attempt] = typ
		d.complSeq[inst] = seq
	case history.StepFailed:
		var p history.FailedPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return err
		}
		if attempt == 0 {
			attempt = f.lastAttempt
		}
		f.outcome[attempt] = typ
		f.failures[attempt] = p.Error
		switch {
		case p.Error.MaybeApplied || p.Error.Next == "reconcile":
			f.exposed = true
		case p.Error.Next == "fail" && p.Error.Settles():
			f.exposed = false
		}
		// A failure for good is the step's last word, unless an earlier
		// attempt may have taken effect and this failure does not say what
		// became of it (a 4xx after a timeout): taskProgress then parks the
		// step for an operator instead.
		if p.Error.Next == "fail" && !f.exposed {
			e := p.Error
			f.finalFailure = &e
		}
	case history.StepSkipped:
		f.skipped = true
	case history.RetryScheduled:
		f.retries[attempt] = true
	case history.TimerFired:
		var p history.TimerPayload
		_ = json.Unmarshal(raw, &p)
		f.timerFired = append(f.timerFired, timerFact{kind: p.Kind, seq: seq})
	case history.SignalReceived:
		if f.signal == nil {
			var p history.SignalPayload
			v, err := expr.DecodeJSON(raw)
			if err != nil {
				return err
			}
			m, _ := v.(map[string]any)
			p.Event, _ = m["event"].(string)
			p.Payload = m["payload"]
			f.signal = &p
		}
	case history.ApprovalRequested:
		var p history.ApprovalRequestedPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return err
		}
		f.approvalReqs = append(f.approvalReqs, p)
		f.approvalReqAt = append(f.approvalReqAt, seq)
	case history.ApprovalDecided:
		if f.approval == nil {
			var p history.ApprovalDecidedPayload
			if err := json.Unmarshal(raw, &p); err != nil {
				return err
			}
			f.approval = &p
		}
	}
	return nil
}

// emit records a new event and folds it into the facts immediately.
func (d *decider) emit(typ, inst string, attempt int, payload any) {
	if d.fault != nil {
		return // the decision is already an error: nothing more is recorded
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		d.fault = fmt.Errorf("decide: marshal %s payload: %w", typ, err)
		return
	}
	if payload == nil {
		raw = nil
	}
	d.out = append(d.out, NewEvent{Type: typ, StepID: inst, Attempt: attempt, Payload: payload})
	if err := d.apply(typ, inst, attempt, raw, d.seq+1); err != nil {
		d.fault = fmt.Errorf("decide: apply own %s: %w", typ, err)
	}
}

type status int

const (
	pending status = iota
	running
	parked
	completed
	skipped
	handled // failed, then its on_error flow completed
	failed  // failed with nothing left to handle it
)

// scope is one list of steps evaluated under a prefix (foreach iterations add
// "<foreach>[i]." to the prefix).
type scope struct {
	prefix string
	steps  []*wd.Step
	iter   *iteration
}

type iteration struct {
	item   any
	index  int
	parent *iteration
}

func (d *decider) run() {
	d.memo = map[string]status{}
	if d.cancel != nil {
		d.cancelRun()
		return
	}
	top := scope{steps: d.def.Steps}
	d.stopping = d.runTimeout
	done, failedTop, why := d.scope(top, !d.runTimeout)
	d.stopping = false
	switch {
	case d.runTimeout || failedTop:
		if d.runTimeout && why == nil {
			why = &history.Error{Kind: "timeout", Message: "run exceeded settings.timeout", Next: "fail"}
		}
		if d.unsettled() {
			return
		}
		d.compensate(why)
	case done:
		outs, err := d.runOutputs()
		if err != nil {
			d.emit(history.RunFailed, "", 0, history.RunFailedPayload{Error: history.Error{Kind: "expression", Message: err.Error(), Next: "fail"}})
			return
		}
		d.emit(history.RunCompleted, "", 0, history.RunCompletedPayload{Outputs: outs})
	}
}

// scope evaluates one scope. It reports whether every step is settled, and
// whether one failed with nothing to handle it. A failed scope starts no new
// steps and is done once its in-flight steps settle.
func (d *decider) scope(sc scope, canStart bool) (done, failedScope bool, why *history.Error) {
	statuses := func(start bool) []status {
		out := make([]status, len(sc.steps))
		for i, s := range sc.steps {
			out[i] = d.status(sc, s, start)
		}
		return out
	}
	st := statuses(false)
	failing := false
	for i, s := range st {
		if s == failed {
			failing = true
			if why == nil {
				why = d.failureOf(sc.prefix + sc.steps[i].ID)
			}
		}
	}
	if canStart && !failing {
		d.memo = map[string]status{}
		st = statuses(true)
		for i, s := range st {
			if s == failed {
				failing = true
				if why == nil {
					why = d.failureOf(sc.prefix + sc.steps[i].ID)
				}
			}
		}
	}
	if failing && !d.stopping {
		// Nothing more starts here. Look again at the steps still open, so
		// that one whose retry was due is given up or settled rather than
		// left waiting for a retry nobody will schedule.
		d.stopping = true
		st = statuses(false)
		d.stopping = false
	}
	done = true
	for _, s := range st {
		if s == running || s == parked || (s == pending && !failing) {
			done = false
		}
	}
	return done, failing, why
}

func (d *decider) failureOf(inst string) *history.Error {
	f := d.facts[inst]
	if f == nil {
		return nil
	}
	if f.finalFailure != nil {
		e := *f.finalFailure
		e.Message = inst + ": " + e.Message
		return &e
	}
	if e, ok := f.failures[f.lastAttempt]; ok {
		e.Message = inst + ": " + e.Message
		return &e
	}
	return nil
}

// status computes (and, when start is set, advances) one step instance.
func (d *decider) status(sc scope, s *wd.Step, start bool) status {
	inst := sc.prefix + s.ID
	key := inst + "|" + strconv.FormatBool(start) + "|" + strconv.FormatBool(d.stopping)
	if st, ok := d.memo[key]; ok {
		return st
	}
	st := d.statusOf(sc, s, inst, start)
	d.memo[key] = st
	return st
}

func (d *decider) statusOf(sc scope, s *wd.Step, inst string, start bool) status {
	f := d.f(inst)
	switch {
	case f.completed:
		return completed
	case f.skipped, f.cancelled:
		return skipped
	}
	if d.begun(s, f) {
		st := d.progress(sc, s, inst, f, start)
		if st == failed {
			return d.onError(sc, s, inst, start)
		}
		return st
	}
	// Not begun: check needs.
	for _, n := range s.Needs {
		need := d.def.Step(n)
		ns := d.status(sc, need, start)
		if ns == completed && d.stopped(sc.prefix, need) {
			if start {
				d.emit(history.StepSkipped, inst, 0, map[string]any{"reason": "need " + n + " was rejected"})
				return skipped
			}
			return pending
		}
		switch ns {
		case pending, running, parked:
			return pending
		case failed:
			return pending // the scope is failing; this step will never start
		case skipped, handled:
			if start {
				d.emit(history.StepSkipped, inst, 0, map[string]any{"reason": "need " + n + " " + map[status]string{skipped: "was skipped", handled: "failed"}[ns]})
				return skipped
			}
			return pending
		}
	}
	if !start {
		return pending
	}
	act := d.activation(sc, nil)
	if s.When != "" {
		ok, err := engine.EvalBool(s.When, act)
		if err != nil {
			d.fail(inst, "expression", err)
			return d.onError(sc, s, inst, start)
		}
		if !ok {
			d.emit(history.StepSkipped, inst, 0, map[string]any{"reason": "when was false"})
			return skipped
		}
	}
	return d.begin(sc, s, inst, act)
}

// stopped reports whether a completed step holds back what comes after it:
// an approval that was rejected and says on_reject: stop, or a branch or
// parallel whose path that ran holds one. A foreach does not: a no there is
// about its own item.
func (d *decider) stopped(prefix string, s *wd.Step) bool {
	f := d.facts[prefix+s.ID]
	if f == nil || !f.completed {
		return false
	}
	in := func(steps []*wd.Step) bool {
		return slices.ContainsFunc(steps, func(c *wd.Step) bool { return d.stopped(prefix, c) })
	}
	switch s.Type {
	case "approval":
		out, _ := f.output.(map[string]any)
		return s.Approval.OnReject == "stop" && out["decision"] == "rejected"
	case "branch":
		if f.control == nil || f.control.Path == nil {
			return false
		}
		if *f.control.Path == "default" {
			return s.Branch.Default != nil && in(s.Branch.Default.Steps)
		}
		for _, p := range s.Branch.Paths {
			if p.Name == *f.control.Path {
				return in(p.Steps)
			}
		}
	case "parallel":
		for _, b := range s.Parallel.Branches {
			if (f.winner == "" || f.winner == b.Name) && in(b.Steps) {
				return true
			}
		}
	}
	return false
}

// begun reports whether the step has left the pending state.
func (d *decider) begun(s *wd.Step, f *facts) bool {
	return len(f.scheduled) > 0 || f.control != nil || len(f.approvalReqs) > 0 || f.finalFailure != nil
}

func (d *decider) fail(inst, kind string, err error) {
	d.emit(history.StepFailed, inst, 0, history.FailedPayload{Error: history.Error{Kind: kind, Message: err.Error(), Next: "fail"}})
}

func isTask(t string) bool {
	// An unexpanded capability step runs as a task only in workflow tests,
	// where it is mocked by its id; a run always expands it first.
	return t == "connector" || t == "capability" || t == "http" || t == "code" || t == "container" || t == "ai"
}

// begin starts a ready step.
func (d *decider) begin(sc scope, s *wd.Step, inst string, act map[string]any) status {
	switch {
	case isTask(s.Type):
		p, err := d.taskPayload(s, inst, act)
		if err != nil {
			d.fail(inst, "expression", err)
			return d.onError(sc, s, inst, true)
		}
		p.AvailableAt = history.FormatTime(d.now)
		d.emit(history.StepScheduled, inst, 1, p)
		return running
	case s.Type == "transform":
		out, err := engine.Resolve(s.Transform.Output, act, false)
		if err != nil {
			d.fail(inst, "expression", err)
			return d.onError(sc, s, inst, true)
		}
		d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: out})
		return completed
	case s.Type == "wait":
		at, err := d.waitUntil(s, act)
		if err != nil {
			d.fail(inst, "expression", err)
			return d.onError(sc, s, inst, true)
		}
		d.emit(history.StepScheduled, inst, 1, history.ScheduledPayload{Kind: history.KindTimer, FireAt: history.FormatTime(at)})
		return running
	case s.Type == "signal":
		corr, err := engine.Eval(s.Signal.Correlation, act)
		if err != nil {
			d.fail(inst, "expression", err)
			return d.onError(sc, s, inst, true)
		}
		p := history.ScheduledPayload{Kind: history.KindSignal, Event: s.Signal.Event, Correlation: stringify(corr)}
		if s.Signal.Timeout != "" {
			dur, _ := wd.ParseDuration(s.Signal.Timeout)
			p.TimeoutAt = history.FormatTime(d.now.Add(dur))
		}
		d.emit(history.StepScheduled, inst, 1, p)
		return running
	case s.Type == "form":
		return d.formBegin(sc, s, inst, act)
	case s.Type == "callback":
		return d.callbackBegin(s, inst)
	case s.Type == "subflow":
		return d.subflowBegin(sc, s, inst, act)
	case s.Type == "respond":
		return d.respondBegin(sc, s, inst, act)
	case s.Type == "approval":
		subj, err := engine.Resolve(s.Approval.Subject, act, false)
		if err != nil {
			d.fail(inst, "expression", err)
			return d.onError(sc, s, inst, true)
		}
		p := history.ApprovalRequestedPayload{Policy: s.Approval.Policy, Role: s.Approval.Role, Count: s.Approval.Count}
		if m, ok := subj.(map[string]any); ok {
			p.Subject = m
		}
		if name := s.Approval.Policy; name != "" {
			if err := d.applyPolicy(name, subj, &p); err != nil {
				d.emit(history.StepFailed, inst, 0, history.FailedPayload{Error: history.Error{Kind: "policy", Message: err.Error(), Next: "fail"}})
				return d.onError(sc, s, inst, true)
			}
		}
		if timeout, _ := d.approvalTimeout(s); timeout != "" {
			dur, _ := wd.ParseDuration(timeout)
			p.TimeoutAt = history.FormatTime(d.now.Add(dur))
		}
		d.emit(history.ApprovalRequested, inst, 0, p)
		return running
	case s.Type == "branch":
		path := ""
		for _, bp := range s.Branch.Paths {
			ok, err := engine.EvalBool(bp.When, act)
			if err != nil {
				d.fail(inst, "expression", err)
				return d.onError(sc, s, inst, true)
			}
			if ok {
				path = bp.Name
				break
			}
		}
		if path == "" && s.Branch.Default != nil {
			path = "default"
		}
		d.emit(history.StepStarted, inst, 0, history.ControlStartedPayload{Path: &path})
		return d.progress(sc, s, inst, d.facts[inst], true)
	case s.Type == "foreach":
		items, err := d.items(s, act)
		if err != nil {
			d.fail(inst, "expression", err)
			return d.onError(sc, s, inst, true)
		}
		n := len(items)
		d.emit(history.StepStarted, inst, 0, history.ControlStartedPayload{Count: &n})
		return d.progress(sc, s, inst, d.facts[inst], true)
	case s.Type == "parallel":
		n := len(s.Parallel.Branches)
		d.emit(history.StepStarted, inst, 0, history.ControlStartedPayload{Count: &n})
		return d.progress(sc, s, inst, d.facts[inst], true)
	}
	d.fail(inst, "unsupported", fmt.Errorf("step type %q is not supported by this engine version", s.Type))
	return d.onError(sc, s, inst, true)
}

// progress advances a step that has begun.
func (d *decider) progress(sc scope, s *wd.Step, inst string, f *facts, start bool) status {
	if f.finalFailure != nil {
		return failed
	}
	switch {
	case isTask(s.Type):
		return d.taskProgress(s, inst, f, start)
	case s.Type == "wait":
		for _, t := range f.timerFired {
			if t.kind == "wait" {
				d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: map[string]any{"fired_at": history.FormatTime(d.now)}})
				return completed
			}
		}
		return running
	case s.Type == "signal":
		if f.signal != nil {
			d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: f.signal.Payload})
			return completed
		}
		for _, t := range f.timerFired {
			if t.kind == "signal_timeout" {
				d.fail(inst, "timeout", fmt.Errorf("no %s signal within %s", s.Signal.Event, s.Signal.Timeout))
				return failed
			}
		}
		return running
	case s.Type == "form":
		return d.formProgress(s, inst, f)
	case s.Type == "callback":
		return d.callbackProgress(s, inst, f)
	case s.Type == "subflow":
		return d.subflowProgress(s, inst, f)
	case s.Type == "approval":
		return d.approvalProgress(s, inst, f)
	case s.Type == "branch":
		return d.branchProgress(sc, s, inst, f, start)
	case s.Type == "foreach":
		return d.foreachProgress(sc, s, inst, f, start)
	case s.Type == "parallel":
		return d.parallelProgress(sc, s, inst, f, start)
	}
	return failed
}

func (d *decider) taskProgress(s *wd.Step, inst string, f *facts, start bool) status {
	n := f.lastAttempt
	switch f.outcome[n] {
	case "":
		return running
	case history.StepCompleted:
		return completed
	}
	e := f.failures[n]
	if e.Next == "park" {
		return parked
	}
	// Nothing new starts where decide is stopping (a failing scope, a run
	// that timed out), so a retry that is due is not scheduled. A step
	// that never reached a provider is given up. One that may have keeps
	// its next attempt, marked to settle only: the worker reconciles it,
	// or sends again under the same key, and the run then reverses it or
	// parks. Waiting for a retry nobody schedules would hang the scope.
	settle := !start && d.stopping
	if settle && !f.exposed && e.Next == "retry" {
		return d.finalise(inst, f, e, "not retried: the steps around it are stopping")
	}
	return d.nextAttempt(s, inst, f, e, start || settle, settle)
}

// nextAttempt schedules the attempt after a failed one (when sched is set),
// or gives the step up when its retries are spent. settle marks the new
// attempt as one that only settles what earlier attempts left.
func (d *decider) nextAttempt(s *wd.Step, inst string, f *facts, e history.Error, sched, settle bool) status {
	n := f.lastAttempt
	if e.Next != "retry" && e.Next != "reconcile" {
		// A worker's failure for good that apply did not take as the step's
		// last word: an earlier attempt may have taken effect.
		return d.finalise(inst, f, e, "not retried")
	}
	r := retryPolicy(s)
	// A step resumed after its tenant key returned (decision 0019) was
	// parked, not retried: the time it waited is not the step's fault.
	if n > r.max && !e.Resumed() {
		return d.finalise(inst, f, e, fmt.Sprintf("gave up after %d attempts", n))
	}
	delay := backoff(r, n, d.runID(), inst)
	if ra := min(time.Duration(e.RetryAfterMS)*time.Millisecond, time.Hour); ra > delay {
		delay = ra // the provider said when to come back (Retry-After), up to an hour
	}
	if e.Resumed() {
		delay = 0
	}
	if r.maxDuration > 0 && d.now.Add(delay).Sub(f.firstSchedAt) > r.maxDuration && !e.Resumed() {
		return d.finalise(inst, f, e, "retry budget exhausted")
	}
	if !sched {
		return running
	}
	d.schedule(inst, f, d.now.Add(delay), settle)
	return running
}

// schedule records the step's next attempt, with the first one's payload.
func (d *decider) schedule(inst string, f *facts, at time.Time, settle bool) {
	n := f.lastAttempt
	p := f.scheduled[1]
	p.AvailableAt = history.FormatTime(at)
	p.Settle = settle
	d.emit(history.RetryScheduled, inst, n+1, history.RetryPayload{At: history.FormatTime(at)})
	d.emit(history.StepScheduled, inst, n+1, p)
}

// finalise records that a worker failure is final, so later passes and
// replays do not reconsider it. A write that may have taken effect in any
// attempt is parked for an operator instead: reporting it as failed could
// lead someone to pay again.
func (d *decider) finalise(inst string, f *facts, e history.Error, why string) status {
	e.Message = e.Message + " (" + why + ")"
	e.Next = "fail"
	park := f.exposed
	for _, fe := range f.failures {
		park = park || fe.MaybeApplied
	}
	if park {
		e.Next, e.MaybeApplied = "park", true
		e.Message += "; an earlier attempt may have taken effect"
	}
	d.emit(history.StepFailed, inst, f.lastAttempt, history.FailedPayload{Error: e})
	if e.Next == "park" {
		return parked
	}
	return failed
}

func (d *decider) approvalProgress(s *wd.Step, inst string, f *facts) status {
	if f.approval != nil {
		d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: map[string]any{
			"decision": f.approval.Decision, "decided_by": f.approval.DecidedBy,
		}})
		return completed
	}
	lastReq := f.approvalReqAt[len(f.approvalReqAt)-1]
	timedOut := false
	for _, t := range f.timerFired {
		if t.kind == "approval_timeout" && t.seq > lastReq {
			timedOut = true
		}
	}
	if !timedOut {
		return running
	}
	timeout, onTimeout := d.approvalTimeout(s)
	switch on := onTimeout; {
	case on == "fail":
		d.fail(inst, "timeout", fmt.Errorf("approval timed out after %s", timeout))
		return failed
	case strings.HasPrefix(on, "escalate:") && len(f.approvalReqs) == 1:
		p := f.approvalReqs[0]
		p.Role = strings.TrimPrefix(on, "escalate:")
		p.Count = 1
		if len(p.Levels) > 0 {
			p.Levels = []history.ApprovalLevel{{Role: p.Role, Count: 1}}
		}
		p.Escalated = true
		dur, _ := wd.ParseDuration(timeout)
		p.TimeoutAt = history.FormatTime(d.now.Add(dur))
		d.emit(history.ApprovalRequested, inst, 0, p)
		return running
	}
	d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: map[string]any{"decision": "rejected", "reason": "timeout"}})
	return completed
}

// snapshot is an approval policy as the run started with it.
type snapshot struct {
	version int
	doc     *policy.Policy
}

// applyPolicy routes an approval by its policy: the first rule matching the
// subject sets the levels, step-up and constraints.
func (d *decider) applyPolicy(name string, subject any, p *history.ApprovalRequestedPayload) error {
	ps, ok := d.policies[name]
	if !ok {
		return fmt.Errorf("approval policy %q was not active when the run started", name)
	}
	rule, err := ps.doc.Match(subject)
	if err != nil {
		return fmt.Errorf("approval policy %q: %w", name, err)
	}
	for _, l := range rule.Normalised() {
		p.Levels = append(p.Levels, history.ApprovalLevel{Role: l.Role, Count: l.Count})
	}
	p.Role, p.Count = p.Levels[0].Role, p.Levels[0].Count
	p.PolicyVersion, p.StepUp = ps.version, rule.StepUp
	p.Constraints = &history.ApprovalConstraints{ForbidSelfApproval: ps.doc.Constraints.SelfApprovalForbidden(), DistinctApprovers: ps.doc.Constraints.Distinct(),
		ForbidSoleApprover: ps.doc.Constraints.SoleApproverForbidden()}
	return nil
}

// approvalTimeout is the step's timeout and on_timeout, or its policy's
// where the step sets none.
func (d *decider) approvalTimeout(s *wd.Step) (timeout, onTimeout string) {
	timeout, onTimeout = s.Approval.Timeout, s.Approval.OnTimeout
	if ps, ok := d.policies[s.Approval.Policy]; ok && s.Approval.Policy != "" {
		if timeout == "" {
			timeout = ps.doc.Timeout
		}
		if onTimeout == "" {
			onTimeout = ps.doc.OnTimeout
		}
	}
	return timeout, onTimeout
}

func (d *decider) branchProgress(sc scope, s *wd.Step, inst string, f *facts, start bool) status {
	path := *f.control.Path
	var steps []*wd.Step
	switch path {
	case "":
		d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: map[string]any{"path": nil, "steps": map[string]any{}}})
		return completed
	case "default":
		steps = s.Branch.Default.Steps
	default:
		for _, p := range s.Branch.Paths {
			if p.Name == path {
				steps = p.Steps
			}
		}
	}
	child := scope{prefix: sc.prefix, steps: steps, iter: sc.iter}
	done, failedChild, why := d.scope(child, start)
	if !done {
		if d.stopping && !d.busy(child) {
			return pending // see stalled
		}
		return running
	}
	if failedChild {
		d.failChild(inst, why)
		return failed
	}
	d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: map[string]any{"path": path, "steps": d.outputs(child)}})
	return completed
}

func (d *decider) foreachProgress(sc scope, s *wd.Step, inst string, f *facts, start bool) status {
	items, err := d.items(s, d.activation(sc, nil))
	if err != nil || len(items) != *f.control.Count {
		d.failChild(inst, &history.Error{Kind: "expression", Message: fmt.Sprintf("foreach items changed or failed: %v", err)})
		return failed
	}
	limit := s.Foreach.MaxConcurrency
	if limit <= 0 {
		limit = 10
	}
	active, allDone, anyFailed := 0, true, false
	var why *history.Error
	for i, it := range items {
		child := scope{prefix: fmt.Sprintf("%s%s[%d].", sc.prefix, s.ID, i), steps: s.Foreach.Steps, iter: &iteration{item: it, index: i, parent: sc.iter}}
		begunIter := d.iterationBegun(child)
		canStartIter := start && !anyFailed && (begunIter || active < limit)
		if !begunIter && !canStartIter {
			allDone = false
			continue
		}
		done, failedIter, w := d.scope(child, canStartIter)
		if failedIter {
			anyFailed = true
			if why == nil {
				why = w
			}
		}
		if !done {
			allDone = false
			active++
		} else if !d.iterationBegun(child) {
			allDone = false
		}
	}
	busy := func() bool {
		for i, it := range items {
			if d.busy(scope{prefix: fmt.Sprintf("%s%s[%d].", sc.prefix, s.ID, i), steps: s.Foreach.Steps, iter: &iteration{item: it, index: i, parent: sc.iter}}) {
				return true
			}
		}
		return false
	}
	if anyFailed {
		// Nothing more starts in any iteration: as in a failing scope.
		if d.whileStopping(busy) {
			return running
		}
		d.failChild(inst, why)
		return failed
	}
	if !allDone {
		if d.stopping && !busy() {
			return pending // see stalled
		}
		return running
	}
	outs := make([]any, len(items))
	for i := range items {
		outs[i] = d.outputs(scope{prefix: fmt.Sprintf("%s%s[%d].", sc.prefix, s.ID, i), steps: s.Foreach.Steps})
	}
	d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: outs})
	return completed
}

// parallelProgress runs a parallel step's branches side by side (spec 3.2).
// With join "all" it completes when every branch has, and fails like a
// foreach once a branch fails and the others' in-flight steps settle. With
// join "any" the first branch to complete wins (definition order breaks a
// tie within one decision); the others are cancelled and their committed
// effects compensated. It fails only if every branch fails.
func (d *decider) parallelProgress(sc scope, s *wd.Step, inst string, f *facts, start bool) status {
	cfg := s.Parallel
	joinAny := cfg.Join == "any"
	if joinAny && f.winner != "" {
		return d.parallelSettle(sc, s, inst, f.winner)
	}
	limit := cfg.MaxConcurrency
	if limit <= 0 {
		limit = len(cfg.Branches)
	}
	active, allDone, failures := 0, true, 0
	var why *history.Error
	for _, b := range cfg.Branches {
		child := scope{prefix: sc.prefix, steps: b.Steps, iter: sc.iter}
		begunB := d.iterationBegun(child)
		canStartB := start && (joinAny || failures == 0) && (begunB || active < limit)
		if !begunB && !canStartB {
			allDone = false
			continue
		}
		done, failedB, w := d.scope(child, canStartB)
		switch {
		case !done:
			allDone = false
			active++
		case !d.iterationBegun(child):
			allDone = false
		case failedB:
			failures++
			if why == nil {
				why = w
			}
		case joinAny && start:
			name := b.Name
			d.emit(history.StepStarted, inst, 0, history.ControlStartedPayload{Winner: &name})
			return d.parallelSettle(sc, s, inst, name)
		}
	}
	busy := func() bool {
		for _, b := range cfg.Branches {
			if d.busy(scope{prefix: sc.prefix, steps: b.Steps, iter: sc.iter}) {
				return true
			}
		}
		return false
	}
	switch {
	case joinAny && failures == len(cfg.Branches):
		d.failChild(inst, why)
		return failed
	case joinAny:
		if d.stopping && !busy() {
			return pending // see stalled
		}
		return running
	case failures > 0:
		// Nothing more starts in any branch: as in a failing scope.
		if d.whileStopping(busy) {
			return running
		}
		d.failChild(inst, why)
		return failed
	case !allDone:
		if d.stopping && !busy() {
			return pending // see stalled
		}
		return running
	}
	out := map[string]any{}
	for _, b := range cfg.Branches {
		out[b.Name] = d.outputs(scope{prefix: sc.prefix, steps: b.Steps})
	}
	d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: out})
	return completed
}

// parallelSettle finishes a join "any" parallel step once winner is known:
// it cancels the losing branches' unfinished steps, waits for writes already
// under way, compensates the losers' completed steps (newest first), then
// completes with the winner's outputs.
func (d *decider) parallelSettle(sc scope, s *wd.Step, inst, winner string) status {
	var losers []string
	waiting := false
	for _, li := range append([]string(nil), d.order...) {
		if !d.inLosingBranch(li, sc.prefix, s, winner) {
			continue
		}
		lf := d.facts[li]
		_, id := history.SplitInstance(li)
		if lf.completed {
			if d.def.Step(id).Compensate != nil {
				losers = append(losers, li)
			}
			continue
		}
		if lf.skipped || lf.finalFailure != nil {
			continue
		}
		if !lf.cancelled {
			if !d.begun(d.def.Step(id), lf) {
				continue
			}
			d.emit(history.StepCancelled, li, 0, map[string]any{"reason": "parallel " + inst + ": branch " + winner + " finished first"})
		}
		if d.cancelledPending(li, lf) {
			waiting = true
		}
	}
	if waiting {
		return running
	}
	sort.SliceStable(losers, func(i, j int) bool { return d.complSeq[losers[i]] > d.complSeq[losers[j]] })
	if !d.compensations(losers) {
		return running
	}
	var steps []*wd.Step
	for _, b := range s.Parallel.Branches {
		if b.Name == winner {
			steps = b.Steps
		}
	}
	d.emit(history.StepCompleted, inst, 0, history.CompletedPayload{Output: map[string]any{
		winner: d.outputs(scope{prefix: sc.prefix, steps: steps}),
	}})
	return completed
}

// waitsForChild reports whether a subflow step that waits for its child
// run has not yet heard how the child ended.
func waitsForChild(f *facts) bool {
	p, ok := f.scheduled[1]
	return ok && p.Kind == history.KindSubflow && p.Subflow != nil && p.Subflow.Wait && f.signal == nil && !f.completed && f.finalFailure == nil
}

// cancelledPending reports whether a cancelled step may still take effect:
// a write whose intent was recorded and whose outcome is not yet known, or
// one parked for an operator. A write that an earlier attempt may have
// applied, with nothing now under way to find out (it was waiting for a
// retry, or its last attempt has just failed), is not forgotten: decide
// schedules an attempt that only settles it, or parks the step when its
// retries are spent, and waits.
func (d *decider) cancelledPending(inst string, f *facts) bool {
	if f.completed || f.finalFailure != nil {
		return false
	}
	n := f.lastAttempt
	p, ok := f.scheduled[n]
	if !ok || p.Kind != history.KindTask {
		return false
	}
	e, reported := f.failures[n]
	switch {
	case !reported && (f.intents[n] || p.Settle):
		return true // under way, or settling: a worker will report
	case reported && e.Next == "park":
		return true // an operator will
	case !f.exposed:
		return false // nothing of it reached a provider, or that is settled
	}
	_, id := history.SplitInstance(inst)
	s := d.def.Step(id)
	if s == nil {
		return false
	}
	if !reported {
		// Its last attempt was withdrawn before it started: this one
		// takes its place, at once.
		d.schedule(inst, f, d.now, true)
		return true
	}
	st := d.nextAttempt(s, inst, f, e, true, true)
	return st == running || st == parked
}

// unsettled reports whether a run that is failing must still wait: for a
// task with a worker or still to be claimed, for a step parked for an
// operator, or for a cancelled step whose write may still take effect.
// Ending the run before then would leave money that moved unaccounted for.
func (d *decider) unsettled() bool {
	for _, inst := range append([]string(nil), d.order...) {
		f := d.facts[inst]
		if f.completed || f.finalFailure != nil {
			continue
		}
		n := f.lastAttempt
		if p, ok := f.scheduled[n]; !ok || p.Kind != history.KindTask {
			continue
		}
		if f.cancelled {
			if d.cancelledPending(inst, f) {
				return true
			}
			continue
		}
		if e, reported := f.failures[n]; !reported || e.Next == "park" {
			return true
		}
	}
	return false
}

// inLosingBranch reports whether instance li lives inside a branch other
// than winner of the parallel step p, whose instances have prefix prefix.
func (d *decider) inLosingBranch(li, prefix string, p *wd.Step, winner string) bool {
	if strings.HasPrefix(li, history.CompensationPrefix) {
		return false
	}
	lp, id := history.SplitInstance(li)
	if !strings.HasPrefix(lp, prefix) {
		return false
	}
	cur := id
	for par := d.def.Parent(cur); par != nil; cur, par = par.ID, d.def.Parent(par.ID) {
		if par.ID != p.ID {
			continue
		}
		for _, b := range p.Parallel.Branches {
			for _, bs := range b.Steps {
				if bs.ID == cur {
					return b.Name != winner
				}
			}
		}
		return false // in the parallel step's own on_error flow
	}
	return false
}

// busy reports whether a scope has a step in flight (running or parked).
// A failing control step waits only for those: steps that have not started
// never will.
//
// Stalled: where decide is stopping, a branch, foreach or parallel step
// with steps left to start and none in flight will never finish. It
// reports pending, as a step that has not started does, so the failing
// scope around it does not wait for it for ever.
func (d *decider) busy(sc scope) bool {
	for _, s := range sc.steps {
		if st := d.status(sc, s, false); st == running || st == parked {
			return true
		}
	}
	return false
}

func (d *decider) iterationBegun(child scope) bool {
	for _, s := range child.steps {
		if f, ok := d.facts[child.prefix+s.ID]; ok && (d.begun(s, f) || f.completed || f.skipped) {
			return true
		}
	}
	return false
}

func (d *decider) failChild(inst string, why *history.Error) {
	msg := "a nested step failed"
	if why != nil {
		msg = why.Message
	}
	d.emit(history.StepFailed, inst, 0, history.FailedPayload{Error: history.Error{Kind: "child_failed", Message: msg, Next: "fail"}})
}

// onError runs a failed step's on_error flow, if it has one.
func (d *decider) onError(sc scope, s *wd.Step, inst string, start bool) status {
	if s.OnError == nil {
		return failed
	}
	child := scope{prefix: sc.prefix, steps: s.OnError.Steps, iter: sc.iter}
	done, failedChild, _ := d.scope(child, start)
	switch {
	case !done:
		if d.stopping && !d.busy(child) {
			return failed // stalled: the flow will not finish, so nothing handled the failure
		}
		return running
	case failedChild:
		return failed
	}
	return handled
}

// whileStopping runs fn as decide does for a failing scope: retries that
// are due are given up or settled, not waited for (taskProgress).
func (d *decider) whileStopping(fn func() bool) bool {
	was := d.stopping
	d.stopping = true
	defer func() { d.stopping = was }()
	return fn()
}

// outputs collects the outputs of a scope's settled steps, keyed by step id.
// outputs collects a scope's results by step id: completed steps' outputs
// and, for a failed step whose on_error flow handled it, that flow's
// outputs (so a foreach iteration reports what went wrong, not nothing).
func (d *decider) outputs(sc scope) map[string]any {
	out := map[string]any{}
	for _, s := range sc.steps {
		f, ok := d.facts[sc.prefix+s.ID]
		if !ok {
			continue
		}
		if f.completed {
			out[s.Key()] = f.output
		} else if f.finalFailure != nil && s.OnError != nil {
			for k, v := range d.outputs(scope{prefix: sc.prefix, steps: s.OnError.Steps}) {
				out[k] = v
			}
		}
	}
	return out
}

// compensate runs compensating actions for completed steps in reverse
// completion order (spec 4.7), then fails the run.
func (d *decider) compensate(why *history.Error) {
	if why == nil {
		why = &history.Error{Kind: "failed", Message: "run failed", Next: "fail"}
	}
	if _, done := d.reverse(); done {
		d.emit(history.RunFailed, "", 0, history.RunFailedPayload{Error: *why})
	}
}

// cancelRun ends a run a person cancelled with its effects reversed: it
// withdraws the steps that have not finished, waits for writes already
// under way (they may complete, and are then reversed too) and for the
// child runs it was waiting on (the runtime cancels them, reversing them
// too, when their subflow step is withdrawn), runs the compensations as a
// failure does, then cancels the run.
func (d *decider) cancelRun() {
	waiting := false
	for _, inst := range append([]string(nil), d.order...) {
		f := d.facts[inst]
		if strings.HasPrefix(inst, history.CompensationPrefix) || f.completed || f.skipped || f.finalFailure != nil {
			continue
		}
		_, id := history.SplitInstance(inst)
		if s := d.def.Step(id); !f.cancelled && s != nil && d.begun(s, f) {
			d.emit(history.StepCancelled, inst, 0, map[string]any{"reason": "run cancelled by " + d.cancel.By})
		}
		if d.cancelledPending(inst, f) || waitsForChild(f) {
			waiting = true
		}
	}
	if waiting {
		return
	}
	if todo, done := d.reverse(); done {
		d.emit(history.RunCancelled, "", 0, history.CancelPayload{By: d.cancel.By, Reversed: todo})
	}
}

// reverse runs the compensations of completed steps, newest first, and
// reports them and whether they have all completed.
func (d *decider) reverse() ([]string, bool) {
	var todo []string
	for _, inst := range d.order {
		if strings.HasPrefix(inst, history.CompensationPrefix) {
			continue
		}
		_, id := history.SplitInstance(inst)
		s := d.def.Step(id)
		if s != nil && s.Compensate != nil && d.facts[inst].completed {
			todo = append(todo, inst)
		}
	}
	sort.SliceStable(todo, func(i, j int) bool { return d.complSeq[todo[i]] > d.complSeq[todo[j]] })
	if len(todo) > 0 && !d.compDone {
		if !d.compStarted {
			d.emit(history.CompensationStarted, "", 0, map[string]any{"steps": todo})
		}
		if !d.compensations(todo) {
			return todo, false
		}
		d.emit(history.CompensationCompleted, "", 0, map[string]any{})
	}
	return todo, true
}

// compensations runs the compensating actions for insts, one at a time in
// the order given, and reports whether all of them have completed. Actions
// already completed (for example a losing parallel branch's, compensated
// before the run failed) are not run again.
func (d *decider) compensations(insts []string) bool {
	for _, inst := range insts {
		cinst := history.CompensationPrefix + inst
		f := d.f(cinst)
		if f.completed {
			continue
		}
		if f.finalFailure != nil {
			return false // parked for an operator
		}
		_, id := history.SplitInstance(inst)
		s := d.def.Step(id)
		if len(f.scheduled) == 0 {
			in, kept, err := engine.ResolveKeeping(s.Compensate.Input, d.activationFor(inst))
			if err != nil {
				d.fail(cinst, "expression", err)
				return false
			}
			d.emit(history.StepScheduled, cinst, 1, history.ScheduledPayload{
				// The connection the step itself used: the account its effect is on.
				Kind: history.KindTask, Queue: "connector", Connector: s.Connector, Action: s.Compensate.Action, Connection: s.Connection,
				Input: in, SecretPaths: kept, KeyStep: cinst, Compensates: inst, AvailableAt: history.FormatTime(d.now),
			})
			return false
		}
		if d.taskProgress(s, cinst, f, true) != completed {
			return false // running, retrying, or parked: compensation waits
		}
	}
	return true
}

// activationFor builds the activation for the scope an instance lives in.
func (d *decider) activationFor(inst string) map[string]any {
	prefix, _ := history.SplitInstance(inst)
	return d.activation(scope{prefix: prefix}, nil)
}

// activation builds the expression variables visible in a scope: outputs of
// settled steps in this scope and its ancestors (inner iterations win).
func (d *decider) activation(sc scope, _ map[string]any) map[string]any {
	steps := map[string]any{}
	depth := map[string]int{}
	for _, inst := range d.order {
		if strings.HasPrefix(inst, history.CompensationPrefix) {
			continue
		}
		f := d.facts[inst]
		p, id := history.SplitInstance(inst)
		if !strings.HasPrefix(sc.prefix, p) {
			continue
		}
		if prev, ok := depth[id]; ok && prev > len(p) {
			continue
		}
		switch {
		case f.completed:
			steps[id] = map[string]any{"output": f.output}
		case f.finalFailure != nil:
			steps[id] = map[string]any{"error": map[string]any{"kind": f.finalFailure.Kind, "message": f.finalFailure.Message}}
		default:
			continue
		}
		depth[id] = len(p)
	}
	act := map[string]any{
		"trigger": d.trigger,
		"steps":   steps,
		"run":     d.runRoot(sc),
		"env":     d.env,
		"saved":   d.saved,
	}
	if sc.iter != nil {
		act["item"] = sc.iter.item
		act["index"] = int64(sc.iter.index)
	}
	return act
}

func (d *decider) items(s *wd.Step, act map[string]any) ([]any, error) {
	v, err := engine.Eval(s.Foreach.Items, act)
	if err != nil {
		return nil, err
	}
	items, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("foreach items must be a list, got %T", v)
	}
	max := s.Foreach.MaxItems
	if max <= 0 {
		max = 10_000
	}
	if len(items) > max {
		return nil, fmt.Errorf("foreach has %d items, more than max_items %d", len(items), max)
	}
	return items, nil
}

func (d *decider) waitUntil(s *wd.Step, act map[string]any) (time.Time, error) {
	if s.Wait.Duration != "" {
		dur, err := wd.ParseDuration(s.Wait.Duration)
		return d.now.Add(dur), err
	}
	v, err := engine.Eval(s.Wait.Until, act)
	if err != nil {
		return time.Time{}, err
	}
	str, ok := v.(string)
	if !ok {
		return time.Time{}, fmt.Errorf("wait.until must be an RFC 3339 timestamp, got %T", v)
	}
	return time.Parse(time.RFC3339Nano, str)
}

func (d *decider) taskPayload(s *wd.Step, inst string, act map[string]any) (history.ScheduledPayload, error) {
	p := history.ScheduledPayload{Kind: history.KindTask, Queue: s.Queue(), KeyStep: inst}
	// The expressions left for the worker are recorded by place
	// (SecretPaths): a value that only reads like one is never evaluated.
	var err error
	switch s.Type {
	case "connector":
		p.Connector, p.Action, p.Connection = s.Connector, s.Action, s.Connection
		p.Input, p.SecretPaths, err = engine.ResolveKeeping(orEmpty(s.Input), act)
		if err == nil && s.Capability != nil {
			p.Input, p.SecretPaths, p.Capability, err = capabilityInput(s, p.Input, p.SecretPaths, act)
		}
	case "http":
		p.Input, p.SecretPaths, err = engine.ResolveKeeping(httpConfig(s.HTTP), act)
	case "ai":
		// The question as it leaves: the prompt (an expression is
		// evaluated) and the input. The worker masks personal data in both
		// and reads the rest of the step from the definition.
		var prompt, in any
		var keptPrompt, keptIn []string
		if s.AI != nil {
			prompt, keptPrompt, err = engine.ResolveKeeping(s.AI.Prompt, act)
		}
		if err == nil {
			in, keptIn, err = engine.ResolveKeeping(orEmpty(s.Input), act)
		}
		p.Input = map[string]any{"prompt": prompt, "input": in}
		p.SecretPaths = append(under("/input", keptIn), under("/prompt", keptPrompt)...)
	default:
		p.Input, p.SecretPaths, err = engine.ResolveKeeping(orEmpty(s.Input), act)
	}
	if err != nil {
		return p, err
	}
	if s.Effect != nil && s.Effect.IdempotencySeed != "" {
		v, err := engine.Eval(s.Effect.IdempotencySeed, act)
		if err != nil {
			return p, err
		}
		p.Seed = stringify(v)
		p.KeyStep = s.ID // a business seed identifies the item; keep the key stable across runs
	}
	return p, nil
}

// capabilityInput maps an expanded step's capability input to its
// action's input through the rail's mapping, which may read the outputs
// of the composite's earlier steps. kept is where the capability input
// holds secret expressions; the places the mapping carried them to are
// returned with the action's input.
func capabilityInput(s *wd.Step, in any, kept []string, act map[string]any) (any, []string, *history.CapabilityScheduled, error) {
	all, _ := act["steps"].(map[string]any)
	steps := map[string]any{}
	for name, id := range s.Capability.Steps {
		if v, ok := all[id]; ok {
			steps[name] = v
		}
	}
	out, err := capability.ResolveMapping(s.Capability.Input, in, nil, steps)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%s input: %w", s.Capability.Uses, err)
	}
	cs := &history.CapabilityScheduled{Uses: s.Capability.Uses, Input: in}
	if len(steps) > 0 {
		cs.Steps = steps
	}
	return out, mappedSecretPaths(s.Capability.Input, in, kept, steps, out), cs, nil
}

func orEmpty(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func (d *decider) runID() string {
	return d.started.Run.ID
}

func stringify(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	}
	b, _ := json.Marshal(v)
	return string(b)
}

type retry struct {
	max         int
	exponential bool
	initial     time.Duration
	maxDelay    time.Duration
	maxDuration time.Duration
}

// Defaults when a step declares no retry policy.
var defaultRetry = retry{max: 3, exponential: true, initial: 2 * time.Second, maxDelay: 5 * time.Minute}

func retryPolicy(s *wd.Step) retry {
	if s.Retry == nil {
		if s.Type == "code" {
			return retry{}
		}
		return defaultRetry
	}
	r := retry{max: s.Retry.Max, exponential: s.Retry.Backoff != "fixed", initial: defaultRetry.initial, maxDelay: defaultRetry.maxDelay}
	if d, err := wd.ParseDuration(s.Retry.Initial); err == nil {
		r.initial = d
	}
	if d, err := wd.ParseDuration(s.Retry.MaxDelay); err == nil {
		r.maxDelay = d
	}
	if d, err := wd.ParseDuration(s.Retry.MaxDuration); err == nil {
		r.maxDuration = d
	}
	return r
}

// backoff is the delay before attempt n+1. Jitter (up to 20%) is derived from
// the run, step, and attempt, so replays compute the same delay (spec 4.5).
func backoff(r retry, n int, runID, inst string) time.Duration {
	d := r.initial
	if r.exponential {
		d = time.Duration(float64(r.initial) * math.Pow(2, float64(n-1)))
	}
	if r.maxDelay > 0 && d > r.maxDelay {
		d = r.maxDelay
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(runID + "\x00" + inst + "\x00" + strconv.Itoa(n)))
	jitter := time.Duration(float64(d) * 0.2 * float64(h.Sum64()%1000) / 1000)
	return (d + jitter).Truncate(time.Millisecond)
}

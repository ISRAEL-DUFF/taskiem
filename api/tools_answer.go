package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A tool's answer (made tools §7): drawn by the API when it is asked for,
// over the completed run's outputs only (and a list's item), never in the
// run. Outputs are opened, an output declared x-pii is masked whatever its
// name, and every word shown is masked as messages are. Amounts are given
// in kobo for the screen to draw as naira.

// madeAnswer is a run's answer as data.
type madeAnswer struct {
	// Status is the run's: running, waiting, queued, completed, failed,
	// cancelled.
	Status string `json:"status"`
	// Type is text, card or list for a tool's answer; outcome when the run
	// has none (it is not a tool, has no answer, or has not completed).
	Type    string       `json:"type"`
	Tool    string       `json:"tool,omitempty"`
	Text    string       `json:"text,omitempty"`
	Title   string       `json:"title,omitempty"`
	Ref     string       `json:"ref,omitempty"`
	State   *answerState `json:"state,omitempty"`
	Lines   []answerLine `json:"lines,omitempty"`
	Amount  *int64       `json:"amount_kobo,omitempty"`
	Buttons []answerBtn  `json:"buttons,omitempty"`
	Rows    []answerRow  `json:"rows,omitempty"`
	Empty   string       `json:"empty,omitempty"`
	// Note is, for the business alone, why a customer is not shown this
	// answer, or why it is a plain card and not the screen it was made as.
	Note string `json:"note,omitempty"`
	// Why a failed run failed, in plain words.
	Error string `json:"error,omitempty"`
	// WaitingFor is who a run on its way waits for (made tools §7, "Waiting
	// for Ada to approve"): an open approval's approvers, an open form's
	// recipient, in names or roles only.
	WaitingFor []answerWait `json:"waiting_for,omitempty"`
	// Held is why a customer is not shown what the run answered (it asks
	// for a secret), for the business; Did, that the run may have changed
	// something. Text then says what a customer may know.
	Held string `json:"-"`
	Did  bool   `json:"-"`
	// The screens of wd/screens.go, a photo over it and the longer answer
	// it opens to: for a place that says it draws them (drawsScreens); any
	// other is given the answer's plain card (plain).
	Steps    []wd.DrawnStep    `json:"steps,omitempty"`
	People   []wd.DrawnPerson  `json:"people,omitempty"`
	Progress *wd.DrawnProgress `json:"progress,omitempty"`
	Tiles    []wd.DrawnTile    `json:"tiles,omitempty"`
	Picture  *answerPicture    `json:"photo,omitempty"`
	Full     *madeFull         `json:"full,omitempty"`
	// Photo is where the photo is, which only Taskiem is to know; left,
	// what was left out of the answer, for the business; name, audience and
	// env, whose tool it was and where its run was.
	Photo               *wd.DrawnPhoto `json:"-"`
	left                []string
	name, audience, env string
}

// madeFull is a longer answer. Held is why a customer is not shown it.
type madeFull struct {
	Title    string       `json:"title"`
	Sub      string       `json:"sub,omitempty"`
	Sections []madeAnswer `json:"sections"`
	Held     string       `json:"-"`
}

// answerWait is one step a run waits on, and who it waits for.
type answerWait struct {
	// Kind is approval or form.
	Kind string `json:"kind"`
	// Who in words: "Ada", "you", "an owner", "someone with the role
	// manager", "the cashiers", "Bayo Stores".
	Who string `json:"who"`
	// You: it waits for the person asking (a form put to them, or an
	// approval only they can give).
	You bool `json:"you,omitempty"`
	// Request is a form put to the person asking: its id, to open under To
	// fill in.
	Request string `json:"request,omitempty"`
}

// The answer's parts, drawn by wd.DrawAnswer (as wd-test/v1 draws them).
type (
	answerState = wd.DrawnState
	answerLine  = wd.DrawnLine
	answerBtn   = wd.DrawnButton
	answerRow   = wd.DrawnRow
)

// runAnswer is GET /v1/runs/{run}/answer: the answer of a tool's run, for
// whoever may read runs or started it.
func (s *Server) runAnswer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "run"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	p := principalFrom(r.Context())
	draw := s.answerOf
	if drawsScreens(r) {
		draw = s.answerScreens
	}
	a, err := draw(r.Context(), p.TenantID, id, p.readsAnswer, buttonRows)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if stillGoing(a.Status) {
		viewer := uuid.Nil
		if p.EndUser == nil {
			viewer = p.UserID
		}
		if a.WaitingFor, err = s.waitingFor(r.Context(), p.TenantID, id, viewer); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, a)
}

// readsAnswer is whether p may see the answer of a run someone started.
func (p *Principal) readsAnswer(startedBy, env string) bool {
	// An environment-scoped key reads only its environment's runs.
	if p.Environment != "" && env != p.Environment {
		return false
	}
	return p.Can(PermRunRead) || startedBy == p.Actor()
}

// answerOf draws run id's answer as its plain card; may says whether the asker may see the
// run (by who started it). rows is how many of a list's first rows get
// their buttons (none past them: they are pressed from a narrower list).
func (s *Server) answerOf(ctx context.Context, tenant, id uuid.UUID, may func(startedBy, env string) bool, rows int) (madeAnswer, error) {
	a, err := s.answerAs(ctx, tenant, id, may, rows, false)
	a.plain()
	return a, err
}

// answerAs draws run id's answer for a member, or for a customer (made
// tools §11): only the outputs the workflow marks public are drawn (the
// rest dropped before the answer's expressions see them, not masked),
// its buttons open only customers' tools, and a failure is not said in
// the business's words.
func (s *Server) answerAs(ctx context.Context, tenant, id uuid.UUID, may func(startedBy, env string) bool, rows int, customer bool) (madeAnswer, error) {
	var a madeAnswer
	var wf uuid.UUID
	var version int
	var startedBy *string
	var env string
	var def, care []byte
	var outputs map[string]any
	err := db0(ctx, s, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT r.workflow_id, r.version, r.status, r.started_by, r.environment, wv.definition, wv.tool_care FROM runs r
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version WHERE r.id = $1`, id).
			Scan(&wf, &version, &a.Status, &startedBy, &env, &def, &care); err != nil {
			return err
		}
		if !may(strOr(startedBy), env) {
			return pgx.ErrNoRows
		}
		if a.Status != "completed" {
			return nil
		}
		var payload []byte
		err := tx.QueryRow(ctx, `SELECT payload FROM run_events WHERE run_id = $1 AND type = $2 ORDER BY seq DESC LIMIT 1`, id, history.RunCompleted).Scan(&payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var done history.RunCompletedPayload
		_ = json.Unmarshal(payload, &done)
		// Personal data the run sealed is never opened for an answer: it
		// shows masked, and the full value only to whoever may open the run.
		outputs, _ = maskEnvelopes(any(done.Outputs)).(map[string]any)
		return nil
	})
	if err != nil {
		return a, err
	}
	a.Type = "outcome"
	if a.Status == "failed" && !customer {
		a.Error = maskWords(s.runFailureText(ctx, tenant, id))
	}
	d, err := s.definitionFor(wf, version, def)
	if err != nil || d.Tool == nil {
		return a, nil //nolint:nilerr // a run of no tool answers with its outcome
	}
	if !customer {
		// A customer is not told the business's own words for its tools.
		a.Tool = d.Tool.Command
	}
	if a.Status != "completed" || d.Tool.Answer == nil {
		return a, nil
	}
	if outputs == nil {
		outputs = map[string]any{}
	}
	audience := wd.ToolForMembers
	if customer {
		outputs = wd.PublicOutputs(d, outputs)
		audience = wd.ToolForCustomers
	}
	all := outputs
	maskDeclared(d, outputs)
	drawAnswer(&a, d.Tool.Answer, outputs)
	a.Title = cmp.Or(a.Title, screenTitle(d))
	a.name, a.audience, a.env = d.Tool.Name, d.Tool.Audience(), env
	if !customer {
		if a.Note, err = s.notShownNote(ctx, tenant, d, all, a.Note); err != nil {
			return a, err
		}
	}
	if customer {
		if screenAnswer(&a); a.Held != "" {
			a = madeAnswer{Status: a.Status, Type: "text", Held: a.Held, Did: changesThings(care)}
			a.Text = answerHeldWords
			if a.Did {
				a.Text = answerHeldDoneWords
			}
			s.tellHeld(ctx, tenant, wf, id, version, d, a.Held)
			return a, nil
		}
		if f := a.Full; f != nil {
			if f.Title = cmp.Or(f.Title, a.Title, d.Tool.Name); f.Held != "" {
				s.tellHeld(ctx, tenant, wf, id, version, d, f.Held)
			}
		}
	}
	if err := s.mintAnswerButtons(ctx, tenant, env, id, &a, rows, audience); err != nil {
		return a, err
	}
	return a, nil
}

// maskDeclared masks the outputs declared personal data whatever their
// names: a phone or an account to its last four, anything else hidden.
func maskDeclared(d *wd.Definition, outputs map[string]any) {
	for _, o := range d.Outputs {
		if o.PII == "" {
			continue
		}
		if v, ok := outputs[o.Name]; ok {
			outputs[o.Name] = maskValue(v)
		}
	}
}

func maskValue(v any) any {
	s, ok := v.(string)
	if !ok {
		if v == nil {
			return nil
		}
		return "•••"
	}
	r := []rune(s)
	if len(r) > 6 {
		return "••" + string(r[len(r)-4:])
	}
	return "•••"
}

// drawAnswer fills a from the tool's answer over outputs (wd.DrawAnswer),
// its words masked as messages are.
func drawAnswer(a *madeAnswer, ans *wd.Answer, outputs map[string]any) {
	a.drawn(wd.DrawAnswer(ans, outputs, maskWords))
}

func (a *madeAnswer) drawn(d wd.DrawnAnswer) {
	a.Type, a.Text, a.Title, a.Ref, a.State, a.Lines = d.Type, d.Text, d.Title, d.Ref, d.State, d.Lines
	a.Amount, a.Buttons, a.Rows, a.Empty = d.Amount, d.Buttons, d.Rows, d.Empty
	a.Steps, a.People, a.Progress, a.Tiles, a.Note = d.Steps, d.People, d.Progress, d.Tiles, ""
	if d.Why != "" {
		a.Note = "Shown as a plain card: " + d.Why + "."
	}
	a.Photo, a.left = d.Photo, d.Left
	if d.Full == nil {
		return
	}
	a.Full = &madeFull{Title: d.Full.Title, Sub: d.Full.Sub}
	for _, x := range d.Full.Sections {
		part := madeAnswer{Status: a.Status}
		part.drawn(x)
		a.Full.Sections = append(a.Full.Sections, part)
	}
}

// plain makes a screen its plain card, for a place that does not draw it:
// its words beside the title, a row's figure on its second line, and no
// photo, longer answer or button but those that open a tool.
func (a *madeAnswer) plain() {
	opens := func(bs []answerBtn) []answerBtn {
		return slices.DeleteFunc(bs, func(b answerBtn) bool { return b.Tool == "" })
	}
	a.Photo, a.Full, a.left, a.Buttons = nil, nil, nil, opens(a.Buttons)
	for i := range a.Rows {
		a.Rows[i].Actions = opens(a.Rows[i].Actions)
	}
	d := wd.DrawnAnswer{Type: a.Type, Title: a.Title, Text: a.Text, Lines: a.Lines, Buttons: a.Buttons, Steps: a.Steps, People: a.People, Progress: a.Progress, Tiles: a.Tiles}.Plain()
	a.Type, a.Lines, a.Steps, a.People, a.Progress, a.Tiles = d.Type, d.Lines, nil, nil, nil, nil
	if a.Type == "card" && a.Text != "" {
		a.Ref, a.Text = cmp.Or(a.Ref, a.Text), ""
	}
	for i := range a.Rows {
		if r := &a.Rows[i]; r.Value != "" {
			r.Sub, r.Value = saidTogether(r.Sub, r.Value), ""
		}
	}
}

// screenTitle is the title of a home card, which has none of its own: the
// tool's name.
func screenTitle(d *wd.Definition) string {
	switch d.Tool.Answer.Type {
	case "text", "card", "list":
		return ""
	}
	return d.Tool.Name
}

// notShownNote is what the business is told of what a customer sees of
// this run, when that is not the answer: why it is held back, or what is
// left out of it.
func (s *Server) notShownNote(ctx context.Context, tenant uuid.UUID, d *wd.Definition, outputs map[string]any, note string) (string, error) {
	if d.Tool.Audience() != wd.ToolForCustomers {
		return note, nil
	}
	var a madeAnswer
	drawAnswer(&a, d.Tool.Answer, wd.PublicOutputs(d, outputs))
	if screenAnswer(&a); a.Held != "" {
		return "The customer was not shown this answer: " + a.Held + ".", nil
	}
	a.Title = cmp.Or(a.Title, screenTitle(d))
	p, err := s.anyParts(ctx, tenant, a)
	if err != nil {
		return "", err
	}
	_, note = drawnForApp(a, p, false)
	if f := a.Full; f != nil {
		said := len(p.notes)
		p.full(a)
		note = sentences(append([]string{note}, p.notes[said:]...)...)
	}
	return note, nil
}

func strOr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// maskEnvelopes replaces every value the run sealed as personal data with a
// mask, at any depth, without opening it.
func maskEnvelopes(v any) any {
	if pii.IsEnvelope(v) {
		return "•••"
	}
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = maskEnvelopes(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = maskEnvelopes(e)
		}
		return out
	}
	return v
}

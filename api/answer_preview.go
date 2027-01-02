package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/wd"
)

// The picture beside "What should it say back?"
// (docs/spec/workflow-app-screens.md §4): the answer being made, drawn by
// the same code that draws it for a customer, over what its last run gave
// back. With no run that fits, over made-up values, and it says so.
// Nothing is stored and nothing runs.

type answerPreview struct {
	Answer *bizapps.Answer `json:"answer,omitempty"`
	// Full is the longer answer it opens to.
	Full *bizapps.Full `json:"full,omitempty"`
	// Note is why it is a plain card, or why a customer would see nothing.
	Note string `json:"note,omitempty"`
	// RunAt is when the run its values are from started; none: made up.
	RunAt *time.Time `json:"run_at,omitempty"`
	// Parts are the names each row of its list has; Words, what the rows
	// say their state is.
	Parts []string `json:"parts,omitempty"`
	Words []string `json:"words,omitempty"`
	// Tools are the tools its buttons may open, of the same people as it is
	// for; Sites, the websites they may.
	Tools []answerTool `json:"tools,omitempty"`
	Sites []string     `json:"sites,omitempty"`
}

// answerTool is a tool as a button may open it, with the fields
// of its form a button may fill in.
type answerTool struct {
	Command string            `json:"command"`
	Name    string            `json:"name"`
	Fields  []answerToolField `json:"fields,omitempty"`
}

type answerToolField struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

// previewAnswer is POST /v1/workflows/{wf}/answer-preview.
func (s *Server) previewAnswer(w http.ResponseWriter, r *http.Request) {
	wf, err := uuid.Parse(chi.URLParam(r, "wf"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var req struct {
		Answer  *wd.Answer  `json:"answer"`
		Outputs []wd.Output `json:"outputs"`
		Name    string      `json:"name"`
		For     string      `json:"for"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	d := &wd.Definition{Outputs: req.Outputs, Tool: &wd.Tool{Name: req.Name, For: req.For, Answer: req.Answer}}
	last, at, err := s.lastOutputs(r, wf, d)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var out answerPreview
	if req.Answer == nil {
		writeJSON(w, http.StatusOK, out)
		return
	}
	if to := d.Tool.Audience(); to == wd.ToolForCustomers || to == wd.ToolForMembers {
		if out.Tools, out.Sites, err = s.buttonsOpen(r, wf, to); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	outputs := last
	if outputs == nil {
		site := ""
		if len(out.Sites) > 0 {
			site = "https://" + out.Sites[0]
		}
		outputs = sampleOutputs(d, site)
	} else {
		out.RunAt = at
		out.Parts, out.Words = listedOf(d.Tool.Answer, outputs)
	}
	if err := s.drawnAsSeen(r.Context(), principalFrom(r.Context()).TenantID, d, outputs, &out); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// previewPhoto is GET /v1/workflows/{wf}/answer-photo?src=: the photo of the
// answer being made, for the one making it; only one the business keeps in
// Taskiem or has on a website it proved.
func (s *Server) previewPhoto(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !s.limiter("answer-photo:"+p.TenantID.String(), 500*time.Millisecond, 40).Allow() {
		writeErr(w, http.StatusTooManyRequests, errAppBusy.Error())
		return
	}
	var hosts []string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		hosts, err = provedHosts(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	img, err := s.businessPhoto(r.Context(), p.TenantID, r.URL.Query().Get("src"), hosts)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeAppPhoto(w, img, "private, max-age=300")
}

// addAnswerPhoto is POST /v1/workflows/{wf}/answer-photo: a picture for a
// tool's answer, the same one each time, kept with the business's photos.
func (s *Server) addAnswerPhoto(w http.ResponseWriter, r *http.Request) {
	wf, err := uuid.Parse(chi.URLParam(r, "wf"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var one int
		return tx.QueryRow(r.Context(), `SELECT 1 FROM workflows WHERE id = $1`, wf).Scan(&one)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.storeStorefrontImage(r)
	if err != nil {
		s.failImage(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"url": m.URLs.Near(800)})
}

// buttonsOpen are the business's other tools for the same people (audience),
// each with the fields of its form, and the websites it proved: what a
// button may open.
func (s *Server) buttonsOpen(r *http.Request, wf uuid.UUID, audience string) (tools []answerTool, hosts []string, err error) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	err = s.tx(r, func(tx pgx.Tx) error {
		if hosts, err = provedHosts(ctx, tx, tenant); err != nil {
			return err
		}
		staff := audience == wd.ToolForMembers
		list := customerToolsTx
		if staff {
			list = memberToolsTx
		}
		all, err := list(ctx, tx)
		if err != nil {
			return err
		}
		for _, t := range all {
			if t.Workflow == wf {
				continue
			}
			var d *wd.Definition
			if staff {
				var def []byte
				if err := tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, t.Workflow, t.Version).Scan(&def); err != nil {
					return err
				}
				if d, err = s.definitionFor(t.Workflow, t.Version, def); err != nil {
					continue // a version that cannot be read any more
				}
			} else {
				_, d, err = s.customerDefinition(ctx, tx, tenant, t)
			}
			if !staff && notOffered(err) {
				continue
			}
			if err != nil {
				return err
			}
			tools = append(tools, answerTool{Command: t.Command, Name: t.Name, Fields: fillable(d)})
		}
		return nil
	})
	return tools, hosts, err
}

// fillable are the fields of a tool's form that hold one value, in the
// order asked.
func fillable(d *wd.Definition) []answerToolField {
	raw, _ := d.InputsSchema()
	schema, _ := raw.(map[string]any)
	props, _ := schema["properties"].(map[string]any)
	var out []answerToolField
	for _, name := range wd.SchemaOrder(schema) {
		p, _ := props[name].(map[string]any)
		if t := p["type"]; t == "array" || t == "object" {
			continue
		}
		title, _ := p["title"].(string)
		out = append(out, answerToolField{Name: name, Title: cmp.Or(title, name)})
	}
	return out
}

// drawnAsSeen draws a tool's answer as whoever it is for would see it.
func (s *Server) drawnAsSeen(ctx context.Context, tenant uuid.UUID, d *wd.Definition, outputs map[string]any, out *answerPreview) error {
	customers := d.Tool.Audience() == wd.ToolForCustomers
	if customers {
		outputs = wd.PublicOutputs(d, outputs)
	}
	a := madeAnswer{Status: "completed", audience: d.Tool.Audience()}
	drawAnswer(&a, d.Tool.Answer, outputs)
	if a.Title == "" {
		a.Title = screenTitle(d)
	}
	if customers {
		if screenAnswer(&a); a.Held != "" {
			out.Note = "Customers are not shown this: " + a.Held + "."
			return nil
		}
	} else if a.audience != wd.ToolForMembers {
		a.plain()
	}
	p, err := s.anyParts(ctx, tenant, a)
	if err != nil {
		return err
	}
	ans, note := drawnForApp(a, p, false)
	if f := a.Full; f != nil {
		if f.Title = cmp.Or(f.Title, a.Title, d.Tool.Name); f.Held != "" {
			note = sentences(note, "Its longer answer is not offered: "+f.Held+".")
		} else {
			said := len(p.notes)
			out.Full, ans.Open = p.full(a), true
			note = sentences(append([]string{note}, p.notes[said:]...)...)
		}
	}
	out.Answer, out.Note = ans, note
	return nil
}

// lastOutputs are what the workflow's last run that ended well gave back,
// masked as an answer's are, and when it started: nil when there is none,
// the person may not read runs, or it did not give back something the
// answer shows (the output is newer than the run).
func (s *Server) lastOutputs(r *http.Request, wf uuid.UUID, d *wd.Definition) (map[string]any, *time.Time, error) {
	p := principalFrom(r.Context())
	var version int
	var def, payload []byte
	var at time.Time
	found := false
	err := s.tx(r, func(tx pgx.Tx) error {
		var have bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM workflows WHERE id = $1)`, wf).Scan(&have); err != nil {
			return err
		}
		if !have {
			return pgx.ErrNoRows
		}
		if !p.Can(PermRunRead) {
			return nil
		}
		err := tx.QueryRow(r.Context(), `SELECT r.version, r.started_at, wv.definition, e.payload FROM runs r
			JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
			JOIN LATERAL (SELECT payload FROM run_events WHERE run_id = r.id AND type = $2 ORDER BY seq DESC LIMIT 1) e ON true
			WHERE r.tenant_id = $4 AND r.workflow_id = $1 AND r.status = 'completed' AND ($3 = '' OR r.environment = $3)
			ORDER BY r.started_at DESC LIMIT 1`, wf, history.RunCompleted, p.Environment, p.TenantID).Scan(&version, &at, &def, &payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		found = err == nil
		return err
	})
	if err != nil || !found || d.Tool.Answer == nil {
		return nil, nil, err
	}
	var done history.RunCompletedPayload
	_ = json.Unmarshal(payload, &done)
	outputs, _ := maskEnvelopes(any(done.Outputs)).(map[string]any)
	ran, err := s.definitionFor(wf, version, def)
	if err != nil {
		return nil, nil, nil //nolint:nilerr // a version that cannot be read any more: made-up values
	}
	for _, name := range shownOutputs(d.Tool.Answer) {
		if !slices.ContainsFunc(ran.Outputs, func(o wd.Output) bool { return o.Name == name }) {
			return nil, nil, nil
		}
	}
	if outputs == nil {
		outputs = map[string]any{}
	}
	// What the version that ran called personal stays masked, whatever the
	// draft says now.
	maskDeclared(ran, outputs)
	for _, o := range d.Outputs {
		if o.PII != "" && !slices.ContainsFunc(ran.Outputs, func(x wd.Output) bool { return x.Name == o.Name && x.PII != "" }) {
			if v, ok := outputs[o.Name]; ok {
				outputs[o.Name] = maskValue(v)
			}
		}
	}
	return outputs, &at, nil
}

var (
	outputNamed = regexp.MustCompile(`\boutputs\.([a-z][a-z0-9_]*)`)
	itemNamed   = regexp.MustCompile(`\bitem(?:\.([A-Za-z_][A-Za-z0-9_]*)|\[("(?:[^"\\]|\\.)*")\])`)
)

// rowPart is the part of a list's row a value reads, "" for none.
func rowPart(v string) string {
	m := itemNamed.FindStringSubmatch(v)
	if m == nil {
		return ""
	}
	if m[2] == "" {
		return m[1]
	}
	var name string
	_ = json.Unmarshal([]byte(m[2]), &name)
	return name
}

// shownOutputs are the names of the outputs an answer reads.
func shownOutputs(a *wd.Answer) []string {
	var out []string
	if a.From != "" {
		out = append(out, a.From)
	}
	if a.Full != nil {
		for i := range a.Full.Sections {
			if f := a.Full.Sections[i].From; f != "" && !slices.Contains(out, f) {
				out = append(out, f)
			}
		}
	}
	raw, _ := json.Marshal(a)
	for _, m := range outputNamed.FindAllStringSubmatch(string(raw), -1) {
		if !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// listedOf are the names the rows of an answer's list have, and the words
// they say their state is.
func listedOf(a *wd.Answer, outputs map[string]any) (parts, words []string) {
	items, _ := outputs[a.From].([]any)
	if len(items) > wd.AnswerPeople {
		items = items[:wd.AnswerPeople]
	}
	state := ""
	if a.Item != nil && a.Item.State != nil {
		state = rowPart(a.Item.State.Text)
	}
	for _, it := range items {
		row, _ := it.(map[string]any)
		for k, v := range row {
			if !slices.Contains(parts, k) {
				parts = append(parts, k)
			}
			if x, ok := v.(string); ok && k == state && strings.TrimSpace(x) != "" {
				if x = maskWords(strings.TrimSpace(x)); !slices.Contains(words, x) && len(words) < 12 {
					words = append(words, x)
				}
			}
		}
	}
	slices.Sort(parts)
	return parts, words
}

// sampleOutputs are made-up values for a tool's outputs: of the right
// kind, and, for the ones a screen turns on, ones it can draw. A photo has
// none: the one making it is shown where it goes. site is a page a button
// may open.
func sampleOutputs(d *wd.Definition, site string) map[string]any {
	out := map[string]any{}
	for _, o := range d.Outputs {
		switch o.Type {
		case "number", "integer":
			out[o.Name] = int64(6)
			if strings.HasSuffix(o.Name, "_kobo") {
				out[o.Name] = int64(2500000)
			}
		case "boolean":
			out[o.Name] = true
		case "list":
			out[o.Name] = []any{}
		case "object":
			out[o.Name] = map[string]any{}
		default:
			out[o.Name] = sampleWords(o.Name, o.Title)
		}
	}
	sampleAnswer(d.Tool.Answer, out, site)
	return out
}

// sampleAnswer puts in out what one answer needs to be drawn whole.
func sampleAnswer(a *wd.Answer, out map[string]any, site string) {
	one := func(expr string, v any) {
		if m := outputNamed.FindStringSubmatch(expr); m != nil && out[m[1]] != nil {
			out[m[1]] = v
		}
	}
	set := func(expr string, v any) { // whatever it was
		if m := outputNamed.FindStringSubmatch(expr); m != nil {
			out[m[1]] = v
		}
	}
	for _, b := range a.Buttons {
		set(b.Call, "0800 000 0000")
		set(b.Link, site)
	}
	if a.Photo != nil {
		set(a.Photo.Value, "")
	}
	if a.Full != nil {
		for i := range a.Full.Sections {
			sampleAnswer(&a.Full.Sections[i], out, site)
		}
	}
	scale := int64(1)
	if a.Money {
		scale = 100000
	}
	one(a.Target, 100*scale)
	one(a.Value, 60*scale)
	if n := len(a.Stages); n > 0 {
		one(a.Now, a.Stages[n/2])
	}
	if a.From == "" || a.Item == nil {
		return
	}
	states := []string{"done", "now", "next"}
	if a.Type == "people" {
		states = []string{"done", "done", "waiting"}
		if len(a.States) > 0 {
			states = states[:0]
			for w := range a.States {
				states = append(states, w)
			}
			slices.Sort(states)
		}
	}
	var rows []any
	for i, who := range []string{"Ada Obi", "Bola Ade", "Chidi Eze"} {
		row := map[string]any{}
		put := func(expr string, v any) {
			if p := rowPart(expr); p != "" {
				row[p] = v
			}
		}
		for _, x := range []string{a.Item.Sub, a.Item.Value} {
			put(x, sampleWords(rowPart(x), "Example"))
		}
		put(a.Item.Title, "Example "+string(rune('1'+i)))
		put(a.Item.Name, who)
		put(a.Item.Amount, int64(250000*(i+1)))
		put(a.Item.Turn, i == 1)
		if a.Item.State != nil {
			if a.Type == "list" {
				put(a.Item.State.Text, "Ready")
			} else {
				put(a.Item.State.Text, states[i%len(states)])
			}
		}
		rows = append(rows, row)
	}
	out[a.From] = rows
}

// sampleWords is a made-up value of the kind a name says it is.
func sampleWords(name, title string) string {
	n := strings.ToLower(name)
	for _, x := range []struct{ has, say string }{
		{"time", "14:00"}, {"day", "Friday 9 January"}, {"date", "Friday 9 January"}, {"due", "Friday 9 January"}, {"until", "Friday 9 January"}, {"_on", "Friday 9 January"},
		{"price", "₦25,000"}, {"amount", "₦25,000"}, {"total", "₦25,000"}, {"balance", "₦25,000"},
		{"ref", "A-1024"}, {"status", "Ready"}, {"state", "Ready"}, {"stage", "Ready"}, {"name", "Ada Obi"},
	} {
		if strings.Contains(n, x.has) {
			return x.say
		}
	}
	if title = strings.TrimSpace(title); title == "" {
		return "Example"
	}
	return title
}

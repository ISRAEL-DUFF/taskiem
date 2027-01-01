package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai/builder"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
)

// Making an app from a ready-made start, or from what Describe it drafted
// (docs/spec/business-apps.md §9.6, phase A4; engine/bizapps/start.go).
// Answered from a table, its tables are made, then a workflow for each
// command, a tool for customers, published as the person may, and the
// app's draft that names them. Answered by the business's own system, only
// the draft is made, with the forms. Either way it is a draft like any
// other: nobody sees it until it is published.

type appStartView struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Line  string `json:"line"`
	Icon  string `json:"icon"`
	appStartMakes
}

// appStartMakes is what a start makes, in words.
type appStartMakes struct {
	About string `json:"about"`
	// System: only the business's own system can answer it.
	System   bool               `json:"system"`
	Commands []appStartCommand  `json:"commands"`
	Tables   []appStartTable    `json:"tables"`
	Asks     []bizapps.StartAsk `json:"asks"`
}

type appStartCommand struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	About string `json:"about"`
	Reads bool   `json:"reads"`
	Home  bool   `json:"home,omitempty"`
}

type appStartTable struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	// Yours: the business writes it; people only see it.
	Yours   bool     `json:"yours"`
	Columns []string `json:"columns"`
}

func appStartWords(st *bizapps.Start) appStartMakes {
	v := appStartMakes{About: st.About, System: st.System, Commands: []appStartCommand{}, Tables: []appStartTable{}, Asks: st.Asked()}
	for _, c := range st.Commands {
		v.Commands = append(v.Commands, appStartCommand{Name: c.Name, Title: bizapps.Command{Name: c.Name, Title: c.Title}.Label(), About: c.About, Reads: c.AnswersAtOnce(), Home: c.Name == st.Home})
	}
	for _, t := range st.Tables {
		x := appStartTable{Name: t.Name, Title: t.Title, Yours: t.Whose != bizapps.WhoseAsker}
		for _, c := range t.Columns {
			x.Columns = append(x.Columns, c.Title)
		}
		v.Tables = append(v.Tables, x)
	}
	return v
}

// businessAppStarts is GET /v1/app/starts.
func (s *Server) businessAppStarts(w http.ResponseWriter, _ *http.Request) {
	out := []appStartView{}
	for _, st := range bizapps.Starts() {
		out = append(out, appStartView{ID: st.ID, Title: st.Title, Line: st.Line, Icon: st.Icon, appStartMakes: appStartWords(st)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"starts": out, "describe": s.AI != nil && s.AI.Provider != nil})
}

// describeApp is POST /v1/app/builds {goal}: an app drafted in the
// background; GET /v1/app/builds/{id} reads it. The model is told the goal
// and nothing of the business.
func (s *Server) describeApp(w http.ResponseWriter, r *http.Request) {
	s.describe(w, r, appDescribed, nil, func(id uuid.UUID, who aiActor, goal string) {
		s.runDescribed(id, who, appDescribed, func(ctx context.Context, run describedRun) (*describedDraft, error) {
			b := &builder.AppBuilder{Provider: s.AI.Provider, Read: readAppDraft, Meter: run.meter, Recorder: run.recorder, Progress: run.progress, Effort: s.AI.Effort, MaxTokens: s.AI.MaxTokens}
			p, err := b.Build(ctx, builder.AppRequest{Goal: goal})
			if p == nil {
				return nil, err
			}
			return &describedDraft{proposal: p, rounds: p.Rounds, tokens: p.Usage.Total(), model: p.Model, valid: p.Valid()}, err
		})
	})
}

// readAppDraft reads an app the model drafted, and holds it to what making
// it will.
func readAppDraft(draft []byte) (json.RawMessage, []builder.Problem, error) {
	st, err := bizapps.ReadStart(draft)
	if err != nil {
		return nil, nil, err
	}
	st.ID, st.Title, st.Line, st.Icon = "", "", "", "" // a ready-made one's
	var out []builder.Problem
	for _, p := range st.Problems() {
		out = append(out, builder.Problem{Path: p.Path, Message: p.Message})
	}
	if st.System && len(st.Tables) > 0 {
		out = append(out, builder.Problem{Path: "/tables", Message: "Where system is true only the business's own system keeps anything: no tables."})
	}
	if !st.System && len(st.Tables) == 0 {
		out = append(out, builder.Problem{Path: "/tables", Message: "Give it the tables its commands work on, or set system to true."})
	}
	raw, err := json.Marshal(st)
	return raw, out, err
}

// draftedStart is the start of a kept draft; nil when nothing was drafted.
func draftedStart(p builder.AppProposal) (*bizapps.Start, error) {
	var st *bizapps.Start
	if len(p.Start) == 0 {
		return nil, nil
	}
	err := json.Unmarshal(p.Start, &st)
	return st, err
}

// getAppBuild is GET /v1/app/builds/{id}: how it stands and, once drafted,
// what it would make.
func (s *Server) getAppBuild(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var v struct {
		ID         uuid.UUID         `json:"id"`
		Status     string            `json:"status"`
		Error      *string           `json:"error,omitempty"`
		Goal       string            `json:"goal"`
		CreatedAt  time.Time         `json:"created_at"`
		FinishedAt *time.Time        `json:"finished_at,omitempty"`
		Summary    string            `json:"summary,omitempty"`
		Makes      *appStartMakes    `json:"makes,omitempty"`
		Problems   []builder.Problem `json:"problems"`
	}
	v.Problems = []builder.Problem{}
	err = s.tx(r, func(tx pgx.Tx) error {
		var raw []byte
		if err := tx.QueryRow(r.Context(), `SELECT id, status, error, goal, created_at, finished_at, proposal FROM ai_builds WHERE id = $1 AND kind = 'app'`, id).
			Scan(&v.ID, &v.Status, &v.Error, &v.Goal, &v.CreatedAt, &v.FinishedAt, &raw); err != nil || raw == nil {
			return err
		}
		var prop builder.AppProposal
		if err := json.Unmarshal(raw, &prop); err != nil {
			return err
		}
		v.Summary, v.Problems = prop.Summary, nonNil(prop.Problems)
		st, err := draftedStart(prop)
		if st != nil {
			m := appStartWords(st)
			v.Makes = &m
		}
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// startBusinessApp is POST /v1/app/start {start or build, handle, name, who,
// choices}: who is tables or system.
func (s *Server) startBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		Start   string              `json:"start"`
		Build   *uuid.UUID          `json:"build"`
		Handle  string              `json:"handle"`
		Name    string              `json:"name"`
		Who     string              `json:"who"`
		Choices map[string][]string `json:"choices"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	handle, name := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(req.Handle), "/")), strings.TrimSpace(req.Name)
	st, from := (*bizapps.Start)(nil), map[string]any{}
	switch {
	case req.Build != nil && req.Start == "":
		var raw []byte
		if err := s.tx(r, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT proposal FROM ai_builds WHERE id = $1 AND kind = 'app' AND status IN ('proposed', 'saved')`, *req.Build).Scan(&raw)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		var prop builder.AppProposal
		if err := json.Unmarshal(raw, &prop); err != nil {
			s.fail(w, r, err)
			return
		}
		if !prop.Valid() {
			writeErr(w, http.StatusConflict, "This draft still has something wrong. Say it another way, or start from a ready-made one.")
			return
		}
		var err error
		if st, err = draftedStart(prop); err != nil {
			s.fail(w, r, err)
			return
		}
		from["build"] = req.Build.String()
	case req.Build == nil:
		var ok bool
		if st, ok = bizapps.StartNamed(req.Start); !ok {
			writeErr(w, http.StatusNotFound, "There is no such start.")
			return
		}
		from["start"] = st.ID
	default:
		writeErr(w, http.StatusBadRequest, "Give a start or a build, not both.")
		return
	}
	tables := req.Who == "tables"
	if !tables && req.Who != "system" {
		writeErr(w, http.StatusBadRequest, "Say who answers: tables, or system for your own.")
		return
	}
	if tables && st.System {
		writeErr(w, http.StatusUnprocessableEntity, "Money that belongs to other people is not kept in a table. This one needs a system of your own.")
		return
	}
	probs := st.Fill(req.Choices)
	// Its word and its name first: what is wrong with them is said before
	// anything is made.
	for _, x := range st.Document(handle, name, nil).Problems() {
		if x.Path == "/handle" || x.Path == "/name" {
			probs = append(probs, x)
		}
	}
	if len(probs) == 0 {
		taken, err := s.handleTaken(ctx, p.TenantID, handle)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if taken != "" {
			probs = append(probs, bizapps.Problem{Path: "/handle", Message: taken})
		}
	}
	if len(probs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": probs[0].Message, "code": "app_start", "problems": probs})
		return
	}
	made, err := s.makeAppStart(r, st, handle, name, tables, from)
	if err != nil {
		var eb errBundle
		if errors.As(err, &eb) {
			writeErr(w, eb.status, eb.msg)
			return
		}
		s.fail(w, r, err)
		return
	}
	if req.Build != nil {
		if err := s.tx(r, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE ai_builds SET status = 'saved', saved_at = now() WHERE id = $1`, *req.Build)
			return err
		}); err != nil {
			s.Logger.Warn("apps: a draft that was made is not marked so", "build", *req.Build, "err", err)
		}
	}
	out, err := s.businessAppStands(ctx, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	made.App = out
	writeJSON(w, http.StatusCreated, made)
}

// appStartMade is what was made.
type appStartMade struct {
	Tables []bundleTable `json:"tables"`
	Tools  []bundleTool  `json:"tools"`
	// Waiting says why the workflows are drafts yet, in plain words.
	Waiting string         `json:"waiting,omitempty"`
	App     businessAppOut `json:"app"`
}

// noAppYet holds an app that is written already: a start does not write
// over it.
func noAppYet(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int, error) {
	a, err := loadBusinessApp(ctx, tx, tenant, true)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if d, err := bizapps.Parse(a.Draft); err != nil || len(d.Commands) > 0 || a.Status != "draft" {
		return 0, errBundle{http.StatusConflict, "You have an app already. Change it on its page."}
	}
	return a.Rev, nil
}

func (s *Server) makeAppStart(r *http.Request, st *bizapps.Start, handle, name string, tables bool, from map[string]any) (made appStartMade, err error) {
	ctx, p := r.Context(), principalFrom(r.Context())
	made = appStartMade{Tables: []bundleTable{}, Tools: []bundleTool{}}
	// An app that is not made leaves no tables behind: what was made of it
	// goes, also when another person started one in the same second.
	var own []datatables.Table
	defer func() {
		if err != nil {
			s.dropStartTables(r, p, own)
		}
	}()
	inTx := func(fn func(pgx.Tx) error) error {
		return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, fn)
	}
	if tables && (!p.Can(PermTableEdit) || !p.Can(PermWorkflowEdit)) {
		return made, errBundle{http.StatusForbidden, "Making its tables and workflows needs the right to change both: ask an owner or an admin."}
	}
	names := map[string]string{}
	if err := inTx(func(tx pgx.Tx) error {
		if _, err := noAppYet(ctx, tx, p.TenantID); err != nil || !tables {
			return err
		}
		if err := s.roomFor(ctx, tx, p.TenantID, len(st.Commands), len(st.Tables), 0); err != nil {
			return err
		}
		own, err := datatables.ListTables(ctx, tx)
		if err != nil {
			return err
		}
		var given []string
		for i, t := range st.Tables {
			also := slices.Clone(given)
			for _, o := range st.Tables[i+1:] {
				also = append(also, o.Name)
			}
			n := freeTableName(own, t.Name, also)
			given, names[t.Name] = append(given, n), n
			made.Tables = append(made.Tables, bundleTable{Name: n, Title: t.Title, Asked: t.Name, Changed: n != t.Name})
		}
		return nil
	}); err != nil {
		return made, err
	}
	workflows := map[string]string{}
	if tables {
		for i, t := range st.Tables {
			req := tableReq{Name: names[t.Name], Title: t.Title}
			for _, c := range t.Own() {
				personal := c.Name == bizapps.ColPhone
				req.Columns = append(req.Columns, columnReq{Name: c.Name, Title: c.Title, Type: c.Type, Required: c.Required, Personal: &personal})
			}
			got, err := s.newDataTable(r, p, req)
			if err != nil {
				return made, errBundle{http.StatusConflict, "The table " + t.Title + " could not be made: " + errorText(s, r, err)}
			}
			own = append(own, got)
			made.Tables[i].ID = got.ID.String()
		}
	}
	err = inTx(func(tx pgx.Tx) error {
		rev, err := noAppYet(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		if tables {
			if err := s.appStartTools(r, tx, p, st, handle, names, workflows, &made, from); err != nil {
				return err
			}
		}
		raw, _ := json.Marshal(st.Document(handle, name, workflows))
		started := make([]uuid.UUID, 0, len(made.Tools))
		for _, t := range made.Tools {
			started = append(started, t.Workflow)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO business_apps (tenant_id, draft, updated_by, started) VALUES ($1, $2, $3, $5) ON CONFLICT (tenant_id) DO UPDATE
			SET started = business_apps.started || $5, draft = $2, draft_rev = business_apps.draft_rev + 1, updated_at = now(), updated_by = $3 WHERE business_apps.draft_rev = $4 AND business_apps.status = 'draft'`, p.TenantID, raw, p.Actor(), rev, started)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errBundle{http.StatusConflict, "Someone else started the app just now. Open it again."}
		}
		detail := map[string]any{"commands": len(st.Commands), "tables": len(made.Tables)}
		for k, v := range from {
			detail[k] = v
		}
		return auditTx(r, tx, "app.edit", handle, detail)
	})
	if err != nil {
		return made, err
	}
	made.Waiting = s.publishAppTools(r, p, made.Tools)
	return made, nil
}

// dropStartTables deletes the tables a start made for an app that was not.
func (s *Server) dropStartTables(r *http.Request, p *Principal, made []datatables.Table) {
	if len(made) == 0 {
		return
	}
	// Also when whoever asked has gone.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
	defer cancel()
	svc, err := s.tables()
	for _, t := range made {
		if err == nil {
			if err = svc.Apply(ctx, p.TenantID, p.Actor(), datatables.DropTableChange(t.Name, t.Name)); alreadyGone(err) {
				err = nil
			}
		}
		if err == nil {
			err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
				if err := datatables.DeleteTable(ctx, tx, t.ID); err != nil {
					return err
				}
				return auditTx(r, tx, "table.delete", t.Name, map[string]any{"table_id": t.ID, "columns": len(t.Columns)})
			})
		}
		if err != nil {
			s.Logger.Warn("apps: a table of an app that was not made is left", "table", t.Name, "err", err)
			err = nil
		}
	}
}

// appStartTools makes the workflow of each command as a draft, each tool's
// word the app's with the command's.
func (s *Server) appStartTools(r *http.Request, tx pgx.Tx, p *Principal, st *bizapps.Start, handle string, tables, workflows map[string]string, made *appStartMade, from map[string]any) error {
	ctx := r.Context()
	words, given := map[string]string{}, []string{}
	for _, c := range st.Commands {
		asked := handle + "-" + c.Name
		asked = strings.TrimRight(asked[:min(len(asked), 24)], "-")
		word, err := s.freeToolCommandTx(ctx, tx, p.TenantID, asked, uuid.Nil, given)
		if errors.Is(err, errCommandsTaken) {
			return errBundle{http.StatusConflict, "Every word like /" + asked + " is taken: rename some of your tools first."}
		}
		if err != nil {
			return err
		}
		given, words[c.Name] = append(given, word), word
	}
	for _, c := range st.Commands {
		def, err := st.Workflow(c, tables, words)
		if err != nil {
			return err
		}
		doc, err := canonical(def)
		if err != nil {
			return err
		}
		title := bizapps.Command{Name: c.Name, Title: c.Title}.Label()
		wf, err := s.createWorkflowTx(ctx, tx, p, title)
		if err != nil {
			return err
		}
		if err := insertVersionTx(ctx, tx, p.TenantID, wf, 1, doc, nil, p.Actor(), ""); err != nil {
			return err
		}
		detail := map[string]any{"name": title, "state": "draft", "command": words[c.Name]}
		for k, v := range from {
			detail[k] = v
		}
		if err := auditTx(r, tx, "workflow.create", wf.String(), detail); err != nil {
			return err
		}
		workflows[c.Name] = wf.String()
		made.Tools = append(made.Tools, bundleTool{Command: words[c.Name], Asked: words[c.Name], Name: title, Workflow: wf, State: "draft"})
	}
	return nil
}

// publishAppTools publishes the workflows a start made, as the Publish
// button would, and says why when they stay drafts.
func (s *Server) publishAppTools(r *http.Request, p *Principal, tools []bundleTool) string {
	if len(tools) == 0 {
		return ""
	}
	if !p.Can(PermWorkflowPublish) {
		return "The workflows are drafts: ask an owner or an admin to publish them, then the app."
	}
	ctx := r.Context()
	for i, t := range tools {
		var state string
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
			var err error
			state, err = s.publishNewTool(ctx, tx, p, t.Workflow, func(action, target string, detail map[string]any) error {
				return auditTx(r, tx, action, target, detail)
			})
			return err
		})
		if err != nil {
			s.Logger.Warn("apps: publishing a start's workflow", "workflow", t.Workflow, "err", err)
			return "The workflows are drafts: publishing them did not go through just now. Publish them, then the app."
		}
		tools[i].State = state
		if state != publishedNow {
			return cmp.Or(map[string]string{
				publishWaiting:   "Another person has to approve publishing the workflows (four-eyes). Publish the app once they do.",
				publishInTheApp:  "The workflows are drafts: this business publishes through Git, so publish them there, then the app.",
				publishForbidden: "The workflows are drafts: with four-eyes publishing, a person asks to publish and another approves.",
			}[state], fmt.Sprintf("The workflows are drafts: %s is not ready to publish yet. Open it to see what it needs.", t.Name))
		}
	}
	return ""
}

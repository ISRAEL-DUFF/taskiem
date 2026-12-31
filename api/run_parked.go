package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A step whose outcome is unknown waits for a person to check with the
// provider and say what happened (spec 4.4). If it did happen, the steps
// after it still read its answer, so the person is asked for just those
// fields, by their titles.

// parkedField is a field of a parked step's answer that later steps read.
type parkedField struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
	// Steps are the names of the steps that read it.
	Steps []string `json:"steps"`
}

type parkedStep struct {
	Name  string        `json:"name"`
	Reads []parkedField `json:"reads"`
	// Whole: a later step reads the answer as a whole, not a field of it.
	Whole bool `json:"whole"`
}

// parkedSteps are the run's steps waiting for a person, by step instance.
func (s *Server) parkedSteps(r *http.Request, run uuid.UUID, events []history.Event) map[string]parkedStep {
	last := map[string]history.Event{}
	for _, e := range events {
		if e.StepID != "" {
			last[e.StepID] = e
		}
	}
	out := map[string]parkedStep{}
	var def *wd.Definition
	for id, e := range last {
		var p struct {
			Error struct {
				Next string `json:"next"`
			} `json:"error"`
		}
		if e.Type != history.StepFailed || json.Unmarshal(e.Payload, &p) != nil || p.Error.Next != "park" {
			continue
		}
		if def == nil {
			var raw []byte
			if err := s.tx(r, func(tx pgx.Tx) error {
				return tx.QueryRow(r.Context(), `SELECT `+runDefinitionSQL+` FROM runs r JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version WHERE r.id = $1`, run).Scan(&raw)
			}); err != nil {
				return out
			}
			d, err := wd.Load(raw)
			if err != nil {
				return out
			}
			def = d
		}
		reg, err := s.Registry.For(connector.ManifestsOnly(r.Context()), principalFrom(r.Context()).TenantID.String())
		if err != nil {
			return out
		}
		_, sid := history.SplitInstance(id)
		st := def.Step(sid)
		switch {
		case st == nil:
		case strings.HasPrefix(id, history.CompensationPrefix):
			// Undoing a step: nothing reads its answer.
			out[id] = parkedStep{Name: stepTitle(st) + " (undoing it)", Reads: []parkedField{}}
		default:
			out[id] = readsOf(def, st, reg)
		}
	}
	return out
}

// outputOf finds steps.<id>.output, with the field read from it.
var outputOf = regexp.MustCompile(`\bsteps\.\??([a-z][a-z0-9_]*)\.\??output(?:\.\??([A-Za-z_][A-Za-z0-9_]*)|\[\\?["']([A-Za-z_][A-Za-z0-9_]*)\\?["']\])?`)

// readsOf is a step's name and what the rest of def reads of its answer.
func readsOf(def *wd.Definition, st *wd.Step, reg connector.Lookup) parkedStep {
	out := parkedStep{Name: stepTitle(st), Reads: []parkedField{}}
	inside := map[string]bool{}
	var mark func(x *wd.Step)
	mark = func(x *wd.Step) {
		inside[x.ID] = true
		for _, sub := range x.Children() {
			for _, c := range sub {
				mark(c)
			}
		}
	}
	mark(st)
	found := func(v any, by string) {
		raw, _ := json.Marshal(v)
		for _, m := range outputOf.FindAllSubmatch(raw, -1) {
			if string(m[1]) != st.ID {
				continue
			}
			name := string(m[2]) + string(m[3])
			if name == "" {
				out.Whole = true
				continue
			}
			i := slices.IndexFunc(out.Reads, func(f parkedField) bool { return f.Name == name })
			if i < 0 {
				out.Reads = append(out.Reads, fieldOf(st, name, reg))
				i = len(out.Reads) - 1
			}
			if by != "" && !slices.Contains(out.Reads[i].Steps, by) {
				out.Reads[i].Steps = append(out.Reads[i].Steps, by)
			}
		}
	}
	def.Walk(func(x *wd.Step) {
		// A step that holds others is read by them, each on its own.
		if inside[x.ID] || len(x.Children()) > 0 {
			return
		}
		found(x, stepTitle(x))
	})
	def.Walk(func(x *wd.Step) {
		if !inside[x.ID] && len(x.Children()) > 0 {
			whole := out.Whole
			n := len(out.Reads)
			found(x, "")
			// What only its own rule reads, not a step inside it.
			for i := n; i < len(out.Reads); i++ {
				out.Reads[i].Steps = append(out.Reads[i].Steps, stepTitle(x))
			}
			out.Whole = out.Whole || whole
		}
	})
	found(def.Outputs, "")
	return out
}

// fieldOf is a field of a step's answer, as its service describes it.
func fieldOf(st *wd.Step, name string, reg connector.Lookup) parkedField {
	f := parkedField{Name: name, Title: humanName(strings.TrimSuffix(name, "_kobo")), Steps: []string{}}
	f.Title = strings.ToUpper(f.Title[:1]) + f.Title[1:]
	if st.Type != "connector" {
		return f
	}
	c, ok := reg.Get(st.Connector)
	if !ok {
		return f
	}
	var schema struct {
		Properties map[string]struct {
			Title       string `json:"title"`
			Type        any    `json:"type"`
			Description string `json:"description"`
		} `json:"properties"`
	}
	if json.Unmarshal(c.Manifest.Actions[st.Action].Output, &schema) != nil {
		return f
	}
	p, ok := schema.Properties[name]
	if !ok {
		return f
	}
	if p.Title != "" {
		f.Title = p.Title
	}
	f.Type, _ = p.Type.(string)
	f.Description = p.Description
	return f
}

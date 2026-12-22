package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/templates"
)

// A version that uses callable templates (decision 0047) keeps each one,
// at any depth, as the library had it when the version was saved
// (workflow_template_pins): its runs and its publishing checks read the
// pinned copies, so a library update never changes a version, and the
// workflow's page offers the update instead (TemplateUpdates).
//
// One of the business's own workflows (decision 0048) is kept as one
// version of it. A version saved before the workflow was first published
// keeps it when the version is published (PinTemplates again, then). A
// version that is not a draft runs a workflow only as it kept it: with
// no pin its checks, its deploys and its runs are refused, and nothing
// reads the workflow's newest version in its place. A library template
// with no pin is read from the library Taskiem ships: only a release of
// Taskiem changes that, never a member of the business.

// PinTemplates keeps with a version every template its template steps use,
// library templates and the business's callable workflows alike. One find
// cannot give is not pinned: checking the version says so. One already
// kept stays as it is.
func PinTemplates(ctx context.Context, tx pgx.Tx, tenant, workflow uuid.UUID, version int, doc []byte, find expansion.Templates) error {
	for _, t := range UsedTemplates(doc, find) {
		raw, digest, err := t.Pinned()
		if err != nil {
			return err
		}
		var source *int
		if IsWorkflowID(t.ID) && t.Version > 0 {
			source = &t.Version
		}
		if _, err := tx.Exec(ctx, `INSERT INTO workflow_template_pins (tenant_id, workflow_id, version, template_id, digest, template, source_version)
			VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`, tenant, workflow, version, t.ID, digest, raw, source); err != nil {
			return err
		}
	}
	return nil
}

// UsedTemplates are the templates a definition's template steps use, at
// any depth, in id order.
func UsedTemplates(doc []byte, find expansion.Templates) []*templates.Template {
	seen := map[string]*templates.Template{}
	var visit func(raw []byte)
	visit = func(raw []byte) {
		var v any
		if json.Unmarshal(raw, &v) != nil {
			return
		}
		for _, id := range templateIDs(v) {
			if _, ok := seen[id]; ok {
				continue
			}
			t, err := find(id)
			if err != nil {
				continue
			}
			seen[id] = t
			visit(t.Definition)
		}
	}
	visit(doc)
	out := make([]*templates.Template, 0, len(seen))
	for _, t := range seen {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// templateIDs are the templates the template steps in v name.
func templateIDs(v any) []string {
	var out []string
	var walk func(v any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			if t["type"] == "template" {
				if id, ok := t["template"].(string); ok && id != "" {
					out = append(out, id)
				} else if id, ok := t["workflow"].(string); ok && id != "" {
					out = append(out, id)
				}
			}
			for _, c := range t {
				walk(c)
			}
		case []any:
			for _, c := range t {
				walk(c)
			}
		}
	}
	walk(v)
	return out
}

// NotPinnedError is a template step whose workflow the version did not
// keep.
type NotPinnedError struct{ Workflow string }

func (e *NotPinnedError) Error() string {
	return "the workflow " + e.Workflow + " is not kept with this version, so the version cannot run it: save the calling workflow again and publish the new version"
}

// PinnedTemplates are the templates a version pinned, and how its
// template steps find theirs. A library template it did not pin is read
// from lib. One of the business's workflows it did not pin is found for
// a draft alone, as it is published now, which is what publishing the
// draft would keep; for any other version it is a *NotPinnedError.
func PinnedTemplates(ctx context.Context, tx pgx.Tx, workflow uuid.UUID, version int, lib *templates.Library) (expansion.Templates, map[string]*templates.Template, error) {
	var state string
	if err := tx.QueryRow(ctx, `SELECT state FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, workflow, version).Scan(&state); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, err
	}
	return pinnedTemplates(ctx, tx, workflow, version, lib, state == "draft")
}

func pinnedTemplates(ctx context.Context, tx pgx.Tx, workflow uuid.UUID, version int, lib *templates.Library, draft bool) (expansion.Templates, map[string]*templates.Template, error) {
	rows, err := tx.Query(ctx, `SELECT template_id, template, source_version FROM workflow_template_pins WHERE workflow_id = $1 AND version = $2`, workflow, version)
	if err != nil {
		return nil, nil, err
	}
	type pin struct {
		ID      string
		Raw     []byte
		Version *int
	}
	pins, err := pgx.CollectRows(rows, pgx.RowToStructByPos[pin])
	if err != nil {
		return nil, nil, err
	}
	pinned := map[string]*templates.Template{}
	for _, p := range pins {
		var t *templates.Template
		if p.Raw != nil {
			if t, err = templates.Parse(p.Raw); err != nil {
				return nil, nil, err
			}
		} else {
			// Kept as the version alone: the copy is that version's
			// definition, which never changes.
			id, err := uuid.Parse(p.ID)
			if err != nil || p.Version == nil {
				return nil, nil, fmt.Errorf("the pin of %s keeps neither a copy nor a version", p.ID)
			}
			if t, err = workflowTemplate(ctx, tx, id, *p.Version); err != nil {
				return nil, nil, err
			}
		}
		if p.Version != nil {
			t.Version = *p.Version
		}
		pinned[t.ID] = t
	}
	library, live := expansion.Library(lib), Callables(ctx, tx, lib)
	return func(id string) (*templates.Template, error) {
		if t, ok := pinned[id]; ok {
			return t, nil
		}
		if !IsWorkflowID(id) {
			return library(id)
		}
		if draft {
			return live(id)
		}
		return nil, &NotPinnedError{Workflow: id}
	}, pinned, nil
}

// TemplateUpdate is a template a version pinned that the library has
// changed since: its id and title, and what changed.
type TemplateUpdate struct {
	Template string   `json:"template"`
	Title    string   `json:"title"`
	Changes  []string `json:"changes"`
}

// TemplateUpdates lists the templates a version pinned that have changed
// since (the library's, or a workflow's published version: find), with
// their differences: the definition's (wddiff lines, by step id), its
// outputs' and its parameters'.
func TemplateUpdates(pinned map[string]*templates.Template, find expansion.Templates, diff func(old, new []byte) []string) []TemplateUpdate {
	ids := make([]string, 0, len(pinned))
	for id := range pinned {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []TemplateUpdate
	for _, id := range ids {
		old := pinned[id]
		cur, err := find(id)
		if err != nil {
			continue
		}
		_, a, err1 := old.Pinned()
		_, b, err2 := cur.Pinned()
		if err1 != nil || err2 != nil || string(a) == string(b) {
			continue
		}
		changes := diff(old.Definition, cur.Definition)
		changes = append(changes, named("output", outputNames(old), outputNames(cur))...)
		changes = append(changes, named("parameter", paramNames(old), paramNames(cur))...)
		if len(changes) == 0 {
			changes = []string{"~ description"}
		}
		out = append(out, TemplateUpdate{Template: id, Title: cur.Title, Changes: changes})
	}
	return out
}

func outputNames(t *templates.Template) map[string]string {
	m := map[string]string{}
	for _, o := range t.Outputs {
		raw, _ := json.Marshal(o)
		m[o.Name] = string(raw)
	}
	return m
}

func paramNames(t *templates.Template) map[string]string {
	m := map[string]string{}
	for _, p := range t.Params {
		raw, _ := json.Marshal(p)
		m[p.Name] = string(raw)
	}
	return m
}

// named lists the names added (+), removed (-) and changed (~) between two
// sets, as wddiff lists steps.
func named(kind string, old, cur map[string]string) []string {
	var out []string
	for n, v := range cur {
		switch ov, ok := old[n]; {
		case !ok:
			out = append(out, "+ "+kind+" "+n)
		case ov != v:
			out = append(out, "~ "+kind+" "+n)
		}
	}
	for n := range old {
		if _, ok := cur[n]; !ok {
			out = append(out, "- "+kind+" "+n)
		}
	}
	sort.Strings(out)
	return out
}

// definitionTemplates is a version's templates for a run: the pinned
// ones, and the library for a library template not pinned. A run reads
// none of the business's workflows that its version did not keep.
func (s *Store) definitionTemplates(ctx context.Context, tx pgx.Tx, workflow uuid.UUID, version int) (expansion.Templates, error) {
	lib := s.Templates
	if lib == nil {
		lib = templates.Default()
	}
	find, _, err := pinnedTemplates(ctx, tx, workflow, version, lib, false)
	return find, err
}

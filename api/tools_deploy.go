package api

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/templates"
)

// storeToolCare works out a tool's care from its steps when its version
// is published, and keeps it with the version (made tools §8).
func (s *Server) storeToolCare(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, v int, def []byte, d *wd.Definition) error {
	if d.Tool == nil {
		return nil
	}
	reg, err := s.tenantLookup(ctx, tx, tenant, "")
	if err != nil {
		return err
	}
	find, _, err := runtime.PinnedTemplates(ctx, tx, wf, v, templates.Default())
	if err != nil {
		return err
	}
	care, err := wdcheck.ToolCare(def, reg, find, s.childrenCare(ctx, tx, reg, wf, ""))
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(care)
	_, err = tx.Exec(ctx, `UPDATE workflow_versions SET tool_care = $3 WHERE workflow_id = $1 AND version = $2`, wf, v, raw)
	return err
}

// childrenCare reads, for a tool's care, what the workflows its subflow
// steps run do: the care of the steps of
// the version that would run, and of the workflows that one runs in turn.
// That version is the one the step names, or the one env runs (a child
// runs the version its parent's environment runs:
// engine/runtime/subflows.go); with env "", for a version not yet in any
// environment, the newest published one. A workflow that cannot be read,
// one with nothing deployed in env, one that runs itself round, or a
// chain deeper than runs may nest, is not known, which counts as paying.
// The worker holds a child's paying steps to an approval whatever a
// tool's care says (engine/runtime/moneyguard.go).
func (s *Server) childrenCare(ctx context.Context, tx pgx.Tx, reg connector.Lookup, parent uuid.UUID, env string) wdcheck.Children {
	return s.childrenCareFor(ctx, tx, reg, parent, env, false)
}

// customersChildrenCare is childrenCare for a customers' tool: each
// workflow it runs, at any depth, is read with no step taken at its own
// word that it reads (wdcheck.StepsCareForCustomers).
func (s *Server) customersChildrenCare(ctx context.Context, tx pgx.Tx, reg connector.Lookup, parent uuid.UUID, env string) wdcheck.Children {
	return s.childrenCareFor(ctx, tx, reg, parent, env, true)
}

func (s *Server) childrenCareFor(ctx context.Context, tx pgx.Tx, reg connector.Lookup, parent uuid.UUID, env string, customers bool) wdcheck.Children {
	care := wdcheck.StepsCare
	if customers {
		care = wdcheck.StepsCareForCustomers
	}
	var read func(seen []uuid.UUID) wdcheck.Children
	read = func(seen []uuid.UUID) wdcheck.Children {
		return func(workflow string, version int) string {
			wf, err := uuid.Parse(workflow)
			if err != nil || slices.Contains(seen, wf) || len(seen) > wd.MaxSubflowDepth {
				return ""
			}
			var def []byte
			if err := tx.QueryRow(ctx, `SELECT wv.definition, wv.version FROM workflows w JOIN workflow_versions wv ON wv.workflow_id = w.id
				AND wv.version = CASE WHEN $2 <> 0 THEN $2 WHEN $3 = '' THEN w.active_version
					ELSE (SELECT d.version FROM deployments d WHERE d.workflow_id = w.id AND d.environment = $3) END
				WHERE w.id = $1`, wf, version, env).Scan(&def, &version); err != nil {
				return ""
			}
			find, _, err := runtime.PinnedTemplates(ctx, tx, wf, version, templates.Default())
			if err != nil {
				return ""
			}
			level, err := care(def, reg, find, read(append(slices.Clone(seen), wf)))
			if err != nil {
				return ""
			}
			return level
		}
	}
	return read([]uuid.UUID{parent})
}

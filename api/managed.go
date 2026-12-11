package api

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The workflows Taskiem makes and keeps for a business (managedWorkflowTx:
// Pay one person, Withdraw to my bank, Send my money to my bank, Pay bills
// from linked suppliers, Buy bills, Pay riders) are not the business's to
// change (security audit, finding PAY-2). workflows.managed marks one, and
// managed_workflow_versions keeps each version Taskiem wrote for it with
// its digest (migration 01500). The rules, held where versions are written
// and deployed rather than on one route:
//
//   - only managedWorkflowTx writes a version of a managed workflow
//     (insertMadeVersionTx refuses every other writer: the editor, Git,
//     the AI builder, a repair, a partner's package);
//   - only the newest version Taskiem wrote is published or deployed
//     (publishToTx, deployTx), so an older one, with an account since
//     replaced, is not put back;
//   - before a managed start the deployed version is compared with what
//     Taskiem wrote, and made again from that when it differs
//     (managedVersionTx).

type managedWriteKey struct{}

// managedWrite marks ctx as Taskiem's own writing of a managed workflow.
func managedWrite(ctx context.Context) context.Context {
	return context.WithValue(ctx, managedWriteKey{}, true)
}

func isManagedWrite(ctx context.Context) bool {
	ok, _ := ctx.Value(managedWriteKey{}).(bool)
	return ok
}

// errManaged refuses a change to a workflow Taskiem keeps.
func errManaged(name string) error {
	return fmt.Errorf("%w: Taskiem keeps %q for your business and it is not changed here: change its settings where it is set up (Payments, Bills, Riders)", errConflict, name)
}

// managedName is what Taskiem keeps wf as, or "" for a workflow of the
// business's own.
func managedName(ctx context.Context, tx pgx.Tx, wf uuid.UUID) (string, error) {
	var name *string
	err := tx.QueryRow(ctx, `SELECT managed FROM workflows WHERE id = $1`, wf).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return deref(name), err
}

// refuseManaged refuses a change to wf from the business's own routes when
// Taskiem keeps it.
func refuseManaged(ctx context.Context, tx pgx.Tx, wf uuid.UUID) error {
	name, err := managedName(ctx, tx, wf)
	if err != nil || name == "" {
		return err
	}
	return errManaged(name)
}

// managedIntact reports whether version v of wf is one Taskiem wrote: it is
// in managed_workflow_versions and its definition's digest is the one
// recorded there.
func managedIntact(ctx context.Context, tx pgx.Tx, wf uuid.UUID, v int) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM managed_workflow_versions m JOIN workflow_versions wv ON wv.workflow_id = m.workflow_id AND wv.version = m.version
		WHERE m.workflow_id = $1 AND m.version = $2 AND wv.digest = m.digest)`, wf, v).Scan(&ok)
	return ok, err
}

// managedPublishable refuses to publish version v of a workflow Taskiem
// keeps unless it is the newest version Taskiem wrote. A workflow of the
// business's own passes.
func managedPublishable(ctx context.Context, tx pgx.Tx, wf uuid.UUID, v int) error {
	return managedNewest(ctx, tx, wf, v, `SELECT COALESCE(max(version), 0) FROM managed_workflow_versions WHERE workflow_id = $1`)
}

// managedDeployable refuses to deploy version v of a workflow Taskiem
// keeps unless it is the newest version Taskiem wrote that was published:
// an older one, with an account since replaced, is not put back. A
// workflow of the business's own passes.
func managedDeployable(ctx context.Context, tx pgx.Tx, wf uuid.UUID, v int) error {
	return managedNewest(ctx, tx, wf, v, `SELECT COALESCE(max(m.version), 0) FROM managed_workflow_versions m
		JOIN workflow_versions wv ON wv.workflow_id = m.workflow_id AND wv.version = m.version WHERE m.workflow_id = $1 AND wv.state <> 'draft'`)
}

func managedNewest(ctx context.Context, tx pgx.Tx, wf uuid.UUID, v int, newestSQL string) error {
	name, err := managedName(ctx, tx, wf)
	if err != nil || name == "" {
		return err
	}
	ok, err := managedIntact(ctx, tx, wf, v)
	if err != nil {
		return err
	}
	var newest int
	if err := tx.QueryRow(ctx, newestSQL, wf).Scan(&newest); err != nil {
		return err
	}
	if !ok || v != newest {
		return errManaged(name)
	}
	return nil
}

// recordManagedTx marks wf as kept by Taskiem and records version v, which
// Taskiem has just written with doc.
func recordManagedTx(ctx context.Context, tx pgx.Tx, tenant, wf uuid.UUID, v int, name string, doc []byte) error {
	if _, err := tx.Exec(ctx, `UPDATE workflows SET managed = $2 WHERE id = $1 AND managed IS NULL`, wf, name); err != nil {
		return err
	}
	sum := sha256.Sum256(doc)
	_, err := tx.Exec(ctx, `INSERT INTO managed_workflow_versions (tenant_id, workflow_id, version, digest) VALUES ($1, $2, $3, $4)`, tenant, wf, v, sum[:])
	return err
}

// managedVersionTx is the version of managed workflow wf to start in prod:
// the deployed one, when it is a version Taskiem wrote. One that is not
// (changed some way the routes do not allow) is never started: the
// workflow is made again from the newest version Taskiem wrote, published,
// and that is the answer; when it cannot be (a second person must approve
// publishing, prod takes only promotions, or Taskiem wrote none), the
// start is refused. 0 means nothing is deployed, as deployedVersion says.
func (s *Server) managedVersionTx(ctx context.Context, tx pgx.Tx, mk remake, wf uuid.UUID) (int, error) {
	v, err := deployedVersion(ctx, tx, wf, "prod")
	if err != nil || v == 0 {
		return v, err
	}
	ok, err := managedIntact(ctx, tx, wf, v)
	if err != nil || ok {
		return v, err
	}
	changed := fmt.Errorf("%w: this was changed outside Taskiem's own settings and is not run as it stands: set it up again where it is set up (Payments, Bills, Riders)", errConflict)
	// The newest version Taskiem wrote, whose definition is still the one
	// written (its digest).
	var last int
	var name, template *string
	var def, digest []byte
	err = tx.QueryRow(ctx, `SELECT m.version, w.managed, wv.template_id, wv.definition, m.digest FROM managed_workflow_versions m
		JOIN workflow_versions wv ON wv.workflow_id = m.workflow_id AND wv.version = m.version AND wv.digest = m.digest
		JOIN workflows w ON w.id = m.workflow_id WHERE m.workflow_id = $1 ORDER BY m.version DESC LIMIT 1`, wf).Scan(&last, &name, &template, &def, &digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, changed
	}
	if err != nil {
		return 0, err
	}
	doc, err := canonical(def)
	if err != nil {
		return 0, err
	}
	if mk == nil {
		return 0, changed
	}
	nv, err := mk(ctx, tx, managedWorkflow{Name: deref(name), Template: deref(template), What: "how it runs"}, doc, wf)
	if err != nil {
		return 0, err
	}
	now, err := deployedVersion(ctx, tx, wf, "prod")
	if err != nil {
		return 0, err
	}
	if now != nv {
		return 0, fmt.Errorf("%w: this was changed outside Taskiem's own settings; Taskiem has made it again, and it waits to be published or promoted before it runs", errConflict)
	}
	return nv, nil
}

// remake writes and publishes a managed workflow's next version from doc,
// answering its number (remakeFor: managedWorkflowTx as the request's
// person). nil where no person is asking (a chat press, a tick): the start
// is then refused and the next person's start makes it again.
type remake func(ctx context.Context, tx pgx.Tx, mw managedWorkflow, doc []byte, wf uuid.UUID) (int, error)

// remakeFor is the remake of a request: the workflow's next version,
// published as managedWorkflowTx publishes (or asked to be, with four-eyes
// on publishing), and recorded in the audit log.
func (s *Server) remakeFor(r *http.Request) remake {
	return func(ctx context.Context, tx pgx.Tx, mw managedWorkflow, doc []byte, wf uuid.UUID) (int, error) {
		g, err := governanceTx(ctx, tx)
		if err != nil {
			return 0, err
		}
		fourEyes, err := publishNeedsApproval(ctx, tx, g, nil)
		if err != nil {
			return 0, err
		}
		_, v, err := s.managedWorkflowTx(r, tx, mw, doc, &wf, fourEyes)
		if err != nil {
			return 0, err
		}
		return v, auditTx(r, tx, "workflow.managed_remade", fmt.Sprintf("%s/%d", wf, v), map[string]any{"name": mw.Name})
	}
}

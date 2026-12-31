package datatables

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// DeleteProject deletes the project Taskiem made for an organisation that is
// being removed (decision 0033, item 7; 0090), with no final backup, and
// waits until it is gone. One of the organisation's own is left to it, and
// one already deleted is no error, so it can be called again.
func (s *Service) DeleteProject(ctx context.Context, tenant uuid.UUID) error {
	var p Project
	if err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		p, err = loadProject(ctx, tx, tenant)
		return err
	}); err != nil || p.Status == "none" || p.Own {
		return err
	}
	c, err := s.platform(tenant.String())
	if err != nil {
		return err
	}
	id, name := p.ProjectID, p.ProjectName
	if id == "" {
		// Its making was cut short before its id was written down.
		found, err := c.findProject(ctx, s.Platform.Org, name)
		if err != nil || found == nil {
			return err
		}
		id = found.ID
	}
	info, err := c.project(ctx, id)
	if IsNotFound(err) || err == nil && (info.Status == "deleting" || info.Status == "deleted") {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Name != ProjectName(tenant) {
		return fmt.Errorf("%w: project %s is not one Taskiem made for this organisation", ErrProjectFailed, id)
	}
	op, err := c.deleteProject(ctx, id, info.Name)
	if IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.wait(ctx, c, op.ID)
}

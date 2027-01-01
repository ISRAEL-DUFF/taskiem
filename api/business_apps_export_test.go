package api

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CustomerCommands are the commands of the tools a business's customers are
// offered in their chat with it.
func (s *Server) CustomerCommands(ctx context.Context, tenant uuid.UUID) (out []string, err error) {
	err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		tools, err := s.customerToolsFit(ctx, tx, tenant)
		for _, t := range tools {
			out = append(out, t.Command)
		}
		return err
	})
	return out, err
}

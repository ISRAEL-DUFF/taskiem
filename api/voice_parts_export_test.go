package api

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// VoiceBeforePart runs f before each thing of one recording is read, until
// stop.
func VoiceBeforePart(f func(tenant uuid.UUID, part int)) (stop func()) {
	voicePartHook.Store(&f)
	return func() { voicePartHook.Store(nil) }
}

// ChatVoiceGiveBack gives back a chat voice note's count, as when it could
// not be heard.
func (s *Server) ChatVoiceGiveBack(ctx context.Context, tenant, heard uuid.UUID) {
	s.chatVoiceGiveBack(ctx, &chat{tenant: tenantRef{ID: tenant}}, heard)
}

// VoiceOverToday is how many of a business's recordings were kept over the
// allowance today, deleted ones included.
func (s *Server) VoiceOverToday(ctx context.Context, tenant, user uuid.UUID) (int, error) {
	var n int
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		u, err := voiceUseTx(ctx, tx, tenant, user)
		n = u.overToday
		return err
	})
	return n, err
}

package api

import (
	"context"

	"github.com/google/uuid"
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

package api

import "github.com/google/uuid"

// VoiceBeforePart runs f before each thing of one recording is read, until
// stop.
func VoiceBeforePart(f func(tenant uuid.UUID, part int)) (stop func()) {
	voicePartHook.Store(&f)
	return func() { voicePartHook.Store(nil) }
}

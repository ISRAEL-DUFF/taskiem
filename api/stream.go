package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// runStreamsPerActor is how many run streams one person, key or end
// user holds open: each one reads the run's history three times a second.
const runStreamsPerActor = 8

// streamViewer is who opened a long-lived stream, and when they were last
// signed in again. A stream outlives the request's first check by up to
// half an hour, so every pageLiveRecheck (30 seconds) the request's own
// session, key or token is resolved again: ended ("sign out everywhere",
// a phone removed, a password changed), moved, held to a passkey, or its
// person no longer in the business, and the stream closes (security
// review CHAN-10, CUST-3; the pages' stream does the same, pages_live.go).
type streamViewer struct {
	tenant, actor uuid.UUID
	endUser, ok   bool
	checked       time.Time
}

// streamViewerOf is the request's viewer, as it was signed in just now.
func (s *Server) streamViewerOf(r *http.Request) *streamViewer {
	v := &streamViewer{checked: time.Now()}
	if p := principalFrom(r.Context()); p != nil && p.EndUser != nil {
		v.endUser, v.ok = true, true
		return v
	}
	if p, err := s.resolve(r); err == nil && p != nil {
		v.tenant, v.actor, v.ok = p.TenantID, liveActor(p), true
	}
	return v
}

// streamStill reports whether the stream may go on: true between checks;
// at a check, whether the viewer is still signed in as they were and
// holds perms.
func (s *Server) streamStill(r *http.Request, v *streamViewer, perms ...string) bool {
	if time.Since(v.checked) < s.pageLiveRecheck() {
		return true
	}
	v.checked = time.Now()
	if !v.ok {
		return false
	}
	if v.endUser {
		_, _, _, err := s.resolveEndUser(r)
		return err == nil
	}
	p, err := s.resolve(r)
	if err != nil || p == nil || p.TenantID != v.tenant || liveActor(p) != v.actor || p.PasskeyRequired {
		return false
	}
	for _, perm := range perms {
		if !p.Can(perm) {
			return false
		}
	}
	return true
}

// streamRun sends a run's events as they are recorded, as server-sent
// events (spec 15.1, live view): each event's id is its sequence number,
// so a reconnecting client (Last-Event-ID, or ?after=) misses nothing.
// Personal data stays sealed. The stream ends with an "end" event once
// the run has ended and every event is sent, and closes after half an
// hour, at shutdown, or when its viewer is no longer signed in or may no
// longer read runs (streamStill); clients reconnect. One person holds
// runStreamsPerActor at once.
func (s *Server) streamRun(w http.ResponseWriter, r *http.Request) {
	ref, _, err := s.runRef(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	viewer := s.streamViewerOf(r)
	var perms []string
	actor := viewer.actor
	if p := principalFrom(r.Context()); p.EndUser != nil {
		actor = p.EndUser.ID
	} else {
		perms = []string{PermRunRead}
	}
	release, ok := s.runGate.acquireN(actor, runStreamsPerActor, "person")
	if !ok {
		w.Header().Set("Retry-After", "30")
		writeErr(w, http.StatusTooManyRequests, "too many runs are open live: close another, or read the run again instead")
		return
	}
	defer release()
	after, _ := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64)
	if v, err := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64); err == nil && v > after {
		after = v
	}
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no") // proxies must not buffer the stream
	w.WriteHeader(http.StatusOK)
	write := func(format string, args ...any) error {
		_ = rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			return err
		}
		return rc.Flush()
	}
	if write("retry: 2000\n\n") != nil {
		return
	}
	ctx := r.Context()
	deadline := time.Now().Add(30 * time.Minute)
	poll := time.NewTicker(300 * time.Millisecond)
	defer poll.Stop()
	lastWrite := time.Now()
	for time.Now().Before(deadline) {
		if !s.streamStill(r, viewer, perms...) {
			return
		}
		events, err := s.Store.HistoryAfter(ctx, ref, after, 500)
		if err != nil {
			if ctx.Err() == nil {
				s.Logger.Error("run stream", "run", ref.ID, "err", err)
			}
			return
		}
		ended := false
		for _, e := range events {
			b, _ := json.Marshal(e)
			if write("id: %d\nevent: run_event\ndata: %s\n\n", e.Seq, b) != nil {
				return
			}
			after, lastWrite = e.Seq, time.Now()
			ended = ended || e.IsTerminal()
		}
		if ended {
			_ = write("event: end\ndata: {}\n\n")
			return
		}
		if time.Since(lastWrite) > 15*time.Second {
			if write(": keep-alive\n\n") != nil {
				return
			}
			lastWrite = time.Now()
		}
		select {
		case <-ctx.Done():
			return
		case <-s.done():
			return
		case <-poll.C:
		}
	}
}

// done is closed when the server shuts down, ending long-lived streams.
func (s *Server) done() <-chan struct{} {
	if s.Done == nil {
		return nil
	}
	return s.Done
}

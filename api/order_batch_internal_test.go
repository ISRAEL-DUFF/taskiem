package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A linked order's step that waits for the owner (a price below the
// floor) answers 202: in a batch it is not moved, and says why.
func TestSubCallWaitingIsNotMoved(t *testing.T) {
	s := &Server{}
	r := httptest.NewRequest(http.MethodPost, "/v1/orders/batch", nil)
	waiting := func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusAccepted, map[string]any{"waiting": "owner", "why": []string{"Rice under its floor"}})
	}
	if why := s.subCall(r, waiting, nil, map[string]any{}); why != "It waits for the owner to agree the price." {
		t.Errorf("waiting: %q", why)
	}
	done := func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, map[string]any{}) }
	if why := s.subCall(r, done, nil, map[string]any{}); why != "" {
		t.Errorf("done: %q", why)
	}
	refused := func(w http.ResponseWriter, _ *http.Request) { writeErr(w, http.StatusConflict, "it is already ready") }
	if why := s.subCall(r, refused, nil, map[string]any{}); why != "It is already ready." {
		t.Errorf("refused: %q", why)
	}
}

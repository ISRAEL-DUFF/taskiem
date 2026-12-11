package api

// The recycled-number check (docs/spec/taskiem-for-everyone.md §5.4,
// security review AUTH-3; migration 01581). Phone companies give a number
// unused for months to someone else, who then receives its codes. An
// account not used for 180 days is held when a code signs in to it: a
// session made by a code to the phone or chat then opens nothing of the
// account, on the person's own side or in a business, until
//
//   - its device gives a second proof (a passkey, a link to the account's
//     email, the password), where the account has one to give; or
//   - for an account with none, numberWait after the person says the
//     number is still theirs (POST /v1/me/number-check).
//
// A session made another way (a password, a passkey, single sign-on) is
// not held: it did not rest on the number.

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// numberWait is how long an account with no second proof to give stays
// shut after its person says a held number is still theirs.
const numberWait = 30 * 24 * time.Hour

// numberHeldRoutes are all a held session reaches: who it is, the second
// proofs, its answer and signing out.
var numberHeldRoutes = regexp.MustCompile(`^(GET /v1/me|POST /v1/me/terms|POST /v1/me/number-check|POST /v1/auth/logout|` +
	`POST /v1/auth/second-proof/(email/start|email/verify|password|passkey/options|passkey))$`)

// numberHold is an account's hold as a session meets it.
type numberHold struct {
	held    bool
	mineAt  *time.Time
	opensAt *time.Time // for an account with no second proof, once it said "mine"
	ways    secondProofWays
}

// numberHoldOf is the hold on p's account for this session: none for a
// session not made by a code, on a device with a second proof (the hold
// is then lifted: the number's holder proved to be the account's person),
// or once the wait is over.
func (s *Server) numberHoldOf(r *http.Request, p *Principal) (numberHold, error) {
	var h numberHold
	if p == nil || !codeSession(p) || p.UserID == uuid.Nil {
		return h, nil
	}
	ctx := r.Context()
	rows, err := s.Store.Pool.Query(ctx, `SELECT held_at, mine_at FROM taskiem_auth_number_hold($1)`, p.UserID)
	if err != nil {
		return h, err
	}
	var heldAt time.Time
	found := false
	for rows.Next() {
		if err := rows.Scan(&heldAt, &h.mineAt); err != nil {
			rows.Close()
			return h, err
		}
		found = true
	}
	rows.Close()
	if err := rows.Err(); err != nil || !found {
		return h, err
	}
	st, err := s.proofStateOf(r, p)
	if err != nil {
		return h, err
	}
	h.ways = st.ways
	release := st.deviceProved
	if !release && !st.ways.any() && h.mineAt != nil {
		at := h.mineAt.Add(numberWait)
		h.opensAt = &at
		release = !time.Now().Before(at)
	}
	if release {
		if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_number_release($1)`, p.UserID); err != nil {
			return h, err
		}
		_ = s.auditEverywhere(ctx, p.UserID, "auth.number_check_passed", map[string]any{"second_proof": st.deviceProved, "ip": clientIP(r)})
		return numberHold{}, nil
	}
	h.held = true
	return h, nil
}

// numberHeldOut is what a held session is told on every other route.
func numberHeldOut(w http.ResponseWriter, h numberHold) {
	msg := "This account has not been used for a long time, so a code to its number is not enough. Prove it is you another way: a passkey, a link to your email or your password."
	if !h.ways.any() {
		msg = "This account has not been used for a long time, so a code to its number is not enough. Tell us whether the number is still yours."
		if h.opensAt != nil {
			msg = "This account has not been used for a long time. It opens after a waiting period, or at once when you add a way to sign in from a device that is still signed in."
		}
	}
	out := map[string]any{"error": msg, "number_check_required": true, "ways": h.ways}
	if h.opensAt != nil {
		out["opens_at"] = h.opensAt.UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusForbidden, out)
}

// numberCheckOut is the account's hold as /v1/me says it.
func numberCheckOut(h numberHold) map[string]any {
	out := map[string]any{"required": h.held, "answered": h.mineAt != nil}
	if h.opensAt != nil {
		out["opens_at"] = h.opensAt.UTC().Format(time.RFC3339)
	}
	return out
}

// numberGate refuses a held session every route but numberHeldRoutes; it
// reports whether the request may go on.
func (s *Server) numberGate(w http.ResponseWriter, r *http.Request, p *Principal) bool {
	if !codeSession(p) || numberHeldRoutes.MatchString(r.Method+" "+strings.TrimSuffix(r.URL.Path, "/")) {
		return true
	}
	h, err := s.numberHoldOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return false
	}
	if h.held {
		numberHeldOut(w, h)
		return false
	}
	return true
}

// numberCheck is POST /v1/me/number-check ({answer: "mine"}): the person
// says a held number is still theirs. With a second proof to give, they
// give it (the second-proof routes); with none, the account opens
// numberWait later. 200 {required, answered, opens_at?, ways}.
func (s *Server) numberCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.Agent != nil {
		writeErr(w, http.StatusForbidden, "a phone belongs to a person, not an API key")
		return
	}
	var req struct {
		Answer string `json:"answer"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Answer != "mine" {
		writeErr(w, http.StatusBadRequest, `answer is "mine": the number is still yours`)
		return
	}
	h, err := s.numberHoldOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if h.held && h.mineAt == nil {
		var at *time.Time
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_number_mine($1)`, p.UserID).Scan(&at); err != nil {
			s.fail(w, r, err)
			return
		}
		_ = s.auditEverywhere(ctx, p.UserID, "auth.number_check_mine", map[string]any{"ip": clientIP(r)})
		if h, err = s.numberHoldOf(r, p); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	out := numberCheckOut(h)
	out["ways"] = h.ways
	writeJSON(w, http.StatusOK, out)
}

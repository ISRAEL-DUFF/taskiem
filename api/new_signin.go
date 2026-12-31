package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A new sign-in, told (docs/spec/chat-push.md, "What a phone shows"): a
// sign-in on a phone or a browser the person has not signed in on is pushed
// to their phones, always, with "It was me" and "Not me", which opens their
// settings, where one press signs every other device out. Nothing is told
// of a device they signed in on before, nor to anyone with no phone or
// browser taking pushes (a sign-in by chat is also said there: chat_signin.go).

// securePath is the page "Not me" opens.
const securePath = "/you/settings/secure"

// tellNewSignin tells the person of the sign-in just made, when its device
// is new to them. Called once it is made, before the answer is written (a
// browser is given its cookie here).
func (s *Server) tellNewSignin(w http.ResponseWriter, r *http.Request, user uuid.UUID, bearer bool) {
	where, app := "", (*uuid.UUID)(nil)
	if d := deviceOf(r.Context()); d != nil {
		where, app = d.Name, &d.ID
	} else {
		where = uaSummary(r.UserAgent())
	}
	// A client that is neither a phone app nor a browser is never known.
	if key := s.signinDeviceKey(w, r, bearer); key != nil {
		var isNew bool
		if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_device_new($1, $2, $3)`, user, key, app).Scan(&isNew); err != nil {
			s.Logger.Warn("a sign-in's device not looked up", "err", err)
			return
		}
		if !isNew {
			return
		}
	}
	body := strings.TrimPrefix(where+", "+time.Now().In(storefront.Lagos).Format("15:04"), ", ")
	s.background(r.Context(), "new sign-in told", func(ctx context.Context) {
		if _, err := s.PersonPusher().PushPerson(ctx, user, chatlinks.PersonPush{Title: "New sign-in to your account", Body: body, Link: securePath, Tag: "signin:" + uuid.NewString(),
			Look: push.Look{Sign: push.SignLock, Buttons: []push.Button{{Label: "It was me"}, {Label: "Not me", Link: securePath}}}}); err != nil {
			s.Logger.Warn("a new sign-in not told", "err", err)
		}
	})
}

// signOutOthers is POST /v1/me/sign-out-others: every other phone and
// browser the person is signed in on is signed out, in every business and
// on their own side; this one stays.
func (s *Server) signOutOthers(w http.ResponseWriter, r *http.Request) {
	p, ctx := principalFrom(r.Context()), r.Context()
	if p.UserID == uuid.Nil || p.Invitee {
		writeErr(w, http.StatusForbidden, "sign-ins belong to a person")
		return
	}
	var n int
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_revoke_sessions($1, $2)`, p.UserID, hashToken(sessionToken(r))).Scan(&n); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.auditEverywhere(ctx, p.UserID, "auth.signout_everywhere", map[string]any{"sessions": n, "kept": "this one", "ip": clientIP(r)}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"signed_out": n})
}

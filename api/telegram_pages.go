package api

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/telegram"
)

// Pages inside Telegram (docs/spec/business-apps.md §6.7): what a business
// app's card cannot do with a button of the chat (a form, a company's PIN,
// a payment's PIN, an app's home) opens a page of Taskiem's, in Telegram's
// own window. Telegram signs who opened it; the page has no session, no
// cookie, and reaches only what follows.

// miniAppMethod is how such a page's calls are signed in.
const miniAppMethod = "telegram_mini_app"

// initDataHeader carries what Telegram signed.
const initDataHeader = "X-Telegram-Init-Data"

// tgPageRoutes are all a page inside Telegram may call: the person's apps,
// used but not changed or removed; their cards; paying what an app asks for,
// with their PIN, never setting one.
var tgPageRoutes = regexp.MustCompile(`^(GET|POST) /v1/me/apps$|^GET /v1/me/apps/find$|^GET /v1/me/apps/[a-z0-9]+(/home|/sent)?$|^POST /v1/me/apps/[a-z0-9]+/(report|link)$|` +
	`^POST /v1/me/apps/[a-z0-9]+/commands/[a-z0-9-]+(/choices/[a-z0-9_]+)?$|^POST /v1/me/app-requests/[^/]+/(open|confirm|cancel|answer|pin|code|say)$|^GET /v1/me/app-photos/[^/]+$|` +
	`^POST /v1/me/app-payments/[^/]+/transfer$|^POST /v1/me/app-buttons/[^/]+$|^GET /v1/me/app-cards/[^/]+$|^POST /v1/discover/apps$|^GET /v1/discover/apps/[^/]+$|` +
	`^GET /v1/me/app-agreements(/[^/]+)?$|^POST /v1/me/app-agreements/[^/]+/(agree|decline|stop|price)$|^POST /v1/me/app-agreement-payments/[^/]+/(skip|unskip)$|` +
	`^GET /v1/me/pin$|^GET /v1/me/wallet$|^GET /v1/me/payments/balance$|^POST /v1/me/payments$|^GET /v1/me/payments/[^/]+(/receipt)?$|^POST /v1/me/payments/[^/]+/(confirm|cancel)$`)

// tgPagePerson is who a page inside Telegram is for: nil for a request
// that is not one, or not proved by Telegram, or that such a page may not
// make.
func (s *Server) tgPagePerson(r *http.Request) (*Principal, error) {
	data := r.Header.Get(initDataHeader)
	if data == "" || s.Telegram == nil {
		return nil, nil
	}
	if !tgPageRoutes.MatchString(r.Method + " " + strings.TrimSuffix(r.URL.Path, "/")) {
		return nil, nil
	}
	id, err := telegram.VerifyInitData(s.Telegram.Config.BotToken, data, miniAppInitDataAge, time.Now())
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	user, err := s.Telegram.UserOf(ctx, id)
	if err != nil || user == uuid.Nil {
		return nil, err
	}
	if shut, err := s.chatShut(ctx, user, "telegram"); shut || err != nil {
		return nil, err
	}
	return &Principal{UserID: user, Permissions: map[string]bool{}, Personal: true, AuthMethod: miniAppMethod}, nil
}

// errTGPagePays refuses, on a page inside Telegram, any payment but what an
// app asked for.
var errTGPagePays = refusePay(http.StatusForbidden, "in_taskiem", "Only what an app asks for is paid here. Open Taskiem to pay this one.")

// tgPagePays holds a page inside Telegram to the payments apps asked for:
// another of the person's payments is not there.
func (s *Server) tgPagePays(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v := chi.URLParam(r, "id")
		if p := principalFrom(r.Context()); p == nil || p.AuthMethod != miniAppMethod || v == "" {
			h(w, r)
			return
		}
		ofApp := false
		if id, err := uuid.Parse(v); err == nil {
			if err := s.tx(r, func(tx pgx.Tx) error {
				return tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM you_pays WHERE payment_id = $1 AND kind = 'app')`, id).Scan(&ofApp)
			}); err != nil {
				s.fail(w, r, err)
				return
			}
		}
		if !ofApp {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		h(w, r)
	}
}

// pinInTelegram says why a payment cannot be confirmed on a page inside
// Telegram, which asks for the PIN and never a passkey, and what to do.
func pinInTelegram(why, words string) string {
	switch why {
	case "no_pin":
		return "You have no Taskiem PIN yet. Make one in Taskiem, or pay this there."
	case "pin_limit":
		words, _, _ = strings.Cut(words, ": use your passkey")
		return words + ". Open Taskiem to pay this one."
	case "pin_locked":
		words, _, _ = strings.Cut(words, ". Use your passkey")
		return words + ". You can pay this in Taskiem."
	}
	return "This one is confirmed with your passkey. Open Taskiem to pay it."
}

// getAppCard is GET /v1/me/app-cards/{id}: one card of the person's Taskiem
// chat, as it stands now, for the page a chat app's button opens.
func (s *Server) getAppCard(w http.ResponseWriter, r *http.Request) {
	m, _, err := s.keptAppCard(r.Context(), principalFrom(r.Context()), chi.URLParam(r, "id"))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": m})
}

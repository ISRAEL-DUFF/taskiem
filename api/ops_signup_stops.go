package api

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/net/publicsuffix"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/switches"
)

// Sign-ups staff block (docs/operator-console.md#block-sign-ups): an email
// domain, beside the throwaway ones built in, and one way in at a time,
// paused while it is abused (migration 02230). Someone who has an account
// is stopped from nothing.

// signupWays are the ways in that can be paused, as signup_tries has them.
var signupWays = []string{"signup", "phone", "app", "whatsapp", "telegram", "slack", "agent"}

const (
	signupPausedWords    = "New accounts can't be made this way for now. Try again later, or sign up another way."
	signupAllPausedWords = "New accounts can't be made for now. Try again later."
)

// signupAllPaused is that every way is paused (ops_switches.go), so that
// nobody is sent to another.
func (s *Server) signupAllPaused(ctx context.Context) bool {
	off, err := switches.Off(ctx, s.Store.Pool)
	return err == nil && off[switches.Switch{What: switches.Signup}]
}

func (s *Server) signupPausedSay(ctx context.Context) string {
	if s.signupAllPaused(ctx) {
		return signupAllPausedWords
	}
	return signupPausedWords
}

// commonMail is where so many people have their mail that blocking it
// would stop most sign-ups: the way in is paused instead.
var commonMail = []string{"gmail.com", "googlemail.com", "yahoo.com", "yahoo.co.uk", "ymail.com", "rocketmail.com", "outlook.com", "hotmail.com", "live.com", "msn.com",
	"icloud.com", "me.com", "mac.com", "aol.com", "proton.me", "protonmail.com", "zoho.com", "zohomail.com", "gmx.com", "mail.com", "taskiem.com"}

var signupDomain = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)

// domainAndAbove is a domain and each it is under: "a.b.com", "b.com", "com".
func domainAndAbove(domain string) []string {
	domain = strings.ToLower(strings.TrimSuffix(domain, "."))
	out := []string{domain}
	for {
		_, rest, ok := strings.Cut(domain, ".")
		if !ok {
			return out
		}
		domain = rest
		out = append(out, domain)
	}
}

// emailBlocked is whether nobody may sign up with an address at domain, nor
// add one to their account: a throwaway one, the operator's, or one staff
// blocked.
func (s *Server) emailBlocked(ctx context.Context, domain string) (bool, error) {
	if s.blockedDomain(domain) {
		return true, nil
	}
	var blocked bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_signup_domain_blocked($1)`, domainAndAbove(domain)).Scan(&blocked)
	return blocked, err
}

// signupPaused is whether staff paused a way in; the try is counted.
func (s *Server) signupPaused(ctx context.Context, way, who string) (bool, error) {
	var paused bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_signup_paused($1)`, way).Scan(&paused); err != nil {
		return false, err
	}
	if paused {
		s.signupTried(ctx, way, "paused", who)
	}
	return paused, nil
}

type opsSignupStop struct {
	What   string    `json:"what"`
	Name   string    `json:"name"`
	Reason string    `json:"reason"`
	By     string    `json:"by"`
	At     time.Time `json:"at"`
}

// opsSignupStops is GET /v1/ops/signups/stops.
func (s *Server) opsSignupStops(w http.ResponseWriter, r *http.Request) {
	var out []opsSignupStop
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		out, err = opsRows[opsSignupStop](r.Context(), tx, `SELECT what, name, reason, by, at FROM taskiem_ops_signup_stops()`)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stops": out})
}

// opsSignupStop is POST /v1/ops/signups/{stop|allow} {what, name, reason}:
// what is "way" or "domain".
func (s *Server) opsSignupStop(w http.ResponseWriter, r *http.Request) {
	action := chi.URLParam(r, "action")
	if action != "stop" && action != "allow" {
		writeErr(w, http.StatusNotFound, "the action is stop or allow")
		return
	}
	var req struct {
		What   string     `json:"what"`
		Name   string     `json:"name"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	name := strings.ToLower(strings.TrimSpace(req.Name))
	switch req.What {
	case "way":
		if !slices.Contains(signupWays, name) {
			writeErr(w, http.StatusUnprocessableEntity, "that is not a way to sign up")
			return
		}
	case "domain":
		if at := strings.LastIndexByte(name, '@'); at >= 0 {
			name = name[at+1:]
		}
		if len(name) > 253 || !signupDomain.MatchString(name) {
			writeErr(w, http.StatusUnprocessableEntity, "type the part of the email after the @, such as example.com")
			return
		}
		if suffix, _ := publicsuffix.PublicSuffix(name); action == "stop" && suffix == name {
			writeErr(w, http.StatusUnprocessableEntity, name+" is the ending of many people's addresses. Type the whole part after the @.")
			return
		}
		if action == "stop" && slices.Contains(commonMail, name) {
			writeErr(w, http.StatusUnprocessableEntity, "Too many people have their email at "+name+" to block it. Pause signing up by email instead.")
			return
		}
	default:
		writeErr(w, http.StatusUnprocessableEntity, "what is way or domain")
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.signup."+action, req.What+"/"+name) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		var did bool
		var err error
		if action == "stop" {
			err = tx.QueryRow(ctx, `SELECT taskiem_ops_signup_stop($1, $2, $3, $4)`, req.What, name, reason, o.Actor()).Scan(&did)
		} else {
			err = tx.QueryRow(ctx, `SELECT taskiem_ops_signup_allow($1, $2)`, req.What, name).Scan(&did)
		}
		if err != nil {
			return err
		}
		if !did {
			return refuse("it is so already")
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.signup."+action, req.What+"/"+name, map[string]any{"reason": reason})
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

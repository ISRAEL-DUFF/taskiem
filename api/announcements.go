package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/ops"
)

// What Taskiem tells everyone in the app (decision 0096,
// docs/operator-console.md#announcements): one of the staff writes it,
// another agrees, and it shows at the top of the web app and in the phone
// app until its last day. Either takes it down alone.

// announcementOut is the announcement a person is shown.
type announcementOut struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Words string    `json:"words"`
	Link  *string   `json:"link,omitempty"`
	Until time.Time `json:"until"`
	// Seen is that they were shown it before.
	Seen bool `json:"seen"`
}

// audiencesOf is whose announcements p sees where they are now: none for a
// key, an embed app's user, or a white-label partner's business.
func (s *Server) audiencesOf(ctx context.Context, tx pgx.Tx, p *Principal) ([]string, error) {
	switch {
	case p.UserID == uuid.Nil || p.EndUser != nil || p.KeyID != uuid.Nil:
		return nil, nil
	case p.TenantID == uuid.Nil:
		return []string{"everyone"}, nil
	}
	var white bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_tenant_white_label($1)`, p.TenantID).Scan(&white); err != nil || white {
		return nil, err
	}
	if slices.Contains(p.Roles, "owner") || slices.Contains(p.Roles, "admin") {
		return []string{"owners", "team", "everyone"}, nil
	}
	return []string{"team", "everyone"}, nil
}

// asWhereTx runs fn in the scope of where the person is: a business, or
// none (their own side).
func (s *Server) asWhereTx(r *http.Request, p *Principal, fn func(pgx.Tx) error) error {
	if p.TenantID == uuid.Nil {
		return pgx.BeginFunc(r.Context(), s.Store.Pool, fn)
	}
	return s.tx(r, fn)
}

// myAnnouncement is GET /v1/me/announcement: the one showing now, unless
// they closed it.
func (s *Server) myAnnouncement(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var out *announcementOut
	if err := s.asWhereTx(r, p, func(tx pgx.Tx) error {
		who, err := s.audiencesOf(ctx, tx, p)
		if err != nil || who == nil {
			return err
		}
		var a announcementOut
		err = tx.QueryRow(ctx, `SELECT id, title, words, link, ends_at, seen FROM taskiem_announcement($1, $2)`, p.UserID, who).
			Scan(&a.ID, &a.Title, &a.Words, &a.Link, &a.Until, &a.Seen)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		out = &a
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	answer := map[string]any{}
	if out != nil {
		answer["announcement"] = out
	}
	writeJSON(w, http.StatusOK, answer)
}

// seeAnnouncement is POST /v1/me/announcement/{id} {closed}: that they were
// shown it, or closed it for good.
func (s *Server) seeAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such announcement")
		return
	}
	var req struct {
		Closed bool `json:"closed"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, p := r.Context(), principalFrom(r.Context())
	var showing bool
	if err := s.asWhereTx(r, p, func(tx pgx.Tx) error {
		who, err := s.audiencesOf(ctx, tx, p)
		if err != nil || who == nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT taskiem_announcement_seen($1, $2, $3, $4)`, id, p.UserID, who, req.Closed).Scan(&showing)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !showing {
		writeErr(w, http.StatusNotFound, "this announcement is not showing")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) opsAnnouncementRoutes(r chi.Router) {
	r.Get("/announcements", s.opsAnnouncements)
	r.Post("/announcements/{id}/stop", s.opsAnnouncementStop)
}

type opsAnnouncement struct {
	ID         uuid.UUID  `json:"id"`
	Title      string     `json:"title"`
	Words      string     `json:"words"`
	Link       *string    `json:"link"`
	Audience   string     `json:"audience"` // owners, team or everyone
	From       time.Time  `json:"from"`
	Until      time.Time  `json:"until"`
	AskedBy    string     `json:"asked_by"`
	ApprovedBy string     `json:"approved_by"`
	PostedAt   time.Time  `json:"posted_at"`
	StoppedAt  *time.Time `json:"stopped_at"`
	StoppedBy  *string    `json:"stopped_by"`
	StoppedWhy *string    `json:"stopped_why"`
	People     int64      `json:"people"` // who saw it
	Closed     int64      `json:"closed"`
	Reached    int64      `json:"reached"` // businesses where someone it is for saw it
	Businesses int64      `json:"businesses"`
}

func opsAnnouncementsTx(ctx context.Context, tx pgx.Tx) ([]opsAnnouncement, error) {
	return opsRows[opsAnnouncement](ctx, tx, `SELECT * FROM taskiem_ops_announcements()`)
}

// opsAnnouncements is GET /v1/ops/announcements: every one, and how many it
// reached.
func (s *Server) opsAnnouncements(w http.ResponseWriter, r *http.Request) {
	var list []opsAnnouncement
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsAnnouncementsTx(r.Context(), tx)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"announcements": list,
		"asked": slices.ContainsFunc(asked, func(q ops.Request) bool { return q.Kind == "announcement.post" })})
}

// opsAnnouncementStop is POST /v1/ops/announcements/{id}/stop {reason}: down
// at once, by one of the staff.
func (s *Server) opsAnnouncementStop(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "announcement")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.announcement.stop", id.String())
	if !ok {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	var title *string
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_announcement_stop($1, $2, $3)`, id, reason, actor).Scan(&title); err != nil {
			return err
		}
		if title == nil {
			return fmt.Errorf("%w: it is not showing any more", errConflict)
		}
		return ops.AuditTx(ctx, tx, actor, "ops.announcement.stop", id.String(), map[string]any{"reason": reason, "title": *title})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.background(ctx, "an announcement taken down", func(ctx context.Context) {
		s.mailStaffWho(ctx, ops.Announce, "An announcement was taken down",
			fmt.Sprintf("%s took down “%s”: %s\n\nAnnouncements: %s\n", strings.TrimPrefix(actor, "operator:"), *title, reason, s.PublicURL+"/ops/announcements"))
	})
	w.WriteHeader(http.StatusNoContent)
}

// announcement is what a request to post one says.
type announcement struct {
	Title    string `json:"title"`
	Words    string `json:"words"`
	Link     string `json:"link,omitempty"`
	Audience string `json:"audience"`
	From     string `json:"from,omitempty"` // the first day, in Lagos; empty is once it is approved
	Until    string `json:"until"`          // the last day
}

const announceDays = 60

// times is when it starts and ends, as Lagos reads the days: from now when
// its first day has come.
func (a announcement) times(now time.Time) (from, until time.Time, err error) {
	from = now
	if a.From != "" {
		if from, err = time.ParseInLocation(time.DateOnly, a.From, lagos()); err != nil {
			return from, until, fmt.Errorf("%w: choose the first day it shows", errBadRequest)
		}
		if from.Before(now) {
			from = now
		}
	}
	last, err := time.ParseInLocation(time.DateOnly, a.Until, lagos())
	if err != nil {
		return from, until, fmt.Errorf("%w: choose the last day it shows", errBadRequest)
	}
	until = last.AddDate(0, 0, 1)
	switch {
	case !until.After(now):
		return from, until, refuse("its last day has passed")
	case !until.After(from):
		return from, until, refuse("its last day is before its first")
	case until.After(from.AddDate(0, 0, announceDays+1)):
		return from, until, refuse("an announcement shows for at most %d days", announceDays)
	}
	return from, until, nil
}

// clean puts the words on one line each, and refuses what a banner cannot
// show.
func (a *announcement) clean() error {
	a.Title, a.Words, a.Link = strings.Join(strings.Fields(a.Title), " "), strings.Join(strings.Fields(a.Words), " "), strings.TrimSpace(a.Link)
	hidden := func(s string) bool {
		return !utf8.ValidString(s) || strings.ContainsFunc(s, func(r rune) bool {
			return unicode.IsControl(r) || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
		})
	}
	switch {
	case a.Title == "" || utf8.RuneCountInString(a.Title) > 60:
		return fmt.Errorf("%w: give it a title of up to 60 characters", errBadRequest)
	case a.Words == "" || utf8.RuneCountInString(a.Words) > 400:
		return fmt.Errorf("%w: say it in up to 400 characters", errBadRequest)
	case hidden(a.Title) || hidden(a.Words):
		return fmt.Errorf("%w: it has characters nobody can see: type it again", errBadRequest)
	case !slices.Contains([]string{"owners", "team", "everyone"}, a.Audience):
		return fmt.Errorf("%w: say who it is for", errBadRequest)
	}
	if a.Link != "" {
		u, err := url.Parse(a.Link)
		// Scheme is in small letters whatever was typed ("HTTPS://"), and kept so.
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(a.Link) > 500 || hidden(a.Link) || strings.ContainsAny(a.Link, " \t") {
			return fmt.Errorf("%w: a link is a web address that starts with https://", errBadRequest)
		}
		a.Link = u.Scheme + a.Link[len(u.Scheme):]
	}
	return nil
}

func errAnnouncementClash(x opsAnnouncement) error {
	return refuse("“%s” shows until %s: one shows at a time, so take it down first, or start this one after it", x.Title, x.Until.Add(-time.Second).In(lagos()).Format("2 January"))
}

// opsAnnouncementPost shows an announcement to everyone it is for. It can be
// taken down, so an Owner alone posts it at once.
var opsAnnouncementPost = opsRequestKind{title: "Tell everyone in the app", ask: ops.Announce, approve: ops.Announce,
	check: func(s *Server, r *http.Request, _ string, detail json.RawMessage) (string, string, any, error) {
		var a announcement
		if err := json.Unmarshal(detail, &a); err != nil {
			return "", "", nil, fmt.Errorf("%w: the announcement cannot be read", errBadRequest)
		}
		if err := a.clean(); err != nil {
			return "", "", nil, err
		}
		from, until, err := a.times(time.Now())
		if err != nil {
			return "", "", nil, err
		}
		err = platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
			list, err := opsAnnouncementsTx(r.Context(), tx)
			for _, x := range list {
				if err == nil && x.StoppedAt == nil && x.From.Before(until) && from.Before(x.Until) {
					return errAnnouncementClash(x)
				}
			}
			return err
		})
		return "new", a.Title, a, err
	},
	do: func(_ *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		var a announcement
		if err := json.Unmarshal(q.Detail, &a); err != nil {
			return nil, err
		}
		from, until, err := a.times(time.Now())
		if err != nil {
			return nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `SELECT taskiem_ops_announcement_post($1, $2, $3, $4, $5, $6, $7, $8)`,
			a.Title, a.Words, a.Link, a.Audience, from, until, "operator:"+q.AskedBy, actor).Scan(&id)
		if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23P01" {
			return nil, refuse("another announcement shows on some of these days: take it down first, or refuse this one")
		}
		if err != nil {
			return nil, err
		}
		return nil, ops.AuditTx(ctx, tx, actor, "ops.announcement.post", id.String(),
			map[string]any{"reason": q.Reason, "title": a.Title, "audience": a.Audience, "until": a.Until, "asked_by": q.AskedBy, "request": q.ID})
	}}

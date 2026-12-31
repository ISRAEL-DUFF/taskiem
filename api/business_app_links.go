package api

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// An app's link, /a/gorro (docs/spec/business-apps.md §6.9): what it opens
// for anyone, its QR code for the business to print, and the offer of it in
// the business's own chats with people.

// appLinkCard is an app at its link, for anyone.
type appLinkCard struct {
	Handle string `json:"handle"`
	Name   string `json:"name"`
	About  string `json:"about"`
	Colour string `json:"colour"`
	// Business is who runs it, and CheckedAs the registered name Taskiem
	// checked.
	Business  string  `json:"business"`
	CheckedAs *string `json:"checked_as"`
	App       string  `json:"app,omitempty"`
	// ClosesOn is its last day, when one is set.
	ClosesOn *string `json:"closes_on,omitempty"`
}

// getAppLinkCard is GET /v1/app-links/{handle}, for anyone: 404 for a word
// nobody's app answers to now. Sixty a minute per address, so the words
// cannot be walked.
func (s *Server) getAppLinkCard(w http.ResponseWriter, r *http.Request) {
	if !s.limiter("app-link:"+limitIP(r), time.Minute, 60).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many links opened. Wait a minute, then try again.")
		return
	}
	out := appLinkCard{App: s.AppGetURL}
	var status string
	err := s.Store.Pool.QueryRow(r.Context(), `SELECT handle, document ->> 'name', document ->> 'about', COALESCE(document ->> 'colour', ''), business, checked_as, status, closes_on::text FROM taskiem_app_find($1)`,
		strings.ToLower(chi.URLParam(r, "handle"))).Scan(&out.Handle, &out.Name, &out.About, &out.Colour, &out.Business, &out.CheckedAs, &status, &out.ClosesOn)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && status != "live" {
		err = errNoApp
	}
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, http.StatusOK, out)
}

// businessAppQR is GET /v1/app/qr: the live app's link as a QR code, SVG or
// (?format=png) PNG.
func (s *Server) businessAppQR(w http.ResponseWriter, r *http.Request) {
	word := ""
	if err := s.tx(r, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(r.Context(), tx, principalFrom(r.Context()).TenantID, false)
		if err != nil {
			return err
		}
		if a.Live == nil || a.Status == "closed" {
			return customerSendErr{http.StatusConflict, "Publish your app first: until then its link opens nothing."}
		}
		var doc []byte
		if err := tx.QueryRow(r.Context(), `SELECT document FROM business_app_versions WHERE tenant_id = $1 AND version = $2`, principalFrom(r.Context()).TenantID, *a.Live).Scan(&doc); err != nil {
			return err
		}
		d, err := bizapps.Parse(doc)
		if err == nil {
			word = d.Handle
		}
		return err
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	link := strings.TrimSuffix(s.PublicURL, "/") + "/a/" + word
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Query().Get("format") == "png" {
		png, err := storefront.QRPNG(link)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png)
		return
	}
	svg, err := storefront.QRSVG(link)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = io.WriteString(w, svg)
}

// chatApp is the business's app, offered in a chat with it to someone who
// has not added it.
type chatApp struct {
	Handle string `json:"handle"`
	Name   string `json:"name"`
	About  string `json:"about"`
}

// appOffered is the app of a business to offer a person in their chat; nil
// for none, one switched off there, and one they have.
func (s *Server) appOffered(r *http.Request, person, tenant uuid.UUID) *chatApp {
	var out chatApp
	var added bool
	if err := db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT handle, name, about, added FROM taskiem_app_offered($1, $2)`, person, tenant).Scan(&out.Handle, &out.Name, &out.About, &added)
	}); err != nil || added {
		return nil
	}
	return &out
}

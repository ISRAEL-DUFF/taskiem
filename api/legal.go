package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/israel-duff/taskiem/engine/ops"
)

// The terms and the privacy notice (docs/operator-console.md#terms-and-privacy):
// an Owner writes one with the day it starts, a second person agrees, and
// from that day it is at /terms or /privacy, and people are asked to agree to
// it. The day is its version, so its words never change without it.

// legalTitles are the documents, and what each is called.
var legalTitles = map[string]string{"terms": "Terms", "privacy": "Privacy notice"}

// legalMarkup turns a text into a page's HTML: headings, lists, links and
// tables. HTML in it, and links that run something, are left out.
var legalMarkup = goldmark.New(goldmark.WithExtensions(extension.GFM))

func legalHTML(words string) (string, error) {
	var b bytes.Buffer
	err := legalMarkup.Convert([]byte(words), &b)
	return b.String(), err
}

func legalDay(at time.Time) string {
	return `<p class="day">In force from ` + at.Format("2 January 2006") + `</p>`
}

// legalPage is GET /terms and GET /privacy, and an earlier version of either
// with ?version=2027-01-15.
func (s *Server) legalPage(document string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var version *time.Time
		if v := r.URL.Query().Get("version"); v != "" {
			at, err := time.Parse(time.DateOnly, v)
			if err != nil {
				s.legalNone(w, r, document)
				return
			}
			version = &at
		}
		var at time.Time
		var words string
		var versions []time.Time
		err := s.Store.Pool.QueryRow(r.Context(), `SELECT version, words, versions FROM taskiem_legal_text($1, $2)`, document, version).Scan(&at, &words, &versions)
		if errors.Is(err, pgx.ErrNoRows) {
			s.legalNone(w, r, document)
			return
		}
		var body string
		if err == nil {
			body, err = legalHTML(words)
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		var b strings.Builder
		if len(versions) > 0 && at.Before(versions[0]) {
			fmt.Fprintf(&b, `<p class="note">This is an earlier version. <a href="/%s">Read the one in force now</a>.</p>`, document)
		}
		b.WriteString(legalDay(at) + body)
		if len(versions) > 1 {
			b.WriteString(`<hr><h2>Every version</h2><ul>`)
			for i, v := range versions {
				to := "/" + document
				if i > 0 {
					to += "?version=" + v.Format(time.DateOnly)
				}
				fmt.Fprintf(&b, `<li><a href="%s">From %s</a></li>`, to, v.Format("2 January 2006"))
			}
			b.WriteString(`</ul>`)
		}
		writeLegal(w, http.StatusOK, document, b.String())
	}
}

// legalNone answers where nothing is published here: the web app's own privacy
// notice, the page the server was set up with, or in words.
func (s *Server) legalNone(w http.ResponseWriter, r *http.Request, document string) {
	if document == "privacy" && r.URL.Query().Get("version") == "" && s.Static != nil {
		s.Static.ServeHTTP(w, r)
		return
	}
	if u := s.Terms.URL; document == "terms" && u != "" && r.URL.Query().Get("version") == "" && !strings.HasPrefix(u, strings.TrimRight(s.PublicURL, "/")+"/") {
		http.Redirect(w, r, u, http.StatusFound)
		return
	}
	writeLegal(w, http.StatusNotFound, document, `<p>There is nothing to read here yet.</p>`)
}

func writeLegal(w http.ResponseWriter, status int, document, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(legalDoc(document, body)))
}

// legalDoc is the whole page around a document's body.
func legalDoc(document, body string) string {
	other := "privacy"
	if document == other {
		other = "terms"
	}
	title := html.EscapeString(legalTitles[document])
	return fmt.Sprintf(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="color-scheme" content="light dark"><title>%s · Taskiem</title><style>%s</style></head>
<body><header><a href="/">Taskiem</a> <a href="/%s">%s</a></header><main><h1>%s</h1>%s</main></body></html>`,
		title, legalCSS, other, html.EscapeString(legalTitles[other]), title, body)
}

const legalCSS = `:root{--ink:#16211c;--soft:#4a5d55;--ground:#fff;--line:#dfe5df;--link:#0d5c43}
@media (prefers-color-scheme:dark){:root{--ink:#e8efe9;--soft:#a9b8b0;--ground:#0b1411;--line:#26332d;--link:#c8f169}}
*{box-sizing:border-box}body{margin:0;background:var(--ground);color:var(--ink);font:17px/1.6 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
header,main{max-width:720px;margin:0 auto;padding:16px 20px}header{display:flex;justify-content:space-between;border-bottom:1px solid var(--line);padding-block:20px}
header a:first-child{font-weight:700;color:var(--ink);text-decoration:none}main{padding-bottom:64px;overflow-wrap:break-word}
h1{font-size:1.9rem;line-height:1.2;margin:24px 0 4px}h2{font-size:1.3rem;margin:32px 0 8px}h3{font-size:1.08rem;margin:24px 0 4px}
a{color:var(--link)}.day{color:var(--soft);margin-top:0}.note{border:1px solid var(--line);border-radius:12px;padding:12px 16px}hr{border:0;border-top:1px solid var(--line);margin:40px 0 0}
table{display:block;overflow-x:auto;border-collapse:collapse}th,td{border:1px solid var(--line);padding:8px 10px;text-align:left;vertical-align:top}`

func (s *Server) opsLegalRoutes(r chi.Router) {
	r.Get("/legal", s.opsLegal)
	r.Post("/legal/preview", s.opsLegalPreview)
	r.Post("/legal/{id}/withdraw", s.opsLegalWithdraw)
}

type opsLegalText struct {
	ID           uuid.UUID  `json:"id"`
	Document     string     `json:"document"`
	StartsOn     time.Time  `json:"-"`
	Words        string     `json:"words"`
	AskedBy      string     `json:"asked_by"`
	ApprovedBy   string     `json:"approved_by"`
	PublishedAt  time.Time  `json:"published_at"`
	WithdrawnAt  *time.Time `json:"withdrawn_at"`
	WithdrawnBy  *string    `json:"withdrawn_by"`
	WithdrawnWhy *string    `json:"withdrawn_why"`
	People       int64      `json:"people"` // who agreed to it
	Starts       string     `json:"starts_on" db:"-"`
}

func opsLegalTx(ctx context.Context, tx pgx.Tx) ([]opsLegalText, error) {
	list, err := opsRows[opsLegalText](ctx, tx, `SELECT * FROM taskiem_ops_legal_texts()`)
	for i := range list {
		list[i].Starts = list[i].StartsOn.Format(time.DateOnly)
	}
	return list, err
}

// opsLegal is GET /v1/ops/legal: every version, and what people are asked to
// agree to now.
func (s *Server) opsLegal(w http.ResponseWriter, r *http.Request) {
	var list []opsLegalText
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsLegalTx(r.Context(), tx)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	waiting, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	asked := []string{}
	for _, q := range waiting {
		if q.Kind == "legal.publish" {
			asked = append(asked, q.Target)
		}
	}
	t := s.terms()
	now := map[string]any{"on": t.On(), "terms": t.Version, "privacy": t.PrivacyVersion, "url": s.termsLink()}
	writeJSON(w, http.StatusOK, map[string]any{"texts": list, "asked": asked, "now": now, "today": time.Now().In(lagos()).Format(time.DateOnly)})
}

// opsLegalPreview is POST /v1/ops/legal/preview {document, starts_on, words}:
// the page as it will look. It changes nothing.
func (s *Server) opsLegalPreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Document string `json:"document"`
		legalText
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if legalTitles[req.Document] == "" {
		writeErr(w, http.StatusBadRequest, "choose the terms or the privacy notice")
		return
	}
	body, err := legalHTML(req.Words)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if at, err := time.Parse(time.DateOnly, req.StartsOn); err == nil {
		body = legalDay(at) + body
	}
	writeJSON(w, http.StatusOK, map[string]any{"page": legalDoc(req.Document, body)})
}

// opsLegalWithdraw is POST /v1/ops/legal/{id}/withdraw {reason}: before the
// day it starts, by one Owner.
func (s *Server) opsLegalWithdraw(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "text")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.legal.withdraw", id.String())
	if !ok {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		var document string
		var starts time.Time
		err := tx.QueryRow(ctx, `SELECT document, starts_on FROM taskiem_ops_legal_withdraw($1, $2, $3)`, id, reason, actor).Scan(&document, &starts)
		if errors.Is(err, pgx.ErrNoRows) {
			return refuse("it has started, or was taken back already: publish another to replace it")
		}
		if err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "ops.legal.withdraw", document+"/"+starts.Format(time.DateOnly), map[string]any{"reason": reason})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// legalText is what a request to publish one says.
type legalText struct {
	StartsOn string `json:"starts_on"`
	Words    string `json:"words"`
}

const (
	legalMin    = 200 // letters: a slip is shorter, a document is not
	legalMax    = 200000
	legalNotice = 2 // days between asking and its first day: a second person reads it, or an Owner alone waits a day
)

// starts is its first day: at least ahead days from today, in Lagos.
func (l legalText) starts(ahead int) (time.Time, error) {
	at, err := time.Parse(time.DateOnly, l.StartsOn)
	if err != nil {
		return at, fmt.Errorf("%w: choose the day it starts", errBadRequest)
	}
	today, _ := time.Parse(time.DateOnly, time.Now().In(lagos()).Format(time.DateOnly))
	switch {
	case at.Before(today.AddDate(0, 0, ahead)) && ahead > 0:
		return at, refuse("it starts %d days from now or later, so that a second person can read it first", ahead)
	case at.Before(today):
		return at, refuse("the day it was to start has passed: refuse this, and ask again with a later one")
	case at.After(today.AddDate(1, 0, 0)):
		return at, refuse("it starts within a year")
	}
	return at, nil
}

// opsLegalPublish publishes the terms or the privacy notice from a day. People
// are asked to agree to it, so it cannot be undone.
var opsLegalPublish = opsRequestKind{title: "Publish the terms or the privacy notice", ask: ops.Legal, approve: ops.Legal, forGood: true,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		title, ok := legalTitles[target]
		if !ok {
			return "", "", nil, fmt.Errorf("%w: choose the terms or the privacy notice", errBadRequest)
		}
		var l legalText
		if err := json.Unmarshal(detail, &l); err != nil {
			return "", "", nil, fmt.Errorf("%w: the text cannot be read", errBadRequest)
		}
		l.Words = strings.TrimSpace(strings.ReplaceAll(l.Words, "\r\n", "\n"))
		switch n := utf8.RuneCountInString(l.Words); {
		case n < legalMin:
			return "", "", nil, fmt.Errorf("%w: put the whole text in, not a part of it", errBadRequest)
		case n > legalMax:
			return "", "", nil, fmt.Errorf("%w: it is longer than %d letters", errBadRequest, legalMax)
		case !utf8.ValidString(l.Words) || strings.ContainsFunc(l.Words, func(r rune) bool {
			return unicode.IsControl(r) && r != '\n' && r != '\t' || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
		}):
			return "", "", nil, fmt.Errorf("%w: it has characters nobody can see: paste it again as plain text", errBadRequest)
		}
		starts, err := l.starts(legalNotice)
		if err != nil {
			return "", "", nil, err
		}
		l.StartsOn = starts.Format(time.DateOnly)
		err = platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
			list, err := opsLegalTx(r.Context(), tx)
			for _, x := range list {
				if err == nil && x.Document == target && x.WithdrawnAt == nil && x.Starts == l.StartsOn {
					return refuse("another starts on that day: choose another day, or take that one back")
				}
			}
			return err
		})
		return target, title + " from " + starts.Format("2 January 2006"), l, err
	},
	// The record keeps which, not the whole of it: the text itself is kept
	// where it is published.
	logged: func(detail json.RawMessage) any {
		var l legalText
		_ = json.Unmarshal(detail, &l)
		return map[string]any{"starts_on": l.StartsOn, "letters": utf8.RuneCountInString(l.Words)}
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		var l legalText
		if err := json.Unmarshal(q.Detail, &l); err != nil {
			return nil, err
		}
		starts, err := l.starts(0)
		if err != nil {
			return nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `SELECT taskiem_ops_legal_publish($1, $2, $3, $4, $5)`, q.Target, starts, l.Words, "operator:"+q.AskedBy, actor).Scan(&id)
		if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23505" {
			return nil, refuse("another starts on that day: refuse this, or take that one back first")
		}
		if err != nil {
			return nil, err
		}
		return func(map[string]any) { s.lookAtContent(ctx) }, ops.AuditTx(ctx, tx, actor, "ops.legal.publish", q.Target+"/"+l.StartsOn,
			map[string]any{"reason": q.Reason, "text": id, "asked_by": q.AskedBy, "request": q.ID})
	}}

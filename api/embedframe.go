package api

import (
	"context"
	"errors"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/httpsec"
)

// The embedded builder's delivery (spec 13.4 step 3; docs/embedding.md):
// the JavaScript bundle partners load with a script tag, the frame page an
// iframe shows, and custom domains that serve both, and the embed API, on
// a partner's own host name.

// embedParentHeader names, on requests from the frame page, the partner
// page that framed it: the origin the frame received its token from (it
// checks that against the app's origins before using the token). The API
// believes it only from the platform's own origin, where no one else's
// script runs.
const embedParentHeader = "X-Taskiem-Embed-Parent"

// embedBundleCache is the bundle's cache policy: its URL carries only the
// major version, so caches revalidate within minutes and a fix reaches
// every partner's page quickly.
const embedBundleCache = "public, max-age=300, stale-while-revalidate=86400"

// embedPages mounts /embed: the bundle and the frame page.
func (s *Server) embedPages(r chi.Router) {
	r.Get("/v1/{file}", s.embedBundle)
	r.Get("/frame", s.embedFrame)       // on an app's custom domain
	r.Get("/{app}/frame", s.embedFrame) // on any host
}

// embedBundle serves the bundle (taskiem.js) from EmbedDir. It is public:
// anyone may load it, from any page, and it holds nothing secret.
func (s *Server) embedBundle(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "file")
	if s.EmbedDir == "" || name != "taskiem.js" {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	f, err := os.Open(filepath.Join(s.EmbedDir, name)) //nolint:gosec // a fixed file name inside the configured directory
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("Cache-Control", embedBundleCache)
	// Partners' pages load it cross-origin, some with crossorigin and
	// integrity attributes, some under Cross-Origin-Embedder-Policy.
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	http.ServeContent(w, r, name, fi.ModTime(), f)
}

var frameTemplate = template.Must(template.New("frame").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Automations</title>
<script src="/embed/v1/taskiem.js" defer></script>
<style>html,body{margin:0;height:100%}</style>
</head>
<body>
<taskiem-frame app="{{.App}}" view="{{.View}}" parent-origins="{{.Origins}}"></taskiem-frame>
</body>
</html>
`))

// embedFrame serves the frame page: the builder, or with ?view=runs the
// run list, for one app. It is the only page that may be framed, and only
// by the app's allowed origins; the token reaches it by postMessage from
// one of them, never in the URL.
func (s *Server) embedFrame(w http.ResponseWriter, r *http.Request) {
	app, ok := hostAppFrom(r.Context())
	if p := chi.URLParam(r, "app"); p != "" {
		id, err := uuid.Parse(p)
		if err != nil || (ok && id != app) {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		app, ok = id, true
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var origins []string
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_embed_app_origins($1)`, app).Scan(&origins); err != nil || origins == nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	// The page's own origin may not frame it: only partners' pages do.
	self := s.selfOrigin(r)
	ancestors := make([]string, 0, len(origins))
	for _, o := range origins {
		if o != self {
			ancestors = append(ancestors, o)
		}
	}
	view := "builder"
	if r.URL.Query().Get("view") == "runs" {
		view = "runs"
	}
	h := w.Header()
	httpsec.SetFrame(h, ancestors)
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Add("Vary", "Host")
	_ = frameTemplate.Execute(w, map[string]string{"App": app.String(), "View": view, "Origins": strings.Join(ancestors, " ")})
}

// selfOrigin is this request's own origin as the browser sees it: the
// public URL's for the platform's host, otherwise the Host it was sent to
// (https unless the connection is plain and no trusted proxy says so).
func (s *Server) selfOrigin(r *http.Request) string {
	host := strings.ToLower(r.Host)
	if s.PublicURL != "" {
		if u, err := url.Parse(s.PublicURL); err == nil && strings.EqualFold(u.Host, host) {
			return strings.ToLower(u.Scheme) + "://" + host
		}
	}
	scheme := "http"
	if r.TLS != nil || (s.TrustProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")) {
		scheme = "https"
	}
	if _, ok := hostAppFrom(r.Context()); ok {
		scheme = "https" // custom domains are served over https only
	}
	return scheme + "://" + host
}

// --- custom domains: Host to app ---

type hostAppKey struct{}

func hostAppFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(hostAppKey{}).(uuid.UUID)
	return id, ok
}

type hostEntry struct {
	app uuid.UUID // uuid.Nil: not a verified custom domain
	at  time.Time
}

// hostCacheTTL is how long a Host's mapping is reused. Verifying or
// removing a domain clears this replica's entry at once; others see it
// within the TTL.
const hostCacheTTL = 30 * time.Second

// Anyone can send any Host, so what looking hosts up may cost is bounded,
// as the hook receiver bounds unknown tenants (engine/ingest):
//   - hosts the server has no answer for share hostLookupRate lookups a
//     second; past that such a request is told to try again (503), and a
//     host already known not to be a custom domain keeps that answer;
//   - a verified custom domain is checked again from a budget of its own,
//     which made-up hosts cannot spend, and keeps its last answer for
//     hostStale while even that is spent, so it is never served as the
//     platform's own host;
//   - at most hostCacheMax hosts are remembered: when full, answers that
//     have aged go first, then hosts that are no custom domain, and a
//     verified domain only when nothing else is left.
const (
	hostCacheMax    = 10000
	hostLookupRate  = 50
	hostLookupBurst = 100
	hostStale       = 10 * time.Minute
)

// errHostBusy: too many unknown hosts are being looked up; retry shortly.
var errHostBusy = errors.New("custom domains: too many host lookups")

type hostCache struct {
	mu      sync.Mutex
	m       map[string]hostEntry
	lookups *rate.Limiter // hosts with no answer yet, or known not to be custom domains
	refresh *rate.Limiter // verified custom domains, checked again
}

// answer is what the cache says of a host: its app when the answer can be
// used, or ok false and whether the database may be asked.
func (c *hostCache) answer(host string) (app uuid.UUID, ok, ask bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lookups == nil {
		c.lookups = rate.NewLimiter(hostLookupRate, hostLookupBurst)
		c.refresh = rate.NewLimiter(hostLookupRate, hostLookupBurst)
	}
	e, known := c.m[host]
	age := time.Since(e.at)
	if known && age <= hostCacheTTL {
		return e.app, true, false
	}
	budget := c.lookups
	if known && e.app != uuid.Nil {
		budget = c.refresh
	}
	if budget.Allow() {
		return uuid.Nil, false, true
	}
	if known && age <= hostStale {
		return e.app, true, false
	}
	return uuid.Nil, false, false
}

func (c *hostCache) put(host string, app uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]hostEntry{}
	}
	if _, ok := c.m[host]; !ok && len(c.m) >= hostCacheMax {
		c.evict()
	}
	c.m[host] = hostEntry{app: app, at: time.Now()}
}

// evict makes room: aged answers first, then hosts that are no custom
// domain, then any.
func (c *hostCache) evict() {
	for h, e := range c.m {
		if time.Since(e.at) > hostStale {
			delete(c.m, h)
		}
	}
	for h, e := range c.m {
		if len(c.m) < hostCacheMax*9/10 {
			return
		}
		if e.app == uuid.Nil {
			delete(c.m, h)
		}
	}
	for h := range c.m {
		if len(c.m) < hostCacheMax {
			return
		}
		delete(c.m, h)
	}
}

func (c *hostCache) forget(host string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, host)
}

// platformHost reports whether host is the platform's own (the public URL's
// host, an address, or localhost): it is never a custom domain.
func (s *Server) platformHost(host string) bool {
	if host == "" || host == "localhost" || net.ParseIP(host) != nil {
		return true
	}
	if s.PublicURL != "" {
		if u, err := url.Parse(s.PublicURL); err == nil && strings.EqualFold(u.Hostname(), host) {
			return true
		}
	}
	return false
}

// hostApp is the app a verified custom domain serves, if host is one.
func (s *Server) hostApp(ctx context.Context, host string) (uuid.UUID, error) {
	app, ok, ask := s.hosts.answer(host)
	if ok {
		return app, nil
	}
	if !ask {
		return uuid.Nil, errHostBusy
	}
	id, err := s.lookupHostApp(ctx, host)
	if err != nil {
		return uuid.Nil, err
	}
	s.hosts.put(host, id)
	return id, nil
}

// lookupHostApp asks the database which app a host is a verified custom
// domain of; uuid.Nil for none.
func (s *Server) lookupHostApp(ctx context.Context, host string) (uuid.UUID, error) {
	if s.hostLookup != nil {
		return s.hostLookup(ctx, host)
	}
	var app *uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_embed_host_app($1)`, host).Scan(&app); err != nil {
		return uuid.Nil, err
	}
	if app == nil {
		return uuid.Nil, nil
	}
	return *app, nil
}

// customDomains routes requests for an embed app's verified custom domain.
// Such a host serves the embed surface alone: the bundle, the app's frame
// page and its embed API. Everything else (the console, sign-in, the rest
// of the API) answers 404 there, so a partner's domain can never present
// the platform's own pages. Hosts that are not verified custom domains are
// served as before.
func (s *Server) customDomains(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(r.Host)
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		// Health checks are served alike on every host, so they never
		// wait on a lookup (a probe may name the service, not the site).
		if s.platformHost(host) || r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}
		app, err := s.hostApp(r.Context(), host)
		if errors.Is(err, errHostBusy) {
			w.Header().Set("Retry-After", "1")
			writeErr(w, http.StatusServiceUnavailable, "try again")
			return
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			s.Logger.Error("custom domain lookup", "host", host, "err", err)
			writeErr(w, http.StatusServiceUnavailable, "try again")
			return
		}
		if app == uuid.Nil {
			next.ServeHTTP(w, r)
			return
		}
		p := r.URL.Path
		switch {
		case p == "/healthz" || p == "/readyz",
			strings.HasPrefix(p, "/embed/"),
			strings.HasPrefix(p, "/v1/embed/"+app.String()+"/"):
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), hostAppKey{}, app)))
		default:
			writeErr(w, http.StatusNotFound, "not found")
		}
	})
}

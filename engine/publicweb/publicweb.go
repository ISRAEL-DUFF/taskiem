// Package publicweb is the public host: the server that renders storefronts
// and hosted forms for anyone on the internet (decisions 0036 and 0037,
// docs/spec/storefronts.md 8.3, 8.4 and 8.7).
//
// It runs as the `public` role, apart from the API and the edge, and reads
// the database only as taskiem_public through narrow functions. Every
// response carries the public security headers and no cookie (but a
// "Your orders" page's own, on the form host, orderslink.go); pages are
// rendered on the server and work without JavaScript; hosts are resolved
// through a bounded cache, so page views reach the database rarely and
// never the primary's tenant tables.
package publicweb

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/httpsec"
	"github.com/israel-duff/taskiem/engine/lru"
	"github.com/israel-duff/taskiem/engine/voice"
)

// Site is what a host serves.
type Site struct {
	Tenant    uuid.UUID
	Kind      string // storefront or form
	ID        uuid.UUID
	Suspended bool
	// Primary is a live storefront's own primary domain
	// (taskiem_public_storefront_domain): its other hosts redirect there.
	Primary string
}

// Lookup resolves a lower-case host name to its site; ok is false for a
// host that is unknown or not yet verified.
type Lookup func(ctx context.Context, host string) (site Site, ok bool, err error)

// DBLookup resolves hosts with taskiem_public_host, on a pool connected as
// taskiem_public.
func DBLookup(pool *pgxpool.Pool) Lookup {
	return func(ctx context.Context, host string) (Site, bool, error) {
		var s Site
		var status string
		err := pool.QueryRow(ctx, `SELECT tenant_id, kind, site_id, status FROM taskiem_public_host($1)`, host).
			Scan(&s.Tenant, &s.Kind, &s.ID, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return Site{}, false, nil
		}
		if err != nil {
			return Site{}, false, err
		}
		s.Suspended = status != "active"
		if s.Kind == "storefront" && !s.Suspended {
			var primary *string
			if err := pool.QueryRow(ctx, `SELECT taskiem_public_storefront_domain($1)`, s.ID).Scan(&primary); err != nil {
				return Site{}, false, err
			}
			if primary != nil {
				s.Primary = *primary
			}
		}
		return s, true, nil
	}
}

// Origins returns the verified websites that may frame a tenant's /embed/
// pages.
type Origins func(ctx context.Context, tenant uuid.UUID) ([]string, error)

// DBOrigins reads them with taskiem_public_embed_origins.
func DBOrigins(pool *pgxpool.Pool) Origins {
	return func(ctx context.Context, tenant uuid.UUID) ([]string, error) {
		var out []string
		err := pool.QueryRow(ctx, `SELECT taskiem_public_embed_origins($1)`, tenant).Scan(&out)
		return out, err
	}
}

// Cache sizes and lifetimes. Hosts are cached for a short while, so a
// suspension or a newly verified domain takes effect within HostTTL on
// every replica without any signalling between them; unknown hosts are
// cached too, more briefly, so a flood of made-up names costs one lookup
// each per MissTTL, and the bound keeps it from growing memory (S34).
const (
	HostCacheSize = 10000
	HostTTL       = 30 * time.Second
	MissTTL       = 10 * time.Second
	// ViewLimiterSize bounds the addresses tracked for page-view limits.
	ViewLimiterSize = 50000
)

type hostEntry struct {
	site Site
	ok   bool
	at   time.Time
}

// Server serves public pages.
type Server struct {
	Lookup Lookup
	Logger *slog.Logger
	// TrustProxy takes the client address from the last X-Forwarded-For
	// entry, as the API does: set it only behind a proxy that appends it.
	TrustProxy bool
	// Views limits page views per client address; nil uses
	// formguard.PageViewsPerIP. Generous on purpose: a mobile network puts
	// many phones behind one address (storefronts 7.5).
	Views *formguard.Limiter
	// Origins are the sites allowed to frame /embed/ pages; nil allows
	// none.
	Origins Origins
	// Storefronts read storefront pages; nil serves "Coming soon".
	Storefronts Storefronts
	// Reports records "Report this page" (report.go); nil takes none.
	Reports Reports
	// Brands read how a business's pages look (look.go); nil draws every
	// page in the default look.
	Brands Brands
	// Pickups read a shop's pickup points (pickups.go); nil offers no
	// choice of where to collect.
	Pickups PickupPlaces
	// PreviewDomain is where storefronts serve as <slug>.<domain> (the
	// first public domain): a storefront's /qr.png is that address. Without
	// one, the address the page was asked for.
	PreviewDomain string

	// FormKey signs form tokens and keys status links and address hashes
	// (storefront.FormKey of TASKIEM_PUBLIC_KEY). InboxKey seals
	// submissions for the api role (storefront.InboxKey). Without both,
	// and Submit, forms answer "orders are not open yet".
	FormKey  []byte
	InboxKey []byte
	// CardKey keys report card codes' hashes (schools.CardKey of
	// TASKIEM_PUBLIC_KEY), as the app made them.
	CardKey []byte
	// Submit records submissions; OrderStatus reads their state for the
	// customer's status page.
	Submit      Submit
	OrderStatus OrderStatus
	// Receipt reads an order's lines for its status page (shopping plan
	// P5); nil shows none.
	Receipt ReadReceipt
	// Submissions limits form submissions per client address; nil uses
	// formguard.SubmissionsPerIP.
	Submissions *formguard.Limiter

	// Bookings (S4). Services reads the services and availability, Busy
	// the calendar, Book holds a slot and records the booking; Booking
	// reads a booking for its status page, Change applies the customer's
	// changes from it and PriceChange reads new prices waiting on them.
	// Without Services, Busy and Book the booking form is not open;
	// without Change the status page offers no changes.
	Services Services
	Busy     BusyTimes
	Book     Book
	// Claim takes a hire's claim with its submission (fronts F5).
	Claim Claim
	// Taken counts a list's claims, to show what is free (shopping plan
	// F8); nil shows none.
	Taken   Taken
	Booking BookingStatus
	Change  Change
	// ChangeHeld cancels or moves a hire or a space booking from its
	// status link (shopping plan P6d); nil offers neither.
	ChangeHeld  ChangeHeld
	PriceChange PriceChange
	// Discount asks whether a buyer's code may be used (ecommerce §9.2);
	// nil: no form takes a code.
	Discount Discount

	// Hosted forms (S7, docs/spec/forms.md). FormHost is the form host's
	// name (forms.<first public domain>, or TASKIEM_PUBLIC_FORM_HOST):
	// requests for it are served the forms, not a public_hosts row. Forms
	// reads and writes them; FormKeys are forms.NewKeys of the public key.
	// Without both, the form host answers "forms are not open yet".
	FormHost string
	Forms    FormStore
	FormKeys *forms.Keys
	// Keeps writes the keeps of order forms left half-filled and claims
	// their follow-ups' restore links (forms-that-sell §6); nil: no form
	// follows up. FormKeeps limits keeps per client address; nil uses
	// FormKeepsPerIP. FormKeepContacts limits the different contacts one
	// address names in keeps, across forms (nil: FormKeepContactsPerIP),
	// and FormKeepHold the different contacts it names on one form before
	// that form's follow-ups are held (nil: FormKeepHoldPerIP).
	Keeps            Keeps
	FormKeeps        *formguard.Limiter
	FormKeepContacts *formguard.Limiter
	FormKeepHold     *formguard.Limiter
	// keepSeen remembers the contacts an address named on a form within
	// the last two hours, so a contact named again is not counted again.
	keepSeen *lru.Cache[string, bool]
	// Reach offers updates on WhatsApp and Telegram (N11); nil: none.
	Reach ReachStore
	// AppURL is the web app's, where members' forms open.
	AppURL string
	// FormSubmissions limits form submissions and code requests per
	// client address; nil uses FormSubmissionsPerIP (50 an hour).
	FormSubmissions *formguard.Limiter
	// FormPerForm limits one form's submissions from every address
	// together; nil uses FormSubmissionsPerForm (500 an hour).
	FormPerForm *formguard.Limiter
	// FormCodes limits verification codes asked for per client address;
	// nil uses FormCodesPerIP.
	FormCodes *formguard.Limiter
	// FormUploads limits bodies with files to forms that take files, per
	// client address, before they are read; nil uses FormUploadsPerIP.
	// UploadsAtOncePerIP and UploadsAtOncePerForm cap those arriving at
	// once (0: FormUploadsAtOncePerIP, FormUploadsAtOncePerForm).
	FormUploads          *formguard.Limiter
	UploadsAtOncePerIP   int
	UploadsAtOncePerForm int
	uploads              uploadGauge
	// Invoices reads the invoices businesses send their customers, for
	// their pages on the form host, /i/{token} (invoice.go); nil: none.
	Invoices Invoices
	// InvoicePay offers ways to pay on invoice pages (T4); nil: the pages
	// only show the invoice.
	InvoicePay InvoicePay
	// Customers reads customers' pages, /c/{token}: what a customer owes
	// across their open invoices (customer.go); CustomerPay offers ways
	// to pay it. Nil: none.
	Customers   Customers
	CustomerPay InvoicePay
	// OrderPay offers Pay by bank transfer on an order's status page (N3);
	// nil: the page offers the card page only.
	OrderPay OrderPay
	// OrderRate asks how a delivered order's delivery was, on its status
	// page (dispatch D5); nil: it does not ask.
	OrderRate OrderRate
	// Receipts reads a school receipt for its verification page (receipt.go);
	// nil: /r/<token> is a form link only.
	Receipts Receipts
	// ReportCards reads a school report card for its check page
	// (reportcard.go); nil: /rc says cards can't be checked yet.
	ReportCards ReportCards
	// CardChecks limits report-card checks per client address; nil uses
	// CardChecksPerIP.
	CardChecks *formguard.Limiter
	// Families reads a school family's page and takes what its forms
	// send (family.go); nil: /s/<token> is a form status link only.
	Families Families
	// FamilyVoice checks and counts a family page's questions, and Speech
	// puts one asked by voice in words (familyvoice.go); either nil: no
	// Ask by voice (the typed question box stays).
	FamilyVoice FamilyVoices
	Speech      voice.Provider
	// OrdersLinks reads customers' "Your orders" pages, /s/<token> with a
	// 27-character token (orderslink.go); nil: none. OrdersCodes and
	// OrdersChecks limit the codes asked for and tried per client
	// address; nil uses OrdersCodesPerIP and OrdersChecksPerIP.
	OrdersLinks  OrdersLinks
	OrdersCodes  *formguard.Limiter
	OrdersChecks *formguard.Limiter
	// Visits counts visits to order forms (visits.go); nil counts none.
	Visits *Visits

	hosts         *lru.Cache[string, hostEntry]
	formCache     *lru.Cache[string, formEntry]
	tripNotes     *formguard.Limiter // a tripped form recorded once a minute
	fguard, fstep *formguard.Guard
	origins       *lru.Cache[uuid.UUID, []string]
	pages         *lru.Cache[uuid.UUID, pageEntry]
	servicesCache *lru.Cache[uuid.UUID, servicesEntry]
	brands        *lru.Cache[uuid.UUID, brandEntry]
	now           func() time.Time
	guard         *formguard.Guard
}

// Handler is the public listener's handler.
func (s *Server) Handler() http.Handler {
	if s.hosts == nil {
		s.hosts = lru.New[string, hostEntry](HostCacheSize, HostTTL)
	}
	if s.origins == nil {
		// As hosts: a site unverified stops framing within HostTTL.
		s.origins = lru.New[uuid.UUID, []string](HostCacheSize, HostTTL)
	}
	if s.pages == nil {
		s.pages = lru.New[uuid.UUID, pageEntry](2000, HostTTL)
	}
	if s.servicesCache == nil {
		s.servicesCache = lru.New[uuid.UUID, servicesEntry](2000, HostTTL)
	}
	if s.brands == nil {
		s.brands = lru.New[uuid.UUID, brandEntry](HostCacheSize, HostTTL)
	}
	if s.now == nil {
		s.now = time.Now
	}
	if s.Logger == nil {
		s.Logger = slog.Default()
	}
	if s.Views == nil {
		b := formguard.PageViewsPerIP
		s.Views = formguard.NewLimiter(b.Rate, b.Burst, ViewLimiterSize, 10*time.Minute)
	}
	if s.Submissions == nil {
		b := formguard.SubmissionsPerIP
		s.Submissions = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 30*time.Minute)
	}
	if s.formCache == nil {
		s.formCache = lru.New[string, formEntry](2000, HostTTL)
	}
	if s.FormSubmissions == nil {
		b := FormSubmissionsPerIP
		s.FormSubmissions = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	if s.FormKeeps == nil {
		b := FormKeepsPerIP
		s.FormKeeps = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	if s.FormKeepContacts == nil {
		b := FormKeepContactsPerIP
		s.FormKeepContacts = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	if s.FormKeepHold == nil {
		b := FormKeepHoldPerIP
		s.FormKeepHold = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	if s.keepSeen == nil {
		s.keepSeen = lru.New[string, bool](SubmissionLimiterSize, 2*time.Hour)
	}
	if s.FormCodes == nil {
		b := FormCodesPerIP
		s.FormCodes = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	if s.CardChecks == nil {
		b := CardChecksPerIP
		s.CardChecks = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, time.Hour)
	}
	if s.FormUploads == nil {
		b := FormUploadsPerIP
		s.FormUploads = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	if s.FormPerForm == nil {
		b := FormSubmissionsPerForm
		s.FormPerForm = formguard.NewLimiter(b.Rate, b.Burst, formLimiterSize, 2*time.Hour)
	}
	if s.tripNotes == nil {
		s.tripNotes = formguard.NewLimiter(rate.Every(time.Minute), 1, formLimiterSize, 2*time.Minute)
	}
	s.FormHost = strings.ToLower(strings.TrimSuffix(s.FormHost, "."))
	if s.fguard == nil && s.FormKeys != nil {
		// The same tokens, checked for the fill time only when a form is
		// sent: going from page to page may be quick.
		g, err := formguard.New(s.FormKeys.Guard)
		step, err2 := formguard.New(s.FormKeys.Guard, formguard.WithMinFill(0))
		if err != nil || err2 != nil {
			s.Logger.Error("public host: the form keys are unusable; hosted forms are off", "err", errors.Join(err, err2))
		} else {
			s.fguard, s.fstep = g, step
		}
	}
	if s.guard == nil && len(s.FormKey) > 0 {
		g, err := formguard.New(s.FormKey)
		if err != nil {
			s.Logger.Error("public host: the form key is unusable; forms are off", "err", err)
		} else {
			s.guard = g
		}
	}
	return s.headers(s.noCookies(http.HandlerFunc(s.serve)))
}

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpsec.SetPublic(w.Header())
		next.ServeHTTP(w, r)
	})
}

// noCookies drops any cookie a handler tries to set: a public page has
// nothing to remember about its visitor, and a cookie on a business's
// domain is one more thing a mistake could leak (storefronts 8.3). One
// cookie is let through, on the form host (Taskiem's own) only: a
// customer's "Your orders" page remembers a browser that passed its code,
// on that page's own path (orderslink.go).
func (s *Server) noCookies(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orders := s.FormHost != "" && hostOf(r) == s.FormHost && strings.HasPrefix(r.URL.Path, "/s/")
		next.ServeHTTP(&cookieless{ResponseWriter: w, log: s.Logger, orders: orders}, r)
	})
}

type cookieless struct {
	http.ResponseWriter
	log     *slog.Logger
	written bool
	// orders lets the "Your orders" page's cookie through.
	orders bool
}

func (c *cookieless) WriteHeader(code int) {
	if !c.written {
		c.written = true
		if set := c.Header().Values("Set-Cookie"); len(set) > 0 {
			c.Header().Del("Set-Cookie")
			for _, v := range set {
				if c.orders && strings.HasPrefix(v, ordersCookie+"=") {
					c.Header().Add("Set-Cookie", v)
					continue
				}
				c.log.Error("public host: a handler set a cookie; dropped")
			}
		}
	}
	c.ResponseWriter.WriteHeader(code)
}

func (c *cookieless) Write(b []byte) (int, error) {
	if !c.written {
		c.WriteHeader(http.StatusOK)
	}
	return c.ResponseWriter.Write(b)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, staticPrefix) {
		serveStatic(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, brandPrefix) {
		serveBrandCSS(w, r)
		return
	}

	// Static files are immutable and cheap, so only pages are counted.
	if !s.Views.Allow(s.clientKey(r)) {
		w.Header().Set("Retry-After", "60")
		s.page(w, r, http.StatusTooManyRequests, "unavailable", pageData{Title: "Too many requests"})
		return
	}
	host := hostOf(r)
	// A brand preview is a page of the form host only: on a business's
	// own address it would show another member's name and look as if it
	// were that business's (the sealed preview is not bound to a host).
	if strings.HasPrefix(r.URL.Path, previewPrefix) && s.FormHost != "" && host == s.FormHost {
		s.servePreview(w, r)
		return
	}
	if s.FormHost != "" && host == s.FormHost {
		s.routeForms(w, r)
		return
	}
	site, ok, err := s.site(r.Context(), host)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host lookup", "host", host, "err", err)
		}
		s.page(w, r, http.StatusServiceUnavailable, "unavailable", pageData{Title: "Try again shortly"})
		return
	}
	switch {
	case !ok:
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
	case site.Suspended:
		s.page(w, r, http.StatusGone, "unavailable", pageData{Title: "This page is unavailable"})
	case redirects(r, host, site):
		// The page lives on its own domain now: the preview address, the
		// www. twin and any other domain send visitors there. Kept for an
		// hour only, so an unverified domain stops being followed soon.
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.Redirect(w, r, "https://"+site.Primary+r.URL.RequestURI(), http.StatusMovedPermanently) //nolint:gosec // the storefront's own verified domain, read from the database, never from the request
	default:
		s.route(w, r, host, site)
	}
}

// route serves a site's pages. /embed/ is the one kind of page another
// site may frame, and only the organisation's verified websites; under it
// a storefront's forms and status pages are served as at the top level.
func (s *Server) route(w http.ResponseWriter, r *http.Request, host string, site Site) {
	path := r.URL.Path
	embed := path == "/embed" || strings.HasPrefix(path, "/embed/")
	if embed {
		origins, err := s.embedOrigins(r.Context(), site.Tenant)
		if err != nil {
			s.Logger.Error("public host: embed origins", "tenant", site.Tenant, "err", err)
			origins = nil // fail closed: nobody may frame it
		}
		w.Header().Add("Vary", "Sec-Fetch-Dest, Referer")
		if parent, refused := embedRefused(r, origins); refused {
			s.serveEmbedNotice(w, r, host, parent)
			return
		}
		httpsec.SetPublicEmbed(w.Header(), origins)
		if path = strings.TrimPrefix(path, "/embed"); path == "" {
			path = "/"
		}
		r = r.WithContext(embedded(r.Context()))
	}
	if site.Kind == "storefront" && s.storefrontSuspended(w, r, site) {
		return
	}
	switch {
	case site.Kind == "storefront" && path == "/report" && !embed:
		s.serveReport(w, r, site)
	case site.Kind == "storefront" && strings.HasSuffix(path, keepPath) && r.Method == http.MethodPost:
		// A keep of an order form left half-filled (forms-that-sell §6.1).
		s.serveKeep(w, r, site, strings.TrimSuffix(path, keepPath))
	case site.Kind == "storefront" && !embed && backPath.MatchString(path):
		// A follow-up's link (§6.3): a page that uses nothing up, and its
		// two buttons.
		m := backPath.FindStringSubmatch(path)
		s.serveBack(w, r, site, m[1], m[2])
	case site.Kind == "storefront" && strings.HasPrefix(path, "/a/") && actionRef.MatchString(path[len("/a/"):]):
		s.serveForm(w, r, site, path[len("/a/"):], embed)
	case site.Kind == "storefront" && frontActionPath.MatchString(path):
		// An action on a front, /<front>/a/<ref> (fronts F3).
		m := frontActionPath.FindStringSubmatch(path)
		s.serveFrontForm(w, r, site, m[1], m[2], embed)
	case site.Kind == "storefront" && strings.HasPrefix(path, "/o/") && !strings.Contains(path[len("/o/"):], "/"):
		s.serveStatus(w, r, site, path[len("/o/"):], embed)
	case site.Kind == "storefront" && strings.HasPrefix(path, "/o/") && strings.HasSuffix(path, "/pay") && strings.Count(path, "/") == 3:
		s.serveOrderPay(w, r, site, path[len("/o/"):len(path)-len("/pay")], embed)
	case site.Kind == "storefront" && strings.HasPrefix(path, "/o/") && strings.HasSuffix(path, "/rate") && strings.Count(path, "/") == 3:
		s.serveOrderRate(w, r, site, path[len("/o/"):len(path)-len("/rate")], embed)
	case site.Kind == "storefront" && strings.HasPrefix(path, "/o/") && changePages[path[strings.LastIndex(path, "/")+1:]] &&
		strings.Count(path, "/") == 3:
		s.serveChange(w, r, site, path[len("/o/"):strings.LastIndex(path, "/")], path[strings.LastIndex(path, "/")+1:], embed)
	case site.Kind == "storefront" && path == "/qr.png" && !embed && (r.Method == http.MethodGet || r.Method == http.MethodHead):
		s.serveQR(w, r, site)
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		w.Header().Set("Allow", "GET, HEAD")
		s.page(w, r, http.StatusMethodNotAllowed, "notfound", pageData{Title: "Page not found"})
	case embed && site.Kind != "storefront":
		s.page(w, r, http.StatusOK, "embedsetup", pageData{Title: "Coming soon"})
	case site.Kind == "storefront" && itemPath.MatchString(path):
		// An item's page on the home page, /i/<id>.
		s.serveItem(w, r, site, "", itemPath.FindStringSubmatch(path)[1])
	case site.Kind == "storefront" && frontItemPath.MatchString(path):
		// An item's page on a front, /<front>/i/<id> (fronts F3).
		m := frontItemPath.FindStringSubmatch(path)
		s.serveItem(w, r, site, m[1], m[2])
	case site.Kind == "storefront" && frontPath.MatchString(path):
		// A front's page, /<front> (fronts F3).
		s.serveFront(w, r, site, path[1:])
	case path != "/":
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
	case site.Kind == "storefront":
		s.serveStorefront(w, r, site)
	default:
		// Form pages arrive with S7; until then a verified host says it is
		// being set up.
		s.page(w, r, http.StatusOK, "setup", pageData{Title: "Coming soon"})
	}
}

// redirects reports whether a request goes to the site's primary domain
// instead: a page view (GET or HEAD) on another of its hosts. Forms being
// sent (POST) and /embed/ pages are served where they are, so a page open
// when the domain went live still works and frames keep their address.
func redirects(r *http.Request, host string, site Site) bool {
	if site.Primary == "" || host == site.Primary || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}
	return r.URL.Path != "/embed" && !strings.HasPrefix(r.URL.Path, "/embed/")
}

// actionRef is how /a/ names a storefront action: a built-in form's kind,
// or another action's slug (fronts F2); the page answers 404 for one the
// storefront does not have on.
var actionRef = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,38}[a-z0-9])?$`)

// frontPath and frontActionPath are a front's page and one of its
// actions; a front's address never takes one of the page's own routes
// (storefront.ReservedFrontSlugs).
var (
	frontPath       = regexp.MustCompile(`^/([a-z0-9](?:[a-z0-9-]{0,38}[a-z0-9])?)$`)
	frontActionPath = regexp.MustCompile(`^/([a-z0-9](?:[a-z0-9-]{0,38}[a-z0-9])?)/a/([a-z0-9](?:[a-z0-9-]{0,38}[a-z0-9])?)$`)
)

// changePages are a status link's pages for changing what was sent:
// /o/{reference}/{page}.
var changePages = map[string]bool{"move": true, "cancel": true, "prices": true}

// site resolves host through the cache.
func (s *Server) site(ctx context.Context, host string) (Site, bool, error) {
	if e, hit := s.hosts.Get(host); hit && (e.ok || s.now().Sub(e.at) < MissTTL) {
		return e.site, e.ok, nil
	}
	site, ok, err := s.Lookup(ctx, host)
	if err != nil {
		return Site{}, false, err
	}
	s.hosts.Put(host, hostEntry{site: site, ok: ok, at: s.now()})
	return site, ok, nil
}

func (s *Server) embedOrigins(ctx context.Context, tenant uuid.UUID) ([]string, error) {
	if s.Origins == nil {
		return nil, nil
	}
	if o, ok := s.origins.Get(tenant); ok {
		return o, nil
	}
	o, err := s.Origins(ctx, tenant)
	if err != nil {
		return nil, err
	}
	s.origins.Put(tenant, o)
	return o, nil
}

// TLSAsk answers a proxy's on-demand TLS check (GET ?domain=<host>): 200
// for a host that serves, so the proxy may obtain its certificate, 404
// otherwise, so nobody can make the platform request certificates for
// names it does not serve. Mount it on an internal listener only.
func (s *Server) TLSAsk(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(strings.TrimSuffix(r.URL.Query().Get("domain"), "."))
	if host == "" {
		http.Error(w, "domain is required", http.StatusBadRequest)
		return
	}
	if s.FormHost != "" && strings.EqualFold(host, strings.TrimSuffix(s.FormHost, ".")) {
		_, _ = w.Write([]byte("ok"))
		return
	}
	_, ok, err := s.Lookup(r.Context(), host)
	switch {
	case err != nil:
		s.Logger.Error("public host: tls ask", "host", host, "err", err)
		http.Error(w, "try again", http.StatusServiceUnavailable)
	case !ok:
		http.Error(w, "unknown host", http.StatusNotFound)
	default:
		_, _ = w.Write([]byte("ok"))
	}
}

func hostOf(r *http.Request) string {
	host := strings.ToLower(r.Host)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.TrimSuffix(host, ".")
}

// clientKey is the client's address for limits and identities: an IPv6
// address cut to its /64, which one subscriber holds whole (F69).
func (s *Server) clientKey(r *http.Request) string {
	return formguard.ClientKey(s.ClientIP(r))
}

// ClientIP is the request's client address: the last X-Forwarded-For
// entry when the server trusts its proxy, the peer address otherwise.
func (s *Server) ClientIP(r *http.Request) string {
	if s.TrustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			hops := strings.Split(xff, ",")
			if ip := net.ParseIP(strings.TrimSpace(hops[len(hops)-1])); ip != nil {
				return ip.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

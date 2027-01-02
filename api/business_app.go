package api

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/moderation"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/templates"
)

// Your app (docs/spec/business-apps.md §17.3, phase A1; decision 0101): a
// business's own /name in people's Taskiem chat, as the business makes it.
// A draft it edits; the key requests to its system are signed with, shown
// once; everything tried on its system before it is published; what was
// asked of it. What a person does with it is person_apps.go; Taskiem's own
// people check the company in ops_apps.go.
//
// Taskiem keeps nothing of the service: the figures a person sees come
// from the company's system each time, and are kept sealed for 7 days only
// so the company can find faults.

// appKeyPurpose binds a sealed key to one business.
func appKeyPurpose(tenant uuid.UUID) string { return "business_app/" + tenant.String() }

// appKeyOp is the step-up of making a new key, for the business.
const appKeyOp = "app.key"

// appMoveOp is the step-up of giving a live app another word or address,
// and appCloseOp that of closing it, for the business.
const (
	appMoveOp  = "app.move"
	appCloseOp = "app.close"
)

func (s *Server) businessAppRoutes(r chi.Router) {
	edit, publish := s.need(PermAppEdit), s.need(PermAppPublish)
	r.With(edit, s.tenantWide).Get("/app", s.getBusinessApp)
	r.With(edit, s.tenantWide).Put("/app", s.putBusinessApp)
	r.With(edit, s.tenantWide).Post("/app/check", s.checkBusinessApp)
	r.With(edit, s.tenantWide).Post("/app/try", s.tryBusinessApp)
	r.With(edit, s.tenantWide).Get("/app/requests", s.businessAppRequests)
	r.With(edit, s.tenantWide).Get("/app/requests/{id}", s.businessAppRequest)
	r.With(edit, s.tenantWide).Get("/app/people", s.businessAppPeople)
	r.With(s.need(PermAppAnswer), s.tenantWide).Post("/app/answers/{request}", s.answerAppLater)
	r.With(s.need(PermAppAnswer), s.tenantWide).Post("/app/tell", s.tellAppPerson)
	r.With(edit, s.tenantWide).Get("/app/payments", s.businessAppPayments)
	r.With(edit, s.tenantWide).Post("/app/payments/ask", s.askAppPayments)
	r.With(s.need(PermAppAnswer), s.tenantWide).Get("/app/payments/{payment}", s.businessAppPayment)
	r.With(s.need(PermAppAnswer), s.tenantWide).Post("/app/payments/{payment}/refund", s.refundAppPayment)
	r.With(s.need(PermAppAnswer), s.tenantWide).Post("/app/collect", s.collectAgreed)
	r.With(edit, s.tenantWide).Get("/app/agreements", s.businessAgreements)
	r.With(s.need(PermAppAnswer), s.tenantWide).Post("/app/agreements/price", s.priceAgreements)
	r.With(s.need(PermAppAnswer), s.tenantWide).Post("/app/agreements/price/keep", s.keepAgreementPrice)
	r.With(s.need(PermAppAnswer), s.tenantWide).Get("/app/agreements/{agreement}", s.businessAgreement)
	r.With(s.need(PermAppAnswer), s.tenantWide).Post("/app/agreements/{agreement}/end", s.endBusinessAgreement)
	r.With(publish, s.tenantWide).Put("/app/connection", s.putBusinessAppConnection)
	r.With(publish, s.tenantWide).Post("/app/publish", s.publishBusinessApp)
	r.With(publish, s.tenantWide).Post("/app/pause", s.pauseBusinessApp)
	r.With(publish, s.tenantWide).Post("/app/close", s.closeBusinessApp)
	r.With(edit, s.tenantWide).Get("/app/starts", s.businessAppStarts)
	r.With(edit, s.tenantWide).Post("/app/start", s.startBusinessApp)
	r.With(edit, s.tenantWide).Post("/app/builds", s.describeApp)
	r.With(edit, s.tenantWide).Get("/app/builds/{id}", s.getAppBuild)
	r.With(edit, s.tenantWide).Get("/app/versions", s.businessAppVersions)
	r.With(publish, s.tenantWide).Post("/app/rollout", s.rollOutBusinessApp)
	r.With(publish, s.tenantWide).Post("/app/back", s.backBusinessApp)
	r.With(publish, s.tenantWide).Put("/app/closing", s.setBusinessAppClosing)
	r.With(edit, s.tenantWide).Get("/app/qr", s.businessAppQR)
	r.With(publish, s.tenantWide).Put("/app/chats", s.setBusinessAppInChats)
	r.With(publish, s.tenantWide).Put("/app/whatsapp", s.setBusinessAppOnWhatsApp)
	r.With(edit, s.tenantWide).Get("/app/listing", s.getAppListing)
	r.With(publish, s.tenantWide).Put("/app/listing", s.putAppListing)
	r.With(publish, s.tenantWide).Post("/app/listing/examples", s.makeAppExamples)
}

// appCaller calls companies' systems, through the egress guard.
func (s *Server) appCaller() *bizapps.Caller {
	g := s.AppsGuard
	if g == nil {
		g = &egress.Guard{Logger: s.Logger}
	}
	return &bizapps.Caller{Guard: g}
}

// businessAppRow is a business's app as it stands.
type businessAppRow struct {
	Draft       json.RawMessage
	Rev         int
	Status      string
	Live        *int
	CheckedAt   *time.Time
	CheckedAs   *string
	StoppedAt   *time.Time
	StoppedNote *string
	UpdatedAt   time.Time
	// Some is the version some people have before the rest, SomeShare of a
	// hundred, or 0 for the business's own people only.
	Some      *int
	SomeShare int
	SomeAt    *time.Time
	ClosesOn  *time.Time
	InChats   bool
	// OnWhatsApp: the business agreed that Taskiem gives its answers there.
	OnWhatsApp bool
}

func loadBusinessApp(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, lock bool) (businessAppRow, error) {
	var a businessAppRow
	q := `SELECT draft, draft_rev, status, live_version, checked_at, checked_as, stopped_at, stopped_note, updated_at, some_version, some_share, some_at, closes_on, in_chats, on_whatsapp FROM business_apps WHERE tenant_id = $1`
	if lock {
		q += ` FOR UPDATE`
	}
	err := tx.QueryRow(ctx, q, tenant).Scan(&a.Draft, &a.Rev, &a.Status, &a.Live, &a.CheckedAt, &a.CheckedAs, &a.StoppedAt, &a.StoppedNote, &a.UpdatedAt, &a.Some, &a.SomeShare, &a.SomeAt, &a.ClosesOn, &a.InChats, &a.OnWhatsApp)
	if err == nil && a.Rev == 0 && a.Live == nil {
		// Let go before it was ever live: only its record is kept
		// (forgetAppTx), so there is no app.
		err = pgx.ErrNoRows
	}
	return a, err
}

// appVersionRow is one published document.
type appVersionRow struct {
	Version     int
	Doc         *bizapps.Document
	Links       []string
	State       string
	Why         []string
	Tried       []bizapps.Tried
	PublishedAt time.Time
	Note        *string
	// Share is what it was published to: of a hundred people, nil everyone.
	Share *int
	// LiveAt is when everyone had it, the last time, and OverAt when they
	// did not any more.
	LiveAt, OverAt *time.Time
	By             string
}

func appVersions(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, where string) ([]appVersionRow, error) {
	rows, err := tx.Query(ctx, `SELECT version, document, links, state, why, tried, published_at, decided_note, share, live_at, over_at, published_by FROM business_app_versions WHERE tenant_id = $1 AND `+where+` ORDER BY version DESC LIMIT 20`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (appVersionRow, error) {
		var v appVersionRow
		var doc []byte
		if err := row.Scan(&v.Version, &doc, &v.Links, &v.State, &v.Why, &v.Tried, &v.PublishedAt, &v.Note, &v.Share, &v.LiveAt, &v.OverAt, &v.By); err != nil {
			return v, err
		}
		v.Doc, err = bizapps.Parse(doc)
		return v, err
	})
}

// appConnRow is the line to a company's system: its keys, sealed, and how
// it is doing.
type appConnRow struct {
	Sealed, KMS, Hint             string
	At                            time.Time
	NextSealed, NextKMS, NextHint *string
	NextAt                        *time.Time
	Fails                         int
	FailingSince, AskAfter, OKAt  *time.Time
	Trouble                       *string
}

func loadAppConn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*appConnRow, error) {
	var c appConnRow
	err := tx.QueryRow(ctx, `SELECT key_sealed, key_kms, key_hint, key_at, next_sealed, next_kms, next_hint, next_at, fails, failing_since, ask_after, last_ok_at, last_trouble
		FROM app_connections WHERE tenant_id = $1`, tenant).Scan(&c.Sealed, &c.KMS, &c.Hint, &c.At, &c.NextSealed, &c.NextKMS, &c.NextHint, &c.NextAt, &c.Fails, &c.FailingSince, &c.AskAfter, &c.OKAt, &c.Trouble)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // no key yet
	}
	return &c, err
}

// appKeys opens the keys requests are signed with: two while one is being
// changed.
func (s *Server) appKeys(ctx context.Context, tenant uuid.UUID, c *appConnRow) ([]string, error) {
	if c == nil {
		return nil, nil
	}
	k, err := s.Vault.OpenPlatform(ctx, appKeyPurpose(tenant), c.KMS, c.Sealed)
	if err != nil {
		return nil, err
	}
	keys := []string{string(k)}
	if c.NextSealed != nil {
		n, err := s.Vault.OpenPlatform(ctx, appKeyPurpose(tenant), *c.NextKMS, *c.NextSealed)
		if err != nil {
			return nil, err
		}
		keys = append(keys, string(n))
	}
	return keys, nil
}

// provedHosts are the web hosts the business proved (its websites,
// embedsites.go): its system must answer on one, or under one.
func provedHosts(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]string, error) {
	sites, err := verifiedSites(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, o := range sites {
		if u, err := url.Parse(o); err == nil && u.Hostname() != "" && !slices.Contains(out, u.Hostname()) {
			out = append(out, u.Hostname())
		}
	}
	return out, nil
}

// appTool is a customers' tool of the business, as a command may use it.
type appTool struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Command string `json:"command"`
	About   string `json:"about,omitempty"`
	// Reads: it only reads, so it answers at once.
	Reads bool `json:"reads"`
	// Problem is why a command cannot use it as it is.
	Problem string `json:"problem,omitempty"`
	steps   wdcheck.AppSteps
}

// appFit is wdcheck.AppFit of a version, kept: a version does not change.
type appFit struct {
	reads bool
	typed []wdcheck.TypedLookup
	// secret is the field of its form that asks for a PIN, a password or
	// the like, which no app may.
	secret string
	// ours is the field that speaks in Taskiem's name.
	ours  string
	steps wdcheck.AppSteps
}

func (s *Server) appToolFit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, t toolRow, def []byte) (appFit, error) {
	key := fitKey{t.Workflow, t.Version}
	if v, ok := s.appFits.Load(key); ok {
		return v.(appFit), nil //nolint:forcetypeassert // only appFits are kept
	}
	reg, err := s.Registry.For(connector.ManifestsOnly(ctx), tenant.String())
	if err != nil {
		return appFit{}, err
	}
	find, _, err := runtime.PinnedTemplates(ctx, tx, t.Workflow, t.Version, runtime.Callables(ctx, tx, templates.Default()))
	if err != nil {
		return appFit{}, err
	}
	var f appFit
	if f.reads, f.typed, f.steps, err = wdcheck.AppFit(def, reg, find); err != nil {
		return appFit{}, err
	}
	if d, err := s.definitionFor(t.Workflow, t.Version, def); err == nil && d.RawInputs != nil {
		if fields, err := whatsapp.ToolFields(d.RawInputs.Schema, d.RawTypes); err == nil {
			f.secret, f.ours = bizapps.SecretField(fields), bizapps.OurField(fields)
		}
	}
	s.appFits.Store(key, f)
	return f, nil
}

// appTools are the business's customers' tools, each with what stops a
// command from using it.
func (s *Server) appTools(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]appTool, error) {
	tools, err := customerToolsTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	out := []appTool{}
	for _, t := range tools {
		x := appTool{ID: t.Workflow.String(), Name: t.Name, Command: t.Command, About: t.About}
		def, _, err := s.customerDefinition(ctx, tx, tenant, t)
		switch {
		case errors.Is(err, errCustomerMoney):
			x.Problem = t.Name + " moves your money, so a person cannot start it."
		case errors.Is(err, errCustomerForm):
			x.Problem = t.Name + " asks for something this form cannot ask."
		case errors.Is(err, errCustomerRoles):
			x.Problem = t.Name + " is for some of your own people only."
		case err != nil:
			return nil, err
		default:
			fit, err := s.appToolFit(ctx, tx, tenant, t, def)
			if err != nil {
				return nil, err
			}
			x.Reads, x.steps = fit.reads, fit.steps
			typed := fit.typed
			if fit.ours != "" {
				x.Problem = fmt.Sprintf("%s has Taskiem in its form, at %q. Take it out: your app is yours, not Taskiem's.", t.Name, fit.ours)
			}
			if fit.secret != "" {
				x.Problem = fmt.Sprintf("%s asks for %q. No app may ask for a PIN, a password, a one-time code, a BVN, a NIN or a card.", t.Name, fit.secret)
			}
			if len(typed) > 0 {
				x.Problem = fmt.Sprintf("%s looks people up by a %s they type (step %q). Anyone could type someone else's. Use who is asking instead: trigger.customer.", t.Name, strings.ReplaceAll(typed[0].Field, "_", " "), typed[0].Step)
			}
		}
		out = append(out, x)
	}
	return out, nil
}

// appProblems are what stops a document from being published, beyond its
// own words (Document.Problems): its workflows, its key, its web address
// and its word.
func (s *Server) appProblems(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d *bizapps.Document, conn *appConnRow) ([]bizapps.Problem, []string, error) {
	out := d.Problems()
	hosts, err := provedHosts(ctx, tx, tenant)
	if err != nil {
		return nil, nil, err
	}
	tools, err := s.appTools(ctx, tx, tenant)
	if err != nil {
		return nil, nil, err
	}
	calls := d.CallsSystem()
	for i, c := range d.Commands {
		if c.Workflow == "" {
			continue
		}
		at := fmt.Sprintf("/commands/%d/workflow", i)
		j := slices.IndexFunc(tools, func(t appTool) bool { return t.ID == c.Workflow })
		switch {
		case j < 0:
			out = append(out, bizapps.Problem{Path: at, Message: c.Label() + " names a workflow that is not one of your live tools for customers."})
		case tools[j].Problem != "":
			out = append(out, bizapps.Problem{Path: at, Message: tools[j].Problem})
		case d.Home != nil && d.Home.Command == c.Name && !tools[j].Reads:
			out = append(out, bizapps.Problem{Path: "/home/command", Message: "The home card is drawn without asking, so " + c.Label() + " must only read."})
		case d.Home != nil && d.Home.Command == c.Name && tools[j].steps.Pin:
			out = append(out, bizapps.Problem{Path: "/home/command", Message: "The home card is drawn without asking, so " + c.Label() + " cannot ask for a PIN."})
		}
		if j < 0 {
			continue
		}
		steps := tools[j].steps
		calls = calls || steps.Calls
		if steps.Calls && d.Connection == nil {
			out = append(out, bizapps.Problem{Path: "/connection", Message: tools[j].Name + " asks your own system. Say where it answers."})
		}
		if steps.Pin && d.Pin == nil {
			out = append(out, bizapps.Problem{Path: "/pin", Message: tools[j].Name + " asks for your customers' PIN, and your app does not say it has one."})
		}
		if steps.Pays && !d.Pays {
			out = append(out, bizapps.Problem{Path: "/pays", Message: tools[j].Name + " asks people to pay. Turn on “People can pay us in it”."})
		}
	}
	if d.Pays {
		var wallet bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM receive_money WHERE tenant_id = $1 AND account_number IS NOT NULL)`, tenant).Scan(&wallet); err != nil {
			return nil, nil, err
		}
		if !wallet {
			out = append(out, bizapps.Problem{Path: "/pays", Message: "People pay into your business's Taskiem wallet. Open one first, under Receive money."})
		}
	}
	if d.Connection != nil && calls {
		for _, a := range []struct{ path, url string }{{"/connection/url", d.Connection.URL}, {"/connection/test_url", d.Connection.TestURL}} {
			if u, err := url.Parse(a.url); err == nil && u.Hostname() != "" && !bizapps.OnHosts(u.Hostname(), hosts) {
				out = append(out, bizapps.Problem{Path: a.path, Message: "Prove that " + u.Hostname() + " is yours first, under Your websites: people's details go only to an address you own."})
			}
		}
		if conn == nil {
			out = append(out, bizapps.Problem{Path: "/connection", Message: "Make the key your system checks our requests with."})
		}
	}
	return out, hosts, nil
}

// errHandleTried rolls a tried word back.
var errHandleTried = errors.New("tried")

// handleTaken says why the business cannot have a word now; "" when it can.
func (s *Server) handleTaken(ctx context.Context, tenant uuid.UUID, handle string) (string, error) {
	if bizapps.HandleProblem(handle) != "" {
		return "", nil // said by the document's own problems
	}
	got := ""
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT taskiem_app_handle_claim($1, $2, $3)`, tenant, handle, bizapps.FoldHandle(handle)).Scan(&got); err != nil {
			return err
		}
		return errHandleTried
	})
	if !errors.Is(err, errHandleTried) {
		return "", err
	}
	return handleWords(handle, got), nil
}

func handleWords(handle, got string) string {
	switch got {
	case "taken":
		return "/" + handle + ", or a word that looks like it, is another company's. Choose another."
	case "soon":
		return "An app can change its word once a year, and yours changed or went live less than a year ago."
	}
	return ""
}

// appHealth is how a company's system is doing.
type appHealth struct {
	KeyHint      string     `json:"key_hint"`
	KeyAt        time.Time  `json:"key_at"`
	NextHint     *string    `json:"next_hint,omitempty"`
	NextAt       *time.Time `json:"next_at,omitempty"`
	Fails        int        `json:"fails"`
	FailingSince *time.Time `json:"failing_since,omitempty"`
	LastOK       *time.Time `json:"last_ok_at,omitempty"`
	Trouble      *string    `json:"trouble,omitempty"`
}

type appVersionOut struct {
	Version     int       `json:"version"`
	State       string    `json:"state"`
	Why         []string  `json:"why,omitempty"`
	PublishedAt time.Time `json:"published_at"`
	Note        *string   `json:"note,omitempty"`
	// Handle and Name are what it is called in this version, which the
	// draft may have changed.
	Handle string `json:"handle"`
	Name   string `json:"name"`
}

type businessAppOut struct {
	// Status: none (no app yet), draft, live, paused or closed.
	Status   string            `json:"status"`
	Rev      int               `json:"rev"`
	Document json.RawMessage   `json:"document"`
	Problems []bizapps.Problem `json:"problems"`
	Changed  bool              `json:"changed"`
	Live     *appVersionOut    `json:"live,omitempty"`
	Waiting  *appVersionOut    `json:"waiting,omitempty"`
	Refused  *appVersionOut    `json:"refused,omitempty"`
	// Some is the version some people have before the rest; SomeTo who: half,
	// some or team.
	Some   *appVersionOut `json:"some,omitempty"`
	SomeTo string         `json:"some_to,omitempty"`
	// ClosesOn is the last day it answers (2027-01-31).
	ClosesOn string `json:"closes_on,omitempty"`
	// InChats: the business's chats with people offer the app.
	InChats bool `json:"in_chats"`
	// OnWhatsApp: its answers are given on WhatsApp too.
	OnWhatsApp bool `json:"on_whatsapp"`
	// Git is where the app is written, when a repository leads it.
	Git        *appGit    `json:"git,omitempty"`
	Connection *appHealth `json:"connection,omitempty"`
	// NotConfirming: its system confirms no payment now, and who pays in it is
	// told that it is slow (person_apps_hold.go).
	NotConfirming *appSilentOut `json:"not_confirming,omitempty"`
	CheckedAs     *string       `json:"checked_as,omitempty"`
	CheckedAt     *time.Time    `json:"checked_at,omitempty"`
	StoppedAt     *time.Time    `json:"stopped_at,omitempty"`
	StopNote      *string       `json:"stopped_note,omitempty"`
	Hosts         []string      `json:"hosts"`
	Tools         []appTool     `json:"tools"`
	People        int           `json:"people"`
	PlanOK        bool          `json:"plan_ok"`
	Colours       []string      `json:"colours"`
	Sees          []string      `json:"sees"`
	CanPublish    bool          `json:"can_publish"`
	// CanAnswer: they may see one person's payments, price them and end them.
	CanAnswer bool `json:"can_answer"`
}

type appGit struct {
	Path string `json:"path"`
	Repo string `json:"repo"`
}

// businessAppStands is the business's app as its page shows it.
func (s *Server) businessAppStands(ctx context.Context, p *Principal) (businessAppOut, error) {
	out := businessAppOut{Status: "none", Problems: []bizapps.Problem{}, Hosts: []string{}, Tools: []appTool{}, Colours: bizapps.Colours, Sees: bizapps.Sees,
		CanPublish: p.Can(PermAppPublish), CanAnswer: p.Can(PermAppAnswer), PlanOK: s.Billing.Require(ctx, p.TenantID, billing.FeatureBusinessApp) == nil}
	var doc *bizapps.Document
	err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		var err error
		if out.Tools, err = s.appTools(ctx, tx, p.TenantID); err != nil {
			return err
		}
		if out.Hosts, err = provedHosts(ctx, tx, p.TenantID); err != nil {
			return err
		}
		a, err := loadBusinessApp(ctx, tx, p.TenantID, false)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Status, out.Rev, out.Document, out.CheckedAs, out.CheckedAt, out.StoppedAt, out.StopNote = a.Status, a.Rev, a.Draft, a.CheckedAs, a.CheckedAt, a.StoppedAt, a.StoppedNote
		if out.InChats, out.OnWhatsApp = a.InChats, a.OnWhatsApp; a.ClosesOn != nil && a.Status != "closed" {
			out.ClosesOn = a.ClosesOn.Format(time.DateOnly)
		}
		if out.NotConfirming, err = s.appSilentTx(ctx, tx, p.TenantID); err != nil {
			return err
		}
		if path, repo, err := appInGit(ctx, tx, p.TenantID); err != nil {
			return err
		} else if path != "" {
			out.Git = &appGit{Path: path, Repo: repo}
		}
		conn, err := loadAppConn(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		if conn != nil {
			out.Connection = &appHealth{KeyHint: conn.Hint, KeyAt: conn.At, NextHint: conn.NextHint, NextAt: conn.NextAt, Fails: conn.Fails, FailingSince: conn.FailingSince, LastOK: conn.OKAt, Trouble: conn.Trouble}
		}
		if doc, err = bizapps.Parse(a.Draft); err != nil {
			return err
		}
		if out.Problems, _, err = s.appProblems(ctx, tx, p.TenantID, doc, conn); err != nil {
			return err
		}
		vs, err := appVersions(ctx, tx, p.TenantID, `true`)
		if err != nil {
			return err
		}
		// One that answers now may be older than the last twenty.
		now, err := appVersions(ctx, tx, p.TenantID, `state IN ('live', 'some', 'waiting')`)
		if err != nil {
			return err
		}
		for _, v := range now {
			if !slices.ContainsFunc(vs, func(o appVersionRow) bool { return o.Version == v.Version }) {
				vs = append(vs, v)
			}
		}
		out.Changed = true
		for i, v := range vs {
			o := &appVersionOut{Version: v.Version, State: v.State, Why: v.Why, PublishedAt: v.PublishedAt, Note: v.Note, Handle: v.Doc.Handle, Name: v.Doc.Name}
			switch {
			case v.State == "live":
				out.Live = o
			case v.State == "some":
				out.Some, out.SomeTo = o, appShareWord(&a.SomeShare)
			case v.State == "waiting":
				out.Waiting = o
			case v.State == "refused" && i == 0:
				out.Refused = o
			}
			if (v.State == "live" && out.Waiting == nil && out.Some == nil || v.State == "some" && out.Waiting == nil || v.State == "waiting") && sameApp(v.Doc, doc) {
				out.Changed = false
			}
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app_customers WHERE tenant_id = $1 AND removed_at IS NULL`, p.TenantID).Scan(&out.People)
	})
	if err != nil {
		return out, err
	}
	if doc != nil && out.Status != "closed" {
		taken, err := s.handleTaken(ctx, p.TenantID, doc.Handle)
		if err != nil {
			return out, err
		}
		if taken != "" {
			out.Problems = append(out.Problems, bizapps.Problem{Path: "/handle", Message: taken})
		}
	}
	out.Problems = nonNil(out.Problems)
	return out, nil
}

// sameApp reports whether two documents say the same.
func sameApp(a, b *bizapps.Document) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

// getBusinessApp is GET /v1/app: the app as it stands, its draft and what
// is wrong with it.
func (s *Server) getBusinessApp(w http.ResponseWriter, r *http.Request) {
	out, err := s.businessAppStands(r.Context(), principalFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// putBusinessApp is PUT /v1/app {document, rev}: the draft kept, as far as
// it is written; rev is the one it was read at, so two people's changes do
// not cover each other.
func (s *Server) putBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		Document json.RawMessage `json:"document"`
		Rev      int             `json:"rev"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := bizapps.Parse(req.Document)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": strings.TrimPrefix(err.Error(), "bizapps: "), "code": "app_document"})
		return
	}
	d.App = bizapps.Version
	raw, _ := json.Marshal(d)
	err = s.tx(r, func(tx pgx.Tx) error {
		if path, repo, err := appInGit(ctx, tx, p.TenantID); err != nil {
			return err
		} else if path != "" {
			return fmt.Errorf("%w: your app is kept in Git: change %s in %s and push", errConflict, path, repo)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO business_apps (tenant_id, draft, updated_by) VALUES ($1, $2, $3) ON CONFLICT (tenant_id) DO UPDATE
			SET draft = $2, draft_rev = business_apps.draft_rev + 1, updated_at = now(), updated_by = $3 WHERE business_apps.draft_rev = $4 AND business_apps.status <> 'closed'`,
			p.TenantID, raw, p.Actor(), req.Rev)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: someone else changed the app since you opened it, or it was closed. Open it again", errConflict)
		}
		return auditTx(r, tx, "app.edit", cmp.Or(d.Handle, "app"), map[string]any{"commands": len(d.Commands)})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.getBusinessApp(w, r)
}

// putBusinessAppConnection is PUT /v1/app/connection {action}: the key the
// company's system checks our requests with. new makes the first one, or,
// when there is one, the next: both sign until finish lets the old one go;
// cancel lets the next one go. A key is told once, as it is made, and
// making one asks for a passkey or an authenticator code.
func (s *Server) putBusinessAppConnection(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		stepUpProof
		Action string `json:"action"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Action != "new" && req.Action != "finish" && req.Action != "cancel" {
		s.fail(w, r, fmt.Errorf("%w: action is new, finish or cancel", errBadRequest))
		return
	}
	if _, ok := s.personStepUp(w, r, req.stepUpProof, appKeyOp, p.TenantID.String(), "changes to your app's key", "changing your app's key"); !ok {
		return
	}
	key, sealed, kms, hint := "", "", "", ""
	if req.Action == "new" {
		key = bizapps.NewKey()
		hint = "…" + key[len(key)-4:]
		var err error
		if sealed, kms, err = s.Vault.SealPlatform(ctx, appKeyPurpose(p.TenantID), []byte(key)); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := loadBusinessApp(ctx, tx, p.TenantID, true); errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: write your app first", errConflict)
		} else if err != nil {
			return err
		}
		var q string
		args := []any{p.TenantID}
		switch req.Action {
		case "new":
			q = `INSERT INTO app_connections (tenant_id, key_sealed, key_kms, key_hint) VALUES ($1, $2, $3, $4) ON CONFLICT (tenant_id) DO UPDATE
				SET next_sealed = $2, next_kms = $3, next_hint = $4, next_at = now()`
			args = append(args, sealed, kms, hint)
		case "finish":
			q = `UPDATE app_connections SET key_sealed = next_sealed, key_kms = next_kms, key_hint = next_hint, key_at = next_at, next_sealed = NULL, next_kms = NULL, next_hint = NULL, next_at = NULL
				WHERE tenant_id = $1 AND next_sealed IS NOT NULL`
		case "cancel":
			q = `UPDATE app_connections SET next_sealed = NULL, next_kms = NULL, next_hint = NULL, next_at = NULL WHERE tenant_id = $1 AND next_sealed IS NOT NULL`
		}
		tag, err := tx.Exec(ctx, q, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: no key is being changed", errConflict)
		}
		return auditTx(r, tx, "app.key."+req.Action, "app", map[string]any{"key": hint})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Action != "cancel" {
		title := map[string]string{"new": "A new key for your app", "finish": "Your app's old key was let go"}[req.Action]
		s.background(ctx, "app key", func(ctx context.Context) {
			s.tellOwnersAt(ctx, p.TenantID, title, "Requests from Taskiem to your system are signed with it. If you did not expect this, look at Your app now.", "/app")
		})
	}
	out, err := s.businessAppStands(ctx, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		businessAppOut
		// Key is told this once.
		Key string `json:"key,omitempty"`
	}{out, key})
}

// appChecked is what a check found.
type appChecked struct {
	OK       bool              `json:"ok"`
	Problems []bizapps.Problem `json:"problems"`
	Tried    []bizapps.Tried   `json:"tried"`
}

// errAppChanged: what was looked at is not what is written now.
var errAppChanged = fmt.Errorf("%w: someone changed the app since you opened it. Look at it again, then publish", errConflict)

// checkApp looks at the draft and, when nothing is wrong with it, tries
// everything on the company's system (spec §9.7). want is the draft that was
// looked at, 0 for whatever it is now.
func (s *Server) checkApp(ctx context.Context, p *Principal, want int) (appChecked, *bizapps.Document, int, []string, error) {
	out := appChecked{Problems: []bizapps.Problem{}, Tried: []bizapps.Tried{}}
	var d *bizapps.Document
	var conn *appConnRow
	var hosts []string
	rev := 0
	err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, p.TenantID, false)
		if err != nil {
			return err
		}
		if a.Status == "closed" {
			return fmt.Errorf("%w: this app is closed", errConflict)
		}
		if rev = a.Rev; want != 0 && rev != want {
			return errAppChanged
		}
		if d, err = bizapps.Parse(a.Draft); err != nil {
			return err
		}
		if conn, err = loadAppConn(ctx, tx, p.TenantID); err != nil {
			return err
		}
		out.Problems, hosts, err = s.appProblems(ctx, tx, p.TenantID, d, conn)
		return err
	})
	if err != nil {
		return out, nil, 0, nil, err
	}
	taken, err := s.handleTaken(ctx, p.TenantID, d.Handle)
	if err != nil {
		return out, nil, 0, nil, err
	}
	if taken != "" {
		out.Problems = append(out.Problems, bizapps.Problem{Path: "/handle", Message: taken})
	}
	out.Problems = nonNil(out.Problems)
	if len(out.Problems) > 0 {
		return out, d, rev, hosts, nil
	}
	keys, err := s.appKeys(ctx, p.TenantID, conn)
	if err != nil {
		return out, nil, 0, nil, err
	}
	out.Tried = nonNil(s.appCaller().Try(ctx, p.TenantID, d, keys, hosts))
	out.OK = !slices.ContainsFunc(out.Tried, func(t bizapps.Tried) bool { return !t.OK })
	return out, d, rev, hosts, nil
}

// appCheckLimited answers 429 when a business tries its system too often.
func (s *Server) appCheckLimited(w http.ResponseWriter, tenant uuid.UUID) bool {
	if s.limiter("app-check:"+tenant.String(), 5*time.Second, 12).Allow() {
		return false
	}
	writeErr(w, http.StatusTooManyRequests, "Too many tries just now. Wait a few seconds.")
	return true
}

// checkBusinessApp is POST /v1/app/check: what is wrong, or what each try
// on the company's system did.
func (s *Server) checkBusinessApp(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if s.appCheckLimited(w, p.TenantID) {
		return
	}
	out, _, _, _, err := s.checkApp(r.Context(), p, 0) //nolint:dogsled // only the result is shown
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// appWaits are why a document waits for a person at Taskiem (spec §9.7):
// the first one, another name, word or web host, or something new to see.
func appWaits(d, live *bizapps.Document, checked bool) []string {
	var why []string
	if live == nil || !checked {
		why = append(why, "first")
	} else {
		if live.Handle != d.Handle {
			why = append(why, "handle")
		}
		if live.Name != d.Name {
			why = append(why, "name")
		}
		if d.Connection != nil && live.Host() != d.Host() {
			why = append(why, "host")
		}
		if slices.ContainsFunc(d.Sees, func(x string) bool { return !slices.Contains(live.Sees, x) }) {
			why = append(why, "sees")
		}
		// A PIN of its own is looked at when it is new, says something else
		// it is for, or is opened by another key.
		if d.Pin != nil && (live.Pin == nil || live.Pin.Why != d.Pin.Why || live.Pin.Key != d.Pin.Key) {
			why = append(why, "pin")
		}
	}
	if len(why) > 0 && bizapps.Protected(d.Handle) {
		why = append(why, "protected")
	}
	return why
}

// appGoLiveTx makes a version the one that answers: for everyone, or, when
// it was published to some people first, for them, beside the live one.
func appGoLiveTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, version int, by string) error {
	var share, live *int
	if err := tx.QueryRow(ctx, `SELECT v.share, a.live_version FROM business_app_versions v JOIN business_apps a ON a.tenant_id = v.tenant_id WHERE v.tenant_id = $1 AND v.version = $2`, tenant, version).Scan(&share, &live); err != nil {
		return err
	}
	if share != nil && live != nil && *live != version {
		if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET state = 'past', over_at = now() WHERE tenant_id = $1 AND state = 'some' AND version <> $2`, tenant, version); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET state = 'some' WHERE tenant_id = $1 AND version = $2`, tenant, version); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE business_apps SET some_at = CASE WHEN some_version = $2 THEN some_at ELSE now() END, some_version = $2, some_share = $3, updated_by = $4 WHERE tenant_id = $1 AND status <> 'closed'`, tenant, version, *share, by)
		if err == nil && tag.RowsAffected() == 0 {
			err = fmt.Errorf("%w: this app is closed", errConflict)
		}
		return err
	}
	for _, q := range []string{
		`UPDATE business_app_versions SET state = 'past', over_at = now() WHERE tenant_id = $1 AND state IN ('live', 'some') AND version <> $2`,
		`UPDATE business_app_versions SET state = 'live', live_at = now(), over_at = NULL, share = NULL WHERE tenant_id = $1 AND version = $2`,
	} {
		if _, err := tx.Exec(ctx, q, tenant, version); err != nil {
			return err
		}
	}
	// Paused stays paused: its business says when it answers again. Closed is
	// for good.
	tag, err := tx.Exec(ctx, `UPDATE business_apps SET status = CASE WHEN status = 'paused' THEN 'paused' ELSE 'live' END, live_version = $2, live_at = COALESCE(live_at, now()), updated_by = $3,
		some_version = NULL, some_share = 0, some_at = NULL WHERE tenant_id = $1 AND status <> 'closed'`, tenant, version, by)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: this app is closed", errConflict)
	}
	_, err = tx.Exec(ctx, `SELECT taskiem_app_handle_mark($1, true)`, tenant)
	return err
}

// errAppWords: something the app says is not allowed on Taskiem.
var errAppWords = errors.New("words Taskiem does not allow")

// publishBusinessApp is POST /v1/app/publish: everything tried, then the
// draft made the app: at once, or once Taskiem's people have looked
// (waiting, with why).
func (s *Server) publishBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	if err := s.Billing.Require(ctx, p.TenantID, billing.FeatureBusinessApp); err != nil {
		s.billingFail(w, r, err)
		return
	}
	var req struct {
		stepUpProof
		// To: everyone (also when left out), half, some (one in ten) or team.
		To string `json:"to"`
		// Rev is the draft whoever presses it has looked at: refused when it
		// is another by now.
		Rev int `json:"rev"`
	}
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	share, ok := appShares[cmp.Or(req.To, "everyone")]
	if !ok {
		s.fail(w, r, fmt.Errorf("%w: to is everyone, half, some or team", errBadRequest))
		return
	}
	// Another word, another address for people's details to go to, or
	// another key that opens their PINs, is confirmed by the person changing it.
	now, moves, err := s.appMoves(ctx, p.TenantID)
	if err == nil && req.Rev != 0 && now != req.Rev {
		err = errAppChanged
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if moves {
		if _, ok := s.personStepUp(w, r, req.stepUpProof, appMoveOp, p.TenantID.String(), "changes to your app's word, its address or its PIN's key", "changing your app's word, its address or its PIN's key"); !ok {
			return
		}
	}
	if s.appCheckLimited(w, p.TenantID) {
		return
	}
	got, d, rev, hosts, err := s.checkApp(ctx, p, now)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !got.OK {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "Your app is not ready yet.", "code": "app_not_ready", "problems": got.Problems, "tried": got.Tried})
		return
	}
	var why []string
	var notAllowed []bizapps.Problem
	version := 0
	err = s.tx(r, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, p.TenantID, true)
		if err != nil {
			return err
		}
		if a.Status == "closed" {
			return fmt.Errorf("%w: this app is closed", errConflict)
		}
		if a.Rev != rev {
			return fmt.Errorf("%w: the app was changed while it was being checked; publish again", errConflict)
		}
		var live *bizapps.Document
		lives, err := appVersions(ctx, tx, p.TenantID, `state = 'live'`)
		if err != nil {
			return err
		}
		if len(lives) > 0 {
			live = lives[0].Doc
		}
		if live != nil && !moves && appMoved(d, live) {
			// Another version went live meanwhile, and beside that one this
			// is to be confirmed.
			return errAppChanged
		}
		if share != nil && live == nil {
			return fmt.Errorf("%w: your first version goes to everyone", errConflict)
		}
		if share != nil && live.Handle != d.Handle {
			return fmt.Errorf("%w: a new word goes to everyone at once. Publish it to everyone, or keep /%s", errConflict, live.Handle)
		}
		var claimed string
		if err := tx.QueryRow(ctx, `SELECT taskiem_app_handle_claim($1, $2, $3)`, p.TenantID, d.Handle, bizapps.FoldHandle(d.Handle)).Scan(&claimed); err != nil {
			return err
		}
		if m := handleWords(d.Handle, claimed); m != "" {
			return fmt.Errorf("%w: %s", errConflict, m)
		}
		why = appWaits(d, live, a.CheckedAt != nil)
		words, err := s.moderator().Texts(ctx, txCache{tx, p.TenantID}, appWords(d, live))
		if err != nil {
			return err
		}
		switch words.Verdict {
		case moderation.Blocked:
			for _, f := range words.Findings {
				if f.Verdict == moderation.Blocked {
					notAllowed = append(notAllowed, bizapps.Problem{Message: fmt.Sprintf("Taskiem does not allow “%s” (%s). Say it another way.", truncateRunes(f.Text, 60), f.Reason)})
				}
			}
			return errAppWords
		case moderation.Allowed:
		default:
			why = append(why, "words")
		}
		if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET state = 'withdrawn' WHERE tenant_id = $1 AND state = 'waiting'`, p.TenantID); err != nil {
			return err
		}
		raw, _ := json.Marshal(d)
		tried, _ := json.Marshal(got.Tried)
		if err := tx.QueryRow(ctx, `INSERT INTO business_app_versions (tenant_id, version, document, links, state, why, tried, published_by, share)
			SELECT $1, COALESCE(max(version), 0) + 1, $2, $3, 'waiting', $4, $5, $6, $7::int FROM business_app_versions WHERE tenant_id = $1 RETURNING version`,
			p.TenantID, raw, hosts, nonNil(why), tried, p.Actor(), share).Scan(&version); err != nil {
			return err
		}
		if len(why) == 0 {
			if err := appGoLiveTx(ctx, tx, p.TenantID, version, p.Actor()); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "app.publish", "/"+d.Handle, map[string]any{"version": version, "waits": nonNil(why), "to": cmp.Or(req.To, "everyone")})
	})
	if errors.Is(err, errAppWords) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "Your app is not ready yet.", "code": "app_not_ready", "problems": notAllowed, "tried": got.Tried})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(why) == 0 && share == nil {
		s.background(ctx, "app to git", func(ctx context.Context) { s.proposeAppToGit(ctx, p.TenantID, version, d, p.Actor()) })
	}
	s.background(ctx, "app published", func(ctx context.Context) {
		if len(why) > 0 {
			s.tellOwnersAt(ctx, p.TenantID, "Your app is waiting for Taskiem", "/"+d.Handle+" was sent to be checked. We tell you when it is live.", "/app")
			return
		}
		s.tellOwnersGood(ctx, p.TenantID, "Your app changed", "A new version of /"+d.Handle+map[bool]string{true: " is live.", false: " is with some people first."}[share == nil], "/app")
	})
	s.getBusinessApp(w, r)
}

// liveAppDoc is the app as it answers people now; nil when it is not live.
func (s *Server) liveAppDoc(ctx context.Context, tenant uuid.UUID) (*bizapps.Document, error) {
	var out *bizapps.Document
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		vs, err := appVersions(ctx, tx, tenant, `state = 'live'`)
		if err == nil && len(vs) > 0 {
			out = vs[0].Doc
		}
		return err
	})
	return out, err
}

// appMoves is the draft as it is now, and whether it gives a live app another
// word or sends people's details to another address.
func (s *Server) appMoves(ctx context.Context, tenant uuid.UUID) (rev int, moves bool, err error) {
	old, err := s.liveAppDoc(ctx, tenant)
	if err != nil {
		return 0, false, err
	}
	err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, tenant, false)
		if err != nil {
			return err
		}
		d, err := bizapps.Parse(a.Draft)
		rev, moves = a.Rev, err == nil && old != nil && appMoved(d, old)
		return err
	})
	return rev, moves, err
}

// appMoved reports whether a document has another word, address or PIN key
// than the live one.
func appMoved(d, live *bizapps.Document) bool {
	return d.Handle != live.Handle || d.Connection != nil && d.Host() != live.Host() ||
		d.Pin != nil && (live.Pin == nil || live.Pin.Key != d.Pin.Key)
}

// appWords are what an app says to people, for the check on words
// (docs/moderation.md), but for what the live one says already.
func appWords(d, live *bizapps.Document) []moderation.Text {
	of := func(d *bizapps.Document) []moderation.Text {
		out := []moderation.Text{{Field: "name", Text: d.Name}, {Field: "about", Text: d.About}}
		if d.Help.Hours != "" {
			out = append(out, moderation.Text{Field: "hours", Text: d.Help.Hours})
		}
		if d.Pin != nil {
			out = append(out, moderation.Text{Field: "pin", Text: d.Pin.Why})
		}
		for _, c := range d.Commands {
			out = append(out, moderation.Text{Field: c.Name, Text: c.Label()}, moderation.Text{Field: c.Name, Text: c.About})
			for _, say := range c.Says {
				out = append(out, moderation.Text{Field: c.Name, Text: say})
			}
			for _, w := range c.FormWords() {
				out = append(out, moderation.Text{Field: c.Name, Text: w})
			}
		}
		return out
	}
	out := of(d)
	if live == nil {
		return out
	}
	old := of(live)
	return slices.DeleteFunc(out, func(t moderation.Text) bool {
		return slices.ContainsFunc(old, func(o moderation.Text) bool { return o.Text == t.Text })
	})
}

// pauseBusinessApp is POST /v1/app/pause {paused}: people are told it is
// paused, or it answers again.
func (s *Server) pauseBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		Paused bool `json:"paused"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	from, to := "live", "paused"
	if !req.Paused {
		from, to = to, from
	}
	word := ""
	err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE business_apps SET status = $3, updated_by = $4 WHERE tenant_id = $1 AND status = $2`, p.TenantID, from, to, p.Actor())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: the app is not %s", errConflict, from)
		}
		if err := tx.QueryRow(ctx, `SELECT document ->> 'handle' FROM business_app_versions WHERE tenant_id = $1 AND state = 'live'`, p.TenantID).Scan(&word); err != nil {
			return err
		}
		return auditTx(r, tx, map[bool]string{true: "app.pause", false: "app.resume"}[req.Paused], "app", nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.background(ctx, "app paused", func(ctx context.Context) {
		if req.Paused {
			s.tellOwnersAt(ctx, p.TenantID, "Your app is paused", "People who use /"+word+" are told so until you let it answer again.", "/app")
			return
		}
		s.tellOwnersGood(ctx, p.TenantID, "Your app answers again", "/"+word+" is no longer paused.", "/app")
	})
	s.getBusinessApp(w, r)
}

// closeBusinessApp is POST /v1/app/close {handle, assertion | totp}: for
// good, its word typed to be sure and, once it is live, confirmed with a
// passkey or an authenticator code. The word is kept free for 12 months.
func (s *Server) closeBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		stepUpProof
		Handle string `json:"handle"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	live, err := s.liveAppDoc(ctx, p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	word := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(req.Handle), "/"))
	if live != nil && word == live.Handle {
		if _, ok := s.personStepUp(w, r, req.stepUpProof, appCloseOp, p.TenantID.String(), "closing an app", "closing your app"); !ok {
			return
		}
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, p.TenantID, true)
		if err != nil {
			return err
		}
		d, err := bizapps.Parse(a.Draft)
		if err != nil {
			return err
		}
		vs, err := appVersions(ctx, tx, p.TenantID, `state = 'live'`)
		if err != nil {
			return err
		}
		if len(vs) > 0 {
			d = vs[0].Doc
		}
		if a.Status == "closed" || word != d.Handle || a.Live != nil && live == nil {
			return fmt.Errorf("%w: write the app's word, %s, to close it", errConflict, d.Handle)
		}
		if a.Live == nil {
			if err := forgetAppTx(ctx, tx, p.TenantID, p.Actor()); err != nil {
				return err
			}
		} else {
			if err := closeAppTx(ctx, tx, p.TenantID, p.Actor()); err != nil {
				return err
			}
			// Whoever has it is told by the round that tells of a day
			// (RunAppClosings), so a server that stops now loses nobody.
			if _, err := tx.Exec(ctx, `UPDATE business_apps SET closed_now_at = now() WHERE tenant_id = $1`, p.TenantID); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "app.close", "/"+d.Handle, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if live != nil {
		s.background(ctx, "app closed", func(ctx context.Context) {
			s.tellOwnersAt(ctx, p.TenantID, "Your app is closed", "/"+live.Handle+" answers nobody any more. People who have it are told.", "/app")
		})
	}
	s.getBusinessApp(w, r)
}

// forgetAppTx lets an app that was never live go: nobody has it. What
// Taskiem's people decided about it (stopped, or a version refused) stays,
// and so does which workflows a start made, for they are in no chat until
// an app of theirs was live.
func forgetAppTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) error {
	var keep bool
	if err := tx.QueryRow(ctx, `SELECT stopped_at IS NOT NULL OR started <> '{}' OR EXISTS (SELECT 1 FROM business_app_versions v WHERE v.tenant_id = a.tenant_id AND v.state = 'refused')
		FROM business_apps a WHERE tenant_id = $1`, tenant).Scan(&keep); err != nil {
		return err
	}
	qs := []string{`DELETE FROM app_listings WHERE tenant_id = $1`, `DELETE FROM app_connections WHERE tenant_id = $1`, `SELECT taskiem_app_handle_mark($1, false)`}
	if keep {
		qs = append(qs, `UPDATE business_app_versions SET state = 'withdrawn' WHERE tenant_id = $1 AND state = 'waiting'`)
	} else {
		qs = append(qs, `DELETE FROM business_app_versions WHERE tenant_id = $1`, `DELETE FROM business_apps WHERE tenant_id = $1`)
	}
	for _, q := range qs {
		if _, err := tx.Exec(ctx, q, tenant); err != nil {
			return err
		}
	}
	if !keep {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE business_apps SET draft = '{}', draft_rev = 0, git_path = NULL, updated_at = now(), updated_by = $2 WHERE tenant_id = $1`, tenant, by)
	return err
}

// testPhone is the made-up person's a try is for, unless another is typed.
const testPhone = "+2348000000000"

// tryBusinessApp is POST /v1/app/try {command, input, preview, phone}:
// one request to the company's test address (the real one when there is
// none), in the test mode, and everything that went and came back. A real
// person's phone typed with no test address asks the company's real system
// about them, so that is for those who may see customers' details.
func (s *Server) tryBusinessApp(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		Command string         `json:"command"`
		Input   map[string]any `json:"input"`
		Preview bool           `json:"preview"`
		Full    bool           `json:"full"`
		Name    string         `json:"name"`
		Phone   string         `json:"phone"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if s.appCheckLimited(w, p.TenantID) {
		return
	}
	var d *bizapps.Document
	var conn *appConnRow
	var hosts []string
	if err := s.tx(r, func(tx pgx.Tx) error {
		a, err := loadBusinessApp(ctx, tx, p.TenantID, false)
		if err != nil {
			return err
		}
		if d, err = bizapps.Parse(a.Draft); err != nil {
			return err
		}
		if conn, err = loadAppConn(ctx, tx, p.TenantID); err != nil {
			return err
		}
		hosts, err = provedHosts(ctx, tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	c, ok := d.Command(req.Command)
	switch {
	case !ok:
		writeErr(w, http.StatusUnprocessableEntity, "Your app has no such command.")
		return
	case c.Plan != "":
		writeErr(w, http.StatusUnprocessableEntity, "This one asks people to agree to a repeated payment. See it on the right of its page.")
		return
	case c.Workflow != "":
		writeErr(w, http.StatusUnprocessableEntity, "A workflow answers this one. Try it from Workflows.")
		return
	case conn == nil || d.Connection == nil:
		writeErr(w, http.StatusUnprocessableEntity, "Write your system's address and make its key first.")
		return
	}
	address := cmp.Or(d.Connection.TestURL, d.Connection.URL)
	if u, err := url.Parse(address); err != nil || !bizapps.OnHosts(u.Hostname(), hosts) {
		writeErr(w, http.StatusUnprocessableEntity, "Prove that this web address is yours first, under Your websites.")
		return
	}
	if _, err := c.Fields(); err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if req.Input == nil {
		req.Input = map[string]any{}
	}
	if probs := c.InputProblems(req.Input); len(probs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "The values do not fit the form.", "problems": probs})
		return
	}
	phone := cmp.Or(strings.TrimSpace(req.Phone), testPhone)
	if phone != testPhone && d.Connection.TestURL == "" && slices.Contains(d.Sees, bizapps.SeesPhone) && !p.Can(PermPIIReveal) {
		writeErr(w, http.StatusForbidden, "With no test address, this asks your real system about a real person. Leave the phone number empty, add a test address, or ask someone who may see customers' details.")
		return
	}
	keys, err := s.appKeys(ctx, p.TenantID, conn)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	preview := req.Preview && !c.AnswersAtOnce
	id := uuid.Must(uuid.NewV7())
	who := bizapps.Customer{ID: "cus_test0000000000000000", Language: "en"}
	if slices.Contains(d.Sees, bizapps.SeesName) {
		who.Name = cmp.Or(strings.TrimSpace(req.Name), "Test Person")
	}
	if slices.Contains(d.Sees, bizapps.SeesPhone) {
		who.Phone = phone
	}
	q := bizapps.Call{Tenant: p.TenantID, URL: address, Keys: keys, ID: bizapps.RequestID(id, preview), Doc: d, Links: hosts, Timeout: bizapps.CommandTimeout,
		Request: bizapps.Request{Kind: bizapps.KindCommand, Command: c.Name, Input: req.Input, Preview: preview, Full: req.Full && c.AnswersAtOnce, Customer: who, Channel: "app", Mode: bizapps.ModeTest}}
	res, err := s.appCaller().Do(ctx, q)
	var t *bizapps.Trouble
	if err != nil && !errors.As(err, &t) {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"request": q.ID, "address": address, "sent": json.RawMessage(res.Body), "status": res.Status, "took_ms": res.Took.Milliseconds(), "got": string(res.Got[:min(len(res.Got), 20_000)])}
	state := "done"
	var kind, whyNot any
	switch {
	case t != nil:
		state, kind, whyNot = "trouble", t.Kind, cutRunes(t.Why, 500)
		out["trouble"], out["why"] = t.Kind, t.Why
	case res.Reply.Sorry != nil:
		state = "sorry"
		out["sorry"] = res.Reply.Sorry
	case res.Reply.Full != nil:
		out["full"] = res.Reply.Full
	case res.Reply.Answer != nil && res.Reply.Ends():
		out["answer"] = res.Reply.Answer
	case !res.Reply.Ends():
		// More is needed, or it comes later: said, and that is all a try does.
		out["more"] = res.Reply
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, version, kind, command, state, reads, trouble, why, took_ms, tries, ended_at)
			VALUES ($1, $2, 0, 'try', $3, $4, $5, $6, $7, $8, 1, now())`, id, p.TenantID, c.Name, state, c.AnswersAtOnce, kind, whyNot, res.Took.Milliseconds())
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// appRequestRow is one thing asked, as the company sees it: the person
// only by the id the company knows them by.
type appRequestRow struct {
	ID        uuid.UUID  `json:"id"`
	Request   string     `json:"request"`
	Kind      string     `json:"kind"`
	Command   string     `json:"command"`
	Customer  *string    `json:"customer,omitempty"`
	State     string     `json:"state"`
	Trouble   *string    `json:"trouble,omitempty"`
	Why       *string    `json:"why,omitempty"`
	TookMS    *int       `json:"took_ms,omitempty"`
	RunID     *uuid.UUID `json:"run_id,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

var appRequestCols = `id, kind, command, customer_id, ` + appStateNow + `, trouble, why, took_ms, run_id, created_at`

func scanAppRequest(row pgx.CollectableRow) (appRequestRow, error) {
	var a appRequestRow
	err := row.Scan(&a.ID, &a.Kind, &a.Command, &a.Customer, &a.State, &a.Trouble, &a.Why, &a.TookMS, &a.RunID, &a.CreatedAt)
	a.Request = bizapps.RequestID(a.ID, false)
	return a, err
}

// businessAppRequests is GET /v1/app/requests: what was asked, the newest
// first, 50 at a time (before: the last one's id); troubles=1 those that
// went wrong only; and the last 24 hours in numbers.
func (s *Server) businessAppRequests(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	before := uuid.Max
	if v := r.URL.Query().Get("before"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: before is a request's id", errBadRequest))
			return
		}
		before = id
	}
	var list []appRequestRow
	var asked, went, slow int
	err := s.tx(r, func(tx pgx.Tx) error {
		// The ids are in the order of their time (v7).
		rows, err := tx.Query(ctx, `SELECT `+appRequestCols+` FROM app_requests WHERE tenant_id = $1 AND id < $2 AND ($3 = false OR (`+appStateNow+`) IN ('trouble', 'unknown') OR trouble IS NOT NULL) ORDER BY id DESC LIMIT 51`,
			tenant, before, r.URL.Query().Get("troubles") == "1")
		if err != nil {
			return err
		}
		if list, err = pgx.CollectRows(rows, scanAppRequest); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE (`+appStateNow+`) IN ('trouble', 'unknown') OR trouble IS NOT NULL), COALESCE(percentile_disc(0.95) WITHIN GROUP (ORDER BY took_ms), 0)
			FROM app_requests WHERE tenant_id = $1 AND kind NOT IN ('try', 'tell') AND created_at > now() - interval '24 hours'`, tenant).Scan(&asked, &went, &slow)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	more := len(list) > 50
	list = list[:min(len(list), 50)]
	writeJSON(w, http.StatusOK, map[string]any{"requests": nonNil(list), "more": more, "day": map[string]int{"asked": asked, "troubles": went, "p95_ms": slow}})
}

// businessAppRequest is GET /v1/app/requests/{id}: one, with what was sent
// and what came back while they are kept (7 days). Opening it is on the
// record: it is a customer's. What a person filled in and has not said yes
// to is theirs alone, and whoever may not see customers' details sees which
// were filled in, not what (hidden).
func (s *Server) businessAppRequest(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	tenant := p.TenantID
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	out := struct {
		appRequestRow
		Input  any  `json:"input,omitempty"`
		Answer any  `json:"answer,omitempty"`
		Kept   bool `json:"kept"`
		Hidden bool `json:"hidden,omitempty"`
	}{}
	err = s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+appRequestCols+` FROM app_requests WHERE tenant_id = $1 AND id = $2`, tenant, id)
		if err != nil {
			return err
		}
		if out.appRequestRow, err = pgx.CollectExactlyOneRow(rows, scanAppRequest); err != nil {
			return err
		}
		var in, ans map[string]any
		if err := tx.QueryRow(ctx, `SELECT input, answer FROM app_requests WHERE id = $1`, id).Scan(&in, &ans); err != nil {
			return err
		}
		out.Input, out.Answer = s.openAppBody(ctx, tx, tenant, in), s.openAppBody(ctx, tx, tenant, ans)
		out.Kept = in != nil || ans != nil
		if !out.Kept {
			return nil
		}
		if out.State == "asking" || out.State == "needs" || out.State == "cancelled" || out.State == "expired" {
			out.Input = nil
		}
		if out.Kind != "try" && !p.Can(PermPIIReveal) {
			if m, ok := out.Input.(map[string]any); ok {
				for k := range m {
					m[k] = "•••"
				}
			}
			out.Answer, out.Hidden = nil, true
			return nil
		}
		return auditTx(r, tx, "app.request.open", id.String(), map[string]any{"customer": strOr(out.Customer)})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// businessAppPeople is GET /v1/app/people: how many added it and how many
// used it, by month, and who, by the id the company's system is told.
func (s *Server) businessAppPeople(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	type person struct {
		Customer string     `json:"customer"`
		AddedAt  time.Time  `json:"added_at"`
		LastUsed *time.Time `json:"last_used_at,omitempty"`
		Removed  *time.Time `json:"removed_at,omitempty"`
	}
	type month struct {
		Month string `json:"month"`
		Used  int    `json:"used"`
	}
	var list []person
	var months []month
	var now, removed int
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT customer_id, added_at, last_used_at, removed_at FROM app_customers WHERE tenant_id = $1 ORDER BY COALESCE(last_used_at, added_at) DESC LIMIT 200`, tenant)
		if err != nil {
			return err
		}
		if list, err = pgx.CollectRows(rows, pgx.RowToStructByPos[person]); err != nil {
			return err
		}
		if rows, err = tx.Query(ctx, `SELECT to_char(created_at AT TIME ZONE 'Africa/Lagos', 'YYYY-MM') AS m, count(DISTINCT customer_id)::int FROM app_requests
			WHERE tenant_id = $1 AND kind = 'command' AND customer_id IS NOT NULL AND created_at > now() - interval '12 months' GROUP BY m ORDER BY m DESC`, tenant); err != nil {
			return err
		}
		if months, err = pgx.CollectRows(rows, pgx.RowToStructByPos[month]); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE removed_at IS NULL), count(*) FILTER (WHERE removed_at IS NOT NULL) FROM app_customers WHERE tenant_id = $1`, tenant).Scan(&now, &removed)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"added": now, "removed": removed, "months": nonNil(months), "people": nonNil(list)})
}

// openAppBody opens what was sent or answered; nil when it is gone.
func (s *Server) openAppBody(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env map[string]any) any {
	if env == nil {
		return nil
	}
	v, err := s.Vault.OpenTx(ctx, tx, tenant, env)
	if err != nil {
		return nil
	}
	return v
}

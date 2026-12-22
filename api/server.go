// Package api is Taskiem's public REST API (spec 2.1, role "api"): used by
// the web app, the CLI, SDKs, and partners.
package api

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/attribute"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/catalogue"
	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/embedsites"
	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/httpsec"
	"github.com/israel-duff/taskiem/engine/inmail"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/lru"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/peoplechats"
	"github.com/israel-duff/taskiem/engine/phoneindex"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/remote"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/telemetry"
	"github.com/israel-duff/taskiem/engine/wasmconn"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Server serves the API.
type Server struct {
	// ChatCodes finds the business a chat link's code names
	// (taskiem-for-everyone §8.2; stream B's customer_chat_codes); nil
	// knows no code (customer_app.go).
	ChatCodes ChatCodeResolver
	// ChatPolicy answers who may message whom, contacts, shown numbers,
	// read ticks and the stranger checks for chats between people
	// (people-chatting §5.4, §8.4); nil is finding people's own (People,
	// through peopleJoin, people_join.go). Tests set another.
	ChatPolicy peoplechats.Policy
	// PersonLinks finds the person a person's link names (§5.2); nil is
	// People's links (peopleJoin).
	PersonLinks peoplechats.LinkResolver
	// peopleKeys seal each person's copy of their people chats.
	peopleKeysOnce sync.Once
	peopleKeys     *peoplechats.Keys
	// CustomerAnswered hears when a business writes to a person in the app
	// (taskiem-for-everyone §9: the browser chat's SMS fallback, stream B);
	// nil tells no one.
	CustomerAnswered CustomerAnswerHook
	// closedReplyFault, when set, fails the closed reply after it is
	// claimed (tests: a failure keeps the customer's message).
	closedReplyFault func() error
	// OrderReadInline reads a customer's message for an order before the
	// webhook answers, not in the background (tests).
	OrderReadInline bool
	// OrderTransfers, when set, says whether a business can take an order's
	// payment by transfer on its page (tests); else its payment rail does.
	OrderTransfers func(ctx context.Context, tenant uuid.UUID) bool

	// DiaryWindow is how long changes wait to be told together on the
	// chat apps (chat_changes.go); 0 is a minute.
	DiaryWindow time.Duration
	// BriefingClock is the time the morning briefing reads (time.Now when
	// nil; tests set it to before or after 8am Lagos).
	BriefingClock func() time.Time
	diary         diaryQueue
	// chatGate caps the open Chat page streams (chat_stream.go).
	chatGate chatStreamGate
	// chatActorGate caps them per person or API key, so one member's tabs
	// do not take the whole business's.
	chatActorGate chatStreamGate
	// runGate caps the open run streams per person, key or end user
	// (stream.go).
	runGate chatStreamGate
	// liveGate caps the open live connections of You (people_live.go), per
	// person and per server.
	liveGate chatStreamGate
	// pageGate caps the open pages kept up to date (pages_live.go).
	pageGate chatStreamGate
	// pageActorGate caps them per person or API key.
	pageActorGate chatStreamGate
	// PageLiveRecheck is how often an open page signs its viewer in again
	// (zero: thirty seconds; tests set it shorter).
	PageLiveRecheck time.Duration
	// PageLiveEvery is how often an open page asks what changed (zero: two
	// seconds; tests set it shorter).
	PageLiveEvery time.Duration
	// ChatStreamPing is how often an open chat stream says something when it
	// has nothing to say (zero: ten seconds).
	ChatStreamPing time.Duration
	Store          *runtime.Store
	Vault          *secrets.Vault
	Registry       *connector.Registry
	Logger         *slog.Logger
	// AllowSignup enables POST /v1/signup (self-serve tenants; off by default
	// until Phase 4).
	AllowSignup bool
	// AppMinVersion is the lowest phone app version this server serves
	// (TASKIEM_APP_MIN_VERSION, GET /v1/app/config); empty is the first.
	AppMinVersion string
	// SupportEmail is where people write to Taskiem (TASKIEM_SUPPORT_EMAIL):
	// told by GET /v1/app/config, and shown on the privacy notice and the
	// page saying how to delete an account. Empty: not shown.
	SupportEmail string
	// SignupPerAddress is how many signups one client address may make a
	// day, across every replica (TASKIEM_SIGNUP_PER_ADDRESS); 0 is the
	// default (5), negative is no limit.
	SignupPerAddress int
	// SignupBlockedDomains are email domains (and their subdomains) that
	// may not sign up, besides the built-in throwaway services
	// (TASKIEM_SIGNUP_BLOCKED_DOMAINS).
	SignupBlockedDomains []string
	// ChatSignup is signing up from chat (chat_signup.go); Terms the terms
	// and privacy notice every way in asks people to agree to.
	ChatSignup ChatSignupConfig
	Terms      TermsConfig
	// BindingDormantDays is how long a chat binding may be silent before it
	// is dormant: sent nothing, acting on nothing until proven again, and
	// removed after as long again (TASKIEM_BINDING_DORMANT_DAYS); 0 is off.
	BindingDormantDays int
	// ChatHistoryDays is how long the Taskiem conversation's history is
	// kept (TASKIEM_CHAT_HISTORY_DAYS; DefaultChatHistoryDays when 0).
	ChatHistoryDays int
	// termsAsked are the people asked about, or agreed to, the current
	// terms since start: chat does not look them up again.
	termsAsked sync.Map
	// voiceAudio holds a voice command's recording from its sending until
	// it is read (voice_commands.go).
	voiceAudio sync.Map
	// oldColumnsChecked are the businesses whose workflows were checked
	// for the catalogue's old stock columns since start (stock_oldcolumns.go).
	oldColumnsChecked sync.Map
	// walletKeptTried are the money spaces whose wallet number was last
	// tried for wallet to wallet (you_wallet.go), and when: a number the
	// banks' list cannot place is not asked of it on every read.
	walletKeptTried sync.Map
	// payrollNames are each business's Payrolla employee names, kept a
	// few minutes for the chat (payroll_names.go).
	payrollNames payrollNameCache
	// DocsURL is where the web app's help links point (TASKIEM_DOCS_URL);
	// empty shows the in-product help only.
	DocsURL string
	// SecureCookies sets the Secure flag on session cookies (production).
	SecureCookies bool
	// Ingest receives inbound webhooks (role "edge"); nil omits /hooks.
	Ingest http.Handler
	// TrustProxy takes the client address from the last X-Forwarded-For
	// hop, which the load balancer in front of the API appends. Leave it off
	// when clients connect directly, or they could spoof their address.
	TrustProxy bool
	// SiteProver checks embed sites' proofs (docs/embed-sites.md); nil
	// uses DNS and fetches through a default egress guard.
	SiteProver *embedsites.Prover
	// PublicHosts are the public host's own domains (the preview domain):
	// never an embed site. The first is where storefronts are previewed.
	PublicHosts []string
	// DomainTarget is where businesses point their own domains
	// (TASKIEM_PUBLIC_CNAME, TASKIEM_PUBLIC_ADDRESSES; storefront_domains.go).
	DomainTarget storefront.DomainTarget
	// Media stores storefront photos in tenants' Xenibase storage
	// (docs/media.md); nil refuses uploads.
	Media *media.Service
	// Push sends a notification to the browsers a member allowed when a chat
	// message comes and the app is closed (push.go, docs/spec/chat-push.md). Nil,
	// or with no keys, it is off.
	Push *push.Sender
	// Moderator checks storefront images before they may be shown (S8);
	// nil records them as unreviewed.
	Moderator storefront.Moderator
	// Orders are the storefront's orders (S3); nil: none are shown.
	Orders *storefront.Orders
	// CatalogueNow reads a business's catalogue table as it is now, for
	// the prices a linked order is accepted at with no person
	// (links.ReadTablePrices). Nil: the storefront orders' own reader
	// (Orders.Live).
	CatalogueNow storefront.Live
	// Invoices are the business's invoices to its customers (decision
	// 0045); nil: their routes answer that they are not available.
	Invoices *invoicing.Invoices
	// ReceivePayoutFeeKobo is the room a sweep to the bank leaves for the
	// payout's fee (TASKIEM_ISWALLET_PAYOUT_FEE_KOBO); 0 is ₦100.
	ReceivePayoutFeeKobo int64
	// Matcher matches money to invoices (T5); nil: one is made from
	// Invoices.
	Matcher *matching.Matcher
	// AccountRails issue students' account numbers and read customers'
	// credits back (B4); nil: Invoices.Rails, when it can.
	AccountRails invoicing.CapabilityRails
	// SchoolInboxKey opens what school families send from their pages
	// (the public host's inbox key, storefront.InboxKey of
	// TASKIEM_PUBLIC_KEY); nil: the family inbox is not drained here.
	SchoolInboxKey []byte
	// SavedFiles makes the links to saved files the chat outbox sends; nil:
	// SavedFileLinks on the store's pool and PublicURL (saved_file_links.go).
	SavedFiles notify.FileLinks
	// Forms are hosted forms' api side (S7); nil: forms cannot be deployed.
	Forms *forms.Service
	// Email is inbound email's api side (N10); MailDomain is where
	// workflows' addresses are (TASKIEM_MAIL_DOMAIN). Without either,
	// email triggers publish but have no address yet.
	Email      *inmail.Service
	MailDomain string
	// Static serves the web app; nil omits it.
	Static http.Handler
	// EmbedDir holds the embedded builder's bundle (taskiem.js, served at
	// /embed/v1/taskiem.js; docs/embedding.md); empty serves none.
	EmbedDir string
	// Egress guards the server's own outbound calls (Git hosts, key
	// checks, OAuth); nil uses a default guard.
	Egress *egress.Guard
	// Connectors loads tenants' own WebAssembly connectors; nil refuses
	// uploads.
	Connectors *wasmconn.Source
	// Catalogue runs the automated checks on connector packages submitted
	// to the public catalogue; nil refuses submissions (browsing and
	// installing still work).
	Catalogue *catalogue.Checker
	// PublicURL is where people reach the web app (TASKIEM_PUBLIC_URL);
	// single sign-on and OAuth connection callbacks are built from it.
	// BillBanks lists the banks a payments connection pays, for paying a
	// linked supplier's bill (bills.go); nil asks the connection.
	BillBanks func(ctx context.Context, tenant uuid.UUID, connection string) ([]map[string]any, error)
	PublicURL string
	// PlatformHosts are the names the platform itself is reached by
	// besides PublicURL's and HooksURL's (TASKIEM_PLATFORM_HOSTS): an API
	// name, an old name kept working. None is ever a custom domain, so a
	// request for one never waits on a host lookup.
	PlatformHosts []string
	// HooksURL is where providers reach /hooks (TASKIEM_HOOKS_URL); the
	// addresses on the Connections page are built from it, or from
	// PublicURL + /hooks when it is empty.
	HooksURL string
	// OAuthClients are Taskiem's registrations with providers whose
	// connectors connect by OAuth, by connector id
	// (TASKIEM_OAUTH_<CONNECTOR>_CLIENT_ID and _CLIENT_SECRET); a connector
	// without one is not linkable (oauthconnections.go).
	OAuthClients map[string]OAuthClient
	// LoginBurst is how many sign-in attempts an address may make at once
	// (then one every six seconds); default 10.
	LoginBurst int
	// CodeSendsHourly is how many sign-in and sign-up codes Taskiem sends
	// to phones in an hour, over every server, whoever asks (default
	// 2000); CodeSendsAbroadHourly is how many of them go to numbers
	// outside Nigeria (default 100). Past either, no code is sent and the
	// refusal is logged as an error for the operator.
	CodeSendsHourly, CodeSendsAbroadHourly int
	// AppLinks is which phone apps this server's links and passkeys belong
	// to (applinks.go); empty serves no well-known files.
	AppLinks AppLinks
	// WebAuthn is the relying party for passkeys; empty turns them off.
	WebAuthn webauthn.Config
	// RequireAdminPasskeys holds members with administrative permissions to
	// passkeys in every business, whatever their settings (passkey_rule.go;
	// off by default since docs/spec/optional-passkeys.md).
	RequireAdminPasskeys bool
	// Done, when closed, ends long-lived streams so shutdown is prompt.
	Done <-chan struct{}
	// Alerts sends channels' test messages; nil refuses them.
	Alerts *alerts.Alerter
	// AI drafts workflows from goals (spec 12, docs/ai.md); nil turns AI
	// building off (503 on /v1/ai/build).
	AI *AISettings
	// AnchorKey is the public key audit anchors are signed with, published
	// to tenants so they can check anchors themselves.
	AnchorKey ed25519.PublicKey
	// RetiredAnchorKeys are earlier anchor keys' public halves: anchors
	// made before the key was changed verify with them.
	RetiredAnchorKeys []ed25519.PublicKey
	// WhatsApp is the platform number (spec 11); nil turns the channel off.
	WhatsApp *whatsapp.Platform
	// WhatsAppPublic answers numbers bound to no one; nil sends how to link.
	WhatsAppPublic WhatsAppPublic
	// Telegram is the platform bot (decision 0035); nil turns the channel off.
	Telegram *telegram.Platform
	// Slack is Taskiem's Slack app, for approvals in a business's workspace
	// (decision 0051, slack.go); nil turns the channel off.
	Slack *SlackApp
	// Reach are the people outside each business who asked for updates on
	// WhatsApp or Telegram (N11, decision 0039); ReachKeys open what a
	// thank-you page's code carries, ReachHost is the form host their
	// standing page is on, and Messages sends by SMS what cannot go on a
	// chat app. nil Reach: updates are off.
	Reach     *reach.Book
	ReachKeys *forms.Keys
	ReachHost string
	Messages  *sender.Queue
	// CodeSMS texts a person their own sign-in code (phone_signin.go), with
	// no tenant and no outbox; nil when no SMS provider is configured, and
	// codes then go by WhatsApp only.
	CodeSMS interface {
		SendCode(ctx context.Context, number, text string) error
	}
	// PhoneCodesToChat is staging's test mode for phone codes
	// (TASKIEM_PHONE_CODES_TO_CHAT=staging, phone_codes_to_chat.go): no code
	// goes by WhatsApp or SMS. Testing only, never production.
	PhoneCodesToChat bool
	// ChatLinks are businesses' chat links (customer_links.go,
	// engine/chatlinks); nil or without a key: none.
	ChatLinks *chatlinks.Links
	// PhoneIndex finds a person's storefront orders by their verified
	// phone (engine/phoneindex); nil: none are found.
	PhoneIndex *phoneindex.Index
	// People is finding people and what each may see of another
	// (people.go, engine/people); nil: one with no key (no links, contact
	// matching or adding contacts).
	People *people.People
	// peopleDefault is finding people without a key, when People is nil.
	peopleOnce    sync.Once
	peopleDefault *people.People
	// Answered tells a person in the browser chat that a business answered
	// them (engine/chatlinks.Tell); nil tells no one.
	Answered chatlinks.Teller
	// AppGetURL is where people get the Taskiem app (TASKIEM_APP_GET_URL):
	// the chat link's page and the shared number point there; "" leaves
	// it out.
	AppGetURL string
	// UpdateChatTemplate: the taskiem_update_chat template, which carries
	// "Reply in the Taskiem app" outside WhatsApp's 24 hours, is approved
	// (TASKIEM_WA_UPDATE_CHAT_TEMPLATE); until then the link goes only in
	// messages inside the window (docs/spec/taskiem-for-everyone.md §12).
	UpdateChatTemplate bool
	// Riders are the businesses' own riders (dispatch D1); nil: none.
	Riders *riders.Riders
	// Dispatch is their deliveries (D2 to D5); nil: none. ProofStore, when
	// set, keeps a rider's proof photo instead of Media (tests).
	Dispatch   *dispatch.Dispatch
	ProofStore func(ctx context.Context, tenant uuid.UUID, data []byte) (string, error)
	// Stock is the shops' stock movements (docs/spec/stock.md); nil: the
	// catalogue's stock is changed as before, with no movements.
	Stock *stock.Stock
	// Purchases is the shops' suppliers and purchase orders (stock K3);
	// nil: none.
	Purchases *stock.Purchases
	// ChatSigner signs approval decision and hand-off tokens when WhatsApp
	// is off (with WhatsApp on, its signer is used for both channels).
	ChatSigner whatsapp.Signer
	// USSD tunes the USSD fast path (ussd.go).
	USSD USSDSettings
	// Languages turns languages beyond English on for WhatsApp, USSD and
	// SMS (languages.go, docs/languages.md); nil: English only.
	Languages *LanguageSettings
	// Voice transcribes WhatsApp voice notes (a beta; whatsapp_voice.go);
	// nil: people are asked to type.
	Voice *VoiceSettings
	// Billing is plans, subscriptions and payments (billing.go); nil or
	// not enabled is billing off: the internal plan, every feature.
	Billing *billing.Service
	// Remote applies remotely registered triggers' subscriptions at their
	// providers right after a publish or undeploy (decision 0021); the
	// scheduler retries what it cannot finish. Nil leaves it all to the
	// scheduler.
	Remote *remote.Reconciler
	// CodeLimits bound tenant code compiled or checked in this process
	// (codegate.go).
	CodeLimits CodeLimits
	// HSTS is the Strict-Transport-Security value sent on the platform's
	// own host (TASKIEM_HSTS); empty sends none.
	HSTS string
	// Status is the public status page and its admin API (status.go); nil
	// turns both off.
	Status *StatusSettings
	// Ops is the operator console's API, /v1/ops (ops.go, decision 0027);
	// nil turns it off.
	Ops *OpsSettings
	// Draining reports that the process is shutting down: /readyz answers
	// 503 so load balancers stop sending requests, while those already
	// sent are still served (docs/reliability.md#graceful-shutdown).
	Draining func() bool
	// Tables provisions and keeps organisations' data table projects
	// (datatables.go, decision 0033); nil answers 503 tables_unavailable.
	Tables *datatables.Service

	code         codeGate                            // tenant code admitted at once (codegate.go)
	ussd         ussdState                           // USSD channels, sessions and menus (ussd.go)
	chanSettings lru.Cache[uuid.UUID, tenantChannel] // tenants' language settings (languages.go); bounded (S34)
	limiters     limiterSet                          // sign-in and other unauthenticated attempts
	hosts        hostCache                           // custom domains: Host to embed app
	// hostLookup finds the app a custom domain serves (tests); nil asks
	// the database.
	hostLookup func(ctx context.Context, host string) (uuid.UUID, error)
	// hostList lists the verified custom domains with their apps, up to
	// max, and whether that is all of them (tests); nil asks the database.
	hostList   func(ctx context.Context, max int) (hosts map[string]uuid.UUID, whole bool, err error)
	defs       lru.Cache[string, *wd.Definition] // "workflow/version"; versions are immutable, bounded (S34)
	stockLow   lru.Cache[uuid.UUID, lowSeen]     // businesses' low items, for the evening and morning messages (stock_sales.go)
	previews   *lru.Cache[string, *madePreview]  // link previews by whose and URL (link_preview.go)
	previewsMu sync.Mutex
	holds      previewHolds // the composer's previews, waiting to be sent (link_preview.go)
	// previewClock stands in for the clock of held previews (tests).
	previewClock func() time.Time
	// previewAnyPort lets a link preview reach any port (tests' local pages).
	previewAnyPort bool
	bg             sync.WaitGroup
	bgActive       atomic.Int64 // work running after its request was answered (reset emails)
	// groupPushing: group messages' pushes being queued after their send
	// committed (people_group_messages.go); groupTickRuns: the live
	// connection's recomputing of a group's ticks (people_group_live.go).
	groupPushing, groupTickRuns atomic.Int64
}

// Handler builds the router.
func (s *Server) Handler() http.Handler {
	if s.Logger == nil {
		s.Logger = slog.Default()
	}
	s.initCodeLeases() // the per-tenant code share across replicas (codegate.go)
	if s.Store != nil && s.Store.Saved == nil {
		s.Store.Saved = s.savedForRuns // saved things a run reads (saved_runs.go)
	}
	if s.Store != nil && s.Store.CustomersChild == nil {
		s.Store.CustomersChild = s.customersChild // what a customers' tool's run may run (tools_customers.go)
	}
	s.chatHooks() // what the channels send is kept in the history (chat_history.go)
	r := chi.NewRouter()
	r.Use(middleware.RequestID, s.realIP, observe, s.recoverer, s.securityHeaders, s.hsts, s.customDomains)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	r.Get("/readyz", s.ready)
	r.Get("/.well-known/assetlinks.json", s.assetLinks)
	r.Get("/.well-known/apple-app-site-association", s.appleSiteAssociation)
	if s.Status != nil && s.Status.Page != nil {
		// The public status page: no session, no tenant data, cacheable.
		r.Get("/status", s.Status.Page.HTML)
		r.Get("/status.json", s.Status.Page.JSON)
		r.Get("/status/feed.atom", s.Status.Page.Atom)
	}
	r.Mount("/git-hooks", s.GitHooks())
	r.Mount("/scim/v2", s.SCIM())
	r.Route("/embed", s.embedPages) // the embedded builder's bundle and frame page (embedframe.go)
	if s.Ingest != nil {
		r.Mount("/hooks", s.Ingest)
		if s.WhatsApp != nil {
			r.Mount("/channels/whatsapp", s.WhatsAppHooks())
		}
		if s.Telegram != nil {
			r.Post("/channels/telegram", s.tgReceive)
		}
		if s.Slack != nil {
			r.Post("/channels/slack/interactions", s.slackInteractions)
			r.Post("/channels/slack/events", s.slackEvents) // DMs to the bot (slack_chat.go)
		}
		r.Mount("/channels/ussd", s.USSDHooks())
	}
	r.Route("/v1", func(r chi.Router) {
		r.Use(middleware.SetHeader("Cache-Control", "no-store"))
		r.Post("/auth/login", s.login)
		r.Post("/auth/passkey/options", s.passkeyLoginOptions)
		r.Post("/auth/passkey", s.passkeyLogin)
		r.Post("/auth/password/forgot", s.forgotPassword)
		r.Post("/auth/password/reset", s.resetPassword)
		r.Post("/auth/chat/start", s.chatSigninStart) // signing in with the chat (chat_signin.go)
		r.Post("/auth/chat/verify", s.chatSigninVerify)
		r.Post("/auth/phone/start", s.phoneStart) // the phone way in (phone_signin.go)
		r.Post("/auth/phone/verify", s.phoneVerify)
		r.Post("/auth/phone/create", s.phoneCreate)
		r.Post("/signup/app/code", s.appSignupCode) // signing up in the app as on WhatsApp (app_signup.go)
		r.Post("/signup/app/verify", s.appSignupVerify)
		r.Post("/signup/app/turn", s.appSignupTurn)
		r.Post("/auth/chat/link/peek", s.chatSigninLinkPeek)
		r.Post("/auth/chat/link", s.chatSigninLink)
		r.Post("/auth/invitation/options", s.invitationLinkOptions) // invitation links (invitationlinks.go)
		r.Post("/auth/invitation/accept", s.acceptInvitationLink)
		r.Post("/auth/sso/discover", s.ssoDiscover)
		r.Get("/auth/sso/{id}/start", s.ssoStart)
		r.Get("/auth/sso/oidc/callback", s.oidcCallback)
		r.Get("/connections/oauth/callback", s.oauthConnectionCallback) // providers send the browser back here (oauthconnections.go)
		r.Get("/payrolla/callback", s.oauthConnectionCallback)          // Payrolla's registered callback, the same handler (P4b-1)
		// Connect links sent from chat: the token is the authority, for one
		// connection (connect_links.go).
		r.Get("/connect/{token}", s.getConnectLink)
		r.Post("/connect/{token}", s.connectWithKey)
		r.Post("/connect/{token}/oauth", s.connectWithOAuth)
		// The Add someone form as a Telegram Mini App: Telegram's signed
		// initData is the authority, for its linked person (payroll_add.go).
		r.Route("/telegram/payroll/{tenant}", s.tgMiniAppRoutes)
		// Add to Slack from the website: a business made in Slack
		// (slack_install.go).
		r.Get("/slack/install", s.slackInstallStart)
		r.Get("/slack/install/callback", s.slackInstallCallback)
		// An email added to an account, confirmed from its link signed in
		// or not (chat_doors.go).
		r.Post("/auth/email/confirm", s.confirmEmailChange)
		r.Post("/auth/sso/saml/acs", s.samlACSHandler)
		r.Get("/auth/sso/saml/{id}/metadata", s.samlMetadata)
		r.Get("/signup", s.signupOptions)
		r.Get("/app/config", s.appConfig)                      // the phone app's config (app_config.go)
		r.Get("/chat-links/{code}", s.getChatLinkCard)         // a business's card for its chat link (customer_links.go)
		r.Get("/saved-files/{token}", s.openSavedFileLink)     // a saved file a message carried, by its link (saved_file_links.go)
		r.Get("/pay-receipts/{token}/pdf", s.publicPayReceipt) // a payment's receipt sent to the person paid (payments_receipt.go)
		r.Get("/sale-receipts/{token}", s.openSaleReceipt)     // a sale's receipt, shared from the chat's Sale card (stock_sale_card.go)
		r.Get("/sale-receipts/{token}/pdf", s.openSaleReceiptPDF)
		s.peoplePublicRoutes(r)                                // a person's card at their link (people.go)
		s.groupPublicRoutes(r)                                 // a group's preview at its link (people_groups.go)
		r.Get("/transparency/lawful-requests", s.lawfulCounts) // the published count of lawful requests (lawful.go)
		if s.AllowSignup {
			r.Post("/signup", s.signup) // self-serve signup (onboarding.go)
		}
		r.Post("/billing/webhooks/{provider}", s.billingWebhook) // payment providers (billing.go)
		r.Route("/status/admin", s.statusAdminRoutes)            // operators' incidents (status.go)
		r.Route("/ops", s.opsRoutes)                             // the operator console: its own sessions (ops.go)
		// End users of embed apps: their own tokens, CORS (embed.go).
		r.Route("/embed/{app}", s.embedRoutes)
		r.Group(func(r chi.Router) {
			r.Use(s.authenticate)
			// An unchanged answer is a 304 to an app that kept it (etag.go).
			r.Use(etagJSON)
			r.With(s.partnerPlan).Route("/partner", s.partnerRoutes) // partner admin API (partner.go)
			r.Route("/billing", s.billingRoutes)                     // plans and subscriptions (billing.go)
			r.Route("/keys", s.keyRoutes)                            // encryption keys and BYOK (keys.go)
			r.Post("/auth/logout", s.logout)
			r.Get("/me", s.me)
			r.Post("/me/terms", s.answerTerms) // agreeing to the terms (onboarding.go)
			r.Post("/me/password", s.changePassword)
			r.Put("/me/chat-signin", s.setChatSignin)   // signing in with the chat, on or off (chat_signin.go)
			r.Put("/me/passkey-only", s.setPasskeyOnly) // only sign in with my passkey (passkey_rule.go)
			r.Post("/me/email/verify", s.verifyEmail)
			r.Post("/me/email/verify/resend", s.resendVerification)
			r.Post("/me/email", s.addEmail)     // Add your email (chat_doors.go)
			r.Post("/me/chat-link", s.linkChat) // a chat linked by an emailed link (chat_doors.go)
			r.Post("/me/chat-link/preview", s.previewChatLink)
			r.Post("/me/chat-link/refuse", s.refuseChatLink)
			r.Get("/onboarding", s.getOnboarding) // the getting-started checklist (onboarding.go)
			r.With(s.need(PermWorkflowEdit)).Post("/onboarding/dismiss", s.dismissOnboarding)
			r.Route("/agent", s.agentRoutes) // field agents' own work (agents.go)
			r.With(s.need(PermMemberManage)).Get("/agent-visits", s.listAgentVisits)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/agent-visits", s.inviteAgent)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/agent-visits/{id}/end", s.endAgentVisit)
			r.Get("/me/invitations", s.myInvitations)
			r.Post("/me/invitations/{tenant}/accept", s.acceptInvitation)
			r.Post("/me/invitations/{tenant}/decline", s.declineInvitation)
			r.Get("/me/businesses", s.listBusinesses) // the switcher (switch.go)
			r.Post("/me/switch", s.switchBusiness)
			r.Post("/me/phone/start", s.phoneChangeStart) // changing your phone (phone_signin.go)
			r.Post("/me/phone/verify", s.phoneChangeVerify)
			r.Post("/me/phone/passkey/options", s.phoneChangePasskeyOptions)
			r.Post("/me/number-check", s.numberCheck)                         // a number unused for 180 days (number_check.go)
			r.Post("/auth/second-proof/email/start", s.secondProofEmailStart) // second proofs (second_proof.go)
			r.Post("/auth/second-proof/email/verify", s.secondProofEmailVerify)
			r.Post("/auth/second-proof/password", s.secondProofPassword)
			r.Post("/auth/second-proof/passkey/options", s.secondProofPasskeyOptions)
			r.Post("/auth/second-proof/passkey", s.secondProofPasskey)
			r.Post("/me/start", s.startSomething)                // a business or workflows (start.go)
			s.customerDoorRoutes(r)                              // a person's chats with businesses (customer_door.go)
			s.customerToolRoutes(r)                              // a business's tools for its customers (tools_customers_door.go)
			s.discoverRoutes(r)                                  // the public finding businesses (discover.go)
			r.Get("/me/storefront-orders", s.myStorefrontOrders) // a person's own orders, by their phone (customer_links.go)
			r.Post("/me/storefront-orders/confirm", s.confirmStorefrontOrders)
			s.personOrderRoutes(r)              // Orders on You (person_orders.go)
			s.personAddressRoutes(r)            // saved addresses (person_addresses.go)
			s.personSavedRoutes(r)              // the person's own saved things (saved.go)
			s.personSavedKindRoutes(r)          // kinds the person makes (saved_kinds.go)
			s.personSavedFileRoutes(r)          // the person's saved files (saved_files.go)
			s.personAccountRoutes(r)            // deleting the account, photo, pushes, privacy (person_account.go)
			s.peopleRoutes(r)                   // finding people, contacts, the person's link, privacy towards people (people.go)
			s.peopleChatRoutes(r)               // chats between people (people_chats.go)
			s.groupRoutes(r)                    // groups of people (people_groups.go)
			s.linkPreviewRoutes(r)              // the composer's link previews (link_preview_chats.go)
			s.basketRoutes(r)                   // ordering together (people_baskets.go)
			s.peopleSafetyRoutes(r)             // the person's standing and appeals (people_safety.go)
			r.Get("/me/devices", s.listDevices) // Your phones (devices.go)
			r.Delete("/me/devices/{id}", s.removeDevice)
			r.Get("/me/passkeys", s.listPasskeys)
			r.Post("/me/passkeys/options", s.passkeyRegisterOptions)
			r.Post("/me/passkeys", s.passkeyRegister)
			r.Delete("/me/passkeys/{id}", s.removePasskey)
			r.Post("/me/step-up/options", s.stepUpOptions)
			r.Get("/me/whatsapp", s.getWhatsApp)
			r.Post("/me/whatsapp", s.startWhatsAppBinding)
			r.Post("/me/whatsapp/verify", s.verifyWhatsAppBinding)
			r.Delete("/me/whatsapp", s.unbindWhatsApp)
			r.Put("/me/whatsapp/pin", s.setWhatsAppPin)
			// The person's PIN, set or changed behind a code to the phone or a passkey (pin_me.go).
			r.Get("/me/pin", s.getMePin)
			r.Put("/me/pin", s.putMePin)
			r.Post("/me/pin/code", s.mePinCode)
			r.Delete("/me/pin", s.removeWhatsAppPin)
			// Paying by fingerprint: the person's phones with a key (fingerprint_me.go).
			r.Get("/me/fingerprint", s.getMeFingerprint)
			r.Post("/me/fingerprint", s.putMeFingerprint)
			r.Delete("/me/fingerprint/{id}", s.removeMeFingerprint)
			// Money on You: the person's own wallet, its money log, statement
			// and daily limit, in their money space (you_wallet.go).
			s.youMoneyRoutes(r)
			// Paying and bills on You, and You's own Taskiem chat
			// (you_pay.go, you_chat.go).
			s.youPayRoutes(r)
			s.youChatRoutes(r)
			r.Delete("/me/whatsapp/pin", s.removeWhatsAppPin)
			r.Get("/me/telegram", s.getTelegram)
			r.Post("/me/telegram", s.startTelegramLink)
			r.Delete("/me/telegram", s.unlinkTelegram)
			r.Get("/me/slack", s.getSlack)
			r.Post("/me/slack", s.startSlackLink)
			r.Delete("/me/slack", s.unlinkSlack)
			r.With(s.need(PermWorkflowEdit)).Get("/slack/channels", s.listSlackChannels)
			r.With(s.need(PermWorkflowEdit)).Get("/connections/choices", s.listChoices)
			r.With(s.need(PermSecretManage)).Get("/whatsapp/number", s.getWhatsAppNumber)
			r.With(s.need(PermSecretManage), s.tenantWide).Put("/whatsapp/number", s.putWhatsAppNumber)
			r.With(s.need(PermSecretManage), s.tenantWide).Delete("/whatsapp/number", s.deleteWhatsAppNumber)
			r.With(s.need(PermSecretManage)).Get("/whatsapp/number/templates", s.getWhatsAppTemplates) // the own number's templates (whatsapp_templates.go)
			r.With(s.need(PermSecretManage), s.tenantWide).Post("/whatsapp/number/templates/check", s.checkWhatsAppTemplates)
			r.With(s.need(PermSecretManage), s.tenantWide).Post("/whatsapp/number/templates/{name}/submit", s.submitWhatsAppTemplate)
			r.With(s.need(PermWorkflowRead)).Get("/reach", s.getReach)
			// The business's chat link (customer_links.go, docs/spec/taskiem-for-everyone.md §8.2).
			r.With(s.need(PermOrders)).Get("/customers/chat-link", s.getChatLink)
			r.With(s.need(PermOrders)).Get("/customers/chat-link/qr", s.chatLinkQR)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/customers/chat-link", s.newChatLink)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/customers/chat-settings", s.putChatSettings)
			// Discover's listing (discover.go, docs/spec/taskiem-for-everyone.md §10).
			r.With(s.need(PermStorefrontManage)).Get("/settings/discover", s.getDiscoverSettings)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/settings/discover", s.putDiscoverSettings)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Post("/reach/page", s.newReachPage)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Delete("/reach/contacts/{id}", s.removeReachContact)
			r.With(s.need(PermAlertManage)).Get("/whatsapp/outbox", s.listWhatsAppOutbox)
			r.With(s.need(PermAlertManage), s.tenantWide).Post("/whatsapp/outbox/{id}/retry", s.retryWhatsAppOutbox)
			r.With(s.need(PermApprovalDecide)).Get("/whatsapp/handoff/{token}", s.getHandoff)
			r.With(s.need(PermApprovalDecide)).Post("/whatsapp/handoff/{token}", s.completeHandoff)
			r.With(s.need(PermSecretManage)).Get("/ussd", s.getUSSD)
			r.With(s.need(PermSecretManage)).Get("/languages", s.getLanguages)
			r.With(s.need(PermSecretManage), s.tenantWide).Put("/languages", s.putLanguages)
			r.With(s.need(PermPIIReveal)).Get("/languages/transcripts", s.getTranscripts)
			r.With(s.need(PermSecretManage), s.tenantWide).Put("/ussd/channels/{provider}", s.putUSSDChannel)
			r.With(s.need(PermSecretManage), s.tenantWide).Delete("/ussd/channels/{provider}", s.deleteUSSDChannel)
			r.With(s.need(PermMemberManage), s.tenantWide).Delete("/members/{user}/passkeys", s.resetPasskeys)
			r.With(s.need(PermMemberManage)).Get("/scim", s.getSCIM)
			r.With(s.need(PermMemberManage), s.tenantWide, s.feature(billing.FeatureSCIM, false)).Put("/scim", s.putSCIM)
			r.With(s.need(PermMemberManage)).Get("/sso", s.listSSO)
			r.With(s.need(PermMemberManage), s.tenantWide, s.feature(billing.FeatureSSO, false)).Post("/sso", s.createSSO)
			r.With(s.need(PermMemberManage), s.tenantWide, s.feature(billing.FeatureSSO, false)).Put("/sso/{id}", s.updateSSO)
			r.With(s.need(PermMemberManage), s.tenantWide, s.feature(billing.FeatureSSO, false)).Post("/sso/{id}/domains", s.addSSODomain)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/sso/domains/{domain}/verify", s.verifySSODomain)
			r.Get("/connectors", s.listConnectors)
			r.Get("/capabilities", s.listCapabilities)
			r.With(s.need(PermWorkflowRead)).Get("/connector-drift", s.listDrift)
			r.With(s.need(PermConnectionManage), s.tenantWide).Post("/connector-drift/acknowledge", s.acknowledgeDrift)
			r.With(s.need(PermWorkflowRead)).Get("/tenant-connectors", s.listTenantConnectors)
			r.With(s.need(PermConnectorManage), s.tenantWide, s.tenantCode).Post("/tenant-connectors", s.uploadTenantConnector)
			r.With(s.need(PermConnectorManage), s.tenantWide).Post("/tenant-connectors/{id}/{version}/disable", s.disableTenantConnector)
			// An owner's word that a connector Taskiem did not ship moves no
			// money, with a passkey (connector_nomoney.go).
			r.With(s.need(PermWorkflowRead)).Get("/connectors/{id}/no-money", s.getNoMoney)
			r.With(s.need(PermConnectorManage), s.tenantWide).Put("/connectors/{id}/no-money", s.putNoMoney)
			// The public connector catalogue (docs/connector-submissions.md).
			r.With(s.need(PermWorkflowRead)).Get("/catalogue", s.listCatalogue)
			r.With(s.need(PermWorkflowRead)).Get("/catalogue/connectors/{id}/{version}", s.getCatalogueVersion)
			r.With(s.need(PermWorkflowRead)).Get("/catalogue/installs", s.listInstalls)
			r.With(s.need(PermConnectorManage), s.tenantWide).Post("/catalogue/installs", s.installConnector)
			r.With(s.need(PermConnectorManage)).Get("/catalogue/installs/{id}/{major}/upgrade", s.getUpgrade)
			r.With(s.need(PermConnectorManage), s.tenantWide).Post("/catalogue/installs/{id}/{major}/upgrade", s.upgradeInstall)
			r.With(s.need(PermConnectorManage), s.tenantWide).Delete("/catalogue/installs/{id}/{major}", s.uninstallConnector)
			r.With(s.need(PermConnectorManage)).Get("/catalogue/publisher", s.getPublisher)
			r.With(s.need(PermConnectorManage), s.tenantWide).Put("/catalogue/publisher", s.putPublisher)
			r.With(s.need(PermConnectorManage)).Get("/catalogue/submissions", s.listSubmissions)
			r.With(s.need(PermConnectorManage), s.tenantWide, s.tenantCode).Post("/catalogue/submissions", s.submitPackage)
			r.With(s.need(PermConnectorManage)).Get("/catalogue/submissions/{id}", s.getSubmission)
			r.With(s.need(PermConnectorManage), s.tenantWide).Post("/catalogue/submissions/{id}/withdraw", s.moveSubmission("withdrawn"))
			r.With(s.need(PermConnectorManage), s.tenantWide).Post("/catalogue/submissions/{id}/publish", s.moveSubmission("published"))
			r.With(s.need(PermConnectorManage), s.tenantWide).Post("/catalogue/submissions/{id}/revoke", s.moveSubmission("revoked"))

			r.With(s.need(PermWorkflowRead)).Get("/workflows", s.listWorkflows)
			r.With(s.need(PermWorkflowEdit), s.tenantCode).Post("/workflows", s.createWorkflow)
			r.With(s.need(PermWorkflowRead)).Get("/workflows/callable", s.listCallableWorkflows)
			r.With(s.need(PermWorkflowRead)).Get("/workflows/{wf}", s.getWorkflow)
			r.With(s.need(PermWorkflowRead), s.tenantCode).Get("/workflows/{wf}/versions/{v}", s.getVersion)
			r.With(s.need(PermWorkflowEdit), s.tenantCode).Post("/workflows/{wf}/versions", s.createVersion)
			r.With(s.need(PermWorkflowEdit)).Put("/workflows/{wf}/versions/{v}/layout", s.putLayout)
			r.With(s.need(PermWorkflowPublish), s.tenantWide, s.tenantCode).Post("/workflows/{wf}/versions/{v}/publish", s.publish)
			r.With(s.need(PermWorkflowRead)).Get("/workflows/{wf}/versions/{v}/readiness", s.versionReadiness)
			r.With(s.need(PermWorkflowRead)).Get("/workflows/{wf}/triggers", s.listTriggers)
			r.With(s.need(PermSecretManage)).Post("/workflows/{wf}/signing-secret", s.newSigningSecret)
			r.With(s.need(PermWorkflowEdit)).Post("/workflows/{wf}/webhook-listens", s.startWebhookListen)
			r.With(s.need(PermWorkflowEdit)).Get("/workflows/{wf}/webhook-listens/{listen}", s.webhookListen)
			r.With(s.need(PermWorkflowPublish), s.tenantCode).Post("/workflows/{wf}/promote", s.promote)
			r.With(s.need(PermWorkflowPublish)).Delete("/workflows/{wf}/promote/{env}", s.withdrawPromotion)
			r.With(s.need(PermWorkflowPublish)).Delete("/workflows/{wf}/deployments/{env}", s.undeploy)
			r.With(s.need(PermWorkflowRead)).Get("/environments", s.listEnvironments)
			r.With(s.need(PermAlertManage)).Get("/alerts", s.listAlerts)
			r.With(s.need(PermStorefrontManage)).Get("/storefront", s.getStorefront)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/storefront", s.putStorefront)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/publish", s.publishStorefront)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/close", s.closeStorefront)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/reopen", s.reopenStorefront)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/catalogue", s.getStorefrontCatalogue)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/catalogue/refresh", s.refreshStorefrontCatalogue)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/catalogue/make", s.makeStorefrontTable)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/catalogue/rows/{row}/photo", s.setStorefrontItemPhoto)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/storefront/catalogue/rows/{row}/photo", s.removeStorefrontItemPhoto)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/storefront/catalogue/rows/{row}/photo/main", s.mainStorefrontItemPhoto)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/media", s.uploadStorefrontMedia)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/trust", s.getStorefrontTrust) // trust and safety (trust.go)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/verification", s.requestBusinessVerification)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/appeal", s.appealStorefront)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/qr", s.storefrontQR)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/image", s.storefrontImage)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/actions", s.listStorefrontActions)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/storefront/actions/{kind}", s.putStorefrontAction)
			// Fronts (storefront_fronts.go, docs/spec/fronts.md F3).
			r.With(s.need(PermStorefrontManage)).Get("/storefront/fronts", s.listFronts)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/fronts", s.addFront)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Patch("/storefront/fronts/{id}", s.patchFront)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/storefront/fronts/{id}", s.deleteFront)
			// A front's items, edited in place (storefront_front_items.go).
			r.With(s.need(PermStorefrontManage)).Get("/storefront/fronts/{id}/items", s.listFrontItems)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/fronts/{id}/items", s.addFrontItem)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Patch("/storefront/fronts/{id}/items/{row}", s.patchFrontItem)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/storefront/fronts/{id}/items/{row}", s.deleteFrontItem)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/fronts/{id}/items/{row}/photo", s.setFrontItemPhoto)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/storefront/fronts/{id}/items/{row}/photo", s.removeFrontItemPhoto)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/storefront/fronts/{id}/items/{row}/photo/main", s.mainFrontItemPhoto)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/fronts/{id}/actions", s.addFrontAction)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/storefront/actions/{id}/form", s.putActionForm)
			// Forms that sell (forms_sell.go): what an order form sells, and the code for one on a website.
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/storefront/actions/{id}/sells", s.putActionSells)
			// Forms left half-filled (storefront_followups.go): an order form's follow-ups, and who left it.
			r.With(s.need(PermStorefrontManage), s.tenantWide).Patch("/storefront/actions/{id}", s.patchStorefrontAction)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/actions/{id}/left", s.getActionLeft)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/embed", s.getStorefrontEmbed)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/fronts/{id}/sellable", s.sellableItems)
			r.With(s.need(PermStorefrontManage), s.need(PermWorkflowEdit), s.tenantWide).Post("/storefront/actions/{kind}/setup", s.setupAction)
			// Paying by fingerprint (payments_fingerprint.go).
			s.fingerprintPayRoutes(r)
			s.invoiceRoutes(r)
			s.linkRoutes(r)         // business links (links.go)
			s.profileRoutes(r)      // a business's profile and gallery (business_profile.go)
			s.exploreRoutes(r)      // finding a business by browsing (explore.go)
			s.billRoutes(r)         // their bills (bills.go)
			s.paymentRoutes(r)      // paying people (payments.go)
			s.billBuyRoutes(r)      // buying airtime, data, electricity and TV (bills_buy.go)
			s.paymentBatchRoutes(r) // paying several (payment_batches.go)
			s.linkOrderRoutes(r)    // their orders (link_orders.go)
			s.tradeDealRoutes(r)    // their price deliberation (trade_deals.go)
			s.linkChatRoutes(r)     // their conversations (link_chat.go)
			s.linkBookingRoutes(r)  // booking their services from it (link_bookings.go)
			s.customerChatRoutes(r) // customers' conversations (customer_chat.go)
			s.customerAppRoutes(r)  // customers in the app: blocks, files, offers (customer_app.go)
			s.orderDraftRoutes(r)   // orders read from them (order_drafts.go)
			s.taskiemChatRoutes(r)  // the Taskiem conversation on the web (chat_history.go)
			s.voiceRoutes(r)        // voice commands (voice_commands.go)
			s.priceListRoutes(r)    // price lists and item links (price_lists.go)
			s.schoolRoutes(r)       // the Schools area (schools.go)
			r.With(s.need(PermOrders)).Get("/storefront/orders", s.listStorefrontOrders)
			r.With(s.need(PermOrders)).Get("/storefront/orders/{reference}", s.getStorefrontOrder)
			r.With(s.need(PermOrders), s.need(PermSavedManage), s.need(PermPIIReveal), s.tenantWide).Post("/storefront/orders/{reference}/save-customer", s.saveOrderCustomer)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/orders/{reference}/refund", s.refundStorefrontOrder)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/orders/{reference}/refunded", s.markStorefrontRefunded)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/orders/{reference}/quote", s.quoteStorefrontOrder)
			// The business's own riders (riders.go, dispatch D1).
			r.With(s.need(PermOrders)).Get("/riders", s.listRiders)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/riders", s.addRider)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Patch("/riders/{id}", s.updateRider)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/riders/{id}/retire", s.retireRider)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/riders/{id}/invite", s.inviteRider)
			r.With(s.need(PermStorefrontManage)).Get("/riders/owed", s.ridersOwed)
			r.With(s.need(PermStorefrontManage)).Get("/riders/pay", s.getRidersPay)
			r.With(s.need(PermStorefrontManage), s.need(PermWorkflowPublish), s.tenantWide).Put("/riders/pay/setup", s.setupRidersPay)
			r.With(s.need(PermStorefrontManage), s.need(PermRunStart), s.tenantWide).Post("/riders/pay", s.payRiders)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/riders/{id}/bank", s.putRiderBank)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/riders/payouts/{id}/not-paid", s.payoutNotPaid)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/riders/{id}/remit", s.riderRemit)
			// Stock by chat's web and API door (stock.go, docs/spec/stock.md).
			r.With(s.need(PermTableRead)).Get("/stock", s.getStock)
			r.With(s.need(PermTableRead)).Get("/stock/stock-items", s.getStockItems)
			r.With(s.need(PermTableRead)).Get("/stock/movements", s.listStockMovements)
			r.With(s.need(PermWorkflowRead)).Get("/stock/old-columns", s.getStockOldColumns)
			r.With(s.need(PermStorefrontManage), s.need(PermTableEdit), s.tenantWide).Post("/stock/setup", s.setupStock)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/items", s.addStockItem)
			r.With(s.need(PermTableEdit), s.tenantWide).Patch("/stock/items/{id}", s.patchStockItem)
			r.With(s.need(PermTableEdit), s.tenantWide).Put("/stock/products/{id}/counted-by", s.putCountedBy)
			r.With(s.need(PermTableEdit), s.tenantWide).Delete("/stock/products/{id}/counted-by", s.deleteCountedBy)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/movements", s.moveStock)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/movements/grid", s.moveStockGrid)
			r.With(s.need(PermTableEdit), s.tenantWide).Put("/stock/items/{id}/variants", s.setStockVariants)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/group", s.groupStockItems)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/items/{id}/variants/photo", s.setPhotoOfChoice)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/stock/items/{id}/variants/photo", s.clearPhotoOfChoice)
			r.With(s.need(PermTableRead)).Get("/stock/sales", s.getSales)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/sales", s.recordSale)
			r.With(s.need(PermTableRead)).Get("/stock/sales/{id}", s.getSale)
			// Counts and shrinkage (stock_counts.go, K4).
			r.With(s.need(PermTableRead)).Get("/stock/counts", s.listCounts)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/counts", s.recordCount)
			r.With(s.need(PermTableRead)).Get("/stock/shrinkage", s.getShrinkage)
			// Suppliers and purchase orders (stock_purchases.go, K3).
			r.With(s.need(PermStorefrontManage)).Get("/stock/suppliers", s.listSuppliers)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/suppliers", s.addSupplier)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Patch("/stock/suppliers/{id}", s.patchSupplier)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/suppliers/{id}/retire", s.retireSupplier)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/suppliers/{id}/invite", s.inviteSupplier)
			r.With(s.need(PermStorefrontManage)).Get("/stock/settings", s.getStockSettings)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/stock/settings", s.putStockSettings)
			r.With(s.need(PermTableRead)).Get("/stock/purchases", s.listPurchases)
			r.With(s.need(PermTableRead)).Get("/stock/purchases/{id}", s.getPurchase)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/purchases", s.draftPurchase)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/purchases/low", s.draftLowPurchases)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/purchases/{id}/send", s.sendPurchase)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/purchases/{id}/confirm", s.confirmPurchase)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/purchases/{id}/cancel", s.cancelPurchase)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/stock/purchases/{id}/receive", s.receivePurchase)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/stock/purchases/{id}/pay", s.payPurchase)
			// What a business buys, U1 (stock_purchases_u1.go): a line's
			// treatment, the memory of a supplier's items, Things we have.
			r.With(s.need(PermTableEdit), s.tenantWide).Patch("/stock/purchases/{id}/lines/{position}", s.setPurchaseLine)
			r.With(s.need(PermTableRead)).Get("/stock/suppliers/{id}/items", s.listSupplierItems)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/stock/suppliers/{id}/items", s.putSupplierItem)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/stock/suppliers/{id}/items", s.deleteSupplierItem)
			r.With(s.need(PermTableRead)).Get("/things", s.listThings)
			r.With(s.need(PermTableRead)).Get("/things/{id}", s.getThing)
			r.With(s.need(PermTableEdit), s.tenantWide).Post("/things", s.addThing)
			r.With(s.need(PermTableEdit), s.tenantWide).Patch("/things/{id}", s.patchThing)
			// Deliveries with riders (dispatch.go, D2 to D4).
			r.With(s.need(PermOrders)).Get("/deliveries", s.listDeliveries)
			r.With(s.need(PermOrders)).Get("/storefront/orders/{reference}/deliveries", s.orderDeliveries)
			r.With(s.need(PermOrders), s.tenantWide).Post("/storefront/orders/{reference}/offer", s.offerOrder)
			r.With(s.need(PermOrders), s.tenantWide).Post("/storefront/orders/{reference}/release", s.releaseOrder)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/orders/{reference}/confirm", s.confirmOrder) // the rider's fee (dispatch_confirm.go)
			r.With(s.need(PermStorefrontManage)).Get("/dispatch/settings", s.getDispatchSettings)
			r.With(s.need(PermStorefrontManage)).Get("/dispatch/workflow", s.getDeliveriesOn)
			r.With(s.need(PermStorefrontManage), s.need(PermWorkflowEdit), s.need(PermWorkflowPublish), s.tenantWide).Post("/dispatch/workflow", s.turnOnDeliveries)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/dispatch/settings", s.putDispatchSettings)
			r.With(s.need(PermWorkflowRead)).Get("/forms", s.listForms)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Patch("/forms/{id}", s.patchForm)
			r.With(s.need(PermFormLinks), s.tenantWide).Post("/forms/{id}/links", s.mintFormLinks)
			r.With(s.need(PermWorkflowPublish), s.need(PermStorefrontManage), s.tenantWide).Post("/forms/{id}/sell", s.sellFormHandler) // forms_sell.go
			r.With(s.need(PermStorefrontManage)).Get("/forms/{id}/left", s.getFormLeft)                                                 // storefront_followups.go
			r.Get("/forms/{id}/view", s.memberForm)
			r.With(s.tenantWide).Post("/forms/{id}/submissions", s.submitMemberForm)
			r.With(s.need(PermRunRead)).Get("/form-submissions", s.listFormSubmissions)
			r.With(s.need(PermRunRead)).Get("/form-submissions/{id}", s.getFormSubmission)
			r.With(s.need(PermPIIReveal)).Get("/form-files/{id}", s.formFileURL)
			r.With(s.need(PermWorkflowRead)).Get("/workflows/{wf}/email", s.getWorkflowEmail)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Post("/workflows/{wf}/email/{env}/address", s.newEmailAddress)
			r.With(s.need(PermWorkflowEdit), s.tenantWide).Post("/workflows/{wf}/email/{env}/test", s.sendTestEmail)
			r.With(s.need(PermPIIReveal)).Get("/email-files/{id}", s.emailFileURL)
			r.Get("/form-requests", s.listFormRequests)
			r.Get("/form-requests/{id}", s.getFormRequest)
			r.With(s.tenantWide).Post("/form-requests/{id}/answers", s.answerFormRequest)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/storefront/bookings", s.putStorefrontBookings)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/services", s.getStorefrontServices)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/bookings", s.listStorefrontBookings)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/bookings/{reference}/cancel", s.cancelStorefrontBooking)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/bookings/{reference}/move", s.moveStorefrontBooking)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/bookings/{reference}/times", s.storefrontBookingTimes)
			r.With(s.need(PermStorefrontManage)).Get("/storefront/domains", s.listStorefrontDomains)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/domains", s.addStorefrontDomain)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/domains/{id}/verify", s.verifyStorefrontDomain)
			r.With(s.need(PermStorefrontManage)).Post("/storefront/domains/{id}/check", s.checkStorefrontDomain)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/storefront/domains/{id}/primary", s.primaryStorefrontDomain)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/storefront/domains/{id}", s.removeStorefrontDomain)
			r.With(s.need(PermStorefrontManage)).Get("/embed-sites", s.listEmbedSites)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/embed-sites", s.addEmbedSite)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/embed-sites/{id}/verify", s.verifyEmbedSite)
			r.With(s.need(PermStorefrontManage)).Post("/embed-sites/{id}/send-to-designer", s.sendToDesigner) // web_designer.go
			r.With(s.need(PermStorefrontManage), s.tenantWide).Delete("/embed-sites/{id}", s.removeEmbedSite)
			r.With(s.need(PermAlertManage)).Get("/alerts/channels", s.listAlertChannels)
			r.With(s.need(PermAlertManage), s.tenantWide).Post("/alerts/channels", s.createAlertChannel)
			r.With(s.need(PermAlertManage), s.tenantWide).Delete("/alerts/channels/{id}", s.deleteAlertChannel)
			r.With(s.need(PermAlertManage), s.tenantWide).Post("/alerts/channels/{id}/test", s.testAlertChannel)
			r.With(s.need(PermAlertManage)).Get("/alerts/rules", s.listAlertRules)
			r.With(s.need(PermAlertManage), s.tenantWide).Post("/alerts/rules", s.createAlertRule)
			r.With(s.need(PermAlertManage), s.tenantWide).Put("/alerts/rules/{id}", s.updateAlertRule)
			r.With(s.need(PermAlertManage), s.tenantWide).Delete("/alerts/rules/{id}", s.deleteAlertRule)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Post("/environments", s.createEnvironment)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Put("/environments/{env}", s.putEnvironment)
			r.With(s.need(PermWorkflowEdit), s.tenantCode).Post("/validate", s.validate)
			r.With(s.need(PermWorkflowEdit), s.tenantCode).Post("/workflows/{wf}/try", s.tryDraft)
			r.With(s.need(PermWorkflowRead)).Post("/readiness", s.draftReadiness)
			r.With(s.need(PermWorkflowRead)).Get("/approver-roles", s.listApproverRoles)
			r.With(s.feature(billing.FeatureAI, true)).Route("/ai", s.aiRoutes)
			r.Get("/templates", s.listTemplates) // the SME template library (templates.go)
			r.With(s.tenantCode).Get("/templates/{id}", s.getTemplate)
			r.With(s.need(PermWorkflowEdit), s.tenantCode).Post("/templates/{id}/instantiate", s.instantiateTemplate)
			r.With(s.need(PermWorkflowRead), s.tenantCode).Post("/code/generate", s.generateCode)
			r.With(s.need(PermWorkflowEdit), s.tenantCode).Post("/code/compile", s.compileCode)

			r.With(s.need(PermRunStart)).Post("/workflows/{wf}/runs", s.startRun)
			// Your tools (decision 0073, made tools M1).
			r.With(s.need(PermRunStart)).Get("/tools", s.listTools)
			// A code scanned from the phone's home screen (device fields D2).
			r.With(s.need(PermRunStart)).Get("/scan/offers", s.scanOffers)
			r.With(s.need(PermRunStart)).Post("/tools/{command}/read", s.readToolRoute)
			r.With(s.need(PermRunStart)).Post("/tools/{command}/start", s.startToolRoute)
			r.With(s.need(PermRunStart)).Post("/tools/{command}/files", s.holdToolFileRoute)
			r.With(s.need(PermRunStart)).Post("/tools/{command}/confirm", s.confirmToolRoute)
			r.With(s.need(PermRunStart)).Put("/tools/{command}/settings", s.setToolSettings)
			r.With(s.need(PermRunStart)).Post("/tools/buttons/{button}", s.pressButtonRoute)
			r.Get("/runs/{run}/answer", s.runAnswer)
			r.With(s.need(PermRunRead)).Get("/runs", s.listRuns)
			r.With(s.need(PermRunRead)).Get("/dashboard", s.dashboard)
			r.With(s.need(PermRunRead)).Get("/runs/{run}", s.getRun)
			r.With(s.need(PermRunRead)).Get("/runs/{run}/stream", s.streamRun)
			r.With(s.need(PermRunCancel)).Post("/runs/{run}/cancel", s.cancelRun)
			r.With(s.need(PermRunResolve)).Post("/runs/{run}/steps/{step}/resolve", s.resolveStep)
			r.Group(s.repairRoutes) // self-repair proposals (repair.go)

			r.Get("/approvals", s.listApprovals)
			r.Post("/approvals/{run}/{step}", s.decide)  // approval.decide, or the business role it names
			r.Get("/notifications", s.listNotifications) // the caller's own (notifications.go)
			r.Get("/notifications/count", s.notificationCount)
			r.Post("/notifications/read", s.readNotifications)
			r.Get("/me/notification-settings", s.getNotificationSettings)
			r.Put("/me/notification-settings", s.putNotificationSettings)
			s.pushRoutes(r) // the browsers a person allowed to be pushed to (push.go)

			r.With(s.need(PermConnectionManage)).Get("/connections", s.listConnections)
			r.With(s.need(PermConnectionManage)).Post("/connections", s.createConnection)
			r.With(s.need(PermConnectionManage)).Post("/connections/check", s.checkConnection)
			r.With(s.need(PermConnectionManage)).Post("/connections/{id}/check", s.checkSavedConnection)
			r.With(s.need(PermWorkflowRead)).Get("/connection-names", s.listConnectionNames)
			r.With(s.need(PermWorkflowEdit)).Post("/sheets/resolve", s.resolveSpreadsheet)
			r.With(s.need(PermMemberManage)).Get("/settings/security", s.getSecurity) // who must sign in with a passkey (passkey_rule.go)
			r.With(s.need(PermMemberManage), s.tenantWide).Put("/settings/security", s.putSecurity)
			r.Get("/settings/advanced", s.getAdvanced) // the Advanced switch (advanced.go)
			r.With(s.need(PermMemberManage), s.tenantWide).Put("/settings/advanced", s.putAdvanced)
			r.Get("/settings/chat-tools", s.getChatTools) // chat tools (chat_tools.go)
			r.With(s.need(PermMemberManage), s.tenantWide).Put("/settings/chat-tools", s.putChatTools)
			// Reading photos with AI, where an owner turned it on (photo_ai.go).
			r.Get("/settings/ai-photo-reading", s.getAIPhotoReading)
			r.With(s.tenantWide).Put("/settings/ai-photo-reading", s.putAIPhotoReading)
			r.Post("/photo-text", s.readPhotoAI)
			r.Post("/chat-diary", s.postChatDiary)
			r.Get("/chat-alerts", s.getChatAlerts)
			r.Post("/chat-alerts/later", s.postChatAlertLater)
			r.Get("/chat-alerts/match-options", s.getMatchOptions)
			r.Get("/chat-briefing", s.getChatBriefing)
			r.With(s.need(PermTableRead)).Get("/chat-handover", s.getChatHandover)
			r.With(s.need(PermTableRead)).Post("/chat-handover", s.postChatHandover)
			r.Post("/chat-tools/request", s.postChatToolRequest)
			r.Get("/settings/areas", s.getAreas) // which parts of Taskiem the business uses (areas.go)
			r.With(s.tenantWide).Put("/settings/areas", s.putAreas)
			r.Get("/settings/schools", s.getSchoolSettings) // the Schools area's switch (schools.go)
			r.With(s.tenantWide).Put("/settings/schools", s.putSchoolSettings)
			r.With(s.tenantWide).Post("/settings/schools/wallet", s.createSchoolWallet) // the school's wallet (schools_wallet.go)
			r.Group(s.receiveMoneyRoutes)                                               // receive money with Taskiem (receive_money.go)
			r.Group(s.savedKindRoutes)                                                  // kinds a business makes (saved_kinds.go)
			r.Group(s.savedFileRoutes)                                                  // a business's saved files (saved_files.go)
			r.Group(s.savedRoutes)                                                      // saved things, the bank list and the name check (saved.go)
			r.Get("/settings/brand", s.getBrand)                                        // how public pages look (brand.go)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Put("/settings/brand", s.putBrand)
			r.With(s.need(PermStorefrontManage), s.tenantWide).Post("/settings/brand/preview", s.previewBrand)
			r.With(s.need(PermWorkflowRead)).Get("/paystack/banks", s.listBanks) // pickers (lookups.go)
			r.With(s.need(PermRunStart)).Post("/paystack/resolve", s.resolveAccount)
			r.With(s.need(PermRunStart)).Post("/paystack/recipients", s.createRecipient)
			r.With(s.need(PermWorkflowEdit)).Get("/whatsapp/templates", s.listWhatsAppTemplates)
			r.With(s.need(PermConnectionManage)).Post("/connections/oauth/start", s.startOAuthConnection) // connect by OAuth (oauthconnections.go)
			r.With(s.need(PermConnectionManage)).Put("/connections/{id}/credentials", s.mergeConnectionCredentials)
			r.With(s.need(PermConnectionManage)).Delete("/connections/{id}", s.deleteConnection)
			r.Group(s.tablesRoutes) // data tables (datatables.go)
			r.Group(s.pageRoutes)   // the business's own pages (pages.go)
			r.With(s.need(PermSecretManage)).Get("/secrets", s.listSecrets)
			r.With(s.need(PermAuditRead)).Get("/secrets/reads", s.listSecretReads)
			r.With(s.need(PermSecretManage)).Put("/secrets/{env}/{name}", s.putSecret)
			r.With(s.need(PermSecretManage)).Delete("/secrets/{env}/{name}", s.deleteSecret)
			r.With(s.need(PermWorkflowRead)).Get("/variables", s.listVariables)
			r.With(s.need(PermSecretManage)).Put("/variables/{env}/{name}", s.putVariable)
			r.With(s.need(PermSecretManage)).Get("/egress", s.listEgress)
			r.With(s.need(PermSecretManage)).Post("/egress", s.allowEgress)

			r.With(s.need(PermMemberManage)).Get("/members", s.listMembers)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/members", s.addMember)
			r.With(s.need(PermMemberManage)).Get("/invitations", s.listInvitations)
			r.With(s.need(PermMemberManage), s.tenantWide).Delete("/invitations/{user}", s.cancelInvitation)
			r.With(s.need(PermMemberManage), s.tenantWide).Delete("/members/{user}/roles/{role}", s.revokeRole)
			// Staff by phone (staff.go).
			r.With(s.need(PermMemberManage)).Get("/staff", s.listStaff)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/staff/invites", s.inviteStaff)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/staff/invites/{id}/send", s.resendStaffInvite)
			r.With(s.need(PermMemberManage), s.tenantWide).Delete("/staff/invites/{id}", s.cancelStaffInvite)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/staff/{user}/remove", s.removeStaff)
			r.With(s.need(PermMemberManage)).Get("/staff/clock", s.staffClockDay)
			// Tasks for staff (staff_tasks.go): anyone sees and does their
			// own; those who run the business give them and see everyone's.
			r.Get("/staff/tasks", s.listTasks)
			r.With(s.need(PermTaskGive), s.tenantWide).Post("/staff/tasks", s.giveTask)
			r.With(s.tenantWide).Post("/staff/tasks/{id}/take", s.takeTask)
			r.With(s.tenantWide).Post("/staff/tasks/{id}/done", s.doneTask)
			r.With(s.tenantWide).Post("/staff/tasks/{id}/cant", s.cantTask)
			r.With(s.need(PermTaskGive), s.tenantWide).Post("/staff/tasks/{id}/remind", s.remindTask)
			r.With(s.need(PermTaskGive), s.tenantWide).Post("/staff/tasks/{id}/give", s.passTask)
			r.With(s.need(PermTaskGive), s.tenantWide).Delete("/staff/tasks/{id}", s.cancelTask)
			r.With(s.need(PermTaskGive), s.tenantWide).Delete("/staff/task-repeats/{id}", s.stopRepeat)
			// One person's figures (staff_figures.go): anyone's for those
			// who run the business, one's own for anyone.
			r.Get("/staff/{user}/figures", s.getStaffFigures)
			r.With(s.need(PermMemberManage)).Get("/staff/{user}", s.getStaff)
			r.With(s.need(PermMemberManage), s.tenantWide).Put("/staff/{user}/profile", s.putStaffProfile)
			r.With(s.need(PermMemberManage), s.tenantWide).Put("/staff/{user}/pay-account", s.putStaffAccount)
			// Payroll is Payrolla's (payroll.go): its runs in Taskiem's screens,
			// and staff linked to its employees.
			r.With(s.need(PermPayrollSee)).Get("/payroll", s.getPayroll)
			r.With(s.need(PermPayrollSee)).Get("/payroll/runs/{run}", s.getPayrollRun)
			// This month's run (payroll_runs.go; P4b-3): prepared and changed
			// with payroll.prepare, decided with payroll.approve and
			// Payrolla's code.
			r.With(s.need(PermPayrollPrepare), s.tenantWide).Post("/payroll/runs", s.preparePayrollRun)
			r.With(s.need(PermPayrollPrepare), s.tenantWide).Post("/payroll/runs/{run}/adjustments", s.adjustPayrollRun)
			r.With(s.need(PermPayrollPrepare), s.tenantWide).Delete("/payroll/runs/{run}/adjustments/{id}", s.unadjustPayrollRun)
			r.With(s.need(PermPayrollPrepare), s.tenantWide).Post("/payroll/runs/{run}/exclusions", s.excludePayrollRun)
			r.With(s.need(PermPayrollPrepare), s.tenantWide).Delete("/payroll/runs/{run}/exclusions/{id}", s.putBackPayrollRun)
			r.With(s.need(PermPayrollPrepare), s.tenantWide).Post("/payroll/runs/{run}/compute", s.computePayrollRun)
			r.With(s.need(PermPayrollPrepare), s.tenantWide).Post("/payroll/runs/{run}/cancel", s.cancelPayrollRun)
			r.With(s.need(PermPayrollApprove), s.tenantWide).Post("/payroll/runs/{run}/confirmations", s.startPayrollRunCode)
			r.With(s.need(PermPayrollApprove), s.tenantWide).Post("/payroll/runs/{run}/approve", s.decidePayrollRun("approve"))
			r.With(s.need(PermPayrollApprove), s.tenantWide).Post("/payroll/runs/{run}/lock", s.decidePayrollRun("lock"))
			r.With(s.need(PermPayrollApprove), s.tenantWide).Post("/payroll/runs/{run}/reject", s.rejectPayrollRun)
			r.With(s.need(PermPayrollRead)).Get("/payroll/staff", s.getPayrollStaff)
			r.With(s.need(PermPayrollRead), s.tenantWide).Put("/staff/{user}/payrolla", s.putStaffPayrolla)
			// Connecting Payrolla in one step, reconnecting, and linking
			// approvers (payroll_connect.go; P4b-1).
			r.With(s.need(PermPayrollPeople)).Get("/payroll/connection", s.getPayrollConnection)
			r.With(s.tenantWide).Post("/payroll/connect", s.connectPayroll) // owners only, checked inside
			r.With(s.need(PermPayrollPeople)).Get("/payroll/approvers", s.getPayrollApprovers)
			r.With(s.need(PermPayrollApprove), s.tenantWide).Post("/payroll/approvers/{user}/link", s.startPayrollLink)
			r.With(s.need(PermPayrollApprove), s.tenantWide).Post("/payroll/approvers/{user}/link/confirm", s.confirmPayrollLink)
			r.With(s.need(PermPayrollPeople), s.tenantWide).Delete("/payroll/approvers/{user}/link", s.unlinkPayroll)
			// Staff and pay from Taskiem (payroll_team.go; P4b-2).
			r.Group(s.payrollTeamRoutes)
			// Settings and the tax and pension schedules (payroll_reports.go; P4b-5).
			r.Group(s.payrollReportsRoutes)
			// After locking: paying, and payslips (payroll_payment.go; P4b-4).
			r.Group(s.payrollPaymentRoutes)
			r.Get("/permissions", s.listPermissions)
			r.Get("/limits", s.getLimits) // read-only: operators set limits from the CLI
			r.With(s.need(PermMemberManage)).Get("/roles", s.listRoles)
			r.With(s.need(PermRoleManage), s.tenantWide, s.feature(billing.FeatureCustomRoles, false)).Put("/roles/{name}", s.putRole)
			r.With(s.need(PermRoleManage), s.tenantWide).Delete("/roles/{name}", s.deleteRole)
			r.With(s.need(PermMemberManage)).Get("/api-keys", s.listKeys)
			r.With(s.need(PermMemberManage), s.tenantWide).Post("/api-keys", s.createKey)
			r.With(s.need(PermMemberManage), s.tenantWide).Delete("/api-keys/{id}", s.revokeKey)

			r.With(s.need(PermAuditRead), s.tenantWide).Get("/audit", s.listAudit)
			r.With(s.need(PermAuditRead), s.tenantWide).Get("/audit/verify", s.verifyAudit)
			r.With(s.need(PermAuditRead), s.tenantWide).Get("/audit/export", s.exportAudit)
			r.With(s.need(PermAuditRead), s.tenantWide).Get("/audit/anchors", s.listAnchors)
			r.With(s.need(PermAuditRead), s.tenantWide).Get("/reports/{kind}", s.getReport)
			r.With(s.need(PermPIIErase), s.tenantWide).Post("/pii/erase", s.erase)

			r.Get("/governance", s.getGovernance)
			r.Put("/governance", s.putGovernance)
			r.With(s.need(PermWorkflowRead)).Get("/policies", s.listPolicies)
			r.With(s.need(PermWorkflowRead)).Get("/policies/{name}", s.getPolicy)
			r.With(s.need(PermPolicyManage), s.tenantWide).Put("/policies/{name}", s.putPolicy)
			r.With(s.need(PermPolicyManage), s.tenantWide).Post("/policies/{name}/versions/{v}/approve", s.decidePolicy(true))
			r.With(s.need(PermPolicyManage), s.tenantWide).Post("/policies/{name}/versions/{v}/reject", s.decidePolicy(false))
			r.Get("/delegations", s.listDelegations)
			r.With(s.need(PermApprovalDecide)).Post("/delegations", s.createDelegation)
			r.Delete("/delegations/{id}", s.revokeDelegation)
			r.Post("/me/totp", s.beginTOTP)
			r.Post("/me/totp/confirm", s.confirmTOTP)
			r.Delete("/me/totp", s.removeTOTP)
			r.With(s.need(PermWorkflowPublish)).Get("/publish-requests", s.listPublishRequests)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Post("/workflows/{wf}/versions/{v}/publish/approve", s.decidePublish(true))
			r.With(s.need(PermWorkflowPublish)).Post("/workflows/{wf}/versions/{v}/publish/reject", s.decidePublish(false))

			r.With(s.need(PermGitManage)).Get("/git", s.listGit)
			r.With(s.need(PermGitManage), s.tenantWide, s.feature(billing.FeatureGit, false)).Put("/git/{env}", s.putGit)
			r.With(s.need(PermGitManage), s.tenantWide).Delete("/git/{env}", s.deleteGit)
			r.With(s.need(PermGitManage), s.tenantWide).Post("/git/{env}/approve", s.decideGit(true))
			r.With(s.need(PermGitManage), s.tenantWide).Post("/git/{env}/reject", s.decideGit(false))
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Post("/git/{env}/sync", s.syncNow)
			r.With(s.need(PermWorkflowRead)).Get("/git/{env}/syncs", s.listSyncs)
			r.With(s.need(PermWorkflowPublish), s.tenantWide).Post("/workflows/{wf}/versions/{v}/git-request", s.retryProposal)
		})
	})
	if s.Static != nil {
		r.Handle("/*", s.Static)
	} else {
		// A chat link's page, where no web app is served here to show it
		// (customer_links.go).
		r.Get("/m/{code}", s.chatLinkHTML)
		// A person's link's page (people.go).
		r.Get("/p/{code}", s.personLinkHTML)
	}
	return r
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if s.Draining != nil && s.Draining() {
		writeErr(w, http.StatusServiceUnavailable, "draining")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.Store.Pool.Ping(ctx); err != nil {
		writeErr(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) realIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.TrustProxy {
			if ip := formguard.ForwardedFor(r.Header); ip != "" {
				r.RemoteAddr = net.JoinHostPort(ip, "0")
			}
		}
		next.ServeHTTP(w, r)
	})
}

// methodLabel is a request's method as metrics and spans name it: one of
// the standard methods, or "other". The method is whatever the caller
// sent, and each new label value is a series kept for the life of the
// process.
func methodLabel(m string) string {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodOptions, http.MethodConnect, http.MethodTrace:
		return m
	}
	return "other"
}

// observe records a span and metrics per request, labelled by route
// pattern (never by raw path, which carries ids) and by method, a
// made-up one as "other".
func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		method := methodLabel(r.Method)
		ctx, span := telemetry.Tracer().Start(r.Context(), "http "+method)
		defer span.End()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r.WithContext(ctx))
		route := "unmatched"
		if rc := chi.RouteContext(r.Context()); rc != nil && rc.RoutePattern() != "" {
			route = rc.RoutePattern()
		}
		span.SetName(method + " " + route)
		span.SetAttributes(attribute.Int("http.status_code", ww.Status()))
		telemetry.HTTPRequests.WithLabelValues(route, method, strconv.Itoa(ww.Status())).Inc()
		telemetry.HTTPSeconds.WithLabelValues(route).Observe(time.Since(start).Seconds())
	})
}

// formOrigin is the form host's origin, where previews of a look are
// (N13): https, or http when the app itself is (a developer's machine).
func (s *Server) formOrigin() string {
	if s.Forms == nil || s.Forms.FormHost == "" {
		return ""
	}
	if strings.HasPrefix(s.PublicURL, "http://") {
		return "http://" + s.Forms.FormHost
	}
	return "https://" + s.Forms.FormHost
}

// securityHeaders sets httpsec's headers; the app may frame the public
// host's previews of a look (the brand screen, N13).
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpsec.Set(w.Header())
		if o := s.formOrigin(); o != "" {
			w.Header().Set("Content-Security-Policy", httpsec.AppCSP([]string{o}))
		}
		next.ServeHTTP(w, r)
	})
}

// hsts sends Strict-Transport-Security (S35) on the platform's own host:
// the public URL's host, or any host when no public URL is set. A
// partner's custom domain gets none; it is the partner's to commit.
func (s *Server) hsts(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.HSTS != "" {
			host := ""
			if u, err := url.Parse(s.PublicURL); err == nil {
				host = u.Hostname()
			}
			h, _, err := net.SplitHostPort(r.Host)
			if err != nil {
				h = r.Host
			}
			if host == "" || strings.EqualFold(h, host) {
				w.Header().Set("Strict-Transport-Security", s.HSTS)
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				ref := errorRef()
				s.Logger.Error("panic in handler", "route", loggedRoute(r), "panic", v, "reference", ref)
				writeInternal(w, ref)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// --- JSON helpers ---

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: msg})
}

// fail maps engine errors to responses without leaking internals.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	if fe := (*billing.FeatureError)(nil); errors.As(err, &fe) {
		s.billingFail(w, r, err) // 402 plan_feature_required
		return
	}
	if le, ok := runtime.IsLimit(err); ok && le.Code == "billing_degraded" {
		// Unpaid or cancelled: payment, not waiting, lifts it.
		writeJSON(w, http.StatusPaymentRequired, map[string]string{"error": le.Message, "code": le.Code, "limit": le.Limit})
		return
	}
	if le, ok := runtime.IsLimit(err); ok {
		// A plan limit: 429 with a code clients can act on, and Retry-After
		// when waiting helps (a quota resets, a backlog drains).
		if le.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(le.RetryAfter.Round(time.Second).Seconds())))
		}
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": le.Message, "code": le.Code, "limit": le.Limit})
		return
	}
	switch {
	case errors.Is(err, runtime.ErrNotFound), errors.Is(err, secrets.ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		writeErr(w, http.StatusNotFound, "not found")
	case errors.Is(err, runtime.ErrTenantSuspended):
		writeErr(w, http.StatusLocked, err.Error())
	case errors.Is(err, errUpstream):
		// A provider that did not answer, or answered what cannot be read.
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": strings.TrimPrefix(err.Error(), "upstream: "), "code": "provider"})
	case errors.Is(err, secrets.ErrPlatformConnection), errors.Is(err, secrets.ErrPlatformClient):
		// Taskiem's own client (decision 0052): its details are Taskiem's,
		// or this Taskiem does not hold it.
		msg := err.Error()
		if i := strings.LastIndex(msg, ": "); i > 0 {
			msg = msg[:i]
		}
		writeErr(w, http.StatusConflict, msg)
	case errors.Is(err, secrets.ErrNoPinKey):
		// No key to keep or check a PIN under: nothing falls back.
		s.Logger.Error("the PIN key is not set (TASKIEM_PIN_KEY): no PIN can be set or checked")
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "PINs are not set up on this Taskiem. Use your passkey.", "code": "pin_unavailable"})
	case errors.Is(err, secrets.ErrKeyUnavailable):
		// The tenant's customer key is revoked, disabled or unreachable (or
		// the KMS is down): nothing can be encrypted or decrypted for it.
		w.Header().Set("Retry-After", "60")
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "the tenant's encryption key is unavailable: " + err.Error(), "code": "key_unavailable"})
	case errors.Is(err, errBadRequest):
		writeErr(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), "bad request: "))
	case errors.Is(err, errForbidden):
		writeErr(w, http.StatusForbidden, strings.TrimPrefix(err.Error(), "forbidden: "))
	case errors.As(err, new(*links.OtherOffError)):
		var oo *links.OtherOffError
		errors.As(err, &oo)
		writeErr(w, http.StatusConflict, oo.Error())
	case errors.Is(err, errConflict):
		writeErr(w, http.StatusConflict, strings.TrimPrefix(err.Error(), "conflict: "))
	case errors.Is(err, errGone):
		writeErr(w, http.StatusGone, strings.TrimPrefix(err.Error(), "gone: "))
	case errors.As(err, new(*runtime.CapabilityError)):
		// A capability step its environment's connections cannot run.
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error(), "code": "capability"})
	default:
		ref := errorRef()
		s.Logger.Error("request failed", "route", loggedRoute(r), "err", err, "reference", ref)
		writeInternal(w, ref)
	}
}

// errorRef is a reference for an unexpected error (no-technical-steps
// N12): the answer carries it and the log line has it, so what a person
// quotes ("Reference E-7K2Q9M") finds the error.
func errorRef() string {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return "E-" + string(b)
}

// writeInternal answers an unexpected error, in plain words, with its
// reference.
func writeInternal(w http.ResponseWriter, ref string) {
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Something went wrong on our side. Reference " + ref, "code": "internal", "reference": ref})
}

var (
	errBadRequest = errors.New("bad request")
	errForbidden  = errors.New("forbidden")
	errConflict   = errors.New("conflict")
	// errGone: something that was there and is used up or expired (a
	// connect link): 410 with the message.
	errGone = errors.New("gone")
)

func decodeBody(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.Join(errBadRequest, err)
	}
	return nil
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limitIP is the client's address as per-address limits key it: an IPv4
// address as is, an IPv6 address cut to its /64, which one subscriber
// holds whole (formguard.ClientKey, as the public host's limits).
func limitIP(r *http.Request) string { return formguard.ClientKey(clientIP(r)) }

// loginAttempt paces sign-in attempts by key: "login:" and an address, or
// "login-email:" and an email. It is counted for every server (attempt).
func (s *Server) loginAttempt(ctx context.Context, key string) bool {
	burst := s.LoginBurst
	if burst <= 0 {
		burst = 10
	}
	return s.attempt(ctx, key, 6*time.Second, burst)
}

// attempt takes one attempt from key's bucket, one every interval up to
// burst, counted in the database for every server (migration 01620,
// db.TakeAttempt). It is for limits that someone gains by multiplying:
// guesses at a password, a code or a link, messages that cost money or
// reach someone else's phone or mailbox, calls on a bank or wallet, and
// looking people up. A limit that only smooths load stays in this
// server's memory (limiter), where it costs no statement.
//
// It refuses when the count cannot be read: a guess is never let through
// uncounted.
//
// This server's own bucket is looked at first. It takes only what the
// database gave here, so it is never emptier than the shared one: when it
// is empty the shared one is too, and a flood at one server is refused
// without a statement.
//
// That holds only for a bucket that is the key's alone. With every
// in-memory bucket in use the key has none here (ownLimiter), and the
// database's count alone decides: the bucket new keys of a kind share
// would let one key's spent tries refuse every other key.
func (s *Server) attempt(ctx context.Context, key string, every time.Duration, burst int) bool {
	own, counted := s.ownLimiter(key, every, burst)
	if counted && own.Tokens() < 1 {
		return false
	}
	if s.Store == nil || s.Store.Pool == nil {
		return false
	}
	ok, err := db.TakeAttempt(ctx, s.Store.Pool, key, every, burst)
	if err != nil {
		if s.Logger != nil {
			s.Logger.Error("attempt limit: the count could not be read, so the attempt is refused", "kind", limitKind(key), "error", err)
		}
		return false
	}
	if ok && counted {
		own.Allow()
	}
	return ok
}

// attemptHeld is attempt for a limit that must refuse before a secret is
// compared: the attempt is taken first, from the count every server
// shares, so an address past its tries is refused at each of them and
// after a restart, with nothing compared. The caller then settles it:
// kept when the try was wrong, given back when it was right, so a right
// secret uses up no tries. Refused (false) there is nothing to settle.
//
// Many tries at once each take their own attempt before any is compared:
// a burst is never compared past what the bucket held. An attempt that
// cannot be given back stays taken.
func (s *Server) attemptHeld(ctx context.Context, key string, every time.Duration, burst int) (ok bool, settle func(wrong bool)) {
	own, counted := s.ownLimiter(key, every, burst)
	if counted && own.Tokens() < 1 {
		return false, nil
	}
	if s.Store == nil || s.Store.Pool == nil {
		return false, nil
	}
	ok, err := db.TakeAttempt(ctx, s.Store.Pool, key, every, burst)
	if err != nil {
		if s.Logger != nil {
			s.Logger.Error("attempt limit: the count could not be read, so the attempt is refused", "kind", limitKind(key), "error", err)
		}
		return false, nil
	}
	if !ok {
		return false, nil
	}
	return true, func(wrong bool) {
		if wrong {
			if counted {
				own.Allow()
			}
			return
		}
		// The request may be gone by now; the attempt is still given back.
		back, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := db.ReturnAttempt(back, s.Store.Pool, key, every, burst); err != nil && s.Logger != nil {
			s.Logger.Warn("attempt limit: an attempt could not be given back, so it stays taken", "kind", limitKind(key), "error", err)
		}
	}
}

// codeSendRoom reports whether one more code may be sent to number from
// Taskiem's own account this hour. Each address and each number has its
// limit already; this is the ceiling over all of them, so that many
// addresses asking for many numbers cannot send without end.
func (s *Server) codeSendRoom(ctx context.Context, number string) bool {
	all, abroad := s.CodeSendsHourly, s.CodeSendsAbroadHourly
	if all <= 0 {
		all = 2000
	}
	if abroad <= 0 {
		abroad = 100
	}
	if !strings.HasPrefix(strings.TrimPrefix(number, "+"), "234") && !s.attempt(ctx, "code-sends-abroad:all", time.Hour/time.Duration(abroad), abroad) {
		s.Logger.Error("code sends: the hour's ceiling for numbers outside Nigeria is reached; no code was sent")
		return false
	}
	if !s.attempt(ctx, "code-sends:all", time.Hour/time.Duration(all), all) {
		s.Logger.Error("code sends: the hour's ceiling is reached; no code was sent")
		return false
	}
	return true
}

// limitKind is a limit key's kind: the key up to its first ':'. What
// follows may be an address, an email or a number, which logs do not take.
func limitKind(key string) string {
	kind, _, _ := strings.Cut(key, ":")
	return kind
}

// limiterSet holds token buckets by key while they matter: a bucket idle
// long enough to have refilled is dropped (a new one is the same), and
// once maxLimiters are in use, new keys of a kind share one bucket, so a
// flood of keys can neither exhaust memory nor refill anyone's bucket.
// A limit on guesses (attempt) never uses the shared bucket: it is held
// by the database's count then.
type limiterSet struct {
	mu     sync.Mutex
	m      map[string]*limiterEntry
	swept  time.Time
	shared map[string]*rate.Limiter // kind (the key up to ':') -> overflow bucket
}

type limiterEntry struct {
	l    *rate.Limiter
	last time.Time
	full time.Duration // how long an empty bucket takes to refill
}

const maxLimiters = 100_000

// limiter is a token bucket per key: one token every interval, up to burst.
// It is this server's own, so with several servers each gives the
// allowance, and a restart gives it afresh: use it only to smooth load,
// and attempt for a limit that must hold across servers.
func (s *Server) limiter(key string, every time.Duration, burst int) *rate.Limiter {
	l, _ := s.limiterFor(key, every, burst, true)
	return l
}

// ownLimiter is limiter for a key whose bucket must never be shared with
// other keys: when maxLimiters are in use it answers ok false (no bucket)
// instead of the kind's shared one, and the caller limits another way
// (typing marks: people_search.go).
func (s *Server) ownLimiter(key string, every time.Duration, burst int) (*rate.Limiter, bool) {
	return s.limiterFor(key, every, burst, false)
}

func (s *Server) limiterFor(key string, every time.Duration, burst int, share bool) (*rate.Limiter, bool) {
	ls := &s.limiters
	ls.mu.Lock()
	defer ls.mu.Unlock()
	now := time.Now()
	if e, ok := ls.m[key]; ok {
		e.last = now
		return e.l, true
	}
	if ls.m == nil {
		ls.m, ls.shared = map[string]*limiterEntry{}, map[string]*rate.Limiter{}
	}
	if len(ls.m) >= maxLimiters || now.Sub(ls.swept) > time.Minute {
		for k, e := range ls.m {
			if now.Sub(e.last) > e.full {
				delete(ls.m, k)
			}
		}
		ls.swept = now
	}
	if len(ls.m) >= maxLimiters {
		if !share {
			return nil, false
		}
		kind := limitKind(key)
		l, ok := ls.shared[kind]
		if !ok {
			l = rate.NewLimiter(rate.Every(every), burst)
			ls.shared[kind] = l
		}
		return l, true
	}
	e := &limiterEntry{l: rate.NewLimiter(rate.Every(every), burst), last: now, full: max(every*time.Duration(burst), time.Minute)}
	ls.m[key] = e
	return e.l, true
}

// tx runs fn in a transaction scoped to the caller's tenant.
func (s *Server) tx(r *http.Request, fn func(pgx.Tx) error) error {
	p := principalFrom(r.Context())
	return db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{p.TenantID}, fn)
}

// readTx runs fn read-only for the caller's tenant on the read replica
// when there is one keeping up (decision 0024): only for views that may be
// seconds stale, never before a write. fn may run twice.
func (s *Server) readTx(r *http.Request, fn func(pgx.Tx) error) error {
	return s.Store.ReadTx(r.Context(), principalFrom(r.Context()).TenantID, fn)
}

// auditTx appends an audit entry for the caller.
func auditTx(r *http.Request, tx pgx.Tx, action, target string, detail map[string]any) error {
	p := principalFrom(r.Context())
	if detail == nil {
		detail = map[string]any{}
	}
	detail["ip"] = clientIP(r)
	raw, _ := json.Marshal(detail)
	_, err := tx.Exec(r.Context(), `SELECT taskiem_audit_append($1, $2, $3, $4, $5, $6)`, p.TenantID, p.ActorType(), p.Actor(), action, target, raw)
	return err
}

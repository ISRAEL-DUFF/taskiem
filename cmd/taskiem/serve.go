package main

import (
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/israel-duff/taskiem/api"
	appconn "github.com/israel-duff/taskiem/connectors/app"
	"github.com/israel-duff/taskiem/connectors/builtin"
	emailconn "github.com/israel-duff/taskiem/connectors/email"
	formconn "github.com/israel-duff/taskiem/connectors/form"
	invconn "github.com/israel-duff/taskiem/connectors/invoices"
	linkconn "github.com/israel-duff/taskiem/connectors/link"
	"github.com/israel-duff/taskiem/connectors/notify"
	payconn "github.com/israel-duff/taskiem/connectors/payments"
	ridersconn "github.com/israel-duff/taskiem/connectors/riders"
	schconn "github.com/israel-duff/taskiem/connectors/schools"
	stockconn "github.com/israel-duff/taskiem/connectors/stock"
	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/audit"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/byok"
	"github.com/israel-duff/taskiem/engine/canary"
	"github.com/israel-duff/taskiem/engine/catalogue"
	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/content"
	"github.com/israel-duff/taskiem/engine/costs"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/embed"
	"github.com/israel-duff/taskiem/engine/embedsites"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/holidays"
	"github.com/israel-duff/taskiem/engine/httpsec"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/inmail"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/peoplechats"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/publicweb"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/remote"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/sandbox"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/status"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
	"github.com/israel-duff/taskiem/engine/switches"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/telemetry"
	"github.com/israel-duff/taskiem/engine/totals"
	"github.com/israel-duff/taskiem/engine/wasmconn"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

var roles = map[string]bool{"api": true, "edge": true, "orchestrator": true, "scheduler": true, "worker": true, "public": true, "mail": true, "all": true}

// config is read from the environment (twelve-factor); see docs/operations.md.
type config struct {
	DSN, DBRole                       string
	Listen, EdgeListen, MetricsListen string
	KMS, LocalKey                     string
	// AllowLocalKMS keeps the root key in the environment on a public
	// HTTPS install (TASKIEM_ALLOW_LOCAL_KMS), which kms otherwise refuses.
	AllowLocalKMS                     bool
	OpenBaoAddr, OpenBaoToken, KMSKey string
	WebDir                            string
	AnchorKey, AnchorDir              string
	// AnchorPublicKeys are retired anchor keys' public halves
	// (TASKIEM_ANCHOR_PUBLIC_KEYS): anchors made before the key was
	// changed still verify with them.
	AnchorPublicKeys                  string
	SecureCookies, TrustProxy, Signup bool
	// AppMinVersion is the lowest phone app version served (TASKIEM_APP_MIN_VERSION).
	AppMinVersion string
	// SupportEmail is where people write to Taskiem (TASKIEM_SUPPORT_EMAIL).
	SupportEmail string
	// AppGetURL is where people get the Taskiem app (TASKIEM_APP_GET_URL):
	// a chat link's page and the shared number's answer to a customer.
	AppGetURL string
	// DiscoverAppsFrom is how many apps must be in Discover before it shows
	// them (TASKIEM_DISCOVER_APPS_FROM, 10).
	DiscoverAppsFrom int64
	// TogetherMoney lets people's groups collect money for a bill they pay
	// together, with test wallets only (TASKIEM_TOGETHER).
	TogetherMoney bool
	// UpdateChatTemplate says Meta approved taskiem_update_chat
	// (TASKIEM_WA_UPDATE_CHAT_TEMPLATE): updates outside WhatsApp's 24 hours
	// then carry the business's chat link too.
	UpdateChatTemplate bool
	// PublicURL is where people reach the web app; passkeys are bound to it.
	PublicURL, PasskeyRPID string
	RequireAdminPasskeys   bool
	// HooksURL is where providers reach /hooks, for the subscriptions
	// Taskiem registers with them (TASKIEM_HOOKS_URL; default PublicURL +
	// "/hooks", where an all-in-one install serves them).
	HooksURL string
	// SMTPURL and AlertFrom let alerts go out by email.
	SMTPURL, AlertFrom string
	// Push is the VAPID key pair for chat push (TASKIEM_VAPID_PUBLIC_KEY,
	// TASKIEM_VAPID_PRIVATE_KEY, TASKIEM_VAPID_SUBJECT): with none, no push is
	// sent (docs/spec/chat-push.md).
	Push push.Config
	// FCM is the phone app's notifications (TASKIEM_FCM_CREDENTIALS, the
	// Firebase service account's key; TASKIEM_FCM_CLIENT, the app's client
	// values): with neither, the app is not notified (docs/spec/mobile-app-m4.md).
	FCM *push.FCM
	// AppLinks is the phone apps this server's links and passkeys belong to
	// (TASKIEM_ANDROID_APP, TASKIEM_IOS_APP; docs/spec/mobile-app-m4.md N5).
	AppLinks   api.AppLinks
	Queues     []string
	Cloud      cloudConfig
	Connectors builtin.Options
	PoolSize   int32
	LoginBurst int
	// Signup settings (docs/onboarding.md): signups per address a day
	// (TASKIEM_SIGNUP_PER_ADDRESS), extra blocked email domains
	// (TASKIEM_SIGNUP_BLOCKED_DOMAINS) and the help links' docs site
	// (TASKIEM_DOCS_URL).
	SignupPerAddress     int
	SignupBlockedDomains []string
	DocsURL              string
	// Chat as a way in (docs/spec/chat-way-in.md): which channels offer
	// sign-up and its limits, the terms people agree to, and how long a
	// silent chat binding lasts before it is dormant.
	ChatSignup         api.ChatSignupConfig
	Terms              api.TermsConfig
	BindingDormantDays int
	ChatHistoryDays    int
	// Public is the public host for storefronts and forms (public.go).
	Public publicConfig
	// Messages are SMS and email to people outside a tenant (messages.go).
	Messages messagesConfig
	// Mail is the mail role's SMTP server for email triggers (mail.go).
	Mail mailConfig
	// Limits are the platform's default plan limits (TASKIEM_DEFAULT_*).
	Limits runtime.Limits
	// WhatsApp is the platform number (TASKIEM_WHATSAPP_*); nil: off.
	WhatsApp *whatsapp.Config
	// Telegram is the platform bot (TASKIEM_TELEGRAM_*, decision 0035);
	// nil: off.
	Telegram *telegram.Config
	// ChatTokenKey signs approval tokens when WhatsApp is off
	// (TASKIEM_CHAT_TOKEN_KEY; with WhatsApp on, its token key is used).
	ChatTokenKey []byte
	// SlackSigningSecret is Taskiem's Slack app's (TASKIEM_OAUTH_SLACK_WEBHOOK_SECRET):
	// with it, approvals go to members' linked Slack (decision 0051).
	SlackSigningSecret string
	// AI is the model provider for AI building (TASKIEM_AI_*, docs/ai.md).
	AI ai.Config
	// Languages are languages beyond English and voice notes on WhatsApp,
	// USSD and SMS (TASKIEM_LANGUAGES, TASKIEM_TRANSCRIBE_*; languages.go).
	Languages LanguagesConfig
	// Billing turns plans, subscriptions and payments on (TASKIEM_BILLING=on,
	// docs/billing.md); off, every tenant is on the internal plan.
	Billing BillingConfig
	// Xenibase is the platform's Xenibase for data tables
	// (TASKIEM_XENIBASE_*, decision 0033); unset, tables answer 503.
	Xenibase datatables.Platform
	// ISWallet is Taskiem's own iswallet client (TASKIEM_ISWALLET_*,
	// decision 0052): with a mode's key, any business can receive money
	// with Taskiem in that mode.
	ISWallet platformClient
	// Keys tunes customer keys and the key job (TASKIEM_BYOK_*,
	// TASKIEM_KEY_*; docs/byok.md).
	Keys KeysConfig
	// Shutdown is how the process stops on SIGTERM (docs/reliability.md).
	Shutdown ShutdownConfig
	// Wake is how workers are told of a new task (docs/spec/task-wake-ups.md).
	Wake WakeConfig
	// Status is the public status page and its admin API; Canary the
	// synthetic end-to-end probe (docs/reliability.md).
	Status StatusConfig
	Canary CanaryConfig
}

// ShutdownConfig orders a graceful stop (spec 15.4): readiness flips at
// once, the process keeps serving for Delay so load balancers stop sending
// it traffic, then servers stop accepting work and workers drain in-flight
// steps for up to WorkerDrain before releasing what they still hold.
// Delay + WorkerDrain + a few seconds must fit in the pod's grace period.
type ShutdownConfig struct {
	Delay       time.Duration // TASKIEM_SHUTDOWN_DELAY, default 0 (the chart sets 10s)
	WorkerDrain time.Duration // TASKIEM_WORKER_DRAIN, default 30s
}

// WakeConfig is how workers are told of a new task
// (docs/spec/task-wake-ups.md): after the scheduling transaction's commit,
// at most once every Interval for a queue, or, with InTx, by the task
// trigger inside the transaction as before decision 0067.
type WakeConfig struct {
	Interval time.Duration // TASKIEM_WAKE_INTERVAL, default 10ms
	InTx     bool          // TASKIEM_WAKE_IN_TX, default false
}

func wakeConfig() (WakeConfig, error) {
	c := WakeConfig{Interval: runtime.DefaultWakeInterval}
	if v := os.Getenv("TASKIEM_WAKE_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Millisecond || d > time.Second {
			return c, fmt.Errorf("TASKIEM_WAKE_INTERVAL must be a duration between 1ms and 1s, not %q", v)
		}
		c.Interval = d
	}
	var err error
	c.InTx, err = envBool("TASKIEM_WAKE_IN_TX", false)
	return c, err
}

func shutdownConfig() (ShutdownConfig, error) {
	c := ShutdownConfig{WorkerDrain: 30 * time.Second}
	for _, d := range []struct {
		name     string
		into     *time.Duration
		min, max time.Duration
	}{
		{"TASKIEM_SHUTDOWN_DELAY", &c.Delay, 0, 2 * time.Minute},
		{"TASKIEM_WORKER_DRAIN", &c.WorkerDrain, time.Second, 10 * time.Minute},
	} {
		v := os.Getenv(d.name)
		if v == "" {
			continue
		}
		dur, err := time.ParseDuration(v)
		if err != nil || dur < d.min || dur > d.max {
			return c, fmt.Errorf("%s must be a duration between %s and %s, not %q", d.name, d.min, d.max, v)
		}
		*d.into = dur
	}
	return c, nil
}

// KeysConfig is how tenant keys and customer keys (BYOK) behave.
type KeysConfig struct {
	// CacheTTL bounds how long a tenant key that depends on a customer key
	// stays unwrapped in a process (TASKIEM_BYOK_CACHE_TTL, default 5m, at
	// most 1h): revocation takes effect within it.
	CacheTTL time.Duration
	// CheckInterval is how often the key job checks keys, re-wraps and
	// resumes parked steps (TASKIEM_KEY_CHECK_INTERVAL, default 1m).
	CheckInterval time.Duration
	// DestroyAfter is how long a retired, unused tenant key version is kept
	// (TASKIEM_KEY_DESTROY_AFTER, default 24h).
	DestroyAfter time.Duration
	// AllowPrivate lets customer key services resolve to private addresses
	// (TASKIEM_BYOK_ALLOW_PRIVATE=on): dedicated single-tenant deployments
	// only.
	AllowPrivate bool
}

func keysConfig() (KeysConfig, error) {
	allowPrivate, err := envBool("TASKIEM_BYOK_ALLOW_PRIVATE", false)
	if err != nil {
		return KeysConfig{}, err
	}
	k := KeysConfig{CacheTTL: 5 * time.Minute, CheckInterval: time.Minute, DestroyAfter: 24 * time.Hour, AllowPrivate: allowPrivate}
	for _, d := range []struct {
		name     string
		into     *time.Duration
		min, max time.Duration
	}{
		{"TASKIEM_BYOK_CACHE_TTL", &k.CacheTTL, time.Second, time.Hour},
		{"TASKIEM_KEY_CHECK_INTERVAL", &k.CheckInterval, 10 * time.Second, time.Hour},
		{"TASKIEM_KEY_DESTROY_AFTER", &k.DestroyAfter, time.Minute, 90 * 24 * time.Hour},
	} {
		v := os.Getenv(d.name)
		if v == "" {
			continue
		}
		dur, err := time.ParseDuration(v)
		if err != nil || dur < d.min || dur > d.max {
			return k, fmt.Errorf("%s must be a duration between %s and %s, not %q", d.name, d.min, d.max, v)
		}
		*d.into = dur
	}
	return k, nil
}

// BillingConfig is the platform's billing (operator credentials, never a
// tenant's connections).
type BillingConfig struct {
	On        bool
	PlansFile string
	Provider  string // default provider for checkouts
	// Paystack and Flutterwave credentials; a provider without a key is off.
	PaystackKey, PaystackURL                    string
	FlutterwaveKey, FlutterwaveHash, FlutterURL string
}

func billingConfig() (BillingConfig, error) {
	b := BillingConfig{PlansFile: env("TASKIEM_BILLING_PLANS", "deploy/plans.yaml"), Provider: env("TASKIEM_BILLING_PROVIDER", "paystack"),
		PaystackKey: os.Getenv("TASKIEM_BILLING_PAYSTACK_SECRET_KEY"), PaystackURL: os.Getenv("TASKIEM_BILLING_PAYSTACK_URL"),
		FlutterwaveKey: os.Getenv("TASKIEM_BILLING_FLUTTERWAVE_SECRET_KEY"), FlutterwaveHash: os.Getenv("TASKIEM_BILLING_FLUTTERWAVE_WEBHOOK_HASH"),
		FlutterURL: os.Getenv("TASKIEM_BILLING_FLUTTERWAVE_URL")}
	switch v := strings.ToLower(env("TASKIEM_BILLING", "off")); v {
	case "on", "true", "1":
		b.On = true
	case "off", "false", "0", "":
	default:
		return b, fmt.Errorf("TASKIEM_BILLING must be on or off, not %q", v)
	}
	return b, nil
}

// billingService builds the billing service: the plan catalogue from the
// config file (synced to the database at start), the payment providers
// with keys, email for dunning.
func (e *engine) billingService(ctx context.Context, alerter *alerts.Alerter) (*billing.Service, error) {
	b := e.cfg.Billing
	svc := &billing.Service{Pool: e.pool, Store: e.store, Enabled: b.On, Logger: e.log, PublicURL: e.cfg.PublicURL, Providers: map[string]billing.Provider{}, Default: b.Provider}
	if alerter != nil {
		svc.Mailer, svc.From = alerter.Mailer, alerter.From
	}
	if !b.On {
		return svc, nil
	}
	c, err := billing.LoadConfig(b.PlansFile)
	if err != nil {
		return nil, fmt.Errorf("TASKIEM_BILLING_PLANS %s: %w", b.PlansFile, err)
	}
	if c.PlaceholderPrices {
		e.log.Warn("billing: plan prices are placeholders pending decision B1 (docs/needs-people.md)", "file", b.PlansFile)
	}
	if err := billing.Store(ctx, e.pool, c, "config:"+b.PlansFile); err != nil {
		return nil, fmt.Errorf("billing: loading plans: %w", err)
	}
	svc.Config = c
	if b.PaystackKey != "" {
		svc.Providers["paystack"] = &billing.Paystack{SecretKey: b.PaystackKey, BaseURL: b.PaystackURL}
	}
	if b.FlutterwaveKey != "" {
		svc.Providers["flutterwave"] = &billing.Flutterwave{SecretKey: b.FlutterwaveKey, WebhookHash: b.FlutterwaveHash, BaseURL: b.FlutterURL}
	}
	if _, ok := svc.Providers[b.Provider]; !ok {
		e.log.Warn("billing: the default payment provider has no key; checkouts will fail", "provider", b.Provider)
	}
	return svc, nil
}

func env(k, def string) string {
	if v, ok := os.LookupEnv(k); ok {
		return v
	}
	return def
}

// envBool reads a boolean setting: true, false, 1, 0, yes, no, on or off,
// in any case (and Go's t and f); unset or empty is def. Anything else is
// an error naming the variable, so that a typo stops the process at start
// instead of quietly turning a setting off (TASKIEM_SECURE_COOKIES=yes
// once meant insecure cookies).
func envBool(k string, def bool) (bool, error) {
	v := strings.TrimSpace(os.Getenv(k))
	switch strings.ToLower(v) {
	case "":
		return def, nil
	case "true", "t", "1", "yes", "on":
		return true, nil
	case "false", "f", "0", "no", "off":
		return false, nil
	}
	return def, fmt.Errorf("%s must be true or false (1/0, yes/no, on/off), not %q", k, v)
}

// envBools returns a reader of boolean settings that keeps their errors in
// *errs, for reading several in a struct literal; errors.Join(*errs...)
// is nil when all of them parsed.
func envBools(errs *[]error) func(k string, def bool) bool {
	return func(k string, def bool) bool {
		b, err := envBool(k, def)
		if err != nil {
			*errs = append(*errs, err)
		}
		return b
	}
}

// envPositive reads a positive whole-number setting; unset or empty is
// def, anything else an error naming the variable.
func envPositive(k string, def int) (int, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return def, fmt.Errorf("%s must be a whole number above 0, not %q", k, v)
	}
	return n, nil
}

// chatWayIn reads the settings of chat as a way in: TASKIEM_CHAT_SIGNUP
// (whatsapp, telegram), TASKIEM_CHAT_SIGNUP_PER_HOUR (60),
// TASKIEM_CHAT_SIGNUP_COUNTRIES (calling codes, 234),
// TASKIEM_BINDING_DORMANT_DAYS (90; 0 is off), and the terms
// (TASKIEM_TERMS_URL, TASKIEM_TERMS_VERSION, TASKIEM_PRIVACY_VERSION),
// which chat sign-up needs: nothing is made before the person agrees.
func chatWayIn(c *config) error {
	for _, ch := range strings.Split(os.Getenv("TASKIEM_CHAT_SIGNUP"), ",") {
		switch ch = strings.ToLower(strings.TrimSpace(ch)); ch {
		case "":
		case "whatsapp", "telegram", "slack", "app":
			if !slices.Contains(c.ChatSignup.Channels, ch) {
				c.ChatSignup.Channels = append(c.ChatSignup.Channels, ch)
			}
		default:
			return fmt.Errorf("TASKIEM_CHAT_SIGNUP: %q is not a channel that signs people up (whatsapp, telegram, slack, app)", ch)
		}
	}
	var err error
	if c.ChatSignup.PerHour, err = envPositive("TASKIEM_CHAT_SIGNUP_PER_HOUR", 60); err != nil {
		return err
	}
	for _, code := range strings.Split(env("TASKIEM_CHAT_SIGNUP_COUNTRIES", "234"), ",") {
		code = strings.TrimPrefix(strings.TrimSpace(code), "+")
		if code == "" {
			continue
		}
		if len(code) > 3 || strings.Trim(code, "0123456789") != "" || code[0] == '0' {
			return fmt.Errorf("TASKIEM_CHAT_SIGNUP_COUNTRIES: %q is not a calling code (like 234)", code)
		}
		c.ChatSignup.Countries = append(c.ChatSignup.Countries, code)
	}
	c.BindingDormantDays = 90
	if v := strings.TrimSpace(os.Getenv("TASKIEM_BINDING_DORMANT_DAYS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 3650 {
			return fmt.Errorf("TASKIEM_BINDING_DORMANT_DAYS must be a number of days from 0 (off) to 3650, not %q", v)
		}
		c.BindingDormantDays = n
	}
	if v := strings.TrimSpace(os.Getenv("TASKIEM_CHAT_HISTORY_DAYS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 3650 {
			return fmt.Errorf("TASKIEM_CHAT_HISTORY_DAYS must be a number of days from 1 to 3650, not %q", v)
		}
		c.ChatHistoryDays = n
	}
	c.Terms = api.TermsConfig{URL: strings.TrimSpace(os.Getenv("TASKIEM_TERMS_URL")), Version: strings.TrimSpace(os.Getenv("TASKIEM_TERMS_VERSION")),
		PrivacyVersion: strings.TrimSpace(os.Getenv("TASKIEM_PRIVACY_VERSION"))}
	for k, v := range map[string]string{"TASKIEM_TERMS_VERSION": c.Terms.Version, "TASKIEM_PRIVACY_VERSION": c.Terms.PrivacyVersion} {
		if len(v) > 32 {
			return fmt.Errorf("%s: at most 32 characters", k)
		}
	}
	if (c.Terms.Version == "") != (c.Terms.PrivacyVersion == "") {
		return errors.New("TASKIEM_TERMS_VERSION and TASKIEM_PRIVACY_VERSION are set together")
	}
	if c.Terms.URL != "" && !strings.HasPrefix(c.Terms.URL, "https://") && !strings.HasPrefix(c.Terms.URL, "http://localhost") {
		return fmt.Errorf("TASKIEM_TERMS_URL must be an https link, not %q", c.Terms.URL)
	}
	if len(c.ChatSignup.Channels) > 0 && !c.Terms.On() {
		return errors.New("TASKIEM_CHAT_SIGNUP needs TASKIEM_TERMS_VERSION and TASKIEM_PRIVACY_VERSION: nothing is made before the person agrees to them")
	}
	return nil
}

func loadConfig() (config, error) {
	var bad []error
	flag := envBools(&bad)
	c := config{
		DSN:                os.Getenv("TASKIEM_DATABASE_URL"),
		DBRole:             env("TASKIEM_DATABASE_ROLE", "taskiem_app"),
		Listen:             env("TASKIEM_LISTEN", ":8080"),
		EdgeListen:         env("TASKIEM_EDGE_LISTEN", ":8081"),
		MetricsListen:      env("TASKIEM_METRICS_LISTEN", ":9090"),
		KMS:                env("TASKIEM_KMS", "local"),
		LocalKey:           os.Getenv("TASKIEM_LOCAL_KMS_KEY"),
		AllowLocalKMS:      flag("TASKIEM_ALLOW_LOCAL_KMS", false),
		OpenBaoAddr:        os.Getenv("TASKIEM_OPENBAO_ADDR"),
		OpenBaoToken:       os.Getenv("TASKIEM_OPENBAO_TOKEN"),
		KMSKey:             env("TASKIEM_KMS_KEY", "taskiem"),
		PublicURL:          strings.TrimRight(os.Getenv("TASKIEM_PUBLIC_URL"), "/"),
		PasskeyRPID:        os.Getenv("TASKIEM_PASSKEY_RP_ID"),
		HooksURL:           strings.TrimRight(os.Getenv("TASKIEM_HOOKS_URL"), "/"),
		AnchorKey:          os.Getenv("TASKIEM_ANCHOR_KEY"),
		AnchorDir:          os.Getenv("TASKIEM_ANCHOR_DIR"),
		AnchorPublicKeys:   os.Getenv("TASKIEM_ANCHOR_PUBLIC_KEYS"),
		SMTPURL:            os.Getenv("TASKIEM_SMTP_URL"),
		AlertFrom:          os.Getenv("TASKIEM_ALERT_FROM"),
		WebDir:             os.Getenv("TASKIEM_WEB_DIR"),
		SecureCookies:      flag("TASKIEM_SECURE_COOKIES", true),
		TrustProxy:         flag("TASKIEM_TRUST_PROXY", false),
		Signup:             flag("TASKIEM_ALLOW_SIGNUP", false),
		AppMinVersion:      os.Getenv("TASKIEM_APP_MIN_VERSION"),
		SupportEmail:       strings.TrimSpace(os.Getenv("TASKIEM_SUPPORT_EMAIL")),
		AppGetURL:          os.Getenv("TASKIEM_APP_GET_URL"),
		DiscoverAppsFrom:   discoverAppsFrom(),
		TogetherMoney:      flag("TASKIEM_TOGETHER", false),
		UpdateChatTemplate: flag("TASKIEM_WA_UPDATE_CHAT_TEMPLATE", false),
		Queues:             strings.Split(env("TASKIEM_WORKER_QUEUES", "connector,sandbox,ai"), ","),
		Connectors: builtin.Options{
			PaystackURL: os.Getenv("TASKIEM_PAYSTACK_URL"),
			TermiiURL:   os.Getenv("TASKIEM_TERMII_URL"),
			DojahURL:    os.Getenv("TASKIEM_DOJAH_URL"),
			IswalletURL: os.Getenv("TASKIEM_ISWALLET_URL"),
			PayrollaURL: os.Getenv("TASKIEM_PAYROLLA_URL"),
			// The test modes' addresses (connector/v1 rule 17): each
			// provider's sandbox by default.
			IswalletTestURL:    os.Getenv("TASKIEM_ISWALLET_TEST_URL"),
			PayrollaTestURL:    os.Getenv("TASKIEM_PAYROLLA_TEST_URL"),
			PayrollaAppURL:     os.Getenv("TASKIEM_PAYROLLA_APP_URL"),
			PayrollaTestAppURL: os.Getenv("TASKIEM_PAYROLLA_TEST_APP_URL"),
			// QuickBooks' production and sandbox hosts and Intuit's token
			// endpoint (tests, a proxy).
			QuickBooksURL:      os.Getenv("TASKIEM_QUICKBOOKS_URL"),
			QuickBooksTestURL:  os.Getenv("TASKIEM_QUICKBOOKS_TEST_URL"),
			QuickBooksTokenURL: os.Getenv("TASKIEM_QUICKBOOKS_TOKEN_URL"),
			// Zoho Books' API and Zoho's accounts server for every
			// connection, instead of each account's own (tests, a proxy).
			ZohoBooksURL:    os.Getenv("TASKIEM_ZOHO_BOOKS_URL"),
			ZohoAccountsURL: os.Getenv("TASKIEM_ZOHO_ACCOUNTS_URL"),
			ZohoMailURL:     os.Getenv("TASKIEM_ZOHO_MAIL_URL"),
			ZohoCRMURL:      os.Getenv("TASKIEM_ZOHO_CRM_URL"),
			// The Graph API for Messenger and Instagram (tests).
			MetaURL:              os.Getenv("TASKIEM_META_GRAPH_URL"),
			ResendURL:            os.Getenv("TASKIEM_RESEND_URL"),
			BrevoURL:             os.Getenv("TASKIEM_BREVO_URL"),
			MailchimpURL:         os.Getenv("TASKIEM_MAILCHIMP_URL"),
			MailchimpMetadataURL: os.Getenv("TASKIEM_MAILCHIMP_METADATA_URL"),
			// Sandboxes and tests; Anchor and Lenco connections also pick
			// their provider's sandbox with environment=sandbox.
			FlutterwaveURL:    os.Getenv("TASKIEM_FLUTTERWAVE_URL"),
			AnchorURL:         os.Getenv("TASKIEM_GETANCHOR_URL"), // not TASKIEM_ANCHOR_*: those are audit anchors
			LencoURL:          os.Getenv("TASKIEM_LENCO_URL"),
			BreetURL:          os.Getenv("TASKIEM_BREET_URL"),
			MoniepointURL:     os.Getenv("TASKIEM_MONIEPOINT_URL"),
			InterswitchURL:    os.Getenv("TASKIEM_INTERSWITCH_URL"),
			S3URL:             os.Getenv("TASKIEM_S3_URL"),
			AfricasTalkingURL: os.Getenv("TASKIEM_AFRICASTALKING_URL"),
			TelegramURL:       os.Getenv("TASKIEM_TELEGRAM_URL"),
			WhatsAppURL:       os.Getenv("TASKIEM_WHATSAPP_URL"),
			SlackURL:          os.Getenv("TASKIEM_SLACK_URL"),
			GmailURL:          os.Getenv("TASKIEM_GMAIL_URL"),
			GooglesheetsURL:   os.Getenv("TASKIEM_GOOGLESHEETS_URL"),
			GoogleTokenURL:    os.Getenv("TASKIEM_GOOGLE_TOKEN_URL"),
			OpayURL:           os.Getenv("TASKIEM_OPAY_URL"),
			RemitaURL:         os.Getenv("TASKIEM_REMITA_URL"),
			MonoURL:           os.Getenv("TASKIEM_MONO_URL"),
			PremblyURL:        os.Getenv("TASKIEM_PREMBLY_URL"),
			YouverifyURL:      os.Getenv("TASKIEM_YOUVERIFY_URL"),
			MpesaURL:          os.Getenv("TASKIEM_MPESA_URL"),
			MTNMoMoURL:        os.Getenv("TASKIEM_MTNMOMO_URL"),
		},
		PoolSize: 20,
		Xenibase: datatables.Platform{URL: strings.TrimRight(os.Getenv("TASKIEM_XENIBASE_URL"), "/"), Token: os.Getenv("TASKIEM_XENIBASE_TOKEN"),
			Org: os.Getenv("TASKIEM_XENIBASE_ORG"), Region: os.Getenv("TASKIEM_XENIBASE_REGION")},
	}
	// The platform's Xenibase is also the connector's default server.
	c.Connectors.XenibaseURL = c.Xenibase.URL
	c.ISWallet = platformClientFrom("ISWALLET")
	// Administrators are held to passkeys wherever passkeys can work.
	if c.HooksURL == "" && c.PublicURL != "" {
		c.HooksURL = c.PublicURL + "/hooks"
	}
	// Off by default: owners and administrators choose passkeys for
	// themselves, or a business requires them (docs/spec/optional-passkeys.md).
	c.RequireAdminPasskeys = flag("TASKIEM_REQUIRE_ADMIN_PASSKEYS", false)
	// Read here so a bad value stops every role, not only the one serving
	// the profiler.
	flag("TASKIEM_PPROF", false)
	if err := errors.Join(bad...); err != nil {
		return c, err
	}
	var err error
	if c.LoginBurst, err = envPositive("TASKIEM_LOGIN_BURST", 0); err != nil {
		return c, err
	}
	if v := os.Getenv("TASKIEM_SIGNUP_PER_ADDRESS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return c, fmt.Errorf("TASKIEM_SIGNUP_PER_ADDRESS: %q is not a number (negative: no limit)", v)
		}
		c.SignupPerAddress = n
	}
	for _, d := range strings.Split(os.Getenv("TASKIEM_SIGNUP_BLOCKED_DOMAINS"), ",") {
		if d = strings.ToLower(strings.TrimSpace(d)); d != "" {
			c.SignupBlockedDomains = append(c.SignupBlockedDomains, d)
		}
	}
	c.DocsURL = strings.TrimRight(os.Getenv("TASKIEM_DOCS_URL"), "/")
	if err := chatWayIn(&c); err != nil {
		return c, err
	}
	pool, err := envPositive("TASKIEM_DATABASE_POOL", int(c.PoolSize))
	if err != nil {
		return c, err
	}
	c.PoolSize = int32(min(pool, 10000)) //nolint:gosec // bounded
	// A bad anchor key used to be logged and anchoring left off.
	if _, err := c.anchorSigner(); err != nil {
		return c, err
	}
	if _, err := audit.ParsePublicKeys(c.AnchorPublicKeys); err != nil {
		return c, fmt.Errorf("TASKIEM_ANCHOR_PUBLIC_KEYS must be base64 Ed25519 public keys, separated by commas: %w", err)
	}
	limits, err := runtime.LimitsFromEnv(os.LookupEnv)
	if err != nil {
		return c, err
	}
	c.Limits = limits
	if c.WhatsApp, err = whatsapp.ConfigFromEnv(os.LookupEnv); err != nil {
		return c, err
	}
	if c.Telegram, err = telegram.ConfigFromEnv(os.LookupEnv); err != nil {
		return c, err
	}
	// Approvals in Slack (decision 0051): Taskiem's Slack app's signing
	// secret verifies their clicks.
	c.SlackSigningSecret = strings.TrimSpace(os.Getenv("TASKIEM_OAUTH_SLACK_WEBHOOK_SECRET"))
	if (c.Telegram != nil || c.SlackSigningSecret != "") && c.WhatsApp == nil {
		key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("TASKIEM_CHAT_TOKEN_KEY")))
		if err != nil || len(key) < 32 {
			return c, errors.New("the Telegram bot or Taskiem's Slack app is set up without WhatsApp: TASKIEM_CHAT_TOKEN_KEY must be at least 32 bytes, base64 (openssl rand -base64 32); it signs approval buttons")
		}
		c.ChatTokenKey = key
	}
	c.Push = push.Config{
		PublicKey:  strings.TrimSpace(os.Getenv("TASKIEM_VAPID_PUBLIC_KEY")),
		PrivateKey: strings.TrimSpace(os.Getenv("TASKIEM_VAPID_PRIVATE_KEY")),
		Subject:    strings.TrimSpace(os.Getenv("TASKIEM_VAPID_SUBJECT")),
	}
	if err := c.Push.Validate(); err != nil {
		return c, err
	}
	if c.FCM, err = push.ParseFCM(os.Getenv("TASKIEM_FCM_CREDENTIALS"), os.Getenv("TASKIEM_FCM_CLIENT")); err != nil {
		return c, err
	}
	if c.AppLinks, err = api.ParseAppLinks(os.Getenv("TASKIEM_ANDROID_APP"), os.Getenv("TASKIEM_IOS_APP")); err != nil {
		return c, err
	}
	if c.AI, err = ai.ConfigFromEnv(os.LookupEnv); err != nil {
		return c, err
	}
	if c.Billing, err = billingConfig(); err != nil {
		return c, err
	}
	if c.Keys, err = keysConfig(); err != nil {
		return c, err
	}
	if c.Shutdown, err = shutdownConfig(); err != nil {
		return c, err
	}
	if c.Wake, err = wakeConfig(); err != nil {
		return c, err
	}
	if c.Status, err = statusConfig(); err != nil {
		return c, err
	}
	if c.Languages, err = languagesConfig(); err != nil {
		return c, err
	}
	if c.Canary, err = canaryConfig(); err != nil {
		return c, err
	}
	if c.Cloud, err = cloudConfigFromEnv(); err != nil {
		return c, err
	}
	// Container steps run in the shared pool whatever a tenant's routing
	// (migration 00253), so a dedicated pool's container worker would
	// never claim anything.
	if c.Cloud.WorkerPool != runtime.SharedPool {
		for _, q := range c.Queues {
			if strings.TrimSpace(q) == "container" {
				return c, fmt.Errorf("TASKIEM_WORKER_QUEUES: the container queue runs only in the shared pool, not in TASKIEM_WORKER_POOL %q", c.Cloud.WorkerPool)
			}
		}
	}
	if c.Public, err = publicConfigFromEnv(); err != nil {
		return c, err
	}
	if c.Mail, err = mailConfigFromEnv(); err != nil {
		return c, err
	}
	if c.Messages, err = messagesConfigFromEnv(); err != nil {
		return c, err
	}
	if c.DSN == "" {
		return c, errors.New("TASKIEM_DATABASE_URL is required")
	}
	return c, nil
}

func (c config) kms() (secrets.KMS, error) {
	switch c.KMS {
	case "local":
		// The root key wraps every tenant key; in the process environment it
		// is as safe as the host's environment. A public install keeps it in
		// OpenBao unless the operator says otherwise (Atlas part D findings).
		if strings.HasPrefix(c.PublicURL, "https://") && !c.AllowLocalKMS {
			return nil, errors.New("TASKIEM_KMS is local (the default) on a public install: keep the root key in OpenBao (TASKIEM_KMS=openbao, docs/operations.md), or set TASKIEM_ALLOW_LOCAL_KMS=true to keep it in the environment knowingly")
		}
		key, err := base64.StdEncoding.DecodeString(c.LocalKey)
		if err != nil || len(key) != 32 {
			return nil, errors.New("TASKIEM_LOCAL_KMS_KEY must be 32 bytes, base64 (openssl rand -base64 32); use TASKIEM_KMS=openbao in production")
		}
		return secrets.NewLocalKMS(map[string][]byte{c.KMSKey: key})
	case "openbao":
		if c.OpenBaoAddr == "" || c.OpenBaoToken == "" {
			return nil, errors.New("TASKIEM_OPENBAO_ADDR and TASKIEM_OPENBAO_TOKEN are required with TASKIEM_KMS=openbao")
		}
		return &secrets.OpenBaoTransit{Addr: c.OpenBaoAddr, Token: c.OpenBaoToken}, nil
	}
	return nil, fmt.Errorf("TASKIEM_KMS must be local or openbao, not %q", c.KMS)
}

func openPool(ctx context.Context, c config) (*pgxpool.Pool, error) {
	pc, err := pgxpool.ParseConfig(c.DSN)
	if err != nil {
		return nil, err
	}
	pc.MaxConns = c.PoolSize
	pc.AfterConnect = afterConnect(c.DBRole)
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: %w", err)
	}
	return pool, nil
}

// afterConnect switches each new connection to the application role, so
// row-level security applies to everything it runs.
func afterConnect(dbRole string) func(context.Context, *pgx.Conn) error {
	if dbRole == "" {
		return nil
	}
	role := pgx.Identifier{dbRole}.Sanitize() //nolint:misspell // pgx API
	return func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE "+role)
		return err
	}
}

// engine is everything the roles share.
type engine struct {
	// push sends a chat message's notification to the browsers a member
	// allowed (nil with no VAPID keys).
	push *push.Sender
	// orders are the storefront's orders (S3); nil without the public
	// host's key.
	orders *storefront.Orders
	// linkOps does link@1's actions (business links L6): the api role's
	// server, or a worker's own when the api role runs elsewhere.
	linkOps *linkconn.Late
	// appOps does app@1's actions, as linkOps its own.
	appOps *appconn.Late
	// forms are hosted forms' api side (S7); nil without the public key.
	forms *forms.Service
	// schoolInboxKey opens what school families send from their pages
	// (B6); nil without the public key.
	schoolInboxKey []byte
	// schoolCardKey keys report card codes' hashes (schools.CardKey).
	schoolCardKey []byte
	// email is inbound email's api side (N10); nil without the public key.
	email *inmail.Service
	// invoices are the business's invoices to its customers (decision
	// 0045, T3).
	invoices *invoicing.Invoices
	// riders are the businesses' own riders (dispatch D1); nil without
	// the message hash key. dispatch is their deliveries (D2 to D5).
	riders   *riders.Riders
	dispatch *dispatch.Dispatch
	// stock is the shops' stock movements (docs/spec/stock.md K1).
	stock *stock.Stock
	// purchases is the shops' suppliers and purchase orders (stock K3).
	purchases *stock.Purchases
	// channels writes down how WhatsApp, texts, email and the others are.
	channels *channelwatch.Recorder
	// calls counts how the connected services answer.
	calls    *stuckwatch.Recorder
	costs    *costs.Recorder
	switches *switches.Watch
	content  *content.Watch
	cfg      config
	log      *slog.Logger
	pool     *pgxpool.Pool
	store    *runtime.Store
	vault    *secrets.Vault
	registry *connector.Registry
	// connectors loads tenants' own WebAssembly connectors.
	connectors *wasmconn.Source
	// wa is the platform WhatsApp number, when configured.
	wa *whatsapp.Platform
	// tg is the platform Telegram bot, when configured.
	tg *telegram.Platform
	// messages queue SMS and email to people outside a tenant, and reach
	// is who of them asked for updates on a chat app (N11); nil without
	// TASKIEM_MESSAGE_HASH_KEY.
	messages *sender.Queue
	reach    *reach.Book
}

// tables is the data tables service (decision 0033): provisioning in the
// platform's Xenibase when TASKIEM_XENIBASE_URL, _TOKEN and _ORG are
// set; otherwise only organisations that brought their own project
// have tables. The platform token stays in this process.
// smsAllowance is a tenant's monthly SMS allowance (the plan's
// sms_monthly; 0: no limit), for the message queues.
// formFollowups is the plan's follow-ups of forms left half-filled a
// month (forms-that-sell §6.5).
func (e *engine) formFollowups(ctx context.Context, tenant uuid.UUID) (int64, error) {
	l, err := e.store.LimitsFor(ctx, tenant)
	return l.FormFollowups, err
}

func (e *engine) smsAllowance(ctx context.Context, tenant uuid.UUID) (int64, error) {
	l, err := e.store.LimitsFor(ctx, tenant)
	return l.SMSMonthly, err
}

func (e *engine) tables() *datatables.Service {
	if !e.cfg.Xenibase.Configured() {
		e.log.Info("data tables: TASKIEM_XENIBASE_URL, TASKIEM_XENIBASE_TOKEN and TASKIEM_XENIBASE_ORG unset; tables are available only to organisations with their own Xenibase project")
	}
	return &datatables.Service{Pool: e.pool, Vault: e.vault, Egress: &egress.Guard{Logger: e.log}, Logger: e.log, Platform: e.cfg.Xenibase, ConnectorURL: e.cfg.Connectors.XenibaseURL}
}

func newEngine(ctx context.Context, cfg config, log *slog.Logger) (*engine, error) {
	kms, err := cfg.kms()
	if err != nil {
		return nil, err
	}
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return nil, err
	}
	reg := connector.NewRegistry()
	// The storefront platform connector's actions are bound to the orders
	// once the vault exists (below).
	orders := &sfconn.Late{}
	riderOps := &ridersconn.Late{}
	stockOps := &stockconn.Late{}
	formOps := &formconn.Late{}
	emailOps := &emailconn.Late{}
	tell := &notify.Late{}
	invoiceOps := &invconn.Late{}
	linkOps := &linkconn.Late{}
	appOps := &appconn.Late{}
	schoolOps := &schconn.Late{}
	payOps := &payconn.Late{}
	copts := cfg.Connectors
	copts.Invoices = invoiceOps
	copts.Schools = schoolOps
	copts.Storefront = orders
	copts.Riders = riderOps
	// The order desk (E-commerce): who holds an order, kept in the database.
	copts.Desk = &desk.Desk{Pool: pool}
	bills := &links.Payments{Pool: pool}
	copts.Bills = bills
	copts.Payments = payOps
	copts.Link = linkOps
	copts.App = appOps
	copts.Stock = stockOps
	copts.Forms = formOps
	copts.Email = emailOps
	copts.Notify = tell
	if err := builtin.Register(reg, copts); err != nil {
		pool.Close()
		return nil, err
	}
	wrt, err := wasmconn.New(ctx, wasmconn.Limits{})
	if err != nil {
		pool.Close()
		return nil, err
	}
	small := cfg
	small.PoolSize = 2
	srcPool, err := openPool(ctx, small)
	if err != nil {
		pool.Close()
		return nil, err
	}
	src := &wasmconn.Source{Pool: srcPool, Runtime: wrt, Logger: log}
	reg.SetTenantSource(src.Connectors)
	reg.SetVersionSource(src.Version)
	vault := &secrets.Vault{Pool: pool, KMS: kms, RootKey: cfg.KMSKey,
		BYOK:         &byok.Factory{Guard: &egress.Guard{Logger: log}, AllowPrivate: cfg.Keys.AllowPrivate},
		BYOKCacheTTL: cfg.Keys.CacheTTL, DestroyAfter: cfg.Keys.DestroyAfter,
		Platform: secrets.PlatformClients{"iswallet": cfg.ISWallet.credentials()}}
	off := &switches.Watch{Pool: pool, Log: log}
	egress.SetStops(off.Purpose)
	e := &engine{switches: off, content: &content.Watch{Pool: pool, Log: log}, channels: &channelwatch.Recorder{Pool: pool, Log: log}, calls: &stuckwatch.Recorder{Pool: pool, Log: log}, costs: &costs.Recorder{Pool: pool, Log: log, Off: off.AI}, cfg: cfg, log: log, pool: pool, registry: reg, vault: vault, connectors: src, linkOps: linkOps, appOps: appOps,
		store: &runtime.Store{Pool: pool, Registry: reg, PII: vault, Defaults: &cfg.Limits, Billing: cfg.Billing.On, MoneyLog: &moneylog.Log{Pool: pool, PII: vault}, PayoutSent: bills, HooksURL: cfg.HooksURL,
			WakeInterval: cfg.Wake.Interval, WakeInTx: cfg.Wake.InTx}}
	// A business's saved things its workflows read, at each run's start
	// (saved objects S3).
	e.store.Saved = api.SavedResolver(e.store)
	e.stock = &stock.Stock{Pool: pool, Catalogue: &storefront.XenibaseCatalogue{Pool: pool, Registry: reg, Vault: vault, Guard: &egress.Guard{Logger: log}},
		MoneyLog: &moneylog.Log{Pool: pool, PII: vault}}
	stockOps.Set(e.stock)
	if e.orders, err = storefrontOrders(cfg, e, log); err != nil {
		pool.Close()
		return nil, err
	}
	if e.orders != nil {
		orders.Set(e.orders)
	}
	if e.forms, err = formsService(cfg, e, log); err != nil {
		pool.Close()
		return nil, err
	}
	if e.forms != nil {
		formOps.Set(e.forms)
		if e.orders != nil {
			// An order sent forgets, or marks came back, a form its buyer
			// left half-filled (forms-that-sell §6.1).
			e.orders.FormSent = e.forms.OrderSent
		}
	}
	if e.email, err = emailService(cfg, e, log); err != nil {
		pool.Close()
		return nil, err
	}
	if e.email != nil {
		emailOps.Set(e.email)
	}
	if cfg.Push.Enabled() || cfg.FCM != nil {
		e.push = &push.Sender{Config: cfg.Push, FCM: cfg.FCM, Guard: &egress.Guard{Logger: log}}
	}
	if cfg.WhatsApp != nil {
		// The templates' url buttons open the web app and the form host
		// (docs/whatsapp.md#templates).
		cfg.WhatsApp.Hosts = whatsappHosts(cfg)
		e.wa = whatsapp.New(pool, *cfg.WhatsApp, &egress.Guard{Logger: log}, log)
		e.wa.Client.Refused = func(ctx context.Context, err error) { e.channels.Sent(ctx, channelwatch.WhatsApp, err) }
		// Tenants' own numbers (credentials in their vaults) and template
		// cost accounting against their plans (spec 11.4, 16).
		e.wa.Secrets = vault
		e.wa.Costs = e.costs
		e.wa.Meter = &whatsapp.UsageMeter{Pool: pool, Allowance: func(ctx context.Context, t uuid.UUID) (int64, error) {
			l, err := e.store.LimitsFor(ctx, t)
			return l.WhatsAppTemplatesMonthly, err
		}}
	}
	if e.forms != nil && e.wa != nil {
		// Follow-ups of forms left half-filled go by text, email or
		// WhatsApp: on WhatsApp by the built-in template from a business's
		// own number, where its account holds it approved and the owner
		// lets them (forms-that-sell L4); nothing here switches it.
		e.forms.FollowupChat = api.WAFollowups(e.wa)
	}
	if cfg.Telegram != nil {
		e.tg = telegram.New(pool, *cfg.Telegram, &egress.Guard{Logger: log}, log)
		e.tg.Client.Went = func(ctx context.Context, err error) { e.channels.Sent(ctx, channelwatch.Telegram, err) }
	}
	// Tell me: on the chat channels this deployment runs, else by email.
	// Saved files a message sends get a short link, made when it sends.
	n := &notify.Notifier{Pool: pool, Files: api.SavedFileLinks{Pool: pool, BaseURL: cfg.PublicURL}}
	if e.wa != nil {
		n.Chat = append(n.Chat, "whatsapp")
	}
	if e.tg != nil {
		n.Chat = append(n.Chat, "telegram")
	}
	if len(cfg.Messages.HashKey) == 32 {
		e.messages = &sender.Queue{Vault: vault, HashKey: cfg.Messages.HashKey, Countries: cfg.Messages.Countries, Allowance: e.smsAllowance}
		e.reach = &reach.Book{Pool: pool, Vault: vault, HashKey: cfg.Messages.HashKey, Countries: cfg.Messages.Countries}
		n.Messages, n.Reach = e.messages, e.reach
	}
	tell.Set(n)
	// Riders (dispatch D1): people outside the business, reached as its
	// contacts are; the tap-in link goes by SMS to the form host's page.
	if e.reach != nil {
		e.riders = &riders.Riders{Pool: pool, Vault: vault, Book: e.reach}
		if e.messages != nil {
			e.riders.Messages = e.messages
		}
		if e.forms != nil && e.forms.FormHost != "" {
			e.riders.PageBase = "https://" + e.forms.FormHost
		}
		riderOps.Set(e.riders)
	}
	// Suppliers and purchase orders (stock K3): reached as riders are,
	// their orders sent in chat with Confirm and Change.
	if e.reach != nil {
		e.purchases = &stock.Purchases{Pool: pool, Vault: vault, Book: e.reach, Chat: n.Chat, Stock: e.stock}
		if e.messages != nil {
			e.purchases.Messages = e.messages
		}
		if e.forms != nil && e.forms.FormHost != "" {
			e.purchases.PageBase = "https://" + e.forms.FormHost
		}
		stockOps.SetBuyer(e.purchases)
	}
	// Their deliveries (dispatch D2 to D5): offers, the rider's taps, the
	// door payment, told to the order's run.
	if e.riders != nil && e.orders != nil {
		e.dispatch = &dispatch.Dispatch{Pool: pool, Vault: vault, Riders: e.riders, Orders: e.orders, Chat: n.Chat,
			MoneyLog: &moneylog.Log{Pool: pool, PII: vault}, Delivered: dispatch.TellRun(e.store), StatusLink: e.orders.StatusLink,
			Logger: log.With("component", "dispatch")}
		e.orders.AfterPaid = e.dispatch.OrderPaid
		riderOps.SetDispatch(e.dispatch)
	}
	// Invoices (decision 0045): their pages are on the form host.
	e.invoices = &invoicing.Invoices{Pool: pool, Vault: vault, MoneyLog: &moneylog.Log{Pool: pool, PII: vault}, Messages: e.messages, Signal: e.store.DeliverSignalOnce, Start: e.store.Start, Logger: log.With("component", "invoices")}
	// A customer who asked for the business's updates on a chat app gets
	// its invoices there too, with their buttons (decision 0045 point 7).
	e.invoices.Reach, e.invoices.Chat = e.reach, n.Chat
	if h := formHost(cfg); h != "" {
		e.invoices.PageBase = "https://" + h
	}
	// Paying them (T4): accounts and links from the business's own
	// payments connection, its prod credentials.
	e.invoices.Rails = &invoicing.RegistryRails{Pool: pool, Registry: reg, Vault: vault, Guard: &egress.Guard{Logger: log, Loopback: connectorLoopback(reg, log)}}
	invoiceOps.Set(invoicing.Service{Invoices: e.invoices})
	// Payments' own records, for the pay-person workflow and a workflow's
	// payments@1 prepare (P1), with the accounts people are paid from.
	payOps.Set(api.PaymentsOps(e.store, e.invoices, reg, vault, e.orders))
	wireOrderTransfers(e.invoices, e.orders)
	// An order from a linked business to be paid now moves with its
	// invoice's payment (business links).
	api.WirePayNow(e.invoices, e.orders, vault)
	// A booking confirmed by itself is told to those who handle orders.
	api.TellBookings(e.orders)
	// The Schools area's record (decision 0046), read by schools@1. Every
	// payment part counted towards a school's invoice gets a receipt, and
	// one undone has it voided (B5).
	if len(cfg.Public.Key) > 0 {
		if e.schoolInboxKey, err = storefront.InboxKey(cfg.Public.Key); err != nil {
			return nil, err
		}
		if e.schoolCardKey, err = schools.CardKey(cfg.Public.Key); err != nil {
			return nil, err
		}
	}
	schoolOps.Set(schools.Service{Schools: e.schools()})
	schools.WireReceipts(e.invoices, e.schools())
	return e, nil
}

// schools is the Schools area's record (decision 0046).
func (e *engine) schools() *schools.Schools {
	s := &schools.Schools{Pool: e.pool, Vault: e.vault, Invoices: e.invoices, InboxKey: e.schoolInboxKey, CardKey: e.schoolCardKey, Logger: e.log.With("component", "schools")}
	if e.store != nil {
		// The school's voice minutes go on each family link, for the
		// page's Ask by voice (docs/spec/voice.md §36).
		s.VoiceMinutes = func(ctx context.Context, tenant uuid.UUID) (int, error) {
			l, err := e.store.LimitsFor(ctx, tenant)
			return l.VoiceMinutesMonthly, err
		}
	}
	if e.invoices != nil {
		// Students' account numbers are issued on the same rails as
		// invoices' payments (the vault's credentials, the egress guard).
		s.Rails, _ = e.invoices.Rails.(invoicing.CapabilityRails)
	}
	return s
}

// moneyLog is the money log's writer (decision 0045).
func (e *engine) moneyLog() *moneylog.Log {
	return &moneylog.Log{Pool: e.pool, PII: e.vault}
}

// connectorLoopback lets a connector the operator pointed at a loopback
// address (TASKIEM_TERMII_URL=http://127.0.0.1:12727, a fake provider for
// browser tests) reach that address and port, and nothing else private.
// Only an IP literal counts: a name resolving to loopback is refused as
// ever.
func connectorLoopback(reg *connector.Registry, log *slog.Logger) map[string]string {
	var out map[string]string
	for _, c := range reg.List() {
		// The base URL and the modes' addresses (TASKIEM_ISWALLET_TEST_URL
		// at a local fake): each loopback port a connector points at.
		var ports []string
		for _, raw := range append([]string{c.Manifest.BaseURL}, modeURLs(c.Manifest)...) {
			u, err := url.Parse(raw)
			if err != nil {
				continue
			}
			if ip, err := netip.ParseAddr(u.Hostname()); err != nil || !ip.IsLoopback() {
				continue
			}
			port := u.Port()
			if port == "" {
				port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
			}
			if !slices.Contains(ports, port) {
				ports = append(ports, port)
				log.Warn("a connector points at this machine: for tests only", "connector", c.Manifest.ID, "url", u.String())
			}
		}
		if len(ports) == 0 {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out["connector:"+c.Manifest.ID] = strings.Join(ports, ",")
	}
	return out
}

func modeURLs(m *connector.Manifest) []string {
	var out []string
	for _, h := range m.Auth.HostModes {
		out = append(out, h.BaseURL)
	}
	return out
}

func (e *engine) hooks() *ingest.Handler {
	return &ingest.Handler{Store: e.store, Secrets: e.vault, Connections: e.vault, Registry: e.registry, Logger: e.log, MoneyLog: e.moneyLog(),
		Egress: &egress.Guard{Logger: e.log}, Apps: platformApps(e.registry),
		Platform: map[string]ingest.Platform{"iswallet": {WebhookSecrets: e.cfg.ISWallet.WebhookSecrets}},
		// company.disconnected ends a Payrolla connection made in one step
		// (P4b-1); employee events tell the right people (P4b-2).
		Heard: api.HeardAll(api.PayrollaHeard(e.pool, e.vault, e.log),
			api.PayrollaTeamHeard(e.pool, e.vault, e.registry, &egress.Guard{Logger: e.log}, e.log).Heard)}
}

// platformClient is Taskiem's own client at a provider (decision 0052),
// by mode (live, test): its API key, and the signing secret of the
// subscription `taskiem iswallet subscribe` made for the mode.
type platformClient struct {
	Keys           map[string]string
	WebhookSecrets map[string]string
	// PayoutFeeKobo is the room a sweep to the bank leaves for the
	// payout's fee (TASKIEM_<NAME>_PAYOUT_FEE_KOBO; 0: the default).
	PayoutFeeKobo int64
}

// platformClientFrom reads TASKIEM_<NAME>_CLIENT_KEY and _WEBHOOK_SECRET
// (live), TASKIEM_<NAME>_TEST_CLIENT_KEY and _TEST_WEBHOOK_SECRET, and
// TASKIEM_<NAME>_PAYOUT_FEE_KOBO.
func platformClientFrom(name string) platformClient {
	p := platformClient{Keys: map[string]string{}, WebhookSecrets: map[string]string{}}
	if n, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("TASKIEM_"+name+"_PAYOUT_FEE_KOBO")), 10, 64); err == nil && n >= 0 {
		p.PayoutFeeKobo = n
	}
	for mode, infix := range map[string]string{"live": "", "test": "_TEST"} {
		if k := strings.TrimSpace(os.Getenv("TASKIEM_" + name + infix + "_CLIENT_KEY")); k != "" {
			p.Keys[mode] = k
		}
		if s := strings.TrimSpace(os.Getenv("TASKIEM_" + name + infix + "_WEBHOOK_SECRET")); s != "" {
			p.WebhookSecrets[mode] = s
		}
	}
	return p
}

// credentials are what a connection under the client is handed for each
// mode: the key, as a shared client's, so its connector keeps to the
// connection's own wallet (decision 0031).
func (p platformClient) credentials() map[string]map[string]string {
	out := map[string]map[string]string{}
	for mode, k := range p.Keys {
		out[mode] = map[string]string{"api_key": k, "shared_client": "true"}
	}
	return out
}

// platformApps reads the secrets of Taskiem's platform apps whose
// connectors have app-delivered triggers (decision 0051):
// TASKIEM_OAUTH_<CLIENT>_WEBHOOK_SECRET, the secret the provider signs
// with, and _VERIFY_TOKEN for an endpoint check (Meta's). An app without
// a webhook secret takes no deliveries: its URL answers 404.
func platformApps(reg *connector.Registry) map[string]ingest.App {
	out := map[string]ingest.App{}
	for _, c := range reg.List() {
		for _, t := range c.Manifest.Triggers {
			if !t.AppDelivered() {
				continue
			}
			// Each mode's own app too (Intuit's development app signs the
			// sandbox companies' notifications: rule 20).
			for _, client := range c.Manifest.Clients() {
				key := "TASKIEM_OAUTH_" + strings.ToUpper(client)
				if s := strings.TrimSpace(os.Getenv(key + "_WEBHOOK_SECRET")); s != "" {
					out[client] = ingest.App{WebhookSecret: s, VerifyToken: strings.TrimSpace(os.Getenv(key + "_VERIFY_TOKEN"))}
				}
			}
		}
	}
	return out
}

// remote keeps providers' subscriptions for remotely registered triggers
// in step with deployments (decision 0021).
func (e *engine) remote() *remote.Reconciler {
	return &remote.Reconciler{Pool: e.pool, Vault: e.vault, Registry: e.registry, Egress: &egress.Guard{Logger: e.log},
		HooksURL: e.cfg.HooksURL, Logger: e.log}
}

// aiSettings is AI building's model and limits (TASKIEM_AI_*), or nil when
// no model is configured. Tenants' monthly AI budgets apply wherever it is
// used (docs/ai.md).
func aiSettings(c ai.Config, used *costs.Recorder) (*api.AISettings, error) {
	prov, err := ai.New(c)
	if err != nil || prov == nil {
		return nil, err
	}
	out := &api.AISettings{Provider: costs.WatchAI(prov, used), Effort: c.Effort, MaxTokens: c.MaxTokens, Config: c}
	if c.ModerationModel != "" && c.ModerationModel != c.Model {
		m := c
		m.Model = c.ModerationModel
		second, err := ai.New(m)
		if err != nil {
			return nil, err
		}
		out.Moderation = costs.WatchAI(second, used)
	}
	return out, nil
}

// edgeServer is the edge role's server: git pushes, and WhatsApp and USSD
// callbacks. Building over WhatsApp uses the same model, effort, answer
// size and budgets as the api role.
func edgeServer(e *engine, cfg config, log *slog.Logger) (*api.Server, error) {
	srv := &api.Server{Store: e.store, Vault: e.vault, Registry: e.registry, Logger: log, WhatsApp: e.wa, PublicURL: cfg.PublicURL, TrustProxy: cfg.TrustProxy,
		Invoices: e.invoices} // invoices from chat, and their customers' buttons
	e.chat(srv)
	var err error
	if srv.AI, err = aiSettings(cfg.AI, e.costs); err != nil {
		return nil, err
	}
	if srv.Languages, srv.Voice, err = channelLanguages(cfg.Languages, cfg.AI, e.costs, log); err != nil {
		return nil, err
	}
	return srv, nil
}

// serve runs one role, or all of them in one process, until ctx ends.
func serve(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	role := fs.String("role", env("TASKIEM_ROLE", "all"), "api, edge, orchestrator, scheduler, worker, public, mail, or all")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !roles[*role] {
		return fmt.Errorf("serve: unknown role %q", *role)
	}
	var cfg config
	var err error
	if *role == "public" || *role == "mail" {
		// The public host and the mail role run on their own database
		// login and nothing else of the platform's configuration
		// (public.go, mail.go).
		cfg, err = loadPublicConfig()
	} else {
		cfg, err = loadConfig()
	}
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{ReplaceAttr: redactAttr})).With("role", *role, "version", version)
	slog.SetDefault(log)
	if err := configureEgress(log); err != nil { // TASKIEM_EGRESS_PROXY (hardening.go)
		return fmt.Errorf("serve: %w", err)
	}
	shutdownTracing, err := telemetry.Setup(ctx, "taskiem", version)
	if err != nil {
		return err
	}
	defer func() { _ = shutdownTracing(context.Background()) }()
	if *role == "public" {
		// The public host needs nothing of the engine, and must not hold a
		// pool as taskiem_app: it connects as taskiem_public alone.
		return servePublic(ctx, cfg, log)
	}
	if *role == "mail" {
		return serveMail(ctx, cfg, log)
	}
	e, err := newEngine(ctx, cfg, log)
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	defer e.pool.Close()
	defer e.connectors.Pool.Close()
	defer e.costs.Flush()
	for _, w := range dsnWarnings("TASKIEM_DATABASE_URL", cfg.DSN) {
		log.Warn(w)
	}
	if hooksShareConsole(cfg.PublicURL, cfg.HooksURL) {
		log.Warn("webhooks are served from the same host as the console: workflows choose what /hooks answers, so in production give it a host of its own (TASKIEM_HOOKS_URL, docs/operations.md#webhooks)",
			"public_url", cfg.PublicURL, "hooks_url", cfg.HooksURL)
	}
	db.RetryWindow = cfg.Cloud.RetryWindow

	is := func(r string) bool { return *role == r || *role == "all" }
	runCtx, stopRun, draining := drainOnShutdown(ctx, cfg, log)
	defer stopRun()
	var readyNotes []string
	if off := cfg.anchoringOff(); off != "" && is("scheduler") {
		readyNotes = append(readyNotes, off)
	}
	ready := readiness(draining, e.pool, readyNotes...)
	alerter, err := cfg.alerter(e, log)
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	bill, err := e.billingService(ctx, alerter)
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	off, err := holidays.Parse(env("TASKIEM_PUBLIC_HOLIDAYS", ""))
	if err != nil {
		return fmt.Errorf("TASKIEM_PUBLIC_HOLIDAYS: %w", err)
	}
	holidays.SetServer(off)
	// What staff set for everyone, before anything is said or offered.
	if err := e.content.Look(ctx); err != nil {
		log.Warn("reading what staff set for everyone; it is tried again", "err", err)
	}
	tasks := []func(context.Context) error{e.content.Run}
	if is("api") && cfg.Cloud.ReadDSN != "" {
		// Run lists and dashboards read from the replica while it keeps
		// up (decision 0024).
		replica, err := openReplica(ctx, cfg, e.pool, log)
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		defer replica.Pool.Close()
		e.store.Read = replica
		tasks = append(tasks, replica.Run)
	}
	if is("api") {
		// Checking a key before it is saved calls the connector as a run
		// would, so it reaches the same test fakes.
		srv := &api.Server{Store: e.store, Vault: e.vault, Registry: e.registry, Connectors: e.connectors, Logger: log,
			AllowSignup: cfg.Signup, AppMinVersion: cfg.AppMinVersion, SupportEmail: cfg.SupportEmail, SecureCookies: cfg.SecureCookies, TrustProxy: cfg.TrustProxy,
			Egress: &egress.Guard{Logger: log, Loopback: connectorLoopback(e.registry, log)}, ReceivePayoutFeeKobo: cfg.ISWallet.PayoutFeeKobo}
		if signer, _ := cfg.anchorSigner(); signer != nil {
			srv.AnchorKey = signer.PublicKey()
		}
		srv.RetiredAnchorKeys, _ = audit.ParsePublicKeys(cfg.AnchorPublicKeys)
		rp, err := cfg.relyingParty()
		if err != nil {
			return err
		}
		srv.WebAuthn, srv.RequireAdminPasskeys = rp, cfg.RequireAdminPasskeys && rp.RPID != ""
		srv.AppLinks = cfg.AppLinks
		srv.PublicURL = cfg.PublicURL
		srv.HooksURL = cfg.HooksURL
		if srv.OAuthClients, err = oauthClients(e.registry, log); err != nil {
			return err
		}
		srv.Remote = e.remote()
		srv.Alerts = alerter
		// Catalogue submissions are checked in a sandbox of their own,
		// started per submission (docs/connector-submissions.md).
		srv.Catalogue = &catalogue.Checker{}
		srv.LoginBurst = cfg.LoginBurst
		if err := harden(srv, cfg.PublicURL); err != nil { // HSTS, tenant code limits (hardening.go)
			return err
		}
		srv.SignupPerAddress, srv.SignupBlockedDomains, srv.DocsURL = cfg.SignupPerAddress, cfg.SignupBlockedDomains, cfg.DocsURL
		srv.ChatSignup, srv.Terms, srv.BindingDormantDays, srv.ChatHistoryDays = cfg.ChatSignup, cfg.Terms, cfg.BindingDormantDays, cfg.ChatHistoryDays
		if len(cfg.ChatSignup.Channels) > 0 {
			log.Info("sign-up from chat on", "channels", strings.Join(cfg.ChatSignup.Channels, ","), "terms", cfg.Terms.Version, "privacy", cfg.Terms.PrivacyVersion)
		}
		if srv.AI, err = aiSettings(cfg.AI, e.costs); err != nil {
			return err
		} else if srv.AI != nil {
			log.Info("AI building on", "provider", srv.AI.Provider.Name(), "model", srv.AI.Provider.Model())
			// Self-repair works its queue where a model is configured (docs/ai.md).
			tasks = append(tasks, func(ctx context.Context) error { srv.RunRepairs(ctx, 5*time.Second); return nil })
		}
		// Checking a Python step compiles CPython first (seconds): do it now.
		go func() { _ = sandbox.InitPython() }()
		srv.Done = runCtx.Done()
		srv.Draining = draining.Load
		if cfg.Status.Page || len(cfg.Status.Tokens) > 0 {
			srv.Status = &api.StatusSettings{Tokens: cfg.Status.Tokens}
			if cfg.Status.Page {
				srv.Status.Page = &status.Handler{Pool: e.pool, PublicURL: cfg.PublicURL, Logger: log, Options: status.Options{Canary: cfg.Status.Canary}}
			}
		}
		if srv.Ops, err = opsSettings(); err != nil { // the operator console (operatorscmd.go)
			return err
		}
		if *role == "all" {
			srv.Ingest = e.hooks() // one listener for a small install
		}
		if cfg.WebDir != "" {
			srv.Static = api.SPA(cfg.WebDir)
			// The embedded builder's bundle (pnpm build writes it there).
			srv.EmbedDir = cfg.WebDir + "/embed/v1"
		}
		srv.WhatsApp = e.wa
		e.chat(srv)
		if e.tg != nil {
			tasks = append(tasks, func(ctx context.Context) error { setTelegramWebhook(ctx, e.tg, cfg.PublicURL, log); return nil })
		}
		tasks = append(tasks, e.reachTargets)
		if srv.Languages, srv.Voice, err = channelLanguages(cfg.Languages, cfg.AI, e.costs, log); err != nil {
			return err
		}
		srv.Billing = bill
		srv.Tables = e.tables()
		// When the speech model ends, for staff (Connected services).
		if v := srv.Voice; v == nil {
			stuckwatch.Gone(ctx, e.pool, log, stuckwatch.SpeechModel)
		} else {
			stuckwatch.Checked(ctx, e.pool, log, stuckwatch.SpeechModel, nil, v.Ends, strings.TrimSpace(v.Provider.Name()+" "+v.Model))
		}
		srv.PublicHosts = cfg.Public.Domains
		srv.OwnSites = cfg.Public.OwnSites
		srv.DomainTarget = storefront.DomainTarget{CNAME: cfg.Public.CNAME, Addresses: cfg.Public.Addresses}
		// Storefront photos in tenants' Xenibase storage (docs/media.md).
		srv.Orders = e.orders
		if e.orders != nil {
			// A linked business's order tells its buyer in the buyer's own
			// Taskiem (business links).
			e.orders.TradeNotify = srv.TradeNotify
			// An order confirmed from a customer's message tells them in
			// their WhatsApp thread (chat-five-more-flows.md, phase 2).
			e.orders.ChatNotify = srv.ChatNotify
			// An order that closed owing money back tells the business at
			// once (busy-day.md).
			e.orders.RefundDue = srv.OrderRefundDue
		}
		if e.invoices != nil {
			// A linked business's terms set its invoices' due dates, and a
			// reminder reaches it in its own business (business links L5).
			e.invoices.DueFor, e.invoices.Reminded = srv.InvoiceDueFor, srv.InvoiceReminded
			// A customer who could not pay online tells the business to connect payments.
			e.invoices.PayUnavailable = srv.InvoicePayUnavailable
		}
		srv.Forms = e.forms
		if e.forms != nil {
			srv.ReachHost = e.forms.FormHost
		}
		srv.Email = e.email
		srv.Invoices = e.invoices
		// What school families send from their pages is taken from the
		// inbox with the public host's key (docs/schools.md#the-family-page).
		srv.SchoolInboxKey = e.schoolInboxKey
		// Account numbers asked for with an invoice's chat buttons are
		// answered in the chat.
		e.invoices.Answered = srv.InvoiceAnswered
		// An invoice to another business's own number offers it a link
		// the first time (business links).
		e.invoices.LinkOffer = srv.LinkOfferLine
		srv.MailDomain = cfg.Mail.Domain
		if e.email != nil {
			tasks = append(tasks, func(ctx context.Context) error { e.email.Run(ctx, emailDrainInterval); return nil })
		}
		srv.Media = &media.Service{Credentials: srv.Tables.Credentials, Guard: &egress.Guard{Logger: log}, Logger: log}
		if addr := strings.TrimSpace(os.Getenv("TASKIEM_CLAMD_ADDR")); addr != "" {
			// Files sent in conversations are scanned as hosted forms' are;
			// without a scanner they are refused (business links §13).
			srv.Media.Scanner = &forms.ClamdScanner{Addr: addr}
		}
		srv.SiteProver = &embedsites.Prover{LookupTXT: api.LookupTXT, Guard: &egress.Guard{Logger: log}}
		e.linkOps.Set(srv)
		e.appOps.Set(srv)
		tasks = append(tasks, httpTask("api", cfg.Listen, srv.Handler(), log), srv.RunGitSyncs, srv.RunWhatsApp, srv.RunUSSD, srv.RunStorefronts, srv.RunStorefrontOrders, srv.RunForms, srv.RunInvoices, srv.RunCustomerChats, srv.RunDiscover, srv.RunSafety, srv.RunStaffRequests)
		if e.wa != nil {
			// Template statuses from Meta, at start and hourly (docs/whatsapp.md#templates).
			tasks = append(tasks, func(ctx context.Context) error { e.wa.RunTemplatePolls(ctx, time.Hour); return nil })
		}
		// Whether WhatsApp, texts, email and the others answer (channels.go).
		checks, err := e.channelChecks(log)
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		tasks = append(tasks, func(ctx context.Context) error { e.channels.Run(ctx, checks); return nil })
		// SMS and email to people outside a tenant (messages.go).
		if w := cfg.senderWorker(e, alerter.Mailer, log); w != nil {
			tasks = append(tasks, w.Run)
		}
	}
	if *role == "edge" {
		mux := http.NewServeMux()
		mux.Handle("/hooks/", http.StripPrefix("/hooks", e.hooks()))
		git, err := edgeServer(e, cfg, log)
		if err != nil {
			return err
		}
		mux.Handle("/git-hooks/", http.StripPrefix("/git-hooks", git.GitHooks()))
		if e.wa != nil {
			// The platform number's webhook (docs/whatsapp.md), apart from
			// tenants' connector triggers under /hooks.
			wa := http.StripPrefix("/channels/whatsapp", git.WhatsAppHooks())
			mux.Handle("/channels/whatsapp", wa)
			mux.Handle("/channels/whatsapp/", wa)
		}
		if e.tg != nil {
			// The platform bot's webhook (docs/telegram.md).
			mux.HandleFunc("/channels/telegram", git.TelegramHooks().ServeHTTP)
		}
		if git.Slack != nil {
			// Taskiem's Slack app's clicks: approvals here, the rest on to
			// /hooks/apps/slack@1/interactions (docs/integrations/slack.md).
			git.Ingest = e.hooks()
			mux.HandleFunc("/channels/slack/interactions", git.SlackHooks().ServeHTTP)
			// Its events: DMs to the bot here, the rest on to
			// /hooks/apps/slack@1/events (docs/spec/chat-way-in.md 8).
			mux.HandleFunc("/channels/slack/events", git.SlackEvents().ServeHTTP)
		}
		// USSD aggregators' callbacks: the fast path (docs/ussd.md).
		mux.Handle("/channels/ussd/", http.StripPrefix("/channels/ussd", git.USSDHooks()))
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
		mux.HandleFunc("/readyz", ready)
		tasks = append(tasks, httpTask("edge", cfg.EdgeListen, httpsec.Headers(mux), log))
	}
	var pub *publicweb.Server
	if *role == "all" && cfg.Public.Enabled {
		var task func(context.Context) error
		var pubPool *pgxpool.Pool
		if pub, task, pubPool, err = publicTask(ctx, cfg, log); err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		defer pubPool.Close()
		tasks = append(tasks, task)
	}
	if *role == "all" && cfg.Mail.Enabled {
		task, mailPool, err := mailTask(ctx, cfg, log)
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		defer mailPool.Close()
		tasks = append(tasks, task)
	}
	if is("scheduler") {
		s := &runtime.Scheduler{Store: e.store, Logger: log}
		if s.Archiver, err = archiver(os.Getenv, log); err != nil { // archive.go
			return fmt.Errorf("serve: %w", err)
		}
		cron := &ingest.Cron{Store: e.store, Logger: log}
		// Hourly digests of secret reads into each tenant's audit chain,
		// and their retention.
		digests := &secrets.ReadDigester{Pool: e.pool, Logger: log}
		// Partner webhooks: sub-tenants' run outcomes, publishes and usage.
		hooks := &embed.Webhooks{Pool: e.pool, Secrets: e.vault, Limits: e.store.LimitsFor, Egress: &egress.Guard{Logger: log}, Logger: log}
		// Billing: periods, dunning, payment reconciliation, usage snapshots.
		// Verified custom domains are re-verified (docs/embedding.md).
		domains := &embed.DomainChecker{Pool: e.pool, Logger: log}
		// Websites allowed to embed storefronts and forms, proven again
		// every few hours (docs/embed-sites.md).
		sites := &embedsites.Checker{Pool: e.pool, Prover: &embedsites.Prover{Guard: &egress.Guard{Logger: log}}, PublicURL: cfg.PublicURL, Logger: log}
		// Storefronts' own domains, proven again the same way
		// (docs/storefronts.md#your-own-domain).
		sfDomains := &storefront.DomainChecker{Pool: e.pool, Prover: &embedsites.Prover{}, PublicURL: cfg.PublicURL, Logger: log}
		// Tenant keys: customer key health, re-wrapping after rotations,
		// and resuming steps parked while a key was unavailable (docs/byok.md).
		keys := &secrets.KeyJob{Vault: e.vault, Interval: cfg.Keys.CheckInterval, Resume: e.store.ResumeKeyParked, Logger: log,
			Unavailable: func(_ uuid.UUID, h secrets.Health) {
				by := "platform"
				if h.Customer {
					by = "customer"
				}
				telemetry.KeyChecksFailed.WithLabelValues(by).Inc()
			}}
		// Data tables: the data_tables connections' tokens, renewed before
		// they expire (docs/data-tables.md#token-renewal).
		// Connector events without a webhook: Taskiem asks the provider
		// (Paystack) itself for businesses that never set one up.
		poller := &ingest.Poller{Store: e.store, Registry: e.registry, Connections: e.vault, Hooks: e.hooks(), MoneyLog: true, Egress: &egress.Guard{Logger: log}, Logger: log, Calls: e.calls, Switches: e.switches}
		// Pages closed for the day open again the next morning.
		reopener := &storefront.Reopener{Pool: e.pool, Logger: log}
		// The money log, copied to each business's kept money_log table.
		mirror := &moneylog.Mirror{Log: e.moneyLog(), Tables: e.tables(), Logger: log.With("component", "moneylog"),
			Rows: &moneylog.XenibaseRows{Registry: e.registry, Vault: e.vault, Guard: &egress.Guard{Logger: log}}}
		// Stock movements and stock items copied to the kept stock_movements
		// and stock_items tables, and sales matched to their money.
		stockSweep := &stock.Sweeper{Stock: e.stock, Logger: log.With("component", "stock"),
			Mirror: &stock.Mirror{Stock: e.stock, Tables: e.tables(), Logger: log.With("component", "stock"),
				Rows: &moneylog.XenibaseRows{Registry: e.registry, Vault: e.vault, Guard: &egress.Guard{Logger: log}}}}
		// The schools' students and classes, copied to their kept tables.
		schoolCopies := &schools.Mirror{Schools: e.schools(), Tables: e.tables(), Logger: log.With("component", "schools"),
			Rows: &moneylog.XenibaseRows{Registry: e.registry, Vault: e.vault, Guard: &egress.Guard{Logger: log}}}
		// Money summaries: yesterday's to owners on chat each morning,
		// last month's by email on the 1st (docs/money-reports.md).
		money := &moneydigest.Digester{Pool: e.pool, Mailer: alerter.Mailer, From: alerter.From, PublicURL: cfg.PublicURL, Schools: e.schools(),
			MonthlyMore: stock.MonthlyMore, Logger: log.With("component", "moneydigest")}
		if e.wa != nil {
			money.Channels = append(money.Channels, "whatsapp")
		}
		if e.tg != nil {
			money.Channels = append(money.Channels, "telegram")
		}
		log.Info("money summaries", "daily_chat", len(money.Channels) > 0, "monthly_email", money.Mailer != nil && money.From != "")
		// The evening sales total in chat, at each shop's closing time.
		evening := &stock.Evening{Pool: e.pool, Channels: money.Channels, Logger: log.With("component", "stock")}
		// Items low a week with nothing ordered, orders late (stock K4).
		watch := &stock.Watch{Stock: e.stock, Pool: e.pool, Logger: log.With("component", "stock")}
		// Taskiem's own totals, a row a day (docs/operator-console.md#totals).
		counter := &totals.Counter{Pool: e.pool, Logger: log.With("component", "totals")}
		// Limits staff raised until a date go back on it.
		raises := &runtime.RaiseEnder{Store: e.store, Logger: log.With("component", "limits")}
		tasks = append(tasks, counter.Run, raises.Run, s.Run, cron.Run, alerter.Run, digests.Run, hooks.Run, bill.Run, domains.Run, sites.Run, sfDomains.Run, e.remote().Run, keys.Run, e.tables().RunRenewals, poller.Run, reopener.Run, mirror.Run, schoolCopies.Run, money.Run, stockSweep.Run, evening.Run, watch.Run)
		if cfg.Canary.On() {
			// The synthetic end-to-end probe (docs/reliability.md).
			p := cfg.Canary.prober(log)
			p.Record = func(ctx context.Context, r canary.Result) error {
				// Whether the try went well is the status page's: here, that it runs.
				err := status.RecordProbe(ctx, e.pool, r.OK, r.Accept, r.Complete, r.Code())
				jobwatch.Beat(ctx, e.pool, log, jobwatch.Canary, err)
				return err
			}
			tasks = append(tasks, func(ctx context.Context) error {
				jobwatch.Began(ctx, e.pool, log, jobwatch.Canary)
				return p.Run(ctx, cfg.Canary.Interval)
			})
			log.Info("canary on", "interval", cfg.Canary.Interval.String())
		}
		if signer, _ := cfg.anchorSigner(); signer != nil && cfg.AnchorDir != "" {
			a := &audit.Anchorer{Pool: e.pool, Signer: signer, Dir: cfg.AnchorDir, Logger: log}
			tasks = append(tasks, a.Run)
		} else {
			log.Warn(cfg.anchoringOff())
		}
	}
	if *role == "orchestrator" {
		s := &runtime.Scheduler{Store: e.store, Logger: log, SweepOnly: true, Interval: 100 * time.Millisecond}
		tasks = append(tasks, s.Run)
	}
	if is("worker") {
		if !is("api") {
			// link@1's actions (business links L6) need the api's side of
			// links, stock and invoices, and app@1's that of business apps:
			// a server of the worker's own.
			ls := &api.Server{Store: e.store, Vault: e.vault, Registry: e.registry, Connectors: e.connectors, Logger: log, Invoices: e.invoices, Orders: e.orders}
			e.chat(ls)
			e.linkOps.Set(ls)
			e.appOps.Set(ls)
		}
		host, _ := os.Hostname()
		loopback := connectorLoopback(e.registry, log)
		prefix := host + "/"
		if cfg.Cloud.WorkerPool != runtime.SharedPool {
			prefix += cfg.Cloud.WorkerPool + "/"
		}
		for _, q := range cfg.Queues {
			w := &runtime.Worker{Store: e.store, Registry: e.registry, Secrets: e.vault, Connections: e.vault,
				Egress: &egress.Guard{Logger: log, Loopback: loopback}, ID: prefix + strings.TrimSpace(q) + "/" + strconv.Itoa(os.Getpid()),
				Queue: strings.TrimSpace(q), Pool: cfg.Cloud.WorkerPool, Logger: log, Accounts: payouts.Accounts{Key: cfg.Messages.HashKey},
				Drain: cfg.Shutdown.WorkerDrain, Calls: e.calls, Switches: e.switches}
			if w.Queue == "container" {
				// Container steps (spec 7.5): the sandbox runner and egress proxy.
				more, err := containerSetup(ctx, w, log)
				if err != nil {
					return fmt.Errorf("serve: container queue: %w", err)
				}
				tasks = append(tasks, more...)
			}
			if w.Queue == "ai" && cfg.AI.Provider != "" {
				// AI steps (decision 0050): the deployment's model, the
				// models steps may name, whether the plan has AI, and its
				// AI overage.
				w.AI = &runtime.AISteps{Config: cfg.AI, Costs: e.costs}
				if cfg.Billing.On {
					bill, err := e.billingService(ctx, nil)
					if err != nil {
						return fmt.Errorf("serve: ai queue: %w", err)
					}
					w.AI.Overage = bill.AIOverage
					w.AI.Plan = func(ctx context.Context, tenant uuid.UUID) (bool, error) {
						err := bill.Require(ctx, tenant, billing.FeatureAI)
						if fe := (*billing.FeatureError)(nil); errors.As(err, &fe) {
							return false, nil
						}
						return err == nil, err
					}
				}
			}
			tasks = append(tasks, w.Run)
		}
	}
	_ = prometheus.Register(telemetry.QueueCollector{Pool: e.pool}) // already registered when serve runs twice in one process (tests)
	_ = prometheus.Register(telemetry.PoolCollector{Pool: e.pool})
	_ = prometheus.Register(telemetry.PeopleStorageCollector{Pool: e.pool})
	_ = prometheus.Register(telemetry.MoneyCollector{Read: func(ctx context.Context) (map[string]int, error) { return moneywatch.Read(ctx, e.pool) }})
	_ = prometheus.Register(telemetry.JobCollector{Read: func(ctx context.Context) ([]telemetry.JobStopped, error) {
		states, err := jobwatch.States(ctx, e.pool)
		out := make([]telemetry.JobStopped, 0, len(states))
		for _, j := range states {
			if j.Off == nil {
				out = append(out, telemetry.JobStopped{Name: j.Name, Money: j.Money, Stopped: j.Stopped})
			}
		}
		return out, err
	}})
	_ = prometheus.Register(telemetry.ChannelCollector{Read: func(ctx context.Context) ([]telemetry.ChannelDown, error) {
		states, err := channelwatch.States(ctx, e.pool)
		out := make([]telemetry.ChannelDown, 0, len(states))
		for _, c := range states {
			if c.State != channelwatch.Off {
				out = append(out, telemetry.ChannelDown{Name: c.Name, Main: c.Main, Down: c.Bad(), Warns: c.Warns()})
			}
		}
		return out, err
	}})
	_ = prometheus.Register(telemetry.StuckCollector{
		Work: func(ctx context.Context) ([]telemetry.StuckWork, error) {
			counts, err := stuckwatch.Counts(ctx, e.pool)
			out := make([]telemetry.StuckWork, 0, len(counts))
			for _, c := range counts {
				out = append(out, telemetry.StuckWork{Kind: c.Name, Alarm: c.Alarm, N: c.N})
			}
			return out, err
		},
		Services: func(ctx context.Context) (map[string]bool, error) {
			list, err := stuckwatch.Services(ctx, e.pool)
			out := map[string]bool{}
			for _, x := range list {
				out[x.Connector] = x.Failing()
			}
			return out, err
		},
		Keys: func(ctx context.Context) ([]telemetry.KeyTrouble, error) {
			list, err := stuckwatch.Keys(ctx, e.pool)
			out := make([]telemetry.KeyTrouble, 0, len(list))
			for _, k := range list {
				out = append(out, telemetry.KeyTrouble{Name: k.Name, Bad: k.Bad, Warns: k.Warns})
			}
			return out, err
		}})
	// Every role serves metrics and a liveness check (/healthz) here, so
	// roles without the API can be probed too.
	metrics := http.NewServeMux()
	metrics.Handle("/metrics", promhttp.Handler())
	metrics.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	metrics.HandleFunc("/readyz", ready)
	if pub != nil {
		metrics.HandleFunc("/tls/ask", pub.TLSAsk) // the proxy's on-demand TLS check (public.go)
	}
	profiling(metrics, log) // TASKIEM_PPROF (pprof.go)
	tasks = append(tasks, httpTask("metrics", cfg.MetricsListen, metrics, log))

	return runTasks(runCtx, stopRun, tasks, log)
}

// drainOnShutdown is graceful shutdown (spec 15.4, docs/reliability.md):
// when ctx ends (SIGTERM), draining is set at once so readiness fails, the
// process keeps serving for the shutdown delay so load balancers stop
// routing to it, and only then does runCtx end, stopping servers and
// letting workers drain.
// readiness answers /readyz: 503 while draining or while the database
// does not answer a ping within 2 seconds, so load balancers stop sending
// requests that could only fail. When ready it answers "ok", then one line
// for each note: something an operator should know that does not stop the
// role serving, such as audit anchoring being off.
func readiness(draining *atomic.Bool, pool *pgxpool.Pool, notes ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if draining.Load() {
			http.Error(w, "draining", http.StatusServiceUnavailable)
			return
		}
		pctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
		for _, n := range notes {
			_, _ = w.Write([]byte("\n" + n))
		}
	}
}

// anchoringOff says why audit anchoring is off, or nothing when it is on.
// The scheduler role anchors only with both the key and the directory.
func (c config) anchoringOff() string {
	var unset []string
	if c.AnchorKey == "" {
		unset = append(unset, "TASKIEM_ANCHOR_KEY")
	}
	if c.AnchorDir == "" {
		unset = append(unset, "TASKIEM_ANCHOR_DIR")
	}
	if len(unset) == 0 {
		return ""
	}
	return "audit anchoring: off (" + strings.Join(unset, " and ") + " unset): audit chain heads are not signed or kept outside the database"
}

func drainOnShutdown(ctx context.Context, cfg config, log *slog.Logger) (context.Context, context.CancelFunc, *atomic.Bool) {
	draining := new(atomic.Bool)
	telemetry.Draining.Set(0)
	runCtx, stopRun := context.WithCancel(context.WithoutCancel(ctx))
	go func() {
		select {
		case <-ctx.Done():
		case <-runCtx.Done():
			return
		}
		draining.Store(true)
		telemetry.Draining.Set(1)
		log.Info("shutting down: not ready; draining", "delay", cfg.Shutdown.Delay.String(), "worker_drain", cfg.Shutdown.WorkerDrain.String())
		t := time.NewTimer(cfg.Shutdown.Delay)
		defer t.Stop()
		select {
		case <-t.C:
		case <-runCtx.Done():
		}
		stopRun()
	}()
	return runCtx, stopRun, draining
}

// runTasks runs every task until runCtx ends; one failing stops them all.
func runTasks(runCtx context.Context, stopRun context.CancelFunc, tasks []func(context.Context) error, log *slog.Logger) error {
	log.Info("taskiem starting")
	var wg sync.WaitGroup
	errs := make(chan error, len(tasks))
	for _, t := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := t(runCtx); err != nil {
				errs <- err
				stopRun() // one role failing stops the process; the supervisor restarts it
			}
		}()
	}
	wg.Wait()
	close(errs)
	log.Info("taskiem stopped")
	return errors.Join(collect(errs)...)
}

func collect(ch <-chan error) []error {
	var out []error
	for err := range ch {
		out = append(out, err)
	}
	return out
}

// httpTask serves h on addr until ctx ends, then shuts down gracefully.
func httpTask(name, addr string, h http.Handler, log *slog.Logger) func(context.Context) error {
	return func(ctx context.Context) error {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 120 * time.Second}
		log.Info("listening", "server", name, "addr", ln.Addr().String())
		done := make(chan error, 1)
		go func() { done <- srv.Serve(ln) }()
		select {
		case err := <-done:
			return fmt.Errorf("%s: %w", name, err)
		case <-ctx.Done():
		}
		sctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return srv.Shutdown(sctx)
	}
}

// redactAttr masks personal data in every string and error the process
// logs (spec 9.3: logs are redacted like the UI).
func redactAttr(_ []string, a slog.Attr) slog.Attr {
	switch a.Value.Kind() {
	case slog.KindString:
		a.Value = slog.StringValue(pii.Redact(a.Value.String()))
	case slog.KindAny:
		if err, ok := a.Value.Any().(error); ok {
			a.Value = slog.StringValue(pii.Redact(err.Error()))
		}
	}
	return a
}

// alerter delivers alerts; email needs TASKIEM_SMTP_URL and
// TASKIEM_ALERT_FROM.
func (c config) alerter(e *engine, log *slog.Logger) (*alerts.Alerter, error) {
	a := &alerts.Alerter{Pool: e.pool, Secrets: e.vault, Egress: &egress.Guard{Logger: log}, PublicURL: c.PublicURL, From: c.AlertFrom, Logger: log, Ended: api.MoneyRunEnded}
	// How often rules are evaluated and run outcomes told (default 30s;
	// shorter in browser tests).
	if v := os.Getenv("TASKIEM_ALERT_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Second || d > time.Hour {
			return nil, errors.New("TASKIEM_ALERT_INTERVAL must be a duration from 1s to 1h")
		}
		a.Interval = d
	}
	if e.wa != nil {
		a.WhatsApp = e.wa
	}
	if e.tg != nil {
		a.Telegram = &api.TelegramAlerts{Pool: e.pool, Telegram: e.tg}
	}
	// Slack channels made from a business's Slack connection.
	a.Slack = &api.SlackAlerts{Server: &api.Server{Store: e.store, Vault: e.vault, Registry: e.registry, Egress: &egress.Guard{Logger: log}, Logger: log}}
	if c.SMTPURL != "" {
		m, err := alerts.NewSMTPMailer(c.SMTPURL)
		if err != nil {
			return nil, err
		}
		if c.AlertFrom == "" {
			return nil, errors.New("TASKIEM_SMTP_URL is set but TASKIEM_ALERT_FROM is not")
		}
		a.Mailer = sender.WatchMail(m, e.channels)
	}
	return a, nil
}

// anchorSigner is the audit anchoring key, from TASKIEM_ANCHOR_KEY (a
// base64 32-byte Ed25519 seed); nil when unset. loadConfig refuses an
// invalid one.
func (c config) anchorSigner() (*audit.Signer, error) {
	if c.AnchorKey == "" {
		return nil, nil
	}
	seed, err := base64.StdEncoding.DecodeString(c.AnchorKey)
	if err == nil {
		var s *audit.Signer
		if s, err = audit.NewSigner(seed); err == nil {
			return s, nil
		}
	}
	return nil, fmt.Errorf("TASKIEM_ANCHOR_KEY must be 32 bytes, base64 (openssl rand -base64 32): %w", err)
}

// oauthClients reads Taskiem's registrations with the providers whose
// connectors connect by OAuth (decision 0034): TASKIEM_OAUTH_<CONNECTOR>_CLIENT_ID
// and _CLIENT_SECRET per connector id, upper-cased (TASKIEM_OAUTH_XENIBASE_CLIENT_ID
// for xenibase). A connector with neither is not linkable here, which the
// API says; one with only one of the two is a misconfiguration.
func oauthClients(reg *connector.Registry, log *slog.Logger) (map[string]api.OAuthClient, error) {
	out := map[string]api.OAuthClient{}
	for _, c := range reg.List() {
		if c.Manifest.Auth.OAuth2 == nil {
			continue
		}
		// The connector's app, and any mode's own (rule 20).
		for _, client := range c.Manifest.Clients() {
			if _, done := out[client]; done {
				continue // one app serving several connectors (decision 0051)
			}
			key := "TASKIEM_OAUTH_" + strings.ToUpper(client)
			id, secret := strings.TrimSpace(os.Getenv(key+"_CLIENT_ID")), strings.TrimSpace(os.Getenv(key+"_CLIENT_SECRET"))
			switch {
			case id == "" && secret == "":
				log.Info("oauth: no client registered; connections are made by pasting credentials", "connector", c.Manifest.ID, "env", key+"_CLIENT_ID")
			case id == "" || secret == "":
				return nil, fmt.Errorf("%s_CLIENT_ID and %s_CLIENT_SECRET must both be set, or neither", key, key)
			default:
				out[client] = api.OAuthClient{ID: id, Secret: secret}
			}
		}
	}
	return out, nil
}

// relyingParty is the passkey configuration from TASKIEM_PUBLIC_URL.
func (c config) relyingParty() (webauthn.Config, error) {
	if c.PublicURL == "" {
		return webauthn.Config{}, nil
	}
	u, err := url.Parse(c.PublicURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Hostname() != "localhost") {
		return webauthn.Config{}, fmt.Errorf("TASKIEM_PUBLIC_URL must be an https URL (or http://localhost), not %q", c.PublicURL)
	}
	rp := c.PasskeyRPID
	if rp == "" {
		rp = u.Hostname()
	}
	if u.Hostname() != rp && !strings.HasSuffix(u.Hostname(), "."+rp) {
		return webauthn.Config{}, fmt.Errorf("TASKIEM_PASSKEY_RP_ID %q must be the host of TASKIEM_PUBLIC_URL or a domain above it", rp)
	}
	// The Android app's passkeys come from its own origin; an iPhone app's
	// from the web's (its associated domain).
	origins := append([]string{u.Scheme + "://" + u.Host}, c.AppLinks.PasskeyOrigins()...)
	return webauthn.Config{RPID: rp, RPName: "Taskiem", Origins: origins}, nil
}

// chat gives a server the chat channels: the Telegram bot, and the key
// that signs approval buttons when WhatsApp is off.
func (e *engine) chat(srv *api.Server) {
	srv.Telegram = e.tg
	srv.Channels = e.channels
	srv.Costs = e.costs
	srv.Switches = e.switches
	srv.Content = e.content
	srv.Push = e.push
	if e.cfg.SlackSigningSecret != "" {
		srv.Slack = &api.SlackApp{SigningSecret: e.cfg.SlackSigningSecret}
	}
	if e.wa == nil && len(e.cfg.ChatTokenKey) > 0 {
		srv.ChatSigner = whatsapp.Signer{Key: e.cfg.ChatTokenKey}
	}
	// Updates for people outside a tenant (N11): links they send back,
	// STOP, and messages to them.
	srv.Reach, srv.Messages = e.reach, e.messages
	// Chat links, the phone index and the browser chat's SMS
	// (docs/spec/taskiem-for-everyone.md §8.2, §9, §13).
	if len(e.cfg.Messages.HashKey) == 32 {
		srv.ChatLinks = &chatlinks.Links{Pool: e.pool, Key: e.cfg.Messages.HashKey, Base: e.cfg.PublicURL}
		srv.PhoneIndex = newPhoneIndex(e.cfg, e)
		srv.PayAccounts = payouts.Accounts{Key: e.cfg.Messages.HashKey}
		// A business message on You: pushed to the person's own devices,
		// else (a person's reply only) the SMS.
		srv.Answered = &chatlinks.Tell{Pool: e.pool, Links: srv.ChatLinks, Messages: e.messages, Push: srv.PersonPusher()}
	}
	// Finding people (docs/spec/people-chatting.md §5): links, contact
	// matching and adding contacts need the same key. Joined with the
	// people chats: their blocks and accepted chats answer Blocked and
	// Chatting, and the chats ask People who may message whom and resolve
	// a person's link through it (srv.ChatPolicy and srv.PersonLinks left
	// nil: api's peopleJoin).
	srv.People = &people.People{Pool: e.pool, Base: e.cfg.PublicURL}
	if len(e.cfg.Messages.HashKey) == 32 {
		srv.People.Key = e.cfg.Messages.HashKey
	}
	peoplechats.JoinPeople(srv.People)
	srv.DiscoverAppsFrom = e.cfg.DiscoverAppsFrom
	srv.TogetherMoney = e.cfg.TogetherMoney
	srv.AppGetURL, srv.UpdateChatTemplate = e.cfg.AppGetURL, e.cfg.UpdateChatTemplate
	// A person's own sign-in code by SMS, through the same providers: no
	// tenant, no outbox (docs/spec/taskiem-for-everyone.md §5.1).
	if sms := e.watchedSMS(e.log); len(sms) > 0 {
		srv.CodeSMS = &sender.CodeSender{Providers: sms, Countries: e.cfg.Messages.Countries}
	}
	if e.cfg.Messages.PhoneCodesToChat {
		// Staging's test mode (docs/messages.md): said loudly at every start.
		srv.PhoneCodesToChat = true
		e.log.Warn("PHONE CODES TEST MODE IS ON (TASKIEM_PHONE_CODES_TO_CHAT=staging): no code goes by WhatsApp or SMS; codes go to the person's Taskiem chat, " +
			"or back in the answer for a number with no account. Testing only, never production: anyone who can open the app sees codes for new numbers.")
	}
	srv.Riders, srv.Dispatch = e.riders, e.dispatch
	if e.dispatch != nil {
		// A delivery that could not be made goes back to its sales person (the order desk).
		e.dispatch.CouldNot = srv.DeskCouldNot
	}
	srv.Stock = e.stock
	if e.purchases != nil {
		srv.Purchases = e.purchases
	}
	if e.forms != nil {
		keys := e.forms.Keys
		srv.ReachKeys = &keys
	}
}

// reachTargets records where update links point: the bot, and the
// platform number people message (TASKIEM_WHATSAPP_DISPLAY_NUMBER).
func (e *engine) reachTargets(ctx context.Context) error {
	if !e.reach.Ready() {
		return nil
	}
	var bot, number string
	if e.tg != nil {
		bot = e.tg.Config.BotUsername
	}
	if e.wa != nil {
		if number = e.wa.Config.DisplayNumber; number == "" {
			e.log.Warn("WhatsApp update links are off: set TASKIEM_WHATSAPP_DISPLAY_NUMBER to the platform number (+234…)")
		}
	}
	if err := reach.SetTargets(ctx, e.pool, bot, number); err != nil {
		e.log.Error("update links", "err", err)
	}
	return nil
}

// setTelegramWebhook points the platform bot's updates at this deployment
// (PUBLIC_URL/channels/telegram, with the webhook secret), retrying until
// Telegram accepts it: nothing to do by hand. Telegram needs https.
func setTelegramWebhook(ctx context.Context, tg *telegram.Platform, publicURL string, log *slog.Logger) {
	if !strings.HasPrefix(publicURL, "https://") {
		log.Warn("Telegram webhook not set: TASKIEM_PUBLIC_URL must be https for Telegram to deliver updates", "public_url", publicURL)
		return
	}
	url := strings.TrimRight(publicURL, "/") + "/channels/telegram"
	for wait := 5 * time.Second; ; wait = min(wait*2, 10*time.Minute) {
		err := tg.Client.SetWebhook(ctx, url, tg.Config.WebhookSecret)
		if err == nil {
			log.Info("Telegram webhook set", "url", url)
			return
		}
		log.Warn("Telegram webhook not set yet", "err", err, "retry_in", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// hooksShareConsole reports whether /hooks is reached at the same host as
// the console and the API. Answers there are made safe for browsers
// (engine/ingest), but a host of its own is the stronger wall: nothing a
// workflow answers with then shares an origin with a signed-in person. A
// machine's own address (a developer's laptop) is not worth a warning.
func hooksShareConsole(publicURL, hooksURL string) bool {
	pu, err := url.Parse(publicURL)
	if err != nil || pu.Host == "" {
		return false
	}
	hu, err := url.Parse(hooksURL)
	if err != nil || !strings.EqualFold(pu.Host, hu.Host) {
		return false
	}
	host := pu.Hostname()
	if ip := net.ParseIP(host); host == "localhost" || ip != nil && ip.IsLoopback() {
		return false
	}
	return true
}

// discoverAppsFrom is how many apps must be in Discover before it shows them
// (TASKIEM_DISCOVER_APPS_FROM); 0, or anything that is no number, is ten.
func discoverAppsFrom() int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("TASKIEM_DISCOVER_APPS_FROM")), 10, 64)
	if err != nil || n < 1 {
		return 0
	}
	return n
}

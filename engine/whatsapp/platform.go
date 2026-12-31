package whatsapp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/costs"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/lru"
)

// Window is WhatsApp's customer service window: free-form messages may be
// sent for 24 hours after a person last wrote; after that, templates only.
const Window = 24 * time.Hour

// Config is the operator's platform number (docs/whatsapp.md). The
// credentials come from the environment (the deployment's Secret), never
// from chart values or the database.
type Config struct {
	PhoneNumberID string // TASKIEM_WHATSAPP_PHONE_NUMBER_ID
	AccessToken   string // TASKIEM_WHATSAPP_ACCESS_TOKEN
	AppSecret     string // TASKIEM_WHATSAPP_APP_SECRET: verifies webhook signatures
	VerifyToken   string // TASKIEM_WHATSAPP_VERIFY_TOKEN: the subscription handshake
	TokenKey      []byte // TASKIEM_WHATSAPP_TOKEN_KEY: signs decision tokens (32 bytes, base64)
	GraphURL      string // TASKIEM_WHATSAPP_GRAPH_URL: DefaultGraphURL unless overridden (tests)
	Language      string // TASKIEM_WHATSAPP_TEMPLATE_LANGUAGE: default "en"
	// DefaultCountry is the calling code for national numbers typed with
	// a leading 0 (TASKIEM_WHATSAPP_DEFAULT_COUNTRY, default 234).
	DefaultCountry string
	// DisplayNumber is the platform number as people should save it
	// (TASKIEM_WHATSAPP_DISPLAY_NUMBER), shown on the Account page.
	DisplayNumber string
	// FlowKey decrypts requests to the Flows data endpoint
	// (TASKIEM_WHATSAPP_FLOWS_PRIVATE_KEY, PEM); nil turns Flows off and
	// inputs and step-up stay in chat and the web app.
	FlowKey *FlowKey
	// WABAID is the platform number's WhatsApp Business Account
	// (TASKIEM_WHATSAPP_WABA_ID): where its templates are submitted and
	// their statuses tracked (docs/whatsapp.md#templates). Empty: the
	// registry is off for the platform number and every template is sent,
	// Meta refusing the unapproved.
	WABAID string
	// AssumeApproved treats every template as approved without asking Meta
	// (TASKIEM_WHATSAPP_TEMPLATES_ASSUME_APPROVED): tests and the e2e
	// stack only, against a fake Graph API.
	AssumeApproved bool
	// Hosts are the deployment's addresses the templates' url buttons
	// open (the web app and the public form host), set by the process.
	Hosts Hosts
}

// ConfigFromEnv reads the platform number's settings; nil when
// TASKIEM_WHATSAPP_PHONE_NUMBER_ID is unset (the channel is off).
func ConfigFromEnv(lookup func(string) (string, bool)) (*Config, error) {
	get := func(k string) string {
		v, _ := lookup(k)
		return strings.TrimSpace(v)
	}
	c := &Config{
		PhoneNumberID: get("TASKIEM_WHATSAPP_PHONE_NUMBER_ID"), AccessToken: get("TASKIEM_WHATSAPP_ACCESS_TOKEN"),
		AppSecret: get("TASKIEM_WHATSAPP_APP_SECRET"), VerifyToken: get("TASKIEM_WHATSAPP_VERIFY_TOKEN"),
		GraphURL: get("TASKIEM_WHATSAPP_GRAPH_URL"), Language: get("TASKIEM_WHATSAPP_TEMPLATE_LANGUAGE"),
		DefaultCountry: get("TASKIEM_WHATSAPP_DEFAULT_COUNTRY"), DisplayNumber: get("TASKIEM_WHATSAPP_DISPLAY_NUMBER"),
		WABAID: get("TASKIEM_WHATSAPP_WABA_ID"),
	}
	switch v := strings.ToLower(get("TASKIEM_WHATSAPP_TEMPLATES_ASSUME_APPROVED")); v {
	case "", "false", "0", "no":
	case "true", "1", "yes":
		c.AssumeApproved = true
	default:
		return nil, fmt.Errorf("TASKIEM_WHATSAPP_TEMPLATES_ASSUME_APPROVED: %q is not true or false", v)
	}
	if c.WABAID != "" && !graphIDRe.MatchString(c.WABAID) {
		return nil, errors.New("TASKIEM_WHATSAPP_WABA_ID must be the WhatsApp Business Account id (digits)")
	}
	if c.PhoneNumberID == "" {
		return nil, nil
	}
	var missing []string
	for k, v := range map[string]string{"TASKIEM_WHATSAPP_ACCESS_TOKEN": c.AccessToken, "TASKIEM_WHATSAPP_APP_SECRET": c.AppSecret,
		"TASKIEM_WHATSAPP_VERIFY_TOKEN": c.VerifyToken, "TASKIEM_WHATSAPP_TOKEN_KEY": get("TASKIEM_WHATSAPP_TOKEN_KEY")} {
		if v == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("TASKIEM_WHATSAPP_PHONE_NUMBER_ID is set but %s is not", strings.Join(missing, ", "))
	}
	key, err := base64.StdEncoding.DecodeString(get("TASKIEM_WHATSAPP_TOKEN_KEY"))
	if err != nil || len(key) < 32 {
		return nil, errors.New("TASKIEM_WHATSAPP_TOKEN_KEY must be at least 32 bytes, base64 (openssl rand -base64 32)")
	}
	c.TokenKey = key
	if pk := get("TASKIEM_WHATSAPP_FLOWS_PRIVATE_KEY"); pk != "" {
		if c.FlowKey, err = ParseFlowKey(pk); err != nil {
			return nil, fmt.Errorf("TASKIEM_WHATSAPP_FLOWS_PRIVATE_KEY: %w", err)
		}
	}
	return c, nil
}

// Platform is the platform number at work: sending (choosing text or a
// template by the window) and the person-level records behind it.
type Platform struct {
	Pool   *pgxpool.Pool
	Config Config
	Client *Client
	Signer Signer
	Logger *slog.Logger
	// Now is the clock (tests).
	Now func() time.Time
	// Meter counts template messages per tenant against the plan's
	// allowance (spec 16); nil counts nothing.
	Meter Meter
	// Costs counts the templates Taskiem pays for: this number's, never a
	// business's own.
	Costs *costs.Recorder
	// Secrets reads tenants' own numbers' credentials from their vaults;
	// nil turns own numbers off (everything goes from this number).
	Secrets Secrets
	// Tenant is an own number's tenant (spec 11.4); uuid.Nil for the
	// shared platform number.
	Tenant uuid.UUID
	// OwnApp: the own number is on the tenant's own Meta app (its own app
	// secret and webhook path), not on Taskiem's.
	OwnApp bool
	// Sent, when set, is told of every message sent, after it was sent
	// (the Taskiem conversation's history; business links L3).
	Sent SentHook
	// AlertButtons, when set, gives a queued alert its buttons for the
	// person it goes to (an account change's Approve, for an approver):
	// shown inside the window, as a template has none. nil sends none.
	AlertButtons func(ctx context.Context, it OutboxItem, number, kind, dedup string, detail map[string]any) []Button
	// WABA is the number's WhatsApp Business Account: Config.WABAID for
	// the platform number, whatsapp_numbers.waba_id for an own number.
	// Its templates are submitted and tracked there (registry.go).
	WABA string

	own lru.Cache[string, ownEntry] // own numbers by "t:<tenant>" and "n:<phone number id>"; bounded (S34)
}

// Own reports whether this is a tenant's own number.
func (p *Platform) Own() bool { return p.Tenant != uuid.Nil }

// Name is the channel's name ("whatsapp"), as recorded on votes and in
// chat-channel tables.
func (p *Platform) Name() string { return "whatsapp" }

// OwnTenant is an own number's tenant, uuid.Nil on the shared number.
func (p *Platform) OwnTenant() uuid.UUID { return p.Tenant }

// New builds the platform from its configuration.
func New(pool *pgxpool.Pool, cfg Config, guard *egress.Guard, log *slog.Logger) *Platform {
	if cfg.Language == "" {
		cfg.Language = "en"
	}
	if cfg.DefaultCountry == "" {
		cfg.DefaultCountry = "234"
	}
	// An operator pointing the platform at a fake Graph API on this machine
	// (browser tests) reaches loopback, and nothing else private.
	if u, err := url.Parse(cfg.GraphURL); err == nil && cfg.GraphURL != "" {
		if ip, err := netip.ParseAddr(u.Hostname()); err == nil && ip.IsLoopback() {
			var log *slog.Logger
			if guard != nil {
				log = guard.Logger
			}
			guard = &egress.Guard{Logger: log, Blocked: func(a netip.Addr) bool { return !a.IsLoopback() && egress.BlockedAddr(a) }}
		}
	}
	return &Platform{Pool: pool, Config: cfg, Logger: log, Signer: Signer{Key: cfg.TokenKey}, WABA: cfg.WABAID,
		Client: &Client{BaseURL: cfg.GraphURL, PhoneNumberID: cfg.PhoneNumberID, Token: cfg.AccessToken, Egress: guard, Hosts: cfg.Hosts}}
}

func (p *Platform) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Message is something to send: Text (with optional Buttons, or as an
// Image's caption) inside the window, otherwise Template with Vars (and quick-reply Payloads).
type Message struct {
	Text    string
	Buttons []Button
	// Image, when set, is a photo's public https link, sent with Text as
	// its caption (and no buttons) inside the window.
	Image string
	// Picture is a PNG of Taskiem's own drawing, which has no address: on
	// WhatsApp it is uploaded and goes over Text, with Buttons or Link under
	// it. A picture that cannot be uploaded is left out, and Text stands.
	Picture  []byte
	Template *Template
	Vars     map[string]string
	Payloads []string
	// Tenant is whom a template is counted against (spec 16); uuid.Nil
	// counts nothing (replies to unbound numbers are text only).
	Tenant uuid.UUID
	// Link is a button that opens a page: on Telegram and Slack, and on
	// WhatsApp where nothing else is a button (its call-to-action button
	// stands alone); elsewhere the link is in Text.
	Link *LinkButton
	// MoreLinks are more such buttons, after Link (Telegram): a receipt's
	// "Your orders with …" under its View receipt.
	MoreLinks []LinkButton
	// List is a list of choices behind one button (WhatsApp's list
	// message), with Text as its body; the other channels show its rows
	// as buttons.
	List *List
	// ReplyTo is the id of the conversation's message a text answers
	// (WhatsApp's context.message_id), shown quoted where the channel can;
	// text only, inside the window.
	ReplyTo string
	// Columns is how many buttons go to a row where a channel lays its
	// buttons out in rows (Telegram: two for the topics menu, chat-menus
	// §9); 0 or 1 is one to a row.
	Columns int
}

// MaxButtons and MaxListRows are the most a message has of each.
const (
	MaxButtons  = 3
	MaxListRows = 10
)

// List is a list message: its button's words, and its rows in sections.
// WhatsApp takes at most ten rows in all, a row's title in 24 characters
// and its description in 72, and the button's words in 20.
type List struct {
	Button   string
	Sections []ListSection
}

// ListSection is a list's section: its title (24 characters) and rows.
type ListSection struct {
	Title string
	Rows  []ListRow
}

// ListRow is one choice of a list: its id comes back when chosen.
type ListRow struct {
	ID          string // at most 200 characters
	Title       string
	Description string
}

// Rows are the list's rows, in order.
func (l *List) Rows() []ListRow {
	var out []ListRow
	for _, s := range l.Sections {
		out = append(out, s.Rows...)
	}
	return out
}

// LinkButton is a button that opens an https page; WebApp opens it as a
// Telegram Mini App.
type LinkButton struct {
	Title, URL string
	WebApp     bool
}

// SentHook is told of a message a channel sent: the channel's name, the
// address and the message.
type SentHook func(ctx context.Context, channel, addr string, m Message)

// Send delivers m to a number: as text when the number wrote in the last
// 24 hours, else as its template. A message with no template can only be
// a reply, inside the window.
func (p *Platform) Send(ctx context.Context, number string, m Message) (string, error) {
	id, err := p.send(ctx, number, m)
	if err == nil && p.Sent != nil {
		p.Sent(ctx, "whatsapp", number, m)
	}
	return id, err
}

func (p *Platform) send(ctx context.Context, number string, m Message) (string, error) {
	open := false
	if m.Text != "" || m.Image != "" {
		c, err := p.Contact(ctx, number)
		if err != nil {
			return "", err
		}
		open = c.LastInbound != nil && p.now().Sub(*c.LastInbound) < Window
	}
	if open {
		var id string
		var err error
		picture := ""
		if len(m.Picture) > 0 && m.List == nil {
			if picture, err = p.Client.Upload(ctx, m.Picture); err != nil && p.Logger != nil {
				p.Logger.Warn("whatsapp: uploading a picture", "err", err)
			}
		}
		switch {
		case m.Image != "":
			id, err = p.Client.SendImage(ctx, number, m.Image, m.Text)
		case m.List != nil:
			id, err = p.Client.SendList(ctx, number, m.Text, *m.List)
		case len(m.Buttons) > 0:
			id, err = p.Client.SendButtons(ctx, number, m.Text, m.Buttons, picture)
		case m.Link != nil && strings.HasPrefix(m.Link.URL, "https://"):
			id, err = p.Client.SendLink(ctx, number, m.Text, *m.Link, picture)
		case m.Link != nil:
			// A page with no https (a server on this computer) has no button.
			id, err = p.Client.SendTextReply(ctx, number, m.Text+"\n"+m.Link.URL, m.ReplyTo)
		case picture != "":
			id, err = p.Client.SendPicture(ctx, number, picture, m.Text)
		default:
			id, err = p.Client.SendTextReply(ctx, number, m.Text, m.ReplyTo)
		}
		if !errors.Is(err, ErrWindowClosed) || m.Template == nil {
			return id, err
		}
	}
	if m.Template == nil {
		return "", ErrWindowClosed
	}
	return p.SendTemplate(ctx, m.Tenant, number, *m.Template, m.Vars, m.Payloads)
}

// SendTemplate sends a template, counted against the tenant's allowance
// (spec 16): a blockable one beyond it is not sent (ErrTemplateBlocked);
// any other is sent and counted, beyond the allowance as overage. A
// template the registry does not hold as approved in this number's
// WhatsApp Business Account is not sent (ErrTemplateNotApproved), so the
// caller can fall back; a number with no account tracked sends it and
// Meta decides.
func (p *Platform) SendTemplate(ctx context.Context, tenant uuid.UUID, number string, t Template, vars map[string]string, payloads []string) (string, error) {
	if err := p.TemplateUsable(ctx, t); err != nil {
		return "", err
	}
	metered := tenant != uuid.Nil && p.Meter != nil
	if metered {
		ok, err := p.Meter.Allow(ctx, tenant, t)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrTemplateBlocked
		}
	}
	id, err := p.Client.SendTemplate(ctx, number, t, p.Config.Language, vars, payloads)
	if !p.Own() {
		p.Costs.Template(Category(t), number, t.Name == TplOTP.Name, err)
	}
	if err == nil && metered {
		if merr := p.Meter.Record(ctx, tenant, t); merr != nil && p.Logger != nil {
			p.Logger.Error("whatsapp: counting a template", "template", t.Name, "err", merr)
		}
	}
	return id, err
}

// Contact is a number's conversation.
type Contact struct {
	Tenant      *uuid.UUID // the tenant it speaks to now
	LastInbound *time.Time
}

// Contact reads a number's conversation. On a tenant's own number it
// always speaks to that tenant, and the window is that number's.
func (p *Platform) Contact(ctx context.Context, number string) (Contact, error) {
	var c Contact
	if p.Own() {
		t := p.Tenant
		c.Tenant = &t
		err := db.InTenantTx(ctx, p.Pool, []uuid.UUID{p.Tenant}, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, `SELECT last_inbound_at FROM whatsapp_own_contacts WHERE phone_number_id = $1 AND number = $2`,
				p.Config.PhoneNumberID, number).Scan(&c.LastInbound)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		})
		return c, err
	}
	err := p.Pool.QueryRow(ctx, `SELECT current_tenant, last_inbound_at FROM taskiem_wa_contact($1)`, number).Scan(&c.Tenant, &c.LastInbound)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	return c, err
}

// Touch records an inbound message, and with setTenant the tenant the
// number now speaks to (the shared number only).
func (p *Platform) Touch(ctx context.Context, number string, inbound, setTenant bool, tenant *uuid.UUID) error {
	if p.Own() {
		if !inbound {
			return nil
		}
		return db.InTenantTx(ctx, p.Pool, []uuid.UUID{p.Tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO whatsapp_own_contacts (tenant_id, phone_number_id, number, last_inbound_at) VALUES ($1, $2, $3, now())
				ON CONFLICT (phone_number_id, number) DO UPDATE SET last_inbound_at = now()`, p.Tenant, p.Config.PhoneNumberID, number)
			return err
		})
	}
	_, err := p.Pool.Exec(ctx, `SELECT taskiem_wa_contact_touch($1, $2, $3, $4)`, number, inbound, setTenant, tenant)
	return err
}

// Prefix is how a tenant's messages start: its name in brackets on the
// shared number, nothing on its own.
func (p *Platform) Prefix(tenant string) string {
	if p.Own() || tenant == "" {
		return ""
	}
	return "[" + tenant + "] "
}

// ClaimInbound reports whether a message id is new (Meta retries).
func (p *Platform) ClaimInbound(ctx context.Context, id string) (bool, error) {
	var fresh bool
	err := p.Pool.QueryRow(ctx, `SELECT taskiem_wa_inbound_claim($1)`, id).Scan(&fresh)
	return fresh, err
}

// UserOf is the person a number is bound to, or uuid.Nil.
func (p *Platform) UserOf(ctx context.Context, number string) (uuid.UUID, error) {
	var u *uuid.UUID
	if err := p.Pool.QueryRow(ctx, `SELECT taskiem_wa_user_of($1)`, number).Scan(&u); err != nil {
		return uuid.Nil, err
	}
	if u == nil {
		return uuid.Nil, nil
	}
	return *u, nil
}

// Notify sends an alert to those of members who have bound a number, in
// the tenant's name (the WhatsApp alert channel), from the tenant's own
// number when it has one.
func (p *Platform) Notify(ctx context.Context, tenant uuid.UUID, members []uuid.UUID, kind, title, body, link string, detail map[string]any) error {
	q, err := p.ForTenant(ctx, tenant)
	if err != nil {
		return err
	}
	return q.notify(ctx, tenant, members, kind, title, body, link, detail)
}

func (p *Platform) notify(ctx context.Context, tenant uuid.UUID, members []uuid.UUID, kind, title, body, link string, detail map[string]any) error {
	type dest struct {
		user   uuid.UUID
		number string
	}
	var name string
	var dests []dest
	err := db.InTenantTx(ctx, p.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT user_id, number FROM taskiem_wa_numbers($1)`, members)
		if err != nil {
			return err
		}
		dests, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (dest, error) {
			var d dest
			return d, r.Scan(&d.user, &d.number)
		})
		return err
	})
	if err != nil {
		return err
	}
	if len(dests) == 0 {
		return errors.New("none of the channel's members has bound a WhatsApp number")
	}
	m := AlertMessage(name, kind, title, body, link, detail)
	m.Tenant = tenant
	if p.Own() {
		m.Text = strings.TrimPrefix(m.Text, "["+name+"] ")
	}
	var errs []error
	for _, d := range dests {
		if _, err := p.Send(ctx, d.number, m); err != nil {
			errs = append(errs, fmt.Errorf("to %s: %w", MaskNumber(d.number), err))
		}
	}
	return errors.Join(errs...)
}

// AlertMessage is an alert as a WhatsApp message: text inside the window,
// the template for its kind outside it.
func AlertMessage(tenant, kind, title, body, link string, detail map[string]any) Message {
	str := func(k string) string {
		s, _ := detail[k].(string)
		if s == "" {
			return "-"
		}
		return s
	}
	if link == "" {
		link = "-"
	}
	text := "[" + tenant + "] " + SafeText(title)
	if strings.TrimSpace(body) != "" {
		text += "\n\n" + SafeText(body)
	}
	if link != "-" {
		text += "\n\n" + link
	}
	tpl, vars := TplAlert, map[string]string{"tenant": tenant, "title": SafeText(title), "link": link}
	switch kind {
	case "run_failed":
		tpl, vars = TplRunFailed, map[string]string{"tenant": tenant, "workflow": str("workflow"), "environment": str("environment"), "link": link}
	case "run_completed":
		tpl, vars = TplRunCompleted, map[string]string{"tenant": tenant, "workflow": str("workflow"), "environment": str("environment"), "link": link}
	case "needs_reconciliation":
		tpl, vars = TplNeedsReconciliation, map[string]string{"tenant": tenant, "workflow": str("workflow"), "environment": str("environment"), "link": link}
	case "stuck_approval":
		tpl = TplApprovalWaiting
	}
	return Message{Text: text, Template: &tpl, Vars: vars}
}

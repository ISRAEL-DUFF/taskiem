package storefront

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/variants"
)

// MaxItems caps the catalogue until the plans set their own (S8).
const MaxItems = 500

var (
	// ErrNotFound is a tenant with no storefront yet.
	ErrNotFound = errors.New("storefront: none yet")
	// ErrSlugTaken refuses a slug another storefront has.
	ErrSlugTaken = errors.New("storefront: the address is taken")
	// ErrNotPublished refuses closing or reopening a draft.
	ErrNotPublished = errors.New("storefront: not published")
)

// Storefront is the owner's view.
type Storefront struct {
	ID               uuid.UUID  `json:"id"`
	Slug             string     `json:"slug"`
	Status           string     `json:"status"`
	Draft            Card       `json:"draft"`
	CatalogueTable   *uuid.UUID `json:"catalogue_table"`
	CatalogueColumns Columns    `json:"catalogue_columns"`
	// The services table and its mapping, and when bookings are taken.
	ServicesTable    *uuid.UUID   `json:"services_table"`
	ServicesColumns  Columns      `json:"services_columns"`
	Availability     Availability `json:"availability"`
	PublishedVersion int          `json:"published_version"`
	// PublishedSlug is the slug the published version serves at (the
	// draft's may differ until it is published).
	PublishedSlug *string `json:"published_slug"`
	// LogoURLs are the draft's logo's URLs by width, unless rejected.
	LogoURLs        Image      `json:"logo_urls,omitempty"`
	PublishedAt     *time.Time `json:"published_at"`
	ClosedMessage   *string    `json:"closed_message"`
	CatalogueSynced *time.Time `json:"catalogue_synced_at"`
	CatalogueError  *string    `json:"catalogue_error"`
	UpdatedAt       time.Time  `json:"updated_at"`
	// WaitingChanges is true when the draft of a page that was published
	// says something its published version does not: it waits for Publish.
	WaitingChanges bool `json:"waiting_changes"`
	// ReviewNote is why a first publish was turned down (status draft
	// again); SuspendedReason why the page is suspended; OrdersPaused why
	// orders and bookings are paused, when they are (docs/moderation.md).
	ReviewNote      *string `json:"review_note"`
	SuspendedReason *string `json:"suspended_reason"`
	OrdersPaused    *string `json:"orders_paused"`
	// Domain is the primary of the business's own verified domains
	// (domains.go), where the page is served once published.
	Domain *string `json:"domain"`
	// RetentionDays is how long ended orders keep their customer's
	// details (SetRetention).
	RetentionDays int `json:"retention_days"`
}

// Retention bounds: ended orders keep their customer's details for 30
// days to 10 years; 365 by default.
const (
	MinRetentionDays     = 30
	MaxRetentionDays     = 3650
	DefaultRetentionDays = 365
)

// SetRetention sets how long ended orders keep their customer's details
// before they are erased (Orders.ForgetExpired).
func SetRetention(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, days int) error {
	if days < MinRetentionDays || days > MaxRetentionDays {
		return fmt.Errorf("%w: orders are kept %d to %d days", ErrInvalid, MinRetentionDays, MaxRetentionDays)
	}
	tag, err := tx.Exec(ctx, `UPDATE storefronts SET retention_days = $2, updated_at = now() WHERE tenant_id = $1`, tenant, days)
	if err == nil && tag.RowsAffected() == 0 {
		err = ErrNotFound
	}
	return err
}

// URL is the published page's public address: its own primary domain
// when it has one, else the preview address (PreviewURL); "" before it
// is published. Every link, QR code and card uses it.
func (s Storefront) URL(previewDomain string) string {
	if s.Domain != nil && s.PublishedSlug != nil && *s.PublishedSlug != "" {
		return "https://" + *s.Domain
	}
	return PreviewURL(s.PublishedSlug, previewDomain)
}

// Image is a published image's URLs by width.
type Image map[string]string

// Near is the photo's URL at the width asked for, or the nearest one it
// has: the widest not over it, else the narrowest. A photo narrower than a
// width is never rendered at it (engine/media), so a small one has only
// its own width, and asking for "800" alone would find nothing.
func (im Image) Near(width int) string {
	best, bestW, small, smallW := "", 0, "", 0
	for k, u := range im {
		w, err := strconv.Atoi(k)
		if err != nil || u == "" {
			continue
		}
		if w <= width && w > bestW {
			best, bestW = u, w
		}
		if small == "" || w < smallW {
			small, smallW = u, w
		}
	}
	if best != "" {
		return best
	}
	return small
}

// Model is what a published snapshot holds: everything the page shows
// but the catalogue's rows, which are read from the copy.
type Model struct {
	Version   int    `json:"version"`
	Slug      string `json:"slug"`
	Card      Card   `json:"card"`
	Logo      Image  `json:"logo,omitempty"`
	MapLink   string `json:"map_link,omitempty"`
	WhatsLink string `json:"whatsapp_link,omitempty"`
	// ChatLink is the business's Taskiem chat link, for "Chat with us"
	// (docs/spec/taskiem-for-everyone.md §8.2), when the owner offers it.
	ChatLink   string `json:"chat_link,omitempty"`
	HasCatalog bool   `json:"has_catalogue"`
	// HasServices: the page lists services to book.
	HasServices bool `json:"has_services,omitempty"`
	// Actions are the forms the page offers: the home front's, kept for a
	// public host on the binary before fronts.
	Actions []PublicAction `json:"actions,omitempty"`
	// Fronts are the enabled fronts, the home page first (fronts §5.1).
	Fronts      []PublicFront `json:"fronts,omitempty"`
	PublishedAt time.Time     `json:"published_at"`
}

// Item is one catalogue item as pages show it.
type Item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceKobo   *int64 `json:"price_kobo,omitempty"`
	Description string `json:"description,omitempty"`
	Photo       Image  `json:"photo,omitempty"`
	// Gallery is the photos after the first, when the photo column holds
	// several media ids separated by commas.
	Gallery []Image `json:"gallery,omitempty"`
	// PhotoIDs are the media ids of the photo and the gallery, in order,
	// for the owner's screens to remove one.
	PhotoIDs  []string `json:"photo_ids,omitempty"`
	Available bool     `json:"available"`
	Category  string   `json:"category,omitempty"`
	// Unit is what one is (bag, carton), where the catalogue says: for a
	// linked business ordering from the storefront, never on the page.
	Unit string `json:"unit,omitempty"`
	// Stock is how many are left (whole sales its stock item covers), when
	// a stock item counts it: read with the copy, never kept in it.
	Stock *int64 `json:"stock,omitempty"`
	// SoldOutToday: sold out for today alone (made daily or to order, at
	// today's limit, or out for today): back the business's next day. Read
	// with the counts, never kept on the published copy.
	SoldOutToday bool `json:"-"`
	// A service's length, customers at once and time kept free after.
	DurationMinutes int `json:"duration_minutes,omitempty"`
	Capacity        int `json:"capacity,omitempty"`
	BufferMinutes   int `json:"buffer_minutes,omitempty"`
	// A Food dish's options and the minutes it takes (fronts F3).
	Options []ItemOption `json:"options,omitempty"`
	ReadyIn int          `json:"ready_in,omitempty"`
	// An event's or a class's start and place (fronts F6): sales close
	// when it starts.
	Starts *time.Time `json:"starts,omitempty"`
	Venue  string     `json:"venue,omitempty"`
	// A service the business does at the customer's place (comes to
	// you), and the areas it travels to.
	ComesToYou bool     `json:"comes_to_you,omitempty"`
	TravelsTo  []string `json:"travels_to,omitempty"`
	// Sizes and colours: a variant's product (its row id) and its values;
	// a product's number of variants on sale, its Stock then being theirs
	// together.
	VariantOf string            `json:"variant_of,omitempty"`
	Variant   map[string]string `json:"variant,omitempty"`
	Variants  int               `json:"variants,omitempty"`
	// Choices and Sizes are, on a product sold in sizes and colours, its
	// choices (with only the values some size on sale has) and those sizes,
	// so a page picks one: a basket line names the size's own row.
	Choices []variants.Choice `json:"choices,omitempty"`
	Sizes   []Size            `json:"sizes,omitempty"`
}

// Size is one of a product's sizes and colours on sale, as a page picks it.
type Size struct {
	ID        string            `json:"id"`
	Variant   map[string]string `json:"variant"`
	PriceKobo *int64            `json:"price_kobo,omitempty"`
	Stock     *int64            `json:"stock,omitempty"`
	// Photo is its own, a colour's (the product's shows for the rest).
	Photo Image `json:"photo,omitempty"`
}

// SoldOut reports whether the size keeps a count and has none left.
func (z Size) SoldOut() bool { return z.Stock != nil && *z.Stock <= 0 }

// Name is the size's full name, as its row and an order line have it.
func (z Size) Name(product Item) string {
	return variants.Name(product.Name, z.Variant, product.Choices)
}

// SizeItems are a product's sizes as items a basket takes: each its own
// row, price and stock; the product's photo where a size has none.
func SizeItems(product Item) []Item {
	out := make([]Item, 0, len(product.Sizes))
	for _, z := range product.Sizes {
		it := Item{ID: z.ID, Name: z.Name(product), PriceKobo: z.PriceKobo, Stock: z.Stock, Available: product.Available,
			Category: product.Category, VariantOf: product.ID, Variant: z.Variant, Photo: z.Photo,
			// The product's choices (a print, gift wrap) go with each of
			// its sizes: a line names a size.
			Options: product.Options}
		if it.PriceKobo == nil {
			it.PriceKobo = product.PriceKobo
		}
		if it.Photo == nil {
			it.Photo = product.Photo
		}
		out = append(out, it)
	}
	return out
}

// WithSizes is items with each product's sizes and colours after it, as
// items a basket takes (the page lists the product; a line names a size).
func WithSizes(items []Item) []Item {
	n := 0
	for _, it := range items {
		n += len(it.Sizes)
	}
	if n == 0 {
		return items
	}
	out := make([]Item, 0, len(items)+n)
	for _, it := range items {
		out = append(out, it)
		out = append(out, SizeItems(it)...)
	}
	return out
}

// FindSize is the product's size of the values picked, case aside.
func (it Item) FindSize(picked map[string]string) (Size, bool) {
	v, ok := variants.Fit(picked, it.Choices)
	if !ok {
		return Size{}, false
	}
	k := variants.Key(v)
	for _, z := range it.Sizes {
		if variants.Key(z.Variant) == k {
			return z, true
		}
	}
	return Size{}, false
}

// PublicItems is the items a public page lists: a product, not its
// sizes and colours one by one (picked on the page from phase 4 of the
// plan). Items keeps them, so an order's live prices still find them.
func PublicItems(items []Item) []Item {
	out := make([]Item, 0, len(items))
	for _, it := range items {
		if it.VariantOf == "" {
			out = append(out, it)
		}
	}
	return out
}

// SoldOut reports whether the item tracks stock and has none left.
func (it Item) SoldOut() bool { return it.Stock != nil && *it.Stock <= 0 }

const cols = `id, slug, status, draft, catalogue_table, catalogue_columns, published_version, published_slug, published_at, closed_message,
	catalogue_synced_at, catalogue_error, updated_at, services_table, services_columns, availability, review_note, suspended_reason, orders_paused,
	(SELECT m.urls FROM storefront_media m WHERE m.tenant_id = storefronts.tenant_id AND m.id::text = storefronts.draft->>'logo' AND m.moderation <> 'rejected'),
	(SELECT d.host FROM storefront_domains d WHERE d.storefront_id = storefronts.id AND d.verified_at IS NOT NULL
	  ORDER BY d.is_primary DESC, d.verified_at, d.host LIMIT 1), retention_days,
	(SELECT v.model->'card' FROM storefront_snapshots v WHERE v.storefront_id = storefronts.id AND v.version = storefronts.published_version)`

func scan(r pgx.Row) (Storefront, error) {
	var s Storefront
	var draft, columns, scols, avail, logo, live []byte
	err := r.Scan(&s.ID, &s.Slug, &s.Status, &draft, &s.CatalogueTable, &columns, &s.PublishedVersion, &s.PublishedSlug, &s.PublishedAt,
		&s.ClosedMessage, &s.CatalogueSynced, &s.CatalogueError, &s.UpdatedAt, &s.ServicesTable, &scols, &avail,
		&s.ReviewNote, &s.SuspendedReason, &s.OrdersPaused, &logo, &s.Domain, &s.RetentionDays, &live)
	if errors.Is(err, pgx.ErrNoRows) {
		return Storefront{}, ErrNotFound
	}
	if err != nil {
		return Storefront{}, err
	}
	_ = json.Unmarshal(draft, &s.Draft)
	_ = json.Unmarshal(columns, &s.CatalogueColumns)
	_ = json.Unmarshal(scols, &s.ServicesColumns)
	_ = json.Unmarshal(avail, &s.Availability)
	if logo != nil {
		_ = json.Unmarshal(logo, &s.LogoURLs)
	}
	if live != nil {
		s.WaitingChanges = s.PublishedSlug != nil && *s.PublishedSlug != s.Slug || !sameCard(s.Draft, live)
	}
	return s, nil
}

// sameCard reports whether a draft would publish as the published card
// is. A draft that cannot be published says something else.
func sameCard(draft Card, live []byte) bool {
	var card Card
	if json.Unmarshal(live, &card) != nil || draft.Check() != nil || card.Check() != nil {
		return false
	}
	a, _ := json.Marshal(draft)
	b, _ := json.Marshal(card)
	return bytes.Equal(a, b)
}

// Get reads the tenant's storefront.
func Get(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Storefront, error) {
	return scan(tx.QueryRow(ctx, `SELECT `+cols+` FROM storefronts WHERE tenant_id = $1`, tenant))
}

// Save creates or updates the tenant's draft. The card is checked when
// published, not here, so an owner can save half a page.
func Save(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, slug string, card Card, table *uuid.UUID, columns Columns, actor string) (Storefront, error) {
	slug, err := CheckSlug(slug)
	if err != nil {
		return Storefront{}, err
	}
	d, _ := json.Marshal(card)
	c, _ := json.Marshal(columns)
	s, err := scan(tx.QueryRow(ctx, `INSERT INTO storefronts (id, tenant_id, slug, draft, catalogue_table, catalogue_columns, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (tenant_id) DO UPDATE SET slug = EXCLUDED.slug, draft = EXCLUDED.draft, catalogue_table = EXCLUDED.catalogue_table,
		  catalogue_columns = EXCLUDED.catalogue_columns, updated_at = now()
		RETURNING `+cols, uuid.Must(uuid.NewV7()), tenant, slug, d, table, c, actor))
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return Storefront{}, fmt.Errorf("%w: %s", ErrSlugTaken, slug)
	}
	if err != nil {
		return Storefront{}, err
	}
	return s, syncFirstFront(ctx, tx, s)
}

// Publish writes a snapshot of the draft as the next version, claims the
// preview host previewDomain gives (<slug>.<previewDomain>) and makes the
// storefront published. The catalogue must have been synced first
// (SyncCatalogue), in the same transaction or before.
//
// With hold, the version waits for a person (status in_review) instead of
// going live: a first publish the checks or the business's verification
// send to the review queue (docs/moderation.md).
func Publish(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, previewDomain, actor string, hold bool) (Storefront, error) {
	return PublishWith(ctx, tx, tenant, previewDomain, actor, hold, Chat{})
}

// Chat is how a published page offers to chat with the business (§8.2 of
// docs/spec/taskiem-for-everyone.md): its Taskiem chat link, and whether
// the WhatsApp button stays beside it, gives way to it, or is alone.
type Chat struct {
	// Link is the business's chat link; "" offers none.
	Link string
	// Button is whatsapp, taskiem or both ("" is both).
	Button string
}

// PublishWith is Publish, with the page's chat button.
func PublishWith(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, previewDomain, actor string, hold bool, chat Chat) (Storefront, error) {
	s, err := Get(ctx, tx, tenant)
	if err != nil {
		return Storefront{}, err
	}
	if s.Status == "suspended" {
		return Storefront{}, ErrSuspended
	}
	card := s.Draft
	if err := card.Check(); err != nil {
		return Storefront{}, err
	}
	if previewDomain == "" {
		return Storefront{}, fmt.Errorf("%w: the public host has no preview domain (TASKIEM_PUBLIC_DOMAINS)", ErrInvalid)
	}
	m := Model{Version: s.PublishedVersion + 1, Slug: s.Slug, Card: card, MapLink: card.MapLink(), WhatsLink: card.WhatsAppLink(),
		HasCatalog: s.CatalogueTable != nil, HasServices: s.ServicesTable != nil, PublishedAt: time.Now().UTC()}
	m.applyChat(card, chat)
	if card.Logo != "" {
		img, err := mediaImage(ctx, tx, tenant, card.Logo)
		if err != nil {
			return Storefront{}, err
		}
		m.Logo = img
	}
	if m.Actions, err = publicActions(ctx, tx, tenant); err != nil {
		return Storefront{}, err
	}
	if m.Fronts, err = publicFronts(ctx, tx, tenant, m.Actions); err != nil {
		return Storefront{}, err
	}
	// A form may not drop a question a workflow reads, nor take one of
	// Taskiem's names (fronts §5.3, §5.5).
	if err := checkAnswersRead(ctx, tx, s); err != nil {
		return Storefront{}, err
	}
	raw, _ := json.Marshal(m)
	sum := sha256.Sum256(raw)
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_storefront_claim_host($1, $2)`, s.ID, s.Slug+"."+strings.ToLower(previewDomain)).Scan(&ok); err != nil {
		return Storefront{}, err
	}
	if !ok {
		return Storefront{}, fmt.Errorf("%w: %s.%s", ErrSlugTaken, s.Slug, previewDomain)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO storefront_snapshots (storefront_id, version, tenant_id, model, hash, created_by) VALUES ($1, $2, $3, $4, $5, $6)`,
		s.ID, m.Version, tenant, raw, sum[:], actor); err != nil {
		return Storefront{}, err
	}
	return scan(tx.QueryRow(ctx, `UPDATE storefronts SET status = CASE WHEN $3 THEN 'in_review' WHEN status = 'closed' THEN 'closed' ELSE 'published' END,
		review_note = NULL, published_version = $2, published_slug = slug, published_at = now(), updated_at = now() WHERE tenant_id = $1 RETURNING `+cols,
		tenant, m.Version, hold))
}

// applyChat sets a model's chat button and WhatsApp link: WhatsApp's from
// the card, beside the chat link, given way to it, or alone.
func (m *Model) applyChat(card Card, chat Chat) {
	m.WhatsLink, m.ChatLink = card.WhatsAppLink(), ""
	switch chat.Button {
	case "whatsapp":
	case "taskiem":
		// Chat with us instead of WhatsApp, when there is a link to offer.
		if chat.Link != "" {
			m.ChatLink, m.WhatsLink = chat.Link, ""
		}
	default:
		m.ChatLink = chat.Link
	}
}

// RepublishChat publishes the page as it is published now, with only its
// chat button changed (a new chat link, the owner's button, chats turned
// on or off): a copy of the published snapshot as the next version, never
// the owner's draft, which stays unpublished, and with nothing for the
// moderators to look at again. It does nothing to a page that is not
// published (ErrNotFound before the first publish), or whose button is
// already chat's.
func RepublishChat(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, actor string, chat Chat) (bool, error) {
	s, err := Get(ctx, tx, tenant)
	if err != nil {
		return false, err
	}
	if s.PublishedVersion == 0 || s.Status != "published" {
		return false, nil
	}
	m, err := PublishedModel(ctx, tx, tenant)
	if err != nil {
		return false, err
	}
	before := m
	m.applyChat(m.Card, chat)
	if m.ChatLink == before.ChatLink && m.WhatsLink == before.WhatsLink {
		return false, nil
	}
	if m.Version, err = addSnapshot(ctx, tx, tenant, s.ID, m, actor); err != nil {
		return false, err
	}
	// The page's own published time and status stay: only its version moves.
	_, err = tx.Exec(ctx, `UPDATE storefronts SET published_version = $2, updated_at = now() WHERE tenant_id = $1 AND status = 'published'`, tenant, m.Version)
	return err == nil, err
}

// addSnapshot keeps m as the page's next version, which it answers.
func addSnapshot(ctx context.Context, tx pgx.Tx, tenant, page uuid.UUID, m Model, actor string) (int, error) {
	if err := tx.QueryRow(ctx, `SELECT COALESCE(max(version), 0) + 1 FROM storefront_snapshots WHERE storefront_id = $1`, page).Scan(&m.Version); err != nil {
		return 0, err
	}
	raw, _ := json.Marshal(m)
	sum := sha256.Sum256(raw)
	_, err := tx.Exec(ctx, `INSERT INTO storefront_snapshots (storefront_id, version, tenant_id, model, hash, created_by) VALUES ($1, $2, $3, $4, $5, $6)`,
		page, m.Version, tenant, raw, sum[:], actor)
	return m.Version, err
}

// PublishedModel is the published page's snapshot; ErrNotFound before
// the first publish.
func PublishedModel(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Model, error) {
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT snap.model FROM storefronts s JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
		WHERE s.tenant_id = $1`, tenant).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Model{}, ErrNotFound
	}
	if err != nil {
		return Model{}, err
	}
	var m Model
	return m, json.Unmarshal(raw, &m)
}

// DefaultClosedMessage is what a page closed without a message says.
const DefaultClosedMessage = "We are closed for now. Please check back soon."

// bareSite is a website named without www, such as ada.com.
var bareSite = regexp.MustCompile(`(?i)\b[a-z0-9-]+\.(com|ng|net|org|shop|store|co)\b`)

// CheckClosedMessage refuses a closed message longer than 200 characters
// or holding a link.
func CheckClosedMessage(message string) error {
	if len([]rune(message)) > 200 || hasLink(message) || bareSite.MatchString(message) {
		return fmt.Errorf("%w: a closed message is up to 200 characters, with no links", ErrInvalid)
	}
	return nil
}

// Close shows message instead of the catalogue until reopened.
func Close(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, message string) (Storefront, error) {
	return CloseUntil(ctx, tx, tenant, message, nil)
}

// CloseUntil is Close, reopening by itself at until when it is set
// ("close shop today": the next morning).
func CloseUntil(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, message string, until *time.Time) (Storefront, error) {
	message = strings.TrimSpace(message)
	if err := CheckClosedMessage(message); err != nil {
		return Storefront{}, err
	}
	if message == "" {
		message = DefaultClosedMessage
	}
	s, err := scan(tx.QueryRow(ctx, `UPDATE storefronts SET status = 'closed', closed_message = $2, reopen_at = $3, updated_at = now()
		WHERE tenant_id = $1 AND status IN ('published', 'closed') RETURNING `+cols, tenant, message, until))
	if errors.Is(err, ErrNotFound) {
		return Storefront{}, ErrNotPublished
	}
	return s, err
}

// AreaClosedMessage is what the page says while the business has the
// online shop turned off (docs/spec/business-areas.md).
const AreaClosedMessage = "This shop is not taking orders at the moment."

// CloseForArea closes the page because the shop was turned off, with
// AreaClosedMessage; a business with no published page has nothing to close.
func CloseForArea(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	// Only a page that is open: one its owner closed keeps its own message.
	_, err := tx.Exec(ctx, `UPDATE storefronts SET status = 'closed', closed_message = $2, reopen_at = NULL, updated_at = now()
		WHERE tenant_id = $1 AND status = 'published'`, tenant, AreaClosedMessage)
	return err
}

// ReopenForArea opens the page again when the shop is turned back on, but
// only if the area closed it: a page its owner closed stays closed.
func ReopenForArea(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE storefronts SET status = 'published', closed_message = NULL, reopen_at = NULL, updated_at = now()
		WHERE tenant_id = $1 AND status = 'closed' AND closed_message = $2`, tenant, AreaClosedMessage)
	return err
}

// Reopen undoes Close.
func Reopen(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Storefront, error) {
	s, err := scan(tx.QueryRow(ctx, `UPDATE storefronts SET status = 'published', closed_message = NULL, reopen_at = NULL, updated_at = now()
		WHERE tenant_id = $1 AND status IN ('published', 'closed') RETURNING `+cols, tenant))
	if errors.Is(err, ErrNotFound) {
		return Storefront{}, ErrNotPublished
	}
	return s, err
}

// Moderator checks an image before it may be shown (storefronts 7.4).
// The moderation pipeline is S8's; until then none is set and images are
// recorded as unreviewed.
type Moderator interface {
	Check(ctx context.Context, tenant uuid.UUID, img media.Image) (verdict, reason string, err error)
}

// Media is a stored storefront image.
type Media struct {
	ID         uuid.UUID `json:"id"`
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	URLs       Image     `json:"urls"`
	Moderation string    `json:"moderation"`
}

// AddMedia records an image stored with media.PutImage, after the
// moderator's verdict. The same image twice is one record.
func AddMedia(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, img media.Image, verdict, reason, actor string) (Media, error) {
	if verdict == "" {
		verdict = "unreviewed"
	}
	urls := Image{}
	for w, u := range img.URLs {
		urls[strconv.Itoa(w)] = u
	}
	raw, _ := json.Marshal(urls)
	m := Media{Width: img.Width, Height: img.Height, URLs: urls, Moderation: verdict}
	err := tx.QueryRow(ctx, `INSERT INTO storefront_media (id, tenant_id, hash, width, height, type, urls, paths, moderation, moderation_reason, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), $11)
		ON CONFLICT (tenant_id, hash) DO UPDATE SET moderation = CASE WHEN storefront_media.moderation = 'rejected' THEN 'rejected' ELSE EXCLUDED.moderation END
		RETURNING id, moderation`, uuid.Must(uuid.NewV7()), tenant, img.Hash, img.Width, img.Height, img.Type, raw, img.Paths, verdict, reason, actor).
		Scan(&m.ID, &m.Moderation)
	return m, err
}

// MediaImage is a media record's URLs, refusing rejected or unknown ids:
// a business's logo and cover photo (brand.Brand) are these images too.
func MediaImage(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id string) (Image, error) {
	return mediaImage(ctx, tx, tenant, id)
}

// RejectPhotos refuses photos of a business, in its scope, and answers how
// many were not refused before. A page that shows one as its logo is copied
// without it, as its next version, and its draft loses it too. Items' photos
// go with the next SyncCatalogue.
func RejectPhotos(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []uuid.UUID, reason, actor string) (int64, error) {
	tag, err := tx.Exec(ctx, `UPDATE storefront_media SET moderation = 'rejected', moderation_reason = $3 WHERE tenant_id = $1 AND id = ANY ($2) AND moderation <> 'rejected'`, tenant, ids, reason)
	if err != nil {
		return 0, err
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = id.String()
	}
	if _, err := tx.Exec(ctx, `UPDATE storefronts SET draft = draft - 'logo', updated_at = now() WHERE tenant_id = $1 AND draft->>'logo' = ANY ($2)`, tenant, names); err != nil {
		return 0, err
	}
	m, err := PublishedModel(ctx, tx, tenant)
	if errors.Is(err, ErrNotFound) || err == nil && !slices.Contains(names, m.Card.Logo) {
		return tag.RowsAffected(), nil
	}
	if err != nil {
		return 0, err
	}
	var page uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id FROM storefronts WHERE tenant_id = $1 FOR UPDATE`, tenant).Scan(&page); err != nil {
		return 0, err
	}
	m.Card.Logo, m.Logo = "", nil
	if m.Version, err = addSnapshot(ctx, tx, tenant, page, m, actor); err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `UPDATE storefronts SET published_version = $2, updated_at = now() WHERE tenant_id = $1`, tenant, m.Version)
	return tag.RowsAffected(), err
}

// mediaImage is a media record's URLs, refusing rejected or unknown ids.
// MaxGallery is the most photos after the first an item has.
const MaxGallery = 5

func mediaImage(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id string) (Image, error) {
	mid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("%w: %q is not a media id", ErrInvalid, id)
	}
	var raw []byte
	var mod string
	err = tx.QueryRow(ctx, `SELECT urls, moderation FROM storefront_media WHERE tenant_id = $1 AND id = $2`, tenant, mid).Scan(&raw, &mod)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: no image %s", ErrInvalid, id)
	}
	if err != nil {
		return nil, err
	}
	if mod == "rejected" {
		return nil, fmt.Errorf("%w: image %s was not accepted", ErrInvalid, id)
	}
	var img Image
	_ = json.Unmarshal(raw, &img)
	return img, nil
}

// Shown keeps the media ids of a photo column a page can show (stored,
// and not refused by review), in order.
func Shown(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []string) ([]string, error) {
	var out []string
	for _, id := range ids {
		_, err := mediaImage(ctx, tx, tenant, id)
		if errors.Is(err, ErrInvalid) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// --- the catalogue copy ---

// Rows reads every row of a data table (in pages, up to MaxItems + 1).
type Rows func(ctx context.Context, tenant uuid.UUID, table string, limit int) ([]map[string]any, error)

// Items maps a table's rows to catalogue items by the mapping, resolving
// photos through the tenant's media. Rows without a name are left out;
// rejected or unknown photos are dropped, never the item.
func Items(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rows []map[string]any, m Columns) ([]Item, error) {
	return mapItems(ctx, tx, tenant, rows, m, false)
}

// CatalogueItems is Items for the catalogue's own table: each product
// counted by a stock item also says how many are left of it
// (engine/productstock), read in tx.
func CatalogueItems(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rows []map[string]any, m Columns) ([]Item, error) {
	return mapItems(ctx, tx, tenant, rows, m, true)
}

func mapItems(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rows []map[string]any, m Columns, withCounts bool) ([]Item, error) {
	if len(rows) > MaxItems {
		return nil, fmt.Errorf("%w: the catalogue has more than %d items", ErrInvalid, MaxItems)
	}
	type sorted struct {
		item Item
		key  float64
		pos  int
	}
	var out []sorted
	for i, r := range rows {
		it := Item{ID: fmt.Sprint(r["id"]), Name: str(r[m.Name]), Available: true}
		if it.Name == "" {
			continue
		}
		if m.Description != "" {
			it.Description = str(r[m.Description])
		}
		if m.Category != "" {
			it.Category = str(r[m.Category])
		}
		if m.Available != "" {
			if b, ok := r[m.Available].(bool); ok {
				it.Available = b
			}
		}
		if m.Options != "" {
			it.Options = ParseOptions(r[m.Options])
		}
		if m.Starts != "" {
			it.Starts = parseStarts(r[m.Starts])
		}
		if m.Venue != "" {
			it.Venue = str(r[m.Venue])
		}
		if m.ComesToYou != "" {
			if b, ok := r[m.ComesToYou].(bool); ok {
				it.ComesToYou = b
			}
		}
		if m.TravelsTo != "" && it.ComesToYou {
			it.TravelsTo = TravelAreas(str(r[m.TravelsTo]))
		}
		if m.VariantOf != "" {
			it.VariantOf = str(r[m.VariantOf])
		}
		if m.Variant != "" && it.VariantOf != "" {
			it.Variant = variants.ParseVariant(str(r[m.Variant]))
		}
		if m.Choices != "" && it.VariantOf == "" {
			it.Choices = variants.ParseChoices(str(r[m.Choices]))
		}
		if m.ReadyIn != "" {
			if n, ok := num(r[m.ReadyIn]); ok && n >= 1 && n <= 600 {
				it.ReadyIn = int(n)
			}
		}
		for _, f := range []struct {
			col      string
			v        *int
			min, max int
		}{{m.Duration, &it.DurationMinutes, 5, 480}, {m.Capacity, &it.Capacity, 1, 100000}, {m.Buffer, &it.BufferMinutes, 0, 480}} {
			if f.col == "" {
				continue
			}
			if n, ok := num(r[f.col]); ok && int(n) >= f.min && int(n) <= f.max {
				*f.v = int(n)
			}
		}
		if m.Price != "" {
			if f, ok := num(r[m.Price]); ok {
				k := f
				if m.PriceUnit != "kobo" {
					k = f * 100
				}
				kobo := int64(math.Round(k))
				it.PriceKobo = &kobo
			}
		}
		if m.Photo != "" {
			// One media id, or several separated by commas: the first is
			// the photo, the rest its gallery (at most MaxGallery).
			for _, id := range strings.Split(str(r[m.Photo]), ",") {
				id = strings.TrimSpace(id)
				if id == "" || len(it.Gallery) >= MaxGallery {
					continue
				}
				img, err := mediaImage(ctx, tx, tenant, id)
				if errors.Is(err, ErrInvalid) {
					continue
				}
				if err != nil {
					return nil, err
				}
				it.PhotoIDs = append(it.PhotoIDs, id)
				if it.Photo == nil {
					it.Photo = img
				} else {
					it.Gallery = append(it.Gallery, img)
				}
			}
		}
		key := float64(i)
		if m.Sort != "" {
			if f, ok := num(r[m.Sort]); ok {
				key = f
			}
		}
		out = append(out, sorted{it, key, i})
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].key < out[b].key })
	items := make([]Item, len(out))
	for i, s := range out {
		items[i] = s.item
	}
	// How many are left of each product counted by a stock item.
	if withCounts && tx != nil {
		if err := counted(ctx, tx, tenant, items); err != nil {
			return nil, err
		}
	}
	rollUpVariants(items)
	return items, nil
}

// rollUpVariants gives a product with sizes and colours on sale their
// number and their stock together (the product row keeps none of its
// own): unknown (nil) when any size on sale keeps no count, so the
// product is sold out only when every size on sale is counted and at
// none left. It gives the sizes themselves to pick from, with
// its choices narrowed to the values they have. A size whose values do
// not fit its product's choices is left out of the pick.
func rollUpVariants(items []Item) {
	byID := map[string]int{}
	for i, it := range items {
		if it.VariantOf == "" {
			byID[it.ID] = i
		}
	}
	type sum struct {
		n         int
		stock     int64
		uncounted bool
		sizes     []Size
	}
	of := map[string]*sum{}
	for _, it := range items {
		if it.VariantOf == "" || !it.Available {
			continue
		}
		pi, ok := byID[it.VariantOf]
		if !ok {
			continue
		}
		s := of[it.VariantOf]
		if s == nil {
			s = &sum{}
			of[it.VariantOf] = s
		}
		s.n++
		if it.Stock != nil {
			s.stock += *it.Stock
		} else {
			s.uncounted = true
		}
		if v, fits := variants.Fit(it.Variant, items[pi].Choices); fits {
			z := Size{ID: it.ID, Variant: v, Stock: it.Stock, Photo: it.Photo}
			if it.PriceKobo != nil && (items[pi].PriceKobo == nil || *it.PriceKobo != *items[pi].PriceKobo) {
				z.PriceKobo = it.PriceKobo
			}
			s.sizes = append(s.sizes, z)
		}
	}
	for i := range items {
		it := &items[i]
		if it.VariantOf != "" {
			continue
		}
		s := of[it.ID]
		if s == nil {
			// Set up in sizes and colours with none of them on sale: not a
			// plain item to put in a bag (it keeps no stock of its own).
			if len(it.Choices) > 0 {
				it.Available = false
			}
			it.Choices = nil
			continue
		}
		it.Variants, it.Stock, it.Sizes = s.n, nil, s.sizes
		if !s.uncounted {
			n := s.stock
			it.Stock = &n
		}
		it.Choices = usedChoices(it.Choices, s.sizes)
	}
}

// usedChoices are the choices with only the values some size has, in
// their order.
func usedChoices(cs []variants.Choice, sizes []Size) []variants.Choice {
	out := make([]variants.Choice, 0, len(cs))
	for _, c := range cs {
		var vals []string
		for _, v := range c.Values {
			for _, z := range sizes {
				if z.Variant[c.Name] == v {
					vals = append(vals, v)
					break
				}
			}
		}
		out = append(out, variants.Choice{Name: c.Name, Values: vals})
	}
	return out
}

// SyncCatalogue replaces the storefront's copy with items, and records
// when. On failure the old copy stays and the error is recorded.
func SyncCatalogue(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, items []Item) error {
	s, err := Get(ctx, tx, tenant)
	if err != nil {
		return err
	}
	// The copy names the table it copies (fronts §5.2): one table today,
	// the catalogue's.
	var table string
	if s.CatalogueTable != nil {
		if err := tx.QueryRow(ctx, `SELECT name FROM data_tables WHERE id = $1`, *s.CatalogueTable).Scan(&table); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	// Only the catalogue's own copy is replaced: a front's list from
	// another table keeps its copy (fronts F3, SyncList).
	if _, err := tx.Exec(ctx, `DELETE FROM storefront_catalogue WHERE storefront_id = $1 AND table_name = $2`, s.ID, table); err != nil {
		return err
	}
	// The copy holds no count: how many are left is read with it (LeftTx,
	// WithLeft).
	for i, it := range withoutCounts(items) {
		raw, _ := json.Marshal(it)
		if _, err := tx.Exec(ctx, `INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (storefront_id, table_name, row_id) DO NOTHING`, s.ID, table, it.ID, tenant, i, raw); err != nil {
			return err
		}
	}
	// Each price kept with its time, for an order sent at a price shown
	// before it changed (price_history.go).
	if err := KeepPrices(ctx, tx, tenant, items); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE storefronts SET catalogue_synced_at = now(), catalogue_error = NULL WHERE tenant_id = $1`, tenant)
	return err
}

// CatalogueFailed records why the copy could not be refreshed.
func CatalogueFailed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, cause error) error {
	msg := cause.Error()
	if len(msg) > 300 {
		msg = msg[:300]
	}
	_, err := tx.Exec(ctx, `UPDATE storefronts SET catalogue_synced_at = now(), catalogue_error = $2 WHERE tenant_id = $1`, tenant, msg)
	return err
}

// Catalogue reads the copy, in the business's scope, with how many are
// left of each product read from its stock item (LeftTx): for the owner's
// preview, their shop, the price lists a linked business is offered, and
// the business's own chat and orders.
func Catalogue(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Item, error) {
	// The catalogue's own copy: a front's list from another table is read
	// with ListItems.
	rows, err := tx.Query(ctx, `SELECT c.item FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id
		WHERE s.tenant_id = $1 AND c.table_name = COALESCE((SELECT d.name FROM data_tables d WHERE d.id = s.catalogue_table), '') ORDER BY c.position`, tenant)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Item, error) {
		var raw []byte
		var it Item
		if err := r.Scan(&raw); err != nil {
			return it, err
		}
		return it, json.Unmarshal(raw, &it)
	})
	if err != nil {
		return nil, err
	}
	return items, LeftTx(ctx, tx, tenant, items)
}

// parseStarts reads a date or a date and time cell; a date alone starts
// at 00:00 in Lagos.
func parseStarts(v any) *time.Time {
	s := str(v)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			if layout != time.RFC3339Nano {
				t, _ = time.ParseInLocation(layout, s, Lagos)
			}
			return &t
		}
	}
	if t, err := time.ParseInLocation(time.DateOnly, s, Lagos); err == nil {
		return &t
	}
	return nil
}

// Most areas a service travels to, and the longest one.
const (
	MaxTravelAreas = 20
	maxTravelArea  = 80
)

// TravelAreas reads the areas a service travels to: separated by commas,
// semicolons or new lines, each once (spaces made single), at most 20 of
// up to 80 letters; one holding a link is left out.
func TravelAreas(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == '\n' || r == '\r' }) {
		a = strings.Join(strings.Fields(a), " ")
		k := strings.ToLower(a)
		if a == "" || seen[k] || utf8.RuneCountInString(a) > maxTravelArea || hasLink(a) {
			continue
		}
		if len(out) >= MaxTravelAreas {
			break
		}
		seen[k] = true
		out = append(out, a)
	}
	return out
}

func str(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case nil:
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f, err == nil
	}
	return 0, false
}

// FormatNaira writes kobo as ₦1,234 (or ₦1,234.50).
func FormatNaira(kobo int64) string {
	neg := kobo < 0
	if neg {
		kobo = -kobo
	}
	whole, frac := kobo/100, kobo%100
	s := strconv.FormatInt(whole, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if frac != 0 {
		s += fmt.Sprintf(".%02d", frac)
	}
	if neg {
		s = "-" + s
	}
	return "₦" + s
}

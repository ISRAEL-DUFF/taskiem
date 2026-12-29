// Package links is business links (decision 0061;
// docs/spec/business-links.md): two businesses on Taskiem that agreed to
// trade as records. A link is a platform row read only through definer
// functions (migration 00291), so a business sees its links as it may know
// them: a requester never tells a decline or a block from a request still
// waiting, and a request sent blind, by phone number or storefront
// address, from one that reached no business.
//
// L0 is the link itself: search, request, answer, the per-business
// findability, and taskiem_link_enter, the one door into the other side
// that bills (L1) and orders (L2) write through.
package links

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/areas"
)

// Errors.
var (
	ErrInvalid  = errors.New("links: invalid")
	ErrNotFound = errors.New("links: not found")
	ErrState    = errors.New("links: not possible in the link's state")
	ErrTooMany  = errors.New("links: too many requests today")
	// ErrStopped refuses a request from a business that may ask none for now:
	// too many said no, or Taskiem stopped it (business_stops, 02230).
	ErrStopped = errors.New("links: this business may not ask others for now")
	// ErrClosed is a shop that takes no orders of ours now: closed, paused,
	// or its business blocked us, which it never says.
	ErrClosed = fmt.Errorf("%w: they are not taking orders right now", ErrState)
	// ErrLimit refuses a message beyond the plan's messages per day.
	ErrLimit = errors.New("links: over the plan's limit")
	// ErrStorage says the other side's copy of a file could not be kept.
	ErrStorage = errors.New("links: the file could not be stored")
)

// Roles: how a business sees the other side.
const (
	RoleSupplier = "supplier" // they supply us
	RoleCustomer = "customer" // they buy from us
	RoleBoth     = "both"
)

// States, as one side sees a link (taskiem_link_view).
const (
	Active      = "active"
	Ended       = "ended"
	Requested   = "requested"    // we asked; waiting, as far as we know
	NotAccepted = "not_accepted" // we asked by search; 30 days and no acceptance
	AskedUs     = "asked_us"     // they asked; ours to answer
	Blocked     = "blocked"      // by us
	Sent        = "sent"         // a blind request of ours: whether anyone has it, we never know
	None        = "none"         // in a search: no link
)

// Answers to a link (taskiem_link_answer).
const (
	Accept  = "accept"
	Decline = "decline"
	Block   = "block"
	Unblock = "unblock"
	Cancel  = "cancel"
	End     = "end"
)

// RequestTTL is how long a request waits.
const RequestTTL = 30 * 24 * time.Hour

// Link is a link as one side sees it.
type Link struct {
	ID       uuid.UUID `json:"id"`
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	// Slug is the other side's storefront address, when it has one.
	Slug  string `json:"slug,omitempty"`
	State string `json:"state"`
	// Role is how we see them: supplier, customer or both.
	Role        string     `json:"role"`
	AskedByUs   bool       `json:"asked_by_us"`
	RequestedAt time.Time  `json:"requested_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	AnsweredAt  *time.Time `json:"answered_at,omitempty"`
	// Connected: both agreed to trade as records. False between two of whom
	// one buys from the other at its shop's prices, without either having
	// asked, or been told yes (§16.12): the conversation, orders and bills
	// are the same, and special prices, offers, paying later and statements
	// wait for the yes. (Lists of connections never need it: Connections.)
	Connected bool `json:"-"`
	// Connect is how an ask to connect stands between two not connected:
	// Requested (we asked, as far as we know waiting), AskedUs, or "".
	Connect string `json:"-"`
	// Begun: something passed between them. A shop only looked at is
	// nothing to its seller, and not in either's lists (ListTx).
	Begun bool `json:"-"`
	// closing: blocked with orders on their way between the two, which are
	// finished all the same (reaches).
	closing bool
	// openedAt is when the buyer of two not connected last opened the shop.
	openedAt *time.Time
}

// BlindRequest is a request sent by phone or address, kept on our side
// only: the masked address, never who (if anyone) has it.
type BlindRequest struct {
	ID        uuid.UUID `json:"id"`
	Kind      string    `json:"kind"`
	Shown     string    `json:"shown"`
	Role      string    `json:"role"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Item is a published item that matched a search.
type Item struct {
	Name      string `json:"name"`
	PriceKobo *int64 `json:"price_kobo,omitempty"`
}

// Card is a business a search found: only what its public page shows.
type Card struct {
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug,omitempty"`
	Area     string    `json:"area,omitempty"`
	Tagline  string    `json:"tagline,omitempty"`
	Items    []Item    `json:"items"`
	// State is our link with it, as we see it (None when there is none).
	State string `json:"state"`
}

// Settings are a business's own link settings.
type Settings struct {
	// Findable: other businesses find us by search. Default (nil): on
	// with a published storefront.
	Findable *bool `json:"findable"`
	// FindableNow is what applies: Findable, or the default.
	FindableNow bool       `json:"findable_now"`
	AskedAt     *time.Time `json:"asked_at,omitempty"`
	// Code is the link code the business prints (taskiem.ng/l/<code>);
	// empty until made (EnsureCodeTx).
	Code string `json:"code,omitempty"`
}

// Actor is who acts, for the audit chains.
type Actor struct {
	Type string // user, api_key, system
	ID   string
}

func pgErr(err error) error {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return err
	}
	switch pe.Code {
	case "P0002":
		return fmt.Errorf("%w: %s", ErrNotFound, pe.Message)
	case "55000":
		return fmt.Errorf("%w: %s", ErrState, pe.Message)
	case "22023":
		return fmt.Errorf("%w: %s", ErrInvalid, pe.Message)
	case "53400":
		return ErrTooMany
	case "55006":
		return ErrStopped
	}
	return err
}

// ValidRole reports whether r is a role a requester may choose.
func ValidRole(r string) bool { return r == RoleSupplier || r == RoleCustomer || r == RoleBoth }

// everyTx is every link the business in scope has, a shop it only opened
// (or that only opened its own) included: for what works on one link by
// its id, and never to be shown.
func everyTx(ctx context.Context, tx pgx.Tx) ([]Link, error) {
	rows, err := tx.Query(ctx, `SELECT id, business, name, COALESCE(slug, ''), state, role, asked_by_us, requested_at, expires_at, answered_at, connected, connect, begun, closing, opened_at FROM taskiem_links_of()`)
	if err != nil {
		return nil, pgErr(err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Link, error) {
		var l Link
		return l, r.Scan(&l.ID, &l.Business, &l.Name, &l.Slug, &l.State, &l.Role, &l.AskedByUs, &l.RequestedAt, &l.ExpiresAt, &l.AnsweredAt,
			&l.Connected, &l.Connect, &l.Begun, &l.closing, &l.openedAt)
	})
	return out, pgErr(err)
}

// ListTx is the business in scope's links and requests, its blind ones
// included, those waiting for its answer first. Two that trade without
// being connected are in it once something passed between them, Connected
// false; Connections reads them as the lists of connections do.
func ListTx(ctx context.Context, tx pgx.Tx) ([]Link, []BlindRequest, error) {
	out, err := everyTx(ctx, tx)
	if err != nil {
		return nil, nil, err
	}
	out = slices.DeleteFunc(out, func(l Link) bool { return l.State == Active && !l.Begun && l.Connect == "" })
	for i := range out {
		if out[i].State == Active && !out[i].Begun {
			out[i] = out[i].AsAsk() // nothing between them yet but the ask
		}
	}
	rows, err := tx.Query(ctx, `SELECT id, kind, shown, role, created_at, expires_at FROM link_blind_requests
		WHERE cancelled_at IS NULL AND expires_at > now() ORDER BY created_at DESC`)
	if err != nil {
		return nil, nil, err
	}
	blind, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (BlindRequest, error) {
		b := BlindRequest{State: Sent}
		return b, r.Scan(&b.ID, &b.Kind, &b.Shown, &b.Role, &b.CreatedAt, &b.ExpiresAt)
	})
	if out == nil {
		out = []Link{}
	}
	if blind == nil {
		blind = []BlindRequest{}
	}
	return out, blind, err
}

// Connections is a business's links as its connections: those that said
// yes, and the asks to connect, waiting on either side. Two that trade
// without being connected show as their ask stands, or not at all: the
// conversation says it (ConversationsTx).
func Connections(list []Link) []Link {
	out := make([]Link, 0, len(list))
	for _, l := range list {
		if !l.Connected && l.State != Blocked {
			if l.Connect == "" {
				continue
			}
			l = l.AsAsk()
		}
		out = append(out, l)
	}
	return out
}

// AsAsk is a link between two not connected as its ask to connect: what a
// request always was to each side.
func (l Link) AsAsk() Link {
	if !l.Connected && (l.State == Active || l.State == Ended) {
		l.State, l.AskedByUs, l.AnsweredAt = l.Connect, l.Connect == Requested, nil
		if l.State == "" {
			l.State = None
		}
	}
	return l
}

// ConnectedTx is GetTx for what needs a connection: special prices, an
// offer, paying later, a statement.
func ConnectedTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Link, error) {
	l, err := GetTx(ctx, tx, id)
	if err == nil && l.State == Active && !l.Connected {
		err = notConnected(l)
	}
	return l, err
}

// notConnected refuses what only connected businesses do, between two that
// trade without being connected.
func notConnected(l Link) error {
	return fmt.Errorf("%w: you are not connected with %s yet", ErrState, l.Name)
}

// GetTx is one link as the business in scope sees it.
func GetTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Link, error) {
	list, err := everyTx(ctx, tx)
	if err != nil {
		return Link{}, err
	}
	for _, l := range list {
		if l.ID == id {
			return l, nil
		}
	}
	return Link{}, ErrNotFound
}

var digitsRe = regexp.MustCompile(`\d`)

// LooksLikePhone reports whether q is a phone number rather than words: a
// query the search never takes (it becomes a blind request instead).
func LooksLikePhone(q string) bool {
	return len(digitsRe.FindAllString(q, -1)) >= 7 && strings.Trim(q, "+0123456789 -()") == ""
}

var addressRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// Address is q as a storefront address: lower-case, without a path's
// slashes or spaces around it.
func Address(q string) string { return strings.ToLower(strings.Trim(strings.TrimSpace(q), "/ ")) }

// LooksLikeAddress reports whether q is shaped like a storefront address
// (one word, as a page's address is written, 3 to 30 characters): when a
// search finds nothing for it, the one row offered sends a request to
// whoever uses that address, and looks the same whether or not anyone
// does.
func LooksLikeAddress(q string) bool {
	a := Address(q)
	return len(a) >= 3 && len(a) <= 30 && addressRe.MatchString(a)
}

// SearchTx finds businesses that chose to be found, by name, by what they
// sell or do, and by area.
func SearchTx(ctx context.Context, tx pgx.Tx, q string, limit int) ([]Card, error) {
	q = strings.TrimSpace(q)
	out := []Card{}
	if len(q) < 2 || LooksLikePhone(q) {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT business, name, COALESCE(slug, ''), COALESCE(area, ''), COALESCE(tagline, ''), items, state FROM taskiem_link_search($1, $2)`, q, limit)
	if err != nil {
		return nil, pgErr(err)
	}
	out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Card, error) {
		var c Card
		return c, r.Scan(&c.Business, &c.Name, &c.Slug, &c.Area, &c.Tagline, &c.Items, &c.State)
	})
	if out == nil {
		out = []Card{}
	}
	return out, pgErr(err)
}

// RequestTx asks a business a search listed to link, as role. It returns
// the business to tell, or uuid.Nil when no one is to be told (asked
// already, or blocked: the requester sees the same either way).
func RequestTx(ctx context.Context, tx pgx.Tx, target uuid.UUID, role string, by Actor) (uuid.UUID, error) {
	if !ValidRole(role) {
		return uuid.Nil, fmt.Errorf("%w: the role is supplier, customer or both", ErrInvalid)
	}
	var told *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_request($1, NULL, NULL, NULL, $2, $3, $4)`, target, role, by.Type, by.ID).Scan(&told); err != nil {
		return uuid.Nil, pgErr(err)
	}
	if told == nil {
		return uuid.Nil, nil
	}
	return *told, nil
}

// MaxBlindPerDay is how many blind requests a business sends a day.
const MaxBlindPerDay = 20

// Blind is a request by phone number (E.164) or storefront address.
type Blind struct {
	Phone string
	Slug  string
	// Shown is the address as the requester sees it, masked.
	Shown string
}

// RequestBlindTx sends a request to whoever is behind a phone number or a
// storefront address, keeping it on the requester's side as sent. It
// returns the business to tell, or uuid.Nil; the caller must answer the
// person the same words either way, and should tell the business off the
// request's path so the answer takes the same time.
func RequestBlindTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b Blind, role string, by Actor, hashKey []byte) (uuid.UUID, error) {
	if !ValidRole(role) {
		return uuid.Nil, fmt.Errorf("%w: the role is supplier, customer or both", ErrInvalid)
	}
	kind, addr := "phone", b.Phone
	if addr == "" {
		kind, addr = "address", strings.ToLower(b.Slug)
	}
	if addr == "" {
		return uuid.Nil, fmt.Errorf("%w: a phone number or a storefront address", ErrInvalid)
	}
	m := hmac.New(sha256.New, hashKey)
	m.Write([]byte(kind + ":" + addr))
	hash := m.Sum(nil)
	var n int
	var dup bool
	if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE created_at > now() - interval '1 day'),
		COALESCE(bool_or(address_hash = $1 AND cancelled_at IS NULL AND expires_at > now()), false) FROM link_blind_requests`, hash).Scan(&n, &dup); err != nil {
		return uuid.Nil, err
	}
	if dup {
		return uuid.Nil, nil
	}
	if n >= MaxBlindPerDay {
		return uuid.Nil, ErrTooMany
	}
	shown := b.Shown
	if shown == "" {
		shown = Mask(kind, addr)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO link_blind_requests (id, tenant_id, kind, shown, address_hash, role, requested_by, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now() + $8::interval)`,
		uuid.Must(uuid.NewV7()), tenant, kind, shown, hash, role, by.Type+":"+by.ID, RequestTTL.String()); err != nil {
		return uuid.Nil, err
	}
	var phone, slug *string
	if kind == "phone" {
		phone = &addr
	} else {
		slug = &addr
	}
	var told *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_request(NULL, NULL, $1, $2, $3, $4, $5)`, phone, slug, role, by.Type, by.ID).Scan(&told); err != nil {
		return uuid.Nil, pgErr(err)
	}
	if told == nil {
		return uuid.Nil, nil
	}
	return *told, nil
}

// CancelBlindTx withdraws a blind request from the requester's list. A
// request that reached a business stays with it until it is answered or
// expires: the requester cannot know whether it did.
func CancelBlindTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	tag, err := tx.Exec(ctx, `UPDATE link_blind_requests SET cancelled_at = now() WHERE id = $1 AND cancelled_at IS NULL`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Mask shows a phone number with its middle hidden (0803…4567), and an
// address as it is.
func Mask(kind, addr string) string {
	if kind != "phone" || len(addr) < 8 {
		return addr
	}
	local := addr
	if strings.HasPrefix(addr, "+234") {
		local = "0" + addr[4:]
	}
	return local[:4] + "…" + local[len(local)-4:]
}

// UnwantedTx counts, after the business in scope declined or blocked a
// request, how many said no to the business that asked, and stops it from
// asking more when they are too many: true when it did.
func UnwantedTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (stopped bool, err error) {
	err = tx.QueryRow(ctx, `SELECT taskiem_links_unwanted($1)`, id).Scan(&stopped)
	return stopped, err
}

// AnswerTx accepts, declines, blocks, unblocks, cancels or ends a link, as
// the business in scope; it returns the other side.
func AnswerTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, answer string, by Actor) (uuid.UUID, error) {
	switch answer {
	case Accept, Decline, Block, Unblock, Cancel, End:
	default:
		return uuid.Nil, fmt.Errorf("%w: %q is not an answer to a link", ErrInvalid, answer)
	}
	var other uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_answer($1, $2, $3, $4)`, id, answer, by.Type, by.ID).Scan(&other); err != nil {
		return uuid.Nil, pgErr(err)
	}
	return other, nil
}

// OtherOffError is a document that cannot cross a link because the other
// business has turned off the part of Taskiem it belongs to
// (docs/spec/business-areas.md): an invoice needs Money on the other side, a
// purchase order Orders, a price list or a message Linked businesses.
type OtherOffError struct{ Area areas.Area }

func (e *OtherOffError) Error() string {
	for _, i := range areas.Catalogue() {
		if i.Area == e.Area {
			return "that business does not use " + i.Name + " on Taskiem"
		}
	}
	return "that business does not use this part of Taskiem"
}

// actionArea is the part of Taskiem a link action's document belongs to.
func actionArea(action string) (areas.Area, bool) {
	switch {
	case action == "link.order.cancelled", action == "link.order.unpaid":
		// An order still to be paid is called off (paynow.go) whatever the
		// other side turned off since: else it could never end.
		return "", false
	case action == "link.prices":
		// A supplier's prices are what the other side buys from: Linked
		// businesses', not its stock's (it may keep no stock here).
		return areas.Links, true
	case strings.HasPrefix(action, "link.order"):
		return areas.Orders, true
	case strings.HasPrefix(action, "link.delivery"):
		// A delivery reaches a rider's business through its links alone:
		// its orders are theirs whatever else it has on.
		return areas.Links, true
	case strings.HasPrefix(action, "link.bill"):
		return areas.Money, true
	case action == "link.booking":
		// A booking from a conversation is taken by their storefront.
		return areas.Storefront, true
	case action == "link.message":
		// (A read receipt, link.read, is not gated: if the other side
		// cannot see receipts, nothing is lost by writing one.)
		return areas.Links, true
	}
	return "", false
}

// EnterTx narrows tx to the other side of an active link for the rest of
// the transaction, audited in both chains as action (link.*). The caller
// writes its own side's rows first. The other side must have the part of
// Taskiem the document belongs to turned on: if not, nothing crosses and
// the answer is an *OtherOffError (the caller's transaction is undone).
func EnterTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, action string, detail []byte, by Actor) (uuid.UUID, error) {
	if detail == nil {
		detail = []byte("{}")
	}
	var other uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_enter($1, $2, $3, $4, $5)`, id, by.Type, by.ID, action, detail).Scan(&other); err != nil {
		return uuid.Nil, pgErr(err)
	}
	if area, ok := actionArea(action); ok {
		// The scope is now the other side's alone.
		on, err := areas.Enabled(ctx, tx, other, area)
		if err != nil {
			return uuid.Nil, err
		}
		if !on {
			return uuid.Nil, &OtherOffError{Area: area}
		}
	}
	return other, nil
}

// SettingsTx is the business in scope's link settings.
func SettingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Settings, error) {
	var st Settings
	err := tx.QueryRow(ctx, `SELECT (SELECT findable FROM link_settings WHERE tenant_id = $1), (SELECT asked_at FROM link_settings WHERE tenant_id = $1),
		COALESCE((SELECT code FROM link_settings WHERE tenant_id = $1), ''),
		EXISTS (SELECT 1 FROM storefronts WHERE tenant_id = $1 AND status = 'published')`, tenant).Scan(&st.Findable, &st.AskedAt, &st.Code, &st.FindableNow)
	if st.Findable != nil {
		st.FindableNow = *st.Findable
	}
	return st, err
}

// SetFindableTx sets whether other businesses find the business in scope;
// nil goes back to the default.
func SetFindableTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, findable *bool, by string) (Settings, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO link_settings (tenant_id, findable, asked_at, updated_by) VALUES ($1, $2, now(), $3)
		ON CONFLICT (tenant_id) DO UPDATE SET findable = $2, asked_at = COALESCE(link_settings.asked_at, now()), updated_by = $3, updated_at = now()`,
		tenant, findable, by); err != nil {
		return Settings{}, err
	}
	return SettingsTx(ctx, tx, tenant)
}

// codeAlphabet is what a link code is made of: lower-case letters and
// digits a person reads without mistaking one for another.
const codeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

func newCode() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(b)
}

// EnsureCodeTx is the business in scope's link code, made the first time
// it is asked for.
func EnsureCodeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) (string, error) {
	for range 5 {
		var code string
		err := tx.QueryRow(ctx, `INSERT INTO link_settings (tenant_id, code, updated_by) VALUES ($1, $2, $3)
			ON CONFLICT (tenant_id) DO UPDATE SET code = COALESCE(link_settings.code, EXCLUDED.code)
			RETURNING code`, tenant, newCode(), by).Scan(&code)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			continue // another business has that code: draw again
		}
		return code, err
	}
	return "", errors.New("links: no free link code")
}

// CodeCard is the business behind a link code, as we see it.
type CodeCard struct {
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug,omitempty"`
	State    string    `json:"state"`
}

var codeRe = regexp.MustCompile(`^[a-z2-9]{8}$`)

// ValidCode reports whether code is shaped like a link code.
func ValidCode(code string) bool { return codeRe.MatchString(strings.ToLower(code)) }

// ByCodeTx is the business behind a link code; ErrNotFound for an unknown
// code or our own.
func ByCodeTx(ctx context.Context, tx pgx.Tx, code string) (CodeCard, error) {
	var c CodeCard
	if !ValidCode(code) {
		return c, ErrNotFound
	}
	err := tx.QueryRow(ctx, `SELECT business, name, COALESCE(slug, ''), state FROM taskiem_link_by_code($1)`, code).Scan(&c.Business, &c.Name, &c.Slug, &c.State)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, pgErr(err)
}

// RequestByCodeTx asks the business behind a link code to link. It
// returns the business to tell, or uuid.Nil.
func RequestByCodeTx(ctx context.Context, tx pgx.Tx, code, role string, by Actor) (uuid.UUID, error) {
	if !ValidRole(role) {
		return uuid.Nil, fmt.Errorf("%w: the role is supplier, customer or both", ErrInvalid)
	}
	if !ValidCode(code) {
		return uuid.Nil, ErrNotFound
	}
	var told *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_request(NULL, $1, NULL, NULL, $2, $3, $4)`, code, role, by.Type, by.ID).Scan(&told); err != nil {
		return uuid.Nil, pgErr(err)
	}
	if told == nil {
		return uuid.Nil, nil
	}
	return *told, nil
}

// OfferToTx reports whether a document the business in scope sends to a
// phone number (E.164) should offer its recipient a link: the number is
// another business's own, and the two are neither linked nor asked. Only
// the recipient's message changes with the answer.
func OfferToTx(ctx context.Context, tx pgx.Tx, phone string) (bool, error) {
	var ok *bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_offer_to($1)`, phone).Scan(&ok); err != nil {
		return false, pgErr(err)
	}
	return ok != nil && *ok, nil
}

// OfferedTx reports whether a document of the business in scope already
// offered a link to a phone number: only the first one does.
func OfferedTx(ctx context.Context, tx pgx.Tx, phone string, hashKey []byte) (bool, error) {
	var done bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_offers WHERE address_hash = $1)`, offerHash(phone, hashKey)).Scan(&done)
	return done, err
}

// RecordOfferTx records that a document offered a link to a phone number,
// once it carries the offer.
func RecordOfferTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, phone string, hashKey []byte) error {
	_, err := tx.Exec(ctx, `INSERT INTO link_offers (tenant_id, address_hash) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tenant, offerHash(phone, hashKey))
	return err
}

func offerHash(phone string, key []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("offer:" + phone))
	return m.Sum(nil)
}

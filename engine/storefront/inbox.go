package storefront

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Keys derived from the public host's secret (TASKIEM_PUBLIC_KEY, 32
// bytes): one signs form tokens (public role only); the other encrypts
// submissions in the inbox, written by the public role and read by the
// api role. Neither can be used for the other's job.
func FormKey(master []byte) ([]byte, error)  { return derive(master, "taskiem storefront forms") }
func InboxKey(master []byte) ([]byte, error) { return derive(master, "taskiem storefront inbox") }

func derive(master []byte, info string) ([]byte, error) {
	if len(master) != 32 {
		return nil, errors.New("storefront: the public host's key must be 32 bytes")
	}
	return hkdf.Key(sha256.New, master, nil, info, 32)
}

// Submission is what the public host checked and the api role records:
// the customer's details stay inside it until they are sealed.
type Submission struct {
	Kind       string   `json:"kind"`
	Customer   Customer `json:"customer"`
	Basket     []Line   `json:"basket,omitempty"`
	TotalKobo  int64    `json:"total_kobo"`
	Fulfilment string   `json:"fulfilment,omitempty"` // pickup or delivery
	// PickupPlace is the business's pickup place the customer chose to
	// collect from (busy day phase 7), where it has more than one.
	PickupPlace string `json:"pickup_place,omitempty"`
	// Zone is the delivery area chosen and DeliveryKobo its fee, part of
	// TotalKobo (dispatch D1).
	Zone         string `json:"zone,omitempty"`
	DeliveryKobo int64  `json:"delivery_kobo,omitempty"`
	Payment      string `json:"payment"` // after_accept, at_order or none
	Channel      string `json:"channel"` // direct or embed
	// Source is the word on the link the buyer came by (?src=): kept on
	// the order when it is a plain short word, dropped otherwise.
	Source string `json:"source,omitempty"`
	// StatusKey is the secret of the customer's status link, so a payment
	// provider can send the customer back to it; it is not stored.
	StatusKey string    `json:"status_key"`
	Submitted time.Time `json:"submitted_at"`
	// Booking is a booking's service and time, held when it was sent.
	Booking *Booked `json:"booking,omitempty"`
	// Hire is a hire's item, quantity and dates, or a space booking's
	// space and times (fronts F5); its claim was taken by the public host
	// with the submission.
	Hire *Hired `json:"hire,omitempty"`
	// Instalments is how many parts a class's fee is paid in, the first
	// as DepositKobo; Waitlist a name for a full class's waiting list,
	// with no claim (fronts F6).
	Instalments int  `json:"instalments,omitempty"`
	Waitlist    bool `json:"waitlist,omitempty"`
	// DepositKobo is what a booking pays online when less than the total.
	DepositKobo int64 `json:"deposit_kobo,omitempty"`
	// Answers are the customer's answers to the action's own questions
	// (fronts §5.5); only the questions its form asks are kept.
	Answers map[string]any `json:"answers,omitempty"`
	// PersonID is the person who placed an order or booking in the app
	// (taskiem-for-everyone §8.4, Channel "app"): an order is then of the
	// kind app, and either is linked to them.
	PersonID string `json:"person_id,omitempty"`
	// InShares: an order placed together in the app with "each pays their
	// share" (people-chatting 5b C2): paid only by its shares' own links
	// (ShareLink), never by a full-price page of its own, and waiting
	// ShareTTL for them.
	InShares bool `json:"in_shares,omitempty"`
	// DiscountCode is the code the buyer gave and DiscountKobo what the
	// public page took off TotalKobo for it (ecommerce §9.2). The core
	// asks the code again when it takes the order in.
	DiscountCode string `json:"discount_code,omitempty"`
	DiscountKobo int64  `json:"discount_kobo,omitempty"`
}

// Booked is the slot a booking holds: Until is the end plus the service's
// buffer, Capacity the customers it takes at once.
// Hired is what a hire takes: qty of an item from the From day to the To
// day, both whole days in Lagos (Until is the midnight after To, the end
// of its claim).
type Hired struct {
	ItemID string    `json:"item_id"`
	Item   string    `json:"item"`
	Qty    int       `json:"qty"`
	From   time.Time `json:"from"`
	To     time.Time `json:"to"`
	Until  time.Time `json:"until"`
	Days   int       `json:"days"`
	// Hours is a space booked by the hour: From and Until are on one day,
	// and Days is 0.
	Hours int `json:"hours,omitempty"`
	// Lines are every item of an order of several (shopping plan P6b),
	// the first being ItemID, Item and Qty, each claimed for the same
	// times; empty for one item.
	Lines []HiredLine `json:"lines,omitempty"`
}

// HiredLine is one item of a hire, ticket or class order and how many.
type HiredLine struct {
	ItemID string `json:"item_id"`
	Item   string `json:"item"`
	Qty    int    `json:"qty"`
}

// FrontSep joins a front's slug and an item's id in a line's Key.
const FrontSep = ":"

// Key is a line's item across the fronts of one order: its id, or
// "<front>:<id>" for a front's item (shopping plan P6c), as two fronts'
// lists may share ids.
func (l Line) Key() string {
	if l.Front == "" {
		return l.ID
	}
	return l.Front + FrontSep + l.ID
}

// Claims are the items a hire takes and how many of each: its Lines, or
// its one item.
func (h Hired) Claims() []HiredLine {
	if len(h.Lines) > 0 {
		return h.Lines
	}
	return []HiredLine{{ItemID: h.ItemID, Item: h.Item, Qty: h.Qty}}
}

type Booked struct {
	ServiceID   string    `json:"service_id"`
	ServiceName string    `json:"service_name"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	Until       time.Time `json:"until"`
	Capacity    int       `json:"capacity"`
	// Parts are a visit's services, back to back from Start (shopping
	// plan F17): the booking then holds the whole visit as one, its
	// ServiceID the parts' ids joined by VisitSep, and its price is
	// theirs together. Empty for one service.
	Parts []BookedPart `json:"parts,omitempty"`
}

// BookedPart is one service of a visit.
type BookedPart struct {
	ServiceID   string `json:"service_id"`
	ServiceName string `json:"service_name"`
}

// VisitSep joins a visit's services' ids in its key ("1+3").
const VisitSep = "+"

// Customer is who submitted. Phone is E.164.
type Customer struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email,omitempty"`
	Address string `json:"address,omitempty"`
	// Landmark and Pin say where a delivery goes beyond the address
	// (dispatch D2): "opposite the Shoprite gate", and a maps link the
	// customer gave (pasted, or their browser's location). Shown to the
	// rider who holds the order only.
	Landmark string `json:"landmark,omitempty"`
	Pin      string `json:"pin,omitempty"`
	Message  string `json:"message,omitempty"`
	BestTime string `json:"best_time,omitempty"`
}

// Line is one basket line, priced from the catalogue copy when submitted.
type Line struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	PriceKobo int64  `json:"price_kobo"`
	LineKobo  int64  `json:"line_kobo"`
	// Unit is what Quantity counts when it is time, a space's "day" or
	// "hour" (fronts F5); "" for items.
	Unit string `json:"unit,omitempty"`
	// Starts is an event's or a class's start, on a ticket or class
	// order's line (shopping plan P6b).
	Starts *time.Time `json:"starts,omitempty"`
	// Note is the buyer's few words on the line ("no pepper"), where the
	// list asks for one (shopping plan P7).
	Note string `json:"note,omitempty"`
	// Front is the front whose list the line is from, on an order of the
	// shop that takes its Food and Shop fronts' items too (shopping plan
	// P6c); "" for the order's own list.
	Front string `json:"front,omitempty"`
	// Options are the choices a Food dish took (fronts F3); PriceKobo is
	// the dish's price with them.
	Options []LineOption `json:"options,omitempty"`
	// PackageQty and PackageKobo are the package the line is (part of):
	// how many it is and its price, from the published form
	// (forms-that-sell §5.2). LineKobo is then the line's share of that
	// price, which is not PriceKobo times Quantity; the lines of one
	// package add up to PackageKobo.
	PackageQty  int   `json:"package_qty,omitempty"`
	PackageKobo int64 `json:"package_kobo,omitempty"`
	// Extra marks the form's extra (ecommerce §9.1): priced from the
	// published form's offer, never from the table.
	Extra bool `json:"extra,omitempty"`
	// Kept: PriceKobo is the price the buyer was shown, charged although
	// the item costs more now, as it was its price within SeenPriceKept
	// (SeenPrice). The price check keeps it; a lower price there still
	// wins.
	Kept bool `json:"kept,omitempty"`
}

// SealSubmission encrypts a submission for the inbox, bound to its
// storefront and reference.
func SealSubmission(key []byte, storefront uuid.UUID, reference string, s Submission) ([]byte, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	g, err := gcm(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, raw, []byte(storefront.String()+"\x00"+reference)), nil
}

// OpenSubmission decrypts what SealSubmission wrote.
func OpenSubmission(key []byte, storefront uuid.UUID, reference string, ct []byte) (Submission, error) {
	var s Submission
	g, err := gcm(key)
	if err != nil {
		return s, err
	}
	if len(ct) < g.NonceSize() {
		return s, errors.New("storefront: a short inbox payload")
	}
	raw, err := g.Open(nil, ct[:g.NonceSize()], ct[g.NonceSize():], []byte(storefront.String()+"\x00"+reference))
	if err != nil {
		return s, fmt.Errorf("storefront: an inbox payload that does not open: %w", err)
	}
	return s, json.Unmarshal(raw, &s)
}

func gcm(key []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// NewReference is an order's reference: two letters from the storefront's
// slug and six characters customers can read out over the phone (no 0, O,
// 1, I): "AK-7QX4KD".
func NewReference(slug string) string {
	prefix := strings.ToUpper(strings.ReplaceAll(slug, "-", ""))
	if len(prefix) > 2 {
		prefix = prefix[:2]
	}
	if len(prefix) < 2 {
		prefix = "TK"
	}
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	code := base32.NewEncoding("ABCDEFGHJKLMNPQRSTUVWXYZ23456789").WithPadding(base32.NoPadding).EncodeToString(b)
	return prefix + "-" + code[:6]
}

// NewStatusKey is the secret part of a customer's status link; the
// database keeps its hash.
func NewStatusKey() (key string, hash []byte) {
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	key = base32.NewEncoding("abcdefghijkmnpqrstuvwxyz23456789").WithPadding(base32.NoPadding).EncodeToString(b)
	return key, StatusHash(key)
}

// StatusHash is a status key's hash.
func StatusHash(key string) []byte {
	h := sha256.Sum256([]byte("storefront status\x00" + key))
	return h[:]
}

var sourceWord = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)

// CleanSource is a link's source word as an order keeps it: lower case,
// letters, digits, - and _, forty at most. Anything else is no source, so
// a link cannot write what it likes on an order.
func CleanSource(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if !sourceWord.MatchString(s) {
		return ""
	}
	return s
}

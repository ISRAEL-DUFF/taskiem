package publicweb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Hire (docs/spec/fronts.md §6, F5): the dates-and-quantity field. The
// customer picks an item from the front's list, a first and a last day,
// and how many; the server prices it from the list's copy (the rate per
// day, times the days, times how many), and the database takes the claim
// with the submission, refusing more than is free for those days.

// MaxHireDays is the longest a hire may run, and HireAheadDays how far
// ahead it may start.
const (
	MaxHireDays   = 90
	HireAheadDays = 365
)

// ErrNotFree refuses a hire beyond what is free for its days.
var ErrNotFree = errors.New("publicweb: not that many are free for those days")

// ErrHeld refuses a claim from a phone number or an address that already
// holds as much as it may without paying or being confirmed.
var ErrHeld = errors.New("publicweb: too much is held unpaid already")

// What one phone number may hold at a storefront that is neither paid
// for nor confirmed: HeldClaims requests at once, and, of tickets or
// places, HeldOrders orders' worth. One address may hold three times
// each, since many people can share one (taskiem_public_claim_held).
const (
	HeldClaims = 3
	HeldOrders = 2
)

// SpaceHeldDays is how many days of one space a phone number may hold
// that are neither paid for nor confirmed; an address may hold twice
// that. So one request is for no more.
const SpaceHeldDays = 30

// HeldShare is how many of a hire item, of which there are capacity, a
// phone number may hold for the same days that are neither paid for nor
// confirmed: a quarter, and never fewer than five (or all there is, when
// that is fewer). An address may hold twice that. One request is for no
// more, so a single unanswered request cannot hold a whole stock.
// taskiem_public_claim_held works it out the same way.
func HeldShare(capacity int) int {
	return max((capacity+3)/4, min(capacity, 5), 1)
}

// Holder says who takes a claim, for those limits: keyed hashes of the
// phone number and the client address, and the limits themselves. The
// zero Holder is not counted.
type Holder struct {
	Phone, Addr []byte
	MaxClaims   int
	MaxQty      int // of one list's items; 0 for no limit
}

// holder is who sends a form that takes a claim. The address's hash does
// not change by the day, as the one that paces forms does: what an
// address holds today still counts against it tomorrow.
func (s *Server) holder(r *http.Request, phone string, act storefront.PublicAction) Holder {
	if p, ok := pii.Canonical("phone", phone).(string); ok {
		phone = p
	}
	m := hmac.New(sha256.New, s.ipHashKey())
	m.Write([]byte("held claim phone\x00" + phone))
	a := hmac.New(sha256.New, s.ipHashKey())
	a.Write([]byte("held claim address\x00" + s.clientKey(r)))
	h := Holder{Phone: m.Sum(nil)[:16], Addr: a.Sum(nil)[:16], MaxClaims: HeldClaims}
	if act.Kind == "tickets" || act.Kind == "class" {
		h.MaxQty = HeldOrders * maxPerOrder(act)
	}
	return h
}

// claimHeld marks a claim just taken, in its transaction, with who took
// it; ErrHeld when they hold too much already.
func claimHeld(ctx context.Context, tx pgx.Tx, reference string, who Holder) error {
	if who.Phone == nil || who.Addr == nil {
		return nil
	}
	_, err := tx.Exec(ctx, `SELECT taskiem_public_claim_held($1, $2, $3, $4, $5)`, reference, who.Phone, who.Addr, who.MaxClaims, who.MaxQty)
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23P01" && pe.ConstraintName == "storefront_claims_held" {
		return ErrHeld
	}
	return err
}

// Claim takes a hire's claim and records its sealed submission at once:
// ref is the first reference made for idem, ok false when the action is
// not open; ErrNotFree, ErrHeld and ErrReferenceTaken refuse it.
type Claim func(ctx context.Context, action uuid.UUID, reference string, idem, statusHash, payload []byte, h storefront.Hired, who Holder) (ref string, ok bool, err error)

// DBClaim claims with taskiem_public_claim, and counts the claim against
// who took it with taskiem_public_claim_held, in one transaction.
func DBClaim(pool *pgxpool.Pool) Claim {
	return func(ctx context.Context, action uuid.UUID, reference string, idem, statusHash, payload []byte, h storefront.Hired, who Holder) (string, bool, error) {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return "", false, err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		var ref *string
		err = tx.QueryRow(ctx, `SELECT taskiem_public_claim($1, $2, $3, $4, $5, $6, $7, $8, $9)`, action, reference, idem, statusHash, payload,
			h.ItemID, h.Qty, h.From, h.Until).Scan(&ref)
		var pe *pgconn.PgError
		if errors.As(err, &pe) {
			switch {
			case pe.Code == "23505" && pe.ConstraintName == "storefront_inbox_reference_key":
				return "", false, ErrReferenceTaken
			case pe.Code == "23P01":
				return "", false, ErrNotFree
			}
		}
		if err != nil {
			return "", false, err
		}
		if ref == nil {
			return "", false, nil
		}
		if err := claimHeld(ctx, tx, *ref, who); err != nil {
			return "", false, err
		}
		return *ref, true, tx.Commit(ctx)
	}
}

// hireView is the hire field as the form shows it, or a space's: a
// space by the day takes a first and a last day, by the hour a day and
// the hours from and to.
type hireView struct {
	Items         []hireItem
	From, To, Qty string
	Min, Max      string // the dates the pickers allow
	Deposit       string // "half the price is paid to confirm", or ""
	// A space's (fronts F5): its calendar's grain and hours.
	Space           bool
	Hourly          bool
	Day             string
	FromHours       []hourOption
	ToHours         []hourOption
	MinHours, Opens string
	cal             storefront.Calendar
	// A ticket's or a class's (fronts F6): how many one order may take,
	// the fee's instalment choice, and a full class's waiting list.
	Count       bool
	MaxPerOrder int
	Plans       []hourOption
	Waitlist    bool
}

type hourOption struct {
	Value, Label string
	Selected     bool
}

type hireItem struct {
	ID, Label string
	Selected  bool
}

// hireField is the field for a front's list: the items that can be
// hired (available, with a rate and some to hire).
func hireField(items []storefront.Item, now time.Time, depositPercent int) *hireView {
	h := &hireView{Qty: "1"}
	for _, it := range items {
		if it.Available && it.PriceKobo != nil && *it.PriceKobo > 0 && it.Capacity > 0 {
			h.Items = append(h.Items, hireItem{ID: it.ID, Label: it.Name + ", " + storefront.FormatNaira(*it.PriceKobo) + " a day"})
		}
	}
	today := now.In(storefront.Lagos)
	h.Min = today.Format(time.DateOnly)
	h.Max = today.AddDate(0, 0, HireAheadDays).Format(time.DateOnly)
	if depositPercent > 0 && depositPercent < 100 {
		h.Deposit = strconv.Itoa(depositPercent) + "% of the price is paid to confirm, the rest when the items come back."
	}
	return h
}

// keep copies the hire field's answers back into the form.
func (h *hireView) keep(v url.Values) {
	h.From, h.To = v.Get("hire_from"), v.Get("hire_to")
	if q := strings.TrimSpace(v.Get("hire_qty")); q != "" {
		h.Qty = q
	}
	for i := range h.Items {
		h.Items[i].Selected = h.Items[i].ID == v.Get("hire_item")
	}
	h.Day = v.Get("hire_day")
	for i := range h.FromHours {
		h.FromHours[i].Selected = h.FromHours[i].Value == v.Get("hire_start")
	}
	for i := range h.ToHours {
		h.ToHours[i].Selected = h.ToHours[i].Value == v.Get("hire_end")
	}
}

// checkHire reads the hire field into the submission: the item from the
// list's copy, whole days in Lagos from the first to the last, how many,
// and the price at the item's rate per day; msg says what to fix.
func checkHire(v url.Values, items []storefront.Item, act storefront.PublicAction, now time.Time, sub *storefront.Submission) string {
	var it *storefront.Item
	for i := range items {
		if items[i].ID == v.Get("hire_item") {
			it = &items[i]
		}
	}
	if it == nil || !it.Available || it.PriceKobo == nil || *it.PriceKobo <= 0 || it.Capacity <= 0 {
		return "Choose what you want to hire."
	}
	from, err1 := time.ParseInLocation(time.DateOnly, strings.TrimSpace(v.Get("hire_from")), storefront.Lagos)
	to, err2 := time.ParseInLocation(time.DateOnly, strings.TrimSpace(v.Get("hire_to")), storefront.Lagos)
	if err1 != nil || err2 != nil {
		return "Choose the first and the last day of the hire."
	}
	today := now.In(storefront.Lagos)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, storefront.Lagos)
	switch {
	case from.Before(today):
		return "The first day cannot be in the past."
	case to.Before(from):
		return "The last day is before the first."
	case from.After(today.AddDate(0, 0, HireAheadDays)):
		return "That is too far ahead to hire."
	}
	until := to.AddDate(0, 0, 1)
	days := int(until.Sub(from).Hours()/24 + 0.5)
	if days > MaxHireDays {
		return "A hire is at most " + strconv.Itoa(MaxHireDays) + " days."
	}
	qty, err := strconv.Atoi(strings.TrimSpace(v.Get("hire_qty")))
	if err != nil || qty < 1 {
		return "Say how many you want."
	}
	if qty > it.Capacity {
		return "There are only " + strconv.Itoa(it.Capacity) + " to hire."
	}
	if share := HeldShare(it.Capacity); qty > share {
		return "You can ask for at most " + strconv.Itoa(share) + " of these at once here. For more, ask the business."
	}
	rate := *it.PriceKobo
	total := rate * int64(days) * int64(qty)
	sub.Kind = "hire"
	sub.Hire = &storefront.Hired{ItemID: it.ID, Item: it.Name, Qty: qty, From: from, To: to, Until: until, Days: days}
	sub.Basket = []storefront.Line{{ID: it.ID, Name: it.Name, Quantity: qty * days, PriceKobo: rate, LineKobo: total}}
	sub.TotalKobo = total
	if act.DepositPercent > 0 && act.DepositPercent < 100 {
		sub.DepositKobo = (total*int64(act.DepositPercent) + 99) / 100
	}
	return ""
}

// recordHire seals a hire and takes its claim, with a new reference if
// the one drawn is taken.
func (s *Server) recordHire(ctx context.Context, sf uuid.UUID, slug string, act storefront.PublicAction, idem [32]byte, sub storefront.Submission, who Holder) (string, bool, error) {
	if s.Claim == nil || act.ID == nil {
		return "", false, nil
	}
	hash := storefront.StatusHash(sub.StatusKey)
	for range 3 {
		ref := storefront.NewReference(slug)
		payload, err := storefront.SealSubmission(s.InboxKey, sf, ref, sub)
		if err != nil {
			return "", false, err
		}
		got, ok, err := s.Claim(ctx, *act.ID, ref, idem[:], hash, payload, *sub.Hire, who)
		if errors.Is(err, ErrReferenceTaken) {
			continue
		}
		return got, ok, err
	}
	return "", false, ErrReferenceTaken
}

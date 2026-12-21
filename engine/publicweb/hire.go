package publicweb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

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

// NotFree is ErrNotFree naming the line that is short, and how many of
// it are free (shopping plan P6b): an order of several is refused whole.
type NotFree struct {
	Item string
	Free int
}

func (e NotFree) Error() string { return ErrNotFree.Error() + ": " + e.Item }
func (e NotFree) Unwrap() error { return ErrNotFree }

// Claim takes a hire's claims, a line each, and records its sealed
// submission at once: ref is the first reference made for idem, ok false
// when the action is not open; ErrNotFree (as NotFree where the line is
// known) and ErrReferenceTaken refuse it, taking nothing.
type Claim func(ctx context.Context, action uuid.UUID, reference string, idem, statusHash, payload []byte, h storefront.Hired) (ref string, ok bool, err error)

// DBClaim claims with taskiem_public_claim_lines, every line or none.
func DBClaim(pool *pgxpool.Pool) Claim {
	return func(ctx context.Context, action uuid.UUID, reference string, idem, statusHash, payload []byte, h storefront.Hired) (string, bool, error) {
		var ref *string
		var items []string
		var qtys []int
		for _, l := range h.Claims() {
			items, qtys = append(items, l.ItemID), append(qtys, l.Qty)
		}
		err := pool.QueryRow(ctx, `SELECT taskiem_public_claim_lines($1, $2, $3, $4, $5, $6, $7, $8, $9)`, action, reference, idem, statusHash, payload,
			items, qtys, h.From, h.Until).Scan(&ref)
		var pe *pgconn.PgError
		if errors.As(err, &pe) {
			switch {
			case pe.Code == "23505" && pe.ConstraintName == "storefront_inbox_reference_key":
				return "", false, ErrReferenceTaken
			case pe.Code == "23P01" && pe.Detail != "":
				free, _ := strconv.Atoi(pe.Hint)
				return "", false, NotFree{Item: pe.Detail, Free: free}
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
		return *ref, true, nil
	}
}

// Taken counts how many of each item of an action's list are claimed
// between two times (shopping plan F8): the most claimed at once at the
// busiest moment, as the claim counts (taskiem_claims_peak), so what is
// shown free can be claimed; two hires that never meet do not add up.
type Taken func(ctx context.Context, action uuid.UUID, from, until time.Time) (map[string]int, error)

// DBTaken counts with taskiem_public_taken.
func DBTaken(pool *pgxpool.Pool) Taken {
	return func(ctx context.Context, action uuid.UUID, from, until time.Time) (map[string]int, error) {
		rows, err := pool.Query(ctx, `SELECT item_id, greatest(starts_at, $2), least(until_at, $3), qty FROM taskiem_public_taken($1, $2, $3)`, action, from, until)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		// Times clamped to those asked: a ticket's or a class's claim runs
		// from -infinity to infinity, which no time.Time holds.
		claims := map[string][]heldSpan{}
		for rows.Next() {
			var id string
			var c heldSpan
			if err := rows.Scan(&id, &c.from, &c.until, &c.n); err != nil {
				return nil, err
			}
			claims[id] = append(claims[id], c)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		out := map[string]int{}
		for id, cs := range claims {
			out[id] = peakHeld(cs, from, until)
		}
		return out, nil
	}
}

// heldSpan is a claim's times and how many it holds.
type heldSpan struct {
	from, until time.Time
	n           int
}

// peakHeld is the most held at once between from and until: the sum of
// the claims over each moment one starts (or from), the busiest of them.
func peakHeld(cs []heldSpan, from, until time.Time) int {
	at := []time.Time{from}
	for _, c := range cs {
		if c.from.After(from) && c.from.Before(until) {
			at = append(at, c.from)
		}
	}
	most := 0
	for _, t := range at {
		n := 0
		for _, c := range cs {
			if !c.from.After(t) && t.Before(c.until) {
				n += c.n
			}
		}
		most = max(most, n)
	}
	return most
}

// Always: a ticket's or a class's claim, counted whenever it is.
var (
	alwaysFrom  = time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	alwaysUntil = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
)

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
	// Free is where a hire's form asks what is free for its dates, as
	// they are chosen (shopping plan F8), for the action.
	Free   string
	action uuid.UUID
}

type hourOption struct {
	Value, Label string
	Selected     bool
}

// hireItem is an item of the list: a space's choice (ID, Label), or a
// hire's, a ticket's or a class's line, with how many (shopping plan
// P6b) and how many are free (F8).
type hireItem struct {
	ID, Label string
	Selected  bool
	N         int
	Name      string
	Price     string // "₦5,000"
	Unit      string // "a day", or ""
	When      string // an event's or a class's day and place
	PriceKobo int64
	Qty       int
	Max       int    // the most this order may take
	Left      string // "8 free for those days", "3 left"
	Full      bool
	Waitlist  string // a full class's waiting list
	Small     string // the item's photo
	capacity  int
}

// hireField is the field for a front's list: the items that can be
// hired (available, with a rate and some to hire), a line each.
func hireField(items []storefront.Item, now time.Time, depositPercent int) *hireView {
	h := &hireView{Qty: "1"}
	for _, it := range items {
		if it.Available && it.PriceKobo != nil && *it.PriceKobo > 0 && it.Capacity > 0 {
			h.Items = append(h.Items, hireItem{ID: it.ID, Label: it.Name + ", " + storefront.FormatNaira(*it.PriceKobo) + " a day",
				N: len(h.Items), Name: it.Name, Price: storefront.FormatNaira(*it.PriceKobo), Unit: "a day", PriceKobo: *it.PriceKobo,
				Max: min(it.Capacity, maxQuantity*5), Left: strconv.Itoa(it.Capacity) + " to hire", Small: it.Photo.Near(320), capacity: it.Capacity})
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
		if n, err := strconv.Atoi(strings.TrimSpace(v.Get(hireQty + h.Items[i].ID))); err == nil && n > 0 && n <= h.Items[i].Max {
			h.Items[i].Qty = n
		}
	}
	h.Day = v.Get("hire_day")
	for i := range h.FromHours {
		h.FromHours[i].Selected = h.FromHours[i].Value == v.Get("hire_start")
	}
	for i := range h.ToHours {
		h.ToHours[i].Selected = h.ToHours[i].Value == v.Get("hire_end")
	}
}

// maxClaimLines is the most lines one hire, ticket or class order takes:
// taskiem_public_claim_lines takes up to 30 (said here, so it is never a
// refusal the customer cannot put right).
const maxClaimLines = 30

// hireQty names a line's how-many field: h.<item id> (shopping plan
// P6b).
const hireQty = "h."

// pickLine is a line the customer asked for: an item and how many.
type pickLine struct {
	it  storefront.Item
	qty int
}

// hireLines reads the lines asked for: each item of the list with a
// how-many above nought, in the list's order; or, from a form sent before
// lines, its one item (hire_item, hire_qty). bad is a line that cannot be
// read, cleared.
func hireLines(v url.Values, items []storefront.Item) (lines []pickLine, bad string) {
	seen := map[string]bool{}
	for _, it := range items {
		raw := strings.TrimSpace(v.Get(hireQty + it.ID))
		if seen[it.ID] || raw == "" {
			continue
		}
		seen[it.ID] = true
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return nil, it.Name
		}
		// None of it ("0", "00", "+0"): no line.
		if n == 0 {
			continue
		}
		lines = append(lines, pickLine{it: it, qty: n})
	}
	if len(lines) == 0 && v.Get("hire_item") != "" {
		for _, it := range items {
			if it.ID == v.Get("hire_item") {
				n, err := strconv.Atoi(strings.TrimSpace(v.Get("hire_qty")))
				if err != nil || n < 1 {
					return nil, it.Name
				}
				return []pickLine{{it: it, qty: n}}, ""
			}
		}
	}
	return lines, ""
}

// hired is the submission's lines, claimed together: the first is its
// item, and Lines holds them all where there are several.
func hired(lines []pickLine) storefront.Hired {
	h := storefront.Hired{ItemID: lines[0].it.ID, Item: lines[0].it.Name, Qty: lines[0].qty}
	if len(lines) > 1 {
		for _, l := range lines {
			h.Lines = append(h.Lines, storefront.HiredLine{ItemID: l.it.ID, Item: l.it.Name, Qty: l.qty})
		}
	}
	return h
}

// checkHire reads the hire field into the submission: the lines from the
// list's copy, one set of whole days in Lagos from the first to the last
// for them all, and each line's price at its rate per day; msg says what
// to fix.
func checkHire(v url.Values, items []storefront.Item, act storefront.PublicAction, now time.Time, sub *storefront.Submission) string {
	lines, bad := hireLines(v, items)
	if bad != "" {
		return "Say how many " + bad + " you want."
	}
	if len(lines) == 0 {
		return "Choose what you want to hire, and how many."
	}
	if len(lines) > maxClaimLines {
		return fmt.Sprintf("A hire can have up to %d different items.", maxClaimLines)
	}
	for _, l := range lines {
		if it := l.it; !it.Available || it.PriceKobo == nil || *it.PriceKobo <= 0 || it.Capacity <= 0 {
			return it.Name + " cannot be hired right now. Please choose something else."
		}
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
	var total int64
	sub.Basket = nil
	for _, l := range lines {
		if l.qty > l.it.Capacity {
			return "There are only " + strconv.Itoa(l.it.Capacity) + " " + l.it.Name + " to hire."
		}
		rate := *l.it.PriceKobo
		line := rate * int64(days) * int64(l.qty)
		total += line
		sub.Basket = append(sub.Basket, storefront.Line{ID: l.it.ID, Name: l.it.Name, Quantity: l.qty * days, PriceKobo: rate, LineKobo: line})
	}
	sub.Kind = "hire"
	h := hired(lines)
	h.From, h.To, h.Until, h.Days = from, to, until, days
	sub.Hire = &h
	// Delivery, chosen with the details, is added to the total there.
	sub.TotalKobo += total
	if act.DepositPercent > 0 && act.DepositPercent < 100 {
		sub.DepositKobo = (sub.TotalKobo*int64(act.DepositPercent) + 99) / 100
	}
	return ""
}

// notFreeMsg says which line is short, and how many of it are free.
func notFreeMsg(nf NotFree, items []storefront.Item, kind string) string {
	name := nf.Item
	for _, it := range items {
		if it.ID == nf.Item {
			name = it.Name
		}
	}
	are := func(n int, one, many string) string {
		if n == 1 {
			return "only 1 " + one + " is"
		}
		return "only " + strconv.Itoa(n) + " " + many + " are"
	}
	switch kind {
	case "tickets":
		if nf.Free == 0 {
			return name + " is sold out. Take it out, or choose another event."
		}
		return name + ": " + are(nf.Free, "ticket", "tickets") + " left. Choose fewer."
	case "class":
		if nf.Free == 0 {
			return name + " is full. Take it out, or choose another class."
		}
		return name + ": " + are(nf.Free, "place", "places") + " left. Choose fewer."
	}
	if nf.Free == 0 {
		return name + " is not free for those days. Take it out, or choose other days."
	}
	return strings.Replace(name+": "+are(nf.Free, "", ""), "  ", " ", 1) + " free for those days. Choose fewer, or other days."
}

// recordHire seals a hire and takes its claim, with a new reference if
// the one drawn is taken.
func (s *Server) recordHire(ctx context.Context, sf uuid.UUID, slug string, act storefront.PublicAction, idem [32]byte, sub storefront.Submission) (string, bool, error) {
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
		got, ok, err := s.Claim(ctx, *act.ID, ref, idem[:], hash, payload, *sub.Hire)
		if errors.Is(err, ErrReferenceTaken) {
			continue
		}
		return got, ok, err
	}
	return "", false, ErrReferenceTaken
}

// taken is how many of each item of act's list are claimed between two
// times, or nil when that cannot be said (no lookup, or it failed: the
// claim still refuses what is not free).
func (s *Server) taken(ctx context.Context, act storefront.PublicAction, from, until time.Time) map[string]int {
	if s.Taken == nil || act.ID == nil {
		return nil
	}
	got, err := s.Taken(ctx, *act.ID, from, until)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Warn("public host: taken", "action", *act.ID, "err", err)
		}
		return nil
	}
	return got
}

// hireDates are a hire's first day and the midnight after its last, from
// the form's fields; ok is false until both are chosen, in order.
func hireDates(from, to string) (time.Time, time.Time, bool) {
	f, err1 := time.ParseInLocation(time.DateOnly, strings.TrimSpace(from), storefront.Lagos)
	t, err2 := time.ParseInLocation(time.DateOnly, strings.TrimSpace(to), storefront.Lagos)
	if err1 != nil || err2 != nil || t.Before(f) || t.Sub(f) > MaxHireDays*24*time.Hour {
		return time.Time{}, time.Time{}, false
	}
	return f, t.AddDate(0, 0, 1), true
}

// hireFree says on each line of a hire how many are free for its dates,
// once they are chosen (shopping plan F8).
func (s *Server) hireFree(ctx context.Context, h *hireView) {
	if h.Count || h.Space || h.action == uuid.Nil {
		return
	}
	from, until, ok := hireDates(h.From, h.To)
	if !ok {
		return
	}
	id := h.action
	taken := s.taken(ctx, storefront.PublicAction{ID: &id}, from, until)
	if taken == nil {
		return
	}
	for i := range h.Items {
		h.Items[i].freeFor(taken)
	}
}

// freeFor sets a hire's line by what is free of it: capacity less taken.
func (x *hireItem) freeFor(taken map[string]int) {
	free := max(x.capacity-taken[x.ID], 0)
	x.Max = min(free, maxQuantity*5)
	x.Full = free == 0
	x.Left = strconv.Itoa(free) + " free for those days"
	if x.Full {
		x.Left = "None free for those days"
	}
}

// serveFree answers a hire form's script with what is free of each item
// for the dates asked: {"items": {"<id>": n}}; nothing when the dates are
// not a hire's.
func (s *Server) serveFree(w http.ResponseWriter, r *http.Request, h *hireView) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	out := map[string]map[string]int{"items": {}}
	if from, until, ok := hireDates(r.URL.Query().Get("from"), r.URL.Query().Get("to")); ok && h.action != uuid.Nil {
		id := h.action
		if taken := s.taken(r.Context(), storefront.PublicAction{ID: &id}, from, until); taken != nil {
			for _, x := range h.Items {
				out["items"][x.ID] = max(x.capacity-taken[x.ID], 0)
			}
		}
	}
	_ = json.NewEncoder(w).Encode(out)
}

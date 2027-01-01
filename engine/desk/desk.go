// Package desk is the order desk of the E-commerce area
// (docs/spec/ecommerce.md §5, decision 0075): each order of an order form
// on the desk is given to one sales person, who confirms it with the buyer
// or cancels it. The desk records who holds an order and their answer; the
// order itself is the storefront's, and its status changes only by the
// steps of its workflow, which waits for the answer (AnsweredSignal).
//
// A sales person sees the orders given to them and no others. A manager
// (desk.manage) sees every order on the desk, gives one to someone and
// takes it back.
//
// Phase E0 holds: giving an order by rotation or by hand, Confirmed and
// Cancelled, and the audit of a buyer's details opened. Not reached, Not
// now, call-backs, passing on and lapsing are E1.
package desk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// AnsweredSignal is the event a workflow's signal step waits for after
// giving an order to the desk, correlated by the order's reference. Its
// payload is {"reference", "status": confirmed|cancelled, "reason", "by"}.
const AnsweredSignal = "desk.answered"

// The states of an order on the desk.
const (
	StateNew       = "new"
	StateConfirmed = "confirmed"
	StateCancelled = "cancelled"
)

// Reasons are why a sales person cancels an order (§5.2), in the order
// the page lists them.
var Reasons = []string{"changed_mind", "price", "mistake", "wrong_number", "already_bought", "fake"}

var (
	// ErrNoOrder is an order that is not on the desk, or not one the
	// person may see: the two read the same, so a sales person learns
	// nothing of another's orders.
	ErrNoOrder = errors.New("desk: no such order on the desk")
	// ErrAnswered is an order already confirmed or cancelled.
	ErrAnswered = errors.New("desk: the order was answered already")
	// ErrInvalid is an answer, a reason or a person that cannot be.
	ErrInvalid = errors.New("desk: invalid")
)

// Entry is one order on the desk.
type Entry struct {
	OrderID   uuid.UUID  `json:"order_id"`
	Reference string     `json:"reference"`
	State     string     `json:"state"`
	Reason    string     `json:"reason,omitempty"`
	Holder    *uuid.UUID `json:"holder_id"`
	// HolderName is the holder's name as the business knows them.
	HolderName string     `json:"holder_name,omitempty"`
	GivenAt    *time.Time `json:"given_at"`
	AnsweredAt *time.Time `json:"answered_at"`
	CreatedAt  time.Time  `json:"created_at"`
	// Attempts is how many times the buyer was called and not reached.
	Attempts int `json:"attempts"`
	// CallAt is when an order put aside (not reached, or wanted on a
	// later day) comes back to its holder; nil when it is to call now.
	CallAt *time.Time `json:"call_at"`
	// CallWhy is why it was last put aside: not_reached or not_now.
	CallWhy string `json:"call_why,omitempty"`
	// Delivery is what became of a confirmed order's delivery that could
	// not be made: failed (to try again or close), retry (to go out again
	// at RetryAt), closed. "" when no delivery has failed.
	Delivery       string     `json:"delivery,omitempty"`
	DeliveryReason string     `json:"delivery_reason,omitempty"`
	DeliveryTries  int        `json:"delivery_tries"`
	RetryAt        *time.Time `json:"retry_at,omitempty"`
	// Hold is the mark an order is held with (ecommerce §6.2): blocked,
	// again or not_taken; HoldRef the other order of "again", HoldCount
	// how many were not taken before. Released: a manager let it through.
	Hold      string `json:"hold,omitempty"`
	HoldRef   string `json:"hold_ref,omitempty"`
	HoldCount int    `json:"hold_count,omitempty"`
	Released  bool   `json:"released,omitempty"`
	// The order, as the desk shows it without the buyer's details.
	Summary    string `json:"summary"`
	TotalKobo  int64  `json:"total_kobo"`
	Fulfilment string `json:"fulfilment,omitempty"`
	Zone       string `json:"zone,omitempty"`
	Payment    string `json:"payment"`
	Source     string `json:"source,omitempty"`
	// SourceName is the name the business gave the source word (desk
	// sources), so a sales person sees "Facebook December", not its word.
	SourceName string    `json:"source_name,omitempty"`
	Status     string    `json:"status"`
	OrderedAt  time.Time `json:"ordered_at"`
	// Paid: the buyer owes nothing. DiscountKobo is what a discount code
	// (DiscountCode) took off; the total is after it.
	Paid         bool   `json:"paid"`
	DiscountKobo int64  `json:"discount_kobo,omitempty"`
	DiscountCode string `json:"discount_code,omitempty"`
	// OutsideRef is the order's number in the tool or the file it came
	// from ("1045"); "" for an order of the business's own forms.
	OutsideRef string `json:"outside_ref,omitempty"`
}

// Person is someone an order can be given to.
type Person struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// Open is how many unanswered orders they hold.
	Open int `json:"open"`
	// In is whether they are clocked in now. Away is true when the desk's
	// people clock in and this one is out: they are given nothing.
	In   bool `json:"in"`
	Away bool `json:"away"`
}

// Desk gives and answers orders with its own transactions; the Tx
// functions below do the same inside a caller's.
type Desk struct{ Pool *pgxpool.Pool }

// Give puts an order on the desk and gives it to a person: the one named,
// or the next by rotation. It is safe to call again for the same order:
// the entry is answered as it stands.
func (d *Desk) Give(ctx context.Context, tenant uuid.UUID, reference string, to *uuid.UUID, by string) (Entry, error) {
	var out Entry
	err := db.InTenantTx(ctx, d.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		out, err = GiveTx(ctx, tx, tenant, reference, to, by)
		return err
	})
	return out, err
}

// GiveTx is Give in the caller's transaction.
func GiveTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, to *uuid.UUID, by string) (Entry, error) {
	reference = strings.TrimSpace(reference)
	var order uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, reference).Scan(&order); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNoOrder
		}
		return Entry{}, err
	}
	// One giver at a time for a business, so two orders arriving together
	// do not both go to the person who held the fewest.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('desk:' || $1::text, 0))`, tenant.String()); err != nil {
		return Entry{}, err
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM desk_orders WHERE tenant_id = $1 AND order_id = $2)`, tenant, order).Scan(&exists); err != nil {
		return Entry{}, err
	}
	if exists {
		return getTx(ctx, tx, tenant, reference)
	}
	held, err := holdTx(ctx, tx, tenant, order)
	if err != nil {
		return Entry{}, err
	}
	holder := to
	switch {
	case held.mark == HoldBlocked:
		// Not given to anyone until a manager releases it.
		holder = nil
	case holder != nil:
		if ok, err := mayWorkTx(ctx, tx, tenant, *holder); err != nil {
			return Entry{}, err
		} else if !ok {
			return Entry{}, fmt.Errorf("%w: that person does not work the desk", ErrInvalid)
		}
	case held.mark == HoldAgain && held.with != nil:
		// The same order again goes to whoever has the first.
		holder = held.with
	default:
		next, err := nextTx(ctx, tx, tenant)
		if err != nil {
			return Entry{}, err
		}
		holder = next
	}
	var givenAt *time.Time
	if holder != nil {
		now := time.Now().UTC()
		givenAt = &now
	}
	if _, err := tx.Exec(ctx, `INSERT INTO desk_orders (tenant_id, order_id, reference, holder, given_at, given_by, hold, hold_ref, hold_count) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		tenant, order, reference, holder, givenAt, by, held.mark, held.ref, held.count); err != nil {
		return Entry{}, err
	}
	if held.mark != "" {
		if err := eventTx(ctx, tx, tenant, order, "held", nil, "system:desk", map[string]any{"why": held.mark, "ref": held.ref, "count": held.count}); err != nil {
			return Entry{}, err
		}
	}
	if err := eventTx(ctx, tx, tenant, order, "given", holder, by, map[string]any{"how": how(to)}); err != nil {
		return Entry{}, err
	}
	return getTx(ctx, tx, tenant, reference)
}

func how(to *uuid.UUID) string {
	if to != nil {
		return "by hand"
	}
	return "rotation"
}

// PassTx gives an order that is still new to another person (a manager's
// hand), or to nobody when to is nil.
func PassTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, to *uuid.UUID, by string) (Entry, error) {
	e, err := getTx(ctx, tx, tenant, strings.TrimSpace(reference))
	if err != nil {
		return Entry{}, err
	}
	if e.State != StateNew {
		return Entry{}, ErrAnswered
	}
	if to != nil {
		if ok, err := mayWorkTx(ctx, tx, tenant, *to); err != nil {
			return Entry{}, err
		} else if !ok {
			return Entry{}, fmt.Errorf("%w: that person does not work the desk", ErrInvalid)
		}
	}
	// Given by hand from a blocked number, it is let through: the person
	// could not answer it otherwise. Taken back, it stays with the managers
	// (GiveUnheldTx leaves it), who know of it already.
	if _, err := tx.Exec(ctx, `UPDATE desk_orders SET holder = $3, given_at = CASE WHEN $3::uuid IS NULL THEN NULL ELSE now() END, given_by = $4,
			opened_at = NULL, told_at = CASE WHEN $3::uuid IS NULL THEN now() END,
			released_at = CASE WHEN $3::uuid IS NOT NULL AND hold = 'blocked' THEN COALESCE(released_at, now()) ELSE released_at END,
			released_by = CASE WHEN $3::uuid IS NOT NULL AND hold = 'blocked' AND released_at IS NULL THEN $4 ELSE released_by END
		WHERE tenant_id = $1 AND order_id = $2`, tenant, e.OrderID, to, by); err != nil {
		return Entry{}, err
	}
	if err := eventTx(ctx, tx, tenant, e.OrderID, "given", to, by, map[string]any{"how": "by hand", "from": e.Holder}); err != nil {
		return Entry{}, err
	}
	return getTx(ctx, tx, tenant, e.Reference)
}

// AnswerTx records a person's answer to an order: confirmed or cancelled,
// a cancel with one of Reasons. The person must hold the order, or manage
// the desk. The caller tells the order's workflow once its transaction
// commits (AnsweredSignal).
func AnswerTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID, manages bool, answer, reason string) (Entry, error) {
	if answer != StateConfirmed && answer != StateCancelled {
		return Entry{}, fmt.Errorf("%w: an answer is confirmed or cancelled", ErrInvalid)
	}
	if answer == StateCancelled && !validReason(reason) {
		return Entry{}, fmt.Errorf("%w: say why it was cancelled: %s", ErrInvalid, strings.Join(Reasons, ", "))
	}
	if answer == StateConfirmed {
		reason = ""
	}
	e, err := forTx(ctx, tx, tenant, strings.TrimSpace(reference), user, manages)
	if err != nil {
		return Entry{}, err
	}
	if e.State != StateNew {
		return Entry{}, ErrAnswered
	}
	tag, err := tx.Exec(ctx, `UPDATE desk_orders SET state = $3, reason = $4, answered_by = $5, answered_at = now(), call_at = NULL
		WHERE tenant_id = $1 AND order_id = $2 AND state = 'new'`, tenant, e.OrderID, answer, reason, user)
	if err != nil {
		return Entry{}, err
	}
	if tag.RowsAffected() == 0 {
		return Entry{}, ErrAnswered
	}
	if err := eventTx(ctx, tx, tenant, e.OrderID, "answered", &user, "user:"+user.String(), map[string]any{"answer": answer, "reason": reason}); err != nil {
		return Entry{}, err
	}
	return getTx(ctx, tx, tenant, e.Reference)
}

func validReason(r string) bool {
	for _, x := range Reasons {
		if x == r {
			return true
		}
	}
	return false
}

// Filter narrows List.
type Filter struct {
	// Holder is whose orders: a sales person's own. Nil is everyone's, for
	// a manager.
	Holder *uuid.UUID
	// State is new, confirmed or cancelled; "" is every state.
	State string
	// Waiting, with State new: true is the orders put aside to call back,
	// false those to call now; nil is both. Either leaves out an order held
	// from a blocked number until a manager lets it through: nobody calls
	// it, and it shows under Only "held".
	Waiting *bool
	// Only narrows to "held" (blocked and not released) or "failed"
	// (a delivery that could not be made, to try again or close).
	Only  string
	Limit int
}

// ListTx lists orders on the desk, the newest first.
func ListTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f Filter) ([]Entry, error) {
	if f.State != "" && f.State != StateNew && f.State != StateConfirmed && f.State != StateCancelled {
		return nil, fmt.Errorf("%w: a state is new, confirmed or cancelled", ErrInvalid)
	}
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 100
	}
	rows, err := tx.Query(ctx, entrySQL+` WHERE d.tenant_id = $1 AND ($2::uuid IS NULL OR d.holder = $2) AND ($3 = '' OR d.state = $3)
		  AND ($5::boolean IS NULL OR (d.state = 'new' AND (d.call_at IS NOT NULL) = $5 AND NOT (d.hold = 'blocked' AND d.released_at IS NULL)))
		  AND ($6 = '' OR ($6 = 'held' AND d.hold = 'blocked' AND d.released_at IS NULL AND d.state = 'new')
		       OR ($6 = 'failed' AND d.delivery IN ('failed', 'retry')))
		ORDER BY (d.hold <> '' AND d.released_at IS NULL), d.created_at DESC, d.order_id LIMIT $4`, tenant, f.Holder, f.State, f.Limit, f.Waiting, f.Only)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) { return scan(r) })
}

// ForTx is one order as the person may see it: their own, or any for a
// manager. Another person's order reads as ErrNoOrder.
func ForTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID, manages bool) (Entry, error) {
	return forTx(ctx, tx, tenant, strings.TrimSpace(reference), user, manages)
}

func forTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID, manages bool) (Entry, error) {
	e, err := getTx(ctx, tx, tenant, reference)
	if err != nil {
		return Entry{}, err
	}
	if !manages && (e.Holder == nil || *e.Holder != user) {
		return Entry{}, ErrNoOrder
	}
	return e, nil
}

// OpenedTx records that the person opened the buyer's details of an order
// they may see, once per person and order; first reports whether this was
// the first time, which the caller audits.
func OpenedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, e Entry, user uuid.UUID) (first bool, err error) {
	first, err = ShownTx(ctx, tx, tenant, e.OrderID, user)
	if err != nil {
		return false, err
	}
	if e.Holder != nil && *e.Holder == user {
		if _, err := tx.Exec(ctx, `UPDATE desk_orders SET opened_at = COALESCE(opened_at, now()) WHERE tenant_id = $1 AND order_id = $2`, tenant, e.OrderID); err != nil {
			return false, err
		}
	}
	return first, nil
}

// ShownTx records that a person was shown an order's buyer's details
// (they opened it, or its card was sent to their chat), once per person
// and order; first is true the first time. It does not count as the
// holder opening the order: a card sent is not a card read.
func ShownTx(ctx context.Context, tx pgx.Tx, tenant, order, user uuid.UUID) (first bool, err error) {
	tag, err := tx.Exec(ctx, `INSERT INTO desk_events (tenant_id, order_id, kind, user_id, by) VALUES ($1, $2, 'opened', $3, $4)
		ON CONFLICT (tenant_id, order_id, user_id) WHERE kind = 'opened' DO NOTHING`, tenant, order, user, "user:"+user.String())
	return tag.RowsAffected() == 1, err
}

// PeopleTx are the people the desk gives orders to by rotation, with how
// many open orders each holds: members holding the Sales person role, or a
// role of the business's own that works the desk without managing it.
func PeopleTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Person, error) {
	rows, err := tx.Query(ctx, peopleSQL+` ORDER BY 3, 4 NULLS FIRST, 1`, tenant, access.Sales, access.DeskWork, access.DeskManage)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Person, error) {
		var p Person
		var last *time.Time
		var clocks bool
		err := r.Scan(&p.ID, &p.Name, &p.Open, &last, &p.In, &clocks)
		p.Away = clocks && !p.In
		return p, err
	})
}

// peopleSQL: a membership in the built-in sales role (when the business
// has no role of its own by that name, which would win), or in a role of
// the business's own holding desk.work and not desk.manage.
const peopleSQL = `SELECT u.id, COALESCE(NULLIF(u.name, ''), u.email),
		(SELECT count(*) FROM desk_orders o WHERE o.tenant_id = $1 AND o.holder = u.id AND o.state = 'new')::int,
		(SELECT max(o.given_at) FROM desk_orders o WHERE o.tenant_id = $1 AND o.holder = u.id),
		EXISTS (SELECT 1 FROM staff_clock c WHERE c.tenant_id = $1 AND c.user_id = u.id AND c.out_at IS NULL),
		-- The desk's people clock in when one of those it gives orders to
		-- has in the last fortnight: then someone clocked out is given
		-- nothing (§5.1). Others who clock in (an owner on the shop
		-- floor) do not make the sales people look away.
		EXISTS (SELECT 1 FROM staff_clock c WHERE c.tenant_id = $1 AND c.in_at > now() - interval '14 days'
			AND EXISTS (SELECT 1 FROM memberships m LEFT JOIN roles r ON r.tenant_id = m.tenant_id AND r.name = m.role
				WHERE m.tenant_id = $1 AND m.user_id = c.user_id
				  AND ((r.name IS NULL AND m.role = $2) OR (r.name IS NOT NULL AND $3 = ANY (r.permissions) AND NOT $4 = ANY (r.permissions)))))
	FROM users u
	WHERE u.status = 'active' AND EXISTS (SELECT 1 FROM memberships m LEFT JOIN roles r ON r.tenant_id = m.tenant_id AND r.name = m.role
		WHERE m.tenant_id = $1 AND m.user_id = u.id
		  AND ((r.name IS NULL AND m.role = $2) OR (r.name IS NOT NULL AND $3 = ANY (r.permissions) AND NOT $4 = ANY (r.permissions))))`

// nextTx is the next person by rotation: the one holding the fewest open
// orders, then the one given an order longest ago. Nil when the business
// has nobody to give orders to.
func nextTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*uuid.UUID, error) {
	people, err := PeopleTx(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	for i := range people {
		if !people[i].Away {
			return &people[i].ID, nil
		}
	}
	return nil, nil
}

// mayWorkTx reports whether a member may be handed an order: they hold
// desk.work by any role, built in or the business's own.
func mayWorkTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) (bool, error) {
	rows, err := tx.Query(ctx, `SELECT m.role, r.permissions FROM memberships m LEFT JOIN roles r ON r.tenant_id = m.tenant_id AND r.name = m.role
		JOIN users u ON u.id = m.user_id AND u.status = 'active' WHERE m.tenant_id = $1 AND m.user_id = $2`, tenant, user)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var role string
		var custom []string
		if err := rows.Scan(&role, &custom); err != nil {
			return false, err
		}
		perms := custom
		if custom == nil {
			perms = access.Roles[role]
		}
		for _, p := range perms {
			if p == access.DeskWork {
				return true, nil
			}
		}
	}
	return false, rows.Err()
}

const entrySQL = `SELECT d.order_id, d.reference, d.state, d.reason, d.holder, COALESCE(NULLIF(u.name, ''), u.email, ''), d.given_at, d.answered_at, d.created_at,
		d.attempts, d.call_at, d.call_why, d.delivery, d.delivery_reason, d.delivery_tries, d.retry_at, d.hold, d.hold_ref, d.hold_count, d.released_at IS NOT NULL,
		o.basket, o.total_kobo, COALESCE(o.fulfilment, ''), COALESCE(o.zone, ''), o.payment, COALESCE(o.source, ''), COALESCE(s.name, hook.name, ''), o.status, o.created_at,
		o.paid_at IS NOT NULL AND (o.due_kobo IS NULL OR o.paid_kobo = 0 OR o.paid_kobo >= o.due_kobo), o.discount_kobo, COALESCE(o.discount_code, ''), COALESCE(o.outside_ref, '')
	FROM desk_orders d JOIN storefront_orders o ON o.id = d.order_id LEFT JOIN users u ON u.id = d.holder
	LEFT JOIN desk_sources s ON s.tenant_id = d.tenant_id AND s.word = o.source
	LEFT JOIN desk_inbound hook ON hook.tenant_id = d.tenant_id AND o.outside_source IN ('plain-' || replace(hook.id::text, '-', ''), 'woo-' || replace(hook.id::text, '-', ''))`

// OutsideSources are the words orders from other tools and files come with
// when nobody named a source for them, in the words an owner reads.
var OutsideSources = map[string]string{"woocommerce": "WooCommerce", "plain": "Another website or tool", "file": "A file"}

func getTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string) (Entry, error) {
	e, err := scan(tx.QueryRow(ctx, entrySQL+` WHERE d.tenant_id = $1 AND d.reference = $2`, tenant, reference))
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrNoOrder
	}
	return e, err
}

func scan(r pgx.Row) (Entry, error) {
	var e Entry
	var basket []byte
	if err := r.Scan(&e.OrderID, &e.Reference, &e.State, &e.Reason, &e.Holder, &e.HolderName, &e.GivenAt, &e.AnsweredAt, &e.CreatedAt,
		&e.Attempts, &e.CallAt, &e.CallWhy, &e.Delivery, &e.DeliveryReason, &e.DeliveryTries, &e.RetryAt, &e.Hold, &e.HoldRef, &e.HoldCount, &e.Released, &basket, &e.TotalKobo, &e.Fulfilment, &e.Zone, &e.Payment, &e.Source, &e.SourceName, &e.Status, &e.OrderedAt, &e.Paid, &e.DiscountKobo, &e.DiscountCode, &e.OutsideRef); err != nil {
		return Entry{}, err
	}
	e.Summary = summary(basket)
	if e.OutsideRef != "" && e.SourceName == "" {
		e.SourceName = OutsideSources[e.Source]
	}
	e.OutsideRef = outsideNumber(e.OutsideRef)
	return e, nil
}

// outsideNumber is an outside order's ref as its shop wrote it: without the
// mark that tells two buyers of one number apart (storefront.PlaceOutsideTx),
// and "" for a file's row that had none.
func outsideNumber(ref string) string {
	if i := strings.LastIndexByte(ref, '~'); i > 0 && len(ref)-i == 9 {
		ref = ref[:i]
	}
	if strings.HasPrefix(ref, "row-") && len(ref) == 20 {
		return ""
	}
	return ref
}

// summary says a basket in one line, as the storefront does: "2 × Smart
// Ear Cleaner".
func summary(basket []byte) string {
	var lines []storefront.Line
	if json.Unmarshal(basket, &lines) != nil {
		return ""
	}
	return storefront.Summary(lines)
}

func eventTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, kind string, user *uuid.UUID, by string, detail map[string]any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO desk_events (tenant_id, order_id, kind, user_id, by, detail) VALUES ($1, $2, $3, $4, $5, $6)`, tenant, order, kind, user, by, raw)
	return err
}

// The answers that put an order aside.
const (
	WhyNotReached = "not_reached"
	WhyNotNow     = "not_now"
	// ReasonNeverReached is why an order lapses after the last call that
	// did not reach its buyer. The desk sets it; a person does not pick it.
	ReasonNeverReached = "never_reached"
	// MaxAttempts is how many calls may go unanswered before the next
	// lapses the order: brought back after an hour, three hours, and the
	// next morning.
	MaxAttempts = 3
	// MorningHour is when an order kept for a day comes back, in the
	// business's time.
	MorningHour = 8
	// maxLaterDays is how far ahead a buyer may ask to be called.
	maxLaterDays = 10
)

// MaxAge is the longest an order waits on the desk from when it came: its
// workflow waits 15 days for the answer (ecommerce-order's answer step),
// so the desk lapses it first. Not now keeps it no later than MaxAge less
// LapseAfter, so one brought back still has its days to be answered.
const MaxAge = 14 * 24 * time.Hour

// Later is what putting an order aside came to.
type Later struct {
	Entry Entry
	// Lapsed: the buyer was not reached once too often, and the order is
	// cancelled as never reached. The caller tells its workflow.
	Lapsed bool
	// TellBuyer: the first call that did not reach them; the caller sends
	// the buyer one message saying the business tried to call.
	TellBuyer bool
}

// nextCall is when an order not reached for the nth time comes back.
func nextCall(n int, now time.Time, loc *time.Location) time.Time {
	switch n {
	case 1:
		return calling(now.Add(time.Hour), loc)
	case 2:
		return calling(now.Add(3*time.Hour), loc)
	}
	return Morning(now.In(loc).AddDate(0, 0, 1), loc)
}

// calling is at, or the next morning's start when at is in the hours
// nobody calls a buyer (DayEnds to DayStarts).
func calling(at time.Time, loc *time.Location) time.Time {
	switch at = at.In(loc); {
	case at.Hour() < DayStarts:
		return Morning(at, loc)
	case at.Hour() >= DayEnds:
		return Morning(at.AddDate(0, 0, 1), loc)
	}
	return at
}

// Morning is the morning of day's date in the business's time.
func Morning(day time.Time, loc *time.Location) time.Time {
	y, m, d := day.In(loc).Date()
	return time.Date(y, m, d, MorningHour, 0, 0, 0, loc)
}

// LaterTx records Not reached or Not now for an order its caller holds
// (or manages): the order stays new and is put aside until it is brought
// back. Not now takes the day the buyer wants it, from tomorrow on. The
// fourth Not reached lapses the order as never reached.
func LaterTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID, manages bool, why string, day *time.Time, now time.Time, loc *time.Location) (Later, error) {
	if why != WhyNotReached && why != WhyNotNow {
		return Later{}, fmt.Errorf("%w: not_reached or not_now", ErrInvalid)
	}
	if loc == nil {
		loc = time.UTC
	}
	e, err := forTx(ctx, tx, tenant, strings.TrimSpace(reference), user, manages)
	if err != nil {
		return Later{}, err
	}
	if e.State != StateNew {
		return Later{}, ErrAnswered
	}
	by := "user:" + user.String()
	var out Later
	switch {
	case why == WhyNotNow:
		if day == nil {
			return Later{}, fmt.Errorf("%w: say the day the buyer wants it", ErrInvalid)
		}
		at := Morning(*day, loc)
		if !at.After(Morning(now, loc)) || at.After(Morning(now.In(loc).AddDate(0, 0, maxLaterDays), loc)) {
			return Later{}, fmt.Errorf("%w: the day is from tomorrow, and within %d days", ErrInvalid, maxLaterDays)
		}
		if last := e.CreatedAt.Add(MaxAge - LapseAfter); at.After(last) {
			return Later{}, fmt.Errorf("%w: the order came on %s and waits on the desk %d days at most; the last day to call is %s", ErrInvalid,
				e.CreatedAt.In(loc).Format("2 January"), int(MaxAge.Hours()/24), last.In(loc).Format("Monday 2 January"))
		}
		if _, err := tx.Exec(ctx, `UPDATE desk_orders SET call_at = $3, call_why = $4, opened_at = COALESCE(opened_at, now()) WHERE tenant_id = $1 AND order_id = $2 AND state = 'new'`,
			tenant, e.OrderID, at, why); err != nil {
			return Later{}, err
		}
		if err := eventTx(ctx, tx, tenant, e.OrderID, WhyNotNow, &user, by, map[string]any{"call_at": at}); err != nil {
			return Later{}, err
		}
	case e.Attempts >= MaxAttempts:
		if _, err := tx.Exec(ctx, `UPDATE desk_orders SET state = 'cancelled', reason = $3, answered_by = $4, answered_at = now(), call_at = NULL, attempts = attempts + 1
			WHERE tenant_id = $1 AND order_id = $2 AND state = 'new'`, tenant, e.OrderID, ReasonNeverReached, user); err != nil {
			return Later{}, err
		}
		if err := eventTx(ctx, tx, tenant, e.OrderID, "lapsed", &user, by, map[string]any{"reason": ReasonNeverReached}); err != nil {
			return Later{}, err
		}
		out.Lapsed = true
	default:
		at := nextCall(e.Attempts+1, now, loc)
		var told bool
		if err := tx.QueryRow(ctx, `UPDATE desk_orders d SET attempts = d.attempts + 1, call_at = $3, call_why = $4, opened_at = COALESCE(d.opened_at, now()), buyer_told = true
			FROM desk_orders was WHERE d.tenant_id = $1 AND d.order_id = $2 AND d.state = 'new' AND was.tenant_id = d.tenant_id AND was.order_id = d.order_id
			RETURNING was.buyer_told`, tenant, e.OrderID, at, why).Scan(&told); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return Later{}, ErrAnswered
			}
			return Later{}, err
		}
		out.TellBuyer = !told
		if err := eventTx(ctx, tx, tenant, e.OrderID, WhyNotReached, &user, by, map[string]any{"attempt": e.Attempts + 1, "call_at": at}); err != nil {
			return Later{}, err
		}
	}
	out.Entry, err = getTx(ctx, tx, tenant, e.Reference)
	return out, err
}

// DueTx brings back the orders put aside whose time has come: each is to
// call again, and is returned for its holder to be told.
func DueTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, now time.Time) ([]Entry, error) {
	rows, err := tx.Query(ctx, `UPDATE desk_orders SET call_at = NULL, told_at = NULL, waiting_since = now() WHERE tenant_id = $1 AND state = 'new' AND call_at IS NOT NULL AND call_at <= $2
		RETURNING order_id, reference`, tenant, now)
	if err != nil {
		return nil, err
	}
	type due struct {
		id  uuid.UUID
		ref string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
		var d due
		return d, r.Scan(&d.id, &d.ref)
	})
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, d := range list {
		if err := eventTx(ctx, tx, tenant, d.id, "due", nil, "system:desk", nil); err != nil {
			return nil, err
		}
		e, err := getTx(ctx, tx, tenant, d.ref)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// Passed is an order moved on because its holder did not open it.
type Passed struct {
	Entry Entry
	// From is who held it, and FromName their name.
	From     uuid.UUID
	FromName string
}

// PassUnopenedTx passes each order given before `before` and not opened
// since to the next person by rotation, when there is another to take it.
// An order passes at most once round the people on the desk; after that
// it stays, and the manager, who was told each time, gives it by hand.
func PassUnopenedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, before time.Time) ([]Passed, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('desk:' || $1::text, 0))`, tenant.String()); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT d.reference, d.order_id, d.holder, COALESCE(NULLIF(u.name, ''), u.email, ''), d.passes FROM desk_orders d LEFT JOIN users u ON u.id = d.holder
		WHERE d.tenant_id = $1 AND d.state = 'new' AND d.call_at IS NULL AND d.holder IS NOT NULL AND d.opened_at IS NULL AND d.given_at < $2 ORDER BY d.given_at`, tenant, before)
	if err != nil {
		return nil, err
	}
	type stale struct {
		ref    string
		id     uuid.UUID
		holder uuid.UUID
		name   string
		passes int
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (stale, error) {
		var x stale
		return x, r.Scan(&x.ref, &x.id, &x.holder, &x.name, &x.passes)
	})
	if err != nil {
		return nil, err
	}
	var out []Passed
	for _, x := range list {
		people, err := PeopleTx(ctx, tx, tenant)
		if err != nil {
			return nil, err
		}
		if x.passes >= len(people)-1 {
			continue
		}
		var next *uuid.UUID
		for i := range people {
			if people[i].ID != x.holder && !people[i].Away {
				next = &people[i].ID
				break
			}
		}
		if next == nil {
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE desk_orders SET holder = $3, given_at = now(), given_by = 'system:desk', opened_at = NULL, told_at = NULL, passes = passes + 1
			WHERE tenant_id = $1 AND order_id = $2`, tenant, x.id, *next); err != nil {
			return nil, err
		}
		if err := eventTx(ctx, tx, tenant, x.id, "passed", next, "system:desk", map[string]any{"from": x.holder}); err != nil {
			return nil, err
		}
		e, err := getTx(ctx, tx, tenant, x.ref)
		if err != nil {
			return nil, err
		}
		out = append(out, Passed{Entry: e, From: x.holder, FromName: x.name})
	}
	return out, nil
}

// ToldTx marks that an order's holder was told of it in their chat now,
// and reports whether they had not been told since it was given or came
// back: the caller sends the card only then.
func ToldTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE desk_orders SET told_at = now() WHERE tenant_id = $1 AND order_id = $2 AND told_at IS NULL AND state = 'new' AND holder IS NOT NULL`, tenant, order)
	return tag.RowsAffected() == 1, err
}

// ReasonUnanswered is why an order lapses when nobody answers it.
const ReasonUnanswered = "unanswered"

// LapseAfter is how long an order waits for an answer, from when it was
// made or last brought back, before it lapses.
const LapseAfter = 72 * time.Hour

// LapseIdleTx cancels each order nobody has answered since `before`, and
// each still unanswered that came before `made` (MaxAge ago), put aside or
// not, as unanswered; the caller tells each one's workflow.
func LapseIdleTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, before, made time.Time) ([]Entry, error) {
	rows, err := tx.Query(ctx, `UPDATE desk_orders SET state = 'cancelled', reason = $3, answered_at = now(), call_at = NULL
		WHERE tenant_id = $1 AND state = 'new' AND ((call_at IS NULL AND waiting_since < $2) OR created_at < $4)
		RETURNING order_id, reference`, tenant, before, ReasonUnanswered, made)
	if err != nil {
		return nil, err
	}
	return eachTx(ctx, tx, tenant, rows, "lapsed", map[string]any{"reason": ReasonUnanswered})
}

// GiveUnheldTx gives each order nobody holds to the next person by
// rotation, once there is one (someone was added, or clocked in). One a
// manager took back is theirs until they give or answer it.
func GiveUnheldTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Entry, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('desk:' || $1::text, 0))`, tenant.String()); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT reference, order_id FROM desk_orders WHERE tenant_id = $1 AND state = 'new' AND holder IS NULL AND given_by NOT LIKE 'user:%' AND NOT (hold = 'blocked' AND released_at IS NULL) ORDER BY created_at`, tenant)
	if err != nil {
		return nil, err
	}
	type unheld struct {
		ref string
		id  uuid.UUID
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (unheld, error) {
		var x unheld
		return x, r.Scan(&x.ref, &x.id)
	})
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, x := range list {
		next, err := nextTx(ctx, tx, tenant)
		if err != nil {
			return nil, err
		}
		if next == nil {
			break
		}
		if _, err := tx.Exec(ctx, `UPDATE desk_orders SET holder = $3, given_at = now(), given_by = 'system:desk', opened_at = NULL, told_at = NULL WHERE tenant_id = $1 AND order_id = $2`,
			tenant, x.id, *next); err != nil {
			return nil, err
		}
		if err := eventTx(ctx, tx, tenant, x.id, "given", next, "system:desk", map[string]any{"how": "rotation"}); err != nil {
			return nil, err
		}
		e, err := getTx(ctx, tx, tenant, x.ref)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// GiveLeftTx gives each unanswered order whose holder may no longer work
// the desk (they left the business, their role changed, they were turned
// off) to the next person by rotation, opened or not; with nobody to take
// it, nobody holds it until someone can (GiveUnheldTx).
func GiveLeftTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Passed, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('desk:' || $1::text, 0))`, tenant.String()); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT d.holder FROM desk_orders d WHERE d.tenant_id = $1 AND d.state = 'new' AND d.holder IS NOT NULL`, tenant)
	if err != nil {
		return nil, err
	}
	holders, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	var out []Passed
	for _, h := range holders {
		ok, err := mayWorkTx(ctx, tx, tenant, h)
		if err != nil {
			return nil, err
		}
		if ok {
			continue
		}
		rows, err := tx.Query(ctx, `SELECT d.reference, d.order_id, COALESCE(NULLIF(u.name, ''), u.email, '') FROM desk_orders d LEFT JOIN users u ON u.id = d.holder
			WHERE d.tenant_id = $1 AND d.state = 'new' AND d.holder = $2 ORDER BY d.created_at`, tenant, h)
		if err != nil {
			return nil, err
		}
		type left struct {
			ref  string
			id   uuid.UUID
			name string
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (left, error) {
			var x left
			return x, r.Scan(&x.ref, &x.id, &x.name)
		})
		if err != nil {
			return nil, err
		}
		for _, x := range list {
			next, err := nextTx(ctx, tx, tenant)
			if err != nil {
				return nil, err
			}
			if _, err := tx.Exec(ctx, `UPDATE desk_orders SET holder = $3, given_at = now(), given_by = 'system:desk', opened_at = NULL, told_at = NULL
				WHERE tenant_id = $1 AND order_id = $2`, tenant, x.id, next); err != nil {
				return nil, err
			}
			if err := eventTx(ctx, tx, tenant, x.id, "given", next, "system:desk", map[string]any{"how": "holder left", "from": h}); err != nil {
				return nil, err
			}
			e, err := getTx(ctx, tx, tenant, x.ref)
			if err != nil {
				return nil, err
			}
			out = append(out, Passed{Entry: e, From: h, FromName: x.name})
		}
	}
	return out, nil
}

// UnheldUntoldTx are the unanswered orders no sales person has, which the
// managers have not been told of: each held from a blocked number, or
// waiting with nobody to give it to. Each is marked told.
func UnheldUntoldTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Entry, error) {
	rows, err := tx.Query(ctx, `UPDATE desk_orders SET told_at = now() WHERE tenant_id = $1 AND state = 'new' AND holder IS NULL AND told_at IS NULL RETURNING reference`, tenant)
	if err != nil {
		return nil, err
	}
	refs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(refs))
	for _, ref := range refs {
		e, err := getTx(ctx, tx, tenant, ref)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// UntoldTx are the unanswered orders, to call now, whose holder has not
// been told since they were given or came back.
func UntoldTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Entry, error) {
	rows, err := tx.Query(ctx, entrySQL+` WHERE d.tenant_id = $1 AND d.state = 'new' AND d.holder IS NOT NULL AND d.call_at IS NULL AND d.told_at IS NULL ORDER BY d.given_at LIMIT 50`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) { return scan(r) })
}

// eachTx records one event for each (order_id, reference) row and reads
// the orders back.
func eachTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rows pgx.Rows, kind string, detail map[string]any) ([]Entry, error) {
	type row struct {
		id  uuid.UUID
		ref string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.id, &x.ref)
	})
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, x := range list {
		if err := eventTx(ctx, tx, tenant, x.id, kind, nil, "system:desk", detail); err != nil {
			return nil, err
		}
		e, err := getTx(ctx, tx, tenant, x.ref)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// TouchTx marks an order opened by its holder (they pressed one of its
// card's buttons): it is not passed on as unopened after that.
func TouchTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE desk_orders SET opened_at = COALESCE(opened_at, now()) WHERE tenant_id = $1 AND reference = $2 AND holder = $3 AND state = 'new'`, tenant, reference, user)
	return err
}

// The marks an order is held with.
const (
	HoldBlocked  = "blocked"
	HoldAgain    = "again"
	HoldNotTaken = "not_taken"
	// ReasonDuplicate is why the other of two same orders is cancelled
	// when one is confirmed.
	ReasonDuplicate = "duplicate"
	// againWithin is how lately the same phone ordered the same thing for
	// the new order to be the same order again.
	againWithin = 24 * time.Hour
	// notTakenFrom is how many orders not taken before mark the next.
	notTakenFrom = 2
	// MaxTries is how many deliveries may fail before the order is closed.
	MaxTries = 2
)

type hold struct {
	mark  string
	ref   string
	count int
	with  *uuid.UUID
}

// phoneHashTx is the order's phone as the phone index keeps it (a keyed
// hash, never the number); nil when the order has none there.
func phoneHashTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) ([]byte, error) {
	var h []byte
	err := tx.QueryRow(ctx, `SELECT phone_hash FROM customer_phone_index WHERE tenant_id = $1 AND order_id = $2`, tenant, order).Scan(&h)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return h, err
}

// holdTx decides whether a new order is held, and with which mark: the
// blocked list first, then the same order again, then orders not taken
// before (ecommerce §6.2).
func holdTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) (hold, error) {
	h, err := phoneHashTx(ctx, tx, tenant, order)
	if err != nil || h == nil {
		return hold{}, err
	}
	var blocked bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM desk_blocked WHERE tenant_id = $1 AND phone_hash = $2)`, tenant, h).Scan(&blocked); err != nil {
		return hold{}, err
	}
	if blocked {
		return hold{mark: HoldBlocked}, nil
	}
	// The same phone, an order still unanswered, in the last day, with
	// one of the same things in it.
	var basket []byte
	if err := tx.QueryRow(ctx, `SELECT basket FROM storefront_orders WHERE id = $1`, order).Scan(&basket); err != nil {
		return hold{}, err
	}
	mine := itemIDs(basket)
	rows, err := tx.Query(ctx, `SELECT d.reference, d.holder, o.basket FROM desk_orders d JOIN customer_phone_index i ON i.order_id = d.order_id AND i.tenant_id = d.tenant_id
		JOIN storefront_orders o ON o.id = d.order_id
		WHERE d.tenant_id = $1 AND i.phone_hash = $2 AND d.order_id <> $3 AND d.state = 'new' AND o.created_at > now() - $4::interval ORDER BY o.created_at`,
		tenant, h, order, fmt.Sprintf("%d seconds", int(againWithin.Seconds())))
	if err != nil {
		return hold{}, err
	}
	type other struct {
		ref    string
		holder *uuid.UUID
		basket []byte
	}
	others, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (other, error) {
		var o other
		return o, r.Scan(&o.ref, &o.holder, &o.basket)
	})
	if err != nil {
		return hold{}, err
	}
	for _, o := range others {
		for id := range itemIDs(o.basket) {
			if mine[id] {
				return hold{mark: HoldAgain, ref: o.ref, with: o.holder}, nil
			}
		}
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM desk_orders d JOIN customer_phone_index i ON i.order_id = d.order_id AND i.tenant_id = d.tenant_id
		WHERE d.tenant_id = $1 AND i.phone_hash = $2 AND d.order_id <> $3
		  AND ((d.state = 'cancelled' AND d.reason IN ('never_reached', 'fake')) OR (d.delivery = 'closed' AND d.delivery_reason = 'refused'))`, tenant, h, order).Scan(&n); err != nil {
		return hold{}, err
	}
	if n >= notTakenFrom {
		return hold{mark: HoldNotTaken, count: n}, nil
	}
	return hold{}, nil
}

// itemIDs are the things in a basket, by id.
func itemIDs(basket []byte) map[string]bool {
	var lines []storefront.Line
	out := map[string]bool{}
	if json.Unmarshal(basket, &lines) == nil {
		for _, l := range lines {
			if l.ID != "" {
				out[l.ID] = true
			}
		}
	}
	return out
}

// ReleaseTx lets a held order through (a manager's say): a blocked one is
// then given by rotation at the next sweep; the others keep their mark as
// history and are no longer shown as held.
func ReleaseTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference, by string) (Entry, error) {
	e, err := getTx(ctx, tx, tenant, strings.TrimSpace(reference))
	if err != nil {
		return Entry{}, err
	}
	if e.Hold == "" || e.Released {
		return e, nil
	}
	if e.State != StateNew {
		return Entry{}, ErrAnswered
	}
	if _, err := tx.Exec(ctx, `UPDATE desk_orders SET released_at = now(), released_by = $3, waiting_since = now() WHERE tenant_id = $1 AND order_id = $2`, tenant, e.OrderID, by); err != nil {
		return Entry{}, err
	}
	if err := eventTx(ctx, tx, tenant, e.OrderID, "released", nil, by, map[string]any{"hold": e.Hold}); err != nil {
		return Entry{}, err
	}
	return getTx(ctx, tx, tenant, e.Reference)
}

// ClosePairTx cancels the other orders of the same order sent again once
// one is confirmed (ecommerce §6.2): the first, and every other marked
// the same as it. One a manager let through is an order of its own and is
// left. The caller tells each one's workflow.
func ClosePairTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, e Entry, user uuid.UUID) ([]Entry, error) {
	rows, err := tx.Query(ctx, `UPDATE desk_orders SET state = 'cancelled', reason = $4, answered_by = $5, answered_at = now(), call_at = NULL
		WHERE tenant_id = $1 AND state = 'new' AND order_id <> $2
		  AND ((hold = 'again' AND released_at IS NULL AND hold_ref = $3)
		    OR ($6 <> '' AND (reference = $6 OR (hold = 'again' AND released_at IS NULL AND hold_ref = $6))))
		RETURNING order_id, reference`, tenant, e.OrderID, e.Reference, ReasonDuplicate, user, pairOf(e))
	if err != nil {
		return nil, err
	}
	return eachTx(ctx, tx, tenant, rows, "duplicate", map[string]any{"of": e.Reference})
}

// pairOf is the first order of the pair e was marked the same as; none
// once a manager has let e through as an order of its own.
func pairOf(e Entry) string {
	if e.Hold == HoldAgain && !e.Released {
		return e.HoldRef
	}
	return ""
}

// Blocked is one entry of a business's blocked list: never the number.
type Blocked struct {
	ID        uuid.UUID `json:"id"`
	Reference string    `json:"reference,omitempty"`
	Note      string    `json:"note,omitempty"`
	By        string    `json:"by"`
	At        time.Time `json:"at"`
}

// BlockOrderTx adds the phone of an order on the desk to the business's
// blocked list.
func BlockOrderTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference, note, by string) (Entry, error) {
	e, err := getTx(ctx, tx, tenant, strings.TrimSpace(reference))
	if err != nil {
		return Entry{}, err
	}
	h, err := phoneHashTx(ctx, tx, tenant, e.OrderID)
	if err != nil {
		return Entry{}, err
	}
	if h == nil {
		return Entry{}, fmt.Errorf("%w: this order has no phone number to block", ErrInvalid)
	}
	_, err = BlockHashTx(ctx, tx, tenant, h, e.Reference, note, by)
	return e, err
}

// BlockHashTx adds a phone, by its keyed hash, to the blocked list; already
// is true when it was on it, and then nothing changes.
func BlockHashTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, hash []byte, reference, note, by string) (already bool, err error) {
	if len(hash) != 32 {
		return false, fmt.Errorf("%w: not a phone", ErrInvalid)
	}
	if len([]rune(note)) > 200 {
		return false, fmt.Errorf("%w: a note is 200 characters at most", ErrInvalid)
	}
	tag, err := tx.Exec(ctx, `INSERT INTO desk_blocked (tenant_id, phone_hash, reference, note, blocked_by) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id, phone_hash) DO NOTHING`, tenant, hash, reference, strings.TrimSpace(note), by)
	return err == nil && tag.RowsAffected() == 0, err
}

// UnblockTx takes an entry off the blocked list; false when it was not on it.
func UnblockTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `DELETE FROM desk_blocked WHERE tenant_id = $1 AND id = $2`, tenant, id)
	return tag.RowsAffected() == 1, err
}

// BlockedTx is the business's blocked list, newest first.
func BlockedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Blocked, error) {
	rows, err := tx.Query(ctx, `SELECT id, reference, note, blocked_by, blocked_at FROM desk_blocked WHERE tenant_id = $1 ORDER BY blocked_at DESC LIMIT 500`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Blocked, error) {
		var b Blocked
		return b, r.Scan(&b.ID, &b.Reference, &b.Note, &b.By, &b.At)
	})
}

// CouldNotTx records that a confirmed order's delivery could not be made:
// its sales person tries again or closes it. Nothing when the order is not
// on the desk.
func CouldNotTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, reason string) (Entry, bool, error) {
	var ref string
	err := tx.QueryRow(ctx, `UPDATE desk_orders SET delivery = 'failed', delivery_reason = $3, delivery_tries = delivery_tries + 1, retry_at = NULL, told_at = NULL
		WHERE tenant_id = $1 AND order_id = $2 AND state = 'confirmed' AND delivery <> 'closed' RETURNING reference`, tenant, order, reason).Scan(&ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, false, nil
	}
	if err != nil {
		return Entry{}, false, err
	}
	if err := eventTx(ctx, tx, tenant, order, "delivery_failed", nil, "system:dispatch", map[string]any{"reason": reason}); err != nil {
		return Entry{}, false, err
	}
	e, err := getTx(ctx, tx, tenant, ref)
	return e, true, err
}

// TryAgainTx sends a failed delivery out again: now when at is nil, else
// kept until at (the sweep offers it then). By the order's sales person,
// or a manager; refused after MaxTries failures unless a manager says so.
func TryAgainTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID, manages bool, at *time.Time) (Entry, error) {
	e, err := forTx(ctx, tx, tenant, strings.TrimSpace(reference), user, manages)
	if err != nil {
		return Entry{}, err
	}
	if e.Delivery != "failed" && e.Delivery != "retry" {
		return Entry{}, fmt.Errorf("%w: no delivery of this order has failed", ErrInvalid)
	}
	if e.DeliveryTries >= MaxTries && !manages {
		return Entry{}, fmt.Errorf("%w: it has failed %d times; a manager decides whether it goes out again", ErrInvalid, e.DeliveryTries)
	}
	next := ""
	if at != nil {
		next = "retry"
	}
	if _, err := tx.Exec(ctx, `UPDATE desk_orders SET delivery = $3, retry_at = $4 WHERE tenant_id = $1 AND order_id = $2`, tenant, e.OrderID, next, at); err != nil {
		return Entry{}, err
	}
	if err := eventTx(ctx, tx, tenant, e.OrderID, "try_again", &user, "user:"+user.String(), map[string]any{"at": at}); err != nil {
		return Entry{}, err
	}
	return getTx(ctx, tx, tenant, e.Reference)
}

// RetryDueTx are the deliveries kept for a day whose day has come: each is
// marked out again, for the caller to offer.
func RetryDueTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, now time.Time) ([]Entry, error) {
	rows, err := tx.Query(ctx, `UPDATE desk_orders SET delivery = '', retry_at = NULL WHERE tenant_id = $1 AND delivery = 'retry' AND retry_at <= $2 RETURNING order_id, reference`, tenant, now)
	if err != nil {
		return nil, err
	}
	return eachTx(ctx, tx, tenant, rows, "try_again", map[string]any{"due": true})
}

// CloseTx closes an order whose delivery failed: by its sales person or a
// manager (user), or the desk itself after MaxTries (user nil). The caller
// cancels the order.
func CloseTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user *uuid.UUID, manages bool) (Entry, error) {
	var e Entry
	var err error
	if user != nil {
		e, err = forTx(ctx, tx, tenant, strings.TrimSpace(reference), *user, manages)
	} else {
		e, err = getTx(ctx, tx, tenant, strings.TrimSpace(reference))
	}
	if err != nil {
		return Entry{}, err
	}
	if e.Delivery != "failed" && e.Delivery != "retry" {
		return Entry{}, fmt.Errorf("%w: no delivery of this order has failed", ErrInvalid)
	}
	if _, err := tx.Exec(ctx, `UPDATE desk_orders SET delivery = 'closed', retry_at = NULL WHERE tenant_id = $1 AND order_id = $2`, tenant, e.OrderID); err != nil {
		return Entry{}, err
	}
	by := "system:desk"
	if user != nil {
		by = "user:" + user.String()
	}
	if err := eventTx(ctx, tx, tenant, e.OrderID, "closed", user, by, map[string]any{"reason": e.DeliveryReason, "tries": e.DeliveryTries}); err != nil {
		return Entry{}, err
	}
	return getTx(ctx, tx, tenant, e.Reference)
}

// CloseAfter is how long an order whose delivery failed MaxTries times
// waits for a manager to say otherwise before the desk closes it.
const CloseAfter = 24 * time.Hour

// CloseStaleTx closes each order whose delivery failed MaxTries times or
// more, the last before `before`, and which nobody has sent out again or
// closed since. One that is out with a rider again is left. The caller
// cancels each order.
func CloseStaleTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, before time.Time) ([]Entry, error) {
	rows, err := tx.Query(ctx, `SELECT d.reference FROM desk_orders d WHERE d.tenant_id = $1 AND d.delivery = 'failed' AND d.delivery_tries >= $2
		AND NOT EXISTS (SELECT 1 FROM desk_events e WHERE e.tenant_id = d.tenant_id AND e.order_id = d.order_id AND e.kind = 'delivery_failed' AND e.at >= $3)
		AND NOT EXISTS (SELECT 1 FROM deliveries x WHERE x.tenant_id = d.tenant_id AND x.order_id = d.order_id AND x.status IN ('offered', 'accepted', 'picked_up', 'arrived', 'delivered'))`,
		tenant, MaxTries, before)
	if err != nil {
		return nil, err
	}
	refs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, ref := range refs {
		e, err := CloseTx(ctx, tx, tenant, ref, nil, true)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// FailedIdleTx are the orders whose delivery failed fewer than MaxTries
// times, the last before `before`, and which nobody has sent out again or
// closed since: the caller tells the managers, once for each failure.
func FailedIdleTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, before time.Time) ([]Entry, error) {
	rows, err := tx.Query(ctx, entrySQL+` WHERE d.tenant_id = $1 AND d.delivery = 'failed' AND d.delivery_tries < $2
		AND NOT EXISTS (SELECT 1 FROM desk_events e WHERE e.tenant_id = d.tenant_id AND e.order_id = d.order_id AND e.kind = 'delivery_failed' AND e.at >= $3)
		AND NOT EXISTS (SELECT 1 FROM deliveries x WHERE x.tenant_id = d.tenant_id AND x.order_id = d.order_id AND x.status IN ('offered', 'accepted', 'picked_up', 'arrived', 'delivered'))
		ORDER BY d.created_at LIMIT 50`, tenant, MaxTries, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) { return scan(r) })
}

// ClosedOpenTx are the orders closed on the desk whose order is still
// open, in a status a cancel (or, paid in full, a decline) moves: the
// decision that follows the close failed. The caller decides each again.
func ClosedOpenTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Entry, error) {
	rows, err := tx.Query(ctx, entrySQL+` WHERE d.tenant_id = $1 AND d.delivery = 'closed'
		AND o.status IN ('received', 'accepted', 'awaiting_payment', 'paid', 'dispatched', 'on_the_way', 'arrived', 'proposed', 'changed') ORDER BY d.created_at LIMIT 50`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) { return scan(r) })
}

// SignalledTx marks that an answered order's workflow was told.
func SignalledTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE desk_orders SET signalled_at = now() WHERE tenant_id = $1 AND order_id = $2 AND signalled_at IS NULL`, tenant, order)
	return err
}

// UnsignalledTx are the answered orders whose workflow has not been told
// (the telling failed after the answer was kept): the sweep tells them.
func UnsignalledTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Entry, error) {
	rows, err := tx.Query(ctx, entrySQL+` WHERE d.tenant_id = $1 AND d.state <> 'new' AND d.signalled_at IS NULL ORDER BY d.answered_at LIMIT 50`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) { return scan(r) })
}

// RetryFailedTx puts an order whose delivery could not be offered again
// back to be tried again or closed.
func RetryFailedTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE desk_orders SET delivery = 'failed', retry_at = NULL WHERE tenant_id = $1 AND order_id = $2 AND delivery = ''`, tenant, order)
	return err
}

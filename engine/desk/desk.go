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
	// The order, as the desk shows it without the buyer's details.
	Summary    string    `json:"summary"`
	TotalKobo  int64     `json:"total_kobo"`
	Fulfilment string    `json:"fulfilment,omitempty"`
	Zone       string    `json:"zone,omitempty"`
	Payment    string    `json:"payment"`
	Source     string    `json:"source,omitempty"`
	Status     string    `json:"status"`
	OrderedAt  time.Time `json:"ordered_at"`
}

// Person is someone an order can be given to.
type Person struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// Open is how many unanswered orders they hold.
	Open int `json:"open"`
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
	holder := to
	if holder != nil {
		if ok, err := mayWorkTx(ctx, tx, tenant, *holder); err != nil {
			return Entry{}, err
		} else if !ok {
			return Entry{}, fmt.Errorf("%w: that person does not work the desk", ErrInvalid)
		}
	} else {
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
	if _, err := tx.Exec(ctx, `INSERT INTO desk_orders (tenant_id, order_id, reference, holder, given_at, given_by) VALUES ($1, $2, $3, $4, $5, $6)`,
		tenant, order, reference, holder, givenAt, by); err != nil {
		return Entry{}, err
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
	if _, err := tx.Exec(ctx, `UPDATE desk_orders SET holder = $3, given_at = CASE WHEN $3::uuid IS NULL THEN NULL ELSE now() END, given_by = $4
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
	tag, err := tx.Exec(ctx, `UPDATE desk_orders SET state = $3, reason = $4, answered_by = $5, answered_at = now()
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
		ORDER BY d.created_at DESC, d.order_id LIMIT $4`, tenant, f.Holder, f.State, f.Limit)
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
	tag, err := tx.Exec(ctx, `INSERT INTO desk_events (tenant_id, order_id, kind, user_id, by) VALUES ($1, $2, 'opened', $3, $4)
		ON CONFLICT (tenant_id, order_id, user_id) WHERE kind = 'opened' DO NOTHING`, tenant, e.OrderID, user, "user:"+user.String())
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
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
		return p, r.Scan(&p.ID, &p.Name, &p.Open, &last)
	})
}

// peopleSQL: a membership in the built-in sales role (when the business
// has no role of its own by that name, which would win), or in a role of
// the business's own holding desk.work and not desk.manage.
const peopleSQL = `SELECT u.id, COALESCE(NULLIF(u.name, ''), u.email),
		(SELECT count(*) FROM desk_orders o WHERE o.tenant_id = $1 AND o.holder = u.id AND o.state = 'new')::int,
		(SELECT max(o.given_at) FROM desk_orders o WHERE o.tenant_id = $1 AND o.holder = u.id)
	FROM users u
	WHERE u.status = 'active' AND EXISTS (SELECT 1 FROM memberships m LEFT JOIN roles r ON r.tenant_id = m.tenant_id AND r.name = m.role
		WHERE m.tenant_id = $1 AND m.user_id = u.id
		  AND ((r.name IS NULL AND m.role = $2) OR (r.name IS NOT NULL AND $3 = ANY (r.permissions) AND NOT $4 = ANY (r.permissions))))`

// nextTx is the next person by rotation: the one holding the fewest open
// orders, then the one given an order longest ago. Nil when the business
// has nobody to give orders to.
func nextTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*uuid.UUID, error) {
	people, err := PeopleTx(ctx, tx, tenant)
	if err != nil || len(people) == 0 {
		return nil, err
	}
	return &people[0].ID, nil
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
		o.basket, o.total_kobo, COALESCE(o.fulfilment, ''), COALESCE(o.zone, ''), o.payment, COALESCE(o.source, ''), o.status, o.created_at
	FROM desk_orders d JOIN storefront_orders o ON o.id = d.order_id LEFT JOIN users u ON u.id = d.holder`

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
		&basket, &e.TotalKobo, &e.Fulfilment, &e.Zone, &e.Payment, &e.Source, &e.Status, &e.OrderedAt); err != nil {
		return Entry{}, err
	}
	e.Summary = summary(basket)
	return e, nil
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

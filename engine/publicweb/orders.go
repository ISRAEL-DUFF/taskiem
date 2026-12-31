package publicweb

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// ErrReferenceTaken: the reference chosen for a new submission is already
// in use. The caller picks another and seals again, since the payload is
// bound to its reference.
var ErrReferenceTaken = errors.New("publicweb: the reference is taken")

// Submit records a sealed submission. ref is the reference recorded for
// idem, which is the first one made for it when the submission is a
// repeat; ok is false when the storefront is not published or the form is
// not enabled.
// The action is the one the page's snapshot names (fronts F1); nil for a
// snapshot published before fronts, when the kind's built-in action takes
// it.
type Submit func(ctx context.Context, storefront uuid.UUID, action *uuid.UUID, kind, reference string, idem, statusHash, payload []byte) (ref string, ok bool, err error)

// DBSubmit records submissions with taskiem_public_submit_action, or
// taskiem_public_submit by kind.
func DBSubmit(pool *pgxpool.Pool) Submit {
	return func(ctx context.Context, storefront uuid.UUID, action *uuid.UUID, kind, reference string, idem, statusHash, payload []byte) (string, bool, error) {
		var ref *string
		var err error
		if action != nil {
			err = pool.QueryRow(ctx, `SELECT taskiem_public_submit_action($1, $2, $3, $4, $5)`, *action, reference, idem, statusHash, payload).Scan(&ref)
		} else {
			err = pool.QueryRow(ctx, `SELECT taskiem_public_submit($1, $2, $3, $4, $5, $6)`, storefront, kind, reference, idem, statusHash, payload).Scan(&ref)
		}
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "storefront_inbox_reference_key" {
			return "", false, ErrReferenceTaken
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

// OrderState is what a customer's status page may show: nothing personal.
type OrderState struct {
	Status     string // processing while the submission is in the inbox
	Kind       string
	TotalKobo  int64
	Payment    string
	PaymentURL string
	Storefront uuid.UUID
	// What it costs, what was paid towards it and what it asks now (a
	// deposit, the balance, an instalment; fronts F5): 0 when not read.
	DueKobo, PaidKobo, AskedKobo int64
	// Ready: to be collected, and the customer was told it is ready.
	Ready bool
	// KeepsPayment: the booking form keeps what was paid when the customer
	// cancels. PriceTaken: the customer took the price they were sent, and
	// it is being put on the order. Waitlist: a name on a full class's
	// waiting list.
	KeepsPayment, PriceTaken, Waitlist bool
}

// OrderStatus reads a submission's state by its reference and the hash of
// its status key; ok is false when either is wrong.
type OrderStatus func(ctx context.Context, reference string, statusHash []byte) (state OrderState, ok bool, err error)

// OrderReceipt is what an order's status page shows of it (shopping plan
// P5): its lines, how it is had and the front it came from; nothing of the
// customer.
type OrderReceipt struct {
	Basket     []storefront.Line
	Fulfilment string
	Zone       string
	// DeliveryKobo is the area's fee; nil when none was set (the business
	// confirms it).
	DeliveryKobo *int64
	// PlaceName and PlaceAddress are where a pickup is collected from.
	PlaceName, PlaceAddress string
	// FrontSlug is the front it was ordered from, "" for the home page.
	FrontSlug string
	// Starts and Ends are what it holds (shopping plan P6d): a hire's
	// first day and the midnight after its last, a space's hours, an
	// event's or a class's start; Tickets a paid ticket order's codes.
	Starts, Ends *time.Time
	Tickets      []ReceiptTicket
}

// ReceiptTicket is one seat's code, the item of its line, and whether it
// has been let in.
type ReceiptTicket struct {
	Code   string `json:"code"`
	Seat   int    `json:"seat"`
	ItemID string `json:"item_id"`
	In     bool   `json:"in"`
}

// ReadReceipt reads an order's receipt by its reference and the hash of
// its status key; ok is false while it is not an order yet (in the inbox).
type ReadReceipt func(ctx context.Context, reference string, statusHash []byte) (OrderReceipt, bool, error)

// DBOrderReceipt reads it with taskiem_public_order_receipt.
func DBOrderReceipt(pool *pgxpool.Pool) ReadReceipt {
	return func(ctx context.Context, reference string, statusHash []byte) (OrderReceipt, bool, error) {
		var r OrderReceipt
		var basket, tickets []byte
		var fulfilment, zone, place, address, front *string
		err := pool.QueryRow(ctx, `SELECT basket, fulfilment, zone, delivery_kobo, place_name, place_address, front_slug, starts_at, ends_at, tickets
			FROM taskiem_public_order_receipt($1, $2)`, reference, statusHash).
			Scan(&basket, &fulfilment, &zone, &r.DeliveryKobo, &place, &address, &front, &r.Starts, &r.Ends, &tickets)
		if errors.Is(err, pgx.ErrNoRows) {
			return OrderReceipt{}, false, nil
		}
		if err != nil {
			return OrderReceipt{}, false, err
		}
		if err := json.Unmarshal(basket, &r.Basket); err != nil {
			return OrderReceipt{}, false, err
		}
		if tickets != nil {
			if err := json.Unmarshal(tickets, &r.Tickets); err != nil {
				return OrderReceipt{}, false, err
			}
		}
		for _, x := range []struct {
			to   *string
			from *string
		}{{&r.Fulfilment, fulfilment}, {&r.Zone, zone}, {&r.PlaceName, place}, {&r.PlaceAddress, address}, {&r.FrontSlug, front}} {
			if x.from != nil {
				*x.to = *x.from
			}
		}
		return r, true, nil
	}
}

// DBOrderStatus reads it with taskiem_public_order_status.
func DBOrderStatus(pool *pgxpool.Pool) OrderStatus {
	return func(ctx context.Context, reference string, statusHash []byte) (OrderState, bool, error) {
		var o OrderState
		var url *string
		err := pool.QueryRow(ctx, `SELECT status, kind, total_kobo, payment, payment_url, storefront_id FROM taskiem_public_order_status($1, $2)`, reference, statusHash).
			Scan(&o.Status, &o.Kind, &o.TotalKobo, &o.Payment, &url, &o.Storefront)
		if errors.Is(err, pgx.ErrNoRows) {
			return OrderState{}, false, nil
		}
		if err != nil {
			return OrderState{}, false, err
		}
		if url != nil {
			o.PaymentURL = *url
		}
		if o.Status != "processing" {
			err := pool.QueryRow(ctx, `SELECT due_kobo, paid_kobo, asked_kobo FROM taskiem_public_order_money($1, $2)`, reference, statusHash).
				Scan(&o.DueKobo, &o.PaidKobo, &o.AskedKobo)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return OrderState{}, false, err
			}
			if err := pool.QueryRow(ctx, `SELECT COALESCE(taskiem_public_order_ready($1, $2), false)`, reference, statusHash).Scan(&o.Ready); err != nil {
				return OrderState{}, false, err
			}
			err = pool.QueryRow(ctx, `SELECT keeps_payment, price_taken, waitlist FROM taskiem_public_order_notes($1, $2)`, reference, statusHash).
				Scan(&o.KeepsPayment, &o.PriceTaken, &o.Waitlist)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return OrderState{}, false, err
			}
		}
		return o, true, nil
	}
}

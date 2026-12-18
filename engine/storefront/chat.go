package storefront

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Orders from customers' messages (chat-five-more-flows.md, flow 1, phase
// 2): an order staff confirmed from what a customer wrote to the
// business's own number. It is an order of the kind chat, decided when it
// is placed (a person confirmed it), so payment matching, stock and
// dispatch work on it as on an order from the page; the customer is told
// in their WhatsApp thread, through ChatNotify, not by SMS.

// How a chat order is paid.
const (
	// ChatPayTransfer: the customer pays from the order's status page, by
	// transfer (an account number for the order) or card. Only for a
	// business with a storefront: the page is its.
	ChatPayTransfer = "transfer"
	// ChatPayOnDelivery: at the door, to the rider (delivery only).
	ChatPayOnDelivery = "on_delivery"
	// ChatPayLater: staff arrange it; money that comes in is matched to
	// the order as to any order waiting for its payment.
	ChatPayLater = "later"
	// ChatPayCash: paid in cash, in front of staff, as the order is
	// confirmed (the app's "They've already agreed"): placed as one paid
	// later, and the caller counts the cash towards it at once.
	ChatPayCash = "cash"
	// ChatPayBankTransfer: the customer pays into the business's own
	// account by transfer, as agreed: placed as one paid later, so the
	// money that comes in is matched to it (To match) by its amount and
	// the customer.
	ChatPayBankTransfer = "bank_transfer"
)

// ChatHold is how long a chat order waits for its payment by transfer
// before it lapses.
const ChatHold = 48 * time.Hour

// ChatOrder is an order staff confirmed from a customer's message.
type ChatOrder struct {
	Customer     Customer // name, phone (E.164), address
	Lines        []Line   // each an item of the catalogue, priced
	Fulfilment   string   // delivery | pickup
	Zone         string   // where to, for a delivery
	DeliveryKobo int64
	Pay          string
	Note         string
	By           string // who confirmed it
	// PersonID: confirmed in a person's app conversation, whose order it
	// is (told there, and listed on their side).
	PersonID *uuid.UUID
	// PickupPlace is the business's place a pickup order is collected
	// from (busy day phase 7): one of its live pickup places. Left nil, a
	// pickup goes to the business's one pickup place when it has exactly
	// one, else to the main place; a delivery goes to the place serving
	// its area (taskiem_route_place), whatever is set here.
	PickupPlace *uuid.UUID
}

// ErrPickupPlace is a pickup place that is not one of the business's live
// pickup places.
var ErrPickupPlace = fmt.Errorf("%w: that shop does not take pickups now; choose another", ErrInvalid)

// LivePickupPlace reports whether place is one of the business's places
// customers may collect from now (pickup, not taken off).
func LivePickupPlace(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM business_places WHERE tenant_id = $1 AND id = $2 AND pickup AND retired_at IS NULL)`,
		tenant, place).Scan(&ok)
	return ok, err
}

// chatPlace is where a chat order goes: its pickup place, checked, or the
// business's only pickup place; nil (the new-order trigger routes it: a
// delivery by its area, else the main place) otherwise.
func chatPlace(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in ChatOrder) (*uuid.UUID, error) {
	if in.Fulfilment != "pickup" {
		return nil, nil
	}
	if in.PickupPlace != nil {
		ok, err := LivePickupPlace(ctx, tx, tenant, *in.PickupPlace)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrPickupPlace
		}
		p := *in.PickupPlace
		return &p, nil
	}
	rows, err := tx.Query(ctx, `SELECT id FROM business_places WHERE tenant_id = $1 AND pickup AND retired_at IS NULL LIMIT 2`, tenant)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil || len(ids) != 1 {
		return nil, err
	}
	return &ids[0], nil
}

// ErrNoPage is a chat order to be paid on a page the business does not
// have.
var ErrNoPage = errors.New("storefront: paying by transfer needs your shop's page")

// PlaceChatTx writes a chat order in the caller's transaction, decided:
// waiting for its payment when it is paid by transfer, accepted otherwise.
// Its stock is lowered after commit (LowerStock), at once unless it waits
// for a transfer, then when it is paid (Paid).
func (o *Orders) PlaceChatTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in ChatOrder) (Order, error) {
	if len(in.Lines) == 0 || len(in.Lines) > 50 {
		return Order{}, fmt.Errorf("%w: an order has 1 to 50 lines", ErrInvalid)
	}
	if in.Customer.Phone == "" {
		return Order{}, fmt.Errorf("%w: the customer's number", ErrInvalid)
	}
	var total int64
	for i, l := range in.Lines {
		// A line with no item is a one-off staff put on this order only
		// (as a linked business's order holds lines not ours): named, never
		// counted in stock.
		if (l.ID == "" && strings.TrimSpace(l.Name) == "") || l.Quantity < 1 || l.PriceKobo < 1 {
			return Order{}, fmt.Errorf("%w: every line is an item or named, with a quantity and a price", ErrInvalid)
		}
		in.Lines[i].LineKobo = int64(l.Quantity) * l.PriceKobo
		total += in.Lines[i].LineKobo
	}
	if in.Fulfilment != "delivery" && in.Fulfilment != "pickup" {
		return Order{}, fmt.Errorf("%w: delivery or pickup", ErrInvalid)
	}
	if in.Fulfilment != "delivery" {
		in.Zone, in.DeliveryKobo = "", 0
	}
	if in.DeliveryKobo < 0 || in.DeliveryKobo > MaxZoneFeeKobo {
		return Order{}, fmt.Errorf("%w: a delivery fee up to %s", ErrInvalid, FormatNaira(MaxZoneFeeKobo))
	}
	total += in.DeliveryKobo
	place, err := chatPlace(ctx, tx, tenant, in)
	if err != nil {
		return Order{}, err
	}
	var sf *uuid.UUID
	var slug string
	if err := tx.QueryRow(ctx, `SELECT id, COALESCE(published_slug, slug) FROM storefronts WHERE tenant_id = $1`, tenant).Scan(&sf, &slug); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Order{}, err
	}
	status, payment := "accepted", "none"
	var expires *time.Time
	switch in.Pay {
	case ChatPayTransfer:
		if sf == nil {
			return Order{}, ErrNoPage
		}
		status, payment = "awaiting_payment", "at_order"
		e := o.now().Add(ChatHold)
		expires = &e
	case ChatPayOnDelivery:
		if in.Fulfilment != "delivery" {
			return Order{}, fmt.Errorf("%w: paying when it arrives is for a delivery", ErrInvalid)
		}
		payment = "on_delivery"
	case ChatPayLater, ChatPayCash, ChatPayBankTransfer:
	default:
		return Order{}, fmt.Errorf("%w: paid by transfer, when it arrives, in cash, by bank transfer, or later", ErrInvalid)
	}
	envPhone, err := o.Vault.SealTx(ctx, tx, tenant, "phone", in.Customer.Phone)
	if err != nil {
		return Order{}, err
	}
	subject, _ := envPhone["subject"].(string)
	customer, err := o.Vault.SealUnderTx(ctx, tx, tenant, subject, "customer", in.Customer)
	if err != nil {
		return Order{}, err
	}
	key, hash := NewStatusKey()
	sealedKey, err := o.Vault.SealUnderTx(ctx, tx, tenant, subject, "status_key", key)
	if err != nil {
		return Order{}, err
	}
	basket, _ := json.Marshal(in.Lines)
	var zone *string
	var delivery *int64
	if in.Fulfilment == "delivery" {
		if z := strings.TrimSpace(in.Zone); z != "" {
			if r := []rune(z); len(r) > MaxZoneName {
				z = string(r[:MaxZoneName])
			}
			zone = &z
		}
		if in.DeliveryKobo > 0 {
			delivery = &in.DeliveryKobo
		}
	}
	var note *string
	if n := strings.TrimSpace(in.Note); n != "" {
		if r := []rune(n); len(r) > 500 {
			n = string(r[:500])
		}
		note = &n
	}
	id := uuid.Must(uuid.NewV7())
	var ref string
	for try := 0; ; try++ {
		ref = NewReference(slug)
		tag, err := tx.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, basket,
			total_kobo, fulfilment, payment, expires_at, status_key, note, zone, delivery_kobo, decided_by, decided_at, person_id, place_id)
			VALUES ($1, $2, $3, 'chat', $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, now(), $19, $20)
			ON CONFLICT (reference) DO NOTHING`,
			id, tenant, sf, ref, hash, status, customer, subject, basket, total, in.Fulfilment, payment, expires, sealedKey, note, zone, delivery, in.By, in.PersonID, place)
		if err != nil {
			return Order{}, err
		}
		if tag.RowsAffected() == 1 {
			break
		}
		if try == 4 {
			return Order{}, errors.New("storefront: no free reference for the order")
		}
	}
	if o.PhoneIndex != nil {
		if err := o.PhoneIndex.WriteTx(ctx, tx, tenant, id, in.Customer.Phone); err != nil {
			return Order{}, err
		}
	}
	if err := audit(ctx, tx, tenant, "storefront.order_confirmed", ref, map[string]any{"kind": "chat", "by": in.By, "pay": in.Pay}); err != nil {
		return Order{}, err
	}
	return o.GetOrder(ctx, tx, tenant, ref)
}

// ChatStatusLink is a chat order's status page (where it is paid), or ""
// when the business has no storefront.
func (o *Orders) ChatStatusLink(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ord Order) (string, error) {
	if ord.storefront == uuid.Nil {
		return "", nil
	}
	return o.linkOf(ctx, tx, tenant, ord)
}

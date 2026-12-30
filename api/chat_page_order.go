package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The page order card of the Taskiem chat (the demo's "Page order and
// rider", decided with the founder on 10 December 2026): an order from the
// business's page is one card in the Taskiem chat of each person who works
// the orders (the Orders tab's right, PermOrders), written when its run
// starts. The card keeps only the order's reference; each time the chat is
// read (and on its live stream when the order moves) it is given the order
// as it stands now: its status, the customer's first name, what was
// ordered, where it goes, how it was paid, the "Needs your OK" approval
// that accepts or declines it (when the person may decide it), whether it
// can be given to a rider now (Assign rider, as the "needs a rider" alert),
// the rider who has it with their taps (Offered, Accepted, Picked up, At the
// door, Delivered) and the customer's rating of the delivery. Where a person
// has an order's card, the order's separate approval and needs-a-rider
// alerts are not shown in their Taskiem chat (getChatAlerts); WhatsApp and
// Telegram are as before.

// pageOrderKinds are the orders a card is written for: those from the
// business's page (and from the Taskiem app, which run the same workflow).
var pageOrderKinds = map[string]bool{"order": true, "app": true}

// pageOrderCard is a page_order row's body as the history keeps it
// (Reference only) and, with the order as it stands, as the chat shows it.
type pageOrderCard struct {
	Reference string `json:"reference"`
	// Gone: the order cannot be read now (not found, or the person may no
	// longer work the orders); the card shows its reference alone.
	Gone   bool   `json:"gone,omitempty"`
	Status string `json:"status,omitempty"`
	// Customer is the customer's first name for those who may see
	// customers' details (pii.reveal), else masked as the Orders list has
	// it ("C•••").
	Customer     string `json:"customer,omitempty"`
	Items        string `json:"items,omitempty"`
	Fulfilment   string `json:"fulfilment,omitempty"`
	Zone         string `json:"zone,omitempty"`
	TotalKobo    int64  `json:"total_kobo"`
	DeliveryKobo int64  `json:"delivery_kobo,omitempty"`
	Payment      string `json:"payment,omitempty"`
	PaidBy       string `json:"paid_by,omitempty"`
	Paid         bool   `json:"paid,omitempty"`
	// LeftKobo is what is still to pay, its deposit paid.
	LeftKobo int64 `json:"left_kobo,omitempty"`
	// Approval is the open "Needs your OK" that accepts or declines it,
	// when the person may decide it (POST /v1/approvals/{run}/{step}).
	Approval *approvalItem `json:"approval,omitempty"`
	// Assign: it can be given to a rider now (POST
	// /v1/storefront/orders/{reference}/offer).
	Assign bool `json:"assign,omitempty"`
	// Rider is the delivery offered or held, with its rating.
	Rider *pageOrderRider `json:"rider,omitempty"`
	// Stage is where the order is in the business's day (orderqueue).
	Stage string `json:"stage,omitempty"`
	// Next is the one thing it needs now (order_finish.go): give_rider,
	// deliver_self, ready, collected or delivered; "" when it waits for
	// someone else. Also is what else can be done: deliver_self,
	// give_rider, give_other, add_rider, delivered_for_rider or pay_fee.
	Next string   `json:"next,omitempty"`
	Also []string `json:"also,omitempty"`
	// Self: the business is delivering it itself, no rider has it.
	Self bool `json:"self,omitempty"`
	// AddressMissing is the place a pickup is collected from when its
	// customer has been given no address for it, to those who can add one
	// (PUT /v1/order-pickup-address, pickup_from.go).
	AddressMissing *uuid.UUID `json:"address_missing,omitempty"`
}

// pageOrderRider is the delivery on a page order card.
type pageOrderRider struct {
	Name string `json:"name"`
	// Status is offered, accepted, picked_up, arrived or delivered.
	Status string `json:"status"`
	// Rating is the customer's of this delivery, 1 to 5.
	Rating *int `json:"rating,omitempty"`
	// Phone calls them, while they have it.
	Phone string `json:"phone,omitempty"`
	// ExpiresAt is when an offer not answered passes on.
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	PickedUpAt  *time.Time `json:"picked_up_at,omitempty"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	// FeeKobo is their pay for it, to those who run the storefront;
	// FeePaid how it stands: "", pending, bank or cash.
	FeeKobo int64  `json:"fee_kobo,omitempty"`
	FeePaid string `json:"fee_paid,omitempty"`
}

// orderHandlers are the business's active members who work the orders
// (storefront.manage or order.handle).
func orderHandlers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
	return holdersOf(ctx, tx, tenant, access.StorefrontManage, access.OrderHandle)
}

// storefrontManagers are the business's active members who run the
// storefront: they work every place (phase 7).
func storefrontManagers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
	return holdersOf(ctx, tx, tenant, access.StorefrontManage)
}

// holdersOf are the business's active members holding any of perms.
func holdersOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, perms ...string) ([]uuid.UUID, error) {
	var held []string
	for _, x := range perms {
		held = append(held, access.Holding(x)...)
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT ms.user_id FROM memberships ms JOIN users u ON u.id = ms.user_id
		WHERE ms.tenant_id = $1 AND u.status = 'active'
		  AND CASE WHEN ms.role = ANY ($2) THEN ms.role = ANY ($3)
		      ELSE EXISTS (SELECT 1 FROM roles r WHERE r.tenant_id = ms.tenant_id AND r.name = ms.role AND r.permissions && $4) END
		ORDER BY ms.user_id`, tenant, access.BuiltinNames(), held, perms)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// pageOrderStarted is the orders' Started hook: an order from the page
// whose run started gets its card in the Taskiem chat of each person who
// works the orders, once (page_order_cards), when the business has chat
// tools on.
//
// A busy day of orders (phase 4): no order has a card of its own in the
// Taskiem chat any more: the chat's pinned bar and the day's card say how
// many there are, and the Orders tab works them. An order gets its card
// when it comes to be finished (accepted, its money settled: finishCard in
// order_finish.go), in place of an approval; PageOrderCards (tests of the
// cards) writes them from the start.
func (s *Server) pageOrderStarted(ctx context.Context, tenant uuid.UUID, ord storefront.Order) {
	if !s.PageOrderCards || !pageOrderKinds[ord.Kind] || s.Store == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	var fresh []uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		on, err := chatToolsOn(ctx, tx, tenant)
		if err != nil || !on {
			return err
		}
		people, err := orderHandlers(ctx, tx, tenant)
		if err != nil {
			return err
		}
		for _, u := range people {
			tag, err := tx.Exec(ctx, `INSERT INTO page_order_cards (tenant_id, order_id, user_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tenant, ord.ID, u)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				fresh = append(fresh, u)
			}
		}
		return nil
	})
	if err != nil {
		s.Logger.Warn("chat: the page order cards", "tenant", tenant, "reference", ord.Reference, "err", err)
		return
	}
	for _, u := range fresh {
		if err := s.keepOrderCard(ctx, tenant, ord, u); err != nil {
			s.Logger.Warn("chat: a page order card", "tenant", tenant, "reference", ord.Reference, "err", err)
		}
	}
}

// keepOrderCard writes an order's card in a person's Taskiem chat, its
// page_order_cards row made already.
func (s *Server) keepOrderCard(ctx context.Context, tenant uuid.UUID, ord storefront.Order, u uuid.UUID) error {
	b, _ := json.Marshal(pageOrderCard{Reference: ord.Reference})
	id := s.keepHistory(ctx, tenant, u, "web", false, "page_order", string(b), nil)
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if id == uuid.Nil {
			// Not kept: no card that could never be acted on.
			_, err := tx.Exec(ctx, `DELETE FROM page_order_cards WHERE tenant_id = $1 AND order_id = $2 AND user_id = $3`, tenant, ord.ID, u)
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE page_order_cards SET message_id = $4 WHERE tenant_id = $1 AND order_id = $2 AND user_id = $3`, tenant, ord.ID, u, id)
		return err
	})
}

// pageOrderItems is a basket in the card's words: "2 Jollof rice, 1 Chicken".
func pageOrderItems(lines []storefront.Line) string {
	parts := make([]string, 0, len(lines))
	for _, l := range lines {
		name := l.LineWords()
		if l.Unit != "" {
			unit := l.Unit
			if l.Quantity != 1 {
				unit += "s"
			}
			parts = append(parts, fmt.Sprintf("%s for %d %s", name, l.Quantity, unit))
			continue
		}
		parts = append(parts, fmt.Sprintf("%d %s", l.Quantity, name))
	}
	return strings.Join(parts, ", ")
}

// pageOrderCustomer is who the card names: the first name to those who
// may see customers' details, else the Orders list's mask.
func pageOrderCustomer(c storefront.Customer, reveal bool) string {
	name := strings.TrimSpace(c.Name)
	if name == "" || name == pii.Erased {
		return ""
	}
	if !reveal {
		m := c
		maskCustomer(&m)
		return m.Name
	}
	first, _, _ := strings.Cut(name, " ")
	return first
}

// cardOfOrder is a page order card as the order stands.
func cardOfOrder(o storefront.Order, reveal bool) pageOrderCard {
	return pageOrderCard{Reference: o.Reference, Status: o.Status, Customer: pageOrderCustomer(o.Customer, reveal), Items: pageOrderItems(o.Basket),
		Fulfilment: o.Fulfilment, Zone: o.Zone, TotalKobo: o.TotalKobo, DeliveryKobo: o.DeliveryKobo, Payment: o.Payment, PaidBy: o.PaidBy,
		Paid: o.PaidAt != nil, LeftKobo: o.LeftKobo(), Stage: o.Stage}
}

// orderDecideApprovals are the open "Needs your OK" approvals (the order
// workflow's decide step) the person may decide, by run, their subjects
// opened as the Approvals page has them.
func (s *Server) orderDecideApprovals(ctx context.Context, tx pgx.Tx, p *Principal, runs map[uuid.UUID]bool) (map[uuid.UUID]approvalItem, error) {
	out := map[uuid.UUID]approvalItem{}
	if len(runs) == 0 || p.UserID == uuid.Nil || !p.mayDecideAny() {
		return out, nil
	}
	items, raws, err := s.openApprovalsTx(ctx, tx, p)
	if err != nil {
		return nil, err
	}
	for i := range items {
		a := items[i]
		if a.StepID != "decide" || !runs[a.RunID] {
			continue
		}
		var v any
		if len(raws[i]) > 0 {
			if err := json.Unmarshal(raws[i], &v); err != nil {
				return nil, err
			}
		}
		if a.Subject, err = pii.Open(ctx, s.Store.PII, tx, p.TenantID, v, pii.Taint{}); err != nil {
			return nil, err
		}
		a.Subject = maskSubjectAccounts(a.Subject)
		out[a.RunID] = a
	}
	return out, nil
}

// attachPageOrderState gives each page order card the order as it stands
// now, for a person who works the orders; else the card is its reference
// alone.
func (s *Server) attachPageOrderState(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	cards := map[int]string{}
	for i, m := range msgs {
		if m.Kind != "page_order" {
			continue
		}
		var c pageOrderCard
		if json.Unmarshal([]byte(m.Text), &c) != nil || c.Reference == "" {
			continue
		}
		cards[i] = c.Reference
	}
	if len(cards) == 0 {
		return nil
	}
	gone := func(i int, ref string) {
		b, _ := json.Marshal(pageOrderCard{Reference: ref, Gone: true})
		msgs[i].Text = string(b)
	}
	if !p.Can(PermOrders) || s.Orders == nil {
		for i, ref := range cards {
			gone(i, ref)
		}
		return nil
	}
	reveal := p.Can(PermPIIReveal)
	orders := map[int]storefront.Order{}
	runs := map[uuid.UUID]bool{}
	for i, ref := range cards {
		o, err := s.Orders.GetOrder(ctx, tx, p.TenantID, ref)
		if errors.Is(err, storefront.ErrNoOrder) {
			gone(i, ref)
			continue
		}
		if err != nil {
			return err
		}
		orders[i] = o
		if o.Status == "received" && o.RunID != nil {
			runs[*o.RunID] = true
		}
	}
	approvals, err := s.orderDecideApprovals(ctx, tx, p, runs)
	if err != nil {
		return err
	}
	ready := s.Dispatch.Ready()
	riders, err := s.activeRidersTx(ctx, tx, p.TenantID)
	if err != nil {
		return err
	}
	set, err := orderqueue.SettingsTx(ctx, tx, p.TenantID)
	if err != nil {
		return err
	}
	manages := p.Can(PermStorefrontManage)
	var shown []shownPlace // read when a pickup needs it
	for i, o := range orders {
		c := cardOfOrder(o, reveal)
		if o.RunID != nil && o.Status == "received" {
			if a, ok := approvals[*o.RunID]; ok {
				c.Approval = &a
			}
		}
		var held *dispatch.Delivery
		if ready {
			d, err := s.Dispatch.HeldTx(ctx, tx, p.TenantID, o.ID)
			switch {
			case errors.Is(err, dispatch.ErrNoDelivery):
			case err != nil:
				return err
			default:
				held = &d
				c.Rider = &pageOrderRider{Name: d.Rider, Status: d.Status, Rating: d.Rating, PickedUpAt: d.PickedUpAt, DeliveredAt: d.DeliveredAt}
				switch d.Status {
				case "offered":
					c.Rider.ExpiresAt = &d.ExpiresAt
				case "accepted", "picked_up", "arrived":
					c.Rider.Phone = d.RiderPhone
				}
				if manages {
					c.Rider.FeeKobo, c.Rider.FeePaid = d.FeeKobo, d.FeePaid
				}
			}
		}
		w := wantsOf(o, held, riders, manages, set)
		c.Next, c.Also, c.Self = w.next, w.also, w.self
		// None out: it can be given to a rider when it is ready to go.
		c.Assign = c.Next == nextGiveRider
		if manages && o.Fulfilment == "pickup" && slices.Contains([]string{orderqueue.Awaiting, orderqueue.Working, orderqueue.Working2, orderqueue.Ready}, o.Stage) {
			if shown == nil {
				if shown, err = placesShownTx(ctx, tx, p.TenantID); err != nil {
					return err
				}
			}
			if at, ok := shownAt(shown, o.PlaceID); ok && at.Address == "" {
				c.AddressMissing = &at.ID
			}
		}
		b, _ := json.Marshal(c)
		msgs[i].Text = string(b)
	}
	return nil
}

// pageOrderShown are, for the person, the orders whose card is in their
// Taskiem chat (by order) and their runs: those orders' approval and
// needs-a-rider alerts are not shown beside the card.
func pageOrderShown(ctx context.Context, tx pgx.Tx, p *Principal) (orders, runs map[uuid.UUID]bool, err error) {
	orders, runs = map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	if p.UserID == uuid.Nil {
		return orders, runs, nil
	}
	rows, err := tx.Query(ctx, `SELECT o.id, o.run_id FROM page_order_cards c JOIN storefront_orders o ON o.tenant_id = c.tenant_id AND o.id = c.order_id
		JOIN chat_history h ON h.tenant_id = c.tenant_id AND h.id = c.message_id AND h.expires_at > now()
		WHERE c.tenant_id = $1 AND c.user_id = $2 AND c.created_at > now() - interval '30 days'`, p.TenantID, p.UserID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var run *uuid.UUID
		if err := rows.Scan(&id, &run); err != nil {
			return nil, nil, err
		}
		orders[id] = true
		if run != nil {
			runs[*run] = true
		}
	}
	return orders, runs, rows.Err()
}

// withoutPageOrders leaves out the approval (the decide step) and
// needs-a-rider alerts of orders whose card the person has.
func withoutPageOrders(list []chatAlert, orders, runs map[uuid.UUID]bool) []chatAlert {
	if len(orders) == 0 {
		return list
	}
	out := list[:0:0]
	for _, a := range list {
		id, _ := uuid.Parse(a.ID)
		switch {
		case a.Kind == "rider" && orders[id]:
			continue
		case a.Kind == "approval" && a.Approval != nil && a.Approval.StepID == "decide" && runs[a.Approval.RunID]:
			continue
		}
		out = append(out, a)
	}
	return out
}

// pageOrderChanged is a person's page order card whose order moved on.
type pageOrderChanged struct {
	message uuid.UUID
	at      time.Time
}

// pageOrdersChangedSince are the person's page order cards whose order
// changed after since (its status, a delivery's taps or rating), oldest
// first, for the chat's live stream.
func pageOrdersChangedSince(ctx context.Context, tx pgx.Tx, p *Principal, since time.Time) ([]pageOrderChanged, error) {
	// The cards written, and the requests to finish an order that read as
	// its card (finishRequestCards), where the order has none.
	rows, err := tx.Query(ctx, `WITH c AS (
		  SELECT tenant_id, order_id, message_id FROM page_order_cards
		   WHERE tenant_id = $1 AND user_id = $2 AND message_id IS NOT NULL AND created_at > now() - interval '30 days'
		  UNION ALL
		  SELECT * FROM (SELECT DISTINCT ON (h.approval_run) h.tenant_id, x.id, h.id FROM chat_history h
		     JOIN storefront_orders x ON x.tenant_id = h.tenant_id AND x.run_id = h.approval_run
		    WHERE h.tenant_id = $1 AND h.user_id = $2 AND h.expires_at > now() AND h.approval_step IN ('done', 'done_paid') AND h.created_at > now() - interval '30 days'
		      AND NOT EXISTS (SELECT 1 FROM page_order_cards k WHERE k.tenant_id = $1 AND k.order_id = x.id AND k.user_id = $2)
		    ORDER BY h.approval_run, h.created_at, h.id) old)
		SELECT c.message_id, GREATEST(o.updated_at, COALESCE(d.at, o.updated_at)) AS at
		FROM c JOIN storefront_orders o ON o.tenant_id = c.tenant_id AND o.id = c.order_id
		LEFT JOIN LATERAL (SELECT max(GREATEST(x.offered_at, COALESCE(x.answered_at, x.offered_at), COALESCE(x.accepted_at, x.offered_at),
		    COALESCE(x.picked_up_at, x.offered_at), COALESCE(x.arrived_at, x.offered_at), COALESCE(x.delivered_at, x.offered_at),
		    COALESCE(x.released_at, x.offered_at), COALESCE(x.rated_at, x.offered_at))) AS at
		  FROM deliveries x WHERE x.tenant_id = c.tenant_id AND x.order_id = c.order_id) d ON true
		WHERE GREATEST(o.updated_at, COALESCE(d.at, o.updated_at)) > $3
		ORDER BY at LIMIT 50`, p.TenantID, p.UserID, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (pageOrderChanged, error) {
		var x pageOrderChanged
		return x, r.Scan(&x.message, &x.at)
	})
}

// taskiemMessagesByID are the person's own Taskiem messages by id, as GET
// /v1/taskiem-chat gives them.
func (s *Server) taskiemMessagesByID(ctx context.Context, tx pgx.Tx, p *Principal, ids []uuid.UUID) ([]TaskiemMessage, error) {
	rows, err := tx.Query(ctx, `SELECT id, channel, inbound, kind, body, created_at, approval_run, approval_step FROM chat_history
		WHERE tenant_id = $1 AND user_id = $2 AND id = ANY ($3) AND expires_at > now() ORDER BY created_at, id`, p.TenantID, p.UserID, ids)
	if err != nil {
		return nil, err
	}
	type row struct {
		m   TaskiemMessage
		env map[string]any
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.m.ID, &x.m.Channel, &x.m.Inbound, &x.m.Kind, &x.env, &x.m.CreatedAt, &x.m.approvalRun, &x.m.approvalStep)
	})
	if err != nil {
		return nil, err
	}
	out := make([]TaskiemMessage, 0, len(got))
	for _, x := range got {
		v, err := openText(ctx, s.Store.PII, tx, p.TenantID, x.env)
		switch {
		case errors.Is(err, pii.ErrErased):
			x.m.Text = pii.Erased
		case err != nil:
			return nil, err
		default:
			x.m.Text, _ = v.(string)
		}
		out = append(out, x.m)
	}
	if err := s.finishRequestCards(ctx, tx, p, out); err != nil { // order_finish.go
		return nil, err
	}
	return out, s.attachPageOrderState(ctx, tx, p, out)
}

// getPageOrderCard is GET /v1/taskiem-chat/page-orders/{id}: the person's
// page order card (its message's id) as the order stands now, read again
// after an action taken from it.
func (s *Server) getPageOrderCard(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || p.UserID == uuid.Nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var out []TaskiemMessage
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.taskiemMessagesByID(r.Context(), tx, p, []uuid.UUID{id})
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(out) != 1 || out[0].Kind != "page_order" {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": out[0]})
}

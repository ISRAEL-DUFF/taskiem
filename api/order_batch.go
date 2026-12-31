package api

// A busy day of orders, phase 2 (docs/spec/busy-day.md): the queue the
// Orders tab lists, and actions on many orders at once.
//
//	GET  /v1/orders/queue   a page of one stage's orders, oldest first,
//	                        every kind together, with each tab's count
//	POST /v1/orders/batch   one action on up to 500 orders
//
// A batch takes each order as the one-order action takes it, through the
// same handler (an order's approval answered, a linked order's step), so a
// customer is told, a payment link sent, stock taken and the approval
// cards closed exactly as when the order is handled alone. Each order is
// its own transaction; the answer says which moved and why the others
// did not ("Ada is on it.", "It is already ready."). Sent again with the
// same key it answers the same and moves nothing again.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/storefront"
)

func (s *Server) orderBatchRoutes(r chi.Router) {
	r.With(s.need(PermOrders)).Get("/orders/queue", s.orderQueue)
	r.With(s.need(PermOrders), s.tenantWide).Post("/orders/batch", s.orderBatch)
}

// queueRow is one order as the queue lists it.
type queueRow struct {
	ID         uuid.UUID     `json:"id"`
	Reference  string        `json:"reference"`
	Kind       string        `json:"kind"`
	Linked     bool          `json:"linked"`
	Stage      string        `json:"stage"`
	StageName  string        `json:"stage_name"`
	Next       string        `json:"next,omitempty"`
	NextName   string        `json:"next_name,omitempty"`
	Who        string        `json:"who"`
	Items      string        `json:"items"`
	TotalKobo  int64         `json:"total_kobo"`
	Payment    string        `json:"payment"`
	Note       bool          `json:"note,omitempty"`
	Fulfilment string        `json:"fulfilment,omitempty"`
	Zone       string        `json:"zone,omitempty"`
	PlaceID    uuid.UUID     `json:"place_id"`
	CreatedAt  time.Time     `json:"created_at"`
	Auto       bool          `json:"accepted_by_itself,omitempty"`
	Taken      *queueTakenBy `json:"taken,omitempty"`
	// Rider is who was asked to deliver it, or has it, and how far: offered,
	// accepted, picked_up, arrived.
	Rider *queueRider `json:"rider,omitempty"`
	// Self: the business is delivering it itself.
	Self bool `json:"self,omitempty"`
}

type queueRider struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type queueTakenBy struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Mine   bool      `json:"mine"`
	Since  time.Time `json:"since"`
}

// itemsWords is an order's lines as a row says them: "2 × Parfait,
// 1 × Jollof rice", the first three and how many more.
func itemsWords(lines []storefront.Line) string {
	var parts []string
	for i, l := range lines {
		if i == 3 {
			parts = append(parts, fmt.Sprintf("%d more", len(lines)-3))
			break
		}
		parts = append(parts, fmt.Sprintf("%d × %s", max(l.Quantity, 1), l.LineName()))
	}
	return strings.Join(parts, ", ")
}

// queueWhat is itemsWords for an order; a booking, a hire or a space says
// its time instead (Order.What).
func queueWhat(o storefront.Order) string {
	if o.Kind == "booking" || o.Kind == "hire" || o.Kind == "space" {
		return o.What()
	}
	return itemsWords(o.Basket)
}

// paymentWord is how an order stands for money: paid, part_paid,
// on_delivery, credit (a linked business's, owed) or unpaid.
func paymentWord(o storefront.Order) string {
	switch {
	case o.TradePay == "to_pay":
		return "unpaid" // to be paid before it is prepared: never owed
	case o.LeftKobo() > 0:
		return "part_paid" // its deposit; the rest is still to come
	case o.PaidAt != nil || o.TradePay != "":
		return "paid"
	case o.PaidKobo > 0:
		return "part_paid"
	case o.Payment == "on_delivery":
		return "on_delivery"
	case o.Kind == "trade":
		return "credit"
	}
	return "unpaid"
}

// queueCursor is a page's last row, opaque to the caller.
func queueCursor(at time.Time, id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + "|" + id.String()))
}

func parseQueueCursor(c string) (*time.Time, *uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return nil, nil, err
	}
	at, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return nil, nil, errors.New("cursor")
	}
	t, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil, nil, err
	}
	u, err := uuid.Parse(id)
	if err != nil {
		return nil, nil, err
	}
	return &t, &u, nil
}

// orderQueue is GET /v1/orders/queue?stage=&place=&kind=customer|linked
// &payment=&cursor=&limit=: one tab's orders (to_accept unless named),
// oldest waiting first, 50 a page, and what each tab holds.
func (s *Server) orderQueue(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	qv := r.URL.Query()
	q := storefront.QueueQuery{Payment: qv.Get("payment")}
	var asked *uuid.UUID
	if v := qv.Get("place"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: place is a place's id", errBadRequest))
			return
		}
		asked = &id
	}
	switch qv.Get("kind") {
	case "":
	case "customer":
		q.Linked = new(bool)
	case "linked":
		q.Linked = new(bool)
		*q.Linked = true
	default:
		s.fail(w, r, fmt.Errorf("%w: kind is customer or linked", errBadRequest))
		return
	}
	if c := qv.Get("cursor"); c != "" {
		at, id, err := parseQueueCursor(c)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: cursor is the next_cursor of a page", errBadRequest))
			return
		}
		q.AfterAt, q.AfterID = at, id
	}
	q.NeedsRider = qv.Get("needs_rider") == "true"
	q.Limit, _ = strconv.Atoi(qv.Get("limit"))
	if q.Limit <= 0 || q.Limit > 200 {
		q.Limit = 50
	}
	stage := qv.Get("stage")
	if stage == "" {
		stage = orderqueue.ToAccept
	}
	out := map[string]any{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		set, err := orderqueue.SettingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		if !slicesContains(set.Used(), stage) {
			return fmt.Errorf("%w: That is not a step your orders go through. Choose a step from the list", errBadRequest)
		}
		q.Stages, q.Day = set.Members(stage), set.Day(time.Now())
		if q.NeedsRider {
			// Of every stage between accepted and out.
			q.Stages = []string{orderqueue.Working, orderqueue.Working2, orderqueue.Ready}
		}
		// A member limited to places sees only theirs (phase 7).
		if q.Places, err = placeScopeTx(r.Context(), tx, p, asked); err != nil {
			return err
		}
		list, err := s.Orders.QueueTx(r.Context(), tx, p.TenantID, q)
		if err != nil {
			return err
		}
		held, err := s.ridersOnTx(r.Context(), tx, p.TenantID, list)
		if err != nil {
			return err
		}
		rows := make([]queueRow, 0, len(list))
		names := map[uuid.UUID]string{}
		now := time.Now()
		for _, o := range list {
			x := queueRow{ID: o.ID, Reference: o.Reference, Kind: o.Kind, Linked: o.Kind == "trade", Stage: set.Shown(o.Stage),
				Items: queueWhat(o.Order), TotalKobo: o.TotalKobo, Payment: paymentWord(o.Order), Note: strings.TrimSpace(o.Customer.Message) != "",
				Fulfilment: o.Fulfilment, Zone: o.Zone, PlaceID: o.PlaceID, CreatedAt: o.CreatedAt, Auto: o.AcceptedByItself || strings.HasPrefix(o.DecidedBy, "system:")}
			x.StageName = set.Name(x.Stage)
			if n := set.Next(x.Stage, o.Fulfilment == "pickup"); n != "" {
				x.Next, x.NextName = n, set.Name(n)
			}
			if x.Next == orderqueue.Done && o.Kind != "trade" && o.Fulfilment == "pickup" && o.Stage != orderqueue.Ready && o.ReadyToldAt == nil {
				// Collected only once its customer was told to come.
				x.Next, x.NextName = nextTellReady, "Ready to collect"
			}
			if storefront.TakenOut(o.Order) && x.Next != "" {
				// Delivered only once somebody took it out: a rider's taps
				// move it, else the business says it is taking it.
				switch d := held[o.ID]; {
				case d != nil:
					x.Rider, x.Next, x.NextName = d, "", ""
				case o.Stage == orderqueue.OnTheWay:
					x.Self = true
				case x.Next == orderqueue.Done:
					x.Next, x.NextName = nextDeliverSelf, "I'll deliver it"
				}
			}
			if o.Kind == "trade" {
				x.Who = o.BuyerName
			} else {
				c := o.Customer
				maskCustomer(&c)
				x.Who = c.Name
			}
			if h := set.Holder(o.TakenBy, o.TakenActiveAt, now); h != nil {
				name, ok := names[*h]
				if !ok {
					_ = tx.QueryRow(r.Context(), `SELECT name FROM users WHERE id = $1`, *h).Scan(&name)
					names[*h] = name
				}
				x.Taken = &queueTakenBy{UserID: *h, Name: name, Mine: *h == p.UserID, Since: *o.TakenAt}
			}
			rows = append(rows, x)
		}
		counts, err := orderqueue.QueueCountsTx(r.Context(), tx, p.TenantID, q.Day, q.Places)
		if err != nil {
			return err
		}
		tabs := []stageCount{}
		for _, st := range set.Used() {
			var c orderqueue.Count
			for _, m := range set.Members(st) {
				c.Orders += counts[m].Orders
				c.TotalKobo += counts[m].TotalKobo
			}
			tabs = append(tabs, stageCount{Stage: st, Name: set.Name(st), Orders: c.Orders, TotalKobo: c.TotalKobo})
		}
		out["stage"] = stage
		out["orders"] = rows
		out["tabs"] = tabs
		if len(list) == q.Limit {
			last := list[len(list)-1]
			out["next_cursor"] = queueCursor(last.CreatedAt, last.ID)
		}
		return nil
	}); err != nil {
		s.fail(w, r, queueErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ridersOnTx are the riders asked for, or having, each of some orders.
func (s *Server) ridersOnTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list []storefront.QueueRow) (map[uuid.UUID]*queueRider, error) {
	out := map[uuid.UUID]*queueRider{}
	if !s.Dispatch.Ready() {
		return out, nil
	}
	var ids []uuid.UUID
	for _, o := range list {
		if storefront.TakenOut(o.Order) {
			ids = append(ids, o.ID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT order_id FROM deliveries WHERE tenant_id = $1 AND order_id = ANY ($2) AND status IN ('offered', 'accepted', 'picked_up', 'arrived')`, tenant, ids)
	if err != nil {
		return nil, err
	}
	on, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	for _, id := range on {
		d, err := s.Dispatch.HeldTx(ctx, tx, tenant, id)
		if err != nil {
			return nil, err
		}
		out[id] = &queueRider{Name: d.Rider, Status: d.Status}
	}
	return out, nil
}

func slicesContains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// The actions a batch takes.
var orderBatchActions = map[string]bool{
	"accept": true, "decline": true, "take": true, "let_go": true,
	orderqueue.Working: true, orderqueue.Working2: true, orderqueue.Ready: true, orderqueue.OnTheWay: true, "done": true,
	nextDeliverSelf: true, nextTellReady: true,
}

// maxOrderBatch is the most orders one batch takes.
const maxOrderBatch = 500

type orderBatchNot struct {
	Reference string `json:"reference"`
	Why       string `json:"why"`
}

type orderBatchResult struct {
	Action   string          `json:"action"`
	Moved    []string        `json:"moved"`
	NotMoved []orderBatchNot `json:"not_moved"`
}

// orderBatch is POST /v1/orders/batch {action, references, key}.
func (s *Server) orderBatch(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, fmt.Errorf("%w: a person works the orders", errForbidden))
		return
	}
	var in struct {
		Action     string   `json:"action"`
		References []string `json:"references"`
		Key        string   `json:"key"`
		Note       string   `json:"note"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	switch {
	case !orderBatchActions[in.Action]:
		s.fail(w, r, fmt.Errorf("%w: action is accept, decline, take, let_go, working, working2, ready, tell_ready, on_the_way, deliver_self or done", errBadRequest))
		return
	case len(in.References) == 0 || len(in.References) > maxOrderBatch:
		s.fail(w, r, fmt.Errorf("%w: 1 to %d orders at a time", errBadRequest, maxOrderBatch))
		return
	case len(in.Key) < 8 || len(in.Key) > 100:
		s.fail(w, r, fmt.Errorf("%w: key is 8 to 100 letters, the same when the batch is sent again", errBadRequest))
		return
	case utf8.RuneCountInString(in.Note) > 500:
		s.fail(w, r, fmt.Errorf("%w: a note is at most 500 letters", errBadRequest))
		return
	}
	// The key first, in its own transaction: a batch sent again answers
	// what it answered.
	var kept []byte
	fresh := false
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `DELETE FROM order_batches WHERE tenant_id = $1 AND created_at < now() - interval '7 days'`, p.TenantID); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `INSERT INTO order_batches (tenant_id, user_id, key, action) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			p.TenantID, p.UserID, in.Key, in.Action)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			fresh = true
			return nil
		}
		// A batch that never answered (the server stopped under it) is
		// taken up again after ten minutes: each order is checked anew, so
		// those it moved are said to be moved already.
		tag, err = tx.Exec(r.Context(), `UPDATE order_batches SET created_at = now() WHERE tenant_id = $1 AND user_id = $2 AND key = $3
			AND result IS NULL AND created_at < now() - interval '10 minutes'`, p.TenantID, p.UserID, in.Key)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			fresh = true
			return nil
		}
		return tx.QueryRow(r.Context(), `SELECT result FROM order_batches WHERE tenant_id = $1 AND user_id = $2 AND key = $3`, p.TenantID, p.UserID, in.Key).Scan(&kept)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !fresh {
		if kept == nil {
			s.fail(w, r, fmt.Errorf("%w: %s", errConflict, "That batch is still being done."))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(kept)
		return
	}
	// The batch runs to its end and keeps its answer though the caller
	// goes (a phone losing signal): its retry with the same key reads it.
	r = r.WithContext(context.WithoutCancel(r.Context()))
	res := orderBatchResult{Action: in.Action, Moved: []string{}, NotMoved: []orderBatchNot{}}
	seen := map[string]bool{}
	for _, ref := range in.References {
		ref = strings.ToUpper(strings.TrimSpace(ref))
		if ref == "" || seen[ref] {
			continue
		}
		seen[ref] = true
		if why := s.batchOne(r, p, ref, in.Action, in.Note); why != "" {
			res.NotMoved = append(res.NotMoved, orderBatchNot{Reference: ref, Why: why})
		} else {
			res.Moved = append(res.Moved, ref)
		}
	}
	raw, _ := json.Marshal(res)
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE order_batches SET result = $4 WHERE tenant_id = $1 AND user_id = $2 AND key = $3`,
			p.TenantID, p.UserID, in.Key, raw); err != nil {
			return err
		}
		return auditTx(r, tx, "orders.batch", in.Action, map[string]any{"moved": len(res.Moved), "not_moved": len(res.NotMoved)})
	}); err != nil {
		s.Logger.Warn("orders: keeping a batch's answer", "err", err)
	}
	writeJSON(w, http.StatusOK, res)
}

// orderBatchRow is what a batch reads of an order before taking it.
type orderBatchRow struct {
	id                              uuid.UUID
	kind, status, stage, fulfilment string
	run                             *uuid.UUID
	takenBy                         *uuid.UUID
	takenActive                     *time.Time
	place                           *uuid.UUID
}

// batchOne takes action on one order; "" when it moved, else why not, in
// a sentence for the person.
func (s *Server) batchOne(r *http.Request, p *Principal, ref, action, note string) string {
	ctx := r.Context()
	var o orderBatchRow
	var set orderqueue.Settings
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if set, err = orderqueue.SettingsTx(ctx, tx, p.TenantID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT id, kind, status, stage, COALESCE(fulfilment, ''), run_id, taken_by, taken_active_at, place_id FROM storefront_orders
			WHERE tenant_id = $1 AND reference = $2`, p.TenantID, ref).Scan(&o.id, &o.kind, &o.status, &o.stage, &o.fulfilment, &o.run, &o.takenBy, &o.takenActive, &o.place); err != nil {
			return err
		}
		// A member limited to places works only theirs (phase 7).
		return orderInMyPlacesTx(ctx, tx, p, o.place)
	})
	if errors.Is(err, errNotYourPlace) {
		return "It is another place's order."
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return "There is no such order."
	}
	if err != nil {
		s.Logger.Warn("orders: a batch reading an order", "reference", ref, "err", err)
		return "Something went wrong; try it alone."
	}
	shown := set.Shown(o.stage)
	switch action {
	case "take":
		return s.batchTx(r, func(tx pgx.Tx) error {
			_, err := orderqueue.TakeTx(ctx, tx, p.TenantID, ref, p.UserID)
			return err
		})
	case "let_go":
		return s.batchTx(r, func(tx pgx.Tx) error { return orderqueue.ReleaseTx(ctx, tx, p.TenantID, ref, p.UserID) })
	}
	if !orderqueue.Open(o.stage) {
		return "It is " + strings.ToLower(set.Name(o.stage)) + "."
	}
	if h := set.Holder(o.takenBy, o.takenActive, time.Now()); h != nil && *h != p.UserID {
		return s.heldWords(r, *h)
	}
	switch action {
	case "accept", "decline":
		if o.stage != orderqueue.ToAccept {
			if action == "accept" && o.stage != orderqueue.Awaiting {
				return "It is already accepted."
			}
			if o.stage == orderqueue.Awaiting {
				return "It is waiting for the customer."
			}
		}
		if o.kind == "trade" {
			body := map[string]any{}
			if note != "" {
				body["note"] = note
			}
			return s.subCall(r, s.tradeOrderStep, map[string]string{"id": ref, "step": action}, body)
		}
		ask := ""
		if o.run != nil {
			for _, step := range acceptSteps {
				if s.approvalOpen(ctx, p.TenantID, *o.run, step) && (step != offerStep || action == "accept") {
					ask = step
					break
				}
			}
		}
		if ask == "" {
			return s.decideNoRequest(r, p, ref, action, note, o.run)
		}
		body := map[string]any{"decision": "approved"}
		if action == "decline" {
			body["decision"] = "rejected"
		}
		if note != "" {
			body["comment"] = note
		}
		return s.subCall(r, s.decide, map[string]string{"run": o.run.String(), "step": ask}, body)
	case "done":
		if o.stage == orderqueue.ToAccept || o.stage == orderqueue.Awaiting {
			return "Accept it first."
		}
		if o.kind == "trade" {
			return s.subCall(r, s.tradeOrderStep, map[string]string{"id": ref, "step": "delivered"}, map[string]any{})
		}
		if o.run != nil {
			for _, step := range finishSteps {
				if s.approvalOpen(ctx, p.TenantID, *o.run, step) {
					if why := s.subCall(r, s.decide, map[string]string{"run": o.run.String(), "step": step}, map[string]any{"decision": "approved"}); why != "" {
						return why
					}
					if s.approvalOpen(ctx, p.TenantID, *o.run, step) {
						return "" // it needs someone else's yes too
					}
					break
				}
			}
		}
		// The order at once, not when its workflow comes to it.
		if _, err := s.Orders.Decide(ctx, p.TenantID, ref, "complete", "", p.Actor()); err != nil {
			if no := s.nameRider(ctx, p.TenantID, ref, err); no != nil {
				return no.Words()
			}
			return batchWhy(err)
		}
		return ""
	case nextDeliverSelf:
		if o.stage == orderqueue.ToAccept || o.stage == orderqueue.Awaiting {
			return "Accept it first."
		}
		why := s.batchTx(r, func(tx pgx.Tx) error { return s.deliverSelfTx(ctx, tx, p, ref) })
		if why == "" {
			s.tellMoved(ctx, p.TenantID, ref, orderqueue.OnTheWay)
		}
		return why
	}
	// To collect, and its customer not told yet, where Ready is not used or
	// the order shows in it already: told, the stage moved only to Ready
	// itself.
	if collect := o.kind != "trade" && o.fulfilment == "pickup"; action == nextTellReady || action == orderqueue.Ready && collect && !slicesContains(set.Used(), action) {
		if !collect {
			return "It is not for pickup."
		}
		if o.stage == orderqueue.ToAccept || o.stage == orderqueue.Awaiting {
			return "Accept it first."
		}
		if slicesContains(set.Used(), orderqueue.Ready) && o.stage != orderqueue.Ready {
			if why := s.batchTx(r, func(tx pgx.Tx) error {
				_, err := orderqueue.MoveTx(ctx, tx, p.TenantID, ref, orderqueue.Ready, p.UserID, false)
				return err
			}); why != "" {
				return why
			}
		}
		s.tellMoved(ctx, p.TenantID, ref, orderqueue.Ready)
		return ""
	}
	// A move a person makes: working, its second step, ready, on the way.
	if !slicesContains(set.Used(), action) {
		return "You do not use " + strings.ToLower(set.Name(action)) + "."
	}
	if action == orderqueue.OnTheWay && o.fulfilment == "pickup" {
		return "It is for pickup."
	}
	if o.kind == "trade" && (action == orderqueue.Ready || action == orderqueue.OnTheWay) && shown != action {
		step := "ready"
		if action == orderqueue.OnTheWay {
			step = "dispatched"
		}
		if why := s.subCall(r, s.tradeOrderStep, map[string]string{"id": ref, "step": step}, map[string]any{}); why != "" {
			return why
		}
		// The linked order's step moved its status; the stage follows
		// where it did not (a second step left).
	}
	why := s.batchTx(r, func(tx pgx.Tx) error {
		if action == orderqueue.OnTheWay && o.kind != "trade" {
			// Out with the business itself: not while a rider has it.
			if err := tx.QueryRow(ctx, `SELECT 1 FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, p.TenantID, ref).Scan(new(int)); err != nil {
				return err
			}
			if err := s.noRiderTx(ctx, tx, p.TenantID, o.id); err != nil {
				return err
			}
		}
		was, err := orderqueue.MoveTx(ctx, tx, p.TenantID, ref, action, p.UserID, false)
		if errors.Is(err, orderqueue.ErrMove) && o.kind == "trade" && was == action {
			return nil
		}
		return err
	})
	if why == "" && o.kind != "trade" {
		s.tellMoved(ctx, p.TenantID, ref, action)
	}
	return why
}

// batchTx runs fn for one order of a batch, answering why it did not
// move.
func (s *Server) batchTx(r *http.Request, fn func(tx pgx.Tx) error) string {
	err := s.tx(r, fn)
	var te *orderqueue.TakenError
	if errors.As(err, &te) {
		return s.heldWords(r, te.By)
	}
	return batchWhy(err)
}

// batchWhy is an error as a batch's answer says it.
func batchWhy(err error) string {
	if err == nil {
		return ""
	}
	err = queueErr(err)
	var self *selfError
	var no *storefront.NotOutError
	switch {
	case errors.As(err, &self):
		return self.Error()
	case errors.As(err, &no):
		return no.Words()
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, storefront.ErrNoOrder):
		return "There is no such order."
	case errors.Is(err, storefront.ErrDecision):
		return "It cannot be done now."
	case errors.Is(err, errConflict), errors.Is(err, errBadRequest), errors.Is(err, errForbidden):
		msg := err.Error()
		if i := strings.Index(msg, ": "); i >= 0 {
			msg = msg[i+2:]
		}
		return msg
	}
	return "Something went wrong; try it alone."
}

// heldWords is "Ada is on it.".
func (s *Server) heldWords(r *http.Request, by uuid.UUID) string {
	var name string
	_ = s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT name FROM users WHERE id = $1`, by).Scan(&name)
	})
	if w := firstWord(name); w != "" {
		return w + " is on it."
	}
	return "Someone else is on it."
}

// acceptSteps are the shop's own workflows' approvals that take what a
// customer sent or turn it down: an order's, a booking's, hire's or
// space's, and the place offered to someone on a class's waiting list.
var acceptSteps = []string{"decide", "ask", offerStep}

// startWait is how long a new order may take to get its request; one
// without it after that will not get one.
const startWait = 2 * time.Minute

// decideNoRequest accepts or declines an order that has no request to
// answer and will get none (no workflow took it, or its workflow broke or
// ended), so it is never stuck in To accept: the order moves, and its
// customer is told what its workflow would have said.
func (s *Server) decideNoRequest(r *http.Request, p *Principal, ref, action, note string, run *uuid.UUID) string {
	ctx := r.Context()
	var o storefront.Order
	var over bool
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if o, err = s.Orders.GetOrder(ctx, tx, p.TenantID, ref); err != nil {
			return err
		}
		if run == nil {
			over = time.Since(o.CreatedAt) > startWait
			return nil
		}
		return tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM runs WHERE id = $1 AND status NOT IN ('completed', 'failed', 'cancelled', 'needs_reconciliation'))`, *run).Scan(&over)
	}); err != nil {
		return batchWhy(err)
	}
	if !over {
		// Not being set up: with the desk, whose answer it waits for.
		if e, err := s.deskHas(ctx, p.TenantID, ref); err != nil {
			return batchWhy(err)
		} else if e != nil {
			if e.HolderName != "" {
				return "It is on the Desk with " + e.HolderName + ", who calls the customer. Answer it there."
			}
			return "It is on the Desk, waiting for an answer. Answer it there."
		}
		return "It is still being set up. Try again in a minute."
	}
	if _, err := s.Orders.Decide(ctx, p.TenantID, ref, action, note, p.Actor()); err != nil {
		return batchWhy(err)
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if o, err = s.Orders.GetOrder(ctx, tx, p.TenantID, ref); err != nil {
			return err
		}
		return auditTx(r, tx, "storefront.order_"+action, ref, map[string]any{"no_request": true})
	}); err != nil {
		return batchWhy(err)
	}
	say, args := "order_confirmed_pickup", []string{"reference", ref}
	switch {
	case action == "decline" && o.Status == "refund_due":
		say, args = "order_declined_refund", append(args, "total", storefront.FormatNaira(o.RefundKobo()))
	case action == "decline":
		say = "order_declined"
	case o.Kind == "booking" && o.StartsAt != nil:
		var link string
		if err := s.tx(r, func(tx pgx.Tx) (err error) {
			link, err = s.Orders.ChatStatusLink(ctx, tx, p.TenantID, o)
			return err
		}); err != nil {
			s.Logger.Warn("orders: a booking's link", "reference", ref, "err", err)
		}
		say, args = "booking_confirmed", append(args, "service", o.ServiceName, "when", storefront.When(*o.StartsAt), "link", link)
	case o.Payment == "after_accept" && o.Payable() >= 100:
		link, err := s.Orders.PaymentLink(ctx, p.TenantID, ref, 0)
		if err != nil {
			s.Logger.Warn("orders: a payment link for an order with no request", "reference", ref, "err", err)
			break // told it is taken; paying is agreed with them
		}
		url, _ := link["url"].(string)
		total, _ := link["total"].(string)
		say, args = "order_pay", append(args, "total", total, "url", url)
	case o.Fulfilment == "delivery":
		say = "order_confirmed_delivery"
	}
	if _, err := s.Orders.NotifySay(ctx, p.TenantID, ref, say, "decided:"+action+":"+ref, args...); err != nil {
		s.Logger.Warn("orders: telling a customer of an order with no request", "reference", ref, "err", err)
	}
	return ""
}

// approvalOpen reports whether the run's approval step is waiting.
func (s *Server) approvalOpen(ctx context.Context, tenant, run uuid.UUID, step string) bool {
	var open bool
	_ = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM approvals WHERE run_id = $1 AND step_id = $2 AND status = 'open')`, run, step).Scan(&open)
	})
	return open
}

// tellReady tells a customer their order is ready, as "order <ref>
// ready" in chat does: the business's name and the reference.
func (s *Server) tellReady(ctx context.Context, tenant uuid.UUID, ref string) {
	var name string
	_ = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		if sf, err := storefront.Get(ctx, tx, tenant); err == nil && sf.Draft.Name != "" {
			name = sf.Draft.Name
			return nil
		}
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name)
	})
	text := s.readyWords(ctx, tenant, ref, name)
	if _, err := s.Orders.NotifyStep(ctx, tenant, ref, storefront.StepReady, text, "", "ready:"+ref); err != nil {
		s.Logger.Warn("orders: telling a customer their order is ready", "tenant", tenant, "reference", ref, "err", err)
	}
}

// readyWords is "your order is ready" to its customer, in the business's
// language for them: a pickup says where, "Lekki shop, 4 Admiralty Way"
// (pickup_from.go). In the Taskiem app, in their chat with the business,
// it does not begin with the business's name.
func (s *Server) readyWords(ctx context.Context, tenant uuid.UUID, ref, name string) string {
	at, kind, err := s.collectedAt(ctx, tenant, ref)
	if err != nil {
		s.Logger.Warn("orders: where an order is collected", "tenant", tenant, "reference", ref, "err", err)
	}
	l := s.Orders.CustomerLanguage(ctx, tenant)
	place := at.placeTold()
	if at.Address == "" && at.Name == name {
		place = "" // no address said: only that it is ready
	}
	switch {
	case kind == "app" && place != "":
		return tr(l, "customer.order_ready_here_at", "reference", ref, "place", place)
	case kind == "app":
		return tr(l, "customer.order_ready_here", "reference", ref)
	case place != "":
		if at.Name == name {
			place = at.Address // the message begins with the name
		}
		return tr(l, "customer.order_ready_at", "name", name, "reference", ref, "place", place)
	}
	return tr(l, "customer.order_ready", "name", name, "reference", ref)
}

// tellMoved tells a customer their order moved on, where that is a step
// they hear of (storefront.StepTold): ready, and on its way when no rider
// has it or is offered it (a rider's taps tell their own, with the rider's
// name and number). Either way "on its way" is told once (its step key).
func (s *Server) tellMoved(ctx context.Context, tenant uuid.UUID, ref, stage string) {
	var kind string
	if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT kind FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, ref).Scan(&kind)
	}); err != nil || kind == "trade" {
		return // a linked business hears of its order from the order itself
	}
	switch stage {
	case orderqueue.Ready:
		s.tellReady(ctx, tenant, ref)
	case orderqueue.OnTheWay:
		var rider bool
		_ = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM deliveries d JOIN storefront_orders o ON o.id = d.order_id
				WHERE o.tenant_id = $1 AND o.reference = $2 AND d.status IN ('offered', 'accepted', 'picked_up', 'arrived', 'delivered'))`, tenant, ref).Scan(&rider)
		})
		if rider {
			return
		}
		if _, err := s.Orders.NotifySay(ctx, tenant, ref, "order_on_way", "", "reference", ref); err != nil {
			s.Logger.Warn("orders: telling a customer their order is on its way", "tenant", tenant, "reference", ref, "err", err)
		}
	}
}

// subCall takes one order's action through the handler that takes it
// alone, as the caller (their principal, their permissions), answering ""
// when it was taken, else the handler's reason.
func (s *Server) subCall(r *http.Request, h http.HandlerFunc, params map[string]string, body any) string {
	raw, _ := json.Marshal(body)
	rc := chi.NewRouteContext()
	for k, v := range params {
		rc.URLParams.Add(k, v)
	}
	ctx := context.WithValue(r.Context(), chi.RouteCtxKey, rc)
	// Never sent: handed straight to the handler.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/orders/batch", bytes.NewReader(raw))
	if err != nil {
		return "Something went wrong; try it alone."
	}
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = r.RemoteAddr
	rec := &subRecorder{header: http.Header{}}
	h(rec, req)
	if rec.status == 0 {
		rec.status = http.StatusOK
	}
	if rec.status == http.StatusAccepted {
		// Not taken: waiting on someone (a price below the floor, for
		// the owner to agree).
		var waiting struct {
			Waiting string `json:"waiting"`
		}
		_ = json.Unmarshal(rec.body.Bytes(), &waiting)
		if waiting.Waiting != "" {
			return "It waits for the owner to agree the price."
		}
	}
	if rec.status < 300 {
		return ""
	}
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(rec.body.Bytes(), &e)
	switch {
	case e.Error == "":
		return "It cannot be done now."
	case rec.status >= 500:
		return "Something went wrong; try it alone."
	}
	return queueSentence(e.Error)
}

// queueSentence is an answer's error as a sentence: a capital, a stop.
func queueSentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	s = strings.ToUpper(s[:1]) + s[1:]
	if !strings.HasSuffix(s, ".") {
		s += "."
	}
	return s
}

// subRecorder keeps a handler's answer.
type subRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *subRecorder) Header() http.Header { return w.header }
func (w *subRecorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(b)
}
func (w *subRecorder) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}

package api

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Orders from customers' messages (docs/spec/chat-five-more-flows.md, flow
// 1, phase 2). What a customer writes to the business's own number is read
// (engine/orders/read) against the business's catalogue into a draft order:
// a card in their thread, for staff who handle orders. Staff answer its
// questions, change it, send its questions to the customer as one message,
// and confirm it: then it is an order of the kind chat (storefront), and
// the customer gets the order, its total and how to pay, in their thread.
// Nothing is confirmed, priced or sent by the model.

// draftBody is a draft as kept (sealed under the customer's subject): what
// was read, and what staff set.
type draftBody struct {
	read.Draft
	Zone         string `json:"zone,omitempty"`
	DeliveryKobo int64  `json:"delivery_kobo,omitempty"`
	// ZoneBy is who set the delivery area: "reader" (from the address,
	// followed when the address changes) or "staff" (never changed by
	// the reader); "" on drafts from before it was kept.
	ZoneBy string `json:"zone_by,omitempty"`
	// FeeAsk: the address is in none of the business's delivery areas and
	// nobody has set its fee, so staff are asked (0 says it is free).
	FeeAsk bool   `json:"fee_ask,omitempty"`
	Pay    string `json:"pay,omitempty"`
	// Priced are the lines whose price staff set: kept when the catalogue's
	// change.
	Priced []int `json:"priced,omitempty"`
	// NotSold are the things the customer asked for that the business does
	// not sell, as they wrote them: taken off by staff, and the customer
	// told with the order (phase 4).
	NotSold []string `json:"not_sold,omitempty"`
	// ToConfirm: the whole order went to the customer to confirm (ask with
	// no questions); their yes confirms it (confirmOnYes). SentVersion is
	// the version they were sent: a change since is "changed since you
	// sent it", and their yes to the old one confirms nothing.
	ToConfirm   bool `json:"to_confirm,omitempty"`
	SentVersion int  `json:"sent_version,omitempty"`
	// CashPayment and CashEntry: confirmed paid in cash (Pay cash), the
	// order's payment and the money log's cash in that it counts, both
	// undone by Undo (POST /v1/order-drafts/{id}/cash/undo).
	CashPayment *uuid.UUID `json:"cash_payment,omitempty"`
	CashEntry   *uuid.UUID `json:"cash_entry,omitempty"`
	// PickupPlace is the shop a pickup is collected from, chosen by staff
	// or by the customer (order_drafts_places.go), with its name as it
	// was then.
	PickupPlace        *uuid.UUID `json:"pickup_place,omitempty"`
	PickupPlaceName    string     `json:"pickup_place_name,omitempty"`
	PickupPlaceAddress string     `json:"pickup_place_address,omitempty"`
}

func (b draftBody) total() int64 {
	t := b.Total()
	if b.Fulfilment == "delivery" {
		t += b.DeliveryKobo
	}
	return t
}

func (b draftBody) priced(i int) bool {
	for _, p := range b.Priced {
		if p == i {
			return true
		}
	}
	return false
}

// orderDraftView is a draft as its card shows it.
type orderDraftView struct {
	ID           uuid.UUID   `json:"id"`
	ChatID       uuid.UUID   `json:"chat_id"`
	MessageID    *uuid.UUID  `json:"message_id,omitempty"`
	Status       string      `json:"status"`
	Lines        []read.Line `json:"lines"`
	Fulfilment   string      `json:"fulfilment,omitempty"`
	Address      string      `json:"address,omitempty"`
	When         string      `json:"when,omitempty"`
	Note         string      `json:"note,omitempty"`
	Zone         string      `json:"zone,omitempty"`
	DeliveryKobo int64       `json:"delivery_kobo"`
	Pay          string      `json:"pay,omitempty"`
	ItemsKobo    int64       `json:"items_kobo"`
	TotalKobo    int64       `json:"total_kobo"`
	// Questions is how many lines wait on a question; Ready, whether it
	// can be confirmed as it stands.
	Questions int  `json:"questions"`
	Ready     bool `json:"ready"`
	// Waits is why it cannot be confirmed yet, in a sentence.
	Waits       string     `json:"waits,omitempty"`
	Version     int        `json:"version"`
	Reference   string     `json:"reference,omitempty"`
	OrderStatus string     `json:"order_status,omitempty"`
	ByReader    bool       `json:"by_reader"`
	AskedAt     *time.Time `json:"asked_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	// NotSold are the things asked for that the business does not sell,
	// told to the customer with the order.
	NotSold []string `json:"not_sold,omitempty"`
	// FeeAsk: its address is in none of the business's delivery areas, so
	// staff set the fee (0 when free) before it goes.
	FeeAsk bool `json:"fee_ask,omitempty"`
	// CustomerName is who the order is for, on the business's list of
	// orders sent to customers to confirm (GET /v1/order-drafts).
	CustomerName string `json:"customer_name,omitempty"`
	// ToConfirm: asked, the whole order sent to the customer to confirm;
	// ChangedSinceSent: changed since, so it waits to be sent again.
	ToConfirm        bool `json:"to_confirm,omitempty"`
	ChangedSinceSent bool `json:"changed_since_sent,omitempty"`
	// CashPaymentID: confirmed paid in cash, still undoable by
	// POST /v1/order-drafts/{id}/cash/undo.
	CashPaymentID *uuid.UUID `json:"cash_payment_id,omitempty"`
	// PickupPlaceID and PickupPlace: a pickup's shop, chosen (its id and
	// name); none chosen for a business with several pickup places, staff
	// choose it as they confirm, or the customer as they say yes.
	PickupPlaceID *uuid.UUID `json:"pickup_place_id,omitempty"`
	PickupPlace   string     `json:"pickup_place,omitempty"`
}

// draftRow is a draft as read, opened.
type draftRow struct {
	id, chat, tenant uuid.UUID
	message          *uuid.UUID
	status           string
	body             draftBody
	version          int
	order            *uuid.UUID
	reference        string
	madeBy           string
	askedAt          *time.Time
	createdAt        time.Time
	updatedAt        time.Time
	subject          string // the customer's, from the thread
	orderStatus      string
}

const draftCols = `d.id, d.conversation_id, d.tenant_id, d.message_id, d.status, d.body, d.version, d.order_id, COALESCE(d.reference, ''), d.made_by,
	d.asked_at, d.created_at, d.updated_at, c.subject_id, COALESCE(o.status, '')`

const draftFrom = ` FROM order_drafts d JOIN customer_conversations c ON c.id = d.conversation_id LEFT JOIN storefront_orders o ON o.id = d.order_id`

// errDraftNone is a draft the business does not have.
var errDraftNone = errors.New("no such order")

// errDraftChanged is a change made on a draft someone changed since.
var errDraftChanged = customerSendErr{http.StatusConflict, "someone changed this order since you opened it; look at it again"}

func (s *Server) scanDrafts(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rows pgx.Rows) ([]draftRow, error) {
	type raw struct {
		r    draftRow
		body []byte
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var x raw
		err := r.Scan(&x.r.id, &x.r.chat, &x.r.tenant, &x.r.message, &x.r.status, &x.body, &x.r.version, &x.r.order, &x.r.reference, &x.r.madeBy,
			&x.r.askedAt, &x.r.createdAt, &x.r.updatedAt, &x.r.subject, &x.r.orderStatus)
		return x, err
	})
	if err != nil {
		return nil, err
	}
	out := make([]draftRow, 0, len(list))
	for _, x := range list {
		text, err := s.openCustomerText(ctx, tx, tenant, x.body)
		if err != nil {
			return nil, err
		}
		if text != "" {
			_ = json.Unmarshal([]byte(text), &x.r.body)
		}
		out = append(out, x.r)
	}
	return out, nil
}

// draftTx reads one draft, locked for a change when lock says so.
func (s *Server) draftTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, idText string, lock bool) (draftRow, error) {
	id, err := uuid.Parse(idText)
	if err != nil {
		return draftRow{}, errDraftNone
	}
	q := `SELECT ` + draftCols + draftFrom + ` WHERE d.tenant_id = $1 AND d.id = $2`
	if lock {
		q += ` FOR UPDATE OF d`
	}
	rows, err := tx.Query(ctx, q, tenant, id)
	if err != nil {
		return draftRow{}, err
	}
	list, err := s.scanDrafts(ctx, tx, tenant, rows)
	if err != nil {
		return draftRow{}, err
	}
	if len(list) == 0 {
		return draftRow{}, errDraftNone
	}
	return list[0], nil
}

// saveDraftTx writes a draft's body (sealed), total and status, one
// version on, by who.
func (s *Server) saveDraftTx(ctx context.Context, tx pgx.Tx, d *draftRow, by string) error {
	read.EnsureIDs(&d.body.Draft)
	raw, _ := json.Marshal(d.body)
	sealed, err := pii.SealText(ctx, s.Store.PII, tx, d.tenant, d.subject, "other", string(raw))
	if err != nil {
		return err
	}
	d.version++
	var ref, confirmedBy *string
	if d.order != nil {
		ref, confirmedBy = &d.reference, &by
	}
	return tx.QueryRow(ctx, `UPDATE order_drafts SET body = $3, total_kobo = $4, status = $5, version = $6, changed_by = $7, asked_at = $8,
		order_id = COALESCE($9, order_id), reference = COALESCE($10, reference), confirmed_by = COALESCE(confirmed_by, $11), updated_at = now()
		WHERE tenant_id = $1 AND id = $2 RETURNING updated_at`,
		d.tenant, d.id, sealed, d.body.total(), d.status, d.version, by, d.askedAt, d.order, ref, confirmedBy).Scan(&d.updatedAt)
}

func (d draftRow) view() orderDraftView {
	lines := d.body.Lines
	if lines == nil {
		lines = []read.Line{}
	}
	v := orderDraftView{ID: d.id, ChatID: d.chat, MessageID: d.message, Status: d.status, Lines: lines,
		Fulfilment: d.body.Fulfilment, Address: d.body.Address, When: d.body.When, Note: d.body.Note, Zone: d.body.Zone,
		DeliveryKobo: d.body.DeliveryKobo, Pay: d.body.Pay, ItemsKobo: d.body.Total(), TotalKobo: d.body.total(),
		Questions: len(d.body.Open()), Version: d.version, Reference: d.reference, OrderStatus: d.orderStatus,
		ByReader: d.madeBy == "reader", AskedAt: d.askedAt, CreatedAt: d.createdAt, UpdatedAt: d.updatedAt, NotSold: d.body.NotSold}
	if d.body.Fulfilment != "delivery" {
		v.DeliveryKobo = 0
	}
	v.FeeAsk = d.body.FeeAsk && d.body.Fulfilment == "delivery" && (d.status == "open" || d.status == "asked")
	if d.status == "asked" {
		v.ToConfirm = d.body.ToConfirm
		v.ChangedSinceSent = d.changedSinceSent()
	}
	if d.status == "confirmed" && d.body.Pay == storefront.ChatPayCash {
		v.CashPaymentID = d.body.CashPayment
	}
	if d.body.Fulfilment == "pickup" && d.body.PickupPlace != nil {
		v.PickupPlaceID, v.PickupPlace = d.body.PickupPlace, d.body.PickupPlaceName
	}
	if why := d.ready(); why != "" {
		if d.status == "open" || d.status == "asked" {
			v.Waits = capitalFirst(why) + "."
		}
	} else {
		v.Ready = true
	}
	return v
}

// changedSinceSent: asked, and changed since the customer was sent it.
func (d draftRow) changedSinceSent() bool {
	return d.status == "asked" && d.body.SentVersion > 0 && d.version != d.body.SentVersion
}

// ready says why a draft cannot be confirmed yet, or "".
func (d draftRow) ready() string {
	b := d.body
	switch {
	case d.status != "open" && d.status != "asked":
		return "this order is " + d.status
	case len(b.Lines) == 0:
		return "the order has no items"
	case len(b.Open()) > 0:
		return "answer its questions first"
	case !b.Complete():
		return "every line needs an item from your catalogue, how many, and a price"
	case b.Fulfilment == "":
		return "say whether it is delivered or picked up"
	case b.Fulfilment == "delivery" && b.Address == "" && b.Zone == "":
		return "say where to deliver it"
	case b.Fulfilment == "delivery" && b.FeeAsk:
		return "this address is in none of your delivery areas: set the delivery fee, 0 if it is free"
	}
	for _, l := range b.Lines {
		if l.Out {
			if l.Left != nil && *l.Left > 0 {
				return fmt.Sprintf("only %d %s left: change how many, or remove it", *l.Left, l.Name)
			}
			return l.Name + " is not available now: remove it, or pick another"
		}
	}
	return ""
}

// --- reading ---

// readCustomerOrder reads what a customer wrote into the thread's order:
// their answers, and anything more they ask for, onto the draft being
// worked on; else a new draft, when it orders anything. It runs after the
// message is kept, away from the webhook (WhatsApp waits for no one), at a
// pace per thread: a plain order is read by the understanding engine on
// every plan, the rest by the model only within the plan's AI and the
// business's AI budget. Nothing is said to the customer.
func (s *Server) readCustomerOrder(tenant, chat, message uuid.UUID, text string) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	// A few at a time on this server, so a burst of messages never runs
	// many model calls at once; one waits its turn within its time.
	select {
	case orderReads <- struct{}{}:
		defer func() { <-orderReads }()
	case <-ctx.Done():
		s.Logger.Warn("orders: a customer's message not read in time", "tenant", tenant)
		return
	}
	if err := s.readCustomerOrderNow(ctx, tenant, chat, message, text); err != nil && !errors.Is(err, context.Canceled) {
		s.Logger.Warn("orders: reading a customer's message", "tenant", tenant, "err", err)
	}
}

// orderReads holds the background reads (and voice notes put in words)
// running at once on this server.
var orderReads = make(chan struct{}, 8)

// ordersReadable reports whether a business's customers' messages are
// read for orders at all: Orders on. A plain order is read by the
// understanding engine on every plan (the founder, 3 December 2026); the
// model reads the rest only where customerReadable says.
func (s *Server) ordersReadable(ctx context.Context, tenant uuid.UUID) bool {
	if s.Orders == nil {
		return false
	}
	var on areas.State
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		on, err = areas.Load(ctx, tx, tenant)
		return err
	}); err != nil || !on.On(areas.Orders) {
		return false
	}
	return true
}

// customerReadable reports whether the model may read a business's
// customers' messages for orders: Orders on, a model, the plan's AI and
// budget left.
func (s *Server) customerReadable(ctx context.Context, tenant uuid.UUID) (ai.Provider, bool) {
	model := s.chatModel()
	if model == nil || !s.ordersReadable(ctx, tenant) {
		return nil, false
	}
	if s.Billing != nil && s.Billing.Require(ctx, tenant, billing.FeatureAI) != nil {
		return nil, false
	}
	limit, used, err := s.aiBudget(ctx, tenant)
	if err != nil || (limit > 0 && used >= limit) {
		return nil, false
	}
	// A customer's words leave with their numbers and emails masked.
	return ai.Redacted(model), true
}

func (s *Server) readCustomerOrderNow(ctx context.Context, tenant, chat, message uuid.UUID, text string) error {
	if !s.limiter("order-read:"+chat.String(), time.Minute, 6).Allow() || !s.limiter("order-read-tenant:"+tenant.String(), 2*time.Second, 30).Allow() {
		return nil
	}
	if !s.ordersReadable(ctx, tenant) {
		return nil
	}
	items, err := s.catalogueFor(ctx, tenant)
	if err != nil || len(items) == 0 {
		return err
	}
	// The draft being worked on, if any: the message may answer it. A
	// customer who sent STOP is not read: nothing can be sent to them.
	var open *draftRow
	var stopped bool
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT stopped_at IS NOT NULL FROM customer_conversations WHERE tenant_id = $1 AND id = $2`, tenant, chat).Scan(&stopped); err != nil || stopped {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+draftCols+draftFrom+` WHERE d.tenant_id = $1 AND d.conversation_id = $2 AND d.status IN ('open', 'asked')`, tenant, chat)
		if err != nil {
			return err
		}
		list, err := s.scanDrafts(ctx, tx, tenant, rows)
		if len(list) > 0 {
			open = &list[0]
		}
		return err
	})
	if err != nil || stopped {
		return err
	}
	if open != nil && len(open.body.Lines) == 0 && open.madeBy != "reader" {
		// An empty order staff started (New order, left or not yet filled)
		// holds nothing to answer: the message is read as a new order,
		// whose lines go onto it (draftFromSaid), with no model too.
		open = nil
	}
	// The understanding engine first (order_drafts_engine.go): plainly an
	// order, it is read with no model; lines of things with how many are an
	// order even when they name nothing in the catalogue.
	engineSaid, shaped, sure := engineOrder(text)
	if open == nil && !read.MightOrder(text, items) && !shaped {
		return nil
	}
	var said read.Said
	var askedIDs []string
	if open == nil && sure {
		said = engineSaid
	} else {
		model, readable := s.customerReadable(ctx, tenant)
		if !readable {
			// No model here (none, AI not on the plan, or its budget spent):
			// only what the engine reads plainly is read.
			return nil
		}
		var ok bool
		if said, askedIDs, ok, err = s.readOrderByModel(ctx, tenant, model, text, items, open); !ok || err != nil {
			return err
		}
	}
	return s.draftFromSaid(ctx, tenant, chat, message, said, askedIDs, items, open)
}

// readOrderByModel reads a customer's message with the model: an order,
// or answers to the questions the open draft asked. ok is false when the
// model's answer is not one.
func (s *Server) readOrderByModel(ctx context.Context, tenant uuid.UUID, model ai.Provider, text string, items []storefront.Item, open *draftRow) (read.Said, []string, bool, error) {
	// The questions as numbered for the model, by the lines they wait on:
	// an answer goes to its own line, whatever staff change meanwhile.
	var asked []read.Question
	var askedIDs []string
	if open != nil {
		read.EnsureIDs(&open.body.Draft)
		askedIDs = open.body.AskedIDs()
		for _, id := range askedIDs {
			asked = append(asked, *open.body.Lines[open.body.LineAt(id)].Ask)
		}
	}
	req := read.Request(text, items, asked)
	release, err := s.reserveAI(ctx, tenant, "order_read", req.Estimate(), chatAIReservation)
	if err != nil {
		// Over the business's AI budget: the message is not read, and that
		// is not a failure to log.
		return read.Said{}, nil, false, nil //nolint:nilerr // no budget left is not an error here
	}
	resp, err := model.Complete(ctx, req)
	said, perr := read.Parse(resp)
	outcome, errText := "valid", ""
	switch {
	case err != nil:
		outcome, errText = "error", err.Error()
	case perr != nil:
		outcome = "unparseable"
	case !said.Orderable && len(said.Answers) == 0:
		outcome = "unknown"
	}
	s.recordModelCallFor(ctx, tenant, "system:orders", "order_read", "orderread", model, resp, outcome, errText)
	release()
	if outcome != "valid" {
		return read.Said{}, nil, false, err
	}
	return said, askedIDs, true, nil
}

// draftFromSaid puts what a customer's message says onto their thread's
// order: answers onto the open draft, or a new draft of its lines.
func (s *Server) draftFromSaid(ctx context.Context, tenant, chat, message uuid.UUID, said read.Said, askedIDs []string, items []storefront.Item, open *draftRow) error {
	// onto puts said onto the thread's draft; merged, as another message's
	// lines, only onto one the reader made or one still empty.
	onto := func(tx pgx.Tx, id uuid.UUID, said read.Said, asked []string, merged bool) (bool, error) {
		d, err := s.draftTx(ctx, tx, tenant, id.String(), true)
		if err != nil {
			return false, err
		}
		if d.status != "open" && d.status != "asked" {
			return false, nil
		}
		if merged && d.madeBy != "reader" && len(d.body.Lines) > 0 {
			// Staff's order, filled since this message was read: their
			// order is left as it is, and the message for staff to read.
			return false, nil
		}
		if !read.ApplyAnswers(&d.body.Draft, said, items, asked) {
			return false, nil
		}
		// Lines they added, said in another unit: converted, or asked.
		if err := convertDraftUnits(ctx, tx, tenant, &d.body.Draft, items); err != nil {
			return false, err
		}
		d.body.keepNotSold(items)
		read.Refresh(&d.body.Draft, items, d.body.priced)
		if d.status == "asked" && len(d.body.Open()) == 0 {
			// Every question answered: back with staff.
			d.status = "open"
		}
		return true, s.saveDraftTx(ctx, tx, &d, "reader")
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if open != nil {
			_, err := onto(tx, open.id, said, askedIDs, false)
			return err
		}
		// Words staff gave an item before ("malt" is Malta Guinness here).
		if err := withOrderWords(ctx, tx, tenant, &said, items); err != nil {
			return err
		}
		draft := read.Match(said, items)
		if len(draft.Lines) == 0 {
			return nil
		}
		// "2 cartons" of a thing sold by the piece: converted, or asked.
		if err := convertDraftUnits(ctx, tx, tenant, &draft, items); err != nil {
			return err
		}
		var subject string
		if err := tx.QueryRow(ctx, `SELECT subject_id FROM customer_conversations WHERE tenant_id = $1 AND id = $2`, tenant, chat).Scan(&subject); err != nil {
			return err
		}
		d := draftRow{id: uuid.Must(uuid.NewV7()), chat: chat, tenant: tenant, message: &message, status: "open", subject: subject,
			body: draftBody{Draft: draft}}
		// The delivery area the address is in, and its fee: the reader's,
		// to follow the address when staff change it.
		d.body.ZoneBy = zoneByReader
		if draft.Fulfilment != "pickup" && draft.Address != "" {
			zones, err := storefront.Zones(ctx, tx, tenant)
			if err != nil {
				return err
			}
			if z, ok, err := zoneForAddress(ctx, tx, tenant, draft.Address, zones); err != nil {
				return err
			} else if ok {
				d.body.Zone, d.body.DeliveryKobo = z.Name, z.FeeKobo
			} else {
				d.body.FeeAsk = len(zones) > 0
			}
		}
		return s.insertDraftTx(ctx, tx, &d, "reader")
	})
	if !errors.Is(err, errDraftOpen) {
		return err
	}
	// Another message of theirs made the thread's order meanwhile (an order
	// sent in two messages): this one's lines go onto it. Staff's own order
	// takes them only while it is still empty (an order staff started and
	// have not filled): one they filled meanwhile is theirs, and the
	// message is left for them to read.
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM order_drafts WHERE tenant_id = $1 AND conversation_id = $2 AND status IN ('open', 'asked')`, tenant, chat).Scan(&id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		put, err := onto(tx, id, read.Said{Lines: said.Lines, Fulfilment: said.Fulfilment, Address: said.Address, When: said.When}, nil, true)
		if err != nil || !put {
			return err
		}
		return markActedTx(ctx, tx, tenant, &message)
	})
}

// insertDraftTx writes a new draft; a thread already working on one keeps
// that one (errDraftOpen).
func (s *Server) insertDraftTx(ctx context.Context, tx pgx.Tx, d *draftRow, by string) error {
	read.EnsureIDs(&d.body.Draft)
	raw, _ := json.Marshal(d.body)
	sealed, err := pii.SealText(ctx, s.Store.PII, tx, d.tenant, d.subject, "other", string(raw))
	if err != nil {
		return err
	}
	d.version, d.madeBy = 1, by
	tag, err := tx.Exec(ctx, `INSERT INTO order_drafts (id, tenant_id, conversation_id, message_id, status, body, total_kobo, made_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (conversation_id) WHERE status IN ('open', 'asked') DO NOTHING`,
		d.id, d.tenant, d.chat, d.message, d.status, sealed, d.body.total(), by)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errDraftOpen
	}
	return markActedTx(ctx, tx, d.tenant, d.message)
}

// markActedTx marks a customer's message Taskiem read an order from: its
// words are then kept as they were (an edit is refused, taskiem_acted).
func markActedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, message *uuid.UUID) error {
	if message == nil {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE customer_messages SET acted_at = COALESCE(acted_at, now()) WHERE tenant_id = $1 AND id = $2`, tenant, *message)
	return err
}

var errDraftOpen = customerSendErr{http.StatusConflict, "this customer already has an order being worked on; finish or drop it first"}

// catalogueFor is the business's catalogue, refreshed from its table first
// (the copy kept when the table cannot be read).
func (s *Server) catalogueFor(ctx context.Context, tenant uuid.UUID) ([]storefront.Item, error) {
	// From the table at most once a minute per business: a card refreshes
	// every few seconds while a thread is open, and a read per message.
	if catalogueSyncDue(tenant, time.Now()) {
		if err := s.SyncStorefront(ctx, tenant); err != nil {
			s.Logger.Warn("orders: refreshing the catalogue", "tenant", tenant, "err", err)
		}
	}
	var items []storefront.Item
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		items, err = storefront.Catalogue(ctx, tx, tenant)
		return err
	})
	return items, err
}

var (
	catalogueSyncMu sync.Mutex
	catalogueSynced = map[uuid.UUID]time.Time{}
)

// catalogueSyncDue reports whether a business's catalogue copy is due a
// refresh from its table (a minute since the last), and marks it done.
func catalogueSyncDue(tenant uuid.UUID, now time.Time) bool {
	catalogueSyncMu.Lock()
	defer catalogueSyncMu.Unlock()
	if last, ok := catalogueSynced[tenant]; ok && now.Sub(last) < time.Minute {
		return false
	}
	if len(catalogueSynced) > 10000 {
		clear(catalogueSynced)
	}
	catalogueSynced[tenant] = now
	return true
}

// --- the API ---

func (s *Server) orderDraftRoutes(r chi.Router) {
	r.With(s.need(PermOrders)).Get("/customer-chats/{id}/orders", s.listOrderDrafts)
	r.With(s.need(PermOrders)).Get("/order-drafts", s.listAskedDrafts)
	r.With(s.need(PermOrders), s.tenantWide).Post("/customer-chats/{id}/orders", s.startOrderDraft)
	r.With(s.need(PermOrders), s.tenantWide).Put("/order-drafts/{id}", s.changeOrderDraft)
	r.With(s.need(PermOrders), s.tenantWide).Post("/order-drafts/{id}/ask", s.askOrderDraft)
	r.With(s.need(PermOrders), s.tenantWide).Post("/order-drafts/{id}/confirm", s.confirmOrderDraft)
	r.With(s.need(PermOrders), s.tenantWide).Post("/order-drafts/{id}/tell", s.tellOrderDraft)
	r.With(s.need(PermOrders), s.tenantWide).Post("/order-drafts/{id}/drop", s.dropOrderDraft)
	r.With(s.need(PermOrders), s.tenantWide).Post("/order-drafts/{id}/cash/undo", s.undoDraftCash)
}

func (s *Server) orderDraftFail(w http.ResponseWriter, r *http.Request, err error) {
	var se customerSendErr
	switch {
	case errors.Is(err, errDraftNone):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.As(err, &se):
		writeErr(w, se.code, se.msg)
	case errors.Is(err, storefront.ErrNoPage):
		writeErr(w, http.StatusConflict, "paying by transfer needs your shop's page; choose pay when it arrives, or arrange payment yourself")
	case errors.Is(err, storefront.ErrInvalid):
		writeErr(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), storefront.ErrInvalid.Error()+": "))
	default:
		s.customerChatFail(w, r, err)
	}
}

// draftOptions are what a card offers beside its lines: the business's
// delivery areas and fees, and whether it can send a page to pay on.
type draftOptions struct {
	Zones   []storefront.Zone `json:"zones"`
	PayPage bool              `json:"pay_page"`
	// PickupPlaces are the shops a pickup is collected from, to choose
	// from: listed when there are two or more (with one, it goes there).
	PickupPlaces []draftPlace `json:"pickup_places"`
	allPickup    []draftPlace
}

func (s *Server) draftOptionsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (draftOptions, error) {
	o := draftOptions{Zones: []storefront.Zone{}, PickupPlaces: []draftPlace{}}
	zones, err := storefront.Zones(ctx, tx, tenant)
	if err != nil {
		return o, err
	}
	if zones != nil {
		o.Zones = zones
	}
	if o.allPickup, err = pickupPlacesOfTx(ctx, tx, tenant); err != nil {
		return o, err
	}
	if len(o.allPickup) > 1 {
		o.PickupPlaces = o.allPickup
	}
	var connection *string
	err = tx.QueryRow(ctx, `SELECT a.options->>'connection' FROM storefronts s LEFT JOIN storefront_actions a ON a.storefront_id = s.id AND a.kind = 'order' AND a.builtin
		WHERE s.tenant_id = $1`, tenant).Scan(&connection)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, nil
	}
	if err != nil {
		return o, err
	}
	o.PayPage = s.orderTransfers(ctx, tenant, deref(connection))
	return o, nil
}

// orderTransfers reports whether the business's payment rail can give a
// customer an account number for an order (its page then takes the
// payment); OrderTransfers says it instead when set (tests).
func (s *Server) orderTransfers(ctx context.Context, tenant uuid.UUID, connection string) bool {
	if s.OrderTransfers != nil {
		return s.OrderTransfers(ctx, tenant)
	}
	if s.Orders == nil || s.Orders.IssueTransfer == nil || s.Invoices == nil || s.Invoices.Rails == nil {
		return false
	}
	if i := strings.Index(connection, "/"); i >= 0 {
		connection = connection[i+1:]
	}
	rail, err := invoicing.PayRail(ctx, s.Invoices.Rails, tenant, connection, "transfer")
	return err == nil && rail.Transfer != nil
}

// listOrderDrafts answers GET /v1/customer-chats/{id}/orders: the thread's
// orders read or started, the latest 20, oldest first.
func (s *Server) listOrderDrafts(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var out []orderDraftView
	var opts draftOptions
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		// Both lines' orders, for a customer with both (§11).
		t, err := s.customerThreadIn(ctx, tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT * FROM (SELECT `+draftCols+draftFrom+` WHERE d.tenant_id = $1 AND d.conversation_id = ANY ($2)
			ORDER BY d.created_at DESC LIMIT 20) x ORDER BY created_at`, p.TenantID, t.ids())

		if err != nil {
			return err
		}
		list, err := s.scanDrafts(ctx, tx, p.TenantID, rows)
		if err != nil {
			return err
		}
		out = make([]orderDraftView, len(list))
		for i, d := range list {
			out[i] = d.view()
		}
		opts, err = s.draftOptionsTx(ctx, tx, p.TenantID)
		return err
	})
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	items, err := s.catalogueFor(ctx, p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": out, "zones": opts.Zones, "pay_page": opts.PayPage, "items": pickable(items),
		"pickup_places": opts.PickupPlaces})
}

// listAskedDrafts answers GET /v1/order-drafts?status=asked: the
// business's orders sent to customers to confirm (or asked about) and not
// yet answered, the latest sent first, each with who it is for. The app's
// Orders tab shows them under Waiting for the customer.
func (s *Server) listAskedDrafts(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	if st := r.URL.Query().Get("status"); st != "asked" {
		writeErr(w, http.StatusBadRequest, "status is asked: the orders sent to customers")
		return
	}
	out := []orderDraftView{}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+draftCols+draftFrom+` WHERE d.tenant_id = $1 AND d.status = 'asked'
			ORDER BY d.asked_at DESC NULLS LAST, d.created_at DESC LIMIT 50`, p.TenantID)
		if err != nil {
			return err
		}
		list, err := s.scanDrafts(ctx, tx, p.TenantID, rows)
		if err != nil || len(list) == 0 {
			return err
		}
		// Who each is for: their threads read in one query (a WhatsApp
		// line joined with an app one by the pair's), not one per order.
		ids := make([]uuid.UUID, len(list))
		for i, d := range list {
			ids[i] = d.chat
		}
		threads, threadOf, err := s.customerThreadsTx(ctx, tx, p.TenantID,
			`AND (c.id = ANY ($2) OR c.id IN (SELECT x.linked_to FROM customer_conversations x WHERE x.tenant_id = $1 AND x.id = ANY ($2)))`, []any{ids}, len(ids))
		if err != nil {
			return err
		}
		names := map[uuid.UUID]string{}
		for _, t := range threads {
			names[t.ID] = t.Name
		}
		for _, d := range list {
			v := d.view()
			v.CustomerName = names[threadOf[d.chat]]
			out = append(out, v)
		}
		return nil
	})
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": out})
}

// pickItem is an item staff may put on an order: each product on sale, and
// each size of one sold in sizes (a line names the size).
type pickItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PriceKobo *int64 `json:"price_kobo,omitempty"`
	Left      *int64 `json:"left,omitempty"`
	// Product and ProductName are a size's product (its row id) and its
	// name, so a list shows the product once and opens its sizes.
	Product     string `json:"product,omitempty"`
	ProductName string `json:"product_name,omitempty"`
	// Options are its groups of choices (a dish's size, extras), each
	// choice's price in kobo: a line takes picks of them (op options).
	Options []storefront.ItemOption `json:"options,omitempty"`
}

func pickable(items []storefront.Item) []pickItem {
	out := []pickItem{}
	for _, it := range items {
		if !it.Available {
			continue
		}
		if len(it.Sizes) == 0 {
			out = append(out, pickItem{ID: it.ID, Name: it.Name, PriceKobo: it.PriceKobo, Left: it.Stock, Options: it.Options})
			continue
		}
		for _, z := range storefront.SizeItems(it) {
			out = append(out, pickItem{ID: z.ID, Name: z.Name, PriceKobo: z.PriceKobo, Left: z.Stock, Product: it.ID, ProductName: it.Name, Options: it.Options})
		}
	}
	return out
}

// startOrderDraft answers POST /v1/customer-chats/{id}/orders: an order
// staff start by hand in a customer's thread, with nothing in it yet; an
// empty one staff started and left is taken up again, never a refusal.
func (s *Server) startOrderDraft(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var d draftRow
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		chat, subject, err := s.customerChatIn(ctx, tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if chat.Phone == "" {
			return customerSendErr{http.StatusConflict, "this customer's details were erased"}
		}
		d = draftRow{id: uuid.Must(uuid.NewV7()), chat: chat.ID, tenant: p.TenantID, status: "open", subject: subject}
		err = s.insertDraftTx(ctx, tx, &d, p.Actor())
		if errors.Is(err, errDraftOpen) {
			// The thread's order is an empty one staff started (a New order
			// left before it was dropped): it is this one, started afresh.
			// Anything on it, or the reader's, is being worked on.
			var id uuid.UUID
			if err := tx.QueryRow(ctx, `SELECT id FROM order_drafts WHERE tenant_id = $1 AND conversation_id = $2 AND status = 'open' AND made_by <> 'reader'`,
				p.TenantID, chat.ID).Scan(&id); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return errDraftOpen
				}
				return err
			}
			if d, err = s.draftTx(ctx, tx, p.TenantID, id.String(), true); err != nil {
				return err
			}
			if len(d.body.Lines) > 0 || d.body.ToConfirm {
				return errDraftOpen
			}
			return nil
		}
		if err != nil {
			return err
		}
		d, err = s.draftTx(ctx, tx, p.TenantID, d.id.String(), false)
		return err
	})
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, d.view())
}

// maxPriceKobo is the most a line's price is on an order: ₦10,000,000
// (the web's and the app's price boxes refuse more, with priceRange).
const maxPriceKobo = 1_000_000_000

// priceRange says what a price may be.
const priceRange = "a price is more than ₦0 and at most ₦10,000,000"

// draftChange is one change to a draft, on the version it was made on.
type draftChange struct {
	Version int    `json:"version"`
	Op      string `json:"op"` // choose, quantity, price, remove, add, own, details, not_sold, new_product, options
	Line    int    `json:"line"`
	ItemID  string `json:"item_id"`
	// Answer is the customer's or staff's answer to the line's question
	// (choose): a choice's number or words.
	Quantity     int64   `json:"quantity"`
	PriceKobo    int64   `json:"price_kobo"`
	Fulfilment   *string `json:"fulfilment"`
	Address      *string `json:"address"`
	When         *string `json:"when"`
	Note         *string `json:"note"`
	Zone         *string `json:"zone"`
	DeliveryKobo *int64  `json:"delivery_kobo"`
	Pay          *string `json:"pay"`
	// Name is a new product's name (new_product), or a one-off line's
	// (own), with PriceKobo its price.
	Name string `json:"name"`
	// PickupPlaceID (details) is the shop a pickup is collected from, one
	// of the business's pickup places; "" takes it off.
	PickupPlaceID *string `json:"pickup_place_id"`
	// Options (add, options) are a line's choices picked, by group then by
	// number, as its item lists them (pickItem.Options).
	Options [][]int `json:"options"`
}

// changeOrderDraft answers PUT /v1/order-drafts/{id}: one change, made on
// the version the card shows (409 when it moved since).
func (s *Server) changeOrderDraft(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var c draftChange
	if err := decodeBody(r, &c); err != nil {
		s.fail(w, r, err)
		return
	}
	newLine := "" // the line a new product is made for, by its id
	if c.Op == "new_product" {
		// A thing not in the catalogue, added as a product and put on the
		// line: made first, then chosen as any item is.
		id, lineID, err := s.draftNewProduct(ctx, p, chi.URLParam(r, "id"), c)
		if err != nil {
			s.orderDraftFail(w, r, err)
			return
		}
		c.Op, c.ItemID, newLine = "choose", id, lineID
	}
	items, err := s.catalogueFor(ctx, p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var d draftRow
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if d, err = s.draftTx(ctx, tx, p.TenantID, chi.URLParam(r, "id"), true); err != nil {
			return err
		}
		if d.status != "open" && d.status != "asked" {
			return customerSendErr{http.StatusConflict, "this order is " + d.status + "; it cannot be changed"}
		}
		if newLine != "" {
			// The product is made: it goes on its line, found by its id,
			// though the order moved on since the version was read (another
			// line changed), unless that line was filled or taken off.
			at := slices.IndexFunc(d.body.Lines, func(l read.Line) bool { return l.ID == newLine })
			if at < 0 || d.body.Lines[at].ItemID != "" {
				return errDraftChanged
			}
			c.Line, c.Version = at, d.version
		}
		if c.Version != d.version {
			return errDraftChanged
		}
		// A line that matched nothing, its item picked: its words are kept
		// for the next order that says them.
		var learn string
		if c.Op == "choose" && c.Line >= 0 && c.Line < len(d.body.Lines) && d.body.Lines[c.Line].ItemID == "" && d.body.Lines[c.Line].Ask == nil {
			// Never words that are only a unit or everyday words.
			if w := lineThingWords(d.body.Lines[c.Line].Said); learnable(w) {
				learn = w
			}
		}
		before := d.body
		// How many, for a line said in another unit than its item is sold
		// by: how big that unit is, learnt from the answer.
		if c.Op == "quantity" && c.Line >= 0 && c.Line < len(d.body.Lines) {
			if err := learnDraftUnit(ctx, tx, p.TenantID, d.body.Lines[c.Line], c.Quantity, p.Actor()); err != nil {
				return err
			}
		}
		if err := applyDraftChange(&d.body, c, items); err != nil {
			return err
		}
		if err := draftPlaceChange(ctx, tx, p.TenantID, &d.body, c); err != nil {
			return err
		}
		// A delivery area picked for the address (as it is now): kept for
		// its place; an address changed under the area the reader picked:
		// its own area and fee (order_zones.go).
		if err := draftZoneChange(ctx, tx, p.TenantID, &d.body, before, c, p.Actor()); err != nil {
			return err
		}
		if learn != "" {
			if err := keepOrderWords(ctx, tx, p.TenantID, learn, c.ItemID, p.Actor()); err != nil {
				return err
			}
		}
		// An item just put on a line the customer said in another unit
		// ("2 cartons" of a thing sold by the piece): converted, or asked.
		if err := convertDraftUnits(ctx, tx, p.TenantID, &d.body.Draft, items); err != nil {
			return err
		}
		d.body.keepNotSold(items)
		read.Refresh(&d.body.Draft, items, d.body.priced)
		if d.status == "asked" && len(d.body.Open()) == 0 && !d.body.ToConfirm {
			// Staff settled what the customer was asked: back with staff.
			// An order sent whole to confirm stays asked, changed since it
			// was sent (Waiting: "Changed since you sent it", Send again).
			d.status = "open"
		}
		return s.saveDraftTx(ctx, tx, &d, p.Actor())
	})
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d.view())
}

func badDraft(msg string) error { return customerSendErr{http.StatusBadRequest, msg} }

// choicesWrong refuses picks an item has not.
const choicesWrong = "choose from the item's choices: one in each group of one, extras up to their most"

// maxOwnName is the longest a one-off line's name is.
const maxOwnName = 120

// applyDraftChange makes one change on a draft's body.
func applyDraftChange(b *draftBody, c draftChange, items []storefront.Item) error {
	line := func() error {
		if c.Line < 0 || c.Line >= len(b.Lines) {
			return badDraft("no such line")
		}
		return nil
	}
	switch c.Op {
	case "choose":
		if err := line(); err != nil {
			return err
		}
		if b.Lines[c.Line].Own {
			return badDraft("a line of your own is not from your catalogue; remove it to pick an item instead")
		}
		if !read.Choose(&b.Draft, c.Line, c.ItemID, items) {
			return badDraft("that item is not in your catalogue, or not on sale")
		}
		b.unprice(c.Line)
	case "quantity":
		if err := line(); err != nil {
			return err
		}
		if c.Quantity < 1 || c.Quantity > read.MaxQuantity {
			return badDraft(fmt.Sprintf("how many is 1 to %d", read.MaxQuantity))
		}
		l := &b.Lines[c.Line]
		if l.ItemID == "" && !l.Own {
			return badDraft("pick the item first")
		}
		l.Quantity = c.Quantity
		if l.Ask != nil && l.Ask.Kind == read.AskHowMany {
			l.Ask = nil
		}
		// How many is staff's now: a unit the customer said is settled
		// (learnt first, when this answered how big it is).
		l.SaidUnit, l.SaidQuantity = "", 0
	case "price":
		if err := line(); err != nil {
			return err
		}
		if c.PriceKobo < 1 || c.PriceKobo > maxPriceKobo {
			return badDraft(priceRange)
		}
		l := &b.Lines[c.Line]
		if l.ItemID == "" && !l.Own {
			return badDraft("pick the item first")
		}
		l.PriceKobo, l.NoPrice = c.PriceKobo, false
		if !b.priced(c.Line) {
			b.Priced = append(b.Priced, c.Line)
		}
	case "remove":
		if err := line(); err != nil {
			return err
		}
		b.Lines = append(b.Lines[:c.Line], b.Lines[c.Line+1:]...)
		var kept []int
		for _, i := range b.Priced {
			switch {
			case i < c.Line:
				kept = append(kept, i)
			case i > c.Line:
				kept = append(kept, i-1)
			}
		}
		b.Priced = kept
	case "add":
		if len(b.Lines) >= read.MaxLines {
			return badDraft(fmt.Sprintf("an order has up to %d lines", read.MaxLines))
		}
		if c.Quantity < 1 || c.Quantity > read.MaxQuantity {
			return badDraft(fmt.Sprintf("how many is 1 to %d", read.MaxQuantity))
		}
		b.Lines = append(b.Lines, read.Line{Quantity: c.Quantity})
		if !read.Choose(&b.Draft, len(b.Lines)-1, c.ItemID, items) {
			b.Lines = b.Lines[:len(b.Lines)-1]
			return badDraft("that item is not in your catalogue, or not on sale")
		}
		if c.Options != nil && !read.Pick(&b.Draft, len(b.Lines)-1, c.Options, items) {
			b.Lines = b.Lines[:len(b.Lines)-1]
			return badDraft(choicesWrong)
		}
	case "options":
		// The choices of a line's item (a dish's size, extras), priced in.
		if err := line(); err != nil {
			return err
		}
		if !read.Pick(&b.Draft, c.Line, c.Options, items) {
			return badDraft(choicesWrong)
		}
		b.unprice(c.Line)
	case "details":
		if c.Fulfilment != nil {
			switch *c.Fulfilment {
			case "delivery", "pickup", "":
				b.Fulfilment = *c.Fulfilment
			default:
				return badDraft("delivery or pickup")
			}
			if b.Fulfilment != "pickup" {
				// No shop to collect from: a delivery goes by its area.
				b.setPlace(nil)
			}
		}
		for _, f := range []struct {
			to  *string
			in  *string
			max int
		}{{&b.Address, c.Address, 300}, {&b.When, c.When, 120}, {&b.Note, c.Note, 500}} {
			if f.in == nil {
				continue
			}
			v := strings.Join(strings.Fields(*f.in), " ")
			if len([]rune(v)) > f.max {
				return badDraft(fmt.Sprintf("up to %d characters", f.max))
			}
			*f.to = v
		}
		if c.Zone != nil {
			z := strings.TrimSpace(*c.Zone)
			if len([]rune(z)) > storefront.MaxZoneName {
				return badDraft(fmt.Sprintf("an area is up to %d characters", storefront.MaxZoneName))
			}
			b.Zone = z
		}
		if c.DeliveryKobo != nil {
			if *c.DeliveryKobo < 0 || *c.DeliveryKobo > storefront.MaxZoneFeeKobo {
				return badDraft("a delivery fee up to " + storefront.FormatNaira(storefront.MaxZoneFeeKobo))
			}
			b.DeliveryKobo = *c.DeliveryKobo
		}
		if c.Pay != nil {
			switch *c.Pay {
			case storefront.ChatPayTransfer, storefront.ChatPayOnDelivery, storefront.ChatPayLater, storefront.ChatPayCash, storefront.ChatPayBankTransfer, "":
				b.Pay = *c.Pay
			default:
				return badDraft("paid by transfer, when it arrives, in cash, by bank transfer, or later")
			}
		}
	case "own":
		// A one-off line on this order only (the app's "Add something not
		// in the list"): a name, a price and how many, with no item. It is
		// never added to the business's products.
		if len(b.Lines) >= read.MaxLines {
			return badDraft(fmt.Sprintf("an order has up to %d lines", read.MaxLines))
		}
		name := strings.Join(strings.Fields(c.Name), " ")
		switch {
		case name == "":
			return badDraft("say what it is")
		case len([]rune(name)) > maxOwnName:
			return badDraft(fmt.Sprintf("a name is up to %d characters", maxOwnName))
		case c.PriceKobo < 1 || c.PriceKobo > maxPriceKobo:
			return badDraft(priceRange)
		}
		q := c.Quantity
		if q == 0 {
			q = 1
		}
		if q < 1 || q > read.MaxQuantity {
			return badDraft(fmt.Sprintf("how many is 1 to %d", read.MaxQuantity))
		}
		b.Lines = append(b.Lines, read.Line{Name: name, Quantity: q, PriceKobo: c.PriceKobo, Own: true})
	case "not_sold":
		// Not something the business sells: off the order, and the customer
		// told with it.
		if err := line(); err != nil {
			return err
		}
		said := strings.TrimSpace(b.Lines[c.Line].Said)
		if said == "" {
			said = b.Lines[c.Line].Name
		}
		if said != "" && len(b.NotSold) < read.MaxLines {
			b.NotSold = append(b.NotSold, said)
		}
		return applyDraftChange(b, draftChange{Op: "remove", Line: c.Line}, items)
	default:
		return badDraft("op is choose, quantity, price, remove, add, own, details, not_sold, new_product or options")
	}
	return nil
}

// keepNotSold keeps, of the things said not to be sold, those not on the
// order again (asked for once more, or put back by staff): the customer
// is never told the business does not sell what the order holds.
func (b *draftBody) keepNotSold(items []storefront.Item) {
	if len(b.NotSold) == 0 {
		return
	}
	on := map[string]bool{}
	for _, l := range b.Lines {
		for _, w := range []string{lineThingWords(l.Said), lineThingWords(l.Name)} {
			if w != "" {
				on[w] = true
			}
		}
		for _, it := range items {
			if it.ID == l.ItemID {
				on[lineThingWords(it.Name)] = true
			}
		}
	}
	kept := b.NotSold[:0]
	for _, n := range b.NotSold {
		if !on[lineThingWords(n)] {
			kept = append(kept, n)
		}
	}
	b.NotSold = kept
}

// unprice forgets a price staff set on a line whose item changed.
func (b *draftBody) unprice(line int) {
	var kept []int
	for _, i := range b.Priced {
		if i != line {
			kept = append(kept, i)
		}
	}
	b.Priced = kept
}

// versioned is a request that names the version it was made on.
type versioned struct {
	Version int `json:"version"`
}

// askOrderDraft answers POST /v1/order-drafts/{id}/ask: the draft's open
// questions go to the customer as one message, and their answer is read
// onto it; with none, the whole order goes to them to confirm, and their
// yes confirms it (confirmOnYes). It is marked asked only when it is still
// the version sent: an order changed while its message went answers 409,
// to be looked at and sent again.
func (s *Server) askOrderDraft(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var req versioned
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var d draftRow
	var chat customerChatView
	var opts draftOptions
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if d, err = s.draftTx(ctx, tx, p.TenantID, chi.URLParam(r, "id"), false); err != nil {
			return err
		}
		if chat, _, err = s.customerChatIn(ctx, tx, p.TenantID, d.chat.String()); err != nil {
			return err
		}
		opts, err = s.draftOptionsTx(ctx, tx, p.TenantID)
		return err
	})
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	switch {
	case d.status != "open" && d.status != "asked":
		s.orderDraftFail(w, r, customerSendErr{http.StatusConflict, "this order is " + d.status})
		return
	case req.Version != d.version:
		s.orderDraftFail(w, r, errDraftChanged)
		return
	case len(d.body.Open()) == 0 && d.ready() != "":
		s.orderDraftFail(w, r, badDraft("the order has no questions to ask, and cannot be sent to confirm yet: "+d.ready()))
		return
	}
	sent := d.version
	l := s.Orders.CustomerLanguage(ctx, p.TenantID)
	text := s.customerQuestions(l, d.body.Draft)
	toConfirm := len(d.body.Open()) == 0
	var buttons []whatsapp.Button
	if toConfirm {
		// Nothing to ask: the whole order, for them to confirm (the app's
		// New order, "Send to them to confirm"). Past WhatsApp's 24 hours
		// it goes as one line of the template: a long order then goes
		// short, its count and total. Inside them, with its Confirm (and
		// Confirm and pay) buttons for the version it is sent as
		// (order_buttons.go); in the app, the person's side shows them.
		// A pickup of a business with several pickup places asks which
		// shop: a button for each, their yes collected there
		// (order_drafts_places.go).
		ask := placeToAsk(d.body, opts.allPickup)
		text = s.customerToConfirmAt(l, d.body, chat.Line == lineWhatsApp && !chat.WindowOpen, ask)
		buttons = s.orderButtons(l, p.TenantID, d, d.version+1, opts.PayPage)
		if len(ask) > 0 {
			buttons = s.placeButtons(p.TenantID, d, d.version+1, ask)
		}
	}
	if _, _, err := s.sendCustomer(ctx, p.TenantID, d.chat.String(), customerSend{Text: text, ClientID: fmt.Sprintf("ask:%s:%d", d.id, d.version),
		SenderID: p.Actor(), SenderName: s.memberFirstName(ctx, p), Buttons: buttons}); err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	err = db.InTenantTx(context.WithoutCancel(ctx), s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if d, err = s.draftTx(ctx, tx, p.TenantID, d.id.String(), true); err != nil {
			return err
		}
		if d.status != "open" && d.status != "asked" {
			return customerSendErr{http.StatusConflict, "this order is " + d.status}
		}
		if d.version != sent {
			// Changed while it went: the customer has the earlier one.
			return errDraftSentChanged
		}
		now := time.Now()
		d.status, d.askedAt = "asked", &now
		d.body.ToConfirm, d.body.SentVersion = toConfirm, d.version+1
		return s.saveDraftTx(ctx, tx, &d, p.Actor())
	})
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d.view())
}

// errDraftSentChanged is an order changed while it was being sent: the
// customer has the version before the change.
var errDraftSentChanged = customerSendErr{http.StatusConflict, "someone changed this order while it was being sent; they have the order as it was: look at it and send it again"}

// customerQuestions are a draft's open questions as one message to the
// customer, in the business's language for customers, numbered when there
// are several (their answers are read by those numbers).
func (s *Server) customerQuestions(l lang.Tag, d read.Draft) string {
	t := func(id string, kv ...string) string { return lang.Default().Text(l, id, kv...) }
	open := d.Open()
	var b strings.Builder
	b.WriteString(t("customer.order_ask"))
	for n, i := range open {
		q := d.Lines[i].Ask
		parts := make([]string, len(q.Choices))
		for j, c := range q.Choices {
			parts[j] = c.Name
			if c.PriceKobo != nil {
				parts[j] += " (" + storefront.FormatNaira(*c.PriceKobo) + ")"
			}
		}
		choices := strings.Join(parts, ", ")
		if len(parts) > 1 {
			choices = strings.Join(parts[:len(parts)-1], ", ") + " " + t("customer.order_or") + " " + parts[len(parts)-1]
		}
		about := q.About
		if about == "" {
			about = d.Lines[i].Said
		}
		var line string
		switch q.Kind {
		case read.AskHowMany:
			line = t("customer.order_how_many", "item", about)
		case read.AskSize:
			line = t("customer.order_size", "product", about, "choices", choices)
		default:
			line = t("customer.order_which", "said", capitalFirst(about), "choices", choices)
		}
		b.WriteByte('\n')
		if len(open) > 1 {
			fmt.Fprintf(&b, "%d. ", n+1)
		}
		b.WriteString(strings.TrimSpace(line))
	}
	return b.String()
}

// customerToConfirm is a whole order sent to the customer to confirm: its
// lines, pickup (at the shop chosen) or delivery (where to, and its fee,
// "free" when none), the note, the total, and how to answer, in the
// business's language for customers; with places, "Which shop will you
// pick up from?" and the shops, answered by a shop's number. oneLine: it
// goes as WhatsApp's template (past the 24 hours), which carries one line
// of up to customerTemplateMax characters; an order too long for it goes
// short: how many items, and the total.
func (s *Server) customerToConfirm(l lang.Tag, b draftBody, oneLine bool) string {
	return s.customerToConfirmAt(l, b, oneLine, nil)
}

// customerToConfirmAt is customerToConfirm, asking which of places the
// customer picks up from when there are any.
func (s *Server) customerToConfirmAt(l lang.Tag, b draftBody, oneLine bool, places []draftPlace) string {
	t := func(id string, kv ...string) string { return lang.Default().Text(l, id, kv...) }
	var out strings.Builder
	out.WriteString(t("customer.order_confirm"))
	for _, x := range b.Lines {
		name := storefront.Line{Name: x.Name, Options: x.Options}.LineName()
		fmt.Fprintf(&out, "\n%d × %s  %s", x.Quantity, name, storefront.FormatNaira(x.PriceKobo*x.Quantity))
	}
	switch b.Fulfilment {
	case "delivery":
		where := t("customer.chat_delivery")
		if to := cmp.Or(b.Address, b.Zone); to != "" {
			where = t("customer.order_delivery_to", "place", to)
		}
		fee := t("customer.order_free")
		if b.DeliveryKobo > 0 {
			fee = storefront.FormatNaira(b.DeliveryKobo)
		}
		fmt.Fprintf(&out, "\n%s  %s", where, fee)
	case "pickup":
		if b.PickupPlaceName != "" && len(places) == 0 {
			out.WriteString("\n" + t("customer.order_pickup_at", "place", b.pickupLabel()))
		} else {
			out.WriteString("\n" + t("customer.order_pickup"))
		}
	}
	if b.Note != "" {
		out.WriteString("\n" + t("customer.order_note", "note", b.Note))
	}
	fmt.Fprintf(&out, "\n%s  %s", t("customer.chat_total"), storefront.FormatNaira(b.total()))
	reply := "\n\n" + t("customer.order_confirm_reply")
	if len(places) > 0 {
		reply = "\n\n" + placeQuestion(l, places) + "\n\n" + t("customer.order_pickup_reply")
	}
	out.WriteString(reply)
	whole := out.String()
	if !oneLine || utf8.RuneCountInString(templateLine(whole)) <= customerTemplateMax {
		return whole
	}
	n := 0
	for _, x := range b.Lines {
		n += int(x.Quantity)
	}
	short := t("customer.order_confirm_short", "count", fmt.Sprint(n), "total", storefront.FormatNaira(b.total()))
	if n == 1 {
		short = t("customer.order_confirm_short_one", "total", storefront.FormatNaira(b.total()))
	}
	return short + reply
}

func capitalFirst(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// memberFirstName is the person's first name, as their replies show it.
func (s *Server) memberFirstName(ctx context.Context, p *Principal) string {
	if p.UserID == uuid.Nil {
		return ""
	}
	var name string
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, p.UserID).Scan(&name)
	})
	return firstWord(name)
}

// confirmOrderDraft answers POST /v1/order-drafts/{id}/confirm: a person
// confirms the order. It becomes an order of the kind chat (decided), its
// stock goes (at payment when it is paid by transfer), and the customer is
// sent the order, its total and how to pay. A send that fails leaves the
// order confirmed; tell sends it again. pickup_place_id is the shop a
// pickup is collected from: needed (400 without) when the business has
// several pickup places and none is chosen on the order.
func (s *Server) confirmOrderDraft(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version       int     `json:"version"`
		PickupPlaceID *string `json:"pickup_place_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	s.confirmDraftAt(w, r, chi.URLParam(r, "id"), req.Version, false, req.PickupPlaceID)
}

// confirmDraftAt is confirmDraft, collected at place (a pickup place's id)
// when one is given.
func (s *Server) confirmDraftAt(w http.ResponseWriter, r *http.Request, id string, version int, fromWords bool, place *string) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	if s.Orders == nil {
		writeErr(w, http.StatusServiceUnavailable, "orders are not set up on this server")
		return
	}
	items, err := s.catalogueFor(ctx, p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var d draftRow
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if d, err = s.draftTx(ctx, tx, p.TenantID, id, true); err != nil {
			return err
		}
		if d.status == "confirmed" {
			return nil // confirmed already: told below as before
		}
		if version != d.version {
			return errDraftChanged
		}
		if place != nil && strings.TrimSpace(*place) != "" {
			at, err := pickupPlaceNamed(ctx, tx, p.TenantID, d.body, *place)
			if err != nil {
				return err
			}
			d.body.setPlace(&at)
		}
		return s.placeDraftTx(ctx, tx, &d, items, p.Actor(), staffPay)
	})
	if fromWords && errors.Is(err, errDraftChanged) {
		draftChanged(w)
		return
	}
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	s.lowerDraftStock(ctx, p.TenantID, d)
	out := map[string]any{"order": d.view(), "told": true}
	if err := s.tellChatOrder(ctx, p.TenantID, p.Actor(), s.memberFirstName(ctx, p), d); err != nil {
		out["told"] = false
		out["told_error"] = err.Error()
	}
	writeJSON(w, http.StatusOK, out)
}

// staffPay is how an order is paid when staff confirm it with no choice
// made: the first of the card's choices, the one it shows as chosen
// (web/src/lib/customerorders.ts payChoices): the page when the shop has
// one, else at the door for a delivery, else arranged.
func staffPay(payPage bool, fulfilment string) string {
	switch {
	case payPage:
		return storefront.ChatPayTransfer
	case fulfilment == "delivery":
		return storefront.ChatPayOnDelivery
	}
	return storefront.ChatPayLater
}

// yesPay is how an order the customer confirmed with their yes is paid
// when staff chose nothing (the founder, 9 and 10 December 2026): the pay
// link where the business takes payment on the order's page, else on
// delivery for a delivery, else (a pickup) as arranged.
func yesPay(payPage bool, fulfilment string) string {
	// As staff confirming with no choice made (staffPay).
	return staffPay(payPage, fulfilment)
}

// placeDraftTx makes a ready draft an order of the kind chat, confirmed by
// by: its prices and stock as the catalogue has them now, paid as staff
// chose on it, else as pay says for the shop. d is then confirmed.
func (s *Server) placeDraftTx(ctx context.Context, tx pgx.Tx, d *draftRow, items []storefront.Item, by string, pay func(payPage bool, fulfilment string) string) error {
	// The catalogue's prices and stock as they are now.
	read.Refresh(&d.body.Draft, items, d.body.priced)
	if why := d.ready(); why != "" {
		return badDraft(why)
	}
	chat, _, err := s.customerChatIn(ctx, tx, d.tenant, d.chat.String())
	if err != nil {
		return err
	}
	if chat.Phone == "" {
		return customerSendErr{http.StatusConflict, "this customer's details were erased"}
	}
	if chat.Stopped {
		return customerSendErr{http.StatusConflict, "this customer asked not to get messages (they sent STOP); the order cannot be sent to them"}
	}
	opts, err := s.draftOptionsTx(ctx, tx, d.tenant)
	if err != nil {
		return err
	}
	// Where a pickup is collected: the shop chosen, or the only one;
	// refused with several and none chosen.
	at, err := pickupPlaceFor(d.body, opts.allPickup)
	if err != nil {
		return err
	}
	var pickup *uuid.UUID
	if at != nil {
		d.body.setPlace(at)
		pickup = d.body.PickupPlace
	} else if d.body.Fulfilment == "pickup" {
		d.body.setPlace(nil)
	}
	how := d.body.Pay
	switch {
	case how == storefront.ChatPayTransfer && !opts.PayPage:
		return customerSendErr{http.StatusConflict, "your shop cannot take this payment by transfer now; choose pay when it arrives, or arrange payment yourself"}
	case how == storefront.ChatPayOnDelivery && d.body.Fulfilment != "delivery":
		how = ""
	}
	if how == "" {
		how = pay(opts.PayPage, d.body.Fulfilment)
	}
	// A one-off line (own) has no item: kept on the order by its name.
	lines := make([]storefront.Line, len(d.body.Lines))
	for i, l := range d.body.Lines {
		lines[i] = storefront.Line{ID: l.ItemID, Name: l.Name, Quantity: int(l.Quantity), PriceKobo: l.PriceKobo, Options: l.Options}
	}
	name := chat.Name
	if name == chat.Phone {
		name = ""
	}
	// The customer's words (where, when, what else) are theirs: sealed
	// with their details, never in the order's plain columns. The zone
	// is only a delivery area of the business's.
	ord, err := s.Orders.PlaceChatTx(ctx, tx, d.tenant, storefront.ChatOrder{
		Customer: storefront.Customer{Name: name, Phone: chat.Phone, Address: d.body.Address,
			BestTime: d.body.When, Message: d.body.Note},
		Lines:      lines,
		Fulfilment: d.body.Fulfilment, Zone: zoneOf(d.body.Zone, opts.Zones), DeliveryKobo: d.body.DeliveryKobo,
		Pay: how, By: by, PersonID: appPersonOf(chat), PickupPlace: pickup,
	})
	if err != nil {
		return err
	}
	d.body.Pay = how
	d.status = "confirmed"
	d.order, d.reference, d.orderStatus = &ord.ID, ord.Reference, ord.Status
	if how == storefront.ChatPayCash {
		if err := s.paidInCashTx(ctx, tx, d, ord, by); err != nil {
			return err
		}
	}
	return s.saveDraftTx(ctx, tx, d, by)
}

// paidInCashTx records an order confirmed paid in cash (They've already
// agreed, Paid in cash) as any cash taken is: cash in, settled, in the
// money log (Money's takings), counted towards the order (paid) by the
// same path matching counts money by (storefront.CountPayment). Both are
// kept on the draft for Undo. The order's paid flow is not run: its stock
// goes as a confirmed order's does (lowerDraftStock), and the customer's
// confirmation says it was paid in cash (tellChatOrder).
func (s *Server) paidInCashTx(ctx context.Context, tx pgx.Tx, d *draftRow, ord storefront.Order, by string) error {
	amount := ord.Payable()
	entry, _, err := s.moneyLog().RecordTx(ctx, tx, d.tenant, moneylog.Entry{Direction: "in", Kind: "cash", Status: "settled", Channel: "cash",
		Reference: "order-cash:" + ord.Reference, AmountKobo: &amount, Source: "entered", Description: "Cash for order " + ord.Reference, EnteredBy: by})
	if err != nil {
		return err
	}
	// The cash is the order's: the matcher never offers it elsewhere.
	if _, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state) VALUES ($1, $2, 'matched')
		ON CONFLICT (entry_id) DO UPDATE SET state = 'matched', considered_at = now()`, entry, d.tenant); err != nil {
		return err
	}
	c, err := s.Orders.CountPayment(ctx, tx, d.tenant, ord.Reference, storefront.PaymentIn{EntryID: &entry, AmountKobo: amount, How: "manual", By: by,
		Reasons: []string{"paid in cash when the order was confirmed"}})
	if err != nil {
		return err
	}
	d.body.CashEntry, d.body.CashPayment = &entry, &c.PaymentID
	d.orderStatus = c.Order.Status
	return nil
}

// lowerDraftStock lowers a confirmed order's stock now when it is paid
// later or at the door (by transfer, at payment).
func (s *Server) lowerDraftStock(ctx context.Context, tenant uuid.UUID, d draftRow) {
	if d.body.Pay == storefront.ChatPayTransfer {
		return
	}
	if _, err := s.Orders.LowerStock(context.WithoutCancel(ctx), tenant, d.reference); err != nil {
		s.Logger.Warn("orders: lowering a chat order's stock", "reference", d.reference, "err", err)
	}
}

// zoneOf is a delivery area of the business's, or "".
func zoneOf(z string, zones []storefront.Zone) string {
	for _, x := range zones {
		if x.Name == z {
			return z
		}
	}
	return ""
}

// tellOrderDraft answers POST /v1/order-drafts/{id}/tell: the confirmed
// order is sent to the customer again (once: the same send is not repeated).
func (s *Server) tellOrderDraft(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var d draftRow
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		d, err = s.draftTx(ctx, tx, p.TenantID, chi.URLParam(r, "id"), false)
		return err
	})
	if err == nil && d.status != "confirmed" {
		err = customerSendErr{http.StatusConflict, "only a confirmed order is sent"}
	}
	if err == nil {
		err = s.tellChatOrder(ctx, p.TenantID, p.Actor(), s.memberFirstName(ctx, p), d)
	}
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d.view())
}

// tellChatOrder sends the customer their confirmed order: its lines, the
// delivery fee, the total, and how to pay, in the business's language for
// customers.
func (s *Server) tellChatOrder(ctx context.Context, tenant uuid.UUID, senderID, senderName string, d draftRow) error {
	l := s.Orders.CustomerLanguage(ctx, tenant)
	t := func(id string, kv ...string) string { return lang.Default().Text(l, id, kv...) }
	var b strings.Builder
	b.WriteString(t("customer.chat_order", "reference", d.reference))
	for _, x := range d.body.Lines {
		fmt.Fprintf(&b, "\n%d × %s  %s", x.Quantity, storefront.Line{Name: x.Name, Options: x.Options}.LineName(), storefront.FormatNaira(x.PriceKobo*x.Quantity))
	}
	if d.body.Fulfilment == "delivery" && d.body.DeliveryKobo > 0 {
		fmt.Fprintf(&b, "\n%s  %s", t("customer.chat_delivery"), storefront.FormatNaira(d.body.DeliveryKobo))
	}
	if d.body.Fulfilment == "pickup" && d.body.PickupPlaceName != "" {
		// Where they collect it (order_drafts_places.go).
		b.WriteString("\n" + t("customer.order_pickup_at", "place", d.body.pickupLabel()))
	}
	fmt.Fprintf(&b, "\n%s  %s", t("customer.chat_total"), storefront.FormatNaira(d.body.total()))
	if len(d.body.NotSold) > 0 {
		b.WriteString("\n\n" + t("customer.chat_not_sold", "items", strings.Join(d.body.NotSold, ", ")))
	}
	switch d.body.Pay {
	case storefront.ChatPayTransfer:
		var link string
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			ord, err := s.Orders.GetOrder(ctx, tx, tenant, d.reference)
			if err != nil {
				return err
			}
			link, err = s.Orders.ChatStatusLink(ctx, tx, tenant, ord)
			return err
		})
		if err != nil {
			return err
		}
		if link != "" {
			b.WriteString("\n\n" + t("customer.chat_pay_link", "link", link))
		}
	case storefront.ChatPayOnDelivery:
		b.WriteString("\n\n" + t("customer.chat_pay_door"))
	case storefront.ChatPayCash:
		b.WriteString("\n\n" + t("customer.chat_paid_cash"))
	case storefront.ChatPayBankTransfer:
		b.WriteString("\n\n" + t("customer.chat_pay_bank"))
	}
	_, _, err := s.sendCustomer(ctx, tenant, d.chat.String(), customerSend{Text: b.String(), ClientID: "order:" + d.reference,
		SenderID: senderID, SenderName: senderName})
	return err
}

// draftCashUndoneTx takes the cash off the chat's order that reference was
// confirmed from, once it was undone by another road (the chat's "undo
// cash", the order's Undo the match): no longer said as paid in cash.
func (s *Server) draftCashUndoneTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference, by string) error {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM order_drafts WHERE tenant_id = $1 AND reference = $2 AND status = 'confirmed'`, tenant, reference).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	d, err := s.draftTx(ctx, tx, tenant, id.String(), true)
	if err != nil || d.body.CashPayment == nil {
		return err
	}
	d.body.Pay, d.body.CashPayment, d.body.CashEntry = storefront.ChatPayLater, nil, nil
	return s.saveDraftTx(ctx, tx, &d, by)
}

// undoDraftCash answers POST /v1/order-drafts/{id}/cash/undo: an order
// confirmed paid in cash by mistake (the toast's Undo). The payment is
// taken off the order (back to confirmed, not paid: storefront's
// UndoPayment, refused once the order went on) and the cash in the money
// log is reversed (moneylog.UndoEnteredTx), as undoing a cash sale does;
// the order stays, paid as arranged (later), so money that comes in for
// it is still matched. 409 when it was not paid in cash, or was undone.
func (s *Server) undoDraftCash(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var d draftRow
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if d, err = s.draftTx(ctx, tx, p.TenantID, chi.URLParam(r, "id"), true); err != nil {
			return err
		}
		if d.status != "confirmed" || d.body.Pay != storefront.ChatPayCash || d.body.CashPayment == nil || d.body.CashEntry == nil {
			return customerSendErr{http.StatusConflict, "this order is not recorded as paid in cash"}
		}
		ord, _, err := s.Orders.UndoPayment(ctx, tx, p.TenantID, *d.body.CashPayment, p.Actor())
		if err != nil {
			return err
		}
		if _, err := s.moneyLog().UndoEnteredTx(ctx, tx, p.TenantID, *d.body.CashEntry, p.Actor(), false); err != nil {
			return err
		}
		d.body.Pay, d.body.CashPayment, d.body.CashEntry = storefront.ChatPayLater, nil, nil
		d.orderStatus = ord.Status
		return s.saveDraftTx(ctx, tx, &d, p.Actor())
	})
	switch {
	case errors.Is(err, storefront.ErrDecision), errors.Is(err, moneylog.ErrNotUndoable):
		msg := strings.TrimPrefix(err.Error(), storefront.ErrDecision.Error()+": ")
		writeErr(w, http.StatusConflict, strings.TrimPrefix(msg, moneylog.ErrNotUndoable.Error()+": "))
		return
	case err != nil:
		s.orderDraftFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d.view())
}

// dropOrderDraft answers POST /v1/order-drafts/{id}/drop: staff drop a
// draft (nothing is sent).
func (s *Server) dropOrderDraft(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var req versioned
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var d draftRow
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if d, err = s.draftTx(ctx, tx, p.TenantID, chi.URLParam(r, "id"), true); err != nil {
			return err
		}
		if d.status != "open" && d.status != "asked" {
			return customerSendErr{http.StatusConflict, "this order is " + d.status}
		}
		if req.Version != d.version {
			return errDraftChanged
		}
		d.status = "dropped"
		return s.saveDraftTx(ctx, tx, &d, p.Actor())
	})
	if err != nil {
		s.orderDraftFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d.view())
}

// orderDraftAlerts are the orders read from customers' messages that wait
// for staff (Needs you): the newest first, at most perKind; the card opens
// the customer's thread (ID). Asked ones wait for the customer, not here.
func (s *Server) orderDraftAlerts(ctx context.Context, p *Principal) ([]chatAlert, error) {
	if !p.Can(PermOrders) {
		return nil, nil
	}
	var out []chatAlert
	err := db0(ctx, s, p.TenantID, func(tx pgx.Tx) error {
		on, err := areas.Load(ctx, tx, p.TenantID)
		if err != nil || !on.On(areas.Orders) {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+draftCols+draftFrom+` WHERE d.tenant_id = $1 AND d.status = 'open' ORDER BY d.updated_at DESC LIMIT $2`, p.TenantID, perKind)
		if err != nil {
			return err
		}
		list, err := s.scanDrafts(ctx, tx, p.TenantID, rows)
		if err != nil {
			return err
		}
		for _, d := range list {
			chat, _, err := s.customerChatIn(ctx, tx, p.TenantID, d.chat.String())
			if err != nil {
				return err
			}
			if len(d.body.Lines) == 0 {
				continue
			}
			v := d.view()
			title := "Order from " + chat.Name
			if chat.Name == chat.Phone {
				title = "Order from a customer"
			}
			var parts []string
			n := len(d.body.Lines)
			parts = append(parts, fmt.Sprintf("%d item%s", n, map[bool]string{true: "", false: "s"}[n == 1]))
			if v.TotalKobo > 0 {
				parts = append(parts, storefront.FormatNaira(v.TotalKobo))
			}
			switch {
			case v.Questions == 1:
				parts = append(parts, "1 question")
			case v.Questions > 1:
				parts = append(parts, fmt.Sprintf("%d questions", v.Questions))
			case v.Ready:
				parts = append(parts, "ready to confirm")
			}
			total := v.TotalKobo
			out = append(out, chatAlert{Key: "order_draft:" + d.id.String(), Kind: "order_draft", At: d.updatedAt, ID: d.chat.String(), Reference: d.id.String(),
				Title: title, Line: strings.Join(parts, " · "), AmountKobo: &total})
		}
		// Confirmed orders that lapsed unpaid in the last two days: staff
		// may ask again, or let it go.
		lapsed, err := tx.Query(ctx, `SELECT d.conversation_id, d.reference, o.total_kobo, o.updated_at FROM order_drafts d JOIN storefront_orders o ON o.id = d.order_id
			WHERE d.tenant_id = $1 AND d.status = 'confirmed' AND o.status = 'expired' AND o.updated_at > now() - interval '2 days'
			ORDER BY o.updated_at DESC LIMIT $2`, p.TenantID, perKind)
		if err != nil {
			return err
		}
		type gone struct {
			chat  uuid.UUID
			ref   string
			total int64
			at    time.Time
		}
		list2, err := pgx.CollectRows(lapsed, func(r pgx.CollectableRow) (gone, error) {
			var g gone
			return g, r.Scan(&g.chat, &g.ref, &g.total, &g.at)
		})
		if err != nil {
			return err
		}
		for _, g := range list2 {
			total := g.total
			out = append(out, chatAlert{Key: "order_lapsed:" + g.ref, Kind: "order_draft", At: g.at, ID: g.chat.String(), Reference: g.ref,
				Title: "Order " + g.ref + " was not paid in time", Line: "It is cancelled, and the customer was told", AmountKobo: &total})
		}
		return nil
	})
	return out, err
}

// --- the customer told how their order is going ---

// ChatNotify is storefront's ChatNotify: a message about an order of the
// kind chat (paid, on its way, arrived, delivered), sent in the customer's
// thread with the business. The same words about one order go once.
func (s *Server) ChatNotify(ctx context.Context, tenant uuid.UUID, ord storefront.Order, text string) error {
	var thread uuid.UUID
	// Anything made in the app (an app order, a booking, an order confirmed
	// in an app conversation) is told in that person's own app
	// conversation, found by the person, never by the phone's subject,
	// which a phone that changed hands shares with another person
	// (taskiem-for-everyone §8.4). One from WhatsApp, in the WhatsApp
	// thread of that number.
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if ord.PersonID != nil {
			err := tx.QueryRow(ctx, `SELECT id FROM customer_conversations WHERE tenant_id = $1 AND line = 'app' AND person_id = $2 AND blocked_at IS NULL`,
				tenant, *ord.PersonID).Scan(&thread)
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		return tx.QueryRow(ctx, `SELECT id FROM customer_conversations WHERE tenant_id = $1 AND line = 'whatsapp' AND subject_id = $2
			ORDER BY last_message_at DESC LIMIT 1`, tenant, ord.CustomerID()).Scan(&thread)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("orders: the customer has no conversation with the business")
	}
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(text))
	_, _, err = s.sendCustomer(ctx, tenant, thread.String(), customerSend{Text: text,
		ClientID: "notify:" + ord.Reference + ":" + hex.EncodeToString(sum[:6]), SenderID: "system:orders"})
	return err
}

// --- the customer's yes ---

// confirmOnYes takes a customer's message to a thread whose order was sent
// to them whole to confirm (the founder, 9 December 2026). Their plain yes
// ("YES", "yes please", "ok", "confirm" and the like in the business's
// languages: lang.MatchOrderYes, no model) confirms it, as staff confirming
// it would make it, paid as staff chose on it, else by the pay link where
// the business takes payment on the order's page, else on delivery for a
// delivery and as arranged for a pickup (yesPay); the customer gets the
// usual confirmation, and those who handle orders a notice.
//
// Only a yes to the order as sent confirms it: newer than the ask, with no
// other message of the business's in the thread since the order went (a
// yes to staff's "Should I add a drink?" is not one). Anything else they
// say, or such a yes, hands the order back to staff (open, no longer
// waiting on a yes) and is read as before, so a later "ok" confirms nothing
// staff did not send again. A yes to an order changed since it was sent,
// or one that cannot be placed as it stands (stock gone), confirms nothing
// either: the order goes back to staff, who get a notice, and the customer
// a short holding reply. It reports whether the message was taken as such a
// yes; false, it is read as before.
func (s *Server) confirmOnYes(ctx context.Context, tenant, chat, message uuid.UUID, text string) bool {
	return s.confirmYes(ctx, tenant, chat, message, text, nil).Taken
}

// confirmYes is confirmOnYes, for a typed yes (pressed nil) or a press of
// the order's Confirm or Confirm and pay (order_buttons.go): a press is a
// yes whatever its words, to the order it names (in this thread), at the
// version it names; one to an order no longer waiting on it is held (or,
// confirmed already, nothing more), and it is never read as anything else.
func (s *Server) confirmYes(ctx context.Context, tenant, chat, message uuid.UUID, text string, pressed *orderButton) yesOutcome {
	var out yesOutcome
	if s.Orders == nil {
		return out
	}
	yes := pressed != nil || lang.MatchOrderYes(text, s.yesTags(ctx, tenant))
	var items []storefront.Item
	var itemsErr error
	if yes {
		if items, itemsErr = s.catalogueFor(ctx, tenant); itemsErr != nil {
			s.Logger.Warn("orders: a customer's yes: the catalogue", "tenant", tenant, "err", itemsErr)
		}
	}
	var d draftRow
	var placed, held bool
	// askPlace: the shops to ask them to choose from again (a yes that
	// named none, for a pickup of a business with several).
	var askPlace []draftPlace
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// Most messages come to a thread with no order waiting on them:
		// looked at first, before anything sealed is opened.
		if pressed == nil {
			var waiting bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM order_drafts d WHERE d.tenant_id = $1 AND d.status = 'asked' AND d.conversation_id IN
				(SELECT c.id FROM customer_conversations c WHERE c.tenant_id = $1 AND (c.id = $2 OR c.linked_to = $2
				OR c.id = (SELECT x.linked_to FROM customer_conversations x WHERE x.tenant_id = $1 AND x.id = $2))))`, tenant, chat).Scan(&waiting); err != nil || !waiting {
				return err
			}
		}
		t, err := s.customerThreadIn(ctx, tx, tenant, chat.String())
		if err != nil {
			return err
		}
		id := uuid.Nil
		if pressed != nil {
			id = pressed.Draft
		} else {
			err = tx.QueryRow(ctx, `SELECT id FROM order_drafts WHERE tenant_id = $1 AND conversation_id = ANY ($2) AND status = 'asked'
				ORDER BY asked_at DESC NULLS LAST LIMIT 1`, tenant, t.ids()).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
		}
		d, err = s.draftTx(ctx, tx, tenant, id.String(), true)
		if pressed != nil && (errors.Is(err, errDraftNone) || err == nil && !slices.Contains(t.ids(), d.chat)) {
			// Not an order of this thread's.
			out.Taken, out.Refused = true, true
			return nil
		}
		if err != nil {
			return err
		}
		if pressed != nil {
			out.Taken = true
			switch {
			case d.status == "confirmed":
				// Pressed again, or after their typed yes: confirmed once.
				out.Already = true
				return nil
			case d.status != "asked" || !d.body.ToConfirm || len(d.body.Open()) > 0:
				// No longer waiting on them (back with staff, dropped):
				// held, as a yes to an order changed since it was sent.
				held = true
				s.savepoint(ctx, tx, "orders: telling of a press on an order no longer sent", func(sp pgx.Tx) error {
					return s.tellYesHeldTx(ctx, sp, tenant, t.view.ID, "changed")
				})
				return markActedTx(ctx, tx, tenant, &message)
			}
		} else if d.status != "asked" || !d.body.ToConfirm || len(d.body.Open()) > 0 {
			return nil
		}
		// Which shop a pickup is collected from (order_drafts_places.go):
		// a shop's button pressed, or its number or name typed, for a
		// business with several; a shop typed is their yes.
		var places, ask []draftPlace
		var chosen *draftPlace
		gone := false
		if d.body.Fulfilment == "pickup" {
			if places, err = pickupPlacesOfTx(ctx, tx, tenant); err != nil {
				return err
			}
			ask = placeToAsk(d.body, places)
		}
		switch {
		case pressed != nil && pressed.Place != nil:
			if p, ok := placeByID(*pressed.Place, places); ok {
				chosen = &p
			} else if len(ask) == 0 {
				// A shop taken off since, with no other to choose: staff
				// decide.
				gone = true
			}
		case pressed == nil && len(ask) > 0:
			if chosen = placeAnswer(text, ask); chosen != nil && !yes {
				yes = true
				if items == nil && itemsErr == nil {
					items, itemsErr = storefront.Catalogue(ctx, tx, tenant)
				}
			}
		}
		if yes {
			if yes, err = yesToSentTx(ctx, tx, tenant, t.ids(), d, message, pressed != nil); err != nil {
				return err
			}
		}
		if !yes {
			if pressed != nil {
				// A press older than the ask (read late): nothing.
				return nil
			}
			// Not a yes to the order as sent: back with staff, and the
			// message read as before.
			d.status, d.body.ToConfirm = "open", false
			return s.saveDraftTx(ctx, tx, &d, byCustomer)
		}
		out.Taken = true
		if err := markActedTx(ctx, tx, tenant, &message); err != nil {
			return err
		}
		why := "changed"
		outdated := d.changedSinceSent() || pressed != nil && pressed.Version != d.body.SentVersion
		if !outdated && itemsErr == nil && chosen == nil && len(ask) > 0 {
			// Their yes, with no shop: asked which, the order still
			// waiting on them.
			askPlace = ask
			return nil
		}
		if gone {
			outdated, why = true, "unplaced"
		}
		if !outdated && itemsErr == nil {
			// Placed in a savepoint: an order that cannot be placed now
			// goes back to staff instead.
			sp, err := tx.Begin(ctx)
			if err != nil {
				return err
			}
			try := d
			if chosen != nil {
				try.body.setPlace(chosen)
			}
			perr := s.placeDraftTx(ctx, sp, &try, items, byCustomer, yesPay)
			if perr == nil {
				if err := sp.Commit(ctx); err != nil {
					return err
				}
				d, placed = try, true
				// The bell in its own savepoint: a notice that fails never
				// undoes the customer's yes.
				s.savepoint(ctx, tx, "orders: telling of a customer's yes", func(sp pgx.Tx) error {
					return s.tellOrderConfirmedTx(ctx, sp, tenant, d)
				})
				return nil
			}
			if err := sp.Rollback(ctx); err != nil {
				return err
			}
			if !errors.As(perr, new(customerSendErr)) && !errors.Is(perr, storefront.ErrInvalid) && !errors.Is(perr, storefront.ErrNoPage) {
				return perr
			}
			why = "unplaced"
		}
		// A yes to the order as it was before staff changed it (or one
		// that cannot be placed now): staff decide, in Needs you, told so.
		d.status, d.body.ToConfirm = "open", false
		if err := s.saveDraftTx(ctx, tx, &d, byCustomer); err != nil {
			return err
		}
		held = true
		s.savepoint(ctx, tx, "orders: telling of a yes to a changed order", func(sp pgx.Tx) error {
			return s.tellYesHeldTx(ctx, sp, tenant, t.view.ID, why)
		})
		return nil
	})
	if err != nil {
		s.Logger.Warn("orders: a customer's yes", "tenant", tenant, "err", err)
		return yesOutcome{Taken: pressed != nil}
	}
	out.d = d
	switch {
	case askPlace != nil:
		out.AskedPlace = true
		s.askPlaceAgain(ctx, tenant, chat, message, d, askPlace)
	case held:
		out.Held = true
		// The customer is not left without an answer.
		l := s.Orders.CustomerLanguage(ctx, tenant)
		if _, _, err := s.sendCustomer(context.WithoutCancel(ctx), tenant, chat.String(), customerSend{Text: tr(l, "customer.order_yes_hold"),
			ClientID: fmt.Sprintf("yes-hold:%s:%d", d.id, d.version), SenderID: "system:orders"}); err != nil {
			s.Logger.Warn("orders: a holding reply to a customer's yes", "tenant", tenant, "err", err)
		}
	case placed:
		out.Placed = true
		s.lowerDraftStock(ctx, tenant, d)
		if err := s.tellChatOrder(context.WithoutCancel(ctx), tenant, "system:orders", "", d); err != nil {
			s.Logger.Warn("orders: telling a customer their confirmed order", "tenant", tenant, "reference", d.reference, "err", err)
		}
	}
	return out
}

// yesToSentTx reports whether a customer's yes (message) answers the order
// as it was sent to them: newer than the ask, and no other message of the
// business's in the thread between the order's own message and the yes.
// A press of the order's own button (pressed) names the order it answers:
// newer than the ask is enough.
func yesToSentTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, chats []uuid.UUID, d draftRow, message uuid.UUID, pressed bool) (bool, error) {
	if d.askedAt == nil {
		return false, nil
	}
	var at time.Time
	if err := tx.QueryRow(ctx, `SELECT created_at FROM customer_messages WHERE tenant_id = $1 AND id = $2`, tenant, message).Scan(&at); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if !at.After(*d.askedAt) {
		return false, nil
	}
	if pressed {
		return true, nil
	}
	// The order's own message (askOrderDraft's client id, on the version
	// sent), else the ask itself.
	var other bool
	// The shop asked again after a yes that named none
	// (order_drafts_places.go) is the order's own question, not another.
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM customer_messages m WHERE m.tenant_id = $1 AND m.conversation_id = ANY ($2) AND m.mine
		AND m.created_at < $3 AND m.created_at > COALESCE((SELECT min(c.created_at) FROM customer_messages c WHERE c.tenant_id = $1 AND c.conversation_id = ANY ($2)
		AND c.client_id = $4), $5) AND COALESCE(m.client_id, '') NOT LIKE $6)`, tenant, chats, at, fmt.Sprintf("ask:%s:%d", d.id, d.body.SentVersion-1), *d.askedAt,
		fmt.Sprintf("ask-place:%s:%d:%%", d.id, d.body.SentVersion-1)).Scan(&other)
	return !other, err
}

// tellYesHeldTx tells those who handle orders (else the owners) that a
// customer said yes to an order changed since it was sent to them (why
// "changed"), or one that could not be placed as it stood ("unplaced"):
// the order is back with them. Nothing of the customer's is in it (their
// name is sealed): the chat, opened, says who.
func (s *Server) tellYesHeldTx(ctx context.Context, tx pgx.Tx, tenant, chat uuid.UUID, why string) error {
	users, err := holdersTx(ctx, tx, PermOrders)
	if err != nil {
		return err
	}
	if len(users) == 0 {
		if users, err = ownersTx(ctx, tx); err != nil {
			return err
		}
	}
	title, body := "A customer said yes to an order changed since you sent it", "Look at it in their chat, and send it again."
	if why == "unplaced" {
		title, body = "A customer said yes to an order that cannot be placed now", "Something on it ran out or changed. Look at it in their chat."
	}
	return notices.AddTx(ctx, tx, tenant, users, notices.Notice{Kind: notices.Setup, Level: notices.Warning, Title: title, Body: body,
		Link: "/chat?with=c-" + chat.String(), Group: "order-yes:" + chat.String()})
}

// byCustomer is who confirmed an order the customer said yes to.
const byCustomer = "customer"

// yesTags are the languages a customer's yes is read in: the business's,
// its language for customers first, then English.
func (s *Server) yesTags(ctx context.Context, tenant uuid.UUID) []lang.Tag {
	tags := []lang.Tag{s.Orders.CustomerLanguage(ctx, tenant)}
	if tc, err := s.tenantChannel(ctx, tenant); err == nil {
		tags = append(tags, tc.Default)
		tags = append(tags, tc.Languages...)
	}
	tags = append(tags, lang.EN)
	out := tags[:0]
	for _, t := range tags {
		if !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

// tellOrderConfirmedTx tells those who handle orders (else the owners)
// that a customer confirmed the order sent to them: the bell, which also
// pushes to their phones as an order's news. Nothing of the customer's
// is in it (their name is sealed): the order, opened, says who.
func (s *Server) tellOrderConfirmedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d draftRow) error {
	users, err := holdersTx(ctx, tx, PermOrders)
	if err != nil {
		return err
	}
	if len(users) == 0 {
		if users, err = ownersTx(ctx, tx); err != nil {
			return err
		}
	}
	return notices.AddTx(ctx, tx, tenant, users, notices.Notice{Kind: notices.Setup, Level: notices.Success, Title: "A customer confirmed their order",
		Body: "Order " + d.reference + " · " + storefront.FormatNaira(d.body.total()), Link: "/storefront/orders/" + d.reference, Group: "order:" + d.reference})
}

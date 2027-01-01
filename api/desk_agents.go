package api

import (
	"context"
	"crypto/hmac"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/riderstock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Stock with agents (docs/spec/ecommerce.md §7, phase E3): a delivery
// agent is a rider who holds some of the business's stock. The business
// sends stock to a rider; it is on the way until the rider says it
// arrived (their chat, or the business for them); a delivery by a rider
// who holds the goods lowers what they hold (engine/dispatch); a count of
// what a rider holds that comes up short is a loss against them.

// The rider's two buttons on a sending's card. They ride in a delivery
// button (dispatch.go), with the sending where the delivery would be.
const (
	stockArrivedButton = 'S'
	stockShortButton   = 'T'
)

func riderStockErr(err error) error {
	switch {
	case errors.Is(err, riderstock.ErrNotFound):
		return pgx.ErrNoRows
	case errors.Is(err, riderstock.ErrAnswered):
		return fmt.Errorf("%w: that sending was answered already", errConflict)
	case errors.Is(err, riderstock.ErrInvalid):
		return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "riderstock: invalid: "))
	}
	return err
}

// agentRow is a rider with the stock they hold.
type agentRow struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Zones  []string  `json:"zones"`
	Active bool      `json:"active"`
	// Retired: no longer a rider, shown while they hold stock or cash.
	Retired  bool                 `json:"retired"`
	Holdings []riderstock.Holding `json:"holdings"`
	// KeepsFee: they keep their fee from the cash and send back the rest.
	KeepsFee bool `json:"keeps_fee"`
	// OwedKobo is the cash they took and have not sent back.
	OwedKobo int64 `json:"owed_kobo"`
	// DaysLeft is how long what they hold lasts at their own pace of the
	// last 14 days (ecommerce §10.4); Lost what was lost against them in
	// the last 30 days, absent when nothing was.
	DaysLeft []riderstock.HeldDays `json:"days_left"`
	Lost     *agentLost            `json:"lost,omitempty"`
}

// agentItem is a stock item that can be sent, with what is on the shelf.
type agentItem struct {
	StockItemID uuid.UUID `json:"stock_item_id"`
	Item        string    `json:"item"`
	Unit        string    `json:"unit,omitempty"`
	Count       int64     `json:"count"`
	Shelf       int64     `json:"shelf"`
}

// listDeskAgents is GET /v1/desk/agents: the riders with what each holds
// and has on the way, the sendings on the way, and the stock items with
// how many are on the shelf to send.
func (s *Server) listDeskAgents(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if s.Riders == nil {
		writeJSON(w, http.StatusOK, map[string]any{"agents": []agentRow{}, "sendings": []riderstock.Sending{}, "items": []agentItem{},
			"cash": dispatch.RiderCash{Riders: []dispatch.CashAges{}, LateDays: dispatch.DefaultLateDays}, "low_days": riderstock.DefaultLowDays})
		return
	}
	agents := []agentRow{}
	items := []agentItem{}
	var sendings []riderstock.Sending
	var cash dispatch.RiderCash
	var lasts riderstock.Lasts
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		now := s.deskNow()
		// How long each rider's stock lasts, and what they lost in the last
		// 30 days (ecommerce §10.4).
		if lasts, err = riderstock.LastsTx(r.Context(), tx, p.TenantID, now, lagosTZ); err != nil {
			return err
		}
		lost, err := riderstock.LostTx(r.Context(), tx, p.TenantID, now.AddDate(0, 0, -30), now)
		if err != nil {
			return err
		}
		money := p.Can(PermInvoiceRead)
		// The cash with riders by its age, and what came back today, in
		// the business's day (ecommerce §10.2).
		if cash, err = dispatch.CashTx(r.Context(), tx, p.TenantID, s.deskNow(), lagosTZ); err != nil {
			return err
		}
		list, err := s.Riders.ListTx(r.Context(), tx, p.TenantID, riders.Filter{})
		if err != nil {
			return err
		}
		retired, err := s.Riders.ListTx(r.Context(), tx, p.TenantID, riders.Filter{Retired: true})
		if err != nil {
			return err
		}
		holds, err := riderstock.HoldingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		by := map[uuid.UUID][]riderstock.Holding{}
		for _, h := range holds {
			by[h.RiderID] = append(by[h.RiderID], h)
		}
		owed := map[uuid.UUID]agentRow{}
		mrows, err := tx.Query(r.Context(), `SELECT r.id, r.keeps_fee,
				COALESCE((SELECT sum(m.amount_kobo - m.paid_kobo) FROM rider_remittances m WHERE m.tenant_id = r.tenant_id AND m.rider_id = r.id AND m.settled_at IS NULL), 0)
			FROM riders r WHERE r.tenant_id = $1`, p.TenantID)
		if err != nil {
			return err
		}
		for mrows.Next() {
			var id uuid.UUID
			var m agentRow
			if err := mrows.Scan(&id, &m.KeepsFee, &m.OwedKobo); err != nil {
				mrows.Close()
				return err
			}
			owed[id] = m
		}
		mrows.Close()
		if err := mrows.Err(); err != nil {
			return err
		}
		for _, x := range append(list, retired...) {
			if x.RetiredAt != nil && owed[x.ID].OwedKobo <= 0 && !slices.ContainsFunc(by[x.ID], func(h riderstock.Holding) bool { return h.Count > 0 || h.OnWay > 0 }) {
				continue
			}
			row := agentRow{ID: x.ID, Name: x.Name, Zones: x.Zones, Active: x.Active, Retired: x.RetiredAt != nil, Holdings: by[x.ID], KeepsFee: owed[x.ID].KeepsFee, OwedKobo: owed[x.ID].OwedKobo,
				DaysLeft: heldDaysOf(lasts.Riders, x.ID), Lost: lostOf(lost[x.ID], money)}
			if row.Holdings == nil {
				row.Holdings = []riderstock.Holding{}
			}
			if row.Zones == nil {
				row.Zones = []string{}
			}
			agents = append(agents, row)
		}
		if sendings, err = riderstock.SendingsTx(r.Context(), tx, p.TenantID, r.URL.Query().Get("all") == "true"); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT i.id, i.name, i.unit, i.count,
				i.count - COALESCE((SELECT sum(count) FROM rider_stock h WHERE h.tenant_id = i.tenant_id AND h.stock_item_id = i.id), 0)
				        - COALESCE((SELECT sum(quantity) FROM stock_sendings g WHERE g.tenant_id = i.tenant_id AND g.stock_item_id = i.id AND g.status IN ('sent', 'asked')), 0)
			FROM stock_items i WHERE i.tenant_id = $1 AND i.retired_at IS NULL ORDER BY lower(i.name) LIMIT 1000`, p.TenantID)
		if err != nil {
			return err
		}
		items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (agentItem, error) {
			var it agentItem
			return it, r.Scan(&it.StockItemID, &it.Item, &it.Unit, &it.Count, &it.Shelf)
		})
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if sendings == nil {
		sendings = []riderstock.Sending{}
	}
	if items == nil {
		items = []agentItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": agents, "sendings": sendings, "items": items, "cash": cash, "low_days": lasts.LowDays})
}

// putAgentsLateCash is PUT /v1/desk/agents/late-cash {"days"}: how many
// days a rider may hold cash collected at the door before the owner is
// told (1 to 30; 2 until it is set).
func (s *Server) putAgentsLateCash(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Days *int `json:"days"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Days == nil {
		s.fail(w, r, fmt.Errorf("%w: say days", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := dispatch.SetLateDaysTx(r.Context(), tx, p.TenantID, *in.Days, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.late_cash_days", "", map[string]any{"days": *in.Days})
	}); err != nil {
		s.fail(w, r, agentErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"late_days": *in.Days})
}

// sendAgentStock is POST /v1/desk/agents/sendings: stock sent from the
// shelf to a rider, who is told in their chat.
func (s *Server) sendAgentStock(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Rider    uuid.UUID `json:"rider_id"`
		Item     uuid.UUID `json:"stock_item_id"`
		Quantity int64     `json:"quantity"`
		Carrier  string    `json:"carrier"`
		Waybill  string    `json:"waybill"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out riderstock.Sending
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = riderstock.SendTx(r.Context(), tx, p.TenantID, riderstock.SendIn{Rider: in.Rider, Item: in.Item, Quantity: in.Quantity,
			Carrier: in.Carrier, Waybill: in.Waybill, By: p.Actor()}); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.stock_sent", out.ID.String(), map[string]any{"rider": in.Rider, "item": in.Item, "quantity": in.Quantity})
	}); err != nil {
		s.fail(w, r, riderStockErr(err))
		return
	}
	// told: whether they were sent its card, with It arrived. One on no chat
	// app cannot say so, and the business records it.
	told := s.riderStockTell(r.Context(), p.TenantID, out)
	writeJSON(w, http.StatusCreated, map[string]any{"sending": out, "told": told})
}

// arriveAgentStock is POST /v1/desk/agents/sendings/{id}/arrived: the
// business records that a sending arrived, all of it or {"arrived": n}.
func (s *Server) arriveAgentStock(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		Arrived *int64 `json:"arrived"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out riderstock.Sending
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = riderstock.ArriveTx(r.Context(), tx, p.TenantID, id, in.Arrived, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.stock_arrived", id.String(), map[string]any{"arrived": out.Arrived, "of": out.Quantity})
	}); err != nil {
		s.fail(w, r, riderStockErr(err))
		return
	}
	if out.Arrived != nil && *out.Arrived < out.Quantity {
		lost := out.Quantity - *out.Arrived
		s.background(r.Context(), "desk: telling a rider of a loss", func(ctx context.Context) { s.riderLossTell(ctx, p.TenantID, out.RiderID, out.StockItemID, lost) })
	}
	writeJSON(w, http.StatusOK, map[string]any{"sending": out})
}

// agentStockChange is POST /v1/desk/agents/{rider}/return (stock taken
// back to the shelf: {"stock_item_id", "quantity"}) and /count (what the
// rider holds, counted: {"stock_item_id", "counted"}; fewer is a loss).
func (s *Server) agentStockChange(what string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := principalFrom(r.Context())
		rider, err := uuid.Parse(chi.URLParam(r, "rider"))
		if err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
		var in struct {
			Item     uuid.UUID `json:"stock_item_id"`
			Quantity int64     `json:"quantity"`
			Counted  *int64    `json:"counted"`
		}
		if err := decodeBody(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
		key := r.Header.Get("Idempotency-Key")
		if key == "" || len(key) > 100 {
			s.fail(w, r, fmt.Errorf("%w: send an Idempotency-Key header (100 characters at most)", errBadRequest))
			return
		}
		var lost int64
		if err := s.tx(r, func(tx pgx.Tx) error {
			if what == "count" {
				if in.Counted == nil {
					return fmt.Errorf("%w: say how many were counted", errBadRequest)
				}
				var err error
				if lost, err = riderstock.CountTx(r.Context(), tx, p.TenantID, rider, in.Item, *in.Counted, p.Actor(), key); err != nil {
					return err
				}
				return auditTx(r, tx, "desk.stock_counted", rider.String(), map[string]any{"item": in.Item, "counted": *in.Counted, "lost": lost})
			}
			if err := riderstock.ReturnTx(r.Context(), tx, p.TenantID, rider, in.Item, in.Quantity, p.Actor(), key); err != nil {
				return err
			}
			return auditTx(r, tx, "desk.stock_returned", rider.String(), map[string]any{"item": in.Item, "quantity": in.Quantity})
		}); err != nil {
			s.fail(w, r, riderStockErr(err))
			return
		}
		if lost > 0 {
			s.background(r.Context(), "desk: telling a rider of a loss", func(ctx context.Context) { s.riderLossTell(ctx, p.TenantID, rider, in.Item, lost) })
		}
		writeJSON(w, http.StatusOK, map[string]any{"lost": lost})
	}
}

// riderStockTell sends a rider the card of stock on its way to them, on
// the chat app they tapped in on: what is coming, with It arrived and
// Not all came. A rider on no chat app is told nothing: the business
// records the arrival. It answers whether the card was sent.
func (s *Server) riderStockTell(ctx context.Context, tenant uuid.UUID, x riderstock.Sending) bool {
	ctx = context.WithoutCancel(ctx)
	key := s.chatSigner().Key
	if s.Riders == nil || s.Dispatch == nil || !s.Reach.Ready() || len(key) < 32 {
		return false
	}
	var channel, addr, business string
	var contact uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rider, err := s.Riders.GetTx(ctx, tx, tenant, x.RiderID)
		if err != nil {
			return err
		}
		t, ok, err := s.Riders.Book.FindTx(ctx, tx, tenant, uuid.Nil, rider.Phone, s.Dispatch.Chat)
		if err != nil || !ok || t.Contact == uuid.Nil {
			return err
		}
		if first, err := riderstock.ToldTx(ctx, tx, tenant, x.ID); err != nil || !first {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
			return err
		}
		channel, contact = t.Channel, t.Contact
		addr, err = s.Reach.AddressTx(ctx, tx, tenant, t)
		return err
	})
	if err != nil || addr == "" {
		if err != nil {
			s.Logger.Warn("desk: telling a rider of stock", "tenant", tenant, "err", err)
		}
		return false
	}
	ch, err := s.chatChannelFor(ctx, channel, tenant)
	if err != nil {
		return false
	}
	l := s.chooseLang(ctx, tenant, addr, "").Tag
	text := riderStockWords(l, x, business)
	b := deliveryButton{Tenant: tenant, Delivery: x.ID, Contact: contact}
	tpl := whatsapp.TplUpdate
	m := whatsapp.Message{Tenant: tenant, Text: ch.Prefix(business) + text, Buttons: deliveryButtons(l, key, b, stockArrivedButton, stockShortButton),
		Template: &tpl, Vars: map[string]string{"tenant": business, "about": "stock", "message": oneLine(text)}}
	if _, err := ch.Send(ctx, addr, m); err != nil {
		s.Logger.Warn("desk: a rider's stock card", "tenant", tenant, "err", err)
		return false
	}
	return true
}

// riderLossTell tells a rider that stock was recorded as lost against them,
// and how many they are held to have now, so a wrong record is spoken of
// while everyone remembers.
func (s *Server) riderLossTell(ctx context.Context, tenant, rider, item uuid.UUID, lost int64) {
	var name string
	var held int64
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT i.name, COALESCE((SELECT h.count FROM rider_stock h WHERE h.tenant_id = i.tenant_id AND h.stock_item_id = i.id AND h.rider_id = $3), 0)
			FROM stock_items i WHERE i.tenant_id = $1 AND i.id = $2`, tenant, item, rider).Scan(&name, &held)
	}); err != nil {
		s.Logger.Warn("desk: telling a rider of a loss", "tenant", tenant, "err", err)
		return
	}
	s.riderSay(ctx, tenant, rider, "stock", func(l lang.Tag) string {
		return tr(l, "rider.stock_lost", "lost", strconv.FormatInt(lost, 10), "item", name, "held", strconv.FormatInt(held, 10))
	})
}

// RiderPaid is told by dispatch that a run paid a rider their fees: they
// are told, on the chat app they tapped in on. owed is cash of the
// business's they still held, which was taken off.
func (s *Server) RiderPaid(ctx context.Context, tenant, rider uuid.UUID, net, owed int64) {
	s.riderSay(ctx, tenant, rider, "your pay", func(l lang.Tag) string {
		text := tr(l, "rider.fees_paid", "amount", storefront.FormatNaira(net))
		if owed > 0 {
			text += " " + tr(l, "rider.fees_paid_less", "owed", storefront.FormatNaira(owed))
		}
		return text
	})
}

// riderStockWords is a sending's card.
func riderStockWords(l lang.Tag, x riderstock.Sending, business string) string {
	text := tr(l, "rider.stock_sent", "business", business, "quantity", strconv.FormatInt(x.Quantity, 10), "item", x.Item)
	if x.Carrier != "" || x.Waybill != "" {
		switch {
		case x.Carrier == "":
			text += "\n" + tr(l, "rider.stock_waybill", "waybill", x.Waybill)
		case x.Waybill == "":
			text += "\n" + tr(l, "rider.stock_by", "carrier", x.Carrier)
		default:
			text += "\n" + tr(l, "rider.stock_carrier", "carrier", x.Carrier, "waybill", x.Waybill)
		}
	}
	return text
}

// riderStockPress takes a rider's It arrived or Not all came on a
// sending's card: the pressing address must be the contact the button was
// sent to, and that contact the sending's rider.
func (s *Server) riderStockPress(ctx context.Context, ch chatChannel, channel, addr string, l lang.Tag, b deliveryButton) (bool, error) {
	invalid := func() (bool, error) { return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.button_invalid")) }
	var out riderstock.Sending
	var business string
	var mine bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{b.Tenant}, func(tx pgx.Tx) error {
		h, found, err := s.Reach.ContactAtTx(ctx, tx, b.Tenant, b.Contact, channel, addr)
		if err != nil || !found {
			return err
		}
		var rh []byte
		if err := tx.QueryRow(ctx, `SELECT r.phone_hash FROM stock_sendings g JOIN riders r ON r.id = g.rider_id AND r.tenant_id = g.tenant_id WHERE g.tenant_id = $1 AND g.id = $2`,
			b.Tenant, b.Delivery).Scan(&rh); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		if mine = hmac.Equal(h, rh); !mine {
			return nil
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, b.Tenant).Scan(&business); err != nil {
			return err
		}
		if b.Action == stockArrivedButton {
			if out, err = riderstock.ArriveTx(ctx, tx, b.Tenant, b.Delivery, nil, "rider"); err != nil {
				return err
			}
			raw := fmt.Sprintf(`{"arrived": %d, "of": %d, "via": "chat"}`, out.Quantity, out.Quantity)
			_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'rider', 'desk.stock_arrived', $2, $3)`, b.Tenant, out.ID.String(), []byte(raw))
			return err
		}
		if out, err = riderstock.NotAllTx(ctx, tx, b.Tenant, b.Delivery); err != nil {
			return err
		}
		// The business says how many came: its managers are told.
		managers, err := deskManagersTx(ctx, tx, b.Tenant)
		if err != nil {
			return err
		}
		return s.deskNoticeTx(ctx, tx, b.Tenant, managers, notices.Notice{Kind: notices.Setup, Title: "Not all the stock you sent arrived",
			Body: fmt.Sprintf("Your rider says not all of %d × %s came. Record how many arrived.", out.Quantity, out.Item), Link: "/desk/agents", Group: "desk-stock:" + out.ID.String()}, "desk-stock:"+out.ID.String())
	})
	switch {
	case errors.Is(err, riderstock.ErrAnswered):
		return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.stock_answered"))
	case err != nil:
		return true, err
	case !mine:
		return invalid()
	}
	if b.Action == stockArrivedButton {
		return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.stock_arrived", "quantity", strconv.FormatInt(out.Quantity, 10), "item", out.Item))
	}
	return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.stock_asked", "business", business))
}

// agentPeriod reads ?days= (7, 30 or 90; 30 when absent) as [from, to).
func (s *Server) agentPeriod(r *http.Request) (from, to time.Time, err error) {
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		if days, err = strconv.Atoi(v); err != nil || (days != 7 && days != 30 && days != 90) {
			return from, to, fmt.Errorf("%w: days is 7, 30 or 90", errBadRequest)
		}
	}
	to = s.deskNow()
	return to.AddDate(0, 0, -days), to, nil
}

func agentErr(err error) error {
	switch {
	case errors.Is(err, riders.ErrNoRider):
		return pgx.ErrNoRows
	case errors.Is(err, dispatch.ErrInvalid):
		return fmt.Errorf("%w: %s", errBadRequest, dispatchWords(err))
	}
	return err
}

// agentStatement is GET /v1/desk/agents/{rider}/statement?days=: what a
// rider delivered, collected, kept and sent back in the period, what
// they owe and hold now, and the money in the business's records that may
// be their transfer.
func (s *Server) agentStatement(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	rider, err := uuid.Parse(chi.URLParam(r, "rider"))
	if err != nil || s.Dispatch == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	from, to, err := s.agentPeriod(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var st dispatch.Statement
	var transfers []dispatch.Transfer
	var lost *agentLost
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if st, err = s.Dispatch.StatementTx(r.Context(), tx, p.TenantID, rider, from, to); err != nil {
			return err
		}
		// What was lost against them in the period (ecommerce §10.4).
		all, err := riderstock.LostTx(r.Context(), tx, p.TenantID, from, to)
		if err != nil {
			return err
		}
		lost = lostOf(all[rider], p.Can(PermInvoiceRead))
		transfers, err = s.Dispatch.TransfersForTx(r.Context(), tx, p.TenantID, rider)
		return err
	}); err != nil {
		s.fail(w, r, agentErr(err))
		return
	}
	if transfers == nil {
		transfers = []dispatch.Transfer{}
	}
	out := map[string]any{"statement": st, "transfers": transfers}
	if lost != nil {
		out["lost"] = lost
	}
	writeJSON(w, http.StatusOK, out)
}

// patchAgent is PATCH /v1/desk/agents/{rider}: {"keeps_fee"} says whether
// the rider keeps their fee from the cash they take, from now on.
func (s *Server) patchAgent(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	rider, err := uuid.Parse(chi.URLParam(r, "rider"))
	if err != nil || s.Dispatch == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		KeepsFee *bool `json:"keeps_fee"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.KeepsFee == nil {
		s.fail(w, r, fmt.Errorf("%w: say keeps_fee", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := s.Dispatch.SetKeepsFeeTx(r.Context(), tx, p.TenantID, rider, *in.KeepsFee, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.agent_keeps_fee", rider.String(), map[string]any{"keeps_fee": *in.KeepsFee})
	}); err != nil {
		s.fail(w, r, agentErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"keeps_fee": *in.KeepsFee})
}

// remitAgent is POST /v1/desk/agents/{rider}/remit: money a rider sent
// back, counted against the orders they owe for, oldest first.
// {"entry_id"} counts a transfer already in the money log, all that is
// left of it, for as many orders as it covers; {"amount_kobo", "how":
// "cash"} records cash handed in.
func (s *Server) remitAgent(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	rider, err := uuid.Parse(chi.URLParam(r, "rider"))
	if err != nil || s.Dispatch == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		Entry      *uuid.UUID `json:"entry_id"`
		AmountKobo int64      `json:"amount_kobo"`
		How        string     `json:"how"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var left, counted int64
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := s.Riders.GetTx(r.Context(), tx, p.TenantID, rider); err != nil {
			return err
		}
		var err error
		if in.Entry != nil {
			left, counted, err = s.Dispatch.RemitEntryTx(r.Context(), tx, p.TenantID, rider, *in.Entry, p.Actor())
		} else {
			// Cash handed in, once for the request's key: sent twice (a
			// reply lost on the way), it is recorded once.
			if in.How != "" && in.How != "cash" {
				return fmt.Errorf("%w: money already in your records is counted by its entry; cash handed in is cash", errBadRequest)
			}
			key := r.Header.Get("Idempotency-Key")
			if len(key) > 100 {
				return fmt.Errorf("%w: an Idempotency-Key is 100 characters at most", errBadRequest)
			}
			counted = in.AmountKobo
			var fresh bool
			if left, fresh, err = s.Dispatch.RemitCashTx(r.Context(), tx, p.TenantID, rider, in.AmountKobo, key, p.Actor()); err == nil && !fresh {
				return nil
			}
		}
		if err != nil {
			return err
		}
		return auditTx(r, tx, "desk.agent_remitted", rider.String(), map[string]any{"counted_kobo": counted, "entry": in.Entry, "owed_kobo": left})
	}); err != nil {
		s.fail(w, r, agentErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"owed_kobo": left, "counted_kobo": counted})
}

// sendAgentStatement is POST /v1/desk/agents/{rider}/statement/send?days=:
// the statement sent to the rider in their chat. sent is false when they
// are on no chat app.
func (s *Server) sendAgentStatement(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	rider, err := uuid.Parse(chi.URLParam(r, "rider"))
	if err != nil || s.Dispatch == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	from, to, err := s.agentPeriod(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var st dispatch.Statement
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if st, err = s.Dispatch.StatementTx(r.Context(), tx, p.TenantID, rider, from, to); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.agent_statement_sent", rider.String(), nil)
	}); err != nil {
		s.fail(w, r, agentErr(err))
		return
	}
	sent := s.riderSay(r.Context(), p.TenantID, rider, "your statement", func(l lang.Tag) string { return statementWords(l, st) })
	writeJSON(w, http.StatusOK, map[string]any{"sent": sent})
}

// statementWords is a rider's statement as their chat shows it.
func statementWords(l lang.Tag, st dispatch.Statement) string {
	days := strconv.Itoa(int(st.To.Sub(st.From).Hours()/24 + 0.5))
	lines := []string{
		tr(l, "rider.statement.head", "days", days),
		tr(l, "rider.statement.delivered", "delivered", strconv.Itoa(st.Delivered), "collected", storefront.FormatNaira(st.CollectedKobo)),
	}
	if st.KeptKobo > 0 {
		lines = append(lines, tr(l, "rider.statement.kept", "kept", storefront.FormatNaira(st.KeptKobo)))
	}
	lines = append(lines, tr(l, "rider.statement.sent", "sent", storefront.FormatNaira(st.SentBackKobo)))
	if st.OwedKobo > 0 {
		lines = append(lines, tr(l, "rider.statement.owed", "owed", storefront.FormatNaira(st.OwedKobo), "orders", strconv.Itoa(st.OwedOrders)))
	} else {
		lines = append(lines, tr(l, "rider.statement.clear"))
	}
	if st.StockUnits > 0 {
		lines = append(lines, tr(l, "rider.statement.stock", "units", strconv.FormatInt(st.StockUnits, 10)))
	}
	return strings.Join(lines, "\n")
}

// riderSay sends a rider a message from the business on the chat app they
// tapped in on; false when they are on none, or it could not be sent.
func (s *Server) riderSay(ctx context.Context, tenant, rider uuid.UUID, about string, words func(lang.Tag) string) bool {
	if s.Riders == nil || s.Dispatch == nil || !s.Reach.Ready() {
		return false
	}
	var channel, addr, business string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		x, err := s.Riders.GetTx(ctx, tx, tenant, rider)
		if err != nil {
			return err
		}
		t, ok, err := s.Riders.Book.FindTx(ctx, tx, tenant, uuid.Nil, x.Phone, s.Dispatch.Chat)
		if err != nil || !ok || t.Contact == uuid.Nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
			return err
		}
		channel = t.Channel
		addr, err = s.Reach.AddressTx(ctx, tx, tenant, t)
		return err
	})
	if err != nil || addr == "" {
		if err != nil {
			s.Logger.Warn("desk: a message to a rider", "tenant", tenant, "err", err)
		}
		return false
	}
	ch, err := s.chatChannelFor(ctx, channel, tenant)
	if err != nil {
		return false
	}
	text := words(s.chooseLang(ctx, tenant, addr, "").Tag)
	tpl := whatsapp.TplUpdate
	if _, err := ch.Send(ctx, addr, whatsapp.Message{Tenant: tenant, Text: ch.Prefix(business) + text,
		Template: &tpl, Vars: map[string]string{"tenant": business, "about": about, "message": oneLine(text)}}); err != nil {
		s.Logger.Warn("desk: a message to a rider", "tenant", tenant, "err", err)
		return false
	}
	return true
}

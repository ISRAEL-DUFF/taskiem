package api

import (
	"context"
	"crypto/hmac"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/riderstock"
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
	ID       uuid.UUID            `json:"id"`
	Name     string               `json:"name"`
	Zones    []string             `json:"zones"`
	Active   bool                 `json:"active"`
	Holdings []riderstock.Holding `json:"holdings"`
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
		writeJSON(w, http.StatusOK, map[string]any{"agents": []agentRow{}, "sendings": []riderstock.Sending{}, "items": []agentItem{}})
		return
	}
	agents := []agentRow{}
	items := []agentItem{}
	var sendings []riderstock.Sending
	if err := s.tx(r, func(tx pgx.Tx) error {
		list, err := s.Riders.ListTx(r.Context(), tx, p.TenantID, riders.Filter{})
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
		for _, x := range list {
			row := agentRow{ID: x.ID, Name: x.Name, Zones: x.Zones, Active: x.Active, Holdings: by[x.ID]}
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
	writeJSON(w, http.StatusOK, map[string]any{"agents": agents, "sendings": sendings, "items": items})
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
	s.background(r.Context(), "desk: telling a rider stock is coming", func(ctx context.Context) { s.riderStockTell(ctx, p.TenantID, out) })
	writeJSON(w, http.StatusCreated, map[string]any{"sending": out})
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
		writeJSON(w, http.StatusOK, map[string]any{"lost": lost})
	}
}

// riderStockTell sends a rider the card of stock on its way to them, on
// the chat app they tapped in on: what is coming, with It arrived and
// Not all came. A rider on no chat app is told nothing: the business
// records the arrival.
func (s *Server) riderStockTell(ctx context.Context, tenant uuid.UUID, x riderstock.Sending) {
	key := s.chatSigner().Key
	if s.Riders == nil || s.Dispatch == nil || !s.Reach.Ready() || len(key) < 32 {
		return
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
		return
	}
	ch, err := s.chatChannelFor(ctx, channel, tenant)
	if err != nil {
		return
	}
	l := s.chooseLang(ctx, tenant, addr, "").Tag
	text := riderStockWords(l, x, business)
	b := deliveryButton{Tenant: tenant, Delivery: x.ID, Contact: contact}
	tpl := whatsapp.TplUpdate
	m := whatsapp.Message{Tenant: tenant, Text: ch.Prefix(business) + text, Buttons: deliveryButtons(l, key, b, stockArrivedButton, stockShortButton),
		Template: &tpl, Vars: map[string]string{"tenant": business, "about": "stock", "message": oneLine(text)}}
	if _, err := ch.Send(ctx, addr, m); err != nil {
		s.Logger.Warn("desk: a rider's stock card", "tenant", tenant, "err", err)
	}
}

// riderStockWords is a sending's card.
func riderStockWords(l lang.Tag, x riderstock.Sending, business string) string {
	text := tr(l, "rider.stock_sent", "business", business, "quantity", strconv.FormatInt(x.Quantity, 10), "item", x.Item)
	if x.Carrier != "" || x.Waybill != "" {
		text += "\n" + tr(l, "rider.stock_carrier", "carrier", x.Carrier, "waybill", x.Waybill)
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
		return notices.AddTx(ctx, tx, b.Tenant, managers, notices.Notice{Kind: notices.Setup, Title: "Not all the stock you sent arrived",
			Body: fmt.Sprintf("Your rider says not all of %d × %s came. Record how many arrived.", out.Quantity, out.Item), Link: "/desk/agents", Group: "desk-stock:" + out.ID.String()})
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

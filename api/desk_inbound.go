package api

import (
	"bytes"
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Orders from other tools (docs/ecommerce.md, docs/spec/ecommerce.md §14,
// 9): a business gives WooCommerce (or any tool that can post JSON) a
// webhook, or brings a file in; each order is written as the other tool
// has it and joins one of the business's order forms, so it reaches the
// desk when that form is on it. A webhook's deliveries are trusted by
// their signature alone.

const (
	inboundWoo   = "woocommerce"
	inboundPlain = "plain"
	// maxInboundBody is the most one delivery may be; maxImportBody a file.
	maxInboundBody = 256 << 10
	maxImportBody  = 1 << 20
	maxImportRows  = 500
)

type deskInbound struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Kind      string     `json:"kind"`
	ActionID  *uuid.UUID `json:"action_id"`
	URL       string     `json:"url"`
	CreatedAt time.Time  `json:"created_at"`
	LastAt    *time.Time `json:"last_at"`
	Orders    int        `json:"orders"`
}

func (s *Server) deskInboundRoutes(r chi.Router) {
	manage := s.need(PermDeskManage)
	r.With(manage).Get("/desk/inbound", s.listDeskInbound)
	r.With(manage, s.tenantWide).Post("/desk/inbound", s.addDeskInbound)
	r.With(manage, s.tenantWide).Delete("/desk/inbound/{id}", s.removeDeskInbound)
	r.With(manage, s.tenantWide).Post("/desk/orders/import", s.importDeskOrders)
}

func (s *Server) inboundURL(id uuid.UUID) string {
	return strings.TrimRight(s.PublicURL, "/") + "/v1/in/orders/" + id.String()
}

// listDeskInbound is GET /v1/desk/inbound: the webhooks the business gave
// other tools. Never a secret.
func (s *Server) listDeskInbound(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	hooks := []deskInbound{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, name, kind, action_id, created_at, last_at, orders FROM desk_inbound WHERE tenant_id = $1 ORDER BY created_at`, p.TenantID)
		if err != nil {
			return err
		}
		hooks, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (deskInbound, error) {
			var h deskInbound
			err := row.Scan(&h.ID, &h.Name, &h.Kind, &h.ActionID, &h.CreatedAt, &h.LastAt, &h.Orders)
			h.URL = s.inboundURL(h.ID)
			return h, err
		})
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if hooks == nil {
		hooks = []deskInbound{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"hooks": hooks})
}

// addDeskInbound is POST /v1/desk/inbound {"name", "kind", "action_id"}: a
// webhook for another tool, with its signing secret, shown this once.
func (s *Server) addDeskInbound(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Name     string     `json:"name"`
		Kind     string     `json:"kind"`
		ActionID *uuid.UUID `json:"action_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 80 || (in.Kind != inboundWoo && in.Kind != inboundPlain) {
		s.fail(w, r, fmt.Errorf("%w: a webhook needs a name of up to 80 letters and a kind, woocommerce or plain", errBadRequest))
		return
	}
	raw := make([]byte, 30)
	if _, err := rand.Read(raw); err != nil {
		s.fail(w, r, err)
		return
	}
	secret := "tsk_in_" + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw))
	h := deskInbound{Name: in.Name, Kind: in.Kind, ActionID: in.ActionID}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if on, err := areas.Enabled(r.Context(), tx, p.TenantID, areas.Ecommerce); err != nil {
			return err
		} else if !on {
			return areas.ErrOff
		}
		var n int
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM desk_inbound WHERE tenant_id = $1`, p.TenantID).Scan(&n); err != nil {
			return err
		}
		if n >= 10 {
			return fmt.Errorf("%w: a business keeps up to 10 links for orders; remove one first", errConflict)
		}
		var ok bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM storefront_actions a WHERE a.tenant_id = $1 AND a.kind = 'order' AND a.front_id IS NOT NULL
			AND (a.id = $2 OR ($2::uuid IS NULL AND a.builtin)))`, p.TenantID, in.ActionID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%w: that is not an order form of yours", errConflict)
		}
		env, err := s.Vault.SealTx(r.Context(), tx, p.TenantID, "secret", secret)
		if err != nil {
			return err
		}
		sealed, _ := json.Marshal(env)
		if err := tx.QueryRow(r.Context(), `INSERT INTO desk_inbound (tenant_id, name, kind, action_id, secret, created_by) VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, created_at`, p.TenantID, h.Name, h.Kind, h.ActionID, sealed, p.Actor()).Scan(&h.ID, &h.CreatedAt); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.inbound_added", h.ID.String(), map[string]any{"name": h.Name, "kind": h.Kind})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	h.URL = s.inboundURL(h.ID)
	writeJSON(w, http.StatusCreated, map[string]any{"hook": h, "secret": secret})
}

// removeDeskInbound is DELETE /v1/desk/inbound/{id}: its address stops
// taking orders. Orders it brought stay.
func (s *Server) removeDeskInbound(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM desk_inbound WHERE tenant_id = $1 AND id = $2`, p.TenantID, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "desk.inbound_removed", id.String(), nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// koboOf reads an amount another tool wrote in naira ("6500.00", "6,500").
func koboOf(v string) (int64, bool) {
	v = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(v), ",", ""), "₦", "")
	if v == "" {
		return 0, true
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f < 0 || f > 1e9 {
		return 0, false
	}
	return int64(f*100 + 0.5), true
}

type wooAddress struct {
	First   string `json:"first_name"`
	Last    string `json:"last_name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Line1   string `json:"address_1"`
	Line2   string `json:"address_2"`
	City    string `json:"city"`
	State   string `json:"state"`
	Company string `json:"company"`
}

// wooOrder is the part of WooCommerce's order (its REST shape, which its
// webhooks send) that an order needs.
type wooOrder struct {
	ID            int64       `json:"id"`
	Number        string      `json:"number"`
	Status        string      `json:"status"`
	Total         string      `json:"total"`
	ShippingTotal string      `json:"shipping_total"`
	DatePaid      *string     `json:"date_paid"`
	Note          string      `json:"customer_note"`
	Billing       wooAddress  `json:"billing"`
	Shipping      wooAddress  `json:"shipping"`
	Lines         []wooLine   `json:"line_items"`
	Fees          []wooAmount `json:"fee_lines"`
}

type wooLine struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Total    string `json:"total"`
}

type wooAmount struct {
	Name  string `json:"name"`
	Total string `json:"total"`
}

// wooTaken are the WooCommerce statuses an order is taken in: placed and
// going ahead. One still waiting for an online payment, or cancelled,
// refunded or failed, is left. A completed order is answered only when it
// was taken before (KnownOnly): seen first completed (Order updated after
// an edit of an old order), it is done, not one to call.
var wooTaken = map[string]bool{"processing": true, "on-hold": true}

const wooCompleted = "completed"

// wooGone are the statuses of an order that is over in the shop without
// being delivered. One Taskiem took before is not cancelled here by
// itself (a rider may be at the door): the desk's managers are told.
var wooGone = map[string]bool{"cancelled": true, "refunded": true, "failed": true}

// inboundRefSource is the word an order's ref is unique within for one
// webhook: its kind and its id, so two shops' order 1234 are two orders
// and one shop's order sent again is one.
func inboundRefSource(kind string, id uuid.UUID) string {
	short := "plain"
	if kind == inboundWoo {
		short = "woo"
	}
	return short + "-" + strings.ReplaceAll(id.String(), "-", "")
}

// fromWoo reads a WooCommerce order. skip says why it is left alone.
func fromWoo(body []byte) (out storefront.OutsideOrder, skip string, err error) {
	var o wooOrder
	if err := json.Unmarshal(body, &o); err != nil || o.ID == 0 {
		return out, "", fmt.Errorf("%w: that is not a WooCommerce order", errBadRequest)
	}
	gone := ""
	if wooGone[o.Status] {
		gone = o.Status
	}
	if !wooTaken[o.Status] && o.Status != wooCompleted && gone == "" {
		return out, "an order that is " + o.Status + " is not taken", nil
	}
	a := o.Shipping
	if strings.TrimSpace(a.Line1) == "" {
		a = o.Billing
	}
	name := strings.TrimSpace(a.First + " " + a.Last)
	if name == "" {
		name = strings.TrimSpace(o.Billing.First + " " + o.Billing.Last)
	}
	phone := a.Phone
	if strings.TrimSpace(phone) == "" {
		phone = o.Billing.Phone
	}
	out = storefront.OutsideOrder{Source: inboundWoo, Ref: strconv.FormatInt(o.ID, 10), Number: strings.TrimSpace(o.Number), KnownOnly: !wooTaken[o.Status], Gone: gone,
		Paid: o.DatePaid != nil && *o.DatePaid != "",
		Customer: storefront.Customer{Name: name, Phone: phone, Email: o.Billing.Email, Message: o.Note,
			Address: strings.Join(nonEmptyParts(a.Line1, a.Line2, a.City), ", ")},
		Zone: strings.TrimSpace(a.City)}
	if out.Zone == "" {
		out.Zone = strings.TrimSpace(a.State)
	}
	if gone != "" {
		return out, "", nil
	}
	for _, l := range o.Lines {
		total, ok := koboOf(l.Total)
		if !ok || l.Quantity < 1 {
			return out, "", fmt.Errorf("%w: a line of the order has no quantity or price", storefront.ErrInvalid)
		}
		out.Lines = append(out.Lines, storefront.Line{Name: l.Name, Quantity: l.Quantity, PriceKobo: total / int64(l.Quantity), LineKobo: total})
	}
	ship, ok := koboOf(o.ShippingTotal)
	if !ok {
		return out, "", fmt.Errorf("%w: the order's shipping is not an amount", storefront.ErrInvalid)
	}
	out.DeliveryKobo = ship
	// A fee the shop adds (a handling charge) is a line of its own.
	for _, f := range o.Fees {
		if kobo, ok := koboOf(f.Total); ok && kobo > 0 {
			out.Lines = append(out.Lines, storefront.Line{Name: f.Name, Quantity: 1, PriceKobo: kobo, LineKobo: kobo})
		}
	}
	// What the shop charged in all: tax and anything else it added comes
	// to a line of its own, a discount it gave comes off (PlaceOutsideTx).
	total, ok := koboOf(o.Total)
	if !ok {
		return out, "", fmt.Errorf("%w: the order's total is not an amount", storefront.ErrInvalid)
	}
	out.TotalKobo = total
	return out, "", nil
}

func nonEmptyParts(parts ...string) []string {
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// plainOrder is Taskiem's own shape for a tool that can post JSON.
type plainOrder struct {
	Ref          string `json:"ref"`
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Address      string `json:"address"`
	Area         string `json:"area"`
	Note         string `json:"note"`
	Paid         bool   `json:"paid"`
	DeliveryKobo int64  `json:"delivery_kobo"`
	Lines        []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Quantity  int    `json:"quantity"`
		PriceKobo int64  `json:"price_kobo"`
	} `json:"lines"`
}

func fromPlain(body []byte, source string) (storefront.OutsideOrder, error) {
	var o plainOrder
	if err := json.Unmarshal(body, &o); err != nil {
		return storefront.OutsideOrder{}, fmt.Errorf("%w: the order is not JSON as the guide gives it", errBadRequest)
	}
	out := storefront.OutsideOrder{Source: source, Ref: o.Ref, Paid: o.Paid, DeliveryKobo: o.DeliveryKobo, Zone: o.Area,
		Customer: storefront.Customer{Name: o.Name, Phone: o.Phone, Email: o.Email, Address: o.Address, Message: o.Note}}
	for _, l := range o.Lines {
		out.Lines = append(out.Lines, storefront.Line{ID: l.ID, Name: l.Name, Quantity: l.Quantity, PriceKobo: l.PriceKobo})
	}
	return out, nil
}

// inboundSigned reports whether a delivery carries its webhook's
// signature: WooCommerce's X-WC-Webhook-Signature (the body's HMAC-SHA256,
// base64), or X-Taskiem-Signature: sha256=<hex> for the plain shape.
func inboundSigned(kind, secret string, h http.Header, body []byte) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sum := mac.Sum(nil)
	if kind == inboundWoo {
		got, err := base64.StdEncoding.DecodeString(strings.TrimSpace(h.Get("X-WC-Webhook-Signature")))
		return err == nil && subtle.ConstantTimeCompare(got, sum) == 1
	}
	got, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(h.Get("X-Taskiem-Signature")), "sha256="))
	return err == nil && subtle.ConstantTimeCompare(got, sum) == 1
}

// inboundOrder is POST /v1/in/orders/{id}: a delivery from another tool to
// a webhook a business made. No session: the address names the webhook,
// and the signature over the body, made with the webhook's secret, is
// what is trusted. The order is written once however often it is sent.
func (s *Server) inboundOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxInboundBody))
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the delivery is too large", errBadRequest))
		return
	}
	var tenant *uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_desk_inbound_tenant($1)`, id).Scan(&tenant); err != nil {
		s.fail(w, r, err)
		return
	}
	if tenant == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var ord storefront.Order
	var fresh bool
	var skipped, hookName, number, notTaken string
	var gone string
	var paid bool
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{*tenant}, func(tx pgx.Tx) error {
		var kind string
		var action *uuid.UUID
		var sealed []byte
		if err := tx.QueryRow(ctx, `SELECT kind, action_id, secret, name FROM desk_inbound WHERE tenant_id = $1 AND id = $2`, *tenant, id).Scan(&kind, &action, &sealed, &hookName); err != nil {
			return err
		}
		if on, err := areas.Enabled(ctx, tx, *tenant, areas.Ecommerce); err != nil {
			return err
		} else if !on {
			return pgx.ErrNoRows
		}
		var env map[string]any
		if err := json.Unmarshal(sealed, &env); err != nil {
			return err
		}
		opened, err := s.Vault.OpenTx(ctx, tx, *tenant, env)
		if err != nil {
			return err
		}
		secret, _ := opened.(string)
		// WooCommerce checks a new webhook's address with a small form
		// post before it has anything to sign: answered, nothing done.
		if kind == inboundWoo && bytes.HasPrefix(body, []byte("webhook_id=")) {
			skipped = "a check of the address"
			return nil
		}
		if secret == "" || !inboundSigned(kind, secret, r.Header, body) {
			return errInboundSignature
		}
		var in storefront.OutsideOrder
		// An order the desk cannot take (a number that is not a Nigerian
		// mobile, no name): the managers are told why, so it is not lost.
		// WooCommerce's is answered, not failed: a shop's tool that sees
		// failures stops sending every order.
		refused := func(err error) error {
			notTaken = strings.TrimPrefix(err.Error(), storefront.ErrInvalid.Error()+": ")
			if kind == inboundWoo {
				skipped = notTaken
				return nil
			}
			return storefrontErr(err)
		}
		if kind == inboundWoo {
			if in, skipped, err = fromWoo(body); errors.Is(err, storefront.ErrInvalid) {
				number = cmp.Or(in.Number, in.Ref)
				return refused(err)
			} else if err != nil || skipped != "" {
				return err
			}
		} else if in, err = fromPlain(body, inboundPlain); err != nil {
			return err
		}
		in.Action, in.RefSource = action, inboundRefSource(kind, id)
		number, gone = cmp.Or(in.Number, strings.TrimSpace(in.Ref)), in.Gone
		if ord, fresh, err = s.Orders.PlaceOutsideTx(ctx, tx, *tenant, in, "webhook:"+id.String()); errors.Is(err, storefront.ErrNotKnown) {
			skipped = "an order that is " + cmp.Or(gone, wooCompleted) + " is not taken"
			gone = ""
			return nil
		} else if errors.Is(err, storefront.ErrInvalid) {
			return refused(err)
		} else if err != nil {
			return storefrontErr(err)
		}
		add := 0
		if fresh {
			add = 1
		} else if in.Paid && gone == "" {
			// Paid in the shop since it was taken: nothing is due at the door.
			if ord, paid, err = s.Orders.OutsidePaidTx(ctx, tx, *tenant, ord, "webhook:"+id.String()); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `UPDATE desk_inbound SET last_at = now(), orders = orders + $3 WHERE tenant_id = $1 AND id = $2`, *tenant, id, add)
		return err
	})
	if storefront.OutsideTaken(err) {
		// The same order sent twice at once: the other delivery wrote it.
		writeJSON(w, http.StatusOK, map[string]any{"taken": true, "new": false})
		return
	}
	switch {
	case notTaken != "":
		s.tellManagers(ctx, *tenant, notices.Notice{Kind: notices.Setup, Level: notices.Warning, Title: "An order from " + hookName + " did not come in",
			Many: "{n} orders from " + hookName + " did not come in",
			Body: strings.TrimSpace("Order "+number) + ": " + notTaken + ". Look it up where it was made, and call the buyer or add the order yourself.",
			Link: "/desk", Group: "inbound-refused:" + id.String()})
	case err == nil && gone != "" && !orderOver(ord.Status):
		s.tellManagers(ctx, *tenant, notices.Notice{Kind: notices.Setup, Level: notices.Warning, Title: "Order " + ord.Reference + " was " + gone + " in " + hookName,
			Body: "It is order " + number + " there. It goes on here until you cancel it: open it to stop it.",
			Link: "/storefront/orders/" + ord.Reference, Group: "inbound-gone:" + ord.Reference})
	}
	switch {
	case errors.Is(err, errInboundSignature):
		writeErr(w, http.StatusUnauthorized, "the order's signature does not match the secret of this link")
		return
	case err != nil:
		s.fail(w, r, err)
		return
	case skipped != "":
		writeJSON(w, http.StatusOK, map[string]any{"taken": false, "why": skipped})
		return
	}
	// Its run starts now, or again for an order whose run did not start
	// when it was first sent: the other tool sending it again mends it.
	// Not started, the delivery is failed so the tool sends it again.
	if paid {
		if err := s.Orders.OutsidePaid(context.WithoutCancel(ctx), *tenant, ord); err != nil {
			s.Logger.Warn("desk: a rider was not told that an order is paid", "reference", ord.Reference, "err", err)
		}
	}
	if gone != "" {
		writeJSON(w, http.StatusOK, map[string]any{"taken": true, "new": false, "reference": ord.Reference})
		return
	}
	if err := s.Orders.StartOutside(context.WithoutCancel(ctx), *tenant, ord); err != nil {
		s.Logger.Warn("desk: an order from outside did not start its run", "reference", ord.Reference, "err", err)
		writeErr(w, http.StatusServiceUnavailable, "the order was kept and will go ahead when it is sent again")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"taken": true, "new": fresh, "reference": ord.Reference})
}

// orderOver is whether an order goes no further.
func orderOver(status string) bool {
	switch status {
	case "completed", "declined", "cancelled", "refund_due", "refunded":
		return true
	}
	return false
}

// tellManagers puts a notice in the bell of everyone who manages the
// desk, and sends it to the chat each uses. Failing, it is logged: what it
// tells of has happened already.
func (s *Server) tellManagers(ctx context.Context, tenant uuid.UUID, n notices.Notice) {
	ctx = context.WithoutCancel(ctx)
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		managers, err := deskManagersTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		return s.deskNoticeTx(ctx, tx, tenant, managers, n, n.Group)
	}); err != nil {
		s.Logger.Warn("desk: the managers were not told", "title", n.Title, "err", err)
	}
}

// deskNoticeTx gives people a notice of the desk in the bell, and beyond the
// app as each chose for setup problems (their chat, else email). about names
// what is told beyond the app: at most once an hour for one about, so a busy
// hour is not a message for every order.
func (s *Server) deskNoticeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, users []uuid.UUID, n notices.Notice, about string) error {
	if err := notices.AddTx(ctx, tx, tenant, users, n); err != nil {
		return err
	}
	return alerts.TellBeyond(ctx, tx, tenant, users, alerts.Alert{Kind: "desk_notice", Dedup: about + ":" + s.deskNow().UTC().Format("2006010215"),
		Title: n.Title, Body: n.Body, Link: n.Link})
}

var errInboundSignature = errors.New("desk: a delivery whose signature does not match")

type importProblem struct {
	Row     int    `json:"row"`
	Problem string `json:"problem"`
}

// importDeskOrders is POST /v1/desk/orders/import?action_id=: a file of
// orders (CSV) brought onto the desk: a row is an order, and rows with the
// same ref and phone are one order of several items. The first row
// names the columns: name, phone, address, area, item, quantity, price,
// delivery, paid, ref, note; price and delivery are in naira. A row
// brought in before (by its ref, or the same row again) is not brought in
// twice. Rows that cannot be read are said, and the others go ahead.
func (s *Server) importDeskOrders(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	ctx := r.Context()
	var action *uuid.UUID
	if v := r.URL.Query().Get("action_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: action_id is a form's id", errBadRequest))
			return
		}
		action = &id
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImportBody))
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the file is too large (1 MB at most)", errBadRequest))
		return
	}
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	rd := csv.NewReader(bytes.NewReader(raw))
	rd.Comma = csvComma(raw)
	rd.FieldsPerRecord, rd.TrimLeadingSpace = -1, true
	rows, err := rd.ReadAll()
	if err != nil || len(rows) < 2 {
		s.fail(w, r, fmt.Errorf("%w: the file is not a CSV with a first row of column names and at least one order", errBadRequest))
		return
	}
	if len(rows)-1 > maxImportRows {
		s.fail(w, r, fmt.Errorf("%w: a file brings in up to %d orders", errBadRequest, maxImportRows))
		return
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"name", "phone", "item", "quantity", "price"} {
		if _, ok := col[need]; !ok {
			s.fail(w, r, fmt.Errorf("%w: the file has no column named %s", errBadRequest, need))
			return
		}
	}
	on := false
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		on, err = areas.Enabled(ctx, tx, p.TenantID, areas.Ecommerce)
		return err
	}); err != nil || !on {
		if err == nil {
			err = areas.ErrOff
		}
		s.fail(w, r, err)
		return
	}
	problems := []importProblem{}
	var started []storefront.Order
	// Whatever stops the file part way, the orders already written go ahead.
	start := func() {
		for _, o := range started {
			if err := s.Orders.StartOutside(context.WithoutCancel(ctx), p.TenantID, o); err != nil {
				s.Logger.Warn("desk: an imported order did not start its run", "reference", o.Reference, "err", err)
			}
		}
	}
	// Each order of the file, with the rows it is made of.
	type fileOrder struct {
		in   storefront.OutsideOrder
		rows []int
	}
	var list []*fileOrder
	byRef := map[string]*fileOrder{}
	fail := func(rows []int, why string) {
		for _, n := range rows {
			problems = append(problems, importProblem{Row: n, Problem: why})
		}
	}
	bad := map[string]bool{}
	for n, row := range rows[1:] {
		get := func(name string) string {
			if i, ok := col[name]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
			return ""
		}
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		at := []int{n + 2}
		ref, key := get("ref"), ""
		if ref == "" {
			sum := sha256.Sum256([]byte(strings.Join(row, "\x1f")))
			ref = "row-" + hex.EncodeToString(sum[:8])
		} else {
			key = ref + "\x1f" + get("phone")
		}
		// A row that cannot be read keeps the whole of its order out: half
		// an order is worse than one said to be missing.
		wrong := func(why string) {
			fail(at, why)
			if key != "" {
				bad[key] = true
			}
		}
		qty, err := strconv.Atoi(get("quantity"))
		if err != nil || qty < 1 {
			wrong("The quantity is not a whole number above nothing.")
			continue
		}
		price, ok := koboOf(get("price"))
		if !ok {
			wrong("The price is not an amount in naira.")
			continue
		}
		delivery, ok := koboOf(get("delivery"))
		if !ok {
			wrong("The delivery fee is not an amount in naira.")
			continue
		}
		line := storefront.Line{Name: get("item"), Quantity: qty, PriceKobo: price}
		if o := byRef[key]; key != "" && o != nil {
			// The next item of an order above. The delivery fee is the
			// order's, written once or on every row.
			o.rows = append(o.rows, at...)
			o.in.Lines = append(o.in.Lines, line)
			o.in.DeliveryKobo = max(o.in.DeliveryKobo, delivery)
			o.in.Zone = cmp.Or(o.in.Zone, get("area"))
			o.in.Customer.Name = cmp.Or(o.in.Customer.Name, get("name"))
			o.in.Customer.Address = cmp.Or(o.in.Customer.Address, get("address"))
			o.in.Customer.Message = cmp.Or(o.in.Customer.Message, get("note"))
			continue
		}
		paid := strings.ToLower(get("paid"))
		o := &fileOrder{rows: at, in: storefront.OutsideOrder{Source: "file", Ref: ref, RefPerBuyer: key != "", Action: action, DeliveryKobo: delivery, Zone: get("area"),
			Paid:     paid == "yes" || paid == "true" || paid == "paid" || paid == "1",
			Customer: storefront.Customer{Name: get("name"), Phone: get("phone"), Address: get("address"), Message: get("note")},
			Lines:    []storefront.Line{line}}}
		list = append(list, o)
		if key != "" {
			byRef[key] = o
		}
	}
	imported, already := 0, 0
	for _, o := range list {
		if o.in.RefPerBuyer && bad[o.in.Ref+"\x1f"+o.in.Customer.Phone] {
			fail(o.rows, "Another row of this order could not be read, so none of it was brought in.")
			continue
		}
		var ord storefront.Order
		var fresh, paid bool
		err = s.tx(r, func(tx pgx.Tx) (err error) {
			if ord, fresh, err = s.Orders.PlaceOutsideTx(ctx, tx, p.TenantID, o.in, p.Actor()); err != nil || fresh || !o.in.Paid {
				return err
			}
			ord, paid, err = s.Orders.OutsidePaidTx(ctx, tx, p.TenantID, ord, p.Actor())
			return err
		})
		if err == nil && paid {
			if err := s.Orders.OutsidePaid(context.WithoutCancel(ctx), p.TenantID, ord); err != nil {
				s.Logger.Warn("desk: a rider was not told that an order is paid", "reference", ord.Reference, "err", err)
			}
		}
		switch {
		case errors.Is(err, storefront.ErrInvalid):
			why := strings.TrimPrefix(err.Error(), storefront.ErrInvalid.Error()+": ")
			fail(o.rows, strings.ToUpper(why[:1])+why[1:]+".")
		case storefront.OutsideTaken(err):
			already++
		case err != nil:
			start()
			s.fail(w, r, err)
			return
		case fresh:
			imported++
			started = append(started, ord)
		default:
			// Brought in before; one whose run never started starts now.
			already++
			started = append(started, ord)
		}
	}
	slices.SortStableFunc(problems, func(a, b importProblem) int { return a.Row - b.Row })
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "desk.orders_imported", "", map[string]any{"imported": imported, "already": already, "problems": len(problems)})
	}); err != nil {
		start()
		s.fail(w, r, err)
		return
	}
	start()
	writeJSON(w, http.StatusOK, map[string]any{"imported": imported, "already": already, "problems": problems})
}

// csvComma is what separates a file's columns: a comma, or what a
// computer set to another country writes in its place.
func csvComma(raw []byte) rune {
	first, _, _ := bytes.Cut(raw, []byte("\n"))
	for _, c := range []byte{',', ';', '\t'} {
		if bytes.IndexByte(first, c) >= 0 {
			return rune(c)
		}
	}
	return ','
}

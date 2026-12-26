package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Confirm and Confirm and pay (the founder's New order demo, 9 December
// 2026): an order sent to a customer whole to confirm carries two buttons
// wherever the customer sees it. On WhatsApp, inside the 24 hours, they
// are reply buttons under the order's own message (past the 24 hours it
// goes as the template's words, "Reply YES…", with none); in the
// customer's own app and web, the same two under that message, from
// GET /v1/me/chats/{id}/messages (personMessage.Confirm), pressed through
// POST /v1/me/chats/{id}/orders/confirm.
//
// A press is the customer's yes: it is kept in their thread as their own
// message ("Confirm") and taken by confirmYes, the path their typed yes
// takes, with the same checks (the draft still asked, the version sent,
// after the ask) and the same answers (confirmed once; an outdated press
// is held, with the holding reply and staff told). The button names the
// business, the draft and the version sent, signed with the chat token
// key, so it cannot be forged or replayed onto another order: one that
// does not verify, or names another business or another thread's order,
// confirms nothing. Confirm and pay is offered only where the order would
// be paid by its pay link (the business has a page to pay on, and staff
// chose that or nothing): it confirms, then the app opens the link (on
// WhatsApp the confirmation carries it, as it does for any yes).

const orderButtonPrefix = "oc1."

// What an order button does.
const (
	orderConfirm    byte = 'c'
	orderConfirmPay byte = 'p'
	// orderConfirmAt: their yes, collected at a shop the button names
	// (order_drafts_places.go).
	orderConfirmAt byte = 'k'
)

// orderButtonBody is an order button's signed bytes: the action, the
// business, the draft and the version sent; a shop's button
// (orderConfirmAt) has the shop after them.
const orderButtonBody = 1 + 16 + 16 + 4

type orderButton struct {
	Pay     bool
	Tenant  uuid.UUID
	Draft   uuid.UUID
	Version int
	// Place is the shop it is collected from (a shop's button).
	Place *uuid.UUID
}

func orderButtonMAC(key, body []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("taskiem/order-button/v1\x00"))
	m.Write(body)
	return m.Sum(nil)[:16]
}

func signOrderButton(key []byte, b orderButton) string {
	body := make([]byte, 0, orderButtonBody+16)
	act := orderConfirm
	switch {
	case b.Place != nil:
		act = orderConfirmAt
	case b.Pay:
		act = orderConfirmPay
	}
	body = append(body, act)
	body = append(body, b.Tenant[:]...)
	body = append(body, b.Draft[:]...)
	v := uint32(0)
	if b.Version > 0 && b.Version <= math.MaxUint32 {
		v = uint32(b.Version) //nolint:gosec // within uint32, checked above
	}
	body = binary.BigEndian.AppendUint32(body, v)
	if b.Place != nil {
		body = append(body, b.Place[:]...)
	}
	return orderButtonPrefix + base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(orderButtonMAC(key, body))
}

var errBadOrderButton = errors.New("api: not a valid order button")

// parseOrderButton checks a payload's signature and reads it.
func parseOrderButton(key []byte, payload string) (orderButton, error) {
	var b orderButton
	rest, ok := strings.CutPrefix(payload, orderButtonPrefix)
	if !ok || len(key) < 32 || len(payload) > 200 {
		return b, errBadOrderButton
	}
	b64, m64, ok := strings.Cut(rest, ".")
	if !ok {
		return b, errBadOrderButton
	}
	body, err1 := base64.RawURLEncoding.Strict().DecodeString(b64)
	mac, err2 := base64.RawURLEncoding.Strict().DecodeString(m64)
	if err1 != nil || err2 != nil || len(body) < orderButtonBody || len(mac) != 16 || !hmac.Equal(mac, orderButtonMAC(key, body)) {
		return b, errBadOrderButton
	}
	size := orderButtonBody
	switch body[0] {
	case orderConfirm:
	case orderConfirmPay:
		b.Pay = true
	case orderConfirmAt:
		size += 16
		if len(body) == size {
			var place uuid.UUID
			copy(place[:], body[orderButtonBody:])
			b.Place = &place
		}
	default:
		return b, errBadOrderButton
	}
	if len(body) != size {
		return b, errBadOrderButton
	}
	copy(b.Tenant[:], body[1:17])
	copy(b.Draft[:], body[17:33])
	b.Version = int(binary.BigEndian.Uint32(body[33:orderButtonBody]))
	return b, nil
}

// payByLink reports whether an order sent to confirm would be paid by its
// pay link on the customer's yes: the business has a page to pay on, and
// staff chose the link or nothing (yesPay).
func payByLink(payPage bool, b draftBody) bool {
	return payPage && (b.Pay == "" || b.Pay == storefront.ChatPayTransfer)
}

// orderButtons are an order's Confirm (and Confirm and pay, payByLink) for
// the version sent, in the business's language for customers; none when
// the chat cannot sign them.
func (s *Server) orderButtons(l lang.Tag, tenant uuid.UUID, d draftRow, version int, payPage bool) []whatsapp.Button {
	key := s.chatSigner().Key
	if len(key) < 32 {
		return nil
	}
	b := orderButton{Tenant: tenant, Draft: d.id, Version: version}
	out := []whatsapp.Button{{ID: signOrderButton(key, b), Title: tr(l, "customer.order_button_confirm")}}
	if payByLink(payPage, d.body) {
		b.Pay = true
		out = append(out, whatsapp.Button{ID: signOrderButton(key, b), Title: tr(l, "customer.order_button_confirm_pay")})
	}
	return out
}

// withButtons is m's words with buttons, where WhatsApp takes them with
// those words (a body of up to 1,024 characters); else the words alone,
// "Reply YES…" being in them either way.
func withButtons(text string, buttons []whatsapp.Button) []whatsapp.Button {
	if utf8.RuneCountInString(text) > 1024 {
		return nil
	}
	return buttons
}

// yesOutcome is what a customer's yes (typed or pressed) did.
type yesOutcome struct {
	// Taken: it was a yes to an order waiting on one (or a press, which
	// is never read as anything else).
	Taken bool
	// Placed: it confirmed the order; Held: it confirmed nothing, the
	// order is with staff, who are told, and the customer has the holding
	// reply; Already: the order was confirmed before (a second press).
	Placed, Held, Already bool
	// Refused: a press that does not verify, or names another business's
	// or another thread's order.
	Refused bool
	// AskedPlace: their yes named no shop, for a pickup of a business with
	// several pickup places: they were asked which (order_drafts_places.go),
	// the order still waiting on them.
	AskedPlace bool
	d          draftRow
}

// confirmPressed takes a press of an order's Confirm or Confirm and pay
// (payload, a reply's id) in a customer's thread as their yes to that
// order (confirmYes).
func (s *Server) confirmPressed(ctx context.Context, tenant, chat, message uuid.UUID, text, payload string) yesOutcome {
	b, err := parseOrderButton(s.chatSigner().Key, payload)
	if err != nil || b.Tenant != tenant {
		s.Logger.Warn("orders: an order button that does not verify", "tenant", tenant)
		return yesOutcome{Taken: true, Refused: true}
	}
	return s.confirmYes(ctx, tenant, chat, message, text, &b)
}

// orderConfirmView is the person's Confirm and Confirm and pay under a
// business's message that is an order sent to them to confirm, while it
// waits on their yes (the version sent, unchanged): each a signed button
// for POST /v1/me/chats/{id}/orders/confirm.
type orderConfirmView struct {
	DraftID   uuid.UUID `json:"draft_id"`
	Button    string    `json:"button"`
	PayButton string    `json:"pay_button,omitempty"`
	// Places: a pickup order of a business with several pickup places,
	// asked which shop they pick up from (order_drafts_places.go): a
	// button for each shop, their yes collected there. Button then only
	// asks them again.
	Places []orderPlaceButton `json:"places,omitempty"`
}

// orderPlaceButton is a shop to press under an order: its name, address
// and signed button.
type orderPlaceButton struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Address string    `json:"address,omitempty"`
	Button  string    `json:"button"`
}

// markToConfirm gives the business's messages that are an order sent to
// the person to confirm, still waiting on their yes, their buttons
// (orderConfirmView): found by the message's own client id (askOrderDraft's
// "ask:{draft}:{version}"), in the business's copy.
func (s *Server) markToConfirm(ctx context.Context, business uuid.UUID, out []personMessage) {
	key := s.chatSigner().Key
	var ids []uuid.UUID
	for _, m := range out {
		if !m.Mine && m.Kind == "text" {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 || business == uuid.Nil || len(key) < 32 || s.Orders == nil {
		return
	}
	found := map[uuid.UUID]orderConfirmView{}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{business}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT m.id, m.client_id, m.conversation_id FROM customer_messages m WHERE m.tenant_id = $1 AND m.id = ANY ($2)
			AND m.mine AND (m.client_id LIKE 'ask:%' OR m.client_id LIKE 'ask-place:%')`, business, ids)
		if err != nil {
			return err
		}
		type asked struct {
			msg, chat uuid.UUID
			client    string
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (asked, error) {
			var a asked
			return a, r.Scan(&a.msg, &a.client, &a.chat)
		})
		if err != nil || len(list) == 0 {
			return err
		}
		var opts *draftOptions
		var places []draftPlace
		for _, a := range list {
			var draft string
			var sent int
			// The order's own message ("ask:{draft}:{version}"), or the shop
			// asked again ("ask-place:{draft}:{version}:{message}").
			rest, again := strings.CutPrefix(a.client, "ask-place:")
			if !again {
				rest = strings.TrimPrefix(a.client, "ask:")
			}
			if _, err := fmt.Sscanf(strings.ReplaceAll(rest, ":", " "), "%s %d", &draft, &sent); err != nil {
				continue
			}
			d, err := s.draftTx(ctx, tx, business, draft, false)
			if errors.Is(err, errDraftNone) {
				continue
			}
			if err != nil {
				return err
			}
			if d.status != "asked" || !d.body.ToConfirm || d.body.SentVersion != sent+1 || d.changedSinceSent() || len(d.body.Open()) > 0 {
				continue
			}
			if opts == nil {
				o, err := s.draftOptionsTx(ctx, tx, business)
				if err != nil {
					return err
				}
				opts, places = &o, o.allPickup
			}
			b := orderButton{Tenant: business, Draft: d.id, Version: d.body.SentVersion}
			v := orderConfirmView{DraftID: d.id, Button: signOrderButton(key, b)}
			if ask := placeToAsk(d.body, places); len(ask) > 0 {
				// Which shop: a button for each.
				for _, p := range ask {
					id := p.ID
					v.Places = append(v.Places, orderPlaceButton{ID: p.ID, Name: p.Name, Address: p.Address,
						Button: signOrderButton(key, orderButton{Tenant: business, Draft: d.id, Version: d.body.SentVersion, Place: &id})})
				}
			} else if again {
				// Asked again, and the shop since chosen: nothing here.
				continue
			} else if payByLink(opts.PayPage, d.body) {
				b.Pay = true
				v.PayButton = signOrderButton(key, b)
			}
			found[a.msg] = v
		}
		return nil
	})
	if err != nil {
		s.warn("orders: which messages wait on the person's yes", "err", err)
		return
	}
	for i := range out {
		if v, ok := found[out[i].ID]; ok {
			out[i].Confirm = &v
		}
	}
}

// personConfirmOrder is POST /v1/me/chats/{id}/orders/confirm {button,
// client_id}: the person presses Confirm or Confirm and pay under an order
// the business sent them to confirm. Their press is kept as their own
// message ("Confirm"), then taken as their yes (confirmYes): status
// confirmed (with the order's reference, and for Confirm and pay its pay
// link to open), already (confirmed before: a second press), held (changed
// since it was sent, or it cannot be placed now: the business has it, and
// they are answered in the chat), or 400 for a button that does not
// verify or is not for this chat.
func (s *Server) personConfirmOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var in struct {
		Button   string `json:"button"`
		ClientID string `json:"client_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(in.ClientID) > 80 {
		writeErr(w, http.StatusBadRequest, "client_id is up to 80 characters")
		return
	}
	chatID := chi.URLParam(r, "id")
	var c personChat
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		c, err = personChatTx(ctx, tx, person, chatID)
		return err
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	b, err := parseOrderButton(s.chatSigner().Key, in.Button)
	if err != nil || b.Tenant != c.Business || s.Orders == nil {
		writeErr(w, http.StatusBadRequest, "this button is not for this chat")
		return
	}
	words := "Confirm"
	if b.Pay {
		words = "Confirm and pay"
	}
	if b.Place != nil {
		// A shop's button: their message is the shop's name.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.Business}, func(tx pgx.Tx) error {
			places, err := pickupPlacesOfTx(ctx, tx, c.Business)
			if p, ok := placeByID(*b.Place, places); ok {
				words = p.Name
			}
			return err
		}); err != nil {
			s.personFail(w, r, err)
			return
		}
	}
	m, _, err := s.personSend(ctx, person, chatID, words, in.ClientID, nil, nil, nil)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var thread uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.Business}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT conversation_id FROM customer_messages WHERE tenant_id = $1 AND id = $2`, c.Business, m.ID).Scan(&thread)
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	got := s.confirmYes(ctx, c.Business, thread, m.ID, words, &b)
	out := map[string]any{"message": m}
	switch {
	case got.Refused:
		writeErr(w, http.StatusBadRequest, "this button is not for this chat")
		return
	case got.AskedPlace:
		// Confirm, with several shops to pick up from: asked which, in
		// the chat (the message's confirm.places).
		out["status"] = "choose_place"
	case got.Placed, got.Already:
		out["status"] = map[bool]string{true: "confirmed", false: "already"}[got.Placed]
		out["reference"] = got.d.reference
		if b.Pay && got.d.body.Pay == storefront.ChatPayTransfer && got.d.reference != "" {
			if link, err := s.chatPayLink(ctx, c.Business, got.d.reference); err == nil && link != "" {
				out["url"] = link
			}
		}
	default:
		out["status"] = "held"
	}
	writeJSON(w, http.StatusOK, out)
}

// chatPayLink is a chat order's status page, where it is paid ("" when
// the business has no page).
func (s *Server) chatPayLink(ctx context.Context, tenant uuid.UUID, reference string) (string, error) {
	var link string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		ord, err := s.Orders.GetOrder(ctx, tx, tenant, reference)
		if err != nil {
			return err
		}
		link, err = s.Orders.ChatStatusLink(ctx, tx, tenant, ord)
		return err
	})
	return link, err
}

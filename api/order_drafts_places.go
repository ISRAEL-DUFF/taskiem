package api

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Where a chat order is collected (docs/spec/busy-day.md, phase 7): a
// business with two or more places customers may collect from asks the
// customer which one, as its page and app do. An order sent to the
// customer whole to confirm (askOrderDraft) asks "Which shop will you pick
// up from?" under it, with the shops numbered, and on WhatsApp (up to
// three) and in the app a button for each: a press of one, or the shop's
// number or name typed, is their yes to the order, collected there
// (confirmYes). Their plain yes, or Confirm, with no shop said is asked
// the question again; nothing is placed until they choose. Staff
// confirming it choose the shop (pickup_place_id, on the order or as they
// confirm), refused without one. With one pickup place the order goes
// there without asking; with none, to the main place. A delivery goes to
// the place serving its area (taskiem_route_place), never asked.

// draftPlace is one of the business's places customers may collect from.
type draftPlace struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Address string    `json:"address,omitempty"`
}

// maxPlacesShown is the most shops a question lists (each is still
// matched by its name typed).
const maxPlacesShown = 10

// maxPlaceButtons is the most reply buttons WhatsApp shows under words.
const maxPlaceButtons = 3

// pickupPlacesOfTx is where the business's orders are collected: its live
// pickup places in its order (the main place first), or, with none, its
// main place, where that has an address to tell the customer.
func pickupPlacesOfTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]draftPlace, error) {
	rows, err := tx.Query(ctx, `SELECT id, name, address FROM taskiem_my_places_shown($1) WHERE collect AND id <> $2`, tenant, uuid.Nil)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (draftPlace, error) {
		var p draftPlace
		return p, r.Scan(&p.ID, &p.Name, &p.Address)
	})
	if err != nil || len(list) == 1 && list[0].Address == "" {
		return nil, err
	}
	return list, nil
}

// errChoosePlace is a pickup order of a business with several pickup
// places confirmed with none chosen.
var errChoosePlace = badDraft("choose the shop they pick it up from (pickup_place_id): you have more than one")

// errPlaceGone is a pickup place that is not one of the business's live
// pickup places.
var errPlaceGone = badDraft("that shop does not take pickups now; choose one of your pickup places")

func placeByID(id uuid.UUID, places []draftPlace) (draftPlace, bool) {
	for _, p := range places {
		if p.ID == id {
			return p, true
		}
	}
	return draftPlace{}, false
}

// pickupPlaceFor is where a draft is collected: for a pickup, the place
// chosen on it (still a live pickup place), else the business's only
// one; nil for a delivery, or a business that said no address (the main
// place takes it). errChoosePlace when the business has several and none
// of them is chosen.
func pickupPlaceFor(b draftBody, places []draftPlace) (*draftPlace, error) {
	if b.Fulfilment != "pickup" || len(places) == 0 {
		return nil, nil
	}
	if b.PickupPlace != nil {
		if p, ok := placeByID(*b.PickupPlace, places); ok {
			return &p, nil
		}
	}
	if len(places) == 1 {
		return &places[0], nil
	}
	return nil, errChoosePlace
}

// placeToAsk are the shops to ask a customer to choose from: the
// business's pickup places, when the draft is a pickup with none (live)
// chosen and there are several; else none.
func placeToAsk(b draftBody, places []draftPlace) []draftPlace {
	if _, err := pickupPlaceFor(b, places); err != nil {
		return places
	}
	return nil
}

// setPlace puts a place on a draft (nil takes it off).
func (b *draftBody) setPlace(p *draftPlace) {
	if p == nil {
		b.PickupPlace, b.PickupPlaceName, b.PickupPlaceAddress = nil, "", ""
		return
	}
	id := p.ID
	b.PickupPlace, b.PickupPlaceName, b.PickupPlaceAddress = &id, p.Name, p.Address
}

// pickupLabel is the shop a pickup is collected from, as a customer reads
// it: its name and address.
func (b draftBody) pickupLabel() string {
	if b.PickupPlaceAddress == "" {
		return b.PickupPlaceName
	}
	return b.PickupPlaceName + ", " + b.PickupPlaceAddress
}

// draftPlaceChange sets or takes off the shop a pickup is collected from
// (details, pickup_place_id): one of the business's live pickup places,
// on a pickup order.
func draftPlaceChange(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b *draftBody, c draftChange) error {
	if c.Op != "details" || c.PickupPlaceID == nil {
		return nil
	}
	if strings.TrimSpace(*c.PickupPlaceID) == "" {
		b.setPlace(nil)
		return nil
	}
	p, err := pickupPlaceNamed(ctx, tx, tenant, *b, *c.PickupPlaceID)
	if err != nil {
		return err
	}
	b.setPlace(&p)
	return nil
}

// pickupPlaceNamed is the business's live pickup place by its id, for a
// pickup draft.
func pickupPlaceNamed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b draftBody, idText string) (draftPlace, error) {
	if b.Fulfilment != "pickup" {
		return draftPlace{}, badDraft("a shop to pick up from is for an order they pick up")
	}
	id, err := uuid.Parse(strings.TrimSpace(idText))
	if err != nil {
		return draftPlace{}, errPlaceGone
	}
	places, err := pickupPlacesOfTx(ctx, tx, tenant)
	if err != nil {
		return draftPlace{}, err
	}
	p, ok := placeByID(id, places)
	if !ok {
		return draftPlace{}, errPlaceGone
	}
	return p, nil
}

// placeAnswer is the shop a customer's message names, as an answer to
// "Which shop will you pick up from?": its number as listed ("2", "no.
// 2"), or its name ("Lekki", "Lekki shop please"); nil when it names none,
// or more than one.
func placeAnswer(text string, places []draftPlace) *draftPlace {
	t := lang.Fold(text)
	if t == "" || len([]rune(t)) > 80 || len(places) == 0 {
		return nil
	}
	num := t
	for _, p := range []string{"number ", "no. ", "no ", "#", "shop ", "option "} {
		num = strings.TrimPrefix(num, p)
	}
	if n, err := strconv.Atoi(strings.TrimSpace(num)); err == nil {
		if n >= 1 && n <= len(places) && n <= maxPlacesShown {
			return &places[n-1]
		}
		return nil
	}
	padded := " " + strings.Join(strings.FieldsFunc(t, notWordRune), " ") + " "
	var exact, within []int
	for i, p := range places {
		name := strings.Join(strings.FieldsFunc(lang.Fold(p.Name), notWordRune), " ")
		if name == "" {
			continue
		}
		switch {
		case padded == " "+name+" ":
			exact = append(exact, i)
		case strings.Contains(padded, " "+name+" "):
			within = append(within, i)
		}
	}
	switch {
	case len(exact) == 1:
		return &places[exact[0]]
	case len(exact) == 0 && len(within) == 1:
		return &places[within[0]]
	}
	return nil
}

func notWordRune(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r <= 127
}

// placeQuestion is "Which shop will you pick up from?" with the shops
// numbered, each with its address, in the business's language for
// customers.
func placeQuestion(l lang.Tag, places []draftPlace) string {
	var b strings.Builder
	b.WriteString(tr(l, "customer.order_pickup_which"))
	for i, p := range places {
		if i == maxPlacesShown {
			break
		}
		fmt.Fprintf(&b, "\n%d. %s", i+1, p.Name)
		if p.Address != "" {
			b.WriteString(", " + p.Address)
		}
	}
	return b.String()
}

// placeButtons are a button for each shop to choose (signed, as Confirm
// is: order_buttons.go), each the customer's yes to the order at the
// version sent, collected there; none past what WhatsApp shows under
// words (the shops are then answered by their number), or when the chat
// cannot sign them.
func (s *Server) placeButtons(tenant uuid.UUID, d draftRow, version int, places []draftPlace) []whatsapp.Button {
	key := s.chatSigner().Key
	if len(key) < 32 || len(places) > maxPlaceButtons {
		return nil
	}
	out := make([]whatsapp.Button, 0, len(places))
	for _, p := range places {
		id := p.ID
		out = append(out, whatsapp.Button{ID: signOrderButton(key, orderButton{Tenant: tenant, Draft: d.id, Version: version, Place: &id}), Title: buttonTitle(p.Name)})
	}
	return out
}

// buttonTitle is a shop's name as a button shows it: up to 20 characters.
func buttonTitle(name string) string {
	r := []rune(strings.TrimSpace(name))
	if len(r) > 20 {
		return strings.TrimSpace(string(r[:19])) + "…"
	}
	return string(r)
}

// askPlaceClient is the client id of "Which shop will you pick up from?"
// asked again after a yes that named no shop: for the version sent (as
// the order's own message, "ask:{draft}:{version}"), and the message it
// answers (its id's last 12 characters: a client id is up to 80), so each
// is sent once.
func askPlaceClient(d draftRow, message uuid.UUID) string {
	m := message.String()
	return fmt.Sprintf("ask-place:%s:%d:%s", d.id, d.body.SentVersion-1, m[len(m)-12:])
}

// askPlaceAgain asks a customer who said yes, with no shop, which shop
// they will pick up from: the question, with a button for each shop (up
// to three on WhatsApp; in the app, under the message), and how to answer.
func (s *Server) askPlaceAgain(ctx context.Context, tenant, chat, message uuid.UUID, d draftRow, places []draftPlace) {
	l := s.Orders.CustomerLanguage(ctx, tenant)
	text := placeQuestion(l, places) + "\n\n" + tr(l, "customer.order_pickup_reply")
	buttons := s.placeButtons(tenant, d, d.body.SentVersion, places)
	if _, _, err := s.sendCustomer(context.WithoutCancel(ctx), tenant, chat.String(), customerSend{Text: text, ClientID: askPlaceClient(d, message),
		SenderID: "system:orders", Buttons: buttons}); err != nil {
		s.Logger.Warn("orders: asking which shop a customer picks up from", "tenant", tenant, "err", err)
	}
}

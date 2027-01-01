package dispatch

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Riders by voice (docs/spec/voice.md §9.3, §33; V6). A rider's step said
// by voice goes the way their tap goes (press), at once (D12): the
// customer is told as when they tap it, and the business's card and order
// say it was said by voice, with the words (delivery_said). Two words have
// no step: "on my way" before pickup tells the business it is on the way
// to be picked up, and "customer not home" tells the customer, who could
// not be reached, to call the rider, and the business; the delivery stays
// at the door. Cash said is recorded when it is what is due (the rider's
// Cash received); a different figure is asked, or, said to be short,
// told to the business and nothing recorded. Nothing said by voice is
// undone by the rider: "Wrong one?" tells the business, which puts it
// right.

// Words with no step.
const (
	// Coming: on the way to pick up (before Picked up).
	Coming = "on_my_way"
	// NotHome: at the door, and the customer could not be reached.
	NotHome = "not_home"
	// Short: less cash than is due was collected: told, not recorded.
	Short = "short"
)

// Alerts raised to the owner by what a rider said.
const (
	AlertNotHome = "dispatch.not_home"
	AlertWrong   = "dispatch.said_wrong"
	AlertShort   = "dispatch.cash_short"
)

// Said is a step said by voice: the words, who said it (the rider's name
// as the business knows them when empty), the rider's own command (in
// their business, on their own microphone), where it was said (app, web,
// whatsapp, telegram) and the seconds a voice note counts in the
// business's allowance.
type Said struct {
	Words     string
	By        string
	CommandID *uuid.UUID
	Channel   string
	Seconds   int
}

// SayIn is a rider's word for a delivery: the action (a step, Coming or
// NotHome), the cash said (0: none) and whether it was said to be short;
// AskCash: Delivered with no cash said, on an order paid at the door, is
// asked (CashDiffers) rather than refused. Said is how it was said.
type SayIn struct {
	Action   string
	CashKobo int64
	Short    bool
	AskCash  bool
	Said     Said
	// carried: a word of a dispatch company's rider carried to the
	// business's delivery behind the company's own (phase 5): it takes no
	// step there, short told whatever the figure.
	carried bool
}

// SayOut is what a rider's word came to: the delivery (Moved when a step
// was taken now), Step what was done (the step, Cash for cash with
// Delivered, Coming, NotHome or Short; "" when nothing new), Told the
// customer's first name when they were told, Business the business's
// name, DueKobo what is due at the door, OnWayAt when the customer was
// told it is on its way (said "on my way" after pickup), and SaidID the
// line kept for it.
type SayOut struct {
	Tap
	Action   string
	Step     string
	Told     string
	Business string
	DueKobo  int64
	OnWayAt  *time.Time
	SaidID   uuid.UUID
	// CashKobo is the cash said.
	CashKobo int64
	// Again: NotHome said again within the ten minutes: Told was told
	// already, and nothing new was sent.
	Again bool
	// NotTold: the customer's message could not go (refused by the sender):
	// Told is who was to be told.
	NotTold bool
}

// toldKey carries where a message to the customer that could not go is
// noted (tellCustomer), while a rider's word is taken.
type toldKey struct{}

// watchTold is ctx with a place to note it.
func watchTold(ctx context.Context) (context.Context, *atomic.Bool) {
	miss := &atomic.Bool{}
	return context.WithValue(ctx, toldKey{}, miss), miss
}

// CashDiffers is cash said that is not what is due (SaidKobo 0: none was
// said): asked, nothing recorded.
type CashDiffers struct {
	Reference         string
	DueKobo, SaidKobo int64
}

func (e *CashDiffers) Error() string {
	return fmt.Sprintf("dispatch: %s: %s said, %s is due", e.Reference, storefront.FormatNaira(e.SaidKobo), storefront.FormatNaira(e.DueKobo))
}

// SaidLine is a step said by voice, as the business's order shows it: the
// words, when, the step, who, who was told ("" when nobody), where, and
// whether the rider said it was the wrong one. CommandID names the rider's own command, kept in their
// business: never shown to the business, whose order cannot play another
// business's recording.
type SaidLine struct {
	ID       uuid.UUID  `json:"id"`
	Words    string     `json:"words"`
	At       time.Time  `json:"at"`
	Step     string     `json:"step"`
	By       string     `json:"by"`
	Told     string     `json:"told"`
	Channel  string     `json:"channel"`
	WrongAt  *time.Time `json:"wrong_at,omitempty"`
	Playable bool       `json:"playable"`
}

// StepWords is a step said, in a few words.
func StepWords(step string) string {
	switch step {
	case Accept:
		return "I'll take it"
	case Cant:
		return "can't"
	case PickedUp:
		return "picked up"
	case Coming:
		return "on my way"
	case Arrived:
		return "at the door"
	case NotHome:
		return "customer not home"
	case Delivered:
		return "delivered"
	case Cash:
		return "delivered, cash received"
	case Short:
		return "cash short"
	}
	return step
}

// RiderSay is RiderStep for a word said by voice (or any word with no
// tap): in the rider's business, on their order.
func (d *Dispatch) RiderSay(ctx context.Context, rider uuid.UUID, orderRef string, in SayIn) (SayOut, links.DeliveryRef, error) {
	var out SayOut
	var ref links.DeliveryRef
	var after []func() error
	ctx, miss := watchTold(ctx)
	err := d.tx(ctx, rider, func(tx pgx.Tx) error {
		var err error
		out, ref, after, err = d.riderSayTx(ctx, tx, rider, orderRef, in, member{})
		return err
	})
	if err != nil {
		return out, ref, err
	}
	err = run(after)
	out.NotTold = miss.Load()
	return out, ref, err
}

// riderSayTx is riderStepTx for any word: the business's side through the
// door, then the rider's order (a step) or card (a word with no step).
func (d *Dispatch) riderSayTx(ctx context.Context, tx pgx.Tx, rider uuid.UUID, orderRef string, in SayIn, m member) (SayOut, links.DeliveryRef, []func() error, error) {
	var out SayOut
	ref, err := links.DeliveryOfTx(ctx, tx, orderRef)
	if err != nil {
		return out, ref, nil, err
	}
	pair := uuid.Must(uuid.NewV7())
	if _, err := links.EnterTx(ctx, tx, ref.Link, "link.delivery."+in.Action, nil, linkActor); err != nil {
		return out, ref, nil, err
	}
	x, err := scanDelivery(tx.QueryRow(ctx, `SELECT `+deliveryCols+` FROM deliveries d JOIN storefront_orders o ON o.id = d.order_id
		WHERE d.tenant_id = $1 AND d.id = $2 FOR UPDATE OF d`, ref.Business, ref.DeliveryID))
	if err != nil {
		return out, ref, nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE riders SET not_answering_since = NULL, missed = 0 WHERE id = $1 AND not_answering_since IS NOT NULL`, x.RiderID); err != nil {
		return out, ref, nil, err
	}
	ord, err := d.Orders.GetOrder(ctx, tx, ref.Business, x.Reference)
	if err != nil {
		return out, ref, nil, err
	}
	opt := &pressOpt{pair: pair, member: m.name, memberPhone: m.phone}
	if in.Said.Channel != "" {
		s := in.Said
		opt.said = &s
	}
	out, after, err := d.sayTx(ctx, tx, ref.Business, x, ord, in, opt)
	if err != nil {
		return out, ref, nil, err
	}
	if back := links.ReturnTx(ctx, tx, rider); back != nil {
		return out, ref, nil, back
	}
	switch {
	case out.Moved:
		if err := links.DeliveryStepTx(ctx, tx, d.Vault, rider, ref.OrderID, stageOf(out.Action), pair, true); err != nil {
			return out, ref, nil, err
		}
		if m.name == "" {
			more, err := d.followInnerTx(ctx, tx, rider, ref.OrderID, out.Action)
			if err != nil {
				return out, ref, nil, err
			}
			after = append(after, more...)
		}
	case out.Step == Coming || out.Step == NotHome || out.Step == Short:
		// A word with no step: the rider's side of the card.
		if err := links.CardTx(ctx, tx, rider, ref.Link, pair, true, links.DocCard{Doc: links.DocDelivery, Event: out.Step, Reference: ref.Reference,
			ID: ref.OrderID.String()}); err != nil {
			return out, ref, nil, err
		}
	}
	return out, ref, after, nil
}

// PressSaid is Press for a rider's word said by voice on WhatsApp or
// Telegram (or any word with no tap), in the business.
func (d *Dispatch) PressSaid(ctx context.Context, tenant, delivery uuid.UUID, in SayIn) (SayOut, error) {
	var out SayOut
	var after []func() error
	ctx, miss := watchTold(ctx)
	err := d.tx(ctx, tenant, func(tx pgx.Tx) error {
		x, err := scanDelivery(tx.QueryRow(ctx, `SELECT `+deliveryCols+` FROM deliveries d JOIN storefront_orders o ON o.id = d.order_id
			WHERE d.tenant_id = $1 AND d.id = $2 FOR UPDATE OF d`, tenant, delivery))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE riders SET not_answering_since = NULL, missed = 0 WHERE id = $1 AND not_answering_since IS NOT NULL`, x.RiderID); err != nil {
			return err
		}
		ord, err := d.Orders.GetOrder(ctx, tx, tenant, x.Reference)
		if err != nil {
			return err
		}
		var opt *pressOpt
		if in.Said.Channel != "" {
			s := in.Said
			opt = &pressOpt{said: &s}
		}
		out, after, err = d.sayTx(ctx, tx, tenant, x, ord, in, opt)
		return err
	})
	if err != nil {
		return out, err
	}
	err = run(after)
	out.NotTold = miss.Load()
	return out, err
}

// sayTx takes a rider's word on a delivery of the business in tx (its
// scope): a step through press, as the tap; Coming and NotHome without
// one; cash said against what is due.
func (d *Dispatch) sayTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Delivery, ord storefront.Order, in SayIn, opt *pressOpt) (SayOut, []func() error, error) {
	out := SayOut{Tap: Tap{Delivery: x}, Action: in.Action, CashKobo: in.CashKobo}
	if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&out.Business); err != nil {
		return out, nil, err
	}
	r, err := d.Riders.GetTx(ctx, tx, tenant, x.RiderID)
	if err != nil {
		return out, nil, err
	}
	x.Rider, x.RiderPhone = r.Name, r.Phone
	out.Delivery = x
	who, phone := firstName(r.Name), r.Phone
	if opt != nil && opt.member != "" {
		who, phone = firstName(opt.member)+" from "+r.Name, opt.memberPhone
	}
	unpaid := ord.Payment == "on_delivery" && ord.PaidAt == nil
	if unpaid {
		out.DueKobo = ord.DoorKobo()
	}
	atDoor := x.Status == "arrived" || x.Status == "picked_up"
	var said *Said
	if opt != nil {
		said = opt.said
	}
	keep := func(step, toldWho string) error {
		if said == nil {
			return nil
		}
		id, err := d.keepSaidTx(ctx, tx, tenant, x, step, toldWho, *said)
		out.SaidID = id
		return err
	}
	told := firstName(ord.Customer.Name)
	// A dispatch company's delivery (phase 5): the order is a business's
	// delivery order in the company. Its customer is the business's, told
	// by the business: a word with no step is carried to the business's
	// delivery as a step is (press, riderStepTx), so the business and its
	// customer are told.
	inner, err := innerOrderTx(ctx, tx, ord)
	if err != nil {
		return out, nil, err
	}
	carry := !opt.own() && inner && !in.carried
	var after []func() error
	carried := func(action string) (SayOut, error) {
		cin := SayIn{Action: action, CashKobo: in.CashKobo, Short: in.Short, carried: true}
		if said != nil {
			cs := *said
			cs.By, cs.CommandID, cs.Seconds = r.Name, nil, 0
			cin.Said = cs
		}
		got, _, more, err := d.riderSayTx(ctx, tx, tenant, ord.ID.String(), cin, member{name: r.Name, phone: r.Phone})
		if err != nil {
			if back := links.ReturnTx(ctx, tx, tenant); back != nil {
				return got, back
			}
			var cd *CashDiffers
			if errors.Is(err, ErrMove) || errors.Is(err, links.ErrNotFound) || errors.As(err, &cd) {
				return got, nil // not where the word fits on the business's side: left alone
			}
			return got, err
		}
		after = append(after, more...)
		return got, nil
	}
	customerTold := told
	if inner {
		customerTold = ""
	}
	switch {
	case carry && in.Short && in.CashKobo > 0 && x.Status != "delivered":
		// The cash is the business's, collected for it: short is told to
		// the business behind the company, and the company.
		if !atDoor {
			return out, nil, fmt.Errorf("%w: %s is not at the door with you", ErrMove, ord.Reference)
		}
		got, err := carried(Delivered)
		if err != nil {
			return out, nil, err
		}
		if got.Step != Short {
			return out, nil, fmt.Errorf("%w: %s has no cash to collect at the door", ErrMove, ord.Reference)
		}
		out.DueKobo = got.DueKobo
		if err := keep(Short, got.Business); err != nil {
			return out, nil, err
		}
		if err := d.wordCards(ctx, tx, tenant, x, Short, opt); err != nil {
			return out, nil, err
		}
		out.Step = Short
		return out, after, audit(ctx, tx, tenant, "dispatch.cash_short", ord.Reference, map[string]any{"rider": x.RiderID, "said_kobo": in.CashKobo})
	case in.CashKobo > 0 || in.Short:
		if x.Status == "delivered" {
			out.Told = told
			return out, nil, nil
		}
		if !unpaid {
			return out, nil, fmt.Errorf("%w: %s is paid already: there is no cash to collect", ErrMove, ord.Reference)
		}
		if !atDoor {
			return out, nil, fmt.Errorf("%w: %s is not at the door with you", ErrMove, ord.Reference)
		}
		if in.Short && (in.CashKobo != out.DueKobo || in.carried) {
			// Less than is due: the business is told, nothing recorded.
			body := fmt.Sprintf("%s said they collected %s of the %s due at the door. Nothing was recorded: call them, then record the cash.",
				firstName(who), storefront.FormatNaira(in.CashKobo), storefront.FormatNaira(out.DueKobo))
			if in.CashKobo == 0 {
				body = fmt.Sprintf("%s said the cash at the door was short of the %s due. Nothing was recorded: call them, then record the cash.",
					firstName(who), storefront.FormatNaira(out.DueKobo))
			}
			if _, err := alerts.Notify(ctx, tx, tenant, alerts.Alert{Kind: AlertShort, Dedup: x.ID.String() + ":" + fmt.Sprint(in.CashKobo),
				Title: fmt.Sprintf("%s: cash short for %s", x.Rider, x.Reference), Body: body,
				Link: "/storefront/orders/" + x.Reference, Detail: map[string]any{"reference": x.Reference, "said_kobo": in.CashKobo, "due_kobo": out.DueKobo}}); err != nil {
				return out, nil, err
			}
			if err := keep(Short, out.Business); err != nil {
				return out, nil, err
			}
			if err := d.wordCards(ctx, tx, tenant, x, Short, opt); err != nil {
				return out, nil, err
			}
			out.Step = Short
			return out, nil, audit(ctx, tx, tenant, "dispatch.cash_short", ord.Reference, map[string]any{"rider": x.RiderID, "said_kobo": in.CashKobo})
		}
		if in.CashKobo != out.DueKobo {
			return out, nil, &CashDiffers{Reference: ord.Reference, DueKobo: out.DueKobo, SaidKobo: in.CashKobo}
		}
		out.Action = Cash
	case in.Action == Delivered && unpaid && in.AskCash && atDoor && x.PaidHow != "cash":
		return out, nil, &CashDiffers{Reference: ord.Reference, DueKobo: out.DueKobo}
	}
	switch out.Action {
	case Coming:
		switch x.Status {
		case "accepted":
			if err := keep(Coming, out.Business); err != nil {
				return out, nil, err
			}
			if err := d.wordCards(ctx, tx, tenant, x, Coming, opt); err != nil {
				return out, nil, err
			}
			out.Step = Coming
			if carry {
				if _, err := carried(Coming); err != nil {
					return out, nil, err
				}
			}
			return out, after, audit(ctx, tx, tenant, "dispatch.coming", ord.Reference, map[string]any{"rider": x.RiderID})
		case "picked_up", "arrived", "delivered":
			// On its way already: nothing new is sent.
			out.OnWayAt, out.Told = x.PickedUpAt, told
			if out.OnWayAt == nil {
				out.OnWayAt = x.ArrivedAt
			}
			return out, nil, nil
		}
		return out, nil, fmt.Errorf("%w: %s is not yours to pick up", ErrMove, ord.Reference)
	case NotHome:
		if !atDoor {
			if x.Status == "delivered" {
				return out, nil, fmt.Errorf("%w: %s is delivered already", ErrMove, ord.Reference)
			}
			return out, nil, fmt.Errorf("%w: %s is not at the door with you", ErrMove, ord.Reference)
		}
		toldWho := out.Business
		if customerTold != "" {
			toldWho = customerTold + " and " + out.Business
		}
		// Once every ten minutes at most, to the customer and the owner.
		seq := fmt.Sprint(d.now().Unix() / 600)
		fresh, err := alerts.Notify(ctx, tx, tenant, alerts.Alert{Kind: AlertNotHome, Dedup: x.ID.String() + ":" + seq,
			Title: fmt.Sprintf("%s is at the door with %s and can't reach the customer", x.Rider, x.Reference),
			Body:  "The customer was told to call them on " + phone + ". Call the customer, or take the order back: release " + x.Reference,
			Link:  "/storefront/orders/" + x.Reference, Detail: map[string]any{"reference": x.Reference}})
		if err != nil {
			return out, nil, err
		}
		if out.Again = !fresh; out.Again {
			toldWho = ""
		}
		if err := keep(NotHome, toldWho); err != nil {
			return out, nil, err
		}
		if err := d.wordCards(ctx, tx, tenant, x, NotHome, opt); err != nil {
			return out, nil, err
		}
		out.Step, out.Told = NotHome, told
		if !inner {
			after = append(after, func() error {
				return d.tellCustomer(ctx, tenant, ord, "customer.delivery_not_home", "not-home-"+seq, "rider", who, "phone", phone)
			})
		} else if carry {
			if _, err := carried(NotHome); err != nil {
				return out, nil, err
			}
		}
		return out, after, audit(ctx, tx, tenant, "dispatch.not_home", ord.Reference, map[string]any{"rider": x.RiderID})
	}
	t, pressed, err := d.press(ctx, tx, tenant, x, ord, out.Action, opt)
	if err != nil {
		return out, nil, err
	}
	after = append(after, pressed...)
	t.Delivery.Rider, t.Delivery.RiderPhone = x.Rider, x.RiderPhone
	out.Tap = t
	if !t.Moved {
		return out, after, nil
	}
	out.Step = out.Action
	toldWho := out.Business
	switch out.Action {
	case PickedUp, Arrived, Delivered, Cash:
		out.Told, toldWho = told, customerTold
	}
	if err := keep(out.Action, toldWho); err != nil {
		return out, nil, err
	}
	return out, after, nil
}

// wordCards writes the cards of a word with no step on a linked rider's
// delivery: the business's, named as said by voice, and, for a word that
// did not come from the rider's own business, theirs through the door.
func (d *Dispatch) wordCards(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Delivery, stage string, opt *pressOpt) error {
	if x.LinkOrderID == nil || d.Vault == nil {
		return nil
	}
	r, err := d.Riders.GetTx(ctx, tx, tenant, x.RiderID)
	if err != nil || r.LinkID == nil {
		return err
	}
	pair := uuid.Must(uuid.NewV7())
	if opt.own() {
		pair = opt.pair
	}
	cx := x
	cx.Rider = r.Name
	if opt != nil && opt.member != "" {
		cx.Rider = opt.member + " (" + r.Name + ")"
	}
	if opt != nil && opt.said != nil {
		cx.Rider += " · said by voice"
	}
	if err := d.ourCard(ctx, tx, tenant, *r.LinkID, pair, cx, stage, false); err != nil {
		return err
	}
	if opt.own() {
		return nil // the rider's business writes its own side
	}
	if _, err := links.EnterTx(ctx, tx, *r.LinkID, "link.delivery."+stage, nil, linkActor); err != nil {
		if back := links.ReturnTx(ctx, tx, tenant); back != nil {
			return back
		}
		var off *links.OtherOffError
		if errors.As(err, &off) || errors.Is(err, links.ErrNotFound) {
			return nil
		}
		return err
	}
	rider, err := scopeTx(ctx, tx, tenant)
	if err == nil {
		err = links.CardTx(ctx, tx, rider, *r.LinkID, pair, true, links.DocCard{Doc: links.DocDelivery, Event: stage, Reference: x.Reference, ID: x.LinkOrderID.String()})
	}
	if back := links.ReturnTx(ctx, tx, tenant); back != nil {
		return back
	}
	return err
}

// keepSaidTx keeps a step said by voice on the business's delivery, its
// words sealed.
func (d *Dispatch) keepSaidTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Delivery, step, told string, s Said) (uuid.UUID, error) {
	id := uuid.Must(uuid.NewV7())
	var words any
	if s.Words != "" && d.Vault != nil {
		env, err := d.Vault.SealTx(ctx, tx, tenant, "other", s.Words)
		if err != nil {
			return id, err
		}
		words = env
	}
	by := s.By
	if by == "" {
		by = x.Rider
	}
	if by == "" {
		r, err := d.Riders.GetTx(ctx, tx, tenant, x.RiderID)
		if err != nil {
			return id, err
		}
		by = r.Name
	}
	_, err := tx.Exec(ctx, `INSERT INTO delivery_said (id, tenant_id, delivery_id, rider_id, step, words, by_name, command_id, channel, seconds, told)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, id, tenant, x.ID, x.RiderID, step, words, by, s.CommandID, s.Channel, min(max(s.Seconds, 0), 600), told)
	return id, err
}

// Heard counts a voice note from a rider that fitted nothing in the
// business's voice allowance.
func (d *Dispatch) Heard(ctx context.Context, tenant uuid.UUID, channel string, seconds int) error {
	return d.tx(ctx, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO delivery_said (id, tenant_id, step, channel, seconds) VALUES ($1, $2, 'heard', $3, $4)`,
			uuid.Must(uuid.NewV7()), tenant, channel, min(max(seconds, 0), 600))
		return err
	})
}

// SaidTx is what was said by voice on each of the deliveries, oldest
// first.
func (d *Dispatch) SaidTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, deliveries []uuid.UUID) (map[uuid.UUID][]SaidLine, error) {
	out := map[uuid.UUID][]SaidLine{}
	if len(deliveries) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT id, delivery_id, words, said_at, step, by_name, told, channel, wrong_at FROM delivery_said
		WHERE tenant_id = $1 AND delivery_id = ANY ($2) ORDER BY said_at, id`, tenant, deliveries)
	if err != nil {
		return nil, err
	}
	type row struct {
		line     SaidLine
		delivery uuid.UUID
		words    map[string]any
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.line.ID, &x.delivery, &x.words, &x.line.At, &x.line.Step, &x.line.By, &x.line.Told, &x.line.Channel, &x.line.WrongAt)
	})
	if err != nil {
		return nil, err
	}
	for _, x := range list {
		if x.words != nil && d.Vault != nil {
			w, err := d.Vault.OpenTx(ctx, tx, tenant, x.words)
			switch {
			case errors.Is(err, pii.ErrErased):
				x.line.Words = pii.Erased
			case err != nil:
				return nil, err
			default:
				x.line.Words, _ = w.(string)
			}
		}
		out[x.delivery] = append(out[x.delivery], x.line)
	}
	return out, nil
}

// Said is SaidTx in its own transaction.
func (d *Dispatch) Said(ctx context.Context, tenant uuid.UUID, deliveries []uuid.UUID) (map[uuid.UUID][]SaidLine, error) {
	var out map[uuid.UUID][]SaidLine
	err := d.tx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		out, err = d.SaidTx(ctx, tx, tenant, deliveries)
		return err
	})
	return out, err
}

// LastSaid is the latest step said by voice on any of a rider's
// deliveries of the business within the last while and not said to be
// wrong yet: what WRONG puts right. ok false when there is none.
func (d *Dispatch) LastSaid(ctx context.Context, tenant uuid.UUID, deliveries []uuid.UUID, within time.Duration) (uuid.UUID, time.Time, bool, error) {
	var id uuid.UUID
	var at time.Time
	err := d.tx(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id, said_at FROM delivery_said WHERE tenant_id = $1 AND delivery_id = ANY ($2) AND wrong_at IS NULL
			AND step <> 'heard' AND said_at > now() - make_interval(secs => $3) ORDER BY said_at DESC, id DESC LIMIT 1`,
			tenant, deliveries, within.Seconds()).Scan(&id, &at)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return id, at, false, nil
	}
	return id, at, err == nil, err
}

// saidShortTx reports whether the last a rider said of a delivery is that
// the cash was short, and they have not said that was wrong.
func (d *Dispatch) saidShortTx(ctx context.Context, tx pgx.Tx, tenant, delivery uuid.UUID) (bool, error) {
	var step string
	err := tx.QueryRow(ctx, `SELECT step FROM delivery_said WHERE tenant_id = $1 AND delivery_id = $2 AND step IN ('short', 'cash') AND wrong_at IS NULL
		ORDER BY said_at DESC, id DESC LIMIT 1`, tenant, delivery).Scan(&step)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return step == Short, err
}

// WrongOut is the step a rider said was the wrong one: the order, the
// step and the business told.
type WrongOut struct {
	Reference, Step, Business string
}

// Wrong tells the business a step said by voice was the wrong one ("Wrong
// one?", WRONG): the owner is alerted and the line marked; nothing is
// undone. Told once; again answers as the first.
func (d *Dispatch) Wrong(ctx context.Context, tenant, said uuid.UUID) (WrongOut, error) {
	var out WrongOut
	err := d.tx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		out, err = d.wrongTx(ctx, tx, tenant, said)
		return err
	})
	return out, err
}

// RiderWrong is Wrong from the rider's own business, for the step its
// command (on its order) said: through the door.
func (d *Dispatch) RiderWrong(ctx context.Context, rider uuid.UUID, orderRef string, command uuid.UUID) (WrongOut, error) {
	var out WrongOut
	err := d.tx(ctx, rider, func(tx pgx.Tx) error {
		ref, err := links.DeliveryOfTx(ctx, tx, orderRef)
		if err != nil {
			return err
		}
		if _, err := links.EnterTx(ctx, tx, ref.Link, "link.delivery.wrong", nil, linkActor); err != nil {
			return err
		}
		var said uuid.UUID
		err = tx.QueryRow(ctx, `SELECT id FROM delivery_said WHERE tenant_id = $1 AND delivery_id = $2 AND command_id = $3 ORDER BY said_at DESC LIMIT 1`,
			ref.Business, ref.DeliveryID, command).Scan(&said)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: nothing said by voice on %s to put right", ErrNoDelivery, ref.Reference)
		}
		if err != nil {
			return err
		}
		if out, err = d.wrongTx(ctx, tx, ref.Business, said); err != nil {
			return err
		}
		return links.ReturnTx(ctx, tx, rider)
	})
	return out, err
}

func (d *Dispatch) wrongTx(ctx context.Context, tx pgx.Tx, tenant, said uuid.UUID) (WrongOut, error) {
	var out WrongOut
	var delivery *uuid.UUID
	var by string
	var wrong *time.Time
	err := tx.QueryRow(ctx, `SELECT delivery_id, step, by_name, wrong_at FROM delivery_said WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, said).
		Scan(&delivery, &out.Step, &by, &wrong)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && delivery == nil {
		return out, ErrNoDelivery
	}
	if err != nil {
		return out, err
	}
	if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&out.Business); err != nil {
		return out, err
	}
	x, err := d.GetTx(ctx, tx, tenant, *delivery)
	if err != nil {
		return out, err
	}
	out.Reference = x.Reference
	if wrong != nil {
		return out, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE delivery_said SET wrong_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, said); err != nil {
		return out, err
	}
	if _, err := alerts.Notify(ctx, tx, tenant, alerts.Alert{Kind: AlertWrong, Dedup: said.String(),
		Title: fmt.Sprintf("%s says %s's %q was wrong", firstName(by), x.Reference, StepWords(out.Step)),
		Body:  "Nothing was undone, and the customer may have been told already: check the delivery and put it right, or call " + firstName(by) + ".",
		Link:  "/storefront/orders/" + x.Reference, Detail: map[string]any{"reference": x.Reference, "step": out.Step}}); err != nil {
		return out, err
	}
	return out, audit(ctx, tx, tenant, "dispatch.said_wrong", x.Reference, map[string]any{"rider": x.RiderID, "step": out.Step})
}

// RiderDue is what the customer still pays at the door for a rider
// business's delivery order (0: nothing), read on the business's side
// through the door.
func (d *Dispatch) RiderDue(ctx context.Context, rider uuid.UUID, orderRef string) (int64, error) {
	var due int64
	err := d.tx(ctx, rider, func(tx pgx.Tx) error {
		ref, err := links.DeliveryOfTx(ctx, tx, orderRef)
		if err != nil {
			return err
		}
		if _, err := links.EnterTx(ctx, tx, ref.Link, "link.delivery.due", nil, linkActor); err != nil {
			return err
		}
		x, err := d.GetTx(ctx, tx, ref.Business, ref.DeliveryID)
		if err != nil {
			return err
		}
		ord, err := d.Orders.GetOrder(ctx, tx, ref.Business, x.Reference)
		if err != nil {
			return err
		}
		if ord.Payment == "on_delivery" && ord.PaidAt == nil && x.PaidHow != "cash" {
			due = ord.DoorKobo()
		}
		return links.ReturnTx(ctx, tx, rider)
	})
	return due, err
}

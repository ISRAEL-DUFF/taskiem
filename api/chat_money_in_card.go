package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Money in, in the Taskiem chat (the demo's "Money-in alerts" and "Which
// is it for?", decided with the founder on 10 December 2026). When the
// matcher has looked at a payment (matching.Matcher Considered), each
// member who may match money (invoice.manage) gets a money_in card in
// their Taskiem conversation on the web and in the app, where WhatsApp
// and Telegram keep their question (whatsapp_matching.go):
//
//   - ask: a likely invoice or order, "Is this for INV-0002, ₦85,000 due
//     from L•••?" with No and "Yes, INV-0002" (the suggestion confirmed or
//     turned down, as the chat apps' buttons do);
//   - none: it fits no invoice, with Later and "Which is it for?" (the
//     match picker);
//   - auto: it matched an invoice or order by itself, shown only from the
//     amount the owner sets (money_in_settings.show_matched_from_kobo,
//     ₦50,000 to start). Money that needs an answer always shows.
//
// After an answer the card's own row says what happened, with no buttons.
// A match made from a card (this one, or the unmatched-payment alert's)
// is followed by a matched message, "Matched to INV-0001. It is now
// paid.", with Undo: the invoice's payment (or the order's) undone as
// /v1/invoices/{id}/payments/{payment}/undo and
// /v1/money/order-payments/{id}/undo do it, with no time limit (they
// have none), and the money is to match again.

// defaultShowMatchedFrom is the least a payment that matched by itself
// must be to show as a card, until the owner sets another (₦50,000).
const defaultShowMatchedFrom int64 = 5_000_000

// moneyInSuggestion is the invoice or order a money_in card asks about.
type moneyInSuggestion struct {
	ID       uuid.UUID `json:"id"`
	Kind     string    `json:"kind"` // invoice or order
	Number   string    `json:"number"`
	Customer string    `json:"customer"` // masked, "L•••"
	DueKobo  int64     `json:"due_kobo"`
}

// moneyInCard is a money_in row's text.
type moneyInCard struct {
	EntryID    uuid.UUID `json:"entry_id"`
	AmountKobo int64     `json:"amount_kobo"`
	// From is the payer, masked ("A•••"); "" when the rail named none.
	From string `json:"from"`
	// Into is the account it came into ("Paystack (main)", "cash").
	Into string    `json:"into"`
	At   time.Time `json:"at"`
	// State: ask, none or auto as shown first; matched, declined, later,
	// held or undone after an answer.
	State      string             `json:"state"`
	Suggestion *moneyInSuggestion `json:"suggestion,omitempty"`
	// Number is what it matched (an invoice's number, an order's
	// reference), on auto and matched.
	Number string `json:"number,omitempty"`
	// Done says what happened, once answered (or matched by itself).
	Done string `json:"done,omitempty"`
	// HeldRequest is the approval a held match waits on: once it is
	// decided, the chat brings the card up to date (attachMoneyInHeld).
	HeldRequest *uuid.UUID `json:"held_request,omitempty"`
	// More, on a card of state more, is how many payments came in past
	// the first few at once (AmountKobo their total), to see in To match.
	More int `json:"more,omitempty"`
}

// matchedCard is a matched row's text: what a match from a card did, with
// what its Undo takes back.
type matchedCard struct {
	EntryID    uuid.UUID `json:"entry_id"`
	AmountKobo int64     `json:"amount_kobo"`
	Kind       string    `json:"kind"` // invoice or order
	Number     string    `json:"number"`
	// InvoiceID and PaymentID: the invoice and its payment
	// (customer_invoice_payments); an order's payment
	// (storefront_order_payments) has PaymentID alone.
	InvoiceID *uuid.UUID `json:"invoice_id,omitempty"`
	PaymentID uuid.UUID  `json:"payment_id"`
	// Words are the message ("Matched to INV-0001. It is now paid."), or,
	// once undone, what Undo did.
	Words string `json:"words"`
	State string `json:"state"` // matched or undone
}

// moneyCardKind reports whether a kept message is one of these cards:
// Taskiem's own JSON (amounts, references), kept as it is.
func moneyCardKind(kind string) bool { return kind == "money_in" || kind == "matched" }

// ShowMatchedFrom is the least a payment that matched by itself must be
// to show as a money-in card.
func ShowMatchedFrom(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int64, error) {
	v := defaultShowMatchedFrom
	err := tx.QueryRow(ctx, `SELECT show_matched_from_kobo FROM money_in_settings WHERE tenant_id = $1`, tenant).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultShowMatchedFrom, nil
	}
	return v, err
}

// MoneyInConsidered shows a payment the matcher has looked at as a
// money_in card to the members who may match money: matching.Matcher's
// Considered hook. Nothing for a business with chat tools off.
func (s *Server) MoneyInConsidered(ctx context.Context, tenant, entryID uuid.UUID) {
	s.retryRefunds(ctx, tenant) // refunds waiting for money in the wallet
	if err := s.moneyInCards(ctx, tenant, entryID); err != nil {
		s.Logger.Warn("chat: the money-in card", "tenant", tenant, "entry", entryID, "err", err)
	}
}

func (s *Server) moneyInCards(ctx context.Context, tenant, entryID uuid.UUID) error {
	if s.Invoices == nil {
		return nil
	}
	var card *moneyInCard
	var users []uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		on, err := chatToolsOn(ctx, tx, tenant)
		if err != nil || !on {
			return err
		}
		if card, err = s.moneyInOf(ctx, tx, tenant, entryID); err != nil || card == nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT m.user_id FROM memberships m WHERE m.tenant_id = $1
			AND NOT EXISTS (SELECT 1 FROM money_in_cards c WHERE c.tenant_id = $1 AND c.entry_id = $2 AND c.user_id = m.user_id)`, tenant, entryID)
		if err != nil {
			return err
		}
		users, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	if err != nil || card == nil {
		return err
	}
	b, _ := json.Marshal(card)
	for _, u := range users {
		if p, _ := s.principalOf(ctx, tenant, u); p == nil || !p.Can(PermInvoiceManage) {
			continue
		}
		// Many at once (a statement uploaded, a bank's backlog): past the
		// first few, one card counts the rest, to see in To match.
		if more, err := s.moneyInMore(ctx, tenant, u, entryID, card); err != nil || more {
			if err != nil {
				return err
			}
			continue
		}
		id := s.keepHistory(ctx, tenant, u, "web", false, "money_in", string(b), nil)
		if id == uuid.Nil {
			// Not kept: no card that could never be answered.
			continue
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO money_in_cards (tenant_id, entry_id, user_id, card_id) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, tenant, entryID, u, id)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

// moneyInCardsAtOnce is the most money-in cards a person gets in
// moneyInBurst; past them, one card says how many more came in.
const (
	moneyInCardsAtOnce = 5
	moneyInBurst       = 10 * time.Minute
)

// moneyInMore counts a payment on the person's "more came in" card when
// they have had moneyInCardsAtOnce cards in the last moneyInBurst: the
// card of this burst, made on the first payment past them. It reports
// whether the payment was counted there (and so gets no card of its own).
func (s *Server) moneyInMore(ctx context.Context, tenant, user, entryID uuid.UUID, card *moneyInCard) (bool, error) {
	counted := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// One burst at a time for a person: two payments at once count once each.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('money_in_more:' || $1::text || ':' || $2::text, 0))`, tenant, user); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT card_id FROM money_in_cards WHERE tenant_id = $1 AND user_id = $2 AND created_at > now() - $3::interval
			GROUP BY card_id ORDER BY max(created_at) DESC`, tenant, user, moneyInBurst.String())
		if err != nil {
			return err
		}
		recent, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil || len(recent) < moneyInCardsAtOnce {
			return err
		}
		var more moneyInCard
		last := recent[0]
		if _, err := s.readCardRow(ctx, tx, tenant, user, last, "money_in", &more); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if more.State == "more" {
			more.More++
			more.AmountKobo += card.AmountKobo
			more.At = card.At
			if _, err := s.writeCardRow(ctx, tx, tenant, user, last, more); err != nil {
				return err
			}
		} else {
			more = moneyInCard{State: "more", More: 1, AmountKobo: card.AmountKobo, At: card.At}
			b, _ := json.Marshal(more)
			if last = s.keepHistory(ctx, tenant, user, "web", false, "money_in", string(b), nil); last == uuid.Nil {
				return nil // not kept: the payment gets its own card
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO money_in_cards (tenant_id, entry_id, user_id, card_id) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, tenant, entryID, user, last)
		counted = err == nil
		return err
	})
	return counted, err
}

// moneyInOf is the card a payment gets now, nil when it gets none: one
// that needs an answer always, one that matched by itself only from the
// business's amount, one taken some other way (a customer's credit, money
// recognised as the owner's) none.
func (s *Server) moneyInOf(ctx context.Context, tx pgx.Tx, tenant, entryID uuid.UUID) (*moneyInCard, error) {
	var (
		amount        *int64
		left          *int64
		when          time.Time
		channel, kind string
		payer         map[string]any
		customer      bool
	)
	// Naira only: money in another currency waits in To match under its
	// currency, and a card in naira would misstate it.
	err := tx.QueryRow(ctx, `SELECT e.amount_kobo, taskiem_money_entry_left(e.id), COALESCE(e.occurred_at, e.recorded_at), e.channel, e.kind, e.payer,
			EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = e.id)
		FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2 AND e.direction = 'in' AND e.currency = 'NGN'`, tenant, entryID).
		Scan(&amount, &left, &when, &channel, &kind, &payer, &customer)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil || amount == nil || *amount <= 0 {
		return nil, err
	}
	card := &moneyInCard{EntryID: entryID, AmountKobo: *amount, Into: matchChannelWords(lang.EN, channel, kind), At: when.UTC()}
	if payer != nil && s.Store.PII != nil {
		v, err := s.Store.PII.OpenTx(ctx, tx, tenant, payer)
		if err != nil && !errors.Is(err, pii.ErrErased) {
			return nil, err
		}
		if m, ok := v.(map[string]any); ok {
			name, _ := m["name"].(string)
			card.From = maskName(strings.TrimSpace(name))
		}
	}
	sug, err := s.topSuggestion(ctx, tx, tenant, entryID)
	if err != nil {
		return nil, err
	}
	switch {
	case sug != nil:
		card.State, card.Suggestion = "ask", sug
		return card, nil
	case !customer && left != nil && *left > 0:
		var state string
		if err := tx.QueryRow(ctx, `SELECT state FROM money_match_state WHERE entry_id = $1`, entryID).Scan(&state); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if state == "unmatched" || state == "suggested" {
			card.State = "none"
			return card, nil
		}
	}
	// Matched by itself: shown from the business's amount.
	number, err := matchedNumber(ctx, tx, tenant, entryID)
	if err != nil || number == "" {
		return nil, err
	}
	from, err := ShowMatchedFrom(ctx, tx, tenant)
	if err != nil || card.AmountKobo < from {
		return nil, err
	}
	card.State, card.Number, card.Done = "auto", number, "Matched by itself to "+number+"."
	return card, nil
}

// topSuggestion is a payment's best open suggestion, its customer masked;
// nil when none is open.
func (s *Server) topSuggestion(ctx context.Context, tx pgx.Tx, tenant, entryID uuid.UUID) (*moneyInSuggestion, error) {
	id, err := matching.LiveSuggestion(ctx, tx, tenant, entryID)
	if err != nil || id == uuid.Nil {
		return nil, err
	}
	var invoice, order *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT invoice_id, order_id FROM money_suggestions WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&invoice, &order); err != nil {
		return nil, err
	}
	out := &moneyInSuggestion{ID: id}
	if order != nil {
		var ref string
		if err := tx.QueryRow(ctx, `SELECT reference, COALESCE(deposit_kobo, total_kobo) FROM storefront_orders WHERE tenant_id = $1 AND id = $2`,
			tenant, *order).Scan(&ref, &out.DueKobo); err != nil {
			return nil, err
		}
		out.Kind, out.Number = "order", ref
		if s.Orders != nil {
			if o, err := s.Orders.GetOrder(ctx, tx, tenant, ref); err == nil {
				out.Customer = maskName(o.Customer.Name)
				// What is left to pay, as the match picker says it (not the
				// whole order when part is paid, or the price was changed).
				out.DueKobo = o.AskedKobo()
			} else if !errors.Is(err, storefront.ErrNoOrder) {
				return nil, err
			}
		}
		return out, nil
	}
	x, err := s.Invoices.Get(ctx, tx, tenant, invoice.String())
	if err != nil {
		return nil, err
	}
	maskInvoice(&x)
	out.Kind, out.Number, out.Customer, out.DueKobo = "invoice", x.Number, x.Customer.Name, x.DueKobo
	return out, nil
}

// matchedNumber is the invoice or order a payment counts towards now
// (the latest, not undone); "" when none.
func matchedNumber(ctx context.Context, tx pgx.Tx, tenant, entryID uuid.UUID) (string, error) {
	var number string
	err := tx.QueryRow(ctx, `SELECT number FROM (
			SELECT i.number, p.created_at FROM customer_invoice_payments p JOIN customer_invoices i ON i.id = p.invoice_id
			WHERE p.tenant_id = $1 AND p.entry_id = $2 AND p.undoes IS NULL
			  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
			UNION ALL
			SELECT 'order ' || o.reference, p.created_at FROM storefront_order_payments p JOIN storefront_orders o ON o.id = p.order_id
			WHERE p.tenant_id = $1 AND p.entry_id = $2 AND p.undoes IS NULL
			  AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)) m
		ORDER BY created_at DESC LIMIT 1`, tenant, entryID).Scan(&number)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return number, err
}

// --- reading and writing a card's own row ---

// readCardRow reads one of the person's own cards of kind, locked.
func (s *Server) readCardRow(ctx context.Context, tx pgx.Tx, tenant, user, id uuid.UUID, kind string, into any) (time.Time, error) {
	var env map[string]any
	var at time.Time
	if err := tx.QueryRow(ctx, `SELECT body, created_at FROM chat_history WHERE id = $1 AND tenant_id = $2 AND user_id = $3 AND kind = $4 FOR UPDATE`,
		id, tenant, user, kind).Scan(&env, &at); err != nil {
		return at, err
	}
	v, err := openText(ctx, s.Store.PII, tx, tenant, env)
	if errors.Is(err, pii.ErrErased) {
		return at, pgx.ErrNoRows // its member erased: skipped, as a card that is not there
	}
	if err != nil {
		return at, err
	}
	if text, _ := v.(string); json.Unmarshal([]byte(text), into) != nil {
		return at, pgx.ErrNoRows // not a card (erased)
	}
	return at, nil
}

// writeCardRow keeps a card's new text in its row, sealed for its member.
func (s *Server) writeCardRow(ctx context.Context, tx pgx.Tx, tenant, user, id uuid.UUID, v any) (string, error) {
	b, _ := json.Marshal(v)
	sealed, err := s.sealMemberText(ctx, tx, tenant, user, string(b))
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `UPDATE chat_history SET body = $2 WHERE id = $1 AND tenant_id = $3`, id, sealed, tenant)
	return string(b), err
}

// answerMoneyIn changes every member's money_in card for a payment, and
// gives back the caller's as they now are.
func (s *Server) answerMoneyIn(ctx context.Context, tx pgx.Tx, tenant, caller, entryID uuid.UUID, change func(*moneyInCard)) ([]TaskiemMessage, error) {
	rows, err := tx.Query(ctx, `SELECT user_id, card_id FROM money_in_cards WHERE tenant_id = $1 AND entry_id = $2 ORDER BY created_at`, tenant, entryID)
	if err != nil {
		return nil, err
	}
	type pair struct{ user, card uuid.UUID }
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pair, error) {
		var p pair
		return p, r.Scan(&p.user, &p.card)
	})
	if err != nil {
		return nil, err
	}
	out := []TaskiemMessage{}
	for _, p := range list {
		var c moneyInCard
		at, err := s.readCardRow(ctx, tx, tenant, p.user, p.card, "money_in", &c)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // gone with the history, or erased
		}
		if err != nil {
			return nil, err
		}
		if c.State == "more" {
			continue // the count of many: it stands as it is
		}
		change(&c)
		text, err := s.writeCardRow(ctx, tx, tenant, p.user, p.card, c)
		if err != nil {
			return nil, err
		}
		if p.user == caller {
			out = append(out, TaskiemMessage{ID: p.card, Channel: "web", Kind: "money_in", Text: text, CreatedAt: at})
		}
	}
	return out, nil
}

// --- the routes (chat_history.go taskiemChatRoutes) ---

// moneyMatchIn is a match from a card: the payment, and the suggestion
// its Yes confirms or the invoice or order picked.
type moneyMatchIn struct {
	Entry      uuid.UUID  `json:"entry"`
	Suggestion *uuid.UUID `json:"suggestion"`
	Invoice    string     `json:"invoice"`
	Order      string     `json:"order"`
}

// postMoneyMatch serves POST /v1/taskiem-chat/money-match: a payment
// matched from a card in the Taskiem chat as the money pages match it
// (a suggestion confirmed, or matched to the invoice or order picked);
// then the matched message with Undo, and the payment's money_in cards
// saying so. Money that waits for a second person answers 202
// needs_approval, as a match does.
func (s *Server) postMoneyMatch(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil {
		s.fail(w, r, errNoPerson)
		return
	}
	var in moneyMatchIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Invoice, in.Order = strings.TrimSpace(in.Invoice), strings.TrimSpace(in.Order)
	n := 0
	for _, set := range []bool{in.Suggestion != nil, in.Invoice != "", in.Order != ""} {
		if set {
			n++
		}
	}
	if in.Entry == uuid.Nil || n != 1 {
		s.fail(w, r, fmt.Errorf("%w: give entry, and one of suggestion, invoice or order", errBadRequest))
		return
	}
	m := s.matcher()
	var x matching.Result
	var err error
	if in.Suggestion != nil {
		var of uuid.UUID
		if err := s.tx(r, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT entry_id FROM money_suggestions WHERE tenant_id = $1 AND id = $2`, p.TenantID, *in.Suggestion).Scan(&of)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if of != in.Entry {
			s.fail(w, r, fmt.Errorf("%w: that suggestion is for another payment", errBadRequest))
			return
		}
		x, err = m.Confirm(ctx, p.TenantID, *in.Suggestion, p.Actor(), false)
	} else {
		target := in.Invoice
		if in.Order != "" {
			target = matching.OrderTarget(in.Order)
		}
		x, err = m.Match(ctx, p.TenantID, in.Entry, target, p.Actor())
	}
	var held *matching.Held
	if errors.As(err, &held) {
		// Waits for a second person: the cards say so, and the answer
		// carries them, so the card does not ask again.
		var cards []TaskiemMessage
		if terr := s.tx(r, func(tx pgx.Tx) error {
			var err error
			cards, err = s.answerMoneyIn(ctx, tx, p.TenantID, p.UserID, in.Entry, func(c *moneyInCard) {
				req := held.RequestID
				c.State, c.Done, c.HeldRequest = "held", "Sent for a second person to approve.", &req
			})
			return err
		}); terr != nil {
			s.Logger.Warn("chat: the money-in card", "tenant", p.TenantID, "err", terr)
		}
		s.matchHeldWith(w, r, err, map[string]any{"cards": cards})
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	l := s.chooseLang(ctx, p.TenantID, webAddr(p.UserID), "").Tag
	card := matchedCard{EntryID: in.Entry, State: "matched"}
	var cards []TaskiemMessage
	err = s.tx(r, func(tx pgx.Tx) error {
		switch {
		case x.Invoice != nil:
			card.Kind, card.Number, card.InvoiceID = "invoice", x.Invoice.Number, &x.Invoice.ID
			if err := tx.QueryRow(ctx, `SELECT p.id, p.amount_kobo FROM customer_invoice_payments p WHERE p.tenant_id = $1 AND p.invoice_id = $2 AND p.entry_id = $3
					AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id) ORDER BY p.created_at DESC LIMIT 1`,
				p.TenantID, x.Invoice.ID, in.Entry).Scan(&card.PaymentID, &card.AmountKobo); err != nil {
				return err
			}
		case x.Order != nil:
			card.Kind, card.Number = "order", x.Order.Reference
			if err := tx.QueryRow(ctx, `SELECT p.id, p.amount_kobo FROM storefront_order_payments p WHERE p.tenant_id = $1 AND p.order_id = $2 AND p.entry_id = $3
					AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id) ORDER BY p.created_at DESC LIMIT 1`,
				p.TenantID, x.Order.ID, in.Entry).Scan(&card.PaymentID, &card.AmountKobo); err != nil {
				return err
			}
		default:
			return errors.New("api: a match with no invoice or order")
		}
		card.Words = matchedSaid(l, x)
		number := card.Number
		if card.Kind == "order" {
			number = "order " + number
		}
		var err error
		cards, err = s.answerMoneyIn(ctx, tx, p.TenantID, p.UserID, in.Entry, func(c *moneyInCard) {
			c.State, c.Number, c.Done = "matched", number, "Matched to "+number+"."
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if card.Kind == "order" {
		s.diaryChange(ctx, p, "Matched a payment to order "+card.Number)
	} else {
		s.diaryChange(ctx, p, "Matched a payment to invoice "+card.Number)
	}
	b, _ := json.Marshal(card)
	said := TaskiemMessage{Channel: "web", Kind: "matched", Text: string(b), CreatedAt: time.Now().UTC()}
	if said.ID = s.keepHistory(ctx, p.TenantID, p.UserID, "web", false, "matched", string(b), nil); said.ID == uuid.Nil {
		// Not kept: its Undo could never be pressed; the words alone.
		said = TaskiemMessage{ID: uuid.Must(uuid.NewV7()), Channel: "web", Kind: "text", Text: card.Words, CreatedAt: said.CreatedAt}
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": []TaskiemMessage{said}, "cards": cards})
}

// postMoneyInAnswer serves POST /v1/taskiem-chat/money-in/{id}/answer
// {answer}: No on the person's own money_in card turns its suggestion
// down (as the chat apps' No does); Later puts the payment off for a few
// hours, as the alert's Later does. Either way the card says so; the
// payment waits in To match.
func (s *Server) postMoneyInAnswer(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || p.UserID == uuid.Nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		Answer string `json:"answer"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Answer != "no" && in.Answer != "later" {
		s.fail(w, r, fmt.Errorf("%w: answer is no or later", errBadRequest))
		return
	}
	var card moneyInCard
	if err := s.tx(r, func(tx pgx.Tx) error {
		_, err := s.readCardRow(ctx, tx, p.TenantID, p.UserID, id, "money_in", &card)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Answer == "no" {
		if card.State != "ask" || card.Suggestion == nil {
			s.fail(w, r, fmt.Errorf("%w: this payment was answered already", errConflict))
			return
		}
		if err := s.matcher().Reject(ctx, p.TenantID, card.Suggestion.ID, p.Actor()); err != nil {
			s.fail(w, r, invoiceErr(err))
			return
		}
	} else if card.State != "ask" && card.State != "none" {
		s.fail(w, r, fmt.Errorf("%w: this payment was answered already", errConflict))
		return
	}
	var cards []TaskiemMessage
	if err := s.tx(r, func(tx pgx.Tx) error {
		if in.Answer == "later" {
			if _, err := tx.Exec(ctx, `INSERT INTO chat_alerts_later (tenant_id, user_id, alert_key, until) VALUES ($1, $2, $3, $4)
				ON CONFLICT (tenant_id, user_id, alert_key) DO UPDATE SET until = EXCLUDED.until`,
				p.TenantID, p.UserID, "unmatched:"+card.EntryID.String(), time.Now().Add(laterFor)); err != nil {
				return err
			}
			// Later is the caller's own: only their card says so.
			c := card
			c.State, c.Done = "later", "Left for later. It waits in To match."
			text, err := s.writeCardRow(ctx, tx, p.TenantID, p.UserID, id, c)
			if err != nil {
				return err
			}
			var at time.Time
			if err := tx.QueryRow(ctx, `SELECT created_at FROM chat_history WHERE id = $1 AND tenant_id = $2`, id, p.TenantID).Scan(&at); err != nil {
				return err
			}
			cards = []TaskiemMessage{{ID: id, Channel: "web", Kind: "money_in", Text: text, CreatedAt: at}}
			return nil
		}
		number := card.Suggestion.Number
		if card.Suggestion.Kind == "order" {
			number = "order " + number
		}
		var err error
		cards, err = s.answerMoneyIn(ctx, tx, p.TenantID, p.UserID, card.EntryID, func(c *moneyInCard) {
			if c.State == "ask" {
				c.State, c.Done = "declined", "Not for "+number+". It waits in To match."
			}
		})
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cards": cards})
}

// errMatchUndone answers Undo on a match undone already.
var errMatchUndone = fmt.Errorf("%w: that match is undone already", errConflict)

// postMatchedUndo serves POST /v1/taskiem-chat/matched/{id}/undo: the
// match a matched message is about undone, as the invoice's (or the
// order's) undo does, no matter how long ago; the money is to match
// again. The message and the payment's money_in cards say so.
func (s *Server) postMatchedUndo(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || p.UserID == uuid.Nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var card matchedCard
	if err := s.tx(r, func(tx pgx.Tx) error {
		_, err := s.readCardRow(ctx, tx, p.TenantID, p.UserID, id, "matched", &card)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if card.State == "undone" {
		s.fail(w, r, errMatchUndone)
		return
	}
	// The undo itself, as the existing undo routes do it.
	if card.Kind == "order" {
		_, err = s.matcher().UndoOrderPayment(ctx, p.TenantID, card.PaymentID, p.Actor())
	} else if card.InvoiceID != nil {
		err = s.tx(r, func(tx pgx.Tx) error {
			_, err := s.Invoices.UndoPayment(ctx, tx, p.TenantID, card.InvoiceID.String(), card.PaymentID, p.Actor())
			return err
		})
	} else {
		err = pgx.ErrNoRows
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	var out TaskiemMessage
	var cards []TaskiemMessage
	if err := s.tx(r, func(tx pgx.Tx) error {
		at, err := s.readCardRow(ctx, tx, p.TenantID, p.UserID, id, "matched", &card)
		if err != nil {
			return err
		}
		card.State = "undone"
		card.Words = "Match undone. The " + invoicing.Naira(card.AmountKobo) + " is to match again."
		text, err := s.writeCardRow(ctx, tx, p.TenantID, p.UserID, id, card)
		if err != nil {
			return err
		}
		out = TaskiemMessage{ID: id, Channel: "web", Kind: "matched", Text: text, CreatedAt: at}
		cards, err = s.answerMoneyIn(ctx, tx, p.TenantID, p.UserID, card.EntryID, func(c *moneyInCard) {
			if c.State == "matched" {
				c.State, c.Done = "undone", "Match undone. It is to match again."
			}
		})
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	number := card.Number
	if card.Kind == "order" {
		number = "order " + number
	}
	s.diaryChange(ctx, p, "Undid the match of a payment to "+number)
	writeJSON(w, http.StatusOK, map[string]any{"card": out, "cards": cards})
}

// moneyInBriefing is the morning card's money in: what came in yesterday
// (Lagos), settled, in naira, as Money's totals count it, and how many
// payments wait in To match (with suggestions, or left for a person).
func moneyInBriefing(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, today time.Time) (int64, int, error) {
	sum, err := moneyreport.Summarise(ctx, tx, tenant, today.AddDate(0, 0, -1), today)
	if err != nil {
		return 0, 0, err
	}
	waiting := map[uuid.UUID]bool{}
	rows, err := tx.Query(ctx, `SELECT DISTINCT entry_id FROM money_suggestions WHERE tenant_id = $1 AND status = 'open'`, tenant)
	if err != nil {
		return 0, 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, 0, err
	}
	for _, id := range ids {
		waiting[id] = true
	}
	left, err := matching.Unmatched(ctx, tx, tenant, 200)
	if err != nil {
		return 0, 0, err
	}
	for _, x := range left {
		waiting[x.EntryID] = true
	}
	return sum.InSettled, len(waiting), nil
}

// attachMoneyInHeld brings a held money-in card up to date once the second
// person has decided: approved, it says what the payment matched; not
// approved, it asks again (or says so when nothing is left to ask). Every
// member's card of that payment is written, so the answer stands for all.
func (s *Server) attachMoneyInHeld(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	for i, m := range msgs {
		if m.Kind != "money_in" {
			continue
		}
		var c moneyInCard
		if json.Unmarshal([]byte(m.Text), &c) != nil || c.State != "held" || c.HeldRequest == nil {
			continue
		}
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM school_pending_postings WHERE tenant_id = $1 AND id = $2`, p.TenantID, *c.HeldRequest).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if status == schools.StatePending {
			continue
		}
		var change func(*moneyInCard)
		if status == schools.StatePosted {
			number, err := matchedNumber(ctx, tx, p.TenantID, c.EntryID)
			if err != nil {
				return err
			}
			change = func(x *moneyInCard) {
				x.State, x.Number, x.HeldRequest = "matched", number, nil
				x.Done = "Approved and matched."
				if number != "" {
					x.Done = "Approved and matched to " + number + "."
				}
			}
		} else {
			fresh, err := s.moneyInOf(ctx, tx, p.TenantID, c.EntryID)
			if err != nil {
				return err
			}
			change = func(x *moneyInCard) {
				x.HeldRequest = nil
				if fresh != nil && (fresh.State == "ask" || fresh.State == "none") {
					x.State, x.Suggestion, x.Done = fresh.State, fresh.Suggestion, ""
					return
				}
				x.State, x.Done = "declined", "The match was not approved."
			}
		}
		cards, err := s.answerMoneyIn(ctx, tx, p.TenantID, p.UserID, c.EntryID, change)
		if err != nil {
			return err
		}
		for _, x := range cards {
			if x.ID == m.ID {
				msgs[i].Text = x.Text
			}
		}
	}
	return nil
}

// attachMoneyInSettled brings a money-in card that still asks up to date
// with what was done elsewhere (To match, a sale, other money paying the
// invoice it asks about): settled, it says so and asks no more; the
// invoice it names taking no more money, it asks about the next one, or
// which it is for. Every member's card of that payment is written.
func (s *Server) attachMoneyInSettled(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	for i, m := range msgs {
		if m.Kind != "money_in" {
			continue
		}
		var c moneyInCard
		if json.Unmarshal([]byte(m.Text), &c) != nil || c.State != "ask" && c.State != "none" {
			continue
		}
		var waiting bool
		err := tx.QueryRow(ctx, `SELECT COALESCE(taskiem_money_entry_left(e.id), 1) > 0
				AND NOT EXISTS (SELECT 1 FROM money_entry_customers x WHERE x.entry_id = e.id)
				AND COALESCE((SELECT s.state FROM money_match_state s WHERE s.entry_id = e.id), '') NOT IN ('matched', 'explained')
			FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2`, p.TenantID, c.EntryID).Scan(&waiting)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		asks := func(x *moneyInCard) bool { return x.State == "ask" || x.State == "none" }
		var change func(*moneyInCard)
		if !waiting {
			number, err := matchedNumber(ctx, tx, p.TenantID, c.EntryID)
			if err != nil {
				return err
			}
			change = func(x *moneyInCard) {
				if !asks(x) {
					return
				}
				if x.Suggestion = nil; number != "" {
					x.State, x.Number, x.Done = "matched", number, "Matched to "+number+"."
				} else {
					x.State, x.Done = "declined", "Answered in To match."
				}
			}
		} else {
			if c.State == "none" {
				continue
			}
			sug, err := s.topSuggestion(ctx, tx, p.TenantID, c.EntryID)
			if err != nil {
				return err
			}
			if sug != nil && c.Suggestion != nil && sug.ID == c.Suggestion.ID {
				continue
			}
			change = func(x *moneyInCard) {
				if x.State != "ask" {
					return
				}
				if x.Suggestion = sug; sug == nil {
					x.State = "none"
				}
			}
		}
		cards, err := s.answerMoneyIn(ctx, tx, p.TenantID, p.UserID, c.EntryID, change)
		if err != nil {
			return err
		}
		for _, x := range cards {
			if x.ID == m.ID {
				msgs[i].Text = x.Text
			}
		}
	}
	return nil
}

// matchedSaid says what a match did in chat: what the money is matched to,
// what is still to pay on it, and what of the payment is left to match (an
// invoice or order takes no more than it has left to pay).
func matchedSaid(l lang.Tag, x matching.Result) string {
	var out string
	switch {
	case x.Order != nil && x.Order.PaidAt != nil && x.Order.LeftKobo() == 0:
		out = tr(l, "wa.match.matched_order", "number", x.Order.Reference)
	case x.Order != nil:
		out = tr(l, "wa.match.matched_order_part", "number", x.Order.Reference, "due", invoicing.Naira(x.Order.BalanceKobo()))
	case x.Invoice.Status == "paid" || x.Invoice.DueKobo <= 0:
		out = tr(l, "wa.match.matched_paid", "number", x.Invoice.Number)
	default:
		out = tr(l, "wa.match.matched_part", "number", x.Invoice.Number, "due", invoicing.Naira(x.Invoice.DueKobo))
	}
	if x.LeftKobo > 0 {
		out += " " + tr(l, "wa.match.left", "left", invoicing.Naira(x.LeftKobo))
	}
	return out
}

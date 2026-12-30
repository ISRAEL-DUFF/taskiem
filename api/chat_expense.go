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

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/spend"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A spend said in the Taskiem chat on the web and in the app ("spent
// 12,000 on diesel at Total") is a card to check before it is saved,
// instead of the Yes/No question WhatsApp and Telegram keep
// (whatsapp_money.go): an expense row of the conversation, its text JSON
// with what the words said, the label made from them (with its id when
// the business has it), the account it was paid from (cash until it is
// changed) and when. Change (the label, the account, the day) comes
// before Save; Save records it as the Money page's add-entry form does
// (POST /v1/money/entries: invoice.manage, the label found or made), once,
// through POST /v1/taskiem-chat/expenses/{id}/save, and the card is then
// saved, with its entry's id and no buttons: a later fix is made on Money.

// expenseCard is the expense card as the history keeps it.
type expenseCard struct {
	AmountKobo int64      `json:"amount_kobo"`
	What       string     `json:"what"`
	Vendor     string     `json:"vendor,omitempty"`
	Label      string     `json:"label"`
	LabelID    *uuid.UUID `json:"label_id,omitempty"`
	Channel    string     `json:"channel"`
	OccurredAt time.Time  `json:"occurred_at"`
	State      string     `json:"state"` // draft or saved
	EntryID    *uuid.UUID `json:"entry_id,omitempty"`
}

// sayExpenseCard shows an expense read from the words as a card to check
// in the Taskiem chat; labelID is its label's when the business has it.
// It says false, having shown nothing, when the card could not be kept:
// a card with no row could never be saved, so the caller asks Yes or No
// instead.
func (s *Server) sayExpenseCard(ctx context.Context, c *chat, m chatMoney, labelID *uuid.UUID) (bool, error) {
	card := expenseCard{AmountKobo: m.AmountKobo, What: m.Description, Vendor: m.Vendor, Label: m.Label, LabelID: labelID,
		Channel: "cash", OccurredAt: time.Now().UTC().Truncate(time.Second), State: "draft"}
	if !m.Day.IsZero() {
		card.OccurredAt = m.Day.UTC().Truncate(time.Second)
	}
	b, _ := json.Marshal(card)
	id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, "web", false, "expense", string(b), nil)
	if id == uuid.Nil {
		return false, nil
	}
	if c.note != "" {
		note := c.note
		c.note = ""
		if err := s.waSay(ctx, c.ch, c.addr, c.tenant.Name, note); err != nil {
			return true, err
		}
	}
	if live := liveOf(ctx); live != nil && live.user == c.p.UserID {
		live.add(TaskiemMessage{ID: id, Channel: "web", Kind: "expense", Text: string(b), CreatedAt: time.Now().UTC()})
	}
	return true, nil
}

// expenseSaveIn is what the card says when Save is pressed: what Change
// set (the label by id or by name, the account, when); left out, the
// card's own.
type expenseSaveIn struct {
	Label      *string    `json:"label"`
	LabelID    *uuid.UUID `json:"label_id"`
	Channel    *string    `json:"channel"`
	OccurredAt *string    `json:"occurred_at"`
}

// errExpenseSaved answers a second Save.
var errExpenseSaved = fmt.Errorf("%w: that expense is saved already", errConflict)

// saveExpenseCard serves POST /v1/taskiem-chat/expenses/{id}/save: the
// person's own expense card recorded in the money log, once, and marked
// saved with its entry; the chat then says it was recorded.
func (s *Server) saveExpenseCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	cardID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in expenseSaveIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var when *time.Time
	if in.OccurredAt != nil && strings.TrimSpace(*in.OccurredAt) != "" {
		v := strings.TrimSpace(*in.OccurredAt)
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			if t, err = time.Parse("2006-01-02", v); err != nil {
				s.fail(w, r, fmt.Errorf("%w: occurred_at is a date (2026-10-23) or a time (RFC 3339)", errBadRequest))
				return
			}
		}
		if t.After(time.Now().Add(24 * time.Hour)) {
			s.fail(w, r, fmt.Errorf("%w: an expense cannot be in the future", errBadRequest))
			return
		}
		when = &t
	}
	var card expenseCard
	var entry uuid.UUID
	err = s.tx(r, func(tx pgx.Tx) (err error) {
		card, entry, err = s.saveExpenseCardTx(ctx, tx, p, cardID, in, when, func(action, target string, detail map[string]any) error {
			return auditTx(r, tx, action, target, detail)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, leakErr(err))
		return
	}
	words := tr(s.chooseLang(ctx, p.TenantID, webAddr(p.UserID), "").Tag, "wa.money.recorded_out",
		"amount", invoicing.Naira(card.AmountKobo), "category", whatsapp.SafeText(card.Label))
	said := TaskiemMessage{Channel: "web", Kind: "text", Text: words, CreatedAt: time.Now().UTC()}
	said.ID = s.keepHistory(ctx, p.TenantID, p.UserID, "web", false, "text", words, nil)
	if said.ID == uuid.Nil {
		said.ID = uuid.Must(uuid.NewV7())
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry_id": entry, "card": card, "messages": []TaskiemMessage{said}})
}

// saveExpenseCardTx records the person's own card in the money log, once,
// as Change left it, and keeps the card as saved; audit writes that a
// label was made.
func (s *Server) saveExpenseCardTx(ctx context.Context, tx pgx.Tx, p *Principal, cardID uuid.UUID, in expenseSaveIn, when *time.Time,
	audit func(action, target string, detail map[string]any) error) (card expenseCard, entry uuid.UUID, err error) {
	err = func() error {
		var env map[string]any
		if err := tx.QueryRow(ctx, `SELECT body FROM chat_history WHERE id = $1 AND tenant_id = $2 AND user_id = $3 AND kind = 'expense' FOR UPDATE`,
			cardID, p.TenantID, p.UserID).Scan(&env); err != nil {
			return err
		}
		v, err := openText(ctx, s.Store.PII, tx, p.TenantID, env)
		if err != nil {
			return err
		}
		if text, _ := v.(string); json.Unmarshal([]byte(text), &card) != nil {
			return pgx.ErrNoRows // not a card (erased)
		}
		if card.State == "saved" {
			return errExpenseSaved
		}
		switch {
		case in.LabelID != nil:
			card.LabelID, card.Label = in.LabelID, ""
		case in.Label != nil && strings.TrimSpace(*in.Label) != "":
			card.LabelID, card.Label = nil, strings.TrimSpace(*in.Label)
		}
		if in.Channel != nil && strings.TrimSpace(*in.Channel) != "" {
			card.Channel = strings.ToLower(strings.TrimSpace(*in.Channel))
		}
		if when != nil {
			card.OccurredAt = when.UTC()
		}
		l, err := expenseLabelOf(ctx, tx, p, "expense", card.LabelID, card.Label, audit)
		if err != nil {
			return err
		}
		e := moneylog.Entered{Kind: "expense", Direction: "out", AmountKobo: card.AmountKobo, When: card.OccurredAt, Description: card.What,
			Vendor: card.Vendor, Channel: card.Channel, Key: "chat-expense:" + cardID.String()}
		if l != nil {
			e.LabelID, e.Category = &l.ID, l.Name
			card.LabelID, card.Label = &l.ID, l.Name
		}
		entry, _, err = s.moneyLog().EnterTx(ctx, tx, p.TenantID, p.Actor(), e)
		if err != nil {
			return err
		}
		if err := audit("money.entry_added", entry.String(), map[string]any{"kind": e.Kind, "direction": e.Direction, "amount_kobo": e.AmountKobo}); err != nil {
			return err
		}
		card.State, card.EntryID = "saved", &entry
		b, _ := json.Marshal(card)
		sealed, err := s.sealMemberText(ctx, tx, p.TenantID, p.UserID, string(b))
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE chat_history SET body = $2 WHERE id = $1 AND tenant_id = $3`, cardID, sealed, p.TenantID)
		return err
	}()
	return card, entry, err
}

// waExpenseCardReply takes a typed "yes" or "no" as the answer to an
// expense card not saved yet, when that card is the last thing Taskiem
// said to them here: yes is Save, no leaves it unrecorded. False for
// other words, or when something else was said since.
func (s *Server) waExpenseCardReply(ctx context.Context, c *chat, cmd string) (bool, error) {
	yes := false
	switch cmd {
	case "yes", "y", "yes please", "save", "save it", "confirm", "record", "record it":
		yes = true
	case "no", "n":
	default:
		return false, nil
	}
	if !c.cards() {
		return false, nil
	}
	var id uuid.UUID
	var kind string
	var env map[string]any
	var at time.Time
	var draft expenseCard
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id, kind, body, created_at FROM chat_history WHERE tenant_id = $1 AND user_id = $2 AND channel = 'web' AND NOT inbound
			ORDER BY created_at DESC, id DESC LIMIT 1`, c.tenant.ID, c.p.UserID).Scan(&id, &kind, &env, &at)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && kind != "expense" {
			return nil
		}
		if err != nil {
			return err
		}
		v, err := openText(ctx, s.Store.PII, tx, c.tenant.ID, env)
		if err != nil {
			return err
		}
		if text, _ := v.(string); json.Unmarshal([]byte(text), &draft) != nil {
			draft = expenseCard{}
		}
		return nil
	}); err != nil {
		return true, err
	}
	if draft.State != "draft" || time.Since(at) > waPendingTTL {
		return false, nil
	}
	if !yes {
		return true, c.say(ctx, s, c.t("wa.money.not_recorded"))
	}
	if !c.p.Can(PermInvoiceManage) {
		return true, c.say(ctx, s, c.t("wa.money.denied", "org", c.tenant.Name))
	}
	var card expenseCard
	err := chatTx(ctx, s, c, func(tx pgx.Tx) (err error) {
		card, _, err = s.saveExpenseCardTx(ctx, tx, c.p, id, expenseSaveIn{}, nil, func(action, target string, detail map[string]any) error {
			return auditAsTx(ctx, tx, c.p, action, target, detail)
		})
		return err
	})
	if errors.Is(err, moneylog.ErrInvalid) || errors.Is(err, spend.ErrLabel) {
		return true, c.say(ctx, s, c.t("wa.money.refused", "reason", strings.TrimPrefix(strings.TrimPrefix(err.Error(), "moneylog: invalid entry: "), "spend: label: ")))
	}
	if err != nil {
		return true, err
	}
	b, _ := json.Marshal(card)
	if live := liveOf(ctx); live != nil && live.user == c.p.UserID {
		live.add(TaskiemMessage{ID: id, Channel: "web", Kind: "expense", Text: string(b), CreatedAt: at})
	}
	return true, c.say(ctx, s, c.t("wa.money.recorded_out", "amount", invoicing.Naira(card.AmountKobo), "category", whatsapp.SafeText(card.Label)))
}

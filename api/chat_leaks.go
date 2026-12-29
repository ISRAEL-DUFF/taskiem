package api

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/moneydigest"
)

// Leaks in the Taskiem chat (the demo's "Leaks in the chat", decided with
// the founder on 10 December 2026): a leak Taskiem finds is a card (kind
// leak) in the Taskiem chat on the web and in the app of everyone who sees
// leaks on Money (invoice.read), when the business has chat tools on. The
// card says the leak in Money's own words (its kind, its detail) and is
// closed from there as Money's leak screen closes it (POST
// /v1/money/leaks/{id}/close and /assign: invoice.manage). A close can be
// undone for 24 hours (POST /v1/money/leaks/{id}/reopen), a new action in
// the leak's history.
//
// The card reads the leak as it stands each time the chat is read
// (attachLeakState), so a leak closed on Money, or reopened, shows so in
// the chat without the card being written again.
//
// So that a look that finds many leaks at once (a business's first) does
// not flood the chat, each person gets at most leakCardsAtOnce cards from
// one look, the largest first, and one more card saying how many more
// there are, and their total, with a way to Money's leaks.

// leakCardsAtOnce is the most leak cards one look sends a person.
const leakCardsAtOnce = 3

// leakCard is a leak card as the history keeps it, and, with the leak as
// it stands now, as the chat shows it. A card with More set is the line
// for the leaks past leakCardsAtOnce: how many, and their total.
type leakCard struct {
	LeakID     uuid.UUID `json:"leak_id,omitempty"`
	Kind       string    `json:"kind,omitempty"`
	Title      string    `json:"title,omitempty"`
	AmountKobo int64     `json:"amount_kobo"`
	Detail     string    `json:"detail,omitempty"`
	// EntryID is the money it is about: what an unmatched payment was is
	// asked at Not a leak.
	EntryID *uuid.UUID `json:"entry_id,omitempty"`
	// The leak now: open, recovered, written_off, not_a_leak or resolved.
	Status        string     `json:"status,omitempty"`
	RecoveredKobo *int64     `json:"recovered_kobo,omitempty"`
	AssignedTo    *uuid.UUID `json:"assigned_to,omitempty"`
	// AssignedName is the name of the member it is assigned to.
	AssignedName string     `json:"assigned_name,omitempty"`
	ClosedAt     *time.Time `json:"closed_at,omitempty"`
	// ClosedBy is who closed it (a member's id, system:…), and
	// ClosedByName the member's name.
	ClosedBy     string `json:"closed_by,omitempty"`
	ClosedByName string `json:"closed_by_name,omitempty"`
	More         int    `json:"more,omitempty"`
}

// leakTitle is a leak card's title: its amount and what it is, as
// Money's kinds say it ("₦150 more in fees than agreed").
func leakTitle(kind string, kobo int64) string {
	n := invoicing.Naira(kobo)
	switch kind {
	case "unmatched":
		return n + " came in with no invoice"
	case "overdue":
		return n + " overdue"
	case "duplicate":
		return n + " recorded twice"
	case "overpaid":
		return n + " paid too much"
	case "void_paid":
		return n + " paid for a void invoice"
	case "fee":
		return n + " more in fees than agreed"
	case "rider_owes":
		return n + " a rider owes"
	case "stock_short":
		return n + " sold beyond the stock"
	case "stock_negative":
		return n + " of stock below zero"
	case "stock_count":
		return n + " missing at a count"
	case "payout_late":
		return n + " not paid out on time"
	case "payout_missing":
		return n + " you did not get"
	case "sale_missing":
		return n + " of a sale you did not get"
	case "not_paid_out":
		return n + " left out of your payouts"
	}
	return n + " may be leaking"
}

func cardOfLeak(l leaks.Leak) leakCard {
	return leakCard{LeakID: l.ID, Kind: l.Kind, Title: leakTitle(l.Kind, l.AmountKobo), AmountKobo: l.AmountKobo, Detail: l.Detail, EntryID: l.EntryID, Status: l.Status,
		RecoveredKobo: l.RecoveredKobo, AssignedTo: l.AssignedTo, ClosedAt: l.ClosedAt, ClosedBy: l.ClosedBy}
}

// LeakOpened is the leak detector's Opened: the leaks one look opened,
// sent as cards to the Taskiem chat of each person who sees leaks.
func (s *Server) LeakOpened(ctx context.Context, tenant uuid.UUID, opened []leaks.Leak) {
	if len(opened) == 0 {
		return
	}
	var on bool
	var readers []uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		if on, err = chatToolsOn(ctx, tx, tenant); err != nil || !on {
			return err
		}
		readers, err = moneydigest.Readers(ctx, tx, tenant)
		return err
	}); err != nil {
		s.Logger.Warn("chat: the leak cards", "tenant", tenant, "err", err)
		return
	}
	if !on || len(readers) == 0 {
		return
	}
	cards, more := leakCardsOf(opened)
	for _, u := range readers {
		for _, c := range cards {
			b, _ := json.Marshal(c)
			s.keepHistory(ctx, tenant, u, "web", false, "leak", string(b), nil)
		}
		if more != nil {
			b, _ := json.Marshal(more)
			s.keepHistory(ctx, tenant, u, "web", false, "leak", string(b), nil)
		}
	}
}

// leakCardsOf is what one look's leaks become: a card for each of the
// largest leakCardsAtOnce, and, past them, one card for the rest.
func leakCardsOf(opened []leaks.Leak) ([]leakCard, *leakCard) {
	list := append([]leaks.Leak(nil), opened...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].AmountKobo > list[j].AmountKobo })
	var cards []leakCard
	for i, l := range list {
		if i == leakCardsAtOnce {
			break
		}
		cards = append(cards, cardOfLeak(l))
	}
	if len(list) <= leakCardsAtOnce {
		return cards, nil
	}
	more := &leakCard{More: len(list) - leakCardsAtOnce}
	for _, l := range list[leakCardsAtOnce:] {
		more.AmountKobo += l.AmountKobo
	}
	return cards, more
}

// attachLeakState writes each leak card as its leak stands now, for a
// person who sees leaks: its amount and detail (a part payment moves
// them), whether it is open, how it was closed and by whom.
func attachLeakState(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	if !p.Can(PermInvoiceRead) {
		return nil
	}
	cards := map[int]leakCard{}
	var ids []uuid.UUID
	for i, m := range msgs {
		if m.Kind != "leak" {
			continue
		}
		var c leakCard
		if json.Unmarshal([]byte(m.Text), &c) != nil || c.LeakID == uuid.Nil {
			continue
		}
		cards[i] = c
		ids = append(ids, c.LeakID)
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT l.id, l.kind, l.amount_kobo, l.detail, l.status, l.assigned_to, l.recovered_kobo, l.closed_at, COALESCE(l.closed_by, ''), COALESCE(u.name, ''), COALESCE(au.name, '')
		FROM money_leaks l LEFT JOIN memberships ms ON ms.tenant_id = l.tenant_id AND ms.user_id::text = l.closed_by
		LEFT JOIN users u ON u.id = ms.user_id
		LEFT JOIN memberships am ON am.tenant_id = l.tenant_id AND am.user_id = l.assigned_to
		LEFT JOIN users au ON au.id = am.user_id
		WHERE l.tenant_id = $1 AND l.id = ANY ($2)`, p.TenantID, ids)
	if err != nil {
		return err
	}
	now := map[uuid.UUID]leakCard{}
	for rows.Next() {
		var c leakCard
		if err := rows.Scan(&c.LeakID, &c.Kind, &c.AmountKobo, &c.Detail, &c.Status, &c.AssignedTo, &c.RecoveredKobo, &c.ClosedAt, &c.ClosedBy, &c.ClosedByName, &c.AssignedName); err != nil {
			rows.Close()
			return err
		}
		c.Title = leakTitle(c.Kind, c.AmountKobo)
		now[c.LeakID] = c
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for i, c := range cards {
		if n, ok := now[c.LeakID]; ok {
			b, _ := json.Marshal(n)
			msgs[i].Text = string(b)
		}
	}
	return nil
}

// reopenLeak serves POST /v1/money/leaks/{id}/reopen: a close undone,
// within 24 hours of it (leaks.Reopen), with the same right as closing.
func (s *Server) reopenLeak(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var l leaks.Leak
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if l, err = leaks.Reopen(r.Context(), tx, p.TenantID, id, p.Actor(), time.Now()); err != nil {
			return leakErr(err)
		}
		return auditTx(r, tx, "money.leak_reopened", id.String(), nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

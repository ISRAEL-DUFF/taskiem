package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Pay together (docs/spec/pay-together.md), phase 1: a bill a group pays
// together (togethers), and each unit's share of it (together_shares). What
// was asked never changes: another amount is another bill. A unit is a flat;
// in phase 1 every unit is one member.
//
// Every writer holds the group's row first when a person asks (groupTx), then
// the bill's (lockTogether): a share landing, the bill ending and money going
// back each see the others' work, whole.

// togetherMaxOpen is how many bills a group collects for at once.
const togetherMaxOpen = 20

// togetherPerHour is how many bills one person asks for in an hour.
const togetherPerHour = 20

// The states of a bill, and of a share of it.
const (
	togetherCollecting = "collecting"
	togetherComplete   = "complete"
	togetherReturning  = "returning"
	togetherReturned   = "returned"

	shareAsked     = "asked"
	sharePaid      = "paid"
	shareReturning = "returning"
	shareReturned  = "returned"
)

// togetherRow is a bill as kept.
type togetherRow struct {
	ID        uuid.UUID
	Asker     *uuid.UUID
	Title     string
	Total     int64
	State     string
	Why       *string
	CreatedAt time.Time
}

// togetherTx is a bill of the money space in scope; lock holds it.
func togetherTx(ctx context.Context, tx pgx.Tx, space, id uuid.UUID, lock bool) (togetherRow, error) {
	q := `SELECT id, asker_id, title, total_kobo, state, why, created_at FROM togethers WHERE id = $1 AND tenant_id = $2`
	if lock {
		q += ` FOR UPDATE`
	}
	var b togetherRow
	err := tx.QueryRow(ctx, q, id, space).Scan(&b.ID, &b.Asker, &b.Title, &b.Total, &b.State, &b.Why, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = errDoorNone
	}
	return b, err
}

func (b togetherRow) open() bool { return b.State == togetherCollecting || b.State == togetherComplete }

// togetherAsk is a bill asked for: shares left out, everyone in the group
// pays the same.
type togetherAsk struct {
	Title     string              `json:"title"`
	TotalKobo int64               `json:"total_kobo"`
	Shares    []togetherAskedFrom `json:"shares,omitempty"`
}

type togetherAskedFrom struct {
	PersonID   uuid.UUID `json:"person_id"`
	AmountKobo int64     `json:"amount_kobo"`
}

// askTogether is POST /v1/me/groups/{id}/togethers {title, total_kobo,
// shares?}: a bill for the group to pay together, asked by any member, once
// per Idempotency-Key. 400 title, amount, shares; 409 not_open (no wallet
// yet), too_big (over what the group's wallet can move at once, said before
// anyone pays), too_many.
func (s *Server) askTogether(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	var in togetherAsk
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	key, ok := s.youRequestKey(w, r)
	if !ok {
		return
	}
	if !s.togetherOn() {
		s.payFail(w, r, errTogetherOff)
		return
	}
	in.Title = strings.Join(strings.Fields(in.Title), " ")
	if in.Title == "" || len([]rune(in.Title)) > 60 || strings.ContainsRune(in.Title, 0) {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "title", "Say what it is for, in up to 60 letters."))
		return
	}
	group := chi.URLParam(r, "id")
	space, err := s.groupSpaceOf(ctx, p.UserID, group)
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	if !s.limiter("together-ask:"+p.UserID.String(), time.Hour/togetherPerHour, togetherPerHour).Allow() {
		s.payFail(w, r, refusePay(http.StatusTooManyRequests, "slow_down", "You asked many times just now. Wait a little, then ask again."))
		return
	}
	id, made, err := s.makeTogether(ctx, p.UserID, space, group, key, in)
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	out, err := s.togetherOf(ctx, p.UserID, group, id.String())
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	status := http.StatusOK
	if made {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]any{"together": out})
}

// groupSpaceOf is the money space of a group the person is in now:
// not_open when it has none.
func (s *Server) groupSpaceOf(ctx context.Context, person uuid.UUID, group string) (uuid.UUID, error) {
	var space uuid.UUID
	err := s.peopleTx(ctx, person, func(tx pgx.Tx) error {
		g, err := groupTx(ctx, tx, person, group, false)
		if err != nil {
			return err
		}
		if !g.current() {
			return errGroupLeft
		}
		if space, _, err = groupSpaceTx(ctx, tx, g.ID, nil); err == nil && space == uuid.Nil {
			err = errTogetherNotOpen
		}
		return err
	})
	return space, err
}

// makeTogether writes a bill and its shares; made is false when key made it
// before.
func (s *Server) makeTogether(ctx context.Context, person, space uuid.UUID, group, key string, in togetherAsk) (id uuid.UUID, made bool, err error) {
	sum := youRequestSum(in)
	err = s.groupMoneyTx(ctx, person, space, func(tx pgx.Tx) error {
		// The group's row held: who is in it does not change meanwhile, and
		// the same key twice at once is one bill.
		g, err := groupTx(ctx, tx, person, group, true)
		if err != nil {
			return err
		}
		if key != "" {
			var was string
			err := tx.QueryRow(ctx, `SELECT id, request_sum FROM togethers WHERE tenant_id = $1 AND asker_id = $2 AND request_key = $3`, space, person, key).Scan(&id, &was)
			switch {
			case err == nil && was != sum:
				return refusePay(http.StatusConflict, "key_reused", "That key was used for another bill: for a new one, start again.")
			case err == nil:
				return nil
			case !errors.Is(err, pgx.ErrNoRows):
				return err
			}
		}
		if err := g.changeable(); err != nil {
			return err
		}
		wl, err := groupWalletTx(ctx, tx, space)
		if err != nil {
			return err
		}
		if err := wl.ready(s.receiveMode()); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT person_id FROM group_members WHERE group_id = $1 AND left_at IS NULL ORDER BY joined_at, person_id`, g.ID)
		if err != nil {
			return err
		}
		members, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		shares, err := togetherShares(in, members)
		if err != nil {
			return err
		}
		// What the wallet cannot move at once could neither be paid out nor
		// given back: said now, before anyone pays (§3.2).
		if l, ok := walletTiers[wl.Tier]; ok && in.TotalKobo > l.PaymentKobo {
			return refusePay(http.StatusConflict, "too_big", "This group can pay up to "+invoicing.Naira(l.PaymentKobo)+" at once for now.")
		}
		var open int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM togethers WHERE tenant_id = $1 AND state IN ('collecting', 'complete')`, space).Scan(&open); err != nil {
			return err
		}
		if open >= togetherMaxOpen {
			return refusePay(http.StatusConflict, "too_many", "This group is paying for many things already. Finish or cancel one first.")
		}
		id, made = uuid.Must(uuid.NewV7()), true
		if _, err := tx.Exec(ctx, `INSERT INTO togethers (id, tenant_id, asker_id, title, total_kobo, request_key, request_sum) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)`,
			id, space, person, in.Title, in.TotalKobo, key, sum); err != nil {
			return err
		}
		for i, sh := range shares {
			unit, err := memberUnitTx(ctx, tx, space, sh.PersonID, i)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO together_shares (id, tenant_id, together_id, unit_id, amount_kobo) VALUES ($1, $2, $3, $4, $5)`,
				uuid.Must(uuid.NewV7()), space, id, unit, sh.AmountKobo); err != nil {
				return err
			}
		}
		return groupMoneyAuditTx(ctx, tx, space, person, "together.ask", id.String(), map[string]any{"total_kobo": in.TotalKobo, "shares": len(shares)})
	})
	return id, made, err
}

// togetherShares are who pays what: as asked, or everyone the same in whole
// naira, what is left over ₦1 each to the first, so that they always add up
// to the whole.
func togetherShares(in togetherAsk, members []uuid.UUID) ([]togetherAskedFrom, error) {
	if in.TotalKobo < 100 || in.TotalKobo%100 != 0 || in.TotalKobo > 1_000_000_000_00 {
		return nil, refusePay(http.StatusBadRequest, "amount", "Give the whole amount, in naira.")
	}
	out := in.Shares
	if len(out) == 0 {
		n := int64(len(members))
		naira := in.TotalKobo / 100
		if naira < n {
			return nil, refusePay(http.StatusBadRequest, "amount", "That is less than ₦1 each.")
		}
		for i, m := range members {
			each := naira / n
			if int64(i) < naira%n {
				each++
			}
			out = append(out, togetherAskedFrom{PersonID: m, AmountKobo: each * 100})
		}
	}
	if len(out) < 2 {
		return nil, refusePay(http.StatusBadRequest, "shares", "It takes two or more to pay together.")
	}
	var sum int64
	seen := map[uuid.UUID]bool{}
	for _, sh := range out {
		switch {
		case !slices.Contains(members, sh.PersonID):
			return nil, refusePay(http.StatusBadRequest, "shares", "Someone you picked is not in this group.")
		case seen[sh.PersonID]:
			return nil, refusePay(http.StatusBadRequest, "shares", "Someone is picked twice.")
		case sh.AmountKobo < 100 || sh.AmountKobo%100 != 0 || sh.AmountKobo > in.TotalKobo:
			return nil, refusePay(http.StatusBadRequest, "shares", "Each share is ₦1 or more, in whole naira.")
		}
		seen[sh.PersonID] = true
		sum += sh.AmountKobo
	}
	if sum != in.TotalKobo {
		return nil, refusePay(http.StatusBadRequest, "shares", "The shares come to "+invoicing.Naira(sum)+", and the whole is "+invoicing.Naira(in.TotalKobo)+".")
	}
	return out, nil
}

// memberUnitTx is the unit that is one member, made the first time.
func memberUnitTx(ctx context.Context, tx pgx.Tx, space, person uuid.UUID, position int) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT u.id FROM group_units u JOIN group_unit_people p ON p.unit_id = u.id WHERE u.tenant_id = $1 AND p.person_id = $2 AND u.label IS NULL AND u.removed_at IS NULL
		ORDER BY u.created_at LIMIT 1`, space, person).Scan(&id)
	if err == nil || !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	id = uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO group_units (id, tenant_id, position) VALUES ($1, $2, $3)`, id, space, position); err != nil {
		return id, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO group_unit_people (tenant_id, unit_id, person_id) VALUES ($1, $2, $3)`, space, id, person)
	return id, err
}

// --- what a person sees of a bill ---

// togetherView is a bill as the person sees it. Who has not paid is seen by
// everyone in the group (Q1); what anyone's wallet holds, or why their money
// is slow to go back, by nobody but them.
type togetherView struct {
	ID        uuid.UUID `json:"id"`
	GroupID   uuid.UUID `json:"group_id"`
	Title     string    `json:"title"`
	TotalKobo int64     `json:"total_kobo"`
	// PaidKobo: what came in and is still here for it.
	PaidKobo int64 `json:"paid_kobo"`
	// State: collecting, complete, returning or returned; Why it gives the
	// money back: cancelled, group_closed.
	State     string           `json:"state"`
	Why       string           `json:"why,omitempty"`
	AskedBy   string           `json:"asked_by"`
	Mine      bool             `json:"mine"`
	CreatedAt time.Time        `json:"created_at"`
	Shares    []togetherShareV `json:"shares"`
	// Back: the person's own money going back to them.
	Back []togetherBackV `json:"back"`
	// Can: pay, cancel.
	Can []string `json:"can"`
}

type togetherShareV struct {
	UnitID uuid.UUID `json:"unit_id"`
	// Name: the flat, or the member.
	Name       string     `json:"name"`
	AmountKobo int64      `json:"amount_kobo"`
	State      string     `json:"state"`
	PaidBy     string     `json:"paid_by,omitempty"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	Mine       bool       `json:"mine"`
}

// togetherBackV is the person's own money going back.
type togetherBackV struct {
	AmountKobo int64 `json:"amount_kobo"`
	// State: going (on its way, or waiting for its turn), back (it is in
	// their wallet), or stuck (support has it).
	State string `json:"state"`
	// Reason: ended, late (it came after the end) or twice.
	Reason string     `json:"reason"`
	SentAt *time.Time `json:"sent_at,omitempty"`
}

// getTogether is GET /v1/me/groups/{id}/togethers/{together}: for the
// group's members, and for who paid into it and left since, who sees their
// own part only.
func (s *Server) getTogether(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := s.togetherOf(r.Context(), person, chi.URLParam(r, "id"), chi.URLParam(r, "together"))
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"together": out})
}

// togetherReach is a group's bill the person may see: its money space, and
// their membership.
func (s *Server) togetherReach(ctx context.Context, person uuid.UUID, group, together string) (space, groupID, id uuid.UUID, member bool, err error) {
	if groupID, err = uuid.Parse(group); err == nil {
		id, err = uuid.Parse(together)
	}
	if err != nil {
		return space, groupID, id, false, errDoorNone
	}
	err = s.peopleTx(ctx, person, func(tx pgx.Tx) error {
		var err error
		if space, member, err = groupSpaceTx(ctx, tx, groupID, &id); err == nil && space == uuid.Nil {
			err = errDoorNone
		}
		return err
	})
	return space, groupID, id, member, err
}

func (s *Server) togetherOf(ctx context.Context, person uuid.UUID, group, together string) (togetherView, error) {
	var v togetherView
	space, groupID, id, member, err := s.togetherReach(ctx, person, group, together)
	if err != nil {
		return v, err
	}
	err = s.groupMoneyTx(ctx, person, space, func(tx pgx.Tx) error {
		b, err := togetherTx(ctx, tx, space, id, false)
		if err != nil {
			return err
		}
		admin := false
		if member {
			g, err := groupTx(ctx, tx, person, group, false)
			if err != nil {
				return err
			}
			admin = g.admin()
		}
		v, err = s.togetherViewTx(ctx, tx, person, b, member, admin)
		v.GroupID = groupID
		return err
	})
	return v, err
}

func (s *Server) togetherViewTx(ctx context.Context, tx pgx.Tx, person uuid.UUID, b togetherRow, member, admin bool) (togetherView, error) {
	v := togetherView{ID: b.ID, Title: b.Title, TotalKobo: b.Total, State: b.State, Why: deref(b.Why), CreatedAt: b.CreatedAt,
		Mine: b.Asker != nil && *b.Asker == person, Shares: []togetherShareV{}, Back: []togetherBackV{}, Can: []string{}}
	type share struct {
		unit   uuid.UUID
		label  *string
		people []uuid.UUID
		amount int64
		state  string
		by     *uuid.UUID
		at     *time.Time
	}
	rows, err := tx.Query(ctx, `SELECT h.unit_id, u.label, ARRAY(SELECT p.person_id FROM group_unit_people p WHERE p.unit_id = u.id ORDER BY p.person_id), h.amount_kobo, h.state, h.paid_by, h.paid_at
		FROM together_shares h JOIN group_units u ON u.id = h.unit_id WHERE h.together_id = $1 ORDER BY u.position, h.id`, b.ID)
	if err != nil {
		return v, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (share, error) {
		var h share
		return h, r.Scan(&h.unit, &h.label, &h.people, &h.amount, &h.state, &h.by, &h.at)
	})
	if err != nil {
		return v, err
	}
	var ids []uuid.UUID
	if b.Asker != nil {
		ids = append(ids, *b.Asker)
	}
	for _, h := range list {
		ids = append(ids, h.people...)
		if h.by != nil {
			ids = append(ids, *h.by)
		}
	}
	names, _, err := s.groupNamesTx(ctx, tx, person, ids)
	if err != nil {
		return v, err
	}
	name := func(id *uuid.UUID) string {
		if id == nil {
			return peopleGoneName
		}
		return names[*id]
	}
	v.AskedBy = name(b.Asker)
	asked := false
	for _, h := range list {
		if h.state == sharePaid {
			v.PaidKobo += h.amount
		}
		asked = asked || h.state == shareAsked
		paidByMe := h.by != nil && *h.by == person
		if !member && !paidByMe {
			continue // they left: their own part only
		}
		x := togetherShareV{UnitID: h.unit, Name: deref(h.label), AmountKobo: h.amount, State: h.state, PaidAt: h.at, Mine: slices.Contains(h.people, person)}
		if x.Name == "" {
			var who *uuid.UUID
			if len(h.people) > 0 {
				who = &h.people[0]
			}
			x.Name = name(who)
		}
		if h.at != nil {
			x.PaidBy = name(h.by)
		}
		v.Shares = append(v.Shares, x)
	}
	backs, err := tx.Query(ctx, `SELECT amount_kobo, CASE state WHEN 'sent' THEN 'back' WHEN 'stuck' THEN 'stuck' ELSE 'going' END, reason, sent_at
		FROM together_backs WHERE together_id = $1 AND person_id = $2 ORDER BY created_at, id`, b.ID, person)
	if err != nil {
		return v, err
	}
	if v.Back, err = pgx.CollectRows(backs, pgx.RowToStructByPos[togetherBackV]); err != nil {
		return v, err
	}
	v.Back = nonNil(v.Back)
	if member && asked && b.State == togetherCollecting && s.togetherOn() {
		v.Can = append(v.Can, "pay")
	}
	if member && b.open() && (v.Mine || admin) {
		v.Can = append(v.Can, "cancel")
	}
	return v, nil
}

// --- ending a bill ---

// cancelTogether is POST /v1/me/groups/{id}/togethers/{together}/cancel, by
// who asked or an admin of the group: nobody pays into it any more, and what
// each paid goes back to the wallet it came from. Cancelled already, it
// answers as it stands. It never looks at the switch.
func (s *Server) cancelTogether(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	group, together := chi.URLParam(r, "id"), chi.URLParam(r, "together")
	space, _, id, member, err := s.togetherReach(ctx, p.UserID, group, together)
	if err == nil && !member {
		err = errGroupLeft
	}
	var backs []uuid.UUID
	if err == nil {
		err = s.groupMoneyTx(ctx, p.UserID, space, func(tx pgx.Tx) error {
			backs = nil
			g, err := groupTx(ctx, tx, p.UserID, group, true)
			if err != nil {
				return err
			}
			b, err := togetherTx(ctx, tx, space, id, true)
			if err != nil {
				return err
			}
			if !g.admin() && (b.Asker == nil || *b.Asker != p.UserID) {
				return refusePay(http.StatusForbidden, "not_yours", "Only who asked, or an admin of the group, can cancel this.")
			}
			if !b.open() {
				return nil
			}
			backs, err = endTogetherTx(ctx, tx, space, b, "cancelled", p.UserID)
			return err
		})
	}
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	s.sendTogetherBacksNow(ctx, space, backs)
	out, err := s.togetherOf(ctx, p.UserID, group, together)
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"together": out})
}

// endTogetherTx ends bill b, which the caller holds and is still open: every
// share paid goes back to who paid it. With nothing in it, it is over at
// once. Answers the returns to send. by is uuid.Nil when Taskiem ends it.
func endTogetherTx(ctx context.Context, tx pgx.Tx, space uuid.UUID, b togetherRow, why string, by uuid.UUID) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT id, payment_id, paid_by, paid_from, amount_kobo FROM together_shares WHERE together_id = $1 AND state = 'paid' ORDER BY id`, b.ID)
	if err != nil {
		return nil, err
	}
	type paid struct {
		share, payment uuid.UUID
		person         *uuid.UUID
		space          uuid.UUID
		amount         int64
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (paid, error) {
		var x paid
		return x, r.Scan(&x.share, &x.payment, &x.person, &x.space, &x.amount)
	})
	if err != nil {
		return nil, err
	}
	var backs []uuid.UUID
	for _, x := range list {
		id, err := oweTogetherBackTx(ctx, tx, space, togetherBack{Together: b.ID, Share: x.share, Payment: x.payment, Person: x.person, To: x.space, Amount: x.amount, Reason: "ended"})
		if err != nil {
			return nil, err
		}
		backs = append(backs, id)
		if _, err := tx.Exec(ctx, `UPDATE together_shares SET state = 'returning' WHERE id = $1`, x.share); err != nil {
			return nil, err
		}
	}
	state := togetherReturned
	if len(backs) > 0 {
		state = togetherReturning
	}
	var who *uuid.UUID
	if by != uuid.Nil {
		who = &by
	}
	if _, err := tx.Exec(ctx, `UPDATE togethers SET state = $2, state_since = now(), why = $3, ended_by = $4 WHERE id = $1`, b.ID, state, why, who); err != nil {
		return nil, err
	}
	return backs, groupMoneyAuditTx(ctx, tx, space, by, "together.end", b.ID.String(), map[string]any{"why": why, "back": len(backs)})
}

// endTogetherGone ends a bill whose group is gone, or was closed by Taskiem's
// moderators: what came in goes back to who paid it.
func (s *Server) endTogetherGone(ctx context.Context, space, id uuid.UUID, why string) error {
	var backs []uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{space}, func(tx pgx.Tx) error {
		backs = nil
		b, err := togetherTx(ctx, tx, space, id, true)
		if err != nil || !b.open() {
			return err
		}
		backs, err = endTogetherTx(ctx, tx, space, b, why, uuid.Nil)
		return err
	}); err != nil {
		return err
	}
	s.sendTogetherBacksNow(ctx, space, backs)
	return nil
}

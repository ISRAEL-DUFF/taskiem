package api

import (
	"context"
	"errors"
	"math/bits"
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

// Pay together (docs/spec/pay-together.md): a bill a group pays together
// (togethers), and each unit's share of it (together_shares). What was asked
// never changes, nor who it pays: another amount is another bill. A unit is a
// flat, or one member where the group is not a building (together_units.go).
//
// It collects until every share is in, then waits for two people to agree
// (together_yes.go), and is sent (together_out.go). Not complete by its day it
// is short, until who asked says what then (together_choose.go). Each step is
// told to whom it concerns (together_tell.go).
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
	togetherShort      = "short"
	togetherWaitingYes = "waiting_yes"
	togetherSending    = "sending"
	togetherDone       = "done"
	togetherStuck      = "stuck"
	togetherReturning  = "returning"
	togetherReturned   = "returned"

	shareAsked     = "asked"
	shareLeftOut   = "left_out"
	sharePaid      = "paid"
	shareReturning = "returning"
	shareReturned  = "returned"
)

// togetherRow is a bill as kept.
type togetherRow struct {
	ID    uuid.UUID
	Asker *uuid.UUID
	Title string
	What  string
	// Total is what all pay: Pay, what they get, and Fee, what the bank may
	// take on top.
	Total, Fee int64
	Pay        *int64
	State      string
	Since      time.Time
	Why        *string
	CreatedAt  time.Time
	Due        time.Time
	Extended   int
	Photo      *uuid.UUID
	Message    *uuid.UUID
	RemindedAt *time.Time
	PayeeKind  *string
	PayeeName  *string
	PayeeBank  *string
	PayeeLast4 *string
	// PayeePerson is who of the group it goes to, as far as is known.
	PayeePerson *uuid.UUID
}

// togetherTx is a bill of the money space in scope; lock holds it.
func togetherTx(ctx context.Context, tx pgx.Tx, space, id uuid.UUID, lock bool) (togetherRow, error) {
	q := `SELECT id, asker_id, title, what, total_kobo, fee_kobo, pay_kobo, state, state_since, why, created_at, due_on, extended, photo_message, message_id, reminded_at,
		payee_kind, payee_name, payee_bank, payee_last4, payee_person FROM togethers WHERE id = $1 AND tenant_id = $2`
	if lock {
		q += ` FOR UPDATE`
	}
	rows, err := tx.Query(ctx, q, id, space)
	if err != nil {
		return togetherRow{}, err
	}
	b, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[togetherRow])
	if errors.Is(err, pgx.ErrNoRows) {
		err = errDoorNone
	}
	return b, err
}

// open: nothing was sent and nothing is going back, so it may still be
// ended.
func (b togetherRow) open() bool {
	return b.State == togetherCollecting || b.State == togetherShort || b.State == togetherWaitingYes || b.State == togetherStuck
}

// seenBy: a member sees what was asked since they joined, as with messages;
// an admin all of it.
func (b togetherRow) seenBy(g groupRow) bool {
	return g.current() && (g.admin() || !b.CreatedAt.Before(g.JoinedAt))
}

// takes: shares may still be paid.
func (b togetherRow) takes() bool { return b.State == togetherCollecting || b.State == togetherShort }

// togetherDays is how long a bill collects for unless a day is given, and
// togetherMaxDays how far that day may be.
const (
	togetherDays    = 7
	togetherMaxDays = 60
)

var togetherWhats = []string{"water", "repair", "security", "event", "trip", "gift", "other"}

// togetherAsk is a bill asked for. AmountKobo is what who it pays gets; the
// bank's fee, where there is one, is on top (togetherFeeKobo). Shares left
// out, every unit (or everyone in the group) pays the same; with no amounts,
// those named do.
type togetherAsk struct {
	What       string              `json:"what"`
	Title      string              `json:"title"`
	AmountKobo int64               `json:"amount_kobo"`
	Payee      togetherPayeeIn     `json:"payee"`
	Shares     []togetherAskedFrom `json:"shares,omitempty"`
	// DueOn is the day to pay by, 2027-01-09; a week from now without one.
	DueOn string `json:"due_on,omitempty"`
	// PhotoMessageID is the photo of the bill or the quote: a picture the one
	// asking sent in the group.
	PhotoMessageID *uuid.UUID `json:"photo_message_id,omitempty"`
}

type togetherAskedFrom struct {
	UnitID     uuid.UUID `json:"unit_id,omitempty"`
	PersonID   uuid.UUID `json:"person_id,omitempty"`
	AmountKobo int64     `json:"amount_kobo,omitempty"`
}

// askTogether is POST /v1/me/groups/{id}/togethers: a bill for the group to
// pay together, asked by any member (or its admins, where they said so), once
// per Idempotency-Key, with its card in the group. 400 what, title, amount,
// due_on, payee, shares, photo; 403 admins_only; 409 not_open (no wallet
// yet), units (nobody said whether the group is a building), yeses (too few to
// agree), too_big (over what the group's wallet can move at once, said before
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
	if !slices.Contains(togetherWhats, in.What) {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "what", "Say what it is for: water, a repair, security, an event, a trip, a gift or something else."))
		return
	}
	if in.AmountKobo < 100 || in.AmountKobo%100 != 0 || in.AmountKobo > 1_000_000_000_00 {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "amount", "Give the whole amount, in naira."))
		return
	}
	today := remindDay(s.staffNow())
	due := today.AddDate(0, 0, togetherDays)
	if in.DueOn != "" {
		d, err := time.Parse(time.DateOnly, in.DueOn)
		if err != nil || d.Before(today) || d.After(today.AddDate(0, 0, togetherMaxDays)) {
			s.payFail(w, r, refusePay(http.StatusBadRequest, "due_on", "Pick a day from today to two months from now."))
			return
		}
		due = d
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
	payee, err := s.togetherPayeeOf(ctx, p.UserID, space, group, in.Payee)
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	id, made, err := s.makeTogether(ctx, p.UserID, space, group, key, in, payee, due)
	if err == nil {
		err = s.postTogetherCard(ctx, p.UserID, space, group, id, in.Title)
	}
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

// postTogetherCard puts a bill's card in the group, once. Where it cannot be
// (only admins post there), the bill ends, as nobody would see it.
func (s *Server) postTogetherCard(ctx context.Context, person, space uuid.UUID, group string, id uuid.UUID, title string) error {
	d := peopleDraft{kind: "card", clientID: "together:" + id.String(), card: &peopleCard{Type: "together", Title: "Pay together: " + title, TogetherID: &id}}
	m, _, err := s.groupSend(ctx, person, group, d, nil)
	if err != nil {
		if e := s.endTogetherBy(context.WithoutCancel(ctx), space, id, "cancelled", func(b togetherRow) bool { return b.Message == nil && b.State == togetherCollecting }); e != nil {
			s.warn("together: ending a bill whose card was not posted", "err", e)
		}
		return err
	}
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE togethers SET message_id = $2 WHERE id = $1 AND message_id IS NULL`, id, m.ID)
		return err
	})
}

// makeTogether writes a bill and its shares; made is false when key made it
// before.
func (s *Server) makeTogether(ctx context.Context, person, space uuid.UUID, group, key string, in togetherAsk, payee togetherPayee, due time.Time) (id uuid.UUID, made bool, err error) {
	sum := youRequestSum(in)
	err = s.groupMoneyTx(ctx, person, space, func(tx pgx.Tx) error {
		made = false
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
		building, onlyAdmins, err := groupSaidTx(ctx, tx, space)
		if err != nil {
			return err
		}
		if onlyAdmins && !g.admin() {
			return refusePay(http.StatusForbidden, "admins_only", "Only an admin of this group asks for money.")
		}
		if building == nil {
			return refusePay(http.StatusConflict, "units", "Say first who pays a share: each person, or each flat, shop or house.")
		}
		if in.PhotoMessageID != nil {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM group_messages WHERE group_id = $1 AND id = $2 AND sender_id = $3 AND kind = 'media' AND deleted_at IS NULL AND attachment->>'kind' = 'photo')`,
				g.ID, *in.PhotoMessageID, person).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return refusePay(http.StatusBadRequest, "photo", "Send the photo in the group first.")
			}
		}
		people, err := groupPeopleTx(ctx, tx, space)
		if err != nil {
			return err
		}
		units, err := groupUnitsTx(ctx, tx, space)
		if err != nil {
			return err
		}
		if !*building {
			units = nil
			for i, m := range people {
				id, err := memberUnitTx(ctx, tx, space, m.ID, i)
				if err != nil {
					return err
				}
				units = append(units, groupUnitRow{ID: id, People: []uuid.UUID{m.ID}})
			}
		}
		total := in.AmountKobo + payee.Fee
		shares, err := togetherShares(in.Shares, total, units, *building)
		if err != nil {
			return err
		}
		if err := togetherCanAgree(person, payee.Person, units, shares); err != nil {
			return err
		}
		// What the wallet cannot move at once could neither be paid out nor
		// given back: said now, before anyone pays (§3.2).
		if l, ok := walletTiers[wl.Tier]; ok && total > l.PaymentKobo {
			return refusePay(http.StatusConflict, "too_big", "This group can pay up to "+invoicing.Naira(l.PaymentKobo-payee.Fee)+" at once for now.")
		}
		var open int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM togethers WHERE tenant_id = $1 AND state IN ('collecting', 'short', 'waiting_yes', 'stuck')`, space).Scan(&open); err != nil {
			return err
		}
		if open >= togetherMaxOpen {
			return refusePay(http.StatusConflict, "too_many", "This group is paying for many things already. Finish or cancel one first.")
		}
		id, made = uuid.Must(uuid.NewV7()), true
		var sealed map[string]any
		if payee.Number != "" {
			if sealed, err = s.Store.PII.SealTx(ctx, tx, space, "account_number", payee.Number); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO togethers (id, tenant_id, asker_id, title, total_kobo, request_key, request_sum, what, pay_kobo, fee_kobo, payee_kind, payee_name, payee_bank, payee_code, payee_last4,
			payee_sealed, payee_person, payee_tenant, due_on, photo_message)
			VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9, $10, $11, $12, NULLIF($13, ''), NULLIF($14, ''), NULLIF($15, ''), $16, $17, $18, $19, $20)`,
			id, space, person, in.Title, total, key, sum, in.What, in.AmountKobo, payee.Fee, payee.Kind, payee.Name, payee.Bank, payee.Code, last4Of(payee.Number), sealed, payee.Person, payee.Space, due, in.PhotoMessageID); err != nil {
			return err
		}
		for _, sh := range shares {
			if _, err := tx.Exec(ctx, `INSERT INTO together_shares (id, tenant_id, together_id, unit_id, amount_kobo) VALUES ($1, $2, $3, $4, $5)`,
				uuid.Must(uuid.NewV7()), space, id, sh.Unit, sh.Amount); err != nil {
				return err
			}
		}
		return groupMoneyAuditTx(ctx, tx, space, person, "together.ask", id.String(), map[string]any{"what": in.What, "total_kobo": total, "fee_kobo": payee.Fee, "to": payee.Kind, "shares": len(shares)})
	})
	return id, made, err
}

func last4Of(number string) string {
	if len(number) < 4 {
		return ""
	}
	return number[len(number)-4:]
}

// togetherShare is what one unit pays.
type togetherShare struct {
	Unit   uuid.UUID
	Amount int64
}

// togetherSplit is total in n parts in whole naira, what is left over ₦1 each
// to the first, so that they always add up to it; nil when that is less than
// ₦1 each.
func togetherSplit(total int64, n int) []int64 {
	naira := total / 100
	if n == 0 || naira < int64(n) {
		return nil
	}
	out := make([]int64, n)
	for i := range out {
		out[i] = naira / int64(n) * 100
		if int64(i) < naira%int64(n) {
			out[i] += 100
		}
	}
	return out
}

// togetherShares are who pays what of total: as asked, or those named (every
// unit, when none is) the same.
func togetherShares(asked []togetherAskedFrom, total int64, units []groupUnitRow, building bool) ([]togetherShare, error) {
	bad := func(words string) ([]togetherShare, error) {
		return nil, refusePay(http.StatusBadRequest, "shares", words)
	}
	var out []togetherShare
	typed := 0
	for _, a := range asked {
		i := slices.IndexFunc(units, func(u groupUnitRow) bool {
			if building {
				return u.ID == a.UnitID
			}
			return u.People[0] == a.PersonID
		})
		switch {
		case i < 0 && building:
			return bad("One of those you picked is not there any more.")
		case i < 0:
			return bad("Someone you picked is not in this group.")
		case slices.ContainsFunc(out, func(x togetherShare) bool { return x.Unit == units[i].ID }):
			return bad("One of them is picked twice.")
		}
		if a.AmountKobo != 0 {
			typed++
		}
		out = append(out, togetherShare{units[i].ID, a.AmountKobo})
	}
	if len(asked) == 0 {
		for _, u := range units {
			out = append(out, togetherShare{Unit: u.ID})
		}
	}
	if len(out) < 2 {
		return bad("It takes two or more to pay together.")
	}
	if typed == 0 {
		each := togetherSplit(total, len(out))
		if each == nil {
			return nil, refusePay(http.StatusBadRequest, "amount", "That is less than ₦1 each.")
		}
		for i := range out {
			out[i].Amount = each[i]
		}
		return out, nil
	}
	var sum int64
	for _, x := range out {
		if x.Amount < 100 || x.Amount%100 != 0 || x.Amount > total {
			return bad("Each share is ₦1 or more, in whole naira.")
		}
		sum += x.Amount
	}
	if sum != total {
		return bad("The shares come to " + invoicing.Naira(sum) + ", and the whole is " + invoicing.Naira(total) + ".")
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
// is slow to go back, by nobody but them; that someone cannot pay yet, by who
// asked and by them.
type togetherView struct {
	ID      uuid.UUID `json:"id"`
	GroupID uuid.UUID `json:"group_id"`
	// MessageID is its card in the group, and PhotoMessageID the picture of
	// the bill or the quote there.
	MessageID      *uuid.UUID `json:"message_id,omitempty"`
	PhotoMessageID *uuid.UUID `json:"photo_message_id,omitempty"`
	What           string     `json:"what"`
	Title          string     `json:"title"`
	TotalKobo      int64      `json:"total_kobo"`
	// AmountKobo is what who it pays gets, and FeeKobo what the bank may take
	// on top, both in TotalKobo. What is left of the fee goes back.
	AmountKobo int64 `json:"amount_kobo"`
	FeeKobo    int64 `json:"fee_kobo"`
	// PaidKobo: what came in and is still here for it.
	PaidKobo int64 `json:"paid_kobo"`
	// State: collecting, short (its day passed), waiting_yes, sending, done,
	// stuck (the bank did not pay it), returning or returned. Why it gives the
	// money back: cancelled, given_back, silence, group_closed.
	State string `json:"state"`
	Why   string `json:"why,omitempty"`
	// EndsAt: when it ends by itself and the money goes back, if nobody does
	// anything.
	EndsAt *time.Time `json:"ends_at,omitempty"`
	// Waits is why the payment has not gone yet: limit (it goes tomorrow),
	// hold, or bank; StuckWhy why it did not: refused or reversed.
	Waits     string           `json:"waits,omitempty"`
	StuckWhy  string           `json:"stuck_why,omitempty"`
	SentAt    *time.Time       `json:"sent_at,omitempty"`
	Payee     *togetherPayeeV  `json:"payee,omitempty"`
	DueOn     string           `json:"due_on"`
	AskedBy   string           `json:"asked_by"`
	AskerID   *uuid.UUID       `json:"asker_id,omitempty"`
	Mine      bool             `json:"mine"`
	CreatedAt time.Time        `json:"created_at"`
	Building  bool             `json:"building"`
	Shares    []togetherShareV `json:"shares"`
	// Yeses: who agreed to send it, or not.
	Yeses []togetherYesV `json:"yeses"`
	// YesNeeded: how many more must agree.
	YesNeeded int `json:"yes_needed"`
	// Gap is what is missing, and what each that paid would add.
	Gap *togetherGapV `json:"gap,omitempty"`
	// MoreDaysLeft: how often it can still be given two more days.
	MoreDaysLeft int `json:"more_days_left"`
	// Careful says what to know before paying: new_group (younger than a
	// day), by_link (who asked came in by the group's link in the last day),
	// not_contact (who asked is not in the person's contacts).
	Careful []string `json:"careful"`
	// Back: the person's own money going back to them.
	Back []togetherBackV `json:"back"`
	// Can: pay, cancel, remind, cant, yes, no, more_days, share_gap,
	// give_back, again.
	Can []string `json:"can"`
}

type togetherPayeeV struct {
	// Kind: bank or wallet.
	Kind string `json:"kind"`
	// Name as the bank has it.
	Name  string `json:"name"`
	Bank  string `json:"bank,omitempty"`
	Last4 string `json:"last4,omitempty"`
	// Asker: it goes to who asked, so two others must agree.
	Asker bool `json:"asker"`
	// PersonID: who of the group it is, as far as is known.
	PersonID *uuid.UUID `json:"person_id,omitempty"`
}

type togetherShareV struct {
	ID     uuid.UUID `json:"id"`
	UnitID uuid.UUID `json:"unit_id"`
	// Name: the flat, or the member.
	Name string `json:"name"`
	// People: who lives there, or the member.
	People []togetherPerson `json:"people"`
	// Round: 1, or more for a part of what others did not pay.
	Round      int        `json:"round"`
	AmountKobo int64      `json:"amount_kobo"`
	State      string     `json:"state"`
	PaidBy     string     `json:"paid_by,omitempty"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	Mine       bool       `json:"mine"`
	// Cant: they said they cannot pay yet.
	Cant bool `json:"cant,omitempty"`
}

type togetherYesV struct {
	PersonID uuid.UUID `json:"person_id"`
	Name     string    `json:"name"`
	Yes      bool      `json:"yes"`
	At       time.Time `json:"at"`
	Mine     bool      `json:"mine"`
}

type togetherGapV struct {
	// Kobo is what is missing, of Units that did not pay; EachKobo the most
	// each of Payers adds.
	Kobo     int64 `json:"kobo"`
	Units    int   `json:"units"`
	Payers   int   `json:"payers"`
	EachKobo int64 `json:"each_kobo"`
}

// togetherBackV is the person's own money going back.
type togetherBackV struct {
	AmountKobo int64 `json:"amount_kobo"`
	// State: going (on its way, or waiting for its turn), back (it is in
	// their wallet), or stuck (support has it).
	State string `json:"state"`
	// Reason: ended, late (it came after the end), twice, or change (what was
	// left of the bank's fee).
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

// togetherOf is a bill as the person sees it.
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
		var g *groupRow
		if member {
			x, err := groupTx(ctx, tx, person, group, false)
			if err != nil {
				return err
			}
			if b.seenBy(x) {
				g = &x
			}
		}
		v, err = s.togetherViewTx(ctx, tx, person, space, b, g)
		v.GroupID = groupID
		if err == nil && g == nil && len(v.Shares)+len(v.Back) == 0 {
			err = errDoorNone // asked before they joined
		}
		return err
	})
	return v, err
}

// listTogethers is GET /v1/me/groups/{id}/togethers?cursor=: the group's
// bills, newest first, for its members: those asked since they joined.
func (s *Server) listTogethers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	before := uuid.Max
	if c := r.URL.Query().Get("cursor"); c != "" {
		if before, err = uuid.Parse(c); err != nil {
			writeErr(w, http.StatusBadRequest, "cursor is not one this list gave")
			return
		}
	}
	const page = 20
	out := struct {
		Togethers  []togetherView `json:"togethers"`
		NextCursor string         `json:"next_cursor,omitempty"`
	}{Togethers: []togetherView{}}
	group := chi.URLParam(r, "id")
	space, err := s.groupSpaceOf(ctx, person, group)
	var pr payRefused
	if errors.As(err, &pr) && pr.code == "not_open" {
		writeJSON(w, http.StatusOK, out)
		return
	}
	if err == nil {
		err = s.groupMoneyTx(ctx, person, space, func(tx pgx.Tx) error {
			g, err := groupTx(ctx, tx, person, group, false)
			if err != nil {
				return err
			}
			rows, err := tx.Query(ctx, `SELECT id FROM togethers WHERE tenant_id = $1 AND id < $2 AND ($4 OR created_at >= $5) ORDER BY id DESC LIMIT $3`, space, before, page+1, g.admin(), g.JoinedAt)
			if err != nil {
				return err
			}
			ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return err
			}
			if len(ids) > page {
				ids = ids[:page]
				out.NextCursor = ids[page-1].String()
			}
			for _, id := range ids {
				b, err := togetherTx(ctx, tx, space, id, false)
				if err != nil {
					return err
				}
				v, err := s.togetherViewTx(ctx, tx, person, space, b, &g)
				if err != nil {
					return err
				}
				v.GroupID = g.ID
				out.Togethers = append(out.Togethers, v)
			}
			return nil
		})
	}
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// togetherShareRow is a share with the unit it is of.
type togetherShareRow struct {
	ID     uuid.UUID
	Unit   uuid.UUID
	Label  *string
	People []uuid.UUID
	Round  int
	Amount int64
	State  string
	By     *uuid.UUID
	At     *time.Time
	Cant   *time.Time
}

// whose is how the group calls the unit: the flat, or who it is.
func (h togetherShareRow) whose(names map[uuid.UUID]string) string {
	if h.Label != nil {
		return *h.Label
	}
	if len(h.People) > 0 {
		if n := names[h.People[0]]; n != "" {
			return n
		}
	}
	return peopleGoneName
}

func togetherSharesTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) ([]togetherShareRow, error) {
	rows, err := tx.Query(ctx, `SELECT h.id, h.unit_id, u.label, ARRAY(SELECT p.person_id FROM group_unit_people p WHERE p.unit_id = u.id ORDER BY p.since, p.person_id), h.round, h.amount_kobo, h.state, h.paid_by, h.paid_at, h.cant_at
		FROM together_shares h JOIN group_units u ON u.id = h.unit_id WHERE h.together_id = $1 ORDER BY h.round, u.position, h.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[togetherShareRow])
}

// togetherGapOf is what is missing of a short bill, and what the units that
// paid would each add; nil when nobody, or too few, paid.
func togetherGapOf(list []togetherShareRow) (*togetherGapV, []uuid.UUID) {
	var g togetherGapV
	var payers []uuid.UUID
	for _, h := range list {
		switch h.State {
		case shareAsked:
			g.Kobo += h.Amount
			g.Units++
		case sharePaid:
			if !slices.Contains(payers, h.Unit) {
				payers = append(payers, h.Unit)
			}
		}
	}
	// One that did not pay its part of a gap is left out of the next.
	payers = slices.DeleteFunc(payers, func(u uuid.UUID) bool {
		return slices.ContainsFunc(list, func(h togetherShareRow) bool { return h.Unit == u && h.State == shareAsked })
	})
	each := togetherSplit(g.Kobo, len(payers))
	if g.Kobo == 0 || len(payers) < 2 || each == nil {
		return nil, nil
	}
	g.Payers, g.EachKobo = len(payers), each[0]
	return &g, payers
}

// togetherViewTx is bill b as person sees it; g is the group as they are in
// it, nil when they left (their own part only).
func (s *Server) togetherViewTx(ctx context.Context, tx pgx.Tx, person, space uuid.UUID, b togetherRow, g *groupRow) (togetherView, error) {
	member := g != nil && g.current()
	v := togetherView{ID: b.ID, MessageID: b.Message, PhotoMessageID: b.Photo, What: b.What, Title: b.Title, TotalKobo: b.Total, AmountKobo: b.Total - b.Fee, FeeKobo: b.Fee,
		State: b.State, Why: deref(b.Why), CreatedAt: b.CreatedAt, DueOn: b.Due.Format(time.DateOnly), AskerID: b.Asker, Mine: b.Asker != nil && *b.Asker == person, MoreDaysLeft: max(togetherExtends-b.Extended, 0),
		Shares: []togetherShareV{}, Yeses: []togetherYesV{}, Careful: []string{}, Back: []togetherBackV{}, Can: []string{}}
	if b.State == togetherShort || b.State == togetherWaitingYes || b.State == togetherStuck {
		at := b.Since.Add(togetherSilence)
		v.EndsAt = &at
	}
	list, err := togetherSharesTx(ctx, tx, b.ID)
	if err != nil {
		return v, err
	}
	votes, err := togetherVotesTx(ctx, tx, b.ID)
	if err != nil {
		return v, err
	}
	var ids []uuid.UUID
	if b.Asker != nil {
		ids = append(ids, *b.Asker)
	}
	for _, h := range list {
		ids = append(ids, h.People...)
		if h.By != nil {
			ids = append(ids, *h.By)
		}
	}
	for _, y := range votes {
		ids = append(ids, y.Person)
	}
	names, cards, err := s.groupNamesTx(ctx, tx, person, ids)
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
	if b.PayeeKind != nil {
		v.Payee = &togetherPayeeV{Kind: *b.PayeeKind, Name: deref(b.PayeeName), Bank: deref(b.PayeeBank), Last4: deref(b.PayeeLast4), Asker: b.Asker != nil && b.PayeePerson != nil && *b.Asker == *b.PayeePerson}
		if member {
			v.Payee.PersonID = b.PayeePerson
		}
	}
	asked, mineAsked, mineCant := false, false, true
	for _, h := range list {
		v.Building = v.Building || h.Label != nil
		if h.State == sharePaid {
			v.PaidKobo += h.Amount
		}
		mine := slices.Contains(h.People, person)
		if h.State == shareAsked {
			asked = true
			if mine {
				mineAsked, mineCant = true, mineCant && h.Cant != nil
			}
		}
		if !member && (h.By == nil || *h.By != person) {
			continue // they left: their own part only
		}
		x := togetherShareV{ID: h.ID, UnitID: h.Unit, Name: h.whose(names), People: []togetherPerson{}, Round: h.Round, AmountKobo: h.Amount, State: h.State, PaidAt: h.At, Mine: mine,
			Cant: h.Cant != nil && h.State == shareAsked && (v.Mine || mine)}
		if member {
			for _, p := range h.People {
				x.People = append(x.People, togetherPerson{p, names[p]})
			}
		}
		if h.At != nil {
			x.PaidBy = name(h.By)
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
	if !member {
		return v, nil
	}
	for _, y := range votes {
		v.Yeses = append(v.Yeses, togetherYesV{PersonID: y.Person, Name: names[y.Person], Yes: y.Yes, At: y.At, Mine: y.Person == person})
	}
	again := false
	if b.State == togetherSending || b.State == togetherStuck || b.State == togetherDone {
		if again, err = togetherOutViewTx(ctx, tx, b, &v); err != nil {
			return v, err
		}
	}
	on, lead := s.togetherOn(), v.Mine || g.admin()
	can := func(ok bool, what ...string) {
		if ok {
			v.Can = append(v.Can, what...)
		}
	}
	can(asked && b.takes() && on && g.open() == nil, "pay")
	can(mineAsked && !mineCant && b.takes(), "cant")
	can(asked && b.takes() && lead && !togetherRemindedToday(b, s.staffNow()), "remind")
	if b.State == togetherWaitingYes {
		vs, err := togetherVotersTx(ctx, tx, space, b)
		if err != nil {
			return v, err
		}
		v.YesNeeded = vs.needed(votes)
		can(vs.may(person) && on, "yes", "no")
	}
	if b.State == togetherShort {
		gap, _ := togetherGapOf(list)
		v.Gap = gap
		can(lead && b.Extended < togetherExtends, "more_days")
		can(lead && gap != nil && v.rounds() < togetherRounds, "share_gap")
	}
	can(lead && again && on, "again")
	can(lead && (b.State == togetherShort || b.State == togetherStuck), "give_back")
	can(lead && (b.State == togetherCollecting || b.State == togetherWaitingYes), "cancel")
	if slices.Contains(v.Can, "pay") && !v.Mine {
		if time.Since(g.CreatedAt) < 24*time.Hour {
			v.Careful = append(v.Careful, "new_group")
		}
		if b.Asker != nil {
			if c, ok := cards[*b.Asker]; !ok || c.ContactName == nil {
				v.Careful = append(v.Careful, "not_contact")
			}
			var link bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM group_members WHERE group_id = $1 AND person_id = $2 AND how = 'link' AND joined_at > now() - interval '1 day')`, g.ID, *b.Asker).Scan(&link); err != nil {
				return v, err
			}
			if link {
				v.Careful = append(v.Careful, "by_link")
			}
		}
	}
	return v, nil
}

// rounds is how often the bill was shared out.
func (v togetherView) rounds() int {
	n := 0
	for _, h := range v.Shares {
		n = max(n, h.Round)
	}
	return n
}

// --- ending a bill ---

// cancelTogether is POST /v1/me/groups/{id}/togethers/{together}/cancel, by
// who asked or an admin of the group: nobody pays into it any more, and what
// each paid goes back to the wallet it came from. Ended already, it answers
// as it stands. It never looks at the switch.
func (s *Server) cancelTogether(w http.ResponseWriter, r *http.Request) {
	s.doTogether(w, r, func(ctx context.Context, tx pgx.Tx, in togetherIn) (after func(context.Context), err error) {
		if !in.leads() {
			return nil, refusePay(http.StatusForbidden, "not_yours", "Only who asked, or an admin of the group, can cancel this.")
		}
		if !in.bill.open() {
			if in.bill.State == togetherSending || in.bill.State == togetherDone {
				return nil, refusePay(http.StatusConflict, "sent", "It was sent already, so it cannot be cancelled.")
			}
			return nil, nil
		}
		backs, err := endTogetherTx(ctx, tx, in.space, in.bill, "cancelled", in.person)
		return func(ctx context.Context) { s.sendTogetherBacksNow(ctx, in.space, backs) }, err
	})
}

// togetherIn is a bill someone does something with: held, with who they are
// to it.
type togetherIn struct {
	person, space uuid.UUID
	group         groupRow
	bill          togetherRow
}

func (in togetherIn) asked() bool { return in.bill.Asker != nil && *in.bill.Asker == in.person }

// leads: who asked, or an admin of the group.
func (in togetherIn) leads() bool { return in.group.admin() || in.asked() }

// doTogether does something with a bill for a member of its group, with the
// group's row and the bill held, then what comes after the commit, and
// answers the bill as it is.
func (s *Server) doTogether(w http.ResponseWriter, r *http.Request, do func(ctx context.Context, tx pgx.Tx, in togetherIn) (func(context.Context), error)) {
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
	var after func(context.Context)
	if err == nil {
		err = s.groupMoneyTx(ctx, p.UserID, space, func(tx pgx.Tx) error {
			after = nil
			g, err := groupTx(ctx, tx, p.UserID, group, true)
			if err != nil {
				return err
			}
			b, err := togetherTx(ctx, tx, space, id, true)
			if err != nil {
				return err
			}
			if !b.seenBy(g) {
				return errDoorNone
			}
			after, err = do(ctx, tx, togetherIn{person: p.UserID, space: space, group: g, bill: b})
			return err
		})
	}
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	if after != nil {
		after(ctx)
	}
	out, err := s.togetherOf(ctx, p.UserID, group, together)
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"together": out})
}

// endTogetherTx ends bill b, which the caller holds and is still open: every
// share paid goes back to who paid it, whole; or, where the bank kept a part
// of a payment it sent back, as much of each as is left. With nothing in it,
// it is over at once. Answers the returns to send. by is uuid.Nil when Taskiem
// ends it.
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
	left, err := togetherLeftTx(ctx, tx, b.ID)
	if err != nil {
		return nil, err
	}
	amounts := make([]int64, len(list))
	for i, x := range list {
		amounts[i] = x.amount
	}
	amounts = togetherPart(left, amounts)
	var backs []uuid.UUID
	for i, x := range list {
		if x.amount = min(x.amount, amounts[i]); x.amount == 0 {
			if _, err := tx.Exec(ctx, `UPDATE together_shares SET state = 'returned', returned_at = now() WHERE id = $1`, x.share); err != nil {
				return nil, err
			}
			continue
		}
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
	if err := togetherNewsTx(ctx, tx, space, b.ID, "ended", who, nil); err != nil {
		return nil, err
	}
	return backs, groupMoneyAuditTx(ctx, tx, space, by, "together.end", b.ID.String(), map[string]any{"why": why, "back": len(backs)})
}

// togetherLeftTx is what a bill still holds.
func togetherLeftTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (int64, error) {
	var n int64
	err := tx.QueryRow(ctx, `SELECT COALESCE(sum(CASE WHEN direction IN ('in', 'undone') THEN amount_kobo ELSE -amount_kobo END), 0) FROM together_moves WHERE together_id = $1`, id).Scan(&n)
	return n, err
}

// togetherPart parts left among amounts by their size, to the kobo.
func togetherPart(left int64, amounts []int64) []int64 {
	var sum, given int64
	for _, a := range amounts {
		sum += a
	}
	out := make([]int64, len(amounts))
	if sum == 0 || left <= 0 {
		return out
	}
	for i, a := range amounts {
		// Through 128 bits: two large amounts multiplied pass 64.
		hi, lo := bits.Mul64(uint64(left%sum), uint64(a)) //nolint:gosec // both are kobo, never below zero
		q, _ := bits.Div64(hi, lo, uint64(sum))
		out[i] = left/sum*a + int64(q) //nolint:gosec // q is at most a
		given += out[i]
	}
	for i := 0; given < left; i = (i + 1) % len(out) {
		out[i]++
		given++
	}
	return out
}

// endTogetherBy ends a bill by Taskiem itself, when it still may be (when, nil
// for always).
func (s *Server) endTogetherBy(ctx context.Context, space, id uuid.UUID, why string, when func(togetherRow) bool) error {
	var backs []uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{space}, func(tx pgx.Tx) error {
		backs = nil
		b, err := togetherTx(ctx, tx, space, id, true)
		if err != nil || !b.open() || when != nil && !when(b) {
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

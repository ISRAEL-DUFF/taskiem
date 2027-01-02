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

	"github.com/israel-duff/taskiem/engine/saved"
)

// Who a bill pays, and who agrees to it (docs/spec/pay-together.md §5.7).
//
// It pays a bank account, under the name its bank gives it, or the Taskiem
// wallet of someone in the group. Once every share is in, two people agree
// before a kobo leaves: who asked, and one other whose flat has paid; two
// others, when it goes to who asked. Never two of one flat, never who it goes
// to, and never someone who moved into a flat after it was asked. The
// database itself refuses money out with fewer than two yeses.

// youTogetherYesOp is the step-up a yes is confirmed for, with the bill it is
// for (togetherYesOp).
const youTogetherYesOp = "together.yes"

func togetherYesOp(id uuid.UUID) string { return youTogetherYesOp + ":" + id.String() }

// togetherPayeeIn is who a bill is to pay: an account at a bank, or someone in
// the group.
type togetherPayeeIn struct {
	BankCode      string     `json:"bank_code,omitempty"`
	AccountNumber string     `json:"account_number,omitempty"`
	PersonID      *uuid.UUID `json:"person_id,omitempty"`
}

// togetherPayee is who a bill pays, checked.
type togetherPayee struct {
	Kind, Name, Bank, Code, Number string
	// Person is who of the group it goes to, by their wallet or by the name on
	// the account; Space the money space of a wallet.
	Person, Space *uuid.UUID
	// Fee is what the bank may take on top.
	Fee int64
}

// togetherPayeeOf checks who a bill is to pay, with the bank: the name is the
// bank's, never one typed.
func (s *Server) togetherPayeeOf(ctx context.Context, person, space uuid.UUID, group string, in togetherPayeeIn) (togetherPayee, error) {
	bad := func(words string) (togetherPayee, error) {
		return togetherPayee{}, refusePay(http.StatusBadRequest, "payee", words)
	}
	gid, err := uuid.Parse(group)
	if err != nil {
		return togetherPayee{}, errDoorNone
	}
	// The members by their own names, not by what who asks calls them.
	people := map[uuid.UUID]string{}
	if err := s.groupMoneyTx(ctx, person, space, func(tx pgx.Tx) error {
		list, err := groupPeopleTx(ctx, tx, space)
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(list))
		for i, m := range list {
			ids[i] = m.ID
		}
		cards, err := s.people().CardsTx(ctx, tx, person, ids)
		for _, c := range cards {
			people[c.ID] = strings.TrimSpace(c.Name)
		}
		return err
	}); err != nil {
		return togetherPayee{}, err
	}
	if in.PersonID != nil {
		if in.BankCode != "" || in.AccountNumber != "" {
			return bad("Give a bank account, or pick someone in the group.")
		}
		name, ok := people[*in.PersonID]
		if !ok {
			return bad("The person you picked is not in this group.")
		}
		out := togetherPayee{Kind: "wallet", Name: cutRunes(name, 200), Person: in.PersonID}
		var mode string
		err := s.peopleTx(ctx, person, func(tx pgx.Tx) error {
			var to uuid.UUID
			err := tx.QueryRow(ctx, `SELECT tenant_id, mode FROM taskiem_group_member_wallet($1, $2)`, gid, *in.PersonID).Scan(&to, &mode)
			out.Space = &to
			return err
		})
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (mode != s.receiveMode() || name == "") {
			return bad("They have no wallet on Taskiem yet. Give their bank account instead.")
		}
		return out, err
	}
	number := strings.Join(strings.Fields(in.AccountNumber), "")
	if len(number) != 10 || strings.Trim(number, "0123456789") != "" {
		return bad("An account number has 10 digits.")
	}
	rl, err := s.payRail(ctx, space)
	if err != nil {
		return togetherPayee{}, err
	}
	if rl == nil {
		return togetherPayee{}, errTogetherNotOpen
	}
	banks, err := s.payBanks(ctx, space, *rl, number)
	if err != nil {
		return togetherPayee{}, err
	}
	i := slices.IndexFunc(banks, func(b bankItem) bool { return b.Code != "" && b.Code == in.BankCode })
	if i < 0 {
		return bad("Choose the bank.")
	}
	res, problem, err := s.checkWithRail(ctx, space, *rl, saved.BankAccount{BankName: banks[i].Name, BankCode: banks[i].Code, CodeFrom: rl.Channel(), AccountNumber: number})
	switch {
	case refusedWords(err) != "":
		return bad("No account " + saved.Masked(number) + " at " + banks[i].Name + ".")
	case err != nil:
		return togetherPayee{}, err
	case res == nil:
		_ = problem
		return togetherPayee{}, refusePay(http.StatusBadGateway, "provider", "The bank did not say whose account that is just now. Try again in a moment.")
	}
	if frozen, err := s.numberFrozen(ctx, number); err != nil {
		return togetherPayee{}, err
	} else if frozen {
		return bad("That account cannot be paid. Give another.")
	}
	out := togetherPayee{Kind: "bank", Name: res.AccountName, Bank: banks[i].Name, Code: banks[i].Code, Number: number, Fee: s.togetherFeeKobo()}
	// Someone's own account: who asks first, then anyone else of the group.
	if samePerson(res.AccountName, people[person]) {
		out.Person = &person
		return out, nil
	}
	for id, name := range people {
		if samePerson(res.AccountName, name) {
			out.Person = &id
			break
		}
	}
	return out, nil
}

// togetherFeeKobo is what a bill leaves for the bank's fee on a payout, in
// whole naira, as its shares are.
func (s *Server) togetherFeeKobo() int64 { return (s.payoutFeeKobo() + 99) / 100 * 100 }

// errTogetherFewYeses: too few could ever agree, so it is not asked.
var errTogetherFewYeses = refusePay(http.StatusConflict, "yeses", "It goes to one of you, and two others must agree to send it. Let more people share it.")

// togetherCanAgree refuses a bill that two people could never agree to. Flats
// nobody has picked yet count: whoever lives there may.
func togetherCanAgree(asker uuid.UUID, payee *uuid.UUID, units []groupUnitRow, shares []togetherShare) error {
	toAsker := payee != nil && *payee == asker
	others := 0
	for _, sh := range shares {
		i := slices.IndexFunc(units, func(u groupUnitRow) bool { return u.ID == sh.Unit })
		if i >= 0 && !slices.Contains(units[i].People, asker) && (payee == nil || !slices.Contains(units[i].People, *payee)) {
			others++
		}
	}
	// Who asked is one of the two, unless it goes to them.
	if need := 1; others < need || toAsker && others < 2 {
		return errTogetherFewYeses
	}
	return nil
}

// togetherVote is what one person said.
type togetherVote struct {
	Person uuid.UUID
	Yes    bool
	At     time.Time
}

func togetherVotesTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) ([]togetherVote, error) {
	rows, err := tx.Query(ctx, `SELECT person_id, yes, at FROM together_yeses WHERE together_id = $1 ORDER BY at, person_id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[togetherVote])
}

// togetherVoters is who may agree to a bill that waits for it.
type togetherVoters struct {
	// asker may agree, and must: nil when it goes to them, or they left.
	asker *uuid.UUID
	// units are the flats that paid which each other person speaks for.
	units map[uuid.UUID][]uuid.UUID
}

// togetherVotersTx reads who may agree to b, of the group as it is now.
func togetherVotersTx(ctx context.Context, tx pgx.Tx, space uuid.UUID, b togetherRow) (togetherVoters, error) {
	v := togetherVoters{units: map[uuid.UUID][]uuid.UUID{}}
	people, err := groupPeopleTx(ctx, tx, space)
	if err != nil {
		return v, err
	}
	in := func(id *uuid.UUID) bool {
		return id != nil && slices.ContainsFunc(people, func(p groupPerson) bool { return p.ID == *id && p.sees(b) })
	}
	is := func(a *uuid.UUID, id uuid.UUID) bool { return a != nil && *a == id }
	if in(b.Asker) && !is(b.PayeePerson, *b.Asker) {
		v.asker = b.Asker
	}
	type row struct {
		Unit, Person uuid.UUID
		// Speaks: they lived there as it was asked, or paid its share.
		Speaks bool
	}
	rows, err := tx.Query(ctx, `SELECT h.unit_id, p.person_id, bool_or(p.since <= $2 OR h.paid_by IS NOT DISTINCT FROM p.person_id) FROM together_shares h JOIN group_unit_people p ON p.unit_id = h.unit_id
		WHERE h.together_id = $1 AND h.state = 'paid' GROUP BY 1, 2`, b.ID, b.CreatedAt)
	if err != nil {
		return v, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return v, err
	}
	// The flats of who it goes to, and of who asked, speak for nobody else.
	var theirs []uuid.UUID
	for _, x := range list {
		if is(b.PayeePerson, x.Person) || is(v.asker, x.Person) {
			theirs = append(theirs, x.Unit)
		}
	}
	for _, x := range list {
		if x.Speaks && in(&x.Person) && !slices.Contains(theirs, x.Unit) && !is(b.Asker, x.Person) && !is(b.PayeePerson, x.Person) {
			v.units[x.Person] = append(v.units[x.Person], x.Unit)
		}
	}
	return v, nil
}

// may says whether a person's yes counts.
func (v togetherVoters) may(person uuid.UUID) bool {
	return v.asker != nil && *v.asker == person || len(v.units[person]) > 0
}

// needed is how many more must agree, of these votes.
func (v togetherVoters) needed(votes []togetherVote) int {
	asker := false
	var others [][]uuid.UUID
	for _, y := range votes {
		switch {
		case !y.Yes:
		case v.asker != nil && *v.asker == y.Person:
			asker = true
		case len(v.units[y.Person]) > 0:
			others = append(others, v.units[y.Person])
		}
	}
	if v.asker != nil {
		n := 2
		if asker {
			n--
		}
		if len(others) > 0 {
			n--
		}
		return n
	}
	// Two others, of two flats.
	for i := range others {
		for j := range i {
			if len(others[i]) > 1 || len(others[j]) > 1 || others[i][0] != others[j][0] {
				return 0
			}
		}
	}
	return 2 - min(len(others), 1)
}

// yesTogether is POST /v1/me/groups/{id}/togethers/{together}/yes {yes, pin |
// passkey}: someone who may agrees to send what came in to who it is for, or
// says no, which they may change until it is sent. With the second yes it is
// sent. 403 not_you (their yes does not count), step_up; 409 not_now.
func (s *Server) yesTogether(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	var in struct {
		Yes bool `json:"yes"`
		youProofIn
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.togetherOn() {
		s.payFail(w, r, errTogetherOff)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "together"))
	if err != nil {
		s.togetherFail(w, r, errDoorNone)
		return
	}
	// May they, as it is now: before the PIN is asked for.
	now, err := s.togetherOf(ctx, p.UserID, chi.URLParam(r, "id"), id.String())
	if err == nil && now.State != togetherWaitingYes {
		err = errTogetherNotNow
	}
	if err == nil && !slices.Contains(now.Can, "yes") {
		err = errTogetherNotYou
	}
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	var proof *string
	if in.Yes {
		space, err := s.groupSpaceOf(ctx, p.UserID, chi.URLParam(r, "id"))
		if err != nil {
			s.togetherFail(w, r, err)
			return
		}
		how, ok := s.youProof(w, r, togetherYesOp(id), 0, in.youProofIn, func(action string, detail map[string]any) error {
			return s.groupMoneyTx(ctx, p.UserID, space, func(tx pgx.Tx) error {
				return groupMoneyAuditTx(ctx, tx, space, p.UserID, youTogetherYesOp+action[strings.LastIndex(action, "."):], id.String(), detail)
			})
		})
		if !ok {
			return
		}
		proof = &how
	}
	s.doTogether(w, r, func(ctx context.Context, tx pgx.Tx, x togetherIn) (func(context.Context), error) {
		if x.bill.State != togetherWaitingYes {
			return nil, errTogetherNotNow
		}
		vs, err := togetherVotersTx(ctx, tx, x.space, x.bill)
		if err != nil {
			return nil, err
		}
		if !vs.may(x.person) {
			return nil, errTogetherNotYou
		}
		if _, err := tx.Exec(ctx, `INSERT INTO together_yeses (tenant_id, together_id, person_id, yes, proof) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (together_id, person_id) DO UPDATE SET yes = $4, proof = $5, at = now()`, x.space, x.bill.ID, x.person, in.Yes, proof); err != nil {
			return nil, err
		}
		if err := groupMoneyAuditTx(ctx, tx, x.space, x.person, youTogetherYesOp, x.bill.ID.String(), map[string]any{"yes": in.Yes, "with": deref(proof)}); err != nil {
			return nil, err
		}
		if !in.Yes {
			return nil, togetherNewsTx(ctx, tx, x.space, x.bill.ID, "no", &x.person, nil)
		}
		votes, err := togetherVotesTx(ctx, tx, x.bill.ID)
		if err != nil || vs.needed(votes) > 0 {
			return nil, err
		}
		out, err := sendTogetherTx(ctx, tx, x.space, x.bill)
		return func(ctx context.Context) { s.sendTogetherOutNow(ctx, x.space, out) }, err
	})
}

var (
	errTogetherNotNow = refusePay(http.StatusConflict, "not_now", "This is not waiting for a yes now. Look again.")
	errTogetherNotYou = refusePay(http.StatusForbidden, "not_you", "Your yes does not count here: two people of two homes that paid agree, and never who the money goes to.")
)

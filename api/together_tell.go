package api

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
)

// What is told of a bill a group pays together (docs/spec/pay-together.md
// §5.4, §5.5, §9), and to whom. What happened is written with what made it
// happen (together_news), and told by the round after: once, as it stands
// then, and a push that fails is not tried again. What the group sees is a
// small line, or the bill's card itself; who has not paid, or cannot, is told
// to nobody but them and who asked.

// togetherNewsTx writes what is to be told of a bill.
func togetherNewsTx(ctx context.Context, tx pgx.Tx, space, id uuid.UUID, kind string, person, share *uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO together_news (id, tenant_id, together_id, kind, person_id, share_id) VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.Must(uuid.NewV7()), space, id, kind, person, share)
	return err
}

// togetherNews is one thing to tell, with the bill as it is now.
type togetherNews struct {
	kind          string
	person, share *uuid.UUID
	bill          togetherRow
	shares        []togetherShareRow
	people        []groupPerson
	voters        togetherVoters
	votes         []togetherVote
	group         uuid.UUID
	name          string
}

func (n togetherNews) in(id uuid.UUID) bool {
	return slices.ContainsFunc(n.people, func(p groupPerson) bool { return p.ID == id && p.sees(n.bill) })
}

// owes is what a person's flats have still to pay, less what they said they
// cannot.
func (n togetherNews) owes(person uuid.UUID) int64 {
	var sum int64
	for _, h := range n.shares {
		if h.State == shareAsked && h.Cant == nil && slices.Contains(h.People, person) {
			sum += h.Amount
		}
	}
	return sum
}

// tellTogether tells one piece of news.
func (s *Server) tellTogether(ctx context.Context, space, id uuid.UUID) error {
	var n togetherNews
	err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		n = togetherNews{}
		var bill uuid.UUID
		if err := tx.QueryRow(ctx, `UPDATE together_news SET told_at = now() WHERE id = $1 AND tenant_id = $2 AND told_at IS NULL RETURNING kind, person_id, share_id, together_id`, id, space).
			Scan(&n.kind, &n.person, &n.share, &bill); err != nil {
			return err
		}
		var err error
		if n.bill, err = togetherTx(ctx, tx, space, bill, false); err != nil {
			return err
		}
		if n.shares, err = togetherSharesTx(ctx, tx, bill); err != nil {
			return err
		}
		if n.people, err = groupPeopleTx(ctx, tx, space); err != nil {
			return err
		}
		if n.voters, err = togetherVotersTx(ctx, tx, space, n.bill); err != nil {
			return err
		}
		if n.votes, err = togetherVotesTx(ctx, tx, bill); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, space).Scan(&n.name)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || len(n.people) == 0 {
		return err
	}
	n.group = n.people[0].Group
	if err := s.togetherLine(ctx, n); err != nil {
		// Only its line in the group is missing.
		s.warn("together: a line in the group", "kind", n.kind, "err", err)
	}
	for _, who := range n.tells() {
		s.pushTogether(ctx, n, who)
	}
	return nil
}

// tells is who is pushed this news.
func (n togetherNews) tells() []uuid.UUID {
	var out []uuid.UUID
	add := func(id uuid.UUID) {
		if n.in(id) && !slices.Contains(out, id) && (n.person == nil || *n.person != id) {
			out = append(out, id)
		}
	}
	switch n.kind {
	case "paid", "no", "short", "cant", "stuck":
		// Who asked; of a bill that moved on since, only what still holds.
		if n.bill.Asker != nil && (n.kind != "short" || n.bill.State == togetherShort) && (n.kind != "stuck" || n.bill.State == togetherStuck) {
			add(*n.bill.Asker)
		}
	case "admin":
		for _, p := range n.people {
			if p.Role == "admin" && n.bill.State == togetherShort && (n.bill.Asker == nil || p.ID != *n.bill.Asker) {
				add(p.ID)
			}
		}
	case "needs_yes":
		for _, p := range n.people {
			if n.bill.State == togetherWaitingYes && n.voters.may(p.ID) && !slices.ContainsFunc(n.votes, func(y togetherVote) bool { return y.Person == p.ID }) {
				add(p.ID)
			}
		}
	case "done":
		if n.bill.Asker != nil {
			add(*n.bill.Asker)
		}
		for _, h := range n.shares {
			if h.State != shareLeftOut {
				for _, p := range h.People {
					add(p)
				}
			}
			if h.By != nil {
				add(*h.By)
			}
		}
	case "remind", "more_days", "share_gap":
		for _, p := range n.people {
			if n.bill.takes() && n.owes(p.ID) > 0 {
				add(p.ID)
			}
		}
	}
	return out
}

// pushTogether tells one person, in their language, with names as they have
// them; and where there is something for them to do, in their Taskiem chat.
func (s *Server) pushTogether(ctx context.Context, n togetherNews, who uuid.UUID) {
	var ids []uuid.UUID
	if n.bill.Asker != nil {
		ids = append(ids, *n.bill.Asker)
	}
	if n.person != nil {
		ids = append(ids, *n.person)
	}
	var names map[uuid.UUID]string
	if err := s.peopleTx(ctx, who, func(tx pgx.Tx) error {
		var err error
		names, _, err = s.groupNamesTx(ctx, tx, who, ids)
		return err
	}); err != nil {
		s.warn("together: telling someone", "kind", n.kind, "err", err)
		return
	}
	space, err := s.moneySpaceOf(ctx, who)
	if err != nil {
		space = uuid.Nil // they have no wallet: no Taskiem chat of their own money
	}
	l := lang.EN
	if space != uuid.Nil {
		l = s.chooseLang(ctx, space, webAddr(who), "").Tag
	}
	words := n.words(l, who, names)
	if words == "" {
		return
	}
	info := n.kind == "paid" || n.kind == "done"
	p := chatlinks.PersonPush{Title: n.name, Body: words, Link: "/you/groups/" + n.group.String() + "?pay=" + n.bill.ID.String(), Tag: "together:" + n.bill.ID.String()}
	if info {
		p.Kind = chatlinks.KindMoney
	} else if space != uuid.Nil {
		s.keepHistory(ctx, space, who, "web", false, "text", n.name+": "+words, nil)
	}
	if _, err := s.PersonPusher().PushPerson(ctx, who, p); err != nil {
		s.warn("together: pushing", "kind", n.kind, "err", err)
	}
}

// words says the news to one person, in language l.
func (n togetherNews) words(l lang.Tag, who uuid.UUID, names map[uuid.UUID]string) string {
	name := func(id *uuid.UUID) string {
		if id == nil || names[*id] == "" {
			return peopleGoneName
		}
		return names[*id]
	}
	gets := invoicing.Naira(n.bill.Total - n.bill.Fee)
	paid, all := 0, 0
	var missing int64
	for _, h := range n.shares {
		if h.State == shareLeftOut || h.Round > 1 && h.State == sharePaid {
			continue
		}
		all++
		if h.State == sharePaid {
			paid++
		}
		if h.State == shareAsked {
			missing += h.Amount
		}
	}
	day := n.bill.Due.Format("2 Jan")
	what := n.bill.Title
	switch n.kind {
	case "paid":
		if n.bill.State == togetherWaitingYes {
			return "" // the yes that is needed says it
		}
		return tr(l, "together.tell.paid", "paid", strconv.Itoa(paid), "all", strconv.Itoa(all), "what", what)
	case "needs_yes":
		return tr(l, "together.tell.needs_yes", "what", what, "amount", gets, "to", deref(n.bill.PayeeName))
	case "no":
		return tr(l, "together.tell.no", "name", name(n.person), "what", what)
	case "done":
		return tr(l, "together.tell.done", "amount", gets, "to", deref(n.bill.PayeeName), "what", what)
	case "short":
		return tr(l, "together.tell.short", "what", what, "amount", invoicing.Naira(missing))
	case "admin":
		return tr(l, "together.tell.admin", "what", what, "name", name(n.bill.Asker))
	case "more_days", "remind":
		return tr(l, "together.tell.remind", "amount", invoicing.Naira(n.owes(who)), "what", what, "day", day)
	case "share_gap":
		return tr(l, "together.tell.share_gap", "amount", invoicing.Naira(n.owes(who)), "what", what, "day", day)
	case "cant":
		return tr(l, "together.tell.cant", "name", name(n.person), "what", what)
	case "stuck":
		return tr(l, "together.tell.stuck", "amount", gets, "what", what)
	}
	return ""
}

// togetherLine is the small line the group sees of it, if any. It never says
// who is late.
func (s *Server) togetherLine(ctx context.Context, n togetherNews) error {
	ev := groupEvent{What: n.bill.Title}
	who := n.person
	switch n.kind {
	case "paid":
		ev.Type = "together_paid"
		i := slices.IndexFunc(n.shares, func(h togetherShareRow) bool { return n.share != nil && h.ID == *n.share })
		if i < 0 || who == nil {
			return nil
		}
		h := n.shares[i]
		if h.Label != nil {
			ev.Unit = *h.Label
		} else if len(h.People) > 0 && h.People[0] != *who {
			ev.Target = &h.People[0]
		}
	case "done":
		ev.Type, ev.AmountKobo = "together_done", n.bill.Total-n.bill.Fee
	case "more_days":
		ev.Type = "together_more_days"
	case "share_gap":
		ev.Type = "together_gap"
	case "ended":
		switch deref(n.bill.Why) {
		case "cancelled":
			ev.Type = "together_cancelled"
		case "given_back":
			ev.Type = "together_given_back"
		case "silence":
			ev.Type = "together_silence"
		default:
			return nil // nobody writes in a group that is closed
		}
		if who == nil && ev.Type != "together_silence" {
			return nil // a bill whose card was never posted
		}
	default:
		return nil
	}
	if who == nil || !n.in(*who) {
		if ev.Type != "together_done" && ev.Type != "together_silence" {
			return nil // they left: nobody else says it for them
		}
		who = &n.people[0].ID
		if n.bill.Asker != nil && n.in(*n.bill.Asker) {
			who = n.bill.Asker
		}
	}
	ev.Actor = *who
	return s.peopleTx(ctx, *who, func(tx pgx.Tx) error {
		g, err := groupTx(ctx, tx, *who, n.group.String(), true)
		if err != nil {
			return err
		}
		if g.open() != nil {
			return nil //nolint:nilerr // an ended group is told nothing more
		}
		return groupEventOfTx(ctx, tx, g.ID, ev)
	})
}

// togetherEventWords says a line of a bill; names are as the reader has them,
// "You" for themselves.
func togetherEventWords(ev groupEvent, actor string, names map[uuid.UUID]string) string {
	you := actor == "You"
	switch ev.Type {
	case "unit":
		if you {
			return "You are in " + ev.Unit
		}
		return actor + " is in " + ev.Unit
	case "together_paid":
		switch {
		case ev.Unit != "":
			return actor + " paid for " + ev.Unit
		case ev.Target != nil && names[*ev.Target] == "You":
			return actor + " paid for you"
		case ev.Target != nil:
			return actor + " paid for " + names[*ev.Target]
		case you:
			return "You paid your share"
		}
		return actor + " paid their share"
	case "together_done":
		return invoicing.Naira(ev.AmountKobo) + " was sent for " + ev.What
	case "together_more_days":
		return actor + " gave 2 more days to pay for " + ev.What
	case "together_gap":
		return actor + " shared what was missing for " + ev.What + " among those who paid"
	case "together_cancelled":
		return actor + " cancelled " + ev.What + ". What was paid goes back"
	case "together_given_back":
		return actor + " gave the money for " + ev.What + " back"
	case "together_silence":
		return "7 days passed with nobody deciding on " + ev.What + ". What was paid goes back"
	}
	return ""
}

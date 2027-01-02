package api

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// A bill not complete by its day (docs/spec/pay-together.md §5.8), and the
// reminders before it (§5.5). Who asked, or an admin, gives two more days,
// shares what is missing among those who paid, or gives the money back.
// Nothing is taken from anyone for a yes given earlier: each part of a gap is
// a new share, which each pays themselves. With nothing chosen for seven days
// the money goes back by itself (Q5).

const (
	// togetherExtends is how often a bill is given more days, and
	// togetherMoreDays how many each time.
	togetherExtends  = 3
	togetherMoreDays = 2
	// togetherRounds is how often a bill may be shared out (the database's
	// own limit).
	togetherRounds = 10
	// togetherSilence is how long a bill waits for someone to do something.
	togetherSilence = 7 * 24 * time.Hour
)

// chooseTogether is POST /v1/me/groups/{id}/togethers/{together}/choose
// {choice: more_days | share_gap | give_back}. 403 not_yours; 409 not_now.
func (s *Server) chooseTogether(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Choice string `json:"choice"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	notNow := refusePay(http.StatusConflict, "not_now", "That cannot be done with this now. Look again.")
	s.doTogether(w, r, func(ctx context.Context, tx pgx.Tx, x togetherIn) (func(context.Context), error) {
		if !x.leads() {
			return nil, refusePay(http.StatusForbidden, "not_yours", "Only who asked, or an admin of the group, decides this.")
		}
		b := x.bill
		due := remindDay(s.staffNow()).AddDate(0, 0, togetherMoreDays)
		switch in.Choice {
		case "give_back":
			if b.State != togetherShort && b.State != togetherStuck {
				return nil, notNow
			}
			backs, err := endTogetherTx(ctx, tx, x.space, b, "given_back", x.person)
			return func(ctx context.Context) { s.sendTogetherBacksNow(ctx, x.space, backs) }, err
		case "more_days":
			if b.State != togetherShort || b.Extended >= togetherExtends {
				return nil, notNow
			}
			if _, err := tx.Exec(ctx, `UPDATE togethers SET state = 'collecting', state_since = now(), due_on = $2, extended = extended + 1, admin_told = false WHERE id = $1`, b.ID, due); err != nil {
				return nil, err
			}
		case "share_gap":
			list, err := togetherSharesTx(ctx, tx, b.ID)
			if err != nil {
				return nil, err
			}
			gap, payers := togetherGapOf(list)
			round := 1
			for _, h := range list {
				round = max(round, h.Round)
			}
			if b.State != togetherShort || gap == nil || round >= togetherRounds {
				return nil, notNow
			}
			if _, err := tx.Exec(ctx, `UPDATE together_shares SET state = 'left_out' WHERE together_id = $1 AND state = 'asked'`, b.ID); err != nil {
				return nil, err
			}
			for i, n := range togetherSplit(gap.Kobo, len(payers)) {
				if _, err := tx.Exec(ctx, `INSERT INTO together_shares (id, tenant_id, together_id, unit_id, round, amount_kobo) VALUES ($1, $2, $3, $4, $5, $6)`,
					uuid.Must(uuid.NewV7()), x.space, b.ID, payers[i], round+1, n); err != nil {
					return nil, err
				}
			}
			if _, err := tx.Exec(ctx, `UPDATE togethers SET state = 'collecting', state_since = now(), due_on = $2, admin_told = false WHERE id = $1`, b.ID, due); err != nil {
				return nil, err
			}
		default:
			return nil, refusePay(http.StatusBadRequest, "choice", "Choose more_days, share_gap or give_back.")
		}
		if err := togetherNewsTx(ctx, tx, x.space, b.ID, in.Choice, &x.person, nil); err != nil {
			return nil, err
		}
		return nil, groupMoneyAuditTx(ctx, tx, x.space, x.person, "together.choose", b.ID.String(), map[string]any{"choice": in.Choice})
	})
}

// shortTogether is the day of a bill passed with shares not paid.
func (s *Server) shortTogether(ctx context.Context, space, id uuid.UUID) error {
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{space}, func(tx pgx.Tx) error {
		b, err := togetherTx(ctx, tx, space, id, true)
		if err != nil || b.State != togetherCollecting || !b.Due.Before(remindDay(time.Now())) {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE togethers SET state = 'short', state_since = now() WHERE id = $1`, id); err != nil {
			return err
		}
		return togetherNewsTx(ctx, tx, space, id, "short", nil, nil)
	})
}

// silentTogether gives a bill nobody did anything with for seven days back.
func (s *Server) silentTogether(ctx context.Context, space, id uuid.UUID) error {
	return s.endTogetherBy(ctx, space, id, "silence", func(b togetherRow) bool {
		return b.State != togetherCollecting && time.Since(b.Since) >= togetherSilence
	})
}

// adminTogether tells the group's admins of a bill short for two days.
func (s *Server) adminTogether(ctx context.Context, space, id uuid.UUID) error {
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE togethers SET admin_told = true WHERE id = $1 AND tenant_id = $2 AND state = 'short' AND NOT admin_told`, id, space)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return togetherNewsTx(ctx, tx, space, id, "admin", nil, nil)
	})
}

// --- reminding ---

// togetherRemindedToday: someone pressed Remind today already.
func togetherRemindedToday(b togetherRow, now time.Time) bool {
	return b.RemindedAt != nil && remindDay(*b.RemindedAt).Equal(remindDay(now))
}

// remindTogether is POST /v1/me/groups/{id}/togethers/{together}/remind, by
// who asked or an admin, once a day: whoever has not paid is told in their own
// Taskiem chat, and the group sees nothing of it. 409 reminded, not_now.
func (s *Server) remindTogether(w http.ResponseWriter, r *http.Request) {
	s.doTogether(w, r, func(ctx context.Context, tx pgx.Tx, x togetherIn) (func(context.Context), error) {
		if !x.leads() {
			return nil, refusePay(http.StatusForbidden, "not_yours", "Only who asked, or an admin of the group, reminds the others.")
		}
		if !x.bill.takes() {
			return nil, refusePay(http.StatusConflict, "not_now", "There is nobody to remind now.")
		}
		now := s.staffNow()
		if togetherRemindedToday(x.bill, now) {
			return nil, refusePay(http.StatusConflict, "reminded", "They were reminded today. You can remind them again tomorrow.")
		}
		if _, err := tx.Exec(ctx, `UPDATE togethers SET reminded_at = $2 WHERE id = $1`, x.bill.ID, now); err != nil {
			return nil, err
		}
		if err := togetherNewsTx(ctx, tx, x.space, x.bill.ID, "remind", &x.person, nil); err != nil {
			return nil, err
		}
		return nil, groupMoneyAuditTx(ctx, tx, x.space, x.person, "together.remind", x.bill.ID.String(), nil)
	})
}

// dayTogether reminds by itself: the day before a bill's day, and on its
// morning.
func (s *Server) dayTogether(ctx context.Context, space, id uuid.UUID) error {
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE togethers SET reminded_on = $3 WHERE id = $1 AND tenant_id = $2 AND state = 'collecting' AND (reminded_on IS NULL OR reminded_on < $3)`, id, space, remindDay(time.Now()))
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return togetherNewsTx(ctx, tx, space, id, "remind", nil, nil)
	})
}

// cantTogether is POST /v1/me/groups/{id}/togethers/{together}/cant: someone
// says they cannot pay yet. Only who asked is told, and the reminders of their
// share stop.
func (s *Server) cantTogether(w http.ResponseWriter, r *http.Request) {
	s.doTogether(w, r, func(ctx context.Context, tx pgx.Tx, x togetherIn) (func(context.Context), error) {
		if !x.bill.takes() {
			return nil, refusePay(http.StatusConflict, "not_now", "There is nothing to pay here now.")
		}
		var one *uuid.UUID
		rows, err := tx.Query(ctx, `UPDATE together_shares h SET cant_at = now(), cant_by = $2 WHERE h.together_id = $1 AND h.state = 'asked' AND h.cant_at IS NULL
			AND EXISTS (SELECT 1 FROM group_unit_people p WHERE p.unit_id = h.unit_id AND p.person_id = $2) RETURNING h.id`, x.bill.ID, x.person)
		if err != nil {
			return nil, err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		one = &ids[0]
		if x.asked() {
			return nil, nil // they know
		}
		return nil, togetherNewsTx(ctx, tx, x.space, x.bill.ID, "cant", &x.person, one)
	})
}

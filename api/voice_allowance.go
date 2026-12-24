package api

// The voice allowance (docs/spec/voice.md D14, §18): each person up to 300
// commands or 60 minutes a day; the business's minutes a month follow its
// plan (voice_minutes_monthly). Over either, a recording is still kept,
// put in Not sorted yet with why, to play and fill in by hand: never
// refused, never lost.

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

const (
	voiceOverDay   = "Over today's voice: play it and fill it in"
	voiceOverMonth = "Over this month's voice: play it and fill it in"
)

// voiceDay and voiceMonth are where the allowance's day and month start:
// in Lagos, as the business's day is kept.
const (
	voiceDayStart   = `(date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos')`
	voiceMonthStart = `(date_trunc('month', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos')`
)

// voiceUse is what the allowance counts: the person's recordings and
// seconds today, the business's seconds this month (recordings and
// answers said by voice; never those kept over the allowance, which were
// not read), and the business's recordings kept over it today.
type voiceUse struct {
	today, todaySeconds, monthSeconds, overToday int
}

func voiceUseTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) (voiceUse, error) {
	var u voiceUse
	err := tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM voice_commands WHERE tenant_id = $1 AND user_id = $2 AND part_of IS NULL AND from_note IS NULL AND NOT over AND received_at >= `+voiceDayStart+`)
			  + (SELECT coalesce(sum(commands), 0) FROM voice_deleted_use WHERE tenant_id = $1 AND user_id = $2 AND received_at >= `+voiceDayStart+`),
			(SELECT coalesce(sum(seconds), 0) FROM voice_commands WHERE tenant_id = $1 AND user_id = $2 AND NOT over AND received_at >= `+voiceDayStart+`)
			  + (SELECT coalesce(sum(seconds), 0) FROM voice_answers_heard WHERE tenant_id = $1 AND user_id = $2 AND heard_at >= `+voiceDayStart+`)
			  + (SELECT coalesce(sum(seconds), 0) FROM voice_deleted_use WHERE tenant_id = $1 AND user_id = $2 AND received_at >= `+voiceDayStart+`),
			(SELECT coalesce(sum(seconds), 0) FROM voice_commands WHERE tenant_id = $1 AND NOT over AND received_at >= `+voiceMonthStart+`)
			  + (SELECT coalesce(sum(seconds), 0) FROM voice_answers_heard WHERE tenant_id = $1 AND heard_at >= `+voiceMonthStart+`)
			  + (SELECT coalesce(sum(seconds), 0) FROM delivery_said WHERE tenant_id = $1 AND seconds > 0 AND said_at >= `+voiceMonthStart+`)
			  + (SELECT coalesce(sum(seconds), 0) FROM voice_deleted_use WHERE tenant_id = $1 AND received_at >= `+voiceMonthStart+`),
			(SELECT count(*) FROM voice_commands WHERE tenant_id = $1 AND over AND part_of IS NULL AND from_note IS NULL AND received_at >= `+voiceDayStart+`)
			  + (SELECT count(*) FROM voice_deleted_use WHERE tenant_id = $1 AND over AND received_at >= `+voiceDayStart+`)`,
		tenant, user).Scan(&u.today, &u.todaySeconds, &u.monthSeconds, &u.overToday)
	return u, err
}

// voiceAllowanceTx reads the business's voice settings and whether a
// recording of seconds is over the person's day or the business's month
// (limit, its minutes; 0 for none): the reason it is kept unread, or "";
// and how many the business has kept over it today. It holds the
// business's allowance until tx ends, so what is counted and what is
// kept after it are one: two recordings at once never both fit in what
// one leaves.
func voiceAllowanceTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, seconds, limit int) (voiceSettings, string, int, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('voice-allowance:' || $1::text, 0))`, tenant); err != nil {
		return voiceSettings{}, "", 0, err
	}
	set, err := voiceSettingsTx(ctx, tx, tenant)
	if err != nil {
		return set, "", 0, err
	}
	u, err := voiceUseTx(ctx, tx, tenant, user)
	if err != nil {
		return set, "", 0, err
	}
	switch {
	case u.today >= voiceDayCommands || u.todaySeconds+seconds > voiceDaySeconds:
		return set, voiceOverDay, u.overToday, nil
	case limit > 0 && u.monthSeconds+seconds > limit*60:
		return set, voiceOverMonth, u.overToday, nil
	}
	return set, "", u.overToday, nil
}

// voiceMonthLimit is the business's voice minutes a month (0: no limit).
func (s *Server) voiceMonthLimit(ctx context.Context, tenant uuid.UUID) (int, error) {
	if s.Store == nil {
		return 0, nil
	}
	lim, err := s.Store.LimitsFor(ctx, tenant)
	if err != nil {
		return 0, err
	}
	return lim.VoiceMinutesMonthly, nil
}

// --- the evening notice, and the warning before a recording goes ---

// voiceTell tells each person with voice commands to sort, once a day
// after the business closes (its closing time, else the evening sales
// total's hour), how many wait; and warns of recordings waiting to be
// sorted that are deleted within seven days (§7, §14). In the bell, which
// the phone is also told of.
func (s *Server) voiceTell(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id FROM taskiem_voice_to_tell()`)
	if err != nil {
		return err
	}
	type who struct{ tenant, user uuid.UUID }
	people, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (who, error) {
		var w who
		return w, r.Scan(&w.tenant, &w.user)
	})
	if err != nil {
		return err
	}
	now := s.now().In(storefront.Lagos)
	var errs []error
	for _, w := range people {
		if ctx.Err() != nil {
			break
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{w.tenant}, func(tx pgx.Tx) error {
			return voiceTellTx(ctx, tx, w.tenant, w.user, now)
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func voiceTellTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, now time.Time) error {
	if err := voicePaymentsSettledTx(ctx, tx, tenant, user); err != nil {
		return err
	}
	var by map[string]int
	count := func() (int, error) {
		by = map[string]int{}
		rows, err := tx.Query(ctx, `SELECT CASE WHEN state = ANY ('{held,ready_to_pay,unsorted,waiting}') THEN state ELSE 'twice' END, count(*)
			FROM voice_commands v WHERE tenant_id = $1 AND user_id = $2`+voicePayStillWaits+` AND (state = ANY ('{held,ready_to_pay,unsorted,waiting}') OR twice AND NOT twice_seen)
			GROUP BY 1`, tenant, user)
		if err != nil {
			return 0, err
		}
		n := 0
		for rows.Next() {
			var k string
			var c int
			if err := rows.Scan(&k, &c); err != nil {
				rows.Close()
				return 0, err
			}
			by[k] = c
			n += c
		}
		return n, rows.Err()
	}
	// Patient (§25.5): no warning that a recording goes; what waits keeps
	// its sound. The evening line only when asked for, and only with a
	// question.
	set, err := voiceSettingsTx(ctx, tx, tenant)
	if err != nil || !set.RemindEvening || !set.On {
		return err
	}
	// The evening notice: after closing, once a day; with no shop page yet,
	// after the usual evening hour.
	var hours storefront.Hours
	sf, err := storefront.Get(ctx, tx, tenant)
	switch {
	case err == nil:
		hours = sf.Draft.Hours
	case !errors.Is(err, storefront.ErrNotFound):
		return err
	}
	if now.Before(stock.Closes(hours, now)) {
		return nil
	}
	n, err := count()
	if err != nil || n == 0 {
		return err
	}
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)
	tag, err := tx.Exec(ctx, `INSERT INTO voice_told (tenant_id, user_id, day) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tenant, user, day.Format("2006-01-02"))
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	title := "Taskiem has a question when you have a minute"
	if n > 1 {
		title = "Taskiem has " + strconv.Itoa(n) + " questions when you have a minute"
	}
	return notices.AddTx(ctx, tx, tenant, []uuid.UUID{user}, notices.Notice{Kind: "voice_to_sort", Title: title,
		Body: voiceSortBody(by), Link: "/voice?tab=to_sort", Group: "voice_to_sort"})
}

// voiceSortBody says what the questions are: "2 to answer · 1 message ·
// 1 to pay".
func voiceSortBody(by map[string]int) string {
	var parts []string
	add := func(k, one, many string) {
		switch n := by[k]; {
		case n == 1:
			parts = append(parts, one)
		case n > 1:
			parts = append(parts, strconv.Itoa(n)+" "+many)
		}
	}
	add("unsorted", "1 to answer", "to answer")
	add("held", "1 message", "messages")
	add("ready_to_pay", "1 to pay", "to pay")
	add("waiting", "1 waiting for a tap", "waiting for a tap")
	add("twice", "1 said twice?", "said twice?")
	return strings.Join(parts, " · ")
}

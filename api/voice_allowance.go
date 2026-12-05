package api

// The voice allowance (docs/spec/voice.md D14, §18): each person up to 300
// commands or 60 minutes a day; the business's minutes a month follow its
// plan (voice_minutes_monthly). Over either, a recording is still kept,
// put in Not sorted yet with why, to play and fill in by hand: never
// refused, never lost.

import (
	"context"
	"errors"
	"net/http"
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

// voiceAllowance reads the business's voice settings and whether a
// recording of seconds is over the person's day or the business's month:
// the reason it is kept unread, or "".
func (s *Server) voiceAllowance(r *http.Request, seconds int) (voiceSettings, string, error) {
	p := principalFrom(r.Context())
	limit, err := s.voiceMonthLimit(r.Context(), p.TenantID)
	if err != nil {
		return voiceSettings{}, "", err
	}
	var set voiceSettings
	var today, todaySeconds, monthSeconds int
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if set, err = voiceSettingsTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `SELECT count(*) FILTER (WHERE user_id = $2 AND received_at >= date_trunc('day', now())),
				coalesce(sum(seconds) FILTER (WHERE user_id = $2 AND received_at >= date_trunc('day', now())), 0),
				coalesce(sum(seconds) FILTER (WHERE state <> 'unsorted' OR reason NOT LIKE 'Over %'), 0)
			FROM voice_commands WHERE tenant_id = $1 AND received_at >= date_trunc('month', now())`, p.TenantID, p.UserID).
			Scan(&today, &todaySeconds, &monthSeconds)
	})
	if err != nil {
		return set, "", err
	}
	switch {
	case today >= voiceDayCommands || todaySeconds+seconds > voiceDaySeconds:
		return set, voiceOverDay, nil
	case limit > 0 && monthSeconds+seconds > limit*60:
		return set, voiceOverMonth, nil
	}
	return set, "", nil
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
	var by map[string]int
	count := func() (int, error) {
		by = map[string]int{}
		rows, err := tx.Query(ctx, `SELECT CASE WHEN state = ANY ('{held,ready_to_pay,unsorted,waiting}') THEN state ELSE 'twice' END, count(*)
			FROM voice_commands WHERE tenant_id = $1 AND user_id = $2 AND (state = ANY ('{held,ready_to_pay,unsorted,waiting}') OR twice AND NOT twice_seen)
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
	// The warning: recordings to sort that go within seven days, once.
	var going int
	var first *time.Time
	if err := tx.QueryRow(ctx, `WITH w AS (UPDATE voice_commands SET warned_at = now()
			WHERE tenant_id = $1 AND user_id = $2 AND warned_at IS NULL AND audio_path IS NOT NULL AND audio_until <= now() + interval '7 days'
			  AND (state = ANY ('{held,ready_to_pay,unsorted,waiting}') OR twice AND NOT twice_seen)
			RETURNING audio_until)
		SELECT count(*), min(audio_until) FROM w`, tenant, user).Scan(&going, &first); err != nil {
		return err
	}
	if going > 0 && first != nil {
		title := "1 recording to sort is deleted soon"
		if going > 1 {
			title = strconv.Itoa(going) + " recordings to sort are deleted soon"
		}
		if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{user}, notices.Notice{Kind: "voice_deleting", Level: notices.Warning, Title: title,
			Body: "Play them and sort them before " + first.In(storefront.Lagos).Format("2 January") + ", when their recordings are deleted; the words stay.",
			Link: "/voice?tab=to_sort", Group: "voice_deleting"}); err != nil {
			return err
		}
	}
	// The evening notice: after closing, once a day.
	sf, err := storefront.Get(ctx, tx, tenant)
	if err != nil {
		return err
	}
	if now.Before(stock.Closes(sf.Draft.Hours, now)) {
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
	title := "1 voice command to sort"
	if n > 1 {
		title = strconv.Itoa(n) + " voice commands to sort"
	}
	return notices.AddTx(ctx, tx, tenant, []uuid.UUID{user}, notices.Notice{Kind: "voice_to_sort", Title: title,
		Body: voiceSortBody(by), Link: "/voice?tab=to_sort", Group: "voice_to_sort"})
}

// voiceSortBody says what waits: "2 not understood · 1 message · 1 to pay".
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
	add("unsorted", "1 not understood", "not understood")
	add("held", "1 message", "messages")
	add("ready_to_pay", "1 to pay", "to pay")
	add("waiting", "1 waiting for a tap", "waiting for a tap")
	add("twice", "1 said twice?", "said twice?")
	return strings.Join(parts, " · ")
}

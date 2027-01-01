package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Clocking in and out (docs/spec/chat-five-more-flows.md, phase 3 plan,
// step 3). Anyone of a business says "in" and "out" in chat (WhatsApp,
// Telegram, the Taskiem chat); a shift manager's handover clocks them out;
// a location shared on WhatsApp goes with the clock-in. Measured against
// their usual hours (staff_profile.go): 15 minutes after a shift should
// start with no "in", those who run the business are told once; a shift
// left open 4 hours past its end is closed at its end ("closed by
// Taskiem"), one with no usual hours after 16 hours.

const (
	staffLateAfter   = 15 * time.Minute
	staffLateUntil   = 3 * time.Hour  // a start this long ago is not told late any more
	staffAutoClose   = 4 * time.Hour  // past a shift's usual end
	staffNoRotaClose = 16 * time.Hour // open this long with no usual hours
)

// staffClock is one shift, from in to out.
type staffClock struct {
	ID     uuid.UUID  `json:"id"`
	User   uuid.UUID  `json:"user_id"`
	Name   string     `json:"name,omitempty"`
	In     time.Time  `json:"in_at"`
	Out    *time.Time `json:"out_at,omitempty"`
	OutHow string     `json:"out_how,omitempty"`
	Where  string     `json:"in_where,omitempty"`
}

// shiftOn is a rota day's shift on a date (Lagos): its start and end, an
// end before the start being the next day.
func shiftOn(day time.Time, r rotaShift) (time.Time, time.Time) {
	at := func(hm string) time.Time {
		t, _ := time.ParseInLocation("15:04", hm, storefront.Lagos)
		return time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, storefront.Lagos)
	}
	start, end := at(r.Start), at(r.End)
	if !end.After(start) {
		end = end.AddDate(0, 0, 1)
	}
	return start, end
}

// rotaDayOf is a date's rota day ("mon").
func rotaDayOf(t time.Time) string { return rotaDays[(int(t.Weekday())+6)%7] }

// rotaShiftOn is a person's usual shift on a date, if they have one.
func rotaShiftOn(rota []rotaShift, day time.Time) (rotaShift, bool) {
	i := slices.IndexFunc(rota, func(r rotaShift) bool { return r.Day == rotaDayOf(day) })
	if i < 0 {
		return rotaShift{}, false
	}
	return rota[i], true
}

// openClockTx is a person's open shift, or nil.
func openClockTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) (*staffClock, error) {
	var c staffClock
	err := tx.QueryRow(ctx, `SELECT id, user_id, in_at, COALESCE(in_where, '') FROM staff_clock WHERE tenant_id = $1 AND user_id = $2 AND out_at IS NULL FOR UPDATE`, tenant, user).
		Scan(&c.ID, &c.User, &c.In, &c.Where)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

// clockInTx opens a shift, or answers the one already open (already).
func clockInTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, how, where string, at time.Time) (*staffClock, bool, error) {
	open, err := openClockTx(ctx, tx, tenant, user)
	if err != nil || open != nil {
		return open, open != nil, err
	}
	c := &staffClock{ID: uuid.Must(uuid.NewV7()), User: user, In: at, Where: where}
	_, err = tx.Exec(ctx, `INSERT INTO staff_clock (id, tenant_id, user_id, in_at, in_how, in_where) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))`,
		c.ID, tenant, user, at, how, where)
	return c, false, err
}

// clockOutTx closes a person's open shift at at; nil when none was open.
func clockOutTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, how string, at time.Time) (*staffClock, error) {
	open, err := openClockTx(ctx, tx, tenant, user)
	if err != nil || open == nil {
		return nil, err
	}
	if at.Before(open.In) {
		at = open.In
	}
	if _, err := tx.Exec(ctx, `UPDATE staff_clock SET out_at = $2, out_how = $3 WHERE id = $1`, open.ID, at, how); err != nil {
		return nil, err
	}
	// The shift over, the orders they were on are let go (busy day).
	if _, err := orderqueue.ReleaseAllTx(ctx, tx, tenant, user); err != nil {
		return nil, err
	}
	open.Out, open.OutHow = &at, how
	return open, nil
}

// hoursWords is a length of time as people say it: "8 hours 3 minutes".
func hoursWords(d time.Duration) string {
	d = d.Round(time.Minute)
	h, m := int(d.Hours()), int(d.Minutes())%60
	switch {
	case h == 0:
		return plural(m, "minute")
	case m == 0:
		return plural(h, "hour")
	}
	return plural(h, "hour") + " " + plural(m, "minute")
}

func plural(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}

// clockAt is a time as a clock-in reply says it: "08:02".
func clockAt(t time.Time) string { return t.In(storefront.Lagos).Format("15:04") }

// --- in chat ---

// staffClockWords are what clocks in and out, said alone.
var (
	clockInWords  = []string{"in", "clock in", "clocking in", "i'm in", "im in", "i am in", "clock me in", "start shift", "start my shift"}
	clockOutWords = []string{"out", "clock out", "clocking out", "i'm out", "im out", "i am out", "clock me out", "end shift", "end my shift"}
	whoInWords    = []string{"who is in", "who's in", "whos in", "who is at work", "who is working"}
	// "is Kemi at the shop": answered with all who are in, once Kemi is one
	// of the staff.
	isInWords = regexp.MustCompile(`^(?:is|has) (.+?) (?:(?:at|in) (?:the )?(?:shop|store|work|office)|in|come in|clocked in)(?: today| now| yet)?$`)
)

// waStaffClock answers "in", "out" and "who is in"; false for other words.
func (s *Server) waStaffClock(ctx context.Context, c *chat, cmd string) (bool, error) {
	cmd = strings.TrimRight(strings.TrimSpace(cmd), ".!?")
	switch {
	case slices.Contains(clockInWords, cmd):
		return true, s.waClock(ctx, c, true, "")
	case slices.Contains(clockOutWords, cmd):
		return true, s.waClock(ctx, c, false, "")
	case slices.Contains(whoInWords, cmd):
		return true, s.waWhoIsIn(ctx, c)
	}
	if m := isInWords.FindStringSubmatch(cmd); m != nil {
		if hit, err := s.onTeam(ctx, c, m[1]); err != nil || !hit {
			return false, err
		}
		return true, s.waWhoIsIn(ctx, c)
	}
	return false, nil
}

// waClock clocks the person in (with where, a maps link, when shared) or out.
func (s *Server) waClock(ctx context.Context, c *chat, in bool, where string) error {
	now := s.staffNow()
	how := "chat"
	if c.ch.Name() == "web" {
		how = "web"
	}
	var reply string
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if in {
			open, already, err := clockInTx(ctx, tx, c.tenant.ID, c.p.UserID, how, where, now)
			if err != nil {
				return err
			}
			switch {
			case already && where != "" && open.Where == "":
				if _, err := tx.Exec(ctx, `UPDATE staff_clock SET in_where = $2 WHERE id = $1`, open.ID, where); err != nil {
					return err
				}
				reply = "Your location is with today's clock-in."
			case already:
				reply = fmt.Sprintf("You clocked in at %s. Send out when you finish.", clockAt(open.In))
			default:
				reply = fmt.Sprintf("Clocked in at %s. Have a good shift. Send out when you finish.", clockAt(now))
			}
			return nil
		}
		closed, err := clockOutTx(ctx, tx, c.tenant.ID, c.p.UserID, how, now)
		if err != nil {
			return err
		}
		if closed == nil {
			reply = "You are not clocked in. Send in when you start."
			return nil
		}
		reply = fmt.Sprintf("Clocked out at %s: %s today. Thank you.", clockAt(now), hoursWords(now.Sub(closed.In)))
		return nil
	})
	if err != nil {
		return err
	}
	return c.say(ctx, s, reply)
}

// clockPlace takes a location a person shared just after clocking in
// (within 30 minutes, and only once): that clock-in carries it. Any other
// location is not for clocking (an address, a delivery): false, and it
// goes where it always went. Sharing a location never clocks anyone in.
func (s *Server) clockPlace(ctx context.Context, c *chat) (bool, error) {
	if c.in.Location == "" || c.tenant.ID == uuid.Nil || c.p == nil || c.p.UserID == uuid.Nil {
		return false, nil
	}
	now := s.staffNow()
	taken := false
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE staff_clock SET in_where = $3 WHERE tenant_id = $1 AND user_id = $2 AND out_at IS NULL
			AND in_where IS NULL AND in_at > $4`, c.tenant.ID, c.p.UserID, clip(c.in.Location, 200), now.Add(-clockPlaceWait))
		taken = err == nil && tag.RowsAffected() == 1
		return err
	}); err != nil || !taken {
		return false, err
	}
	return true, c.say(ctx, s, "Your location is with today's clock-in.")
}

// clockPlaceWait is how long after "in" a shared location goes with it.
const clockPlaceWait = 30 * time.Minute

// waWhoIsIn is "who is in": for those who run the business.
func (s *Server) waWhoIsIn(ctx context.Context, c *chat) error {
	if !c.p.Can(PermMemberManage + "|" + PermInvoiceManage) {
		return c.say(ctx, s, "Only those who run the business see who is in.")
	}
	var now staffNow
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		now, err = staffNowTx(ctx, tx, c.tenant.ID, s.staffNow())
		return err
	}); err != nil {
		return err
	}
	return c.say(ctx, s, now.words())
}

// staffNow is who is in now and who is late, for the briefing, "who is
// in" and the Staff page.
type staffNow struct {
	In   []staffClock `json:"in"`
	Late []staffLate  `json:"late"`
}

// staffLate is someone whose shift should have started and who has not
// clocked in.
type staffLate struct {
	User uuid.UUID `json:"user_id"`
	Name string    `json:"name"`
	Due  string    `json:"due"` // "08:00"
	// start is when the shift began.
	start time.Time
}

func (n staffNow) words() string {
	if len(n.In) == 0 && len(n.Late) == 0 {
		return "No one is clocked in."
	}
	var lines []string
	if len(n.In) > 0 {
		var names []string
		for _, c := range n.In {
			names = append(names, c.Name+" (since "+clockAt(c.In)+")")
		}
		lines = append(lines, "In now: "+strings.Join(names, ", ")+".")
	}
	if len(n.Late) > 0 {
		var names []string
		for _, l := range n.Late {
			names = append(names, l.Name+" (due "+l.Due+")")
		}
		lines = append(lines, "Not in yet: "+strings.Join(names, ", ")+".")
	}
	return strings.Join(lines, "\n")
}

// staffPeopleRota is each member's name and usual hours.
type staffPeopleRota struct {
	User uuid.UUID
	Name string
	Rota []rotaShift
}

func staffRotasTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]staffPeopleRota, error) {
	rows, err := tx.Query(ctx, `SELECT u.id, CASE WHEN u.name = '' THEN 'Someone' ELSE u.name END, COALESCE(p.rota, '[]')
		FROM (SELECT DISTINCT user_id FROM memberships WHERE tenant_id = $1) m JOIN users u ON u.id = m.user_id
		LEFT JOIN staff_profiles p ON p.tenant_id = $1 AND p.user_id = u.id ORDER BY lower(u.name)`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (staffPeopleRota, error) {
		var x staffPeopleRota
		var raw []byte
		if err := r.Scan(&x.User, &x.Name, &raw); err != nil {
			return x, err
		}
		return x, json.Unmarshal(raw, &x.Rota)
	})
}

// staffNowTx is who is in at now, and who is late (due 15 minutes ago or
// more, their shift not over, and not in). A shift that began yesterday
// and runs past midnight is looked at too.
func staffNowTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, now time.Time) (staffNow, error) {
	out := staffNow{In: []staffClock{}, Late: []staffLate{}}
	people, err := staffRotasTx(ctx, tx, tenant)
	if err != nil {
		return out, err
	}
	rows, err := tx.Query(ctx, `SELECT id, user_id, in_at, out_at, COALESCE(in_where, '') FROM staff_clock WHERE tenant_id = $1 AND (out_at IS NULL OR in_at > $2)`, tenant, now.Add(-24*time.Hour))
	if err != nil {
		return out, err
	}
	recent, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (staffClock, error) {
		var c staffClock
		return c, r.Scan(&c.ID, &c.User, &c.In, &c.Out, &c.Where)
	})
	if err != nil {
		return out, err
	}
	var open map[uuid.UUID]bool
	if err := func() error {
		rows, err := tx.Query(ctx, `SELECT user_id FROM staff_clock WHERE tenant_id = $1 AND out_at IS NULL`, tenant)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		open = map[uuid.UUID]bool{}
		for _, id := range ids {
			open[id] = true
		}
		return err
	}(); err != nil {
		return out, err
	}
	today := now.In(storefront.Lagos)
	for _, p := range people {
		for _, c := range recent {
			if c.User == p.User && open[p.User] && c.Out == nil {
				c.Name = p.Name
				out.In = append(out.In, c)
				break
			}
		}
		if open[p.User] {
			continue
		}
		for _, day := range []time.Time{today, today.AddDate(0, 0, -1)} {
			r, ok := rotaShiftOn(p.Rota, day)
			if !ok {
				continue
			}
			start, end := shiftOn(day, r)
			if now.Before(start.Add(staffLateAfter)) || !now.Before(end) {
				continue
			}
			came := slices.ContainsFunc(recent, func(c staffClock) bool { return c.User == p.User && !c.In.Before(start.Add(-2*time.Hour)) })
			if !came {
				out.Late = append(out.Late, staffLate{User: p.User, Name: p.Name, Due: r.Start, start: start})
				break
			}
		}
	}
	return out, nil
}

// --- the job ---

// staffNow is the time the staff job and replies read (BriefingClock in tests).
func (s *Server) staffNow() time.Time {
	if s.BriefingClock != nil {
		return s.BriefingClock()
	}
	return time.Now()
}

// chatNow is the time a message is read against: now, or, of a voice
// command, when it was said ("close the shop till 9pm", tapped after 9).
func (s *Server) chatNow(c *chat) time.Time {
	now := s.staffNow()
	if c.saidAt.IsZero() {
		return now
	}
	return now.Add(-max(0, time.Since(c.saidAt)))
}

// StaffTick does the staff job once: tells who is late, closes shifts left
// open. Run every minute.
func (s *Server) StaffTick(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT taskiem_staff_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	now := s.staffNow()
	for _, tenant := range tenants {
		if err := s.staffTickTenant(ctx, tenant, now); err != nil && ctx.Err() == nil {
			s.Logger.Warn("staff: the job", "tenant", tenant, "err", err)
		}
		if err := s.staffTaskTick(ctx, tenant, now); err != nil && ctx.Err() == nil {
			s.Logger.Warn("staff: the tasks job", "tenant", tenant, "err", err)
		}
	}
	return nil
}

func (s *Server) staffTickTenant(ctx context.Context, tenant uuid.UUID, now time.Time) error {
	var late []staffLate
	var shut []staffClock
	var business string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		people, err := staffRotasTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
			return err
		}
		// Shifts left open: closed at their usual end, or after 16 hours.
		rows, err := tx.Query(ctx, `SELECT id, user_id, in_at FROM staff_clock WHERE tenant_id = $1 AND out_at IS NULL`, tenant)
		if err != nil {
			return err
		}
		open, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (staffClock, error) {
			var c staffClock
			return c, r.Scan(&c.ID, &c.User, &c.In)
		})
		if err != nil {
			return err
		}
		for _, c := range open {
			end := c.In.Add(staffNoRotaClose)
			wait := time.Duration(0)
			i := slices.IndexFunc(people, func(p staffPeopleRota) bool { return p.User == c.User })
			if i >= 0 {
				day := c.In.In(storefront.Lagos)
				if r, ok := rotaShiftOn(people[i].Rota, day); ok {
					_, e := shiftOn(day, r)
					if e.After(c.In) {
						end, wait = e, staffAutoClose
					}
				}
			}
			if now.Before(end.Add(wait)) {
				continue
			}
			if _, err := tx.Exec(ctx, `UPDATE staff_clock SET out_at = $2, out_how = 'auto' WHERE id = $1 AND out_at IS NULL`, c.ID, end); err != nil {
				return err
			}
			// The shift over, the orders they were on are let go, as when
			// they say out.
			if _, err := orderqueue.ReleaseAllTx(ctx, tx, tenant, c.User); err != nil {
				return err
			}
			c.Out = &end
			shut = append(shut, c)
		}
		state, err := staffNowTx(ctx, tx, tenant, now)
		if err != nil {
			return err
		}
		for _, l := range state.Late {
			if now.After(l.start.Add(staffLateUntil)) {
				continue
			}
			day := l.start.Format("2006-01-02")
			tag, err := tx.Exec(ctx, `INSERT INTO staff_notices (tenant_id, key) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tenant, "late:"+l.User.String()+":"+day)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				late = append(late, l)
			}
		}
		_, err = tx.Exec(ctx, `DELETE FROM staff_notices n WHERE n.tenant_id = $1 AND n.sent_at < now() - interval '30 days'
			AND NOT EXISTS (SELECT 1 FROM staff_tasks t WHERE t.tenant_id = $1 AND t.state = 'open' AND n.key IN ('task-late:' || t.id, 'task-nudge:' || t.id))`, tenant)
		return err
	})
	if err != nil {
		return err
	}
	for _, c := range shut {
		at := c.Out.In(storefront.Lagos)
		s.tellAbout(ctx, tenant, []uuid.UUID{c.User}, "clock:"+c.ID.String(), "You did not say out at "+business,
			"Taskiem closed the shift you began at "+clockAt(c.In)+", at "+at.Format("15:04 on 2 January")+". If that is not when you finished, tell whoever runs the business: they can correct it on Staff.", nil, nil)
	}
	for _, l := range late {
		// Never the person themselves; those who cannot open the person's
		// page (a shift manager) open Tasks, where they ask someone else.
		words := func(lang.Tag) (string, string) {
			return l.Name + " has not clocked in", "Due at " + l.Due + " at " + business + "."
		}
		ctx := withoutUser(ctx, l.User)
		s.tellHolders(ctx, tenant, []string{PermMemberManage}, "late:"+l.User.String(), "/staff/"+l.User.String(), words)
		s.tellPeopleSent(ctx, tenant, func(tx pgx.Tx) ([]uuid.UUID, error) {
			run, err := holdersTx(ctx, tx, PermInvoiceManage)
			if err != nil {
				return nil, err
			}
			told, err := holdersTx(ctx, tx, PermMemberManage)
			return slices.DeleteFunc(run, func(u uuid.UUID) bool { return slices.Contains(told, u) }), err
		}, "late:"+l.User.String(), "/tasks", words, nil, nil)
	}
	return nil
}

// --- the web ---

// staffClockDay is GET /v1/staff/clock?day=YYYY-MM-DD: the shifts of a
// day (Lagos; today when none), who is in now and who is late. A day's
// shifts are those that overlap it: begun that day, or begun before and
// still open or ended after midnight (an evening shift stays on the new
// day's list, "In now", past 00:00).
func (s *Server) staffClockDay(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	now := s.staffNow()
	day := now.In(storefront.Lagos)
	if q := r.URL.Query().Get("day"); q != "" {
		d, err := time.ParseInLocation("2006-01-02", q, storefront.Lagos)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: day is a date, like 2026-11-09", errBadRequest))
			return
		}
		day = d
	}
	from := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, storefront.Lagos)
	var out struct {
		Day    string       `json:"day"`
		Shifts []staffClock `json:"shifts"`
		staffNow
	}
	out.Day = from.Format("2006-01-02")
	if err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT c.id, c.user_id, CASE WHEN u.name = '' THEN 'Someone' ELSE u.name END, c.in_at, c.out_at, COALESCE(c.out_how, ''), COALESCE(c.in_where, '')
			FROM staff_clock c JOIN users u ON u.id = c.user_id
			WHERE c.tenant_id = $1 AND c.in_at < $3 AND (c.in_at >= $2 OR c.out_at IS NULL OR c.out_at > $2) ORDER BY c.in_at`, p.TenantID, from, from.AddDate(0, 0, 1))
		if err != nil {
			return err
		}
		if out.Shifts, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (staffClock, error) {
			var c staffClock
			return c, row.Scan(&c.ID, &c.User, &c.Name, &c.In, &c.Out, &c.OutHow, &c.Where)
		}); err != nil {
			return err
		}
		out.staffNow, err = staffNowTx(r.Context(), tx, p.TenantID, now)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// correctClock is PUT /v1/staff/clock/{id} {in_at, out_at}: a shift put
// right by those who manage the staff, never one's own (their hours are
// what they are paid by). The audit log keeps what it was.
func (s *Server) correctClock(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		In  time.Time `json:"in_at"`
		Out time.Time `json:"out_at"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	now := s.staffNow()
	switch {
	case in.In.IsZero() || in.Out.IsZero():
		err = fmt.Errorf("%w: give when the shift began and when it ended", errBadRequest)
	case !in.Out.After(in.In):
		err = fmt.Errorf("%w: the shift must end after it began", errBadRequest)
	case in.Out.After(now):
		err = fmt.Errorf("%w: the shift cannot end later than now", errBadRequest)
	case in.Out.Sub(in.In) > 24*time.Hour:
		err = fmt.Errorf("%w: a shift is 24 hours at most", errBadRequest)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var c staffClock
	var name, business string
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `SELECT c.user_id, c.in_at, c.out_at, CASE WHEN u.name = '' THEN 'Someone' ELSE u.name END, t.name
			FROM staff_clock c JOIN users u ON u.id = c.user_id JOIN tenants t ON t.id = c.tenant_id WHERE c.tenant_id = $1 AND c.id = $2 FOR UPDATE OF c`, p.TenantID, id).
			Scan(&c.User, &c.In, &c.Out, &name, &business); err != nil {
			return err
		}
		if c.User == p.UserID && !slices.Contains(p.Roles, "owner") {
			return fmt.Errorf("%w: someone else corrects your own hours", errForbidden)
		}
		if c.In.Sub(in.In).Abs() > 24*time.Hour {
			return fmt.Errorf("%w: that is another day's shift", errBadRequest)
		}
		var clash bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM staff_clock WHERE tenant_id = $1 AND user_id = $2 AND id <> $3 AND in_at < $5 AND COALESCE(out_at, 'infinity') > $4)`,
			p.TenantID, c.User, id, in.In, in.Out).Scan(&clash); err != nil {
			return err
		}
		if clash {
			return fmt.Errorf("%w: %s has another shift in those hours", errConflict, name)
		}
		if _, err := tx.Exec(r.Context(), `UPDATE staff_clock SET in_at = $2, out_at = $3, out_how = 'web' WHERE id = $1`, id, in.In, in.Out); err != nil {
			return err
		}
		return auditTx(r, tx, "staff.clock_correct", c.User.String(), map[string]any{"shift": id, "in_at": in.In, "out_at": in.Out, "in_was": c.In, "out_was": c.Out})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Corrected "+name+"'s hours")
	if c.User != p.UserID {
		from, to := in.In.In(storefront.Lagos), in.Out.In(storefront.Lagos)
		s.background(r.Context(), "clock corrected", func(ctx context.Context) {
			s.tellAbout(ctx, p.TenantID, []uuid.UUID{c.User}, "clock:"+id.String(), "Your hours at "+business+" were corrected",
				"Your shift of "+from.Format("2 January")+" is now "+clockAt(from)+" to "+clockAt(to)+".", nil, nil)
		})
	}
	writeJSON(w, http.StatusOK, staffClock{ID: id, User: c.User, Name: name, In: in.In, Out: &in.Out, OutHow: "web"})
}

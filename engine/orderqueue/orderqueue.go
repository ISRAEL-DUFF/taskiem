// Package orderqueue is a business's orders as a day of work (build plan
// "a busy day of orders"; docs/spec/busy-day.md): every kind of order
// (shop, app, chat, linked) in one set of stages, who is on each one,
// where it is made from, and how many there are today, read at once at
// any volume.
//
//   - Stages: to_accept, awaiting (the customer is to pay or agree a
//     price), working (and working2, a second named step), ready,
//     on_the_way, done, cancelled. The database keeps an order's stage
//     with its status (migration 01509), whoever changes it; the steps
//     only a person can take (working to ready) are taken here (MoveTx).
//     A business chooses which middle stages it uses and what it calls
//     them (Settings).
//   - Taking ("I'm on it", TakeTx): one person at a time, until they let
//     go, move it to done, sign out or clock out (ReleaseAllTx), or leave
//     it idle past the business's idle time, after which it reads as free
//     (Holder) and anyone may take it. Owners and managers move it to
//     someone else (ReassignTx).
//   - Places (PlacesTx): every business that takes orders has its main
//     place, made with its first order, never shown while it is the only
//     one.
//   - Counts (CountsTx): orders and their total per day, place and stage,
//     kept by the database in the same transaction as each order.
//   - Item kinds (KindsTx): how each item is sold; an item never set
//     works as before (counted where its stock is on, else not limited).
package orderqueue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The stages, in the order an order goes through them.
const (
	ToAccept  = "to_accept"
	Awaiting  = "awaiting"
	Working   = "working"
	Working2  = "working2"
	Ready     = "ready"
	OnTheWay  = "on_the_way"
	Done      = "done"
	Cancelled = "cancelled"
)

// Stages is every stage, in order.
var Stages = []string{ToAccept, Awaiting, Working, Working2, Ready, OnTheWay, Done, Cancelled}

// Open reports whether an order in stage is still to be dealt with.
func Open(stage string) bool { return stage != Done && stage != Cancelled }

// Errors the API turns into answers.
var (
	ErrNoOrder  = errors.New("orderqueue: no such order")
	ErrClosed   = errors.New("orderqueue: the order is done or cancelled")
	ErrSettings = errors.New("orderqueue: settings")
	ErrMove     = errors.New("orderqueue: cannot move the order there")
	ErrNotYours = errors.New("orderqueue: someone else is on it")
)

// TakenError is an order someone else is on.
type TakenError struct {
	By    uuid.UUID
	Since time.Time
}

func (e *TakenError) Error() string { return "orderqueue: the order is taken" }
func (e *TakenError) Is(target error) bool {
	return target == ErrNotYours
}

// Settings is how a business works its orders.
type Settings struct {
	WorkingOn     bool   `json:"working_on"`
	WorkingName   string `json:"working_name"`
	Working2Name  string `json:"working2_name,omitempty"`
	ReadyOn       bool   `json:"ready_on"`
	ReadyName     string `json:"ready_name"`
	OnTheWayOn    bool   `json:"on_the_way_on"`
	OnTheWayName  string `json:"on_the_way_name"`
	DayEnd        string `json:"day_end"` // "22:00"
	TakeIdleMins  int    `json:"take_idle_minutes"`
	dayEndMinutes int
}

// Defaults are a business's settings until it changes them.
func Defaults() Settings {
	return Settings{WorkingOn: true, WorkingName: "Preparing", ReadyOn: true, ReadyName: "Ready",
		OnTheWayOn: true, OnTheWayName: "On the way", DayEnd: "22:00", TakeIdleMins: 30, dayEndMinutes: 22 * 60}
}

// Name is what the business calls a stage.
func (s Settings) Name(stage string) string {
	switch stage {
	case ToAccept:
		return "To accept"
	case Awaiting:
		return "Waiting for the customer"
	case Working:
		return s.WorkingName
	case Working2:
		if s.Working2Name != "" {
			return s.Working2Name
		}
		return s.WorkingName
	case Ready:
		return s.ReadyName
	case OnTheWay:
		return s.OnTheWayName
	case Done:
		return "Done"
	case Cancelled:
		return "Cancelled"
	}
	return stage
}

// Used is the stages the business works with, in order: the middle ones
// it turned off are left out.
func (s Settings) Used() []string {
	out := []string{ToAccept, Awaiting}
	if s.WorkingOn {
		out = append(out, Working)
		if s.Working2Name != "" {
			out = append(out, Working2)
		}
	}
	if s.ReadyOn {
		out = append(out, Ready)
	}
	if s.OnTheWayOn {
		out = append(out, OnTheWay)
	}
	return append(out, Done, Cancelled)
}

// Shown is the stage an order in stage is shown in: a stage the business
// does not use reads as the next one it does (an order the database put
// to work, at a business that goes straight from accepting to ready, is
// ready); a stage with no open one after it reads as the last open one
// before it (out with a rider, at a business that does not use on the
// way, is ready: not done until delivered).
func (s Settings) Shown(stage string) string {
	used := s.Used()
	for _, u := range used {
		if u == stage {
			return stage
		}
	}
	// The next stage it uses still open, else the last one before.
	at := index(stage)
	for _, u := range used {
		if index(u) > at && Open(u) {
			return u
		}
	}
	for i := len(used) - 1; i >= 0; i-- {
		if index(used[i]) < at && Open(used[i]) {
			return used[i]
		}
	}
	return stage
}

// Next is the stage a person moves an order on to from stage (as shown),
// or "" when it has none (to accept is accepted, not moved; awaiting is
// the customer's). A pickup order skips on the way.
func (s Settings) Next(stage string, pickup bool) string {
	if stage == ToAccept || stage == Awaiting || !Open(stage) {
		return ""
	}
	used := s.Used()
	at := index(s.Shown(stage))
	for _, u := range used {
		if index(u) <= at || u == Cancelled {
			continue
		}
		if u == OnTheWay && pickup {
			continue
		}
		return u
	}
	return ""
}

func index(stage string) int {
	for i, s := range Stages {
		if s == stage {
			return i
		}
	}
	return -1
}

// Check reports what is wrong with the settings, in the business's words.
func (s *Settings) Check() error {
	for _, n := range []*string{&s.WorkingName, &s.Working2Name, &s.ReadyName, &s.OnTheWayName} {
		*n = strings.TrimSpace(*n)
	}
	for _, f := range []struct{ name, v string }{{"the working stage's name", s.WorkingName}, {"the ready stage's name", s.ReadyName}, {"the on-the-way stage's name", s.OnTheWayName}} {
		if f.v == "" || utf8.RuneCountInString(f.v) > 30 {
			return fmt.Errorf("%w: %s is 1 to 30 letters", ErrSettings, f.name)
		}
	}
	if utf8.RuneCountInString(s.Working2Name) > 30 {
		return fmt.Errorf("%w: the second step's name is at most 30 letters", ErrSettings)
	}
	if !s.WorkingOn && !s.ReadyOn && !s.OnTheWayOn {
		return fmt.Errorf("%w: use at least one stage between accepting and done", ErrSettings)
	}
	if s.Working2Name != "" && !s.WorkingOn {
		return fmt.Errorf("%w: a second step needs the first", ErrSettings)
	}
	m, err := minutes(s.DayEnd)
	if err != nil {
		return err
	}
	s.dayEndMinutes = m
	if s.TakeIdleMins < 5 || s.TakeIdleMins > 480 {
		return fmt.Errorf("%w: an order is let go after 5 to 480 minutes idle", ErrSettings)
	}
	return nil
}

func minutes(hhmm string) (int, error) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return 0, fmt.Errorf("%w: the day's end is a time like 22:00", ErrSettings)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// SettingsTx is the business's settings, the defaults until it saves its
// own.
func SettingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Settings, error) {
	s := Defaults()
	var w2 *string
	err := tx.QueryRow(ctx, `SELECT working_on, working_name, working2_name, ready_on, ready_name, on_the_way_on, on_the_way_name,
		to_char(day_end, 'HH24:MI'), take_idle_minutes FROM order_settings WHERE tenant_id = $1`, tenant).
		Scan(&s.WorkingOn, &s.WorkingName, &w2, &s.ReadyOn, &s.ReadyName, &s.OnTheWayOn, &s.OnTheWayName, &s.DayEnd, &s.TakeIdleMins)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if w2 != nil {
		s.Working2Name = *w2
	}
	s.dayEndMinutes, _ = minutes(s.DayEnd)
	return s, nil
}

// SaveSettingsTx keeps the business's settings. A changed day end counts
// orders from now on; orders already in keep their day.
func SaveSettingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, s Settings) (Settings, error) {
	if err := s.Check(); err != nil {
		return s, err
	}
	_, err := tx.Exec(ctx, `INSERT INTO order_settings (tenant_id, working_on, working_name, working2_name, ready_on, ready_name,
		on_the_way_on, on_the_way_name, day_end, take_idle_minutes)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9::time, $10)
		ON CONFLICT (tenant_id) DO UPDATE SET working_on = EXCLUDED.working_on, working_name = EXCLUDED.working_name,
		  working2_name = EXCLUDED.working2_name, ready_on = EXCLUDED.ready_on, ready_name = EXCLUDED.ready_name,
		  on_the_way_on = EXCLUDED.on_the_way_on, on_the_way_name = EXCLUDED.on_the_way_name, day_end = EXCLUDED.day_end,
		  take_idle_minutes = EXCLUDED.take_idle_minutes, updated_at = now()`,
		tenant, s.WorkingOn, s.WorkingName, s.Working2Name, s.ReadyOn, s.ReadyName, s.OnTheWayOn, s.OnTheWayName, s.DayEnd, s.TakeIdleMins)
	return s, err
}

// Lagos is the time every business's day is kept in.
var Lagos = func() *time.Location {
	l, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		return time.FixedZone("WAT", 60*60)
	}
	return l
}()

// Day is the business day an instant counts on, as the database's
// taskiem_business_day: ending in the evening, what comes after the end
// counts on the next day; ending after midnight (a bar's 2am), what comes
// before the end counts on the day before.
func (s Settings) Day(at time.Time) time.Time {
	end := s.dayEndMinutes
	if end == 0 && s.DayEnd != "00:00" {
		end, _ = minutes(s.DayEnd)
	}
	t := at.In(Lagos)
	switch {
	case end == 0:
	case end >= 12*60:
		t = t.Add(time.Duration(24*60-end) * time.Minute)
	default:
		t = t.Add(-time.Duration(end) * time.Minute)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Holder is who is on an order now: nobody when no one took it, or when
// the one who did left it idle past the business's idle time.
func (s Settings) Holder(takenBy *uuid.UUID, activeAt *time.Time, now time.Time) *uuid.UUID {
	if takenBy == nil || activeAt == nil {
		return nil
	}
	if now.Sub(*activeAt) >= time.Duration(s.TakeIdleMins)*time.Minute {
		return nil
	}
	return takenBy
}

// Taking is an order someone is on.
type Taking struct {
	By       uuid.UUID `json:"by"`
	Since    time.Time `json:"since"`
	ActiveAt time.Time `json:"active_at"`
	// LetGoAt is when it is let go if left idle; within five minutes of
	// it the one on it is asked "Still on it?".
	LetGoAt time.Time `json:"let_go_at"`
}

// TakeTx puts user on the order (reference), or keeps them on it. Someone
// else on it and not idle: a *TakenError naming them.
func TakeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID) (Taking, error) {
	s, err := SettingsTx(ctx, tx, tenant)
	if err != nil {
		return Taking{}, err
	}
	var t Taking
	err = tx.QueryRow(ctx, `UPDATE storefront_orders SET taken_by = $3,
		  taken_at = CASE WHEN taken_by = $3 AND taken_active_at > now() - make_interval(mins => $4) THEN taken_at ELSE now() END,
		  taken_active_at = now()
		WHERE tenant_id = $1 AND reference = $2 AND stage NOT IN ('done', 'cancelled')
		  AND (taken_by IS NULL OR taken_by = $3 OR taken_active_at <= now() - make_interval(mins => $4))
		RETURNING taken_by, taken_at, taken_active_at`, tenant, reference, user, s.TakeIdleMins).Scan(&t.By, &t.Since, &t.ActiveAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Taking{}, whyNot(ctx, tx, tenant, reference)
	}
	if err != nil {
		return Taking{}, err
	}
	t.LetGoAt = t.ActiveAt.Add(time.Duration(s.TakeIdleMins) * time.Minute)
	return t, nil
}

func whyNot(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string) error {
	var stage string
	var by *uuid.UUID
	var since *time.Time
	err := tx.QueryRow(ctx, `SELECT stage, taken_by, taken_at FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, reference).Scan(&stage, &by, &since)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoOrder
	}
	if err != nil {
		return err
	}
	if !Open(stage) {
		return ErrClosed
	}
	if by != nil && since != nil {
		return &TakenError{By: *by, Since: *since}
	}
	return ErrNotYours
}

// ReleaseTx lets go of an order user is on. Not on it: nothing changes.
func ReleaseTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID) error {
	tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET taken_by = NULL, taken_at = NULL, taken_active_at = NULL
		WHERE tenant_id = $1 AND reference = $2 AND taken_by = $3`, tenant, reference, user)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var one int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, reference).Scan(&one); errors.Is(err, pgx.ErrNoRows) {
			return ErrNoOrder
		}
	}
	return nil
}

// ReassignTx puts the order on someone else (an owner or manager's
// choice, the caller's to check), or on nobody when to is nil.
func ReassignTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, to *uuid.UUID) error {
	tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET taken_by = $3,
		  taken_at = CASE WHEN $3::uuid IS NULL THEN NULL ELSE now() END,
		  taken_active_at = CASE WHEN $3::uuid IS NULL THEN NULL ELSE now() END
		WHERE tenant_id = $1 AND reference = $2 AND stage NOT IN ('done', 'cancelled')`, tenant, reference, to)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return whyNot(ctx, tx, tenant, reference)
	}
	return nil
}

// ReleaseAllTx lets go of every order user is on at the business: they
// signed out or ended their shift. It returns how many.
func ReleaseAllTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) (int64, error) {
	tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET taken_by = NULL, taken_at = NULL, taken_active_at = NULL
		WHERE tenant_id = $1 AND taken_by = $2`, tenant, user)
	return tag.RowsAffected(), err
}

// Holding is how many open orders one person is on.
type Holding struct {
	User   uuid.UUID `json:"user_id"`
	Orders int       `json:"orders"`
	Oldest time.Time `json:"oldest"`
}

// HoldingsTx is who is on how many orders now (idle ones left out), the
// most first: what owners and managers see.
func HoldingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Holding, error) {
	s, err := SettingsTx(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT taken_by, count(*), min(taken_at) FROM storefront_orders
		WHERE tenant_id = $1 AND taken_by IS NOT NULL AND stage NOT IN ('done', 'cancelled')
		  AND taken_active_at > now() - make_interval(mins => $2)
		GROUP BY taken_by ORDER BY count(*) DESC, min(taken_at)`, tenant, s.TakeIdleMins)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Holding, error) {
		var h Holding
		return h, r.Scan(&h.User, &h.Orders, &h.Oldest)
	})
}

// MoveTx moves an open order to stage, a step only a person takes: to the
// working stages, ready, or on the way for an order with no rider (a
// rider's taps move it themselves). The order must be accepted (past to
// accept and awaiting) and the stage further on than where it is, unless
// back is set (Undo). Someone else on it (not idle): ErrNotYours. The one
// moving it stays on it, its idle time started again. It returns the
// stage the order was in.
func MoveTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference, stage string, user uuid.UUID, back bool) (string, error) {
	switch stage {
	case Working, Working2, Ready, OnTheWay:
	default:
		return "", fmt.Errorf("%w: %s", ErrMove, stage)
	}
	s, err := SettingsTx(ctx, tx, tenant)
	if err != nil {
		return "", err
	}
	var was string
	var by *uuid.UUID
	var active *time.Time
	err = tx.QueryRow(ctx, `SELECT stage, taken_by, taken_active_at FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`,
		tenant, reference).Scan(&was, &by, &active)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoOrder
	}
	if err != nil {
		return "", err
	}
	if !Open(was) {
		return was, ErrClosed
	}
	if was == ToAccept || was == Awaiting {
		return was, fmt.Errorf("%w: accept it first", ErrMove)
	}
	if h := s.Holder(by, active, time.Now()); h != nil && *h != user {
		return was, &TakenError{By: *h}
	}
	if !back && index(stage) <= index(was) {
		return was, fmt.Errorf("%w: it is already %s", ErrMove, strings.ToLower(s.Name(s.Shown(was))))
	}
	_, err = tx.Exec(ctx, `UPDATE storefront_orders SET stage = $3, updated_at = now(),
		  taken_by = CASE WHEN taken_by = $4 THEN taken_by END,
		  taken_at = CASE WHEN taken_by = $4 THEN taken_at END,
		  taken_active_at = CASE WHEN taken_by = $4 THEN now() END
		WHERE tenant_id = $1 AND reference = $2`, tenant, reference, stage, user)
	return was, err
}

// Count is orders and their total.
type Count struct {
	Orders    int64 `json:"orders"`
	TotalKobo int64 `json:"total_kobo"`
}

// CountsTx is the day's orders by stage, at every place (places nil) or
// at those places. Stages with none are left out.
func CountsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, day time.Time, places []uuid.UUID) (map[string]Count, error) {
	rows, err := tx.Query(ctx, `SELECT stage, sum(orders), sum(total_kobo) FROM order_day_counts
		WHERE tenant_id = $1 AND day = $2 AND ($3::uuid[] IS NULL OR place_id = ANY ($3)) GROUP BY stage HAVING sum(orders) > 0`,
		tenant, day, places)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Count{}
	for rows.Next() {
		var st string
		var c Count
		if err := rows.Scan(&st, &c.Orders, &c.TotalKobo); err != nil {
			return nil, err
		}
		out[st] = c
	}
	return out, rows.Err()
}

// Place is where a business works from.
type Place struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Address string    `json:"address,omitempty"`
	Pickup  bool      `json:"pickup"`
	Zones   []string  `json:"zones"`
	Main    bool      `json:"main"`
	// AutoAccept: every order of the place is accepted the moment it comes
	// in (phase 3); off, each waits to be accepted.
	AutoAccept bool `json:"auto_accept"`
	// ShowWait: its customers see how long its orders usually take to be
	// ready (phase 6); off unless turned on.
	ShowWait bool `json:"show_wait"`
	// Hours are its own opening hours (as the shop card's); none: the
	// shop's (phase 7).
	Hours json.RawMessage `json:"hours,omitempty"`
}

// PlacesTx is the business's places, the main one first. A business with
// no orders yet has none until its first.
func PlacesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Place, error) {
	rows, err := tx.Query(ctx, `SELECT id, name, COALESCE(address, ''), pickup, zones, main, auto_accept, show_wait, hours FROM business_places
		WHERE tenant_id = $1 AND retired_at IS NULL ORDER BY main DESC, position, created_at`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Place, error) {
		var p Place
		var hours []byte
		err := r.Scan(&p.ID, &p.Name, &p.Address, &p.Pickup, &p.Zones, &p.Main, &p.AutoAccept, &p.ShowWait, &hours)
		if len(hours) > 0 {
			p.Hours = hours
		}
		return p, err
	})
}

// EnsureMainPlaceTx makes the business's main place when it has none yet
// (before its first order), so its settings (auto-accept) can be set.
func EnsureMainPlaceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO business_places (tenant_id, name, main) VALUES ($1, 'Main', true) ON CONFLICT (tenant_id) WHERE main DO NOTHING`, tenant)
	return err
}

// PlaceIn is a place as the business sets it.
type PlaceIn struct {
	Name    string
	Address string
	Pickup  bool
	// Zones are the delivery areas it serves (the shop's zones' names).
	Zones []string
	// Hours, its own opening hours; nil keeps (on a change) or leaves none.
	Hours json.RawMessage
}

// check reports what is wrong with a place.
func (in *PlaceIn) check() error {
	in.Name, in.Address = strings.TrimSpace(in.Name), strings.TrimSpace(in.Address)
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 60 {
		return fmt.Errorf("%w: a place's name is 1 to 60 characters", ErrSettings)
	}
	if utf8.RuneCountInString(in.Address) > 300 {
		return fmt.Errorf("%w: an address is at most 300 characters", ErrSettings)
	}
	if len(in.Zones) > 60 {
		return fmt.Errorf("%w: at most 60 areas", ErrSettings)
	}
	if in.Zones == nil {
		in.Zones = []string{}
	}
	return nil
}

// nameFreeTx refuses a name another of the business's places has: its
// customers and staff could not tell the two apart. A place that had its
// name already keeps it.
func nameFreeTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID, name string) error {
	var taken bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM business_places WHERE tenant_id = $1 AND retired_at IS NULL AND id <> $2 AND lower(name) = lower($3))
		AND NOT EXISTS (SELECT 1 FROM business_places WHERE tenant_id = $1 AND id = $2 AND lower(name) = lower($3))`, tenant, place, name).Scan(&taken); err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("%w: you already have a place called %s. Give this one a name customers can tell apart, such as its street", ErrSettings, name)
	}
	return nil
}

// AddPlaceTx adds a place, after the business's others.
func AddPlaceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in PlaceIn) (uuid.UUID, error) {
	if err := in.check(); err != nil {
		return uuid.Nil, err
	}
	if err := EnsureMainPlaceTx(ctx, tx, tenant); err != nil {
		return uuid.Nil, err
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM business_places WHERE tenant_id = $1 AND retired_at IS NULL`, tenant).Scan(&n); err != nil {
		return uuid.Nil, err
	}
	if n >= 50 {
		return uuid.Nil, fmt.Errorf("%w: at most 50 places", ErrSettings)
	}
	if err := nameFreeTx(ctx, tx, tenant, uuid.Nil, in.Name); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `INSERT INTO business_places (tenant_id, name, address, pickup, zones, hours, position)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5, $6, (SELECT COALESCE(max(position), 0) + 1 FROM business_places WHERE tenant_id = $1))
		RETURNING id`, tenant, in.Name, in.Address, in.Pickup, in.Zones, nullJSON(in.Hours)).Scan(&id)
	return id, err
}

// UpdatePlaceTx changes a place's name, address, pickup, areas and hours.
func UpdatePlaceTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID, in PlaceIn) error {
	if err := in.check(); err != nil {
		return err
	}
	if err := nameFreeTx(ctx, tx, tenant, place, in.Name); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE business_places SET name = $3, address = NULLIF($4, ''), pickup = $5, zones = $6, hours = $7
		WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL`, tenant, place, in.Name, in.Address, in.Pickup, in.Zones, nullJSON(in.Hours))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNoPlace
	}
	return nil
}

// RetirePlaceTx takes a place off; its open orders go to the main place.
// The main place is never taken off.
func RetirePlaceTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID) (moved int64, err error) {
	var main bool
	if err := tx.QueryRow(ctx, `SELECT main FROM business_places WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL FOR UPDATE`, tenant, place).Scan(&main); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNoPlace
		}
		return 0, err
	}
	if main {
		return 0, fmt.Errorf("%w: the main place stays; rename it instead", ErrSettings)
	}
	tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET place_id = (SELECT id FROM business_places WHERE tenant_id = $1 AND main)
		WHERE tenant_id = $1 AND place_id = $2 AND stage NOT IN ('done', 'cancelled')`, tenant, place)
	if err != nil {
		return 0, err
	}
	// One who worked only here works at the main place now: never every
	// place by having none left.
	if _, err := tx.Exec(ctx, `INSERT INTO member_places (tenant_id, user_id, place_id)
		SELECT $1, m.user_id, (SELECT id FROM business_places WHERE tenant_id = $1 AND main) FROM member_places m
		 WHERE m.tenant_id = $1 AND m.place_id = $2
		   AND NOT EXISTS (SELECT 1 FROM member_places x JOIN business_places b ON b.tenant_id = x.tenant_id AND b.id = x.place_id
		                    WHERE x.tenant_id = $1 AND x.user_id = m.user_id AND x.place_id <> $2 AND b.retired_at IS NULL)
		ON CONFLICT DO NOTHING`, tenant, place); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM member_places WHERE tenant_id = $1 AND place_id = $2`, tenant, place); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE business_places SET retired_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, place); err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// OrderPlacesTx puts the business's places in order: the first named
// first. An area served by two places goes to the first.
func OrderPlacesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, places []uuid.UUID) error {
	for i, id := range places {
		tag, err := tx.Exec(ctx, `UPDATE business_places SET position = $3 WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL`, tenant, id, i+1)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNoPlace
		}
	}
	return nil
}

// MemberPlacesTx is the places each of the business's members works, by
// member: those limited to some; a member not in it works every place. One
// whose places were all taken off works the main place, never every place.
func MemberPlacesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT m.user_id, array_agg(b.id ORDER BY b.main DESC, b.position, b.created_at) FILTER (WHERE b.retired_at IS NULL),
		(SELECT id FROM business_places WHERE tenant_id = $1 AND main)
		FROM member_places m JOIN business_places b ON b.tenant_id = m.tenant_id AND b.id = m.place_id
		WHERE m.tenant_id = $1 GROUP BY m.user_id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID][]uuid.UUID{}
	for rows.Next() {
		var u uuid.UUID
		var live []uuid.UUID
		var main *uuid.UUID
		if err := rows.Scan(&u, &live, &main); err != nil {
			return nil, err
		}
		if len(live) == 0 && main != nil {
			live = []uuid.UUID{*main}
		}
		if len(live) > 0 {
			out[u] = live
		}
	}
	return out, rows.Err()
}

// PlacesOfTx is the places user works: nil for every place (as
// MemberPlacesTx has them).
func PlacesOfTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) ([]uuid.UUID, error) {
	var live []uuid.UUID
	var main *uuid.UUID
	var limited bool
	err := tx.QueryRow(ctx, `SELECT array_agg(b.id ORDER BY b.main DESC, b.position, b.created_at) FILTER (WHERE b.retired_at IS NULL),
		(SELECT id FROM business_places WHERE tenant_id = $1 AND main), count(*) > 0
		FROM member_places m JOIN business_places b ON b.tenant_id = m.tenant_id AND b.id = m.place_id
		WHERE m.tenant_id = $1 AND m.user_id = $2`, tenant, user).Scan(&live, &main, &limited)
	if err != nil || !limited {
		return nil, err
	}
	if len(live) == 0 && main != nil {
		live = []uuid.UUID{*main}
	}
	return live, nil
}

// SetMemberPlacesTx limits user to places; none, every place.
func SetMemberPlacesTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, places []uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM member_places WHERE tenant_id = $1 AND user_id = $2`, tenant, user); err != nil {
		return err
	}
	for _, p := range places {
		tag, err := tx.Exec(ctx, `INSERT INTO member_places (tenant_id, user_id, place_id)
			SELECT $1, $2, id FROM business_places WHERE tenant_id = $1 AND id = $3 AND retired_at IS NULL ON CONFLICT DO NOTHING`, tenant, user, p)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var dup bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM member_places WHERE tenant_id = $1 AND user_id = $2 AND place_id = $3)`, tenant, user, p).Scan(&dup); err != nil {
				return err
			}
			if !dup {
				return ErrNoPlace
			}
		}
	}
	return nil
}

// RouteTx is the place an order goes to: a pickup to the pickup place
// chosen, a delivery to the first place serving its area, else the main
// place (taskiem_route_place, which the new-order trigger reads too).
func RouteTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, fulfilment, zone string, pickup *uuid.UUID) (uuid.UUID, error) {
	if err := EnsureMainPlaceTx(ctx, tx, tenant); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT taskiem_route_place($1, $2, $3, $4)`, tenant, fulfilment, zone, pickup).Scan(&id)
	return id, err
}

func nullJSON(raw json.RawMessage) any {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return []byte(raw)
}

// SetShowWaitTx says whether a place's customers see how long its orders
// usually take to be ready.
func SetShowWaitTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID, on bool) error {
	tag, err := tx.Exec(ctx, `UPDATE business_places SET show_wait = $3 WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL`, tenant, place, on)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNoPlace
	}
	return nil
}

// ErrNoPlace is a place the business does not have.
var ErrNoPlace = errors.New("orderqueue: no such place")

// SetAutoAcceptTx turns auto-accept on or off at one of the business's
// places. On, the orders already waiting there are accepted too (the
// sweep takes every one waiting).
func SetAutoAcceptTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID, on bool) error {
	tag, err := tx.Exec(ctx, `UPDATE business_places SET auto_accept = $3 WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL`, tenant, place, on)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNoPlace
	}
	return nil
}

// How an item is sold.
const (
	KindCounted   = "counted"
	KindDaily     = "daily"
	KindToOrder   = "to_order"
	KindUnlimited = "unlimited"
)

// Kind is how one item is sold.
type Kind struct {
	Kind string `json:"kind"`
	// DayCap: made to order, the most taken in a day; 0 for no cap.
	DayCap int `json:"day_cap,omitempty"`
	// Limits: made daily, the most each place sells in a day.
	Limits map[uuid.UUID]int `json:"limits,omitempty"`
	// Set: the business chose it; otherwise it is read from whether the
	// item's stock is on.
	Set bool `json:"set"`
}

// KindsTx is how each of products is sold.
func KindsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, products []string) (map[string]Kind, error) {
	out := make(map[string]Kind, len(products))
	if len(products) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT p.id, k.kind, COALESCE(k.day_cap, 0), s.product_id IS NOT NULL
		FROM unnest($2::text[]) p(id)
		LEFT JOIN product_kinds k ON k.tenant_id = $1 AND k.product_id = p.id
		LEFT JOIN product_stock s ON s.tenant_id = $1 AND s.product_id = p.id`, tenant, products)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var kind *string
		var k Kind
		var counted bool
		if err := rows.Scan(&id, &kind, &k.DayCap, &counted); err != nil {
			return nil, err
		}
		switch {
		case kind != nil:
			k.Kind, k.Set = *kind, true
		case counted:
			k.Kind = KindCounted
		default:
			k.Kind = KindUnlimited
		}
		out[id] = k
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	lim, err := tx.Query(ctx, `SELECT product_id, place_id, daily_limit FROM product_place_limits WHERE tenant_id = $1 AND product_id = ANY ($2)`, tenant, products)
	if err != nil {
		return nil, err
	}
	defer lim.Close()
	for lim.Next() {
		var id string
		var place uuid.UUID
		var n int
		if err := lim.Scan(&id, &place, &n); err != nil {
			return nil, err
		}
		k := out[id]
		if k.Limits == nil {
			k.Limits = map[uuid.UUID]int{}
		}
		k.Limits[place] = n
		out[id] = k
	}
	return out, lim.Err()
}

// SetKindTx says how product is sold. Limits apply to a made-daily item
// (each place's most in a day) and DayCap to a made-to-order one; places
// left out of Limits have no limit.
func SetKindTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, product string, k Kind) error {
	switch k.Kind {
	case KindCounted, KindDaily, KindToOrder, KindUnlimited:
	default:
		return fmt.Errorf("%w: an item is counted, daily, to_order or unlimited", ErrSettings)
	}
	if k.DayCap < 0 || k.DayCap > 1000000 || (k.DayCap > 0 && k.Kind != KindToOrder) {
		return fmt.Errorf("%w: a cap per day is for an item made to order, at most 1,000,000", ErrSettings)
	}
	if len(k.Limits) > 0 && k.Kind != KindDaily {
		return fmt.Errorf("%w: a daily limit is for an item made daily", ErrSettings)
	}
	var dayCap *int
	if k.DayCap > 0 {
		dayCap = &k.DayCap
	}
	if _, err := tx.Exec(ctx, `INSERT INTO product_kinds (tenant_id, product_id, kind, day_cap) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, product_id) DO UPDATE SET kind = EXCLUDED.kind, day_cap = EXCLUDED.day_cap, updated_at = now()`,
		tenant, product, k.Kind, dayCap); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM product_place_limits WHERE tenant_id = $1 AND product_id = $2`, tenant, product); err != nil {
		return err
	}
	for place, n := range k.Limits {
		if n < 1 || n > 1000000 {
			return fmt.Errorf("%w: a daily limit is 1 to 1,000,000", ErrSettings)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO product_place_limits (tenant_id, product_id, place_id, daily_limit) VALUES ($1, $2, $3, $4)`,
			tenant, product, place, n); err != nil {
			return err
		}
	}
	return nil
}

// QueueCountsTx is what each tab of the queue holds: the open stages'
// orders of every day (an order still preparing since yesterday is still
// to do), done and cancelled for day only; places as CountsTx's.
func QueueCountsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, day time.Time, places []uuid.UUID) (map[string]Count, error) {
	rows, err := tx.Query(ctx, `SELECT stage, sum(orders), sum(total_kobo) FROM order_day_counts
		WHERE tenant_id = $1 AND ($3::uuid[] IS NULL OR place_id = ANY ($3))
		  AND (stage NOT IN ('done', 'cancelled') OR day = $2)
		GROUP BY stage HAVING sum(orders) > 0`, tenant, day, places)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Count{}
	for rows.Next() {
		var st string
		var c Count
		if err := rows.Scan(&st, &c.Orders, &c.TotalKobo); err != nil {
			return nil, err
		}
		out[st] = c
	}
	return out, rows.Err()
}

// Members is the stages shown as stage: itself and the stages the
// business does not use that show as it.
func (s Settings) Members(stage string) []string {
	var out []string
	for _, st := range Stages {
		if s.Shown(st) == stage {
			out = append(out, st)
		}
	}
	return out
}

// OnIt is who is on an order, as an order's own page shows it.
type OnIt struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Mine   bool      `json:"mine"`
	Since  time.Time `json:"since"`
}

// OnItTx is who is on the order now (nil: nobody, or they left it idle),
// as user sees it.
func OnItTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, user uuid.UUID) (*OnIt, error) {
	s, err := SettingsTx(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	var by *uuid.UUID
	var since, active *time.Time
	var name *string
	err = tx.QueryRow(ctx, `SELECT o.taken_by, o.taken_at, o.taken_active_at, u.name FROM storefront_orders o LEFT JOIN users u ON u.id = o.taken_by
		WHERE o.tenant_id = $1 AND o.reference = $2`, tenant, reference).Scan(&by, &since, &active, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	h := s.Holder(by, active, time.Now())
	if h == nil || since == nil {
		return nil, nil
	}
	x := &OnIt{UserID: *h, Mine: *h == user, Since: *since}
	if name != nil {
		x.Name = *name
	}
	return x, nil
}

// ToPlaceTx moves an open order to another of the business's live places
// (its counts follow), answering the place it was at. An order already
// there is left as it is.
func ToPlaceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ref string, place uuid.UUID) (uuid.UUID, error) {
	var was uuid.UUID
	var stage string
	err := tx.QueryRow(ctx, `SELECT place_id, stage FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, tenant, ref).Scan(&was, &stage)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNoOrder
	}
	if err != nil {
		return uuid.Nil, err
	}
	if !Open(stage) {
		return was, ErrClosed
	}
	var live bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM business_places WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL)`, tenant, place).Scan(&live); err != nil {
		return was, err
	}
	if !live {
		return was, ErrNoPlace
	}
	if was == place {
		return was, nil
	}
	_, err = tx.Exec(ctx, `UPDATE storefront_orders SET place_id = $3 WHERE tenant_id = $1 AND reference = $2`, tenant, ref, place)
	return was, err
}

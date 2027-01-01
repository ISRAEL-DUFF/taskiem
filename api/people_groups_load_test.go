package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// The fixes from the stage 5b load test ("As built: stage 5b, load test"):
// a group's member count through taskiem_group_count (00490) and the live
// connection's ticks woken by each group's newest mark (02620), both without
// row-level security's check on every member's row. What each answers is
// unchanged: the count to someone who is or was in the group (0 to anyone
// else); a 256-member group's ticks wake the sender's connection once a
// mark moves, and the number of membership checks no longer grows with the
// group.
func TestGroupsLoadFixes(t *testing.T) {
	ctx := context.Background()
	w := newJoinedWorld(t)
	ada, _ := w.many(t, "+2348031149001", "Ada Obi")
	bola, bolaID := w.many(t, "+2348031149002", "Bola Ade")
	_, outsiderID := w.many(t, "+2348031149003", "Out Sider")
	adds(t, ada, bola)
	gid, _ := newGroup(t, ada, "Big", bolaID)
	bola.must(200, "POST", "/v1/me/groups/invites/"+gid+"/accept", nil)
	// 254 more, as TestGroupsFull fills a group.
	if _, err := w.env.DB.Admin.Exec(ctx, `WITH u AS (INSERT INTO users (id, email, name) SELECT gen_random_uuid(), gen_random_uuid()::text || '@x.test', 'Filler' FROM generate_series(1, 254) RETURNING id)
		INSERT INTO group_members (group_id, person_id, how, visible) SELECT $1, id, 'added', tstzmultirange(tstzrange(now(), NULL)) FROM u`, gid); err != nil {
		t.Fatal(err)
	}
	if g := ada.must(200, "GET", "/v1/me/groups/"+gid, nil); g["members"] != float64(256) {
		t.Fatalf("members: %v", g["members"])
	}
	count := func(person uuid.UUID) (n int) {
		t.Helper()
		if err := db.InPersonTx(ctx, w.env.DB.App, person, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT taskiem_group_count($1)`, gid).Scan(&n)
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count(bolaID) != 256 || count(outsiderID) != 0 {
		t.Fatalf("count: bola %d, outsider %d", count(bolaID), count(outsiderID))
	}
	// Bola's ticks on her own message move when the others' marks do.
	events, _, closeB := liveStream(t, bola, "")
	defer closeB()
	m := gsend(t, bola, gid, "Ticks at 256")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE group_members SET delivered_upto = now() WHERE group_id = $1 AND person_id <> $2`, gid, bolaID); err != nil {
		t.Fatal(err)
	}
	if await(events, 8*time.Second, func(ev streamEvent) bool {
		if ev.Event != "group_receipts" || ev.Data["group_id"] != gid {
			return false
		}
		for _, x := range ev.Data["messages"].([]any) {
			if x.(map[string]any)["id"] == m["id"] && x.(map[string]any)["status"] == "delivered" {
				return true
			}
		}
		return false
	}) == nil {
		t.Fatal("no delivered tick")
	}
	// The ticks' wake-up checks the person once and reads the newest mark
	// alone, however many members' marks moved, with the table analysed as
	// autovacuum leaves it on a live server.
	if _, err := w.env.DB.Admin.Exec(ctx, `ANALYSE group_members`); err != nil {
		t.Fatal(err)
	}
	newest := func(person uuid.UUID) (at *time.Time, checks, rows int) {
		t.Helper()
		tx, err := w.env.DB.Admin.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		// Read before and after: the connection may hold counts of its own.
		read := func() (checks, rows int) {
			if err := tx.QueryRow(ctx, `SELECT coalesce((SELECT calls FROM pg_stat_xact_user_functions WHERE funcname = 'taskiem_group_member'), 0),
				(SELECT seq_tup_read + idx_tup_fetch FROM pg_stat_xact_user_tables WHERE relname = 'group_members')`).Scan(&checks, &rows); err != nil {
				t.Fatal(err)
			}
			return checks, rows
		}
		if _, err := tx.Exec(ctx, `SELECT set_config('track_functions', 'all', true), set_config('app.person_scope', $1, true)`, person.String()); err != nil {
			t.Fatal(err)
		}
		c0, r0 := read()
		if _, err := tx.Exec(ctx, `SET LOCAL ROLE taskiem_app`); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRow(ctx, `SELECT taskiem_group_newest_mark($1, $2)`, gid, time.Now().Add(-time.Hour)).Scan(&at); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `RESET ROLE`); err != nil {
			t.Fatal(err)
		}
		c1, r1 := read()
		return at, c1 - c0, r1 - r0
	}
	var want time.Time
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT max(marks_at) FROM group_members WHERE group_id = $1 AND person_id <> $2`, gid, bolaID).Scan(&want); err != nil {
		t.Fatal(err)
	}
	at, checks, rows := newest(bolaID)
	if at == nil || !at.Equal(want) {
		t.Errorf("newest mark: %v, want %v", at, want)
	}
	if checks != 1 || rows > 5 {
		t.Errorf("the ticks' wake-up checked %d times and read %d rows of a group of 256", checks, rows)
	}
	if at, _, _ := newest(outsiderID); at != nil {
		t.Errorf("someone outside the group is told its newest mark: %v", at)
	}
}

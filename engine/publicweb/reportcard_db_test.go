package publicweb

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// Misses are counted in the database, as the public host's role: overall
// for every miss, and for a school when one is known. Another process
// reads the same count.
func TestReportCardMissesAreCountedInTheDatabase(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	school, other := d.SeedTenant(t, nil).ID, d.SeedTenant(t, nil).ID
	pool := d.PublicPool(t, 2)
	m := DBCardMisses(pool)
	var before CardPressure
	if err := pool.QueryRow(ctx, `SELECT all_misses, school_misses FROM taskiem_public_report_card_pressure($1)`, school).Scan(&before.All, &before.School); err != nil {
		t.Fatal(err)
	}
	if before.School != 0 {
		t.Fatalf("a new school's misses: %d", before.School)
	}
	for range 3 {
		if _, err := m.Miss(ctx, uuid.Nil); err != nil {
			t.Fatal(err)
		}
	}
	p, err := m.Miss(ctx, school)
	if err != nil || p.All != before.All+4 || p.School != 1 {
		t.Fatalf("after four misses, one of them the school's: %+v %v", p, err)
	}
	// Another form host, and another school.
	elsewhere := DBCardMisses(pool)
	if p, err := elsewhere.Pressure(ctx, school); err != nil || p.All != before.All+4 || p.School != 1 {
		t.Fatalf("read by another process: %+v %v", p, err)
	}
	if p, err := elsewhere.Pressure(ctx, other); err != nil || p.School != 0 {
		t.Fatalf("another school's: %+v %v", p, err)
	}
	// Asked with no school: the most any one school has, here and in a
	// process that has just read a school's count.
	for range 2 {
		if _, err := m.Miss(ctx, other); err != nil {
			t.Fatal(err)
		}
	}
	for _, host := range []CardMisses{DBCardMisses(pool), elsewhere, m} {
		if p, err := host.Pressure(ctx, uuid.Nil); err != nil || p.School != 2 || p.All != before.All+6 {
			t.Fatalf("with no school named: %+v %v; want the busiest school's 2", p, err)
		}
	}
	before.All += 2
	// A made-up school is counted overall only.
	if p, err := m.Miss(ctx, uuid.New()); err != nil || p.All != before.All+5 || p.School != 0 {
		t.Fatalf("a school that does not exist: %+v %v", p, err)
	}
	// The public role reads the counts only through the functions.
	if _, err := pool.Exec(ctx, `SELECT 1 FROM report_card_misses_all`); err == nil {
		t.Error("the public role reads the table itself")
	}
}

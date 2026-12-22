package publicweb_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/publicweb"
)

// TestPublicFormVisits: taskiem_public_form_visits adds to a published
// shop's order form's totals only, as the public role; a word that is not
// one counts as none, a form keeps at most 50 words a day, and a form that
// is not one, or a day far from today, is not counted. Nothing but the
// totals is kept.
func TestPublicFormVisits(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	tn, tn2 := d.SeedTenant(t, nil), d.SeedTenant(t, nil)
	sf, other := uuid.New(), uuid.New()
	for _, s := range []struct {
		id, tenant uuid.UUID
		slug       string
		status     string
	}{{sf, tn.ID, "ada-kitchen", "published"}, {other, tn2.ID, "ada-draft", "draft"}} {
		if _, err := d.Admin.Exec(ctx, `INSERT INTO storefronts (id, tenant_id, slug, status, created_by) VALUES ($1, $2, $3, $4, 'user:ada')`, s.id, s.tenant, s.slug, s.status); err != nil {
			t.Fatal(err)
		}
	}
	var order, enquiry, drafted uuid.UUID
	if err := d.Admin.QueryRow(ctx, `INSERT INTO storefront_actions (storefront_id, kind, tenant_id, enabled, label, builtin) VALUES ($1, 'order', $2, true, 'Order now', true) RETURNING id`, sf, tn.ID).Scan(&order); err != nil {
		t.Fatal(err)
	}
	if err := d.Admin.QueryRow(ctx, `INSERT INTO storefront_actions (storefront_id, kind, tenant_id, enabled, label, builtin) VALUES ($1, 'enquiry', $2, true, 'Ask', true) RETURNING id`, sf, tn.ID).Scan(&enquiry); err != nil {
		t.Fatal(err)
	}
	if err := d.Admin.QueryRow(ctx, `INSERT INTO storefront_actions (storefront_id, kind, tenant_id, enabled, label, builtin) VALUES ($1, 'order', $2, true, 'Order now', true) RETURNING id`, other, tn2.ID).Scan(&drafted); err != nil {
		t.Fatal(err)
	}
	write := publicweb.DBWriteVisits(d.PublicPool(t, 2))
	var today time.Time
	if err := d.Admin.QueryRow(ctx, `SELECT (now() AT TIME ZONE 'Africa/Lagos')::date`).Scan(&today); err != nil {
		t.Fatal(err)
	}
	key := func(action uuid.UUID, src string, day time.Time) publicweb.VisitKey {
		return publicweb.VisitKey{Storefront: sf, Action: action, Source: src, Day: day}
	}
	if err := write(ctx, []publicweb.VisitCount{
		{VisitKey: key(order, "ig-ad1", today), N: 3},
		{VisitKey: key(uuid.Nil, "ig-ad1", today), N: 2},                                     // the shop's own form, by no id
		{VisitKey: key(order, "Not a word!", today), N: 1},                                   // counted as none
		{VisitKey: key(enquiry, "", today), N: 5},                                            // not an order form
		{VisitKey: key(uuid.New(), "", today), N: 5},                                         // no such form
		{VisitKey: key(order, "", today.AddDate(0, 0, -30)), N: 5},                           // long ago
		{VisitKey: key(order, "", today), N: 0},                                              // nothing
		{VisitKey: publicweb.VisitKey{Storefront: other, Action: drafted, Day: today}, N: 5}, // not published
		{VisitKey: publicweb.VisitKey{Storefront: other, Action: order, Day: today}, N: 5},   // another shop's form
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, []publicweb.VisitCount{{VisitKey: key(order, "ig-ad1", today), N: 1}}); err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	rows, err := d.Admin.Query(ctx, `SELECT action_id, source, day, visits, tenant_id FROM form_visits`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var a, tenant uuid.UUID
		var src string
		var day time.Time
		var n int
		if err := rows.Scan(&a, &src, &day, &n, &tenant); err != nil {
			t.Fatal(err)
		}
		if a != order || !day.Equal(today) || tenant != tn.ID {
			t.Errorf("counted %v %v %v", a, day, tenant)
		}
		got[src] = n
	}
	if len(got) != 2 || got["ig-ad1"] != 6 || got[""] != 1 {
		t.Errorf("totals %v, want ig-ad1 6 and none 1", got)
	}

	// Past 50 words in a day, a new word counts as other links.
	var many []publicweb.VisitCount
	for i := 0; i < 60; i++ {
		many = append(many, publicweb.VisitCount{VisitKey: key(order, fmt.Sprintf("w%d", i), today), N: 1})
	}
	if err := write(ctx, many); err != nil {
		t.Fatal(err)
	}
	var words, others int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE source NOT IN ('', '~')), COALESCE(sum(visits) FILTER (WHERE source = '~'), 0)
		FROM form_visits WHERE action_id = $1`, order).Scan(&words, &others); err != nil {
		t.Fatal(err)
	}
	if words != 50 || others != 11 {
		t.Errorf("%d words kept and %d visits under other links; want 50 and 11", words, others)
	}

	// The public role reads nothing of it, nor writes it but through the
	// function.
	pool := d.PublicPool(t, 1)
	if _, err := pool.Exec(ctx, `SELECT count(*) FROM form_visits`); err == nil {
		t.Error("the public role read form_visits")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO form_visits (tenant_id, action_id, day, visits) VALUES ($1, $2, $3, 1)`, tn.ID, order, today); err == nil {
		t.Error("the public role wrote form_visits")
	}
}

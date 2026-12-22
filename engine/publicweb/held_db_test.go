package publicweb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// One phone number, and one address, can hold only so much that is
// neither paid for nor confirmed at a storefront: three requests for a
// number, nine for an address. Others are not held back, and what has
// lapsed or been confirmed no longer counts.
func TestUnpaidClaimsAreCappedPerPhoneAndAddress(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	tn := d.SeedTenant(t, nil)
	sf, front, block, action := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO storefronts (id, tenant_id, slug, status, created_by) VALUES ($1, $2, 'ada-hire', 'published', 'user:ada')`, []any{sf, tn.ID}},
		{`INSERT INTO storefront_fronts (id, tenant_id, storefront_id, slug, kind, name, enabled) VALUES ($1, $2, $3, 'tools', 'hire', 'Tools', true)`, []any{front, tn.ID, sf}},
		{`INSERT INTO storefront_blocks (id, tenant_id, front_id, kind, config) VALUES ($1, $2, $3, 'list', '{"table_name": "hire_items"}')`, []any{block, tn.ID, front}},
		{`INSERT INTO storefront_actions (id, storefront_id, kind, tenant_id, enabled, label, payment, front_id, slug, builtin) VALUES ($1, $2, 'hire', $3, true, 'Hire now', 'after_accept', $4, 'hire', false)`,
			[]any{action, sf, tn.ID, front}},
	} {
		if _, err := d.Admin.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	chairs := storefront.Item{ID: "1", Name: "Chairs", PriceKobo: kobo(20000), Available: true, Capacity: 500}
	raw, _ := json.Marshal(chairs)
	if _, err := d.Admin.Exec(ctx, `INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) VALUES ($1, 'hire_items', '1', $2, 0, $3)`,
		sf, tn.ID, raw); err != nil {
		t.Fatal(err)
	}
	pool := d.PublicPool(t, 4)
	p := samplePage("classic", 0)
	tools := storefront.PublicFront{Slug: "tools", Kind: "hire", Name: "Tools",
		Blocks:  []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(`{"table_name": "hire_items"}`)}},
		Actions: []storefront.PublicAction{{ID: &action, Slug: "hire", Kind: "hire", Label: "Hire now", Payment: "after_accept", Pickup: true, Form: storefront.BuiltinForm("hire")}}}
	p.Model.Fronts = []storefront.PublicFront{{Slug: "", Kind: "shop", Name: "Ada"}, tools}
	p.Lists = map[string][]storefront.Item{"hire_items": {chairs}}
	s := &Server{Lookup: func(context.Context, string) (Site, bool, error) {
		return Site{Tenant: tn.ID, Kind: "storefront", ID: sf}, true, nil
	},
		Storefronts: func(context.Context, uuid.UUID, uuid.UUID) (StorefrontPage, bool, error) { return p, true, nil },
		Submit:      DBSubmit(pool), OrderStatus: DBOrderStatus(pool), Claim: DBClaim(pool),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Views: formguard.NewLimiter(rate.Inf, 1, 1000, time.Hour),
		Submissions: formguard.NewLimiter(rate.Inf, 1, 1000, time.Hour)}
	var err error
	if s.FormKey, err = storefront.FormKey(testMaster); err != nil {
		t.Fatal(err)
	}
	if s.InboxKey, err = storefront.InboxKey(testMaster); err != nil {
		t.Fatal(err)
	}
	ahead := time.Duration(0)
	s.now = func() time.Time { return time.Now().Add(ahead) }
	e := &formEnv{s: s, h: s.Handler(), sf: sf}
	day := time.Now().In(storefront.Lagos).AddDate(0, 0, 3).Format(time.DateOnly)
	// hire asks for one chair as a phone number from an address.
	hire := func(phone, addr string) (int, string) {
		t.Helper()
		_, tok := e.form(t, "/tools/a/hire")
		ahead += 5 * time.Second
		v := url.Values{"token": {tok}, "website": {""}, "name": {"Bola"}, "phone": {phone}, "fulfilment": {"pickup"},
			"hire_item": {"1"}, "hire_from": {day}, "hire_to": {day}, "hire_qty": {"1"}}
		r := httptest.NewRequest("POST", "/tools/a/hire", strings.NewReader(v.Encode()))
		r.Host = sfHost
		r.RemoteAddr = addr + ":4000"
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		e.h.ServeHTTP(w, r)
		return w.Code, refOf(w.Header().Get("Location"))
	}
	claims := func() int {
		var n int
		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM storefront_claims WHERE storefront_id = $1`, sf).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// One number: three requests wait, the fourth is turned away and
	// takes nothing, whatever address it comes from.
	var first string
	for i := range 3 {
		code, ref := hire("0803 123 4567", "198.51.100.1")
		if code != http.StatusSeeOther {
			t.Fatalf("request %d of one number: %d", i+1, code)
		}
		if i == 0 {
			first = ref
		}
	}
	if code, _ := hire("0803 123 4567", "198.51.100.2"); code != http.StatusTooManyRequests {
		t.Fatalf("a fourth request of one number: %d; want it turned away", code)
	}
	if n := claims(); n != 3 {
		t.Fatalf("claims after a refused request: %d", n)
	}
	// Someone else is not held back.
	if code, _ := hire("0803 000 0001", "198.51.100.3"); code != http.StatusSeeOther {
		t.Fatalf("another customer: %d", code)
	}
	// One address under many numbers: nine wait (three are there), then no more.
	for i := range 6 {
		if code, _ := hire(fmt.Sprintf("0805 000 00%02d", i), "198.51.100.1"); code != http.StatusSeeOther {
			t.Fatalf("request %d of one address: %d", i+4, code)
		}
	}
	if code, _ := hire("0805 000 0099", "198.51.100.1"); code != http.StatusTooManyRequests {
		t.Fatalf("a tenth request of one address: %d; want it turned away", code)
	}
	// A request that lapsed, and one confirmed, no longer count.
	if _, err := d.Admin.Exec(ctx, `UPDATE storefront_claims SET expires_at = now() - interval '1 minute' WHERE reference = $1`, first); err != nil {
		t.Fatal(err)
	}
	if code, _ := hire("0803 123 4567", "198.51.100.2"); code != http.StatusSeeOther {
		t.Fatalf("after one lapsed: %d", code)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE storefront_claims SET expires_at = NULL WHERE storefront_id = $1`, sf); err != nil {
		t.Fatal(err)
	}
	if code, _ := hire("0803 123 4567", "198.51.100.1"); code != http.StatusSeeOther {
		t.Fatalf("after the others were confirmed: %d", code)
	}
}

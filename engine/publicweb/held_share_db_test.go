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

// heldSite is one published storefront with one front that takes claims,
// served by the public host over the database.
type heldSite struct {
	t     *testing.T
	d     *dbtest.DB
	e     *formEnv
	sf    uuid.UUID
	tn    uuid.UUID
	path  string
	ahead *time.Duration
}

// newHeldSite seeds a front of frontKind whose list holds item, with one
// action of kind (its options as opts), and serves it.
func newHeldSite(t *testing.T, frontKind, kind, payment, cfg, opts string, item storefront.Item, pub storefront.PublicAction) *heldSite {
	t.Helper()
	d := dbtest.New(t)
	ctx := context.Background()
	tn := d.SeedTenant(t, nil)
	sf, front, block, action := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	raw, _ := json.Marshal(item)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO storefronts (id, tenant_id, slug, status, created_by) VALUES ($1, $2, 'ada-held', 'published', 'user:ada')`, []any{sf, tn.ID}},
		{`INSERT INTO storefront_fronts (id, tenant_id, storefront_id, slug, kind, name, enabled) VALUES ($1, $2, $3, 'f', $4, 'Front', true)`, []any{front, tn.ID, sf, frontKind}},
		{`INSERT INTO storefront_blocks (id, tenant_id, front_id, kind, config) VALUES ($1, $2, $3, 'list', $4)`, []any{block, tn.ID, front, cfg}},
		{`INSERT INTO storefront_actions (id, storefront_id, kind, tenant_id, enabled, label, payment, front_id, slug, builtin, options) VALUES ($1, $2, $3, $4, true, 'Take', $5, $6, $3, false, $7)`,
			[]any{action, sf, kind, tn.ID, payment, front, opts}},
		{`INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) VALUES ($1, 'things', $2, $3, 0, $4)`, []any{sf, item.ID, tn.ID, raw}},
	} {
		if _, err := d.Admin.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	pool := d.PublicPool(t, 4)
	p := samplePage("classic", 0)
	pub.ID, pub.Slug, pub.Kind, pub.Label, pub.Payment, pub.Pickup, pub.Form = &action, kind, kind, "Take", payment, true, storefront.BuiltinForm(kind)
	p.Model.Fronts = []storefront.PublicFront{{Slug: "", Kind: "shop", Name: "Ada"}, {Slug: "f", Kind: frontKind, Name: "Front",
		Blocks:  []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(cfg)}},
		Actions: []storefront.PublicAction{pub}}}
	p.Lists = map[string][]storefront.Item{"things": {item}}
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
	return &heldSite{t: t, d: d, e: &formEnv{s: s, h: s.Handler(), sf: sf}, sf: sf, tn: tn.ID, path: "/f/a/" + kind, ahead: &ahead}
}

// send sends the front's form as a phone number from an address.
func (h *heldSite) send(phone, addr string, fields url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	_, tok := h.e.form(h.t, h.path)
	*h.ahead += 5 * time.Second
	v := url.Values{"token": {tok}, "website": {""}, "name": {"Bola"}, "phone": {phone}, "fulfilment": {"pickup"}}
	for k, x := range fields {
		v[k] = x
	}
	r := httptest.NewRequest("POST", h.path, strings.NewReader(v.Encode()))
	r.Host = sfHost
	r.RemoteAddr = addr + ":4000"
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.e.h.ServeHTTP(w, r)
	return w
}

// held is how many of the item wait, neither paid for nor confirmed.
func (h *heldSite) held() int {
	h.t.Helper()
	var n int
	if err := h.d.Admin.QueryRow(context.Background(), `SELECT COALESCE(sum(qty), 0) FROM storefront_claims WHERE storefront_id = $1 AND expires_at > now()`, h.sf).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

func hireDays(from, to int) url.Values {
	day := func(n int) string { return time.Now().In(storefront.Lagos).AddDate(0, 0, n).Format(time.DateOnly) }
	return url.Values{"hire_item": {"1"}, "hire_from": {day(from)}, "hire_to": {day(to)}}
}

// One request cannot hold a whole hire stock unpaid: a number may ask
// for a quarter of what there is (and always for five), an address for
// twice that, and the rest stays free for others. Other days are not
// counted, and what is confirmed no longer counts.
func TestOneHolderHoldsOnlyAShareOfAHireStock(t *testing.T) {
	chairs := storefront.Item{ID: "1", Name: "Chairs", PriceKobo: kobo(20000), Available: true, Capacity: 500}
	h := newHeldSite(t, "hire", "hire", "after_accept", `{"table_name": "things"}`, `{}`, chairs, storefront.PublicAction{})
	ask := func(phone, addr string, qty, from, to int) *httptest.ResponseRecorder {
		v := hireDays(from, to)
		v.Set("hire_qty", fmt.Sprint(qty))
		return h.send(phone, addr, v)
	}
	// Every chair there is, for ninety days, in one request: the form
	// says how many may be asked for, and nothing is held.
	if w := ask("0803 123 4567", "198.51.100.1", 500, 3, 92); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "at most 125") {
		t.Fatalf("the whole stock in one request: %d; want it refused, saying 125", w.Code)
	}
	if n := h.held(); n != 0 {
		t.Fatalf("held after a refused request: %d", n)
	}
	// A quarter is taken; one more for the same days is too much for
	// that number, from any address.
	if w := ask("0803 123 4567", "198.51.100.1", 125, 3, 5); w.Code != http.StatusSeeOther {
		t.Fatalf("a quarter of the stock: %d", w.Code)
	}
	if w := ask("0803 123 4567", "198.51.100.2", 1, 4, 4); w.Code != http.StatusTooManyRequests {
		t.Fatalf("one more for days already held: %d; want it turned away", w.Code)
	}
	// Other days are another matter.
	if w := ask("0803 123 4567", "198.51.100.1", 100, 10, 10); w.Code != http.StatusSeeOther {
		t.Fatalf("the same number, other days: %d", w.Code)
	}
	// The address under other numbers: twice the share, then no more.
	if w := ask("0805 000 0001", "198.51.100.1", 125, 3, 5); w.Code != http.StatusSeeOther {
		t.Fatalf("a second number at the address: %d", w.Code)
	}
	if w := ask("0805 000 0002", "198.51.100.1", 1, 3, 3); w.Code != http.StatusTooManyRequests {
		t.Fatalf("a third number at the address: %d; want it turned away", w.Code)
	}
	// A real customer elsewhere still finds chairs for those days.
	if w := ask("0809 999 0001", "203.0.113.7", 1, 3, 3); w.Code != http.StatusSeeOther {
		t.Fatalf("another customer: %d", w.Code)
	}
	// Once the owner has confirmed, the number may ask again.
	if _, err := h.d.Admin.Exec(context.Background(), `UPDATE storefront_claims SET expires_at = NULL WHERE storefront_id = $1`, h.sf); err != nil {
		t.Fatal(err)
	}
	if w := ask("0803 123 4567", "198.51.100.2", 125, 4, 4); w.Code != http.StatusSeeOther {
		t.Fatalf("after the first was confirmed: %d", w.Code)
	}
}

// A small stock can still be hired whole: the share is never under five.
func TestASmallHireStockCanBeAskedForWhole(t *testing.T) {
	gens := storefront.Item{ID: "1", Name: "Generators", PriceKobo: kobo(2000000), Available: true, Capacity: 3}
	h := newHeldSite(t, "hire", "hire", "after_accept", `{"table_name": "things"}`, `{}`, gens, storefront.PublicAction{})
	v := hireDays(3, 3)
	v.Set("hire_qty", "3")
	if w := h.send("0803 123 4567", "198.51.100.1", v); w.Code != http.StatusSeeOther {
		t.Fatalf("all three generators: %d", w.Code)
	}
}

// What an address holds does not start again when the date changes.
func TestAnAddressHoldsNoMoreAfterMidnight(t *testing.T) {
	chairs := storefront.Item{ID: "1", Name: "Chairs", PriceKobo: kobo(20000), Available: true, Capacity: 500}
	h := newHeldSite(t, "hire", "hire", "after_accept", `{"table_name": "things"}`, `{}`, chairs, storefront.PublicAction{})
	one := func(phone string, day int) int {
		v := hireDays(day, day)
		v.Set("hire_qty", "1")
		return h.send(phone, "198.51.100.9", v).Code
	}
	for i := range 9 {
		if code := one(fmt.Sprintf("0805 000 00%02d", i), 3+i); code != http.StatusSeeOther {
			t.Fatalf("request %d of one address: %d", i+1, code)
		}
	}
	*h.ahead += 24 * time.Hour
	if code := one("0806 000 0001", 20); code != http.StatusTooManyRequests {
		t.Fatalf("a tenth request of one address the next day, the nine still held: %d; want it turned away", code)
	}
}

// One request cannot hold a space for months unpaid: a number may hold
// thirty days of one space, an address sixty.
func TestOneHolderHoldsOnlySoManyDaysOfASpace(t *testing.T) {
	hall := storefront.Item{ID: "1", Name: "Main hall", PriceKobo: kobo(2000000), Available: true}
	cfg := `{"table_name": "things", "calendar": {"grain": "days", "open": "08:00", "close": "22:00"}}`
	h := newHeldSite(t, "spaces", "space", "after_accept", cfg, `{}`, hall, storefront.PublicAction{})
	if w := h.send("0803 123 4567", "198.51.100.1", hireDays(3, 92)); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "at most 30 days") {
		t.Fatalf("ninety days in one request: %d; want it refused, saying 30 days", w.Code)
	}
	if w := h.send("0803 123 4567", "198.51.100.1", hireDays(3, 22)); w.Code != http.StatusSeeOther {
		t.Fatalf("twenty days: %d", w.Code)
	}
	if w := h.send("0803 123 4567", "198.51.100.2", hireDays(40, 59)); w.Code != http.StatusTooManyRequests {
		t.Fatalf("twenty more days for the same number: %d; want it turned away", w.Code)
	}
	if w := h.send("0803 123 4567", "198.51.100.2", hireDays(40, 49)); w.Code != http.StatusSeeOther {
		t.Fatalf("ten more days for the same number: %d", w.Code)
	}
	if w := h.send("0809 999 0001", "203.0.113.7", hireDays(100, 101)); w.Code != http.StatusSeeOther {
		t.Fatalf("another customer: %d", w.Code)
	}
}

// Places that cost nothing are confirmed at once, so they are counted
// for who took them too: one order's worth for a number at an event,
// three for an address. Places that are paid for are not counted.
func TestFreePlacesAreCappedPerHolderAtAnEvent(t *testing.T) {
	starts := time.Now().Add(72 * time.Hour).UTC().Truncate(time.Second)
	talk := storefront.Item{ID: "1", Name: "Open day", PriceKobo: kobo(50), Available: true, Capacity: 100, Starts: &starts}
	h := newHeldSite(t, "tickets", "tickets", "at_order", `{"table_name": "things"}`, `{"max_per_order": 2}`, talk, storefront.PublicAction{MaxPerOrder: 2})
	ctx := context.Background()
	// recorded does what the orders worker does with a submission: an
	// order that takes no payment keeps its claim with no end, one that
	// was paid for likewise.
	recorded := func(w *httptest.ResponseRecorder, payment string) {
		t.Helper()
		ref := refOf(w.Header().Get("Location"))
		if _, err := h.d.Admin.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, payment)
			VALUES (gen_random_uuid(), $1, $2, 'tickets', $3, '\x00', 'received', '{}', 's', $4)`, h.tn, h.sf, ref, payment); err != nil {
			t.Fatal(err)
		}
		if _, err := h.d.Admin.Exec(ctx, `UPDATE storefront_claims SET expires_at = NULL WHERE reference = $1`, ref); err != nil {
			t.Fatal(err)
		}
		if _, err := h.d.Admin.Exec(ctx, `DELETE FROM storefront_inbox WHERE reference = $1`, ref); err != nil {
			t.Fatal(err)
		}
	}
	take := func(phone, addr string, qty int) *httptest.ResponseRecorder {
		return h.send(phone, addr, url.Values{"hire_item": {"1"}, "hire_qty": {fmt.Sprint(qty)}})
	}
	w := take("0803 123 4567", "198.51.100.1", 2)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("two free places: %d", w.Code)
	}
	recorded(w, "none")
	if w := take("0803 123 4567", "198.51.100.2", 1); w.Code != http.StatusTooManyRequests {
		t.Fatalf("a third free place for one number: %d; want it turned away", w.Code)
	}
	// The address under other numbers: three orders' worth.
	for i := range 2 {
		w := take(fmt.Sprintf("0805 000 00%02d", i), "198.51.100.1", 2)
		if w.Code != http.StatusSeeOther {
			t.Fatalf("number %d at the address: %d", i+2, w.Code)
		}
		recorded(w, "none")
	}
	if w := take("0805 000 0099", "198.51.100.1", 1); w.Code != http.StatusTooManyRequests {
		t.Fatalf("a seventh free place for one address: %d; want it turned away", w.Code)
	}
	// Someone else still gets in.
	w = take("0809 999 0001", "203.0.113.7", 2)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("another customer: %d", w.Code)
	}
	// Places that were paid for are not counted against a buyer.
	recorded(w, "at_order")
	if w := take("0809 999 0001", "203.0.113.7", 2); w.Code != http.StatusSeeOther {
		t.Fatalf("a second paid order: %d", w.Code)
	}
}

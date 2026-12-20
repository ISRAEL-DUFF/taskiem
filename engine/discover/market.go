package discover

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The market (docs/spec/taskiem-for-everyone.md §10.1, migration 01492):
// the products and services of every business shown in Discover, read
// across businesses, so the app draws rows and grids of a products-first
// market. Each business's items are written to market_items with its
// listing (RefreshTx, marketTx), in its own transaction, and leave with
// it; the public read them only through the definers taskiem_market_items,
// taskiem_market_home and taskiem_market_open_near, which show listings
// that may be shown alone and never a business the person asking
// reported. Nothing of a request is kept.

// maxMarket is how many products, and how many services, of one business
// the market holds.
const maxMarket = 500

// FewLeft is the stock at or under which a tile says few are left (the
// customer door's own line).
const FewLeft = 5

// maxLine is how long an item's line (its description's first line) is.
const maxLine = 120

// maxItemWords bounds what the market keeps of an item's words.
const maxItemWords = 4000

// Item kinds in the market.
const (
	KindProduct = "product"
	KindService = "service"
)

// Sorts of the market's items.
const (
	SortNearest   = "nearest"
	SortPriceUp   = "price_up"
	SortPriceDown = "price_down"
)

// marketRow is one row of market_items as the refresh writes it.
type marketRow struct {
	Kind       string     `json:"kind"`
	ItemID     string     `json:"item_id"`
	Position   int        `json:"position"`
	Name       string     `json:"name"`
	Line       string     `json:"line"`
	PriceKobo  *int64     `json:"price_kobo"`
	Photo320   *string    `json:"photo_320"`
	Photo800   *string    `json:"photo_800"`
	FewLeft    bool       `json:"few_left"`
	Minutes    *int       `json:"minutes"`
	NextFree   *time.Time `json:"next_free"`
	Category   string     `json:"item_category"`
	DeliversTo []string   `json:"delivers_to"`
	Words      string     `json:"words"`
	ComesToYou bool       `json:"comes_to_you"`
	// TravelsTo: the areas a service that comes to you travels to,
	// lower-cased (as DeliversTo), for the market's "Delivers to".
	TravelsTo []string `json:"travels_to"`
}

// marketTx writes the business's market (its products while the listing
// offers Their shop, its services while it offers Book) after its listing
// was written, in its own scope: the rows of items no longer offered are
// taken out, the others written again, each keeping when it first came.
func marketTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, st Settings, now time.Time) error {
	l := st.Listing
	var rows []marketRow
	if st.published && l.HasShop {
		zones, err := zonesTx(ctx, tx, st.sf.ID)
		if err != nil {
			return err
		}
		items, err := storefront.Catalogue(ctx, tx, tenant)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, it := range items {
			if len(seen) >= maxMarket {
				break
			}
			if it.VariantOf != "" || it.DurationMinutes > 0 || !it.Available || it.SoldOut() || !okItem(it) || seen[it.ID] {
				continue
			}
			seen[it.ID] = true
			r := itemRow(KindProduct, it, len(seen), l.Name)
			r.PriceKobo = it.PriceKobo
			r.FewLeft = it.Stock != nil && *it.Stock > 0 && *it.Stock <= FewLeft
			r.DeliversTo = zones
			rows = append(rows, r)
		}
	}
	if st.published && l.HasBook {
		services, err := storefront.Services(ctx, tx, tenant)
		if err != nil {
			return err
		}
		next, err := nextFreeTx(ctx, tx, st.sf, services, now)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, it := range services {
			if len(seen) >= maxMarket {
				break
			}
			if _, ok := storefront.ServiceOf(it); !ok || !okItem(it) || seen[it.ID] {
				continue
			}
			seen[it.ID] = true
			r := itemRow(KindService, it, len(seen), l.Name)
			if it.PriceKobo != nil && *it.PriceKobo > 0 {
				r.PriceKobo = it.PriceKobo
			}
			m := it.DurationMinutes
			r.Minutes = &m
			r.ComesToYou = it.ComesToYou
			r.TravelsTo = []string{}
			if it.ComesToYou {
				for _, a := range it.TravelsTo {
					if a = strings.ToLower(a); !slices.Contains(r.TravelsTo, a) {
						r.TravelsTo = append(r.TravelsTo, a)
					}
				}
			}
			if t, ok := next[it.ID]; ok {
				t = t.UTC()
				r.NextFree = &t
			}
			rows = append(rows, r)
		}
	}
	if rows == nil {
		rows = []marketRow{}
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM market_items m WHERE m.tenant_id = $1
		AND NOT EXISTS (SELECT 1 FROM jsonb_to_recordset($2::jsonb) AS r(kind text, item_id text) WHERE r.kind = m.kind AND r.item_id = m.item_id)`,
		tenant, raw); err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	var lat, lng *float64
	if l.Location != nil {
		lat, lng = &l.Location.Lat, &l.Location.Lng
	}
	_, err = tx.Exec(ctx, `INSERT INTO market_items (tenant_id, kind, item_id, position, name, line, price_kobo, photo_320, photo_800, few_left, minutes,
		  next_free, item_category, categories, area, lat, lng, delivers_to, words, comes_to_you, travels_to, refreshed_at)
		SELECT $1, r.kind, r.item_id, r.position, r.name, r.line, r.price_kobo, r.photo_320, r.photo_800, r.few_left, r.minutes,
		  r.next_free, r.item_category, $3, $4, $5, $6, COALESCE(r.delivers_to, '{}'), r.words, COALESCE(r.comes_to_you, false), COALESCE(r.travels_to, '{}'), now()
		  FROM jsonb_to_recordset($2::jsonb) AS r(kind text, item_id text, position int, name text, line text, price_kobo bigint, photo_320 text,
		    photo_800 text, few_left boolean, minutes int, next_free timestamptz, item_category text, delivers_to text[], words text, comes_to_you boolean, travels_to text[])
		ON CONFLICT (tenant_id, kind, item_id) DO UPDATE SET position = EXCLUDED.position, name = EXCLUDED.name, line = EXCLUDED.line,
		  price_kobo = EXCLUDED.price_kobo, photo_320 = EXCLUDED.photo_320, photo_800 = EXCLUDED.photo_800, few_left = EXCLUDED.few_left,
		  minutes = EXCLUDED.minutes, next_free = EXCLUDED.next_free, item_category = EXCLUDED.item_category, categories = EXCLUDED.categories,
		  area = EXCLUDED.area, lat = EXCLUDED.lat, lng = EXCLUDED.lng, delivers_to = EXCLUDED.delivers_to, words = EXCLUDED.words,
		  comes_to_you = EXCLUDED.comes_to_you, travels_to = EXCLUDED.travels_to, refreshed_at = now()`,
		tenant, raw, l.categoryKeys(), l.Area, lat, lng)
	return err
}

// okItem: an item the market can hold (a name, an id it keeps).
func okItem(it storefront.Item) bool {
	return strings.TrimSpace(it.Name) != "" && it.ID != "" && len(it.ID) <= 200
}

// itemRow is what a product and a service have alike.
func itemRow(kind string, it storefront.Item, pos int, business string) marketRow {
	r := marketRow{Kind: kind, ItemID: it.ID, Position: pos, Name: cut(strings.Join(strings.Fields(it.Name), " "), 200),
		Line: FirstLine(it.Description), Category: cut(strings.TrimSpace(it.Category), 200)}
	if u := photoAt(it.Photo, 320); u != "" {
		r.Photo320 = &u
	}
	if u := photoAt(it.Photo, 800); u != "" {
		r.Photo800 = &u
	}
	r.Words = itemWords(it.Name, cut(it.Description, 1000), it.Category, business)
	return r
}

// FirstLine is an item's line: its description's first line that says
// something, its spaces made single, at most 120 letters (cut at a word,
// with "…").
func FirstLine(desc string) string {
	for _, ln := range strings.Split(desc, "\n") {
		ln = strings.Join(strings.Fields(ln), " ")
		if ln == "" {
			continue
		}
		if utf8.RuneCountInString(ln) <= maxLine {
			return ln
		}
		r := []rune(ln)[:maxLine-1]
		s := string(r)
		if i := strings.LastIndex(s, " "); i > maxLine/2 {
			s = s[:i]
		}
		return strings.TrimRight(s, " ,.;:-") + "…"
	}
	return ""
}

func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// photoAt is a photo's URL at width w: that size, else the smallest
// larger one, else the largest there is ("" for no photo). A photo
// narrower than w was kept only at its own width.
func photoAt(img storefront.Image, w int) string {
	if u := img[strconv.Itoa(w)]; u != "" {
		return u
	}
	type size struct {
		w   int
		url string
	}
	var sizes []size
	for k, u := range img {
		if n, err := strconv.Atoi(k); err == nil && u != "" {
			sizes = append(sizes, size{n, u})
		}
	}
	if len(sizes) == 0 {
		return ""
	}
	sort.Slice(sizes, func(a, b int) bool { return sizes[a].w < sizes[b].w })
	for _, s := range sizes {
		if s.w >= w {
			return s.url
		}
	}
	return sizes[len(sizes)-1].url
}

// itemWords is what the market's search reads of an item: its name,
// description and category, and the business's name, each word once.
func itemWords(parts ...string) string {
	seen := map[string]bool{}
	out := []string{}
	n := 0
	for _, p := range parts {
		for _, w := range strings.FieldsFunc(strings.ToLower(p), func(r rune) bool { return !isWordRune(r) }) {
			if seen[w] || utf8.RuneCountInString(w) < 2 {
				continue
			}
			if n+len(w)+1 > maxItemWords {
				return strings.Join(out, " ")
			}
			seen[w] = true
			out = append(out, w)
			n += len(w) + 1
		}
	}
	return strings.Join(out, " ")
}

// zonesTx is where the shop delivers: its order form's delivery areas,
// lower case, while it offers delivery.
func zonesTx(ctx context.Context, tx pgx.Tx, sf uuid.UUID) ([]string, error) {
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT options FROM storefront_actions WHERE storefront_id = $1 AND kind = 'order' AND builtin`, sf).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var opts storefront.ActionOptions
	_ = json.Unmarshal(raw, &opts)
	out := []string{}
	if !opts.Delivery {
		return out, nil
	}
	for _, z := range opts.Zones {
		if n := strings.ToLower(strings.Join(strings.Fields(z.Name), " ")); n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out, nil
}

// nextFreeTx is each service's next free start, from its page's booking
// hours and what is booked or held (the customer door's own reckoning),
// while the page takes bookings online; none while it does not.
func nextFreeTx(ctx context.Context, tx pgx.Tx, sf storefront.Storefront, services []storefront.Item, now time.Time) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	if len(services) == 0 || sf.Status == "closed" || sf.Status == "suspended" || sf.OrdersPaused != nil {
		return out, nil
	}
	var on bool
	err := tx.QueryRow(ctx, `SELECT a.enabled AND COALESCE(f.enabled, false) FROM storefront_actions a
		LEFT JOIN storefront_fronts f ON f.id = a.front_id WHERE a.storefront_id = $1 AND a.kind = 'booking' AND a.builtin`, sf.ID).Scan(&on)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !on) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	avail := sf.Availability.Effective(sf.Draft.Hours)
	t := now.In(storefront.Lagos)
	from := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, storefront.Lagos)
	to := from.AddDate(0, 0, avail.AheadDays+2)
	rows, err := tx.Query(ctx, `SELECT item_id, starts_at, until_at, count(*)::int FROM storefront_claims
		WHERE storefront_id = $1 AND block_id IS NULL AND (expires_at IS NULL OR expires_at > now()) AND starts_at < $3 AND $2 < until_at
		GROUP BY item_id, starts_at, until_at`, sf.ID, from, to)
	if err != nil {
		return nil, err
	}
	busy, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (storefront.Busy, error) {
		var b storefront.Busy
		return b, r.Scan(&b.Service, &b.Start, &b.Until, &b.Count)
	})
	if err != nil {
		return nil, err
	}
	dates := avail.Dates(now)
	for i, it := range services {
		if i >= maxMarket {
			break
		}
		svc, ok := storefront.ServiceOf(it)
		if !ok {
			continue
		}
		if _, done := out[it.ID]; done {
			continue
		}
		for _, d := range dates {
			if slots := avail.Slots(svc, d, now, busy); len(slots) > 0 {
				out[it.ID] = slices.MinFunc(slots, func(a, b time.Time) int { return a.Compare(b) })
				break
			}
		}
	}
	return out, nil
}

// MarketQuery is one read of the market's items.
type MarketQuery struct {
	// Kind is product or service; "" both.
	Kind  string
	Words string
	// Category is one of the businesses' categories.
	Category string
	Area     string
	Near     *Location
	OpenNow  bool
	// DeliversTo is an area the shop delivers to.
	DeliversTo string
	MinKobo    *int64
	MaxKobo    *int64
	// Sort is nearest, price_up or price_down; "" (or nearest with no
	// place) the best matches, those with a photo, then the newest.
	Sort   string
	Offset int
	// Reporter is the person's reports' keyed digest: a business they
	// reported is never shown to them.
	Reporter []byte
}

// MarketBusiness is the business of a tile.
type MarketBusiness struct {
	ID      uuid.UUID         `json:"id"`
	Name    string            `json:"name"`
	Area    string            `json:"area"`
	Km      *float64          `json:"km,omitempty"`
	OpenNow bool              `json:"open_now"`
	Checked bool              `json:"checked"`
	Photo   map[string]string `json:"photo"`
}

// ItemPhoto is an item's photo at 320 and 800 wide.
type ItemPhoto struct {
	W320 string `json:"320,omitempty"`
	W800 string `json:"800,omitempty"`
}

// MarketItem is a tile's product or service.
type MarketItem struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Name      string     `json:"name"`
	Line      string     `json:"line,omitempty"`
	PriceKobo *int64     `json:"price_kobo,omitempty"`
	Photo     *ItemPhoto `json:"photo,omitempty"`
	FewLeft   bool       `json:"few_left"`
	Minutes   *int       `json:"minutes,omitempty"`
	NextFree  *time.Time `json:"next_free,omitempty"`
	// ComesToYou: a service the business does at the customer's place.
	ComesToYou bool `json:"comes_to_you"`
	// RatingAvg and RatingCount: its average stars and how many rated it,
	// from MinRatings shown ratings (none before).
	RatingAvg   *float64 `json:"rating_avg,omitempty"`
	RatingCount *int     `json:"rating_count,omitempty"`
}

// MarketEntry is one tile: an item and its business.
type MarketEntry struct {
	Business MarketBusiness `json:"business"`
	Item     MarketItem     `json:"item"`
}

func nearArgs(near *Location) (*float64, *float64) {
	if near == nil || math.IsNaN(near.Lat) || math.IsNaN(near.Lng) {
		return nil, nil
	}
	return &near.Lat, &near.Lng
}

// scanEntry reads a definer's tile columns (after any leading ones).
func scanEntry(r pgx.CollectableRow, now time.Time, lead ...any) (MarketEntry, error) {
	var e MarketEntry
	var photo, hours []byte
	var p320, p800 *string
	dest := append(lead, &e.Business.ID, &e.Business.Name, &e.Business.Area, &photo, &hours, &e.Business.Checked, &e.Business.Km,
		&e.Item.ID, &e.Item.Kind, &e.Item.Name, &e.Item.Line, &e.Item.PriceKobo, &p320, &p800, &e.Item.FewLeft, &e.Item.Minutes, &e.Item.NextFree, &e.Item.ComesToYou)
	if err := r.Scan(dest...); err != nil {
		return e, err
	}
	_ = json.Unmarshal(photo, &e.Business.Photo)
	if e.Business.Photo == nil {
		e.Business.Photo = map[string]string{} // none: the initials
	}
	var h storefront.Hours
	_ = json.Unmarshal(hours, &h)
	e.Business.OpenNow, _ = h.OpenNow(now)
	if p320 != nil || p800 != nil {
		e.Item.Photo = &ItemPhoto{}
		if p320 != nil {
			e.Item.Photo.W320 = *p320
		}
		if p800 != nil {
			e.Item.Photo.W800 = *p800
		}
	}
	if e.Item.NextFree != nil {
		t := e.Item.NextFree.UTC()
		e.Item.NextFree = &t
	}
	return e, nil
}

// Market reads the market's items (at most PageSize, and whether more
// wait) through the narrow definer; nothing of the read is kept.
func Market(ctx context.Context, q Querier, in MarketQuery, now time.Time) ([]MarketEntry, bool, error) {
	lat, lng := nearArgs(in.Near)
	rows, err := q.Query(ctx, `SELECT * FROM taskiem_market_items($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		in.Kind, in.Words, in.Category, in.Area, lat, lng, in.OpenNow, in.DeliversTo, in.MinKobo, in.MaxKobo, in.Sort, now, in.Reporter,
		PageSize+1, in.Offset)
	if err != nil {
		return nil, false, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (MarketEntry, error) { return scanEntry(r, now) })
	if err != nil {
		return nil, false, err
	}
	more := len(out) > PageSize && in.Offset+PageSize <= MaxOffset
	if len(out) > PageSize {
		out = out[:PageSize]
	}
	if out == nil {
		out = []MarketEntry{}
	}
	return out, more, fillEntries(ctx, q, out)
}

// ExploreMarket reads the market for the business acting in q's
// transaction (Find a business): the same filters, sorts and pages as
// Market, through the narrow definer with Explore's rules in place of a
// reporter's digest (never ourselves, only businesses findable or linked
// with us, never a suspended or reported page). in.Reporter is not used.
func ExploreMarket(ctx context.Context, q Querier, in MarketQuery, now time.Time) ([]MarketEntry, bool, error) {
	lat, lng := nearArgs(in.Near)
	rows, err := q.Query(ctx, `SELECT * FROM taskiem_explore_market_items($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		in.Kind, in.Words, in.Category, in.Area, lat, lng, in.OpenNow, in.DeliversTo, in.MinKobo, in.MaxKobo, in.Sort, now,
		PageSize+1, in.Offset)
	if err != nil {
		return nil, false, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (MarketEntry, error) { return scanEntry(r, now) })
	if err != nil {
		return nil, false, err
	}
	more := len(out) > PageSize && in.Offset+PageSize <= MaxOffset
	if len(out) > PageSize {
		out = out[:PageSize]
	}
	if out == nil {
		out = []MarketEntry{}
	}
	return out, more, fillEntries(ctx, q, out)
}

// The rows of Find a business's first screen.
const (
	RowSupplies = "supplies"
	RowServices = "services"
)

// ExploreHomeOf reads Find a business's first rows for the business
// acting in q's transaction: Supplies (a row, key supplies) and Services
// for your business (in Book's place), in an area; anywhere when the area
// has neither. OpenNear stays empty: Find a business keeps its own
// sections (GET /v1/explore).
func ExploreHomeOf(ctx context.Context, q Querier, area string, near *Location, now time.Time) (Home, error) {
	area = strings.TrimSpace(area)
	h, err := exploreHomeIn(ctx, q, area, near, now)
	if err != nil || area == "" {
		return h, err
	}
	if len(h.Rows) == 0 && len(h.Book) == 0 {
		return exploreHomeIn(ctx, q, "", near, now)
	}
	return h, nil
}

func exploreHomeIn(ctx context.Context, q Querier, area string, near *Location, now time.Time) (Home, error) {
	h := Home{Scope: ScopeAnywhere, Rows: []HomeRow{}, Book: []MarketEntry{}, OpenNear: []Result{}}
	if area != "" {
		h.Scope, h.Area = ScopeArea, area
	}
	lat, lng := nearArgs(near)
	rows, err := q.Query(ctx, `SELECT * FROM taskiem_explore_market_home($1, $2, $3, $4)`, area, lat, lng, now)
	if err != nil {
		return h, err
	}
	type keyed struct {
		key string
		e   MarketEntry
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (keyed, error) {
		var k keyed
		var err error
		k.e, err = scanEntry(r, now, &k.key)
		return k, err
	})
	if err != nil {
		return h, err
	}
	var supplies []MarketEntry
	for _, k := range got {
		switch k.key {
		case RowSupplies:
			supplies = append(supplies, k.e)
		case RowServices:
			h.Book = append(h.Book, k.e)
		}
	}
	if len(supplies) > 0 {
		h.Rows = append(h.Rows, HomeRow{Key: RowSupplies, Name: "Supplies", Items: supplies})
	}
	return h, fillHome(ctx, q, &h)
}

// fillHome adds the averages to a first screen's tiles and businesses.
func fillHome(ctx context.Context, q Querier, h *Home) error {
	lists := [][]MarketEntry{h.Book}
	for _, r := range h.Rows {
		lists = append(lists, r.Items)
	}
	if err := fillEntries(ctx, q, lists...); err != nil {
		return err
	}
	return fillResults(ctx, q, h.OpenNear)
}

// Where the market's first screen looked.
const (
	ScopeArea     = "area"
	ScopeAnywhere = "anywhere"
)

// HomeRow is a row of the first screen: a category and its products.
type HomeRow struct {
	Key   string        `json:"key"`
	Name  string        `json:"name"`
	Items []MarketEntry `json:"items"`
}

// Home is the market's first screen.
type Home struct {
	// Scope is where it looked: the area asked for, or anywhere (no area
	// asked for, or nothing in it).
	Scope string `json:"scope"`
	Area  string `json:"area,omitempty"`
	// Rows are the categories with products (3 or more), the fullest
	// first; Book the services with a free time, the soonest first;
	// OpenNear businesses open now, the nearest first.
	Rows     []HomeRow     `json:"rows"`
	Book     []MarketEntry `json:"book"`
	OpenNear []Result      `json:"open_near"`
}

// homeOpenNear is how many businesses open now the first screen shows.
const homeOpenNear = 10

// HomeOf reads the market's first screen in an area through the narrow
// definers; when the area has nothing (no row, no service, no business
// open), anywhere.
func HomeOf(ctx context.Context, q Querier, area string, near *Location, reporter []byte, now time.Time) (Home, error) {
	area = strings.TrimSpace(area)
	h, err := homeIn(ctx, q, area, near, reporter, now)
	if err != nil || area == "" {
		return h, err
	}
	if len(h.Rows) == 0 && len(h.Book) == 0 && len(h.OpenNear) == 0 {
		return homeIn(ctx, q, "", near, reporter, now)
	}
	return h, nil
}

func homeIn(ctx context.Context, q Querier, area string, near *Location, reporter []byte, now time.Time) (Home, error) {
	h := Home{Scope: ScopeAnywhere, Rows: []HomeRow{}, Book: []MarketEntry{}, OpenNear: []Result{}}
	if area != "" {
		h.Scope, h.Area = ScopeArea, area
	}
	lat, lng := nearArgs(near)
	rows, err := q.Query(ctx, `SELECT * FROM taskiem_market_home($1, $2, $3, $4, $5)`, area, lat, lng, now, reporter)
	if err != nil {
		return h, err
	}
	type keyed struct {
		key string
		e   MarketEntry
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (keyed, error) {
		var k keyed
		var err error
		k.e, err = scanEntry(r, now, &k.key)
		return k, err
	})
	if err != nil {
		return h, err
	}
	byCat := map[string][]MarketEntry{}
	for _, k := range got {
		if k.key == "book" {
			h.Book = append(h.Book, k.e)
		} else if c, ok := strings.CutPrefix(k.key, "category:"); ok && links.IsCategory(c) {
			byCat[c] = append(byCat[c], k.e)
		}
	}
	// The fullest rows first; the categories' own order between equals.
	for _, c := range links.Categories {
		if items := byCat[c.Key]; len(items) > 0 {
			h.Rows = append(h.Rows, HomeRow{Key: c.Key, Name: c.Name, Items: items})
		}
	}
	sort.SliceStable(h.Rows, func(a, b int) bool { return len(h.Rows[a].Items) > len(h.Rows[b].Items) })

	open, err := q.Query(ctx, `SELECT business, name, category, area, photo, hours, can_chat, checked, km
		FROM taskiem_market_open_near($1, $2, $3, $4, $5, $6)`, area, lat, lng, now, reporter, homeOpenNear)
	if err != nil {
		return h, err
	}
	h.OpenNear, err = pgx.CollectRows(open, func(r pgx.CollectableRow) (Result, error) {
		var x Result
		var photo, hours []byte
		if err := r.Scan(&x.Business, &x.Name, &x.Category, &x.Area, &photo, &hours, &x.CanChat, &x.Checked, &x.Km); err != nil {
			return x, err
		}
		return x.finish(photo, hours, now), nil
	})
	if h.OpenNear == nil {
		h.OpenNear = []Result{}
	}
	if err != nil {
		return h, err
	}
	return h, fillHome(ctx, q, &h)
}

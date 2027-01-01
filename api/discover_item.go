package api

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/discover"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/variants"
)

// An item's page and a service's free times in Discover, without a chat
// (docs/spec/taskiem-for-everyone.md §10.1, "As built: the market's
// server"). A person signed in opens a product or a service from the
// market: what it is, all its photos, its sizes and colours, how it is had
// (pickup, delivery and its areas) or when it is free, and a few more of
// the business's items. Read through the customer door as a look
// (customer.look, migration 01493): while the business's listing may be
// shown and never when the person reported it; the transaction is undone
// after and nothing of the look is written, in the business's chain or
// anywhere. Ordering and booking happen in the business's chat, as ever.

// discoverItemPage is GET /v1/discover/{business}/items/{item}.
type discoverItemPage struct {
	Business discoverItemBusiness `json:"business"`
	Item     discoverItem         `json:"item"`
	// Delivery is how a product is had; none for a service.
	Delivery *discoverDelivery `json:"delivery,omitempty"`
	// More is up to 3 other items of the business, as the market shows
	// them.
	More []discover.MarketEntry `json:"more"`
}

// discoverItemBusiness is the business of an item's page: the market's
// business, with its hours' line, what its listing offers and the person's
// own chat with it. No km: the page takes no place (the tile it was opened
// from has it), so a person's place is never in an address.
type discoverItemBusiness struct {
	ID      uuid.UUID         `json:"id"`
	Name    string            `json:"name"`
	Area    string            `json:"area"`
	OpenNow bool              `json:"open_now"`
	Line    string            `json:"line,omitempty"`
	Hours   storefront.Hours  `json:"hours"`
	Checked bool              `json:"checked"`
	Photo   map[string]string `json:"photo"`
	HasShop bool              `json:"has_shop"`
	HasBook bool              `json:"has_book"`
	Chat    *uuid.UUID        `json:"chat,omitempty"`
	// RatingAvg and RatingCount: the business's own stars, from 3
	// ratings (none before).
	RatingAvg   *float64 `json:"rating_avg,omitempty"`
	RatingCount *int     `json:"rating_count,omitempty"`
}

// discoverItem is a product or a service on its page.
type discoverItem struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	PriceKobo   *int64 `json:"price_kobo,omitempty"`
	// Photos are every photo, the first the main one, each its URLs by
	// width.
	Photos    []storefront.Image `json:"photos"`
	Available bool               `json:"available"`
	// FewLeft is how many are left when the page says so (5 or fewer).
	FewLeft  *int64            `json:"few_left,omitempty"`
	Category string            `json:"category,omitempty"`
	Sizes    []discoverSize    `json:"sizes,omitempty"`
	Choices  []variants.Choice `json:"choices,omitempty"`
	ReadyIn  int               `json:"ready_in,omitempty"`
	// A service's minutes, its next free start (none while bookings are
	// closed), and whether the business comes to the customer, to which
	// areas.
	Minutes    int        `json:"minutes,omitempty"`
	NextFree   *time.Time `json:"next_free,omitempty"`
	ComesToYou bool       `json:"comes_to_you"`
	TravelsTo  []string   `json:"travels_to,omitempty"`
	// Open: it can be ordered (a product) or booked (a service) in the
	// business's chat now; Closed says why not.
	Open   bool   `json:"open"`
	Closed string `json:"closed,omitempty"`
	// RatingAvg and RatingCount: its stars from people who ordered or
	// booked it, from 3 ratings; Reviews the newest 5 with words.
	RatingAvg   *float64     `json:"rating_avg,omitempty"`
	RatingCount *int         `json:"rating_count,omitempty"`
	Reviews     []itemReview `json:"reviews,omitempty"`
}

// discoverSize is one of a product's sizes and colours, as an order names
// it (item_id), with its own photo where it has one.
type discoverSize struct {
	shopSize
	Photo storefront.Image `json:"photo,omitempty"`
}

// discoverDelivery is how a product is had: picked up (where), delivered
// (to one of the areas, its fee added), and when it is paid.
type discoverDelivery struct {
	Pickup        bool              `json:"pickup"`
	PickupAddress string            `json:"pickup_address,omitempty"`
	Delivery      bool              `json:"delivery"`
	Zones         []storefront.Zone `json:"zones"`
	Payment       string            `json:"payment"`
}

// publishedTx refuses (not found) a business whose page is not published
// now, as the market holds only published pages' items; the business in
// scope.
func publishedTx(ctx context.Context, tx pgx.Tx, business uuid.UUID) error {
	sf, err := storefront.Get(ctx, tx, business)
	if errors.Is(err, storefront.ErrNotFound) || (err == nil && sf.Status != "published") {
		return pgx.ErrNoRows
	}
	return err
}

// errLookDone ends a look's transaction: it is undone.
var errLookDone = errors.New("looked")

// discoverLook runs fn in one business, entered as a look from Discover,
// after reading its listing and the person's chat with it; the
// transaction is undone after.
func (s *Server) discoverLook(ctx context.Context, person, business uuid.UUID, detail map[string]any,
	fn func(tx pgx.Tx, p discover.Profile, chat *uuid.UUID) error) error {
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		p, err := discover.ProfileOf(ctx, tx, business, time.Now())
		if err != nil {
			return err
		}
		var chat *uuid.UUID
		var id uuid.UUID
		err = tx.QueryRow(ctx, `SELECT id FROM person_conversations WHERE person_id = $1 AND tenant_id = $2`, person, business).Scan(&id)
		if err == nil {
			chat = &id
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if detail == nil {
			detail = map[string]any{}
		}
		detail["reporter"] = hex.EncodeToString(s.reporterDigest(person))
		if err := enterTx(ctx, tx, person, business, "customer.look", detail); err != nil {
			return err
		}
		if err := fn(tx, p, chat); err != nil {
			return err
		}
		return errLookDone
	})
	if errors.Is(err, errLookDone) {
		return nil
	}
	if errors.Is(err, errDoorNone) && s.reportedBy(ctx, person, business) {
		return errYouReported
	}
	return err
}

// errYouReported refuses a look into a business the person themselves
// reported in Discover.
var errYouReported = errors.New("reported by the one who looks")

// youReported is what they are told, as nothing else says why its things
// are gone for them.
const youReported = "You reported this business, so its products and services are not shown to you."

// reportedBy says whether the person reported the business in Discover:
// their own report, told to nobody else.
func (s *Server) reportedBy(ctx context.Context, person, business uuid.UUID) (yes bool) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{business}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM page_reports WHERE tenant_id = $1 AND kind = 'discover' AND site_id = $1 AND ip_hash = $2)`, business, s.reporterDigest(person)).Scan(&yes)
	}); err != nil {
		return false
	}
	return yes
}

// discoverLookFail answers a look's refusals: a listing that may not be
// shown, one the person reported (they are told so), an item it does not
// have, or a part the business turned off are all not found.
func (s *Server) discoverLookFail(w http.ResponseWriter, r *http.Request, err error, missing string) {
	switch {
	case errors.Is(err, errYouReported):
		writeErr(w, http.StatusNotFound, youReported)
	case errors.Is(err, discover.ErrNotFound), errors.Is(err, errDoorNone), errors.Is(err, errDoorOff):
		writeErr(w, http.StatusNotFound, notInDiscover)
	case errors.Is(err, pgx.ErrNoRows):
		writeErr(w, http.StatusNotFound, missing)
	default:
		s.fail(w, r, err)
	}
}

// noSuchItem is what a person is told of an item a business does not
// show (any more).
const noSuchItem = "This item is not in their shop any more."

// discoverItemRoute is GET /v1/discover/{business}/items/{item}?kind=: an
// item's page. kind (product or service) says which the item id is, as
// the market's tile does; without it a product, else a service. A product
// while the listing offers Their shop, a service while it offers Book.
func (s *Server) discoverItemRoute(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil {
		writeErr(w, http.StatusNotFound, notInDiscover)
		return
	}
	id := chi.URLParam(r, "item")
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	if kind != "" && kind != discover.KindProduct && kind != discover.KindService {
		writeErr(w, http.StatusBadRequest, "kind is product or service.")
		return
	}
	if id == "" || len(id) > 200 {
		writeErr(w, http.StatusNotFound, noSuchItem)
		return
	}
	if !s.limiter("discover-profile:"+person.String(), time.Second, 60).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many tries. Wait a moment and try again.")
		return
	}
	out, err := s.itemPage(r.Context(), person, business, id, kind)
	if err != nil {
		s.discoverLookFail(w, r, err, noSuchItem)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// itemPage is an item's page (product or service, by kind), read through
// the customer door as a look for the person; Discover's route and Find a
// business's (explore_market.go) both answer it.
func (s *Server) itemPage(ctx context.Context, person, business uuid.UUID, id, kind string) (discoverItemPage, error) {
	var out discoverItemPage
	err := s.discoverLook(ctx, person, business, nil, func(tx pgx.Tx, p discover.Profile, chat *uuid.UUID) error {
		now := time.Now()
		out.Business = discoverItemBusiness{ID: business, Name: p.Name, Area: p.Area, OpenNow: p.OpenNow, Line: p.Line, Hours: p.Hours,
			Checked: p.Checked, Photo: map[string]string{}, HasShop: p.HasShop, HasBook: p.HasBook, Chat: chat,
			RatingAvg: p.RatingAvg, RatingCount: p.RatingCount}
		if p.Photo != nil && p.Photo.URLs != nil {
			out.Business.Photo = p.Photo.URLs
		}
		if err := publishedTx(ctx, tx, business); err != nil {
			return err
		}
		found := false
		if p.HasShop && kind != discover.KindService {
			item, delivery, ok, err := discoverProductTx(ctx, tx, business, p, id)
			if err != nil {
				return err
			}
			if ok {
				out.Item, out.Delivery, found = item, delivery, true
			}
		}
		if !found && p.HasBook && kind != discover.KindProduct {
			item, ok, err := s.discoverServiceTx(ctx, tx, business, p.Name, id, now)
			if err != nil {
				return err
			}
			if ok {
				out.Item, found = item, true
			}
		}
		if !found {
			return pgx.ErrNoRows
		}
		stars, rated, err := discover.ItemStars(ctx, tx, business, out.Item.Kind, out.Item.ID)
		if err != nil {
			return err
		}
		if rated {
			stars.Set(&out.Item.RatingAvg, &out.Item.RatingCount)
			if out.Item.Reviews, err = itemReviewsTx(ctx, tx, business, out.Item.Kind, out.Item.ID); err != nil {
				return err
			}
		}
		out.More, err = moreOfBusinessTx(ctx, tx, out.Business, out.Item.Kind, out.Item.ID, now)
		return err
	})
	return out, err
}

// photosOf is an item's photos: the main one, then its gallery.
func photosOf(it storefront.Item) []storefront.Image {
	out := []storefront.Image{}
	if len(it.Photo) > 0 {
		out = append(out, it.Photo)
	}
	for _, g := range it.Gallery {
		if len(g) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// discoverProductTx is a product of their shop (never one of its sizes,
// nor a service) and how it is had, the business in scope.
func discoverProductTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, p discover.Profile, id string) (discoverItem, *discoverDelivery, bool, error) {
	shop, err := theirShopTx(ctx, tx, business, p.Name)
	if err != nil || shop.sf == uuid.Nil {
		return discoverItem{}, nil, false, err
	}
	for _, it := range shop.all {
		if it.ID != id || it.VariantOf != "" || it.DurationMinutes > 0 {
			continue
		}
		x := discoverItem{ID: it.ID, Kind: discover.KindProduct, Name: it.Name, Description: it.Description, PriceKobo: it.PriceKobo,
			Photos: photosOf(it), Available: available(it), FewLeft: fewOf(it.Stock), Category: it.Category, Choices: it.Choices,
			ReadyIn: it.ReadyIn, Open: shop.Open, Closed: shop.Closed}
		for _, sz := range it.Sizes {
			price := sz.PriceKobo
			if price == nil {
				price = it.PriceKobo
			}
			x.Sizes = append(x.Sizes, discoverSize{shopSize: shopSize{ID: sz.ID, Variant: sz.Variant, PriceKobo: price,
				Available: sz.Stock == nil || *sz.Stock > 0, FewLeft: fewOf(sz.Stock)}, Photo: sz.Photo})
		}
		d := &discoverDelivery{Pickup: shop.Pickup, Delivery: shop.Delivery, Zones: shop.Zones, Payment: shop.Payment}
		if shop.Pickup {
			d.PickupAddress = p.Address
		}
		return x, d, true, nil
	}
	return discoverItem{}, nil, false, nil
}

// discoverServiceTx is one of their services and its next free start, the
// business in scope: the first of the free times their Book sheet shows,
// while they take bookings in the app.
func (s *Server) discoverServiceTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, name, id string, now time.Time) (discoverItem, bool, error) {
	it, ok, err := storefront.ServiceItem(ctx, tx, business, id)
	if err != nil || !ok || it.DurationMinutes <= 0 {
		return discoverItem{}, false, err
	}
	x := discoverItem{ID: it.ID, Kind: discover.KindService, Name: it.Name, Description: it.Description, Photos: photosOf(it),
		Category: it.Category, Minutes: it.DurationMinutes, ComesToYou: it.ComesToYou, TravelsTo: it.TravelsTo}
	if it.PriceKobo != nil && *it.PriceKobo > 0 {
		x.PriceKobo = it.PriceKobo
	}
	_, x.Available = storefront.ServiceOf(it)
	b, err := theirBookingTx(ctx, tx, business, name)
	if err != nil {
		return x, true, err
	}
	x.Open = b.open && s.bookingsRecorded() && x.Available
	if !x.Open {
		x.Closed = name + " does not take bookings in the app right now. Ask them in the chat."
		return x, true, nil
	}
	times, ok, err := serviceTimesTx(ctx, tx, b, id, "", now)
	if err == nil && ok && len(times.Times) > 0 {
		t := times.Times[0]
		x.NextFree = &t
	}
	return x, true, err
}

// moreOfBusinessTx is up to 3 other items of the business as the market
// shows them, the same kind first, those with a photo first, then in its
// own order; the business in scope.
func moreOfBusinessTx(ctx context.Context, tx pgx.Tx, b discoverItemBusiness, kind, id string, now time.Time) ([]discover.MarketEntry, error) {
	rows, err := tx.Query(ctx, `SELECT item_id, kind, name, line, price_kobo, photo_320, photo_800, few_left, minutes,
		  CASE WHEN next_free > $4 THEN next_free END, comes_to_you, rating_avg::float8, rating_count
		FROM market_items WHERE tenant_id = $1 AND NOT (kind = $2 AND item_id = $3)
		ORDER BY kind = $2 DESC, (photo_320 IS NULL AND photo_800 IS NULL), position, item_id LIMIT 3`, b.ID, kind, id, now)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (discover.MarketEntry, error) {
		e := discover.MarketEntry{Business: discover.MarketBusiness{ID: b.ID, Name: b.Name, Area: b.Area, OpenNow: b.OpenNow, Checked: b.Checked, Photo: b.Photo}}
		var p320, p800 *string
		if err := r.Scan(&e.Item.ID, &e.Item.Kind, &e.Item.Name, &e.Item.Line, &e.Item.PriceKobo, &p320, &p800, &e.Item.FewLeft, &e.Item.Minutes,
			&e.Item.NextFree, &e.Item.ComesToYou, &e.Item.RatingAvg, &e.Item.RatingCount); err != nil {
			return e, err
		}
		if p320 != nil || p800 != nil {
			e.Item.Photo = &discover.ItemPhoto{}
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
	})
	if out == nil {
		out = []discover.MarketEntry{}
	}
	return out, err
}

// discoverServiceTimes is GET
// /v1/discover/{business}/services/{service}/times?day=: the days with a
// free time for one of its services, and the free times of one day (day,
// or the first with any), exactly as the Book sheet in its chat shows
// them (serviceTimesTx); never whose bookings they are. While the listing
// offers Book.
func (s *Server) discoverServiceTimes(w http.ResponseWriter, r *http.Request) {
	person, ok := discoverPerson(w, r)
	if !ok {
		return
	}
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil {
		writeErr(w, http.StatusNotFound, notInDiscover)
		return
	}
	day := r.URL.Query().Get("day")
	if day != "" {
		if _, err := time.ParseInLocation(time.DateOnly, day, storefront.Lagos); err != nil {
			writeErr(w, http.StatusBadRequest, "day is a date like 2026-11-13")
			return
		}
	}
	id := chi.URLParam(r, "service")
	if !s.limiter("discover-profile:"+person.String(), time.Second, 60).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many tries. Wait a moment and try again.")
		return
	}
	var out linkTimesOut
	err = s.discoverLook(r.Context(), person, business, map[string]any{"service": id}, func(tx pgx.Tx, p discover.Profile, _ *uuid.UUID) error {
		if !p.HasBook {
			return pgx.ErrNoRows
		}
		if err := publishedTx(r.Context(), tx, business); err != nil {
			return err
		}
		b, err := theirBookingTx(r.Context(), tx, business, p.Name)
		if err != nil {
			return err
		}
		got, ok, err := serviceTimesTx(r.Context(), tx, b, id, day, time.Now())
		if err == nil && !ok {
			err = pgx.ErrNoRows
		}
		out = got
		return err
	})
	if err != nil {
		s.discoverLookFail(w, r, err, "They do not take bookings for this service any more.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

package links

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Explore: finding a business by browsing (migration 00401). Every answer is
// about a business that chose to be found, or one we are actively linked with,
// and only what it said in public.

// Sections of the browse page.
const (
	SectionSearch = "search"
	SectionNear   = "near"
	SectionNew    = "new"
	// SectionDelivery lists the businesses that deliver for others (riders,
	// docs/spec/chat-riders.md), those covering our area first.
	SectionDelivery = "delivery"
	// The sections of migration 00427 (taskiem_link_explore_more):
	// Trusted on Taskiem, Popular (with a rounded count of links), the
	// Featured row (no paging) and one category's businesses.
	SectionTrusted  = "trusted"
	SectionPopular  = "popular"
	SectionFeatured = "featured"
	SectionCategory = "category"
	// SectionAcross is Across Nigeria: findable businesses from anywhere,
	// the fullest cards first, in Near you's place when it is empty
	// (migration 00428).
	SectionAcross = "across"
	// SectionKnown answers the businesses a phone or browser remembers
	// (Recently viewed), as they are now, those that may still be shown
	// (migration 00431).
	SectionKnown = "known"
)

// MaxKnown is how many remembered businesses are checked at once.
const MaxKnown = 10

// ExploreCard is a business as Explore shows it: its profile (or storefront
// card), whether it has a logo, how many photos it shows (at most eight; each
// is at GET /v1/explore/{business}/photos/{photo}), and our link with it.
type ExploreCard struct {
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug,omitempty"`
	Area     string    `json:"area,omitempty"`
	Tagline  string    `json:"tagline,omitempty"`
	About    string    `json:"about,omitempty"`
	Logo     bool      `json:"logo"`
	Photos   int       `json:"photos"`
	// Captions are its photos' words, in order ("" for none).
	Captions []string `json:"captions"`
	State    string   `json:"state"`
	// Ver changes when its logo or photos do: it keys the pictures' cache.
	Ver string `json:"v"`
	// Delivers says it delivers for other businesses: with what, and where.
	Delivers      bool     `json:"delivers,omitempty"`
	Vehicle       string   `json:"vehicle,omitempty"`
	DeliveryAreas []string `json:"delivery_areas,omitempty"`
	// Available is a delivery business's state as businesses may know it
	// (free, busy or off); "" when no business uses it as a rider yet.
	Available string `json:"available,omitempty"`
	// Categories are the one or two it picked (keys of Categories).
	Categories []string `json:"categories"`
	// Links is Popular's count of its links in the last 90 days: never
	// under 3, rounded down to tens from 10 (shown "10+"); 0 elsewhere.
	Links int `json:"links,omitempty"`
	// TakesOrders: we may order from its shop now, connected or not
	// (TakesOrdersTx).
	TakesOrders bool `json:"takes_orders"`
}

// Where is the area Explore's Near you and Delivery look in (migration
// 01491): an area by name (matched as our own is, in any case), Anywhere
// (no area: Near you lists every findable business), or, with neither,
// our own area.
type Where struct {
	Area     string
	Anywhere bool
}

// MaxAreas is how many areas ExploreAreasTx lists at most.
const MaxAreas = 50

// AreaCount is an area findable businesses are listed in, and how many.
type AreaCount struct {
	Area string `json:"area"`
	N    int    `json:"n"`
}

// ExploreAreasTx lists the areas the businesses Explore may show us are
// in, the busiest first, at most MaxAreas.
func ExploreAreasTx(ctx context.Context, tx pgx.Tx) ([]AreaCount, error) {
	rows, err := tx.Query(ctx, `SELECT area, n FROM taskiem_link_explore_areas($1)`, MaxAreas)
	if err != nil {
		return nil, pgErr(err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (AreaCount, error) {
		var a AreaCount
		return a, r.Scan(&a.Area, &a.N)
	})
	if out == nil {
		out = []AreaCount{}
	}
	return out, pgErr(err)
}

// ExploreTx lists businesses for a section: what a search for q finds
// (SectionSearch, at most 20), the findable businesses in the area where
// says (SectionNear), the newest (SectionNew) or those that deliver for
// others, those covering that area first (SectionDelivery); the last three
// page by offset and leave out the businesses already linked with.
func ExploreTx(ctx context.Context, tx pgx.Tx, section, q string, where Where, limit, offset int) ([]ExploreCard, error) {
	rows, err := tx.Query(ctx, `SELECT business, name, COALESCE(slug, ''), COALESCE(area, ''), COALESCE(tagline, ''), COALESCE(about, ''), has_logo, photos, state, ver,
		delivers, COALESCE(vehicle, ''), delivery_areas FROM taskiem_link_explore($1, $2, $3, $4, $5, $6)`, section, q, limit, offset, where.Area, where.Anywhere)
	if err != nil {
		return nil, pgErr(err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ExploreCard, error) {
		var c ExploreCard
		return c, r.Scan(&c.Business, &c.Name, &c.Slug, &c.Area, &c.Tagline, &c.About, &c.Logo, &c.Photos, &c.State, &c.Ver, &c.Delivers, &c.Vehicle, &c.DeliveryAreas)
	})
	if out == nil {
		out = []ExploreCard{}
	}
	if err == nil && len(out) > 0 {
		err = exploreCaptionsTx(ctx, tx, out)
	}
	if err == nil {
		err = exploreAvailabilityTx(ctx, tx, out)
	}
	if err == nil {
		err = exploreOrdersTx(ctx, tx, out)
	}
	if err == nil {
		err = exploreCategoriesOfTx(ctx, tx, out)
	}
	return out, pgErr(err)
}

// ExploreMoreTx lists businesses for the sections of migration 00427:
// SectionTrusted, SectionPopular, SectionFeatured (categories are
// ignored) or SectionCategory (the businesses in any of categories, by
// name).
func ExploreMoreTx(ctx context.Context, tx pgx.Tx, section string, categories []string, limit, offset int) ([]ExploreCard, error) {
	rows, err := tx.Query(ctx, `SELECT business, name, COALESCE(slug, ''), COALESCE(area, ''), COALESCE(tagline, ''), COALESCE(about, ''), has_logo, photos, state, ver,
		delivers, COALESCE(vehicle, ''), delivery_areas, categories, links FROM taskiem_link_explore_more($1, $2, $3, $4)`, section, categories, limit, offset)
	if err != nil {
		return nil, pgErr(err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ExploreCard, error) {
		var c ExploreCard
		return c, r.Scan(&c.Business, &c.Name, &c.Slug, &c.Area, &c.Tagline, &c.About, &c.Logo, &c.Photos, &c.State, &c.Ver, &c.Delivers, &c.Vehicle, &c.DeliveryAreas,
			&c.Categories, &c.Links)
	})
	if out == nil {
		out = []ExploreCard{}
	}
	if err == nil && len(out) > 0 {
		err = exploreCaptionsTx(ctx, tx, out)
	}
	if err == nil {
		err = exploreAvailabilityTx(ctx, tx, out)
	}
	if err == nil {
		err = exploreOrdersTx(ctx, tx, out)
	}
	return out, pgErr(err)
}

// exploreAvailabilityTx fills in, for the cards of businesses that
// deliver, whether each is free, busy or off, in one query.
func exploreAvailabilityTx(ctx context.Context, tx pgx.Tx, cards []ExploreCard) error {
	var ids []uuid.UUID
	for _, c := range cards {
		if c.Delivers {
			ids = append(ids, c.Business)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT b.id, taskiem_link_availability(b.id) FROM unnest($1::uuid[]) AS b(id)`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var b uuid.UUID
		var state *string
		if err := rows.Scan(&b, &state); err != nil {
			return err
		}
		for i := range cards {
			if cards[i].Business == b && state != nil {
				cards[i].Available = *state
			}
		}
	}
	return rows.Err()
}

// exploreOrdersTx fills in which of the cards' businesses take orders of
// ours now, in one query.
func exploreOrdersTx(ctx context.Context, tx pgx.Tx, cards []ExploreCard) error {
	if len(cards) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(cards))
	for i, c := range cards {
		ids[i] = c.Business
	}
	rows, err := tx.Query(ctx, `SELECT b.id FROM (SELECT DISTINCT unnest($1::uuid[]) AS id) b WHERE taskiem_link_takes_orders(b.id)`, ids)
	if err != nil {
		return err
	}
	open, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for i := range cards {
		cards[i].TakesOrders = slices.Contains(open, cards[i].Business)
	}
	return nil
}

// PhotoURLsTx is the nth photo shown for a business, the sizes it was stored
// at, and its caption; ErrNotFound when there is no such photo, the business
// is not findable (or linked) or it is us: the same for each.
func PhotoURLsTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, n int) (map[string]string, string, error) {
	var raw []byte
	var caption string
	err := tx.QueryRow(ctx, `SELECT urls, caption FROM taskiem_link_photo_list($1) WHERE n = $2`, business, n).Scan(&raw, &caption)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrNotFound
		}
		return nil, "", pgErr(err)
	}
	urls := map[string]string{}
	if json.Unmarshal(raw, &urls) != nil || len(urls) == 0 {
		return nil, "", ErrNotFound
	}
	return urls, caption, nil
}

// ExploreLogoURLsTx is the logo of a business that is findable or linked.
func ExploreLogoURLsTx(ctx context.Context, tx pgx.Tx, business uuid.UUID) (map[string]string, error) {
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_explore_logo($1)`, business).Scan(&raw); err != nil {
		return nil, pgErr(err)
	}
	urls := map[string]string{}
	if len(raw) == 0 || json.Unmarshal(raw, &urls) != nil || len(urls) == 0 {
		return nil, ErrNotFound
	}
	return urls, nil
}

// ValidSection reports whether s is a section Explore lists.
func ValidSection(s string) bool {
	return s == SectionSearch || s == SectionNear || s == SectionNew || s == SectionDelivery
}

// exploreCaptionsTx fills in each card's photo captions, in one query.
func exploreCaptionsTx(ctx context.Context, tx pgx.Tx, cards []ExploreCard) error {
	ids := make([]uuid.UUID, len(cards))
	for i, c := range cards {
		ids[i] = c.Business
		cards[i].Captions = []string{}
	}
	rows, err := tx.Query(ctx, `SELECT b.id, array_agg(p.caption ORDER BY p.n)
		FROM unnest($1::uuid[]) AS b(id), LATERAL taskiem_link_photo_list(b.id) p GROUP BY b.id`, ids)
	if err != nil {
		return pgErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var b uuid.UUID
		var caps []string
		if err := rows.Scan(&b, &caps); err != nil {
			return pgErr(err)
		}
		for i := range cards {
			if cards[i].Business == b {
				cards[i].Captions = caps
			}
		}
	}
	return pgErr(rows.Err())
}

// OwnAreaTx is our own area as Explore's "near you" reads it: the business
// profile's, else the published storefront's ("" for neither).
func OwnAreaTx(ctx context.Context, tx pgx.Tx, me uuid.UUID) (string, error) {
	var area string
	err := tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(bp.area, ''), (SELECT snap.model->'card'->>'area'
			FROM storefronts s JOIN storefront_snapshots snap ON snap.storefront_id = s.id AND snap.version = s.published_version
			WHERE s.tenant_id = $1 AND s.status = 'published' LIMIT 1), '')
		FROM (SELECT 1) one LEFT JOIN business_profile bp ON bp.tenant_id = $1`, me).Scan(&area)
	return strings.TrimSpace(area), pgErr(err)
}

// ExploreKnownTx answers the businesses asked for (at most MaxKnown), in
// that order, as they are now: only those that may still be shown.
func ExploreKnownTx(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]ExploreCard, error) {
	if len(ids) > MaxKnown {
		ids = ids[:MaxKnown]
	}
	rows, err := tx.Query(ctx, `SELECT business, name, COALESCE(slug, ''), COALESCE(area, ''), COALESCE(tagline, ''), COALESCE(about, ''), has_logo, photos, state, ver,
		delivers, COALESCE(vehicle, ''), delivery_areas, categories FROM taskiem_link_explore_known($1)`, ids)
	if err != nil {
		return nil, pgErr(err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ExploreCard, error) {
		var c ExploreCard
		return c, r.Scan(&c.Business, &c.Name, &c.Slug, &c.Area, &c.Tagline, &c.About, &c.Logo, &c.Photos, &c.State, &c.Ver, &c.Delivers, &c.Vehicle, &c.DeliveryAreas, &c.Categories)
	})
	if out == nil {
		out = []ExploreCard{}
	}
	if err == nil && len(out) > 0 {
		err = exploreCaptionsTx(ctx, tx, out)
	}
	if err == nil {
		err = exploreAvailabilityTx(ctx, tx, out)
	}
	if err == nil {
		err = exploreOrdersTx(ctx, tx, out)
	}
	return out, pgErr(err)
}

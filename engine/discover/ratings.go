package discover

import (
	"context"
	"math"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Ratings (docs/spec/taskiem-for-everyone.md §10.1, migration 01495): a
// person rates what they ordered or booked, and the business, once it was
// delivered or took place. The refresh writes each item's average and
// count to market_items and the business's to its listing, from the shown
// ratings only (none reported and waiting, none removed), and only once
// there are MinRatings of them; the reads add them to tiles, results and
// profiles through the narrow definer taskiem_market_ratings.

// MinRatings is how many shown ratings an average needs before it shows.
const MinRatings = 3

// Shown is the SQL condition for a rating that counts (order_ratings r):
// not reported and waiting for Taskiem's review, nor removed by it.
const Shown = `(r.review IS NULL OR r.review = 'kept')`

// ratingsTx writes the business's averages, in its own scope: each item's
// in the market, and the business's own on its listing; none under
// MinRatings.
func ratingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	if _, err := tx.Exec(ctx, `UPDATE market_items SET rating_avg = NULL, rating_count = NULL WHERE tenant_id = $1 AND rating_count IS NOT NULL`, tenant); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE market_items m SET rating_avg = a.avg, rating_count = a.n
		FROM (SELECT i.kind, i.item_id, round(avg(i.stars), 1) AS avg, count(*)::int AS n
		        FROM order_rating_items i JOIN order_ratings r ON r.id = i.rating_id
		       WHERE r.tenant_id = $1 AND i.tenant_id = $1 AND `+Shown+`
		       GROUP BY i.kind, i.item_id HAVING count(*) >= $2) a
		WHERE m.tenant_id = $1 AND m.kind = a.kind AND m.item_id = a.item_id`, tenant, MinRatings); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE discover_index d SET rating_avg = CASE WHEN a.n >= $2 THEN a.avg END, rating_count = CASE WHEN a.n >= $2 THEN a.n END
		FROM (SELECT round(avg(r.business_stars), 1) AS avg, count(r.business_stars)::int AS n
		        FROM order_ratings r WHERE r.tenant_id = $1 AND `+Shown+`) a
		WHERE d.tenant_id = $1`, tenant, MinRatings)
	return err
}

// Stars is an average and its count, shown from MinRatings.
type Stars struct {
	Avg   float64
	Count int
}

type ratingKey struct {
	business uuid.UUID
	kind, id string
}

// ratingsOf reads the averages of the businesses and items given.
func ratingsOf(ctx context.Context, q Querier, businesses []uuid.UUID, items []string) (map[ratingKey]Stars, error) {
	out := map[ratingKey]Stars{}
	if len(businesses) == 0 {
		return out, nil
	}
	if items == nil {
		items = []string{}
	}
	rows, err := q.Query(ctx, `SELECT business, kind, item_id, rating_avg::float8, rating_count FROM taskiem_market_ratings($1, $2)`, businesses, items)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k ratingKey
		var s Stars
		if err := rows.Scan(&k.business, &k.kind, &k.id, &s.Avg, &s.Count); err != nil {
			return nil, err
		}
		out[k] = s
	}
	return out, rows.Err()
}

// BusinessStars is a business's average and count, when it has
// MinRatings shown (ok false otherwise, or not listed).
func BusinessStars(ctx context.Context, q Querier, business uuid.UUID) (Stars, bool, error) {
	got, err := ratingsOf(ctx, q, []uuid.UUID{business}, nil)
	s, ok := got[ratingKey{business, "business", ""}]
	return s, ok, err
}

// ItemStars is an item's average and count, when it has MinRatings shown.
func ItemStars(ctx context.Context, q Querier, business uuid.UUID, kind, id string) (Stars, bool, error) {
	got, err := ratingsOf(ctx, q, []uuid.UUID{business}, []string{id})
	s, ok := got[ratingKey{business, kind, id}]
	return s, ok, err
}

// Set puts an average on a pair of fields (rating_avg, rating_count).
func (s Stars) Set(avg **float64, count **int) {
	a, n := math.Round(s.Avg*10)/10, s.Count
	*avg, *count = &a, &n
}

// fillEntries adds the items' averages to tiles.
func fillEntries(ctx context.Context, q Querier, lists ...[]MarketEntry) error {
	var bs []uuid.UUID
	var ids []string
	seenB, seenI := map[uuid.UUID]bool{}, map[string]bool{}
	for _, l := range lists {
		for _, e := range l {
			if !seenB[e.Business.ID] {
				seenB[e.Business.ID] = true
				bs = append(bs, e.Business.ID)
			}
			if !seenI[e.Item.ID] {
				seenI[e.Item.ID] = true
				ids = append(ids, e.Item.ID)
			}
		}
	}
	got, err := ratingsOf(ctx, q, bs, ids)
	if err != nil || len(got) == 0 {
		return err
	}
	for _, l := range lists {
		for i := range l {
			if s, ok := got[ratingKey{l[i].Business.ID, l[i].Item.Kind, l[i].Item.ID}]; ok {
				s.Set(&l[i].Item.RatingAvg, &l[i].Item.RatingCount)
			}
		}
	}
	return nil
}

// fillResults adds the businesses' averages to search results.
func fillResults(ctx context.Context, q Querier, rs []Result) error {
	bs := make([]uuid.UUID, 0, len(rs))
	for _, r := range rs {
		bs = append(bs, r.Business)
	}
	got, err := ratingsOf(ctx, q, bs, nil)
	if err != nil {
		return err
	}
	for i := range rs {
		if s, ok := got[ratingKey{rs[i].Business, "business", ""}]; ok {
			s.Set(&rs[i].RatingAvg, &rs[i].RatingCount)
		}
	}
	return nil
}

// PhotoAt is a photo's URL at w wide, or the nearest larger one (the
// market's own choice of size).
func PhotoAt(img map[string]string, w int) string { return photoAt(img, w) }

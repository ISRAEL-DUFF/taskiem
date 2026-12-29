package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/discover"
	"github.com/israel-duff/taskiem/engine/links"
)

// The market for a business (docs/spec/taskiem-for-everyone.md §10.1,
// "As built: the market's server", Find a business): the products and
// services of the market read by a business looking for suppliers, with
// Explore's rules (never ourselves, only businesses findable or linked
// with us, never a suspended page or one reported and not yet looked at)
// in place of Discover's person and their reports. The same bodies and
// shapes as Discover's routes:
//
//   - POST /v1/explore/items: as POST /v1/discover/items;
//   - POST /v1/explore/home: Supplies (a row, key supplies) and Services
//     for your business (in book's place), as POST /v1/discover/home's
//     shape; open_near stays empty, as Find a business keeps its own
//     sections (GET /v1/explore);
//   - GET /v1/explore/{business}/items/{item}?kind=: an item's page, as
//     Discover's, with our link with the business (connect, as an
//     Explore card's state) and never a chat: ordering is in the link's
//     chat, once linked.
//
// Where the business is (km on the tiles, Nearest) is its own place, as
// its Discover listing gives it (discover.OwnPlaceTx), when the body sends
// no near: the phone never sends where the person holding it is.
//
// Read in the business's own transaction, through the narrow definers
// (taskiem_explore_market_items, taskiem_explore_market_home); an item's
// page through the customer door as a look by the person signed in, once
// Explore may show us the business.

func (s *Server) exploreMarketRoutes(r chi.Router) {
	r.Post("/explore/items", s.exploreItems)
	r.Post("/explore/home", s.exploreHome)
	r.Get("/explore/{business}/items/{item}", s.exploreItem)
}

// exploreMarketLimit shares the market's pace (30 a minute) per business.
func (s *Server) exploreMarketLimit(w http.ResponseWriter, r *http.Request) bool {
	if !s.limiter("explore-market:"+principalFrom(r.Context()).TenantID.String(), 2*time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "You are searching too fast. Wait a moment and try again.")
		return false
	}
	return true
}

// marketQueryOf checks a market request (POST /v1/discover/items' body)
// and makes it a query; the words of a refusal, else "".
func marketQueryOf(req marketRequest) (discover.MarketQuery, string) {
	in := discover.MarketQuery{Kind: strings.TrimSpace(req.Kind), Words: strings.TrimSpace(req.Words), Category: strings.TrimSpace(req.Category),
		Area: strings.TrimSpace(req.Area), DeliversTo: strings.TrimSpace(req.DeliversTo), Sort: strings.TrimSpace(req.Sort), Near: req.Near,
		OpenNow: req.OpenNow, MinKobo: req.MinKobo, MaxKobo: req.MaxKobo, Offset: req.Offset}
	if in.Kind != "" && in.Kind != discover.KindProduct && in.Kind != discover.KindService {
		return in, "kind is product or service."
	}
	if utf8.RuneCountInString(in.Words) > 100 || utf8.RuneCountInString(in.Area) > 80 || utf8.RuneCountInString(in.DeliversTo) > 80 {
		return in, "A search is up to 100 letters, and an area up to 80."
	}
	if in.Category != "" && !links.IsCategory(in.Category) {
		return in, "That is not one of Discover's categories."
	}
	if !okNear(in.Near) {
		return in, badNear
	}
	if (in.MinKobo != nil && *in.MinKobo < 0) || (in.MaxKobo != nil && *in.MaxKobo < 0) {
		return in, "min_kobo and max_kobo are whole numbers of kobo, 0 or more."
	}
	switch in.Sort {
	case "":
		if in.Near != nil {
			in.Sort = discover.SortNearest
		}
	case discover.SortNearest, discover.SortPriceUp, discover.SortPriceDown:
	default:
		return in, "sort is nearest, price_up or price_down."
	}
	if in.Offset < 0 || in.Offset > discover.MaxOffset {
		return in, fmt.Sprintf("offset is from 0 to %d.", discover.MaxOffset)
	}
	return in, ""
}

// exploreItems is POST /v1/explore/items: the market's items for the
// business acting, as POST /v1/discover/items.
func (s *Server) exploreItems(w http.ResponseWriter, r *http.Request) {
	var req marketRequest
	if err := decodeMaybeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	in, bad := marketQueryOf(req)
	if bad != "" {
		writeErr(w, http.StatusBadRequest, bad)
		return
	}
	if !s.exploreMarketLimit(w, r) {
		return
	}
	var items []discover.MarketEntry
	var more bool
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		// Our own place, when the body gives none: km and Nearest from
		// it; the order asked (none: the best matches) stays.
		if in.Near == nil {
			if in.Near, err = discover.OwnPlaceTx(r.Context(), tx, principalFrom(r.Context()).TenantID); err != nil {
				return err
			}
		}
		items, more, err = discover.ExploreMarket(r.Context(), tx, in, time.Now())
		return err
	})
	if err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "more": more})
}

// exploreHome is POST /v1/explore/home {area, near}: Find a business's
// first rows, Supplies and Services for your business.
func (s *Server) exploreHome(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Area string             `json:"area"`
		Near *discover.Location `json:"near"`
	}
	if err := decodeMaybeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	area := strings.TrimSpace(in.Area)
	if utf8.RuneCountInString(area) > 80 {
		writeErr(w, http.StatusBadRequest, "An area is up to 80 letters.")
		return
	}
	if !okNear(in.Near) {
		writeErr(w, http.StatusBadRequest, badNear)
		return
	}
	if !s.exploreMarketLimit(w, r) {
		return
	}
	var home discover.Home
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if in.Near == nil {
			if in.Near, err = discover.OwnPlaceTx(r.Context(), tx, principalFrom(r.Context()).TenantID); err != nil {
				return err
			}
		}
		home, err = discover.ExploreHomeOf(r.Context(), tx, area, in.Near, time.Now())
		return err
	})
	if err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, home)
}

// exploreItemPage is an item's page in Find a business: Discover's, with
// our link with the business as an Explore card says it (none, requested,
// active, asked_us, …), and never a chat.
type exploreItemPage struct {
	discoverItemPage
	Connect string `json:"connect"`
	// Connected: we buy from them at our own prices. TakesOrders: their shop
	// takes orders of ours now, connected or not.
	Connected   bool `json:"connected"`
	TakesOrders bool `json:"takes_orders"`
}

// exploreItem is GET /v1/explore/{business}/items/{item}?kind=: an item's
// page for the business acting, once Explore may show it the business
// (findable or linked with us; never ourselves, a suspended page or one
// reported), read as a look by the person signed in.
func (s *Server) exploreItem(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		writeErr(w, http.StatusForbidden, "This is for a person signed in to their own account.")
		return
	}
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil {
		s.fail(w, r, linkErr(links.ErrNotFound))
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
	var out exploreItemPage
	err = s.tx(r, func(tx pgx.Tx) error {
		cards, err := links.ExploreKnownTx(r.Context(), tx, []uuid.UUID{business})
		if err != nil {
			return err
		}
		if len(cards) == 0 {
			return links.ErrNotFound
		}
		out.Connect, out.Connected, out.TakesOrders = cards[0].State, cards[0].State == links.Active, cards[0].TakesOrders
		return nil
	})
	if err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	out.discoverItemPage, err = s.itemPage(r.Context(), person, business, id, kind)
	if err != nil {
		s.discoverLookFail(w, r, err, noSuchItem)
		return
	}
	// Ordering is in the link's chat: never a person's own chat here.
	out.Business.Chat = nil
	if out.More == nil {
		out.More = []discover.MarketEntry{}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/discover"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Explore (migration 00401): finding a business by browsing. The page lists
// businesses that chose to be found, with their logo and photos; asking one
// to link is the same request as from a search (POST /v1/links). Nothing is
// served for a business that is not findable (unless we are linked with it),
// for a photo that does not exist or was refused, or for ourselves: the same
// 404 for each.

func (s *Server) exploreRoutes(r chi.Router) {
	r.Get("/explore", s.explore)
	r.Get("/explore/areas", s.exploreAreas)
	r.Get("/explore/{business}", s.exploreProfile)
	r.With(s.need(PermTableEdit)).Post("/explore/{business}/shop", s.openShop)
	r.Get("/explore/{business}/logo", s.exploreLogo)
	r.Get("/explore/{business}/photos/{photo}", s.explorePhoto)
}

// explorePage is how many businesses a section of the page lists at once.
const explorePage = 12

type exploreOut struct {
	// Results are what a search found; Near and Fresh are the page's two
	// sections when nothing is typed, each with whether another page waits
	// (section=near or section=new, with offset, gives it).
	Results  []links.ExploreCard `json:"results"`
	Near     []links.ExploreCard `json:"near"`
	NearMore bool                `json:"near_more"`
	Fresh    []links.ExploreCard `json:"fresh"`
	More     bool                `json:"more"`
	// Delivery lists the businesses that deliver for others (riders, docs/
	// spec/chat-riders.md), those covering our area first (section=delivery).
	Delivery     []links.ExploreCard `json:"delivery"`
	DeliveryMore bool                `json:"delivery_more"`
	// The sections of migration 00427 (docs/spec/mobile-app-explore-and-
	// offline.md §2.1): Featured (at most six, no paging), Trusted on
	// Taskiem, Popular (each card with its rounded count of links), and the
	// categories with their counts; section=category&category=<key> lists
	// one category's businesses in InCategory.
	Featured []links.ExploreCard `json:"featured"`
	// Across is Across Nigeria, in Near you's place when no business in our
	// area can be shown, or our area is not set (section=across pages it).
	Across []links.ExploreCard `json:"across"`
	// Known answers section=known&ids=…: the businesses remembered in
	// Recently viewed, as they are now, those that may still be shown.
	Known        []links.ExploreCard `json:"known,omitempty"`
	AcrossMore   bool                `json:"across_more"`
	Trusted      []links.ExploreCard `json:"trusted"`
	TrustedMore  bool                `json:"trusted_more"`
	Popular      []links.ExploreCard `json:"popular"`
	PopularMore  bool                `json:"popular_more"`
	Categories   []links.Category    `json:"categories"`
	InCategory   []links.ExploreCard `json:"in_category"`
	CategoryMore bool                `json:"category_more"`
	Blind        *blindOffer         `json:"blind,omitempty"`
	// Area is the area Near you and Delivery looked in ("Near you ·
	// Yaba"): the one asked for (area=), else our own; "" with Anywhere
	// (anywhere=true: Near you lists findable businesses from anywhere).
	Area     string `json:"area,omitempty"`
	Anywhere bool   `json:"anywhere,omitempty"`
	// OwnArea is our own area, whatever was looked in: the picker's "Near
	// my business".
	OwnArea string `json:"own_area,omitempty"`
}

// maxAreaWords is the longest area name Explore looks in.
const maxAreaWords = 80

// exploreWhere is where the page looks: area=<name> or anywhere=true;
// with neither, our own area.
func exploreWhere(r *http.Request) (links.Where, error) {
	if r.URL.Query().Get("anywhere") == "true" {
		return links.Where{Anywhere: true}, nil
	}
	area := strings.TrimSpace(r.URL.Query().Get("area"))
	if len([]rune(area)) > maxAreaWords {
		return links.Where{}, fmt.Errorf("%w: area is too long", links.ErrInvalid)
	}
	return links.Where{Area: area}, nil
}

// exploreAreas is GET /v1/explore/areas: the areas findable businesses
// are in, with how many each, the busiest first (the picker's Busy areas).
func (s *Server) exploreAreas(w http.ResponseWriter, r *http.Request) {
	var out struct {
		Areas []links.AreaCount `json:"areas"`
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Areas, err = links.ExploreAreasTx(r.Context(), tx)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// section lists one page of a browse section: one more than a page, to tell
// whether there is another.
func (s *Server) exploreSection(r *http.Request, tx pgx.Tx, section string, where links.Where, offset int) ([]links.ExploreCard, bool, error) {
	cards, err := links.ExploreTx(r.Context(), tx, section, "", where, explorePage+1, offset)
	if err != nil {
		return nil, false, err
	}
	if len(cards) > explorePage {
		return cards[:explorePage], true, nil
	}
	return cards, false, nil
}

// moreSection is exploreSection for the sections of migration 00427.
func (s *Server) moreSection(r *http.Request, tx pgx.Tx, section string, categories []string, offset int) ([]links.ExploreCard, bool, error) {
	cards, err := links.ExploreMoreTx(r.Context(), tx, section, categories, explorePage+1, offset)
	if err != nil {
		return nil, false, err
	}
	if len(cards) > explorePage {
		return cards[:explorePage], true, nil
	}
	return cards, false, nil
}

// exploreCategories are section=category's categories: category (one,
// as the apps before Filters send it) and categories (several, comma
// separated), together; at least one, each one of Explore's.
func exploreCategories(r *http.Request) ([]string, error) {
	var out []string
	for _, raw := range append([]string{r.URL.Query().Get("category")}, strings.Split(r.URL.Query().Get("categories"), ",")...) {
		c := strings.TrimSpace(raw)
		if c == "" || slices.Contains(out, c) {
			continue
		}
		if !links.IsCategory(c) {
			return nil, fmt.Errorf("%w: no such category", links.ErrInvalid)
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: no such category", links.ErrInvalid)
	}
	return out, nil
}

func (s *Server) explore(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	out := exploreOut{Results: []links.ExploreCard{}, Near: []links.ExploreCard{}, Fresh: []links.ExploreCard{}, Delivery: []links.ExploreCard{},
		Featured: []links.ExploreCard{}, Across: []links.ExploreCard{}, Trusted: []links.ExploreCard{}, Popular: []links.ExploreCard{}, Categories: []links.Category{}, InCategory: []links.ExploreCard{}}
	// A phone number is never searched: one row that sends a request.
	if links.LooksLikePhone(q) {
		if phone, err := whatsapp.Normalise(q, s.defaultCountry()); err == nil {
			out.Blind = &blindOffer{Kind: "phone", Shown: links.Mask("phone", phone)}
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 || offset > 1000 {
		offset = 0
	}
	section := r.URL.Query().Get("section")
	where, werr := exploreWhere(r)
	if werr != nil {
		s.fail(w, r, linkErr(werr))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		switch {
		case q != "":
			// The search has no area of its own beyond putting ours
			// first: an area asked for puts its businesses first.
			out.Results, err = links.ExploreTx(r.Context(), tx, links.SectionSearch, q, where, 20, 0)
			if where.Area != "" {
				slices.SortStableFunc(out.Results, func(a, b links.ExploreCard) int {
					return boolRank(strings.EqualFold(strings.TrimSpace(b.Area), where.Area)) - boolRank(strings.EqualFold(strings.TrimSpace(a.Area), where.Area))
				})
			}
		case section == links.SectionNew:
			out.Fresh, out.More, err = s.exploreSection(r, tx, links.SectionNew, where, offset)
		case section == links.SectionNear:
			out.Near, out.NearMore, err = s.exploreSection(r, tx, links.SectionNear, where, offset)
		case section == links.SectionDelivery:
			out.Delivery, out.DeliveryMore, err = s.exploreSection(r, tx, links.SectionDelivery, where, offset)
		case section == links.SectionKnown:
			var ids []uuid.UUID
			for _, raw := range strings.Split(r.URL.Query().Get("ids"), ",") {
				if id, perr := uuid.Parse(strings.TrimSpace(raw)); perr == nil && len(ids) < links.MaxKnown {
					ids = append(ids, id)
				}
			}
			out.Known, err = links.ExploreKnownTx(r.Context(), tx, ids)
		case section == links.SectionAcross:
			out.Across, out.AcrossMore, err = s.moreSection(r, tx, links.SectionAcross, nil, offset)
		case section == links.SectionTrusted:
			out.Trusted, out.TrustedMore, err = s.moreSection(r, tx, links.SectionTrusted, nil, offset)
		case section == links.SectionPopular:
			out.Popular, out.PopularMore, err = s.moreSection(r, tx, links.SectionPopular, nil, offset)
		case section == links.SectionFeatured:
			out.Featured, err = links.ExploreMoreTx(r.Context(), tx, links.SectionFeatured, nil, 6, 0)
		case section == links.SectionCategory:
			cats, cerr := exploreCategories(r)
			if cerr != nil {
				return cerr
			}
			out.InCategory, out.CategoryMore, err = s.moreSection(r, tx, links.SectionCategory, cats, offset)
		default:
			if out.OwnArea, err = links.OwnAreaTx(r.Context(), tx, principalFrom(r.Context()).TenantID); err != nil {
				return err
			}
			out.Area, out.Anywhere = out.OwnArea, where.Anywhere
			if where.Anywhere {
				out.Area = ""
			} else if where.Area != "" {
				out.Area = where.Area
			}
			if out.Near, out.NearMore, err = s.exploreSection(r, tx, links.SectionNear, where, 0); err != nil {
				return err
			}
			if out.Delivery, out.DeliveryMore, err = s.exploreSection(r, tx, links.SectionDelivery, where, 0); err != nil {
				return err
			}
			if out.Fresh, out.More, err = s.exploreSection(r, tx, links.SectionNew, where, 0); err != nil {
				return err
			}
			// Across Nigeria stands in for an empty Near you in our own
			// area only: an area asked for that has none says so.
			if len(out.Near) == 0 && where == (links.Where{}) {
				if out.Across, out.AcrossMore, err = s.moreSection(r, tx, links.SectionAcross, nil, 0); err != nil {
					return err
				}
			}
			if out.Featured, err = links.ExploreMoreTx(r.Context(), tx, links.SectionFeatured, nil, 6, 0); err != nil {
				return err
			}
			if out.Trusted, out.TrustedMore, err = s.moreSection(r, tx, links.SectionTrusted, nil, 0); err != nil {
				return err
			}
			if out.Popular, out.PopularMore, err = s.moreSection(r, tx, links.SectionPopular, nil, 0); err != nil {
				return err
			}
			out.Categories, err = links.ExploreCategoriesTx(r.Context(), tx)
		}
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// exploreProfileOut is one business's page in Find a business: its card,
// as Explore's sections give it (our link with it included), and what its
// Discover listing shows the public, when it has one that may be shown
// now. Each of the listing's fields is left out when the listing is not
// there or does not have it: the page then leaves that row out.
type exploreProfileOut struct {
	Card links.ExploreCard `json:"card"`
	// Listed says its Discover listing may be shown now: the fields below
	// come from it, and a report on it reaches Taskiem's moderators (POST
	// /v1/discover/{business}/report).
	Listed bool `json:"listed,omitempty"`
	// Their shop and Book, as Discover offers them.
	HasShop bool `json:"has_shop,omitempty"`
	HasBook bool `json:"has_book,omitempty"`
	// Shop is its published storefront's address.
	Shop string `json:"shop,omitempty"`
	// Hours, whether they have it open now and the line under its name
	// ("Open now, closes at 18:00"), only for a business that keeps hours.
	Hours   *storefront.Hours `json:"hours,omitempty"`
	OpenNow *bool             `json:"open_now,omitempty"`
	Line    string            `json:"line,omitempty"`
	Address string            `json:"address,omitempty"`
	MapLink string            `json:"map_link,omitempty"`
}

// exploreProfile is GET /v1/explore/{business}: a business's page in Find
// a business. Only a business Explore may show us (findable, or linked
// with us; never ourselves, a suspended page or one reported and not yet
// looked at), else the same 404 as its logo. Beyond its card, only what
// its Discover listing already shows the public, read through Discover's
// own narrow definer: nothing of a business that turned Discover off, or
// whose listing may not be shown.
func (s *Server) exploreProfile(w http.ResponseWriter, r *http.Request) {
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var out exploreProfileOut
	err = s.tx(r, func(tx pgx.Tx) error {
		cards, err := links.ExploreKnownTx(r.Context(), tx, []uuid.UUID{business})
		if err != nil {
			return err
		}
		if len(cards) == 0 {
			return links.ErrNotFound
		}
		out.Card = cards[0]
		p, err := discover.ProfileOf(r.Context(), tx, business, time.Now())
		if errors.Is(err, discover.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Listed, out.HasShop, out.HasBook, out.Shop = true, p.HasShop, p.HasBook, p.Shop
		out.Address, out.MapLink = p.Address, p.MapLink
		if p.Line != "" {
			hours, open := p.Hours, p.OpenNow
			out.Hours, out.OpenNow, out.Line = &hours, &open, p.Line
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) exploreLogo(w http.ResponseWriter, r *http.Request) {
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil || s.Media == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var urls map[string]string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		urls, err = links.ExploreLogoURLsTx(r.Context(), tx, business)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	s.sendBusinessImage(w, r, business, urls)
}

func (s *Server) explorePhoto(w http.ResponseWriter, r *http.Request) {
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	n, nerr := strconv.Atoi(chi.URLParam(r, "photo"))
	if err != nil || nerr != nil || n < 0 || n > 7 || s.Media == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var urls map[string]string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		urls, _, err = links.PhotoURLsTx(r.Context(), tx, business, n)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	s.sendBusinessImage(w, r, business, urls)
}

// sendBusinessImage fetches one of a business's stored images with its own
// storage connection (media.FetchPublic checks the address is under its
// project) and sends it, in the size asked for or the nearest.
func (s *Server) sendBusinessImage(w http.ResponseWriter, r *http.Request, business uuid.UUID, urls map[string]string) {
	src := urls[r.URL.Query().Get("size")]
	for _, k := range []string{"320", "800", "2000"} {
		if src == "" {
			src = urls[k]
		}
	}
	data, ctype, err := s.Media.FetchPublic(r.Context(), business, src)
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", pictureCache(r))
	_, _ = w.Write(data) //nolint:gosec // a JPEG or PNG by its bytes (FetchPublic), sent as that type with nosniff
}

// keptLong is how long a picture or file whose address names its version
// may be kept (docs/spec/mobile-app-explore-and-offline.md K-S4): the 30
// days a phone keeps what it read. A changed picture has another version,
// so another address; an attachment never changes.
const keptLong = "private, max-age=2592000, immutable"

// pictureCache is keptLong for a picture asked for by its version (the
// card's v), an hour for one asked for without.
func pictureCache(r *http.Request) string {
	if r.URL.Query().Get("v") != "" {
		return keptLong
	}
	return "private, max-age=3600"
}

// exploreScoresEvery is how often Explore's scores (whether each findable
// business is Trusted, its count of links) are worked out again
// (migration 00430): the sections read them instead of working them out
// for every business on every opening.
const exploreScoresEvery = 10 * time.Minute

// RescoreExplore works Explore's scores out again now, answering how many
// businesses were scored.
func (s *Server) RescoreExplore(ctx context.Context) (int, error) {
	var n int
	err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_link_explore_rescore()`).Scan(&n)
	return n, err
}

// runExploreScores keeps Explore's scores up to date: at once, then every
// exploreScoresEvery.
func (s *Server) runExploreScores(ctx context.Context) {
	tick := time.NewTicker(exploreScoresEvery)
	defer tick.Stop()
	s.jobBegan(ctx, jobwatch.ExploreScores)
	for {
		_, err := s.RescoreExplore(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("explore: scores", "err", err)
		}
		s.jobBeat(ctx, jobwatch.ExploreScores, err)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// boolRank is 1 for true, for ordering.
func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

package api

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// A customer's delivery address and the business's delivery areas
// (docs/spec/understanding.md, phase 2). The address is read by the
// understanding engine (its street, area, local government and state, from
// Nigeria's own list); the delivery area is the one of the business's
// whose name says that place ("Lekki/Ajah" for Lekki Phase 1, "VI" for
// Victoria Island), and its fee is the order's delivery fee. The area staff
// gave that place before comes first: when staff pick the area for an
// address read to a place, that place's words are kept for it
// (order_words, as "zone <place>"), so the next address there is given
// it. Two areas that fit as well: neither is picked.

// zoneParts are the words between the places a delivery area's name
// names ("Lekki / Ajah", "Ikeja & environs").
var zoneParts = regexp.MustCompile(`(?i)\s*(?:/|,|&|\+|\band\b|\s-\s|\(|\))\s*`)

// zoneMoney is a fee written in a delivery area's name ("Within Ikeja
// (₦1,500)"): no place.
var zoneMoney = regexp.MustCompile(`(?i)(?:₦|\bngn|\bn)\s*\d[\d,.]*k?\b|\b\d{1,3}(?:,\d{3})+(?:\.\d+)?\b|\b\d+(?:\.\d+)?k\b`)

// roadNamed says a delivery area is named for a road ("Airport Road").
var roadNamed = regexp.MustCompile(`(?i)\b(?:road|rd|street|st|avenue|ave|way|close|crescent|expressway|highway|lane|drive)$`)

// zonePlace is one place a delivery area's name names.
type zonePlace struct {
	written string // as written, folded
	area    string // the list's name, folded ("victoria island" for "VI")
	state   string // the list's state, when one
	lga     bool   // the place is a local government by name ("Ikeja")
	road    bool   // named for a road ("Airport Road"): matched by the street
	// outside: the name says the places not in this one ("Outside Lagos",
	// "Rest of Abuja"): it fits only an address known to be elsewhere.
	outside bool
	// city: the place is a city ("Ibadan", "Abuja"): it fits the
	// addresses in its local governments (Ibadan North, Ibadan South-West)
	// or its own, or, whole, all its state's (Kano, Enugu; Abuja the FCT).
	city      bool
	cityLGA   string // the city's own local government, folded, or ""
	cityWhole bool
}

// zoneOutside are the words before a place that say the places not in it
// ("Outside Lagos", "Beyond Ikeja", "Other parts of Abuja").
var zoneOutside = regexp.MustCompile(`(?i)^(?:outside(?:\s+of)?|beyond|except|other\s+parts\s+of|other\s+part\s+of|rest\s+of(?:\s+the)?)\s+`)

// zonePlaceCache keeps each delivery area's places by its name: read once,
// not for every address.
var (
	zonePlaceCache sync.Map // name → []zonePlace
	zonePlaceCount atomic.Int64
)

// zonePlaces are the places a delivery area's name names, as written and
// by the list's names.
func zonePlaces(name string) []zonePlace {
	if v, ok := zonePlaceCache.Load(name); ok {
		return v.([]zonePlace)
	}
	var out []zonePlace
	for _, part := range zoneParts.Split(zoneMoney.ReplaceAllString(name, " "), -1) {
		part = strings.Trim(strings.TrimSpace(part), "()[]:;.-")
		if part == "" || !strings.ContainsFunc(part, func(r rune) bool { return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' }) {
			continue
		}
		zp := zonePlace{}
		if m := zoneOutside.FindString(part); m != "" && len(m) < len(part) {
			zp.outside, part = true, part[len(m):]
		}
		zp.written, zp.road = foldWords(part), roadNamed.MatchString(part)
		if ad, ok := understanding.ReadAddressCued(part); ok {
			zp.state = ad.State
			if ad.Area != "" && !zp.road {
				zp.area = foldWords(ad.Area)
				zp.lga = ad.LGA != "" && strings.EqualFold(ad.LGA, ad.Area)
				if st, lga, whole, ok := understanding.City(ad.Area); ok && st == ad.State {
					zp.city, zp.cityLGA, zp.cityWhole = true, foldWords(lga), whole
				}
			}
		}
		out = append(out, zp)
	}
	if zonePlaceCount.Add(1) > 5000 {
		// Many businesses' names kept: start again.
		zonePlaceCache.Clear()
		zonePlaceCount.Store(0)
	}
	zonePlaceCache.Store(name, out)
	return out
}

func foldWords(s string) string { return strings.Join(strings.Fields(lang.Fold(s)), " ") }

// zoneKey is a place's words as kept for its delivery area.
func zoneKey(place string) string {
	if place == "" {
		return ""
	}
	return "zone " + foldWords(place)
}

// zoneForAddress is the business's delivery area an address is in, or
// none: the area staff gave its place before, else the one whose name
// says its place (or its local government, by that government's name).
// The address is read as one, so a place written in lower case ("ikeja")
// is read.
func zoneForAddress(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, address string, zones []storefront.Zone) (storefront.Zone, bool, error) {
	ad, ok := understanding.ReadAddressCued(address)
	if !ok || len(zones) == 0 {
		return storefront.Zone{}, false, nil
	}
	// The area staff gave this place before: it says more than the names
	// ("Lekki" in two areas' names, or in a wrong one).
	if ad.Area != "" {
		var name string
		err := tx.QueryRow(ctx, `SELECT item_id FROM order_words WHERE tenant_id = $1 AND words = $2`, tenant, zoneKey(ad.Area)).Scan(&name)
		if err == nil {
			for _, z := range zones {
				if z.Name == name {
					return z, true, nil
				}
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return storefront.Zone{}, false, err
		}
	}
	z, ok := zoneByPlace(ad, zones)
	return z, ok, nil
}

// How well a delivery area's place fits an address's, best first.
const (
	fitNone = iota
	fitOutside
	fitState
	fitCity
	fitLGA
	fitWithin
	fitExact
)

// zoneByPlace is the one delivery area whose name says the address's
// place best: its area by name, as written or by the list's name; an
// area within one the name says ("Lekki" for Lekki Phase 1); a road the
// name says, on the address's street; its local government, when the
// name is that government's; a city the name says, for the city's local
// governments; its state; last, an area named for the places outside
// one ("Outside Lagos"), for an address known not to be in it. Two areas
// that fit as well: none (staff choose).
func zoneByPlace(ad understanding.Address, zones []storefront.Zone) (storefront.Zone, bool) {
	// The business's own state, from its areas' names: a road's name is
	// matched only there.
	states := map[string]int{}
	for _, z := range zones {
		for _, p := range zonePlaces(z.Name) {
			if p.state != "" && !p.road {
				states[p.state]++
			}
		}
	}
	home, most := "", 0
	for s, n := range states {
		if n > most || n == most && s < home {
			home, most = s, n
		}
	}
	best, fits := fitNone, []storefront.Zone(nil)
	for _, z := range zones {
		fit := fitNone
		for _, p := range zonePlaces(z.Name) {
			fit = max(fit, placeFit(p, ad, home))
		}
		switch {
		case fit == fitNone || fit < best:
		case fit > best:
			best, fits = fit, []storefront.Zone{z}
		default:
			fits = append(fits, z)
		}
	}
	if len(fits) == 1 {
		return fits[0], true
	}
	return storefront.Zone{}, false
}

// placeFit is how well one place of a delivery area's name fits an
// address.
func placeFit(p zonePlace, ad understanding.Address, home string) int {
	if p.outside {
		in := p
		in.outside = false
		// Known to be elsewhere: its area read, for a place named by its
		// area; its state, for a state.
		known := p.area != "" && ad.Area != "" || p.area == "" && p.state != "" && ad.State != ""
		if known && !p.road && placeFit(in, ad, home) == fitNone {
			return fitOutside
		}
		return fitNone
	}
	if p.state != "" && ad.State != "" && p.state != ad.State && !p.road {
		return fitNone
	}
	area, written, street := foldWords(ad.Area), foldWords(ad.AreaText), " "+foldWords(ad.Street)+" "
	lga := foldWords(ad.LGA)
	switch {
	case p.road:
		if ad.Street != "" && strings.Contains(street, " "+p.written+" ") && (home == "" || ad.State == "" || ad.State == home) {
			return fitWithin
		}
	case area != "" && (p.area == area || p.written == area) || written != "" && p.written == written:
		return fitExact
	case area != "" && (p.area != "" && strings.HasPrefix(area, p.area+" ") || strings.HasPrefix(area, p.written+" ")):
		return fitWithin
	case p.lga && lga != "" && p.area == lga:
		return fitLGA
	case p.city && ad.State != "" && ad.State == p.state &&
		(p.cityWhole || lga != "" && (lga == p.area || strings.HasPrefix(lga, p.area+" ") || lga == p.cityLGA)):
		return fitCity
	case p.area == "" && p.state != "" && p.state == ad.State:
		return fitState
	}
	return fitNone
}

// isZone reports whether name is one of the business's delivery areas.
func isZone(name string, zones []storefront.Zone) bool {
	for _, z := range zones {
		if z.Name == name {
			return true
		}
	}
	return false
}

// learnZone keeps the delivery area staff gave an address's place: one
// of the business's areas, for a place the list read by its own name (not
// one misspelt or short: "Surelere" may be read wrong).
func learnZone(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, address, zone, by string, zones []storefront.Zone) error {
	ad, ok := understanding.ReadAddressCued(address)
	if !ok || ad.Area == "" || ad.AreaText != "" || zone == "" || !isZone(zone, zones) {
		return nil
	}
	return keepOrderWords(ctx, tx, tenant, zoneKey(ad.Area), zone, by)
}

// Who set a draft's delivery area (draftBody.ZoneBy).
const (
	zoneByReader = "reader" // picked from the address, when the draft was made
	zoneByStaff  = "staff"  // chosen by staff, or its fee set by them
)

// draftZoneChange follows a change of a draft's address or delivery area
// (made already, from was before): an area staff pick is learnt for the
// address's place, and kept as theirs; an address changed under an area
// the reader picked (not staff) is given its own area and fee, or none.
// An area staff chose, or whose fee they set, is never changed or
// cleared here.
func draftZoneChange(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b *draftBody, from draftBody, c draftChange, by string) error {
	if c.Op != "details" {
		return nil
	}
	// A fee sent as it was (the address saved with the fee beside it) is
	// no fee staff set.
	feeSet := c.DeliveryKobo != nil && *c.DeliveryKobo != from.DeliveryKobo
	if c.Zone != nil || feeSet {
		b.ZoneBy = zoneByStaff
	}
	// Any fee sent for an address waiting for one is staff's answer: 0 too.
	if c.Zone != nil || c.DeliveryKobo != nil && (feeSet || from.FeeAsk) {
		b.FeeAsk = false
	}
	picked := c.Zone != nil && b.Zone != "" && b.Zone != from.Zone
	moved := c.Address != nil && b.Address != from.Address && c.Zone == nil && b.Fulfilment != "pickup"
	if !picked && !moved {
		return nil
	}
	zones, err := storefront.Zones(ctx, tx, tenant)
	if err != nil {
		return err
	}
	if picked {
		return learnZone(ctx, tx, tenant, b.Address, b.Zone, by, zones)
	}
	switch from.ZoneBy {
	case zoneByStaff:
		return nil
	case zoneByReader:
	default:
		// A draft from before who set its area was kept: picked by the
		// reader when it is no area and no fee, or the area the old
		// address gives, at its fee.
		if from.Zone == "" && from.DeliveryKobo != 0 {
			return nil
		}
		if from.Zone != "" {
			z, ok, err := zoneForAddress(ctx, tx, tenant, from.Address, zones)
			if err != nil {
				return err
			}
			if !ok || z.Name != from.Zone || z.FeeKobo != from.DeliveryKobo {
				return nil
			}
		}
	}
	z, ok, err := zoneForAddress(ctx, tx, tenant, b.Address, zones)
	if err != nil {
		return err
	}
	b.Zone, b.DeliveryKobo, b.ZoneBy = z.Name, z.FeeKobo, zoneByReader
	b.FeeAsk = !ok && len(zones) > 0 && b.Address != "" && c.DeliveryKobo == nil
	if !ok {
		b.Zone, b.DeliveryKobo = "", 0
	}
	if feeSet {
		// A fee staff set with the new address: theirs.
		b.DeliveryKobo, b.ZoneBy = *c.DeliveryKobo, zoneByStaff
	}
	return nil
}

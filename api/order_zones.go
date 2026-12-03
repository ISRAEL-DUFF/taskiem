package api

import (
	"context"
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
}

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
		zp := zonePlace{written: foldWords(part), road: roadNamed.MatchString(part)}
		if ad, ok := understanding.ReadAddress(part); ok {
			zp.state = ad.State
			if ad.Area != "" && !zp.road {
				zp.area = foldWords(ad.Area)
				zp.lga = ad.LGA != "" && strings.EqualFold(ad.LGA, ad.Area)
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
func zoneForAddress(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, address string, zones []storefront.Zone) (storefront.Zone, bool, error) {
	ad, ok := understanding.ReadAddress(address)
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
		} else if err != pgx.ErrNoRows {
			return storefront.Zone{}, false, err
		}
	}
	z, ok := zoneByPlace(ad, zones)
	return z, ok, nil
}

// How well a delivery area's place fits an address's, best first.
const (
	fitNone = iota
	fitState
	fitLGA
	fitWithin
	fitExact
)

// zoneByPlace is the one delivery area whose name says the address's
// place best: its area by name, as written or by the list's name; an
// area within one the name says ("Lekki" for Lekki Phase 1); a road the
// name says, on the address's street; its local government, when the
// name is that government's; its state. Two areas that fit as well:
// none (staff choose).
func zoneByPlace(ad understanding.Address, zones []storefront.Zone) (storefront.Zone, bool) {
	area, written, street := foldWords(ad.Area), foldWords(ad.AreaText), " "+foldWords(ad.Street)+" "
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
			if p.state != "" && ad.State != "" && p.state != ad.State && !p.road {
				continue
			}
			f := fitNone
			switch {
			case p.road:
				if ad.Street != "" && strings.Contains(street, " "+p.written+" ") && (home == "" || ad.State == "" || ad.State == home) {
					f = fitWithin
				}
			case area != "" && (p.area == area || p.written == area) || written != "" && p.written == written:
				f = fitExact
			case area != "" && (p.area != "" && strings.HasPrefix(area, p.area+" ") || strings.HasPrefix(area, p.written+" ")):
				f = fitWithin
			case p.lga && ad.LGA != "" && p.area == foldWords(ad.LGA):
				f = fitLGA
			case p.area == "" && p.state != "" && p.state == ad.State:
				f = fitState
			}
			fit = max(fit, f)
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
	ad, ok := understanding.ReadAddress(address)
	if !ok || ad.Area == "" || ad.AreaText != "" || zone == "" || !isZone(zone, zones) {
		return nil
	}
	return keepOrderWords(ctx, tx, tenant, zoneKey(ad.Area), zone, by)
}

// draftZoneChange follows a change of a draft's address or delivery area
// (made already, from was before): an area staff pick is learnt for the
// address's place; an address changed under an area the reader picked
// (not staff) is given its own area and fee, or none.
func draftZoneChange(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b *draftBody, from draftBody, c draftChange, by string) error {
	if c.Op != "details" {
		return nil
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
	// Picked by the reader: no area and no fee, or the area the old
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
	z, ok, err := zoneForAddress(ctx, tx, tenant, b.Address, zones)
	if err != nil {
		return err
	}
	b.Zone, b.DeliveryKobo = z.Name, z.FeeKobo
	if !ok {
		b.Zone, b.DeliveryKobo = "", 0
	}
	if c.DeliveryKobo != nil {
		b.DeliveryKobo = *c.DeliveryKobo
	}
	return nil
}

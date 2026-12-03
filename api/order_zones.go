package api

import (
	"context"
	"regexp"
	"strings"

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
// Victoria Island), and its fee is the order's delivery fee. Two areas
// that fit as well: neither is picked. When staff pick the area for an
// address read to a place, that place's words are kept for it
// (order_words, as "zone <place>"), so the next address there is given it.

// zoneParts are the words between the places a delivery area's name
// names ("Lekki / Ajah", "Ikeja & environs").
var zoneParts = regexp.MustCompile(`(?i)\s*(?:/|,|&|\+|\band\b|\s-\s|\()\s*`)

// zonePlaces are the places a delivery area's name names, by the list's
// names and as written, folded.
func zonePlaces(name string) []string {
	var out []string
	for _, part := range zoneParts.Split(name, -1) {
		part = strings.Trim(strings.TrimSpace(part), ")")
		if part == "" {
			continue
		}
		out = append(out, foldWords(part))
		if ad, ok := understanding.ReadAddress(part); ok && ad.Area != "" {
			out = append(out, foldWords(ad.Area))
			if ad.LGA != "" {
				out = append(out, foldWords(ad.LGA))
			}
		}
	}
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
// none: by the place the address names, its local government, then the
// area staff gave that place before.
func zoneForAddress(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, address string, zones []storefront.Zone) (storefront.Zone, bool, error) {
	ad, ok := understanding.ReadAddress(address)
	if !ok || len(zones) == 0 {
		return storefront.Zone{}, false, nil
	}
	if z, ok, done := zoneByPlace(ad, zones); done {
		return z, ok, nil
	}
	// The area staff gave this place before.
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
	return storefront.Zone{}, false, nil
}

// zoneByPlace is the one delivery area whose name says the address's
// place, its words as written, or its local government, tried in that
// order; done when a place fits one area, or more than one (then none is
// picked: staff choose).
func zoneByPlace(ad understanding.Address, zones []storefront.Zone) (z storefront.Zone, ok, done bool) {
	for _, place := range []string{ad.Area, ad.AreaText, ad.LGA} {
		if place == "" {
			continue
		}
		key := foldWords(place)
		var found []storefront.Zone
		for _, z := range zones {
			for _, p := range zonePlaces(z.Name) {
				// "Lekki" says Lekki Phase 1 too.
				if p == key || strings.HasPrefix(key, p+" ") {
					found = append(found, z)
					break
				}
			}
		}
		switch len(found) {
		case 0:
		case 1:
			return found[0], true, true
		default:
			return storefront.Zone{}, false, true
		}
	}
	return storefront.Zone{}, false, false
}

// learnZone keeps the delivery area staff gave an address's place.
func learnZone(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, address, zone, by string) error {
	ad, ok := understanding.ReadAddress(address)
	if !ok || ad.Area == "" || zone == "" {
		return nil
	}
	return keepOrderWords(ctx, tx, tenant, zoneKey(ad.Area), zone, by)
}

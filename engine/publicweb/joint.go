package publicweb

import (
	"net/url"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// One order across the shop and its Food and Shop fronts (shopping plan
// P6c, decision 2): where the home page's order form takes a basket of
// every row, a Food or Shop front's items go in that one bag and are
// checked out together, under the shop's pickup, delivery and payment.
// A front's item is keyed "<front>:<id>" (storefront.Line.Key), as two
// lists may share ids; the order's line keeps its front apart
// (storefront.Line.Front) and the order engine prices it from that
// front's list.

// homeOrder is the path of the home page's order form.
const homeOrder = "/a/order"

// jointFronts are the fronts whose items go in the shop's one order: the
// Food and Shop fronts that sell from a bag, while the home page's order
// form is open and takes a basket of every row.
func jointFronts(p StorefrontPage) []storefront.PublicFront {
	return p.Model.JointFronts()
}

// jointFront is a front of the shop's one order by its slug.
func jointFront(p StorefrontPage, slug string) (storefront.PublicFront, bool) {
	for _, f := range jointFronts(p) {
		if f.Slug == slug {
			return f, true
		}
	}
	return storefront.PublicFront{}, false
}

// jointKey is a front's item's key in the shop's bag.
func jointKey(front, id string) string {
	return storefront.Line{Front: front, ID: id}.Key()
}

// jointItems are the fronts' items as the shop's order form offers them:
// keyed by their front, after the shop's own.
func jointItems(p StorefrontPage, fronts []storefront.PublicFront) []storefront.Item {
	var out []storefront.Item
	for _, f := range fronts {
		for _, it := range p.Lists[f.ListTable()] {
			it.ID = jointKey(f.Slug, it.ID)
			// Its sizes are the front's rows too: a line names one
			// ("shoes:11"), never the shop's own row of that id.
			if len(it.Sizes) > 0 {
				sizes := make([]storefront.Size, len(it.Sizes))
				for i, z := range it.Sizes {
					z.ID = jointKey(f.Slug, z.ID)
					sizes[i] = z
				}
				it.Sizes = sizes
			}
			out = append(out, it)
		}
	}
	return out
}

// withJoint is the shop's items with its fronts' after them.
func withJoint(p StorefrontPage, fronts []storefront.PublicFront) []storefront.Item {
	if len(fronts) == 0 {
		return p.Items
	}
	return slices.Concat(p.Items, jointItems(p, fronts))
}

// splitJoint gives each line of a front's item its front and its own id.
func splitJoint(basket []storefront.Line, fronts []storefront.PublicFront) {
	for i, l := range basket {
		slug, id, ok := strings.Cut(l.ID, storefront.FrontSep)
		if !ok {
			continue
		}
		for _, f := range fronts {
			if f.Slug == slug {
				basket[i].Front, basket[i].ID = slug, id
			}
		}
	}
}

// jointQuery is a front's bag link's query for the shop's order form:
// its lines' fields keyed by the front.
func jointQuery(front string, q url.Values) url.Values {
	out := url.Values{}
	for k, v := range q {
		if rest, ok := strings.CutPrefix(k, quantityField); ok {
			k = quantityField + jointKey(front, rest)
		} else if rest, ok := strings.CutPrefix(k, "o."); ok {
			k = "o." + jointKey(front, rest)
		} else if rest, ok := strings.CutPrefix(k, noteField); ok {
			// The line's note goes with it (shopping plan P7).
			k = noteField + jointKey(front, rest)
		} else if rest, ok := strings.CutPrefix(k, "z."); ok {
			// A product's size and colour picked without a script: z.<id>.<n>.
			if i := strings.LastIndexByte(rest, '.'); i > 0 {
				k = "z." + jointKey(front, rest[:i]) + rest[i:]
			}
		}
		out[k] = v
	}
	return out
}

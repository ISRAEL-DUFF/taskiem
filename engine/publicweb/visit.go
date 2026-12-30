package publicweb

import (
	"net/url"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A visit (shopping plan F17): one service, or several booked back to
// back from one start. The booking holds the whole visit as one, as a
// service of its own: its length the services' and the buffers between
// them, taken by one customer at a time, keyed by the services' ids
// joined ("1+3"). Its price is theirs together. Another day is another
// booking.

// maxVisit is the most services one visit takes.
const maxVisit = 5

type visit struct {
	Key   string
	Items []storefront.Item
	Svc   storefront.Service
	Name  string
	// PriceKobo is the priced services' prices together; Unpriced is true
	// when one is priced on the day.
	PriceKobo int64
	Unpriced  bool
}

// visitIDs are the services asked for, in order, each once: from the
// form's ticks (service=1&service=3) or a visit's key (service=1+3).
func visitIDs(values []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range values {
		for _, id := range strings.Split(v, storefront.VisitSep) {
			if id = strings.TrimSpace(id); id != "" && !seen[id] && len(out) < maxVisit {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// visitOf is the visit of ids from the services copy; ok is false when
// one cannot be booked.
func visitOf(items []storefront.Item, ids []string) (visit, bool) {
	if len(ids) == 0 {
		return visit{}, false
	}
	var v visit
	var names []string
	for i, id := range ids {
		it, svc, found := findService(items, id)
		if !found {
			return visit{}, false
		}
		v.Items = append(v.Items, it)
		names = append(names, it.Name)
		if it.PriceKobo != nil && *it.PriceKobo > 0 {
			v.PriceKobo += *it.PriceKobo
		} else {
			v.Unpriced = true
		}
		if i == 0 {
			v.Svc = svc
			continue
		}
		// The next service starts when the one before has finished and
		// its buffer passed; the visit keeps the last one's buffer.
		v.Svc.Duration += v.Svc.Buffer + svc.Duration
		v.Svc.Buffer = svc.Buffer
	}
	v.Key = strings.Join(ids, storefront.VisitSep)
	v.Name = names[0]
	if len(ids) > 1 {
		// Several are held as one, by one customer at a time.
		v.Svc.ID, v.Svc.Capacity = v.Key, 1
		v.Name = strings.Join(names[:len(names)-1], ", ") + ", then " + names[len(names)-1]
	}
	return v, true
}

// view is the visit as the page shows it.
func (v visit) view() *serviceView {
	price := servicePrice(storefront.Item{})
	switch {
	case v.PriceKobo > 0 && v.Unpriced:
		price = storefront.FormatNaira(v.PriceKobo) + ", the rest on the day"
	case v.PriceKobo > 0:
		price = storefront.FormatNaira(v.PriceKobo)
	}
	sv := &serviceView{ID: v.Key, Name: v.Name, Length: length(int(v.Svc.Duration / time.Minute)), Price: price}
	if len(v.Items) > 0 {
		sv.Small = v.Items[0].Photo.Near(320)
	}
	return sv
}

// booked is the visit held from start.
func (v visit) booked(start time.Time) *storefront.Booked {
	b := &storefront.Booked{ServiceID: v.Key, ServiceName: v.Name, Start: start.UTC(), End: start.Add(v.Svc.Duration).UTC(),
		Until: start.Add(v.Svc.Duration + v.Svc.Buffer).UTC(), Capacity: v.Svc.Capacity}
	if len(v.Items) > 1 {
		for _, it := range v.Items {
			b.Parts = append(b.Parts, storefront.BookedPart{ServiceID: it.ID, ServiceName: it.Name})
		}
	}
	return b
}

// lines are the visit's services as an order's lines, for the business.
func (v visit) lines() []storefront.Line {
	if len(v.Items) < 2 {
		return nil
	}
	var out []storefront.Line
	for _, it := range v.Items {
		var price int64
		if it.PriceKobo != nil && *it.PriceKobo > 0 {
			price = *it.PriceKobo
		}
		out = append(out, storefront.Line{ID: it.ID, Name: it.Name, Quantity: 1, PriceKobo: price, LineKobo: price})
	}
	return out
}

// visitHref is the booking form for a visit, on a day ("" for the first).
func visitHref(prefix, key, day string) string {
	h := prefix + "/a/booking?service=" + url.QueryEscape(key)
	if day != "" {
		h += "&day=" + day
	}
	return h
}

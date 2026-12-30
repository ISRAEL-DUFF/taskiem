package publicweb

import (
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Fronts that do not sell in a bag (shopping plan P6, fronts F1-F4, F9,
// F14): hire, spaces, tickets, classes and quotes. Their page and their
// items' pages lead to the front's own form, the item chosen; their cards
// say what a price is for and when an event is; the page says what it
// lists in its own words.

// buyView is a front's form for what it lists.
type buyView struct {
	Href  string // the form
	Label string // the header's button
	Card  string // a card's button (the item chosen with ?item=)
}

// frontWords are a kind's words: its buttons, the link down to its list
// and the list's heading.
type frontWords struct{ Label, Card, See, Title string }

var kindWords = map[string]frontWords{
	"hire":    {"Hire", "Hire", "See what we hire", "For hire"},
	"space":   {"Book a space", "Book", "See the spaces", "Spaces"},
	"tickets": {"Get tickets", "Get tickets", "See the events", "Events"},
	"class":   {"Book a place", "Book", "See the classes", "Classes"},
	"quote":   {"Ask for a price", "Ask for a price", "See what we offer", "What we offer"},
}

// frontBuy is the first of a front's forms for its list that is not a bag
// order, and its kind; nil when it has none.
func frontBuy(base string, actions []storefront.PublicAction) (*buyView, string) {
	for _, k := range []string{"hire", "space", "tickets", "class", "quote"} {
		for _, a := range actions {
			if a.Kind == k {
				w := kindWords[k]
				return &buyView{Href: base + "/a/" + a.Ref(), Label: w.Label, Card: w.Card}, k
			}
		}
	}
	return nil, ""
}

// unitOf is what a price on a kind's list is for: a day's hire, a
// space's hour or day, a ticket, a place in a class.
func unitOf(kind string, cal *storefront.Calendar) string {
	switch kind {
	case "hire":
		return "a day"
	case "space":
		if cal != nil && cal.Grain == "hours" {
			return "an hour"
		}
		return "a day"
	case "tickets":
		return "a ticket"
	case "class":
		return "a place"
	}
	return ""
}

// whenOf is when and where an event or a class is, as a card says it
// ("Sat 21 Dec, 18:00 · Muson Centre"); "" when it has no date.
func whenOf(it storefront.Item) string {
	if it.Starts == nil {
		return ""
	}
	// As the forms say it (storefront.When); a date alone, as a day.
	t := it.Starts.In(storefront.Lagos)
	s := storefront.Day(t)
	if t.Hour() != 0 || t.Minute() != 0 {
		s = storefront.When(t)
	}
	if it.Venue != "" {
		s += " · " + it.Venue
	}
	return s
}

// buyFront gives a front's page its form for what it lists: the header's
// button, each card's, the unit of its prices, when its events are and
// its own words (fronts F1, F3, F9, F14).
func (d *storefrontData) buyFront(f storefront.PublicFront) {
	b, kind := frontBuy(d.Base, f.Actions)
	if b == nil || d.Ordering {
		return
	}
	d.Buy = b
	w := kindWords[kind]
	d.SeeLabel, d.ListTitle = w.See, w.Title
	unit := unitOf(kind, f.ListCalendar())
	for i := range d.Sections {
		for j := range d.Sections[i].Items {
			x := &d.Sections[i].Items[j]
			x.Unit, x.When = unit, whenOf(x.Item)
		}
	}
}

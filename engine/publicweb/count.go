package publicweb

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Tickets and Classes (docs/spec/fronts.md §6, F6): the count field. The
// customer picks an event or a class from the front's list and how many;
// the server prices it from the list's copy, and the database takes the
// claim with the submission, refusing more than its tickets or places
// less those taken. A class's fee may be paid in instalments, the first
// now; a full class may take a name for its waiting list instead.

// countField is the field for a front's list of events or classes: those
// on sale (available, priced, with some to sell, not yet started), a
// line each, with how many are left by taken (shopping plan F8; nil when
// not known). A full class with a waiting list offers it.
func countField(items []storefront.Item, act storefront.PublicAction, now time.Time, taken map[string]int, base string) *hireView {
	h := &hireView{Count: true, Qty: "1", MaxPerOrder: maxPerOrder(act)}
	for _, it := range items {
		if !onSale(it, now) {
			continue
		}
		label := it.Name
		when := ""
		if it.Starts != nil {
			when = storefront.When(*it.Starts)
		}
		if it.Venue != "" {
			when = strings.TrimPrefix(when+", "+it.Venue, ", ")
		}
		if when != "" {
			label += ", " + when
		}
		x := hireItem{ID: it.ID, Label: label + ", " + storefront.FormatNaira(*it.PriceKobo),
			N: len(h.Items), Name: it.Name, Price: storefront.FormatNaira(*it.PriceKobo), When: when, PriceKobo: *it.PriceKobo,
			Max: min(h.MaxPerOrder, it.Capacity), Small: it.Photo.Near(320)}
		if taken != nil {
			left := max(it.Capacity-taken[it.ID], 0)
			x.Max = min(x.Max, left)
			switch {
			case left == 0:
				x.Full = true
				if act.Kind == "class" && act.WaitingList {
					x.Waitlist = base + "?" + oneItemQuery + "=" + url.QueryEscape(it.ID) + "&waitlist=1"
				}
			case act.Kind == "class" && left == 1:
				x.Left = "1 place left"
			case act.Kind == "class":
				x.Left = strconv.Itoa(left) + " places left"
			default:
				x.Left = strconv.Itoa(left) + " left"
			}
		}
		h.Items = append(h.Items, x)
	}
	if act.Kind == "class" && act.Instalments > 1 {
		h.Plans = []hourOption{{Value: "1", Label: "Pay in full", Selected: true},
			{Value: strconv.Itoa(act.Instalments), Label: fmt.Sprintf("Pay in %d instalments, the first now", act.Instalments)}}
	}
	return h
}

// waitFor makes the field a full class's waiting list: that class alone,
// and how many places are wanted; nothing is paid until one is offered.
func (h *hireView) waitFor(id string) bool {
	for _, x := range h.Items {
		if x.ID == id && x.Full && x.Waitlist != "" {
			x.Full, x.Waitlist, x.Left, x.Qty, x.Max, x.N = false, "", "Full: you join its waiting list", 1, h.MaxPerOrder, 0
			h.Items, h.Waitlist, h.Plans = []hireItem{x}, true, nil
			return true
		}
	}
	return false
}

func maxPerOrder(act storefront.PublicAction) int {
	if act.MaxPerOrder > 0 {
		return act.MaxPerOrder
	}
	return 10
}

// onSale reports whether an event or a class can be taken now.
func onSale(it storefront.Item, now time.Time) bool {
	return it.Available && it.PriceKobo != nil && *it.PriceKobo > 0 && it.Capacity > 0 && (it.Starts == nil || it.Starts.After(now))
}

// keepCount copies the count field's answers back into the form.
func (h *hireView) keepCount(v url.Values) {
	for i := range h.Plans {
		h.Plans[i].Selected = h.Plans[i].Value == v.Get("plan")
	}
}

// checkCount reads the count field into the submission: the events or
// the classes from the list's copy, how many of each, the price, and for
// a class paid in instalments the first one as what is paid now; a full
// class's waiting list takes one class. msg says what to fix.
func checkCount(v url.Values, items []storefront.Item, act storefront.PublicAction, now time.Time, sub *storefront.Submission) string {
	what := "event"
	if act.Kind == "class" {
		what = "class"
	}
	lines, bad := hireLines(v, items)
	if bad != "" {
		return "Say how many for " + bad + "."
	}
	if len(lines) == 0 {
		return "Choose the " + what + ", and how many."
	}
	if len(lines) > maxClaimLines {
		return fmt.Sprintf("An order can have up to %d different %ss.", maxClaimLines, what)
	}
	waitlist := v.Get("waitlist") == "1" && act.Kind == "class" && act.WaitingList
	if waitlist && len(lines) > 1 {
		return "A waiting list is for one class. Send the others on their own."
	}
	// The most one order may take, of all its events or classes together.
	all := 0
	for _, l := range lines {
		all += l.qty
	}
	if all > maxPerOrder(act) {
		return "At most " + strconv.Itoa(maxPerOrder(act)) + " in one order."
	}
	var total int64
	var first *time.Time
	sub.Basket = nil
	for _, l := range lines {
		it := l.it
		if !onSale(it, now) {
			return it.Name + " is not on sale now. Please choose another " + what + "."
		}
		if limit := min(maxPerOrder(act), it.Capacity); l.qty > limit {
			return "At most " + strconv.Itoa(limit) + " for " + it.Name + " in one order."
		}
		price := *it.PriceKobo
		line := price * int64(l.qty)
		total += line
		sub.Basket = append(sub.Basket, storefront.Line{ID: it.ID, Name: it.Name, Quantity: l.qty, PriceKobo: price, LineKobo: line, Starts: it.Starts})
		if it.Starts != nil && (first == nil || it.Starts.Before(*first)) {
			first = it.Starts
		}
	}
	sub.Kind = act.Kind
	h := hired(lines)
	if first != nil {
		h.From = *first
	}
	sub.Hire = &h
	sub.TotalKobo = total
	sub.DepositKobo = 0
	sub.Instalments = 1
	if n, err := strconv.Atoi(v.Get("plan")); err == nil && act.Kind == "class" && n == act.Instalments && n > 1 {
		parts := storefront.InstalmentAmounts(total, n)
		sub.Instalments, sub.DepositKobo = n, parts[0]
	}
	if waitlist {
		sub.Waitlist, sub.DepositKobo, sub.Instalments = true, 0, 1
	}
	return ""
}

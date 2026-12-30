package api

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// "deliver 2 bags of rice to @adeyemi" (docs/spec/saved-smart-objects.md,
// §6.1): things ordered for a saved place, with no supplier said. The
// linked supplier whose shared prices have them is the one ordered from;
// when several have them, which is asked, by number, with what each would
// cost; when none does, how to say it. From there it is the same order as
// "buy 2 bags of rice from @Supplier, deliver to @adeyemi" (mentions.go):
// read back with the supplier, the total and the address, and sent only on
// Yes.

var (
	deliverItems = regexp.MustCompile(`(?is)^\s*(?:(?:please|pls|abeg|kindly)[\s,]+)?(?:deliver|delivery(?:\s+of)?)\s+(.+?)[\s,]+to\s+@([a-z0-9][a-z0-9_-]{0,31})` + placeCalled + `\s*[.!]?\s*$`)
	deliverFrom  = regexp.MustCompile(`(?is)^(.+?)\s+from\s+(.+)$`)
	// How many said twice ("two 2 bags"), or as a word ("two bags").
	deliverTwice = regexp.MustCompile(`(?i)\b([a-z]+)\s+(\d+)\b`)
	deliverCount = regexp.MustCompile(`(?i)(\band\s+|,\s*|^)([a-z]+)\s+`)
)

// deliverNumbers are how many, written out.
var deliverNumbers = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8,
	"nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "twenty": 20}

// deliverAsk is what the words want delivered, from whom when said (as an
// order writes it, "@Dangote Stores"), and the saved place's name, with
// which of a Smarto's places when said ("oshodi").
type deliverAsk struct {
	Items, From, Place, Part string
}

// readDeliverItems reads "deliver <how many of what> [from <supplier>] to
// @place"; false when the words are not that (an order's reference, "the
// goods": no count said).
func readDeliverItems(text string) (deliverAsk, bool) {
	m := deliverItems.FindStringSubmatch(text)
	if m == nil {
		return deliverAsk{}, false
	}
	a := deliverAsk{Items: strings.TrimSpace(m[1]), Place: m[2], Part: strings.TrimSpace(m[3])}
	if f := deliverFrom.FindStringSubmatch(a.Items); f != nil && !strings.Contains(f[1], "@") {
		a.Items, a.From = strings.TrimSpace(f[1]), "@"+strings.TrimPrefix(strings.TrimSpace(f[2]), "@")
	}
	a.Items = deliverTwice.ReplaceAllStringFunc(a.Items, func(s string) string {
		p := deliverTwice.FindStringSubmatch(s)
		if n := deliverNumbers[strings.ToLower(p[1])]; n > 0 && strconv.Itoa(n) == p[2] {
			return p[2]
		}
		return s
	})
	a.Items = deliverCount.ReplaceAllStringFunc(a.Items, func(s string) string {
		p := deliverCount.FindStringSubmatch(s)
		if n := deliverNumbers[strings.ToLower(p[2])]; n > 0 {
			return p[1] + strconv.Itoa(n) + " "
		}
		return s
	})
	if a.Items == "" || a.Items[0] < '0' || a.Items[0] > '9' {
		return deliverAsk{}, false
	}
	return a, true
}

// order is the ask as an order to a supplier is written.
func (a deliverAsk) order(from string) string {
	return "buy " + a.Items + " from " + from + ", deliver to " + a.to()
}

// to is the place as said: "@ade", "@ade oshodi".
func (a deliverAsk) to() string { return strings.TrimSpace("@" + a.Place + " " + a.Part) }

// chatSupplierPick is things to deliver waiting for which supplier, by
// number.
type chatSupplierPick struct {
	Items string   `json:"items"`
	Place string   `json:"place"`
	Part  string   `json:"part,omitempty"`
	Names []string `json:"names"`
}

// waDeliverItems acts on "deliver 2 bags of rice to @ade"; false when the
// words are not that.
func (s *Server) waDeliverItems(ctx context.Context, c *chat, text string) (bool, error) {
	a, ok := readDeliverItems(text)
	if !ok || c.p == nil {
		return false, nil
	}
	name, err := saved.Name(a.Place)
	if err != nil {
		return false, nil //nolint:nilerr // not a saved thing's name: not this
	}
	got, err := s.savedFind(ctx, c, name)
	if err != nil {
		return true, err
	}
	var linked []links.Link
	var prices []links.SupplierPrices
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if linked, _, err = links.ListTx(ctx, tx); err != nil {
			return err
		}
		prices, err = links.SupplierPricesTx(ctx, tx, c.tenant.ID, uuid.Nil)
		return err
	}); err != nil {
		return true, err
	}
	if a.Part != "" {
		// Words after the name that are none of its places: not this.
		if ids, err := s.smartCalled(ctx, c, got, saved.NeedPlace, a.Part); err != nil || len(ids) == 0 {
			return false, err
		}
	}
	if len(got) == 0 {
		if hit, _ := links.Mentioned(linked, a.Place); len(hit) > 0 {
			// A linked business, not a saved place: the order's own words
			// read it.
			return false, nil
		}
		return true, c.say(ctx, s, c.t("wa.saved.share_none", "name", name))
	}
	if !c.p.Can(PermStorefrontManage) {
		return true, c.say(ctx, s, c.t("wa.supplier.denied", "org", c.tenant.Name))
	}
	if a.From != "" {
		return s.waMentionOrder(ctx, c, a.order(a.From))
	}
	if strings.Contains(a.Items, "@") {
		// Several suppliers, each named with its own things.
		return s.waMentionOrder(ctx, c, "buy "+a.Items+", deliver to "+a.to())
	}
	// The suppliers whose prices have everything asked.
	pick := chatSupplierPick{Items: a.Items, Place: a.Place, Part: a.Part}
	var lines []string
	for _, p := range prices {
		i := slices.IndexFunc(linked, func(l links.Link) bool { return l.ID == p.LinkID })
		if i < 0 {
			continue
		}
		asked, bad, which := askedItems(a.Items, p.Items)
		if len(bad) > 0 || len(asked)+len(which) == 0 {
			continue
		}
		pick.Names = append(pick.Names, linked[i].Name)
		line := fmt.Sprintf("%d. %s", len(pick.Names), whatsapp.SafeText(linked[i].Name))
		if len(which) == 0 {
			var total int64
			for _, x := range asked {
				total += links.PriceAt(x.Item, x.Quantity) * x.Quantity
			}
			line += ": " + storefront.FormatNaira(total)
		}
		lines = append(lines, line)
	}
	switch len(pick.Names) {
	case 0:
		return true, c.say(ctx, s, c.t("wa.deliver.no_supplier", "items", whatsapp.SafeText(a.Items), "name", name))
	case 1:
		return s.waMentionOrder(ctx, c, a.order("@"+pick.Names[0]))
	}
	pick.Names, lines = pick.Names[:min(waPickMax, len(pick.Names))], lines[:min(waPickMax, len(lines))]
	if err := s.saveSession(ctx, c, stateCollecting, chatData{SupplierPick: &pick}, waPendingTTL); err != nil {
		return true, err
	}
	return true, c.say(ctx, s, c.t("wa.deliver.which_supplier", "items", whatsapp.SafeText(a.Items), "list", strings.Join(lines, "\n")))
}

// waSupplierPickReply takes the number (or the name) of a supplier; any
// other message lets the ask go and is read as a new one (false).
func (s *Server) waSupplierPickReply(ctx context.Context, c *chat, cmd string) (bool, error) {
	pick := *c.data.SupplierPick
	said := strings.TrimPrefix(strings.Trim(cmd, " .)"), "@")
	n, err := strconv.Atoi(said)
	if err != nil {
		n = 1 + slices.IndexFunc(pick.Names, func(x string) bool { return strings.EqualFold(x, said) })
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return true, err
	}
	c.state, c.data = stateIdle, chatData{}
	if n < 1 || n > len(pick.Names) {
		return false, nil
	}
	a := deliverAsk{Items: pick.Items, Place: pick.Place, Part: pick.Part}
	return s.waMentionOrder(ctx, c, a.order("@"+pick.Names[n-1]))
}

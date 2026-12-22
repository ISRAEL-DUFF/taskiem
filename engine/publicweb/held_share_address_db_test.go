package publicweb

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// One address, whatever numbers it types, never holds a whole hire stock
// that is more than one number may ask for: at least one is left for
// someone else. A stock of five or fewer may still be asked for whole by
// one number. The table is what one address can hold of each stock.
func TestOneAddressLeavesOneOfAHireStockForSomeoneElse(t *testing.T) {
	want := map[int]int{1: 1, 2: 2, 3: 3, 4: 4, 5: 5, 6: 5, 7: 6, 8: 7, 9: 8, 10: 9,
		11: 10, 12: 10, 13: 10, 14: 10, 15: 10, 16: 10, 17: 10, 18: 10, 19: 10, 20: 10}
	for have := 1; have <= 20; have++ {
		t.Run(fmt.Sprint(have), func(t *testing.T) {
			item := storefront.Item{ID: "1", Name: "Canopies", PriceKobo: kobo(2000000), Available: true, Capacity: have}
			h := newHeldSite(t, "hire", "hire", "after_accept", `{"table_name": "things"}`, `{}`, item, storefront.PublicAction{})
			// take asks from addr under one number after another, each for
			// as many as it is let.
			take := func(addr, prefix string) {
				for i := 0; i < 6 && h.held() < have; i++ {
					for q := have - h.held(); q >= 1; q-- {
						v := hireDays(3, 5)
						v.Set("hire_qty", fmt.Sprint(q))
						if w := h.send(fmt.Sprintf("%s 000 00%02d", prefix, i), addr, v); w.Code == http.StatusSeeOther {
							break
						}
					}
				}
			}
			take("198.51.100.1", "0805")
			one := h.held()
			if one != want[have] {
				t.Errorf("of a stock of %d one address holds %d, want %d", have, one, want[have])
			}
			take("198.51.100.2", "0806")
			if have > 5 && h.held() == one {
				t.Errorf("of a stock of %d a second address could take none after the first held %d", have, one)
			}
		})
	}
}

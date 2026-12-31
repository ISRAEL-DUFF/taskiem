package pages

import (
	"math"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Money on a page (contract rule 4). A number is drawn as money when its
// part, column or line says so, in one of two ways, for a business's own
// table holds what people type:
//
//   - "naira": true: the number is an amount in kobo, as Taskiem's own
//     records and a tool's *_kobo outputs are;
//   - "money": "naira": the number is an amount in naira, as typed.
//
// moneyScale is what a number is multiplied by to be kobo: 1, 100, or 0
// when it is not money.
func moneyScale(kobo bool, money string) float64 {
	switch {
	case money == "naira":
		return 100
	case kobo:
		return 1
	}
	return 0
}

func (b Block) scale() float64       { return moneyScale(b.Naira, b.Money) }
func (c TableColumn) scale() float64 { return moneyScale(c.Naira, c.Money) }
func (l Line) scale() float64        { return moneyScale(l.Naira, l.Money) }

// IsMoney says a part's number is drawn as money (either way).
func (b Block) IsMoney() bool { return b.scale() != 0 }

// IsMoney says a column's numbers are drawn as money (either way).
func (c TableColumn) IsMoney() bool { return c.scale() != 0 }

// nairaShown writes an amount as naira.
func nairaShown(v, scale float64) string {
	return storefront.FormatNaira(int64(math.Round(v * scale)))
}

func checkMoney(at, name string, kobo bool, money string, ps *problems) {
	if money != "" && money != "naira" {
		ps.add(at+"/money", "%s says what its money is in: naira.", name)
	}
	if money != "" && kobo {
		ps.add(at+"/money", "%s says its money is in naira and in kobo: it is one of them.", name)
	}
}

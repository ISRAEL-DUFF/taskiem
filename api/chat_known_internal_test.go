package api

import (
	"maps"
	"testing"

	"github.com/israel-duff/taskiem/engine/understanding"
)

// A business's own names: its riders, team, customers in the book,
// products and stock, as the chat's engine is given them.
func businessNames() []understanding.Known {
	return []understanding.Known{
		{ID: "Musa Bello", Kind: knownRider, Name: "Musa Bello", Nicknames: []string{"Musa"}},
		{ID: "Musa Ibrahim", Kind: knownRider, Name: "Musa Ibrahim", Nicknames: []string{"Musa"}},
		{ID: "Kunle Ade", Kind: knownRider, Name: "Kunle Ade", Nicknames: []string{"Kunle"}},
		{ID: "Tunde Bakare", Kind: knownStaff, Name: "Tunde Bakare", Nicknames: []string{"Tunde"}},
		{ID: "mama tunde", Kind: knownCustomer, Name: "mama tunde"},
		{ID: "adaeze okafor", Kind: knownCustomer, Name: "adaeze okafor", Nicknames: []string{"adaeze"}},
		{ID: "Jollof rice", Kind: knownProduct, Name: "Jollof rice"},
		{ID: "Indomie", Kind: knownItem, Name: "Indomie"},
		{ID: "Indomie", Kind: knownProduct, Name: "Indomie"},
		{ID: "mum", Kind: "person", Name: "mum"},
		{ID: "car", Kind: "saved", Name: "car"},
		{ID: "chidi", Kind: "payee", Name: "chidi"},
		{ID: "Dangote Depot", Kind: knownSupplier, Name: "Dangote Depot", Nicknames: []string{"Dangote"}},
	}
}

// The rest of phase 3: the business's own riders, orders, stock, products,
// team, customers and saved things, read by name with no model when sure.
func TestEngineBusinessNames(t *testing.T) {
	opt := understanding.Options{Known: businessNames()}
	for _, c := range []struct {
		text, action string
		values       map[string]string
		sure         bool
	}{
		// Riders: the order by its reference, the rider by name.
		{"give TK-A1B2C3 to Kunle", "riders.give", map[string]string{"ref": "TK-A1B2C3", "rider": "Kunle Ade"}, true},
		{"pls send order tk-a1b2c3 with Kunle Ade", "riders.give", map[string]string{"ref": "TK-A1B2C3", "rider": "Kunle Ade"}, true},
		// Two riders called Musa: which one is asked.
		{"give TK-A1B2C3 to Musa", "riders.give", map[string]string{"ref": "TK-A1B2C3"}, false},
		{"take TK-A1B2C3 back from Kunle, he can't go", "riders.back", map[string]string{"ref": "TK-A1B2C3"}, true},
		// Orders moved on, and one looked up when asked.
		{"mark TK-A1B2C3 delivered", "orders.move", map[string]string{"ref": "TK-A1B2C3", "to": "delivered"}, true},
		{"TK-A1B2C3 is ready", "orders.move", map[string]string{"ref": "TK-A1B2C3", "to": "ready"}, true},
		{"where is order TK-A1B2C3?", "orders.one", map[string]string{"ref": "TK-A1B2C3"}, true},
		// An order paid (the tester's): how, when said; else asked.
		{"Ada has paid for TK-A1B2C3 in cash", "orders.paid", map[string]string{"ref": "TK-A1B2C3", "how": "cash"}, true},
		{"TK-A1B2C3 don pay by transfer", "orders.paid", map[string]string{"ref": "TK-A1B2C3", "how": "transfer"}, true},
		{"mark order TK-A1B2C3 as paid", "orders.paid", map[string]string{"ref": "TK-A1B2C3"}, true},
		// Asked whether it is paid: the order shown, nothing recorded.
		{"has TK-A1B2C3 been paid?", "orders.one", map[string]string{"ref": "TK-A1B2C3"}, true},
		{"is order TK-A1B2C3 paid?", "orders.one", map[string]string{"ref": "TK-A1B2C3"}, true},
		// Stock: how many, asked.
		{"how many indomie do we have?", "stock.one", map[string]string{"item": "Indomie"}, true},
		{"how many cartons of indomie left", "stock.one", map[string]string{"item": "Indomie"}, true},
		// Products: a price changed, hidden, shown.
		{"change the price of jollof rice to 2,500", "products.price", map[string]string{"name": "Jollof rice", "price": "2500"}, true},
		{"jollof rice now costs 3000", "products.price", map[string]string{"name": "Jollof rice", "price": "3000"}, true},
		{"hide jollof rice for today", "products.hide", map[string]string{"do": "hide", "name": "Jollof rice"}, true},
		{"bring back jollof rice", "products.hide", map[string]string{"do": "show", "name": "Jollof rice"}, true},
		// The team: a task by name.
		{"tell Tunde to count the float by 7am", "staff.give", map[string]string{"who": "Tunde", "what": "count the float by 7am"}, true},
		// Customers in the book, as written.
		{"send Mama Tunde her balance", "owe.send", map[string]string{"who": "Mama Tunde"}, true},
		{"adaeze paid 5000 transfer", "owe.paid", map[string]string{"who": "adaeze", "amount": "5000", "how": "transfer"}, true},
		// Saved things.
		{"what's mum's phone number?", "saved.ask", map[string]string{"name": "mum", "what": "phone number"}, true},
		{"what's mum's number", "saved.ask", map[string]string{"name": "mum", "what": "phone"}, true},
		{"wetin be car insurance date", "saved.ask", map[string]string{"name": "car", "what": "insurance date"}, true},
		{"what is the account number of chidi", "saved.ask", map[string]string{"name": "chidi", "what": "account number"}, true},
		{"tell me about car", "saved.ask", map[string]string{"name": "car"}, true},
		// Suppliers: a payment made to one, an order to one.
		{"I paid Dangote 425k by transfer", "buying.pay", map[string]string{"who": "Dangote", "amount": "425000", "how": "transfer"}, true},
		{"we need to order from Dangote Depot again", "buying.order", map[string]string{"who": "Dangote Depot"}, true},
		{"remind me when car insurance is due", "saved.remind", map[string]string{"name": "car"}, true},
	} {
		er := engineRead(c.text, chatActions, opt)
		got := maps.Clone(er.Values)
		for k := range got {
			if got[k] == "" || c.values[k] == "" && k != "rider" {
				delete(got, k)
			}
		}
		if er.Action != c.action || !maps.Equal(got, c.values) || er.Sure != c.sure {
			t.Errorf("%q: %s %v sure %v (missing %v, unsure %v), want %s %v sure %v", c.text, er.Action, er.Values, er.Sure, er.Missing, er.Unsure,
				c.action, c.values, c.sure)
		}
	}
	// Nothing of these from words that do not say them.
	for _, text := range []string{
		"tell me about jollof rice",     // no saved thing asked
		"give Kunle 5k",                 // money, not an order (pay.person needs a payee)
		"ask Bola to count the float",   // Bola is not on the team
		"how many customers owe me?",    // the debtor list, not stock
		"how much is jollof rice?",      // a price asked
		"remind me to call Ada at 4pm",  // no saved thing
		"show me jollof rice",           // looked at, not shown again on the page
		"hide",                          // nothing named
		"don't give TK-A1B2C3 to Kunle", // said not to
	} {
		if er := engineRead(text, chatActions, opt); er.Sure {
			t.Errorf("%q: sure of %s %v", text, er.Action, er.Values)
		}
	}
}

// The model's rider, product or item must be the business's own: by its
// name, or a word of one the message names; never one it does not have.
func TestGroundBusinessThings(t *testing.T) {
	known := businessNames()
	give, _ := chatActionByID("riders.give")
	an := understanding.Read("give TK-A1B2C3 to Kunle", understanding.Options{Known: known})
	if got, refused := groundValues(an, give, map[string]string{"ref": "TK-A1B2C3", "rider": "Kunle"}, known); got["rider"] != "Kunle Ade" || len(refused) > 0 {
		t.Errorf("rider by first name: %v refused %v", got, refused)
	}
	if got, refused := groundValues(an, give, map[string]string{"ref": "TK-A1B2C3", "rider": "Emeka"}, known); got["rider"] == "Emeka" || len(refused) != 1 {
		t.Errorf("a rider they do not have: %v refused %v", got, refused)
	}
	an = understanding.Read("give TK-A1B2C3 to Musa Ibrahim", understanding.Options{Known: known})
	if got, _ := groundValues(an, give, map[string]string{"ref": "TK-A1B2C3", "rider": "Musa"}, known); got["rider"] != "Musa Ibrahim" {
		t.Errorf("two Musas, the one named: %v", got)
	}
	// No riders read (the part off): as the model said.
	if got, _ := groundValues(an, give, map[string]string{"ref": "TK-A1B2C3", "rider": "Musa"}, nil); got["rider"] != "Musa" {
		t.Errorf("no riders read: %v", got)
	}
}

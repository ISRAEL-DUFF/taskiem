package api

import (
	"strings"

	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// A customer's order read by the understanding engine first
// (docs/spec/understanding.md, phase 4): "I need 2 carton indomie chicken
// and one crate egg, deliver tomorrow" is lines of things with how many
// of each, read by the engine's item reader with no catalogue and no
// model, and matched to the catalogue as the model's lines are
// (read.Match): a line that names nothing is kept as written, for staff
// to pick, add as a new product or say is not sold. Only a message that
// is plainly an order is read so; any other goes to the model as before
// (a question about a price, an answer to the business's questions, an
// order in loose words).

// orderWords say a customer is ordering.
var orderWords = []string{"i need", "i want", "we need", "we want", "send me", "bring me", "give me", "i go take", "make una send", "abeg send",
	"please send", "pls send", "i'd like", "i would like", "can i get", "can i have", "could i get", "i'll take", "i will take", "order",
	"deliver", "delivery", "i wan buy", "i want to buy", "i'd like to order", "put me down for"}

// notOrderWords say it is a question, not an order.
var notOrderWords = []string{"how much", "do you have", "do you sell", "is there", "price", "prices", "what is", "what's", "how many", "are you open",
	"when do you"}

// pickupWords and deliveryWords say how it is to reach them.
var (
	pickupWords   = []string{"pick up", "pickup", "pick it up", "i'll come", "i will come", "come and pick", "collect"}
	deliveryWords = []string{"deliver", "delivery", "send it to", "bring it to", "drop it at", "address"}
)

// engineOrder is a customer's message read as an order by the engine:
// its lines, how it reaches them and when. shaped: lines of things with
// how many were read, an order whatever the catalogue holds (the message
// is read even when it names nothing sold); sure: plainly an order, every
// line with how many, so no model is asked.
func engineOrder(text string) (said read.Said, shaped, sure bool) {
	an := understanding.Read(text, understanding.Options{})
	// Where it goes, a house's number and a line pointed at by its place
	// are never lines; a line said in part of one ("1 and half carton"),
	// pointed at, or named as a place makes the reading not sure.
	lines, unsure := an.ItemsAll(orderWords)
	counted := 0
	for _, l := range lines {
		if l.Quantity > 0 || l.Unsure {
			// How many, or a part of one ("1 and half carton"): an order,
			// though not one read for sure.
			counted++
		}
	}
	shaped = counted > 0
	sure = shaped && !unsure && counted == len(lines) && len(lines) <= read.MaxLines && an.Says(orderWords...) && !an.Says(notOrderWords...)
	if !shaped {
		return read.Said{}, false, false
	}
	said = read.Said{Orderable: true}
	for _, l := range lines {
		said.Lines = append(said.Lines, read.SaidLine{Words: l.Text, Quantity: l.Quantity, Unit: l.Unit})
	}
	switch {
	case an.Says(pickupWords...):
		said.Fulfilment = "pickup"
	case an.Says(deliveryWords...):
		said.Fulfilment = "delivery"
	}
	if d, ok := an.Best(understanding.KindDate); ok {
		said.When = strings.TrimSpace(d.Text)
	}
	// The address, read by the engine's address reader (its street, area
	// and landmark; the delivery area follows from it, order_zones.go).
	if ad, ok := an.AddressIn(); ok && said.Fulfilment != "pickup" {
		said.Address = ad.Text
		if said.Fulfilment == "" {
			said.Fulfilment = "delivery"
		}
	}
	return said, shaped, sure
}

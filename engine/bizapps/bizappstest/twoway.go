package bizappstest

import (
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// twoWay is the company's part that takes more than one turn: a withdrawal
// (from which savings, then the Gorro PIN), a rider who is looked for, and
// customers it had before Taskiem.
type twoWay struct {
	key    *ecdh.PrivateKey
	pin    string
	left   int
	taken  int64
	waits  []string // numbers of the requests it promised an answer to
	onWay  bool
	old    string // an old customer's account, known by a code alone
	code   string
	events []bizapps.Event
	joined []string
	bills  map[string]int64 // what it asked to be paid, by its own number, in kobo
	paid   []bizapps.Paid   // what it was told was paid, each time it was told
	noted  []string         // what it was told is not to be paid
	broken string           // what the PIN it opened was, when it was not one
}

func newTwoWay() twoWay {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	return twoWay{key: key, pin: "4821", left: 3, bills: map[string]int64{}, old: "GR4471", code: "491735"}
}

// PINKey is the public half of the key it opens PINs with.
func (c *Company) PINKey() bizapps.PinKey { return bizapps.PinKeyOf(c.two.key.PublicKey()) }

// Taken is how much was withdrawn.
func (c *Company) Taken() int64 { c.mu.Lock(); defer c.mu.Unlock(); return c.two.taken }

// Waits are the requests it promised an answer to.
func (c *Company) Waits() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.two.waits...)
}

// Events are the yeses and noes it was told, each once.
func (c *Company) Events() []bizapps.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]bizapps.Event(nil), c.two.events...)
}

// OnTheWay has the rider on the way: too late to stop.
func (c *Company) OnTheWay(yes bool) { c.mu.Lock(); c.two.onWay = yes; c.mu.Unlock() }

// Joined are the customers who joined by an invitation.
func (c *Company) Joined() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.two.joined)
}

// Told is every time it was told of a payment, the same one again too.
func (c *Company) Told() []bizapps.Paid {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.two.paid)
}

// NotNow are its own numbers for what people said not now to.
func (c *Company) NotNow() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.two.noted)
}

// Saved is a customer's money there, in naira.
func (c *Company) Saved(phone string) int64 { c.mu.Lock(); defer c.mu.Unlock(); return c.saved[phone] }

func sorry(s string) map[string]any { return map[string]any{"sorry": map[string]any{"text": s}} }
func says(s string) map[string]any {
	return map[string]any{"answer": map[string]any{"type": "text", "text": s}}
}

func (c *Company) twoWay(id string, q bizapps.Request) (any, bool) {
	t := &c.two
	switch {
	case q.Kind == bizapps.KindPaid && q.Paid != nil:
		// Whose it is by its own number for it; told twice, done once
		// (Company.done).
		t.paid = append(t.paid, *q.Paid)
		phone, _, _ := strings.Cut(q.Paid.Ref, "/")
		c.saved["+"+phone] += q.Paid.AmountKobo / 100
		return map[string]any{"answer": map[string]any{"type": "card", "title": "Saved for Rent", "pairs": []any{map[string]any{"label": "Rent now holds", "value": naira(c.saved["+"+phone])}},
			"buttons": []any{map[string]any{"label": "See my savings", "command": "balance"}}}}, true
	case q.Kind == bizapps.KindStopped && q.Paid != nil:
		t.noted = append(t.noted, q.Paid.Ref)
		return nil, true
	case q.Kind == bizapps.KindEvent && q.Event != nil:
		t.events = append(t.events, *q.Event)
		if q.Event.Yes {
			return says("Thank you. 2 of 3 have said yes."), true
		}
		return nil, true
	case q.Kind == bizapps.KindChoices && q.Choices != nil && q.Choices.Name == "times":
		if q.Input["day"] == "Sunday" {
			return map[string]any{"choices": []any{}, "empty": "We are closed on Sundays."}, true
		}
		return map[string]any{"choices": []any{map[string]any{"value": "t9", "label": "9 in the morning", "note": "Free"}, map[string]any{"value": "t2", "label": "2 in the afternoon"}}}, true
	case q.Kind == bizapps.KindStopped:
		if t.onWay {
			return sorry("The rider is already on the way."), true
		}
		return nil, true
	case q.Kind == bizapps.KindLink && q.Link == nil:
		return sorry("Which step?"), true
	case q.Kind == bizapps.KindLink && q.Link.Step == bizapps.LinkStart:
		return map[string]any{"link": map[string]any{"sent_to": "t•••@gmail.com", "digits": 6, "pairs": []any{map[string]any{"label": "Account", "value": "GR••• 4471"}, map[string]any{"label": "Name", "value": "T••• Ade"}}}}, true
	case q.Kind == bizapps.KindLink && q.Link.Code == t.code:
		return map[string]any{"account": t.old}, true
	case q.Kind == bizapps.KindLink:
		return map[string]any{"link": map[string]any{"error": "wrong", "tries_left": 2}}, true
	case q.Kind == bizapps.KindCall:
		return c.called(id, q), true
	case q.Kind != bizapps.KindCommand:
		return nil, false
	}
	switch q.Command {
	case "save":
		n, _ := q.Input["amount"].(float64)
		ref := strings.TrimPrefix(q.Customer.Phone, "+") + "/" + fmt.Sprint(len(t.bills)+1)
		t.bills[ref] = int64(n) * 100
		return map[string]any{"pay": map[string]any{"amount_kobo": int64(n) * 100, "for": "Rent savings", "ref": ref},
			"answer": map[string]any{"type": "card", "title": "Save " + naira(int64(n)), "pairs": []any{map[string]any{"label": "Into", "value": "Rent"}}}}, true
	case "passbook":
		if q.Customer.Account != t.old {
			return map[string]any{"link": true}, true
		}
		return map[string]any{"answer": map[string]any{"type": "card", "title": "Your old savings", "pairs": []any{map[string]any{"label": "Saved", "value": "₦45,000"}}}}, true
	case "rider":
		if q.Preview {
			return says("Find a rider. ₦1,800 to the rider."), true
		}
		t.waits = append(t.waits, id)
		return map[string]any{"wait": map[string]any{"text": "Gorro is looking for a rider. You can leave this chat.", "for": "20m", "stop": "Stop looking"}}, true
	case "withdraw":
		return c.withdraw(id, q), true
	case "visit":
		if q.Preview {
			return nil, true
		}
		return says("Come at " + fmt.Sprint(q.Input["time"]) + "."), true
	case "circle":
		return map[string]any{"answer": map[string]any{"type": "people", "title": "Market women",
			"people": []any{map[string]any{"name": "Bola Ige", "state": "waiting", "turn": true}, map[string]any{"name": "Ngozi A.", "state": "done"}},
			"buttons": []any{map[string]any{"label": "Share it", "share": map[string]any{"title": "₦10,000 a week", "sub": "An Ajo with Gorro",
				"progress": map[string]any{"value": "6", "target": "8 have agreed", "percent": 75},
				"buttons":  []any{map[string]any{"label": "Join", "command": "join", "input": map[string]any{"code": "K7Q2"}}}}}}}}, true
	case "join":
		if q.Input["code"] != "K7Q2" {
			return sorry("We do not know that invitation."), true
		}
		if q.Preview {
			return map[string]any{"answer": map[string]any{"type": "terms", "title": "Join Market women",
				"terms": map[string]any{"get": map[string]any{"label": "Your turn gets", "value": "₦80,000"}, "give": map[string]any{"label": "You pay", "value": "₦10,000 a week"}},
				"pairs": []any{map[string]any{"label": "Runs for", "value": "8 weeks"}}}}, true
		}
		t.joined = append(t.joined, q.Customer.ID)
		return says("You are in."), true
	}
	return nil, false
}

func (c *Company) withdraw(id string, q bizapps.Request) any {
	t := &c.two
	n, _ := q.Input["amount"].(float64)
	from, _ := q.Input["from"].(string)
	if from == "" {
		return map[string]any{"ask": map[string]any{"text": "Which savings?", "field": map[string]any{"name": "from", "choices": []any{
			map[string]any{"value": "sv_1", "label": "Rent", "sub": "₦40,000 · Locked until 1 June", "note": "₦50 fee"},
			map[string]any{"value": "sv_2", "label": "Everyday", "sub": "₦10,000 · Any time", "note": "Free"}}}}}
	}
	if q.Preview {
		return map[string]any{"answer": map[string]any{"type": "card", "title": naira(int64(n)), "pairs": []any{map[string]any{"label": "From", "value": "Everyday"}, map[string]any{"label": "To", "value": "Your Taskiem wallet"}}}}
	}
	if t.left == 0 {
		return sorry("Your Gorro PIN is locked. Call us to open it.")
	}
	if q.Pin == "" {
		return map[string]any{"pin": map[string]any{"for": fmt.Sprintf("Withdraw %s", naira(int64(n))), "pairs": []any{map[string]any{"label": "From", "value": "Everyday, at Gorro"}}}}
	}
	got, err := bizapps.OpenPIN(q.Pin, t.key, id)
	if err != nil {
		t.broken = q.Pin
		return sorry("That PIN was not for this.")
	}
	if got != t.pin {
		if t.left--; t.left == 0 {
			return sorry("Your Gorro PIN is locked. Call us to open it.")
		}
		return map[string]any{"pin": map[string]any{"error": "wrong", "tries_left": t.left}}
	}
	t.left = 3
	t.taken += int64(n)
	return says(naira(int64(n)) + " is on its way to your wallet.")
}

// called is what its system answers a workflow of its own that asks it
// something on the way (app@1/call).
func (c *Company) called(id string, q bizapps.Request) any {
	t := &c.two
	switch q.Command {
	case "get-balance":
		return map[string]any{"data": map[string]any{"naira": c.saved[q.Customer.Phone], "first": q.First}}
	case "take":
		got, err := bizapps.OpenPIN(q.Pin, t.key, id)
		if err != nil {
			return sorry("That PIN was not for this.")
		}
		if got != t.pin {
			return sorry("That is not your Gorro PIN.")
		}
		n, _ := q.Input["amount"].(float64)
		t.taken += int64(n)
		return map[string]any{"data": map[string]any{"left": c.saved[q.Customer.Phone] - int64(n)}}
	}
	return map[string]any{"answer": map[string]any{"type": "text", "text": "Not data"}}
}

// TwoWayDocument is the company's app with what takes more than one turn.
func (c *Company) TwoWayDocument() map[string]any {
	d := c.Document()
	d["accounts"], d["pays"] = true, true
	d["pin"] = map[string]any{"why": "To take money out", "digits": 4, "key": c.PINKey(), "forgot": map[string]any{"command": "journey"}}
	list, _ := d["commands"].([]any)
	d["commands"] = append(list,
		map[string]any{"name": "withdraw", "about": "Take savings out", "input": map[string]any{"required": []any{"amount"}, "properties": map[string]any{"amount": map[string]any{"type": "number", "title": "How much", "minimum": 1, "x-form": map[string]any{"unit": "naira"}}}}},
		map[string]any{"name": "rider", "about": "Send a rider"},
		map[string]any{"name": "save", "about": "Save money", "input": map[string]any{"required": []any{"amount"}, "properties": map[string]any{"amount": map[string]any{"type": "number", "title": "How much", "minimum": 1}}}},
		map[string]any{"name": "circle", "about": "Your Ajo", "answers_at_once": true},
		map[string]any{"name": "join", "about": "Join an Ajo", "input": map[string]any{"required": []any{"code"}, "properties": map[string]any{"code": map[string]any{"type": "string", "title": "Invitation"}}}},
		map[string]any{"name": "visit", "about": "Book a visit", "input": map[string]any{"required": []any{"day", "time"}, "properties": map[string]any{
			"day":  map[string]any{"type": "string", "title": "Day", "enum": []any{"Monday", "Sunday"}},
			"time": map[string]any{"type": "string", "title": "Time", "choices": "times", "choices_after": []any{"day"}}}}},
		map[string]any{"name": "passbook", "about": "Savings you had before", "answers_at_once": true})
	return d
}

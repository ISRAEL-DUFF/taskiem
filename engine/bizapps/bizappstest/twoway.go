package bizappstest

import (
	"crypto/ecdh"
	"crypto/rand"
	"fmt"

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
	broken string // what the PIN it opened was, when it was not one
}

func newTwoWay() twoWay {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	return twoWay{key: key, pin: "4821", left: 3, old: "GR4471", code: "491735"}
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

func sorry(s string) map[string]any { return map[string]any{"sorry": map[string]any{"text": s}} }
func says(s string) map[string]any {
	return map[string]any{"answer": map[string]any{"type": "text", "text": s}}
}

func (c *Company) twoWay(id string, q bizapps.Request) (any, bool) {
	t := &c.two
	switch {
	case q.Kind == bizapps.KindEvent && q.Event != nil:
		t.events = append(t.events, *q.Event)
		if q.Event.Yes {
			return says("Thank you. 2 of 3 have said yes."), true
		}
		return nil, true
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
	case q.Kind != bizapps.KindCommand:
		return nil, false
	}
	switch q.Command {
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

// TwoWayDocument is the company's app with what takes more than one turn.
func (c *Company) TwoWayDocument() map[string]any {
	d := c.Document()
	d["accounts"] = true
	d["pin"] = map[string]any{"why": "To take money out", "digits": 4, "key": c.PINKey(), "forgot": map[string]any{"command": "journey"}}
	list, _ := d["commands"].([]any)
	d["commands"] = append(list,
		map[string]any{"name": "withdraw", "about": "Take savings out", "input": map[string]any{"required": []any{"amount"}, "properties": map[string]any{"amount": map[string]any{"type": "number", "title": "How much", "minimum": 1}}}},
		map[string]any{"name": "rider", "about": "Send a rider"},
		map[string]any{"name": "passbook", "about": "Savings you had before", "answers_at_once": true})
	return d
}

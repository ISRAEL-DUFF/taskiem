package api

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// knownPeople builds the business's own people as businessKnown lists them:
// each with their first name as another name, a title never one.
func knownPeople(kind string, names ...string) []understanding.Known {
	var out []understanding.Known
	for _, n := range names {
		out = append(out, understanding.Known{ID: n, Kind: kind, Name: n, Nicknames: knownFirstName(n)})
	}
	return out
}

// What the model is told of the engine's reading hides a message's long
// numbers as the message shown to it does, with the same placeholders.
func TestEngineHintMasksValues(t *testing.T) {
	opt := understanding.Options{Known: knownPeople(knownStaff, "Tunde Bakare")}
	for _, text := range []string{
		"tell Tunde to call 08031234567 and send 0123456789 gtbank details",
		"spent 2k on airtime for 08031234567",
	} {
		er := engineRead(text, chatActions, opt)
		h := engineHint(&er)
		if er.Action == "" || h == "" {
			t.Fatalf("%q: no reading", text)
		}
		for _, d := range []string{"08031234567", "0123456789", "8031234567"} {
			if strings.Contains(h, d) {
				t.Errorf("%q: hint shows %s: %q", text, d, h)
			}
		}
		if er.Action != "staff.give" {
			continue
		}
		// The task's words hold both numbers: as the model sees them.
		masked := maskForModel(text)
		for ph := range masked.Numbers {
			if !strings.Contains(h, ph) {
				t.Errorf("%q: hint %q without the message's own %s", text, h, ph)
			}
		}
	}
	// Digits the message's placeholders do not hold are left out.
	if got := hintMasked(maskForModel("hello"), "call 08031234567"); strings.Contains(got, "0803") {
		t.Errorf("unmatched digits shown: %q", got)
	}
}

// A title is no one's first name: "Mama Ngozi" is not the customer Mama
// Tunde, "Alhaji Bello" not Alhaji Musa.
func TestKnownFirstNameSkipsTitles(t *testing.T) {
	for name, want := range map[string]string{"mama tunde": "", "Alhaji Musa": "", "Chief Okoro": "", "Mrs Ade": "", "Musa Bello": "Musa", "Ada": ""} {
		if got := strings.Join(knownFirstName(name), ","); got != want {
			t.Errorf("knownFirstName(%q) = %q, want %q", name, got, want)
		}
	}
	opt := understanding.Options{Known: knownPeople(knownCustomer, "mama tunde", "alhaji musa")}
	for text, want := range map[string]string{
		"Mama Ngozi owes 3k":          "Mama Ngozi",
		"send Mama Ngozi her balance": "Mama Ngozi",
		"Mama Tunde owes 4,500":       "mama tunde",
	} {
		er := engineRead(text, chatActions, opt)
		if !strings.EqualFold(er.Values["who"], want) {
			t.Errorf("%q: who %q, want %q", text, er.Values["who"], want)
		}
	}
	if er := engineRead("Alhaji Bello paid 5k", chatActions, opt); strings.EqualFold(er.Values["who"], "Alhaji") || strings.EqualFold(er.Values["who"], "alhaji musa") {
		t.Errorf("Alhaji Bello read as %q", er.Values["who"])
	}
}

// One word of a person's name with another name written after it is
// someone else: "Musa Ibrahim" is not the rider Musa Bello.
func TestKnownNotSomeoneElse(t *testing.T) {
	opt := understanding.Options{Known: knownPeople(knownRider, "Musa Bello", "Kunle Ade")}
	if er := engineRead("give TK-A1B2C3 to Musa Ibrahim", chatActions, opt); er.Values["rider"] != "" || er.Sure {
		t.Errorf("Musa Ibrahim: %v sure %v", er.Values, er.Sure)
	}
	if er := engineRead("give TK-A1B2C3 to Musa Bello", chatActions, opt); er.Values["rider"] != "Musa Bello" || !er.Sure {
		t.Errorf("Musa Bello: %v sure %v", er.Values, er.Sure)
	}
	if er := engineRead("give TK-A1B2C3 to Kunle ASAP", chatActions, opt); er.Values["rider"] != "Kunle Ade" {
		t.Errorf("Kunle ASAP: %v", er.Values)
	}
}

// One of the team who also rides is found as either.
func TestKnownOfSeveralKinds(t *testing.T) {
	opt := understanding.Options{Known: append(knownPeople(knownStaff, "Kunle Ade"), knownPeople(knownRider, "Kunle Ade")...)}
	if er := engineRead("give TK-A1B2C3 to Kunle", chatActions, opt); er.Action != "riders.give" || er.Values["rider"] != "Kunle Ade" || !er.Sure {
		t.Errorf("rider: %s %v sure %v", er.Action, er.Values, er.Sure)
	}
	if er := engineRead("tell Kunle to sweep the shop", chatActions, opt); er.Action != "staff.give" || er.Values["who"] != "Kunle" || !er.Sure {
		t.Errorf("staff: %s %v sure %v", er.Action, er.Values, er.Sure)
	}
	an := understanding.Read("Kunle", opt)
	if e := an.All(understanding.KindKnown); len(e) != 1 || !understanding.OfKind(e[0], []string{knownRider}) || !understanding.OfKind(e[0], []string{knownStaff}) {
		t.Errorf("found %+v", e)
	}
}

// Two values of one field said: neither picked, whatever the map's order.
func TestSaidTwoValuesUnsure(t *testing.T) {
	opt := understanding.Options{Known: []understanding.Known{{ID: "Jollof rice", Kind: knownProduct, Name: "Jollof rice"},
		{ID: "Fried rice", Kind: knownProduct, Name: "Fried rice"}}}
	for range 30 {
		er := engineRead("TK-A1B2C3 ready, delivered by 5", chatActions, opt)
		if er.Values["to"] != "" || er.Sure || !slices.Contains(er.Unsure, "to") {
			t.Fatalf("ready and delivered: %v sure %v", er.Values, er.Sure)
		}
		er = engineRead("hide jollof rice, bring back fried rice", chatActions, opt)
		if er.Values["do"] != "" || er.Sure {
			t.Fatalf("hide and show: %v sure %v", er.Values, er.Sure)
		}
	}
}

// An order's reference is two letters, a dash and six with a digit, or
// written in capitals; never a word with a dash.
func TestOrderRefs(t *testing.T) {
	for text, want := range map[string]string{
		"send 5k to my co-worker Kunle": "", "re-checks done": "", "give TK-A1B2C3 to Kunle": "TK-A1B2C3",
		"send order ad-57xjp9 with Musa": "AD-57XJP9", "TK-ABCDEF is ready": "TK-ABCDEF", "x-ray TK-A1B2C3": "TK-A1B2C3",
	} {
		if got := strings.Join(orderRefs(text), ","); got != want {
			t.Errorf("orderRefs(%q) = %q, want %q", text, got, want)
		}
	}
}

// The model's value for one of the business's own is taken only when the
// message itself names that one.
func TestBusinessThingNamedByMessage(t *testing.T) {
	riders := knownPeople(knownRider, "Musa Bello", "Musa Ibrahim", "Kunle Ade")
	give, _ := chatActionByID("riders.give")
	for _, c := range []struct {
		text, model, want string
	}{
		{"give TK-A1B2C3 to Musa", "Musa Bello", ""},
		{"give TK-A1B2C3 to Musa", "Ibrahim", ""},
		{"give TK-A1B2C3 to the new guy", "Kunle Ade", ""},
		{"give TK-A1B2C3 to Musa Bello", "Musa Bello", "Musa Bello"},
		{"give TK-A1B2C3 to Musa Bello", "Musa", "Musa Bello"},
		{"give TK-A1B2C3 to Kunle", "Kunle Ade", "Kunle Ade"},
		{"give TK-A1B2C3 to Ibrahim", "Musa Ibrahim", "Musa Ibrahim"},
	} {
		an := understanding.Read(c.text, understanding.Options{Known: riders})
		got, _ := groundValues(an, give, map[string]string{"ref": "TK-A1B2C3", "rider": c.model}, riders)
		if got["rider"] != c.want {
			t.Errorf("%q, model %q: rider %q, want %q", c.text, c.model, got["rider"], c.want)
		}
	}
	products := []understanding.Known{{ID: "Jollof rice", Kind: knownProduct, Name: "Jollof rice"}, {ID: "Indomie", Kind: knownItem, Name: "Indomie"}}
	price, _ := chatActionByID("products.price")
	an := understanding.Read("change jollof price to 2500", understanding.Options{Known: products})
	if got, _ := groundValues(an, price, map[string]string{"name": "Indomie", "price": "2500"}, products); got["name"] != "" {
		t.Errorf("a product the message does not name: %v", got)
	}
}

// The model's answer is checked against what the engine read for the
// message, not read again.
func TestGroundModelReusesKnown(t *testing.T) {
	riders := knownPeople(knownRider, "Kunle Ade")
	text := "give TK-A1B2C3 to the new guy"
	er := engineRead(text, chatActions, understanding.Options{Known: riders})
	er.known, er.knownKinds = riders, []string{knownRider}
	give, _ := chatActionByID("riders.give")
	s := &Server{}
	got, refused := s.groundModel(context.Background(), &chat{engine: &er}, text, give, map[string]string{"ref": "TK-A1B2C3", "rider": "Kunle Ade"})
	if got["rider"] != "" || !slices.Contains(refused, "rider") {
		t.Errorf("rider %q refused %v: the riders read for the message were not used", got["rider"], refused)
	}
}

// Only what is said as meant has the business's own read for it.
func TestEngineSaidGates(t *testing.T) {
	for _, text := range []string{
		"don't give TK-A1B2C3 to Kunle",
		"should I give TK-A1B2C3 to Kunle?",
		"send it to Kunle",
		"send 5k to Kunle for TK-A1B2C3",
		"TK-A1B2C3 will be ready tomorrow",
		"what did Tunde say?",
	} {
		said := engineSaid(understanding.Read(text, understanding.Options{}), chatActions)
		if kinds := knownKindsFor(said); slices.Contains(kinds, knownRider) || slices.Contains(kinds, knownStaff) {
			var ids []string
			for _, a := range said {
				ids = append(ids, a.ID)
			}
			t.Errorf("%q: reads %v for %v", text, kinds, ids)
		}
	}
	if said := engineSaid(understanding.Read("give TK-A1B2C3 to Kunle", understanding.Options{}), chatActions); !slices.Contains(knownKindsFor(said), knownRider) {
		t.Error("an order given to a rider reads the riders")
	}
}

// A booking's reference has an order's shape: the commands the engine's
// order actions end in refuse a booking with words of their own (a rider
// is given orders only; a booking is never readied), so the engine leaves
// it to them.
func TestBookingRefLeftToCommands(t *testing.T) {
	if why := dispatch.ReadyReason(storefront.Order{Kind: "booking", Fulfilment: "delivery", Status: "accepted"}); why != "only orders are delivered" {
		t.Errorf("a booking given to a rider: %q", why)
	}
}

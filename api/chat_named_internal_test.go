package api

import (
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// namedShort is a sentence read, in short, for the tables below.
func namedShort(n namedSaid) string {
	p := []string{n.Do}
	if n.Say != "" {
		return "say:" + n.Say
	}
	if n.Of.Booking {
		p = append(p, "booking")
	}
	if n.Of.Newest {
		p = append(p, "newest")
	}
	if n.Of.Oldest {
		p = append(p, "oldest")
	}
	if n.Of.Today {
		p = append(p, "today")
	}
	if n.Of.Ref != "" {
		p = append(p, n.Of.Ref)
	}
	p = append(p, n.Of.Terms...)
	if n.Do == namedGot || n.Do == namedBook {
		p = append(p, "who="+n.Who)
	}
	if n.Rider != "" {
		p = append(p, "rider="+n.Rider)
	}
	for _, x := range []string{n.Phone, n.Areas, n.How, n.When} {
		if x != "" {
			p = append(p, x)
		}
	}
	return strings.Join(p, "|")
}

// VT5: whose order, booking or rider, and what is to be done.
func TestNamedReads(t *testing.T) {
	for said, want := range map[string]string{
		"what orders do I have":                      "say:orders",
		"any new orders":                             "say:orders",
		"any new order?":                             "say:orders",
		"show me my orders":                          "say:orders",
		"which orders are pending":                   "say:orders",
		"what orders do I have today":                "say:orders today",
		"today's orders":                             "say:orders today",
		"who ordered today":                          "say:orders today",
		"how many orders did we get this week":       "say:orders this week",
		"how many orders came in yesterday?":         "say:orders yesterday",
		"how many orders do we have":                 "say:orders open",
		"show me Bola's order":                       "show|Bola",
		"where is Bola's order":                      "show|Bola",
		"is Bola's order ready?":                     "show|Bola",
		"has Bola's order been delivered?":           "show|Bola",
		"has Bola paid for her order?":               "show|Bola",
		"what did Bola order?":                       "show|Bola",
		"open the last order":                        "show|newest",
		"what's in TK-A1B2C3":                        "show|TK-A1B2C3",
		"Bola's order is ready":                      "ready|Bola",
		"Bola order don ready":                       "ready|Bola",
		"abeg the last order don ready o":            "ready|newest",
		"the jollof rice order is ready":             "ready|jollof rice",
		"the order for Mama Ngozi is ready":          "ready|Mama Ngozi",
		"Bola's order of jollof rice is now ready":   "ready|Bola|jollof rice",
		"mark Bola's order as ready":                 "ready|Bola",
		"I don finish Bola's order":                  "ready|Bola",
		"tell Bola her order is ready":               "ready|Bola",
		"let Bola know that her order is ready":      "ready|Bola",
		"Bola's order has been delivered":            "delivered|Bola",
		"we have delivered Bola's order":             "delivered|Bola",
		"mark the first order as delivered":          "delivered|oldest",
		"Musa has delivered the order":               "delivered|rider=Musa",
		"Musa don deliver Bola's order":              "delivered|Bola|rider=Musa",
		"Musa has collected the order":               "got|who=Musa",
		"Bola came and collected her order":          "",
		"Bola has picked up her order":               "got|who=Bola",
		"Bola has paid for the order":                "paid|Bola",
		"Bola paid cash for her order":               "paid|Bola|cash",
		"Bola has paid for her order by transfer":    "paid|Bola|transfer",
		"mark Bola's order as paid in cash":          "paid|Bola|cash",
		"Bola's order has been paid for":             "paid|Bola",
		"refund Bola's order":                        "refund|Bola",
		"refund Bola":                                "refund|Bola",
		"give Bola her money back":                   "refund|Bola",
		"accept the new order":                       "accept",
		"accept Bola's order":                        "accept|Bola",
		"decline the last order":                     "decline|newest",
		"don't accept Bola's order":                  "decline|Bola",
		"cancel Bola's order":                        "cancel|Bola",
		"please cancel the order for Bola":           "cancel|Bola",
		"Bola wants to cancel her order":             "cancel|Bola",
		"Bola has cancelled her booking":             "cancel|booking|Bola",
		"give Bola's order to Musa":                  "give|Bola|rider=Musa",
		"assign the last order to my rider Musa":     "give|newest|rider=Musa",
		"send Bola's order to any rider":             "give|Bola|rider=any rider",
		"find a rider for Bola's order":              "give|Bola|rider=any rider",
		"let Musa carry Bola's order":                "give|Bola|rider=Musa",
		"tell Musa to deliver the jollof rice order": "give|jollof rice|rider=Musa",
		"send Musa with Bola's order":                "give|Bola|rider=Musa",
		"take the order back from Musa":              "back|rider=Musa",
		"take back Bola's order":                     "back|Bola",
		"take Bola's order from Musa":                "back|Bola|rider=Musa",
		"Musa can't deliver Bola's order again":      "back|Bola|rider=Musa",
		"who is free to deliver":                     "say:free riders",
		"which riders are free now?":                 "say:free riders",
		"any free rider?":                            "say:free riders",
		"who can deliver this order":                 "say:free riders",
		"show me my riders":                          "say:riders",
		"what deliveries do we have today":           "say:deliveries",
		"which orders are out for delivery":          "say:deliveries",
		"offer all my orders to riders":              "say:turn on deliveries",
		"where is Musa":                              "rider|rider=Musa",
		"where Musa dey":                             "rider|rider=Musa",
		"is Musa free?":                              "rider|rider=Musa",
		"add Sule as a rider 08031110099":            "add|rider=Sule|08031110099",
		"add Sule Garba as a rider, his number is 0803 111 0099, he covers Lekki": "add|rider=Sule Garba|0803 111 0099|Lekki",
		"add a new rider called Sule 08031110099":                                 "add|rider=Sule|08031110099",
		"add Sule as a rider":                            "add|rider=Sule",
		"what bookings do I have today":                  "say:bookings today",
		"show me my bookings":                            "say:bookings",
		"any bookings for tomorrow?":                     "say:bookings @tomorrow",
		"tomorrow's appointments":                        "say:bookings @tomorrow",
		"who is coming tomorrow":                         "say:bookings @tomorrow",
		"who is coming on Saturday?":                     "say:bookings @sat",
		"show me Bisi's booking":                         "show|booking|Bisi",
		"move Bisi's booking to 3pm":                     "move|booking|Bisi|3pm",
		"reschedule Bisi to Friday 2pm":                  "move|booking|Bisi|Friday 2pm",
		"shift the haircut appointment to tomorrow by 4": "move|booking|haircut|tomorrow by 4",
		"cancel Bisi's booking":                          "cancel|booking|Bisi",
		"Bisi is not coming again":                       "cancel|booking|Bisi",
		"Bisi didn't show up":                            "noshow|booking|Bisi",
		"Bisi no come":                                   "noshow|booking|Bisi",
		"Bisi was a no-show":                             "noshow|booking|Bisi",
		"I'm not working on Saturday":                    "say:off @sat",
		"we are closed tomorrow":                         "say:off @tomorrow",
		"take Saturday off":                              "say:off @sat",
		"don't take bookings on Friday":                  "say:off @fri",
		"book Bisi for a haircut on Friday 2pm":          "book|who=Bisi",
		"make an appointment for Bisi tomorrow":          "book|who=Bisi",
	} {
		if i := strings.Index(want, "@"); i >= 0 {
			d, ok := namedDay(want[i+1:], time.Now())
			if !ok {
				t.Fatal(want)
			}
			want = want[:i] + d
		}
		n, ok := readNamed(said)
		got := ""
		if ok {
			got = namedShort(n)
		}
		if got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
}

// What is not said of an order, a rider or a booking of the business, or
// has not happened, is left to the other readers.
func TestNamedLeaves(t *testing.T) {
	for _, said := range []string{
		"my order from Dangote is ready", "cancel my order from Dangote", "when Bola's order is ready tell her",
		"if Bola's order is ready call me", "Bola's order is not ready", "Bola's order is almost ready", "Bola's order will be ready soon",
		"I want to order rice", "Ada paid 5000", "Bola paid 5,000 for her order", "sold 2 bags of rice to Bola", "I have paid for the order",
		"spent 5k on delivery", "in order to sell more rice", "give Musa 5000", "send 5k to Musa", "send 45k to @chidi for delivery", "send ₦5,000 to @chidi for a delivery", "send 5000 naira to Musa for the delivery", "take 2 bags of rice from the store",
		"move 5 bags to the shop", "add a rider clause", "cancel that", "cancel", "remove the last one", "how much did we make today",
		"who is coming to the party", "book a flight for Friday", "the rice is ready", "we are closed", "Bola and Ada's orders are ready",
		"tell Bola to pay", "how many bags did we sell this week", "order 5 bags of rice from Dangote", "who paid today", "count the orders and the bags",
		"pay Musa for the delivery", "Bola ordered 5 bags of rice", "undo that", "Musa is my cousin", "remind Bola about her order",
	} {
		if n, ok := readNamed(said); ok && n.Sure {
			t.Errorf("%q was read: %s", said, namedShort(n))
		}
	}
}

func TestNamedWhen(t *testing.T) {
	now := time.Date(2026, 3, 11, 10, 0, 0, 0, storefront.Lagos) // a Wednesday
	was := time.Date(2026, 3, 13, 11, 30, 0, 0, storefront.Lagos)
	for said, want := range map[string]string{
		"3pm": "2026-03-13 15:00", "3": "2026-03-13 15:00", "10": "2026-03-13 10:00", "3 o'clock": "2026-03-13 15:00", "half past 2": "2026-03-13 14:30",
		"2:30": "2026-03-13 14:30", "9 in the morning": "2026-03-13 09:00", "noon": "2026-03-13 12:00", "Saturday": "2026-03-14 11:30",
		"tomorrow by 4": "2026-03-12 16:00", "Friday 2pm": "2026-03-13 14:00", "next Friday at 2pm": "2026-03-20 14:00", "the 25th": "2026-03-25 11:30",
		"dec 24": "2026-12-24 11:30", "24 dec 9am": "2026-12-24 09:00", "Monday at 10:15 am": "2026-03-16 10:15",
		"another day": "", "later": "", "": "", "25pm": "", "3:75": "",
	} {
		got := ""
		if at, ok := namedWhen(said, was, now); ok {
			got = at.In(storefront.Lagos).Format("2006-01-02 15:04")
		}
		if got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
}

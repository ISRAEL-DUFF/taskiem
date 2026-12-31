package api

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// What a speech service writes is read as people type it (VT1): its full
// stops, small numbers in words, thousands with no comma, other signs for
// naira.
func TestVoiceToRead(t *testing.T) {
	for in, want := range map[string]string{
		"Cash in 50k.":          "Cash in 50k",
		"Pay Tunde 13,000.":     "Pay Tunde 13,000",
		"Spent 5,000 on fuel..": "Spent 5,000 on fuel",
		"Who owes me?":          "Who owes me?",
		"Remind me at 8 a.m.":   "Remind me at 8 a.m.",
		"Sold 2 bags of rice at 45k each. Transfer.":          "Sold 2 bags of rice at 45k each, Transfer",
		"Sold four mudu of garri for 3,200 cash.":             "Sold 4 mudu of garri for 3,200 cash",
		"Two bags of rice spoilt":                             "2 bags of rice spoilt",
		"Sold one bag of rice on credit to Bisi":              "Sold 1 bag of rice on credit to Bisi",
		"Sold three wigs for 90,000":                          "Sold 3 wigs for 90,000",
		"Invoice Bisi two cakes at 5,000 and delivery 1,500.": "Invoice Bisi 2 cakes at 5,000 and delivery 1,500",
		"Sold 2 bags of rice for 90,000 naira cash.":          "Sold 2 bags of rice for ₦90,000 cash",
		"Buy 500 naira airtime for 08031234567":               "Buy 500 naira airtime for 08031234567",
		"Sold Seven Up 500 cash":                              "Sold Seven Up 500 cash",
		"The big one is finished":                             "The big one is finished",
		"Bisi is owing me 15000 for rice":                     "Bisi is owing me 15,000 for rice",
		"We owe Dangote 400000":                               "We owe Dangote 400,000",
		"Her number is 08031234567":                           "Her number is 08031234567",
		"My account number 401234":                            "My account number 401234",
		"Opened in 2026":                                      "Opened in 2026",
		"Order TK-4050 is ready":                              "Order TK-4050 is ready",
		"Bisi owes me ₤5,000":                                 "Bisi owes me ₦5,000",
		"Spent $5,000 on fuel":                                "Spent ₦5,000 on fuel",
	} {
		if got := voiceToRead(in); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
	if !voiceOtherMoney("Spent $5,000 on fuel") || voiceOtherMoney("Spent ₤5,000 on fuel") || voiceOtherMoney("Sold 2 pounds of beef 5,000") {
		t.Error("only a sign people use here is another country's money")
	}
}

// A sale is read from where it was sold; one told straight is as it was
// said, and of two figures neither is made money (VF9).
func TestVoiceSale(t *testing.T) {
	for in, want := range map[string]string{
		"I went to the bank and sold 2 bags of rice for 90k": "I sold 2 bags of rice for 90k",
		"The customer wanted 3 but I sold 2 bags for 90k":    "I sold 2 bags for 90k",
		"I sold the last 2 bags of rice for 90k":             "I sold 2 bags of rice for 90k",
		"I sold like 2 bags of rice this morning for 90k":    "I sold 2 bags of rice this morning for 90k",
		"I sold rice and beans for 90k":                      "I sold rice and beans for 90k",
		"2 bags of rice sold for 90k":                        "2 bags of rice sold for 90k",
		"Rice and beans sold for 90k":                        "Rice and beans sold for 90k",
	} {
		if got := voiceSale(in); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
	if got := voiceToRead("spent four thousand five hundred on diesel for 3 generators"); got != "spent 4500 on diesel for 3 generators" {
		t.Errorf("one of two figures made money: %q", got)
	}
}

// Every way of saying a thing did not happen, with every record made at
// once (VT1 vt-happened): none is taken for done. What was done is.
func TestVoiceNotDone(t *testing.T) {
	bare := map[string][2]string{ // the verb to be, and done
		"sales.sell":   {"sell 2 bags of rice for 90,000 cash", "sold 2 bags of rice for 90,000 cash"},
		"money.spent":  {"spend 5,000 on fuel", "spent 5,000 on fuel"},
		"money.cash":   {"put cash in 50,000", "took cash out 50,000"},
		"owe.paid":     {"pay me 2,000 cash", "paid me 2,000 cash"},
		"owe.add":      {"owe me 5,000", "owed me 5,000"},
		"stock.add":    {"receive 20 cartons of Indomie", "received 20 cartons of Indomie"},
		"stock.adjust": {"use 2 bags of rice", "used 2 bags of rice"},
		"stock.count":  {"count 18 bags of rice", "counted 18 bags of rice"},
		"buying.got":   {"receive the order", "received the order"},
		"school.pay":   {"pay 20,000 for Tobi", "paid 20,000 for Tobi"},
	}
	for id := range voiceAtOnce {
		v, ok := bare[id]
		if !ok || voiceVerbs[id] == "" {
			t.Fatalf("%s is recorded at once, with no words here for when it did not happen", id)
		}
		for _, not := range []string{"I will ", "We'll ", "I want to ", "I wan ", "I go ", "I dey go ", "I need to ", "I have to ", "I must ", "I plan to ", "I'm going to ", "I'm gonna ",
			"I hope to ", "I'm about to ", "I might ", "I could ", "I for ", "I'm supposed to ", "I tried to ", "I didn't ", "I couldn't ", "I can't ", "I never ", "If I ", "Unless we ",
			"I will go there and ", "Let me ", "E remain small make I ", "Once I "} {
			if id == "owe.add" && strings.HasSuffix(not, "and ") {
				continue // no one says it
			}
			if s := not + v[0]; !voiceNotDone(s, id) {
				t.Errorf("%s: %q taken for done", id, s)
			}
		}
		for _, not := range []string{"I almost ", "I nearly ", "I should have ", "I would have ", "I haven't ", "I wish I ", "If I ", "I for don "} {
			if s := not + v[1]; !voiceNotDone(s, id) {
				t.Errorf("%s: %q taken for done", id, s)
			}
		}
		if s := "I " + v[0] + " tomorrow"; !voiceNotDone(s, id) && id != "owe.add" {
			t.Errorf("%s: %q taken for done", id, s)
		}
		for _, did := range []string{"I ", "We just ", "Today I ", "I went to the bank and ", "I have ", "I don ", "He wanted more but I ", "I want to record that I ", "I had already "} {
			if s := did + v[1]; voiceNotDone(s, id) {
				t.Errorf("%s: %q not taken for done", id, s)
			}
		}
	}
	for s, id := range map[string]string{
		"sold 2 bags of rice for 90,000 on credit to Bisi, she will pay tomorrow": "sales.sell",
		"1 can sold for 500 cash":                    "sales.sell",
		"I sell 2 bags of rice for 90,000 cash":      "sales.sell",
		"Bisi paid me 2,000 cash so I will buy fuel": "owe.paid",
		"Bisi owes me 5,000, she will pay on Friday": "owe.add",
	} {
		if voiceNotDone(s, id) {
			t.Errorf("%q not taken for done", s)
		}
	}
	if !voiceOnePlan("I will sell 2 bags for 90,000", "spend 5,000 on fuel") || voiceOnePlan("I will sell 2 bags", "I spent 5,000 on fuel") || voiceOnePlan("I sold 2 bags", "spend 5,000 on fuel") {
		t.Error("a plan goes on over \"and\" only with a verb of no one's")
	}
}

// Whose debt, and money that came from someone (VT1 vt-direction,
// vt-received).
func TestWhoOwesAndMoneyFrom(t *testing.T) {
	for s, want := range map[string]bool{
		"We owe Bisi 40,000": true, "I dey owe Bisi 2k": true, "I'm owing Bisi 3,000": true, "Bisi, I owe her 3,000": true, "I still owe Bisi 3,000": true,
		"Bisi owes me 5,000": false, "Bisi owes us 5,000": false, "Bisi is owing me 5,000": false, "Bisi dey owe me 5,000": false, "how much do I owe Bisi": false,
	} {
		if got := iOwe(s); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
	for s, want := range map[string]struct {
		who  string
		kobo int64
		how  string
	}{
		"Received 50,000 from Bisi":          {"Bisi", 5000000, ""},
		"I received 50,000 naira from Bisi":  {"Bisi", 5000000, ""},
		"We received 50k from Bisi cash":     {"Bisi", 5000000, "cash"},
		"got 2,000 transfer from Mama Tunde": {"Mama Tunde", 200000, "transfer"},
		"Received 20 bags from Dangote":      {},
		"received 500 from Bisi cash":        {"Bisi", 50000, "cash"},
		"Received ₦500 from Bisi":            {"Bisi", 50000, ""},
		"Received 15 from Bisi":              {},
		"Received 100 from Dangote":          {},
		"Received 50 cartons of Indomie":     {},
		"Received 1,000 sachets from Bisi":   {},
	} {
		who, kobo, how, ok := moneyFrom(s)
		if who != want.who || kobo != want.kobo || how != want.how || ok != (want.who != "") {
			t.Errorf("%q: %q %d %q %v", s, who, kobo, how, ok)
		}
	}
}

// The day a record was said to be of (VT1 vt-day); said on Thursday 24
// December 2026.
func TestVoiceDay(t *testing.T) {
	said := time.Date(2026, 12, 24, 15, 0, 0, 0, storefront.Lagos)
	for in, want := range map[string]struct{ rest, phrase, on string }{
		"Yesterday I sold 2 rice 90,000":           {"I sold 2 rice 90,000", "yesterday", "2026-12-23"},
		"Sold 2 rice 90,000 cash yesterday":        {"Sold 2 rice 90,000 cash", "yesterday", "2026-12-23"},
		"On Monday, I spent 5,000 on fuel":         {"I spent 5,000 on fuel", "on monday", "2026-12-21"},
		"Last Thursday I spent 5,000 on fuel":      {"I spent 5,000 on fuel", "last thursday", "2026-12-17"},
		"I spent 5,000 on fuel 3 days ago":         {"I spent 5,000 on fuel", "3 days ago", "2026-12-21"},
		"The day before yesterday I sold 1 rice":   {"I sold 1 rice", "the day before yesterday", "2026-12-22"},
		"Last week I sold 1 rice":                  {"I sold 1 rice", "last week", ""},
		"On the 5th I sold 1 rice":                 {"I sold 1 rice", "on the 5th", ""},
		"Today I sold 1 rice":                      {"Today I sold 1 rice", "", ""},
		"Sold 1 rice to the man that came at noon": {"Sold 1 rice to the man that came at noon", "", ""},
	} {
		rest, phrase, on := voiceDay(in, said)
		day := ""
		if !on.IsZero() {
			day = on.In(storefront.Lagos).Format("2006-01-02")
		}
		if rest != want.rest || phrase != want.phrase || day != want.on {
			t.Errorf("%q: %q, %q, %q", in, rest, phrase, day)
		}
	}
}

// A total far from the usual price, and what it most likely was (VT1
// vt-odd-price); a discount, or a price put up, is neither.
func TestVoiceOddPrice(t *testing.T) {
	prices := map[string]int64{"rice": 4500000}
	for _, c := range []struct {
		qty, naira int64
		odd        bool
		meant      int64
	}{
		{1, 45, true, 45000}, {2, 90, true, 90000}, {1, 4500, true, 45000}, {1, 4500000, true, 45000}, {6, 45000, true, 270000},
		{1, 45000, false, 0}, {2, 80000, false, 0}, {2, 65000, false, 0}, {2, 45000, true, 90000}, {4, 45000, true, 180000}, {1, 60000, false, 0}, {1, 7, true, 0},
	} {
		k := c.naira * 100
		odd, meant := voiceOddPrice(&saleChat{Lines: []stock.SaleLine{{ItemID: "rice", Quantity: c.qty}}, AmountKobo: &k}, prices)
		if odd != c.odd || meant != c.meant*100 {
			t.Errorf("%d for %d: %v %d", c.qty, c.naira, odd, meant/100)
		}
	}
	k := int64(4500)
	if odd, _ := voiceOddPrice(&saleChat{Lines: []stock.SaleLine{{ItemID: "unlisted:gele", Quantity: 1}}, AmountKobo: &k}, prices); odd {
		t.Error("a thing with no price was judged")
	}
}

// A small price is never dropped for the item's own (typed or said).
func TestSmallPriceIsKept(t *testing.T) {
	for in, want := range map[string]string{
		"I sold 1 bag of rice for 45 cash":              "45",
		"We sold 1 bag of rice for 45 transfer":         "45",
		"I sold 1 bag of rice for 45 on credit to Bisi": "45",
		"I sold 1 bag of rice for 45 to Bisi on credit": "45",
		"I sold 1 bag of rice on credit to Bisi":        "",
		"I sold 3 sweets at 20 each cash":               "60",
		"I sold 2 bags of rice for 90,000 cash":         "90000",
		"I sold 2 bags of rice cash":                    "",
		"I sold 2 sachets of pure water for cash":       "",
	} {
		if got := engineRead(in, chatActions, understanding.Options{}); got.Action != "sales.sell" || got.Values["amount"] != want {
			t.Errorf("%q: %s %v, want %q", in, got.Action, got.Values, want)
		}
	}
	for _, in := range []string{"I sold 1 bag of rice 45 cash", "I sold 1 iphone 13 cash"} {
		if got := engineRead(in, chatActions, understanding.Options{}); got.Values["amount"] != "" || !slices.Contains(got.Unsure, "amount") {
			t.Errorf("%q: %v unsure %v, want the amount asked", in, got.Values, got.Unsure)
		}
	}
}

// The figure an answer shows ends at its number, not at the sentence's
// comma.
func TestVoiceFigureNoComma(t *testing.T) {
	for in, want := range map[string]string{
		"Sales today: ₦351,500, up 12% on last Thursday": "₦351,500",
		"You made ₦900, all of it cash":                  "₦900",
		"₦1,234,567.50.":                                 "₦1,234,567.50",
	} {
		if got := voiceFigure.FindString(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

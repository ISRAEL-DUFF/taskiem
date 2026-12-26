package api

import (
	"strings"
	"testing"
	"time"
)

func everydayTestWorld() everydayWorld {
	items := []everydayItem{{"Rice", "bag", 4500000}, {"Indomie", "carton", 900000}, {"Garri", "mudu", 80000}}
	return everydayWorld{
		items: func() []everydayItem { return items },
		owing: func() []string { return []string{"Bisi", "Ada Obi"} },
		has: func(n string) bool {
			for _, i := range items {
				if strings.EqualFold(i.Name, n) {
					return true
				}
			}
			return false
		},
	}
}

// A whole sentence of a known shape is the chat's command for it (VT3).
func TestEverydayShapes(t *testing.T) {
	w := everydayTestWorld()
	for _, x := range []struct {
		said, say string
		tap       bool
	}{
		{"I bought fuel 5k", "spent 5,000 on fuel", false},
		{"I buy fuel for gen 5k", "spent 5,000 on fuel for gen", false},
		{"transport 2,000", "spent 2,000 on transport", true},
		{"I paid the electrician 15k", "spent 15,000 on the electrician", false},
		{"paid shop rent 250 thousand", "spent 250,000 on shop rent", false},
		{"I took 200,000 to the bank", "cash out 200,000 for bank deposit", false},
		{"Sold two bags of rice to Bisi for ninety thousand naira. She paid by transfer.", "Sold 2 bags of rice for 90000 transfer", false},
		{"indomie don finish", "count indomie 0", true},
		{"rat ate one bag of rice", "adjust rice -1 bag lost: rat ate it", false},
		{"Bisi has paid everything, cash", "Bisi paid all they owe cash", false},
		{"Papa Nkechi dey owe me 8k", "Papa Nkechi owes 8,000", false},
		{"how much Bisi dey owe me", "how much does Bisi owe", false},
		{"remind everybody owing me", "remind everyone who owes me", false},
		{"who dey owe me money", "who owes me", false},
		{"how many invoices are unpaid", "unpaid invoices", false},
		{"wetin we sell today", "what sold today", false},
		{"what sold the most this week", "best sellers this week", false},
		{"how much came in by transfer today", "money in today transfer", false},
		{"who paid me today", "who paid today", false},
		{"what have we used on fuel this week?", "spent on fuel: this week", false},
		{"who sold the most today", "who sold: today", false},
		{"what did Tunde sell today", "what sold by Tunde: today", false},
		{"Tunde's sales this week", "what sold by Tunde: this week", false},
		{"today's sales", "what sold today", false},
		{"add new item Milo 20 tins", "add 20 tins of Milo", true},
		{"remind Bisi", "remind Bisi to pay", false},
		{"Bisi paid her invoice by transfer", "Bisi paid the invoice transfer", false},
	} {
		r, ok := everyday(x.said, w)
		if !ok || r.Say != x.say || r.Tap != x.tap {
			t.Errorf("%q: %v %+v, want %q", x.said, ok, r, x.say)
		}
	}
	for _, s := range []string{
		"I will buy fuel 5k tomorrow", "I wan buy fuel 5k", "if I buy fuel 5k", "I didn't pay the electrician 15k", "we no buy fuel 5k", "I almost bought fuel 5k",
		"I bought 10 bags of rice 400k", "transport to Lagos is 5k", "how much VAT do I owe", "should I pay the electrician 15k?", "pay payroll now", "remind Chuks", "add Kemi as cashier 08035550001", "add product Front door mat 3,000", "add dish Puff puff 500", "we bought from Dangote 100,000", "add new product Milo 2,000", "what did rice sell today",
	} {
		if r, ok := everyday(s, w); ok {
			t.Errorf("%q read as %+v", s, r)
		}
	}
}

// A sentence's parts make a command, always shown first when it changes
// the books.
func TestEverydayParts(t *testing.T) {
	w := everydayTestWorld()
	for said, say := range map[string]string{
		"Rice, one bag, forty-five thousand, cash":                                          "sold 1 bag Rice 45,000 cash",
		"Na transfer Blessing use buy am, two carton Indomie, 18k":                          "sold 2 carton Indomie 18,000 transfer",
		"We did one and a half bags of rice today, cash, 67,500.":                           "sold 1 bags Rice, 1 half bag of Rice 67,500 cash",
		"Mama Tunde bought 2 bags of rice, she paid 50k and will pay the balance on Friday": "sold 2 bags Rice 90,000 on credit to Mama Tunde, paid 50,000 cash",
		"Iya Basira don pay 20k out of 45 for the bag of rice wey she carry, na cash":       "sold 1 bag Rice 45,000 on credit to Iya Basira, paid 20,000 cash",
		"Bisi just give me two thousand from the money wey she dey owe, na cash.":           "Bisi paid 2,000 cash",
		"She finally cleared it, Bisi, all six thousand, cash in my hand.":                  "Bisi paid 6,000 cash",
		"That one thousand naira invoice, Bisi has settled it, POS.":                        "Bisi paid 1,000",
		"Make an invoice for Halima, 20 mudu garri.":                                        "invoice Halima 20 Garri at ₦800",
		"Pay Tunde fifty thousand, his salary.":                                             "pay Tunde 50,000",
		"Dangote is asking for his money, 150,000, please pay him today.":                   "pay Dangote 150,000",
		"I've paid Dangote for the last supply, three hundred thousand, transfer.":          "spent 300,000 on the last supply (Dangote)",
		"I lent Chuks seven thousand from the shop, he'll return it month end.":             "Chuks owes 7,000 for money lent",
		"Okay, the woman that sweeps the shop, I settled her, one thousand five.":           "spent 1,500 on the woman that sweeps the shop",
		"So this guy came, took a carton of Indomie for nine five, paid on POS.":            "sold 1 carton Indomie 9,500 pos",
		"Okay, stock count. Rice 92 bags, garri 71 mudu, Indomie is 64.":                    "count Rice 92, Garri 71, Indomie 64",
		"One of my customers is owing me 4,500, I need you to put it down.":                 "someone owes 4,500",
		"Create an invoice for 60k.":                                                        "invoice for 60,000",
	} {
		r, ok := everydayLoose(said, w)
		if !ok || r.Say != say {
			t.Errorf("%q: %v %+v, want %q", said, ok, r, say)
		}
		if ok && r.Kind == "at_once" && !r.Tap {
			t.Errorf("%q would be recorded with no tap", said)
		}
	}
	// Counted as said: another unit is never taken for the item's own, nor
	// its price for that unit's.
	for _, s := range []string{"2 cartons of rice spoilt", "Okay, stock count. Rice 9 cartons", "Make an invoice for Halima, 20 bags garri."} {
		if r, ok := everydayLoose(s, w); ok && r.record() {
			t.Errorf("%q read as %+v", s, r)
		}
	}
	if r, _ := everydayLoose("Yes, 2 dozen Indomie, 18k, cash", w); r.Say != "sold 2 dozen Indomie 18,000 cash" {
		t.Errorf("a dozen: %+v", r)
	}
	// What has not happened, is someone else's, or could be two things.
	for _, s := range []string{
		"Bisi said she will bring 5k tomorrow", "Bisi never pay me the 5k", "Ada Obi paid Bisi 5,000", "Bisi paid for Ada Obi 5,000", "I will buy fuel 5k tomorrow",
		"we need to buy 20 bags of rice", "rice na 45k for market now", "Chidi asked for 2 bags of rice on credit but I refused", "I almost sold 3 bags of rice for 100k",
		"he wanted to buy 2 cartons of indomie for 15k", "Bisi called me, she owes the bank 50,000", "my rent is 250,000 every year", "rent is due, 250,000",
		"I dreamed we sold 100 bags of rice", "customer returned 2 bags of rice", "remember to buy fuel 5k", "fuel is now 5k", "diesel don go up to 1,200",
		"my brother paid the electrician 15k", "we paid 5k for fuel and 3k for transport", "Bisi and Ada Obi paid 5k", "add 20 bags of rice to Bisi's order",
		"delivered 2 bags of rice to Bisi", "2 bags of rice, 90k", "the 20k Bisi owes me, forget it", "We are owing Dangote eighty thousand for the last supply.",
		"Ngozi bought 2 bags of rice on credit, Chidi paid 5k", "Make nobody sell rice on credit again o",
	} {
		if r, ok := everydayLoose(s, w); ok && r.record() {
			t.Errorf("%q read as %+v", s, r)
		}
	}
}

// Amounts said short, or half in figures; and a day that is when the rest
// will be paid, not when it was sold.
func TestVoiceShortAmounts(t *testing.T) {
	for said, want := range map[string]string{
		"spent one thousand five on fuel": "1,500", "for nine five, cash": "9,500", "paid shop rent 250 thousand": "250000", "1.5 million naira": "1500000",
		"spent forty five thousand on rice": "45,000", "sold one thousand five bags": "1,005",
	} {
		if got := voiceToRead(said); !strings.Contains(strings.ReplaceAll(got, ",", ""), strings.ReplaceAll(want, ",", "")) {
			t.Errorf("%q: %q, want %s", said, got, want)
		}
	}
	if _, p, _ := voiceDay("she paid 50k and will pay the balance on Friday", time.Now()); p != "" {
		t.Errorf("the day of a payment to come taken as the sale's: %q", p)
	}
	// A Tuesday: said on a Friday, "on Friday" is today.
	if _, p, _ := voiceDay("sold 2 bags of rice on Friday", time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)); p == "" {
		t.Error("the day of the sale not read")
	}
}

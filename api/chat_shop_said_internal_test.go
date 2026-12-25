package api

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// shopShort is a sentence read, in short, for the tables below.
func shopShort(n shopSaid) string {
	if n.Do == saidSay {
		return "say:" + n.Say
	}
	p := []string{n.Do}
	add := func(s string) {
		if s != "" {
			p = append(p, s)
		}
	}
	add(n.Item)
	add(n.Who)
	if n.By {
		add(map[bool]string{false: "up", true: "down"}[n.Down])
	}
	if n.Percent > 0 {
		add(fmt.Sprintf("%g%%", n.Percent))
	}
	if n.Kobo > 0 {
		add(storefront.FormatNaira(n.Kobo))
	}
	if n.Minutes > 0 {
		add(fmt.Sprintf("%dm", n.Minutes))
	}
	if n.Do == saidHours {
		w, ok := n.Hours.week(storefront.Hours{Days: [7][]storefront.Span{{{Open: "09:00", Close: "17:00"}}, 6: nil}})
		if !ok {
			w = "none"
		}
		add(strings.TrimPrefix(w, "hours "))
	}
	add(n.Until)
	if n.Days > 0 {
		add(fmt.Sprintf("%d days", n.Days))
	}
	if n.On {
		add("on")
	}
	for _, x := range []string{n.Why, n.Phone, n.For, n.How, n.Lines, n.Text} {
		add(x)
	}
	return strings.Join(p, "|")
}

// VT6: what is said of products, the page, suppliers and linked
// businesses, and what is to be done.
func TestShopReads(t *testing.T) {
	for said, want := range map[string]string{
		// Prices.
		"change rice to 48,000":                        "price|rice|₦48,000",
		"change the price of rice to 48,000":           "price|rice|₦48,000",
		"change the price of rice from 45,000 to 48k":  "price|rice|₦48,000",
		"change rice price to 48000 naira":             "price|rice|₦48,000",
		"set garri price to 90":                        "price|garri|₦90",
		"increase rice to 48,000":                      "price|rice|₦48,000",
		"the price of rice is now 48,000":              "price|rice|₦48,000",
		"rice should be 48,000":                        "price|rice|₦48,000",
		"please make rice 48,000":                      "price|rice|₦48,000",
		"I want to change the price of rice to 48,000": "price|rice|₦48,000",
		"can you change the price of rice to 48,000?":  "price|rice|₦48,000",
		"increase the price of rice by 2,000":          "price|rice|up|₦2,000",
		"increase rice by 2,000":                       "price|rice|up|₦2,000",
		"add 2,000 to the price of rice":               "price|rice|up|₦2,000",
		"add 500 naira to rice price":                  "price|rice|up|₦500",
		"raise the price of Indomie by 10 percent":     "price|Indomie|up|10%",
		"rice don go up by 2,000":                      "price|rice|up|₦2,000",
		"reduce rice by 500 naira":                     "price|rice|down|₦500",
		"take 500 off rice":                            "price|rice|down|₦500",
		"comot 500 from the price of rice":             "price|rice|down|₦500",
		"do 10 percent discount on rice":               "price|rice|down|10%",
		"give 5% off on jollof rice":                   "price|jollof rice|down|5%",
		"increase all my prices by 10%":                "price|up|10%",
		"increase the price of everything by 500":      "price|up|₦500",
		// New products.
		"add a new product, meat pie, 1,500 naira":      "add|meat pie|₦1,500",
		"add meat pie to my shop at 1500":               "add|meat pie|₦1,500",
		"add meat pie to my shop":                       "add|meat pie",
		"add meat pie to my shop 1500":                  "add|meat pie|₦1,500",
		"put meat pie on my page for 1,500":             "add|meat pie|₦1,500",
		"add meat pie at 1500 to my shop":               "add|meat pie|₦1,500",
		"new product zobo drink 500":                    "add|zobo drink|₦500",
		"add a product called small chops, price is 3k": "add|small chops|₦3,000",
		"we now sell zobo at 500":                       "sells|zobo|₦500",
		"I have started selling meat pie for 1,500":     "sells|meat pie|₦1,500",
		// Off the page, and back.
		"rice is out of stock, remove it from my shop": "hide|rice",
		"rice don finish, comot am":                    "hide|rice",
		"remove rice from my shop":                     "hide|rice",
		"take rice off the page":                       "hide|rice",
		"hide indomie":                                 "hide|indomie",
		"hide indomie for now":                         "hide|indomie",
		"stop selling indomie":                         "hide|indomie",
		"show indomie again":                           "show|indomie",
		"put rice back on my page":                     "show|rice",
		"bring back rice":                              "show|rice",
		"rice is back in stock, show it again":         "show|rice",
		// Services.
		"add a service, haircut 3,000, 30 minutes":                          "service|haircut|₦3,000|30m",
		"add haircut as a service, 30 minutes, 3000":                        "service|haircut|₦3,000|30m",
		"new service braiding 15k 2 hours":                                  "service|braiding|₦15,000|120m",
		"add service bridal makeup for 50,000, it takes an hour and a half": "service|bridal makeup|₦50,000|90m",
		"add a service haircut 3,000":                                       "service|haircut|₦3,000",
		"add a service haircut 3,000 30":                                    "service|haircut|₦3,000|30m",
		"add a service massage, half an hour, 10,000":                       "service|massage|₦10,000|30m",
		// The price list and the page.
		"show me my price list":       "say:my prices",
		"what are my prices":          "say:my prices",
		"what do I sell":              "say:my prices",
		"show me my shop page":        "say:my page",
		"send me my shop link":        "say:my page",
		"what is my shop link":        "say:my page",
		"what's the link to my shop?": "say:my page",
		"is my shop open?":            "say:my page",
		"what other pages do I have":  "say:fronts",
		"turn off the snacks page":    "front|snacks",
		"open the snacks page":        "front|snacks|on",
		// Hours: Monday was 9 to 5 before, the other days closed.
		"we open 8 to 6 on weekdays":                                             "hours|mon 08:00-18:00 tue 08:00-18:00 wed 08:00-18:00 thu 08:00-18:00 fri 08:00-18:00",
		"we open 10 to 4 on Saturdays":                                           "hours|mon 09:00-17:00 sat 10:00-16:00",
		"we are open from 8am to 8pm Monday to Wednesday and 12 to 6 on Sundays": "hours|mon 08:00-20:00 tue 08:00-20:00 wed 08:00-20:00 sun 12:00-18:00",
		"change our opening hours to 9 to 5 Monday to Tuesday":                   "hours|mon 09:00-17:00 tue 09:00-17:00",
		"our hours are Monday to Tuesday, 9 to 1 and 2 to 6":                     "hours|mon 09:00-13:00 14:00-18:00 tue 09:00-13:00 14:00-18:00",
		"we open every day from 7 in the morning to 9 at night":                  "hours|mon 07:00-21:00 tue 07:00-21:00 wed 07:00-21:00 thu 07:00-21:00 fri 07:00-21:00 sat 07:00-21:00 sun 07:00-21:00",
		"we don't open on Mondays, we open 9 to 5 on Tuesdays":                   "hours|tue 09:00-17:00",
		"we open 8 to 6":           "hours|mon 08:00-18:00",
		"we now close at 9pm":      "hours|mon 09:00-21:00",
		"we close at 9":            "hours|mon 09:00-21:00",
		"we don't open on Mondays": "hours|none",
		// Closed for a while.
		"close the shop":                  "close",
		"close shop now":                  "close",
		"we are closed today":             "close|today",
		"close the shop till Monday":      "close|monday",
		"we are closed until 5 January":   "close|5 january",
		"we're on break till next Monday": "close|next monday",
		"close the shop for 3 days":       "close|3 days",
		"close for the weekend":           "close|monday",
		"close the shop for Christmas":    "close|Closed for Christmas",
		"open the shop":                   "close|on",
		"we are open again":               "close|on",
		// Suppliers.
		"who are my suppliers":                                          "say:suppliers",
		"who do I buy from?":                                            "say:suppliers",
		"add Dangote as a supplier 08031230000":                         "supplier_add|Dangote|08031230000",
		"add Dangote as a supplier":                                     "supplier_add|Dangote",
		"add a new supplier, Mama Chidi, 0803 123 0000, she sells rice": "supplier_add|Mama Chidi|0803 123 0000|rice",
		"how much do I owe Dangote":                                     "supplier_owed|Dangote",
		"wetin we dey owe Dangote?":                                     "supplier_owed|Dangote",
		"what did I order from Dangote?":                                "supplier_owed|Dangote",
		"where is my order from Dangote":                                "supplier_owed|Dangote",
		"who do I owe":                                                  "say:what do i owe",
		"how much do we owe our suppliers":                              "say:what do i owe",
		"what bills do I have to pay this week":                         "say:what do i owe this week",
		"what bills do I have to pay":                                   "say:what do i owe",
		"I paid Dangote 200k cash":                                      "supplier_paid|Dangote|₦200,000|cash",
		"we don pay Dangote 200k":                                       "",
		"I paid 200,000 to Dangote by transfer":                         "supplier_paid|Dangote|₦200,000|transfer",
		"I paid Dangote 200k for the last supply, cash":                 "supplier_paid|Dangote|₦200,000|cash",
		"order 20 bags of rice from Dangote":                            "supplier_order|Dangote|20 bags of rice",
		"I need to order 20 bags of rice from Dangote":                  "supplier_order|Dangote|20 bags of rice",
		"tell Dangote to send 20 bags of rice":                          "supplier_order|Dangote|20 bags of rice",
		"order rice from Dangote":                                       "supplier_order|Dangote|rice",
		"order rice from Dangote 20 bags":                               "supplier_order|Dangote|20 bags of rice",
		"order what is low from Dangote":                                "supplier_order|Dangote",
		"restock from Dangote":                                          "supplier_order|Dangote",
		"Dangote delivered 20 bags of rice":                             "supplier_came|Dangote|20 bags of rice",
		"Dangote has brought 20 bags of rice":                           "supplier_came|Dangote|20 bags of rice",
		"deliver the Dangote order to the warehouse":                    "supplier_deliver|Dangote|warehouse",
		"Dangote should deliver to the warehouse":                       "supplier_deliver|Dangote|warehouse",
		"what are Dangote's prices":                                     "supplier_prices|Dangote",
		"pay Dangote's bill":                                            "supplier_bill|Dangote",
		// Linked businesses.
		"who am I linked with":                       "say:links",
		"tell Dangote that the rice was short":       "linked_tell|Dangote that the rice was short",
		"send Dangote a message saying we are ready": "linked_tell|Dangote we are ready",
	} {
		n, ok := readShop(said)
		got := ""
		if ok {
			got = shopShort(n)
		}
		if got != want {
			t.Errorf("%q:\n got %q\nwant %q", said, got, want)
		}
	}
}

// Said of something else, or of what has not happened: left to be read as
// before.
func TestShopLeaves(t *testing.T) {
	for _, said := range []string{
		"increase rice by 20", "increase rice by 20 bags", "add 20 bags of rice", "add 20 cartons of indomie at 8,500", "add 20 bags of rice to my shop",
		"sold 2 bags of rice for 90,000 cash", "rice is finished", "rice is out of stock", "I almost paid Dangote 200k", "I will pay Dangote 200k", "I want to pay Dangote 200k",
		"if Dangote delivers 20 bags of rice", "Dangote will deliver 20 bags of rice", "Dangote never delivered 20 bags of rice", "yesterday I paid Dangote 200k cash",
		"we owe Dangote 400,000", "Bisi owes me 5,000", "how much does Bisi owe me", "who owes me", "should I increase the price of rice by 2,000?",
		"we opened at 8 today", "we are open from 8 to 6 today", "we are closed on Friday", "are we closed on Friday?", "remind Bisi to pay", "pay Dangote 200k",
		"change it to 48,000", "make it 3", "show me my sales", "show me my invoices", "show me my customers", "close the sale", "open payroll", "take me to settings",
		"add Bisi to my customers", "add rice to my shopping list", "remove Bisi from the list", "hide my number", "change my plan to 5000 monthly", "make a sale of 5,000",
		"close to twenty customers today", "start taking orders", "can you put a new product on my page called fried yam", "set a reminder for 5pm", "make an invoice for 60,000", "we close at 6 today", "add a rider Musa 0803 123 4567", "I bought rice from Dangote",
	} {
		n, ok := readShop(said)
		// Some are known only by what they name (Sure false), and are looked
		// for: none of these is there.
		if ok && (n.Sure || n.Do == supplierPaid || n.Do == supplierCame) {
			t.Errorf("%q read: %s", said, shopShort(n))
		}
	}
}

func TestShopUntil(t *testing.T) {
	now := time.Date(2026, 12, 24, 15, 0, 0, 0, storefront.Lagos) // a Thursday
	for said, want := range map[string]string{
		"monday": "2026-12-28 06:00 false", "next week": "2026-12-28 06:00 false", "tomorrow": "2026-12-25 06:00 false", "thursday": "2026-12-31 06:00 false",
		"5 january": "2027-01-05 06:00 false", "the 2nd": "2027-01-02 06:00 false", "5pm": "2026-12-24 17:00 true", "8am": "2026-12-25 08:00 true", "tomorrow 10am": "2026-12-25 10:00 true",
		"today": "", "further notice": "", "i say so": "",
	} {
		at, timed, ok := shopUntil(said, now)
		got := ""
		if ok {
			got = at.In(storefront.Lagos).Format("2006-01-02 15:04") + fmt.Sprintf(" %v", timed)
		}
		if got != want {
			t.Errorf("till %s: %q, want %q", said, got, want)
		}
	}
}

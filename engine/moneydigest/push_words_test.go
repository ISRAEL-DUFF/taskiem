package moneydigest_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/moneyreport"
)

func TestPushWords(t *testing.T) {
	for _, c := range []struct {
		name                    string
		s                       moneyreport.Summary
		bills, late             int
		owed                    int64
		title, body, more, link string
	}{
		{name: "all", s: moneyreport.Summary{InSettled: 21_400_000, OutSettled: 9_650_000, InvoicesPaid: 4}, bills: 2, owed: 18_000_000,
			title: "₦214,000 came in yesterday", body: "₦96,500 went out · 4 invoices paid", more: "2 bills due soon, ₦180,000", link: "/money"},
		{name: "in alone, a bill", s: moneyreport.Summary{InSettled: 100_000}, bills: 1, owed: 500_000, title: "₦1,000 came in yesterday", body: "1 bill due soon, ₦5,000", link: "/money"},
		{name: "out alone", s: moneyreport.Summary{OutSettled: 100_000}, title: "₦1,000 went out yesterday", link: "/money"},
		{name: "a bill alone", bills: 1, owed: 500_000, title: "1 bill due soon", body: "₦5,000 to pay", link: "/money"},
		{name: "late ones too", bills: 1, late: 2, owed: 50_000_000, title: "1 bill due soon and 2 late", body: "₦500,000 to pay", link: "/money"},
		{name: "late alone", s: moneyreport.Summary{InSettled: 100_000}, late: 1, owed: 500_000, title: "₦1,000 came in yesterday", body: "1 bill late, ₦5,000", link: "/money"},
		{name: "nothing", link: "/money"},
	} {
		q := moneydigest.PushWords(c.s, c.bills, c.late, c.owed)
		if q.Title != c.title || q.Body != c.body || q.Look.More != c.more || q.Link != c.link {
			t.Errorf("%s: %q | %q | %q", c.name, q.Title, q.Body, q.Look.More)
		}
	}
}

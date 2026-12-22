package desk

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestMonthShare(t *testing.T) {
	d := func(m time.Month, day int) time.Time { return time.Date(2026, m, day, 0, 0, 0, 0, time.UTC) }
	for _, c := range []struct {
		name        string
		month       time.Time
		first, last time.Time
		kobo, want  int64
	}{
		{"the whole month", d(12, 1), d(12, 1), d(12, 31), 3100000, 3100000},
		{"a week of it", d(12, 1), d(12, 2), d(12, 8), 3100000, 700000},
		{"a period across two months", d(11, 1), d(11, 25), d(12, 8), 3000000, 600000},
		{"a month before the period", d(10, 1), d(11, 25), d(12, 8), 3000000, 0},
		{"a month after the period", d(12, 1), d(11, 1), d(11, 30), 3100000, 0},
		{"one day", d(2, 1), d(2, 28), d(2, 28), 2800000, 100000},
	} {
		if got := monthShare(c.month, c.first, c.last, c.kobo); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

func TestSourceWord(t *testing.T) {
	for name, want := range map[string]string{"Facebook Dec": "facebook-dec", "  Tunde!! ": "tunde", "TikTok / Lagos": "tiktok-lagos", "???": "", "a_b": "a_b"} {
		if got := SourceWord(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

func TestRuleEarns(t *testing.T) {
	if got := (Rule{Kind: RulePercent, Value: 500}).earns(650000); got != 32500 {
		t.Errorf("five percent: %d", got)
	}
	if got := (Rule{Kind: RuleAmount, Value: 50000}).earns(650000); got != 50000 {
		t.Errorf("an amount: %d", got)
	}
	// Nothing for an order the buyer did not pay for.
	if got := (Rule{Kind: RuleAmount, Value: 50000}).earns(0); got != 0 {
		t.Errorf("not paid: %d", got)
	}
}

// The orders that came in a period, as they stand now, for the rates and
// reasons (ecommerce §10.1). Riders a and b.
func cameOrders() []outcome {
	try := func(rider, status, reason string) attempt {
		return attempt{Rider: rider, Status: status, Reason: reason}
	}
	return []outcome{
		// Still waiting on the desk: counted as come, not as answered.
		{state: StateNew},
		{state: StateNew},
		// Cancelled, by a person and by the desk.
		{state: StateCancelled, reason: "price"},
		{state: StateCancelled, reason: "price"},
		{state: StateCancelled, reason: ReasonNeverReached},
		// Confirmed and not sent out yet.
		{state: StateConfirmed},
		// Delivered by a at the first try.
		{state: StateConfirmed, delivered: true, tries: []attempt{try("a", "delivered", "")}},
		// Not at home with a, delivered by b the next day.
		{state: StateConfirmed, delivered: true, tries: []attempt{try("a", "failed", "not_home"), try("b", "delivered", "")}},
		// Refused at the door by b.
		{state: StateConfirmed, tries: []attempt{try("b", "failed", "refused")}},
		// Failed twice with a and closed.
		{state: StateConfirmed, closed: true, tries: []attempt{try("a", "failed", "unreachable"), try("a", "failed", "unreachable")}},
		// With a now.
		{state: StateConfirmed, tries: []attempt{try("a", "picked_up", "")}},
	}
}

func TestCameRates(t *testing.T) {
	var all, a, b Figures
	for _, o := range cameOrders() {
		all.Orders++
		all.Came.came(o)
		a.Came.took(o, "a")
		b.Came.took(o, "b")
	}
	all.finish()
	a.finish()
	b.finish()
	if want := (Came{Answered: 9, Confirmed: 6, Delivered: 2, SentOut: 5, Refused: 2, Failed: 4}); all.Came != want {
		t.Fatalf("in all: %+v, want %+v", all.Came, want)
	}
	near := func(what string, got *float64, want float64) {
		t.Helper()
		if got == nil || *got < want-1e-9 || *got > want+1e-9 {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	near("confirmation: 6 confirmed of 9 answered", all.Rates.Confirmation, 6.0/9)
	near("delivery: 2 delivered of 6 confirmed", all.Rates.Delivery, 2.0/6)
	near("success: 2 delivered of 11 that came", all.Rates.Success, 2.0/11)
	near("refusal: 2 refused or closed of 5 sent out", all.Rates.Refusal, 2.0/5)

	// Rider a took four (one closed after their failures); b took two,
	// delivered one and had one refused.
	if want := (Came{Confirmed: 4, Delivered: 1, SentOut: 4, Refused: 1, Failed: 3}); a.Came != want {
		t.Fatalf("rider a: %+v, want %+v", a.Came, want)
	}
	if want := (Came{Confirmed: 2, Delivered: 1, SentOut: 2, Refused: 1, Failed: 1}); b.Came != want {
		t.Fatalf("rider b: %+v, want %+v", b.Came, want)
	}
	near("a's delivery", a.Rates.Delivery, 1.0/4)
	near("a's refusal", a.Rates.Refusal, 1.0/4)
	near("b's delivery", b.Rates.Delivery, 1.0/2)
	// A rider's row has no orders of its own that came, or answered.
	if a.Rates.Confirmation != nil || a.Rates.Success != nil {
		t.Errorf("a rider's confirmation or success: %+v", a.Rates)
	}
}

func TestRatesOfNothing(t *testing.T) {
	var f Figures
	f.finish()
	if f.Rates != (Rates{}) {
		t.Fatalf("rates of nothing: %+v", f.Rates)
	}
	// Orders that came and wait still: success is nothing, the rest absent.
	f = Figures{Orders: 3}
	f.Came.came(outcome{state: StateNew})
	f.finish()
	if f.Rates.Confirmation != nil || f.Rates.Delivery != nil || f.Rates.Refusal != nil || f.Rates.Success == nil || *f.Rates.Success != 0 {
		t.Fatalf("waiting: %+v", f.Rates)
	}
	if rate(1, 0) != nil || rate(0, -1) != nil {
		t.Fatal("a rate of nothing")
	}
}

// Every rate is at most 100%, whatever became of the orders: each counts
// only orders that are in what it is a share of.
func TestRatesAtMostAll(t *testing.T) {
	states := []string{StateNew, StateConfirmed, StateCancelled}
	statuses := []string{"accepted", "picked_up", "arrived", "delivered", "failed"}
	var all, a Figures
	n := 0
	for _, st := range states {
		for _, delivered := range []bool{false, true} {
			for _, closed := range []bool{false, true} {
				for _, s1 := range append(statuses, "") {
					for _, r := range FailReasons {
						o := outcome{state: st, delivered: delivered, closed: closed}
						if s1 != "" {
							o.tries = []attempt{{Rider: "a", Status: s1, Reason: r}, {Rider: "b", Status: "failed", Reason: r}}
						}
						all.Orders++
						all.Came.came(o)
						a.Came.took(o, "a")
						n++
					}
				}
			}
		}
	}
	all.finish()
	a.finish()
	for who, r := range map[string]Rates{"in all": all.Rates, "rider a": a.Rates} {
		for name, v := range map[string]*float64{"confirmation": r.Confirmation, "delivery": r.Delivery, "success": r.Success, "refusal": r.Refusal} {
			if v != nil && (*v < 0 || *v > 1) {
				t.Errorf("%s %s: %v of %d orders", who, name, *v, n)
			}
		}
	}
}

func TestReasonShares(t *testing.T) {
	cancelled, failed := tally{}, tally{}
	for _, o := range cameOrders() {
		if o.state == StateCancelled {
			cancelled[o.reason]++
		}
		for _, x := range o.tries {
			if x.Status == "failed" {
				failed[x.Reason]++
			}
		}
	}
	got := cancelled.shares(CancelReasons)
	want := []Share{{"price", 2, 2.0 / 3}, {ReasonNeverReached, 1, 1.0 / 3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cancelled: %+v, want %+v", got, want)
	}
	// The most first; even ones in the order the riders' buttons have them.
	got = failed.shares(FailReasons)
	want = []Share{{"unreachable", 2, 0.5}, {"not_home", 1, 0.25}, {"refused", 1, 0.25}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("failed: %+v, want %+v", got, want)
	}
	if got := (tally{}).shares(FailReasons); got == nil || len(got) != 0 {
		t.Fatalf("no reasons: %#v", got)
	}
	// Every reason the desk sets is one the list knows.
	for _, r := range []string{ReasonNeverReached, ReasonUnanswered, ReasonDuplicate, "changed_mind", "fake"} {
		if !slices.Contains(CancelReasons, r) {
			t.Errorf("%s is not among the reasons", r)
		}
	}
}

func TestAdverts(t *testing.T) {
	// ₦15,000 spent; 4 orders came, 3 delivered with ₦60,000 of sales.
	f := Figures{Orders: 4, Delivered: 3, SalesKobo: 6000000, GoodsKobo: 3000000, DeliveryKobo: 300000, AdvertsKobo: 1500000, CommissionKobo: 300000}
	f.finish()
	if f.MadeKobo != 900000 {
		t.Fatalf("made: %d", f.MadeKobo)
	}
	a := f.Ads
	if a == nil || a.PerOrderKobo == nil || *a.PerOrderKobo != 375000 || a.PerDeliveredKobo == nil || *a.PerDeliveredKobo != 500000 ||
		a.SalesPerNairaKobo != 400 || a.MadePerNairaKobo != 60 {
		t.Fatalf("with spending: %+v", a)
	}
	// Spent, and nothing came of it: only what each naira brought.
	f = Figures{AdvertsKobo: 100000}
	f.finish()
	if a := f.Ads; a == nil || a.PerOrderKobo != nil || a.PerDeliveredKobo != nil || a.SalesPerNairaKobo != 0 || a.MadePerNairaKobo != -100 {
		t.Fatalf("nothing came: %+v", f.Ads)
	}
	// Nothing spent: no advert figures.
	f = Figures{Orders: 4, Delivered: 3, SalesKobo: 6000000}
	f.finish()
	if f.Ads != nil {
		t.Fatalf("without spending: %+v", f.Ads)
	}
	// Rounded to the nearest kobo: ₦100 over 3 orders.
	f = Figures{Orders: 3, AdvertsKobo: 10000}
	f.finish()
	if *f.Ads.PerOrderKobo != 3333 {
		t.Fatalf("rounded: %d", *f.Ads.PerOrderKobo)
	}
}

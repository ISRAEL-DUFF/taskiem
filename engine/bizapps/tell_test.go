package bizapps

import (
	"strings"
	"testing"
	"time"
)

func TestTellAfter(t *testing.T) {
	loc := time.FixedZone("WAT", 3600)
	at := func(day, hour int) time.Time { return time.Date(2027, 1, day, hour, 0, 0, 0, loc) }
	for name, x := range map[string]struct {
		kind string
		now  time.Time
		told []Told
		want time.Time
	}{
		"by day":                       {TellDone, at(6, 12), nil, at(6, 12)},
		"at night":                     {TellDone, at(6, 21), nil, at(7, 7)},
		"before seven":                 {TellChanged, at(6, 5), nil, at(6, 7)},
		"security at night":            {TellSecurity, at(6, 23), nil, at(6, 23)},
		"security beside three":        {TellSecurity, at(6, 12), []Told{{TellDone, at(6, 8)}, {TellDone, at(6, 9)}, {TellAsk, at(6, 10)}}, at(6, 12)},
		"three about security":         {TellSecurity, at(6, 12), []Told{{TellSecurity, at(6, 1)}, {TellSecurity, at(6, 2)}, {TellSecurity, at(6, 3)}}, at(7, 0)},
		"three a day":                  {TellAsk, at(6, 12), []Told{{TellDone, at(6, 8)}, {TellDone, at(6, 9)}, {TellDone, at(6, 10)}}, at(7, 7)},
		"yesterday's do not count":     {TellAsk, at(6, 12), []Told{{TellDone, at(5, 8)}, {TellDone, at(5, 9)}, {TellDone, at(5, 10)}}, at(6, 12)},
		"due at seven":                 {TellDue, at(6, 7), nil, at(6, 8)},
		"due in the evening":           {TellDue, at(6, 18), nil, at(7, 8)},
		"due twice a day":              {TellDue, at(6, 12), []Told{{TellDue, at(6, 9)}}, at(7, 8)},
		"due four times a week":        {TellDue, at(6, 12), []Told{{TellDue, at(2, 9)}, {TellDue, at(3, 9)}, {TellDue, at(5, 9)}}, at(9, 9)},
		"an offer a week":              {TellOffer, at(6, 12), []Told{{TellOffer, at(1, 20)}}, at(8, 20)},
		"an offer, week over by night": {TellOffer, at(6, 12), []Told{{TellOffer, at(1, 22)}}, at(9, 7)},
	} {
		got, why := TellAfter(x.kind, x.now, loc, x.told)
		if !got.Equal(x.want) || (why == "") != got.Equal(x.now) {
			t.Errorf("%s: %s (%q), want %s", name, got, why, x.want)
		}
	}
}

func TestReadTell(t *testing.T) {
	doc := &Document{Name: "Gorro", Commands: []Command{{Name: "repay", About: "Repay"}}}
	const card = `"answer":{"type":"card","title":"₦21,000"`
	got, err := ReadTell([]byte(`{"customer":"cus_1","id":"cluster-9","kind":"ask",`+card+`}}`), doc, nil)
	if err != nil || got.Yes != "Yes" || got.No != "No" || got.Shown.Title != "₦21,000" {
		t.Fatalf("an ask: %+v %v", got, err)
	}
	now := time.Now()
	if d := got.Until(now).Sub(now); d != 72*time.Hour {
		t.Errorf("an ask waits %s", d)
	}
	for bad, want := range map[string]string{
		`{"id":"a b","kind":"due",` + card + `}}`:                                                         "your own name",
		`{"id":"a","kind":"news",` + card + `}}`:                                                          "kind is",
		`{"id":"a","kind":"due"}`:                                                                         "no answer",
		`{"id":"a","kind":"due","yes":"Pay",` + card + `}}`:                                               "kind ask",
		`{"id":"a","kind":"ask",` + card + `,"buttons":[{"label":"Repay","command":"repay"}]}}`:           "two buttons",
		`{"id":"a","kind":"ask","for":"400h",` + card + `}}`:                                              "for is",
		`{"id":"a","kind":"due",` + card + `,"buttons":[{"label":"Go","command":"nothing"}]}}`:            "not one of the app's commands",
		`{"id":"a","kind":"done","answer":{"type":"home","tiles":[{"label":"Repay","command":"repay"}]}}`: "",
	} {
		if _, err := ReadTell([]byte(bad), doc, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", bad, err, want)
		}
	}
}

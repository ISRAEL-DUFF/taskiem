package bizapps

import (
	"strings"
	"testing"
	"time"
)

func d(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func month(amount int64, day int, first string) RepeatTerms {
	return RepeatTerms{For: "Monthly plan", By: ByDate, AmountKobo: amount, Every: EveryMonth, Months: 12, Day: day, First: first}
}

func TestRepeatDates(t *testing.T) {
	t.Parallel()
	for _, x := range []struct {
		name   string
		terms  RepeatTerms
		joined string
		n      int
		want   string // the first few, and the last
		first  int64
		covers string
		words  How
	}{
		{"the day they joined", month(15000_00, 0, ""), "2027-01-15", 12, "2027-01-15 2027-02-15 2027-03-15 … 2027-12-15", 15000_00, "2027-02-14", How{"Every month", "on the 15th"}},
		{"joined on the 31st", month(15000_00, 0, ""), "2027-01-31", 12, "2027-01-31 2027-02-28 2027-03-31 … 2027-12-31", 15000_00, "2027-02-27", How{"Every month", "on the 31st"}},
		{"the 1st for everyone, the days left", month(15000_00, 1, FirstDaysLeft), "2027-01-15", 12, "2027-01-15 2027-02-01 2027-03-01 … 2027-12-01", 8200_00, "2027-01-31", How{"Every month", "on the 1st"}},
		{"the 1st for everyone, the full price", month(15000_00, 1, FirstFull), "2027-01-15", 12, "2027-01-15 2027-02-01 2027-03-01 … 2027-12-01", 15000_00, "2027-01-31", How{"Every month", "on the 1st"}},
		{"joined on the day itself", month(15000_00, 1, FirstDaysLeft), "2027-02-01", 12, "2027-02-01 2027-03-01 2027-04-01 … 2028-01-01", 15000_00, "2027-02-28", How{"Every month", "on the 1st"}},
		{"the last day for everyone", month(3100_00, 31, FirstDaysLeft), "2027-02-10", 12, "2027-02-10 2027-02-28 2027-03-31 … 2027-12-31", 1900_00, "2027-02-27", How{"Every month", "on the 31st"}},
		{"every Friday", RepeatTerms{For: "Save", By: ByDate, AmountKobo: 5000_00, Every: EveryWeek, Months: 1, Day: 5}, "2027-01-13", 6, "2027-01-13 2027-01-15 2027-01-22 … 2027-02-12", 5000_00, "2027-01-14", How{"Every Friday", ""}},
		{"a week from the day they joined", RepeatTerms{For: "Save", By: ByDate, AmountKobo: 5000_00, Every: EveryWeek, Months: 12}, "2027-01-15", 53, "2027-01-15 2027-01-22 2027-01-29 … 2028-01-14", 5000_00, "2027-01-21", How{"Every Friday", ""}},
		{"a term", RepeatTerms{For: "School fees", By: ByAsk, AmountKobo: 85000_00, Every: EveryTerm, Months: 12, Day: 1}, "2027-01-20", 4, "2027-01-20 2027-04-01 2027-07-01 … 2027-10-01", 0, "2027-03-31", How{"Once a term", ""}},
		{"the company says the first", RepeatTerms{For: "Gym", By: ByAsk, AmountKobo: 20000_00, Every: EveryMonth, Months: 3, FirstKobo: 15000_00}, "2027-01-15", 3, "2027-01-15 2027-02-15 2027-03-15 … 2027-03-15", 15000_00, "2027-02-14", How{"Once a month", ""}},
	} {
		dates := x.terms.Dates(d(x.joined))
		if len(dates) != x.n {
			t.Errorf("%s: %d payments, not %d: %v", x.name, len(dates), x.n, dates)
			continue
		}
		var got []string
		for _, at := range dates[:3] {
			got = append(got, at.Format(time.DateOnly))
		}
		if s := strings.Join(got, " ") + " … " + dates[len(dates)-1].Format(time.DateOnly); s != x.want {
			t.Errorf("%s:\n%s\nnot\n%s", x.name, s, x.want)
		}
		if f := x.terms.FirstPayment(d(x.joined)); f != x.first {
			t.Errorf("%s: the first is %d, not %d", x.name, f, x.first)
		}
		if c := x.terms.Covers(d(x.joined), 0).Format(time.DateOnly); c != x.covers {
			t.Errorf("%s: it covers to %s, not %s", x.name, c, x.covers)
		}
		if w := x.terms.Words(d(x.joined)); w != x.words {
			t.Errorf("%s: %+v, not %+v", x.name, w, x.words)
		}
		if p := x.terms.Problems(); len(p) > 0 {
			t.Errorf("%s: %v", x.name, p)
		}
	}
}

func TestRepeatPeriod(t *testing.T) {
	t.Parallel()
	x := month(15000_00, 0, "")
	for on, want := range map[string]int{"2027-01-14": -1, "2027-01-15": 0, "2027-02-14": 0, "2027-02-15": 1, "2027-12-15": 11, "2027-12-16": -1} {
		if got := x.Period(d("2027-01-15"), d(on)); got != want {
			t.Errorf("%s is of payment %d, not %d", on, got, want)
		}
	}
	x.By = ByAsk // the last month is whole when the company asks
	if got := x.Period(d("2027-01-15"), d("2028-01-14")); got != 11 {
		t.Error(got)
	}
	if got := x.Period(d("2027-01-15"), d("2028-01-15")); got != -1 {
		t.Error(got)
	}
}

func TestRepeatTermsProblems(t *testing.T) {
	t.Parallel()
	good := month(15000_00, 1, FirstDaysLeft)
	for name, x := range map[string]struct {
		change func(*RepeatTerms)
		want   string
	}{
		"a loan":              {func(t *RepeatTerms) { t.For = "Loan repayment" }, "A loan cannot be paid back"},
		"our name":            {func(t *RepeatTerms) { t.For = "Taskiem plan" }, "Take the word Taskiem out"},
		"nobody starts it":    {func(t *RepeatTerms) { t.By = "" }, "who starts each payment"},
		"nothing":             {func(t *RepeatTerms) { t.AmountKobo = 0 }, "Say how much"},
		"a day":               {func(t *RepeatTerms) { t.Every = "day" }, "Choose how often"},
		"two years":           {func(t *RepeatTerms) { t.Months = 24 }, "from 1 to 12"},
		"no such weekday":     {func(t *RepeatTerms) { t.Every, t.Day = EveryWeek, 8 }, "from 1 to 7"},
		"days left of no day": {func(t *RepeatTerms) { t.Day = 0 }, "Only the days left"},
		"first over the most": {func(t *RepeatTerms) { t.By, t.First, t.FirstKobo = ByAsk, "", 16000_00 }, "over the most"},
	} {
		y := good
		x.change(&y)
		p := y.Problems()
		if len(p) != 1 || !strings.Contains(p[0].Message, x.want) {
			t.Errorf("%s: %v", name, p)
		}
	}
}

func TestReadAgree(t *testing.T) {
	t.Parallel()
	doc := &Document{Pays: true, Plans: []Plan{{Name: "monthly", RepeatTerms: month(15000_00, 1, FirstDaysLeft)}}}
	r, err := ReadReply([]byte(`{"agree":{"plan":"monthly","ref":"SUB-88","first_kobo":700000}}`), doc, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a := r.Agree; r.Ends() || a == nil || a.AmountKobo != 15000_00 || a.FirstKobo != 7000_00 || a.Every != EveryMonth || a.Ref != "SUB-88" {
		t.Fatalf("%+v", r.Agree)
	}
	for body, want := range map[string]string{
		`{"agree":{"plan":"yearly","ref":"A"}}`: "not one of your app's repeated payments",
		`{"agree":{"plan":"monthly"}}`:          "agree.ref",
		`{"agree":{"ref":"A","for":"Loan repayment","by":"date","amount_kobo":5000,"every":"week","months":3}}`:      "A loan cannot be paid back",
		`{"agree":{"ref":"A","for":"Enter your PIN","by":"date","amount_kobo":5000,"every":"week","months":3}}`:      "asks the person for a PIN",
		`{"agree":{"ref":"A","for":"Savings","by":"date","amount_kobo":5000,"every":"week","months":3,"wait":"9d"}}`: "agree.wait",
	} {
		if _, err := ReadReply([]byte(body), doc, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", body, err)
		}
	}
	if _, err := ReadReply([]byte(`{"agree":{"plan":"monthly","ref":"SUB-88"}}`), &Document{}, nil); err == nil {
		t.Error("an app that takes no payments asked for one")
	}
}

func TestPlansInDocument(t *testing.T) {
	t.Parallel()
	doc := Document{App: Version, Handle: "fitzone", Name: "FitZone", About: "Gyms near you", Help: Help{Email: "a@fitzone.ng"}, Pays: true,
		Plans:    []Plan{{Name: "monthly", RepeatTerms: month(15000_00, 0, "")}},
		Commands: []Command{{Name: "join", About: "Join the gym", Plan: "monthly"}}}
	if p := doc.Problems(); len(p) > 0 {
		t.Fatal(p) // and no connection is asked for: nothing calls one
	}
	doc.Commands[0].Plan, doc.Pays, doc.Plans[0].Months = "yearly", false, 13
	var paths []string
	for _, p := range doc.Problems() {
		paths = append(paths, p.Path)
	}
	if got := strings.Join(paths, " "); got != "/commands/0/plan /plans /plans/0/months" {
		t.Error(got)
	}
}

func TestAgreementID(t *testing.T) {
	t.Parallel()
	id, ok := ParseAgreementID("agr_0196f3a0b1c27d4e8f90123456789abc")
	if !ok || AgreementID(id) != "agr_0196f3a0b1c27d4e8f90123456789abc" {
		t.Error(id, ok)
	}
	if _, ok := ParseAgreementID("pay_0196f3a0b1c27d4e8f90123456789abc"); ok {
		t.Error("a payment's number is no agreement's")
	}
}

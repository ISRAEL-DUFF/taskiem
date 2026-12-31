package api

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestPayrollAmount(t *testing.T) {
	for in, want := range map[string]int64{"100k": 10000000, "₦100,000": 10000000, "1.5m": 150000000, "250000": 25000000, "20 k": 2000000, "500 naira": 50000} {
		if got, ok := payrollAmount(in); !ok || got != want {
			t.Errorf("%q: %d %v, want %d", in, got, ok, want)
		}
	}
	for _, in := range []string{"0k", "abc", "", "-5k", "200m"} {
		if _, ok := payrollAmount(in); ok {
			t.Errorf("%q read", in)
		}
	}
}

func TestPayFromDate(t *testing.T) {
	now := time.Date(2026, 11, 24, 10, 0, 0, 0, lagos())
	for in, want := range map[string]string{"": "", "today": "", "january": "2027-01-01", "1 january": "2027-01-01", "15th march 2027": "2027-03-15",
		"next month": "2026-12-01", "december": "2026-12-01"} {
		if got, ok := payFromDate(now, in); !ok || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"someday", "31 february", "1 2 3"} {
		if _, ok := payFromDate(now, in); ok {
			t.Errorf("%q read", in)
		}
	}
}

func TestMatchName(t *testing.T) {
	people := []someone{{ID: "1", First: "Musa", Last: "Ali"}, {ID: "2", First: "Musa", Last: "Bello"}, {ID: "3", First: "Zainab", Last: "Bello"}}
	for said, want := range map[string]int{"musa": 2, "Musa Ali": 1, "zainab's": 1, "bello": 2, "zai": 1, "ada": 0, "": 0, "musa bello": 1} {
		if got := matchName(said, people); len(got) != want {
			t.Errorf("%q: %v", said, got)
		}
	}
}

// The phrases each set of words reads, and what they take from them.
func TestPayrollChatPhrases(t *testing.T) {
	type c struct {
		text string
		want []string
	}
	for _, x := range []struct {
		name  string
		words interface{ FindStringSubmatch(string) []string }
		cases []c
	}{
		{"add", payrollAddWords, []c{{"add Musa to payroll", []string{"Musa"}}, {"please add musa ali to the payroll.", []string{"musa ali"}}}},
		{"end", payrollEndWords, []c{{"end musa's employment", []string{"musa", "", ""}}, {"remove musa from payroll", []string{"", "musa", ""}},
			{"take ada obi off payroll", []string{"", "", "ada obi"}}}},
		{"pay", payrollPayWords, []c{{"raise zainab's pay to 500k from january", []string{"zainab", "500k", "january"}},
			{"change Zainab's salary to ₦450,000 a month", []string{"Zainab", "₦450,000", ""}}}},
		{"move", payrollMoveWords, []c{{"move zainab to sales", []string{"zainab", "sales"}}, {"move musa to the kitchen department", []string{"musa", "kitchen"}}}},
		{"bonus", payrollBonusWords, []c{{"bonus 100k to zainab for q4 target", []string{"100k", "zainab", "q4 target"}},
			{"add a bonus of 50,000 to musa ali", []string{"50,000", "musa ali", ""}}}},
		{"give", payrollGiveWords, []c{{"give zainab a 100k bonus for q4 target", []string{"zainab", "100k", "q4 target"}}}},
		{"deduct", payrollDeductWord, []c{{"deduct 20k from musa, advance repaid", []string{"20k", "musa", "advance repaid"}},
			{"deduct 20k from musa's pay for advance repaid", []string{"20k", "musa", "advance repaid"}}}},
		{"leave", payrollLeaveWords, []c{{"leave out ada this month, unpaid leave", []string{"ada", "", "unpaid leave"}},
			{"leave ada out this month because unpaid leave", []string{"", "ada", "unpaid leave"}}, {"leave out ada", []string{"ada", "", ""}}}},
		{"back", payrollBackWords, []c{{"put ada back", []string{"ada"}}, {"put ada back in this month's payroll", []string{"ada"}}}},
		{"changes", payrollChangesWords, []c{{"account changes", []string{}}, {"show me the salary account changes", []string{}}}},
		{"approve", payrollApproveCh, []c{{"approve zainab's account change", []string{"zainab"}}, {"approve the account change", []string{""}}}},
		{"reject", payrollRejectCh, []c{{"reject zainab's account change, call her first", []string{"zainab", "call her first"}}}},
		{"mine", payrollMineWords, []c{{"change my salary account", []string{}}}},
		{"recalculate", payrollComputeWords, []c{{"recalculate payroll", []string{}}, {"Recalculate the payroll.", []string{}}, {"recompute payroll", []string{}},
			{"recalculate this month's payroll", []string{}}}},
		{"cancel", payrollCancelWords, []c{{"cancel payroll", []string{"", ""}}, {"cancel november payroll", []string{"november", ""}},
			{"cancel the november 2026 payroll", []string{"november", "2026"}}, {"cancel this month's payroll", []string{"this month's", ""}}}},
		{"pick", payrollPickNumber, []c{{"2", []string{"2", ""}}, {"the second one", []string{"", "second"}}, {"number 1", []string{"1", ""}}}},
		{"pick amount", payrollPickAmount, []c{{"the 50k one", []string{"50k"}}, {"₦100,000", []string{"₦100,000"}}}},
	} {
		for _, k := range x.cases {
			m := x.words.FindStringSubmatch(k.text)
			if m == nil {
				t.Errorf("%s: %q not read", x.name, k.text)
				continue
			}
			for i, w := range k.want {
				if m[i+1] != w {
					t.Errorf("%s: %q group %d = %q, want %q", x.name, k.text, i+1, m[i+1], w)
				}
			}
		}
	}
	for _, c := range []struct{ text, name, typ string }{
		{"remove zainab's bonus", "zainab", "bonus"}, {"remove the bonus for zainab", "zainab", "bonus"}, {"remove musa's deduction", "musa", "deduction"},
		{"take off musa's deduction", "musa", "deduction"}, {"take musa's deduction off", "musa", "deduction"},
		{"remove zainab bello's bonus from this month's payroll", "zainab bello", "bonus"}, {"delete the deduction for musa ali's pay", "musa ali", "deduction"},
		{"remove zainab's adjustment", "zainab", ""},
	} {
		name, typ, ok := removeWords(c.text)
		if !ok || name != c.name || typ != c.typ {
			t.Errorf("%q: %q %q %v, want %q %q", c.text, name, typ, ok, c.name, c.typ)
		}
	}
	for _, not := range []string{"remove musa from payroll", "remove the generator", "remove zainab's phone", "take musa off payroll", "cancel", "cancel booking ab12"} {
		if _, _, ok := removeWords(not); ok {
			t.Errorf("%q read as removing a bonus", not)
		}
		if payrollCancelWords.MatchString(not) {
			t.Errorf("%q read as cancelling a payroll", not)
		}
	}
	// "remove musa's bonus from payroll" is not ending Musa's employment:
	// the removal is read first.
	if _, _, ok := removeWords("remove musa's bonus from payroll"); !ok {
		t.Error("removal from payroll not read")
	}
	for _, yes := range []string{"zainab's pay to 500k", "please cut musa’s wages to 90,000", "zainab's monthly salary to 200k from january"} {
		if !payrollPayWords.MatchString(yes) || payrollOwnPay.MatchString(yes) {
			t.Errorf("%q not read as a change of pay", yes)
		}
	}
	for _, own := range []string{"raise my pay to 900k", "my salary to 200,000"} {
		if !payrollOwnPay.MatchString(own) {
			t.Errorf("%q not read as their own pay", own)
		}
	}
	for _, not := range []string{"paid my salary 200k", "pay to musa 5k", "spent 5k on pay to win"} {
		if payrollPayWords.MatchString(not) || payrollOwnPay.MatchString(not) {
			t.Errorf("%q read as a change of pay", not)
		}
	}
	for _, not := range []string{"approve payroll", "reject payroll, wrong", "payroll", "add to customers", "leave it", "bonus"} {
		for _, re := range []interface{ MatchString(string) bool }{payrollAddWords, payrollApproveCh, payrollRejectCh, payrollBonusWords, payrollLeaveWords} {
			if re.MatchString(not) {
				t.Errorf("%q read as a change", not)
			}
		}
	}
}

// Approve buttons never share a title: the first name, then its last
// initial, then the whole name, then a number, within 20 characters.
func TestApproveTitles(t *testing.T) {
	approve := func(n string) string { return "Approve " + n }
	for _, c := range []struct{ names, want []string }{
		{[]string{"Musa Ali", "Zainab Bello"}, []string{"Approve Musa", "Approve Zainab"}},
		{[]string{"Musa Ali", "Musa Bello", "Zainab Bello"}, []string{"Approve Musa A.", "Approve Musa B.", "Approve Zainab"}},
		{[]string{"Musa Ali", "Musa Akande"}, []string{"Approve Musa Ali", "Approve Musa Akande"}},
		{[]string{"Oluwaseun Adebayo-Johnson", "Oluwaseun Adebayo-Jones"}, []string{"Approve Oluwaseun Ad", "Approve Oluwaseun 2"}},
		{[]string{"Musa Ali", "Musa Ali"}, []string{"Approve Musa Ali", "Approve Musa Ali 2"}},
	} {
		got := approveTitles(c.names, approve)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%v: %q, want %q", c.names, got, c.want)
		}
		for _, g := range got {
			if utf8.RuneCountInString(g) > 20 {
				t.Errorf("%q is too long", g)
			}
		}
	}
}

// The nearest month of a name: "prepare october payroll" in December
// prepared next year's.
func TestPayrollMonthNearest(t *testing.T) {
	at := func(d string) time.Time {
		x, err := time.Parse("2006-01-02", d)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	for _, c := range []struct{ now, name, year, want string }{
		{"2026-12-10", "october", "", "2026-10"},
		{"2026-12-10", "january", "", "2027-01"},
		{"2027-01-03", "december", "", "2026-12"},
		{"2026-11-03", "january", "", "2027-01"},
		{"2026-12-10", "next", "", "2027-01"},
		{"2026-12-10", "", "", "2026-12"},
		{"2026-12-10", "october", "2027", "2027-10"},
	} {
		if got, ok := payrollMonth(at(c.now), c.name, c.year); !ok || got != c.want {
			t.Errorf("%s in %s: %s, want %s", c.name, c.now, got, c.want)
		}
	}
	if nearPeriod(at("2026-12-10"), "2026-10") || !nearPeriod(at("2026-12-10"), "2026-11") || !nearPeriod(at("2026-12-10"), "2027-01") {
		t.Error("near is last month, this one or the next")
	}
	if got, ok := payFromDate(at("2026-12-10"), "march"); !ok || got != "2027-03-01" {
		t.Errorf("new pay from march, said in december: %s", got)
	}
}

// A month's payroll is one with a month in it: "open payroll" is a page.
func TestPayrollMonthWords(t *testing.T) {
	for in, want := range map[string]string{"november 2026 payroll": "november", "payroll for march": "march", "show me the dec payroll": "dec", "sept payroll": "sept"} {
		if m := payrollMonthWords.FindStringSubmatch(in); m == nil || groupOf(m, 1, 3) != want {
			t.Errorf("%q: %v, want %s", in, m, want)
		}
	}
	for _, in := range []string{"open payroll", "my payroll", "run payroll", "marketing payroll", "open the payroll"} {
		if payrollMonthWords.MatchString(in) {
			t.Errorf("%q read as a month", in)
		}
	}
}

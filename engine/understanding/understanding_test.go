package understanding

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/ai"
)

// The founder's four messages, and the shapes saved.Read missed the name
// in: number, bank and name read whatever their order and labels.
func TestFounderMessages(t *testing.T) {
	for _, c := range []struct {
		text, number, bank, name string
		kobo                     int64
	}{
		{"0123456789 Access, Francise John", "0123456789", "Access Bank", "Francise John", 0},
		{"Francis John, 0123456789 Access Bank", "0123456789", "Access Bank", "Francis John", 0},
		{"Access Bank: 0123456789\nName: Francis John", "0123456789", "Access Bank", "Francis John", 0},
		{"Bank: Access Bank\nAccount Number: 0123456789\nAccount Name: Francis John", "0123456789", "Access Bank", "Francis John", 0},
		{"pls send 45k to 0123456789 gtb chidi okeke", "0123456789", "Guaranty Trust Bank", "chidi okeke", 4500000},
		{"0123456789 - Kuda - Adaeze Nwosu", "0123456789", "Kuda Microfinance Bank", "Adaeze Nwosu", 0},
	} {
		r := ReadPayment(c.text, Options{})
		if !r.Found || r.Get("account_number") != c.number || r.Get("bank") != c.bank || r.Get("name") != c.name || r.Values["amount"].Kobo != c.kobo {
			t.Errorf("%q: %+v", c.text, r)
		}
		if len(r.Missing) > 0 || r.Confidence < 0.6 {
			t.Errorf("%q: missing %v, confidence %.2f", c.text, r.Missing, r.Confidence)
		}
	}
}

// A frame's examples are read as it says.
func TestFrameExamples(t *testing.T) {
	for _, ex := range PayAccount.Examples {
		r := ReadPayment(ex.Text, Options{})
		for k, want := range ex.Want {
			if got := r.Get(k); got != want {
				t.Errorf("%q: %s = %q, want %q", ex.Text, k, got, want)
			}
		}
	}
}

// Banks: by their names, misspelt, never guessed between two as close,
// and from the payments provider's own list with its codes.
func TestBanks(t *testing.T) {
	for in, want := range map[string]string{
		"Acess": "Access Bank", "zenit": "Zenith Bank", "moniepont": "Moniepoint Microfinance Bank", "first bnk": "First Bank of Nigeria",
		"fristbank": "First Bank of Nigeria", "GTCO": "Guaranty Trust Bank", "Stanbic IBTC": "Stanbic IBTC Bank", "ALAT": "Wema Bank",
		"palm pay": "PalmPay Limited", "Paycom": "OPay Digital Services Limited", "Diamond": "Access Bank", "kuda mfb": "Kuda Microfinance Bank",
		"Fidelty": "Fidelity Bank", "eco bank": "Ecobank Nigeria", "United Bank for Africa": "United Bank for Africa", "9 PSB": "9 Payment Service Bank",
		// Not banks: names, words, short words.
		"Kunle": "", "kudi": "", "Fidelia": "", "trust": "", "first": "",
	} {
		if got := BankIn(in); got != want {
			t.Errorf("BankIn(%q) = %q, want %q", in, got, want)
		}
	}
	// As close to two banks: both said, neither picked.
	a := Read("0123456789 unitn", Options{})
	e, _ := a.Best(KindBank)
	if e.Value != "" || !slices.Equal(e.Others, []string{"Union Bank of Nigeria", "Unity Bank"}) {
		t.Errorf("unitn: %+v", e)
	}
	r := a.Fill(PayAccount)
	if r.Get("bank") != "" || !slices.Contains(r.Unsure, "bank") || len(r.Values["bank"].Others) != 2 {
		t.Errorf("unitn reading: %+v", r)
	}
	// The provider's list: its code, and a bank only it lists.
	listed := []ListedBank{{Name: "Access Bank Nigeria Plc", Code: "000014"}, {Name: "Accion Microfinance Bank", Code: "090134"}, {Name: "Mkobo MFB", Code: "090455"}}
	r = ReadPayment("0123456789 access", Options{Banks: listed})
	if v := r.Values["bank"]; v.Value != "Access Bank" || v.Code != "000014" || v.Listed != "Access Bank Nigeria Plc" {
		t.Errorf("listed access: %+v", v)
	}
	r = ReadPayment("0123456789 mkobo Ada Obi", Options{Banks: listed})
	if v := r.Values["bank"]; v.Value != "Mkobo Microfinance Bank LTD" || v.Code != "090455" || v.Listed != "Mkobo MFB" || r.Get("name") != "Ada Obi" {
		t.Errorf("listed, in the full list: %+v", r)
	}
	listed = append(listed, ListedBank{Name: "Zorbix MFB", Code: "099999"})
	r = ReadPayment("0123456789 zorbix Ada Obi", Options{Banks: listed})
	if v := r.Values["bank"]; v.Value != "Zorbix MFB" || v.Code != "099999" || r.Get("name") != "Ada Obi" {
		t.Errorf("listed only: %+v", r)
	}
}

// The full list: every bank in it read by its short name beside a word
// that says bank, or beside an account number; everyday words and
// people's names never read as a bank by themselves.
func TestFullList(t *testing.T) {
	for in, want := range map[string]string{
		"Ekondo MFB": "Ekondo MFB", "ekondo microfinance bank": "Ekondo MFB", "mutual trust mfb": "Mutual Trust Microfinance Bank",
		"Abbey Mortgage Bank": "Abbey Mortgage Bank", "akwa savings and loans": "Akwa Savings & Loans Limited",
		"fcmb mfb": "Fcmb Microfinance Bank", "fcmb": "First City Monument Bank", "Ekondu MFB": "Ekondo MFB",
		"peace mfb": "Peace Microfinance Bank", "Bridgeway microfinance": "Bridgeway Microfinance Bank",
		"Lapo": "LAPO Microfinance Bank", "Enterprise Bank": "Enterprise Bank", "Kebbi State Home Savings": "Kebbi State Home Savings and Loans Limited",
		// Not by themselves.
		"peace": "", "light bill": "", "pay the bill through Interswitch": "", "standard": "", "Chibueze": "", "ekondo": "", "glory": "",
	} {
		if got := BankIn(in); got != want {
			t.Errorf("BankIn(%q) = %q, want %q", in, got, want)
		}
	}
	for _, c := range []struct{ text, bank, name string }{
		{"0123456789 Ekondo, Ada Obi", "Ekondo MFB", "Ada Obi"},
		{"Bank: Bridgeway\nAccount: 0123456789\nName: Ada Obi", "Bridgeway Microfinance Bank", "Ada Obi"},
		{"0123456789 Peace Okafor, Access Bank", "Access Bank", "Peace Okafor"},
		{"0123456789 Chibueze Okafor GTB", "Guaranty Trust Bank", "Chibueze Okafor"},
		{"send 5k to 0123456789 mutual trust mfb Ada Obi", "Mutual Trust Microfinance Bank", "Ada Obi"},
	} {
		r := ReadPayment(c.text, Options{})
		if r.Get("bank") != c.bank || r.Get("name") != c.name {
			t.Errorf("%q: bank %q name %q, want %q %q", c.text, r.Get("bank"), r.Get("name"), c.bank, c.name)
		}
	}
	// The list itself: large, every bank with a short name, and
	// Directory's codes in it, each stood for once.
	if len(listBanks) < 600 {
		t.Errorf("the full list has %d banks", len(listBanks))
	}
	var f struct {
		Banks []listedEntry `json:"banks"`
	}
	if err := json.Unmarshal(banksNG, &f); err != nil {
		t.Fatal(err)
	}
	inList := map[string]bool{}
	for _, l := range f.Banks {
		inList[l.Code] = true
	}
	seen := map[string]string{}
	for _, b := range Directory {
		if len(b.Codes) == 0 {
			t.Errorf("%s has no code in the full list", b.Name)
		}
		for _, c := range b.Codes {
			if !inList[c] {
				t.Errorf("%s: code %s is not in the full list", b.Name, c)
			}
			if o, ok := seen[c]; ok {
				t.Errorf("code %s is %s and %s", c, o, b.Name)
			}
			seen[c] = b.Name
		}
	}
	for _, b := range listBanks {
		if len(b.Names) == 0 || b.Names[0] == "" || b.Kind == "" {
			t.Errorf("listed bank %+v", b)
		}
	}
}

// The check digit: a signal of the banks a number can be at.
func TestNUBAN(t *testing.T) {
	// 058 (GTBank) and 123456789: 0*3+5*7+8*3+1*3+2*7+3*3+4*3+5*7+6*3+7*3+8*7+9*3 = 254, check 6.
	if fits, known := NUBANFits("058", "1234567896"); !fits || !known {
		t.Error("058 1234567896 should fit")
	}
	if fits, _ := NUBANFits("058", "1234567890"); fits {
		t.Error("058 1234567890 should not fit")
	}
	if _, known := NUBANFits("000014", "1234567896"); known {
		t.Error("a provider's code is not worked")
	}
	if !slices.Contains(LikelyBanks("1234567896"), "Guaranty Trust Bank") {
		t.Errorf("likely: %v", LikelyBanks("1234567896"))
	}
	// A phone without its 0 is most often a wallet's.
	if got := LikelyBanks("8012345678"); len(got) < 2 || got[0] != "OPay Digital Services Limited" || got[1] != "PalmPay Limited" {
		t.Errorf("a phone's number: %v", got)
	}
	if got := WalletBanks("0123456789"); got != nil {
		t.Errorf("not a phone's: %v", got)
	}
}

// Money as people write it.
func TestAmounts(t *testing.T) {
	for in, want := range map[string]int64{
		"45k": 4500000, "₦45,000": 4500000, "N45000": 4500000, "NGN 45,000": 4500000, "45,000 naira": 4500000, "45 thousand": 4500000,
		"1.2m": 120000000, "₦150k": 15000000, "#8000": 800000, "N 20,000.00": 2000000, "3.5k": 350000, "5,000/=": 500000,
		"send 45000 to him": 4500000, "Amount: 75000": 7500000, "2 bags": 0, "order #12345": 0, "INV-2291": 0, "5k or 10k": 0,
		"2 bags at 5k each, so pay 10k": 1000000,
	} {
		if got := AmountIn(in); got != want {
			t.Errorf("AmountIn(%q) = %d, want %d", in, got, want)
		}
	}
	// The account number set aside.
	if got := AmountIn("0123 456 789 Access ₦45,000", "0123 456 789"); got != 4500000 {
		t.Errorf("with account: %d", got)
	}
}

// Numbers that are not accounts: references, phones, codes, cards.
func TestNotAccounts(t *testing.T) {
	for _, in := range []string{
		"Order ref 1234567890", "Your tracking number is 2034567891", "Txn ID: 9087654321", "Invoice No: 2026001234",
		"Call me on 08031234567", "+2348031234567", "Bank ref: FT2611305566", "ATM card 5399 1234 5678 9012", "my BVN is 22212345678",
		"Ticket #1029384756", "Your verification code is 1234567890", "Delivered on 2026-11-30",
	} {
		if r := ReadPayment(in, Options{}); r.Found {
			t.Errorf("%q read as an account: %+v", in, r.Values)
		}
	}
	// Ten digits alone, or beside a word of an account, are one.
	for _, in := range []string{"0123456789", "acct 0123456789", "0123-456-789", "0123 456 789"} {
		if r := ReadPayment(in, Options{}); r.Get("account_number") != "0123456789" {
			t.Errorf("%q: %+v", in, r)
		}
	}
	// With other words and no sign of an account: not one, unless paying.
	if r := ReadPayment("Chidi said 1234567890 yesterday", Options{}); r.Found {
		t.Errorf("unmarked number read as an account")
	}
	if r := ReadPayment("Chidi 1234567890", Options{Paying: true}); !r.Found {
		t.Errorf("in a list to pay, ten digits are an account")
	}
}

// Phones and emails, beside an account.
func TestPhonesAndEmails(t *testing.T) {
	a := Read("0123456789 GTB Ada Obi, 0803 123 4567, ada@obi.ng", Options{})
	p, _ := a.Best(KindPhone)
	e, _ := a.Best(KindEmail)
	r := a.Fill(PayAccount)
	if p.Value != "+2348031234567" || e.Value != "ada@obi.ng" || r.Get("account_number") != "0123456789" || r.Get("name") != "Ada Obi" {
		t.Errorf("phone %q, email %q, reading %+v", p.Value, e.Value, r.Values)
	}
}

// Dates in Lagos time, from a Wednesday morning.
func TestDates(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, Lagos) // a Wednesday
	for in, want := range map[string]string{
		"tomorrow 3pm":       "2026-12-03T15:00:00+01:00",
		"today":              "2026-12-02",
		"on Friday":          "2026-12-04",
		"next Friday":        "2026-12-11",
		"next Monday":        "2026-12-07",
		"end of the month":   "2026-12-31",
		"month end":          "2026-12-31",
		"in 3 days":          "2026-12-05",
		"Dec 25th":           "2026-12-25",
		"15 January":         "2027-01-15",
		"15/01":              "2027-01-15",
		"2026-12-20":         "2026-12-20",
		"20-12-2026":         "2026-12-20",
		"at 9:30am":          "2026-12-03T09:30:00+01:00",
		"Friday 10am":        "2026-12-04T10:00:00+01:00",
		"by noon tomorrow":   "2026-12-03T12:00:00+01:00",
		"pay Sunday Etim 5k": "",
	} {
		e, ok := Read(in, Options{Now: now}).Best(KindDate)
		if want == "" {
			if ok {
				t.Errorf("%q: read a date %q", in, e.Value)
			}
			continue
		}
		if e.Value != want {
			t.Errorf("%q = %q (%s), want %q", in, e.Value, DateWords(e.Value), want)
		}
	}
}

// The business's own things, by name and nickname; two as close are both
// said.
func TestKnown(t *testing.T) {
	known := []Known{{ID: "c1", Kind: "customer", Name: "Ada Obi"}, {ID: "r1", Kind: "rider", Name: "Musa Garba", Nicknames: []string{"Musa"}},
		{ID: "p1", Kind: "product", Name: "Rice 50kg"}, {ID: "s1", Kind: "payee", Name: "Mum", Nicknames: []string{"mama"}}, {ID: "c2", Kind: "customer", Name: "Musa"}}
	a := Read("send @mum 20k and tell Ada Obbi that Musa is coming", Options{Known: known})
	got := map[string]string{}
	for _, e := range a.All(KindKnown) {
		got[e.Text] = e.Value + strings.Join(e.Others, "|")
	}
	want := map[string]string{"@mum": "s1", "Ada Obbi": "c1", "Musa": "r1|c2"}
	if len(got) != len(want) {
		t.Errorf("known: %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("known %q = %q, want %q (all %v)", k, got[k], v, got)
		}
	}
}

// A catalogue action's fields filled from a message: a choice among its
// choices, the rest by kind.
func TestFillCatalogueFrame(t *testing.T) {
	f := Frame{Type: "pay.account", Fields: []Field{
		{Name: "number", Kind: KindAccount, Required: true, Anchor: true}, {Name: "bank", Kind: KindBank, Required: true},
		{Name: "amount", Kind: KindAmount, Required: true}, {Name: "for", Kind: KindChoice, Required: true, Choices: []string{"a bill", "wages", "stock bought", "other"}},
	}}
	r := Read("send 45k to 0123456789 gtbank for stock bought", Options{}).Fill(f)
	if r.Get("number") != "0123456789" || r.Get("bank") != "Guaranty Trust Bank" || r.Values["amount"].Kobo != 4500000 || r.Get("for") != "stock bought" || len(r.Missing) > 0 {
		t.Errorf("%+v", r)
	}
}

// The model, grounded: its answer is checked again, so it can fill in what
// the rules were unsure of, but not invent a bank, an account or a name;
// and no account number reaches it.
func TestModelGrounded(t *testing.T) {
	answer := func(v map[string]string) *ai.Fake {
		b, _ := json.Marshal(map[string]any{"fits": true, "values": v})
		return &ai.Fake{Script: []ai.Response{{Text: string(b)}}}
	}
	ctx := context.Background()
	text := "money for the cloth, put am for my sister own, she dey bank with guarranty, the number na 0123456789 and abeg her name na ijeoma ani"
	a := Read(text, Options{})
	r := a.Fill(PayAccount)
	fake := answer(map[string]string{"account_number": "[NUMBER_1 (10 digits)]", "bank": "guarranty", "name": "ijeoma ani", "amount": "", "purpose": "the cloth"})
	got, resp, err := (&Helper{Provider: fake}).Ask(ctx, a, PayAccount, r)
	if err != nil || resp == nil {
		t.Fatal(err)
	}
	if got.Get("bank") != "Guaranty Trust Bank" || got.Get("name") != "ijeoma ani" || got.Get("account_number") != "0123456789" {
		t.Errorf("grounded: %+v", got)
	}
	prompt := ai.PromptText(fake.Requests()[0])
	if regexp.MustCompile(`\d{6}`).MatchString(prompt) {
		t.Errorf("a number reached the model:\n%s", prompt)
	}
	// An invented bank, an account it was not shown, a name not in the
	// message, an amount not said: all refused.
	a = Read("pay 0123456789 the man from the market", Options{})
	r = a.Fill(PayAccount)
	fake = answer(map[string]string{"account_number": "9999999999", "bank": "Zenith Bank", "name": "Usman Adamu", "amount": "20k", "purpose": ""})
	got, _, err = (&Helper{Provider: fake}).Ask(ctx, a, PayAccount, r)
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("bank") != "" || got.Get("name") != "" || got.Get("amount") != "" || got.Get("account_number") != "0123456789" || got.By != "rules" {
		t.Errorf("invented values kept: %+v", got)
	}
	if !slices.Equal(got.Refused, []string{"bank", "name", "amount"}) {
		t.Errorf("refused: %v", got.Refused)
	}
	// A reference is never an account, whatever the model says.
	a = Read("send the 20k to Ada, Access, Ref 1234567890", Options{})
	r = a.Fill(PayAccount)
	fake = answer(map[string]string{"account_number": "[NUMBER_1 (10 digits)]", "bank": "Access", "name": "Ada", "amount": "20k", "purpose": ""})
	got, _, _ = (&Helper{Provider: fake}).Ask(ctx, a, PayAccount, r)
	if got.Found {
		t.Errorf("a reference read as an account: %+v", got)
	}
	// An unusable answer leaves the rules' reading.
	fake = &ai.Fake{Script: []ai.Response{{Text: "not json"}}}
	if _, _, err := (&Helper{Provider: fake}).Ask(ctx, a, PayAccount, r); !errors.Is(err, ErrUnusable) {
		t.Errorf("unusable answer: %v", err)
	}
}

// The model is asked only when the rules are unsure of something that
// looks like something to do.
func TestAskModel(t *testing.T) {
	for text, want := range map[string]bool{
		"0123456789 Access, Francise John":                  false, // sure
		"Good morning, how is business today?":              false, // nothing to do
		"0123456789 unitn Ada Obi":                          true,  // which bank?
		"pay the balance to 0123456789, the man from Ikeja": true,  // words the rules could not place, no bank
		"Order ref 1234567890":                              false,
	} {
		if got := ReadPayment(text, Options{}).AskModel; got != want {
			t.Errorf("%q: ask model %v, want %v", text, got, want)
		}
	}
}

// Every long number is hidden from the model, however it is spaced, and
// only it: a figure on the next line, or after the account, stays.
func TestMask(t *testing.T) {
	placeholder := regexp.MustCompile(`\[(NUMBER|PHONE)_\d+( \(\d+ digits\))?\]`)
	long := regexp.MustCompile(`\d(?:[\s\-]*\d){7,}`)
	for text, want := range map[string]string{
		"send 012  345  6789 zenit unity Chidi 5k": "send [NUMBER_1 (10 digits)] zenit unity Chidi 5k",
		"Acct 0123 - 456 - 789":                    "Acct [NUMBER_1 (10 digits)]",
		"Acct: 0123456789\n45000\nGTB":             "Acct: [NUMBER_1 (10 digits)]\n45000\nGTB",
		"Chidi Okeke GTB 0123456789 5000":          "Chidi Okeke GTB [NUMBER_1 (10 digits)] 5000",
		"call +234 803 123 4567 or 0123456789":     "call [PHONE_1] or [NUMBER_1 (10 digits)]",
		"pay Chidi 20k, his number is 8031234567":  "pay Chidi 20k, his number is [PHONE_1]",
		"ref 2347012345678":                        "ref [NUMBER_1 (13 digits)]",
		"pay ₦45,000,000 to 0123456789":            "pay ₦45,000,000 to [NUMBER_1 (10 digits)]",
	} {
		a := Read(text, Options{})
		m := a.Mask()
		if m.Text != want {
			t.Errorf("%q masked %q, want %q", text, m.Text, want)
		}
		if rest := placeholder.ReplaceAllString(m.Text, ""); long.MatchString(strings.ReplaceAll(rest, "45,000,000", "")) {
			t.Errorf("%q: a long number left in %q", text, m.Text)
		}
		if got := m.Unmask(m.Text); digitsIn(got) != digitsIn(a.Text) {
			t.Errorf("%q: unmasked %q", text, got)
		}
	}
}

// A model's value is the message's only when the message holds it as it
// is: a bank it names (a short one not one letter off another word), a
// number written whole, money it says.
func TestGroundingStrict(t *testing.T) {
	for _, c := range []struct {
		text, field, said string
		ok                bool
	}{
		{"pay 0123456789 Chidi", "bank", "Opay", false},              // "pay" is not OPay
		{"pay 0123456789 Kudi Ade", "bank", "Kuda", false},           // nor "Kudi" Kuda
		{"pay 0123456789 Chidi Zenith", "bank", "Zenith Bank", true}, // named
		{"pay 0123456789 Chidi Sterlng", "bank", "Sterling", true},   // a long name misspelt
		{"my number is 08031234567, pay 0123456789 gtb 5k", "account_number", "0803123456", false},
		{"my number is 08031234567, pay 0123456789 gtb 5k", "account_number", "0123456789", true},
		{"pay 0123456789 5000 gtb", "account_number", "1234567895", false}, // across two numbers
		{"room 2026, pay 0123456789 gtb Ada", "amount", "2026", false},
		{"room 2026, pay 0123456789 gtb Ada 5k", "amount", "5k", true},
	} {
		a := Read(c.text, Options{})
		var fd Field
		for _, f := range PayAccount.Fields {
			if f.Name == c.field {
				fd = f
			}
		}
		if _, ok := a.Check(fd, c.said); ok != c.ok {
			t.Errorf("%q: %s %q held %v, want %v", c.text, c.field, c.said, ok, c.ok)
		}
	}
}

// In a list to pay, a line's one figure besides its account is its
// amount; two figures, or a message that is not a list, none.
func TestListAmounts(t *testing.T) {
	for _, c := range []struct {
		text   string
		paying bool
		kobo   int64
	}{
		{"Chidi Okeke GTB 0123456789 5000", true, 500000},
		{"Chidi Okeke GTB 0123456789 ₦ 20 000", true, 2000000},
		{"Chidi Okeke GTB 0123456789 5000 2000", true, 0},
		{"Chidi Okeke GTB 0123456789 5000", false, 0},
		{"Chidi Okeke GTB 0123456789 5 bags", true, 0},
	} {
		if got := Read(c.text, Options{Paying: c.paying}).Fill(PayAccount).Values["amount"].Kobo; got != c.kobo {
			t.Errorf("%q (paying %v): amount %d, want %d", c.text, c.paying, got, c.kobo)
		}
	}
}

// A message is cut at MaxText without cutting a letter in half, and a
// long run of digits and dashes is read in one pass.
func TestCutAndLongRuns(t *testing.T) {
	s := strings.Repeat("a", MaxText-1) + "₦5"
	if got := Cut(s); len(got) != MaxText-1 || !utf8.ValidString(got) {
		t.Errorf("cut to %d bytes, valid %v", len(got), utf8.ValidString(got))
	}
	if got := Read(s, Options{}).Text; !utf8.ValidString(got) {
		t.Error("read text is not valid UTF-8")
	}
	start := time.Now()
	for range 5 {
		Read(strings.Repeat("1-", MaxText/2), Options{}).Fill(PayAccount)
	}
	if d := time.Since(start) / 5; d > 100*time.Millisecond {
		t.Errorf("a long run of digits and dashes took %v to read", d)
	}
	if r := ReadPayment("1 1 1 1 1 1 1 1 1 1", Options{}); r.Found {
		t.Errorf("ten single digits read as an account: %+v", r)
	}
}

// A ten-digit number that could be a phone without its 0 is a wallet's
// account when a bank is named beside it (the founder, 6 December 2026):
// read as the account, and shown to a model as a number, never as a
// phone; with a word only a phone has, or no bank, it stays a phone.
func TestPhoneShapedBesideABank(t *testing.T) {
	for _, c := range []struct {
		text, account, mask string
	}{
		{"9128940507\nMonie point\nFolami aliat motunrayo", "9128940507", "[NUMBER_1 (10 digits)]\nMonie point\nFolami aliat motunrayo"},
		{"Send 22k to 9128940507\nMonie point", "9128940507", "Send 22k to [NUMBER_1 (10 digits)]\nMonie point"},
		{"Number: 9128940507\nBank: Moniepoint", "9128940507", "Number: [NUMBER_1 (10 digits)]\nBank: Moniepoint"},
		{"Folami's number 9128940507 Monie point", "9128940507", "Folami's number [NUMBER_1 (10 digits)] Monie point"},
		{"call me on 9128940507", "", "call me on [PHONE_1]"},
		{"his number is 9128940507", "", "his number is [PHONE_1]"},
		{"call 9128940507, she banks with Moniepoint", "", "call [PHONE_1], she banks with Moniepoint"},
	} {
		an := Read(c.text, Options{})
		if got := an.Fill(PayAccount).Get("account_number"); got != c.account {
			t.Errorf("%q: account %q, want %q", c.text, got, c.account)
		}
		if got := an.Mask().Text; got != c.mask {
			t.Errorf("%q: shown as %q, want %q", c.text, got, c.mask)
		}
	}
}

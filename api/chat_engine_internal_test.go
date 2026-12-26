package api

import (
	"bufio"
	"context"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// chatCase is one message of evals/understanding/chat.jsonl.
type chatCase struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Known []struct {
		Name      string   `json:"name"`
		Kind      string   `json:"kind"`
		Nicknames []string `json:"nicknames"`
	} `json:"known"`
	Want struct {
		Action string            `json:"action"`
		Values map[string]string `json:"values"`
		Sure   bool              `json:"sure"`
	} `json:"want"`
}

func chatCases(t *testing.T) []chatCase {
	t.Helper()
	f, err := os.Open("../evals/understanding/chat/messages.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var out []chatCase
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		var c chatCase
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		out = append(out, c)
	}
	return out
}

func (c chatCase) options() understanding.Options {
	var opt understanding.Options
	for _, k := range c.Known {
		opt.Known = append(opt.Known, understanding.Known{ID: k.Name, Kind: k.Kind, Name: k.Name, Nicknames: k.Nicknames})
	}
	return opt
}

// The chat's corpus: the engine picks the action the words say, reads its
// values, and is sure (acts with no model) only when it is right. A sure
// reading that is wrong in its action or any value fails; so does an
// action read from a message that says none. Below the bar, it fails.
func TestEngineChatCorpus(t *testing.T) {
	cases := chatCases(t)
	right, actions, valuesRight, valuesThere, valuesRead, sure, sureWanted := 0, 0, 0, 0, 0, 0, 0
	for _, c := range cases {
		er := engineRead(c.Text, chatActions, c.options())
		if er.Action == c.Want.Action {
			right++
		} else {
			t.Logf("%s %q: action %q (others %v), want %q", c.ID, c.Text, er.Action, er.Others, c.Want.Action)
		}
		if c.Want.Action == "" && er.Action != "" {
			t.Errorf("%s %q: read as %s, from a message that says no action", c.ID, c.Text, er.Action)
		}
		if c.Want.Action != "" {
			actions++
		}
		for k, v := range c.Want.Values {
			valuesThere++
			if er.Action == c.Want.Action && er.Values[k] == v {
				valuesRight++
			} else if er.Action == c.Want.Action {
				t.Logf("%s %q: %s = %q, want %q", c.ID, c.Text, k, er.Values[k], v)
			}
		}
		if er.Action == c.Want.Action {
			for k, v := range er.Values {
				if c.Want.Values[k] != "" || k == "note" {
					valuesRead++
					continue
				}
				valuesRead++
				t.Logf("%s %q: %s read as %q, not wanted", c.ID, c.Text, k, v)
			}
		}
		if c.Want.Sure {
			sureWanted++
		}
		if er.Sure {
			sure++
			got := maps.Clone(er.Values)
			delete(got, "note")
			if er.Action != c.Want.Action || !maps.Equal(got, c.Want.Values) {
				t.Errorf("%s %q: sure of %s %v, want %s %v", c.ID, c.Text, er.Action, got, c.Want.Action, c.Want.Values)
			}
		} else if c.Want.Sure {
			t.Logf("%s %q: not sure (missing %v, unsure %v)", c.ID, c.Text, er.Missing, er.Unsure)
		}
	}
	actionRate := float64(right) / float64(len(cases))
	valueRate := float64(valuesRight) / float64(max(valuesThere, 1))
	t.Logf("%d messages: action right %d (%.1f%%), values right %d of %d (%.1f%%), sure %d of %d wanted", len(cases), right, 100*actionRate,
		valuesRight, valuesThere, 100*valueRate, sure, sureWanted)
	if actionRate < 0.95 || valueRate < 0.95 {
		t.Errorf("below the bar: actions %.1f%% (95%%), values %.1f%% (95%%)", 100*actionRate, 100*valueRate)
	}
	if sure < sureWanted*8/10 {
		t.Errorf("sure of %d of the %d messages it should be sure of: below 80%%", sure, sureWanted)
	}
}

// A model's values are checked against the message: an account number,
// a bank, money or a saved payee it does not hold is refused; free words
// pass; what the engine read for the action fills what the model left out.
func TestGroundValues(t *testing.T) {
	pay, _ := chatActionByID("pay.account")
	opt := understanding.Options{Known: []understanding.Known{{ID: "chidi", Kind: "payee", Name: "chidi"}}}
	an := understanding.Read("pls send 45k to 0123456789 gtb for stock", opt)
	got, refused := groundValues(an, pay, map[string]string{"number": "0123456780", "bank": "Access Bank", "amount": "45000"}, opt.Known)
	if got["number"] != "0123456789" || got["bank"] != "Guaranty Trust Bank" || got["amount"] != "45000" || got["for"] != "stock bought" {
		t.Errorf("values %v", got)
	}
	if strings.Join(refused, ",") != "number,bank" {
		t.Errorf("refused %v, want number and bank", refused)
	}
	person, _ := chatActionByID("pay.person")
	an = understanding.Read("send 30k to chidi for a delivery", opt)
	if got, refused := groundValues(an, person, map[string]string{"who": "@chidi", "amount": "30,000", "for": "a delivery"}, opt.Known); got["who"] != "@chidi" || got["amount"] != "30000" || len(refused) > 0 {
		t.Errorf("person %v refused %v", got, refused)
	}
	// A name the model made up is asked, never swapped for the one the
	// rules read (the model decides; who is never guessed); its one amount
	// stands.
	if got, refused := groundValues(an, person, map[string]string{"who": "musa", "amount": "50000"}, opt.Known); got["who"] != "" || got["amount"] != "30000" || len(refused) != 2 {
		t.Errorf("made up: %v refused %v", got, refused)
	}
	// A saved thing the message calls otherwise: the person's own, kept;
	// riders and products, not read yet, pass as they are.
	ask, _ := chatActionByID("saved.ask")
	mum := []understanding.Known{{ID: "mum", Kind: "person", Name: "mum"}}
	an = understanding.Read("wetin be mama number?", understanding.Options{Known: mum})
	if got, refused := groundValues(an, ask, map[string]string{"name": "@mum", "what": "phone"}, mum); got["name"] != "@mum" || len(refused) > 0 {
		t.Errorf("saved: %v refused %v", got, refused)
	}
	if got, refused := groundValues(an, ask, map[string]string{"name": "@dad"}, mum); got["name"] != "" || len(refused) != 1 {
		t.Errorf("not saved: %v refused %v", got, refused)
	}
	give, _ := chatActionByID("riders.give")
	if got, _ := groundValues(an, give, map[string]string{"rider": "Tunde", "order": "TK-A1B2C3"}, nil); got["rider"] != "Tunde" {
		t.Errorf("rider: %v", got)
	}
	invoice, _ := chatActionByID("money.invoice")
	an = understanding.Read("invoice Ada 25,000 for 5 bags of rice", understanding.Options{})
	if got, refused := groundValues(an, invoice, map[string]string{"who": "Ada", "amount": "25000", "for": "5 bags of rice"}, nil); got["who"] != "Ada" || got["for"] != "5 bags of rice" || len(refused) > 0 {
		t.Errorf("invoice %v refused %v", got, refused)
	}
}

// The model is told the engine's reading, never an account's number.
func TestEngineHint(t *testing.T) {
	er := engineRead("pls send 45k to 0123456789 gtb", chatActions, understanding.Options{})
	h := engineHint(&er)
	if !strings.Contains(h, "pay.account") || !strings.Contains(h, "bank Guaranty Trust Bank") || strings.Contains(h, "0123456789") || strings.Contains(h, "not read") {
		t.Errorf("hint %q", h)
	}
	// What it is for may be left out; how much may not.
	er = engineRead("pls send to 0123456789 gtb", chatActions, understanding.Options{})
	if h := engineHint(&er); !strings.Contains(h, "not read: amount") {
		t.Errorf("hint %q", h)
	}
	if engineHint(nil) != "" {
		t.Error("no reading, no hint")
	}
}

// The debt words' name, without what people put before "owes".
func TestDebtWho(t *testing.T) {
	for in, want := range map[string]string{"Ada still": "Ada", "Mama Tunde": "Mama Tunde", "Emeka has": "Emeka", "Still": "Still"} {
		if got := debtWho(in); got != want {
			t.Errorf("debtWho(%q) = %q, want %q", in, got, want)
		}
	}
}

// Bookings in the owner's words: the time as the booking commands read
// it, a day off by its day; the booking itself is found by the server.
func TestEngineBookings(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, understanding.Lagos)
	er := engineRead("move Ada's booking to Saturday 11am", chatActions, understanding.Options{Now: now})
	if er.Action != "bookings.move" || er.Values["when"] != "2026-12-05 11:00" || er.Sure {
		t.Errorf("move: %+v", er)
	}
	er = engineRead("I'm off on 25 December", chatActions, understanding.Options{Now: now})
	if er.Action != "bookings.off" || er.Values["day"] != "2026-12-25" || !er.Sure {
		t.Errorf("off: %+v", er)
	}
	if er := engineRead("can you cancel Ngozi's appointment?", chatActions, understanding.Options{Now: now}); er.Action != "bookings.cancel" {
		t.Errorf("a polite request: %+v", er)
	}
}

// Orders to a supplier by their lines, in the words people use.
func TestOrderLinesWords(t *testing.T) {
	for in, want := range map[string][2]string{
		"order 20 bags of rice and 10 cartons of indomie from Dangote": {"20 bags of rice and 10 cartons of indomie", "Dangote"},
		"abeg order 5 bags of sugar from Mama Nkechi for me":           {"5 bags of sugar", "Mama Nkechi"},
		"I need to order 3 crates of eggs from Farm Fresh.":            {"3 crates of eggs", "Farm Fresh"},
	} {
		m := orderLinesRe.FindStringSubmatch(in)
		if m == nil || m[1] != want[0] || m[2] != want[1] {
			t.Errorf("%q: %q", in, m)
		}
	}
}

// A customer's "2 cartons" of a thing sold by the piece: converted by
// what the business told, else asked, their words shown; the same unit,
// left as it is.
func TestConvertUnits(t *testing.T) {
	items := []storefront.Item{{ID: "i", Name: "Indomie", Unit: "piece", Available: true}, {ID: "e", Name: "Eggs", Unit: "crate", Available: true},
		{ID: "m", Name: "Malt", Unit: "bottle", Available: true}}
	d := read.Draft{Lines: []read.Line{
		{ItemID: "i", Name: "Indomie", Quantity: 2, SaidUnit: "cartons", SaidQuantity: 2},
		{ItemID: "e", Name: "Eggs", Quantity: 1, SaidUnit: "crate", SaidQuantity: 1},
		{ItemID: "m", Name: "Malt", Quantity: 3, SaidUnit: "crates", SaidQuantity: 3},
	}}
	known := func(item, unit string) (int64, bool, error) {
		if item == "Indomie" && unitOne(unit) == "carton" {
			return 40, true, nil
		}
		return 0, false, nil
	}
	if err := convertUnits(&d, items, known); err != nil {
		t.Fatal(err)
	}
	if l := d.Lines[0]; l.Quantity != 80 || l.Ask != nil {
		t.Errorf("converted: %+v", l)
	}
	if l := d.Lines[1]; l.Quantity != 1 || l.SaidUnit != "" || l.Ask != nil {
		t.Errorf("same unit: %+v", l)
	}
	if l := d.Lines[2]; l.Quantity != 0 || l.Ask == nil || l.Ask.Text != "They asked for 3 crates. Malt is sold by the bottle: how many bottles?" {
		t.Errorf("asked: %+v %+v", l, l.Ask)
	}
	// Staff answer 72 for the 3 crates: 24 to a crate is kept.
	if got := unitWords(1, "crates") + "/" + unitWords(2, "box"); got != "crate/boxes" {
		t.Errorf("unit words: %q", got)
	}
}

// A delivery address picks the business's delivery area whose name says
// its place; two that fit as well, neither.
func TestZoneByPlace(t *testing.T) {
	zones := []storefront.Zone{{Name: "Lekki / Ajah", FeeKobo: 300000}, {Name: "VI & Ikoyi", FeeKobo: 250000},
		{Name: "Yaba, Surulere", FeeKobo: 150000}, {Name: "Ikeja", FeeKobo: 200000}, {Name: "Mainland (Ikeja)", FeeKobo: 100000}}
	for addr, want := range map[string]string{
		"12 Admiralty Way, Lekki Phase 1":        "Lekki / Ajah",
		"5 Adeola Odeku Street, Victoria Island": "VI & Ikoyi",
		"14 Herbert Macaulay Way, Yaba":          "Yaba, Surulere",
		"3 Bode Thomas Street Surulere Lagos":    "Yaba, Surulere",
		"20 Allen Avenue, Ikeja":                 "",
		"Plot 5, Wuse 2, Abuja":                  "",
	} {
		ad, ok := understanding.ReadAddress(addr)
		if !ok {
			t.Errorf("%q: not read", addr)
			continue
		}
		z, _ := zoneByPlace(ad, zones)
		if z.Name != want {
			t.Errorf("%q (%+v): zone %q, want %q", addr, ad, z.Name, want)
		}
	}
}

// wordsTx keeps order_words in memory.
type wordsTx struct {
	pgx.Tx
	kept map[string]string
}

func (w *wordsTx) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	w.kept[args[1].(string)] = args[2].(string)
	return pgconn.CommandTag{}, nil
}

type wordRow struct {
	v  string
	ok bool
}

func (r wordRow) Scan(dest ...any) error {
	if !r.ok {
		return pgx.ErrNoRows
	}
	*(dest[0].(*string)) = r.v
	return nil
}

func (w *wordsTx) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	v, ok := w.kept[args[1].(string)]
	return wordRow{v, ok}
}

// A place no delivery area names: given none, until staff pick one for an
// address there; the next address there is given it.
func TestZoneLearnt(t *testing.T) {
	ctx := context.Background()
	tx := &wordsTx{kept: map[string]string{}}
	tenant := uuid.New()
	zones := []storefront.Zone{{Name: "Island", FeeKobo: 300000}, {Name: "Mainland", FeeKobo: 150000}}
	if _, ok, err := zoneForAddress(ctx, tx, tenant, "14 Herbert Macaulay Way, Yaba", zones); ok || err != nil {
		t.Fatalf("picked with nothing to go by: %v %v", ok, err)
	}
	if err := learnZone(ctx, tx, tenant, "14 Herbert Macaulay Way, Yaba", "Mainland", "Ada", zones); err != nil {
		t.Fatal(err)
	}
	z, ok, err := zoneForAddress(ctx, tx, tenant, "3 Commercial Avenue, Yaba", zones)
	if !ok || err != nil || z.Name != "Mainland" || z.FeeKobo != 150000 {
		t.Fatalf("learnt: %+v %v %v (kept %v)", z, ok, err, tx.kept)
	}
	if _, ok, _ := zoneForAddress(ctx, tx, tenant, "5 Adeola Odeku Street, Victoria Island", zones); ok {
		t.Fatal("another place given it")
	}
}

// A plain order's delivery address, read by the address reader.
func TestEngineOrderAddress(t *testing.T) {
	said, _, _ := engineOrder("2 jollof rice and 1 chapman, deliver to 12 Admiralty Way, Lekki Phase 1")
	if said.Fulfilment != "delivery" || said.Address != "12 Admiralty Way, Lekki Phase 1" {
		t.Errorf("address: %+v", said)
	}
	if said, _, _ := engineOrder("2 jollof rice, I will pick up"); said.Address != "" {
		t.Errorf("pickup: %+v", said)
	}
}

// A model's payee must be named in the message (as written, a nickname or
// one letter off), a name must be written as one, and what the engine
// read in doubt never stands in for what the model was refused.
func TestGroundValuesNamed(t *testing.T) {
	known := []understanding.Known{{ID: "emeka", Kind: "payee", Name: "emeka"}, {ID: "adaeze", Kind: "payee", Name: "adaeze"},
		{ID: "chidi", Kind: "payee", Name: "chidi"}}
	opt := understanding.Options{Known: known}
	person, _ := chatActionByID("pay.person")
	an := understanding.Read("send 5k to my guy for a delivery", opt)
	if got, refused := groundValues(an, person, map[string]string{"who": "@emeka", "amount": "5000"}, known); got["who"] != "" || !slices.Contains(refused, "who") {
		t.Errorf("not named: %v refused %v", got, refused)
	}
	an = understanding.Read("pay Ada 5k or 10k", opt)
	if got, _ := groundValues(an, person, map[string]string{"who": "adaeze", "amount": "10000"}, known); got["who"] != "" {
		t.Errorf("Ada is not adaeze: %v", got)
	}
	an = understanding.Read("pay emeke 5k for a delivery", opt)
	if got, _ := groundValues(an, person, map[string]string{"who": "emeka"}, known); got["who"] != "emeka" {
		t.Errorf("one letter off: %v", got)
	}
	an = understanding.Read("don't pay chidi, pay emeka 5k for a delivery", opt)
	if got, refused := groundValues(an, person, map[string]string{"who": "musa", "amount": "5000"}, known); got["who"] != "" || len(refused) != 1 {
		t.Errorf("in doubt put in: %v refused %v", got, refused)
	}
	owe, _ := chatActionByID("owe.add")
	an = understanding.Read("Ada owes me 5k for rice", opt)
	if got, refused := groundValues(an, owe, map[string]string{"who": "owes", "amount": "5000"}, known); got["who"] != "" || !slices.Contains(refused, "who") {
		t.Errorf("a verb as a name, asked: %v refused %v", got, refused)
	}
	if got, _ := groundValues(an, owe, map[string]string{"who": "Ada", "amount": "5000"}, known); got["who"] != "Ada" {
		t.Errorf("a name: %v", got)
	}
}

// Questions are asked, not told; a polite request is told; "do not" says
// not to.
func TestEngineQuestion(t *testing.T) {
	for text, want := range map[string]bool{
		"should I pay chidi 5k?": true, "how do I pay chidi": true, "is Ada owing me 5k?": true, "pay chidi 5k?": true,
		"can you pay chidi 5k?": false, "pls could you move Ada's booking?": false, "do not pay chidi": false, "pay chidi 5k": false,
	} {
		if got := isQuestion(text); got != want {
			t.Errorf("isQuestion(%q) = %v", text, got)
		}
	}
}

// A booking's customer is found by whole words of their name.
func TestEngineWordIn(t *testing.T) {
	for _, c := range []struct {
		run, name string
		want      bool
	}{{"Adaeze Obi", "Ada", false}, {"Bola Ade", "Ola", false}, {"Kolade", "ade", false}, {"Bola Ade", "bola's", true}, {"Mama Tunde", "tunde", true}} {
		if got := wordIn(c.run, c.name); got != c.want {
			t.Errorf("wordIn(%q, %q) = %v", c.run, c.name, got)
		}
	}
}

// What the engine read in doubt is asked, not used.
func TestEngineSureValues(t *testing.T) {
	got := sureValues(map[string]string{"who": "chidi", "amount": "5000"}, []string{"who"})
	if got["who"] != "" || got["amount"] != "5000" {
		t.Errorf("sure values: %v", got)
	}
}

package desk

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/lang"
)

// fig is a row's figures as ProfitTx leaves them: counts, the money of
// the orders delivered, and what became of the orders that came.
func fig(orders, confirmed, delivered int, sales, costs, adverts int64, came Came) Figures {
	f := Figures{Orders: orders, Confirmed: confirmed, Delivered: delivered, SalesKobo: sales, GoodsKobo: costs, AdvertsKobo: adverts, Came: came}
	f.finish()
	return f
}

func person(id uuid.UUID, name string, f Figures, calls ...time.Duration) Row {
	f.firstCall = calls
	f.finish()
	return Row{Key: id.String(), Name: name, Figures: f}
}

func source(word, name string, f Figures) Row { return Row{Key: word, Name: name, Figures: f} }

func mins(m ...int) []time.Duration {
	var out []time.Duration
	for _, x := range m {
		out = append(out, time.Duration(x)*time.Minute)
	}
	return out
}

var (
	tunde = uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	bisi  = uuid.MustParse("00000000-0000-0000-0000-00000000000b")
	ngozi = uuid.MustParse("00000000-0000-0000-0000-00000000000c")
)

// yesterday is the example of the plan: 48 orders, 31 confirmed of 48
// answered (65%), 27 delivered, ₦1.18M sales, ₦412k made, ₦95k on adverts.
func yesterday() Briefing {
	total := fig(48, 31, 27, 118_000_000, 67_300_000, 9_500_000, Came{Answered: 48, Confirmed: 31, Delivered: 20})
	return Briefing{
		Now: Profit{Total: total,
			People: []Row{
				person(tunde, "Tunde", fig(20, 12, 10, 0, 0, 0, Came{}), append(mins(130, 140, 120), 0)...),
				person(bisi, "Bisi", Figures{Orders: 12, Confirmed: 9, Delivered: 7, CommissionKobo: 350_000}, mins(20, 25, 30)...),
				// Two calls only: too few to be named slowest.
				person(ngozi, "Ngozi", fig(3, 1, 1, 0, 0, 0, Came{}), mins(500, 600)...),
			},
			Sources: []Row{
				source("instagram", "Instagram", fig(10, 6, 4, 2_000_000, 2_200_000, 1_000_000, Came{})),
				source("facebook", "Facebook", fig(30, 20, 18, 80_000_000, 40_000_000, 8_500_000, Came{})),
				source("", "", fig(8, 5, 5, 0, 1_000_000, 0, Came{})),
			}},
		ToCall:      6,
		CashOutKobo: 31_000_000,
		Late:        &HeldCash{Name: "Musa", Kobo: 8_400_000, Days: 4},
	}
}

var (
	owner   = Audience{Manage: true, Money: true, Work: true, Stock: true, Me: uuid.New()}
	manager = Audience{Manage: true, Work: true, Me: uuid.New()}
	seller  = Audience{Work: true, Me: bisi}
)

func TestBriefingLinesForEachPerson(t *testing.T) {
	b := yesterday()
	want := []string{
		"*Orders yesterday:* 48 orders · 31 confirmed (65%) · 27 delivered · ₦1.18M sales · ₦412k made",
		"*Adverts:* ₦95k spent · ₦3,519 per delivered order · Instagram lost ₦12k",
		"*Desk:* 6 still to call · slowest first call: Tunde (2h 5m)",
		"*Riders:* ₦310k cash out · Musa holding ₦84k for 4 days",
	}
	if got := b.Lines(lang.EN, owner); !slices.Equal(got, want) {
		t.Errorf("owner:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// A manager who may not see money: no sales, made, adverts or cash.
	wantManager := []string{"*Orders yesterday:* 48 orders · 31 confirmed (65%) · 27 delivered", want[2]}
	if got := b.Lines(lang.EN, manager); !slices.Equal(got, wantManager) {
		t.Errorf("manager:\n%s", strings.Join(got, "\n"))
	}
	// A manager who may: the owner's.
	if got := b.Lines(lang.EN, Audience{Manage: true, Money: true}); !slices.Equal(got, want) {
		t.Errorf("manager with money:\n%s", strings.Join(got, "\n"))
	}
	// One who reads the money but not the desk: the day's line, as the
	// morning summary's desk line was.
	if got := b.Lines(lang.EN, Audience{Money: true}); !slices.Equal(got, want[:1]) {
		t.Errorf("money only:\n%s", strings.Join(got, "\n"))
	}
	// A sales person: their own, and nothing of anyone else's.
	if got := b.Lines(lang.EN, seller); !slices.Equal(got, []string{"*Yesterday, yours:* 12 orders given to you · 9 confirmed · 7 delivered · ₦3,500 commission"}) {
		t.Errorf("sales person: %q", got)
	}
	// A sales person with nothing yesterday, and a member with neither.
	if got := b.Lines(lang.EN, Audience{Work: true, Me: uuid.New()}); len(got) != 0 {
		t.Errorf("a sales person with nothing: %q", got)
	}
	if got := b.Lines(lang.EN, Audience{}); len(got) != 0 {
		t.Errorf("nobody: %q", got)
	}
	// In another language, with the same figures.
	yo := b.Lines(lang.YO, owner)
	if len(yo) != 4 || !strings.HasPrefix(yo[0], "*Ọ̀já àná:*") || !strings.Contains(yo[0], "₦1.18M") || !strings.Contains(yo[3], "Musa") {
		t.Errorf("Yoruba: %q", yo)
	}
}

func TestBriefingLeavesOutLinesWithNothing(t *testing.T) {
	// A quiet day: no orders, nothing spent, nobody to call, no cash.
	if got := (Briefing{}).Lines(lang.EN, owner); len(got) != 0 {
		t.Errorf("a quiet day: %q", got)
	}
	// Orders, but none delivered and nothing spent: no money on the line,
	// no adverts line; the desk and riders lines only with something.
	b := Briefing{Now: Profit{Total: fig(5, 0, 0, 0, 0, 0, Came{})}}
	if got := b.Lines(lang.EN, owner); !slices.Equal(got, []string{"*Orders yesterday:* 5 orders · 0 confirmed · 0 delivered"}) {
		t.Errorf("five orders: %q", got)
	}
	// One order; cash with riders but nobody late; no source lost money.
	b = Briefing{Now: Profit{Total: fig(1, 1, 1, 500_000, 200_000, 0, Came{Answered: 1, Confirmed: 1})}, CashOutKobo: 500_000}
	want := []string{"*Orders yesterday:* 1 order · 1 confirmed (100%) · 1 delivered · ₦5,000 sales · ₦3,000 made", "*Riders:* ₦5,000 cash out"}
	if got := b.Lines(lang.EN, owner); !slices.Equal(got, want) {
		t.Errorf("one order: %q", got)
	}
	// Nothing running out: no stock line.
	if s := b.stockLine(words{lang.EN}); s != "" {
		t.Errorf("stock: %q", s)
	}
}

// The stock line (ecommerce §10.4): the two products running out soonest,
// then how many more; for those who manage stock, in every language.
func TestBriefingStockLine(t *testing.T) {
	b := yesterday()
	b.RunningOut = []RunningOut{{Name: "Hair Growth Oil", Days: 3, Count: 6}, {Name: "Shea Butter", Days: 1, Count: 2}, {Name: "Black Soap", Days: 4, Count: 9}, {Name: "Lip Balm", Days: 4, Count: 8}}
	want := "*Stock:* Hair Growth Oil runs out in 3 days · Shea Butter runs out in 1 day · and 2 more"
	got := b.Lines(lang.EN, owner)
	if len(got) != 5 || got[4] != want {
		t.Fatalf("owner:\n%s", strings.Join(got, "\n"))
	}
	// Under a day, and none left.
	if s := (Briefing{RunningOut: []RunningOut{{Name: "Hair Growth Oil", Days: 0, Count: 1}, {Name: "Shea Butter", Days: 0, Count: 0}}}).stockLine(words{lang.EN}); s != "*Stock:* Hair Growth Oil runs out today · Shea Butter has run out" {
		t.Errorf("today and out: %q", s)
	}
	// Exactly two: no "more".
	if s := (Briefing{RunningOut: b.RunningOut[:2]}).stockLine(words{lang.EN}); strings.Contains(s, "more") {
		t.Errorf("two: %q", s)
	}
	// Who gets it: one who manages stock, whatever else they may see; not
	// a desk manager or a sales person without it, nor one who only reads
	// the money.
	for _, c := range []struct {
		who  string
		a    Audience
		want bool
	}{
		{"owner", owner, true},
		{"desk manager", manager, false},
		{"desk manager with stock", Audience{Manage: true, Work: true, Stock: true}, true},
		{"sales person", seller, false},
		{"sales person with stock", Audience{Work: true, Stock: true, Me: bisi}, true},
		{"money only", Audience{Money: true}, false},
		{"money and stock", Audience{Money: true, Stock: true}, true},
	} {
		lines := b.Lines(lang.EN, c.a)
		if has := slices.Contains(lines, want); has != c.want {
			t.Errorf("%s: stock line %v, want %v: %q", c.who, has, c.want, lines)
		}
	}
	// On a Monday, the same line, with no change.
	week := b
	week.Weekly, week.Before = true, &Profit{}
	if lines := week.Lines(lang.EN, owner); !slices.Contains(lines, want) {
		t.Errorf("weekly: %q", lines)
	}
	// Every language says it in its own words, with the names as they are.
	for _, l := range []lang.Tag{lang.HA, lang.IG, lang.PCM, lang.YO} {
		s := b.stockLine(words{l})
		if s == "" || s == want || !strings.Contains(s, "Hair Growth Oil") || !strings.Contains(s, "Shea Butter") || !strings.Contains(s, "2") {
			t.Errorf("%s: %q", l, s)
		}
	}
	for l, w := range map[lang.Tag]string{
		lang.YO:  "*Ọjà:* Hair Growth Oil yóò tán ní ọjọ́ 3 · Shea Butter yóò tán ní ọjọ́ 1 · àti 2 mìíràn",
		lang.PCM: "*Stock:* Hair Growth Oil go finish for 3 days · Shea Butter go finish for 1 day · and 2 more",
	} {
		if s := b.stockLine(words{l}); s != w {
			t.Errorf("%s: %q, want %q", l, s, w)
		}
	}
}

func TestSlowestNeedsThreeCalls(t *testing.T) {
	if SlowestCallsAtLeast != 3 {
		t.Fatalf("threshold %d", SlowestCallsAtLeast)
	}
	people := []Row{
		person(tunde, "Tunde", Figures{}, mins(10, 10, 10)...),
		person(ngozi, "Ngozi", Figures{}, mins(900, 900)...), // slower, but two calls
	}
	if s := Slowest(people); s == nil || s.Name != "Tunde" {
		t.Fatalf("slowest: %+v", s)
	}
	if s := Slowest(people[1:]); s != nil {
		t.Fatalf("two calls named: %+v", s)
	}
	// A tie goes by name, so it does not change from day to day.
	people = append(people, person(bisi, "Bisi", Figures{}, mins(10, 10, 10)...))
	if s := Slowest(people); s.Name != "Bisi" {
		t.Fatalf("tie: %s", s.Name)
	}
}

func TestWeekChange(t *testing.T) {
	for _, c := range []struct {
		now, before int64
		pct         int
		ok          bool
	}{
		{56, 50, 12, true}, {48, 50, -4, true}, {50, 50, 0, true}, {0, 50, -100, true}, {150, 50, 200, true},
		{1, 3, -67, true}, {2, 3, -33, true}, {5, 0, 0, false}, {0, 0, 0, false}, {5, -10, 0, false},
	} {
		pct, ok := Change(c.now, c.before)
		if pct != c.pct || ok != c.ok {
			t.Errorf("Change(%d, %d) = %d %v, want %d %v", c.now, c.before, pct, ok, c.pct, c.ok)
		}
	}
	w := words{lang.EN}
	for _, c := range []struct {
		now, before int64
		want        string
	}{{56, 50, "+12%"}, {45, 50, "-10%"}, {50, 50, "+0%"}, {7, 0, "was 0"}, {0, 0, ""}} {
		if got := w.change(true, c.now, c.before, count); got != c.want {
			t.Errorf("change(%d, %d) = %q, want %q", c.now, c.before, got, c.want)
		}
	}
	if got := w.change(false, 56, 50, count); got != "" {
		t.Errorf("a day's briefing has no change: %q", got)
	}
}

func TestWeeklyReport(t *testing.T) {
	week := func(orders, confirmed, delivered int, sales, costs, adverts int64) Figures {
		return fig(orders, confirmed, delivered, sales, costs, adverts, Came{Answered: orders, Confirmed: confirmed, Delivered: delivered})
	}
	b := Briefing{Weekly: true,
		Now: Profit{Total: week(56, 40, 30, 150_000_000, 100_000_000, 10_000_000),
			People: []Row{
				person(tunde, "Tunde", fig(20, 10, 6, 0, 0, 0, Came{Answered: 20, Confirmed: 10, Delivered: 6})),
				person(bisi, "Bisi", Figures{Orders: 25, Confirmed: 20, Delivered: 18, CommissionKobo: 900_000, Came: Came{Answered: 25, Confirmed: 20, Delivered: 18}}),
				// Five orders: too few to be ranked, though all delivered.
				person(ngozi, "Ngozi", fig(5, 5, 5, 0, 0, 0, Came{Answered: 5, Confirmed: 5, Delivered: 5})),
			},
			Sources: []Row{
				source("instagram", "Instagram", fig(10, 6, 4, 2_000_000, 2_200_000, 1_000_000, Came{})),
				source("facebook", "Facebook", fig(30, 20, 18, 80_000_000, 40_000_000, 8_500_000, Came{})),
				source("tiktok", "", fig(4, 2, 2, 3_000_000, 1_000_000, 500_000, Came{})),
				source("", "", fig(12, 12, 6, 65_000_000, 0, 0, Came{})), // nothing spent: not ranked
			}},
		Before: &Profit{Total: week(50, 40, 0, 0, 0, 0),
			People: []Row{person(bisi, "Bisi", Figures{Orders: 20, Confirmed: 20, Delivered: 18, CommissionKobo: 0})}},
	}
	b.Before.Total.Came = Came{}
	got := b.Lines(lang.EN, owner)
	want := []string{
		"*Orders last week:* 56 orders (+12%) · 40 confirmed (71%, +0%) · 30 delivered (was 0) · ₦1.5M sales (was ₦0) · ₦400k made (was ₦0)",
		"*Adverts:* ₦100k spent (was ₦0) · ₦3,333 per delivered order · Instagram lost ₦12k",
		"*Sales people:* best Bisi, 72% of 25 orders delivered · lowest Tunde, 30% of 20 delivered",
		"*Sources:* best Facebook, ₦3.71 made for each ₦1 of adverts · worst Instagram, -₦1.20 for each ₦1",
	}
	if !slices.Equal(got, want) {
		t.Errorf("weekly, owner:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// A manager without money: the counts and the people, not the sources.
	if got := b.Lines(lang.EN, manager); len(got) != 2 || !strings.HasPrefix(got[0], "*Orders last week:* 56 orders (+12%)") || strings.Contains(got[0], "₦") ||
		!strings.HasPrefix(got[1], "*Sales people:*") {
		t.Errorf("weekly, manager: %q", got)
	}
	// A sales person: their own week against the week before.
	if got := b.Lines(lang.EN, seller); !slices.Equal(got, []string{"*Last week, yours:* 25 orders given to you (+25%) · 20 confirmed (+0%) · 18 delivered (+0%) · ₦9,000 commission (was ₦0)"}) {
		t.Errorf("weekly, sales person: %q", got)
	}
}

func TestBestAndWorstNeedTwo(t *testing.T) {
	one := []Row{person(bisi, "Bisi", fig(30, 20, 18, 0, 0, 0, Came{Delivered: 18}))}
	if b, w := BestPeople(one); b != nil || w != nil {
		t.Errorf("one person ranked: %v %v", b, w)
	}
	if b, w := BestSources([]Row{source("fb", "Facebook", fig(3, 2, 1, 100, 0, 100, Came{}))}); b != nil || w != nil {
		t.Errorf("one source ranked: %v %v", b, w)
	}
	if RankOrdersAtLeast != 10 {
		t.Errorf("rank threshold %d", RankOrdersAtLeast)
	}
}

func TestTimeWords(t *testing.T) {
	for m, want := range map[int]string{0: "0m", 25: "25m", 60: "1h", 80: "1h 20m", 130: "2h 10m", 24 * 60: "1d", 27 * 60: "1d 3h"} {
		if got := TimeWords(m); got != want {
			t.Errorf("TimeWords(%d) = %q, want %q", m, got, want)
		}
	}
}

// Every message the briefing uses is in all five languages, and each
// translation differs from English where it should.
func TestBriefingWordsInEveryLanguage(t *testing.T) {
	c := lang.Default()
	for _, id := range BriefingKeys {
		for _, l := range []lang.Tag{lang.EN, lang.HA, lang.IG, lang.PCM, lang.YO} {
			f := c.File(l)
			e, ok := f.Messages[id]
			if !ok || e.Text == "" {
				t.Errorf("%s: no %s", l, id)
			}
		}
	}
	for _, l := range []lang.Tag{lang.HA, lang.IG, lang.YO} {
		if got := (yesterday()).Lines(l, owner); len(got) != 4 || got[0] == yesterday().Lines(lang.EN, owner)[0] {
			t.Errorf("%s: %q", l, got)
		}
	}
}

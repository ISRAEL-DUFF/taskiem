package api

import (
	"slices"
	"testing"
)

// voiceActsNot are the actions of the menus the model is not told of, and
// why.
var voiceActsNot = map[string]string{
	"sales.week":       "the sales question asks it, by week",
	"money.week":       "on its page; sales by week are asked",
	"stock.new":        "no command by voice",
	"products.service": "on its page",
	"products.prices":  "on its page",
	"page.see":         "page opens it",
	"page.fronts":      "on its page",
	"orders.one":       "found by its number, which is typed",
	"riders.add":       "needs a phone and areas: on its page",
	"riders.auto":      "a setting, on its page",
	"buying.got":       "goods are counted against the order, on its page",
	"buying.pay":       "against a bill, on its page",
	"buying.deliver":   "needs a saved place: typed",
	"pay.account":      "an account number is not taken from speech by a model",
	"pay.payees":       "page opens it",
	"lists.find":       "needs a list by its own name: the table reader answers it",
	"saved.all":        "page opens it",
	"smarto.list":      "a card of the chat: said in full only",
	"smarto.new":       "a card of the chat: said in full only",
	"smarto.open":      "a card of the chat: said in full only",
	"saved.remind":     "on the saved thing",
	"saved.import":     "a file",
	"account.switch":   "changes which business the next words are for: said in full only",
	"account.signin":   "a link to sign in: typed only",
}

// Whatever is added to the menus is either something the model may pick or
// left out on purpose.
func TestVoiceActsCoverTheMenus(t *testing.T) {
	told := map[string]bool{}
	for _, a := range voiceActs {
		told[a.does] = true
		if a.does != "" && !slices.ContainsFunc(chatActions, func(c chatAction) bool { return c.ID == a.does }) {
			t.Errorf("%s: there is no action %s", a.id, a.does)
		}
	}
	for _, a := range chatActions {
		if told[a.ID] == (voiceActsNot[a.ID] != "") {
			t.Errorf("%s: told of %v, left out %q", a.ID, told[a.ID], voiceActsNot[a.ID])
		}
	}
	for id := range voiceActsNot {
		if !slices.ContainsFunc(chatActions, func(c chatAction) bool { return c.ID == id }) {
			t.Errorf("no action %s to leave out", id)
		}
	}
}

// Each day or stretch of time the model may pick is taken when it was
// said, and only then: "last month" is not this one.
func TestVoiceActPeriods(t *testing.T) {
	i := slices.IndexFunc(voiceActs, func(a voiceAct) bool { return a.id == "sales" })
	for _, x := range []struct{ said, period, want string }{
		{"wetin market carry come today", "today", "how did we do today"},
		{"wetin market carry come yesterday", "yesterday", "how did we do yesterday"},
		{"wetin market carry come this week", "this week", "how did we do this week"},
		{"wetin market carry come for the month", "this month", "how did we do this month"},
		{"wetin market carry come last month", "this month", ""},
		{"wetin market carry come last week", "this week", ""},
		{"wetin market carry come today", "yesterday", ""},
	} {
		if got := voiceActs[i].command(x.said, map[string]string{"period": x.period}); got != x.want {
			t.Errorf("%q, %s: %q, want %q", x.said, x.period, got, x.want)
		}
	}
}

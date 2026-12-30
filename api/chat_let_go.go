package api

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/lang"
)

// A question waiting for its answer (a Yes or No, a number of a list, a
// phone number) does not take a new request as one: a message that is
// plainly a command of its own lets the question go, says so, and is read as
// itself. Else the question took every message until "cancel", and a "no"
// meant for the new request answered it: "Do you sell Indomie?", asked and
// forgotten, counted 50 cartons in.
//
// Questions whose answer may be any words (a workflow's, a table row's, a new
// page's, how an order's goods are treated), and a stock count half done,
// keep every message, as do those that read a new request by
// themselves (the model's, a menu's, a payment's: chat_understand.go,
// chat_menus.go, pay_ask.go).

// letsWaitingGo reports whether a message is a new request, typed while
// something else waits. rewritten: Taskiem read it as one of its own commands
// said in other words (chat_everyday.go, chat_named.go).
func (s *Server) letsWaitingGo(ctx context.Context, c *chat, text, cmd string, rewritten bool) bool {
	if c.state == stateIdle || c.p == nil || c.p.you || c.in.Reply != "" || c.in.Quoted != "" || answersConfirm[cmd] {
		return false
	}
	if _, err := strconv.Atoi(strings.Trim(cmd, "#")); err == nil {
		return false
	}
	d := c.data
	// Their answers may be words that also start a command: when a debt is
	// due, how it was paid, what money that came in was.
	words := false
	switch {
	case d.Shop != nil:
		sh := d.Shop
		if c.state != stateCollecting {
			break
		}
		switch {
		case sh.Action == "setup", sh.Action == "stock_treat", sh.StockChat != nil && sh.StockChat.Count != nil && sh.StockChat.Count.Asking:
			// A shop being set up and how an order's goods are treated take
			// words of any kind; a count half done is not dropped for one.
			return false
		case sh.Action == "front_kind":
			if _, ok := frontKindWords[strings.ToLower(strings.Trim(text, " .!"))]; ok {
				return false
			}
		case sh.Action == "stock_sale_who":
			words = true
		case sh.Size != nil:
			if slices.ContainsFunc(sh.Size.Values, func(v string) bool { return matchKey(v) == matchKey(text) }) {
				return false
			}
		case pickedOf(text, choiceNames(sh.Pick)) > 0:
			return false
		}
	case d.Debt != nil, d.Money != nil && d.Money.Kind == "explain":
		words = true
	case d.Invoice != nil, d.Money != nil, d.Invite != nil, d.Link != nil, d.Void != nil, d.RemindAll != nil,
		d.Save != nil, d.NameBack != nil, d.SmartoGone != nil, d.Share != nil, d.Booking != nil:
	case c.state == stateConfirming && (d.Workflow != uuid.Nil || d.Table != uuid.Nil):
		// A workflow about to start, a row about to be added.
	default:
		return false
	}
	if rewritten || typedInFull(text) || s.wholeCommand(ctx, c, text) {
		return true
	}
	m, matched := lang.MatchIntent(text, c.lang.Match())
	if matched && slices.Contains([]lang.Intent{lang.IntentYes, lang.IntentNo, lang.IntentCancel}, m.Intent) {
		return false
	}
	if words {
		return matched && strings.TrimSpace(m.Arg) == "" && m.Intent != lang.IntentPaid && m.Intent != lang.IntentOwes
	}
	return matched || typedActionID(text, m, matched) != "" || asksOfThings.MatchString(cmd) && !aboutWaiting.MatchString(cmd)
}

// asksAnew reports whether words typed while "Who is mum?" waits are a new
// request: a payment said whole, or a command, not an account or a name.
func (s *Server) asksAnew(ctx context.Context, c *chat, text string) bool {
	if c.in.Reply != "" || c.in.Quoted != "" {
		return false
	}
	if _, account := pastedAccount(text); account {
		return false
	}
	_, matched := lang.MatchIntent(text, c.lang.Match())
	return typedInFull(text) || s.wholeCommand(ctx, c, text) || matched && !c.p.you
}

// asksOfThings is a question about something named ("how much is jollof
// rice"), not about what waits ("how much is that").
var asksOfThings = regexp.MustCompile(`^(?:how much (?:is|for)|how many|price of|who owes)\s+\S.*$`)

// aboutWaiting is such a question about what waits itself.
var aboutWaiting = regexp.MustCompile(`^(?:how much (?:is|for)|how many)\s+(?:it|this|that|these|those|them)$`)

// letWaitingGo lets go what waits and reads the message as a new one, saying
// that nothing was done of what was asked before.
func (s *Server) letWaitingGo(ctx context.Context, c *chat) error {
	left := c.t("wa.waiting_left")
	if sh := c.data.Shop; sh != nil {
		switch {
		case sh.Action == "stock_show":
			left = "" // it was only to be shown
		case c.state == stateConfirming && sh.Reference != "":
			left = c.t("wa.shop.left_order", "ref", sh.Reference)
		}
	}
	c.waitingWas = s.waitingWords(c)
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	c.note = strings.TrimSpace(c.note + "\n\n" + left)
	c.typedSeen = false
	return s.waCommand(ctx, c)
}

// pickedOf is which of a numbered list a reply is, from 1: its number, or
// its name typed in full. 0 is none of them.
func pickedOf(text string, names []string) int {
	t := strings.Trim(normalizeCommand(text), "#")
	if n, err := strconv.Atoi(t); err == nil {
		if n < 1 || n > len(names) {
			return 0
		}
		return n
	}
	found := 0
	for i, name := range names {
		if normalizeCommand(name) != t {
			continue
		}
		if found > 0 {
			return 0 // two of one name: only the number says which
		}
		found = i + 1
	}
	return found
}

package api

// What the chat does with words said, not typed (docs/spec/voice.md §41,
// VT2). A command typed was seen before it was sent; one said may have
// been heard wrong. So a command that acts with no question of its own
// ("order TK-A1B2C3 to Musa" offers it to him there and then) waits for a
// tap when said, whichever way it is reached: by the menus' words, by the
// understanding engine or by the model.

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// chatActNow is a command that acts with no question, and what a tap is
// asked for before it does, when said.
type chatActNow struct {
	re  *regexp.Regexp
	ask func(m []string) string
}

func actNow(re *regexp.Regexp, ask string) chatActNow {
	return chatActNow{re, func(m []string) string {
		var said []string
		for i := 1; i < len(m) && i < 10; i++ {
			said = append(said, "$"+strconv.Itoa(i), whatsapp.SafeText(strings.TrimSpace(m[i])))
		}
		return strings.NewReplacer(said...).Replace(ask)
	}}
}

// refWords is a command's question with its reference as it is written.
func refWords(ask string) func(m []string) string {
	return func(m []string) string {
		name := ""
		if len(m) > 2 {
			name = whatsapp.SafeText(voiceTitle(strings.TrimSpace(m[2])))
		}
		return strings.NewReplacer("$1", strings.ToUpper(m[1]), "$2", name).Replace(ask)
	}
}

// chatActsNow are the chat's commands that act with no question. A new
// one that does belongs here (TestVoiceTapFirst says those of the menus).
var chatActsNow = []chatActNow{
	{offerCmd, refWords("Offer order $1 to $2?")},
	{releaseCmd, refWords("Take order $1 back from its rider?")},
	{confirmCmd, refWords("Confirm the delivery of $1, and its rider's fee?")},
	{orderCashUndoCmd, refWords("Undo the cash for order $1?")},
	{addRiderCmd, func(m []string) string {
		return "Add " + whatsapp.SafeText(m[1]) + " as a rider, " + maskPhone(m[2]) + "?"
	}},
	{poRefRe, func(m []string) string {
		if strings.EqualFold(m[1], "send") {
			return "Send order " + strings.ToUpper(m[2]) + " to the supplier?"
		}
		return "Mark order " + strings.ToUpper(m[2]) + " as confirmed by the supplier?"
	}},
	actNow(deliverToSaved, "Change where this order is delivered?"),
	actNow(quoteCmd, "Send this price to the customer?"),
	actNow(checkInCmd, "Check in $1?"),
	actNow(dealCounterCmd, "Send this price to them?"),
	actNow(followupsCmd, "Turn follow-ups $1?"),
	actNow(frontSwitchCmd, "Turn $1 $2?"),
	actNow(unitIsRe, "Keep this as how it comes?"),
	actNow(linkWordRe, "Ask to link with $1?"),
	actNow(regexp.MustCompile(`(?i)^\s*(find|hide) us[\s.!]*$`), "Change whether other businesses can find you?"),
	actNow(regexp.MustCompile(`(?i)^\s*appeal\s+(.+)$`), "Send this appeal?"),
	actNow(regexp.MustCompile(`(?i)^\s*publish\s+(.+?)[\s.!]*$`), "Publish $1?"),
	actNow(regexp.MustCompile(`(?i)^\s*(?:sign out everywhere|log out everywhere|sign out all|sign out of the web)[\s.!]*$`), "Sign out everywhere?"),
	actNow(regexp.MustCompile(`(?i)^\s*(?:done|it'?s done|it is done|finished|task done)(?:\s+\d{1,2})?[\s.!]*$`), "Mark your task done?"),
	actNow(taskCantRe, "Send your task back as not done?"),
	actNow(taskDoneCmd, "Mark this task done: $1?"),
	actNow(stopRemindCmd, "Stop reminding you: $1?"),
	actNow(stopAutoCmd, "Stop $1? It will not run again until you publish it again."),
	actNow(changeLangCmd, "Change the language of your chat with me to $1?"),
}

// saidWaits reports whether a command said, not yet tapped, acts with no
// question: nothing is done, and what to ask is kept for the caller.
func (s *Server) saidWaits(ctx context.Context, c *chat, text, cmd string) bool {
	if !c.said || c.state != stateIdle || c.in.Reply != "" {
		return false
	}
	ask := ""
	switch {
	case slices.Contains(clockInWords, cmd):
		ask = "Clock in?"
	case slices.Contains(clockOutWords, cmd):
		ask = "Clock out?"
	}
	for _, a := range chatActsNow {
		if ask != "" {
			break
		}
		if m := a.re.FindStringSubmatch(text); m != nil {
			ask = a.ask(m)
		} else if m := a.re.FindStringSubmatch(cmd); m != nil {
			ask = a.ask(m)
		}
	}
	if ask == "" {
		return false
	}
	if m := offerCmd.FindStringSubmatch(cmd); m != nil && !c.tapped {
		// An order no rider can be offered yet: said now, not after the Yes.
		if why := s.offerNotYet(ctx, c, strings.ToUpper(m[1])); why != "" {
			c.refused = true
			if err := c.say(ctx, s, why); err != nil {
				s.Logger.Warn("chat: saying an order can't be offered", "err", err)
			}
			return true
		}
	}
	return c.waitsTap(ask)
}

// waitsTap reports whether what a person said must be tapped before it is
// done, keeping what to ask. Never for words typed.
func (c *chat) waitsTap(ask string) bool {
	if !c.said || c.state != stateIdle || c.in.Reply != "" {
		return false
	}
	if c.tapped {
		c.actedNow = true
		return false
	}
	c.tapFirst = ask
	return true
}

// Asked for, and not something Taskiem can tell yet: said so, with the
// nearest it can (VT2), never "Nothing in your catalogue is called
// profit".
var (
	askTax    = regexp.MustCompile(`(?i)\b(?:vat|tax(?:es)?)\b`)
	askVisits = regexp.MustCompile(`(?i)\b(?:visit(?:ed|s|ors?)?|viewed|views|clicked|clicks|came to my (?:page|shop|site))\b`)
	askSome   = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:how|what|who|show|tell|calculate|work out|give|wetin)\b`)
)

// waCannotYet answers what is asked and cannot be told yet; false for
// anything else.
func (s *Server) waCannotYet(ctx context.Context, c *chat, text string) (bool, error) {
	if !askSome.MatchString(text) {
		return false, nil
	}
	switch {
	case askTax.MatchString(text):
		return true, c.say(ctx, s, c.t("wa.cannot.tax"))
	case askVisits.MatchString(text):
		return true, c.say(ctx, s, c.t("wa.cannot.visits"))
	}
	return false, nil
}

// notAnItem are words no item starts with or is called: "how much did I
// make", "how much money came in" ask of the business, not of a thing in
// its catalogue.
var notAnItem = regexp.MustCompile(`(?i)^(?:(?:i|we|he|she|they|you|do|does|did|is|are|was|were|has|have|in|my|our|will|should|can|money|cash|sales?|customers?|people|persons?|orders?|invoices?|debts?|profit|vat|tax|staff|students?|visitors?|bookings?|deliver(?:y|ies)|runs?)\b|.*\b(?:i|we)\s+(?:make|made|sell|sold|spend|spent|owe|collect|get|got|pay|paid)\b|.*\b(?:dey|is|are)\s+ow(?:e|ing)\b)`)

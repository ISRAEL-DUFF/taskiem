package api

// The chat's commands, said (docs/spec/voice.md §41, VT2): "close shop",
// "my tasks", "stock" do said what they do typed. They are tried before
// words are kept as a note, by the catalogue's own patterns
// (chat_typed.go), so a command the menus gain is read here too. Only
// these: talk that is no command is kept, and never sent to the model.

import (
	"context"
	"regexp"
	"slices"

	"github.com/israel-duff/taskiem/engine/lang"
)

// voiceNotSaid are the commands not taken by voice: a sign-in link is a
// key, and an answer's words are kept.
var voiceNotSaid = map[string]bool{"account.signin": true}

// voiceRef is a reference as an order, a booking or a purchase has it
// ("TK-A1B2C3"), said with a space or none too: "move the chairs to the
// back" moves no booking.
var voiceRef = regexp.MustCompile(`(?i)^[a-z]{1,4}(?:-[a-z0-9]{5,8}|[ -]?[a-z]*[0-9][a-z0-9]*)$`)

// voiceToSee are a few words that ask to be shown something, with no
// question in them: "sales today", "any new orders", "my plan".
var voiceToSee = regexp.MustCompile(`^(?:(?:my )?plan|my subscription|language|switch|sales (?:today|yesterday|this week)|(?:today|yesterday|this week)'?s (?:sales|orders|deliveries|bookings|collections)|(?:any |my )?(?:new|open) orders)$`)

// voiceChatWord reports whether the words are the chat's own, beside the
// catalogue's: a topic alone ("suppliers"), one's tasks, who is in,
// clocking in or out. Not one short word ("in"), too easily misheard.
func voiceChatWord(words string) bool {
	cmd := normalizeCommand(words)
	if len(cmd) < 4 {
		return false
	}
	_, topic := chatTopicNamed(cmd)
	return topic || voiceToSee.MatchString(cmd) || cmd == "help" || cmd == "finished" || slices.Contains(taskListWords, cmd) || slices.Contains(taskDoneWords, cmd) ||
		slices.Contains(clockInWords, cmd) || slices.Contains(clockOutWords, cmd) || slices.Contains(whoInWords, cmd)
}

// voiceTyped is the chat command the words are, said in full: its action
// and how voice takes it (voiceKind's kinds); "" when they are none.
func (s *Server) voiceTyped(ctx context.Context, c *chat, words string) (kind, id string) {
	m, matched := lang.MatchIntent(words, c.lang.Match())
	id = typedActionID(words, m, matched)
	a, ok := chatActionByID(id)
	if !ok || voiceNotSaid[id] || typedFreeWords[id] || !s.mayAct(c, s.chatAreas(ctx, c), a) {
		return "", ""
	}
	cmd := normalizeCommand(words)
	whole := matched && m.Language != lang.EN || id == "page.shut" && !voiceToldOf.MatchString(words)
	for _, p := range typedPatternsOf()[id] {
		whole = whole || p.lead && p.fixed >= 3 && p.re.MatchString(cmd)
	}
	if !whole {
		return "", ""
	}
	if i := slices.IndexFunc(a.Fields, func(f chatField) bool { return f.Kind == "order" || f.Kind == "booking" }); i >= 0 {
		if v := typedValues(a, words); v != nil && !voiceRef.MatchString(v[a.Fields[i].Key]) {
			return "", ""
		}
	}
	switch {
	case a.Does == doesShow:
		return "read", id
	case voiceHeld[id]:
		return "held", id
	case voicePay[id]:
		return "pay", id
	}
	return "waiting", id
}

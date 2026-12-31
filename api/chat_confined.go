package api

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/lang"
)

// The gate's and a sales person's role work one screen (confined, desk.go):
// authenticate refuses their sessions every other route. In chat the same
// people write as themselves, so the same holds here: their own clock and
// tasks, the desk's order cards, and the chat's own words (another
// business, the language, their sign-in). Nothing of the business's.

// confinedWords are the chat's own words that need no rights.
var confinedWords = []string{"cancel", "stop", "start", "unlink", "sign in", "signin", "log in", "login", "web link", "sign in link", "web app",
	"password", "set password", "set a password", "choose password", "choose a password", "change password", "new password",
	"sign out everywhere", "log out everywhere", "sign out all", "sign out of the web", "pin", "chat pin", "set pin", "set my pin", "change pin"}

// ownPayWords open My pay, as chat_office_find.go has them.
var ownPayWords = []string{"my pay", "payslip", "payslips", "salary account"}

// waConfined answers a person whose role works one screen when what they
// wrote is for more than that; false for what is theirs.
func (s *Server) waConfined(ctx context.Context, c *chat, text string) (bool, error) {
	if c.p == nil || c.tenant.ID == uuid.Nil || !access.GateOnly(c.p.Permissions) && !access.SalesOnly(c.p.Permissions) {
		return false, nil
	}
	cmd := strings.TrimRight(strings.TrimSpace(normalizeCommand(text)), ".!?")
	switch {
	case strings.HasPrefix(c.in.Reply, taskPrefix), strings.HasPrefix(c.in.Reply, deskBtn):
		return false, nil
	case c.data.Task != nil && c.state != stateIdle:
		return false, nil
	case payslipWords.MatchString(text), slices.Contains(ownPayWords, cmd) && access.SalesOnly(c.p.Permissions):
		return false, nil // their own payslips and salary account
	case slices.Contains(clockInWords, cmd), slices.Contains(clockOutWords, cmd), slices.Contains(confinedWords, cmd):
		return false, nil
	}
	if c.state == stateIdle && !strings.HasPrefix(strings.TrimSpace(text), "@") {
		if done, err := s.waTaskWords(ctx, c, text, cmd); done || err != nil {
			return true, err
		}
	}
	if m, ok := lang.MatchIntent(text, c.lang.Match()); ok && (m.Intent == lang.IntentSwitch || m.Intent == lang.IntentLanguage || m.Intent == lang.IntentCancel) {
		return false, nil
	}
	screen, rest := "the gate screen", ""
	if access.SalesOnly(c.p.Permissions) {
		screen, rest = "the order desk", " An order from the desk comes here with its buttons."
	}
	return true, c.say(ctx, s, "Your role in "+c.tenant.Name+" works on "+screen+" in Taskiem on the web or the phone."+rest+
		" Here you can send *in* when you start and *out* when you finish, *my tasks* for what you were asked to do, *DONE* when a task is finished, and *my payslips* for your pay.")
}

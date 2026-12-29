package api

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// "Talk to a person" in the Taskiem chat, on the web, in the app and on the
// chat apps (docs/operator-console.md#support-cases): their next message
// opens a case for Taskiem's staff, or is added to one they have; and the
// Answer button under what the staff sent them in a chat app.

const (
	// supportPrefix is a button's id: the case to write in, or supportNew.
	supportPrefix = "support:"
	supportNew    = "new"
	supportTalk   = "talk" // the words' button, under "I did not understand"

	// supportTTL is how long their words are waited for.
	supportTTL = 30 * time.Minute
)

// chatSupport is a message for Taskiem's staff being waited for.
type chatSupport struct {
	Case int64 `json:"case,omitempty"` // the case it is added to; 0: a new one
}

// asksPerson is whether the words ask for someone to talk to.
func asksPerson(text string, l []lang.Tag) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	if m, ok := lang.MatchIntent(text, l); ok {
		return m.Intent == lang.IntentPerson
	}
	n, ok := readOffice(text)
	return ok && n.Do == officeHuman
}

// supportAway is where to ask when the chat cannot take the question
// itself: Help, and the email for who cannot sign in.
func (s *Server) supportAway(l lang.Tag) string {
	said := tr(l, "support.on_web", "link", strings.TrimRight(s.PublicURL, "/")+"/you/help")
	if s.SupportEmail != "" {
		said += " " + tr(l, "support.no_sign_in", "email", s.SupportEmail)
	}
	return said
}

// supportHere is whether questions are taken in this chat: not where
// someone else could read them or pass for their writer (a business's own
// Meta app, which says who writes; a workspace's Slack), and not aloud,
// where a word misheard is sent as theirs.
func supportHere(c *chat) bool {
	return !c.ownApp && (c.wa == nil || !c.wa.OwnApp) && c.ch.Name() != "slack" && !isVoice(c)
}

func supportButton(c *chat) whatsapp.Button {
	return whatsapp.Button{ID: supportPrefix + supportTalk, Title: c.t("button.talk_person")}
}

// waSupport reads what is asked of a person at Taskiem: a button, or the
// message waited for. It comes before anything else reads the message, so
// that "my order for 5k was not sent" is not taken for a command.
func (s *Server) waSupport(ctx context.Context, c *chat) (bool, error) {
	if done, err := s.waAccess(ctx, c); done || err != nil { // an owner's yes or no to staff looking inside
		return true, err
	}
	id, pressed := strings.CutPrefix(c.in.Reply, supportPrefix)
	asked := !pressed && c.in.Reply == "" && c.state == stateIdle && asksPerson(c.in.Text, c.lang.Match())
	if (pressed || asked) && !supportHere(c) {
		return true, c.say(ctx, s, s.supportAway(c.lang.Tag))
	}
	if asked {
		return true, s.supportAsk(ctx, c)
	}
	if pressed {
		switch id {
		case supportTalk:
			return true, s.supportAsk(ctx, c)
		case supportNew:
			return true, s.supportWait(ctx, c, 0)
		}
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil || n <= 0 {
			return true, s.supportAsk(ctx, c)
		}
		// Theirs, or it is not said to exist.
		if list, err := s.supportOf(ctx, c.p.UserID, &n); err != nil {
			return true, err
		} else if len(list) == 0 {
			return true, s.supportAsk(ctx, c)
		}
		return true, s.supportWait(ctx, c, n)
	}
	w := c.data.Support
	if w == nil || c.state == stateIdle {
		return false, nil
	}
	drop := func() error { return s.saveSession(ctx, c, stateIdle, chatData{}, 0) }
	if c.in.Reply != "" {
		return false, drop() // another card's button: that instead
	}
	text := strings.TrimSpace(c.in.Text)
	if text == "" {
		return false, nil
	}
	if m, ok := lang.MatchIntent(text, c.lang.Match()); ok {
		switch m.Intent {
		case lang.IntentCancel, lang.IntentNo:
			if err := drop(); err != nil {
				return true, err
			}
			return true, c.say(ctx, s, c.t("wa.cancelled"))
		case lang.IntentPerson:
			return true, c.say(ctx, s, c.t("support.ask"))
		}
	}
	return true, s.supportTold(ctx, c, w.Case, text)
}

// supportAsk is "talk to a person": what they have open with the staff
// first, else what the matter is.
func (s *Server) supportAsk(ctx context.Context, c *chat) error {
	list, err := s.supportOf(ctx, c.p.UserID, nil)
	if err != nil {
		return err
	}
	for _, k := range list { // the latest first
		if k.State == "closed" {
			continue
		}
		if c.state != stateIdle {
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
		}
		return c.say(ctx, s, c.t("support.open_one", "subject", whatsapp.SafeText(k.Subject), "number", strconv.FormatInt(k.ID, 10)),
			whatsapp.Button{ID: supportPrefix + strconv.FormatInt(k.ID, 10), Title: c.t("button.support_add")},
			whatsapp.Button{ID: supportPrefix + supportNew, Title: c.t("button.support_new")})
	}
	return s.supportWait(ctx, c, 0)
}

func (s *Server) supportWait(ctx context.Context, c *chat, id int64) error {
	if err := s.saveSession(ctx, c, stateCollecting, chatData{Support: &chatSupport{Case: id}}, supportTTL); err != nil {
		return err
	}
	if id != 0 {
		return c.say(ctx, s, c.t("support.ask_more", "number", strconv.FormatInt(id, 10)))
	}
	return c.say(ctx, s, c.t("support.ask"))
}

// supportTold sends their words to the staff.
func (s *Server) supportTold(ctx context.Context, c *chat, id int64, text string) error {
	if len([]rune(text)) > personSupport {
		return c.say(ctx, s, c.t("support.too_long")) // still waited for
	}
	tenant := c.tenant.ID
	if c.p.you {
		tenant = uuid.Nil
	}
	var due time.Time
	var err error
	added := id != 0
	if added {
		err = s.addSupport(ctx, c.p.UserID, id, uuid.Nil, text)
	} else {
		id, due, err = s.openSupport(ctx, c.p.UserID, tenant, uuid.Nil, "other", supportFrom(c), text)
	}
	var full *pgconn.PgError
	if errors.As(err, &full) && full.Code == "55000" {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		if added { // too many messages in the hour, not questions
			return c.say(ctx, s, c.t("support.too_fast"))
		}
		return c.say(ctx, s, c.t("support.too_many"))
	}
	if err != nil {
		return err
	}
	// After it is kept: a session that stays would only send it twice.
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	number := strconv.FormatInt(id, 10)
	var said string
	if added {
		said = c.t("support.added", "number", number)
	} else {
		said = c.t("support.sent", "number", number, "when", due.In(lagos()).Format("Mon 2 Jan, 3:04pm"))
	}
	if s.PublicURL != "" {
		said += "\n" + strings.TrimRight(s.PublicURL, "/") + "/you/help/" + number
	}
	return c.say(ctx, s, said)
}

// supportFrom is where a case came from, as support_cases.source names it.
func supportFrom(c *chat) string {
	if n := c.ch.Name(); n == "whatsapp" || n == "telegram" {
		return n
	}
	return "chat" // the Taskiem chat, on the web or in the app
}

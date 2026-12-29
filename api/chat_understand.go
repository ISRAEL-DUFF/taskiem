package api

// When nothing recognises a message in a business's chat with Taskiem, the
// model reads the commands the person may send (waHelp, the list they would
// otherwise have been sent) beside their message, and helps
// (engine/ai/understand): it rewrites the message as one command, asks for
// what is missing, or says what Taskiem can do nearest to it. The long list
// comes only when the person asks for help.
//
// A command the model gives is read as if the person had typed it, with
// their permissions and every confirmation the command has. One that would
// change something without asking first (a sale, a task, a message to a
// customer) is shown to the person, and done only on their Yes. The model
// never confirms: yes, no, cancel and a button's own words are refused.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// maskForModel is a message, or any words put before the model (a value
// read from it, a hint), as the model is shown it: its long numbers
// (account numbers, phones, references) hidden behind placeholders, as
// the understanding engine hides them (docs/spec/understanding.md,
// Privacy), however their groups are written. pii.Redact, which every
// model call still passes through, does not hide an account number.
// Mask the whole of what the model reads at once, so one number has one
// placeholder.
func maskForModel(text string) understanding.Masked {
	return understanding.Read(text, understanding.Options{}).Mask()
}

// groundEarlier checks the values the message did not hold (refused)
// against the person's own earlier words: each found there is taken
// (leaned), the rest stay refused. Values already taken are kept.
func (s *Server) groundEarlier(ctx context.Context, c *chat, words string, a chatAction, given, values map[string]string, refused []string) (
	out map[string]string, still, leaned []string) {
	out = values
	if out == nil {
		out = map[string]string{}
	}
	if strings.TrimSpace(words) == "" {
		return out, refused, nil
	}
	again := map[string]string{}
	for _, k := range refused {
		if v := given[k]; v != "" {
			again[k] = v
		}
	}
	known := s.chatKnown(ctx, c, knownKindsFor([]chatAction{a}))
	got, _ := groundValues(understanding.Read(words, understanding.Options{Known: known}), a, again, known)
	for _, k := range refused {
		if v, ok := got[k]; ok && again[k] != "" {
			out[k] = v
			leaned = append(leaned, k)
			continue
		}
		still = append(still, k)
	}
	return out, still, leaned
}

// modelCanRead reports whether the model would read this person's own
// words now, in any language (told the person's, it reads Yorùbá, Hausa,
// Igbo and Pidgin as it reads English; the word lists read after it, and
// when it is not there): the model there and on the plan, the budget not spent,
// the chat's hourly limit not reached (looked at, not used: understandWith
// takes its turn).
func (s *Server) modelCanRead(ctx context.Context, c *chat) (bool, error) {
	off := s.Switches.AI(ctx) != nil
	if c.p == nil || off || s.chatModel() == nil || !s.modelOnPlan(ctx, c) {
		return false, nil
	}
	if limit, used, err := s.aiBudget(ctx, c.tenant.ID); err != nil || limit > 0 && used >= limit {
		return false, err
	}
	return s.limiter("wa-understand:"+c.tenant.ID.String()+":"+c.addr, time.Hour/understandPerHour, understandPerHour).Tokens() >= 1, nil
}

// modelOnPlan reports whether the chat's model may read a message on the
// plan: a business's plan with AI; on You, always (a person's own money
// space has no business plan; the hourly limit and the space's budget
// still hold).
func (s *Server) modelOnPlan(ctx context.Context, c *chat) bool {
	return c.p.you || s.aiOnPlan(ctx, c)
}

// earlierSep stands between the earlier messages and the message while
// they are masked together: no reader takes it for anything.
const earlierSep = "\n§§§\n"

// maskWithEarlier masks the earlier messages and the message under one
// mask (chat-understanding-plan.md, PR 2): each number has one placeholder
// wherever it is, and one the model copies from an earlier message comes
// back as written. It answers the message's mask, whose Text is the
// message alone, and the earlier messages masked.
func maskWithEarlier(earlier, text string) (understanding.Masked, string) {
	if strings.TrimSpace(earlier) == "" || strings.Contains(earlier+text, strings.TrimSpace(earlierSep)) {
		return maskForModel(text), ""
	}
	m := maskForModel(earlier + earlierSep + text)
	before, after, ok := strings.Cut(m.Text, earlierSep)
	if !ok {
		// The separator did not come through the reader whole: the message
		// alone, as before.
		return maskForModel(text), ""
	}
	m.Text = after
	return m, before
}

// unmaskResult puts the digits back where the model's answer copies a
// placeholder, however it wrote it ("[NUMBER_2]"), so its values are
// checked against the message as written. ok is false when the model's
// command cannot be done as given: it holds a placeholder that is not the
// mask's, or it turns a number the message called a reference or a phone
// into an account ("pay [NUMBER_1] gtb 5k" from "ref 0123456789"), the
// word that said what it is lost. A value with a placeholder not the
// mask's is dropped, so it is asked; a reply never shows one.
func unmaskResult(m understanding.Masked, res understand.Result) (understand.Result, bool) {
	ok := true
	if res.Command != "" {
		cmd, all := m.Unmasked(res.Command)
		ok = all && !numberTurned(m, res.Command, cmd)
		res.Command = cmd
	}
	res.Reply = m.Unmask(res.Reply)
	if res.Values != nil {
		values := make(map[string]string, len(res.Values))
		for k, v := range res.Values {
			if u, all := m.Unmasked(v); all {
				values[k] = u
			}
		}
		res.Values = values
	}
	return res, ok
}

// numberTurned reports whether a command, given masked and done unmasked,
// reads as an account a number the message read as a reference or a
// phone, and not as an account.
func numberTurned(m understanding.Masked, masked, cmd string) bool {
	var turned []string
	for _, ph := range m.Placeholders(masked) {
		if k := m.Kinds[ph]; k == understanding.KindRef || k == understanding.KindPhone {
			turned = append(turned, m.Numbers[ph])
		}
	}
	if len(turned) == 0 {
		return false
	}
	for _, e := range understanding.Read(cmd, understanding.Options{}).All(understanding.KindAccount) {
		for _, d := range turned {
			if strings.HasSuffix(d, e.Value) {
				return true
			}
		}
	}
	return false
}

// groundText reports whether the message holds a free-text value the
// model gave (a note, a description): its words are the message's (small
// words aside, a long word one letter off), its numbers the message's, and
// no placeholder is left in it. The chat engine keeps such a value only
// when it does; else it is asked.
func groundText(an *understanding.Analysis, said string) bool {
	return an != nil && an.Holds(said)
}

// understandPerHour bounds the model's help per chat.
const understandPerHour = 30

// chatUnderstand is the model's help waiting on the person: a command to
// confirm, or the message it asked a question about.
type chatUnderstand struct {
	Command string `json:"command,omitempty"`
	Said    string `json:"said,omitempty"`
	// Action and Values: the catalogue's action the command was made
	// from, read back in words, for Change (stepsDone).
	Action string            `json:"action,omitempty"`
	Values map[string]string `json:"values,omitempty"`
}

// understoodReads are commands that only show something: done at once.
var understoodReads = map[string]bool{
	"help": true, "status": true, "approvals": true, "tables": true, "orders": true, "bookings": true, "today": true,
	"deliveries": true, "riders": true, "suppliers": true, "stock": true, "who owes me": true, "my tasks": true,
	"my page": true, "qr": true, "tools": true, "fronts": true, "plan": true,
	// Only shown (modelAlsoCommands).
	"balance": true, "my account number": true, "links": true, "who is in": true, "my day": true, "my week": true, "my month": true,
}

// understoodReadPrefixes start commands that only show something.
var understoodReadPrefixes = []string{"find ", "how many ", "how much ", "who owes ", "how did we do", "what ", "which ", "total ", "who sells "}

// understoodAsking start commands that ask the person before they do
// anything (a money entry, an invoice, a build, a run, a row).
var understoodAsking = []string{"invoice ", "spent ", "cash in ", "cash out ", "build ", "run ", "add to ", "invite "}

// understoodAtOnce reports whether a command from the model may be done
// without the person's Yes: it only shows something, or asks by itself.
func understoodAtOnce(command string) bool {
	cmd := normalizeCommand(command)
	if understoodReads[cmd] {
		return true
	}
	for _, p := range append(understoodReadPrefixes, understoodAsking...) {
		if strings.HasPrefix(cmd, p) {
			return true
		}
	}
	// Airtime, data, a bill and a payment in their commands' own shapes: each is
	// prepared as a card the person confirms (Yes, a PIN or a passkey), so
	// never asked twice ("I think you mean: recharge 100 MTN to @israel").
	if _, ok := readAirtime(command); ok {
		return true
	}
	if _, ok := readBillWords(command); ok {
		return true
	}
	// A share or an order paid from the wallet on You: prepared as its card.
	if strings.HasPrefix(cmd, "pay my share") || strings.HasPrefix(cmd, "pay order ") {
		return true
	}
	// An order to a linked business: read back as its draft, sent on Yes.
	if (strings.HasPrefix(cmd, "buy ") || strings.HasPrefix(cmd, "order ")) && strings.Contains(cmd, " from @") {
		return true
	}
	if _, ok := readDeliverItems(command); ok {
		return true
	}
	return payToWords.MatchString(command) || payNameWords.MatchString(command)
}

// understoodRefused reports a command the model may not give: an answer
// to a question (yes, no, cancel), or a button's own words.
func understoodRefused(c *chat, command string) bool {
	if m, ok := lang.MatchIntent(command, c.lang.Match()); ok {
		switch m.Intent {
		case lang.IntentYes, lang.IntentNo, lang.IntentCancel:
			return true
		}
	}
	switch normalizeCommand(command) {
	case "yes", "no", "cancel", "stop", "confirm", "y", "n":
		return true
	}
	for _, p := range []string{linkPrefix, orderPrefix, billPairPrefix, taskPrefix, deskBtn} {
		if strings.HasPrefix(command, p) {
			return true
		}
	}
	return false
}

// notUnderstood is the short answer when nothing, the model included,
// could help: how to see what Taskiem can do, not all of it.
func notUnderstood(c *chat) string {
	return c.t("wa.not_understood") + " " + c.t("wa.not_understood_help")
}

// waUnderstand asks the model about a message nothing recognised; false
// when the model is not there, not on the plan, out of budget or limit,
// or its answer cannot be used, so the short answer follows.
func (s *Server) waUnderstand(ctx context.Context, c *chat, text string) (bool, error) {
	return s.understandWith(ctx, c, text, false)
}

// waUnderstandFirst gives the model a message typed in the person's own
// words before Taskiem's commands read it (docs/spec/chat-understanding-plan.md,
// "Model first"): what it picks is done, what it asks is asked. When it
// cannot help, or is not there, the commands read the message as before
// (false), its words kept for the short answer if nothing does.
func (s *Server) waUnderstandFirst(ctx context.Context, c *chat, text string) (bool, error) {
	if c.understood || c.modelTried || c.state != stateIdle {
		return false, nil
	}
	// The model's own gates first, before anything is read for it (a
	// business without the model pays nothing for this step).
	if ok, err := s.modelCanRead(ctx, c); !ok || err != nil {
		if err != nil {
			// The budget could not be read: the commands read the message
			// as before, never left unanswered.
			s.Logger.Warn("chat: whether the model may read", "err", err)
		}
		return false, nil
	}
	if s.ownForm(ctx, c, text) {
		return false, nil
	}
	c.modelTried = true
	// The engine's reading, told to the model beside the commands, as
	// when the model reads after it, and kept for waEngine after it.
	c.engine, c.engineText = s.engineReadChat(ctx, c, text), text
	return s.understandWith(ctx, c, text, true)
}

// modelRead is the model's reading of a message, before anything is done
// with it.
type modelRead struct {
	text     string
	window   []windowLine
	res      understand.Result
	unmasked bool
	outcome  string
}

// askModel has the model read a message; nil when it is not there, not on
// the plan, out of budget or limit, or its answer cannot be used. A voice
// command's is read once: what voiceMeansCommand read is what is done.
func (s *Server) askModel(ctx context.Context, c *chat, text string) (*modelRead, error) {
	v, _ := c.ch.(*voiceChannel)
	if v != nil && v.model != nil && v.model.text == text {
		return v.model, nil
	}

	model := s.chatModel()
	if model == nil || c.p == nil || strings.TrimSpace(text) == "" || !s.modelOnPlan(ctx, c) {
		return nil, nil
	}
	limit, used, err := s.aiBudget(ctx, c.tenant.ID)
	if err != nil {
		return nil, err
	}
	if limit > 0 && used >= limit {
		return nil, nil
	}
	if !s.limiter("wa-understand:"+c.tenant.ID.String()+":"+c.addr, time.Hour/understandPerHour, understandPerHour).Allow() {
		return nil, nil
	}
	info, _ := lang.Lookup(c.lang.Tag)
	if info.Tag == "" {
		info, _ = lang.Lookup(lang.EN)
	}
	// The conversation before it, this channel's (chat_window.go): the
	// earlier messages and what is waiting, given for meaning only.
	window := s.chatWindow(ctx, c)
	earlier := windowWords(window)
	// The model reads the message with its numbers hidden; what it gives
	// back is read against the message as written. The earlier messages
	// are hidden under the same mask, so a number from them comes back as
	// written; the engine's reading too.
	masked, maskedEarlier := maskWithEarlier(earlier, text)
	hint := masked.Hide(engineHint(c.engine) + s.modelPeopleHint(ctx, c, text))
	if c.engine == nil || c.engine.Action == "" {
		hint += accountHint(masked, text)
	}
	// The business's own tools, after Taskiem's commands and the saved
	// things' names (made tools M3, tools_read.go).
	tools := s.modelTools(ctx, c)
	in := understand.Input{Text: masked.Text, Commands: s.modelCatalogue(ctx, c), Tools: tools, Lang: info, Earlier: maskedEarlier,
		Waiting: masked.Hide(cmp.Or(s.waitingWords(c), c.waitingWas)), Hint: hint}
	release, err := s.reserveAI(ctx, c.tenant.ID, "understand", understand.RequestFor(in, 0).Estimate(), chatAIReservation)
	if err != nil {
		return nil, nil //nolint:nilerr // over the budget: the short answer follows
	}
	defer release()
	res, resp, err := (&understand.Helper{Provider: model}).UnderstandIn(ctx, in)
	res, unmasked := unmaskResult(masked, res)
	outcome, errText := "valid", ""
	switch {
	case errors.Is(err, understand.ErrUnusable):
		outcome = "unparseable"
	case err != nil:
		outcome, errText = "error", err.Error()
	case res.Kind == understand.Command && (!unmasked || understoodRefused(c, res.Command)):
		outcome = "refused"
	case (res.Kind == understand.Action || res.Kind == understand.Topic) && !s.knownToModel(ctx, c, res):
		outcome = "refused"
	case res.Kind == understand.Tool && !s.knownTool(ctx, c, res):
		outcome = "refused"
	}
	s.recordModelCall(ctx, c, "understand", "understand", model, resp, outcome, errText)
	if err != nil {
		if !errors.Is(err, understand.ErrUnusable) && !errors.Is(err, ai.ErrNotConfigured) {
			s.Logger.Warn("chat: asking the model about a message", "err", err)
		}
		return nil, nil
	}
	got := &modelRead{text: text, window: window, res: res, unmasked: unmasked, outcome: outcome}
	if v != nil {
		v.model = got
	}
	return got, nil
}

func (s *Server) understandWith(ctx context.Context, c *chat, text string, first bool) (bool, error) {
	got, err := s.askModel(ctx, c, text)
	if got == nil || err != nil {
		return false, err
	}
	window, res, unmasked, outcome := got.window, got.res, got.unmasked, got.outcome
	switch res.Kind {
	case understand.Action, understand.Topic:
		if outcome == "refused" {
			return false, nil
		}
		if res.Kind == understand.Action {
			// The model's values, checked against the message by the
			// engine (chat_engine.go): one it does not hold is asked for.
			a, _ := chatActionByID(res.ID)
			var refused []string
			given := res.Values
			res.Values, refused = s.groundModel(ctx, c, text, a, res.Values)
			// Not in the message: the person's own earlier words in the
			// window may hold it ("ispend", then "They paid 17,000"),
			// never Taskiem's (chat-understanding-plan.md, PR 2).
			if len(refused) > 0 && len(window) > 0 {
				var leaned []string
				res.Values, refused, leaned = s.groundEarlier(ctx, c, personWords(window), a, given, res.Values, refused)
				if len(leaned) > 0 {
					s.Logger.Info("chat understanding: values from earlier in the conversation", "action", a.ID, "fields", leaned)
				}
			}
			if len(refused) > 0 {
				s.Logger.Info("chat understanding: the model's values not in the message", "action", a.ID, "fields", refused)
			}
		}
		c.engine = nil
		return true, s.modelPicked(ctx, c, res)
	case understand.Tool:
		// One of the business's own tools: its values shown before
		// anything runs, or two to pick from (tools_read.go).
		if outcome == "refused" {
			return false, nil
		}
		return true, s.waToolProposed(ctx, c, res)
	case understand.Ask:
		if er := c.engine; er != nil && er.Action == "pay.account" {
			// What a payment to an account number needs is asked by
			// Taskiem itself, with the banks it can be at (pay_ask.go).
			if p, ok := payAskFromAction(text, sureValues(er.Values, er.Unsure)); ok {
				c.engine = nil
				return true, s.payAskOrGo(ctx, c, p)
			}
		}
		// The answer comes next, read with this message.
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Understand: &chatUnderstand{Said: text}}, waPendingTTL); err != nil {
			return true, err
		}
		return true, c.say(ctx, s, whatsapp.SafeText(res.Reply))
	case understand.Cannot:
		if first {
			// The commands may still know it; if none does, this is
			// what is said.
			c.modelCannot = res.Reply
			return false, nil
		}
		if c.cards() {
			if err := c.say(ctx, s, whatsapp.SafeText(res.Reply)); err != nil {
				return true, err
			}
			return true, s.sayMenu(ctx, c, chatMenuMsg{Line: c.t("menu.here_help")})
		}
		return true, c.say(ctx, s, whatsapp.SafeText(res.Reply)+"\n\n"+c.t("wa.not_understood_help"))
	}
	if !unmasked || understoodRefused(c, res.Command) {
		return false, nil
	}
	// One of the catalogue's commands: that action, with the values its
	// words hold, done or read back in words as the action's own is
	// (modelPicked), never the command's text. First, before one that
	// asks by itself is run as given: its values are the model's, checked
	// against the person's words like any action's.
	if id := typedActionID(res.Command, lang.Match{}, false); id != "" {
		if a, ok := chatActionByID(id); ok && s.mayAct(c, s.chatAreas(ctx, c), a) {
			kinds := knownKindsFor([]chatAction{a})
			er := engineRead(res.Command, []chatAction{a}, understanding.Options{Known: s.chatKnown(ctx, c, kinds)})
			values := map[string]string{}
			if er.Action == a.ID {
				values = sureValues(er.Values, er.Unsure)
			}
			// What the engine did not read, as the command's shape holds it.
			for k, v := range typedValues(a, res.Command) {
				if _, ok := values[k]; !ok && v != "" {
					values[k] = v
				}
			}
			// The command is the model's words: each value checked against
			// the person's, as an action's are (the message, then their own
			// earlier words, never Taskiem's); one refused is asked.
			given := values
			var refused []string
			values, refused = s.groundModel(ctx, c, text, a, values)
			if len(refused) > 0 && len(window) > 0 {
				values, refused, _ = s.groundEarlier(ctx, c, personWords(window), a, given, values, refused)
			}
			if len(refused) > 0 {
				s.Logger.Info("chat understanding: the model's command's values not in the person's words", "action", a.ID, "fields", refused)
			}
			c.engine = nil
			return true, s.modelPicked(ctx, c, understand.Result{Kind: understand.Action, ID: a.ID, Values: values})
		}
	}
	if understoodAtOnce(res.Command) {
		return true, s.waUnderstood(ctx, c, res.Command)
	}
	if err := s.saveSession(ctx, c, stateConfirming, chatData{Understand: &chatUnderstand{Command: res.Command}, Nonce: uuid.NewString()}, waPendingTTL); err != nil {
		return true, err
	}
	return true, c.say(ctx, s, c.t("wa.understood.confirm", "command", whatsapp.SafeText(res.Command)), understoodButtons(c)...)
}

// modelAnswer reads, with the model, a reply to a question Taskiem asked
// that its own words did not recognise (the buying question, what a
// business buys §6: "add 10 bags of rice" in reply to How should we treat
// it? is Add to stock). The model is given the question and the answers it
// takes in place of the commands, within the plan's AI feature, the
// business's budget and the chat's hourly limit, as waUnderstand; it
// answers one of them as a command. "" when the model is not there, gives
// none, or gives what it may not (yes, no, cancel).
func (s *Server) modelAnswer(ctx context.Context, c *chat, text, question string, answers []string) string {
	model := s.chatModel()
	if model == nil || c.p == nil || strings.TrimSpace(text) == "" || !s.aiOnPlan(ctx, c) {
		return ""
	}
	if limit, used, err := s.aiBudget(ctx, c.tenant.ID); err != nil || (limit > 0 && used >= limit) {
		return ""
	}
	if !s.limiter("wa-understand:"+c.tenant.ID.String()+":"+c.addr, time.Hour/understandPerHour, understandPerHour).Allow() {
		return ""
	}
	info, _ := lang.Lookup(c.lang.Tag)
	if info.Tag == "" {
		info, _ = lang.Lookup(lang.EN)
	}
	commands := "The person was just asked this question, and their message answers it:\n<question>\n" + question + "\n</question>\n" +
		"Its answers, as commands (write the one the message means, in this shape, in English):\n- " + strings.Join(answers, "\n- ") +
		"\nIf the message is not an answer to the question, answer cannot."
	masked := maskForModel(text)
	release, err := s.reserveAI(ctx, c.tenant.ID, "understand", understand.Request(masked.Text, commands, nil, info, 0).Estimate(), chatAIReservation)
	if err != nil {
		return ""
	}
	defer release()
	res, resp, err := (&understand.Helper{Provider: model}).Understand(ctx, masked.Text, commands, nil, info)
	res, unmasked := unmaskResult(masked, res)
	outcome, errText := "valid", ""
	switch {
	case errors.Is(err, understand.ErrUnusable):
		outcome = "unparseable"
	case err != nil:
		outcome, errText = "error", err.Error()
	case res.Kind != understand.Command || !unmasked || understoodRefused(c, res.Command):
		outcome = "refused"
	}
	s.recordModelCall(ctx, c, "understand", "answer", model, resp, outcome, errText)
	if outcome != "valid" {
		return ""
	}
	return res.Command
}

func understoodButtons(c *chat) []whatsapp.Button {
	return []whatsapp.Button{{ID: "yes", Title: c.t("button.yes")}, {ID: "no", Title: c.t("button.no")}}
}

// waUnderstood reads a command from the model as if typed, once: what it
// does not recognise either gets the short answer, not the model again.
func (s *Server) waUnderstood(ctx context.Context, c *chat, command string) error {
	c.in.Text, c.in.Reply, c.in.Quoted = command, "", ""
	c.understood = true
	err := s.waCommand(ctx, c)
	// Something carried out (an action read at once, or Yes to one): what
	// was said before is not given to the model again; a command that asks
	// questions of its own keeps them in its session, not the window.
	if err == nil && c.state == stateIdle {
		s.clearWindow(ctx, c)
	}
	return err
}

// waUnderstandReply answers what the model's help left waiting: Yes or No
// to a command, or the answer to its question. Any other message lets the
// command go and is read as a new one.
func (s *Server) waUnderstandReply(ctx context.Context, c *chat, text, cmd string) error {
	u := *c.data.Understand
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if u.Said != "" {
		// Taskiem's own reading looks first: a whole command (a payment
		// typed whole, account details, a sale, stock in, "balance") is a
		// new message, read as itself, the model's question let go; never
		// added to what the model asked about, where it was lost (the
		// founder, 6 December 2026). Anything else answers the question.
		if s.wholeCommand(ctx, c, text) {
			c.typedSeen = false
			return s.waCommand(ctx, c)
		}
		if done, err := s.waUnderstand(ctx, c, u.Said+"\n"+text); done || err != nil {
			return err
		}
		return c.say(ctx, s, notUnderstood(c))
	}
	switch cmd {
	case "yes", "y", "confirm":
		return s.waUnderstood(ctx, c, u.Command)
	case "no", "n":
		return c.say(ctx, s, c.t("wa.understood.left"))
	case "change":
		// Its form, or its questions, again with what was read.
		if a, ok := chatActionByID(u.Action); ok && s.mayAct(c, s.chatAreas(ctx, c), a) {
			return s.changeReadBack(ctx, c, a, u.Values)
		}
	}
	return s.waCommand(ctx, c)
}

// changeReadBack opens a change read back for its values to be changed:
// in the app and on the web its form, filled in; elsewhere its questions,
// each with what was read.
func (s *Server) changeReadBack(ctx context.Context, c *chat, a chatAction, values map[string]string) error {
	if c.cards() {
		return s.sayMenu(ctx, c, chatMenuMsg{Topic: a.Topic, Pick: a.ID, Values: values, Tip: a.Shortcut,
			Line: c.t("menu.about", "topic", word(c.lang.Tag, topicWordID(mustTopic(a.Topic)), mustTopic(a.Topic).Name))})
	}
	// Each question again, with what was read: "same" keeps it.
	return s.stepsNext(ctx, c, a, &chatSteps{Action: a.ID, Values: map[string]string{}, Was: values}, c.t("menu.change_words"))
}

// standsAlone reports whether a message is a request of its own, not an
// answer to a question: a payment typed whole, or account details.
func standsAlone(text string) bool {
	if _, ok := readPayWords(text); ok {
		return true
	}
	_, ok := pastedAccount(text)
	return ok
}

// wholeCommand reports whether a message, by itself, is a whole command
// Taskiem's own reading would do, with no model: a payment typed whole or
// account details (standsAlone); airtime or a bill bought for someone,
// with how much; the wallet's "balance" and "my account number"; a saved
// thing kept, grouped or reminded of; stock counted in ("add 10 bags of
// rice"), an invoice with its amount ("invoice Ada 50k"), money spent or
// cashed in with its amount, in any language, what it was among it
// ("cash in 50,000 loan from Ade", "cash in 30k for POS settlement"); or what the understanding engine reads as one
// action with every value it needs, no doubt in them (engineReadChat:
// "sold 2 bags of rice 30k", "Ada owes 5k for rice"). A word or a value
// alone ("stock", "yes", "other", "22k", "Ada", "tomorrow", a bank's name,
// a number) is never one, nor a command missing what it needs ("add
// rice", "invoice Ada"): those answer the question asked.
func (s *Server) wholeCommand(ctx context.Context, c *chat, text string) bool {
	t := strings.TrimSpace(text)
	if t == "" || c.in.Reply != "" || c.p == nil {
		return false
	}
	if standsAlone(t) {
		return true
	}
	// Airtime and bills with how much, or what (data, a TV plan renewed):
	// "recharge airtime for @ada" is a command missing its amount.
	if a, ok := readAirtime(t); ok && (a.AmountKobo > 0 || a.Data) {
		return true
	}
	// A TV plan only with its bouquet said: "renew my dstv compact,
	// smartcard …" whose bouquet the words lost is the model's to read.
	if b, ok := readBillWords(t); ok && (b.Kobo > 0 || b.Category == "tv" && b.Product != "") {
		return true
	}
	for _, re := range []*regexp.Regexp{savedSaveWords, smartGroupWords, smartUngroupWords, smartAddWords, smartRemoveWords, smartMainWords,
		smartLabelWords, remindWords, remindStop, payMyListWords, payTheseWords} {
		if re.MatchString(t) {
			return true
		}
	}
	cmd := normalizeCommand(t)
	if c.p.you {
		_, ok := lang.MatchYou(t, c.lang.Match())
		return ok
	}
	if _, ok := receiveAsked(cmd); ok {
		return true
	}
	// Things to deliver to a saved place ("deliver 2 bags of rice to @ade").
	if _, ok := readDeliverItems(t); ok && s.Purchases.Ready() && s.Stock.Ready() {
		return true
	}
	on := s.chatAreas(ctx, c)
	if on.On(areas.Stock) && s.Stock.Ready() {
		if _, ok := stock.ParseCountIn(t); ok {
			return true
		}
	}
	if on.On(areas.Money) {
		if _, _, _, ok := parseInvoiceCommand(t); ok && s.Invoices != nil {
			return true
		}
		if _, command, ok := parseMoneyCommand(t); command && ok {
			return true
		}
		// Cash in or out, or spending, in the person's language with its
		// amount ("owó wọlé 50,000 owó yá"), what it was among it.
		if mm, matched := lang.MatchIntent(t, c.lang.Match()); matched && mm.Language != lang.EN {
			if _, command, ok := parseMoneyWords(mm); command && ok {
				return true
			}
		}
	}
	er := s.engineReadChat(ctx, c, t)
	return er != nil && er.Action != "" && er.Sure
}

// accountHint tells the model the account details the engine read in a
// message no action's words said ("9128940507 / Monie point"): the
// number, behind its placeholder, is an account's at that bank, not a
// phone. "" when the message has none.
func accountHint(masked understanding.Masked, text string) string {
	rd := understanding.ReadPayment(text, understanding.Options{})
	number, bank := rd.Get("account_number"), rd.Get("bank")
	if !rd.Found || number == "" || bank == "" {
		return ""
	}
	return "\nTaskiem's own reading of the message (it may be wrong; the message decides): " + hintMasked(masked, number) +
		" is a bank account number at " + bank + ", not a phone; the action pay.account pays it.\n"
}

// modelCatalogue is what the model is told the person can do (spec §8.1):
// their own catalogue, each action with its id, what it does, the values
// it takes and its command as an example; then the other commands, as the
// help gives them.
func (s *Server) modelCatalogue(ctx context.Context, c *chat) string {
	var b strings.Builder
	for _, t := range s.topicsFor(ctx, c) {
		fmt.Fprintf(&b, "Topic %s: %s\n", t.ID, t.Name)
		for _, a := range s.actionsOf(ctx, c, t.ID) {
			fmt.Fprintf(&b, "- %s: %s (%s).", a.ID, a.Title, a.Line)
			if len(a.Fields) > 0 {
				var fs []string
				for _, f := range a.Fields {
					x := f.Key + " (" + f.Kind
					if len(f.Choices) > 0 {
						x += ": " + strings.Join(f.Choices, ", ")
					}
					if f.Optional {
						x += ", may be left out"
					}
					fs = append(fs, x+")")
				}
				b.WriteString(" Values: " + strings.Join(fs, ", ") + ".")
			}
			if a.Shortcut != "" {
				b.WriteString(" Example: " + a.Shortcut)
			}
			b.WriteString("\n")
		}
	}
	if c.p.you {
		// The person's own money (You): what You reads, no business's.
		b.WriteString("\nOther commands:\n" + youModelCommands(c))
		if line := s.savedNamesLine(ctx, c); line != "" {
			b.WriteString("\n" + line + "\n")
		}
		b.WriteString("\nThis is the person's own money on Taskiem (You), not a business: a business's work (sales, stock, invoices, orders) is not done here; say so if they ask for it.\n")
		return b.String()
	}
	b.WriteString("\nOther commands:\n" + s.waHelp(c))
	b.WriteString(s.modelAlsoCommands(c))
	// The person's saved things, by name and kind only (saved objects).
	if line := s.savedNamesLine(ctx, c); line != "" {
		b.WriteString("\n" + line + "\n")
	}
	// Who the business is, and the businesses linked with it, by name: a
	// business's name, never a person's (its customers' names are not
	// sent; those the message names are, beside it: modelPeopleHint).
	b.WriteString(s.modelBusinessLine(ctx, c))
	return b.String()
}

// youModelCommands are the commands the person's Taskiem chat on You
// reads (you_chat.go), for the model, in their exact shapes: paying and
// buying from the wallet (not while it is on hold or closed), the wallet's
// words, a share or an order paid, the saved things.
func youModelCommands(c *chat) string {
	var lines []string
	if c.p.youHeld == "" {
		lines = append(lines,
			"• *send 5k to @chidi for transport*, *send 20,000 to 0123456789 gtbank*: pays someone from the wallet (a group's @name uses its bank account; asked which when it has two)",
			c.t("wa.help.buy"),
			"• *pay my share*, *pay my share to @tolu*, *pay order 1234*: pays a share card or an order from the wallet")
	}
	lines = append(lines,
		"• *balance*: the wallet's balance; *my account number*: the wallet's account number, to be paid into",
		"• *my orders*: where the person's own orders are",
		c.t("wa.help.saved"),
		"• *group @a and @b as @name*, *ungroup @name*: saved things grouped under one name",
		c.t("wa.help.cancel"))
	return strings.Join(lines, "\n") + "\n"
}

// modelAlsoCommands are commands the chat reads that the help does not
// list, told to the model in their exact shapes, so a message meaning one
// is given as it, never as the nearest action (the founder, 22 December
// 2026: a recharge read as Pay someone). For the model only: the help
// people read stays short. Each as its handler allows it; a handler still
// refuses one the person may not do.
func (s *Server) modelAlsoCommands(c *chat) string {
	var lines []string
	if c.p.Can(PermInvoiceRead) {
		lines = append(lines,
			"• *balance*: the business's wallet balance; *my account number*: the account customers pay into",
			"• *what did I spend this month?* (or this week, today): the spending, by what it went on")
	}
	if c.p.Can(PermChatTrade) {
		lines = append(lines,
			"• *ask Dangote how much is a bag of cement?*: a message to a linked business, by its name",
			"• *links*: the linked businesses; *who sells cement?*: businesses to link with; *link with Dangote Depot*: ask to link")
	}
	if s.Purchases.Ready() && s.Stock.Ready() {
		lines = append(lines, "• *buy 2 bags of cement from @Dangote Depot, deliver to @warehouse*: an order to a linked business, from its price list (@ and the business's name; the place optional)",
			"• *deliver 2 bags of cement to @warehouse*: the same with no supplier said: ordered from the linked supplier who sells it, asked which when several do")
	}
	if c.p.Can(PermTableEdit) && s.Stock.Ready() {
		lines = append(lines, "• *1 carton of Indomie is 40 pieces*: how many of one unit are in another, for counting and selling")
	}
	if c.p.Can(PermMemberManage) {
		lines = append(lines, "• *invite 08031234567 as cashier* (a role the business has: cashier, admin, viewer…): a new member of the business, confirmed with Yes")
	}
	lines = append(lines,
		"• *clock in*, *clock out*, *who is in*: the shift's clock",
		"• *my day*, *my week*, *my month*: the person's own figures")
	return "\nAlso understood (commands, in these shapes):\n" + strings.Join(lines, "\n") + "\n"
}

// modelBusinessLine tells the model the business's own name (never the one
// invoiced, owing or paid) and the businesses linked with it, which may be
// invoiced, owe or be paid by their names, written however the person
// writes them.
func (s *Server) modelBusinessLine(ctx context.Context, c *chat) string {
	var b strings.Builder
	if c.tenant.Name != "" {
		fmt.Fprintf(&b, "\nThis business is %q: it is never the customer, the one who owes or the one paid.\n", c.tenant.Name)
	}
	var names []string
	_ = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		ls, _, err := links.ListTx(ctx, tx)
		for _, l := range ls {
			if l.State == links.Active && strings.TrimSpace(l.Name) != "" && len(names) < 100 {
				names = append(names, fmt.Sprintf("%q", l.Name))
			}
		}
		return err
	})
	if len(names) > 0 {
		b.WriteString("Businesses linked with this one (each may be invoiced, owe or be paid by its name): " + strings.Join(names, ", ") + ".\n")
	}
	return b.String()
}

// modelPeopleHint names the business's customers the message itself names
// (from the book and its invoices), for the model to take as written: none
// other is sent.
func (s *Server) modelPeopleHint(ctx context.Context, c *chat, text string) string {
	if s.Invoices == nil || !c.p.Can(PermInvoiceManage) {
		return ""
	}
	known := s.chatKnown(ctx, c, customers)
	if len(known) == 0 {
		return ""
	}
	var names []string
	for _, e := range understanding.Read(text, understanding.Options{Known: known}).KnownOf(customers) {
		if n := noPossessive(text[e.Span.Start:e.Span.End]); n != "" && !slices.Contains(names, n) {
			names = append(names, fmt.Sprintf("%q", n))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "\nCustomers of this business the message names: " + strings.Join(names, ", ") + ".\n"
}

// knownToModel reports whether the model's action or topic is the
// person's own to use.
func (s *Server) knownToModel(ctx context.Context, c *chat, res understand.Result) bool {
	if res.Kind == understand.Topic {
		_, ok := chatTopicByID(res.ID)
		return ok && len(s.actionsOf(ctx, c, res.ID)) > 0
	}
	a, ok := chatActionByID(res.ID)
	return ok && s.mayAct(c, s.chatAreas(ctx, c), a)
}

// modelPicked does what the model picked (spec §8.1): a topic's menu, with
// the action it leans to first; or the action, at once with every value it
// needs, else asking for the rest with those given taken.
func (s *Server) modelPicked(ctx context.Context, c *chat, res understand.Result) error {
	if res.Kind == understand.Topic {
		t, _ := chatTopicByID(res.ID)
		m := chatMenuMsg{Topic: t.ID, Line: c.t("menu.about", "topic", word(c.lang.Tag, topicWordID(t), t.Name))}
		if p, ok := chatActionByID(res.Pick); ok && p.Topic == t.ID && s.mayAct(c, s.chatAreas(ctx, c), p) {
			m.Pick, m.Tip = p.ID, p.Shortcut
		}
		return s.sayMenu(ctx, c, m)
	}
	a, _ := chatActionByID(res.ID)
	values := takenValues(a, res.Values)
	s.actionUsed(ctx, c, a.ID)
	if len(a.Fields) == 0 {
		if a.Opens == opensShow || a.Opens == opensQuestions {
			return s.stepsDone(ctx, c, a, &chatSteps{Action: a.ID, Values: map[string]string{}})
		}
		// A form or a page: its row, picked, in its topic's menu here; its
		// link elsewhere.
		if c.cards() {
			return s.sayMenu(ctx, c, chatMenuMsg{Topic: a.Topic, Pick: a.ID, Tip: a.Shortcut})
		}
		return s.menuAct(ctx, c, a.ID)
	}
	missing := false
	for _, f := range a.Fields {
		if _, ok := values[f.Key]; !ok && !f.Optional {
			missing = true
		}
	}
	if !missing {
		for _, f := range a.Fields {
			if _, ok := values[f.Key]; !ok {
				values[f.Key] = ""
			}
		}
		return s.stepsDone(ctx, c, a, &chatSteps{Action: a.ID, Values: values})
	}
	// An account number to pay, in part: only what is missing is asked
	// (pay_ask.go), its digits checked.
	if a.ID == "pay.account" {
		if p, ok := payAskFromAction(c.in.Text, values); ok {
			return s.payAskOrGo(ctx, c, p)
		}
	}
	// In the app and on the web: the action's row, picked and filled in,
	// opens its form there (M4); and under it the first question missing,
	// in words, kept waiting as on WhatsApp, so typed words answer it
	// (chat-understanding-plan.md, PR 2: "questions asked twice").
	if c.cards() {
		if err := s.sayMenu(ctx, c, chatMenuMsg{Topic: a.Topic, Pick: a.ID, Values: values, Tip: a.Shortcut,
			Line: c.t("menu.about", "topic", word(c.lang.Tag, topicWordID(mustTopic(a.Topic)), mustTopic(a.Topic).Name))}); err != nil {
			return err
		}
	}
	st := &chatSteps{Action: a.ID, Values: values, Card: c.cards()}
	before := ""
	if given := valuesInWords(a, values); given != "" {
		before = c.t("menu.taken", "title", word(c.lang.Tag, titleWordID(a), a.Title), "values", given)
	}
	return s.stepsNext(ctx, c, a, st, before)
}

// takenValues are the model's values an action can take: its own fields',
// each as its question would take it (a choice one of its choices; a
// phone, an amount or an order's number of the right shape). Any other is
// left to be asked.
func takenValues(a chatAction, given map[string]string) map[string]string {
	out := map[string]string{}
	for _, f := range a.Fields {
		v, ok := given[f.Key]
		if !ok || strings.TrimSpace(v) == "" {
			continue
		}
		v = strings.TrimSpace(v)
		// An order or a booking chosen as "TK-A1B2C3 · Ada": its number.
		if ref, _, ok := strings.Cut(v, refSep); ok && (f.Kind == "order" || f.Kind == "booking") {
			v = strings.TrimSpace(ref)
		}
		if f.Kind == "choice" {
			match := ""
			for _, ch := range f.Choices {
				if strings.EqualFold(ch, v) {
					match = ch
				}
			}
			if match == "" {
				continue
			}
			v = match
		}
		if stepsCheck(f.Kind, v) != "" {
			continue
		}
		out[f.Key] = v
	}
	return out
}

func mustTopic(id string) chatTopic {
	t, _ := chatTopicByID(id)
	return t
}

// ownForm reports whether a typed message is a command in its own form,
// for Taskiem's commands to read with no model (chat-understanding-plan.md,
// "Model first"): a press or a quoted reply; a "/" shortcut; a word or
// two; a command
// word of the word lists alone ("balance", "help", "hi"); a catalogue's
// command typed in full ("who owes me", "invoice Ada 25,000 for rice"),
// an order to a supplier by name ("order 10 bags of rice from dangote"),
// one of the business's own tools by its command or its words ("fuel
// 4500 diesel"),
// by its own words (typedInFull), or a word list's command in another
// language with what it needs;
// an order to a linked business by "@"; a saved thing's name alone
// ("@mum"); a topic's name; or a whole command (wholeCommand). Anything
// else is the person's own words, for the model first.
func (s *Server) ownForm(ctx context.Context, c *chat, text string) bool {
	t := strings.TrimSpace(text)
	cmd := normalizeCommand(t)
	if cmd == "" || c.in.Reply != "" || c.in.Quoted != "" || c.p == nil || strings.HasPrefix(cmd, "/") {
		return true
	}
	for _, p := range []string{linkPrefix, orderPrefix, billPairPrefix, taskPrefix} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	// A word or two ("links", "my suppliers", "ispend"): the commands
	// read it first; the model after them, if none does, as before.
	if len(strings.Fields(cmd)) <= 2 {
		return true
	}
	// A word list's command ("balance", "help", "language yo", "switch
	// Acme", "find rice"); those whose words after it say what money or
	// things moved are read whole (wholeCommand) or by the model.
	// Only the command's word alone: with more words after it, the words
	// are the person's own, for the model first (the commands read them
	// after it when it cannot help).
	m, matched := lang.MatchIntent(t, c.lang.Match())
	if matched && strings.TrimSpace(m.Arg) == "" {
		return true
	}
	if typedInFull(t) || matched && m.Language != lang.EN && typedActionID(t, m, matched) != "" {
		return true
	}
	if _, ok := chatTopicNamed(cmd); ok {
		return true
	}
	if savedNameAlone.MatchString(t) || orderLinesRe.MatchString(t) || s.mentionOrderTo(ctx, c, t) || s.callsOwnTool(ctx, c, t) {
		return true
	}
	// A recharge with no amount anywhere in it: how much is asked
	// (pay_ask.go).
	if airtimeNoAmount(t) {
		return true
	}
	return s.wholeCommand(ctx, c, t)
}

// savedNameAlone is a saved thing's name alone: "@mum", "@car-insurance".
var savedNameAlone = regexp.MustCompile(`^@[\p{L}\p{N}][\p{L}\p{N}_.-]*$`)

// mentionOrderTo reports whether a message is an order to linked
// businesses by "@" ("buy 400 bags of cement from @Dangote"): an order's
// words, and every name mentioned one of the business's links.
func (s *Server) mentionOrderTo(ctx context.Context, c *chat, text string) bool {
	if !strings.Contains(text, "@") || !orderVerbRe.MatchString(text) {
		return false
	}
	var linked []links.Link
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		linked, _, err = links.ListTx(ctx, tx)
		return err
	}); err != nil {
		return false
	}
	mo := parseMentions(text, linked)
	return len(mo.Parts) > 0 && len(mo.Unknown) == 0
}

// callsOwnTool reports whether a message calls one of the business's own
// tools by its command or the words it says at the start (toolCalled).
func (s *Server) callsOwnTool(ctx context.Context, c *chat, text string) bool {
	if !c.p.Can(PermRunStart) {
		return false
	}
	tools, err := s.chatToolsOf(ctx, c.tenant.ID)
	if err != nil || len(tools) == 0 {
		return false
	}
	_, _, ok := toolCalled(tools, text)
	return ok
}

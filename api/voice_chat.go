package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Voice on WhatsApp (docs/spec/voice.md §12, §25.3; B4). A voice note to
// Taskiem, from a person of a business that has voice on (Settings ›
// Voice), is a voice command as the app's microphone makes: kept with
// its recording, read in the order said, and what it came to said back
// in the chat it came from. Recorded at once, with Undo. What waits is a
// question in a message with buttons: its likely answers, Just keep it,
// or Send and Don't send for a held message. A tap answers it, and so
// does a reply to the question, in words or a voice note; a voice note
// that replies to nothing is a new one. Telegram, the same.
//
// The buttons and replies do what the app's do, through the same
// handlers, as the person: their rights decide.

// voiceButtonPrefix starts a voice command's button: vc:<what>:<id>,
// and for an answer vc:a:<id>:<choice>:<pin> (the choice's place, so the
// id stays within Telegram's 64 bytes, and a pin of its value: a tap on a
// question asked again since is not taken for the new one's answer).
const voiceButtonPrefix = "vc:"

// voiceChatKey carries, on a request voiceCall makes, the chat a voice
// note came from: never set by a request from outside.
type voiceChatKey struct{}

// ownApp: said to a business's own WhatsApp app (its rights capped as
// typed words there are); forwarded: sent on from someone else.
type voiceChatFrom struct {
	channel, addr     string
	ownApp, forwarded bool
}

// voiceChatOn reports whether a voice note in c is a voice command: a
// person's, on WhatsApp or Telegram, in a business that takes voice notes
// in its chats (Languages) and has voice on (Settings › Voice), where the
// recordings can be put in words.
func (s *Server) voiceChatOn(ctx context.Context, c *chat) (bool, error) {
	if c.p == nil || c.p.UserID == uuid.Nil || !s.voiceOn(c.lang.Channel) {
		return false, nil
	}
	if n := c.ch.Name(); n != "whatsapp" && n != "telegram" {
		return false, nil
	}
	var on bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		set, err := voiceSettingsTx(ctx, tx, c.tenant.ID)
		on = set.On
		return err
	})
	return on, err
}

// waVoiceCommand keeps a voice note as a voice command; false when voice
// commands are not on for it (the older reading as typed then answers).
func (s *Server) waVoiceCommand(ctx context.Context, c *chat) (bool, error) {
	if on, err := s.voiceChatOn(ctx, c); err != nil {
		return false, err
	} else if !on {
		// Off for the business: said so, and who turns it on.
		if n := c.ch.Name(); c.p != nil && c.p.UserID != uuid.Nil && s.Voice != nil && s.Voice.Provider != nil && (n == "whatsapp" || n == "telegram") {
			return true, c.say(ctx, s, voiceOffFor(c.p)+".")
		}
		return false, nil
	}
	if !s.limiter("wa-voice:"+c.addr, 30*time.Second, 10).Allow() {
		return true, c.say(ctx, s, c.t("voice.too_many"))
	}
	data, mime, _, err := s.fetchVoice(ctx, c, voiceMaxBytes)
	if errors.Is(err, whatsapp.ErrMediaTooLarge) {
		return true, c.say(ctx, s, c.t("voice.too_large"))
	}
	if err != nil {
		s.Logger.Warn("voice: fetching a voice note", "channel", c.ch.Name(), "err", err)
		return true, c.say(ctx, s, c.t("voice.failed"))
	}
	id, err := uuid.NewV7()
	if err != nil {
		return true, err
	}
	body, ctype, err := voiceForm(map[string]string{"id": id.String(), "said_at": time.Now().Format(time.RFC3339Nano), "where": c.ch.Name()}, data, mime)
	if err != nil {
		return true, err
	}
	from := context.WithValue(ctx, voiceChatKey{}, voiceChatFrom{channel: c.ch.Name(), addr: c.addr,
		ownApp: c.wa != nil && c.wa.OwnApp || c.ownApp, forwarded: c.in.Forwarded})
	v, err := s.voiceCall(from, c.p, s.voiceAdd, uuid.Nil, ctype, body)
	if err != nil {
		var ce *voiceCallError
		if errors.As(err, &ce) && ce.status < 500 {
			return true, c.say(ctx, s, ce.msg)
		}
		return true, err
	}
	// Over the day's or the month's allowance: kept, not read, and asked
	// about at once. Otherwise what it came to is said once it is read.
	if v.State == "unsorted" {
		return true, s.voiceSay(ctx, c, v)
	}
	return true, nil
}

// waVoicePress is a voice command's button: an answer, Just keep it,
// Send, Don't send, Nothing to do or Undo. The command is the person's in
// whichever of their businesses it is in, not only the one the chat is
// with now.
func (s *Server) waVoicePress(ctx context.Context, c *chat, reply string) error {
	parts := strings.Split(strings.TrimPrefix(reply, voiceButtonPrefix), ":")
	if len(parts) < 2 || c.p == nil {
		return c.say(ctx, s, voiceGoneWords)
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return c.say(ctx, s, voiceGoneWords)
	}
	c, err = s.voiceChatFor(ctx, c, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c.say(ctx, s, voiceGoneWords)
	}
	if err != nil {
		return err
	}
	var h http.HandlerFunc
	body := []byte("{}")
	switch parts[0] {
	case "a":
		if len(parts) != 4 {
			return c.say(ctx, s, voiceChangedWords)
		}
		i, err := strconv.Atoi(parts[2])
		if err != nil {
			return c.say(ctx, s, voiceGoneWords)
		}
		v, err := s.voiceLoad(ctx, c.tenant.ID, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return c.say(ctx, s, voiceGoneWords)
		}
		if err != nil {
			return err
		}
		if v.State != "unsorted" && v.State != "waiting" {
			return c.say(ctx, s, voiceSortedWords)
		}
		if i < 0 || i >= len(v.Choices) || voicePin(v.Choices[i].Value) != parts[3] {
			return c.say(ctx, s, voiceChangedWords)
		}
		h = s.voiceAnswer
		body, _ = json.Marshal(map[string]string{"value": v.Choices[i].Value})
	case "k":
		h = s.voiceKeepNote
	case "s":
		h = s.voiceSend
	case "n":
		h = s.voiceDontSend
	case "x":
		h = s.voiceNothing
	case "u":
		h = s.voiceUndo
	case "w":
		h = s.voiceWrong // a rider's step (voice_riders.go)
	default:
		return c.say(ctx, s, voiceGoneWords)
	}
	v, err := s.voiceCall(voiceChatCtx(ctx, c), c.p, h, id, "application/json", body)
	if err != nil {
		return s.voiceSayRefused(ctx, c, err)
	}
	return s.voiceSay(ctx, c, v)
}

// voicePin is the pin of a choice's value an answer's button carries.
func voicePin(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:4])
}

// voiceChatCtx is ctx for a button or a reply on a business's own
// WhatsApp app: what it sorts is read with the rights capped as there.
func voiceChatCtx(ctx context.Context, c *chat) context.Context {
	if c.wa != nil && c.wa.OwnApp || c.ownApp {
		return context.WithValue(ctx, voiceOwnAppKey{}, true)
	}
	return ctx
}

// voiceChatFor is c with the business a command is in, of the person's
// businesses (on a business's own number, only that one), as the person
// is there; pgx.ErrNoRows when it is in none of them.
func (s *Server) voiceChatFor(ctx context.Context, c *chat, id uuid.UUID) (*chat, error) {
	var tenant uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, voiceChatTenants(c), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT tenant_id FROM voice_commands WHERE id = $1 AND tenant_id = ANY ($2)`, id, voiceChatTenants(c)).Scan(&tenant)
	})
	if err != nil {
		return c, err
	}
	return s.voiceChatIn(ctx, c, tenant)
}

// voiceChatTenants are the businesses a chat's voice buttons and replies
// may be of.
func voiceChatTenants(c *chat) []uuid.UUID {
	if c.wa != nil && c.wa.OwnApp || c.ownApp || len(c.tenants) == 0 {
		return []uuid.UUID{c.tenant.ID}
	}
	ids := make([]uuid.UUID, 0, len(c.tenants))
	for _, t := range c.tenants {
		ids = append(ids, t.ID)
	}
	return ids
}

// voiceChatIn is c as with tenant, the person as they are there.
func (s *Server) voiceChatIn(ctx context.Context, c *chat, tenant uuid.UUID) (*chat, error) {
	if tenant == c.tenant.ID {
		return c, nil
	}
	ref := tenantRef{ID: tenant}
	for _, t := range c.tenants {
		if t.ID == tenant {
			ref = t
		}
	}
	p, err := s.principalOf(ctx, tenant, c.p.UserID)
	if errors.Is(err, errNotMember) {
		return c, pgx.ErrNoRows
	}
	if err != nil {
		return c, err
	}
	return &chat{ch: c.ch, wa: c.wa, addr: c.addr, in: c.in, p: p, tenant: ref, tenants: c.tenants, lang: c.lang, ownApp: c.ownApp}, nil
}

// waVoiceQuoted answers a voice command's question with a reply quoting
// it: its words, or a voice note put in words. false when the message
// replies to no question of Taskiem's, or to one already sorted: then it
// is read as any other message.
func (s *Server) waVoiceQuoted(ctx context.Context, c *chat) (bool, error) {
	if c.in.Quoted == "" || c.in.Reply != "" || c.p == nil || c.p.UserID == uuid.Nil || c.tenant.ID == uuid.Nil {
		return false, nil
	}
	var id, tenant uuid.UUID
	var state string
	ids := voiceChatTenants(c)
	err := db.InTenantTx(ctx, s.Store.Pool, ids, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id, tenant_id, state FROM voice_commands WHERE tenant_id = ANY ($1) AND asked_msg = $2 AND user_id = $3 ORDER BY said_at DESC LIMIT 1`,
			ids, c.in.Quoted, c.p.UserID).Scan(&id, &tenant, &state)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if state != "unsorted" && state != "waiting" {
		return false, nil
	}
	if c, err = s.voiceChatIn(ctx, c, tenant); errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	var body []byte
	ctype := "application/json"
	switch {
	case c.in.Media != nil:
		// Answer by voice: its own recording, never a new command.
		data, mime, _, err := s.fetchVoice(ctx, c, voiceMaxBytes)
		if err != nil {
			s.Logger.Warn("voice: fetching an answer", "channel", c.ch.Name(), "err", err)
			return true, c.say(ctx, s, c.t("voice.failed"))
		}
		if body, ctype, err = voiceForm(nil, data, mime); err != nil {
			return true, err
		}
	case strings.TrimSpace(c.in.Text) != "":
		words := strings.TrimSpace(c.in.Text)
		if utf8.RuneCountInString(words) > voiceMaxTranscript {
			words = string([]rune(words)[:voiceMaxTranscript])
		}
		body, _ = json.Marshal(map[string]string{"words": words})
	default:
		return false, nil
	}
	v, err := s.voiceCall(voiceChatCtx(ctx, c), c.p, s.voiceAnswer, id, ctype, body)
	if err != nil {
		return true, s.voiceSayRefused(ctx, c, err)
	}
	return true, s.voiceSay(ctx, c, v)
}

// voiceAskedLast is the question that is the last thing Taskiem said to a
// person in a chat, of their voice commands there: still waiting, asked in
// the last ten minutes. uuid.Nil when something else was said since, or
// the history does not show it.
func (s *Server) voiceAskedLast(ctx context.Context, tenants []uuid.UUID, user uuid.UUID, channel, addr string) (id, tenant uuid.UUID, err error) {
	err = db.InTenantTx(ctx, s.Store.Pool, tenants, func(tx pgx.Tx) error {
		// asked_msg is kept just after its message, in the history, was
		// sent (voiceAsked), which sets updated_at.
		return tx.QueryRow(ctx, `SELECT v.id, v.tenant_id FROM voice_commands v
			WHERE v.tenant_id = ANY ($1) AND v.user_id = $2 AND v.chat_channel = $3 AND v.chat_addr = $4 AND v.asked_msg IS NOT NULL
			  AND v.state IN ('unsorted', 'waiting') AND v.updated_at > now() - $5::interval
			  AND (SELECT max(h.created_at) FROM chat_history h WHERE h.tenant_id = ANY ($1) AND h.user_id = $2 AND h.channel = $3 AND NOT h.inbound)
			      BETWEEN v.updated_at - interval '10 seconds' AND v.updated_at
			ORDER BY v.updated_at DESC LIMIT 1`, tenants, user, channel, addr, voiceRemembers.String()).Scan(&id, &tenant)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, uuid.Nil, nil
	}
	return id, tenant, err
}

// voiceOwnWords are words with something of their own to say to the chat:
// a command, a question, a greeting. Never taken for the answer to one of
// voice's questions unless they quote it.
func (s *Server) voiceOwnWords(ctx context.Context, j voiceJob, ch chatChannel, addr string) bool {
	f := strings.Fields(j.words)
	if len(f) == 0 || len(f) > 7 || strings.ContainsAny(j.words, "@\n") || strings.HasPrefix(j.words, "..") || voiceIsQuestion(j.words) || voiceNoteLead.MatchString(j.words) || voiceChatWord(j.words) {
		return true
	}
	if w := strings.ToLower(strings.Trim(j.words, " .,!")); voiceNoName[w] && !voiceHowOnly.MatchString(j.words) && w != "credit" || w == "cancel" || w == "menu" || w == "start" {
		return true
	}
	kind, _, _, rd := s.voiceKind(ctx, j, ch, addr)
	return kind != "" || rd.ok
}

// waVoiceNext answers a voice command's question with the next thing
// typed, not quoting it: only when that question is the last thing
// Taskiem said in the chat, a few minutes ago at most, and the words fit
// it or are nothing of their own. The next voice note is read so too
// (voiceReplies). false otherwise: read as any other message.
func (s *Server) waVoiceNext(ctx context.Context, c *chat) (bool, error) {
	in := c.in
	words := strings.TrimSpace(in.Text)
	if words == "" || in.Quoted != "" || in.Reply != "" || in.Flow != "" || in.Media != nil || in.Image != nil || in.Document != nil || in.Location != "" || in.Forwarded ||
		c.state != stateIdle || c.data.Direct != nil || c.p == nil || c.p.UserID == uuid.Nil || c.tenant.ID == uuid.Nil || c.ch.Name() != "whatsapp" && c.ch.Name() != "telegram" {
		return false, nil
	}
	id, tenant, err := s.voiceAskedLast(ctx, voiceChatTenants(c), c.p.UserID, c.ch.Name(), c.addr)
	if err != nil || id == uuid.Nil {
		return false, err
	}
	in2, err := s.voiceChatIn(ctx, c, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	c = in2
	j := voiceJob{tenant: tenant, user: c.p.UserID, words: words, saidAt: time.Now(), ownApp: c.wa != nil && c.wa.OwnApp || c.ownApp}
	h, n, err := s.voiceReplyTo(ctx, j, id, c.ch, c.addr)
	if err != nil || n == 0 {
		return false, err
	}
	if n > 1 {
		return true, c.say(ctx, s, "More than one thing waits for an answer, so I can't tell which you mean. Reply to the question itself, or use its buttons.")
	}
	handler, body := s.voiceAnswer, []byte("{}")
	if h.no() {
		handler = s.voiceNothing
	} else {
		body, _ = json.Marshal(map[string]string{"value": h.value, "words": h.said})
	}
	v, err := s.voiceCall(voiceChatCtx(ctx, c), c.p, handler, h.l.id, "application/json", body)
	if err != nil {
		return true, s.voiceSayRefused(ctx, c, err)
	}
	return true, s.voiceSay(ctx, c, v)
}

const (
	voiceGoneWords   = "That one is not here any more. Open Voice in Taskiem to see it."
	voiceSortedWords = "That one is already sorted. Open Voice in Taskiem to see it."
	// A tap on an answer the question no longer has (asked again since).
	voiceChangedWords = "That question changed. Open Voice in Taskiem to see it."
	voiceAnswerHint   = "Reply to this message to answer, in words or a voice note."
)

// voiceSayRefused says why a button or a reply did nothing.
func (s *Server) voiceSayRefused(ctx context.Context, c *chat, err error) error {
	var ce *voiceCallError
	if !errors.As(err, &ce) || ce.status >= 500 {
		return err
	}
	switch ce.status {
	case http.StatusNotFound:
		return c.say(ctx, s, voiceGoneWords)
	case http.StatusConflict:
		if strings.HasPrefix(ce.msg, "it ") {
			return c.say(ctx, s, voiceSortedWords) // voiceIsNow
		}
	}
	return c.say(ctx, s, upperFirst(ce.msg))
}

// voiceSay says what a command came to in c's chat; a question remembers
// the message that asked it, for a reply to answer.
func (s *Server) voiceSay(ctx context.Context, c *chat, v VoiceCommand) error {
	text, buttons, asks := s.voiceChatWords(v)
	msg, err := c.ch.Send(ctx, c.addr, whatsapp.Message{Text: c.ch.Prefix(c.tenant.Name) + text, Buttons: buttons})
	if err != nil || !asks || msg == "" {
		return err
	}
	return s.voiceAsked(ctx, c.tenant.ID, v.ID, msg)
}

func (s *Server) voiceAsked(ctx context.Context, tenant, id uuid.UUID, msg string) error {
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE voice_commands SET asked_msg = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, id, msg)
		return err
	})
}

// voiceFromChat is the chat a command came from, and its business's name;
// ok false when it came from none.
func (s *Server) voiceFromChat(ctx context.Context, tenant, id uuid.UUID) (ch chatChannel, addr, tname string, ok bool) {
	var channel, a, name *string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT v.chat_channel, v.chat_addr, t.name FROM voice_commands v JOIN tenants t ON t.id = v.tenant_id WHERE v.tenant_id = $1 AND v.id = $2`,
			tenant, id).Scan(&channel, &a, &name)
	})
	if err != nil || channel == nil || a == nil {
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			s.Logger.Warn("voice: finding its chat", "err", err)
		}
		return nil, "", "", false
	}
	ch, err = s.chatChannelFor(ctx, *channel, tenant)
	if err != nil {
		s.Logger.Warn("voice: its chat", "err", err)
		return nil, "", "", false
	}
	if name != nil {
		tname = *name
	}
	return ch, *a, tname, true
}

// voiceTellChat says, in the chat a command came from, what it came to
// once read (called as its reading ends).
func (s *Server) voiceTellChat(ctx context.Context, tenant, id uuid.UUID) {
	ctx = context.WithoutCancel(ctx)
	ch, addr, tname, ok := s.voiceFromChat(ctx, tenant, id)
	if !ok {
		return
	}
	v, err := s.voiceLoad(ctx, tenant, id)
	if err != nil {
		s.Logger.Warn("voice: reading what it came to", "err", err)
		return
	}
	s.voiceTellOne(ctx, ch, tenant, addr, tname, v)
}

func (s *Server) voiceTellOne(ctx context.Context, ch chatChannel, tenant uuid.UUID, addr, tname string, v VoiceCommand) {
	text, buttons, asks := s.voiceChatWords(v)
	msg, err := s.voiceTellSend(ctx, ch, tenant, addr, tname, v, whatsapp.Message{Text: ch.Prefix(tname) + text, Buttons: buttons, Tenant: tenant})
	if err != nil {
		return
	}
	if asks && msg != "" {
		if err := s.voiceAsked(ctx, tenant, v.ID, msg); err != nil {
			s.Logger.Warn("voice: keeping the question's message", "err", err)
		}
	}
}

// voiceTellSend says m in the chat; outside WhatsApp's 24 hours, an alert
// (template) says what it came to and to open Voice. When neither can be
// sent, the command is marked untold and the bell says it instead.
func (s *Server) voiceTellSend(ctx context.Context, ch chatChannel, tenant uuid.UUID, addr, tname string, v VoiceCommand, m whatsapp.Message) (string, error) {
	tpl := whatsapp.TplAlert
	title := "Your voice note: " + voiceClip(oneLine(voiceOr(v.Line, voiceStateWord(v.State))), 120)
	if v.Parts > 1 && v.Part == 1 {
		title = fmt.Sprintf("Your voice note: %d things", v.Parts)
	}
	m.Template, m.Vars = &tpl, map[string]string{"tenant": tname, "title": whatsapp.SafeText(title), "link": strings.TrimRight(s.PublicURL, "/") + "/voice"}
	msg, err := ch.Send(ctx, addr, m)
	if err == nil {
		return msg, nil
	}
	s.Logger.Warn("voice: saying what it came to", "channel", ch.Name(), "command", v.ID, "err", err)
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE voice_commands SET untold_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, v.ID); err != nil {
			return err
		}
		return notices.AddTx(ctx, tx, tenant, []uuid.UUID{v.By.ID}, notices.Notice{Kind: "voice_untold",
			Title: "Your voice note was read, but the chat couldn't be told", Body: "Open Voice to see what it came to",
			Link: "/voice?tab=all", Group: "voice_untold"})
	}); err != nil {
		s.Logger.Error("voice: marking it untold", "command", v.ID, "err", err)
	}
	return "", err
}

// voiceOr is a, or b when a is empty.
func voiceOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// voiceTellParts says what the things said in one voice note came to, in
// one message (§27, V3): a line each, numbered as said, with each one's
// Undo, Send or Nothing to do in its list. A thing that asks something is
// asked in its own message after, for a reply to answer it.
func (s *Server) voiceTellParts(ctx context.Context, tenant, first uuid.UUID) {
	ctx = context.WithoutCancel(ctx)
	ch, addr, tname, ok := s.voiceFromChat(ctx, tenant, first)
	if !ok {
		return
	}
	var ids []uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id FROM voice_commands WHERE tenant_id = $1 AND (id = $2 OR part_of = $2) ORDER BY part, said_at`, tenant, first)
		if err != nil {
			return err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	if err != nil {
		s.Logger.Warn("voice: the things said", "err", err)
		return
	}
	var parts []VoiceCommand
	for _, id := range ids {
		v, err := s.voiceLoad(ctx, tenant, id)
		if err != nil {
			s.Logger.Warn("voice: reading what it came to", "err", err)
			return
		}
		parts = append(parts, v)
	}
	if len(parts) == 1 {
		s.voiceTellOne(ctx, ch, tenant, addr, tname, parts[0])
		return
	}
	prefix := ch.Prefix(tname)
	text, list, asking := s.voicePartsWords(parts, voiceBodyMax-utf8.RuneCountInString(prefix))
	if _, err := s.voiceTellSend(ctx, ch, tenant, addr, tname, parts[0], whatsapp.Message{Text: prefix + text, List: list, Tenant: tenant}); err != nil {
		return
	}
	for _, v := range asking {
		s.voiceTellOne(ctx, ch, tenant, addr, tname, v)
	}
}

// voiceBodyMax is the most a WhatsApp message with a list says (its body),
// and voiceListMax the rows its list holds.
const (
	voiceBodyMax = 1024
	voiceListMax = 10
)

// voicePartsWords is the one message for several things said, of most
// runes: its lines, its list of what can be done with each, and those
// that ask something. Each line is clipped alike to fit, its number and a
// payment's link kept whole; a thing's Send and Don't send are both in the
// list or neither, and what is not is said to be in Voice.
func (s *Server) voicePartsWords(parts []VoiceCommand, most int) (string, *whatsapp.List, []VoiceCommand) {
	head := fmt.Sprintf("%d things in your voice note:\n", len(parts))
	type line struct{ num, text, link string }
	var lines []line
	var rows []whatsapp.ListRow
	var asking []VoiceCommand
	rest := false
	for i, v := range parts {
		n := i + 1
		var group []whatsapp.ListRow
		row := func(what, title string) {
			group = append(group, whatsapp.ListRow{ID: voiceButtonPrefix + what + ":" + v.ID.String(), Title: voiceClip(fmt.Sprintf("%s %d", title, n), 24),
				Description: voiceClip(v.Line, 72)})
		}
		l := line{num: fmt.Sprintf("\n%d. ", n), text: v.Line}
		switch v.State {
		case "recorded":
			if v.CanUndo {
				row("u", "Undo")
			}
		case "held":
			row("s", "Send")
			row("n", "Don't send")
		case "ready_to_pay":
			// Not left out to fit: with many things said, said on its page.
			if notes := voicePayChatNotes(v); len(parts) <= 4 && len(notes) > 0 {
				l.link = " " + strings.Join(notes, " ")
			}
			if v.MadeID != nil {
				l.link += " Pay it in Taskiem: " + s.PublicURL + "/payments/" + v.MadeID.String()
			}
			row("x", "Nothing to do")
		case "unsorted", "waiting":
			asking = append(asking, v)
			l.text = "“" + voiceClip(v.Words, 120) + "”: asked below"
		case "nothing":
			l.text = "Kept, nothing to do: “" + voiceClip(v.Words, 120) + "”"
		case "needs_photo":
			l.text = voiceOr(v.Question, v.Reason)
		}
		if strings.TrimSpace(l.text) == "" {
			l.text = voiceStateWord(v.State)
		}
		l.text = strings.TrimSpace(l.text)
		lines = append(lines, l)
		// A list holds ten rows; the rest are in Voice in Taskiem.
		if len(rows)+len(group) > voiceListMax {
			rest = rest || len(group) > 0
			continue
		}
		rows = append(rows, group...)
	}
	trailer := ""
	if rest {
		trailer = "\n\nUndo or send the rest in Voice in Taskiem."
	}
	// What the numbers, links and the rest take; what is left is shared.
	fixed := utf8.RuneCountInString(head) + utf8.RuneCountInString(trailer)
	total := fixed
	for _, l := range lines {
		fixed += utf8.RuneCountInString(l.num) + utf8.RuneCountInString(l.link)
		total += utf8.RuneCountInString(l.num) + utf8.RuneCountInString(l.text) + utf8.RuneCountInString(l.link)
	}
	each := 0
	if total > most && len(lines) > 0 {
		each = max(8, (most-fixed)/len(lines))
	}
	var b strings.Builder
	b.WriteString(head)
	for _, l := range lines {
		text := l.text
		if each > 0 {
			text = voiceClip(text, each)
		}
		b.WriteString(l.num + text + l.link)
	}
	b.WriteString(trailer)
	if len(rows) == 0 {
		return b.String(), nil, asking
	}
	return b.String(), &whatsapp.List{Button: "Undo or send", Sections: []whatsapp.ListSection{{Title: "In this voice note", Rows: rows}}}, asking
}

// voiceLoad is one command of a tenant's, as the app shows it to who said
// it (what they may do with it, with their rights now).
func (s *Server) voiceLoad(ctx context.Context, tenant, id uuid.UUID) (VoiceCommand, error) {
	var out VoiceCommand
	var ownApp bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		v, words, err := scanVoice(tx.QueryRow(ctx, `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id WHERE v.tenant_id = $1 AND v.id = $2`, tenant, id))
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT own_app FROM voice_commands WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&ownApp); err != nil {
			return err
		}
		if err := s.openVoice(ctx, tx, tenant, &v, words); err != nil {
			return err
		}
		one := []VoiceCommand{v}
		if err := s.voiceWithUndo(ctx, tx, tenant, one); err != nil {
			return err
		}
		if err := voicePayWarnTx(ctx, tx, tenant, &one[0]); err != nil {
			return err
		}
		out = one[0]
		return nil
	})
	if err != nil {
		return out, err
	}
	one := []VoiceCommand{out}
	if p, err := s.voicePrincipal(ctx, voiceJob{tenant: tenant, user: out.By.ID, ownApp: ownApp}); err == nil {
		voiceMayFor(p, one)
	} else {
		one[0].CanSort, one[0].CanUndo = false, false
	}
	return one[0], nil
}

// voiceChatWords is what a command came to, as a chat message: its words,
// its buttons, and whether it asks something a reply answers.
func (s *Server) voiceChatWords(v VoiceCommand) (string, []whatsapp.Button, bool) {
	text, buttons, asks := s.voiceChatWordsOf(v)
	// One of several things said in one voice note (§27): which.
	if v.Parts > 1 {
		text = fmt.Sprintf("%d of %d: %s", v.Part, v.Parts, text)
	}
	return text, buttons, asks
}

func (s *Server) voiceChatWordsOf(v VoiceCommand) (string, []whatsapp.Button, bool) {
	id := v.ID.String()
	b := func(what, title string) whatsapp.Button {
		return whatsapp.Button{ID: voiceButtonPrefix + what + ":" + id, Title: voiceClip(title, 20)}
	}
	said := ""
	if v.Words != "" {
		said = "“" + voiceClip(v.Words, 200) + "”"
	}
	switch v.State {
	case "recorded":
		if v.CanUndo {
			return voiceOr(v.Line, "Recorded"), []whatsapp.Button{b("u", "Undo")}, false
		}
		if v.Wrong {
			// A rider's step: no Undo, the business is told instead.
			return voiceOr(v.Line, "Recorded"), []whatsapp.Button{b("w", "Wrong one?")}, false
		}
		return voiceOr(v.Line, "Recorded"), nil, false
	case "note", "answered", "undone", "sent":
		return voiceOr(v.Line, voiceStateWord(v.State)) + s.voicePageLink(v), nil, false
	case "nothing":
		return strings.TrimSpace("Kept, nothing to do: " + said), nil, false
	case "dont_send":
		return "Not sent. It is kept in Taskiem.", nil, false
	case "held":
		// Whom to, how many and how much, then the question ("Send this?").
		text := strings.TrimSpace(voiceReplyYes.ReplaceAllString(v.Line, "") + "\n" + v.Question)
		return voiceOr(text, "Send it?"), []whatsapp.Button{b("s", "Send"), b("n", "Don't send")}, false
	case "ready_to_pay":
		text := strings.Join(append([]string{voiceOr(v.Question, voiceOr(v.Line, "Ready to pay"))}, voicePayChatNotes(v)...), "\n")
		if v.MadeID != nil {
			text += "\nPay it in Taskiem: " + s.PublicURL + "/payments/" + v.MadeID.String()
		}
		return text, []whatsapp.Button{b("x", "Nothing to do")}, false
	case "needs_photo":
		// A rider's delivered waits for its photo: taken in Taskiem.
		return voiceOr(v.Question, v.Reason), nil, false
	case "unsorted", "waiting":
		text := voiceOr(v.Question, voiceOr(v.Reason, "I didn't catch that one."))
		if said != "" {
			text = said + "\n" + text
		}
		var buttons []whatsapp.Button
		var more []string
		for i, ch := range v.Choices {
			if i >= 2 {
				// Three buttons at most: the rest are named, to answer with.
				if ch.Value != voiceContinue && ch.Value != "neither" {
					more = append(more, ch.Label)
				}
				continue
			}
			buttons = append(buttons, whatsapp.Button{ID: fmt.Sprintf("%sa:%s:%d:%s", voiceButtonPrefix, id, i, voicePin(ch.Value)), Title: voiceButtonTitle(ch.Label)})
		}
		buttons = append(buttons, b("k", "Just keep it"))
		if len(more) > 0 {
			text += "\nOr answer: " + strings.Join(more, " · ")
		}
		return text + "\n\n" + voiceAnswerHint, buttons, true
	}
	return voiceOr(v.Line, voiceStateWord(v.State)), nil, false
}

// voicePageLink is the page an answer opens ("open Voice"), as a link: a
// chat has no page to show beside it. "" when it opens none, or gives one.
func (s *Server) voicePageLink(v VoiceCommand) string {
	if v.State != "answered" || v.Answer == nil || v.Answer.See != "page" || strings.Contains(v.Line, s.PublicURL) {
		return ""
	}
	q, err := url.ParseQuery(v.Answer.SeeQuery)
	if path := q.Get("path"); err == nil && strings.HasPrefix(path, "/") {
		return "\n" + s.PublicURL + path
	}
	return ""
}

// voiceReplyYes is how the typed chat asks for its Yes; voice has buttons.
var voiceReplyYes = regexp.MustCompile(`(?i)[\s·]*\bReply \W*yes\b.*$`)

func voiceStateWord(state string) string {
	switch state {
	case "note":
		return "Kept as a note"
	case "undone":
		return "Undone"
	case "sent":
		return "Sent"
	case "answered":
		return "Answered"
	}
	return "Kept"
}

// voiceParens is a part of a choice's label in brackets: "(5 at ₦2,500)".
var voiceParens = regexp.MustCompile(`\s*\([^)]*\)`)

// voiceButtonTitle is a choice's label as a button's title (20 at most),
// never with a figure cut: what is in brackets goes first, then the words
// without a figure, from the end. One with no figure is clipped.
func voiceButtonTitle(label string) string {
	const most = 20
	figure := func(w string) bool { return strings.ContainsAny(w, "0123456789₦") }
	if utf8.RuneCountInString(label) <= most || !figure(label) {
		return voiceClip(label, most)
	}
	if short := strings.TrimSpace(voiceParens.ReplaceAllString(label, "")); short != "" {
		label = short
	}
	words := strings.Fields(label)
	for utf8.RuneCountInString(strings.Join(words, " ")) > most {
		i := len(words) - 1
		for i >= 0 && figure(words[i]) {
			i--
		}
		if i < 0 {
			break
		}
		words = slices.Delete(words, i, i+1)
	}
	return voiceClip(strings.Join(words, " "), most)
}

func voiceClip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// voiceForm is a recording as a multipart form, with its fields.
func voiceForm(fields map[string]string, data []byte, mime string) ([]byte, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			return nil, "", err
		}
	}
	h := make(map[string][]string)
	h["Content-Disposition"] = []string{`form-data; name="file"; filename="voice"`}
	h["Content-Type"] = []string{mime}
	w, err := mw.CreatePart(h)
	if err != nil {
		return nil, "", err
	}
	if _, err := w.Write(data); err != nil {
		return nil, "", err
	}
	if err := mw.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), mw.FormDataContentType(), nil
}

// voiceCallError is a voice handler's refusal: its status and words.
type voiceCallError struct {
	status int
	msg    string
}

func (e *voiceCallError) Error() string { return fmt.Sprintf("voice: %d %s", e.status, e.msg) }

// voiceRecorder keeps what a handler answered.
type voiceRecorder struct {
	h      http.Header
	status int
	body   bytes.Buffer
}

func (r *voiceRecorder) Header() http.Header { return r.h }

func (r *voiceRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(b)
}

func (r *voiceRecorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
}

// voiceCall runs one of the voice handlers as p, as the app's request to
// it would: the same checks, the same rights, the same answer.
func (s *Server) voiceCall(ctx context.Context, p *Principal, h http.HandlerFunc, id uuid.UUID, ctype string, body []byte) (VoiceCommand, error) {
	rctx := chi.NewRouteContext()
	if id != uuid.Nil {
		rctx.URLParams.Add("id", id.String())
	}
	ctx = context.WithValue(context.WithValue(ctx, ctxKey{}, p), chi.RouteCtxKey, rctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/voice/commands", bytes.NewReader(body))
	if err != nil {
		return VoiceCommand{}, err
	}
	req.Header.Set("Content-Type", ctype)
	rec := &voiceRecorder{h: http.Header{}}
	h(rec, req)
	if rec.status == 0 {
		rec.status = http.StatusOK
	}
	if rec.status >= 300 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(rec.body.Bytes(), &e)
		return VoiceCommand{}, &voiceCallError{status: rec.status, msg: e.Error}
	}
	var v VoiceCommand
	err = json.Unmarshal(rec.body.Bytes(), &v)
	return v, err
}

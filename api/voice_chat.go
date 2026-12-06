package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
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
// and for an answer vc:a:<id>:<choice> (the choice's place, so the id
// stays within Telegram's 64 bytes).
const voiceButtonPrefix = "vc:"

// voiceChatKey carries, on a request voiceCall makes, the chat a voice
// note came from: never set by a request from outside.
type voiceChatKey struct{}

type voiceChatFrom struct{ channel, addr string }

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
	if on, err := s.voiceChatOn(ctx, c); err != nil || !on {
		return false, err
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
	from := context.WithValue(ctx, voiceChatKey{}, voiceChatFrom{channel: c.ch.Name(), addr: c.addr})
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
// Send, Don't send, Nothing to do or Undo.
func (s *Server) waVoicePress(ctx context.Context, c *chat, reply string) error {
	parts := strings.Split(strings.TrimPrefix(reply, voiceButtonPrefix), ":")
	if len(parts) < 2 || c.p == nil {
		return c.say(ctx, s, voiceGoneWords)
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return c.say(ctx, s, voiceGoneWords)
	}
	var h http.HandlerFunc
	body := []byte("{}")
	switch parts[0] {
	case "a":
		if len(parts) != 3 {
			return c.say(ctx, s, voiceGoneWords)
		}
		i, err := strconv.Atoi(parts[2])
		if err != nil {
			return c.say(ctx, s, voiceGoneWords)
		}
		v, err := s.voiceLoad(ctx, c.tenant.ID, id)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (i < 0 || i >= len(v.Choices)) {
			return c.say(ctx, s, voiceGoneWords)
		}
		if err != nil {
			return err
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
	default:
		return c.say(ctx, s, voiceGoneWords)
	}
	v, err := s.voiceCall(ctx, c.p, h, id, "application/json", body)
	if err != nil {
		return s.voiceSayRefused(ctx, c, err)
	}
	return s.voiceSay(ctx, c, v)
}

// waVoiceQuoted answers a voice command's question with a reply quoting
// it: its words, or a voice note put in words. false when the message
// replies to no question of Taskiem's.
func (s *Server) waVoiceQuoted(ctx context.Context, c *chat) (bool, error) {
	if c.in.Quoted == "" || c.in.Reply != "" || c.p == nil || c.p.UserID == uuid.Nil || c.tenant.ID == uuid.Nil {
		return false, nil
	}
	var id uuid.UUID
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM voice_commands WHERE tenant_id = $1 AND asked_msg = $2 AND user_id = $3 ORDER BY said_at DESC LIMIT 1`,
			c.tenant.ID, c.in.Quoted, c.p.UserID).Scan(&id)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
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
	v, err := s.voiceCall(ctx, c.p, s.voiceAnswer, id, ctype, body)
	if err != nil {
		return true, s.voiceSayRefused(ctx, c, err)
	}
	return true, s.voiceSay(ctx, c, v)
}

const (
	voiceGoneWords   = "That one is not here any more. Open Voice in Taskiem to see it."
	voiceSortedWords = "That one is already sorted. Open Voice in Taskiem to see it."
	voiceAnswerHint  = "Reply to this message to answer, in words or a voice note."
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
		return c.say(ctx, s, voiceSortedWords)
	}
	return c.say(ctx, s, ce.msg)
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
		_, err := tx.Exec(ctx, `UPDATE voice_commands SET asked_msg = $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, msg)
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
	msg, err := ch.Send(ctx, addr, whatsapp.Message{Text: ch.Prefix(tname) + text, Buttons: buttons, Tenant: tenant})
	if err != nil {
		s.Logger.Warn("voice: saying what it came to", "channel", ch.Name(), "err", err)
		return
	}
	if asks && msg != "" {
		if err := s.voiceAsked(ctx, tenant, v.ID, msg); err != nil {
			s.Logger.Warn("voice: keeping the question's message", "err", err)
		}
	}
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
	text, list, asking := s.voicePartsWords(parts)
	if _, err := ch.Send(ctx, addr, whatsapp.Message{Text: ch.Prefix(tname) + text, List: list, Tenant: tenant}); err != nil {
		s.Logger.Warn("voice: saying what it came to", "channel", ch.Name(), "err", err)
		return
	}
	for _, v := range asking {
		s.voiceTellOne(ctx, ch, tenant, addr, tname, v)
	}
}

// voicePartsWords is the one message for several things said: its lines,
// its list of what can be done with each, and those that ask something.
func (s *Server) voicePartsWords(parts []VoiceCommand) (string, *whatsapp.List, []VoiceCommand) {
	var b strings.Builder
	fmt.Fprintf(&b, "%d things in your voice note:\n", len(parts))
	var rows []whatsapp.ListRow
	var asking []VoiceCommand
	for i, v := range parts {
		n := i + 1
		row := func(what, title string) {
			rows = append(rows, whatsapp.ListRow{ID: voiceButtonPrefix + what + ":" + v.ID.String(), Title: voiceClip(fmt.Sprintf("%s %d", title, n), 24),
				Description: voiceClip(v.Line, 72)})
		}
		line := v.Line
		switch v.State {
		case "recorded":
			if v.CanUndo {
				row("u", "Undo")
			}
		case "held":
			row("s", "Send")
			row("n", "Don't send")
		case "ready_to_pay":
			if v.MadeID != nil {
				line += " Pay it in Taskiem: " + s.PublicURL + "/payments/" + v.MadeID.String()
			}
			row("x", "Nothing to do")
		case "unsorted", "waiting":
			asking = append(asking, v)
			line = "“" + voiceClip(v.Words, 120) + "”: asked below"
		case "nothing":
			line = "Kept, nothing to do: “" + voiceClip(v.Words, 120) + "”"
		}
		if strings.TrimSpace(line) == "" {
			line = voiceStateWord(v.State)
		}
		fmt.Fprintf(&b, "\n%d. %s", n, strings.TrimSpace(line))
	}
	if len(rows) == 0 {
		return b.String(), nil, asking
	}
	// A list holds ten rows; the rest are in Voice in Taskiem.
	if len(rows) > 10 {
		rows = rows[:10]
		b.WriteString("\n\nThe rest can be undone in Voice in Taskiem.")
	}
	return b.String(), &whatsapp.List{Button: "Undo or send", Sections: []whatsapp.ListSection{{Title: "In this voice note", Rows: rows}}}, asking
}

// voiceLoad is one command of a tenant's, as the app shows it.
func (s *Server) voiceLoad(ctx context.Context, tenant, id uuid.UUID) (VoiceCommand, error) {
	var out VoiceCommand
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		v, words, err := scanVoice(tx.QueryRow(ctx, `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id WHERE v.tenant_id = $1 AND v.id = $2`, tenant, id))
		if err != nil {
			return err
		}
		if err := s.openVoice(ctx, tx, tenant, &v, words); err != nil {
			return err
		}
		one := []VoiceCommand{v}
		if err := s.voiceWithUndo(ctx, tx, tenant, one); err != nil {
			return err
		}
		out = one[0]
		return nil
	})
	return out, err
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
	or := func(a, b string) string {
		if a != "" {
			return a
		}
		return b
	}
	switch v.State {
	case "recorded":
		if v.CanUndo {
			return or(v.Line, "Recorded"), []whatsapp.Button{b("u", "Undo")}, false
		}
		return or(v.Line, "Recorded"), nil, false
	case "note", "answered", "undone", "sent":
		return or(v.Line, voiceStateWord(v.State)), nil, false
	case "nothing":
		return strings.TrimSpace("Kept, nothing to do: " + said), nil, false
	case "dont_send":
		return "Not sent. It is kept in Taskiem.", nil, false
	case "held":
		return or(v.Question, or(v.Line, "Send it?")), []whatsapp.Button{b("s", "Send"), b("n", "Don't send")}, false
	case "ready_to_pay":
		text := or(v.Question, or(v.Line, "Ready to pay"))
		if v.MadeID != nil {
			text += "\nPay it in Taskiem: " + s.PublicURL + "/payments/" + v.MadeID.String()
		}
		return text, []whatsapp.Button{b("x", "Nothing to do")}, false
	case "unsorted", "waiting":
		text := or(v.Question, or(v.Reason, "I didn't catch that one."))
		if said != "" {
			text = said + "\n" + text
		}
		var buttons []whatsapp.Button
		for i, ch := range v.Choices {
			if i == 2 {
				break
			}
			buttons = append(buttons, whatsapp.Button{ID: fmt.Sprintf("%sa:%s:%d", voiceButtonPrefix, id, i), Title: voiceClip(ch.Label, 20)})
		}
		buttons = append(buttons, b("k", "Just keep it"))
		return text + "\n\n" + voiceAnswerHint, buttons, true
	}
	return or(v.Line, voiceStateWord(v.State)), nil, false
}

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

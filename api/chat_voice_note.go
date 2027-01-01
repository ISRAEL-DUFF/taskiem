package api

// A voice note in the Taskiem chat (decided with the founder on 10
// December 2026). The person's voice note, sent in the Taskiem chat on the
// web or in the app, keeps its recording as a voice command keeps its own
// (voice_commands.go): in the business's own private storage, for the
// business's keeping time for voice recordings (Settings › Voice, 30, 90
// or 365 days), then deleted by the sweep; "Delete the recording" deletes
// it sooner. Only the person who sent it plays it or deletes it: the
// Taskiem chat is theirs alone. Once it is gone the note still says how
// long it was, and that the recording is no longer kept.
//
// Taskiem's reply to it carries what was heard as a part of its own
// (heard, sealed as the words are), drawn as a quote at the top of the
// reply with the beta line under the answer, rather than in its words.
// WhatsApp and Telegram keep their words as before ("Voice notes are in
// beta, so please check this. I heard: …").

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// TaskiemVoice is the person's voice note's recording as kept now.
type TaskiemVoice struct {
	// Seconds is how long it is, kept after the recording goes.
	Seconds int `json:"seconds"`
	// Playable: the recording is still kept, to play and to delete.
	Playable bool `json:"playable"`
}

// TaskiemHeard is what was heard in a voice note, on Taskiem's reply.
type TaskiemHeard struct {
	// Words: what was heard (masked, at most 300 characters).
	Words string `json:"words"`
	// Note: the line drawn under the answer ("Voice notes are in beta, so
	// please check this."); empty when the reply is that line alone.
	Note string `json:"note,omitempty"`
}

// heardWait holds what a voice note said until the reply that begins with
// its note is sent: that reply takes it, its words without the note.
type heardWait struct {
	mu    sync.Mutex
	heard *TaskiemHeard
}

func (w *heardWait) wait(h TaskiemHeard) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.heard = &h
}

// take gives what was heard when m is the reply that carries the note: the
// note and what follows it (the note taken out of its words), or the note
// alone (its words kept, the quote without the note under them).
func (w *heardWait) take(m *whatsapp.Message) *TaskiemHeard {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.heard == nil || w.heard.Note == "" {
		return nil
	}
	h := *w.heard
	text := strings.TrimSpace(m.Text)
	switch {
	case text == h.Note:
		h.Note = ""
	case strings.HasPrefix(text, h.Note+"\n\n"):
		m.Text = strings.TrimSpace(strings.TrimPrefix(text, h.Note+"\n\n"))
	default:
		return nil
	}
	w.heard = nil
	return &h
}

// hearOnWeb is the note a voice note's reply begins with, in the Taskiem
// chat on the web and in the app: the beta line (and the language it was
// read in, when found), with what was heard waiting for the reply to take.
// false elsewhere: WhatsApp and Telegram keep their words.
func (s *Server) hearOnWeb(c *chat, words, detected string) (string, bool) {
	w, ok := c.ch.(*webChannel)
	if !ok {
		return "", false
	}
	note := c.t("voice.beta")
	if detected != "" {
		note += "\n" + detected
	}
	w.heard.wait(TaskiemHeard{Words: pii.Redact(words), Note: note})
	return note, true
}

// keepHeard keeps what was heard beside a reply, sealed as its words are.
func (s *Server) keepHeard(ctx context.Context, tenant, user, id uuid.UUID, h TaskiemHeard) {
	raw, err := json.Marshal(h)
	if err != nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		env, err := s.sealMemberText(ctx, tx, tenant, user, string(raw))
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE chat_history SET heard = $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, env)
		return err
	})
	if err != nil {
		s.Logger.Warn("chat history: what was heard not kept", "tenant", tenant, "err", err)
	}
}

// openHeard opens what was heard on a reply; nil when there is none, or
// when it cannot be read (erased).
func (s *Server) openHeard(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env map[string]any) *TaskiemHeard {
	if env == nil {
		return nil
	}
	v, err := openText(ctx, s.Store.PII, tx, tenant, env)
	if err != nil {
		return nil
	}
	raw, _ := v.(string)
	var h TaskiemHeard
	if json.Unmarshal([]byte(raw), &h) != nil || strings.TrimSpace(h.Words) == "" {
		return nil
	}
	return &h
}

// voiceOfRow is a voice note's recording as a row keeps it: none when it
// was never kept.
func voiceOfRow(kind string, kept bool, seconds *int) *TaskiemVoice {
	if kind != "voice" || seconds == nil {
		return nil
	}
	return &TaskiemVoice{Seconds: *seconds, Playable: kept}
}

// setVoice says, on a message already collected, how its recording is kept.
func (l *webLive) setVoice(id uuid.UUID, v *TaskiemVoice) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.msgs {
		if l.msgs[i].ID == id {
			l.msgs[i].Voice = v
		}
	}
}

// keepChatVoice keeps a voice note's recording, sent in the Taskiem chat
// on the web or in the app, on its row of the history: measured and held
// to the allowance (waVoice, before it is kept), stored
// in the business's own private storage, until the
// business's keeping time for voice recordings. Anything that goes wrong is
// logged: the note is still read.
func (s *Server) keepChatVoice(ctx context.Context, c *chat, data []byte, dur time.Duration) {
	if c.ch == nil || c.ch.Name() != "web" || c.heardID == uuid.Nil || c.p == nil || s.Media == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	switch err := s.Media.ScanChatFile(ctx, data); {
	case err == nil, errors.Is(err, media.ErrNoScanner):
	default:
		s.Logger.Warn("chat: a voice note's recording not kept", "check", err)
		return
	}
	stored, err := s.Media.PutChatFile(ctx, c.tenant.ID, data)
	if err != nil {
		s.Logger.Warn("chat: a voice note's recording not stored", "err", err)
		return
	}
	seconds := max(1, int((dur+time.Second-1)/time.Second))
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		set, err := voiceSettingsTx(ctx, tx, c.tenant.ID)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE chat_history SET voice_path = $4, voice_type = $5, voice_seconds = $6, voice_until = now() + make_interval(days => $7)
			WHERE tenant_id = $1 AND id = $2 AND user_id = $3 AND inbound AND kind = 'voice'`,
			c.tenant.ID, c.heardID, c.p.UserID, stored.Path, stored.Type, seconds, set.KeepDays)
		if err == nil && tag.RowsAffected() == 0 {
			err = errors.New("no voice note to keep it on")
		}
		return err
	})
	if err != nil {
		s.Logger.Warn("chat: a voice note's recording not kept", "err", err)
		if derr := s.Media.Delete(ctx, c.tenant.ID, media.PrivateBucket, []string{stored.Path}); derr != nil {
			s.Logger.Warn("chat: deleting a recording not kept", "err", derr)
		}
		return
	}
	if live := liveOf(ctx); live != nil {
		live.setVoice(c.heardID, &TaskiemVoice{Seconds: seconds, Playable: true})
	}
}

// chatVoiceNote keeps a voice note in a business's Taskiem chat that asks to
// be kept ("note the plate supplier comes on Saturday") as a note, as the
// microphone keeps the same words: a command of its own, read as the
// person's, its seconds counted by the chat already. false when the words
// ask no such thing, or voice is off for the business.
func (s *Server) chatVoiceNote(ctx context.Context, c *chat, words string) (string, bool, error) {
	if c.ch == nil || c.ch.Name() != "web" || c.p == nil || c.p.UserID == uuid.Nil || c.tenant.Kind == "personal" ||
		!voiceNoteLead.MatchString(words) || voiceNoteBare.MatchString(words) || strings.Contains(words, voicePinHidden) {
		return "", false, nil
	}
	j := voiceJob{id: uuid.Must(uuid.NewV7()), tenant: c.tenant.ID, user: c.p.UserID, saidAt: time.Now(), words: words, state: "heard", claim: uuid.New(), ownApp: c.ownApp}
	on := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		set, err := voiceSettingsTx(ctx, tx, j.tenant)
		if on = set.On; err != nil || !on {
			return err
		}
		sealed, err := s.Store.PII.SealTx(ctx, tx, j.tenant, "other", words)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, state, claimed_at, words, claim, own_app)
			VALUES ($1, $2, $3, 'web', 'chat', $4, 'heard', now(), $5, $6, $7)`, j.id, j.tenant, j.user, j.saidAt, sealed, j.claim, j.ownApp)
		return err
	})
	if err != nil || !on {
		return "", false, err
	}
	s.voiceReadWords(ctx, j)
	v, err := s.voiceLoad(ctx, j.tenant, j.id)
	if err != nil {
		return "", false, err
	}
	line := voiceOr(v.Line, "Kept as a note")
	if v.State == "note" {
		line += "\nIt is in Voice, under Notes."
	}
	return line, true, nil
}

// dropChatVoice deletes the recording just kept on a voice note, with a PIN
// or a code said in it; the note stays, saying how long it was.
func (s *Server) dropChatVoice(ctx context.Context, c *chat) {
	if c.ch == nil || c.ch.Name() != "web" || c.heardID == uuid.Nil || c.p == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	var path *string
	var seconds *int
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT voice_path, voice_seconds FROM chat_history WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, c.tenant.ID, c.heardID).Scan(&path, &seconds); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE chat_history SET voice_path = NULL, voice_type = NULL, voice_until = NULL WHERE tenant_id = $1 AND id = $2`, c.tenant.ID, c.heardID)
		return err
	})
	if err == nil && path != nil && s.Media != nil {
		err = s.Media.Delete(ctx, c.tenant.ID, media.PrivateBucket, []string{*path})
	}
	if err != nil {
		s.Logger.Warn("chat: deleting a voice note with a code said in it", "err", err)
		return
	}
	if live := liveOf(ctx); live != nil && seconds != nil {
		live.setVoice(c.heardID, &TaskiemVoice{Seconds: *seconds})
	}
}

// taskiemRecording is GET /v1/taskiem-chat/{id}/recording: the person's
// own voice note's recording, to play; 410 once it is no longer kept.
func (s *Server) taskiemRecording(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || p.UserID == uuid.Nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var path *string
	err = s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT voice_path FROM chat_history
			WHERE tenant_id = $1 AND id = $2 AND user_id = $3 AND inbound AND kind = 'voice' AND expires_at > now()`, p.TenantID, id, p.UserID).Scan(&path)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if path == nil || s.Media == nil {
		s.fail(w, r, fmt.Errorf("%w: the recording is no longer kept", errGone))
		return
	}
	data, ctype, err := s.Media.GetFile(r.Context(), p.TenantID, *path)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

// taskiemForgetRecording is DELETE /v1/taskiem-chat/{id}/recording: the
// person deletes their own voice note's recording; the note stays, saying
// how long it was.
func (s *Server) taskiemForgetRecording(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || p.UserID == uuid.Nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var path *string
	err = s.tx(r, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `SELECT voice_path FROM chat_history
			WHERE tenant_id = $1 AND id = $2 AND user_id = $3 AND inbound AND kind = 'voice' FOR UPDATE`, p.TenantID, id, p.UserID).Scan(&path); err != nil {
			return err
		}
		if path == nil {
			return nil // already gone
		}
		if _, err := tx.Exec(r.Context(), `UPDATE chat_history SET voice_path = NULL, voice_type = NULL, voice_until = NULL WHERE tenant_id = $1 AND id = $2`, p.TenantID, id); err != nil {
			return err
		}
		return auditTx(r, tx, "voice.recording.delete", id.String(), map[string]any{"in": "taskiem_chat"})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if path != nil && s.Media != nil {
		if err := s.Media.Delete(r.Context(), p.TenantID, media.PrivateBucket, []string{*path}); err != nil {
			s.Logger.Warn("chat: deleting a voice note's recording", "err", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// chatVoiceSweep deletes the Taskiem chat's voice notes' recordings past
// their keeping time, or whose message is past the history's, across
// businesses; the notes stay, saying how long they were.
func (s *Server) chatVoiceSweep(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, id, voice_path FROM taskiem_chat_voice_due()`)
	if err != nil {
		return err
	}
	type due struct {
		tenant, id uuid.UUID
		path       string
	}
	dues, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
		var d due
		return d, r.Scan(&d.tenant, &d.id, &d.path)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, d := range dues {
		if s.Media != nil {
			if err := s.Media.Delete(ctx, d.tenant, media.PrivateBucket, []string{d.path}); err != nil {
				errs = append(errs, err)
				continue
			}
		}
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE chat_history SET voice_path = NULL, voice_type = NULL, voice_until = NULL WHERE tenant_id = $1 AND id = $2`, d.tenant, d.id)
			return err
		})
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

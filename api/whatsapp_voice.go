package api

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Voice notes on WhatsApp (spec 11.6, decision 0029; a beta). A bound
// person's voice note, in a tenant that turned voice notes on, on a
// deployment with a transcription provider, is fetched from the Graph API
// (capped in size), checked for length, sent to the provider with the
// person's language as a hint, and then read exactly as if it had been
// typed, with the reply saying it is a beta and what was heard. Only new
// requests are taken by voice: an answer, a confirmation or a "yes" must
// be typed or tapped. On WhatsApp and Telegram the audio is held in memory
// only; in the Taskiem chat on the web and in the app it is kept on the
// note, as a voice command keeps its own (chat_voice_note.go). The transcript is
// stored sealed for the retention period (voice_transcripts) and never
// logged. Anything that goes wrong asks for text instead.

// voiceOn reports whether voice notes are transcribed for a tenant.
func (s *Server) voiceOn(tc tenantChannel) bool {
	return s.Voice != nil && s.Voice.Provider != nil && tc.Voice
}

const (
	voiceTranscribeTimeout = 45 * time.Second
	voiceMaxTranscript     = 1000 // runes read as a command
	voiceEcho              = 300  // runes shown back
)

func (s *Server) waVoice(ctx context.Context, c *chat) error {
	if !s.voiceOn(c.lang.Channel) {
		return c.say(ctx, s, c.t("voice.off"))
	}
	if c.state != stateIdle {
		return c.say(ctx, s, c.t("voice.type_now"))
	}
	// Per number and per tenant: transcription costs money and time.
	if !s.limiter("wa-voice:"+c.addr, 30*time.Second, 5).Allow() || !s.limiter("wa-voice-tenant:"+c.tenant.ID.String(), 2*time.Second, 30).Allow() {
		return c.say(ctx, s, c.t("voice.too_many"))
	}
	lim := s.Voice.Limits.WithDefaults()
	media := c.in.Media
	refuse := func(status, reason, msg string, dur time.Duration, size int) error {
		if err := s.recordVoice(ctx, c, status, reason, dur, size, ""); err != nil {
			return err
		}
		return c.say(ctx, s, msg)
	}
	if voice.Extension(media.MimeType) == "" {
		return refuse("refused", "unsupported", c.t("voice.unsupported"), 0, 0)
	}
	data, mime, size, err := s.fetchVoice(ctx, c, lim.MaxBytes)
	if errors.Is(err, whatsapp.ErrMediaTooLarge) {
		return refuse("refused", "too_large", c.t("voice.too_large"), 0, size)
	}
	if err != nil {
		s.Logger.Warn("chat: fetching a voice note", "channel", c.ch.Name(), "err", err)
		return refuse("failed", "download_error", c.t("voice.failed"), 0, 0)
	}
	audio := voice.Audio{Data: data, MimeType: mime}
	if info, ok := lang.Lookup(c.lang.Tag); ok {
		audio.Language = info.Speech
	}
	dur, err := voice.Check(audio, lim)
	switch {
	case errors.Is(err, voice.ErrTooLong):
		return refuse("refused", "too_long", c.t("voice.too_long", "seconds", strconv.Itoa(int(lim.MaxDuration/time.Second))), dur, len(data))
	case errors.Is(err, voice.ErrTooLarge):
		return refuse("refused", "too_large", c.t("voice.too_large"), dur, len(data))
	case errors.Is(err, voice.ErrEmpty):
		return refuse("refused", "empty", c.t("voice.empty"), dur, len(data))
	case err != nil:
		return refuse("refused", "unsupported", c.t("voice.unsupported"), dur, len(data))
	}
	// D14, as a voice command's recording (VF2 vf-chat-voice): within the
	// person's day and the business's month; counted at once, in the
	// allowance's hold, taken back when the speech service gives no
	// answer. (Settings › Voice off turns off voice commands only: a voice
	// note is then read as typed, as before; the Languages switch turns
	// voice notes off.)
	heard, why, key, err := s.chatVoiceHold(ctx, c, dur)
	if err != nil {
		return err
	}
	if why != "" {
		return refuse("refused", why, c.t(key), dur, len(data))
	}
	// In the Taskiem chat on the web and in the app, the recording is kept
	// on the note, to play back (chat_voice_note.go).
	s.keepChatVoice(ctx, c, audio.Data, dur)
	tctx, cancel := context.WithTimeout(ctx, voiceTranscribeTimeout)
	got, err := s.Voice.Provider.Transcribe(tctx, audio)
	cancel()
	clear(data) // the recording is not kept
	switch {
	case errors.Is(err, voice.ErrEmpty):
		return refuse("refused", "empty", c.t("voice.empty"), dur, len(audio.Data))
	case err != nil:
		s.Logger.Warn("whatsapp: transcribing a voice note", "provider", s.Voice.Provider.Name(), "err", err)
		s.chatVoiceGiveBack(ctx, c, heard)
		return refuse("failed", "provider_error", c.t("voice.failed"), dur, len(audio.Data))
	}
	text, hid := voiceNoPin(got.Text)
	if hid {
		// A PIN or a code is heard in the recording: not kept (voice_pin.go).
		s.dropChatVoice(ctx, c)
	}
	if utf8.RuneCountInString(text) > voiceMaxTranscript {
		text = string([]rune(text)[:voiceMaxTranscript])
	}
	if err := s.recordVoice(ctx, c, "transcribed", "", dur, len(audio.Data), text); err != nil {
		return err
	}
	// Read as typed, in the language the words are in.
	c.lang = s.chooseLang(ctx, c.tenant.ID, c.addr, text)
	echo := text
	if utf8.RuneCountInString(echo) > voiceEcho {
		echo = string([]rune(echo)[:voiceEcho]) + "…"
	}
	detected := ""
	if c.lang.Detected {
		detected = c.t("lang.detected", "language", langName(c.lang.Tag))
	}
	if note, ok := s.hearOnWeb(c, echo, detected); ok {
		// The Taskiem chat: what was heard is the reply's quote, the beta
		// line under its answer (chat_voice_note.go).
		c.note = note
	} else {
		c.note = c.t("voice.heard", "transcript", whatsapp.SafeText(pii.Redact(echo)))
		if detected != "" {
			c.note += "\n" + detected
		}
	}
	text, say := s.chatHeard(ctx, c, text, got.Unsure())
	if say != "" {
		c.note += "\n" + say
	}
	if hid {
		c.note += "\n" + voicePinSay
	}
	if text == "" {
		return s.waSay(ctx, c.ch, c.addr, c.tenant.Name, c.note)
	}
	if line, kept, err := s.chatVoiceNote(ctx, c, text); err != nil {
		return err
	} else if kept {
		return c.say(ctx, s, line)
	}
	c.in.Text, c.in.Type, c.in.Media, c.in.Reply = text, "text", nil, ""
	if err := s.waCommand(ctx, c); err != nil {
		return err
	}
	if c.note != "" {
		// The command answered with something other than a reply (fresh
		// approval requests): say what was heard anyway.
		return s.waSay(ctx, c.ch, c.addr, c.tenant.Name, c.note)
	}
	return nil
}

// fetchVoice downloads the recording of c's voice note, at most max bytes
// (whatsapp.ErrMediaTooLarge beyond), with its MIME type and size.
func (s *Server) fetchVoice(ctx context.Context, c *chat, max int64) ([]byte, string, int, error) {
	return s.fetchMedia(ctx, c, c.in.Media, max)
}

// fetchMedia downloads a file a person sent on c's channel (a voice note
// or a photo), at most max bytes (whatsapp.ErrMediaTooLarge beyond), with
// its MIME type and size: from the Graph API on WhatsApp, with getFile on
// Telegram. The file is held in memory only.
func (s *Server) fetchMedia(ctx context.Context, c *chat, media *whatsapp.Media, max int64) ([]byte, string, int, error) {
	if media == nil {
		return nil, "", 0, errors.New("no file to fetch")
	}
	// Sent on the web: the file came with the message.
	if media.ID == webMediaID && c.upload != nil {
		if int64(len(c.upload)) > max {
			return nil, "", len(c.upload), whatsapp.ErrMediaTooLarge
		}
		return slices.Clone(c.upload), media.MimeType, len(c.upload), nil
	}
	if c.wa == nil {
		if s.Telegram == nil {
			return nil, "", 0, errors.New("no channel to fetch from")
		}
		path, size, err := s.Telegram.Client.FileInfo(ctx, media.ID)
		if err != nil {
			return nil, "", 0, err
		}
		if size > max {
			return nil, "", int(size), whatsapp.ErrMediaTooLarge
		}
		data, err := s.Telegram.Client.Download(ctx, path, max)
		if errors.Is(err, telegram.ErrFileTooLarge) {
			return nil, "", int(size), whatsapp.ErrMediaTooLarge
		}
		if err != nil {
			return nil, "", int(size), fmt.Errorf("telegram: downloading a file: %w", err)
		}
		return data, media.MimeType, len(data), nil
	}
	info, err := c.wa.Client.MediaInfo(ctx, media.ID)
	if err != nil {
		return nil, "", 0, err
	}
	mime := media.MimeType
	if info.MimeType != "" {
		mime = info.MimeType
	}
	if info.SHA256 == "" {
		info.SHA256 = media.SHA256
	}
	data, err := c.wa.Client.Download(ctx, info, max)
	return data, mime, int(info.Size), err
}

// recordVoice keeps what happened to a voice note: the transcript sealed,
// for the retention period; refusals and failures with their reason only.
func (s *Server) recordVoice(ctx context.Context, c *chat, status, reason string, dur time.Duration, size int, text string) error {
	retention := s.Voice.Retention
	if retention <= 0 {
		retention = voice.DefaultRetention
	}
	var durMS *int
	if dur > 0 {
		ms := int(dur / time.Millisecond)
		durMS = &ms
	}
	var reasonP *string
	if reason != "" {
		reasonP = &reason
	}
	return db.InTenantTx(context.WithoutCancel(ctx), s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		var sealed any // SQL NULL unless transcribed
		if text != "" {
			env, err := s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "other", text)
			if err != nil {
				return err
			}
			sealed = env
		}
		_, err := tx.Exec(ctx, `INSERT INTO voice_transcripts (id, tenant_id, user_id, provider, language, status, reason, duration_ms, bytes, transcript, expires_at, channel)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now() + $11::interval, $12)`,
			uuid.Must(uuid.NewV7()), c.tenant.ID, c.p.UserID, s.Voice.Provider.Name(), string(c.lang.Tag), status, reasonP, durMS, size, sealed, retention.String(), c.ch.Name())
		return err
	})
}

// purgeTranscripts deletes transcripts past their retention, in every
// tenant, through a definer function that reads no payload.
func (s *Server) purgeTranscripts(ctx context.Context) error {
	_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_voice_transcripts_purge()`)
	return err
}

// chatVoiceHold counts a voice note to Taskiem in the business's voice
// allowance, as a voice command's recording is (D14): its row of
// voice_answers_heard, made in the allowance's hold. why (a reason kept
// with the note) and key (the chat's words) say why it is not put in
// words: over the person's day, over the business's month. Nothing is
// counted with no business.
func (s *Server) chatVoiceHold(ctx context.Context, c *chat, dur time.Duration) (uuid.UUID, string, string, error) {
	if c.tenant.ID == uuid.Nil || s.Store == nil {
		return uuid.Nil, "", "", nil
	}
	seconds := min(600, max(1, int((dur+time.Second-1)/time.Second)))
	limit, err := s.voiceMonthLimit(ctx, c.tenant.ID)
	if err != nil {
		return uuid.Nil, "", "", err
	}
	var user *uuid.UUID
	if c.p != nil && c.p.UserID != uuid.Nil {
		user = &c.p.UserID
	}
	var heard uuid.UUID
	why, key := "", ""
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		who := uuid.Nil
		if user != nil {
			who = *user
		}
		_, over, _, err := voiceAllowanceTx(ctx, tx, c.tenant.ID, who, seconds, limit)
		switch {
		case err != nil:
			return err
		case over == voiceOverDay:
			why, key = "over_day", "voice.over_day"
			return nil
		case over != "":
			why, key = "over_month", "voice.over_month"
			return nil
		}
		return tx.QueryRow(ctx, `INSERT INTO voice_answers_heard (tenant_id, user_id, command_id, seconds) VALUES ($1, $2, NULL, $3) RETURNING id`,
			c.tenant.ID, user, seconds).Scan(&heard)
	})
	return heard, why, key, err
}

// chatVoiceGiveBack takes back what chatVoiceHold counted, when the speech
// service gave no answer: not heard, its seconds do not count.
func (s *Server) chatVoiceGiveBack(ctx context.Context, c *chat, heard uuid.UUID) {
	if heard == uuid.Nil || s.Store == nil {
		return
	}
	// Given back even when what failed was the request's own time running
	// out: never with the cancelled context.
	ctx = context.WithoutCancel(ctx)
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM voice_answers_heard WHERE tenant_id = $1 AND id = $2`, c.tenant.ID, heard)
		return err
	}); err != nil {
		s.Logger.Warn("chat: a voice note, taking back its count", "err", err)
	}
}

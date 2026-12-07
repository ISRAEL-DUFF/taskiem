package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/voice"
)

// Typing by voice (docs/spec/voice.md §11, §31, V5): a long box's
// microphone. The recording is put in words and the words are answered,
// with the marks said aloud made marks; nothing else. No recording is
// stored, no voice command is made, nothing is read as an action, and
// neither the sound nor the words are logged. Its seconds count in the
// voice allowance (D14) as an answer by voice does: a row in
// voice_answers_heard with no command.

const (
	// voiceTypeTimeout: five minutes of speech take the service longer
	// than a command's few seconds.
	voiceTypeTimeout = 2 * time.Minute
	// voiceTypeMaxText: far more than five minutes of speech says.
	voiceTypeMaxText = 10000
)

// voiceTypeErr is a refusal of typing by voice, as the apps read it:
// error is the code, message the words to show.
type voiceTypeErr struct {
	status        int
	code, message string
}

func (e *voiceTypeErr) Error() string { return e.message }

var (
	voiceTypeOff         = &voiceTypeErr{http.StatusConflict, "voice_off", "Voice is off for this business (Settings, Voice)"}
	voiceTypeUnavailable = &voiceTypeErr{http.StatusServiceUnavailable, "unavailable", "Typing by voice isn't set up here"}
	voiceTypeOverDay     = &voiceTypeErr{http.StatusTooManyRequests, "over_day", "Over today's voice: typing by voice is back tomorrow. The keyboard still works"}
	voiceTypeOverMonth   = &voiceTypeErr{http.StatusTooManyRequests, "over_month", "Over this month's voice: typing by voice is back next month. The keyboard still works"}
	voiceTypeNothing     = &voiceTypeErr{http.StatusUnprocessableEntity, "nothing_heard", "Nothing was heard: try again, closer to the microphone"}
	voiceTypeNoAnswer    = &voiceTypeErr{http.StatusBadGateway, "no_answer", "The speech service did not answer: try again"}
	voiceTypeTooLarge    = &voiceTypeErr{http.StatusRequestEntityTooLarge, "too_large", "The recording is too big: 8 MB at most"}
	voiceTypeTooLong     = &voiceTypeErr{http.StatusBadRequest, "too_long", "Typing by voice is five minutes at most"}
	voiceTypeNotAudio    = &voiceTypeErr{http.StatusUnsupportedMediaType, "not_audio", "Send a recording (M4A, WebM, Ogg or MP3)"}
	voiceTypeNoLength    = &voiceTypeErr{http.StatusBadRequest, "length_unknown", "The recording's length could not be read: record it again"}
	voiceTypeBadLang     = &voiceTypeErr{http.StatusBadRequest, "bad_lang", "lang is a language's code, such as en, yo, ha, ig or pcm"}
)

func (s *Server) voiceTypeFail(w http.ResponseWriter, r *http.Request, err error) {
	var e *voiceTypeErr
	if errors.As(err, &e) {
		writeJSON(w, e.status, map[string]string{"error": e.code, "code": e.code, "message": e.message})
		return
	}
	s.fail(w, r, err)
}

var voiceTypeLangCode = regexp.MustCompile(`^[a-z]{2}$`)

// voiceType is POST /v1/voice/type: the body is the recording itself
// (M4A, WebM, Ogg or MP3; five minutes and 8 MB at most); lang, a
// language hint. Answers {"text", "seconds"}.
func (s *Server) voiceType(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	if s.Voice == nil || s.Voice.Provider == nil {
		s.voiceTypeFail(w, r, voiceTypeUnavailable)
		return
	}
	// The language heard in: the one asked for, else the person's in
	// their Taskiem chat, as for a voice command.
	speech, hinted := "", false
	if q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang"))); q != "" {
		switch info, ok := lang.Lookup(lang.Tag(q)); {
		case ok:
			speech = info.Speech // Pidgin has no code: the service hears it
		case voiceTypeLangCode.MatchString(q):
			speech = q
		default:
			s.voiceTypeFail(w, r, voiceTypeBadLang)
			return
		}
		hinted = true
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, voice.TypingLimits.MaxBytes))
	if err != nil {
		if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
			s.voiceTypeFail(w, r, voiceTypeTooLarge)
			return
		}
		s.fail(w, r, fmt.Errorf("%w: the recording could not be read", errBadRequest))
		return
	}
	if len(data) == 0 {
		s.fail(w, r, fmt.Errorf("%w: send the recording as the body", errBadRequest))
		return
	}
	// Its type from the file itself, not the header said with it.
	mime := media.AudioType(data)
	if mime == "" {
		s.voiceTypeFail(w, r, voiceTypeNotAudio)
		return
	}
	seconds, err := voice.MeasureTyping(voice.Audio{Data: data, MimeType: mime})
	switch {
	case errors.Is(err, voice.ErrTooLong):
		s.voiceTypeFail(w, r, voiceTypeTooLong)
		return
	case errors.Is(err, voice.ErrTooLarge):
		s.voiceTypeFail(w, r, voiceTypeTooLarge)
		return
	case errors.Is(err, voice.ErrUnsupported):
		s.voiceTypeFail(w, r, voiceTypeNoLength)
		return
	case err != nil:
		s.voiceTypeFail(w, r, voiceTypeNotAudio)
		return
	}
	limit, err := s.voiceMonthLimit(r.Context(), p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// D13: on for the business. D14: within the person's day and the
	// business's month; over either, nothing is put in words. Counted at
	// once, in the allowance's hold (a provisional row), so two at once
	// can never both pass the allowance; taken back if the speech service
	// gives no answer.
	var heard uuid.UUID
	if err := s.tx(r, func(tx pgx.Tx) error {
		set, over, _, err := voiceAllowanceTx(r.Context(), tx, p.TenantID, p.UserID, seconds, limit)
		switch {
		case err != nil:
			return err
		case !set.On:
			return voiceTypeOff
		case over == voiceOverDay:
			return voiceTypeOverDay
		case over != "":
			return voiceTypeOverMonth
		}
		return tx.QueryRow(r.Context(), `INSERT INTO voice_answers_heard (tenant_id, user_id, command_id, seconds) VALUES ($1, $2, NULL, $3) RETURNING id`,
			p.TenantID, p.UserID, seconds).Scan(&heard)
	}); err != nil {
		s.voiceTypeFail(w, r, err)
		return
	}
	// The same names as a voice command's; for a school, its own words
	// first (voicePrompt: schoolSpeechHints), never students' names.
	audio := voice.Audio{Data: data, MimeType: mime, Language: speech, Prompt: s.voicePrompt(r.Context(), p.TenantID, p.UserID)}
	if !hinted {
		if info, ok := lang.Lookup(s.chooseLang(r.Context(), p.TenantID, webAddr(p.UserID), "").Tag); ok {
			audio.Language = info.Speech
		}
	}
	tctx, cancel := context.WithTimeout(r.Context(), voiceTypeTimeout)
	got, terr := s.Voice.Provider.Transcribe(tctx, audio)
	cancel()
	if terr != nil && !errors.Is(terr, voice.ErrEmpty) {
		// The service's error only: never the words, never the sound. Not
		// heard: its seconds do not count.
		s.Logger.Warn("voice: typing by voice", "provider", s.Voice.Provider.Name(), "err", terr)
		if err := s.tx(r, func(tx pgx.Tx) error {
			_, err := tx.Exec(context.WithoutCancel(r.Context()), `DELETE FROM voice_answers_heard WHERE tenant_id = $1 AND id = $2`, p.TenantID, heard)
			return err
		}); err != nil {
			s.Logger.Warn("voice: typing by voice, taking back its count", "err", err)
		}
		s.voiceTypeFail(w, r, voiceTypeNoAnswer)
		return
	}
	// Heard: its seconds count (from the allowance's hold), words or none.
	text := ""
	if terr == nil {
		text = voice.Marks(got.Text)
	}
	if strings.TrimSpace(text) == "" {
		s.voiceTypeFail(w, r, voiceTypeNothing)
		return
	}
	if utf8.RuneCountInString(text) > voiceTypeMaxText {
		text = string([]rune(text)[:voiceTypeMaxText])
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": text, "seconds": seconds})
}

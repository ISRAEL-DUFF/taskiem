package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/voice"
)

// Score readings (docs/spec/voice.md §29, V4): a teacher reads one
// assessment of a subject aloud, in parts of a minute at most; each part
// is heard (its seconds count in the business's voice allowance, as an
// answer by voice does: a row in voice_answers_heard) and its words fill
// the class's register, names matched on the server (engine/schools/
// readings.go). Students' names are never sent to the speech service: a
// school's recordings are sent with the school's own words only
// (schoolSpeechHints).

func (s *Server) schoolReadingRoutes(r chi.Router) {
	r.With(s.tenantWide).Post("/schools/results/terms/{term}/classes/{class}/readings", s.openReading)
	r.Get("/schools/results/readings/{id}", s.getReading)
	r.With(s.tenantWide).Delete("/schools/results/readings/{id}", s.discardReading)
	r.With(s.tenantWide).Post("/schools/results/readings/{id}/parts", s.addReadingPart)
	r.Get("/schools/results/readings/{id}/parts/{seq}/audio", s.readingAudio)
	r.With(s.tenantWide).Put("/schools/results/readings/{id}/rows/{student}", s.putReadingRow)
	r.With(s.tenantWide).Post("/schools/results/readings/{id}/doubts/{doubt}", s.settleReadingDoubt)
	r.With(s.tenantWide).Post("/schools/results/readings/{id}/submit", s.submitReading)
	r.With(s.tenantWide).Post("/schools/results/readings/{id}/undo", s.undoReading)
}

// readingFail answers a reading's refusals with the codes the apps act
// on: 403 not_yours, 409 locked, doubts, empty, not_draft, changed,
// voice_off; 429 voice_limit; the rest as the school's errors are.
func (s *Server) readingFail(w http.ResponseWriter, r *http.Request, err error) {
	var rr *schools.ReadingRefusal
	switch {
	case errors.As(err, &rr):
		writeJSON(w, http.StatusConflict, map[string]string{"error": rr.Msg, "code": rr.Code})
	case errors.Is(err, schools.ErrNotYours), errors.Is(err, errForbidden):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "only the subject's teacher, or those who set up results, may read its scores aloud", "code": "not_yours"})
	default:
		s.voiceFail(w, r, schoolErr(err))
	}
}

var readingVoiceOff = &voiceError{status: http.StatusConflict, code: "voice_off", msg: "voice is off for this business (Settings, Voice): upload a sheet instead"}

// readingVoiceOn refuses when voice is off for the business or no speech
// service is set up here.
func (s *Server) readingVoiceOn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (voiceSettings, error) {
	if s.Voice == nil || s.Voice.Provider == nil {
		return voiceSettings{}, readingVoiceOff
	}
	set, err := voiceSettingsTx(ctx, tx, tenant)
	if err != nil {
		return set, err
	}
	if !set.On {
		return set, readingVoiceOff
	}
	return set, nil
}

func (s *Server) openReading(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		SubjectID  uuid.UUID `json:"subject_id"`
		Assessment string    `json:"assessment"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.SubjectID == uuid.Nil || strings.TrimSpace(in.Assessment) == "" {
		s.fail(w, r, fmt.Errorf("%w: give the subject_id and the assessment, such as CA2", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.readingFail(w, r, schools.ErrNotYours)
		return
	}
	var out schools.Reading
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := s.readingVoiceOn(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		var err error
		out, err = s.schoolsSvc().OpenReading(r.Context(), tx, p.TenantID, term, class, in.SubjectID, in.Assessment, resultsViewer(r))
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getReading(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var out schools.Reading
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.schoolsSvc().ReadingOf(r.Context(), tx, principalFrom(r.Context()).TenantID, id, resultsViewer(r))
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// addReadingPart is POST …/readings/{id}/parts: one part of a reading, as
// a multipart form (file, seq from 1, said_at). Heard and merged before
// it answers. The same seq again answers the reading as it is, storing
// nothing twice. Refused for good: 400, 413, 415 (as voice commands);
// 429 voice_limit over the allowance (kept on the device and sent again).
func (s *Server) addReadingPart(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if p.UserID == uuid.Nil {
		s.readingFail(w, r, schools.ErrNotYours)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, voiceMaxBytes+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // the body is bounded by MaxBytesReader above
		if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
			s.voiceFail(w, r, voiceTooBig)
			return
		}
		s.fail(w, r, fmt.Errorf("%w: send the part as a multipart form with a file field", errBadRequest))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	seq, err := strconv.Atoi(strings.TrimSpace(r.FormValue("seq")))
	if err != nil || seq < 1 || seq > 500 {
		s.fail(w, r, fmt.Errorf("%w: seq is the part's number, from 1", errBadRequest))
		return
	}
	now := time.Now()
	saidAt, err := time.Parse(time.RFC3339Nano, r.FormValue("said_at"))
	if err != nil || saidAt.After(now) {
		saidAt = now
	}
	if saidAt.Before(now.Add(-7 * 24 * time.Hour)) {
		saidAt = now.Add(-7 * 24 * time.Hour)
	}
	v := resultsViewer(r)
	svc := s.schoolsSvc()
	answer := func() {
		var out schools.Reading
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			out, err = svc.ReadingOf(r.Context(), tx, p.TenantID, id, v)
			return err
		}); err != nil {
			s.readingFail(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
	// In already: the reading as it is. No longer a draft: 409.
	var in bool
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		in, err = svc.ReadingPartFor(r.Context(), tx, p.TenantID, id, seq, v)
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	if in {
		answer()
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the form has no file", errBadRequest))
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, voiceMaxBytes+1))
	_ = f.Close()
	if err != nil || len(data) == 0 {
		s.fail(w, r, fmt.Errorf("%w: the recording could not be read", errBadRequest))
		return
	}
	mime, seconds, err := s.voiceMeasure(data, "")
	if err != nil {
		s.voiceFail(w, r, err)
		return
	}
	if s.Media != nil {
		switch err := s.Media.ScanChatFile(r.Context(), data); {
		case err == nil, errors.Is(err, media.ErrNoScanner):
		case errors.Is(err, media.ErrThreat):
			s.fail(w, r, fmt.Errorf("%w: the recording did not pass the check", errBadRequest))
			return
		default:
			s.fail(w, r, err)
			return
		}
	}
	limit, err := s.voiceMonthLimit(r.Context(), p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Within the person's day and the business's month, counted as voice
	// commands and answers by voice are; over either, kept on the device.
	allowed := func(tx pgx.Tx) (voiceSettings, error) {
		set, err := s.readingVoiceOn(r.Context(), tx, p.TenantID)
		if err != nil {
			return set, err
		}
		_, over, _, err := voiceAllowanceTx(r.Context(), tx, p.TenantID, p.UserID, seconds, limit)
		if err != nil {
			return set, err
		}
		if over != "" {
			msg := "No more voice can be read today: the part is kept, and sent tomorrow"
			if over == voiceOverMonth {
				msg = "No more voice can be read this month: the part is kept, and sent when the month's voice allows"
			}
			return set, &voiceError{status: http.StatusTooManyRequests, code: "voice_limit", msg: msg}
		}
		return set, nil
	}
	var set voiceSettings
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		set, err = allowed(tx)
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	words, err := s.readingHear(r.Context(), p.TenantID, p.UserID, data, mime)
	if err != nil {
		s.readingFail(w, r, err)
		return
	}
	// The part's sound, in the business's own private storage, kept for
	// its voice keeping time.
	var path, typ *string
	var until *time.Time
	if s.Media != nil {
		stored, err := s.Media.PutChatFile(r.Context(), p.TenantID, data)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		u := now.Add(time.Duration(set.KeepDays) * 24 * time.Hour)
		path, typ, until = &stored.Path, &stored.Type, &u
	}
	forget := func() {
		if path != nil {
			if err := s.Media.Delete(context.WithoutCancel(r.Context()), p.TenantID, media.PrivateBucket, []string{*path}); err != nil {
				s.Logger.Warn("readings: deleting a part's sound not kept", "err", err)
			}
		}
	}
	var out schools.Reading
	var added bool
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, added, err = svc.AddReadingPart(r.Context(), tx, p.TenantID, id, schools.ReadingPartIn{Seq: seq, SaidAt: saidAt, Seconds: seconds, Words: words,
			AudioPath: path, AudioType: typ, AudioUntil: until}, v, func() error {
			if _, err := allowed(tx); err != nil {
				return err
			}
			_, err := tx.Exec(r.Context(), `INSERT INTO voice_answers_heard (tenant_id, user_id, command_id, seconds) VALUES ($1, $2, NULL, $3)`, p.TenantID, p.UserID, seconds)
			return err
		})
		return err
	})
	if err != nil || !added {
		forget()
	}
	if err != nil {
		s.readingFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// readingHear puts a part in words, with the school's own words as hints
// (never students' names): "" when nothing was heard; an error when the
// speech service did not answer (the part is kept and sent again).
func (s *Server) readingHear(ctx context.Context, tenant, user uuid.UUID, data []byte, mime string) (string, error) {
	audio := voice.Audio{Data: data, MimeType: mime, Prompt: s.schoolSpeechHints(ctx, tenant)}
	if info, ok := lang.Lookup(s.chooseLang(ctx, tenant, webAddr(user), "").Tag); ok {
		audio.Language = info.Speech
	}
	tctx, cancel := context.WithTimeout(ctx, voiceTranscribeTimeout)
	got, err := s.Voice.Provider.Transcribe(tctx, audio)
	cancel()
	switch {
	case errors.Is(err, voice.ErrEmpty) || err == nil && strings.TrimSpace(got.Text) == "":
		return "", nil
	case err != nil:
		s.Logger.Warn("readings: transcribing a part", "provider", s.Voice.Provider.Name(), "err", err)
		return "", fmt.Errorf("%w: the speech service did not answer: the part is kept and sent again", errUpstream)
	}
	text := strings.TrimSpace(got.Text)
	if utf8.RuneCountInString(text) > voiceMaxTranscript {
		text = string([]rune(text)[:voiceMaxTranscript])
	}
	return text, nil
}

// schoolSpeechHints is the prompt a school's recordings are sent with
// (voice.md §29): its assessments, class names, subject names and fee
// names (schools.SpeechWords), within the prompt's length. Students',
// guardians' and families' names are never in it. For score readings, and
// for a school's voice commands (part B may use it).
func (s *Server) schoolSpeechHints(ctx context.Context, tenant uuid.UUID) string {
	if s.Store == nil {
		return ""
	}
	var words []string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		words, err = schools.SpeechWords(ctx, tx, tenant)
		return err
	}); err != nil {
		s.Logger.Warn("readings: the school's words for the speech service", "err", err)
		return ""
	}
	var b strings.Builder
	for _, w := range words {
		if b.Len()+len(w)+2 > voicePromptMax {
			break
		}
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(w)
	}
	if b.Len() > 0 {
		b.WriteString(".")
	}
	return b.String()
}

func (s *Server) putReadingRow(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	student, err := pathID(r, "student")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in schools.RowSet
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out schools.Reading
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.schoolsSvc().SetReadingRow(r.Context(), tx, principalFrom(r.Context()).TenantID, id, student, in, resultsViewer(r))
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) settleReadingDoubt(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Value string `json:"value"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if strings.TrimSpace(in.Value) == "" {
		s.fail(w, r, fmt.Errorf("%w: give the value chosen", errBadRequest))
		return
	}
	var out schools.Reading
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.schoolsSvc().SettleReadingDoubt(r.Context(), tx, principalFrom(r.Context()).TenantID, id, chi.URLParam(r, "doubt"), in.Value, resultsViewer(r))
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) submitReading(w http.ResponseWriter, r *http.Request) {
	s.readingDecided(w, r, "school.results.read_aloud", s.schoolsSvc().SubmitReading)
}

func (s *Server) undoReading(w http.ResponseWriter, r *http.Request) {
	s.readingDecided(w, r, "school.results.read_aloud_undone", s.schoolsSvc().UndoReading)
}

// readingDecided serves submit and undo: do, then audit.
func (s *Server) readingDecided(w http.ResponseWriter, r *http.Request, action string,
	do func(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, v schools.Viewer, by string) (schools.Reading, error)) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var out schools.Reading
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = do(r.Context(), tx, p.TenantID, id, resultsViewer(r), p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, action, out.ClassID.String(), map[string]any{"term": out.TermID, "class": out.Class, "subject": out.Subject,
			"assessment": out.Assessment, "reading": out.ID, "upload": out.UploadID, "students": out.Scores, "seconds": out.Seconds})
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) discardReading(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var paths []string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		paths, err = s.schoolsSvc().DiscardReading(r.Context(), tx, p.TenantID, id, resultsViewer(r))
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	if len(paths) > 0 && s.Media != nil {
		if err := s.Media.Delete(context.WithoutCancel(r.Context()), p.TenantID, media.PrivateBucket, paths); err != nil {
			s.Logger.Warn("readings: deleting a discarded draft's sound", "err", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// readingAudio plays one part, kept for the business's voice keeping
// time; then 404.
func (s *Server) readingAudio(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	seq, err := strconv.Atoi(chi.URLParam(r, "seq"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var path *string
	var typ string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		path, typ, err = s.schoolsSvc().ReadingAudio(r.Context(), tx, p.TenantID, id, seq, resultsViewer(r))
		return err
	}); err != nil {
		s.readingFail(w, r, err)
		return
	}
	if path == nil || s.Media == nil {
		writeErr(w, http.StatusNotFound, "the part's sound is no longer kept")
		return
	}
	data, ctype, err := s.Media.GetFile(r.Context(), p.TenantID, *path)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if ctype == "" {
		ctype = typ
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

// readingAudioSweep deletes parts' sound past the business's keeping time,
// across businesses (voiceSweep calls it).
func (s *Server) readingAudioSweep(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, reading_id, seq, audio_path FROM taskiem_school_reading_audio_due()`)
	if err != nil {
		return err
	}
	type due struct {
		tenant, id uuid.UUID
		seq        int
		path       string
	}
	dues, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
		var d due
		return d, r.Scan(&d.tenant, &d.id, &d.seq, &d.path)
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
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE school_reading_parts SET audio_path = NULL, audio_type = NULL, audio_until = NULL WHERE tenant_id = $1 AND reading_id = $2 AND seq = $3`, d.tenant, d.id, d.seq)
			return err
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

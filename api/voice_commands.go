package api

// Voice commands (docs/spec/voice.md, V1): the person speaks one command
// after another and never waits. Each recording is stored first and
// answered at once (202, "received"); then, in the background and per
// person in the order said, it is put in words and read by the same chat
// as the Taskiem conversation, in a conversation of its own
// (voice:<command id>), so speech and typing never differ and nothing
// the person's own chat waits for is touched. What it comes to is kept
// on the command:
//
//   - recorded: a sale, stock, a debt or payment received, cash, money
//     spent: made at once (D3), the chat's own Yes said for the person;
//   - held: something that would message someone else (an invoice, a debt
//     sent, an order to a rider): waits for Send (D12); V1 makes it only
//     then, nothing is made before;
//   - ready_to_pay: money out, filled in, waiting for the PIN;
//   - waiting: other changes (a price, a booking, a task): wait for a tap
//     (D23);
//   - answered: a question, answered;
//   - unsorted: not understood, a value missing or in doubt, a big
//     figure (D21), nothing heard (D6).
//
// The recording is kept in the business's private storage for its keeping
// time (D9, D20), then deleted; the words stay, sealed.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

const (
	voiceAddrPrefix = "voice:"
	// voiceMaxBytes: a minute of the app's AAC at 48 kbit/s is under
	// 400 KB; a browser's WebM or Ogg is smaller still.
	voiceMaxBytes = 2 << 20
	// D14: per person per day.
	voiceDayCommands = 300
	voiceDaySeconds  = 60 * 60
	// D21: a big figure for a business that set none.
	voiceBigFigureKobo = 100_000 * 100
	// How many Yes the chat may be answered for one command: a sale's
	// items, then its payment, then its total.
	voiceYesMax = 3
	// voiceSeeAll may see, sort and send everyone's commands (§7): those
	// who may check the business's records.
	voiceSeeAll = PermAuditRead + "|" + PermMemberManage
)

func voiceAddr(id uuid.UUID) string { return voiceAddrPrefix + id.String() }

// The actions by what a voice command does with them (§6).
var (
	// Made at once: records of the business's own, messaging no one.
	voiceAtOnce = map[string]bool{
		"sales.sell": true, "stock.add": true, "stock.adjust": true, "stock.count": true,
		"money.cash": true, "money.spent": true, "owe.add": true, "owe.paid": true, "buying.got": true,
	}
	// Held: they would message a customer, a rider, someone else (D12).
	voiceHeld = map[string]bool{
		"money.invoice": true, "owe.send": true, "riders.give": true, "orders.move": true, "orders.refund": true,
		"saved.remind": true, "saved.share": true,
	}
	// Held whose record is made at once, only its message held (D12); the
	// others wait whole, record and message, for Send.
	voiceHeldMakes = map[string]bool{"money.invoice": true}
	// Records made at once that say what they made: one that made nothing
	// asks, never says it recorded.
	voiceReports = map[string]bool{"sales.sell": true, "money.cash": true, "money.spent": true, "owe.add": true, "owe.paid": true,
		"stock.add": true, "stock.adjust": true}
	// Money out: filled in, then the PIN (D3).
	voicePay = map[string]bool{"pay.person": true, "pay.account": true, "pay.payroll": true, "buying.pay": true}
)

// voiceChannel is a voice command's own conversation: what Taskiem says
// is kept as the command's answer, not sent anywhere, and not in the
// person's Taskiem chat. It is the web's in all else (menus as words).
type voiceChannel struct {
	webChannel
	mu   sync.Mutex
	said []string
}

var _ chatChannel = (*voiceChannel)(nil)

func (v *voiceChannel) Send(_ context.Context, _ string, m whatsapp.Message) (string, error) {
	text := strings.TrimSpace(m.Text)
	if text == "" {
		return "", whatsapp.ErrNothingToSend
	}
	v.mu.Lock()
	v.said = append(v.said, text)
	v.mu.Unlock()
	return uuid.NewString(), nil
}

func (v *voiceChannel) take() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	out := v.said
	v.said = nil
	return out
}

// isVoice reports whether c is a voice command's own conversation.
func isVoice(c *chat) bool {
	_, ok := c.ch.(*voiceChannel)
	return ok
}

// --- the API ---

func (s *Server) voiceRoutes(r chi.Router) {
	r.Post("/voice/commands", s.voiceAdd)
	r.Get("/voice/commands", s.voiceList)
	r.Get("/voice/commands/{id}/recording", s.voiceRecording)
	r.Delete("/voice/commands/{id}/recording", s.voiceForgetRecording)
	r.Post("/voice/commands/{id}/text", s.voiceChangeWords)
	r.Post("/voice/commands/{id}/nothing", s.voiceNothing)
	r.Post("/voice/commands/{id}/send", s.voiceSend)
	r.Post("/voice/commands/{id}/dont-send", s.voiceDontSend)
	r.Post("/voice/commands/{id}/seen", s.voiceSeen)
	r.Post("/voice/commands/{id}/undo", s.voiceUndo)
	r.Post("/voice/commands/{id}/filled", s.voiceFilled)
	r.Post("/voice/commands/{id}/keep", s.voiceKeepNote)
	r.Post("/voice/commands/{id}/answer", s.voiceAnswer)
	r.Post("/voice/commands/{id}/make", s.voiceMakeFromNote)
	r.Get("/voice/today", s.voiceToday)
	r.Get("/voice/names", s.voiceNames)
	r.Delete("/voice/commands/{id}", s.voiceDeleteNote)
	r.Post("/voice/commands/send", s.voiceSendAll)
	r.Get("/voice/settings", s.voiceSettingsGet)
	r.With(s.need(PermMemberManage), s.tenantWide).Put("/voice/settings", s.voiceSettingsPut)
}

// VoiceCommand is a voice command as the app shows it.
type VoiceCommand struct {
	ID      uuid.UUID `json:"id"`
	SaidAt  time.Time `json:"said_at"`
	State   string    `json:"state"`
	Words   string    `json:"words"`
	Line    string    `json:"line"`
	Reason  string    `json:"reason"`
	Where   string    `json:"where"`
	Action  string    `json:"action,omitempty"`
	Seconds int       `json:"seconds"`
	By      voiceBy   `json:"by"`
	CanUndo bool      `json:"can_undo"`
	// CanSort: the person may answer, send, keep or undo it: their own, or
	// anyone's for those who manage the business (D11); those who may only
	// check the records see it and play it, nothing more.
	CanSort      bool       `json:"can_sort"`
	HasRecording bool       `json:"has_recording"`
	Twice        bool       `json:"twice"`
	TwiceSeen    bool       `json:"twice_seen"`
	MadeKind     string     `json:"made_kind,omitempty"`
	MadeID       *uuid.UUID `json:"made_id,omitempty"`
	SortedAt     *time.Time `json:"sorted_at,omitempty"`
	// AboutOn is the day a note is about ("on Friday"), when it says one.
	AboutOn *string `json:"about_on,omitempty"`
	// Links are what a note is about: a customer, a product, a supplier,
	// a staff member.
	Links []VoiceLink `json:"links,omitempty"`
	// Ask is what Taskiem asks about one that waits (§25.3): amount,
	// customer, confirm, again or words; Question its words, Choices the
	// likely answers as taps.
	Ask      string        `json:"ask,omitempty"`
	Question string        `json:"question,omitempty"`
	Choices  []VoiceChoice `json:"choices,omitempty"`
	// FromNotes: a question answered from the notes, the notes it
	// answered from (§25.2); FromNote: a record made from a note.
	FromNotes []uuid.UUID `json:"from_notes,omitempty"`
	FromNote  *uuid.UUID  `json:"from_note,omitempty"`
	// Several things said in one recording (§27): this is Part of Parts,
	// PartOf the recording's own command (the first), when it is not it.
	Part   int        `json:"part"`
	Parts  int        `json:"parts"`
	PartOf *uuid.UUID `json:"part_of,omitempty"`
	// Answer: a question's answer, its figure and page (§27).
	Answer    *VoiceAnswer   `json:"answer,omitempty"`
	answerRaw map[string]any `json:"-"`
}

type voiceBy struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// voiceToSort are the states that wait for someone (the To sort tab).
var voiceToSort = []string{"held", "ready_to_pay", "unsorted", "waiting"}

// voiceSettings are a business's voice settings (Settings › Voice).
type voiceSettings struct {
	On bool `json:"on"`
	// AtOnce: records are made at once (§19); off, every one waits for a tap.
	AtOnce        bool   `json:"at_once"`
	KeepDays      int    `json:"keep_days"`
	BigFigureKobo *int64 `json:"big_figure_kobo"`
	// RemindEvening: one line after closing when Taskiem has a question
	// (§25.5); on by default.
	RemindEvening bool `json:"remind_evening"`
	// BringBack: a note about a day shows on Today that morning (§25.2);
	// on by default.
	BringBack bool `json:"bring_back"`
}

// voiceSettingsOut is the settings as Settings › Voice shows them: with
// the big figure learnt and the month's use.
type voiceSettingsOut struct {
	voiceSettings
	LearntKobo int64      `json:"big_figure_learnt_kobo"`
	Month      voiceMonth `json:"month"`
}

type voiceMonth struct {
	Seconds  int `json:"seconds"`
	Commands int `json:"commands"`
	People   int `json:"people"`
	// LimitMinutes is the plan's minutes a month (0: no limit).
	LimitMinutes int `json:"limit_minutes"`
}

func voiceSettingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (voiceSettings, error) {
	v := voiceSettings{On: true, AtOnce: true, KeepDays: 90, RemindEvening: true, BringBack: true}
	err := tx.QueryRow(ctx, `SELECT voice_on, at_once, keep_days, big_figure_kobo, remind_evening, bring_back FROM tenant_voice_settings WHERE tenant_id = $1`, tenant).
		Scan(&v.On, &v.AtOnce, &v.KeepDays, &v.BigFigureKobo, &v.RemindEvening, &v.BringBack)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, nil
	}
	return v, err
}

// voiceAdd is POST /v1/voice/commands: one recording, as a multipart form
// (file; id, a UUID the phone made; said_at; where; seconds). Stored
// first and answered at once; read after. The same id again answers the
// command as it is now, storing nothing twice.
func (s *Server) voiceAdd(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, voiceMaxBytes+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // the body is bounded by MaxBytesReader above
		s.fail(w, r, fmt.Errorf("%w: send the recording as a multipart form with a file field", errBadRequest))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	id, err := uuid.Parse(r.FormValue("id"))
	if err != nil || id == uuid.Nil {
		s.fail(w, r, fmt.Errorf("%w: id is the recording's own UUID", errBadRequest))
		return
	}
	saidAt, err := time.Parse(time.RFC3339Nano, r.FormValue("said_at"))
	now := time.Now()
	if err != nil {
		saidAt = now
	}
	// Said while offline is said when it was, within reason: never in
	// the future, never more than a week back.
	if saidAt.After(now) {
		saidAt = now
	}
	if saidAt.Before(now.Add(-7 * 24 * time.Hour)) {
		saidAt = now.Add(-7 * 24 * time.Hour)
	}
	where := strings.TrimSpace(r.FormValue("where"))
	if utf8.RuneCountInString(where) > 40 {
		where = string([]rune(where)[:40])
	}
	channel := "app"
	if r.FormValue("channel") == "web" {
		channel = "web"
	}
	// A voice note in a chat (voice_chat.go): what it came to is said
	// back there. Set only by voiceCall, never by a request from outside.
	var chatChannel, chatAddr *string
	if from, ok := r.Context().Value(voiceChatKey{}).(voiceChatFrom); ok {
		channel, chatChannel, chatAddr = from.channel, &from.channel, &from.addr
	}
	// Already here: the same answer, nothing stored twice.
	if got, err := s.voiceGet(r, id); err == nil {
		writeJSON(w, http.StatusAccepted, got)
		return
	} else if !errors.Is(err, pgx.ErrNoRows) {
		s.fail(w, r, err)
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the form has no file", errBadRequest))
		return
	}
	data, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil || len(data) == 0 {
		s.fail(w, r, fmt.Errorf("%w: the recording could not be read", errBadRequest))
		return
	}
	mime := media.AudioType(data)
	if mime == "" {
		s.fail(w, r, fmt.Errorf("%w: send a recording (M4A, WebM, Ogg or MP3)", errBadRequest))
		return
	}
	lim := voice.Limits{MaxBytes: voiceMaxBytes, MaxDuration: voice.DefaultMaxDuration}
	if s.Voice != nil {
		lim.MaxDuration = s.Voice.Limits.WithDefaults().MaxDuration
	}
	dur, err := voice.Check(voice.Audio{Data: data, MimeType: mime}, lim)
	switch {
	case errors.Is(err, voice.ErrTooLong):
		s.fail(w, r, fmt.Errorf("%w: a voice command is %d seconds at most", errBadRequest, int(lim.MaxDuration/time.Second)))
		return
	case err != nil && !errors.Is(err, voice.ErrUnsupported):
		s.fail(w, r, fmt.Errorf("%w: the recording could not be read", errBadRequest))
		return
	}
	seconds, _ := strconv.Atoi(r.FormValue("seconds"))
	if dur > 0 {
		seconds = int((dur + time.Second - 1) / time.Second)
	}
	seconds = max(0, min(seconds, 600))
	// D13: on for the business. D14: within the person's day and the
	// business's month; over either, the recording is still kept, to play
	// and fill in by hand (§18), and is not read.
	set, over, err := s.voiceAllowance(r, seconds)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !set.On {
		s.fail(w, r, fmt.Errorf("%w: voice commands are off for this business (Settings, Voice)", errConflict))
		return
	}
	// The recording in the business's own private storage (§14), cleaned
	// of its tags; held here in memory too, for the reading.
	var path, ctype *string
	if s.Media != nil {
		if err := s.Media.ScanChatFile(r.Context(), data); err != nil && !errors.Is(err, media.ErrNoScanner) {
			s.fail(w, r, fmt.Errorf("%w: the recording did not pass the check", errBadRequest))
			return
		}
		stored, err := s.Media.PutChatFile(r.Context(), p.TenantID, data)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		path, ctype = &stored.Path, &stored.Type
	}
	s.voiceAudio.Store(id, voiceHeldAudio{data: data, mime: mime})
	err = s.tx(r, func(tx pgx.Tx) error {
		state := "received"
		if over != "" {
			state = "unsorted"
		}
		var ask, question *string
		if over != "" {
			q := voiceAgain(over)
			ask, question = &q.ask, &q.text
		}
		_, err := tx.Exec(r.Context(), `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, seconds, bytes, audio_path, audio_type, audio_until, state, reason, ask, question, chat_channel, chat_addr)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, CASE WHEN $9::text IS NULL THEN NULL ELSE now() + make_interval(days => $11) END, $12, $13, $14, $15, $16, $17)
			ON CONFLICT (id) DO NOTHING`,
			id, p.TenantID, p.UserID, channel, where, saidAt, seconds, len(data), path, ctype, set.KeepDays, state, over, ask, question, chatChannel, chatAddr)
		return err
	})
	if err != nil {
		s.voiceAudio.Delete(id)
		s.fail(w, r, err)
		return
	}
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if over != "" {
		s.voiceAudio.Delete(id)
		writeJSON(w, http.StatusAccepted, got)
		return
	}
	tenant, user := p.TenantID, p.UserID
	s.background(r.Context(), "voice commands", func(ctx context.Context) { s.voiceDrain(ctx, tenant, user) })
	writeJSON(w, http.StatusAccepted, got)
}

// voiceHeldAudio is a recording held in memory from its sending until it
// is read: storage is only read for one sent before a restart.
type voiceHeldAudio struct {
	data []byte
	mime string
}

const voiceCols = `v.id, v.said_at, v.state, v.words, v.line, v.reason, v.said_where, coalesce(v.action, ''), v.seconds,
	v.user_id, coalesce(u.name, ''),
	(v.audio_path IS NOT NULL OR v.part_of IS NOT NULL AND EXISTS (SELECT 1 FROM voice_commands f WHERE f.id = v.part_of AND f.audio_path IS NOT NULL)), v.twice, v.twice_seen, coalesce(v.made_kind, ''), v.made_id, v.sorted_at, v.about_on,
	coalesce(v.ask, ''), coalesce(v.question, ''), v.choices, v.from_notes, v.from_note,
	v.part, v.parts, v.part_of, v.answer`

// scanVoice reads a command's row; its words are opened after
// (openVoice), once the rows are closed.
func scanVoice(row pgx.Row) (VoiceCommand, map[string]any, error) {
	var v VoiceCommand
	var words map[string]any
	var about *time.Time
	err := row.Scan(&v.ID, &v.SaidAt, &v.State, &words, &v.Line, &v.Reason, &v.Where, &v.Action, &v.Seconds,
		&v.By.ID, &v.By.Name, &v.HasRecording, &v.Twice, &v.TwiceSeen, &v.MadeKind, &v.MadeID, &v.SortedAt, &about,
		&v.Ask, &v.Question, &v.Choices, &v.FromNotes, &v.FromNote, &v.Part, &v.Parts, &v.PartOf, &v.answerRaw)
	v.AboutOn = voiceAboutDay(about)
	return v, words, err
}

// openVoice opens a command's sealed words.
func (s *Server) openVoice(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, v *VoiceCommand, words map[string]any) error {
	if err := s.openAnswer(ctx, tx, tenant, v); err != nil {
		return err
	}
	if words == nil {
		return nil
	}
	w, err := s.Store.PII.OpenTx(ctx, tx, tenant, words)
	switch {
	case errors.Is(err, pii.ErrErased):
		v.Words = pii.Erased
	case err != nil:
		return err
	default:
		v.Words, _ = w.(string)
	}
	return nil
}

// voiceVisible limits a query to what p may see: their own commands, or
// everyone's for those who may check the business's records.
func voiceVisible(p *Principal) (string, []any) {
	if p.Can(voiceSeeAll) {
		return `v.tenant_id = $1`, []any{p.TenantID}
	}
	return `v.tenant_id = $1 AND v.user_id = $2`, []any{p.TenantID, p.UserID}
}

// voiceMaySort reports whether p may sort a command said by user (D11):
// their own, or anyone's for those who manage the business.
func voiceMaySort(p *Principal, user uuid.UUID) bool {
	return user == p.UserID || p.Can(PermMemberManage)
}

// voiceMayFor sets what p may do with each command: sort it, and undo
// what it made only with the right to make that kind of record.
func voiceMayFor(p *Principal, vs []VoiceCommand) {
	for i := range vs {
		v := &vs[i]
		v.CanSort = voiceMaySort(p, v.By.ID)
		v.CanUndo = v.CanUndo && v.CanSort && p.Can(voiceUndoPerm[v.MadeKind])
	}
}

// voiceHearing limits a query to the commands p may play (D10): those
// voiceVisible lets them see, and the ones that made a record they can
// see (a sale, for whoever can see the business's sales).
func voiceHearing(p *Principal) (string, []any) {
	if p.Can(voiceSeeAll) || !p.Can(PermTableRead) {
		return voiceVisible(p)
	}
	return `v.tenant_id = $1 AND (v.user_id = $2 OR v.made_kind = 'sale')`, []any{p.TenantID, p.UserID}
}

func (s *Server) voiceGet(r *http.Request, id uuid.UUID) (VoiceCommand, error) {
	p := principalFrom(r.Context())
	var out VoiceCommand
	err := s.tx(r, func(tx pgx.Tx) error {
		where, args := voiceVisible(p)
		args = append(args, id)
		v, words, err := scanVoice(tx.QueryRow(r.Context(), `SELECT `+voiceCols+` FROM voice_commands v
			LEFT JOIN users u ON u.id = v.user_id WHERE `+where+` AND v.id = $`+strconv.Itoa(len(args)), args...))
		if err != nil {
			return err
		}
		out = v
		if err := s.openVoice(r.Context(), tx, p.TenantID, &out, words); err != nil {
			return err
		}
		one := []VoiceCommand{out}
		if err := s.voiceWithNotes(r.Context(), tx, p.TenantID, one); err != nil {
			return err
		}
		err = s.voiceWithUndo(r.Context(), tx, p.TenantID, one)
		voiceMayFor(p, one)
		out = one[0]
		return err
	})
	return out, err
}

// voiceList is GET /v1/voice/commands: ?ids= the ones the phone follows;
// ?tab=to_sort or all (the default), newest first, ?before= for more;
// with how many wait to be sorted.
func (s *Server) voiceList(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var ids []uuid.UUID
	for _, x := range strings.Split(q.Get("ids"), ",") {
		if x = strings.TrimSpace(x); x == "" {
			continue
		}
		id, err := uuid.Parse(x)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: ids are the commands' UUIDs", errBadRequest))
			return
		}
		ids = append(ids, id)
	}
	if len(ids) > 100 {
		s.fail(w, r, fmt.Errorf("%w: 100 ids at most", errBadRequest))
		return
	}
	var made *uuid.UUID
	if x := q.Get("made"); x != "" {
		id, err := uuid.Parse(x)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: made is a record's UUID", errBadRequest))
			return
		}
		made = &id
	}
	out := struct {
		Commands []VoiceCommand `json:"commands"`
		ToSort   int            `json:"to_sort"`
		// ToSortBy: how many of each wait (Today's row says which).
		ToSortBy map[string]int `json:"to_sort_by"`
		// SalesToday: the sales recorded by voice today (Today's Sales row).
		SalesToday int `json:"sales_by_voice_today"`
	}{Commands: []VoiceCommand{}, ToSortBy: map[string]int{}}
	err := s.tx(r, func(tx pgx.Tx) error {
		where, args := voiceVisible(p)
		if made != nil {
			where, args = voiceHearing(p)
		}
		n := func() string { return "$" + strconv.Itoa(len(args)) }
		rows, err := tx.Query(r.Context(), `SELECT CASE WHEN v.state = ANY ('{held,ready_to_pay,unsorted,waiting}') THEN v.state ELSE 'twice' END, count(*)
			FROM voice_commands v WHERE `+where+` AND (v.state = ANY ('{held,ready_to_pay,unsorted,waiting}') OR v.twice AND NOT v.twice_seen) GROUP BY 1`, args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var k string
			var c int
			if err := rows.Scan(&k, &c); err != nil {
				rows.Close()
				return err
			}
			out.ToSortBy[k] = c
			out.ToSort += c
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM voice_commands v WHERE `+where+
			` AND v.made_kind = 'sale' AND v.said_at >= date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'`, args...).Scan(&out.SalesToday); err != nil {
			return err
		}
		switch {
		case made != nil:
			args = append(args, *made)
			where += ` AND v.made_id = ` + n()
		case len(ids) > 0:
			args = append(args, ids)
			where += ` AND v.id = ANY (` + n() + `)`
		case q.Get("tab") == "to_sort":
			args = append(args, voiceToSort)
			where += ` AND (v.state = ANY (` + n() + `) OR v.twice AND NOT v.twice_seen)`
		case q.Get("tab") == "notes":
			where += ` AND v.state = 'note'`
		}
		if x := q.Get("parts_of"); x != "" {
			id, err := uuid.Parse(x)
			if err != nil {
				return fmt.Errorf("%w: parts_of is a command's UUID", errBadRequest)
			}
			args = append(args, id)
			where += ` AND (v.id = ` + n() + ` OR v.part_of = ` + n() + `)`
		}
		if x := q.Get("from_note"); x != "" {
			id, err := uuid.Parse(x)
			if err != nil {
				return fmt.Errorf("%w: from_note is a note's UUID", errBadRequest)
			}
			args = append(args, id)
			where += ` AND v.from_note = ` + n()
		}
		if about := q.Get("about"); about != "" {
			and, err := voiceNoteFilter(about, &args)
			if err != nil {
				return err
			}
			where += ` AND v.state = 'note'` + and
		}
		// A search reads further back: the words are sealed, and matched
		// once they are open.
		search := strings.TrimSpace(q.Get("q"))
		take := limit
		if search != "" {
			take = 500
		}
		if b, err := time.Parse(time.RFC3339Nano, q.Get("before")); err == nil {
			args = append(args, b)
			where += ` AND v.said_at < ` + n()
		}
		if who, err := uuid.Parse(q.Get("by")); err == nil {
			args = append(args, who)
			where += ` AND v.user_id = ` + n()
		}
		// Questions: messages to send and payments first (§25.3).
		order := `v.said_at DESC, v.id DESC`
		if q.Get("tab") == "to_sort" {
			order = `v.state NOT IN ('held', 'ready_to_pay'), ` + order
		}
		args = append(args, take)
		rows, err = tx.Query(r.Context(), `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id
			WHERE `+where+` ORDER BY `+order+` LIMIT `+n(), args...)
		if err != nil {
			return err
		}
		type row struct {
			v     VoiceCommand
			words map[string]any
		}
		got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			v, words, err := scanVoice(r)
			return row{v, words}, err
		})
		if err != nil {
			return err
		}
		var all []VoiceCommand
		for _, x := range got {
			if err := s.openVoice(r.Context(), tx, p.TenantID, &x.v, x.words); err != nil {
				return err
			}
			all = append(all, x.v)
		}
		if err := s.voiceWithNotes(r.Context(), tx, p.TenantID, all); err != nil {
			return err
		}
		for _, v := range all {
			if len(out.Commands) < limit && voiceMatches(v, search) {
				out.Commands = append(out.Commands, v)
			}
		}
		if err := s.voiceWithUndo(r.Context(), tx, p.TenantID, out.Commands); err != nil {
			return err
		}
		voiceMayFor(p, out.Commands)
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// voiceRecording is GET /v1/voice/commands/{id}/recording: the recording,
// to play (§14), for whoever may see the command.
func (s *Server) voiceRecording(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var path *string
	err = s.tx(r, func(tx pgx.Tx) error {
		where, args := voiceHearing(p)
		args = append(args, id)
		return tx.QueryRow(r.Context(), `SELECT coalesce(v.audio_path, (SELECT f.audio_path FROM voice_commands f WHERE f.id = v.part_of))
			FROM voice_commands v WHERE `+where+` AND v.id = $`+strconv.Itoa(len(args)), args...).Scan(&path)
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

// voiceForgetRecording is DELETE …/recording: the speaker or the owner
// deletes a recording; the command and its words stay (§14).
func (s *Server) voiceForgetRecording(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var path *string
	err = s.tx(r, func(tx pgx.Tx) error {
		args := []any{p.TenantID, id}
		who := ``
		if !p.Can(PermMemberManage) {
			who = ` AND user_id = $3`
			args = append(args, p.UserID)
		}
		// A part's recording is its first's: the one recording, deleted for
		// all of them.
		if err := tx.QueryRow(r.Context(), `SELECT coalesce(part_of, id) FROM voice_commands WHERE tenant_id = $1 AND id = $2`+who, args...).Scan(&id); err != nil {
			return err
		}
		args[1] = id
		if err := tx.QueryRow(r.Context(), `SELECT audio_path FROM voice_commands WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, args[:2]...).Scan(&path); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE voice_commands SET audio_path = NULL, audio_until = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, p.TenantID, id); err != nil {
			return err
		}
		return auditTx(r, tx, "voice.recording.delete", id.String(), nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.voiceAudio.Delete(id)
	if path != nil && s.Media != nil {
		if err := s.Media.Delete(r.Context(), p.TenantID, media.PrivateBucket, []string{*path}); err != nil {
			s.Logger.Warn("voice: deleting a recording", "err", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// voiceSortable loads a command p may sort, in one of states, for update.
func (s *Server) voiceSortable(r *http.Request, tx pgx.Tx, id uuid.UUID, states ...string) (voiceJob, error) {
	p := principalFrom(r.Context())
	where, args := voiceVisible(p)
	args = append(args, id)
	var j voiceJob
	var words map[string]any
	var state string
	err := tx.QueryRow(r.Context(), `SELECT v.id, v.tenant_id, v.user_id, v.state, v.words, v.said_at FROM voice_commands v WHERE `+where+
		` AND v.id = $`+strconv.Itoa(len(args))+` FOR UPDATE`, args...).Scan(&j.id, &j.tenant, &j.user, &state, &words, &j.saidAt)
	if err != nil {
		return j, err
	}
	if !voiceMaySort(p, j.user) {
		return j, fmt.Errorf("%w: only who said it, or who manages the business, sorts it", errForbidden)
	}
	if !slices.Contains(states, state) {
		return j, fmt.Errorf("%w: it is %s, not waiting for this", errConflict, strings.ReplaceAll(state, "_", " "))
	}
	if words != nil {
		w, err := s.Store.PII.OpenTx(r.Context(), tx, j.tenant, words)
		if err != nil {
			return j, err
		}
		j.words, _ = w.(string)
	}
	return j, nil
}

// voiceChangeWords is POST …/text {words}: the words put right by hand
// and read again, at no new transcription (§7).
func (s *Server) voiceChangeWords(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Words string `json:"words"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Words = strings.TrimSpace(in.Words)
	if in.Words == "" || utf8.RuneCountInString(in.Words) > voiceMaxTranscript {
		s.fail(w, r, fmt.Errorf("%w: words are 1 to %d characters", errBadRequest, voiceMaxTranscript))
		return
	}
	s.voiceSortAndRead(w, r, in.Words, false, "unsorted", "waiting", "held", "ready_to_pay", "nothing", "note")
}

func (s *Server) voiceSortAndRead(w http.ResponseWriter, r *http.Request, words string, yes bool, states ...string) {
	s.voiceSortAndReadAs(w, r, words, yes, false, states...)
}

func (s *Server) voiceSortAndReadAs(w http.ResponseWriter, r *http.Request, words string, yes, answered bool, states ...string) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var j voiceJob
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if j, err = s.voiceSortable(r, tx, id, states...); err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'heard', claimed_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2`, p.TenantID, id)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if words != "" {
		j.words = words
	}
	if j.words == "" {
		s.fail(w, r, fmt.Errorf("%w: nothing was heard to read", errConflict))
		return
	}
	// Read as the person who sorts it: their rights decide what is made.
	j.user, j.by, j.yes, j.answered = p.UserID, p.UserID, yes, answered
	j.changed = words != ""
	s.voiceReadWords(r.Context(), j)
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceMark sets a command's end by hand: nothing to do, don't send.
func (s *Server) voiceMark(w http.ResponseWriter, r *http.Request, to string, states ...string) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := s.voiceSortable(r, tx, id, states...); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = $3, sorted_by = $4, sorted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			p.TenantID, id, to, p.UserID)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceNothing is POST …/nothing: nothing to do; kept in All.
func (s *Server) voiceNothing(w http.ResponseWriter, r *http.Request) {
	s.voiceMark(w, r, "nothing", "unsorted", "waiting", "held", "ready_to_pay", "answered")
}

// voiceFilled is POST …/filled: Fill it in done, the record made by hand
// on its own page (§7); out of To sort, kept in All as Recorded.
func (s *Server) voiceFilled(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := s.voiceSortable(r, tx, id, "unsorted", "waiting"); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'recorded', line = 'Filled in by hand', reason = '', sorted_by = $3, sorted_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2`, p.TenantID, id, p.UserID)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceDontSend is POST …/dont-send: a held one let go.
func (s *Server) voiceDontSend(w http.ResponseWriter, r *http.Request) {
	s.voiceMark(w, r, "dont_send", "held")
}

// voiceSeen is POST …/seen: "said twice?" looked at.
func (s *Server) voiceSeen(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		where, args := voiceVisible(p)
		args = append(args, id)
		tag, err := tx.Exec(r.Context(), `UPDATE voice_commands v SET twice_seen = true, updated_at = now() WHERE `+where+` AND v.id = $`+strconv.Itoa(len(args)), args...)
		if err == nil && tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) voiceSettingsGet(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out voiceSettingsOut
	limit, err := s.voiceMonthLimit(r.Context(), p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out.Month.LimitMinutes = limit
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.voiceSettings, err = voiceSettingsTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		out.LearntKobo = voiceLearnt(r.Context(), tx, p.TenantID)
		return tx.QueryRow(r.Context(), `SELECT coalesce(sum(seconds), 0), count(*) FILTER (WHERE part_of IS NULL), count(DISTINCT user_id) FROM voice_commands
			WHERE tenant_id = $1 AND received_at >= date_trunc('month', now())`, p.TenantID).Scan(&out.Month.Seconds, &out.Month.Commands, &out.Month.People)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// voiceSettingsPut is PUT /v1/voice/settings: on or off, how long
// recordings are kept (30, 90 or 365 days), and the big figure (null:
// learnt, D21).
func (s *Server) voiceSettingsPut(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var body struct {
		On            bool   `json:"on"`
		AtOnce        *bool  `json:"at_once"`
		KeepDays      int    `json:"keep_days"`
		BigFigureKobo *int64 `json:"big_figure_kobo"`
		RemindEvening *bool  `json:"remind_evening"`
		BringBack     *bool  `json:"bring_back"`
	}
	if err := decodeBody(r, &body); err != nil {
		s.fail(w, r, err)
		return
	}
	in := voiceSettings{On: body.On, AtOnce: body.AtOnce == nil || *body.AtOnce, KeepDays: body.KeepDays, BigFigureKobo: body.BigFigureKobo,
		RemindEvening: body.RemindEvening == nil || *body.RemindEvening, BringBack: body.BringBack == nil || *body.BringBack}
	if in.KeepDays != 30 && in.KeepDays != 90 && in.KeepDays != 365 {
		s.fail(w, r, fmt.Errorf("%w: recordings are kept 30, 90 or 365 days", errBadRequest))
		return
	}
	if in.BigFigureKobo != nil && *in.BigFigureKobo <= 0 {
		s.fail(w, r, fmt.Errorf("%w: the big figure is more than nothing", errBadRequest))
		return
	}
	err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO tenant_voice_settings (tenant_id, voice_on, at_once, keep_days, big_figure_kobo, remind_evening, bring_back) VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (tenant_id) DO UPDATE SET voice_on = EXCLUDED.voice_on, at_once = EXCLUDED.at_once, keep_days = EXCLUDED.keep_days,
			  big_figure_kobo = EXCLUDED.big_figure_kobo, remind_evening = EXCLUDED.remind_evening, bring_back = EXCLUDED.bring_back, updated_at = now()`,
			p.TenantID, in.On, in.AtOnce, in.KeepDays, in.BigFigureKobo, in.RemindEvening, in.BringBack); err != nil {
			return err
		}
		// Recordings still kept follow the new keeping time, from when they
		// were answered or sorted, when they waited (§25.5).
		if _, err := tx.Exec(r.Context(), `UPDATE voice_commands SET audio_until = greatest(received_at, coalesce(sorted_at, received_at)) + make_interval(days => $2)
			WHERE tenant_id = $1 AND audio_path IS NOT NULL`, p.TenantID, in.KeepDays); err != nil {
			return err
		}
		return auditTx(r, tx, "voice.settings", p.TenantID.String(), map[string]any{"on": in.On, "at_once": in.AtOnce, "keep_days": in.KeepDays, "big_figure": in.BigFigureKobo != nil, "remind_evening": in.RemindEvening, "bring_back": in.BringBack})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

// --- reading, in the background ---

// voiceJob is a command being read.
type voiceJob struct {
	id, tenant, user uuid.UUID
	saidAt           time.Time
	audioPath        *string
	audioType        string
	words            string
	// by is who sorted it by hand (uuid.Nil when read as sent); yes, that
	// Send was tapped: every Yes the chat asks is said; changed, that the
	// words were put right by hand.
	by      uuid.UUID
	yes     bool
	changed bool
	// answered: read again with the answer to its question (§25.3); a
	// record made at once is not asked about again, unless a big figure.
	answered bool
	// part of parts: one of several things said in one recording (§27).
	part, parts int
	// quiet: a part read as first heard; its chat is told of all the
	// parts at once, in one message (voiceTellParts).
	quiet bool
}

// voiceDrain reads a person's commands in the order said, one at a time,
// until none is left; another reader already at it (here or on another
// server) is left to it.
func (s *Server) voiceDrain(ctx context.Context, tenant, user uuid.UUID) {
	for range 100 {
		if ctx.Err() != nil {
			return
		}
		j, ok, err := s.voiceClaim(ctx, tenant, user)
		if err != nil {
			s.Logger.Warn("voice: taking the next command", "err", err)
			return
		}
		if !ok {
			return
		}
		s.voiceRead(ctx, j)
	}
}

// voiceClaim takes the person's oldest command not read yet, when none of
// theirs is being read: one at a time, in the order said. One taken and
// never finished (a restart) is not read again, which could record it
// twice: it waits to be sorted.
func (s *Server) voiceClaim(ctx context.Context, tenant, user uuid.UUID) (voiceJob, bool, error) {
	var j voiceJob
	found := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('voice:' || $1::text || ':' || $2::text, 0))`, tenant, user); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'unsorted', reason = 'Not finished reading: check whether it was recorded', updated_at = now()
			WHERE tenant_id = $1 AND user_id = $2 AND state = 'heard' AND claimed_at <= now() - interval '3 minutes'`, tenant, user); err != nil {
			return err
		}
		var busy bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM voice_commands WHERE tenant_id = $1 AND user_id = $2 AND state = 'heard')`, tenant, user).Scan(&busy); err != nil || busy {
			return err
		}
		var typ *string
		var words map[string]any
		err := tx.QueryRow(ctx, `UPDATE voice_commands SET state = 'heard', claimed_at = now(), updated_at = now()
			WHERE id = (SELECT id FROM voice_commands WHERE tenant_id = $1 AND user_id = $2 AND state = 'received' ORDER BY said_at, id LIMIT 1)
			RETURNING id, said_at, audio_path, audio_type, words`, tenant, user).Scan(&j.id, &j.saidAt, &j.audioPath, &typ, &words)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if typ != nil {
			j.audioType = *typ
		}
		if words != nil {
			w, err := s.Store.PII.OpenTx(ctx, tx, tenant, words)
			if err != nil {
				return err
			}
			j.words, _ = w.(string)
		}
		j.tenant, j.user, found = tenant, user, true
		return nil
	})
	return j, found, err
}

// voiceEnd is what a command came to.
type voiceEnd struct {
	state, line, reason, action, madeKind string
	madeID                                *uuid.UUID
	words                                 string
	lang                                  lang.Tag
	// A note's links and day (§25.2); note, that it is one.
	links   []VoiceLink
	aboutOn *time.Time
	note    bool
	// What is asked, when it waits (§25.3).
	q voiceQuestion
	// fromNotes: the notes a question was answered from (§25.2).
	fromNotes []uuid.UUID
	// answer: a question's answer, kept for its page (§27).
	answer *VoiceAnswer
}

func (s *Server) voiceFinish(ctx context.Context, j voiceJob, e voiceEnd) {
	e.line, e.reason = voiceLine(e.line), voiceLine(e.reason)
	err := db.InTenantTx(context.WithoutCancel(ctx), s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		var sealed any
		if e.words != "" {
			env, err := s.Store.PII.SealTx(ctx, tx, j.tenant, "other", e.words)
			if err != nil {
				return err
			}
			sealed = env
		}
		var sortedBy any
		if j.by != uuid.Nil {
			sortedBy = j.by
		}
		var fromNotes any
		if len(e.fromNotes) > 0 {
			fromNotes = e.fromNotes
		}
		var choices any
		if len(e.q.choices) > 0 {
			choices = e.q.choices
		}
		_, err := tx.Exec(ctx, `UPDATE voice_commands SET state = $3, line = $4, reason = $5, action = nullif($6, ''), made_kind = nullif($7, ''), made_id = $8,
			ask = nullif($12, ''), question = nullif($13, ''), choices = $14, from_notes = $15,
			words = coalesce($9, words), language = coalesce(nullif($10, ''), language), sorted_by = coalesce($11, sorted_by),
			sorted_at = CASE WHEN $11::uuid IS NULL THEN sorted_at ELSE now() END, claimed_at = NULL, updated_at = now(),
			twice = $3 = 'recorded' AND EXISTS (SELECT 1 FROM voice_commands o WHERE o.tenant_id = $1 AND o.user_id = voice_commands.user_id AND o.id <> $2
			  AND o.state = 'recorded' AND o.line = $4 AND o.said_at BETWEEN voice_commands.said_at - interval '1 minute' AND voice_commands.said_at)
			WHERE tenant_id = $1 AND id = $2`,
			j.tenant, j.id, e.state, e.line, e.reason, e.action, e.madeKind, e.madeID, sealed, string(e.lang), sortedBy,
			e.q.ask, voiceLine(e.q.text), choices, fromNotes)
		if err != nil {
			return err
		}
		if err := s.voiceNoteTx(ctx, tx, j.tenant, j.id, e); err != nil {
			return err
		}
		if err := s.voiceAnswerTx(ctx, tx, j.tenant, j.id, e.answer); err != nil {
			return err
		}
		// The command's own conversation is done with: a Send reads the
		// words again.
		_, err = tx.Exec(ctx, `DELETE FROM chat_sessions WHERE tenant_id = $1 AND number = $2`, j.tenant, voiceAddr(j.id))
		return err
	})
	if err != nil {
		s.Logger.Error("voice: keeping what a command came to", "err", err)
		return
	}
	// Read as sent, from a chat: said back there (voice_chat.go). Sorted
	// by hand, whoever sorted it is told where they did.
	if j.by == uuid.Nil && !j.quiet {
		s.voiceTellChat(ctx, j.tenant, j.id)
	}
}

// voiceRead puts a command in words and reads it.
func (s *Server) voiceRead(ctx context.Context, j voiceJob) {
	if j.words == "" {
		words, reason := s.voiceHear(ctx, j)
		if words == "" {
			s.voiceFinish(ctx, j, voiceEnd{state: "unsorted", reason: reason, q: voiceAgain(reason)})
			return
		}
		j.words = words
	}
	s.voiceReadWords(ctx, j)
}

// voiceHear transcribes a command's recording: its words, or why none.
func (s *Server) voiceHear(ctx context.Context, j voiceJob) (string, string) {
	defer s.voiceAudio.Delete(j.id)
	if s.Voice == nil || s.Voice.Provider == nil {
		return "", "Voice isn't set up here yet: play it and fill it in"
	}
	var data []byte
	var mime string
	if a, ok := s.voiceAudio.Load(j.id); ok {
		data, mime = a.(voiceHeldAudio).data, a.(voiceHeldAudio).mime
	} else if j.audioPath != nil && s.Media != nil {
		var err error
		if data, _, err = s.Media.GetFile(ctx, j.tenant, *j.audioPath); err != nil {
			s.Logger.Warn("voice: reading a recording", "err", err)
			return "", "The recording could not be read"
		}
		mime = media.AudioType(data)
	}
	if len(data) == 0 {
		return "", "The recording was lost before it was read"
	}
	return s.voiceTranscribe(ctx, j.tenant, j.user, data, mime)
}

// voiceTranscribe puts a recording in words: its words, or why none.
func (s *Server) voiceTranscribe(ctx context.Context, tenant, user uuid.UUID, data []byte, mime string) (string, string) {
	if s.Voice == nil || s.Voice.Provider == nil {
		return "", "Voice isn't set up here yet: play it and fill it in"
	}
	audio := voice.Audio{Data: data, MimeType: mime, Prompt: s.voicePrompt(ctx, tenant, user)}
	// The person's language in their Taskiem chat, as a hint.
	if info, ok := lang.Lookup(s.chooseLang(ctx, tenant, webAddr(user), "").Tag); ok {
		audio.Language = info.Speech
	}
	tctx, cancel := context.WithTimeout(ctx, voiceTranscribeTimeout)
	got, err := s.Voice.Provider.Transcribe(tctx, audio)
	cancel()
	switch {
	case errors.Is(err, voice.ErrEmpty) || err == nil && strings.TrimSpace(got.Text) == "":
		return "", "Nothing was heard"
	case err != nil:
		s.Logger.Warn("voice: transcribing a command", "provider", s.Voice.Provider.Name(), "err", err)
		return "", "Not put in words: the speech service did not answer"
	}
	text := strings.TrimSpace(got.Text)
	if utf8.RuneCountInString(text) > voiceMaxTranscript {
		text = string([]rune(text)[:voiceMaxTranscript])
	}
	return text, ""
}

// voicePaymentLink finds the payment a chat's answer links to.
var voicePaymentLink = regexp.MustCompile(`/payments/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

// voiceReadWords reads a command's words as the Taskiem chat reads typed
// ones, and keeps what it came to.
func (s *Server) voiceReadWords(ctx context.Context, j voiceJob) {
	s.chatHooks()
	// Several things said at once (§27): each read as one of its own, in
	// the order said. Only as first heard: put right by hand or answered,
	// a thing is read as it is.
	if j.parts == 0 && j.by == uuid.Nil && !j.answered && !voiceNoteLead.MatchString(j.words) {
		if segs := s.voiceSplit(ctx, j); len(segs) > 1 {
			jobs, err := s.voiceMakeParts(ctx, j, segs)
			if err == nil {
				for _, pj := range jobs {
					pj.quiet = true
					s.voiceReadWords(ctx, pj)
				}
				if j.by == uuid.Nil {
					s.voiceTellParts(ctx, j.tenant, j.id)
				}
				return
			}
			s.Logger.Warn("voice: keeping the things said", "err", err)
		}
	}
	// The words kept are the ones read (put right by hand, or heard); the
	// numbers said in words are read as figures (§9.1).
	end := voiceEnd{words: j.words}
	j.words = understanding.SpokenNumbers(j.words)
	ch := &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}
	addr := voiceAddr(j.id)
	var madeKind string
	var madeID *uuid.UUID
	hold := false
	say := func(text string) (*chat, error) {
		c := &chat{ch: ch, addr: addr, in: whatsapp.Inbound{Type: "text", Text: text}, holdSend: hold}
		c.made = func(kind string, id uuid.UUID) { madeKind, madeID = kind, &id }
		return c, s.converse(ctx, c, j.user)
	}
	// What the words say, as the engine reads them, before anything is
	// done: it decides whether a Yes may be said for the person.
	kind, action, amount, rd := s.voiceKind(ctx, j, ch, addr)
	end.action = action
	// Said to be kept ("note…"), or no action read and nothing asked: a
	// note, or talk not meant for Taskiem (§25.2); never not understood.
	if said := voiceNoteLead.MatchString(j.words); said || kind == "" && !voiceIsQuestion(j.words) && !voiceHalfRecord(j.words) {
		if said {
			end.action = ""
		}
		s.voiceFinish(ctx, j, s.voiceKeep(ctx, j, end, said))
		return
	}
	// Asked of the notes ("what did Ada say about paying?"): answered from
	// them (§25.2).
	if (kind == "" || kind == "read") && voiceIsQuestion(j.words) && voiceAsksNotes(j.words) {
		s.voiceFinish(ctx, j, s.voiceFromNotes(ctx, j, end))
		return
	}
	// Asked about what they may not see: told so, never the figure (§10).
	if kind == "" {
		if vc, ok := s.voiceChatOf(ctx, j.tenant, j.user, ch, addr, j.words); ok {
			if no := s.voiceNotYours(ctx, vc, j.words); no != "" {
				end.state, end.line = "answered", no
				s.voiceFinish(ctx, j, end)
				return
			}
		}
	}
	// A question whose page has words of its own ("how did we do today")
	// is asked in them, so another reading ("how much <item>?") does not
	// take it (§27).
	asked := j.words
	if kind == "read" && rd.ok && rd.a.Opens == opensShow && rd.a.Shortcut != "" && len(rd.a.Fields) == 0 {
		asked = rd.a.Shortcut
	}
	c, err := say(asked)
	end.lang = c.lang.Tag
	if err != nil {
		s.Logger.Warn("voice: reading a command", "err", err)
		end.state, end.reason = "unsorted", "Could not be read just now: try Change the words"
		end.q = voiceQuestion{ask: "words", text: "I couldn't read this just now. Tell me again what you said?"}
		s.voiceFinish(ctx, j, end)
		return
	}
	said := ch.take()
	last := func() string {
		if len(said) == 0 {
			return ""
		}
		return said[len(said)-1]
	}
	notUnderstood := func() bool {
		nu := strings.TrimSpace(tr(c.lang.Tag, "wa.not_understood"))
		return slices.ContainsFunc(said, func(x string) bool { return nu != "" && strings.Contains(x, nu) })
	}
	// What a question was answered with is sure; a record half said and
	// now whole is read as that record.
	if j.answered && kind == "" && rd.ok && voiceAtOnce[rd.a.ID] {
		kind, action, end.action = "at_once", rd.a.ID, rd.a.ID
		for _, f := range rd.a.Fields {
			if k, ok := parseKobo(rd.er.Values[f.Key]); ok && f.Kind == "money" {
				amount = max(amount, k)
			}
		}
	}
	if kind == "unsure" && j.answered {
		kind = "at_once"
	}
	// A big figure is not sure (D21): it waits for a tap.
	if kind == "at_once" && !j.yes {
		big, atOnce := s.voiceBigFigure(ctx, j.tenant)
		switch {
		case !atOnce:
			// Record at once is off (§19): every record waits for a tap.
			kind = "waiting"
			end.reason = "Record at once is off: tap to record it"
		case amount > big:
			kind = "waiting"
			end.reason = "A big amount: check it was heard right"
		}
	}
	switch {
	case c.state == stateConfirming && (kind == "at_once" || kind == "pay" || j.yes):
		// Yes, for the person: at once, or because Send was tapped.
		for range voiceYesMax {
			if c, err = say("yes"); err != nil {
				break
			}
			said = append(said, ch.take()...)
			if c.state != stateConfirming {
				break
			}
		}
		switch {
		case err != nil:
			s.Logger.Warn("voice: saying yes", "err", err)
			end.state, end.reason = "unsorted", "Not finished: check whether it was recorded"
		case c.state != stateIdle:
			end.state, end.reason = "unsorted", last()
		case kind == "pay":
			end.state, end.line = "answered", last()
			if m := voicePaymentLink.FindStringSubmatch(strings.Join(said, "\n")); m != nil {
				id := uuid.MustParse(m[1])
				end.state, end.madeKind, end.madeID = "ready_to_pay", "payment", &id
			}
		case j.yes && kind == "held":
			end.state, end.line = "sent", last()
		default:
			end.state, end.line = "recorded", last()
		}
	case c.state == stateConfirming && kind == "held" && voiceHeldMakes[action] && !j.yes:
		// D12: the record is made at once, its message held for Send.
		hold = true
		c, err = say("yes")
		hold = false
		said = append(said, ch.take()...)
		switch {
		case err != nil:
			s.Logger.Warn("voice: making a held record", "err", err)
			end.state, end.reason = "unsorted", "Not finished: check whether it was made"
		case madeID != nil:
			end.state, end.madeKind, end.madeID = "held", madeKind, madeID
			end.line, end.reason = s.voiceHeldLine(ctx, j.tenant, madeKind, *madeID), "Not sent yet: Send, or Don't send"
		case c.state != stateIdle:
			end.state, end.reason = "unsorted", last()
		default:
			end.state, end.reason = "unsorted", "Not made: check it and fill it in"
		}
	case c.state == stateConfirming && kind == "held":
		end.state, end.line, end.reason = "held", last(), "Not sent yet: Send, or Don't send"
	case c.state == stateConfirming:
		end.state, end.line = "waiting", last()
		if end.reason == "" {
			end.reason = "Waiting for your tap"
		}
	case c.state != stateIdle:
		// Taskiem asked for more: a value missing or in doubt.
		end.state, end.reason = "unsorted", last()
	case notUnderstood() || len(said) == 0:
		end.state, end.reason = "unsorted", "Not understood"
	case kind == "pay":
		end.state, end.line = "answered", last()
		if m := voicePaymentLink.FindStringSubmatch(strings.Join(said, "\n")); m != nil {
			id := uuid.MustParse(m[1])
			end.state, end.madeKind, end.madeID = "ready_to_pay", "payment", &id
		}
	case kind == "at_once" && voiceReports[action] && madeID == nil:
		// Said to record, but nothing was: the chat said what it needs
		// ("not in your products yet, so it has no price"). A question,
		// never "recorded".
		end.state, end.reason = "unsorted", last()
	case kind == "at_once" || kind == "held" && j.yes:
		end.state, end.line = "recorded", last()
	case kind == "" && voiceHalfRecord(j.words):
		// A record half said ("spent on diesel"): what the chat said it
		// needs is why it waits, never an answer.
		end.state, end.reason = "unsorted", last()
	default:
		end.state, end.line = "answered", last()
	}
	if madeID != nil && end.madeID == nil && (end.state == "recorded" || end.state == "sent") {
		end.madeKind, end.madeID = madeKind, madeID
	}
	if end.state == "answered" && kind == "read" {
		end.answer = voiceAnswerFrom(action, said)
	}
	end.q = s.voiceAskFor(ctx, j, end, rd)
	s.voiceFinish(ctx, j, end)
}

// voiceChatOf is the person's chat in the business, as the reader asks it
// what words say (nothing is said to anyone).
func (s *Server) voiceChatOf(ctx context.Context, tenant, user uuid.UUID, ch chatChannel, addr, words string) (*chat, bool) {
	p, err := s.principalOf(ctx, tenant, user)
	if err != nil {
		return nil, false
	}
	tenants, err := s.tenantsOf(ctx, user)
	if err != nil {
		return nil, false
	}
	i := slices.IndexFunc(tenants, func(t tenantRef) bool { return t.ID == tenant })
	if i < 0 {
		return nil, false
	}
	c := &chat{ch: ch, addr: addr, p: p, tenant: tenants[i], tenants: tenants, in: whatsapp.Inbound{Type: "text", Text: words}}
	c.lang = s.chooseLang(ctx, tenant, addr, words)
	return c, true
}

// voiceKind reads what the words say before anything is done: at_once,
// held, pay, waiting (a change that waits for a tap), read, or "" (no
// action read); the action, and its amount in kobo when it has one.
func (s *Server) voiceKind(ctx context.Context, j voiceJob, ch chatChannel, addr string) (string, string, int64, voiceReading) {
	c, ok := s.voiceChatOf(ctx, j.tenant, j.user, ch, addr, j.words)
	if !ok {
		return "", "", 0, voiceReading{}
	}
	actions := s.chatActionsFor(ctx, c)
	plain := understanding.Read(j.words, understanding.Options{})
	said := engineSaid(plain, actions)
	if len(said) == 0 {
		return "", "", 0, voiceReading{}
	}
	er := engineRead(j.words, actions, understanding.Options{Known: s.chatKnown(ctx, c, knownKindsFor(said))})
	a, ok := chatActionByID(er.Action)
	if !ok {
		// Half said ("spent on diesel"): no action done, but the one it
		// says, with what it lacks, so the question asks for just that.
		if len(said) == 1 {
			values, miss, unsure, _ := engineValues(plain, said[0])
			for _, n := range chatIntents[said[0].ID].Needs {
				if values[n] == "" && !slices.Contains(miss, n) {
					miss = append(miss, n)
				}
			}
			half := engineReading{Action: said[0].ID, Values: values, Missing: miss, Unsure: unsure}
			if len(miss) > 0 || !j.answered {
				return "", "", 0, voiceReading{er: half, a: said[0], ok: true}
			}
			// Answered whole: what it says is read as said.
			er, a, ok = half, said[0], true
		}
		if !ok {
			return "", "", 0, voiceReading{er: er}
		}
	}
	rd := voiceReading{er: er, a: a, ok: true}
	var amount int64
	for _, f := range a.Fields {
		if f.Kind == "money" && er.Values[f.Key] != "" {
			if k, ok := parseKobo(er.Values[f.Key]); ok {
				amount = max(amount, k)
			}
		}
	}
	switch {
	case a.Does == doesShow:
		return "read", a.ID, amount, rd
	case voiceAtOnce[a.ID] && len(er.Unsure) == 0 && !er.forwarded:
		// A value missing is asked by the chat, which leaves it to sort;
		// one read in doubt is not said Yes to.
		return "at_once", a.ID, amount, rd
	case voiceAtOnce[a.ID]:
		return "unsure", a.ID, amount, rd
	case voiceHeld[a.ID]:
		return "held", a.ID, amount, rd
	case voicePay[a.ID]:
		return "pay", a.ID, amount, rd
	}
	return "waiting", a.ID, amount, rd
}

// voiceBigFigure is the amount over which a voice record waits for a tap
// (D21): the owner's, or ten times the business's usual sale over the
// last 90 days once it has 30, else ₦100,000.
func (s *Server) voiceBigFigure(ctx context.Context, tenant uuid.UUID) (int64, bool) {
	big, atOnce := int64(voiceBigFigureKobo), true
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		set, err := voiceSettingsTx(ctx, tx, tenant)
		if err != nil {
			return err
		}
		atOnce = set.AtOnce
		if set.BigFigureKobo != nil {
			big = *set.BigFigureKobo
			return nil
		}
		big = voiceLearnt(ctx, tx, tenant)
		return nil
	})
	if err != nil {
		s.Logger.Warn("voice: reading the big figure", "err", err)
	}
	return big, atOnce
}

// voiceLearnt is the big figure learnt from the business's sales (D21):
// ten times the usual sale once there are 30 in 90 days, else ₦100,000.
func voiceLearnt(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) int64 {
	var n int
	var median *float64
	err := tx.QueryRow(ctx, `SELECT count(*), percentile_cont(0.5) WITHIN GROUP (ORDER BY amount_kobo) FROM (
		SELECT amount_kobo FROM stock_sales WHERE tenant_id = $1 AND created_at > now() - interval '90 days' AND amount_kobo > 0 AND undone_at IS NULL
		ORDER BY created_at DESC LIMIT 1000) x`, tenant).Scan(&n, &median)
	if err == nil && n >= 30 && median != nil && *median > 0 {
		return int64(*median * 10)
	}
	return voiceBigFigureKobo
}

// voiceLine is a chat answer as one quiet line: its first lines, without
// the chat's marks, 200 characters at most.
func voiceLine(text string) string {
	text = strings.NewReplacer("*", "", "_", "", "~", "", "```", "").Replace(strings.TrimSpace(text))
	lines := strings.Split(text, "\n")
	var kept []string
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" {
			kept = append(kept, l)
		}
		if len(kept) == 2 {
			break
		}
	}
	text = strings.Join(kept, " · ")
	if utf8.RuneCountInString(text) > 200 {
		text = string([]rune(text)[:199]) + "…"
	}
	return text
}

// --- sweeps ---

// voiceSweep reads commands left unread (a restart, a busy server),
// tells people what is left to sort (voiceTell) and deletes recordings
// past their keeping time (§14), across businesses.
func (s *Server) voiceSweep(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id FROM taskiem_voice_unread()`)
	if err != nil {
		return err
	}
	type who struct{ tenant, user uuid.UUID }
	people, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (who, error) {
		var w who
		return w, r.Scan(&w.tenant, &w.user)
	})
	if err != nil {
		return err
	}
	for _, w := range people {
		s.background(ctx, "voice commands", func(ctx context.Context) { s.voiceDrain(ctx, w.tenant, w.user) })
	}
	rows, err = s.Store.Pool.Query(ctx, `SELECT tenant_id, id, audio_path FROM taskiem_voice_recordings_due()`)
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
	if err := s.voiceTell(ctx); err != nil {
		errs = append(errs, err)
	}
	for _, d := range dues {
		if s.Media != nil {
			if err := s.Media.Delete(ctx, d.tenant, media.PrivateBucket, []string{d.path}); err != nil {
				errs = append(errs, err)
				continue
			}
		}
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE voice_commands SET audio_path = NULL, audio_until = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, d.tenant, d.id)
			return err
		})
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

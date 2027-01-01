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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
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
	// voiceOverCap: recordings kept over the allowance, not read, a day for
	// one business; past it a recording is refused (429, voice_limit).
	voiceOverCap = 200
	// voiceMaxSeconds: a voice command is a minute at most, everywhere.
	voiceMaxSeconds = 60
	// voiceReadTimeout: how long one command's reading may take, read in
	// the background or sorted by hand.
	voiceReadTimeout = 2 * time.Minute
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

// voiceAudioKey is a recording held in memory: by its business and id,
// so the same id sent to another business is never taken for it.
type voiceAudioKey struct{ tenant, id uuid.UUID }

// voiceError is a refusal with a code the app acts on (other_business,
// voice_limit) besides its words.
type voiceError struct {
	status    int
	code, msg string
}

func (e *voiceError) Error() string { return e.msg }

// voiceFail answers err, with its code when it is a voiceError.
func (s *Server) voiceFail(w http.ResponseWriter, r *http.Request, err error) {
	var ve *voiceError
	if errors.As(err, &ve) {
		out := map[string]string{"error": ve.msg}
		if ve.code != "" {
			out["code"] = ve.code
		}
		writeJSON(w, ve.status, out)
		return
	}
	s.fail(w, r, err)
}

// The actions by what a voice command does with them (§6).
var (
	// Made at once: records of the business's own, messaging no one.
	voiceAtOnce = map[string]bool{
		"sales.sell": true, "stock.add": true, "stock.adjust": true, "stock.count": true,
		"money.cash": true, "money.spent": true, "owe.add": true, "owe.paid": true, "buying.got": true,
		"school.pay": true,
	}
	// Held: they would message a customer, a rider, someone else (D12).
	voiceHeld = map[string]bool{
		"money.invoice": true, "owe.send": true, "riders.give": true, "orders.move": true, "orders.refund": true,
		"saved.remind": true, "saved.share": true, "school.remind": true,
	}
	// Held whose record is made at once, only its message held (D12); the
	// others wait whole, record and message, for Send.
	voiceHeldMakes = map[string]bool{"money.invoice": true}
	// Records made at once that say what they made: one that made nothing
	// asks, never says it recorded.
	voiceReports = map[string]bool{"sales.sell": true, "money.cash": true, "money.spent": true, "owe.add": true, "owe.paid": true,
		"stock.add": true, "stock.adjust": true, "school.pay": true}
	// Money out: filled in, then the PIN (D3). bills.buy is airtime, data,
	// electricity and TV (VC1), read by the chat's own words
	// (airtime_chat.go, bills_chat.go), not an action of the menus.
	voicePay = map[string]bool{"pay.person": true, "pay.account": true, "pay.payroll": true, "buying.pay": true, "bills.buy": true}
)

// voiceChannel is a voice command's own conversation: what Taskiem says
// is kept as the command's answer, not sent anywhere, and not in the
// person's Taskiem chat. It is the web's in all else (menus as words).
type voiceChannel struct {
	webChannel
	mu   sync.Mutex
	said []string
	// see and seeQuery are the page a school word's answer opens and what
	// to open it on, when seeSet (chat_school_words.go).
	see, seeQuery string
	seeSet        bool
	// reminder is a school reminder's read-back, for a held command.
	reminder *VoiceReminder
	// asked is a question the chat asked with its choices, for the
	// command to ask with taps (a bill's company or plan, VC1).
	asked *voiceQuestion
	// taps are the last message's buttons, list rows or numbered menu, as
	// a question's taps (VC0 vc-ask-one): each pressed again on the
	// reading again.
	taps *voiceQuestion
	// model is the model's reading of the words, once (askModel).
	model *modelRead
	// meant: it read something to do, which the chat does
	// (voiceMeansCommand).
	meant bool
}

// voiceAsk keeps a question the chat asked of a voice reading, with its
// taps; false when c is not a voice reading.
func voiceAsk(c *chat, q voiceQuestion) bool {
	v, ok := c.ch.(*voiceChannel)
	if !ok {
		return false
	}
	v.mu.Lock()
	v.asked = &q
	v.mu.Unlock()
	return true
}

// takeAsked is the question the chat asked with taps, once.
func (v *voiceChannel) takeAsked() *voiceQuestion {
	v.mu.Lock()
	defer v.mu.Unlock()
	q := v.asked
	v.asked = nil
	return q
}

var _ chatChannel = (*voiceChannel)(nil)

func (v *voiceChannel) Send(_ context.Context, _ string, m whatsapp.Message) (string, error) {
	text := strings.TrimSpace(m.Text)
	if text == "" {
		return "", whatsapp.ErrNothingToSend
	}
	v.mu.Lock()
	v.said = append(v.said, text)
	v.taps = voiceTapsOf(m)
	v.mu.Unlock()
	return uuid.NewString(), nil
}

// voiceMenuLine is a numbered menu's line, as the chat writes one where
// it has no cards ("2. Ada Obi: owes ₦5,000").
var voiceMenuLine = regexp.MustCompile(`(?m)^\s*(\d{1,2})\.\s+(\S.*?)\s*$`)

// voiceTapsOf are a message's choices as a question's taps: its buttons,
// its list's rows (pressed again by their ids), or a numbered menu in
// its words (answered with the number); nil when it has none.
func voiceTapsOf(m whatsapp.Message) *voiceQuestion {
	q := &voiceQuestion{ask: "chat", text: strings.TrimSpace(m.Text)}
	for _, b := range m.Buttons {
		q.choices = append(q.choices, VoiceChoice{Label: b.Title, Value: "r:" + b.ID})
	}
	if m.List != nil {
		for _, sec := range m.List.Sections {
			for _, r := range sec.Rows {
				q.choices = append(q.choices, VoiceChoice{Label: r.Title, Value: "r:" + r.ID})
			}
		}
	}
	if len(q.choices) == 0 {
		lines := voiceMenuLine.FindAllStringSubmatch(m.Text, -1)
		if len(lines) >= 2 {
			for _, l := range lines {
				q.choices = append(q.choices, VoiceChoice{Label: l[2], Value: "t:" + l[1]})
			}
			// The question is the words before the menu.
			if i := strings.Index(m.Text, lines[0][0]); i > 0 {
				q.text = strings.TrimSpace(m.Text[:i])
			}
		}
	}
	if len(q.choices) == 0 || len(q.choices) > 10 {
		return nil
	}
	return q
}

// takeTaps are the last message's taps, once.
func (v *voiceChannel) takeTaps() *voiceQuestion {
	v.mu.Lock()
	defer v.mu.Unlock()
	q := v.taps
	v.taps = nil
	return q
}

// voiceKeepsStock reports whether the business keeps stock in Taskiem:
// stock words are only counts and losses where it does.
func (s *Server) voiceKeepsStock(ctx context.Context, tenant uuid.UUID) bool {
	if s.Stock == nil || !s.Stock.Ready() {
		return false
	}
	_, err := s.stockShopOf(ctx, tenant)
	return err == nil
}

// voiceAsksPerson reports whether the chat waits on a question only the
// person can answer, not a Yes to what was said: whether something new
// counted in is sold, or only used (VC4), and how an order is paid where
// the seller lets it be paid later (chat_order_send.go).
func voiceAsksPerson(c *chat) bool {
	if c == nil {
		return false
	}
	if pc := c.asksOrder(); pc != nil {
		return pc.Choose
	}
	return c.data.Shop != nil && c.data.Shop.Action == "stock_new"
}

// voiceToldOf starts as something asked for does, and tells instead:
// "close to 20 people came", "Mark came late".
var voiceToldOf = regexp.MustCompile(`(?i)^\s*(?:close\s+to|open\s+market|mark\s+(?:is|was|has|came|come|said|says|will|don|dey|did)|change\s+(?:is|was|remain|dey|don))\b`)

// voiceAsksDoing reports whether the words ask for something to be done.
func voiceAsksDoing(words string) bool {
	return voiceActionLead.MatchString(words) && !voiceToldOf.MatchString(words)
}

// voiceActionLead are words that start with what to do (VC0
// vc-not-note): never kept as a note; read by the chat, and asked about
// or continued in the chat when it does not do them.
var voiceActionLead = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:build|run|pay|send|transfer|buy|recharge|top\s*up|invoice|bill|count|add|record|remind|book|cancel|void|refund|give|order|sell|sold|spent|create|set\s*up` +
	// Asked for, whether or not Taskiem can do it (VT2): asked about,
	// never kept as if it were done.
	`|renew|upgrade|switch|change|find|share|approve|reject|hand\s+over|turn\s+o(?:n|ff)|show|make|remove|delete|undo|repeat|reverse` +
	`|sign\s+(?:me\s+)?(?:in|out)|open|close|reopen|move|mark|tell|ask|stop|start|increase|reduce|raise|hide|update|edit|publish|save` +
	`|deduct|accept|take|bank|pause|resume|unhide|restock|help|i\s+(?:need|want)\s+(?:help|to\s+talk))\b`)

// voiceUndoAsked: "undo that", "delete the last one", "cancel that sale".
var voiceUndoAsked = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:undo|reverse|(?:delete|remove|cancel)\s+(?:that|it|this|the\s+last))\b`)

// voiceHesitation is a sound made while thinking, never a word of what is
// said: "um so I sold 2 bags" sells no "um".
var voiceHesitation = regexp.MustCompile(`(?i)(^|[\s,.])(?:u+m+|u+h+|u+h+m+|e+r+m+|h+m+)(?:[,.]+)?(?:\s+so\b,?)?(\s|$)`)

// voiceTidy is what was said without its hesitations, to read; what is
// kept and shown is as it was said. Words that are only hesitation are
// left as they are.
func voiceTidy(words string) string {
	out := words
	for {
		next := voiceHesitation.ReplaceAllString(out, "$1$2")
		if next == out {
			break
		}
		out = next
	}
	out = strings.TrimLeft(strings.Join(strings.Fields(out), " "), ",. ")
	if out == "" {
		return words
	}
	return out
}

// voicePayroll are words that pay staff ("pay salaries", "run payroll").
var voicePayroll = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:pay|run|do)\s+(?:the\s+|my\s+|our\s+|this\s+month'?s\s+)?(?:staff\s+)?(?:salaries|salary|payroll|wages)\b`)

// voiceContinue is the tap that goes on with what was said in the
// person's chat with Taskiem (VC0, option B).
const voiceContinue = "continue"

// voiceReplyKey carries, on a reading again, the tap pressed on the
// chat's question: pressed after the words are said, as the person
// would have.
type voiceReplyKey struct{}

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
	r.Post("/voice/type", s.voiceType) // typing by voice (voice_type.go)
	r.Get("/voice/commands", s.voiceList)
	r.Get("/voice/commands/{id}/recording", s.voiceRecording)
	r.Delete("/voice/commands/{id}/recording", s.voiceForgetRecording)
	r.Post("/voice/commands/{id}/text", s.voiceChangeWords)
	r.Post("/voice/commands/{id}/nothing", s.voiceNothing)
	r.Post("/voice/commands/{id}/send", s.voiceSend)
	r.Post("/voice/commands/{id}/dont-send", s.voiceDontSend)
	r.Post("/voice/commands/{id}/seen", s.voiceSeen)
	r.Post("/voice/commands/{id}/shown", s.voiceShown) // how long it took (voice_measure.go)
	r.Post("/voice/commands/{id}/undo", s.voiceUndo)
	r.Post("/voice/commands/{id}/wrong", s.voiceWrong) // a rider's step (voice_riders.go)
	r.Post("/voice/commands/{id}/filled", s.voiceFilled)
	r.Post("/voice/commands/{id}/keep", s.voiceKeepNote)
	r.Post("/voice/commands/{id}/answer", s.voiceAnswer)
	r.Post("/voice/commands/{id}/make", s.voiceMakeFromNote)
	r.Post("/voice/commands/{id}/links", s.voiceLinks)
	r.Get("/voice/today", s.voiceToday)
	r.Get("/voice/names", s.voiceNames)
	r.Delete("/voice/commands/{id}", s.voiceDeleteNote)
	r.Post("/voice/commands/send", s.voiceSendAll)
	r.Get("/voice/settings", s.voiceSettingsGet)
	r.With(s.need(PermMemberManage), s.tenantWide).Put("/voice/settings", s.voiceSettingsPut)
}

// VoiceCommand is a voice command as the app shows it.
type VoiceCommand struct {
	// Continued: what was said went on in the person's chat with Taskiem
	// (VC0): web (the Taskiem chat in the app and on the web), whatsapp or
	// telegram; "" when not.
	Continued string    `json:"continued,omitempty"`
	ID        uuid.UUID `json:"id"`
	SaidAt    time.Time `json:"said_at"`
	State     string    `json:"state"`
	Words     string    `json:"words"`
	Line      string    `json:"line"`
	Reason    string    `json:"reason"`
	Where     string    `json:"where"`
	Action    string    `json:"action,omitempty"`
	Seconds   int       `json:"seconds"`
	By        voiceBy   `json:"by"`
	CanUndo   bool      `json:"can_undo"`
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
	// AllWords: on each of several things said in one recording, the whole
	// recording's words as heard (§27).
	AllWords string `json:"all_words,omitempty"`
	// Answer: a question's answer, its figure and page (§27).
	Answer *VoiceAnswer `json:"answer,omitempty"`
	// Reminder: a school reminder (school.remind), to whom and as it will
	// go; kept sealed with what the command came to.
	Reminder *VoiceReminder `json:"reminder,omitempty"`
	// Delivery: a rider's step said by voice (V6): the delivery it moved,
	// or asks about (ask delivery or cash), or waits on for its photo
	// (state needs_photo, DeliveryRef its reference). Wrong: Wrong one?
	// may be sent (POST …/wrong); a rider's step has no Undo.
	Delivery    *VoiceDelivery `json:"delivery,omitempty"`
	DeliveryRef string         `json:"delivery_ref,omitempty"`
	Wrong       bool           `json:"wrong"`
	// AmountKobo: a payment said, how much it is.
	AmountKobo int64 `json:"amount_kobo,omitempty"`
	// PayAsk: what a payment said still needs (pay_ask.go).
	PayAsk *VoicePayAsk `json:"pay_ask,omitempty"`
	// Payment: how the payment it made stands now (voice_pay.go).
	Payment   *voicePayment  `json:"payment,omitempty"`
	answerRaw map[string]any `json:"-"`
	// saidRaw, allRaw: what it came to and the recording's words, sealed;
	// opened by openVoice.
	saidRaw map[string]any `json:"-"`
	allRaw  map[string]any `json:"-"`
}

type voiceBy struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// voiceToSort are the states that wait for someone (the To sort tab).
var voiceToSort = []string{"held", "ready_to_pay", "unsorted", "waiting", "needs_photo"}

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
	// Customers: customers' and parents' voice notes and questions
	// (§36): their own questions answered at once (on by default), and
	// how long their recordings are kept (30 days unless chosen).
	Customers voiceCustomers `json:"customers"`
}

type voiceCustomers struct {
	AnswerAtOnce bool `json:"answer_at_once"`
	KeepDays     int  `json:"keep_days"`
}

// voiceSettingsOut is the settings as Settings › Voice shows them: with
// the big figure learnt and the month's use.
type voiceSettingsOut struct {
	voiceSettings
	LearntKobo int64 `json:"big_figure_learnt_kobo"`
	// Month is the month's use, only for who manages the business (A4).
	Month *voiceMonth `json:"month,omitempty"`
	// Available: a speech service is set up here; the microphone shows
	// only when on and available. CanLanguages: this person may open
	// Settings › Voice › Hearing › Languages.
	Available    bool `json:"available"`
	CanLanguages bool `json:"can_languages"`
}

type voiceMonth struct {
	Seconds  int `json:"seconds"`
	Commands int `json:"commands"`
	People   int `json:"people"`
	// LimitMinutes is the plan's minutes a month (0: no limit).
	LimitMinutes int `json:"limit_minutes"`
}

func voiceSettingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (voiceSettings, error) {
	v := voiceSettings{On: true, AtOnce: true, KeepDays: 90, RemindEvening: true, BringBack: true, Customers: voiceCustomers{AnswerAtOnce: true, KeepDays: 30}}
	err := tx.QueryRow(ctx, `SELECT voice_on, at_once, keep_days, big_figure_kobo, remind_evening, bring_back, customer_answers, customer_keep_days FROM tenant_voice_settings WHERE tenant_id = $1`, tenant).
		Scan(&v.On, &v.AtOnce, &v.KeepDays, &v.BigFigureKobo, &v.RemindEvening, &v.BringBack, &v.Customers.AnswerAtOnce, &v.Customers.KeepDays)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, nil
	}
	return v, err
}

// voiceAdd is POST /v1/voice/commands: one recording, as a multipart form
// (file; id, a UUID the phone made; said_at; where; seconds, a hint only;
// tenant_id, the business it was said in). Stored first and answered at
// once; read after. The same id again answers the command as it is now,
// storing nothing twice; another's id is refused, nothing stored.
//
// Refused for good, so the app lets it go: 400 (too long, its length not
// readable, the form wrong), 413 (too big), 415 (not a recording). Every
// other answer the app keeps it and sends it again.
func (s *Server) voiceAdd(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, voiceMaxBytes+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // the body is bounded by MaxBytesReader above
		if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
			s.voiceFail(w, r, voiceTooBig)
			return
		}
		s.fail(w, r, fmt.Errorf("%w: send the recording as a multipart form with a file field", errBadRequest))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	// Said in another business (A1): the app keeps it for that business;
	// nothing is stored here.
	if x := strings.TrimSpace(r.FormValue("tenant_id")); x != "" {
		t, err := uuid.Parse(x)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: tenant_id is the business's UUID", errBadRequest))
			return
		}
		if t != p.TenantID {
			s.voiceFail(w, r, &voiceError{status: http.StatusConflict, code: "other_business",
				msg: "This was said in another business: it is sent when that business is open"})
			return
		}
	}
	id, err := uuid.Parse(r.FormValue("id"))
	if err != nil || id == uuid.Nil {
		s.fail(w, r, fmt.Errorf("%w: id is the recording's own UUID", errBadRequest))
		return
	}
	// Already here: the same answer, nothing stored twice. Another
	// person's: refused, nothing stored.
	owner, err := s.voiceIDOwner(r, id)
	switch {
	case err != nil:
		s.fail(w, r, err)
		return
	case owner == p.UserID:
		got, err := s.voiceGet(r, id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusAccepted, got)
		return
	case owner != uuid.Nil:
		s.voiceFail(w, r, voiceIDTaken)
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
	ownApp, forwarded := false, false
	if from, ok := r.Context().Value(voiceChatKey{}).(voiceChatFrom); ok {
		channel, chatChannel, chatAddr = from.channel, &from.channel, &from.addr
		ownApp, forwarded = from.ownApp, from.forwarded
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
	mime, seconds, err := s.voiceMeasure(data, r.FormValue("seconds"))
	if err != nil {
		s.voiceFail(w, r, err)
		return
	}
	limit, err := s.voiceMonthLimit(r.Context(), p.TenantID)
	if err != nil {
		s.fail(w, r, err)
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
	// The recording first, in the business's own private storage (§14),
	// cleaned of its tags: the command is made only once it is kept, with
	// its place, so a command never stands without its recording, and an
	// upload that fails leaves nothing here and the app still holding it
	// (VF3 vf-store-first). A second upload of the same id meanwhile finds
	// no command yet, stores its own copy, and lets it go when the first
	// made the command.
	var stored *media.File
	if s.Media != nil {
		f, err := s.Media.PutChatFile(r.Context(), p.TenantID, data)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		stored = &f
	}
	letGo := func() {
		if stored == nil {
			return
		}
		if derr := s.Media.Delete(context.WithoutCancel(r.Context()), p.TenantID, media.PrivateBucket, []string{stored.Path}); derr != nil {
			s.Logger.Warn("voice: deleting a recording not kept", "err", derr)
		}
	}
	// D13: on for the business. D14: within the person's day and the
	// business's month, checked and kept at once (one at a time for a
	// business); over either, the recording is still kept, to play and
	// fill in by hand (§18), and is not read; past the day's cap of those,
	// refused.
	var set voiceSettings
	var over string
	errHere := errors.New("already here")
	err = s.tx(r, func(tx pgx.Tx) error {
		var overToday int
		var err error
		if set, over, overToday, err = voiceAllowanceTx(r.Context(), tx, p.TenantID, p.UserID, seconds, limit); err != nil {
			return err
		}
		if !set.On {
			return &voiceError{status: http.StatusConflict, msg: voiceOffFor(p)}
		}
		if over != "" && overToday >= voiceOverCap {
			return &voiceError{status: http.StatusTooManyRequests, code: "voice_limit", msg: "No more voice can be kept today: try again tomorrow"}
		}
		state := "received"
		var ask *string
		if over != "" {
			state = "unsorted"
			q := voiceAgain(over)
			ask = &q.ask
		}
		var path, ptype *string
		if stored != nil {
			path, ptype = &stored.Path, &stored.Type
		}
		tag, err := tx.Exec(r.Context(), `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, seconds, bytes, state, ask, chat_channel, chat_addr,
				own_app, forwarded, over, audio_path, audio_type, audio_until)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17,
				CASE WHEN $16::text IS NULL THEN NULL ELSE now() + make_interval(days => $18) END)
			ON CONFLICT (id) DO NOTHING`,
			id, p.TenantID, p.UserID, channel, where, saidAt, seconds, len(data), state, ask, chatChannel, chatAddr, ownApp, forwarded, over != "",
			path, ptype, set.KeepDays)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// Made meanwhile: by this person's own upload of it (the same
			// answer), else another business's or person's (nothing kept).
			if o, err := s.voiceIDOwnerTx(r.Context(), tx, p.TenantID, id); err == nil && o == p.UserID {
				return errHere
			}
			return voiceIDTaken
		}
		if over != "" {
			q := voiceAgain(over)
			return s.voiceSetSaidTx(r.Context(), tx, p.TenantID, id, voiceSaid{Reason: over, Question: q.text})
		}
		return nil
	})
	if errors.Is(err, errHere) {
		letGo()
		got, err := s.voiceGet(r, id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusAccepted, got)
		return
	}
	if err != nil {
		letGo()
		s.voiceFail(w, r, err)
		return
	}
	if over == "" {
		s.voiceAudio.Store(voiceAudioKey{p.TenantID, id}, voiceHeldAudio{data: data, mime: mime})
	}
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if over != "" {
		writeJSON(w, http.StatusAccepted, got)
		return
	}
	tenant, user := p.TenantID, p.UserID
	s.background(r.Context(), "voice commands", func(ctx context.Context) { s.voiceDrain(ctx, tenant, user) })
	writeJSON(w, http.StatusAccepted, got)
}

var (
	voiceTooBig  = &voiceError{status: http.StatusRequestEntityTooLarge, code: "too_large", msg: "the recording is too big: 2 MB at most"}
	voiceIDTaken = &voiceError{status: http.StatusConflict, code: "id_taken", msg: "that id is another recording's: send it as a new one"}
)

// voiceIDOwner is who sent the command with this id in the business, or
// uuid.Nil when none did.
func (s *Server) voiceIDOwner(r *http.Request, id uuid.UUID) (uuid.UUID, error) {
	var owner uuid.UUID
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		owner, err = s.voiceIDOwnerTx(r.Context(), tx, principalFrom(r.Context()).TenantID, id)
		return err
	})
	return owner, err
}

// voiceIDOwnerTx is who said a command of this business (uuid.Nil: none
// here; another business's is not seen).
func (s *Server) voiceIDOwnerTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (uuid.UUID, error) {
	var owner uuid.UUID
	err := tx.QueryRow(ctx, `SELECT user_id FROM voice_commands WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return owner, err
}

// voiceMeasure checks a recording (a voice command, or an answer by voice)
// as the server takes it (A3): sound, 2 MB and a minute at most, its
// length read from the file itself; the length said with it (hint) only
// ever counts more. Its type, and the seconds it counts.
func (s *Server) voiceMeasure(data []byte, hint string) (string, int, error) {
	if len(data) > voiceMaxBytes {
		return "", 0, voiceTooBig
	}
	mime := media.AudioType(data)
	if mime == "" {
		return "", 0, &voiceError{status: http.StatusUnsupportedMediaType, code: "not_audio", msg: "send a recording (M4A, WebM, Ogg or MP3)"}
	}
	most := voiceMaxSeconds * time.Second
	if s.Voice != nil {
		most = min(most, s.Voice.Limits.WithDefaults().MaxDuration)
	}
	dur, ok := voice.Duration(data, mime)
	if !ok {
		return "", 0, &voiceError{status: http.StatusBadRequest, code: "length_unknown", msg: "the recording's length could not be read: send it again"}
	}
	// A recorder stopped at the minute writes a moment more.
	if dur > most+time.Second {
		return "", 0, &voiceError{status: http.StatusBadRequest, code: "too_long", msg: fmt.Sprintf("Nothing was recorded: one recording is %d seconds at most. Say it again in shorter parts", int(most/time.Second))}
	}
	seconds := int((dur + time.Second - 1) / time.Second)
	if n, err := strconv.Atoi(strings.TrimSpace(hint)); err == nil && n > seconds {
		seconds = n
	}
	return mime, max(0, min(seconds, voiceMaxSeconds)), nil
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
	v.part, v.parts, v.part_of, v.answer, v.said, coalesce(v.all_words, (SELECT f.all_words FROM voice_commands f WHERE f.id = v.part_of))`

// scanVoice reads a command's row; its words are opened after
// (openVoice), once the rows are closed.
func scanVoice(row pgx.Row) (VoiceCommand, map[string]any, error) {
	var v VoiceCommand
	var words map[string]any
	var about *time.Time
	err := row.Scan(&v.ID, &v.SaidAt, &v.State, &words, &v.Line, &v.Reason, &v.Where, &v.Action, &v.Seconds,
		&v.By.ID, &v.By.Name, &v.HasRecording, &v.Twice, &v.TwiceSeen, &v.MadeKind, &v.MadeID, &v.SortedAt, &about,
		&v.Ask, &v.Question, &v.Choices, &v.FromNotes, &v.FromNote, &v.Part, &v.Parts, &v.PartOf, &v.answerRaw, &v.saidRaw, &v.allRaw)
	v.AboutOn = voiceAboutDay(about)
	return v, words, err
}

// openVoice opens a command's sealed words, what it came to, and the
// whole recording's words for one of several things said.
func (s *Server) openVoice(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, v *VoiceCommand, words map[string]any) error {
	if err := s.openAnswer(ctx, tx, tenant, v); err != nil {
		return err
	}
	if raw := v.saidRaw; raw != nil {
		v.saidRaw = nil
		said, err := s.openSaid(ctx, tx, tenant, raw)
		if err != nil {
			return err
		}
		v.Line, v.Reason, v.Question, v.Choices = said.Line, said.Reason, said.Question, said.Choices
		v.Continued = said.Continued
		v.Reminder = said.Reminder
		v.AmountKobo = said.AmountKobo
		if v.State == "unsorted" {
			v.PayAsk = said.PayAsk.shown()
		}
		v.Delivery = said.Delivery
		v.Wrong = voiceWrongOpen(*v)
		if v.State == "needs_photo" && v.Delivery != nil {
			v.DeliveryRef = v.Delivery.Ref
		}
	}
	if raw := v.allRaw; raw != nil {
		v.allRaw = nil
		if v.Parts > 1 {
			all, err := s.Store.PII.OpenTx(ctx, tx, tenant, raw)
			switch {
			case errors.Is(err, pii.ErrErased):
				v.AllWords = pii.Erased
			case err != nil:
				return err
			default:
				v.AllWords, _ = all.(string)
			}
		}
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

// voiceSaid is what a command came to, kept sealed as its words are (it
// names customers, and says what notes said): its line, why it waits, and
// its question with the question's choices.
type voiceSaid struct {
	Line     string        `json:"line,omitempty"`
	Reason   string        `json:"reason,omitempty"`
	Question string        `json:"question,omitempty"`
	Choices  []VoiceChoice `json:"choices,omitempty"`
	// Reminder: a school reminder held for Send (chat_school_words.go).
	Reminder *VoiceReminder `json:"reminder,omitempty"`
	// Delivery: a rider's delivery it moved or waits on (voice_riders.go).
	Delivery *VoiceDelivery `json:"delivery,omitempty"`
	// Continued: what was said went on in the person's chat with Taskiem
	// (VC0, option B): "web" (the Taskiem chat in the app and on the web),
	// or the chat it came from ("whatsapp", "telegram").
	Continued string `json:"continued,omitempty"`
	// As are the words it was read as, when they are not those said: what a
	// correction is put in (VT4).
	As string `json:"as,omitempty"`
	// Found is the command of the order, rider or booking it was found to
	// be of (voice_named.go): what Yes and Send do, whatever has come or
	// gone since.
	Found string `json:"found,omitempty"`
	// Follow is what it says of an earlier one (voice_follow.go).
	Follow *voiceFollow `json:"follow,omitempty"`
	// Asked is the chat's question as it asked it, and Replies the answers
	// to those before it: given again when the words are (voice_replies.go).
	Asked   string       `json:"asked,omitempty"`
	Replies []voiceReply `json:"replies,omitempty"`
	// AI is Taskiem's command of what the model read (voice_ai.go): what
	// Yes does, and an answer completes.
	AI string `json:"ai,omitempty"`
	// Tongue is the language AI was read from (voice_tongues.go).
	Tongue string `json:"tongue,omitempty"`
	// Unsure are the words the speech service was not sure of, and Took the
	// names taken for the business's own (voice_heard.go): what is asked of
	// it does not make either sure.
	Unsure []string    `json:"unsure,omitempty"`
	Took   []voiceTook `json:"took,omitempty"`
	// AmountKobo: a payment asked about, how much it is.
	AmountKobo int64 `json:"amount_kobo,omitempty"`
	// PayAsk: what a payment waits for (pay_ask.go).
	PayAsk *payAsk `json:"pay_ask,omitempty"`
}

// openSaid opens what a command came to; erased, its line says so.
func (s *Server) openSaid(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, raw map[string]any) (voiceSaid, error) {
	x, err := s.Store.PII.OpenTx(ctx, tx, tenant, raw)
	if errors.Is(err, pii.ErrErased) {
		return voiceSaid{Line: pii.Erased}, nil
	}
	if err != nil {
		return voiceSaid{}, err
	}
	b, err := json.Marshal(x)
	if err != nil {
		return voiceSaid{}, err
	}
	var out voiceSaid
	return out, json.Unmarshal(b, &out)
}

// voiceSaidTx reads what a command came to: sealed, or, kept before it was
// sealed, as it is.
func (s *Server) voiceSaidTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (voiceSaid, error) {
	var raw map[string]any
	var out voiceSaid
	err := tx.QueryRow(ctx, `SELECT said, line, reason, coalesce(question, ''), choices FROM voice_commands WHERE tenant_id = $1 AND id = $2`, tenant, id).
		Scan(&raw, &out.Line, &out.Reason, &out.Question, &out.Choices)
	if err != nil || raw == nil {
		return out, err
	}
	return s.openSaid(ctx, tx, tenant, raw)
}

// voiceSetSaidTx keeps what a command came to, sealed; nothing of it in
// the plain columns.
func (s *Server) voiceSetSaidTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, said voiceSaid) error {
	said.Line, said.Reason, said.Question = voiceLine(said.Line), voiceLine(said.Reason), voiceLine(said.Question)
	var env any
	if said.Line != "" || said.Reason != "" || said.Question != "" || len(said.Choices) > 0 || said.Reminder != nil || said.Delivery != nil || said.Continued != "" ||
		said.As != "" || said.Follow != nil || said.AI != "" || said.PayAsk != nil || len(said.Unsure)+len(said.Took) > 0 {
		e, err := s.Store.PII.SealTx(ctx, tx, tenant, "other", said)
		if err != nil {
			return err
		}
		env = e
	}
	_, err := tx.Exec(ctx, `UPDATE voice_commands SET said = $3, line = '', reason = '', question = NULL, choices = NULL, unsealed = false, updated_at = now()
		WHERE tenant_id = $1 AND id = $2`, tenant, id, env)
	return err
}

// voiceSealOld seals what commands kept before the change came to (their
// line, why they wait, their question and its choices), a few hundred at a
// time, so no customer's name or note stays plain.
func (s *Server) voiceSealOld(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, id FROM taskiem_voice_unsealed()`)
	if err != nil {
		return err
	}
	type old struct{ tenant, id uuid.UUID }
	olds, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (old, error) {
		var o old
		return o, r.Scan(&o.tenant, &o.id)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, o := range olds {
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{o.tenant}, func(tx pgx.Tx) error {
			var raw map[string]any
			var said voiceSaid
			err := tx.QueryRow(ctx, `SELECT said, line, reason, coalesce(question, ''), choices FROM voice_commands
				WHERE tenant_id = $1 AND id = $2 AND unsealed FOR UPDATE`, o.tenant, o.id).
				Scan(&raw, &said.Line, &said.Reason, &said.Question, &said.Choices)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			if raw != nil {
				// Sealed since: only the plain copy is left to clear.
				_, err := tx.Exec(ctx, `UPDATE voice_commands SET line = '', reason = '', question = NULL, choices = NULL, unsealed = false
					WHERE tenant_id = $1 AND id = $2`, o.tenant, o.id)
				return err
			}
			return s.voiceSetSaidTx(ctx, tx, o.tenant, o.id, said)
		})
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// voiceVisible limits a query to what p may see: their own commands, or
// everyone's for those who may check the business's records.
func voiceVisible(p *Principal) (string, []any) {
	if p.Can(voiceSeeAll) {
		return `v.tenant_id = $1`, []any{p.TenantID}
	}
	return `v.tenant_id = $1 AND v.user_id = $2`, []any{p.TenantID, p.UserID}
}

// voiceSortableBy limits a query on v further to what p may sort: their
// own, or anyone's for those who manage the business (D11).
func voiceSortableBy(p *Principal, args *[]any) string {
	if p.Can(PermMemberManage) {
		return ``
	}
	*args = append(*args, p.UserID)
	return ` AND v.user_id = $` + strconv.Itoa(len(*args))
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
		if v.By.ID != p.UserID {
			// It goes on in the chat of who said it, never another's.
			v.Choices = slices.DeleteFunc(v.Choices, func(c VoiceChoice) bool { return c.Value == voiceContinue })
		}
	}
}

// voiceHearKinds are the records whose command one may play for having
// the right to see that kind of record (D10): sales and stock for who
// sees the business's tables, money, debts and invoices for who sees its
// invoices.
var voiceHearKinds = []struct{ perm, kinds string }{
	{PermTableRead + "|" + PermTableEdit, "sale stock"},
	{PermInvoiceRead + "|" + PermInvoiceManage, "money debt debt_payment invoice"},
}

// voiceHearing limits a query to the commands p may play (D10): those
// voiceVisible lets them see, and the ones that made a record of a kind
// they can see. Only a recording of one thing: one of several things said
// plays the whole recording, so it plays only to who said it and those
// who see everyone's.
func voiceHearing(p *Principal) (string, []any) {
	if p.Can(voiceSeeAll) {
		return voiceVisible(p)
	}
	var kinds []string
	for _, k := range voiceHearKinds {
		if p.Can(k.perm) {
			kinds = append(kinds, strings.Fields(k.kinds)...)
		}
	}
	if len(kinds) == 0 {
		return voiceVisible(p)
	}
	return `v.tenant_id = $1 AND (v.user_id = $2 OR v.made_kind = ANY ($3) AND v.parts = 1 AND v.part_of IS NULL)`, []any{p.TenantID, p.UserID, kinds}
}

// voiceGet is a command as the app shows it, to one who may see it.
func (s *Server) voiceGet(r *http.Request, id uuid.UUID) (VoiceCommand, error) {
	return s.voiceGetAs(r, id, false)
}

// voiceGetAs is voiceGet; hearing, also to one who may only play it (A11).
func (s *Server) voiceGetAs(r *http.Request, id uuid.UUID, hearing bool) (VoiceCommand, error) {
	p := principalFrom(r.Context())
	var out VoiceCommand
	err := s.tx(r, func(tx pgx.Tx) error {
		where, args := voiceVisible(p)
		if hearing {
			where, args = voiceHearing(p)
		}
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
		// What waits to be sorted: only what this person may sort.
		where, args := voiceVisible(p)
		where += voiceSortableBy(p, &args)
		rows, err := tx.Query(r.Context(), `SELECT CASE WHEN v.state = 'held' AND v.action = 'auto.run' THEN 'to_run'
				WHEN v.state = ANY ('{held,ready_to_pay,unsorted,waiting}') THEN v.state ELSE 'twice' END, count(*)
			FROM voice_commands v WHERE `+where+voicePayStillWaits+` AND (v.state = ANY ('{held,ready_to_pay,unsorted,waiting}') OR v.twice AND NOT v.twice_seen) GROUP BY 1`, args...)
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
		// What follows the record a command made, and the ones the app
		// follows, are also for one who may only play them (A11).
		where, args = voiceVisible(p)
		if made != nil || len(ids) > 0 {
			where, args = voiceHearing(p)
		}
		n := func() string { return "$" + strconv.Itoa(len(args)) }
		// Today's sales by voice: those still standing, never one undone.
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM voice_commands v WHERE `+where+
			` AND v.made_kind = 'sale' AND v.state <> 'undone' AND v.said_at >= `+voiceDayStart+`
			AND EXISTS (SELECT 1 FROM stock_sales x WHERE x.tenant_id = v.tenant_id AND x.id = v.made_id AND x.undone_at IS NULL)`, args...).Scan(&out.SalesToday); err != nil {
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
			where += voicePayStillWaits + ` AND (v.state = ANY (` + n() + `) OR v.twice AND NOT v.twice_seen)`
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
		if b, err := time.Parse(time.RFC3339Nano, q.Get("before")); err == nil {
			args = append(args, b)
			where += ` AND v.said_at < ` + n()
		}
		if who, err := uuid.Parse(q.Get("by")); err == nil {
			args = append(args, who)
			where += ` AND v.user_id = ` + n()
		}
		// A search reads back as far as it must, a batch at a time: the
		// words are sealed, and matched once they are open.
		search := strings.TrimSpace(q.Get("q"))
		take := limit
		// Questions: messages to send and payments first (§25.3).
		order := `v.said_at DESC, v.id DESC`
		if search != "" {
			take = 200
		} else if q.Get("tab") == "to_sort" {
			order = `v.state NOT IN ('held', 'ready_to_pay'), ` + order
		}
		type row struct {
			v     VoiceCommand
			words map[string]any
		}
		var after *row
		for {
			at := slices.Clone(args)
			w := where
			if after != nil {
				at = append(at, after.v.SaidAt, after.v.ID)
				w += ` AND (v.said_at, v.id) < ($` + strconv.Itoa(len(at)-1) + `, $` + strconv.Itoa(len(at)) + `)`
			}
			at = append(at, take)
			rows, err := tx.Query(r.Context(), `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id
				WHERE `+w+` ORDER BY `+order+` LIMIT $`+strconv.Itoa(len(at)), at...)
			if err != nil {
				return err
			}
			got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
				v, words, err := scanVoice(r)
				return row{v, words}, err
			})
			if err != nil {
				return err
			}
			var batch []VoiceCommand
			for _, x := range got {
				if err := s.openVoice(r.Context(), tx, p.TenantID, &x.v, x.words); err != nil {
					return err
				}
				batch = append(batch, x.v)
			}
			if err := s.voiceWithNotes(r.Context(), tx, p.TenantID, batch); err != nil {
				return err
			}
			for _, v := range batch {
				if len(out.Commands) < limit && voiceMatches(v, search) {
					out.Commands = append(out.Commands, v)
				}
			}
			if search == "" || len(out.Commands) >= limit || len(got) < take {
				break
			}
			after = &got[len(got)-1]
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
	s.voiceAudio.Delete(voiceAudioKey{p.TenantID, id})
	if path != nil && s.Media != nil {
		if err := s.Media.Delete(r.Context(), p.TenantID, media.PrivateBucket, []string{*path}); err != nil {
			s.Logger.Warn("voice: deleting a recording", "err", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// voiceOwnAppKey marks a request voiceCall makes for a button or a reply
// on a business's own WhatsApp app (F2): what it reads is read with the
// rights capped there.
type voiceOwnAppKey struct{}

func voiceFromOwnApp(ctx context.Context) bool {
	own, _ := ctx.Value(voiceOwnAppKey{}).(bool)
	return own
}

// voiceIsNow is what a command is already, to who taps what it no longer
// waits for.
func voiceIsNow(state string) string {
	switch state {
	case "received", "heard":
		return "it is still being read: try again in a moment"
	case "recorded":
		return "it is recorded already"
	case "undone":
		return "it was undone already"
	case "sent":
		return "it was sent already"
	case "sending":
		return "it is being sent now"
	case "dont_send":
		return "it was kept, not sent"
	case "note":
		return "it was kept as a note"
	case "nothing":
		return "it was kept, with nothing to do"
	case "answered":
		return "it was answered already"
	case "held":
		return "it waits for Send, or Don't send"
	case "ready_to_pay":
		return "it waits to be paid, on its own page"
	case "unsorted", "waiting":
		return "it still waits for your answer"
	}
	return "it changed meanwhile: look at it again"
}

// voiceOffFor says voice is off and who may turn it on.
func voiceOffFor(p *Principal) string {
	if p.Can(PermMemberManage) {
		return "Voice is off for this business, so nothing was recorded. Turn it on in Settings › Voice"
	}
	return "Voice is off for this business, so nothing was recorded. Ask the owner to turn it on in Settings › Voice, or type it"
}

// voiceSortable loads a command p may sort, in one of states, for update.
func (s *Server) voiceSortable(r *http.Request, tx pgx.Tx, id uuid.UUID, states ...string) (voiceJob, error) {
	p := principalFrom(r.Context())
	where, args := voiceVisible(p)
	args = append(args, id)
	var j voiceJob
	var words, came map[string]any
	var follows *uuid.UUID
	err := tx.QueryRow(r.Context(), `SELECT v.id, v.tenant_id, v.user_id, v.state, v.words, v.said_at, coalesce(v.made_kind, ''), v.made_id, v.own_app, v.forwarded, v.said, v.follows, coalesce(v.action, '')
		FROM voice_commands v WHERE `+where+` AND v.id = $`+strconv.Itoa(len(args))+` FOR UPDATE`, args...).
		Scan(&j.id, &j.tenant, &j.user, &j.state, &words, &j.saidAt, &j.madeKind, &j.madeID, &j.ownApp, &j.forwarded, &came, &follows, &j.foundDoes)
	if err != nil {
		return j, err
	}
	if !voiceMaySort(p, j.user) {
		return j, fmt.Errorf("%w: only who said it, or someone who manages the business, can do this", errForbidden)
	}
	if !slices.Contains(states, j.state) {
		return j, fmt.Errorf("%w: %s", errConflict, voiceIsNow(j.state))
	}
	// Tapped on a business's own app: read as said there.
	j.ownApp = j.ownApp || voiceFromOwnApp(r.Context())
	if words != nil {
		w, err := s.Store.PII.OpenTx(r.Context(), tx, j.tenant, words)
		if err != nil {
			return j, err
		}
		j.words, _ = w.(string)
	}
	if came != nil {
		said, err := s.openSaid(r.Context(), tx, j.tenant, came)
		if err != nil {
			return j, err
		}
		j.found, j.asked, j.replies, j.ai, j.tongue = said.Found, said.Asked, said.Replies, said.AI, lang.Tag(said.Tongue)
		j.unsure = said.Unsure
		if j.ai != "" {
			j.took = said.Took
		}
		if follows == nil {
			return j, nil
		}
		if j.follow = said.Follow; j.follow != nil {
			j.follow.target = *follows
		}
	}
	return j, nil
}

// voiceClaimTx takes a command to read it (state heard), with a claim of
// its own: what it comes to is kept only while this reading holds it.
func voiceClaimTx(ctx context.Context, tx pgx.Tx, j *voiceJob) error {
	j.claim = uuid.New()
	tag, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'heard', claim = $3, claimed_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 AND state = $4`,
		j.tenant, j.id, j.claim, j.state)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("%w: it changed meanwhile: look at it again", errConflict)
	}
	return err
}

// voicePrincipal is who said a command, with their rights now: capped as on
// a business's own WhatsApp app when it was said or sorted there (F2).
func (s *Server) voicePrincipal(ctx context.Context, j voiceJob) (*Principal, error) {
	p, err := s.principalOf(ctx, j.tenant, j.user)
	if err != nil {
		return nil, err
	}
	if j.ownApp {
		capOwnAppPrincipal(p)
	}
	return p, nil
}

// voiceSpeaker checks that who said a command may still act in the
// business: someone else's command is read as theirs, with their rights,
// never the sorter's (D11).
func (s *Server) voiceSpeaker(ctx context.Context, j voiceJob) (*Principal, error) {
	p, err := s.voicePrincipal(ctx, j)
	if errors.Is(err, errNotMember) {
		return nil, fmt.Errorf("%w: who said it is no longer in the business, so it can't be read as theirs: Nothing to do, or say it again yourself", errConflict)
	}
	return p, err
}

// voiceUnmakeTx lets go what a held or ready-to-pay command made before it
// is read again or let go (D12): the held invoice voided, the prepared
// payment cancelled. Read again (reread), any command that made a record
// lets it go first, whatever its state: a reading that made a sale and
// then failed (VF1 vf-made-kept) is never read into a second sale. One
// that can't be undone refuses all of it (409).
func (s *Server) voiceUnmakeTx(r *http.Request, tx pgx.Tx, j *voiceJob, reread bool) error {
	if j.madeID == nil {
		return nil
	}
	held := j.state == "held" || j.state == "ready_to_pay"
	madeRecord := voiceUndoKinds[j.madeKind] || j.madeKind == "payment"
	if !held && (!reread || !madeRecord) {
		return nil
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	switch {
	case j.madeKind == "payment":
		if err := s.voiceCancelPaymentTx(ctx, tx, p, j.tenant, *j.madeID, j.id); err != nil {
			return err
		}
	case voiceUndoKinds[j.madeKind]:
		// Undone, voided or corrected where it is kept already: let go,
		// nothing to undo.
		gone, err := s.voiceGoneTx(ctx, tx, j.tenant, j.madeKind, *j.madeID)
		if err != nil {
			return err
		}
		if gone {
			break
		}
		if !p.Can(voiceUndoPerm[j.madeKind]) {
			return fmt.Errorf("%w: what it made has to be undone first, and your role can't undo it: ask someone who manages the business", errForbidden)
		}
		if err := voiceUndoErr(s.voiceUndoTx(ctx, tx, j.tenant, j.madeKind, *j.madeID, p.Actor(), saidByMistake)); err != nil {
			return err
		}
	default:
		return fmt.Errorf("%w: what it made can't be undone here; change it where it is kept", errConflict)
	}
	if _, err := tx.Exec(ctx, `UPDATE voice_commands SET made_kind = NULL, made_id = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, j.tenant, j.id); err != nil {
		return err
	}
	j.madeKind, j.madeID = "", nil
	return nil
}

// voiceCancelPaymentTx cancels a payment a command prepared, not sent yet.
func (s *Server) voiceCancelPaymentTx(ctx context.Context, tx pgx.Tx, p *Principal, tenant, payment, command uuid.UUID) error {
	var status string
	var batch *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT status, batch_id FROM payments WHERE id = $1 FOR UPDATE`, payment).Scan(&status, &batch); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	switch status {
	case "", "cancelled":
		return nil
	case "prepared":
		if _, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', finished_at = now() WHERE id = $1 AND status = 'prepared'`, payment); err != nil {
			return err
		}
		if batch != nil {
			if err := chatBatchClosedTx(ctx, tx, tenant, *batch); err != nil {
				return err
			}
		}
		return auditAsTx(ctx, tx, p, "payment.cancel", payment.String(), map[string]any{"voice": command.String()})
	}
	return fmt.Errorf("%w: the payment was sent or waits for an OK: it can't be changed here", errConflict)
}

// voiceChangeWords is POST …/text {words}: the words put right by hand
// and read again, at no new transcription (§7). What a held or ready to
// pay one made is let go first.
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

// voiceSortAndReadAs reads a command again, sorted by hand: as who said
// it, with their rights, whoever sorts it (they are kept as sorted_by).
// The reading finishes even when the one who asked goes.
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
		if words == "" && j.words == "" {
			return fmt.Errorf("%w: nothing was heard to read", errConflict)
		}
		if _, err := s.voiceSpeaker(r.Context(), j); err != nil {
			return err
		}
		if err := s.voiceUnmakeTx(r, tx, &j, true); err != nil {
			return err
		}
		if words != "" && !answered && words != j.words {
			if err := voicePutRightTx(r.Context(), tx, j.tenant, id); err != nil {
				return err
			}
		}
		return voiceClaimTx(r.Context(), tx, &j)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if picked, ok := r.Context().Value(voiceFollowKey{}).(*voiceFollow); ok {
		j.follow = picked
	}
	if words != "" && !answered {
		j.follow, j.replies, j.ai, j.tongue = nil, nil, "", "" // put right by hand: read from the start
		j.unsure, j.took = nil, nil
	}
	if left, ok := r.Context().Value(voiceUnsureKey{}).([]string); ok {
		j.unsure = left
	}
	if r.Context().Value(voiceAsHeardKey{}) != nil {
		j.ai, j.tongue, j.took, j.asSaid = "", "", nil, true
	}
	j.asRead()
	switch {
	case words != "" && j.ai != "":
		j.ai = words // what was said is kept, and its reading completed
	case words != "":
		j.words = words
	}
	if j.follow != nil && j.follow.As != "" {
		j.follow.As = j.words
	}
	j.by, j.yes, j.answered = p.UserID, yes, answered
	j.changed = words != ""
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), voiceReadTimeout)
	s.voiceReadWords(ctx, j)
	cancel()
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceMark sets a command's end by hand: nothing to do, don't send.
// unmake: what a held or ready to pay one made is let go too.
func (s *Server) voiceMark(w http.ResponseWriter, r *http.Request, to string, unmake bool, states ...string) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		j, err := s.voiceSortable(r, tx, id, states...)
		if err != nil {
			return err
		}
		if unmake {
			if err := s.voiceUnmakeTx(r, tx, &j, false); err != nil {
				return err
			}
		}
		tag, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = $3, sorted_by = $4, sorted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 AND state = $5`,
			p.TenantID, id, to, p.UserID, j.state)
		if err == nil && tag.RowsAffected() != 1 {
			return fmt.Errorf("%w: it changed meanwhile: look at it again", errConflict)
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

// voiceNothing is POST …/nothing: nothing to do; kept in All. What a held
// or ready to pay one made is let go (voided, cancelled), or nothing is.
func (s *Server) voiceNothing(w http.ResponseWriter, r *http.Request) {
	s.voiceMark(w, r, "nothing", true, "unsorted", "waiting", "held", "ready_to_pay", "answered", "needs_photo")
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
		j, err := s.voiceSortable(r, tx, id, "unsorted", "waiting")
		if err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'recorded', sorted_by = $3, sorted_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2 AND state = $4`, p.TenantID, id, p.UserID, j.state)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("%w: it changed meanwhile: look at it again", errConflict)
		}
		return s.voiceSetSaidTx(r.Context(), tx, p.TenantID, id, voiceSaid{Line: "Filled in by hand"})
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

// voiceDontSend is POST …/dont-send: a held one let go; what it made is
// kept, unsent (D12).
func (s *Server) voiceDontSend(w http.ResponseWriter, r *http.Request) {
	s.voiceMark(w, r, "dont_send", false, "held")
}

// voiceSeen is POST …/seen: "said twice?" looked at, by one who may sort
// it (A6).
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
		var by uuid.UUID
		if err := tx.QueryRow(r.Context(), `SELECT v.user_id FROM voice_commands v WHERE `+where+` AND v.id = $`+strconv.Itoa(len(args))+` FOR UPDATE`, args...).Scan(&by); err != nil {
			return err
		}
		if !voiceMaySort(p, by) {
			return fmt.Errorf("%w: only who said it, or who manages the business, says it is fine", errForbidden)
		}
		_, err := tx.Exec(r.Context(), `UPDATE voice_commands SET twice_seen = true, updated_at = now() WHERE tenant_id = $1 AND id = $2`, p.TenantID, id)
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
	// A4: whether a speech service is set up here, and whether this person
	// may open Languages (as GET and PUT /v1/languages need).
	out.Available = s.Voice != nil && s.Voice.Provider != nil
	out.CanLanguages = p.Can(PermSecretManage)
	limit, err := s.voiceMonthLimit(r.Context(), p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.voiceSettings, err = voiceSettingsTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		out.LearntKobo = voiceLearnt(r.Context(), tx, p.TenantID)
		// The month's use, for who manages the business: the seconds the
		// allowance counts (recordings read and answers said by voice).
		if !p.Can(PermMemberManage) {
			return nil
		}
		m := &voiceMonth{LimitMinutes: limit}
		if err := tx.QueryRow(r.Context(), `SELECT
				(SELECT coalesce(sum(seconds), 0) FROM voice_commands WHERE tenant_id = $1 AND NOT over AND received_at >= `+voiceMonthStart+`)
				  + (SELECT coalesce(sum(seconds), 0) FROM voice_answers_heard WHERE tenant_id = $1 AND heard_at >= `+voiceMonthStart+`)
				  + (SELECT coalesce(sum(seconds), 0) FROM delivery_said WHERE tenant_id = $1 AND seconds > 0 AND said_at >= `+voiceMonthStart+`)
				  + (SELECT coalesce(sum(seconds), 0) FROM voice_deleted_use WHERE tenant_id = $1 AND received_at >= `+voiceMonthStart+`),
				(SELECT count(*) FROM voice_commands WHERE tenant_id = $1 AND part_of IS NULL AND from_note IS NULL AND received_at >= `+voiceMonthStart+`)
				  + (SELECT coalesce(sum(commands), 0) FROM voice_deleted_use WHERE tenant_id = $1 AND received_at >= `+voiceMonthStart+`),
				(SELECT count(DISTINCT user_id) FROM voice_commands WHERE tenant_id = $1 AND received_at >= `+voiceMonthStart+`)`, p.TenantID).
			Scan(&m.Seconds, &m.Commands, &m.People); err != nil {
			return err
		}
		out.Month = m
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// voiceSettingsPut is PUT /v1/voice/settings: on or off, how long
// recordings are kept (30, 90 or 365 days), and the big figure (null:
// learnt, D21). A field left out stays as it is.
func (s *Server) voiceSettingsPut(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var body map[string]json.RawMessage
	if err := decodeBody(r, &body); err != nil {
		s.fail(w, r, err)
		return
	}
	var in voiceSettings
	customerKeep := 0
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if in, err = voiceSettingsTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		customerKeep = in.Customers.KeepDays
		set := func(key string, to any) error {
			raw, ok := body[key]
			if !ok {
				return nil
			}
			if err := json.Unmarshal(raw, to); err != nil {
				return fmt.Errorf("%w: %s is not as it should be", errBadRequest, key)
			}
			return nil
		}
		var big *int64
		for _, f := range []struct {
			key string
			to  any
		}{{"on", &in.On}, {"at_once", &in.AtOnce}, {"keep_days", &in.KeepDays}, {"remind_evening", &in.RemindEvening}, {"bring_back", &in.BringBack}, {"big_figure_kobo", &big}} {
			if err := set(f.key, f.to); err != nil {
				return err
			}
		}
		if _, ok := body["big_figure_kobo"]; ok {
			in.BigFigureKobo = big
		}
		if raw, ok := body["customers"]; ok {
			// Partial, as the other keys: what is sent is changed.
			var c struct {
				AnswerAtOnce *bool `json:"answer_at_once"`
				KeepDays     *int  `json:"keep_days"`
			}
			if err := json.Unmarshal(raw, &c); err != nil {
				return fmt.Errorf("%w: customers is not as it should be", errBadRequest)
			}
			if c.AnswerAtOnce != nil {
				in.Customers.AnswerAtOnce = *c.AnswerAtOnce
			}
			if c.KeepDays != nil {
				in.Customers.KeepDays = *c.KeepDays
			}
		}
		if k := in.Customers.KeepDays; k != 30 && k != 90 && k != 365 {
			return fmt.Errorf("%w: customers' recordings are kept 30, 90 or 365 days", errBadRequest)
		}
		if in.KeepDays != 30 && in.KeepDays != 90 && in.KeepDays != 365 {
			return fmt.Errorf("%w: recordings are kept 30, 90 or 365 days", errBadRequest)
		}
		if in.BigFigureKobo != nil && *in.BigFigureKobo <= 0 {
			return fmt.Errorf("%w: the big figure is more than nothing", errBadRequest)
		}
		// The keeping times as they were: recordings' are moved only when
		// one changes (VF7 vf-keep-parts), never by saving another setting.
		was, err := voiceSettingsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO tenant_voice_settings (tenant_id, voice_on, at_once, keep_days, big_figure_kobo, remind_evening, bring_back, customer_answers, customer_keep_days)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (tenant_id) DO UPDATE SET voice_on = EXCLUDED.voice_on, at_once = EXCLUDED.at_once, keep_days = EXCLUDED.keep_days,
			  big_figure_kobo = EXCLUDED.big_figure_kobo, remind_evening = EXCLUDED.remind_evening, bring_back = EXCLUDED.bring_back,
			  customer_answers = EXCLUDED.customer_answers, customer_keep_days = EXCLUDED.customer_keep_days, updated_at = now()`,
			p.TenantID, in.On, in.AtOnce, in.KeepDays, in.BigFigureKobo, in.RemindEvening, in.BringBack, in.Customers.AnswerAtOnce, in.Customers.KeepDays); err != nil {
			return err
		}
		// Customers' recordings still kept follow their keeping time, from
		// when they were sent (§36), when it is made shorter: never longer
		// than their sender was told.
		if in.Customers.KeepDays < was.Customers.KeepDays {
			if _, err := tx.Exec(r.Context(), `UPDATE customer_said SET audio_until = least(audio_until, created_at + make_interval(days => $2))
				WHERE tenant_id = $1 AND audio_path IS NOT NULL AND message_id IS NOT NULL`, p.TenantID, in.Customers.KeepDays); err != nil {
				return err
			}
		}
		// Made longer, those told the shorter time are told the new one
		// with their next voice note.
		if in.Customers.KeepDays > was.Customers.KeepDays {
			if _, err := tx.Exec(r.Context(), `UPDATE customer_conversations SET voice_notice_at = NULL WHERE tenant_id = $1 AND voice_notice_at IS NOT NULL`, p.TenantID); err != nil {
				return err
			}
		}
		if in.KeepDays != was.KeepDays {
			// Recordings still kept follow the new keeping time, from when they
			// were answered or sorted, when they waited (§25.5): a recording of
			// several things from the last of them sorted (§28), as the
			// trigger that keeps it longer when one is sorted does.
			if _, err := tx.Exec(r.Context(), `UPDATE voice_commands v SET audio_until = greatest(v.received_at, coalesce(v.sorted_at, v.received_at),
					coalesce((SELECT max(p.sorted_at) FROM voice_commands p WHERE p.tenant_id = v.tenant_id AND p.part_of = v.id), v.received_at)) + make_interval(days => $2)
				WHERE v.tenant_id = $1 AND v.audio_path IS NOT NULL`, p.TenantID, in.KeepDays); err != nil {
				return err
			}
			// And voice notes in the Taskiem chat, from when each was sent
			// (chat_voice_note.go).
			if _, err := tx.Exec(r.Context(), `UPDATE chat_history SET voice_until = created_at + make_interval(days => $2)
				WHERE tenant_id = $1 AND voice_path IS NOT NULL`, p.TenantID, in.KeepDays); err != nil {
				return err
			}
			// And a class's marks said by voice (§30): kept from when each
			// part was heard.
			if _, err := tx.Exec(r.Context(), `UPDATE school_reading_parts SET audio_until = heard_at + make_interval(days => $2)
				WHERE tenant_id = $1 AND audio_path IS NOT NULL`, p.TenantID, in.KeepDays); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "voice.settings", p.TenantID.String(), map[string]any{"on": in.On, "at_once": in.AtOnce, "keep_days": in.KeepDays, "big_figure": in.BigFigureKobo != nil, "remind_evening": in.RemindEvening, "bring_back": in.BringBack,
			"customers": in.Customers})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Voice notes in its chats follow this switch (tenantChannel): read
	// again at once.
	s.chanSettings.Delete(p.TenantID)
	if customerKeep != in.Customers.KeepDays {
		// The people's own copies say the business's new time.
		s.keptUntilMoved(context.WithoutCancel(r.Context()), p.TenantID)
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
	// doubt: said after a note, and may be the note's own words: asked
	// about, never recorded at once (voiceNoteDoubt).
	doubt bool
	// state, and what it made, as it was when taken to sort (voiceSortable).
	state    string
	madeKind string
	madeID   *uuid.UUID
	// ownApp: said, or sorted, on a business's own WhatsApp app: read with
	// the rights capped there (F2). forwarded: a voice note sent on from
	// someone else: never recorded at once (§16).
	ownApp, forwarded bool
	// claim: this reading's hold on the command (voiceClaimTx).
	claim uuid.UUID
	// follow is what it says of an earlier one (voice_follow.go); nil when
	// it stands alone.
	follow *voiceFollow
	// found is the command shown to the person, of the one it was found to
	// be of (voiceSaid.Found): what their Yes does. foundDoes is the
	// action it was shown as.
	found, foundDoes string
	// asked and replies are the chat's last question and the answers to
	// those before it (voice_replies.go).
	asked   string
	replies []voiceReply
	// unsure are the words the speech service was not sure of; took, the
	// names taken for the business's own; asSaid, that they are to be read
	// as they were heard (voice_heard.go).
	unsure []string
	took   []voiceTook
	asSaid bool
	// ai is Taskiem's command of what the model read of the words
	// (voice_ai.go), read in their place, or the words with the names put
	// right (voice_heard.go); picked, that it is the model's; aiTried, that
	// it came to nothing.
	ai      string
	picked  bool
	aiTried bool
	// tongue is the language ai was read from, by Taskiem's own words of
	// it (voice_tongues.go); "" for none.
	tongue lang.Tag
	// unknown is a word of it that is in no list, said with the reading.
	unknown string
	// heardMs is how long the speech service took; readFrom, when reading
	// the words started. Only of a command read as sent (voice_measure.go).
	heardMs  *int
	readFrom time.Time
}

// voiceDrain reads a person's commands in the order said, one at a time,
// until none is left; another reader already at it (here or on another
// server) is left to it.
//
// Each command has its own time to be read (voiceReadTimeout), not one
// for all of them: a long queue is read to its end.
func (s *Server) voiceDrain(ctx context.Context, tenant, user uuid.UUID) {
	base := context.WithoutCancel(ctx)
	for range 100 {
		jctx, cancel := context.WithTimeout(base, voiceReadTimeout)
		j, ok, err := s.voiceClaim(jctx, tenant, user)
		if err != nil {
			cancel()
			s.Logger.Warn("voice: taking the next command", "err", err)
			return
		}
		if !ok {
			cancel()
			return
		}
		s.voiceRead(jctx, j)
		cancel()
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
		// Taken and never finished: kept to sort, said why.
		rows, err := tx.Query(ctx, `UPDATE voice_commands SET state = 'unsorted', claim = NULL, came_to = coalesce(came_to, 'not_read'), updated_at = now()
			WHERE tenant_id = $1 AND user_id = $2 AND state = 'heard' AND claimed_at <= now() - interval '3 minutes' RETURNING id`, tenant, user)
		if err != nil {
			return err
		}
		stale, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range stale {
			said, err := s.voiceSaidTx(ctx, tx, tenant, id)
			if err != nil {
				return err
			}
			said.Reason = "Not finished reading: check whether it was recorded"
			if err := s.voiceSetSaidTx(ctx, tx, tenant, id, said); err != nil {
				return err
			}
		}
		// A Send that never finished: held again, to Send once more.
		if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'held', claim = NULL, updated_at = now()
			WHERE tenant_id = $1 AND user_id = $2 AND state = 'sending' AND claimed_at <= now() - interval '3 minutes'`, tenant, user); err != nil {
			return err
		}
		var busy bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM voice_commands WHERE tenant_id = $1 AND user_id = $2 AND state = 'heard')`, tenant, user).Scan(&busy); err != nil || busy {
			return err
		}
		var typ *string
		var words map[string]any
		j.claim = uuid.New()
		err = tx.QueryRow(ctx, `UPDATE voice_commands SET state = 'heard', claim = $3, claimed_at = now(), updated_at = now(),
				wait_ms = least(greatest(extract(epoch FROM now() - received_at) * 1000, 0), 600000)::int
			WHERE id = (SELECT id FROM voice_commands WHERE tenant_id = $1 AND user_id = $2 AND state = 'received' ORDER BY said_at, id LIMIT 1)
			RETURNING id, said_at, audio_path, audio_type, words, own_app, forwarded`, tenant, user, j.claim).Scan(&j.id, &j.saidAt, &j.audioPath, &typ, &words, &j.ownApp, &j.forwarded)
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
	// payKobo: money out, the amount read (0: none, or not money out).
	payKobo int64
	madeID  *uuid.UUID
	words   string
	lang    lang.Tag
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
	// reminder: a school reminder held for Send, as it will go.
	reminder *VoiceReminder
	// delivery: a rider's delivery it moved or waits on (voice_riders.go).
	delivery *VoiceDelivery
	// as: the words it was read as; follow: what it says of an earlier one
	// (voice_follow.go).
	as     string
	follow *voiceFollow
	// found: the command of the one it was found to be of.
	found string
	// asked, replies: voiceSaid's.
	asked   string
	replies []voiceReply
	// ai: voiceSaid's.
	ai string
}

// voiceFinish keeps what a command came to, while this reading still
// holds it (state heard, the same claim): what a reading overtaken came
// to (taken to sort meanwhile, or read again) is logged and dropped. Kept
// whatever becomes of the request that read it.
func (s *Server) voiceFinish(ctx context.Context, j voiceJob, e voiceEnd) {
	ctx = context.WithoutCancel(ctx)
	voiceWhySay(&e)
	voiceTookSay(&e, j.took)
	voiceTongueSay(&e, j)
	if e.state == "waiting" && e.action == "saved.add" {
		e.line = voiceLines(e.line, 4) // what is saved, to check it was heard right
	}
	e.line, e.reason = voiceLine(e.line), voiceLine(e.reason)
	if words, hid := voiceNoPin(e.words); hid {
		e.words, j.unsure = words, nil
		voicePinTold(&e)
	}
	kept := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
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
		// The same record said within a minute before (its line sealed,
		// so compared once open; each has a reference of its own).
		twice := false
		if e.state == "recorded" && e.line != "" {
			rows, err := tx.Query(ctx, `SELECT o.id FROM voice_commands o JOIN voice_commands v ON v.tenant_id = o.tenant_id AND v.id = $2
				WHERE o.tenant_id = $1 AND o.user_id = v.user_id AND o.id <> v.id AND o.state = 'recorded'
				  AND o.said_at BETWEEN v.said_at - interval '1 minute' AND v.said_at`, j.tenant, j.id)
			if err != nil {
				return err
			}
			near, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return err
			}
			for _, o := range near {
				said, err := s.voiceSaidTx(ctx, tx, j.tenant, o)
				if err != nil {
					return err
				}
				if voiceOwnRef.ReplaceAllString(said.Line, "") == voiceOwnRef.ReplaceAllString(voiceLine(e.line), "") {
					twice = true
					break
				}
			}
		}
		var follows *uuid.UUID
		if e.follow != nil {
			follows = uuidOrNil(e.follow.target)
		}
		if e.as == e.words {
			e.as = ""
		}
		tag, err := tx.Exec(ctx, `UPDATE voice_commands SET state = $3, action = nullif($4, ''), made_kind = nullif($5, ''), made_id = $6,
			ask = nullif($10, ''), from_notes = $11, follows = $14,
			words = coalesce($7, words), language = coalesce(nullif($8, ''), language), sorted_by = coalesce($9, sorted_by),
			sorted_at = CASE WHEN $9::uuid IS NULL THEN sorted_at ELSE now() END, claimed_at = NULL, claim = NULL, updated_at = now(), twice = $12
			WHERE tenant_id = $1 AND id = $2 AND state = 'heard' AND claim = $13`,
			j.tenant, j.id, e.state, e.action, e.madeKind, e.madeID, sealed, string(e.lang), sortedBy, e.q.ask, fromNotes, twice, j.claim, follows)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		kept = true
		if err := voiceMeasureTx(ctx, tx, j, e); err != nil {
			return err
		}
		if e.state == "ready_to_pay" && e.madeKind == "payment" && e.madeID != nil {
			if err := voicePaymentWaitsTx(ctx, tx, *e.madeID); err != nil {
				return err
			}
		}
		if err := s.voiceSetSaidTx(ctx, tx, j.tenant, j.id, voiceSaid{Line: e.line, Reason: e.reason, Question: e.q.text, Choices: e.q.choices, Reminder: e.reminder, Delivery: e.delivery, As: e.as, Found: e.found, Follow: e.follow, Asked: e.asked, Replies: e.replies, AI: e.ai, Tongue: string(j.tongue), Unsure: j.unsure, Took: j.took, AmountKobo: e.payKobo, PayAsk: e.q.pay}); err != nil {
			return err
		}
		// One that waited and this one takes the place of: nothing to do.
		if e.follow != nil && e.follow.drop != uuid.Nil {
			if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'nothing', updated_at = now() WHERE tenant_id = $1 AND user_id = $2 AND id = $3 AND state IN ('waiting', 'unsorted') AND made_id IS NULL`,
				j.tenant, j.user, e.follow.drop); err != nil {
				return err
			}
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
	if !kept {
		s.Logger.Warn("voice: a command was taken from its reading meanwhile: what the reading came to is not kept", "command", j.id, "came_to", e.state, "made", e.madeKind)
		return
	}
	// Read as sent, from a chat: said back there (voice_chat.go). Sorted
	// by hand, whoever sorted it is told where they did.
	if j.by == uuid.Nil && !j.quiet {
		s.voiceTellChat(ctx, j.tenant, j.id)
	}
}

// voiceOwnRef is a record's own reference in its line ("Recorded S-Y9VBBF:").
var voiceOwnRef = regexp.MustCompile(`\s?\b[A-Z]{1,4}-[A-Z0-9]{3,8}\b`)

// voiceRead puts a command in words and reads it.
func (s *Server) voiceRead(ctx context.Context, j voiceJob) {
	if j.words == "" {
		from := time.Now()
		words, unsure, reason := s.voiceHear(ctx, j)
		j.heardMs = voiceMs(time.Since(from))
		if words == "" {
			s.voiceFinish(ctx, j, voiceEnd{state: "unsorted", reason: reason, q: voiceAgain(reason)})
			return
		}
		j.words, j.unsure = words, unsure
		if clean, hid := voiceNoPin(words); hid {
			// A PIN said aloud is never kept, in words or in sound (voice_pin.go).
			j.words, j.unsure = clean, nil
			s.voiceDropRecording(ctx, j.tenant, j.id)
		}
	}
	j.readFrom = time.Now()
	s.voiceReadWords(ctx, j)
}

// voiceHear transcribes a command's recording: its words, or why none.
func (s *Server) voiceHear(ctx context.Context, j voiceJob) (words string, unsure []string, why string) {
	defer s.voiceAudio.Delete(voiceAudioKey{j.tenant, j.id})
	if s.Voice == nil || s.Voice.Provider == nil {
		return "", nil, "Voice isn't set up here yet: play it and fill it in"
	}
	var data []byte
	var mime string
	if a, ok := s.voiceAudio.Load(voiceAudioKey{j.tenant, j.id}); ok {
		data, mime = a.(voiceHeldAudio).data, a.(voiceHeldAudio).mime
	} else if j.audioPath != nil && s.Media != nil {
		var err error
		if data, _, err = s.Media.GetFile(ctx, j.tenant, *j.audioPath); err != nil {
			s.Logger.Warn("voice: reading a recording", "err", err)
			return "", nil, "The recording could not be read"
		}
		mime = media.AudioType(data)
	}
	if len(data) == 0 {
		return "", nil, "The recording was lost before it was read"
	}
	return s.voiceTranscribe(ctx, j.tenant, j.user, data, mime)
}

// voiceTranscribe puts a recording in words: its words, with those the
// speech service was not sure of, or why none.
func (s *Server) voiceTranscribe(ctx context.Context, tenant, user uuid.UUID, data []byte, mime string) (words string, unsure []string, why string) {
	if s.Voice == nil || s.Voice.Provider == nil {
		return "", nil, "Voice isn't set up here yet: play it and fill it in"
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
		return "", nil, "Nothing was heard"
	case err != nil:
		s.Logger.Warn("voice: transcribing a command", "provider", s.Voice.Provider.Name(), "err", err)
		return "", nil, "Not put in words: the speech service did not answer"
	}
	text := strings.TrimSpace(got.Text)
	if utf8.RuneCountInString(text) > voiceMaxTranscript {
		text = string([]rune(text)[:voiceMaxTranscript])
	}
	return text, got.Unsure(), ""
}

// voicePaymentLink finds the payment a chat's answer links to.
var voicePaymentLink = regexp.MustCompile(`/payments/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

// voiceReadWords reads a command's words as the Taskiem chat reads typed
// ones, and keeps what it came to.
func (s *Server) voiceReadWords(ctx context.Context, j voiceJob) {
	s.chatHooks()
	if j.part > voiceMaxParts && j.by == uuid.Nil && !j.answered && !j.yes {
		// Said after the most taken at once: never read as one muddle.
		s.voiceFinish(ctx, j, voiceEnd{words: j.words, state: "unsorted", reason: "More than 10 things at once", q: voiceQuestion{ask: "again", text: voiceTooMany}})
		return
	}
	// A rider's step (voice_riders.go): read against the deliveries they
	// hold, before the words are split ("delivered, collected 18,500").
	// Neither it nor what follows is of a command the model picked
	// (voice_ai.go): the words themselves were read for them first.
	if j.ai == "" {
		if end, ok := s.voiceRider(ctx, j); ok {
			s.voiceFinish(ctx, j, end)
			return
		}
	}
	// Said in Yoruba, Hausa or Igbo, where the business has it on (VT12,
	// voice_tongues.go): read from here as Taskiem's command for it.
	var several []string
	if tj, segs, done := s.voiceTongue(ctx, j); done {
		return
	} else {
		j, several = tj, segs
	}
	// Said about the last thing said (VT4, voice_follow.go): undone, put
	// right, repeated.
	if fj, end, done := s.voiceFollowing(ctx, j); done {
		s.voiceFinish(ctx, fj, end)
		return
	} else if j = fj; j.follow != nil && j.follow.Op == followCorrect && j.follow.Now && j.yes {
		// Made as soon as it is said: the old one goes first.
		if end, ok := s.voiceMakeWay(ctx, &j, voiceEnd{words: j.follow.heard}); !ok {
			s.voiceFinish(ctx, j, end)
			return
		}
	}
	// Several things said at once (§27): each read as one of its own, in
	// the order said. Only as first heard: put right by hand or answered,
	// a thing is read as it is.
	if j.parts == 0 && j.follow == nil && j.ai == "" && j.by == uuid.Nil && !j.answered {
		segs := several
		if segs == nil {
			segs = s.voiceSplit(ctx, j)
		}
		if len(segs) > voiceMaxParts+1 {
			segs = append(slices.Clone(segs[:voiceMaxParts]), strings.Join(segs[voiceMaxParts:], ", "))
		}
		if len(segs) > 1 {
			jobs, err := s.voiceMakeParts(ctx, j, segs)
			if err == nil {
				// Each thing its own time to be read (§28, VF7
				// vf-part-deadline), not what is left of the first's: its
				// claim made fresh as it starts, so one waiting behind slow
				// ones is never taken for stuck.
				base := context.WithoutCancel(ctx)
				for k, pj := range jobs {
					pj.quiet, pj.doubt = true, k > 0 && voiceNoteDoubt(j.words, segs[k-1], segs[k])
					if f := voicePartHook.Load(); f != nil {
						(*f)(pj.tenant, k)
					}
					pctx, cancel := context.WithTimeout(base, voiceReadTimeout)
					// Every part still waiting is kept claimed, not only
					// this one, so none is swept for stuck while those
					// before it are read; one whose claim was lost
					// meanwhile (swept to sort) is never read here.
					ids, claims := make([]uuid.UUID, 0, len(jobs)-k), make([]uuid.UUID, 0, len(jobs)-k)
					for _, q := range jobs[k:] {
						ids, claims = append(ids, q.id), append(claims, q.claim)
					}
					held := false
					if err := db.InTenantTx(pctx, s.Store.Pool, []uuid.UUID{pj.tenant}, func(tx pgx.Tx) error {
						rows, err := tx.Query(pctx, `UPDATE voice_commands v SET claimed_at = now() FROM unnest($2::uuid[], $3::uuid[]) AS w(id, claim)
							WHERE v.tenant_id = $1 AND v.id = w.id AND v.claim = w.claim AND v.state = 'heard' RETURNING v.id`, pj.tenant, ids, claims)
						if err != nil {
							return err
						}
						got, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
						held = slices.Contains(got, pj.id)
						return err
					}); err != nil {
						s.Logger.Warn("voice: starting one of the things said", "err", err)
					} else if !held {
						cancel()
						continue
					}
					s.voiceReadWords(pctx, pj)
					cancel()
				}
				if j.by == uuid.Nil {
					tctx, cancel := context.WithTimeout(base, 30*time.Second)
					s.voiceTellParts(tctx, j.tenant, j.id)
					cancel()
				}
				return
			}
			s.Logger.Warn("voice: keeping the things said", "err", err)
		}
	}
	// Names heard as they sound are taken for the business's own (VT10,
	// voice_heard.go), and shown before anything is made of them.
	if nj, end, done := s.voiceMisheard(ctx, j); done {
		s.voiceFinish(ctx, j, end)
		return
	} else {
		j = nj
	}
	// The words kept are the ones read (put right by hand, or heard); the
	// numbers said in words are read as figures (§9.1).
	end := voiceEnd{words: j.words}
	// Taken back in the same breath ("2k, sorry, 3k"): read as put right,
	// and shown before it is recorded.
	fixedAs := ""
	if j.ai == "" && j.follow == nil && !j.yes {
		if put, as := voiceMeant(j.words); as != "" {
			j.words, fixedAs = put, as
		}
	}
	if j.follow != nil {
		end.words, end.follow = j.follow.heard, j.follow
	}
	heard := j.words
	if j.ai != "" {
		j.words, end.ai = j.ai, j.ai
		if j.tongue != "" {
			heard = j.ai // what is looked for in the words is looked for in English
		}
	}
	j.words = voiceToRead(j.words)
	asFound := false
	if reply, _ := ctx.Value(voiceReplyKey{}).(string); j.found != "" && (j.yes || reply != "") {
		asFound = true
		// Yes (or a tap on its question) is to the one shown, never to another the words may be of by now.
		j.words = j.found
	}
	// Paid two ways, or with a discount: more than a sale's record holds.
	if q, ok := voiceSaleAsks(j.words); ok && !j.answered && !j.yes && j.follow == nil && !j.forwarded && !voiceIsQuestion(j.words) && !voiceNotDone(j.words, "sales.sell") {
		end.state, end.reason, end.q, end.action = "unsorted", "Check what it comes to", q, "sales.sell"
		s.voiceFinish(ctx, j, end)
		return
	}
	ch := &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}
	addr := voiceAddr(j.id)
	// Answered Someone new, now or at a question before this one: kept
	// with the answers, so a later one is never given to who they are.
	someoneNew := slices.ContainsFunc(j.replies, voiceReply.someoneNew)
	if ctx.Value(voiceNewKey{}) != nil && !someoneNew {
		j.replies, someoneNew = append([]voiceReply{{Asked: voiceSomeoneNew, Reply: voiceSomeoneNew}}, j.replies...), true
	}
	var madeKind string
	var madeID *uuid.UUID
	hold := false
	// on is the day the record was said to be of (VT1); zero for today.
	var on time.Time
	say := func(text string) (*chat, error) {
		c := &chat{ch: ch, addr: addr, in: whatsapp.Inbound{Type: "text", Text: text, Forwarded: j.forwarded}, holdSend: hold, ownApp: j.ownApp, on: on, newWho: someoneNew, whoLater: true, said: true, saidAt: j.saidAt, tables: j.aiTried, tapped: j.yes}
		c.made = func(kind string, id uuid.UUID) { madeKind, madeID = kind, &id }
		return c, s.converse(ctx, c, j.user)
	}
	// What the words say, as the engine reads them, before anything is
	// done: it decides whether a Yes may be said for the person.
	var kind, action string
	var amount int64
	var rd voiceReading
	paidOut := false
	g, payGoes := ctx.Value(payGoKey{}).(*payGo)
	if payGoes {
		// A payment whose question was answered (pay_ask.go): prepared
		// from its parts, the words not read again.
		kind, action, amount = "pay", "pay.account", g.ask.AmountKobo
		if g.ask.Category != "" {
			action = "bills.buy"
		}
	} else {
		// Money sent already is never sent again (voice_pay_words.go).
		if paid, sent := voiceSentAlready(j.words); sent && !j.forwarded {
			if paid == "" {
				end.state, end.line = "answered", tr(s.chooseLang(ctx, j.tenant, webAddr(j.user), j.words).Tag, "wa.pay.stop.sent")
				s.voiceFinish(ctx, j, end)
				return
			}
			j.words, paidOut = paid, true
		}
		kind, action, amount, rd = s.voiceKind(ctx, j, ch, addr)
		if kind != "pay" {
			id := action
			if id == "" && rd.ok {
				id = rd.a.ID
			}
			if no := s.voiceRoleCannot(ctx, j, ch, addr, id); no != "" {
				end.state, end.line, end.action = "answered", no, id
				s.voiceFinish(ctx, j, end)
				return
			}
		}
		if e, stop := s.voicePayStops(ctx, j, ch, addr, heard, kind, action, end); stop {
			s.voiceFinish(ctx, j, e)
			return
		}
	}
	// A record said to be of another day ("yesterday I sold…"): read
	// without its day, and kept under it.
	dayPhrase := ""
	// Said in people's own words ("I buy fuel 5k"), read as the chat's own
	// (voice_everyday.go, VT3).
	tapFirst := false
	// Of an order, a rider or a booking by name (voice_named.go, VT5):
	// about says which it is, beside what is asked.
	named, isNamed := namedOut{Cmd: j.found, Kind: "waiting", Action: j.foundDoes}, true
	if payGoes {
		named, isNamed = namedOut{}, false
	} else if !asFound {
		named, isNamed = s.voiceNamed(ctx, j, ch, addr, action)
	} else if j.state == "held" {
		named.Kind = "held" // a run or a message: sent by the tap, not recorded
	}
	if isNamed && named.Cmd == "" {
		s.voiceFinish(ctx, j, voiceNamedAsks(j, named, end))
		return
	}
	var own voiceOwn
	isOwn := false
	if !isNamed && !payGoes {
		own, isOwn = s.voiceEveryday(ctx, j, ch, addr, heard, kind, action, rd)
	}
	if isNamed {
		end.found = named.Cmd
		j.words, kind, action, amount, rd = named.Cmd, named.Kind, named.Action, 0, voiceReading{}
	} else if isOwn {
		j.words, kind, action, amount, rd = own.words, own.kind, own.action, own.amount, own.rd
		dayPhrase, on, tapFirst = own.dayPhrase, own.on, own.tap
	} else if payGoes {
		// As it is.
	} else if rest, phrase, day := voiceDay(j.words, j.saidAt); phrase != "" && !voiceNoteLead.MatchString(j.words) && !voiceIsQuestion(j.words) {
		dj := j
		dj.words = rest
		if k, a, amt, r := s.voiceKind(ctx, dj, ch, addr); voiceRecords(k, a, r) || k == "waiting" && a == "school.pay" {
			j.words, kind, action, amount, rd = rest, k, a, amt, r
			dayPhrase, on = phrase, day
		}
	}
	if isOwn && kind != "pay" {
		if no := s.voiceRoleCannot(ctx, j, ch, addr, action); no != "" {
			end.state, end.line, end.action = "answered", no, action
			s.voiceFinish(ctx, j, end)
			return
		}
	}
	end.action = action
	if kind == "pay" {
		end.payKobo = amount
	}
	// What has not happened is never recorded: a plan, a condition, a near
	// miss, a no (VT1). Kept as a note, which says why.
	if voiceRecords(kind, action, rd) && !voiceIsQuestion(j.words) {
		did := action
		if did == "" {
			did = rd.a.ID
		}
		if voiceNotDone(j.words, did) {
			end.action = ""
			j.words = voiceToRead(heard)
			end = s.voiceKeep(ctx, j, end, true)
			if did != "money.spent" && voiceGaveBack.MatchString(j.words) {
				end.line += voiceNotCameIn
			} else {
				end.line += voiceNotRecorded
			}
			s.voiceFinish(ctx, j, end)
			return
		}
	}
	// A sale is read from where it was sold: what is told before it is no
	// thing sold (VT1).
	if voiceRecords(kind, action, rd) && (action == "sales.sell" || action == "" && rd.a.ID == "sales.sell") {
		if only := voiceSale(j.words); only != j.words {
			sj := j
			sj.words = only
			if k, a, amt, r := s.voiceKind(ctx, sj, ch, addr); voiceRecords(k, a, r) {
				j.words, kind, action, amount, rd = only, k, a, amt, r
				end.action = action
			}
		}
	}
	// What the business owes is not in its books of who owes it: never
	// put down as the other's debt (VT1).
	between := !payGoes && s.voiceBetween(ctx, j, j.words)
	if !payGoes && (iOwe(j.words) || between) && !voiceIsQuestion(j.words) {
		end.action = ""
		end = s.voiceKeep(ctx, j, end, true)
		if between {
			end.line += voiceNotYours
		} else {
			end.line += voiceNotOwed
		}
		s.voiceFinish(ctx, j, end)
		return
	}
	// Two readings as likely: asked which, nothing done yet.
	if q, ok := voiceWhich(j.words, rd); ok && !j.answered && !j.yes && j.by == uuid.Nil {
		end.state, end.reason, end.q = "unsorted", "Two ways to read it: which did you mean?", q
		s.voiceFinish(ctx, j, end)
		return
	}
	if kind == "" && !voiceIsQuestion(j.words) && !voiceHalfRecord(j.words) && !voiceNoteLead.MatchString(j.words) {
		ch.meant = s.voiceMeansCommand(ctx, j, ch, addr)
	}
	// Said to be kept ("note…"), or no action read and nothing asked: a
	// note, or talk not meant for Taskiem (§25.2); never not understood.
	if said := voiceNoteLead.MatchString(j.words); said || kind == "" && !voiceIsQuestion(j.words) && !voiceHalfRecord(j.words) && !voiceAsksDoing(j.words) && !voiceChatWord(j.words) && !ch.meant {
		if said {
			end.action = ""
		} else if s.voiceByAI(ctx, j, ch, addr, heard) {
			return
		}
		s.voiceFinish(ctx, j, s.voiceKeep(ctx, j, end, said))
		return
	}
	// Asked of the notes ("what did Ada say about paying?"): answered from
	// them (§25.2).
	if (kind == "" || kind == "read") && voiceIsQuestion(j.words) && voiceAsksNotes(j.words) && !strings.HasPrefix(action, "school.") {
		s.voiceFinish(ctx, j, s.voiceFromNotes(ctx, j, end))
		return
	}
	// Asked about what they may not see: told so, never the figure (§10).
	if kind == "" || isOwn && kind == "read" {
		if vc, ok := s.voiceChatOf(ctx, j, ch, addr, heard); ok {
			if no := s.voiceNotYours(ctx, vc, heard); no != "" {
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
	// Salaries are paid through payroll's runs, not as one payment (VC2):
	// asked as payroll.
	if kind == "" && voicePaysStaff(j.words) {
		asked = "payroll"
	}
	c, err := say(asked)
	press := func(reply string) {
		ch.takeAsked() // answered now: only what is asked after it is a question
		// The tap on the chat's question (VC0): its button pressed again,
		// or its menu's number typed.
		if id, ok := strings.CutPrefix(reply, "r:"); ok {
			if strings.HasPrefix(id, yesPrefix) {
				// A Yes names the question it was shown under: the same
				// question, asked again on this reading.
				id = yesPrefix + c.data.Ask
			}
			in := whatsapp.Inbound{Type: "interactive", Reply: id, Forwarded: j.forwarded}
			pc := &chat{ch: ch, addr: addr, in: in, saidAt: j.saidAt, holdSend: hold, ownApp: j.ownApp}
			pc.made = func(kind string, id uuid.UUID) { madeKind, madeID = kind, &id }
			c, err = pc, s.converse(ctx, pc, j.user)
		} else if n, ok := strings.CutPrefix(reply, "t:"); ok {
			c, err = say(n)
		}
	}
	// Someone new: the chat's own Someone new, then made with no phone, as
	// its skip.
	asNew := func() {
		if d := c.data.Debt; someoneNew && err == nil && d != nil && d.Phase == "pick" && d.Op == "owes" && c.state != stateIdle {
			c, err = say(strconv.Itoa(len(d.Pick) + 1))
		}
		if d := c.data.Debt; someoneNew && err == nil && d != nil && d.Phase == "phone" && c.state != stateIdle {
			c, err = say("skip")
		}
	}
	if err == nil {
		asNew()
	}
	// The answers to the questions before this one, each to its own.
	for left := slices.Clone(j.replies); err == nil && c.state != stateIdle; asNew() {
		i := slices.IndexFunc(left, func(x voiceReply) bool { return x.answers(ch) })
		if i < 0 {
			break
		}
		x := left[i]
		left = slices.Delete(left, i, i+1)
		press(x.Reply)
	}
	end.replies = j.replies
	// The person answered a question only they answer ("Do you sell
	// it?", VC4): what the chat then says is what it came to.
	personAnswered := false
	if reply, _ := ctx.Value(voiceReplyKey{}).(string); reply != "" && err == nil && c.state != stateIdle {
		personAnswered = voiceConfirming(c) && voiceAsksPerson(c)
		if x := (voiceReply{Asked: j.asked, Reply: reply}); len(j.replies) == 0 || x.answers(ch) {
			x.Label = ch.label(reply)
			if j.asked != "" && len(j.replies) < voiceMostReplies {
				end.replies = append(slices.Clone(j.replies), x)
			}
			press(reply)
		}
	}
	end.asked = ch.asking()
	end.lang = c.lang.Tag
	if err != nil {
		s.Logger.Warn("voice: reading a command", "err", err)
		end.state, end.reason = "unsorted", "Could not be read just now: try Change the words"
		if madeID != nil {
			// Something was made before it failed: kept with it, so it can
			// be undone and is never made again.
			end.madeKind, end.madeID = madeKind, madeID
		}
		end.q = voiceQuestion{ask: "words", text: voiceNotNow}
		s.voiceFinish(ctx, j, end)
		return
	}
	if c.tapFirst != "" {
		// It would act there and then: asked first (VT2), nothing done.
		end.state, end.line, end.reason = "waiting", c.tapFirst, "Waiting for your tap"
		if named.About != "" {
			end.line = named.About + ". " + end.line
		}
		end.q = voiceQuestion{ask: "confirm", text: c.tapFirst, choices: []VoiceChoice{{Label: "Yes", Value: "yes"}}}
		if j.follow != nil {
			j.follow.Now = true
			voiceShowChange(j, &end)
		} else {
			end.as = voiceAs(j.words, dayPhrase)
		}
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
	if (j.answered || j.yes) && kind == "" && rd.ok && voiceAtOnce[rd.a.ID] {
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
	// "Bisi has paid everything": how much that is, the chat worked out.
	if d := c.data.Debt; kind == "at_once" && action == "owe.paid" && voiceConfirming(c) && d != nil {
		amount = max(amount, d.AmountKobo)
	}
	// What the chat is about to record says what it is, whatever the words
	// were taken for: money already paid out is a record, not a payment to
	// make, and one to a supplier, which cannot be undone here, waits.
	if d, ok := voiceDraftOf(c); ok && err == nil && c.state != stateIdle && !payGoes && voiceConfirming(c) {
		if kind == "pay" {
			if kind, action = "at_once", d.does; d.does == "buying.pay" || d.does == "buying.got" {
				kind = "waiting"
			}
			end.action, end.payKobo = action, 0
		} else if (d.does == "buying.pay" || d.does == "buying.got") && (kind == "at_once" || kind == "unsure") {
			kind, action, end.action = "waiting", d.does, d.does // of the supplier's order, not an expense, nor plain stock in
		}
		if kind == "at_once" || kind == "unsure" {
			amount = max(amount, slices.Max(append(d.kobo, 0)))
		}
	}
	// An invoice spoken of as paid is not one to make: asked first.
	if kind == "held" && action == "money.invoice" && !j.yes && voiceInvoicePaid.MatchString(j.words) {
		kind = "waiting"
		end.reason = "It sounds paid already: is it a new invoice?"
	}
	// A change to a record, or one repeated, is shown first (VT4); one that
	// messages a customer is made, never sent, on that tap.
	yes := j.yes
	if f := j.follow; f != nil && f.Op != followAnswer {
		switch {
		case !yes && (kind == "at_once" || kind == "unsure" || kind == "held"):
			kind, end.reason = "waiting", "Check it before it is recorded"
			if f.Op != followAgain {
				end.reason = "Check it before it changes"
			}
		case kind == "held":
			yes = false
		}
	}
	// Read by the model (VT9): shown before anything is made of it, the
	// draft of an invoice too, which is then made and held for Send.
	if j.ai != "" {
		switch {
		case !yes && (kind == "at_once" || kind == "unsure" || kind == "held" && voiceHeldMakes[action]):
			kind, end.reason = "waiting", "Check it was read right"
		case kind == "held" && voiceHeldMakes[action]:
			yes = false
		}
	}
	if paidOut && !j.yes && kind == "at_once" {
		kind, end.reason = "waiting", "It sounds paid already, so nothing was sent: record it?"
	}
	// A big figure is not sure (D21): it waits for a tap.
	if kind == "at_once" && !j.yes {
		big, atOnce := s.voiceBigFigure(ctx, j.tenant)
		notSure := ""
		if voiceConfirming(c) {
			notSure = s.voiceNotSure(ctx, j, c, voiceDayless(heard, dayPhrase, j.saidAt))
		}
		switch {
		case !atOnce:
			// Record at once is off (§19): every record waits for a tap.
			kind = "waiting"
			end.reason = "Record at once is off: tap to record it"
		case amount > big:
			kind = "waiting"
			end.reason = "A big amount: check it was heard right"
		case voiceOtherMoney(heard):
			kind = "waiting"
			end.reason = "Heard as another country's money: check it is naira"
		case dayPhrase != "" && (on.IsZero() || !voiceDated[action]):
			// Only a sale, money spent and cash are kept under another day.
			kind = "waiting"
			end.reason = "Said of " + dayPhrase + ": it would go under today"
		case voiceUnsureOf(heard, j.unsure, rd) != "":
			kind = "waiting"
			end.reason = "Not sure I heard “" + voiceUnsureOf(heard, j.unsure, rd) + "” right: check it"
		case fixedAs != "":
			kind = "waiting"
			end.reason = "I took " + fixedAs + ": check it"
		case notSure != "":
			// A word of it is not in what it came to (voice_whole.go).
			kind = "waiting"
			end.reason = notSure
		case j.asSaid && j.answered:
			// "No, reis": what it is not was tapped, not what it is.
			kind = "waiting"
			end.reason = "Read as you said it: check it is right"
		case tapFirst || j.doubt || voiceSaidShort(heard):
			// Read by its parts, or its amount made out (VT3): shown first.
			kind = "waiting"
			end.reason = "Check it was heard right"
		}
	}
	if kind == "waiting" && (action == "school.pay" || action == "buying.pay") && dayPhrase != "" && !j.yes {
		end.reason = "Said of " + dayPhrase + ": it would go under today"
	}
	// A total far from the things' own prices ("for 45" of a ₦45,000 bag)
	// waits, with what it most likely was (VT1).
	var meant int64
	if action == "sales.sell" && !j.yes && voiceConfirming(c) && c.data.Shop != nil && c.data.Shop.StockChat != nil {
		odd, k := voiceOddPrice(c.data.Shop.StockChat.Sale, s.voicePrices(ctx, c))
		if odd && (kind == "at_once" || kind == "waiting") {
			kind, meant = "waiting", k
			end.reason = "Far from its usual price: check it was heard right"
		} else if kind == "at_once" && voiceMuddled(c.data.Shop.StockChat.Sale) {
			kind = "waiting"
			end.reason = "Not sure what was sold: check it was heard right"
		}
	}
	// A sale on credit to a name that is no customer's own: who it is, is
	// asked before the debt is made, once its price is settled.
	notRead := false
	// chatSaid is that the chat said why it recorded nothing; notSent, that
	// Send was tapped and nothing went.
	chatSaid, notSent := false, false
	askWho := action == "sales.sell" && c.askWho != "" && (kind == "at_once" || j.yes)
	// The old record goes just as the new one is made in its place.
	if f := j.follow; f != nil && f.Op == followCorrect && j.yes && !askWho && voiceConfirming(c) && !voiceAsksPerson(c) {
		if e, ok := s.voiceMakeWay(ctx, &j, end); !ok {
			s.voiceFinish(ctx, j, e)
			return
		}
	}
	switch {
	case askWho:
		end.state, end.reason = "unsorted", "Not a customer's name as it was heard"
	case c.creditTo && c.state == stateIdle:
		end.state, end.reason = "unsorted", "Who took it on credit?"
	case c.actedNow && c.state == stateIdle && len(said) > 0 && !notUnderstood():
		// What the chat says it did, or why it did not: no more claimed.
		end.state, end.line = "answered", last()
	case personAnswered && c.state == stateIdle && len(said) > 0 && !notUnderstood():
		end.state, end.line = "recorded", last()
	case voiceConfirming(c) && voiceAsksPerson(c):
		// A question only the person answers ("Do you sell it?", VC4):
		// asked with its own taps, never a Yes said for them.
		end.state, end.reason = "unsorted", last()
		if taps := ch.takeTaps(); taps != nil {
			// Asked with its own taps (after the question is built).
			voiceAsk(c, voiceQuestion{ask: "chat", text: taps.text, choices: taps.choices})
		}
	case voiceConfirming(c) && (kind == "at_once" || kind == "pay" || yes):
		// Yes, for the person: at once, or because Send was tapped.
		asks := last()
		for range voiceYesMax {
			if c, err = say("yes"); err != nil {
				break
			}
			said = append(said, ch.take()...)
			if !voiceConfirming(c) {
				break
			}
		}
		switch {
		case err != nil:
			s.Logger.Warn("voice: saying yes", "err", err)
			end.state, end.reason = "unsorted", "Not finished: check whether it was recorded"
		case c.notSent && kind == "held" && madeID == nil:
			// Nothing went: it still waits for Send, and says why.
			end.state, end.line, end.reason, notSent = "held", asks, last(), true
		case c.refused && madeID == nil:
			// Not done, and said why: never shown as recorded.
			end.state, end.reason = "unsorted", last()
			chatSaid = true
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
	case voiceConfirming(c) && kind == "held" && voiceHeldMakes[action] && !yes && !j.forwarded:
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
			end.line, end.reason = s.voiceHeldLine(ctx, j.tenant, madeKind, *madeID), voiceUnsureFirst(heard, j.unsure, rd, "Not sent yet: Send, or Don't send")
		case c.state != stateIdle:
			end.state, end.reason = "unsorted", last()
		default:
			end.state, end.reason = "unsorted", "Not made: check it and fill it in"
		}
	case voiceConfirming(c) && kind == "held" && action == "auto.run":
		// The chat's "Reply yes" is for typing: here it is Run.
		end.state, end.line, end.reason = "held", strings.TrimSpace(voiceReplyYes.ReplaceAllString(last(), "")), "Not run yet: Run, or Don't run"
	case voiceConfirming(c) && kind == "held":
		end.state, end.line, end.reason = "held", last(), voiceUnsureFirst(heard, j.unsure, rd, "Not sent yet: Send, or Don't send")
	case voiceConfirming(c):
		end.state, end.line = "waiting", last()
		if end.reason == "" {
			end.reason = "Waiting for your tap"
			if w := voiceUnsureOf(heard, j.unsure, rd); w != "" {
				end.reason = "Not sure I heard “" + w + "” right: check it"
			} else if w := voiceFeeFor(action, heard); w != "" {
				end.reason = w
			}
		}
	case c.state != stateIdle:
		// Taskiem asked for more: a value missing or in doubt.
		end.state, end.reason = "unsorted", last()
	case c.refused && madeID == nil && len(said) > 0:
		// Not done, and said why: it waits, never shown as answered.
		end.state, end.reason = "unsorted", last()
		chatSaid = true
	case notUnderstood() || len(said) == 0:
		end.state, end.reason = "unsorted", "Not understood"
		notRead = true
	case kind == "pay":
		end.state, end.line = "answered", last()
		if m := voicePaymentLink.FindStringSubmatch(strings.Join(said, "\n")); m != nil {
			id := uuid.MustParse(m[1])
			end.state, end.madeKind, end.madeID = "ready_to_pay", "payment", &id
		}
	case (kind == "at_once" || kind == "waiting" || kind == "unsure") && voiceReports[action] && madeID == nil:
		// Said to record, but nothing was: the chat said what it needs
		// ("not in your products yet, so it has no price"). A question,
		// never "recorded".
		end.state, end.reason = "unsorted", last()
		chatSaid = true
	case kind == "waiting" && j.yes && madeID == nil:
		// It asked for a tap, and does not any more: it changed meanwhile
		// ("Order … is accepted already"). Not done, and said why.
		end.state, end.reason = "unsorted", last()
		chatSaid = true
	case kind == "at_once" || kind == "held" && j.yes:
		end.state, end.line = "recorded", last()
	case kind == "" && voiceHalfRecord(j.words):
		// A record half said ("spent on diesel"): what the chat said it
		// needs is why it waits, never an answer.
		end.state, end.reason = "unsorted", last()
		chatSaid = true
	default:
		end.state, end.line = "answered", last()
	}
	if kind != "pay" && kind != "read" && (end.state == "answered" || end.state == "recorded") && madeID == nil && c.p != nil {
		// Money out only the model read ("recharge this number … with 500
		// naira"): the chat prepared it all the same, so it waits for its
		// proof as any payment said does (voice.md §38).
		if x, ok := s.voicePrepared(ctx, j.tenant, c.p.Actor(), said); ok {
			end.state, end.line, end.madeKind, end.madeID, end.payKobo = "ready_to_pay", last(), "payment", &x.ID, x.AmountKobo
			end.action = "pay.person"
			if x.Kind == "bill" {
				end.action = "bills.buy"
			}
		}
	}
	if (notRead || c.guessed && c.state == stateIdle) && madeID == nil && end.madeID == nil && ch.model == nil && s.voiceByAI(ctx, j, ch, addr, heard) {
		return
	}
	if j.ai != "" && end.state == "answered" {
		end.reason = "" // nothing to check: it was only answered
	}
	if madeID != nil && end.madeID == nil {
		// Whatever state it ends in, what was made is kept with it (an
		// error or a question after the record was made included): it can
		// be undone, and reading it again lets it go first.
		end.madeKind, end.madeID = madeKind, madeID
	}
	if end.state == "answered" && kind == "read" {
		if m := voicePriceAt.FindStringSubmatch(heard); m != nil && action == "stock.one" {
			// Their price is not Taskiem's to know.
			end.line = "That is your own price, not " + m[1] + "'s. " + end.line
		}
		end.answer = voiceAnswerFrom(action, said)
	}
	// A school word's answer opens the page it names, on what it named
	// (chat_school_words.go); a refusal opens none.
	ch.mu.Lock()
	if ch.seeSet && end.answer != nil {
		end.answer.See, end.answer.SeeQuery = ch.see, ch.seeQuery
	}
	if action == "school.remind" && (end.state == "held" || end.state == "sent") {
		end.reminder = ch.reminder
	}
	ch.mu.Unlock()
	if named.About != "" && (end.state == "held" || end.state == "waiting") {
		// Whose order it is, before what is to be done to it.
		end.line = named.About + ". " + end.line
	}
	end.q = s.voiceAskFor(ctx, j, end, rd)
	if notSent {
		end.q.text = end.reason
	}
	if inv := c.data.Invoice; end.state == "unsorted" && end.q.ask == "amount" && inv != nil && inv.AmountKobo > 0 {
		// Each amount was said ("2 cakes at 5,000 and delivery 1,500"):
		// asked for what the chat is missing, not for how much.
		end.q = voiceQuestion{ask: "words", text: end.reason}
	}
	if chatSaid && end.q.ask == "words" && end.q.text == voiceUnsure {
		end.q.text = voiceFirstLine(end.reason)
	}
	if end.state == "waiting" {
		if d, ok := voiceDraftOf(c); ok && err == nil && c.state != stateIdle {
			// Asked in the figures Yes records, not in those of the words.
			voiceAskDraft(&end, d)
			if end.reason == "" || end.reason == "Waiting for your tap" || end.reason == "Check it was heard right" {
				if why := s.voiceNotSure(ctx, j, c, voiceDayless(heard, dayPhrase, j.saidAt)); why != "" && j.follow == nil && j.ai == "" {
					end.reason = why
				}
			}
		}
		if meant > 0 {
			got := naira(*c.data.Shop.StockChat.Sale.AmountKobo)
			end.q = voiceQuestion{ask: "confirm", text: got + ", or " + naira(meant) + "?",
				choices: []VoiceChoice{{Label: got, Value: "yes"}, {Label: naira(meant), Value: strconv.FormatInt(meant, 10)}}}
		}
		if d := c.data.Shop; d != nil && d.StockChat != nil && d.StockChat.Sale != nil && d.StockChat.Sale.PaidKobo > 0 && d.StockChat.Sale.AmountKobo != nil {
			sale := d.StockChat.Sale
			end.q.text = naira(*sale.AmountKobo) + " on credit to " + sale.Customer + ", " + naira(sale.PaidKobo) + " of it paid: is that right?"
			if sale.PaidNow != "cash" {
				end.q.text = naira(*sale.AmountKobo) + " on credit to " + sale.Customer + "? The " + naira(sale.PaidKobo) + " by transfer is not taken off yet: say it again once it is in your account."
			}
		}
		if strings.HasPrefix(end.reason, "Said of ") {
			end.q.text = "You said " + dayPhrase + ". This goes in the books under today: record it?"
		}
	}
	if end.state == "recorded" && !on.IsZero() && end.madeID != nil {
		end.line += " · Kept under " + on.In(storefront.Lagos).Format("Monday 2 January")
	}
	if q, ok := s.voiceSchoolQuestion(ctx, c); ok && end.state == "unsorted" {
		end.q = q
	}
	if q, ok := s.voiceNewCustomer(ctx, j, c); ok && end.state == "unsorted" {
		end.q = q
	}
	if c.data.PayWho != nil && end.state == "unsorted" && end.q.ask == "customer" {
		// Whose account it is, the chat asks itself, with those it may be.
		end.q = voiceQuestion{ask: "words", text: voiceFirstLine(end.reason)}
	}
	// Asked for and read by nothing: said so plainly (VT2).
	if notRead && end.q.ask == "words" {
		switch {
		case voiceUndoAsked.MatchString(j.words):
			end.q.text = "I'm not sure which one to undo. Say “undo that” for the last thing you recorded, or open your voice list and tap Undo."
		case voiceAsksDoing(j.words) && !voiceHalfRecord(j.words):
			end.q.text = "I can't do that by voice yet, or I heard it wrong. What did you mean?"
		}
	}
	if askWho {
		end.q = s.voiceCreditWho(ctx, j, c.askWho, c.askNames)
	} else if c.creditTo && end.state == "unsorted" {
		end.q = voiceQuestion{ask: "customer", text: "Who took it on credit?"}
	}
	// The chat asked with choices (a bill's company or plan): asked with
	// taps, each the words said that way (VC1).
	if q := ch.takeAsked(); q != nil && end.state != "ready_to_pay" && end.madeID == nil {
		end.state, end.line, end.reason, end.q = "unsorted", "", q.text, *q
		if q.pay != nil {
			end.action, end.payKobo = "pay.account", q.pay.AmountKobo
			if q.pay.Category != "" {
				end.action = "bills.buy"
			}
		}
	}
	// How an order was paid, asked with the chat's buttons (VT5): each is a
	// command with the order's number, so a tap is of that order.
	if end.state == "answered" && !j.yes && kind != "read" && (isNamed || action == "orders.paid") {
		if taps := ch.takeTaps(); taps != nil {
			q := voiceQuestion{ask: "pick", text: end.line}
			for _, x := range taps.choices {
				if id, ok := strings.CutPrefix(x.Value, "r:"); ok {
					q.choices = append(q.choices, VoiceChoice{Label: x.Label, Value: id})
				}
			}
			if len(q.choices) > 0 {
				if named.About != "" {
					q.text = named.About + ". " + q.text
				}
				end.state, end.line, end.reason, end.q = "unsorted", "", end.line, q
			}
		}
	}
	// No payments account yet (VC2): where to set one up, never a dead end.
	if strings.Contains(end.line, "Connect a payments account first") && !strings.Contains(end.line, "Settings › Payments") {
		end.line += " Set one up on the web, in Settings › Payments."
	}
	// The chat asked something back (VC0, option B): its own choices as
	// taps where it gave some, and Continue in chat, where the rest is
	// answered as typed; not when the chat only said why it could not, and
	// waits for nothing, as an answer there would not be understood.
	if end.state == "unsorted" && end.madeID == nil && j.words != "" {
		if taps := ch.takeTaps(); taps != nil && c != nil && c.state != stateIdle && end.q.ask == "words" && len(end.q.choices) == 0 {
			end.q = *taps
			if end.q.text == "" {
				end.q.text = end.reason
			}
		}
		if c != nil && c.state != stateIdle && end.q.ask == "words" && len(end.q.choices) == 0 {
			// The chat's own question: an answer is its reply, and the
			// question is in its words.
			end.q.ask = "chat"
			if q := strings.TrimSpace(end.reason); q != "" {
				end.q.text = q
			}
		}
		if end.q.ask != "again" {
			// A change is finished here: in the chat, the old record would stay.
			goesOn := c == nil || c.state != stateIdle || len(end.q.choices) > 0
			if goesOn && (j.follow == nil || j.follow.Op != followCorrect) {
				end.q.choices = append(end.q.choices, VoiceChoice{Label: "Continue in chat", Value: voiceContinue})
			}
		}
	}
	if j.follow != nil {
		voiceShowChange(j, &end)
	} else {
		end.as = voiceAs(j.words, dayPhrase)
	}
	s.voiceFinish(ctx, j, end)
}

// voicePriceAt is a price asked of somewhere else ("how much is rice at
// Dangote?").
var voicePriceAt = regexp.MustCompile(`(?i:\bhow\s+much\b|\bprice\b).*\b(?i:at|from|for)\s+(\p{Lu}[\p{L}'’-]*)\W*$`)

// voiceAs are the words a command was read as, its day with them.
func voiceAs(words, day string) string {
	if day != "" {
		words += " " + day
	}
	return words
}

// voiceMeansCommand has the chat's model read words with a number to pay or
// buy for that no command of Taskiem's was read in ("abeg run 500 MTN card
// for 0803…"): true when it reads something to do, which the chat then does
// as if typed, waiting for the person's tap or proof. Talk, and anything it
// cannot place, stays a note; words with no such number are for the reader
// of voice's own (voice_ai.go), so the model is asked once.
func (s *Server) voiceMeansCommand(ctx context.Context, j voiceJob, ch *voiceChannel, addr string) bool {
	if j.forwarded || j.ai != "" || j.aiTried || accountRun(j.words) == "" {
		return false
	}
	c, ok := s.voiceChatOf(ctx, j, ch, addr, j.words)
	if !ok || s.ownForm(ctx, c, j.words) {
		return false
	}
	if can, err := s.modelCanRead(ctx, c); !can || err != nil {
		return false
	}
	c.engine, c.engineText = s.engineReadChat(ctx, c, j.words), j.words
	got, err := s.askModel(ctx, c, j.words)
	if got == nil || err != nil || got.outcome != "valid" {
		return false
	}
	switch got.res.Kind {
	case understand.Action, understand.Command, understand.Tool, understand.Ask:
		return true
	}
	return false
}

// voiceChatOf is the chat of who said a command, in its business, as the
// reader asks it what words say (nothing is said to anyone): with their
// rights, capped as on a business's own app when said there.
func (s *Server) voiceChatOf(ctx context.Context, j voiceJob, ch chatChannel, addr, words string) (*chat, bool) {
	tenant, user := j.tenant, j.user
	p, err := s.voicePrincipal(ctx, j)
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
	c := &chat{ch: ch, addr: addr, p: p, tenant: tenants[i], tenants: tenants, saidAt: j.saidAt, in: whatsapp.Inbound{Type: "text", Text: words}}
	c.lang = s.chooseLang(ctx, tenant, addr, words)
	return c, true
}

// voiceConfirming: the chat waits for a Yes: its own read-back, or a
// debt's or a debt payment's ("Reply yes or cancel").
func voiceConfirming(c *chat) bool {
	return c.state == stateConfirming || c.state == stateCollecting && c.data.Debt != nil && c.data.Debt.Phase == "confirm"
}

// voiceKind reads what the words say before anything is done: at_once,
// held, pay, waiting (a change that waits for a tap), read, or "" (no
// action read); the action, and its amount in kobo when it has one.
func (s *Server) voiceKind(ctx context.Context, j voiceJob, ch chatChannel, addr string) (string, string, int64, voiceReading) {
	c, ok := s.voiceChatOf(ctx, j, ch, addr, j.words)
	if !ok {
		return "", "", 0, voiceReading{}
	}
	// The school's words, as the school reads them (chat_school_words.go):
	// before money in, which at a school is fees.
	if kind, id, amount, rd, ok := s.voiceSchoolKind(ctx, c, j.words, j.forwarded); ok {
		return kind, id, amount, rd
	}
	// Money that came from someone ("received 50,000 from Bisi"): for what
	// they owe, asked first; never goods (VT1).
	if _, kobo, _, ok := moneyFrom(j.words); ok {
		return "waiting", "owe.paid", kobo, voiceReading{}
	}
	// Airtime, data, electricity and TV (VC1): money out, as a payment is:
	// prepared by the chat, never a Yes said for the person; paid only with
	// the PIN on the person's device.
	if a, ok := readAirtime(j.words); ok {
		return "pay", "bills.buy", a.AmountKobo, voiceReading{}
	}
	// Automations (VC5, automation_words.go): what ran, answered; "run
	// <name>" held for Run (VD4), never started by the words alone.
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(j.words), "?!."))
	if m := didRunRe.FindStringSubmatch(t); ranTodayRe.MatchString(t) || m != nil && s.automationCalled(ctx, c, m[1]+m[2], false) {
		return "read", "auto.status", 0, voiceReading{}
	} else if m := runAutoRe.FindStringSubmatch(t); m != nil && !voicePaysStaff(t) && s.automationCalled(ctx, c, m[1], true) {
		return "held", "auto.run", 0, voiceReading{}
	}
	// Invoices in words (VC3, invoice_words.go): sending or reminding is
	// held for Send; voiding waits for a tap; paid the invoice is recorded
	// as a payment is; who owes and how much are answers.
	if t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(j.words), "?!.")); s.Invoices != nil {
		switch {
		case sendInvoiceRe.MatchString(t):
			return "held", "owe.send", 0, voiceReading{}
		case voidInvoiceRe.MatchString(t):
			return "waiting", "invoice.void", 0, voiceReading{}
		case paidInvoiceRe.MatchString(t):
			return "at_once", "owe.paid", 0, voiceReading{}
		case notPaidRe.MatchString(t), owingRe.MatchString(t):
			return "read", "owe.list", 0, voiceReading{}
		}
	}
	// Stock in people's words (VC4, stock_words.go): counts and losses of
	// what the business stocks are recorded at once, as counts are; prices
	// and what is low, answers.
	if s.voiceKeepsStock(ctx, j.tenant) {
		switch said, _, _ := s.stockSaid(ctx, c, j.words); said {
		case "low":
			return "read", "stock.low", 0, voiceReading{}
		case "price":
			return "read", "stock.one", 0, voiceReading{}
		case "count":
			return "at_once", "stock.count", 0, voiceReading{}
		case "adjust":
			return "at_once", "stock.adjust", 0, voiceReading{}
		case "remain":
			// Neither says who counted, nor why it is gone: on a tap.
			return "waiting", "stock.count", 0, voiceReading{}
		case "remove":
			return "waiting", "stock.adjust", 0, voiceReading{}
		case "reprice":
			// A price is changed on a tap, never at once.
			return "waiting", "products.price", 0, voiceReading{}
		}
	}
	// A payment the chat reads by its own words ("pay Tunde 5k", "send
	// 5k to Chidi Okeke"): money out, whoever it is to (VC2).
	if p, ok := readPayWords(j.words); ok {
		if eng := engineRead(j.words, s.chatActionsFor(ctx, c), understanding.Options{Known: s.chatKnown(ctx, c, knownKindsFor(engineSaid(understanding.Read(j.words, understanding.Options{}), s.chatActionsFor(ctx, c))))}); eng.Action == "" {
			action := "pay.person"
			if p.AccountNumber != "" || p.Digits != "" {
				action = "pay.account"
			}
			return "pay", action, p.AmountKobo, voiceReading{}
		}
	}
	if _, ok := readBillWords(j.words); ok {
		return "pay", "bills.buy", 0, voiceReading{}
	}
	// Bought for oneself, or paid, with a number or an amount to be asked
	// for (VT3, chat_everyday_answers.go).
	switch mineSaid(j.words) {
	case "airtime", "light", "tv":
		return "pay", "bills.buy", 0, voiceReading{}
	case "pay":
		return "pay", "pay.person", 0, voiceReading{}
	}
	actions := s.chatActionsFor(ctx, c)
	plain := understanding.Read(j.words, understanding.Options{})
	said := engineSaid(plain, actions)
	if len(said) == 0 {
		// The chat's own command, said in full (VT2, voice_typed.go).
		kind, id := s.voiceTyped(ctx, c, j.words)
		return kind, id, 0, voiceReading{}
	}
	er := engineRead(j.words, actions, understanding.Options{Known: s.chatKnown(ctx, c, knownKindsFor(said))})
	// Someone else's words sent on: never done at once (§16).
	er.forwarded = er.forwarded || j.forwarded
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
			if said[0].ID == "buying.order" && s.orderNamesShop(ctx, c, j.words) {
				// No supplier of ours, but a business on Taskiem: its
				// shop's order, as typed (shopNamed), never "which supplier?".
				return "waiting", "buying.order", 0, voiceReading{}
			}
			half := engineReading{Action: said[0].ID, Values: values, Missing: miss, Unsure: unsure, forwarded: j.forwarded}
			bare := false
			if voiceAtOnce[said[0].ID] && !j.forwarded {
				half, bare = voiceBareAmount(plain, said[0], half)
			}
			// Whole once its one figure is the amount, or answered whole:
			// what it says is read as said.
			if whole := bare && len(half.Missing) == 0; !whole && (len(miss) > 0 || !j.answered || j.yes) {
				if kind, id := s.voiceTyped(ctx, c, j.words); kind != "" {
					return kind, id, 0, voiceReading{}
				}
				return "", "", 0, voiceReading{er: half, a: said[0], ok: true}
			}
			er, a, ok = half, said[0], true
		}
		if !ok {
			if kind, id := s.voiceTyped(ctx, c, j.words); kind != "" {
				return kind, id, 0, voiceReading{}
			}
			return "", "", 0, voiceReading{er: er}
		}
	}
	if voiceAtOnce[a.ID] && len(er.Unsure) > 0 && !er.forwarded {
		er, _ = voiceBareAmount(plain, a, er)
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

// voicePartHook is told before each thing of one recording is read (the
// tests stand in for the time it takes; voice_parts_export_test.go).
var voicePartHook atomic.Pointer[func(tenant uuid.UUID, part int)]

// voiceBareAfter are the words that may follow a figure said as money:
// what it was on, for or to, how it was paid, when. Any other word makes
// it a count ("3 generators", "2 customers").
var voiceBareAfter = map[string]bool{"on": true, "for": true, "to": true, "at": true, "from": true, "by": true, "and": true, "cash": true,
	"transfer": true, "pos": true, "card": true, "today": true, "yesterday": true, "naira": true, "only": true, "in": true, "out": true}

// voiceBareMoney reports whether a bare figure reads as money: ₦50 or
// more, and nothing after it but the end or a word of voiceBareAfter.
func voiceBareMoney(text string, f understanding.Entity) bool {
	if f.Kobo < 5000 || f.Span.End > len(text) {
		return false
	}
	next := strings.Fields(strings.ToLower(strings.TrimLeft(text[f.Span.End:], " ,.;")))
	return len(next) == 0 || voiceBareAfter[strings.Trim(next[0], ",.;:!?")]
}

// voiceBareAmount takes a figure said with no "naira" or "k" as the
// action's amount ("spent four thousand five hundred on diesel", VF9):
// when the words hold that one figure and no other, its money field
// missing or in doubt is that figure, no longer asked. Two figures ("sold
// 3 rice for 4500") still wait. true when it took the figure.
func voiceBareAmount(plain *understanding.Analysis, a chatAction, er engineReading) (engineReading, bool) {
	figures := plain.All(understanding.KindAmount)
	if len(figures) != 1 || !voiceBareMoney(plain.Text, figures[0]) {
		return er, false
	}
	took := false
	for _, f := range a.Fields {
		if f.Kind != "money" {
			continue
		}
		k, read := parseKobo(er.Values[f.Key])
		switch {
		case slices.Contains(er.Missing, f.Key) && er.Values[f.Key] == "":
		case slices.Contains(er.Unsure, f.Key) && read && k == figures[0].Kobo:
		default:
			continue
		}
		if er.Values == nil {
			er.Values = map[string]string{}
		} else if !took {
			er.Values = maps.Clone(er.Values)
		}
		er.Values[f.Key] = nairaWords(figures[0].Kobo)
		er.Missing = slices.DeleteFunc(slices.Clone(er.Missing), func(x string) bool { return x == f.Key })
		er.Unsure = slices.DeleteFunc(slices.Clone(er.Unsure), func(x string) bool { return x == f.Key })
		took = true
	}
	return er, took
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
func voiceLine(text string) string { return voiceLines(text, 2) }

// voiceLines is voiceLine with its first n lines.
func voiceLines(text string, n int) string {
	text = strings.NewReplacer("*", "", "_", "", "~", "", "```", "").Replace(strings.TrimSpace(text))
	lines := strings.Split(text, "\n")
	var kept []string
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" {
			kept = append(kept, l)
		}
		if len(kept) == n {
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
	if err := s.voiceSealOld(ctx); err != nil {
		errs = append(errs, err)
	}
	// Score readings' parts past their keeping time (schools_readings.go).
	if err := s.readingAudioSweep(ctx); err != nil {
		errs = append(errs, err)
	}
	// Customers' voice notes past their keeping time, or whose message is
	// gone (voice_customers.go).
	if err := s.customerVoiceSweep(ctx); err != nil {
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

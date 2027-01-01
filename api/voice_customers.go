package api

// Customers and parents by voice (docs/spec/voice.md D24, §35, §36; V7).
//
// A customer's voice note to a business with voice on (on WhatsApp, to
// the business's own number, or in the Taskiem app) is kept for the
// business's customers' keeping time (30 days unless chosen), in its own
// private storage as its own recordings are, and put in words where the
// month's voice minutes allow (counted in voice_answers_heard, with no
// member); over them it is kept, not put in words. The first kept in a
// thread brings the notice, once. Its words, or a typed message, asking
// about the customer's own orders or what they owe, are answered at once
// from their own records only (customer_answers, on by default); a parent
// on a school's number is answered about their own children only. What
// reads as an order or a promise to pay becomes a card for staff: never
// made on its own.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/orders/read"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// customerVoiceSet is a business's settings for its customers' voice
// notes: voice on, questions answered at once, and how long recordings
// are kept.
type customerVoiceSet struct {
	on, answers bool
	keep        int
}

func customerVoiceSetTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (customerVoiceSet, error) {
	v := customerVoiceSet{on: true, answers: true, keep: 30}
	err := tx.QueryRow(ctx, `SELECT voice_on, customer_answers, customer_keep_days FROM tenant_voice_settings WHERE tenant_id = $1`, tenant).
		Scan(&v.on, &v.answers, &v.keep)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, nil
	}
	return v, err
}

// customerVoiceView is a customer's voice note as each side shows it.
type customerVoiceView struct {
	Seconds int    `json:"seconds"`
	Words   string `json:"words"`
	State   string `json:"state"`
	// TooLong is why it was not put in words: longer than is read, not
	// the month's minutes.
	TooLong   bool       `json:"too_long,omitempty"`
	KeptUntil *time.Time `json:"kept_until"`
	Playable  bool       `json:"playable"`
	Answered  string     `json:"answered"`
	// DeletedBy is who deleted the recording before its time: "customer"
	// (DELETE on WhatsApp, or in their app) or "staff"; "" when kept or
	// past its time. Both copies carry it.
	DeletedBy string `json:"deleted_by"`
	// Quiet is, in the customer's own app only, the line under a voice
	// note that comes to the business: "Sent to Bola Stores: they answer
	// this one themselves."
	Quiet string `json:"quiet,omitempty"`
}

// suggestedOrder is an order read from a customer's words, for staff to
// make with a tap (Make the order) or change.
type suggestedOrder struct {
	DraftID uuid.UUID `json:"draft_id"`
	// Version is the draft's version as shown: Make the order sends it
	// back, and a draft changed since is not made (409 draft_changed).
	Version   int                  `json:"version"`
	Lines     []suggestedOrderLine `json:"lines"`
	Delivery  string               `json:"delivery"`
	TotalKobo int64                `json:"total_kobo"`
	Ready     bool                 `json:"ready"`
	Made      *suggestedMade       `json:"made,omitempty"`
}

type suggestedOrderLine struct {
	Name      string `json:"name"`
	Qty       int64  `json:"qty"`
	PriceKobo int64  `json:"price_kobo"`
	ProductID string `json:"product_id"`
}

type suggestedMade struct {
	Reference   string     `json:"reference,omitempty"`
	OrderStatus string     `json:"order_status,omitempty"`
	PlanID      *uuid.UUID `json:"plan_id,omitempty"`
}

// suggestedPlan is a parent's promise to pay, read from their words, for
// the bursar to record.
type suggestedPlan struct {
	StudentID   uuid.UUID      `json:"student_id"`
	StudentName string         `json:"student_name"`
	OwedKobo    int64          `json:"owed_kobo"`
	Parts       []planPart     `json:"parts"`
	Made        *suggestedMade `json:"made,omitempty"`
}

type planPart struct {
	AmountKobo int64  `json:"amount_kobo"`
	On         string `json:"on"`
}

// customerNote is a customer's voice note to keep and put in words.
type customerNote struct {
	tenant, chat, message uuid.UUID
	subject, channel      string
	// records is the subject their own records are found by (the names
	// prompt's order references, a school's family): on WhatsApp the
	// number's, in the app the person's phone now (appOwnSubjectTx); ""
	// for none. subject is what the note's words are sealed under.
	records string
	person  *uuid.UUID
	data    []byte
	mime    string
	// path is the business's copy already kept (the app's), else "".
	path, ptype string
	language    string
}

// keepCustomerVoice keeps a customer's voice note and puts it in words
// where the month allows: its words ("" for none) and its row. The
// recording is kept (where storage is set up) whether or not it is put in
// words; data is cleared after.
func (s *Server) keepCustomerVoice(ctx context.Context, n customerNote) (string, uuid.UUID, error) {
	defer clear(n.data)
	lim := s.Voice.Limits.WithDefaults()
	audio := voice.Audio{Data: n.data, MimeType: n.mime, Language: n.language}
	dur, checkErr := voice.Check(audio, lim)
	if checkErr != nil {
		dur, _ = voice.Duration(n.data, n.mime)
	}
	seconds := min(600, int((dur+time.Second-1)/time.Second))
	limit, err := s.voiceMonthLimit(ctx, n.tenant)
	if err != nil {
		return "", uuid.Nil, err
	}
	var set customerVoiceSet
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{n.tenant}, func(tx pgx.Tx) error {
		var err error
		set, err = customerVoiceSetTx(ctx, tx, n.tenant)
		return err
	}); err != nil {
		return "", uuid.Nil, err
	}
	if !set.on {
		return "", uuid.Nil, nil
	}
	stored := false
	if n.path == "" && s.Media != nil {
		f, err := s.Media.PutChatFile(ctx, n.tenant, n.data)
		if err != nil {
			s.Logger.Warn("customer voice: keeping a recording", "tenant", n.tenant, "err", err)
		} else {
			n.path, n.ptype, stored = f.Path, f.Type, true
		}
	}
	said := uuid.Must(uuid.NewV7())
	over, notice := checkErr != nil, false
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{n.tenant}, func(tx pgx.Tx) error {
		// The business's month, held while this one is counted in it.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('voice-allowance:' || $1::text, 0))`, n.tenant); err != nil {
			return err
		}
		u, err := voiceUseTx(ctx, tx, n.tenant, uuid.Nil)
		if err != nil {
			return err
		}
		if limit > 0 && u.monthSeconds+seconds > limit*60 {
			over = true
		}
		state := "reading"
		if over {
			state = "not_worded"
		}
		var path, ptype *string
		var until *time.Time
		if n.path != "" {
			t := time.Now().AddDate(0, 0, set.keep)
			path, ptype, until = &n.path, &n.ptype, &t
		}
		if _, err := tx.Exec(ctx, `INSERT INTO customer_said (id, tenant_id, message_id, conversation_id, channel, voice, seconds, state, audio_path, audio_type, audio_until)
			VALUES ($1, $2, $3, $4, $5, true, $6, $7, $8, $9, $10)`, said, n.tenant, n.message, n.chat, n.channel, seconds, state, path, ptype, until); err != nil {
			return err
		}
		if !over {
			// Counted as it is put in words, in the same hold.
			if _, err := tx.Exec(ctx, `INSERT INTO voice_answers_heard (tenant_id, user_id, command_id, seconds) VALUES ($1, NULL, NULL, $2)`, n.tenant, max(seconds, 1)); err != nil {
				return err
			}
		}
		if n.path != "" {
			tag, err := tx.Exec(ctx, `UPDATE customer_conversations SET voice_notice_at = now() WHERE tenant_id = $1 AND id = $2 AND voice_notice_at IS NULL`, n.tenant, n.chat)
			if err != nil {
				return err
			}
			notice = tag.RowsAffected() == 1
		}
		return nil
	})
	if err != nil {
		if stored {
			s.dropChatFile(ctx, n.tenant, n.path)
		}
		return "", uuid.Nil, err
	}
	if notice {
		s.sayVoiceNotice(ctx, n, set.keep)
	}
	if over {
		s.personVoice(ctx, n.tenant, n.person, n.message)
		if errors.Is(checkErr, voice.ErrTooLong) {
			s.sayVoiceTooLong(ctx, n)
		}
		return "", said, nil
	}
	audio.Prompt = s.customerVoicePrompt(ctx, n.tenant, n.records, n.person)
	tctx, cancel := context.WithTimeout(ctx, voiceTranscribeTimeout)
	got, err := s.Voice.Provider.Transcribe(tctx, audio)
	cancel()
	// No words heard, or the speech service failed: then it comes to the
	// business with no words, to be played.
	text, none := "", "nothing_heard"
	if err == nil {
		text = strings.TrimSpace(got.Text)
	} else if !errors.Is(err, voice.ErrEmpty) {
		none = "to_business"
		s.Logger.Warn("customer voice: transcribing", "provider", s.Voice.Provider.Name(), "err", err)
	}
	if utf8.RuneCountInString(text) > voiceMaxTranscript {
		text = string([]rune(text)[:voiceMaxTranscript])
	}
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{n.tenant}, func(tx pgx.Tx) error {
		if text == "" {
			_, err := tx.Exec(ctx, `UPDATE customer_said SET state = $3 WHERE tenant_id = $1 AND id = $2`, n.tenant, said, none)
			return err
		}
		words, err := pii.SealText(ctx, s.Store.PII, tx, n.tenant, n.subject, "other", text)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE customer_said SET words = $3 WHERE tenant_id = $1 AND id = $2`, n.tenant, said, words); err != nil {
			return err
		}
		body, err := pii.SealText(ctx, s.Store.PII, tx, n.tenant, n.subject, "other", "Voice note: "+text)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE customer_messages SET body = $3 WHERE tenant_id = $1 AND id = $2 AND conversation_id = $4`, n.tenant, n.message, body, n.chat)
		return err
	})
	if err != nil {
		return "", said, err
	}
	s.personVoice(ctx, n.tenant, n.person, n.message)
	return text, said, nil
}

// sayVoiceTooLong asks a customer whose voice note is longer than is put
// in words to say it in shorter parts or type it: in its thread, on
// WhatsApp or in the app, once an hour at most. The business has the
// recording to play.
func (s *Server) sayVoiceTooLong(ctx context.Context, n customerNote) {
	if !s.limiter("customer-voice-long:"+n.chat.String(), time.Hour, 1).Allow() {
		return
	}
	var business string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{n.tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, n.tenant).Scan(&business)
	}); err != nil {
		return
	}
	l := lang.EN
	if tc, err := s.tenantChannel(ctx, n.tenant); err == nil {
		l = tc.Default
	}
	if _, _, err := s.sendCustomer(ctx, n.tenant, n.chat.String(), customerSend{Text: tr(l, "customer.voice.too_long", "business", business), SenderID: "system:voice", SenderName: business, Line: n.channel}); err != nil {
		s.Logger.Warn("customer voice: asking to say it shorter", "tenant", n.tenant, "err", err)
	}
}

// customerVoiceOff is a voice note sent on WhatsApp to a business with
// voice off: it still reaches the business, as a message that says one
// was sent, and the customer is asked to type it (once an hour at most).
func (s *Server) customerVoiceOff(ctx context.Context, tenant, chat, message uuid.UUID, subject string, l lang.Tag) {
	var business string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		body, err := pii.SealText(ctx, s.Store.PII, tx, tenant, subject, "other", "Sent a voice note. Voice is off, so it can't be played here.")
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE customer_messages SET body = $3 WHERE tenant_id = $1 AND id = $2 AND conversation_id = $4`, tenant, message, body, chat); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business)
	}); err != nil {
		s.Logger.Warn("customer voice: one sent with voice off", "tenant", tenant, "err", err)
		return
	}
	if !s.limiter("customer-voice-off:"+chat.String(), time.Hour, 1).Allow() {
		return
	}
	if _, _, err := s.sendCustomer(ctx, tenant, chat.String(), customerSend{Text: tr(l, "customer.voice.off", "business", business), SenderID: "system:voice", SenderName: business, Line: lineWhatsApp}); err != nil {
		s.Logger.Warn("customer voice: asking to type it", "tenant", tenant, "err", err)
	}
}

// sayVoiceNotice says, once in a thread, that voice notes are kept: on
// WhatsApp a message from the business; in the app, a line the person's
// copy of the chat shows (voice_notice).
func (s *Server) sayVoiceNotice(ctx context.Context, n customerNote, days int) {
	var business string
	l := lang.EN
	if tc, err := s.tenantChannel(ctx, n.tenant); err == nil {
		l = tc.Default
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{n.tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, n.tenant).Scan(&business)
	}); err != nil {
		return
	}
	text := tr(l, "customer.voice.notice", "days", strconv.Itoa(days), "business", business)
	if n.channel == lineApp {
		if n.person == nil {
			return
		}
		if err := db.InPersonTx(ctx, s.Store.Pool, *n.person, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE person_conversations SET voice_notice = $3 WHERE person_id = $1 AND tenant_id = $2`, *n.person, n.tenant, text)
			return err
		}); err != nil {
			s.Logger.Warn("customer voice: the notice in the app", "err", err)
		}
		return
	}
	if _, _, err := s.sendCustomer(ctx, n.tenant, n.chat.String(), customerSend{Text: text, SenderID: "system:voice", SenderName: business, Line: lineWhatsApp}); err != nil {
		s.Logger.Warn("customer voice: the notice", "tenant", n.tenant, "err", err)
	}
}

// voiceNoticeLine is the notice's words where the business keeps its
// customers' voice notes (voice on), else "".
func (s *Server) voiceNoticeLine(ctx context.Context, tenant uuid.UUID, business string) string {
	tc, err := s.tenantChannel(ctx, tenant)
	if err != nil || !s.voiceOn(tc) || s.Media == nil {
		return ""
	}
	var set customerVoiceSet
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		set, err = customerVoiceSetTx(ctx, tx, tenant)
		return err
	}); err != nil || !set.on {
		return ""
	}
	return tr(tc.Default, "customer.voice.notice", "days", strconv.Itoa(set.keep), "business", business)
}

// customerVoicePrompt is what the speech service is told to expect: the
// business's product and service names and this customer's own order
// references; for a school's parent, their children's first names. Never
// another customer's.
func (s *Server) customerVoicePrompt(ctx context.Context, tenant uuid.UUID, subject string, person *uuid.UUID) string {
	var words []string
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if subject == "" {
			// No number of theirs now: their own orders by the person only.
			subject = "-"
		}
		if fam, err := schools.GuardianFamily(ctx, tx, tenant, subject); err == nil && fam != uuid.Nil {
			if kids, err := s.schoolsSvc().AskChildren(ctx, tx, tenant, fam, ""); err == nil {
				for _, c := range kids {
					words = append(words, c.FirstName())
				}
			}
			return nil
		}
		if items, err := storefront.Catalogue(ctx, tx, tenant); err == nil {
			for _, it := range items {
				if it.Name != "" && len(words) < 60 {
					words = append(words, it.Name)
				}
			}
		}
		rows, err := tx.Query(ctx, `SELECT reference FROM storefront_orders WHERE tenant_id = $1 AND (subject_id = $2 OR ($3::uuid IS NOT NULL AND person_id = $3))
			ORDER BY created_at DESC LIMIT 5`, tenant, subject, person)
		if err != nil {
			return err
		}
		refs, err := pgx.CollectRows(rows, pgx.RowTo[string])
		words = append(words, refs...)
		return err
	})
	p := strings.Join(words, ", ")
	if r := []rune(p); len(r) > 600 {
		p = string(r[:600])
	}
	return p
}

// --- answered at once ---

// customerAsk is a customer's words to answer: typed, or a voice note's
// (said, its row).
type customerAsk struct {
	tenant, chat, message uuid.UUID
	subject, line         string
	// records is the subject their own records are found by, as for
	// customerNote: never an app thread's subject_id as it was made.
	records string
	person  *uuid.UUID
	words   string
	said    uuid.UUID
	// orders: the line's words are read for an order (WhatsApp): words
	// that also read as one are read so first.
	orders bool
}

var (
	askCustomerOrderRe = regexp.MustCompile(`\b(my|our|the|una|i|me)\s+(order|orders|delivery|package|parcel|food|goods|items|things|stuff)\b|\border\s+(don|dey|go|is|has)\b`)
	askCustomerState   = []string{"ready", "where", "reach", "status", "arrive", "arrived", "coming", "come", "on the way", "track", "done", "when", "how far", "sent", "dispatched", "left"}
	askCustomerOwe     = []string{"owe", "owing", "my balance", "my debt", "outstanding", "my bill", "how much i get to pay", "how much remain", "how much i go pay", "wetin i owe", "how much do i still", "invoice", "invoices", "how much be my"}
	askPidgin          = []string{"una", "abeg", "dey", "wetin", "don", "abi", "oga", "sef", "na", "i go", "no be", "make i", "how far", "wey"}
)

// askPlain is a customer's words in small letters, a space between them
// and at each end.
func askPlain(words string) string {
	return " " + strings.Join(strings.FieldsFunc(strings.ToLower(strings.ReplaceAll(words, "’", "'")), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '\''
	}), " ") + " "
}

// readCustomerAsk is what a customer's words ask about their own records:
// "order" (is it ready, where is it), "owe" (what they owe, their
// invoices), or "" for anything else; and whether it is in Pidgin.
func readCustomerAsk(words string) (string, bool) {
	t := askPlain(words)
	pidgin := has(t, askPidgin)
	switch {
	case has(t, askCustomerOwe):
		return "owe", pidgin
	case askCustomerOrderRe.MatchString(t) && has(t, askCustomerState):
		return "order", pidgin
	}
	return "", pidgin
}

var (
	// customerPaidRe is a customer saying they paid, or do not owe;
	// customerPaidFor, what they paid for named in a plain question ("is
	// the one I paid for ready").
	customerPaidRe = regexp.MustCompile(`\b(?:i|we|i've|we've)\s+(?:(?:have|had|has|just|already|even|don|did)\s+)*(?:paid|settled|transferred)\b|` +
		`\b(?:don|already|did)\s+(?:pay|settle|transfer)\b|\b(?:sent|made|don\s+send|don\s+make)\s+(?:(?:una|you|the|my|your)\s+)*(?:money|payment|transfer)\b|` +
		`\bpaid\s+already\b|\b(?:is|was|it's)\s+already\s+paid\b|\b(?:has|have)\s+been\s+paid\b|\bdebit\s+alert\b|` +
		`\b(?:not|no|never|don't|dont|doesn't|didn't)\s+(?:dey\s+)?(?:owe|owing)\b`)
	customerPaidFor = regexp.MustCompile(`\b(?:order|orders|one|ones|item|items|thing|things|food|goods|package|what)\s+(?:that\s+)?(?:i|we)\s+(?:(?:have|just|already|don)\s+)*(?:paid|pay)\s+for\b`)
	// customerUndoRe is wanting to cancel, or their money back.
	customerUndoRe = regexp.MustCompile(`\b(?:cancel|cancellation|cancelling|refund|refunded|refunds)\b|\bmoney\s+back\b|\b(?:return|give\s+me(?:\s+back)?|bring\s+back)\s+(?:me\s+)?my\s+money\b|` +
		`\b(?:no|not|don't|dont)\s+(?:longer\s+)?(?:want|need)\b|\bno\s+(?:dey\s+)?want\b|\bchanged?\s+my\s+mind\b`)
	// customerWrongRe is a complaint, of a shop's or a school's.
	customerWrongRe = regexp.MustCompile(`\bcomplain(?:t|ts|ing)?\b|\b(?:not|un|no\s+dey)\s*happy\b|\b(?:disappointed|disappointing|angry|annoyed|vex|vexing|nonsense|rubbish|terrible|horrible|worst|useless|mistake|error|wrong|incorrect|scam|scammed|cheat|cheated|cheating|fraud|thief|thieves)\b|\b(?:too|very|so)\s+bad\b`)
	// customerLateRe is a complaint about an order: late, spoilt, short.
	customerLateRe = regexp.MustCompile(`\b(?:late|delay|delayed|delaying|spoilt|spoiled|spoil|damaged|broken|missing|incomplete|leaking|stale|fake)\b|\bnot\s+(?:complete|on\s+time|coming\s+on\s+time|what\s+(?:i|we)\s+(?:ordered|asked|wanted|bought))\b|\btoo\s+long\b|` +
		`\b(?:tired\s+of|been|still|dey|keep)\s+wait(?:ing)?\b|\bsince\s+(?:morning|afternoon|yesterday|last|monday|tuesday|wednesday|thursday|friday|saturday|sunday)\b`)
	// customerNotCome is an order said never to have come; with a question
	// beside it, it is asking where it is.
	customerNotCome = regexp.MustCompile(`\b(?:not|never|hasn't|haven't|didn't)\s+(?:yet\s+)?(?:arrived?|come|came|reach|reached|receive|received|get|gotten|got|see|seen|delivered)\b`)
	customerAsksRe  = regexp.MustCompile(`\b(?:where|when|how\s+far|status|track|ready)\b`)
)

// customerForStaff reports whether a customer's words want to cancel or
// complain, ask for money back, or say they paid or do not owe: left to
// the business's people, never answered as if only a question.
func customerForStaff(words string) bool {
	t := askPlain(words)
	return parentForStaff(words) || customerLateRe.MatchString(t) || customerNotCome.MatchString(t) && !customerAsksRe.MatchString(t)
}

// parentForStaff is customerForStaff for a parent: "late" and "missing"
// are a school's own words.
func parentForStaff(words string) bool {
	t := askPlain(words)
	return customerPaidRe.MatchString(customerPaidFor.ReplaceAllString(t, " ")) || customerUndoRe.MatchString(t) || customerWrongRe.MatchString(t)
}

func has(text string, words []string) bool {
	for _, w := range words {
		if strings.Contains(text, " "+w+" ") {
			return true
		}
	}
	return false
}

// answerCustomer answers a customer's question about their own records at
// once, where the business has it on. true when nothing more is to read
// the words for an order: answered; a parent's words (answered, a
// promise, or for staff); or read for an order already (words that also
// read as one, a.orders: the order first, answered only when no order
// lines are found).
func (s *Server) answerCustomer(ctx context.Context, a customerAsk) bool {
	var set customerVoiceSet
	var business string
	var family uuid.UUID
	var children []schools.AskChild
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{a.tenant}, func(tx pgx.Tx) error {
		var err error
		if set, err = customerVoiceSetTx(ctx, tx, a.tenant); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, a.tenant).Scan(&business); err != nil {
			return err
		}
		if a.records == "" {
			return nil // no number of theirs now: never a family by a number
		}
		if family, err = schools.GuardianFamily(ctx, tx, a.tenant, a.records); err != nil || family == uuid.Nil {
			return err
		}
		children, err = s.schoolsSvc().AskChildren(ctx, tx, a.tenant, family, "")
		return err
	})
	if err != nil {
		s.Logger.Warn("customer voice: answering", "tenant", a.tenant, "err", err)
		return false
	}
	if family != uuid.Nil {
		// A promise is read for the bursar with answering off too.
		s.answerParent(ctx, a, business, children, set.answers)
		return true
	}
	if !set.answers {
		s.markSaid(ctx, a, "to_business", "", nil)
		return false
	}
	kind, pidgin := readCustomerAsk(a.words)
	if customerForStaff(a.words) {
		kind = "" // to cancel, complain, or about money paid: a person answers
	}
	orderRead := false
	if kind != "" && a.orders && s.readsAsOrder(ctx, a.tenant, a.words) {
		// "Is my order ready? And 2 chapman": the order first; answered
		// only when no order lines are found in it.
		orderRead = true
		if s.readOrderFirst(ctx, a) {
			s.markSaid(ctx, a, "to_business", "", nil)
			return true
		}
	}
	l := lang.EN
	if tc, err := s.tenantChannel(ctx, a.tenant); err == nil {
		l = tc.Default
	}
	if pidgin {
		l = lang.PCM
	}
	var text string
	var card *customerCard
	if kind != "" {
		text, card, err = s.customerAnswerText(ctx, a, kind, business, l)
		if err != nil {
			s.Logger.Warn("customer voice: an answer", "tenant", a.tenant, "err", err)
		}
	}
	if text == "" {
		s.markSaid(ctx, a, "to_business", "", nil)
		return orderRead
	}
	s.sendAnswer(ctx, a, business, text, card)
	return true
}

// readsAsOrder reports whether a customer's words also read as an order:
// lines with how many, or a catalogue item named, where the business's
// customers' messages are read for orders.
func (s *Server) readsAsOrder(ctx context.Context, tenant uuid.UUID, words string) bool {
	if !s.ordersReadable(ctx, tenant) {
		return false
	}
	if _, shaped, _ := engineOrder(words); shaped {
		return true
	}
	items, err := s.catalogueFor(ctx, tenant)
	return err == nil && read.MightOrder(words, items)
}

// readOrderFirst reads a customer's words for an order now: true when
// order lines were found in them (a draft of this message, or its lines
// put onto the thread's draft).
func (s *Server) readOrderFirst(ctx context.Context, a customerAsk) bool {
	found := func(words string) bool {
		s.readCustomerOrder(a.tenant, a.chat, a.message, words)
		var found bool
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{a.tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM order_drafts WHERE tenant_id = $1 AND message_id = $2)
			OR EXISTS (SELECT 1 FROM customer_messages WHERE tenant_id = $1 AND id = $2 AND acted_at IS NOT NULL)`, a.tenant, a.message).Scan(&found)
		}); err != nil {
			s.Logger.Warn("customer voice: an order first", "tenant", a.tenant, "err", err)
		}
		return found
	}
	if found(a.words) {
		return true
	}
	// "Is my order ready? I want 2 jollof rice": the order alone, when it
	// is not found with the question beside it.
	rest := strings.TrimSpace(askedSentence.ReplaceAllString(a.words, " "))
	return rest != "" && rest != strings.TrimSpace(a.words) && s.readsAsOrder(ctx, a.tenant, rest) && found(rest)
}

// askedSentence is a whole sentence that ends as a question.
var askedSentence = regexp.MustCompile(`[^.?!\n]*\?+`)

// customerAnswerText is the answer to kind from the customer's own
// records with the business: their latest order, or what they owe and
// each invoice. "" when there is nothing of theirs to say.
func (s *Server) customerAnswerText(ctx context.Context, a customerAsk, kind, business string, l lang.Tag) (string, *customerCard, error) {
	var lines []string
	card := &customerCard{Type: "answer"}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{a.tenant}, func(tx pgx.Tx) error {
		t, err := s.customerThreadIn(ctx, tx, a.tenant, a.chat.String())
		if err != nil {
			return err
		}
		// Their own records only: the WhatsApp number's, and in the app
		// the person's phone now, never the app thread's subject as made
		// (a number they left may be another customer's now).
		subjects, err := s.ownSubjects(ctx, tx, a.tenant, t)
		if err != nil {
			return err
		}
		var person *uuid.UUID
		if t.app != nil {
			person = t.app.view.person
		}
		switch kind {
		case "order":
			if s.Orders == nil {
				return nil
			}
			var ref string
			err := tx.QueryRow(ctx, `SELECT reference FROM storefront_orders WHERE tenant_id = $1 AND (subject_id = ANY ($2) OR ($3::uuid IS NOT NULL AND person_id = $3))
				AND status NOT IN ('expired', 'declined', 'cancelled', 'refunded') AND created_at > now() - interval '60 days'
				ORDER BY created_at DESC LIMIT 1`, a.tenant, subjects, person).Scan(&ref)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			o, err := s.Orders.GetOrder(ctx, tx, a.tenant, ref)
			if err != nil {
				return err
			}
			// The customer's words for its state where the owner's are
			// the owner's ("waiting for you to accept"), else the shop's.
			status := tr(l, "customer.answer.status."+o.Status)
			if strings.HasPrefix(status, "customer.answer.status.") {
				status = tr(l, "wa.shop.status."+o.Status)
			}
			if strings.HasPrefix(status, "wa.shop.status.") {
				status = strings.ReplaceAll(o.Status, "_", " ")
			}
			lines = append(lines, tr(l, "customer.answer.order", "reference", o.Reference, "business", business, "status", status))
			if o.Fulfilment == "delivery" && o.Zone != "" {
				lines = append(lines, tr(l, "customer.answer.order_to", "zone", o.Zone))
			}
			// Who has it: the rider holding it on its way (their first
			// name, as the rider's own messages to them say).
			if o.Fulfilment == "delivery" && s.Dispatch != nil {
				d, err := s.Dispatch.HeldTx(ctx, tx, a.tenant, o.ID)
				if err != nil && !errors.Is(err, dispatch.ErrNoDelivery) {
					return err
				}
				if f := strings.Fields(d.Rider); err == nil && len(f) > 0 && d.Rider != pii.Erased && (d.Status == "accepted" || d.Status == "picked_up" || d.Status == "arrived") {
					lines = append(lines, tr(l, "customer.answer.with", "name", f[0]))
				}
			}
			total := o.DueKobo()
			lines = append(lines, tr(l, "customer.answer.order_total", "total", naira(total), "paid", naira(max(total-o.BalanceKobo(), 0))))
			link, err := s.Orders.ChatStatusLink(ctx, tx, a.tenant, o)
			if err != nil {
				return err
			}
			if link != "" {
				lines = append(lines, tr(l, "customer.answer.track", "url", link))
				card.URL, card.Label = link, "Track it"
			}
			card.Title, card.Status, card.TotalKobo, card.Reference = "Order "+o.Reference+" · "+capitalFirst(status), o.Status, &total, o.Reference
		case "owe":
			var due int64
			type inv struct {
				id     uuid.UUID
				number string
				due    int64
			}
			var invs []inv
			for _, sub := range subjects {
				rows, err := tx.Query(ctx, `SELECT id, number, total_kobo - paid_kobo FROM customer_invoices WHERE tenant_id = $1 AND customer_id = $2
					AND status IN ('recorded', 'sent', 'part_paid', 'overdue') AND total_kobo > paid_kobo ORDER BY created_at LIMIT 10`, a.tenant, sub)
				if err != nil {
					return err
				}
				list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (inv, error) {
					var x inv
					return x, r.Scan(&x.id, &x.number, &x.due)
				})
				if err != nil {
					return err
				}
				invs = append(invs, list...)
			}
			for _, x := range invs {
				due += x.due
			}
			// Orders not paid yet and on no invoice: never "nothing" with
			// one of them open. One done with no payment recorded may have
			// been paid by hand: the business answers.
			rows, err := tx.Query(ctx, `SELECT o.reference, o.due_kobo - o.paid_kobo, o.status = 'completed' FROM storefront_orders o
				WHERE o.tenant_id = $1 AND (o.subject_id = ANY ($2) OR ($3::uuid IS NOT NULL AND o.person_id = $3)) AND o.kind <> 'trade'
				  AND o.due_kobo > o.paid_kobo AND (o.paid_at IS NULL OR o.paid_kobo > 0) AND o.part_refunded_kobo = 0
				  AND (o.status = ANY ($4) OR o.status = 'completed' AND o.created_at > now() - interval '60 days')
				  AND NOT EXISTS (SELECT 1 FROM customer_invoices i WHERE i.tenant_id = o.tenant_id AND i.order_id = o.id AND i.voided_at IS NULL AND i.status <> 'draft')
				ORDER BY o.status = 'completed', o.created_at DESC LIMIT 5`, a.tenant, subjects, person, storefront.PayableStatuses)
			if err != nil {
				return err
			}
			unsure := false
			var orders []string
			var ref string
			var left int64
			var done bool
			if _, err := pgx.ForEachRow(rows, []any{&ref, &left, &done}, func() error {
				if done {
					unsure = true
					return nil
				}
				orders = append(orders, tr(l, "customer.answer.order_due", "reference", ref, "due", naira(left)))
				return nil
			}); err != nil {
				return err
			}
			if due == 0 && len(orders) > 0 {
				lines = append(append(lines, tr(l, "customer.answer.owe_no_invoice", "business", business)), orders...)
				card.Title, card.Status = lines[0], "owed"
				return nil
			}
			if due == 0 && unsure {
				return nil
			}
			if due == 0 {
				// Nothing owed is said only to a customer the business
				// knows (an order or an invoice of theirs); anyone else's
				// question comes to the business.
				var known bool
				if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM customer_invoices WHERE tenant_id = $1 AND customer_id = ANY ($2))
					OR EXISTS (SELECT 1 FROM storefront_orders WHERE tenant_id = $1 AND (subject_id = ANY ($2) OR ($3::uuid IS NOT NULL AND person_id = $3)))`,
					a.tenant, subjects, person).Scan(&known); err != nil || !known {
					return err
				}
				lines = append(lines, tr(l, "customer.answer.owe_none", "business", business))
				card.Title, card.Status = lines[0], "owed"
				return nil
			}
			lines = append(lines, tr(l, "customer.answer.owe", "business", business, "total", naira(due)))
			card.Title, card.Status, card.TotalKobo = lines[0], "owed", &due
			for _, x := range invs {
				lines = append(lines, tr(l, "customer.answer.invoice", "number", x.number, "due", naira(x.due)))
				if s.Invoices == nil {
					continue
				}
				iv, err := s.Invoices.Get(ctx, tx, a.tenant, x.id.String())
				if err != nil {
					return err
				}
				if link, err := s.Invoices.PageLink(ctx, tx, a.tenant, iv); err == nil && link != "" {
					lines = append(lines, tr(l, "customer.answer.pay", "url", link))
					if card.URL == "" {
						card.URL, card.Label = link, "Pay "+x.number
					}
				}
			}
			lines = append(lines, orders...)
		}
		return nil
	})
	if err != nil || len(lines) == 0 {
		return "", nil, err
	}
	card.Lines = lines[1:]
	if card.Title == "" {
		card.Title = lines[0]
	}
	return strings.Join(lines, "\n"), card, nil
}

// answerParent answers a parent from their own family's children only;
// a promise to pay becomes a plan for the bursar to record, whether or
// not questions are answered at once (answers).
func (s *Server) answerParent(ctx context.Context, a customerAsk, business string, children []schools.AskChild, answers bool) {
	now := time.Now()
	if plan := promisePlan(a.words, children, now); plan != nil {
		s.markSaid(ctx, a, "to_business", "", plan)
		return
	}
	if !answers {
		s.markSaid(ctx, a, "to_business", "", nil)
		return
	}
	fa := schools.ReadFamilyAsk(a.words, children, now)
	if parentForStaff(a.words) {
		fa.Kind = schools.AskNone
	}
	if fa.Kind == schools.AskNone || len(fa.Lines) == 0 {
		s.markSaid(ctx, a, "to_business", "", nil)
		return
	}
	card := &customerCard{Type: "answer", Title: fa.Lines[0], Lines: fa.Lines[1:], Status: fa.Kind}
	s.sendAnswer(ctx, a, business, fa.Text(), card)
}

// promisePlan is a parent's promise to pay for one of their children:
// the child named, else the one child owing.
func promisePlan(words string, children []schools.AskChild, now time.Time) *suggestedPlan {
	named := schools.AskWho(words, children)
	var child *schools.AskChild
	switch {
	case len(named) == 1:
		child = &named[0]
	case len(named) == 0:
		for i := range children {
			if children[i].OwedKobo() > 0 {
				if child != nil {
					return nil // more than one owing, none named: for staff
				}
				child = &children[i]
			}
		}
	}
	if child == nil || child.OwedKobo() <= 0 {
		return nil
	}
	list, ok := schools.ReadPromise(words, child.OwedKobo(), now)
	if !ok {
		return nil
	}
	p := &suggestedPlan{StudentID: child.ID, StudentName: child.Name, OwedKobo: child.OwedKobo()}
	for _, x := range list {
		p.Parts = append(p.Parts, planPart{AmountKobo: x.AmountKobo, On: x.DueOn})
	}
	return p
}

// sendAnswer sends an answer at once on the line the question came on
// (in the app, as an answer card) and marks the question answered.
func (s *Server) sendAnswer(ctx context.Context, a customerAsk, business, text string, card *customerCard) {
	in := customerSend{Text: text, SenderID: "system:voice", SenderName: business, Line: a.line}
	if a.line == lineApp {
		in.Card = card
	}
	if _, _, err := s.sendCustomer(ctx, a.tenant, a.chat.String(), in); err != nil {
		s.Logger.Warn("customer voice: sending an answer", "tenant", a.tenant, "err", err)
		s.markSaid(ctx, a, "to_business", "", nil)
		return
	}
	s.markSaid(ctx, a, "answered", text, nil)
}

// markSaid records what became of a customer's words: a voice note's
// row, or a typed message's (made when answered or a promise).
func (s *Server) markSaid(ctx context.Context, a customerAsk, state, answered string, plan *suggestedPlan) {
	if a.said == uuid.Nil && answered == "" && plan == nil {
		return // typed, for staff as any message is
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{a.tenant}, func(tx pgx.Tx) error {
		var ans, pl any
		var err error
		if answered != "" {
			if ans, err = pii.SealText(ctx, s.Store.PII, tx, a.tenant, a.subject, "other", answered); err != nil {
				return err
			}
		}
		if plan != nil {
			raw, _ := json.Marshal(plan)
			if pl, err = pii.SealText(ctx, s.Store.PII, tx, a.tenant, a.subject, "other", string(raw)); err != nil {
				return err
			}
		}
		if a.said == uuid.Nil {
			channel := a.line
			_, err := tx.Exec(ctx, `INSERT INTO customer_said (id, tenant_id, message_id, conversation_id, channel, voice, state, answered, plan)
				VALUES ($1, $2, $3, $4, $5, false, $6, $7, $8) ON CONFLICT (message_id) DO NOTHING`, uuid.Must(uuid.NewV7()), a.tenant, a.message, a.chat, channel, state, ans, pl)
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE customer_said SET state = CASE WHEN state = 'reading' THEN $3 ELSE state END, answered = COALESCE($4, answered), plan = COALESCE($5, plan)
			WHERE tenant_id = $1 AND id = $2`, a.tenant, a.said, state, ans, pl)
		return err
	})
	if err != nil {
		s.Logger.Warn("customer voice: marking a message", "tenant", a.tenant, "err", err)
		return
	}
	s.personVoice(ctx, a.tenant, a.person, a.message)
}

// personVoice writes the person's own copy of what became of their voice
// note (the app's), from the business's row.
func (s *Server) personVoice(ctx context.Context, tenant uuid.UUID, person *uuid.UUID, message uuid.UUID) {
	if person == nil {
		return
	}
	var v *customerVoiceView
	var business string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		views, err := s.saidViewsTx(ctx, tx, tenant, []uuid.UUID{message})
		if err != nil {
			return err
		}
		if x := views[message]; x != nil && x.voice != nil {
			v = x.voice
		}
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business)
	})
	if err != nil || v == nil {
		return
	}
	if v.State == "to_business" {
		l := lang.EN
		if tc, err := s.tenantChannel(ctx, tenant); err == nil {
			l = tc.Default
		}
		v.Quiet = tr(l, "customer.voice.quiet", "business", business)
	}
	err = db.InPersonTx(ctx, s.Store.Pool, *person, func(tx pgx.Tx) error {
		var own bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM person_files WHERE person_id = $1 AND message_id = $2 AND kind = 'file')`, *person, message).Scan(&own); err != nil {
			return err
		}
		// Their copy is the business's file: playable while it is kept,
		// and kept until the business's time (changed with keep_days;
		// null once deleted or swept).
		v.Playable = own && v.Playable
		raw, _ := json.Marshal(v)
		_, err := tx.Exec(ctx, `UPDATE person_messages SET voice = $3 WHERE person_id = $1 AND id = $2`, *person, message, raw)
		return err
	})
	if err != nil {
		s.Logger.Warn("customer voice: the person's copy", "err", err)
	}
}

// --- on the business's thread ---

// saidView is what a message's row adds to it.
type saidView struct {
	voice    *customerVoiceView
	answered string
	plan     *suggestedPlan
}

// saidViewsTx reads the rows of messages, opened.
func (s *Server) saidViewsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]*saidView, error) {
	out := map[uuid.UUID]*saidView{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT message_id, voice, seconds, state, words, answered, plan, audio_path IS NOT NULL, audio_until, made_kind, made_id, COALESCE(deleted_by, '')
		FROM customer_said WHERE tenant_id = $1 AND message_id = ANY ($2)`, tenant, ids)
	if err != nil {
		return nil, err
	}
	type raw struct {
		id                    uuid.UUID
		isVoice, kept         bool
		seconds               int
		state                 string
		words, answered, plan []byte
		until                 *time.Time
		madeKind              *string
		madeID                *uuid.UUID
		deletedBy             string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var x raw
		return x, r.Scan(&x.id, &x.isVoice, &x.seconds, &x.state, &x.words, &x.answered, &x.plan, &x.kept, &x.until, &x.madeKind, &x.madeID, &x.deletedBy)
	})
	if err != nil {
		return nil, err
	}
	open := func(b []byte) (string, error) {
		if len(b) == 0 {
			return "", nil
		}
		return s.openCustomerText(ctx, tx, tenant, b)
	}
	for _, x := range list {
		v := &saidView{}
		if v.answered, err = open(x.answered); err != nil {
			return nil, err
		}
		if x.isVoice {
			words, err := open(x.words)
			if err != nil {
				return nil, err
			}
			v.voice = &customerVoiceView{Seconds: x.seconds, Words: words, State: x.state, KeptUntil: x.until, Playable: x.kept, Answered: v.answered}
			if s.Voice != nil && x.state == "not_worded" {
				v.voice.TooLong = x.seconds > int(s.Voice.Limits.WithDefaults().MaxDuration/time.Second)
			}
			switch x.deletedBy {
			case "customer":
				v.voice.DeletedBy = "customer"
			case "business":
				v.voice.DeletedBy = "staff"
			}
		}
		if p, err := open(x.plan); err != nil {
			return nil, err
		} else if p != "" {
			var sp suggestedPlan
			if json.Unmarshal([]byte(p), &sp) == nil {
				if x.madeKind != nil && *x.madeKind == "plan" {
					sp.Made = &suggestedMade{PlanID: x.madeID}
				}
				v.plan = &sp
			}
		}
		out[x.id] = v
	}
	return out, nil
}

// customerSaidTx adds to a thread's messages their voice, answer, and the
// order or plan read from them.
func (s *Server) customerSaidTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, msgs []customerMessageView) error {
	var ids []uuid.UUID
	for _, m := range msgs {
		if !m.Mine {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	views, err := s.saidViewsTx(ctx, tx, tenant, ids)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT `+draftCols+draftFrom+` WHERE d.tenant_id = $1 AND d.message_id = ANY ($2) AND d.status IN ('open', 'asked', 'confirmed')`, tenant, ids)
	if err != nil {
		return err
	}
	drafts, err := s.scanDrafts(ctx, tx, tenant, rows)
	if err != nil {
		return err
	}
	orders := map[uuid.UUID]*suggestedOrder{}
	for _, d := range drafts {
		v := d.view()
		o := &suggestedOrder{DraftID: d.id, Version: d.version, Lines: []suggestedOrderLine{}, TotalKobo: v.TotalKobo, Ready: v.Ready}
		if v.Fulfilment == "delivery" {
			o.Delivery = v.Zone
		}
		for _, l := range v.Lines {
			o.Lines = append(o.Lines, suggestedOrderLine{Name: l.Name, Qty: l.Quantity, PriceKobo: l.PriceKobo, ProductID: l.ItemID})
		}
		if d.status == "confirmed" {
			o.Made, o.Ready = &suggestedMade{Reference: d.reference, OrderStatus: d.orderStatus}, false
		}
		orders[*d.message] = o
	}
	for i := range msgs {
		if v := views[msgs[i].ID]; v != nil {
			msgs[i].Voice, msgs[i].Answered, msgs[i].SuggestedPlan = v.voice, v.answered, v.plan
		}
		msgs[i].SuggestedOrder = orders[msgs[i].ID]
	}
	return nil
}

// saidOfThread is a message's row in a thread of the business: its id,
// the recording's path and type.
func (s *Server) saidOfThread(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, thread, message string) (uuid.UUID, uuid.UUID, *string, *string, error) {
	t, err := s.customerThreadIn(ctx, tx, tenant, thread)
	if err != nil {
		return uuid.Nil, uuid.Nil, nil, nil, err
	}
	msg, err := uuid.Parse(message)
	if err != nil {
		return uuid.Nil, uuid.Nil, nil, nil, pgx.ErrNoRows
	}
	var id uuid.UUID
	var path, ptype *string
	err = tx.QueryRow(ctx, `SELECT s.id, s.audio_path, s.audio_type FROM customer_said s JOIN customer_messages m ON m.id = s.message_id
		WHERE s.tenant_id = $1 AND m.conversation_id = ANY ($2) AND s.message_id = $3`, tenant, t.ids(), msg).Scan(&id, &path, &ptype)
	return id, msg, path, ptype, err
}

// customerVoicePlay is GET /v1/customer-chats/{id}/messages/{message}/voice:
// a customer's voice note as kept, to play.
func (s *Server) customerVoicePlay(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var path *string
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		_, _, path, _, err = s.saidOfThread(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"), chi.URLParam(r, "message"))
		return err
	})
	if err != nil {
		s.customerSendFail(w, r, err)
		return
	}
	if path == nil || s.Media == nil {
		s.fail(w, r, fmt.Errorf("%w: the recording is no longer kept", errGone))
		return
	}
	s.serveRecording(w, r, p.TenantID, *path)
}

func (s *Server) serveRecording(w http.ResponseWriter, r *http.Request, tenant uuid.UUID, path string) {
	data, ctype, err := s.Media.GetFile(r.Context(), tenant, path)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=300")
	serveChatFile(w, data, ctype, "", "voice")
}

// customerVoiceForget is DELETE …/voice: the recording deleted now (as a
// customer asks); the words stay.
func (s *Server) customerVoiceForget(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var person *uuid.UUID
	var msg uuid.UUID
	var path *string
	err := s.tx(r, func(tx pgx.Tx) error {
		id, m, pth, _, err := s.saidOfThread(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"), chi.URLParam(r, "message"))
		if err != nil {
			return err
		}
		if pth == nil {
			return pgx.ErrNoRows
		}
		msg, path = m, pth
		if err := forgetSaidTx(r.Context(), tx, p.TenantID, id, *pth, "business"); err != nil {
			return err
		}
		_ = tx.QueryRow(r.Context(), `SELECT c.person_id FROM customer_messages m JOIN customer_conversations c ON c.id = m.conversation_id WHERE m.tenant_id = $1 AND m.id = $2`, p.TenantID, m).Scan(&person)
		return auditTx(r, tx, "customer.voice.delete", m.String(), nil)
	})
	if err != nil {
		s.customerSendFail(w, r, err)
		return
	}
	if s.Media != nil {
		s.dropChatFile(r.Context(), p.TenantID, *path)
	}
	s.personVoice(r.Context(), p.TenantID, person, msg)
	w.WriteHeader(http.StatusNoContent)
}

// forgetSaidTx lets a recording go: its row no longer names it, nor the
// message's attachment (the app's copy, the same file). by: who deleted
// it ("customer", "business"), or "" for the keeping sweep.
func forgetSaidTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, path, by string) error {
	var msg *uuid.UUID
	if err := tx.QueryRow(ctx, `UPDATE customer_said SET audio_path = NULL, audio_type = NULL, audio_until = NULL, deleted_by = COALESCE(NULLIF($3, ''), deleted_by)
		WHERE tenant_id = $1 AND id = $2 RETURNING message_id`, tenant, id, by).Scan(&msg); err != nil {
		return err
	}
	if msg == nil {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE customer_messages SET attachment = attachment - 'path' WHERE tenant_id = $1 AND id = $2 AND attachment->>'path' = $3`, tenant, *msg, path)
	return err
}

// customerMakeOrder is POST …/make_order: the order read from the
// customer's words, made as Confirm makes a draft.
func (s *Server) customerMakeOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	// {"version"}: the draft's version as shown (suggested_order.version).
	var req struct {
		Version *int `json:"version"`
		// PickupPlaceID: for pickup, the shop it is collected from, as
		// Confirm takes it (needed when there are two or more).
		PickupPlaceID *string `json:"pickup_place_id"`
	}
	if r.ContentLength != 0 {
		if err := decodeBody(r, &req); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	var draft uuid.UUID
	var version int
	var status string
	err := s.tx(r, func(tx pgx.Tx) error {
		t, err := s.customerThreadIn(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		msg, err := uuid.Parse(chi.URLParam(r, "message"))
		if err != nil {
			return pgx.ErrNoRows
		}
		return tx.QueryRow(r.Context(), `SELECT id, version, status FROM order_drafts WHERE tenant_id = $1 AND conversation_id = ANY ($2) AND message_id = $3
			AND status IN ('open', 'asked', 'confirmed') ORDER BY created_at DESC LIMIT 1`, p.TenantID, t.ids(), msg).Scan(&draft, &version, &status)
	})
	if err != nil {
		s.customerSendFail(w, r, err)
		return
	}
	// The version is checked where the draft is locked, as it is
	// confirmed, so a change made at that moment is answered the same.
	if req.Version != nil {
		version = *req.Version
	}
	s.confirmDraftAt(w, r, draft.String(), version, true, req.PickupPlaceID)
}

// draftChanged is Make the order's answer to a draft changed since it
// was seen.
func draftChanged(w http.ResponseWriter) {
	writeJSON(w, http.StatusConflict, map[string]any{"error": "draft_changed",
		"message": "The order was changed since you saw it. Look at it again, then make it."})
}

// customerRecordPlan is POST …/record_plan: a parent's promise recorded
// as the bursar records a plan (requested for the family, approved), and
// the family told as approving tells them.
func (s *Server) customerRecordPlan(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "plans are recorded by people, not API keys")
		return
	}
	var req struct {
		Parts []planPart `json:"parts"`
	}
	if r.ContentLength != 0 {
		if err := decodeBody(r, &req); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	user := p.Human()
	var d schools.PlanRequest
	err := s.tx(r, func(tx pgx.Tx) error {
		t, err := s.customerThreadIn(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		msg, err := uuid.Parse(chi.URLParam(r, "message"))
		if err != nil {
			return pgx.ErrNoRows
		}
		var said uuid.UUID
		var raw []byte
		var made *string
		var subject, line string
		var person *uuid.UUID
		if err := tx.QueryRow(r.Context(), `SELECT s.id, s.plan, s.made_kind, c.subject_id, c.line, c.person_id FROM customer_said s JOIN customer_messages m ON m.id = s.message_id
			JOIN customer_conversations c ON c.id = m.conversation_id
			WHERE s.tenant_id = $1 AND m.conversation_id = ANY ($2) AND s.message_id = $3 AND s.plan IS NOT NULL FOR UPDATE OF s`, p.TenantID, t.ids(), msg).
			Scan(&said, &raw, &made, &subject, &line, &person); err != nil {
			return err
		}
		if line == lineApp {
			// The person's phone now, never the thread's subject as made.
			if subject, err = s.appOwnSubjectTx(r.Context(), tx, p.TenantID, person); err != nil {
				return err
			}
		}
		if made != nil {
			return customerSendErr{http.StatusConflict, "This promise is recorded already."}
		}
		text, err := s.openCustomerText(r.Context(), tx, p.TenantID, raw)
		if err != nil {
			return err
		}
		var plan suggestedPlan
		if err := json.Unmarshal([]byte(text), &plan); err != nil {
			return pgx.ErrNoRows
		}
		parts := plan.Parts
		if len(req.Parts) > 0 {
			parts = req.Parts
		}
		family := uuid.Nil
		if subject != "" {
			if family, err = schools.GuardianFamily(r.Context(), tx, p.TenantID, subject); err != nil {
				return err
			}
		}
		if family == uuid.Nil {
			return customerSendErr{http.StatusConflict, "This customer is no longer a guardian of the school's."}
		}
		in := schools.PlanIn{StudentID: plan.StudentID, Message: "Promised in a message"}
		for _, x := range parts {
			in.Instalments = append(in.Instalments, schools.Instalment{AmountKobo: x.AmountKobo, DueOn: x.On})
		}
		svc := s.schoolsSvc()
		req, err := svc.RequestPlan(r.Context(), tx, p.TenantID, family, in)
		if err != nil {
			return schoolErr(err)
		}
		if d, err = svc.DecidePlan(r.Context(), tx, p.TenantID, req.ID, schools.PlanDecision{Approve: true}, p.Actor(), &user); err != nil {
			return schoolErr(err)
		}
		if _, err := tx.Exec(r.Context(), `UPDATE customer_said SET made_kind = 'plan', made_id = $3, made_by = $4, made_at = now() WHERE tenant_id = $1 AND id = $2`,
			p.TenantID, said, d.ID, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "school.plan.decide", d.ID.String(), map[string]any{"decision": "approved", "student": d.StudentID, "instalments": d.DecidedInstalments, "from": "message"})
	})
	if err != nil {
		s.customerSendFail(w, r, err)
		return
	}
	sent, err := s.schoolsSvc().PlanDecidedAfter(r.Context(), p.TenantID, d)
	if err != nil {
		s.Logger.Warn("schools: telling the family of a plan from a message", "plan", d.ID, "err", err)
	}
	maskPlanRequest(&d)
	writeJSON(w, http.StatusOK, map[string]any{"plan": d, "sent": sent})
}

// --- in the customer's own app ---

// doorVoice keeps and reads a voice note the person sent in the app,
// after it is sent: the business's copy is the one kept to play.
func (s *Server) doorVoice(person uuid.UUID, chatID string, message uuid.UUID, data []byte, mime string) {
	defer clear(data)
	if s.Voice == nil || s.Voice.Provider == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), voiceTranscribeTimeout+30*time.Second)
	defer cancel()
	var tenant uuid.UUID
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		c, err := personChatTx(ctx, tx, person, chatID)
		tenant = c.Business
		return err
	}); err != nil {
		return
	}
	tc, err := s.tenantChannel(ctx, tenant)
	if err != nil || !s.voiceOn(tc) {
		return
	}
	if !s.limiter("door-voice-tenant:"+tenant.String(), 2*time.Second, 30).Allow() {
		return
	}
	n := customerNote{tenant: tenant, message: message, channel: lineApp, person: &person, data: data, mime: mime}
	if info, ok := lang.Lookup(tc.Default); ok {
		n.language = info.Speech
	}
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var path, ptype *string
		if err := tx.QueryRow(ctx, `SELECT m.conversation_id, c.subject_id, m.attachment->>'path', m.attachment->>'type' FROM customer_messages m
			JOIN customer_conversations c ON c.id = m.conversation_id WHERE m.tenant_id = $1 AND m.id = $2`, tenant, message).Scan(&n.chat, &n.subject, &path, &ptype); err != nil {
			return err
		}
		if path != nil && ptype != nil {
			n.path, n.ptype = *path, *ptype
		}
		var err error
		n.records, err = s.appOwnSubjectTx(ctx, tx, tenant, &person)
		return err
	})
	if err != nil {
		return
	}
	text, said, err := s.keepCustomerVoice(ctx, n)
	if err != nil {
		s.Logger.Warn("customer door: a voice note", "tenant", tenant, "err", err)
		return
	}
	if text == "" || said == uuid.Nil {
		if said != uuid.Nil {
			s.markSaid(ctx, customerAsk{tenant: tenant, chat: n.chat, message: message, subject: n.subject, records: n.records, line: lineApp, person: &person, said: said}, "to_business", "", nil)
		}
		return
	}
	if s.confirmOnYes(ctx, tenant, n.chat, message, text) {
		return
	}
	s.answerCustomer(ctx, customerAsk{tenant: tenant, chat: n.chat, message: message, subject: n.subject, records: n.records, line: lineApp, person: &person, words: text, said: said})
}

// doorTyped answers a typed question in the app at once, where it asks
// about the person's own orders or what they owe, or is a parent's
// (about their children, or a promise to pay: never gated by the shop's
// reader).
func (s *Server) doorTyped(person uuid.UUID, chatID string, message uuid.UUID, text string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var tenant uuid.UUID
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		c, err := personChatTx(ctx, tx, person, chatID)
		tenant = c.Business
		return err
	}); err != nil {
		return
	}
	a := customerAsk{tenant: tenant, message: message, line: lineApp, person: &person, words: text}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT m.conversation_id, c.subject_id FROM customer_messages m JOIN customer_conversations c ON c.id = m.conversation_id
			WHERE m.tenant_id = $1 AND m.id = $2`, tenant, message).Scan(&a.chat, &a.subject); err != nil {
			return err
		}
		var err error
		a.records, err = s.appOwnSubjectTx(ctx, tx, tenant, &person)
		return err
	}); err != nil {
		return
	}
	// Their yes to an order sent to them to confirm confirms it.
	if s.confirmOnYes(ctx, tenant, a.chat, message, text) {
		return
	}
	s.answerCustomer(ctx, a)
}

// doorVoicePlay is GET /v1/me/chats/{id}/messages/{message}/voice: the
// person's own copy of their voice note.
func (s *Server) doorVoicePlay(w http.ResponseWriter, r *http.Request) {
	s.personFile(w, r)
}

// doorVoiceForget is DELETE /v1/me/chats/{id}/messages/{message}/voice:
// the person deletes their voice note's recording, the business's copy
// kept to play and their own; the words stay.
func (s *Server) doorVoiceForget(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	msg, err := uuid.Parse(chi.URLParam(r, "message"))
	if err != nil {
		s.personFail(w, r, errDoorNone)
		return
	}
	var tenant uuid.UUID
	var own bool
	err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		c, err := personChatTx(ctx, tx, person, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		tenant = c.Business
		var kind string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(attachment->>'kind', '') FROM person_messages WHERE person_id = $1 AND conversation_id = $2 AND id = $3 AND mine`,
			person, c.ID, msg).Scan(&kind); err != nil || kind != "voice" {
			return errDoorNone
		}
		tag, err := tx.Exec(ctx, `DELETE FROM person_files WHERE person_id = $1 AND message_id = $2 AND kind = 'file'`, person, msg)
		if err != nil {
			return err
		}
		own = tag.RowsAffected() > 0
		return enterTx(ctx, tx, person, tenant, "customer.chat", map[string]any{"message": msg, "voice": "deleted"})
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var path *string
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `SELECT s.id, s.audio_path FROM customer_said s JOIN customer_messages m ON m.id = s.message_id
			JOIN customer_conversations c ON c.id = m.conversation_id WHERE s.tenant_id = $1 AND s.message_id = $2 AND c.person_id = $3`, tenant, msg, person).Scan(&id, &path)
		if errors.Is(err, pgx.ErrNoRows) {
			// Not kept by the business: its copy of the file, if any.
			err = tx.QueryRow(ctx, `UPDATE customer_messages m SET attachment = attachment - 'path' FROM customer_conversations c
				WHERE c.id = m.conversation_id AND m.tenant_id = $1 AND m.id = $2 AND c.person_id = $3 AND m.attachment ? 'path'
				RETURNING (SELECT x.attachment->>'path' FROM customer_messages x WHERE x.id = m.id)`, tenant, msg, person).Scan(&path)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		if err != nil || path == nil {
			return err
		}
		return forgetSaidTx(ctx, tx, tenant, id, *path, "customer")
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if path == nil && !own {
		s.personFail(w, r, errDoorNone)
		return
	}
	if path != nil && s.Media != nil {
		s.dropChatFile(ctx, tenant, *path)
	}
	s.personVoice(ctx, tenant, &person, msg)
	w.WriteHeader(http.StatusNoContent)
}

// --- keeping ---

// customerVoiceSweep deletes customers' recordings past their keeping
// time, or whose message is gone (STOP, erasure).
func (s *Server) customerVoiceSweep(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, id, audio_path FROM taskiem_customer_voice_due()`)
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
		var person, msg *uuid.UUID
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.tenant}, func(tx pgx.Tx) error {
			if err := forgetSaidTx(ctx, tx, d.tenant, d.id, d.path, ""); err != nil {
				return err
			}
			// A note sent in the app: the person's copy says it is gone.
			err := tx.QueryRow(ctx, `SELECT s.message_id, c.person_id FROM customer_said s JOIN customer_conversations c ON c.id = s.conversation_id
				WHERE s.tenant_id = $1 AND s.id = $2 AND s.channel = 'app'`, d.tenant, d.id).Scan(&msg, &person)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}); err != nil {
			errs = append(errs, err)
			continue
		}
		if msg != nil {
			s.personVoice(ctx, d.tenant, person, *msg)
		}
	}
	return errors.Join(errs...)
}

// keptUntilMoved writes the person's copy of each voice note they sent in
// the app that the business still keeps, after its keeping time changed:
// their kept_until is always the business's.
func (s *Server) keptUntilMoved(ctx context.Context, tenant uuid.UUID) {
	type one struct{ person, msg uuid.UUID }
	var list []one
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT c.person_id, s.message_id FROM customer_said s JOIN customer_conversations c ON c.id = s.conversation_id
			WHERE s.tenant_id = $1 AND s.channel = 'app' AND s.audio_path IS NOT NULL AND s.message_id IS NOT NULL AND c.person_id IS NOT NULL`, tenant)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (one, error) {
			var x one
			return x, r.Scan(&x.person, &x.msg)
		})
		return err
	}); err != nil {
		s.Logger.Warn("customer voice: kept until, the people's copies", "tenant", tenant, "err", err)
		return
	}
	for _, x := range list {
		s.personVoice(ctx, tenant, &x.person, x.msg)
	}
}

// customerDeleteWord is DELETE from a customer on the business's own
// number (docs/spec/voice.md §36, as a rider's WRONG): the recording of
// their latest voice note kept in that thread, within its keeping time,
// is deleted; its words stay as a message, and the business's thread
// shows it deleted by the customer. false when the words are not DELETE,
// or no kept voice note is theirs there (the words are then a message as
// any other).
func (s *Server) customerDeleteWord(ctx context.Context, wa *whatsapp.Platform, number, text string) (bool, error) {
	if !wa.Own() {
		return false, nil
	}
	if word := strings.Trim(strings.ToLower(strings.TrimSpace(text)), "/ .!\"'"); word != "delete" {
		return false, nil
	}
	var said uuid.UUID
	var path string
	var at time.Time
	found := false
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{wa.Tenant}, func(tx pgx.Tx) error {
		subject, err := s.phoneSubject(ctx, tx, wa.Tenant, number)
		if errors.Is(err, pii.ErrErased) {
			return nil
		}
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT s.id, s.audio_path, s.created_at FROM customer_said s JOIN customer_conversations c ON c.id = s.conversation_id
			WHERE s.tenant_id = $1 AND c.tenant_id = $1 AND c.line = 'whatsapp' AND c.phone_number_id = $2 AND c.subject_id = $3
			  AND s.voice AND s.audio_path IS NOT NULL AND s.audio_until > now() AND s.message_id IS NOT NULL
			ORDER BY s.created_at DESC LIMIT 1 FOR UPDATE OF s`, wa.Tenant, wa.Config.PhoneNumberID, subject).Scan(&said, &path, &at)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		if err := forgetSaidTx(ctx, tx, wa.Tenant, said, path, "customer"); err != nil {
			return err
		}
		return auditSystem(ctx, tx, wa.Tenant, "customer:whatsapp", "customer.voice.delete", said.String(), map[string]any{"by": "customer", "on": "whatsapp"})
	})
	if err != nil || !found {
		return found, err
	}
	if s.Media != nil {
		s.dropChatFile(ctx, wa.Tenant, path)
	}
	l := s.chooseLang(ctx, wa.Tenant, number, "").Tag
	return true, s.waSay(ctx, wa, number, "", tr(l, "customer.voice.deleted", "time", saidClock(at)))
}

// saidClock is when a voice note was sent, as the customer reads it:
// "3:04 pm, 7 Dec" (Lagos).
func saidClock(at time.Time) string {
	return at.In(storefront.Lagos).Format("3:04 pm, 2 Jan")
}

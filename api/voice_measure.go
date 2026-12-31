package api

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
)

// How long a voice command takes and how it does in real use
// (docs/spec/voice.md §50, VT11), in numbers only: what the first reading
// came to, whether it was put right or undone, and the time from the end
// of speaking to its line on the screen, in parts. The operator console's
// Voice page shows them across businesses, by area and language, never
// with a word, a name, a figure or whose they are.

// voiceTargetMs is the time from the end of speaking to the line on the
// screen aimed at, for something said in 10 seconds or less (a proposal:
// docs/spec/build-plan-voice-top-notch.md §7).
const voiceTargetMs = 3000

// voiceMostMs is the longest time kept.
const voiceMostMs = 600_000

func voiceMs(d time.Duration) *int {
	n := int(min(max(d.Milliseconds(), 0), voiceMostMs))
	return &n
}

// voiceCameTo is what a first reading came to: recorded; to_check, made
// and waiting to be sent, paid or its photo taken; answered; note; asked,
// something asked about what was understood; not_read, words heard and not
// understood, talk not meant for Taskiem among them; not_heard, no words.
func voiceCameTo(e voiceEnd) string {
	switch e.state {
	case "held", "ready_to_pay", "needs_photo":
		return "to_check"
	case "answered", "note":
		return e.state
	case "waiting":
		return "asked"
	case "nothing":
		return "not_read"
	case "unsorted":
		switch {
		case e.words == "":
			return "not_heard"
		case e.q.text == "", strings.HasPrefix(e.q.text, voiceUnsure), strings.HasPrefix(e.q.text, voiceNotNow):
			return "not_read"
		}
		return "asked"
	}
	return "recorded"
}

// voiceMeasureTx keeps what a command read as sent came to, and how long
// it took. Of several things said at once, each has what it came to; the
// recording's own has the times, its reading until the last was read.
// Sorted by hand or answered, nothing changes: the first reading counts.
func voiceMeasureTx(ctx context.Context, tx pgx.Tx, j voiceJob, e voiceEnd) error {
	if j.by != uuid.Nil || j.answered {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE voice_commands SET came_to = coalesce(came_to, $3) WHERE tenant_id = $1 AND id = $2`, j.tenant, j.id, voiceCameTo(e)); err != nil {
		return err
	}
	var read *int
	if !j.readFrom.IsZero() {
		read = voiceMs(time.Since(j.readFrom))
	}
	if j.heardMs == nil && read == nil {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE voice_commands SET heard_ms = coalesce(heard_ms, $3), read_ms = coalesce($4, read_ms)
		WHERE tenant_id = $1 AND id = (SELECT coalesce(part_of, id) FROM voice_commands WHERE tenant_id = $1 AND id = $2)`, j.tenant, j.id, j.heardMs, read)
	return err
}

// voicePutRightTx marks a command as put right by its person: its words
// changed by hand, or "no, it was 3".
func voicePutRightTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE voice_commands SET put_right = true WHERE tenant_id = $1 AND id = $2`, tenant, id)
	return err
}

// voiceShown is POST /v1/voice/commands/{id}/shown: how long after the
// person stopped speaking Taskiem had the recording (sent_ms) and its line
// was on their screen (shown_ms), by the app's own clock. The first said
// counts; one that is not the person's own, or is kept already, changes
// nothing.
func (s *Server) voiceShown(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		SentMs  int `json:"sent_ms"`
		ShownMs int `json:"shown_ms"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.SentMs < 0 || in.ShownMs < in.SentMs || in.ShownMs > voiceMostMs {
		s.fail(w, r, fmt.Errorf("%w: sent_ms and shown_ms are milliseconds since the person stopped speaking, sent first, ten minutes at most", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE voice_commands SET sent_ms = $4, shown_ms = $5
			WHERE tenant_id = $1 AND id = $2 AND user_id = $3 AND shown_ms IS NULL AND part_of IS NULL AND channel IN ('app', 'web')`,
			p.TenantID, id, p.UserID, in.SentMs, in.ShownMs)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// opsVoiceTime is a middle and a slowest in 20, in milliseconds; nil when
// there is none (a slowest in 20 needs 20).
type opsVoiceTime struct {
	Mid  *int `json:"mid"`
	Slow *int `json:"slow"`
}

// opsVoicePlace is how long voice took where it was said: all, app, web,
// chat, or short (10 seconds or less, in the apps).
type opsVoicePlace struct {
	Place   string       `json:"place"`
	Said    int          `json:"said"`
	Timed   int          `json:"timed"`
	Total   opsVoiceTime `json:"total"`
	Sending opsVoiceTime `json:"sending"`
	Waiting opsVoiceTime `json:"waiting"`
	Hearing opsVoiceTime `json:"hearing"`
	Reading opsVoiceTime `json:"reading"`
	Showing opsVoiceTime `json:"showing"`
}

// opsVoiceUse is how things said of an area, or in a language, went.
// Answered counts questions answered and notes kept.
type opsVoiceUse struct {
	Name     string `json:"name"`
	Said     int    `json:"said"`
	Recorded int    `json:"recorded"`
	ToCheck  int    `json:"to_check"`
	Answered int    `json:"answered"`
	Asked    int    `json:"asked"`
	NotRead  int    `json:"not_read"`
	NotHeard int    `json:"not_heard"`
	Undone   int    `json:"undone"`
	PutRight int    `json:"put_right"`
}

func (u *opsVoiceUse) add(cameTo string, said, undone, right int) {
	u.Said += said
	u.Undone += undone
	u.PutRight += right
	switch cameTo {
	case "recorded":
		u.Recorded += said
	case "to_check":
		u.ToCheck += said
	case "answered", "note":
		u.Answered += said
	case "asked":
		u.Asked += said
	case "not_read":
		u.NotRead += said
	case "not_heard":
		u.NotHeard += said
	}
}

// voiceAreas names an action's area, by what comes before its dot.
var voiceAreas = map[string]string{
	"sales": "Sales", "money": "Money in and out", "owe": "Who owes", "stock": "Stock", "buying": "Suppliers and bills",
	"products": "Products", "orders": "Orders", "riders": "Riders", "delivery": "Riders", "bookings": "Bookings", "school": "School",
	"staff": "Staff and payroll", "payroll": "Staff and payroll", "pay": "Payments", "bills": "Payments", "invoice": "Invoices",
	"auto": "Automations", "page": "Shop page", "lists": "Lists and saved things", "saved": "Lists and saved things",
	"account": "Account", "links": "Linked businesses",
}

func voiceArea(area, cameTo string) string {
	switch {
	case cameTo == "not_heard" || cameTo == "not_read" && area == "":
		return "Not understood"
	case cameTo == "note":
		return "Notes"
	}
	if n, ok := voiceAreas[area]; ok {
		return n
	}
	return "Other"
}

// opsVoice is GET /v1/ops/voice?days=30: how voice commands did over the
// last days, 90 at most, across businesses.
func (s *Server) opsVoice(w http.ResponseWriter, r *http.Request) {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil || days < 1 {
		days = 30
	}
	days = min(days, 90)
	var businesses, people int
	places := []opsVoicePlace{}
	rows, err := s.Store.Pool.Query(r.Context(), `SELECT * FROM taskiem_voice_speed($1)`, days)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var pl opsVoicePlace
	var b, n int
	if _, err := pgx.ForEachRow(rows, []any{&pl.Place, &b, &n, &pl.Said, &pl.Timed, &pl.Total.Mid, &pl.Total.Slow, &pl.Sending.Mid, &pl.Sending.Slow,
		&pl.Waiting.Mid, &pl.Waiting.Slow, &pl.Hearing.Mid, &pl.Hearing.Slow, &pl.Reading.Mid, &pl.Reading.Slow, &pl.Showing.Mid, &pl.Showing.Slow}, func() error {
		if pl.Place == "all" {
			businesses, people = b, n
		}
		places = append(places, pl)
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	order := []string{"all", "short", "app", "web", "chat"}
	slices.SortFunc(places, func(a, b opsVoicePlace) int { return slices.Index(order, a.Place) - slices.Index(order, b.Place) })

	rows, err = s.Store.Pool.Query(r.Context(), `SELECT * FROM taskiem_voice_use($1)`, days)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	total := opsVoiceUse{Name: "All"}
	areas, langs := map[string]*opsVoiceUse{}, map[string]*opsVoiceUse{}
	into := func(m map[string]*opsVoiceUse, name string) *opsVoiceUse {
		if m[name] == nil {
			m[name] = &opsVoiceUse{Name: name}
		}
		return m[name]
	}
	var area, tag, cameTo string
	var said, undone, right int
	if _, err := pgx.ForEachRow(rows, []any{&area, &tag, &cameTo, &said, &undone, &right}, func() error {
		name := "Not known"
		if l, ok := lang.Lookup(lang.Tag(tag)); ok {
			name = l.English
		}
		for _, u := range []*opsVoiceUse{&total, into(areas, voiceArea(area, cameTo)), into(langs, name)} {
			u.add(cameTo, said, undone, right)
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"days": days, "target_ms": voiceTargetMs, "businesses": businesses, "people": people,
		"places": places, "total": total, "areas": opsVoiceSorted(areas), "languages": opsVoiceSorted(langs), "now": s.opsSpeechNow()})
}

// opsVoiceSorted is the most said first.
func opsVoiceSorted(m map[string]*opsVoiceUse) []opsVoiceUse {
	out := make([]opsVoiceUse, 0, len(m))
	for _, u := range m {
		out = append(out, *u)
	}
	slices.SortFunc(out, func(a, b opsVoiceUse) int { return cmp.Or(cmp.Compare(b.Said, a.Said), cmp.Compare(a.Name, b.Name)) })
	return out
}

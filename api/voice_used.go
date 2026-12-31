package api

// Notes used (docs/spec/voice.md §25.2, phase B3): what was kept comes
// back to help. A question asked of the notes ("what did Ada say about
// paying?") is answered from them, with the notes to play. A note about a
// day comes back on Today that morning, and Monday's Today sums up last
// week's notes in a line. A note can be made into something (a debt, a
// task, a reminder): the words, put as that, are read as if said, and
// what they make keeps the note it came from; the note stays.

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

const (
	// voiceFromNotesMax: the notes one answer gives, newest first.
	voiceFromNotesMax = 10
	// voiceBackMax: the notes back on Today, at most.
	voiceBackMax = 10
)

// voiceNoteAsks are the words that ask of what was said or kept: "what
// did Ada say", "what did I note about rice".
var voiceNoteAsks = map[string]bool{"say": true, "said": true, "says": true, "saying": true, "note": true, "noted": true, "notes": true,
	"tell": true, "told": true, "mention": true, "mentioned": true, "remember": true, "remembered": true, "kept": true, "talk": true, "talked": true}

// voiceAskFiller are the words of a question that are not what it is
// about: the rest are looked for in the notes.
var voiceAskFiller = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an the i me my we our you your he she they them her his him it its this that these those
		what did do does was were is are be been about of on in at to for from with and or any anything something
		when where which who whom why how wetin abeg please show tell find last this week month today yesterday
		ago time times all again`) {
		voiceAskFiller[w] = true
	}
	for w := range voiceNoteAsks {
		voiceAskFiller[w] = true
	}
}

// voiceAsksNotes reports whether a question asks of what was said or
// noted, to be answered from the notes.
func voiceAsksNotes(words string) bool {
	return slices.ContainsFunc(voiceTokens(words), func(t string) bool { return voiceNoteAsks[t] })
}

// voiceNotesSince is how far back a question asks: "this week", "last
// week", "this month", "today", "yesterday"; nil for any time.
func voiceNotesSince(words string, said time.Time) *time.Time {
	t := strings.Join(voiceTokens(words), " ")
	day := said.In(storefront.Lagos)
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, storefront.Lagos)
	at := func(d time.Time) *time.Time { return &d }
	switch {
	case strings.Contains(t, "today"):
		return at(day)
	case strings.Contains(t, "yesterday"):
		return at(day.AddDate(0, 0, -1))
	case strings.Contains(t, "last week"):
		return at(day.AddDate(0, 0, -7-(int(day.Weekday())+6)%7))
	case strings.Contains(t, "this week"):
		return at(day.AddDate(0, 0, -(int(day.Weekday())+6)%7))
	case strings.Contains(t, "last month"):
		return at(time.Date(day.Year(), day.Month()-1, 1, 0, 0, 0, 0, storefront.Lagos))
	case strings.Contains(t, "this month"):
		return at(time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, storefront.Lagos))
	}
	return nil
}

// voiceNoteKeys are what a question asks about besides the names it
// says: "paying" in "what did Ada say about paying?".
func voiceNoteKeys(words string, links []VoiceLink) []string {
	named := map[string]bool{}
	for _, l := range links {
		for _, t := range voiceTokens(l.Name) {
			named[t] = true
		}
	}
	var out []string
	for _, t := range voiceTokens(words) {
		if !voiceAskFiller[t] && !named[t] && utf8.RuneCountInString(t) >= 3 && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

// voiceStem is a word's first letters, so "paying", "pays" and "paid"
// meet "pay": four letters, or the word when shorter.
func voiceStem(t string) string {
	r := []rune(t)
	if len(r) > 4 {
		r = r[:4]
	}
	s := string(r)
	if s == "paid" {
		return "pay"
	}
	return strings.TrimSuffix(s, "s")
}

// voiceSaysAny reports whether a note's words, or the names it is about,
// meet one of keys.
func voiceSaysAny(v VoiceCommand, keys []string) bool {
	words := voiceTokens(v.Words)
	for _, l := range v.Links {
		words = append(words, voiceTokens(l.Name)...)
	}
	for _, k := range keys {
		ks := voiceStem(k)
		for _, w := range words {
			if strings.HasPrefix(voiceStem(w), ks) || strings.HasPrefix(ks, voiceStem(w)) && utf8.RuneCountInString(w) >= 3 {
				return true
			}
		}
	}
	return false
}

// voiceFromNotes answers a question from the notes the person may see:
// those about the names it says, else all; within the time it says; then
// those that say what it asks about. The line says what was found; the
// notes are kept with the answer, to play.
func (s *Server) voiceFromNotes(ctx context.Context, j voiceJob, end voiceEnd) voiceEnd {
	end.state, end.reason, end.action = "answered", "", ""
	p, err := s.voicePrincipal(ctx, j)
	if err != nil {
		end.line = "I couldn't look at your notes just now."
		return end
	}
	links, _ := s.voiceNoteFind(ctx, j)
	since := voiceNotesSince(j.words, j.saidAt)
	keys := voiceNoteKeys(j.words, links)
	var notes []VoiceCommand
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		where, args := voiceVisible(p)
		n := func() string { return "$" + strconv.Itoa(len(args)) }
		args = append(args, j.id)
		where += ` AND v.state = 'note' AND v.id <> ` + n()
		if len(links) > 0 {
			var or []string
			for _, l := range links {
				args = append(args, l.Kind)
				k := n()
				args = append(args, l.ID)
				or = append(or, `(l.kind = `+k+` AND l.ref = `+n()+`)`)
			}
			where += ` AND EXISTS (SELECT 1 FROM voice_note_links l WHERE l.command_id = v.id AND (` + strings.Join(or, " OR ") + `))`
		}
		if since != nil {
			args = append(args, *since)
			where += ` AND v.said_at >= ` + n()
		}
		rows, err := tx.Query(ctx, `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id
			WHERE `+where+` ORDER BY v.said_at DESC LIMIT 300`, args...)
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
		for _, x := range got {
			if err := s.openVoice(ctx, tx, j.tenant, &x.v, x.words); err != nil {
				return err
			}
			notes = append(notes, x.v)
		}
		return s.voiceWithNotes(ctx, tx, j.tenant, notes)
	})
	if err != nil {
		s.Logger.Warn("voice: answering from the notes", "err", err)
		end.line = "I couldn't look at your notes just now."
		return end
	}
	// What it asks about, when the notes say it; else, about the names
	// it says, all of those.
	if len(keys) > 0 {
		var saying []VoiceCommand
		for _, v := range notes {
			if voiceSaysAny(v, keys) {
				saying = append(saying, v)
			}
		}
		if len(saying) > 0 || len(links) == 0 {
			notes = saying
		}
	}
	about := ""
	if len(links) > 0 {
		about = " about " + links[0].Name
	}
	switch {
	case len(notes) == 0 && about != "":
		end.line = "I have no notes" + about + " that say that."
	case len(notes) == 0:
		end.line = "I have no notes that say that."
	case len(notes) == 1:
		end.line = fmt.Sprintf("%s noted %s: “%s”", voiceNoteWho(notes[0], j.user), voiceNoteWhen(notes[0].SaidAt, j.saidAt), notes[0].Words)
	default:
		when := voiceNoteWhen(notes[0].SaidAt, j.saidAt)
		if who := voiceNoteWho(notes[0], j.user); who != "You" {
			when = who + ", " + when
		}
		end.line = fmt.Sprintf("%d notes%s, the newest: “%s” (%s)", len(notes), about, notes[0].Words, when)
	}
	for _, v := range notes[:min(len(notes), voiceFromNotesMax)] {
		end.fromNotes = append(end.fromNotes, v.ID)
	}
	return end
}

// voiceNoteWho is who said a note, to the one asking: "You", or their
// name (a manager's answers are from everyone's notes).
func voiceNoteWho(v VoiceCommand, asks uuid.UUID) string {
	if v.By.ID == asks {
		return "You"
	}
	if v.By.Name == "" {
		return "Someone else"
	}
	return v.By.Name
}

// voiceNoteWhen is when a note was said, as an answer says it: "today",
// "yesterday", "on Tuesday" (this week), "on 3 March".
func voiceNoteWhen(said, now time.Time) string {
	d := said.In(storefront.Lagos)
	n := now.In(storefront.Lagos)
	day := func(t time.Time) time.Time {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, storefront.Lagos)
	}
	switch ago := int(day(n).Sub(day(d)).Hours() / 24); {
	case ago <= 0:
		return "today"
	case ago == 1:
		return "yesterday"
	case ago < 7:
		return "on " + d.Format("Monday")
	}
	return "on " + d.Format("2 January")
}

// voiceWeek is Monday's line on Today (§25.2): last week's notes, and
// how many were about customers, products, suppliers and staff.
type voiceWeek struct {
	Notes int            `json:"notes"`
	About map[string]int `json:"about"`
}

// voiceToday is GET /v1/voice/today: the notes back on their day (when
// Bring notes back on their day is on), and on Mondays last week's notes
// in a line. day is the person's today (YYYY-MM-DD); by default Lagos's.
func (s *Server) voiceToday(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	now := s.now().In(storefront.Lagos)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)
	if x := r.URL.Query().Get("day"); x != "" {
		d, err := time.ParseInLocation("2006-01-02", x, storefront.Lagos)
		if err != nil || d.Sub(today) > 48*time.Hour || today.Sub(d) > 48*time.Hour {
			s.fail(w, r, fmt.Errorf("%w: day is today, YYYY-MM-DD", errBadRequest))
			return
		}
		today = d
	}
	out := struct {
		Back     []VoiceCommand `json:"back"`
		LastWeek *voiceWeek     `json:"last_week,omitempty"`
	}{Back: []VoiceCommand{}}
	err := s.tx(r, func(tx pgx.Tx) error {
		set, err := voiceSettingsTx(r.Context(), tx, p.TenantID)
		if err != nil || !set.On {
			return err
		}
		where, args := voiceVisible(p)
		if set.BringBack {
			args := append(args, today.Format("2006-01-02"), voiceBackMax)
			rows, err := tx.Query(r.Context(), `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id
				WHERE `+where+` AND v.state = 'note' AND v.about_on = $`+strconv.Itoa(len(args)-1)+`::date
				ORDER BY v.said_at DESC LIMIT $`+strconv.Itoa(len(args)), args...)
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
			for _, x := range got {
				if err := s.openVoice(r.Context(), tx, p.TenantID, &x.v, x.words); err != nil {
					return err
				}
				out.Back = append(out.Back, x.v)
			}
			if err := s.voiceWithNotes(r.Context(), tx, p.TenantID, out.Back); err != nil {
				return err
			}
		}
		if today.Weekday() != time.Monday {
			return nil
		}
		args = append(args, today.AddDate(0, 0, -7), today)
		from, to := "$"+strconv.Itoa(len(args)-1), "$"+strconv.Itoa(len(args))
		week := voiceWeek{About: map[string]int{}}
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM voice_commands v WHERE `+where+` AND v.state = 'note' AND v.said_at >= `+from+` AND v.said_at < `+to,
			args...).Scan(&week.Notes); err != nil || week.Notes == 0 {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT l.kind, count(DISTINCT v.id) FROM voice_commands v JOIN voice_note_links l ON l.command_id = v.id
			WHERE `+where+` AND v.state = 'note' AND v.said_at >= `+from+` AND v.said_at < `+to+` GROUP BY l.kind`, args...)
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
			week.About[k] = c
		}
		out.LastWeek = &week
		return rows.Err()
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// voiceMakeFromNote is POST …/{id}/make {words}: a note made into
// something (§25.2, Make it into something). The words, put as what it is
// to be ("Ada owes 5,000 for rice"), are read as if said, as a command of
// their own that keeps the note it came from; the note stays as it is.
func (s *Server) voiceMakeFromNote(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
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
	made, err := uuid.NewV7()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	saidAt := time.Now()
	// Made as who said the note, with their rights, whoever makes it (they
	// are kept as sorted_by).
	j := voiceJob{id: made, tenant: p.TenantID, saidAt: saidAt, words: in.Words, by: p.UserID, changed: true, state: "heard", claim: uuid.New()}
	err = s.tx(r, func(tx pgx.Tx) error {
		where, args := voiceVisible(p)
		args = append(args, id)
		var state, channel string
		if err := tx.QueryRow(r.Context(), `SELECT v.state, v.channel, v.user_id, v.own_app FROM voice_commands v WHERE `+where+` AND v.id = $`+strconv.Itoa(len(args))+` FOR UPDATE`,
			args...).Scan(&state, &channel, &j.user, &j.ownApp); err != nil {
			return err
		}
		if !voiceMaySort(p, j.user) {
			return fmt.Errorf("%w: only who said it, or who manages the business, makes something of it", errForbidden)
		}
		if state != "note" && state != "nothing" {
			return fmt.Errorf("%w: only a note is made into something", errConflict)
		}
		j.ownApp = j.ownApp || voiceFromOwnApp(r.Context())
		if _, err := s.voiceSpeaker(r.Context(), j); err != nil {
			return err
		}
		sealed, err := s.Store.PII.SealTx(r.Context(), tx, p.TenantID, "other", in.Words)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, state, claimed_at, words, from_note, sorted_by, claim, own_app)
			VALUES ($1, $2, $3, $4, 'note', $5, 'heard', now(), $6, $7, $8, $9, $10)`, made, p.TenantID, j.user, channel, saidAt, sealed, id, p.UserID, j.claim, j.ownApp); err != nil {
			return err
		}
		return auditTx(r, tx, "voice.make", made.String(), map[string]any{"from_note": id.String()})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), voiceReadTimeout)
	s.voiceReadWords(ctx, j)
	cancel()
	got, err := s.voiceGet(r, made)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, got)
}

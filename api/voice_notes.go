package api

// Notes (docs/spec/voice.md §25.2): what is said only to be kept is a
// note, never a failure. Words that ask for no action and are about the
// business (a customer, a product, a supplier, a staff member, money, a
// price, a day, the shop), or anything said after "note", "remember" or
// "keep this", are kept as a note at once, joined to the names it says
// and dated by the day it is about. Talk not meant for Taskiem ("okay, I
// go call you back") is kept quietly as nothing to do. Neither is ever
// counted as not understood.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// VoiceLink is what a note is about: a customer, a product, a supplier or
// a staff member, by id, with its name.
type VoiceLink struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

const (
	voiceNoteLine = "Kept as a note"
	voiceKeptLine = "Kept, nothing to do"
	// voiceNoteLinksMax: the names one note is joined to, at most.
	voiceNoteLinksMax = 6
)

// voiceNoteKinds are the kinds a note is joined to.
var voiceNoteKinds = []string{"customer", "product", "supplier", "staff"}

// voiceNoteLead is how a person says "keep this": a note, whatever follows.
var voiceNoteLead = regexp.MustCompile(`(?i)^\s*(?:please\s+|abeg\s+|okay\s+|ok\s+)?(?:make\s+a\s+note|take\s+note|note\s+am|note|remember|keep\s+this|for\s+the\s+record)\b`)

// voiceNoteBare is a note asked for and no more ("note", "remember."):
// what to note is asked, never an empty note kept.
var voiceNoteBare = regexp.MustCompile(voiceNoteLead.String() + `[\s\pP]*$`)

// voiceAsks: the first words of a question, which the chat answers.
var voiceAsks = map[string]bool{"how": true, "what": true, "who": true, "whose": true, "when": true, "where": true, "which": true, "why": true,
	"is": true, "are": true, "do": true, "does": true, "did": true, "can": true, "could": true, "will": true, "should": true, "wetin": true, "show": true}

// voiceBusinessWords: words that make something said about the business,
// to keep, rather than talk not meant for Taskiem.
var voiceBusinessWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`customer customers price prices cost costs sell sells selling sold sale sales buy buys buying bought
		stock shop store market supplier suppliers pay pays paid paying payment owe owes owed owing debt debts credit money cash naira
		order orders deliver delivery delivered rider riders staff salary rent profit loss goods carton cartons bag bags crate crates
		dozen pack packs busy slow freezer fridge generator gen fuel diesel light nepa shelf shelves broke broken spoil spoiled spoilt
		expire expired expiry stolen missing short owe balance deposit transfer bank pos invoice receipt discount promise promised
		tomorrow today yesterday week month monday tuesday wednesday thursday friday saturday sunday weekend morning evening night
		increase increased reduce reduced cheap expensive dear scarce finish finished remain remaining left`) {
		voiceBusinessWords[w] = true
	}
}

// voiceTokens are the words of what was said, folded (no case, no
// accents), letters and digits only.
func voiceTokens(s string) []string {
	f := lang.Fold(s)
	if f == "" {
		f = strings.ToLower(s)
	}
	return strings.FieldsFunc(f, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// voiceGreeting is a greeting and no more: talk, though it names a part of
// the day.
var voiceGreeting = regexp.MustCompile(`(?i)^\s*good\s+(?:morning|afternoon|evening|night|day)(?:\s+(?:o|oh|sir|ma|everyone|everybody|all))?[\s.!]*$`)

// voiceIsNote reports whether words said with no action read are kept as
// a note: said as one ("note…", "remember…"), or about the business.
func voiceIsNote(words string, links int, about *time.Time) bool {
	if voiceGreeting.MatchString(words) {
		return false
	}
	if voiceNoteLead.MatchString(words) || links > 0 || about != nil {
		return true
	}
	for _, t := range voiceTokens(words) {
		if voiceBusinessWords[t] || strings.IndexFunc(t, unicode.IsDigit) >= 0 {
			return true
		}
	}
	return false
}

// voiceRecordVerbs start a record said, whole or half ("spent on
// diesel", "sold three Indomie for…"): read as one, and asked about when a
// value is missing, never kept as a note.
var voiceRecordVerbs = map[string]bool{"sold": true, "sell": true, "spent": true, "spend": true, "paid": true, "pay": true, "bought": true,
	"buy": true, "received": true, "receive": true, "collected": true, "collect": true, "add": true, "added": true, "record": true,
	"invoice": true, "send": true, "sent": true, "give": true, "gave": true, "transfer": true, "transferred": true, "charge": true,
	"charged": true, "deliver": true, "delivered": true, "restock": true, "restocked": true, "count": true, "counted": true}

// voiceHalfRecord reports whether the words start as a record does
// (after "I", "we" or a filler).
func voiceHalfRecord(words string) bool {
	for _, t := range voiceTokens(words) {
		switch t {
		case "i", "we", "uh", "um", "er", "so", "okay", "ok", "just", "and", "have", "has", "don":
			continue
		}
		return voiceRecordVerbs[t]
	}
	return false
}

// voiceIsQuestion reports whether the words ask something: the chat
// answers them (§10), rather than their being kept.
func voiceIsQuestion(words string) bool {
	w := strings.TrimSpace(words)
	if strings.HasSuffix(w, "?") {
		return true
	}
	t := voiceTokens(w)
	return len(t) > 0 && voiceAsks[t[0]]
}

// voiceAboutOn is the day a note is about, when it says one, from the day
// it was said (in Lagos): a date (voiceDateSaid), today, tomorrow, a
// weekday (the next one), next week, next month, the end of the month.
func voiceAboutOn(words string, said time.Time) *time.Time {
	t := voiceTokens(words)
	day := said.In(storefront.Lagos)
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, storefront.Lagos)
	has := func(seq ...string) bool {
		for i := 0; i+len(seq) <= len(t); i++ {
			if slices.Equal(t[i:i+len(seq)], seq) {
				return true
			}
		}
		return false
	}
	at := func(d time.Time) *time.Time { return &d }
	if d, ok := voiceDateSaid(t, day); ok {
		return at(d)
	}
	switch {
	case has("end", "of", "the", "month"), has("end", "of", "month"), has("month", "end"):
		return at(time.Date(day.Year(), day.Month()+1, 0, 0, 0, 0, 0, storefront.Lagos))
	case has("next", "month"):
		return at(time.Date(day.Year(), day.Month()+1, 1, 0, 0, 0, 0, storefront.Lagos))
	case has("next", "week"):
		return at(day.AddDate(0, 0, 7))
	case has("tomorrow"), has("tumoro"), has("tmrw"), has("tomoro"):
		return at(day.AddDate(0, 0, 1))
	case has("today"), has("this", "evening"), has("tonight"):
		return at(day)
	}
	for i, name := range []string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"} {
		if has(name) || has(name+"s") {
			ahead := (i - int(day.Weekday()) + 7) % 7
			if ahead == 0 {
				ahead = 7
			}
			return at(day.AddDate(0, 0, ahead))
		}
	}
	return nil
}

// voiceMonths are the months as said or written short.
var voiceMonths = map[string]time.Month{"january": 1, "jan": 1, "february": 2, "feb": 2, "march": 3, "mar": 3, "april": 4, "apr": 4, "may": 5, "june": 6, "jun": 6,
	"july": 7, "jul": 7, "august": 8, "aug": 8, "september": 9, "sept": 9, "sep": 9, "october": 10, "oct": 10, "november": 11, "nov": 11, "december": 12, "dec": 12}

// voiceDayNumber is a day of the month: "24th" (nth), or "24".
var voiceDayNumber = regexp.MustCompile(`^([12]?[0-9]|3[01])(st|nd|rd|th)?$`)

// voiceDateSaid is a date said in the words, from the day it was said:
// "24 December", "the 24th of December", "December 24", the next one (or
// the one just gone, within two months); "on the 24th", the next 24th.
// "the 2nd freezer" and "3 may come" are no dates.
func voiceDateSaid(t []string, day time.Time) (time.Time, bool) {
	at := func(i int) string {
		if i < 0 || i >= len(t) {
			return ""
		}
		return t[i]
	}
	// The day of a month that has it.
	in := func(y int, m time.Month, d int) (time.Time, bool) {
		x := time.Date(y, m, d, 0, 0, 0, 0, storefront.Lagos)
		return x, x.Day() == d
	}
	for i := range t {
		n := voiceDayNumber.FindStringSubmatch(t[i])
		if n == nil || n[1] == "0" {
			continue
		}
		d, _ := strconv.Atoi(n[1])
		before := at(i - 1)
		if before == "the" {
			before = at(i - 2)
		}
		on := slices.Contains([]string{"on", "by", "from", "until", "till", "before", "after", "since"}, before)
		month, name := at(i+1), ""
		if month == "of" {
			month = at(i + 2)
		}
		if voiceMonths[month] == 0 {
			month = at(i - 1)
		}
		if voiceMonths[month] != 0 {
			name = month
		}
		if name == "may" && n[2] == "" && !on {
			name = ""
		}
		if name != "" {
			for y := day.Year() - 1; y <= day.Year()+4; y++ {
				if x, ok := in(y, voiceMonths[name], d); ok && !x.Before(day.AddDate(0, -2, 0)) {
					return x, true
				}
			}
			continue
		}
		if !on || n[2] == "" {
			continue
		}
		for m := 0; m < 3; m++ {
			first := time.Date(day.Year(), day.Month()+time.Month(m), 1, 0, 0, 0, 0, storefront.Lagos)
			if x, ok := in(first.Year(), first.Month(), d); ok && !x.Before(day) {
				return x, true
			}
		}
	}
	return time.Time{}, false
}

// voiceNoteFind is what a note is about: the names it says that the
// business has, and the day it is about. Customers only for one who may
// see the book, as the chat reads them.
func (s *Server) voiceNoteFind(ctx context.Context, j voiceJob) ([]VoiceLink, *time.Time) {
	about := voiceAboutOn(j.words, j.saidAt)
	tokens := voiceTokens(j.words)
	if len(tokens) == 0 {
		return nil, about
	}
	p, err := s.voicePrincipal(ctx, j)
	if err != nil {
		return nil, about
	}
	type named struct{ kind, id, name string }
	var all []named
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		read := func(kind, q string) error {
			rows, err := tx.Query(ctx, q, j.tenant)
			if err != nil {
				return err
			}
			list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (named, error) {
				n := named{kind: kind}
				return n, r.Scan(&n.id, &n.name)
			})
			all = append(all, list...)
			return err
		}
		if s.Invoices != nil && p.Can(PermInvoiceManage) {
			// A customer's name is sealed; its search form is not. Joined
			// by the id their debts and invoices carry.
			if err := read("customer", `SELECT customer_id, search FROM invoice_customers WHERE tenant_id = $1 AND search <> '' AND search <> '(erased)' AND merged_into IS NULL
				ORDER BY created_at DESC LIMIT 2000`); err != nil {
				return err
			}
		}
		if err := read("staff", `SELECT DISTINCT u.id::text, u.name FROM memberships m JOIN users u ON u.id = m.user_id
			WHERE m.tenant_id = $1 AND u.name <> '' LIMIT 500`); err != nil {
			return err
		}
		if s.Purchases.Ready() {
			if err := read("supplier", `SELECT id::text, name FROM suppliers WHERE tenant_id = $1 AND retired_at IS NULL AND name <> '' LIMIT 500`); err != nil {
				return err
			}
		}
		items, err := storefront.Catalogue(ctx, tx, j.tenant)
		for _, it := range items {
			if it.ID != "" && it.Name != "" {
				all = append(all, named{"product", it.ID, it.Name})
			}
		}
		return err
	})
	if err != nil {
		s.Logger.Warn("voice: finding what a note is about", "err", err)
		return nil, about
	}
	has := func(seq []string) bool {
		for i := 0; i+len(seq) <= len(tokens); i++ {
			if slices.Equal(tokens[i:i+len(seq)], seq) {
				return true
			}
		}
		return false
	}
	// A name said whole; else its first word, when no other of its kind
	// starts so ("Ada" for Ada Obi; "rice" for Rice (bag)).
	firsts := map[string]int{}
	for _, n := range all {
		if t := voiceTokens(n.name); len(t) > 0 {
			firsts[n.kind+" "+t[0]]++
		}
	}
	var out []VoiceLink
	seen := map[string]bool{}
	add := func(n named) {
		if k := n.kind + " " + n.id; !seen[k] && len(out) < voiceNoteLinksMax {
			seen[k] = true
			name := n.name
			if n.kind == "customer" {
				name = voiceTitle(name)
			}
			out = append(out, VoiceLink{Kind: n.kind, ID: n.id, Name: name})
		}
	}
	for _, n := range all {
		if t := voiceTokens(n.name); len(t) > 0 && has(t) {
			add(n)
		}
	}
	for _, n := range all {
		t := voiceTokens(n.name)
		if len(t) < 2 || len([]rune(t[0])) < 3 || understanding.IsTitle(t[0]) || voiceBusinessWords[t[0]] || firsts[n.kind+" "+t[0]] != 1 {
			continue
		}
		if has(t[:1]) && !slices.ContainsFunc(out, func(l VoiceLink) bool { return l.Kind == n.kind && slices.Contains(voiceTokens(l.Name), t[0]) }) {
			add(n)
		}
	}
	return out, about
}

// voiceTitle puts a folded name in capitals as a name is written: "ada
// obi" is Ada Obi.
func voiceTitle(s string) string {
	f := strings.Fields(s)
	for i, w := range f {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		f[i] = string(r)
	}
	return strings.Join(f, " ")
}

// voiceNoteSays is a note's line: "Kept as a note · about Ada Obi ·
// Friday 13 March".
func voiceNoteSays(links []VoiceLink, about *time.Time) string {
	parts := []string{voiceNoteLine}
	var names []string
	for _, l := range links[:min(len(links), 2)] {
		names = append(names, l.Name)
	}
	if len(names) > 0 {
		parts = append(parts, "about "+strings.Join(names, " and "))
	}
	if about != nil {
		parts = append(parts, about.Format("Monday 2 January"))
	}
	return strings.Join(parts, " · ")
}

// voiceKeep keeps what was said with no action read: a note, or talk not
// meant for Taskiem. "Note" and no more is asked what to note.
func (s *Server) voiceKeep(ctx context.Context, j voiceJob, end voiceEnd, note bool) voiceEnd {
	if voiceNoteBare.MatchString(j.words) && !j.forwarded {
		end.state, end.line, end.reason = "unsorted", "", "Nothing was said after it"
		end.q = voiceQuestion{ask: "words", text: "What should I note?"}
		return end
	}
	return s.voiceKeepAs(ctx, j, end, note)
}

// voiceKeepAs is voiceKeep of the words as they are (Just keep it).
func (s *Server) voiceKeepAs(ctx context.Context, j voiceJob, end voiceEnd, note bool) voiceEnd {
	links, about := s.voiceNoteFind(ctx, j)
	if note || voiceIsNote(j.words, len(links), about) {
		end.state, end.line, end.reason = "note", voiceNoteSays(links, about), ""
		end.links, end.aboutOn, end.note = links, about, true
		return end
	}
	end.state, end.line, end.reason = "nothing", voiceKeptLine, ""
	return end
}

// voiceNoteTx keeps a note's links and its day, sealed names, in tx: a
// command read again loses the ones it had, but a note keeps those joined
// by hand (the audit log says which).
func (s *Server) voiceNoteTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, e voiceEnd) error {
	if _, err := tx.Exec(ctx, `DELETE FROM voice_note_links l WHERE l.tenant_id = $1 AND l.command_id = $2 AND NOT ($3 AND EXISTS (
		SELECT 1 FROM audit_log a WHERE a.tenant_id = $1 AND a.action = 'voice.note.link' AND a.target = $4 AND a.detail->>'kind' = l.kind AND a.detail->>'ref' = l.ref))`,
		tenant, id, e.note, id.String()); err != nil {
		return err
	}
	var about any
	if e.note && e.aboutOn != nil {
		about = e.aboutOn.Format("2006-01-02")
	}
	if _, err := tx.Exec(ctx, `UPDATE voice_commands SET about_on = $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, about); err != nil {
		return err
	}
	if !e.note {
		return nil
	}
	var had int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM voice_note_links WHERE tenant_id = $1 AND command_id = $2`, tenant, id).Scan(&had); err != nil {
		return err
	}
	for _, l := range e.links[:min(len(e.links), max(voiceNoteLinksMax-had, 0))] {
		name, err := s.Store.PII.SealTx(ctx, tx, tenant, "name", l.Name)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO voice_note_links (tenant_id, command_id, kind, ref, name) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			tenant, id, l.Kind, l.ID, name); err != nil {
			return err
		}
	}
	return nil
}

// voiceWithNotes sets each note's links and day.
func (s *Server) voiceWithNotes(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, vs []VoiceCommand) error {
	at := map[uuid.UUID]int{}
	var ids []uuid.UUID
	for i, v := range vs {
		if v.State == "note" {
			at[v.ID] = i
			ids = append(ids, v.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT command_id, kind, ref, name FROM voice_note_links WHERE tenant_id = $1 AND command_id = ANY ($2) ORDER BY kind, ref`, tenant, ids)
	if err != nil {
		return err
	}
	type link struct {
		id   uuid.UUID
		l    VoiceLink
		name map[string]any
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (link, error) {
		var x link
		return x, r.Scan(&x.id, &x.l.Kind, &x.l.ID, &x.name)
	})
	if err != nil {
		return err
	}
	for _, x := range got {
		n, err := s.Store.PII.OpenTx(ctx, tx, tenant, x.name)
		switch {
		case errors.Is(err, pii.ErrErased):
			x.l.Name = pii.Erased
		case err != nil:
			return err
		default:
			x.l.Name, _ = n.(string)
		}
		v := &vs[at[x.id]]
		v.Links = append(v.Links, x.l)
	}
	return nil
}

// voiceKeepNote is POST …/{id}/keep: Just keep it (§25.3), what was said
// kept as a note, joined to what it is about.
func (s *Server) voiceKeepNote(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var j voiceJob
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if j, err = s.voiceSortable(r, tx, id, "unsorted", "waiting", "answered", "nothing"); err != nil {
			return err
		}
		// Claimed as any other sorting is, so a reading at the same time
		// never keeps what it came to over this.
		return voiceClaimTx(r.Context(), tx, &j)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	j.by = p.UserID
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), voiceReadTimeout)
	end := s.voiceKeepAs(ctx, j, voiceEnd{words: j.words}, true)
	s.voiceFinish(ctx, j, end)
	cancel()
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceDeleteNote is DELETE /v1/voice/commands/{id}: a note deleted, its
// words, links and recording with it, by the one who said it or one who
// manages the business. Only a note: a command that made a record is
// why the record is as it is.
func (s *Server) voiceDeleteNote(w http.ResponseWriter, r *http.Request) {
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
		var state string
		var partOf *uuid.UUID
		var user uuid.UUID
		var received time.Time
		var seconds int
		var over, made bool
		if err := tx.QueryRow(r.Context(), `SELECT state, audio_path, part_of, user_id, received_at, seconds, over, from_note IS NOT NULL FROM voice_commands WHERE tenant_id = $1 AND id = $2`+who+` FOR UPDATE`, args...).
			Scan(&state, &path, &partOf, &user, &received, &seconds, &over, &made); err != nil {
			return err
		}
		if state != "note" && state != "nothing" {
			return fmt.Errorf("%w: only a note, or something kept with nothing to do, is deleted", errConflict)
		}
		// Said with other things (§27): they stay, the next one first now,
		// keeping the recording's length for the month and its words; the
		// recording goes with the note, as Delete says.
		first := id
		if partOf != nil {
			first = *partOf
		}
		var next uuid.UUID
		err := tx.QueryRow(r.Context(), `SELECT id FROM voice_commands WHERE tenant_id = $1 AND part_of = $2 ORDER BY part LIMIT 1`, p.TenantID, id).Scan(&next)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			// Nothing after it takes on the recording's length: what it used
			// of the allowance stays used (VF2), its place in the day's count
			// too when it was the recording's first, read, not kept over.
			if !over && (seconds > 0 || partOf == nil) {
				counted := 0
				if partOf == nil && !made {
					counted = 1
				}
				if _, err := tx.Exec(r.Context(), `INSERT INTO voice_deleted_use (tenant_id, user_id, received_at, seconds, commands) VALUES ($1, $2, $3, $4, $5)`,
					p.TenantID, user, received, min(max(seconds, 0), 600), counted); err != nil {
					return err
				}
			} else if over && partOf == nil {
				// Kept over the allowance: its place in the day's recordings
				// kept over it stays taken (review of VF2).
				if _, err := tx.Exec(r.Context(), `INSERT INTO voice_deleted_use (tenant_id, user_id, received_at, seconds, commands, over) VALUES ($1, $2, $3, 0, 0, true)`,
					p.TenantID, user, received); err != nil {
					return err
				}
			}
		case err != nil:
			return err
		default:
			if _, err := tx.Exec(r.Context(), `UPDATE voice_commands n SET part_of = NULL, seconds = f.seconds, all_words = f.all_words, updated_at = now()
				FROM voice_commands f WHERE n.tenant_id = $1 AND n.id = $3 AND f.tenant_id = $1 AND f.id = $2`, p.TenantID, id, next); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(), `UPDATE voice_commands SET part_of = $3 WHERE tenant_id = $1 AND part_of = $2`, p.TenantID, id, next); err != nil {
				return err
			}
			first = next
		}
		// The rest numbered again, 1 to n, so none says "2 of 3" with two.
		if _, err := tx.Exec(r.Context(), `WITH g AS (
				SELECT id, row_number() OVER (ORDER BY part, said_at, id) AS n, count(*) OVER () AS c FROM voice_commands
				WHERE tenant_id = $1 AND (id = $2 OR part_of = $2) AND id <> $3)
			UPDATE voice_commands v SET part = g.n, parts = g.c, updated_at = now() FROM g WHERE v.tenant_id = $1 AND v.id = g.id`, p.TenantID, first, id); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM voice_commands WHERE tenant_id = $1 AND id = $2`, p.TenantID, id); err != nil {
			return err
		}
		return auditTx(r, tx, "voice.note.delete", id.String(), nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.voiceAudio.Delete(voiceAudioKey{p.TenantID, id})
	if path != nil && s.Media != nil {
		if err := s.Media.Delete(r.Context(), p.TenantID, media.PrivateBucket, []string{*path}); err != nil {
			s.Logger.Warn("voice: deleting a note's recording", "err", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// voiceLinks is POST /v1/voice/commands/{id}/links {kind, id, remove}: a
// note joined by hand to a customer or a product (§25.2), or with remove
// unjoined. Only a note, or one kept with nothing to do (a note once
// joined), by one who may sort it, to one they may see. A customer's id is
// their conversation's (as the chat's tags give it, for one who handles
// orders) or theirs in the customer book (its id, or the key their debts
// and invoices carry, for one who may see the book); either is joined by
// that key, as a note finds them, so the note shows on their page. A
// product's id is its row in the catalogue, or a stock item's (as the
// stock page gives it, for one who sees the tables).
func (s *Server) voiceLinks(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		Kind   string `json:"kind"`
		ID     string `json:"id"`
		Remove bool   `json:"remove"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.ID = strings.TrimSpace(in.ID)
	if in.Kind != "customer" && in.Kind != "product" || in.ID == "" || len(in.ID) > 80 {
		s.fail(w, r, fmt.Errorf("%w: kind is customer or product, with its id", errBadRequest))
		return
	}
	// A stock item's product, read before (the stock is read in its own
	// transaction).
	var stockRef, stockName string
	if in.Kind == "product" && p.Can(PermTableRead) && s.Stock.Ready() {
		if sh, err := s.stockShopOf(r.Context(), p.TenantID); err == nil {
			if it, err := s.stockItem(r.Context(), p.TenantID, sh, in.ID); err == nil && it.ID != "" {
				stockRef, stockName = it.ID, it.Name
			}
		}
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		j, err := s.voiceSortable(r, tx, id, "note", "nothing")
		if err != nil {
			return err
		}
		if in.Remove {
			// Off as the note has it, whether or not the book (or the
			// catalogue) still has them.
			tag, err := tx.Exec(r.Context(), `DELETE FROM voice_note_links WHERE tenant_id = $1 AND command_id = $2 AND kind = $3 AND ref = $4`,
				p.TenantID, id, in.Kind, in.ID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() > 0 {
				return auditTx(r, tx, "voice.note.unlink", id.String(), map[string]any{"kind": in.Kind, "ref": in.ID})
			}
		}
		var ref, name string
		switch in.Kind {
		case "customer":
			if ref, name, err = s.voiceLinkCustomer(r.Context(), tx, p, in.ID); err != nil {
				return err
			}
		case "product":
			items, err := storefront.Catalogue(r.Context(), tx, p.TenantID)
			if err != nil {
				return err
			}
			for _, it := range items {
				if it.ID == in.ID && it.Name != "" {
					ref, name = it.ID, it.Name
				}
			}
			if ref == "" {
				ref, name = stockRef, stockName
			}
			if ref == "" || name == "" {
				return fmt.Errorf("%w: no such product", errBadRequest)
			}
		}
		if in.Remove {
			if _, err := tx.Exec(r.Context(), `DELETE FROM voice_note_links WHERE tenant_id = $1 AND command_id = $2 AND kind = $3 AND ref = $4`,
				p.TenantID, id, in.Kind, ref); err != nil {
				return err
			}
			return auditTx(r, tx, "voice.note.unlink", id.String(), map[string]any{"kind": in.Kind, "ref": ref})
		}
		var n int
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM voice_note_links WHERE tenant_id = $1 AND command_id = $2`, p.TenantID, id).Scan(&n); err != nil {
			return err
		}
		if n >= voiceNoteLinksMax {
			return fmt.Errorf("%w: a note is joined to %d names at most", errConflict, voiceNoteLinksMax)
		}
		sealed, err := s.Store.PII.SealTx(r.Context(), tx, p.TenantID, "name", name)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO voice_note_links (tenant_id, command_id, kind, ref, name) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			p.TenantID, id, in.Kind, ref, sealed); err != nil {
			return err
		}
		// Kept with nothing to do, joined to something: a note now.
		if j.state == "nothing" {
			if _, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'note', sorted_by = $3, sorted_at = now(), updated_at = now()
				WHERE tenant_id = $1 AND id = $2 AND state = 'nothing'`, p.TenantID, id, p.UserID); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "voice.note.link", id.String(), map[string]any{"kind": in.Kind, "ref": ref})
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

// voiceLinkCustomer is the customer an id names, as a note is joined to
// them: the key their debts and invoices carry, and their name. A
// conversation's id for one who handles orders (its line whose key the
// customer book has, else its WhatsApp line's, else its app line's); else
// the customer book's id or key, for one who may see the book.
func (s *Server) voiceLinkCustomer(ctx context.Context, tx pgx.Tx, p *Principal, id string) (string, string, error) {
	if _, err := uuid.Parse(id); err == nil {
		t, err := s.customerThreadIn(ctx, tx, p.TenantID, id)
		switch {
		case errors.Is(err, errCustomerChatNone):
		case err != nil:
			return "", "", err
		case !p.Can(PermOrders):
			return "", "", fmt.Errorf("%w: your role does not include customers' chats, so it can't join a note to one of them", errForbidden)
		default:
			var subjects []string
			for _, row := range []*customerRow{t.wa, t.app} {
				if row != nil && row.subject != "" {
					subjects = append(subjects, row.subject)
				}
			}
			if len(subjects) == 0 {
				return "", "", fmt.Errorf("%w: no such customer", errBadRequest)
			}
			ref := subjects[0]
			var booked string
			if err := tx.QueryRow(ctx, `SELECT customer_id FROM invoice_customers WHERE tenant_id = $1 AND customer_id = ANY ($2) ORDER BY created_at DESC LIMIT 1`,
				p.TenantID, subjects).Scan(&booked); err == nil {
				ref = booked
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return "", "", err
			}
			name := t.view.Name
			if name == "" || name == pii.Erased {
				return "", "", fmt.Errorf("%w: this customer's details were erased", errConflict)
			}
			return ref, name, nil
		}
	}
	if s.Invoices == nil || !p.Can(PermInvoiceManage) {
		return "", "", fmt.Errorf("%w: your role does not include invoices and debts, so it can't join a note to a customer from there", errForbidden)
	}
	var ref, name string
	err := tx.QueryRow(ctx, `SELECT customer_id, search FROM invoice_customers WHERE tenant_id = $1 AND (id::text = $2 OR customer_id = $2)
		AND search <> '' AND search <> '(erased)' ORDER BY created_at DESC LIMIT 1`, p.TenantID, id).Scan(&ref, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", fmt.Errorf("%w: no such customer", errBadRequest)
	}
	return ref, voiceTitle(name), err
}

// voiceNoteFilter is the list's ?about=kind:id (the notes about one
// customer, product, supplier or staff member) as SQL on v.
func voiceNoteFilter(about string, args *[]any) (string, error) {
	kind, ref, ok := strings.Cut(about, ":")
	if !ok || !slices.Contains(voiceNoteKinds, kind) || ref == "" || len(ref) > 80 {
		return "", fmt.Errorf("%w: about is kind:id, the kind one of %s", errBadRequest, strings.Join(voiceNoteKinds, ", "))
	}
	*args = append(*args, kind, ref)
	n := len(*args)
	return ` AND EXISTS (SELECT 1 FROM voice_note_links l WHERE l.command_id = v.id AND l.kind = $` + strconv.Itoa(n-1) + ` AND l.ref = $` + strconv.Itoa(n) + `)`, nil
}

// voiceMatches reports whether a note has q in its words or the names it
// is about (the Notes tab's search; the words are sealed, so it is done
// once they are open).
func voiceMatches(v VoiceCommand, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" || strings.Contains(strings.ToLower(v.Words), q) {
		return true
	}
	return slices.ContainsFunc(v.Links, func(l VoiceLink) bool { return strings.Contains(strings.ToLower(l.Name), q) })
}

// voiceAboutDay is a note's day as the API gives it.
func voiceAboutDay(t *time.Time) *string {
	if t == nil {
		return nil
	}
	d := t.Format("2006-01-02")
	return &d
}

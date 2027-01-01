package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Voice V2 (docs/spec/voice.md §27): several things said in one recording,
// questions answered with their figure and page, and the names sent with a
// recording so the speech service hears them right. Numbers said in words
// are read by the engine (understanding.SpokenNumbers).

// voiceMaxParts is the most things one recording is taken apart into; the
// rest, left whole, is asked for again (voiceTooMany).
const voiceMaxParts = 10

// voiceTooMany is asked of what was said after the first ten things.
const voiceTooMany = "I took only the first 10 things. Say these again, by themselves?"

var (
	// voiceAfterNote is another thing done, said after a note's own
	// sentence ("note the generator needs oil. sold 2 jollof rice, 7,000").
	voiceAfterNote = regexp.MustCompile(`(?i)^\W*(?:(?:and|then|also)\s+)*(?:(?:i|we)(?:'ve)?\s+)?(?:(?:have|don|just|also)\s+)*(?:sold|spent)\s+\S.*\d`)
	// voiceToDo is something to do, said as a sentence of its own ("Call
	// the fridge man on Friday"): a note, never more of the one before.
	voiceToDo = regexp.MustCompile(`(?i)^\W*(?:(?:and|then|also|please|abeg)\s+)*(?:(?:i|we)\s+(?:must|should|need\s+to|have\s+to|want\s+to|will)\s+)?(?:call|phone|ring|remind|meet|visit|see|check|fix|repair|buy|order|find|go)\s+\S`)
)

// voiceNoteNext reports whether nxt begins a note, with what to note.
func voiceNoteNext(nxt string) bool {
	return voiceNoteLead.MatchString(nxt) && len(strings.Fields(voiceNoteLead.ReplaceAllString(nxt, ""))) > 1
}

// voiceNoteDoubt reports whether what follows a note with no full stop
// between may be the note's own ("note the driver came, sold 2 rice 7000"):
// it is asked about, never recorded at once. After something to do ("note
// buy oil, sold 2 rice 7000"), or said of oneself, it is not.
func voiceNoteDoubt(whole, note, nxt string) bool {
	if !voiceNoteLead.MatchString(note) || !voiceAfterNote.MatchString(voiceToRead(nxt)) {
		return false
	}
	if at := strings.Index(whole, note); at >= 0 {
		if between, _, ok := strings.Cut(whole[at+len(note):], nxt); ok && strings.Contains(between, ".") {
			return false
		}
	}
	return !voiceSelf.MatchString(nxt) && !voiceToDo.MatchString(strings.Trim(voiceNoteThat.ReplaceAllString(voiceNoteLead.ReplaceAllString(note, ""), ""), " ,:;"))
}

var (
	voiceSelf     = regexp.MustCompile(`(?i)^\W*(?:(?:and|then|also)\s+)*(?:i|we)\b`)
	voiceNoteThat = regexp.MustCompile(`(?i)^\W*(?:that|to|down|say)\s+`)
)

// voiceSplitAt are where one thing may end and the next begin: "and",
// "then", "also", a comma, a full stop.
var voiceSplitAt = regexp.MustCompile(`(?i)\s*[,;]?\s*\b(?:and then|and also|and|then|also)\b\s*|\s*[,;]\s+|\.\s+`)

// voiceEndsNumber is an account number at the end of a piece.
var voiceEndsNumber = regexp.MustCompile(`\d(?:[ -]?\d){9}[\s.,]*$`)

// voiceItsBank reports whether nxt is the bank of the account number cur
// ends with ("send 2k to 0123456789. O pay"), not a thing of its own.
func voiceItsBank(cur, nxt string) bool {
	if !voiceEndsNumber.MatchString(cur) || len(strings.Fields(nxt)) > 5 || strings.ContainsAny(nxt, "0123456789") {
		return false
	}
	g := understanding.BankMeant(nxt)
	return g.Name != "" || len(g.Near) > 0
}

// voiceSplit takes words apart where each side says a thing of its own
// ("sold two rice and one beans 6,500, Ada paid 5k cash"): a piece that
// says nothing by itself ("one beans 6,500") stays with the one before,
// so one sale's list of things is never taken apart. One piece: nil.
func (s *Server) voiceSplit(ctx context.Context, j voiceJob) []string {
	noted := voiceNoteLead.MatchString(j.words)
	if two := voiceTwice(j.words); two != nil && !noted {
		return two
	}
	if each := voiceEach(j.words); each != nil && !noted {
		return each
	}
	// Never inside a number said in words ("two hundred and fifty
	// thousand").
	spans := understanding.SpokenSpans(j.words)
	locs := slices.DeleteFunc(voiceSplitAt.FindAllStringIndex(j.words, -1), func(l []int) bool {
		return slices.ContainsFunc(spans, func(sp [2]int) bool { return l[0] < sp[1] && l[1] > sp[0] })
	})
	if len(locs) == 0 {
		return nil
	}
	c, ok := s.voiceChatOf(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id), j.words)
	if !ok {
		return nil
	}
	actions := s.chatActionsFor(ctx, c)
	school := s.chatAreas(ctx, c).On(areas.Schools)
	own := s.everydayWorldOf(ctx, c)
	// One thing, however many sentences it is in: unless a later part of
	// it is plainly another thing done.
	whole := func() bool {
		if _, ok := everyday(j.words, own); ok {
			return true
		}
		if _, ok := readNamed(j.words); ok {
			return true
		}
		if n, ok := readShop(j.words); ok && n.Do != linkedTell {
			return true
		}
		n, ok := readOffice(j.words)
		return ok && n.Sure
	}()
	says := func(t string) bool {
		t = voiceToRead(t)
		if voiceTheirCredit.MatchString(t) {
			return true
		}
		if voiceCameIn.MatchString(t) || voiceGotFrom.MatchString(t) {
			return true
		}
		if _, ok := everyday(t, own); ok {
			return true
		}
		if _, ok := readNamed(t); ok {
			return true
		}
		if n, ok := readShop(t); ok && n.Do != linkedTell {
			return true
		}
		if n, ok := readOffice(t); ok && n.Sure {
			return true
		}
		if voiceSaysLast(t) {
			return true
		}
		return len(engineSaid(understanding.Read(t, understanding.Options{}), actions)) > 0 || school && voiceSchoolSays(t)
	}
	var pieces, seps []string
	last := 0
	for _, l := range locs {
		pieces = append(pieces, j.words[last:l[0]])
		seps = append(seps, j.words[l[0]:l[1]])
		last = l[1]
	}
	pieces = append(pieces, j.words[last:])
	var out []string
	cur := pieces[0]
	// apart: a note, or something to do, said beside another thing.
	apart := false
	for k := 1; k < len(pieces); k++ {
		nxt := pieces[k]
		room, stop := len(out) < voiceMaxParts, strings.Contains(seps[k-1], ".")
		rest, _, _ := strings.Cut(j.words[locs[k-1][1]:], ". ") // to its sentence's end
		if voiceNoteLead.MatchString(cur) {
			// A note goes on until another thing done: in a sentence of its
			// own, or after a comma (asked about when it may be the note's:
			// voiceNoteDoubt).
			if room && voiceAfterNote.MatchString(voiceToRead(rest)) && (stop || voiceNoteNext(cur)) {
				out, cur, apart = append(out, strings.TrimSpace(cur)), nxt, true
				continue
			}
			cur += seps[k-1] + nxt
			continue
		}
		if room && (voiceNoteNext(rest) || stop && voiceToDo.MatchString(nxt)) && says(cur) {
			out, cur, apart = append(out, strings.TrimSpace(cur)), nxt, true
			continue
		}
		if room && voiceCounted(cur, nxt) || room && !voiceItsBank(cur, nxt) && voiceTwoPayments(cur, nxt) || room && strings.TrimSpace(nxt) != "" && strings.TrimSpace(cur) != "" && !voiceTheirPart(cur, nxt) && !voiceItsBank(cur, nxt) && says(cur) && says(nxt) && (!whole || voiceOwnThing(cur, nxt)) && !voiceOnePlan(cur, nxt) {
			out = append(out, strings.TrimSpace(cur))
			cur = nxt
			continue
		}
		cur += seps[k-1] + nxt
	}
	out = append(out, strings.Trim(strings.TrimSpace(cur), ",;."))
	if len(out) < 2 {
		return nil
	}
	if apart {
		return out
	}
	// One thing asked of a school, whose pieces only sound like others
	// ("before we close today, JSS 1 A, the ones owing, let their parents
	// know"): unless each piece is the school's, or one is surely
	// something else.
	if school && slices.ContainsFunc(out, func(t string) bool { return !voiceSchoolSays(t) }) && !slices.ContainsFunc(out, func(t string) bool {
		t = voiceToRead(t)
		_, a := everyday(t, own)
		_, b := readNamed(t)
		n, d := readOffice(t)
		return !voiceSchoolSays(t) && (a || b || d && n.Sure)
	}) && s.schoolOne(ctx, c, j.words) {
		return nil
	}
	// One thing told in pieces ("she paid 50k and will pay the balance on
	// Friday", "that invoice, Bisi has settled it"), unless each piece is a
	// whole one.
	if r, ok := everydayLoose(j.words, own); ok && (r.Action == "owe.paid" || strings.Contains(r.Say, ", paid ")) &&
		slices.ContainsFunc(out, func(t string) bool { _, whole := everyday(t, own); return !whole }) &&
		!slices.ContainsFunc(out[1:], func(t string) bool { return voiceOwnThing(out[0], t) }) {
		return nil
	}
	return out
}

var (
	// voicePaidPart is what was paid, or is left, of the thing just said:
	// "She paid 40,000 by transfer", "paid 20k", "balance 50,000".
	voicePaidPart = regexp.MustCompile(`(?i)^\W*(?:(?:and|but|then)\s+)*(?:(?:he|she|they|e|dem|(?:the\s+)?customer)\s+(?:(?:has|have|don|just|only|also|never|not|even)\s+)*(?:paid|pay|dropped|drop|gave|give|sent|send|transferred|brought|bring|deposited|owes?|will|go|promised|says?|said)\b|` +
		`(?:paid|dropped|deposited|collected|received)\s+(?:me\s+|only\s+|just\s+)*₦?\d[\d,.]*\s?k?(?:\s+(?:cash|transfer|pos|naira|by|in|with|now|first|only))*\W*$|(?:the\s+)?(?:balance|remaining|remain|rest|owing|left)\b)`)
	voiceNamePaid = regexp.MustCompile(`^\W*(?:(?i:and|but|then)\s+)*\p{Lu}[\p{L}'-]*\s+(?i:(?:has|have|don|just|only)\s+)*(?i:paid|pay|dropped|gave|sent)\s+(?i:me\s+|us\s+)?₦?\d[\d,.]*\s?k?(?:\s+(?i:cash|transfer|pos|naira|by|in|with|now))*\W*$`)
	voiceSoldTo   = regexp.MustCompile(`(?i)\b(?:sold|sell|bought|took|collected|invoice|bill)\b`)
	// voiceOwnDeed starts another thing done, or to do, with its own
	// figure or name: never a piece of the one before.
	voiceOwnDeed = regexp.MustCompile(`(?i)^\W*(?:(?:and|then|also)\s+)*(?:(?:(?:i|we)(?:'ve)?\s+)?(?:(?:have|has|had|don|just|also|already)\s+)*(?:sold|spent|bought|collected|received|paid|used|gave)\s+\S.*\d` +
		`|(?:(?:i|we)\s+(?:(?:have|just|don|also)\s+)*)?(?:sold|counted)\s+\d.*\p{L}|(?:increase|reduce|change|hide|show|price|set|drop|raise|send|remind|cancel|add|count)\s+\S+)`)
	// voiceDoToIt is something done to what was just named.
	voiceDoToIt = regexp.MustCompile(`(?i)^\W*(?:(?:so|then|and|please|abeg)\s+)*\p{L}+\s+(?:it|am|them|that|dem)(?:\s+(?:off|down|from|back|again|for)\b.*)?$`)
	// voiceTheirDeed is what a customer did, by name ("Bola owes me
	// 3,000").
	voiceTheirDeed = regexp.MustCompile(`^\W*(?:(?:and|then|also)\s+)*\p{Lu}[\p{L}'-]*(?:\s+\p{Lu}[\p{L}'-]*)?\s+(?i:(?:has|have|don|just|also|still)\s+)*(?i:owes?|paid|took|bought)\s.*\d`)
	// voiceCameIn is goods brought by someone.
	voiceCameIn = regexp.MustCompile(`(?i)\b(?:delivered|supplied|brought|received)\s+(?:me\s+|us\s+)?\d`)
	// voiceGotFrom is money got from someone.
	voiceGotFrom = regexp.MustCompile(`^\W*(?:(?i:and|then|also|i|we|have|just|don)\s+)*(?i:collected|received|got)\s+₦?\d[\d,]*(?:\s?k)?(?:\s+naira)?(?:\s+(?i:cash|transfer))?\s+from\s+\p{Lu}`)
	// voiceTheirCredit is what someone took and owes for.
	voiceTheirCredit = regexp.MustCompile(`^\W*(?:(?:and|then|also)\s+)*\p{Lu}[\p{L}'-]*(?:\s+\p{Lu}[\p{L}'-]*)?\s+(?i:(?:has|have|don|just|also)\s+)*(?i:took|take|bought|collected|carried)\s+\d.*(?i:\bcredit\b)`)
	voiceCostPiece   = evRe(`(?:(?:and|then|also)\s+)*(?:(` + evCost + `)[\s,:]+` + evMoney + `|` + evMoney + `\s+(?:for|on)\s+(` + evCost + `))` + evHow)
	voiceSpentWord   = regexp.MustCompile(`(?i)\b(?:spent|bought|buy|used|use|paid|pay|gave|spend)\b|^\W*` + evCost + `\s+₦?\d`)
)

var voiceRemains = regexp.MustCompile(`(?i)^\W*(?:(?:and|only|just|we\s+have|there\s+(?:is|are))\s+)*\d+\s+\S.*\b(?:remain(?:s|ing)?|left)\W*$`)

// voiceCounted reports whether nxt is what was found by what cur says was
// done: "I have finished counting the stock, only 4 bags of rice remain".
func voiceCounted(cur, nxt string) bool {
	n, ok := readOffice(voiceToRead(cur))
	return ok && n.Do == officeDone && voiceRemains.MatchString(voiceToRead(nxt))
}

// voiceTheirPart reports whether nxt is what was paid of the sale in cur,
// or is left of it: one thing with it.
func voiceTheirPart(cur, nxt string) bool {
	if !voiceSoldTo.MatchString(cur) {
		return false
	}
	nxt = voiceToRead(nxt)
	// Named, it is of this sale unless the sale was said to be paid for:
	// "sold 2 bags for 90,000, Emeka paid 40,000".
	return voicePaidPart.MatchString(nxt) || voiceNamePaid.MatchString(nxt) && evPayHow(cur) == "" && strings.ContainsAny(voiceToRead(cur), "0123456789") && !voiceSpentWord.MatchString(cur)
}

// voiceOwnThing reports whether nxt is a thing of its own beside cur,
// though the two together read as one.
func voiceOwnThing(cur, nxt string) bool {
	nxt = strings.Trim(voiceToRead(nxt), " .,;!")
	if voiceDoToIt.MatchString(nxt) {
		return false // "rice is finished, hide it"
	}
	return voiceOwnDeed.MatchString(nxt) || voiceTheirDeed.MatchString(nxt) || voiceCostPiece.MatchString(nxt) && voiceSpentWord.MatchString(voiceToRead(cur))
}

// voiceMakeParts keeps each thing as a command of its own: the first is
// the recording's own command, the others point at it, said a moment
// after it so they keep the order said, each held by a reading of its
// own. The first keeps the whole recording's words, sealed, for each of
// them to show (all_words).
func (s *Server) voiceMakeParts(ctx context.Context, j voiceJob, segs []string) ([]voiceJob, error) {
	n := len(segs)
	jobs := make([]voiceJob, n)
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		all, err := s.Store.PII.SealTx(ctx, tx, j.tenant, "other", j.words)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE voice_commands SET part = 1, parts = $3, all_words = $4, updated_at = now() WHERE tenant_id = $1 AND id = $2 AND state = 'heard' AND claim = $5`,
			j.tenant, j.id, n, all, j.claim)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("%w: taken from its reading meanwhile", errConflict)
		}
		for k, seg := range segs {
			pj := j
			pj.words, pj.part, pj.parts = seg, k+1, n
			if k > 0 {
				pj.id, pj.audioPath, pj.audioType, pj.claim = uuid.New(), nil, "", uuid.New()
				pj.saidAt = j.saidAt.Add(time.Duration(k) * time.Microsecond)
				env, err := s.Store.PII.SealTx(ctx, tx, j.tenant, "other", seg)
				if err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `INSERT INTO voice_commands (id, tenant_id, user_id, channel, said_where, said_at, state, claimed_at, claim, words, language,
					chat_channel, chat_addr, part_of, part, parts, own_app, forwarded)
					SELECT $3, tenant_id, user_id, channel, said_where, $4, 'heard', now(), $8, $5, language, chat_channel, chat_addr, id, $6, $7, own_app, forwarded
					FROM voice_commands WHERE tenant_id = $1 AND id = $2`, j.tenant, j.id, pj.id, pj.saidAt, env, k+1, n, pj.claim); err != nil {
					return err
				}
			}
			jobs[k] = pj
		}
		return nil
	})
	return jobs, err
}

// VoiceAnswer is a question's answer kept with it (§27): its figure, what
// is in it, and the page it is from.
type VoiceAnswer struct {
	Figure string   `json:"figure,omitempty"`
	Lines  []string `json:"lines,omitempty"`
	// See is the page the answer is from: money, stock, orders, owing,
	// bookings, riders, bills, invoices, school_students (class=),
	// school_debtors, school_student, school_clearance (class=),
	// school_payments, school_results.
	See string `json:"see,omitempty"`
	// SeeQuery is what to open the page on, as a query string ("class=<id>",
	// "id=<student>", "tab=to_check"); "" for the page as it opens. For
	// see "page", the page itself: "path=/payroll&name=Payroll" (VT7).
	SeeQuery string `json:"see_query,omitempty"`
}

// voiceSee is the page each question's answer is from.
var voiceSee = map[string]string{
	"sales.today": "money", "sales.week": "money", "money.week": "money", "money.invoices": "invoices",
	"stock.low": "stock", "stock.one": "stock", "orders.open": "orders", "orders.one": "orders",
	"owe.list": "owing", "bookings.today": "bookings", "riders.list": "riders", "riders.today": "riders",
	"buying.bills":   "bills",
	"school.debtors": "school_debtors", "school.balance": "school_student", "school.today": "school_payments",
	"school.results.check": "school_results", "school.results.publish": "school_results", "school.results.how": "school_results",
}

var voiceFigure = regexp.MustCompile(`₦\s?\d+(?:,\d+)*(?:\.\d{1,2})?`)

// voiceAnswerFrom is what the chat answered, as the answer's page shows it:
// the first figure it gives, its lines (eight at most), and its page.
func voiceAnswerFrom(action string, said []string) *VoiceAnswer {
	var lines []string
	for _, m := range said {
		for _, l := range strings.Split(m, "\n") {
			l = strings.TrimSpace(strings.Trim(strings.TrimSpace(l), "*_•-"))
			if l == "" || strings.HasPrefix(l, "http") || strings.Contains(l, "taskiem.") {
				continue
			}
			if len(lines) < 8 {
				lines = append(lines, voiceLine(l))
			}
		}
	}
	if len(lines) == 0 {
		return nil
	}
	a := &VoiceAnswer{Lines: lines, See: voiceSee[action]}
	if action == "orders.open" {
		return a // each order's price: the first one's is no total
	}
	for _, l := range lines {
		if f := voiceFigure.FindString(l); f != "" {
			a.Figure = strings.ReplaceAll(f, " ", "")
			break
		}
	}
	return a
}

// voiceAnswerTx keeps an answer: its lines sealed (they can name
// customers), its figure and page not.
func (s *Server) voiceAnswerTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, a *VoiceAnswer) error {
	if a == nil {
		_, err := tx.Exec(ctx, `UPDATE voice_commands SET answer = NULL WHERE tenant_id = $1 AND id = $2`, tenant, id)
		return err
	}
	keep := map[string]any{"figure": a.Figure, "see": a.See}
	if a.SeeQuery != "" {
		keep["see_query"] = a.SeeQuery
	}
	if len(a.Lines) > 0 {
		env, err := s.Store.PII.SealTx(ctx, tx, tenant, "other", strings.Join(a.Lines, "\n"))
		if err != nil {
			return err
		}
		keep["lines"] = env
	}
	_, err := tx.Exec(ctx, `UPDATE voice_commands SET answer = $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, keep)
	return err
}

// openAnswer opens a kept answer.
func (s *Server) openAnswer(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, v *VoiceCommand) error {
	raw := v.answerRaw
	v.answerRaw = nil
	if raw == nil {
		return nil
	}
	a := &VoiceAnswer{}
	a.Figure, _ = raw["figure"].(string)
	a.See, _ = raw["see"].(string)
	a.SeeQuery, _ = raw["see_query"].(string)
	if env, ok := raw["lines"].(map[string]any); ok {
		w, err := s.Store.PII.OpenTx(ctx, tx, tenant, env)
		if err != nil && !isErased(err) {
			return err
		}
		if t, ok := w.(string); ok && t != "" {
			a.Lines = strings.Split(t, "\n")
		}
	}
	v.Answer = a
	return nil
}

// voiceNotYours is the answer to a question about what the person may not
// see (§10): asked of everything the business has, it is one they are not
// given ("how much came in today?" asked by staff). "" when it is not.
func (s *Server) voiceNotYours(ctx context.Context, c *chat, words string) string {
	if !voiceIsQuestion(words) {
		return ""
	}
	theirs := s.chatActionsFor(ctx, c)
	plain := understanding.Read(voiceToRead(words), understanding.Options{})
	if len(engineSaid(plain, theirs)) > 0 {
		return ""
	}
	// Only what the business has: an area it has not turned on, or a
	// service not running here, is not someone else's to see.
	on := s.chatAreas(ctx, c)
	whole := wholeChat(c)
	for _, a := range engineSaid(plain, chatActions) {
		if a.Does != doesShow || slices.ContainsFunc(theirs, func(t chatAction) bool { return t.ID == a.ID }) || !s.mayAct(whole, on, a) {
			continue
		}
		owner := "the owner"
		_ = chatTx(ctx, s, c, func(tx pgx.Tx) error {
			var n string
			if err := tx.QueryRow(ctx, `SELECT u.name FROM memberships m JOIN users u ON u.id = m.user_id
				WHERE m.tenant_id = $1 AND m.role = 'owner' AND u.name <> '' ORDER BY m.created_at LIMIT 1`, c.tenant.ID).Scan(&n); err == nil {
				if f := strings.Fields(n); len(f) > 0 {
					owner = f[0]
				}
			}
			return nil
		})
		return "You can't see " + lowerFirst(a.Title) + " here: ask " + owner
	}
	return ""
}

// voiceCannot is what a role may not do, as its refusal says it.
var voiceCannot = map[string]string{
	"sales.sell": "record sales", "money.spent": "record money spent", "money.cash": "record cash in or out", "money.invoice": "make invoices",
	"owe.add": "record what someone owes", "owe.paid": "record a customer's payment", "owe.send": "send customers what they owe",
	"buying.pay": "record what a supplier was paid",
	"stock.add":  "change the stock", "stock.new": "change the stock", "stock.adjust": "change the stock", "stock.count": "change the stock",
	"products.add": "add products", "products.price": "change prices", "products.hide": "change products",
	"school.pay": "record school fees", "school.remind": "send school fee reminders",
}

// voiceRoleCannot is the answer to something said that the person's role
// may not do, of what the business has: told at once and plainly, with
// nothing asked first and no note kept of it. "" when they may, when it is
// a question (voiceNotYours), a note, or has not happened. action is what
// the words were read as, "" when nothing they may do was read.
func (s *Server) voiceRoleCannot(ctx context.Context, j voiceJob, ch chatChannel, addr, action string) string {
	if j.forwarded || voiceIsQuestion(j.words) || voiceNoteLead.MatchString(j.words) {
		return ""
	}
	c, ok := s.voiceChatOf(ctx, j, ch, addr, j.words)
	if !ok {
		return ""
	}
	on := s.chatAreas(ctx, c)
	whole := wholeChat(c)
	may := func(id string) bool {
		a, ok := chatActionByID(id)
		return !ok || s.mayAct(c, on, a) || !s.mayAct(whole, on, a)
	}
	own := s.everydayWorldOf(ctx, c)
	if r, ok := everyday(j.words, own); ok && (action == "" || r.Action == "money.spent") {
		action = r.Action
	} else if r, loose := everydayLoose(j.words, own); !ok && action == "" && loose && r.Action == "money.spent" {
		action = r.Action // "paid 5,000 for transport" names no supplier
	}
	if action == "" {
		plain := understanding.Read(voiceToRead(j.words), understanding.Options{})
		said := engineSaid(plain, chatActions)
		if len(said) == 0 || len(engineSaid(plain, s.chatActionsFor(ctx, c))) > 0 || said[0].Does == doesShow {
			return ""
		}
		action = said[0].ID
		theirs := s.chatActionsFor(ctx, whole)
		if er := engineRead(voiceToRead(j.words), theirs, understanding.Options{Known: s.chatKnown(ctx, c, knownKindsFor(engineSaid(plain, theirs)))}); er.Action != "" {
			action = er.Action
		}
	}
	what := ""
	a, known := chatActionByID(action)
	switch {
	case voiceNotDone(j.words, action):
		return ""
	case known && a.Does == doesShow:
		return "" // a question, which says itself it is not theirs to see
	case !may(action):
		what = voiceOr(voiceCannot[action], "do that")
	case action == "sales.sell" && voiceOnCreditTo.MatchString(j.words) && !may("owe.add"):
		what = "record a sale on credit"
	default:
		return ""
	}
	return "Your role here can't " + what + ": ask " + s.ownerFirstName(ctx, c) + ". Nothing was recorded."
}

// wholeChat is the chat as one who may do everything in the business: what
// the business has, whoever asks.
func wholeChat(c *chat) *chat {
	all := *c.p
	all.Permissions = make(map[string]bool, len(allPermissions))
	for _, p := range allPermissions {
		all.Permissions[p] = true
	}
	return &chat{ch: c.ch, addr: c.addr, p: &all, tenant: c.tenant, tenants: c.tenants, lang: c.lang, in: c.in}
}

// voiceNamesFor are the names sent with a recording (D16): the business's
// products, and its staff's and riders' first names. Customers' and
// suppliers' names are never sent: they are matched here. shown: the names
// as the person may see them (the team only to those who manage it, the
// riders only to those who handle orders); else all of them, as sent to
// the speech service with each recording.
func (s *Server) voiceNamesFor(ctx context.Context, tenant, user uuid.UUID, shown bool) (products, people []string) {
	c, ok := s.voiceChatOf(ctx, voiceJob{tenant: tenant, user: user}, &voiceChannel{webChannel: webChannel{s: s, tenant: tenant}}, webAddr(user), "")
	if !ok {
		return nil, nil
	}
	kinds := []string{knownProduct, knownStaff, knownRider}
	if shown {
		kinds = kinds[:1]
		if c.p.Can(PermMemberManage) {
			kinds = append(kinds, knownStaff)
		}
		if c.p.Can(PermOrders) {
			kinds = append(kinds, knownRider)
		}
	} else {
		c = wholeChat(c)
	}
	seen := map[string]bool{}
	for _, k := range s.businessKnown(ctx, c, kinds) {
		name := strings.TrimSpace(k.Name)
		if k.Kind != knownProduct {
			if f := strings.Fields(name); len(f) > 0 {
				name = f[0]
			}
		}
		key := k.Kind + ":" + strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true
		if k.Kind == knownProduct {
			products = append(products, name)
		} else {
			people = append(people, name)
		}
	}
	return products, people
}

// voicePromptMax is how much of the names is sent (the speech service
// reads a short prompt; the most recent products first).
const voicePromptMax = 600

// voiceBanks are the banks and wallets the speech service is told of.
const voiceBanks = "OPay, PalmPay, Moniepoint, Kuda, GTBank, Access Bank, Zenith Bank, UBA, First Bank"

// voicePrompt is the names as the speech service's prompt, read afresh for
// each recording, so a product or rider added a moment ago is heard (the
// chat reads the same names for each message it reads).
func (s *Server) voicePrompt(ctx context.Context, tenant, user uuid.UUID) string {
	products, people := s.voiceNamesFor(ctx, tenant, user, false)
	var b strings.Builder
	// The banks people pay most, for one who may pay: a service that is not
	// told of OPay writes "OP" or "OK".
	if c, ok := s.voiceChatOf(ctx, voiceJob{tenant: tenant, user: user}, &voiceChannel{webChannel: webChannel{s: s, tenant: tenant}}, webAddr(user), ""); ok && c.p.Can(PermMoneyPay) {
		b.WriteString(voiceBanks)
	}
	// A school's own words first: its assessments, classes, subjects and
	// fees, never a student's or guardian's name (part A's
	// schoolSpeechHints, schools_readings.go).
	if s.voiceSchoolOn(ctx, tenant, user) {
		if hints := strings.TrimSuffix(s.schoolSpeechHints(ctx, tenant), "."); hints != "" {
			if b.Len() > 0 {
				b.WriteString(", ")
			}
			b.WriteString(hints)
		}
	}
	// A rider's own words: the businesses it delivers for, the references
	// and areas it holds, the step words; never a customer's name
	// (voice_riders.go).
	if s.Dispatch.Ready() {
		if hints := s.riderSpeechHints(ctx, tenant); len(hints) > 0 {
			if b.Len() > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strings.TrimSuffix(riderPrompt(hints), "."))
		}
	}
	for _, n := range append(products, people...) {
		if b.Len()+len(n)+2 > voicePromptMax {
			break
		}
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(n)
	}
	p := b.String()
	if p != "" {
		p += "."
	}
	return p
}

// voiceNames is GET /v1/voice/names: the names sent with each recording
// (Settings › Voice › Names I listen for).
func (s *Server) voiceNames(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	products, people := s.voiceNamesFor(r.Context(), p.TenantID, p.UserID, true)
	out := struct {
		Products      []string `json:"products"`
		ProductsCount int      `json:"products_count"`
		People        []string `json:"people"`
		PeopleCount   int      `json:"people_count"`
		// A school's own words, and that its students' and guardians'
		// names are never sent (chat_school_words.go).
		SchoolWords       *[]string `json:"school_words,omitempty"`
		StudentsNeverSent bool      `json:"students_never_sent,omitempty"`
		// A rider's words: the businesses it delivers for, the references
		// and areas it holds, the step words; its customers' names are
		// never sent (voice_riders.go).
		RiderWords         *[]string `json:"rider_words,omitempty"`
		CustomersNeverSent bool      `json:"customers_never_sent,omitempty"`
	}{Products: products[:min(len(products), 60)], ProductsCount: len(products), People: people[:min(len(people), 60)], PeopleCount: len(people)}
	if sw := s.voiceSchoolWords(r.Context(), p.TenantID, p.UserID); sw != nil {
		sw = sw[:min(len(sw), 60)]
		out.SchoolWords, out.StudentsNeverSent = &sw, true
	}
	if s.Dispatch.Ready() {
		if rw := s.riderSpeechHints(r.Context(), p.TenantID); len(rw) > 0 {
			rw = rw[:min(len(rw), 60)]
			out.RiderWords, out.CustomersNeverSent = &rw, true
		}
	}
	if out.Products == nil {
		out.Products = []string{}
	}
	if out.People == nil {
		out.People = []string{}
	}
	writeJSON(w, http.StatusOK, out)
}

func isErased(err error) bool { return errors.Is(err, pii.ErrErased) }

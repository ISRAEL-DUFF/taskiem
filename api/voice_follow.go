package api

// What is said about the last thing said (docs/spec/voice.md §43, VT4).
// For ten minutes Taskiem remembers what a person recorded by voice in a
// business: theirs only, there only. "Undo that" undoes it; "no, it was
// 3" changes it; "same for Indomie, 2 cartons" records it again for
// something else; "what did I just record?" says it.
//
// Undoing and changing are shown first, what was and what it would be,
// and done on a tap, on the very record shown (voice_commands.follows). A
// change undoes the old record only as the new one is made. What was sent
// to a customer, paid out, or counted since is never undone this way: it
// is said why, and where to change it.

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// voiceRemembers is how long the last things said are remembered.
const voiceRemembers = 10 * time.Minute

// What a command says of an earlier one.
const (
	followUndo    = "undo"
	followCorrect = "correct"
	// followRedo: a correction whose old record is undone, the new one not
	// made yet.
	followRedo  = "redo"
	followAgain = "again"
	// followAnswer finishes one that waited for an amount.
	followAnswer = "answer"
)

// voiceFollow is what a command says of an earlier one, kept sealed with
// it (voiceSaid), the earlier one's id in voice_commands.follows.
type voiceFollow struct {
	Op string `json:"op"`
	// As are the earlier one's words with what was said put in them: what
	// the command is read as. "" when it is not known yet.
	As string `json:"as,omitempty"`
	// Before is the earlier record, in short.
	Before string `json:"before,omitempty"`
	// Now: the new record is made without the chat asking first, so the
	// old one is undone before it is said again.
	Now bool `json:"now,omitempty"`
	// Note is said with the change ("25 then, 2 less since: 23 now.").
	Note string `json:"note,omitempty"`
	// All of what that recording made, not one thing of it.
	All bool `json:"all,omitempty"`

	target uuid.UUID
	// heard are the command's own words, as kept.
	heard string
	// drop is a waiting command this one takes the place of.
	drop uuid.UUID
	// alt is another total it may come to (voiceFixed).
	alt int64
}

// voiceFollowKey carries the record a person picked, of several.
type voiceFollowKey struct{}

// asRead puts the words a follow-up is read as in the place of its own.
func (j *voiceJob) asRead() {
	if j.follow != nil && j.follow.As != "" {
		j.follow.heard, j.words = j.words, j.follow.As
	}
}

// voiceLast is something a person said lately and what it came to.
type voiceLast struct {
	id, root        uuid.UUID
	state, action   string
	kind, ask       string
	made            *uuid.UUID
	saidAt          time.Time
	parts           int
	words, as, line string
	follow          *voiceFollow
	choices         []VoiceChoice
	question        string
}

// pending reports whether it made nothing yet: it waits for a tap or a
// word.
func (l voiceLast) pending() bool {
	return l.made == nil && (l.state == "waiting" || l.state == "unsorted")
}

var voiceLineLead = regexp.MustCompile(`^(?:Recorded(?:\s+S-\w+)?\s*[:.]|Done:)\s*`)

// told is the record in short, for a question.
func (l voiceLast) told() string {
	t := strings.TrimRight(voiceLineLead.ReplaceAllString(voiceFirstLine(l.line), ""), ".")
	if t == "" || l.pending() || l.kind == "stock" || strings.HasPrefix(l.action, "stock.") {
		t = voicePretty(l.as)
		if m := officeRemindCmd.FindStringSubmatch(l.as); m != nil {
			t = "remind me: " + m[2]
		}
	}
	return voiceClip(strings.TrimSpace(t), 90)
}

// voiceDateGoesOn is after a year that is a date's: "2026" of 2026-12-25.
var voiceDateGoesOn = regexp.MustCompile(`^-\d{2}-\d{2}`)

// voicePretty writes the sums in a record's words as naira.
func voicePretty(as string) string {
	counts, sums, part := voiceNums(as, 0)
	for _, c := range counts {
		if c.unit == "" && c.n >= 1000 && !voiceDateGoesOn.MatchString(as[c.to:]) {
			c.kobo = c.n * 100
			sums = append(sums, c)
		}
	}
	if part != nil {
		sums = append(sums, *part)
	}
	slices.SortFunc(sums, func(a, b voiceNum) int { return b.from - a.from })
	for _, x := range sums {
		as = as[:x.from] + naira(x.kobo) + as[x.to:]
	}
	return as
}

// voiceLastTx is voiceLastAllTx without what only undoes: an undo is not a
// record.
func (s *Server) voiceLastTx(ctx context.Context, tx pgx.Tx, j voiceJob, only uuid.UUID) ([]voiceLast, error) {
	all, err := s.voiceLastAllTx(ctx, tx, j, only)
	return slices.DeleteFunc(all, func(l voiceLast) bool {
		if l.follow != nil && l.follow.Op == followUndo {
			return true
		}
		if _, undoes := readVoiceUndo(l.words); undoes && l.made == nil {
			return true
		}
		// Nor what waits to be told more, but for a record half said.
		return l.state == "unsorted" && l.made == nil && l.ask != "amount" && !voiceCorrects[l.action]
	}), err
}

// voiceLastAllTx are the last things a person said in a business that made
// something or wait to, newest first: those of the ten minutes before j,
// or, for only, that one and what was said with it.
func (s *Server) voiceLastAllTx(ctx context.Context, tx pgx.Tx, j voiceJob, only uuid.UUID) ([]voiceLast, error) {
	rows, err := tx.Query(ctx, `SELECT v.id, coalesce(v.part_of, v.id), v.state, coalesce(v.action, ''), coalesce(v.made_kind, ''), coalesce(v.ask, ''), v.made_id, v.said_at, v.parts, v.words, v.said, v.follows
		FROM voice_commands v
		WHERE v.tenant_id = $1 AND v.user_id = $2 AND v.id <> $3 AND NOT v.forwarded
		  AND v.state IN ('recorded', 'sent', 'held', 'dont_send', 'ready_to_pay', 'waiting', 'unsorted')
		  AND ($4::uuid IS NULL AND v.said_at < $5 AND greatest(v.said_at, coalesce(v.sorted_at, v.said_at)) > $6
		    OR coalesce(v.part_of, v.id) = (SELECT coalesce(o.part_of, o.id) FROM voice_commands o WHERE o.tenant_id = $1 AND o.id = $4))
		ORDER BY greatest(v.said_at, coalesce(v.sorted_at, v.said_at)) DESC, v.said_at DESC, v.part DESC LIMIT 20`,
		j.tenant, j.user, j.id, uuidOrNil(only), j.saidAt, j.saidAt.Add(-voiceRemembers))
	if err != nil {
		return nil, err
	}
	type sealed struct {
		words, said map[string]any
		follows     *uuid.UUID
	}
	var out []voiceLast
	var raw []sealed
	for rows.Next() {
		var l voiceLast
		var x sealed
		if err := rows.Scan(&l.id, &l.root, &l.state, &l.action, &l.kind, &l.ask, &l.made, &l.saidAt, &l.parts, &x.words, &x.said, &x.follows); err != nil {
			rows.Close()
			return nil, err
		}
		out, raw = append(out, l), append(raw, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	kept := out[:0]
	for i, l := range out {
		if raw[i].words != nil {
			w, err := s.Store.PII.OpenTx(ctx, tx, j.tenant, raw[i].words)
			if err != nil {
				continue // erased
			}
			l.words, _ = w.(string)
		}
		if raw[i].said != nil {
			said, err := s.openSaid(ctx, tx, j.tenant, raw[i].said)
			if err != nil {
				return nil, err
			}
			l.line, l.as, l.follow, l.choices, l.question = said.Line, said.As, said.Follow, said.Choices, said.Question
			if l.follow != nil && raw[i].follows != nil {
				l.follow.target = *raw[i].follows
			}
		}
		if l.follow != nil && l.follow.As != "" {
			l.as = l.follow.As
		}
		if l.as == "" {
			l.as = voiceToRead(l.words)
		}
		kept = append(kept, l)
	}
	return kept, nil
}

func uuidOrNil(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

// isKind reports whether it is a record of the kind named ("that sale").
func (l voiceLast) isKind(kind string) bool {
	switch kind {
	case "":
		return true
	case "sale":
		return l.kind == "sale" || l.made == nil && l.action == "sales.sell"
	case "money":
		return l.kind == "money" || l.made == nil && strings.HasPrefix(l.action, "money.") && l.action != "money.invoice"
	case "debt":
		return l.kind == "debt" || l.kind == "sale" && voiceOnCreditTo.MatchString(l.as) || l.made == nil && l.action == "owe.add"
	case "payment":
		return l.kind == "debt_payment" || l.kind == "school_payment" || l.kind == "payment" || l.made == nil && l.action == "owe.paid"
	case "invoice":
		return l.kind == "invoice"
	case "stock":
		return l.kind == "stock" || strings.HasPrefix(l.action, "stock.")
	}
	return false
}

// voiceWhyNotTx is why what a command made can't be undone by voice, and
// where to change it; "" when it can. fixing: it is counted again, not
// undone, so a count of several things, or one that changed nothing, needs
// none.
func (s *Server) voiceWhyNotTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, l voiceLast, fixing bool) (string, error) {
	if l.made == nil {
		if l.pending() || l.state == "held" || fixing && l.action == "stock.count" {
			return "", nil
		}
		if l.action == "stock.count" {
			return "I can't undo that count by voice. Say the right count, or change it in Stock.", nil
		}
		return "I can't undo that one by voice. Change it where it is kept.", nil
	}
	if l.kind == "payment" {
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM payments WHERE id = $1`, *l.made).Scan(&status); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
		if status == "" || status == "prepared" || status == "cancelled" {
			return "", nil
		}
		return "That payment was sent, or waits for an OK, so I can't call it back. See it in Payments.", nil
	}
	if !voiceUndoKinds[l.kind] {
		return "I can't undo that one by voice. Change it where it is kept.", nil
	}
	if gone, err := s.voiceGoneTx(ctx, tx, tenant, l.kind, *l.made); err != nil || gone {
		return "", err
	}
	if l.kind == "sale" || l.kind == "stock" {
		item, err := stock.CountedSinceTx(ctx, tx, tenant, *l.made)
		if err != nil {
			return "", err
		}
		if item != "" {
			return item + " was counted after that, so undoing it would make the count wrong. Change it in Stock.", nil
		}
	}
	can, err := s.voiceCanUndoTx(ctx, tx, tenant, l.kind, *l.made)
	if err != nil || can {
		return "", err
	}
	switch l.kind {
	case "invoice":
		x, err := s.Invoices.Get(ctx, tx, tenant, l.made.String())
		if err != nil && !errors.Is(err, invoicing.ErrNotFound) {
			return "", err
		}
		if x.PaidKobo > 0 {
			return "Invoice " + x.Number + " was paid on since, so I can't undo it. Open it in Invoices.", nil
		}
		return "Invoice " + x.Number + " was sent already, so I can't undo it by voice. Void it in Invoices.", nil
	case "sale":
		return "That sale's money was matched, paid or changed since, so I can't undo it by voice. Change it in Money.", nil
	case "debt":
		return "Something was paid on that debt since, so I can't undo it by voice. Change it in Customers.", nil
	case "debt_payment":
		return "That payment was used or changed since, so I can't undo it by voice. Change it in Customers.", nil
	case "money":
		return "That one was matched or changed since, so I can't undo it by voice. Change it in Money.", nil
	case "school_payment":
		return "That payment was checked already, so I can't undo it by voice. Change it in the school's payments.", nil
	}
	return "It was changed since, so I can't undo it by voice. Change it where it is kept.", nil
}

// voiceLetGoTx undoes what an earlier command made, or drops one that made
// nothing yet: as who said it asks, and who tapped, both with the right
// to. why is why it could not be.
func (s *Server) voiceLetGoTx(ctx context.Context, tx pgx.Tx, j voiceJob, id uuid.UUID) (why string, err error) {
	var l voiceLast
	if err := tx.QueryRow(ctx, `SELECT id, state, coalesce(action, ''), coalesce(made_kind, ''), made_id FROM voice_commands
		WHERE tenant_id = $1 AND user_id = $2 AND id = $3 FOR UPDATE`, j.tenant, j.user, id).Scan(&l.id, &l.state, &l.action, &l.kind, &l.made); errors.Is(err, pgx.ErrNoRows) {
		return "It is no longer there.", nil
	} else if err != nil {
		return "", err
	}
	if !slices.Contains([]string{"recorded", "sent", "held", "dont_send", "ready_to_pay", "waiting", "unsorted"}, l.state) {
		return "It was undone or changed already.", nil
	}
	by, err := s.voicePrincipal(ctx, j)
	if err != nil {
		return "", err
	}
	who := []*Principal{by}
	if j.by != uuid.Nil && j.by != j.user {
		if by, err = s.principalOf(ctx, j.tenant, j.by); err != nil {
			return "", err
		}
		who = append(who, by)
	}
	if l.made != nil {
		for _, p := range who {
			if perm := voiceUndoPerm[l.kind]; perm != "" && !p.Can(perm) {
				return "You can't undo that one: ask who manages the business.", nil
			}
		}
	}
	if why, err := s.voiceWhyNotTx(ctx, tx, j.tenant, l, j.follow != nil && j.follow.Op == followCorrect); err != nil || why != "" {
		return why, err
	}
	to := "undone"
	switch {
	case l.made == nil:
		if l.state != "recorded" {
			to = "nothing"
		}
	case l.kind == "payment":
		if err := s.voiceCancelPaymentTx(ctx, tx, by, j.tenant, *l.made, l.id); err != nil {
			return "", err
		}
	default:
		gone, err := s.voiceGoneTx(ctx, tx, j.tenant, l.kind, *l.made)
		if err != nil {
			return "", err
		}
		if !gone {
			if err := voiceUndoErr(s.voiceUndoTx(ctx, tx, j.tenant, l.kind, *l.made, by.Actor(), saidByMistake)); err != nil {
				return "", err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = $3, sorted_by = $4, sorted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2`,
		j.tenant, l.id, to, by.UserID); err != nil {
		return "", err
	}
	if to == "undone" {
		if err := s.voiceSayUndoneTx(ctx, tx, j.tenant, l.id); err != nil {
			return "", err
		}
	}
	if j.follow != nil && j.follow.Op == followCorrect {
		if err := voicePutRightTx(ctx, tx, j.tenant, l.id); err != nil {
			return "", err
		}
	}
	if l.made == nil {
		return "", nil
	}
	return "", auditAsTx(ctx, tx, by, "voice.undo", l.id.String(), map[string]any{"made_kind": l.kind, "made_id": l.made.String(), "said": j.id.String()})
}

var errVoiceWhy = errors.New("voice: not let go")

// voiceLetGo is voiceLetGoTx for all of ids or none of them.
func (s *Server) voiceLetGo(ctx context.Context, j voiceJob, ids ...uuid.UUID) string {
	why := ""
	err := db.InTenantTx(context.WithoutCancel(ctx), s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		for _, id := range ids {
			var err error
			if why, err = s.voiceLetGoTx(ctx, tx, j, id); err != nil {
				return err
			}
			if why != "" {
				return errVoiceWhy
			}
		}
		return nil
	})
	switch {
	case err == nil:
		return ""
	case errors.Is(err, errVoiceWhy):
		return why
	case errors.Is(err, errConflict), errors.Is(err, errForbidden):
		return "It can't be undone now: " + voiceErrWords(err)
	}
	s.Logger.Error("voice: undoing the last thing said", "command", j.id, "err", err)
	return "I couldn't undo it just now. Try again."
}

// voiceFollowing reads what is said about the last thing said. done: end is
// all it came to. Else the job is to be read on, its words and what they
// follow put in when it changes or repeats an earlier one.
func (s *Server) voiceFollowing(ctx context.Context, j voiceJob) (out voiceJob, end voiceEnd, done bool) {
	f := j.follow
	if f != nil && f.As != "" || j.ai != "" {
		return j, end, false
	}
	end = voiceEnd{words: j.words}
	if f != nil && f.Op == followUndo && j.yes {
		return j, s.voiceUndoes(ctx, j, end), true
	}
	picked := uuid.Nil
	if f != nil {
		picked = f.target
	}
	if j.forwarded || j.words == "" || voiceNoteLead.MatchString(j.words) || picked == uuid.Nil && (j.answered || j.yes) {
		j.follow = nil
		return j, end, false
	}
	j.follow = nil
	if picked == uuid.Nil {
		if e, ok := s.voiceReplies(ctx, j); ok {
			return j, e, true
		}
	}
	undo, undoes := readVoiceUndo(j.words)
	fix, fixes := readVoiceFix(j.words)
	bareHow := false
	if m := voiceHowOnly.FindStringSubmatch(j.words); m != nil && !undoes {
		// "Transfer", of the sale just recorded as cash.
		how := strings.ToLower(m[1])
		if strings.HasSuffix(how, "transfer") {
			how = "transfer"
		}
		fix, fixes, bareHow = voiceFix{sure: true, how: how}, true, true
	}
	again, isAgain := readVoiceAgain(j.words)
	recalls := voiceRecalls(j.words)
	asks := voiceFixAsks.MatchString(strings.Trim(strings.Join(strings.Fields(j.words), " "), " .,!"))
	then := voiceUndoThen.FindStringSubmatch(strings.Trim(strings.Join(strings.Fields(j.words), " "), " .,!"))
	if !undoes && then != nil {
		if fix, fixes = readVoiceFix("no, " + then[1]); fix.whole == "" {
			fix.whole = voiceToRead(then[1])
		}
		fix.wrong = true
	}
	if !undoes && !fixes && !fix.wrong && !isAgain && !recalls && !asks && then == nil {
		return j, end, false
	}
	var lasts []voiceLast
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		var err error
		lasts, err = s.voiceLastTx(ctx, tx, j, picked)
		return err
	}); err != nil {
		s.Logger.Warn("voice: the last things said", "err", err)
		return j, end, false
	}
	if picked != uuid.Nil {
		lasts = slices.DeleteFunc(lasts, func(l voiceLast) bool { return l.id != picked })
	}
	switch {
	case recalls:
		return j, voiceRecall(end, lasts), true
	case undoes:
		return s.voiceUndoAsk(ctx, j, end, undo, lasts, "")
	case isAgain:
		return s.voiceAgain(ctx, j, end, again, lasts)
	}
	if bareHow {
		// Of the last thing alone, and only one that keeps how it was paid.
		if len(lasts) == 0 || !voiceHowKept[lasts[0].action] || lasts[0].pending() {
			return j, end, false
		}
		lasts = lasts[:1]
		if was := voiceFirstLine(lasts[0].line); strings.Contains(was, " in "+fix.how) || strings.Contains(was, " by "+fix.how) {
			end.state, end.line = "answered", "It is so already: "+lasts[0].told()+"."
			return j, end, true
		}
	}
	if out, e, ok := s.voiceCorrect(ctx, j, end, fix, fixes, then != nil, lasts); ok {
		return out, e, e.state != ""
	}
	if then != nil && len(lasts) > 0 {
		return s.voiceUndoAsk(ctx, j, end, voiceUndoWords{last: true}, lasts, " I didn't get the rest of it: say it again after.")
	}
	if asks && len(lasts) > 0 {
		// Something is wrong, and not said what.
		end.state, end.reason = "unsorted", "Not said what should change"
		end.follow = &voiceFollow{Op: followCorrect, target: lasts[0].id, Before: lasts[0].told()}
		end.q = voiceQuestion{ask: "words", text: "What should change in “" + lasts[0].told() + "”? Say it like “it was 3 bags” or “it was 6,000”."}
		return j, end, true
	}
	return j, end, false
}

// voiceRecall says what was just recorded.
func voiceRecall(end voiceEnd, lasts []voiceLast) voiceEnd {
	var done, waits []string
	for _, l := range lasts {
		switch {
		case l.pending():
			waits = append(waits, "“"+voiceClip(l.told(), 60)+"”")
		default:
			done = append(done, voiceClip(l.told(), 60))
		}
	}
	end.state = "answered"
	switch {
	case len(done) == 0 && len(waits) == 0:
		end.line = "Nothing was recorded by voice in the last ten minutes. What you said before that is in your voice list."
		return end
	case len(done) == 0:
		end.line = "Nothing yet: " + waits[0] + " waits for your tap."
		return end
	}
	end.line = "You last recorded: " + done[0] + "."
	if len(done) > 1 {
		end.line += " Before that: " + strings.Join(done[1:min(len(done), 3)], "; ") + "."
	}
	if len(waits) > 0 {
		end.line += fmt.Sprintf(" %d more to answer.", len(waits))
	}
	return end
}

// voiceNoneLast is said when nothing said lately can be undone.
const voiceNoneLast = "Nothing you said in the last ten minutes can be undone. For an older one, open your voice list and tap Undo."

// voiceUndoAsk asks to undo the last thing said, or which of them; one that
// made nothing yet is dropped there and then. more is said after.
func (s *Server) voiceUndoAsk(ctx context.Context, j voiceJob, end voiceEnd, u voiceUndoWords, lasts []voiceLast, more string) (voiceJob, voiceEnd, bool) {
	if u.kind == "invoice" && u.of != "" {
		return j, end, false // whose, said: the invoice words' (VC3)
	}
	fits := lasts[:0:0]
	for _, l := range lasts {
		if !l.isKind(u.kind) || u.of != "" && !voiceWordIn(l.as+" "+l.line, u.of) {
			continue
		}
		// "Cancel that sale" is of the sale, not of a change to it that
		// waits.
		if (u.kind != "" || u.last || u.all || u.of != "") && l.pending() && l.follow != nil && l.follow.Op == followCorrect {
			continue
		}
		fits = append(fits, l)
	}
	if len(fits) == 0 && u.of != "" && (u.kind == "sale" || u.kind == "money" || u.kind == "debt" || u.kind == "payment") {
		end.state, end.line = "answered", "You said nothing about “"+voiceClip(u.of, 40)+"” in the last ten minutes that I can undo. For an older one, open your voice list and tap Undo."
		return j, end, true
	}
	if len(fits) == 0 {
		if u.kind == "invoice" || u.of != "" {
			return j, end, false // an older one, by its name
		}
		end.state, end.line = "answered", voiceNoneLast
		return j, end, true
	}
	top := fits[0]
	var with []voiceLast // what was said with it, in the order said
	for _, l := range fits {
		if l.root == top.root {
			with = append([]voiceLast{l}, with...)
		}
	}
	if u.nth > 0 {
		if len(with) < u.nth {
			end.state, end.line = "answered", fmt.Sprintf("You said %d thing%s last, so I can't tell which one that is. Open your voice list and tap Undo on it.", len(with), map[bool]string{true: "", false: "s"}[len(with) == 1])
			return j, end, true
		}
		top = with[u.nth-1]
		u.last = true
	}
	if len(with) > 1 && !u.all && !u.last && u.kind == "" && u.of == "" {
		end.state, end.reason = "unsorted", "You said more than one thing: which?"
		end.follow = &voiceFollow{Op: followUndo, target: top.id}
		end.q = voiceQuestion{ask: "follow", text: "Which one should I undo?" + more}
		if len(with) == 2 {
			end.q.choices = append(end.q.choices, VoiceChoice{Label: with[0].told(), Value: with[0].id.String()}, VoiceChoice{Label: with[1].told(), Value: with[1].id.String()}, VoiceChoice{Label: "Both", Value: "all"})
			return j, end, true
		}
		for _, l := range with[:min(len(with), 8)] {
			end.q.choices = append(end.q.choices, VoiceChoice{Label: l.told(), Value: l.id.String()})
		}
		end.q.choices = append(end.q.choices, VoiceChoice{Label: "All of them", Value: "all"})
		return j, end, true
	}
	if !u.all {
		with = []voiceLast{top}
	}
	if len(with) == 1 && top.pending() {
		if why := s.voiceLetGo(ctx, j, top.id); why != "" {
			end.state, end.line = "answered", why
			return j, end, true
		}
		end.state, end.line = "answered", "Dropped: “"+top.told()+"”. Nothing was recorded."
		if top.follow != nil && top.follow.Op == followCorrect {
			end.line = "Left as it was: " + top.follow.Before + "."
		}
		end.line += more
		return j, end, true
	}
	var told []string
	for _, l := range with {
		why := ""
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
			var err error
			why, err = s.voiceWhyNotTx(ctx, tx, j.tenant, l, false)
			return err
		}); err != nil {
			s.Logger.Warn("voice: whether it can be undone", "err", err)
			why = "I couldn't look at it just now. Try again."
		}
		if why != "" {
			end.state, end.line = "answered", why
			return j, end, true
		}
		told = append(told, l.told())
	}
	what := "“" + strings.Join(told, "” and “") + "”"
	end.state, end.line, end.reason = "waiting", "Undo "+what, "Waiting for your tap"
	end.follow = &voiceFollow{Op: followUndo, target: top.id, Before: strings.Join(told, "; "), All: len(with) > 1}
	end.q = voiceQuestion{ask: "confirm", text: "Undo " + what + "?" + more, choices: []VoiceChoice{{Label: "Yes, undo", Value: "yes"}}}
	return j, end, true
}

// voiceUndoes undoes what was asked about, its Yes tapped.
func (s *Server) voiceUndoes(ctx context.Context, j voiceJob, end voiceEnd) voiceEnd {
	f := j.follow
	end.follow = f
	end.state = "answered"
	ids := []uuid.UUID{f.target}
	told := f.Before
	var lasts []voiceLast
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		var err error
		lasts, err = s.voiceLastTx(ctx, tx, j, f.target)
		return err
	}); err != nil {
		s.Logger.Warn("voice: what is undone", "err", err)
	}
	if f.All {
		ids = ids[:0]
		var t []string
		for _, l := range lasts {
			ids, t = append(ids, l.id), append([]string{l.told()}, t...)
		}
		told = strings.Join(t, "; ")
	} else if i := slices.IndexFunc(lasts, func(l voiceLast) bool { return l.id == f.target }); i >= 0 {
		told = lasts[i].told()
	}
	if len(ids) == 0 {
		end.line = "It was undone or changed already."
		return end
	}
	if why := s.voiceLetGo(ctx, j, ids...); why != "" {
		end.line = why
		return end
	}
	end.line = "Undone: " + told + "."
	return end
}

// voiceReads is how words are read: said in people's own way, or as the
// chat's own.
func (s *Server) voiceReads(ctx context.Context, j voiceJob, words string) (kind, action string, amount int64, rd voiceReading) {
	rj := j
	rj.words, _, _ = voiceDay(words, j.saidAt)
	ch, addr := &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id)
	kind, action, amount, rd = s.voiceKind(ctx, rj, ch, addr)
	if own, ok := s.voiceEveryday(ctx, rj, ch, addr, rj.words, kind, action, rd); ok {
		return own.kind, own.action, own.amount, own.rd
	}
	return kind, action, amount, rd
}

// voiceFactsOf are what a record's words say.
func (s *Server) voiceFactsOf(ctx context.Context, j voiceJob, w everydayWorld, l voiceLast) voiceFacts {
	_, action, amount, rd := s.voiceReads(ctx, j, l.as)
	x := voiceFacts{action: l.action, kobo: amount, thing: w.has, person: func(name string) bool { return s.voiceKnowsWho(ctx, j, name) }}
	if x.action == "" {
		x.action = action
	}
	if x.action == "" && rd.ok {
		x.action = rd.a.ID
	}
	if rd.ok {
		x.who = strings.TrimSpace(rd.er.Values["who"])
		if k, ok := parseKobo(rd.er.Values[voiceMoneyField(rd.a)]); ok && x.kobo == 0 {
			x.kobo = k
		}
	}
	if m := voiceCreditName.FindStringSubmatch(l.as); m != nil {
		x.who = strings.TrimSpace(m[1])
	}
	if x.who == "" && x.action == "owe.paid" {
		if who, _, _, ok := moneyFrom(l.as); ok {
			x.who = who
		}
	}
	return x
}

var voiceCreditName = regexp.MustCompile(`(?i)\bcredit\s+(?:to|for)\s+([\p{L}][\p{L}' .-]*?)(?:,|\s+(?:yesterday|last\s+night|on\s+\p{L}+day|\d)|$)`)

// voiceKnowsWho reports whether a name is a customer's, whole or their
// first name: only for one who may see the customer book.
func (s *Server) voiceKnowsWho(ctx context.Context, j voiceJob, name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return false
	}
	return slices.ContainsFunc(s.voiceCloseNames(ctx, j, name), func(c VoiceChoice) bool {
		n := strings.ToLower(c.Value)
		return n == name || strings.HasPrefix(n, name+" ")
	})
}

// voiceCorrect puts what was said right in the last record it fits: its
// words with the change in them, to be read, shown and, on a tap, recorded
// in the old one's place. ok false when it corrects nothing; with an empty
// end, the job is to be read on.
func (s *Server) voiceCorrect(ctx context.Context, j voiceJob, end voiceEnd, fix voiceFix, fixes, any bool, lasts []voiceLast) (voiceJob, voiceEnd, bool) {
	c, ok := s.voiceChatOf(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id), j.words)
	if !ok {
		return j, end, false
	}
	w := s.everydayWorldOf(ctx, c)
	// Only a figure said, or what is known by its name: else it is other
	// talk ("no, the driver came").
	plain := fixes && (fix.count != "" || fix.kobo > 0 || fix.bare > 0) && (fix.rest == "" || w.has != nil && w.has(fix.rest))
	if len(lasts) == 0 {
		if !plain {
			return j, end, false
		}
		what := naira(fix.kobo)
		switch {
		case fix.count != "":
			what = strings.TrimSpace(fix.count + " " + fix.unit)
			if fix.rest != "" {
				what += " of " + fix.rest
			}
		case fix.bare > 0:
			what = strconv.FormatInt(fix.bare, 10)
		}
		end.state, end.reason = "unsorted", "Nothing said lately to change"
		end.q = voiceQuestion{ask: "words", text: "Change what to " + what + "? You recorded nothing by voice in the last ten minutes. Say the whole thing, or open an older one in your voice list."}
		return j, end, true
	}
	if fix.kind != "" {
		if of := slices.DeleteFunc(slices.Clone(lasts), func(l voiceLast) bool { return !l.isKind(fix.kind) }); len(of) > 0 {
			lasts = of
		}
	} else if fix.rest != "" && fix.not == "" && (fix.count != "" || fix.kobo > 0) {
		// "It was 25 cartons of Indomie": the last one of Indomie, though
		// something else was said since.
		about := func(l voiceLast) bool { return voiceWordIn(l.as+" "+voiceFirstLine(l.line), fix.rest) }
		if i := slices.IndexFunc(lasts, about); i > 0 {
			lasts = lasts[i:]
		}
	}
	type hit struct {
		l   voiceLast
		out voiceFixed
	}
	var hits []hit
	// The newest still waits, and the change does not fit it: an older
	// record is never changed in its place.
	stuck := func(i int) bool { return lasts[i].pending() && voiceCorrects[lasts[i].action] }
	if fixes {
		for i := 0; i < len(lasts) && len(hits) == 0 && (i == 0 || !stuck(i-1)); {
			// Those said in one recording are as near as each other.
			root := lasts[i].root
			for ; i < len(lasts) && lasts[i].root == root; i++ {
				l := lasts[i]
				if l.action != "" && !voiceCorrects[l.action] {
					continue
				}
				x := s.voiceFactsOf(ctx, j, w, l)
				if out, ok := voiceApplyFix(l.as, x, fix); ok && voiceCorrects[x.action] {
					hits = append(hits, hit{l, out})
				}
			}
		}
	}
	if len(hits) > 1 {
		end.state, end.reason = "unsorted", "You said more than one thing: which?"
		end.follow = &voiceFollow{Op: followCorrect, target: hits[0].l.id}
		end.q = voiceQuestion{ask: "follow", text: "Which one should change?"}
		for _, h := range slices.Backward(hits) {
			end.q.choices = append(end.q.choices, VoiceChoice{Label: h.l.told(), Value: h.l.id.String()})
		}
		return j, end, true
	}
	if len(hits) == 0 {
		// The whole of it said again: "sorry, I sold 3 bags for 135k".
		if fix.wrong && fix.whole != "" {
			if kind, action, _, rd := s.voiceReads(ctx, j, fix.whole); voiceRecords(kind, action, rd) || kind == "held" && voiceHeldMakes[action] {
				if action == "" {
					action = rd.a.ID
				}
				said := any || voiceFixSaid.MatchString(strings.TrimSuffix(voiceToRead(j.words), fix.whole))
				if i := slices.IndexFunc(lasts, func(l voiceLast) bool { return l.action == action }); i >= 0 {
					hits = append(hits, hit{lasts[i], voiceFixed{words: fix.whole}})
				} else if said && voiceCorrects[lasts[0].action] {
					hits = append(hits, hit{lasts[0], voiceFixed{words: fix.whole}})
				}
			}
		}
		if len(hits) == 0 {
			if !plain {
				return j, end, false
			}
			if lasts[0].kind == "payment" {
				end.state, end.line = "answered", voicePayFixWords(lasts[0].state)
				return j, end, true
			}
			end.state, end.reason = "unsorted", "Not clear what should change"
			end.q = voiceQuestion{ask: "words", text: "I'm not sure what to change in “" + lasts[0].told() + "”. Say it in full, like “sold 3 bags of rice for 90,000 cash”, and undo the old one."}
			return j, end, true
		}
	}
	h := hits[0]
	if h.out.same {
		end.state, end.line = "answered", "It is so already: "+h.l.told()+"."
		if h.l.pending() {
			end.line = "That is what waits for your yes: " + h.l.told() + ". It is not recorded yet: tap Yes on it."
		}
		return j, end, true
	}
	f := &voiceFollow{Op: followCorrect, As: h.out.words, Before: h.l.told(), target: h.l.id, heard: j.words, alt: h.out.alt}
	switch {
	case h.l.pending() && h.l.follow != nil && h.l.follow.target != uuid.Nil && h.l.follow.Op != followAgain:
		// A change to a change that still waits: of the same record.
		f.Op, f.Before, f.target, f.drop = h.l.follow.Op, h.l.follow.Before, h.l.follow.target, h.l.id
	case h.l.pending() && h.l.state == "unsorted":
		f.Op, f.drop = followAnswer, h.l.id
	default:
		why := ""
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
			var err error
			why, err = s.voiceWhyNotTx(ctx, tx, j.tenant, h.l, true)
			return err
		}); err != nil {
			s.Logger.Warn("voice: whether it can be changed", "err", err)
			why = "I couldn't look at it just now. Try again."
		}
		if why != "" {
			end.state, end.line = "answered", why
			return j, end, true
		}
	}
	if h.l.action == "stock.count" && fix.count+strconv.FormatInt(fix.bare, 10) != "0" {
		f.As, f.Note = s.voiceCountMoved(ctx, j, h.l, f.As)
		if f.As == "" {
			end.state, end.line = "answered", f.Note
			return j, end, true
		}
	}
	if fix.day == "" {
		f.As = voiceSameDay(f.As, h.l, j.saidAt)
	}
	j.follow, j.words = f, f.As
	return j, voiceEnd{}, true
}

// voiceSameDay keeps a record changed after midnight under the day it was
// said.
func voiceSameDay(as string, l voiceLast, now time.Time) string {
	midnight := func(t time.Time) time.Time {
		t = t.In(storefront.Lagos)
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, storefront.Lagos)
	}
	if !voiceDated[l.action] || midnight(l.saidAt).Equal(midnight(now)) {
		return as
	}
	// The day it was of, as said then ("yesterday", said the day before).
	rest, phrase, on := voiceDay(as, l.saidAt)
	if phrase == "" {
		on = l.saidAt
	} else if on.IsZero() {
		return as
	}
	switch back := int(midnight(now).Sub(midnight(on)).Hours()+12) / 24; back {
	case 0:
		return rest
	case 1:
		return rest + " yesterday"
	default:
		return rest + " " + strconv.Itoa(back) + " days ago"
	}
}

// voiceCountMoved are the words of a count put right after things were sold
// or added: the count then, less what went since. "" with why when it can't
// be worked out.
func (s *Server) voiceCountMoved(ctx context.Context, j voiceJob, l voiceLast, as string) (words, note string) {
	if l.made == nil || l.kind != "stock" {
		return as, ""
	}
	var set, since int64
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT coalesce(m.set_to, 0), coalesce((SELECT sum(x.change) FROM stock_movements x WHERE x.tenant_id = m.tenant_id AND x.stock_item_id = m.stock_item_id
				AND x.id <> m.id AND x.reason <> 'count' AND x.created_at > m.created_at), 0)::bigint
			FROM stock_movements m WHERE m.tenant_id = $1 AND m.id = $2`, j.tenant, *l.made).Scan(&set, &since)
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.Logger.Warn("voice: what moved since a count", "err", err)
		return "", "I couldn't look at it just now. Try again."
	}
	if err != nil || since == 0 {
		return as, ""
	}
	old, _, _ := voiceNums(l.as, 0)
	now, _, _ := voiceNums(as, 0)
	if len(old) != 1 || len(now) != 1 || old[0].n <= 0 || set%old[0].n != 0 || since%(set/old[0].n) != 0 || now[0].n+since/(set/old[0].n) < 0 {
		return "", "Some of it was sold or added since that count, so I can't put it right this way. Count it again and say how many there are now."
	}
	moved := since / (set / old[0].n)
	n := now[0].n + moved
	note = fmt.Sprintf("%d then, %d less since: %d now.", now[0].n, -moved, n)
	if moved > 0 {
		note = fmt.Sprintf("%d then, %d more since: %d now.", now[0].n, moved, n)
	}
	return as[:now[0].from] + strconv.FormatInt(n, 10) + as[now[0].to:], note
}

// voiceCorrects are the records put right by voice.
var voiceCorrects = map[string]bool{"sales.sell": true, "money.spent": true, "money.cash": true, "owe.add": true, "owe.paid": true,
	"stock.add": true, "stock.adjust": true, "stock.count": true, "money.invoice": true}

// voiceAgain records the last one it fits again, for something else.
func (s *Server) voiceAgain(ctx context.Context, j voiceJob, end voiceEnd, fix voiceFix, lasts []voiceLast) (voiceJob, voiceEnd, bool) {
	c, ok := s.voiceChatOf(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id), j.words)
	if !ok {
		return j, end, false
	}
	w := s.everydayWorldOf(ctx, c)
	for _, l := range lasts {
		if !voiceCorrects[l.action] {
			continue
		}
		if as, ok := voiceApplyAgain(l.as, s.voiceFactsOf(ctx, j, w, l), fix); ok {
			j.follow = &voiceFollow{Op: followAgain, As: as, Before: l.told(), target: l.id, heard: j.words}
			j.words = as
			return j, voiceEnd{}, false
		}
	}
	end.state, end.reason = "unsorted", "Nothing said lately to repeat"
	end.q = voiceQuestion{ask: "words", text: "The same as what? I have nothing like it from your last ten minutes. Say the whole thing."}
	return j, end, true
}

// voiceFollowPick is the one picked of several (ask follow): a tap's, or
// the one its words name. all: every one of them.
func voiceFollowPick(offered []VoiceChoice, value, words string) (id uuid.UUID, all, ok bool) {
	if value == "" {
		t := voiceTokens(words)
		var fits []string
		for _, c := range offered {
			if c.Value == "all" && slices.ContainsFunc(t, func(x string) bool { return x == "all" || x == "both" || x == "everything" }) {
				return uuid.Nil, true, true
			}
			if c.Value != "all" && c.Value != voiceContinue && slices.ContainsFunc(t, func(x string) bool {
				return len([]rune(x)) > 2 && !voicePickWord[x] && voiceWordIn(c.Label, x)
			}) {
				fits = append(fits, c.Value)
			}
		}
		if len(fits) == 0 {
			var each []string
			for _, c := range offered {
				if c.Value != "all" && c.Value != voiceContinue {
					each = append(each, c.Value)
				}
			}
			at := map[string]int{"first": 0, "second": 1, "third": 2, "last": len(each) - 1}
			for _, x := range t {
				if i, ok := at[x]; ok && i < len(each) && i >= 0 {
					fits = append(fits, each[i])
				}
			}
		}
		if len(fits) != 1 {
			return uuid.Nil, false, false
		}
		value = fits[0]
	} else if !slices.ContainsFunc(offered, func(c VoiceChoice) bool { return c.Value == value }) {
		return uuid.Nil, false, false
	}
	if value == "all" {
		return uuid.Nil, true, true
	}
	id, err := uuid.Parse(value)
	return id, false, err == nil
}

// voicePickWord are words of an answer that name none of them.
var voicePickWord = map[string]bool{"the": true, "one": true, "that": true, "and": true, "for": true, "undo": true, "only": true, "just": true, "cash": true}

var voiceYesWords = regexp.MustCompile(`(?i)^\W*(?:yes|yeah|yep|yea|ok|okay|sure|correct|go\s+ahead|do\s+(?:it|am)|undo\s+(?:it|am|that)|na\s+so)(?:[\s,.!]+(?:please|abeg|undo\s+(?:it|am|that)|do\s+(?:it|am)|change\s+(?:it|am)|o|sir|ma))*\W*$`)

// voiceMakeWay undoes the record a change takes the place of. Not ok: why
// is what it came to, and nothing is changed.
func (s *Server) voiceMakeWay(ctx context.Context, j *voiceJob, end voiceEnd) (voiceEnd, bool) {
	if why := s.voiceLetGo(ctx, *j, j.follow.target); why != "" {
		end.state, end.line, end.action = "answered", why+" Nothing was changed.", ""
		return end, false
	}
	j.follow.Op = followRedo
	return end, true
}

var voiceWillOwe = regexp.MustCompile(`[^\n.!?]*\bwill owe ₦[\d,.]*\d in all\.\s*`)

// voiceShowChange says what a follow-up changes: before and after, asked
// or done.
func voiceShowChange(j voiceJob, end *voiceEnd) {
	f := j.follow
	end.follow = f
	if f.Op == followAgain && end.state == "waiting" && end.q.ask == "confirm" {
		if t := voiceFirstLine(end.line); strings.HasSuffix(t, "?") && len(end.q.choices) == 1 {
			end.q.text = t
		}
	}
	if f.Op != followCorrect && f.Op != followRedo {
		return
	}
	switch {
	case f.Op == followCorrect && end.state == "waiting":
		yes := "Yes, change it"
		end.q.ask, end.q.text = "confirm", "Change “"+f.Before+"” to “"+voicePretty(f.As)+"”?"
		if _, sums, part := voiceNums(f.As, 0); f.alt > 0 && len(sums) == 1 && part == nil {
			// Only how many was said: the total as it was, or at the price
			// of each.
			end.q.text = "Change “" + f.Before + "” to “" + voicePretty(f.As) + "”? Or is it " + naira(f.alt) + " now?"
			end.q.choices = []VoiceChoice{{Label: "Yes, " + naira(sums[0].kobo), Value: "yes"}, {Label: naira(f.alt), Value: strconv.FormatInt(f.alt, 10)}}
		} else if len(end.q.choices) == 0 || len(end.q.choices) == 1 && end.q.choices[0].Value == "yes" {
			end.q.choices = []VoiceChoice{{Label: yes, Value: "yes"}}
		}
		if f.Note != "" {
			end.q.text += " " + f.Note
		}
		// What they will owe counts the record this one replaces too.
		end.line = strings.TrimSpace(voiceWillOwe.ReplaceAllString(end.line, ""))
	case f.Op == followCorrect && end.state == "unsorted" && end.q.text != "":
		end.q.text = voiceFirstLine(end.q.text) + " (Changing “" + voiceClip(f.Before, 60) + "”.)"
	case f.Op == followRedo && (end.state == "recorded" || end.state == "held"):
		end.line = voiceFirstLine(end.line) + "\nBefore: " + f.Before + "."
	case f.Op == followRedo && end.state != "sent" && end.madeID == nil:
		// Undone, and the new one is not made: never left unsaid.
		end.q.text = strings.TrimSpace("“" + voiceClip(f.Before, 60) + "” was undone, but the new one is not recorded yet. " + voiceFirstLine(end.q.text))
	}
}

package api

// A question answered by the next thing said (docs/spec/voice.md §52): "yes",
// "no", "cash", "5,000", "it was Bisi", said with the microphone and not on
// the question's own card. It is the answer to the newest thing that waits,
// taken as if it was tapped or said there: never kept as a note, never lost.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

var (
	// voiceNoWords say no to what is asked.
	voiceNoWords = regexp.MustCompile(`(?i)^\W*(?:no+|nope|nah|no\s+be\s+(?:so|am|that)|leave\s+(?:it|am)|don'?t|do\s+not|don'?t\s+(?:record|undo|do|change|send)\s+(?:it|am|that))(?:[\s,.!]+(?:please|abeg|thanks?|o|sir|ma|leave\s+(?:it|am)|don'?t|no))*\W*$`)
	// voiceSumOnly is an amount and nothing else.
	voiceSumOnly = regexp.MustCompile(`(?i)^\W*(?:(?:it\s+(?:was|is)|it's|for|na|about|just|only)\s+)*(₦?\s?\d[\d,]*(?:\.\d+)?\s?k?)(?:\s*(?:naira|only|cash|o|sir|ma|please|abeg))*\W*$`)
	// voiceNameOnly is a name and nothing else, with what leads to it.
	voiceNameOnly = regexp.MustCompile(`^\W*((?i:(?:it\s+(?:was|is)|it's|na|to|for|that\s+(?:was|is))\s+)*)(\p{L}[\p{L}'-]*(?:\s+\p{L}[\p{L}'-]*){0,3})\W*$`)
	// voiceHowOnly is how it was paid and nothing else.
	voiceHowOnly = regexp.MustCompile(`(?i)^\W*(?:(?:it\s+(?:was|is)|it's|na|by|with|in|(?:he|she|they)\s+(?:paid|pay)(?:\s+(?:by|with|in))?)\s+)*(cash|(?:bank\s+)?transfer|pos)(?:[\s,.]+(?:please|abeg|o|sir|ma))*\W*$`)
)

// voiceNoName are words said alone that name no one.
var voiceNoName = map[string]bool{"thanks": true, "thank": true, "hello": true, "hi": true, "yes": true, "yeah": true, "no": true, "okay": true, "ok": true,
	"please": true, "good": true, "fine": true, "god": true, "amen": true, "well": true, "done": true, "stop": true, "wait": true, "sorry": true, "nothing": true,
	"cash": true, "transfer": true, "pos": true, "credit": true, "customer": true, "someone": true, "somebody": true, "nobody": true, "wrong": true, "help": true,
	"sales": true, "stock": true, "orders": true, "money": true, "today": true, "yesterday": true, "bye": true, "madam": true, "oga": true}

// voiceReplySaid is what words said alone answer, of a question waiting:
// its tap, or its words. ok false when they answer none like it.
func voiceReplySaid(l voiceLast, words string, knows func(string) bool) (value, said string, ok bool) {
	t := strings.Trim(strings.Join(strings.Fields(voiceCurly.Replace(words)), " "), " .,!")
	if t == "" || strings.HasSuffix(t, "?") {
		return "", "", false
	}
	offered := func(v string) bool {
		return slices.ContainsFunc(l.choices, func(c VoiceChoice) bool { return c.Value == v })
	}
	// One of its taps, by its own words.
	for _, c := range l.choices {
		if c.Value != voiceContinue && strings.EqualFold(strings.Trim(voiceParens.ReplaceAllString(c.Label, ""), " .,!"), t) {
			return c.Value, "", true
		}
	}
	// Or by its figure, said or typed ("85,000").
	if m := voiceSumOnly.FindStringSubmatch(voiceToRead(t)); m != nil && l.ask != "amount" {
		if k, ok := parseKobo(strings.ReplaceAll(m[1], " ", "")); ok && k >= 5000 {
			for _, c := range l.choices {
				if strings.Contains(" "+c.Label+" ", " "+naira(k)+" ") {
					return c.Value, "", true
				}
			}
		}
	}
	if voiceYesWords.MatchString(t) && offered("yes") {
		return "yes", "", true
	}
	read := voiceToRead(t)
	if l.follow != nil && l.follow.Op == followCorrect && l.follow.As == "" && l.ask == "words" {
		// "What should change?": anything short that can be put in it.
		f := strings.Fields(strings.ToLower(t))
		if _, fits := readVoiceFix("no, " + t); fits && len(f) <= 5 && (len(f) != 1 || !voiceNoName[f[0]] || voiceHowOnly.MatchString(t)) {
			return "", t, true
		}
	}
	switch l.ask {
	case "amount", "confirm":
		if m := voiceSumOnly.FindStringSubmatch(read); m != nil && (l.ask == "amount" || strings.ContainsAny(strings.ToLower(m[1]), "k,₦") || len(m[1]) > 3) {
			return "", strings.TrimSpace(m[1]), true
		}
	case "customer":
		m := voiceNameOnly.FindStringSubmatch(t)
		if m == nil {
			break
		}
		f := strings.Fields(m[2])
		if slices.ContainsFunc(f, func(w string) bool { return voiceNoName[strings.ToLower(w)] }) {
			break
		}
		named := !slices.ContainsFunc(f, func(w string) bool { return !unicode.IsUpper([]rune(w)[0]) })
		if named || m[1] != "" && len(f) == 1 || knows(m[2]) {
			return "", m[2], true
		}
	}
	return "", "", false
}

// voiceHit is a question some words answer: its tap (value), or its words
// (said); neither for a no.
type voiceHit struct {
	l           voiceLast
	value, said string
}

func (h voiceHit) no() bool { return h.value == "" && h.said == "" }

// takesWords reports whether its question is one any words may answer.
func (l voiceLast) takesWords() bool {
	return l.follow == nil && slices.Contains([]string{"words", "chat", "pick", "customer"}, l.ask)
}

// voiceHits are the questions waiting that words said alone fit.
func (s *Server) voiceHits(ctx context.Context, j voiceJob, waits []voiceLast) []voiceHit {
	var hits []voiceHit
	no := voiceNoWords.MatchString(strings.TrimSpace(j.words))
	for _, l := range waits {
		if no && l.ask == "confirm" {
			hits = append(hits, voiceHit{l: l})
		} else if v, said, ok := voiceReplySaid(l, j.words, func(n string) bool { return s.voiceKnowsWho(ctx, j, n) }); ok {
			hits = append(hits, voiceHit{l, v, said})
		}
	}
	return hits
}

// voiceReplyTo is what words typed straight after question asked, or one
// said with it, answer: the one they fit; else asked itself, when it waits
// alone and they are nothing of their own. n is how many they fit.
func (s *Server) voiceReplyTo(ctx context.Context, j voiceJob, asked uuid.UUID, ch chatChannel, addr string) (h voiceHit, n int, err error) {
	var waits []voiceLast
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		var err error
		waits, err = s.voiceLastAllTx(ctx, tx, j, asked)
		return err
	}); err != nil {
		return h, 0, err
	}
	waits = slices.DeleteFunc(waits, func(l voiceLast) bool { return !l.pending() || l.ask == "" })
	if hits := s.voiceHits(ctx, j, waits); len(hits) > 0 {
		return hits[0], len(hits), nil
	}
	if len(waits) == 1 && waits[0].takesWords() && !s.voiceOwnWords(ctx, j, ch, addr) {
		return voiceHit{l: waits[0], said: j.words}, 1, nil
	}
	return h, 0, nil
}

// voiceReplies takes words said alone as the answer to the newest thing
// that waits for one. done false when nothing waits, or they answer
// nothing.
func (s *Server) voiceReplies(ctx context.Context, j voiceJob) (end voiceEnd, done bool) {
	end = voiceEnd{words: j.words}
	if j.by != uuid.Nil || j.answered || j.yes || j.forwarded || j.parts > 1 || j.ai != "" || len(strings.Fields(j.words)) > 7 || voiceNoteLead.MatchString(j.words) {
		return end, false
	}
	var lasts []voiceLast
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		var err error
		lasts, err = s.voiceLastAllTx(ctx, tx, j, uuid.Nil)
		return err
	}); err != nil {
		s.Logger.Warn("voice: what waits for an answer", "err", err)
		return end, false
	}
	if len(lasts) == 0 {
		return end, false
	}
	// Those said in one recording are as near as each other.
	var waits []voiceLast
	for _, l := range lasts {
		if l.root != lasts[0].root {
			break
		}
		if l.pending() && l.ask != "" {
			waits = append(waits, l)
		}
	}
	hits := s.voiceHits(ctx, j, waits)
	if len(hits) == 0 && len(waits) == 1 {
		// Said straight after its question in a chat (waVoiceNext).
		if ch, addr, _, ok := s.voiceFromChat(ctx, j.tenant, j.id); ok {
			if id, _, err := s.voiceAskedLast(ctx, []uuid.UUID{j.tenant}, j.user, ch.Name(), addr); err == nil && id == waits[0].id && waits[0].takesWords() && !s.voiceOwnWords(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id)) {
				hits = []voiceHit{{l: waits[0], said: strings.TrimSpace(j.words)}}
			}
		}
	}
	if len(hits) == 0 {
		_, undoes := readVoiceUndo(j.words)
		if q := ""; len(waits) > 0 && !undoes && voiceYesWords.MatchString(strings.TrimSpace(j.words)) {
			for _, l := range waits {
				q = cmp.Or(voiceFirstLine(l.question), q)
			}
			if q != "" {
				end.state, end.line = "answered", "“"+voiceClip(q, 120)+"” needs more than a yes: say the answer, or tap it on its own card."
				return end, true
			}
		}
		return end, false
	}
	end.state = "answered"
	if len(hits) > 1 {
		end.line = "More than one thing waits for an answer, so I can't tell which you mean. Answer each on its own card."
		return end, true
	}
	h := hits[0]
	p, err := s.voicePrincipal(ctx, j)
	if err != nil {
		return end, false
	}
	about := h.l.told()
	if h.l.follow != nil && h.l.follow.Before != "" {
		about = h.l.follow.Before
	}
	if h.no() {
		if _, err := s.voiceCall(ctx, p, s.voiceNothing, h.l.id, "application/json", nil); err != nil {
			end.line = voiceReplyWhy(err)
			return end, true
		}
		end.line = "Not recorded: “" + about + "”. Say it again if some of it was wrong."
		if h.l.follow != nil && h.l.follow.Op != followAgain {
			end.line = "Left as it was: " + about + "."
		}
		return end, true
	}
	body, _ := json.Marshal(map[string]string{"value": h.value, "words": h.said})
	v, err := s.voiceCall(ctx, p, s.voiceAnswer, h.l.id, "application/json", body)
	if err != nil {
		end.line = voiceReplyWhy(err)
		return end, true
	}
	switch {
	case v.State == "unsorted" || v.State == "waiting":
		end.line = "That one still waits on its own card."
		if q := voiceFirstLine(v.Question); q != "" {
			end.line = q + " It waits on its own card."
		}
	case v.State == "ready_to_pay":
		end.line = "Ready to pay: enter your PIN on its own card."
	case v.State == "held":
		end.line = "Made, not sent yet: Send, or Don't send, on its own card."
	case v.Line != "":
		end.line = v.Line
	default:
		end.line = "Done: " + about + "."
	}
	return end, true
}

// voiceReplyWhy is why an answer could not be taken.
func voiceReplyWhy(err error) string {
	var ce *voiceCallError
	if errors.As(err, &ce) && ce.status < 500 && ce.msg != "" {
		return "That answer could not be taken: " + ce.msg + ". Answer it on its own card."
	}
	return "That answer could not be taken just now. Answer it on its own card."
}

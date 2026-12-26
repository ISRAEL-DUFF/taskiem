package api

// What voice's own readers cannot read, read by the model (docs/spec/voice.md
// §48, VT9). It comes last, after every rule: before words are kept as a
// note, or asked about as not understood. The model is told what voice
// can do (voiceActs) and picks one, with its values copied from the words.
// It decides nothing else:
//
//   - each value must be in the words said: a name, a thing, an amount that
//     is not there is dropped, and asked for;
//   - Taskiem makes its own command of them, in words its readers know, and
//     reads it as it reads any other, with the person's rights;
//   - what has not happened (a plan, "if", a no) is never offered as done;
//   - it is shown first: a record waits for the person's Yes, whatever the
//     settings say, a message for Send, a payment for the PIN.
//
// The command is kept with what was said (voiceSaid.AI), so Yes does the one
// shown, and the model is not asked again.

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/ai/voiceread"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/understanding"
)

const (
	// voiceAITimeout is how long a person waits for the model; past it,
	// what was said ends as it does with no model.
	voiceAITimeout = 8 * time.Second
	// voiceAIPerHour bounds one person's words read by the model.
	voiceAIPerHour = 40
	// voiceAIWords is the fewest words it is asked about.
	voiceAIWords = 3
)

// voiceAIRead is what was said read by the model: Taskiem's own command of
// what it picked, "" when it made nothing of the words; asked is false
// when there is none for this business, or these words are not for it.
func (s *Server) voiceAIRead(ctx context.Context, j voiceJob, ch chatChannel, addr, heard string) (command string, asked bool) {
	// What a question was answered with completes what the rules read; only a
	// name said for one misheard starts the reading again.
	if j.answered && !j.asSaid && ctx.Value(voiceNamePickedKey{}) == nil {
		return "", false
	}
	if j.ai != "" || j.aiTried || j.yes || j.found != "" || j.forwarded || j.follow != nil || len(voiceTokens(heard)) < voiceAIWords ||
		ctx.Value(voiceReplyKey{}) != nil || voiceAISecret.MatchString(heard) || voiceNoteLead.MatchString(heard) || voiceGreeting.MatchString(heard) {
		return "", false
	}
	model := s.chatModel()
	if model == nil {
		return "", false
	}
	c, ok := s.voiceChatOf(ctx, j, ch, addr, heard)
	if !ok || !s.modelOnPlan(ctx, c) {
		return "", false
	}
	if limit, used, err := s.aiBudget(ctx, j.tenant); err != nil || limit > 0 && used >= limit {
		return "", false
	}
	if !s.limiter("voice-ai:"+j.tenant.String()+":"+j.user.String(), time.Hour/voiceAIPerHour, voiceAIPerHour).Allow() {
		return "", false
	}
	words := voiceToRead(heard)
	acts := s.voiceActsFor(ctx, c)
	told := make([]voiceread.Act, len(acts))
	for i, a := range acts {
		told[i] = a.told()
	}
	masked := maskForModel(words)
	release, err := s.reserveAI(ctx, j.tenant, "voice", voiceread.Request(masked.Text, told).Estimate(), chatAIReservation)
	if err != nil {
		return "", false
	}
	defer release()
	actx, cancel := context.WithTimeout(ctx, voiceAITimeout)
	res, resp, err := voiceread.Read(actx, model, masked.Text, told)
	cancel()
	cmd, outcome, errText := "", "valid", ""
	switch {
	case errors.Is(err, voiceread.ErrUnusable):
		outcome = "unparseable"
	case err != nil:
		outcome, errText = "error", err.Error()
	case res.ID != "":
		a := acts[slices.IndexFunc(acts, func(a voiceAct) bool { return a.id == res.ID })]
		values := map[string]string{}
		for k, v := range res.Values {
			if v, whole := masked.Unmasked(v); whole {
				values[k] = v
			}
		}
		if cmd = a.command(words, values); cmd == "" {
			outcome = "refused"
		}
	}
	s.recordModelCall(ctx, c, "voice", "voice", model, resp, outcome, errText)
	if err != nil && !errors.Is(err, voiceread.ErrUnusable) && !errors.Is(err, ai.ErrNotConfigured) {
		s.Logger.Warn("voice: asking the model what was said", "err", err)
	}
	return cmd, true
}

// voiceByAI reads words no reader could by the model, and finishes them as
// it reads them; false when there is nothing of the model's to read. What
// it picked that Taskiem then makes nothing of ends as it would have with
// no model, but for a question, which may be over the business's tables.
func (s *Server) voiceByAI(ctx context.Context, j voiceJob, ch chatChannel, addr, heard string) bool {
	next := j
	next.words = heard
	// The names it was taken for (voice_heard.go) are the model's to read
	// by too.
	named := len(j.took) > 0 && !j.picked && !j.yes && (!j.answered || ctx.Value(voiceNamePickedKey{}) != nil)
	if j.ai != "" && !named {
		if j.yes || j.answered {
			return false // shown already: its end is said as any other's
		}
		next.ai, next.took, next.asSaid, next.aiTried = "", nil, true, true
	} else {
		words := heard
		if named {
			words, j.ai = j.ai, ""
		}
		cmd, asked := s.voiceAIRead(ctx, j, ch, addr, words)
		switch {
		case cmd != "":
			next.ai, next.picked = cmd, true
		case asked && looksLikeQuestion(normalizeCommand(heard), heard):
			// Nothing voice can do: a question over the business's own
			// tables, maybe (waAskFallback).
			next.ai, next.took, next.asSaid, next.aiTried = "", nil, true, true
		default:
			return false
		}
	}
	s.voiceReadWords(ctx, next)
	return true
}

// voiceAISecret is what is never sent to the model, whatever is said of it.
var voiceAISecret = regexp.MustCompile(`(?i)\b(?:pins?|p\.i\.n\.?|otps?|pass\s?words?|pass\s?codes?|cvv2?|bvn|nin|(?:secret|security|verification|one[-\s]time)\s+(?:code|number|word))\b`)

// voiceAct is one thing voice can do, as the model may pick it.
type voiceAct struct {
	id string
	// does is the action of the menus it is (chatActions), "" for none.
	does string
	what string
	// say is Taskiem's own command, {value} in its place; a part in [ ] is
	// left out without its values.
	say  string
	vals []voiceActValue
	// only: words that must be said for it, for what is not to be guessed.
	only *regexp.Regexp
}

type voiceActValue struct {
	key, kind, what string // kind: text, who, money, number or a choice of choices
	choices         []string
	eg              string
}

// voiceActChoices are the words that say each choice: one is taken only
// when they were said.
var voiceActChoices = map[string]*regexp.Regexp{
	"cash":           regexp.MustCompile(`(?i)\bcash\b`),
	"transfer":       regexp.MustCompile(`(?i)\b(?:transfer(?:red|s)?|(?:sent|send|enter(?:ed)?|paid)\s+(?:it\s+|am\s+)?(?:in)?to\s+(?:my|our|the)\s+account|bank|alert)\b`),
	"pos":            regexp.MustCompile(`(?i)\b(?:p\.?\s?o\.?\s?s|card)\b`),
	"today":          regexp.MustCompile(`(?i)\b(?:to-?day|this\s+(?:morning|afternoon|evening)|so\s+far|tonight|since\s+morning)\b`),
	"yesterday":      regexp.MustCompile(`(?i)\byesterday\b`),
	"this week":      regexp.MustCompile(`(?i)(?:^|\b(?:this|dis|the|for|whole|all|in|a)\s+)week\b`),
	"this month":     regexp.MustCompile(`(?i)(?:^|\b(?:this|dis|the|for|whole|all|in|a)\s+)month\b`),
	"address":        regexp.MustCompile(`(?i)\b(?:address|lives?|stays?|dey|at|for)\b`),
	"phone number":   regexp.MustCompile(`(?i)\b(?:phone|number|line|contact|call)\b`),
	"account number": regexp.MustCompile(`(?i)\b(?:account|acct|aza)\b`),
	"pidgin":         regexp.MustCompile(`(?i)\bpid?gin\b`),
	"english":        regexp.MustCompile(`(?i)\benglish\b`),
	"yoruba":         regexp.MustCompile(`(?i)\byoruba\b`),
	"hausa":          regexp.MustCompile(`(?i)\bhausa\b`),
	"igbo":           regexp.MustCompile(`(?i)\bi[gb]bo\b`),
}

// told is it as the model is told it.
func (a voiceAct) told() voiceread.Act {
	out := voiceread.Act{ID: a.id, What: a.what}
	eg := map[string]string{}
	for _, v := range a.vals {
		d := v.key + " (" + v.what + ")"
		if len(v.choices) > 0 {
			d = v.key + " (" + strings.Join(v.choices, ", ") + ")"
		}
		out.Values = append(out.Values, d)
		eg[v.key] = v.eg
	}
	if len(a.vals) > 0 {
		out.Eg = a.fill(eg)
	}
	return out
}

var (
	voiceActPart = regexp.MustCompile(`\[([^\]]*)\]`)
	voiceActKey  = regexp.MustCompile(`\{([a-z_]+)\}`)
)

// fill is its command with these values; "" without one it needs.
func (a voiceAct) fill(v map[string]string) string {
	missing := false
	put := func(s string) string {
		return voiceActKey.ReplaceAllStringFunc(s, func(k string) string {
			x := v[k[1:len(k)-1]]
			missing = missing || x == ""
			return x
		})
	}
	out := voiceActPart.ReplaceAllStringFunc(a.say, func(p string) string {
		missing = false
		if p = put(p[1 : len(p)-1]); missing {
			return ""
		}
		return p
	})
	missing = false
	if out = put(out); missing {
		return ""
	}
	return strings.Join(strings.Fields(out), " ")
}

// command is its command with the values the words hold; "" when one it
// needs is not in them, or the words say it has not happened.
func (a voiceAct) command(words string, given map[string]string) string {
	if a.only != nil && !a.only.MatchString(words) || a.notDone(words) {
		return ""
	}
	v := map[string]string{}
	for _, x := range a.vals {
		if got, ok := x.held(words, given[x.key]); ok {
			v[x.key] = got
		}
	}
	return a.fill(v)
}

// notDone reports whether words say of a record that it did not happen, or
// not yet: more than voiceNotDone, which looks at the record's own verb,
// since no reader found one here.
func (a voiceAct) notDone(words string) bool {
	if !voiceAtOnce[a.does] {
		return false
	}
	return voiceNotDone(words, a.does) || iOwe(words) || voiceGaveBack.MatchString(words) || voiceAskedFor.MatchString(words) || voiceNobody.MatchString(words) ||
		voiceSuppose.MatchString(words) || voiceWhenOpen.MatchString(words) || voiceIsQuestion(words) || voiceAINotYet.MatchString(voiceCurly.Replace(words))
}

// voiceAINotYet is a plan, a wish, a near miss or a no of the speaker's
// own, wherever it stands.
var voiceAINotYet = regexp.MustCompile(`(?i)\b(?:(?:i|we)\s+(?:will|shall|go|wan|want\s+to|plan\s+to|hope\s+to|may|might|could|would|should|need\s+to|have\s+to|gonna|am\s+going\s+to|are\s+going\s+to|nearly|almost|no|never|didn't|did\s+not|don't|do\s+not|haven't|have\s+not|couldn't|could\s+not|can't)|(?:i|we)'(?:ll|d)|(?:nearly|almost)\s+\w+)\b`)

// voiceActNobody are words that name no one.
var voiceActNobody = regexp.MustCompile(`(?i)^(?:me|us|i|we|he|she|they|him|her|them|it|you|who|someone|somebody|one|a|an|the|this|that|customers?|everyone|everybody|nobody|my|our|people|person|man|woman|lady|guy|oga|madam)(?:\s+(?:customers?|people|person|man|woman|lady|guy|one))*$`)

// held is a value as the command takes it, when the words hold it.
func (x voiceActValue) held(words, said string) (string, bool) {
	said = strings.Trim(strings.TrimSpace(said), ".,;:!?\"“”")
	if said == "" || strings.ContainsAny(said, "@\n{}[]") {
		return "", false
	}
	switch {
	case len(x.choices) > 0:
		said = strings.ToLower(said)
		re := voiceActChoices[said]
		return said, slices.ContainsFunc(x.choices, func(c string) bool { return strings.EqualFold(c, said) }) && re != nil && re.MatchString(words)
	case x.kind == "page":
		m, ok := readPage("open " + said)
		return said, ok && m.Page != ""
	case x.kind == "money":
		return voiceAIMoney(words, said)
	case x.kind == "number":
		n := strings.ReplaceAll(said, ",", "")
		return n, bareNumber.MatchString(n) && voiceAIHolds(words, n)
	case x.kind == "who":
		if voiceActNobody.MatchString(said) || strings.IndexFunc(said, func(r rune) bool { return r >= '0' && r <= '9' }) >= 0 {
			return "", false
		}
		return noPossessive(said), voiceAIHolds(words, said)
	}
	return said, voiceAIHolds(words, said)
}

// voiceAIMoney is an amount the words say, in naira.
func voiceAIMoney(words, said string) (string, bool) {
	k, ok := parseKobo(strings.ReplaceAll(said, " ", ""))
	if !ok || k <= 0 {
		for _, e := range understanding.Read(said, understanding.Options{}).All(understanding.KindAmount) {
			k, ok = e.Kobo, e.Kobo > 0
		}
	}
	if !ok || k <= 0 {
		return "", false
	}
	for _, e := range understanding.Read(words, understanding.Options{}).All(understanding.KindAmount) {
		if e.Kobo == k {
			return strings.TrimPrefix(naira(k), "₦"), true
		}
	}
	// A bare figure, not read as money by itself ("generator, 3500").
	n := strconv.FormatInt(k/100, 10)
	if k%100 == 0 && k >= 5000 && slices.ContainsFunc(voiceAITokens(words), func(t string) bool { return t == n }) {
		return strings.TrimPrefix(naira(k), "₦"), true
	}
	return "", false
}

// voiceAISmall are the words a value may have that were not said: they name
// nothing.
var voiceAISmall = map[string]bool{"a": true, "an": true, "the": true, "of": true, "to": true, "for": true, "and": true, "in": true, "at": true, "on": true, "my": true, "our": true}

// voiceAIComma is a comma inside a figure.
var voiceAIComma = regexp.MustCompile(`(\d),(\d{3})\b`)

func voiceAITokens(s string) []string {
	for voiceAIComma.MatchString(s) {
		s = voiceAIComma.ReplaceAllString(s, "$1$2")
	}
	return slices.DeleteFunc(voiceTokens(s), func(t string) bool { return t == "s" }) // "Ada's"
}

// voiceAIHolds reports whether each word of a value was said, one said in
// the plural or not. A word that was not is the model's, never taken.
func voiceAIHolds(words, value string) bool {
	have := map[string]bool{}
	for _, t := range voiceAITokens(words) {
		have[t] = true
	}
	named := false
	for _, t := range voiceAITokens(value) {
		if voiceAISmall[t] {
			continue
		}
		if !have[t] && !have[t+"s"] && (len(t) < 4 || !have[strings.TrimSuffix(t, "s")]) {
			return false
		}
		named = true
	}
	return named
}

// voiceActsFor are the things the model is told of: the same for every
// business, or every school, so the provider keeps the list between them
// and it is paid for once. What this person may do is for the command to
// say, as when it is said in full.
func (s *Server) voiceActsFor(ctx context.Context, c *chat) []voiceAct {
	school := s.chatAreas(ctx, c).On(areas.Schools)
	return slices.DeleteFunc(slices.Clone(voiceActs), func(a voiceAct) bool {
		return school && voiceActNotSchool[a.id] || !school && strings.HasPrefix(a.does, "school.")
	})
}

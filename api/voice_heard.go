package api

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What was heard, before it is trusted (VT10, docs/spec/voice.md §49): a
// name the speech service wrote as it sounds ("BC paid me 2,000") is taken
// for the business's own that sounds the same (Bisi), and shown before
// anything is recorded; and an amount or a name the service was not sure
// of waits for a tap. The names are compared here, after the words come
// back: a customer's or a student's is never sent (D16).

const (
	// voiceAsHeard is the answer that the name is as it was heard, and
	// none of the business's own.
	voiceAsHeard = "as_heard"
	// voiceNamePick starts an answer that says which name it is.
	voiceNamePick = "name:"
)

// voiceAsHeardKey marks words to be read as they were heard.
type voiceAsHeardKey struct{}

// voiceUnsureKey is what is still not sure once a question is answered: the
// words that were not, less those the answer settled, with those of a
// spoken answer that are not ([]string).
type voiceUnsureKey struct{}

// voiceNamePickedKey marks words in which the person said which name one
// heard is.
type voiceNamePickedKey struct{}

// voiceTook is a name taken for one of the business's own.
type voiceTook struct {
	Heard string `json:"heard"`
	As    string `json:"as"`
	// at is where it stands in the words.
	at int
}

const (
	// vhWord is a word of a name, vhName one to three of them.
	vhWord = `[\p{L}\p{M}][\p{L}\p{M}'’-]*(?:\.\p{L})*\.?`
	vhName = `(` + vhWord + `(?:\s+` + vhWord + `){0,2}?)`
	vhMany = `(?:\d[\d,.]*|a|one|two|three|four|five|six|seven|eight|nine|ten|half)`
	vhStop = `(?:[,.?!;]|\s*$|\s+(?:for|at|to|from|on|in|cash|transfer|by|each|and|today|yesterday|tomorrow|this|left|remain\w*|spoil\w*|spoilt|missing|damaged?|expired?|stolen|lost|broken?|bad|don|is|are|was|were|has|have|do|dey|we|i|naira|\d))`
)

// vhPeople are where a sentence names a person, vhThings where it names
// a thing sold or stocked. Who owes, or bought on credit (vhCredit), is
// not here: "BC owes me 5,000" asks who that is already, with the names
// that sound like it as its taps, and Someone new.
var vhPeople = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^\W*` + vhName + `\s+(?:(?:has|have|had|don|don['’]?t|didn['’]?t|never|no|just|also|already|still|now)\s+)*(?:paid|pay|pays|sent|transferred|brought|bought|buy|collected|carry|carried|took|returned|balanced|settled|wants?|needs?|ordered|came|is\s+coming|didn't)\b`),
	regexp.MustCompile(`(?i)\b(?:remind|invoice|bill|refund|tell|ask|call|message|text|book|give|pay|assign)\s+` + vhName + `(?:\s+(?:to|for|about|that|an?|the|on|with|back|her|his|their|say|make|of|₦?\d)|\s*[,.?!]|\s*$)`),
	regexp.MustCompile(`(?i)\b(?:send|give|make)\s+` + vhName + `\s+(?:an?|the|his|her|their)\s+(?:\p{L}+\s+)?(?:invoice|bill|receipt|statement|reminder|message|quote)\b`),
	regexp.MustCompile(`(?i)\b(?:from|to|(?:invoice|bill|receipt|booking|order|statement|bonus)\s+(?:for|of|to))\s+` + vhName + `(?:\s+(?:cash|transfer|on|at|by|for|as|and|today|yesterday|tomorrow|this|her|his|₦?\d)|\s*[,.?!]|\s*$)`),
	regexp.MustCompile(`(?i)\b` + vhName + `['’]s\s+(?:order|booking|appointment|invoice|receipt|phone|number|account|address|delivery|debt|balance|payment|shift|task|fees|school)`),
	regexp.MustCompile(`(?i)\bhow\s+much\s+(?:(?:is|does|did|has|will)\s+)?` + vhName + `\s+(?:dey\s+|still\s+|is\s+|they\s+)*(?:ow(?:e|es|ing)|sold|sell|paid|pay|collected)\b`),
	regexp.MustCompile(`(?i)^\W*(?:has|have|did|is|was|will|where\s+is|where's|who\s+is)\s+` + vhName + `(?:\s+(?:paid|pay|come|coming|cleared|clear|owing|at|in|here|free|still|finished|collected|delivered)\b|\s*[?.!]|\s*$)`),
}

var vhCredit = regexp.MustCompile(`(?i)\bcredit\s+(?:to|for)\s+$`)

var vhThings = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b` + vhMany + `\s+(?:\p{L}+\s+of\s+|(?:bags?|cartons?|packs?|tins?|cans?|bottles?|crates?|sachets?|rolls?|pieces?|dozens?|mudus?|dericas?|kilos?|kg|cups?|plates?|baskets?|tubers?)\s+)?` + vhName + vhStop),
	regexp.MustCompile(`(?i)\b(?:price\s+of|how\s+many|how\s+much\s+(?:is|for)|cost\s+of|out\s+of|restock|hide|unhide)\s+(?:an?\s+|the\s+)?(?:\p{L}+\s+of\s+)?` + vhName + vhStop),
	regexp.MustCompile(`(?i)^\W*` + vhName + `\s+(?:(?:is|are|don|has|have|just)\s+)*(?:finish\w*|out\s+of\s+stock|spoil\w*|remain\w*|low|sold\s+out|now\s+₦?\d)`),
}

// vhUnit is what a thing is counted in ("5 derika of beans"), vhUnits the
// ones everyone says, taken as they are.
var (
	vhUnit  = regexp.MustCompile(`(?i)\b` + vhMany + `\s+(\p{L}{3,})\s+of\s+\p{L}`)
	vhUnits = regexp.MustCompile(`(?i)^(?:bag|carton|pack|packet|tin|can|bottle|crate|sachet|roll|piece|dozen|mudu|derica|kilo|kg|gram|lit(?:re|er)|cup|plate|basket|tuber|box|boxe|case|keg|gallon|yard|metre|meter|pair|set|bundle|bunch|wrap|cube|tray|paint|congo|rubber|truck|trip|lot|kind|type|day|week|month|year|hour|thousand|hundred|million)s?$`)
)

// vhNoName are words that are no one's name, though a sentence puts them
// where one goes.
var vhNoName = regexp.MustCompile(`(?i)^(?:me|us|i|we|he|she|they|him|her|them|it|you|who|what|when|how|all|some|any|every\w*|some\w*|any\w*|nobody|no|not|an?|the|this|that|these|those|my|our|your|his|their|customers?|staff|parents?|people|person|man|woman|naira|cash|transfer|bank|money|change|today|yesterday|tomorrow|more|less|and|or|for|to|of|from|by|on|in|at)$`)

// vhLead are words before a name that a pattern takes with it ("Send
// Bisi's invoice", "please Bisi paid").
var vhLead = regexp.MustCompile(`(?i)^(?:send|show|mark|cancel|move|share|print|open|find|check|see|void|accept|approve|abeg|please|so|ok|okay|yes|then|also|mr|mrs|miss|madam|oga|alhaji|alhaja|chief|sister|brother|aunty|uncle)\s+`)

// voiceSpot is a name as heard: where it is in the words, and whether it
// is a person's, a thing's or what a thing is counted in.
type voiceSpot struct {
	from, to    int
	thing, unit bool
}

// voiceSpots are the names the words say, in the order said.
func voiceSpots(words string) []voiceSpot {
	var out []voiceSpot
	find := func(res []*regexp.Regexp, thing bool) {
		for _, re := range res {
			for _, m := range re.FindAllStringSubmatchIndex(words, -1) {
				from, to := m[2], m[3]
				for l := vhLead.FindString(words[from:to]); l != ""; l = vhLead.FindString(words[from:to]) {
					from += len(l)
				}
				// A full stop ends the sentence, not the name ("B.C." aside).
				if said := words[from:to]; strings.HasSuffix(said, ".") && strings.Count(said, ".") == 1 {
					to--
				}
				if !thing && vhCredit.MatchString(words[:from]) || slices.ContainsFunc(strings.Fields(words[from:to]), vhNoName.MatchString) ||
					slices.ContainsFunc(out, func(x voiceSpot) bool { return from < x.to && x.from < to }) {
					continue
				}
				out = append(out, voiceSpot{from: from, to: to, thing: thing})
			}
		}
	}
	for _, m := range vhUnit.FindAllStringSubmatchIndex(words, -1) {
		if !vhUnits.MatchString(words[m[2]:m[3]]) {
			out = append(out, voiceSpot{from: m[2], to: m[3], unit: true})
		}
	}
	find(vhThings, true)
	find(vhPeople, false)
	slices.SortFunc(out, func(a, b voiceSpot) int { return a.from - b.from })
	return out
}

// voiceSounding are the names of known a name as heard is taken for: none
// when it is one of theirs as it stands, else those that sound like it,
// the closest first, three at most.
func voiceSounding(heard string, known []understanding.Known) []string {
	said := voiceTokens(heard)
	one := func(w string) string { return strings.TrimSuffix(w, "s") }
	for _, k := range known {
		for _, w := range voiceTokens(k.Name) {
			if len([]rune(w)) > 1 && slices.ContainsFunc(said, func(x string) bool { return one(x) == one(w) }) {
				return nil // theirs, or part of theirs: found as it is typed
			}
		}
	}
	type near struct {
		name  string
		apart float64
	}
	var all []near
	for _, k := range known {
		names := append([]string{k.Name}, k.Nicknames...)
		best := near{apart: 9}
		for _, n := range names {
			// A first name heard is compared with first names, a whole one
			// with whole ones.
			if d, ok := voice.SoundApart(heard, n); ok && d < best.apart {
				best = near{n, d}
			}
		}
		if best.name != "" && !slices.ContainsFunc(all, func(x near) bool { return strings.EqualFold(x.name, best.name) }) {
			all = append(all, best)
		}
	}
	slices.SortStableFunc(all, func(a, b near) int {
		switch {
		case a.apart < b.apart:
			return -1
		case a.apart > b.apart:
			return 1
		}
		return 0
	})
	var out []string
	for _, n := range all[:min(len(all), 3)] {
		out = append(out, voiceTitle(n.name))
	}
	return out
}

// voiceOwnNames are the business's names the person may be told: people,
// and the things it sells or stocks.
func (s *Server) voiceOwnNames(ctx context.Context, c *chat) (people, things []understanding.Known) {
	kinds := []string{knownCustomer}
	if c.p.Can(PermMemberManage) {
		kinds = append(kinds, knownStaff)
	}
	if c.p.Can(PermOrders) {
		kinds = append(kinds, knownRider)
	}
	things = s.businessKnown(ctx, c, []string{knownProduct, knownItem})
	if s.mayReadStock(ctx, c) {
		kinds = append(kinds, knownSupplier)
	}
	people = s.businessKnown(ctx, c, kinds)
	if s.Orders != nil && (c.p.Can(PermOrders) || c.p.Can(PermStorefrontManage)) {
		// Who the open orders and the bookings to come are for, in the
		// customer book or not.
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			for _, n := range []namedSaid{{Do: namedReady}, {Do: namedCancel, Of: namedOf{Booking: true}}} {
				all, err := s.namedAllTx(ctx, tx, c, n, time.Now())
				if err != nil {
					return err
				}
				for _, x := range all {
					if name := strings.TrimSpace(x.o.Customer.Name); name != "" {
						people = append(people, understanding.Known{ID: name, Kind: knownCustomer, Name: name, Nicknames: knownFirstName(name)})
					}
				}
			}
			return nil
		}); err != nil {
			s.Logger.Warn("voice: reading the names on orders", "err", err)
		}
	}
	on := s.chatAreas(ctx, c)
	if a, ok := chatActionByID("school.balance"); ok && on.On(areas.Schools) && s.mayAct(c, on, a) {
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			list, err := s.schoolStudents(ctx, tx, c.tenant.ID)
			for _, st := range list {
				people = append(people, understanding.Known{ID: st.Name, Kind: "student", Name: st.Name, Nicknames: knownFirstName(st.Name)})
			}
			return err
		}); err != nil {
			s.Logger.Warn("voice: reading the school's names", "err", err)
		}
	}
	return people, things
}

// voiceOwnUnits are what the business counts its things in.
func (s *Server) voiceOwnUnits(ctx context.Context, c *chat) []understanding.Known {
	w := s.everydayWorldOf(ctx, c)
	if w.items == nil {
		return nil
	}
	var out []understanding.Known
	for _, it := range w.items() {
		if u := strings.TrimSpace(it.Unit); u != "" && !slices.ContainsFunc(out, func(k understanding.Known) bool { return strings.EqualFold(k.Name, u) }) {
			out = append(out, understanding.Known{ID: u, Name: u})
		}
	}
	return out
}

// voiceMisheard takes the names in what was heard for the business's own
// that sound like them. The job comes back with what it is read as
// instead (voiceJob.ai, as the model's reading is: shown first, a Yes does
// it); or, when a name may be more than one, done, and end asks which.
func (s *Server) voiceMisheard(ctx context.Context, j voiceJob) (out voiceJob, end voiceEnd, done bool) {
	// One name picked, the others are still looked at.
	picked := ctx.Value(voiceNamePickedKey{}) != nil
	if j.ai != "" || j.asSaid || j.follow != nil || !picked && (j.by != uuid.Nil || j.answered) || j.yes || j.forwarded || voiceNoteLead.MatchString(j.words) {
		return j, end, false
	}
	as, took, which := s.voiceNamesIn(ctx, j)
	switch {
	case len(which) > 1:
		q := voiceQuestion{ask: "name", text: "I heard “" + took[len(took)-1].Heard + "”. Who or what is that?"}
		for _, n := range which {
			q.choices = append(q.choices, VoiceChoice{Label: n, Value: voiceNamePick + n})
		}
		q.choices = append(q.choices, voiceNo(took[len(took)-1].Heard))
		return j, voiceEnd{words: j.words, state: "unsorted", reason: "More than one name sounds like it", q: q}, true
	case len(took) > 0:
		j.ai, j.took = as, took
	}
	return j, end, false
}

// voiceNamePicked is the words with the name that was asked about put in:
// a tap's, or one said or typed.
func (s *Server) voiceNamePicked(ctx context.Context, j voiceJob, value, words string) (string, error) {
	name := strings.TrimSpace(strings.TrimPrefix(value, voiceNamePick))
	if name == "" {
		name = strings.Trim(strings.TrimSpace(words), ".,!?")
	}
	_, took, which := s.voiceNamesIn(ctx, j)
	if len(which) == 0 {
		return "", fmt.Errorf("%w: this can no longer be answered this way: change the words instead", errConflict)
	}
	last := took[len(took)-1]
	if value == "" {
		var ok bool
		if name, ok = voiceNameSaid(name, last.Heard, which); !ok {
			return "", fmt.Errorf("%w: tap one of the names, or say the name", errBadRequest)
		}
	}
	if name == "" {
		return "", fmt.Errorf("%w: tap one of the names, or say the name", errBadRequest)
	}
	return j.words[:last.at] + name + j.words[last.at+len(last.Heard):], nil
}

var (
	vhItIs = regexp.MustCompile(`(?i)^(?:(?:no|yes|yeah|oh|ah|um|uh|sorry|i\s+(?:mean|meant|said)|it\s+is|it's|it\s+was|that\s+is|that's|na|is|the|one|called|name\s+is|his|her|their|for)[\s,.]+)+`)
	// vhNotAName are answers that name no one.
	vhNotAName = regexp.MustCompile(`(?i)\b(?:neither|none|nothing|no|not|nobody|both|either|what|which|who|yes|yeah|okay|ok|don'?t|know|cancel|stop|skip|forget|leave)\b|\d`)
)

// voiceNameSaid is the name in an answer to "Who or what is that?": one of
// those that sound like it, said with other words round it ("it is Fanta")
// or misheard again, or another name. False for an answer with none.
func voiceNameSaid(said, heard string, which []string) (string, bool) {
	name := strings.TrimSpace(vhItIs.ReplaceAllString(strings.TrimSpace(said)+" ", ""))
	name = strings.Trim(name, " .,!?")
	for _, n := range which {
		if strings.EqualFold(n, name) {
			return n, true
		}
	}
	if name == "" || vhNotAName.MatchString(name) || len(strings.Fields(name)) > 3 {
		return "", false
	}
	if strings.EqualFold(name, heard) {
		return "", false // the same again: which, is still not known
	}
	best, at := "", 9.0
	for _, n := range which {
		if d, ok := voice.SoundApart(name, n); ok && d < at {
			best, at = n, d
		}
	}
	return cmp.Or(best, name), true
}

// voiceNamesIn is what the words say with each mis-heard name put right,
// and the names taken. which: the last of took may be any of these, and
// is left as heard.
func (s *Server) voiceNamesIn(ctx context.Context, j voiceJob) (as string, took []voiceTook, which []string) {
	if len(voiceSpots(j.words)) == 0 {
		return j.words, nil, nil
	}
	c, ok := s.voiceChatOf(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id), j.words)
	if !ok {
		return j.words, nil, nil
	}
	return s.voiceNamesOf(ctx, c, j.words)
}

// voiceNamesOf is voiceNamesIn for the person of a chat.
func (s *Server) voiceNamesOf(ctx context.Context, c *chat, words string) (as string, took []voiceTook, which []string) {
	spots := voiceSpots(words)
	if len(spots) == 0 {
		return words, nil, nil
	}
	people, things := s.voiceOwnNames(ctx, c)
	all := append(slices.Clone(people), things...)
	var b strings.Builder
	at := 0
	for _, sp := range spots {
		heard := words[sp.from:sp.to]
		if sp.unit {
			if units := voiceSounding(heard, s.voiceOwnUnits(ctx, c)); len(units) == 1 {
				b.WriteString(words[at:sp.from])
				b.WriteString(strings.ToLower(units[0]))
				at = sp.to
				took = append(took, voiceTook{heard, strings.ToLower(units[0]), sp.from})
			}
			continue
		}
		if voiceSounding(heard, all) == nil {
			continue // theirs already, or like none of theirs
		}
		of := people
		if sp.thing {
			of = things
		}
		names := voiceSounding(heard, of)
		if len(names) == 0 {
			continue
		}
		if len(names) > 1 {
			return words, append(took, voiceTook{Heard: heard, at: sp.from}), names
		}
		b.WriteString(words[at:sp.from])
		b.WriteString(names[0])
		at = sp.to
		took = append(took, voiceTook{heard, names[0], sp.from})
	}
	b.WriteString(words[at:])
	return b.String(), took, nil
}

// chatHeard is a voice note's words as the chat reads them, with what to
// say under its answer: a name taken for one that sounds like it, a figure
// or a name the speech service was not sure of. The chat asks for a yes
// before it records either way. command is "" when what is said is all
// there is to say.
func (s *Server) chatHeard(ctx context.Context, c *chat, words string, unsure []string) (command, say string) {
	var lines []string
	// Said in Yoruba, Hausa or Igbo, where it is on (voice_tongues.go): in
	// Taskiem's own words, which are said back.
	as, read, stop := s.chatTongue(ctx, c, words)
	if stop {
		return "", read
	}
	if read != "" {
		lines, words = append(lines, read), as
	}
	if got, took, which := s.voiceNamesOf(ctx, c, words); len(which) == 0 && len(took) > 0 {
		as = got
		for _, t := range took {
			lines = append(lines, c.t("voice.took", "heard", whatsapp.SafeText(t.Heard), "name", whatsapp.SafeText(t.As)))
		}
	}
	if w := voiceUnsureOf(words, unsure, voiceReading{}); w != "" {
		lines = append(lines, c.t("voice.unsure", "word", whatsapp.SafeText(pii.Redact(w))))
	}
	return as, strings.Join(lines, "\n")
}

func voiceNo(heard string) VoiceChoice {
	return VoiceChoice{Label: "No, " + heard, Value: voiceAsHeard}
}

// voiceWhyTold are the reasons to check a record that its question does not
// show by itself.
var voiceWhyTold = regexp.MustCompile(`^((?:I did not follow|Not sure I heard|Not sure what was|It is kept|How many was not said|Heard as another country's money).*?): check it`)

// voiceWhySay puts why it is to be checked before what is asked: the apps
// show the question, and a reason only where there is none.
func voiceWhySay(e *voiceEnd) {
	if e.state != "waiting" && e.state != "held" || e.q.text == "" {
		return
	}
	if m := voiceWhyTold.FindStringSubmatch(e.reason); m != nil && !strings.Contains(e.q.text, m[1]) {
		e.q.text = m[1] + ". " + e.q.text
	}
}

// voiceTookSay is what a command took the names it heard for, said with
// what it came to, and its way back.
func voiceTookSay(e *voiceEnd, took []voiceTook) {
	if len(took) == 0 {
		return
	}
	var each []string
	for _, t := range took {
		each = append(each, "“"+t.Heard+"” for "+t.As)
	}
	say := "I took " + strings.Join(each, " and ") + "."
	no := voiceNo(took[0].Heard)
	if len(took) > 1 {
		no.Label = "No, as I said it"
	}
	switch e.state {
	case "answered":
		e.line = say + "\n" + e.line
	case "waiting", "unsorted", "held", "ready_to_pay":
		if e.state != "unsorted" {
			e.reason = say + " Check it is right"
		}
		if e.q.ask == "" || e.q.ask == "again" {
			return
		}
		e.q.text = say + " " + e.q.text
		if e.state == "waiting" || e.state == "unsorted" {
			i := slices.IndexFunc(e.q.choices, func(c VoiceChoice) bool { return c.Value == voiceContinue })
			if i < 0 {
				i = len(e.q.choices)
			}
			e.q.choices = slices.Insert(e.q.choices, i, no)
		}
	}
}

// voiceNumberWord is a number said in words.
var voiceNumberWord = regexp.MustCompile(`(?i)^(?:zero|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|(?:thir|four|fif|six|seven|eigh|nine)teen|(?:twen|thir|for|four|fif|six|seven|eigh|nine)ty(?:-\w+)?|hundred|thousand|million|k|half|double|triple|dozen)$`)

// voiceUnsureFirst is why something is held, with the word that was not
// heard for sure before it.
func voiceUnsureFirst(heard string, unsure []string, rd voiceReading, why string) string {
	if w := voiceUnsureOf(heard, unsure, rd); w != "" {
		return "Not sure I heard “" + w + "” right: check it. " + why
	}
	return why
}

// voiceUnsureOf is the word the speech service was not sure of that
// matters to a record: a number, or a name in it; "" for none.
func voiceUnsureOf(heard string, unsure []string, rd voiceReading) string {
	if len(unsure) == 0 {
		return ""
	}
	var values []string
	if rd.ok {
		for _, v := range rd.er.Values {
			values = append(values, voiceTokens(v)...)
		}
	}
	first := voiceTokens(heard)
	for _, u := range unsure {
		w := strings.TrimFunc(u, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		t := voiceTokens(w)
		if len(t) == 0 || vhNoName.MatchString(w) {
			continue
		}
		name := unicode.IsUpper([]rune(w)[0]) && len(first) > 0 && t[0] != first[0]
		if strings.ContainsFunc(w, unicode.IsDigit) || voiceNumberWord.MatchString(w) || name || slices.ContainsFunc(t, func(x string) bool { return slices.Contains(values, x) }) {
			return w
		}
	}
	return ""
}

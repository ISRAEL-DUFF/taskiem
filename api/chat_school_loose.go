package api

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/schools"
)

// What is said in a school in no shape of its own ("Chika Okafor, she has
// two children here and not one kobo, send her a reminder"), read by its
// parts (docs/spec/voice.md §47): the students, parents and classes the
// school knows, found wherever they are in the sentence, and what is asked
// of them. Only for words said, and only after every shape: it guesses, so
// a payment read this way waits for a tap, a reminder for Send as ever, and
// the rest are answers. What is promised, planned or not seen is none.

// schoolWorld is the school's record a sentence is read against.
type schoolWorld struct {
	classes  []schools.Class
	students []schools.Student
	families []schools.Family
	// shop: the business is also a shop, so the words must say it is the
	// school's.
	shop bool
}

// schoolParts is a sentence with what it names found in it.
type schoolParts struct {
	low string
	// kids are the students it is of, whether named or by a parent; who is
	// how they were said, payer the parent named.
	kids   []schools.Student
	who    string
	payer  string
	parent bool
	// two: it names students of two names, elsewhere: none of that name is
	// in the class said.
	two, elsewhere bool
	in             []schools.Class
	// also is another class said with the first: one is answered at a time.
	also    string
	amounts []int64
	// strangeClass is a class said that the school does not have, strange a
	// child or family it does not know: what is asked is of them, never of
	// the whole school.
	strangeClass, strange string
}

var (
	slToken  = regexp.MustCompile(`[\p{L}\d]+(?:/[\p{L}\d]+)*(?:['’][\p{L}]+)?`)
	slTitle  = regexp.MustCompile(`(?i)^(?:mr|mrs|miss|ms|mummy|mama|mum|mom|mother|daddy|dad|papa|baba|father|iya|madam|chief|dr|alhaji|alhaja|pastor|aunty|auntie|uncle|oga|engr|barr|barrister|prof|parents?)$`)
	slParent = regexp.MustCompile(`(?i)^(?:mum|mummy|mama|mom|mother|dad|daddy|papa|father|parents?|guardian|family|people|aunty?|uncle)$`)
	// slClassWord is a class as schools call them, with its number or before
	// it.
	slClassWord = regexp.MustCompile(`(?i)^(?:jss?|sss?|primary|pry|basic|nursery|kg|grade|year)(\d{0,2})$`)
	slClassLike = regexp.MustCompile(`(?i)^(?:jss?|sss?|primary|pry|basic|nursery|kg|grade|year)\s*\d{1,2}\b`)
	slIsHe      = regexp.MustCompile(`(?i)^(?:is|has|can|did)$`)
	slClassNo   = regexp.MustCompile(`^\d{1,2}[A-Fa-f]?$`)
	slArm       = regexp.MustCompile(`^[A-F]$`)
	// slSelf is a reminder to the one speaking, which is no parent's.
	slSelf   = regexp.MustCompile(`\bremind\s+(?:me|us|myself)\s+(?:to|that|about|of|for|on|by|at|tomorrow|today|every|in)\b|\blet\s+me\s+forget\b`)
	slDays   = regexp.MustCompile(`(?i)^(?:(?:mon|tues|wednes|thurs|fri|satur|sun)day|january|february|march|april|may|june|july|august|september|october|november|december)$`)
	slAmount = regexp.MustCompile(`(?i)` + swAmt)

	slFees    = regexp.MustCompile(`\b(?:fees?|tuition|school\s+money|term\s+money)\b`)
	slKids    = regexp.MustCompile(`\b(?:students?|pupils?|child(?:ren)?|kids?|pikins?|learners?)\b`)
	slParents = regexp.MustCompile(`\b(?:parents?|guardians?|families|mothers?|fathers?|mummies|daddies|mamas?\s+and\s+papas?|mamas|papas)\b`)
	slExam    = regexp.MustCompile(`\b(?:exams?|examinations?|papers?|clearance|invigilators?|hall|tests?|ca)\b`)
	slSchool  = regexp.MustCompile(`\b(?:school|class|term|bursar)\b`)

	slOwe    = regexp.MustCompile(`\b(?:ow(?:e|es|ing|ed)|debt(?:s|ors?)?|outstanding|unpaid|behind|(?:hold|holding|with)\s+(?:(?:our|the|school'?s?)\s+)+(?:money|fees?)|(?:with|have|has|get|their|any)\s+(?:an?\s+)?balances?|arrears|not\s+(?:one|a)\s+(?:single\s+)?(?:kobo|naira)|pending|hanging|(?:fees?|money|something|anything|balance)\s+(?:left\s+)?to\s+pay|(?:still|yet)\s+to\s+pay|who\s+(?:should\s+i|i\s+should|to|do\s+i|i\s+go|make\s+i)\s+(?:ask|meet|chase|disturb|hold)|(?:not|never|no|nobody|n't|nt|yet\s+to|hasn't|haven't|didn't)\s+(?:(?:yet|even|been|still|fully|don|one|a|kobo|has|have)\s+)*(?:pay|paid|complete[d]?|clear(?:ed)?|settled?|enter(?:ed)?|bring|brought))\b`)
	slRemind = regexp.MustCompile(`\b(?:remind(?:er|ers)?|remainders?|nudge|chase|disturb|follow\s+up|ping|warn)\b`)
	slWrite  = regexp.MustCompile(`\b(?:message|messages|text|sms|whatsapp|tell|inform|notify|alert\s+(?:the|them|dem|all|every\w*|parents?|those|mr|mrs|\w+['’]s)|write|send|let\s+(?:\S+\s+){1,8}(?:know|hear)|make\s+(?:\S+\s+){1,9}(?:know|sabi|hear)|announce(?:ment)?|notice\s+to|get\s+across\s+to|reach\s+out|circular|broadcast)\b`)
	// slMe is what is told to the one speaking: "tell me who owes".
	slMe = regexp.MustCompile(`\b(?:tell|send|give|text|message|let|write|inform|make)\s+(?:me|us|i|we)\b(?:\s+know)?`)
	// slGroup is those who owe, told of together: "everybody wey never pay,
	// send dem message".
	slGroup = regexp.MustCompile(`\b(?:everybody|everyone|whoever|anybody|anyone|those|people|them|dem|all|ones|debtors)\b`)
	// slTell is a message to them, not a list of them.
	slTell = regexp.MustCompile(`\b(?:(?:send|text|message|write|tell|warn|give|inform|alert)\s+(?:to\s+)?(?:them|dem|everybody|everyone|all|those|people|whoever|anybody|the)|messages?|text|sms|reminders?|let\s+(?:\S+\s+){1,8}(?:know|hear))\b`)
	// slFar is a reminder not for now, or not for all of them.
	slFar = regexp.MustCompile(`\b(?:except|apart\s+from|but\s+not|besides|every\s+(?:day|week|month|morning|(?:mon|tues|wednes|thurs|fri|satur|sun)day)|daily|weekly)\b|` +
		`\b(?:remind|send|text|message|chase|nudge|tell|warn)\b(?:\s+[^\s,;.]+){1,8}?\s+(?:tomorrow|later|next\s+\w+|on\s+(?:mon|tues|wednes|thurs|fri|satur|sun)day)(?:\s+(?:morning|afternoon|evening|night|by|at|around|before|in|the|am|pm|noon|\d\S*))*(?:\s+\w+)?\s*(?:$|[,;.])|` +
		`^(?:\W*(?:please|abeg|um|so)\W+)*(?:tomorrow|later|next\s+\w+|on\s+(?:mon|tues|wednes|thurs|fri|satur|sun)day)\W+(?:\S+\s+){0,3}(?:remind|send|text|message|chase|nudge|tell|warn)\b`)
	// slSit is who may sit, with no exam said, or who is cleared.
	slSit     = regexp.MustCompile(`\buncleared\b|\bcleared\s+(?:students?|ones|children|people|list)\b|\b(?:is|has|been|don|be)\s+(?:(?:she|he|they|been)\s+)*clear(?:ed)?\b|\ballowed\s+to\s+(?:write|sit|enter)\b|\bwho\s+(?:\S+\s+){1,3}(?:write|sit)\b|\b(?:everybody|everyone|those|who|which|people|students?|names?|list)\b.*\b(?:cleared|clearance)\b`)
	slBreak   = regexp.MustCompile(`[,;.!?]\s+|\s+(?:and|but)\s+`)
	slCame    = regexp.MustCompile(`\b(?:paid|brought|bring|gave|sent|transferred|deposited|dropped|drop|received|collected|came\s+with|submitted|got|gotten|swiped|don\s+pay|land(?:ed)?|enter(?:ed)?\s+(?:our|the|my|school))\b`)
	slNever   = regexp.MustCompile(`\b(?:nothing\s+(?:has|have|don|enter|drop|show)|promise[ds]?|(?:haven't|not|never|no)\s+(?:yet\s+)?(?:see|seen|receive[d]?|drop(?:ped)?|enter(?:ed)?|reach(?:ed)?|come|collect(?:ed)?)|return(?:ed)?\s+(?:it|the)|bounced?|reversed|fake)\b`)
	slListed  = regexp.MustCompile(`\b(?:names?|list|show|register)\b`)
	slNotThat = regexp.MustCompile(`\bnot\s+the\s+\S+(?:\s+\S+){0,3}?\s+one\b`)
	slDone    = regexp.MustCompile(`\b(?:don'?t|do\s+not|no\s+need\s+to|stop|never|(?:i|we)\s+(?:don|have|already|just)|(?:i|we)'ve|already|he|she|they)\s+(?:(?:already|just|even|keep|dey)\s+)*(?:remind(?:ed|ing)?|send|sent|disturb|chase|chased|nudge|text(?:ed)?|message[d]?|told|tell|warn(?:ed)?)\b|\breminded\b`)
	slNotSeen = regexp.MustCompile(`\b(?:promise[ds]?|will|'ll|gonna|going\s+to|wants?\s+(?:to\s+)?(?:pay|bring|send|transfer|drop|settle|give|come)|plan(?:s|ning)?|should|suppose[d]?|if|when|once|unless|until|tomorrow|next|thinking|ask(?:s|ed|ing)?|begg?(?:ing|ed)?|agreed?|claims?|said\s+(?:he|she|they|that)|says?\s+(?:he|she|they)|nothing\s+(?:has|have|don|enter|drop|show)|never|not|haven't|hasn't|didn't|refund|return(?:ed)?|discount|owes?|go\s+(?:pay|bring|send|transfer|drop|settle))\b`)
	slSpent   = regexp.MustCompile(`\b(?:bought|buy|buying|purchase[d]?|spent|spend|prize|gift|award|pocket\s+money|gave\s+(?:him|her|them|am|dem)|salary|salaries|wages?|advance|diesel|fuel|chalk|repair(?:ed|s)?|supplier|vendor|plumber|carpenter|electrician|we\s+paid|i\s+paid|we\s+gave|i\s+gave|pay\s+(?:the|our))\b`)
	slPaid    = regexp.MustCompile(`\b(?:paid|pays?|paying|payment|brought|brings?|bringing|gave|give[ns]?|sent|sends?|transfer(?:red)?|deposit(?:ed)?|dropped|drop|receive[d]?|collect(?:ed)?|settled?|came\s+with|come\s+with|cash|pos|alert|entered|credited|submitted|record|got|gotten|swiped?|cleared\s+(?:everything|all|his|her|the))\b`)
	slLeft    = regexp.MustCompile(`(?:remain(?:s|ing)?|left|balance|out\s+of|owes?|owing|bill\s+(?:is|of))\W+(?:\w+\W+){0,2}$`)
	slFixed   = regexp.MustCompile(`\b(?:sorry|i\s+mean|no\s+o?|wait|correction|actually)\b`)
	slHows    = map[string]*regexp.Regexp{
		"cash":     regexp.MustCompile(`\b(?:cash|physical\s+money|(?:in|for|by)\s+(?:my\s+)?hand)\b`),
		"transfer": regexp.MustCompile(`\b(?:transfer(?:red)?|alert|bank|mobile\s+app|wire[d]?|(?:sent|send|paid|pay)\s+(?:it\s+|am\s+)?(?:in)?to\s+(?:the\s+|our\s+)?(?:school\s+)?account|enter(?:ed)?\s+(?:into\s+)?(?:the\s+|our\s+|my\s+)?(?:school\s+)?account)\b`),
		"pos":      regexp.MustCompile(`\b(?:pos|p\.o\.s|card|atm|swiped?)\b`),
	}

	slAsks    = regexp.MustCompile(`\b(?:how|what|what's|which|who|who's|whose|wetin|where|is|are|has|have|did|does|do|can|may|should|fit|any|anybody|anyone|check|show|see|tell\s+me|give\s+me|list|names?|find|confirm|know|whether|if|abi|or\s+not|yes\s+or\s+no|open|read|call|get|bring\s+(?:out|up)|pull|print|need|want|let\s+me|status|count|number|total)\b`)
	slClear   = regexp.MustCompile(`\b(?:(?:un)?clear(?:ed|ance)?|allow(?:ed|ing)?|give\s+.{1,40}\bpapers?|(?:hold|turn|keep|send)\s+(?:him|her|them|am|dem)\s+(?:back|out|away|home)|let|fit|can|may|sit|write|enter|eligible|qualif(?:y|ied)|okay|ok|good\s+to\s+go|free|permit(?:ted)?|cards?|admit(?:ted)?|stop(?:ped)?|yes\s+or\s+no|pass|hold|block(?:ed)?|(?:hold|holding|held|turn|turning|keep|keeping|send|sending)\s+(?:back|out|away|home)|barr?(?:ed)?)\b`)
	slNot     = regexp.MustCompile(`\b(?:not|uncleared|never|no|shouldn't|should\s+not|can't|cannot|isn't|aren't|haven't|hasn't|won't|yet\s+to|stop(?:ped)?|(?:hold|holding|held|turn|turning|keep|keeping|send|sending)\s+(?:back|out|away|home)|barr?(?:ed)?)\b`)
	slBal     = regexp.MustCompile(`\b(?:ow(?:e|es|ing|ed)|balance|remain(?:s|ing|der)?|left|outstanding|debt|paid|pay|payment|cleared|settled|up\s+to\s+date|fees?|complete[d]?|account|money|finish(?:ed)?|(?:dropped|brought|sent|given)\s+(?:us\s+)?(?:any|some)(?:thing)?)\b`)
	slBalAsk  = regexp.MustCompile(`(?:^|[,.;]\s*|\b(?:and|so|abeg|please|um|uh)\s+)(?:is|are|has|have|did|does|do|how|what|where|wetin|can)\b|\bow(?:es?|ing)\b|\b(?:how\s+much|how\s+far|what's|what\s+is|wetin|check|show|see|tell\s+me|confirm|find\s+out|whether|abi|or\s+not|status|balance|up\s+to\s+date|outstanding|remain(?:s|ing)?|need|want\s+to\s+know|let\s+me\s+know)\b|\?`)
	slToday   = regexp.MustCompile(`\b(?:today|today's|todays|so\s+far|this\s+morning|this\s+afternoon|(?:from|since)\s+morning|closing)\b`)
	slIn      = regexp.MustCompile(`\b(?:fees?|collect(?:ed|ions?)?|school\s+money|payments?|parents)\b`)
	slSum     = regexp.MustCompile(`\b(?:how\s+much|total|what|wetin|figure|sum|collections?|give\s+me|show|tell\s+me|any(?:body|one)?|who|which|altogether)\b`)
	slOwesAsk = regexp.MustCompile(`\b(?:who|which|list|show|names?|anybody|anyone|any|how\s+many|how\s+much|ones|those|see|give\s+me|check|everybody|everyone|debtors|people|tell\s+me|what)\b`)
	slCount   = regexp.MustCompile(`\b(?:how\s+many|population|number|total|count|strength|only\s+(?:one|two|three|\d+)|more\s+than|two\s+or\s+three|size|head\s*count|number\s+(?:in|of|for))\b`)
	slHowMany = regexp.MustCompile(`\bhow\s+many\s+(?:students?|pupils?|child(?:ren)?|kids?|pikins?|learners?)\s+(?:do\s+)?(?:we|dey|are|is)\b`)
	slNames   = regexp.MustCompile(`\b(?:names?|list|who|show|see|register|which|everybody|everyone|call|read\s+out|print)\b`)
	slBody    = regexp.MustCompile(`\b(?:people|persons?|population|strength|roll|enrol(?:ment|led)?|class\s+list|names|heads?|head\s*count|number|who)\b`)
	slElse    = regexp.MustCompile(`\b(?:late|noisy|sick|came|come|results?|scores?|passed|failed|performed|admission|bought)\b`)

	slAbsent = regexp.MustCompile(`\b(?:absent|attendance|(?:mark|tick|put|record)\b.*\bpresent|present\s+(?:today|for|in\s+(?:school|class))|(?:is|are|dey|she's|he's|they're)\s+present|(?:didn't|did\s+not|did\s+n't|no|never|not)\s+(?:come|came|show(?:\s+up)?|resume|in|around|dey)\b.*\b(?:school|today|class|register))\b`)
	slSaying = regexp.MustCompile(`\b(?:that|say|saying|about|there's|there\s+is|there\s+will|to\s+(?:come|wear|bring|pick|attend)|we|tomorrow|resum\w+|meeting|pta|holiday|clos(?:e|es|ing|ed)|mid-?term|sports|visiting|day|time|should|must|excursion|trip)\b`)
)

// schoolPartsOf finds the students, parents, classes and sums a sentence
// names.
func schoolPartsOf(text string, w schoolWorld) schoolParts {
	text = schoolTrim(schoolClassSaid(voiceCurly.Replace(text)))
	p := schoolParts{low: strings.ToLower(text)}
	at := slToken.FindAllStringIndex(text, -1)
	tok := make([]string, len(at))
	bare := make([]string, len(at))
	for i, x := range at {
		tok[i] = text[x[0]:x[1]]
		bare[i] = strings.TrimSuffix(strings.TrimSuffix(tok[i], "'s"), "'")
	}
	used := make([]bool, len(tok))
	free := func(i, n int) bool { return !slices.Contains(used[i:i+n], true) }
	take := func(i, n int) {
		for k := i; k < i+n; k++ {
			used[k] = true
		}
	}
	near := func(i, n int) string { return strings.Join(bare[i:i+n], " ") }
	// Classes first, the longest: "JSS 2 A" before "JSS 2". One said not to
	// be meant ("not the JSS 1 one") is left out.
	for n := 4; n >= 1; n-- {
		for i := 0; i+n <= len(tok); i++ {
			if !free(i, n) || len(schoolKey(near(i, n))) < 3 {
				continue
			}
			found := findClasses(w.classes, near(i, n))
			if len(found) == 0 {
				continue
			}
			take(i, n)
			if i > 0 && strings.EqualFold(tok[i-1], "not") || i > 1 && strings.EqualFold(tok[i-2], "not") {
				continue
			}
			switch {
			case p.in == nil:
				p.in = found
			case slFixed.MatchString(p.low):
				p.in = found // "JSS 1, no sorry, JSS 2"
			case !slices.ContainsFunc(found, func(c schools.Class) bool {
				return slices.ContainsFunc(p.in, func(x schools.Class) bool { return x.ID == c.ID })
			}):
				p.also = near(i, n)
			}
		}
	}
	upper := func(i, n int) bool {
		for k := i; k < i+n; k++ {
			if r := []rune(tok[k])[0]; strings.ToLower(string(r)) == string(r) {
				return false
			}
		}
		return true
	}
	var named, byParent []schools.Student
	add := func(to *[]schools.Student, found []schools.Student) {
		if *to == nil {
			*to = found
			return
		}
		if both := schoolBoth(*to, found); len(both) > 0 {
			*to = both
		} else {
			p.two = true
		}
	}
	mention := func(i, n int) bool {
		said := near(i, n)
		if i > 0 && strings.EqualFold(tok[i-1], "not") && upper(i, n) {
			// "Ike paid 5k, not Tolu": known, and not meant.
			return slices.ContainsFunc(w.students, func(st schools.Student) bool {
				return st.Name != schools.Erased && nameMatch(said, st.Name) > 0
			})
		}
		if n == 1 {
			for _, st := range w.students {
				if strings.EqualFold(st.AdmissionNumber, said) {
					// A tap's answer: this one, whoever else is named.
					named, byParent, p.in, p.two, p.who = []schools.Student{st}, nil, nil, false, st.AdmissionNumber
					return true
				}
			}
			if !upper(i, 1) || slDays.MatchString(said) || len([]rune(said)) < 3 {
				return false
			}
		}
		var kids []schools.Student
		for _, st := range w.students {
			if st.Name == schools.Erased {
				continue
			}
			switch m := nameMatch(said, st.Name); {
			case m == 2, m == 1 && n > 1 && upper(i, n):
				kids = append(kids, st)
			case n == 1 && slices.Contains(strings.Fields(schoolFold(st.Name)), schoolFold(said)):
				kids = append(kids, st)
			}
		}
		family := n == 1 && i+1 < len(tok) && (strings.EqualFold(tok[i+1], "family") || strings.EqualFold(tok[i+1], "parents"))
		title := i > 0 && slTitle.MatchString(tok[i-1])
		if (title || family) && len(kids) > 0 && n == 1 && slices.ContainsFunc(kids, func(st schools.Student) bool { return lastWord(st.Name) == schoolFold(said) }) {
			kids = nil // "Mrs Okafor", "the Okafor family": the parent, not a child
		}
		if len(kids) > 0 {
			add(&named, kids)
			if p.who == "" {
				p.who = said
			}
			if title || i+n < len(tok) && slParent.MatchString(tok[i+n]) {
				p.parent = true
			}
			return true
		}
		// A parent, by their whole name, a title and a surname, or the
		// family's name ("the Okafors").
		sur, plural := schoolFold(said), false
		if n == 1 && !title {
			sur, plural = strings.CutSuffix(sur, "s")
			if family {
				sur, plural = schoolFold(said), true
			}
		}
		in := map[uuid.UUID]bool{}
		for _, f := range w.families {
			for _, g := range f.Guardians {
				if g.Name == schools.Erased {
					continue
				}
				if n > 1 && nameMatch(said, g.Name) == 2 || n == 1 && (title || plural) && lastWord(g.Name) == sur ||
					n == 1 && !plural && slices.Contains(strings.Fields(schoolFold(g.Name)), schoolFold(said)) {
					for _, st := range f.Students {
						in[st.ID] = true
					}
				}
			}
		}
		for _, st := range w.students {
			if in[st.ID] || n == 1 && (title || plural) && lastWord(st.Name) == sur {
				kids = append(kids, st)
			}
		}
		if len(kids) == 0 {
			return false
		}
		add(&byParent, kids)
		p.parent, p.payer = true, said
		if title && i > 0 {
			p.payer = tok[i-1] + " " + said
		}
		return true
	}
	for n := 4; n >= 1; n-- {
		for i := 0; i+n <= len(tok); i++ {
			if free(i, n) && mention(i, n) {
				take(i, n)
			}
		}
	}
	// What stands where a class or a name does, and is none of the school's.
	for i := range tok {
		switch m := slClassWord.FindStringSubmatch(tok[i]); {
		case used[i]:
		case m != nil && (m[1] != "" || i+1 < len(tok) && slClassNo.MatchString(tok[i+1])):
			n := 1
			if m[1] == "" {
				n++
			}
			if i+n < len(tok) && slArm.MatchString(tok[i+n]) {
				n++
			}
			if p.strangeClass == "" && (i == 0 || !strings.EqualFold(tok[i-1], "not")) {
				p.strangeClass = near(i, n)
			}
			take(i, n)
		case upper(i, 1) && len([]rune(bare[i])) > 2 && !slDays.MatchString(bare[i]) && !slTitle.MatchString(bare[i]) && !slNotName[strings.ToLower(bare[i])]:
			of := tok[i] != bare[i] || i == 1 && slIsHe.MatchString(tok[0]) || i+1 < len(tok) && slParent.MatchString(tok[i+1])
			if after := i > 0 && used[i-1] && named != nil; after && tok[i-1] == bare[i-1] {
				// "Tolu Bello", where Tolu is an Okafor: maybe someone else.
				if p.who != "" && strings.HasSuffix(p.who, bare[i-1]) {
					p.elsewhere, p.who = true, p.who+" "+bare[i]
				}
				continue
			}
			if titled := i > 0 && slTitle.MatchString(tok[i-1]); p.strange == "" && (of && i > 0 || titled) {
				p.strange = bare[i]
				if titled {
					p.strange = tok[i-1] + " " + bare[i]
				}
			}
		}
	}
	p.kids = named
	switch {
	case named == nil:
		p.kids = byParent
		if p.who == "" {
			p.who = p.payer
		}
	case byParent != nil:
		if both := schoolBoth(named, byParent); len(both) > 0 {
			p.kids = both
		}
	}
	if len(p.kids) > 0 && len(p.in) > 0 {
		mine := slices.DeleteFunc(slices.Clone(p.kids), func(st schools.Student) bool {
			return !slices.ContainsFunc(p.in, func(c schools.Class) bool { return c.ID == st.ClassID })
		})
		if len(mine) > 0 {
			p.kids = mine
		} else {
			p.elsewhere = true
		}
	}
	for _, x := range slAmount.FindAllStringIndex(text, -1) {
		k, ok := schoolAmount(text[x[0]:x[1]])
		if !ok || k < 100_00 || slLeft.MatchString(p.low[:min(x[0], len(p.low))]) {
			continue
		}
		if len(p.amounts) > 0 && p.amounts[len(p.amounts)-1] == k {
			continue
		}
		p.amounts = append(p.amounts, k)
	}
	if len(p.amounts) > 1 && slFixed.MatchString(p.low) {
		p.amounts = p.amounts[len(p.amounts)-1:] // "forty, no sorry, forty five"
	}
	return p
}

func schoolBoth(a, b []schools.Student) []schools.Student {
	return slices.DeleteFunc(slices.Clone(a), func(st schools.Student) bool {
		return !slices.ContainsFunc(b, func(x schools.Student) bool { return x.ID == st.ID })
	})
}

// cue: the sentence is the school's by its words, not only a name in it.
func (p schoolParts) cue() bool {
	return len(p.in) > 0 || slFees.MatchString(p.low) || slKids.MatchString(p.low) || slParents.MatchString(p.low) || slExam.MatchString(p.low) || slSchool.MatchString(p.low)
}

// clause is the part of the sentence the sum is in, when it says there
// that it was paid; else the whole.
func (p schoolParts) clause() string {
	l := slNotThat.ReplaceAllString(p.low, " ")
	from := 0
	for _, x := range append(slBreak.FindAllStringIndex(l, -1), []int{len(l), len(l)}) {
		if part := l[from:x[0]]; ssNumber.MatchString(part) && slAmount.MatchString(part) && slCame.MatchString(part) {
			return part
		}
		from = x[1]
	}
	return l
}

// notSeen: the money has not come in: promised, planned, or only said to
// be sent.
func (p schoolParts) notSeen() bool {
	return slNotSeen.MatchString(p.clause()) || slNever.MatchString(p.low)
}

// clauseDone: its own part of the sentence says it was paid.
func (p schoolParts) clauseDone() bool {
	return slCame.MatchString(p.clause()) && !p.notSeen()
}

// notice: something to be told to a class's parents, which is no reminder
// of fees.
func (p schoolParts) notice() bool {
	return (slWrite.MatchString(p.low) || slRemind.MatchString(p.low)) && len(p.kids) == 0 && slParents.MatchString(p.low) &&
		!slFees.MatchString(p.low) && !slOwe.MatchString(p.low) && slSaying.MatchString(p.low) && !slDone.MatchString(p.low)
}

// shared: one sum said to be paid for more than one child, with no word of
// how much is for each.
func (p schoolParts) shared() bool {
	return p.two && len(p.amounts) > 0 && slPaid.MatchString(p.low) && slCame.MatchString(p.clause()) && !p.notSeen() && !slOurs.MatchString(p.low)
}

// classes: something of two classes at once ("remind JSS 1 and JSS 2"), with
// no child named.
func (p schoolParts) classes() bool {
	return p.also != "" && len(p.kids) == 0
}

// register: a student marked absent or present.
func (p schoolParts) register() bool {
	return len(p.kids) > 0 && len(p.amounts) == 0 && slAbsent.MatchString(p.low) && !slFees.MatchString(p.low)
}

// schoolLoose reads a sentence by its parts; false when they do not make
// one thing asked for.
func schoolLoose(text string, w schoolWorld) (schoolSaid, schoolFound, bool) {
	var no schoolFound
	p := schoolPartsOf(text, w)
	l := p.low
	if w.shop && !p.cue() || p.notice() || p.register() || slSelf.MatchString(l) || p.classes() {
		return schoolSaid{}, no, false
	}
	f := schoolFound{students: p.kids, elsewhere: p.elsewhere}
	if len(p.kids) == 0 {
		f.classes = p.in
	}
	whole := len(p.in) == 0 && len(p.kids) == 0
	name := p.who
	// A class or a child the school does not have: said so, never taken for
	// the whole of it.
	missed := whole && p.strangeClass+p.strange != ""
	if missed {
		whole = false
	}
	if len(p.kids) == 1 && !p.elsewhere {
		name = schoolStudentName(p.kids[0].Name, p.kids[0].AdmissionNumber)
	}
	is := func(do string) schoolSaid { return schoolSaid{Do: do, Name: name, Cue: true, Loose: true} }
	class := ""
	if len(p.in) > 0 {
		class = classesLabel(p.in)
	} else if missed {
		class = p.strangeClass
	}
	mark := strings.Contains(text, "?")
	asked := slAsks.MatchString(l) || mark
	seen := p.notSeen()
	fees := slFees.MatchString(l) || slOwe.MatchString(l)
	told := slMe.ReplaceAllString(l, " ")
	reminds := slRemind.MatchString(told) || fees && slWrite.MatchString(told) && (slParents.MatchString(l) || p.parent && len(p.kids) > 0 || slTell.MatchString(told) && slOwe.MatchString(l) && slGroup.MatchString(l) && !slListed.MatchString(l))
	switch {
	case len(p.amounts) > 0:
		// Money: one sum, of one family, come in already.
		if len(p.amounts) != 1 || len(p.kids) == 0 || p.two || reminds || !slPaid.MatchString(l) || slSpent.MatchString(l) || seen || voiceIsQuestion(text) ||
			!p.clauseDone() && voiceNotDone(text, "school.pay") {
			return schoolSaid{}, no, false
		}
		sd := is("cash")
		if len(p.kids) == 1 && !p.elsewhere {
			// So that it finds the same one again once a question of it is
			// answered.
			sd.Name = p.kids[0].AdmissionNumber
		}
		sd.AmountKobo = p.amounts[0]
		for how, re := range slHows {
			if re.MatchString(l) {
				if sd.How != "" {
					sd.How = "" // two ways said: asked
					break
				}
				sd.How = how
			}
		}
		if p.payer != "" {
			sd.For, sd.Name, f.payer = sd.Name, p.payer, p.payer
		}
		return sd, f, true
	case reminds && !slDone.MatchString(l) && !slFar.MatchString(l) && !p.two:
		if len(p.kids) == 0 && !slParents.MatchString(l) && !slOwe.MatchString(l) && len(p.in) == 0 {
			return schoolSaid{}, no, false // of whom?
		}
		sd := is("remind")
		if missed {
			sd.Name = cmp.Or(p.strangeClass, p.strange)
		} else if len(p.kids) == 0 {
			sd.Name, sd.Whole, f.whole = class, whole, whole
		} else {
			f.family = p.payer != "" && len(p.kids) > 1
			if f.family {
				sd.Name = p.payer
			}
		}
		return sd, f, true
	case (slExam.MatchString(l) || slSit.MatchString(l)) && slClear.MatchString(l) && (asked || slBalAsk.MatchString(l) || slSit.MatchString(l)) && !p.two && (!slFees.MatchString(l) || slExam.MatchString(l) || len(p.kids) == 0) && !strings.Contains(l, "exam fee") && !strings.Contains(l, "exam money"):
		sd := is("clear")
		if missed && class == "" {
			sd.Name = p.strange
			return sd, f, true
		}
		if len(p.kids) == 0 {
			if !slOwesAsk.MatchString(l) && !slSit.MatchString(l) && !strings.Contains(l, "clearance") {
				return schoolSaid{}, no, false
			}
			sd.Name, sd.Class, sd.Whole, f.whole = "", class, whole, whole
			sd.Show = "not"
			if strings.Contains(l, "clear") && !slNot.MatchString(l) {
				sd.Show = "cleared"
			}
		}
		return sd, f, true
	case whole && slToday.MatchString(l) && slIn.MatchString(l) && slSum.MatchString(l) && !slOwe.MatchString(l) && !seen && !slSpent.MatchString(l):
		sd := is("today")
		sd.Name = ""
		return sd, f, true
	case len(p.kids) > 0 && !p.two && slBal.MatchString(l) && (mark || slBalAsk.MatchString(l)) && !slElse.MatchString(l):
		return is("balance"), f, true
	case missed && class == "":
		return schoolSaid{}, no, false
	case len(p.kids) == 0 && slOwe.MatchString(l) && slOwesAsk.MatchString(l) && p.cue() && !reminds:
		sd := is("owes")
		sd.Name, sd.Class, f.whole = "", class, whole
		return sd, f, true
	case len(p.kids) == 0 && (slCount.MatchString(l) || slNames.MatchString(l) && asked) && (slKids.MatchString(l) || slBody.MatchString(l) && (len(p.in) > 0 || slSchool.MatchString(l) || !w.shop && slCount.MatchString(l))) &&
		!slFees.MatchString(l) && !slOwe.MatchString(l) && (!slExam.MatchString(l) || slHowMany.MatchString(l)) && !slPaid.MatchString(told) && !slElse.MatchString(l):
		sd := is("students")
		sd.Name, sd.Class, sd.Whole, f.whole = "", class, whole, whole
		if slNames.MatchString(l) && !slCount.MatchString(l) {
			sd.Show = "names"
		}
		return sd, f, true
	}
	return schoolSaid{}, no, false
}

// schoolNameLike reports whether what stands where a student's name goes
// could be one: words around it ("how much is remaining on Tolu") are not.
func schoolNameLike(s string) bool {
	w := strings.Fields(strings.ToLower(s))
	if len(w) == 0 || len(w) > 4 || strings.ContainsAny(s, ",;:") {
		return false
	}
	return !slices.ContainsFunc(w, func(x string) bool {
		return slNotName[strings.Trim(x, ".'")] || strings.ContainsAny(x[:1], "0123456789")
	})
}

var slNotName = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`how much many is are was the and of on that this in for today now me my we i you he she they it so what who which wetin
		not no never one ones has have had did does do can could will would today's closing total money fees fee school class any all from with to at by if or but
		show list give tell check remaining left balance student students parent parents his her their them there here please abeg um uh`) {
		m[w] = true
	}
	return m
}()

// notYours: a sum said of a student or a parent of the school, which is no
// expense of the school's however it is read ("Ngozi Obi say she go pay
// 50k"): a promise, or fees not made out.
func (p schoolParts) notYours() bool {
	return len(p.kids) > 0 && len(p.amounts) > 0 && !slOurs.MatchString(p.low)
}

// slOurs is money the school itself gave out.
var slOurs = regexp.MustCompile(`\b(?:(?:i|we)\s+(?:(?:have|just|don|also)\s+)*(?:paid|gave|spent|bought|buy|pay|refund(?:ed)?|return(?:ed)?)|spent|bought|refund(?:ed)?)\b`)

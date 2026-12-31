package api

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The rest of what is said in a school (docs/spec/voice.md §47, VT8),
// read beside the shapes of chat_school_words.go:
//
//   - reminders to every parent who owes, or a class's: "remind parents
//     that owe fees", "remind JSS 2 parents";
//   - who is in a class: "how many students are in JSS 2", "show me
//     students in JSS 1";
//   - clearance: "is Ike Okafor cleared for exams", "who is not cleared in
//     JSS 2". Clearing one who still owes is done on its page;
//   - a student said with their class ("Ada Obi in JSS 2 paid 20k"), or by
//     a parent ("Tolu's mother brought 50k"), so that two of one name are
//     told apart, or asked about;
//   - what is not kept here, said so: a daily register, and a notice to a
//     whole class's parents.
//
// Said aloud, a sentence is also tried without the words around it, as
// the office's are (chat_office_loose.go).

const (
	ssKids    = `(?:students?|pupils?|children|kids|learners?)`
	ssParents = `(?:parents?|guardians?|families|mothers|fathers|mummies|mums|daddies|dads)`
	ssFees    = `(?:(?:their|the|his|her|this\s+term'?s?|outstanding|school)\s+)*(?:fees?|money|balance|tuition)`
	ssOwe     = `(?:(?:who|that|wey|whose|which|dey|still|are|is|have|has|child(?:ren)?|kids?|to|yet)\s+)*(?:owe|owes|owing|owed|(?:not|never|no|haven't|hasn't|yet\s+to|didn't)\s+(?:yet\s+)?(?:pay|paid|cleared?)|pay(?:ing)?|unpaid)(?:\s+(?:us|me|yet))?(?:\s+(?:for\s+)?` + ssFees + `)?(?:\s+(?:yet|at\s+all))?`
	ssExam    = `(?:(?:the|their|his|her|this|first|second|third|term'?s?|coming)\s+)*(?:exam(?:s|ination|inations)?|tests?|papers?|gate)`
	ssNow     = `(?:\s+(?:today|now|this\s+(?:term|morning|afternoon)|at\s+(?:all|the\s+moment)|so\s+far))?`
)

var (
	// ssParentsOf are the ways whole groups of parents are said: all of
	// them, of a class, of a child.
	ssParentsOf = regexp.MustCompile(`(?i)^(?:(?:all|every|the|of|our|my|those|any)\s+)*(` + ssParents + `|debtors|` + ssKids + `|everybody|everyone|people|those|all)(?:\s+(?:of|in|for|from|inside)\s+(?:(?:all|the)\s+)*(.+?))?(\s+` + ssOwe + `)?$`)
	ssOfParents = regexp.MustCompile(`(?i)^(?:(?:all|every|the|of|our|my)\s+)*(.+?)(?:'s|’s|s'|s’)?\s+(` + ssParents + `|debtors|` + ssKids + `|mother|mum|mummy|mama|mom|father|dad|daddy|papa)(\s+` + ssOwe + `)?$`)
	ssAllFees   = regexp.MustCompile(`(?i)\s+(?:about|for|of|on|to\s+pay|to\s+clear|to\s+settle|make\s+dem\s+pay|say\s+make\s+dem\s+pay)(?:\s+(?:up|` + ssFees + `))*$`)
	ssRemind    = regexp.MustCompile(`(?i)^(?:(?:can|could)\s+you\s+|help\s+(?:me\s+)?|i\s+(?:want|need)\s+(?:you\s+)?to\s+|make\s+you\s+|let(?:'s|\s+us)\s+)?(?:remind|nudge|chase|(?:send|give|drop)\s+(?:(?:a|the|one|some|fees?|school|out|payment)\s+)*(?:reminders?|remainders?)\s+(?:(?:out|message)\s+)*(?:to|for|give))\s+(.+)$`)
	ssRemindTo  = regexp.MustCompile(`(?i)^(?:(?:can|could)\s+you\s+|i\s+want\s+to\s+)?(?:send|give)\s+(.+?)\s+(?:(?:a|the|one|their|fees?|school|payment|small)\s+)*(?:reminders?|remainders?)(?:\s+(?:message|again))?(?:\s+(?:about|for|on)\s+` + ssFees + `)?$`)

	ssCount = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:how\s+many|(?:what(?:'s|\s+is)\s+)?the\s+(?:total\s+)?(?:number|population)\s+of|number\s+of)\s+` + ssKids + `(?:\s+(?:are|is|do|does|we|you|there|dey|get|have|has|now|currently|registered|enrolled|altogether|in\s+all|total))*(?:\s+(?:in|for|inside|of)\s+(.+?))?(?:\s+(?:have|get|has))?(?:\s+(?:altogether|in\s+(?:all|total)))?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^how\s+many\s+` + ssKids + `\s+(?:does|do|dey|get)\s+(.+?)\s+(?:have|get)` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:how\s+many|how\s+many\s+people)\s+(?:(?:are|dey|is|there)\s+)*(?:(?:in|inside|for)\s+)?(.+?)` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(.+?)\s+(?:get|has|have)\s+how\s+many\s+` + ssKids + `$`),
	}
	ssShow = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:(?:can|let|i\s+(?:want|wan)(?:\s+to)?)\s+(?:you\s+|me\s+)?)?(?:show|list|see|give|open|bring|check|pull\s+(?:up|out)|call\s+out)?\s*(?:me\s+|out\s+)?(?:(?:all|the|every|names?|full|list|of|everybody|everyone)\s+)*(?:` + ssKids + `|everybody|everyone)(?:\s+(?:who|wey|that)?\s*(?:are|is|dey)?)?\s+(?:in|of|for|inside|from)\s+(.+)$`),
		regexp.MustCompile(`(?i)^(?:show|list|see|give|open|bring|check|pull\s+(?:up|out))\s+(?:me\s+|out\s+)?(?:(?:the|all)\s+)*(.+?)\s+(?:` + ssKids + `|class\s+list|list|register)$`),
		regexp.MustCompile(`(?i)^(?:who(?:\s+all|\s+and\s+who|\s+are)?|which\s+` + ssKids + `|what\s+` + ssKids + `)\s+(?:(?:are|is|dey|we|have|get|do|all)\s+)*(?:in|for|inside)\s+(.+?)` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:who\s+are|which\s+be)\s+(?:the\s+)?(.+?)\s+` + ssKids + `$`),
	}

	ssClearOne = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:is|has|have|was|did)\s+(.+?)\s+(?:(?:been|be|already|now|even|fully)\s+)*(?:cleared?|allowed|free|eligible|qualified)(?:\s+(?:for|to|the|write|sit|do|take|enter|in|by|bursar)|\s+` + ssExam + `)*(?:\s+or\s+not)?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:can|may|will|should|could|make)\s+(.+?)\s+(?:(?:be|allowed|to|still|able)\s+)*(?:write|sit|take|do|enter|start|join)(?:\s+(?:for|in))?\s+` + ssExam + `(?:\s+or\s+not)?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(.+?)\s+(?:fit|can|go\s+fit|dey\s+allowed\s+to)\s+(?:write|sit|take|do|enter)(?:\s+for)?\s+` + ssExam + `(?:\s+(?:so|abi|or\s+not))?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(.+?)\s+(?:don|has\s+been|have\s+been|is|dey)\s+(?:clear|cleared)(?:\s+(?:for|to|write|sit)|\s+` + ssExam + `)*(?:\s+(?:so|abi|or\s+not))?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:(?:what(?:'s|\s+is)|check|show|see|confirm|how\s+(?:is|about))\s+(?:me\s+)?)?(?:the\s+)?(.+?)(?:'s|’s|s')\s+(?:exam\s+|fees?\s+)?clearance(?:\s+status)?$`),
		regexp.MustCompile(`(?i)^(?:(?:what(?:'s|\s+is)|check|show|see|confirm)\s+(?:me\s+)?)?(?:the\s+)?(?:exam\s+|fees?\s+)?clearance(?:\s+(?:status|list))?\s+(?:for|of)\s+(.+)$`),
		regexp.MustCompile(`(?i)^(?:check|confirm|find\s+out|tell\s+me)\s+(?:if|whether)\s+(.+?)\s+(?:is|has\s+been|don|can|fit|may|dey)\s+(?:cleared?|allowed|write|sit)\b.*$`),
	}
	ssClearWho = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:(?:show|give|tell|list)\s+(?:me\s+)?)?(?:(?:all|the|everyone|everybody|those)\s+)*(who(?:\s+all|\s+and\s+who)?|which|what|how\s+many)?\s*(?:of\s+(?:the|our)\s+)?(?:(.+?)\s+)??(?:` + ssKids + `\s+)?(?:(?:who|that|wey|are|is|have|has|been|dey|don|be|still|and|never|not|no|yet|to|aren't|isn't|haven't|hasn't)\s+)*(?:cleared?|allowed)(?:\s+yet)?(?:\s+(?:for|to|the|write|sit|take)|\s+` + ssExam + `)*(?:\s+(?:in|for|from|inside|of)\s+(.+?))?(?:\s+(?:yet|or\s+not))?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(who(?:\s+all|\s+and\s+who)?|which|how\s+many)\s*(?:(.+?)\s+)??(?:` + ssKids + `\s+)?(?:(?:can|can't|cannot|can\s+not|may|fit|no|not|go|will|won't|should|shouldn't|must|be|allowed|to)\s+)+(?:write|sit|take|enter|do)(?:\s+for)?\s+` + ssExam + `(?:\s+(?:in|for|from|inside)\s+(.+?))?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:(?:show|open|give|see|check)\s+(?:me\s+)?)?(?:the\s+)?(?:exam\s+)?clearance(?:\s+list)?(?:\s+(?:in|for|of)\s+(?:the\s+)?(?:whole\s+)?school)?()()()$`),
	}
	ssNot = regexp.MustCompile(`(?i)\b(?:not|no|never|aren't|isn't|haven't|hasn't|can't|cannot|won't|shouldn't|yet\s+to)\b`)
	// ssClearDo is clearing someone, which is done on its page.
	ssClearDo = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:clear|allow|permit)\s+(.+?)(\s+(?:for|to\s+(?:write|sit|take|enter)(?:\s+for)?)\s+` + ssExam + `)?$`),
		regexp.MustCompile(`(?i)^(?:let|make)\s+(.+?)(\s+(?:write|sit|take|enter)(?:\s+for)?\s+` + ssExam + `)$`),
		regexp.MustCompile(`(?i)^give\s+(.+?)(\s+(?:an?\s+)?(?:exam\s+)?clearance)$`),
	}

	ssOwes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:(?:show|give|tell|list|see)\s+(?:me\s+)?)?(?:(?:all|the|list|of|every|names?)\s+)*(?:who(?:\s+all|\s+and\s+who|\s+else)?|which|what|how\s+many|everyone|everybody|those|any(?:one|body)?)?\s*(?:(` + ssKids + `|` + ssParents + `|people|person)\s+)?(?:(?:in|from|for|of|inside)\s+(.+?)\s+)?(` + ssOwe + `)(?:\s+(?:in|from|for|of|inside)\s+(.+?))?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:(?:show|give|see)\s+(?:me\s+)?)?(?:the\s+)?()(.+?)\s+(?:fees?\s+)?(debtors)()$`),
		regexp.MustCompile(`(?i)^how\s+much\s+(?:is|are|does|do|dey)?\s*()(.+?)\s+((?:still\s+)?(?:owe|owes|owing)(?:\s+us)?(?:\s+(?:in\s+)?` + ssFees + `)?)()(?:\s+(?:altogether|in\s+(?:all|total)))?` + ssNow + `$`),
	}

	ssBal = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:has|have|did|is)\s+(.+?)\s+(?:(?:even|finally|fully|already|done|finish(?:ed)?)\s+)*(?:paid|pay|paying|cleared|settled|owing|owe|completed?)(?:\s+(?:anything|something|us|all|any|up|complete|finish))?(?:\s+(?:of\s+)?` + ssFees + `)?(?:\s+(?:or\s+not|yet|at\s+all))*` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:how\s+much|what)\s+(?:(?:is|remain(?:s|ing)?|left|balance|be)\s+)+(?:for|on|with|by)\s+(.+?)(?:\s+(?:to\s+pay|to\s+balance|own))?(?:\s+(?:on|for|in)\s+` + ssFees + `)?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:how\s+much|what|wetin)\s+(?:(?:is|be|does|do|dey|amount)\s+)*(.+?)\s+(?:(?:dey|still|now|is|really|get|has|have)\s+)*(?:owe|owes|owing|left(?:\s+to\s+pay)?|remain(?:ing)?|to\s+pay|to\s+balance)(?:\s+(?:us|the\s+school))?(?:\s+(?:in\s+|for\s+)?` + ssFees + `)?(?:\s+(?:like\s+this|altogether|in\s+(?:all|total)))?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(.+?)\s+(?:(?:dey|still|don)\s+)*(?:owe|owes|owing|pay|paid)\s+(?:how\s+much|reach\s+where)(?:\s+` + ssFees + `)?` + ssNow + `$`),
		regexp.MustCompile(`(?i)^(?:(?:check|show|see|tell|give|open|pull\s+up)\s+(?:me\s+)?)?(?:the\s+)?(.+?)(?:'s|’s|s')?\s+(?:school\s+)?(?:fees?\s+)?(?:balance|fees?|account|debt|outstanding|statement)(?:\s+(?:status|now|like\s+this))?$`),
		regexp.MustCompile(`(?i)^(?:how\s+far|what\s+about|how\s+about|any\s+news)\s+(?:with\s+|on\s+)?(.+?)(?:'s|’s|s')?\s+` + ssFees + `$`),
		regexp.MustCompile(`(?i)^(.+?)\s+(?:don|has|have)\s+(?:(?:pay|paid|clear|cleared|settle|finish)\s*)+(?:` + ssFees + `)?\s*(?:so|abi|or\s+not|sef|abi\s+never|abi\s+e\s+never)$`),
	}

	ssToday = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:how\s+much|what|wetin)\s+(?:(?:school|fees?|money|total|cash|in|we|did|have|has|don|is|was|dey|the|of|amount)\s+)*(?:collect(?:ed)?|receive[d]?|c[oa]me(?:\s+in)?|enter(?:ed)?|gather(?:ed)?|paid|pay|made?|got|get|realise[d]?|bring|brought)(?:\s+(?:in|so\s+far|from|for|as|parents|school|fees?|we|us|dem|them))*\s+(?:today|this\s+(?:morning|afternoon)|so\s+far(?:\s+today)?)(?:\s+(?:for|in|from)\s+(?:school\s+)?(?:fees?|parents))?$`),
		regexp.MustCompile(`(?i)^(?:(?:show|give|tell|what(?:'s|\s+is|\s+are)|see)\s+(?:me\s+)?)?(?:the\s+)?(?:total\s+)?(?:(?:today'?s|todays|today’s|this\s+morning'?s)\s+)?(?:school\s+)?(?:fees?\s+)?(?:collections?|payments?|fees?|income)(?:\s+(?:collected|received|so\s+far|for|that\s+(?:came|don\s+come|come)\s+in|we\s+(?:collected|got|received|don\s+collect|collect)))*\s*(?:today)?$`),
		regexp.MustCompile(`(?i)^(?:who(?:\s+all|\s+and\s+who)?|which\s+(?:parents?|students?|pupils?))\s+(?:(?:has|have|don)\s+)?(?:paid|pay)(?:\s+` + ssFees + `)?\s+today$`),
		regexp.MustCompile(`(?i)^(?:did\s+any(?:body|one)|any(?:body|one))\s+(?:don\s+)?(?:pay|paid)(?:\s+` + ssFees + `)?\s+today$`),
	}
	ssTodayWord = regexp.MustCompile(`(?i)\btoday|this\s+(?:morning|afternoon)|so\s+far\b`)
	ssFeeWord   = regexp.MustCompile(`(?i)\b(?:school\s+)?fees?\b|\btuition\b`)

	ssPaidVerb = `(?:paid|pay|brought|bring|dropped|drop|gave|give|sent|send|deposited|deposit|settled|transferred|transfer|submitted)`
	ssHow      = `(?:(?:in|by|via|with|through|na|as|on|using|it\s+was|it's|e\s+be|the)\s+)*` + swHow
	ssFor      = `(?:for|towards?|as|on|into)`
	ssPay      = []*regexp.Regexp{
		// who, how, amount, how, what for, how.
		regexp.MustCompile(`(?i)^(.+?)\s+(?:(?:has|have|just|don|now|came\s+and|come|did|finally|also|only|to\s+school\s+and)\s+)*(?:` + ssPaidVerb + `|(?:did|made?|do)\s+(?:an?\s+)?(?:pos|transfer|payment|deposit)(?:\s+of)?)(?:\s+(?:me|us|the\s+school|in|an?|the\s+sum\s+of|sum\s+of|part\s+payment\s+of|` + ssFees + `|deposit\s+of))*(?:\s+` + ssHow + `)?\s+` + swAmt +
			`(?:\s+` + ssHow + `)?(?:\s+` + ssFor + `\s+(.+?))?(?:\s+` + ssHow + `)?$`),
		// amount, how, who, what for, how: "I collected 20k cash from Mrs Okafor for Tolu".
		regexp.MustCompile(`(?i)^(?:(?:i|we)\s+)?(?:(?:have|just|don|now|also)\s+)*(?:(?:record|received?|collect(?:ed)?|got|get|put|enter|add|note)\s+)?(?:(?:an?|the|payment|of|deposit)\s+)*()` + swAmt + `(?:\s+` + ssHow + `)?(?:\s+(?:payment|deposit|school\s+fees?|fees?))?\s+(?:from|by|for)\s+(.+?)(?:\s+` + ssFor + `\s+(.+?))?(?:\s+` + ssHow + `)?$`),
	}
	// ssParentOf is a child's parent: "Tolu's mother", "mama Tolu".
	ssParentOf = regexp.MustCompile(`(?i)^(?:the\s+)?(?:(?:mother|mum|mummy|mama|mom|father|dad|daddy|papa|baba|iya|parents?|guardian|aunty?|uncle)\s+(?:of\s+)?(.+)|(.+?)(?:'s|’s|s'|s’)?\s+(?:mother|mum|mummy|mama|mom|father|dad|daddy|papa|parents?|guardian|aunty?|uncle|brother|sister|people|driver|grand(?:mother|father|ma|pa)))$`)

	// ssAbsent is a daily register, which is not kept here.
	ssAbsent = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:(?:please|abeg)\s+)?(?:mark|put|record|note|write)\s+(?:down\s+)?(?:that\s+)?(.+?)\s+(?:(?:as|is|was|down|for)\s+)*(?:absent|present|late|sick|no\s+come)\b.*$`),
		regexp.MustCompile(`(?i)^(.+?)\s+(?:(?:is|was|dey|are|were)\s+)?(?:absent|not\s+in\s+school|not\s+around|present\s+in\s+school|(?:did\s*n[o']t|no|didn't)\s+(?:come|show\s+up|resume)(?:\s+(?:to|for)?\s*(?:school|class))?)(?:\s+(?:from\s+(?:school|class)|today|this\s+morning|again|o))+$`),
	}
	ssPresent = regexp.MustCompile(`(?i)\b(?:absent|present)\b`)
	// ssNotice is a message to a whole class's parents, or the school's.
	ssNotice = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:(?:send|drop|give|write|do|make|put\s+out|pass)\s+)?(?:(?:an?|the|one|out|broadcast|bulk)\s+)*(?:message|notice|announcement|sms|text|information|memo|circular|broadcast)\s+(?:(?:out|across|give)\s+)*(?:to\s+|give\s+)?(?:(?:all|every|the|of)\s+)*(?:(.+?)(?:'s|’s)?\s+)??` + ssParents + `(?:\s+(?:of|in|for)\s+(?:(?:all|the)\s+)*(.+?))?(?:[\s,:]+(?:that|say|saying|to|about|on|telling|make|informing|school|there|tomorrow|we|because)\b.*)?$`),
		regexp.MustCompile(`(?i)^(?:tell|inform|notify|let|message|text|alert|announce\s+(?:to|give))\s+(?:(?:all|every|the|of)\s+)*(?:(.+?)(?:'s|’s)?\s+)??` + ssParents + `(?:\s+(?:of|in|for)\s+(?:(?:all|the)\s+)*(.+?))?[\s,:]+(?:that|say|to|about|know|we|school|make|there|tomorrow|resumption|exams?|pta|not)\b.*$`),
		regexp.MustCompile(`(?i)^(?:let|make)\s+(?:(?:all|every|the)\s+)*(?:(.+?)\s+)??` + ssParents + `(?:\s+(?:of|in|for)\s+(?:(?:all|the)\s+)*(.+?))?\s+(?:know|sabi|hear)\b.*$`),
	}

	ssLetters   = regexp.MustCompile(`(?i)\b(j\.?\s?s\.?\s?s|s\.?\s?s\.?\s?s|s\.?\s?s)\.?\s?(\d|one\b|two\b|to\b|too\b|three\b|four\b|five\b|six\b)`)
	ssFeesAfter = regexp.MustCompile(`(?i)[,\s]+(?:the\s+|his\s+|her\s+)?(?:school\s+)?fees?$`)
	ssArm       = regexp.MustCompile(`(?i)\b((?:jss?|sss?|primary|basic|grade|year|nursery)\s*\d),?\s+(?:the\s+)?([a-e])\s+arm\b`)
	ssLevel     = regexp.MustCompile(`(?i)\b(primary|pry|nursery|basic|grade|year|form|kg|class)\s+(one|two|three|four|five|six|seven|eight|nine)\b`)
	// ssClassLike is a class as schools call them, whether this one has it
	// or not.
	ssClassLike = regexp.MustCompile(`(?i)^(?:jss?|sss?|primary|pry|nursery|basic|grade|year|form|kg|class|creche|reception)\s*\d*\s*[a-z]?$`)
	ssTheOne    = regexp.MustCompile(`(?i)^(?:na\s+)?(?:the\s+)?(?:(?:one|1|girl|boy|student|child)\s+)?(?:(?:who\s+is|that\s+is|wey\s+dey|is)\s+)?(?:(?:in|inside|for|of|from)\s+)?(.+?)(?:\s+(?:one|own))?$`)
	ssEdge      = regexp.MustCompile(`(?i)^(?:(?:today|this\s+(?:morning|afternoon|evening)|just\s+now|now\s+now|now)[\s,]+)+|(?:[\s,]+(?:just\s+now|now\s+now|this\s+(?:morning|afternoon|evening)))+$`)
	ssAskLead   = regexp.MustCompile(`(?i)^(?:(?:can|could)\s+you\s+(?:please\s+)?(?:tell|show|check|help)\s+(?:me\s+)?(?:check\s+)?|(?:i\s+(?:want|wan|need)\s+(?:to\s+)?(?:know|see|check|sabi)|let\s+me\s+(?:know|see|check)|tell\s+me|do\s+you\s+know|find\s+out|help\s+me\s+(?:check|see|know)|check)\s+(?:for\s+me\s+)?|abi\s+|wait\s+|so\s+)`)
	// ssExcept says a part left out would change what is done.
	ssExcept = regexp.MustCompile(`(?i)\b(?:except|not|but|only|apart|besides|don't|leave|without|never|no|later|tomorrow|next|if|when|until|unless|every|promise[ds]?|will|going\s+to|go)\b`)
)

var ssDigits = map[string]string{"one": "1", "two": "2", "to": "2", "too": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9"}

// schoolClassSaid writes a class said aloud as schools write it: "J S S
// two" is JSS 2.
func schoolClassSaid(t string) string {
	t = ssLetters.ReplaceAllStringFunc(t, func(s string) string {
		m := ssLetters.FindStringSubmatch(s)
		n := m[2]
		if d := ssDigits[strings.ToLower(n)]; d != "" {
			n = d
		}
		return strings.ToUpper(strings.NewReplacer(".", "", " ", "").Replace(m[1])) + " " + n
	})
	t = ssArm.ReplaceAllString(t, "$1 $2") // "JSS 2, the A arm"
	return ssLevel.ReplaceAllStringFunc(t, func(s string) string {
		m := ssLevel.FindStringSubmatch(s)
		return m[1] + " " + ssDigits[strings.ToLower(m[2])]
	})
}

// schoolWhom is whom a reminder is for: every parent who owes, a class's,
// or a child's by its parent.
func schoolWhom(s string) (schoolSaid, bool) {
	s = strings.TrimSpace(s)
	bare := ssAllFees.ReplaceAllString(s, "")
	fees := bare != s
	if ssTooFar.MatchString(bare) {
		return schoolSaid{}, false
	}
	if m := ssParentsOf.FindStringSubmatch(bare); m != nil {
		cue := fees || !slices.Contains([]string{"everybody", "everyone", "people", "those", "all", "debtors"}, strings.ToLower(m[1])) || ssFeeWord.MatchString(m[3])
		return schoolSaid{Do: "remind", Name: strings.TrimSpace(m[2]), Whole: m[2] == "", Cue: cue}, true
	}
	if m := ssOfParents.FindStringSubmatch(bare); m != nil {
		if who := strings.TrimSpace(m[1]); !schoolNotNames[strings.ToLower(who)] && !strings.EqualFold(who, "me") {
			return schoolSaid{Do: "remind", Name: who, Cue: true}, true
		}
	}
	return schoolSaid{}, false
}

// ssTooFar is a reminder that is not for now, or not for all: "tomorrow",
// "every Friday", "except Tolu".
var ssTooFar = regexp.MustCompile(`(?i)\b(?:tomorrow|next|every\s+(?:day|week|month|morning|mon|tues|wednes|thurs|fri|satur|sun)\w*|on\s+(?:mon|tues|wednes|thurs|fri|satur|sun)\w*|daily|weekly|later|except|apart|but|besides|when|if|until)\b`)

// schoolPlain reads the shapes of this file: each way the words may be
// meant, the likeliest first.
func schoolPlain(t string) []schoolSaid {
	var out []schoolSaid
	add := func(sd schoolSaid) {
		sd.Wide = true
		out = append(out, sd)
	}
	low := strings.ToLower(t)
	group := func(m []string, from int) string {
		for _, x := range m[from:] {
			if x = strings.TrimSpace(x); x != "" {
				return x
			}
		}
		return ""
	}
	class := func(s string) string {
		s = regexp.MustCompile(`(?i)^(?:(?:the|our|my|whole|entire|all|of|in|for|from|inside|`+ssKids+`)\s+)+`).ReplaceAllString(strings.TrimSpace(s), "")
		if schoolWholeWords[strings.ToLower(s)] {
			return ""
		}
		return s
	}
	for _, re := range ssToday {
		if re.MatchString(t) && ssTodayWord.MatchString(t) {
			add(schoolSaid{Do: "today", Cue: ssFeeWord.MatchString(t) || strings.Contains(low, "parent") || strings.Contains(low, "student") || strings.Contains(low, "collect")})
		}
	}
	for _, re := range []*regexp.Regexp{ssRemind, ssRemindTo} {
		if m := re.FindStringSubmatch(t); m != nil {
			if sd, ok := schoolWhom(m[1]); ok {
				add(sd)
				continue
			}
			who := ssAllFees.ReplaceAllString(strings.TrimSpace(m[1]), "")
			if who, ok := remindWho(who); ok && !ssTooFar.MatchString(who) {
				add(schoolSaid{Do: "remind", Name: who, Cue: ssFeeWord.MatchString(t)})
			}
		}
	}
	for _, re := range ssClearWho {
		if m := re.FindStringSubmatch(t); m != nil && (m[1] != "" || m[2] != "" || re == ssClearWho[2]) && !ssFeeWord.MatchString(m[2]) {
			show := "cleared"
			if re == ssClearWho[2] || ssNot.MatchString(t) || strings.HasPrefix(low, "how many") {
				show = "not"
			}
			if m[1] == "" && re != ssClearWho[2] {
				continue // "Ike is cleared": of one
			}
			c := class(group(m, 2))
			add(schoolSaid{Do: "clear", Class: c, Whole: c == "", Show: show, Cue: true})
		}
	}
	for _, re := range ssClearOne {
		if m := re.FindStringSubmatch(t); m != nil {
			if who := strings.TrimSpace(m[1]); !schoolNotNames[strings.ToLower(who)] {
				add(schoolSaid{Do: "clear", Name: who, Cue: regexp.MustCompile(`(?i)\b` + ssExam + `|clearance\b`).MatchString(t)})
			}
		}
	}
	for _, re := range ssClearDo {
		if m := re.FindStringSubmatch(t); m != nil {
			add(schoolSaid{Do: "clear", Name: strings.TrimSpace(m[1]), Show: "do", Cue: m[2] != "", Found: m[2] == ""})
		}
	}
	for i, re := range ssOwes {
		m := re.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		if i == 0 && m[1] == "" && !regexp.MustCompile(`(?i)\b(?:who|which|how\s+many|every(?:one|body)|those|any(?:one|body)?)\b`).MatchString(t) {
			continue
		}
		c := class(group([]string{m[2], m[4]}, 0))
		if i == 0 && regexp.MustCompile(`(?i)^(?:pay|paying|paid)\b|\bto\s+pay`).MatchString(strings.TrimSpace(m[3])) {
			continue // "who paid"
		}
		add(schoolSaid{Do: "owes", Class: c, Cue: c != "" && i != 2 || m[1] != "" && !strings.HasPrefix(strings.ToLower(m[1]), "p") || strings.Contains(strings.ToLower(m[1]), "parent") || strings.Contains(strings.ToLower(m[1]), "pupil") || ssFeeWord.MatchString(t), Found: i == 2})
	}
	for i, re := range ssCount {
		if m := re.FindStringSubmatch(t); m != nil {
			c := class(group(append(m, ""), 1))
			add(schoolSaid{Do: "students", Class: c, Whole: c == "" && i == 0, Cue: i != 2, Found: i == 2})
		}
	}
	for _, re := range ssShow {
		if m := re.FindStringSubmatch(t); m != nil {
			c, kids := class(m[1]), ssKid.MatchString(t)
			add(schoolSaid{Do: "students", Class: c, Whole: c == "" && kids, Show: "names", Cue: kids, Found: !kids})
		}
	}
	for i, re := range ssPay {
		m := re.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		var who, amt, how, forWhat string
		if i == 0 {
			who, how, amt, forWhat = m[1], m[2]+m[4]+m[6], m[3], m[5]
		} else {
			amt, how, who, forWhat = m[2], m[3]+m[6], m[4], m[5]
		}
		who = strings.TrimSpace(who)
		kobo, ok := schoolAmount(amt)
		if !ok || who == "" || schoolNotNames[strings.ToLower(who)] {
			continue
		}
		sd := schoolSaid{Do: "cash", Name: who, AmountKobo: kobo, How: schoolHow(how), Cue: ssFeeWord.MatchString(t), Found: true}
		if sd.How == "" && regexp.MustCompile(`(?i)\btransfer(?:red)?\b`).MatchString(t) {
			sd.How = "transfer"
		}
		if sd.How == "" && regexp.MustCompile(`(?i)\bpos\b`).MatchString(t) {
			sd.How = "pos"
		}
		sd.For = schoolFor(forWhat)
		if sd.For != "" {
			// "from Chika Okafor, school fees for Ike": what it is for is no
			// part of the payer's name.
			sd.Name = strings.TrimSpace(ssFeesAfter.ReplaceAllString(sd.Name, ""))
		}
		add(sd)
	}
	for _, re := range ssBal {
		if m := re.FindStringSubmatch(t); m != nil {
			who := strings.TrimSpace(m[1])
			if who == "" || schoolNotNames[strings.ToLower(who)] || strings.EqualFold(who, "my") {
				continue
			}
			add(schoolSaid{Do: "balance", Name: who, Found: true, Cue: ssFeeWord.MatchString(t)})
		}
	}
	return out
}

// schoolFor is the student a payment is for, out of what it is for; ""
// for "school fees".
func schoolFor(s string) string {
	s = regexp.MustCompile(`(?i)^(?:(?:part\s+(?:payment|of)|half|balance|deposit|the|of|for)\s+)+`).ReplaceAllString(strings.TrimSpace(s), "")
	if s == "" || swFees.MatchString(s) || regexp.MustCompile(`(?i)^`+ssFees+`$`).MatchString(s) {
		return ""
	}
	return strings.TrimSpace(regexp.MustCompile(`(?i)(?:'s|’s)?\s+(?:(?:school|tuition|first\s+term|term)\s+)*(?:fees?|money|balance)$`).ReplaceAllString(s, ""))
}

// schoolReadings are the ways school words may be meant, the likeliest
// first. Said aloud, the words around the sentence are left out, and a
// part of it that aside says is only by the way.
func schoolReadings(text string, said bool, aside func(string) bool) []schoolSaid {
	whole, parts := schoolReadingsOf(text, said, aside)
	return append(whole, parts...)
}

// schoolReadingsOf gives apart those of the whole sentence and those of a
// part of it.
func schoolReadingsOf(text string, said bool, aside func(string) bool) ([]schoolSaid, []schoolSaid) {
	var out []schoolSaid
	// clause: read out of a part of the sentence, not the whole.
	clause := false
	read := func(t string) {
		t = schoolTrim(t)
		if t == "" || len(t) > 200 {
			return
		}
		all := schoolPlain(t)
		if sd, ok := schoolShape(t); ok {
			sd.Wide = clause
			all = append([]schoolSaid{sd}, all...)
		}
		for _, sd := range all {
			if !slices.ContainsFunc(out, func(x schoolSaid) bool {
				return x.Do == sd.Do && x.Name == sd.Name && x.Class == sd.Class && x.For == sd.For
			}) {
				out = append(out, sd)
			}
		}
	}
	read(text)
	if !said || strings.Contains(strings.TrimSpace(text), "\n") {
		return out, nil
	}
	whole := func(t string) {
		for _, w := range officeWays(schoolClassSaid(t)) {
			w = ssEdge.ReplaceAllString(w, "")
			for _, x := range []string{w, ssAskLead.ReplaceAllString(w, "")} {
				read(x)
				read(ssCommas.ReplaceAllString(x, " "))
			}
		}
	}
	whole(text)
	n := len(out)
	clause = true
	t := schoolClassSaid(strings.TrimSpace(text))
	for _, at := range ssClause.FindAllStringIndex(t, -1) {
		a, b := t[:at[0]], t[at[1]:]
		if schoolByTheWay(b, aside) {
			whole(a)
		}
		if schoolByTheWay(a, aside) {
			whole(b)
		}
	}
	return out[:n:n], out[n:]
}

var (
	ssCommas = regexp.MustCompile(`\s*(?:[,;:–—]|\.\s|\s-\s)\s*`)
	ssClause = regexp.MustCompile(`(?i)\s*[,.;:?!–—]\s+|\s+(?:because|cos|so\s+that|before|since|as\s+(?:exams?|we))\s+`)
	ssKid    = regexp.MustCompile(`(?i)\b` + ssKids + `\b`)
	ssNumber = regexp.MustCompile(`(?i)\d|\b(?:hundred|thousand|million|naira|k)\b`)
)

// schoolByTheWay: the part may be left out: it has no figure, changes
// nothing about the rest, and says nothing to be done by itself.
func schoolByTheWay(part string, aside func(string) bool) bool {
	if strings.TrimSpace(part) == "" {
		return true
	}
	if ssNumber.MatchString(part) || ssExcept.MatchString(part) {
		return false
	}
	if _, ok := schoolShape(part); ok {
		return false
	}
	if len(schoolPlain(schoolTrim(part))) > 0 {
		return false
	}
	return aside == nil || aside(part)
}

// schoolInClass takes a class out of a student's name: "Ada Obi in JSS 2"
// is Ada Obi, of JSS 2's arms. known is false when the school has no such
// class.
func schoolInClass(classes []schools.Class, said string) (name string, in []schools.Class, known bool) {
	w := strings.Fields(strings.NewReplacer("(", " ", ")", " ", ",", " ").Replace(said))
	lead := map[string]bool{"in": true, "of": true, "from": true, "for": true, "inside": true, "who": true, "is": true, "wey": true, "dey": true, "the": true, "one": true}
	trim := func(x []string, from bool) []string {
		for len(x) > 0 && (from && lead[strings.ToLower(x[0])] || !from && lead[strings.ToLower(x[len(x)-1])]) {
			if from {
				x = x[1:]
			} else {
				x = x[:len(x)-1]
			}
		}
		return x
	}
	for i := 1; i < len(w); i++ {
		for _, x := range [][2][]string{{w[:i], w[i:]}, {w[i:], w[:i]}} {
			who, cls := strings.Join(trim(x[0], false), " "), strings.Join(trim(x[1], true), " ")
			if who == "" || cls == "" {
				continue
			}
			if found := findClasses(classes, cls); len(found) > 0 {
				return who, found, true
			}
			if ssClassLike.MatchString(cls) && strings.ContainsAny(cls, "0123456789") {
				return who, nil, true
			}
		}
	}
	return said, nil, false
}

// schoolNamed are the students a name said is, told apart by a class said
// with it, or by a parent ("Tolu's mother"). elsewhere: none of that name
// is in the class said, so these are the others.
func schoolNamed(classes []schools.Class, list []schools.Student, said string) (found []schools.Student, elsewhere, parent bool) {
	if found = findStudents(list, said); len(found) > 0 {
		return found, false, false
	}
	name, in, class := schoolInClass(classes, said)
	if found = findStudents(list, name); len(found) == 0 {
		m := ssParentOf.FindStringSubmatch(name)
		if m == nil {
			return nil, false, false
		}
		if found = findStudents(list, strings.TrimSpace(m[1]+m[2])); len(found) == 0 {
			return nil, false, false
		}
		parent = true
	}
	if !class || len(found) == 1 && strings.EqualFold(found[0].AdmissionNumber, name) {
		return found, false, parent
	}
	mine := slices.DeleteFunc(slices.Clone(found), func(st schools.Student) bool {
		return !slices.ContainsFunc(in, func(c schools.Class) bool { return c.ID == st.ClassID })
	})
	if len(mine) == 0 {
		return found, true, parent
	}
	return mine, false, parent
}

// schoolWhich is a name with the answer to "which one?" put in it: the
// class said, or the other name given.
func schoolWhich(who, answer string) string {
	a := schoolClassSaid(schoolTrim(answer))
	m := ssTheOne.FindStringSubmatch(a)
	if m == nil {
		return answer
	}
	if ssClassLike.MatchString(m[1]) {
		if w := strings.Fields(who); len(w) > 1 {
			for i := 1; i < len(w); i++ {
				if ssClassLike.MatchString(strings.Join(w[i:], " ")) {
					who = strings.TrimSuffix(strings.Join(w[:i], " "), " in")
					break
				}
			}
		}
		return who + " in " + m[1]
	}
	return answer
}

// schoolPicked is which of the students offered an answer in words is: by
// their class, or by the rest of their name; false when it is not one.
func (s *Server) schoolPicked(ctx context.Context, c *chat, cs *chatSchool, text string) (uuid.UUID, bool, error) {
	var hit []uuid.UUID
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		classes, err := s.schoolsSvc().Classes(ctx, tx, c.tenant.ID)
		if err != nil {
			return err
		}
		list, err := s.schoolStudents(ctx, tx, c.tenant.ID)
		if err != nil {
			return err
		}
		list = slices.DeleteFunc(list, func(st schools.Student) bool { return !slices.Contains(cs.Pick, st.ID) })
		m := ssTheOne.FindStringSubmatch(schoolClassSaid(schoolTrim(text)))
		if m == nil {
			return nil
		}
		in := findClasses(classes, m[1])
		for _, st := range list {
			if slices.ContainsFunc(in, func(x schools.Class) bool { return x.ID == st.ClassID }) {
				hit = append(hit, st.ID)
			}
		}
		if len(in) == 0 {
			for _, st := range findStudents(list, m[1]) {
				hit = append(hit, st.ID)
			}
		}
		return nil
	})
	if err != nil || len(hit) != 1 {
		return uuid.Nil, false, err
	}
	return hit[0], true, nil
}

// schoolRead looks up what school words said are about: the first reading
// that finds someone, else the first that is the school's to answer.
func (s *Server) schoolRead(ctx context.Context, c *chat, text string, said bool) (schoolSaid, schoolFound, bool, error) {
	var first schoolSaid
	var firstFound schoolFound
	claimed := false
	if c.p == nil || c.tenant.ID == uuid.Nil || s.Invoices == nil || !said && len(schoolReadings(text, false, nil)) == 0 || !s.chatAreas(ctx, c).On(areas.Schools) {
		return first, firstFound, false, nil
	}
	var world everydayWorld
	if said {
		world = s.everydayWorldOf(ctx, c)
	}
	look := &schoolLook{}
	// try is the first of some readings that finds someone.
	try := func(all []schoolSaid) (schoolSaid, schoolFound, bool, error) {
		for _, sd := range all {
			if said && sd.Wide && (sd.Name != "" && !schoolNameLike(sd.Name) || sd.For != "" && !schoolNameLike(sd.For)) && sd.Do != "remind" {
				continue // words around a name: read by its parts
			}
			f, claim, err := s.schoolFind(ctx, c, sd, look)
			if err != nil {
				return sd, f, false, err
			}
			if !claim {
				continue
			}
			if f.whole || f.two || len(f.classes)+len(f.students) > 0 || sd.Do == "today" || sd.Do == "publish" {
				return sd, f, true, nil
			}
			// Nobody found: said so only of what could be a name.
			if !claimed && (!said || (sd.Name == "" || schoolNameLike(sd.Name)) && (sd.For == "" || schoolNameLike(sd.For)) && len(strings.Fields(sd.Class)) <= 4 && !strings.Contains(sd.Class, ",")) {
				first, firstFound, claimed = sd, f, true
			}
		}
		return schoolSaid{}, schoolFound{}, false, nil
	}
	whole, parts := schoolReadingsOf(text, said, func(part string) bool { return officeAside(part, world) })
	if sd, f, ok, err := try(whole); ok || err != nil {
		return sd, f, ok, err
	}
	if said && !strings.Contains(strings.TrimSpace(text), "\n") && len(text) <= 300 {
		// In no shape of its own: by what it names and asks.
		w, ok, err := s.schoolWorldOf(ctx, c, look)
		if err != nil {
			return first, firstFound, false, err
		}
		if ok {
			if sd, f, ok := schoolLoose(text, w); ok {
				return sd, f, true, nil
			}
		}
	}
	if sd, f, ok, err := try(parts); ok || err != nil {
		return sd, f, ok, err
	}
	return first, firstFound, claimed, nil
}

// schoolWorldOf is the school's record a sentence is read against; false
// for a business whose school is not set up.
func (s *Server) schoolWorldOf(ctx context.Context, c *chat, look *schoolLook) (schoolWorld, bool, error) {
	w := schoolWorld{shop: schoolShop(s.chatAreas(ctx, c))}
	on := false
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if on, err = schools.Enabled(ctx, tx, c.tenant.ID); err != nil || !on {
			return err
		}
		if w.classes, err = look.allClasses(ctx, s, tx, c.tenant.ID); err != nil {
			return err
		}
		if w.students, err = look.allStudents(ctx, s, tx, c.tenant.ID); err != nil {
			return err
		}
		if look.families == nil {
			if look.families, err = s.schoolsSvc().Families(ctx, tx, c.tenant.ID); err != nil {
				return err
			}
		}
		w.families = look.families
		return nil
	})
	return w, on, err
}

// schoolOnly reports whether the business is a school and no shop.
func (s *Server) schoolOnly(ctx context.Context, c *chat) bool {
	on := s.chatAreas(ctx, c)
	return s.Invoices != nil && on.On(areas.Schools) && !schoolShop(on)
}

// schoolOne reports whether a whole sentence is one thing asked of a
// business that is a school and no shop.
func (s *Server) schoolOne(ctx context.Context, c *chat, text string) bool {
	if s.Invoices == nil || schoolShop(s.chatAreas(ctx, c)) {
		return false
	}
	w, ok, err := s.schoolWorldOf(ctx, c, &schoolLook{})
	if err != nil || !ok {
		return false
	}
	_, _, ok = schoolLoose(text, w)
	return ok
}

// schoolSumOf reports whether words name a sum and one of the school's
// students or parents, and none it gave out itself.
func (s *Server) schoolSumOf(ctx context.Context, c *chat, text string) bool {
	if !ssNumber.MatchString(text) || s.Invoices == nil {
		return false
	}
	on := s.chatAreas(ctx, c)
	if !on.On(areas.Schools) || schoolShop(on) {
		return false
	}
	w, ok, err := s.schoolWorldOf(ctx, c, &schoolLook{})
	return err == nil && ok && schoolPartsOf(text, w).notYours()
}

// --- who is in a class ---

// schoolListed is how many names one answer reads out.
const schoolListed = 8

// schoolCount answers how many students a class has, or the school, and
// their names when asked for them.
func (s *Server) schoolCount(ctx context.Context, c *chat, sd schoolSaid, f schoolFound) error {
	if !f.whole && len(f.classes) == 0 {
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.no_class", "class", whatsapp.SafeText(sd.Class), "org", whatsapp.SafeText(c.tenant.Name)))
	}
	var list []schools.Student
	classes := f.classes
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if f.whole {
			if classes, err = s.schoolsSvc().Classes(ctx, tx, c.tenant.ID); err != nil {
				return err
			}
		}
		list, err = s.schoolStudents(ctx, tx, c.tenant.ID)
		return err
	}); err != nil {
		return err
	}
	each := map[uuid.UUID]int{}
	list = slices.DeleteFunc(list, func(st schools.Student) bool {
		return st.Status != schools.Active || !slices.ContainsFunc(classes, func(x schools.Class) bool { return x.ID == st.ClassID })
	})
	for _, st := range list {
		each[st.ClassID]++
	}
	who, query := c.tenant.Name, ""
	if !f.whole {
		who = classesLabel(f.classes)
		if len(f.classes) == 1 {
			query = "class=" + f.classes[0].ID.String()
		}
	}
	id := "school.words.students"
	switch len(list) {
	case 0:
		id = "school.words.students_none"
	case 1:
		id = "school.words.students_one"
	}
	lines := []string{c.t(id, "who", whatsapp.SafeText(who), "count", strconv.Itoa(len(list)))}
	if sd.Show != "names" && len(classes) > 1 {
		for _, cl := range classes {
			if each[cl.ID] > 0 && len(lines) <= schoolListed {
				lines = append(lines, "• "+whatsapp.SafeText(cl.Label)+": "+strconv.Itoa(each[cl.ID]))
			}
		}
	} else if sd.Show == "names" {
		for _, st := range list[:min(len(list), schoolListed)] {
			line := "• " + whatsapp.SafeText(schoolStudentName(st.Name, st.AdmissionNumber))
			if len(classes) > 1 {
				line += ", " + whatsapp.SafeText(st.Class)
			}
			lines = append(lines, line)
		}
		if more := len(list) - schoolListed; more > 0 {
			lines = append(lines, c.t("wa.office.and_more", "count", strconv.Itoa(more)))
		}
	}
	schoolSee(c, "school_students", query)
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// schoolStudentName is a student as said back: their name, or their
// admission number when it is erased.
func schoolStudentName(name, number string) string {
	if name == "" || name == schools.Erased {
		return number
	}
	return name
}

// --- clearance ---

// schoolWhy says why a student is or is not cleared.
func schoolWhy(c *chat, x schools.Clearance) string {
	if x.Status == schools.PartlyPaid {
		return c.t("school.words.why.part", "amount", invoicing.Naira(x.BalanceKobo))
	}
	switch x.Reason {
	case schools.ReasonPaid:
		return c.t("school.words.why.paid")
	case schools.ReasonPlan:
		return c.t("school.words.why.plan")
	case schools.ReasonOverride:
		if x.Override != nil {
			return c.t("school.words.why.override", "date", humanDate(x.Override.EndsOn))
		}
	case schools.ReasonNoFees:
		return c.t("school.words.why.no_fees")
	case schools.ReasonNoInvoice:
		return c.t("school.words.why.no_invoice")
	}
	return c.t("school.words.why.none", "amount", invoicing.Naira(x.BalanceKobo))
}

// schoolClear answers whether one student is cleared for the term, or who
// in a class is, or is not. It changes nothing: clearance is read from the
// money, and clearing one who owes needs a reason and an end, on its page.
func (s *Server) schoolClear(ctx context.Context, c *chat, sd schoolSaid, f schoolFound) error {
	switch {
	case sd.Show == "do":
		schoolSee(c, "school_clearance", "")
		return c.say(ctx, s, c.t("school.words.clear_do"))
	case sd.Name != "" && len(f.classes) == 0:
		switch {
		case len(f.students) == 0:
			schoolSee(c, "", "")
			return c.say(ctx, s, c.t("school.words.no_student", "name", whatsapp.SafeText(sd.Name), "org", whatsapp.SafeText(c.tenant.Name)))
		case len(f.students) == 1 && !f.elsewhere:
			return s.schoolClearOne(ctx, c, f.students[0].ID)
		}
		return s.schoolPick(ctx, c, &chatSchool{Do: "clear", Said: sd.Name}, f.students)
	case !f.whole && len(f.classes) == 0:
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.no_class", "class", whatsapp.SafeText(sd.Class), "org", whatsapp.SafeText(c.tenant.Name)))
	}
	var l schools.ClearanceList
	on := false
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		term, ok, err := s.schoolsSvc().CurrentTerm(ctx, tx, c.tenant.ID)
		if err != nil || !ok {
			return err
		}
		on = true
		l, err = s.schoolsSvc().TermClearance(ctx, tx, c.tenant.ID, term.ID, nil)
		return err
	}); err != nil {
		return err
	}
	if !on {
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.no_term"))
	}
	rows := slices.DeleteFunc(l.Rows, func(x schools.ClearanceRow) bool {
		return !f.whole && !slices.ContainsFunc(f.classes, func(cl schools.Class) bool { return cl.ID == x.ClassID })
	})
	cleared := 0
	var show []schools.ClearanceRow
	for _, x := range rows {
		if x.Status == schools.Cleared {
			cleared++
		}
		if (x.Status == schools.Cleared) == (sd.Show == "cleared") {
			show = append(show, x)
		}
	}
	who, query := c.tenant.Name, ""
	if !f.whole {
		who = classesLabel(f.classes)
		if len(f.classes) == 1 {
			query = "class=" + f.classes[0].ID.String()
		}
	}
	lines := []string{c.t("school.words.clear_count", "who", whatsapp.SafeText(who), "cleared", strconv.Itoa(cleared), "count", strconv.Itoa(len(rows)), "term", whatsapp.SafeText(l.Term))}
	if len(show) > 0 {
		head := "school.words.clear_not_head"
		if sd.Show == "cleared" {
			head = "school.words.clear_yes_head"
		}
		lines = append(lines, c.t(head))
		for _, x := range show[:min(len(show), schoolListed-3)] {
			lines = append(lines, "• "+whatsapp.SafeText(schoolStudentName(x.Name, x.AdmissionNumber))+", "+whatsapp.SafeText(x.Class)+": "+schoolWhy(c, x.Clearance))
		}
		if more := len(show) - (schoolListed - 3); more > 0 {
			lines = append(lines, c.t("wa.office.and_more", "count", strconv.Itoa(more)))
		}
	}
	schoolSee(c, "school_clearance", query)
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// schoolClearOne answers whether one student is cleared for the term.
func (s *Server) schoolClearOne(ctx context.Context, c *chat, id uuid.UUID) error {
	var st schools.StudentDetail
	var x schools.Clearance
	var term schools.Term
	on := false
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if st, err = s.schoolsSvc().Student(ctx, tx, c.tenant.ID, id.String()); err != nil {
			return err
		}
		if term, on, err = s.schoolsSvc().CurrentTerm(ctx, tx, c.tenant.ID); err != nil || !on {
			return err
		}
		x, err = s.schoolsSvc().Clearance(ctx, tx, c.tenant.ID, id, term.ID)
		return err
	}); err != nil {
		return err
	}
	if !on {
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.no_term"))
	}
	say := "school.words.clear_no"
	if x.Status == schools.Cleared {
		say = "school.words.clear_yes"
	}
	schoolSee(c, "school_student", "id="+st.ID.String())
	return c.say(ctx, s, c.t(say, "name", whatsapp.SafeText(schoolStudentName(st.Name, st.AdmissionNumber)), "class", whatsapp.SafeText(st.Class),
		"term", whatsapp.SafeText(term.Name+" "+term.Session), "why", schoolWhy(c, x)))
}

// --- what is not kept here ---

// schoolCant is what a school says that Taskiem does not do: a daily
// register, and a notice to a class's parents. It is said so, and what was
// said stays to be sorted, so it is not lost.
func (s *Server) schoolCant(ctx context.Context, c *chat, text string, said bool) (namedOut, bool, error) {
	no := namedOut{}
	if c.p == nil || c.tenant.ID == uuid.Nil || c.p.you || !s.chatAreas(ctx, c).On(areas.Schools) {
		return no, false, nil
	}
	ways := []string{text}
	if said {
		ways = officeWays(schoolClassSaid(text))
	}
	for _, t := range ways {
		t = schoolTrim(t)
		for _, re := range ssNotice {
			if m := re.FindStringSubmatch(t); m != nil {
				who := strings.TrimSpace(m[1] + m[2])
				if who == "" || schoolWholeWords[schoolFold(who)] {
					return namedOut{Ask: c.t("school.words.notice_all")}, true, nil
				}
				return namedOut{Ask: c.t("school.words.notice", "who", whatsapp.SafeText(who))}, true, nil
			}
		}
		for i, re := range ssAbsent {
			m := re.FindStringSubmatch(t)
			if m == nil {
				continue
			}
			who := strings.TrimSpace(m[1])
			var found []schools.Student
			if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
				classes, err := s.schoolsSvc().Classes(ctx, tx, c.tenant.ID)
				if err != nil {
					return err
				}
				list, err := s.schoolStudents(ctx, tx, c.tenant.ID)
				found, _, _ = schoolNamed(classes, list, who)
				return err
			}); err != nil {
				return no, false, err
			}
			if len(found) == 0 && (i > 0 || !ssPresent.MatchString(t)) {
				continue // someone else, or a story
			}
			return namedOut{Ask: c.t("school.words.no_register", "name", whatsapp.SafeText(who))}, true, nil
		}
	}
	if !said {
		return no, false, nil
	}
	w, on, err := s.schoolWorldOf(ctx, c, &schoolLook{})
	if err != nil || !on {
		return no, false, err
	}
	p := schoolPartsOf(text, w)
	switch {
	case p.notice() && len(p.in) == 0:
		return namedOut{Ask: c.t("school.words.notice_all")}, true, nil
	case p.notice():
		return namedOut{Ask: c.t("school.words.notice", "who", whatsapp.SafeText(classesLabel(p.in)))}, true, nil
	case p.register():
		return namedOut{Ask: c.t("school.words.no_register", "name", whatsapp.SafeText(p.who))}, true, nil
	case p.classes() && c.p.Can(PermSchoolManage) && (slFees.MatchString(p.low) || slOwe.MatchString(p.low) || slRemind.MatchString(p.low) || slCount.MatchString(p.low) || slNames.MatchString(p.low)):
		return namedOut{Ask: c.t("school.words.one_class", "class", whatsapp.SafeText(classesLabel(p.in)), "also", whatsapp.SafeText(p.also))}, true, nil
	case p.shared() && c.p.Can(PermSchoolManage):
		return namedOut{Ask: c.t("school.words.one_child", "name", whatsapp.SafeText(p.who))}, true, nil
	}
	return no, false, nil
}

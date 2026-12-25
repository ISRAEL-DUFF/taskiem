package api

// What people say aloud of the staff, the payroll, lists, saved things,
// automations and the account, when it is in none of the sentences of
// chat_office_said.go (docs/spec/voice.md §46, VT7): with words before and
// after it ("Oga, … abeg"), the time first ("every Monday by eight, Tunde
// should …"), a reason after it ("…, we don pay everybody") and in Pidgin.
//
// Only what is said is read this way, never what is typed, and only when
// nothing before has read it. What it finds is what the sentences find: it
// is told, or shown before it is done.

import (
	"regexp"
	"slices"
	"strings"
)

const (
	officeWhoIn    = "whoin"     // whether one of the staff has come
	officeWhoPaid  = "whopaid"   // whether one of the staff was paid
	officeRan      = "autoran"   // whether an automation ran
	officeListSee  = "listsee"   // one of the lists, to look at
	officeSaveWhat = "save what" // something to keep, not said yet
)

const (
	loYou   = `(?:(?:abeg|please|so|and|then)\s+)*(?:(?:you|make\s+you)\s+(?:can|fit|should|go|may)?\s*)?(?:(?:just|now|please|abeg)\s+)*`
	loPay   = `(?:payroll|salary(?:\s+(?:list|payroll|people|side))?|salaries|wages(?:\s+list)?|pay\s?(?:list|roll)|staff\s+pay)`
	loHis   = `(?:his|her|him|their|dem|them|the|e)`
	loMonth = `(?:\s+(?:for\s+)?(?:this|dis)\s+(?:month|week)|\s+(?:today|now|again|sef)|\s+for\s+` + ofMonth + `)*`
	loWhere = `(?:(?:the|my|our|this)\s+)?(?:shop|store|work|office|duty|shift|post|ground)`
	loNow   = `(?:\s+(?:now|already|like\s+this|just\s+now|today|this\s+(?:morning|afternoon|evening)|yet|right\s+now|at\s+all|so|for\s+(?:today|the\s+day|the\s+night|tonight)))*`
	loField = `(account\s+(?:number|details?|name)|bank\s+(?:account|details?)|(?:phone|whatsapp|mobile)(?:\s+(?:number|line))?|number|(?:house\s+|home\s+|delivery\s+)?address|email(?:\s+address)?|birthday|date\s+of\s+birth|meter(?:\s+number)?|location|account)`
	loHour  = `(one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve)`
	loNew   = `(?:staff|worker|cashier|employee|sales\s?\w*|girl|boy|driver|manager|attendant|person|guy|nephew|niece|wife|husband|brother|sister|son|daughter|cousin|friend|partner|accountant|supervisor|apprentice)`
)

var (
	loLead = regexp.MustCompile(`(?i)^(?:(?:u+h*m+|u+h+|e+r+m*|honestly|actually|basically|listen|look|see|wait|chai|ah+|oh+|oya|okay|ok|right|alright|oga|madam|boss|chief|sir|ma|abeg|biko|please|pls|kindly|well|so|and|then|but|hey|hello|hi|taskiem|by\s+the\s+way|quickly|quick\s+one|my\s+guy|i\s+beg|i\s+said|good\s+(?:morning|afternoon|evening|day)(?:\s+(?:o|everyone|everybody|sir|ma|boss))?)[\s,.!]+)+`)
	loTail = regexp.MustCompile(`(?i)[\s,.!]+(?:please|abeg|biko|again|at\s+all|abi(?:\s+e\s+never)?|jare|sef|sha|o+|at\s+the\s+moment|right\s+now|for\s+me|thank\s+you|thanks|once\s+more|no\s+skip|ehn?|you\s+hear|okay|ok|or\s+not(?:\s+yet)?|abi\s+not|(?:and\s+)?make\s+sure|as\s+usual|(?:and\s+)?(?:put|give)\s+(?:am|it|that)(?:\s+(?:for|to|give))?(?:\s+(?:him|her|them|am))?(?:\s+(?:that|the|as)\s+\w+)?|(?:(?:it|that)'s\s+)?(?:his|her|their)\s+(?:job|work))[\s.!]*$`)
	// loHere is who speaks: "Kemi here, the count is done".
	loHere = regexp.MustCompile(`^(?:(?:[Ii]t's|[Tt]his\s+is|[Ii]t\s+is|[Nn]a)\s+)?\p{Lu}\p{L}+\s+(?:here|dey\s+talk|speaking)[\s,.!]+`)
	// loWhen is a time said first.
	loWhen = regexp.MustCompile(`(?i)^((?:(?:first\s+thing|early|every|each|on|by|at|before|around|in|the|this|next|today|tonight|tomorrow|morning|afternoon|evening|night|noon|day|week|month|year|last|second|third|end|of|mon|tues|wednes|thurs|fri|satur|sun|(?:mon|tues|wednes|thurs|fri|satur|sun)days?|\d{1,2}(?:[:.]\d{2})?(?:\s?[ap]m)?|[ap]m|o'?clock|` + loHour + `)(?:[\s,]+|$))+)(.+)$`)
	// loCut is where a reason, or another thing, begins.
	loCut = regexp.MustCompile(`(?i)[,.;!?:]\s+|\s+(?:because|cos|cuz|since|so\s+that|so\s+(?:he|she|they|e|i|we)\s+(?:can|fit)|make\s+(?:he|she|they|dem|e|i|we)\s+(?:fit\s+)?|in\s+case)\s*`)
	loFig = regexp.MustCompile(`\d{2}|\d\s?k\b|₦|@`)
	// loBooks is a job, not a debt.
	loBooks = regexp.MustCompile(`(?i)\bbalance\s+(?:the|my|our)\s+(?:cash|books?|till|account|register)`)
	loHim   = regexp.MustCompile(`(?i)\b((?:for|to|from|give|pay|tell|ask|add|put|remind)\s+)(?:am|him|her)\b`)
	loNamed = regexp.MustCompile(`^\p{Lu}\p{L}+`)
	loIt    = regexp.MustCompile(`(?i)\b(?:it|them|am|that|this)\b`)

	loHours  = regexp.MustCompile(`(?i)\b(?:at|by|around|before)\s+` + loHour + `(\s*$|\s*[,.]|\s+(?:today|tomorrow|tonight|in\s+the|on|every|sharp|[ap]m|to)\b)`)
	loOclock = regexp.MustCompile(`(?i)\b` + loHour + `\s+o'?\s?clock\b`)
	loByNum  = regexp.MustCompile(`(?i)\bby\s+(\d{1,2})$`)
	loSmall  = map[string]string{"one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10", "eleven": "11", "twelve": "12"}

	loEach    = regexp.MustCompile(`(?i)\b(?:every|each)\s+(?:day|week|month|morning|afternoon|evening|night|weekend|\w+day)s?\b|\b(?:daily|weekly|monthly|automatically|by\s+itself|on\s+its\s+own)\b`)
	loMonthly = regexp.MustCompile(`(?i)\b(?:every|each)\s+(?:(?:last|first|second|third|fourth|\d{1,2}(?:st|nd|rd|th)?)\s+(?:\w+day|day)\s+(?:of|in)\s+(?:the|every|each)\s+)?(?:month|year)(?:\s?end)?\b|\b(?:every|each)\s+(?:last|first|second|third|fourth)\s+\w+day\b(?:\s+of\s+the\s+month)?\b|\bmonthly\b`)
	loBuildBy = regexp.MustCompile(`(?i)^(?:(?:(?:i|we)\s+(?:want|need|wan)\s+)?(?:(?:the|this|your)\s+app|taskiem|you|something|it|the\s+system)\s+(?:to|that|wey|should|go|will|be)\s+(?:(?:to|go|will|dey|be|can)\s+)*|make\s+(?:e|it|you|the\s+app|this\s+app|taskiem)\s+(?:(?:dey|go|always)\s+)*|(?:set|put|build|create|make)\s+(?:something|am|it|one|an?\s+automation)\s+(?:up\s+)?(?:that|to|wey|which)\s+(?:(?:to|go|will|dey|can)\s+)*)(.+)$`)
	loSetSo   = regexp.MustCompile(`(?i)^(?:(?:i\s+want\s+to|can\s+(?:i|we|you))\s+)?(?:set|make|fix)\s+(?:it|this|am|things?)\s+(?:up\s+)?so\s+(?:that\s+)?((?:whenever|when|every|each|once|if|any\s?time)\b.+)$`)
	loSentMe  = regexp.MustCompile(`(?i)\b(?:sent|emailed|texted|forwarded)\s+to\s+(?:me|us)\b`)
	loVerb    = regexp.MustCompile(`(?i)^(send|remind|email|text|tell|check|post|share|notify|alert|message|show|report|warn)(?:s|ing)?\b`)
	loRemind  = regexp.MustCompile(`(?i)^(?:(?:say|that|to|about|of)\s+)?(?:make\s+(?:i|we)\s+|(?:i|we)\s+(?:(?:need|have|want|wan|must|should|go|suppose|supposed|gats|got)\s+(?:to\s+)?)|to\s+)?`)

	loNewOne = regexp.MustCompile(`(?i)\b(?:new|another|one\s+more|one|my|our)\s+(?:new\s+|small\s+)?` + loNew + `\b`)
	loGetIn  = regexp.MustCompile(`(?i)\b(?:access|log\s?in|own\s+account|join|invit\w+|on\s?board|(?:to|on|in|into|inside|for)\s+(?:the|my|our|this)\s+(?:team|app|system|thing)|put\s+(?:am|her|him|them)|(?:sign|set)\s+(?:am|her|him|them)\s+up|add\s+(?:her|him|them|am)|use\s+(?:the|this)\s+app|on\s+(?:here|taskiem))\b`)
	loAccess = regexp.MustCompile(`(?i)\b(?:(?:his|her|their)\s+own\s+(?:log\s?in|access|account)|needs?\s+(?:access|(?:an?\s+)?log\s?in)|send\s+(?:an?\s+|the\s+)?invit\w+)\b`)
	loNotIn  = regexp.MustCompile(`(?i)\b(?:sold|bought|buys?|paid|owes?|owing|spent|order|invoice|customer|payroll|salary|list)\b`)
)

// loose are the shapes tried when none of officeShapes is the sentence.
var officeLoose = []officeShape{
	// Payroll.
	ofSay(`(?:who|which\s+staff|which\s+people)(?:\s+and\s+who|\s+all)?\s+(?:(?:dey|is|are|do|does|we|i|all|currently|now)\s+)*(?:collect(?:s|ing)?|earn(?:s|ing)?|get(?:s|ting)?|receiv(?:e|es|ing)|on|in|pay(?:ing)?)\s+(?:(?:a|the|my|our)\s+)?`+loPay+`(?:\s+.{1,30})?`, "payroll team", "read", "pay.payroll"),
	{re: ofRe(`how\s+(?:(?:do|can|will|does|go)\s+)?(?:person|somebody|someone|people|they|she|he|my\s+\w+|staff)\s+(?:(?:go|can|fit|take|do|will)\s+)*(?:join|enter|get\s+(?:in|on|access))\b.*`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeHow, Sure: true}, true
	}},
	{re: ofRe(`(?:add|put|include|register|enter)\s+(.+?)\s+(?:to|on|in|into|inside|for)\s+(?:(?:the|my|our)\s+)?` + loPay + `(?:[\s,]+.*?` + ofMoney + `.*)?`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1])
		k, _ := saidKobo(m[2])
		return officeSaid{Do: officePay, Who: who, Kobo: k, Say: "add " + who + " to payroll", Sure: true}, ok
	}},
	{re: ofRe(`(?:give|add|dash|pay)\s+(.+?)\s+` + ofMoney + `\s+(?:extra|on\s+top|join|more)(?:\s+(?:on|to|for|join)\s+` + loHis + `\s+(?:salary|pay|money))?` + loMonth), to: loPaid(1, 2, "bonus")},
	{re: ofRe(`(?:give|add|dash|pay)\s+(.+?)\s+(?:an?\s+)?extra\s+` + ofMoney + loMonth), to: loPaid(1, 2, "bonus")},
	{re: ofRe(`(.+?)\s+(?:(?:don|has|have)\s+)?(?:took|take|collect(?:ed)?|got|get)\s+(?:an?\s+)?(?:advance\s+of\s+` + ofMoney + `|` + ofMoney + `\s+(?:as\s+)?(?:an?\s+)?advance)\b.*\b(?:subtract|comot|remove|deduct|minus|take)\s+(?:it|am|that)\b.*`), to: func(m []string) (officeSaid, bool) {
		n, ok := loPaid(1, 2, "deduct")([]string{"", m[1], m[2] + m[3]})
		n.Say += " for advance"
		return n, ok
	}},
	{re: ofRe(`(?:add|join|put)\s+(?:an?\s+extra\s+)?` + ofMoney + `(?:\s+extra)?\s+(?:to|for|join|on|inside)\s+(.+?)(?:'s|s')?\s+(?:salary|pay|wages|money)` + loMonth), to: loPaid(2, 1, "bonus")},
	{re: ofRe(`(?:remove|deduct|cut|comot|take|minus|hold)\s+` + ofMoney + `\s+(?:out\s+of|out\s+from|from|for|inside|off|on)\s+(.+?)(?:'s|s')?\s+(?:salary|pay|wages|money)` + loMonth), to: loPaid(2, 1, "deduct")},
	{re: ofRe(`(?:cut|reduce|deduct)\s+(.+?)(?:'s|s')?\s+(?:salary|pay|wages)\s+(?:by|with)\s+` + ofMoney + loMonth), to: loPaid(1, 2, "deduct")},
	ofSay(`(?:(?:let's|let\s+us|make\s+we|time\s+to|i\s+want\s+to|we\s+(?:need|have)\s+to)\s+)?pay\s+(?:everybody|everyone|all\s+(?:of\s+)?(?:them|dem|(?:the|my|our)\s+\w+|staff|workers)|(?:the|my|our)\s+(?:staff|workers|boys|girls|people|team))(?:\s+`+loHis+`)?(?:\s+(?:money|salary|salaries|pay|wages))?`+loMonth, "payroll", "read", "pay.payroll"),
	ofPaidOut(`how\s+much\s+(?:did|have|has)\s+(?:i|we)\s+(?:don\s+)?(?:pay|paid|spend|spent)\s+(?:as|for|on|in)\s+(?:the\s+|my\s+|our\s+|staff\s+)*(?:salary|salaries|wages|payroll|staff)`),
	ofPaidOut(`(?:who|which\s+staff)(?:\s+and\s+who|\s+all)?\s+(?:(?:has|have|don|did)\s+)*(?:been\s+paid|(?:collect(?:ed)?|gotten|got|get|receive[d]?)\s+(?:` + loHis + `\s+)?(?:pay|salary|salaries|wages))`),
	ofSay(`(?:who|which\s+staff)(?:\s+and\s+who|\s+all)?\s+(?:(?:has|have|don|did)\s+)*(?:been\s+paid|(?:collect(?:ed)?|gotten|got|get|receive[d]?)\s+(?:`+loHis+`\s+)?(?:pay|salary|salaries|wages))(?:\s+.{1,20})?|(?:have|has|did)\s+(?:i|we)\s+(?:don\s+)?(?:paid|pay)\s+(?:everybody|everyone|all\s+(?:the\s+|my\s+)?staff|the\s+(?:staff|workers))(?:\s+.{1,20})?`, "payments made this week", "read", "pay.list"),
	{re: ofRe(`(?:(?:has|have|did|is)\s+)?(.+?)\s+(?:don\s+)?(?:been\s+paid|(?:collect(?:ed)?|got|gotten|get|receive[d]?)\s+(?:` + loHis + `\s+)?(?:pay|salary|money|wages))(?:\s+.{1,20})?`), asks: true, to: loTeam(officeWhoPaid, 1)},

	// At work.
	ofSay(`(?:(?:i|we)\s+)?(?:(?:just|don|have|finally)\s+)*(?:got|come|came|get)\s+in`+loNow+`|(?:i|we)(?:'ve|'m)?\s+(?:(?:just|don|have|now|dey|am|are)\s+)*(?:reach(?:ed)?|arriv(?:e|ed)|land(?:ed)?|got\s+to|get\s+to|resumed?|resuming|start(?:ed|ing)?)(?:\s+(?:to|at|for))?\s+`+loWhere+loNow+`|(?:i'm|i\s+am|i\s+dey)\s+(?:now\s+)?(?:(?:at|in|for|around|inside)\s+)?`+loWhere+loNow+`|(?:sign|clock|mark|check)\s+me\s+in`+loNow+`|(?:mark|write|put|note)\s+(?:(?:am|it|down)\s+)*(?:say|that)\s+i\s+(?:(?:don|have|just)\s+)*(?:reach(?:ed)?|resumed?|come|arrived?)`+loNow+`|(?:start|begin)\s+my\s+(?:day|work|shift)`+loNow, "clock in", "waiting", ""),
	ofSay(`(?:i|we)(?:'ve|'m|'re)?\s+(?:(?:am|are|dey|don|have|wan|want\s+to|just|now)\s+)*(?:comot|(?:go(?:ing)?|head(?:ing)?|off)\s+(?:home|house)|clos(?:e|ed|ing)|leav(?:e|ing)|knock(?:ing|ed)?\s+off|sign(?:ing)?\s+out|clock(?:ing)?\s+out|finish(?:ed)?\s+(?:my\s+)?(?:shift|work))(?:\s+(?:(?:from|for)\s+)?`+loWhere+`)?`+loNow+`|(?:mark|write|put|note)\s+(?:(?:am|it|down)\s+)*(?:say|that)\s+i\s+(?:(?:don|have|just)\s+)*(?:closed?|comot|leave|left|go)`+loNow+`|(?:my|our)\s+shift\s+(?:(?:don|is|has)\s+)*(?:end(?:ed)?|over|finish(?:ed)?|done)`+loNow, "clock out", "waiting", ""),
	ofSay(`who(?:\s+and\s+who|\s+all)?\s+(?:(?:dey|is|are|don|has|have|all)\s+)*(?:(?:at|for|in|inside|on)\s+)?(?:`+loWhere+`|come|came|resumed?|reach(?:ed)?|around)`+loNow, "who is in", "read", ""),
	{re: ofRe(`(?:(?:has|have|did|is|don)\s+)?(.+?)\s+(?:(?:don|has|dey)\s+)*(?:come|came|resumed?|reach(?:ed)?|arrived?|show(?:ed|n)?\s+up|clock(?:ed)?\s+in|(?:at|in|for)\s+` + loWhere + `)(?:\s+(?:in|to|for|` + loWhere + `))*` + loNow), asks: true, to: loTeam(officeWhoIn, 1)},
	{re: ofRe(`(?:(?:i'm|i\s+am|i\s+dey|i\s+wan|i\s+want\s+to|let\s+me|we're)\s+)?hand(?:ing)?\s*(?:over\s+)?(?:(?:my|the|this)\s+)?(?:(?:shift|till|shop|counter|cash)\s+)?(?:over\s+)?(?:to|give)\s+(.+)|(.+?)\s+(?:is\s+taking|go\s+take|will\s+take|dey\s+take|is\s+to\s+take)\s+over(?:\s+(?:from\s+me|my\s+shift|the\s+shift|the\s+till))*`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1] + m[2])
		return officeSaid{Do: officeHandover, Who: who, Sure: strings.HasPrefix(strings.ToLower(m[0]), "hand") || m[1] != ""}, ok
	}},

	// Reminders to oneself.
	{re: ofRe(`(?:(?:no|don'?t|do\s+not|never|please\s+don't)\s+(?:let|make)\s+me\s+(?:to\s+)?forget|make\s+i\s+no\s+forget|help\s+me\s+(?:to\s+)?remember|i\s+(?:must|should)\s*n[o']t\s+forget|make\s+you\s+(?:dey\s+)?(?:remind\s+me|tell\s+me\s+(?:to|make\s+i))|(?:you\s+(?:go|should|can|fit)\s+)(?:dey\s+)?remind\s+me|(?:remind|nudge)\s+me|i\s+(?:want|need)\s+you\s+to\s+(?:remind|nudge)\s+me)\s+(.+)`), to: loRemindTo},
	{re: ofRe(`(?:(?:i|we)\s+(?:need|want)\s+)?(?:give\s+me\s+|set\s+(?:me\s+)?)?(?:an?\s+)(?:small\s+)?(?:nudge|reminder|alert|alarm)\s+((?:every|each|at|by|on|for|to|about|tomorrow|today|this|in|daily|before)\b.+)`), to: loRemindTo},
	ofSay(`(?:what|which|wetin)(?:\s+(?:and|all)(?:\s+(?:what|wetin|which))?)?(?:\s+things)?\s+(?:(?:did|do|have|don)\s+)?i\s+(?:(?:have|don)\s+)?(?:ask(?:ed)?|tell|told|said|say|want)\s+(?:you\s+)?(?:(?:to|make\s+you)\s+)?(?:dey\s+)?remind\s+me(?:\s+.*)?|(?:what|wetin)\s+(?:are\s+you|you\s+dey|will\s+you|you\s+go)\s+remind(?:ing)?\s+me(?:\s+.*)?|(?:do\s+i\s+have\s+|is\s+there\s+|are\s+there\s+|i\s+get\s+)?any\s+reminders?(?:\s+.*)?|(?:which|what|how\s+many)\s+reminders?\s+.+`, "my reminders", "read", "saved.reminders"),
	{re: ofRe(`(?:that|the|my|this)\s+(?:(?:daily|weekly|morning|evening|night|\w+day|every\s?day)\s+)?reminder\s+(?:(?:for|to|about|of|on)\s+)(.+?)[,\s]+` + loYou + `(?:stop|cancel|remove|end|off|comot|delete)(?:\s+(?:it|am|that))?` + loNow), to: loStop},
	{re: ofRe(`(?:that|the|my|this)\s+(.+?)\s+reminder[,\s]+` + loYou + `(?:stop|cancel|remove|end|off|comot|delete)(?:\s+(?:it|am|that))?` + loNow), to: loStop},
	{re: ofRe(`(?:stop|no|don't|do\s+not)\s+(?:dey\s+)?(?:remind|reminding|disturb|disturbing|worry|worrying)\s+me\s+(?:again\s+)?(?:(?:to|about|of|for|say\s+make\s+i)\s+)?(.+?)`), to: loStop},
	{re: ofRe(`(?:(?:i|we)\s+)?(?:don't|no|do\s+not)\s+(?:need|want)\s+(?:the|that|my)\s+(.+?)\s+reminders?(?:\s+any\s?more)?|(?:cancel|stop|remove|delete|comot|off)\s+(?:the|that|my)\s+(.+?)\s+reminders?`), to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeStop, What: strings.TrimSpace(m[1] + m[2])}, true
	}},

	// Tasks.
	{re: ofRe(ofWe + `\s+(?:finish(?:ed)?|done|completed?|did|do)\s+(?:with\s+)?(?:the\s+|that\s+)?(.+?)\s+(?:(?:wey|that|which)\s+)?(?:you|oga|madam|boss|she|he|they|una)\s+(?:give|gave|assign(?:ed)?|ask(?:ed)?|tell|told|said|say)\s+(?:me|us)(?:\s+(?:to\s+do|make\s+i\s+do))?`), to: loDone},
	{re: ofRe(`(?:that|the)\s+(.+?),\s*(?:i|we)\s+(?:(?:don|have)\s+)+(?:do|done|finish(?:ed)?)\s+(?:am|it|with\s+it)(?:\s+finish)?`), to: loDone},
	{re: ofRe(`(?:i|we)(?:'ve|\s+(?:have|don))\s+(.+?)[,.\s]+` + loYou + `(?:tick|mark|cross|close)\s+(?:it|am|that|this)(?:\s+(?:off|out|done|as\s+(?:done|completed?)))*`), to: loDone},
	ofSay(`(?:(?:is\s+there|do\s+you\s+have|you\s+get|e\s+get)\s+)?any(?:thing)?\s+(?:(?:new|other|more)\s+)?(?:work|jobs?|tasks?|errands?|assignments?)(?:\s+dey)?\s+(?:for|waiting\s+for)\s+(?:me|us)(?:\s+.*)?|any(?:thing)?\s+(?:.{1,20}\s+)?(?:(?:left|leave|kept|keep|dey|waiting|pending|remain(?:ing)?)\s+(?:for\s+(?:me|us|my\s+side)|on\s+my\s+side))(?:\s+.*)?|(?:`+ofShow+`)?(?:all\s+)?my\s+(?:own\s+)?(?:jobs?|work|tasks?|duties|assignments?|to-?do(?:\s+list)?)(?:\s+(?:for\s+)?(?:today|tomorrow|this\s+\w+|the\s+(?:day|week)))?|(?:what|wetin)\s+(?:else\s+)?(?:(?:is|dey)\s+)?(?:remain(?:s|ing)?|left)\s+(?:for\s+(?:me|my\s+(?:side|hand|end|own))|on\s+my\s+(?:list|side))(?:\s+.*)?|(?:what|wetin)\s+(?:work\s+)?(?:am\s+i|i|should\s+i|do\s+i)\s+(?:supposed|suppose|meant|go|for|have|need)?\s*(?:to\s+)?do\b(?:\s+(?:today|now|next|this\s+\w+|for\s+today|tomorrow))*|(?:what|wetin)\s+(?:did|has|have)?\s*(?:oga|madam|my\s+boss|the\s+boss|they|anybody)\s+(?:give[n]?|leave|left|assign(?:ed)?)\s+(?:for\s+)?me(?:\s+.*)?`, "my tasks", "read", "staff.mine"),
	{re: ofRe(`(?:make|let)\s+(.+?)\s+(?:(?:be\s+the\s+one\s+to|be\s+the\s+one\s+who|dey|go|come|help\s+(?:me|us)(?:\s+to)?|to)\s+)*(.+)`), to: loTask(1, 2)},
	{re: ofRe(`(?:(?:i|we)\s+(?:want|need|wan|would\s+like|expect)\s+)?(.+?)\s+(?:to|gats(?:\s+to)?|make\s+(?:e|he|she|they))\s+(.+)`), to: loTask(1, 2)},
	{re: ofRe(`(.+?),\s*(?:please|abeg|you\s+should|make\s+you|you\s+(?:need|have)\s+to|kindly|help\s+me)\s+(.+)`), to: loTask(1, 2)},
	{re: ofRe(`(.+?)\s+(?:go|will)\s+(?:dey|be)\s+(.+)`), to: loTask(1, 2)},
	{re: ofRe(`(.+?),\s+((?:sweep|mop|clean|wash|count|arrange|pack|carry|deliver|offload|load|call|lock|open|close|check|collect|buy|cook|balance|restock|fill|follow|pick|take|go|bring|print|write|send|serve|iron|weigh|bag)\b.+)`), to: loTask(1, 2)},
	{re: ofRe(ofWe + `\s+(.+?)\s+finish`), to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeDone, What: strings.TrimSpace(m[1])}, true
	}},
	{re: ofRe(`(?:put|place)\s+(.+?)\s+(?:down\s+)?(?:for|on|in\s+charge\s+of)\s+(.+)`), to: loTask(1, 2)},
	{re: ofRe(`(?:(?:it's|it\s+is|na)\s+)?(.+?)(?:'s)?\s+(?:turn|job|duty|work)\s+(?:is\s+)?to\s+(.+)`), to: loTask(1, 2)},
	{re: ofRe(`(.+?)\s+(?:should|must|needs?\s+to|has\s+to|have\s+to|is\s+to|suppose(?:d)?\s+to)\s+(.+)`), to: loTask(1, 2)},

	// Lists.
	ofSay(`(?:which|what)(?:\s+kind\s+of|\s+all)?\s+lists?\s+.+|how\s+many\s+lists?\s+.+`, "all my lists", "read", "lists.all"),
	{re: ofRe(`(?:(?:make|create|start|open|set\s+up|do|give)\s+(?:me\s+)?)?(?:(?:an?\s+(?:new|fresh|separate)|another|one\s+(?:new|more))\s+(?:list|table|register))[\s,]+(?:(?:of|for|called|named|(?:and\s+)?(?:call|name)\s+(?:it|am))\s+)(.+)`), to: func(m []string) (officeSaid, bool) {
		what := regexp.MustCompile(`(?i)^(?:all\s+)?(?:my|our|the)\s+`).ReplaceAllString(strings.TrimSpace(m[1]), "")
		return officeSaid{Do: officeListNew, What: strings.TrimSpace(regexp.MustCompile(`(?i)\bwey\s+(?:dey\s+)?`).ReplaceAllString(what, "who ")), Sure: true}, true
	}},
	{re: ofRe(`(?:make|create|start|open|begin)\s+(?:me\s+)?(?:one\s+)?(?:list|table|register)\s+(?:of|for|called|named)\s+(.+)`), to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeListNew, What: regexp.MustCompile(`(?i)\bwey\s+(?:dey\s+)?`).ReplaceAllString(strings.TrimSpace(m[1]), "who "), Sure: true}, true
	}},
	{re: ofRe(`who(?:\s+and\s+who|\s+all)?\s+(?:dey|is|are)\s+(?:for|in|on|inside)\s+(?:(?:that|the|my|our)\s+)?(.+?)(?:\s+(?:people|own|list|table|register))*`), asks: true, to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeListSee, What: strings.TrimSpace(m[1])}, true
	}},
	{re: ofRe(`(?:add|put|include|join|enter|write)\s+(.+?)\s+(?:to|in|into|inside|on|for|join)\s+(?:(?:that|the|my|our|this)\s+)?(.+?)(?:\s+(?:people|own|one|list|table|register|side))*`), to: loListAdd},
	{re: ofRe(`(.+?)[,\s]+(?:join|add|put|include|write)\s+(?:them|it|am|these|both|this|dem)\s+(?:to|in|into|inside|on|for)\s+(?:(?:that|the|my|our|this)\s+)?(.+?)(?:\s+(?:people|own|one|list|table|register))*`), to: loListAdd},
	{re: ofRe(`(?:` + ofShow + `|open\s+)(?:(?:everybody|everyone|who\s+(?:is|dey))\s+(?:in|inside|on|for)\s+)?(?:(?:that|the|my|our|this|all\s+the|all\s+my)\s+)?(.+?)(?:\s+(?:people|own|list|table|register))*`), asks: true, to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeListSee, What: strings.TrimSpace(m[1])}, len(strings.Fields(m[1])) <= 5
	}},

	// Things kept.
	{re: ofRe(`(?:` + ofShow + `|give\s+me\s+)(?:(?:that|the|this)\s+)?` + loField + `\s+(?:of|for)\s+(.+)`), asks: true, to: func(m []string) (officeSaid, bool) {
		of, ok := officeWhose(m[2])
		return officeSaid{Do: officeDetail, Who: of, Field: officeDetailOf(m[1]), Sure: true}, ok
	}},
	{re: ofRe(`(?:` + ofShow + `|(?:give|bring|find|get)\s+(?:me\s+)?|where\s+(?:is|be)\s+)(.+?)\s+` + loField), asks: true, to: loDetail},
	{re: ofRe(`(.+?)\s+((?:account|phone|whatsapp)\s+(?:number|details?))`), asks: true, to: loDetail},
	{re: ofRe(`(?:save|keep|note|write)\s+(?:this|it|am|that)(?:\s+(?:one|down|address|number|for\s+(?:me|us)))*[\s,:]+(.+?)(?:'s)?\s+(?:(?:dey\s+)?(?:stays?|lives?)|(?:house|address)\s+(?:is|na|dey))\s+(?:(?:at|for|na)\s+)?(.{6,})`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1])
		return officeSaid{Do: officeSave, Who: who, Field: "address", What: strings.Trim(m[2], " ,."), Sure: true}, ok
	}},
	{re: ofRe(`(?:save|keep|store|write\s+down|note(?:\s+down)?)\s+(.+?)(?:'s|s')\s+(?:new\s+|other\s+|correct\s+)?` + loField + `(?:\s+(?:down|somewhere))?`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1])
		return officeSaid{Do: officeSaveWhat, Who: who, Field: officeDetailOf(m[2]), Sure: true}, ok
	}},
	{re: ofRe(`(?:send|give|share|forward|drop)\s+(.+?)\s+(?:my|our|the)\s+(?:(?:shop|business|company|store)(?:'s)?\s+)?` + loField + `|(?:send|give|share|forward|drop)\s+(?:my|our|the)\s+(?:(?:shop|business|company|store)(?:'s)?\s+)?` + loField + `\s+(?:to|give|for|with)\s+(.+)`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1] + m[4])
		return officeSaid{Do: officeShare, Who: who, Field: officeDetailOf(m[2] + m[3]), Sure: true}, ok
	}},
	{re: ofRe(`when\s+(?:(?:is|will|does|do|go|are)\s+)?(?:my|our|the)\s+(.+?)\s+(?:(?:going\s+to|go|gonna|set\s+to|supposed\s+to|to)\s+)?(?:expir(?:e|es|ing)|run\s+out|finish|end|due(?:\s+for\s+renewal)?)|(?:has|is|don)\s+(?:my|our|the)\s+(.+?)\s+(?:don\s+)?(?:expired?|run\s+out)`), asks: true, to: func(m []string) (officeSaid, bool) {
		what := strings.TrimSpace(m[1] + m[2])
		return officeSaid{Do: officeExpires, What: what, Sure: true}, !regexp.MustCompile(`(?i)\b(?:invoice|order|booking|bill|plan|subscription|stock|payment|debt|minutes?)\b`).MatchString(what)
	}},

	// The account.
	{re: ofRe(`(?:switch|change|move|carry|take|go)\s+(?:me\s+)?(?:over\s+)?(?:(?:to|go|into)\s+)+(?:(?:my|our|the)\s+)?(?:other|second|next)\s+(?:business|shop|store|company|account|branch)(?:\s+.*)?`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeSwitch, Sure: true}, true
	}},
	{re: ofRe(`(?:(?:(?:can|could|will)\s+)?(?:you|make\s+you)\s+)?(?:(?:fit|can|go|dey|start|now)\s+)*(?:speak(?:ing)?|talk(?:ing)?|yarn(?:ing)?|reply(?:ing)?|answer(?:ing)?|blow)\s+(?:(?:to|with|me|us|in|for)\s+)*(english|pidgin|hausa|yoruba|igbo)(?:\s+.{1,20})?|(?:i|we)\s+(?:prefer|understand)\s+(english|pidgin|hausa|yoruba|igbo)(?:\s+(?:better|more|pass))*`), asks: true, to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeLang, What: strings.ToLower(m[1] + m[2]), Sure: true}, true
	}},
	ofSay(`(?:which|what|wetin\s+be)\s+(?:kind\s+(?:of\s+)?)?(?:my\s+|our\s+)?(?:plan|package|subscription)(?:\s+.{1,40})?|when\s+(?:does|is|will|go)\s+(?:my|our)\s+(?:taskiem\s+)?(?:plan|subscription|package)\b.*`, "plan", "read", "account.plan"),
	ofSay(`(?:how\s+(?:many|much)|wetin\s+remain\s+for)\s+(?:my\s+)?(?:voice\s+(?:minutes?|time|note)|minutes?|talk\s+time|recording\s+time)(?:\s+.*)?`, "voice minutes", "read", ""),
	{re: ofRe(`(?:what|wetin)\s+(?:(?:else|all|exactly|other\s+things?|(?:sort|kind|type)s?\s+of\s+things?)\s+)?(?:can|fit|does|do|will|are|is)?\s*(?:this|the|dis|you|taskiem)\s*(?:app|thing)?\s*(?:(?:fit|able\s+to|can|dey|even|help\s+(?:me|us)(?:\s+to)?)\s+)*(?:do|help|handle)(?:\s+.*)?|how\s+(?:can|fit|does)\s+(?:you|this\s+app|the\s+app|taskiem)\s+(?:fit\s+)?(?:help|work)(?:\s+.*)?`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeCan, Sure: true}, true
	}},

	// Automations.
	{re: ofRe(`(?:run|start|do|trigger|fire|send)\s+(?:(?:the|that|my|our|this)\s+)?(.+?)(?:\s+(?:thing|one|own|automation|workflow))*` + loNow), to: loAuto(officeRun)},
	{re: ofRe(`(?:stop|pause|off|turn\s+off|switch\s+off|hold|suspend|cancel)\s+(?:(?:the|that|this|my|our|those)\s+)?(.+?)(?:\s+(?:thing|one|own|automation|workflow))*(?:\s+(?:for\s+now|now|first|small|till\s+.+|until\s+.+))*`), to: loAuto(officeEnd)},
	{re: ofRe(`(?:(?:did|has|have|don|is|was)\s+)?(?:(?:the|my|that|this|our)\s+)?(.+?)(?:\s+(?:thing|one|automation|workflow))*[,\s]+(?:e\s+|it\s+)?(?:don\s+|dey\s+|been\s+|get\s+)?(?:run(?:ning)?|go(?:ne)?(?:\s+out)?|went(?:\s+out)?|work(?:ed|ing)?|sen[dt]|fired?|start(?:ed)?)(?:\s+.{1,25})?`), asks: true, to: loAuto(officeRan)},
	ofSay(`.*\b(?:automations?|automatic\s+(?:\w+\s+){0,2}(?:one|thing))\b.*\b(?:run|ran|work(?:ed|ing)?|go|went|fail(?:ed)?|happen(?:ed)?|today|yesterday|this\s+morning)\b.*`, "status", "read", autoStatus),
}

func loTask(who, what int) func(m []string) (officeSaid, bool) {
	return func(m []string) (officeSaid, bool) {
		named, do := officeNot(m[who], m[what])
		w, ok := officeWho(named)
		// "Tunde will be late today", "let Tunde go home": told, not given.
		return officeSaid{Do: officeTask, Who: w, What: do}, ok && do != "" && !ofNoWork.MatchString(do) && !ofNoTask.MatchString(do) && !ofMoneyTalk.MatchString(loBooks.ReplaceAllString(do, ""))
	}
}

func loTeam(do string, who int) func(m []string) (officeSaid, bool) {
	return func(m []string) (officeSaid, bool) {
		w, ok := officeWho(m[who])
		return officeSaid{Do: do, Who: w}, ok
	}
}

// loPaid is a bonus or money taken off someone's pay; only of one of the
// staff ("give Bisi 5,000 extra" may be a customer).
func loPaid(who, amount int, kind string) func(m []string) (officeSaid, bool) {
	return func(m []string) (officeSaid, bool) {
		w, ok := officeWho(m[who])
		k, money := saidKobo(m[amount])
		say := "give " + w + " " + saidNaira(k) + " bonus"
		if kind == "deduct" {
			say = "deduct " + saidNaira(k) + " from " + w
		}
		return officeSaid{Do: officePay, Who: w, Kobo: k, Say: say}, ok && money
	}
}

func loDone(m []string) (officeSaid, bool) {
	what := strings.TrimSpace(m[1])
	return officeSaid{Do: officeDone, What: what, Sure: true}, what != "" && !loFig.MatchString(what)
}

// loDetail is a detail asked for with no "'s": sure when it is a number
// kept for someone, whose else is looked for among the staff.
func loDetail(m []string) (officeSaid, bool) {
	whose := regexp.MustCompile(`(?i)^(?:(?:that|this|the|our|my)\s+)+(\S)`).ReplaceAllString(m[1], "$1")
	n, ok := ofDetail([]string{"", whose, m[2]})
	n.Sure = n.Sure || n.Who != "" && len(strings.Fields(m[2])) == 2
	return n, ok
}

func loStop(m []string) (officeSaid, bool) {
	return officeSaid{Do: officeStop, What: strings.TrimSpace(m[1]), Sure: true}, true
}

func loRemindTo(m []string) (officeSaid, bool) {
	what := strings.TrimSpace(m[1])
	if regexp.MustCompile(`(?i)^(?:when|if|whenever|once|who|what|how|as\s+soon)\b`).MatchString(what) {
		return officeSaid{}, false
	}
	return officeSaid{Do: officeRemind, What: what, Sure: true}, true
}

// notMonthly is what a monthly reminder is about, without how often.
func notMonthly(what string) string {
	what = strings.Trim(strings.Join(strings.Fields(loMonthly.ReplaceAllString(what, " ")), " "), " ,")
	return strings.TrimSpace(remindLead.ReplaceAllString(loRemind.ReplaceAllString(what, ""), ""))
}

func loListAdd(m []string) (officeSaid, bool) {
	what, list := strings.Trim(m[1], " ,"), strings.TrimSpace(m[2])
	sure := regexp.MustCompile(`(?i)\b(?:list|table|register)$`).MatchString(m[0])
	return officeSaid{Do: officeListAdd, Who: what, What: list, Sure: sure}, !regexp.MustCompile(`^\d`).MatchString(what) && len(strings.Fields(what)) <= 8 && !ofNotList.MatchString(list)
}

func loAuto(do string) func(m []string) (officeSaid, bool) {
	return func(m []string) (officeSaid, bool) {
		what := strings.TrimSpace(m[1])
		return officeSaid{Do: do, What: what}, what != "" && len(strings.Fields(what)) <= 6
	}
}

// loClock writes an hour said in words as a time: "by four" is "at 4".
func loClock(t string) string {
	t = loOclock.ReplaceAllStringFunc(t, func(s string) string { return loSmall[strings.ToLower(strings.Fields(s)[0])] + " o'clock" })
	return loHours.ReplaceAllStringFunc(t, func(s string) string {
		m := loHours.FindStringSubmatch(s)
		return "at " + loSmall[strings.ToLower(m[1])] + m[2]
	})
}

// officeWays are the ways a sentence is tried: without the words around
// it, and with a time said first put after it.
func officeWays(text string) []string {
	t := strings.TrimSpace(voiceCurly.Replace(text))
	t, asks := strings.CutSuffix(t, "?")
	for {
		next := loHere.ReplaceAllString(loLead.ReplaceAllString(t, ""), "")
		if bare := loTail.ReplaceAllString(next, ""); strings.TrimSpace(bare) != "" {
			next = bare
		}
		if next == t || strings.TrimSpace(next) == "" {
			break
		}
		t = next
	}
	if t = loClock(t); asks {
		t += "?"
	}
	out := []string{t}
	if m := loWhen.FindStringSubmatch(t); m != nil && len(m[len(m)-1]) > 6 {
		out = append(out, strings.TrimRight(m[len(m)-1], " .!")+" "+strings.Trim(m[1], " ,"))
	}
	return out
}

// readOfficeWide reads a sentence said aloud, as it is and then in every
// other way it may be meant, the likeliest first. A part of it may be left
// out (a reason, a greeting); aside reports whether one says nothing by
// itself, and is asked of each part left out.
func readOfficeWide(text string, aside func(string) bool) []officeSaid {
	if strings.Contains(strings.TrimSpace(text), "\n") || strings.Contains(text, "@") {
		return nil
	}
	var out []officeSaid
	add := func(n officeSaid) {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	read := func(t, left string) {
		n := len(out)
		if one, ok := readOffice(t); ok {
			add(one)
		}
		for _, one := range officeLooser(t) {
			add(one)
		}
		for i := n; i < len(out); i++ {
			// "there is rice coming, let Tunde receive it": what "it" is.
			if left != "" && out[i].Do == officeTask && loIt.MatchString(out[i].What) {
				out[i].What = left + ": " + out[i].What
			}
		}
	}
	for _, t := range officeWays(text) {
		read(t, "")
	}
	for _, t := range officeWays(text) {
		cuts := loCut.FindAllStringIndex(t, -1)
		for i := len(cuts) - 1; i >= 0; i-- {
			if left := strings.Trim(t[cuts[i][1]:], " .,!"); aside(left) {
				part := t[:cuts[i][0]]
				if t[cuts[i][0]] == '?' {
					part += "?"
				}
				read(part, "")
			}
		}
		for _, at := range cuts {
			if left := strings.Trim(t[:at[0]], " .,!"); aside(left) {
				for _, w := range officeWays(t[at[1]:]) {
					// "Tunde tried well, add 5,000 bonus for him": who that is.
					if who := loNamed.FindString(left); who != "" && loFig.MatchString(voiceToRead(w)) {
						if named := loHim.ReplaceAllString(w, "${1}"+who); named != w {
							read(named, "")
						}
					}
					read(w, left)
				}
			}
		}
	}
	return out
}

// officeLooser reads a sentence, with nothing around it, by the looser
// shapes.
func officeLooser(text string) []officeSaid {
	t := everydayTidy(text)
	if ofAskMe.MatchString(text) {
		t = ofAskMeLead.ReplaceAllString(strings.TrimSuffix(t, "?"), "")
	}
	var out []officeSaid
	if m := loBuildBy.FindStringSubmatch(t); m != nil && loEach.MatchString(m[1]) && loVerb.MatchString(m[1]) {
		return append(out, officeSaid{Do: officeBuild, What: loVerb.ReplaceAllString(m[1], "$1"), Sure: true})
	}
	if m := loSetSo.FindStringSubmatch(t); m != nil {
		return append(out, officeSaid{Do: officeBuild, What: strings.TrimSuffix(m[1], "?"), Sure: true})
	}
	if loSentMe.MatchString(t) && loEach.MatchString(t) {
		return append(out, officeSaid{Do: officeBuild, What: t, Sure: true})
	}
	if (loAccess.MatchString(t) || loNewOne.MatchString(t) && loGetIn.MatchString(t)) && !loNotIn.MatchString(t) && !loFig.MatchString(t) {
		return append(out, officeSaid{Do: officeHow, Sure: true})
	}
	if rest := ofWish.ReplaceAllString(t, ""); rest != t && strings.TrimSpace(rest) != "" {
		t = rest
	}
	asks := strings.HasSuffix(t, "?")
	t = strings.TrimSpace(strings.TrimSuffix(t, "?"))
	for _, sh := range officeLoose {
		if asks && !sh.asks {
			continue
		}
		if m := sh.re.FindStringSubmatch(t); m != nil {
			if n, ok := sh.to(m); ok {
				out = append(out, n)
			}
		}
	}
	return out
}

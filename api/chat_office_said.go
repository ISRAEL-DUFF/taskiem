package api

// How people say what they want of their staff, the payroll, their lists,
// the things they keep, their automations, their account and any page of
// Taskiem (docs/spec/voice.md §46, VT7): "tell Tunde to sweep the shop
// before 8am", "remind me to call Bisi tomorrow at 10", "who is on
// payroll", "open settings". Only read here; who and what is meant is
// found in chat_office_find.go.

import (
	"regexp"
	"slices"
	"strings"
)

// officeSaid is what a sentence says.
type officeSaid struct {
	Do string
	// Who is a person as named, What the thing: what is to be done, a list,
	// an automation, a detail's name.
	Who, What string
	Kobo      int64
	Phone     string
	Role      string
	// Field is the detail asked for or kept: "address", "account number".
	Field string
	// Say is the chat's own command, whole.
	Say, Kind, Action string
	// Page is one of officePages.
	Page string
	// Sure: it can be of nothing else. Else it is one only when what it
	// names is found.
	Sure bool
}

const (
	officeSay      = "say"
	officeTask     = "task"
	officeRemind   = "remind"
	officeStop     = "stopremind"
	officeDone     = "done"
	officeInvite   = "invite"
	officeHow      = "howinvite"
	officeHandover = "handover"
	officePay      = "payroll" // one of payroll's own commands
	officeListNew  = "listnew"
	officeListAdd  = "listadd"
	officeDetail   = "detail"
	officeExpires  = "expires"
	officeSave     = "save"
	officeShare    = "share"
	officeRun      = "autorun"
	officeEnd      = "autostop"
	officeBuild    = "autobuild"
	officeLink     = "paylink"
	officeRefund   = "refund"
	officeMessage  = "message"
	officePage     = "page"
	officeNever    = "never" // done on its page only (D5)
	officeSignIn   = "signin"
	officeSwitch   = "switch"
	officeLang     = "language"
	officeCan      = "cando"
	officeAll      = "everyone" // words to every customer at once
	officeHuman    = "human"    // someone to speak to
)

const (
	ofMoney = `((?:₦|n|ngn\s?)?\d[\d,]*(?:\.\d+)?\s?[km]?)(?:\s*(?:naira|bucks))?`
	ofWe    = `(?:i|we)(?:\s+(?:have|don|just|already|now))*(?:'ve|'m|'re|\s+am|\s+are|\s+dey)?(?:\s+(?:just|already|now|don))*`
	ofMy    = `(?:my|our|the|this|a)\s+`
	ofRole  = `(cashier|shift\s+manager|supervisor|manager|sales\s?(?:person|man|woman|girl|boy|rep|staff)?|viewer|operator|approver|builder|auditor|accountant|admin(?:istrator)?|owner|staff(?:\s+member)?|worker)`
	// ofField is a detail of a person or a thing kept in Saved.
	ofField = `(account\s+(?:number|details?|name)|bank\s+(?:account|details?)|phone(?:\s+number)?|number|address|email(?:\s+address)?|birthday|date\s+of\s+birth|meter(?:\s+number)?|location|account)`
	ofPay   = `(?:payroll|salary|salaries|wages)`
	ofMonth = `(?:this\s+month|(?:january|february|march|april|may|june|july|august|september|october|november|december|jan|feb|mar|apr|jun|jul|aug|sept?|oct|nov|dec)(?:\s+\d{4})?)`
	ofShow  = `(?:(?:(?:give|send|tell|let|read)\s+(?:me|us)|show(?:\s+(?:me|us))?)(?:\s+(?:see|know))?\s+|(?:see|view|check|list|find|get|look\s+up|what(?:'s|\s+is|\s+are|\s+be)|wetin\s+(?:be|is))\s+)`
)

func ofRe(s string) *regexp.Regexp { return regexp.MustCompile(`(?i)^(?:` + s + `)$`) }

type officeShape struct {
	re *regexp.Regexp
	to func(m []string) (officeSaid, bool)
	// asks: may be a question.
	asks bool
}

func ofSay(re, say, kind, action string) officeShape {
	return officeShape{re: ofRe(re), asks: kind == "read", to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeSay, Say: say, Kind: kind, Action: action, Sure: true}, true
	}}
}

// ofTask is a thing for someone to do.
func ofTask(re string, who, what int, sure bool) officeShape {
	return officeShape{re: ofRe(re), to: func(m []string) (officeSaid, bool) {
		named, do := officeNot(m[who], m[what])
		w, ok := officeWho(named)
		// "tell Ada to pay me", "ask Bola to send the money": of a debt.
		return officeSaid{Do: officeTask, Who: w, What: do, Sure: sure && !ofMoneyTalk.MatchString(do)}, ok && do != "" && !ofNoTask.MatchString(do)
	}}
}

var (
	ofNotTo  = regexp.MustCompile(`(?i)^(.+?)\s+(not|never)$`)
	ofNotDo  = regexp.MustCompile(`(?i)^(not|never)\s+(?:to\s+|be\s+)?(\S.*)$`)
	ofNoWork = regexp.MustCompile(`(?i)^(?:be\s+)?(?:(?:late|absent|sick|busy|away)\b|(?:home|off|in|out|back|here|there|fine|ok|okay|free|around)(?:\s+(?:today|tomorrow|now|early|on\s+\w+|next\s+\w+))*$)`)
)

// officeNot is who is told, and what, when it is what not to do: "tell
// Tunde not to open the shop".
func officeNot(who, what string) (string, string) {
	what = strings.Trim(strings.TrimSpace(what), " ,.:;")
	no := ""
	if m := ofNotTo.FindStringSubmatch(strings.TrimSpace(who)); m != nil {
		who, no = m[1], strings.ToLower(m[2])
	} else if m := ofNotDo.FindStringSubmatch(what); m != nil {
		no, what = strings.ToLower(m[1]), m[2]
	}
	switch no {
	case "not":
		what = "do not " + what
	case "never":
		what = "never " + what
	}
	return who, what
}

// ofNever is what is done on its page only, never by voice (D5).
func ofNever(re, page string) officeShape {
	return officeShape{re: ofRe(re), to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeNever, Page: page, Sure: true}, true
	}}
}

var (
	ofMoneyTalk = regexp.MustCompile(`(?i)\b(?:pay|owe|owes|owing|refund|balance|transfer)\b|\b(?:send|bring|give)\s+(?:me\s+|us\s+)?(?:the\s+|my\s+|our\s+)?money\b`)
	ofNoTask    = regexp.MustCompile(`(?i)^(?:me|us|him|her|them|it|that|you)\b`)
	ofNoWho     = regexp.MustCompile(`(?i)^(?:me|us|you|it|that|this|them|him|her|he|she|they|we|i|everyone|everybody|someone|somebody|anyone|anybody|nobody|people|who|what|please|taskiem|god|am|a|an|one|two|new|some|the|my|our|all|every|each|how|when|if|money|cash|stock)\b|\d|\b(?:and|to|for|with|be|dey|is|are|was|has|have|had|will|should|must|order|booking|delivery|invoice|shop|store)\b`)
	ofAnyRole   = regexp.MustCompile(`(?i)^(?:(?:the|any|my|our|a)\s+)` + ofRole + `$`)
	ofWish      = regexp.MustCompile(`(?i)^(?:(?:i|we)\s+(?:want|wan|wanna|need|would\s+like|like)(?:\s+(?:you\s+)?to)?|(?:i|we)'d\s+like\s+(?:you\s+)?to|(?:let's|let\s+us|help\s+(?:me|us)(?:\s+to)?|go\s+ahead\s+and|you\s+(?:can|should)|kindly))\s+`)
	ofAskMe     = regexp.MustCompile(`(?i)^(?:please\s+|pls\s+|abeg\s+)?(?:can|could|will|would)\s+(?:you|i|we)\b`)
	ofAskMeLead = regexp.MustCompile(`(?i)^(?:can|could|will|would)\s+(?:you|i|we)\s+(?:please\s+|kindly\s+|help\s+(?:me|us)\s+(?:to\s+)?)?`)
	ofDoing     = regexp.MustCompile(`(?i)^[a-z]+ing\b`)
	ofPeople    = regexp.MustCompile(`(?i)\b(?:customers?|clients?|members?|contacts?|people|guests?|vendors?|buyers?|subscribers?|tenants?|patients?|list|table|register|sheet)$`)
	ofNotList   = regexp.MustCompile(`(?i)\b(?:suppliers?|riders?|staff|team|payroll|order|cart|basket|bill|invoice|stock|shop|store|page|products?|menu|catalogue|debt|debtors?|sales?|expenses?|account|balance|tab)$`)
	ofGetsDone  = regexp.MustCompile(`(?i)^(?:it|that|this|everything|all|the\s+(?:sale|payment|transfer|order|delivery|booking))$`)
	ofVerb      = regexp.MustCompile(`(?i)^(?:send|remind|email|text|sms|tell|give|check|post|share|notify|alert|message|ask|show|report|whatsapp|warn|let)\b`)
	ofTicked    = regexp.MustCompile(`(?i)[,.\s]+(?:(?:so|abeg|please|and)\s+)*(?:you\s+(?:can|fit)\s+)?(?:tick|mark|cross|close)\s+(?:it|am|that|this)\b.*$`)
	ofGoing     = regexp.MustCompile(`(?i)\s+(?:going\s+to|go|gonna|set\s+to|supposed\s+to|about\s+to)$`)
	ofFigured   = regexp.MustCompile(`(?i)^(?:phone|number|bank|meter|account(?:\s+(?:number|details?))?$)`)
	ofPronouns  = regexp.MustCompile(`(?i)\b(she|he|they)(?:\s+is|\s+are|'s|'re)\b|\b(she|he|they)\b|\b(her|his|their)\b|\b(him|them)\b`)
)

// officeWho is a person's name as said, or "any cashier".
func officeWho(s string) (string, bool) {
	s = strings.Trim(strings.TrimSpace(s), " ,.:")
	if m := ofAnyRole.FindStringSubmatch(s); m != nil {
		return "any " + strings.Join(strings.Fields(strings.ToLower(m[1])), " "), true
	}
	for _, w := range []string{"my staff ", "our staff ", "my boy ", "my girl ", "staff ", "called ", "named "} {
		if len(s) > len(w) && strings.EqualFold(s[:len(w)], w) {
			s = strings.TrimSpace(s[len(w):])
		}
	}
	return s, s != "" && !strings.Contains(s, ",") && len(strings.Fields(s)) <= 4 && !ofNoWho.MatchString(s) && !nmNobody.MatchString(s)
}

// officeWhose is whose a detail is: "" for one's own.
func officeWhose(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || regexp.MustCompile(`(?i)^(?:my|our|the)$`).MatchString(s) {
		return "", true
	}
	s = regexp.MustCompile(`(?i)(?:'s|s')$`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`(?i)^(?:my|our|the)\s+`).ReplaceAllString(s, "")
	return s, s != "" && len(strings.Fields(s)) <= 4 && !ofNoWho.MatchString(s)
}

// officeDetail is the detail in the words Saved's questions have it.
func officeDetailOf(field string) string {
	f := strings.Join(strings.Fields(strings.ToLower(field)), " ")
	switch {
	case strings.HasPrefix(f, "account name"):
		return "account name"
	case strings.HasPrefix(f, "account"), strings.HasPrefix(f, "bank"):
		return "account number"
	case strings.HasPrefix(f, "phone"), f == "number":
		return "phone number"
	case strings.HasPrefix(f, "email"):
		return "email"
	case f == "location":
		return "address"
	case f == "date of birth":
		return "birthday"
	case strings.HasPrefix(f, "meter"):
		return "meter number"
	}
	return f
}

// officeRole is a role as the business gives it, "" when it is none.
func officeRole(s string) string {
	r := strings.Join(strings.Fields(strings.ToLower(s)), " ")
	switch {
	case r == "manager" || r == "supervisor" || r == "shift manager":
		return "shift manager"
	case strings.HasPrefix(r, "sales"):
		return "sales"
	case r == "accountant":
		return "auditor"
	case r == "administrator":
		return "admin"
	case strings.HasPrefix(r, "staff"), r == "worker":
		return ""
	}
	return r
}

// officeInviteOf reads someone to be brought in: their name, number and
// role, in any order.
func officeInviteOf(s string) (officeSaid, bool) {
	n := officeSaid{Do: officeInvite, Sure: true}
	if at := phoneInRe.FindStringIndex(s); at != nil {
		n.Phone = s[at[0]:at[1]]
		s = s[:at[0]] + " , " + s[at[1]:]
	}
	role := regexp.MustCompile(`(?i)[\s,]*\b(?:as|to\s+be|to\s+(?:my|our|the)|is)?\s*(?:(?:my|our|the|an?|new)\s+)*` + ofRole + `\b`)
	at := role.FindStringSubmatchIndex(s)
	if at == nil {
		return n, false
	}
	said := s[at[2]:at[3]]
	n.Role = officeRole(said)
	s = s[:at[0]] + " " + s[at[1]:]
	s = regexp.MustCompile(`(?i)\b(?:(?:his|her|their|the|with|phone|number|is|on|to\s+(?:my|our|the)\s+team|list)\b\s*)+|[,.:;]+`).ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return n, n.Phone != "" || n.Role == ""
	}
	who, ok := officeWho(s)
	n.Who = who
	return n, ok && !strings.HasPrefix(who, "any ")
}

var officeShapes = []officeShape{
	// Payroll: what needs a code is on its page only.
	ofNever(`(?:approve|lock|release|authori[sz]e|okay)\s+(?:(?:the|this|my|our)\s+)?(?:\w+\s+)?`+ofPay+`(?:\s+(?:and\s+pay|now|run))?`, "payroll"),
	ofSay(`(?:(?:pay|do|run|process|send|clear)\s+(?:(?:the|my|our|all|everybody's|everyone's)\s+)*(?:staff(?:'s|s')?\s+)?`+ofPay+`|pay\s+(?:(?:all|my|our|the)\s+)*(?:staff|workers|employees|team))(?:\s+(?:for\s+)?`+ofMonth+`)?`, "payroll", "read", "pay.payroll"),
	ofSay(`(?:`+ofShow+`)?(?:the\s+|my\s+|our\s+|this\s+month'?s\s+)*payroll(?:\s+for\s+(?:this\s+month|\w+))?|how\s+(?:is|far)\s+(?:the\s+)?payroll|how\s+much\s+is\s+(?:the\s+|my\s+|our\s+|this\s+month'?s\s+)*`+ofPay, "payroll", "read", "pay.payroll"),
	ofSay(`(?:who|which\s+staff)(?:\s+all)?(?:\s+(?:is|are|dey|be)|'s)\s+(?:on|in|for)\s+(?:(?:the|my|our)\s+)?`+ofPay+`|`+ofShow+`(?:me\s+)?(?:everyone|everybody|the\s+(?:people|staff)|people|staff)\s+on\s+(?:(?:the|my|our)\s+)?payroll|how\s+many\s+(?:people|staff|workers)\s+(?:are\s+)?(?:on|in)\s+(?:(?:the|my|our)\s+)?payroll|(?:the\s+)?payroll\s+(?:team|staff|people|list)`, "payroll team", "read", "pay.payroll"),
	{re: ofRe(`(?:add|put|include|register)\s+(.+?)\s+(?:to|on|in|into)\s+(?:(?:the|my|our)\s+)?payroll(?:[\s,]+(?:at|on|for|with)?\s*(?:a\s+salary\s+of\s+)?` + ofMoney + `(?:\s*(?:a|per|every|each)\s+month|\s+monthly)?)?`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1])
		k, _ := saidKobo(m[2])
		return officeSaid{Do: officePay, Who: who, Kobo: k, Say: "add " + who + " to payroll", Sure: true}, ok
	}},
	{re: ofRe(`(?:give|add|put)\s+(.+?)\s+(?:an?\s+)?` + ofMoney + `\s+bonus(?:\s+(?:for|because\s+of)\s+(.+))?`), to: ofBonus(1, 2, 3)},
	{re: ofRe(`(?:give|add|put|pay)\s+(.+?)\s+(?:an?\s+)?bonus\s+(?:of\s+)?` + ofMoney + `(?:\s+(?:for|because\s+of)\s+(.+))?`), to: ofBonus(1, 2, 3)},
	{re: ofRe(`(?:give|add|put|pay)\s+(?:an?\s+)?(?:bonus\s+of\s+)?` + ofMoney + `\s+(?:as\s+)?(?:an?\s+)?(?:bonus\s+)?(?:to|for)\s+(.+?)(?:'s\s+(?:salary|pay))?\s+(?:as\s+(?:an?\s+)?)?bonus(?:\s+for\s+(.+))?`), to: ofBonus(2, 1, 3)},
	{re: ofRe(`(?:give|add|put|pay)\s+(?:an?\s+)?(?:bonus\s+of\s+` + ofMoney + `|` + ofMoney + `\s+bonus)\s+(?:to|for)\s+(.+?)(?:'s\s+(?:salary|pay))?(?:\s+for\s+(.+))?`), to: func(m []string) (officeSaid, bool) {
		return ofBonus(2, 1, 3)([]string{"", m[1] + m[2], m[3], m[4]})
	}},
	{re: ofRe(`(.+?)\s+(?:should\s+get|gets?|deserves?)\s+(?:an?\s+)?` + ofMoney + `\s+bonus(?:\s+for\s+(.+))?`), to: ofBonus(1, 2, 3)},
	{re: ofRe(`(?:deduct|remove|cut|comot|take|minus)\s+` + ofMoney + `\s+(?:out\s+of|from|off)\s+(.+?)(?:'s)?(\s+(?:salary|pay|wages))?(?:\s+(?:for|because\s+of)\s+(.+))?`), to: func(m []string) (officeSaid, bool) {
		k, money := saidKobo(m[1])
		who, ok := officeWho(m[2])
		deducts := strings.HasPrefix(strings.ToLower(strings.TrimSpace(m[0])), "deduct")
		say := "deduct " + saidNaira(k) + " from " + who
		if m[4] != "" {
			say += " for " + m[4]
		}
		return officeSaid{Do: officePay, Who: who, Kobo: k, Say: say, Sure: true}, ok && money && (deducts || m[3] != "") && !ofNotList.MatchString(who)
	}},
	{re: ofRe(`(?:raise|increase|change|set|make|update|review|reduce)\s+(.+?)(?:'s|s')\s+(?:salary|pay|wages)\s+(?:to|at)\s+` + ofMoney + `(?:\s*(?:a|per|every)\s+month|\s+monthly)?(?:\s+(?:from\s+(.+)))?`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1])
		k, money := saidKobo(m[2])
		say := "raise " + who + "'s pay to " + saidNaira(k)
		if m[3] != "" {
			say += " from " + m[3]
		}
		return officeSaid{Do: officePay, Who: who, Kobo: k, Say: say, Sure: true}, ok && money
	}},
	{re: ofRe(`(?:leave|remove|take|keep)\s+(.+?)\s+(?:out(?:\s+of)?|off|from)(?:\s+(?:(?:this\s+month'?s|the|my|our)\s+)?payroll)?(?:\s+this\s+month)?`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1])
		return officeSaid{Do: officePay, Who: who, Say: "leave out " + who, Sure: true}, ok && strings.Contains(strings.ToLower(m[0]), "payroll")
	}},
	{re: ofRe(`(?:put|bring|add)\s+(.+?)\s+back\s+(?:on|in|to|into)\s+(?:(?:the|my|our)\s+)?payroll`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1])
		return officeSaid{Do: officePay, Who: who, Say: "put " + who + " back", Sure: true}, ok
	}},

	// What was paid out, and to whom.
	ofPaidOut(`(?:who|which\s+people|whom)(?:\s+all)?\s+(?:have\s+|did\s+)?(?:i|we)(?:'ve)?\s+(?:paid|pay|send\s+money\s+to|sent\s+money\s+to)`),
	ofPaidOut(ofShow + `(?:all\s+)?(?:(?:the|my|our)\s+)?(?:payments?|transfers?|people)\s+(?:(?:that\s+)?(?:i|we)(?:'ve)?\s+(?:have\s+)?(?:made|paid|sent)|made|sent|out)`),
	ofPaidOut(`(?:(?:my|our)\s+)?payments?\s+(?:made|sent|out)`),
	ofPaidOut(`how\s+much\s+(?:have\s+|did\s+)?(?:i|we)\s+(?:paid|pay|sent|send)\s+(?:people|out|staff)`),
	{re: ofRe(`(?:` + ofShow + `)?(?:(?:my|our|the)\s+)?(?:saved\s+)?(?:payees|people\s+(?:i|we)\s+pay|accounts\s+(?:i|we)\s+pay)|who\s+do\s+(?:i|we)\s+pay`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeSay, Say: "my payees", Kind: "read", Action: "pay.payees", Sure: true}, true
	}},
	// A link a customer pays with is an invoice's.
	{re: ofRe(`(?:(?:give|send|make|create|generate|get|do)\s+)?(?:me\s+|us\s+)?(?:an?\s+|the\s+)?(?:payment|pay)\s+link\s+(?:for|of)\s+` + ofMoney + `(?:\s+(?:for|to)\s+(.+))?`), to: func(m []string) (officeSaid, bool) {
		k, ok := saidKobo(m[1])
		who, named := officeWho(m[2])
		return officeSaid{Do: officeLink, Kobo: k, Who: who, Sure: true}, ok && (named || strings.TrimSpace(m[2]) == "")
	}},
	{re: ofRe(`(?:(?:give|send|make|create|generate|get|do)\s+)?(?:an?\s+|the\s+)?(?:payment|pay)\s+link\s+(?:for|to)\s+(.+?)\s+(?:for|of)\s+` + ofMoney + `|(?:give|send)\s+(.+?)\s+(?:an?\s+)?(?:payment|pay)\s+link\s+(?:for|of)\s+` + ofMoney), to: func(m []string) (officeSaid, bool) {
		k, ok := saidKobo(m[2] + m[4])
		who, named := officeWho(m[1] + m[3])
		return officeSaid{Do: officeLink, Kobo: k, Who: who, Sure: true}, ok && named
	}},
	{re: ofRe(`(?:refund|return)\s+(.+?)(?:'s\s+money)?[\s,]+` + ofMoney + `|(?:refund|return)\s+` + ofMoney + `\s+to\s+(.+)`), to: func(m []string) (officeSaid, bool) {
		k, ok := saidKobo(m[2] + m[3])
		who, named := officeWho(m[1] + m[4])
		return officeSaid{Do: officeRefund, Kobo: k, Who: who, Sure: true}, ok && named && shopTold(m[2]+m[3], k)
	}},

	// Words to one customer; there is no writing to all of them (D6).
	{re: ofRe(`(?:tell|inform|message|text|notify|(?:send|write)(?:\s+(?:an?\s+)?(?:message|text|sms|whatsapp|broadcast))?(?:\s+to)?)\s+(?:all|every(?:one|body)?)(?:\s+of)?(?:\s+(?:my|our|the))?(?:\s+(?:customers?|clients?|buyers?|people))?\b(?:\s*(?:that|saying|:|,))?\s+(.+)`), to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeAll, What: m[1], Sure: true}, regexp.MustCompile(`(?i)\b(?:customers?|clients?|buyers?)\b`).MatchString(m[0])
	}},
	{re: ofRe(`(?:send|drop|give|write)\s+(.+?)\s+(?:an?\s+)?(?:message|text|sms|whatsapp|msg|note)\s*(?:that|saying|to\s+say|to\s+tell\s+(?:him|her|them)(?:\s+that)?|[,:])\s*(.+)`), to: ofMessage(1, 2, true)},
	{re: ofRe(`(?:send|drop|write)\s+(?:an?\s+)?(?:message|text|sms|whatsapp|msg)\s+to\s+(.+?)\s*(?:\bthat\b|\bsaying\b|\bto\s+say\b|\btelling\s+(?:him|her|them)(?:\s+that)?\b|[,:])\s*(.+)`), to: ofMessage(1, 2, true)},
	{re: ofRe(`(?:message|text|whatsapp|write)\s+(.+?)\s*(?:\bthat\b|\bsaying\b|\bto\s+say\b|[,:])\s*(.+)`), to: ofMessage(1, 2, true)},
	{re: ofRe(`(?:tell|inform|let)\s+(.+?)\s+(?:know\s+)?that\s+(.+)`), to: ofMessage(1, 2, false)},

	// Reminders to oneself.
	{re: ofRe(`(?:please\s+)?(?:remind|remember\s+to\s+tell)\s+(?:me|us)\b\s*(.*)`), to: func(m []string) (officeSaid, bool) {
		rest := strings.TrimSpace(m[1])
		return officeSaid{Do: officeRemind, What: rest, Sure: true}, rest != "" && !regexp.MustCompile(`(?i)^(?:when|if|whenever|once|who|what|how|as\s+soon)\b|@`).MatchString(rest)
	}},
	{re: ofRe(`(?:set|create|make|add|put)\s+(?:an?\s+|me\s+a\s+)?(?:reminder|alarm)\b\s*(?:for\s+me\s+)?(.*)`), to: func(m []string) (officeSaid, bool) {
		rest := strings.TrimSpace(m[1])
		return officeSaid{Do: officeRemind, What: regexp.MustCompile(`(?i)^for\s+`).ReplaceAllString(rest, ""), Sure: true}, rest != "" && !strings.Contains(rest, "@")
	}},
	ofSay(`(?:`+ofShow+`)?(?:all\s+)?(?:(?:my|our|the)\s+)?reminders|what\s+(?:did|do)\s+(?:i|we)\s+(?:ask|tell)\s+you\s+to\s+remind\s+(?:me|us)(?:\s+(?:of|about))?|what\s+(?:am|are)\s+(?:i|we)\s+to\s+be\s+reminded\s+(?:of|about)`, "my reminders", "read", "saved.reminders"),
	{re: ofRe(`(?:stop|cancel|remove|end)\s+(?:reminding\s+(?:me|us)|(?:(?:the|my|that)\s+)?reminders?)\s+(?:to|about|of|for|that)\s+(.+)`), to: func(m []string) (officeSaid, bool) {
		what := strings.TrimSpace(m[1])
		return officeSaid{Do: officeStop, What: what, Sure: true}, !strings.Contains(what, "@")
	}},

	// Approvals.
	ofSay(`(?:`+ofShow+`)?(?:(?:what|anything|something)\s+)?(?:(?:is|are|dey)\s+)?(?:there\s+)?(?:anything\s+|something\s+)?(?:(?:the|my|all)\s+)*(?:waiting|pending|needs?|requires?)\s+(?:for\s+)?(?:my|our|me\s+(?:to\s+)?)?\s*(?:approvals?|approve|ok|okay)|(?:`+ofShow+`)?(?:(?:the|my|all|pending|waiting)\s+)*approvals?(?:\s+(?:waiting|pending))?(?:\s+for\s+me)?|what\s+(?:do|should|must)\s+i\s+(?:need\s+to\s+|have\s+to\s+)?approve|(?:any|is\s+there\s+any)\s+(?:approvals?|requests?)(?:\s+(?:for\s+me|waiting|pending))*`, "approvals", "read", "staff.approvals"),
	ofSay(`(?:approve|reject|decline|okay|accept)\s+(?:(?:the|that|this|his|her|their|a)\s+|.+?(?:'s|s')\s+)(?:\w+\s+)?(?:requests?|approvals?|discounts?|leave|advance|expenses?)`, "approvals", "read", "staff.approvals"),

	// At work.
	ofSay(`who(?:\s+all)?(?:\s+(?:is|are|dey|be)|'s)\s+(?:(?:currently|now)\s+)?(?:at|for|on)\s+(?:work|duty|shift|the\s+shop|shop)(?:\s+(?:today|now|right\s+now|this\s+morning))?|who(?:\s+(?:is|are)|'s)\s+(?:around|working|in)(?:\s+(?:today|now|right\s+now))?|who\s+(?:has\s+)?(?:come|came|resumed|clocked\s+in|don\s+come)(?:\s+(?:to\s+work|today|for\s+work|in))*|(?:has|did)\s+(?:everyone|everybody|all\s+(?:my\s+|the\s+)?staff)\s+(?:come|came|resumed?|clock(?:ed)?\s+in)(?:\s+(?:today|to\s+work))*|(?:`+ofShow+`)(?:who\s+is|staff)\s+(?:at\s+work|on\s+duty)(?:\s+today)?`, "who is in", "read", ""),
	ofSay(ofWe+`\s+(?:at\s+(?:work|the\s+shop|my\s+(?:shop|post|duty\s+post))|on\s+(?:duty|ground|shift)|resum(?:ed|ing)(?:\s+(?:work|duty|today|now))*|starting\s+(?:work|my\s+shift)|here\s+for\s+work|reached\s+(?:work|the\s+shop|shop))(?:\s+(?:now|already|today))*|i\s+(?:have\s+|don\s+)?(?:resumed?|reach(?:ed)?)(?:\s+(?:work|duty|shop|the\s+shop|today|for\s+work))*|(?:start|begin|open)\s+my\s+shift|clock\s+me\s+in|(?:mark|sign|put)\s+me\s+(?:as\s+)?(?:present|in)`, "clock in", "waiting", ""),
	ofSay(ofWe+`\s+(?:closing|leaving|going\s+home|off|knocking\s+off|done|finished|finishing|through|signing\s+out)\s+(?:(?:from\s+)?(?:work|my\s+shift|duty)\s*)?(?:for\s+(?:today|the\s+day|the\s+night)|now|today)|(?:i|we)\s+(?:have\s+|don\s+|dey\s+)?(?:closed?|leav(?:e|ing)|finish(?:ed)?)\s+(?:from\s+)?(?:work|duty|my\s+shift)(?:\s+(?:for\s+)?(?:today|now|the\s+day))*|(?:i'm|i\s+am|i\s+dey)\s+(?:leaving|closing|done|finished)(?:\s+(?:from|with|at))?\s+(?:work|my\s+shift|the\s+shop)(?:\s+(?:for\s+)?(?:today|now|the\s+day))*|(?:end|close|finish)\s+my\s+shift|clock\s+me\s+out|(?:sign|mark)\s+me\s+out`, "clock out", "waiting", ""),
	{re: ofRe(`(?:hand\s*over|handover|transfer|pass|give)\s+(?:(?:my|the|this)\s+)?(?:shift|till|cash\s*(?:box|point)?|counter|post)(?:\s+(?:over\s+)?(?:to|with)\s+(.+))?|(?:(?:i\s+want\s+to|let\s+me)\s+)?(?:do\s+(?:my\s+|the\s+|a\s+)?)?hand\s*over(?:\s+(?:to|with)\s+(.+))?`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWho(m[1] + m[2])
		return officeSaid{Do: officeHandover, Who: who, Sure: true}, ok || m[1]+m[2] == ""
	}},

	// Bringing people in; what someone may do is on the Staff page only.
	{re: ofRe(`(?:how\s+(?:do|can|will|to|should)(?:\s+(?:i|we))?|show\s+me\s+how\s+to|where\s+(?:do|can)\s+(?:i|we))\s+(?:add|invite|bring|put|register|get)(?:\s+(?:in|on))?\s+(?:(?:my|our|a|new|some|more|the|an?other)\s+)*(?:staff|workers?|cashiers?|employees?|team|people|sales\s?(?:girl|boy|person)|manager)(?:\s+.*)?`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeHow, Sure: true}, true
	}},
	ofNever(`(?:remove|delete|sack|fire|suspend|block|kick)\s+(.+?)\s+(?:from\s+(?:(?:my|our|the)\s+)?(?:staff|team|business|account|taskiem)|as\s+(?:an?\s+|my\s+)?`+ofRole+`)|sack\s+[a-z]+|fire\s+(?:(?:my|the|that)\s+)?`+ofRole+`(?:\s+[a-z]+)?`, "staff"),
	ofNever(`(?:make|change|promote|switch)\s+(.+?)(?:'s\s+role)?\s+(?:to\s+|into\s+|as\s+)?(?:be\s+)?(?:an?\s+|my\s+|the\s+)?(?:cashier|shift\s+manager|supervisor|manager|admin|owner|viewer|approver|operator|auditor)|change\s+(?:what\s+)?.+?(?:'s\s+(?:rights?|access|permissions?|role)|\s+can\s+(?:see|do))`, "staff"),
	{re: ofRe(`(?:add|invite|employ|register|hire|bring(?:\s+in)?|put)\s+(.+)`), to: func(m []string) (officeSaid, bool) { return officeInviteOf(m[1]) }},

	// Tasks.
	ofTask(`(?:tell|ask|get|instruct|let|make|remind)\s+(.+?)\s+(?:to|make\s+(?:e|he|she|dem|they))\s+(.+)`, 1, 2, true),
	ofTask(`(?:give|assign|send|set)\s+(.+?)\s+(?:an?\s+|the\s+|this\s+|one\s+)?(?:new\s+)?(?:task|job|work|assignment|errand)\s*(?:to|of|:|,|that\s+(?:he|she)\s+should)?\s+(.+)`, 1, 2, true),
	ofTask(`(?:assign|give)\s+(.+?)\s+to\s+(.+)`, 2, 1, false),
	ofTask(`(?:add|create|make|new|set)\s*(?:an?\s+)?(?:new\s+)?task\s+(?:for|to)\s+(.+?)\s*(?:\bto\b|[:,])\s*(.+)`, 1, 2, true),
	ofTask(`(.+?)\s+(?:should|must|needs?\s+to|has\s+to|have\s+to|is\s+to|suppose(?:d)?\s+to)\s+(.+)`, 1, 2, false),
	ofSay(`(?:`+ofShow+`)?(?:(?:all|any|open|pending)\s+)*(?:(?:my|our)\s+)(?:(?:open|pending)\s+)?tasks(?:\s+(?:for\s+)?today)?|what\s+(?:do\s+i|am\s+i)\s+(?:have\s+to|supposed\s+to|to|need\s+to)\s+do(?:\s+today)?|(?:do\s+i\s+have\s+)?any\s+tasks?(?:\s+for\s+me)?(?:\s+today)?`, "my tasks", "read", "staff.mine"),
	{re: ofRe(ofWe + `\s+(?:finish(?:ed)?|done|completed?|did)\s+(?:with\s+)?(.+)`), to: func(m []string) (officeSaid, bool) {
		what := strings.TrimSpace(ofTicked.ReplaceAllString(m[1], ""))
		// "I have finished the rice": of stock, unless it is a task's.
		return officeSaid{Do: officeDone, What: what, Sure: ofDoing.MatchString(what)}, !ofGetsDone.MatchString(what)
	}},
	{re: ofRe(`(?:mark|tick)\s+(.+?)\s+(?:as\s+)?(?:done|finished|completed?)|(.+?)\s+(?:is|has\s+been|don)\s+(?:done|finished|completed?)(?:\s+now)?|(?:(?:the|my)\s+)?task\s+(?:is\s+)?done\s*[:,]\s*(.+)`), to: func(m []string) (officeSaid, bool) {
		what := strings.TrimSpace(m[1] + m[2] + m[3])
		return officeSaid{Do: officeDone, What: what}, !ofGetsDone.MatchString(what)
	}},

	// Lists.
	ofSay(`(?:`+ofShow+`)?(?:all\s+)?(?:(?:my|our|the)\s+)(?:lists|tables)|(?:show|see|view|list)\s+(?:all\s+)?(?:lists|tables)|(?:what|which)\s+(?:lists|tables)\s+(?:do\s+(?:i|we)\s+have|are\s+there)`, "all my lists", "read", "lists.all"),
	{re: ofRe(`(?:make|create|start|begin|open|keep|add|build)\s+(?:me\s+)?(?:an?\s+)?(?:new\s+)?(?:list|table|register)(?:\s+(?:of|for|called|named)\s+(.+))?`), to: func(m []string) (officeSaid, bool) {
		what := strings.TrimSpace(regexp.MustCompile(`(?i)^(?:all\s+)?(?:my|our|the)\s+`).ReplaceAllString(strings.TrimSpace(m[1]), ""))
		return officeSaid{Do: officeListNew, What: what, Sure: true}, true
	}},
	{re: ofRe(`(?:add|put|include|write|enter)\s+(.+?)\s+(?:to|in|into|on|inside)\s+(?:(my|our|the)\s+)?(.+)`), to: func(m []string) (officeSaid, bool) {
		list := strings.TrimSpace(m[3])
		what := strings.TrimSpace(m[1])
		sure := ofPeople.MatchString(list) && (m[2] != "" || regexp.MustCompile(`(?i)(?:list|table|register|sheet)$`).MatchString(list))
		list = strings.TrimSpace(regexp.MustCompile(`(?i)\s+(?:list|table|register|sheet)$`).ReplaceAllString(list, ""))
		return officeSaid{Do: officeListAdd, Who: what, What: list, Sure: sure}, !regexp.MustCompile(`^\d`).MatchString(what) && len(strings.Fields(what)) <= 6 && list != "" && !ofNotList.MatchString(list)
	}},

	// Things kept in Saved.
	{re: ofRe(`(?:save|keep|store)\s+(.+?)?\s*\b` + ofField + `\b\s*(?:as|is|[:,-])?\s+(.*\d.*|.{6,})`), to: func(m []string) (officeSaid, bool) {
		who, ok := officeWhose(regexp.MustCompile(`(?i)^this$`).ReplaceAllString(m[1], "the"))
		named := !regexp.MustCompile(`(?i)^(?:|this|the|an?)$`).MatchString(strings.TrimSpace(m[1]))
		if who == "" && named {
			who = "my"
		}
		return officeSaid{Do: officeSave, Who: who, Field: officeDetailOf(m[2]), What: strings.Trim(strings.TrimSpace(m[3]), " ,.:"), Sure: true}, ok && !strings.Contains(m[0], "@") && (!ofFigured.MatchString(m[2]) || strings.ContainsAny(m[3], "0123456789"))
	}},
	{re: ofRe(`(?:` + ofShow + `|where\s+(?:is|be)\s+)(.+?)\s+` + ofField + `(?:\s+(?:again|please|for\s+me))?`), asks: true, to: ofDetail},
	{re: ofRe(`(?:` + ofShow + `)(?:the\s+)?` + ofField + `\s+(?:of|for)\s+(.+)`), asks: true, to: func(m []string) (officeSaid, bool) {
		return ofDetail([]string{"", m[2], m[1]})
	}},
	{re: ofRe(`when\s+(?:does|do|will|is|are)\s+(?:my|our|the)\s+(.+?)\s+(?:expir(?:e|es|ing)|due(?:\s+(?:for\s+)?renewal)?|end|run\s+out|up\s+for\s+renewal)|when\s+(?:am|are)\s+(?:i|we)\s+to\s+renew\s+(?:my|our|the)\s+(.+)`), asks: true, to: func(m []string) (officeSaid, bool) {
		what := ofGoing.ReplaceAllString(strings.TrimSpace(m[1]+m[2]), "")
		return officeSaid{Do: officeExpires, What: what, Sure: true}, !regexp.MustCompile(`(?i)\b(?:invoice|order|booking|bill|plan|subscription|stock|payment|debt)\b`).MatchString(what)
	}},
	{re: ofRe(`(?:share|send|forward)\s+(.+?)\s+` + ofField + `\s+(?:with|to)\s+(.+)|(?:share|send|give)\s+(.+?)\s+((?:my|our)\s+` + ofField + `)`), to: func(m []string) (officeSaid, bool) {
		whose, whom, field := m[1], m[3], m[2]
		if m[4] != "" {
			whose, whom, field = "my", m[4], m[6]
		}
		of, ok := officeWhose(whose)
		to, named := officeWho(whom)
		return officeSaid{Do: officeShare, What: of, Field: officeDetailOf(field), Who: to, Sure: true}, ok && named
	}},
	{re: ofRe(`(?:import|upload|bring\s+in)\s+(?:(?:my|our|the|some)\s+)*(?:contacts?|saved\s+things?|accounts?|payees|people|addresses|spreadsheet|file|excel)(?:\s+.*)?`), to: ofPage("saved", true)},

	// Automations.
	{re: ofRe(`(?:run|start|do|trigger|fire)\s+(?:the\s+|my\s+|our\s+)?(.+?)(\s+(?:automation|workflow|flow))?(?:\s+now)?`), to: ofAuto(officeRun)},
	{re: ofRe(`(?:stop|pause|turn\s+off|switch\s+off|off|disable|cancel|end)\s+(?:the\s+|my\s+|our\s+)?(.+?)(\s+(?:automation|workflow|flow))?(?:\s+(?:now|for\s+now))?`), to: ofAuto(officeEnd)},
	{re: ofRe(`((?:(?:every|each)\s+(?:day|week|month|morning|afternoon|evening|night|weekend|\w+day)s?(?:\s+(?:morning|afternoon|evening|night|at\s+\S+(?:\s*[ap]m)?))*|daily|weekly|monthly|whenever|when|anytime|any\s+time|if)\b[\s,]+(.+))`), to: func(m []string) (officeSaid, bool) {
		does := ofVerb.MatchString(m[2])
		if regexp.MustCompile(`(?i)^(?:whenever|when|any|if)`).MatchString(m[1]) {
			does = regexp.MustCompile(`(?i)[\s,]+(?:please\s+|then\s+|you\s+should\s+)?(?:send|remind|tell|notify|alert|text|email|message|warn|let)\s+(?:me|us|them|him|her|the|my)\b`).MatchString(m[2])
		}
		return officeSaid{Do: officeBuild, What: m[1], Sure: true}, does
	}},
	{re: ofRe(`((?:send|give|email|text|sms|whatsapp|tell|notify|alert|remind|share|post)\s+.+?\s+(?:(?:every|each)\s+(?:day|week|month|morning|afternoon|evening|night|weekend|\w+day)s?(?:\s+(?:morning|afternoon|evening|night|at\s+\S+(?:\s*[ap]m)?))*|daily|weekly|monthly|automatically))`), to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeBuild, What: m[1], Sure: true}, true
	}},
	{re: ofRe(`(remind\s+(?:me|us)\s+(?:when|if|whenever|once)\s+.+)`), to: func(m []string) (officeSaid, bool) {
		return officeSaid{Do: officeBuild, What: m[1], Sure: true}, !strings.Contains(m[1], "@")
	}},

	// The account.
	{re: ofRe(`(?:switch|change|move|go)(?:\s+(?:over|me))?\s+to\s+(?:(?:my|our|the)\s+)?(?:(?:other|another|next|second)\s+(?:business|shop|company|account)|business\s+(.+)|(.+?)\s+(?:business|company|account))|(?:switch|change)\s+(?:my\s+|the\s+)?(?:business|company)|(?:which|what)\s+business\s+(?:am\s+i|is\s+this)(?:\s+(?:in|on|working\s+in))?`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeSwitch, Sure: true}, true
	}},
	{re: ofRe(`(?:(?:change|set|switch|put)\s+(?:(?:the|my|your|our)\s+)?(?:language\s+)?(?:to|in|into)|(?:speak|talk|reply|answer|write)(?:\s+(?:to\s+)?me)?(?:\s+in)?|use)\s+(english|pidgin|(?:nigerian\s+)?pidgin(?:\s+english)?|hausa|yoruba|igbo)(?:\s+(?:language|now|please))?`), asks: true, to: func(m []string) (officeSaid, bool) {
		l := strings.ToLower(m[1])
		for _, one := range []string{"pidgin", "hausa", "yoruba", "igbo", "english"} {
			if strings.Contains(l, one) {
				l = one
				break
			}
		}
		return officeSaid{Do: officeLang, What: l, Sure: true}, true
	}},
	ofSay(`(?:what|which)\s+(?:is\s+(?:my|our)\s+)?(?:plan|package|subscription)(?:\s+(?:am\s+i|are\s+we)(?:\s+(?:on|using|in))?)?|(?:`+ofShow+`)(?:(?:my|our|the)\s+)(?:plan|subscription|package)|(?:upgrade|renew|change|downgrade|cancel|pay\s+for)\s+(?:(?:my|our|the)\s+)?(?:taskiem\s+)?(?:plan|subscription|package|account)|when\s+(?:does|will|is)\s+(?:my|our)\s+(?:plan|subscription|trial)\s+(?:expire|end|due|finish)|how\s+much\s+(?:is|do\s+i\s+pay\s+for)\s+(?:(?:my|our|the)\s+)?(?:taskiem\s+)?(?:plan|subscription|taskiem)`, "plan", "read", "account.plan"),
	{re: ofRe(`(?:sign|log)\s+(?:me\s+)?in(?:\s+(?:on|to|with|from)\s+.+)|(?:how\s+(?:do|can)\s+i\s+)(?:sign|log)\s*in(?:\s+.+)?|(?:open|use)\s+taskiem\s+on\s+(?:my\s+)?(?:laptop|computer|system|pc)`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeSignIn, Sure: true}, true
	}},
	ofSay(`(?:how\s+(?:many|much)\s+)(?:voice\s+)?(?:minutes?|time|allowance|voice)(?:\s+(?:do\s+(?:i|we)\s+have|is|are|have\s+(?:i|we)|(?:i|we)\s+(?:get|have)))?(?:\s+(?:left|remaining|remain|used|for\s+voice))*(?:\s+(?:this\s+month|today))?|(?:`+ofShow+`)?(?:my\s+|our\s+)?voice\s+(?:minutes|allowance|usage)(?:\s+left)?`, "voice minutes", "read", ""),
	{re: ofRe(`(?:what|wetin)\s+(?:all\s+)?(?:can|fit|do|else\s+can)\s+(?:you|i|we)\s+(?:fit\s+)?(?:do|say|ask(?:\s+you)?|tell\s+you)(?:\s+(?:for\s+me|here|with\s+(?:my\s+)?voice|by\s+voice|to\s+you))*|how\s+(?:do|can)\s+(?:i|you)\s+(?:use\s+(?:this|voice|you|it)|help(?:\s+me)?)|what\s+are\s+you\s+(?:able\s+to\s+do|for)|(?:teach|show)\s+me\s+what\s+(?:to|i\s+can)\s+(?:say|do)`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeCan, Sure: true}, true
	}},
	{re: ofRe(`(?:.{0,40}[,.]\s*)?(?:(?:i|we)\s+(?:want|wan|need)\s+to\s+|let\s+me\s+|can\s+i\s+|(?:how|where)\s+(?:do|can)\s+i\s+)?(?:talk|speak|chat)\s+(?:to|with)\s+(?:an?\s+|some\s*|the\s+|your\s+)?(?:(?:real|actual|human)\s+)?(?:person|human(?:\s+being)?|one|body|agent|support|customer\s+(?:care|service))`), asks: true, to: func([]string) (officeSaid, bool) {
		return officeSaid{Do: officeHuman, Sure: true}, true
	}},

	// Never by voice: its page instead (D5).
	ofNever(`(?:change|reset|set|update|forgot|remove|i\s+forgot|i\s+want\s+to\s+change)(?:\s+up)?\s+(?:(?:my|our|the|a)\s+)*(?:passwords?|passkeys?|pins?|pass\s*codes?)(?:\s+to\s+.+)?`, "account"),
	ofNever(`(?:change|update|edit|replace|set|switch)\s+(?:(?:my|our|the)\s+)*(?:(?:business|shop|company|settlement|payout|receiving)\s+)?(?:bank\s+account|account\s+(?:number|details)|bank(?:\s+details)?|settlement\s+account)(?:\s+to\s+.+)?`, "banks"),
	ofNever(`(?:create|make|show|give|get|revoke|delete|generate)\s+(?:me\s+)?(?:(?:my|our|the|an?|new)\s+)*(?:api\s+keys?|keys?\s+for\s+the\s+api|secret\s+keys?)`, "keys"),
	ofNever(`(?:connect|disconnect|link|remove|set\s+up)\s+(?:(?:my|our|the)\s+)*(?:paystack|payrolla|monnify|flutterwave|google\s+sheets?|gmail|whatsapp(?:\s+(?:number|business))?|telegram|slack|instagram|quickbooks|zoho)(?:\s+account)?`, "connections"),
	ofNever(`(?:delete|close|deactivate|remove|cancel)\s+(?:(?:my|our|the|this)\s+)+(?:taskiem\s+)?(?:(?:account|business|company)|(?:taskiem\s+)account)(?:\s+(?:on\s+taskiem|for\s+good|permanently))?`, "account"),
	ofNever(`(?:approve|okay|release|authori[sz]e)\s+(?:(?:the|this|that|my|all)\s+)*(?:payments?|transfers?|batch)(?:\s+(?:batch|list))?`, "approvals"),
}

func ofBonus(who, amount, why int) func(m []string) (officeSaid, bool) {
	return func(m []string) (officeSaid, bool) {
		w, ok := officeWho(m[who])
		k, money := saidKobo(m[amount])
		say := "give " + w + " " + saidNaira(k) + " bonus"
		if r := strings.TrimSpace(m[why]); r != "" {
			say += " for " + r
		}
		return officeSaid{Do: officePay, Who: w, Kobo: k, Say: say, Sure: true}, ok && money
	}
}

// ofPaidOut is what was paid out, of a day or a week.
func ofPaidOut(re string) officeShape {
	return officeShape{re: ofRe(re + `(?:\s+(today|yesterday|this\s+week|this\s+month|last\s+week|last\s+month|so\s+far))?`), asks: true, to: func(m []string) (officeSaid, bool) {
		when := strings.Join(strings.Fields(strings.ToLower(m[len(m)-1])), " ")
		if when == "" || when == "so far" {
			when = "this week"
		}
		return officeSaid{Do: officeSay, Say: "payments made " + when, Kind: "read", Action: "pay.list", Sure: true}, true
	}}
}

func ofMessage(who, text int, sure bool) func(m []string) (officeSaid, bool) {
	return func(m []string) (officeSaid, bool) {
		w, ok := officeWho(m[who])
		say := strings.Trim(strings.TrimSpace(m[text]), " ,.:")
		return officeSaid{Do: officeMessage, Who: w, What: officeToThem(say), Sure: sure}, ok && say != "" && !strings.HasPrefix(w, "any ")
	}
}

// officeToThem puts words said of someone as they are said to them: "her
// cake is ready" is "Your cake is ready".
func officeToThem(s string) string {
	s = ofPronouns.ReplaceAllStringFunc(s, func(w string) string {
		switch low := strings.ToLower(w); {
		case strings.HasSuffix(low, "is"), strings.HasSuffix(low, "are"), strings.HasSuffix(low, "'s"), strings.HasSuffix(low, "'re"):
			if low == "his" {
				return "your"
			}
			return "you are"
		case low == "her" || low == "their":
			return "your"
		}
		return "you"
	})
	return upperFirst(strings.TrimSpace(s))
}

func ofDetail(m []string) (officeSaid, bool) {
	whose := strings.TrimSpace(m[1])
	own := regexp.MustCompile(`(?i)(?:'s|s'|^my|^our)$`).MatchString(whose)
	of, ok := officeWhose(whose)
	field := officeDetailOf(m[2])
	return officeSaid{Do: officeDetail, Who: of, Field: field, Sure: own && (of != "" || field == "account number")}, ok
}

func ofAuto(do string) func(m []string) (officeSaid, bool) {
	return func(m []string) (officeSaid, bool) {
		what := strings.TrimSpace(m[1])
		said := strings.TrimSpace(m[2]) != ""
		return officeSaid{Do: do, What: what, Sure: said}, what != "" && len(strings.Fields(what)) <= 8
	}
}

func ofPage(page string, sure bool) func(m []string) (officeSaid, bool) {
	return func([]string) (officeSaid, bool) { return officeSaid{Do: officePage, Page: page, Sure: sure}, true }
}

var (
	ofOpen = regexp.MustCompile(`(?i)^(?:(?:open|launch|go\s+to|take\s+(?:me|us)\s+(?:back\s+)?to|bring\s+(?:me|us)\s+to|carry\s+me\s+(?:go|to)|navigate\s+to|bring\s+up|pull\s+up|move\s+to)\s+|(where)\s+(?:is|are|can\s+(?:i|we)\s+(?:see|find)|do\s+(?:i|we)\s+(?:see|find))\s+|(show\s+(?:me|us)|show|see|view|let\s+me\s+see)\s+)(?:(my|our|the|that|this)\s+)?(.+?)(\s+(?:page|screen|section|side|tab|area|menu|place))?$`)
	// ofOpenOf are lists by themselves: "open orders" are the ones not
	// done yet, and "open the shop" is to its customers.
	ofOpenOf = regexp.MustCompile(`(?i)^open\s+(?:orders|invoices|bills|bookings|tasks|debts|purchases|(?:(?:the|my|our)\s+)?(?:shop|store|online\s+shop|online\s+store))$`)
)

// readPage reads a page asked for by name; false when no page is called
// that.
func readPage(t string) (officeSaid, bool) {
	m := ofOpen.FindStringSubmatch(t)
	if m == nil || ofOpenOf.MatchString(t) {
		return officeSaid{}, false
	}
	if (m[1] != "" || m[2] != "") && m[5] == "" {
		return officeSaid{}, false // "show me my orders": they are told, not opened
	}
	key := matchKey(m[4])
	for _, p := range officePages {
		if slices.Contains(p.names, key) {
			return officeSaid{Do: officePage, Page: p.key, Sure: true}, true
		}
	}
	return officeSaid{}, false
}

// readOffice reads a sentence of one's staff, payroll, lists, saved things,
// automations, account or of a page; false when it is none.
func readOffice(text string) (officeSaid, bool) {
	if strings.Contains(strings.TrimSpace(text), "\n") || strings.Contains(text, "@") {
		return officeSaid{}, false
	}
	t := everydayTidy(text)
	if ofAskMe.MatchString(text) {
		t = ofAskMeLead.ReplaceAllString(strings.TrimSuffix(t, "?"), "") // "can you remind me to…?" asks for it
	}
	if rest := ofWish.ReplaceAllString(t, ""); rest != t && strings.TrimSpace(rest) != "" {
		t = rest
	}
	asks := strings.HasSuffix(t, "?")
	t = strings.TrimSpace(strings.TrimSuffix(t, "?"))
	if n, ok := readPage(t); ok {
		return n, true
	}
	for _, sh := range officeShapes {
		if asks && !sh.asks {
			continue // asked, nothing is done
		}
		m := sh.re.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		if n, ok := sh.to(m); ok {
			return n, true
		}
	}
	return officeSaid{}, false
}

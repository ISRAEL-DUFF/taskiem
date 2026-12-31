package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The school's words in the chat (docs/spec/voice.md §29,
// docs/spec/schools-in-the-chat.md §1), typed in the Taskiem chat on the
// web and in the app, on WhatsApp and Telegram, and said by voice, for a
// business with Schools on, answered from the school's own record
// (engine/schools), never the invoice book:
//
//   - who owes: "who owes in JSS2", "who still owes in JSS 2A", "debtors
//     in primary 4" (school.read): the total, how many students and how
//     many overdue, the three owing the most;
//   - a student's balance: "Ada Obi's balance", "balance Ada Obi", "how
//     much does Ada Obi owe" (school.read); several of one name are
//     offered by number (a question with taps by voice);
//   - today's collections: "today's collections", "school fees today"
//     (school.read); "how much came in today" too, unless the business is
//     also a shop, which keeps its own answer for it;
//   - remind: "remind the Okafors", "send a reminder to Tolu Adeyemi",
//     "remind JSS 2A" (school.manage): read back with the message as it
//     will go, and on yes sent through the school's reminders, each
//     family at its next rung, once (by voice, held for Send);
//   - cash: "Ada Obi paid 120 thousand cash for school fees", "cash 50k
//     from Mrs Bello for Tunde" (school.manage): posted as POST
//     /schools/payments does, with its second person when the school's
//     rule asks; read back first when typed, recorded at once by voice;
//   - results, for the head: "approve JSS 1 results" never approves, it
//     names the classes to check (school.results.approve); "publish
//     results" says publishing is its button; "how did JSS 1 do?" gives
//     each class's average and the subject most failed, as the person may
//     see results.
//
// Words that could be the shop's ("Ada paid 5k cash", "balance Ada",
// "who owes") are the school's only when they name one of its students
// or classes, say it is school fees, or the business is no shop. A person
// without the right is told so.

// chatSchool is a school word waiting: a pick among students, how a
// payment was made, or a reminder or payment read back for yes.
type chatSchool struct {
	// Do: balance, clear, remind or cash; Phase: pick, how or confirm.
	Do    string `json:"do"`
	Phase string `json:"phase"`
	// Said is the name as said; Pick the students offered, by number.
	Said string      `json:"said,omitempty"`
	Pick []uuid.UUID `json:"pick,omitempty"`
	// Student is the one chosen; Students a reminder's, and Who how it is
	// said back ("the Okafors", "JSS 2A").
	Student  uuid.UUID   `json:"student,omitempty"`
	Students []uuid.UUID `json:"students,omitempty"`
	Who      string      `json:"who,omitempty"`
	// A payment: how much, how, and who paid when not the student.
	AmountKobo int64  `json:"amount_kobo,omitempty"`
	How        string `json:"how,omitempty"`
	Payer      string `json:"payer,omitempty"`
	Nonce      string `json:"nonce,omitempty"`
}

// schoolSaid is what school words say, before anything is looked up.
type schoolSaid struct {
	// Do: owes, balance, today, remind, cash, approve, publish or how.
	Do string
	// Class is a class said ("JSS 2A"), Name a student, family or whom
	// to remind; For the student a payment is for, Payer who paid.
	Class, Name, For string
	AmountKobo       int64
	How              string
	// Cue: said as the school's (fees, school, a class), not words a shop
	// uses too.
	Cue bool
	// Whole: said of the whole school. Show is what is asked of a class:
	// "names" of its students; those "cleared" or "not" for exams, or "do"
	// to clear someone.
	Whole bool
	Show  string
	// Wide: said in a looser way (chat_school_said.go), the school's only
	// when it finds someone or has a cue; Found: only when it finds
	// someone.
	Wide, Found bool
	// Loose: read by its parts (chat_school_loose.go), so it waits for a
	// tap before a payment is recorded.
	Loose bool
}

const (
	swAmt = `(₦\s?\d[\d,]*(?:\.\d+)?(?:\s?(?:k|m|thousand|million))?|\d[\d,]*(?:\.\d+)?(?:\s?(?:k|m|thousand|million)\b)?(?:\s+naira)?)`
	swHow = `(cash|bank\s+transfer|transfer|pos|card)`
)

var (
	swOwes = regexp.MustCompile(`(?i)^(?:who|which\s+(?:students?|pupils?|children))\s+(?:still\s+|never\s+|do\s+|does\s+)?(?:owes?|is\s+(?:still\s+)?owing|are\s+(?:still\s+)?owing|dey\s+owe|(?:has|have)(?:\s+not|n['’]?t)\s+paid|never\s+paid|no\s+pay)` +
		`(?:\s+(?:school\s+)?fees?)?(?:\s+yet)?(?:\s+(?:in|from|for|of|at)\s+(.+?))?(?:\s+(?:school\s+)?fees?)?(?:\s+yet)?$`)
	swDebtors = regexp.MustCompile(`(?i)^(?:show\s+(?:me\s+)?|list\s+)?(?:the\s+)?(school\s+|fees?\s+)?debtors(?:\s+(?:in|for|of|from)\s+(.+?))?$`)

	swBal = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(?:what(?:'s|’s|\s+is)\s+|show\s+(?:me\s+)?)?(.+?)(?:'s|’s|s'|s’)\s+((?:school\s+)?fees?\s+)?balance$`),
		regexp.MustCompile(`(?i)^((?:school\s+)?fees?\s+)?balance\s+(?:for\s+|of\s+)?(.+)$`),
		regexp.MustCompile(`(?i)^how\s+much\s+(?:does|do|is|did)\s+(.+?)\s+(?:still\s+)?(?:owe|owing|have\s+to\s+pay)(\s+(?:in\s+)?(?:school\s+)?fees?)?$`),
		regexp.MustCompile(`(?i)^how\s+much\s+(.+?)\s+(?:still\s+)?(?:dey\s+owe|owes)()$`),
		regexp.MustCompile(`(?i)^(?:what\s+(?:does|do)\s+)?(.+?)(?:'s|’s)\s+((?:school\s+)?fees)(?:\s+balance)?$`),
	}

	swToday = regexp.MustCompile(`(?i)^(?:(?:what\s+(?:are|were)\s+|show\s+(?:me\s+)?)?(?:today'?s|todays|today’s)\s+(?:school\s+)?(?:fees?\s+)?collections?` +
		`|(?:school\s+|fees?\s+)?collections?\s+(?:for\s+)?today` +
		`|(?:today'?s|todays|today’s)\s+school\s+fees` +
		`|school\s+fees\s+(?:collected\s+|paid\s+|received\s+|that\s+came\s+in\s+)?today` +
		`|how\s+much\s+(?:school\s+)?fees?\s+(?:came\s+in|come\s+in|did\s+we\s+(?:collect|get|receive)|was\s+(?:collected|paid)|were\s+paid|have\s+we\s+collected)\s+today` +
		`|how\s+much\s+(?:did\s+we|have\s+we)\s+collect(?:ed)?\s+today)$`)
	swCameIn = regexp.MustCompile(`(?i)^how\s+much\s+(?:money\s+)?(?:came\s+in|come\s+in|did\s+we\s+(?:make|get|receive)|have\s+we\s+(?:made|received))\s+today$`)

	swRemind  = regexp.MustCompile(`(?i)^(?:please\s+)?(?:remind|chase|send\s+(?:a\s+)?(?:fees?\s+)?reminders?\s+to)\s+(.+?)(\s+(?:about|of|for|on)\s+(?:their\s+|his\s+|her\s+|the\s+)?(?:school\s+)?fees?)?$`)
	swRemind2 = regexp.MustCompile(`(?i)^(?:please\s+)?send\s+(.+?)\s+a\s+(?:fees?\s+)?reminder$`)

	swCash = []*regexp.Regexp{
		// "Ada Obi paid 120k cash for school fees": who, amount, how, for, how.
		regexp.MustCompile(`(?i)^(.+?)\s+(?:has\s+|have\s+|just\s+)?(?:paid|brought|don\s+pay|pay)\s+` + swAmt + `(?:\s+(?:in\s+|by\s+|via\s+|with\s+)?` + swHow +
			`)?(?:\s+(?:for|towards?)\s+(.+?))?(?:\s+(?:in\s+|by\s+|via\s+)?` + swHow + `)?$`),
		// "cash 50k from Mrs Bello for Tunde": how, amount, who, for.
		regexp.MustCompile(`(?i)^` + swHow + `\s+(?:of\s+)?` + swAmt + `\s+(?:from|by)\s+(.+?)(?:\s+for\s+(.+?))?$`),
		// "120k cash from Mrs Bello for Tunde": amount, how, who, for.
		regexp.MustCompile(`(?i)^(?:record\s+|received\s+|got\s+)?` + swAmt + `\s+` + swHow + `\s+(?:from|by)\s+(.+?)(?:\s+for\s+(.+?))?$`),
	}
	// swFees is what a payment is for when it names no student.
	swFees = regexp.MustCompile(`(?i)^(?:(?:his|her|their|the|this\s+term'?s|the\s+term'?s)\s+)?(?:school\s+fees?|fees?|tuition|term\s+fees?|school\s+bills?)$`)
	// swFeesOf is "Tunde's school fees".
	swFeesOf = regexp.MustCompile(`(?i)^(.+?)(?:'s|’s)\s+(?:school\s+)?fees?$`)

	swApprove    = regexp.MustCompile(`(?i)^approve\s+(?:the\s+)?(?:results?\s+(?:for|of)\s+)?(.+?)(?:(?:'s|’s)?\s+(results?))?$`)
	swApproveAll = regexp.MustCompile(`(?i)^approve\s+(?:the\s+|all\s+(?:the\s+)?)?results?$`)
	swPublish    = regexp.MustCompile(`(?i)^publish\s+(?:the\s+|all\s+(?:the\s+)?)?(?:(.+?)\s+)?results?(?:\s+(?:for|of)\s+(.+?))?$`)
	swHowDid     = regexp.MustCompile(`(?i)^how\s+(?:did|has|have|do)\s+(.+?)\s+(?:do|done|perform(?:ed)?|fared?)(?:\s+(?:this\s+term|in\s+(?:the\s+)?(?:exams?|results?|this\s+term)))?$`)
)

// schoolWholeWords name the whole school.
var schoolWholeWords = map[string]bool{"school": true, "the school": true, "the whole school": true, "whole school": true, "everyone": true, "all": true,
	"all classes": true, "all the classes": true, "everybody": true}

// schoolNotNames are words that are never a student who paid.
var schoolNotNames = map[string]bool{"i": true, "we": true, "me": true, "you": true, "he": true, "she": true, "they": true, "who": true, "us": true, "somebody": true, "someone": true}

// schoolTrim is text as school words read it: one space between words,
// no stop or question mark at the end, numbers said in words as figures.
func schoolTrim(text string) string {
	t := strings.Join(strings.Fields(text), " ")
	t = strings.TrimSpace(strings.TrimRight(t, "?!.,"))
	return understanding.SpokenNumbers(t)
}

// schoolShape reads what school words say, by their shape alone; false
// for words that are none of them.
func schoolShape(text string) (schoolSaid, bool) {
	t := schoolTrim(text)
	if t == "" || len(t) > 200 {
		return schoolSaid{}, false
	}
	if swToday.MatchString(t) {
		return schoolSaid{Do: "today", Cue: true}, true
	}
	if swCameIn.MatchString(t) {
		return schoolSaid{Do: "today"}, true
	}
	if m := swOwes.FindStringSubmatch(t); m != nil {
		lower := strings.ToLower(t)
		return schoolSaid{Do: "owes", Class: strings.TrimSpace(m[1]), Cue: m[1] != "" || strings.Contains(lower, "fee") || strings.Contains(lower, "student") || strings.Contains(lower, "pupil")}, true
	}
	if m := swDebtors.FindStringSubmatch(t); m != nil {
		return schoolSaid{Do: "owes", Class: strings.TrimSpace(m[2]), Cue: m[1] != "" || m[2] != ""}, true
	}
	if swApproveAll.MatchString(t) {
		return schoolSaid{Do: "approve", Cue: true}, true
	}
	if m := swPublish.FindStringSubmatch(t); m != nil {
		return schoolSaid{Do: "publish", Class: strings.TrimSpace(m[1] + m[2]), Cue: true}, true
	}
	if m := swApprove.FindStringSubmatch(t); m != nil {
		return schoolSaid{Do: "approve", Class: strings.TrimSpace(m[1]), Cue: m[2] != ""}, true
	}
	if m := swHowDid.FindStringSubmatch(t); m != nil {
		return schoolSaid{Do: "how", Class: strings.TrimSpace(m[1])}, true
	}
	for _, re := range swBal {
		if m := re.FindStringSubmatch(t); m != nil {
			name, cue := m[1], m[2]
			if re == swBal[1] {
				name, cue = m[2], m[1]
			}
			name = strings.TrimSpace(name)
			if name == "" || schoolNotNames[strings.ToLower(name)] || strings.EqualFold(name, "my") {
				continue
			}
			return schoolSaid{Do: "balance", Name: name, Cue: strings.TrimSpace(cue) != ""}, true
		}
	}
	if m := swRemind.FindStringSubmatch(t); m != nil {
		if who, ok := remindWho(m[1]); ok {
			return schoolSaid{Do: "remind", Name: who, Cue: m[2] != ""}, true
		}
	}
	if m := swRemind2.FindStringSubmatch(t); m != nil {
		if who, ok := remindWho(m[1]); ok {
			return schoolSaid{Do: "remind", Name: who, Cue: true}, true
		}
	}
	for i, re := range swCash {
		m := re.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		var who, amt, how, forWhat string
		switch i {
		case 0:
			who, amt, how, forWhat = m[1], m[2], m[3]+m[5], m[4]
		case 1:
			how, amt, who, forWhat = m[1], m[2], m[3], m[4]
		default:
			amt, how, who, forWhat = m[1], m[2], m[3], m[4]
		}
		who = strings.TrimSpace(who)
		if who == "" || schoolNotNames[strings.ToLower(who)] {
			return schoolSaid{}, false
		}
		kobo, ok := schoolAmount(amt)
		if !ok {
			return schoolSaid{}, false
		}
		sd := schoolSaid{Do: "cash", Name: who, AmountKobo: kobo, How: schoolHow(how)}
		forWhat = strings.TrimSpace(forWhat)
		switch {
		case forWhat == "":
		case swFees.MatchString(forWhat):
			sd.Cue = true
		case swFeesOf.MatchString(forWhat):
			sd.Cue, sd.For = true, strings.TrimSpace(swFeesOf.FindStringSubmatch(forWhat)[1])
		default:
			sd.For = forWhat
			sd.Name = strings.TrimSpace(ssFeesAfter.ReplaceAllString(sd.Name, ""))
		}
		return sd, true
	}
	return schoolSaid{}, false
}

// remindWho is whom a reminder is for: never oneself, never a task ("remind
// Tunde to count the float").
func remindWho(s string) (string, bool) {
	s = strings.TrimSpace(s)
	l := strings.ToLower(s)
	if l == "" || l == "me" || l == "us" || l == "myself" || strings.HasPrefix(l, "me ") || strings.HasPrefix(l, "us ") || strings.HasPrefix(l, "@") ||
		strings.Contains(" "+l+" ", " to ") || strings.Contains(" "+l+" ", " when ") || strings.Contains(" "+l+" ", " that ") {
		return "", false
	}
	return s, true
}

// schoolHow is how a payment was made, as the school's desk writes it.
func schoolHow(s string) string {
	switch l := strings.ToLower(strings.Join(strings.Fields(s), " ")); l {
	case "cash":
		return "cash"
	case "transfer", "bank transfer":
		return "transfer"
	case "pos", "card":
		return "pos"
	}
	return ""
}

// schoolAmount is an amount as said: "120,000", "120k", "120 thousand",
// "₦1.5m", "50000 naira".
func schoolAmount(s string) (int64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSpace(strings.TrimPrefix(s, "₦"))
	s = strings.TrimSpace(strings.TrimSuffix(s, "naira"))
	mult := 100.0
	for _, x := range []struct {
		word string
		by   float64
	}{{"thousand", 100_000}, {"million", 100_000_000}, {"k", 100_000}, {"m", 100_000_000}} {
		if strings.HasSuffix(s, x.word) {
			mult, s = x.by, strings.TrimSpace(strings.TrimSuffix(s, x.word))
			break
		}
	}
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	k := int64(v*mult + 0.5)
	if k < 100 || k > invoicing.MaxTotalKobo {
		return 0, false
	}
	return k, true
}

// schoolShop: the business is also a shop, whose words come first.
func schoolShop(on areas.State) bool { return on.On(areas.Stock) || on.On(areas.Storefront) }

// --- finding classes, students and families ---

// schoolFold is a name as names are compared: lower case, letters and
// digits, one space between words.
func schoolFold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '/':
			b.WriteRune(r)
		case r == '\'' || r == '’':
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// schoolKey is a class as said, spaces and dashes ignored ("jss2a").
func schoolKey(s string) string {
	return strings.ReplaceAll(schoolFold(s), " ", "")
}

// classWords is a class as said, without what goes round it.
func classWords(s string) string {
	f := schoolFold(s)
	f = strings.TrimPrefix(f, "the ")
	for _, suffix := range []string{" class", " classes", " students", " pupils", " children", " level", " results", " result"} {
		f = strings.TrimSuffix(f, suffix)
	}
	return f
}

// findClasses are the school's classes said: one by its name and arm
// ("JSS 2A"), or every arm of a name ("JSS2").
func findClasses(list []schools.Class, said string) []schools.Class {
	key := schoolKey(classWords(said))
	if key == "" {
		return nil
	}
	for _, c := range list {
		if schoolKey(c.Label) == key {
			return []schools.Class{c}
		}
	}
	var out []schools.Class
	for _, c := range list {
		if schoolKey(c.Name) == key {
			out = append(out, c)
		}
	}
	return out
}

// classesLabel says classes found: one by its label, the arms of one name
// by that name.
func classesLabel(cs []schools.Class) string {
	if len(cs) == 1 {
		return cs[0].Label
	}
	if len(cs) > 0 {
		return cs[0].Name
	}
	return ""
}

// tokenSame: two words of a name are the same, one letter off allowed in
// a longer one, as typed search does.
func tokenSame(a, b string) bool {
	if a == b {
		return true
	}
	return len([]rune(a)) >= 4 && len([]rune(b)) >= 4 && voiceDistance(a, b) <= 1
}

// nameMatch is how a name said matches a student's: 2 the whole name (in
// either order for two words), 1 each word said is one of theirs, else 0.
func nameMatch(said, name string) int {
	s, n := strings.Fields(schoolFold(said)), strings.Fields(schoolFold(name))
	if len(s) == 0 || len(n) == 0 {
		return 0
	}
	if slices.Equal(s, n) || len(s) == 2 && len(n) >= 2 && s[0] == n[len(n)-1] && s[1] == n[0] {
		return 2
	}
	used := make([]bool, len(n))
	for _, w := range s {
		found := false
		for i, x := range n {
			if !used[i] && tokenSame(w, x) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return 0
		}
	}
	return 1
}

// findStudents are the students a name said is: by admission number, the
// whole name, or else each word of it.
func findStudents(list []schools.Student, said string) []schools.Student {
	said = strings.TrimSpace(said)
	if said == "" {
		return nil
	}
	for _, st := range list {
		if strings.EqualFold(st.AdmissionNumber, said) {
			return []schools.Student{st}
		}
	}
	var whole, words []schools.Student
	for _, st := range list {
		if st.Name == schools.Erased {
			continue
		}
		switch nameMatch(said, st.Name) {
		case 2:
			whole = append(whole, st)
		case 1:
			words = append(words, st)
		}
	}
	if len(whole) > 0 {
		return whole
	}
	return words
}

// familyWords is the surname a family is said by: "the Okafors", "Okafor
// family", "Mrs Okafor"; "" when the words do not say a family.
func familyWords(said string) string {
	f := schoolFold(said)
	plural := false
	if x, ok := strings.CutPrefix(f, "the "); ok {
		f, plural = x, true
	}
	if x, ok := strings.CutSuffix(f, " family"); ok {
		return x
	}
	for _, p := range []string{"mrs ", "mr ", "mummy ", "daddy ", "madam ", "chief ", "dr "} {
		if x, ok := strings.CutPrefix(f, p); ok {
			return x
		}
	}
	if strings.Contains(f, " ") {
		return ""
	}
	if x, ok := strings.CutSuffix(f, "s"); ok && len(x) >= 2 {
		return x
	}
	if plural {
		return f
	}
	return ""
}

// lastWord is a name's last word, folded.
func lastWord(name string) string {
	f := strings.Fields(schoolFold(name))
	if len(f) == 0 {
		return ""
	}
	return f[len(f)-1]
}

// schoolFamily are the students of the families a surname says: those of
// that surname, and the children of guardians of it.
func (s *Server) schoolFamily(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list []schools.Student, surname string) ([]schools.Student, error) {
	if surname == "" {
		return nil, nil
	}
	in := map[uuid.UUID]bool{}
	for _, st := range list {
		if st.Name != schools.Erased && tokenSame(lastWord(st.Name), surname) {
			in[st.ID] = true
		}
	}
	fams, err := s.schoolsSvc().Families(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	for _, f := range fams {
		for _, g := range f.Guardians {
			if g.Name != schools.Erased && tokenSame(lastWord(g.Name), surname) {
				for _, st := range f.Students {
					in[st.ID] = true
				}
			}
		}
	}
	var out []schools.Student
	for _, st := range list {
		if in[st.ID] {
			out = append(out, st)
		}
	}
	return out, nil
}

// schoolStudents are all the school's students, names opened: every one,
// not the first MaxListed, so a name said finds whoever has it (two of a
// name are asked about, never one taken because the other was cut off).
func (s *Server) schoolStudents(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]schools.Student, error) {
	return s.schoolsSvc().AllStudents(ctx, tx, tenant)
}

// schoolFound is what school words were found to be about.
type schoolFound struct {
	whole    bool
	classes  []schools.Class
	students []schools.Student
	// family: the students are a family's, said by its surname.
	family bool
	// Payer: who paid, when not the student (a guardian named).
	payer string
	// elsewhere: no student of that name is in the class said, so those
	// found are of other classes, and asked about, never taken.
	elsewhere bool
	// two: one payment was said for more than one child ("Ada and Chidi
	// paid 5k"), so none of them is taken.
	two bool
}

// schoolTwoSaid: what a payment is for, or who paid it, names more than
// one child.
func schoolTwoSaid(classes []schools.Class, list []schools.Student, sd schoolSaid) bool {
	who := sd.Name
	if sd.For != "" {
		who = sd.For
	}
	names := ssAnd.Split(who, -1)
	if len(names) < 2 {
		return false
	}
	for _, n := range names {
		if found, _, _ := schoolNamed(classes, list, strings.TrimSpace(n)); len(found) == 0 {
			return false
		}
	}
	return true
}

var ssAnd = regexp.MustCompile(`(?i)\s*(?:,|&|\+)\s*(?:and\s+)?|\s+(?:and|with|plus)\s+`)

// schoolLook is the school's record as one message is read, looked up
// once however many ways it may be meant.
type schoolLook struct {
	classes  []schools.Class
	students []schools.Student
	families []schools.Family
	got      [2]bool
}

func (l *schoolLook) allClasses(ctx context.Context, s *Server, tx pgx.Tx, tenant uuid.UUID) ([]schools.Class, error) {
	var err error
	if !l.got[0] {
		l.classes, err = s.schoolsSvc().Classes(ctx, tx, tenant)
		l.got[0] = err == nil
	}
	return l.classes, err
}

func (l *schoolLook) allStudents(ctx context.Context, s *Server, tx pgx.Tx, tenant uuid.UUID) ([]schools.Student, error) {
	var err error
	if !l.got[1] {
		l.students, err = s.schoolStudents(ctx, tx, tenant)
		l.got[1] = err == nil
	}
	return l.students, err
}

// schoolFind looks up what school words are about, and whether they are
// the school's to answer (false: they pass on, as the shop's or anyone
// else's words).
func (s *Server) schoolFind(ctx context.Context, c *chat, sd schoolSaid, look *schoolLook) (schoolFound, bool, error) {
	if c.p == nil || c.tenant.ID == uuid.Nil || s.Invoices == nil {
		return schoolFound{}, false, nil
	}
	on := s.chatAreas(ctx, c)
	if !on.On(areas.Schools) {
		return schoolFound{}, false, nil
	}
	shop := schoolShop(on)
	var f schoolFound
	claim := false
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if ok, err := schools.Enabled(ctx, tx, c.tenant.ID); err != nil || !ok {
			return err
		}
		classes, err := look.allClasses(ctx, s, tx, c.tenant.ID)
		if err != nil {
			return err
		}
		switch sd.Do {
		case "today", "publish":
			claim = sd.Cue || !shop
		case "owes":
			switch {
			case sd.Class == "" || schoolWholeWords[schoolFold(sd.Class)]:
				f.whole, claim = true, sd.Cue || !shop
			default:
				f.classes = findClasses(classes, sd.Class)
				claim = len(f.classes) > 0 || !shop
			}
		case "approve", "how":
			if sd.Class == "" || schoolWholeWords[schoolFold(sd.Class)] {
				f.whole, claim = true, sd.Do == "approve" && sd.Cue
				return nil
			}
			f.classes = findClasses(classes, sd.Class)
			claim = len(f.classes) > 0 || sd.Do == "approve" && sd.Cue
		case "students":
			if sd.Class == "" || schoolWholeWords[schoolFold(sd.Class)] {
				f.whole, claim = true, sd.Whole || !shop
				return nil
			}
			f.classes = findClasses(classes, sd.Class)
			claim = len(f.classes) > 0 || sd.Cue
		case "balance", "clear":
			if sd.Do == "clear" && sd.Name == "" {
				if sd.Class == "" || schoolWholeWords[schoolFold(sd.Class)] {
					f.whole, claim = true, true
					return nil
				}
				f.classes = findClasses(classes, sd.Class)
				claim = len(f.classes) > 0 || sd.Cue
				return nil
			}
			if sd.Do == "clear" {
				if f.classes = findClasses(classes, sd.Name); len(f.classes) > 0 {
					claim = true
					return nil
				}
			}
			list, err := look.allStudents(ctx, s, tx, c.tenant.ID)
			if err != nil {
				return err
			}
			f.students, f.elsewhere, _ = schoolNamed(classes, list, sd.Name)
			if len(f.students) == 0 {
				// A parent's children: "how much does Mrs Okafor owe".
				if f.students, err = s.guardianStudents(ctx, tx, c.tenant.ID, list, sd.Name); err != nil {
					return err
				}
			}
			claim = len(f.students) > 0 || sd.Cue || !shop
		case "remind":
			if sd.Whole || schoolWholeWords[schoolFold(sd.Name)] {
				f.whole, claim = true, sd.Cue || !shop
				return nil
			}
			if f.classes = findClasses(classes, sd.Name); len(f.classes) > 0 {
				claim = true
				return nil
			}
			list, err := look.allStudents(ctx, s, tx, c.tenant.ID)
			if err != nil {
				return err
			}
			if sur := familyWords(sd.Name); sur != "" {
				if f.students, err = s.schoolFamily(ctx, tx, c.tenant.ID, list, sur); err != nil {
					return err
				}
				f.family = len(f.students) > 0
			}
			if len(f.students) == 0 {
				f.students, f.elsewhere, _ = schoolNamed(classes, list, sd.Name)
			}
			if len(f.students) == 0 {
				if f.students, err = s.guardianStudents(ctx, tx, c.tenant.ID, list, sd.Name); err != nil {
					return err
				}
				f.family = len(f.students) > 0
			}
			claim = len(f.students) > 0 || sd.Cue
		case "cash":
			list, err := look.allStudents(ctx, s, tx, c.tenant.ID)
			if err != nil {
				return err
			}
			if f, err = s.schoolPayFor(ctx, tx, c.tenant.ID, classes, list, sd); err != nil {
				return err
			}
			if len(f.students) == 0 {
				f.two = schoolTwoSaid(classes, list, sd)
			}
			claim = len(f.students) > 0 || f.two || sd.Cue || !shop
		}
		return nil
	})
	if found := f.whole || f.two || len(f.classes)+len(f.students) > 0; !found && sd.Do != "today" && (sd.Found || sd.Wide && !sd.Cue) {
		claim = false
	}
	return f, claim, err
}

// schoolPayFor are the students a payment said is for: the one it is for
// ("for Tunde"), among the family of who paid when they are a guardian;
// else who paid, a student or a guardian's children.
func (s *Server) schoolPayFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, classes []schools.Class, list []schools.Student, sd schoolSaid) (schoolFound, error) {
	var f schoolFound
	parent := false
	if sd.For != "" {
		if f.students, f.elsewhere, _ = schoolNamed(classes, list, sd.For); len(f.students) > 0 {
			f.payer = sd.Name
		}
		if len(f.students) > 1 {
			// Among the family of who paid, when that says which.
			fam, err := s.guardianStudents(ctx, tx, tenant, list, sd.Name)
			if err != nil {
				return f, err
			}
			if mine := slices.DeleteFunc(slices.Clone(f.students), func(st schools.Student) bool {
				return !slices.ContainsFunc(fam, func(x schools.Student) bool { return x.ID == st.ID })
			}); len(mine) > 0 {
				f.students = mine
			}
		}
		return f, nil
	}
	if f.students, f.elsewhere, parent = schoolNamed(classes, list, sd.Name); len(f.students) > 0 {
		if parent {
			f.payer = sd.Name // "Tolu's mother"
		}
		return f, nil
	}
	var err error
	f.students, err = s.guardianStudents(ctx, tx, tenant, list, sd.Name)
	return f, err
}

// guardianStudents are the children of the guardians a name says ("Mrs
// Bello"): by their whole name, or a title and surname.
func (s *Server) guardianStudents(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list []schools.Student, said string) ([]schools.Student, error) {
	fams, err := s.schoolsSvc().Families(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	sur, full := familyWords(said), said
	for w := strings.Fields(said); len(w) > 2 && slTitle.MatchString(strings.Trim(w[0], ".")); w = w[1:] {
		full = strings.Join(w[1:], " ") // "Oga Emeka Obi"
	}
	in := map[uuid.UUID]bool{}
	for _, f := range fams {
		for _, g := range f.Guardians {
			if g.Name == schools.Erased {
				continue
			}
			if nameMatch(full, g.Name) == 2 || sur != "" && tokenSame(lastWord(g.Name), sur) {
				for _, st := range f.Students {
					in[st.ID] = true
				}
			}
		}
	}
	var out []schools.Student
	for _, st := range list {
		if in[st.ID] {
			out = append(out, st)
		}
	}
	return out, nil
}

// --- the chat ---

// waSchoolWords answers school words and what one of them waits for;
// false when the message is none of them, so it passes on.
func (s *Server) waSchoolWords(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	if c.data.School != nil && c.state != stateIdle {
		if done, err := s.schoolWaitingReply(ctx, c, text, cmd); done || err != nil {
			return done, err
		}
	}
	if c.state != stateIdle || c.in.Reply != "" {
		return false, nil
	}
	sd, f, claim, err := s.schoolRead(ctx, c, text, c.said)
	if err != nil || !claim {
		return claim, err
	}
	return true, s.schoolAnswer(ctx, c, sd, f)
}

// schoolSee says, for a voice command, the page its answer opens and what
// to open it on; see "" for an answer with no page (a refusal).
func schoolSee(c *chat, see, query string) {
	if v, ok := c.ch.(*voiceChannel); ok {
		v.mu.Lock()
		v.see, v.seeQuery, v.seeSet = see, query, true
		v.mu.Unlock()
	}
}

// schoolDenied tells the person they may not, as the chat's other words do.
func (s *Server) schoolDenied(ctx context.Context, c *chat, id string) error {
	schoolSee(c, "", "")
	return c.say(ctx, s, c.t(id, "org", whatsapp.SafeText(c.tenant.Name)))
}

// schoolAnswer answers school words found to be the school's.
func (s *Server) schoolAnswer(ctx context.Context, c *chat, sd schoolSaid, f schoolFound) error {
	switch sd.Do {
	case "owes":
		if !c.p.Can(PermSchoolRead) {
			return s.schoolDenied(ctx, c, "school.words.denied_read")
		}
		return s.schoolOwes(ctx, c, sd, f)
	case "today":
		if !c.p.Can(PermSchoolRead) {
			return s.schoolDenied(ctx, c, "school.words.denied_read")
		}
		return s.schoolToday(ctx, c)
	case "students", "clear":
		if !c.p.Can(PermSchoolRead) {
			return s.schoolDenied(ctx, c, "school.words.denied_read")
		}
		if sd.Do == "students" {
			return s.schoolCount(ctx, c, sd, f)
		}
		return s.schoolClear(ctx, c, sd, f)
	case "balance":
		if !c.p.Can(PermSchoolRead) {
			return s.schoolDenied(ctx, c, "school.words.denied_read")
		}
		switch {
		case len(f.students) == 0:
			schoolSee(c, "", "")
			return c.say(ctx, s, c.t("school.words.no_student", "name", whatsapp.SafeText(sd.Name), "org", whatsapp.SafeText(c.tenant.Name)))
		case len(f.students) == 1 && !f.elsewhere:
			return s.schoolBalance(ctx, c, f.students[0].ID)
		}
		return s.schoolPick(ctx, c, &chatSchool{Do: "balance", Said: sd.Name}, f.students)
	case "remind":
		if !c.p.Can(PermSchoolManage) {
			return s.schoolDenied(ctx, c, "school.words.denied_manage")
		}
		return s.schoolRemindFound(ctx, c, sd, f)
	case "cash":
		if !c.p.Can(PermSchoolManage) {
			return s.schoolDenied(ctx, c, "school.words.denied_manage")
		}
		cs := &chatSchool{Do: "cash", Said: sd.Name, AmountKobo: sd.AmountKobo, How: sd.How, Payer: f.payer}
		if sd.For != "" {
			cs.Said = sd.For
		}
		switch {
		case f.two:
			one := strings.TrimSpace(ssAnd.Split(cs.Said, 2)[0])
			return c.say(ctx, s, c.t("school.words.one_child", "name", whatsapp.SafeText(one)))
		case len(f.students) == 0:
			return c.say(ctx, s, c.t("school.words.no_student", "name", whatsapp.SafeText(cs.Said), "org", whatsapp.SafeText(c.tenant.Name)))
		case len(f.students) == 1 && !f.elsewhere:
			cs.Student = f.students[0].ID
			return s.schoolCashHow(ctx, c, cs)
		}
		return s.schoolPick(ctx, c, cs, f.students)
	case "approve", "publish", "how":
		return s.schoolResults(ctx, c, sd, f)
	}
	return nil
}

func (s *Server) saveSchool(ctx context.Context, c *chat, state string, cs *chatSchool) error {
	return s.saveSession(ctx, c, state, chatData{School: cs}, waPendingTTL)
}

// schoolPick offers the students a name matches, by number.
func (s *Server) schoolPick(ctx context.Context, c *chat, cs *chatSchool, found []schools.Student) error {
	cs.Phase, cs.Pick = "pick", nil
	found = found[:min(len(found), 9)]
	lines := make([]string, len(found))
	for i, st := range found {
		cs.Pick = append(cs.Pick, st.ID)
		lines[i] = fmt.Sprintf("%d. %s, %s (%s)", i+1, whatsapp.SafeText(st.Name), whatsapp.SafeText(st.Class), whatsapp.SafeText(st.AdmissionNumber))
	}
	if err := s.saveSchool(ctx, c, stateCollecting, cs); err != nil {
		return err
	}
	schoolSee(c, "", "")
	return c.say(ctx, s, c.t("school.words.which", "name", whatsapp.SafeText(cs.Said), "list", strings.Join(lines, "\n")))
}

// schoolWaitingReply answers while a school word waits: a number for a
// pick, how a payment was made, yes or no to a read-back; anything else
// lets it go and is read as a new message.
func (s *Server) schoolWaitingReply(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	cs := c.data.School
	need := PermSchoolManage
	if cs.Do == "balance" || cs.Do == "clear" {
		need = PermSchoolRead
	}
	if !c.p.Can(need) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		if need == PermSchoolRead {
			return true, s.schoolDenied(ctx, c, "school.words.denied_read")
		}
		return true, s.schoolDenied(ctx, c, "school.words.denied_manage")
	}
	switch cs.Phase {
	case "pick":
		var id uuid.UUID
		if n, err := strconv.Atoi(strings.TrimSpace(text)); err != nil {
			// By their class, or the rest of their name.
			one, ok, err := s.schoolPicked(ctx, c, cs, text)
			if err != nil {
				return true, err
			}
			if !ok {
				break
			}
			id = one
		} else if n < 1 || n > len(cs.Pick) {
			return true, c.say(ctx, s, c.t("wa.rows.pick_again", "max", strconv.Itoa(len(cs.Pick))))
		} else {
			id = cs.Pick[n-1]
		}
		cs.Pick = nil
		switch cs.Do {
		case "balance", "clear":
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return true, err
			}
			if cs.Do == "clear" {
				return true, s.schoolClearOne(ctx, c, id)
			}
			return true, s.schoolBalance(ctx, c, id)
		case "remind":
			return true, s.schoolRemindAsk(ctx, c, cs, []uuid.UUID{id}, "")
		case "cash":
			cs.Student = id
			return true, s.schoolCashHow(ctx, c, cs)
		}
	case "how":
		how := schoolHow(cmd)
		switch strings.TrimSpace(cmd) {
		case "1":
			how = "cash"
		case "2":
			how = "transfer"
		case "3":
			how = "pos"
		}
		if how == "" {
			break
		}
		cs.How = how
		return true, s.schoolCashConfirm(ctx, c, cs)
	case "confirm":
		switch cmd {
		case "yes", "y", "ok", "okay", "send", "record":
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return true, err
			}
			if cs.Do == "remind" {
				return true, s.schoolRemindSend(ctx, c, cs)
			}
			return true, s.schoolCashPost(ctx, c, cs)
		case "no", "n":
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return true, err
			}
			if cs.Do == "cash" {
				return true, c.say(ctx, s, c.t("school.words.cash_none", "name", whatsapp.SafeText(cs.Said)))
			}
			return true, c.say(ctx, s, c.t("school.words.nothing_done"))
		}
		return true, c.say(ctx, s, c.t("wa.rows.reminder"), tableYesButtons(c)...)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return true, err
	}
	c.state, c.data = stateIdle, chatData{}
	return false, nil
}

// --- who owes ---

// schoolWhen is how late a debtor is, or what they promised.
func schoolWhen(c *chat, d schools.Debtor) string {
	switch {
	case d.Promise != nil && d.Promise.Status == schools.PromiseOpen:
		return c.t("school.words.promised", "date", humanDate(d.Promise.PromisedOn))
	case d.DaysPastDue > 0:
		return c.t("school.words.days_late", "days", strconv.Itoa(d.DaysPastDue))
	}
	return c.t("school.words.not_due")
}

// schoolOwes answers who owes, in a class, a level or the whole school.
func (s *Server) schoolOwes(ctx context.Context, c *chat, sd schoolSaid, f schoolFound) error {
	if !f.whole && len(f.classes) == 0 {
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.no_class", "class", whatsapp.SafeText(sd.Class), "org", whatsapp.SafeText(c.tenant.Name)))
	}
	var d schools.Debtors
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		d, err = s.schoolsSvc().Debtors(ctx, tx, c.tenant.ID, schools.DebtorFilter{})
		return err
	}); err != nil {
		return err
	}
	in := map[uuid.UUID]bool{}
	for _, cl := range f.classes {
		in[cl.ID] = true
	}
	var list []schools.Debtor
	var total int64
	overdue := 0
	for _, x := range d.Debtors {
		if !f.whole && !in[x.ClassID] {
			continue
		}
		list = append(list, x)
		total += x.BalanceKobo
		if x.DaysPastDue > 0 {
			overdue++
		}
	}
	who := c.t("school.words.whole_school")
	query := ""
	if !f.whole {
		who = classesLabel(f.classes)
		if len(f.classes) == 1 {
			query = "class=" + f.classes[0].ID.String()
		} else {
			query = "level=" + url.QueryEscape(f.classes[0].Name)
		}
	}
	schoolSee(c, "school_debtors", query)
	if len(list) == 0 {
		return c.say(ctx, s, c.t("school.words.owes_none", "who", whatsapp.SafeText(who)))
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].BalanceKobo > list[j].BalanceKobo })
	who = capitalFirst(who)
	head := c.t("school.words.owes", "who", whatsapp.SafeText(who), "amount", invoicing.Naira(total), "students", strconv.Itoa(len(list)), "overdue", strconv.Itoa(overdue))
	if len(list) == 1 {
		head = c.t("school.words.owes_one", "who", whatsapp.SafeText(who), "amount", invoicing.Naira(total), "overdue", strconv.Itoa(overdue))
	}
	lines := []string{head, c.t("school.words.owes_most")}
	for _, x := range list[:min(len(list), 3)] {
		name := x.Name
		if name == "" || name == schools.Erased {
			name = x.AdmissionNumber
		}
		lines = append(lines, "• "+c.t("school.words.owes_line", "name", whatsapp.SafeText(name), "class", whatsapp.SafeText(x.Class),
			"amount", invoicing.Naira(x.BalanceKobo), "when", schoolWhen(c, x)))
	}
	lines = append(lines, c.t("school.words.see_debtors", "count", strconv.Itoa(len(list))))
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// --- a student's balance ---

// schoolBalance answers one student's balance: their class, what they
// owe and how late, their last payment and their family.
func (s *Server) schoolBalance(ctx context.Context, c *chat, id uuid.UUID) error {
	var st schools.StudentDetail
	var ch schools.StudentChasing
	var lastKobo int64
	var lastAt *time.Time
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if st, err = s.schoolsSvc().Student(ctx, tx, c.tenant.ID, id.String()); err != nil {
			return err
		}
		if ch, err = s.schoolsSvc().StudentChasing(ctx, tx, c.tenant.ID, id.String()); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT p.amount_kobo, p.created_at FROM customer_invoice_payments p JOIN school_term_invoices ti ON ti.invoice_id = p.invoice_id
			WHERE ti.tenant_id = $1 AND ti.student_id = $2 AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
			ORDER BY p.created_at DESC LIMIT 1`, c.tenant.ID, id).Scan(&lastKobo, &lastAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}); err != nil {
		return err
	}
	name := whatsapp.SafeText(st.Name)
	args := []string{"name", name, "class", whatsapp.SafeText(st.Class), "number", whatsapp.SafeText(st.AdmissionNumber), "amount", invoicing.Naira(ch.BalanceKobo)}
	var lines []string
	if ch.BalanceKobo > 0 {
		lines = append(lines, c.t("school.words.balance", args...))
		if ch.DaysPastDue > 0 {
			var late int64
			for _, inv := range ch.Invoices {
				if inv.DueOn != "" && inv.DueOn < time.Now().In(lagos()).Format(time.DateOnly) {
					late += inv.DueKobo
				}
			}
			lines = append(lines, c.t("school.words.overdue", "amount", invoicing.Naira(late), "days", strconv.Itoa(ch.DaysPastDue)))
		}
	} else {
		lines = append(lines, c.t("school.words.balance_none", args...))
	}
	if lastAt != nil {
		lines = append(lines, c.t("school.words.last_paid", "amount", invoicing.Naira(lastKobo), "date", lastAt.In(lagos()).Format("2 Jan 2006")))
	} else {
		lines = append(lines, c.t("school.words.never_paid"))
	}
	for _, p := range ch.Promises {
		if p.Status == schools.PromiseOpen {
			lines = append(lines, c.t("school.words.promise", "date", humanDate(p.PromisedOn)))
			break
		}
	}
	if ch.Plan != nil {
		switch ch.Plan.State {
		case schools.PlanGood:
			lines = append(lines, c.t("school.words.plan_good"))
		case schools.PlanArrears:
			lines = append(lines, c.t("school.words.plan_arrears"))
		}
	}
	if st.Family == nil {
		lines = append(lines, c.t("school.words.no_family"))
	} else {
		var gs, sibs []string
		for _, g := range st.Family.Guardians {
			if g.Name != "" && g.Name != schools.Erased {
				gs = append(gs, whatsapp.SafeText(g.Name))
			}
		}
		for _, x := range st.Family.Students {
			if x.ID != st.ID && x.Name != schools.Erased {
				sibs = append(sibs, whatsapp.SafeText(x.Name))
			}
		}
		switch {
		case len(gs) == 0:
			lines = append(lines, c.t("school.words.no_family"))
		case len(sibs) > 0:
			lines = append(lines, c.t("school.words.family_with", "guardians", strings.Join(gs, ", "), "siblings", strings.Join(sibs, ", ")))
		default:
			lines = append(lines, c.t("school.words.family", "guardians", strings.Join(gs, ", ")))
		}
	}
	schoolSee(c, "school_student", "id="+st.ID.String())
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// --- today's collections ---

// schoolPaidBys are the ways money came, in the Overview's order.
var schoolPaidBys = []string{schools.PaidByAccount, schools.PaidByCard, schools.PaidByCash, schools.PaidByTransfer, schools.PaidByOther}

// schoolToday answers what came in for school fees today, Lagos time, by
// how it came, and what waits for a second person.
func (s *Server) schoolToday(ctx context.Context, c *chat) error {
	start := lagosToday(time.Now())
	type way struct {
		n    int
		kobo int64
	}
	ways := map[string]way{}
	var waitN int
	var waitKobo int64
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT CASE WHEN e.id IS NULL THEN 'other' WHEN e.kind = 'cash' THEN 'cash' WHEN e.kind = 'pos_sale' THEN 'card'
				WHEN e.kind = 'statement' THEN 'transfer' WHEN e.kind = 'account_credit' OR mc.how = 'account' THEN 'account' ELSE 'other' END,
				count(*), COALESCE(sum(p.amount_kobo), 0)
			FROM customer_invoice_payments p JOIN school_term_invoices ti ON ti.invoice_id = p.invoice_id
			LEFT JOIN money_entries e ON e.id = p.entry_id LEFT JOIN money_entry_customers mc ON mc.entry_id = e.id
			WHERE ti.tenant_id = $1 AND p.created_at >= $2 AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
			GROUP BY 1`, c.tenant.ID, start)
		if err != nil {
			return err
		}
		for rows.Next() {
			var how string
			var w way
			if err := rows.Scan(&how, &w.n, &w.kobo); err != nil {
				rows.Close()
				return err
			}
			x := ways[how]
			x.n += w.n
			x.kobo += w.kobo
			ways[how] = x
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(amount_kobo), 0) FROM school_pending_postings
			WHERE tenant_id = $1 AND status = 'pending' AND kind = 'cash_posting' AND requested_at >= $2`, c.tenant.ID, start).Scan(&waitN, &waitKobo)
	}); err != nil {
		return err
	}
	schoolSee(c, "school_payments", "")
	var total int64
	n := 0
	var lines []string
	for _, how := range schoolPaidBys {
		w, ok := ways[how]
		if !ok || w.n == 0 {
			continue
		}
		total += w.kobo
		n += w.n
		lines = append(lines, "• "+c.t("school.words.today_line", "how", c.t("school.words.by."+how), "amount", invoicing.Naira(w.kobo), "count", strconv.Itoa(w.n)))
	}
	out := []string{c.t("school.words.today_none")}
	if n > 0 {
		out = append([]string{c.t("school.words.today", "amount", invoicing.Naira(total), "count", strconv.Itoa(n))}, lines...)
	}
	if waitN > 0 {
		out = append(out, c.t("school.words.today_waiting", "amount", invoicing.Naira(waitKobo)))
	}
	return c.say(ctx, s, strings.Join(out, "\n"))
}

// --- reminders ---

// schoolRemindFound reads back a reminder to those found: a class's
// debtors, a family's, or one student's (several of one name picked).
func (s *Server) schoolRemindFound(ctx context.Context, c *chat, sd schoolSaid, f schoolFound) error {
	cs := &chatSchool{Do: "remind", Said: sd.Name}
	switch {
	case f.whole || len(f.classes) > 0:
		in := map[uuid.UUID]bool{}
		for _, cl := range f.classes {
			in[cl.ID] = true
		}
		var ids []uuid.UUID
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			d, err := s.schoolsSvc().Debtors(ctx, tx, c.tenant.ID, schools.DebtorFilter{})
			if err != nil {
				return err
			}
			// The longest owing first, as many as one send takes.
			list := slices.DeleteFunc(d.Debtors, func(x schools.Debtor) bool { return !f.whole && !in[x.ClassID] })
			sort.SliceStable(list, func(i, j int) bool { return list[i].DaysPastDue > list[j].DaysPastDue })
			for _, x := range list {
				ids = append(ids, x.StudentID)
			}
			return nil
		}); err != nil {
			return err
		}
		who := classesLabel(f.classes)
		if f.whole {
			who = c.t("school.words.whole_school")
		}
		return s.schoolRemindAsk(ctx, c, cs, ids, who)
	case len(f.students) == 0 && slClassLike.MatchString(sd.Name):
		return c.say(ctx, s, c.t("school.words.no_class", "class", whatsapp.SafeText(sd.Name), "org", whatsapp.SafeText(c.tenant.Name)))
	case len(f.students) == 0:
		return c.say(ctx, s, c.t("school.words.no_student", "name", whatsapp.SafeText(sd.Name), "org", whatsapp.SafeText(c.tenant.Name)))
	case f.family:
		ids := make([]uuid.UUID, len(f.students))
		for i, st := range f.students {
			ids[i] = st.ID
		}
		return s.schoolRemindAsk(ctx, c, cs, ids, sd.Name)
	case len(f.students) == 1 && !f.elsewhere:
		return s.schoolRemindAsk(ctx, c, cs, []uuid.UUID{f.students[0].ID}, "")
	}
	return s.schoolPick(ctx, c, cs, f.students)
}

// schoolRemindAsk reads the reminder back as it will go: to whom, for
// which children and what they owe, the message itself, and who is left
// out and why; nobody owing is said so.
func (s *Server) schoolRemindAsk(ctx context.Context, c *chat, cs *chatSchool, ids []uuid.UUID, who string) error {
	var plan schools.ReminderPlan
	var owing []schools.Debtor
	var names []string
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if owing, err = s.schoolsSvc().OwingDebtors(ctx, tx, c.tenant.ID, ids); err != nil {
			return err
		}
		if who == "" && len(ids) == 1 {
			st, err := s.schoolsSvc().Student(ctx, tx, c.tenant.ID, ids[0].String())
			if err != nil {
				return err
			}
			names = append(names, st.Name)
		}
		sort.SliceStable(owing, func(i, j int) bool { return owing[i].DaysPastDue > owing[j].DaysPastDue })
		owing = owing[:min(len(owing), schools.MaxRemind)]
		plan, err = s.schoolsSvc().PlanReminders(ctx, tx, c.tenant.ID, owing)
		return err
	}); err != nil {
		return err
	}
	if who == "" && len(names) > 0 {
		who = names[0]
	}
	cs.Who = who
	if len(owing) == 0 {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("school.words.remind_none", "who", whatsapp.SafeText(who)))
	}
	var lines []string
	if len(plan.Families) > 0 {
		first := plan.Families[0]
		to := c.t("school.words.the_family")
		if len(first.Guardians) > 0 {
			to = strings.Join(first.Guardians, ", ")
		}
		if len(plan.Families) == 1 {
			var kids []string
			for _, d := range first.Students {
				kids = append(kids, c.t("school.words.child", "name", whatsapp.SafeText(schoolDebtorName(d)), "class", whatsapp.SafeText(d.Class),
					"amount", invoicing.Naira(d.BalanceKobo)))
			}
			lines = append(lines, c.t("school.words.remind_one", "to", whatsapp.SafeText(to), "children", strings.Join(kids, "; "),
				"rung", strconv.Itoa(first.Rung), "text", whatsapp.SafeText(first.Text)))
		} else {
			var total int64
			students := 0
			for _, f := range plan.Families {
				total += f.BalanceKobo
				students += len(f.Students)
			}
			lines = append(lines, c.t("school.words.remind_many", "families", strconv.Itoa(len(plan.Families)), "students", strconv.Itoa(students),
				"who", whatsapp.SafeText(who), "amount", invoicing.Naira(total), "to", whatsapp.SafeText(to), "text", whatsapp.SafeText(first.Text)))
		}
	}
	if len(ids) > schools.MaxRemind && len(owing) == schools.MaxRemind {
		lines = append(lines, c.t("school.words.remind_capped", "max", strconv.Itoa(schools.MaxRemind)))
	}
	if len(plan.Skipped) > 0 {
		var skip []string
		for _, x := range plan.Skipped[:min(len(plan.Skipped), 5)] {
			skip = append(skip, c.t("school.words.skip_line", "name", whatsapp.SafeText(schoolDebtorName(x.Debtor)), "reason", whatsapp.SafeText(x.Reason)))
		}
		lines = append(lines, c.t("school.words.remind_skipped", "list", strings.Join(skip, "; ")))
	}
	if len(plan.Families) == 0 {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, strings.Join(append([]string{c.t("school.words.remind_sent_none")}, lines...), "\n"))
	}
	schoolReminderSee(c, cs.Who, plan)
	cs.Phase, cs.Students, cs.Nonce = "confirm", plan.Students(), uuid.NewString()
	if err := s.saveSchool(ctx, c, stateConfirming, cs); err != nil {
		return err
	}
	return c.say(ctx, s, strings.Join(lines, "\n\n")+"\n\n"+c.t("school.words.reply_yes"), tableYesButtons(c)...)
}

// schoolDebtorName is a debtor as said back: their name, or their
// admission number when it is erased.
func schoolDebtorName(d schools.Debtor) string {
	if d.Name == "" || d.Name == schools.Erased {
		return d.AdmissionNumber
	}
	return d.Name
}

// schoolSendKey is what makes a send or a posting once: the voice
// command's own id when said by voice (read again on Send), else the
// read-back's.
func schoolSendKey(c *chat, cs *chatSchool) string {
	if id, ok := strings.CutPrefix(c.addr, voiceAddrPrefix); ok {
		return "voice:" + id
	}
	return "chat:" + cs.Nonce
}

// schoolRemindSend sends the reminders agreed through the school's
// reminders: each family at its next rung, worked out afresh, once per
// key.
func (s *Server) schoolRemindSend(ctx context.Context, c *chat, cs *chatSchool) error {
	var plan schools.ReminderPlan
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		owing, err := s.schoolsSvc().OwingDebtors(ctx, tx, c.tenant.ID, cs.Students)
		if err != nil {
			return err
		}
		plan, err = s.schoolsSvc().PlanReminders(ctx, tx, c.tenant.ID, owing)
		return err
	}); err != nil {
		return err
	}
	byRung := map[int][]uuid.UUID{}
	for _, f := range plan.Families {
		for _, d := range f.Students {
			byRung[f.Rung] = append(byRung[f.Rung], d.StudentID)
		}
	}
	key := schoolSendKey(c, cs)
	sent, skipped := 0, 0
	families := map[uuid.UUID]bool{}
	var reasons []string
	for rung := 1; rung <= 3; rung++ {
		ids := byRung[rung]
		if len(ids) == 0 {
			continue
		}
		k := key + ":r" + strconv.Itoa(rung)
		out, err := s.schoolsSvc().SendReminders(ctx, c.tenant.ID, schools.RemindIn{Students: ids, Rung: rung, Key: k}, c.p.Actor())
		if errors.Is(err, schools.ErrInvalid) || errors.Is(err, schools.ErrState) {
			schoolSee(c, "", "")
			c.notSent = sent == 0
			return c.say(ctx, s, c.t("school.words.refused", "reason", whatsapp.SafeText(schools.Plain(err))))
		}
		if err != nil {
			return err
		}
		sent += out.Sent
		skipped += out.Skipped
		for _, r := range out.Results {
			if r.Status == schools.RemindSent && r.FamilyID != nil {
				families[*r.FamilyID] = true
			} else if r.Reason != "" && len(reasons) < 3 {
				reasons = append(reasons, r.Reason)
			}
		}
		if !out.Replayed {
			raw, _ := json.Marshal(map[string]any{"rung": rung, "chosen": len(ids), "sent": out.Sent, "skipped": out.Skipped, "via": "chat"})
			if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, $2, $3, 'school.reminders.send', $4, $5)`, c.tenant.ID, c.p.ActorType(), c.p.Actor(), k, raw)
				return err
			}); err != nil {
				return err
			}
		}
	}
	schoolSee(c, "school_debtors", "")
	if sent == 0 {
		c.notSent = true
		msg := c.t("school.words.remind_sent_none")
		if len(reasons) > 0 {
			msg += " " + whatsapp.SafeText(strings.Join(reasons, "; "))
		}
		return c.say(ctx, s, msg)
	}
	return c.say(ctx, s, c.t("school.words.remind_sent", "families", strconv.Itoa(len(families)), "students", strconv.Itoa(sent)))
}

// --- cash and transfers ---

// schoolCashHow asks how a payment was made when the words did not say.
func (s *Server) schoolCashHow(ctx context.Context, c *chat, cs *chatSchool) error {
	if cs.How != "" {
		return s.schoolCashConfirm(ctx, c, cs)
	}
	cs.Phase = "how"
	if err := s.saveSchool(ctx, c, stateCollecting, cs); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("school.words.ask_how", "name", whatsapp.SafeText(cs.Said), "amount", invoicing.Naira(cs.AmountKobo)))
}

// schoolApprover is who a payment waits for: the one person who may
// approve it, by name, or "a second person".
func (s *Server) schoolApprover(ctx context.Context, tx pgx.Tx, c *chat) (string, error) {
	me := c.p.Human()
	name, err := schoolOneApprover(ctx, tx, c.tenant.ID, &me)
	if err != nil || name != "" {
		return name, err
	}
	return c.t("school.words.second_person"), nil
}

// schoolOneApprover is the one person who may decide a request asked by
// requester (never them), by name; "" when several can, or none, or the
// one has no name.
func schoolOneApprover(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, requester *uuid.UUID) (string, error) {
	ids, err := schools.Approvers(ctx, tx, tenant)
	if err != nil {
		return "", err
	}
	ids = slices.DeleteFunc(ids, func(id uuid.UUID) bool { return requester != nil && id == *requester })
	if len(ids) != 1 {
		return "", nil
	}
	var name string
	if err := tx.QueryRow(ctx, `SELECT btrim(name) FROM users WHERE id = $1`, ids[0]).Scan(&name); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return name, nil
}

// schoolCashConfirm reads a payment back: how much, how, from whom, for
// which student, what they owe now, and whether it waits for a second
// person.
func (s *Server) schoolCashConfirm(ctx context.Context, c *chat, cs *chatSchool) error {
	var st schools.StudentDetail
	var owed int64
	var waits bool
	var approver string
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if st, err = s.schoolsSvc().Student(ctx, tx, c.tenant.ID, cs.Student.String()); err != nil {
			return err
		}
		ch, err := s.schoolsSvc().StudentChasing(ctx, tx, c.tenant.ID, cs.Student.String())
		if err != nil {
			return err
		}
		owed = ch.BalanceKobo
		// Weighed as posting it will be: with what was entered for the
		// student without a second person, within the window.
		if waits, err = s.schoolsSvc().CashWaits(ctx, tx, c.tenant.ID, cs.Student, cs.AmountKobo); err != nil {
			return err
		}
		approver, err = s.schoolApprover(ctx, tx, c)
		return err
	}); err != nil {
		return err
	}
	cs.Phase, cs.Nonce = "confirm", uuid.NewString()
	if err := s.saveSchool(ctx, c, stateConfirming, cs); err != nil {
		return err
	}
	args := []string{"amount", invoicing.Naira(cs.AmountKobo), "how", c.t("school.words.kind." + cs.How), "name", whatsapp.SafeText(st.Name),
		"class", whatsapp.SafeText(st.Class), "owed", invoicing.Naira(owed)}
	msg := c.t("school.words.cash_confirm", args...)
	if cs.Payer != "" {
		msg = c.t("school.words.cash_confirm_from", append(args, "payer", whatsapp.SafeText(cs.Payer))...)
	}
	if waits {
		msg += "\n" + c.t("school.words.cash_waits_note", "approver", whatsapp.SafeText(approver))
	}
	return c.say(ctx, s, msg+"\n\n"+c.t("school.words.reply_yes"), tableYesButtons(c)...)
}

// schoolCashPost posts the payment agreed as POST /schools/payments does:
// at once, or waiting for a second person, who is told as for any
// request.
func (s *Server) schoolCashPost(ctx context.Context, c *chat, cs *chatSchool) error {
	note := ""
	if cs.Payer != "" {
		note = "Paid by " + cs.Payer
	}
	in := schools.PostingIn{Student: cs.Student.String(), AmountKobo: cs.AmountKobo, How: cs.How, Note: note, Key: schoolSendKey(c, cs)}
	posting, parts, err := s.schoolsSvc().PostPayment(ctx, c.tenant.ID, in, c.p.Actor())
	var an *schools.ApprovalNeeded
	waits := errors.As(err, &an)
	if waits {
		posting, err = an.Request, nil
	}
	if errors.Is(err, schools.ErrInvalid) || errors.Is(err, schools.ErrState) || errors.Is(err, schools.ErrNotFound) {
		return c.say(ctx, s, c.t("school.words.refused", "reason", whatsapp.SafeText(schools.Plain(err))))
	}
	if err != nil {
		return err
	}
	if !waits {
		if err := s.schoolsSvc().PostedAfter(ctx, c.tenant.ID, parts); err != nil {
			s.Logger.Warn("schools: paid signal after a posting from the chat", "posting", posting.ID, "err", err)
		}
	}
	var st schools.StudentDetail
	var owed int64
	var approver string
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if st, err = s.schoolsSvc().Student(ctx, tx, c.tenant.ID, cs.Student.String()); err != nil {
			return err
		}
		ch, err := s.schoolsSvc().StudentChasing(ctx, tx, c.tenant.ID, cs.Student.String())
		if err != nil {
			return err
		}
		owed = ch.BalanceKobo
		if approver, err = s.schoolApprover(ctx, tx, c); err != nil {
			return err
		}
		if !posting.Created && !waits {
			return nil
		}
		action, detail := "school.payment.post", map[string]any{"amount_kobo": posting.AmountKobo, "student": posting.StudentID, "how": cs.How, "parts": len(parts), "via": "chat"}
		if waits {
			action, detail = "school.approval.request", map[string]any{"kind": posting.Kind, "amount_kobo": posting.AmountKobo, "student": posting.StudentID, "how": cs.How, "via": "chat"}
		}
		raw, _ := json.Marshal(detail)
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, $2, $3, $4, $5, $6)`, c.tenant.ID, c.p.ActorType(), c.p.Actor(), action, posting.ID.String(), raw)
		return err
	}); err != nil {
		return err
	}
	if c.made != nil {
		c.made("school_payment", posting.ID)
	}
	name := whatsapp.SafeText(st.Name)
	if waits {
		return c.say(ctx, s, c.t("school.words.cash_waits", "what", c.t("school.words.what."+cs.How), "amount", invoicing.Naira(cs.AmountKobo), "name", name,
			"approver", whatsapp.SafeText(approver)))
	}
	msg := c.t("school.words.cash_recorded", "what", c.t("school.words.what."+cs.How), "amount", invoicing.Naira(cs.AmountKobo), "name", name,
		"class", whatsapp.SafeText(st.Class), "owed", invoicing.Naira(owed))
	if posting.Result != nil {
		for _, p := range posting.Result.Parts {
			if p.ReceiptNumber != "" {
				msg += " " + c.t("school.words.receipt", "number", p.ReceiptNumber)
				break
			}
		}
	}
	return c.say(ctx, s, msg)
}

// --- results ---

// schoolViewer is who asks, as the results engine checks them.
func schoolViewer(c *chat) schools.Viewer {
	return schools.Viewer{UserID: c.p.UserID, Manage: c.p.Can(PermSchoolResultsManage), Approve: c.p.Can(PermSchoolResultsApprove), Read: c.p.Can(PermSchoolRead)}
}

// schoolResults answers the head's words: approve and publish say what to
// check and where (nothing is approved or published from the chat); how a
// class did gives its average and the subject most failed, as the person
// may see the class's results.
func (s *Server) schoolResults(ctx context.Context, c *chat, sd schoolSaid, f schoolFound) error {
	if (sd.Do == "approve" || sd.Do == "publish") && !c.p.Can(PermSchoolResultsApprove) {
		return s.schoolDenied(ctx, c, "school.words.denied_results")
	}
	want := map[uuid.UUID]bool{}
	for _, cl := range f.classes {
		want[cl.ID] = true
	}
	if sd.Do == "approve" && !f.whole && len(f.classes) == 0 {
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.no_class", "class", whatsapp.SafeText(sd.Class), "org", whatsapp.SafeText(c.tenant.Name)))
	}
	var rt schools.ResultsTerm
	results := map[uuid.UUID]schools.ClassResult{}
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		if rt, err = s.schoolsSvc().ResultsClasses(ctx, tx, c.tenant.ID, nil, schoolViewer(c)); err != nil {
			return err
		}
		if sd.Do != "how" {
			return nil
		}
		for _, row := range rt.Classes {
			if !want[row.ClassID] {
				continue
			}
			r, err := s.schoolsSvc().ClassResultOf(ctx, tx, c.tenant.ID, rt.Term.ID, row.ClassID, schoolViewer(c))
			if errors.Is(err, schools.ErrNotYours) {
				continue
			}
			if err != nil {
				return err
			}
			results[row.ClassID] = r
		}
		return nil
	})
	if errors.Is(err, schools.ErrNotYours) || errors.Is(err, schools.ErrNotFound) || errors.Is(err, schools.ErrOff) {
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.denied_see_results", "class", whatsapp.SafeText(sd.Class)))
	}
	if err != nil {
		return err
	}
	rows := slices.DeleteFunc(slices.Clone(rt.Classes), func(r schools.ResultsClassRow) bool { return !f.whole && !want[r.ClassID] })
	who := c.t("school.words.whole_school")
	if !f.whole {
		who = classesLabel(f.classes)
	}
	switch sd.Do {
	case "publish":
		schoolSee(c, "school_results", "")
		var approved []string
		for _, r := range rows {
			if r.State == schools.ResultApproved {
				approved = append(approved, whatsapp.SafeText(r.Class))
			}
		}
		msg := c.t("school.words.publish")
		if len(approved) > 0 {
			msg += "\n" + c.t("school.words.publish_waiting", "count", strconv.Itoa(len(approved)), "classes", strings.Join(approved, ", "))
		}
		return c.say(ctx, s, msg)
	case "approve":
		var ready []schools.ResultsClassRow
		for _, r := range rows {
			if r.State == schools.ResultReady {
				ready = append(ready, r)
			}
		}
		if len(rows) == 1 {
			r := rows[0]
			schoolSee(c, "school_results", "class="+r.ClassID.String()+"&term="+rt.Term.ID.String())
			cl := whatsapp.SafeText(r.Class)
			switch r.State {
			case schools.ResultReady:
				return c.say(ctx, s, c.t("school.words.approve_ready", "class", cl))
			case schools.ResultApproved:
				return c.say(ctx, s, c.t("school.words.approve_approved", "class", cl))
			case schools.ResultPublished:
				return c.say(ctx, s, c.t("school.words.approve_published", "class", cl))
			}
			waiting := whatsapp.SafeText(strings.Join(r.Waiting, ", "))
			if waiting == "" {
				return c.say(ctx, s, c.t("school.words.approve_none", "who", cl))
			}
			return c.say(ctx, s, c.t("school.words.approve_waiting", "class", cl, "waiting", waiting))
		}
		schoolSee(c, "school_results", "tab=to_check")
		if len(ready) == 0 {
			return c.say(ctx, s, c.t("school.words.approve_none", "who", whatsapp.SafeText(who)))
		}
		names := make([]string, len(ready))
		for i, r := range ready {
			names[i] = whatsapp.SafeText(r.Class)
		}
		return c.say(ctx, s, c.t("school.words.approve_many", "count", strconv.Itoa(len(ready)), "classes", strings.Join(names, ", ")))
	}
	// How a class did.
	query := ""
	if len(f.classes) == 1 {
		query = "class=" + f.classes[0].ID.String() + "&term=" + rt.Term.ID.String()
	}
	var lines []string
	for _, row := range rows {
		r, ok := results[row.ClassID]
		if !ok || r.View != schools.ViewClass || r.Results == nil || r.Results.Average == nil {
			continue
		}
		switch r.State {
		case schools.ResultReady, schools.ResultApproved, schools.ResultPublished:
		default:
			continue
		}
		var worst *schools.SubjectSummary
		for i := range r.Results.Subjects {
			sm := &r.Results.Subjects[i]
			if sm.Students == 0 || sm.Students-sm.Passed == 0 {
				continue
			}
			if worst == nil || sm.Students-sm.Passed > worst.Students-worst.Passed {
				worst = sm
			}
		}
		avg := strconv.FormatFloat(*r.Results.Average, 'f', -1, 64)
		if worst == nil {
			lines = append(lines, c.t("school.words.how_none_failed", "class", whatsapp.SafeText(r.Class), "average", avg))
			continue
		}
		lines = append(lines, c.t("school.words.how_line", "class", whatsapp.SafeText(r.Class), "average", avg, "subject", whatsapp.SafeText(worst.Name),
			"failed", strconv.Itoa(worst.Students-worst.Passed), "students", strconv.Itoa(worst.Students)))
	}
	if len(lines) == 0 {
		schoolSee(c, "", "")
		return c.say(ctx, s, c.t("school.words.how_none", "who", whatsapp.SafeText(who)))
	}
	schoolSee(c, "school_results", query)
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// --- by voice ---

// The school's words as voice commands read them: the action each is,
// and the fields a question fills (a student picked, how a payment was
// made). school.results.* are no menu's actions: the head's words only.
var (
	schoolPayVoice = chatAction{ID: "school.pay", Topic: "school", Title: "Record a payment", Does: doesChanges,
		Fields: []chatField{f("who", "Which student?", "text"), f("amount", "How much was paid?", "money"), f("how", "Cash, transfer or POS?", "text")},
		Make: func(v map[string]string) string {
			if strings.TrimSpace(v["payer"]) != "" {
				return fill("{payer} paid {amount}[ {how}] for {who}")(v)
			}
			return fill("{who} paid {amount}[ {how}] for school fees")(v)
		}}
	schoolResultsVoice = map[string]chatAction{
		"approve": {ID: "school.results.check", Topic: "school", Title: "Results to check", Does: doesShow},
		"publish": {ID: "school.results.publish", Topic: "school", Title: "Publishing results", Does: doesShow},
		"how":     {ID: "school.results.how", Topic: "school", Title: "How a class did", Does: doesShow},
	}
)

// schoolVoiceActions are the actions school words are by voice.
var schoolVoiceActions = map[string]string{"owes": "school.debtors", "balance": "school.balance", "today": "school.today",
	"students": "school.students", "clear": "school.clear", "remind": "school.remind", "cash": "school.pay"}

// voiceSchoolKind reads school words said by voice, before the engine:
// the kind (read; held for a reminder; at_once for cash, unsure when
// someone else's words were sent on), the action, the amount and the
// reading a question's answer fills. ok false: not the school's words.
// Said by one who may not, it is read as a question, answered with why.
func (s *Server) voiceSchoolKind(ctx context.Context, c *chat, words string, forwarded bool) (string, string, int64, voiceReading, bool) {
	sd, _, claim, err := s.schoolRead(ctx, c, words, true)
	if err != nil || !claim {
		return "", "", 0, voiceReading{}, false
	}
	var a chatAction
	if id, ok := schoolVoiceActions[sd.Do]; ok {
		a, _ = chatActionByID(id)
	} else {
		a = schoolResultsVoice[sd.Do]
	}
	er := engineReading{Action: a.ID, Values: map[string]string{}, forwarded: forwarded}
	if sd.Name != "" {
		er.Values["who"] = sd.Name
	}
	kind, need := "read", PermSchoolRead
	switch sd.Do {
	case "remind":
		kind, need = "held", PermSchoolManage
	case "cash":
		a, need = schoolPayVoice, PermSchoolManage
		kind = "at_once"
		switch {
		case forwarded:
			kind = "unsure"
		case sd.Loose:
			kind = "waiting"
		}
		er.Action = a.ID
		if sd.For != "" {
			er.Values["who"], er.Values["payer"] = sd.For, sd.Name
		}
		er.Values["amount"] = strings.TrimSuffix(strings.TrimSuffix(fmt.Sprintf("%d.%02d", sd.AmountKobo/100, sd.AmountKobo%100), "00"), ".")
		er.Values["how"] = sd.How
		if sd.How == "" {
			er.Missing = append(er.Missing, "how")
		}
	case "approve", "publish":
		need = PermSchoolResultsApprove
	}
	if !c.p.Can(need) {
		kind = "read"
	}
	er.Sure = len(er.Missing) == 0
	return kind, a.ID, sd.AmountKobo, voiceReading{er: er, a: a, ok: true}, true
}

// voiceSchoolSays: words that are school words by their shape, for
// telling several things said at once apart.
func voiceSchoolSays(t string) bool {
	if _, ok := schoolShape(t); ok {
		return true
	}
	// A looser one stands by itself only when it says what to do or asks:
	// "the ones owing" is of the sentence it is in.
	return ssStarts.MatchString(t) && slices.ContainsFunc(schoolReadings(t, false, nil), func(sd schoolSaid) bool { return sd.Cue })
}

var ssStarts = regexp.MustCompile(`(?i)^\W*(?:(?:and|then|also|please|abeg)\W+)*(?:remind|send|nudge|chase|how|who|which|what|is|are|has|have|can|show|list|check)\b`)

// voiceSchoolQuestion is what a school word waiting by voice asks: which
// student, with each as a tap (their name and class, answered by their
// admission number), or how a payment was made.
func (s *Server) voiceSchoolQuestion(ctx context.Context, c *chat) (voiceQuestion, bool) {
	cs := c.data.School
	if cs == nil || c.state == stateIdle {
		return voiceQuestion{}, false
	}
	switch cs.Phase {
	case "pick":
		q := voiceQuestion{ask: "customer", text: "Which " + cs.Said + "?"}
		_ = chatTx(ctx, s, c, func(tx pgx.Tx) error {
			for _, id := range cs.Pick {
				st, err := s.schoolsSvc().Student(ctx, tx, c.tenant.ID, id.String())
				if err != nil {
					return err
				}
				q.choices = append(q.choices, VoiceChoice{Label: st.Name + ", " + st.Class, Value: st.AdmissionNumber})
			}
			return nil
		})
		return q, true
	case "how":
		of := ""
		_ = chatTx(ctx, s, c, func(tx pgx.Tx) error {
			st, err := s.schoolsSvc().Student(ctx, tx, c.tenant.ID, cs.Student.String())
			if err == nil {
				of = " for " + schoolStudentName(st.Name, st.AdmissionNumber) + ", " + st.Class + ","
			}
			return err
		})
		return voiceQuestion{ask: "words", text: "How was the " + naira(cs.AmountKobo) + of + " paid?",
			choices: []VoiceChoice{{Label: "Cash", Value: "cash"}, {Label: "Transfer", Value: "transfer"}, {Label: "POS", Value: "pos"}}}, true
	}
	return voiceQuestion{}, false
}

// schoolPaymentUndoable: a payment said by voice is undone only while it
// waits for its second person; once posted, it is reversed as any is.
func schoolPaymentUndoable(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_pending_postings WHERE tenant_id = $1 AND id = $2 AND kind = 'cash_posting' AND status = 'pending')`,
		tenant, id).Scan(&ok)
	return ok, err
}

// schoolPaymentWithdrawTx withdraws a payment still waiting: declined by
// who undid it, so it leaves the approvers' list and never counts.
func schoolPaymentWithdrawTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string) error {
	tag, err := tx.Exec(ctx, `UPDATE school_pending_postings SET status = 'declined', decided_by = $3, decided_at = now(), decision_reason = 'Withdrawn: undone by voice'
		WHERE tenant_id = $1 AND id = $2 AND kind = 'cash_posting' AND status = 'pending'`, tenant, id, by)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("%w: it was approved or declined since; change it where it is kept", errConflict)
	}
	return nil
}

// voiceSchoolOn: the business is a school, Schools on and set up, for
// who says the commands.
func (s *Server) voiceSchoolOn(ctx context.Context, tenant, user uuid.UUID) bool {
	c, ok := s.voiceChatOf(ctx, voiceJob{tenant: tenant, user: user}, &voiceChannel{webChannel: webChannel{s: s, tenant: tenant}}, webAddr(user), "")
	if !ok || !s.chatAreas(ctx, c).On(areas.Schools) {
		return false
	}
	on := false
	_ = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		on, err = schools.Enabled(ctx, tx, tenant)
		return err
	})
	return on
}

// voiceSchoolWords are the school's words sent with each recording (part
// A's schools.SpeechWords: assessments, classes, subjects, fees), never a
// student's or guardian's name; nil for a business that is no school.
func (s *Server) voiceSchoolWords(ctx context.Context, tenant, user uuid.UUID) []string {
	if !s.voiceSchoolOn(ctx, tenant, user) {
		return nil
	}
	var words []string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		words, err = schools.SpeechWords(ctx, tx, tenant)
		return err
	}); err != nil {
		s.Logger.Warn("voice: the school's words", "err", err)
		return nil
	}
	if words == nil {
		words = []string{}
	}
	return words
}

// VoiceReminder is a school reminder said by voice, as it will go: to
// whom (as said), the guardian it reaches when one family is, the
// students and what they owe, and the message (its fees page link shown
// as words until sent).
type VoiceReminder struct {
	To       string                 `json:"to"`
	Guardian *VoiceReminderGuardian `json:"guardian,omitempty"`
	Students []VoiceReminderStudent `json:"students"`
	OwedKobo int64                  `json:"owed_kobo"`
	Message  string                 `json:"message"`
	// Families: how many families it goes to (the guardian and message
	// are the first's when several).
	Families int `json:"families"`
}

// VoiceReminderGuardian is who a reminder reaches, and how: WhatsApp,
// Telegram or SMS.
type VoiceReminderGuardian struct {
	Name string `json:"name"`
	Via  string `json:"via"`
}

// VoiceReminderStudent is a student a reminder is about.
type VoiceReminderStudent struct {
	Name  string `json:"name"`
	Class string `json:"class"`
}

// schoolReminderVia says a way a reminder goes as the app shows it.
var schoolReminderVia = map[string]string{"whatsapp": "WhatsApp", "telegram": "Telegram", "sms": "SMS"}

// schoolReminderSee keeps a reminder's read-back for a voice command.
func schoolReminderSee(c *chat, who string, plan schools.ReminderPlan) {
	v, ok := c.ch.(*voiceChannel)
	if !ok || len(plan.Families) == 0 {
		return
	}
	r := &VoiceReminder{To: who, Students: []VoiceReminderStudent{}, Message: plan.Families[0].Text, Families: len(plan.Families)}
	for _, f := range plan.Families {
		r.OwedKobo += f.BalanceKobo
		for _, d := range f.Students {
			r.Students = append(r.Students, VoiceReminderStudent{Name: schoolDebtorName(d), Class: d.Class})
		}
	}
	if f := plan.Families[0]; len(f.Reached) > 0 {
		via := schoolReminderVia[f.Reached[0].Via]
		if via == "" {
			via = f.Reached[0].Via
		}
		r.Guardian = &VoiceReminderGuardian{Name: f.Reached[0].Name, Via: via}
	} else if len(f.Guardians) > 0 {
		r.Guardian = &VoiceReminderGuardian{Name: f.Guardians[0], Via: "SMS"}
	}
	v.mu.Lock()
	v.reminder = r
	v.mu.Unlock()
}

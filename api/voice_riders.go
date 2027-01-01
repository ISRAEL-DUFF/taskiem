package api

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Riders by voice (docs/spec/voice.md §9.3, D12, §33; V6). A rider says
// their step and it goes through at once, the way their tap goes
// (dispatch.RiderSay, dispatch.PressSaid: riderStepTx and press), so the
// business's side, the customer's messages, the cards and the diary are
// the tap's, with "said by voice" on the business's card and its order.
//
// Who is a rider here:
//
//   - a rider business (one that delivers for others, or holds delivery
//     orders from businesses it is linked with) on its own microphone, in
//     the app and on the web (POST /v1/voice/commands), and in a voice
//     note to Taskiem from its owner: read against the delivery orders it
//     holds; where = "delivery <reference>" (a delivery's page) fixes the
//     delivery;
//   - a rider reached on WhatsApp or Telegram (a riders row by phone, or a
//     rider business's owner writing to a business's own number): their
//     voice note is put in words and read against their deliveries for
//     that business (for every business on Taskiem's own number), counted
//     in the business's voice allowance; the reply ends "Wrong one? Reply
//     WRONG and <business> is told."
//
// The words, English and Pidgin: picked up ("I don pick am", "got it"),
// on my way ("I dey come", "I dey go Yaba": before pickup it tells the
// business, after it nothing new is sent), at the door ("I don reach",
// "I'm outside"), delivered ("dropped", "I don deliver am", "handed
// over"), customer not home ("no one is answering", "customer no dey"),
// can't ("I can't take it", an offer), I'll take it (an offer), and cash
// ("collected 18,500", alone or with delivered). Which delivery: the
// reference said, else the area, the business or the customer said (of
// every open one), else the only one at the step the word moves from;
// two or more are asked ("Which one did you deliver?", a tap each and
// Neither). Words no delivery fits are not a rider's, unless said on the
// deliveries' pages. Delivered where the business
// asks for a photo waits for it (ask photo): the step happens when the
// photo is sent the usual way (POST /v1/trade-orders/{id}/delivered).
// Cash that is what is due is recorded with Delivered; any other figure
// is asked (ask cash), nothing recorded until answered; short is told to
// the business. Nothing a rider says is undone: "Wrong one?" (POST
// /v1/voice/commands/{id}/wrong, WRONG on WhatsApp within 30 minutes)
// tells the business, which puts it right.
//
// The business's order shows the steps said by voice (said: the words,
// when, the step, who). Its recording is the rider's, kept in the rider's
// own business, and is not played to the business: a recording crossing
// from one business's storage to another's is left out on purpose.

const (
	// voiceRiderKind is what a rider's command made: a step on the
	// rider's delivery order (made_id).
	voiceRiderKind = "delivery_step"
	// voiceWrongApp is how long the app offers Wrong one? after a step;
	// voiceWrongChat how long WRONG on WhatsApp reaches back.
	voiceWrongApp  = 24 * time.Hour
	voiceWrongChat = 30 * time.Minute
)

// VoiceDelivery is a rider's delivery a command moved (or waits on): its
// reference, the business it is for, its area, the step said and who was
// told (the customer's first name, or the business).
type VoiceDelivery struct {
	Ref      string `json:"ref"`
	Business string `json:"business"`
	Area     string `json:"area,omitempty"`
	Step     string `json:"step"`
	Told     string `json:"told,omitempty"`
	// CashKobo: cash said with Delivered, recorded once the photo is sent.
	CashKobo int64 `json:"cash_kobo,omitempty"`
	// ShortKobo: cash said to be short of what is due: never recorded, and
	// the photo does not record the whole of it as taken.
	ShortKobo int64 `json:"short_kobo,omitempty"`
	// WrongAt: Wrong one? was sent.
	WrongAt *time.Time `json:"wrong_at,omitempty"`
}

// --- the words ---

// riderSaid is what a rider's words say: the action (a dispatch action,
// Coming or NotHome), cash said and whether short, the words without the
// cash (for the reference), the same without the step words (for the
// area, the business, the customer), whether something like a reference
// was said, and who the cash was said to be from ("received 20,000 from
// Chidi": a name a delivery must have to be the one).
type riderSaid struct {
	action   string
	cashKobo int64
	short    bool
	rest     string
	names    string
	refLike  bool
	payer    string
	// not: the step is said not to have happened ("I have not picked up",
	// "not at the door yet", "I no fit deliver am"), or not yet.
	not bool
	// done: delivered was said, not only the cash.
	done bool
}

// riderNoPhone is someone who does not pick their phone: "Emeka is not
// picking his phone".
const riderNoPhone = `(?:\bnot|n't)\s+picking\s+(?:up\s+)?(?:(?:his|her|their|the|my|our)\s+)?(?:phone|call)s?\b|\bno\s+(?:dey\s+)?pick\s+(?:(?:him|her|his|the|my|our)\s+)?(?:phone|call)s?\b`

var (
	// riderNoPhoneWho is who does not pick it, when it is a name.
	riderNoPhoneWho = regexp.MustCompile(`\b([a-z][a-z'-]+)\s+(?:is\s+|are\s+|was\s+|dey\s+)?(?:` + riderNoPhone + `)`)
	// riderCouldNot is a delivery that could not be made: asked why, by the
	// rider's own Could not deliver, never marked by the words alone.
	riderCouldNot = regexp.MustCompile(`\b(?:could\s+not|couldn'?t|can'?t|cannot|can\s+not|no\s+fit)\s+deliver\b|\bcustomer\s+(?:has\s+|have\s+|don\s+|just\s+)?(?:refused?|rejected?|no\s+gree|(?:has\s+|have\s+|get\s+)?no\s+(?:get\s+)?money|does\s*n'?t\s+want|no\s+want)\b` +
		`|\b(?:refused|rejected)\s+(?:it|am|the\s+(?:order|food|package|parcel|goods|delivery)|to\s+(?:take|collect|accept|pay))\b`)
)

var riderStepWords = []struct {
	action string
	re     *regexp.Regexp
}{
	{dispatch.NotHome, regexp.MustCompile(`\bnot\s+(?:at\s+)?home\b|\b(?:no\s*one|nobody|no\s+body)\s+(?:is\s+|dey\s+)?(?:answering|picking|at\s+home|home|there|for\s+house)\b` +
		`|\bcustomer\s+(?:no\s+dey|(?:is\s+)?not\s+(?:there|around|picking|answering|reachable)|isn'?t\s+(?:there|home|around|picking|answering))\b|\bnot\s+answering\b|\bno\s+dey\s+(?:house|home)\b|\bnobody\s+dey\b|` + riderNoPhone)},
	{dispatch.Cant, regexp.MustCompile(`\b(?:can'?t|cannot|can\s+not|no\s+fit)\s+(?:take|do|carry|make)\b`)},
	{dispatch.Accept, regexp.MustCompile(`\b(?:i'?ll|i\s+will|i\s+go)\s+(?:take|carry)\b|\baccept(?:ed)?\b`)},
	{dispatch.Delivered, regexp.MustCompile(`\bdelivered\b|\bdeliver\s+am\b|\bdropped(?:\s+(?:it|off|am))?\b|\bdon\s+(?:deliver|drop)\b|\bhanded\s+(?:it\s+)?over\b|\bgave\s+(?:it\s+)?to\s+(?:the\s+)?customer\b`)},
	{dispatch.Arrived, regexp.MustCompile(`\bat\s+the\s+(?:door|gate)\b|\bdon\s+reach\b|\b(?:i'?m|i\s+am|i\s+dey)\s+(?:outside|here|there)\b|\barrived\b|\bi(?:'ve|\s+have)?\s+reached\b`)},
	{dispatch.PickedUp, regexp.MustCompile(`\bpicked\s+(?:it\s+|am\s+)?up\b|\bpicked\s+(?:it|am)\b|\bdon\s+pick\b|\bgot\s+it\b|\bi\s+have\s+it\b|\bcollected\s+(?:it|the\s+(?:package|order|parcel|food|goods))\b`)},
	{dispatch.Coming, regexp.MustCompile(`\bon\s+my\s+way\b|\bdey\s+(?:come|go|road)\b|\b(?:i'?m|i\s+am)\s+coming\b|\bheading\s+(?:there|to|out)\b|\bon\s+the\s+way\b`)},
}

// riderTakes is something taken that is no offer ("I'll take a photo", "I
// can't take the cash").
var riderTakes = regexp.MustCompile(`\b(?:take|do|carry|make)\s+(?:(?:the|a|his|her|their|my|some)\s+)?(?:photo|picture|cash|money|payment|transfer|change|break)s?\b`)

var (
	// riderNotYet is, before a step in its own clause, that it has not
	// happened: a no, a try, a plan, a condition.
	riderNotYet = regexp.MustCompile(`\b(?:not|never|cannot|cant|dont|didnt|havent|hasnt|couldnt|isnt|aint|unable|failed|refused?|without|before|yet\s+to|about\s+to|almost|nearly|will|shall|would|should|want(?:s|ed)?|wan|wanna|going\s+to|gonna|trying|tried|if|when|once|until|till|unless|must|let\s+me|make\s+i|have\s+to|need\s+to|no\s+(?:fit|dey|don|gree|go|be|get|reach|wan))\b|n't\b|'ll\b|\bno\s*$|\b(?:i|we)\s+go\s*$|\bto\s*$`)
	// riderYet is, after it, the same.
	riderYet    = regexp.MustCompile(`^\s*(?:(?:it|am|the\s+\w+(?:\s+one)?)\s+)?(?:not\s+yet|soon|later|tomorrow|in\s+(?:a\s+few|\d+)\s+(?:min\w*|hours?))\b`)
	riderClause = regexp.MustCompile(`[,.;!?]|\b(?:and|but|so|then)\b`)
)

// riderNot reports whether the step found at at in w is said not to have
// happened, in its own clause.
func riderNot(w string, at []int) bool {
	before := w[:at[0]]
	if cuts := riderClause.FindAllStringIndex(before, -1); len(cuts) > 0 {
		before = before[cuts[len(cuts)-1][1]:]
	}
	// "I'll take it": the step's own words start with it.
	return riderNotYet.MatchString(before) || riderYet.MatchString(w[at[1]:])
}

// riderCash is cash said: "collected 18,500", "received ₦18,500 cash",
// "I don collect 18500", "cash 18,500".
var riderCash = regexp.MustCompile(`(?:\b(?:collected|collect|received|receive|got|took)\b(?:\s+(?:the\s+)?cash(?:\s+of)?)?|\bcash(?:\s+of)?)\s*(?:₦|\bn|\bngn)?\s*(\d{1,3}(?:,\d{3})+|\d+(?:\.\d+)?)\s*(k\b|thousand\b)?(?:\s*naira)?(?:\s+(?:in\s+)?cash)?`)

// riderShort is cash said to be short of what is due.
var riderShort = regexp.MustCompile(`\bshort\b|\bno\s+reach\b|\bnot\s+(?:complete|enough|all)\b`)

// riderPayer is who cash was said to be from: "from Chidi".
var riderPayer = regexp.MustCompile(`\bfrom\s+([a-z][a-z'-]+)`)

// riderRefLike is a word with letters and figures in it: a reference.
var riderRefLike = regexp.MustCompile(`\b(?:tk[-\s]?)?[a-z]*\d[a-z0-9]*[a-z][a-z0-9]*\b|\b[a-z]+[a-z0-9]*\d[a-z0-9]*\b`)

// riderNorm is words as the rider words read them: lower case, the
// typographer's apostrophe plain.
func riderNorm(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.NewReplacer("’", "'", "‘", "'").Replace(s))), " ")
}

// readRiderWords reads a rider's words (numbers already figures); false
// when they say no step and no cash.
func readRiderWords(words string) (riderSaid, bool) {
	w := riderNorm(words)
	var rs riderSaid
	if m := riderCash.FindStringSubmatchIndex(w); m != nil {
		rs.not = riderNot(w, m[:2])
		if p := riderPayer.FindStringSubmatch(w[m[1]:]); p != nil {
			if name := strings.TrimSuffix(p[1], "'s"); !riderStop[name] && !riderPronoun[name] {
				rs.payer = name
			}
		}
		num := strings.ReplaceAll(w[m[2]:m[3]], ",", "")
		f, err := strconv.ParseFloat(num, 64)
		if err == nil && f > 0 {
			if m[4] >= 0 {
				f *= 1000
			}
			rs.cashKobo = int64(math.Round(f * 100))
		}
		w = strings.TrimSpace(w[:m[0]] + " " + w[m[1]:])
	}
	if riderShort.MatchString(w) && rs.cashKobo > 0 {
		rs.short = true
		w = riderShort.ReplaceAllString(w, " ")
	}
	for _, sw := range riderStepWords {
		at := sw.re.FindStringIndex(w)
		if at == nil || (sw.action == dispatch.Accept || sw.action == dispatch.Cant) && riderTakes.MatchString(w) {
			continue
		}
		if rs.action == "" {
			rs.action = sw.action
			rs.done = sw.action == dispatch.Delivered
		}
		if rs.action == dispatch.NotHome || rs.action == dispatch.Cant {
			break // a no of its own
		}
		if sw.action != dispatch.Coming || sw.action == rs.action {
			rs.not = rs.not || riderNot(w, at)
		}
	}
	if (rs.action == "" || rs.not) && rs.cashKobo == 0 && riderCouldNot.MatchString(w) {
		rs.action, rs.not, rs.done = dispatch.Failed, true, false
	}
	if rs.action == "" {
		if rs.cashKobo == 0 {
			return rs, false
		}
		rs.action = dispatch.Cash
	}
	if rs.cashKobo > 0 && (rs.action == dispatch.Delivered || rs.action == dispatch.Arrived) {
		rs.action = dispatch.Cash
	}
	rs.rest = w
	for _, sw := range riderStepWords {
		w = sw.re.ReplaceAllString(w, " ")
	}
	if rs.action == dispatch.Failed {
		w = riderCouldNot.ReplaceAllString(w, " ")
	}
	rs.names = strings.Join(strings.Fields(w), " ")
	rs.refLike = riderRefLike.MatchString(w)
	if m := riderNoPhoneWho.FindStringSubmatch(rs.rest); rs.action == dispatch.NotHome && m != nil && !riderNobody[m[1]] {
		// A name that is none of the customers': asked, never taken for the
		// only one at the door.
		rs.refLike = true
	}
	return rs, true
}

// riderNobody are the words before "not picking" that name nobody.
var riderNobody = map[string]bool{"customer": true, "he": true, "she": true, "they": true, "client": true, "buyer": true, "is": true, "am": true, "and": true, "but": true, "person": true, "who": true, "still": true}

// riderCompact is words as letters and figures only, upper case: a
// reference spelled ("Q 7 R 8") reads as one.
func riderCompact(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// riderRefSaid reports whether ref (TK-Q7R8) is said in words: whole, or
// its part after the prefix.
func riderRefSaid(ref, words string) bool {
	c := riderCompact(words)
	whole := riderCompact(ref)
	if whole != "" && strings.Contains(c, whole) {
		return true
	}
	if _, tail, ok := strings.Cut(ref, "-"); ok {
		tail = riderCompact(tail)
		return len(tail) >= 4 && strings.Contains(c, tail)
	}
	return false
}

// --- which delivery ---

// riderJob is one of a rider's deliveries a word may be for: the rider
// business's order (linked) or the business's delivery (by phone).
type riderJob struct {
	tenant, delivery, order uuid.UUID
	ref, business, area     string
	// customer is who it goes to, as far as the rider knows them (their
	// first name, or name while held): matched in the words once they come
	// back, never sent to the speech service.
	customer string
	// status, as dispatch names it: offered, accepted, picked_up,
	// arrived, delivered.
	status      string
	proof, door bool
}

// riderFrom are the statuses a word moves a delivery from, the first
// list preferred: Delivered is said at the door, else on the way.
func riderFrom(action string) [][]string {
	switch action {
	case dispatch.Accept:
		return [][]string{{"offered"}}
	case dispatch.Cant:
		// An offer first; else one taken and not picked up yet, given
		// back; else one on its way, which dispatch refuses with what to do.
		return [][]string{{"offered"}, {"accepted"}, {"picked_up", "arrived"}}
	case dispatch.PickedUp:
		return [][]string{{"accepted"}}
	case dispatch.Coming:
		return [][]string{{"accepted"}, {"picked_up", "arrived"}}
	case dispatch.Arrived:
		return [][]string{{"picked_up"}, {"accepted"}}
	}
	return [][]string{{"arrived"}, {"picked_up"}}
}

// riderNone is the message for a word with no delivery it fits.
func riderNone(action string) string {
	switch action {
	case dispatch.Accept, dispatch.Cant:
		return "rider.voice.none_offer"
	case dispatch.PickedUp, dispatch.Coming:
		return "rider.voice.none_pickup"
	case dispatch.Arrived:
		return "rider.voice.none_on_way"
	}
	return "rider.voice.none_door"
}

// riderWhich is the question when more than one delivery fits.
func riderWhich(action string) string {
	switch action {
	case dispatch.Accept, dispatch.Cant:
		return "rider.voice.which_offer"
	case dispatch.PickedUp:
		return "rider.voice.which_picked_up"
	case dispatch.Coming:
		return "rider.voice.which_coming"
	case dispatch.Arrived:
		return "rider.voice.which_arrived"
	case dispatch.NotHome:
		return "rider.voice.which_not_home"
	case dispatch.Failed:
		return "rider.voice.which_failed"
	}
	return "rider.voice.which_delivered"
}

// riderStop are words that name nothing on their own as the first word of
// a name ("The Kitchen", "Mama Put", "God's Grace", "My Plate").
var riderStop = map[string]bool{"the": true, "a": true, "an": true, "mama": true, "mummy": true, "mum": true, "papa": true, "daddy": true,
	"baba": true, "iya": true, "oga": true, "madam": true, "mr": true, "mrs": true, "miss": true, "god": true, "god's": true, "gods": true,
	"my": true, "our": true, "your": true, "his": true, "her": true, "their": true, "new": true, "big": true, "top": true, "best": true,
	"one": true, "and": true, "for": true, "from": true, "with": true}

// riderPronoun are who cash is said to be from that names nobody.
var riderPronoun = map[string]bool{"customer": true, "him": true, "them": true, "client": true, "buyer": true, "am": true, "dem": true, "person": true}

// riderNameNorm is a name as the rider words read it, its "'s" off.
func riderNameNorm(name string) string {
	return riderNorm(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(name), "'s"), "’s"))
}

// riderFirst is a name's first word, when it names something on its own
// among the deliveries: not a word like "the" or "mama", nor one two
// deliveries share; "" otherwise.
func riderFirst(name string, common map[string]bool) string {
	f := strings.Fields(riderNameNorm(name))
	if len(f) == 0 {
		return ""
	}
	w := strings.TrimSuffix(f[0], "'s")
	if len(w) < 3 || riderStop[w] || riderStop[f[0]] || common[w] {
		return ""
	}
	return w
}

// riderNamed reports whether words (the step words taken out) name a
// business ("Mama Put's", "the Ada one"), an area ("the Yaba one") or a
// customer ("Ngozi's"): the whole name, or its first word when that
// names something on its own (riderFirst); a customer's one letter off,
// as typing is ("Ngozy").
func riderNamed(name, words string, common map[string]bool, customer bool) bool {
	name = riderNameNorm(name)
	if len(name) < 3 {
		return false
	}
	w := " " + strings.NewReplacer("'s", "", "’s", "", ",", " ", ".", " ", "?", " ", "!", " ").Replace(words) + " "
	if strings.Contains(w, " "+name+" ") && (strings.Contains(name, " ") || !riderStop[name]) {
		return true
	}
	first := riderFirst(name, common)
	if first == "" {
		return false
	}
	if strings.Contains(name, " ") && strings.Contains(w, " "+first+" ") {
		return true
	}
	if customer {
		for _, x := range strings.Fields(w) {
			if x == first || riderOneOff(x, first) {
				return true
			}
		}
	}
	return false
}

// riderOneOff: a word of four letters or more one letter from another
// (one added, missing or changed), as typing is.
func riderOneOff(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	if len(ra) < 4 || len(rb) < 4 {
		return false
	}
	if len(ra) > len(rb) {
		ra, rb = rb, ra
	}
	if len(rb)-len(ra) > 1 {
		return false
	}
	i, j, diff := 0, 0, 0
	for i < len(ra) && j < len(rb) {
		if ra[i] == rb[j] {
			i++
			j++
			continue
		}
		diff++
		if diff > 1 {
			return false
		}
		if len(ra) == len(rb) {
			i++
		}
		j++
	}
	return diff+(len(rb)-j)+(len(ra)-i) <= 1
}

// riderCommon are the words two or more deliveries' names share (a
// business, an area or a customer): no word of them names one.
func riderCommon(jobs []riderJob) map[string]bool {
	seen := map[string]int{}
	for i, j := range jobs {
		mine := map[string]bool{}
		for _, n := range []string{j.business, j.area, j.customer} {
			for _, w := range strings.Fields(riderNameNorm(n)) {
				mine[strings.TrimSuffix(w, "'s")] = true
			}
		}
		for w := range mine {
			if seen[w] == 0 {
				seen[w] = i + 1
			} else if seen[w] != i+1 {
				seen[w] = -1
			}
		}
	}
	out := map[string]bool{}
	for w, n := range seen {
		if n == -1 {
			out[w] = true
		}
	}
	return out
}

// riderAt are the jobs at a step the word moves from, the first list
// that has any preferred.
func riderAt(jobs []riderJob, action string) []riderJob {
	var fits []riderJob
	for _, from := range riderFrom(action) {
		for _, j := range jobs {
			if slices.Contains(from, j.status) {
				fits = append(fits, j)
			}
		}
		if len(fits) > 0 {
			break
		}
	}
	return fits
}

// riderOwnRef is a delivery's reference as the business has it: the rider's
// own order of it ends in "-D" (engine/links/deliveries.go), which their page sends.
func riderOwnRef(ref string) string { return riderOwnEnd.ReplaceAllString(ref, "$1") }

var riderOwnEnd = regexp.MustCompile(`(?i)^([a-z]+-[a-z0-9]+)-d[a-z0-9]{0,2}$`)

// riderPick is the delivery a word is for: the one whose reference was
// said (or the page's, fixed); else the one whose area, business or
// customer was said, among every open one (one not at a step the word
// moves from is the one all the same: dispatch refuses it in its words);
// else the only one at the step it moves from. More than one is asked
// about; a reference said that is none of them, or a name said that is
// none of them, is never taken as the one unnamed. Cash alone is for one
// paid at the door. None: nothing fits.
func riderPick(jobs []riderJob, rs riderSaid, fixed string) (riderJob, []riderJob) {
	fixed = riderOwnRef(fixed)
	for _, j := range jobs {
		if fixed != "" && strings.EqualFold(riderOwnRef(j.ref), fixed) || fixed == "" && riderRefSaid(j.ref, rs.rest) {
			return j, nil
		}
	}
	if fixed != "" {
		// Said on one delivery's page that is no longer open with the
		// rider (delivered, taken back, cancelled): never another one.
		return riderJob{}, nil
	}
	if rs.action == dispatch.Cash {
		jobs = slices.DeleteFunc(slices.Clone(jobs), func(j riderJob) bool { return !j.door })
	}
	common := riderCommon(jobs)
	var named []riderJob
	for _, j := range jobs {
		if riderNamed(j.area, rs.names, common, false) || riderNamed(j.business, rs.names, common, false) || riderNamed(j.customer, rs.names, common, true) {
			named = append(named, j)
		}
	}
	if len(named) > 0 {
		ready := riderAt(named, rs.action)
		switch {
		case len(ready) == 1:
			return ready[0], nil
		case len(ready) > 1:
			return riderJob{}, ready
		case len(named) == 1:
			return named[0], nil
		}
		return riderJob{}, named
	}
	if rs.payer != "" {
		// Cash said to be from someone no delivery goes to: not a rider's.
		return riderJob{}, nil
	}
	fits := riderAt(jobs, rs.action)
	if len(fits) == 1 && !rs.refLike {
		return fits[0], nil
	}
	return riderJob{}, fits
}

// riderLinkedStatus is a rider business's delivery order's status as
// dispatch names it; "" for one no word moves.
func riderLinkedStatus(orderStatus string) string {
	switch orderStatus {
	case "received", "proposed":
		return "offered"
	case "accepted":
		return "accepted"
	case "dispatched", "on_the_way":
		return "picked_up"
	case links.OrderArrived:
		return "arrived"
	case "completed":
		return "delivered"
	}
	return ""
}

// riderLinkedJobs are a rider business's delivery orders still open.
func riderLinkedJobs(orders []links.Order) []riderJob {
	var out []riderJob
	for _, o := range orders {
		if o.Delivery == nil {
			continue
		}
		st := riderLinkedStatus(o.OrderStatus)
		if st == "" {
			continue
		}
		out = append(out, riderJob{order: o.ID, ref: o.Reference, business: o.BuyerName, area: o.Delivery.DropArea, status: st,
			proof: o.Delivery.ProofRequired, door: o.Delivery.DoorPayment})
	}
	return out
}

// riderIsTx reports whether the business in scope is a rider: it says it
// delivers, or holds delivery orders from a business.
func riderIsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	var is bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_orders WHERE tenant_id = $1 AND delivery_id IS NOT NULL)
		OR coalesce((SELECT delivers FROM business_profile WHERE tenant_id = $1), false)`, tenant).Scan(&is)
	return is, err
}

// --- the app's microphone (and a rider business's owner's voice note) ---

// voiceRider reads a command of a rider business as rider words; false
// when the words are none, the business is no rider, or no delivery it
// holds fits them and they were not said on its deliveries' pages (read
// as any other command then: "received 20,000 from Chidi" is money).
func (s *Server) voiceRider(ctx context.Context, j voiceJob) (voiceEnd, bool) {
	if !s.Dispatch.Ready() || s.Store == nil {
		return voiceEnd{}, false
	}
	words := understanding.SpokenNumbers(j.words)
	rs, ok := readRiderWords(words)
	if !ok {
		return voiceEnd{}, false
	}
	var isRider, finished bool
	var where, channel string
	var jobs []riderJob
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		var err error
		if isRider, err = riderIsTx(ctx, tx, j.tenant); err != nil || !isRider {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT said_where, channel FROM voice_commands WHERE tenant_id = $1 AND id = $2`, j.tenant, j.id).Scan(&where, &channel); err != nil {
			return err
		}
		orders, err := links.ListOrdersTx(ctx, tx, true, 200)
		if err != nil {
			return err
		}
		jobs = riderLinkedJobs(orders)
		if rs.done && rs.cashKobo > 0 {
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_orders l JOIN storefront_orders o ON o.tenant_id = l.tenant_id AND o.id = l.order_id
				WHERE l.tenant_id = $1 AND l.delivery_id IS NOT NULL AND o.status = 'completed' AND o.updated_at > now() - interval '24 hours')`, j.tenant).Scan(&finished); err != nil {
				return err
			}
		}
		// Who each goes to while held, to match a customer said.
		for i := range jobs {
			for _, o := range orders {
				if o.ID != jobs[i].order || !o.Held() || s.Vault == nil {
					continue
				}
				c, err := links.OpenDeliveryCustomerTx(ctx, tx, s.Vault, j.tenant, o.ID)
				if err != nil {
					return err
				}
				jobs[i].customer = c.Name
			}
		}
		return nil
	})
	if err != nil {
		s.Logger.Warn("voice: reading a rider's words", "err", err)
		return voiceEnd{}, false
	}
	if !isRider {
		return voiceEnd{}, false
	}
	fixed := ""
	if ref, ok := strings.CutPrefix(strings.TrimSpace(where), "delivery "); ok {
		fixed = riderOwnRef(strings.TrimSpace(ref))
	}
	job, many := riderPick(jobs, rs, fixed)
	// Only words a delivery fits are a rider's, unless said on the
	// deliveries' pages.
	if job.order == uuid.Nil && len(many) == 0 && fixed == "" && strings.TrimSpace(where) != "deliveries" &&
		// "Delivered, collected 10,500 from Kemi" of one finished today is
		// still a rider's: never money the business spent or was paid.
		!finished {
		return voiceEnd{}, false
	}
	// What was said, as it was said: never the words read again with an
	// answer in them.
	said := riderHeard(ctx, j.words)
	end := voiceEnd{words: said, action: "delivery." + rs.action}
	p, err := s.voicePrincipal(ctx, j)
	if err != nil || !p.Can(PermOrders) {
		end.state, end.line = "answered", "You can't move deliveries here: ask the owner"
		return end, true
	}
	l := s.chooseLang(ctx, j.tenant, webAddr(j.user), j.words)
	end.lang = l.Tag
	if rs.not && rs.action != dispatch.Failed {
		// Said not to have happened: nothing moves and nobody is told.
		end.state, end.line = "answered", tr(l.Tag, "rider.voice.not_yet")
		return end, true
	}
	if job.order == uuid.Nil {
		if fixed != "" {
			// The page's delivery is no longer open with them: said so,
			// nothing moved.
			end.state, end.line = "answered", tr(l.Tag, "rider.voice.not_open", "ref", fixed)
			return end, true
		}
		if len(many) == 0 {
			end.state, end.line = "answered", tr(l.Tag, riderNone(rs.action))
			return end, true
		}
		// A rider's question: made_kind delivery_step, no delivery yet.
		end.state, end.madeKind = "unsorted", voiceRiderKind
		end.q = voiceQuestion{ask: "delivery", text: tr(l.Tag, riderWhich(rs.action))}
		end.reason = end.q.text
		for _, m := range many[:min(len(many), 6)] {
			label := m.ref
			if m.area != "" {
				label += " · " + m.area
			}
			end.q.choices = append(end.q.choices, VoiceChoice{Label: label, Value: m.ref})
		}
		end.q.choices = append(end.q.choices, VoiceChoice{Label: tr(l.Tag, "rider.voice.neither"), Value: "neither"})
		return end, true
	}
	end.madeKind, end.madeID = voiceRiderKind, &job.order
	dv := &VoiceDelivery{Ref: job.ref, Business: job.business, Area: job.area, Step: rs.action}
	end.delivery = dv
	end.answer = &VoiceAnswer{See: "delivery", SeeQuery: "ref=" + job.ref}
	if rs.action == dispatch.Failed {
		// Marked by the rider's own tap, with why: never by the words alone.
		end.madeKind, end.madeID, end.delivery = "", nil, nil
		end.state, end.line = "answered", tr(l.Tag, "rider.voice.failed_tap", "reference", job.ref)
		return end, true
	}
	delivering := rs.action == dispatch.Delivered || rs.action == dispatch.Cash
	// Delivered where the business asks for a photo waits for the photo,
	// the cash checked first: voice never skips proof.
	if delivering && job.proof && job.status != "delivered" {
		if job.door {
			due, err := s.Dispatch.RiderDue(ctx, j.tenant, job.order.String())
			if err != nil {
				return s.voiceRiderRefused(end, l.Tag, err), true
			}
			switch {
			case due == 0:
				// Paid already: no cash to record, the cash said is dropped.
			case rs.short && rs.cashKobo != due:
				// Short: the business is told now, as without a photo;
				// nothing recorded, and the photo then takes the step.
				out, _, err := s.Dispatch.RiderSay(ctx, j.tenant, job.order.String(), dispatch.SayIn{Action: dispatch.Delivered, CashKobo: rs.cashKobo, Short: true,
					Said: dispatch.Said{Words: said, CommandID: &j.id, Channel: channel}})
				if err != nil {
					return s.voiceRiderRefused(end, l.Tag, err), true
				}
				if out.Step == dispatch.Short && p != nil {
					s.diaryChange(ctx, p, voiceRiderDiary(out, job.ref))
				}
				dv.Told, dv.ShortKobo = out.Business, rs.cashKobo
				dv.Step = dispatch.Delivered
				end.state = "needs_photo"
				end.q = voiceQuestion{text: tr(l.Tag, "rider.voice.photo_short", "reference", job.ref, "amount", storefront.FormatNaira(rs.cashKobo),
					"due", storefront.FormatNaira(due), "business", out.Business)}
				end.reason = end.q.text
				_, end.line = voiceRiderLine(l.Tag, job.ref, out)
				return end, true
			case rs.cashKobo != due:
				return s.voiceRiderCash(end, l.Tag, job.ref, due, rs.cashKobo), true
			default:
				dv.CashKobo = rs.cashKobo
			}
		}
		dv.Step = dispatch.Delivered
		end.state = "needs_photo"
		end.q = voiceQuestion{text: tr(l.Tag, "rider.voice.photo", "reference", job.ref)}
		end.reason = end.q.text
		return end, true
	}
	in := dispatch.SayIn{Action: rs.action, CashKobo: rs.cashKobo, Short: rs.short, AskCash: true,
		Said: dispatch.Said{Words: said, CommandID: &j.id, Channel: channel}}
	if in.Action == dispatch.Cash {
		in.Action = dispatch.Delivered
	}
	out, _, err := s.Dispatch.RiderSay(ctx, j.tenant, job.order.String(), in)
	var cd *dispatch.CashDiffers
	switch {
	case errors.As(err, &cd):
		return s.voiceRiderCash(end, l.Tag, job.ref, cd.DueKobo, cd.SaidKobo), true
	case err != nil:
		return s.voiceRiderRefused(end, l.Tag, err), true
	}
	end.state, end.line = voiceRiderLine(l.Tag, job.ref, out)
	dv.Step, dv.Told = voiceOr(out.Step, rs.action), out.Told
	if out.Again {
		dv.Told = "" // nothing new was sent
	}
	if out.Step == dispatch.Accept || out.Step == dispatch.Cant || out.Step == dispatch.Coming || out.Step == dispatch.Short {
		dv.Told = out.Business
	}
	if dv.Step == dispatch.Cash {
		dv.Step = dispatch.Delivered
	}
	if out.NotTold {
		dv.Told = ""
	}
	s.riderAsksSettle(ctx, j.tenant, j.id)
	if out.Step != "" && p != nil {
		if diary := voiceRiderDiary(out, job.ref); diary != "" {
			s.diaryChange(ctx, p, diary)
		}
	}
	return end, true
}

// voiceRiderLine is a rider's word as the quiet line says it, and the
// state: recorded when it did something, answered when nothing new.
func voiceRiderLine(l lang.Tag, ref string, out dispatch.SayOut) (string, string) {
	state, line := voiceRiderDid(l, ref, out)
	if out.NotTold {
		// Their message could not go: said, so the rider or the business
		// tells them.
		line = strings.TrimSpace(line + "\n" + tr(l, "rider.voice.not_told", "customer", voiceOr(out.Told, "The customer"), "business", out.Business))
	}
	return state, line
}

func voiceRiderDid(l lang.Tag, ref string, out dispatch.SayOut) (string, string) {
	told := voiceOr(out.Told, "the customer")
	if out.NotTold && out.Step != dispatch.NotHome {
		told = out.Business
	}
	switch out.Step {
	case dispatch.PickedUp:
		return "recorded", tr(l, "rider.voice.picked_up", "reference", ref, "told", told)
	case dispatch.Arrived:
		return "recorded", tr(l, "rider.voice.arrived", "reference", ref, "told", told)
	case dispatch.Delivered:
		return "recorded", tr(l, "rider.voice.delivered", "reference", ref, "told", told)
	case dispatch.Cash:
		return "recorded", tr(l, "rider.voice.cash", "reference", ref, "amount", storefront.FormatNaira(out.DueKobo), "told", told)
	case dispatch.NotHome:
		if out.Again {
			return "recorded", tr(l, "rider.voice.not_home_again", "reference", ref, "told", told, "business", out.Business)
		}
		return "recorded", tr(l, "rider.voice.not_home", "reference", ref, "told", told, "business", out.Business)
	case dispatch.Coming:
		return "recorded", tr(l, "rider.voice.coming", "reference", ref, "business", out.Business)
	case dispatch.Accept:
		return "recorded", tr(l, "rider.voice.accept", "reference", ref, "business", out.Business)
	case dispatch.Cant:
		return "recorded", tr(l, "rider.voice.cant", "reference", ref, "business", out.Business)
	case dispatch.Short:
		return "recorded", tr(l, "rider.voice.short", "reference", ref, "amount", storefront.FormatNaira(out.CashKobo), "due", storefront.FormatNaira(out.DueKobo),
			"business", out.Business)
	}
	if out.OnWayAt != nil {
		return "answered", tr(l, "rider.voice.on_way_already", "told", told, "time", riderClock(*out.OnWayAt))
	}
	return "answered", tr(l, "rider.voice.already", "reference", ref)
}

// voiceRiderDiary is the rider business's diary line for a word.
func voiceRiderDiary(out dispatch.SayOut, ref string) string {
	switch out.Step {
	case dispatch.Coming:
		return fmt.Sprintf("On the way to pick up %s for %s (said by voice)", ref, out.Business)
	case dispatch.NotHome:
		return fmt.Sprintf("At the door with %s: customer not home (said by voice)", ref)
	case dispatch.Short:
		return fmt.Sprintf("Cash short for %s (said by voice)", ref)
	case dispatch.Cash:
		return deliveryStepWords(dispatch.Delivered, ref, out.Business) + " (said by voice)"
	}
	return deliveryStepWords(out.Step, ref, out.Business) + " (said by voice)"
}

// voiceRiderCash asks about cash said that is not what is due (or none
// said on an order paid at the door): all of it, short (when less was
// said), or typed.
func (s *Server) voiceRiderCash(end voiceEnd, l lang.Tag, ref string, due, said int64) voiceEnd {
	// Still the rider's delivery (made_kind delivery_step, made_id its
	// order): nothing is recorded until answered.
	end.state = "unsorted"
	if said > 0 {
		end.q = voiceQuestion{ask: "cash", text: tr(l, "rider.voice.cash_ask", "amount", storefront.FormatNaira(said), "reference", ref, "due", storefront.FormatNaira(due))}
	} else {
		end.q = voiceQuestion{ask: "cash", text: tr(l, "rider.voice.cash_ask_none", "reference", ref, "due", storefront.FormatNaira(due))}
	}
	end.reason = end.q.text
	end.q.choices = []VoiceChoice{{Label: tr(l, "rider.voice.cash_all", "due", storefront.FormatNaira(due)), Value: ref + " collected " + nairaWords(due)}}
	if said > 0 && said < due {
		end.q.choices = append(end.q.choices, VoiceChoice{Label: tr(l, "rider.voice.cash_short", "amount", storefront.FormatNaira(said)),
			Value: ref + " collected " + nairaWords(said) + " short"})
	}
	// Type it: the client opens typing and sends the amount as words.
	end.q.choices = append(end.q.choices, VoiceChoice{Label: tr(l, "rider.voice.cash_type"), Value: "type"})
	if end.delivery != nil {
		end.delivery.Step = dispatch.Delivered
	}
	return end
}

// voiceRiderRefused is a word dispatch refused, in its words.
func (s *Server) voiceRiderRefused(end voiceEnd, l lang.Tag, err error) voiceEnd {
	end.state = "answered"
	switch {
	case errors.Is(err, dispatch.ErrMove), errors.Is(err, storefront.ErrDecision):
		end.line = tr(l, "rider.refused", "reason", dispatchWords(err))
	case errors.Is(err, dispatch.ErrNoDelivery), errors.Is(err, links.ErrNotFound), errors.Is(err, links.ErrState):
		end.line = tr(l, "rider.no_delivery")
	default:
		s.Logger.Warn("voice: a rider's step", "err", err)
		end.state, end.reason = "unsorted", "Not done just now: try again, or tap the step"
		end.q = voiceQuestion{ask: "words", text: "I couldn't do that just now. Tell me again what you said?"}
	}
	return end
}

// riderHeardKey carries what a rider said, as said, when it is read again
// with the answer to its question in it.
type riderHeardKey struct{}

// riderHeard is what the rider said, of the words being read.
func riderHeard(ctx context.Context, words string) string {
	if h, _ := ctx.Value(riderHeardKey{}).(string); h != "" {
		return h
	}
	return words
}

// riderTail is what a question's button adds to the words said: the
// delivery chosen, the cash put right.
var riderTail = regexp.MustCompile(`(?i)(?:\s+[a-z]{1,8}-[a-z0-9]{4,12}(?:-d\w{0,2})?)?(?:\s+collected\s+[\d,.]+(?:\s+short)?)?$`)

// riderAsksSettle closes a rider business's "which one?" questions that wait
// for nothing any more: none of the deliveries they offered is at a step
// the word moves from (docs/spec/voice.md §33). not is the one being read.
func (s *Server) riderAsksSettle(ctx context.Context, tenant, not uuid.UUID) {
	if s.Store == nil {
		return
	}
	err := db.InTenantTx(context.WithoutCancel(ctx), s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, coalesce(action, '') FROM voice_commands WHERE tenant_id = $1 AND made_kind = $2 AND made_id IS NULL
			AND state = 'unsorted' AND ask = 'delivery' AND id <> $3 ORDER BY said_at LIMIT 50`, tenant, voiceRiderKind, not)
		if err != nil {
			return err
		}
		type asked struct {
			id     uuid.UUID
			action string
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (asked, error) {
			var x asked
			return x, r.Scan(&x.id, &x.action)
		})
		if err != nil || len(list) == 0 {
			return err
		}
		orders, err := links.ListOrdersTx(ctx, tx, true, 200)
		if err != nil {
			return err
		}
		jobs := riderLinkedJobs(orders)
		for _, x := range list {
			said, err := s.voiceSaidTx(ctx, tx, tenant, x.id)
			if err != nil {
				return err
			}
			open := riderAt(jobs, strings.TrimPrefix(x.action, "delivery."))
			if slices.ContainsFunc(said.Choices, func(c VoiceChoice) bool {
				return slices.ContainsFunc(open, func(j riderJob) bool { return strings.EqualFold(j.ref, c.Value) })
			}) {
				continue
			}
			if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'nothing', ask = NULL, sorted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 AND state = 'unsorted'`, tenant, x.id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.Logger.Warn("voice: a rider's questions no longer asked", "tenant", tenant, "err", err)
	}
}

// voiceRiderAnswered is the words read again once a rider's question is
// answered: a delivery chosen, or the cash (a tap, or typed: the amount).
func (s *Server) voiceRiderAnswered(ctx context.Context, j voiceJob, ask, value, answer string) string {
	// The cash and short said are put right only by the cash question's
	// answer; a delivery chosen keeps them.
	base := riderNorm(understanding.SpokenNumbers(j.words))
	if ask == "cash" {
		base = strings.TrimSpace(riderCash.ReplaceAllString(base, " "))
		base = strings.TrimSpace(riderShort.ReplaceAllString(base, " "))
	}
	if strings.EqualFold(strings.TrimSpace(value), "type") {
		value = ""
	}
	if value != "" {
		return strings.TrimSpace(base + " " + value)
	}
	if ask == "cash" {
		amount := ""
		for _, en := range understanding.Read(understanding.SpokenNumbers(answer), understanding.Options{}).Entities {
			if en.Kind == understanding.KindAmount {
				if k, err := strconv.ParseInt(en.Value, 10, 64); err == nil && k > 0 {
					amount = nairaWords(k)
				}
				break
			}
		}
		if amount == "" {
			if k, ok := parseKobo(strings.TrimSpace(answer)); ok {
				amount = nairaWords(k)
			}
		}
		if amount != "" {
			ref := ""
			if dv := s.voiceDeliveryOf(ctx, j.tenant, j.id); dv != nil {
				ref = dv.Ref
			}
			return strings.TrimSpace(base + " " + ref + " collected " + amount)
		}
	}
	return strings.TrimSpace(base + " " + answer)
}

// voiceDeliveryOf is the delivery a command was about, as kept.
func (s *Server) voiceDeliveryOf(ctx context.Context, tenant, id uuid.UUID) *VoiceDelivery {
	var out *VoiceDelivery
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		said, err := s.voiceSaidTx(ctx, tx, tenant, id)
		out = said.Delivery
		return err
	})
	return out
}

// voiceWrongOpen reports whether Wrong one? may still be sent for v.
func voiceWrongOpen(v VoiceCommand) bool {
	// Short, told while its photo is still to come, may be wrong too.
	short := v.State == "needs_photo" && v.Delivery != nil && v.Delivery.ShortKobo > 0
	if v.Delivery == nil || v.MadeKind != voiceRiderKind || v.State != "recorded" && !short || v.Delivery.WrongAt != nil {
		return false
	}
	return time.Since(v.SaidAt) < voiceWrongApp
}

// voiceWrong is POST /v1/voice/commands/{id}/wrong: a rider's step said
// by voice was the wrong one. Nothing is undone (the customer was told at
// once): the business is told, and puts it right. Answers the command,
// wrong false, its line who was told.
func (s *Server) voiceWrong(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	v, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !v.CanSort {
		s.fail(w, r, fmt.Errorf("%w: only who said it, or who manages the business, says it was wrong", errForbidden))
		return
	}
	if !p.Can(PermOrders) {
		s.fail(w, r, fmt.Errorf("%w: saying a delivery's step was wrong needs %s", errForbidden, PermOrders))
		return
	}
	if !voiceWrongOpen(v) || v.MadeID == nil || !s.Dispatch.Ready() {
		s.fail(w, r, fmt.Errorf("%w: there is no step said by voice here to say was wrong", errConflict))
		return
	}
	out, err := s.Dispatch.RiderWrong(r.Context(), p.TenantID, v.MadeID.String(), id)
	if err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	l := s.chooseLang(r.Context(), p.TenantID, webAddr(v.By.ID), "").Tag
	err = s.tx(r, func(tx pgx.Tx) error {
		said, err := s.voiceSaidTx(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if said.Delivery == nil {
			said.Delivery = v.Delivery
		}
		now := time.Now()
		said.Delivery.WrongAt = &now
		said.Line = tr(l, "rider.voice.wrong_told", "business", out.Business)
		if v.State == "needs_photo" {
			said.Question = tr(l, "rider.voice.photo", "reference", said.Delivery.Ref)
			said.Reason = said.Question
		}
		return s.voiceSetSaidTx(r.Context(), tx, p.TenantID, id, said)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, fmt.Sprintf("Told %s that %s's %q was wrong", out.Business, out.Reference, dispatch.StepWords(out.Step)))
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceRiderPhoto finishes the commands of a rider's order that wait for
// its photo, once the photo is sent (deliveryStep): the step is taken as
// said last (with the cash said), kept as said by voice; cash is that the
// rider tapped Cash received with it. Cash last said to be short is never
// taken for the whole of it. ok false when none waits: the step is the
// tap's.
func (s *Server) voiceRiderPhoto(ctx context.Context, p *Principal, order uuid.UUID, cash bool) (dispatch.SayOut, bool, error) {
	var out dispatch.SayOut
	type waiting struct {
		id    uuid.UUID
		words string
		ch    string
		dv    *VoiceDelivery
	}
	var list []waiting
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, words, channel FROM voice_commands WHERE tenant_id = $1 AND made_kind = $2 AND made_id = $3
			AND state = 'needs_photo' ORDER BY said_at`, p.TenantID, voiceRiderKind, order)
		if err != nil {
			return err
		}
		type row struct {
			id    uuid.UUID
			words map[string]any
			ch    string
		}
		got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.id, &x.words, &x.ch)
		})
		if err != nil {
			return err
		}
		for _, x := range got {
			wt := waiting{id: x.id, ch: x.ch}
			if x.words != nil {
				w, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.words)
				if err != nil && !errors.Is(err, pii.ErrErased) {
					return err
				}
				wt.words, _ = w.(string)
			}
			said, err := s.voiceSaidTx(ctx, tx, p.TenantID, x.id)
			if err != nil {
				return err
			}
			wt.dv = said.Delivery
			list = append(list, wt)
		}
		return nil
	})
	if err != nil || len(list) == 0 {
		return out, false, err
	}
	last := list[len(list)-1]
	in := dispatch.SayIn{Action: dispatch.Delivered, Said: dispatch.Said{Words: last.words, CommandID: &last.id, Channel: last.ch}}
	short := last.dv != nil && last.dv.ShortKobo > 0 && last.dv.WrongAt == nil
	if cash || short || last.dv != nil && last.dv.CashKobo > 0 {
		due, err := s.Dispatch.RiderDue(ctx, p.TenantID, order.String())
		switch {
		case err != nil:
			return out, true, err
		case due == 0:
			// Paid since (a transfer at the door): the cash said is dropped.
		case short:
			return out, true, fmt.Errorf("%w: you said the cash was short, %s of the %s due: the business records it first, then send the photo. If you have it all now, say so with the amount",
				dispatch.ErrMove, storefront.FormatNaira(last.dv.ShortKobo), storefront.FormatNaira(due))
		case last.dv != nil && last.dv.CashKobo > 0:
			in.CashKobo = last.dv.CashKobo
		default:
			in.CashKobo = due
		}
	}
	out, _, err = s.Dispatch.RiderSay(ctx, p.TenantID, order.String(), in)
	if err != nil {
		return out, true, err
	}
	l := s.chooseLang(ctx, p.TenantID, webAddr(p.UserID), "").Tag
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		for i, wt := range list {
			said, err := s.voiceSaidTx(ctx, tx, p.TenantID, wt.id)
			if err != nil {
				return err
			}
			ref := ""
			if said.Delivery != nil {
				ref = said.Delivery.Ref
				said.Delivery.Step, said.Delivery.Told = dispatch.Delivered, out.Told
			}
			_, said.Line = voiceRiderLine(l, ref, out)
			if i < len(list)-1 {
				said.Line = tr(l, "rider.voice.already", "reference", ref)
			}
			said.Reason, said.Question, said.Choices = "", "", nil
			if err := s.voiceSetSaidTx(ctx, tx, p.TenantID, wt.id, said); err != nil {
				return err
			}
			state := "recorded"
			if i < len(list)-1 {
				state = "answered"
			}
			if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = $3, ask = NULL, sorted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 AND state = 'needs_photo'`,
				p.TenantID, wt.id, state); err != nil {
				return err
			}
		}
		return nil
	})
	return out, true, err
}

// --- what the rider and the business see ---

// RiderSaidLine is a step said by voice on a rider's own delivery order,
// from their commands: the words, when, the step, who said it, who was
// told, the command (to play), and whether Wrong one? was sent.
type RiderSaidLine struct {
	Words     string    `json:"words"`
	At        time.Time `json:"at"`
	Step      string    `json:"step"`
	CommandID uuid.UUID `json:"command_id"`
	By        string    `json:"by"`
	Told      string    `json:"told,omitempty"`
	Line      string    `json:"line,omitempty"`
	Playable  bool      `json:"playable"`
	// Wrong: Wrong one? may be sent for it (POST /v1/voice/commands/{id}/
	// wrong); WrongAt: it was sent.
	Wrong   bool       `json:"wrong"`
	WrongAt *time.Time `json:"wrong_at,omitempty"`
}

// riderSaidTx are the steps said by voice on one of the rider business's
// orders, oldest first.
func (s *Server) riderSaidTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) ([]RiderSaidLine, error) {
	rows, err := tx.Query(ctx, `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id
		WHERE v.tenant_id = $1 AND v.made_kind = $2 AND v.made_id = $3 AND v.state IN ('recorded', 'answered', 'needs_photo') ORDER BY v.said_at, v.id`,
		tenant, voiceRiderKind, order)
	if err != nil {
		return nil, err
	}
	type row struct {
		v     VoiceCommand
		words map[string]any
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		v, w, err := scanVoice(r)
		return row{v, w}, err
	})
	if err != nil {
		return nil, err
	}
	out := []RiderSaidLine{}
	for _, x := range got {
		v := x.v
		if err := s.openVoice(ctx, tx, tenant, &v, x.words); err != nil {
			return nil, err
		}
		line := RiderSaidLine{Words: v.Words, At: v.SaidAt, CommandID: v.ID, By: v.By.Name, Line: v.Line, Playable: v.HasRecording}
		if v.Delivery != nil {
			line.Step, line.Told, line.Wrong, line.WrongAt = v.Delivery.Step, v.Delivery.Told, v.Wrong, v.Delivery.WrongAt
		}
		out = append(out, line)
	}
	return out, nil
}

// --- names ---

// riderStepNames are the step words sent with a rider's recording.
var riderStepNames = []string{"picked up", "on my way", "at the door", "delivered", "customer not home", "collected", "I don pick am", "I don reach", "I don deliver am"}

// riderSpeechHints are a rider business's words for the speech service:
// the businesses it delivers for, the references and areas it holds, and
// the step words. Never a customer's name.
func (s *Server) riderSpeechHints(ctx context.Context, tenant uuid.UUID) []string {
	var out []string
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		is, err := riderIsTx(ctx, tx, tenant)
		if err != nil || !is {
			return err
		}
		orders, err := links.ListOrdersTx(ctx, tx, true, 100)
		if err != nil {
			return err
		}
		out = riderHintsOf(riderLinkedJobs(orders))
		var buyers []string
		rows, err := tx.Query(ctx, `SELECT DISTINCT buyer_name FROM link_orders WHERE tenant_id = $1 AND delivery_id IS NOT NULL AND buyer_name <> '' LIMIT 30`, tenant)
		if err != nil {
			return err
		}
		if buyers, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		for _, b := range buyers {
			if !slices.Contains(out, b) {
				out = append([]string{b}, out...)
			}
		}
		if len(out) == 0 {
			out = append(out, riderStepNames...)
		}
		return nil
	})
	return out
}

// riderHintsOf are the businesses, references and areas of deliveries,
// then the step words.
func riderHintsOf(jobs []riderJob) []string {
	var out []string
	add := func(x string) {
		if x = strings.TrimSpace(x); x != "" && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	for _, j := range jobs {
		add(j.business)
	}
	for _, j := range jobs {
		add(j.ref)
		add(j.area)
	}
	for _, w := range riderStepNames {
		add(w)
	}
	return out
}

// riderPrompt is hints as a speech prompt, within its length.
func riderPrompt(hints []string) string {
	var b strings.Builder
	for _, h := range hints {
		if b.Len()+len(h)+2 > voicePromptMax {
			break
		}
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(h)
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String() + "."
}

// --- WhatsApp and Telegram: a rider's voice note to a business ---

// riderVoiceNote reads a voice note from a rider of the business (of any
// business, on Taskiem's own number) as their step words; false when the
// sender has no delivery (the note is then read as any other). With voice
// off for the business they are asked to type it.
func (s *Server) riderVoiceNote(ctx context.Context, ch chatChannel, wa *whatsapp.Platform, channel, addr string, in whatsapp.Inbound) (bool, error) {
	if !s.Dispatch.Ready() || in.Media == nil || in.Image != nil || in.Document != nil || s.Voice == nil || s.Voice.Provider == nil || s.Store == nil {
		return false, nil
	}
	phone := ""
	if channel == reach.WhatsApp {
		phone = addr
	}
	list, err := s.Dispatch.RiderDeliveries(ctx, phone, channel, addr)
	if err != nil {
		return false, err
	}
	own := ch.OwnTenant()
	list = slices.DeleteFunc(list, func(o dispatch.Open) bool { return own != uuid.Nil && o.Tenant != own })
	if len(list) == 0 {
		return false, nil
	}
	tenant := list[0].Tenant
	if own != uuid.Nil {
		tenant = own
	}
	on, err := s.riderVoiceOf(ctx, tenant)
	if err != nil {
		return false, err
	}
	tc, err := s.tenantChannel(ctx, tenant)
	if err != nil {
		return false, err
	}
	l := s.chooseLang(ctx, tenant, addr, "").Tag
	say := func(id string, kv ...string) (bool, error) { return true, s.waSay(ctx, ch, addr, "", tr(l, id, kv...)) }
	if !on {
		// Never left as if the step was taken.
		var business string
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business)
		}); err != nil {
			return false, err
		}
		return say("rider.voice.off", "business", business)
	}
	// A few deliveries' steps one after another, never refused as too many.
	if !s.limiter("rider-voice:"+addr, 10*time.Second, 20).Allow() {
		return say("voice.too_many")
	}
	data, _, _, err := s.fetchMedia(ctx, &chat{ch: ch, wa: wa, addr: addr, in: in}, in.Media, voiceMaxBytes)
	if errors.Is(err, whatsapp.ErrMediaTooLarge) {
		return say("voice.too_large")
	}
	if err != nil {
		s.Logger.Warn("dispatch: fetching a rider's voice note", "channel", channel, "err", err)
		return say("voice.failed")
	}
	mime, seconds, err := s.voiceMeasure(data, "")
	if err != nil {
		return say("voice.failed")
	}
	// Within the business's month (a rider has no day of their own here).
	if over, err := s.riderVoiceOver(ctx, tenant, seconds); err != nil {
		return true, err
	} else if over {
		return say("rider.voice.over")
	}
	// The deliveries it may be for, with what the speech service is sent.
	jobs := s.riderJobsOf(ctx, list)
	audio := voice.Audio{Data: data, MimeType: mime, Prompt: riderPrompt(riderHintsOf(jobs))}
	if info, ok := lang.Lookup(tc.Default); ok {
		audio.Language = info.Speech
	}
	tctx, cancel := context.WithTimeout(ctx, voiceTranscribeTimeout)
	got, terr := s.Voice.Provider.Transcribe(tctx, audio)
	cancel()
	clear(data)
	heard := func() {
		if err := s.Dispatch.Heard(ctx, tenant, channel, seconds); err != nil {
			s.Logger.Warn("dispatch: counting a rider's voice note", "err", err)
		}
	}
	words := strings.TrimSpace(got.Text)
	if terr != nil && !errors.Is(terr, voice.ErrEmpty) {
		s.Logger.Warn("dispatch: transcribing a rider's voice note", "provider", s.Voice.Provider.Name(), "err", terr)
		return say("voice.failed")
	}
	if words == "" {
		heard()
		return say("voice.empty")
	}
	return s.riderWords(ctx, ch, channel, addr, own, tenant, jobs, words, seconds)
}

// riderJobsOf are the deliveries a rider's words may be for, as they read
// them: those still theirs (not declined, passed, withdrawn or released).
func (s *Server) riderJobsOf(ctx context.Context, list []dispatch.Open) []riderJob {
	var jobs []riderJob
	for _, o := range list {
		if o.Status == "declined" || o.Status == "passed" || o.Status == "withdrawn" || o.Status == "released" {
			continue
		}
		var v dispatch.View
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{o.Tenant}, func(tx pgx.Tx) error {
			var err error
			v, err = s.Dispatch.ViewTx(ctx, tx, o.Tenant, o.Delivery)
			return err
		}); err != nil {
			continue
		}
		jobs = append(jobs, riderJob{tenant: o.Tenant, delivery: o.Delivery, ref: v.Reference, business: v.Business, area: v.Area, customer: v.Customer,
			status: o.Status, door: v.DueKobo > 0})
	}
	return jobs
}

// riderWords does what a rider's words on WhatsApp or Telegram say: heard
// in a voice note, or carried by a question's button (VF8 vf-wa-rider-ask).
// seconds is the voice note's length (0 for a button's words).
func (s *Server) riderWords(ctx context.Context, ch chatChannel, channel, addr string, own, tenant uuid.UUID, jobs []riderJob, words string, seconds int) (bool, error) {
	var l lang.Tag
	say := func(id string, kv ...string) (bool, error) { return true, s.waSay(ctx, ch, addr, "", tr(l, id, kv...)) }
	heard := func() {
		if seconds <= 0 {
			return
		}
		if err := s.Dispatch.Heard(ctx, tenant, channel, seconds); err != nil {
			s.Logger.Warn("dispatch: counting a rider's voice note", "err", err)
		}
	}
	l = s.chooseLang(ctx, tenant, addr, words).Tag
	rs, ok := readRiderWords(understanding.SpokenNumbers(words))
	if !ok {
		heard()
		return say("rider.voice.not_understood")
	}
	if rs.not && rs.action != dispatch.Failed {
		heard()
		return say("rider.voice.not_yet")
	}
	job, many := riderPick(jobs, rs, "")
	if job.delivery != uuid.Nil && job.tenant != tenant {
		// Another business's delivery (on Taskiem's own number): its own
		// voice, allowance and language, and its count.
		if on, err := s.riderVoiceOf(ctx, job.tenant); err != nil {
			return false, err
		} else if !on {
			return say("rider.voice.off", "business", job.business)
		}
		tenant = job.tenant
		l = s.chooseLang(ctx, tenant, addr, words).Tag
		if over, err := s.riderVoiceOver(ctx, tenant, seconds); err != nil {
			return true, err
		} else if over {
			return say("rider.voice.over")
		}
	}
	if job.delivery == uuid.Nil {
		heard()
		if len(many) == 0 {
			return say(riderNone(rs.action))
		}
		lines := []string{tr(l, riderWhich(rs.action))}
		var choices []riderChoice
		for _, m := range many[:min(len(many), 6)] {
			line := m.ref
			if m.area != "" {
				line += " · " + whatsapp.SafeText(m.area)
			}
			if own == uuid.Nil {
				line += " · " + whatsapp.SafeText(m.business)
			}
			lines = append(lines, line)
			// The words read again with the one chosen, as the app's tap.
			choices = append(choices, riderChoice{label: m.ref, words: words + " " + m.ref})
		}
		return true, s.riderAsk(ctx, ch, channel, addr, tenant, strings.Join(lines, "\n"), tr(l, "rider.voice.say_again", "example", choices[0].words), choices)
	}
	if rs.action == dispatch.Failed {
		// Their Could not deliver: asked why, nothing moved until answered.
		heard()
		return true, s.riderAct(ctx, ch, addr, job.tenant, job.delivery, dispatch.Failed)
	}
	in2 := dispatch.SayIn{Action: rs.action, CashKobo: rs.cashKobo, Short: rs.short, AskCash: true,
		Said: dispatch.Said{Words: riderHeard(ctx, words), Channel: channel, Seconds: seconds}}
	if in2.Action == dispatch.Cash {
		in2.Action = dispatch.Delivered
	}
	out, err := s.Dispatch.PressSaid(ctx, job.tenant, job.delivery, in2)
	if out.SaidID == uuid.Nil {
		heard()
	}
	var cd *dispatch.CashDiffers
	switch {
	case errors.As(err, &cd):
		// All of it, or what was said as short: each the words read again
		// with the cash put right (voiceRiderAnswered's words), as the
		// app's taps; else typed, as before.
		base := strings.TrimSpace(riderShort.ReplaceAllString(riderCash.ReplaceAllString(riderNorm(understanding.SpokenNumbers(words)), " "), " "))
		choices := []riderChoice{{label: tr(l, "rider.voice.cash_all", "due", storefront.FormatNaira(cd.DueKobo)), words: base + " " + cd.Reference + " collected " + nairaWords(cd.DueKobo)}}
		if cd.SaidKobo > 0 && cd.SaidKobo < cd.DueKobo {
			choices = append(choices, riderChoice{label: tr(l, "rider.voice.cash_short", "amount", storefront.FormatNaira(cd.SaidKobo)), words: base + " " + cd.Reference + " collected " + nairaWords(cd.SaidKobo) + " short"})
		}
		text := tr(l, "rider.voice.cash_ask", "amount", storefront.FormatNaira(cd.SaidKobo), "reference", cd.Reference, "due", storefront.FormatNaira(cd.DueKobo))
		if cd.SaidKobo == 0 {
			text = tr(l, "rider.voice.cash_ask_none", "reference", cd.Reference, "due", storefront.FormatNaira(cd.DueKobo))
		}
		// Another amount: said or typed, as the app's Type it.
		text += "\n" + tr(l, "rider.voice.cash_other", "example", cd.Reference+" collected 5,000")
		return true, s.riderAsk(ctx, ch, channel, addr, job.tenant, text, "", choices)
	case errors.Is(err, dispatch.ErrMove), errors.Is(err, storefront.ErrDecision):
		return say("rider.refused", "reason", dispatchWords(err))
	case errors.Is(err, dispatch.ErrNoDelivery):
		return say("rider.no_delivery")
	case err != nil:
		return true, err
	}
	_, line := voiceRiderLine(l, job.ref, out)
	text := line
	if out.SaidID != uuid.Nil {
		text += "\n" + tr(l, "rider.voice.wrong_hint", "business", whatsapp.SafeText(out.Business))
	}
	if err := s.waSay(ctx, ch, addr, "", text); err != nil {
		return true, err
	}
	// What follows the step goes at once, not at the next tick.
	if err := s.waDrainOutbox(ctx, job.tenant); err != nil {
		s.Logger.Warn("dispatch: sending the next message", "err", err)
	}
	return true, nil
}

// riderVoiceOn reports whether voice is on in the business's voice
// settings.
func (s *Server) riderVoiceOn(ctx context.Context, tenant uuid.UUID) (bool, error) {
	var on bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		set, err := voiceSettingsTx(ctx, tx, tenant)
		on = set.On
		return err
	})
	return on, err
}

// riderVoiceOver reports whether a rider's voice note of seconds takes
// the business past its month.
func (s *Server) riderVoiceOver(ctx context.Context, tenant uuid.UUID, seconds int) (bool, error) {
	limit, err := s.voiceMonthLimit(ctx, tenant)
	if err != nil {
		return false, err
	}
	var over bool
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		u, err := voiceUseTx(ctx, tx, tenant, uuid.Nil)
		over = limit > 0 && u.monthSeconds+seconds > limit*60
		return err
	})
	return over, err
}

// riderVoiceOf reports whether a rider's voice notes are read for the
// business: its voice notes on, and its voice on.
func (s *Server) riderVoiceOf(ctx context.Context, tenant uuid.UUID) (bool, error) {
	tc, err := s.tenantChannel(ctx, tenant)
	if err != nil || !s.voiceOn(tc) {
		return false, err
	}
	return s.riderVoiceOn(ctx, tenant)
}

// riderWrongWord is WRONG from a rider: the step they said by voice last,
// within 30 minutes, was the wrong one; the business is told. false when
// the words are not WRONG, or the sender has no delivery.
func (s *Server) riderWrongWord(ctx context.Context, ch chatChannel, channel, addr, text string) (bool, error) {
	if !s.Dispatch.Ready() || normalizeCommand(text) != "wrong" {
		return false, nil
	}
	phone := ""
	if channel == reach.WhatsApp {
		phone = addr
	}
	list, err := s.Dispatch.RiderDeliveries(ctx, phone, channel, addr)
	if err != nil {
		return false, err
	}
	own := ch.OwnTenant()
	byTenant := map[uuid.UUID][]uuid.UUID{}
	var tenants []uuid.UUID
	for _, o := range list {
		if own != uuid.Nil && o.Tenant != own {
			continue
		}
		if _, ok := byTenant[o.Tenant]; !ok {
			tenants = append(tenants, o.Tenant)
		}
		byTenant[o.Tenant] = append(byTenant[o.Tenant], o.Delivery)
	}
	if len(tenants) == 0 {
		return false, nil
	}
	var best uuid.UUID
	var bestTenant uuid.UUID
	var bestAt time.Time
	for _, t := range tenants {
		id, at, ok, err := s.Dispatch.LastSaid(ctx, t, byTenant[t], voiceWrongChat)
		if err != nil {
			return true, err
		}
		if ok && at.After(bestAt) {
			best, bestTenant, bestAt = id, t, at
		}
	}
	l := s.chooseLang(ctx, tenants[0], addr, "").Tag
	if best == uuid.Nil {
		return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.voice.wrong_none"))
	}
	out, err := s.Dispatch.Wrong(ctx, bestTenant, best)
	if err != nil {
		return true, err
	}
	return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.voice.wrong_told", "business", whatsapp.SafeText(out.Business)))
}

// orderSaidTx is what the riders of an order's deliveries said by voice,
// oldest first, as the business's order shows it.
func (s *Server) orderSaidTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) ([]dispatch.SaidLine, error) {
	if !s.Dispatch.Ready() {
		return nil, nil
	}
	list, err := s.Dispatch.ListTx(ctx, tx, tenant, dispatch.ListFilter{Order: &order})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	ids := make([]uuid.UUID, len(list))
	for i, x := range list {
		ids[i] = x.ID
	}
	m, err := s.Dispatch.SaidTx(ctx, tx, tenant, ids)
	if err != nil {
		return nil, err
	}
	var out []dispatch.SaidLine
	for _, lines := range m {
		out = append(out, lines...)
	}
	slices.SortFunc(out, func(a, b dispatch.SaidLine) int { return a.At.Compare(b.At) })
	return out, nil
}

// riderPhotoSweep closes, across businesses, a rider's delivered said by
// voice that waits for its photo once the order is no longer theirs to
// deliver (released, taken back, delivered another way): it waits for
// nothing now (state nothing), and its recording keeps to its own time.
func (s *Server) riderPhotoSweep(ctx context.Context) error {
	if s.Store == nil {
		return nil
	}
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, id FROM taskiem_voice_photo_stale()`)
	if err != nil {
		return err
	}
	type stale struct{ tenant, id uuid.UUID }
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (stale, error) {
		var x stale
		return x, r.Scan(&x.tenant, &x.id)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, x := range list {
		errs = append(errs, db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{x.tenant}, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, `UPDATE voice_commands SET state = 'nothing', ask = NULL, sorted_at = now(), updated_at = now()
				WHERE tenant_id = $1 AND id = $2 AND state = 'needs_photo'`, x.tenant, x.id)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			said, err := s.voiceSaidTx(ctx, tx, x.tenant, x.id)
			if err != nil {
				return err
			}
			ref := ""
			if said.Delivery != nil {
				ref = said.Delivery.Ref
			}
			said.Reason, said.Question, said.Choices = "", "", nil
			said.Line = strings.TrimSpace("No photo needed now: " + ref + " is no longer yours to deliver")
			return s.voiceSetSaidTx(ctx, tx, x.tenant, x.id, said)
		}))
	}
	return errors.Join(errs...)
}

// riderPhotosWaited reads, for each held order of ids, the command that
// waits for a photo.
func (s *Server) riderPhotosWaited(ctx context.Context, tenant uuid.UUID, ids []uuid.UUID, waiting map[uuid.UUID]uuid.UUID, short map[uuid.UUID]int64) error {
	if len(ids) == 0 {
		return nil
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT ON (made_id) made_id, id FROM voice_commands WHERE tenant_id = $1 AND made_kind = $2 AND made_id = ANY ($3)
			AND state = 'needs_photo' ORDER BY made_id, said_at DESC`, tenant, voiceRiderKind, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var order, id uuid.UUID
			if err := rows.Scan(&order, &id); err != nil {
				rows.Close()
				return err
			}
			waiting[order] = id
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for order, id := range waiting {
			said, err := s.voiceSaidTx(ctx, tx, tenant, id)
			if err != nil {
				return err
			}
			if dv := said.Delivery; dv != nil && dv.WrongAt == nil {
				short[order] = dv.ShortKobo
			}
		}
		return nil
	})
}

// riderOrdersFill fills what the rider business's delivery orders show
// beyond the order itself, in the list and on one: the cash to collect at
// the door while on offer (what they are asked to carry, before they
// accept) and while held, and the command waiting for a photo (needs_photo).
func (s *Server) riderOrdersFill(ctx context.Context, tenant uuid.UUID, orders []links.Order) error {
	var ids []uuid.UUID
	for _, o := range orders {
		if o.Delivery != nil && o.Held() {
			ids = append(ids, o.ID)
		}
	}
	if s.Store == nil {
		return nil
	}
	waiting := map[uuid.UUID]uuid.UUID{}
	short := map[uuid.UUID]int64{}
	if err := s.riderPhotosWaited(ctx, tenant, ids, waiting, short); err != nil {
		return err
	}
	for i := range orders {
		o := &orders[i]
		if o.Delivery == nil || !o.Held() && o.OrderStatus != "received" {
			continue
		}
		if id, ok := waiting[o.ID]; ok {
			o.NeedsPhoto, o.NeedsPhotoCommand = true, &id
		}
		if o.Delivery.DoorPayment && s.Dispatch.Ready() {
			due, err := s.Dispatch.RiderDue(ctx, tenant, o.ID.String())
			if err != nil {
				s.Logger.Warn("deliveries: the cash to collect", "err", err)
				continue
			}
			o.Delivery.CashKobo = due
			if due > 0 {
				o.Delivery.ShortKobo = short[o.ID]
			}
		}
	}
	return nil
}

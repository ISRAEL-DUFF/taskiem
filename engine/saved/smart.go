package saved

import (
	"regexp"
	"slices"
	"strings"
)

// Smartos (docs/spec/saved-smart-objects.md): a saved thing of kind smart
// holds no details, only its parts, other saved things of the same owner.
// A request needs one kind of part (an account to pay, a phone, a place to
// deliver to), and Pick gives it.

// KindSmart is a Smarto.
const KindSmart = "smart"

// Limits of a Smarto's parts.
const (
	MaxParts       = 20
	MaxPartsOfKind = 5
	MaxPartLabel   = 20
)

// Needs: what a request takes from a Smarto.
const (
	NeedAccount = "account" // a bank account, to pay
	NeedPhone   = "phone"   // a phone: a person's, or an account with a provider for a phone
	NeedPlace   = "place"   // an address: a place, or a person's address
	NeedPerson  = "person"  // who it is to (an invoice)
	NeedAny     = "any"     // any one part: what is shared
	// NeedElectricity and NeedTV: an account with a provider of that type,
	// for a light bill or a TV subscription (docs/spec/bills-airtime.md).
	NeedElectricity = "electricity"
	NeedTV          = "tv"
)

// Part is one part of a Smarto, as Pick reads it.
type Part struct {
	ID    string
	Name  string
	Kind  string
	Label string
	Main  bool
	// Details are the part's details (masked: an account's last4).
	Details map[string]any
}

// str is a detail as words.
func (p Part) str(k string) string { v, _ := p.Details[k].(string); return v }

// Gives reports whether the part can give what a request needs.
func (p Part) Gives(need string) bool {
	switch need {
	case NeedAccount:
		return p.Kind == KindBankAccount
	case NeedPhone:
		return p.Kind == KindPerson && p.str("phone") != "" || p.Kind == KindProviderAccount && p.str("type") == "phone"
	case NeedPlace:
		return p.Kind == KindPlace || p.Kind == KindPerson && p.str("address") != ""
	case NeedPerson:
		return p.Kind == KindPerson
	case NeedElectricity, NeedTV:
		return p.Kind == KindProviderAccount && p.str("type") == need
	case NeedAny:
		return true
	}
	return false
}

// Picked is what Pick found: the part, or the parts to choose between
// (none of them picked), or none of the kind (both empty).
type Picked struct {
	Part    *Part
	Choices []Part
	// By is how Part was taken: "said", "prefer", "only" or "main".
	By string
}

var wordRe = regexp.MustCompile(`[a-z0-9]+`)

// Pick is the part a request needs: the one said (its label right after
// @name or after "his", "her", "'s", "on", "at"; its last digits; a
// phone's first four), the one prefer points to (an MTN recharge, a light
// bill), the only one; else the ones to choose between, asked (never the
// main one in silence). name is the Smarto's, as said after @.
func Pick(parts []Part, need, name, words string) Picked {
	return PickFor(parts, Ask{Need: need, Name: name, Words: words})
}

// Ask is what a request asks of a Smarto.
type Ask struct {
	Need, Name, Words string
	// Prefer is the part the request points to, when several fit and none
	// is said (a recharge's network, a bill's type); nil for none.
	Prefer func(Part) bool
}

// PickFor is Pick with all the request says.
func PickFor(parts []Part, a Ask) Picked {
	var fit []Part
	for _, p := range parts {
		if p.Gives(a.Need) {
			fit = append(fit, p)
		}
	}
	if len(fit) == 0 {
		return Picked{}
	}
	if said := saidParts(fit, a.Name, a.Words); len(said) == 1 {
		return Picked{Part: &said[0], By: "said"}
	} else if len(said) > 1 {
		return Picked{Choices: said}
	}
	if a.Prefer != nil && len(fit) > 1 {
		var pref []Part
		for _, p := range fit {
			if a.Prefer(p) {
				pref = append(pref, p)
			}
		}
		if len(pref) == 1 {
			return Picked{Part: &pref[0], By: "prefer"}
		}
		if len(pref) > 1 {
			fit = pref
		}
	}
	if len(fit) == 1 {
		return Picked{Part: &fit[0], By: "only"}
	}
	// Two or more fit and the words neither say nor hint which: asked,
	// never the main one taken in silence (the founder, 21 December 2026:
	// two accounts, phones, emails or addresses are always asked about).
	return Picked{Choices: fit}
}

// Said are the parts the words name (§6.2: a label right after @name or a
// pointer word, last digits, a phone's first four), whatever they give.
func Said(parts []Part, name, words string) []Part { return saidParts(parts, name, words) }

// pointers are the words after which a label says a part: "@adeyemi's
// opay", "to his opay", "on her airtel line", "at his office".
var pointers = map[string]bool{"his": true, "her": true, "their": true, "s": true, "on": true, "at": true, "my": true}

// saidParts are the parts the words name: by label (or its bank's or
// provider's name) right after @name or a pointer word; by their last
// digits ("ending 5485"); a phone by its first four ("the 0803 number").
// A label anywhere else counts for nothing: "send 20k to @adeyemi for
// opay charges" names no part.
func saidParts(fit []Part, name, words string) []Part {
	w := wordRe.FindAllString(strings.ToLower(words), -1)
	if len(w) == 0 {
		return nil
	}
	nameWords := wordRe.FindAllString(strings.ToLower(name), -1)
	// after[i]: a label may start at w[i].
	after := make([]bool, len(w)+1)
	for i := range w {
		if i > 0 && pointers[w[i-1]] {
			after[i] = true
		}
		if n := len(nameWords); n > 0 && i >= n {
			match := true
			for j, x := range nameWords {
				if w[i-n+j] != x {
					match = false
					break
				}
			}
			if match {
				after[i] = true
				// "@adeyemi's opay": past the 's.
				if i < len(w) && w[i] == "s" {
					after[i+1] = true
				}
			}
		}
	}
	at := func(label string) bool {
		lw := wordRe.FindAllString(strings.ToLower(label), -1)
		if len(lw) == 0 {
			return false
		}
		for i := 0; i+len(lw) <= len(w); i++ {
			if !after[i] {
				continue
			}
			match := true
			for j, x := range lw {
				if w[i+j] != x {
					match = false
					break
				}
			}
			if match {
				return true
			}
		}
		return false
	}
	var out []Part
	for _, p := range fit {
		said := slices.ContainsFunc(p.Called(), at)
		digits := p.str("last4")
		phone := p.str("phone")
		if phone == "" && p.Kind == KindProviderAccount {
			phone = p.str("number")
		}
		if digits == "" {
			digits = tailDigits(phone, 4)
		}
		first := ""
		if local := localPhone(phone); len(local) == 11 {
			first = local[:4]
		}
		for _, x := range w {
			if len(x) >= 4 && digits != "" && strings.HasSuffix(x, digits) || len(x) == 4 && x == first {
				said = true
			}
		}
		if said {
			out = append(out, p)
		}
	}
	return out
}

// Called are the names people call the part by: its label; its bank's or
// provider's own name, short; a place's area ("@adeyemi oshodi"); an
// email's words before the @ and its domain's first ("@adeyemi bookings").
func (p Part) Called() []string {
	out := []string{p.Label}
	add := func(v string) {
		if v = strings.TrimSpace(v); v != "" && !slices.ContainsFunc(out, func(x string) bool { return strings.EqualFold(x, v) }) {
			out = append(out, v)
		}
	}
	for _, k := range []string{"bank_name", "provider"} {
		if v := p.str(k); v != "" {
			add(shortBanks[strings.ToLower(v)])
			add(firstWord(v))
		}
	}
	if p.Kind == KindPlace {
		add(p.str("area"))
	}
	if p.Kind == KindPerson {
		if local, domain, ok := strings.Cut(p.str("email"), "@"); ok {
			add(local)
			first, _, _ := strings.Cut(domain, ".")
			add(first)
		}
	}
	return out
}

// CalledBy are the parts that give what is needed and are called name.
func CalledBy(parts []Part, need, name string) []Part {
	want := LabelName(name)
	var out []Part
	for _, p := range parts {
		if want != "" && p.Gives(need) && slices.ContainsFunc(p.Called(), func(x string) bool { return LabelName(x) == want }) {
			out = append(out, p)
		}
	}
	return out
}

// firstWord is a bank's first word, as people say it ("Access", "Opay"),
// when it is more than the bank's kind.
func firstWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 || len(f[0]) < 3 {
		return ""
	}
	switch strings.ToLower(f[0]) {
	case "first", "united", "union", "bank":
		return ""
	}
	return f[0]
}

// localPhone is a Nigerian phone in its local form (08031234567); "" when
// it is none.
func localPhone(phone string) string {
	var d []byte
	for i := 0; i < len(phone); i++ {
		if phone[i] >= '0' && phone[i] <= '9' {
			d = append(d, phone[i])
		}
	}
	s := string(d)
	if strings.HasPrefix(s, "234") && len(s) == 13 {
		s = "0" + s[3:]
	}
	if len(s) != 11 {
		return ""
	}
	return s
}

func tailDigits(s string, n int) string {
	var d []byte
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			d = append(d, s[i])
		}
	}
	if len(d) < n {
		return ""
	}
	return string(d[len(d)-n:])
}

// Networks by a Nigerian number's prefix (its first four digits, in the
// local form). Numbers move between networks: a guess, shown before
// anything is bought.
var networkPrefixes = map[string]string{}

func init() {
	for net, ps := range map[string][]string{
		"MTN":     {"0703", "0704", "0706", "0803", "0806", "0810", "0813", "0814", "0816", "0903", "0906", "0913", "0916", "07025", "07026"},
		"Airtel":  {"0701", "0708", "0802", "0808", "0812", "0901", "0902", "0904", "0907", "0912"},
		"Glo":     {"0705", "0805", "0807", "0811", "0815", "0905", "0915"},
		"9mobile": {"0809", "0817", "0818", "0908", "0909"},
	} {
		for _, p := range ps {
			networkPrefixes[p] = net
		}
	}
}

// NetworkPrefixes are the prefixes of a network (MTN, Airtel, Glo,
// 9mobile; any case, or a biller's name with it, as "MTN Airtime"),
// sorted: nil for one that is not a phone network. The app picks a
// number's network by them as it is typed (docs/spec/bills-airtime.md,
// "As built: the familiar flows").
func NetworkPrefixes(name string) []string {
	net := networkNamed(name)
	if net == "" {
		return nil
	}
	var out []string
	for p, n := range networkPrefixes {
		if n == net {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// networkNamed is the network a name says: the whole name, or one of its
// words ("MTN Airtime", "Glo Data"); "" for none.
func networkNamed(name string) string {
	words := append([]string{strings.TrimSpace(name)}, strings.Fields(name)...)
	for _, w := range words {
		for _, net := range []string{"MTN", "Airtel", "Glo", "9mobile"} {
			if strings.EqualFold(w, net) {
				return net
			}
		}
	}
	return ""
}

// Network is a Nigerian phone's network by its prefix; "" when not known.
func Network(phone string) string {
	d := tailDigits(phone, 1)
	if d == "" {
		return ""
	}
	digits := ""
	for i := 0; i < len(phone); i++ {
		if phone[i] >= '0' && phone[i] <= '9' {
			digits += string(phone[i])
		}
	}
	if strings.HasPrefix(digits, "234") && len(digits) == 13 {
		digits = "0" + digits[3:]
	}
	if len(digits) != 11 {
		return ""
	}
	if n, ok := networkPrefixes[digits[:5]]; ok {
		return n
	}
	return networkPrefixes[digits[:4]]
}

// shortBanks are the names people call banks by, for a part's label.
var shortBanks = map[string]string{
	"guaranty trust bank": "GTB", "first bank of nigeria": "First Bank", "united bank for africa": "UBA", "zenith bank": "Zenith",
	"access bank": "Access", "fidelity bank": "Fidelity", "union bank of nigeria": "Union", "first city monument bank": "FCMB",
	"sterling bank": "Sterling", "wema bank": "Wema", "stanbic ibtc bank": "Stanbic", "ecobank nigeria": "Ecobank", "polaris bank": "Polaris",
	"keystone bank": "Keystone", "opay": "Opay", "opay digital services limited": "Opay", "palmpay limited": "PalmPay", "moniepoint mfb": "Moniepoint", "kuda mfb": "Kuda", "palmpay": "PalmPay", "moniepoint microfinance bank": "Moniepoint", "kuda microfinance bank": "Kuda",
}

// Label is the label a part takes when it is grouped (§5.4): a bank's
// short name, a phone's network, a place's title ("home" for the default
// place), else its kind's word.
func Label(kind, title string, details map[string]any) string {
	str := func(k string) string { v, _ := details[k].(string); return v }
	var l string
	switch kind {
	case KindBankAccount:
		b := strings.ToLower(strings.TrimSpace(str("bank_name")))
		l = shortBanks[b]
		if l == "" {
			l = strings.TrimSuffix(strings.TrimSuffix(str("bank_name"), " Bank"), " Microfinance Bank")
		}
	case KindPerson:
		if n := Network(str("phone")); n != "" {
			l = n
		} else if str("phone") == "" && str("email") != "" {
			l = "Email"
		} else {
			l = "details"
		}
	case KindProviderAccount:
		l = str("provider")
		if str("type") == "phone" {
			if n := Network(str("number")); n != "" {
				l = n
			}
		}
	case KindPlace:
		if v, _ := details["default"].(bool); v {
			l = "home"
		} else {
			l = title
		}
	case KindText:
		l = "text"
	case KindFile:
		l = "file"
	default:
		l = title
	}
	l = strings.Join(strings.Fields(l), " ")
	if l == "" {
		l = kind
	}
	if r := []rune(l); len(r) > MaxPartLabel {
		l = strings.TrimSpace(string(r[:MaxPartLabel]))
	}
	return l
}

// LabelIn is the label a part takes in the Smarto called name: a place
// titled only by that name again ("save ade: 12 Allen Avenue, Ikeja") is
// told from the next by its area.
func LabelIn(name, kind, title string, details map[string]any) string {
	l := Label(kind, title, details)
	if area, _ := details["area"].(string); kind == KindPlace && LabelName(l) == LabelName(name) && strings.TrimSpace(area) != "" {
		return Label(kind, area, nil)
	}
	return l
}

// LabelName is a label as part of a name ("GTB" → "gtb", "Lekki office" →
// "lekki-office"), for the part's own name when it is grouped (@adeyemi-gtb).
func LabelName(label string) string {
	w := wordRe.FindAllString(strings.ToLower(label), -1)
	return strings.Join(w, "-")
}

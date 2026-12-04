package saved

import (
	"regexp"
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
	}
	return false
}

// mainKind is the kind whose main part answers a need: the place for an
// address (a person's address is offered beside it), the person for a
// phone.
func mainKinds(need string) []string {
	switch need {
	case NeedAccount:
		return []string{KindBankAccount}
	case NeedPhone:
		return []string{KindPerson, KindProviderAccount}
	case NeedPlace:
		// A person's address is offered beside the places, never the main
		// one for being the main person (both offered, §6.2).
		return []string{KindPlace}
	case NeedPerson:
		return []string{KindPerson}
	}
	return nil
}

// Picked is what Pick found: the part, or the parts to choose between
// (none of them picked), or none of the kind (both empty).
type Picked struct {
	Part    *Part
	Choices []Part
}

var wordRe = regexp.MustCompile(`[a-z0-9]+`)

// Pick is the part a request needs, by the spec's order (§6.2): the one
// said (its label, or its last digits, among the words), the only one,
// the main one; else the ones to choose between.
func Pick(parts []Part, need, words string) Picked {
	var fit []Part
	for _, p := range parts {
		if p.Gives(need) {
			fit = append(fit, p)
		}
	}
	if len(fit) == 0 {
		return Picked{}
	}
	if said := saidParts(fit, words); len(said) == 1 {
		return Picked{Part: &said[0]}
	} else if len(said) > 1 {
		return Picked{Choices: said}
	}
	if len(fit) == 1 {
		return Picked{Part: &fit[0]}
	}
	for _, k := range mainKinds(need) {
		for i, p := range fit {
			if p.Main && p.Kind == k {
				return Picked{Part: &fit[i]}
			}
		}
	}
	return Picked{Choices: fit}
}

// saidParts are the parts the words name: by label ("opay", "office"), or
// by their last digits ("ending 5485", "0803").
func saidParts(fit []Part, words string) []Part {
	w := wordRe.FindAllString(strings.ToLower(words), -1)
	if len(w) == 0 {
		return nil
	}
	has := func(label string) bool {
		lw := wordRe.FindAllString(strings.ToLower(label), -1)
		if len(lw) == 0 {
			return false
		}
		for i := 0; i+len(lw) <= len(w); i++ {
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
		digits := p.str("last4")
		if digits == "" {
			digits = tailDigits(p.str("phone"), 4)
		}
		said := has(p.Label)
		for _, x := range w {
			if len(x) >= 4 && digits != "" && strings.HasSuffix(x, digits) {
				said = true
			}
		}
		if said {
			out = append(out, p)
		}
	}
	return out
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
	"keystone bank": "Keystone", "opay": "Opay", "palmpay": "PalmPay", "moniepoint microfinance bank": "Moniepoint", "kuda microfinance bank": "Kuda",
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

// LabelName is a label as part of a name ("GTB" → "gtb", "Lekki office" →
// "lekki-office"), for the part's own name when it is grouped (@adeyemi-gtb).
func LabelName(label string) string {
	w := wordRe.FindAllString(strings.ToLower(label), -1)
	return strings.Join(w, "-")
}

package saved

import (
	"regexp"
	"strings"

	phonenum "github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Reading a message's words for what can be saved (saved-objects §9): "Save
// as…" on a message, and "save mum: GTBank 0123456789" to Taskiem. A bank
// account is read by the understanding engine (engine/understanding: its
// number, bank and the name it gives, by label, layout or what is left of
// the line); a phone, an email and an address (its street, area and
// landmark) here. The kind they make: a bank account when there is an
// account number, an account with a provider when an electricity or TV
// company and its number are given, a place when there is an address, a person when there is
// a phone or an email, else a text of the words. Nothing here goes to the
// AI, and nothing is kept: the person sees it filled in and saves it.

// Reading is what the words hold, for the sheet that saves one.
type Reading struct {
	Kind string `json:"kind"`
	// Title is a name the words give ("Account name: Ada Obi"), or "".
	Title string `json:"title"`
	// Details are the kind's fields as saved.Clean takes them, and for a
	// bank account bank_name and account_number (account_number is the
	// person's own words read back to them; it is sealed once saved).
	Details map[string]string `json:"details"`
}

var (
	readEmail = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	// A phone: +234 or 0, then 7, 8 or 9 and 9 more digits, spaced or not;
	// or 234 with no plus, its 13 digits together ("2348031234567").
	readPhone = regexp.MustCompile(`(?:\+\s?234|\b0)[\s-]?[789](?:[\s-]?\d){9}\b|\b234[789][01]\d{8}\b`)
	// "Account name: Ada Obi", "Name - Ada Obi": taken out of a person's
	// note.
	readNamed = regexp.MustCompile(`(?im)^\s*(?:acc(?:oun)?t\.?\s*name\s*[:\-–]?|name\s*[:\-–])\s*([A-Za-z][A-Za-z .'\-]{1,80})$`)
	// "Address: …", a line given as one.
	readAddress = regexp.MustCompile(`(?im)^\s*(?:address|addr|location)\s*[:\-–]\s*(.+)$`)
	// A street: a word that names one.
	readStreet = regexp.MustCompile(`(?i)\b(street|st|road|rd|avenue|ave|close|crescent|cres|way|lane|ln|drive|dr|estate|layout|junction|expressway|boulevard|blvd|plaza|quarters|qtrs)\b\.?`)
	// A landmark: "opposite the filling station", "beside GTBank".
	readLandmark = regexp.MustCompile(`(?i)^(opposite|opp\.?|beside|near|behind|close to|next to|after|before|by|off|in front of|adjacent to)\b`)
	readNotWord  = regexp.MustCompile(`[^a-zA-Z0-9]+`)
)

// readNote is what is left of the words once what was read is taken out:
// kept as the note ("call after 6"), its spaces folded, up to MaxNote.
func readNote(text string, taken ...string) string {
	for _, t := range taken {
		if t != "" {
			text = strings.Replace(text, t, " ", 1)
		}
	}
	text = strings.Trim(strings.Join(strings.Fields(text), " "), " ,.;:-–")
	return clip(text, MaxNote)
}

// Read reads the words for what can be saved.
func Read(text string) Reading {
	text = strings.TrimSpace(text)
	r := Reading{Details: map[string]string{}}
	if typ, provider, number, note, ok := readProvider(text); ok {
		r.Kind = KindProviderAccount
		r.Details["type"], r.Details["provider"], r.Details["number"] = typ, provider, number
		if note != "" {
			r.Details["note"] = note
		}
		return r
	}
	// A bank account: the engine's reading. A bank it is not sure of (a
	// misspelling as close to two) is left for the person to pick.
	if pay := understanding.ReadPayment(text, understanding.Options{}); pay.Found {
		r.Kind = KindBankAccount
		r.Details["account_number"] = pay.Get("account_number")
		if b := pay.Get("bank"); b != "" {
			r.Details["bank_name"] = b
		}
		r.Title = pay.Get("name")
		return r
	}
	rest := text
	if m := readEmail.FindString(rest); m != "" {
		r.Details["email"] = m
		rest = strings.Replace(rest, m, " ", 1)
	}
	if m := readPhone.FindString(rest); m != "" {
		n := m
		if strings.HasPrefix(n, "234") {
			n = "+" + n
		}
		if p, err := phonenum.Normalise(n); err == nil {
			r.Details["phone"], r.Details["phone_written"] = p, m
		}
	}
	if line, area, landmark, found := readPlace(text); line != "" {
		r.Kind = KindPlace
		r.Details["line"] = line
		if area != "" {
			r.Details["area"] = area
		}
		if landmark != "" {
			r.Details["landmark"] = landmark
		}
		delete(r.Details, "email")
		if note := readNote(text, found, r.Details["phone_written"]); note != "" {
			r.Details["note"] = note
		}
		delete(r.Details, "phone_written")
		return r
	}
	if r.Details["phone"] != "" || r.Details["email"] != "" {
		r.Kind = KindPerson
		named := ""
		if m := readNamed.FindString(text); m != "" {
			named = m
		}
		if note := readNote(text, r.Details["email"], r.Details["phone_written"], named); note != "" {
			r.Details["note"] = note
		}
		delete(r.Details, "phone_written")
		return r
	}
	delete(r.Details, "phone_written")
	r.Kind = KindText
	r.Details = map[string]string{"body": text}
	return r
}

// providers are the companies whose own name in front of a number says it
// is an account with them: the electricity companies and pay TV.
var providers = []struct {
	typ, name string
	re        *regexp.Regexp
}{
	{"electricity", "Ikeja Electric", regexp.MustCompile(`(?i)\b(?:ikeja\s+electric(?:ity)?|ikedc)\b`)},
	{"electricity", "Eko Electricity", regexp.MustCompile(`(?i)\b(?:eko\s+electric(?:ity)?|ekedc)\b`)},
	{"electricity", "Abuja Electricity", regexp.MustCompile(`(?i)\b(?:abuja\s+electric(?:ity)?|aedc)\b`)},
	{"electricity", "Ibadan Electricity", regexp.MustCompile(`(?i)\b(?:ibadan\s+electric(?:ity)?|ibedc)\b`)},
	{"electricity", "Enugu Electricity", regexp.MustCompile(`(?i)\b(?:enugu\s+electric(?:ity)?|eedc)\b`)},
	{"electricity", "Port Harcourt Electricity", regexp.MustCompile(`(?i)\b(?:port\s*harcourt\s+electric(?:ity)?|phedc?)\b`)},
	{"electricity", "Kano Electricity", regexp.MustCompile(`(?i)\b(?:kano\s+electric(?:ity)?|kedco)\b`)},
	{"electricity", "Kaduna Electric", regexp.MustCompile(`(?i)\bkaduna\s+electric(?:ity)?\b`)},
	{"electricity", "Jos Electricity", regexp.MustCompile(`(?i)\b(?:jos\s+electric(?:ity)?|jedc?)\b`)},
	{"electricity", "Benin Electricity", regexp.MustCompile(`(?i)\b(?:benin\s+electric(?:ity)?|bedc)\b`)},
	{"electricity", "Yola Electricity", regexp.MustCompile(`(?i)\b(?:yola\s+electric(?:ity)?|yedc)\b`)},
	{"tv", "DStv", regexp.MustCompile(`(?i)\bds\s?tv\b`)},
	{"tv", "GOtv", regexp.MustCompile(`(?i)\bgo\s?tv\b`)},
	{"tv", "StarTimes", regexp.MustCompile(`(?i)\bstar\s?times\b`)},
}

// providerNumber is a meter's or a smartcard's number: 10 to 13 digits on
// their own, spaced or not.
var providerNumber = regexp.MustCompile(`\b\d(?:[ -]?\d){9,12}\b`)

// providerFiller are words beside the number that say only what it is.
var providerFiller = regexp.MustCompile(`(?i)\b(?:prepaid|postpaid|meter|smart\s?card|decoder|iuc|account|number|no|is|the|my|our)\b`)

// readProvider reads words that are only an account with a provider
// ("Ikeja Electric 45012345678"): one company named, one number, and at
// most a few words more, kept as its note. Never when a bank is named.
func readProvider(text string) (typ, provider, number, note string, ok bool) {
	if BankNamed(text) != "" {
		return "", "", "", "", false
	}
	nums := providerNumber.FindAllString(text, -1)
	if len(nums) != 1 || readPhone.FindString(text) != "" {
		return "", "", "", "", false
	}
	rest := strings.Replace(text, nums[0], " ", 1)
	for _, p := range providers {
		if !p.re.MatchString(rest) {
			continue
		}
		if ok {
			return "", "", "", "", false // two companies: which is not known
		}
		typ, provider, ok = p.typ, p.name, true
		rest = p.re.ReplaceAllString(rest, " ")
	}
	left := strings.Fields(strings.NewReplacer(":", " ", ",", " ", ".", " ").Replace(providerFiller.ReplaceAllString(rest, " ")))
	if !ok || len(left) > 4 {
		return "", "", "", "", false
	}
	return typ, provider, strings.NewReplacer(" ", "", "-", "").Replace(nums[0]), strings.Join(left, " "), true
}

// readPlace reads an address: given as one ("Address: …"), or a line
// with a number and a word that names a street ("12 Herbert Macaulay
// Way": "I'll close the shop by 6" names none, "on my way" no number);
// then its parts by commas: the street and number, the area after it, a
// landmark ("opposite the filling station"). whole is the words read as
// the address, as written.
func readPlace(text string) (line, area, landmark, whole string) {
	found := ""
	if m := readAddress.FindStringSubmatch(text); m != nil {
		found, whole = m[1], m[0]
	} else {
		for _, l := range strings.Split(text, "\n") {
			if streetLine(l) {
				found, whole = l, l
				break
			}
		}
		// A line the understanding engine reads as a street in a place,
		// with no street's word ("Plot 1234 Cadastral Zone B06, Mabushi,
		// Abuja").
		for _, l := range strings.Split(text, "\n") {
			if found != "" {
				break
			}
			if ad, ok := understanding.ReadAddress(l); ok && ad.Street != "" && (ad.Area != "" || ad.State != "") {
				found, whole = l, l
			}
		}
	}
	if found == "" {
		return "", "", "", ""
	}
	// What else the line holds (a phone, an email) is not the address.
	found = readPhone.ReplaceAllString(readEmail.ReplaceAllString(found, ""), "")
	for _, part := range strings.Split(found, ",") {
		part = strings.Trim(strings.TrimSpace(part), ".")
		switch {
		case part == "":
		case readLandmark.MatchString(part):
			if landmark == "" {
				landmark = part
			}
		case line == "":
			line = part
		case area == "":
			area = part
		}
	}
	// The understanding engine's reading (Nigeria's places): the area by
	// its own name ("Surelere" is Surulere, "V.I." Victoria Island), and,
	// written without commas, the street, area and landmark apart ("12
	// Herbert Macaulay Way Yaba opposite the filling station").
	if ad, ok := understanding.ReadAddress(found); ok {
		if !strings.Contains(found, ",") && ad.Street != "" {
			line = ad.Street
			if ad.Landmark != "" {
				landmark = ad.Landmark
			}
		}
		if ad.Area != "" {
			area = ad.Area
		}
	}
	return line, area, landmark, whole
}

// readHouse is a house number: "12", "12b", "No. 12", "Plot 4".
var readHouse = regexp.MustCompile(`(?i)(^|[\s,])(?:no\.?\s*|plot\s+|block\s+)?\d+[a-z]?\b`)

// streetLine says whether a line reads as an address: a house number
// before a word that names a street, in the same part of it (up to a
// comma).
func streetLine(l string) bool {
	for _, part := range strings.Split(l, ",") {
		loc := readStreet.FindStringIndex(part)
		if loc == nil {
			continue
		}
		if readHouse.MatchString(part[:loc[0]]) {
			return true
		}
	}
	return false
}

// BankNamed is the bank the words name ("gtb", "first bank", "Acess"), by
// its full name, or "" (the understanding engine's banks).
func BankNamed(text string) string { return understanding.BankIn(text) }

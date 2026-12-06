package saved

import (
	"sort"
	"strings"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Suggestions (docs/spec/saved-smart-objects.md §13 phase 4, "As built:
// phase 4"): saved things of one owner whose titles name the same person
// ("Adeyemi GTB", "Adeyemi", "adeyemi-opay") are offered for grouping
// under one Smarto, never grouped by themselves. Who a title names is its
// leading name words, folded (tone marks gone), before the first word
// that says what it is rather than whose: a bank, a network, a place word
// (home, office, shop), a kind's word (account, phone), a number.

// PersonWords are the words of a title (or a name, "adeyemi-opay") that
// name whose it is, folded ("Ádéyẹmí GTB" gives ["adeyemi"]), and those
// words as written ("Ádéyẹmí"); nil when it names nobody ("Home", "GTB
// 2"). At most three words.
func PersonWords(title string) (key []string, shown string) {
	var words, written []string
	for _, tok := range strings.FieldsFunc(title, func(r rune) bool {
		return r == ' ' || r == '-' || r == '_' || r == ',' || r == '/' || r == '(' || r == ')' || r == '.' || r == '|' || r == '·'
	}) {
		parts := wordRe.FindAllString(lang.Fold(tok), -1)
		for i, p := range parts {
			// "Adeyemi's": the 's is no word of the name.
			if p == "s" && i > 0 {
				continue
			}
			words = append(words, p)
			w := strings.Trim(tok, "'’\"")
			if j := strings.IndexAny(w, "'’"); j > 0 {
				w = w[:j]
			}
			if len(parts) > 1 && i > 0 {
				w = p
			}
			written = append(written, w)
		}
	}
	// Words that say nothing of whose: dropped wherever they are.
	var kw, kwr []string
	for i, w := range words {
		if fillers[w] {
			continue
		}
		kw, kwr = append(kw, w), append(kwr, written[i])
	}
	// A place named first ("Office (Lekki)", "Shop Yaba") names a place,
	// not a person.
	if len(kw) > 0 && placeWords[kw[0]] {
		return nil, ""
	}
	i := 0
	// A title that starts by saying what ("GTB Adeyemi", "Office Bola"):
	// past those words. An everyday word that is also a bank's ("Unity",
	// "Sterling") is a name there.
	for i < len(kw) {
		n := labelAt(kw, i, true)
		if n == 0 {
			break
		}
		i += n
	}
	var shownW []string
	for ; i < len(kw) && len(key) < 3; i++ {
		if labelAt(kw, i, i == 0) > 0 {
			break
		}
		w := kw[i]
		if len(w) < 2 || allDigits(w) {
			break
		}
		key = append(key, w)
		shownW = append(shownW, kwr[i])
	}
	if len(key) == 0 {
		return nil, ""
	}
	return key, strings.Join(shownW, " ")
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// fillers are words that never name whose a thing is.
var fillers = set("my", "our", "the", "his", "her", "their", "of", "for", "and", "to", "mr", "mrs", "ms", "miss", "dr", "chief", "alhaji", "alhaja",
	"pastor", "prof", "engr", "barr", "sir", "madam", "hon")

// placeWords name a place.
var placeWords = set("home", "house", "work", "office", "shop", "store", "school", "church", "mosque", "village", "hostel", "flat", "apartment", "site",
	"warehouse", "place", "address", "compound", "estate", "branch", "stall", "kiosk", "salon")

// labelWords say what a thing is, not whose: networks, places, kinds.
var labelWords = func() map[string]bool {
	m := set(
		"mtn", "airtel", "glo", "9mobile", "etisalat", "ntel", "smile", "spectranet",
		"account", "acct", "acc", "bank", "mfb", "psb", "microfinance", "wallet", "card", "savings", "current", "salary", "domiciliary", "dom",
		"phone", "line", "number", "no", "num", "mobile", "whatsapp", "tel", "cell", "email", "mail", "details", "contact", "info",
		"main", "new", "old", "second", "other", "personal", "business", "biz", "file", "text", "note", "id", "bvn", "nin",
		"meter", "light", "nepa", "phcn", "prepaid", "postpaid", "dstv", "gotv", "startimes", "tv", "cable", "data", "airtime", "internet",
	)
	for w := range placeWords {
		m[w] = true
	}
	return m
}()

// bankNames are the banks' names as people write them (understanding's
// directory and the short names), each as its words; plainBanks those
// that are also everyday words or names ("access", "unity").
var bankNames, plainBanks = func() ([][]string, map[string]bool) {
	var out [][]string
	plain := map[string]bool{}
	add := func(n string) {
		if w := wordRe.FindAllString(lang.Fold(n), -1); len(w) > 0 {
			out = append(out, w)
		}
	}
	for _, b := range understanding.Directory {
		for _, n := range b.Names {
			add(n)
		}
		for _, p := range b.Plain {
			plain[lang.Fold(p)] = true
		}
	}
	for _, s := range shortBanks {
		add(s)
	}
	// Longest first, so "first bank" is read before "first".
	sort.SliceStable(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out, plain
}()

// labelAt is how many words at w[i] say what a thing is (a bank's name
// is several), 0 for a word of a name. first: at a title's start, where
// a bank's name that is an everyday word ("Unity Bello") is a name.
func labelAt(w []string, i int, first bool) int {
	if allDigits(w[i]) || labelWords[w[i]] {
		return 1
	}
	for _, b := range bankNames {
		if i+len(b) > len(w) {
			continue
		}
		match := true
		for j, x := range b {
			if w[i+j] != x {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		if len(b) == 1 && first && plainBanks[b[0]] {
			return 0
		}
		return len(b)
	}
	return 0
}

func set(ws ...string) map[string]bool {
	m := make(map[string]bool, len(ws))
	for _, w := range ws {
		m[w] = true
	}
	return m
}

// Thing is one of an owner's saved things, as suggestions read it.
type Thing struct {
	ID, Name, Title, Kind string
	// PartOf: it is a part of some Smarto already (never suggested again).
	PartOf bool
	// PartKinds: a Smarto's parts' kinds, to keep within its limits.
	PartKinds []string
}

// Suggestion is a grouping offered: Things (ids) under Name, a new
// Smarto titled Title, or added to Into (a Smarto's id) when one exists.
// Holder is the one of Things that has Name now ("" for none): it is
// renamed by its label when the Smarto takes the name.
type Suggestion struct {
	Key    string
	Name   string
	Title  string
	Into   string
	Holder string
	Things []string
}

// IDs are every saved thing the suggestion names, the Smarto with them.
func (s Suggestion) IDs() []string {
	ids := append([]string(nil), s.Things...)
	if s.Into != "" {
		ids = append(ids, s.Into)
	}
	sort.Strings(ids)
	return ids
}

// Pairs are each two of its things, ordered: a suggestion is let go
// ("Not now") by its pairs, and offered again only with a new one.
func (s Suggestion) Pairs() [][2]string {
	ids := s.IDs()
	var out [][2]string
	for i := range ids {
		for j := i + 1; j < len(ids); j++ {
			out = append(out, [2]string{ids[i], ids[j]})
		}
	}
	return out
}

// Groupable kinds go in a Smarto by a suggestion: what a request takes a
// part of.
func Groupable(kind string) bool {
	switch kind {
	case KindBankAccount, KindPerson, KindPlace, KindProviderAccount, KindText, KindFile:
		return true
	}
	return false
}

// whose is a thing's person words: its title's, else its name's.
func whose(t Thing) ([]string, string) {
	if k, s := PersonWords(t.Title); len(k) > 0 {
		return k, s
	}
	return PersonWords(t.Name)
}

// Suggest finds the groupings to offer among one owner's saved things
// (all of them, so names in use are known). Things whose person words are
// the same are one person's; a title of one word ("Adeyemi") is the same
// person as a longer one that starts with it ("Adeyemi Bello") only when
// no other longer one does ("Adeyemi Okafor" too: nobody is sure, so
// nothing is offered for it). A group holding one Smarto offers to add
// the rest to it; two Smartos, nothing (Smartos are not merged); none,
// two or more things to group under a new one. Things already in a
// Smarto, and kinds a Smarto does not hold, are never offered. Limits
// are kept: what would go over is left out.
func Suggest(things []Thing) []Suggestion {
	type member struct {
		t     Thing
		key   string
		shown string
	}
	byKey := map[string][]member{}
	names := map[string]string{} // name → id
	for _, t := range things {
		names[t.Name] = t.ID
		if t.Kind != KindSmart && (t.PartOf || !Groupable(t.Kind)) {
			continue
		}
		k, s := whose(t)
		if len(k) == 0 {
			continue
		}
		key := strings.Join(k, " ")
		byKey[key] = append(byKey[key], member{t, key, s})
	}
	// One word joins the one longer key it starts.
	for key, ms := range byKey {
		if strings.Contains(key, " ") {
			continue
		}
		var longer []string
		for k := range byKey {
			if strings.HasPrefix(k, key+" ") {
				longer = append(longer, k)
			}
		}
		if len(longer) == 1 {
			byKey[longer[0]] = append(byKey[longer[0]], ms...)
			delete(byKey, key)
		}
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []Suggestion
	for _, key := range keys {
		ms := byKey[key]
		sort.SliceStable(ms, func(i, j int) bool {
			if len(ms[i].key) != len(ms[j].key) {
				return len(ms[i].key) < len(ms[j].key)
			}
			return ms[i].t.Name < ms[j].t.Name
		})
		var smarts []Thing
		var loose []member
		for _, m := range ms {
			if m.t.Kind == KindSmart {
				smarts = append(smarts, m.t)
			} else {
				loose = append(loose, m)
			}
		}
		if len(smarts) > 1 || len(loose) == 0 {
			continue
		}
		perKind, total := map[string]int{}, 0
		if len(smarts) == 1 {
			for _, k := range smarts[0].PartKinds {
				perKind[k]++
				total++
			}
		}
		var fit []member
		for _, m := range loose {
			if total >= MaxParts || perKind[m.t.Kind] >= MaxPartsOfKind {
				continue
			}
			perKind[m.t.Kind]++
			total++
			fit = append(fit, m)
		}
		s := Suggestion{}
		for _, m := range fit {
			s.Things = append(s.Things, m.t.ID)
		}
		if len(smarts) == 1 {
			if len(fit) == 0 {
				continue
			}
			s.Into, s.Name, s.Title = smarts[0].ID, smarts[0].Name, smarts[0].Title
		} else {
			if len(fit) < 2 {
				continue
			}
			// The name: the shortest words' (adeyemi), else all of them
			// (adeyemi-bello); free, or one of these things' own.
			mine := map[string]bool{}
			for _, m := range fit {
				mine[m.t.ID] = true
			}
			for _, cand := range []string{NameFor(fit[0].shown), NameFor(key)} {
				if cand == "" {
					continue
				}
				if id, taken := names[cand]; !taken || mine[id] {
					s.Name = cand
					if taken {
						s.Holder = id
					}
					break
				}
			}
			if s.Name == "" {
				continue
			}
			s.Title = fit[0].shown
			for _, m := range fit {
				if m.t.ID == s.Holder {
					s.Title = m.t.Title
				}
			}
		}
		s.Key = strings.Join(s.IDs(), ",")
		out = append(out, s)
	}
	return out
}

// SamePerson says whether a bank's name for an account (or the words a
// person paid it by) names the person of a saved thing's person words:
// every word of the saved one is among the paid one's, in any order (a
// bank writes "BELLO ADEYEMI JOHN" for @adeyemi-bello).
func SamePerson(saved []string, paidTo string) bool {
	if len(saved) == 0 {
		return false
	}
	got := map[string]bool{}
	for _, w := range wordRe.FindAllString(lang.Fold(paidTo), -1) {
		got[w] = true
	}
	for _, w := range saved {
		if !got[w] {
			return false
		}
	}
	return true
}

// Whose is a saved thing's person words: its title's, else its name's.
func Whose(title, name string) []string {
	k, _ := whose(Thing{Title: title, Name: name})
	return k
}

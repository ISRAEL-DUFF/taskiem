package saved

import (
	"slices"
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
// 2"). At most three name words.
//
// A relationship or role word (wife, driver, mama, uncle…, RelationWord)
// beside a name says the thing is about someone related to that person,
// not the person ("Chidi's wife", "Tunde driver", "Mama Chi"): it ends
// the name, and the key carries it marked ("~wife", at the end), so it
// is never the plain name's key and never matches a bank's name. Alone
// ("Mum", "Landlord") it is the person's key, as written. Two
// honorifics, or "and" between names ("Mr. & Mrs. Bello", "Tunde and
// Bisi"), are a couple: "~couple".
func PersonWords(title string) (key []string, shown string) {
	title = strings.ReplaceAll(title, "&", " and ")
	var words, written []string
	for _, tok := range strings.FieldsFunc(title, func(r rune) bool {
		return r == ' ' || r == '-' || r == '_' || r == ',' || r == '/' || r == '(' || r == ')' || r == '.' || r == '|' || r == '·' || r == '+'
	}) {
		parts := wordRe.FindAllString(lang.Fold(tok), -1)
		// "O'Brien", "Mc'Donald": one word with what follows.
		joined := len(parts) > 1 && (parts[0] == "o" || parts[0] == "mc")
		if joined {
			parts = append([]string{parts[0] + parts[1]}, parts[2:]...)
		}
		for i, p := range parts {
			// "Adeyemi's": the 's is no word of the name.
			if p == "s" && i > 0 {
				continue
			}
			words = append(words, p)
			w := strings.Trim(tok, "'’\"")
			if joined {
				w = strings.TrimSuffix(strings.TrimSuffix(w, "'s"), "’s")
			} else if j := strings.IndexAny(w, "'’"); j > 0 {
				w = w[:j]
			}
			if len(parts) > 1 && i > 0 {
				w = p
			}
			written = append(written, w)
		}
	}
	// Words that say nothing of whose: dropped wherever they are; two
	// honorifics before any name are a couple ("Mr and Mrs Bello").
	var kw, kwr []string
	honorifics := 0
	couple := false
	for i, w := range words {
		if fillers[w] {
			if honorific[w] && len(kw) == 0 {
				honorifics++
			}
			// "Tunde and Bisi": two people.
			if w == "and" && len(kw) > 0 {
				couple = true
			}
			continue
		}
		kw, kwr = append(kw, w), append(kwr, written[i])
	}
	if honorifics > 1 {
		couple = true
	}
	// A place named first ("Office (Lekki)", "Shop Yaba") names a place,
	// not a person.
	if len(kw) > 0 && placeWords[kw[0]] {
		return nil, ""
	}
	ctx := bankContext(kw)
	i := 0
	// A title that starts by saying what ("GTB Adeyemi", "Office Bola"):
	// past those words. An everyday word that is also a bank's ("Unity",
	// "Sterling"), or a bank's that is also a given name ("Taj Bello",
	// "Kuda Musa") before another name and with nothing else saying bank,
	// is a name there.
	for i < len(kw) {
		n := labelAt(kw, i, true, ctx)
		if n == 0 {
			break
		}
		i += n
	}
	var shownW, rel []string
	for ; i < len(kw); i++ {
		w := kw[i]
		if RelationWord(w) {
			rel = append(rel, w)
			shownW = append(shownW, kwr[i])
			// Before the name ("Mama Chi", "Uncle Tunde"): the name follows;
			// after it ("Chidi's wife", "Tunde driver"), it ends there.
			if len(key) > 0 {
				break
			}
			continue
		}
		if len(key) >= 3 || labelAt(kw, i, i == 0, ctx) > 0 {
			break
		}
		if len(w) < 2 || allDigits(w) {
			break
		}
		key = append(key, w)
		shownW = append(shownW, kwr[i])
	}
	if len(key) == 0 {
		// "Mum", "Mum home", "Landlord": the relation is whose it is.
		if len(rel) == 0 {
			return nil, ""
		}
		return rel[:1], shownW[0]
	}
	// A relation word read past the name ends it: what is shown is up to
	// it.
	for _, r := range rel {
		key = append(key, "~"+r)
	}
	if couple {
		key = append(key, "~couple")
	}
	return key, strings.Join(shownW, " ")
}

// Marked says whether a key carries a relation ("chidi ~wife"): it is
// about someone related to the person, never the person.
func Marked(key []string) bool {
	for _, w := range key {
		if strings.HasPrefix(w, "~") {
			return true
		}
	}
	return false
}

// bankContext says whether a title's words say bank anywhere ("Taj Bank
// Bello", "Kuda 0123"): then a bank's name that is also a given name is
// the bank.
func bankContext(kw []string) bool {
	for _, w := range kw {
		if bankWords[w] || allDigits(w) && len(w) >= 4 {
			return true
		}
	}
	return false
}

var bankWords = set("bank", "mfb", "microfinance", "psb", "account", "acct", "acc", "transfer")

// nameBanks are banks' one-word names that are also given names (a
// "Taj Bello", "Kuda Musa"): a name at a title's start when another name
// follows and nothing else says bank.
var nameBanks = set("taj", "kuda", "titan", "skye", "wema", "momo")

// RelationWord says whether a word (folded) says how someone is related
// to a person or what they do for them, not who they are: family words in
// English, Pidgin, Yoruba, Igbo and Hausa (mama, iya, nne, baba…), and
// roles (driver, landlord, tailor, oga, madam…). Honorifics (Mr, Mrs,
// Dr, Chief, Alhaji, Alhaja, Pastor) are not: "Alhaji Bello" is Bello.
func RelationWord(w string) bool { return relationWords[w] }

var relationWords = set(
	// family
	"wife", "husband", "hubby", "wifey", "brother", "bro", "sister", "sis", "son", "daughter", "child", "kid", "baby",
	"mum", "mom", "mummy", "mommy", "mother", "mama", "mamma", "dad", "daddy", "father", "papa", "baba",
	"uncle", "aunty", "auntie", "aunt", "cousin", "nephew", "niece", "grandma", "grandpa", "granny", "grandmother", "grandfather",
	"inlaw", "fiance", "fiancee", "twin", "family", "fam",
	// Yoruba, Igbo, Hausa, Pidgin
	"iya", "iyawo", "oko", "egbon", "aburo", "iyalaya", "mummi", "nne", "nna", "nwanne", "dede", "nwunye", "inna", "kawu", "goggo", "yaya",
	"brodaa", "sista",
	// roles
	"friend", "bestie", "driver", "landlord", "landlady", "tenant", "tailor", "mechanic", "boss", "junior", "senior", "oga", "madam", "nanny",
	"cook", "chef", "gateman", "security", "guard", "plumber", "electrician", "barber", "hairdresser", "carpenter", "painter", "maid",
	"houseboy", "housegirl", "cleaner", "gardener", "teacher", "tutor", "doctor", "nurse", "neighbour",
	"neighbor", //nolint:misspell // the American spelling, as people write it
	"colleague", "customer", "client", "vendor", "supplier", "agent", "rider", "dispatch", "keke", "okada", "mallam", "maigadi",
)

// honorific are the fillers that are a person's title (two before a name
// are a couple).
var honorific = set("mr", "mrs", "ms", "miss", "dr", "chief", "alhaji", "alhaja", "pastor", "prof", "engr", "barr", "sir", "hon")

// nameWord says whether a word may be one of a name's.
func nameWord(w string) bool { return len(w) >= 2 && !allDigits(w) && !RelationWord(w) }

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
	"pastor", "prof", "engr", "barr", "sir", "hon")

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
//
// ctx: the title says bank elsewhere (bankContext); else a bank's name
// that is also a given name ("Taj", "Kuda") is a name at the start when
// a name follows ("Taj Bello").
func labelAt(w []string, i int, first, ctx bool) int {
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
		if len(b) == 1 && first && !ctx && nameBanks[b[0]] && i+1 < len(w) && nameWord(w[i+1]) && labelAt(w, i+1, false, ctx) == 0 {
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
// nothing is offered for it), and so does a longer one that starts
// another ("Adeyemi Bello" and "Adeyemi Bello John GTB"); a key about
// someone related ("Chidi's wife", "Mama Chi") joins nothing. A group
// holding one Smarto offers to add the rest to it; two Smartos, nothing (Smartos are not merged); none,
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
	// A key joins the one longer key it starts ("adeyemi" and "adeyemi
	// bello" join "adeyemi bello john"), longest first so a chain is one;
	// two longer ones, nobody is sure. Never a key about someone related
	// ("chidi ~wife"), nor a relation word alone ("mama" is nobody's
	// first name here).
	joinable := func(k string) bool { return !strings.Contains(k, "~") && !RelationWord(k) }
	order := make([]string, 0, len(byKey))
	for k := range byKey {
		order = append(order, k)
	}
	sort.Slice(order, func(i, j int) bool {
		ci, cj := strings.Count(order[i], " "), strings.Count(order[j], " ")
		if ci != cj {
			return ci > cj
		}
		return order[i] < order[j]
	})
	for _, key := range order {
		ms, ok := byKey[key]
		if !ok || !joinable(key) {
			continue
		}
		var longer []string
		for k := range byKey {
			if joinable(k) && strings.HasPrefix(k, key+" ") {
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

// SamePerson says whether a bank's name for an account names the person
// of a saved thing's person words: every word of the saved one is among
// the bank's, in any order (a bank writes "BELLO ADEYEMI JOHN" for
// @adeyemi-bello). One word alone is looser, so it must be the bank
// name's first or last word ("JOHN OKAFOR" for a "John" saved, not "MAMA
// CHI KITCHEN" for "Chi"), and never a relation word ("Mama", "Mum");
// a key about someone related ("chidi ~wife") never matches.
func SamePerson(saved []string, bankName string) bool {
	if len(saved) == 0 || Marked(saved) {
		return false
	}
	words := wordRe.FindAllString(lang.Fold(bankName), -1)
	if len(words) == 0 {
		return false
	}
	if len(saved) == 1 {
		w := saved[0]
		return !RelationWord(w) && (words[0] == w || words[len(words)-1] == w)
	}
	got := map[string]bool{}
	for _, w := range words {
		got[w] = true
	}
	for _, w := range saved {
		if !got[w] {
			return false
		}
	}
	return true
}

// SharesWord says whether two names have a word in common (letters and
// marks aside), so "Bola" and "ADA OBI STORES" do not. True when either
// has no word to compare. The web's sharesWord (lib/payments.ts) and the
// phone's (chat/pay_sheet.dart) read names the same way.
func SharesWord(a, b string) bool {
	words := func(s string) []string {
		return slices.DeleteFunc(wordRe.FindAllString(lang.Fold(s), -1), func(w string) bool { return len(w) < 2 })
	}
	x, y := words(a), words(b)
	if len(x) == 0 || len(y) == 0 {
		return true
	}
	return slices.ContainsFunc(x, func(w string) bool { return slices.Contains(y, w) })
}

// Whose is a saved thing's person words: its title's, else its name's.
func Whose(title, name string) []string {
	k, _ := whose(Thing{Title: title, Name: name})
	return k
}

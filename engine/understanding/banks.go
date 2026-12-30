package understanding

import (
	"regexp"
	"slices"
	"strings"
)

// Banks: Taskiem's own directory of Nigerian banks, microfinance banks and
// payment service banks, each with its full name (as engine/saved's Banks
// write it), its CBN code where the check digit can be worked with it, and
// the names people write for it. A payments provider's own list
// (Options.Banks) is added to it for a reading: a bank only the provider
// lists is found by its listed name, and every bank read carries the
// provider's code.
//
// A bank is read by its names (one to four words), or, misspelt, by the
// closest name ("Acess", "zenit", "moniepont", "fristbank"): one or two
// letters off, never for a short word or a common name, and never guessed
// between two banks as close as each other (the reading then says both).

// Bank is one bank in the directory.
type Bank struct {
	Name string // full name, as Taskiem keeps it
	CBN  string // CBN code (3 digits for deposit money banks, 5 for others), or ""
	// Names are the ways people write it, folded, longest first where one
	// holds another; Plain are those that are also everyday words, read
	// with less confidence ("access", "union").
	Names []string
	Plain []string
	// Codes are the bank's codes in the full list (data/banks_ng.json):
	// its entries this one stands for.
	Codes []string
	// Listed are the codes payment providers' own bank lists give it
	// where those are neither its CBN code nor in the full list (OPay is
	// 999992 at Paystack and iswallet): a provider's list is matched by
	// them too (DirectoryBank).
	Listed []string
	// Kind is what kind of bank a listed bank is (microfinance,
	// mortgage…), and Cue that its names are read only beside a word that
	// says bank or an account number (banklist.go); "" and false for
	// Directory's own.
	Kind string
	Cue  bool
}

// Directory is Taskiem's own list of the banks people pay most, with the
// names they write for them; the full list (banklist.go) adds the rest.
var Directory = []Bank{
	{Name: "Access Bank", Codes: []string{"044"}, CBN: "044", Names: []string{"access bank", "accessbank", "access", "diamond bank", "diamond"}, Plain: []string{"access", "diamond"}},
	{Name: "Citibank Nigeria", Codes: []string{"023"}, CBN: "023", Names: []string{"citibank", "citi bank", "citi"}},
	{Name: "Ecobank Nigeria", Codes: []string{"050"}, CBN: "050", Names: []string{"ecobank", "eco bank", "eco"}},
	{Name: "Fidelity Bank", Codes: []string{"070"}, CBN: "070", Names: []string{"fidelity bank", "fidelity"}},
	{Name: "First Bank of Nigeria", Codes: []string{"011"}, CBN: "011", Names: []string{"first bank of nigeria", "first bank", "firstbank", "fbn", "first bank nigeria"}},
	{Name: "First City Monument Bank", Codes: []string{"214"}, CBN: "214", Names: []string{"first city monument bank", "first city monument", "fcmb"}},
	{Name: "Globus Bank", Codes: []string{"000027"}, CBN: "103", Names: []string{"globus bank", "globus"}},
	{Name: "Guaranty Trust Bank", Codes: []string{"058"}, CBN: "058", Names: []string{"guaranty trust bank", "guaranty trust", "guarantee trust", "gtbank", "gt bank", "gtb", "gtco", "gt", "guaranty"}},
	{Name: "Jaiz Bank", Codes: []string{"301"}, CBN: "301", Names: []string{"jaiz bank", "jaiz"}},
	{Name: "Keystone Bank", Codes: []string{"082"}, CBN: "082", Names: []string{"keystone bank", "keystone"}, Plain: []string{"keystone"}},
	{Name: "Kuda Microfinance Bank", Codes: []string{"090267"}, CBN: "50211", Names: []string{"kuda microfinance bank", "kuda bank", "kuda mfb", "kuda"}},
	{Name: "Lotus Bank", Codes: []string{"000029"}, CBN: "303", Names: []string{"lotus bank"}},
	{Name: "Moniepoint Microfinance Bank", Codes: []string{"090405"}, CBN: "50515", Names: []string{"moniepoint microfinance bank", "moniepoint mfb", "moniepoint", "monie point", "moniepoint bank", "monie"}, Plain: []string{"monie"}},
	{Name: "OPay Digital Services Limited", Codes: []string{"100004", "305"}, Listed: []string{"999992"}, Names: []string{"opay digital services", "opay", "o-pay", "paycom"}},
	{Name: "Optimus Bank", Codes: []string{"000036"}, CBN: "107", Names: []string{"optimus bank", "optimus"}},
	{Name: "PalmPay Limited", Codes: []string{"100033"}, Listed: []string{"999991"}, Names: []string{"palmpay", "palm pay", "palm-pay"}},
	{Name: "Parallex Bank", Codes: []string{"000030"}, CBN: "104", Names: []string{"parallex bank", "parallex"}},
	{Name: "Polaris Bank", Codes: []string{"076"}, CBN: "076", Names: []string{"polaris bank", "polaris", "skye bank", "skye"}},
	{Name: "PremiumTrust Bank", Codes: []string{"000031"}, CBN: "105", Names: []string{"premiumtrust bank", "premium trust bank", "premiumtrust", "premium trust"}},
	{Name: "Providus Bank", Codes: []string{"101"}, CBN: "101", Names: []string{"providus bank", "providus"}},
	{Name: "Signature Bank", Codes: []string{"000034"}, CBN: "106", Names: []string{"signature bank"}},
	{Name: "Stanbic IBTC Bank", Codes: []string{"221"}, CBN: "221", Names: []string{"stanbic ibtc bank", "stanbic ibtc", "stanbic", "ibtc"}},
	{Name: "Standard Chartered Bank", Codes: []string{"068"}, CBN: "068", Names: []string{"standard chartered bank", "standard chartered", "stanchart", "scb"}},
	{Name: "Sterling Bank", Codes: []string{"232"}, CBN: "232", Names: []string{"sterling bank", "sterling", "sterling one"}, Plain: []string{"sterling"}},
	{Name: "SunTrust Bank", Codes: []string{"100"}, CBN: "100", Names: []string{"suntrust bank", "suntrust", "sun trust"}},
	{Name: "Taj Bank", Codes: []string{"000026"}, CBN: "302", Names: []string{"taj bank", "tajbank", "taj"}},
	{Name: "Titan Trust Bank", Codes: []string{"000025"}, CBN: "102", Names: []string{"titan trust bank", "titan trust", "titan"}},
	{Name: "Union Bank of Nigeria", Codes: []string{"032"}, CBN: "032", Names: []string{"union bank of nigeria", "union bank", "unionbank", "union"}, Plain: []string{"union"}},
	{Name: "United Bank for Africa", Codes: []string{"033"}, CBN: "033", Names: []string{"united bank for africa", "united bank of africa", "uba"}},
	{Name: "Unity Bank", Codes: []string{"215"}, CBN: "215", Names: []string{"unity bank", "unity"}, Plain: []string{"unity"}},
	{Name: "Wema Bank", Codes: []string{"035"}, CBN: "035", Names: []string{"wema bank", "wema", "alat", "alat by wema"}},
	{Name: "Zenith Bank", Codes: []string{"057"}, CBN: "057", Names: []string{"zenith bank", "zenith"}},
	// Microfinance banks, payment service banks and others.
	{Name: "Carbon", Codes: []string{"100026"}, Names: []string{"carbon"}, Plain: []string{"carbon"}},
	{Name: "FairMoney Microfinance Bank", Codes: []string{"090551"}, Names: []string{"fairmoney", "fair money", "fairmoney mfb"}},
	{Name: "VFD Microfinance Bank", Codes: []string{"090110"}, Names: []string{"vfd microfinance bank", "vfd mfb", "vfd", "vbank", "v bank"}},
	{Name: "Rubies Microfinance Bank", Codes: []string{"090175"}, Names: []string{"rubies mfb", "rubies bank", "rubies"}},
	{Name: "Sparkle Microfinance Bank", Codes: []string{"090325"}, Names: []string{"sparkle mfb", "sparkle bank", "sparkle"}},
	{Name: "Paga", Codes: []string{"327"}, Names: []string{"paga"}},
	{Name: "9 Payment Service Bank", Codes: []string{"120001"}, Names: []string{"9 payment service bank", "9psb", "9 psb", "9mobile psb"}},
	{Name: "MoMo Payment Service Bank", Codes: []string{"120003"}, Names: []string{"momo psb", "mtn momo", "momo"}},
	{Name: "SmartCash Payment Service Bank", Codes: []string{"120004"}, Names: []string{"smartcash psb", "smartcash", "smart cash"}},
	{Name: "Hope Payment Service Bank", Codes: []string{"120002"}, Names: []string{"hope psb", "hopepsb"}},
	{Name: "Eyowo", Codes: []string{"090328"}, Names: []string{"eyowo"}},
	{Name: "GoMoney", Codes: []string{"100022"}, Names: []string{"gomoney", "go money"}},
	{Name: "LAPO Microfinance Bank", Codes: []string{"090177"}, Names: []string{"lapo mfb", "lapo"}},
	{Name: "Accion Microfinance Bank", Codes: []string{"090134"}, Names: []string{"accion mfb", "accion"}},
	{Name: "Baobab Microfinance Bank", Codes: []string{"090136"}, Names: []string{"baobab mfb", "baobab"}},
	{Name: "Renmoney Microfinance Bank", Codes: []string{"090198"}, Names: []string{"renmoney mfb", "renmoney"}},
	{Name: "FSDH Merchant Bank", Codes: []string{"400001"}, Names: []string{"fsdh merchant bank", "fsdh"}},
	{Name: "Coronation Merchant Bank", Codes: []string{"060001"}, Names: []string{"coronation merchant bank", "coronation"}},
	{Name: "Nova Merchant Bank", Codes: []string{"060003"}, Names: []string{"nova merchant bank", "nova bank"}},
}

// phoneWallets are the wallets that number a person's account by their
// phone without its 0: a phone written beside one may be the account
// (readWalletAccount).
var phoneWallets = set("OPay Digital Services Limited", "PalmPay Limited", "Moniepoint Microfinance Bank", "Paga")

// knownWord reports whether a folded word is one the readers know for
// something else (a word of paying, a filler word, a reference's, a
// phone's, a unit, a title, a name): a bank's name is never read
// misspelt from it ("smartcard" is not SmartCash, "pay" is not OPay).
func knownWord(w string) bool {
	if c, ok := shorthand[w]; ok {
		w = c
	}
	return names[w] || filler[w] || notNameWords[w] || refWords[w] || actionWords[w] || phoneWords[w] || unitWords[w] ||
		titles[w] || businessWords[w] || accountWords[w]
}

// lineIs reports whether the tokens from i to end (not counting end) are
// all the words of their line: a bank on a line of its own.
func (a *Analysis) lineIs(i, end int) bool {
	toks := a.doc.toks
	for k := i - 1; k >= 0 && toks[k].line == toks[i].line; k-- {
		if toks[k].typ != tPunct {
			return false
		}
	}
	for k := end; k < len(toks) && toks[k].line == toks[i].line; k++ {
		if toks[k].typ != tPunct {
			return false
		}
	}
	return true
}

// bankTails are words after a bank's name that belong to it ("Access Bank
// PLC", "Kuda MFB", "OPay Digital Services Limited").
var bankTails = set("bank", "plc", "mfb", "microfinance", "limited", "ltd", "nigeria", "ng", "nig", "digital", "services", "psb", "merchant", "ibtc")

// bankName is one name of one bank, as words.
type bankName struct {
	words  []string
	joined string // without spaces, for misspellings
	bank   int    // index into the reading's directory
	plain  bool
	cue    bool // a listed bank's short name (Bank.Cue)
	common bool // a short name that is an everyday word or a name: never read by itself
}

// directory is the banks for one reading: Taskiem's own and the provider's.
type directory struct {
	banks  []Bank
	listed []ListedBank // per bank: the provider's entry, when matched
	names  []bankName
	first  map[string][]bankName // names by their first word, longest first
}

// bankKey is a bank's name with "Bank", "PLC", "Limited" and the like set
// aside, for comparing names across lists.
func bankKey(name string) string {
	var out []string
	for _, w := range strings.FieldsFunc(fold(name), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) {
		switch w {
		case "bank", "plc", "limited", "ltd", "nigeria", "of", "the", "mfb", "microfinance", "services", "service", "digital", "company", "payment":
		default:
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

var baseDirectory = newDirectory(nil)

func newDirectory(listed []ListedBank) *directory {
	d := &directory{banks: slices.Concat(Directory, listBanks)}
	d.listed = make([]ListedBank, len(d.banks))
	for _, l := range listed {
		if strings.TrimSpace(l.Name) == "" {
			continue
		}
		i := d.find(l.Name)
		if i == -2 {
			continue // two banks of ours: neither is picked
		}
		if i < 0 {
			// A bank only the provider lists: found by its listed name.
			key := bankKey(l.Name)
			if key == "" {
				continue
			}
			d.banks = append(d.banks, Bank{Name: strings.Join(strings.Fields(l.Name), " "), Names: []string{fold(strings.Join(strings.Fields(l.Name), " ")), key}})
			d.listed = append(d.listed, l)
			continue
		}
		if d.listed[i].Name == "" {
			d.listed[i] = l
		}
	}
	for i, b := range d.banks {
		for _, n := range b.Names {
			w := strings.Fields(n)
			joined := strings.Join(w, "")
			common := b.Cue && (len(joined) <= 3 || len(w) > 1 || commonCores[joined] || names[joined] || filler[joined] || notNameWords[joined])
			d.names = append(d.names, bankName{words: w, joined: joined, bank: i, plain: slices.Contains(b.Plain, n), cue: b.Cue, common: common})
		}
	}
	// Longest first, so "first bank" is read before "first".
	slices.SortStableFunc(d.names, func(a, b bankName) int { return len(b.words) - len(a.words) })
	d.first = map[string][]bankName{}
	for _, bn := range d.names {
		d.first[bn.words[0]] = append(d.first[bn.words[0]], bn)
	}
	return d
}

// find is the bank of the directory a listed name is: by its full name
// first, then by its name without "Bank", "MFB" and the like, Directory's
// own before the full list's. -1 when none; -2 when two are as good.
func (d *directory) find(name string) int {
	key, all := bankKey(name), strings.Join(strings.Fields(fold(name)), " ")
	pick := func(hit func(b Bank) bool, cue bool) int {
		found := -1
		for i, b := range d.banks {
			if b.Cue != cue || !hit(b) {
				continue
			}
			if found >= 0 {
				return -2
			}
			found = i
		}
		return found
	}
	full := func(b Bank) bool {
		return strings.Join(strings.Fields(fold(b.Name)), " ") == all || slices.Contains(b.Names, all) && !b.Cue
	}
	keyed := func(b Bank) bool {
		if key == "" {
			return false
		}
		return bankKey(b.Name) == key || !b.Cue && slices.Contains(b.Names, key)
	}
	for _, try := range []struct {
		hit func(Bank) bool
		cue bool
	}{{full, false}, {full, true}, {keyed, false}, {keyed, true}} {
		if i := pick(try.hit, try.cue); i != -1 {
			return i
		}
	}
	return -1
}

// readBanks finds the banks the words name.
func (a *Analysis) readBanks() {
	d := baseDirectory
	if len(a.opt.Banks) > 0 {
		d = newDirectory(a.opt.Banks)
	}
	toks := a.doc.toks
	for i := 0; i < len(toks); i++ {
		if toks[i].typ != tWord && (toks[i].typ != tNum || toks[i].text != "9") {
			continue
		}
		if e, n, ok := a.bankAt(d, i); ok {
			// The bank's own trailing words: "Bank", "PLC", "MFB".
			j := i + n
			for j < len(toks) && toks[j].line == toks[i].line && toks[j].typ == tWord && (listTails[toks[j].canon] || toks[j].canon == "and" && j+1 < len(toks) && toks[j+1].canon == "loans") {
				j++
			}
			e.Span = Span{toks[i].start, toks[j-1].end}
			e.Line = toks[i].line
			for k := i; k < j; k++ {
				a.used[k] = true
			}
			a.add(e)
			i = j - 1
		}
	}
}

// bankAt reads a bank's name starting at token i: n is how many tokens it
// takes.
func (a *Analysis) bankAt(d *directory, i int) (Entity, int, bool) {
	toks := a.doc.toks
	words := func(n int) ([]string, bool) {
		var w []string
		for k := i; k < i+n; k++ {
			if k >= len(toks) || toks[k].line != toks[i].line || toks[k].typ == tPunct || toks[k].typ == tEmail {
				return nil, false
			}
			w = append(w, toks[k].canon)
		}
		return w, true
	}
	// By a name, longest first: the banks with a name of one length the
	// words are, then shorter.
	cands := d.first[toks[i].canon]
	for k := 0; k < len(cands); {
		size := len(cands[k].words)
		var hits []bankName
		for ; k < len(cands) && len(cands[k].words) == size; k++ {
			if w, ok := words(size); ok && slices.Equal(w, cands[k].words) {
				hits = append(hits, cands[k])
			}
		}
		if len(hits) > 0 {
			if e, ok := a.byName(d, i, size, hits); ok {
				return e, size, true
			}
		}
	}
	// Misspelt: one token, or two written together ("frist bank").
	for n := 2; n >= 1; n-- {
		w, ok := words(n)
		if !ok {
			continue
		}
		joined := strings.Join(w, "")
		if len(joined) < 5 || !isLetters(joined) || n == 1 && knownWord(joined) {
			continue
		}
		// Two words written together: the first a word of its own ("frist
		// bank", not "d monie"), the second one of a bank's ("bank") or a
		// word the readers do not know ("smart card" is not SmartCash).
		if n == 2 && (len(w[0]) < 3 || knownWord(w[0]) || knownWord(w[1]) && !bankTails[w[1]]) {
			continue
		}
		_, cue := a.cueAt(i, i+n)
		if b, others, dist := d.closest(joined, cue > 0); b >= 0 || len(others) > 1 {
			if len(others) > 1 {
				return Entity{Kind: KindBank, Confidence: 0.35, How: "fuzzy", Others: others}, n, true
			}
			return d.entity(b, 0.85-0.1*float64(dist), "fuzzy"), n, true
		}
	}
	return Entity{}, 0, false
}

// byName picks the bank the words at token i name, among the banks with
// a name of size words that they are (hits): a listed bank whose kind the
// next word says ("Fcmb MFB"), else Directory's own, else a listed bank
// beside "Bank" or an account number. ok is false when none may be read.
func (a *Analysis) byName(d *directory, i, size int, hits []bankName) (Entity, bool) {
	toks := a.doc.toks
	next := i + size
	kind, strength := a.cueAt(i, next)
	var listed []bankName
	if strength == 2 {
		for _, bn := range hits {
			if bn.cue && d.banks[bn.bank].Kind == kind {
				listed = append(listed, bn)
			}
		}
		if len(listed) > 0 {
			return d.pick(listed, 0.95), true
		}
	}
	for _, bn := range hits {
		if bn.cue {
			continue
		}
		conf := 0.95
		followed := next < len(toks) && toks[next].line == toks[i].line && bankTails[toks[next].canon]
		switch {
		case bn.plain && !followed && !a.besideAccount(i, next) && !a.lineIs(i, next) && !labelBefore(a.doc, i, bankLabels):
			// "access", "union", "carbon", "monie": everyday words too.
			// Not beside "Bank", the account number or a bank's label, nor
			// a line of its own, it is the word ("I dont have access",
			// "union dues", "Unity road"): read below the bar, so it does
			// not fill the bank.
			conf = 0.45
		case bn.plain && !followed:
			conf = 0.75
		case len(bn.joined) <= 3 && !followed && bn.joined != "gtb" && bn.joined != "uba" && bn.joined != "fbn" && bn.joined != "vfd" && bn.joined != "scb":
			conf = 0.8
		}
		return d.entity(bn.bank, conf, "alias"), true
	}
	listed = listed[:0]
	for _, bn := range hits {
		if bn.cue {
			listed = append(listed, bn)
		}
	}
	if len(listed) == 0 {
		return Entity{}, false
	}
	if strength > 0 {
		// "Ekondo Bank", "Peace Bank": a bank, less sure of an everyday word.
		if len(listed) > 1 {
			var banks []bankName
			for _, bn := range listed {
				if d.banks[bn.bank].Kind == kindBank {
					banks = append(banks, bn)
				}
			}
			if len(banks) == 1 {
				listed = banks
			}
		}
		conf := 0.9
		if listed[0].common {
			conf = 0.6
		}
		return d.pick(listed, conf), true
	}
	if len(listed) != 1 {
		return Entity{}, false
	}
	bn := listed[0]
	// By itself, only right beside an account number ("0123456789
	// Ekondo", "KongaPay 0123456789"): a payments company is talked about
	// too ("pay the bill through Interswitch"). A wallet's name written
	// whole ("Fidelity Mobile") is surer than a short name; never an
	// everyday word or a name.
	if !a.besideAccount(i, next) {
		return Entity{}, false
	}
	if d.banks[bn.bank].Kind == kindOther && (len(bn.words) > 1 || !bn.common && len(bn.joined) >= 5) {
		return d.entity(bn.bank, 0.85, "alias"), true
	}
	if !bn.common && len(bn.joined) >= 5 {
		return d.entity(bn.bank, 0.6, "alias"), true
	}
	return Entity{}, false
}

// pick is the bank of hits, or, when they are more than one, a reading
// that names them all and picks none.
func (d *directory) pick(hits []bankName, conf float64) Entity {
	var others []string
	for _, bn := range hits {
		if n := d.banks[bn.bank].Name; !slices.Contains(others, n) {
			others = append(others, n)
		}
	}
	if len(others) > 1 {
		return Entity{Kind: KindBank, Confidence: 0.35, How: "alias", Others: others}
	}
	return d.entity(hits[0].bank, conf, "alias")
}

// entity is a reading of bank b.
func (d *directory) entity(b int, conf float64, how string) Entity {
	e := Entity{Kind: KindBank, Value: d.banks[b].Name, Confidence: conf, How: how, Code: d.banks[b].CBN}
	if l := d.listed[b]; l.Name != "" {
		e.Code, e.Listed = l.Code, l.Name
	}
	return e
}

// closest is the bank whose name a misspelt word is closest to: one letter
// off for a word of 5 to 8 letters, two for longer. A listed bank's short
// name only when a word after says bank (cue), and never one that is an
// everyday word or shorter than 6 letters. When two banks are as close,
// others names both and b is -1.
func (d *directory) closest(word string, cue bool) (b int, others []string, dist int) {
	allowed := 1
	if len(word) >= 9 {
		allowed = 2
	}
	best := allowed + 1
	b = -1
	for _, bn := range d.names {
		if len(bn.joined) < 5 || abs(len(bn.joined)-len(word)) > allowed || bn.cue && (!cue || bn.common || len(bn.joined) < 6) {
			continue
		}
		dd := editDistance(word, bn.joined, allowed)
		switch {
		case dd < best:
			best, b, others = dd, bn.bank, []string{d.banks[bn.bank].Name}
		case dd == best && b >= 0 && bn.bank != b && !slices.Contains(others, d.banks[bn.bank].Name):
			others = append(others, d.banks[bn.bank].Name)
		}
	}
	if best > allowed {
		return -1, nil, 0
	}
	if len(others) > 1 {
		return -1, others, best
	}
	return b, nil, best
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func isLetters(s string) bool {
	for _, r := range s {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return s != ""
}

// editDistance is the optimal string alignment distance of a and b (a
// letter added, dropped, changed or two swapped), or max+1 when more.
func editDistance(a, b string, max int) int {
	ra, rb := []rune(a), []rune(b)
	if abs(len(ra)-len(rb)) > max {
		return max + 1
	}
	prev2 := make([]int, len(rb)+1)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		low := cur[0]
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				cur[j] = min(cur[j], prev2[j-2]+1)
			}
			low = min(low, cur[j])
		}
		if low > max {
			return max + 1
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(rb)]
}

// DirectoryBank is the directory's bank that name is (its full name, or
// one of the ways people write it), for matching a payment provider's own
// list, which may name or number it otherwise ("OPay", 999992).
func DirectoryBank(name string) (Bank, bool) {
	f := strings.Join(strings.Fields(strings.ToLower(name)), " ")
	if f == "" {
		return Bank{}, false
	}
	for _, b := range Directory {
		if strings.EqualFold(b.Name, f) || slices.Contains(b.Names, f) {
			return b, true
		}
	}
	if full := BankIn(name); full != "" {
		for _, b := range Directory {
			if b.Name == full {
				return b, true
			}
		}
	}
	return Bank{}, false
}

// Is reports whether a provider's list entry (its name and code) is this
// bank: by a code of the bank's, or by its name read as the bank.
func (b Bank) Is(name, code string) bool {
	if code != "" && (code == b.CBN || slices.Contains(b.Codes, code) || slices.Contains(b.Listed, code)) {
		return true
	}
	if d, ok := DirectoryBank(name); ok && d.Name == b.Name {
		return true
	}
	return false
}

// BankIn is the bank the words name, by its full name, or "" when they
// name none or it is not sure which.
func BankIn(text string) string {
	if e, ok := Read(text, Options{}).Best(KindBank); ok {
		return e.Value
	}
	return ""
}

// NUBANFits reports whether number (10 digits) can be an account at the
// bank with CBN's code (3 digits for deposit money banks, 5 for other
// institutions, worked as "9" and the five), by the check digit of CBN's
// standard (weights 3, 7, 3). known is false for a code it cannot be
// worked with. A number that does not fit is not ruled out (some
// providers' numbers are not NUBANs): it is a signal, not a gate.
func NUBANFits(code, number string) (fits, known bool) {
	if len(number) != 10 || !allDigits(number) || !allDigits(code) {
		return false, false
	}
	switch len(code) {
	case 3:
	case 5:
		code = "9" + code
	default:
		return false, false
	}
	s := code + number[:9]
	weights := [3]int{3, 7, 3}
	sum := 0
	for i := 0; i < len(s); i++ {
		sum += int(s[i]-'0') * weights[i%3]
	}
	return (10-sum%10)%10 == int(number[9]-'0'), true
}

// phoneAccount is a Nigerian mobile number without its 0.
var phoneAccount = regexp.MustCompile(`^(?:70|71|80|81|90|91)[0-9]{8}$`)

// WalletBanks are the wallets a number shaped like a phone without its 0
// is most often an account at, the most used first: their numbers have no
// check digit to fit. nil for any other number.
func WalletBanks(number string) []string {
	if !phoneAccount.MatchString(number) {
		return nil
	}
	return []string{"OPay Digital Services Limited", "PalmPay Limited"}
}

// LikelyBanks are the banks of the directory a number is likely at: the
// wallets that number accounts by phone, for one shaped so, then those its
// check digit fits.
func LikelyBanks(number string) []string {
	out := WalletBanks(number)
	for _, b := range Directory {
		if slices.Contains(out, b.Name) {
			continue
		}
		if fits, _ := NUBANFits(b.CBN, number); fits {
			out = append(out, b.Name)
		}
	}
	return out
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

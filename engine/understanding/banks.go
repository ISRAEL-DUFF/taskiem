package understanding

import (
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
}

// Directory is Taskiem's own list of banks.
var Directory = []Bank{
	{Name: "Access Bank", CBN: "044", Names: []string{"access bank", "accessbank", "access", "diamond bank", "diamond"}, Plain: []string{"access", "diamond"}},
	{Name: "Citibank Nigeria", CBN: "023", Names: []string{"citibank", "citi bank", "citi"}},
	{Name: "Ecobank Nigeria", CBN: "050", Names: []string{"ecobank", "eco bank", "eco"}},
	{Name: "Fidelity Bank", CBN: "070", Names: []string{"fidelity bank", "fidelity"}},
	{Name: "First Bank of Nigeria", CBN: "011", Names: []string{"first bank of nigeria", "first bank", "firstbank", "fbn", "first bank nigeria", "fbn quest"}},
	{Name: "First City Monument Bank", CBN: "214", Names: []string{"first city monument bank", "first city monument", "fcmb"}},
	{Name: "Globus Bank", CBN: "103", Names: []string{"globus bank", "globus"}},
	{Name: "Guaranty Trust Bank", CBN: "058", Names: []string{"guaranty trust bank", "guaranty trust", "guarantee trust", "gtbank", "gt bank", "gtb", "gtco", "gt", "guaranty"}},
	{Name: "Jaiz Bank", CBN: "301", Names: []string{"jaiz bank", "jaiz"}},
	{Name: "Keystone Bank", CBN: "082", Names: []string{"keystone bank", "keystone"}, Plain: []string{"keystone"}},
	{Name: "Kuda Microfinance Bank", CBN: "50211", Names: []string{"kuda microfinance bank", "kuda bank", "kuda mfb", "kuda"}},
	{Name: "Lotus Bank", CBN: "303", Names: []string{"lotus bank"}},
	{Name: "Moniepoint Microfinance Bank", CBN: "50515", Names: []string{"moniepoint microfinance bank", "moniepoint mfb", "moniepoint", "monie point", "moniepoint bank", "monie"}},
	{Name: "OPay Digital Services Limited", Names: []string{"opay digital services", "opay", "o-pay", "paycom"}},
	{Name: "Optimus Bank", CBN: "107", Names: []string{"optimus bank", "optimus"}},
	{Name: "PalmPay Limited", Names: []string{"palmpay", "palm pay", "palm-pay"}},
	{Name: "Parallex Bank", CBN: "104", Names: []string{"parallex bank", "parallex"}},
	{Name: "Polaris Bank", CBN: "076", Names: []string{"polaris bank", "polaris", "skye bank", "skye"}},
	{Name: "PremiumTrust Bank", CBN: "105", Names: []string{"premiumtrust bank", "premium trust bank", "premiumtrust", "premium trust"}},
	{Name: "Providus Bank", CBN: "101", Names: []string{"providus bank", "providus"}},
	{Name: "Signature Bank", CBN: "106", Names: []string{"signature bank"}},
	{Name: "Stanbic IBTC Bank", CBN: "221", Names: []string{"stanbic ibtc bank", "stanbic ibtc", "stanbic", "ibtc"}},
	{Name: "Standard Chartered Bank", CBN: "068", Names: []string{"standard chartered bank", "standard chartered", "stanchart", "scb"}},
	{Name: "Sterling Bank", CBN: "232", Names: []string{"sterling bank", "sterling", "sterling one"}, Plain: []string{"sterling"}},
	{Name: "SunTrust Bank", CBN: "100", Names: []string{"suntrust bank", "suntrust", "sun trust"}},
	{Name: "Taj Bank", CBN: "302", Names: []string{"taj bank", "tajbank", "taj"}},
	{Name: "Titan Trust Bank", CBN: "102", Names: []string{"titan trust bank", "titan trust", "titan"}},
	{Name: "Union Bank of Nigeria", CBN: "032", Names: []string{"union bank of nigeria", "union bank", "unionbank", "union"}, Plain: []string{"union"}},
	{Name: "United Bank for Africa", CBN: "033", Names: []string{"united bank for africa", "united bank of africa", "uba"}},
	{Name: "Unity Bank", CBN: "215", Names: []string{"unity bank", "unity"}, Plain: []string{"unity"}},
	{Name: "Wema Bank", CBN: "035", Names: []string{"wema bank", "wema", "alat", "alat by wema"}},
	{Name: "Zenith Bank", CBN: "057", Names: []string{"zenith bank", "zenith"}},
	// Microfinance banks, payment service banks and others.
	{Name: "Carbon", Names: []string{"carbon"}, Plain: []string{"carbon"}},
	{Name: "FairMoney Microfinance Bank", Names: []string{"fairmoney", "fair money", "fairmoney mfb"}},
	{Name: "VFD Microfinance Bank", Names: []string{"vfd microfinance bank", "vfd mfb", "vfd", "vbank", "v bank"}},
	{Name: "Rubies Microfinance Bank", Names: []string{"rubies mfb", "rubies bank", "rubies"}},
	{Name: "Sparkle Microfinance Bank", Names: []string{"sparkle mfb", "sparkle bank", "sparkle"}},
	{Name: "Paga", Names: []string{"paga"}},
	{Name: "9 Payment Service Bank", Names: []string{"9psb", "9 psb", "9mobile psb"}},
	{Name: "MoMo Payment Service Bank", Names: []string{"momo psb", "mtn momo", "momo"}},
	{Name: "SmartCash Payment Service Bank", Names: []string{"smartcash psb", "smartcash", "smart cash"}},
	{Name: "Hope Payment Service Bank", Names: []string{"hope psb", "hopepsb"}},
	{Name: "Eyowo", Names: []string{"eyowo"}},
	{Name: "GoMoney", Names: []string{"gomoney", "go money"}},
	{Name: "LAPO Microfinance Bank", Names: []string{"lapo mfb", "lapo"}},
	{Name: "Accion Microfinance Bank", Names: []string{"accion mfb", "accion"}},
	{Name: "Baobab Microfinance Bank", Names: []string{"baobab mfb", "baobab"}},
	{Name: "Renmoney Microfinance Bank", Names: []string{"renmoney mfb", "renmoney"}},
	{Name: "FSDH Merchant Bank", Names: []string{"fsdh merchant bank", "fsdh"}},
	{Name: "Coronation Merchant Bank", Names: []string{"coronation merchant bank", "coronation"}},
	{Name: "Nova Merchant Bank", Names: []string{"nova merchant bank", "nova bank"}},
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
}

// directory is the banks for one reading: Taskiem's own and the provider's.
type directory struct {
	banks  []Bank
	listed []ListedBank // per bank: the provider's entry, when matched
	names  []bankName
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
	d := &directory{banks: slices.Clone(Directory)}
	d.listed = make([]ListedBank, len(d.banks))
	for _, l := range listed {
		if strings.TrimSpace(l.Name) == "" {
			continue
		}
		i := d.find(l.Name)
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
			d.names = append(d.names, bankName{words: w, joined: strings.Join(w, ""), bank: i, plain: slices.Contains(b.Plain, n)})
		}
	}
	// Longest first, so "first bank" is read before "first".
	slices.SortStableFunc(d.names, func(a, b bankName) int { return len(b.words) - len(a.words) })
	return d
}

// find is the bank of the directory a listed name is, by its key or one of
// its names; -1 when none, or two.
func (d *directory) find(name string) int {
	key, all := bankKey(name), strings.Join(strings.Fields(fold(name)), " ")
	found := -1
	for i, b := range d.banks {
		hit := bankKey(b.Name) == key
		for _, n := range b.Names {
			if n == all || key != "" && n == key {
				hit = true
			}
		}
		if hit {
			if found >= 0 && found != i {
				return -1
			}
			found = i
		}
	}
	return found
}

// readBanks finds the banks the words name.
func (a *Analysis) readBanks() {
	d := baseDirectory
	if len(a.opt.Banks) > 0 {
		d = newDirectory(a.opt.Banks)
	}
	toks := a.doc.toks
	for i := 0; i < len(toks); i++ {
		if toks[i].typ != tWord && !(toks[i].typ == tNum && toks[i].text == "9") {
			continue
		}
		if e, n, ok := a.bankAt(d, i); ok {
			// The bank's own trailing words: "Bank", "PLC", "MFB".
			j := i + n
			for j < len(toks) && toks[j].line == toks[i].line && toks[j].typ == tWord && bankTails[toks[j].canon] {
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
	// By a name, longest first.
	for _, bn := range d.names {
		w, ok := words(len(bn.words))
		if !ok || !slices.Equal(w, bn.words) {
			continue
		}
		b := d.banks[bn.bank]
		conf := 0.95
		next := i + len(bn.words)
		followed := next < len(toks) && toks[next].line == toks[i].line && bankTails[toks[next].canon]
		switch {
		case bn.plain && !followed:
			// "access", "union": everyday words too.
			conf = 0.75
		case len(bn.joined) <= 3 && !followed && bn.joined != "gtb" && bn.joined != "uba" && bn.joined != "fbn" && bn.joined != "vfd" && bn.joined != "scb":
			conf = 0.8
		}
		e := Entity{Kind: KindBank, Value: b.Name, Confidence: conf, How: "alias", Code: b.CBN}
		if l := d.listed[bn.bank]; l.Name != "" {
			e.Code, e.Listed = l.Code, l.Name
		}
		return e, len(bn.words), true
	}
	// Misspelt: one token, or two written together ("frist bank").
	for n := 2; n >= 1; n-- {
		w, ok := words(n)
		if !ok {
			continue
		}
		joined := strings.Join(w, "")
		if len(joined) < 5 || !isLetters(joined) || n == 1 && (names[joined] || filler[joined] || notNameWords[joined]) {
			continue
		}
		if b, others, dist := d.closest(joined); b >= 0 || len(others) > 1 {
			if len(others) > 1 {
				return Entity{Kind: KindBank, Confidence: 0.35, How: "fuzzy", Others: others}, n, true
			}
			e := Entity{Kind: KindBank, Value: d.banks[b].Name, Confidence: 0.85 - 0.1*float64(dist), How: "fuzzy", Code: d.banks[b].CBN}
			if l := d.listed[b]; l.Name != "" {
				e.Code, e.Listed = l.Code, l.Name
			}
			return e, n, true
		}
	}
	return Entity{}, 0, false
}

// closest is the bank whose name a misspelt word is closest to: one letter
// off for a word of 5 to 8 letters, two for longer. When two banks are as
// close, others names both and b is -1.
func (d *directory) closest(word string) (b int, others []string, dist int) {
	allowed := 1
	if len(word) >= 9 {
		allowed = 2
	}
	best := allowed + 1
	b = -1
	for _, bn := range d.names {
		if len(bn.joined) < 5 || abs(len(bn.joined)-len(word)) > allowed {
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

// LikelyBanks are the banks of the directory a number's check digit fits.
func LikelyBanks(number string) []string {
	var out []string
	for _, b := range Directory {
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

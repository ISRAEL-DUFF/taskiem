package understanding

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

// The full list: every Nigerian institution a transfer can go to
// (commercial, merchant and non-interest banks, payment service banks,
// microfinance and mortgage banks, finance companies, wallets), from a
// payments provider's bank list, written by tools/banklist into
// data/banks_ng.json. Directory's own entries stand for the codes they
// name; every other bank of the list is added to the directory with the
// short name its full name gives ("Ekondo Microfinance Bank" is
// "Ekondo"), read only beside a word that says it is a bank ("Ekondo
// MFB", "Ekondo Bank") or right beside an account number ("0123456789
// Ekondo"), and never misspelt unless such a word follows. Short names
// that are everyday words or people's names ("Peace", "Light",
// "Standard", "Chibueze") are not read beside an account number alone,
// and with only "Bank" after them are read with less confidence.

//go:embed data/banks_ng.json
var banksNG []byte

// The kinds of bank, as a bank's own name says.
const (
	kindBank         = "bank"
	kindMicrofinance = "microfinance"
	kindMortgage     = "mortgage"
	kindFinance      = "finance"
	kindMerchant     = "merchant"
	kindPSB          = "psb"
	kindOther        = "other"
)

// listWords are the words of a listed name that say what kind of bank it
// is, not which: set aside for its short name.
var listWords = set("microfinance", "mfb", "mf", "finance", "financial", "financials", "bank", "mortgage", "savings", "and", "loans", "loan",
	"merchant", "psb", "payment", "service", "services", "limited", "ltd", "plc", "company", "nigeria", "nig", "of", "the")

// commonCores are short names that are everyday words, places or
// people's names: read only with a word after them that says bank.
var commonCores = set(
	"alert", "ally", "anchorage", "apex", "apple", "arise", "aspire", "assets", "bloc", "bloom", "bold", "boost", "build", "cedar", "chase",
	"cherish", "confidence", "consumer", "county", "covenant", "crescent", "daylight", "destiny", "dew", "dignity", "dot", "emeralds",
	"empire", "enrich", "enterprise", "equator", "evergreen", "excellent", "fame", "fast", "first", "flourish", "focus", "foresight",
	"fortress", "gateway", "glory", "grant", "grooming", "headway", "highland", "indulge", "infinity", "insight", "island", "kaizen",
	"lavender", "lawyers", "legend", "light", "lightway", "links", "mainland", "mainstreet", "maritime", "mega", "memphis", "mercury",
	"midland", "mint", "model", "monarch", "navy", "neptune", "nice", "noun", "novel", "oakland", "octopus", "ours", "peace", "pillar",
	"platinum", "prestige", "prodigy", "projects", "pyramid", "quick", "refuge", "regent", "reliance", "rex", "shield", "simple",
	"sincere", "snow", "source", "spectrum", "springfield", "standard", "stateside", "summit", "sunbeam", "support", "supreme",
	"sycamore", "tangerine", "thrive", "trinity", "trust", "ultimate", "ultraviolet", "vale", "victory", "virtue", "visa", "vista",
	"wallet", "yes", "alternative", "capstone", "brent", "abbey", "charis", "simple", "zain", "boi",
	// people's names
	"chibueze", "chukwunenye", "malachy", "kenechukwu", "oluchukwu", "akuchukwu", "wesley", "esan", "rayyan", "hamada", "levite",
	"michael", "patrick", "rahama", "davodani", "ndiorah", "uzondu", "petra", "stellas", "manny", "molusi",
)

type listedEntry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// listBanks are the banks of the full list Directory does not stand for.
var listBanks = func() []Bank {
	var f struct {
		Banks []listedEntry `json:"banks"`
	}
	if err := json.Unmarshal(banksNG, &f); err != nil {
		panic("understanding: data/banks_ng.json: " + err.Error())
	}
	claimed := map[string]bool{}
	for _, b := range Directory {
		for _, c := range b.Codes {
			claimed[c] = true
		}
	}
	var out []Bank
	for _, l := range f.Banks {
		if claimed[l.Code] {
			continue
		}
		names := listNames(l.Name)
		kind := listKind(l.Name)
		if len(names) == 0 || slices.ContainsFunc(out, func(b Bank) bool { return b.Names[0] == names[0] && b.Kind == kind }) {
			continue // the same name twice ("Kegow", "Kegow (Chamsmobile)"): the first kept
		}
		out = append(out, Bank{Name: l.Name, Codes: []string{l.Code}, Names: names, Kind: kind, Cue: true})
	}
	return out
}()

// BankNames are every bank a transfer can go to, by name, for choosing
// one when no payments provider gives its own list: Directory's banks by
// their names, then every other bank of the full list, the same name
// once, in alphabetical order. They carry no codes: a provider's codes
// are its own, so a bank chosen from here is found by name in the
// provider's list when an account is checked.
func BankNames() []string {
	return bankNames
}

var bankNames = func() []string {
	seen := map[string]bool{}
	var out []string
	for _, b := range slices.Concat(Directory, listBanks) {
		k := strings.ToLower(strings.TrimSpace(b.Name))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, b.Name)
	}
	slices.SortFunc(out, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return out
}()

// listWordsOf are a listed name's words as the reader cuts them ("Al-
// Barakah" is one word, "Bank78" two), folded and with shorthand spelt
// out, with "Micro Finance" one word however it was written.
func listWordsOf(name string) []string {
	var out []string
	for _, t := range tokenise(clean(name)).toks {
		if t.typ == tWord || t.typ == tNum {
			out = append(out, t.canon)
		}
	}
	for i := 0; i+1 < len(out); i++ {
		if out[i] == "micro" && out[i+1] == "finance" {
			out = slices.Replace(out, i, i+2, "microfinance")
		}
	}
	return out
}

// listNames are the short names of a listed bank: its words without
// those that say what kind of bank it is ("Mutual Trust Microfinance
// Bank" is "mutual trust"), and, for a name with a hyphen, the same
// written apart and together ("Al-Barakah": "al barakah", "albarakah").
func listNames(name string) []string {
	if i := strings.Index(name, "("); i > 0 {
		name = name[:i] // "Tanadi MFB (Crust)": what is in brackets is another name
	}
	w := listWordsOf(name)
	var core []string
	for i, x := range w {
		if listWords[x] && (x != "and" || i+1 < len(w) && w[i+1] == "loans") {
			continue
		}
		core = append(core, x)
	}
	if !slices.ContainsFunc(core, isLetters) {
		// "Bank78 Microfinance Bank": its own "Bank" kept.
		core = core[:0]
		for _, x := range w {
			if x == "bank" || !listWords[x] {
				core = append(core, x)
			}
		}
		if len(core) > 0 && core[len(core)-1] == "bank" {
			core = core[:len(core)-1]
		}
	}
	if len(core) == 0 {
		return nil
	}
	out := []string{strings.Join(core, " ")}
	if strings.Contains(out[0], "-") {
		out = append(out, strings.ReplaceAll(out[0], "-", " "), strings.ReplaceAll(out[0], "-", ""))
	}
	return out
}

// listKind is the kind of bank a listed name says it is.
func listKind(name string) string {
	w := listWordsOf(name)
	has := func(s ...string) bool {
		return slices.ContainsFunc(w, func(x string) bool { return slices.Contains(s, x) })
	}
	switch {
	case has("microfinance", "mfb", "mf"):
		return kindMicrofinance
	case has("mortgage", "savings"):
		return kindMortgage
	case has("psb") || strings.Contains(strings.Join(w, " "), "payment service bank"):
		return kindPSB
	case has("merchant"):
		return kindMerchant
	case has("bank"):
		return kindBank
	case has("finance", "financial", "financials"):
		return kindFinance
	}
	return kindOther
}

// cueAt is the kind of bank the word at token j says (after a short
// name): "MFB" says microfinance, strong; "Bank" says only bank, weak.
// strength is 0 when it says none.
func (a *Analysis) cueAt(at, j int) (kind string, strength int) {
	toks := a.doc.toks
	if j >= len(toks) || toks[j].line != toks[at].line || toks[j].typ != tWord {
		return "", 0
	}
	switch toks[j].canon {
	case "mfb", "microfinance", "mf":
		return kindMicrofinance, 2
	case "micro":
		if j+1 < len(toks) && toks[j+1].canon == "finance" {
			return kindMicrofinance, 2
		}
	case "mortgage", "savings":
		return kindMortgage, 2
	case "psb":
		return kindPSB, 2
	case "merchant":
		return kindMerchant, 2
	case "finance", "financial", "financials":
		return kindFinance, 2
	case "bank":
		return kindBank, 1
	}
	return "", 0
}

// listTails are the words after a listed bank's short name that are its
// own ("Ekondo Microfinance Bank Ltd", "Abbey Mortgage Bank", "Akwa
// Savings and Loans").
var listTails = set("bank", "plc", "mfb", "microfinance", "micro", "mf", "finance", "financial", "mortgage", "savings", "loans",
	"limited", "ltd", "nigeria", "psb", "merchant", "company", "services")

// besideAccount reports whether the tokens from i to end (not counting
// end) sit right beside ten digits on their line ("0123456789 Ekondo",
// "Ekondo, 0123456789"), or follow a bank label ("Bank: Ekondo").
func (a *Analysis) besideAccount(i, end int) bool {
	toks := a.doc.toks
	ten := func(k int) bool { return k >= 0 && k < len(toks) && toks[k].typ == tNum && len(toks[k].text) == 10 }
	prev := a.doc.prevWords(i, 2)
	if len(prev) > 0 && ten(prev[0]) {
		return true
	}
	if len(prev) > 0 && toks[prev[0]].canon == "bank" && i > 0 && toks[i-1].typ == tPunct && toks[i-1].text == ":" {
		return true
	}
	for k := end; k < len(toks) && toks[k].line == toks[i].line; k++ {
		if toks[k].typ == tPunct {
			continue
		}
		return ten(k)
	}
	return false
}

package understanding

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// Places and addresses (docs/spec/understanding.md, phase 2). An address
// is read in its parts: the street by its shape (a house number and a
// word that names a street: "No 5 Adeniyi Jones Avenue", "Plot 12B
// Admiralty Way", "off Allen Avenue"), the area, local government and
// state from Nigeria's own list (data/places_ng.json: the 36 states and
// the FCT, their 774 local governments, and the areas and towns people
// write that are none of those by name: Lekki, Wuse 2, Rumuokoro), and
// a landmark by the words before it ("opposite Mr Biggs", "for back of
// the church"). A place the list does not hold is kept as written; one
// misspelt by a letter ("Surelere") is read when only one place is that
// close. Two places of one name ("Surulere" in Lagos and in Oyo) are
// told apart by the state said with them, else the area is read and the
// state left out.

//go:embed data/places_ng.json
var placesNG []byte

// Place is a place of the list.
type Place struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"` // area, city (a state's capital), lga or state
	State string `json:"state,omitempty"`
	LGA   string `json:"lga,omitempty"`
}

// Address is an address read in its parts. Area, LGA and State are the
// list's names; the rest as written.
type Address struct {
	Text     string `json:"text"`
	Street   string `json:"street,omitempty"`
	Area     string `json:"area,omitempty"`
	LGA      string `json:"lga,omitempty"`
	State    string `json:"state,omitempty"`
	Landmark string `json:"landmark,omitempty"`
	// AreaText is the area as written, when Area was read from it (a
	// misspelling, a short form: "V.I." is Victoria Island).
	AreaText string `json:"area_text,omitempty"`
}

// placeName is one name of one place, as words.
type placeName struct {
	words  []string
	joined string
	place  Place
}

var places = func() (out struct {
	names  []placeName
	byWord map[string][]int // first word: indexes into names
}) {
	var f struct {
		States []struct {
			Name, Capital string
			Aliases       []string
		}
		LGAs []struct {
			Name, State string
			Aliases     []string
		}
		Areas []struct {
			Name, State, LGA string
			Aliases          []string
		}
	}
	if err := json.Unmarshal(placesNG, &f); err != nil {
		panic("understanding: data/places_ng.json: " + err.Error())
	}
	add := func(name string, p Place) {
		w := phraseWords(strings.NewReplacer("/", " ", "-", " ", ".", " ").Replace(name))
		if len(w) == 0 {
			return
		}
		out.names = append(out.names, placeName{words: w, joined: strings.Join(w, ""), place: p})
	}
	for _, s := range f.States {
		p := Place{Name: s.Name, Kind: "state", State: s.Name}
		add(s.Name, p)
		add(s.Name+" State", p)
		for _, a := range s.Aliases {
			add(a, p)
		}
	}
	for _, l := range f.LGAs {
		p := Place{Name: l.Name, Kind: "lga", State: l.State, LGA: l.Name}
		add(l.Name, p)
		for _, a := range l.Aliases {
			add(a, p)
		}
	}
	capitals := map[string]string{}
	for _, s := range f.States {
		capitals[s.Name] = strings.ToLower(s.Capital)
	}
	areas := map[string]bool{}
	for _, a := range f.Areas {
		p := Place{Name: a.Name, Kind: "area", State: a.State, LGA: a.LGA}
		if capitals[a.State] == strings.ToLower(a.Name) || strings.EqualFold(a.Name, "Abuja") {
			p.Kind = "city" // the capital, kept with its local government
		}
		add(a.Name, p)
		for _, x := range a.Aliases {
			add(x, p)
		}
		areas[strings.ToLower(a.Name)+"|"+a.State] = true
	}
	lgas := map[string]bool{}
	for _, l := range f.LGAs {
		lgas[strings.ToLower(l.Name)+"|"+l.State] = true
	}
	for _, s := range f.States {
		// A capital is an area of its state (Ibadan, Port Harcourt), when no
		// area or local government of that name says so already (Ikeja is
		// one).
		k := strings.ToLower(s.Capital) + "|" + s.Name
		if s.Capital != "" && !areas[k] && !lgas[k] {
			add(s.Capital, Place{Name: s.Capital, Kind: "city", State: s.Name})
		}
	}
	// Longest first, so "Lekki Phase 1" is read before "Lekki".
	slices.SortStableFunc(out.names, func(a, b placeName) int { return len(b.words) - len(a.words) })
	out.byWord = map[string][]int{}
	for i, n := range out.names {
		out.byWord[n.words[0]] = append(out.byWord[n.words[0]], i)
	}
	return out
}()

// commonPlaces are places' names that are everyday words too: read only
// when written with a capital.
var commonPlaces = set("town", "stadium", "gate", "challenge", "secretariat", "agric", "polo", "fate", "marina", "wharf", "liverpool",
	"chevron", "costain", "otto", "sabo", "ring", "jericho", "maryland", "idu", "ido", "oyi", "isa", "ika", "song", "hong", "mani",
	"kura", "bali", "ibi", "obi", "ede", "ife", "ado", "uda", "shell", "camp", "airport", "market", "central", "area", "phase", "estate",
	"line", "high", "level", "north", "south", "east", "west", "new", "old", "life", "village", "ojo", "egbeda", "surulere", "ikeja",
	"apapa", "mushin", "lagos", "kano", "oyo", "imo", "edo", "delta", "niger", "rivers", "plateau", "benue", "kogi", "abia", "ondo",
	"ogun", "osun", "eko", "lag")

// placeCapsOnly are single words read as a place only when capitalised
// ("delta" is a word; "Delta" the state), unless a word after them says
// state ("lagos state").
func placeCapsOnly(w string) bool {
	return commonPlaces[w] || filler[w] || notNameWords[w] || itemStop[w] || landmarkWord[w]
}

// streetWords end a street's name.
const streetWords = `road|rd|street|str|st|close|cl|avenue|ave|av|crescent|cres|way|lane|ln|drive|dr|estate|est|layout|boulevard|blvd|highway|hwy|expressway|link|path|court|ct|square|sq|junction|jnc|terrace|gardens|quarters|qtrs|bypass|by-pass|extension|ext`

var (
	// streetRe is a street: a house number, then words ending with one that
	// names a street ("No. 5 Adeniyi Jones Avenue", "12B, Admiralty Way").
	streetRe = regexp.MustCompile(`(?i)\b(?:(?:no|number|plot|block|blk|flat|house|shop|suite)\.?\s*)?\d+[a-z]?(?:\s*[/&-]\s*\d+[a-z]?)?\s*,?\s+(?:[a-z0-9'’.\-]+\s+){0,5}?(?:` + streetWords + `)\b\.?`)
	// offRe is a street said by the one it is off ("off Allen Avenue").
	offRe = regexp.MustCompile(`(?i)\boff\s+(?:[a-z0-9'’.\-]+\s+){0,4}?(?:` + streetWords + `)\b\.?`)
	// landmarkRe is a landmark: the words after one that says where.
	landmarkRe = regexp.MustCompile(`(?i)\b(?:directly\s+opposite|opposite|opp\.?|beside|near|close\s+to|adjacent\s+to|adj\.?|facing|in\s+front\s+of|behind|after|before|for\s+back\s+of|near\s+di|beside\s+di|by)\s+([^,;\n]{2,60})`)
)

// dotted are short forms written with dots ("V.I.", "F.C.T").
var dotted = regexp.MustCompile(`\b(?:[A-Za-z]\.){1,3}[A-Za-z]\b\.?`)

// streetNamed says a place is named like a street ("Ring Road").
var streetNamed = regexp.MustCompile(`(?i)\b(?:road|street|avenue|way|close|crescent)$`)

// estateEnd says a street's name ends with an estate's word.
var estateEnd = regexp.MustCompile(`(?i)\b(?:estate|est|layout|gardens|quarters|qtrs)\.?$`)

// landmarkWord are the words that start a landmark.
var landmarkWord = set("opposite", "opp", "beside", "near", "adjacent", "adj", "facing", "behind", "after", "before", "close")

// ReadAddress reads an address in words known to be one (a saved place,
// the words after "deliver to"). ok is false when nothing in them reads
// as a street, a place or a landmark.
func ReadAddress(text string) (Address, bool) {
	// Short forms written with dots, as one word: "V.I." is VI, "G.R.A"
	// GRA, "P.H" PH.
	text = dotted.ReplaceAllStringFunc(strings.TrimSpace(clean(text)), func(m string) string { return strings.ReplaceAll(m, ".", "") })
	ad := Address{Text: strings.Trim(text, " ,.;")}
	if text == "" {
		return ad, false
	}
	var spans, weak [][2]int
	if loc := streetRe.FindStringIndex(text); loc != nil {
		ad.Street = strings.Trim(text[loc[0]:loc[1]], " ,.")
		// An estate, a layout, gardens or quarters are the area too
		// ("Block 7, Gwarinpa Estate"), when no other area is said
		// ("Jakande Estate, Isolo": Isolo).
		if estateEnd.MatchString(ad.Street) {
			weak = append(weak, [2]int{loc[0], loc[1]})
		} else {
			spans = append(spans, [2]int{loc[0], loc[1]})
		}
	} else if loc := offRe.FindStringIndex(text); loc != nil {
		ad.Street = strings.Trim(text[loc[0]:loc[1]], " ,.")
		spans = append(spans, [2]int{loc[0], loc[1]})
	}
	for _, m := range landmarkRe.FindAllStringSubmatchIndex(text, -1) {
		lm := strings.Trim(text[m[0]:m[1]], " ,.")
		// "by 6pm", "after 2": a time, not a landmark.
		rest := strings.TrimSpace(text[m[2]:m[3]])
		if rest == "" || rest[0] >= '0' && rest[0] <= '9' || inside(spans, m[0]) {
			continue
		}
		if ad.Landmark == "" {
			ad.Landmark = lm
			spans = append(spans, [2]int{m[0], m[1]})
		}
	}
	a := Read(text, Options{})
	hits := a.placeHits(spans)
	var strong []placeHit
	for _, h := range hits {
		if !inside(weak, h.start) {
			strong = append(strong, h)
		}
	}
	// The estate's own name only when nothing else says the area: a city
	// or a local government around it says less than it.
	if slices.ContainsFunc(strong, func(h placeHit) bool {
		return slices.ContainsFunc(h.places, func(p Place) bool { return p.Kind == "area" })
	}) {
		hits = strong
	}
	// A place named like a road ("Ring Road, Ibadan", "Okpanam Road,
	// Asaba") is where on the street, when another place is said: the
	// street, and the place said with it the area.
	var roads, rest []placeHit
	for _, h := range hits {
		if slices.ContainsFunc(h.places, func(p Place) bool { return p.Kind == "area" && streetNamed.MatchString(p.Name) }) {
			roads = append(roads, h)
		} else {
			rest = append(rest, h)
		}
	}
	if len(roads) > 0 && slices.ContainsFunc(rest, func(h placeHit) bool {
		return slices.ContainsFunc(h.places, func(p Place) bool { return p.Kind != "state" })
	}) {
		hits = rest
		if ad.Street == "" {
			ad.Street = roads[0].text
		}
	}
	ad.pick(hits)
	return ad, ad.Street != "" || ad.Area != "" || ad.State != "" || ad.Landmark != ""
}

// inside reports whether offset i is within one of the spans.
func inside(spans [][2]int, i int) bool {
	for _, s := range spans {
		if i >= s[0] && i < s[1] {
			return true
		}
	}
	return false
}

// placeHit is a place name read, with the places it can be.
type placeHit struct {
	text   string
	start  int
	places []Place
	fuzzy  bool
}

// placeHits are the places named in the analysis's words, outside the
// spans (a street's own name, "Ikorodu Road", is not the area).
func (a *Analysis) placeHits(spans [][2]int) []placeHit {
	toks := a.doc.toks
	var out []placeHit
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.typ != tWord && t.typ != tNum || inside(spans, t.start) {
			continue
		}
		var hit []Place
		n := 0
		for _, k := range places.byWord[t.canon] {
			pn := places.names[k]
			if n > 0 && len(pn.words) < n {
				break
			}
			if !a.wordsAt(i, pn.words) {
				continue
			}
			if len(pn.words) == 1 && placeCapsOnly(pn.words[0]) && !capitalised(t.text) && !a.stateAfter(i+1) {
				continue
			}
			n = len(pn.words)
			if !slices.Contains(hit, pn.place) {
				hit = append(hit, pn.place)
			}
		}
		if len(hit) > 0 {
			end := toks[i+n-1].end
			out = append(out, placeHit{text: a.Text[t.start:end], start: t.start, places: hit})
			i += n - 1
			continue
		}
		// Misspelt by a letter, one word of six or more that is no
		// everyday word: the one place that close, else nothing.
		if t.typ == tWord && len(t.fold) >= 6 && !placeCapsOnly(t.canon) && !names[t.canon] {
			var near []Place
			for _, pn := range places.names {
				if len(pn.words) == 1 && len(pn.joined) >= 6 && editDistance(t.fold, pn.joined, 1) == 1 && !slices.Contains(near, pn.place) {
					near = append(near, pn.place)
				}
			}
			if len(near) > 0 && samePlaceName(near) {
				out = append(out, placeHit{text: t.text, start: t.start, places: near, fuzzy: true})
			}
		}
	}
	return out
}

// samePlaceName reports whether the places all have one name (one place,
// or one name in several states).
func samePlaceName(ps []Place) bool {
	for _, p := range ps {
		if p.Name != ps[0].Name {
			return false
		}
	}
	return true
}

// wordsAt reports whether the tokens from i are the words w (punctuation
// between them set aside: "Lekki, Phase 1" is not "Lekki Phase 1").
func (a *Analysis) wordsAt(i int, w []string) bool {
	toks := a.doc.toks
	if i+len(w) > len(toks) {
		return false
	}
	for k, x := range w {
		t := toks[i+k]
		if t.typ == tPunct || t.canon != x && t.fold != x {
			return false
		}
	}
	return true
}

// stateAfter reports whether token i says "state".
func (a *Analysis) stateAfter(i int) bool {
	return i < len(a.doc.toks) && a.doc.toks[i].canon == "state"
}

// pick settles the address's area, local government and state from the
// places named: a state said picks between places of one name; the most
// particular place (an area, then a local government) is the area.
func (ad *Address) pick(hits []placeHit) {
	for _, h := range hits {
		for _, p := range h.places {
			if p.Kind == "state" && len(h.places) == 1 {
				ad.State = p.Name
			}
		}
	}
	// An area named like a street ("Ring Road") is less particular than
	// another area said with it ("Ring Road, Ibadan").
	rankOf := func(p Place) int {
		switch {
		case p.Kind == "area" && streetNamed.MatchString(p.Name):
			return 1
		case p.Kind == "area":
			return 0
		case p.Kind == "city":
			return 2
		case p.Kind == "lga":
			return 3
		}
		return 4
	}
	areaRank := 4
	for _, h := range hits {
		ps := h.places
		if ad.State != "" {
			var in []Place
			for _, p := range ps {
				if p.State == ad.State {
					in = append(in, p)
				}
			}
			if len(in) > 0 {
				ps = in
			}
		}
		// The most particular kind among them.
		best := 4
		for _, p := range ps {
			best = min(best, rankOf(p))
		}
		var top []Place
		for _, p := range ps {
			if rankOf(p) == best && p.Kind != "state" {
				top = append(top, p)
			}
		}
		if len(top) == 0 || best >= areaRank {
			continue
		}
		areaRank = best
		ad.Area, ad.LGA = top[0].Name, top[0].LGA
		if h.fuzzy || !strings.EqualFold(strings.Join(strings.Fields(h.text), " "), top[0].Name) {
			ad.AreaText = h.text
		}
		states := map[string]bool{}
		for _, p := range top {
			states[p.State] = true
		}
		if len(states) == 1 {
			ad.State = top[0].State
		} else if ad.State == "" {
			// One name in several states, none said: the area as read, no
			// state, no local government.
			ad.LGA = ""
		}
		if top[0].Kind == "lga" {
			ad.LGA = top[0].Name
		}
	}
}

// addressCues are the words before an address in a message.
var addressCues = []string{"deliver to", "deliver am to", "delivery to", "delivery address", "address is", "address:", "my address", "send it to",
	"bring it to", "drop it at", "drop am for", "located at", "i'm at", "i am at", "i live at", "i live in", "come to", "pick up at", "location:",
	"location is", "addr:"}

// AddressIn is the address a message gives: after a word that says one
// ("deliver to …", "Address: …"), or a line that reads as one (a house
// number and a street). ok is false when it gives none.
func (a *Analysis) AddressIn() (Address, bool) {
	if rest := a.Rest(addressCues...); rest != "" {
		return ReadAddress(rest)
	}
	for _, line := range strings.Split(a.Text, "\n") {
		if streetRe.MatchString(line) {
			return ReadAddress(line)
		}
	}
	return Address{}, false
}

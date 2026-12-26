package understanding

import (
	"cmp"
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
	// byLen are the one-word names of six letters or more, by length:
	// indexes into names, for a word misspelt by a letter.
	byLen map[int][]int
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
		// Written with its hyphen or slash, the name is one word as the
		// readers cut it ("D-Line", "Obio/Akpor").
		if g := phraseWords(strings.ReplaceAll(name, ".", " ")); !slices.Equal(g, w) {
			out.names = append(out.names, placeName{words: g, joined: strings.Join(g, ""), place: p})
		}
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
	out.byWord, out.byLen = map[string][]int{}, map[int][]int{}
	for i, n := range out.names {
		out.byWord[n.words[0]] = append(out.byWord[n.words[0]], i)
		if len(n.words) == 1 && len(n.joined) >= 6 {
			out.byLen[len(n.joined)] = append(out.byLen[len(n.joined)], i)
		}
	}
	return out
}()

// everydayPlaces are places' names that are everyday words too: read only
// when written with a capital ("delta" is a word; "Delta" the state),
// unless a word after them says state ("lagos state").
var everydayPlaces = set("town", "stadium", "gate", "challenge", "secretariat", "agric", "polo", "fate", "marina", "wharf", "liverpool",
	"chevron", "costain", "otto", "sabo", "ring", "jericho", "maryland", "idu", "ido", "oyi", "isa", "ika", "song", "hong", "mani",
	"kura", "bali", "ibi", "obi", "ede", "ife", "ado", "uda", "shell", "camp", "airport", "market", "central", "area", "phase", "estate",
	"line", "high", "level", "north", "south", "east", "west", "new", "old", "life", "village", "delta", "niger", "rivers", "plateau",
	"eko", "lag", "ph")

// lowerPlaces are places' names written in lower case in messages that
// are no address ("kano" in a sentence): read in lower case only in an
// address (a street read with them, or words after "deliver to").
var lowerPlaces = set("ojo", "egbeda", "surulere", "ikeja", "apapa", "mushin", "lagos", "kano", "oyo", "imo", "edo", "benue", "kogi",
	"abia", "ondo", "ogun", "osun")

// placeCapsOnly are single words read as a place only when capitalised,
// in an address or not (addressed: lowerPlaces are read in lower case).
func placeCapsOnly(w string, addressed bool) bool {
	return everydayPlaces[w] || !addressed && lowerPlaces[w] || filler[w] || notNameWords[w] || itemStop[w] || landmarkWord[w]
}

// notPlaces are everyday words a letter from a place's name ("Future" is
// not Fufure, "ankara" not Kankara): never read as that place.
var notPlaces = set("future", "futures", "machine", "machines", "contain", "contains", "bursary", "challenges", "ankara", "shinkafa",
	"kitchen", "station", "stations", "garden", "gardens", "office", "offices", "estates", "markets", "plazas", "centre", "center", //nolint:misspell // as people write it
	"church", "school", "schools", "street", "streets", "avenue", "highway", "junction", "roundabout", "behind", "beside", "opposite",
	"delivery", "deliver", "address", "location", "landmark", "tomorrow", "morning", "evening", "afternoon", "please", "thanks")

// streetWords end a street's name.
const streetWords = `road|rd|street|str|st|close|cl|avenue|ave|av|crescent|cres|way|lane|ln|drive|dr|estate|est|layout|boulevard|blvd|highway|hwy|expressway|link|path|court|ct|square|sq|junction|jnc|terrace|gardens|quarters|qtrs|bypass|by-pass|extension|ext`

// roadWords after a place's name make it a road's ("Ikorodu Road"): the
// street, not the area.
var roadWords = set("road", "rd", "street", "str", "st", "avenue", "ave", "crescent", "cres", "way", "lane", "ln", "drive", "expressway",
	"highway", "hwy", "bypass", "close", "boulevard", "blvd")

var (
	// streetRe is a street: a house number, then words ending with one that
	// names a street ("No. 5 Adeniyi Jones Avenue", "12B, Admiralty Way").
	streetRe = regexp.MustCompile(`(?i)\b(?:(?:no|number|plot|block|blk|flat|house|shop|suite)\.?\s*)?\d+[a-z]?(?:\s*[/&-]\s*\d+[a-z]?)?\s*,?\s+(?:[a-z0-9'’.\-]+\s+){0,5}?(?:` + streetWords + `)\b\.?`)
	// offRe is a street said by the one it is off ("off Allen Avenue").
	offRe = regexp.MustCompile(`(?i)\boff\s+(?:[a-z0-9'’.\-]+\s+){0,4}?(?:` + streetWords + `)\b\.?`)
	// unitRe is a flat, block, plot, house or shop by its number, when no
	// street is said ("Flat 4, Block B", "Plot 123 Cadastral Zone").
	unitRe = regexp.MustCompile(`(?i)\b(?:plot|block|blk|flat|house|shop|suite|apartment|apt)\.?\s*(?:no\.?\s*)?(?:\d+[a-z]?|(?-i:[A-Z]))\b(?:\s*,?\s*(?:plot|block|blk|flat|house|shop|suite|apartment|apt)\.?\s*(?:no\.?\s*)?(?:\d+[a-z]?|(?-i:[A-Z]))\b)*`)
	// numberedEstate is an estate named by a number ("1004 Estate"): its
	// number is no house's.
	numberedEstate = regexp.MustCompile(`(?i)^\d+[a-z]?\s+(?:estate|est|layout|gardens|quarters|qtrs)\.?$`)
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

// timeWords after "before", "after" or "by" say when, not where ("before
// Friday", "after work").
var timeWords = set("today", "tomorrow", "tonight", "noon", "midday", "midnight", "morning", "afternoon", "evening", "night", "weekend",
	"christmas", "easter", "sallah", "then", "now", "lunch", "lunchtime", "work", "close", "closing", "next", "this", "end", "monthend",
	"month", "week")

// whenWord reports whether a word says when ("Friday", "Dec", "tonight").
func whenWord(w string) bool {
	w = strings.ToLower(strings.Trim(w, ".,"))
	_, day := weekdays[w]
	_, month := months[w]
	return day || month || timeWords[w]
}

// ReadAddress reads an address in words known to be one (a saved place,
// the words after "deliver to"). ok is false when nothing in them reads
// as a street, a place or a landmark.
func ReadAddress(text string) (Address, bool) { return readAddress(text, false) }

// ReadAddressCued is ReadAddress for words that followed one saying an
// address ("deliver to ikeja"), or were kept as one (an order's address):
// places' names written in lower case are read too.
func ReadAddressCued(text string) (Address, bool) { return readAddress(text, true) }

// City reports whether a place's name (the list's) is a city: a state's
// capital, or Abuja. state is the state it is in, lga its own local
// government (or ""), and stateNamed whether the state goes by the
// city's name too (Kano, Enugu; Abuja for the FCT).
func City(name string) (state, lga string, stateNamed, ok bool) {
	w := phraseWords(name)
	if len(w) == 0 {
		return "", "", false, false
	}
	joined := strings.Join(w, "")
	for _, k := range places.byWord[w[0]] {
		pn := places.names[k]
		if pn.joined == joined && pn.place.Kind == "city" && strings.EqualFold(pn.place.Name, name) {
			state, lga, ok = pn.place.State, pn.place.LGA, true
			break
		}
	}
	if !ok {
		return "", "", false, false
	}
	for _, k := range places.byWord[w[0]] {
		pn := places.names[k]
		if pn.joined == joined && pn.place.Kind == "state" && pn.place.Name == state {
			stateNamed = true
		}
	}
	return state, lga, stateNamed, true
}

// readAddress is ReadAddress; cued, the words followed one that says an
// address ("deliver to"), so places' names are read in lower case too.
func readAddress(text string, cued bool) (Address, bool) {
	// Short forms written with dots, as one word: "V.I." is VI, "G.R.A"
	// GRA, "P.H" PH.
	text = dotted.ReplaceAllStringFunc(strings.TrimSpace(clean(text)), func(m string) string { return strings.ReplaceAll(m, ".", "") })
	ad := Address{Text: strings.Trim(text, " ,.;")}
	if text == "" {
		return ad, false
	}
	var spans, weak [][2]int
	unit := [2]int{-1, -1} // a flat or a plot alone, as the street
	if loc := findStreet(text); loc != nil {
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
	} else if loc := unitRe.FindStringIndex(text); loc != nil {
		ad.Street = strings.Trim(text[loc[0]:loc[1]], " ,.")
		spans = append(spans, [2]int{loc[0], loc[1]})
		unit = [2]int{loc[0], loc[1]}
	}
	for _, m := range landmarkRe.FindAllStringSubmatchIndex(text, -1) {
		lm := strings.Trim(text[m[0]:m[1]], " ,.")
		// "by 6pm", "after 2", "before Friday": a time, not a landmark.
		rest := strings.Fields(text[m[2]:m[3]])
		if len(rest) == 0 || rest[0][0] >= '0' && rest[0][0] <= '9' || whenWord(rest[0]) || inside(spans, m[0]) {
			continue
		}
		if ad.Landmark == "" {
			ad.Landmark = lm
			spans = append(spans, [2]int{m[0], m[1]})
		}
	}
	d := tokenise(text)
	a := &Analysis{Text: d.text, doc: d}
	hits := a.placeHits(spans, cued || ad.Street != "")
	if unit[0] >= 0 {
		// A plot's own name after its number, in capitals, up to a comma
		// or a place ("Plot 123 Cadastral Zone, Wuse 2"); after one comma
		// straight after the number too ("Plot 456, Cadastral Zone A07,
		// Wuse").
		end, comma := unit[1], false
		for _, t := range d.toks {
			if t.start < unit[1] {
				continue
			}
			if t.text == "," && end == unit[1] && !comma {
				comma = true
				continue
			}
			if t.typ == tPunct || inside(spans, t.start) || t.typ == tWord && !capitalised(t.text) ||
				slices.ContainsFunc(hits, func(h placeHit) bool { return h.start == t.start }) {
				break
			}
			end = t.end
		}
		ad.Street = strings.Trim(text[unit[0]:end], " ,.")
	}
	// A place's name before "Road" ("Ikorodu Road") is the road's: the
	// street, not the area.
	var kept []placeHit
	for _, h := range hits {
		if h.road > 0 {
			if ad.Street == "" {
				// The road's whole name: words in capitals before the
				// place's ("Old Lagos Road").
				start := h.start
				for k := slices.IndexFunc(d.toks, func(t token) bool { return t.start == h.start }); k > 0; k-- {
					p := d.toks[k-1]
					if p.typ != tWord || !capitalised(p.text) || p.line != d.toks[k].line || h.start-p.start > 40 ||
						itemStop[p.canon] || landmarkWord[p.canon] || actionWords[p.canon] ||
						slices.ContainsFunc(hits, func(o placeHit) bool { return o.start == p.start }) {
						break
					}
					start = p.start
				}
				ad.Street = text[start:h.road]
			}
			continue
		}
		kept = append(kept, h)
	}
	hits = kept
	// A place misspelt is read only when no place written right says the
	// area (a state's name, "Abuja", says the state), and in the state
	// said ("Future Plaza, Lekki" is in Lekki, not Fufure).
	said, implied := statesOf(hits)
	kept = nil
	for _, h := range hits {
		if h.fuzzy {
			if slices.ContainsFunc(hits, func(x placeHit) bool {
				return !x.fuzzy && !hasState(x.places)
			}) {
				continue
			}
			if st := cmp.Or(said, implied); st != "" && !slices.ContainsFunc(h.places, func(p Place) bool { return p.State == st }) {
				continue
			}
		}
		kept = append(kept, h)
	}
	hits = kept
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
	ad.areaOfStreet()
	return ad, ad.Street != "" || ad.Area != "" || ad.State != "" || ad.Landmark != ""
}

// streetNameEnds are a street's number and the words before it, and the
// street's word after its name: what is left is the name ("Trans Amadi").
var streetNameEnds = regexp.MustCompile(`(?i)^(?:(?:no|number|plot|block|blk|flat|house|shop|suite)\.?\s*)?\d+[a-z]?\s*,?\s*|\s+(?:` + streetWords + `)\.?$`)

// areaOfStreet reads the area from the street's name when it is an
// area's of the list ("10 Trans Amadi Road" is in Trans Amadi): when no
// area is said, or only the city that area is in. Never a town's name
// with local governments of its own ("Aba Road" runs in Port Harcourt),
// a local government's or a city's.
func (ad *Address) areaOfStreet() {
	if ad.Street == "" || ad.Area != "" && !isCityOf(ad.Area, ad.State) {
		return
	}
	name := strings.TrimSpace(streetNameEnds.ReplaceAllString(ad.Street, ""))
	w := phraseWords(name)
	if len(w) == 0 || name == ad.Street {
		return
	}
	joined := strings.Join(w, "")
	var found []Place
	for _, k := range places.byWord[w[0]] {
		pn := places.names[k]
		if pn.joined != joined {
			continue
		}
		if pn.place.Kind != "area" || lgaNamedFor(pn.place.Name) {
			return
		}
		if !slices.Contains(found, pn.place) {
			found = append(found, pn.place)
		}
	}
	if len(found) != 1 || ad.State != "" && found[0].State != ad.State {
		return
	}
	if ad.Area != "" {
		// Only the city it is in, by the city's own local government.
		_, lga, _, _ := City(ad.Area)
		if lga == "" || lga != found[0].LGA {
			return
		}
	}
	ad.Area, ad.LGA, ad.State, ad.AreaText = found[0].Name, found[0].LGA, found[0].State, ""
}

// isCityOf reports whether an area read is a city, in the state.
func isCityOf(area, state string) bool {
	st, _, _, ok := City(area)
	return ok && st == state
}

// lgaNamedFor reports whether a local government is named for a town
// ("Aba North" for Aba).
func lgaNamedFor(town string) bool {
	w := phraseWords(town)
	if len(w) == 0 {
		return false
	}
	for _, k := range places.byWord[w[0]] {
		pn := places.names[k]
		if pn.place.Kind == "lga" && len(pn.words) > len(w) && slices.Equal(pn.words[:len(w)], w) {
			return true
		}
	}
	return false
}

// findStreet is where the first street is written: a house number and a
// street's word, the number no estate's own name ("1004 Estate").
func findStreet(text string) []int {
	for _, loc := range streetRe.FindAllStringIndex(text, -1) {
		if numberedEstate.MatchString(strings.Trim(text[loc[0]:loc[1]], " ,.")) {
			continue
		}
		// The whole name: an estate's word after the first street word
		// ("Lekki Gardens Estate"), and a plot, block or flat before the
		// number ("Block 4 Flat 2, Abesan Estate").
		for {
			m := moreStreet.FindStringIndex(text[loc[1]:])
			if m == nil {
				break
			}
			loc[1] += m[1]
		}
		for _, u := range unitRe.FindAllStringIndex(text[:loc[0]], -1) {
			if strings.Trim(text[u[1]:loc[0]], " ,") == "" {
				loc[0] = u[0]
			}
		}
		return loc
	}
	return nil
}

// moreStreet is an estate's word straight after a street's.
var moreStreet = regexp.MustCompile(`(?i)^\s+(?:estate|est|layout|extension|ext)\b\.?`)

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
	road   int // where "Road" after it ends: the place names a road
}

// placeHits are the places named in the analysis's words, outside the
// spans (a street's own name, "Ikorodu Road", is not the area).
// addressed: the words are an address (a street read, or a word said
// before them), so places' names are read in lower case too.
func (a *Analysis) placeHits(spans [][2]int, addressed bool) []placeHit {
	toks := a.doc.toks
	lower := strings.ToLower(a.Text) == a.Text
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
			if len(pn.words) == 1 && placeCapsOnly(pn.words[0], addressed) && !capitalised(t.text) && !a.stateAfter(i+1) {
				continue
			}
			n = len(pn.words)
			if !slices.Contains(hit, pn.place) {
				hit = append(hit, pn.place)
			}
		}
		if len(hit) > 0 {
			h := placeHit{text: a.Text[t.start:toks[i+n-1].end], start: t.start, places: hit}
			if j := i + n; j < len(toks) && toks[j].typ == tWord && roadWords[toks[j].canon] && toks[j].line == t.line &&
				(toks[j].canon != "close" || j+1 >= len(toks) || toks[j+1].canon != "to") &&
				!slices.ContainsFunc(hit, func(p Place) bool { return streetNamed.MatchString(p.Name) }) {
				h.road = toks[j].end
			}
			out = append(out, h)
			i += n - 1
			continue
		}
		// Misspelt by a letter, one word of six or more that is no
		// everyday word, written as a place's name is (with a capital, or
		// after a comma in an address all in lower case): the one place
		// that close, else nothing.
		if t.typ == tWord && len(t.fold) >= 6 && !placeCapsOnly(t.canon, false) && !names[t.canon] && !notPlaces[t.canon] &&
			(capitalised(t.text) || lower && i > 0 && toks[i-1].text == ",") {
			var near []Place
			for l := len(t.fold) - 1; l <= len(t.fold)+1; l++ {
				for _, k := range places.byLen[l] {
					pn := places.names[k]
					if editDistance(t.fold, pn.joined, 1) == 1 && !slices.Contains(near, pn.place) {
						near = append(near, pn.place)
					}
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

// hasState reports whether one of the places is a state.
func hasState(ps []Place) bool {
	return slices.ContainsFunc(ps, func(p Place) bool { return p.Kind == "state" })
}

// statesOf are the states the places say: said, the last named that is a
// state ("Tudun Wada, Kano": Kano, though Kano is its capital's name too);
// implied, the one state of the places that are in only one ("Sabon
// Gari, Zaria": Zaria is in Kaduna), when they agree.
func statesOf(hits []placeHit) (said, implied string) {
	seen := map[string]bool{}
	for _, h := range hits {
		if h.fuzzy {
			continue
		}
		if hasState(h.places) {
			for _, p := range h.places {
				if p.Kind == "state" {
					said = p.Name
				}
			}
			continue
		}
		st := map[string]bool{}
		for _, p := range h.places {
			st[p.State] = true
		}
		if len(st) == 1 {
			seen[h.places[0].State] = true
		}
	}
	if len(seen) == 1 {
		for s := range seen {
			implied = s
		}
	}
	return said, implied
}

// pick settles the address's area, local government and state from the
// places named: a state said, or the one the other places are in, picks
// between places of one name; the most particular place (an area, then a
// local government) is the area.
func (ad *Address) pick(hits []placeHit) {
	said, implied := statesOf(hits)
	ad.State = said
	in := cmp.Or(said, implied)
	// Places of one state each that say different states ("Gate, Ojo":
	// Gate is in Ibadan, Ojo in Lagos): the state of the bigger place, or
	// of the one said last (an address goes from the house out), and the
	// places in no other state set aside.
	anchored := false
	if in == "" {
		in = anchorState(hits)
		anchored = in != ""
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
	for x, h := range hits {
		ps := h.places
		// The state's name said with other places is the state ("Ikeja,
		// Lagos"; "Tudun Wada, Kano": not Kano the city).
		if slices.Contains(ps, Place{Name: said, Kind: "state", State: said}) && slices.ContainsFunc(hits, func(o placeHit) bool {
			return o.start != hits[x].start && slices.ContainsFunc(o.places, func(p Place) bool { return p.Kind != "state" })
		}) {
			continue
		}
		states := map[string]bool{}
		for _, p := range ps {
			states[p.State] = true
		}
		if in != "" {
			var them []Place
			for _, p := range ps {
				if p.State == in {
					them = append(them, p)
				}
			}
			if len(them) > 0 {
				ps = them
			} else if anchored {
				continue
			}
		} else if len(states) > 1 {
			// One name in several states, none said: a state's capital
			// before another state's area ("Dutse" is Jigawa's).
			var cities []Place
			for _, p := range ps {
				if p.Kind == "city" {
					cities = append(cities, p)
				}
			}
			if len(cities) > 0 {
				ps = cities
			}
		}
		// One name in several states, none said and no city: the area as
		// read, no state and no local government ("Tudun Wada" is in
		// Kaduna and Kano).
		ambiguous := in == "" && len(states) > 1 && !slices.ContainsFunc(ps, func(p Place) bool { return p.Kind == "city" })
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
		ad.Area, ad.LGA, ad.AreaText = top[0].Name, top[0].LGA, ""
		if h.fuzzy || !strings.EqualFold(strings.Join(strings.Fields(h.text), " "), top[0].Name) {
			ad.AreaText = h.text
		}
		clear(states)
		for _, p := range top {
			states[p.State] = true
		}
		if ambiguous {
			ad.LGA = ""
			continue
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

// anchorState is the state the places say when each is in one state and
// they say different ones: the state of the biggest kind of place among
// them (a local government or a city before an area), the last said of
// those; or "" when they agree or none is in one state.
func anchorState(hits []placeHit) string {
	size := func(p Place) int {
		switch p.Kind {
		case "area":
			return 0
		case "state":
			return 2
		}
		return 1
	}
	seen := map[string]bool{}
	state, best := "", -1
	for _, h := range hits {
		if h.fuzzy || len(h.places) == 0 {
			continue
		}
		st, big := h.places[0].State, 0
		one := true
		for _, p := range h.places {
			one = one && p.State == st
			big = max(big, size(p))
		}
		if !one {
			continue
		}
		seen[st] = true
		if big >= best {
			state, best = st, big
		}
	}
	if len(seen) < 2 {
		return ""
	}
	return state
}

// addressCues are the words before an address in a message.
var addressCues = []string{"deliver to", "deliver am to", "deliver am for", "deliver it to", "delivered to", "deliver them to",
	"delivery to", "delivery address", "address is", "address:", "my address", "my address is", "send it to", "send am to", "send them to",
	"bring it to", "bring am to", "drop it at", "drop it off at", "drop am for", "located at", "i'm at", "i am at", "i live at",
	"i live in", "come to", "pick up at", "location:", "location is", "addr:"}

// looseStreetWords end a street only after a word that says an address:
// in other words they are everyday ("by the way", "20 square metres").
var looseStreetWords = regexp.MustCompile(`(?i)\b(?:way|square|sq|link|court|ct|path)\.?$`)

// AddressIn is the address a message gives: after a word that says one
// ("deliver to …", "Address: …"), or a street in a line with a place the
// list holds ("12 Allen Avenue, Ikeja"), its words alone (not the
// order's before it). ok is false when it gives none.
func (a *Analysis) AddressIn() (Address, bool) {
	// The words after the cue; when they are no address ("deliver to me.
	// 5 Allen Avenue, Ikeja"), the street the message gives.
	if rest := strings.TrimLeft(a.Rest(addressCues...), " -–—:,;"); rest != "" {
		if ad, ok := readAddress(addressEnd(rest), true); ok {
			return ad, true
		}
	}
	for _, line := range strings.Split(a.Text, "\n") {
		for _, loc := range streetRe.FindAllStringIndex(line, -1) {
			// "Way", "Square", "Court" are everyday words too: a street's
			// only in capitals, with a place after it ("15 Admiralty Way
			// Lekki"; "by the way" is none).
			if m := looseStreetWords.FindString(line[loc[0]:loc[1]]); m != "" && !capitalised(m) {
				continue
			}
			// "my shop. 15 Admiralty Way": the sentence before is not the
			// street's.
			if d := strings.IndexAny(line[loc[0]:loc[1]], "0123456789"); d > 0 && strings.Contains(line[loc[0]:loc[0]+d], ". ") {
				loc[0] += d
			}
			// The house number nearest the street's word: "2 cartons, 7
			// Awolowo Road" is at 7.
			nums := numberRe.FindAllStringIndex(line[loc[0]:loc[1]], -1)
			for k := len(nums) - 1; k > 0; k-- {
				n := nums[k]
				if m := streetRe.FindStringIndex(line[loc[0]+n[0]:]); m != nil && m[0] == 0 && loc[0]+n[0]+m[1] == loc[1] {
					loc[0] += n[0]
					break
				}
			}
			ad, ok := ReadAddress(addressEnd(line[loc[0]:]))
			if ok && (ad.Area != "" || ad.State != "") {
				return ad, true
			}
		}
	}
	return Address{}, false
}

// politeWords end an address's words ("Ikeja please").
var politeWords = set("please", "pls", "plz", "pleasee", "thanks", "thank", "thx", "kindly", "asap", "urgently")

// dayWords say a day ("Lekki tomorrow").
var dayWords = set("today", "tomorrow", "tmrw", "tmr", "tomorow", "tommorow", "tonight", "monday", "tuesday", "wednesday", "thursday", //nolint:misspell // as people write it
	"friday", "saturday", "sunday")

// whenCues before a day or a time say when ("by 6pm", "on Friday").
var whenCues = set("by", "on", "before", "after", "latest", "around", "at")

// orderWords before how many of a thing are the order's, not the
// address's ("Ikeja, need 2 bags").
var orderWords = set("need", "i", "want", "and", "also", "plus", "with", "abeg", "pls", "please", "get", "buy", "send", "me", "like", "add",
	"+", "&", ",", ";", "-")

// addressEnd cuts an address's words where what follows says no place:
// a day or a time ("tomorrow", "by 6pm", "on 12th December"), how many of
// a thing ("need 2 bags", "3 packs"), or "please".
func addressEnd(text string) string {
	toks := tokenise(text).toks
	cut := -1
	for i := 1; i < len(toks) && cut < 0; i++ {
		t := toks[i]
		switch {
		case politeWords[t.canon] || dayWords[t.canon]:
			cut = i
		case (t.canon == "this" || t.canon == "next") && i+1 < len(toks) && whenWord(toks[i+1].text):
			cut = i
		case whenCues[t.canon] && i+1 < len(toks) && (timeAt(toks, i+1) || t.canon != "at" && dayOrMonth(toks[i+1])):
			cut = i
		case t.typ == tNum && timeAt(toks, i):
			cut = i
			if whenCues[toks[i-1].canon] {
				cut = i - 1
			}
		case t.typ == tNum && i+1 < len(toks) && itemUnit(toks[i+1].canon) != "" && !houseWords[toks[i-1].canon]:
			cut = i
			for cut > 1 && orderWords[toks[cut-1].canon] {
				cut--
			}
		}
	}
	if cut <= 0 {
		return text
	}
	return strings.Trim(text[:toks[cut].start], " ,;:-–")
}

// dayOrMonth reports whether a word names a day or a month, or says when.
func dayOrMonth(t token) bool {
	_, m := months[t.canon]
	return dayWords[t.canon] || m || whenWord(t.text) && !landmarkWord[t.canon]
}

// timeAt reports whether the tokens from i are a time ("6pm", "6:30",
// "6 pm") or a day of a month ("12th December", "12 Dec").
func timeAt(toks []token, i int) bool {
	if i >= len(toks) || toks[i].typ != tNum {
		return false
	}
	if i+1 < len(toks) {
		n := toks[i+1]
		if n.canon == "am" || n.canon == "pm" || n.text == ":" && n.glued || n.canon == "oclock" {
			return true
		}
	}
	j := i + 1
	if j < len(toks) && toks[j].glued && ordinalEnds[toks[j].canon] {
		j++
	}
	if j >= len(toks) {
		return false
	}
	_, m := months[toks[j].canon]
	// "5 May Street" is a street's name.
	return m && (j+1 >= len(toks) || !roadWords[toks[j+1].canon])
}

// numberRe is where a house number may start.
var numberRe = regexp.MustCompile(`(?i)\b(?:no\.?\s*|plot\s+)?\d`)

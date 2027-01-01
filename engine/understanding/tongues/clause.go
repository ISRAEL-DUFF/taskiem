package tongues

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// clause is one thing said, in parts.
type clause struct {
	l    *list
	ps   []*part
	ends string // its words, for the question mark
	// goods: what is counted may be a word not known (a sale's own thing).
	goods bool
	// unknown is the one word let by though it is not known (whole).
	unknown string
}

func (c *clause) has(tags ...string) bool { return c.find(tags...) >= 0 }

func (c *clause) find(tags ...string) int {
	return slices.IndexFunc(c.ps, func(p *part) bool { return slices.Contains(tags, p.tag) })
}

// use marks every part with these tags as understood.
func (c *clause) use(tags ...string) {
	for _, p := range c.ps {
		if slices.Contains(tags, p.tag) {
			p.used = true
		}
	}
}

// own reports whether the words are the language's own: one of its verbs,
// or a word that asks.
func (c *clause) own() bool {
	return c.has(verbs...) || c.has("how_much", "how_many", "price", "not_paid") || c.has("asks") && c.has("sales", "debt", "thing", "unit") ||
		c.has("transfer") && c.has("debt") ||
		c.has("not", "will", "if", "nearly") && c.has("does", "unit", "thing", "n", "debt", "money", "credit")
}

// whole reports whether every part was understood. One word not known, in
// a sentence whose others are, is let by and kept in unknown, to be said
// with what is shown: whoever said it says whether it changes anything.
func (c *clause) whole() bool {
	c.unknown = ""
	for i, p := range c.ps {
		if p.used {
			continue
		}
		if p.tag == "x" && (i > 0 && c.ps[i-1].used && strings.EqualFold(c.ps[i-1].text, p.text) ||
			i+1 < len(c.ps) && c.ps[i+1].used && strings.EqualFold(c.ps[i+1].text, p.text)) {
			continue // a name said double: "moi moi"
		}
		if p.tag != "x" || p.en == "day" || c.unknown != "" || len(c.ps) < 5 {
			return false
		}
		c.unknown = p.text
	}
	return true
}

// paysLater turns "she will pay on Friday", after goods taken or sold on
// credit, into "not paid yet": the goods did go.
func (c *clause) paysLater() {
	at := c.find("took", "sold", "bought", "owes_me")
	if at < 0 || c.has("not", "if", "nearly") {
		return
	}
	for i := at + 1; i < len(c.ps); i++ {
		p := c.ps[i]
		if p.tag != "will" {
			continue
		}
		pays := payWords.MatchString(c.l.fold(p.text))
		if n := i + 1; !pays && n < len(c.ps) && payWords.MatchString(c.l.fold(c.ps[n].text)) && (c.ps[n].tag == "paid" || c.ps[n].tag == "does") {
			pays = true
			c.ps[n].tag, c.ps[n].used = "filler", true
		}
		if !pays {
			return
		}
		p.tag = "not_paid"
		for _, q := range c.ps[at+1:] {
			// "He said not until Friday, or tomorrow."
			if slices.Contains([]string{"will", "day", "said"}, q.tag) {
				q.tag, q.used = "filler", true
			}
		}
	}
}

// payWords are "pay" in each language, folded.
var payWords = regexp.MustCompile(`^(?:maa )?san$|biya|akwu`)

// read is Taskiem's command for the clause; ok is false when some of it is
// not known. A command of nothing ("", Ask) is no command: talk.
func (c *clause) read() (say string, kind Kind, ok bool) {
	for i, p := range c.ps {
		// "he" said right after a name or a thing may be the "not" it is
		// spelt like without its tone mark ("Bisi o san").
		if p.tag == "he" && (i == 0 || c.ps[i-1].stop || !slices.Contains([]string{"x", "thing", "unit", "someone", "n"}, c.ps[i-1].tag)) {
			p.tag = "filler"
		}
		switch {
		// "Half a bag" is no bag; half of the rent is money spent.
		case p.tag == "half" && (c.tagAt(i+1, "unit") || c.tagAt(i+1, "thing") && !c.has("spent", "i_paid")):
			p.tag = "other"
		case p.tag == "half":
			p.tag = "x"
		// "Ya mayar da" pays back money, and gives back what was sold.
		case p.tag == "paid" && c.has("sold", "took") && strings.Contains(c.l.fold(p.text), "mayar"):
			p.tag = "back"
		// "Mo fi 5,000 ránṣẹ́ sí Bisi": sent to someone, not to the speaker.
		case p.tag == "sent_me" && c.tagAt(i+1, "to") && c.tagAt(i+2, "x", "someone") && !c.has("fees"):
			p.tag = "other"
		}
		// Someone called Sunday, who comes first or after "from".
		if p.tag == "day" && len(strings.Fields(p.text)) == 1 && (i == 0 || c.tagAt(i-1, "from", "to")) {
			p.tag, p.en = "x", "day"
		}
		// A child's father or mother pays its fees; anyone else called
		// "Iya Bose" is that.
		if p.tag == "parent" {
			if p.tag = "x"; c.has("fees") {
				p.tag = "filler"
			}
		}
	}
	if c.has("hello") {
		if !slices.ContainsFunc(c.ps, func(p *part) bool {
			return !slices.Contains([]string{"hello", "filler", "x", "today", "someone", "asks", "and"}, p.tag)
		}) {
			return "", Talk, true
		}
		c.use("hello")
	}
	c.use("filler")
	if !c.own() {
		return "", Ask, true
	}
	if c.has("undo") {
		c.use("undo", "sales", "money", "debt")
		return "undo that", Undo, c.whole()
	}
	mark := strings.HasSuffix(c.ends, "?") || c.has("asks")
	if c.has("how_much", "how_many", "price", "who_owes_me", "whom_i_owe") || c.has("who") && c.has("owes_me", "debt", "not_paid", "i_owe") || mark {
		if say, ok := c.asks(); ok {
			return say, Ask, true
		}
		if !mark || c.has("how_much", "how_many", "price", "who") {
			return "", Unsure, false
		}
		return "", NotDone, true // whether it was done, never that it was
	}
	if c.has("i_owe") || c.borrowed() {
		return "", Mine, true
	}
	c.paysLater()
	if at := c.find("took", "bought", "sold", "owes_me"); at >= 0 && c.has("not_paid", "credit") {
		for _, p := range c.ps[at+1:] {
			if p.tag == "day" || p.tag == "said" { // when, or what they say of, paying
				p.tag, p.used = "filler", true
			}
		}
	}
	// A debt is something taken and "not paid": every other no is one.
	debt := c.has("not_paid") && c.has("took", "bought", "owes_me", "sold", "i_got") && c.has("n")
	if c.has("not", "will", "if", "nearly") || c.has("not_paid") && !debt {
		return "", NotDone, true
	}
	say = c.record()
	return say, Record, say != "" && c.whole()
}

// borrowed reports "Mo yá 5,000 lọ́wọ́ Bisi": what the speaker lent, said
// to be from someone, is what the speaker borrowed. ("Mo yá Bisi lówó" is
// lent: "money", spelt as "from" is without its marks, and no name after.)
func (c *clause) borrowed() bool {
	i, from := c.find("owes_me"), c.find("from")
	return i >= 0 && lentWords.MatchString(c.l.fold(c.ps[i].text)) && from > i && !c.ps[from].stop && c.tagAt(from+1, "x")
}

// lentWords are "I lent", in the languages where "I borrowed" is the same
// verb, folded.
var lentWords = regexp.MustCompile(`^(?:mo ya|a ya|gbaziri m)$`)

// names are the words not known, each run of them that stands together.
func (c *clause) names() [][]*part {
	var out [][]*part
	open := false
	for _, p := range c.ps {
		if p.tag != "x" || p.used {
			open = false
			continue
		}
		if open {
			out[len(out)-1] = append(out[len(out)-1], p)
		} else {
			out = append(out, []*part{p})
		}
		open = !p.stop
	}
	return out
}

func take(ps []*part) string {
	var w []string
	for _, p := range ps {
		p.used = true
		w = append(w, p.text)
	}
	return strings.Join(w, " ")
}

func title(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// person is the one person named, taken; "" for none, or more than one. A
// name said twice is one.
func (c *clause) person() string {
	n := c.names()
	if len(n) == 0 || len(n[0]) > 3 {
		return ""
	}
	name := title(take(n[0]))
	for _, m := range n[1:] {
		if len(m) > 3 || !strings.EqualFold(take(m), name) {
			return ""
		}
	}
	return name
}

// after is what stands right after one of the tags, and is not known: a
// person.
func (c *clause) after(tag string) string {
	for i, p := range c.ps {
		if p.tag != tag || i+1 >= len(c.ps) || p.stop {
			continue
		}
		var run []*part
		for _, q := range c.ps[i+1:] {
			if q.tag != "x" || q.used {
				break
			}
			run = append(run, q)
			if q.stop {
				break
			}
		}
		if len(run) > 0 && len(run) <= 3 {
			p.used = true
			return title(take(run))
		}
		if c.ps[i+1].tag == "someone" {
			p.used, c.ps[i+1].used = true, true
			return ""
		}
	}
	return ""
}

// item is one thing and how many, and its own price where each was given
// one.
type item struct {
	unit, thing string
	n, price    int64
}

func (it item) say() string {
	var w []string
	if it.n > 0 {
		w = append(w, strconv.FormatInt(it.n, 10))
	}
	if it.unit != "" {
		u := it.unit
		if it.n > 1 && u != "mudu" {
			u += "s"
		}
		w = append(w, u)
		if it.thing != "" {
			w = append(w, "of")
		}
	}
	if it.thing != "" {
		w = append(w, it.thing)
	}
	if it.price > 0 {
		w = append(w, "for", figures(it.price))
	}
	return strings.Join(w, " ")
}

func (c *clause) tagAt(i int, tags ...string) bool {
	return i >= 0 && i < len(c.ps) && slices.Contains(tags, c.ps[i].tag)
}

// count reports whether number i says how many, not how much.
func (c *clause) count(i int) bool {
	p := c.ps[i]
	if p.money || p.n >= 1000 || p.n == 0 || c.tagAt(i-1, "naira", "money") && !c.ps[i-1].stop || c.tagAt(i+1, "naira", "money") && !p.stop {
		return false
	}
	if c.tagAt(i-1, "unit", "thing") && !c.ps[i-1].stop || c.tagAt(i+1, "unit", "thing") && !p.stop {
		return true
	}
	return c.goods && (p.n < 50 || c.tagAt(i-1, "x") && !c.ps[i-1].stop || c.tagAt(i+1, "x") && !p.stop)
}

// counts reports whether how many was said of anything.
func (c *clause) counts() bool {
	for i, p := range c.ps {
		if p.tag == "n" && c.count(i) {
			return true
		}
	}
	return false
}

// items are the things said, each with how many. A word not known is a
// thing's name only in a record of goods, next to a unit or a number.
func (c *clause) items() []item {
	var out []item
	cur := item{}
	var held []*part
	done := func() {
		if cur.unit != "" || cur.thing != "" {
			for _, p := range held {
				p.used = true
			}
			out = append(out, cur)
		}
		cur, held = item{}, nil
	}
	for i, p := range c.ps {
		if p.used {
			if p.tag != "filler" {
				done()
			} else if p.stop {
				done()
			}
			continue
		}
		switch {
		case p.tag == "unit":
			if cur.unit != "" || cur.thing != "" && cur.n > 0 {
				done()
			}
			cur.unit = p.en
		case p.tag == "thing":
			if cur.thing != "" {
				done()
			}
			cur.thing = p.en
		case p.tag == "x" && c.goods && cur.thing == "" && (cur.unit != "" || cur.n > 0 || !p.stop && c.tagAt(i+1, "n") && c.count(i+1) && !c.tagAt(i+2, "unit", "thing")):
			cur.thing = p.text
		case p.tag == "n" && c.count(i):
			if cur.n > 0 {
				done()
			}
			cur.n = p.n
		default:
			done()
			if p.tag == "and" && i > 0 && c.tagAt(i+1, "unit", "thing", "n", "x") {
				p.used = true
			}
			continue
		}
		held = append(held, p)
		if p.stop {
			done()
		}
	}
	done()
	return out
}

func sayItems(items []item) string {
	var s []string
	for _, it := range items {
		s = append(s, it.say())
	}
	return strings.Join(s, " and ")
}

// sum is one amount said, and where.
type sum struct {
	at int
	n  int64
}

// amounts are the sums of money said, in order, taken. each: one was said
// to be for each, or said twice over ("dubu tara tara").
func (c *clause) amounts() (out []sum, each bool) {
	for i, p := range c.ps {
		if p.tag != "n" || p.used {
			continue
		}
		// "nine nine thousand", "dubu tara tara": the one number, twice.
		if i+1 < len(c.ps) && c.ps[i+1].tag == "n" && !p.stop && (p.n == c.ps[i+1].n || p.n*1000 == c.ps[i+1].n || c.ps[i+1].n*1000 == p.n) && max(p.n, c.ps[i+1].n) >= 100 {
			out = append(out, sum{i, max(p.n, c.ps[i+1].n)})
			p.used, c.ps[i+1].used, each = true, true, true
			continue
		}
		if c.count(i) {
			continue
		}
		// "dari uku uku": its last word, twice.
		if q := i + 1; q < len(c.ps) && c.ps[q].tag == "n" && !p.stop && c.ps[q].n > 0 && c.ps[q].n < 100 && (c.ps[q].n*100 == p.n || c.ps[q].n*1000 == p.n) {
			c.ps[q].used, each = true, true
		}
		p.used = true
		if c.tagAt(i-1, "for", "to", "from") {
			c.ps[i-1].used = true
		}
		// What is left to pay is no payment.
		if c.tagAt(i-1, "left") && len(out) > 0 {
			continue
		}
		out = append(out, sum{i, p.n})
	}
	if len(out) > 0 {
		c.use("naira", "money")
	}
	each = each || c.has("each")
	c.use("each", "in_all")
	return out, each
}

// one is the only amount said; 0 for none, or two that differ.
func (c *clause) one() int64 {
	a, each := c.amounts()
	if len(a) == 0 || each {
		return 0
	}
	for _, x := range a[1:] {
		if x.n != a[0].n {
			return 0
		}
	}
	return a[0].n
}

// how is how it was paid, as a word after the rest.
func (c *clause) how() string {
	out := ""
	for _, h := range []string{"cash", "transfer", "pos"} {
		if c.has(h) {
			if out != "" {
				return "" // two ways: left for them to say
			}
			c.use(h)
			if h == "pos" {
				h = "POS"
			}
			out = " " + h
		}
	}
	return out
}

func figures(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// may are the verbs that may be said with another and still be the one
// thing it says: a sale, and how it was paid.
var may = []struct {
	verb string
	with []string
}{
	{"sold", []string{"paid", "sent_me", "i_got", "took"}},
	{"spent", []string{"i_bought", "i_paid", "bought", "paid"}},
	{"spoilt", []string{"bought"}},
	{"counted", []string{"left"}},
	{"bought", []string{"paid", "sent_me", "i_got"}},
	{"took", []string{"paid", "sent_me"}},
	{"paid", []string{"sent_me", "i_got", "owes_me", "left"}},
	{"sent_me", []string{"i_got", "owes_me", "left"}},
	{"i_got", []string{"owes_me", "took", "left"}},
	{"owes_me", []string{"took", "restocked"}},
	{"i_bought", []string{"i_paid"}},
	{"i_paid", nil},
	{"got", []string{"restocked", "took"}},
	{"restocked", nil},
	{"left", nil},
}

// verb is the one thing said to have been done; "" for none, or for two.
func (c *clause) verb() string {
	if !c.has(verbs...) && c.has("transfer") && c.has("debt") {
		return "paid" // "Bisi transfer 4,000 fún gbèsè rẹ̀"
	}
	for _, m := range may {
		if !c.has(m.verb) {
			continue
		}
		if slices.ContainsFunc(c.ps, func(p *part) bool {
			return slices.Contains(verbs, p.tag) && p.tag != m.verb && !slices.Contains(m.with, p.tag)
		}) {
			continue
		}
		c.use(verbs...)
		return m.verb
	}
	return ""
}

// record is what happened, as a command; "" when it lacks what a record
// needs, or says two things.
func (c *clause) record() string {
	day := ""
	if c.has("yesterday") {
		day = "yesterday "
	}
	c.use("today", "yesterday")
	defer c.use("and")
	credit := c.has("credit", "not_paid")
	verb := c.verb()
	if slices.Contains([]string{"paid", "sent_me", "i_got", "owes_me"}, verb) {
		c.use("back")
	}
	if verb == "i_paid" || verb == "spent" {
		c.use("this_week", "this_month") // what it paid for
	}
	c.use("not_paid")
	switch verb {
	case "sold", "bought":
		credit = credit || c.has("debt")
		if verb == "bought" && credit && !c.counts() {
			return c.owes()
		}
		return c.sale(day, verb, credit)
	case "took":
		// Taken and not paid for: a sale on credit when it says how many,
		// else a debt.
		// Taken and paid for is sold.
		if c.has("paid", "sent_me", "cash", "transfer", "pos") && !credit && !c.has("debt", "left") && c.counts() {
			return c.sale(day, "bought", false)
		}
		if !credit && !c.has("debt") || c.has("paid", "sent_me") {
			return ""
		}
		if c.counts() {
			return c.sale(day, "bought", true)
		}
		return c.owes()
	case "owes_me":
		return c.owes()
	case "spent", "i_bought", "i_paid":
		return c.spent(day, verb)
	case "paid", "sent_me", "i_got":
		return c.paid(day, verb)
	case "got", "restocked":
		c.goods = true
		from := c.after("from")
		return c.stockIn(from)
	case "spoilt", "left", "counted":
		c.goods = true
		it, ok := c.oneThing()
		c.use("for", "from")
		if !ok || it.n == 0 || it.thing == "" || c.has("naira", "money") {
			return ""
		}
		if verb == "spoilt" {
			return it.say() + " spoilt"
		}
		return "counted " + it.say()
	}
	return ""
}

// oneThing is the one thing said, named in one place and counted in
// another or not ("I counted the garri, 85 mudu are left").
func (c *clause) oneThing() (item, bool) {
	out, ok := oneOf(c.items())
	if !ok {
		return item{}, false
	}
	// "ninety-five are left": how many, and of what said before.
	for i, p := range c.ps {
		if p.tag == "n" && !p.used && out.n == 0 && !p.money && p.n < 10_000 && i > 0 {
			out.n, p.used = p.n, true
		}
	}
	return out, out.unit != "" || out.thing != ""
}

// oneOf is items as the one they are when each says a part of it.
func oneOf(items []item) (item, bool) {
	var out item
	for i, it := range items {
		if i > 0 && (out.unit != "" && it.unit != "" && it.unit != out.unit || out.thing != "" && it.thing != "" && it.thing != out.thing || out.n > 0 && it.n > 0) {
			return item{}, false
		}
		if out.unit == "" {
			out.unit = it.unit
		}
		if out.thing == "" {
			out.thing = it.thing
		}
		out.n = max(out.n, it.n)
	}
	return out, true
}

func (c *clause) sale(day, verb string, credit bool) string {
	c.goods = true
	who := ""
	if verb == "bought" {
		// "Bisi ra …": the one who bought stands first. With no one named
		// it may be the speaker who bought.
		n := c.names()
		first := len(n) > 0 && len(n[0]) <= 3 && n[0][0] == c.first()
		switch {
		case first:
			who = title(take(n[0]))
		case !c.has("someone"):
			return ""
		}
	}
	c.use("someone")
	sums, each := c.amounts()
	c.use("credit", "debt", "money", "sales")
	if who == "" {
		who = c.after("to")
	}
	items := c.items()
	// "one mudu is 800": the price of one, not another thing sold.
	if len(items) > 1 {
		for i := len(items) - 1; i > 0; i-- {
			if items[i].thing == "" && items[i].n <= 1 && items[i].unit == items[0].unit && len(sums) > 0 {
				items, each = slices.Delete(items, i, i+1), true
			}
		}
	}
	if len(items) == 0 || items[0].n == 0 {
		return ""
	}
	// A buyer not said to be one ("fún", "wa") only by a capital letter.
	if n := c.names(); who == "" && len(n) > 0 && strings.ToLower(n[0][0].text) != n[0][0].text {
		who = c.person()
	}
	price := ""
	switch {
	case len(sums) == 0:
	case len(sums) == 1 && each && len(items) == 1:
		price = " at " + figures(sums[0].n) + " each"
	case len(sums) == 1 && !each:
		price = " for " + figures(sums[0].n)
	case len(sums) == 2 && len(items) == 1 && sums[0].n*items[0].n == sums[1].n:
		price = " for " + figures(sums[1].n) // each, then in all
	case len(sums) == 2 && sums[0].n == sums[1].n && !each:
		price = " for " + figures(sums[0].n)
	case len(sums) == 2 && len(items) == 2 && !each:
		items[0].price, items[1].price = sums[0].n, sums[1].n
	default:
		return ""
	}
	how := c.how()
	say := day + "sold " + sayItems(items) + price
	switch {
	case credit && how != "":
		return ""
	case credit && who != "":
		say += " credit to " + who
	case credit:
		say += " on credit"
	case who != "":
		say += " to " + who
	}
	c.use("to", "for", "from")
	return say + how
}

// spent is money that went out, on what.
func (c *clause) spent(day, verb string) string {
	from := c.after("from")
	c.goods = verb == "i_bought"
	n := c.one()
	how := c.how()
	if n == 0 {
		return ""
	}
	c.use("spending", "money", "for", "to")
	if verb == "i_bought" {
		if i := c.find("n"); i >= 0 && !c.ps[i].used || from != "" {
			items := c.items()
			if len(items) == 0 {
				return ""
			}
			say := day + "bought " + sayItems(items) + " for " + figures(n)
			if from != "" {
				say += " from " + from
			}
			return say + how
		}
	}
	// What it was for, in the order said: what is known in English, and at
	// most one run of words that are not.
	if u := c.names(); len(u) > 1 || len(u) == 1 && len(u[0]) > 3 {
		return ""
	}
	var what []string
	for i, p := range c.ps {
		switch {
		case p.used:
		case p.tag == "thing" || p.tag == "unit":
			if p.used = true; !slices.Contains(what, p.en) {
				what = append(what, p.en)
			}
		case p.tag == "fees":
			p.used = true
			what = append(what, "school fees")
		case p.tag == "x":
			p.used = true
			what = append(what, p.text)
		case p.tag == "and" && len(what) > 0 && i+1 < len(c.ps):
			p.used = true
			what = append(what, "and")
		}
	}
	for len(what) > 0 && what[len(what)-1] == "and" {
		what = what[:len(what)-1]
	}
	if from != "" {
		what = append(what, "from", from)
	}
	if len(what) == 0 {
		return ""
	}
	return day + "spent " + figures(n) + " on " + strings.Join(what, " ") + how
}

// paid is money that came from someone.
func (c *clause) paid(day, verb string) string {
	who := c.after("from")
	if !c.has("fees", "debt", "owes_me") {
		c.goods = c.has("unit")
		if c.counts() {
			c.goods = true
			return c.stockIn(who)
		}
		c.goods = false
	}
	n := c.one()
	fees := c.has("fees")
	c.use("fees", "money", "debt", "credit", "to", "for", "in_all", "from")
	how := c.how()
	if who == "" {
		who = c.person()
	}
	if who == "" || n == 0 {
		return ""
	}
	say := day + who + " paid " + figures(n)
	if fees {
		say += " school fees"
	}
	return say + how
}

// owes is what someone owes the business.
func (c *clause) owes() string {
	n := c.one()
	who := c.after("to")
	c.use("debt", "credit", "money", "restocked")
	what := ""
	if items := c.items(); len(items) > 0 {
		what = " for " + sayItems(items)
	}
	if who == "" {
		who = c.person()
	}
	c.use("for", "to", "from")
	if who == "" || n == 0 {
		return ""
	}
	return who + " owes " + figures(n) + what
}

func (c *clause) stockIn(from string) string {
	items := c.items()
	if len(items) > 1 {
		if it, ok := oneOf(items); ok && it.thing != "" {
			items = []item{it}
		}
	}
	c.use("to", "for", "from")
	if len(items) == 0 || slices.ContainsFunc(items, func(it item) bool { return it.n == 0 || it.thing == "" }) {
		return ""
	}
	if from == "" {
		from = c.person()
	}
	say := "received " + sayItems(items)
	if from != "" {
		say += " from " + from
	}
	return say
}

// first is the first part that says something.
func (c *clause) first() *part {
	for _, p := range c.ps {
		if p.tag != "filler" && p.tag != "today" && p.tag != "yesterday" {
			return p
		}
	}
	return nil
}

// asks is a question as a command; ok is false when it is not one known.
func (c *clause) asks() (string, bool) {
	when := ""
	for _, w := range []struct{ tag, say string }{{"today", " today"}, {"yesterday", " yesterday"}, {"this_week", " this week"}, {"this_month", " this month"}} {
		if c.has(w.tag) {
			if when != "" {
				return "", false
			}
			when = w.say
		}
	}
	for _, p := range c.ps {
		// "one carton is how much": of one.
		if p.tag == "n" && p.n == 1 && !p.money {
			p.used = true
		} else if p.tag == "n" {
			return "", false
		}
	}
	if c.has("not", "will", "if", "nearly") || c.has("not_paid") && !c.has("who") {
		return "", false
	}
	c.use("today", "yesterday", "this_week", "this_month", "how_much", "how_many", "asks", "money", "naira", "in_all", "price", "who")
	thing := func() (item, bool) {
		it, ok := c.oneThing()
		it.n = 0
		return it, ok && it.thing != ""
	}
	say := ""
	switch {
	case c.has("whom_i_owe", "i_owe"):
		c.use("whom_i_owe", "i_owe", "debt")
		say = "what do i owe"
		if who := c.person(); who != "" {
			say += " " + who
		}
	case c.has("who_owes_me"), c.has("who") && c.has("owes_me", "debt", "not_paid"):
		c.use("who_owes_me", "owes_me", "debt", "not_paid", "to")
		say = "who owes me?"
	case c.has("owes_me", "debt") && !c.has("sold", "i_bought", "spent", "sales"):
		c.use("owes_me", "debt", "to", "from")
		if who := c.person(); who != "" {
			say = "how much does " + who + " owe me?"
		}
	case c.has("money_in"):
		c.use("money_in", "sales")
		say = "how much money came in" + when + "?"
	case c.has("spent", "i_bought", "i_paid", "spending"):
		c.use("spent", "i_bought", "i_paid", "spending", "for")
		say = "how much did i spend" + when + "?"
	case c.has("price"):
		if it, ok := thing(); ok {
			say = "how much is " + it.thing + "?"
		}
	case c.has("left"):
		c.use("left")
		if it, ok := thing(); ok {
			say = "how many " + it.many() + " are left?"
		}
	case c.has("sold", "sales", "i_got"):
		c.use("sold", "sales", "i_got")
		say = "how much did i sell" + when + "?"
		if it, ok := thing(); ok {
			say = "how many " + it.many() + " did i sell" + when + "?"
		}
	case c.has("how_much") && c.has("thing"):
		if it, ok := thing(); ok {
			say = "how much is " + it.thing + "?"
		}
	case c.has("how_many") && c.has("thing"):
		if it, ok := thing(); ok {
			say = "how many " + it.many() + " are left?"
		}
	}
	c.use("for", "to", "from")
	return say, say != "" && c.whole()
}

// many is a thing as "how many" asks of it.
func (it item) many() string {
	if it.unit == "" {
		return it.thing
	}
	it.n = 2
	return strings.TrimPrefix(it.say(), "2 ")
}

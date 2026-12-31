package api

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Nothing is recorded at once from words not all followed (voice.md §52).
// A record's sentence is read by its shape, and a word beside the shape
// can turn it round: "sold 2 bags for 90,000, *balance* 50,000", "Bisi
// paid *her landlord*". So before a Yes is said for the person, each word
// heard is looked for in the record it came to: a figure that is one of
// its figures, a name it holds, or one of the plain words such a sentence
// is made of. One that is none of them is shown, and the record waits.

// voiceDraft is what the chat is about to record.
type voiceDraft struct {
	// does is the action it truly is, whatever the words were read as.
	does string
	// kobo and counts are the figures it holds.
	kobo, counts []int64
	// names are its words: the things, who, what for.
	names []string
	// free are words taken as they were said (what money was spent on).
	free string
	sale *saleChat
}

// voiceDraftOf is the record c waits for a Yes to; false when it is none
// of the kinds told apart here.
func voiceDraftOf(c *chat) (voiceDraft, bool) {
	var d voiceDraft
	switch {
	case c.data.Debt != nil:
		x := c.data.Debt
		switch x.Op {
		case "owes":
			d.does = "owe.add"
		case "paid":
			d.does = "owe.paid"
		default:
			return d, false
		}
		d.kobo, d.names = []int64{x.AmountKobo}, []string{x.Name, x.How, x.Channel, x.DueOn, x.DueTime}
		d.free = x.Description
	case c.data.Money != nil:
		x := c.data.Money
		switch x.Kind {
		case "expense":
			d.does = "money.spent"
		case "cash":
			d.does = "money.cash"
		default:
			return d, false
		}
		d.kobo, d.names, d.free = []int64{x.AmountKobo}, []string{x.Vendor, x.Label}, strings.Join([]string{x.Description, x.Words, x.Note}, " ")
		if x.Kind == "cash" && strings.Contains(strings.ToLower(d.free), "sale: ") {
			d.does = "sales.sell" // a shop that keeps no stock: the money of it
		}
	case c.data.Shop != nil && c.data.Shop.StockChat != nil:
		x := c.data.Shop.StockChat
		d.names = []string{c.data.Shop.Name}
		switch {
		case x.Sale != nil:
			d.does, d.sale = "sales.sell", x.Sale
			d.names = append(d.names, x.Sale.Customer)
			d.names = append(d.names, x.Sale.Converted...)
			if x.Sale.AmountKobo != nil {
				d.kobo = append(d.kobo, *x.Sale.AmountKobo)
				if len(x.Sale.Lines) == 1 && x.Sale.Lines[0].Quantity > 0 {
					d.kobo = append(d.kobo, *x.Sale.AmountKobo/x.Sale.Lines[0].Quantity)
				}
			}
			if x.Sale.PaidKobo > 0 {
				d.kobo = append(d.kobo, x.Sale.PaidKobo)
			}
			for _, l := range x.Sale.Lines {
				d.names, d.counts = append(d.names, l.Item, l.Unit), append(d.counts, l.Quantity)
				d.kobo = append(d.kobo, l.LineKobo, l.PriceKobo)
			}
			for _, x := range x.Sale.Converted {
				for _, n := range voiceBareFigure.FindAllString(x, -1) {
					if k, err := strconv.ParseInt(strings.ReplaceAll(n, ",", ""), 10, 64); err == nil {
						d.counts = append(d.counts, k)
					}
				}
			}
		case x.Purchase != nil && x.Purchase.Amount > 0:
			d.does, d.kobo, d.names = "buying.pay", []int64{x.Purchase.Amount}, append(d.names, x.Purchase.Name)
		case x.Purchase != nil && x.Purchase.Quantity > 0:
			d.does, d.counts = "buying.got", []int64{x.Purchase.Quantity}
		case x.Count != nil:
			d.does, d.free = "stock.count", x.Count.Reason
			for _, l := range x.Count.Lines {
				d.names, d.counts = append(d.names, l.Item, l.Unit), append(d.counts, l.Counted)
			}
		case x.Change != 0:
			d.does, d.counts, d.free = "stock.adjust", []int64{max(x.Change, -x.Change)}, x.Note
			d.names = append(d.names, x.Unit, x.Shown)
		case x.Quantity > 0:
			d.does, d.counts = "stock.add", []int64{x.Quantity}
			d.names = append(d.names, x.Unit, x.Shown)
			if x.CostKobo != nil {
				d.kobo = append(d.kobo, *x.CostKobo, *x.CostKobo*x.Quantity)
			}
			if x.Purchase != nil {
				d.names = append(d.names, x.Purchase.Name)
			}
		default:
			return d, false
		}
	default:
		return d, false
	}
	return d, true
}

func voiceWordSet(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(s) {
		out[w] = true
	}
	return out
}

var (
	// voicePlain are words that change nothing of a record.
	voicePlain = voiceWordSet(`a an the of and for at to in on by with from i we i've we've our my me us it that this it's is was were be been has have had do did
		just only also already finally even now today tonight then so please pls abeg biko kindly jare o oh ooo sha sef nau na dey don ma sir oga madam boss okay ok yes hello hi hey well um uh er like
		record recorded note write put enter book add down taskiem help can could you want
		morning afternoon evening good this time naira money cash transfer pos card bank account via through each per apiece one all total altogether together everything here there
		shop store customer customers thanks thank`)
	// voicePlainOf are those of each record's own.
	voicePlainOf = map[string]map[string]bool{
		"sales.sell": voiceWordSet(`sold sell sale sales bought buy took take takes collected paid pay pays he she they e dem who man woman lady guy somebody someone people person
			credit goods stock items item pieces price amount worth got made make came come came went more another some about exactly`),
		"money.spent": voiceWordSet(`spent spend spending paid pay bought buy use used gave give expense expenses cost costs took take worth out went amount bill them him her electrician sent send settled`),
		"money.cash":  voiceWordSet(`put took take taken remove removed withdrew comot carry carried cash out in inside into till drawer box deposit deposited banked moved safe added dropped drop back up own pocket shop change`),
		"owe.add": voiceWordSet(`owes owe owing owed still debt balance he she they e him her lent loaned borrowed gave give as worth goods credit friend customer amount is dey take took collected what's what wetin
			that's uncle aunty now`),
		"owe.paid": voiceWordSet(`paid pay pays paying settled settle cleared clear sent send gave give brought bring dropped drop finished finish transferred he she they e him her his their debt debts balance
			invoice bill part half owes owe owed owing what whole full back off some`),
		"stock.adjust": voiceWordSet(`spoil spoilt spoiled damage damaged expire expired miss missing stole stolen steal lost lose broke broken break rat rats rain water fire they dem ate eat chop used use wasted waste threw throw away
			gave give got wet soaked burnt rotten bad leaked finish finished adjust remove removed reduce less off minus out dash dashed free sale not someone somebody thief thieves are because goats goat weevils insects ants children`),
		"stock.count": voiceWordSet(`count counted counting have has got get remain remains remaining left are still there shelf stock finish finished exhausted ran run no more none nothing completely sold total currently exactly but`),
		"stock.add": voiceWordSet(`add added received receive came come arrived arrive landed land bought buy supplied supply delivered deliver brought bring got get collected restock restocked new stock goods supplier
			distributor market company they he she dem more another`),
		"buying.pay": voiceWordSet(`paid pay settled gave give sent send supplier debt balance bill invoice goods delivery them him her`),
	}
	voiceWholeWord = regexp.MustCompile(`₦?\d[\d,]*(?:\.\d+)?\s?(?:[km]\b)?|[\p{L}\p{M}]+(?:['’-][\p{L}\p{M}]+)*`)
	// voiceBuyerAt is a cash sale's buyer, which the sale does not keep.
	voiceBuyerAt = regexp.MustCompile(`\b(?i:to)\s+((?:(?i:one|a|the|my|some)\s+)?[\p{L}][\p{L}'’-]*(?:\s+[\p{Lu}][\p{L}'’-]*){0,2})`)
	voiceSomeone = regexp.MustCompile(`(?i)\b(?:customer|man|woman|lady)\b`)
	// voiceSoldBy is who did it, before the verb.
	voiceSoldBy = regexp.MustCompile(`(?:^|[.,;]\s*|\b(?:that|and|so)\s+)([\p{Lu}][\p{L}'’-]*)(?:\s+[\p{Lu}][\p{L}'’-]*)?\s+(?i:(?:has|have|don|just|also)\s+)*(?i:sold|sell|spent|spend|bought|counted|received|paid)\b`)
	// voiceTurned are a record's own words in an order that turns it
	// round.
	voiceTurned = map[string]*regexp.Regexp{
		"sales.sell": regexp.MustCompile(`(?i)\bsold\s+(?:it\s+)?(?:to\s+)?(?:me|us)\b|\b(?:i|we)\s+(?:was|were)\s+(?:just\s+)?sold\b|\b(?:he|she|they|dem)\s+(?:(?:have|has|just|don)\s+)*sold\b|` +
			`\bsell\s+for\b|\bto\s+(?:me|us)\b|\b(?:have|has|had)\s+to\s+sell\b`),
		"money.spent":  regexp.MustCompile(`(?i)\b(?:he|she|they|dem|e|customers?)\s+(?:(?:have|has|just|don)\s+)*(?:spent|spend|paid|pay|bought|buy)\b|\bpaid\s+(?:me|us)\b|\bgave\s+(?:me|us)\b`),
		"stock.adjust": regexp.MustCompile(`(?i)\b(?:used|use)\s+to\b`),
		"stock.count":  regexp.MustCompile(`(?i)\b(?:used\s+to|have\s+to|had)\s`),
		"owe.add":      regexp.MustCompile(`(?i)\b(?:i|we)\s+(?:(?:still|dey|am|are|also)\s+)*(?:owe|owing)\b`),
		"owe.paid":     regexp.MustCompile(`(?i)\b(?:i|we)\s+(?:(?:have|just|don|also)\s+)*(?:paid|pay|sent|gave|settled|cleared)\b`),
	}
	// voiceLabelBad is what no label of spending holds: another deed,
	// another figure, or the first taken back.
	voiceLabelBad = regexp.MustCompile(`(?i)(?:^|[\s(])(?:\d[\d,.]*k?|sold|received|collected|owes?|spent|sorry|not|no|never|instead|mean|rather|ago|minus|if|but|maybe|claims?|says?|said|told|he|she|they|remember|before|about\s+to|'s)(?:$|[\s,.);])|^'s\b`)
	// voiceNoItem are words that begin or make up no thing's name.
	voiceNoItem = regexp.MustCompile(`(?i)^(?:last|too|to|for|the|hundred|thousand|million|half|dozen|collected|paid|received|got|went|came|sold|owing|balance|remaining|another|more|some|cash|transfer)\b|\b(?:balance|remaining|owing|collected|paid|sorry)\b`)
	// voiceHabit is what the business sells, not what it sold.
	voiceHabit = regexp.MustCompile(`(?i)\b(?:i|we)\s+(?:dey\s+|do\s+)?sell\b`)
	// voiceOne says one of a thing.
	voiceOne = regexp.MustCompile(`(?i)(?:^|\s)(?:1|a|an|one|the|that|this)\s`)
)

// voiceLeftOver is what of the words heard is not in the record they came
// to, as said; "" when all of it is. known are the names of the team, who
// may have done it.
func voiceLeftOver(heard string, d voiceDraft, known func() []string) string {
	plain, ok := voicePlainOf[d.does]
	if !ok {
		return ""
	}
	text := voiceCurly.Replace(voiceToRead(voiceOwnWords(heard)))
	if re := voiceTurned[d.does]; re != nil {
		if at := re.FindString(text); at != "" {
			return strings.TrimSpace(at)
		}
	}
	names := map[string]bool{}
	for _, n := range append(slices.Clone(d.names), d.free) {
		for _, w := range voiceWholeWord.FindAllString(voiceCurly.Replace(n), -1) {
			w = strings.ToLower(strings.TrimSpace(w))
			names[w], names[stock.Singular(w)] = true, true
			for _, p := range strings.FieldsFunc(w, func(r rune) bool { return r == '-' || r == '\'' }) {
				names[p] = true
			}
		}
	}
	// Who bought, in a sale that does not keep it, and who of the team did
	// it, say nothing more of it.
	aside := func(re *regexp.Regexp, in func(string) bool) {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if in(m[1]) {
				for _, w := range strings.Fields(strings.ToLower(m[1])) {
					names[w] = true
				}
			}
		}
	}
	if d.does == "sales.sell" {
		aside(voiceBuyerAt, func(w string) bool { return !evNotWho.MatchString(w) || voiceSomeone.MatchString(w) })
	}
	aside(voiceSoldBy, func(w string) bool {
		return slices.ContainsFunc(known(), func(n string) bool { return strings.EqualFold(strings.Fields(n + " ")[0], w) })
	})
	from, to := -1, -1
	for _, m := range voiceWholeWord.FindAllStringIndex(text, -1) {
		w := strings.TrimSpace(text[m[0]:m[1]])
		if voiceAccounted(strings.ToLower(w), text[:m[0]], d, plain, names) {
			continue
		}
		if from < 0 {
			from = m[0]
		} else if m[0]-to > 12 {
			break
		}
		to = m[1]
	}
	if from >= 0 {
		return strings.TrimSpace(text[from:to])
	}
	return ""
}

// voiceAccounted reports whether one word heard, after before, is in the
// record or says nothing more of it.
func voiceAccounted(w, before string, d voiceDraft, plain, names map[string]bool) bool {
	if names[w] || names[stock.Singular(w)] {
		return true
	}
	if r, _ := utf8.DecodeRuneInString(strings.TrimPrefix(w, "₦")); unicode.IsDigit(r) {
		f := strings.ReplaceAll(strings.ReplaceAll(strings.TrimPrefix(w, "₦"), ",", ""), " ", "")
		if n, err := strconv.ParseInt(f, 10, 64); err == nil && slices.Contains(d.counts, n) {
			return true
		}
		// "1.5 bags" is a bag and a half bag.
		if whole, half := strings.CutSuffix(f, ".5"); half && names["half"] {
			n, err := strconv.ParseInt(whole, 10, 64)
			return err == nil && (n == 0 || slices.Contains(d.counts, n))
		}
		k, ok := parseKobo(f)
		return ok && slices.Contains(d.kobo, k)
	}
	if n, ok := voiceSmallUnits[w]; ok && w != "one" {
		k, _ := strconv.ParseInt(n, 10, 64)
		return slices.Contains(d.counts, k)
	}
	if plain[w] || voicePlain[w] {
		return true
	}
	// A unit said is the thing's own, one it was counted into, or of a
	// thing that has none.
	if u := understanding.UnitOne(w); u != "" {
		return slices.ContainsFunc(d.names, func(n string) bool { return strings.EqualFold(understanding.UnitOne(n), u) }) || d.sale == nil || slices.ContainsFunc(d.sale.Lines, func(l stock.SaleLine) bool { return l.Unit == "" })
	}
	return false
}

// voiceOwnWords is words without what only leads into them ("I want to
// record that I sold …").
func voiceOwnWords(words string) string {
	for {
		next := evLead.ReplaceAllString(words, "")
		if next == words || strings.TrimSpace(next) == "" {
			return words
		}
		words = next
	}
}

// voiceNotSure is why the record c waits for is not one to make at once
// from the words heard; "" when it is. dayless are the words without the
// day said, which the record is kept under.
func (s *Server) voiceNotSure(ctx context.Context, j voiceJob, c *chat, dayless string) string {
	d, ok := voiceDraftOf(c)
	if !ok {
		return ""
	}
	left := voiceLeftOver(voiceTheLast.ReplaceAllString(dayless, "$1$2"), d, func() []string {
		_, people := s.voiceNamesFor(ctx, j.tenant, j.user, false)
		return people
	})
	if left != "" {
		if r := []rune(left); len(r) > 60 {
			left = strings.TrimSpace(string(r[:60])) + "…"
		}
		return "I did not follow “" + left + "”: check it"
	}
	if d.does == "money.spent" && voiceLabelBad.MatchString(voiceCurly.Replace(d.free)) {
		return "Not sure what it was spent on: check it was heard right"
	}
	if d.sale == nil {
		return ""
	}
	if slices.ContainsFunc(d.sale.Unlisted, voiceNoItem.MatchString) {
		return "Not sure what was sold: check it was heard right"
	}
	if len(d.sale.Lines) == 1 && d.sale.Lines[0].Quantity == 1 && len(d.sale.Unlisted) == 0 && !voiceOne.MatchString(" "+dayless) {
		if l := d.sale.Lines[0]; voiceHabit.MatchString(dayless) || d.sale.AmountKobo == nil || l.PriceKobo <= 0 || !voiceSaysMoney(dayless) || *d.sale.AmountKobo*4 < l.PriceKobo*3 || *d.sale.AmountKobo*3 > l.PriceKobo*4 {
			return "How many was not said: check it"
		}
	}
	return ""
}

// voiceFeeWhat is what a school was paid for besides its fees, or money
// that is not naira.
var voiceFeeWhat = regexp.MustCompile(`(?i)\bfor\s+(?:(?:the|his|her|their|school|a|an|one|new)\s+)*((?:last|next|first|second|third|1st|2nd|3rd)\s+term|bus|school\s+bus|transport\w*|uniforms?|books?|textbooks?|exams?|waec|neco|jamb|pta|lunch|feeding|excursion|trip|party|lessons?|sports?\s*wear|hostel|boarding|admission|form|id\s+card|graduation|donation|levy|development)\b|\b(dollars?|pounds?|euros?|cedis?)\b`)

// voiceFeeFor is why a payment of school fees is to be checked: what it was
// said to be for, or the money it was in, which the record does not keep.
func voiceFeeFor(action, heard string) string {
	if action != "school.pay" {
		return ""
	}
	m := voiceFeeWhat.FindStringSubmatch(heard)
	if m == nil {
		return ""
	}
	if m[2] != "" {
		return "It is kept in naira, not “" + strings.ToLower(m[2]) + "”: check it"
	}
	return "It is kept as school fees, not as “" + strings.ToLower(m[1]) + "”: check it"
}

// voiceSaysMoney reports whether an amount was said.
func voiceSaysMoney(words string) bool { return len(evSums(voiceToRead(words), nil)) > 0 }

// voiceDayless are the words without the day a record of them is kept
// under; as they are when none was said.
func voiceDayless(heard, phrase string, said time.Time) string {
	if phrase == "" {
		return heard
	}
	rest, _, _ := voiceDay(heard, said)
	return rest
}

// voiceAskDraft asks for a Yes in the figures of the record it makes.
func voiceAskDraft(e *voiceEnd, d voiceDraft) {
	if e.q.ask != "confirm" || len(d.kobo) == 0 || d.kobo[0] <= 0 {
		return
	}
	much := naira(d.kobo[0])
	switch d.does {
	case "sales.sell":
		if d.sale == nil {
			return
		}
		e.q.text = much + " for " + stock.SaleWords(d.sale.Lines) + ": is that right?"
	case "money.spent":
		if d.names[1] == "" {
			return
		}
		e.q.text = much + " for " + strings.ToLower(d.names[1][:1]) + d.names[1][1:] + ": is that right?"
		if r := []rune(d.names[1]); len(r) > 1 && unicode.IsUpper(r[1]) {
			e.q.text = much + " for " + d.names[1] + ": is that right?"
		}
	case "owe.add":
		e.q.text = d.names[0] + " owes you " + much + ": is that right?"
	case "owe.paid":
		e.q.text = d.names[0] + " paid you " + much + ": is that right?"
	default:
		// What Yes records, as the chat asks it, never the words' figure
		// for something else ("₦1,500 for ice" of a supplier's payment).
		asks := voiceFirstLine(e.line)
		if !strings.HasSuffix(asks, "?") {
			return
		}
		e.q.text = asks
	}
	for i, c := range e.q.choices {
		if strings.HasPrefix(c.Label, "It was ") {
			// A nought too many, of the figure asked about.
			e.q.choices[i] = VoiceChoice{Label: "It was " + naira(d.kobo[0]/10), Value: strconv.FormatInt(d.kobo[0]/10, 10)}
		}
	}
	if strings.Contains(e.reason, "big amount") && len(e.q.choices) == 1 {
		e.q.choices = append(e.q.choices, VoiceChoice{Label: "It was " + naira(d.kobo[0]/10), Value: strconv.FormatInt(d.kobo[0]/10, 10)})
	}
}

// --- between other people ---

// voiceNotYours is what is said of money that is neither owed nor paid to
// the business.
const voiceNotYours = " · Not recorded: that is between them, not money owed or paid to you"

var (
	// voiceOwesRe is who owes, and whom.
	voiceOwesRe = regexp.MustCompile(`(?i)^(.{1,60}?)\s+(?:(?:is|dey|still|now|also|even|really)\s+)*(?:owes?|owing)\s+(.+)$`)
	// voiceOwesUs is what follows "owes" when it is the business that is
	// owed.
	voiceOwesUs   = regexp.MustCompile(`(?i)^(?:(?:me|us|my|our|you|the|this)\b(?:\s+(?:shop|store|business|company|school|salon))?|₦|\d|about|like|up\s+to|only|still|just|another|a\s+(?:lot|total)|money|nothing|some|exactly|almost|over|naira|balance|for|by|plenty|too)`)
	voiceOwesHis  = regexp.MustCompile(`(?i)^(?:her|his|their|the\s+(?:bank|landlord|landlady|government|council|school|hospital))\b`)
	voicePaidHis  = regexp.MustCompile(`(?i)^\W*(.{1,60}?)\s+(?:(?:has|have|don|just|also|finally)\s+)*(?:paid|pay|gave|sent)\s+(?:for\s+)?(?:her|his|their)\s+(?:own\s+)?([a-z]+)`)
	voicePaidName = regexp.MustCompile(`^\W*([\p{Lu}][\p{L}'’-]*(?:\s+[\p{Lu}][\p{L}'’-]*)?)\s+(?i:(?:has|have|don|just|also|finally)\s+)*(?i:paid|pay|gave|sent)\s+([\p{Lu}][\p{L}'’-]*)(?:\s+[\p{Lu}][\p{L}'’-]*)?\b`)
	// voiceTheirDebt are things of theirs that are owed to the business.
	voiceTheirDebt = regexp.MustCompile(`(?i)^(?:debts?|balance|money|invoice|bill|part|half|own|whole|full|share|deposit|outstanding|credit|account|order|remaining|last|first|second|goods|due|dues|fees?|booking|down|instal+ments?|transfer|payment|haircut|hair)$`)
	voiceNoPayee   = regexp.MustCompile(`(?i)^(?:cash|transfer|pos|bank|naira|part|half|me|us|all|everything|in|by|with|the|for|her|his|their|today|yesterday|monday|tuesday|wednesday|thursday|friday|saturday|sunday|deposit|invoice|inv|i|we|into|through|via|opay|moniepoint|kuda|palmpay|ngn|n)$`)
)

// voiceBetween reports whether words tell of money between other people:
// someone owing, or paying, someone who is not the business ("Bisi owes
// her landlord 50,000", "Bisi paid Tunde 2,000").
func (s *Server) voiceBetween(ctx context.Context, j voiceJob, words string) bool {
	words = strings.TrimSpace(voiceCurly.Replace(words))
	if !strings.ContainsAny(words, "0123456789") {
		return false
	}
	if m := voiceOwesRe.FindStringSubmatch(words); m != nil && !notACustomer[strings.ToLower(m[1])] && !iOwe(words) {
		if voiceOwesHis.MatchString(m[2]) || !voiceOwesUs.MatchString(m[2]) && evCapital.MatchString(m[2]) {
			return true
		}
	}
	if m := voicePaidHis.FindStringSubmatch(words); m != nil && !evUs.MatchString(m[1]) && !voiceTheirDebt.MatchString(m[2]) {
		return true
	}
	m := voicePaidName.FindStringSubmatch(words)
	if m == nil || evUs.MatchString(m[1]) || voiceNoPayee.MatchString(m[2]) || evNobody.MatchString(m[1]) || strings.Contains(m[2], "'") {
		return false
	}
	// Paid one of the team: it may be through them, so it is asked about.
	_, people := s.voiceNamesFor(ctx, j.tenant, j.user, false)
	return !slices.ContainsFunc(people, func(n string) bool {
		return strings.EqualFold(n, m[2]) || strings.EqualFold(n, strings.Fields(m[1])[0])
	})
}

// --- taken back in the same breath ---

var (
	voiceSorryRe = regexp.MustCompile(`(?i)(₦?\d[\d,]*(?:\.\d+)?k?)([^\d]{0,40}?)[\s,.;-]+(?:oh\s+)?(?:sorry|i\s+mean|i\s+meant|make\s+(?:it|that)|rather|actually|correction|no\s*,|no\s+(?:it's|it\s+is|na))[\s,.]+(?:(?:sorry|i\s+mean|no|it's|it\s+is|it\s+was|na)[\s,]+)*(₦?\d[\d,]*(?:\.\d+)?k?)`)
	voiceNotThat = regexp.MustCompile(`(?i)(₦?\d[\d,]*(?:\.\d+)?k?)((?:\s+(?:naira|cash|transfer))?)\s*,?\s+(?:and\s+)?not\s+(₦?\d[\d,]*(?:\.\d+)?k?)(?:\s+(?:naira|cash|transfer))?`)
)

// voiceMeant is words with a figure taken back in them put right ("2k on
// fuel, sorry, 3k": 3k on fuel), and what was taken for what; "" when none
// was.
func voiceMeant(words string) (string, string) {
	t := voiceToRead(words)
	if m := voiceNotThat.FindStringSubmatch(t); m != nil && voiceIsMoney(m[1]) == voiceIsMoney(m[3]) {
		return strings.Replace(t, m[0], m[1]+m[2], 1), m[1] + ", not " + m[3]
	}
	m := voiceSorryRe.FindStringSubmatchIndex(t)
	if m == nil {
		return words, ""
	}
	was, mid, now, rest := t[m[2]:m[3]], t[m[4]:m[5]], t[m[6]:m[7]], t[m[1]:]
	if voiceIsMoney(was) != voiceIsMoney(now) {
		return words, "" // "2 bags for 90k, sorry, 3 bags": not the one for the other
	}
	// "2 bags, sorry, 3 bags of rice": the unit said again.
	if unit := strings.TrimSpace(mid); unit != "" && len(rest) > len(unit) && strings.EqualFold(strings.TrimSpace(rest)[:min(len(unit), len(strings.TrimSpace(rest)))], unit) {
		mid = ""
	}
	return t[:m[0]] + now + mid + rest, now + ", not " + was
}

// voiceIsMoney reports whether a figure is an amount, not how many.
func voiceIsMoney(f string) bool { return evKobo(f) >= 50_000 || strings.HasPrefix(f, "₦") }

// voiceCreditTo is a sale on credit to no one named, with who took it put
// in; "" when the words are none.
func (s *Server) voiceCreditTo(ctx context.Context, j voiceJob, who string) string {
	said := j.words
	put := func(words string) string {
		at := voiceOnCreditAt.FindStringIndex(words)
		if at == nil || creditSaleRe.MatchString(strings.TrimSpace(voiceSoldLead.ReplaceAllString(creditPaidRe.ReplaceAllString(words, "$1"), ""))) {
			return ""
		}
		return words[:at[1]] + " to " + who + words[at[1]:]
	}
	c, ok := s.voiceChatOf(ctx, j, &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}, voiceAddr(j.id), said)
	if !ok {
		return ""
	}
	w := s.everydayWorldOf(ctx, c)
	for _, read := range []func(string, everydayWorld) (everydayRead, bool){everyday, everydayLoose} {
		if r, ok := read(said, w); ok && r.Action == "sales.sell" {
			return put(r.Say)
		}
	}
	return put(said)
}

var (
	voiceOnCreditAt = regexp.MustCompile(`(?i)\bon\s+credit\b`)
	voiceSoldLead   = regexp.MustCompile(`(?i)^(?:(?:i|we)\s+)?sold\s+`)
)

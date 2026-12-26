package lang

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	"golang.org/x/text/unicode/norm"
)

// Intent is a command a person can give in a chat.
type Intent string

// The commands of the WhatsApp conversation (docs/whatsapp.md).
const (
	IntentNone      Intent = ""
	IntentHelp      Intent = "help"
	IntentStatus    Intent = "status"
	IntentApprovals Intent = "approvals"
	IntentCancel    Intent = "cancel"
	IntentYes       Intent = "yes"
	IntentNo        Intent = "no"
	IntentSwitch    Intent = "switch"
	IntentRun       Intent = "run"
	IntentBuild     Intent = "build"
	IntentLanguage  Intent = "language"
	// Data tables (docs/whatsapp.md#data-tables): the list, "add to
	// <table>" and "find <table> <text>".
	IntentTables Intent = "tables"
	IntentAdd    Intent = "add"
	IntentFind   Intent = "find"
	// Publishing a workflow from chat (no-technical-steps N6).
	IntentPublish Intent = "publish"
	// The storefront from chat (docs/storefronts.md#from-chat), in every
	// language (N6): each is answered as its English command.
	IntentMakePage  Intent = "make_page"
	IntentMyPage    Intent = "my_page"
	IntentOrders    Intent = "orders"
	IntentOpenShop  Intent = "open_shop"
	IntentCloseShop Intent = "close_shop"
	IntentQR        Intent = "qr"
	IntentReady     Intent = "order_ready"
	IntentDelivered Intent = "order_delivered"
	// Fronts from chat (docs/spec/fronts.md §7.2): the list, adding one by
	// its name, and switching one on or off by its name. IntentOrders also
	// takes a front's name ("orders Snacks").
	IntentFronts   Intent = "fronts"
	IntentAddFront Intent = "add_front"
	IntentFrontOn  Intent = "front_on"
	IntentFrontOff Intent = "front_off"
	// A One product page from chat (forms that sell §7): "add a page for
	// <product>"; English's "sell <product> on a page" is read by the API.
	IntentSellOnPage Intent = "sell_on_page"
	// Invoices and the money log from chat (docs/invoices.md#from-chat,
	// docs/money-log.md#from-chat) in the other languages. English's own
	// words ("invoice", "bill", "spent", "expense", "cash in", "cash out")
	// are read by the API as before, so en.json lists none.
	IntentInvoice Intent = "invoice"
	IntentExpense Intent = "expense"
	IntentCashIn  Intent = "cash_in"
	IntentCashOut Intent = "cash_out"
	// A sale at the counter (docs/stock.md): the words before what was
	// sold, in the other languages. English's ("sold", "sell") are read by
	// the API, so en.json lists none.
	IntentSold Intent = "sold"
	// Goods received from a supplier (stock K3): the words before what
	// came, in the other languages; English's "received" is read by the
	// API.
	IntentReceived Intent = "received"
	// A count of the shelf (stock K4): the words before what was counted.
	IntentCount Intent = "count"
	// An item's stock, or alone what is low (stock K5): "how many" and
	// "stock" in the other languages.
	IntentStock Intent = "stock"
	// Stock taken off with why ("comot rice 2 spoilt", stock K5).
	IntentTakeOff Intent = "take_off"
	// The ways in (docs/spec/chat-way-in.md 11): starting a business,
	// connecting a service, inviting someone, the plan.
	// A data table made in chat (decision 0060, R3).
	IntentNewTable Intent = "new_table"
	// A row of the list just found changed or removed (R4), by its number
	// ("change 2"): English's words are read by the API, so en.json lists
	// none (R6).
	IntentChangeRow Intent = "change_row"
	IntentDeleteRow Intent = "delete_row"
	// The debtor book (R5) and questions over the tables (R6), as the model
	// routes them: their words in each language are read by the API
	// (chat_debtors.go, chat_tables_ask.go), so no list names them.
	IntentOwes Intent = "owes"
	IntentPaid Intent = "paid"
	IntentAsk  Intent = "ask"

	IntentSignup  Intent = "signup"
	IntentConnect Intent = "connect"
	IntentInvite  Intent = "invite"
	IntentPlan    Intent = "plan"
)

// Intents are every intent, in a fixed order.
var Intents = []Intent{IntentHelp, IntentStatus, IntentApprovals, IntentCancel, IntentYes, IntentNo, IntentSwitch, IntentRun, IntentBuild, IntentLanguage,
	IntentTables, IntentAdd, IntentFind, IntentPublish, IntentMakePage, IntentMyPage, IntentOrders, IntentOpenShop, IntentCloseShop, IntentQR, IntentReady, IntentDelivered,
	IntentFronts, IntentAddFront, IntentFrontOn, IntentFrontOff, IntentSellOnPage,
	IntentInvoice, IntentExpense, IntentCashIn, IntentCashOut, IntentSold, IntentReceived, IntentCount, IntentStock, IntentTakeOff,
	IntentSignup, IntentConnect, IntentInvite, IntentPlan, IntentNewTable, IntentChangeRow, IntentDeleteRow, IntentOwes, IntentPaid, IntentAsk}

// Word lists live in intents/<tag>.json: whole messages that mean an
// intent (phrases), words that start one and are followed by what it is
// about (prefixes: "run payroll"), and words typical of the language that
// help recognise it (markers). Like the catalogues, every list but
// English's is a draft until a native speaker reviews it.

//go:embed intents/*.json
var intentFiles embed.FS

// Words is one language's word lists.
type Words struct {
	Language Tag                 `json:"language"`
	Reviewed bool                `json:"reviewed"`
	Status   string              `json:"status,omitempty"`
	Phrases  map[Intent][]string `json:"phrases"`
	Prefixes map[Intent][]string `json:"prefixes"`
	// Fillers are polite words a command may start with ("abeg", "biko"):
	// "abeg run payroll" is "run payroll".
	Fillers []string `json:"fillers"`
	Markers []string `json:"markers"`
	// ForWords mean "for" in an invoice or an expense ("fún" in "ìwé owó
	// Ada 25,000 fún ìrẹsì"), besides English's "for" and "on", which
	// every language keeps.
	ForWords []string `json:"for_words,omitempty"`
	// Treat are the answers to how a purchase line is treated, in words
	// (what-a-business-buys §6, In chat): each answer's words.
	Treat map[TreatAnswer][]string `json:"treat,omitempty"`
	// MoneyIn are the words that say what money in was when it was not
	// for an invoice (docs/spec/money-in-not-for-an-invoice.md §3.5):
	// each answer's words, as cash in's words ("cash in 50,000 loan from
	// Ade") or a reply to a money-in message ("that was my money").
	MoneyIn map[MoneyInAnswer][]string `json:"money_in,omitempty"`
	// MoneyInLead are the words a reply about money in may start with
	// before its answer ("that was", "it was").
	MoneyInLead []string `json:"money_in_lead,omitempty"`
	// Topics are the words a message about one of the chat menus' topics
	// tends to have, by the topic's id (docs/spec/chat-menus.md §8.3):
	// each matched as the start of a word ("rider" finds "riders"), or,
	// with a space in it, anywhere in the message. The api's catalogue
	// holds the topics; its test holds these to it.
	Topics map[string][]string `json:"topics,omitempty"`
	// You are the whole messages a person sends on You about their own
	// wallet (docs/spec/personal-money.md), by what they ask: kept apart
	// from Phrases, so a business's chat reads them as before.
	You map[YouIntent][]string `json:"you,omitempty"`
	// YouPay start a message a person sends on You to pay from their
	// wallet what they were asked for (docs/spec/personal-money.md, phase
	// 5): what follows is who the share is to ("pay my share to" Tolu), or
	// the order's number ("pay order" 7KQ2).
	YouPay map[YouIntent][]string `json:"you_pay,omitempty"`
	// OrderYes are the whole messages a customer sends to confirm an order
	// a business sent them to confirm ("yes please", "ok", "confirm"):
	// kept apart from Phrases' yes, which takes commands' words ("run
	// it", "go"). OrderYesAlso may come before or after one and change
	// nothing ("please", "thank you").
	OrderYes     []string `json:"order_yes,omitempty"`
	OrderYesAlso []string `json:"order_yes_also,omitempty"`
	// MyOrders are the whole messages a customer sends a business to see
	// their own orders, invoices and receipts with it ("my orders",
	// "receipts"): answered with their "Your orders" link
	// (docs/spec/invoices-and-money-log.md §6.9). Kept apart from Phrases'
	// orders, which is a member's command.
	MyOrders []string `json:"my_orders,omitempty"`
}

// YouIntent is what a person asks about their own wallet on You.
type YouIntent string

// What a person asks about their own wallet on You.
const (
	YouBalance       YouIntent = "balance"
	YouAccountNumber YouIntent = "account_number"
)

// What a person pays from their wallet on You, said with what follows
// (Words.YouPay).
const (
	YouPayShare YouIntent = "pay_share"
	YouPayOrder YouIntent = "pay_order"
)

// YouIntents are every YouIntent of whole messages.
var YouIntents = []YouIntent{YouBalance, YouAccountNumber}

// YouPayIntents are every YouIntent said with what follows.
var YouPayIntents = []YouIntent{YouPayShare, YouPayOrder}

// prefixIntents take what follows them; the others are whole messages.
var prefixIntents = []Intent{IntentSwitch, IntentRun, IntentBuild, IntentLanguage, IntentAdd, IntentFind, IntentPublish, IntentCloseShop, IntentReady, IntentDelivered,
	IntentAddFront, IntentFrontOn, IntentFrontOff, IntentOrders, IntentSellOnPage,
	IntentInvoice, IntentExpense, IntentCashIn, IntentCashOut, IntentSold, IntentReceived, IntentCount, IntentStock, IntentTakeOff, IntentConnect, IntentInvite, IntentNewTable,
	IntentChangeRow, IntentDeleteRow}

var (
	wordsOnce sync.Once
	words     map[Tag]*Words
	wordsErr  error
)

// LoadWords parses the embedded word lists.
func LoadWords() (map[Tag]*Words, error) {
	wordsOnce.Do(func() {
		words = map[Tag]*Words{}
		ents, err := intentFiles.ReadDir("intents")
		if err != nil {
			wordsErr = err
			return
		}
		for _, e := range ents {
			raw, err := intentFiles.ReadFile(path.Join("intents", e.Name()))
			if err != nil {
				wordsErr = err
				return
			}
			var w Words
			if err := json.Unmarshal(raw, &w); err != nil {
				wordsErr = fmt.Errorf("lang: intents/%s: %w", e.Name(), err)
				return
			}
			if string(w.Language)+".json" != e.Name() || !Valid(w.Language) {
				wordsErr = fmt.Errorf("lang: intents/%s declares language %q", e.Name(), w.Language)
				return
			}
			for i, ps := range w.Phrases {
				if !slices.Contains(Intents, i) {
					wordsErr = fmt.Errorf("lang: intents/%s: unknown intent %q", e.Name(), i)
					return
				}
				w.Phrases[i] = foldAll(ps)
			}
			for i, ps := range w.Prefixes {
				if !slices.Contains(prefixIntents, i) {
					wordsErr = fmt.Errorf("lang: intents/%s: %s takes phrases, not prefixes", e.Name(), i)
					return
				}
				w.Prefixes[i] = foldAll(ps)
			}
			for i, ps := range w.You {
				if !slices.Contains(YouIntents, i) {
					wordsErr = fmt.Errorf("lang: intents/%s: unknown You intent %q", e.Name(), i)
					return
				}
				w.You[i] = foldAll(ps)
			}
			for i, ps := range w.YouPay {
				if !slices.Contains(YouPayIntents, i) {
					wordsErr = fmt.Errorf("lang: intents/%s: unknown You pay intent %q", e.Name(), i)
					return
				}
				w.YouPay[i] = foldAll(ps)
				// The longest first: "pay my share to" before "pay my share".
				slices.SortStableFunc(w.YouPay[i], func(a, b string) int { return len(b) - len(a) })
			}
			for a, ps := range w.Treat {
				if !slices.Contains(TreatAnswers, a) {
					wordsErr = fmt.Errorf("lang: intents/%s: unknown treat answer %q", e.Name(), a)
					return
				}
				w.Treat[a] = foldAll(ps)
			}
			for a, ps := range w.MoneyIn {
				if !slices.Contains(MoneyInAnswers, a) {
					wordsErr = fmt.Errorf("lang: intents/%s: unknown money in answer %q", e.Name(), a)
					return
				}
				w.MoneyIn[a] = foldAll(ps)
			}
			w.MoneyInLead = foldAll(w.MoneyInLead)
			w.OrderYes = foldAll(w.OrderYes)
			w.OrderYesAlso = foldAll(w.OrderYesAlso)
			w.MyOrders = foldAll(w.MyOrders)
			for t, ps := range w.Topics {
				w.Topics[t] = foldAll(ps)
			}
			w.Markers = foldAll(w.Markers)
			w.Fillers = foldAll(w.Fillers)
			w.ForWords = foldAll(w.ForWords)
			words[w.Language] = &w
		}
		if words[EN] == nil {
			wordsErr = fmt.Errorf("lang: no English word lists")
		}
	})
	return words, wordsErr
}

func foldAll(ps []string) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		if f := Fold(p); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func mustWords() map[Tag]*Words {
	w, err := LoadWords()
	if err != nil {
		panic(err)
	}
	return w
}

// ForWords are the words for "for" in a language's invoice and expense
// commands, folded (see Fold); none for English or a language without a
// list.
func ForWords(t Tag) []string {
	if w := mustWords()[t]; w != nil {
		return w.ForWords
	}
	return nil
}

// TopicWords are a language's words for the chat menus' topics, by topic
// id, folded (see Fold); nil for a language with none.
func TopicWords(t Tag) map[string][]string {
	if w := mustWords()[t]; w != nil {
		return w.Topics
	}
	return nil
}

// Match is what a message asks for.
type Match struct {
	Intent Intent
	// Arg is what follows a prefix, as typed ("Payroll run").
	Arg string
	// Language is the language whose list matched.
	Language Tag
}

// MatchIntent matches a message against the word lists of the given
// languages, in order (the person's language first, then English). Whole
// phrases win over prefixes, and longer prefixes over shorter ones.
func MatchIntent(text string, tags []Tag) (Match, bool) {
	ws := mustWords()
	f := Fold(text)
	if f == "" {
		return Match{}, false
	}
	if m, ok := matchOne(ws, f, text, tags); ok {
		return m, true
	}
	// Without a polite word in front ("abeg", "please", "biko").
	for _, t := range tags {
		if w := ws[t]; w != nil {
			for _, fl := range w.Fillers {
				if rest, ok := strings.CutPrefix(f, fl+" "); ok {
					if m, ok := matchOne(ws, rest, after(text, len(strings.Fields(fl))), tags); ok {
						return m, true
					}
				}
			}
		}
	}
	return Match{}, false
}

func matchOne(ws map[Tag]*Words, f, text string, tags []Tag) (Match, bool) {
	for _, t := range tags {
		w := ws[t]
		if w == nil {
			continue
		}
		for _, i := range Intents {
			if slices.Contains(w.Phrases[i], f) {
				return Match{Intent: i, Language: t}, true
			}
		}
	}
	type cand struct {
		intent Intent
		prefix string
		tag    Tag
	}
	var cands []cand
	for _, t := range tags {
		if w := ws[t]; w != nil {
			for _, i := range prefixIntents {
				for _, p := range w.Prefixes[i] {
					cands = append(cands, cand{i, p, t})
				}
			}
		}
	}
	// Longest first; ties keep the order of tags.
	sort.SliceStable(cands, func(a, b int) bool { return len(cands[a].prefix) > len(cands[b].prefix) })
	for _, c := range cands {
		if f == c.prefix || strings.HasPrefix(f, c.prefix+" ") {
			return Match{Intent: c.intent, Arg: after(text, len(strings.Fields(c.prefix))), Language: c.tag}, true
		}
	}
	return Match{}, false
}

// MatchYou matches a whole message against the You lists of the given
// languages, in order (the person's language first, then English), with or
// without a polite word in front: what a person asks of their own wallet,
// in any language they wrote it in.
func MatchYou(text string, tags []Tag) (YouIntent, bool) {
	ws := mustWords()
	f := Fold(text)
	if f == "" {
		return "", false
	}
	forms := []string{f}
	for _, t := range tags {
		if w := ws[t]; w != nil {
			for _, fl := range w.Fillers {
				if rest, ok := strings.CutPrefix(f, fl+" "); ok {
					forms = append(forms, rest)
				}
			}
		}
	}
	for _, t := range tags {
		w := ws[t]
		if w == nil {
			continue
		}
		for _, i := range YouIntents {
			for _, x := range forms {
				if slices.Contains(w.You[i], x) {
					return i, true
				}
			}
		}
	}
	return "", false
}

// MatchYouPay reads a message a person sends on You to pay from their
// wallet ("pay my share to Tolu", "pay order 7KQ2"), in the languages
// given, polite words first let go: what is paid, and what follows its
// words (folded: lower case, no tone marks), "" when nothing does.
func MatchYouPay(text string, tags []Tag) (YouIntent, string, bool) {
	ws := mustWords()
	f := Fold(text)
	if f == "" {
		return "", "", false
	}
	forms := []string{f}
	for _, t := range tags {
		if w := ws[t]; w != nil {
			for _, fl := range w.Fillers {
				if rest, ok := strings.CutPrefix(f, fl+" "); ok {
					forms = append(forms, rest)
				}
			}
		}
	}
	for _, t := range tags {
		w := ws[t]
		if w == nil {
			continue
		}
		for _, i := range YouPayIntents {
			for _, p := range w.YouPay[i] {
				for _, x := range forms {
					if x == p {
						return i, "", true
					}
					if rest, ok := strings.CutPrefix(x, p+" "); ok {
						return i, strings.Trim(rest, " ?!.,;:"), true
					}
				}
			}
		}
	}
	return "", "", false
}

// after drops the first n words of s.
func after(s string, n int) string {
	fs := strings.Fields(s)
	if n >= len(fs) {
		return ""
	}
	return strings.Trim(strings.Join(fs[n:], " "), " ?!.")
}

// Detect guesses which of the given languages a message is in, from the
// words typical of each and the letters only some of them use. It returns
// English unless one other language clearly leads: the person then gets
// that language until they choose one (docs/languages.md).
func Detect(text string, tags []Tag) (Tag, bool) {
	t, sure, _ := detect(text, tags)
	return t, sure
}

// DetectAny is Detect that is also sure of English: when the text has at
// least three of English's common words and nothing of the other
// languages, for a conversation that moves back to English (a workflow's
// language(), decision 0078 V4).
func DetectAny(text string, tags []Tag) (Tag, bool) {
	t, sure, others := detect(text, tags)
	if sure || others > 0 || !slices.Contains(tags, EN) {
		return t, sure
	}
	n := 0
	for _, w := range strings.Fields(Fold(text)) {
		if englishWords[strings.Trim(w, ".,!?;:'\"")] {
			n++
		}
	}
	return EN, n >= 3
}

// englishWords are common English words that Pidgin, Yoruba, Hausa and
// Igbo messages rarely use whole (Pidgin's own markers count against).
var englishWords = map[string]bool{
	"the": true, "is": true, "are": true, "was": true, "were": true, "have": true, "has": true, "would": true,
	"could": true, "please": true, "what": true, "when": true, "where": true, "which": true, "this": true,
	"that": true, "there": true, "their": true, "with": true, "from": true, "about": true, "does": true,
	"don't": true, "i'm": true, "it's": true, "much": true, "many": true, "today": true, "tomorrow": true,
	"yes": true, "thanks": true, "thank": true, "want": true, "need": true, "price": true,
}

func detect(text string, tags []Tag) (Tag, bool, int) {
	ws := mustWords()
	f := " " + Fold(text) + " "
	if strings.TrimSpace(f) == "" {
		return EN, false, 0
	}
	score := map[Tag]int{}
	for _, t := range tags {
		w := ws[t]
		if t == EN || w == nil {
			continue
		}
		for _, m := range w.Markers {
			if strings.Contains(f, " "+m+" ") {
				score[t]++
			}
		}
		// A whole command in that language (and not in English).
		if m, ok := MatchIntent(text, []Tag{t}); ok {
			if _, en := MatchIntent(text, []Tag{EN}); !en && m.Arg == "" {
				score[t] += 2
			}
		}
	}
	nfc := norm.NFC.String(strings.ToLower(text))
	for t, letters := range letterHints {
		if slices.Contains(tags, t) && strings.ContainsAny(nfc, letters) {
			score[t]++
		}
	}
	best, top, second := EN, 0, 0
	for _, t := range tags {
		switch n := score[t]; {
		case n > top:
			best, second, top = t, top, n
		case n > second:
			second = n
		}
	}
	others := 0
	for _, n := range score {
		others += n
	}
	if top >= 2 && top > second {
		return best, true, others
	}
	return EN, false, others
}

// letterHints are letters (precomposed) that point to one language.
var letterHints = map[Tag]string{
	YO: "ẹṣ",
	IG: "ịụṅ",
	HA: "ɓɗƙƴ",
}

// Tags are every language's tag, English first.
func Tags() []Tag {
	out := []Tag{EN}
	for _, i := range All() {
		if i.Tag != EN {
			out = append(out, i.Tag)
		}
	}
	return out
}

// CommandWord reports whether a folded word is the first word of one of
// Taskiem's own commands in any language's word lists: a business's own
// tool may not take it (decision 0073).
func CommandWord(word string) bool {
	for _, w := range mustWords() {
		for _, lists := range []map[Intent][]string{w.Phrases, w.Prefixes} {
			for _, ps := range lists {
				for _, p := range ps {
					if first, _, _ := strings.Cut(p, " "); first == word {
						return true
					}
				}
			}
		}
	}
	return false
}

// TreatAnswer is an answer to the chat's questions on a purchase line
// (what-a-business-buys §6): a treatment, or a label's Another or No
// label.
type TreatAnswer string

// The answers.
const (
	TreatRecord  TreatAnswer = "record"
	TreatStock   TreatAnswer = "stock"
	TreatTrack   TreatAnswer = "track"
	TreatAnother TreatAnswer = "another"
	TreatNoLabel TreatAnswer = "no_label"
)

// TreatAnswers are every answer, in a fixed order.
var TreatAnswers = []TreatAnswer{TreatRecord, TreatStock, TreatTrack, TreatAnother, TreatNoLabel}

// MatchTreat reads an answer to the questions on a purchase line in the
// given languages (the person's first, then English), as yes and no are
// read: without case, accents or tone marks. The answer's words start the
// message; rest is what follows them, without a comma ("keep track of it,
// machines" is track, "machines"). The longest words win.
func MatchTreat(text string, tags []Tag) (TreatAnswer, string, bool) {
	ws := mustWords()
	fields := strings.Fields(Fold(text))
	for i, f := range fields {
		fields[i] = strings.Trim(f, ",;:.")
	}
	best, bestLen := TreatAnswer(""), 0
	for _, t := range tags {
		w := ws[t]
		if w == nil {
			continue
		}
		for _, a := range TreatAnswers {
			for _, p := range w.Treat[a] {
				pf := strings.Fields(p)
				if len(pf) > len(fields) || len(pf) <= bestLen || !slices.Equal(fields[:len(pf)], pf) {
					continue
				}
				best, bestLen = a, len(pf)
			}
		}
	}
	if bestLen == 0 {
		return "", "", false
	}
	return best, strings.Trim(after(text, bestLen), " ,;:-"), true
}

// MoneyInAnswer is what money in was, in a person's words: one of the
// reasons money in is not for an invoice (engine/matching's reasons), or
// that it was not for an invoice, the reason not said yet.
type MoneyInAnswer string

// The answers.
const (
	MoneyOwner         MoneyInAnswer = "owner_money"
	MoneyLoan          MoneyInAnswer = "loan"
	MoneyOwnTransfer   MoneyInAnswer = "own_transfer"
	MoneySale          MoneyInAnswer = "sale"
	MoneyNotOurs       MoneyInAnswer = "not_ours"
	MoneyNotForInvoice MoneyInAnswer = "not_for_invoice"
)

// MoneyInAnswers are every answer, in a fixed order.
var MoneyInAnswers = []MoneyInAnswer{MoneyOwner, MoneyLoan, MoneyOwnTransfer, MoneySale, MoneyNotOurs, MoneyNotForInvoice}

// MatchMoneyIn reads what money in was in the given languages (the
// person's first, then English), as yes and no are read: without case,
// accents or tone marks. The answer's words start the message, after any
// of the languages' lead words ("that was my money"); rest is what
// follows them, as typed ("loan from Ade": loan, "from Ade"). The longest
// words win.
func MatchMoneyIn(text string, tags []Tag) (MoneyInAnswer, string, bool) {
	ws := mustWords()
	fields := strings.Fields(Fold(text))
	for i, f := range fields {
		fields[i] = strings.Trim(f, ",;:.")
	}
	starts := func(from int, p string) int {
		pf := strings.Fields(p)
		if from+len(pf) > len(fields) || !slices.Equal(fields[from:from+len(pf)], pf) {
			return 0
		}
		return len(pf)
	}
	lead := 0
	for _, t := range tags {
		if w := ws[t]; w != nil {
			for _, p := range w.MoneyInLead {
				if n := starts(0, p); n > lead {
					lead = n
				}
			}
		}
	}
	best, bestLen := MoneyInAnswer(""), 0
	for _, t := range tags {
		w := ws[t]
		if w == nil {
			continue
		}
		for _, a := range MoneyInAnswers {
			for _, p := range w.MoneyIn[a] {
				// With the lead words or without them: "was it a loan" is
				// not, but "it was a loan" is.
				for _, from := range []int{lead, 0} {
					if n := starts(from, p); n > 0 && from+n > bestLen {
						best, bestLen = a, from+n
					}
				}
			}
		}
	}
	if bestLen == 0 {
		return "", "", false
	}
	return best, strings.Trim(after(text, bestLen), " ,;:-"), true
}

// MatchMyOrders reports whether a customer's whole message asks for their
// own orders with a business ("my orders", "receipts"), in any language's
// list (a customer writes in theirs, whatever the business's is): without
// case, accents or tone marks, and with a full stop, a question or an
// exclamation mark, or a polite word in front ("please", "abeg").
func MatchMyOrders(text string) bool {
	ws := mustWords()
	f := Fold(strings.NewReplacer("?", " ", "!", " ", ".", " ", ",", " ").Replace(text))
	if f == "" {
		return false
	}
	forms := []string{f}
	for _, w := range ws {
		for _, fl := range w.Fillers {
			if rest, ok := strings.CutPrefix(f, fl+" "); ok {
				forms = append(forms, rest)
			}
		}
	}
	for _, w := range ws {
		for _, x := range forms {
			if slices.Contains(w.MyOrders, x) {
				return true
			}
		}
	}
	return false
}

// MatchOrderYes reports whether a customer's whole message says yes to an
// order sent to them to confirm, in the given languages (the business's,
// then English), as yes and no are read: without case, accents or tone
// marks, commas or a full stop, with polite words before or after ("yes
// please", "ok, thank you", "abeg confam"). Anything more ("yes but make
// it 3") is not a yes.
func MatchOrderYes(text string, tags []Tag) bool {
	ws := mustWords()
	f := Fold(strings.NewReplacer(",", " ", "!", " ", ".", " ").Replace(text))
	if f == "" {
		return false
	}
	var yes, also []string
	for _, t := range tags {
		if w := ws[t]; w != nil {
			yes = append(yes, w.OrderYes...)
			also = append(also, w.OrderYesAlso...)
		}
	}
	// The longest polite words first ("thank you" before "thank").
	slices.SortStableFunc(also, func(a, b string) int { return len(b) - len(a) })
	for range 4 {
		if slices.Contains(yes, f) {
			return true
		}
		cut := false
		for _, a := range also {
			if rest, ok := strings.CutPrefix(f, a+" "); ok {
				f, cut = rest, true
				break
			}
			if rest, ok := strings.CutSuffix(f, " "+a); ok {
				f, cut = rest, true
				break
			}
		}
		if !cut {
			return false
		}
	}
	return slices.Contains(yes, f)
}

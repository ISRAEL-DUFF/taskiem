package lang

import (
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// What native speakers check outside this repository (docs/languages.md):
// Taskiem's staff download a language as rows, a native speaker says which
// are right and writes better words for the rest, and what comes back is
// kept in the database and used here in place of the embedded text. A word
// list is one row, its words a line each, under "words." and its place in
// intents/<language>.json: "words.phrases.help".

// Checked is one text a native speaker checked.
type Checked struct {
	Language Tag
	ID       string
	Text     string
	// English is what it was checked against: a message whose English
	// changed since is a draft again.
	English  string
	Reviewer string
	On       time.Time
}

// Row is one text for a native speaker to check.
type Row struct {
	ID       string
	Where    string // where it is sent, or what the words are for
	English  string
	Text     string
	Reviewed bool
	// Changed is that it was reviewed, and its English changed since.
	Changed bool
}

const listPrefix = "words."

// IsList reports whether id is a word list, not a message.
func IsList(id string) bool { return strings.HasPrefix(id, listPrefix) }

// reviewed is what native speakers checked, by language and id: the lists
// they checked, and the messages whose English changed since.
type reviewState struct {
	lists   map[Tag]map[string]bool
	changed map[Tag]map[string]bool
}

var (
	reviewMu sync.Mutex // one Use at a time
	stateMu  sync.RWMutex
	state    reviewState
)

// Use puts what native speakers checked in place of the embedded texts, for
// everything that asks Default or the word lists after it: all of it, each
// time. A text that no longer fits (its message is gone, its English
// changed, it breaks a rule of CheckText) is left out, so what is sent is
// never worse than the embedded one; those are what it returns.
func Use(list []Checked) ([]Left, error) {
	reviewMu.Lock()
	defer reviewMu.Unlock()
	old := Default()
	if _, err := LoadWords(); err != nil {
		return nil, err
	}
	c, err := Load()
	if err != nil {
		return nil, err
	}
	var left []Left
	leave := func(x Checked, why string) { left = append(left, Left{x.Language, x.ID, why}) }
	wanted := map[Tag][]ListText{}
	for _, x := range list {
		if IsList(x.ID) {
			wanted[x.Language] = append(wanted[x.Language], ListText{x.ID, x.Text})
		}
	}
	wrong := map[Tag]map[string]string{}
	for t, ls := range wanted {
		// The same ones left out whatever order they were read in.
		slices.SortFunc(ls, func(a, b ListText) int { return strings.Compare(a.ID, b.ID) })
		wrong[t] = CheckLists(t, nil, ls)
	}
	st := reviewState{lists: map[Tag]map[string]bool{}, changed: map[Tag]map[string]bool{}}
	lists := map[Tag]map[string][]string{}
	by := map[Tag][]string{}
	for _, x := range list {
		f := c.files[x.Language]
		if f == nil || x.Language == EN {
			continue
		}
		if IsList(x.ID) {
			if why := wrong[x.Language][x.ID]; why != "" {
				leave(x, why)
				continue
			}
			if lists[x.Language] == nil {
				lists[x.Language], st.lists[x.Language] = map[string][]string{}, map[string]bool{}
			}
			lists[x.Language][strings.TrimPrefix(x.ID, listPrefix)] = Lines(x.Text)
			st.lists[x.Language][x.ID] = true
		} else {
			en, ok := c.files[EN].Messages[x.ID]
			if !ok {
				leave(x, "Taskiem no longer sends this")
				continue
			}
			if en.Text != x.English {
				if st.changed[x.Language] == nil {
					st.changed[x.Language] = map[string]bool{}
				}
				st.changed[x.Language][x.ID] = true
				leave(x, "its English changed since it was checked")
				continue
			}
			if why := checkMessage(x.ID, en.Text, "", x.Text); why != "" {
				leave(x, why)
				continue
			}
			e := f.Messages[x.ID]
			e.Text, e.Reviewed, e.Same = x.Text, true, x.Text == en.Text
			f.Messages[x.ID] = e
		}
		if who := x.Reviewer + ", " + x.On.Format(time.DateOnly); !slices.Contains(by[x.Language], who) {
			by[x.Language] = append(by[x.Language], who)
		}
	}
	for t, f := range c.files {
		f.Reviewers = append(f.Reviewers, by[t]...)
		f.Reviewed = f.Reviewed || !slices.ContainsFunc(slices.Collect(maps.Values(f.Messages)), func(e Entry) bool { return !e.Reviewed })
	}
	ws, err := readWords(func(name string, raw []byte) ([]byte, error) {
		mine := lists[Tag(strings.TrimSuffix(name, ".json"))]
		if len(mine) == 0 {
			return raw, nil
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, err
		}
		for id, words := range mine {
			group, key, nested := strings.Cut(id, ".")
			if !nested {
				doc[group] = words
			} else if m, ok := doc[group].(map[string]any); ok {
				m[key] = words
			}
		}
		return json.Marshal(doc)
	})
	if err != nil {
		return nil, err
	}
	old.mu.Lock()
	c.onMissing, c.missing = old.onMissing, maps.Clone(old.missing)
	old.mu.Unlock()
	stateMu.Lock()
	state = st
	stateMu.Unlock()
	words.Store(&ws)
	defaultCat.Store(c)
	return left, nil
}

// Left is a text native speakers checked that Use left out, and why.
type Left struct {
	Language Tag
	ID, Why  string
}

// Lines are a word list's words from its text: a line each.
func Lines(text string) []string {
	var out []string
	for l := range strings.SplitSeq(text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// rawLists are a language's embedded word lists as they are written, by id
// without "words.", and whether the whole file is reviewed.
func rawLists(t Tag) (map[string][]string, bool, error) {
	raw, err := intentFiles.ReadFile(path.Join("intents", string(t)+".json"))
	if err != nil {
		return nil, false, err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, false, err
	}
	strs := func(v any) (out []string, ok bool) {
		l, ok := v.([]any)
		for _, x := range l {
			if s, is := x.(string); is {
				out = append(out, s)
			}
		}
		return out, ok
	}
	out := map[string][]string{}
	for k, v := range doc {
		if l, ok := strs(v); ok {
			out[k] = l
		} else if m, ok := v.(map[string]any); ok {
			for sub, v := range m {
				if l, ok := strs(v); ok {
					out[k+"."+sub] = l
				}
			}
		}
	}
	done, _ := doc["reviewed"].(bool)
	return out, done, nil
}

// Rows are every text of a language for a native speaker to check: what
// customers are sent first, then the rest, then the word lists. used is what
// Use was last given, whose lists are shown as they were written.
func Rows(t Tag, used []Checked) ([]Row, error) {
	c := Default()
	f := c.files[t]
	if f == nil || t == EN {
		return nil, fmt.Errorf("lang: no translation called %q", t)
	}
	stateMu.RLock()
	st := state
	stateMu.RUnlock()
	ids := c.IDs()
	slices.SortStableFunc(ids, func(a, b string) int { return place(a) - place(b) })
	out := make([]Row, 0, len(ids)+80)
	for _, id := range ids {
		en, e := c.files[EN].Messages[id], f.Messages[id]
		r := Row{ID: id, Where: where(id, en.Context), English: en.Text, Text: e.Text, Reviewed: e.Reviewed, Changed: st.changed[t][id]}
		out = append(out, r)
	}
	mine, done, err := rawLists(t)
	if err != nil {
		return nil, err
	}
	en, _, err := rawLists(EN)
	if err != nil {
		return nil, err
	}
	for _, x := range used {
		if x.Language == t && IsList(x.ID) && st.lists[t][x.ID] {
			mine[strings.TrimPrefix(x.ID, listPrefix)] = Lines(x.Text)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(mine)) {
		group, key, _ := strings.Cut(id, ".")
		what := cmpOr(listKeys[key], strings.ReplaceAll(key, "_", " "))
		r := Row{ID: listPrefix + id, Where: strings.ReplaceAll(listGroups[group], "{x}", what) + " One on each line.", Text: strings.Join(mine[id], "\n"), Reviewed: done || st.lists[t][listPrefix+id]}
		if r.English = strings.Join(en[id], "\n"); r.English == "" {
			r.English = "(" + cmpOr(what, "no such words in English") + ")"
		}
		out = append(out, r)
	}
	return out, nil
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// first are the messages a business's customers get, in the order they are
// worth checking.
var first = []string{"customer.", "order.", "receipt.", "invoice.", "link.", "button.", "ussd.", "sms.", "signup.", "menu.", "chat.", "wa.", "money.", "you.", "bill."}

func place(id string) int {
	if i := slices.IndexFunc(first, func(p string) bool { return strings.HasPrefix(id, p) }); i >= 0 {
		return i
	}
	return len(first)
}

const (
	buttonMax = 20 // WhatsApp cuts the rest
	slackMax  = 75
	screenMax = 160
	textMax   = 2000
	listMax   = 60 // words in a list
	wordMax   = 60 // letters in one
)

// Buttons are the messages under "button." and these: a whole id, or what the
// ids of a group start with. TestEveryButtonIsKnown finds one left out.
var (
	buttonIDs = map[string]bool{
		"tg.join.code_button": true, "tg.join.email_button": true, "tg.join.new_button": true, "tg.join.owner_yes": true, "tg.join.owner_no": true, "tg.you.find": true,
		"terms.button": true, "slack.link.button": true, "menu.choose": true, "menu.more": true, "menu.all": true, "connect.form_cta": true,
		"payroll.staff.add_cta": true, "wa.explain.other": true, "wa.order_paid.cash": true, "wa.order_paid.transfer": true, "wa.own.cash": true, "wa.own.transfer": true,
		"wa.own.send": true, "wa.own.change_to": true, "wa.office.end_yes": true, "wa.office.in_an_hour": true, "wa.office.this_evening": true,
		"wa.office.tomorrow_morning": true, "wa.office.list_new": true, "wa.office.refund_yes": true,
		"tg.app.show": true, "tg.app.yes": true, "tg.app.no": true, "tg.app.not_now": true, "tg.app.again": true, "tg.app.look": true, "tg.app.receipt": true,
		"tg.app.agree": true, "tg.app.agree_to": true, "tg.app.not_agree": true, "tg.app.skip": true, "tg.app.undo": true, "tg.app.add_money": true, "tg.app.plan": true,
		"wa.app.open_taskiem": true, "wa.app.open_form": true, "wa.app.choose": true, "wa.app.more": true, "wa.app.see": true, "wa.app.go_on": true}
	buttonGroups = []string{"button.", "bill.button_", "customer.order_button_", "door.button_", "invite.button_", "link.button_", "order.link.button_", "payroll.button.",
		"rider.btn.", "signup.button_", "signup.tpl.", "supplier.btn.", "wa.explain.reason."}
	// Slack's alone, which holds more.
	slackButtons = map[string]bool{"invite.button_ask": true, "slack.install.button_separate": true, "slack.install.button_new": true}
)

// ButtonMax is how many letters a message has room for as a button's words;
// 0 when it is not a button's.
func ButtonMax(id string) int {
	switch {
	case slackButtons[id]:
		return slackMax
	case buttonIDs[id] || slices.ContainsFunc(buttonGroups, func(p string) bool { return strings.HasPrefix(id, p) }):
		return buttonMax
	}
	return 0
}

func onScreen(id string) bool {
	return strings.HasPrefix(id, "ussd.") || strings.HasPrefix(id, "sms.")
}

func where(id, context string) string {
	if context != "" {
		r, n := utf8.DecodeRuneInString(context)
		context = string(unicode.ToUpper(r)) + context[n:]
	}
	n := ButtonMax(id)
	switch {
	case n > 0:
		return fmt.Sprintf("A button, up to %d letters. %s", n, context)
	case onScreen(id):
		return fmt.Sprintf("A text message or a phone screen, up to %d letters. %s", screenMax, context)
	}
	return context
}

var listGroups = map[string]string{
	"phrases":        "Whole messages people send that mean: {x}.",
	"prefixes":       "What a message starts with when it means: {x}. What it is about comes after.",
	"fillers":        "Polite words people put before a request.",
	"markers":        "Words that show a message is in this language. Not words English or the other languages have.",
	"for_words":      "The word for “for” in an invoice or an expense.",
	"treat":          "What people answer when Taskiem asks what to do with something they bought: {x}.",
	"money_in":       "What people say money that came in was: {x}.",
	"money_in_lead":  "What people say before it: “that was”, “it was”.",
	"topics":         "Words a message about this has: {x}.",
	"you":            "Whole messages people send about their own wallet: {x}.",
	"you_pay":        "What a message starts with when people pay from their own wallet: {x}.",
	"order_yes":      "Whole messages a customer sends to confirm an order.",
	"order_yes_also": "Words that may come before or after it: “please”, “thank you”.",
	"my_orders":      "Whole messages a customer sends to see their own orders and receipts.",
}

var listKeys = map[string]string{
	"help": "what can Taskiem do", "status": "how are things, what failed", "approvals": "what waits for my yes", "cancel": "stop, forget it", "yes": "yes, do it", "no": "no, do not",
	"switch": "go to another business", "run": "start a workflow", "build": "make a workflow", "language": "change the language", "tables": "show my tables", "add": "add to a table",
	"find": "find in a table", "new_table": "make a table", "publish": "put a workflow live", "make_page": "make my shop page", "my_page": "show my shop page", "orders": "show the orders",
	"open_shop": "open the shop", "close_shop": "close the shop", "qr": "show my shop's QR code", "signup": "I want to open an account", "person": "I want to talk to a person", "plan": "which plan am I on",
	"fronts": "show my shops and counters", "add_front": "add a shop or a counter", "front_on": "turn a shop or a counter on", "front_off": "turn a shop or a counter off", "sell_on_page": "make a page for one product",
	"order_ready": "an order is ready", "order_delivered": "an order was delivered", "invoice": "make an invoice", "expense": "I spent money", "cash_in": "cash came in", "cash_out": "cash went out",
	"sold": "I sold something", "received": "goods came in from a supplier", "count": "I counted the stock", "stock": "how much is left", "take_off": "take goods off the stock (spoilt, lost)",
	"connect": "connect a service", "invite": "invite someone", "change_row": "change a row", "delete_row": "delete a row",
	"record": "only write it down", "track": "keep track of it", "another": "another label", "no_label": "no label",
	"owner_money": "my own money I put in", "loan": "a loan", "own_transfer": "moved from another account of ours", "sale": "a sale", "not_ours": "a mistake, not ours", "not_for_invoice": "not for an invoice",
	"balance": "how much do I have", "account_number": "what is my account number", "skip_payment": "skip this payment, do not take it", "pay_share": "pay my share to someone", "pay_order": "pay for an order",
	"page": "the shop page", "buying": "buying and suppliers", "pay": "paying someone", "owe": "who owes whom", "lists": "lists and tables", "auto": "reminders and things done by themselves",
	"smarto": "smartos (saved shortcuts)", "saved": "things saved to use again", "school": "school, students and parents", "account": "the account and its settings",
}

// CheckText says in plain words what is wrong with a language's text for
// id, or "" when it can be used. A word list is checked by itself: CheckLists
// checks it beside the others.
func CheckText(t Tag, id, text string) string {
	c := Default()
	if IsList(id) {
		return checkList(t, strings.TrimPrefix(id, listPrefix), text)
	}
	en, ok := c.files[EN].Messages[id]
	f := c.files[t]
	if !ok || f == nil {
		return "Taskiem no longer sends this"
	}
	return checkMessage(id, en.Text, f.Messages[id].Text, text)
}

// checkMessage checks a message's text. now is the words it takes the place
// of: a word to type that both they and English have in *stars* stays.
func checkMessage(id, en, now, text string) string {
	button := ButtonMax(id)
	switch n := utf8.RuneCountInString(text); {
	case strings.TrimSpace(text) == "":
		return "it has no words"
	case !clean(text):
		return "it has letters that did not survive being saved, or that nobody can see: save the sheet as Excel (.xlsx) and load that"
	case n > textMax:
		return fmt.Sprintf("it is longer than %d letters", textMax)
	case button > 0 && n > button:
		return fmt.Sprintf("a button holds %d letters, and this has %d", button, n)
	}
	want, have := Placeholders(en), Placeholders(text)
	for _, p := range want {
		if !slices.Contains(have, p) {
			return p + " is missing: Taskiem puts the real value there, so keep it as it is in English"
		}
	}
	for _, p := range have {
		if !slices.Contains(want, p) {
			return p + " is not in the English: Taskiem would send it as it is"
		}
	}
	if strings.Count(text, "{") != strings.Count(en, "{") && len(want) == 0 || strings.ContainsAny(placeholderRe.ReplaceAllString(text, ""), "{}") {
		return "a { or a } is out of place: keep words such as {name} as they are in English"
	}
	if onScreen(id) {
		a := ASCII(strings.ReplaceAll(text, "{reference}", "ABCDEF12"))
		if len(a) > screenMax {
			return fmt.Sprintf("a text message holds %d letters, and this has %d", screenMax, len(a))
		}
		if strings.ContainsFunc(a, func(r rune) bool { return r < 0x20 || r > 0x7e }) {
			return "a text message cannot carry some of its signs"
		}
	}
	if strings.Count(text, "*")%2 != strings.Count(en, "*")%2 {
		return "a * is missing: a word to type stands between two of them, as in *help*"
	}
	keep := stars(en)
	for _, w := range stars(now) {
		if slices.Contains(keep, w) && !strings.Contains(text, "*"+w+"*") {
			return "*" + w + "* is missing: people type it as it is, in every language"
		}
	}
	return ""
}

// stars are the words between two *, which people are shown in bold.
func stars(s string) (out []string) {
	parts := strings.Split(s, "*")
	for i := 1; i+1 < len(parts); i += 2 {
		if parts[i] != "" && !strings.ContainsAny(parts[i], "{\n") {
			out = append(out, parts[i])
		}
	}
	return out
}

// clean reports whether a text came through as it was written.
func clean(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool {
		return r == utf8.RuneError || unicode.IsControl(r) && r != '\n' || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
	})
}

// ListText is a word list as someone wants it.
type ListText struct{ ID, Text string }

// CheckLists says what is wrong with new word lists, by id: each by itself,
// and beside the others as they would all stand together, so a word can move
// from one list to another. stands are those standing now (id to text); nil is
// the embedded ones. Of two that add one word, the later is wrong.
func CheckLists(t Tag, stands map[string]string, lists []ListText) map[string]string {
	wrong := map[string]string{}
	first, _, err := rawLists(t)
	if err != nil {
		for _, l := range lists {
			wrong[l.ID] = "Taskiem has no words for this language"
		}
		return wrong
	}
	had, final := map[string][]string{}, map[string][]string{}
	for id, ws := range first {
		had[listPrefix+id] = foldAll(ws)
	}
	for id := range had {
		final[id] = had[id]
		if s, ok := stands[id]; ok {
			final[id] = foldAll(Lines(s))
		}
	}
	base := maps.Clone(final)
	for _, l := range lists {
		if why := checkList(t, strings.TrimPrefix(l.ID, listPrefix), l.Text); why != "" {
			wrong[l.ID] = why
		} else {
			final[l.ID] = foldAll(Lines(l.Text))
		}
	}
	// A few words start two requests on purpose, told apart by what follows:
	// those both lists had from the start stay. A list that had the word keeps
	// it before one that adds it does.
	clash := func(l ListText, keeps bool) string {
		group, _, _ := strings.Cut(strings.TrimPrefix(l.ID, listPrefix), ".")
		if group != "phrases" && group != "prefixes" {
			return ""
		}
		for _, w := range Lines(l.Text) {
			f := Fold(w)
			mine := slices.Contains(had[l.ID], f)
			if mine != keeps {
				continue
			}
			for _, id := range slices.Sorted(maps.Keys(final)) {
				if id != l.ID && strings.HasPrefix(id, listPrefix+group+".") && slices.Contains(final[id], f) && (!mine || !slices.Contains(had[id], f)) {
					key := strings.TrimPrefix(id, listPrefix+group+".")
					return fmt.Sprintf("“%s” is one of the words for “%s” already", w, cmpOr(listKeys[key], key))
				}
			}
		}
		return ""
	}
	// One at a time: what stands in the place of one left out may have a word
	// another adds.
	next := func() bool {
		for _, keeps := range []bool{false, true} {
			for _, l := range slices.Backward(lists) {
				if wrong[l.ID] != "" {
					continue
				}
				if why := clash(l, keeps); why != "" {
					wrong[l.ID], final[l.ID] = why, base[l.ID]
					return true
				}
			}
		}
		return false
	}
	for next() {
	}
	return wrong
}

// checkList checks a word list by itself: words Taskiem can match, that mean
// nothing else in English. Beside the language's other lists: CheckLists.
func checkList(t Tag, id, text string) string {
	mine, _, err := rawLists(t)
	if err != nil {
		return "Taskiem has no words for this language"
	}
	if _, ok := mine[id]; !ok {
		return "Taskiem no longer uses this list"
	}
	list := Lines(text)
	switch {
	case !clean(text):
		return "it has letters that did not survive being saved, or that nobody can see: save the sheet as Excel (.xlsx) and load that"
	case len(list) == 0:
		return "it has no words: write one on each line"
	case len(list) > listMax:
		return fmt.Sprintf("it has more than %d lines", listMax)
	}
	group, key, _ := strings.Cut(id, ".")
	for _, w := range list {
		switch {
		case Fold(w) == "":
			return fmt.Sprintf("“%s” has no letters", w)
		case utf8.RuneCountInString(w) > wordMax:
			return fmt.Sprintf("“%s…” is longer than %d letters: write one on each line", string([]rune(w)[:20]), wordMax)
		case strings.ContainsAny(w, ",;|{}*"):
			return fmt.Sprintf("“%s”: write one on each line, with no commas or signs", w)
		}
		if group == "phrases" {
			if m, ok := MatchIntent(w, []Tag{EN}); ok && m.Intent != Intent(key) {
				return fmt.Sprintf("“%s” means “%s” in English already", w, cmpOr(listKeys[string(m.Intent)], string(m.Intent)))
			}
		}
	}
	return ""
}

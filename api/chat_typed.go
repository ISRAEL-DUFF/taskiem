package api

// A command typed in full counts toward "most used" (docs/spec/chat-menus.md
// §6.1): a row pressed, an action the model picked and a command the person
// typed are each a use, counted per person and business by day
// (chat_action_uses). Which action a typed command is comes from the
// catalogue itself: each action's command, as its Make writes it from its
// values, read back as a pattern ("invoice {who} {amount} for {for}" is
// "invoice … … for …"), and the shortcut of one with no values. The words
// of the other languages count by their command (the word lists'
// intents). A message nothing read as a command (the model's, the menus',
// the short answer) is not a typed command and is not counted here.

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/israel-duff/taskiem/engine/lang"
)

// typedPattern is one way an action's command is typed.
type typedPattern struct {
	re *regexp.Regexp
	// literal is how much of the pattern is its own words: the more, the
	// surer ("order … to …" over "order …").
	literal int
	// fixed is how much of it is words of its own, a choice's left out:
	// "{do} {name}" ("show me …") has none.
	fixed int
	// lead: it starts with words of its own ("invoice …"), not a value
	// ("{who} owes {amount}" matches any sentence with " owes ").
	lead bool
}

var (
	typedOnce     sync.Once
	typedPatterns map[string][]typedPattern
)

// typedSentinel marks a value inside a made command.
const typedSentinel = "\x00"

// typedPatternsOf are the patterns of the catalogue's commands, by action
// id, made once. An action whose command has no words of its own (only
// values, as "@Tunde count the float" is) has none: it is counted where
// its command is read (staff_tasks.go).
func typedPatternsOf() map[string][]typedPattern {
	typedOnce.Do(func() {
		typedPatterns = map[string][]typedPattern{}
		for _, a := range chatActions {
			if a.Make == nil {
				if a.Shortcut != "" && len(a.Fields) == 0 && !strings.HasPrefix(a.Shortcut, "/") {
					cmd := normalizeCommand(a.Shortcut)
					typedPatterns[a.ID] = []typedPattern{{regexp.MustCompile(`^` + regexp.QuoteMeta(cmd) + `$`), len(cmd), len(cmd), true}}
				}
				continue
			}
			// With every value, then with the optional ones left out, the
			// last first.
			for with := optionalFields(a); with >= 0; with-- {
				if with == 0 && (a.ID == "pay.person" || a.ID == "pay.account") {
					// "send 20k to @ada gtbank for baby snacks" is not all a
					// name: a payment's own reading does it (understoodAtOnce).
					break
				}
				v := typedShape(a, with)
				if p, ok := typedPatternOf(a, a.Make(v)); ok {
					typedPatterns[a.ID] = append(typedPatterns[a.ID], p)
				}
			}
		}
	})
	return typedPatterns
}

// optionalFields is how many of an action's values may be left out.
func optionalFields(a chatAction) int {
	n := 0
	for _, fl := range a.Fields {
		if fl.Optional {
			n++
		}
	}
	return n
}

// typedShape are an action's values as sentinels, with only the first
// `with` of those that may be left out.
func typedShape(a chatAction, with int) map[string]string {
	v := map[string]string{}
	for _, fl := range a.Fields {
		if fl.Optional {
			if with == 0 {
				continue
			}
			with--
		}
		v[fl.Key] = typedSentinel + fl.Key + typedSentinel
	}
	return v
}

// typedShapes are an action's values as typedShape gives them, all that
// may be left out first; and before the last of them, one with only what
// is taken when said (chatField.Said): "Ada owes 5,000 by 5pm" says no for.
func typedShapes(a chatAction) []map[string]string {
	var out []map[string]string
	n := optionalFields(a)
	for with := n; with >= 0; with-- {
		out = append(out, typedShape(a, with))
	}
	if n > 1 && slices.ContainsFunc(a.Fields, func(f chatField) bool { return f.Said }) {
		v := typedShape(a, 0)
		for _, f := range a.Fields {
			if f.Said {
				v[f.Key] = typedSentinel + f.Key + typedSentinel
			}
		}
		out = slices.Insert(out, len(out)-1, v)
	}
	return out
}

// typedPatternOf reads a command made with sentinels back as a pattern.
func typedPatternOf(a chatAction, made string) (typedPattern, bool) {
	parts := strings.Split(strings.ToLower(made), typedSentinel)
	var b strings.Builder
	literal, fixed := 0, 0
	for i, part := range parts {
		if i%2 == 0 {
			b.WriteString(regexp.QuoteMeta(part))
			literal += len(strings.Trim(part, " @"))
			fixed += len(strings.Trim(part, " @"))
			continue
		}
		var fl chatField
		for _, x := range a.Fields {
			if x.Key == part {
				fl = x
			}
		}
		if fl.Kind == "choice" && len(fl.Choices) > 0 {
			quoted := make([]string, len(fl.Choices))
			shortest := 0
			for j, ch := range fl.Choices {
				quoted[j] = regexp.QuoteMeta(strings.ToLower(ch))
				if shortest == 0 || len(ch) < shortest {
					shortest = len(ch)
				}
			}
			b.WriteString(`(?:` + strings.Join(quoted, "|") + `)`)
			literal += shortest
			continue
		}
		b.WriteString(`\S.*?`)
	}
	// Nothing of its own to know it by: not a pattern.
	if literal < 3 {
		return typedPattern{}, false
	}
	return typedPattern{regexp.MustCompile(`^` + b.String() + `$`), literal, fixed, strings.TrimSpace(strings.Trim(parts[0], "@")) != ""}, true
}

// typedIntentActions are the commands of the word lists in each language,
// as the action each does; arg is whether it takes words after it.
var typedIntentActions = map[lang.Intent]struct {
	id  string
	arg bool
}{
	lang.IntentInvoice: {"money.invoice", true}, lang.IntentExpense: {"money.spent", true},
	lang.IntentCashIn: {"money.cash", true}, lang.IntentCashOut: {"money.cash", true},
	lang.IntentSold: {"sales.sell", true}, lang.IntentCount: {"stock.count", false},
	lang.IntentTakeOff: {"stock.adjust", true}, lang.IntentReceived: {"buying.got", true},
	lang.IntentOrders: {"orders.open", false}, lang.IntentMyPage: {"page.see", false},
	lang.IntentOpenShop: {"page.shut", false}, lang.IntentCloseShop: {"page.shut", false},
	lang.IntentFronts: {"page.fronts", false}, lang.IntentReady: {"orders.move", true}, lang.IntentDelivered: {"orders.move", true},
	lang.IntentStatus: {"auto.status", false}, lang.IntentApprovals: {"staff.approvals", false},
	lang.IntentTables: {"lists.all", false}, lang.IntentFind: {"lists.find", true}, lang.IntentAdd: {"lists.add", true},
	lang.IntentNewTable: {"lists.new", false}, lang.IntentRun: {"auto.run", true}, lang.IntentBuild: {"auto.build", true},
	lang.IntentSwitch: {"account.switch", false}, lang.IntentLanguage: {"account.lang", false}, lang.IntentPlan: {"account.plan", false}, lang.IntentPerson: {"account.person", false},
}

// typedActionID is the action a message typed in full is the command of:
// the catalogue's patterns in English, the surest first; else the word
// lists' command in the person's language. "" when it is none.
func typedActionID(text string, m lang.Match, matched bool) string {
	cmd := normalizeCommand(text)
	if cmd == "" || strings.HasPrefix(cmd, "/") {
		return ""
	}
	best, score := "", 0
	for _, a := range chatActions {
		for _, p := range typedPatternsOf()[a.ID] {
			if p.literal > score && p.re.MatchString(cmd) {
				best, score = a.ID, p.literal
			}
		}
	}
	if best != "" {
		return best
	}
	if matched && m.Language != lang.EN {
		arg := strings.TrimSpace(m.Arg) != ""
		if m.Intent == lang.IntentStock {
			if arg {
				return "stock.one"
			}
			return "stock.low"
		}
		if x, ok := typedIntentActions[m.Intent]; ok && (arg || !x.arg) {
			return x.id
		}
	}
	return ""
}

// typedInFull reports whether a message is a catalogue's command typed
// in full, by a pattern that starts with words of its own ("who owes me",
// "order TK-A1B2C3 ready"). One made only of a choice and values ("{do}
// {name}": "show me the people owing me"), one that starts with a value
// ("{who} owes {amount}": "can you tell me if Ada owes anything"), and the
// actions whose values are the person's own words (typedFreeWords:
// "received …", "invoice …") are not: whole, those are
// wholeCommand's to say; else the model reads them first. "build …" is a
// command typed in full: its goal is the builder's to read.
func typedInFull(text string) bool {
	cmd := normalizeCommand(text)
	if cmd == "" {
		return false
	}
	for _, a := range chatActions {
		if typedFreeWords[a.ID] {
			continue
		}
		for _, p := range typedPatternsOf()[a.ID] {
			if p.fixed >= 3 && p.lead && p.re.MatchString(cmd) {
				return true
			}
		}
	}
	return false
}

// typedNumberRe is an amount or a count as a command writes one: digits
// with commas or a point, a naira sign before, k or m or naira after.
const typedNumberRe = `((?:₦|n|ngn)?\s?[0-9][0-9,.]*\s?(?:k|m|naira|ngn)?)`

// typedValues reads a catalogue command's values back out of it, by the
// command's own shape ("invoice {who} {amount}[ for {for}]" over "invoice
// ispend 1500 for ear cleaner"): what the model's command says, to be
// checked against the person's words before anything is taken. Nil when
// the command is not in its shape.
func typedValues(a chatAction, command string) map[string]string {
	if a.Make == nil {
		return nil
	}
	cmd := strings.Trim(strings.Join(strings.Fields(command), " "), " ?!.")
	// With all that may be left out, then without the last of them, then
	// the one before it: "send 5k to @chidi for a bill" has no note.
	for _, v := range typedShapes(a) {
		parts := strings.Split(a.Make(v), typedSentinel)
		kinds := map[string]string{}
		for _, fl := range a.Fields {
			kinds[fl.Key] = fl.Kind
		}
		var b strings.Builder
		var keys []string
		for i, part := range parts {
			if i%2 == 0 {
				b.WriteString(regexp.QuoteMeta(part))
				continue
			}
			// Money and numbers are numbers, so the words around them take
			// all theirs: "invoice Ada Obi 25,000" is Ada Obi, never Ada.
			switch kinds[part] {
			case "money", "number":
				b.WriteString(typedNumberRe)
			default:
				b.WriteString(`(.+?)`)
			}
			keys = append(keys, part)
		}
		re, err := regexp.Compile(`(?i)^` + b.String() + `$`)
		if err != nil {
			continue
		}
		if m := re.FindStringSubmatch(cmd); m != nil {
			out := map[string]string{}
			for i, k := range keys {
				out[k] = strings.TrimSpace(m[i+1])
			}
			return out
		}
	}
	return nil
}

// typedFreeWords are the catalogue's actions whose values are the
// person's own words, so their pattern fits nearly any sentence after its
// first word: an invoice, money spent or cashed, a sale, stock in or off,
// goods received, a debt, a payment, a reminder, a
// task, a row added, a reminder to a student's family, a Smarto opened by
// its name.
var typedFreeWords = map[string]bool{"money.invoice": true, "money.spent": true, "money.cash": true, "sales.sell": true, "stock.add": true,
	"stock.adjust": true, "buying.got": true, "owe.add": true, "owe.paid": true, "saved.remind": true, "staff.give": true,
	"lists.add": true, "school.remind": true, "smarto.open": true}

// typedUse is the action a message the person typed is the command of,
// when it is one they may use and nothing else has counted it: not a
// press, not the model's command, not read again inside this message.
func (s *Server) typedUse(ctx context.Context, c *chat, text string, m lang.Match, matched bool) (string, bool) {
	if c.typedSeen || c.understood || c.in.Reply != "" || c.p == nil {
		return "", false
	}
	c.typedSeen = true
	// Only a message that arrived with nothing waiting (or only a menu,
	// which a typed command lets go): in the middle of something, words are
	// its answer, not a command typed.
	if c.state != stateIdle && (c.data.Menu == nil || c.state != stateCollecting) {
		return "", false
	}
	id := typedActionID(text, m, matched)
	a, ok := chatActionByID(id)
	if !ok || !s.mayAct(c, s.chatAreas(ctx, c), a) {
		return "", false
	}
	return id, true
}

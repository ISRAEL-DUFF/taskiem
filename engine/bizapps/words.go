package bizapps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/wd"
)

// Words checks the words a workflow's answer shows a customer as a
// company's own system's are (ReadReply): words that ask for a secret are
// refused, and an account number beside banking words is held back. It has
// no limit of its own and changes nothing else, so that an answer drawn for
// years stays as it was (docs/spec/workflow-app-screens.md §4).
type Words struct {
	// Why is the first thing wrong, for the business: where the words are,
	// never what they say.
	Why string
}

// Say is words as they may be shown; at is where they are, in the
// business's own terms ("the title").
func (w *Words) Say(at, s string) string { return w.Beside(at, "", s) }

// Beside is a value as it may be shown beside its label.
func (w *Words) Beside(at, label, s string) string {
	// Read as cleanLine leaves it: a character nobody sees hides nothing.
	read := cleanLine(strings.TrimSpace(label + " " + s))
	if asksForCode(read) {
		if w.Why == "" {
			w.Why = at + " asks the customer for " + neverAsked
		}
		return ""
	}
	if holdAccount(read) == read {
		return s
	}
	for _, v := range []string{s, cleanLine(s)} {
		if held := digitsRe.ReplaceAllStringFunc(v, lastFour); held != v {
			return held
		}
	}
	return s // the number is in the label, which is checked by itself
}

// AnswerProblems are why a customers' tool's answer cannot be published as
// it is written: fixed words that ask for a secret, or that are longer
// than a card shows. What an expression gives is only known at a run, and
// is checked then (Words). Versions already live are not held to this.
func AnswerProblems(doc []byte) []Problem {
	var d struct {
		Tool *wd.Tool `json:"tool"`
	}
	if json.Unmarshal(doc, &d) != nil || d.Tool == nil || d.Tool.Answer == nil || d.Tool.Audience() == wd.ToolForMembers {
		return nil
	}
	a := d.Tool.Answer
	var out []Problem
	say := func(path, what, s string, most int) {
		if s == "" || strings.HasPrefix(s, "=") {
			return
		}
		if asksForCode(cleanLine(s)) {
			out = append(out, Problem{Path: "/tool/answer" + path, Message: what + " asks the customer for " + neverAsked + ". Customers are never shown that: change the words."})
		} else if n := utf8.RuneCountInString(s); most > 0 && n > most {
			out = append(out, Problem{Path: "/tool/answer" + path, Message: fmt.Sprintf("%s has %d letters and a customer's card shows %d: shorten it.", what, n, most)})
		}
	}
	state := func(path, what string, x *wd.AnswerState) {
		if x != nil {
			say(path, what, x.Text, maxLabel)
		}
	}
	say("/text", "The answer", a.Text, 0)
	say("/title", "The title", a.Title, maxTitle)
	say("/ref", "The reference", a.Ref, maxLine)
	state("/state/text", "The state", a.State)
	for i, l := range a.Lines {
		at, what := fmt.Sprintf("/lines/%d", i), fmt.Sprintf("Line %d", i+1)
		say(at+"/label", what, l.Label, 0)
		if !strings.HasPrefix(l.Value, "=") && asksForCode(cleanLine(l.Label+" "+l.Value)) && !asksForCode(cleanLine(l.Value)) && !asksForCode(cleanLine(l.Label)) {
			say(at+"/value", what, l.Label+" "+l.Value, 0)
		} else {
			say(at+"/value", what, l.Value, maxValue)
		}
	}
	if a.Item != nil {
		say("/item/title", "A row's title", a.Item.Title, maxLine)
		say("/item/sub", "A row's second line", a.Item.Sub, maxLine)
		state("/item/state/text", "A row's state", a.Item.State)
	}
	say("/empty", "What it says when there is nothing", a.Empty, 0)
	for _, bs := range []struct {
		at string
		in []wd.Button
	}{{"/buttons", a.Buttons}, {"/actions", a.Actions}} {
		for i, b := range bs.in {
			say(fmt.Sprintf("%s/%d/label", bs.at, i), fmt.Sprintf("Button %d", i+1), b.Label, 0)
		}
	}
	return out
}

// partRe is where in an answer something is, as the contract says it, and
// partWords how a business that writes no code is told.
var (
	partRe    = regexp.MustCompile(`answer\.(tiles|steps|people|pairs)\[(\d+)\](?:\.\w+)?`)
	partWords = map[string]string{"tiles": "figure", "steps": "step", "people": "person", "pairs": "line"}
)

// Fit holds an answer Taskiem drew from a workflow to what a company's own
// system's answer is held to, its buttons aside: names cut where they are
// too long, a figure never. why is what does not fit, and the answer is
// then not for showing.
func Fit(in Answer) (out *Answer, why string) {
	buttons := in.Buttons
	in.Buttons = nil
	r := reader{}
	r.answer(&in)
	if r.wrong != "" {
		return nil, partRe.ReplaceAllStringFunc(r.wrong, func(at string) string {
			m := partRe.FindStringSubmatch(at)
			n, _ := strconv.Atoi(m[2])
			return partWords[m[1]] + " " + strconv.Itoa(n+1)
		})
	}
	in.Buttons = buttons
	return &in, ""
}

package bizapps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/phone"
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
	return answerProblems(d.Tool.Answer, "/tool/answer", "")
}

// answerProblems is AnswerProblems of an answer at a path; of is which part
// of a longer one it is, in words.
func answerProblems(a *wd.Answer, at, of string) []Problem {
	var out []Problem
	say := func(path, what, s string, most int) {
		if s == "" || strings.HasPrefix(s, "=") {
			return
		}
		if of != "" {
			what = of + ": " + strings.ToLower(what[:1]) + what[1:]
		}
		if asksForCode(cleanLine(s)) {
			out = append(out, Problem{Path: at + path, Message: what + " asks the customer for " + neverAsked + ". Customers are never shown that: change the words."})
		} else if n := utf8.RuneCountInString(s); most > 0 && n > most {
			out = append(out, Problem{Path: at + path, Message: fmt.Sprintf("%s has %d letters and a customer's card shows %d: shorten it.", what, n, most)})
		}
	}
	state := func(path, what string, x *wd.AnswerState) {
		if x != nil {
			say(path, what, x.Text, maxLabel)
		}
	}
	lines := func(path string, in []wd.AnswerLine) {
		for i, l := range in {
			here, what := fmt.Sprintf("%s/%d", path, i), fmt.Sprintf("Line %d", i+1)
			say(here+"/label", what, l.Label, 0)
			if !strings.HasPrefix(l.Value, "=") && asksForCode(cleanLine(l.Label+" "+l.Value)) && !asksForCode(cleanLine(l.Value)) && !asksForCode(cleanLine(l.Label)) {
				say(here+"/value", what, l.Label+" "+l.Value, 0)
			} else {
				say(here+"/value", what, l.Value, maxValue)
			}
		}
	}
	var buttons func(path string, in []wd.Button)
	buttons = func(path string, in []wd.Button) {
		for i, b := range in {
			here, what := fmt.Sprintf("%s/%d", path, i), fmt.Sprintf("Button %d", i+1)
			say(here+"/label", what, b.Label, 0)
			if b.Call != "" && !strings.HasPrefix(b.Call, "=") {
				if _, err := phone.Normalise(b.Call); err != nil {
					out = append(out, Problem{Path: at + here + "/call", Message: what + " calls something that is not a phone number: write it with its first 0, or with its country code."})
				}
			}
			if x := b.Share; x != nil {
				say(here+"/share/title", "The shared card's title", x.Title, maxTitle)
				say(here+"/share/sub", "The words on the shared card", x.Sub, maxLine)
				lines(here+"/share/lines", x.Lines)
				buttons(here+"/share/buttons", x.Buttons)
			}
		}
	}
	say("/text", "The answer", a.Text, 0)
	say("/title", "The title", a.Title, maxTitle)
	say("/ref", "The reference", a.Ref, maxLine)
	state("/state/text", "The state", a.State)
	lines("/lines", a.Lines)
	if a.Item != nil {
		say("/item/title", "A row's title", a.Item.Title, maxLine)
		say("/item/sub", "A row's second line", a.Item.Sub, maxLine)
		say("/item/name", "A person's name", a.Item.Name, maxTitle)
		state("/item/state/text", "A row's state", a.Item.State)
	}
	for i, x := range a.Stages {
		say(fmt.Sprintf("/stages/%d", i), fmt.Sprintf("Step %d", i+1), x, maxLine)
	}
	for i, x := range a.Tiles {
		here, what := fmt.Sprintf("/tiles/%d", i), fmt.Sprintf("Figure %d", i+1)
		say(here+"/label", what, x.Label, maxLabel)
		say(here+"/value", what, x.Value, maxValue)
		say(here+"/sub", what, x.Sub, maxTitle)
	}
	say("/empty", "What it says when there is nothing", a.Empty, 0)
	buttons("/buttons", a.Buttons)
	buttons("/actions", a.Actions)
	if a.Photo != nil {
		say("/photo/words", "What the photo shows", a.Photo.Words, maxLine)
	}
	if f := a.Full; f != nil {
		say("/full/title", "The longer answer's title", f.Title, maxTitle)
		say("/full/sub", "The words under the longer answer's title", f.Sub, maxLine)
		for i := range f.Sections {
			out = append(out, answerProblems(&f.Sections[i], fmt.Sprintf("%s/full/sections/%d", at, i), fmt.Sprintf("Part %d of the longer answer", i+1))...)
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
// system's answer is held to, its buttons and photo aside: names cut where
// they are too long, a figure never. why is what does not fit, and the
// answer is then not for showing. section: a part of a longer answer, which
// may have no title. staff: for the business's own people, who may be told
// of a BVN to check or an account to pay.
func Fit(in Answer, section, staff bool) (out *Answer, why string) {
	buttons, photo := in.Buttons, in.Photo
	in.Buttons, in.Photo = nil, nil
	r := reader{section: section, staff: staff}
	r.answer(&in)
	if r.wrong != "" {
		return nil, inPlainParts(r.wrong)
	}
	in.Buttons, in.Photo = buttons, photo
	return &in, ""
}

// inPlainParts is what is wrong with an answer, its parts as a business
// that writes no code is told them.
func inPlainParts(wrong string) string {
	return partRe.ReplaceAllStringFunc(wrong, func(at string) string {
		m := partRe.FindStringSubmatch(at)
		n, _ := strconv.Atoi(m[2])
		return partWords[m[1]] + " " + strconv.Itoa(n+1)
	})
}

// FitPhoto is a photo of a workflow's answer, its words as long as shown.
func FitPhoto(link, words string, staff bool) *Photo {
	r := reader{staff: staff}
	if words = r.text("its photo's words", words, maxLine, true); r.wrong != "" {
		return nil
	}
	return &Photo{Link: link, Words: words}
}

// FitHead is the title of a workflow's longer answer and the words under
// it, as long as shown.
func FitHead(title, sub string, staff bool) (string, string) {
	r := reader{staff: staff}
	return r.text("its title", title, maxTitle, false), r.text("its words", sub, maxLine, false)
}

// FitButton is a workflow's button that starts no command, held to what a
// company's own system's is: links are the web hosts the business proved
// are its own. why is what it does wrong, for the business.
func FitButton(b Button, doc *Document, links []string, staff bool) (out *Button, why string) {
	switch {
	case b.Call != "":
		if _, err := phone.Normalise(b.Call); err != nil {
			return nil, "what it calls is not a phone number"
		}
	case b.Link != "":
		if !ownLink(b.Link, links) {
			return nil, "the page it opens is not on a website you have proved is yours"
		}
	}
	r := reader{doc: doc, links: links, staff: staff}
	bs := r.buttons("the button", []Button{b})
	if r.wrong != "" || len(bs) != 1 {
		return nil, inPlainParts(strings.NewReplacer("the button[0].share.", "its card's ", "the button[0].", "its ").Replace(r.wrong))
	}
	return &bs[0], ""
}

// OwnLink reports whether link is a whole https page on one of hosts, or on
// a name under one.
func OwnLink(link string, hosts []string) bool { return ownLink(link, hosts) }

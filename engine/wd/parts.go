package wd

import (
	"fmt"
	"net/url"
	"strings"
)

// What any answer may have beside its screen
// (docs/spec/workflow-app-screens.md §3, decision 0102): a photo over it, a
// longer answer on a page of its own, and buttons that call, open a page or
// give a card to share. A value that is not known leaves its part out;
// whether a page or a photo is the business's own is the API's to say.

// AnswerPhoto is a picture over an answer: Value is where it is (a page's
// address on the business's own website, or a photo it keeps in Taskiem, as
// a table gives it), Words what it shows, for who cannot see it.
type AnswerPhoto struct {
	Value string `json:"value"`
	Words string `json:"words"`
}

// AnswerFull is the longer answer a person opens: a few answers one under
// another, none with a longer one of its own.
type AnswerFull struct {
	Title    string   `json:"title"`
	Sub      string   `json:"sub,omitempty"`
	Sections []Answer `json:"sections"`
}

// AnswerShare is a card the person may send in one of their own chats, its
// buttons each a tool or a page.
type AnswerShare struct {
	Title    string          `json:"title"`
	Sub      string          `json:"sub,omitempty"`
	Lines    []AnswerLine    `json:"lines,omitempty"`
	Progress *AnswerProgress `json:"progress,omitempty"`
	Buttons  []Button        `json:"buttons"`
}

// AnswerProgress is how far along something is: two numbers, in kobo with
// Money.
type AnswerProgress struct {
	Value  string `json:"value"`
	Target string `json:"target"`
	Money  bool   `json:"money,omitempty"`
}

// DrawnPhoto is a photo's address and its words.
type DrawnPhoto struct {
	Link  string `json:"link"`
	Words string `json:"words"`
}

// DrawnFull is a longer answer, drawn.
type DrawnFull struct {
	Title    string        `json:"title"`
	Sub      string        `json:"sub,omitempty"`
	Sections []DrawnAnswer `json:"sections"`
}

// DrawnShare is a card to share, drawn.
type DrawnShare struct {
	Title    string         `json:"title"`
	Sub      string         `json:"sub,omitempty"`
	Lines    []DrawnLine    `json:"lines,omitempty"`
	Progress *DrawnProgress `json:"progress,omitempty"`
	Buttons  []DrawnButton  `json:"buttons"`
}

type (
	adds  = func(path, format string, args ...any)
	reads = func(path, v string, withItem bool)
)

// checkButton checks that a button does one thing, and what it does when
// that is not a tool.
func checkButton(b Button, path string, withItem bool, add adds, read reads) {
	n := 0
	for _, has := range []bool{b.Tool != "", b.Call != "", b.Link != "", b.Share != nil} {
		if has {
			n++
		}
	}
	if n != 1 {
		add(path, "a button does one thing: it opens a tool, calls a number, opens a page or shares a card")
		return
	}
	if b.Tool == "" && (len(b.Inputs) > 0 || b.Once) {
		add(path, "only a button that opens a tool has inputs or once")
	}
	if b.Call != "" {
		read(path+"/call", b.Call, withItem)
	}
	if b.Link != "" {
		read(path+"/link", b.Link, withItem)
		checkLink(b.Link, path+"/link", add)
	}
}

// checkLink checks an address that is written out.
func checkLink(v, path string, add adds) {
	if v == "" || strings.HasPrefix(v, "=") {
		return
	}
	if u, err := url.Parse(v); err != nil || u.Scheme != "https" || u.Hostname() == "" {
		add(path, "this is a whole address, starting with https://")
	}
}

// checkShares checks the cards an answer's buttons share.
func checkShares(a *Answer, at string, add adds, read, number reads, buttons func(path string, bs []Button, most int, withItem bool)) {
	look := func(path string, bs []Button, withItem bool) {
		for i, b := range bs {
			if b.Share == nil {
				continue
			}
			p, x := fmt.Sprintf("%s/%d/share", path, i), b.Share
			read(p+"/title", x.Title, withItem)
			read(p+"/sub", x.Sub, withItem)
			if len(x.Lines) > AnswerShareLines {
				add(p+"/lines", "at most %d lines, not %d", AnswerShareLines, len(x.Lines))
			}
			for j, l := range x.Lines {
				read(fmt.Sprintf("%s/lines/%d/value", p, j), l.Value, withItem)
			}
			if x.Progress != nil {
				number(p+"/progress/value", x.Progress.Value, withItem)
				number(p+"/progress/target", x.Progress.Target, withItem)
			}
			if len(x.Buttons) == 0 {
				add(p+"/buttons", "a card to share has a button for whoever it is sent to")
			}
			buttons(p+"/buttons", x.Buttons, AnswerShareBs, withItem)
			for j, sb := range x.Buttons {
				if sb.Share != nil || sb.Call != "" {
					add(fmt.Sprintf("%s/buttons/%d", p, j), "a button of a shared card opens a tool or a page")
				}
			}
		}
	}
	look(at+"/buttons", a.Buttons, false)
	look(at+"/actions", a.Actions, true)
}

// drawButton draws a button that opens no tool; false when what it does is
// not known.
func drawButton(b Button, act map[string]any, word func(string, map[string]any) string, buttons func([]Button, map[string]any) []DrawnButton) (DrawnButton, bool) {
	out := DrawnButton{Label: b.Label}
	switch {
	case b.Call != "":
		out.Call = strings.TrimSpace(AnswerWord(b.Call, act))
		return out, out.Call != ""
	case b.Link != "":
		out.Link = strings.TrimSpace(AnswerWord(b.Link, act))
		return out, out.Link != ""
	case b.Share != nil:
		x := b.Share
		s := &DrawnShare{Title: word(x.Title, act), Sub: word(x.Sub, act), Buttons: buttons(x.Buttons, act)}
		for _, l := range x.Lines {
			if v := lineValue(l.Value, act, word); v != "" {
				s.Lines = append(s.Lines, DrawnLine{Label: l.Label, Value: v})
			}
		}
		if p := x.Progress; p != nil {
			s.Progress, _ = progressOf(p.Value, p.Target, p.Money, act)
		}
		out.Share = s
		return out, s.Title != "" && len(s.Buttons) > 0
	}
	return out, false
}

// drawParts draws an answer's photo and its longer answer.
func drawParts(a *DrawnAnswer, ans *Answer, act map[string]any, word func(string, map[string]any) string, words func(string) string) {
	if p := ans.Photo; p != nil {
		link, said := photoAt(p.Value, act), word(p.Words, act)
		switch {
		case link == "": // no photo of this one
		case said == "":
			a.Left = append(a.Left, "its photo, since nothing says what it shows")
		default:
			a.Photo = &DrawnPhoto{Link: link, Words: said}
		}
	}
	if f := ans.Full; f != nil {
		outputs, _ := act["outputs"].(map[string]any)
		a.Full = &DrawnFull{Title: word(f.Title, act), Sub: word(f.Sub, act), Sections: []DrawnAnswer{}}
		for i := range f.Sections {
			a.Full.Sections = append(a.Full.Sections, DrawAnswer(&f.Sections[i], outputs, words))
		}
	}
}

// photoAt is where a photo is: the first one, of a list of them or of the
// addresses a table's photo column keeps one after another.
func photoAt(v string, act map[string]any) string {
	s := AnswerWord(v, act)
	if strings.HasPrefix(v, "=") {
		if got, err := answerEngine.Eval(v, act); err == nil {
			if l, ok := got.([]any); ok {
				s = ""
				if len(l) > 0 {
					s, _ = l[0].(string)
				}
			}
		}
	}
	if i := strings.Index(s, ",http"); i > 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

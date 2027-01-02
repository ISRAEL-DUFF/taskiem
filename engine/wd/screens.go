package wd

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// The screens a workflow answers with beside a text, a card and a list
// (docs/spec/workflow-app-screens.md, decision 0102): steps, people,
// progress and home. They are the ones a company's own system can show in
// its app (engine/bizapps). A value that does not fit never draws a wrong
// screen: the answer is then a plain card, with why for the business.

// DrawnStep is one step: done, now or next.
type DrawnStep struct {
	Title string `json:"title"`
	Sub   string `json:"sub,omitempty"`
	State string `json:"state"`
}

// DrawnPerson is one person: done, waiting, late, no, or nothing known.
type DrawnPerson struct {
	Name  string `json:"name"`
	Sub   string `json:"sub,omitempty"`
	State string `json:"state,omitempty"`
	Turn  bool   `json:"turn,omitempty"`
	// Word is the business's own word for the state ("Paid", "Owing").
	Word string `json:"word,omitempty"`
}

// DrawnProgress is how far along something is, in words.
type DrawnProgress struct {
	Value   string `json:"value"`
	Target  string `json:"target"`
	Percent int    `json:"percent"`
}

// DrawnTile is one figure of a home card.
type DrawnTile struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Sub   string `json:"sub,omitempty"`
}

var (
	personStates = []string{"done", "waiting", "late", "no"}
	// personWords are the same, as they are shown when a business gave no
	// word of its own.
	personWords = map[string]string{"done": "Done", "waiting": "Waiting", "late": "Late", "no": "No"}
)

// checkScreen checks a steps, people, progress or home answer.
func checkScreen(a *Answer, at string, add func(path, format string, args ...any), reads, number func(path, v string, withItem bool), figure func(path, value, amount string, withItem bool), rows func(string)) {
	reads(at+"/title", a.Title, false)
	reads(at+"/text", a.Text, false)
	if len(a.Lines) > AnswerCardLines {
		add(at+"/lines", "at most %d lines, not %d", AnswerCardLines, len(a.Lines))
	}
	if a.Item != nil {
		reads(at+"/item/title", a.Item.Title, true)
		reads(at+"/item/name", a.Item.Name, true)
		reads(at+"/item/sub", a.Item.Sub, true)
		reads(at+"/item/turn", a.Item.Turn, true)
		if a.Item.State != nil {
			reads(at+"/item/state", a.Item.State.Text, true)
		}
	}
	switch a.Type {
	case "steps":
		switch {
		case len(a.Stages) > 0 && a.From != "":
			add(at, "steps are written once as stages, or come from a list, not both")
		case len(a.Stages) > 0:
			if a.Now == "" {
				add(at+"/now", "say which of the stages it is at now")
			}
			reads(at+"/now", a.Now, false)
			for i, x := range a.Stages {
				if stageAt(a.Stages[:i], x) >= 0 {
					add(fmt.Sprintf("%s/stages/%d", at, i), "%q is there twice", x)
				}
			}
			if a.Now != "" && !strings.HasPrefix(a.Now, "=") && stageAt(a.Stages, a.Now) < 0 {
				add(at+"/now", "%q is not one of the stages", a.Now)
			}
		case a.From == "" || a.Item == nil:
			add(at, "steps are stages with now, or a list with how each step reads")
		default:
			rows("steps come")
		}
	case "people":
		rows("people come")
	case "progress":
		number(at+"/value", a.Value, false)
		number(at+"/target", a.Target, false)
	case "home":
		if a.Text == "" && len(a.Tiles) == 0 {
			add(at, "a home card shows some words or a figure")
		}
		if len(a.Tiles) > AnswerTiles {
			add(at+"/tiles", "a home card has at most %d figures, not %d", AnswerTiles, len(a.Tiles))
		}
		for i, t := range a.Tiles {
			path := fmt.Sprintf("%s/tiles/%d", at, i)
			if t.Value == "" && t.Amount == "" {
				add(path, "say what figure %q shows", t.Label)
			}
			figure(path, t.Value, t.Amount, false)
			reads(path+"/sub", t.Sub, false)
		}
	}
}

// stageAt is which of the stages a word is, however it is written; -1 when
// none.
func stageAt(stages []string, word string) int {
	w := strings.Join(strings.Fields(word), " ")
	return slices.IndexFunc(stages, func(s string) bool { return strings.EqualFold(strings.Join(strings.Fields(s), " "), w) })
}

// drawScreen draws a steps, people, progress or home answer into a. word
// works out one value, masked as a message is.
func drawScreen(a *DrawnAnswer, ans *Answer, act map[string]any, word func(string, map[string]any) string) {
	a.Title, a.Text = word(ans.Title, act), word(ans.Text, act)
	for _, l := range ans.Lines {
		if v := lineValue(l.Value, act, word); v != "" {
			a.Lines = append(a.Lines, DrawnLine{Label: l.Label, Value: v})
		}
	}
	outputs, _ := act["outputs"].(map[string]any)
	items, _ := outputs[ans.From].([]any)
	state := func(ia map[string]any) string {
		if ans.Item == nil || ans.Item.State == nil {
			return ""
		}
		return strings.TrimSpace(word(ans.Item.State.Text, ia))
	}
	switch ans.Type {
	case "steps":
		if len(ans.Stages) > 0 {
			now := word(ans.Now, act)
			at := stageAt(ans.Stages, now)
			if at < 0 {
				if now != "" {
					a.Lines = append([]DrawnLine{{Label: "Now", Value: now}}, a.Lines...)
				}
				why := "nothing says which of the steps it is at now"
				if now != "" {
					why = fmt.Sprintf("where it is now is “%s”, which is not one of the steps", now)
				}
				a.plain(why)
				return
			}
			for i, x := range ans.Stages {
				st := DrawnStep{Title: x, State: "next"}
				if i < at {
					st.State = "done"
				} else if i == at {
					st.State = "now"
				}
				a.Steps = append(a.Steps, st)
			}
			return
		}
		why := ""
		for i, it := range items {
			ia := map[string]any{"outputs": outputs, "item": it}
			st := DrawnStep{State: strings.ToLower(state(ia))}
			if ans.Item != nil {
				st.Title, st.Sub = word(ans.Item.Title, ia), word(ans.Item.Sub, ia)
			}
			if !slices.Contains([]string{"done", "now", "next"}, st.State) && why == "" {
				why = fmt.Sprintf("step %d is “%s”, and a step is done, now or next", i+1, st.State)
			}
			a.Steps = append(a.Steps, st)
		}
		if len(items) == 0 {
			why = "there are no steps to show"
		} else if len(items) > AnswerSteps {
			why = fmt.Sprintf("there are %d steps, and %d is the most", len(items), AnswerSteps)
		}
		if why != "" {
			a.plain(why)
		}
	case "people":
		why := ""
		for i, it := range items {
			ia := map[string]any{"outputs": outputs, "item": it}
			p := DrawnPerson{Word: state(ia)}
			if ans.Item != nil {
				p.Name, p.Sub = word(ans.Item.Name, ia), word(ans.Item.Sub, ia)
				p.Turn = strings.EqualFold(word(ans.Item.Turn, ia), "yes") || strings.EqualFold(word(ans.Item.Turn, ia), "true")
			}
			if p.Name == "" && why == "" {
				why = fmt.Sprintf("person %d has no name", i+1)
			}
			if p.Word != "" {
				p.State = meaning(ans.States, p.Word)
				if p.State == "" && why == "" {
					why = fmt.Sprintf("person %d is “%s”, and what that word means is not said", i+1, p.Word)
				}
				p.Word = cmp.Or(personWords[strings.ToLower(p.Word)], p.Word)
			}
			a.People = append(a.People, p)
		}
		if len(items) == 0 {
			why = "there is nobody to show"
		} else if len(items) > AnswerPeople {
			why = fmt.Sprintf("there are %d people, and %d is the most", len(items), AnswerPeople)
		}
		if why != "" {
			a.plain(why)
		}
	case "progress":
		p, why := progressOf(ans.Value, ans.Target, ans.Money, act)
		if a.Progress = p; why != "" {
			a.Progress = &DrawnProgress{}
			if n, ok := numberOf(ans.Value, act); ok {
				a.Progress.Value = figureWords(n, ans.Money)
			}
			if n, ok := numberOf(ans.Target, act); ok {
				a.Progress.Target = figureWords(n, ans.Money)
			}
			a.plain(why)
		}
	case "home":
		for _, t := range ans.Tiles {
			d := DrawnTile{Label: t.Label, Value: word(t.Value, act), Sub: word(t.Sub, act)}
			if t.Amount != "" {
				if n, ok := numberOf(t.Amount, act); ok {
					d.Value = nairaWords(int64(n))
				}
			}
			if d.Value != "" { // a figure not known is left out, never made up
				a.Tiles = append(a.Tiles, d)
			}
		}
		if len(a.Tiles) == 0 && a.Text == "" {
			a.plain("none of its figures is known")
		}
	}
}

// progressOf is how far value is to target, or why it cannot be said.
func progressOf(value, target string, money bool, act map[string]any) (*DrawnProgress, string) {
	v, vok := numberOf(value, act)
	t, tok := numberOf(target, act)
	switch {
	case !vok || !tok:
		return nil, "how far it is, or where it goes, is not a number"
	case t <= 0:
		return nil, "where it goes is " + figureWords(t, money) + ", so there is no way to say how far it is"
	}
	return &DrawnProgress{Value: figureWords(v, money), Target: figureWords(t, money), Percent: int(math.Floor(min(max(v/t, 0), 1) * 100))}, ""
}

// figureWords is a number in words, money when it is in kobo.
func figureWords(n float64, money bool) string {
	if money {
		return nairaWords(int64(n))
	}
	return numberWords(n)
}

// meaning is what a word for a person's state means, in the business's own
// words when it gave them; "" when it is not known.
func meaning(states map[string]string, word string) string {
	if len(states) == 0 {
		if w := strings.ToLower(word); slices.Contains(personStates, w) {
			return w
		}
		return ""
	}
	if m := states[word]; m != "" {
		return m
	}
	// Two of its words that differ only in capitals and mean two things
	// mean neither when it is written a third way.
	found := ""
	for k, m := range states {
		if strings.EqualFold(strings.TrimSpace(k), word) {
			if found != "" && found != m {
				return ""
			}
			found = m
		}
	}
	return found
}

// plain makes a the plain card of what it holds, and keeps why.
func (a *DrawnAnswer) plain(why string) {
	*a = a.Plain()
	a.Why = why
}

// Plain is the answer as a card, for a place that does not draw its
// screen yet, or a value that does not fit it: the same title, and what
// fits as lines. A state the business did not give is not made up.
func (a DrawnAnswer) Plain() DrawnAnswer {
	out := DrawnAnswer{Type: "card", Title: a.Title, Buttons: a.Buttons, Why: a.Why, Photo: a.Photo, Full: a.Full, Left: a.Left}
	var lines []DrawnLine
	add := func(label, value string) {
		if label != "" && value != "" {
			lines = append(lines, DrawnLine{Label: label, Value: value})
		}
	}
	say := func(parts ...string) string {
		return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " · ")
	}
	switch a.Type {
	case "steps":
		words := map[string]string{"done": "Done", "now": "Now", "next": "Next"}
		for _, s := range a.Steps {
			add(s.Title, say(words[s.State], s.Sub))
		}
	case "people":
		for _, p := range a.People {
			turn := ""
			if p.Turn {
				turn = "Their turn"
			}
			v := say(p.Word, turn, p.Sub)
			if v == "" {
				v = "-"
			}
			add(p.Name, v)
		}
	case "progress":
		if p := a.Progress; p != nil {
			add("So far", p.Value)
			add("Out of", p.Target)
		}
	case "home":
		for _, t := range a.Tiles {
			add(t.Label, say(t.Value, t.Sub))
		}
	default:
		return a
	}
	own := a.Lines
	if a.Text != "" {
		out.Text = a.Text
	}
	// Too many: as many as a card has, and how many more there are.
	if room := AnswerCardLines - len(own); len(lines) > room {
		keep := max(room-1, 0)
		if room > 0 {
			lines = append(lines[:keep:keep], DrawnLine{Label: "And more", Value: strconv.Itoa(len(lines) - keep)})
		} else {
			lines = nil
		}
	}
	out.Lines = append(lines, own...)
	return out
}

// numberOf is a value as a number.
func numberOf(v string, act map[string]any) (float64, bool) {
	if !strings.HasPrefix(v, "=") {
		n, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	}
	got, err := answerEngine.Eval(v, act)
	if err != nil {
		return 0, false
	}
	var n float64
	switch x := got.(type) {
	case int64:
		n = float64(x)
	case int:
		n = float64(x)
	case uint64:
		n = float64(x)
	case float64:
		n = x
	default:
		return 0, false
	}
	return n, !math.IsNaN(n) && !math.IsInf(n, 0)
}

// numberWords is a number as a person reads it: 1,250 or 2.5.
func numberWords(n float64) string {
	whole, part, _ := strings.Cut(strconv.FormatFloat(math.Abs(n), 'f', -1, 64), ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if part != "" {
		whole += "." + part
	}
	if n < 0 {
		return "−" + whole
	}
	return whole
}

// nairaWords is kobo as naira: ₦25,000 or ₦25,000.50 (invoicing.Naira,
// which this package is below).
func nairaWords(kobo int64) string {
	if kobo < 0 {
		return "−" + nairaWords(-kobo)
	}
	s := "₦" + numberWords(float64(kobo/100))
	if k := kobo % 100; k != 0 {
		s += fmt.Sprintf(".%02d", k)
	}
	return s
}

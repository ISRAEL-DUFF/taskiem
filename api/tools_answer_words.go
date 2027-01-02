package api

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/wdcheck"
)

// The words of a customers' tool's answer, checked before any customer
// sees them, wherever they see them (docs/spec/workflow-app-screens.md §4):
// an app, the business's chat, its WhatsApp menu. What a company's own
// system answers was always checked so.

// What a customer is told in place of an answer that asks for a secret: a
// run that changed something is never said to have failed.
const (
	answerHeldWords     = "The answer can't be shown here. Ask the business for it."
	answerHeldDoneWords = "This is done, but its details can't be shown here. Ask the business for them."
)

// screenAnswer puts a drawn answer's words through the check, holding an
// account number back where it stands; a.Held is set when they ask for a
// secret, and a is then not for showing.
func screenAnswer(a *madeAnswer) {
	var w bizapps.Words
	screenWords(&w, a)
	a.Held = w.Why
	if f := a.Full; f != nil {
		var w bizapps.Words
		f.Title, f.Sub = w.Say("the longer answer's title", f.Title), w.Say("the longer answer's words", f.Sub)
		for i := range f.Sections {
			had := w.Why
			if screenWords(&w, &f.Sections[i]); had == "" && w.Why != "" {
				w.Why = fmt.Sprintf("in part %d of the longer answer, %s", i+1, w.Why)
			}
		}
		f.Held = w.Why
	}
}

func screenWords(w *bizapps.Words, a *madeAnswer) {
	a.Text = w.Say("its text", a.Text)
	a.Title = w.Say("its title", a.Title)
	a.Ref = w.Say("its reference", a.Ref)
	state := func(at string, x *answerState) {
		if x != nil {
			x.Text = w.Say(at, x.Text)
		}
	}
	lines := func(of string, ls []answerLine) {
		for i := range ls {
			l, at := &ls[i], fmt.Sprintf("%sline %d", of, i+1)
			l.Label = w.Say(at, l.Label)
			l.Value = w.Beside(at, l.Label, l.Value)
		}
	}
	buttons := func(at string, bs []answerBtn) {
		for i := range bs {
			bs[i].Label = w.Say(at, bs[i].Label)
			x := bs[i].Share
			if x == nil {
				continue
			}
			x.Title, x.Sub = w.Say("the title of the card to share", x.Title), w.Say("the words of the card to share", x.Sub)
			lines("the card to share's ", x.Lines)
			for j := range x.Buttons {
				x.Buttons[j].Label = w.Say("a button of the card to share", x.Buttons[j].Label)
			}
		}
	}
	if a.Photo != nil {
		a.Photo.Words = w.Say("what the photo shows", a.Photo.Words)
	}
	state("its state", a.State)
	lines("", a.Lines)
	buttons("a button", a.Buttons)
	for i := range a.Rows {
		r, at := &a.Rows[i], fmt.Sprintf("row %d", i+1)
		r.Title = w.Say(at, r.Title)
		r.Sub = w.Say(at, r.Sub)
		r.Value = w.Beside(at, r.Title, r.Value)
		state(at, r.State)
		buttons("a row's button", r.Actions)
	}
	for i := range a.Steps {
		x, at := &a.Steps[i], fmt.Sprintf("step %d", i+1)
		x.Title, x.Sub = w.Say(at, x.Title), w.Say(at, x.Sub)
	}
	for i := range a.People {
		x, at := &a.People[i], fmt.Sprintf("person %d", i+1)
		x.Name, x.Sub, x.Word = w.Say(at, x.Name), w.Say(at, x.Sub), w.Say(at, x.Word)
	}
	for i := range a.Tiles {
		x, at := &a.Tiles[i], fmt.Sprintf("figure %d", i+1)
		x.Label = w.Say(at, x.Label)
		x.Value, x.Sub = w.Beside(at, x.Label, x.Value), w.Say(at, x.Sub)
	}
	a.Empty = w.Say("what it says when there is nothing", a.Empty)
}

// changesThings is whether a tool of this care may have changed something:
// one for customers always asks for a yes, and says which step it is for
// only when a step writes. One not known counts as one that did.
func changesThings(care []byte) bool {
	var c wdcheck.Care
	return json.Unmarshal(care, &c) != nil || c.Level != wdcheck.CareAnswers && len(c.Because) > 0
}

// tellHeld tells a business's owners that a workflow's answer was not
// shown, and why: once a day for each version of it, however many
// customers asked.
func (s *Server) tellHeld(ctx context.Context, tenant, wf, run uuid.UUID, version int, d *wd.Definition, why string) {
	s.background(ctx, "answer not shown", func(ctx context.Context) {
		s.tellOwnersNotice(ctx, tenant, notices.Notice{Kind: notices.Setup, Level: notices.Warning, Group: fmt.Sprintf("held:%s:%d", wf, version), Link: "/runs/" + run.String(),
			Title: "An answer was not shown to a customer: " + d.Tool.Name,
			Body:  "Taskiem does not show customers words that ask for a secret, and " + why + ". Change the words, then publish it again. Nobody is shown that answer until you do."}, true)
	})
}

package api

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A workflow's drawn answer as the app's own
// (docs/spec/workflow-app-screens.md §3): its screen, its buttons, its photo
// and the longer answer it opens to. What is not the business's own, or is
// not what it says it is, is left out and the business told why.

// toolParts is what an answer's buttons and photo are held to.
type toolParts struct {
	// command is the app's command a tool answers; "" for none.
	command func(tool string) string
	doc     *bizapps.Document
	// hosts are the websites the business proved; kept, whether a picture
	// is one it keeps in Taskiem.
	hosts []string
	kept  func(link string) bool
	// staff: the answer is for the business's own people.
	staff bool
	// notes are what the business is told, each a sentence, said once.
	notes []string
}

// leave notes what is left out, and why.
func (p *toolParts) leave(why string) { p.tell("Left out: " + why + ".") }

// leaveShare notes a card to share on an answer for the business's own
// people: the friend it is sent to would press it in the business's app.
func (p *toolParts) leaveShare(label string) {
	p.leave("the button “" + label + "”, since a card to share is for customers")
}

func (p *toolParts) tell(note string) {
	if note != "" && !slices.Contains(p.notes, note) {
		p.notes = append(p.notes, note)
	}
}

// button is a workflow's button as the app's own: it starts the command its
// tool answers, calls, opens a page or shares a card. One whose tool
// answers no command is left out, and so is one with a value missing (the
// number of a booking when there is no booking).
func (p *toolParts) button(b answerBtn) *bizapps.Button {
	if b.Tool != "" {
		c := p.command(b.Tool)
		if c == "" {
			p.leave("the button “" + b.Label + "”, since your app has no command for the tool it opens")
			return nil
		}
		for _, v := range b.Inputs {
			if v == nil || v == "" {
				return nil
			}
		}
		return &bizapps.Button{Label: b.Label, Command: c, Input: b.Inputs}
	}
	if strings.Contains(b.Call, "•") {
		// A run seals the phone numbers it meets, whoever's they are.
		p.leave("the button “" + b.Label + "”, since the number it calls came out as someone's personal data, which an answer never shows. Write the number on the button itself")
		return nil
	}
	x := bizapps.Button{Label: b.Label, Call: b.Call, Link: b.Link}
	if b.Share != nil && p.staff {
		p.leaveShare(b.Label)
		return nil
	}
	if b.Share != nil {
		x.Share = &bizapps.Share{Title: b.Share.Title, Sub: b.Share.Sub}
		for _, l := range b.Share.Lines {
			x.Share.Pairs = append(x.Share.Pairs, bizapps.Pair{Label: l.Label, Value: l.Value})
		}
		if g := b.Share.Progress; g != nil {
			x.Share.Progress = &bizapps.Progress{Value: g.Value, Target: g.Target, Percent: g.Percent}
		}
		for _, sb := range b.Share.Buttons {
			if y := p.button(sb); y != nil {
				x.Share.Buttons = append(x.Share.Buttons, *y)
			}
		}
		if len(x.Share.Buttons) == 0 {
			p.leave("the button “" + b.Label + "”, since its card would have no button")
			return nil
		}
	}
	out, why := bizapps.FitButton(x, p.doc, p.hosts, p.staff)
	if why != "" {
		p.leave("the button “" + b.Label + "”, since " + why)
	}
	return out
}

// photo is a workflow's photo, on a website the business proved or kept in
// Taskiem.
func (p *toolParts) photo(m madeAnswer) *bizapps.Photo {
	if m.Photo == nil {
		return nil
	}
	if !bizapps.OwnLink(m.Photo.Link, p.hosts) && !p.kept(m.Photo.Link) {
		p.leave("its photo, since it is not one you keep in Taskiem, nor on a website you have proved is yours")
		return nil
	}
	return bizapps.FitPhoto(m.Photo.Link, m.Photo.Words, p.staff)
}

// full is a workflow's longer answer as the app's own; the short one alone
// when it has none any more, or nothing of it is known.
func (p *toolParts) full(m madeAnswer) *bizapps.Full {
	out := &bizapps.Full{Title: m.Title}
	if f := m.Full; f != nil {
		out.Title, out.Sub = bizapps.FitHead(f.Title, f.Sub, p.staff)
		for i, x := range f.Sections {
			ans, note := drawnForApp(x, p, true)
			if note != "" {
				p.tell(fmt.Sprintf("Part %d of the longer answer: %s", i+1, strings.ToLower(note[:1])+note[1:]))
			}
			if somethingIn(ans, x) {
				out.Sections = append(out.Sections, *ans)
			}
		}
	}
	if len(out.Sections) == 0 {
		ans, _ := drawnForApp(m, p, true)
		if ans.Title == out.Title {
			ans.Title = ""
		}
		out.Sections = []bizapps.Answer{*ans}
	}
	return out
}

// somethingIn is whether a part of a longer answer has anything to show.
func somethingIn(a *bizapps.Answer, m madeAnswer) bool {
	return a.Type != bizapps.TypeText && a.Type != bizapps.TypeCard || m.Type == "text" && m.Text != "" ||
		a.Title != "" || a.Sub != "" || a.Type == bizapps.TypeCard && a.Text != "" || len(a.Pairs)+len(a.Buttons) > 0 || a.Photo != nil
}

// hasParts is whether any of an answer needs the business's websites, its
// photos or its app to be known.
func hasParts(m madeAnswer) bool {
	if m.Photo != nil || len(m.Buttons) > 0 || slices.ContainsFunc(m.Rows, func(r answerRow) bool { return len(r.Actions) > 0 }) {
		return true
	}
	return m.Full != nil && slices.ContainsFunc(m.Full.Sections, hasParts)
}

// appParts are what the answer of a customer of the business's live app is
// held to.
func (s *Server) appParts(ctx context.Context, tenant uuid.UUID, customer string, m madeAnswer) (*toolParts, error) {
	commands := map[string]string{} // a tool's word to the app's command
	p := &toolParts{command: func(tool string) string { return commands[tool] }, kept: func(link string) bool { return s.keepsPhoto(ctx, tenant, link) }}
	if !hasParts(m) {
		return p, nil
	}
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		a, err := liveAppTx(ctx, tx, tenant, customer)
		if err != nil || a == nil {
			return err
		}
		p.doc = a.Doc
		if p.hosts, err = provedHosts(ctx, tx, tenant); err != nil {
			return err
		}
		tools, err := customerToolsTx(ctx, tx)
		if err != nil {
			return err
		}
		for _, t := range tools {
			for _, c := range a.Doc.Commands {
				if c.Workflow == t.Workflow.String() {
					commands[t.Command] = c.Name
				}
			}
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return p, err
}

// anyParts are what an answer is held to for the business looking at it,
// with no app to know its commands from: any tool's button is drawn.
func (s *Server) anyParts(ctx context.Context, tenant uuid.UUID, m madeAnswer) (*toolParts, error) {
	p := &toolParts{command: func(tool string) string { return tool }, kept: func(link string) bool { return s.keepsPhoto(ctx, tenant, link) }}
	p.doc, p.staff = &bizapps.Document{}, m.audience == wd.ToolForMembers
	if !hasParts(m) {
		return p, nil
	}
	return p, s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		if p.hosts, err = provedHosts(ctx, tx, tenant); err != nil {
			return err
		}
		// Each tool stands for a command, for the cards its buttons share.
		tools, err := customerToolsTx(ctx, tx)
		for _, t := range tools {
			p.doc.Commands = append(p.doc.Commands, bizapps.Command{Name: t.Command, Workflow: t.Workflow.String()})
		}
		return err
	})
}

// keepsPhoto reports whether a picture is one the business keeps in
// Taskiem.
func (s *Server) keepsPhoto(ctx context.Context, tenant uuid.UUID, link string) bool {
	return s.Media != nil && s.Media.OwnsPublic(ctx, tenant, link)
}

// drawnForApp is a workflow's drawn answer as the app's own, and what the
// business is told of it: why it is a plain card when it was made as more,
// and what was left out. section: a part of a longer answer.
func drawnForApp(m madeAnswer, p *toolParts, section bool) (*bizapps.Answer, string) {
	note := m.Note
	before := len(p.notes)
	for _, x := range m.left {
		p.leave(x)
	}
	ans, why := appScreen(m, section, p.staff)
	if why != "" {
		m.plainScreen()
		note = "Shown as a plain card: " + why + "."
	}
	if ans == nil {
		ans = plainForApp(m, p)
	}
	for _, b := range m.Buttons {
		if x := p.button(b); x != nil {
			ans.Buttons = append(ans.Buttons, *x)
		}
	}
	ans.Photo = p.photo(m)
	if section {
		return ans, note // the rest is told with the whole's
	}
	return ans, sentences(append([]string{note}, p.notes[before:]...)...)
}

// plainForApp is a text, a card or a list as the app's own.
func plainForApp(m madeAnswer, p *toolParts) *bizapps.Answer {
	state := func(x *answerState) *bizapps.State {
		if x == nil || x.Text == "" {
			return nil // nothing to say, as an empty line is
		}
		return &bizapps.State{Text: x.Text, Tone: x.Tone}
	}
	switch m.Type {
	case "card":
		ans := &bizapps.Answer{Type: bizapps.TypeCard, Title: m.Title, Sub: m.Ref, Text: m.Text, State: state(m.State)}
		if m.Amount != nil {
			ans.Pairs = append(ans.Pairs, bizapps.Pair{Label: "Amount", Value: naira(*m.Amount)})
		}
		for _, l := range m.Lines {
			if l.Value != "" {
				ans.Pairs = append(ans.Pairs, bizapps.Pair{Label: l.Label, Value: l.Value})
			}
		}
		return ans
	case "list":
		ans := &bizapps.Answer{Type: bizapps.TypeList, Title: m.Title, Empty: m.Empty}
		for _, x := range m.Rows {
			row := bizapps.Row{Title: x.Title, Sub: x.Sub, Value: x.Value, State: state(x.State)}
			if len(x.Actions) > 0 {
				row.Button = p.button(x.Actions[0])
			}
			ans.Rows = append(ans.Rows, row)
		}
		return ans
	case "text":
		if m.Text != "" {
			return &bizapps.Answer{Type: bizapps.TypeText, Text: m.Text}
		}
	}
	return &bizapps.Answer{Type: bizapps.TypeText, Text: "Done."}
}

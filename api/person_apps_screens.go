package api

import (
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/wd"
)

// appScreen is a workflow's steps, people, progress or home as the app's
// own, held to the same limits as a company's own system's; nil for the
// other kinds, and with why when it does not fit.
func appScreen(m madeAnswer, section, staff bool) (*bizapps.Answer, string) {
	ans := bizapps.Answer{Type: m.Type, Title: m.Title, Text: m.Text}
	for _, l := range m.Lines {
		ans.Pairs = append(ans.Pairs, bizapps.Pair{Label: l.Label, Value: l.Value})
	}
	switch m.Type {
	case bizapps.TypeSteps:
		for _, x := range m.Steps {
			ans.Steps = append(ans.Steps, bizapps.Step{Title: x.Title, Sub: x.Sub, State: x.State})
		}
	case bizapps.TypePeople:
		for _, x := range m.People {
			ans.People = append(ans.People, bizapps.Person{Name: x.Name, Sub: x.Sub, State: x.State, Turn: x.Turn})
		}
	case bizapps.TypeProgress:
		if p := m.Progress; p != nil {
			ans.Progress = &bizapps.Progress{Value: p.Value, Target: p.Target, Percent: p.Percent}
		}
	case bizapps.TypeHome:
		for _, x := range m.Tiles {
			ans.Tiles = append(ans.Tiles, bizapps.Tile{Label: x.Label, Value: x.Value, Sub: x.Sub})
		}
	default:
		return nil, ""
	}
	out, why := bizapps.Fit(ans, section, staff)
	if out != nil && staff {
		for i := range out.People {
			out.People[i].Word = m.People[i].Word
		}
	}
	return out, why
}

// plainScreen makes a screen its plain card, its words kept as an app's
// card has them.
func (a *madeAnswer) plainScreen() {
	d := wd.DrawnAnswer{Type: a.Type, Title: a.Title, Text: a.Text, Lines: a.Lines, Steps: a.Steps, People: a.People, Progress: a.Progress, Tiles: a.Tiles}.Plain()
	a.Type, a.Lines, a.Text = d.Type, d.Lines, d.Text
}

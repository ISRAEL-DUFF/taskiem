package bizapps

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// An app in Discover (spec §6.10, phase A5): what its business says of it,
// for people who do not know it yet, and examples of its cards.

// Kind is a kind of app, to look through in Discover.
type Kind struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// Kinds are they, in the order they are shown.
var Kinds = []Kind{{"money", "Money"}, {"transport", "Transport"}, {"health", "Health"}, {"school", "School"}, {"fitness", "Fitness"}, {"food", "Food"}, {"other", "Other"}}

// IsKind reports whether an app may be of a kind.
func IsKind(key string) bool {
	return slices.ContainsFunc(Kinds, func(k Kind) bool { return k.Key == key })
}

// Limits of a listing.
const (
	MaxListingLine  = 60
	MaxListingWords = 12
	maxListingWord  = 30
	MaxExamples     = 3
	// maxExampleTries is how many commands are asked for an example at once.
	maxExampleTries = 8
)

// ListingDraft is what a business writes of its app.
type ListingDraft struct {
	Kind string `json:"kind"`
	// Line is one line about it, and Words what people may search.
	Line  string   `json:"line"`
	Words []string `json:"words"`
	// Shown are the commands whose examples are shown.
	Shown []string `json:"shown"`
}

// Listing is what people see: the draft as it was sent, with its examples.
type Listing struct {
	Kind     string    `json:"kind"`
	Line     string    `json:"line"`
	Words    []string  `json:"words"`
	Examples []Example `json:"examples"`
}

// Example is one of the app's cards, as its system answered a customer who
// is nobody.
type Example struct {
	Command string  `json:"command"`
	Title   string  `json:"title"`
	Answer  *Answer `json:"answer"`
}

// Clean trims a draft, and lets go of words said twice.
func (l ListingDraft) Clean() ListingDraft {
	one := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	out := ListingDraft{Kind: strings.TrimSpace(l.Kind), Line: one(l.Line), Words: []string{}, Shown: []string{}}
	for _, w := range l.Words {
		if w = strings.ToLower(one(w)); w != "" && !slices.Contains(out.Words, w) {
			out.Words = append(out.Words, w)
		}
	}
	for _, c := range l.Shown {
		if !slices.Contains(out.Shown, c) {
			out.Shown = append(out.Shown, c)
		}
	}
	return out
}

// Problem is what stops a draft from being kept, or, whole, from being
// sent; "" when nothing does.
func (l ListingDraft) Problem(whole bool) string {
	switch {
	case l.Kind != "" && !IsKind(l.Kind):
		return "Choose one of the kinds."
	case utf8.RuneCountInString(l.Line) > MaxListingLine:
		return fmt.Sprintf("One line about it is up to %d letters.", MaxListingLine)
	case len(l.Words) > MaxListingWords:
		return fmt.Sprintf("Write up to %d words people may search.", MaxListingWords)
	case slices.ContainsFunc(l.Words, func(w string) bool { return utf8.RuneCountInString(w) > maxListingWord }):
		return fmt.Sprintf("Each word people may search is up to %d letters.", maxListingWord)
	case len(l.Shown) > MaxExamples:
		return fmt.Sprintf("Show up to %d examples.", MaxExamples)
	case whole && l.Kind == "":
		return "Choose what kind of app it is."
	case whole && l.Line == "":
		return "Write one line about it."
	}
	return ""
}

// ExampleCommands are the commands an example can be made of: those the
// company's own system answers at once.
func (d *Document) ExampleCommands() []Command {
	var out []Command
	for _, c := range d.Commands {
		if c.Workflow == "" && c.AnswersAtOnce {
			out = append(out, c)
		}
	}
	return out
}

// Examples asks the company's system, on its test address (the real one
// when there is none) and in the test mode, what it answers a customer who
// is nobody. Only cards come back: no button, no photo, nothing to press.
// The first trouble is said when none came.
func (c *Caller) Examples(ctx context.Context, tenant uuid.UUID, d *Document, keys, links []string) ([]Example, error) {
	cmds := d.ExampleCommands()
	if d.Connection == nil || len(cmds) == 0 {
		return []Example{}, nil
	}
	cmds = cmds[:min(len(cmds), maxExampleTries)]
	got := make([]*Answer, len(cmds))
	errs := make([]error, len(cmds))
	someone := Customer{ID: "cus_test0000000000000000", Language: "en"}
	if slices.Contains(d.Sees, SeesName) {
		someone.Name = "Test Person"
	}
	if slices.Contains(d.Sees, SeesPhone) {
		someone.Phone = "+2348000000000"
	}
	together(len(cmds), func(i int) {
		cm := cmds[i]
		q := Call{Tenant: tenant, URL: cmp.Or(d.Connection.TestURL, d.Connection.URL), Keys: keys, ID: RequestID(uuid.Must(uuid.NewV7()), false), Doc: d, Links: links, Timeout: CommandTimeout,
			Request: Request{Kind: KindCommand, Command: cm.Name, Input: cm.sample(), Customer: someone, Channel: "app", Mode: ModeTest}}
		res, err := c.Do(ctx, q)
		if err != nil {
			errs[i] = err
			return
		}
		if a := res.Reply.Answer; a != nil && res.Reply.Ends() {
			got[i] = a.Bare()
		}
	})
	out := []Example{}
	for i, a := range got {
		if a != nil {
			title := cmds[i].Label()
			if d.Home != nil && d.Home.Command == cmds[i].Name {
				title = "Your " + d.Name
			}
			out = append(out, Example{Command: cmds[i].Name, Title: title, Answer: a})
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	return out, errors.Join(errs...)
}

// Bare is an answer to look at only: nothing on it can be pressed, opened
// or fetched.
func (a *Answer) Bare() *Answer {
	raw, _ := json.Marshal(a)
	out := &Answer{}
	_ = json.Unmarshal(raw, out)
	out.Buttons, out.Photo, out.Open = nil, nil, false
	if out.Terms != nil {
		out.Terms.Document = nil
	}
	for i := range out.Rows {
		out.Rows[i].Button = nil
	}
	return out
}

// Says is every word on an answer, to be looked at.
func (a *Answer) Says() []string {
	raw, _ := json.Marshal(a)
	var v any
	_ = json.Unmarshal(raw, &v)
	var out []string
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			if strings.TrimSpace(x) != "" {
				out = append(out, x)
			}
		case []any:
			for _, y := range x {
				walk(y)
			}
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(x)) {
				if k != "type" && k != "tone" {
					walk(x[k])
				}
			}
		}
	}
	walk(v)
	return out
}

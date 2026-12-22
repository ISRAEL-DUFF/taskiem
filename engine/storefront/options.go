package storefront

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// A Food menu's options (docs/spec/fronts.md §6, F3): a dish asks a
// choice from each of its groups (a size, an extra), each choice with its
// price in naira over the dish's own. A basket line takes one choice per
// group, and the server prices it as the dish plus its choices from the
// copy, never from the form.

// ItemOption is one group of choices an item asks: one of them (a size),
// or with Any as many as Most, or none (extras; shopping plan P7, decision
// 6). Most is at least one and at most the choices; 0 reads as all of them.
type ItemOption struct {
	Name    string         `json:"name"`
	Choices []OptionChoice `json:"choices"`
	Any     bool           `json:"any,omitempty"`
	Most    int            `json:"most,omitempty"`
}

// Limit is the most choices the group takes: one, or for Any its Most.
func (g ItemOption) Limit() int {
	if !g.Any {
		return 1
	}
	if g.Most <= 0 || g.Most > len(g.Choices) {
		return len(g.Choices)
	}
	return g.Most
}

// OptionChoice is one choice, with what it adds to the price.
type OptionChoice struct {
	Name      string `json:"name"`
	PriceKobo int64  `json:"price_kobo"`
}

// LineOption is the choice a basket line took in one group.
type LineOption struct {
	Name      string `json:"name"`
	Choice    string `json:"choice"`
	PriceKobo int64  `json:"price_kobo"`
}

const (
	maxOptionGroups  = 5
	maxOptionChoices = 10
	maxOptionName    = 40
)

// ParseOptions reads an options cell: a list of groups, each a name and
// its choices, a choice a name and a price in naira (or a bare name, at no
// extra cost). What does not read is left out, so a typing slip in the
// table never hides the dish.
func ParseOptions(v any) []ItemOption {
	if s, ok := v.(string); ok {
		var x any
		if json.Unmarshal([]byte(s), &x) != nil {
			return nil
		}
		v = x
	}
	groups, _ := v.([]any)
	var out []ItemOption
	names := map[string]bool{}
	for _, g := range groups {
		m, _ := g.(map[string]any)
		name := optionName(m["name"])
		choices, _ := m["choices"].([]any)
		if name == "" || len(choices) == 0 {
			continue
		}
		// A line's choices are priced again by their group's name
		// (rechoose): a name typed twice in the table is told apart
		// ("Size 2"), and a choice typed twice in a group taken once.
		name = uniqueName(name, names)
		o := ItemOption{Name: name}
		seen := map[string]bool{}
		for _, c := range choices {
			var ch OptionChoice
			switch x := c.(type) {
			case string:
				ch.Name = optionName(x)
			case map[string]any:
				ch.Name = optionName(x["name"])
				if f, ok := num(x["price"]); ok && f >= 0 && f <= 10_000_000 {
					ch.PriceKobo = int64(math.Round(f * 100))
				}
			}
			if ch.Name != "" && !seen[strings.ToLower(ch.Name)] && len(o.Choices) < maxOptionChoices {
				seen[strings.ToLower(ch.Name)] = true
				o.Choices = append(o.Choices, ch)
			}
		}
		// "any": several or none, up to "most" (shopping plan P7).
		if b, ok := m["any"].(bool); ok && b {
			o.Any = true
			if f, ok := num(m["most"]); ok && f >= 1 {
				o.Most = int(f)
			}
			if o.Most >= len(o.Choices) {
				o.Most = 0
			}
		}
		if len(o.Choices) > 0 && len(out) < maxOptionGroups {
			names[strings.ToLower(name)] = true
			out = append(out, o)
		}
	}
	return out
}

// uniqueName is a group's name, or with a number after it ("Size 2") when
// an earlier group has it already.
func uniqueName(name string, taken map[string]bool) string {
	if !taken[strings.ToLower(name)] {
		return name
	}
	for n := 2; ; n++ {
		suffix := fmt.Sprintf(" %d", n)
		base := name
		if r := []rune(base); len(r)+len(suffix) > maxOptionName {
			base = string(r[:maxOptionName-len(suffix)])
		}
		if c := base + suffix; !taken[strings.ToLower(c)] {
			return c
		}
	}
}

func optionName(v any) string {
	s := str(v)
	if r := []rune(s); len(r) > maxOptionName {
		s = string(r[:maxOptionName])
	}
	if hasLink(s) {
		return ""
	}
	return s
}

// Choose takes a choice in each of an item's groups (by index; a group
// with none chosen takes its first, a group of any takes none) and is the
// line's options and what they add; ok is false for a choice the item
// does not have.
func (it Item) Choose(picked []int) ([]LineOption, int64, bool) {
	all := make([][]int, len(it.Options))
	for gi := range it.Options {
		if gi < len(picked) {
			all[gi] = []int{picked[gi]}
		}
	}
	return it.ChooseAll(all)
}

// ChooseAll takes the choices in each group (by index): one in a group of
// one (its first when none is given), and in a group of any up to its
// limit, each once, or none (shopping plan P7). ok is false for a choice
// the item does not have, or more than a group takes.
func (it Item) ChooseAll(picked [][]int) ([]LineOption, int64, bool) {
	var out []LineOption
	var add int64
	for gi, g := range it.Options {
		var idx []int
		if gi < len(picked) {
			idx = picked[gi]
		}
		if !g.Any && len(idx) == 0 {
			idx = []int{0}
		}
		if len(idx) > g.Limit() {
			return nil, 0, false
		}
		seen := map[int]bool{}
		for _, i := range idx {
			if i < 0 || i >= len(g.Choices) || seen[i] {
				return nil, 0, false
			}
			seen[i] = true
			c := g.Choices[i]
			out = append(out, LineOption{Name: g.Name, Choice: c.Name, PriceKobo: c.PriceKobo})
			add += c.PriceKobo
		}
	}
	return out, add, true
}

// rechoose prices a line's options again from the item as the table has
// it; ok is false when a group or a choice is gone, or a group takes no
// longer what the line took.
func (it Item) rechoose(opts []LineOption) (int64, bool) {
	var add int64
	k := 0
	for _, g := range it.Options {
		n := 0
		for k < len(opts) && opts[k].Name == g.Name {
			found := false
			for _, c := range g.Choices {
				if c.Name == opts[k].Choice {
					add += c.PriceKobo
					found = true
					break
				}
			}
			if !found {
				return 0, false
			}
			k++
			n++
		}
		if n > g.Limit() || (!g.Any && n != 1) {
			return 0, false
		}
	}
	if k != len(opts) {
		return 0, false
	}
	return add, true
}

// LineName is a line as the summary names it: "Jollof rice (Large,
// Plantain)".
func (l Line) LineName() string {
	if len(l.Options) == 0 {
		return l.Name
	}
	parts := make([]string, len(l.Options))
	for i, o := range l.Options {
		parts[i] = o.Choice
	}
	return l.Name + " (" + strings.Join(parts, ", ") + ")"
}

// LineWords is a line as the business and the buyer read it: its name with
// its choices, and the buyer's note ("Jollof rice (Large, Plantain) (note:
// no pepper)"; shopping plan P7).
func (l Line) LineWords() string {
	if l.Note == "" {
		return l.LineName()
	}
	return l.LineName() + " (note: " + l.Note + ")"
}

// OptionsCell is an item's groups as its options cell holds them, for the
// business's own item form (shopping plan P7): each group its name, its
// choices with their prices in naira, and whether it takes any, up to its
// most. ErrInvalid says what is wrong, as the shop would read it.
func OptionsCell(groups []ItemOption) ([]any, error) {
	if len(groups) > maxOptionGroups {
		return nil, fmt.Errorf("%w: an item has up to %d groups of choices", ErrInvalid, maxOptionGroups)
	}
	out := []any{}
	names := map[string]bool{}
	for _, g := range groups {
		name := strings.TrimSpace(g.Name)
		if name == "" || utf8.RuneCountInString(name) > maxOptionName || hasLink(name) {
			return nil, fmt.Errorf("%w: a group's name is 1 to %d characters, with no links", ErrInvalid, maxOptionName)
		}
		if names[strings.ToLower(name)] {
			return nil, fmt.Errorf("%w: two groups of choices are named %s; give each its own name", ErrInvalid, name)
		}
		names[strings.ToLower(name)] = true
		if g.Most < 0 {
			return nil, fmt.Errorf("%w: the most of %s a customer may choose is 1 or more", ErrInvalid, name)
		}
		if g.Most > 0 && !g.Any {
			return nil, fmt.Errorf("%w: %s takes up to a number of choices only when it takes any number", ErrInvalid, name)
		}
		if len(g.Choices) == 0 || len(g.Choices) > maxOptionChoices {
			return nil, fmt.Errorf("%w: %s has 1 to %d choices", ErrInvalid, name, maxOptionChoices)
		}
		var choices []any
		seen := map[string]bool{}
		for _, c := range g.Choices {
			cn := strings.TrimSpace(c.Name)
			if cn == "" || utf8.RuneCountInString(cn) > maxOptionName || hasLink(cn) || seen[strings.ToLower(cn)] {
				return nil, fmt.Errorf("%w: each choice of %s is 1 to %d characters, once, with no links", ErrInvalid, name, maxOptionName)
			}
			seen[strings.ToLower(cn)] = true
			if c.PriceKobo < 0 || c.PriceKobo > 1_000_000_000 {
				return nil, fmt.Errorf("%w: a choice adds ₦0 to ₦10,000,000", ErrInvalid)
			}
			ch := map[string]any{"name": cn}
			if c.PriceKobo > 0 {
				ch["price"] = float64(c.PriceKobo) / 100
			}
			choices = append(choices, ch)
		}
		cell := map[string]any{"name": name, "choices": choices}
		if g.Any {
			cell["any"] = true
			if g.Most > 0 && g.Most < len(g.Choices) {
				cell["most"] = g.Most
			}
		}
		out = append(out, cell)
	}
	return out, nil
}

package bizapps

import (
	"encoding/json"
	"slices"
	"strings"
)

// Changes says what a version changed from the one before it, in a few
// words each, the most worth knowing first; nothing for the same document.
func Changes(old, now *Document) []string {
	if old == nil {
		return []string{"The first version"}
	}
	if now == nil {
		return nil
	}
	var out, added, gone, other []string
	same := func(a, b any) bool {
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		return string(x) == string(y)
	}
	for _, c := range now.Commands {
		if was, ok := old.Command(c.Name); !ok {
			added = append(added, c.Name)
		} else if !same(was, c) {
			other = append(other, c.Name)
		}
	}
	for _, c := range old.Commands {
		if _, ok := now.Command(c.Name); !ok {
			gone = append(gone, c.Name)
		}
	}
	say := func(names []string, one, many string) {
		switch len(names) {
		case 0:
		case 1:
			out = append(out, one+": "+names[0])
		default:
			out = append(out, many+": "+strings.Join(names, ", "))
		}
	}
	is := func(changed bool, words string) {
		if changed {
			out = append(out, words)
		}
	}
	is(old.Handle != now.Handle, "Its word changed to /"+now.Handle)
	is(old.Name != now.Name, "Its name changed")
	is(!same(old.Connection, now.Connection), "Its address changed")
	say(added, "A new command", "New commands")
	say(gone, "A command taken out", "Commands taken out")
	say(other, "A command changed", "Commands changed")
	is(!same(old.Home, now.Home), "The home card changed")
	var more, less []string
	for _, x := range now.Sees {
		if !slices.Contains(old.Sees, x) {
			more = append(more, strings.ReplaceAll(x, "_", " "))
		}
	}
	for _, x := range old.Sees {
		if !slices.Contains(now.Sees, x) {
			less = append(less, strings.ReplaceAll(x, "_", " "))
		}
	}
	say(more, "Asks to see", "Asks to see")
	say(less, "No longer asks to see", "No longer asks to see")
	for _, w := range [][3]string{{ForBusinesses, "Businesses can add it", "Businesses can no longer add it"}, {ForPeople, "People can add it", "People can no longer add it"}} {
		is(!old.IsFor(w[0]) && now.IsFor(w[0]), w[1])
		is(old.IsFor(w[0]) && !now.IsFor(w[0]), w[2])
	}
	is(!same(old.Pin, now.Pin), "Its PIN changed")
	is(old.Pays != now.Pays, map[bool]string{true: "It takes payments", false: "It takes no payments"}[now.Pays])
	is(!same(old.Plans, now.Plans), "Its repeated payments changed")
	is(old.Accounts != now.Accounts, "Bringing an account changed")
	is(old.About != now.About || old.Colour != now.Colour, "How it looks changed")
	is(!same(old.Help, now.Help), "How to reach you changed")
	is(old.On != now.On, "What your system is told changed")
	return out
}

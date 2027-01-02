package bizapps

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The workflow of a start's command: a customers' tool over one table of
// the business's, written by Taskiem. Every read and change of a table that
// holds people's things carries who is asking (mine), so no start, and no
// drafted one, can show a person another's.

// today and now are the day and the time (14:05) in Lagos as the run started.
const (
	today = "string(timestamp(run.started_at) + duration('1h')).substring(0, 10)"
	now   = "string(timestamp(run.started_at) + duration('1h')).substring(11, 16)"
)

// clock is a time of day as a choice says it.
var clock = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// unshared is said to someone whose rows are found by their phone number,
// when the app may not see it.
const unshared = "Let this app see your phone number, under Your apps, to find what is yours"

// Workflow is the definition of the command c. tables gives each table's
// name as it was made, words the word each command's tool was given.
func (s *Start) Workflow(c StartCommand, tables, words map[string]string) (json.RawMessage, error) {
	t, ok := s.Table(c.Table)
	if !ok || c.Does == "" {
		return nil, fmt.Errorf("%s is answered by the business's own system", c.Name)
	}
	f := &startFlow{s: s, c: c, t: t, table: t.Name, words: words}
	if n := tables[t.Name]; n != "" {
		f.table = n
	}
	switch c.Does {
	case DoesShow:
		f.show()
	case DoesAdd:
		f.add()
	default:
		f.change()
	}
	name := Command{Name: c.Name, Title: c.Title}.Label()
	word := c.Name
	if w := words[c.Name]; w != "" {
		word = w
	}
	form := s.form(c, false)
	if form == nil {
		form = json.RawMessage(`{"type":"object","properties":{}}`)
	}
	settings := map[string]any{"timeout": "5m"}
	if f.key != "" {
		settings["concurrency_key"] = f.key
	}
	return json.Marshal(map[string]any{
		"schema": "wd/v1", "id": "wf_" + strings.ReplaceAll(word, "-", ""), "version": 1, "name": name, "description": c.About,
		"trigger": map[string]any{"type": "manual"}, "inputs": map[string]any{"schema": form}, "outputs": f.outputs, "steps": f.steps, "settings": settings,
		"tool": map[string]any{"name": clip(name, 40), "command": word, "about": c.About, "for": "customers", "icon": map[string]string{DoesShow: "search", DoesAdd: "list", DoesChange: "check"}[c.Does], "answer": f.answer},
	})
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

type startFlow struct {
	s       *Start
	c       StartCommand
	t       StartTable
	table   string
	words   map[string]string
	steps   []any
	outputs []any
	answer  map[string]any
	key     string
}

// asker is who is asking: who they are to the business, or, on its own
// WhatsApp number, where Taskiem knows no more, the number they write from.
const asker = "=has(trigger.customer.id) ? trigger.customer.id : trigger.customer.phone"

// mine keeps a table of people's things to the person asking.
func (f *startFlow) mine() []any {
	switch f.t.Whose {
	case WhoseAsker:
		return []any{map[string]any{"column": ColCustomer, "op": "eq", "value": asker}}
	case WhosePhone:
		// As a business writes a number: +234 803…, 234803…, 0803….
		const p = "has(trigger.customer.phone) ? "
		return []any{map[string]any{"column": ColPhone, "op": "in", "values": []any{
			"=" + p + "trigger.customer.phone : 'nobody'", "=" + p + "trigger.customer.phone.replace('+', '') : 'nobody'",
			"=" + p + "(trigger.customer.phone.startsWith('+234') ? '0' + trigger.customer.phone.substring(4) : trigger.customer.phone) : 'nobody'"}}}
	}
	return nil
}

// kept are the filters of what a command leaves out and starts from.
func (f *startFlow) kept() []any {
	var out []any
	for _, col := range slices.Sorted(maps.Keys(f.c.Without)) {
		out = append(out, map[string]any{"any": []any{map[string]any{"column": col, "op": "neq", "value": f.c.Without[col]}, map[string]any{"column": col, "op": "is_null"}}})
	}
	if f.c.From != "" {
		out = append(out, map[string]any{"column": f.c.From, "op": "gte", "value": "=" + today})
	}
	return out
}

func (f *startFlow) step(id, name, action string, input map[string]any, when string, needs ...string) {
	input["table"] = f.table
	st := map[string]any{"id": id, "type": "connector", "name": name, "connector": "xenibase@1", "action": action, "connection": "data_tables", "input": input}
	if when != "" {
		st["when"] = when
	}
	if len(needs) > 0 {
		st["needs"] = needs
	}
	f.steps = append(f.steps, st)
}

func (f *startFlow) read(id, name string, filters []any, limit int, needs ...string) {
	in := map[string]any{"limit": limit}
	if len(filters) > 0 {
		in["filters"] = filters
	}
	if f.c.Order != "" {
		by := []any{map[string]any{"column": f.c.Order, "desc": f.c.Last}}
		// On one day, by the time: what else a booking keeps free.
		for _, o := range f.s.Commands {
			if o.Table == f.c.Table && slices.Contains(o.Free, f.c.Order) {
				for _, col := range o.Free {
					if col != f.c.Order {
						by = append(by, map[string]any{"column": col, "desc": f.c.Last})
					}
				}
				break
			}
		}
		in["order"] = by
	}
	f.step(id, name, "read_rows", in, "", needs...)
}

// say is the last thing worked out: what the answer is drawn from.
func (f *startFlow) say(id string, out map[string]any, needs ...string) {
	st := map[string]any{"id": id, "type": "transform", "name": "What the answer says", "config": map[string]any{"output": out}}
	if len(needs) > 0 {
		st["needs"] = needs
	}
	f.steps = append(f.steps, st)
}

// out declares a step's values as what the answer may show.
func (f *startFlow) out(step, typ string, names ...string) {
	for _, n := range names {
		f.outputs = append(f.outputs, map[string]any{"name": n, "type": typ, "title": strings.ToUpper(n[:1]) + n[1:], "description": "What the person is shown", "value": "=steps." + step + ".output." + n, "public": true})
	}
}

// quoted is plain words in CEL's quotes.
func quoted(s string) string { return strconv.Quote(s) }

// word is a column of row in words, "" when it has none.
func (f *startFlow) word(row, col string) string {
	c, _ := f.t.column(col)
	return "(has(" + row + "." + col + ") && " + row + "." + col + " != null ? " + inWords(c, row+"."+col) + " : '')"
}

func inWords(c StartColumn, v string) string {
	switch {
	case c.Money:
		// In kobo first, so that nothing is lost: ₦1,500.50.
		k := "int(double(" + v + ") * 100.0 + (double(" + v + ") < 0.0 ? -0.5 : 0.5))"
		n := "(" + k + " / 100)"
		part := func(by string) string { return "string(1000 + " + n + by + " % 1000).substring(1)" }
		return "'₦' + (" + n + " < 1000 ? string(" + n + ") : " + n + " < 1000000 ? string(" + n + " / 1000) + ',' + " + part("") +
			" : string(" + n + " / 1000000) + ',' + " + part(" / 1000") + " + ',' + " + part("") + ")" +
			" + (" + k + " % 100 == 0 ? '' : '.' + string(100 + " + k + " % 100).substring(1))"
	case c.Type == "date":
		d := "timestamp(string(" + v + ").substring(0, 10) + 'T00:00:00Z')"
		return "['Sunday','Monday','Tuesday','Wednesday','Thursday','Friday','Saturday'][" + d + ".getDayOfWeek()] + ' ' + string(" + d + ".getDate()) + ' ' + " +
			"['January','February','March','April','May','June','July','August','September','October','November','December'][" + d + ".getMonth()]"
	case c.Type == "boolean":
		return "(" + v + " == true ? 'Yes' : 'No')"
	}
	return "string(" + v + ")"
}

func (f *startFlow) show() {
	filters := append(f.mine(), f.kept()...)
	for _, a := range f.c.Asks {
		filters = append(filters, map[string]any{"column": a, "op": "eq", "value": "=trigger.body." + a})
	}
	limit := 1
	if f.c.List {
		limit = 20
	}
	f.read("read", "Read "+f.t.Title, filters, limit)
	const rows = "steps.read.output.rows"
	if f.c.List {
		sub := []string{}
		if f.c.Sub != "" {
			sub = append(sub, f.word("r", f.c.Sub))
		}
		for _, col := range f.c.Lines {
			// Money and days say what they are: "Fees left ₦35,000".
			w := f.word("r", col)
			if x, _ := f.t.column(col); x.Money || x.Type == "date" {
				w = "(" + w + " == '' ? '' : " + quoted(x.Title+" ") + " + " + w + ")"
			}
			sub = append(sub, w)
		}
		row := "'title': " + f.word("r", f.c.Head) + ", 'sub': [" + strings.Join(sub, ", ") + "].filter(x, x != '').join(' · ')"
		item := map[string]any{"title": "=item.title", "sub": "=item.sub"}
		if f.c.State != "" {
			row += ", 'state': " + f.word("r", f.c.State)
			item["state"] = map[string]any{"text": "=item.state"}
		}
		if f.t.Whose != WhoseAll {
			row += ", 'ref': " + f.word("r", ColRef)
		}
		out := rows + ".map(r, {" + row + "})"
		if f.t.Whose == WhosePhone {
			none := "{'title': " + quoted(unshared) + ", 'sub': ''"
			if f.c.State != "" {
				none += ", 'state': ''"
			}
			out = "has(trigger.customer.phone) ? " + out + " : [" + none + ", 'ref': ''}]"
		}
		f.say("say", map[string]any{"rows": "=" + out}, "read")
		f.out("say", "list", "rows")
		f.answer = map[string]any{"type": "list", "from": "rows", "title": Command{Name: f.c.Name, Title: f.c.Title}.Label(), "empty": f.c.Empty, "item": item}
		if b := f.buttons("item.ref"); len(b) > 0 {
			f.answer["actions"] = b
		}
		return
	}
	first := func(col, none string) string {
		return "=size(" + rows + ") > 0 ? " + f.word(rows+"[0]", col) + " : " + none
	}
	if len(f.c.Tiles) > 0 {
		f.home(rows)
		return
	}
	say := map[string]any{"title": first(f.c.Head, f.nothing(f.c.Empty))}
	f.answer = map[string]any{"type": "card", "title": "=outputs.title"}
	f.put(say, first)
	f.say("say", say, "read")
}

// home draws the row as a home card: its name ("Next booking") and
// words over its figures. With no row it says so.
func (f *startFlow) home(rows string) {
	words := []string{f.word(rows+"[0]", f.c.Head)}
	for _, col := range append([]string{f.c.Sub, f.c.State}, f.c.Lines...) {
		if col != "" && !slices.Contains(f.c.Tiles, col) {
			words = append(words, f.word(rows+"[0]", col))
		}
	}
	f.answer = map[string]any{"type": "home", "text": "=outputs.title"}
	names := []string{"title"}
	say := map[string]any{"title": "=size(" + rows + ") > 0 ? [" + strings.Join(words, ", ") + "].filter(x, x != '').join(' · ') : " + f.nothing(f.c.Empty)}
	var tiles []any
	for i, col := range f.c.Tiles {
		n := "tile" + strconv.Itoa(i+1)
		x, _ := f.t.column(col)
		say[n], names = "=size("+rows+") > 0 ? "+f.word(rows+"[0]", col)+" : ''", append(names, n)
		tiles = append(tiles, map[string]any{"label": clip(x.Title, maxLabel), "value": "=outputs." + n})
	}
	f.answer["tiles"] = tiles
	if b := f.buttons("outputs.ref"); len(b) > 0 {
		f.answer["buttons"] = b
		if f.t.Whose != WhoseAll {
			say["ref"], names = "=size("+rows+") > 0 ? "+f.word(rows+"[0]", ColRef)+" : ''", append(names, "ref")
		}
	}
	f.out("say", "string", names...)
	f.say("say", say, "read")
}

// nothing is what is said when no row is found.
func (f *startFlow) nothing(empty string) string {
	if f.t.Whose == WhosePhone {
		return "(has(trigger.customer.phone) ? " + quoted(empty) + " : " + quoted(unshared) + ")"
	}
	return quoted(empty)
}

// put adds the card's sub, state, lines and buttons, each from a column.
func (f *startFlow) put(say map[string]any, from func(col, none string) string) {
	names := []string{"title"}
	if f.c.Sub != "" {
		say["sub"], names, f.answer["ref"] = from(f.c.Sub, "''"), append(names, "sub"), "=outputs.sub"
	}
	if f.c.State != "" {
		say["state"], names, f.answer["state"] = from(f.c.State, "''"), append(names, "state"), map[string]any{"text": "=outputs.state"}
	}
	var lines []any
	for i, col := range f.c.Lines {
		n := "line" + strconv.Itoa(i+1)
		x, _ := f.t.column(col)
		say[n], names = from(col, "''"), append(names, n)
		lines = append(lines, map[string]any{"label": x.Title, "value": "=outputs." + n})
	}
	if len(lines) > 0 {
		f.answer["lines"] = lines
	}
	if b := f.buttons("outputs.ref"); len(b) > 0 {
		f.answer["buttons"] = b
		if f.t.Whose != WhoseAll {
			say["ref"], names = from(ColRef, "''"), append(names, "ref")
		}
	}
	f.out("say", "string", names...)
}

func (f *startFlow) buttons(ref string) []any {
	var out []any
	for _, b := range f.c.Buttons {
		word := b.Command
		if w := f.words[b.Command]; w != "" {
			word = w
		}
		x := map[string]any{"label": b.Label, "tool": word}
		if b.Number {
			x["inputs"] = map[string]any{ColRef: "=" + ref}
		}
		out = append(out, x)
	}
	return out
}

// typed is a value of the form, null when it was left empty.
func typed(col string) string {
	return "=has(trigger.body." + col + ") ? trigger.body." + col + " : null"
}

func (f *startFlow) add() {
	// In turn: two people who want the same time wait for each other.
	yes := []string{}
	why := []string{}
	needs := []string{}
	no := func(ok, words string) {
		yes = append(yes, "("+ok+")")
		why = append(why, "!("+ok+") ? "+words)
	}
	if f.t.Whose == WhosePhone {
		// Without their number the row would be nobody's: not found again,
		// not counted, and nobody to reach.
		no("has(trigger.customer.phone)", quoted(unshared))
	}
	for _, a := range f.c.Asks {
		if c, _ := f.t.column(a); c.Type == "date" && slices.Contains(f.c.Free, a) {
			no("trigger.body."+a+" >= "+today, quoted("That day has passed. Choose another."))
		}
	}
	if f.c.Most > 0 {
		f.read("theirs", "What they have already", append(f.mine(), f.kept()...), f.c.Most)
		needs = append(needs, "theirs")
		f.key = asker
		no(fmt.Sprintf("size(steps.theirs.output.rows) < %d", f.c.Most), quoted(fmt.Sprintf("You have %d already, which is the most at once.", f.c.Most)))
	}
	if n := len(f.c.Free); n > 0 {
		filters := f.kept()
		same := f.c.Free
		last, _ := f.t.column(f.c.Free[n-1])
		if len(last.Choices) > 0 {
			same = f.c.Free[:n-1]
		}
		keys := []string{}
		for _, a := range same {
			filters = append(filters, map[string]any{"column": a, "op": "eq", "value": "=trigger.body." + a})
			keys = append(keys, "string(trigger.body."+a+")")
		}
		if f.key != "" {
			// Theirs are counted and the time is kept: all in one line, for a
			// run waits in one only.
			f.key = "=" + quoted(f.table)
		} else {
			f.key = "=" + strings.Join(append(keys, "''"), " + '/' + ")
		}
		f.read("taken", "What is taken", filters, 1000, needs...)
		needs = append(needs, "taken")
		if len(last.Choices) == 0 {
			no("size(steps.taken.output.rows) == 0", quoted("That is taken. Choose another."))
		} else {
			raw, _ := json.Marshal(last.Choices)
			// On the day itself, times that are gone are gone.
			gone := ""
			if i := slices.IndexFunc(same, func(a string) bool { x, _ := f.t.column(a); return x.Type == "date" }); i >= 0 && !slices.ContainsFunc(last.Choices, func(v string) bool { return !clock.MatchString(v) }) {
				gone = "trigger.body." + same[i] + " == " + today + " && %s <= " + now
				no("!("+fmt.Sprintf(gone, "trigger.body."+last.Name)+")", quoted("That time has passed. Choose another."))
				gone = " && !(" + fmt.Sprintf(gone, "t") + ")"
			}
			left := string(raw) + ".filter(t, !steps.taken.output.rows.exists(r, r." + last.Name + " == t)" + gone + ")"
			no("!steps.taken.output.rows.exists(r, r."+last.Name+" == trigger.body."+last.Name+")",
				"(size("+left+") == 0 ? "+quoted("Nothing is free then. Choose another day.")+" : "+quoted(last.Title+" ")+" + trigger.body."+last.Name+" + "+quoted(" is taken. Free: ")+" + "+left+".join(', '))")
		}
	}
	ok := "true"
	if len(yes) > 0 {
		ok = strings.Join(yes, " && ")
	}
	title := quoted(f.c.Done)
	for _, w := range slices.Backward(why) {
		title = w + " : (" + title + ")"
	}
	ref := "run.id.substring(size(run.id) - 6).upperAscii()"
	f.answer = map[string]any{"type": "card", "title": "=outputs.title"}
	say := map[string]any{"ok": "=" + ok, "title": "=" + title}
	row := map[string]any{ColRef: "=" + ref, ColName: "=has(trigger.customer.name) ? trigger.customer.name : null", ColPhone: "=has(trigger.customer.phone) ? trigger.customer.phone : null"}
	if f.t.Whose == WhoseAsker {
		row[ColCustomer] = asker
	}
	for _, a := range f.c.Asks {
		row[a] = typed(a)
	}
	for col, v := range f.c.Sets {
		row[col] = v
	}
	c := f.c
	if len(c.Lines) == 0 && c.Sub == "" {
		c.Lines = c.Asks[:min(len(c.Asks), maxStartLines)]
	}
	f.c = c
	f.put(say, func(col, none string) string {
		v := "''"
		switch set, isSet := c.Sets[col]; {
		case col == ColRef:
			v = ref
		case col == ColName:
			v = "(has(trigger.customer.name) ? trigger.customer.name : '')"
		case isSet:
			v = quoted(set)
		case slices.Contains(c.Asks, col):
			v = f.word("trigger.body", col)
		}
		if ok == "true" {
			return "=" + v
		}
		return "=" + ok + " ? " + v + " : " + none
	})
	f.say("say", say, needs...)
	f.step("save", "Add it to "+f.t.Title, "insert_rows", map[string]any{"row": row, "return": "minimal"}, "=steps.say.output.ok", "say")
}

func (f *startFlow) change() {
	one := append(f.mine(), map[string]any{"column": ColRef, "op": "eq", "value": "=trigger.body.ref.trim().upperAscii()"})
	f.read("find", "Find theirs", append(slices.Clone(one), f.kept()...), 1)
	set := map[string]any{}
	for _, a := range f.c.Asks {
		// Left empty, it stays as it was.
		was := "steps.find.output.rows[0]"
		set[a] = "=has(trigger.body." + a + ") ? trigger.body." + a + " : (has(" + was + "." + a + ") ? " + was + "." + a + " : null)"
	}
	for col, v := range f.c.Sets {
		set[col] = v
	}
	const rows = "steps.find.output.rows"
	empty := f.c.Empty
	if empty == "" {
		empty = "There is nothing of yours with that number."
	}
	say := map[string]any{"ok": "=size(" + rows + ") > 0", "title": "=size(" + rows + ") > 0 ? " + quoted(f.c.Done) + " : " + f.nothing(empty)}
	f.answer = map[string]any{"type": "card", "title": "=outputs.title"}
	f.put(say, func(col, none string) string {
		v := f.word(rows+"[0]", col)
		if w, isSet := f.c.Sets[col]; isSet {
			v = quoted(w)
		} else if slices.Contains(f.c.Asks, col) {
			v = "(has(trigger.body." + col + ") ? " + f.word("trigger.body", col) + " : " + v + ")"
		}
		return "=size(" + rows + ") > 0 ? " + v + " : " + none
	})
	f.say("say", say, "find")
	f.step("save", "Change it in "+f.t.Title, "update_rows", map[string]any{"filters": one, "set": set, "max_affected": 1, "return": "minimal"}, "=steps.say.output.ok", "say")
}

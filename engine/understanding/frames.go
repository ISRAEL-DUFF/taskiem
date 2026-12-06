package understanding

import (
	"slices"
	"strings"
)

// Frames: how a feature plugs in. A feature declares the reading it wants
// as a Frame: its type, its fields (each a kind of entity, needed or not,
// with the choices of a choice field) and examples; Fill puts the
// entities of an analysis into it. A chat action's fields
// (api/chat_actions.go) are a frame too, so an action can be filled from a
// message by the same readers (docs/spec/understanding.md, "Plugging a
// feature in").

// Field is one value a frame wants.
type Field struct {
	Name     string
	Kind     Kind
	Required bool
	// Anchor: without it there is no reading at all (a bank account's
	// number).
	Anchor bool
	// Choices are the values a choice field takes.
	Choices []string
	// Known are the kinds of the business's own things (Known.Kind) that
	// fill a known field ("payee", "staff"); any kind when empty.
	Known []string
}

// Example is a message and the values its reading must have: frames are
// tested on their examples.
type Example struct {
	Text string
	Want map[string]string
}

// Frame is a typed reading a feature wants.
type Frame struct {
	Type     string
	Fields   []Field
	Examples []Example
}

// Value is a field read.
type Value struct {
	Value      string   `json:"value"`
	Text       string   `json:"text,omitempty"`
	Confidence float64  `json:"confidence"`
	How        string   `json:"how,omitempty"`
	Others     []string `json:"others,omitempty"`
	Kobo       int64    `json:"kobo,omitempty"`
	Code       string   `json:"code,omitempty"`
	Listed     string   `json:"listed,omitempty"`
	Span       Span     `json:"span"`
}

// Reading is a frame filled from a message.
type Reading struct {
	Type string `json:"type"`
	// Found: the anchor was read (or the frame has none and something was).
	Found  bool             `json:"found"`
	Values map[string]Value `json:"values"`
	// Missing are the needed fields not read; Unsure those read with
	// doubt (two banks a misspelling is as close to, two amounts).
	Missing []string `json:"missing,omitempty"`
	Unsure  []string `json:"unsure,omitempty"`
	// Confidence is how sure the reading is as a whole: the anchor's
	// confidence, lowered for each needed field missing or unsure.
	Confidence float64 `json:"confidence"`
	// By is "rules", or "rules+model" when a model's answer, checked,
	// filled something in.
	By string `json:"by"`
	// Refused are the fields a model gave a value for that the message
	// does not hold (an invented bank, a number it was not shown).
	Refused []string `json:"refused,omitempty"`
	// AskModel says the rules are unsure of a message that looks like
	// something to do: a model may help (model.go).
	AskModel bool `json:"ask_model,omitempty"`
}

// Get is a field's value, "" when it was not read.
func (r Reading) Get(field string) string { return r.Values[field].Value }

// PayAccount is a bank account to pay: phase 1 of the engine.
var PayAccount = Frame{
	Type: "bank_account",
	Fields: []Field{
		{Name: "account_number", Kind: KindAccount, Required: true, Anchor: true},
		{Name: "bank", Kind: KindBank, Required: true},
		{Name: "name", Kind: KindName},
		{Name: "amount", Kind: KindAmount},
		{Name: "purpose", Kind: KindPurpose},
	},
	Examples: []Example{
		{"0123456789 Access, Francise John", map[string]string{"account_number": "0123456789", "bank": "Access Bank", "name": "Francise John"}},
		{"Francis John, 0123456789 Access Bank", map[string]string{"account_number": "0123456789", "bank": "Access Bank", "name": "Francis John"}},
		{"Access Bank: 0123456789\nName: Francis John", map[string]string{"account_number": "0123456789", "bank": "Access Bank", "name": "Francis John"}},
		{"Bank: Access Bank\nAccount Number: 0123456789\nAccount Name: Francis John", map[string]string{"account_number": "0123456789", "bank": "Access Bank", "name": "Francis John"}},
		{"pls send 45k to 0123456789 gtb chidi okeke for stock", map[string]string{"account_number": "0123456789", "bank": "Guaranty Trust Bank", "name": "chidi okeke", "amount": "4500000", "purpose": "stock"}},
		{"Order ref 1234567890", map[string]string{"account_number": ""}},
	},
}

// minField is the confidence below which an entity does not fill a field.
const minField = 0.5

// Fill puts the analysis's entities into the frame's fields: for each, the
// entity of its kind the readers are surest of. A payment's amount is the
// one said as money (several: the one after a word of paying), and its
// name the one nearest its account.
func (a *Analysis) Fill(f Frame) Reading {
	r := Reading{Type: f.Type, Values: map[string]Value{}, By: "rules"}
	anchorConf := -1.0
	for _, fd := range f.Fields {
		v, ok, unsure := a.fillField(fd)
		if unsure {
			r.Unsure = append(r.Unsure, fd.Name)
		}
		if ok || len(v.Others) > 0 {
			r.Values[fd.Name] = v
		}
		if !ok && fd.Required {
			r.Missing = append(r.Missing, fd.Name)
		}
		if fd.Anchor {
			anchorConf = 0
			if ok {
				anchorConf = v.Confidence
			}
		}
	}
	switch {
	case anchorConf > 0:
		r.Found = true
		r.Confidence = anchorConf
	case anchorConf < 0 && len(r.Values) > 0:
		r.Found = true
		r.Confidence = 1
		for _, v := range r.Values {
			r.Confidence = min(r.Confidence, v.Confidence)
		}
	}
	if !r.Found {
		r.Values = map[string]Value{}
		r.Missing = nil
		r.Unsure = nil
		for _, fd := range f.Fields {
			if fd.Required {
				r.Missing = append(r.Missing, fd.Name)
			}
		}
	} else {
		for _, fd := range f.Fields {
			if fd.Anchor || !fd.Required {
				continue
			}
			if v, ok := r.Values[fd.Name]; ok {
				r.Confidence *= 0.7 + 0.3*v.Confidence
			} else {
				r.Confidence *= 0.85
			}
		}
		r.Confidence = clamp(r.Confidence)
	}
	r.AskModel = a.askModel(f, r)
	return r
}

// fillField is the value of one field, whether it was read, and whether
// it is in doubt.
func (a *Analysis) fillField(fd Field) (Value, bool, bool) {
	val := func(e Entity) Value {
		return Value{Value: e.Value, Text: e.Text, Confidence: e.Confidence, How: e.How, Others: e.Others, Kobo: e.Kobo, Code: e.Code, Listed: e.Listed, Span: e.Span}
	}
	switch fd.Kind {
	case KindAmount:
		e, ok := a.payAmount()
		if !ok {
			// Several said as money, and none the one to pay.
			n := 0
			for _, x := range a.All(KindAmount) {
				if x.Confidence >= minField {
					n++
				}
			}
			return Value{}, false, n > 1
		}
		return val(e), true, false
	case KindName:
		acct, hasAcct := a.Best(KindAccount)
		var best Entity
		found := false
		for _, e := range a.All(KindName) {
			if e.Confidence < minField {
				continue
			}
			better := !found || e.Confidence > best.Confidence
			if found && hasAcct && e.Confidence == best.Confidence {
				better = abs(e.Line-acct.Line) < abs(best.Line-acct.Line)
			}
			if better {
				best, found = e, true
			}
		}
		if !found {
			return Value{}, false, false
		}
		// Two names as sure as each other, neither by a label: in doubt.
		unsure := false
		for _, e := range a.All(KindName) {
			if e.Span != best.Span && e.Confidence == best.Confidence && best.How != "label" {
				unsure = true
			}
		}
		return val(best), true, unsure
	case KindChoice:
		return a.fillChoice(fd)
	case KindText:
		return Value{}, false, false
	}
	var best Entity
	found := false
	for _, e := range a.knownOf(fd, a.All(fd.Kind)) {
		if e.Value == "" && len(e.Others) > 0 {
			continue
		}
		if e.Confidence >= minField && (!found || e.Confidence > best.Confidence) {
			best, found = e, true
		}
	}
	unsure := false
	for _, e := range a.knownOf(fd, a.All(fd.Kind)) {
		switch {
		case e.Value == "" && len(e.Others) > 0:
			// A misspelling as close to two banks: said, never picked.
			if !found {
				return Value{Others: e.Others, Text: e.Text, Span: e.Span, Confidence: e.Confidence, How: e.How}, false, true
			}
		case found && e.Value != best.Value && e.Confidence >= minField && e.Confidence >= best.Confidence-0.05 && fd.Kind != KindPurpose:
			unsure = true
		}
	}
	if !found {
		return Value{}, false, false
	}
	return val(best), true, unsure
}

// KnownOf are the business's own things found of these kinds, as a known
// field of them takes them (knownOf).
func (a *Analysis) KnownOf(kinds []string) []Entity {
	return a.knownOf(Field{Kind: KindKnown, Known: kinds}, a.All(KindKnown))
}

// knownOf are the entities of a known field's kinds (Field.Known): a
// payee field is never filled by a member of staff. Of a reading in doubt
// between things (Others), those of its kinds; when one is left, it is
// that one. Entities of other kinds pass as they are.
func (a *Analysis) knownOf(fd Field, es []Entity) []Entity {
	if fd.Kind != KindKnown || len(fd.Known) == 0 {
		return es
	}
	// fieldKind is the first of a thing's kinds the field takes: a thing
	// listed as staff and rider fills a rider field as a rider.
	fieldKind := func(kinds []string) string {
		for _, k := range kinds {
			if slices.Contains(fd.Known, k) {
				return k
			}
		}
		return ""
	}
	var out []Entity
	for _, e := range es {
		if len(e.Others) == 0 {
			if k := fieldKind(KindsOf(e)); k != "" {
				e.Code = k
				out = append(out, e)
			}
			continue
		}
		var others []string
		for _, o := range e.Others {
			if fieldKind(a.knownKinds(o)) != "" {
				others = append(others, o)
			}
		}
		switch len(others) {
		case 0:
		case 1:
			e.Value, e.Code, e.Others, e.Confidence = others[0], fieldKind(a.knownKinds(others[0])), nil, 0.8
			out = append(out, e)
		default:
			e.Others = others
			out = append(out, e)
		}
	}
	return out
}

// fillChoice is the choice of a choice field the words name.
func (a *Analysis) fillChoice(fd Field) (Value, bool, bool) {
	text := " " + strings.Join(strings.Fields(fold(a.Text)), " ") + " "
	var hits []string
	for _, c := range fd.Choices {
		f := strings.Join(strings.Fields(fold(c)), " ")
		f = strings.TrimPrefix(strings.TrimPrefix(f, "a "), "an ")
		if f != "" && strings.Contains(text, " "+f+" ") {
			hits = append(hits, c)
		}
	}
	switch len(hits) {
	case 0:
		return Value{}, false, false
	case 1:
		return Value{Value: hits[0], Confidence: 0.8, How: "choice"}, true, false
	}
	return Value{Others: hits, Confidence: 0.4, How: "choice"}, false, true
}

// askModel says whether a model may help: the message looks like
// something to do (a number that may be an account, money, a word of
// paying) and the rules are unsure of it, or left words they could not
// place where a needed field is missing.
func (a *Analysis) askModel(f Frame, r Reading) bool {
	if !a.Actionable() {
		return false
	}
	if !r.Found {
		// A number that may be an account the rules did not believe.
		for _, fd := range f.Fields {
			if fd.Anchor {
				for _, e := range a.All(fd.Kind) {
					if e.Confidence >= 0.3 {
						return true
					}
				}
			}
		}
		return false
	}
	if len(r.Unsure) > 0 {
		return true
	}
	if len(r.Missing) > 0 || r.Values["name"].Value == "" && slices.ContainsFunc(f.Fields, func(fd Field) bool { return fd.Kind == KindName }) {
		return len(a.Leftover()) > 0
	}
	return false
}

// Actionable reports whether the message looks like something to do: a
// word of paying, money, or ten digits.
func (a *Analysis) Actionable() bool {
	for _, t := range a.doc.toks {
		if t.typ == tWord && actionWords[t.canon] {
			return true
		}
	}
	for _, e := range a.Entities {
		if e.Kind == KindAccount || e.Kind == KindAmount && e.Confidence >= minField {
			return true
		}
	}
	return false
}

// Leftover are the words no reader placed: not an entity, a label, a
// filler or an everyday word. A model may be asked about them.
func (a *Analysis) Leftover() []string {
	var out []string
	for i, t := range a.doc.toks {
		if a.used[i] || t.typ != tWord || filler[t.canon] || notNameWords[t.canon] || refWords[t.canon] || bankTails[t.canon] || len(t.fold) < 3 {
			continue
		}
		covered := false
		for _, e := range a.Entities {
			if t.start >= e.Span.Start && t.end <= e.Span.End {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, t.text)
		}
	}
	return out
}

// ReadPayment reads words for a bank account to pay.
func ReadPayment(text string, opt Options) Reading {
	return Read(text, opt).Fill(PayAccount)
}

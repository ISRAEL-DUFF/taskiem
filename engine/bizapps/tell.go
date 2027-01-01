package bizapps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"time"
)

// A message a company starts (docs/contracts/app-v1.md, "Messages you
// start"; spec §12.4): only to people who added its app and did not mute
// it, of a few kinds, and not often.

// The kinds of a message.
const (
	TellDue      = "due"      // something is owed or due soon
	TellDone     = "done"     // something they asked for has happened
	TellChanged  = "changed"  // something of theirs is not as it was
	TellAsk      = "ask"      // a yes or a no
	TellSecurity = "security" // somebody may be in their account
	TellOffer    = "offer"    // only to those who turned offers on
)

// TellKinds are all of them.
var TellKinds = []string{TellDue, TellDone, TellChanged, TellAsk, TellSecurity, TellOffer}

const (
	// TellDay is how many messages one person gets from one app in a day,
	// and how many about their security beside those.
	TellDay = 3
	// tellDueWeek is how many of kind due they get in seven days.
	tellDueWeek = 3
	minAskFor   = time.Hour
	maxAskFor   = 6 * 24 * time.Hour
	week        = 7 * 24 * time.Hour
)

// Tell is a message a company starts.
type Tell struct {
	Customer string `json:"customer"`
	// ID is the company's own name for it: the same one twice is once.
	ID     string          `json:"id"`
	Kind   string          `json:"kind"`
	Answer json.RawMessage `json:"answer"`
	// Yes and No are the words on the two buttons of an ask, and For is
	// how long it may be answered.
	Yes string `json:"yes,omitempty"`
	No  string `json:"no,omitempty"`
	For string `json:"for,omitempty"`
	// Shown is the answer, read and cut to what Taskiem draws.
	Shown *Answer `json:"-"`
}

// Event tells a company what a person said to one of its asks.
type Event struct {
	// ID is the company's own name for the message.
	ID  string `json:"id"`
	Yes bool   `json:"yes"`
}

var tellIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,63}$`)

// ReadTell reads a message, or says what is wrong with it.
func ReadTell(raw []byte, doc *Document, links []string) (Tell, error) {
	wrong := func(format string, args ...any) (Tell, error) {
		return Tell{}, fmt.Errorf("%w: %s", ErrAnswer, fmt.Sprintf(format, args...))
	}
	var t Tell
	if err := json.Unmarshal(raw, &t); err != nil {
		return wrong("the message is not of the contract's shape: %s", plainJSON(err))
	}
	if !tellIDRe.MatchString(t.ID) {
		return wrong("id is your own name for the message, 1 to 64 letters, digits, dots, dashes, underscores, colons or slashes")
	}
	if !slices.Contains(TellKinds, t.Kind) {
		return wrong("kind is %q; it is due, done, changed, ask, security or offer", t.Kind)
	}
	if t.Answer == nil {
		return wrong("it has no answer: what the person is shown")
	}
	body, err := json.Marshal(map[string]json.RawMessage{"answer": t.Answer})
	if err != nil {
		return wrong("the answer is not JSON")
	}
	reply, err := ReadReply(body, doc, links)
	if err != nil {
		return Tell{}, err
	}
	t.Shown = reply.Answer
	r := reader{doc: doc, links: links}
	switch {
	case !slices.Contains([]string{TypeText, TypeCard, TypeList, TypeSteps}, t.Shown.Type):
		return wrong("a message is a text, a card, a list or steps, not one of type %s", t.Shown.Type)
	case t.Kind != TellAsk && (t.Yes != "" || t.No != "" || t.For != ""):
		return wrong("yes, no and for are for a message of kind ask")
	case t.Kind == TellAsk:
		if len(appButtonsOf(t.Shown)) > 0 {
			return wrong("a message of kind ask has two buttons, yes and no, and no others")
		}
		if t.Yes == "" {
			t.Yes = "Yes"
		}
		if t.No == "" {
			t.No = "No"
		}
		t.Yes, t.No = r.text("yes", t.Yes, maxLabel, true), r.text("no", t.No, maxLabel, true)
		if t.For != "" {
			if d, err := time.ParseDuration(t.For); err != nil || d < minAskFor || d > maxAskFor {
				r.fail("for is %q; say how long they have as \"24h\", from an hour to 144h", t.For)
			}
		}
	}
	if r.wrong != "" {
		return wrong("%s", r.wrong)
	}
	return t, nil
}

func appButtonsOf(a *Answer) []Button {
	out := slices.Clone(a.Buttons)
	for _, r := range a.Rows {
		if r.Button != nil {
			out = append(out, *r.Button)
		}
	}
	return out
}

// Until is when an ask shown now can no longer be answered.
func (t Tell) Until(now time.Time) time.Time {
	d, err := time.ParseDuration(t.For)
	if err != nil {
		d = 3 * 24 * time.Hour
	}
	return now.Add(min(max(d, minAskFor), maxAskFor))
}

// Told is a message one person was shown, of one app, and when.
type Told struct {
	Kind string
	At   time.Time
}

// TellAfter is when a message of a kind may be shown to a person who was
// shown these before: now, or later, with why. loc is where the person's
// day is; told need only go back seven days.
func TellAfter(kind string, now time.Time, loc *time.Location, told []Told) (time.Time, string) {
	// Hours of the day it may come in.
	from, to, hours := 7, 21, "between 7 in the morning and 9 at night"
	switch kind {
	case TellSecurity:
		from, to = 0, 24
	case TellDue:
		from, to, hours = 8, 18, "about what is due, between 8 in the morning and 6 in the evening"
	}
	at, why := now, ""
	for range 32 { // each round moves it on; it settles in a few
		d := at.In(loc)
		midnight := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
		day, kinds, last := 0, 0, time.Time{}
		for _, t := range told {
			if (t.Kind == TellSecurity) == (kind == TellSecurity) && !t.At.Before(midnight) {
				day++
			}
			if t.Kind == kind && at.Sub(t.At) < week {
				if kinds++; last.IsZero() || t.At.Before(last) {
					last = t.At
				}
			}
			if kind == TellDue && t.Kind == TellDue && !t.At.Before(midnight) {
				day = TellDay
			}
		}
		next := midnight.AddDate(0, 0, 1)
		switch {
		case kind == TellOffer && kinds >= 1:
			at, why = last.Add(week), "One offer a week is the most."
		case kind == TellDue && kinds >= tellDueWeek:
			at, why = last.Add(week), "Three in a week about what is due is the most."
		case day >= TellDay && kind == TellDue:
			at, why = next.Add(time.Duration(from)*time.Hour), "One a day about what is due, and three of all kinds, is the most."
		case day >= TellDay:
			at, why = next.Add(time.Duration(from)*time.Hour), "Three a day is the most."
		case d.Hour() < from:
			at, why = midnight.Add(time.Duration(from)*time.Hour), "Messages go out "+hours+"."
		case d.Hour() >= to:
			at, why = next.Add(time.Duration(from)*time.Hour), "Messages go out "+hours+"."
		default:
			return at, why
		}
	}
	return at, why
}

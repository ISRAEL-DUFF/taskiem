package api

// The day and the time in a sentence, taken out of it (docs/spec/voice.md
// §46, VT7): "tomorrow at 10", "on 30 December", "in two hours", "every
// morning", "every Friday at 4". What is left is what is to be done, for a
// task to someone or a reminder to oneself.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// saidWhen is when something is to be done: once, or each time.
type saidWhen struct {
	Due    *time.Time
	Repeat *taskRepeatIn
}

func (w saidWhen) said() bool { return w.Due != nil || w.Repeat != nil }

const (
	wsPart  = `(morning|afternoon|evening|night)`
	wsDays  = `(monday|tuesday|wednesday|thursday|friday|saturday|sunday)`
	wsDay3  = `(mon|tues?|wed|thur?s?|fri|sat|sun)`
	wsMonth = `(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)`
	wsNth   = `(?:st|nd|rd|th)`
	wsOn    = `(?:(?:on|by|for|before)\s+)?`
	wsAmPm  = `(a\.?m\.?|p\.?m\.?)`
	wsHalf  = `(?:\s+(?:in\s+the\s+)?` + wsPart + `)?`
)

// whenKind is a way of saying when, at the start of the words or at their
// end; group is what it says: the day, or the time of it.
type whenKind struct {
	start, end *regexp.Regexp
	group      string
	read       func(m []string, x *whenFound) bool
}

type whenFound struct {
	every  string // day, or mon … sun
	day    time.Time
	after  time.Duration
	part   string
	h, mi  int
	clock  bool
	sure   bool // am or pm was said, or minutes past twelve
	today  time.Time
	now    time.Time
	weekly bool // a weekday was said, not a date
}

func whenOf(group, re string, read func(m []string, x *whenFound) bool) whenKind {
	return whenKind{
		start: regexp.MustCompile(`(?i)^(?:` + re + `)(?:[\s,:]+|$)`),
		end:   regexp.MustCompile(`(?i)(?:^|[\s,]+)(?:` + re + `)[\s.,!]*$`),
		group: group, read: read,
	}
}

var saidNumber = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "ten": 10}

var whenKinds = []whenKind{
	whenOf("day", `(?:every|each)\s+(?:(day|morning|afternoon|evening|night)|`+wsDays+`)s?`+wsHalf, func(m []string, x *whenFound) bool {
		x.every, x.part = "day", strings.ToLower(m[3])
		switch one := strings.ToLower(m[1]); {
		case m[2] != "":
			x.every = strings.ToLower(m[2])[:3]
		case one != "day":
			x.part = one
		}
		return true
	}),
	whenOf("day", `every\s?day|daily`, func(_ []string, x *whenFound) bool { x.every = "day"; return true }),
	whenOf("day", `in\s+(?:about\s+)?(\d{1,3}|an?|one|two|three|four|five|six|ten|half\s+an)\s+(minute|min|hour|hr|day|week)s?(?:'?s?\s+time)?`, func(m []string, x *whenFound) bool {
		n, unit := saidNumber[strings.ToLower(m[1])], strings.ToLower(m[2])
		if d, err := strconv.Atoi(m[1]); err == nil {
			n = d
		}
		switch {
		case strings.HasPrefix(strings.ToLower(m[1]), "half"):
			x.after = 30 * time.Minute
			return unit == "hour" || unit == "hr"
		case strings.HasPrefix(unit, "min"):
			x.after = time.Duration(n) * time.Minute
		case strings.HasPrefix(unit, "h"):
			x.after = time.Duration(n) * time.Hour
		case unit == "day":
			x.day = x.today.AddDate(0, 0, n)
		default:
			x.day = x.today.AddDate(0, 0, 7*n)
		}
		return n > 0
	}),
	whenOf("day", wsOn+`(\d{4}-\d{2}-\d{2})`, func(m []string, x *whenFound) bool {
		d, err := time.ParseInLocation("2006-01-02", m[1], storefront.Lagos)
		x.day = d
		return err == nil
	}),
	whenOf("day", wsOn+`(?:the\s+)?(?:(day\s+after\s+tomorrow|next\s+tomorrow)|(today|tomorrow|tonight)|(next\s+week)|(this\s+`+wsPart+`))`+wsHalf, func(m []string, x *whenFound) bool {
		x.part = strings.ToLower(m[6])
		switch {
		case m[1] != "":
			x.day = x.today.AddDate(0, 0, 2)
		case strings.EqualFold(m[2], "tomorrow"):
			x.day = x.today.AddDate(0, 0, 1)
		case strings.EqualFold(m[2], "tonight"):
			x.day, x.part = x.today, "night"
		case m[3] != "":
			x.day = x.today.AddDate(0, 0, (8-int(x.today.Weekday()))%7)
			if !x.day.After(x.today) {
				x.day = x.day.AddDate(0, 0, 7)
			}
		case m[4] != "":
			x.day, x.part = x.today, strings.ToLower(m[5])
		default:
			x.day = x.today
		}
		return true
	}),
	whenOf("day", wsOn+`(?:(this|next|coming)\s+)?`+wsDays+wsHalf, func(m []string, x *whenFound) bool { return x.weekday(m[1], m[2], m[3]) }),
	// Short, only after a word that says it is a day: "dry it in the sun".
	whenOf("day", `(on|by|this|next|before)\s+`+wsDay3+wsHalf, func(m []string, x *whenFound) bool { return x.weekday(m[1], m[2], m[3]) }),
	whenOf("day", wsOn+`(?:the\s+)?(\d{1,2})`+wsNth+`?\s+(?:of\s+)?`+wsMonth+`(?:,?\s+(\d{4}))?`+wsHalf, func(m []string, x *whenFound) bool { return x.date(m[1], m[2], m[3], m[4]) }),
	whenOf("day", wsOn+wsMonth+`\s+(?:the\s+)?(\d{1,2})`+wsNth+`?(?:,?\s+(\d{4}))?`+wsHalf, func(m []string, x *whenFound) bool { return x.date(m[2], m[1], m[3], m[4]) }),
	whenOf("day", `(?:on|by|before)\s+the\s+(\d{1,2})`+wsNth+wsHalf, func(m []string, x *whenFound) bool {
		n, _ := strconv.Atoi(m[1])
		x.part = strings.ToLower(m[2])
		for i := range 62 {
			if d := x.today.AddDate(0, 0, i); d.Day() == n {
				x.day = d
				return true
			}
		}
		return false
	}),
	whenOf("clock", `(?:(?:at|by|before|around)\s+)?(?:12\s+)?(noon|midday|midnight)`, func(m []string, x *whenFound) bool {
		x.clock, x.sure, x.h = true, true, 12
		if strings.EqualFold(m[1], "midnight") {
			x.h, x.mi = 23, 59
		}
		return true
	}),
	// "at 10", "by 3pm", "8:30", "7 in the morning": a number alone, or
	// "by 2", is no time.
	whenOf("clock", `(?:(at|around)\s+|(?:by|before|from)\s+)?(half\s+past\s+)?(\d{1,2})(?:[:.](\d{2}))?\s*(o'?\s?clock)?\s*`+wsAmPm+`?(?:\s*(?:in\s+the\s+`+wsPart+`|at\s+(night)))?`, func(m []string, x *whenFound) bool {
		h, _ := strconv.Atoi(m[3])
		mi := atoiOr(m[4])
		part := strings.ToLower(m[7] + m[8])
		// "by 8" is a time when a day of it is said.
		day := !x.day.IsZero() || x.every != ""
		if day = day && len(m[0]) > 2 && strings.Contains(strings.ToLower(m[0]), "by "); !day && m[1] == "" && m[2] == "" && m[4] == "" && m[5] == "" && m[6] == "" && part == "" || h > 23 || mi > 59 {
			return false
		}
		if m[2] != "" {
			mi = 30
		}
		ampm := strings.ToLower(strings.ReplaceAll(m[6], ".", ""))
		if ampm != "" && (h == 0 || h > 12) && (ampm != "pm" || h <= 12) {
			return false
		}
		switch {
		case ampm == "pm" && h < 12, ampm == "" && h < 12 && (part == "afternoon" || part == "evening" || part == "night" && h > 4):
			h += 12
		case ampm == "am" && h == 12:
			h = 0
		}
		x.clock, x.h, x.mi = true, h, mi
		// "08:00" is as a clock shows it; "at 10" may be either.
		x.sure = ampm != "" || part != "" || h > 12 || h == 0 || m[4] != "" && len(m[3]) == 2 && m[2] == ""
		return true
	}),
	whenOf("clock", `in\s+the\s+`+wsPart, func(m []string, x *whenFound) bool {
		if x.part != "" {
			return false
		}
		x.part = strings.ToLower(m[1])
		return true
	}),
}

func (x *whenFound) weekday(which, name, part string) bool {
	x.part, x.weekly = strings.ToLower(part), true
	for i := range 7 {
		if d := x.today.AddDate(0, 0, i); strings.EqualFold(d.Format("Mon"), name[:3]) {
			x.day = d
			// "next Saturday" is of the week after this one, as a booking's
			// is (namedDay).
			if strings.EqualFold(which, "next") && i <= (7-int(x.today.Weekday()))%7 {
				x.day = d.AddDate(0, 0, 7)
			}
			return true
		}
	}
	return false
}

func (x *whenFound) date(day, month, year, part string) bool {
	x.part = strings.ToLower(part)
	y := x.today.Year()
	if year != "" {
		y, _ = strconv.Atoi(year)
	}
	month = strings.ToLower(month)[:3]
	d, err := time.ParseInLocation("2 Jan 2006", strings.TrimLeft(day, "0")+" "+strings.ToUpper(month[:1])+month[1:]+" "+strconv.Itoa(y), storefront.Lagos)
	if err != nil {
		return false
	}
	if year == "" && d.Before(x.today) {
		d = d.AddDate(1, 0, 0)
	}
	x.day = d
	return true
}

// whenParts are the hours a part of the day stands for, when no time of it
// is said.
var whenParts = map[string]int{"morning": 8, "afternoon": 13, "evening": 18, "night": 20}

var whenDayDate = regexp.MustCompile(`(?i)\b(?:(?:this|next|coming)\s+)?(?:mon|tues|wednes|thurs|fri|satur|sun)day,?\s+((?:the\s+)?\d{1,2}(?:st|nd|rd|th)?\s+(?:of\s+)?(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\b|(?:january|february|march|april|may|june|july|august|september|october|november|december)\s+(?:the\s+)?\d{1,2}(?:st|nd|rd|th)?\b)`)

var whenDayBy = regexp.MustCompile(`(?i)\s+((?:on\s+)?(?:(?:this|next)\s+)?(?:today|tomorrow|tonight|` + wsDays[1:len(wsDays)-1] + `)(?:\s+(?:morning|afternoon|evening|night))?)\s+(by\s+\d{1,2})[\s.,!]*$`)

// takeWhen takes the day and the time out of the words; what is left is
// what is to be done. dayAt is the hour of a day said alone. False when
// when was said and cannot be: it is over.
func takeWhen(words string, now time.Time, dayAt int) (rest string, w saidWhen, ok bool) {
	now = now.In(storefront.Lagos)
	// "tomorrow by 8": the time is read once its day is.
	rest = whenDayBy.ReplaceAllString(strings.TrimSpace(words), " $2 $1")
	// "Friday 1 January" is that date: its weekday says no more.
	rest = whenDayDate.ReplaceAllString(rest, "$1")
	x := whenFound{now: now, today: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)}
	have := map[string]bool{}
	take := func(atStart bool) {
		for again := true; again; {
			again = false
			for _, k := range whenKinds {
				if have[k.group] {
					continue
				}
				re := k.end
				if atStart {
					re = k.start
				}
				at := re.FindStringSubmatchIndex(rest)
				if at == nil {
					continue
				}
				m := make([]string, len(at)/2)
				for i := range m {
					if at[2*i] >= 0 {
						m[i] = rest[at[2*i]:at[2*i+1]]
					}
				}
				try := x
				if !k.read(m, &try) {
					continue
				}
				x, again = try, true
				have[k.group] = true
				rest = strings.TrimSpace(rest[:at[0]] + rest[at[1]:])
				break
			}
		}
	}
	take(true)
	take(false)
	rest = strings.Trim(rest, " ,;:")
	if len(have) == 0 {
		return rest, w, true
	}
	if x.after > 0 {
		at := now.Add(x.after).Truncate(time.Minute)
		return rest, saidWhen{Due: &at}, !x.clock
	}
	h, mi := x.h, x.mi
	switch {
	case !x.clock && x.part != "":
		h = whenParts[x.part]
	case !x.clock:
		h = dayAt
	case !x.sure && x.part == "night" && h >= 1 && h <= 4 && !x.day.IsZero():
		x.day = x.day.AddDate(0, 0, 1) // "tomorrow night by 2" is past midnight
	case !x.sure && h < 12 && (x.part == "afternoon" || x.part == "evening" || x.part == "night"):
		h += 12
	case !x.sure && x.part == "" && h >= 1 && h <= 6:
		h += 12 // "at 3" is in the afternoon
	}
	if x.every != "" {
		r := &taskRepeatIn{Every: "day", At: fmt.Sprintf("%02d:%02d", h, mi)}
		if x.every != "day" {
			r.Every, r.Day = "week", x.every
		}
		return rest, saidWhen{Repeat: r}, true
	}
	day := x.day
	if day.IsZero() {
		day = x.today
	}
	at := time.Date(day.Year(), day.Month(), day.Day(), h, mi, 0, 0, storefront.Lagos)
	if !at.After(now) {
		switch evening := at.Add(12 * time.Hour); {
		case x.clock && !x.sure && x.part == "" && h < 12 && evening.After(now):
			at = evening // "at 8", said at ten in the morning
		case x.day.IsZero():
			at = at.AddDate(0, 0, 1)
		case x.weekly:
			at = at.AddDate(0, 0, 7)
		case !x.clock && day.Equal(x.today):
			at = now.Add(time.Hour).Truncate(time.Minute) // "today", said in the evening
		default:
			return rest, w, false
		}
	}
	return rest, saidWhen{Due: &at}, true
}

// words is when, as a question has it: "tomorrow at 10:00", "every Friday
// at 09:00".
func (w saidWhen) words(now time.Time) string {
	if r := w.Repeat; r != nil {
		if r.Every == "day" {
			return "every day at " + r.At
		}
		return "every " + dayNamed(r.Day) + " at " + r.At
	}
	if w.Due == nil {
		return ""
	}
	return atWords(*w.Due, now)
}

func atWords(due, now time.Time) string {
	d, n := due.In(storefront.Lagos), now.In(storefront.Lagos)
	switch d.Format("2006-01-02") {
	case n.Format("2006-01-02"):
		return "today at " + d.Format("15:04")
	case n.AddDate(0, 0, 1).Format("2006-01-02"):
		return "tomorrow at " + d.Format("15:04")
	}
	if d.Year() != n.Year() {
		return "on " + d.Format("Mon 2 Jan 2006, 15:04")
	}
	return "on " + d.Format("Mon 2 Jan, 15:04")
}

// dayNamed is "Friday" for fri.
func dayNamed(short string) string {
	for i := range 7 {
		if d := time.Date(2024, 1, 1+i, 0, 0, 0, 0, time.UTC); strings.EqualFold(d.Format("Mon"), short) {
			return d.Format("Monday")
		}
	}
	return short
}

// cmd is when as a command has it, the same whenever it is read:
// "2026-12-25 10:00", "every day at 08:00".
func (w saidWhen) cmd() string {
	if r := w.Repeat; r != nil {
		if r.Every == "day" {
			return "every day at " + r.At
		}
		return "every " + strings.ToLower(dayNamed(r.Day)) + " at " + r.At
	}
	if w.Due == nil {
		return ""
	}
	return w.Due.In(storefront.Lagos).Format("2006-01-02 15:04")
}

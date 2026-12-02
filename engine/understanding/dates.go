package understanding

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Dates and times, in Lagos time: "today", "tomorrow 3pm", "next Friday",
// "on Monday", "end of month", "in 3 days", "15th", "15 Dec", "Dec 15th
// 2026", "15/12", "2026-12-15", "3:30pm", "15:00", "noon". A day before
// today in the year ("15/01" in December) is next year's.

var weekdays = map[string]time.Weekday{
	"sunday": time.Sunday, "sun": time.Sunday, "monday": time.Monday, "mon": time.Monday, "tuesday": time.Tuesday, "tue": time.Tuesday,
	"tues": time.Tuesday, "wednesday": time.Wednesday, "wed": time.Wednesday, "thursday": time.Thursday, "thu": time.Thursday,
	"thur": time.Thursday, "thurs": time.Thursday, "friday": time.Friday, "fri": time.Friday, "saturday": time.Saturday, "sat": time.Saturday,
}

var months = map[string]time.Month{
	"january": 1, "jan": 1, "february": 2, "feb": 2, "march": 3, "mar": 3, "april": 4, "apr": 4, "may": 5, "june": 6, "jun": 6,
	"july": 7, "jul": 7, "august": 8, "aug": 8, "september": 9, "sep": 9, "sept": 9, "october": 10, "oct": 10, "november": 11,
	"nov": 11, "december": 12, "dec": 12,
}

// dateHit is a day or a time read at tokens [i, j).
type dateHit struct {
	i, j    int
	day     time.Time // midnight in Lagos, or zero
	hour    int       // -1 when no time
	min     int
	how     string
	conf    float64
	dayOnly bool
}

func (a *Analysis) readDates() {
	toks := a.doc.toks
	now := a.opt.Now.In(Lagos)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, Lagos)
	var hits []dateHit
	for i := 0; i < len(toks); i++ {
		if a.used[i] {
			continue
		}
		if h, ok := a.dayAt(i, today); ok {
			hits = append(hits, h)
			i = h.j - 1
			continue
		}
		if h, m, j, ok := a.timeAt(i); ok {
			hits = append(hits, dateHit{i: i, j: j, hour: h, min: m, how: "time", conf: 0.85})
			i = j - 1
		}
	}
	// A day and a time on one line, near each other, are one moment.
	for k := 0; k < len(hits); k++ {
		h := hits[k]
		if k+1 < len(hits) {
			n := hits[k+1]
			if toks[n.i].line == toks[h.i].line && n.i-h.j <= 2 && (h.day.IsZero() != n.day.IsZero()) {
				if h.day.IsZero() {
					h.day = n.day
				} else {
					h.hour, h.min = n.hour, n.min
				}
				h.j = n.j
				h.conf = max(h.conf, n.conf)
				k++
			}
		}
		if h.day.IsZero() {
			h.day = today
			if h.hour >= 0 && time.Date(today.Year(), today.Month(), today.Day(), h.hour, h.min, 0, 0, Lagos).Before(now) {
				h.day = today.AddDate(0, 0, 1)
			}
		}
		value := h.day.Format("2006-01-02")
		if h.hour >= 0 {
			value = time.Date(h.day.Year(), h.day.Month(), h.day.Day(), h.hour, h.min, 0, 0, Lagos).Format(time.RFC3339)
		}
		for t := h.i; t < h.j; t++ {
			a.used[t] = true
		}
		a.add(Entity{Kind: KindDate, Value: value, Span: Span{toks[h.i].start, toks[h.j-1].end}, Line: toks[h.i].line, Confidence: h.conf, How: h.how})
	}
}

// dayAt reads a day starting at token i.
func (a *Analysis) dayAt(i int, today time.Time) (dateHit, bool) {
	toks := a.doc.toks
	w := func(k int) string {
		if k < len(toks) && toks[k].line == toks[i].line {
			return toks[k].canon
		}
		return ""
	}
	hit := func(j int, day time.Time, how string, conf float64) (dateHit, bool) {
		return dateHit{i: i, j: j, day: day, hour: -1, how: how, conf: conf}, true
	}
	switch w(i) {
	case "today", "tonight":
		return hit(i+1, today, "word", 0.9)
	case "tomorrow", "tomorow":
		return hit(i+1, today.AddDate(0, 0, 1), "word", 0.9)
	case "next":
		if d, ok := weekdays[w(i+1)]; ok {
			// "next Friday": the Friday of next week (weeks start on
			// Monday), never this week's.
			n := (int(d) - int(today.Weekday()) + 7) % 7
			if n == 0 {
				n = 7
			}
			if monFirst(d) > monFirst(today.Weekday()) {
				n += 7
			}
			return hit(i+2, today.AddDate(0, 0, n), "word", 0.85)
		}
		switch w(i + 1) {
		case "week":
			return hit(i+2, today.AddDate(0, 0, 7), "word", 0.7)
		case "month":
			return hit(i+2, time.Date(today.Year(), today.Month()+1, 1, 0, 0, 0, 0, Lagos), "word", 0.7)
		}
	case "end", "month":
		// "end of (the) month", "month end"
		if w(i) == "month" && w(i+1) == "end" {
			return hit(i+2, endOfMonth(today), "word", 0.85)
		}
		j := i + 1
		if w(j) == "of" {
			j++
		}
		if w(j) == "the" || w(j) == "this" {
			j++
		}
		if w(i) == "end" && w(j) == "month" {
			return hit(j+1, endOfMonth(today), "word", 0.85)
		}
	case "in":
		if n, err := strconv.Atoi(w(i + 1)); err == nil && n > 0 && n < 400 {
			switch w(i + 2) {
			case "day", "days":
				return hit(i+3, today.AddDate(0, 0, n), "word", 0.8)
			case "week", "weeks":
				return hit(i+3, today.AddDate(0, 0, 7*n), "word", 0.8)
			}
		}
	}
	// A weekday alone; not before a capitalised word, where it is a name
	// ("Sunday Etim"), unless "on", "by" or the like say it is a day.
	nameNext := i+1 < len(toks) && toks[i+1].line == toks[i].line && toks[i+1].typ == tWord && capitalised(toks[i+1].text) &&
		!filler[toks[i+1].canon] && weekdays[toks[i+1].canon] == 0 && months[toks[i+1].canon] == 0
	dayWord := false
	if p := a.doc.prevWords(i, 1); len(p) == 1 {
		switch toks[p[0]].canon {
		case "on", "by", "till", "until", "before", "after", "this", "coming", "from", "every", "latest":
			dayWord = true
		}
	}
	if d, ok := weekdays[w(i)]; ok && (len(w(i)) > 3 || toks[i].text != strings.ToLower(toks[i].text)) && (!nameNext || dayWord) {
		n := (int(d) - int(today.Weekday()) + 7) % 7
		if n == 0 {
			n = 7
		}
		j := i + 1
		return hit(j, today.AddDate(0, 0, n), "word", 0.75)
	}
	// "15 Dec", "15th December 2026", "Dec 15", "Dec 15th"
	if day, j, ok := ordinalAt(toks, i); ok {
		if m, ok := months[w(j)]; ok {
			y, k := yearAt(toks, j+1, i)
			return hit(k, dayIn(today, y, m, day), "date", 0.85)
		}
		if toks[i].typ == tNum && j > i+1 {
			// "15th" alone: this month's, or next month's when past.
			d := time.Date(today.Year(), today.Month(), day, 0, 0, 0, 0, Lagos)
			if d.Before(today) {
				d = d.AddDate(0, 1, 0)
			}
			return hit(j, d, "date", 0.6)
		}
	}
	if m, ok := months[w(i)]; ok && len(w(i)) >= 3 {
		if day, j, ok := ordinalAt(toks, i+1); ok {
			y, k := yearAt(toks, j, i)
			return hit(k, dayIn(today, y, m, day), "date", 0.85)
		}
	}
	// "15/12", "15/12/2026", "2026-12-15", "15-12-2026"
	if d, j, ok := numericDate(toks, i, today); ok {
		return hit(j, d, "date", 0.85)
	}
	return dateHit{}, false
}

func endOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, Lagos)
}

// ordinalAt reads a day of the month at token i: "15", "15th"; j is after it.
func ordinalAt(toks []token, i int) (day, j int, ok bool) {
	if i >= len(toks) || toks[i].typ != tNum || !allDigits(toks[i].text) || len(toks[i].text) > 2 {
		return 0, 0, false
	}
	d, _ := strconv.Atoi(toks[i].text)
	if d < 1 || d > 31 {
		return 0, 0, false
	}
	j = i + 1
	if j < len(toks) && toks[j].glued && toks[j].typ == tWord {
		switch toks[j].fold {
		case "st", "nd", "rd", "th":
			j++
		default:
			return 0, 0, false
		}
	}
	return d, j, true
}

// yearAt reads a year at token j ("2026", ", 2026"); y is 0 when none.
func yearAt(toks []token, j, i int) (y, k int) {
	k = j
	if k < len(toks) && toks[k].text == "," {
		k++
	}
	if k < len(toks) && toks[k].line == toks[i].line && toks[k].typ == tNum && len(toks[k].text) == 4 {
		if n, _ := strconv.Atoi(toks[k].text); n >= 2000 && n < 2100 {
			return n, k + 1
		}
	}
	return 0, j
}

// dayIn is the day in year y, or when y is 0 the next such day from today.
func dayIn(today time.Time, y int, m time.Month, d int) time.Time {
	if y > 0 {
		return time.Date(y, m, d, 0, 0, 0, 0, Lagos)
	}
	t := time.Date(today.Year(), m, d, 0, 0, 0, 0, Lagos)
	if t.Before(today) {
		t = t.AddDate(1, 0, 0)
	}
	return t
}

// numericDate reads "15/12", "15/12/2026", "2026-12-15" or "15-12-2026".
func numericDate(toks []token, i int, today time.Time) (time.Time, int, bool) {
	var parts []int
	var lens []int
	sep := ""
	j := i
	for j < len(toks) && len(parts) < 3 {
		t := toks[j]
		if t.typ != tNum || !allDigits(t.text) || len(parts) > 0 && !t.glued {
			break
		}
		n, _ := strconv.Atoi(t.text)
		parts, lens = append(parts, n), append(lens, len(t.text))
		j++
		if j < len(toks) && toks[j].glued && (toks[j].text == "/" || toks[j].text == "-") && len(parts) < 3 &&
			(sep == "" || sep == toks[j].text) && j+1 < len(toks) && toks[j+1].glued && toks[j+1].typ == tNum {
			sep = toks[j].text
			j++
			continue
		}
		break
	}
	if len(parts) < 2 || sep == "" {
		return time.Time{}, 0, false
	}
	var y, m, d int
	switch {
	case len(parts) == 3 && lens[0] == 4:
		y, m, d = parts[0], parts[1], parts[2]
	case len(parts) == 3 && (lens[2] == 4 || lens[2] == 2):
		d, m, y = parts[0], parts[1], parts[2]
		if lens[2] == 2 {
			y += 2000
		}
	case len(parts) == 2 && sep == "/" && lens[0] <= 2 && lens[1] <= 2:
		d, m = parts[0], parts[1]
	default:
		return time.Time{}, 0, false
	}
	if m < 1 || m > 12 || d < 1 || d > 31 {
		return time.Time{}, 0, false
	}
	if y == 0 {
		return dayIn(today, 0, time.Month(m), d), j, true
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, Lagos)
	if t.Day() != d {
		return time.Time{}, 0, false
	}
	return t, j, true
}

// timeAt reads a time at token i: "3pm", "3:30 pm", "15:00", "noon".
func (a *Analysis) timeAt(i int) (h, m, j int, ok bool) {
	toks := a.doc.toks
	t := toks[i]
	switch t.canon {
	case "noon", "midday":
		return 12, 0, i + 1, true
	case "midnight":
		return 0, 0, i + 1, true
	}
	if t.typ != tNum || !allDigits(t.text) || len(t.text) > 2 {
		return 0, 0, 0, false
	}
	h, _ = strconv.Atoi(t.text)
	j = i + 1
	colon := false
	if j+1 < len(toks) && toks[j].text == ":" && toks[j].glued && toks[j+1].glued && toks[j+1].typ == tNum && len(toks[j+1].text) == 2 {
		m, _ = strconv.Atoi(toks[j+1].text)
		j += 2
		colon = true
	}
	if j < len(toks) && toks[j].line == t.line && toks[j].typ == tWord {
		switch toks[j].fold {
		case "pm", "p.m":
			if h < 1 || h > 12 || m > 59 {
				return 0, 0, 0, false
			}
			if h != 12 {
				h += 12
			}
			return h, m, j + 1, true
		case "am", "a.m":
			if h < 1 || h > 12 || m > 59 {
				return 0, 0, 0, false
			}
			if h == 12 {
				h = 0
			}
			return h, m, j + 1, true
		}
	}
	if colon && h < 24 && m < 60 {
		return h, m, j, true
	}
	return 0, 0, 0, false
}

// DateWords is a date entity's value in words, for tests and logs.
func DateWords(v string) string {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t.In(Lagos).Format("Mon 2 Jan 2006 15:04")
	}
	if t, err := time.ParseInLocation("2006-01-02", v, Lagos); err == nil {
		return t.Format("Mon 2 Jan 2006")
	}
	return fmt.Sprintf("%q", v)
}

// monFirst is a weekday's place in a week that starts on Monday.
func monFirst(d time.Weekday) int { return (int(d) + 6) % 7 }

package voice

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// TypingLimits are the limits for typing by voice (docs/spec/voice.md §11,
// §31): up to five minutes a time, the service's ceiling, and a size that
// fits five minutes of the phone's AAC (48 kbit/s, under 2 MB) and a
// browser's WebM/Opus with room to spare. Only for that call: commands
// keep their minute.
var TypingLimits = Limits{MaxBytes: 8 << 20, MaxDuration: maxDurationCeiling}

// spokenMark finds a mark said aloud, with any punctuation the speech
// service put around it ("well, full stop." is one full stop): the mark
// said is the one kept. Pidgin uses the same English words.
var spokenMark = regexp.MustCompile(`(?i)[,.;:!?]*\s*\b(full\s*stop|period|comma|question\s+mark|exclamation\s+(?:mark|point)|colon|new\s*line|new\s+paragraph)\b(?:\s*[,.;:!?])*`)

// markOf is the mark for the words said.
func markOf(said string) string {
	w := strings.Join(strings.Fields(strings.ToLower(said)), " ")
	switch w {
	case "full stop", "fullstop", "period":
		return "."
	case "comma":
		return ","
	case "question mark":
		return "?"
	case "exclamation mark", "exclamation point":
		return "!"
	case "colon":
		return ":"
	case "new line", "newline":
		return "\n"
	case "new paragraph":
		return "\n\n"
	}
	return ""
}

// phraseEndOnly reports whether a mark's words are also ordinary words
// ("the school period ends", "the colon", "a new line of buses"): those
// become a mark only at the end of a phrase (atPhraseEnd). "full stop",
// "comma", "question mark" and "exclamation mark" are marks wherever said.
func phraseEndOnly(said string) bool {
	switch strings.Join(strings.Fields(strings.ToLower(said)), " ") {
	case "period", "colon", "new line", "newline", "new paragraph":
		return true
	}
	return false
}

// sentenceEnd reports whether a mark said ends a sentence and is a mark
// wherever it is said.
func sentenceEnd(said string) bool {
	return !phraseEndOnly(said) && strings.ContainsAny(markOf(said), ".?!")
}

// atPhraseEnd reports whether the words after a mark said (rest, from just
// after its word) end its phrase (the founder's rule, docs/spec/voice.md
// §32): punctuation the speech service wrote after it (a pause), the end
// of the words, another mark said right after it that is a mark (next),
// or a new sentence starting with a capital letter (not "I", "I'm" and
// the like, which are always capitals).
func atPhraseEnd(rest string, next bool) bool {
	t := strings.TrimLeft(rest, " \t\r\n")
	if t == "" || next {
		return true
	}
	if strings.ContainsRune(",.;:!?", rune(t[0])) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(t)
	if !unicode.IsUpper(r) {
		return false
	}
	word := strings.ToLower(strings.TrimRight(strings.Fields(t)[0], ",.;:!?"))
	switch strings.ReplaceAll(word, "’", "'") {
	case "i", "i'm", "i'll", "i've", "i'd":
		return false
	}
	return true
}

// Marks makes the marks said aloud in typed-by-voice words ("full stop",
// "period", "comma", "question mark", "exclamation mark", "colon", "new
// line", "new paragraph") into the marks themselves, with the spacing
// fixed around them: no space before a mark, one after it, none around a
// new line, and a capital letter after a sentence's end or a new line.
// "period", "colon", "new line" and "new paragraph" are marks only at the
// end of a phrase (atPhraseEnd); in the middle of one they stay words.
// The speech service's own punctuation elsewhere is kept as it is.
func Marks(s string) string {
	all := spokenMark.FindAllStringSubmatchIndex(s, -1)
	// Which are marks, from the last back: a mark at a phrase's end may be
	// one because the mark after it is one ("colon new line").
	keep := make([]bool, len(all))
	for i := len(all) - 1; i >= 0; i-- {
		loc := all[i]
		if !phraseEndOnly(s[loc[2]:loc[3]]) {
			keep[i] = true
			continue
		}
		next := i+1 < len(all) && keep[i+1] && strings.TrimSpace(s[loc[1]:all[i+1][0]]) == ""
		// "full stop new line please": said on the end of a sentence, it is
		// the mark, with no pause after it.
		ended := i > 0 && strings.TrimSpace(s[all[i-1][1]:loc[0]]) == "" && sentenceEnd(s[all[i-1][2]:all[i-1][3]])
		keep[i] = ended || atPhraseEnd(s[loc[3]:], next)
	}
	var locs [][]int
	for i, loc := range all {
		if keep[i] {
			locs = append(locs, loc)
		}
	}
	if len(locs) == 0 {
		return strings.TrimSpace(s)
	}
	var b strings.Builder
	last := 0
	prev := "" // the mark just written, "" at the start
	for _, loc := range locs {
		b.WriteString(follow(prev, s[last:loc[0]]))
		mark := markOf(s[loc[2]:loc[3]])
		if strings.HasPrefix(mark, "\n") {
			// No space left at the end of a line.
			out := strings.TrimRight(b.String(), " \t")
			b.Reset()
			b.WriteString(out)
			// A sentence's own end just before it ("Thanks, Ada. New
			// line.") is kept: a new line ends a line, not a sentence
			// (VF5 vf-marks-stop). Only what the speech service put
			// around a mark it stands for is let go.
			if lead := strings.TrimSpace(s[loc[0]:loc[2]]); lead != "" && !strings.HasPrefix(prev, "\n") {
				if end := lead[len(lead)-1]; strings.ContainsRune(".?!", rune(end)) && !strings.ContainsAny(out[max(0, len(out)-1):], ".?!:") {
					b.WriteByte(end)
				}
			}
		}
		b.WriteString(mark)
		prev, last = mark, loc[1]
	}
	b.WriteString(follow(prev, s[last:]))
	return strings.Trim(b.String(), " \t")
}

// follow is the words between two marks (or before the first, after the
// last), spaced for the mark before them: one space after a mark, none
// after a new line; a capital after a sentence's end or a new line; no
// space left before the next mark.
func follow(prev, text string) string {
	if prev == "" {
		return strings.TrimRight(text, " \t\r\n")
	}
	t := strings.TrimSpace(text)
	if t == "" {
		return ""
	}
	switch prev {
	case ".", "?", "!", "\n", "\n\n":
		r, n := utf8.DecodeRuneInString(t)
		if unicode.IsLower(r) {
			t = string(unicode.ToUpper(r)) + t[n:]
		}
	}
	if strings.HasPrefix(prev, "\n") {
		return t
	}
	return " " + t
}

// typingSeconds is how many seconds a recording counts, rounded up.
func typingSeconds(d time.Duration) int { return int((d + time.Second - 1) / time.Second) }

// MeasureTyping checks a recording for typing by voice: its type, its
// size and its length within TypingLimits (a moment over five minutes is
// taken: a recorder stopped at 5:00 writes a little more), read from the
// file itself for every container the app and the web record (M4A, Ogg,
// WebM, MP3). It answers the seconds it counts.
func MeasureTyping(a Audio) (int, error) {
	l := TypingLimits
	l.MaxDuration += time.Second
	d, err := Check(a, l)
	if err != nil {
		return 0, err
	}
	if d == 0 {
		var ok bool
		if d, ok = Duration(a.Data, a.MimeType); !ok {
			return 0, ErrUnsupported
		}
		if d > l.MaxDuration {
			return 0, ErrTooLong
		}
	}
	return min(typingSeconds(d), int(TypingLimits.MaxDuration/time.Second)), nil
}

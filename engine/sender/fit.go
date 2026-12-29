package sender

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// An SMS is at most MaxSegments parts, and one character outside GSM-7 (₦,
// ✓, ọ) makes every part 67 characters instead of 153. A message that is
// too long as written still goes: in plain letters, or a shorter wording.

// plainRunes are characters written otherwise in an SMS's plain letters.
var plainRunes = strings.NewReplacer("₦", "N", "✓ ", "", "✓", "", "·", "-", "—", "-", "–", "-", "−", "-", "’", "'", "‘", "'", "“", `"`, "”", `"`, "…", "...",
	"ɗ", "d", "Ɗ", "D", "ƙ", "k", "Ƙ", "K", "ɓ", "b", "Ɓ", "B", "ƴ", "y", "Ƴ", "Y", "\u00a0", " ")

// PlainSMS is text in the letters an SMS sends 153 of a part: ₦5,000 is
// N5,000, letters lose the marks GSM-7 has no letter for (ọ is o), and
// what has no plain letter is left out.
func PlainSMS(text string) string {
	var b strings.Builder
	for _, r := range norm.NFC.String(plainRunes.Replace(text)) {
		if GSM7(r) {
			b.WriteRune(r)
			continue
		}
		for _, d := range norm.NFD.String(string(r)) {
			if !unicode.Is(unicode.Mn, d) && GSM7(d) {
				b.WriteRune(d)
			}
		}
	}
	return b.String()
}

// FitSMS is the first of texts, best first, that goes in one SMS from name
// (which starts it): as written, else in plain letters (PlainSMS). When
// none fits, the last is cut to what does.
func FitSMS(name string, texts ...string) string {
	if t, ok := WholeSMS(name, texts...); ok {
		return t
	}
	if len(texts) == 0 {
		return ""
	}
	r := []rune(PlainSMS(texts[len(texts)-1]))
	for len(r) > 0 && !fitsSMS(name, string(r)+"...") {
		r = r[:len(r)-1]
	}
	return strings.TrimSpace(string(r)) + "..."
}

// WholeSMS is FitSMS with nothing cut: false when none of texts fits.
func WholeSMS(name string, texts ...string) (string, bool) {
	for _, t := range texts {
		if fitsSMS(name, t) {
			return t, true
		}
		if t = PlainSMS(t); fitsSMS(name, t) {
			return t, true
		}
	}
	return "", false
}

// fitsSMS says t goes in one SMS from name.
func fitsSMS(name, t string) bool {
	return Segments(signedSMS(CleanName(name), t)) <= MaxSegments
}

// signedSMS is text as an SMS starts it, with the business's name. A name
// with a letter GSM-7 lacks (Adébáyò) is written in plain letters before
// text that has none, so one letter does not make the SMS twice as long.
func signedSMS(name, text string) string {
	if strings.HasPrefix(text, name) {
		return text
	}
	if gsm(text) && !gsm(name) {
		if plain := strings.TrimSpace(PlainSMS(name)); plain != "" {
			name = plain
		}
	}
	return name + ": " + text
}

func gsm(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return !GSM7(r) })
}

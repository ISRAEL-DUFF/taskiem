package voice

import (
	"errors"
	"testing"
	"time"
)

func TestMarks(t *testing.T) {
	for _, c := range []struct{ said, want string }{
		{"", ""},
		{"  Amina did well this term.  ", "Amina did well this term."},
		// Each mark said.
		{"Amina did well full stop she is kind", "Amina did well. She is kind"},
		{"Amina did well period She is kind", "Amina did well. She is kind"},
		{"first comma second", "first, second"},
		{"is she ready question mark", "is she ready?"},
		{"well done exclamation mark keep it up", "well done! Keep it up"},
		{"well done exclamation point", "well done!"},
		{"remarks colon, very good", "remarks: very good"},
		{"Maths new line English", "Maths\nEnglish"},
		{"good work new line. keep it up", "good work\nKeep it up"},
		{"First term new paragraph Second term", "First term\n\nSecond term"},
		{"one newline Two", "one\nTwo"},
		{"done fullstop", "done."},
		// Any case, any spacing the service wrote.
		{"Good. Full Stop. Next", "Good. Next"},
		{"good , comma , next", "good, next"},
		{"good   FULL   STOP   next", "good. Next"},
		// The service's own punctuation around a mark said is the mark.
		{"She did well, full stop. She is kind.", "She did well. She is kind."},
		{"Is it ready? Question mark.", "Is it ready?"},
		{"He tries. Comma, but he is late.", "He tries, but he is late."},
		// Marks one after another.
		{"good full stop new line Next", "good.\nNext"},
		// VF5 vf-marks-stop: a sentence's own full stop before a new line
		// is kept; one the service put around the mark word is not doubled.
		{"Thanks, Ada. New line. See you", "Thanks, Ada.\nSee you"},
		{"Is it ready? New paragraph. Yes", "Is it ready?\n\nYes"},
		{"good. full stop new line Next", "good.\nNext"},
		{"remarks colon new line Very good", "remarks:\nVery good"},
		{"good full stop new paragraph Next", "good.\n\nNext"},
		// No space left at a line's end, none after a new line.
		{"good  new line   Next", "good\nNext"},
		// The service's own punctuation elsewhere is kept as it is.
		{"Scored 9.5, e.g. in Maths full stop", "Scored 9.5, e.g. in Maths."},
		{"At 10:30 comma we start", "At 10:30, we start"},
		// Words that hold a mark's word are not marks.
		{"Commas and periodic colons", "Commas and periodic colons"},
		// period, colon, new line and new paragraph are marks only at a
		// phrase's end (the founder's rule): before punctuation, at the
		// end, before another mark, or before a capitalised new sentence.
		{"the school period ends at two", "the school period ends at two"},
		{"we read the colon and the dash", "we read the colon and the dash"},
		{"the new line of buses comes today", "the new line of buses comes today"},
		{"a new paragraph starts here", "a new paragraph starts here"},
		// At the end of the words it is a mark, as said last.
		{"she missed the first period", "she missed the first."},
		{"well done period, keep it up", "well done. Keep it up"},
		{"good term period I think she can do more", "good term period I think she can do more"},
		{"good term period Ada can do more", "good term. Ada can do more"},
		{"the notes colon", "the notes:"},
		{"Dear Sir new line thank you", "Dear Sir new line thank you"},
		{"Dear Sir new line Thank you", "Dear Sir\nThank you"},
		// Right after a sentence's end it is a mark, with no pause after it.
		{"thank you full stop new line please send it", "thank you.\nPlease send it"},
		{"are you there question mark new paragraph please call", "are you there?\n\nPlease call"},
		{"rice comma new line of cups", "rice, new line of cups"},
		// Pidgin: the same words.
		{"Im dey try well well full stop make im read more", "Im dey try well well. Make im read more"},
		{"wetin happen question mark", "wetin happen?"},
		// A capital is kept, never made small.
		{"well comma Chidinma", "well, Chidinma"},
		{"ok full stop Ébùn read", "ok. Ébùn read"},
		{"ok full stop ébùn read", "ok. Ébùn read"},
	} {
		if got := Marks(c.said); got != c.want {
			t.Errorf("Marks(%q) = %q, want %q", c.said, got, c.want)
		}
	}
}

func TestMeasureTyping(t *testing.T) {
	for _, c := range []struct {
		name string
		a    Audio
		want int
		err  error
	}{
		{"ogg 21s", Audio{Data: TestOgg(21, 10), MimeType: "audio/ogg"}, 21, nil},
		{"webm 90s", Audio{Data: TestWebM(90, 10), MimeType: "audio/webm"}, 90, nil},
		{"five minutes", Audio{Data: TestOgg(300, 10), MimeType: "audio/ogg"}, 300, nil},
		{"over five minutes", Audio{Data: TestOgg(302, 10), MimeType: "audio/ogg"}, 0, ErrTooLong},
		{"webm over five minutes", Audio{Data: TestWebM(320, 10), MimeType: "audio/webm"}, 0, ErrTooLong},
		{"too big", Audio{Data: TestOgg(20, 9<<20), MimeType: "audio/ogg"}, 0, ErrTooLarge},
		{"not sound", Audio{Data: []byte("hello"), MimeType: "text/plain"}, 0, ErrUnsupported},
		{"empty", Audio{MimeType: "audio/ogg"}, 0, ErrEmpty},
	} {
		got, err := MeasureTyping(c.a)
		if !errors.Is(err, c.err) || got != c.want {
			t.Errorf("%s: %d %v, want %d %v", c.name, got, err, c.want, c.err)
		}
	}
	if TypingLimits.MaxDuration != 5*time.Minute {
		t.Errorf("typing by voice is five minutes: %v", TypingLimits.MaxDuration)
	}
}

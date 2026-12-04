package schools

import (
	"strings"
	"testing"
)

// A held result that goes because the school stopped withholding does not
// thank the family for clearing fees they may not have paid.
func TestReleasedWords(t *testing.T) {
	if w := resultWords(NoticeReleased, "Chidi", "First term"); !strings.Contains(w, "fees are cleared") {
		t.Fatal(w)
	}
	if w := resultWords(wordsUnheld, "Chidi", "First term"); strings.Contains(w, "fees") || !strings.Contains(w, "Chidi's First term result is on your family page now") {
		t.Fatal(w)
	}
}

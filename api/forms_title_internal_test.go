package api

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/publicnames"
)

// A title a form may not have is refused in plain words, with what to do.
func TestFormTitleRefusals(t *testing.T) {
	for title, want := range map[string]string{
		strings.Repeat("a", 88):  "has 88 letters. Make it 80 or fewer",
		"GTBank refunds":         "a name only its owner may use. Choose another title",
		"See https://evil.test":  "has a link or an email address in it. Take it out",
		" ":                      "has no title",
		"Order \u202e backwards": "Type the title again",
	} {
		err := publicnames.CheckDisplayName(title)
		if err == nil {
			t.Fatalf("%q passed", title)
		}
		if got := titleRefusal(title, err); !strings.Contains(got, want) || strings.Contains(got, "display name") {
			t.Errorf("%q: %q", title, got)
		}
	}
}

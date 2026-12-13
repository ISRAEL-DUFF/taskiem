package discover

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

func TestFirstLine(t *testing.T) {
	long := strings.Repeat("word ", 40)
	for in, want := range map[string]string{
		"":                                    "",
		"\n\n  Sweet  ripe dodo \nServed hot": "Sweet ripe dodo",
		"One line":                            "One line",
	} {
		if got := FirstLine(in); got != want {
			t.Errorf("FirstLine(%q) = %q, want %q", in, got, want)
		}
	}
	got := FirstLine(long)
	if n := len([]rune(got)); n > maxLine || !strings.HasSuffix(got, "word…") {
		t.Errorf("a long line: %q (%d)", got, n)
	}
}

func TestPhotoAt(t *testing.T) {
	img := storefront.Image{"2000": "a", "800": "b", "320": "c"}
	if photoAt(img, 320) != "c" || photoAt(img, 800) != "b" {
		t.Errorf("the sizes: %q %q", photoAt(img, 320), photoAt(img, 800))
	}
	small := storefront.Image{"300": "s"}
	if photoAt(small, 320) != "s" || photoAt(small, 800) != "s" || photoAt(nil, 320) != "" {
		t.Errorf("a small photo")
	}
	if photoAt(storefront.Image{"500": "m", "2000": "l"}, 320) != "m" {
		t.Errorf("the smallest larger one")
	}
}

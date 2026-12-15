package storefront

import "testing"

// TestImageNear: the width asked for, else the widest under it, else the
// narrowest; a small photo has only its own width (engine/media).
func TestImageNear(t *testing.T) {
	full := Image{"2000": "a2000", "800": "a800", "320": "a320"}
	narrow := Image{"600": "b600", "320": "b320"}
	tiny := Image{"250": "c250"}
	for _, c := range []struct {
		im    Image
		width int
		want  string
	}{
		{full, 800, "a800"}, {full, 320, "a320"}, {full, 2000, "a2000"},
		{narrow, 800, "b600"}, {narrow, 320, "b320"},
		{tiny, 800, "c250"}, {tiny, 320, "c250"}, {tiny, 100, "c250"},
		{Image{}, 800, ""}, {nil, 800, ""}, {Image{"x": "bad", "320": ""}, 800, ""},
	} {
		if got := c.im.Near(c.width); got != c.want {
			t.Errorf("%v.Near(%d) = %q, want %q", c.im, c.width, got, c.want)
		}
	}
}

package formguard

import (
	"net/http"
	"testing"
)

func TestForwardedForIsTheLastHopOverEveryLine(t *testing.T) {
	for name, c := range map[string]struct {
		lines []string
		want  string
	}{
		"none":                           {nil, ""},
		"one hop":                        {[]string{"203.0.113.7"}, "203.0.113.7"},
		"appended to the client's":       {[]string{"198.51.100.1, 203.0.113.7"}, "203.0.113.7"},
		"a line after the client's":      {[]string{"198.51.100.1", "203.0.113.7"}, "203.0.113.7"},
		"lines of several hops":          {[]string{"198.51.100.1, 198.51.100.2", "10.0.0.1 , 2001:db8::1"}, "2001:db8::1"},
		"an empty line after":            {[]string{"203.0.113.7", ""}, ""},
		"the last hop is not an address": {[]string{"203.0.113.7", "unknown"}, ""},
	} {
		h := http.Header{}
		for _, l := range c.lines {
			h.Add("X-Forwarded-For", l)
		}
		if got := ForwardedFor(h); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

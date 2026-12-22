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

// Some proxies write the hop with its port, or an IPv6 hop in square
// brackets. It is still the address the proxy saw: an unread hop would
// leave every client behind that proxy under the proxy's own address.
func TestForwardedForReadsAHopWithAPortOrBrackets(t *testing.T) {
	for _, c := range []struct{ header, want string }{
		{"198.51.100.1, 203.0.113.7:51234", "203.0.113.7"},
		{"198.51.100.1, [2001:db8::7]:51234", "2001:db8::7"},
		{"[2001:db8::7]", "2001:db8::7"},
		{"[::ffff:203.0.113.7]:443", "203.0.113.7"},
		{"203.0.113.7:", ""},
		{"[2001:db8::7", ""},
	} {
		h := http.Header{}
		h.Set("X-Forwarded-For", c.header)
		if got := ForwardedFor(h); got != c.want {
			t.Errorf("ForwardedFor(%q) = %q, want %q", c.header, got, c.want)
		}
	}
}

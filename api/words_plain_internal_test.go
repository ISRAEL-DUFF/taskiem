package api

import (
	"errors"
	"testing"
)

// Why an address did not answer is said in plain words.
func TestNoAnswerWords(t *testing.T) {
	for m, want := range map[string]string{
		`Get "https://x.test": resolve x.test: lookup x.test: no such host: not_sent`: "There is no such address.",
		"dial tcp 1.2.3.4:443: connect: connection refused":                           "It did not answer.",
		"tls: failed to verify certificate: x509: unknown authority":                  "Its security certificate is not right.",
		"invalid character '<' looking for beginning of value":                        "What it answered is not what Taskiem needs.",
	} {
		if got := noAnswerWords(errors.New(m)); got != want {
			t.Errorf("%s: %q", m, got)
		}
	}
}

// A person's name in a sign-up by phone is a name, as in the other two ways.
func TestPhoneSignupName(t *testing.T) {
	for _, bad := range []string{"", "www.cheap-loans.com", "ada@foods.test", "https://x.test"} {
		if _, ok := plainName(bad, 1, 80); ok {
			t.Errorf("%q taken as a name", bad)
		}
	}
	if n, ok := plainName(" Ada Obi ", 1, 80); !ok || n != "Ada Obi" {
		t.Errorf("Ada Obi: %q %v", n, ok)
	}
}

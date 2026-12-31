package main

import (
	"flag"
	"io"
	"slices"
	"testing"
)

// The usage prints flags after what they go with (revoke ID --reason
// TEXT): they are read there as well as before it.
func TestConnectorFlagsAfterTheID(t *testing.T) {
	for _, args := range [][]string{
		{"0192", "--reason", "it loses payments"},
		{"--reason", "it loses payments", "0192"},
		{"--reason=it loses payments", "--", "0192"},
	} {
		fs := flag.NewFlagSet("connector revoke", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		reason := fs.String("reason", "", "")
		if err := parseAnywhere(fs, args); err != nil || !slices.Equal(fs.Args(), []string{"0192"}) || *reason != "it loses payments" {
			t.Errorf("%q: %v, words %q, reason %q", args, err, fs.Args(), *reason)
		}
	}
	fs := flag.NewFlagSet("connector revoke", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := parseAnywhere(fs, []string{"0192", "--nope"}); err == nil {
		t.Error("an unknown flag after the ID is taken")
	}
}

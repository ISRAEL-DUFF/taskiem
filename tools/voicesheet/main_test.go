package main

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

// Each language's sheet has its sentences, numbers, words and messages, and
// every tag in plain words.
func TestSheet(t *testing.T) {
	for _, l := range []string{"yo", "ha", "ig"} {
		var b bytes.Buffer
		if err := sheet("../..", l, &b); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(b.String(), "\ufeff"))).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		n := map[string]int{}
		for _, r := range rows[1:] {
			n[r[0]]++
			if r[1] == "" || r[2] == "" {
				t.Errorf("%s: a row with nothing to check: %v", l, r)
			}
		}
		if n["Sentence"] != 150 || n["Number"] < 20 || n["Word"] < 300 || n["Thing"] < 40 || n["Taskiem says"] < 5 {
			t.Errorf("%s: %v", l, n)
		}
	}
}

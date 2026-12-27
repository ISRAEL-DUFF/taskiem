package main

import "testing"

func TestPeopleArguments(t *testing.T) {
	n, note, err := parsePeople([]string{"keep-number", "08031230201", "--note", "ticket 12"})
	if err != nil || n != "08031230201" || note != "ticket 12" {
		t.Fatalf("read: %q %q %v", n, note, err)
	}
	for _, bad := range [][]string{{}, {"keep-number"}, {"keep-number", "0803"}, {"keep-number", "0803", "--note", " "}, {"drop", "0803", "--note", "x"}, {"keep-number", "0803", "--note", "x", "y"}} {
		if _, _, err := parsePeople(bad); err == nil {
			t.Fatalf("%v was read", bad)
		}
	}
}

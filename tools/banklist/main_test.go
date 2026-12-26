package main

import (
	"slices"
	"testing"
)

func TestClean(t *testing.T) {
	got := Clean([]Bank{
		{Code: "090603 ", Name: "Macrod  MFB"},
		{Code: "090176", Name: "Bosak Microfinance Bank"},
		{Code: "090176", Name: "BOSAK MFB"},
		{Code: "090393", Name: "BRIDGEWAY MICROFINANCE BANK"},
		{Code: "090748", Name: "KEBBI STATE HOME SAVINGS AND LOANS LIMITED"},
		{Code: "090379", Name: "Peniel Micorfinance Bank Ltd"},
		{Code: "999999", Name: "NIP Virtual Bank"},
		{Code: "", Name: "No code"},
	})
	want := []Bank{
		{Code: "090176", Name: "Bosak Microfinance Bank"},
		{Code: "090379", Name: "Peniel Microfinance Bank Ltd"},
		{Code: "090393", Name: "Bridgeway Microfinance Bank"},
		{Code: "090603", Name: "Macrod MFB"},
		{Code: "090748", Name: "Kebbi State Home Savings and Loans Limited"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Clean:\n got %v\nwant %v", got, want)
	}
}

func TestDiff(t *testing.T) {
	old := []Bank{{"1", "A Bank"}, {"2", "B Bank"}, {"3", "C Bank"}}
	new := []Bank{{"1", "A Bank"}, {"2", "B MFB"}, {"4", "D Bank"}}
	got := Diff(old, new)
	want := []string{"renamed 2 B Bank -> B MFB", "added   4 D Bank", "gone    3 C Bank"}
	if !slices.Equal(got, want) {
		t.Errorf("Diff = %q, want %q", got, want)
	}
}

package storefront

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

// A Food front's settings are its hours (shopping plan F10), checked as the
// business's are; another kind's are refused.
func TestFoodSettings(t *testing.T) {
	got, err := CheckFrontSettings("food", json.RawMessage(`{"hours": {"days": [[{"open": "11:00", "close": "20:00"}], [], [], [], [], [], []], "note": " Kitchen "}}`))
	if err != nil || ReadFood(got).Hours == nil || ReadFood(got).Hours.Note != "Kitchen" {
		t.Fatalf("hours: %s %v", got, err)
	}
	if _, err := CheckFrontSettings("food", json.RawMessage(`{"hours": {"days": [[{"open": "11", "close": "20:00"}], [], [], [], [], [], []]}}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad hours: %v", err)
	}
	if _, err := CheckFrontSettings("food", json.RawMessage(`{"promise": "x"}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("another field: %v", err)
	}
	// Its own hours with every day closed: refused (second review).
	if _, err := CheckFrontSettings("food", json.RawMessage(`{"hours": {"days": [[], [], [], [], [], [], []]}}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("no day open: %v", err)
	}
	if _, err := CheckFrontSettings("hire", json.RawMessage(`{"hours": {}}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a hire front's: %v", err)
	}
	// Next opening: Monday 11:00 only; on Monday at 12:00 it is the next Monday.
	h := Hours{Days: [7][]Span{{{Open: "11:00", Close: "20:00"}}}}
	mon := time.Date(2027, 1, 4, 12, 0, 0, 0, Lagos)
	if at, ok := h.NextOpen(mon); !ok || !at.Equal(time.Date(2027, 1, 11, 11, 0, 0, 0, Lagos)) || OpensWords(at, mon) != "on Monday at 11:00" {
		t.Fatalf("next: %v %v", at, ok)
	}
	if _, ok := (Hours{}).NextOpen(mon); ok {
		t.Fatal("no hours open")
	}
}

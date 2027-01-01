package whatsapp_test

import (
	"slices"
	"testing"

	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What a person says yes to is called what the question is called.
func TestByTitle(t *testing.T) {
	got := whatsapp.ByTitle([]string{"What: diesel", "Amount: 5,000", "Who it is for: Ada"},
		[]whatsapp.Field{{Name: "what", Title: "What for?"}, {Name: "amount_kobo", Title: "How much"}, {Name: "note"}})
	if want := []string{"What for: diesel", "How much: 5,000", "Who it is for: Ada"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

package saved

import (
	"reflect"
	"testing"
)

// A phone written with 234 and no plus is kept with the place; a plot in
// a cadastral zone, with no street's word, is a place.
func TestReadPlaceFixes(t *testing.T) {
	for _, c := range []struct {
		in   string
		want Reading
	}{
		{"12 Allen Avenue, Ikeja, 2348031234567", Reading{Kind: KindPlace,
			Details: map[string]string{"line": "12 Allen Avenue", "area": "Ikeja", "phone": "+2348031234567"}}},
		{"Plot 1234 Cadastral Zone B06, Mabushi, Abuja", Reading{Kind: KindPlace,
			Details: map[string]string{"line": "Plot 1234 Cadastral Zone B06", "area": "Mabushi"}}},
		{"call 2348031234567", Reading{Kind: KindPerson, Details: map[string]string{"phone": "+2348031234567", "note": "call"}}},
	} {
		if got := Read(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Read(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
}

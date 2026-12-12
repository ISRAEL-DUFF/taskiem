package storefront

import (
	"reflect"
	"strings"
	"testing"
)

// The areas a service that comes to you travels to (the market, taskiem-
// for-everyone §10.1): separated by commas, semicolons or new lines, each
// once whatever its case, spaces made single; one too long or holding a
// link left out; at most 20.
func TestTravelAreas(t *testing.T) {
	got := TravelAreas(" Yaba ,  Surulere;\nyaba\r\nIkeja   GRA,, www.example.com," + strings.Repeat("x", 81))
	if want := []string{"Yaba", "Surulere", "Ikeja GRA"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if TravelAreas("") != nil {
		t.Fatal("no areas")
	}
	var many []string
	for i := range 30 {
		many = append(many, "Area "+string(rune('A'+i)))
	}
	if n := len(TravelAreas(strings.Join(many, ","))); n != MaxTravelAreas {
		t.Fatalf("%d areas", n)
	}
}

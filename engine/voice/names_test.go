package voice_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/voice"
)

// What speech services wrote for names in the first hearing test
// (docs/spec/build-plan-voice-top-notch.md), and names that are other
// people's.
func TestSoundApart(t *testing.T) {
	for _, x := range [][2]string{
		{"BC", "Bisi"}, {"B.C.", "Bisi"}, {"Bissi", "Bisi"}, {"Biffy", "Bisi"}, {"Busy", "Bisi"}, {"busy", "Bisi"}, {"Bizi", "Bisi"},
		{"GD", "Chidi"}, {"Sheedy", "Chidi"}, {"Shinedu", "Chinedu"}, {"Bowler", "Bola"}, {"Bolah", "Bola"}, {"Tundey", "Tunde"}, {"Tundi", "Tunde"},
		{"Moosa", "Musa"}, {"Emecca", "Emeka"}, {"Shola", "Ṣọla"}, {"Sola", "Shola"}, {"Ngosi", "Ngozi"}, {"Funky", "Funke"},
		{"reis", "Rice"}, {"rise", "Rice"}, {"Indomine", "Indomie"}, {"Shola", "Sola"}, {"Shade", "Sade"}, {"Fatimah", "Fatima"}, {"Gary", "Garri"}, {"garry", "Garri"}, {"Mylo", "Milo"},
	} {
		if d, ok := voice.SoundApart(x[0], x[1]); !ok {
			t.Errorf("%q is not taken for %s: %.2f apart", x[0], x[1], d)
		}
	}
	for _, x := range [][2]string{
		{"Bose", "Bisi"}, {"Busayo", "Bisi"}, {"Bisola", "Bisi"}, {"Ada", "Ade"}, {"Bola", "Bolu"}, {"Chidi", "Chidinma"}, {"Chika", "Chidi"},
		{"Tunde", "Tola"}, {"Musa", "Moses"}, {"Kemi", "Femi"}, {"Ngozi", "Nkechi"}, {"Emeka", "Amaka"}, {"Tolu", "Tobi"}, {"Beans", "Rice"},
		{"Milk", "Milo"}, {"Yam", "Garri"}, {"TV", "Tobi"}, {"Me", "Emeka"},
		{"Bassey", "Bisi"}, {"Bola", "Bala"}, {"Bala", "Bola"}, {"Chidi", "Jide"}, {"Shola", "Tola"}, {"Sade", "Cate"}, {"Shade", "Jide"}, {"Efe", "Ese"},
		{"Uche", "Oche"}, {"Sarah", "Zara"}, {"Yemi", "Yomi"},
	} {
		if d, ok := voice.SoundApart(x[0], x[1]); ok {
			t.Errorf("%q is taken for %s: %.2f apart", x[0], x[1], d)
		}
	}
}

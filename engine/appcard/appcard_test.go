package appcard

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

func sky() image.Image {
	m := image.NewRGBA(image.Rect(0, 0, 400, 400))
	draw.Draw(m, m.Bounds(), image.NewUniform(color.RGBA{R: 0xe5, G: 0x8f, B: 0x5a, A: 255}), image.Point{}, draw.Src)
	return m
}

// Every kind of card is drawn, at the width a chat shows and as tall as
// what is on it. OUT=folder keeps the pictures, to look at.
func TestDraws(t *testing.T) {
	st := func(text, tone string) *bizapps.State { return &bizapps.State{Text: text, Tone: tone} }
	cards := map[string]Card{
		"home": {Name: "Gorro", Colour: "purple", Answer: &bizapps.Answer{Type: "home", Tiles: []bizapps.Tile{
			{Label: "Savings", Value: "₦45,000"}, {Label: "Loan", Value: "₦21,000", Sub: "due Friday"}, {Label: "Your Ajo turn", Value: "6th"}, {Label: "Cluster", Value: "₦240,000"}}}},
		"three": {Name: "Gorro", Colour: "purple", Answer: &bizapps.Answer{Type: "home", Sub: "Good morning, Tolu", Tiles: []bizapps.Tile{
			{Label: "Savings", Value: "₦2,450,000,000.00"}, {Label: "Loan for the shop at Bodija", Value: "₦21,000"}, {Label: "Next", Value: "Friday"}}}},
		"paid": {Name: "Gorro", Colour: "purple", Line: "Save", Stamp: "Paid", Tone: "good", Answer: &bizapps.Answer{Type: "progress", Title: "₦5,000", Sub: "Saved for Rent",
			Progress: &bizapps.Progress{Value: "₦40,000", Target: "₦100,000", Percent: 40}}},
		"ride": {Name: "SwiftGo", Colour: "teal", Line: "Bike", Answer: &bizapps.Answer{Type: "card", Title: "Musa is 4 minutes away", State: st("On the way", "good"),
			Pairs: []bizapps.Pair{{Label: "Bike", Value: "Red Bajaj"}, {Label: "Number", Value: "ABC 12 XY"}, {Label: "Where you said he should stop first on the way", Value: "Challenge, near the big mosque, Ibadan"}}}},
		"list": {Name: "Gorro", Colour: "purple", Line: "Statement", Answer: &bizapps.Answer{Type: "list", Title: "This month", Rows: []bizapps.Row{
			{Title: "Saved", Sub: "Monday", Value: "₦5,000", State: st("Done", "good")}, {Title: "To your wallet", Sub: "28 December", Value: "₦2,000"},
			{Title: "a", Value: "1"}, {Title: "b", Value: "1"}, {Title: "c", Value: "1"}, {Title: "d", Value: "1"}, {Title: "e", Value: "1"}}}},
		"steps": {Name: "Ìbàdàn Kitchen ẹṣọ", Colour: "red", Answer: &bizapps.Answer{Type: "steps", Title: "Your order 🎉", Steps: []bizapps.Step{
			{Title: "Cooked", Sub: "10:02", State: "done"}, {Title: "On its way", State: "now"}, {Title: "With you", State: "next"}}}},
		"people": {Name: "Gorro", Colour: "purple", Line: "Ajo", Answer: &bizapps.Answer{Type: "people", Title: "Market women", People: []bizapps.Person{
			{Name: "Bola", State: "done"}, {Name: "Ngozi", State: "waiting", Turn: true}, {Name: "Kemi", State: "late", Sub: "Since Monday"}, {Name: "Fatima"}}}},
		"terms": {Name: "Gorro", Colour: "purple", Line: "Loan", Answer: &bizapps.Answer{Type: "terms", Title: "Loan of ₦20,000", Terms: &bizapps.Terms{
			Get: bizapps.Pair{Label: "You get", Value: "₦20,000"}, Give: bizapps.Pair{Label: "You pay back", Value: "₦21,000"}}, Pairs: []bizapps.Pair{{Label: "Interest", Value: "₦1,000"}, {Label: "By", Value: "Friday"}}}},
		"pay":   {Name: "Gorro", Colour: "purple", Line: "Save", Amount: "₦5,000", For: "Rent savings", Pairs: []bizapps.Pair{{Label: "To", Value: "Gorro Savings Limited"}}},
		"photo": {Name: "FitZone", Colour: "orange", Photo: sky(), Answer: &bizapps.Answer{Type: "card", Title: "Ladies’ cycling", Text: "Saturday at 7, by the stadium gate. Bring water and a cap; bikes are there."}},
	}
	for name, c := range cards {
		raw, err := c.PNG()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		m, err := png.Decode(bytes.NewReader(raw))
		if err != nil || m.Bounds().Dx() != wide*scale || m.Bounds().Dy() < 60*scale || m.Bounds().Dy() > 700*scale {
			t.Errorf("%s: %v %v", name, m.Bounds(), err)
		}
		if out := os.Getenv("OUT"); out != "" {
			if err := os.WriteFile(filepath.Join(out, name+".png"), raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Every row said, up to the most.
	short, _ := Card{Name: "Gorro", Answer: &bizapps.Answer{Type: "list", Rows: cards["list"].Answer.Rows[:2]}}.PNG()
	long, _ := cards["list"].PNG()
	a, _ := png.DecodeConfig(bytes.NewReader(short))
	b, _ := png.DecodeConfig(bytes.NewReader(long))
	if a.Height >= b.Height {
		t.Errorf("two rows %d, seven %d", a.Height, b.Height)
	}
}

// Words alone, and a letter the fonts cannot draw, are said in words: a
// picture never leaves a letter out.
func TestSaidInWords(t *testing.T) {
	for name, c := range map[string]Card{
		"text":    {Name: "Gorro", Answer: &bizapps.Answer{Type: "text", Text: "Done."}},
		"nothing": {Name: "Gorro"},
		"hausa":   {Name: "Gorro", Answer: &bizapps.Answer{Type: "card", Title: "Ƙarfe ɗaya"}},
		"empty":   {Name: "Gorro", Answer: &bizapps.Answer{Type: "list", Title: "Rides", Empty: "None yet"}},
	} {
		if _, err := c.PNG(); !errors.Is(err, ErrWords) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

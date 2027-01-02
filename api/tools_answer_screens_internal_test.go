package api

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/wd"
)

// What a message says of each kind of answer, where nothing can be drawn.
// The phone knows its own copy of a staff answer by the same words
// (made_tools.dart answerWords; mobile/test/made_tools_test.dart).
func TestAnswerScreensInWords(t *testing.T) {
	for want, a := range map[string]madeAnswer{
		"*Agbada, navy blue*\n✓ Measured · 12 December\n● Cutting\n○ First fitting": {Type: "steps", Title: "Agbada, navy blue", Steps: []wd.DrawnStep{
			{Title: "Measured", Sub: "12 December", State: "done"}, {Title: "Cutting", State: "now"}, {Title: "First fitting", State: "next"}}},
		"*Week 6 of 12*\nGoes to Ada\n✓ Ada Obi · Paid · Their turn\n○ Emeka Nwosu · Not yet · Asked twice\n! Funmi Ade · Owing\n✗ Tobi\n• Ngozi\nGroup: Market women": {Type: "people", Title: "Week 6 of 12", Text: "Goes to Ada", People: []wd.DrawnPerson{
			{Name: "Ada Obi", State: "done", Word: "Paid", Turn: true}, {Name: "Emeka Nwosu", State: "waiting", Word: "Not yet", Sub: "Asked twice"}, {Name: "Funmi Ade", State: "late", Word: "Owing"}, {Name: "Tobi", State: "no"}, {Name: "Ngozi"}},
			Lines: []wd.DrawnLine{{Label: "Group", Value: "Market women"}}},
		"*Cloth for December*\n₦60,000 of ₦100,000 · 60%":                     {Type: "progress", Title: "Cloth for December", Progress: &wd.DrawnProgress{Value: "₦60,000", Target: "₦100,000", Percent: 60}},
		"*My day*\nGood morning.\nTo deliver: 6 · 2 are late\nSold: ₦184,500": {Type: "home", Title: "My day", Text: "Good morning.", Tiles: []wd.DrawnTile{{Label: "To deliver", Value: "6", Sub: "2 are late"}, {Label: "Sold", Value: "₦184,500"}}},
		"*Styles*\n• Agbada · Navy · ₦45,000":                                 {Type: "list", Title: "Styles", Rows: []wd.DrawnRow{{Title: "Agbada", Sub: "Navy", Value: "₦45,000"}}},
	} {
		if got := toolAnswerWords(lang.Tag("en"), a); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", a.Type, got, want)
		}
	}
	bs := []answerBtn{{Label: "Book", Tool: "book", Token: "t"}, {Label: "Call us", Call: "+2348031234567"}, {Label: "Our styles", Link: "https://ada.example/styles"}}
	const reach = "\n\nCall us: +2348031234567\nOur styles: https://ada.example/styles"
	if got := withReach("*Ready*", "", bs); got != "*Ready*"+reach {
		t.Errorf("under the words: %q", got)
	}
	if got := withReach("*Ready*\n\nhttps://app/runs/1", "https://app/runs/1", bs); got != "*Ready*"+reach+"\n\nhttps://app/runs/1" {
		t.Errorf("before the link: %q", got)
	}
	if got := withReach("*Ready*", "", bs[:1]); got != "*Ready*" {
		t.Errorf("nothing to call: %q", got)
	}
}

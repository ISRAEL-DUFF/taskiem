package api_test

import (
	"testing"
)

// Discover as people search it (the founder's report, November 2026:
// "search does not return any results"): a business that completes its
// listing the way an owner does (its profile's area and categories, a
// logo; its shop's items and hours) is found by what people type: its
// name or part of it, any case, with spaces around, an apostrophe, a
// product, a category's name or an everyday word for it ("restaurant"),
// a name with its area. Its profile's second category counts too, and
// several categories at once find any of them (Filters), paging through
// the same ones; the one category of older apps still works.
func TestDiscoverAsPeopleSearch(t *testing.T) {
	w := newDoorShopWorld(t)
	withChatLinks(w.world)
	// Mama's Kitchen: food, and fashion as its second category.
	w.owner.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Yaba", "categories": []string{"food", "fashion"}})
	if s, out := w.owner.rawPost(t, "/v1/business-profile/logo", "image/jpeg", photoN(t, 0)); s != 200 {
		t.Fatalf("logo: %d %v", s, out)
	}
	// Bola Bakes: no shop, its own settings in Discover.
	bola := w.tenant(t, "Bola Bakes", "bola@bola.test")
	bola.must(200, "PUT", "/v1/business-profile", map[string]any{"tagline": "Birthday cakes"})
	bola.must(200, "PUT", "/v1/settings/discover", map[string]any{"listed": true, "category": "beauty", "area": "Ikeja GRA", "hours": hoursOpen(true)})
	if s, out := bola.rawPost(t, "/v1/business-profile/logo", "image/jpeg", photoN(t, 1)); s != 200 {
		t.Fatalf("logo: %d %v", s, out)
	}
	w.discoverTick(t)

	tolu, _ := w.personIn(t, "+2348031110031")
	mama := []string{"Mama's Kitchen"}
	for q, want := range map[string][]string{
		"":                    {"Bola Bakes", "Mama's Kitchen"},
		"Mama's Kitchen":      mama,
		"mama's":              mama,
		"Mama’s":              mama,
		"MAMA ":               mama,
		"  kitch":             mama,
		"jollof":              mama,
		"Jollof Rice":         mama,
		"rice chapman":        mama,
		"food":                mama,
		"drinks":              mama,
		"restaurant":          mama,
		"restaurants":         mama,
		"fashion":             mama,
		"mama yaba":           mama,
		"mama's kitchen yaba": mama,
		"salon":               {"Bola Bakes"},
		"bola ikeja":          {"Bola Bakes"},
		"mama ikeja":          {},
	} {
		if got := discoverNames(t, tolu, map[string]any{"q": q}); !sameNames(got, want...) {
			t.Errorf("%q: %v, want %v", q, got, want)
		}
	}
	// Its owner, on their own person's You tab, finds it too.
	if got := discoverNames(t, w.owner, map[string]any{"q": "mama"}); !sameNames(got, mama...) {
		t.Errorf("the owner's own search: %v", got)
	}

	// Categories: one (older apps), several (any of them), with words.
	for _, c := range []struct {
		body map[string]any
		want []string
	}{
		{map[string]any{"category": "fashion"}, mama},
		{map[string]any{"categories": []string{"fashion"}}, mama},
		{map[string]any{"categories": []string{"beauty", "food"}}, []string{"Bola Bakes", "Mama's Kitchen"}},
		{map[string]any{"categories": []string{"beauty", "farm"}}, []string{"Bola Bakes"}},
		{map[string]any{"category": "farm", "categories": []string{"food"}}, mama},
		{map[string]any{"categories": []string{"beauty", "food"}, "q": "rice"}, mama},
		{map[string]any{"categories": []string{"beauty", "food"}, "offset": 1}, mama},
		{map[string]any{"categories": []string{"farm"}}, []string{}},
		{map[string]any{"categories": []string{}}, []string{"Bola Bakes", "Mama's Kitchen"}},
	} {
		if got := discoverNames(t, tolu, c.body); !sameNames(got, c.want...) {
			t.Errorf("%v: %v, want %v", c.body, got, c.want)
		}
	}
	tolu.must(400, "POST", "/v1/discover/search", map[string]any{"categories": []string{"food", "weapons"}})
	many := []string{}
	for range 14 {
		many = append(many, "food")
	}
	tolu.must(400, "POST", "/v1/discover/search", map[string]any{"categories": many})

	// A change to the profile reaches the listing with the next sweep.
	w.owner.must(200, "PUT", "/v1/business-profile", map[string]any{"area": "Yaba", "categories": []string{"food"}})
	w.discoverTick(t)
	if got := discoverNames(t, tolu, map[string]any{"categories": []string{"fashion"}}); len(got) != 0 {
		t.Errorf("fashion taken off the profile, still found: %v", got)
	}
}

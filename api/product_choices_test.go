package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Choices on the shop's own products (shopping plan P7, for the
// catalogue): set on a product, the catalogue gets an options column the
// first time; read back with the product and on the shop's page; cleared;
// refused as a front's item's are; a product in sizes keeps them, each of
// its sizes priced with its product's choices.
func TestProductChoices(t *testing.T) {
	w := shopWorld(t)
	st := withStock(w.world)
	owner := w.tenant(t, "Ada Cakes", "ada@cakes.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	cake := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Birthday cake", "quantity": 4, "price_kobo": 1500000},
		"Idempotency-Key", "c")["item"].(map[string]any)
	id := cake["id"].(string)
	choices := []any{
		map[string]any{"name": "Size", "choices": []any{map[string]any{"name": "6 inch"}, map[string]any{"name": "8 inch", "price_kobo": 500000}}},
		map[string]any{"name": "Extras", "any": true, "most": 2, "choices": []any{
			map[string]any{"name": "Candles", "price_kobo": 50000}, map[string]any{"name": "Gift wrap", "price_kobo": 100000},
			map[string]any{"name": "Message card"}}},
	}
	it := owner.must(200, "PATCH", "/v1/stock/items/"+id, map[string]any{"options": choices})["item"].(map[string]any)
	opts, _ := it["options"].([]any)
	if len(opts) != 2 || opts[1].(map[string]any)["any"] != true || opts[1].(map[string]any)["most"] != float64(2) {
		t.Fatalf("set: %v", it)
	}
	if cols := owner.must(200, "GET", "/v1/stock", nil)["columns"].(map[string]any); cols["options"] != "options" {
		t.Fatalf("the column is added and mapped: %v", cols)
	}
	found := false
	for _, x := range owner.must(200, "GET", "/v1/storefront/catalogue", nil)["items"].([]any) {
		if c := x.(map[string]any); c["id"] == id {
			found = true
			if o, _ := c["options"].([]any); len(o) != 2 || o[0].(map[string]any)["choices"].([]any)[1].(map[string]any)["price_kobo"] != float64(500000) {
				t.Fatalf("the page's copy: %v", c)
			}
		}
	}
	if !found {
		t.Fatal("not on the page's copy")
	}
	// Refused as a front's item's are: two groups of one name, a most
	// below one.
	owner.must(400, "PATCH", "/v1/stock/items/"+id, map[string]any{"options": []any{
		map[string]any{"name": "Size", "choices": []any{map[string]any{"name": "S"}}},
		map[string]any{"name": "size", "choices": []any{map[string]any{"name": "M"}}}}})
	owner.must(400, "PATCH", "/v1/stock/items/"+id, map[string]any{"options": []any{
		map[string]any{"name": "Extras", "any": true, "most": -1, "choices": []any{map[string]any{"name": "A"}, map[string]any{"name": "B"}}}}})
	// Cleared.
	if it := owner.must(200, "PATCH", "/v1/stock/items/"+id, map[string]any{"options": []any{}})["item"].(map[string]any); it["options"] != nil {
		t.Fatalf("cleared: %v", it)
	}

	// A T-shirt in sizes, with a print: each size is priced with it.
	tee := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "T-shirt", "quantity": 0, "price_kobo": 800000},
		"Idempotency-Key", "t")["item"].(map[string]any)
	tid := tee["id"].(string)
	out := owner.must(200, "PUT", "/v1/stock/items/"+tid+"/variants", map[string]any{
		"choices": []any{map[string]any{"name": "Size", "values": []string{"M", "L"}}},
		"cells":   []any{map[string]any{"variant": map[string]any{"Size": "M"}, "count": 3}, map[string]any{"variant": map[string]any{"Size": "L"}, "count": 2}},
	}, "Idempotency-Key", "tv")
	owner.must(200, "PATCH", "/v1/stock/items/"+tid, map[string]any{"options": []any{
		map[string]any{"name": "Print", "any": true, "choices": []any{map[string]any{"name": "A name", "price_kobo": 200000}}}}})
	var size string
	for _, x := range out["variants"].([]any) {
		if v := x.(map[string]any); v["name"] == "T-shirt – M" {
			size = v["id"].(string)
		}
	}
	tenant := uuid.MustParse(owner.must(200, "GET", "/v1/me", nil)["tenant_id"].(string))
	got, err := st.Catalogue.(*storefront.XenibaseCatalogue).Items(context.Background(), tenant, storefront.Source{}, []string{size})
	if err != nil || len(got[size].Options) != 1 || got[size].Options[0].Choices[0].PriceKobo != 200000 {
		t.Fatalf("the size's choices, from its product: %+v %v", got[size], err)
	}
}

// PR 307 review fixes: choices are a product's, never a size's; a change
// refused for another reason adds no column; a column named options that
// holds something else is said, not a second one added; a size listed
// carries its product's choices.
func TestProductChoicesReviewFixes(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	owner := w.tenant(t, "Zuri Atelier", "ada@zuri.test")
	owner.must(200, "POST", "/v1/stock/setup", nil)
	print := []any{map[string]any{"name": "Print", "any": true, "choices": []any{map[string]any{"name": "A name", "price_kobo": 200000}}}}
	tee := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "T-shirt", "quantity": 0, "price_kobo": 800000},
		"Idempotency-Key", "t")["item"].(map[string]any)
	tid := tee["id"].(string)
	// Refused for its price: no column added.
	owner.must(400, "PATCH", "/v1/stock/items/"+tid, map[string]any{"options": print, "price_kobo": -1})
	if cols := owner.must(200, "GET", "/v1/stock", nil)["columns"].(map[string]any); cols["options"] != nil {
		t.Fatalf("a column added by a change refused: %v", cols)
	}
	out := owner.must(200, "PUT", "/v1/stock/items/"+tid+"/variants", map[string]any{
		"choices": []any{map[string]any{"name": "Size", "values": []string{"M", "L"}}},
		"cells":   []any{map[string]any{"variant": map[string]any{"Size": "M"}, "count": 3}, map[string]any{"variant": map[string]any{"Size": "L"}, "count": 2}},
	}, "Idempotency-Key", "tv")
	size := out["variants"].([]any)[0].(map[string]any)["id"].(string)
	owner.must(400, "PATCH", "/v1/stock/items/"+size, map[string]any{"options": print})
	owner.must(200, "PATCH", "/v1/stock/items/"+tid, map[string]any{"options": print})
	for _, x := range owner.must(200, "GET", "/v1/stock", nil)["items"].([]any) {
		if it := x.(map[string]any); it["variant_of"] == tid {
			if o, _ := it["options"].([]any); len(o) != 1 {
				t.Fatalf("a size listed without its product's choices: %v", it)
			}
		}
	}

	// Another business whose products table has a number column named
	// options: said, with nothing added.
	other := w.tenant(t, "Ada Cakes", "ada@cakes.test")
	other.must(200, "POST", "/v1/stock/setup", nil)
	table := other.must(200, "GET", "/v1/storefront", nil)["catalogue_table"].(string)
	if s, out := other.do("POST", "/v1/tables/"+table+"/columns", map[string]any{"name": "options", "type": "number"}); s != 200 && s != 201 {
		t.Fatalf("a number column: %d %v", s, out)
	}
	cake := other.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Cake", "quantity": 1}, "Idempotency-Key", "c")["item"].(map[string]any)
	if got := other.must(409, "PATCH", "/v1/stock/items/"+cake["id"].(string), map[string]any{"options": print}); got["code"] != "no_options_column" {
		t.Fatalf("a number column named options: %v", got)
	}
}

package api

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// P7 review fix: a list keeping its options in a text column takes them
// as JSON text (refused as "must be text" before), read back by the shop.
func TestFrontItemOptionsInText(t *testing.T) {
	cell := []any{map[string]any{"name": "Size", "choices": []any{map[string]any{"name": "Large", "price": 5.0}}}}
	text := datatables.Table{Columns: []datatables.Column{{Name: "options", Type: "text"}}}
	v, err := optionsValue(text, "options", cell)
	if s, ok := v.(string); err != nil || !ok || s != `[{"choices":[{"name":"Large","price":5}],"name":"Size"}]` {
		t.Fatalf("text: %#v %v", v, err)
	}
	if _, err := datatables.CheckRow(text.Columns, map[string]any{"options": v}, false, false); err != nil {
		t.Fatalf("checked: %v", err)
	}
	if o := storefront.ParseOptions(v); len(o) != 1 || o[0].Choices[0].PriceKobo != 500 {
		t.Fatalf("read back: %+v", o)
	}
	js := datatables.Table{Columns: []datatables.Column{{Name: "options", Type: "json"}}}
	if v, _ := optionsValue(js, "options", cell); v == nil {
		t.Fatal("json")
	}
}

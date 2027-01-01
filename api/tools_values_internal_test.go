package api

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/ai/understand"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A scanned code in a tool's echo reads as its text, never as a map.
func TestToolValuesScanReadsAsText(t *testing.T) {
	got := toolValues(&wd.Definition{}, map[string]any{"code": map[string]any{"text": "6151234567890", "format": "ean13"}})
	if len(got) != 1 || got[0].Value != "6151234567890" {
		t.Fatalf("echo: %+v", got)
	}
}

// With no model, a tool's amount said last goes to its number, never into
// its words; words that are not so are left for the form.
func TestPlainToolWords(t *testing.T) {
	sale := understand.ToolInfo{Inputs: []understand.ToolInput{{Name: "what", Type: "string", Required: true}, {Name: "amount", Type: "number"}, {Name: "note", Type: "string"}}}
	got := plainToolWords(sale, "2 bags of rice 45000")
	if got["what"] != "2 bags of rice" || got["amount"] != "45000" || len(got) != 2 {
		t.Fatalf("a sale: %v", got)
	}
	for _, words := range []string{"45000", "2 bags of rice", "rice for 12 Allen Avenue"} {
		if got := plainToolWords(sale, words); got != nil {
			t.Errorf("%q: %v", words, got)
		}
	}
	two := understand.ToolInfo{Inputs: append(sale.Inputs[:2:2], understand.ToolInput{Name: "count", Type: "integer"})}
	if got := plainToolWords(two, "rice 45000"); got != nil {
		t.Errorf("two numbers: %v", got)
	}
}

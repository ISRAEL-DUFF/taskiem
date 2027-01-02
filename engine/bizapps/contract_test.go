package bizapps_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/internal/schemacheck"
	"github.com/israel-duff/taskiem/schemas"
)

// The page developers read (docs/contracts/app-v1.md) says what the code
// does: its document is one that can be published and fits the published
// schema, its answers are drawn, and its signature is the one we send.
func TestContractPage(t *testing.T) {
	raw, err := os.ReadFile("../../docs/contracts/app-v1.md")
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	var doc *bizapps.Document
	var answers [][]byte
	for _, m := range regexp.MustCompile("(?s)```json\n(.*?)```").FindAllStringSubmatch(page, -1) {
		if !strings.Contains(m[1], `"app": "app/v1"`) {
			answers = append(answers, []byte(m[1]))
			continue
		}
		if doc, err = bizapps.Parse([]byte(m[1])); err != nil {
			t.Fatal(err)
		}
		if p := doc.Problems(); len(p) != 0 {
			t.Errorf("the page's document: %v", p)
		}
		if p := schemacheck.New("https://schemas.taskiem.dev/app/v1.json", schemas.AppV1).Validate([]byte(m[1])); len(p) != 0 {
			t.Errorf("the page's document and the schema: %v", p)
		}
	}
	if doc == nil || len(answers) != 18 {
		t.Fatalf("the page has a document: %v, and %d answers, want 18", doc != nil, len(answers))
	}
	for _, a := range answers {
		if strings.Contains(string(a), `{"plans"`) {
			// A part of a document: its plans, and the command that offers one.
			var part bizapps.Document
			if err := json.Unmarshal(a, &part); err != nil {
				t.Fatal(err)
			}
			doc.Plans, doc.Commands = part.Plans, append(doc.Commands, part.Commands...)
			if p := doc.Problems(); len(p) != 0 {
				t.Errorf("the page's plans: %v", p)
			}
			continue
		}
		_, err := bizapps.ReadReply(a, doc, nil)
		if err != nil {
			_, err = bizapps.ReadLink(a, doc, nil)
		}
		if err != nil && strings.Contains(string(a), `{"choices"`) {
			_, err = bizapps.ReadChoices(a, doc, nil)
		}
		if err != nil && strings.Contains(string(a), `{"data"`) {
			_, err = bizapps.ReadCall(a, doc, nil)
		}
		if err != nil && strings.Contains(string(a), `"kind"`) {
			_, err = bizapps.ReadTell(a, doc, nil)
		}
		if err != nil {
			t.Errorf("%s: %v", a, err)
		}
	}
	at := time.Unix(1799229720, 0)
	_, sum, _ := strings.Cut(bizapps.Sign(at, []byte(`{"v":1}`), "tak_example"), "v1=")
	if !strings.Contains(page, sum) {
		t.Errorf("the page's signature to try is not %s", sum)
	}
}

// What the schema refuses, Problems refuses too, and the other way round
// for what a document alone can tell.
func TestSchemaAgrees(t *testing.T) {
	ok := map[string]any{
		"app": "app/v1", "handle": "gorro", "name": "Gorro", "about": "Savings",
		"connection": map[string]any{"url": "https://api.gorro.example/t"},
		"commands":   []any{map[string]any{"name": "balance", "about": "What you saved"}},
		"help":       map[string]any{"phone": "+2348031234567"},
	}
	for name, change := range map[string]func(m map[string]any){
		"as it is":       func(map[string]any) {},
		"a short word":   func(m map[string]any) { m["handle"] = "go" },
		"no help":        func(m map[string]any) { m["help"] = map[string]any{} },
		"no commands":    func(m map[string]any) { m["commands"] = []any{} },
		"http":           func(m map[string]any) { m["connection"] = map[string]any{"url": "http://api.gorro.example/t"} },
		"another colour": func(m map[string]any) { m["colour"] = "gold" },
		"sees contacts":  func(m map[string]any) { m["sees"] = []any{"contacts"} },
		"Taskiem's word": func(m map[string]any) { m["commands"] = []any{map[string]any{"name": "help", "about": "x"}} },
		"a customer field": func(m map[string]any) {
			m["commands"] = []any{map[string]any{"name": "pay", "about": "x", "input": map[string]any{"type": "object", "properties": map[string]any{"customer": map[string]any{"type": "string", "title": "Who"}}}}}
		},
		"an object field": func(m map[string]any) {
			m["commands"] = []any{map[string]any{"name": "pay", "about": "x", "input": map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "object", "title": "A"}}}}}
		},
	} {
		m := map[string]any{}
		for k, v := range ok {
			m[k] = v
		}
		change(m)
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		d, err := bizapps.Parse(raw)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		code := d.Problems()
		schema := schemacheck.New("https://schemas.taskiem.dev/app/v1.json", schemas.AppV1).Validate(raw)
		if want := name == "as it is"; (len(code) == 0) != want || (len(schema) == 0) != want {
			t.Errorf("%s: the code says %v, the schema %v", name, code, schema)
		}
	}
}

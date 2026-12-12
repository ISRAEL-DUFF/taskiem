package templates_test

import (
	"testing"

	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/moneyout"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/templates"
)

// A workflow of a business's own sends money out only behind an approval
// (engine/runtime/moneyguard.go), so every library template with a paying
// step puts one before it: made into a workflow, it can be published.
func TestLibraryTemplatesThatPayAskFirst(t *testing.T) {
	lib := templates.Default()
	reg := registry(t)
	find := expansion.Library(lib)
	for _, tpl := range lib.List() {
		doc, err := tpl.Instantiate(tpl.Examples(), "")
		if err != nil {
			t.Fatalf("%s: %v", tpl.ID, err)
		}
		def, err := wd.Load(doc)
		if err != nil {
			t.Fatalf("%s: %v", tpl.ID, err)
		}
		if def.HasTemplates() {
			expanded, _, err := expansion.ExpandTemplates(doc, find)
			if err != nil {
				t.Fatalf("%s: %v", tpl.ID, err)
			}
			if def, err = wd.Load(expanded); err != nil {
				t.Fatalf("%s: %v", tpl.ID, err)
			}
		}
		for _, id := range moneyout.Steps(def, reg) {
			if len(moneyout.Behind(def, id)) == 0 {
				t.Errorf("%s: the step %s sends money out and no approval comes before it", tpl.ID, id)
			}
		}
	}
}

package publicweb

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/brand"
)

// Page budgets (docs/spec/storefronts.md 8.4): a public page must be usable
// within 3 seconds on 3G on a low-end phone, so its HTML and the files it
// loads are kept small. These are the ceilings; pages should sit well
// under them.
const (
	maxPageHTML   = 60 << 10 // per page, before images
	maxStylesPage = 64 << 10 // the stylesheets a page loads: its theme's (a skin's, on top of the theme it is drawn on), its colour's, the shop sheet every page has and the cart's, as written
	maxStylesGz   = 14 << 10 // the same, as sent (gzip): what a phone waits for, with layouts for phones, tablets and desktops (decision 0077, shopping plan P2)
	maxBasketJS   = 10 << 10 // the basket's scripts as sent (gzip), which an order page loads together: the total (order.js) and the cart (cart.js, decision 0077)
	maxScriptTot  = 14 << 10 // the scripts one kind of page may load together, as sent (gzip): a shop's (the basket, the item sheet, copying), a form's (framing, device fields)
)

func TestPageBudget(t *testing.T) {
	f := &fakeHosts{sites: map[string]Site{"ada.shops.test": {Kind: "storefront"}, "closed.shops.test": {Suspended: true}}}
	_, h := newServer(f)
	for _, host := range []string{"ada.shops.test", "closed.shops.test", "nobody.shops.test"} {
		if n := get(h, "GET", host, "/").Body.Len(); n > maxPageHTML {
			t.Errorf("%s: page is %d bytes, budget %d", host, n, maxPageHTML)
		}
	}
	// A hosted form, with every kind of field.
	e := newFormHost(t)
	e.add("widgets00001", `{"title":"Everything"}`, widgetSchema)
	e.add("loan00000001", loanTrigger, loanSchema)
	for _, path := range []string{"/f/widgets00001", "/f/loan00000001", "/embed/f/loan00000001"} {
		if n := e.get(path).Body.Len(); n > maxPageHTML {
			t.Errorf("%s: page is %d bytes, budget %d", path, n, maxPageHTML)
		}
	}
	var basket int
	kinds := map[string][]string{"shop": {"order.js", "cart.js", "item.js", "copy.js"}, "booking": {"booking.js"}, "form": {"form-embed.js", "form-device.js"}, "selling": {"sell.js", "form-embed.js", "keep.js"}, "family": {"family-ask.js"}, "orders": {"orders.js"}}
	var every []string
	for _, names := range kinds {
		every = append(every, names...)
	}
	for name := range assetNames {
		if strings.HasSuffix(name, ".js") && !slices.Contains(every, name) {
			t.Errorf("%s: a script no page kind is counted with; add it to one", name)
		}
	}
	var basketJS []byte
	for _, name := range []string{"order.js", "cart.js"} {
		a, ok := assets[strings.TrimPrefix(assetNames[name], staticPrefix)]
		if !ok {
			t.Fatalf("no %s", name)
		}
		basketJS = append(basketJS, a.body...)
	}
	basket = gzipped(basketJS)
	if basket > maxBasketJS {
		t.Errorf("the basket's scripts: %d bytes (budget %d)", basket, maxBasketJS)
	}
	for kind, names := range kinds {
		var all []byte
		for _, name := range names {
			all = append(all, assets[strings.TrimPrefix(assetNames[name], staticPrefix)].body...)
		}
		js := gzipped(all)
		if js > maxScriptTot {
			t.Errorf("a %s page's scripts: %d bytes (budget %d)", kind, js, maxScriptTot)
		}
	}
	// A page loads one theme's stylesheet (a skin's on top of its base's),
	// its colour's, the shop sheet and the cart's.
	body := func(name string) []byte { return assets[strings.TrimPrefix(assetNames[name], staticPrefix)].body }
	for _, theme := range brand.Themes {
		if _, ok := assetNames["theme-"+theme+".css"]; !ok {
			t.Fatalf("%s: no stylesheet", theme)
		}
		var all bytes.Buffer
		all.WriteString(brand.PaletteOf("#0b6e4f").CSS())
		for _, name := range []string{"item-sheet.css", "cart.css", "theme-" + brand.Base(theme) + ".css"} {
			all.Write(body(name))
		}
		if b := brand.Base(theme); b != theme {
			all.Write(body("theme-" + theme + ".css"))
		}
		if all.Len() > maxStylesPage {
			t.Errorf("%s: stylesheets %d bytes, budget %d", theme, all.Len(), maxStylesPage)
		}
		if n := gzipped(all.Bytes()); n > maxStylesGz {
			t.Errorf("%s: stylesheets %d bytes compressed, budget %d", theme, n, maxStylesGz)
		}
	}
}

// gzipped is the size of b as a server sends it, compressed.
func gzipped(b []byte) int {
	var gz bytes.Buffer
	w, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	_, _ = w.Write(b)
	_ = w.Close()
	return gz.Len()
}

// policyBreaks are what the public CSP refuses in a page.
var policyBreaks = []*regexp.Regexp{
	regexp.MustCompile(`(?i)<script(\s[^>]*)?>\s*(?:[^<\s]|<[^/])`), // a script with a body, not just its end tag
	regexp.MustCompile(`(?i)<script(?:\s[^>]*)?\ssrc=["']?(https?:)?//`),
	regexp.MustCompile(`(?i)<style`),
	regexp.MustCompile(`(?i)\sstyle=`),
	regexp.MustCompile(`(?i)\son[a-z]+=`),
	regexp.MustCompile(`(?i)javascript:`),
}

// TestTemplatesKeepThePolicy: the public CSP allows no inline script,
// style or event handler, so a template that used one would break in the
// browser. Catch it here instead.
func TestTemplatesKeepThePolicy(t *testing.T) {
	err := fs.WalkDir(templateFS, "templates", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templateFS.ReadFile(p)
		if err != nil {
			return err
		}
		for _, re := range policyBreaks {
			if re.Match(b) {
				t.Errorf("%s: %s is not allowed by the public CSP", p, re)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

package main

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Which docs are public (decision 0025). Every Markdown file under docs/
// is either listed in nav, and published, or matched by internal, and
// not; a test fails for a file that is neither, so a new doc is a choice.

// section is a group of pages in the site's navigation. A page is named
// by its path under docs/ without ".md" ("integrations/slack"); a name
// ending in "/*" stands for every public page in that directory, by
// title; "README" files are named by their directory ("contracts").
type section struct {
	Title string
	Pages []string
}

var nav = []section{
	{"For business owners", []string{"guide/index", "guide/start-from-chat", "guide/start", "guide/templates", "guide/connections", "guide/opay-terminals", "guide/moniepoint-terminals", "guide/paying-people", "guide/receiving-money", "guide/busy-days-and-branches", "guide/your-riders", "guide/your-stock", "guide/sell-more-than-one-thing", "guide/what-your-business-uses", "guide/bill-subscribers", "guide/trade-with-businesses", "guide/schools", "guide/tables", "guide/keep-your-records-in-chat", "guide/changing-a-workflow", "guide/settings", "guide/own-domain", "guide/your-website", "guide/own-whatsapp-number", "guide/on-your-phone"}},
	{"Get started", []string{"onboarding", "templates", "schools", "data-tables", "pages", "dashboard", "environments", "cli"}},
	{"Money", []string{"invoices", "money-log", "matching", "leaks", "money-reports"}},
	{"Build workflows", []string{"workflow-builder", "tools", "sdk", "readiness", "code-steps", "container-steps", "ai", "alerts"}},
	{"Connectors", []string{"connector-sdk", "connector-submissions", "integrations/*"}},
	{"Channels", []string{"whatsapp", "telegram", "updates", "ussd", "email", "languages"}},
	{"Govern and secure", []string{"governance", "privacy", "compliance", "byok", "git"}},
	{"Embed Taskiem", []string{"embedding"}},
	{"Plans and billing", []string{"billing"}},
	{"Run it yourself", []string{"operations", "vm", "kubernetes", "cloud", "reliability", "operator-console"}},
	{"Contracts", []string{"contracts", "contracts/*"}},
}

// internal are the docs the site leaves out, by path pattern
// (path.Match, without ".md"), and why.
var internal = []struct{ pattern, why string }{
	{"phase-*-status", "build-plan progress for the team"},
	{"needs-people", "the team's list of decisions and work waiting on people"},
	{"xenibase-integration", "a delivery plan"},
	{"partner-tracker", "what is outstanding with each partner, for the team"},
	{"performance", "load-test results from a development machine, not production figures"},
	{"public-host", "the public host is built but off until Phase 5 ships; publish it with storefronts"},
	{"messages", "SMS and email to customers are built but idle until Phase 5 ships; publish them with storefronts"},
	{"clean-room-policy", "how contributors work; it belongs with CONTRIBUTING.md"},
	{"spec/*", "the internal product specification and build plan"},
	{"strategy/*", "strategy proposals and the user-story catalogue, for the team"},
	{"strategy/*/*", "the marketing kit's card maker, for the team"},
	{"strategy/*/*/*", "the marketing kit's social posts, for the team"},
	{"security/*", "the threat model, self-review and pen-test scope"},
	{"decisions/*", "architecture decision records for the team"},
	{"integrations/iswallet-answers-*", "correspondence with a partner"},
	{"integrations/archive/*", "superseded partner guides, kept for the record"},
	{"integrations/xenibase-storage-api", "a copy of a partner's API reference, for the team"},
	{"integrations/payrolla-reference/*", "Payrolla's own integration pack and reply (decision 0044 R0), for the team"},
	{"integrations/payrolla-reference/api/*", "Payrolla's own API, webhook and embedding reference, for the team"},
	{"media", "storage for storefronts and forms is built but idle until Phase 5 ships; publish it with storefronts"},
	{"embed-sites", "embedding storefronts and forms is built but off until Phase 5 ships; publish it with storefronts"},
	{"storefronts", "storefronts are built but off until Phase 5 ships; publish with them"},
	{"dispatch", "riders and deliveries ride on storefront orders, off until Phase 5 ships; publish them with storefronts"},
	{"ecommerce", "the E-commerce area's first phase (the order desk), on storefront orders; publish it with storefronts once its later phases are built"},
	{"stock", "stock rides on the storefront's catalogue, off until Phase 5 ships; publish it with storefronts"},
	{"forms", "hosted forms are built but off until Phase 5 ships; publish them with storefronts"},
	{"moderation", "storefront trust and safety is built but idle until Phase 5 ships; publish it with storefronts"},
	{"agents", "field agents are built but idle until Phase 5 ships; publish them with storefronts"},
	{"runbooks/*", "Taskiem's own runbooks for its environments, for the team"},
	{"legal/*", "drafts of the privacy notice's and terms' sections, for counsel to review; not yet in force"},
	{"brand", "Taskiem's logo files and colour rules, for the team and its designers"},
	{"store/*/*", "app-store listings: their words and pictures, pasted into the stores by the team"},
	{"brand/screens", "how the web app's screens use the brand, for the team and coding agents"},
	{"atlas", "the engineering atlas's maintainer guide; the atlas itself is docs/atlas/site/index.html"},
	{"help", "how the help manual's pages are written, for the team and coding agents"},
	{"help/problems", "faults found in the product while listing it for the help manual, for the team"},
	{"help/orders/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/invoices/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/money/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/stock/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/shop/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/linked/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/chat/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/settings/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/paying/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/team/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/schools/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/building/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/voice/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/people/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/you/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/payroll/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/desk/*", "the help manual's pages, published on a help site of their own, not here"},
	{"help/coverage/*", "the help manual's lists of what exists and which page explains it, for the team"},
}

// isInternal reports whether a docs page (path without ".md") stays out of the site.
func isInternal(name string) (bool, string) {
	for _, x := range internal {
		// A directory's README page is named by the directory.
		ok, _ := path.Match(x.pattern, name)
		readme, _ := path.Match(x.pattern, name+"/README")
		if ok || readme {
			return true, x.why
		}
	}
	return false, ""
}

// pageName is a docs-relative Markdown path's page name: "contracts/README.md" is "contracts".
func pageName(rel string) string {
	rel = filepath.ToSlash(strings.TrimSuffix(rel, ".md"))
	if d, f := path.Split(rel); f == "README" && d != "" {
		return strings.TrimSuffix(d, "/")
	}
	return rel
}

// sourceOf is the docs-relative Markdown path for a page name.
func sourceOf(fsys fs.FS, name string) string {
	if _, err := fs.Stat(fsys, name+".md"); err == nil {
		return name + ".md"
	}
	return name + "/README.md"
}

// navPages expands nav against the docs present: each section's pages in
// order, globs by title. It fails on a named page that does not exist, is
// internal, or appears twice.
func navPages(fsys fs.FS, titles map[string]string) ([][]string, error) {
	seen := map[string]bool{}
	var out [][]string
	for _, sec := range nav {
		var pages []string
		for _, p := range sec.Pages {
			var names []string
			if dir, ok := strings.CutSuffix(p, "/*"); ok {
				matches, err := fs.Glob(fsys, dir+"/*.md")
				if err != nil {
					return nil, err
				}
				for _, m := range matches {
					n := pageName(m)
					if bad, _ := isInternal(n); !bad && n != dir {
						names = append(names, n)
					}
				}
				slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(titles[a]), strings.ToLower(titles[b])) })
			} else {
				if _, err := fs.Stat(fsys, sourceOf(fsys, p)); err != nil {
					return nil, fmt.Errorf("nav names %s, which is not in docs/", p)
				}
				if bad, _ := isInternal(p); bad {
					return nil, fmt.Errorf("nav names %s, which is internal", p)
				}
				names = []string{p}
			}
			for _, n := range names {
				if seen[n] {
					return nil, fmt.Errorf("nav names %s twice", n)
				}
				seen[n] = true
			}
			pages = append(pages, names...)
		}
		out = append(out, pages)
	}
	return out, nil
}

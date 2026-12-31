package lang_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/lang"
)

// A message sent as a button's words is one lang.ButtonMax knows, or a draft
// and a reviewed text for it could be longer than the button: WhatsApp cuts it.
// Found by how the chats use them (a Button's Title, a list's Button, a form's
// CTA, a choice's words), and by what en.json says of those titled at run time.
func TestEveryButtonIsKnown(t *testing.T) {
	c := lang.Default()
	files, _ := filepath.Glob("../../api/*.go")
	field := map[string]string{"Button": "Title", "List": "Button", "FlowMessage": "CTA", "namedChoice": ""}
	name := func(e ast.Expr) string {
		if a, ok := e.(*ast.ArrayType); ok {
			e = a.Elt
		}
		switch x := e.(type) {
		case *ast.SelectorExpr:
			return x.Sel.Name
		case *ast.Ident:
			return x.Name
		}
		return ""
	}
	seen := 0
	fset := token.NewFileSet()
	words := func(e ast.Expr) {
		ast.Inspect(e, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if fn := name(call.Fun); fn != "t" && fn != "tr" {
				return true
			}
			for _, a := range call.Args {
				if b, ok := a.(*ast.BinaryExpr); ok { // the start of an id, the rest at run time
					a = b.X
				}
				l, ok := a.(*ast.BasicLit)
				if !ok || l.Kind != token.STRING {
					continue
				}
				id, _ := strconv.Unquote(l.Value)
				if seen++; lang.ButtonMax(id) == 0 {
					t.Errorf("%s: %q is a button's words, and lang.ButtonMax does not know it", fset.Position(l.Pos()), id)
				}
				break
			}
			return true
		})
	}
	one := func(kind string, lit *ast.CompositeLit) {
		for i, e := range lit.Elts {
			kv, keyed := e.(*ast.KeyValueExpr)
			switch {
			case keyed && name(kv.Key) == field[kind]:
				words(kv.Value)
			case !keyed && i == 0 && field[kind] == "":
				words(e)
			}
		}
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(src, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || lit.Type == nil {
				return true
			}
			kind := name(lit.Type)
			if _, ok := field[kind]; !ok {
				return true
			}
			if _, many := lit.Type.(*ast.ArrayType); !many {
				one(kind, lit)
				return true
			}
			for _, e := range lit.Elts {
				if x, ok := e.(*ast.CompositeLit); ok && x.Type == nil {
					one(kind, x)
				}
			}
			return true
		})
	}
	if seen < 150 {
		t.Errorf("only %d buttons found; the scan is broken", seen)
	}
	// Telegram's alone, which holds as many as are written.
	free := map[string]bool{"connect.button": true, "orders_link.button": true, "receipt.button.view": true, "agent.share_button": true}
	about := regexp.MustCompile(`tapped|pressed|taps|no longer|does nothing|is gone`) // what is said once one is pressed
	says := regexp.MustCompile(`(?i)^(a |the |second )*(link )?button\b|'s button\b|20 characters`)
	for _, id := range c.IDs() {
		if e := c.File(lang.EN).Messages[id]; says.MatchString(e.Context) && !about.MatchString(e.Context) && !free[id] && lang.ButtonMax(id) == 0 {
			t.Errorf("%s is a button by its context, and lang.ButtonMax does not know it: %s", id, e.Context)
		}
	}
}

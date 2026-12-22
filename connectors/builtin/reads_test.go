package builtin

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

// opsCalled is the operations each of a connector's actions calls, read
// from the connector's own source: the handler named for the action where
// the connector is made, and the methods of the same type the handler
// calls in turn. An operation is a method of one of the package's
// interfaces (Ops, and any other the actions are given); a call of that
// name on anything counts, so nothing is missed by how it is reached.
func opsCalled(t *testing.T, id string) map[string][]string {
	t.Helper()
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join("..", id, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no source for %s: %v", id, err)
	}
	// Methods by their receiver's type: the handlers are one type's, and
	// another type of the package may have a method of the same name.
	byType := map[string]map[string]*ast.FuncDecl{}
	handler := map[string]string{}
	ops := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv != nil && len(n.Recv.List) == 1 {
					recv := n.Recv.List[0].Type
					if star, ok := recv.(*ast.StarExpr); ok {
						recv = star.X
					}
					if id, ok := recv.(*ast.Ident); ok {
						if byType[id.Name] == nil {
							byType[id.Name] = map[string]*ast.FuncDecl{}
						}
						byType[id.Name][n.Name.Name] = n
					}
				}
			case *ast.InterfaceType:
				for _, m := range n.Methods.List {
					for _, name := range m.Names {
						ops[name.Name] = true
					}
				}
			case *ast.KeyValueExpr:
				// "name": connector.ActionFunc(a.handler)
				k, ok := n.Key.(*ast.BasicLit)
				call, isCall := n.Value.(*ast.CallExpr)
				if !ok || k.Kind != token.STRING || !isCall || len(call.Args) != 1 {
					return true
				}
				if fun, ok := call.Fun.(*ast.SelectorExpr); !ok || fun.Sel.Name != "ActionFunc" {
					return true
				}
				if sel, ok := call.Args[0].(*ast.SelectorExpr); ok {
					name, _ := strconv.Unquote(k.Value)
					handler[name] = sel.Sel.Name
				}
			}
			return true
		})
	}
	var methods map[string]*ast.FuncDecl
	for _, m := range byType {
		all := true
		for _, h := range handler {
			all = all && m[h] != nil
		}
		if all {
			methods = m
		}
	}
	if methods == nil {
		t.Fatalf("%s: no one type has every action's handler", id)
	}
	out := map[string][]string{}
	for action, h := range handler {
		seen, calls := map[string]bool{}, map[string]bool{}
		var walk func(name string)
		walk = func(name string) {
			fn := methods[name]
			if fn == nil || seen[name] {
				return
			}
			seen[name] = true
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if ops[sel.Sel.Name] {
					calls[sel.Sel.Name] = true
				}
				if _, own := sel.X.(*ast.Ident); own {
					walk(sel.Sel.Name) // a.helper(...)
				}
				return true
			})
		}
		walk(h)
		for c := range calls {
			out[action] = append(out[action], c)
		}
		sort.Strings(out[action])
	}
	return out
}

// A run in any environment may call an action classed read on the
// business's own records, and a read is retried freely. So an action of a
// connector that takes no connection is classed read only when it writes
// nothing: no row made, none changed, no link minted. Each such action is
// named here with the operations it calls, each read through and found
// to write nothing. A new read action, or one that calls another
// operation, fails until it is read through and named.
func TestReadActionsOfPlatformConnectorsCallOnlyOperationsThatWriteNothing(t *testing.T) {
	reads := map[string][]string{
		// A signed address to a stored file, for a while: no row.
		"email@1 file_url": {"FileURL"},
		"form@1 file_url":  {"FileURL"},

		"invoices@1 get":  {"Read"},
		"invoices@1 list": {"ListCustomersOverdue", "ListFor"},

		// Reads when the withdrawal account was last changed: nothing is
		// asked of a bank or a payment provider.
		"payments@1 payout_account": {"PayoutAccount"},

		"riders@1 list_riders": {"List"},
		"riders@1 get_rider":   {"Get"},

		"schools@1 list_students":  {"FindClass", "ListStudents"},
		"schools@1 get_student":    {"GetStudent"},
		"schools@1 list_classes":   {"ListClasses"},
		"schools@1 current_term":   {"Current"},
		"schools@1 list_fee_items": {"FindClass", "ListFees", "ResolveTerm"},
		"schools@1 term_invoices":  {"FindClass", "ListTermInvoices", "ResolveTerm"},
		"schools@1 list_debtors":   {"FindClass", "ListDebtors"},
		"schools@1 plan_decisions": {"ListPlanDecisions"},
		"schools@1 clearance":      {"ClearanceOf", "FindClass", "ListClearance", "ResolveTerm"},
		"schools@1 clearance_list": {"FindClass", "ListClearance", "ResolveTerm"},

		"stock@1 list_items":     {"Items"},
		"stock@1 get_item":       {"Item"},
		"stock@1 low_items":      {"Items"},
		"stock@1 list_purchases": {"ListPurchases"},
		"stock@1 sales_day":      {"SalesDay"},
		"stock@1 movements":      {"Movements"},

		"storefront@1 recent_customers": {"RecentCustomers"},
		"storefront@1 get_booking":      {"GetBooking"},
	}
	// link@1 hands every action to one operation by its name
	// (api/link_connector.go): its reads are read through there.
	byName := map[string][]string{"link@1": {"get_bill", "list_bills", "get_order", "price_of", "low_orders"}}

	reg := connector.NewRegistry()
	if err := Register(reg, Options{}); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range reg.List() {
		if c.Manifest.Auth.Type != "none" || len(c.Manifest.Auth.Fields) > 0 || c.Manifest.Auth.OAuth2 != nil {
			continue
		}
		ref := c.Ref()
		var called map[string][]string
		if byName[ref] == nil {
			called = opsCalled(t, c.Manifest.ID)
		}
		for name, spec := range c.Manifest.Actions {
			if spec.Class != effects.Read {
				continue
			}
			if names, ok := byName[ref]; ok {
				if !slices.Contains(names, name) {
					t.Errorf("%s %s is classed read and is not named here: read it through, and class it a write if it makes or changes anything", ref, name)
				}
				continue
			}
			want, ok := reads[ref+" "+name]
			seen[ref+" "+name] = true
			if !ok {
				t.Errorf("%s %s is classed read and is not named here (it calls %v): read those through, and class it a write if any makes or changes anything", ref, name, called[name])
				continue
			}
			if got := called[name]; !slices.Equal(got, want) {
				t.Errorf("%s %s calls %v, and %v were read through: read the others through, and class it a write if any makes or changes anything", ref, name, got, want)
			}
		}
	}
	for k := range reads {
		if !seen[k] {
			t.Errorf("%s is named here and is no read action now: take it off", k)
		}
	}
}

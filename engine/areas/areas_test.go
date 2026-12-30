package areas_test

import (
	"errors"
	"testing"

	"github.com/israel-duff/taskiem/engine/areas"
)

func state(on ...areas.Area) areas.State {
	s := areas.State{}
	for _, a := range on {
		s[a] = true
	}
	return s
}

func TestApplyDependencies(t *testing.T) {
	// Turning on the shop turns on orders.
	next, err := areas.Apply(state(), map[areas.Area]bool{areas.Storefront: true})
	if err != nil || !next.On(areas.Storefront) || !next.On(areas.Orders) {
		t.Fatalf("storefront on: %v %v", next, err)
	}
	// Schools needs money.
	next, err = areas.Apply(state(), map[areas.Area]bool{areas.Schools: true})
	if err != nil || !next.On(areas.Money) {
		t.Fatalf("schools on: %v %v", next, err)
	}
	// E-commerce needs the shop, orders, stock and money; none of them can
	// go off under it.
	next, err = areas.Apply(state(), map[areas.Area]bool{areas.Ecommerce: true})
	if err != nil || !next.On(areas.Storefront) || !next.On(areas.Orders) || !next.On(areas.Stock) || !next.On(areas.Money) || next.On(areas.Links) {
		t.Fatalf("ecommerce on: %v %v", next, err)
	}
	if _, err = areas.Apply(next, map[areas.Area]bool{areas.Stock: false}); err == nil {
		t.Fatal("stock went off under e-commerce")
	}
	if a, ok := areas.ConnectorArea("desk@1"); !ok || a != areas.Ecommerce {
		t.Fatalf("desk@1 belongs to %q %v", a, ok)
	}
	// Orders cannot go off under a shop that is on.
	_, err = areas.Apply(state(areas.Storefront, areas.Orders), map[areas.Area]bool{areas.Orders: false})
	var blocked *areas.BlockedError
	if !errors.As(err, &blocked) || blocked.Area != areas.Storefront || blocked.Needed != areas.Orders {
		t.Fatalf("orders off under storefront: %v", err)
	}
	// Both off together is fine, in any order.
	next, err = areas.Apply(state(areas.Storefront, areas.Orders), map[areas.Area]bool{areas.Orders: false, areas.Storefront: false})
	if err != nil || next.On(areas.Storefront) || next.On(areas.Orders) {
		t.Fatalf("both off: %v %v", next, err)
	}
	// Asking for the shop on and orders off at once is a conflict, not a surprise.
	if _, err = areas.Apply(state(), map[areas.Area]bool{areas.Storefront: true, areas.Orders: false}); err == nil {
		t.Fatal("storefront on with orders off was accepted")
	}
	// The input is not changed.
	cur := state(areas.Stock)
	if _, err = areas.Apply(cur, map[areas.Area]bool{areas.Stock: false}); err != nil || !cur.On(areas.Stock) {
		t.Fatalf("input changed: %v %v", cur, err)
	}
}

func TestCatalogueAndDefaults(t *testing.T) {
	c := areas.Catalogue()
	if len(c) != len(areas.All) {
		t.Fatalf("catalogue: %d areas", len(c))
	}
	for _, i := range c {
		if i.Name == "" || i.Covers == "" || i.DependsOn == nil {
			t.Errorf("%s: incomplete %+v", i.Area, i)
		}
	}
	for _, a := range areas.All {
		// Schools and E-commerce are off until an owner turns them on.
		if got, want := areas.DefaultOn(a), a != areas.Schools && a != areas.Ecommerce; got != want {
			t.Errorf("DefaultOn(%s) = %v", a, got)
		}
	}
	if _, ok := areas.Valid("billing"); ok {
		t.Error("billing is not an area")
	}
}

// A tenant with every area off is a workflows workspace; any area on makes
// it a business (taskiem-for-everyone §18.2).
func TestTenantKind(t *testing.T) {
	none, err := areas.FromKinds([]string{})
	if err != nil {
		t.Fatal(err)
	}
	if !none.None() || areas.TenantKind(none) != areas.TenantWorkflows {
		t.Errorf("no kinds: %v %s", none, areas.TenantKind(none))
	}
	if areas.TenantKind(state(areas.Schools)) != areas.TenantBusiness || state(areas.Links).None() {
		t.Error("one area on is a business")
	}
	if areas.TenantKind(state()) != areas.TenantWorkflows {
		t.Error("an empty state is workflows")
	}
}

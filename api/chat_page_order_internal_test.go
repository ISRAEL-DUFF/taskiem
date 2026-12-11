package api

import (
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
)

func TestPageOrderWords(t *testing.T) {
	lines := []storefront.Line{{Name: "Jollof rice", Quantity: 2}, {Name: "Chicken", Quantity: 1}, {Name: "Canopy", Quantity: 3, Unit: "day"}}
	if got := pageOrderItems(lines); got != "2 Jollof rice, 1 Chicken, Canopy for 3 days" {
		t.Errorf("items: %q", got)
	}
	c := storefront.Customer{Name: "Chiamaka Obi", Phone: "+2348031234567"}
	if got := pageOrderCustomer(c, true); got != "Chiamaka" {
		t.Errorf("revealed: %q", got)
	}
	if got := pageOrderCustomer(c, false); got != "C•••" {
		t.Errorf("masked: %q", got)
	}
	if got := pageOrderCustomer(storefront.Customer{}, true); got != "" {
		t.Errorf("no name: %q", got)
	}
}

func TestWithoutPageOrders(t *testing.T) {
	order, run, other := uuid.New(), uuid.New(), uuid.New()
	list := []chatAlert{
		{Kind: "rider", ID: order.String()},
		{Kind: "rider", ID: other.String()},
		{Kind: "approval", Approval: &approvalItem{RunID: run, StepID: "decide"}},
		{Kind: "approval", Approval: &approvalItem{RunID: run, StepID: "ask_refund"}},
		{Kind: "low_stock", ID: "x"},
	}
	got := withoutPageOrders(list, map[uuid.UUID]bool{order: true}, map[uuid.UUID]bool{run: true})
	if len(got) != 3 || got[0].ID != other.String() || got[1].Approval.StepID != "ask_refund" || got[2].Kind != "low_stock" {
		t.Fatalf("left: %+v", got)
	}
	if got := withoutPageOrders(list, nil, nil); len(got) != len(list) {
		t.Fatalf("no cards, all shown: %d", len(got))
	}
}

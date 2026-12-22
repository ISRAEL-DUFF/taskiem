package api

import (
	"errors"
	"testing"
)

// TestMeterPlan: a meter's side is its company's plan: the one chosen, the
// only one unless it plainly says the other side, or the side said; else
// asked, and a company whose one plan is the other side refuses it.
func TestMeterPlan(t *testing.T) {
	pre := billProduct{Code: "ike-pre", Name: "Ikeja Prepaid", MeterType: "prepaid"}
	post := billProduct{Code: "ike-post", Name: "Ikeja Postpaid", MeterType: "postpaid"}
	plain := billProduct{Code: "ike-1", Name: "Ikeja Electric"}
	for _, c := range []struct {
		name       string
		list       []billProduct
		code, side string
		want       string
		ok         bool
	}{
		{"chosen", []billProduct{pre, post}, "ike-post", "prepaid", "ike-post", true},
		{"side said", []billProduct{pre, post}, "", "postpaid", "ike-post", true},
		{"side not said", []billProduct{pre, post}, "", "", "", false},
		{"only one, same side", []billProduct{pre}, "", "prepaid", "ike-pre", true},
		{"only one, side not said", []billProduct{pre}, "", "", "ike-pre", true},
		{"only one, other side", []billProduct{pre}, "", "postpaid", "", false},
		{"only one, no side in its name", []billProduct{plain}, "", "postpaid", "ike-1", true},
		{"none", nil, "", "prepaid", "", true},
	} {
		got, ok := meterPlan(c.list, c.code, c.side)
		code := ""
		if got != nil {
			code = got.Code
		}
		if ok != c.ok || code != c.want {
			t.Errorf("%s: got %q %v, want %q %v", c.name, code, ok, c.want, c.ok)
		}
	}
	var pr payRefused
	err := askMeterPlan(biller{Name: "Ikeja Electric", ShortName: "Ikeja"}, []billProduct{pre}, "postpaid")
	if !errors.As(err, &pr) || pr.code != "meter_side" {
		t.Fatalf("one plan of the other side: got %v, want meter_side", err)
	}
	if err := askMeterPlan(biller{Name: "Ikeja Electric"}, []billProduct{pre, post}, ""); !errors.As(err, &pr) || pr.code != "which_product" {
		t.Fatalf("two plans, no side: got %v, want which_product", err)
	}
}

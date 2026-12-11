package api_test

import (
	"fmt"
	"strings"
	"testing"
)

// A saved account removed and saved again under the name the business
// already pays is a changed account, not only a first payment: the owner
// is told so, the PIN does not pay it, staff's payment to it waits for
// the owner alone (a batch approval passes it by), and one payment made
// with a passkey settles it. The same holds when it is saved again with
// the number it had, and when the new one keeps the title under another
// name.
func TestSavedAccountAddedAgainIsAChangedAccount(t *testing.T) {
	w, owner := payPinWorld(t)
	key := addPasskey(t, owner, "Phone")
	admin := w.member(t, owner, "amaka@pinpay.test", "admin")
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay"}})
	owner.must(200, "PUT", "/v1/pay-limits/payer", map[string]any{"one_kobo": 5000000, "day_kobo": 10000000})
	clerk := w.member(t, owner, "clerk@pinpay.test", "payer")
	ckey := addPasskey(t, clerk, "Phone")
	amount := 2000000
	prep := func(c *client, payee string) map[string]any {
		t.Helper()
		amount += 10000 // never "the same again"
		return c.must(201, "POST", "/v1/payments", map[string]any{"payee": payee, "amount_kobo": amount, "purpose": "stock"})["payment"].(map[string]any)
	}
	savedID := func(name string) string {
		t.Helper()
		for _, x := range owner.must(200, "GET", "/v1/saved", nil)["saved"].([]any) {
			if x.(map[string]any)["name"] == name {
				return x.(map[string]any)["id"].(string)
			}
		}
		t.Fatalf("no saved account %s", name)
		return ""
	}
	// The business pays bayo: paid before, nothing to say.
	first := prep(owner, "bayo")
	owner.must(202, "POST", "/v1/payments/"+first["id"].(string)+"/confirm", map[string]any{"pin": "4829"})
	if p := prep(owner, "bayo"); p["changed_account"] != false {
		t.Fatalf("paid before, unchanged: %v", p)
	} else {
		owner.must(200, "POST", "/v1/payments/"+p["id"].(string)+"/cancel", nil)
	}

	cur := "bayo"
	for _, tc := range []struct{ why, name, number string }{
		{"added again with another number", "bayo", "0987654321"},
		{"added again with the number it had", "bayo", "0987654321"},
		{"added again under another name with its title", "bayo-mills", "0123456789"},
	} {
		// An admin removes it and saves it again: no passkey is asked.
		admin.must(204, "DELETE", "/v1/saved/"+savedID(cur), nil)
		cur = tc.name
		admin.must(201, "POST", "/v1/saved", map[string]any{"name": tc.name, "title": "Bayo Rice Mills", "kind": "bank_account",
			"bank_name": "Access Bank", "account_number": tc.number})

		// The owner is told the account changed, and the PIN does not pay it.
		p := prep(owner, tc.name)
		id := p["id"].(string)
		if p["changed_account"] != true {
			t.Fatalf("%s: not said changed: %v", tc.why, p)
		}
		if st, e := owner.do("POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": "4829"}); st != 403 || e["code"] != "pin_passkey_only" {
			t.Fatalf("%s: paid by PIN: %d %v", tc.why, st, e)
		}
		// Staff's payment to it waits as a changed account (which a batch
		// approval leaves for the owner to look at alone).
		c := prep(clerk, tc.name)
		cid := c["id"].(string)
		got := clerk.must(202, "POST", "/v1/payments/"+cid+"/confirm", map[string]any{"passkey": stepUp(t, clerk, ckey, "money.pay", "payment:"+cid)})["payment"].(map[string]any)
		if got["status"] != "waiting_ok" || !strings.Contains(fmt.Sprint(got["needs_ok"]), "changed") {
			t.Fatalf("%s: staff's payment: %v", tc.why, got)
		}
		// The owner's passkey pays it; after that it is the account known.
		owner.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"passkey": stepUp(t, owner, key, "money.pay", "payment:"+id)})
		if p := prep(owner, tc.name); p["changed_account"] != false {
			t.Fatalf("%s: still changed after it was paid with a passkey: %v", tc.why, p)
		} else {
			owner.must(200, "POST", "/v1/payments/"+p["id"].(string)+"/cancel", nil)
		}
	}
}

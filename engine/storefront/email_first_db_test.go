package storefront_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A customer of the web storefront who gave an email and a phone is told
// by email first; the SMS is held, standing in for it, sent only if the
// email fails. One who gave only a phone gets the SMS as before.
func TestNotifyEmailFirst(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	ref := w.submit("order", "after_accept", 300000)
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	out, err := w.orders.NotifyCustomer(ctx, w.env.Tenant, ref, "Pay for your order here: {link}", "", "pay:"+ref)
	if err != nil || !slices.Equal(out["queued"].([]string), []string{"email"}) || out["sms_if_email_fails"] != true {
		t.Fatalf("both given: %v %v", out, err)
	}
	var email, sms, standsIn string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT e.status, s.status, CASE WHEN s.fallback_for = e.id THEN 'yes' ELSE 'no' END
		FROM platform_messages e, platform_messages s WHERE e.dedup_key = $1 AND s.dedup_key = $2`, "pay:"+ref+":email", "pay:"+ref+":sms").Scan(&email, &sms, &standsIn); err != nil {
		t.Fatal(err)
	}
	if email != "pending" || sms != "held" || standsIn != "yes" {
		t.Fatalf("email %s, sms %s, stands in %s", email, sms, standsIn)
	}

	// Only a phone: the SMS goes as before.
	key, hash := storefront.NewStatusKey()
	ref2 := storefront.NewReference("ada-kitchen")
	w.keys[ref2] = key
	w.send(ref2, hash, storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Chi", Phone: "+2348031234568"},
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 1, PriceKobo: 100000, LineKobo: 100000}}, TotalKobo: 100000,
		Fulfilment: "pickup", Payment: "after_accept", Channel: "direct", Submitted: time.Now(), StatusKey: key})
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	out, err = w.orders.NotifyCustomer(ctx, w.env.Tenant, ref2, "Pay here: {link}", "", "pay:"+ref2)
	if err != nil || !slices.Equal(out["queued"].([]string), []string{"sms"}) || out["sms_if_email_fails"] != nil {
		t.Fatalf("phone only: %v %v", out, err)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM platform_messages WHERE dedup_key = $1`, "pay:"+ref2+":sms").Scan(&sms); err != nil || sms != "pending" {
		t.Fatalf("phone only: %s %v", sms, err)
	}
}

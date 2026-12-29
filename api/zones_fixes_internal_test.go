package api

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A delivery area named for the places outside one fits only addresses
// known not to be in it, and only when no other area fits better; a city
// fits the addresses in its local governments (or its whole state, when
// the state goes by its name), below an area named exactly.
func TestZoneOutsideAndCities(t *testing.T) {
	for _, c := range []struct {
		zones []storefront.Zone
		addr  string
		want  string
	}{
		{zonesOf("Ikeja", "Lekki", "Outside Lagos"), "12 Herbert Macaulay Way, Yaba", ""},
		{zonesOf("Ikeja", "Lekki", "Outside Lagos"), "5 Allen Avenue, Ikeja", "Ikeja"},
		{zonesOf("Ikeja", "Lekki", "Outside Lagos"), "Plot 5, Wuse 2, Abuja", "Outside Lagos"},
		{zonesOf("Ikeja", "Outside Ikeja"), "5 Allen Avenue, Ikeja", "Ikeja"},
		{zonesOf("Ikeja", "Outside Ikeja"), "12 Herbert Macaulay Way, Yaba", "Outside Ikeja"},
		{zonesOf("Within Ikeja (₦1,500)", "Outside Ikeja (N3,000)"), "20 Allen Avenue, Ikeja", "Within Ikeja (₦1,500)"},
		{zonesOf("Mainland", "Rest of Lagos"), "Surulere", ""},
		{zonesOf("Abuja", "Outside Abuja"), "Kubwa, Abuja", "Abuja"},
		{zonesOf("Abuja", "Outside Abuja"), "Kubwa", "Abuja"},
		{zonesOf("Abuja", "Kubwa"), "Kubwa, Abuja", "Kubwa"},
		{zonesOf("Kano", "Zaria"), "Sabon Gari, Kano", "Kano"},
		{zonesOf("Enugu", "Nsukka"), "14 Zik Avenue, New Haven, Enugu", "Enugu"},
		{zonesOf("Ibadan", "Ogbomoso"), "Bodija, Ibadan", "Ibadan"},
		{zonesOf("Ibadan", "Ogbomoso"), "Ogbomosho", "Ogbomoso"},
		{zonesOf("Lekki", "Ajah"), "Plot 7, Block 3, Lekki Gardens Estate, Ajah", "Ajah"},
		{zonesOf("Trans Amadi", "GRA"), "10 Trans Amadi Road, Port Harcourt", "Trans Amadi"},
	} {
		if got := zoneFor(t, c.addr, c.zones); got != c.want {
			t.Errorf("%v %q: %q, want %q", c.zones, c.addr, got, c.want)
		}
	}
}

// A draft's address kept in lower case ("ikeja", after "deliver to") is
// read as an address: its area is found.
func TestZoneLowerCaseAddress(t *testing.T) {
	zones := zonesOf("Ikeja", "Lekki")
	tx := &zonesTx{zones: zones, kept: map[string]string{}}
	if z, ok, err := zoneForAddress(context.Background(), tx, uuid.New(), "ikeja", zones); err != nil || !ok || z.Name != "Ikeja" {
		t.Fatalf("lower case: %+v %v %v", z, ok, err)
	}
}

// The area staff chose stays when staff change the address, though it
// was learnt for the old address's place; the reader's follows it.
func TestZoneStaffChoiceKept(t *testing.T) {
	ctx := context.Background()
	tenant := uuid.New()
	zones := []storefront.Zone{{Name: "Mainland", FeeKobo: 200000}, {Name: "Lekki", FeeKobo: 300000}}
	tx := &zonesTx{zones: zones, kept: map[string]string{}}
	str := func(s string) *string { return &s }
	fee := func(k int64) *int64 { return &k }
	change := func(b draftBody, c draftChange) draftBody {
		t.Helper()
		from := b
		c.Op = "details"
		if err := applyDraftChange(&b, c, nil); err != nil {
			t.Fatal(err)
		}
		if err := draftZoneChange(ctx, tx, tenant, &b, from, c, "Ada"); err != nil {
			t.Fatal(err)
		}
		return b
	}
	b := draftBody{ZoneBy: zoneByReader}
	b.Address, b.Fulfilment = "12 Herbert Macaulay Way, Yaba", "delivery"
	b = change(b, draftChange{Zone: str("Mainland"), DeliveryKobo: fee(200000)})
	if b.Zone != "Mainland" || b.ZoneBy != zoneByStaff || tx.kept["zone yaba"] != "Mainland" {
		t.Fatalf("picked: %+v %v", b, tx.kept)
	}
	// The address edited, the fee sent as it was.
	b = change(b, draftChange{Address: str("14 Herbert Macaulay Way, Yaba, opposite the bank"), DeliveryKobo: fee(200000)})
	if b.Zone != "Mainland" || b.DeliveryKobo != 200000 {
		t.Errorf("staff's area changed: %q %d", b.Zone, b.DeliveryKobo)
	}
	b = change(b, draftChange{Address: str("12 Admiralty Way, Lekki Phase 1")})
	if b.Zone != "Mainland" || b.DeliveryKobo != 200000 {
		t.Errorf("staff's area changed: %q %d", b.Zone, b.DeliveryKobo)
	}
	// The reader's area follows the address, at its fee; the fee sent as
	// it was is not staff's.
	r := draftBody{ZoneBy: zoneByReader, Zone: "Lekki", DeliveryKobo: 300000}
	r.Address, r.Fulfilment = "12 Admiralty Way, Lekki Phase 1", "delivery"
	r = change(r, draftChange{Address: str("3 Fola Osibo Road, Yaba"), DeliveryKobo: fee(300000)})
	if r.Zone != "Mainland" || r.DeliveryKobo != 200000 || r.ZoneBy != zoneByReader {
		t.Errorf("the reader's area: %+v", r)
	}
	// No area for the new place: none, and no fee.
	r = change(r, draftChange{Address: str("Plot 5, Wuse 2, Abuja")})
	if r.Zone != "" || r.DeliveryKobo != 0 || !r.FeeAsk {
		t.Errorf("an area for no place: %q %d, asked %v", r.Zone, r.DeliveryKobo, r.FeeAsk)
	}
	if why := (draftRow{status: "open", body: r}).ready(); why == "" {
		t.Error("ready with no fee")
	}
	// 0, said by staff, is free; a new address in an area takes its fee.
	if x := change(r, draftChange{DeliveryKobo: fee(0)}); x.FeeAsk || x.DeliveryKobo != 0 {
		t.Errorf("free: %+v", x)
	}
	if x := change(r, draftChange{Address: str("12 Admiralty Way, Lekki Phase 1")}); x.FeeAsk || x.DeliveryKobo != 300000 {
		t.Errorf("back in an area: %+v", x)
	}
}

// An order's address is its words alone: a day, a time, how many of a
// thing and "please" after it are not the address's; a cue followed by
// no address, the street given after it; "Way" in capitals with a place.
func TestEngineOrderAddressFixes(t *testing.T) {
	for in, want := range map[string]string{
		"I need 2 bags of rice. Please deliver to me. 5 Allen Avenue, Ikeja": "5 Allen Avenue, Ikeja",
		"I need 2 crates. Deliver to my shop. 15 Admiralty Way, Lekki":       "15 Admiralty Way, Lekki",
		"2 bags of rice, deliver to Lekki phase 1 tomorrow":                  "Lekki phase 1",
		"2 bags of rice, deliver to Wuse 2 Abuja by 6pm":                     "Wuse 2 Abuja",
		"I need 2 bags of rice, I'm at Ikeja":                                "Ikeja",
		"I need 2 bags of rice, deliver to 100 Main Street Lekki please":     "100 Main Street Lekki",
		"I need 2 cartons of indomie for 15 Admiralty Way Lekki":             "15 Admiralty Way Lekki",
		"2 cartons of indomie, my house is at 15 Admiralty Way, Lekki":       "15 Admiralty Way, Lekki",
		"2 bags of rice, deliver to Lekki phase 1 on 12th December":          "Lekki phase 1",
		"I need 2 crates of eggs by the way":                                 "",
		"I need 2 bags of rice, deliver to 5 Allen Ave. Ikeja":               "5 Allen Ave. Ikeja",
		"I need 2 cartons of indomie delivered to 7 Awolowo Road Ikoyi":      "7 Awolowo Road Ikoyi",
	} {
		said, _, _ := engineOrder(in)
		if said.Address != want {
			t.Errorf("%q: address %q, want %q", in, said.Address, want)
		}
	}
}

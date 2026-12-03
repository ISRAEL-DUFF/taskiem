package api

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// zonesTx keeps a business's delivery areas and order_words in memory.
type zonesTx struct {
	pgx.Tx
	zones []storefront.Zone
	kept  map[string]string
}

func (z *zonesTx) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	z.kept[args[1].(string)] = args[2].(string)
	return pgconn.CommandTag{}, nil
}

type zonesRow struct {
	raw []byte
	v   string
	ok  bool
}

func (r zonesRow) Scan(dest ...any) error {
	if !r.ok {
		return pgx.ErrNoRows
	}
	switch d := dest[0].(type) {
	case *[]byte:
		*d = r.raw
	case *string:
		*d = r.v
	}
	return nil
}

func (z *zonesTx) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	if len(args) == 1 {
		raw, _ := json.Marshal(z.zones)
		return zonesRow{raw: raw, ok: true}
	}
	v, ok := z.kept[args[1].(string)]
	return zonesRow{v: v, ok: ok}
}

func zonesOf(names ...string) []storefront.Zone {
	var out []storefront.Zone
	for i, n := range names {
		out = append(out, storefront.Zone{Name: n, FeeKobo: int64(i+1) * 100000})
	}
	return out
}

func zoneFor(t *testing.T, addr string, zones []storefront.Zone) string {
	t.Helper()
	ad, ok := understanding.ReadAddress(addr)
	if !ok {
		t.Fatalf("%q: not read", addr)
	}
	z, _ := zoneByPlace(ad, zones)
	return z.Name
}

// The area staff gave a place before comes first, though two areas' names
// say it, or one says it wrongly.
func TestZoneLearntFirst(t *testing.T) {
	ctx := context.Background()
	tenant := uuid.New()
	zones := zonesOf("Ikeja", "Mainland (Ikeja)")
	tx := &zonesTx{zones: zones, kept: map[string]string{}}
	if _, ok, _ := zoneForAddress(ctx, tx, tenant, "20 Allen Avenue, Ikeja", zones); ok {
		t.Fatal("two areas say Ikeja: one picked")
	}
	if err := learnZone(ctx, tx, tenant, "20 Allen Avenue, Ikeja", "Mainland (Ikeja)", "Ada", zones); err != nil {
		t.Fatal(err)
	}
	if z, ok, _ := zoneForAddress(ctx, tx, tenant, "3 Opebi Road, Ikeja", zones); !ok || z.Name != "Mainland (Ikeja)" {
		t.Fatalf("learnt: %+v %v", z, ok)
	}
	// One area's name says it, staff gave another.
	zones = zonesOf("Lekki", "Island")
	tx.zones = zones
	if err := learnZone(ctx, tx, tenant, "12 Admiralty Way, Lekki", "Island", "Ada", zones); err != nil {
		t.Fatal(err)
	}
	if z, _, _ := zoneForAddress(ctx, tx, tenant, "4 Fola Osibo Road, Lekki", zones); z.Name != "Island" {
		t.Fatalf("learnt: %+v", z)
	}
	// Not learnt: an area that is not the business's, or a place misspelt.
	if err := learnZone(ctx, tx, tenant, "14 Herbert Macaulay Way, Yaba", "Mainland", "Ada", zones); err != nil || tx.kept["zone yaba"] != "" {
		t.Fatalf("learnt an area not the business's: %v %v", err, tx.kept)
	}
	if err := learnZone(ctx, tx, tenant, "Surelere, Lagos", "Island", "Ada", zones); err != nil || tx.kept["zone surulere"] != "" {
		t.Fatalf("learnt a misspelt place: %v %v", err, tx.kept)
	}
}

// A local government says a delivery area only when the area is named
// for it; a road's name only on the street, in the business's state; the
// place said in full before a shorter name; a fee in the name is no place.
func TestZoneNames(t *testing.T) {
	for _, c := range []struct {
		zones []storefront.Zone
		addr  string
		want  string
	}{
		{zonesOf("Ikoyi", "Yaba"), "Ajah", ""},
		{zonesOf("Ikoyi", "Yaba"), "Sangotedo, Lagos", ""},
		{zonesOf("Ikoyi", "Yaba"), "Lekki Gardens Estate", ""},
		{zonesOf("Lekki Phase 1", "Lekki Phase 2", "Ajah", "Ikoyi", "VI"), "Oniru", ""},
		{zonesOf("Eti Osa", "Ikeja"), "Oniru", "Eti Osa"},
		{zonesOf("Lekki / Ajah", "VI & Ikoyi", "Yaba, Surulere"), "12 Admiralty Way, Lekki Phase 1", "Lekki / Ajah"},
		{zonesOf("Airport Road", "Wuse", "Garki"), "Airport Road Benin", ""},
		{zonesOf("Airport Road", "Wuse", "Garki"), "12 Airport Road, Abuja", "Airport Road"},
		{zonesOf("Lagos", "Lagos Island"), "5 Marina, Lagos Island", "Lagos Island"},
		{zonesOf("Lagos", "Ogun"), "Ikeja", "Lagos"},
		{zonesOf("Within Ikeja (₦1,500)", "Outside Ikeja (N3,000)"), "20 Allen Avenue, Ikeja", "Within Ikeja (₦1,500)"},
		{zonesOf("Within Ikeja (₦1,500)", "Yaba (N2,500)"), "20 Allen Avenue, Ikeja", "Within Ikeja (₦1,500)"},
	} {
		if got := zoneFor(t, c.addr, c.zones); got != c.want {
			t.Errorf("%v %q: %q, want %q", c.zones, c.addr, got, c.want)
		}
	}
	for _, p := range zonePlaces("Within Ikeja (₦1,500)") {
		if slices.Contains([]string{"n1", "500", "1,500", "n1,500"}, p.written) {
			t.Errorf("a fee read as a place: %+v", p)
		}
	}
}

// A draft's address changed: the area the reader picked follows it; one
// staff chose stays. An area picked with the address in one save is
// learnt for the new address's place.
func TestDraftZoneChange(t *testing.T) {
	ctx := context.Background()
	tenant := uuid.New()
	zones := []storefront.Zone{{Name: "Lekki", FeeKobo: 300000}, {Name: "Yaba", FeeKobo: 150000}}
	tx := &zonesTx{zones: zones, kept: map[string]string{}}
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
	str := func(s string) *string { return &s }
	lekki := draftBody{Zone: "Lekki", DeliveryKobo: 300000}
	lekki.Address, lekki.Fulfilment = "12 Admiralty Way, Lekki Phase 1", "delivery"
	if b := change(lekki, draftChange{Address: str("14 Herbert Macaulay Way, Yaba")}); b.Zone != "Yaba" || b.DeliveryKobo != 150000 {
		t.Errorf("the reader's area kept: %q %d", b.Zone, b.DeliveryKobo)
	}
	if b := change(lekki, draftChange{Address: str("Plot 5, Wuse 2, Abuja")}); b.Zone != "" || b.DeliveryKobo != 0 {
		t.Errorf("an area for no place: %q %d", b.Zone, b.DeliveryKobo)
	}
	chosen := lekki
	chosen.Zone, chosen.DeliveryKobo = "Yaba", 150000
	if b := change(chosen, draftChange{Address: str("3 Fola Osibo Road, Lekki Phase 1")}); b.Zone != "Yaba" || b.DeliveryKobo != 150000 {
		t.Errorf("staff's area changed: %q %d", b.Zone, b.DeliveryKobo)
	}
	zones = zonesOf("Island", "Mainland")
	tx.zones = zones
	island := draftBody{Zone: "Island", DeliveryKobo: 100000}
	island.Address, island.Fulfilment = "5 Adeola Odeku Street, Victoria Island", "delivery"
	change(island, draftChange{Address: str("14 Herbert Macaulay Way, Yaba"), Zone: str("Mainland")})
	if tx.kept["zone yaba"] != "Mainland" || tx.kept["zone victoria island"] != "" {
		t.Errorf("learnt: %v", tx.kept)
	}
}

// An order's address is the address's words alone, and an order's words
// that end like a street's are none.
func TestEngineOrderAddressOnly(t *testing.T) {
	for in, want := range map[string]string{
		"I need 2 cartons of indomie delivered to 7 Awolowo Road Ikoyi": "7 Awolowo Road Ikoyi",
		"I need 2 crates of eggs by the way":                            "",
		"send me 2 cartons of indomie the usual way":                    "",
		"I need 20 square metres of tiles":                              "",
		"I need 2 bags of rice, deliver to 5 Allen Ave. Ikeja":          "5 Allen Ave. Ikeja",
	} {
		said, _, _ := engineOrder(in)
		if said.Address != want || want == "" && said.Fulfilment == "delivery" {
			t.Errorf("%q: address %q (%s), want %q", in, said.Address, said.Fulfilment, want)
		}
	}
}

// The delivery area of an address among 30, each area's name read once.
func BenchmarkZoneByPlace(b *testing.B) {
	var names []string
	for _, n := range []string{"Lekki Phase 1", "Lekki Phase 2", "Ajah", "Ikoyi", "VI", "Yaba", "Surulere", "Ikeja", "Maryland", "Gbagada",
		"Ogba", "Agege", "Ikorodu", "Festac", "Apapa", "Ojo", "Isolo", "Oshodi", "Mushin", "Ilupeju", "Magodo", "Ketu", "Ojota", "Egbeda",
		"Ikotun", "Idimu", "Iyana Ipaja", "Sangotedo", "Epe", "Badagry"} {
		names = append(names, n)
	}
	zones := zonesOf(names...)
	ad, _ := understanding.ReadAddress("12 Admiralty Way, Lekki Phase 1")
	for b.Loop() {
		zoneByPlace(ad, zones)
	}
}

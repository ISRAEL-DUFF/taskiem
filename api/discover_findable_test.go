package api_test

import (
	"context"
	"net/url"
	"slices"
	"testing"
)

// Staging as the founder found it (November 2026): businesses that only
// turned on being findable in Explore (no storefront, no Discover
// settings, no hours; some with no photo, category or area) were found
// in the business chat's Find a business, but Discover showed none of
// them. Under the founder's rule (00810) Discover lists every business
// findable in Explore or listed in Discover, unless it turned Discover
// off, with what it has; a workflows workspace never. The listings come
// from the sweep alone: no owner opens Settings › Discover.
func TestDiscoverListsFindableBusinesses(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)    // Mama's Kitchen: a published storefront, nothing else
	w.srv.SignupPerAddress = -1 // many businesses from one address
	type shop struct {
		name, email string
		profile     map[string]any
		logo        bool
	}
	shops := []shop{
		{"Adaeze Hair Studio", "adaeze@hair.test", map[string]any{"categories": []string{"beauty"}, "area": "Surulere"}, true},
		{"Bisi Fabrics", "bisi@fabrics.test", map[string]any{"categories": []string{"fashion"}}, false},
		{"Chika Phones", "chika@phones.test", map[string]any{"categories": []string{"phones"}, "area": "Ikeja"}, false},
		{"Dayo Cement Depot", "dayo@cement.test", nil, false},
		{"Emeka Grills", "emeka@grills.test", map[string]any{"categories": []string{"food"}}, true},
	}
	owners := map[string]*client{}
	for i, s := range shops {
		c := w.tenant(t, s.name, s.email)
		if s.profile != nil {
			c.must(200, "PUT", "/v1/business-profile", s.profile)
		}
		if s.logo {
			if st, out := c.rawPost(t, "/v1/business-profile/logo", "image/jpeg", photoN(t, i)); st != 200 {
				t.Fatalf("%s's logo: %d %v", s.name, st, out)
			}
		}
		c.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
		owners[s.name] = c
	}
	// Findable in Explore, but turned Discover off.
	off := w.tenant(t, "Funke Off Shop", "funke@off.test")
	off.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	off.must(200, "PUT", "/v1/settings/discover", map[string]any{"listed": false})
	// A workflows workspace, findable as far as its own setting goes.
	again := w.login(t, "bisi@fabrics.test", "correct horse battery")
	started := again.must(201, "POST", "/v1/me/start", map[string]any{"kind": "workflows", "name": "Gbenga Flows"})
	ws := &client{t: t, base: w.base, token: started["token"].(string)}
	ws.do("PUT", "/v1/link-settings", map[string]any{"findable": true})

	// As on the deploy: the index holds none of them yet; each is marked
	// for the sweep (by its findable switch, here; by 00810's backfill on
	// staging), and the sweep's minute runs.
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM discover_index`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO discover_dirty (tenant_id) SELECT tenant_id FROM link_settings WHERE findable
		UNION SELECT tenant_id FROM storefronts WHERE status = 'published' ON CONFLICT (tenant_id) DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	w.discoverTick(t)

	// A plain person, on the You tab.
	tolu, _ := w.personIn(t, "+2348031110061")
	want := []string{"Adaeze Hair Studio", "Bisi Fabrics", "Chika Phones", "Dayo Cement Depot", "Emeka Grills", "Mama's Kitchen"}
	if got := discoverNames(t, tolu, map[string]any{}); !sameNames(got, want...) {
		t.Fatalf("Discover before typing: %v, want %v", got, want)
	}
	for _, name := range want {
		if got := discoverNames(t, tolu, map[string]any{"q": name}); !slices.Contains(got, name) {
			t.Errorf("searching %q found %v", name, got)
		}
	}
	for _, q := range []string{"Funke", "Gbenga"} {
		if got := discoverNames(t, tolu, map[string]any{"q": q}); len(got) != 0 {
			t.Errorf("%q found %v: turned off, or a workspace", q, got)
		}
	}
	// Categories, for those that have one; "salon" finds Beauty.
	for cat, names := range map[string][]string{"beauty": {"Adaeze Hair Studio"}, "fashion": {"Bisi Fabrics"}, "food": {"Emeka Grills"},
		"phones": {"Chika Phones"}} {
		if got := discoverNames(t, tolu, map[string]any{"categories": []string{cat}}); !sameNames(got, names...) {
			t.Errorf("category %s: %v, want %v", cat, got, names)
		}
	}
	if got := discoverNames(t, tolu, map[string]any{"q": "salon"}); !sameNames(got, "Adaeze Hair Studio") {
		t.Errorf("salon: %v", got)
	}
	if got := discoverNames(t, tolu, map[string]any{"area": "ikeja"}); !sameNames(got, "Chika Phones") {
		t.Errorf("by area: %v", got)
	}

	// Each shows with what it has: no photo is an empty one (the initials),
	// no category no category line, no hours no open-now line.
	for _, r := range discoverResults(t, tolu, map[string]any{}) {
		switch r["name"] {
		case "Dayo Cement Depot":
			if r["category"] != "" || r["category_name"] != "" || r["area"] != "" || len(r["photo"].(map[string]any)) != 0 || r["line"] != "" || r["open_now"] != false {
				t.Errorf("a bare listing: %v", r)
			}
		case "Adaeze Hair Studio":
			if r["category_name"] != "Beauty and personal care" || r["area"] != "Surulere" || len(r["photo"].(map[string]any)) == 0 || r["line"] != "" {
				t.Errorf("a listing with a photo and no hours: %v", r)
			}
		}
	}
	dayo := discoverResults(t, tolu, map[string]any{"q": "Dayo"})[0]["business"].(string)
	if p := tolu.must(200, "GET", "/v1/discover/"+dayo, nil); p["photo"] != nil || p["line"] != "" || p["name"] != "Dayo Cement Depot" {
		t.Fatalf("a bare profile: %v", p)
	}
	// Chat from Discover opens the door to a findable business.
	if chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": dayo, "from": "discover"}); chat["name"] != "Dayo Cement Depot" {
		t.Fatalf("a chat from Discover: %v", chat)
	}

	// Their settings say they are shown, and suggest what to add.
	st := owners["Dayo Cement Depot"].must(200, "GET", "/v1/settings/discover", nil)
	if st["listed"] != true || st["default"] != true || st["chosen"] != nil || st["shown"] != true ||
		st["missing_line"] != "Add your category, your area, a photo and your hours so customers can see more." {
		t.Fatalf("a findable business's settings: %v", st)
	}
	if st := off.must(200, "GET", "/v1/settings/discover", nil); st["listed"] != false || st["default"] != true || st["chosen"] != false || st["shown"] != false {
		t.Fatalf("turned off: %v", st)
	}

	// The same businesses are found in Explore, as the founder found them.
	for _, name := range want[:5] {
		found := false
		for _, r := range w.owner.must(200, "GET", "/v1/explore?q="+url.QueryEscape(name), nil)["results"].([]any) {
			found = found || r.(map[string]any)["name"] == name
		}
		if !found {
			t.Errorf("Explore does not find %s", name)
		}
	}

	// No longer findable in Explore: out of Discover within the sweep's
	// minute; findable again, back.
	bisi := owners["Bisi Fabrics"]
	bisi.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": false})
	w.discoverTick(t)
	if got := discoverNames(t, tolu, map[string]any{"q": "Bisi"}); len(got) != 0 {
		t.Fatalf("not findable, still in Discover: %v", got)
	}
	bisi.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	w.discoverTick(t)
	if got := discoverNames(t, tolu, map[string]any{"q": "Bisi"}); !sameNames(got, "Bisi Fabrics") {
		t.Fatalf("findable again, not in Discover: %v", got)
	}
	// None of them was told by the one-off notice (no storefront).
	var told int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE kind = 'discover_listed' AND tenant_id <> $1`, w.biz).Scan(&told); err != nil || told != 0 {
		t.Fatalf("findable businesses told: %d %v", told, err)
	}
}

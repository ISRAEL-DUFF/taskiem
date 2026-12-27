package api

import (
	"strings"
	"testing"
)

// What someone types to find a business, as each thing it can be.
func TestParseOpsFind(t *testing.T) {
	for q, want := range map[string]string{
		"ada-foods":               "slug ada-foods",
		"ada-foods.pages.example": "host ada-foods.pages.example slug ada-foods",
		"https://Ada-Foods.pages.example/food/jollof?x=1": "host ada-foods.pages.example slug ada-foods",
		"adafoods.com.ng/menu":                            "host adafoods.com.ng",
		"https://www.adafoods.com:443":                    "host adafoods.com",
		"chidi.okafor@mail.example":                       "",
		"Ada Foods":                                       "",
		"":                                                "",
		"0803 000 1001":                                   "phone 2348030001001",
		"(0803) 000-1001":                                 "phone 2348030001001",
		"234 803 000 1001":                                "phone 2348030001001",
		"\u202a+234 803 000 1001\u202c":                   "phone 2348030001001",
		"wa.me/2348030001001":                             "host wa.me phone 2348030001001",
		"801 234 5678":                                    "phone 2348012345678 account 8012345678",
		"0123 456 789":                                    "account 0123456789",
		"3 Brothers":                                      "",
	} {
		f := parseOpsFind(q, []string{"pages.example"})
		var got []string
		if len(f.hosts) > 0 {
			got = append(got, "host "+f.hosts[0])
		}
		for _, s := range f.slugs {
			got = append(got, "slug "+s)
		}
		if f.phone != "" {
			got = append(got, "phone "+f.phone)
		}
		if f.account != "" {
			got = append(got, "account "+f.account)
		}
		if g := strings.Join(got, " "); g != want {
			t.Errorf("%q is %q, want %q", q, g, want)
		}
	}
}

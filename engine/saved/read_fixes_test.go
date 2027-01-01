package saved

import (
	"reflect"
	"testing"
)

// A phone written with 234 and no plus is kept with the place; a plot in
// a cadastral zone, with no street's word, is a place.
func TestReadPlaceFixes(t *testing.T) {
	for _, c := range []struct {
		in   string
		want Reading
	}{
		{"12 Allen Avenue, Ikeja, 2348031234567", Reading{Kind: KindPlace,
			Details: map[string]string{"line": "12 Allen Avenue", "area": "Ikeja", "phone": "+2348031234567"}}},
		{"Plot 1234 Cadastral Zone B06, Mabushi, Abuja", Reading{Kind: KindPlace,
			Details: map[string]string{"line": "Plot 1234 Cadastral Zone B06", "area": "Mabushi"}}},
		{"call 2348031234567", Reading{Kind: KindPerson, Details: map[string]string{"phone": "+2348031234567", "note": "call"}}},
	} {
		if got := Read(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Read(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
}

// An electricity or TV company with its number is an account with them;
// anything longer, a phone or a bank's account is not.
func TestReadProvider(t *testing.T) {
	for text, want := range map[string][3]string{
		"Ikeja Electric 45012345678":              {"electricity", "Ikeja Electric", "45012345678"},
		"IKEDC prepaid meter 4501 2345 678":       {"electricity", "Ikeja Electric", "45012345678"},
		"DStv smartcard number is 7012345678":     {"tv", "DStv", "7012345678"},
		"45012345678 Eko Electricity, Yaba stall": {"electricity", "Eko Electricity", "45012345678"},
	} {
		r := Read(text)
		if r.Kind != KindProviderAccount || [3]string{r.Details["type"], r.Details["provider"], r.Details["number"]} != want {
			t.Errorf("%q: %v", text, r)
		}
		if _, err := Clean(r.Kind, detailsAny(r.Details)); err != nil {
			t.Errorf("%q: not kept: %v", text, err)
		}
	}
	for _, text := range []string{
		"Ikeja Electric 08031234567",
		"Ikeja Electric 0123456789 GTBank",
		"DStv and GOtv 7012345678",
		"Tell Ikeja Electric that 45012345678 was not credited since Monday morning please",
		"12 Ikeja Electric Road, Ikeja",
	} {
		if r := Read(text); r.Kind == KindProviderAccount {
			t.Errorf("%q: read as an account with a provider: %v", text, r)
		}
	}
}

func detailsAny(d map[string]string) map[string]any {
	out := map[string]any{}
	for k, v := range d {
		out[k] = v
	}
	return out
}

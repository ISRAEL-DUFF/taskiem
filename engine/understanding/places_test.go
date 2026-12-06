package understanding

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The address corpus (evals/understanding/places): each address's street,
// area, state and landmark, read right; below the bar, it fails, and so
// does any area read that is not wanted.
func TestAddressCorpus(t *testing.T) {
	f, err := os.Open("../../evals/understanding/places/addresses.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	right, there, wrong, n := 0, 0, 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		var c struct {
			ID   string            `json:"id"`
			Text string            `json:"text"`
			Want map[string]string `json:"want"`
		}
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			t.Fatal(err)
		}
		n++
		ad, _ := ReadAddress(c.Text)
		got := map[string]string{"street": ad.Street, "area": ad.Area, "state": ad.State, "landmark": ad.Landmark}
		for k, v := range c.Want {
			there++
			if got[k] == v {
				right++
			} else {
				t.Logf("%s %q: %s = %q, want %q", c.ID, c.Text, k, got[k], v)
			}
		}
		for _, k := range []string{"area", "state"} {
			if got[k] != "" && c.Want[k] != "" && got[k] != c.Want[k] {
				wrong++
			}
			if got[k] != "" && c.Want[k] == "" {
				wrong++
				t.Errorf("%s %q: %s read as %q, not wanted", c.ID, c.Text, k, got[k])
			}
		}
	}
	rate := float64(right) / float64(max(there, 1))
	t.Logf("%d addresses: %d of %d parts right (%.1f%%), %d areas or states wrong", n, right, there, 100*rate, wrong)
	if rate < 0.95 || wrong > 0 {
		t.Errorf("below the bar: %.1f%% (95%%), %d wrong", 100*rate, wrong)
	}
}

// Phones as people write them in messages, every Nigerian network; one
// written with 234 and no plus is a phone, never an account.
func TestPhonesInMessages(t *testing.T) {
	for in, want := range map[string]string{
		"call 08031234567": "+2348031234567", "0803 123 4567": "+2348031234567", "+234 803 123 4567": "+2348031234567",
		"234-803-123-4567": "+2348031234567", "(0803) 1234567": "+2348031234567", "07012345678": "+2347012345678",
		"09012345678": "+2349012345678", "my number na 0805 678 9012": "+2348056789012",
	} {
		a := Read(in, Options{})
		p, ok := a.Best(KindPhone)
		if !ok || p.Value != want || len(a.All(KindAccount)) > 0 {
			t.Errorf("%q: phone %q, accounts %v", in, p.Value, a.All(KindAccount))
		}
	}
}

// The address in a message: after a word that says one, the address's
// words alone; with none, a street with a place the list holds; never an
// order's words that end like a street's ("by the way", "20 square
// metres").
func TestAddressIn(t *testing.T) {
	for in, want := range map[string]string{
		"I need 2 cartons delivered to 7 Awolowo Road Ikoyi":       "7 Awolowo Road Ikoyi",
		"deliver to No. 5 Adeniyi Jones Avenue, Ikeja":             "No. 5 Adeniyi Jones Avenue, Ikeja",
		"deliver to 5 Allen Ave. Ikeja":                            "5 Allen Ave. Ikeja",
		"My address is 12 Bode Thomas St. Surulere":                "12 Bode Thomas St. Surulere",
		"deliver am for 3 Ogui Road, Enugu. Thanks":                "3 Ogui Road, Enugu",
		"2 jolof, deliver to 12 Herbert Macaulay, Yaba. Thanks":    "12 Herbert Macaulay, Yaba",
		"I need 2 bags of rice 15 Bompai Road, Kano":               "15 Bompai Road, Kano",
		"I need 2 crates of eggs by the way":                       "",
		"send me 2 cartons of indomie the usual way":               "",
		"I need 20 square metres of tiles":                         "",
		"I need 3 bags of cement for the road":                     "",
		"I need 2 cartons of milk, 5 packs of sugar for the close": "",
	} {
		ad, ok := Read(in, Options{}).AddressIn()
		if ad.Text != want || ok != (want != "") {
			t.Errorf("%q: %q %v, want %q", in, ad.Text, ok, want)
		}
	}
	ad, _ := Read("My address is 12 Bode Thomas St. Surulere", Options{}).AddressIn()
	if ad.Street != "12 Bode Thomas St" || ad.Area != "Surulere" || ad.State != "" {
		t.Errorf("read: %+v", ad)
	}
	// After "deliver to", places' names in lower case are read.
	if ad, _ := Read("pls deliver to ikeja", Options{}).AddressIn(); ad.Area != "Ikeja" {
		t.Errorf("lower case: %+v", ad)
	}
}

// What is not an address, and what a place written one way says.
func TestReadAddressParts(t *testing.T) {
	if ad, ok := ReadAddress("deliver it before Friday"); ok {
		t.Errorf("a time read as an address: %+v", ad)
	}
	if ad, ok := ReadAddress("i go kano tomorrow"); ok || ad.Area != "" {
		t.Errorf("a word in lower case read as a place: %+v", ad)
	}
	if ad, _ := ReadAddress("Future Plaza, Lekki"); ad.AreaText != "" || ad.Area != "Lekki" {
		t.Errorf("area as written kept: %+v", ad)
	}
	if ad, _ := ReadAddress("Surelere, Lagos"); ad.AreaText != "Surelere" || ad.Area != "Surulere" {
		t.Errorf("misspelt: %+v", ad)
	}
	for _, in := range []string{"ankara", "shinkafa", "contain", "bursary", "challenges", "Future Plaza", "Machine Village"} {
		if ad, _ := ReadAddress(in); ad.Area != "" {
			t.Errorf("%q read as %+v", in, ad)
		}
	}
	if ad, _ := ReadAddress("Kubwa"); ad.LGA != "Bwari" {
		t.Errorf("Kubwa: %+v", ad)
	}
}

// An address is read in well under a millisecond.
func BenchmarkReadAddress(b *testing.B) {
	for b.Loop() {
		ReadAddress("No 5 Adeniyi Jones Avenue, Ikeja, opposite Mr Biggs")
		ReadAddress("Plot 1012 Lugbe, Airport Road")
	}
}

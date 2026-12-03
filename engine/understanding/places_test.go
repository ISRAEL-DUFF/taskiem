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
	defer f.Close()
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

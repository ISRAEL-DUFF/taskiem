package connector

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// otherMoney are amounts of actions that take another currency's smallest
// unit, by connector, action and field.
var otherMoney = map[string]bool{
	"africastalking.send_airtime.recipients.amount": true, // any currency
	"breet.withdraw_crypto.amount_usd":              true, // US cents
	"mpesa.stk_push.amount":                         true, // Kenyan cents
	"mpesa.b2c_payment.amount":                      true,
	"mpesa.reversal.amount":                         true,
	"mtnmomo.request_to_pay.amount":                 true, // the country's own
	"mtnmomo.transfer.amount":                       true,
	"link.list_bills.due_within_days":               true, // days, not money
}

var moneyName = regexp.MustCompile(`(^|_)(amount|price|cost|fee|vat|total|balance|principal|due|unit)(_|$)`)

// A step's settings type naira for every amount a service takes in kobo:
// the web knows one by its name (_kobo) or by "kobo" in its description
// (web/src/lib/kobo.ts). So a whole-number amount says kobo, or is listed
// above as another currency's.
func TestAmountsSayKobo(t *testing.T) {
	files, _ := filepath.Glob("../../connectors/*/manifest.yaml")
	seen := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m, probs := Parse(src)
		if len(probs) > 0 {
			continue // TestShippedManifestsAreValid says why
		}
		var walk func(at string, schema any)
		walk = func(at string, schema any) {
			s, _ := schema.(map[string]any)
			if items, ok := s["items"]; ok {
				walk(at, items)
			}
			props, _ := s["properties"].(map[string]any)
			for name, p := range props {
				ps, _ := p.(map[string]any)
				field := at + "." + name
				if ty := fmt.Sprint(ps["type"]); (ty == "integer" || ty == "number") && moneyName.MatchString(name) {
					seen++
					said := strings.HasSuffix(name, "_kobo") || strings.Contains(strings.ToLower(fmt.Sprint(ps["description"])), "kobo")
					if said == otherMoney[field] {
						t.Errorf("%s: an amount says kobo in its name or description, or is another currency's (otherMoney)", field)
					}
				}
				walk(field, ps)
			}
		}
		for name, a := range m.Actions {
			var in map[string]any
			_ = json.Unmarshal(a.Input, &in)
			walk(m.ID+"."+name, in)
		}
	}
	if seen < 40 {
		t.Fatalf("only %d amounts found", seen)
	}
}

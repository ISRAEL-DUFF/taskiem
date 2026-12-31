package pii

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHideSecrets(t *testing.T) {
	for in, want := range map[string]string{
		"Pay into 0123456789 GTBank":                      "Pay into [account ending 6789] GTBank",
		"Call me on 08031234567 or +234 803 123 4567":     "Call me on 08031234567 or +234 803 123 4567",
		"my cousin in London +447911123456":               "my cousin in London +447911123456",
		"My BVN 22345678901":                              "My BVN [BVN or NIN]",
		"card 4111 1111 1111 1111":                        "card [card number]",
		"The code is 482 913, don't share":                "The code is [hidden], don't share",
		"482913 is your Taskiem code":                     "[hidden] is your Taskiem code",
		"my PIN 1234":                                     "my PIN [hidden]",
		"password: Lagos123!":                             "password: [hidden]",
		"the password is Lagos123":                        "the password is [hidden]",
		"2 bags of rice, ₦45,000, at 14 Allen Avenue":     "2 bags of rice, ₦45,000, at 14 Allen Avenue",
		"key madeup-key-1a2b3c4d5e6f7g8h9i now":           "key [hidden] now",
		"run 1f0a3b52-7f4f-4a3e-9a5c-0123456789ab failed": "run 1f0a3b52-7f4f-4a3e-9a5c-0123456789ab failed",
	} {
		if got := HideSecrets(in); got != want {
			t.Errorf("HideSecrets(%q) = %q, want %q", in, got, want)
		}
	}
	var v any
	if err := json.Unmarshal([]byte(`{"name":"Musa","phone":"08031234567","total_kobo":4500000000,"pin":1234,"has_pin":true,
		"account_number":"0123456789","payer":{"accountNumber":123456789},"api_key":"abc","pinned":"yes",
		"who":{"$pii":"phone","ct":"x"},"notes":["send to 0123456789"]}`), &v); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(HideSecretsIn(v))
	got := string(raw)
	for _, want := range []string{`"name":"Musa"`, `"phone":"08031234567"`, `"total_kobo":4500000000`, `"pin":"[hidden]"`, `"has_pin":true`, `"api_key":"[hidden]"`, `"pinned":"yes"`, `"who":"[phone, hidden]"`, `[account ending 6789]`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
	if strings.Contains(got, "0123456789") || strings.Contains(got, "123456789}") {
		t.Errorf("an account number shows: %s", got)
	}
}

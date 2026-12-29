package api

import "testing"

// Why the bank gave no number is said in words, never by its code.
func TestAccountProblemWords(t *testing.T) {
	for in, want := range map[string]string{
		"": "",
		"iswallet needs the director's BVN before it can issue account numbers (KYC_REQUIRED: bvn is required, request req_1)": "iswallet needs the director's BVN before it can issue account numbers.",
		"KYC_REQUIRED": "The bank has not given your account number yet.",
		"iswallet 422 PROVIDER_REJECTED: name not allowed, request req_1": "The bank has not given your account number yet. It said: name not allowed.",
	} {
		if got := accountProblemWords(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

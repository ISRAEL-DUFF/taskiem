package api

import (
	"strings"
	"testing"
)

// The name offered for Save as is the holder's first name, titles left
// out; taken, the first name and the surname's initial, then a number.
func TestAccountSaveName(t *testing.T) {
	none := func(string) bool { return false }
	for _, c := range []struct {
		holder string
		taken  []string
		want   string
	}{
		{"FRANCIS OBI", nil, "francis"},
		{"Mr. Francis Obi", nil, "francis"},
		{"CHIEF BAYO RICE MILLS", nil, "bayo"},
		{"FRANCIS OBI", []string{"francis"}, "francis-o"},
		{"FRANCIS OBI", []string{"francis", "francis-o"}, "francis2"},
		{"FRANCIS", []string{"francis"}, "francis2"},
		{"", nil, "payee"},
		{"A", nil, "payee"},
		{"ÀDÉ OKE", nil, "ade"},
		{"Ọlá Ìfẹ́", []string{"ola"}, "ola-i"},
	} {
		taken := none
		if c.taken != nil {
			taken = func(n string) bool {
				for _, x := range c.taken {
					if x == n {
						return true
					}
				}
				return false
			}
		}
		if got := accountSaveName(c.holder, taken); got != c.want {
			t.Errorf("%q %v: %q, want %q", c.holder, c.taken, got, c.want)
		}
	}
}

// The chat gives an account card without what it keeps: the bank's code
// and the sealed number.
func TestAccountCardShown(t *testing.T) {
	kept := `{"name":"FRANCIS OBI","bank":"GTBank","account":"••6789","save_as":"francis","state":"read","bank_name":"Guaranty Trust Bank","bank_code":"058","code_from":"paystack:main","sealed":{"k":"x"}}`
	got := accountCardShown("account_read", kept)
	if got != `{"name":"FRANCIS OBI","bank":"GTBank","account":"••6789","save_as":"francis","state":"read"}` {
		t.Fatalf("shown: %s", got)
	}
	if accountCardShown("text", kept) != kept || accountCardShown("account_read", "not json") != "not json" {
		t.Fatal("other text changed")
	}
	if strings.Contains(accountCardShown("account_read", kept), "sealed") {
		t.Fatal("sealed shown")
	}
}

package bizapps_test

import (
	"encoding/json"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/bizapps/bizappstest"
)

// Words that ask for a secret are refused wherever they are; a warning lets
// through only what it warns of.
func TestAsksForSecrets(t *testing.T) {
	d := parse(t, bizappstest.New(t).Document())
	for words, asks := range map[string]bool{
		"Never share your PIN":                                       false,
		"We will never ask you to share your PIN":                    false,
		"Do not send your password, PIN or BVN to anyone":            false,
		"Don’t give anyone your PIN or tell them your password":      false,
		"Nobody from Gorro should ask you to confirm your BVN":       false,
		"You do not need to enter your card details":                 false,
		"Your PIN was changed":                                       false,
		"Enter your BVN":                                             true,
		"Do not close this page, enter your BVN to keep your money":  true,
		"Do not close this page and enter your PIN":                  true,
		"Never share your PIN, but send your password to us":         true,
		"Nobody is at risk: reply with the one-time code we sent":    true,
		"Do not worry. Please confirm your card number":              true,
		"Never miss a payment again: type your PIN in the box below": true,
	} {
		text, _ := json.Marshal(words)
		_, err := bizapps.ReadReply([]byte(`{"answer":{"type":"text","text":`+string(text)+`}}`), d, nil)
		if (err != nil) != asks {
			t.Errorf("%q: %v", words, err)
		}
	}
	for pair, asks := range map[string]bool{
		`{"label":"Next","value":"Send your PIN to 0803"}`: true,
		`{"label":"Enter your BVN","value":"here"}`:        true,
		`{"label":"Card number","value":"•••• 1234"}`:      false,
		`{"label":"PIN","value":"Set"}`:                    false,
	} {
		if _, err := bizapps.ReadReply([]byte(`{"answer":{"type":"card","title":"x","pairs":[`+pair+`]}}`), d, nil); (err != nil) != asks {
			t.Errorf("%s: %v", pair, err)
		}
	}
}

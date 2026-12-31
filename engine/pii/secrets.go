package pii

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// HideSecrets hides what nobody outside a business is ever shown, even with
// its owner's yes (decision 0084): account and card numbers, BVN and NIN,
// passwords, PINs, codes and keys. Names, phones, emails and addresses stay:
// they are what a look inside is for. It leans to hiding: an order's number
// written beside the word "code" goes too.
func HideSecrets(s string) string {
	s = textDigit.ReplaceAllStringFunc(s, func(m string) string {
		d := digitsOf(m)
		switch {
		case isPhone(d):
			return m
		case len(d) == 10:
			return "[account ending " + d[6:] + "]"
		case len(d) == 11:
			return "[BVN or NIN]"
		case len(d) >= 13 && isCard(d):
			return "[card number]"
		}
		return m
	})
	s = secretToken.ReplaceAllStringFunc(s, func(m string) string {
		if uuidLike.MatchString(m) || !strings.ContainsAny(m, "0123456789") || strings.ToUpper(m) == strings.ToLower(m) {
			return m
		}
		return "[hidden]"
	})
	s = passwordSaid.ReplaceAllString(s, "$1 [hidden]")
	s = codeAfter.ReplaceAllString(s, "$1[hidden]")
	return codeBefore.ReplaceAllString(s, "[hidden]$1")
}

const codeWords = `(?:pin|otp|passcode|code|cvv|cvc|token)`

var (
	secretToken = regexp.MustCompile(`[A-Za-z0-9_-]{24,}`)
	uuidLike    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	// "password is Lagos123", "my pw: x", "password Lagos123".
	passwordSaid = regexp.MustCompile(`(?i)\b((?:password|pass word|pwd|passwd|secret key|api key)\b(?:\s*(?:is|na|=|:|-))*)\s*[^\s\[]\S*`)
	codeAfter    = regexp.MustCompile(`(?i)(\b` + codeWords + `\b[^\n\d]{0,20})\d(?:[ -]?\d){2,7}\b`)
	codeBefore   = regexp.MustCompile(`(?i)\b\d(?:[ -]?\d){2,7}(\b[^\n\d]{0,20}\b` + codeWords + `\b)`)
	// secretNames are the names of fields that hold one.
	secretNames = []string{"password", "passwd", "pwd", "passcode", "pin", "otp", "cvv", "cvc", "secret", "token", "authorization", "cookie", "apikey", "signature", "bvn", "nin"}
)

// HideSecretsIn is HideSecrets through a value read from JSON: what a
// field's name says is a secret goes whatever it is, and what is kept sealed
// stays so, saying what kind of thing it is.
func HideSecretsIn(v any) any { return hideIn(v, "", nil) }

func hideIn(v any, key string, siblings map[string]any) any {
	toks := keyTokens(key)
	if v != nil && (slices.ContainsFunc(toks, func(t string) bool { return slices.Contains(secretNames, t) }) ||
		slices.Contains(toks, "key") && slices.ContainsFunc(toks, func(t string) bool { return t == "api" || t == "private" || t == "access" })) {
		if _, flag := v.(bool); !flag {
			return "[hidden]"
		}
	}
	switch t := v.(type) {
	case map[string]any:
		if IsEnvelope(t) {
			return fmt.Sprintf("[%s, hidden]", strings.ReplaceAll(fmt.Sprint(t["$pii"]), "_", " "))
		}
		out := make(map[string]any, len(t))
		for k, x := range t {
			out[k] = hideIn(x, k, t)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = hideIn(x, key, siblings)
		}
		return out
	case string:
		if cat, ok := Classify(key, t, siblings); ok && (cat == "account_number" || cat == "card" || cat == "bvn" || cat == "nin") {
			return "[" + strings.ReplaceAll(cat, "_", " ") + ", hidden]"
		}
		return HideSecrets(t)
	case int64, int, float64:
		if cat, ok := Classify(key, t, siblings); ok && cat != "phone" {
			return "[" + strings.ReplaceAll(cat, "_", " ") + ", hidden]"
		}
	}
	return v
}

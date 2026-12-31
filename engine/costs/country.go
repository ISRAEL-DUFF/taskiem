package costs

import "strings"

// twoDigits are the calling codes of two digits; +1 and +7 have one, and
// every other has three (ITU-T E.164).
var twoDigits = map[string]bool{}

func init() {
	for _, c := range strings.Fields("20 27 30 31 32 33 34 36 39 40 41 43 44 45 46 47 48 49 51 52 53 54 55 56 57 58 60 61 62 63 64 65 66 81 82 84 86 90 91 92 93 94 95 98") {
		twoDigits[c] = true
	}
}

// CallingCode is the country of an E.164 number, by its calling code
// ("234"), or "" when it is not a number.
func CallingCode(number string) string {
	n := strings.TrimPrefix(number, "+")
	if len(n) < 7 || strings.Trim(n, "0123456789") != "" || n[0] == '0' {
		return ""
	}
	switch {
	case n[0] == '1' || n[0] == '7':
		return n[:1]
	case twoDigits[n[:2]]:
		return n[:2]
	}
	return n[:3]
}

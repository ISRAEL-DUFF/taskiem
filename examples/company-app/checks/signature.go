package checks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// FromTaskiem reports whether a request came from Taskiem: header is
// Taskiem-Signature, body the exact bytes that came.
func FromTaskiem(header string, body []byte, key string, now time.Time) bool {
	var t string
	var given []string
	for _, p := range strings.Split(header, ",") {
		switch k, v, _ := strings.Cut(strings.TrimSpace(p), "="); k {
		case "t":
			t = v
		case "v1":
			given = append(given, v)
		}
	}
	at, err := strconv.ParseInt(t, 10, 64)
	if err != nil || now.Sub(time.Unix(at, 0)).Abs() > 5*time.Minute {
		return false
	}
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(t + "."))
	mac.Write(body)
	for _, v := range given {
		if got, err := hex.DecodeString(v); err == nil && hmac.Equal(got, mac.Sum(nil)) {
			return true
		}
	}
	return false
}

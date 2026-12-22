package api_test

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"
)

// Behind a trusted proxy the client's address is the last hop of
// X-Forwarded-For, over every line of the header: a proxy that adds its
// own line after the client's (rather than appending to it) still names
// the address, and a line the client sent first does not pick the key
// its limits are counted under.
func TestClientAddressIsTheLastForwardedHopOverEveryHeaderLine(t *testing.T) {
	w := newWorld(t)
	w.srv.LoginBurst = 3
	w.srv.TrustProxy = true
	taken := 0
	for i := range 12 {
		body := fmt.Sprintf(`{"email":"nobody%d@acme.test","password":"wrong password!!"}`, i)
		req, _ := http.NewRequest("POST", w.base+"/v1/auth/login", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Add("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", i+1)) // the client's own line
		req.Header.Add("X-Forwarded-For", "203.0.113.7")                     // the proxy's line: the address it saw
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusTooManyRequests {
			taken++
		}
	}
	if taken > 3 {
		t.Errorf("one address took %d sign-in tries where its limit is 3, by sending a header line of its own first", taken)
	}
}

package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

// Nothing is left out of a copy without a word: what pages is read to its
// end, and what gives only its latest is said to.
func TestACopyIsWholeOrSaysSo(t *testing.T) {
	payments := 250
	full := map[string]struct {
		key string
		n   int
	}{"/v1/me/storefront-orders": {"orders", 200}, "/v1/me/chats": {"chats", 200}, "/v1/me/support": {"cases", 50}, "/v1/me/people/blocked": {"people", 500},
		"/v1/me/standing": {"actions", 50}, "/v1/me/groups/invites": {"invites", 200}}
	copied := func(less int) (string, int) {
		t.Helper()
		var out bytes.Buffer
		c := &dataCopier{ctx: t.Context(), to: http.NewResponseController(httptest.NewRecorder()), zip: zip.NewWriter(&out),
			signingIn: func() (map[string]any, error) { return nil, nil }}
		c.ask = func(path string) (int, http.Header, []byte) {
			u, _ := url.Parse(path)
			answer := map[string]any{}
			switch f, ok := full[u.Path]; {
			case ok && u.Query().Get("archived") == "":
				n := f.n
				if v := u.Query().Get("limit"); u.Path == "/v1/me/storefront-orders" && v != "200" {
					n = 50
				}
				list := make([]map[string]any, n-less)
				for i := range list {
					list[i] = map[string]any{"at": "2026-01-01T00:00:00Z"}
				}
				answer[f.key] = list
			case u.Path == "/v1/me/wallet":
				answer["wallet"] = map[string]any{"id": 1}
			case u.Path == "/v1/me/payments":
				from, _ := strconv.Atoi(u.Query().Get("offset"))
				list := []int{}
				for i := from; i < min(from+100, payments); i++ {
					list = append(list, i)
				}
				if answer["payments"] = list; from+100 < payments {
					answer["next_offset"] = from + 100
				}
			}
			raw, _ := json.Marshal(answer)
			return http.StatusOK, http.Header{}, raw
		}
		c.all()
		if err := c.zip.Close(); err != nil || c.err != nil {
			t.Fatal(err, c.err)
		}
		z, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
		if err != nil {
			t.Fatal(err)
		}
		read := func(name string) []byte {
			f, err := z.Open(name)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(f)
			return b
		}
		var wallet struct {
			Payments []int `json:"payments"`
		}
		if err := json.Unmarshal(read("data/wallet.json"), &wallet); err != nil {
			t.Fatal(err)
		}
		return string(read("README.txt")), len(wallet.Payments)
	}
	said, n := copied(0)
	if n != payments {
		t.Errorf("%d payments of %d", n, payments)
	}
	for _, f := range full {
		if !strings.Contains(said, fmt.Sprintf("(the latest %d)", f.n)) {
			t.Errorf("the README does not say %s has more: %s", f.key, said)
		}
	}
	if strings.Count(said, "(the latest ") != len(full) || strings.Contains(said, "could not be read") {
		t.Errorf("the README: %s", said)
	}
	if said, _ = copied(1); strings.Contains(said, "the latest") {
		t.Errorf("all of it is there, and the README says: %s", said)
	}
}

package api_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/gitprovider/gitfake"
)

// readCounter says whether a request's body was read.
type readCounter struct {
	r    io.Reader
	read int
}

func (c *readCounter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += n
	return n, err
}

// Pushes that do not verify are counted against their address: past the
// limit they are refused before the body is read, while the Git host's
// own pushes, from elsewhere, are still taken. A body over the size limit
// is refused outright.
func TestGitHookPacesWhatDoesNotVerify(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	gh := gitfake.GitHub(t, "acme/flows", "ghtok")
	head := gh.Repo.Commit("main", map[string]string{"flows/double.wd.json": flowDoc("wf_double", "Double", "=trigger.body.n * 2")})
	conn := owner.must(200, "PUT", "/v1/git/prod", map[string]any{"provider": "github", "api_url": gh.URL, "repo": "acme/flows", "branch": "main",
		"mode": "git_led", "auth": map[string]any{"type": "token", "token": "ghtok"}})
	secret, hook := conn["webhook_secret"].(string), strings.TrimPrefix(conn["webhook_url"].(string), "/git-hooks")
	hooks := w.srv.GitHooks()
	post := func(addr string, hdr http.Header, body io.Reader, length int64) int {
		r := httptest.NewRequest(http.MethodPost, hook, body)
		r.RemoteAddr = addr + ":5000"
		r.ContentLength = length
		for k, v := range hdr {
			r.Header[k] = v
		}
		rec := httptest.NewRecorder()
		hooks.ServeHTTP(rec, r)
		return rec.Code
	}
	const stranger, host = "203.0.113.9", "198.51.100.7"
	forgedH, forgedB := gitfake.GitHubPush("main", head, "forged")
	codes := map[int]int{}
	for range 60 {
		codes[post(stranger, forgedH, bytes.NewReader(forgedB), int64(len(forgedB)))]++
	}
	if codes[401] == 0 || codes[429] == 0 || codes[401]+codes[429] != 60 {
		t.Fatalf("forged pushes from one address: %v; want refused, then paced", codes)
	}
	body := &readCounter{r: bytes.NewReader(forgedB)}
	if c := post(stranger, forgedH, body, int64(len(forgedB))); c != http.StatusTooManyRequests || body.read != 0 {
		t.Fatalf("a paced push: %d, %d bytes of its body read", c, body.read)
	}
	// The Git host's own push, from its own address.
	h, b := gitfake.GitHubPush("main", head, secret)
	if c := post(host, h, bytes.NewReader(b), int64(len(b))); c != http.StatusAccepted {
		t.Fatalf("a signed push after forged ones: %d", c)
	}
	// Too large: refused by its declared size, unread; and when it lies
	// about its size, once it runs past the limit.
	big := &readCounter{r: bytes.NewReader(make([]byte, 6<<20))}
	if c := post(host, h, big, 6<<20); c != http.StatusRequestEntityTooLarge || big.read != 0 {
		t.Fatalf("a body declared over the limit: %d, %d bytes read", c, big.read)
	}
	if c := post(host, h, bytes.NewReader(make([]byte, 6<<20)), -1); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("a body that runs over the limit: %d", c)
	}
}

// Pushes that do not verify are counted against the business they name
// too. That count used up, a push is still read and verified: only what
// does not verify is refused, so strangers at many addresses, each within
// its own allowance, do not keep the Git host's own signed push out.
func TestGitHookStillTakesASignedPushWhenTheBusinessCountIsSpent(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	gh := gitfake.GitHub(t, "acme/flows", "ghtok")
	head := gh.Repo.Commit("main", map[string]string{"flows/double.wd.json": flowDoc("wf_double", "Double", "=trigger.body.n * 2")})
	conn := owner.must(200, "PUT", "/v1/git/prod", map[string]any{"provider": "github", "api_url": gh.URL, "repo": "acme/flows", "branch": "main",
		"mode": "git_led", "auth": map[string]any{"type": "token", "token": "ghtok"}})
	secret, hook := conn["webhook_secret"].(string), strings.TrimPrefix(conn["webhook_url"].(string), "/git-hooks")
	hooks := w.srv.GitHooks()
	post := func(addr string, hdr http.Header, body []byte) int {
		r := httptest.NewRequest(http.MethodPost, hook, bytes.NewReader(body))
		r.RemoteAddr = addr + ":5000"
		for k, v := range hdr {
			r.Header[k] = v
		}
		rec := httptest.NewRecorder()
		hooks.ServeHTTP(rec, r)
		return rec.Code
	}
	forgedH, forgedB := gitfake.GitHubPush("main", head, "forged")
	codes := map[int]int{}
	for a := range 20 {
		for range 19 { // each address stays within its own twenty
			codes[post("203.0.113."+strconv.Itoa(a+1), forgedH, forgedB)]++
		}
	}
	if codes[429] == 0 || codes[401]+codes[429] != 380 {
		t.Fatalf("setup: forged pushes from twenty addresses: %v; want the business's count spent", codes)
	}
	h, b := gitfake.GitHubPush("main", head, secret)
	if c := post("198.51.100.7", h, b); c != http.StatusAccepted {
		t.Errorf("the Git host's signed push, from its own address, with the business's count spent: %d", c)
	}
	// What does not verify is still refused as paced, from a new address.
	if c := post("198.51.100.8", forgedH, forgedB); c != http.StatusTooManyRequests {
		t.Errorf("a forged push with the business's count spent: %d", c)
	}
}

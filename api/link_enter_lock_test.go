package api_test

import (
	"fmt"
	"sync"
	"testing"
)

// Two linked businesses writing to each other at the same moment never
// deadlock: each message enters the link (taskiem_link_enter), which
// appends to both businesses' audit chains; both chains are locked in one
// order whoever writes (migration 00880). Before, each locked its own
// first, and two at once could wait on each other for ever (seen in CI).
func TestLinkEnterNoDeadlock(t *testing.T) {
	w := newWAWorld(t)
	seller, buyer, _, _ := linkedPair(t, w)
	sl := seller.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	bl := buyer.must(200, "GET", "/v1/link-chats", nil)["conversations"].([]any)[0].(map[string]any)["link"].(string)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failed []string
	sent := map[string]int{}
	send := func(c *client, link, who string) {
		defer wg.Done()
		for i := 0; i < 25; i++ {
			// A sender too fast is told to slow down (429): by design.
			// Anything the server fails on is the bug.
			code, body := c.do("POST", "/v1/link-chats/"+link+"/messages", map[string]any{"text": fmt.Sprintf("%s %d", who, i)})
			mu.Lock()
			switch {
			case code == 201:
				sent[who[:5]]++
			case code >= 500:
				failed = append(failed, fmt.Sprintf("%s %d: %d %v", who, i, code, body))
			}
			mu.Unlock()
		}
	}
	for r := 0; r < 3; r++ {
		wg.Add(2)
		go send(seller, sl, fmt.Sprintf("seller%d", r))
		go send(buyer, bl, fmt.Sprintf("buyer%d", r))
	}
	wg.Wait()
	if len(failed) > 0 {
		t.Fatalf("%d of %d failed, the first: %s", len(failed), 150, failed[0])
	}
	if sent["selle"] == 0 || sent["buyer"] == 0 {
		t.Fatalf("both sides sent: %v", sent)
	}
}

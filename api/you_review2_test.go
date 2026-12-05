package api_test

import (
	"bufio"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The phase 2 review of money on You (docs/spec/personal-money.md, "Phase
// 2 review fixes").

// youChatMessages is the person's Taskiem chat on You as GET answers it.
func youChatMessages(t *testing.T, c *client) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range c.must(200, "GET", "/v1/me/taskiem-chat", nil)["messages"].([]any) {
		out = append(out, m.(map[string]any))
	}
	return out
}

// The Taskiem chat on You keeps its history (a money space has no
// memberships): after "balance", a reload has the person's words and the
// reply; a menu has its id and can be closed; the live stream carries the
// reply; another person sees none of it.
func TestYouChatKept(t *testing.T) {
	w := newYouPayWorld(t)
	tolu, _, _, _ := w.person(t, "+2348031119301")
	kemi, _, _, _ := w.person(t, "+2348031119302")

	if got, _, _ := youSays(t, tolu, "balance"); !strings.Contains(got, "Your Taskiem wallet holds") {
		t.Fatalf("balance: %q", got)
	}
	var heard, replied bool
	for _, m := range youChatMessages(t, tolu) {
		switch {
		case m["inbound"] == true && m["text"] == "balance":
			heard = true
		case m["inbound"] == false && strings.Contains(m["text"].(string), "Your Taskiem wallet holds"):
			replied = true
		}
	}
	if !heard || !replied {
		t.Fatalf("after a reload: heard %v, replied %v", heard, replied)
	}

	// A menu is kept with its id, and closes.
	youSays(t, tolu, "help")
	menu := ""
	for _, m := range youChatMessages(t, tolu) {
		if m["kind"] == "menu" {
			menu, _ = m["id"].(string)
		}
	}
	if menu == "" || menu == uuid.Nil.String() {
		t.Fatal("no menu kept")
	}
	if st, _ := kemi.do("POST", "/v1/me/taskiem-chat/menus/"+menu+"/close", nil); st != 404 {
		t.Fatalf("another person closing the menu: %d", st)
	}
	if st, e := tolu.do("POST", "/v1/me/taskiem-chat/menus/"+menu+"/close", nil); st != 204 {
		t.Fatalf("closing the menu: %d %v", st, e)
	}

	// The live stream carries the reply.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", w.base+"/v1/me/taskiem-chat/stream", nil)
	req.Header.Set("Authorization", "Bearer "+tolu.token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	lines := make(chan string, 256)
	go func() {
		sc := bufio.NewScanner(res.Body)
		sc.Buffer(make([]byte, 1<<16), 1<<20)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	youSays(t, tolu, "my account number")
	streamed := false
	for !streamed {
		select {
		case l, ok := <-lines:
			if !ok {
				t.Fatal("the stream ended without the reply")
			}
			streamed = strings.HasPrefix(l, "data:") && strings.Contains(l, "Wema Bank")
		case <-ctx.Done():
			t.Fatal("the stream never carried the reply")
		}
	}

	// Another person's chat has none of it.
	for _, m := range youChatMessages(t, kemi) {
		if strings.Contains(stringOf(m), "Wema Bank") || m["text"] == "balance" {
			t.Fatalf("another person's chat: %v", m)
		}
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/israel-duff/taskiem/engine/voice"
)

func TestTokens(t *testing.T) {
	want := "sold 2 bags of rice for 90000 cash"
	for _, s := range []string{"Sold 2 bags of rice for 90,000 cash.", "sold two bags of rice for ninety thousand naira cash", "Sold 2 bags of rice for ₦90k cash", "Sold 2 bags of rice for 90,000.00 cash"} {
		if got := strings.Join(tokens(s), " "); got != want {
			t.Errorf("%q: %q", s, got)
		}
	}
	if a, n := numbers(tokens("Sold 2 bags for 90,000 and one carton for 9,500")); !slices.Equal(a, []string{"90000", "9500"}) || !slices.Equal(n, []string{"2"}) {
		t.Errorf("numbers: %v %v", a, n)
	}
	if n := wordsOff(tokens("sold 2 bags of rice"), tokens("sold two bag rice")); n != 2 {
		t.Errorf("words off: %d", n)
	}
	for _, x := range []struct {
		name, heard   string
		spelled, near bool
	}{{"Bisi", "Bisi paid me", true, true}, {"Bisi", "BC paid me", false, true}, {"Bisi", "Musa paid me", false, false}, {"Iya Basira", "iya basira paid", true, true}} {
		if s, n := has(x.name, x.heard); s != x.spelled || n != x.near {
			t.Errorf("%s in %q: %v %v", x.name, x.heard, s, n)
		}
	}
}

// folder is recordings to compare: one heard right, one with its amount
// wrong and not sure of it, one of a made voice.
func folder(t *testing.T, change func([]map[string]any)) string {
	t.Helper()
	dir := t.TempDir()
	clips := []map[string]any{
		{"file": "a.ogg", "said": "Bisi paid me 2,000 cash", "names": []string{"Bisi"}, "language": "en", "speaker": "s1", "place": "quiet", "consent": "2026-12-01"},
		{"file": "b.ogg", "said": "Sold 2 bags of rice for 90,000 cash", "names": []string{"Rice"}, "language": "pcm", "speaker": "s2", "place": "noisy", "consent": "2026-12-01"},
		{"file": "c.ogg", "said": "I spent 5,000 on fuel", "language": "en", "made": true},
	}
	if change != nil {
		change(clips)
	}
	var b strings.Builder
	for i, c := range clips {
		j, _ := json.Marshal(c)
		b.Write(append(j, '\n'))
		if err := os.WriteFile(filepath.Join(dir, []string{"a", "b", "c"}[i]+".ogg"), voice.TestOgg(5, i+1), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for f, s := range map[string]string{"clips.jsonl": b.String(), "names.json": `{"products":["Rice"],"staff":["Tunde"],"customers":["Bisi"]}`} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCompare(t *testing.T) {
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		// Customers' names never leave Taskiem (D16).
		if s := fmt.Sprint(r.MultipartForm.Value); strings.Contains(s, "Bisi") || !strings.Contains(s, "Rice") || !strings.Contains(s, "Tunde") {
			t.Errorf("sent: %s", s)
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		data, _ := io.ReadAll(f)
		answer := `{"text":"I spent 5,000 on fuel","words":[{"text":"5,000","type":"word","logprob":0}]}`
		switch {
		case string(data) == string(voice.TestOgg(5, 1)):
			answer = `{"text":"BC paid me 2,000 cash","words":[{"text":"2,000","type":"word","logprob":-0.01}]}`
		case string(data) == string(voice.TestOgg(5, 2)):
			answer = `{"text":"Sold 2 bags of rice for 19,000 cash","words":[{"text":"19,000","type":"word","logprob":-1.2}]}`
		}
		_, _ = io.WriteString(w, answer)
	}))
	defer srv.Close()
	t.Setenv("ELEVENLABS_BASE_URL", srv.URL)
	dir := folder(t, nil)
	var out strings.Builder
	args := []string{"-clips", dir, "-services", "elevenlabs"}
	if err := run(append(args, "-check"), &out, srv.Client()); err != nil || asked.Load() != 0 || !strings.Contains(out.String(), "3 recordings") {
		t.Fatalf("checked: %v, %d asked\n%s", err, asked.Load(), &out)
	}
	if err := run(append(args, "-max-dollars", "0.0001"), &out, srv.Client()); err == nil || asked.Load() != 0 {
		t.Fatalf("over the most to spend: %v", err)
	}
	out.Reset()
	if err := run(args, &out, srv.Client()); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"2 recordings of 2 people",
		"| elevenlabs:scribe_v2 | 1 of 2 (50%) | 1 of 1 (100%) | 1 of 2 (50%) | 2 of 2 (100%) |",
		"audio/ogg 2 of 2",
		"1 of 1 (100%) | 0 of 1 (0%)", // the wrong amount caught at 0.5, the right one not stopped
		"## Amounts right by place", "Made voices: a guide only",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	// Heard already: not sent, nor paid for, again.
	if n := asked.Load(); run(args, io.Discard, srv.Client()) != nil || asked.Load() != n {
		t.Errorf("sent again: %d, then %d", n, asked.Load())
	}
}

// No one's voice is used who did not agree, nor kept in a repository.
func TestRefused(t *testing.T) {
	for name, change := range map[string]func([]map[string]any){
		"no day agreed":      func(c []map[string]any) { delete(c[0], "consent") },
		"a day to come":      func(c []map[string]any) { c[0]["consent"] = "2999-01-01" },
		"outside the folder": func(c []map[string]any) { c[0]["file"] = "../a.ogg" },
		"twice":              func(c []map[string]any) { c[1]["file"] = "a.ogg" },
		"no words":           func(c []map[string]any) { c[0]["said"] = " " },
		"not a recording":    func(c []map[string]any) { c[0]["file"] = "a.txt" },
	} {
		if err := run([]string{"-clips", folder(t, change), "-services", "elevenlabs", "-check"}, io.Discard, nil); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
	dir := folder(t, nil)
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-clips", dir, "-services", "elevenlabs", "-check"}, io.Discard, nil); err == nil || !strings.Contains(err.Error(), "git repository") {
		t.Errorf("in a repository: %v", err)
	}
}

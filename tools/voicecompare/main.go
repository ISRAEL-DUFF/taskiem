// Command voicecompare plays the same recordings to each speech service
// considered and says how well each hears them (VT10, docs/spec/voice.md
// §47): words, names and amounts right, how long it took, what it costs,
// which formats it takes, and what waiting on unsure words would catch.
//
//	voicecompare -clips ~/taskiem-clips -services openai:gpt-transcribe,elevenlabs,intron
//
// The recordings are people's voices: they are kept outside the
// repository, each with the day its speaker agreed to it
// (evals/voice/recording.md), and what was heard is written beside them.
// It spends money: it says how much first, and stops at -max-dollars.
// What a service has heard already is not sent again.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/israel-duff/taskiem/engine/voice"
)

// clip is a recording: what was really said in it, and who agreed to it
// being used (clips.jsonl, one a line).
type clip struct {
	File string `json:"file"`
	Said string `json:"said"`
	// Names are the names said, as they are spelled.
	Names    []string `json:"names"`
	Language string   `json:"language"`
	Speaker  string   `json:"speaker"`
	Phone    string   `json:"phone"`
	Place    string   `json:"place"`
	// Consent is the day the speaker agreed (2027-01-05).
	Consent string `json:"consent"`
	// Made is a made voice, no person's: a guide only, counted apart.
	Made bool `json:"made"`

	mime    string
	data    []byte
	seconds float64
}

// names is names.json: the practice business's own. Only products and
// staff are sent to a service, as Taskiem sends them (D16).
type names struct {
	Products  []string `json:"products"`
	Staff     []string `json:"staff"`
	Customers []string `json:"customers"`
}

// heard is what a service made of a clip (heard.jsonl, one a line).
type heard struct {
	Service string       `json:"service"`
	File    string       `json:"file"`
	Said    string       `json:"said"`
	Heard   string       `json:"heard"`
	Words   []voice.Word `json:"words,omitempty"`
	Took    float64      `json:"took_seconds"`
	Error   string       `json:"error,omitempty"`
}

var mimes = map[string]string{".m4a": "audio/mp4", ".mp4": "audio/mp4", ".ogg": "audio/ogg", ".opus": "audio/ogg", ".webm": "audio/webm", ".mp3": "audio/mpeg", ".aac": "audio/aac",
	".wav": "audio/wav", ".amr": "audio/amr"}

// speechCodes are the hints sent for a language, as Taskiem sends them.
var speechCodes = map[string]string{"en": "en", "yo": "yo", "ha": "ha", "ig": "ig"}

func main() {
	if err := run(os.Args[1:], os.Stdout, nil); err != nil {
		fmt.Fprintln(os.Stderr, "voicecompare:", err)
		os.Exit(1)
	}
}

// service is a speech service to compare.
type service struct {
	name string
	voice.Provider
	perMinute float64
	priced    bool
	// gap is the least time between two recordings sent (its own limit).
	gap time.Duration
}

// serviceOf is a service by its name and model: "openai:gpt-transcribe".
func serviceOf(s string, env func(string) string, hc voice.HTTPClient) (service, error) {
	kind, model, _ := strings.Cut(strings.TrimSpace(s), ":")
	key := env(strings.ToUpper(kind) + "_API_KEY")
	if key == "" {
		// Where the network puts the key in itself.
		key = "set-by-the-network"
	}
	c := voice.Config{Provider: kind, Model: model, APIKey: key, BaseURL: env(strings.ToUpper(kind) + "_BASE_URL")}
	out := service{}
	switch kind {
	case "openai":
		if model == "" {
			c.Model = "gpt-transcribe"
		}
	case "elevenlabs":
		if model == "" {
			c.Model = voice.DefaultElevenLabsModel
		}
	case "intron":
		out.gap = 2100 * time.Millisecond // 30 a minute
	default:
		return out, fmt.Errorf("no service %q: openai, elevenlabs or intron", kind)
	}
	p, err := voice.New(c, hc)
	if err != nil {
		return out, err
	}
	out.Provider, out.name = p, kind
	if c.Model != "" {
		out.name += ":" + c.Model
	}
	out.perMinute, out.priced = perMinute[out.name]
	return out, nil
}

func run(args []string, out io.Writer, hc voice.HTTPClient) error {
	fs := flag.NewFlagSet("voicecompare", flag.ContinueOnError)
	dir := fs.String("clips", os.Getenv("TASKIEM_VOICE_CLIPS"), "the folder of the recordings, outside the repository")
	list := fs.String("services", "openai:gpt-transcribe,elevenlabs,intron", "the services, commas between: openai:<model>, elevenlabs:<model>, intron")
	most := fs.Float64("max-dollars", 5, "stop before spending more than this")
	noNames := fs.Bool("no-names", false, "send no names, to see what they are worth")
	check := fs.Bool("check", false, "check the recordings and say the cost; send nothing")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		return errors.New("-clips says where the recordings are")
	}
	clips, own, err := load(*dir)
	if err != nil {
		return err
	}
	if hc == nil {
		hc = httpClient
	}
	var services []service
	for _, s := range strings.Split(*list, ",") {
		x, err := serviceOf(s, os.Getenv, hc)
		if err != nil {
			return err
		}
		if *noNames {
			x.name += " (no names)"
		}
		services = append(services, x)
	}
	path := filepath.Join(*dir, "heard.jsonl")
	had, err := loadHeard(path)
	if err != nil {
		return err
	}
	prompt := ""
	if hints := append(slices.Clone(own.Products), own.Staff...); len(hints) > 0 && !*noNames {
		prompt = strings.Join(hints, ", ") + "."
	}
	// Only what is not heard yet, or failed, or whose words were put right.
	todo := map[string][]clip{}
	cost := 0.0
	for _, s := range services {
		for _, c := range clips {
			if h, ok := had[s.name+"\n"+c.File]; ok && h.Error == "" {
				continue
			}
			todo[s.name] = append(todo[s.name], c)
			cost += c.seconds / 60 * s.perMinute
		}
		if !s.priced {
			fmt.Fprintf(out, "%s publishes no price: what it costs is not counted.\n", s.name)
		}
	}
	fmt.Fprintf(out, "%d recordings, about $%.2f to send what is not heard yet.\n\n", len(clips), cost)
	if *check {
		return nil
	}
	if cost > *most {
		return fmt.Errorf("that is more than -max-dollars %.2f", *most)
	}
	if err := send(services, todo, prompt, path, had); err != nil {
		return err
	}
	report := reportOf(services, clips, own, had)
	fmt.Fprint(out, report)
	return os.WriteFile(filepath.Join(*dir, "report.md"), []byte(report), 0o600)
}

// send has each service hear what it has not, all at once, a few
// recordings at a time, and keeps each as it comes.
func send(services []service, todo map[string][]clip, prompt, path string, had map[string]heard) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // the person's own folder
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	var mu sync.Mutex
	var failed error
	keep := func(h heard) {
		mu.Lock()
		defer mu.Unlock()
		had[h.Service+"\n"+h.File] = h
		b, err := json.Marshal(h)
		if err == nil {
			_, err = f.Write(append(b, '\n'))
		}
		failed = errors.Join(failed, err)
	}
	var wg sync.WaitGroup
	for _, s := range services {
		work := make(chan clip)
		n := 4
		if s.gap > 0 {
			n = 1
		}
		for range n {
			wg.Go(func() {
				for c := range work {
					ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
					from := time.Now()
					t, err := s.Transcribe(ctx, voice.Audio{Data: c.data, MimeType: c.mime, Language: speechCodes[c.Language], Prompt: prompt})
					cancel()
					h := heard{Service: s.name, File: c.File, Said: c.Said, Heard: t.Text, Words: t.Words, Took: time.Since(from).Seconds()}
					if err != nil && !errors.Is(err, voice.ErrEmpty) {
						h.Error = err.Error()
					}
					keep(h)
					if left := s.gap - time.Since(from); left > 0 {
						time.Sleep(left)
					}
				}
			})
		}
		wg.Go(func() {
			for _, c := range todo[s.name] {
				work <- c
			}
			close(work)
		})
	}
	wg.Wait()
	return failed
}

// load reads the recordings and the names. A folder inside a git
// repository is refused, and so is a recording no one agreed to.
func load(dir string) ([]clip, names, error) {
	var own names
	full, err := filepath.Abs(dir)
	if err != nil {
		return nil, own, err
	}
	if real, err := filepath.EvalSymlinks(full); err == nil {
		full = real
	}
	for d := full; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return nil, own, fmt.Errorf("%s is inside a git repository: people's voices are kept outside it", full)
		}
		if d == filepath.Dir(d) {
			break
		}
	}
	if b, err := os.ReadFile(filepath.Join(full, "names.json")); err == nil { //nolint:gosec // the person's own folder
		if err := json.Unmarshal(b, &own); err != nil {
			return nil, own, fmt.Errorf("names.json: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, own, err
	}
	var clips []clip
	seen := map[string]bool{}
	err = lines(filepath.Join(full, "clips.jsonl"), func(n int, b []byte) error {
		var c clip
		if err := json.Unmarshal(b, &c); err != nil {
			return fmt.Errorf("clips.jsonl line %d: %w", n, err)
		}
		day, dayErr := time.Parse(time.DateOnly, c.Consent)
		c.mime = mimes[strings.ToLower(filepath.Ext(c.File))]
		switch {
		case !filepath.IsLocal(c.File):
			return fmt.Errorf("clips.jsonl line %d: %q is not a file in the folder", n, c.File)
		case seen[c.File]:
			return fmt.Errorf("clips.jsonl line %d: %s is there twice", n, c.File)
		case strings.TrimSpace(c.Said) == "":
			return fmt.Errorf("clips.jsonl line %d: %s has no words written down", n, c.File)
		case !c.Made && (dayErr != nil || day.After(time.Now())):
			return fmt.Errorf("clips.jsonl line %d: %s has no day its speaker agreed: it is not used", n, c.File)
		case c.mime == "":
			return fmt.Errorf("clips.jsonl line %d: %s is no recording known here", n, c.File)
		}
		seen[c.File] = true
		var err error
		if c.data, err = os.ReadFile(filepath.Join(full, c.File)); err != nil { //nolint:gosec // local to the folder, checked above
			return err
		}
		if d, ok := voice.Duration(c.data, c.mime); ok {
			c.seconds = d.Seconds()
		}
		clips = append(clips, c)
		return nil
	})
	if err == nil && len(clips) == 0 {
		err = errors.New("clips.jsonl has no recordings")
	}
	return clips, own, err
}

func loadHeard(path string) (map[string]heard, error) {
	out := map[string]heard{}
	err := lines(path, func(n int, b []byte) error {
		var h heard
		if err := json.Unmarshal(b, &h); err != nil {
			return fmt.Errorf("heard.jsonl line %d: %w", n, err)
		}
		out[h.Service+"\n"+h.File] = h
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return out, err
}

func lines(path string, each func(n int, b []byte) error) error {
	f, err := os.Open(path) //nolint:gosec // the person's own folder
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 4<<20)
	for n := 1; sc.Scan(); n++ {
		if b := sc.Bytes(); len(strings.TrimSpace(string(b))) > 0 {
			if err := each(n, b); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

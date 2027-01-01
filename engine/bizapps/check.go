package bizapps

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// What is tried on a company's system before its app is published
// (spec §9.7), each result a sentence.

// Tried is one thing tried.
type Tried struct {
	What    string `json:"what"`
	OK      bool   `json:"ok"`
	Problem string `json:"problem,omitempty"`
	TookMS  int64  `json:"took_ms,omitempty"`
	// Got is what came back to a customer it does not know, in words, for
	// Taskiem's people to see that it is nobody's.
	Got string `json:"got,omitempty"`
}

// checkAtOnce is how many requests a check has on its way together.
const checkAtOnce = 4

// Try tries every command the company's system answers, a wrong signature
// (all there is to try of one that only workflows ask),
// the same request twice and what a customer it cannot know is shown, on the test address
// (the real one when there is none), in the test mode.
func (c *Caller) Try(ctx context.Context, tenant uuid.UUID, d *Document, keys, links []string) []Tried {
	if d.Connection == nil {
		return nil
	}
	url := cmp.Or(d.Connection.TestURL, d.Connection.URL)
	stranger := Customer{ID: "cus_" + uuid.NewString()[:7] + "nobodyyouknow", Name: "Test Person", Phone: "+2348000000000", Language: "en"}
	call := func(cm Command) Call {
		q := Call{Tenant: tenant, URL: url, Keys: keys, ID: RequestID(uuid.Must(uuid.NewV7()), !cm.AnswersAtOnce), Doc: d, Links: links, Timeout: CommandTimeout,
			Request: Request{Kind: KindCommand, Command: cm.Name, Input: cm.sample(), Preview: !cm.AnswersAtOnce, Customer: stranger, Channel: "app", Mode: ModeTest}}
		if d.Home != nil && d.Home.Command == cm.Name {
			q.Timeout = HomeTimeout
		}
		return q
	}
	var own []Command
	for _, cm := range d.Commands {
		if cm.Workflow == "" {
			own = append(own, cm)
		}
	}
	jobs := make([]func() Tried, 0, len(own)+2)
	for _, cm := range own {
		jobs = append(jobs, func() Tried {
			t := Tried{What: fmt.Sprintf("/%s %s answers", d.Handle, cm.Name)}
			res, err := c.Do(ctx, call(cm))
			t.TookMS = res.Took.Milliseconds()
			switch {
			case err != nil:
				t.Problem = said(err)
			case res.Reply.Empty() && cm.AnswersAtOnce:
				t.Problem = "it answered 204, with nothing to show"
			default:
				t.OK = true
			}
			return t
		})
	}
	for _, cm := range own {
		for _, f := range cm.Live() {
			if len(f.After) > 0 {
				continue // it depends on what nobody chose yet
			}
			jobs = append(jobs, func() Tried {
				t := Tried{What: fmt.Sprintf("The choices of %q in /%s %s", f.List, d.Handle, cm.Name)}
				q := call(cm)
				q.ID, q.Timeout = RequestID(uuid.Must(uuid.NewV7()), false), ChoicesTimeout
				q.Request.Kind, q.Request.Preview, q.Request.Input, q.Request.Choices = KindChoices, false, nil, &ChoicesAsk{Name: f.List, Field: f.Field}
				res, err := c.Do(ctx, q)
				t.TookMS = res.Took.Milliseconds()
				switch {
				case err != nil:
					t.Problem = said(err)
				case res.Reply.Empty():
					t.Problem = "it answered 204; answer choices, with empty when there are none"
				default:
					t.OK = true
				}
				return t
			})
		}
	}
	// An app whose commands are all workflows' has no command to try with.
	first := Command{Name: "taskiem-check", AnswersAtOnce: true}
	if len(own) > 0 {
		first = own[0]
	}
	if i := slices.IndexFunc(own, func(cm Command) bool { return cm.AnswersAtOnce }); i >= 0 {
		first = own[i]
	}
	jobs = append(jobs, func() Tried {
		t := Tried{What: "A request with a wrong signature is refused"}
		q := call(first)
		q.Keys = []string{NewKey()}
		if len(own) == 0 {
			q.Request.Kind = KindCall
		}
		res, err := c.Do(ctx, q)
		t.TookMS = res.Took.Milliseconds()
		var tr *Trouble
		switch {
		case errors.As(err, &tr) && (res.Status == http.StatusUnauthorized || res.Status == http.StatusForbidden):
			// Another 4xx may only say that it does not know the command.
			t.OK = true
		case errors.As(err, &tr) && tr.Kind != Nonsense:
			t.Problem = "it should answer 401; " + tr.Why
		case err != nil && tr == nil:
			t.Problem = said(err)
		default:
			t.Problem = "it answered anyone. Check the signature first, and answer 401 when it is wrong"
		}
		return t
	})
	same := func() Tried {
		t := Tried{What: "The same request twice gets the same answer"}
		q := call(first)
		one, err := c.Do(ctx, q)
		if err == nil {
			var two Result
			two, err = c.Do(ctx, q)
			t.TookMS = (one.Took + two.Took).Milliseconds()
			if err == nil && !bytes.Equal(one.Reply.Canonical(), two.Reply.Canonical()) {
				t.Problem = "the second answer was not the first one. Keep the answer by " + HeaderRequest + " and give it again"
				return t
			}
		}
		if err != nil {
			t.Problem = said(err)
			return t
		}
		t.OK = true
		return t
	}
	// Whether figures are somebody's cannot be told from here, so this one
	// is kept for a person to read (spec §9.7).
	nobody := func() Tried {
		t := Tried{What: "Someone your system does not know is shown nobody's details"}
		cm := first
		if h, ok := d.HomeCommand(); ok && h.Workflow == "" {
			cm = h
		}
		res, err := c.Do(ctx, call(cm))
		t.TookMS = res.Took.Milliseconds()
		if err != nil {
			t.Problem = said(err)
			return t
		}
		t.OK, t.Got = true, res.Reply.brief()
		return t
	}
	if len(own) > 0 {
		jobs = append(jobs, same, nobody)
	}
	out := make([]Tried, len(jobs))
	together(len(jobs), func(i int) { out[i] = jobs[i]() })
	return out
}

// together does n things, checkAtOnce at a time.
func together(n int, do func(i int)) {
	var wg sync.WaitGroup
	lane := make(chan struct{}, checkAtOnce)
	for i := range n {
		wg.Go(func() {
			lane <- struct{}{}
			defer func() { <-lane }()
			do(i)
		})
	}
	wg.Wait()
}

// maxGot is how much of an answer is kept with what was tried.
const maxGot = 300

// longNumber is a number long enough to be a phone's or an account's.
var longNumber = regexp.MustCompile(`\d{3,}(\d{4})`)

// brief is a reply in a few words, its long numbers by their last four.
func (r Reply) brief() string {
	out := "Nothing to show"
	switch {
	case r.Link:
		out = "It asked them to bring their account"
	case r.Sorry != nil:
		out = "Sorry: " + r.Sorry.Text
	case r.Answer != nil:
		// Its title first: whose it is, most often.
		says := slices.DeleteFunc(r.Answer.Says(), func(x string) bool { return x == r.Answer.Title })
		out = "An answer: " + strings.Trim(r.Answer.Title+" · "+strings.Join(says, " · "), " ·")
	case r.Ask != nil:
		out = "It asked: " + r.Ask.Text
	case r.Pin != nil:
		out = "It asked for a PIN"
	case r.Pay != nil:
		out = "It asked to be paid"
	case r.Wait != nil:
		out = "It answers later: " + r.Wait.Text
	}
	out = longNumber.ReplaceAllString(strings.Join(strings.Fields(out), " "), "…$1")
	if x := []rune(out); len(x) > maxGot {
		out = string(x[:maxGot-1]) + "…"
	}
	return out
}

func said(err error) string {
	var t *Trouble
	if errors.As(err, &t) {
		return t.Why
	}
	return "it could not be tried just now"
}

// sample is a filled form to try a command with.
func (c Command) sample() map[string]any {
	out := map[string]any{}
	var s struct {
		Properties map[string]struct {
			Type      string   `json:"type"`
			Enum      []any    `json:"enum"`
			Format    string   `json:"format"`
			Default   any      `json:"default"`
			Minimum   *float64 `json:"minimum"`
			MinLength int      `json:"minLength"`
			MaxLength *int     `json:"maxLength"`
		} `json:"properties"`
	}
	if json.Unmarshal(c.Input, &s) != nil {
		return out
	}
	for name, p := range s.Properties {
		switch {
		case p.Default != nil:
			out[name] = p.Default
		case len(p.Enum) > 0:
			out[name] = p.Enum[0]
		case p.Type == "boolean":
			out[name] = true
		case p.Type == "number" || p.Type == "integer":
			out[name] = 1.0
			if p.Minimum != nil {
				out[name] = *p.Minimum
			}
		case p.Format == "date":
			out[name] = time.Now().AddDate(0, 0, 1).Format(time.DateOnly)
		case p.Format == "date-time":
			out[name] = time.Now().AddDate(0, 0, 1).UTC().Format(time.RFC3339)
		case p.Format == "time":
			out[name] = "09:00:00Z"
		case p.Format == "email":
			out[name] = "test@example.com"
		case p.Format == "uri":
			out[name] = "https://example.com/"
		default:
			w := "Test"
			for len(w) < p.MinLength {
				w += " test"
			}
			if p.MaxLength != nil && len(w) > *p.MaxLength && *p.MaxLength > 0 {
				w = w[:*p.MaxLength]
			}
			out[name] = w
		}
	}
	return out
}

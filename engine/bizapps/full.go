package bizapps

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/egress"
)

// A photo in an answer, and an answer opened full (docs/contracts/app-v1.md,
// "A photo" and "Opened full"; spec §8.4, phase A4).

const (
	maxSections  = 10
	maxPhoto     = 2 << 20
	PhotoTimeout = 8 * time.Second
)

// Photo is a picture of an answer. The company says where it is, on its own
// website, and what it shows; Taskiem fetches it, so the company does not
// learn who looked, nor from where.
type Photo struct {
	Link  string `json:"link,omitempty"`
	Words string `json:"words"`
	// Token finds it, set by Taskiem in place of Link.
	Token string `json:"token,omitempty"`
}

// Full is a command's longer answer, on a screen of its own: a few answers
// one under another.
type Full struct {
	Title    string   `json:"title"`
	Sub      string   `json:"sub,omitempty"`
	Sections []Answer `json:"sections"`
	Buttons  []Button `json:"buttons,omitempty"`
}

func (r *reader) photo(p *Photo) *Photo {
	if p == nil || p.Link == "" && p.Words == "" {
		return nil
	}
	if !ownLink(p.Link, r.links) && !r.besideSystem(p.Link) {
		r.fail("answer.photo.link is not an https page on a website you have proved is yours")
		return nil
	}
	return &Photo{Link: p.Link, Words: r.text("answer.photo.words", p.Words, maxLine, true)}
}

// besideSystem reports whether link is at the very address the company's
// system answers at, whose port may be its own.
func (r *reader) besideSystem(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || len(link) > 500 || r.doc == nil || r.doc.Connection == nil || !OnHosts(r.doc.Host(), r.links) {
		return false
	}
	at, err := url.Parse(r.doc.Connection.URL)
	return err == nil && strings.EqualFold(u.Host, at.Host)
}

func (r *reader) full(f *Full) {
	f.Title, f.Sub = r.text("full.title", f.Title, maxTitle, true), r.text("full.sub", f.Sub, maxLine, false)
	if n := len(f.Sections); n == 0 || n > maxSections {
		r.fail("full.sections has %d, and it is 1 to %d", n, maxSections)
		return
	}
	for i := range f.Sections {
		one := reader{doc: r.doc, links: r.links, section: true}
		one.answer(&f.Sections[i])
		f.Sections[i].Open = false
		if one.wrong != "" {
			r.fail("full.sections[%d], read as an answer: %s", i, one.wrong)
		}
	}
	f.Buttons = r.buttons("full.buttons", f.Buttons)
}

// asFull is a short answer to a request for the longer one, shown alone.
func asFull(a *Answer) *Full {
	one := *a
	f := &Full{Title: one.Title, Sub: one.Sub, Buttons: one.Buttons}
	one.Title, one.Sub, one.Buttons, one.Open = "", "", nil, false
	f.Sections = []Answer{one}
	return f
}

// Buttons are every button of a reply, in the order their tokens count:
// of each answer its rows' and then its own, then the whole's.
func (r *Reply) Buttons() []*Button {
	var out []*Button
	of := func(a *Answer) {
		for i := range a.Rows {
			if a.Rows[i].Button != nil {
				out = append(out, a.Rows[i].Button)
			}
		}
		for i := range a.Buttons {
			out = append(out, &a.Buttons[i])
		}
	}
	if r.Answer != nil {
		of(r.Answer)
	}
	if f := r.Full; f != nil {
		for i := range f.Sections {
			of(&f.Sections[i])
		}
		for i := range f.Buttons {
			out = append(out, &f.Buttons[i])
		}
	}
	if r.Sorry != nil {
		for i := range r.Sorry.Buttons {
			out = append(out, &r.Sorry.Buttons[i])
		}
	}
	return out
}

// Photos are every photo of a reply, in the order their tokens count.
func (r *Reply) Photos() []*Photo {
	var out []*Photo
	if r.Answer != nil && r.Answer.Photo != nil {
		out = append(out, r.Answer.Photo)
	}
	if r.Full != nil {
		for i := range r.Full.Sections {
			if p := r.Full.Sections[i].Photo; p != nil {
				out = append(out, p)
			}
		}
	}
	return out
}

// ErrPhoto is a photo that could not be fetched.
var ErrPhoto = errors.New("bizapps: the photo could not be fetched")

// Photo fetches a photo of an answer, at most 2 MB, saying nothing of who
// asked. What it is, is for the caller to check from its bytes.
func (c *Caller) Photo(ctx context.Context, tenant uuid.UUID, link string) ([]byte, error) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return nil, ErrPhoto
	}
	ctx, cancel := context.WithTimeout(ctx, PhotoTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, ErrPhoto
	}
	req.Header.Set("Accept", "image/jpeg, image/png, image/webp")
	req.Header.Set("User-Agent", "Taskiem-Apps/1")
	client := c.Guard.Client(egress.Policy{Tenant: tenant.String(), Hosts: []string{u.Hostname()}, Purpose: "business_app"}, PhotoTimeout)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req) //nolint:gosec // on the company's own website, through the guard
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPhoto, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: it answered %d", ErrPhoto, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPhoto+1))
	if err != nil || len(data) > maxPhoto {
		return nil, fmt.Errorf("%w: it is over 2 MB, or broke off", ErrPhoto)
	}
	return data, nil
}

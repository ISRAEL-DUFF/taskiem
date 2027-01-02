package bizapps

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/egress"
)

// Calling a company's system (docs/contracts/app-v1.md, "The call"): one
// POST to its one address, signed, through the guard http steps use (public
// addresses only, checked as each connection is made), no redirect
// followed, 64 KB read at most.

// How long a company's system has.
const (
	CommandTimeout = 8 * time.Second
	HomeTimeout    = 3 * time.Second
	ChoicesTimeout = 3 * time.Second
)

// Caller calls companies' systems.
type Caller struct {
	Guard *egress.Guard
	Now   func() time.Time
}

func (c *Caller) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Call is one request to a company's system.
type Call struct {
	Tenant  uuid.UUID
	URL     string
	Keys    []string // two while one is being changed
	ID      string   // Taskiem-Request: the same when it is sent again
	Timeout time.Duration
	Request Request
	Doc     *Document
	Links   []string // the web hosts the company proved
}

// Trouble is why a call gave no reply Taskiem can use.
type Trouble struct {
	// Kind is down (no answer, or it said it is broken), slow, refused (it
	// turned the request away) or nonsense (an answer that cannot be shown).
	Kind string
	// Why is for the company's own people: never shown to a person.
	Why string
	// Maybe: the request may have reached the system, so something that
	// changes things may have happened.
	Maybe bool
}

// Trouble kinds.
const (
	Down     = "down"
	Slow     = "slow"
	Refused  = "refused"
	Nonsense = "nonsense"
)

func (t *Trouble) Error() string { return "bizapps: " + t.Kind + ": " + t.Why }

// Result is what a call did.
type Result struct {
	Reply  Reply
	Status int
	Took   time.Duration
	// Body is what was sent and Got what came back (cut to 64 KB), kept
	// sealed for the company to find faults with.
	Body, Got []byte
}

// Do sends the request once. Its error is a *Trouble, or the caller's own
// context ending.
func (c *Caller) Do(ctx context.Context, q Call) (Result, error) {
	var res Result
	q.Request.V, q.Request.Request = 1, q.ID
	if q.Request.Customer.Type == "" {
		q.Request.Customer.Type = CustomerPerson
	}
	q.Request.AskedBy = q.Request.Customer.By
	if q.Request.Input == nil {
		q.Request.Input = map[string]any{}
	}
	body, err := json.Marshal(q.Request)
	if err != nil {
		return res, err
	}
	res.Body = body
	u, err := url.Parse(q.URL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return res, &Trouble{Kind: Down, Why: "the address is not a whole https:// address"}
	}
	timeout := q.Timeout
	if timeout <= 0 {
		timeout = CommandTimeout
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodPost, q.URL, bytes.NewReader(body))
	if err != nil {
		return res, &Trouble{Kind: Down, Why: "the address could not be used"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Taskiem-Apps/1")
	req.Header.Set(HeaderRequest, q.ID)
	req.Header.Set(HeaderSignature, Sign(c.now(), body, q.Keys...))
	client := c.Guard.Client(egress.Policy{Tenant: q.Tenant.String(), Hosts: []string{u.Hostname()}, Purpose: "business_app"}, timeout)
	// A redirect would carry a person's details somewhere nobody proved.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	start := time.Now()
	resp, err := client.Do(req) //nolint:gosec // the address is the company's own, through the guard
	res.Took = time.Since(start)
	if err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, notAnswered(err, cctx, timeout)
	}
	defer func() { _ = resp.Body.Close() }()
	res.Status = resp.StatusCode
	res.Got, err = io.ReadAll(io.LimitReader(resp.Body, MaxResponse+1))
	res.Took = time.Since(start)
	if err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, notAnswered(err, cctx, timeout)
	}
	switch s := resp.StatusCode; {
	case s == http.StatusNoContent:
		return res, nil
	case s == http.StatusOK:
	case s >= 300 && s < 400:
		return res, &Trouble{Kind: Nonsense, Why: fmt.Sprintf("it answered %d, sending us to another address; Taskiem does not follow that", s), Maybe: true}
	case s == http.StatusUnauthorized || s == http.StatusForbidden:
		return res, &Trouble{Kind: Refused, Why: fmt.Sprintf("it answered %d: it did not accept the signature", s)}
	case s >= 400 && s < 500 && s != http.StatusRequestTimeout && s != http.StatusTooManyRequests:
		return res, &Trouble{Kind: Refused, Why: fmt.Sprintf("it answered %d, not 200", s)}
	default:
		return res, &Trouble{Kind: Down, Why: fmt.Sprintf("it answered %d", s), Maybe: s != http.StatusTooManyRequests}
	}
	switch q.Request.Kind {
	case KindLink:
		res.Reply, err = ReadLink(res.Got, q.Doc, q.Links)
	case KindChoices:
		res.Reply, err = ReadChoices(res.Got, q.Doc, q.Links)
	case KindCall:
		res.Reply, err = ReadCall(res.Got, q.Doc, q.Links)
	default:
		res.Reply, err = ReadReply(res.Got, q.Doc, q.Links)
	}
	if f := res.Reply; err == nil && q.Request.Full {
		switch {
		case f.Answer != nil && f.Pay == nil:
			res.Reply = Reply{Full: asFull(f.Answer)}
		case f.Full == nil && f.Sorry == nil:
			return res, &Trouble{Kind: Nonsense, Why: "a request with full is answered with full, answer or sorry"}
		}
	} else if err == nil && f.Full != nil {
		return res, &Trouble{Kind: Nonsense, Why: "it answered full to a request that did not ask for it (full: true)", Maybe: true}
	}
	if err == nil && q.Request.Preview && (res.Reply.Pin != nil || res.Reply.Wait != nil) {
		// Before the yes there is nothing to be sure of, and nothing to
		// wait for.
		return res, &Trouble{Kind: Nonsense, Why: "it answered pin or wait to a preview; say what would happen, and ask for it once the person has said yes"}
	}
	if r := res.Reply; err == nil && q.Request.Kind == KindPaid && !r.Ends() && r.Wait == nil {
		return res, &Trouble{Kind: Nonsense, Why: "a payment made is answered with answer, sorry, wait or 204", Maybe: true}
	}
	if err != nil {
		return res, &Trouble{Kind: Nonsense, Why: strings.TrimPrefix(err.Error(), ErrAnswer.Error()+": "), Maybe: true}
	}
	return res, nil
}

func notAnswered(err error, cctx context.Context, timeout time.Duration) *Trouble { //nolint:revive // the context is the call's, looked at and not used
	// The connection's own time may run out a moment before the call's.
	var late net.Error
	switch {
	case errors.Is(err, egress.ErrDenied):
		return &Trouble{Kind: Down, Why: "its address is not one on the public internet"}
	case errors.Is(cctx.Err(), context.DeadlineExceeded), errors.As(err, &late) && late.Timeout():
		return &Trouble{Kind: Slow, Why: fmt.Sprintf("it did not answer within %d seconds", int(timeout.Seconds())), Maybe: !errors.Is(err, effects.ErrNotSent)}
	case errors.Is(err, effects.ErrNotSent):
		return &Trouble{Kind: Down, Why: "it could not be reached"}
	}
	return &Trouble{Kind: Down, Why: "the connection broke before it answered", Maybe: true}
}

// Ask is Do, asked once more when that is safe: a request that only reads,
// or one that surely never arrived. The number is the same both times.
func (c *Caller) Ask(ctx context.Context, q Call, reads bool) (Result, error) {
	res, err := c.Do(ctx, q)
	var t *Trouble
	if !errors.As(err, &t) || t.Kind != Down || !reads && t.Maybe || res.Took > q.Timeout/2 {
		return res, err
	}
	select {
	case <-ctx.Done():
		return res, ctx.Err()
	case <-time.After(200 * time.Millisecond):
	}
	return c.Do(ctx, q)
}

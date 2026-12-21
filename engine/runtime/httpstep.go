package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/moneyout"
)

// payingUncleared is why an http step about to call host may not, or "":
// the step sends a credential outward, the host is a payment provider's,
// and the money guard did not clear the step to pay.
func (w *Worker) payingUncleared(p *plan, host string) string {
	if p.tier == moneyout.None || p.cleared || !moneyout.PaymentHost(host) {
		return ""
	}
	if p.held != "" {
		return p.held
	}
	return "This step sends one of your keys to a payment provider, which can be a payment, and it was not approved as one. Nothing was sent."
}

// maxHTTPBody bounds a response kept as step output (spec 4.9: 256 KB inline).
const maxHTTPBody = 256 << 10

// doHTTP executes an http step. Outbound traffic will go through the egress
// proxy (spec 14.2) once it exists; the client is injected for that.
func (w *Worker) doHTTP(ctx context.Context, p *plan, in any) (any, error) {
	cfg, _ := in.(map[string]any)
	method, _ := cfg["method"].(string)
	rawURL, _ := cfg["url"].(string)
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("invalid url %q: %w", connector.RedactURL(rawURL), effects.ErrFatal)
	}
	if q, ok := cfg["query"].(map[string]any); ok {
		vals := u.Query()
		for k, v := range q {
			vals.Set(k, fmt.Sprint(v))
		}
		u.RawQuery = vals.Encode()
	}
	var body io.Reader
	if b, ok := cfg["body"]; ok && b != nil {
		raw, err := json.Marshal(b)
		if err != nil {
			return nil, fmt.Errorf("encode body: %w", effects.ErrFatal)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", connector.RedactURLError(err), effects.ErrFatal)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if h, ok := cfg["headers"].(map[string]any); ok {
		for k, v := range h {
			req.Header.Set(k, fmt.Sprint(v))
		}
	}
	if strings.HasPrefix(p.field, "header:") && p.key != "" {
		req.Header.Set(strings.TrimPrefix(p.field, "header:"), p.key)
	}
	// The address as it is called, with every expression and secret worked
	// out: a request that writes with one of the business's keys to a
	// payment provider is sent only when the money guard cleared it
	// (moneyguard.go). The same holds for a host it is redirected to.
	if why := w.payingUncleared(p, u.Hostname()); why != "" {
		return nil, fmt.Errorf("%s: %w", why, effects.ErrFatal)
	}
	hc, err := w.client(ctx, p, w.CallTimeout)
	if err != nil {
		return nil, err
	}
	if next := hc.CheckRedirect; p.tier != moneyout.None && !p.cleared {
		guarded := *hc
		guarded.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if moneyout.PaymentHost(req.URL.Hostname()) {
				return fmt.Errorf("%w: the request was sent on to a payment provider (%s), and a step that pays needs an approval: %w", egress.ErrDenied, req.URL.Hostname(), effects.ErrFatal)
			}
			if next != nil {
				return next(req, via)
			}
			return nil
		}
		hc = &guarded
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, connector.ClassifyTransport(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPBody+1))
	if err != nil {
		return nil, fmt.Errorf("read response: %w: %w", err, effects.ErrUnknownOutcome)
	}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return nil, fmt.Errorf("http %d: %w", resp.StatusCode, effects.ErrRetryable)
	case resp.StatusCode >= 400:
		return nil, fmt.Errorf("http %d: %w", resp.StatusCode, effects.ErrFatal)
	}
	if len(raw) > maxHTTPBody {
		if p.class.IsWrite() {
			// The partner accepted the write; only its answer is too large
			// to keep. It may have happened, so it parks for a person
			// rather than failing as if nothing was sent (capOutput does
			// the same for a connector write).
			return nil, fmt.Errorf("http %d response larger than %d KB; the partner accepted the call, so check with it and record the step as completed with the output later steps need: %w",
				resp.StatusCode, maxHTTPBody>>10, effects.ErrIndeterminate)
		}
		return nil, fmt.Errorf("response larger than %d bytes: %w", maxHTTPBody, effects.ErrFatal)
	}
	var parsed any = string(raw)
	if v, err := expr.DecodeJSON(raw); err == nil && len(raw) > 0 {
		parsed = v
	}
	return map[string]any{"status": int64(resp.StatusCode), "body": parsed}, nil
}

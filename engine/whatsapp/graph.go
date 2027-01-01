// Package whatsapp is Taskiem's own WhatsApp channel (spec 11): the
// operator's platform number, through which people bound to it approve,
// trigger and check runs, and receive notifications. It is separate from
// the whatsapp@1 connector, which tenants use inside workflows with their
// own credentials.
//
// This package holds what does not depend on the API: the Cloud API client
// (sends through the egress guard), webhook signature checks and parsing,
// the template library, signed decision tokens, number formatting and the
// masking of what messages show. Built from Meta's public Cloud API
// documentation only (docs/integrations/whatsapp.md, docs/whatsapp.md).
package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/linkify"
)

// DefaultGraphURL is the Graph API version the channel speaks.
const DefaultGraphURL = "https://graph.facebook.com/v25.0"

// ErrWindowClosed: the person has not written in 24 hours, so only a
// template may be sent (Meta error 131047).
var ErrWindowClosed = errors.New("whatsapp: outside the 24-hour customer service window")

// GraphError is an error the Cloud API returned.
type GraphError struct {
	Status  int
	Code    int    `json:"code"`
	Message string `json:"message"`
	Trace   string `json:"fbtrace_id"`
}

func (e *GraphError) Error() string {
	s := fmt.Sprintf("whatsapp %d (code %d): %s", e.Status, e.Code, e.Message)
	if e.Trace != "" {
		s += " (fbtrace_id " + e.Trace + ")"
	}
	return s
}

func (e *GraphError) Unwrap() error {
	if e.Code == 131047 {
		return ErrWindowClosed
	}
	return nil
}

// Client sends messages from the platform number.
type Client struct {
	// BaseURL is DefaultGraphURL unless overridden (tests).
	BaseURL       string
	PhoneNumberID string
	Token         string
	// Egress guards the calls; nil uses a default guard. HTTP, when set,
	// replaces the guarded client.
	Egress *egress.Guard
	HTTP   *http.Client
	// Hosts are the deployment's addresses the templates' url buttons
	// were submitted with (Template.Payload).
	Hosts Hosts
	// Refused, when set, is told of a message WhatsApp refused for a reason
	// of its own or of the number's (Fault), as engine/channelwatch keeps.
	Refused func(ctx context.Context, err error)
}

// Fault reports whether an error of the Cloud API is its own or the
// sending number's: an outage, a token that ended, an account that is
// locked or not paid for. Not one about the message or the person it is
// for, which says nothing of the next.
func Fault(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	var ge *GraphError
	if !errors.As(err, &ge) {
		return true // it did not answer
	}
	return ge.Status >= 500 || FaultCode(ge.Code)
}

// FaultCode is Fault of an error code alone, as a message's status has it
// (Meta's Cloud API error codes).
func FaultCode(code int) bool {
	switch code {
	case 0, 1, 2, 3, 4, 10, 33, 190, 368, 80007, 130429,
		131000, 131005, 131016, 131031, 131037, 131042, 131045, 131048, 131057, 133004, 133005, 133010, 134011:
		return true
	}
	return code >= 200 && code <= 299 // a right the token no longer has
}

func (c *Client) base() string {
	if c.BaseURL == "" {
		return DefaultGraphURL
	}
	return strings.TrimRight(c.BaseURL, "/")
}

func (c *Client) client() (*http.Client, error) {
	if c.HTTP != nil {
		return c.HTTP, nil
	}
	u, err := url.Parse(c.base())
	if err != nil || u.Hostname() == "" {
		return nil, fmt.Errorf("whatsapp: bad Graph API URL %q", c.BaseURL)
	}
	g := c.Egress
	if g == nil {
		g = &egress.Guard{}
	}
	return g.Client(egress.Policy{Tenant: "platform", Hosts: []string{u.Hostname()}, Purpose: "whatsapp_platform"}, 15*time.Second), nil
}

// Button is a reply button: its id comes back when tapped.
type Button struct {
	ID    string // at most 256 characters
	Title string // at most 20 characters
}

// SendText sends a free-form message (inside the window only). A message
// with a web address in it asks WhatsApp to draw that page's preview
// (docs/spec/chat-previews-and-editing.md §2.2), found by the rule every
// chat shares (engine/linkify).
func (c *Client) SendText(ctx context.Context, to, body string) (string, error) {
	return c.SendTextReply(ctx, to, body, "")
}

// SendTextReply is SendText as a reply to one of the conversation's
// messages (its id, context.message_id), which WhatsApp shows quoted; an
// empty id is a plain text.
func (c *Client) SendTextReply(ctx context.Context, to, body, replyTo string) (string, error) {
	body = clip(body, 4096)
	return c.sendIn(ctx, to, "text", map[string]any{"body": body, "preview_url": linkify.First(body) != ""}, replyTo)
}

// MaxButtonText is how long a message with buttons may be, in letters: a
// longer one is cut.
const MaxButtonText = 1024

// SendButtons sends text with up to three reply buttons (inside the window
// only), under a picture that was uploaded when one is given.
func (c *Client) SendButtons(ctx context.Context, to, body string, buttons []Button, picture string) (string, error) {
	if len(buttons) == 0 || len(buttons) > 3 {
		return "", errors.New("whatsapp: one to three buttons")
	}
	bs := make([]any, len(buttons))
	for i, b := range buttons {
		bs[i] = map[string]any{"type": "reply", "reply": map[string]any{"id": b.ID, "title": clip(b.Title, 20)}}
	}
	return c.send(ctx, to, "interactive", pictured(map[string]any{"type": "button", "body": map[string]any{"text": clip(body, MaxButtonText)}, "action": map[string]any{"buttons": bs}}, picture))
}

// pictured puts an uploaded picture (Upload's id) over an interactive
// message with buttons or a link; "" is none. WhatsApp shows no picture
// over a list or a Flow.
func pictured(m map[string]any, picture string) map[string]any {
	if picture != "" {
		m["header"] = map[string]any{"type": "image", "image": map[string]any{"id": picture}}
	}
	return m
}

// Upload gives Meta a PNG to send, and its id: Meta keeps it 30 days. It
// is how a picture that has no public address is sent.
func (c *Client) Upload(ctx context.Context, picture []byte) (string, error) {
	id, err := c.upload(ctx, picture)
	if c.Refused != nil && ctx.Err() == nil && Fault(err) {
		c.Refused(ctx, err)
	}
	return id, err
}

func (c *Client) upload(ctx context.Context, picture []byte) (string, error) {
	if c.PhoneNumberID == "" || c.Token == "" {
		return "", errors.New("whatsapp: the platform number is not configured")
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("messaging_product", "whatsapp")
	_ = w.WriteField("type", "image/png")
	part, err := w.CreatePart(textproto.MIMEHeader{"Content-Disposition": {`form-data; name="file"; filename="card.png"`}, "Content-Type": {"image/png"}})
	if err != nil {
		return "", err
	}
	_, _ = part.Write(picture)
	_ = w.Close()
	raw, err := c.postNumber(ctx, "media", w.FormDataContentType(), body.Bytes())
	if err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.ID == "" {
		return "", errors.New("whatsapp: a picture accepted without an id")
	}
	return out.ID, nil
}

// SendLink sends text with one button that opens a page (inside the window
// only): WhatsApp's call-to-action button, which stands alone, with no
// reply buttons beside it. A picture that was uploaded may go over it.
func (c *Client) SendLink(ctx context.Context, to, body string, l LinkButton, picture string) (string, error) {
	if !strings.HasPrefix(l.URL, "https://") {
		return "", errors.New("whatsapp: a link button opens an https page")
	}
	return c.send(ctx, to, "interactive", pictured(map[string]any{"type": "cta_url", "body": map[string]any{"text": clip(body, 1024)},
		"action": map[string]any{"name": "cta_url", "parameters": map[string]any{"display_text": clip(l.Title, 20), "url": l.URL}}}, picture))
}

// SendList sends text with a list of choices behind one button (inside
// the window only): at most ten rows, the words clipped to WhatsApp's
// limits.
func (c *Client) SendList(ctx context.Context, to, body string, l List) (string, error) {
	rows := l.Rows()
	if len(rows) == 0 || len(rows) > 10 {
		return "", errors.New("whatsapp: a list of one to ten rows")
	}
	var sections []any
	for _, s := range l.Sections {
		var rs []any
		for _, r := range s.Rows {
			if r.ID == "" || len(r.ID) > 200 {
				return "", errors.New("whatsapp: a list row's id must be 1-200 characters")
			}
			row := map[string]any{"id": r.ID, "title": clip(r.Title, 24)}
			if r.Description != "" {
				row["description"] = clip(r.Description, 72)
			}
			rs = append(rs, row)
		}
		sec := map[string]any{"rows": rs}
		if s.Title != "" {
			sec["title"] = clip(s.Title, 24)
		}
		sections = append(sections, sec)
	}
	return c.send(ctx, to, "interactive", map[string]any{"type": "list", "body": map[string]any{"text": clip(body, 1024)},
		"action": map[string]any{"button": clip(l.Button, 20), "sections": sections}})
}

// SendImage sends a photo by its public https link, with a caption
// (inside the window only). Meta fetches the link itself.
func (c *Client) SendImage(ctx context.Context, to, link, caption string) (string, error) {
	if !strings.HasPrefix(link, "https://") {
		return "", errors.New("whatsapp: an image is sent by its https link")
	}
	img := map[string]any{"link": link}
	if caption != "" {
		img["caption"] = clip(caption, 1024)
	}
	return c.send(ctx, to, "image", img)
}

// SendPicture sends a picture that was uploaded, with a caption (inside
// the window only).
func (c *Client) SendPicture(ctx context.Context, to, picture, caption string) (string, error) {
	img := map[string]any{"id": picture}
	if caption != "" {
		img["caption"] = clip(caption, 1024)
	}
	return c.send(ctx, to, "image", img)
}

// SendTemplate sends an approved template with its body variables and,
// for quick-reply buttons, their payloads in order.
func (c *Client) SendTemplate(ctx context.Context, to string, t Template, lang string, vars map[string]string, payloads []string) (string, error) {
	tpl, err := t.Payload(lang, vars, payloads, c.Hosts)
	if err != nil {
		return "", err
	}
	return c.send(ctx, to, "template", tpl)
}

func (c *Client) send(ctx context.Context, to, kind string, content any) (string, error) {
	return c.sendIn(ctx, to, kind, content, "")
}

// sendIn is send, quoting the message replyTo when it is not empty.
func (c *Client) sendIn(ctx context.Context, to, kind string, content any, replyTo string) (string, error) {
	id, err := c.post(ctx, to, kind, content, replyTo)
	if c.Refused != nil && ctx.Err() == nil && Fault(err) {
		c.Refused(ctx, err)
	}
	return id, err
}

func (c *Client) post(ctx context.Context, to, kind string, content any, replyTo string) (string, error) {
	if c.PhoneNumberID == "" || c.Token == "" {
		return "", errors.New("whatsapp: the platform number is not configured")
	}
	msg := map[string]any{"messaging_product": "whatsapp", "recipient_type": "individual", "to": to, "type": kind, kind: content}
	if replyTo != "" {
		msg["context"] = map[string]any{"message_id": replyTo}
	}
	body, _ := json.Marshal(msg)
	raw, err := c.postNumber(ctx, "messages", "application/json", body)
	if err != nil {
		return "", err
	}
	var out struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Messages) == 0 {
		return "", errors.New("whatsapp: accepted without a message id")
	}
	return out.Messages[0].ID, nil
}

// postNumber posts to one of the number's own addresses (messages, media).
func (c *Client) postNumber(ctx context.Context, where, contentType string, body []byte) ([]byte, error) {
	hc, err := c.client()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/"+url.PathEscape(c.PhoneNumberID)+"/"+where, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", contentType)
	resp, err := hc.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // the URL is harmless, but keep errors short
		}
		return nil, fmt.Errorf("whatsapp: sending: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode/100 != 2 {
		var e struct {
			Error *GraphError `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error != nil {
			e.Error.Status = resp.StatusCode
			return nil, e.Error
		}
		return nil, fmt.Errorf("whatsapp: Graph API answered %s", resp.Status)
	}
	return raw, nil
}

// clip shortens s to at most n runes.
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

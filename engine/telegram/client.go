// Package telegram is Taskiem's own Telegram channel beside WhatsApp
// (decision 0035, docs/telegram.md): the operator's bot, through which
// people who linked their Telegram account approve, trigger and check runs,
// and receive notifications. It is separate from the telegram@1 connector,
// which tenants use inside workflows with their own bots.
//
// This package holds the Bot API client (calls through the egress guard),
// webhook parsing and the secret check, tg: addresses, and the person-level
// records behind the channel, reached only through the taskiem_tg_*
// functions (00175). Built from Telegram's public Bot API reference.
//
// Every call is POST <base>/bot<token>/<method> with a JSON body. The
// token is part of the URL, so no error leaves this package with it.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/israel-duff/taskiem/engine/egress"
)

// DefaultAPIURL is the Bot API.
const DefaultAPIURL = "https://api.telegram.org"

// ErrBlocked: Telegram refused with 403, as when the person blocked the
// bot, deleted their account, or never started a chat with it.
var ErrBlocked = errors.New("telegram: the bot cannot write to this account (blocked or never started)")

// ErrFileTooLarge: the file is bigger than the caller takes.
var ErrFileTooLarge = errors.New("telegram: the file is too large")

// RetryAfterError is flood control (429): nothing was sent, and the call
// may go again after After (parameters.retry_after).
type RetryAfterError struct {
	After  time.Duration
	Method string
}

func (e *RetryAfterError) Error() string {
	return fmt.Sprintf("telegram: %s: flood control, retry after %s", e.Method, e.After)
}

// RetryAfterDelay is how long the engine waits before the next attempt.
func (e *RetryAfterError) RetryAfterDelay() time.Duration { return e.After }

// APIError is another refusal Telegram explained.
type APIError struct {
	Method      string
	Status      int
	Description string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("telegram: %s: %d %s", e.Method, e.Status, e.Description)
}

// InlineButton is an inline keyboard button: Data comes back as the
// callback query's data when tapped (1-64 bytes). A button with URL opens
// it instead: in the person's browser, or with WebApp as a Mini App inside
// Telegram, which hands the page Telegram's signed initData.
type InlineButton struct {
	Text, Data string
	URL        string
	WebApp     bool
}

// Client calls the Bot API as the platform bot.
type Client struct {
	// BaseURL is DefaultAPIURL unless overridden (tests).
	BaseURL string
	Token   string
	// Egress guards the calls; nil uses a default guard. HTTP, when set,
	// replaces the guarded client (tests).
	Egress *egress.Guard
	HTTP   *http.Client
	// Went, when set, is told of every message: nil when Telegram took it,
	// else why it refused for a reason of its own (engine/channelwatch).
	Went func(ctx context.Context, err error)
}

func (c *Client) base() string {
	if c.BaseURL == "" {
		return DefaultAPIURL
	}
	return strings.TrimRight(c.BaseURL, "/")
}

func (c *Client) client(purpose string, timeout time.Duration) (*http.Client, error) {
	if c.HTTP != nil {
		return c.HTTP, nil
	}
	u, err := url.Parse(c.base())
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("telegram: bad Bot API URL")
	}
	g := c.Egress
	if g == nil {
		g = &egress.Guard{}
	}
	return g.Client(egress.Policy{Tenant: "platform", Hosts: []string{u.Hostname()}, Purpose: purpose}, timeout), nil
}

// redact hides the token in err's text, keeping what it wraps.
func (c *Client) redact(err error) error {
	if err == nil || c.Token == "" || !strings.Contains(err.Error(), c.Token) {
		return err
	}
	return &redacted{msg: strings.ReplaceAll(err.Error(), c.Token, "<bot_token>"), err: err}
}

type redacted struct {
	msg string
	err error
}

func (r *redacted) Error() string { return r.msg }
func (r *redacted) Unwrap() error { return r.err }

// transport strips the request URL (which holds the token) from a
// transport error.
func transport(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

// call invokes one method and decodes "result" into out (nil: ignore it).
func (c *Client) call(ctx context.Context, method string, body map[string]any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("telegram: %s: %w", method, err)
	}
	return c.post(ctx, method, "application/json", raw, out)
}

// post is call with the body as it is sent (a photo's is a form).
func (c *Client) post(ctx context.Context, method, contentType string, raw []byte, out any) error {
	err := c.redact(c.do(ctx, method, contentType, raw, out))
	if c.Went != nil && strings.HasPrefix(method, "send") && ctx.Err() == nil && (err == nil || fault(err)) {
		c.Went(ctx, err)
	}
	return err
}

// fault reports whether Telegram's refusal is its own or the bot's, and
// not about one message or person.
func fault(err error) bool {
	var ae *APIError
	var wait *RetryAfterError
	switch {
	case errors.Is(err, ErrBlocked), errors.As(err, &wait):
		return false
	case errors.As(err, &ae):
		return ae.Status >= 500 || ae.Status == http.StatusUnauthorized || ae.Status == http.StatusNotFound
	}
	return true
}

func (c *Client) do(ctx context.Context, method, contentType string, raw []byte, out any) error {
	if c.Token == "" {
		return errors.New("telegram: the platform bot is not configured")
	}
	hc, err := c.client("telegram_platform", 15*time.Second)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/bot"+c.Token+"/"+method, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("telegram: %s: %w", method, transport(err))
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("telegram: %s: %w", method, transport(err))
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	var env struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
		Parameters  *struct {
			RetryAfter int `json:"retry_after"`
		} `json:"parameters"`
	}
	jsonErr := json.Unmarshal(data, &env)
	if resp.StatusCode/100 != 2 || !env.OK {
		desc := env.Description
		if jsonErr != nil || desc == "" {
			desc = http.StatusText(resp.StatusCode)
		}
		switch resp.StatusCode {
		case http.StatusTooManyRequests:
			after := time.Second
			if env.Parameters != nil && env.Parameters.RetryAfter > 0 {
				after = time.Duration(env.Parameters.RetryAfter) * time.Second
			}
			return &RetryAfterError{After: after, Method: method}
		case http.StatusForbidden:
			return fmt.Errorf("telegram: %s: %s: %w", method, desc, ErrBlocked)
		}
		return &APIError{Method: method, Status: resp.StatusCode, Description: desc}
	}
	if out != nil {
		if err := json.Unmarshal(env.Result, out); err != nil {
			return fmt.Errorf("telegram: %s: unreadable result: %w", method, err)
		}
	}
	return nil
}

// SendMessage sends text, its WhatsApp-style *bold* as bold entities and
// with no parse_mode, so nothing else in it is read as markup; without
// link previews, with an inline keyboard of rows when given. It returns the
// message id.
func (c *Client) SendMessage(ctx context.Context, chatID int64, text string, rows [][]InlineButton) (int64, error) {
	if strings.TrimSpace(text) == "" {
		return 0, errors.New("telegram: sendMessage: empty text")
	}
	// WhatsApp-style *bold* becomes bold entities (format.go).
	plain, ents := Bold(text)
	plain = clip(plain, 4096)
	body := map[string]any{"chat_id": chatID, "text": plain, "link_preview_options": map[string]any{"is_disabled": true}}
	if ents = clipEntities(ents, 4095); len(ents) > 0 {
		body["entities"] = ents
	}
	if len(rows) > 0 {
		kb, err := keyboard(rows)
		if err != nil {
			return 0, fmt.Errorf("telegram: sendMessage: %w", err)
		}
		body["reply_markup"] = kb
	}
	var m struct {
		MessageID int64 `json:"message_id"`
	}
	if err := c.call(ctx, "sendMessage", body, &m); err != nil {
		return 0, err
	}
	if m.MessageID == 0 {
		return 0, errors.New("telegram: sendMessage: accepted without a message id")
	}
	return m.MessageID, nil
}

// AskContact sends text with a one-time keyboard holding one button that
// shares the person's own phone number (request_contact): Telegram sends
// the number registered to the account, which a bot cannot see otherwise.
func (c *Client) AskContact(ctx context.Context, chatID int64, text, button string) error {
	plain, _ := Bold(text)
	body := map[string]any{"chat_id": chatID, "text": clip(plain, 4096), "reply_markup": map[string]any{
		"keyboard": [][]any{{map[string]any{"text": button, "request_contact": true}}}, "one_time_keyboard": true, "resize_keyboard": true}}
	return c.call(ctx, "sendMessage", body, nil)
}

// SendClearing sends text and takes away a keyboard sent with AskContact.
func (c *Client) SendClearing(ctx context.Context, chatID int64, text string) error {
	plain, _ := Bold(text)
	return c.call(ctx, "sendMessage", map[string]any{"chat_id": chatID, "text": clip(plain, 4096),
		"reply_markup": map[string]any{"remove_keyboard": true}}, nil)
}

// SendPhoto sends a photo by its public https URL (Telegram fetches it)
// with a caption, its *bold* as entities as in SendMessage, and an inline
// keyboard of rows when given. It returns the message id.
func (c *Client) SendPhoto(ctx context.Context, chatID int64, photoURL, caption string, rows [][]InlineButton) (int64, error) {
	if !strings.HasPrefix(photoURL, "https://") {
		return 0, errors.New("telegram: sendPhoto: a photo is sent by its https URL")
	}
	body := map[string]any{"chat_id": chatID, "photo": photoURL}
	if strings.TrimSpace(caption) != "" {
		plain, ents := Bold(caption)
		body["caption"] = clip(plain, 1024)
		if ents = clipEntities(ents, 1023); len(ents) > 0 {
			body["caption_entities"] = ents
		}
	}
	if len(rows) > 0 {
		kb, err := keyboard(rows)
		if err != nil {
			return 0, fmt.Errorf("telegram: sendPhoto: %w", err)
		}
		body["reply_markup"] = kb
	}
	var m struct {
		MessageID int64 `json:"message_id"`
	}
	if err := c.call(ctx, "sendPhoto", body, &m); err != nil {
		return 0, err
	}
	if m.MessageID == 0 {
		return 0, errors.New("telegram: sendPhoto: accepted without a message id")
	}
	return m.MessageID, nil
}

// SendPhotoFile sends a PNG picture's own bytes, for one that is at no
// public address (a card drawn for this person alone), with a caption and
// rows as in SendPhoto.
func (c *Client) SendPhotoFile(ctx context.Context, chatID int64, png []byte, caption string, rows [][]InlineButton) (int64, error) {
	if len(png) == 0 {
		return 0, errors.New("telegram: sendPhoto: no picture")
	}
	fields := map[string]string{"chat_id": strconv.FormatInt(chatID, 10)}
	inJSON := func(name string, v any) error {
		b, err := json.Marshal(v)
		fields[name] = string(b)
		return err
	}
	if strings.TrimSpace(caption) != "" {
		plain, ents := Bold(caption)
		fields["caption"] = clip(plain, 1024)
		if ents = clipEntities(ents, 1023); len(ents) > 0 {
			if err := inJSON("caption_entities", ents); err != nil {
				return 0, fmt.Errorf("telegram: sendPhoto: %w", err)
			}
		}
	}
	if len(rows) > 0 {
		kb, err := keyboard(rows)
		if err == nil {
			err = inJSON("reply_markup", kb)
		}
		if err != nil {
			return 0, fmt.Errorf("telegram: sendPhoto: %w", err)
		}
	}
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := form.WriteField(k, v); err != nil {
			return 0, fmt.Errorf("telegram: sendPhoto: %w", err)
		}
	}
	part, err := form.CreateFormFile("photo", "card.png")
	if err == nil {
		_, err = part.Write(png)
	}
	if err == nil {
		err = form.Close()
	}
	if err != nil {
		return 0, fmt.Errorf("telegram: sendPhoto: %w", err)
	}
	var m struct {
		MessageID int64 `json:"message_id"`
	}
	if err := c.post(ctx, "sendPhoto", form.FormDataContentType(), buf.Bytes(), &m); err != nil {
		return 0, err
	}
	if m.MessageID == 0 {
		return 0, errors.New("telegram: sendPhoto: accepted without a message id")
	}
	return m.MessageID, nil
}

// SendContact sends a phone number as a contact, which the person can call
// from the chat (an inline button cannot hold a tel: link).
func (c *Client) SendContact(ctx context.Context, chatID int64, phone, name string) error {
	return c.call(ctx, "sendContact", map[string]any{"chat_id": chatID, "phone_number": phone, "first_name": clip(name, 64)}, nil)
}

// DeleteMessage takes a message out of a private chat, the person's own
// too, within the 48 hours Telegram allows.
func (c *Client) DeleteMessage(ctx context.Context, chatID, messageID int64) error {
	return c.call(ctx, "deleteMessage", map[string]any{"chat_id": chatID, "message_id": messageID}, nil)
}

// SetMenuButton puts a button beside the box of one private chat that opens
// a page inside Telegram; with no url, the usual one is back.
func (c *Client) SetMenuButton(ctx context.Context, chatID int64, text, url string) error {
	button := map[string]any{"type": "default"}
	if url != "" {
		if !strings.HasPrefix(url, "https://") {
			return errors.New("telegram: setChatMenuButton: a page is opened by its https URL")
		}
		button = map[string]any{"type": "web_app", "text": text, "web_app": map[string]string{"url": url}}
	}
	return c.call(ctx, "setChatMenuButton", map[string]any{"chat_id": chatID, "menu_button": button}, nil)
}

// keyboard is an inline keyboard's reply_markup.
func keyboard(rows [][]InlineButton) (map[string]any, error) {
	kb := make([][]map[string]any, 0, len(rows))
	for _, r := range rows {
		row := make([]map[string]any, 0, len(r))
		for _, b := range r {
			switch {
			case b.URL != "" && b.Text != "" && strings.HasPrefix(b.URL, "https://"):
				if b.WebApp {
					row = append(row, map[string]any{"text": b.Text, "web_app": map[string]string{"url": b.URL}})
				} else {
					row = append(row, map[string]any{"text": b.Text, "url": b.URL})
				}
				continue
			case b.Data == "" || len(b.Data) > 64 || b.Text == "":
				return nil, errors.New("a button needs text and 1-64 bytes of data, or an https link")
			}
			row = append(row, map[string]any{"text": b.Text, "callback_data": b.Data})
		}
		kb = append(kb, row)
	}
	return map[string]any{"inline_keyboard": kb}, nil
}

// EditMessageText changes a sent message's words in place (editMessageText),
// its *bold* as entities as in SendMessage, with rows as its inline keyboard
// (none: the keyboard is taken away). Words already as given are fine.
func (c *Client) EditMessageText(ctx context.Context, chatID, messageID int64, text string, rows [][]InlineButton) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("telegram: editMessageText: empty text")
	}
	plain, ents := Bold(text)
	body := map[string]any{"chat_id": chatID, "message_id": messageID, "text": clip(plain, 4096), "link_preview_options": map[string]any{"is_disabled": true}}
	if ents = clipEntities(ents, 4095); len(ents) > 0 {
		body["entities"] = ents
	}
	if err := withKeyboard(body, rows); err != nil {
		return fmt.Errorf("telegram: editMessageText: %w", err)
	}
	return notModified(c.call(ctx, "editMessageText", body, nil))
}

// EditMessageCaption changes a sent photo's caption in place
// (editMessageCaption), with rows as in EditMessageText.
func (c *Client) EditMessageCaption(ctx context.Context, chatID, messageID int64, caption string, rows [][]InlineButton) error {
	plain, ents := Bold(caption)
	body := map[string]any{"chat_id": chatID, "message_id": messageID, "caption": clip(plain, 1024)}
	if ents = clipEntities(ents, 1023); len(ents) > 0 {
		body["caption_entities"] = ents
	}
	if err := withKeyboard(body, rows); err != nil {
		return fmt.Errorf("telegram: editMessageCaption: %w", err)
	}
	return notModified(c.call(ctx, "editMessageCaption", body, nil))
}

// withKeyboard sets an edit's inline keyboard to rows, when there are any
// (an edit without one takes the keyboard away).
func withKeyboard(body map[string]any, rows [][]InlineButton) error {
	if len(rows) == 0 {
		return nil
	}
	kb, err := keyboard(rows)
	if err != nil {
		return err
	}
	body["reply_markup"] = kb
	return nil
}

// notModified is nil for Telegram's "message is not modified" (the words
// were already so), else err.
func notModified(err error) error {
	var ae *APIError
	if errors.As(err, &ae) && ae.Status == http.StatusBadRequest && strings.Contains(ae.Description, "message is not modified") {
		return nil
	}
	return err
}

// RemoveKeyboard takes the inline keyboard off a sent message, so a
// decision cannot be tapped twice. A message already without one is fine.
func (c *Client) RemoveKeyboard(ctx context.Context, chatID, messageID int64) error {
	err := c.call(ctx, "editMessageReplyMarkup", map[string]any{"chat_id": chatID, "message_id": messageID,
		"reply_markup": map[string]any{"inline_keyboard": [][]any{}}}, nil)
	var ae *APIError
	if errors.As(err, &ae) && ae.Status == http.StatusBadRequest && strings.Contains(ae.Description, "message is not modified") {
		return nil
	}
	return err
}

// AnswerCallback stops the button's spinner, showing text (at most 200
// characters) when not empty.
func (c *Client) AnswerCallback(ctx context.Context, callbackID, text string) error {
	body := map[string]any{"callback_query_id": callbackID}
	if text != "" {
		body["text"] = clip(text, 200)
	}
	return c.call(ctx, "answerCallbackQuery", body, nil)
}

// FileInfo looks a file id up (getFile): the path to download it from,
// valid for an hour, and its size (0 when not reported).
func (c *Client) FileInfo(ctx context.Context, fileID string) (string, int64, error) {
	if fileID == "" {
		return "", 0, errors.New("telegram: getFile: no file id")
	}
	var f struct {
		Path string `json:"file_path"`
		Size int64  `json:"file_size"`
	}
	if err := c.call(ctx, "getFile", map[string]any{"file_id": fileID}, &f); err != nil {
		return "", 0, err
	}
	if f.Path == "" {
		return "", 0, errors.New("telegram: getFile: no file path (the file may be over 20 MB)")
	}
	return f.Path, f.Size, nil
}

// Download fetches a file by its getFile path, refusing one larger than
// max bytes.
func (c *Client) Download(ctx context.Context, path string, max int64) ([]byte, error) {
	data, err := c.download(ctx, path, max)
	return data, c.redact(err)
}

func (c *Client) download(ctx context.Context, path string, max int64) ([]byte, error) {
	if c.Token == "" {
		return nil, errors.New("telegram: the platform bot is not configured")
	}
	if path == "" || strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#\\") || strings.Contains(path, "..") {
		return nil, errors.New("telegram: bad file path")
	}
	hc, err := c.client("telegram_media", 30*time.Second)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base()+"/file/bot"+c.Token+"/"+path, nil)
	if err != nil {
		return nil, fmt.Errorf("telegram: file download: %w", transport(err))
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("telegram: file download: %w", transport(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("telegram: file download answered %d", resp.StatusCode)
	}
	if resp.ContentLength > max {
		return nil, ErrFileTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, fmt.Errorf("telegram: file download: %w", transport(err))
	}
	if int64(len(data)) > max {
		return nil, ErrFileTooLarge
	}
	return data, nil
}

// SetWebhook points the bot's updates at webhookURL, sent with secret in
// SecretHeader: messages and callback queries only. Pending updates are
// kept.
func (c *Client) SetWebhook(ctx context.Context, webhookURL, secret string) error {
	return c.call(ctx, "setWebhook", map[string]any{"url": webhookURL, "secret_token": secret,
		"allowed_updates": []string{"message", "callback_query"}, "drop_pending_updates": false}, nil)
}

// Health asks whether the bot's token works and whether its updates reach
// us: note is what Telegram says of an update it could not hand over lately.
func (c *Client) Health(ctx context.Context, now time.Time) (note string, err error) {
	var in struct {
		URL       string `json:"url"`
		Pending   int    `json:"pending_update_count"`
		LastError int64  `json:"last_error_date"`
	}
	if err := c.call(ctx, "getWebhookInfo", map[string]any{}, &in); err != nil {
		return "", err
	}
	if in.URL == "" {
		return "", errors.New("telegram: the bot has no webhook, so no message reaches Taskiem")
	}
	if in.Pending > 0 && in.LastError > 0 && now.Sub(time.Unix(in.LastError, 0)) < 10*time.Minute {
		return "messages wait at Telegram, which cannot reach Taskiem", nil
	}
	return "", nil
}

// GetMe is the bot's username (checks the token).
func (c *Client) GetMe(ctx context.Context) (string, error) {
	var me struct {
		Username string `json:"username"`
	}
	if err := c.call(ctx, "getMe", map[string]any{}, &me); err != nil {
		return "", err
	}
	return me.Username, nil
}

// clip shortens s to at most n UTF-16 code units (how Telegram counts).
func clip(s string, n int) string {
	units := 0
	for _, r := range s {
		units += utf16.RuneLen(r)
	}
	if units <= n {
		return s
	}
	var b strings.Builder
	units = 0
	for _, r := range s {
		l := utf16.RuneLen(r)
		if units+l > n-1 {
			break
		}
		units += l
		b.WriteRune(r)
	}
	return b.String() + "…"
}

// formatID renders a message id.
func formatID(id int64) string { return strconv.FormatInt(id, 10) }

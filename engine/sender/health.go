package sender

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/costs"
)

// Balance is what is left with an SMS provider, for the texts to come.
type Balance struct {
	Amount   float64
	Currency string
}

// Accounted is an SMS provider that says what is left with it. Asking proves
// as well that it answers and that the key still works.
type Accounted interface {
	SMSProvider
	Balance(ctx context.Context) (Balance, error)
}

// Balance reads Termii's /api/get-balance.
func (t *Termii) Balance(ctx context.Context) (Balance, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(t.BaseURL, "/")+"/api/get-balance?"+url.Values{"api_key": {t.APIKey}}.Encode(), nil)
	if err != nil {
		return Balance{}, errors.New("termii: a bad address")
	}
	var out struct {
		Balance  json.Number `json:"balance"`
		Currency string      `json:"currency"`
	}
	if err := ask(t.HTTP, req, &out); err != nil {
		return Balance{}, fmt.Errorf("termii: %w", err)
	}
	n, err := out.Balance.Float64()
	if err != nil {
		return Balance{}, errors.New("termii: it did not say what is left")
	}
	return Balance{Amount: n, Currency: strings.ToUpper(clip(out.Currency))}, nil
}

// Balance reads Africa's Talking's /version1/user, which has it as
// "NGN 1785.50".
func (a *AfricasTalking) Balance(ctx context.Context) (Balance, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(a.BaseURL, "/")+"/version1/user?"+url.Values{"username": {a.Username}}.Encode(), nil)
	if err != nil {
		return Balance{}, errors.New("africastalking: a bad address")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("apiKey", a.APIKey)
	var out struct {
		UserData struct {
			Balance string `json:"balance"`
		} `json:"UserData"`
	}
	if err := ask(a.HTTP, req, &out); err != nil {
		return Balance{}, fmt.Errorf("africastalking: %w", err)
	}
	currency, amount, _ := strings.Cut(strings.TrimSpace(out.UserData.Balance), " ")
	n, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(amount), ",", ""), 64)
	if err != nil {
		return Balance{}, errors.New("africastalking: it did not say what is left")
	}
	return Balance{Amount: n, Currency: strings.ToUpper(clip(currency))}, nil
}

// ask reads a provider's JSON answer. No error has the request's address,
// which may hold the key.
func ask(c *http.Client, req *http.Request, into any) error {
	status, raw, err := do(c, req)
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	switch {
	case err != nil:
		return err
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fmt.Errorf("it refused our key (%d)", status)
	case status != http.StatusOK && status != http.StatusCreated:
		return fmt.Errorf("it answered %d", status)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return errors.New("it answered something we cannot read")
	}
	return nil
}

// WatchSMS is p, saying of each message whether the provider took it.
func WatchSMS(p SMSProvider, rec *channelwatch.Recorder) SMSProvider {
	return watchedSMS{p, rec}
}

type watchedSMS struct {
	SMSProvider
	rec *channelwatch.Recorder
}

func (w watchedSMS) Send(ctx context.Context, to, text string) (string, error) {
	ref, err := w.SMSProvider.Send(ctx, to, text)
	if ctx.Err() == nil && !errors.Is(err, ErrRecipient) {
		w.rec.Sent(ctx, "sms_"+w.Name(), err)
	}
	return ref, err
}

// CountSMS is p, counting what each message costs Taskiem.
func CountSMS(p SMSProvider, rec *costs.Recorder) SMSProvider {
	return countedSMS{p, rec}
}

type countedSMS struct {
	SMSProvider
	rec *costs.Recorder
}

func (c countedSMS) Send(ctx context.Context, to, text string) (string, error) {
	ref, err := c.SMSProvider.Send(ctx, to, text)
	c.rec.Text(ctx, c.Name(), to, Segments(text), err)
	return ref, err
}

// WatchMail is m, saying of each email whether the mail server took it.
func WatchMail(m alerts.Mailer, rec *channelwatch.Recorder) alerts.Mailer {
	return watchedMail{m, rec}
}

type watchedMail struct {
	alerts.Mailer
	rec *channelwatch.Recorder
}

func (w watchedMail) Send(ctx context.Context, from string, to []string, msg []byte) error {
	err := w.Mailer.Send(ctx, from, to, msg)
	var re *alerts.RecipientError
	if ctx.Err() == nil && !errors.As(err, &re) {
		w.rec.Sent(ctx, channelwatch.Email, err)
	}
	return err
}

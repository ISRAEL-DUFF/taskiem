package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What the api role asks each channel that is set up, every two minutes
// (engine/channelwatch, docs/runbooks/message-channels.md). Nothing is sent
// to anyone.
func (e *engine) channelChecks(log *slog.Logger) ([]channelwatch.Check, error) {
	var out []channelwatch.Check
	if e.wa != nil {
		out = append(out, channelwatch.Check{Channel: channelwatch.WhatsApp, Ask: func(ctx context.Context) (channelwatch.Found, error) {
			h, err := e.wa.Client.Health(ctx)
			if err != nil {
				return channelwatch.Found{}, err
			}
			note := h.Note()
			if note == "" {
				list, err := e.wa.TemplateStatuses(ctx)
				if err != nil {
					log.Warn("message channels: reading the templates", "err", err)
				}
				note = whatsapp.TemplatesNote(e.wa.WABA, list)
			}
			return channelwatch.Found{Note: note}, nil
		}})
	}
	for _, p := range e.cfg.Messages.smsProviders(log) {
		a, ok := p.(sender.Accounted)
		if !ok {
			continue
		}
		out = append(out, channelwatch.Check{Channel: "sms_" + p.Name(), Ask: func(ctx context.Context) (channelwatch.Found, error) {
			b, err := a.Balance(ctx)
			if err != nil {
				return channelwatch.Found{}, err
			}
			return channelwatch.Found{Balance: &b.Amount, Currency: b.Currency, Low: b.Amount < e.cfg.Messages.LowBalance}, nil
		}})
	}
	if e.cfg.SMTPURL != "" {
		m, err := alerts.NewSMTPMailer(e.cfg.SMTPURL)
		if err != nil {
			return nil, err
		}
		out = append(out, channelwatch.Check{Channel: channelwatch.Email, Ask: func(ctx context.Context) (channelwatch.Found, error) {
			return channelwatch.Found{}, m.Check(ctx)
		}})
	}
	if e.tg != nil {
		out = append(out, channelwatch.Check{Channel: channelwatch.Telegram, Ask: func(ctx context.Context) (channelwatch.Found, error) {
			note, err := e.tg.Client.Health(ctx, time.Now())
			return channelwatch.Found{Note: note}, err
		}})
	}
	if e.cfg.SlackSigningSecret != "" {
		base := e.cfg.Connectors.SlackURL
		if base == "" {
			base = "https://slack.com/api"
		}
		c := providerClient(base, "slack_health", log)
		out = append(out, channelwatch.Check{Channel: channelwatch.Slack, Ask: func(ctx context.Context) (channelwatch.Found, error) {
			return channelwatch.Found{}, askSlack(ctx, c, base)
		}})
	}
	return out, nil
}

// watchedSMS are the SMS providers, each saying whether it takes messages.
func (e *engine) watchedSMS(log *slog.Logger) []sender.SMSProvider {
	list := e.cfg.Messages.smsProviders(log)
	for i, p := range list {
		list[i] = sender.CountSMS(sender.WatchSMS(p, e.channels), e.costs)
	}
	return list
}

// askSlack calls Slack's api.test, which needs no workspace's token.
func askSlack(ctx context.Context, c *http.Client, base string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/api.test", nil)
	if err != nil {
		return err
	}
	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("slack: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out struct {
		OK bool `json:"ok"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil || resp.StatusCode != http.StatusOK || !out.OK {
		return fmt.Errorf("slack: it answered %d", resp.StatusCode)
	}
	return nil
}

// mailInCheckEvery is how often the mail server asks itself.
const mailInCheckEvery = 2 * time.Minute

// watchMailIn has the mail server say that it takes calls: it rings itself,
// as another mail server would, and hears its greeting. When its process is
// gone, nobody says so, which raises the alarm as well.
func watchMailIn(ctx context.Context, pool *pgxpool.Pool, at net.Addr, log *slog.Logger) {
	addr := at.String()
	if ap, err := netip.ParseAddrPort(addr); err == nil && ap.Addr().IsUnspecified() {
		addr = netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), ap.Port()).String()
	}
	for {
		var why *string
		if err := ringMail(ctx, addr); err != nil {
			w := pii.Redact(err.Error())
			why = &w
		}
		if ctx.Err() != nil {
			return
		}
		if _, err := pool.Exec(ctx, `SELECT taskiem_mail_in_checked($1)`, why); err != nil && ctx.Err() == nil {
			log.Warn("mail: writing down that it answers", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(mailInCheckEvery):
		}
	}
}

func ringMail(ctx context.Context, addr string) error {
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	hello := make([]byte, 3)
	if _, err := io.ReadFull(conn, hello); err != nil {
		return err
	}
	if string(hello) != "220" {
		return errors.New("the mail server does not greet: " + string(hello))
	}
	_, _ = conn.Write([]byte("QUIT\r\n"))
	return nil
}

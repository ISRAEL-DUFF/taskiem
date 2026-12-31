package telegram_test

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	ctx := context.Background()
	c, bot := client(t)
	if _, err := c.Health(ctx, time.Now()); err == nil || !strings.Contains(err.Error(), "no webhook") {
		t.Errorf("without a webhook: %v", err)
	}
	bot.SetWebhookURL("https://taskiem.test/channels/telegram")
	if note, err := c.Health(ctx, time.Now()); err != nil || note != "" {
		t.Errorf("healthy: %q %v", note, err)
	}
	c.Token = "1:madeup"
	_, err := c.Health(ctx, time.Now())
	if err == nil || strings.Contains(err.Error(), "madeup") {
		t.Errorf("a token that ended: %v", err)
	}
}

// Went hears of messages Telegram took, and of those it refused for a
// reason of its own; not of a person who blocked the bot, or of a check.
func TestWent(t *testing.T) {
	ctx := context.Background()
	c, bot := client(t)
	var heard []error
	c.Went = func(_ context.Context, err error) { heard = append(heard, err) }
	if _, err := c.GetMe(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendMessage(ctx, 777, "Hello", nil); err != nil {
		t.Fatal(err)
	}
	if len(heard) != 1 || heard[0] != nil {
		t.Fatalf("sent: %v", heard)
	}
	bot.Block(778, true)
	if _, err := c.SendMessage(ctx, 778, "Hello", nil); err == nil || len(heard) != 1 {
		t.Errorf("blocked: %v %v", err, heard)
	}
	c.Token = "1:madeup"
	if _, err := c.SendMessage(ctx, 777, "Hello", nil); err == nil || len(heard) != 2 || heard[1] == nil {
		t.Errorf("a token that ended: %v %v", err, heard)
	}
}

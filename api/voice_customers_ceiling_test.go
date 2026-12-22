package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/voice"
)

// People with no account send voice notes to a business's number, and
// putting each in words costs the business. They are put in words only
// up to the business's daily ceiling for its customers
// (customer_voice_daily_minutes), and only so many of one conversation's
// a day. Past either a note is kept for staff to play and not put in
// words, the owner sees the ceiling was reached, and the business's own
// people's voice commands are read as before.
func TestCustomersVoiceNotesSpendOnlyTheirShare(t *testing.T) {
	ctx := context.Background()
	w := newCustomerVoiceWorld(t)
	owner := w.owner
	limits := func(values map[string]any) {
		t.Helper()
		if err := w.env.Store.SetLimits(ctx, w.biz, values, "test"); err != nil {
			t.Fatal(err)
		}
		w.env.Store.ForgetLimits(w.biz)
	}
	// Three minutes a month for everyone, two a day for customers.
	limits(map[string]any{"voice_minutes_monthly": 3, "customer_voice_daily_minutes": 2})
	states := func() (worded, kept int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE state <> 'not_worded'), count(*) FILTER (WHERE state = 'not_worded' AND audio_path IS NOT NULL)
			FROM customer_said WHERE tenant_id = $1 AND voice`, w.biz).Scan(&worded, &kept); err != nil {
			t.Fatal(err)
		}
		return worded, kept
	}
	// One stranger: 50, 51 and 52 seconds. Two fit in the day's two
	// minutes; the third is kept and not put in words.
	const stranger = "+2348031119999"
	for i := range 3 {
		w.note(t, stranger, 50+i, fmt.Sprintf("hello hello %d", i))
	}
	if worded, kept := states(); worded != 2 || kept != 1 {
		t.Errorf("%d notes put in words and %d kept to play, want 2 and 1", worded, kept)
	}
	// Another customer's note the same day is kept too.
	w.note(t, "+2348031118888", 30, "and me")
	if worded, kept := states(); worded != 2 || kept != 2 {
		t.Errorf("after another customer's note: %d put in words and %d kept, want 2 and 2", worded, kept)
	}
	// The owner's own voice command, of 20 seconds, is still read: the
	// customers spent 101 seconds of the month's 180, not all of it.
	code, got := owner.voiceSay(t, uuid.New(), voice.TestOgg(20, 42), time.Now())
	if reason, _ := got["reason"].(string); code != 202 || strings.Contains(reason, "voice") {
		t.Errorf("the owner's own voice command after the customers' day was spent: %d state=%v reason=%q", code, got["state"], reason)
	}
	lim := owner.must(200, "GET", "/v1/limits", nil)
	if got := lim["limits"].(map[string]any)["customer_voice_daily_minutes"]; got != float64(2) {
		t.Errorf("the owner sees a ceiling of %v minutes, want 2", got)
	}
	if got := lim["usage"].(map[string]any)["customer_voice_seconds_today"]; got != float64(101) {
		t.Errorf("the owner sees %v seconds of customers' voice today, want 101", got)
	}
	if hits := toJSON(lim["recent_hits"]); !strings.Contains(hits, `"limit":"customer_voice_daily_minutes"`) {
		t.Errorf("the owner is not told the ceiling was reached: %s", hits)
	}
}

// One conversation has only so many of its voice notes put in words a
// day, however short, so one number cannot take the whole of the
// customers' day. Another customer's are still put in words.
func TestOneConversationsVoiceNotesAreCountedByTheDay(t *testing.T) {
	ctx := context.Background()
	w := newCustomerVoiceWorld(t)
	if err := w.env.Store.SetLimits(ctx, w.biz, map[string]any{"customer_voice_daily_minutes": 60}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(w.biz)
	const stranger = "+2348031119999"
	for i := range runtime.CustomerVoiceNotesPerDay + 2 {
		w.note(t, stranger, 3+i, fmt.Sprintf("short note %d", i))
	}
	var worded, kept int
	count := func() {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE state <> 'not_worded'), count(*) FILTER (WHERE state = 'not_worded') FROM customer_said WHERE tenant_id = $1 AND voice`, w.biz).Scan(&worded, &kept); err != nil {
			t.Fatal(err)
		}
	}
	if count(); worded != runtime.CustomerVoiceNotesPerDay || kept != 2 {
		t.Errorf("%d of one conversation's notes put in words and %d kept, want %d and 2", worded, kept, runtime.CustomerVoiceNotesPerDay)
	}
	w.note(t, "+2348031118888", 30, "from someone else")
	if count(); worded != runtime.CustomerVoiceNotesPerDay+1 {
		t.Errorf("another customer's note was not put in words: %d", worded)
	}
}

// Whatever the daily ceiling, customers' voice notes take at most three
// quarters of the month's voice minutes: the rest is the business's own
// people's.
func TestCustomersVoiceNotesLeaveTheBusinessPartOfTheMonth(t *testing.T) {
	ctx := context.Background()
	w := newCustomerVoiceWorld(t)
	// Two minutes a month, and a daily ceiling for customers far above it.
	if err := w.env.Store.SetLimits(ctx, w.biz, map[string]any{"voice_minutes_monthly": 2, "customer_voice_daily_minutes": 60}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(w.biz)
	w.note(t, "+2348031119999", 50, "first")
	w.note(t, "+2348031118888", 45, "second") // 95 seconds is over 90, three quarters of 120
	var worded, kept int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE state <> 'not_worded'), count(*) FILTER (WHERE state = 'not_worded') FROM customer_said WHERE tenant_id = $1 AND voice`, w.biz).Scan(&worded, &kept); err != nil {
		t.Fatal(err)
	}
	if worded != 1 || kept != 1 {
		t.Errorf("%d notes put in words and %d kept, want 1 and 1", worded, kept)
	}
	code, got := w.owner.voiceSay(t, uuid.New(), voice.TestOgg(30, 42), time.Now())
	if reason, _ := got["reason"].(string); code != 202 || strings.Contains(reason, "voice") {
		t.Errorf("the owner's own voice command: %d state=%v reason=%q", code, got["state"], reason)
	}
}

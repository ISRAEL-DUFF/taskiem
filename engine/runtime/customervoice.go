package runtime

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Customers' voice notes and the business's voice minutes. A customer
// has no account: anyone who can send a voice note to a business's number
// has it put in words, and the business pays for that. So customers'
// notes are put in words within three bounds, as their messages are read
// by the model (customerai.go), all counted in the database:
//
//   - a conversation (one customer at one of the business's numbers) has
//     CustomerVoiceNotesPerDay of its notes put in words per UTC day;
//   - a business has customer_voice_daily_minutes for all its customers
//     per UTC day (Limits.CustomerVoiceDailyMinutes);
//   - the month's voice minutes, as every recording.
//
// Past any of them the note is kept for staff to play and not put in
// words. The business's own people's voice is held to the month alone.

// CustomerVoiceNotesPerDay is how many of one conversation's voice notes
// are put in words per UTC day: enough for a customer or a parent who
// asks several things by voice in a day, and a bound on one number.
const CustomerVoiceNotesPerDay = 10

// DefaultCustomerVoiceDailyMinutes is the platform's default for the
// minutes of customers' voice notes put in words per UTC day: a fortieth
// of the default month, as customers' AI is.
const DefaultCustomerVoiceDailyMinutes = 8

// What held a customer's voice note back (CountCustomerVoiceTx).
const (
	CustomerVoiceHeldConversation = "conversation"
	CustomerVoiceHeldDay          = "customer_voice_daily_minutes"
)

// customerVoiceDaily is a business's daily ceiling for its customers'
// voice: the platform default when none is set, so that no value takes it
// away.
func customerVoiceDaily(minutes int) int {
	if minutes <= 0 {
		return DefaultCustomerVoiceDailyMinutes
	}
	return minutes
}

// CustomerVoiceSecondsToday is the seconds of a business's customers'
// voice notes put in words this UTC day.
func CustomerVoiceSecondsToday(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int64, error) {
	var n int64
	err := tx.QueryRow(ctx, `SELECT COALESCE(sum(seconds), 0)::bigint FROM customer_voice_heard WHERE tenant_id = $1 AND day = (now() AT TIME ZONE 'UTC')::date`, tenant).Scan(&n)
	return n, err
}

// CountCustomerVoiceTx counts a customer's voice note of seconds in
// conversation against the bounds above, before it is put in words.
// daily is the business's ceiling in minutes (0: the platform default).
// held names the bound that keeps the note from being put in words (""
// when it may be); nothing is counted then. The caller holds the
// business's voice allowance in tx, so notes arriving at once see each
// other.
func CountCustomerVoiceTx(ctx context.Context, tx pgx.Tx, tenant, conversation uuid.UUID, seconds, daily int) (held string, err error) {
	var notes int
	switch err := tx.QueryRow(ctx, `SELECT notes FROM customer_voice_heard WHERE tenant_id = $1 AND conversation_id = $2 AND day = (now() AT TIME ZONE 'UTC')::date`,
		tenant, conversation).Scan(&notes); {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return "", err
	}
	if notes >= CustomerVoiceNotesPerDay {
		return CustomerVoiceHeldConversation, nil
	}
	used, err := CustomerVoiceSecondsToday(ctx, tx, tenant)
	if err != nil {
		return "", err
	}
	if used+int64(seconds) > int64(customerVoiceDaily(daily))*60 {
		return CustomerVoiceHeldDay, nil
	}
	// Earlier days' counts are of no more use.
	if _, err := tx.Exec(ctx, `DELETE FROM customer_voice_heard WHERE tenant_id = $1 AND day < (now() AT TIME ZONE 'UTC')::date`, tenant); err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO customer_voice_heard (tenant_id, conversation_id, day, notes, seconds) VALUES ($1, $2, (now() AT TIME ZONE 'UTC')::date, 1, $3)
		ON CONFLICT (tenant_id, conversation_id, day) DO UPDATE SET notes = customer_voice_heard.notes + 1, seconds = customer_voice_heard.seconds + $3`, tenant, conversation, seconds)
	return "", err
}

package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// The phone of someone a person chats with is theirs to show. The
// database's own reader of it (taskiem_people_phone) answers only when
// its owner chose to show their number, accepted the chat and neither
// has blocked the other, whoever calls it: having a chat with someone is
// not enough.
func TestPeoplePhoneIsReadOnlyWhenItsOwnerShowsIt(t *testing.T) {
	ctx := context.Background()
	w := newPeopleWorld(t)
	ada, adaID := w.person(t, "+2348031120191", "Ada Obi")
	_, bolaID := w.person(t, "+2348031120192", "Bola Ade")
	send(t, ada, chatWith(t, ada, bolaID), "Hi Bola")
	phone := func(viewer, peer uuid.UUID) string {
		t.Helper()
		var got *string
		if err := db.InPersonTx(ctx, w.env.DB.App, viewer, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT taskiem_people_phone($1)`, peer).Scan(&got)
		}); err != nil {
			t.Fatal(err)
		}
		if got == nil {
			return ""
		}
		return *got
	}
	admin := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	if got := phone(adaID, bolaID); got != "" {
		t.Errorf("Bola has not chosen to show her number, and Ada read %q", got)
	}
	admin(`INSERT INTO person_privacy (person_id, show_number) VALUES ($1, true) ON CONFLICT (person_id) DO UPDATE SET show_number = true`, bolaID)
	// Shown to someone she chats with: not yet, while Ada's chat is a
	// request Bola has not accepted.
	if got := phone(adaID, bolaID); got != "" {
		t.Errorf("Bola has not accepted Ada's chat, and Ada read %q", got)
	}
	admin(`UPDATE people_chats SET accepted_at = now() WHERE person_id = $1 AND peer_id = $2`, bolaID, adaID)
	if got := phone(adaID, bolaID); got != "+2348031120192" {
		t.Errorf("Bola shows her number, and Ada read %q", got)
	}
	// Either one's block hides it.
	admin(`INSERT INTO people_blocks (person_id, blocked_id) VALUES ($1, $2)`, bolaID, adaID)
	if got := phone(adaID, bolaID); got != "" {
		t.Errorf("Bola blocked Ada, and Ada read %q", got)
	}
	admin(`DELETE FROM people_blocks`)
	admin(`INSERT INTO people_blocks (person_id, blocked_id) VALUES ($1, $2)`, adaID, bolaID)
	if got := phone(adaID, bolaID); got != "" {
		t.Errorf("Ada blocked Bola, and Ada read %q", got)
	}
	admin(`DELETE FROM people_blocks`)
	// A suspended account's number is not read.
	admin(`UPDATE person_profiles SET suspended = true WHERE person_id = $1`, bolaID)
	if got := phone(adaID, bolaID); got != "" {
		t.Errorf("Bola's account is suspended, and Ada read %q", got)
	}
}

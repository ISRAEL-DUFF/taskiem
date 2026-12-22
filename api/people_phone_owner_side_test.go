package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// A person who shows their number shows it to someone they chat with or
// added. Opening a chat with them is neither: until they accept it or
// add the other person, the database answers no number, as the API
// answers none. Once they do, both answer it.
func TestAPersonsNumberIsNotReadByOpeningAChatWithThem(t *testing.T) {
	for name, bolaAnswers := range map[string]func(t *testing.T, w *peopleWorld, bola, carol *client, bolaID, carolID uuid.UUID){
		"she accepts the chat": func(t *testing.T, w *peopleWorld, bola, _ *client, bolaID, carolID uuid.UUID) {
			var chat string
			if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT id::text FROM people_chats WHERE person_id = $1 AND peer_id = $2`, bolaID, carolID).Scan(&chat); err != nil {
				t.Fatal(err)
			}
			bola.must(200, "POST", "/v1/me/people/"+chat+"/accept", nil)
		},
		"she adds the other person": func(t *testing.T, _ *peopleWorld, bola, carol *client, _, _ uuid.UUID) {
			addByLink(t, bola, linkOf(t, carol))
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			w := newJoinedWorld(t)
			bola, bolaID := w.person(t, "+2348031120192", "Bola Ade")
			carol, carolID := w.person(t, "+2348031120193", "Carol Eze")
			setPrivacy(t, bola, map[string]any{"show_number": true})
			chat := chatWith(t, carol, bolaID)
			carol.do("POST", "/v1/me/people/"+chat+"/messages", map[string]any{"text": "Hello, is this Bola?"})

			read := func() (fromAPI any, fromDB *string) {
				t.Helper()
				fromAPI = carol.must(200, "GET", "/v1/me/people/"+chat, nil)["phone"]
				if err := db.InPersonTx(ctx, w.env.DB.App, carolID, func(tx pgx.Tx) error {
					return tx.QueryRow(ctx, `SELECT taskiem_people_phone($1)`, bolaID).Scan(&fromDB)
				}); err != nil {
					t.Fatal(err)
				}
				return fromAPI, fromDB
			}
			if api, got := read(); api != nil || got != nil {
				t.Fatalf("a stranger who opened a chat read the number: the API %v, the database %v", api, got)
			}
			bolaAnswers(t, w, bola, carol, bolaID, carolID)
			if api, got := read(); api == nil || got == nil || api != *got {
				t.Fatalf("someone she chats with or added: the API %v, the database %v", api, got)
			}
		})
	}
}

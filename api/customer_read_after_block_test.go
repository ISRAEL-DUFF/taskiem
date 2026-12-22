package api_test

import (
	"context"
	"testing"
)

// A person who blocks a business has stopped hearing from it. The
// business reading their earlier messages afterwards tells them nothing:
// no read tick is written to their copy. Before the block it is.
func TestABusinessReadingAfterAPersonsBlockMarksNothingReadForThem(t *testing.T) {
	for name, blocks := range map[string]bool{"after their block": true, "with no block": false} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			w := newDoorShopWorld(t)
			tolu, _ := w.personIn(t, "+2348031110001")
			id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
			tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "Is the jollof ready?", "client_id": "m1"})
			thread := w.owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)[0].(map[string]any)["id"].(string)
			if blocks {
				tolu.must(200, "POST", "/v1/me/chats/"+id+"/block", nil)
			}
			w.owner.do("POST", "/v1/customer-chats/"+thread+"/read", nil)
			var read int
			if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM person_messages WHERE person_id = $1 AND read_at IS NOT NULL`, personID(t, tolu)).Scan(&read); err != nil {
				t.Fatal(err)
			}
			if blocks && read != 0 {
				t.Errorf("%d of the person's messages were marked read in their copy after they blocked the business", read)
			}
			if !blocks && read != 1 {
				t.Errorf("%d of the person's messages marked read, want 1", read)
			}
		})
	}
}

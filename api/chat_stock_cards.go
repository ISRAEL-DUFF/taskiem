package api

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/stock"
)

// Stock cards in the Taskiem chat (the demo's "Low stock, grouped" and
// "Order from a stock answer"): under the words that answer "stock" and
// "how many X", which every channel keeps, the Taskiem chat on the web and
// in the app shows a card.
//
//   - low_stock: {"items": [chatAlert…]}, the low items as the alert cards
//     have them (their numbers, Reorder where a linked supplier sells
//     them), those already on an open order with its reference
//     (on_order) and no Reorder. Shown as the grouped low-stock card.
//   - reorder: {"name", "reorder"}, a low item's Reorder under the answer
//     to how many of it are left, as its alert card would offer it. Shown
//     as answer pills: "Reorder 10 from Dangote Stores" and "Not now".

// stockCardKind reports whether a kept message is a stock card: Taskiem's
// own JSON (ids, prices), kept as it is, not words to clean.
func stockCardKind(kind string) bool { return kind == "low_stock" || kind == "reorder" }

// lowStockCard is a low_stock row's body.
type lowStockCard struct {
	Items []chatAlert `json:"items"`
}

// reorderCard is a reorder row's body.
type reorderCard struct {
	Name    string        `json:"name"`
	Reorder *alertReorder `json:"reorder"`
}

// keepStockCard keeps a stock card in the person's Taskiem conversation,
// and, on the web, in the answer to the message.
func (s *Server) keepStockCard(ctx context.Context, c *chat, kind string, body any) {
	if !c.tools || c.p == nil {
		return
	}
	b, err := json.Marshal(body)
	if err != nil {
		return
	}
	id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, "web", false, kind, string(b), nil)
	if live := liveOf(ctx); live != nil && live.user == c.p.UserID {
		if id == uuid.Nil {
			id = uuid.Must(uuid.NewV7())
		}
		live.add(TaskiemMessage{ID: id, Channel: "web", Kind: kind, Text: string(b), CreatedAt: time.Now().UTC()})
	}
}

// sayLowStockCard keeps the low_stock card under the answer to "stock".
func (s *Server) sayLowStockCard(ctx context.Context, c *chat, items []stock.Item) {
	if !c.tools || c.p == nil {
		return
	}
	cards, err := s.lowStockCards(ctx, c.p, items, true)
	if err != nil {
		s.Logger.Warn("chat: the low stock card", "tenant", c.tenant.ID, "err", err)
		return
	}
	if len(cards) == 0 {
		return
	}
	s.keepStockCard(ctx, c, "low_stock", lowStockCard{Items: cards})
}

// sayReorderCard keeps the reorder card under the answer to how many of a
// low item are left, when its alert card would offer Reorder.
func (s *Server) sayReorderCard(ctx context.Context, c *chat, it stock.Item) {
	if !c.tools || c.p == nil {
		return
	}
	r, err := s.reorderOffer(ctx, c.p, it)
	if err != nil {
		s.Logger.Warn("chat: the reorder card", "tenant", c.tenant.ID, "err", err)
		return
	}
	if r == nil {
		return
	}
	s.keepStockCard(ctx, c, "reorder", reorderCard{Name: it.Name, Reorder: r})
}

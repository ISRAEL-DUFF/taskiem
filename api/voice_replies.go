package api

// The chat's questions, one after another, answered by voice
// (docs/spec/voice.md §45): "order 2 bags of flour from Honeywell" asks how
// the flour is kept, then its label, then whether to send it. A command is
// read again from its words at each answer, so the answers before it are
// kept, each with the question it was to, and given again only to that
// question: one the chat no longer asks is left out, never given to another.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/stock"
)

// voiceMostReplies is how many answers are kept; past it, the rest is
// answered in the chat.
const voiceMostReplies = 20

// voiceReply is an answer to a question of the chat's.
type voiceReply struct {
	Asked string `json:"asked"`
	Reply string `json:"reply"`
	// Label is what the button said: "item:1" may be another item later.
	Label string `json:"label,omitempty"`
}

// someoneNew reports whether it is Someone new, to who a customer is.
func (x voiceReply) someoneNew() bool {
	return x.Asked == voiceSomeoneNew && x.Reply == voiceSomeoneNew
}

// answers reports whether the chat now asks what this was the answer to:
// the same question, whatever was said before it, with the same button.
func (x voiceReply) answers(v *voiceChannel) bool {
	now := v.asking()
	if x.Asked == "" || now == "" {
		return false
	}
	if x.Asked != now && !strings.HasSuffix(x.Asked, "\n\n"+now) && !strings.HasSuffix(now, "\n\n"+x.Asked) {
		return false
	}
	return x.Label == "" || v.label(x.Reply) == x.Label
}

// asking is the last thing the chat said, as it said it.
func (v *voiceChannel) asking() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.said) == 0 {
		return ""
	}
	return v.said[len(v.said)-1]
}

// label is what the button of a reply says now; "" when there is none.
func (v *voiceChannel) label(reply string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.taps == nil {
		return ""
	}
	if i := slices.IndexFunc(v.taps.choices, func(c VoiceChoice) bool { return c.Value == reply }); i >= 0 {
		return v.taps.choices[i].Label
	}
	return ""
}

// byVoice reports whether a voice command is being read.
func (c *chat) byVoice() bool {
	_, ok := c.ch.(*voiceChannel)
	return ok
}

// draftKey is the key an order said in chat is drafted under. By voice the
// words are read again at every answer and at the Yes, and each finds the
// one draft; typed, each is an order of its own.
func (c *chat) draftKey() string {
	if !c.byVoice() {
		return "wa-" + uuid.NewString()
	}
	h := sha256.Sum256([]byte(c.addr + "\n" + strings.TrimSpace(c.in.Text) + "\n" + c.in.Reply))
	return "voice-" + hex.EncodeToString(h[:16])
}

// draftSaidTx drafts an order from a linked supplier's prices under its
// key; one sent or let go since is not found again, but drafted anew.
func (s *Server) draftSaidTx(ctx context.Context, tx pgx.Tx, c *chat, link uuid.UUID, in []orderLineIn, own map[string]stock.Item, key string) (stock.Purchase, error) {
	x, err := s.draftFromPricesTx(ctx, tx, c.p, link, in, own, "", key)
	if err == nil && c.byVoice() && x.Status != stock.Drafted {
		return s.draftFromPricesTx(ctx, tx, c.p, link, in, own, "", "wa-"+uuid.NewString())
	}
	return x, err
}

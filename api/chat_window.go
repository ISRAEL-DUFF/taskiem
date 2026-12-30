package api

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// The conversation given to the model (docs/spec/chat-understanding-plan.md,
// PR 2): the last messages of this person's conversation with Taskiem in
// this business on this channel, read back from chat_history, so "They
// paid 17,000" after "ispend" is ispend's payment. Nothing new is kept:
// chat_windows keeps only when the window was last cleared.
const (
	// windowSpan is how far back the window reaches; windowMax how many
	// messages it holds at most.
	windowSpan = 15 * time.Minute
	windowMax  = 10
)

// answersConfirm are the answers to something waiting for Yes or No that
// close it (waUnderstandReply's, the confirmations'): the window is
// cleared after them.
var answersConfirm = map[string]bool{"yes": true, "y": true, "confirm": true, "send": true, "no": true, "n": true}

// windowChannels are the channels a conversation with Taskiem is on.
var windowChannels = []string{"whatsapp", "telegram", "slack", "web"}

// windowLine is one earlier message: the person's or Taskiem's, in words.
type windowLine struct {
	Person bool
	Text   string
}

// windowCards say what a card Taskiem showed was, in words: the card's own
// data is never given.
var windowCards = map[string]string{
	"menu": "a menu", "debtors": "the Debtors list", "debt_paid": "a payment recorded", "receipt": "a receipt", "sale": "a sale",
	"expense": "money spent", "spending": "the spending", "money_in": "money that came in", "matched": "a payment matched",
	"money_week": "the week's money", "chart": "a chart", "diary": "a change made", "pay_ready": "a payment to confirm",
	"page_order": "an order", "order_day": "the day's orders", "customer_receipt": "a customer's receipt", "low_stock": "low stock",
	"reorder": "what to reorder", "payroll_run": "a payroll", "payslip": "a payslip", "payroll_add": "someone to add to payroll",
	"paid_you": "a payment to you", "leak": "money that went missing", "account_read": "account details read",
	"smarto": "their Smartos",
	"app":    "an answer from one of their apps",
}

// businessPrefix is the business's name a chat app puts before Taskiem's
// words ("[Mama Put] ").
var businessPrefix = regexp.MustCompile(`^\[[^\]\n]{1,80}\]\s*`)

// chatWindow is the window for the message being read, oldest first: at
// most windowMax messages from the last windowSpan, after it was last
// cleared, before this message. Nil when there is none, or the history is
// not kept.
func (s *Server) chatWindow(ctx context.Context, c *chat) []windowLine {
	if c.p == nil || c.p.UserID == uuid.Nil || c.ch == nil || s.Store == nil || s.Store.PII == nil {
		return nil
	}
	var out []windowLine
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT h.inbound, h.kind, h.body, h.buttons FROM chat_history h
			WHERE h.tenant_id = $1 AND h.user_id = $2 AND h.channel = $3 AND h.id <> $4
			AND h.created_at > greatest(now() - $5 * interval '1 second', COALESCE((SELECT w.cleared_at FROM chat_windows w
				WHERE w.tenant_id = $1 AND w.user_id = $2 AND w.channel = $3), '-infinity'))
			ORDER BY h.created_at DESC LIMIT $6`, c.tenant.ID, c.p.UserID, c.ch.Name(), c.heardID, int(windowSpan.Seconds()), windowMax)
		if err != nil {
			return err
		}
		type row struct {
			inbound bool
			kind    string
			body    map[string]any
			buttons []string
		}
		got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.inbound, &x.kind, &x.body, &x.buttons)
		})
		if err != nil {
			return err
		}
		for i := len(got) - 1; i >= 0; i-- {
			x := got[i]
			text := ""
			switch x.kind {
			case "text", "button":
				v, err := openText(ctx, s.Store.PII, tx, c.tenant.ID, x.body)
				if err != nil {
					return err
				}
				text, _ = v.(string)
				text = strings.TrimSpace(businessPrefix.ReplaceAllString(text, ""))
				if !x.inbound && len(x.buttons) > 0 {
					text += " [" + strings.Join(x.buttons, " | ") + "]"
				}
			default:
				// A card: what it was, never its data; a photo, a voice
				// note, a form, a place: not given.
				if what, ok := windowCards[x.kind]; ok && !x.inbound {
					text = "(showed " + what + ")"
				}
			}
			if text != "" {
				out = append(out, windowLine{Person: x.inbound, Text: text})
			}
		}
		return nil
	})
	if err != nil {
		s.Logger.Warn("chat understanding: reading the conversation", "err", err)
		return nil
	}
	return out
}

// windowWords is the window as the model is given it: one message a line,
// "Person: …" or "Taskiem: …".
func windowWords(lines []windowLine) string {
	var b strings.Builder
	for _, l := range lines {
		who := "Taskiem"
		if l.Person {
			who = "Person"
		}
		b.WriteString(who + ": " + strings.ReplaceAll(l.Text, "\n", " ") + "\n")
	}
	return strings.TrimSpace(b.String())
}

// personWords are the person's own earlier words in the window: what a
// value the model gives may come from (groundModel), never Taskiem's.
func personWords(lines []windowLine) string {
	var said []string
	for _, l := range lines {
		if l.Person {
			said = append(said, l.Text)
		}
	}
	return strings.Join(said, "\n")
}

// clearWindow starts the conversation's window afresh: what was said
// before is not given to the model again (cancel, something done, a No).
func (s *Server) clearWindow(ctx context.Context, c *chat) {
	if c.p == nil || c.p.UserID == uuid.Nil || c.ch == nil {
		return
	}
	s.clearWindows(ctx, c.tenant.ID, c.p.UserID, c.ch.Name())
}

// clearWindows clears a person's windows in a business: on one channel,
// or every channel ("" : signing out).
func (s *Server) clearWindows(ctx context.Context, tenant, user uuid.UUID, channel string) {
	channels := []string{channel}
	if channel == "" {
		channels = windowChannels
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return clearChannelsTx(ctx, tx, tenant, user, channels)
	})
	if err != nil {
		s.Logger.Warn("chat understanding: clearing the conversation", "err", err)
	}
}

// waitingWords says in words what Taskiem is waiting for in this
// conversation: an action's values and the question asked, a change read
// back for Yes, the model's own question. "" when nothing waits.
func (s *Server) waitingWords(c *chat) string {
	if c.state == stateIdle {
		return ""
	}
	switch {
	case c.data.Steps != nil:
		a, ok := chatActionByID(c.data.Steps.Action)
		if !ok {
			return ""
		}
		w := a.Title
		if v := valuesInWords(a, c.data.Steps.Values); v != "" {
			w += ": " + v
		}
		for _, fl := range a.Fields {
			if _, done := c.data.Steps.Values[fl.Key]; !done && !fl.Said {
				return w + "; asked: " + fl.Ask
			}
		}
		return w
	case c.data.PayAsk != nil:
		p := c.data.PayAsk
		if p.Category != "" {
			return strings.Join(strings.Fields("Buying "+nairaOr(p.AmountKobo)+" "+billWhatShort(p.Category)+" for "+p.Number), " ") + "; asked: " + p.Need
		}
		return strings.Join(strings.Fields("Paying an account: "+nairaOr(p.AmountKobo)+" to "+p.Number+" "+p.Bank), " ") + "; asked: " + p.Need
	case c.data.Understand != nil && c.data.Understand.Action != "":
		a, ok := chatActionByID(c.data.Understand.Action)
		if !ok {
			return ""
		}
		return a.Title + ": " + valuesInWords(a, c.data.Understand.Values) + "; asked: Shall I do it?"
	case c.data.Understand != nil && c.data.Understand.Said != "":
		return "The person was asked a question about: " + c.data.Understand.Said
	}
	return ""
}

// clearWindowsTx clears a person's windows in a business on every channel
// (signing out), in tx.
func clearWindowsTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) error {
	return clearChannelsTx(ctx, tx, tenant, user, windowChannels)
}

func clearChannelsTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, channels []string) error {
	_, err := tx.Exec(ctx, `INSERT INTO chat_windows (tenant_id, user_id, channel, cleared_at) SELECT $1, $2, ch, now() FROM unnest($3::text[]) ch
		ON CONFLICT (tenant_id, user_id, channel) DO UPDATE SET cleared_at = now()`, tenant, user, channels)
	return err
}

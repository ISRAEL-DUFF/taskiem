package api

import (
	"context"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Paying someone by their name (VC2, docs/spec/build-plan-voice-more.md):
// "pay Chidi 5k", "send 5k to Chidi Okeke", typed or said. A saved account
// whose name or title the words say is paid; one that is not saved is
// asked about: "Who is Tunde?", the closest saved accounts as buttons, or
// an account number and bank as the reply, the amount and what it is for
// kept meanwhile.

// chatPayWho is a payment to a name no saved account has, waiting for who
// they are.
type chatPayWho struct {
	Name       string `json:"name"`
	AmountKobo int64  `json:"amount_kobo"`
	For        string `json:"for,omitempty"`
}

// payWhoPrefix starts a "Who is …?" button: pw:<saved name>.
const payWhoPrefix = "pw:"

// payAccountsLike are the business's saved bank accounts a name said may
// be: by their name, their title, or a word of the title ("Chidi" is
// Chidi Okeke), nearest first; exact is true for one that is surely it.
func (s *Server) payAccountsLike(ctx context.Context, c *chat, said string) (list []savedRow, exact bool, err error) {
	said = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(said, "@")))
	o := chatOwner(c) // on You, the person's own ("send 5k to mum")
	var all []savedRow
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		where, who := ownerWhere(o)
		// A Smarto pays its account too (payments.go).
		rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND kind = ANY($2) ORDER BY updated_at DESC LIMIT 500`,
			who, []string{saved.KindBankAccount, saved.KindSmart})
		if err != nil {
			return err
		}
		all, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedRow, error) { return scanSaved(r) })
		return err
	})
	if err != nil {
		return nil, false, err
	}
	if said == "" {
		// None said: the most recent first.
		return all, false, nil
	}
	type near struct {
		x     savedRow
		d     int
		exact bool
	}
	var fit []near
	for _, x := range all {
		title := strings.ToLower(x.Title)
		d := min(voiceDistance(said, x.Name), voiceDistance(said, title))
		// Exactly it: its name, its title, or a word of its title, as said.
		exact := said == x.Name || said == title
		for _, w := range strings.Fields(title) {
			d = min(d, voiceDistance(said, w)+1)
			exact = exact || said == w
		}
		if exact {
			d = 0
		}
		if d <= 2 {
			fit = append(fit, near{x, d, exact})
		}
	}
	for i := 1; i < len(fit); i++ {
		for k := i; k > 0 && fit[k].d < fit[k-1].d; k-- {
			fit[k], fit[k-1] = fit[k-1], fit[k]
		}
	}
	for _, f := range fit {
		list = append(list, f.x)
	}
	// Surely it: the only one whose name, title or a word of its title is
	// exactly what was said. A name one letter off is asked about, never
	// taken ("Ola" is not Olu).
	sure := 0
	for _, f := range fit {
		if f.exact {
			sure++
		}
	}
	return list, sure == 1, nil
}

// waAskPayWho asks who a name not saved is, keeping the payment's amount
// and what it is for.
func (s *Server) waAskPayWho(ctx context.Context, c *chat, name string, amountKobo int64, forWords string, like []savedRow) error {
	if err := s.saveSession(ctx, c, stateCollecting, chatData{PayWho: &chatPayWho{Name: name, AmountKobo: amountKobo, For: forWords}}, waPendingTTL); err != nil {
		return err
	}
	if len(like) == 0 {
		// None like the name: the most recent saved accounts.
		var err error
		if like, _, err = s.payAccountsLike(ctx, c, ""); err != nil {
			return err
		}
	}
	like = like[:min(len(like), 3)]
	titles := map[string]int{}
	title := func(x savedRow) string {
		if x.Title == "" {
			return "@" + x.Name
		}
		return clipRunes(x.Title, 20)
	}
	for _, x := range like {
		titles[strings.ToLower(title(x))]++
	}
	var buttons []whatsapp.Button
	for _, x := range like {
		label := title(x)
		if titles[strings.ToLower(label)] > 1 {
			// The same name twice: told apart by the account's last digits,
			// or the name it is saved by.
			if last4, _ := x.Details["last4"].(string); last4 != "" {
				label = clipRunes(label, 13) + " ••" + last4
			} else {
				label = clipRunes("@"+x.Name, 20)
			}
		}
		buttons = append(buttons, whatsapp.Button{ID: payWhoPrefix + x.Name, Title: label})
	}
	return c.say(ctx, s, c.t("wa.pay.who", "name", whatsapp.SafeText(name)), buttons...)
}

// waPayWhoReply takes who a name not saved is: a saved account tapped or
// named (@chidi), or an account number and bank; the payment is then
// prepared as if said so. Cancel lets it go.
func (s *Server) waPayWhoReply(ctx context.Context, c *chat, text, cmd string) error {
	pw := c.data.PayWho
	to := ""
	switch {
	case strings.HasPrefix(c.in.Reply, payWhoPrefix):
		to = "@" + strings.TrimPrefix(c.in.Reply, payWhoPrefix)
	case cmd == "cancel" || cmd == "stop" || cmd == "no":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.pay.who_dropped"))
	case s.asksAnew(ctx, c, text):
		return s.letWaitingGo(ctx, c)
	case strings.HasPrefix(strings.TrimSpace(text), "@"):
		to = strings.Fields(strings.TrimSpace(text))[0]
	case len(digitsOf(payRun.FindString(text))) >= 7:
		to = strings.TrimSpace(text)
	default:
		return c.say(ctx, s, c.t("wa.pay.who", "name", whatsapp.SafeText(pw.Name)))
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	words := "send " + strconv.FormatInt(pw.AmountKobo/100, 10) + " to " + to
	if pw.AmountKobo%100 != 0 {
		words = "send " + strconv.FormatFloat(float64(pw.AmountKobo)/100, 'f', 2, 64) + " to " + to
	}
	if pw.For != "" {
		words += " for " + pw.For
	}
	_, err := s.waPayCommand(ctx, c, words)
	return err
}

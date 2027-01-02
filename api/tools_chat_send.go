package api

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// An answer as a chat's messages. Telegram and Slack carry it in one.
// WhatsApp's message has three buttons or a list, never both, and its words
// are cut past 1,024 letters when it has either: what does not fit one
// message goes in the next, so that no button, number or page is lost.

// answerMessages are the messages m goes as.
func answerMessages(l lang.Tag, channel string, m whatsapp.Message) []whatsapp.Message {
	if channel != "whatsapp" || m.List == nil && len(m.Buttons) == 0 {
		return []whatsapp.Message{m}
	}
	bs, list := m.Buttons, m.List
	first := m
	first.Buttons, first.List = nil, nil
	var out []whatsapp.Message
	// next is the message the next part goes in: the answer's own until
	// that has one.
	next := func(words string) whatsapp.Message {
		if len(out) == 0 {
			return first
		}
		return whatsapp.Message{Tenant: m.Tenant, Text: tr(l, words)}
	}
	words := "menu.choose"
	if utf8.RuneCountInString(m.Text) > whatsapp.MaxButtonText {
		out = append(out, first)
	}
	if list != nil {
		x := next(words)
		x.List = list
		out, words = append(out, x), "wa.app.more"
	}
	for len(bs) > 0 {
		n := min(len(bs), whatsapp.MaxButtons)
		x := next(words)
		x.Buttons = bs[:n]
		out, words, bs = append(out, x), "wa.app.more", bs[n:]
	}
	return out
}

// sendToolAnswer sends m as its messages. Only the first one's failure is
// said: once it is there, trying again would send it twice.
func (s *Server) sendToolAnswer(ctx context.Context, ch chatChannel, l lang.Tag, addr string, m whatsapp.Message) error {
	for i, x := range answerMessages(l, ch.Name(), m) {
		_, err := ch.Send(ctx, addr, x)
		if err == nil {
			continue
		}
		if i == 0 {
			return err
		}
		// Outside WhatsApp's 24 hours the first went as its template, which
		// opens the answer in Taskiem: its buttons are there.
		if !errors.Is(err, whatsapp.ErrWindowClosed) {
			s.Logger.Warn("the rest of an answer", "channel", ch.Name(), "to", whatsapp.MaskNumber(addr), "err", err)
		}
		return nil
	}
	return nil
}

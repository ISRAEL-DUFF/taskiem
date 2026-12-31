package api

// Orders, riders and bookings by name, said (docs/spec/voice.md §44, VT5):
// the finder (chat_named_find.go) says which one is meant, and the words
// go on as the chat's own command for it. More than one, or none: asked,
// with those it may be as taps. Nothing is done and no customer is told
// before the person's tap.

import (
	"context"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/understanding"
)

// voiceNamed reads what was said as of an order, a rider or a booking;
// false when it is none, and is read as before.
func (s *Server) voiceNamed(ctx context.Context, j voiceJob, ch chatChannel, addr, action string) (namedOut, bool) {
	if j.forwarded || voiceNoteLead.MatchString(j.words) || strings.HasPrefix(action, "school.") {
		return namedOut{}, false
	}
	if f := j.follow; f != nil && f.Op != followAnswer {
		return namedOut{}, false // of the last thing said, and read as it was
	}
	c, ok := s.voiceChatOf(ctx, j, ch, addr, j.words)
	if !ok {
		return namedOut{}, false
	}
	n, ok, err := s.ownWords(ctx, c, j.words, true)
	if err != nil {
		s.Logger.Warn("voice: finding what was named", "err", err)
		return namedOut{}, false
	}
	if ref := namedRef.FindString(j.words); !ok && ref != "" {
		// A command with its number: read as it is, and whose it is said.
		n.About = s.namedAbout(ctx, c, strings.ToUpper(ref))
	}
	return n, ok
}

var namedRef = regexp.MustCompile(`(?i)\b[a-z]{2}-[a-z0-9]{6}\b`)

// namedAbout is an order or a booking in short, "" when the person may not
// see it.
func (s *Server) namedAbout(ctx context.Context, c *chat, ref string) string {
	if s.Orders == nil || !c.p.Can(PermOrders) && !c.p.Can(PermStorefrontManage) {
		return ""
	}
	about := ""
	_ = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		o, err := s.Orders.GetOrder(ctx, tx, c.tenant.ID, ref)
		if err != nil {
			return err
		}
		if err := orderInMyPlacesTx(ctx, tx, c.p, &o.PlaceID); err != nil {
			return err
		}
		about = namedOne{o: o}.about(nil)
		return nil
	})
	return about
}

// voiceNamedAsks is what is asked, or told, when no one was found to be
// surely the one.
func voiceNamedAsks(j voiceJob, n namedOut, end voiceEnd) voiceEnd {
	end.action = n.Action
	if n.Ask == "" {
		end.state, end.line = "answered", n.Tell
		if n.Open != nil || strings.Contains(n.Tell, "\n") {
			end.answer = voiceAnswerFrom(n.Action, []string{n.Tell})
			if end.answer == nil {
				end.answer = &VoiceAnswer{}
			}
			if n.Open != nil {
				end.answer.See, end.answer.SeeQuery = "page", pageQuery(*n.Open)
			}
		}
		return end
	}
	end.state, end.reason = "unsorted", n.Ask
	end.q = voiceQuestion{ask: "words", text: n.Ask}
	if len(n.Choices) > 0 {
		end.q.ask = "pick"
		for _, x := range n.Choices {
			end.q.choices = append(end.q.choices, VoiceChoice{Label: x.Label, Value: x.Say})
		}
	}
	if len(n.Choices) > 0 || n.More && n.Values != nil {
		// Else the chat only tells what is missing and waits for
		// nothing: it is answered here.
		end.q.choices = append(end.q.choices, VoiceChoice{Label: "Continue in chat", Value: voiceContinue})
	}
	end.as = j.words
	return end
}

// voiceNamedAnswer is what was said with the answer to "whose is it?" in
// it: a whole sentence stands by itself, a name takes the place of the one
// not found. False: added to the words, as any answer is.
func voiceNamedAnswer(words, answer string) (string, bool) {
	n, ok := readNamed(words)
	if !ok {
		return voiceShopAnswer(words, answer)
	}
	if n.Do == namedAdd && n.Phone == "" {
		return "", false
	}
	if _, whole := readNamed(answer); whole {
		return answer, true
	}
	name := n.Who
	if len(n.Of.Terms) > 0 {
		name = n.Of.Terms[0]
	}
	if name == "" {
		name = n.Rider
	}
	return voiceOtherName(words, name, answer)
}

// voiceShopAnswer is the same for a product, a supplier or a linked
// business (VT6): what was missing is added to the words, another name
// takes the place of the one there is none of.
func voiceShopAnswer(words, answer string) (string, bool) {
	n, ok := readShop(words)
	if !ok {
		return voiceOfficeAnswer(words, answer)
	}
	if x, whole := readShop(answer); whole && x.Do != linkedTell {
		return answer, true
	}
	if to, money := saidKobo(strings.TrimSuffix(strings.ToLower(strings.Trim(answer, " .,!?")), " naira")); money && n.Do == saidPrice && n.By && n.Item != "" {
		return "change the price of " + n.Item + " to " + saidNaira(to), true // "what should it be?"
	}
	missing := n.Do == saidAdd && n.Kobo == 0 || n.Do == saidService && (n.Kobo == 0 || n.Minutes == 0) || n.Do == supplierAdd && n.Phone == "" ||
		n.Do == supplierPaid && n.How == "" || n.Do == supplierOrder && !saidCount.MatchString(n.Lines)
	if missing {
		return "", false
	}
	if n.Do == saidClose {
		return "close the shop till " + regexp.MustCompile(`(?i)^(?:till|until)\s+`).ReplaceAllString(strings.Trim(answer, " .,!?"), ""), n.Until != ""
	}
	name := n.Item
	if name == "" {
		name = n.Who
	}
	return voiceOtherName(words, name, answer)
}

// voiceOfficeAnswer is the same for the staff, the payroll, the lists and
// what is kept (VT7).
func voiceOfficeAnswer(words, answer string) (string, bool) {
	n, ok := readOffice(words)
	if !ok {
		wide := readOfficeWide(words, func(string) bool { return true })
		if len(wide) == 0 {
			return "", false
		}
		n = wide[0]
	}
	if _, whole := readOffice(answer); whole {
		return answer, true
	}
	if _, whole := readNamed(answer); whole {
		return answer, true
	}
	said := strings.Trim(answer, " .,!?")
	switch n.Do {
	case officeRemind:
		if loMonthly.MatchString(n.What) {
			return "remind me to " + notMonthly(n.What) + " " + said, true
		}
		return "", false // when, or what: added to the words
	case officeInvite:
		if n.Phone == "" && phoneInRe.MatchString(said) || n.Role == "" && officeRole(said) != "" {
			return words + " " + said, true
		}
	case officeLink:
		if n.Who == "" {
			return "payment link for " + saidNaira(n.Kobo) + " to " + said, true
		}
	case officeRefund:
		if ref := namedRef.FindString(said); ref != "" {
			return "refund order " + strings.ToUpper(ref), true
		}
	case officeSaveWhat:
		return saveNamed(n.Who, said), true
	case officeSave:
		if n.Who == "" {
			return saveNamed(strings.TrimPrefix(strings.ToLower(said), "as "), n.What), true
		}
	case officeListAdd:
		return "add " + n.Who + " to the " + regexp.MustCompile(`(?i)^(?:to\s+)?(?:my|the|our)\s+|\s+list$`).ReplaceAllString(said, "") + " list", true
	case officeTask, officeMessage, officeDetail:
		return voiceOtherName(words, n.Who, answer)
	}
	return "", false
}

// voiceOtherName is the words with the name answered in the place of the
// one said.
func voiceOtherName(words, name, answer string) (string, bool) {
	if name == "" || len(understanding.SpokenSpans(answer)) > 0 {
		return "", false
	}
	re, err := regexp.Compile(`(?i)` + regexp.QuoteMeta(name))
	if err != nil {
		return "", false
	}
	at := re.FindStringIndex(words)
	if at == nil {
		return "", false
	}
	return words[:at[0]] + strings.Trim(answer, " .,!?") + words[at[1]:], true
}

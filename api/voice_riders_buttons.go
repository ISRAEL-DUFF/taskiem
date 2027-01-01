package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A rider's question on WhatsApp answered by a tap (VF8 vf-wa-rider-ask,
// docs/spec/voice.md §34): "Which one?" and the cash question are sent
// with buttons, each carrying the words to read again with the answer
// (the reference chosen; all of it, or what was said as short), as the
// app's taps are read (voiceRiderAnswered). The words are signed for the
// business and the rider's address, so only the rider asked can use them,
// and only as words they could have said.

// riderWordsPrefix marks a rider's words button.
const riderWordsPrefix = "rw1."

// riderWordsMax is the most a button's words may be: WhatsApp takes a
// button's id up to 256 characters, and the words go in it with their
// signature. Longer words are asked in text only, as before.
const riderWordsMax = 110

// riderChoice is one answer to a rider's question: its button's title and
// the words read again when it is tapped.
type riderChoice struct {
	label string
	words string
	// tenant: the business the button is signed for, when not the
	// question's (a typed Can't over two businesses' deliveries).
	tenant uuid.UUID
}

var errBadRiderWords = errors.New("api: not a valid rider's words button")

// riderAddrHash is a rider's address as the button is signed for it.
func riderAddrHash(channel, addr string) []byte {
	h := sha256.Sum256([]byte("taskiem/rider-words-addr/v1\x00" + channel + "\x00" + addr))
	return h[:16]
}

func riderWordsMAC(key, body []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("taskiem/rider-words/v1\x00"))
	m.Write(body)
	return m.Sum(nil)[:16]
}

// signRiderWords is the button id for words, for a business and the
// rider's address; "" when the words are too long for one.
func signRiderWords(key []byte, tenant uuid.UUID, channel, addr, words string) string {
	if len(words) > riderWordsMax || len(key) < 32 {
		return ""
	}
	body := make([]byte, 0, 32+len(words))
	body = append(body, tenant[:]...)
	body = append(body, riderAddrHash(channel, addr)...)
	body = append(body, words...)
	return riderWordsPrefix + base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(riderWordsMAC(key, body))
}

// parseRiderWords reads a words button pressed from an address: its
// business and words, when it is signed and was sent to that address.
func parseRiderWords(key []byte, channel, addr, payload string) (uuid.UUID, string, error) {
	rest, ok := strings.CutPrefix(payload, riderWordsPrefix)
	if !ok || len(key) < 32 || len(payload) > 256 {
		return uuid.Nil, "", errBadRiderWords
	}
	b64, m64, ok := strings.Cut(rest, ".")
	if !ok {
		return uuid.Nil, "", errBadRiderWords
	}
	body, err1 := base64.RawURLEncoding.DecodeString(b64)
	mac, err2 := base64.RawURLEncoding.DecodeString(m64)
	if err1 != nil || err2 != nil || len(body) < 33 || len(mac) != 16 || !hmac.Equal(mac, riderWordsMAC(key, body)) {
		return uuid.Nil, "", errBadRiderWords
	}
	if !hmac.Equal(body[16:32], riderAddrHash(channel, addr)) {
		return uuid.Nil, "", errBadRiderWords
	}
	words := string(body[32:])
	if !utf8.ValidString(words) || strings.TrimSpace(words) == "" {
		return uuid.Nil, "", errBadRiderWords
	}
	var tenant uuid.UUID
	copy(tenant[:], body[:16])
	return tenant, words, nil
}

// riderAsk sends a rider's question: on WhatsApp with a button for each
// answer (three at most, WhatsApp's own most), each title within its 20
// characters; elsewhere, or when the words are too long, the question in
// text with how to answer (again), by saying or typing it.
func (s *Server) riderAsk(ctx context.Context, ch chatChannel, channel, addr string, tenant uuid.UUID, text, again string, choices []riderChoice) error {
	var buttons []whatsapp.Button
	if channel == reach.WhatsApp {
		key := s.chatSigner().Key
		for _, c := range choices[:min(len(choices), 3)] {
			for_ := tenant
			if c.tenant != uuid.Nil {
				for_ = c.tenant
			}
			id := signRiderWords(key, for_, channel, addr, c.words)
			if id == "" {
				buttons = nil
				break
			}
			title := c.label
			if r := []rune(title); len(r) > 20 {
				title = string(r[:19]) + "…"
			}
			buttons = append(buttons, whatsapp.Button{ID: id, Title: title})
		}
	}
	if len(buttons) == 0 {
		if again != "" {
			text += "\n" + again
		}
		return s.waSay(ctx, ch, addr, "", text)
	}
	_, err := ch.Send(ctx, addr, whatsapp.Message{Tenant: tenant, Text: text, Buttons: buttons})
	return err
}

// riderWordsPress takes a tapped words button: the words read as the
// rider's own, on their deliveries as they are now; false when the
// payload is not one.
func (s *Server) riderWordsPress(ctx context.Context, ch chatChannel, channel, addr, payload string) (bool, error) {
	if !strings.HasPrefix(payload, riderWordsPrefix) {
		return false, nil
	}
	l := s.chooseLang(ctx, ch.OwnTenant(), addr, "").Tag
	invalid := func() (bool, error) { return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.button_invalid")) }
	if !s.Dispatch.Ready() || s.Store == nil {
		return invalid()
	}
	if !s.limiter("rider-press:"+addr, time.Minute, 40).Allow() {
		return true, nil
	}
	tenant, words, err := parseRiderWords(s.chatSigner().Key, channel, addr, payload)
	if err != nil || (ch.OwnTenant() != uuid.Nil && ch.OwnTenant() != tenant) {
		return invalid()
	}
	phone := ""
	if channel == reach.WhatsApp {
		phone = addr
	}
	list, err := s.Dispatch.RiderDeliveries(ctx, phone, channel, addr)
	if err != nil {
		return true, err
	}
	own := ch.OwnTenant()
	list = slices.DeleteFunc(list, func(o dispatch.Open) bool { return own != uuid.Nil && o.Tenant != own })
	if len(list) == 0 {
		return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.no_delivery"))
	}
	// "picked up TK-A1B2C3", from the answer to Which one.
	if m := riderWordRef.FindStringSubmatch(strings.ToLower(words)); m != nil && riderActionWords[m[1]] != "" {
		return true, s.riderWhich(ctx, ch, channel, addr, l, list, riderActionWords[m[1]], m[1], strings.ToUpper(m[2]))
	}
	// Kept as the rider said it, without what the button added.
	ctx = context.WithValue(ctx, riderHeardKey{}, strings.TrimSpace(riderTail.ReplaceAllString(words, "")))
	return s.riderWords(ctx, ch, channel, addr, own, tenant, s.riderJobsOf(ctx, list), words, 0)
}

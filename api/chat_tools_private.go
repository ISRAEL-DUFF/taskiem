package api

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/saved"
)

// What is never sent to a linked business in silence though it names one
// by "@": words that ask Taskiem to pay, buy a bill, remind, share or save
// (they hold amounts and account numbers), and words naming a saved thing
// whose name only starts the business's ("@bayo", saved, and Bayo Rice
// Mills). "..." first still sends anything, as the person says it is for
// the business.

// payLead is a message that begins by paying or recharging.
var payLead = regexp.MustCompile(`(?i)^\s*(?:(?:please|pls|abeg|kindly)[\s,]+)*(?:pay|transfer|recharge|top\s*-?\s*up)\b`)

// wordsToTaskiem reports whether the words are a request only Taskiem can
// do, whoever they name.
func wordsToTaskiem(text string) bool {
	if payLead.MatchString(text) {
		return true
	}
	if _, ok := readPayWords(text); ok {
		return true
	}
	if _, ok := readAirtime(text); ok {
		return true
	}
	return slices.ContainsFunc([]*regexp.Regexp{remindWords, remindStop, savedShareWords, savedSaveWords, savedQuotedWords,
		smartGroupWords, smartUngroupWords, smartAddWords, smartRemoveWords, smartMainWords, smartLabelWords, deliverToSaved, deliverItems},
		func(re *regexp.Regexp) bool { return re.MatchString(text) })
}

// savedNotLink is the first mention that is exactly a saved thing's name
// and only the start of a linked business's; nil when there is none. A
// business named in full is the business.
func (s *Server) savedNotLink(ctx context.Context, c *chat, parts []mentionPart) (*mentionPart, error) {
	if c.p == nil {
		return nil, nil
	}
	for i, p := range parts {
		if slices.ContainsFunc(p.Links, func(l links.Link) bool { return strings.EqualFold(p.Typed, l.Name) }) {
			continue
		}
		name, err := saved.Name(p.Typed)
		if err != nil {
			continue
		}
		got, err := s.savedFind(ctx, c, name)
		if err != nil {
			return nil, err
		}
		if len(got) > 0 {
			return &parts[i], nil
		}
	}
	return nil, nil
}

// keptFromLinks is whether a message naming linked businesses is not sent
// to them: Taskiem's to do (kept), or a saved thing's name to be asked
// about (which).
func (s *Server) keptFromLinks(ctx context.Context, c *chat, text string) (kept bool, which *mentionPart, err error) {
	if wordsToTaskiem(text) {
		return true, nil, nil
	}
	if n := savedNameOf(text); n != "" && c.p != nil {
		// "show @bayo", "@bayo?": what is saved, shown.
		got, err := s.savedFind(ctx, c, n)
		if err != nil || len(got) > 0 {
			return err == nil, nil, err
		}
	}
	var linked []links.Link
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) (err error) {
		linked, _, err = links.ListTx(ctx, tx)
		return err
	}); err != nil {
		return false, nil, err
	}
	which, err = s.savedNotLink(ctx, c, parseMentions(text, linked).Parts)
	return false, which, err
}

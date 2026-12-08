package api

// Staging's test mode for phone codes (TASKIEM_PHONE_CODES_TO_CHAT=staging,
// docs/messages.md). While Termii's sender ID and WhatsApp's code template
// wait for approval, staging cannot send a code to a phone. With the switch
// on, no code goes by WhatsApp or SMS; it goes where the person can see it:
//
//   - a number that belongs to an account, or a code for the signed-in
//     person (a new number, the old one, the PIN, the pay key, deleting the
//     account): a message from Taskiem in the person's Taskiem chat, in each
//     business they are in, which every signed-in device follows
//     (sent_via "taskiem_chat");
//   - a number with no account (signing up), an account in no business (it
//     has no Taskiem chat), or a sign-in for an account signed in nowhere
//     (no device would see the chat): the code comes back in the answer for
//     the app to show (sent_via "test", test_code), and is still put in the
//     chat where there is one.
//
// Everything else is as it was: the code is issued, limited, kept hashed,
// expires and is checked the same way (phone_signin.go). Testing only,
// never production: anyone who can open the app sees codes for new numbers.

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The test mode's ways a code "went" (sent_via).
const (
	sentToTaskiemChat = "taskiem_chat"
	sentForTest       = "test"
)

// phoneSent is how a code went: sent_via, and in the test mode, where no
// chat would show it, the code itself.
type phoneSent struct {
	Via      string
	TestCode string
}

func (p phoneSent) ok() bool { return p.Via != "" }

// put writes it into an answer: sent_via and test_code, after prefix
// ("old_" for the old number's code).
func (p phoneSent) put(out map[string]any, prefix string) {
	out[prefix+"sent_via"] = p.Via
	if p.TestCode != "" {
		out[prefix+"test_code"] = p.TestCode
	}
}

// canSendPhoneCodes is whether this server has a way to get a code to a
// person: WhatsApp, SMS, or the test mode.
func (s *Server) canSendPhoneCodes() bool {
	return s.WhatsApp != nil || s.CodeSMS != nil || s.PhoneCodesToChat
}

// phoneCodeChatText is the code's message in the Taskiem chat: the SMS's
// words, which code it is when a change sends two, and why it is here.
func phoneCodeChatText(purpose, code string) string {
	which := "Your Taskiem code is "
	switch purpose {
	case "change_new":
		which = "Your Taskiem code for your new number is "
	case "change_old":
		which = "Your Taskiem code for your old number is "
	}
	return which + code + ". It expires in 10 minutes. Never share it with anyone. (Test mode: codes come here instead of by SMS.)"
}

// phoneCodeToChat delivers a code in the test mode. user is the signed-in
// person a code is for (nil for signing in, when the number's account, if
// any, is the one).
func (s *Server) phoneCodeToChat(ctx context.Context, number, purpose string, user *uuid.UUID, code string) (phoneSent, error) {
	test := phoneSent{Via: sentForTest, TestCode: code}
	owner := uuid.Nil
	if user != nil {
		owner = *user
	} else {
		var status string
		var on, hasPhone bool
		err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, status, chat_signin, has_phone FROM taskiem_auth_phone_user($1)`, number).Scan(&owner, &status, &on, &hasPhone)
		if errors.Is(err, pgx.ErrNoRows) {
			return test, nil // a new number: signing up
		}
		if err != nil {
			return phoneSent{}, err
		}
	}
	posted, err := s.postToTaskiemChats(ctx, owner, phoneCodeChatText(purpose, code))
	if err != nil {
		return phoneSent{}, err
	}
	if posted == 0 {
		return test, nil // no Taskiem chat to put it in
	}
	if user == nil {
		// Signing in: the chat helps only where a device of theirs is
		// signed in to read it.
		var live bool
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_live_session($1)`, owner).Scan(&live); err != nil {
			return phoneSent{}, err
		}
		if !live {
			return test, nil
		}
	}
	return phoneSent{Via: sentToTaskiemChat}, nil
}

// postToTaskiemChats puts a message from Taskiem in the person's Taskiem
// chat in each business they are in, as Taskiem's own answers are kept:
// the app and the web follow it there. It says in how many it was put.
func (s *Server) postToTaskiemChats(ctx context.Context, user uuid.UUID, text string) (int, error) {
	tenants, err := s.userTenants(ctx, user)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range tenants {
		if s.keepHistory(ctx, t, user, "web", false, "text", text, nil) != uuid.Nil {
			n++
		}
	}
	return n, nil
}

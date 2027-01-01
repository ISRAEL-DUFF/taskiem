package api

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A person is told when how their account is opened, or how it pays,
// changes: their number, a sign-in by a code to it on a device new to them,
// a passkey, the PIN, an authenticator, paying by fingerprint, the bank
// account withdrawals go to. On the chats
// linked to them and by email (tellPerson), after answering, so a change
// they did not make does not go unnoticed. Nothing told names who did it.

// tellAccount tells user, in the background, the message id with args.
func (s *Server) tellAccount(ctx context.Context, user uuid.UUID, subject, id string, args ...string) {
	s.background(ctx, "account change told", func(ctx context.Context) { s.tellAccountNow(ctx, user, subject, id, args...) })
}

func (s *Server) tellAccountNow(ctx context.Context, user uuid.UUID, subject, id string, args ...string) {
	// The email carries its own line on what to do, so the chat's is cut.
	body, _, _ := strings.Cut(tr(lang.EN, id, args...), " Not you?")
	tenants, err := s.userTenants(ctx, user)
	if err != nil {
		s.Logger.Warn("account change told", "err", err)
		return
	}
	if len(tenants) > 0 {
		s.tellPerson(ctx, user, tenants[0], func(l lang.Tag) string { return tr(l, id, args...) }, subject, body)
		return
	}
	// In no business: on their devices, in their Taskiem chat on You once
	// they have a wallet, and by email. A bank change has its own push
	// (tellBankChange).
	if !strings.HasPrefix(id, "account.told.bank_") {
		s.tellYou(ctx, user, subject, body+" If it was not you, type \"sign out everywhere\" in the Taskiem chat on You.", "/you/settings", "account-changed")
	}
	if space, err := s.moneySpaceOf(ctx, user); err != nil {
		s.Logger.Warn("account change told: the chat on You", "err", err)
	} else if space != uuid.Nil {
		s.keepHistory(ctx, space, user, "web", false, "text", tr(s.chooseLang(ctx, space, webAddr(user), "").Tag, id, args...), nil)
	}
	var email string
	var verified bool
	if err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT email, email_verified_at IS NOT NULL FROM users WHERE id = $1`, user).Scan(&email, &verified)
	}); err != nil {
		s.Logger.Warn("account change told", "err", err)
		return
	}
	if !verified || emailPlaceholder(email) || !s.mailOn() {
		return
	}
	body += "\n\nIf this was not you, change your number and your ways to sign in at once, in Settings on your own side:\n\n" + strings.TrimRight(s.PublicURL, "/") + "/you/settings\n"
	if err := s.sendMail(ctx, email, subject, body); err != nil {
		s.Logger.Warn("account change told: the email", "err", err)
	}
}

// textOwn sends a person an SMS about their own account, for one nothing
// else reaches: it never says whose number it is.
func (s *Server) textOwn(ctx context.Context, person uuid.UUID, words string) {
	if s.CodeSMS == nil || s.PhoneCodesToChat {
		return
	}
	var phone *string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_of($1)`, person).Scan(&phone); err != nil || phone == nil {
		return
	}
	if err := s.CodeSMS.SendCode(ctx, *phone, words); err != nil {
		s.Logger.Warn("telling a person about their account by SMS", "err", err, "number", whatsapp.MaskNumber(*phone))
	}
}

const subjectAccount = "Your Taskiem account changed"

// tellOldNumber tells the number an account changed away from, on WhatsApp
// or by SMS: whoever still holds it is the person, when the change was not
// theirs. It names no one, and only the last digits of the new number.
func (s *Server) tellOldNumber(ctx context.Context, old, number string) {
	if old == "" || s.PhoneCodesToChat {
		return
	}
	link := strings.TrimRight(s.PublicURL, "/") + "/login"
	title := "This number is no longer the phone of your Taskiem account. It is now " + whatsapp.MaskNumber(number) + ". If you did not change it, sign in with your email or passkey and change it back."
	if s.WhatsApp != nil {
		if _, err := s.WhatsApp.SendTemplate(ctx, uuid.Nil, old, whatsapp.TplAlert, map[string]string{"tenant": "Taskiem", "title": title, "link": link}, nil); err == nil {
			return
		}
	}
	if s.CodeSMS == nil {
		return
	}
	if err := s.CodeSMS.SendCode(ctx, old, title+" "+link); err != nil {
		s.Logger.Warn("phone change: telling the old number", "err", err, "number", whatsapp.MaskNumber(old))
	}
}

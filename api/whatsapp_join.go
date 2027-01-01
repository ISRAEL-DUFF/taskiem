package api

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Joining from WhatsApp (docs/spec/business-apps.md §6.7): someone who has
// Taskiem already writes to Taskiem's number for an app, or says they have
// an account. WhatsApp vouches for the number they write from. The number
// names an account and opens nothing: the account's owner says Yes in their
// own Taskiem chat, as they do for Telegram (telegram_join.go).

// waJoinPrefix starts the payloads of the owner's Yes and No.
const waJoinPrefix = "jw:"

// waAppWord is "apps", or an app's handle first.
var waAppWord = regexp.MustCompile(`(?i)^\s*(/?apps|/[a-z][a-z0-9_-]{1,30}(\s.*)?)\s*$`)

// waJoin asks the owner of the account that has this number whether it is
// them writing. false: no account has it, so there is nothing to join.
func (s *Server) waJoin(ctx context.Context, wa *whatsapp.Platform, sc *signupChat) (bool, error) {
	var user uuid.UUID
	var status string
	var codes, hasPhone bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, status, chat_signin, has_phone FROM taskiem_auth_phone_user($1)`, sc.addr).Scan(&user, &status, &codes, &hasPhone)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && status != "active" {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	say := func(id string, kv ...string) error { return s.waSay(ctx, wa, sc.addr, "", sc.t(id, kv...)) }
	if !s.limiter("wa-join:"+sc.addr, 12*time.Minute, 5).Allow() {
		return true, say("tg.join.too_many")
	}
	if err := s.signupDrop(ctx, sc.addr); err != nil {
		return true, err
	}
	var linked *string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT number FROM taskiem_wa_binding($1)`, user).Scan(&linked); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return true, err
	}
	if linked != nil {
		return true, say("wa.join.has", "where", s.accountWhere())
	}
	tenants, err := s.tenantsOf(ctx, user)
	if err != nil {
		return true, err
	}
	if held, err := s.passkeyHeldAny(ctx, user, tenants); err != nil {
		return true, err
	} else if held {
		return true, say("wa.join.passkey", "where", s.accountWhere())
	}
	token, hash := newChatLinkToken()
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_chat_link_put($1, $2, 'whatsapp', $3, '', $4::interval)`, hash, user, sc.addr, chatLinkTTL.String()); err != nil {
		return true, err
	}
	if err := s.joinAskOwner(ctx, user, chatLinkWhat("whatsapp", sc.addr, ""), "wa.join.", waJoinPrefix, token); err != nil {
		return true, err
	}
	return true, s.waOpenTaskiem(ctx, wa, sc.addr, sc.lang, sc.t("tg.join.asked"), "/you/taskiem")
}

// waHello greets someone just linked, with their apps.
func (s *Server) waHello(ctx context.Context, addr string, user uuid.UUID) error {
	name := ""
	if err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, user).Scan(&name)
	}); err != nil {
		return err
	}
	name, _, _ = strings.Cut(whatsapp.SafeText(strings.TrimSpace(name)), " ")
	c := &chat{ch: s.WhatsApp, wa: s.WhatsApp, addr: addr, lang: s.chooseLang(ctx, uuid.Nil, addr, "")}
	return s.waMyApps(ctx, c, user, c.t("tg.you.hello", "name", name)+" ")
}

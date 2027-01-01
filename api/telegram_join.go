package api

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Joining from the bot (docs/spec/business-apps.md §6.7): someone who has
// Taskiem already shares their number with the bot, which Telegram vouches
// for. The number names an account and opens nothing: the account's owner
// says Yes in their own Taskiem chat, or, for an account in no business
// that a code signs in to anyway, types the code sent to the number. An
// account in a business is never linked by a code alone, and one held to
// a passkey is linked from Account only.

const (
	// tgJoinPrefix starts the payloads of joining's buttons, in the bot and
	// in the person's Taskiem chat.
	tgJoinPrefix = "jn:"
	// suJoin and suJoinCode are a sign-up record's steps while joining: the
	// number is known, and a code went to it.
	suJoin     = "join"
	suJoinCode = "join_code"
)

var joinCode = regexp.MustCompile(`^\s*([0-9]{3})[ -]?([0-9]{3})\s*$`)

// tgWelcome greets an account linked to no one, with the way in.
func (s *Server) tgWelcome(ctx context.Context, sc *signupChat) error {
	return s.Telegram.Client.AskContact(ctx, sc.tg.FromID, sc.t("tg.join.welcome", "where", s.accountWhere()), sc.t("tg.join.share"))
}

// tgJoinContact takes the number shared. false: nothing of joining's.
func (s *Server) tgJoinContact(ctx context.Context, sc *signupChat, c *telegram.Contact) (bool, error) {
	tg := s.Telegram
	say := func(text string) error { return tg.Client.SendClearing(ctx, sc.tg.FromID, text) }
	if !c.Own {
		return true, tg.Client.AskContact(ctx, sc.tg.FromID, sc.t("tg.join.own"), sc.t("tg.join.share"))
	}
	number, err := whatsapp.Normalise(c.Phone, s.defaultCountry())
	if err != nil {
		return true, tg.Client.AskContact(ctx, sc.tg.FromID, sc.t("tg.join.own"), sc.t("tg.join.share"))
	}
	if !s.limiter("tg-join:"+sc.addr, 12*time.Minute, 5).Allow() || !s.limiter("tg-join-number:"+number, 12*time.Minute, 5).Allow() {
		return true, say(sc.t("tg.join.too_many"))
	}
	var user uuid.UUID
	var status string
	var codes, hasPhone bool
	err = s.Store.Pool.QueryRow(ctx, `SELECT user_id, status, chat_signin, has_phone FROM taskiem_auth_phone_user($1)`, number).Scan(&user, &status, &codes, &hasPhone)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && status != "active" {
		if err := s.signupDrop(ctx, sc.addr); err != nil {
			return true, err
		}
		if err := say(sc.t("tg.join.none", "number", whatsapp.MaskNumber(number))); err != nil {
			return true, err
		}
		return true, s.tgNoAccount(ctx, sc)
	}
	if err != nil {
		return true, err
	}
	b, err := s.Telegram.Binding(ctx, user)
	if err != nil {
		return true, err
	}
	if b.TelegramID != 0 {
		return true, say(sc.t("tg.join.has", "where", s.accountWhere()))
	}
	tenants, err := s.tenantsOf(ctx, user)
	if err != nil {
		return true, err
	}
	if held, err := s.passkeyHeldAny(ctx, user, tenants); held || err != nil {
		if err != nil {
			return true, err
		}
		return true, say(sc.t("tg.join.passkey", "where", s.accountWhere()))
	}
	if codes && len(tenants) == 0 {
		// A number unused for long may be someone else's now: no code.
		if codes, err = s.asksNewNumber(ctx, user, nil); err != nil {
			return true, err
		}
		codes = !codes && s.canSendPhoneCodes()
	} else {
		codes = false
	}
	if err := s.tgAskOwner(ctx, sc, user); err != nil {
		return true, err
	}
	if err := say(sc.t("tg.join.asked")); err != nil || !codes {
		return true, err
	}
	if err := s.signupSave(ctx, sc, &signupState{Step: suJoin, Number: number}); err != nil {
		return true, err
	}
	return true, s.waSay(ctx, tg, sc.addr, "", sc.t("tg.join.or_code"), whatsapp.Button{ID: tgJoinPrefix + "code", Title: sc.t("tg.join.code_button")})
}

// passkeyHeldAny is whether one of the person's businesses has them sign in
// with a passkey: no chat is linked for them but from Account.
func (s *Server) passkeyHeldAny(ctx context.Context, user uuid.UUID, tenants []tenantRef) (bool, error) {
	for _, t := range tenants {
		if h, err := s.passkeyHoldIn(ctx, user, t.ID); h.held || err != nil {
			return h.held, err
		}
	}
	return false, nil
}

// tgNoAccount offers what someone whose number has no account can do.
func (s *Server) tgNoAccount(ctx context.Context, sc *signupChat) error {
	var rows [][]telegram.InlineButton
	if s.mailOn() {
		rows = append(rows, []telegram.InlineButton{{Text: sc.t("tg.join.email_button"), Data: tgJoinPrefix + "email"}})
	}
	if strings.HasPrefix(s.PublicURL, "https://") {
		rows = append(rows, []telegram.InlineButton{{Text: sc.t("tg.join.new_button"), URL: strings.TrimRight(s.PublicURL, "/")}})
	}
	return s.Telegram.SendCard(ctx, sc.addr, nil, sc.t("tg.join.none_ways"), rows)
}

// tgAskOwner asks the account's owner, in their own Taskiem chat, whether
// this Telegram is theirs.
func (s *Server) tgAskOwner(ctx context.Context, sc *signupChat, user uuid.UUID) error {
	token, err := s.tgJoinToken(ctx, user, sc.tg.FromID, sc.tg.Username)
	if err != nil {
		return err
	}
	return s.joinAskOwner(ctx, user, chatLinkWhat("telegram", "", sc.tg.Username), "tg.join.", tgJoinPrefix, token)
}

// joinAskOwner puts the question to the account's owner, with the words and
// the button payloads of where it came from.
func (s *Server) joinAskOwner(ctx context.Context, user uuid.UUID, what, words, prefix, token string) error {
	space, err := s.moneySpace(ctx, user, true)
	if err != nil {
		return err
	}
	l := s.chooseLang(ctx, space, webAddr(user), "").Tag
	web := &webChannel{s: s, tenant: space}
	if _, err := web.Send(withChatTenant(ctx, space), webAddr(user), whatsapp.Message{Tenant: space, Text: tr(l, words+"owner", "chat", whatsapp.SafeText(what)),
		Buttons: []whatsapp.Button{{ID: prefix + "y:" + token, Title: tr(l, "tg.join.owner_yes")}, {ID: prefix + "n:" + token, Title: tr(l, "tg.join.owner_no")}}}); err != nil {
		return err
	}
	s.tellYou(ctx, user, tr(l, words+"push_title"), tr(l, words+"push"), "/you/taskiem", "chat-join")
	return nil
}

func (s *Server) tgJoinToken(ctx context.Context, user uuid.UUID, tgID int64, username string) (string, error) {
	token, hash := newChatLinkToken()
	_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_chat_link_put($1, $2, 'telegram', $3, $4, $5::interval)`, hash, user, strconv.FormatInt(tgID, 10), username, chatLinkTTL.String())
	return token, err
}

// tgJoinBind links the Telegram account or WhatsApp number (on) a token is
// for: ok, taken (it is another account's), has (the person has another) or
// gone.
func (s *Server) tgJoinBind(ctx context.Context, user uuid.UUID, on, token, via string) (outcome, addr string, err error) {
	var channel, address string
	var username *string
	hash := chatLinkHash(token)
	err = s.Store.Pool.QueryRow(ctx, `SELECT channel, address, username FROM taskiem_chat_link_take($1, $2)`, hash, user).Scan(&channel, &address, &username)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && channel != on {
		return "gone", "", nil
	}
	if err != nil {
		return "", "", err
	}
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_chat_link_bind($1, $2, $3, $4)`, user, channel, address, deref(username)).Scan(&outcome); err != nil || outcome != "ok" {
		return outcome, "", err
	}
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_chat_link_linked($1, $2)`, hash, user); err != nil {
		return "", "", err
	}
	what := chatLinkWhat(channel, address, deref(username))
	if err := s.auditEverywhere(ctx, user, "auth.link", map[string]any{"channel": channel, "chat": what, "via": via}); err != nil {
		s.Logger.Warn("chat join: audit", "err", err)
	}
	home, err := s.moneySpace(ctx, user, true)
	if err != nil {
		return "", "", err
	}
	s.background(ctx, "chat joined told", func(ctx context.Context) {
		body := "A chat was just linked to your Taskiem account: " + what + ". It can now act as you in chat. For the first 24 hours it cannot send links to sign in on the web or to choose a password.\n\nIf you did not link it, unlink it at once under Account, Linked chats."
		s.tellPersonBut(ctx, user, home, channel, func(l lang.Tag) string { return tr(l, "door.linked_told", "chat", what) }, "A chat was linked to your Taskiem account", body)
	})
	if channel != "telegram" {
		return "ok", address, nil
	}
	id, _ := strconv.ParseInt(address, 10, 64)
	return "ok", telegram.Address(id), nil
}

// tgJoinMessage is what someone joining says or taps in the bot: Send me a
// code, the code, or Use my email. false: nothing of joining's.
func (s *Server) tgJoinMessage(ctx context.Context, sc *signupChat, text, reply string) (bool, error) {
	what, ours := strings.CutPrefix(reply, tgJoinPrefix)
	if ours && what == "email" {
		return true, s.chatLinkAsk(ctx, sc)
	}
	// "I already use Taskiem": here, by the number Telegram knows.
	if reply == "su:have" {
		if err := s.signupDrop(ctx, sc.addr); err != nil {
			return true, err
		}
		return true, s.tgWelcome(ctx, sc)
	}
	if !ours && reply != "" || !ours && !joinCode.MatchString(text) {
		return false, nil
	}
	st, err := s.signupLoad(ctx, sc.addr)
	if err != nil {
		return true, err
	}
	if st == nil || st.Number == "" || st.Step != suJoin && st.Step != suJoinCode {
		if ours {
			return true, s.waSay(ctx, sc.ch, sc.addr, "", sc.t("tg.button_expired"))
		}
		return false, nil
	}
	if ours {
		return true, s.tgJoinSend(ctx, sc, st)
	}
	if st.Step != suJoinCode {
		return false, nil
	}
	m := joinCode.FindStringSubmatch(text)
	return true, s.tgJoinTry(ctx, sc, st, m[1]+m[2])
}

// tgJoinSend sends the code to the number.
func (s *Server) tgJoinSend(ctx context.Context, sc *signupChat, st *signupState) error {
	say := func(id string, kv ...string) error { return s.waSay(ctx, sc.ch, sc.addr, "", sc.t(id, kv...)) }
	via := "sms"
	if s.WhatsApp != nil && !s.PhoneCodesToChat {
		via = "whatsapp"
	}
	code, outcome := otpCode(), ""
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_code_issue($1, 'sign_in', NULL, $2, $3, $4::interval, $5)`, st.Number, code, via, phoneCodeTTL.String(), phoneCodeMaxSends).Scan(&outcome); err != nil {
		return err
	}
	if outcome != "ok" {
		return say("tg.join.too_many")
	}
	var sent phoneSent
	var err error
	if s.PhoneCodesToChat {
		sent, err = s.phoneCodeToChat(ctx, st.Number, "sign_in", nil, code)
	} else {
		sent.Via, err = s.sendPhoneCode(ctx, st.Number, "", code)
	}
	var went *string
	if err == nil {
		went = &sent.Via
	}
	if _, werr := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_phone_code_went($1, 'sign_in', $2)`, st.Number, went); werr != nil {
		s.Logger.Warn("telegram join: how a code went was not kept", "err", werr)
	}
	if err != nil {
		s.Logger.Warn("telegram join: the code was not sent", "err", err)
		return say("tg.join.not_sent")
	}
	st.Step = suJoinCode
	if err := s.signupSave(ctx, sc, st); err != nil {
		return err
	}
	return say("tg.join.code_sent", "number", whatsapp.MaskNumber(st.Number))
}

// tgJoinTry links the account the code signs in to.
func (s *Server) tgJoinTry(ctx context.Context, sc *signupChat, st *signupState, code string) error {
	say := func(id string, kv ...string) error { return s.waSay(ctx, sc.ch, sc.addr, "", sc.t(id, kv...)) }
	if !s.loginLimiter("tg-join-code:" + sc.addr).Allow() {
		return say("tg.join.too_many")
	}
	var outcome string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_code_check($1, 'sign_in', NULL, $2, $3, NULL)`, st.Number, code, phoneCodeMaxFailures).Scan(&outcome); err != nil {
		return err
	}
	switch outcome {
	case "ok":
	case "locked":
		return say("tg.join.too_many")
	default:
		return say("tg.join.code_wrong")
	}
	if err := s.signupDrop(ctx, sc.addr); err != nil {
		return err
	}
	// As it stands now: what was true when the code was offered.
	var user uuid.UUID
	var status string
	var codes, hasPhone bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, status, chat_signin, has_phone FROM taskiem_auth_phone_user($1)`, st.Number).Scan(&user, &status, &codes, &hasPhone)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	tenants, terr := s.tenantsOf(ctx, user)
	if terr != nil {
		return terr
	}
	if err != nil || status != "active" || !codes || len(tenants) > 0 {
		return say("tg.link_invalid", "where", s.accountWhere())
	}
	token, err := s.tgJoinToken(ctx, user, sc.tg.FromID, sc.tg.Username)
	if err != nil {
		return err
	}
	done, _, err := s.tgJoinBind(ctx, user, "telegram", token, "telegram_code")
	if err != nil {
		return err
	}
	switch done {
	case "ok":
		return s.tgHello(ctx, s.Telegram, sc.addr, user, sc.lang, true)
	case "has":
		return say("tg.join.has", "where", s.accountWhere())
	}
	return say("tg.link_taken")
}

// waJoined is the owner's Yes or No to a Telegram account or a WhatsApp
// number, in their Taskiem chat.
func (s *Server) waJoined(ctx context.Context, c *chat) (bool, error) {
	on, words := "telegram", "tg.join."
	what, ours := strings.CutPrefix(c.in.Reply, tgJoinPrefix)
	if !ours {
		on, words = "whatsapp", "wa.join."
		what, ours = strings.CutPrefix(c.in.Reply, waJoinPrefix)
	}
	yes, token, ok := strings.Cut(what, ":")
	if !ours || !ok {
		return false, nil
	}
	if c.ch.Name() != "web" || on == "telegram" && s.Telegram == nil || on == "whatsapp" && s.WhatsApp == nil {
		// Yes is said in Taskiem itself, never in another chat.
		return true, c.say(ctx, s, c.t("tg.button_expired"))
	}
	if yes != "y" {
		var channel, address string
		var username *string
		err := s.Store.Pool.QueryRow(ctx, `SELECT channel, address, username FROM taskiem_chat_link_take($1, $2)`, chatLinkHash(token), c.p.UserID).Scan(&channel, &address, &username)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return true, err
		}
		if err == nil {
			if err := s.auditEverywhere(ctx, c.p.UserID, "auth.link_refused", map[string]any{"channel": channel, "chat": chatLinkWhat(channel, address, deref(username)), "via": on + "_number"}); err != nil {
				return true, err
			}
		}
		return true, c.say(ctx, s, c.t("tg.join.refused"))
	}
	done, addr, err := s.tgJoinBind(ctx, c.p.UserID, on, token, on+"_number")
	if err != nil {
		return true, err
	}
	switch done {
	case "ok":
		user := c.p.UserID
		s.background(ctx, "chat joined", func(ctx context.Context) {
			if err := s.signupDrop(ctx, addr); err != nil {
				s.Logger.Warn("chat join: ending the ask", "err", err)
			}
			if on == "whatsapp" {
				if err := s.waHello(ctx, addr, user); err != nil {
					s.Logger.Warn("whatsapp join: greeting", "err", err)
				}
				return
			}
			if err := s.tgHello(unkept(ctx), s.Telegram, addr, user, s.chooseLang(ctx, uuid.Nil, addr, "").Tag, true); err != nil {
				s.Logger.Warn("telegram join: greeting", "err", err)
			}
		})
		return true, c.say(ctx, s, c.t(words+"owner_done"))
	case "has":
		return true, c.say(ctx, s, c.t(words+"has", "where", s.accountWhere()))
	case "taken":
		if on == "whatsapp" {
			return true, c.say(ctx, s, c.t("wa.join.taken"))
		}
		return true, c.say(ctx, s, c.t("tg.link_taken"))
	}
	return true, c.say(ctx, s, c.t(words+"owner_late"))
}

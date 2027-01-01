package api

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/plain"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/sender"
)

// What a phone shows of a push (docs/spec/chat-push.md, "What a phone
// shows"): a chat's unread messages together, whose face it is, which
// business of the person's it is for, and Reply and Mark as read from the
// notification itself. What is kept sealed (a customer's name and words, a
// person's messages) is opened as the push is sent, and kept nowhere.

// pushLines is how many of a chat's messages a notification shows.
const pushLines = 6

// convKind is a kind of conversation, in a notification's own tokens.
type convKind byte

const (
	convLink     convKind = 'l' // with a linked business
	convCustomer convKind = 'c' // a business's, with a customer
	convShop     convKind = 'y' // a person's, with a business
	convPerson   convKind = 'p' // between two people
	convGroup    convKind = 'g'
)

// drawnChat is what a chat's notification shows.
type drawnChat struct {
	kind  convKind
	id    uuid.UUID
	title string // "": as queued
	body  string // "": as queued
	group bool
	lines []push.Line
	// face names a picture (signFace), "" for none.
	face   byte
	faceID uuid.UUID
}

// The pictures a notification may show, each as its own page serves it to
// this person.
const (
	faceLink  byte = 'l' // a linked business's logo
	faceShop  byte = 'y' // the logo of a business the person chats with (by the conversation)
	facePeer  byte = 'p' // a person's photo
	faceGroup byte = 'g'
)

// noteWords is a message as a notification says it: its words, with what
// it came with ("📷 Photo").
func noteWords(kind, name, body string) string {
	body = strings.Join(strings.Fields(plain.Unmarked(body)), " ")
	mark, word := "", ""
	switch kind {
	case "":
		return body
	case "photo":
		mark, word = "📷", "Photo"
	case "voice":
		mark, word = "🎤", "Voice note"
	case "location":
		mark, word = "📍", "Location"
	default:
		mark, word = "📎", "File"
		if name != "" {
			word = name
		}
	}
	if body == "" || strings.EqualFold(body, word) {
		return mark + " " + word
	}
	return mark + " " + body
}

// linkSaid is a linked business's message as a notification says it: a
// document says only what it is.
func linkSaid(m links.Message) string {
	if m.Kind == "card" {
		return "Sent you a document"
	}
	if m.Attachment != nil {
		return noteWords(m.Attachment.Kind, m.Attachment.Name, m.Body)
	}
	return noteWords("", "", m.Body)
}

// chatOfPush names the conversation a push tells a message of; false for a
// push that tells of something else.
func chatOfPush(q push.Queued) (convKind, uuid.UUID, bool) {
	var k convKind
	id := q.Tag
	switch q.Kind {
	case push.KindBusiness:
		k = convLink
	case push.KindCustomers:
		k, id = convCustomer, strings.TrimPrefix(q.Tag, "c-")
	case push.KindYou:
		k, id = convShop, strings.TrimPrefix(q.Tag, "you:")
	case push.KindPerson:
		k, id = convPerson, strings.TrimPrefix(q.Tag, "person:")
	case push.KindGroup:
		k, id = convGroup, strings.TrimPrefix(q.Tag, "group:")
	default:
		return 0, uuid.Nil, false
	}
	// A person's and a group's pushes are messages; the others say so.
	if !q.Look.Chat && k != convPerson && k != convGroup {
		return 0, uuid.Nil, false
	}
	u, err := uuid.Parse(id)
	return k, u, err == nil
}

// drawChatTx reads what a chat's notification shows, in the push's scope:
// what the person (or the business) has not read of it, oldest first.
func (s *Server) drawChatTx(ctx context.Context, tx pgx.Tx, tenant, person uuid.UUID, k convKind, id uuid.UUID) (drawnChat, error) {
	d := drawnChat{kind: k, id: id}
	var err error
	switch k {
	case convLink:
		err = drawLinkTx(ctx, tx, tenant, &d)
	case convCustomer:
		err = s.drawCustomerTx(ctx, tx, tenant, &d)
	case convShop:
		err = drawShopTx(ctx, tx, person, &d)
	case convPerson:
		err = s.drawPersonTx(ctx, tx, person, &d)
	case convGroup:
		err = s.drawGroupTx(ctx, tx, person, &d)
	}
	slices.SortStableFunc(d.lines, func(a, b push.Line) int { return int(min(max(a.At-b.At, -1), 1)) })
	return d, err
}

func drawLinkTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d *drawnChat) error {
	list, err := links.UnreadTx(ctx, tx, tenant, d.id, pushLines)
	if err != nil {
		return err
	}
	for _, m := range list {
		if said := linkSaid(m); said != "" {
			d.lines = append(d.lines, push.NewLine(m.SenderName, said, m.CreatedAt))
			d.group = d.group || m.SenderName != ""
		}
	}
	l, err := links.GetTx(ctx, tx, d.id)
	if errors.Is(err, links.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	d.face, d.faceID = faceLink, l.Business
	return nil
}

func (s *Server) drawCustomerTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d *drawnChat) error {
	// The chat as the list shows it: both lines of a customer's thread are
	// one, under the app's.
	if err := tx.QueryRow(ctx, `SELECT COALESCE(linked_to, id) FROM customer_conversations WHERE tenant_id = $1 AND id = $2`, tenant, d.id).Scan(&d.id); err != nil {
		return err
	}
	vs, _, err := s.customerThreadsWith(ctx, tx, tenant, `AND c.id = $2`, []any{d.id}, 1, true)
	if err != nil || len(vs) == 0 {
		return err
	}
	d.title = vs[0].Name
	rows, err := tx.Query(ctx, `SELECT m.body, m.card, m.attachment, m.created_at FROM customer_messages m
		JOIN customer_conversations c ON c.tenant_id = m.tenant_id AND c.id = m.conversation_id
		WHERE m.tenant_id = $1 AND (c.id = $2 OR c.linked_to = $2) AND NOT m.mine AND m.read_at IS NULL ORDER BY m.created_at DESC LIMIT $3`, tenant, d.id, pushLines)
	if err != nil {
		return err
	}
	type raw struct {
		body   []byte
		card   *customerCard
		attach map[string]any
		at     time.Time
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var x raw
		return x, r.Scan(&x.body, &x.card, &x.attach, &x.at)
	})
	if err != nil {
		return err
	}
	for _, x := range list {
		body, err := s.openCustomerText(ctx, tx, tenant, x.body)
		if err != nil {
			return err
		}
		if err := s.openCustomerCard(ctx, tx, tenant, x.card); err != nil {
			return err
		}
		if said := customerSaid(body, x.card, x.attach); said != "" {
			d.lines = append(d.lines, push.NewLine("", said, x.at))
		}
	}
	if len(d.lines) > 0 {
		d.body = d.lines[0].Text // the newest
	}
	return nil
}

// customerSaid is a message between a customer and a business as a
// notification says it.
func customerSaid(body string, card *customerCard, attach map[string]any) string {
	kind, _ := attach["kind"].(string)
	name, _ := attach["name"].(string)
	if kind != "" || body != "" {
		return noteWords(kind, name, body)
	}
	switch {
	case card != nil && card.Title != "":
		return noteWords("", "", card.Title)
	case card != nil:
		return "Sent you a card"
	}
	return ""
}

func drawShopTx(ctx context.Context, tx pgx.Tx, person uuid.UUID, d *drawnChat) error {
	rows, err := tx.Query(ctx, `SELECT sender_name, body, card, attachment, created_at FROM person_messages
		WHERE person_id = $1 AND conversation_id = $2 AND NOT mine AND read_at IS NULL ORDER BY created_at DESC LIMIT $3`, person, d.id, pushLines)
	if err != nil {
		return err
	}
	d.face, d.faceID = faceShop, d.id
	defer rows.Close()
	for rows.Next() {
		var from, body string
		var card *customerCard
		var attach map[string]any
		var at time.Time
		if err := rows.Scan(&from, &body, &card, &attach, &at); err != nil {
			return err
		}
		if said := customerSaid(body, card, attach); said != "" {
			d.lines = append(d.lines, push.NewLine(from, said, at))
			d.group = d.group || from != ""
		}
	}
	return rows.Err()
}

func (s *Server) drawPersonTx(ctx context.Context, tx pgx.Tx, person uuid.UUID, d *drawnChat) error {
	c, err := peopleCopyTx(ctx, tx, person, d.id.String(), false)
	if err != nil {
		return err
	}
	if c.Peer != nil {
		d.face, d.faceID = facePeer, *c.Peer
	}
	key, err := s.keys().KeyTx(ctx, tx, person, false)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT `+peopleMessageCols+` FROM people_messages
		WHERE person_id = $1 AND chat_id = $2 AND NOT mine AND read_at IS NULL AND deleted_at IS NULL ORDER BY created_at DESC LIMIT $3`, person, d.id, pushLines)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (peopleRow, error) { return scanPeopleRow(r) })
	if err != nil {
		return err
	}
	for _, m := range list {
		_, open := m.view(key, person)
		if said := personSaid(m.Kind, attachKind(m.attach), open); said != "" {
			d.lines = append(d.lines, push.NewLine("", said, m.CreatedAt))
		}
	}
	return nil
}

// personSaid is a person's message as a notification says it.
func personSaid(kind string, attach *string, v peopleSealed) string {
	switch {
	case kind == "location":
		return noteWords("location", "", "")
	case kind == "media" && attach != nil:
		return noteWords(*attach, v.Name, v.Body)
	}
	return noteWords("", "", previewOf(kind, attach, v))
}

func (s *Server) drawGroupTx(ctx context.Context, tx pgx.Tx, person uuid.UUID, d *drawnChat) error {
	d.group, d.face, d.faceID = true, faceGroup, d.id
	key, err := s.keys().GroupKeyTx(ctx, tx, d.id)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, groupMsgSelect+` AND x.kind <> 'event' AND x.deleted_at IS NULL AND x.sender_id IS DISTINCT FROM $1
		AND x.created_at > (SELECT g.read_upto FROM group_members g WHERE g.group_id = $2 AND g.person_id = $1) ORDER BY x.created_at DESC LIMIT $3`, person, d.id, pushLines)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (groupMsgRow, error) { return scanGroupMsg(r) })
	if err != nil {
		return err
	}
	var from []uuid.UUID
	for _, m := range list {
		if m.sender != nil {
			from = append(from, *m.sender)
		}
	}
	names, _, err := s.groupNamesTx(ctx, tx, person, from)
	if err != nil {
		return err
	}
	for _, m := range list {
		open, err := openGroupSealed(key, d.id, m.id, m.sealed)
		if err != nil {
			continue
		}
		name := peopleGoneName
		if m.sender != nil && names[*m.sender] != "" {
			name = names[*m.sender]
		}
		if said := personSaid(m.kind, attachKind(m.attach), open); said != "" {
			d.lines = append(d.lines, push.NewLine(name, said, m.createdAt))
		}
	}
	return nil
}

// payloadOf is what a queued push says, and shows on a phone: the same for
// each of its person's devices, but for the notification's own buttons
// (actFor). chat is its conversation, when it tells of a message there.
func (s *Server) payloadOf(q push.Queued, tenant uuid.UUID, in string, chat *drawnChat) push.Payload {
	// The words are often a chat app's too, with its *bold*: a phone would
	// show the stars.
	p := push.Payload{Title: plain.Unmarked(q.Title), Body: plain.Unmarked(q.Body), Link: q.Link, Tag: q.Tag, Icon: q.Icon, Kind: q.Kind, In: in,
		More: plain.Unmarked(q.Look.More), Sign: q.Look.Sign, Who: q.Look.Who, Buttons: q.Look.Buttons, Hidden: q.Look.Hidden}
	if tenant != uuid.Nil {
		p.Business = tenant.String() // on You, in no business
		// A chat's tag is its own. The others' ("money_out:2027-01-04") are
		// the same in every business: one of two businesses would take the
		// other's off the phone.
		if _, err := uuid.Parse(strings.TrimPrefix(q.Tag, "c-")); err != nil {
			p.Tag = q.Tag + "@" + tenant.String()
		}
	}
	if kind, id, ok := strings.Cut(q.Look.Face, ":"); ok && kind == "business" {
		if business, err := uuid.Parse(id); err == nil && tenant != uuid.Nil {
			p.Face = s.signFace(tenant, q.User, faceLink, business)
		}
	}
	if q.Kind == push.KindRequest || q.Kind == push.KindGroupInvite || q.Kind == push.KindBusiness {
		p.Who = p.Title // a name of someone's
	}
	if chat == nil {
		return p
	}
	if chat.title != "" {
		p.Title = plain.Unmarked(chat.title)
	}
	if chat.body != "" {
		p.Body = chat.body
	}
	p.Who, p.Group, p.Lines = p.Title, chat.group, chat.lines
	if chat.face != 0 {
		p.Face = s.signFace(tenant, q.User, chat.face, chat.faceID)
	}
	return p
}

// drawChats reads the conversations of a batch's pushes: a business's once
// for everyone told. One that cannot be read is told in the words queued.
func (s *Server) drawChats(ctx context.Context, tenant, person uuid.UUID, queued []push.Queued) map[string]*drawnChat {
	out := map[string]*drawnChat{}
	for _, q := range queued {
		k, id, ok := chatOfPush(q)
		if _, done := out[q.Tag]; !ok || done {
			continue
		}
		out[q.Tag] = nil
		var d drawnChat
		err := s.pushScopeTx(ctx, tenant, person, func(tx pgx.Tx) error {
			var err error
			d, err = s.drawChatTx(ctx, tx, tenant, person, k, id)
			return err
		})
		if err != nil {
			s.Logger.Warn("push: a chat's messages not read", "tenant", tenant, "chat", string(k), "err", err)
			continue
		}
		out[q.Tag] = &d
	}
	return out
}

// pushInTx is the name the notifications of a business's people carry, so
// someone with two businesses knows which it is for.
func pushInTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (string, error) {
	var name string
	err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name)
	return sender.CleanName(name), err
}

// --- the notification's own tokens ---

// A notification reaches a phone with nobody holding it, and with the app
// closed, where its sign-in cannot be used. So it carries two tokens signed
// with the chat links' key: one for its picture (for a day, read only), and
// one for its own Reply and Mark as read, good for a week in that one
// conversation, for that person, on that phone. Each use checks again what
// the page would: the person still allowed, the phone still signed in.

const (
	faceTokenLife = 24 * time.Hour
	actTokenLife  = 7 * 24 * time.Hour
)

type pushToken struct {
	tenant, person, device, id uuid.UUID
	kind                       byte
	until                      time.Time
}

const pushTokenBody = 4*16 + 1 + 8

func pushTokenMAC(key []byte, use string, body []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("taskiem/push-" + use + "/v1\x00"))
	m.Write(body)
	return m.Sum(nil)[:16]
}

// signPush signs a token for use ("face" or "act"); "" with no key set.
func (s *Server) signPush(use string, t pushToken) string {
	if s.ChatLinks == nil || len(s.ChatLinks.Key) < 32 {
		return ""
	}
	b := make([]byte, 0, pushTokenBody+16)
	for _, id := range []uuid.UUID{t.tenant, t.person, t.device, t.id} {
		b = append(b, id[:]...)
	}
	b = append(b, t.kind)
	b = binary.BigEndian.AppendUint64(b, uint64(max(t.until.Unix(), 0))) //nolint:gosec // never negative
	return base64.RawURLEncoding.EncodeToString(append(b, pushTokenMAC(s.ChatLinks.Key, use, b)...))
}

var errPushToken = errors.New("api: not a notification's token")

func (s *Server) readPushToken(use, raw string) (pushToken, error) {
	var t pushToken
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || len(b) != pushTokenBody+16 || s.ChatLinks == nil || len(s.ChatLinks.Key) < 32 {
		return t, errPushToken
	}
	body := b[:pushTokenBody]
	if !hmac.Equal(b[pushTokenBody:], pushTokenMAC(s.ChatLinks.Key, use, body)) {
		return t, errPushToken
	}
	for i, id := range []*uuid.UUID{&t.tenant, &t.person, &t.device, &t.id} {
		copy(id[:], body[i*16:])
	}
	t.kind = body[64]
	t.until = time.Unix(int64(min(binary.BigEndian.Uint64(body[65:]), 1<<40)), 0) //nolint:gosec // bounded
	if time.Now().After(t.until) {
		return t, errPushToken
	}
	return t, nil
}

// signFace is the address of a picture for a person's notification.
func (s *Server) signFace(tenant, person uuid.UUID, face byte, id uuid.UUID) string {
	tok := s.signPush("face", pushToken{tenant: tenant, person: person, id: id, kind: face, until: time.Now().Add(faceTokenLife)})
	if tok == "" {
		return ""
	}
	return "/v1/push/face/" + tok
}

// actFor lets a device's notification of a chat answer in it.
func (s *Server) actFor(tenant uuid.UUID, t push.Target, chat *drawnChat) string {
	if chat == nil || t.Kind != push.App || t.Draws < push.Draws {
		return ""
	}
	return s.signPush("act", pushToken{tenant: tenant, person: t.User, device: t.ID, id: chat.id, kind: byte(chat.kind), until: time.Now().Add(actTokenLife)})
}

// pushPrincipal is a token's person as they stand now, in its business or
// on their own side.
func (s *Server) pushPrincipal(ctx context.Context, t pushToken) (*Principal, error) {
	if t.tenant == uuid.Nil {
		var active bool
		err := db.InPersonTx(ctx, s.Store.Pool, t.person, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT status = 'active' AND deleted_at IS NULL FROM users WHERE id = $1`, t.person).Scan(&active)
		})
		if err != nil || !active {
			return nil, errors.Join(errNotMember, err)
		}
		return &Principal{UserID: t.person, Personal: true, Permissions: map[string]bool{}, AuthMethod: "notification"}, nil
	}
	p, err := s.principalOf(ctx, t.tenant, t.person)
	if err != nil {
		return nil, err
	}
	p.AuthMethod = "notification"
	return p, nil
}

// asPerson hands a request to a route's own handler as p, as that route
// would be asked: its area on, its permission held (h carries it).
func (s *Server) asPerson(w http.ResponseWriter, r *http.Request, p *Principal, method, path string, params map[string]string, body any, h http.Handler) {
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	rc := chi.NewRouteContext()
	for k, v := range params {
		rc.URLParams.Add(k, v)
	}
	ctx := context.WithValue(context.WithValue(r.Context(), chi.RouteCtxKey, rc), ctxKey{}, p)
	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewReader(raw))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = r.RemoteAddr
	req, ok := s.areaGate(w, req, p)
	if !ok {
		return
	}
	h.ServeHTTP(w, req)
}

// pushFace is GET /v1/push/face/{token}: a notification's picture, as the
// person may see it now; nothing there (their letters are shown) is a 404.
func (s *Server) pushFace(w http.ResponseWriter, r *http.Request) {
	t, err := s.readPushToken("face", chi.URLParam(r, "token"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p, err := s.pushPrincipal(r.Context(), t)
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	id := t.id.String()
	switch t.kind {
	case faceLink:
		s.asPerson(w, r, p, http.MethodGet, "/v1/links/"+id+"/logo?size=320", map[string]string{"business": id}, nil, http.HandlerFunc(s.linkLogo))
	case faceShop:
		s.asPerson(w, r, p, http.MethodGet, "/v1/me/chats/"+id+"/logo?size=320", map[string]string{"id": id}, nil, http.HandlerFunc(s.doorShopLogo))
	case facePeer:
		s.asPerson(w, r, p, http.MethodGet, "/v1/people/"+id+"/photo", map[string]string{"id": id}, nil, http.HandlerFunc(s.personPhoto))
	case faceGroup:
		s.asPerson(w, r, p, http.MethodGet, "/v1/me/groups/"+id+"/photo", map[string]string{"id": id}, nil, http.HandlerFunc(s.groupPhoto))
	default:
		s.fail(w, r, pgx.ErrNoRows)
	}
}

// doorShopLogo serves the logo of the business a person chats with.
func (s *Server) doorShopLogo(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil || s.Media == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var business uuid.UUID
	var urls map[string]string
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.shop", nil, func(tx pgx.Tx, c personChat) error {
		business = c.Business
		return tx.QueryRow(r.Context(), `SELECT m.urls FROM business_profile p JOIN storefront_media m ON m.tenant_id = p.tenant_id AND m.id = p.logo_media
			AND m.moderation <> 'rejected' WHERE p.tenant_id = $1`, c.Business).Scan(&urls)
	})
	if err != nil || len(urls) == 0 {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	s.sendBusinessImage(w, r, business, urls)
}

// pushAct is POST /v1/push/act {token, do: "reply"|"read", text?, id?}: a
// notification's own Reply or Mark as read, through the conversation's own
// route, for the person it was sent to, while the phone it was sent to is
// still theirs. id is one the phone made for this reply, so one sent again
// is not said twice.
func (s *Server) pushAct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.limiter("push-act-ip:"+clientIP(r), time.Second, 60).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many tries. Wait a moment and try again.")
		return
	}
	var in struct {
		Token string    `json:"token"`
		Do    string    `json:"do"`
		Text  string    `json:"text"`
		ID    uuid.UUID `json:"id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	gone := func() { writeErr(w, http.StatusUnauthorized, "Open Taskiem to do this.") }
	t, err := s.readPushToken("act", in.Token)
	if err != nil {
		gone()
		return
	}
	var method string
	if err := s.pushScopeTx(ctx, t.tenant, t.person, func(tx pgx.Tx) error {
		var err error
		method, err = push.DeviceSessionTx(ctx, tx, t.tenant, t.person, t.device)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	p, err := s.pushPrincipal(ctx, t)
	if err != nil || method == "" || method == heldSession {
		gone()
		return
	}
	if t.tenant != uuid.Nil && method != "passkey" {
		// Held to passkeys there, as every request of the app is (auth.go).
		h, err := s.passkeyHoldOf(ctx, t.person, t.tenant, p.Permissions)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if h.held && (!h.has || method != "sso") {
			gone()
			return
		}
	}
	id := t.id.String()
	var path, param string
	var send, read http.Handler
	switch convKind(t.kind) {
	case convLink:
		path, param = "/v1/link-chats/"+id, "link"
		send = s.need(PermChatTrade)(s.tenantWide(http.HandlerFunc(s.sendLinkMessage)))
		read = http.HandlerFunc(s.readLinkChat)
	case convCustomer:
		path, param = "/v1/customer-chats/"+id, "id"
		send = s.need(PermOrders)(s.tenantWide(http.HandlerFunc(s.replyCustomer)))
		read = s.need(PermOrders)(http.HandlerFunc(s.readCustomerChat))
	case convShop:
		path, param, send, read = "/v1/me/chats/"+id, "id", http.HandlerFunc(s.sendPersonMessage), http.HandlerFunc(s.readPersonChat)
	case convPerson:
		path, param, send, read = "/v1/me/people/"+id, "id", http.HandlerFunc(s.sendPeopleMessage), http.HandlerFunc(s.readPeopleChat)
	case convGroup:
		path, param, send, read = "/v1/me/groups/"+id, "id", http.HandlerFunc(s.sendGroupMessage), http.HandlerFunc(s.readGroup)
	default:
		gone()
		return
	}
	params := map[string]string{param: id}
	switch in.Do {
	case "reply":
		text := strings.TrimSpace(in.Text)
		if text == "" || in.ID == uuid.Nil {
			s.fail(w, r, fmt.Errorf("%w: a reply has its words and an id", errBadRequest))
			return
		}
		rec := &subRecorder{header: http.Header{}}
		s.asPerson(rec, r, p, http.MethodPost, path+"/messages", params, map[string]any{"text": text, "client_id": in.ID}, send)
		if rec.status >= 300 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(rec.status)
			_, _ = w.Write(rec.body.Bytes())
			return
		}
		// Answered is read.
		s.asPerson(&subRecorder{header: http.Header{}}, r, p, http.MethodPost, path+"/read", params, nil, read)
		w.WriteHeader(http.StatusNoContent)
	case "read":
		rec := &subRecorder{header: http.Header{}}
		s.asPerson(rec, r, p, http.MethodPost, path+"/read", params, nil, read)
		if rec.status >= 300 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(rec.status)
			_, _ = w.Write(rec.body.Bytes())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		s.fail(w, r, fmt.Errorf("%w: do is reply or read", errBadRequest))
	}
}

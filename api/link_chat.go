package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The conversation between linked businesses, L3 (docs/spec/business-links.md
// §5.5, §8): the web's door to it (the Chat page), the cards Taskiem
// writes into both sides as documents move, telling the other side's
// people on their phones, and "ask Dangote …" from chat.

// PermChatTrade writes in conversations with linked businesses; every
// member reads them.
const PermChatTrade = access.ChatTrade

func (s *Server) linkChatRoutes(r chi.Router) {
	write := s.need(PermChatTrade)
	paced := s.linkWriteLimit
	r.Get("/chat/stream", s.chatStream)
	r.Get("/link-chats", s.listLinkChats)
	r.Get("/link-chats/changes", s.linkChatChanges)
	r.Get("/link-chats/search", s.searchLinkChats)
	r.Get("/link-chats/thread", s.linkThread)
	r.Get("/link-chats/starred", s.starredLinkMessages)
	r.Get("/link-chats/{link}/messages", s.linkMessages)
	// A send is paced inside its handler, after a repeat of it has been
	// answered (a retry costs the person nothing).
	r.With(write, s.tenantWide).Post("/link-chats/{link}/messages", s.sendLinkMessage)
	r.With(write, s.tenantWide).Post("/link-chats/{link}/files", s.sendLinkFile)
	r.Get("/link-chats/{link}/files/{id}", s.linkFile)
	r.Get("/link-chats/{link}/previews/{id}", s.linkPreviewImage)
	r.Get("/link-chats/{link}/items", s.linkChatItems)
	r.Get("/link-chats/{link}/photo", s.linkChatPhoto)
	r.Get("/link-chats/{link}/refs", s.linkChatRefs)
	r.Get("/link-chats/{link}/card", s.linkChatCard)
	r.Post("/link-chats/{link}/read", s.readLinkChat)
	r.With(write, s.tenantWide).Post("/link-chats/{link}/report", s.reportLinkChat)
	r.With(write, s.tenantWide).Post("/link-chats/{link}/typing", s.linkTyping)
	r.With(write, s.tenantWide, paced).Post("/link-chats/{link}/forward", s.forwardLinkMessage)
	r.With(write, s.tenantWide).Post("/link-chats/{link}/messages/{id}/hide", s.hideLinkMessage)
	// Editing a sent message (message_edits.go); its earlier wordings are
	// for those who read the audit log.
	r.With(write, s.tenantWide).Patch("/link-chats/{link}/messages/{id}", s.editLinkMessage)
	r.With(s.need(PermAuditRead)).Get("/link-chats/{link}/messages/{id}/edits", s.linkMessageEdits)
	r.With(write, s.tenantWide, paced).Put("/link-chats/{link}/messages/{id}/reaction", s.reactLinkMessage)
	r.With(write, s.tenantWide).Delete("/link-chats/{link}/messages/{id}/reaction", s.unreactLinkMessage)
	r.With(s.tenantWide).Put("/link-chats/{link}/messages/{id}/star", s.starLinkMessage)
	r.With(s.tenantWide).Delete("/link-chats/{link}/messages/{id}/star", s.unstarLinkMessage)
	r.With(write, s.tenantWide).Put("/link-chats/{link}", s.putLinkChat)
}

// linkWriteLimit paces one person's writes into conversations (a message,
// a file, a forward), as the Taskiem conversation's are paced
// (chat_history.go): a burst, then one every two seconds.
func (s *Server) linkWriteLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.allowLinkWrite(w, r) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

// allowLinkWrite takes one of the person's writes into conversations, or
// answers 429 and says false. A message or a file takes it after a repeat of
// the send has been answered, so a Retry is never refused as too fast.
func (s *Server) allowLinkWrite(w http.ResponseWriter, r *http.Request) bool {
	p := principalFrom(r.Context())
	if !s.limiter("link-chat:"+p.Actor(), 2*time.Second, 20).Allow() {
		writeErr(w, http.StatusTooManyRequests, "slow down: a moment between messages")
		return false
	}
	return true
}

func linkParam(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "link"))
	if err != nil {
		return id, pgx.ErrNoRows
	}
	return id, nil
}

type linkChatsOut struct {
	Conversations []links.Conversation `json:"conversations"`
}

// listLinkChats is GET /v1/link-chats: a conversation per linked business,
// the newest first, with its last message and unread count.
func (s *Server) listLinkChats(w http.ResponseWriter, r *http.Request) {
	var out linkChatsOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Conversations, err = links.ConversationsTx(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// linkChangesBatch is the most messages one answer of changes carries.
const linkChangesBatch = 500

// linkChangesLookBack is how far behind now an answer's cursor stays: a
// change stamped a moment before another may commit after it (the stream's
// look-back, chat_stream.go), so it is read again next time rather than
// missed. Read twice, a change is the same.
const linkChangesLookBack = 10 * time.Second

type linkChangesOut struct {
	// Messages changed since (written, read, reacted to), as their pages
	// carry them.
	Messages []links.Message `json:"messages"`
	// Gone are the messages deleted for this side since.
	Gone []linkGone `json:"gone"`
	// Until is where the next ask goes on from (?since=).
	Until time.Time `json:"until"`
	// More: a full batch; ask again from Until at once.
	More bool `json:"more"`
}

type linkGone struct {
	ID   uuid.UUID `json:"id"`
	Link uuid.UUID `json:"link"`
}

// linkChatChanges is GET /v1/link-chats/changes?since=: what changed in the
// conversations since a time, for a phone that kept them while it was
// closed or offline (docs/spec/mobile-app-explore-and-offline.md K3). With
// no since, nothing changed is listed: the answer's until is where to begin.
func (s *Server) linkChatChanges(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	now := time.Now()
	out := linkChangesOut{Messages: []links.Message{}, Gone: []linkGone{}, Until: now.Add(-linkChangesLookBack)}
	v := r.URL.Query().Get("since")
	if v == "" {
		writeJSON(w, http.StatusOK, out)
		return
	}
	since, err := time.Parse(time.RFC3339Nano, v)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: since is a time (RFC 3339)", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		refs, err := links.ChangedRefsTx(r.Context(), tx, p.TenantID, since, linkChangesBatch)
		if err != nil {
			return err
		}
		var pairs []uuid.UUID
		for _, c := range refs {
			if c.Hidden {
				out.Gone = append(out.Gone, linkGone{ID: c.Pair, Link: c.Link})
			} else {
				pairs = append(pairs, c.Pair)
			}
		}
		if out.Messages, err = links.MessagesByPairTx(r.Context(), tx, p.TenantID, pairs); err != nil {
			return err
		}
		if err := links.DecorateTx(r.Context(), tx, p.TenantID, viewerOf(p), out.Messages); err != nil {
			return err
		}
		if len(refs) == linkChangesBatch {
			// More waiting: on from the last of these.
			out.More = true
			out.Until = refs[len(refs)-1].At
		}
		return nil
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	// Never back before where this ask began.
	if out.Until.Before(since) {
		out.Until = since
	}
	writeJSON(w, http.StatusOK, out)
}

type linkMessagesOut struct {
	Messages []links.Message `json:"messages"`
	// Typing: someone on the other side is typing now.
	Typing bool `json:"typing,omitempty"`
}

// linkMessages is GET /v1/link-chats/{link}/messages: a page of the
// conversation, oldest first: ?before= (older), ?after= (newer, for the
// open conversation to follow), ?around= (a message and those either side
// of it), ?q= (the messages saying it).
func (s *Server) linkMessages(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var p links.Page
	for k, to := range map[string]**time.Time{"before": &p.Before, "after": &p.After} {
		if v := r.URL.Query().Get(k); v != "" {
			t, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				s.fail(w, r, fmt.Errorf("%w: %s is a time (RFC 3339)", errBadRequest, k))
				return
			}
			*to = &t
		}
	}
	if v := r.URL.Query().Get("around"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: around is a message id", errBadRequest))
			return
		}
		p.Around = &id
	}
	p.Q = r.URL.Query().Get("q")
	if v := r.URL.Query().Get("limit"); v != "" {
		p.Limit, _ = strconv.Atoi(v)
	}
	var out linkMessagesOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := links.GetTx(r.Context(), tx, link); err != nil {
			return err
		}
		var err error
		if out.Messages, err = links.MessagesTx(r.Context(), tx, principalFrom(r.Context()).TenantID, link, p); err != nil {
			return err
		}
		if err = links.DecorateTx(r.Context(), tx, principalFrom(r.Context()).TenantID, viewerOf(principalFrom(r.Context())), out.Messages); err != nil {
			return err
		}
		out.Typing, err = links.TypingOfTx(r.Context(), tx, link)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// searchLinkChats is GET /v1/link-chats/search?q=: messages saying it,
// across conversations.
func (s *Server) searchLinkChats(w http.ResponseWriter, r *http.Request) {
	var out linkMessagesOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Messages, err = links.SearchMessagesTx(r.Context(), tx, principalFrom(r.Context()).TenantID, r.URL.Query().Get("q"), 20)
		if err != nil {
			return err
		}
		return links.DecorateTx(r.Context(), tx, principalFrom(r.Context()).TenantID, viewerOf(principalFrom(r.Context())), out.Messages)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// linkThread is GET /v1/link-chats/thread?doc=bill&reference=INV-0042: a
// document's thread, its cards and the replies to them.
func (s *Server) linkThread(w http.ResponseWriter, r *http.Request) {
	doc, ref := r.URL.Query().Get("doc"), strings.TrimSpace(r.URL.Query().Get("reference"))
	switch doc {
	case links.DocOrder, links.DocPurchase, links.DocInvoice, links.DocBill:
	default:
		s.fail(w, r, fmt.Errorf("%w: doc is order, purchase, invoice or bill", errBadRequest))
		return
	}
	var out linkMessagesOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Messages, err = links.ThreadTx(r.Context(), tx, principalFrom(r.Context()).TenantID, doc, ref)
		if err != nil {
			return err
		}
		return links.DecorateTx(r.Context(), tx, principalFrom(r.Context()).TenantID, viewerOf(principalFrom(r.Context())), out.Messages)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type linkMessageOut struct {
	Message links.Message `json:"message"`
	// Also are the other businesses the message named, with chat tools on:
	// each got it as its own message in our conversation with it.
	Also []alsoSent `json:"also,omitempty"`
	// Messages are what Taskiem said, for a "@Taskiem" (the message is then
	// the note it left in this conversation).
	Messages []TaskiemMessage `json:"messages,omitempty"`
}

// taskiemNote keeps what Taskiem answered a "@Taskiem" in a conversation
// with a linked business, as a note on this side only.
func (s *Server) taskiemNote(ctx context.Context, p *Principal, link uuid.UUID, asked string, said []TaskiemMessage, client *uuid.UUID) (links.Message, error) {
	var note links.Message
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		if _, err := links.GetTx(ctx, tx, link); err != nil {
			return err
		}
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, p.UserID).Scan(&name); err != nil {
			return err
		}
		var err error
		note, err = links.TaskiemNoteTx(ctx, tx, p.TenantID, link, asked, taskiemAnswerWords(said), links.Sender{ID: p.Actor(), FirstName: firstWord(name)}, client)
		return err
	})
	return note, err
}

// taskiemAnswerWords is what Taskiem said, as plain words for a note: its
// lines, *bold* marks off; a menu as its line and where to pick from it.
func taskiemAnswerWords(said []TaskiemMessage) string {
	var out []string
	menu := false
	for _, m := range said {
		if m.Inbound {
			continue
		}
		switch m.Kind {
		case "text", "diary":
			if w := strings.TrimSpace(strings.ReplaceAll(m.Text, "*", "")); w != "" {
				out = append(out, w)
			}
		case "menu":
			var mm chatMenuMsg
			if json.Unmarshal([]byte(m.Text), &mm) == nil && strings.TrimSpace(mm.Line) != "" {
				out = append(out, strings.TrimSpace(strings.ReplaceAll(mm.Line, "*", "")))
			}
			menu = true
		}
	}
	if menu {
		out = append(out, "Pick what to do in your Taskiem chat.")
	}
	if len(out) == 0 {
		return "Taskiem answered in your Taskiem chat."
	}
	return strings.Join(out, "\n")
}

// alsoSent is how a copy to another business named in a message went.
type alsoSent struct {
	Link   uuid.UUID `json:"link"`
	Name   string    `json:"name"`
	Sent   bool      `json:"sent"`
	Reason string    `json:"reason,omitempty"`
}

// sendLinkMessage is POST /v1/link-chats/{link}/messages: a message to a
// linked business, written in both businesses at once; reply_to quotes a
// message (a card's: a reply about its document).
func (s *Server) sendLinkMessage(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Text     string       `json:"text"`
		ReplyTo  *uuid.UUID   `json:"reply_to"`
		Mentions []mentionRef `json:"mentions"`
		// ClientID is an id the sender made: the same send repeated (a retry
		// after a dropped connection) is answered with the first message.
		ClientID *uuid.UUID `json:"client_id"`
		// Preview: the card the composer showed ({id}), or false for none.
		Preview previewChoice `json:"preview"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if m, err := s.sentWith(r.Context(), p, link, in.ClientID); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	} else if m != nil {
		// A "@Taskiem" sent again (the first answer was lost on the way):
		// the note it left, without asking Taskiem a second time.
		if m.Kind == links.KindTaskiem {
			writeJSON(w, http.StatusOK, linkMessageOut{Message: *m})
			return
		}
		if !sameSend(m, in.Text) {
			s.fail(w, r, fmt.Errorf("%w: that client_id was used for a different message", errConflict))
			return
		}
		writeJSON(w, http.StatusOK, linkMessageOut{Message: *m})
		return
	}
	if !s.allowLinkWrite(w, r) {
		return
	}
	// "@Taskiem" is for the person's own Taskiem conversation, never the
	// business, whether or not chat tools are on (chat_tools.go).
	if text, tagged := cutTaskiem(in.Text); tagged {
		if p.UserID == uuid.Nil {
			s.fail(w, r, errForbidden)
			return
		}
		if !s.limiter("web-chat:"+p.UserID.String(), 3*time.Second, 20).Allow() {
			writeErr(w, http.StatusTooManyRequests, "slow down: a moment between messages")
			return
		}
		msgs, err := s.taskiemRun(r.Context(), p, whatsapp.Inbound{Type: "text", Text: text}, nil, uuid.Nil)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		// Nothing went to the business: Taskiem answered in the
		// person's own conversation with it, and the answer is kept
		// here as a note only this side sees.
		note, err := s.taskiemNote(r.Context(), p, link, strings.TrimSpace(in.Text), msgs, in.ClientID)
		if errors.Is(err, links.ErrDuplicate) {
			if first, ferr := s.sentWith(r.Context(), p, link, in.ClientID); ferr == nil && first != nil {
				note, err = *first, nil
			}
		}
		if err != nil {
			s.fail(w, r, linkMessageErr(err))
			return
		}
		writeJSON(w, http.StatusCreated, linkMessageOut{Message: note, Messages: msgs})
		return
	}
	var ments []links.Mention
	// The shares saved things make, recorded once the message is sent.
	var shares []*savedShareRecord
	// Saved things shared (S1 part 3) apart: asked first before what is
	// sensitive, each share recorded.
	others := slices.DeleteFunc(slices.Clone(in.Mentions), func(m mentionRef) bool { return m.Kind == "saved" })
	if len(others) > 0 {
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			ments, err = checkMentions(r.Context(), tx, p, link, in.Text, others)
			return err
		}); err != nil {
			s.fail(w, r, linkMessageErr(err))
			return
		}
	}
	if len(others) < len(in.Mentions) {
		var shared []links.Mention
		shared, shares, err = s.linkSavedMentions(r, link, in.Text, in.Mentions)
		if err != nil {
			if !shareConfirmFail(w, err) {
				var se customerSendErr
				if errors.As(err, &se) {
					writeErr(w, se.code, se.msg)
				} else {
					s.fail(w, r, linkMessageErr(err))
				}
			}
			return
		}
		ments = append(ments, shared...)
	}
	m, err := s.sendLink(withPreviewChoice(r.Context(), in.Preview), p, link, in.Text, links.SendOpts{ReplyTo: in.ReplyTo, Mentions: ments, ClientID: in.ClientID})
	if errors.Is(err, links.ErrDuplicate) {
		// The same send, repeated while the first was being written.
		if first, ferr := s.sentWith(r.Context(), p, link, in.ClientID); ferr == nil && first != nil {
			writeJSON(w, http.StatusOK, linkMessageOut{Message: *first})
			return
		}
	}
	if err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	for _, rec := range shares {
		s.recordShare(r, rec)
	}
	out := linkMessageOut{Message: m}
	// Chat tools: a business named in the words gets them too.
	var tools bool
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		tools, err = chatToolsOn(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.warn("link chat: reading the chat tools switch", "business", p.TenantID, "err", err) // the message went
	}
	if tools {
		out.Also = s.sendAlso(r.Context(), p, link, in.Text, ments)
	}
	writeJSON(w, http.StatusCreated, out)
}

// linkSavedMentions makes the cards of the saved things a message to a
// linked business shares (saved objects S1, part 3): the business's own or
// the sender's, each named in the words by its @name; the question, before
// what is sensitive, names the other business.
func (s *Server) linkSavedMentions(r *http.Request, link uuid.UUID, text string, refs []mentionRef) ([]links.Mention, []*savedShareRecord, error) {
	p := principalFrom(r.Context())
	person, err := personOf(r)
	if err != nil {
		return nil, nil, customerSendErr{http.StatusForbidden, "Saved things are shared by a person, not a key."}
	}
	var name string
	if err := s.tx(r, func(tx pgx.Tx) error {
		l, err := links.GetTx(r.Context(), tx, link)
		name = l.Name
		return err
	}); err != nil {
		return nil, nil, err
	}
	var out []links.Mention
	var recs []*savedShareRecord
	seen := map[uuid.UUID]bool{}
	for _, ref := range refs {
		if ref.Kind != "saved" {
			continue
		}
		if ref.Saved == nil {
			return nil, nil, customerSendErr{http.StatusBadRequest, "Choose the saved thing to share."}
		}
		if seen[ref.Saved.ID] {
			continue
		}
		seen[ref.Saved.ID] = true
		sh := *ref.Saved
		sh.namedIn = text // named in the words before anything is asked
		c, rec, err := s.savedCardFor(r, person, p.TenantID, sh, name)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, links.Mention{Kind: "saved", Name: c.Name, Saved: &c})
		recs = append(recs, rec)
	}
	return out, recs, nil
}

// sendAlso sends a message to the other linked businesses it names, with
// chat tools on: each its own message, in our conversation with it, the
// same words. One failing does not stop the rest; each is answered.
func (s *Server) sendAlso(ctx context.Context, p *Principal, link uuid.UUID, text string, ments []links.Mention) []alsoSent {
	var out []alsoSent
	seen := map[uuid.UUID]bool{link: true}
	for _, m := range ments {
		if m.Kind != "business" || seen[m.Link] {
			continue
		}
		seen[m.Link] = true
		a := alsoSent{Link: m.Link, Name: m.Name, Sent: true}
		if _, err := s.sendLink(ctx, p, m.Link, text, links.SendOpts{}); err != nil {
			a.Sent = false
			if errIsAny(err, directRefusals...) {
				a.Reason = directReason(err)
			} else {
				s.Logger.Error("link chat: a copy to a named business not sent", "tenant", p.TenantID, "link", m.Link, "err", err)
				a.Reason = "it could not be sent; send it again"
			}
		}
		out = append(out, a)
	}
	return out
}

// sameSend reports whether a repeated send says what the first did: the same
// words (a file's caption included), so a client id reused for another
// message is refused rather than answered with the wrong one.
func sameSend(first *links.Message, text string) bool {
	return first.Body == strings.TrimSpace(text)
}

// sentWith is the message already sent with a client id, or nil (none, or
// no id): a repeated send is the same message, never a second one.
func (s *Server) sentWith(ctx context.Context, p *Principal, link uuid.UUID, client *uuid.UUID) (*links.Message, error) {
	if client == nil {
		return nil, nil
	}
	var m *links.Message
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		if _, err := links.GetTx(ctx, tx, link); err != nil {
			return err
		}
		var err error
		m, err = links.MessageByClientTx(ctx, tx, p.TenantID, link, *client)
		return err
	})
	return m, err
}

func linkMessageErr(err error) error {
	switch {
	case errors.Is(err, links.ErrInvalid):
		return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), links.ErrInvalid.Error()+": "))
	case errors.Is(err, links.ErrState):
		return fmt.Errorf("%w: %s", errConflict, strings.TrimPrefix(err.Error(), links.ErrState.Error()+": "))
	case errors.Is(err, links.ErrNotFound):
		return pgx.ErrNoRows
	case errors.Is(err, links.ErrDuplicate):
		// A repeat of a send whose first message was since deleted for this side.
		return fmt.Errorf("%w: that message was already sent", errConflict)
	case errors.Is(err, links.ErrLimit):
		// As every other plan limit is refused (429, limit_exceeded).
		return &runtime.LimitError{Limit: "link_messages_daily", Code: "limit_exceeded", Message: strings.TrimPrefix(err.Error(), links.ErrLimit.Error()+": ")}
	case errors.Is(err, links.ErrStorage):
		return fmt.Errorf("%w: %s", errConflict, strings.TrimPrefix(err.Error(), links.ErrStorage.Error()+": "))
	case errors.Is(err, media.ErrNoScanner):
		return fmt.Errorf("%w: files cannot be sent: this deployment has no malware scanner (TASKIEM_CLAMD_ADDR)", errConflict)
	case errors.Is(err, media.ErrThreat):
		return fmt.Errorf("%w: the file did not pass the malware check", errBadRequest)
	case errors.Is(err, media.ErrFile), errors.Is(err, media.ErrImage):
		return fmt.Errorf("%w: %s", errBadRequest, plainError(err))
	}
	return err
}

// sendLink sends a message as the person (the web, the API, chat) and
// tells the other side's people on their phones.
func (s *Server) sendLink(ctx context.Context, p *Principal, link uuid.UUID, text string, o links.SendOpts) (links.Message, error) {
	return s.sendLinkAs(ctx, p, link, text, nil, o)
}

// sendLinkAs is sendLink from a sender given (a run: the business, no
// person's name), or the caller when nil.
func (s *Server) sendLinkAs(ctx context.Context, p *Principal, link uuid.UUID, text string, as *links.Sender, o links.SendOpts) (links.Message, error) {
	// The first link's preview, fetched by our side before the message is
	// written (link_preview.go), only once the message is known to be one
	// that can be sent: the link active and the sender allowed to write.
	// Its picture is stored by each side in its own storage, and removed
	// again if the message is not sent.
	var kept []func()
	if o.Preview == nil && previewURL(text, s.previewAnyPort) != "" {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
			l, err := links.GetTx(ctx, tx, link)
			if err != nil {
				return err
			}
			if l.State != links.Active {
				return fmt.Errorf("%w: you are no longer linked with %s", links.ErrState, l.Name)
			}
			return nil
		}); err != nil {
			return links.Message{}, err
		}
		if as != nil || p.Can(PermChatTrade) {
			made := s.previewForSend(ctx, p, "link:"+link.String(), "t:"+p.TenantID.String(), p.TenantID.String(), text, previewChoiceFrom(ctx))
			if made != nil {
				o.Preview = s.keepBusinessPreview(ctx, p.TenantID, made)
				ours := o.Preview
				kept = append(kept, func() { s.dropBusinessImage(ctx, p.TenantID, ours) })
				if made.img != nil && s.Media != nil {
					o.TheirImage = s.theirPreviewImage(made.img, &kept)
				}
			}
		}
	}
	m, err := s.sendLinkKept(ctx, p, link, text, as, o)
	if err != nil {
		for _, undo := range kept {
			undo()
		}
	}
	return m, err
}

// theirPreviewImage makes the other business's copy of a preview's
// picture in its own storage, noting how to remove it in kept.
func (s *Server) theirPreviewImage(img *media.LinkImage, kept *[]func()) func(context.Context, uuid.UUID) (*links.PreviewImage, error) {
	return func(ctx context.Context, other uuid.UUID) (*links.PreviewImage, error) {
		pi, err := s.keepBusinessImage(ctx, other, img)
		if err != nil {
			return nil, err
		}
		*kept = append(*kept, func() { s.dropBusinessImage(ctx, other, &links.Preview{Image: pi}) })
		return pi, nil
	}
}

// sendLinkKept is sendLinkAs once the preview is made.
func (s *Server) sendLinkKept(ctx context.Context, p *Principal, link uuid.UUID, text string, as *links.Sender, o links.SendOpts) (links.Message, error) {
	// The plan's messages per day (§13), counted against the sender.
	lim, err := s.Store.LimitsFor(ctx, p.TenantID)
	if err != nil {
		return links.Message{}, err
	}
	o.MaxPerDay = lim.LinkMessagesDaily
	var m links.Message
	var other uuid.UUID
	var tenantName string
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var name string
		if p.UserID != uuid.Nil {
			if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, p.UserID).Scan(&name); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&tenantName); err != nil {
			return err
		}
		from := links.Sender{ID: p.Actor(), FirstName: firstWord(name)}
		if as != nil {
			from = *as
		}
		var err error
		if m, other, err = links.SendWithTx(ctx, tx, p.TenantID, link, text, from, actorOf(p), o); err != nil {
			return err
		}
		// Its push, queued in the message's own transaction (now in the
		// receiver's scope: SendWithTx crossed to it): it is sent once this
		// commits, and a restart loses nothing.
		// In a savepoint: a push that cannot be queued never loses the message.
		sp, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		if err := s.pushMessageTx(ctx, sp, other, link, p.TenantID, tenantName, m); err != nil {
			s.Logger.Warn("push: queueing a message", "tenant", other, "err", err)
			return sp.Rollback(ctx)
		}
		return sp.Commit(ctx)
	})
	if err != nil {
		return m, err
	}
	s.tellLinkMessage(ctx, other, link, tenantName, m)
	return m, nil
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

// linkMessageLine is a message as one line for a phone or a notification:
// the member's name, what a file is, and the words; a reply to a document
// begins "about INV-0001" when withRef (a push carries no references).
func linkMessageLine(l lang.Tag, m links.Message, withRef bool) string {
	body := m.Body
	if a := m.Attachment; a != nil {
		what := tr(l, "chat.link."+a.Kind)
		if a.Kind == "file" && a.Name != "" {
			what = a.Name
		}
		body = strings.TrimSpace("(" + what + ") " + body)
	}
	if m.SenderName != "" {
		body = m.SenderName + ": " + body
	}
	if withRef && m.Reply != nil && m.Reply.Card != nil {
		body = tr(l, "chat.link.about", "reference", m.Reply.Card.Reference) + " " + body
	}
	return body
}

// tellLinkMessage tells the people of the business a message went to who
// write in its conversations, on their phones, unless it muted the
// conversation: "[Dangote Stores] Musa: …".
// Its push was queued with the message (pushMessageTx).
func (s *Server) tellLinkMessage(ctx context.Context, to, link uuid.UUID, from string, m links.Message) {
	s.background(ctx, "link message", func(ctx context.Context) {
		var muted bool
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{to}, func(tx pgx.Tx) error {
			var err error
			muted, err = links.MutedTx(ctx, tx, to, link)
			return err
		}); err != nil || muted {
			return
		}
		words := func(l lang.Tag) (string, string) {
			return "[" + whatsapp.SafeText(from) + "]", whatsapp.SafeText(linkMessageLine(l, m, true))
		}
		s.tellHoldersSent(ctx, to, []string{PermChatTrade}, "msg:"+m.PairID.String(), "/chat?with="+link.String(), words, nil, s.keepSent(ctx, to, link, m.PairID))
	})
}

// linkPhoneMessage is what the other side's people are sent on their
// phones for a conversation's message, or a bill's notice: the text
// inside WhatsApp's 24-hour window, and outside it the link message
// template, so it is not dropped: "[Dangote Stores] has a message for
// you: Musa: Rice is ₦45,000 a bag this week." with Open to the Chat
// page (taskiem_link_message, counted against the business told).
// Telegram has no window and sends the text.
func linkPhoneMessage(tenant uuid.UUID, prefix, title, body string, bs []whatsapp.Button) whatsapp.Message {
	oneLine := func(s string, n int) string {
		s = strings.Join(strings.Fields(s), " ")
		if r := []rune(s); len(r) > n {
			s = string(r[:n-1]) + "…"
		}
		return s
	}
	business := oneLine(title, 120)
	if strings.HasPrefix(business, "[") && strings.HasSuffix(business, "]") {
		business = strings.TrimSpace(business[1 : len(business)-1])
	}
	message := oneLine(body, 500)
	if message == "" {
		message = "open the chat"
	}
	tpl := whatsapp.TplLinkMessage
	return whatsapp.Message{Tenant: tenant, Text: prefix + title + "\n" + body, Buttons: bs, Template: &tpl, Vars: map[string]string{"business": business, "message": message}}
}

// chatAddrHash is the keyed hash a person's chat address is kept by.
func (s *Server) chatAddrHash(tenant uuid.UUID, channel, addr string) []byte {
	m := hmac.New(sha256.New, s.linkKey(tenant))
	m.Write([]byte("taskiem/chat-sent/v1\x00" + channel + "\x00" + addr))
	return m.Sum(nil)
}

// waQuotedReply takes a reply quoting a conversation's message on the
// phone into that conversation, quoting it, for whichever of the person's
// businesses it was told to (done false when the quoted message is none).
func (s *Server) waQuotedReply(ctx context.Context, c *chat) (bool, error) {
	text := strings.TrimSpace(c.in.Text)
	if c.in.Quoted == "" || c.in.Reply != "" || text == "" {
		return false, nil
	}
	tenants := append([]tenantRef{c.tenant}, slices.DeleteFunc(slices.Clone(c.tenants), func(t tenantRef) bool { return t.ID == c.tenant.ID })...)
	for _, t := range tenants {
		if t.ID == uuid.Nil {
			continue
		}
		var link, pair uuid.UUID
		var ok bool
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
			var err error
			link, pair, ok, err = links.SentTx(ctx, tx, c.ch.Name(), s.chatAddrHash(t.ID, c.ch.Name(), c.addr), c.in.Quoted)
			return err
		}); err != nil {
			return true, err
		}
		if !ok {
			continue
		}
		p, err := s.principalOf(ctx, t.ID, c.p.UserID)
		if err != nil || !p.Can(PermChatTrade) {
			return true, c.say(ctx, s, c.t("chat.link.denied", "org", t.Name))
		}
		var name string
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
			l, err := links.GetTx(ctx, tx, link)
			name = l.Name
			return err
		}); err != nil {
			return true, err
		}
		if _, err := s.sendLink(ctx, p, link, text, links.SendOpts{ReplyTo: &pair}); err != nil {
			if errors.Is(err, links.ErrInvalid) || errors.Is(err, links.ErrState) {
				return true, c.say(ctx, s, c.t("chat.link.not_sent", "reason", strings.TrimPrefix(strings.TrimPrefix(err.Error(), links.ErrInvalid.Error()+": "), links.ErrState.Error()+": ")))
			}
			return true, err
		}
		return true, c.say(ctx, s, c.t("chat.link.sent", "name", whatsapp.SafeText(name)))
	}
	return false, nil
}

// readLinkChat is POST /v1/link-chats/{link}/read: the conversation's
// messages read, and the other side's double tick.
func (s *Server) readLinkChat(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var n int
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := links.GetTx(r.Context(), tx, link); err != nil {
			return err
		}
		var err error
		n, err = links.MarkReadTx(r.Context(), tx, p.TenantID, link, actorOf(p))
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"read": n})
}

// putLinkChat is PUT /v1/link-chats/{link}: the business mutes or
// archives its conversation with a linked business (what it names).
func (s *Server) putLinkChat(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in links.ConversationSettings
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := links.SetConversationTx(r.Context(), tx, p.TenantID, link, in, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "link.conversation", link.String(), map[string]any{"muted": in.Muted, "archived": in.Archived, "pinned": in.Pinned})
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"link": link, "muted": in.Muted, "archived": in.Archived, "pinned": in.Pinned})
}

// --- cards ---

// cardSide is one side's card of a document event.
type cardSide struct {
	tenant uuid.UUID
	mine   bool
	card   links.DocCard
}

// postCards writes a document event as a card into both sides'
// conversations, each in its own scope, the same message on both; it
// answers the card's id.
func (s *Server) postCards(ctx context.Context, link uuid.UUID, sides ...cardSide) uuid.UUID {
	return s.postCardsAs(ctx, link, uuid.Must(uuid.NewV7()), sides...)
}

// postCardsAs is postCards with the card's id given (a claim's).
func (s *Server) postCardsAs(ctx context.Context, link, pair uuid.UUID, sides ...cardSide) uuid.UUID {
	for _, c := range sides {
		if c.tenant == uuid.Nil {
			continue
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
			return links.CardTx(ctx, tx, c.tenant, link, pair, c.mine, c.card)
		}); err != nil {
			s.Logger.Warn("links: a card in the conversation", "tenant", c.tenant, "err", err)
		}
	}
	return pair
}

// keepSent is a tellHoldersSent hearing that keeps what was sent as the
// conversation's message pair, so a reply quoting it on the phone goes
// into the conversation.
func (s *Server) keepSent(ctx context.Context, tenant, link, pair uuid.UUID) func(channel, addr, id string) {
	return func(channel, addr, id string) {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return links.RecordSentTx(ctx, tx, tenant, channel, s.chatAddrHash(tenant, channel, addr), id, link, pair)
		}); err != nil {
			s.Logger.Warn("links: keeping a message sent to a phone", "tenant", tenant, "err", err)
		}
	}
}

// orderCards writes an order's event into both sides' conversations: the
// seller's order, the buyer's purchase order. It answers the card's id.
func (s *Server) orderCards(ctx context.Context, t links.Told) uuid.UUID {
	if t.Link == uuid.Nil {
		return uuid.Nil
	}
	seller, buyer := t.Tenant, t.FromTenant
	if !sellerTold(t.Event) {
		seller, buyer = t.FromTenant, t.Tenant
	}
	// What the order comes to now (the buyer's record of it), on both cards.
	var amount *int64
	// How it is paid, when the buyer chose to pay now: as each side sees it.
	var sellerPay, buyerPay *stock.Pay
	// Or on whose terms it is paid later, where the seller lets the buyer.
	var sellerLater, buyerLater *stock.Later
	var waits *links.Waits // why a new one waits for the seller
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
		x, err := stock.PurchaseTx(ctx, tx, buyer, t.Purchase, false)
		if err != nil {
			return err // no total: the cards go without it
		}
		buyerPay, buyerLater = x.Pay, x.Later
		if t.Event == "proposed" && t.Link != uuid.Nil {
			// Not paid yet, nor chosen: whether they can pay as they confirm.
			w, err := stock.PayWaysTx(ctx, tx, buyer, t.Link)
			if err != nil {
				return err
			}
			if w.Now {
				buyerPay = &stock.Pay{How: stock.PayNow}
			}
		}
		total := x.TotalKobo
		// A change waiting on the buyer: what it would come to.
		if len(x.Change) > 0 {
			total = 0
			for _, l := range x.Change {
				total += l.Quantity * l.CostKobo
			}
		}
		if total > 0 {
			amount = &total
		}
		return nil
	})
	// A deal (phase 7): what it is against, at the seller's own prices,
	// and its history as it stands.
	var was *int64
	var sellerDeal, buyerDeal *links.DealCard
	if amount != nil && (t.Event == "offered" || t.Event == "countered" || t.Event == "change") {
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			o, err := links.GetOrderTx(ctx, tx, t.Order.String(), false)
			if err != nil || !links.IsDeal(o.DealHistory) {
				return err // a change to an order at the seller's prices is no deal
			}
			lines := o.Lines
			if t.Event == "change" && len(o.Change) > 0 {
				lines = o.Change
			}
			if w := dealWas(lines); w > *amount {
				was = &w
			}
			sellerDeal = links.DealCardFor(o.DealHistory, o.DealUntil, "seller")
			buyerDeal = links.DealCardFor(o.DealHistory, o.DealUntil, "buyer")
			return nil
		})
	}
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		o, err := links.GetOrderTx(ctx, tx, t.Order.String(), false)
		if err == nil && t.Event == "ordered" {
			if err = links.FillLaterTx(ctx, tx, seller, &o); err == nil {
				waits, err = links.WaitsTx(ctx, tx, seller, o)
			}
		}
		sellerPay, sellerLater = o.Pay, o.Later
		if t.Event == "proposed" {
			sellerPay = buyerPay
		}
		return err
	})
	sellerMine, buyerMine := seller == t.FromTenant, buyer == t.FromTenant
	if payNowNews(t.Event) {
		// News of the order's payment, nobody's own words.
		sellerMine, buyerMine = false, false
	}
	if t.Event == "paid" && buyerPay != nil && amount != nil {
		// The buyer's own line of it, over the card of what comes next.
		line := "You paid " + storefront.FormatNaira(*amount) + " for " + t.Reference
		switch buyerPay.PaidHow {
		case "wallet":
			line += " from your wallet"
		case "transfer":
			line += " by transfer"
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
			_, err := links.DiaryTx(ctx, tx, buyer, t.Link, line, links.Sender{})
			return err
		}); err != nil {
			s.warn("links: the buyer's line of an order paid", "tenant", buyer, "err", err)
		}
	}
	if t.Event == "refund_by_hand" {
		seller = uuid.Nil // its own card asks it to send it (tellRefundWaits)
	}
	return s.postCards(ctx, t.Link,
		cardSide{tenant: seller, mine: sellerMine, card: links.DocCard{Doc: links.DocOrder, Event: t.Event, Reference: t.Reference, ID: t.Order.String(), AmountKobo: amount, WasKobo: was, Deal: sellerDeal, Pay: sellerPay, Later: sellerLater, Waits: waits}},
		cardSide{tenant: buyer, mine: buyerMine, card: links.DocCard{Doc: links.DocPurchase, Event: t.Event, Reference: t.Reference, ID: t.Purchase.String(), AmountKobo: amount, WasKobo: was, Deal: buyerDeal, Pay: buyerPay, Later: buyerLater}})
}

// payNowNews are the events of an order's payment, or of its money going
// back, that both sides hear of (link_pay_now.go).
func payNowNews(event string) bool {
	switch event {
	case "paid", "unpaid", "refund_due", "refund_by_hand", "refunded":
		return true
	}
	return false
}

// billCards writes a bill's event into both sides' conversations: the
// seller's invoice, the buyer's bill (each opened by its number).
func (s *Server) billCards(ctx context.Context, link, seller, buyer uuid.UUID, reference, event string, sellerActed bool, amount *int64, note string) uuid.UUID {
	return s.postCards(ctx, link,
		cardSide{tenant: seller, mine: sellerActed, card: links.DocCard{Doc: links.DocInvoice, Event: event, Reference: reference, ID: reference, AmountKobo: amount, Note: note}},
		cardSide{tenant: buyer, mine: !sellerActed, card: links.DocCard{Doc: links.DocBill, Event: event, Reference: reference, ID: reference, AmountKobo: amount, Note: note}})
}

// claimCards writes a declared payment's card into both sides'
// conversations, the claim's id its pair, with the claim open: the seller
// confirms it or did not get it, and both cards say which (claimTold).
func (s *Server) claimCards(ctx context.Context, n links.Notice, seller, buyer uuid.UUID) uuid.UUID {
	var amount int64
	if n.AmountKobo != nil {
		amount = *n.AmountKobo
	}
	claim := &links.ClaimCard{ID: n.Claim.String(), Status: "open", AmountKobo: amount, How: n.How}
	return s.postCardsAs(ctx, n.Link, n.Claim,
		cardSide{tenant: seller, mine: false, card: links.DocCard{Doc: links.DocInvoice, Event: n.Kind, Reference: n.Reference, ID: n.Reference, AmountKobo: n.AmountKobo, Note: n.Note, Claim: claim}},
		cardSide{tenant: buyer, mine: true, card: links.DocCard{Doc: links.DocBill, Event: n.Kind, Reference: n.Reference, ID: n.Reference, AmountKobo: n.AmountKobo, Note: n.Note, Claim: claim}})
}

// --- from the phone ---

// waAskLinked answers "ask Dangote …" (a message to a linked business, by its
// name) and "ask Dangote about INV-0042 …" (a reply about that document).
// Words naming no linked business are not its (done false).
func (s *Server) waAskLinked(ctx context.Context, c *chat, rest string) (bool, error) {
	var list []links.Link
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		list, _, err = links.ListTx(ctx, tx)
		return err
	}); err != nil {
		return true, err
	}
	// The longest run of words that names a linked business, by the start
	// of its name (links.Mentioned): "ask Dangote …" for Dangote Nigeria Ltd.
	rest = strings.TrimSpace(rest)
	hit, used := links.Mentioned(list, rest)
	if used == 0 {
		return false, nil
	}
	if len(hit) > 1 {
		return true, c.say(ctx, s, c.t("wa.mention.which", "name", whatsapp.SafeText(string([]rune(rest)[:used])), "list", mentionChoices(c, hit)))
	}
	to := hit[0]
	words := strings.Fields(string([]rune(rest)[used:]))
	n := 0
	if !c.p.Can(PermChatTrade) {
		return true, c.say(ctx, s, c.t("chat.link.denied", "org", c.tenant.Name))
	}
	text := strings.Join(words[n:], " ")
	var replyTo *uuid.UUID
	if len(words) > n+1 && strings.EqualFold(words[n], "about") {
		ref := strings.ToUpper(strings.Trim(words[n+1], ".,:"))
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			for _, doc := range []string{links.DocBill, links.DocInvoice, links.DocPurchase, links.DocOrder} {
				m, err := links.CardForTx(ctx, tx, c.tenant.ID, doc, ref)
				if err != nil {
					return err
				}
				if m != nil && m.LinkID == to.ID {
					replyTo = &m.PairID
					return nil
				}
			}
			return nil
		}); err != nil {
			return true, err
		}
		if replyTo != nil {
			text = strings.Join(words[n+2:], " ")
		}
	}
	if strings.TrimSpace(text) == "" {
		return true, c.say(ctx, s, c.t("chat.link.ask_what", "name", whatsapp.SafeText(to.Name)))
	}
	// Said, not typed: a message to another business waits for a tap.
	if c.waitsTap("Send to " + whatsapp.SafeText(to.Name) + ": “" + whatsapp.SafeText(text) + "”?") {
		return true, nil
	}
	if _, err := s.sendLink(ctx, c.p, to.ID, text, links.SendOpts{ReplyTo: replyTo}); err != nil {
		if errors.Is(err, links.ErrInvalid) || errors.Is(err, links.ErrState) {
			return true, c.say(ctx, s, c.t("chat.link.not_sent", "reason", strings.TrimPrefix(strings.TrimPrefix(err.Error(), links.ErrInvalid.Error()+": "), links.ErrState.Error()+": ")))
		}
		return true, err
	}
	return true, c.say(ctx, s, c.t("chat.link.sent", "name", whatsapp.SafeText(to.Name)))
}

// sendLinkFile is POST /v1/link-chats/{link}/files: a photo, a PDF or a
// voice note to a linked business, as a multipart form (file; text, a
// caption; reply_to). The file is scanned for malware first (refused
// without a scanner, as hosted forms' files are). Each business keeps
// its own copy in its own storage: the file is stored in ours, then in
// theirs inside the message's transaction once the door has been entered
// (the scope narrowed to that business, the crossing audited), before
// their row is written; if either copy cannot be stored, or the
// transaction fails, nothing is sent and what was stored is removed.
func (s *Server) sendLinkFile(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if s.Media == nil {
		s.fail(w, r, fmt.Errorf("%w: storage for files is not set up", errConflict))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, media.MaxFileBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // the body is bounded by MaxBytesReader above
		s.fail(w, r, fmt.Errorf("%w: send the file as a multipart form with a file field (at most %d MB)", errBadRequest, media.MaxFileBytes>>20))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	f, hdr, err := r.FormFile("file")
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: the form has no file", errBadRequest))
		return
	}
	data, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil || len(data) == 0 {
		s.fail(w, r, fmt.Errorf("%w: the file could not be read", errBadRequest))
		return
	}
	var replyTo *uuid.UUID
	if v := r.FormValue("reply_to"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: reply_to is a message's id", errBadRequest))
			return
		}
		replyTo = &id
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	var clientID *uuid.UUID
	if v := r.FormValue("client_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: client_id is an id", errBadRequest))
			return
		}
		clientID = &id
	}
	// The same send repeated: answered with the first, nothing stored again.
	if m, err := s.sentWith(ctx, p, link, clientID); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	} else if m != nil {
		if !sameSend(m, r.FormValue("text")) {
			s.fail(w, r, fmt.Errorf("%w: that client_id was used for a different message", errConflict))
			return
		}
		writeJSON(w, http.StatusOK, linkMessageOut{Message: *m})
		return
	}
	if !s.allowLinkWrite(w, r) {
		return
	}
	// Before anything is stored: only to an active link, and only a file
	// the scanner passes.
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		l, err := links.GetTx(ctx, tx, link)
		if err != nil {
			return err
		}
		if l.State != links.Active {
			return fmt.Errorf("%w: files are sent to a linked business", links.ErrState)
		}
		return nil
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	if err := s.Media.ScanChatFile(ctx, data); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	// Checked and named as every chat's files are (§1.2); each side keeps
	// its own copy.
	checked, err := media.CheckChatUpload(data, hdr.Filename)
	if err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	mine, err := s.Media.PutChatFile(ctx, p.TenantID, data)
	if err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	att := func(f media.File) *links.Attachment {
		return linkAttachment(f, checked)
	}
	// The other side's copy, made once the door is entered; removed with
	// ours if the message is not sent after all.
	var theirs *links.Attachment
	var other uuid.UUID
	theirCopy := func(ctx context.Context, business uuid.UUID) (*links.Attachment, error) {
		f, err := s.Media.PutChatFile(ctx, business, data)
		if err != nil {
			return nil, err
		}
		theirs, other = att(f), business
		return theirs, nil
	}
	m, err := s.sendLink(ctx, p, link, r.FormValue("text"), links.SendOpts{ReplyTo: replyTo, Ours: att(mine), TheirCopy: theirCopy, ClientID: clientID})
	if err != nil {
		s.dropChatFile(ctx, p.TenantID, mine.Path)
		if theirs != nil {
			s.dropChatFile(ctx, other, theirs.Path)
		}
		if errors.Is(err, links.ErrDuplicate) {
			if first, ferr := s.sentWith(ctx, p, link, clientID); ferr == nil && first != nil {
				writeJSON(w, http.StatusOK, linkMessageOut{Message: *first})
				return
			}
		}
		s.fail(w, r, linkMessageErr(err))
		return
	}
	s.drawLinkLater(ctx, p.TenantID, other, link, m.PairID, checked.Type, data)
	writeJSON(w, http.StatusCreated, linkMessageOut{Message: m})
}

// linkAttachment is a business's copy of a file as its message keeps it:
// the type, name and facts the checks found, its own copy's place.
func linkAttachment(f media.File, checked media.ChatUpload) *links.Attachment {
	ctype := checked.Type
	if ctype == "" {
		ctype = f.Type
	}
	return &links.Attachment{Kind: media.ChatKind(ctype), Type: ctype, Size: f.Size, Name: checked.Name, Facts: checked.Facts, Path: f.Path}
}

// drawLinkLater draws a just-sent PDF's picture for both businesses'
// copies, each kept in its own storage.
func (s *Server) drawLinkLater(ctx context.Context, ours, theirs, link, pair uuid.UUID, ctype string, data []byte) {
	copies := []pdfCopy{s.linkPDFCopy(ours, link, pair)}
	if theirs != uuid.Nil {
		copies = append(copies, s.linkPDFCopy(theirs, link, pair))
	}
	s.drawLater(ctx, ctype, data, copies...)
}

// dropChatFile removes a copy of a file whose message was not sent.
func (s *Server) dropChatFile(ctx context.Context, tenant uuid.UUID, path string) {
	if err := s.Media.Delete(context.WithoutCancel(ctx), tenant, media.PrivateBucket, []string{path}); err != nil {
		s.Logger.Warn("link chat: a file copy not removed", "tenant", tenant, "err", err)
	}
}

// linkFile is GET /v1/link-chats/{link}/files/{id}: this side's copy of a
// message's photo, PDF or voice note, by the message's id, streamed
// through the API (the web app shows files from its own origin only).
func (s *Server) linkFile(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pair, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	if s.Media == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var a links.Attachment
	if err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		a, err = links.AttachmentTx(r.Context(), tx, p.TenantID, link, pair)
		return err
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	if wantsPreview(r) {
		s.servePDFPreview(w, r, s.linkPDFCopy(p.TenantID, link, pair), func(w http.ResponseWriter, r *http.Request, err error) {
			s.fail(w, r, linkMessageErr(err))
		})
		return
	}
	data, ctype, err := s.Media.GetFile(r.Context(), p.TenantID, a.Path)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if a.Type != "" {
		ctype = a.Type
	}
	// An attachment's bytes never change, but its message can be deleted:
	// kept a day (serveChatFile), so a deleted one does not linger in a
	// browser's cache (the phone keeps its own copy, and wipes it with the
	// message). A file is downloaded, a PDF read inside Taskiem with ?view=1.
	serveChatFileFor(w, r, data, ctype, a.Name, a.Kind)
}

// linkPreviewImage is GET /v1/link-chats/{link}/previews/{id}: this
// side's copy of the picture of a message's link preview (?size=small:
// 320 pixels on its longest side, else 800), streamed through the API so
// no phone or browser loads it from the page's site.
func (s *Server) linkPreviewImage(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pair, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || s.Media == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var img links.PreviewImage
	if err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		img, err = links.PreviewImageTx(r.Context(), tx, p.TenantID, link, pair)
		return err
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	path := img.Path
	if r.URL.Query().Get("size") == "small" && img.Small != "" {
		path = img.Small
	}
	data, _, err := s.Media.GetFile(r.Context(), p.TenantID, path)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writePreviewImage(w, data)
}

// linkTyping is POST /v1/link-chats/{link}/typing: we are typing in the
// conversation, for the other side's typing line, for a few seconds.
func (s *Server) linkTyping(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error { return links.TypingTx(r.Context(), tx, link) }); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// hideLinkMessage is POST /v1/link-chats/{link}/messages/{id}/hide:
// delete for me. Our copy is hidden from our view; the other side's
// stays, and a document's card is never hidden.
func (s *Server) hideLinkMessage(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pair, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := links.HideTx(r.Context(), tx, p.TenantID, link, pair); err != nil {
			return err
		}
		return auditTx(r, tx, "link.message.hide", link.String(), map[string]any{"message": pair})
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// maxForward is how many conversations a message is forwarded to at once,
// as WhatsApp's.
const maxForward = 5

// forwardLinkMessage is POST /v1/link-chats/{link}/forward: one of our
// messages in this conversation, forwarded to other linked businesses'
// conversations ({message, to: [link ids]}), marked Forwarded. A file
// goes as a copy into each one's own storage and ours, from our copy,
// scanned again and each business's copy made once the door into it is
// entered, as a file sent is; a document's card is not forwarded.
func (s *Server) forwardLinkMessage(w http.ResponseWriter, r *http.Request) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Message uuid.UUID   `json:"message"`
		To      []uuid.UUID `json:"to"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	slices.SortFunc(in.To, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	in.To = slices.Compact(in.To)
	if len(in.To) == 0 || len(in.To) > maxForward || slices.Contains(in.To, link) {
		s.fail(w, r, fmt.Errorf("%w: forward to 1 to %d other conversations", errBadRequest, maxForward))
		return
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	var m links.Message
	var file *links.Attachment
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if m, file, err = links.ForwardableTx(ctx, tx, p.TenantID, link, in.Message); err != nil {
			return err
		}
		for _, to := range in.To {
			l, err := links.GetTx(ctx, tx, to)
			if err != nil {
				return err
			}
			if l.State != links.Active {
				return fmt.Errorf("%w: you are no longer linked with %s", links.ErrState, l.Name)
			}
		}
		return nil
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	var data []byte
	if file != nil {
		if s.Media == nil {
			s.fail(w, r, fmt.Errorf("%w: storage for files is not set up", errConflict))
			return
		}
		if data, _, err = s.Media.GetFile(ctx, p.TenantID, file.Path); err != nil {
			s.fail(w, r, err)
			return
		}
		if err := s.Media.ScanChatFile(ctx, data); err != nil {
			s.fail(w, r, linkMessageErr(err))
			return
		}
	}
	// The preview's picture goes with it: ours is the same file, theirs a
	// copy in each business's own storage.
	var pic *media.LinkImage
	if m.Preview != nil && m.Preview.Image != nil && s.Media != nil {
		pic = s.businessPreviewImage(ctx, p.TenantID, m.Preview.Image)
	}
	out := []links.Message{}
	for _, to := range in.To {
		o := links.SendOpts{Forwarded: true, Preview: m.Preview}
		var kept []func()
		if pic != nil {
			o.TheirImage = s.theirPreviewImage(pic, &kept)
		}
		if file != nil {
			att := func(ctx context.Context, t uuid.UUID) (*links.Attachment, error) {
				f, err := s.Media.PutChatFile(ctx, t, data)
				if err != nil {
					return nil, err
				}
				kept = append(kept, func() { s.dropChatFile(ctx, t, f.Path) })
				facts := file.Facts
				if facts.Preview != "" {
					facts = media.Facts{Doc: facts.Doc}
				}
				return &links.Attachment{Kind: file.Kind, Type: file.Type, Size: f.Size, Name: file.Name, Facts: facts, Path: f.Path}, nil
			}
			var err error
			if o.Ours, err = att(ctx, p.TenantID); err != nil {
				s.fail(w, r, fmt.Errorf("%w: the file could not be kept for every business; forwarded to %d of %d", errConflict, len(out), len(in.To)))
				return
			}
			o.TheirCopy = att
		}
		sent, err := s.sendLink(ctx, p, to, m.Body, o)
		if err != nil {
			for _, undo := range kept {
				undo()
			}
			if errors.Is(err, links.ErrStorage) {
				err = fmt.Errorf("%w: the file could not be kept for every business; forwarded to %d of %d", errConflict, len(out), len(in.To))
			}
			s.fail(w, r, linkMessageErr(err))
			return
		}
		out = append(out, sent)
	}
	writeJSON(w, http.StatusCreated, linkMessagesOut{Messages: out})
}

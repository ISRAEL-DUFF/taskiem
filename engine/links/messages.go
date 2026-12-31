package links

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/stock"
)

// The conversation (L3, docs/spec/business-links.md §5.5, §8): what two
// linked businesses say to each other, and every document between them
// as a card at the moment it happened. Each side keeps the whole of it
// under its own tenancy: a message is the sender's own copy, then the
// other side's through the one door, in one transaction; a card is
// written into each side by Taskiem. A message quoting a card is a reply
// about that card's document: the document's thread.

// Message kinds.
const (
	KindText  = "text"
	KindCard  = "card"
	KindDiary = "diary" // a change this side made, on this side only
	// KindTaskiem is what Taskiem answered a "@Taskiem" typed here: on this
	// side only, the words asked in Asked, the answer in Body.
	KindTaskiem = "taskiem"
)

// MaxMessage is the most a message may say.
const MaxMessage = 4000

// DocCard is a document event in a conversation, naming this side's own
// document: an order (the seller's), a purchase order (the buyer's), an
// invoice (the seller's) or a bill (the buyer's).
type DocCard struct {
	Doc        string `json:"doc"`
	Event      string `json:"event"`
	Reference  string `json:"reference"`
	ID         string `json:"id,omitempty"`
	AmountKobo *int64 `json:"amount_kobo,omitempty"`
	Note       string `json:"note,omitempty"`
	// WasKobo is what a deal's prices are against: the lines at the
	// seller's own prices (chat tools phase 7), when more than Amount.
	WasKobo *int64 `json:"was_kobo,omitempty"`
	// Pay is how an order's card is paid, when the buyer chose to pay now,
	// as this side saw it then (paynow.go).
	Pay *stock.Pay `json:"pay,omitempty"`
	// Later is on whose terms it is paid later, for a business the seller
	// lets pay later, as this side sees it, and its money going back.
	Later *stock.Later `json:"later,omitempty"`
	// Waits is why a new order's card (ordered) says it waits for the
	// seller, on its side, where it accepts orders by themselves (accept.go).
	Waits *Waits `json:"waits,omitempty"`
	// Deal is the deal as it stood when the card was posted (phase 7):
	// its steps, newest last, and when it lapses.
	Deal *DealCard `json:"deal,omitempty"`
	// Receipt is a receipt card's receipt (Doc receipt; Event issued or
	// voided), Credit a credit note card's (Doc credit): what the app
	// draws (docs/spec/invoices-and-money-log.md §6.7). Note is then the
	// line above it: "Vedhub paid ₦1,400 by transfer" on the seller's side,
	// "You paid ₦1,400 by transfer" on the buyer's.
	Receipt *ReceiptCard `json:"receipt,omitempty"`
	Credit  *CreditCard  `json:"credit,omitempty"`
	// Claim is a declared payment's claim (Event declared): the seller
	// confirms it (Confirm ₦8,000 received) or did not get it, and both
	// sides' cards say which (ClaimCardsTx).
	Claim *ClaimCard `json:"claim,omitempty"`
}

// ClaimCard is a payment claim as its card carries it: the claim's id,
// what was said, and where it stands: open, confirmed (CountedKobo, By the
// seller's member who confirmed it, on the seller's side only) or
// not_received.
type ClaimCard struct {
	ID          string     `json:"id"`
	Status      string     `json:"status"`
	AmountKobo  int64      `json:"amount_kobo"`
	How         string     `json:"how"`
	CountedKobo *int64     `json:"counted_kobo,omitempty"`
	LeftKobo    *int64     `json:"left_kobo,omitempty"`
	By          string     `json:"by,omitempty"`
	At          *time.Time `json:"at,omitempty"`
}

// ClaimCardsTx writes where a claim stands into both sides' cards of it
// (the pair is the claim's id): the seller's (the business in scope) as
// given, then the other side's, entered through the door, without the
// seller's member. The scope is the other side's from then on.
func ClaimCardsTx(ctx context.Context, tx pgx.Tx, seller, link uuid.UUID, c ClaimCard, by Actor) error {
	raw, _ := json.Marshal(c)
	if _, err := tx.Exec(ctx, `UPDATE link_messages SET card = card || jsonb_build_object('claim', $3::jsonb) WHERE tenant_id = $1 AND pair_id = $2 AND kind = 'card'`,
		seller, uuid.MustParse(c.ID), raw); err != nil {
		return err
	}
	detail, _ := json.Marshal(map[string]any{"claim": c.ID, "status": c.Status})
	other, err := EnterTx(ctx, tx, link, "link.bill.claim", detail, by)
	if err != nil {
		return err
	}
	c.By = ""
	raw, _ = json.Marshal(c)
	_, err = tx.Exec(ctx, `UPDATE link_messages SET card = card || jsonb_build_object('claim', $3::jsonb) WHERE tenant_id = $1 AND pair_id = $2 AND kind = 'card'`,
		other, uuid.MustParse(c.ID), raw)
	return err
}

// ReceiptCard is a receipt as a card carries it, in a linked business's
// chat and a person's app conversation.
type ReceiptCard struct {
	ID             string `json:"id"`
	Number         string `json:"number"`
	InvoiceID      string `json:"invoice_id,omitempty"`
	InvoiceNumber  string `json:"invoice_number,omitempty"`
	OrderReference string `json:"order_reference,omitempty"`
	AmountKobo     int64  `json:"amount_kobo"`
	TotalKobo      int64  `json:"total_kobo"`
	// LeftKobo is what was still to pay after this payment; 0 is paid in full.
	LeftKobo int64 `json:"left_kobo"`
	// Method: transfer, wallet, card, cash, credit or other; MethodDetail
	// the bank of a transfer, where known.
	Method       string     `json:"method"`
	MethodDetail string     `json:"method_detail,omitempty"`
	PaidAt       time.Time  `json:"paid_at"`
	Voided       bool       `json:"voided"`
	VoidedAt     *time.Time `json:"voided_at,omitempty"`
	VoidReason   string     `json:"void_reason,omitempty"`
	// Link is the public check page (/r/<token>).
	Link string `json:"link,omitempty"`
}

// CreditCard is a credit note as a card carries it.
type CreditCard struct {
	ID            string `json:"id"`
	Number        string `json:"number"`
	InvoiceID     string `json:"invoice_id"`
	InvoiceNumber string `json:"invoice_number"`
	AmountKobo    int64  `json:"amount_kobo"`
	// Reason: paid_twice (a transfer after the invoice was paid),
	// wallet_after_paid, or overpaid.
	Reason   string    `json:"reason"`
	Method   string    `json:"method"`
	IssuedAt time.Time `json:"issued_at"`
	Link     string    `json:"link,omitempty"`
}

// DealCard is a deal's history on a card: each step's side, total and
// time, the person named only on the side that took it.
type DealCard struct {
	Steps []DealCardStep `json:"steps"`
	Until *time.Time     `json:"until,omitempty"`
}

// DealCardStep is one step of a DealCard.
type DealCardStep struct {
	By        string    `json:"by"`
	Who       string    `json:"who,omitempty"`
	TotalKobo int64     `json:"total_kobo"`
	At        time.Time `json:"at"`
}

// DealCardFor is the deal on the card of one side ("buyer" or "seller"):
// nil when the order holds no deal.
func DealCardFor(steps []DealStep, until *time.Time, side string) *DealCard {
	if !IsDeal(steps) {
		return nil
	}
	c := &DealCard{Until: until, Steps: make([]DealCardStep, len(steps))}
	for i, st := range steps {
		c.Steps[i] = DealCardStep{By: st.By, TotalKobo: st.TotalKobo, At: st.At}
		if st.By == side {
			c.Steps[i].Who = st.Who
		}
	}
	return c
}

// Card documents.
const (
	DocOrder    = "order"
	DocPurchase = "purchase"
	DocInvoice  = "invoice"
	DocBill     = "bill"
	// DocReceipt and DocCredit: a receipt and a credit note, on both sides.
	DocReceipt = "receipt"
	DocCredit  = "credit"
)

// Attachment is a photo, a PDF, a document or a voice note sent with a
// message, in this side's own storage: each business keeps its own copy.
type Attachment struct {
	Kind string `json:"kind"` // photo, file or voice
	Type string `json:"type"`
	Size int64  `json:"size"`
	Name string `json:"name,omitempty"`
	// The file's facts: a PDF's pages and picture, a photo's size, a
	// document's family (docs/spec/chat-previews-and-editing.md §1.3).
	media.Facts
	// Path is where this side's copy is stored; never shown.
	Path string `json:"-"`
	// PreviewPath is where this side keeps the picture of a PDF's first
	// page; never shown (GET …/files/{id}?preview=1 answers it).
	PreviewPath string `json:"-"`
}

// Preview is a link's preview in a message: the page's host, title and
// description, fetched by the sender's side when it was sent.
type Preview struct {
	URL         string `json:"url"`
	Host        string `json:"host"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	// Site is the site's own name (og:site_name), when it gives one.
	Site string `json:"site,omitempty"`
	// Image is the page's picture, kept by Taskiem (never loaded from the
	// page's site): its size; its bytes are answered by the chat's
	// previews route.
	Image *PreviewImage `json:"image,omitempty"`
	// Taskiem names a link to Taskiem itself (order, invoice, payment,
	// form, chat, store, or link): not fetched as a page
	// (docs/spec/chat-previews-and-editing.md §2.1).
	Taskiem string `json:"taskiem,omitempty"`
}

// PreviewImage is a link preview's picture: its width and height, and
// where this side's copies are kept, which clients are never shown.
type PreviewImage struct {
	W, H int
	// Path and Small are where this side keeps the picture, at most 800
	// and 320 pixels on its longest side: a path in the business's own
	// storage, or a person's sealed file.
	Path, Small string
}

// MarshalJSON is what clients see of the picture: its size only.
func (i PreviewImage) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]int{"w": i.W, "h": i.H})
}

// Stored is the picture as kept, with its paths.
func (i PreviewImage) Stored() map[string]any {
	return map[string]any{"w": i.W, "h": i.H, "path": i.Path, "small": i.Small}
}

// UnmarshalJSON reads the picture as kept (StoredPreview) or as shown.
func (i *PreviewImage) UnmarshalJSON(b []byte) error {
	var v struct {
		W     int    `json:"w"`
		H     int    `json:"h"`
		Path  string `json:"path"`
		Small string `json:"small"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*i = PreviewImage{W: v.W, H: v.H, Path: v.Path, Small: v.Small}
	return nil
}

// StoredPreview is a preview as kept, its picture's paths with it.
func StoredPreview(p *Preview) []byte {
	if p == nil {
		return nil
	}
	m := map[string]any{"url": p.URL, "host": p.Host, "title": p.Title}
	if p.Description != "" {
		m["description"] = p.Description
	}
	if p.Site != "" {
		m["site"] = p.Site
	}
	if p.Taskiem != "" {
		m["taskiem"] = p.Taskiem
	}
	if p.Image != nil {
		m["image"] = p.Image.Stored()
	}
	raw, _ := json.Marshal(m)
	return raw
}

// Mention is a structured reference in a message, put in by the
// composer: a linked business ("@Dangote Stores") or an item of the
// conversation's price list ("#Rice, 50 kg", with its unit and price).
type Mention struct {
	Kind      string    `json:"kind"` // business, item, service, invoice, bill, order, purchase or saved
	Name      string    `json:"name"`
	Link      uuid.UUID `json:"link,omitzero"` // a business, on our copy only
	ItemID    string    `json:"item_id,omitempty"`
	Unit      string    `json:"unit,omitempty"`
	PriceKobo int64     `json:"price_kobo,omitempty"`
	// A service of the sender's own (chat tools): what it is and how long
	// it takes, as the sender offers it.
	ServiceID string `json:"service_id,omitempty"`
	Minutes   int    `json:"minutes,omitempty"`
	// An invoice or an order between the two businesses (phase 2
	// additions): its number as Name, its total as PriceKobo, its status
	// when named, and our own id for it (Ref, on our copy only).
	Ref    string `json:"ref,omitempty"`
	Status string `json:"status,omitempty"`
	// Saved is a saved thing shared (saved objects S1, part 3): a copy of
	// it as it was when sent, its @name as Name, a card on both sides.
	Saved *saved.Card `json:"saved,omitempty"`
}

// Quote is the message a reply quotes, as the reply shows it.
type Quote struct {
	PairID uuid.UUID `json:"pair_id"`
	Mine   bool      `json:"mine"`
	Kind   string    `json:"kind"`
	Body   string    `json:"body,omitempty"`
	Card   *DocCard  `json:"card,omitempty"`
	// Attachment is what the quoted message carried, without its path.
	Attachment *Attachment `json:"attachment,omitempty"`
}

// Message is one message of a conversation, as this side sees it.
type Message struct {
	PairID uuid.UUID `json:"id"`
	LinkID uuid.UUID `json:"link"`
	Mine   bool      `json:"mine"`
	Kind   string    `json:"kind"`
	Body   string    `json:"body,omitempty"`
	// Asked is what was asked of Taskiem, on a note of kind taskiem.
	Asked      string `json:"asked,omitempty"`
	SenderName string `json:"sender_name,omitempty"`
	// Sender is who of this business sent it (a member's user id, or a
	// workflow or key), on this side's own messages only: the menu offers
	// Edit to its sender alone, as the server allows.
	Sender     string      `json:"sender,omitempty"`
	Card       *DocCard    `json:"card,omitempty"`
	Attachment *Attachment `json:"attachment,omitempty"`
	Forwarded  bool        `json:"forwarded,omitempty"`
	Preview    *Preview    `json:"preview,omitempty"`
	Mentions   []Mention   `json:"mentions,omitempty"`
	Reply      *Quote      `json:"reply,omitempty"`
	ReadAt     *time.Time  `json:"read_at,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
	// Reactions on it, and whether the person reading starred it (see DecorateTx).
	Reactions []Reaction `json:"reactions,omitempty"`
	Starred   bool       `json:"starred,omitempty"`
	// Payment and Batch: the payment (or batch) a diary line on this side
	// is about (docs/spec/chat-pay-people.md "After"), shown as it stands.
	Payment *uuid.UUID `json:"payment,omitempty"`
	Batch   *uuid.UUID `json:"batch,omitempty"`
	// EditedAt is when its sender last changed its words ("Edited"), and
	// Edits how many times: an edit names the count it saw (EditTx).
	EditedAt *time.Time `json:"edited_at,omitempty"`
	Edits    int        `json:"edits"`
}

// Conversation is one linked business's conversation, as the list shows
// it: the business, its last message, how many of its messages are
// unread, and this side's settings.
type Conversation struct {
	LinkID   uuid.UUID `json:"link"`
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	// Logo: the business has a logo, at GET /v1/links/{business}/logo.
	Logo  bool   `json:"logo"`
	State string `json:"state"`
	// Connected and Connect: see Link. Two not connected trade at the shop's
	// prices; ended between them says only that no orders are taken now.
	Connected bool     `json:"connected"`
	Connect   string   `json:"connect,omitempty"`
	Last      *Message `json:"last,omitempty"`
	Unread    int      `json:"unread"`
	Muted     bool     `json:"muted"`
	Archived  bool     `json:"archived"`
	Pinned    bool     `json:"pinned"`
	// Typing: someone on the other side is typing now.
	Typing   bool `json:"typing"`
	pinnedAt *time.Time
}

const messageCols = `m.pair_id, m.link_id, m.mine, m.kind, m.body, COALESCE(m.asked, ''), m.sender_name, m.card, m.attachment, m.forwarded, m.preview, m.mentions, m.read_at, m.created_at,
	q.pair_id, q.mine, q.kind, q.body, q.card, q.attachment, m.payment_id, m.batch_id, m.edited_at, m.edits,
	CASE WHEN m.mine THEN COALESCE(m.sender_id, '') ELSE '' END`

const messageFrom = ` FROM link_messages m LEFT JOIN link_messages q ON q.tenant_id = m.tenant_id AND q.pair_id = m.reply_to`

func scanMessage(r pgx.Row) (Message, error) {
	var m Message
	var card, qcard, att, qatt, prev, ments []byte
	var qPair *uuid.UUID
	var qMine *bool
	var qKind, qBody *string
	if err := r.Scan(&m.PairID, &m.LinkID, &m.Mine, &m.Kind, &m.Body, &m.Asked, &m.SenderName, &card, &att, &m.Forwarded, &prev, &ments, &m.ReadAt, &m.CreatedAt,
		&qPair, &qMine, &qKind, &qBody, &qcard, &qatt, &m.Payment, &m.Batch, &m.EditedAt, &m.Edits, &m.Sender); err != nil {
		return m, err
	}
	if card != nil {
		m.Card = &DocCard{}
		if err := json.Unmarshal(card, m.Card); err != nil {
			return m, err
		}
	}
	if att != nil {
		m.Attachment = &Attachment{}
		if err := json.Unmarshal(att, m.Attachment); err != nil {
			return m, err
		}
	}
	if ments != nil {
		if err := json.Unmarshal(ments, &m.Mentions); err != nil {
			return m, err
		}
		// A saved thing the sender shared is shown to them masked: the
		// full values went to the other business (saved objects §6.2).
		for i := range m.Mentions {
			if m.Mine && m.Mentions[i].Saved != nil {
				c := m.Mentions[i].Saved.Masked()
				m.Mentions[i].Saved = &c
			}
		}
	}
	if prev != nil {
		m.Preview = &Preview{}
		if err := json.Unmarshal(prev, m.Preview); err != nil {
			return m, err
		}
	}
	if qPair != nil {
		q := &Quote{PairID: *qPair, Mine: *qMine, Kind: *qKind, Body: cutRunes(*qBody, 160)}
		if qcard != nil {
			q.Card = &DocCard{}
			if err := json.Unmarshal(qcard, q.Card); err != nil {
				return m, err
			}
		}
		if qatt != nil {
			q.Attachment = &Attachment{}
			if err := json.Unmarshal(qatt, q.Attachment); err != nil {
				return m, err
			}
		}
		m.Reply = q
	}
	return m, nil
}

func cutRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// ConversationsTx is the business in scope's conversations: one per
// active link, and one per ended link that has messages, the newest
// first.
func ConversationsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Conversation, error) {
	list, _, err := ListTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	out := []Conversation{}
	var ids []uuid.UUID
	var active []bool
	for _, l := range list {
		// Two that trade without being connected are here once something
		// passed between them (Begun).
		if l.State != Active && l.State != Ended || l.State == Active && !l.Begun {
			continue
		}
		ids = append(ids, l.ID)
		active = append(active, l.State == Active)
		out = append(out, Conversation{LinkID: l.ID, Business: l.Business, Name: l.Name, State: l.State, Connected: l.Connected, Connect: l.Connect})
	}
	if len(out) == 0 {
		return out, nil
	}
	// A business is shown by the name and logo it chose (its profile).
	shown, err := ShownTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if sh, ok := shown[out[i].Business]; ok && out[i].State == Active {
			if sh.Name != "" {
				out[i].Name = sh.Name
			}
			out[i].Logo = sh.HasLogo
		}
	}
	// Two queries for every conversation (the list is polled often): each
	// link's settings, unread count and typing line, then its last message.
	byLink := map[uuid.UUID]int{}
	for i, c := range out {
		byLink[c.LinkID] = i
	}
	rows, err := tx.Query(ctx, `SELECT l.id, COALESCE(c.muted, false), COALESCE(c.archived, false), c.pinned_at,
			(SELECT count(*) FROM link_messages m WHERE m.tenant_id = $1 AND m.link_id = l.id AND NOT m.mine AND m.read_at IS NULL AND m.hidden_at IS NULL)::int,
			l.active AND taskiem_link_typing_of(l.id)
		FROM unnest($2::uuid[], $3::boolean[]) AS l(id, active)
		LEFT JOIN link_conversations c ON c.tenant_id = $1 AND c.link_id = l.id`, tenant, ids, active)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id uuid.UUID
		var muted, archived, typing bool
		var pinnedAt *time.Time
		var unread int
		if err := rows.Scan(&id, &muted, &archived, &pinnedAt, &unread, &typing); err != nil {
			rows.Close()
			return nil, err
		}
		c := &out[byLink[id]]
		c.Muted, c.Archived, c.pinnedAt, c.Pinned, c.Unread, c.Typing = muted, archived, pinnedAt, pinnedAt != nil, unread, typing
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT DISTINCT ON (m.link_id) `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.link_id = ANY ($2) AND m.hidden_at IS NULL
		ORDER BY m.link_id, m.created_at DESC, m.id DESC`, tenant, ids)
	if err != nil {
		return nil, err
	}
	lasts, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) { return scanMessage(r) })
	if err != nil {
		return nil, err
	}
	for i := range lasts {
		out[byLink[lasts[i].LinkID]].Last = &lasts[i]
	}
	// An ended link with no messages has no conversation.
	out = slices.DeleteFunc(out, func(c Conversation) bool { return c.State == Ended && c.Last == nil })
	slices.SortStableFunc(out, func(a, b Conversation) int {
		// The pinned first, the last pinned at the top, as WhatsApp's.
		switch {
		case a.pinnedAt != nil && b.pinnedAt != nil:
			return b.pinnedAt.Compare(*a.pinnedAt)
		case a.pinnedAt != nil:
			return -1
		case b.pinnedAt != nil:
			return 1
		}
		at, bt := time.Time{}, time.Time{}
		if a.Last != nil {
			at = a.Last.CreatedAt
		}
		if b.Last != nil {
			bt = b.Last.CreatedAt
		}
		return bt.Compare(at)
	})
	return out, nil
}

// Page is a page of a conversation: messages before or after a time, or
// those saying q.
type Page struct {
	Before *time.Time
	After  *time.Time
	// Around is a message (its id, the pair): the page is the messages
	// either side of it, and it, so a quote or a search result can be
	// shown in place. Before, After and Q are not used with it.
	Around *uuid.UUID
	Q      string
	Limit  int
}

// MessagesTx is a page of the business in scope's conversation with a
// link, oldest first.
func MessagesTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, p Page) ([]Message, error) {
	if p.Limit <= 0 || p.Limit > 200 {
		p.Limit = 50
	}
	if p.Around != nil {
		return messagesAroundTx(ctx, tx, tenant, link, *p.Around, p.Limit)
	}
	q := strings.TrimSpace(p.Q)
	// Following (after, with no before): the oldest of what is newer, so a
	// reader who was away for more than a page gets all of it, a page at a
	// time. Otherwise the newest page (before a time, or at all).
	following := p.After != nil && p.Before == nil && q == ""
	order := `ORDER BY m.created_at DESC, m.id DESC`
	if following {
		order = `ORDER BY m.created_at, m.id`
	}
	rows, err := tx.Query(ctx, `SELECT `+messageCols+messageFrom+`
		WHERE m.tenant_id = $1 AND m.link_id = $2 AND m.hidden_at IS NULL AND ($3::timestamptz IS NULL OR m.created_at < $3) AND ($4::timestamptz IS NULL OR m.created_at > $4)
		  AND ($5 = '' OR m.body ILIKE '%' || $5 || '%' OR m.card ->> 'reference' ILIKE '%' || $5 || '%' OR m.card ->> 'note' ILIKE '%' || $5 || '%')
		`+order+` LIMIT $6`, tenant, link, p.Before, p.After, likeSafe(q), p.Limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) { return scanMessage(r) })
	if out == nil {
		out = []Message{}
	}
	if !following {
		slices.Reverse(out) // the newest page, oldest first
	}
	return out, err
}

// UnreadTx is the newest of what the other side wrote in a conversation
// that the business in scope has not read, newest first.
func UnreadTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, limit int) ([]Message, error) {
	rows, err := tx.Query(ctx, `SELECT `+messageCols+messageFrom+`
		WHERE m.tenant_id = $1 AND m.link_id = $2 AND m.hidden_at IS NULL AND NOT m.mine AND m.read_at IS NULL
		ORDER BY m.created_at DESC, m.id DESC LIMIT $3`, tenant, link, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) { return scanMessage(r) })
}

// messagesAroundTx is up to limit messages centred on one (the older half,
// it, and the newer half), oldest first.
func messagesAroundTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID, limit int) ([]Message, error) {
	var at time.Time
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT created_at, id FROM link_messages WHERE tenant_id = $1 AND link_id = $2 AND pair_id = $3 AND hidden_at IS NULL`, tenant, link, pair).Scan(&at, &id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	half := limit / 2
	collect := func(sql string, args ...any) ([]Message, error) {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) { return scanMessage(r) })
	}
	// It and the older ones, newest first; then the newer ones, oldest first.
	older, err := collect(`SELECT `+messageCols+messageFrom+`
		WHERE m.tenant_id = $1 AND m.link_id = $2 AND m.hidden_at IS NULL AND (m.created_at, m.id) <= ($3, $4)
		ORDER BY m.created_at DESC, m.id DESC LIMIT $5`, tenant, link, at, id, half+1)
	if err != nil {
		return nil, err
	}
	newer, err := collect(`SELECT `+messageCols+messageFrom+`
		WHERE m.tenant_id = $1 AND m.link_id = $2 AND m.hidden_at IS NULL AND (m.created_at, m.id) > ($3, $4)
		ORDER BY m.created_at, m.id LIMIT $5`, tenant, link, at, id, limit-half)
	if err != nil {
		return nil, err
	}
	slices.Reverse(older)
	return append(older, newer...), nil
}

// likeSafe takes the wildcards out of a search's words.
func likeSafe(q string) string {
	return strings.NewReplacer(`\`, ``, `%`, ``, `_`, ``).Replace(q)
}

// SearchTx is the business in scope's messages that say q, across its
// conversations, the newest first.
func SearchMessagesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, q string, limit int) ([]Message, error) {
	q = likeSafe(strings.TrimSpace(q))
	if len([]rune(q)) < 2 {
		return []Message{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := tx.Query(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.hidden_at IS NULL AND (m.body ILIKE '%' || $2 || '%' OR m.card ->> 'reference' ILIKE '%' || $2 || '%' OR m.card ->> 'note' ILIKE '%' || $2 || '%')
		ORDER BY m.created_at DESC LIMIT $3`, tenant, q, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) { return scanMessage(r) })
	if out == nil {
		out = []Message{}
	}
	return out, err
}

// Sender is who sends a message: the member, and the first name the
// other side sees.
type Sender struct {
	ID        string
	FirstName string
}

// SendTx sends a message from the business in scope to a linked
// business: its own copy, then the other side's through the door, in the
// transaction (the caller's last writes). replyTo quotes a message of the
// conversation (its id). It answers the message and the business told.
func SendTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, body string, replyTo *uuid.UUID, from Sender, by Actor) (Message, uuid.UUID, error) {
	return SendWithTx(ctx, tx, tenant, link, body, from, by, SendOpts{ReplyTo: replyTo})
}

// SendOpts is what a message carries besides its words.
type SendOpts struct {
	// ReplyTo quotes a message of the conversation (its id).
	ReplyTo *uuid.UUID
	// Ours is a photo, a PDF or a voice note, our copy, already in our own
	// storage; TheirCopy makes the other side's copy in its own storage,
	// called after the door has been entered (the scope narrowed to that
	// business and the crossing audited), just before its row is written.
	// If it fails nothing is sent; if the transaction fails after it, the
	// caller removes what it made. The words are then a caption, and may
	// be empty.
	Ours      *Attachment
	TheirCopy func(ctx context.Context, other uuid.UUID) (*Attachment, error)
	// MaxPerDay is the plan's limit on messages sent per UTC day (0: no
	// limit), refused with ErrLimit.
	MaxPerDay int64
	// Forwarded marks a message forwarded from another conversation.
	Forwarded bool
	// Preview is the first link's preview, on both copies; its picture
	// (Image) is our copy, and TheirImage makes the other side's copy in
	// its own storage, as TheirCopy does a file's. When it fails, the
	// other side's preview goes without a picture.
	Preview    *Preview
	TheirImage func(ctx context.Context, other uuid.UUID) (*PreviewImage, error)
	// Mentions are the message's structured references (checked by the
	// caller); the other side's copy names a business without our link.
	Mentions []Mention
	// ClientID is an id the sender made for this message: a send repeated
	// with the same one is the same message (see MessageByClientTx).
	ClientID *uuid.UUID
}

// ErrDuplicate is a message with this client id already sent: a send
// repeated while the first was still being written.
var ErrDuplicate = errors.New("links: message already sent")

// MessageByClientTx is the message this business sent in a conversation
// with a client id, or nil when there is none: a repeated send answers the
// first rather than sending again.
func MessageByClientTx(ctx context.Context, tx pgx.Tx, tenant, link, client uuid.UUID) (*Message, error) {
	m, err := scanMessage(tx.QueryRow(ctx, `SELECT `+messageCols+messageFrom+`
		WHERE m.tenant_id = $1 AND m.link_id = $2 AND m.client_id = $3 AND m.hidden_at IS NULL`, tenant, link, client))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// SendWithTx is SendTx with what o carries.
func SendWithTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, body string, from Sender, by Actor, o SendOpts) (Message, uuid.UUID, error) {
	replyTo, ourFile := o.ReplyTo, o.Ours
	var ours, theirs []byte
	preview := StoredPreview(o.Preview)
	if len(o.Mentions) > 0 {
		ours, _ = json.Marshal(o.Mentions)
		other := make([]Mention, len(o.Mentions))
		for i, x := range o.Mentions {
			x.Link, x.Ref = uuid.Nil, ""
			other[i] = x
		}
		theirs, _ = json.Marshal(other)
	}
	body = strings.TrimSpace(body)
	if (body == "" && ourFile == nil) || len([]rune(body)) > MaxMessage || (ourFile == nil) != (o.TheirCopy == nil) {
		return Message{}, uuid.Nil, fmt.Errorf("%w: a message says something, in up to %d characters", ErrInvalid, MaxMessage)
	}
	if o.MaxPerDay > 0 {
		n, err := SentTodayTx(ctx, tx, tenant)
		if err != nil {
			return Message{}, uuid.Nil, err
		}
		if n >= o.MaxPerDay {
			return Message{}, uuid.Nil, fmt.Errorf("%w: this plan allows at most %d messages to linked businesses a day", ErrLimit, o.MaxPerDay)
		}
	}
	// The stored attachment keeps its path, which the API never shows.
	jsonOf := func(a *Attachment) []byte {
		if a == nil {
			return nil
		}
		a.Name = cutRunes(strings.TrimSpace(a.Name), 120)
		raw, _ := json.Marshal(a.Map(map[string]any{"kind": a.Kind, "type": a.Type, "size": a.Size, "name": a.Name, "path": a.Path}))
		return raw
	}
	l, err := GetTx(ctx, tx, link)
	if err != nil {
		return Message{}, uuid.Nil, err
	}
	if l.State != Active {
		return Message{}, uuid.Nil, fmt.Errorf("%w: you are no longer linked with %s", ErrState, l.Name)
	}
	if replyTo != nil {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_messages WHERE tenant_id = $1 AND link_id = $2 AND pair_id = $3 AND kind NOT IN ('diary', 'taskiem'))`, tenant, link, *replyTo).Scan(&ok); err != nil {
			return Message{}, uuid.Nil, err
		}
		if !ok {
			return Message{}, uuid.Nil, fmt.Errorf("%w: that message is not in this conversation", ErrInvalid)
		}
	}
	name := cutRunes(strings.TrimSpace(from.FirstName), 80)
	pair := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO link_messages (id, tenant_id, link_id, pair_id, mine, kind, body, sender_name, sender_id, reply_to, attachment, forwarded, preview, mentions, client_id)
		VALUES ($1, $2, $3, $4, true, 'text', $5, $6, $7, $8, $9, $10, $11, $12, $13)`, uuid.Must(uuid.NewV7()), tenant, link, pair, body, name, from.ID, replyTo, jsonOf(ourFile), o.Forwarded, preview, ours, o.ClientID); err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "link_messages_client" {
			return Message{}, uuid.Nil, ErrDuplicate
		}
		return Message{}, uuid.Nil, err
	}
	m, err := scanMessage(tx.QueryRow(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.pair_id = $2`, tenant, pair))
	if err != nil {
		return m, uuid.Nil, err
	}
	fromBusiness, err := businessName(ctx, tx, tenant)
	if err != nil {
		return m, uuid.Nil, err
	}
	detail, _ := json.Marshal(map[string]any{"message": pair})
	other, err := EnterTx(ctx, tx, link, "link.message", detail, by)
	if err != nil {
		return m, uuid.Nil, err
	}
	var theirFile *Attachment
	if o.TheirCopy != nil {
		if theirFile, err = o.TheirCopy(ctx, other); err != nil {
			return m, other, fmt.Errorf("%w: the file could not be kept for the other business; nothing was sent", ErrStorage)
		}
	}
	theirPreview := preview
	if o.Preview != nil && o.Preview.Image != nil {
		p := *o.Preview
		p.Image = nil
		if o.TheirImage != nil {
			if img, err := o.TheirImage(ctx, other); err == nil {
				p.Image = img
			}
		}
		theirPreview = StoredPreview(&p)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO link_messages (id, tenant_id, link_id, pair_id, mine, kind, body, sender_name, reply_to, created_at, attachment, forwarded, preview, mentions)
		VALUES ($1, $2, $3, $4, false, 'text', $5, $6, $7, $8, $9, $10, $11, $12)`, uuid.Must(uuid.NewV7()), other, link, pair, body, name, replyTo, m.CreatedAt, jsonOf(theirFile), o.Forwarded, theirPreview, theirs); err != nil {
		return m, other, err
	}
	// For the other side's workflows (L6): a message from a linked business.
	ev := map[string]any{"link": link, "business": fromBusiness, "text": body, "sender": name, "message_id": pair}
	if m.Reply != nil && m.Reply.Card != nil {
		ev["about"] = map[string]any{"doc": m.Reply.Card.Doc, "reference": m.Reply.Card.Reference}
	}
	if ourFile != nil {
		ev["attachment"] = ourFile.Kind
	}
	err = QueueEventTx(ctx, tx, other, EventThreadMessage, pair.String(), ev)
	return m, other, err
}

// SentTodayTx is how many messages the business in scope sent to linked
// businesses this UTC day (its plan's messages per day, §13).
func SentTodayTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int64, error) {
	var n int64
	// A reaction counts as a message, when it is first given.
	err := tx.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND mine AND kind = 'text'
			AND created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC')
		+ (SELECT count(*) FROM link_message_reactions WHERE tenant_id = $1 AND mine
			AND created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC')`, tenant).Scan(&n)
	return n, err
}

// MarkReadTx marks the business in scope's unread messages from a link read,
// and the other side's copies of them read too, through the door: the
// double tick. It answers how many it marked.
func MarkReadTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, by Actor) (int, error) {
	rows, err := tx.Query(ctx, `UPDATE link_messages SET read_at = now() WHERE tenant_id = $1 AND link_id = $2 AND NOT mine AND kind = 'text' AND read_at IS NULL
		RETURNING pair_id`, tenant, link)
	if err != nil {
		return 0, err
	}
	pairs, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	// Cards are Taskiem's: read with the rest, and nothing to tell.
	if _, err := tx.Exec(ctx, `UPDATE link_messages SET read_at = now() WHERE tenant_id = $1 AND link_id = $2 AND NOT mine AND read_at IS NULL`, tenant, link); err != nil {
		return 0, err
	}
	if len(pairs) == 0 {
		return 0, nil
	}
	ok, err := active(ctx, tx, link)
	if err != nil || !ok {
		return len(pairs), err
	}
	detail, _ := json.Marshal(map[string]any{"read": len(pairs)})
	if _, err := EnterTx(ctx, tx, link, "link.read", detail, by); err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `UPDATE link_messages SET read_at = now() WHERE link_id = $1 AND mine AND pair_id = ANY ($2) AND read_at IS NULL`, link, pairs)
	return len(pairs), err
}

// Settings are this side's settings for a conversation.
type ConversationSettings struct {
	Muted    *bool `json:"muted"`
	Archived *bool `json:"archived"`
	Pinned   *bool `json:"pinned"`
}

// MaxPinned is how many conversations may be pinned, as WhatsApp's.
const MaxPinned = 3

// SetConversationTx mutes or archives the business in scope's
// conversation with a link (what it names).
func SetConversationTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, s ConversationSettings, by string) error {
	if _, err := GetTx(ctx, tx, link); err != nil {
		return err
	}
	if s.Pinned != nil && *s.Pinned {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM link_conversations WHERE tenant_id = $1 AND pinned_at IS NOT NULL AND link_id <> $2`, tenant, link).Scan(&n); err != nil {
			return err
		}
		if n >= MaxPinned {
			return fmt.Errorf("%w: up to %d chats can be pinned; unpin one first", ErrState, MaxPinned)
		}
	}
	_, err := tx.Exec(ctx, `INSERT INTO link_conversations (tenant_id, link_id, muted, archived, pinned_at, updated_by)
		VALUES ($1, $2, COALESCE($3, false), COALESCE($4, false), CASE WHEN $5 THEN now() END, $6)
		ON CONFLICT (tenant_id, link_id) DO UPDATE SET muted = COALESCE($3, link_conversations.muted), archived = COALESCE($4, link_conversations.archived),
			pinned_at = CASE WHEN $5 IS NULL THEN link_conversations.pinned_at WHEN $5 THEN COALESCE(link_conversations.pinned_at, now()) END,
			updated_by = EXCLUDED.updated_by, updated_at = now()`, tenant, link, s.Muted, s.Archived, s.Pinned, by)
	return err
}

// MutedTx reports whether the business in scope muted its conversation
// with a link.
func MutedTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) (bool, error) {
	var muted bool
	err := tx.QueryRow(ctx, `SELECT muted FROM link_conversations WHERE tenant_id = $1 AND link_id = $2`, tenant, link).Scan(&muted)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return muted, err
}

// CardTx writes a card into the business in scope's conversation with a
// link (Taskiem's, in that side's own scope): pair is the same on both
// sides, so a reply quoting it on one side quotes it on the other. A card
// already written answers as it was.
func CardTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID, mine bool, c DocCard) error {
	raw, _ := json.Marshal(c)
	_, err := tx.Exec(ctx, `INSERT INTO link_messages (id, tenant_id, link_id, pair_id, mine, kind, card) VALUES ($1, $2, $3, $4, $5, 'card', $6)
		ON CONFLICT (tenant_id, pair_id) DO NOTHING`, uuid.Must(uuid.NewV7()), tenant, link, pair, mine, raw)
	return err
}

// DiaryTx writes a diary line into the business in scope's conversation
// with a link (docs/spec/chat-tools.md §3): a change this side made with a
// chat tool, on this side only. It has no pair on the other side, which
// never sees it.
func DiaryTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, body string, from Sender) (Message, error) {
	return PaymentDiaryTx(ctx, tx, tenant, link, body, from, nil, nil)
}

// PaymentDiaryTx is DiaryTx for a payment (or a batch of them) made from
// this conversation: the line names it, so it shows as the payment
// stands (paid, failed with Try again).
func PaymentDiaryTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, body string, from Sender, payment, batch *uuid.UUID) (Message, error) {
	body = strings.TrimSpace(body)
	if body == "" || len([]rune(body)) > 300 {
		return Message{}, fmt.Errorf("%w: a diary line is 1 to 300 characters", ErrInvalid)
	}
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO link_messages (id, tenant_id, link_id, pair_id, mine, kind, body, sender_name, sender_id, payment_id, batch_id)
		VALUES ($1, $2, $3, $1, true, 'diary', $4, $5, NULLIF($6, ''), $7, $8)`, id, tenant, link, body, from.FirstName, from.ID, payment, batch); err != nil {
		return Message{}, err
	}
	row := tx.QueryRow(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.id = $2`, tenant, id)
	return scanMessage(row)
}

// TaskiemNoteTx keeps what Taskiem answered a "@Taskiem" typed in the
// business in scope's conversation with a link: on this side only, never
// seen by the other. client is the send's client id: a repeated send finds
// this note (MessageByClientTx) rather than asking Taskiem again.
func TaskiemNoteTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, asked, answer string, from Sender, client *uuid.UUID) (Message, error) {
	asked, answer = cutRunes(strings.TrimSpace(asked), 1000), cutRunes(strings.TrimSpace(answer), 1000)
	if asked == "" || answer == "" {
		return Message{}, fmt.Errorf("%w: a note asks and answers something", ErrInvalid)
	}
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO link_messages (id, tenant_id, link_id, pair_id, mine, kind, body, asked, sender_name, sender_id, client_id)
		VALUES ($1, $2, $3, $1, true, 'taskiem', $4, $5, $6, NULLIF($7, ''), $8)`, id, tenant, link, answer, asked, from.FirstName, from.ID, client); err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "link_messages_client" {
			return Message{}, ErrDuplicate
		}
		return Message{}, err
	}
	row := tx.QueryRow(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.id = $2`, tenant, id)
	return scanMessage(row)
}

// ThreadTx is a document's thread in the business in scope: the cards of
// the document (doc and reference, ours), and the messages quoting them,
// oldest first.
func ThreadTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, doc, reference string) ([]Message, error) {
	rows, err := tx.Query(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.hidden_at IS NULL AND (
			(m.kind = 'card' AND m.card ->> 'doc' = $2 AND m.card ->> 'reference' = $3)
			OR m.reply_to IN (SELECT c.pair_id FROM link_messages c WHERE c.tenant_id = $1 AND c.kind = 'card' AND c.card ->> 'doc' = $2 AND c.card ->> 'reference' = $3))
		ORDER BY m.created_at, m.pair_id LIMIT 200`, tenant, doc, reference)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) { return scanMessage(r) })
	if out == nil {
		out = []Message{}
	}
	return out, err
}

// LinkWith is the business in scope's active link with another business,
// by that business's id; ErrNotFound when there is none.
func LinkWith(ctx context.Context, tx pgx.Tx, business uuid.UUID) (Link, error) {
	list, _, err := ListTx(ctx, tx)
	if err != nil {
		return Link{}, err
	}
	for _, l := range list {
		if l.Business == business && l.State == Active {
			return l, nil
		}
	}
	return Link{}, ErrNotFound
}

// CardForTx is the newest card of a document in the business in scope
// (to quote it), nil when there is none.
func CardForTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, doc, reference string) (*Message, error) {
	m, err := scanMessage(tx.QueryRow(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.kind = 'card'
		AND m.card ->> 'doc' = $2 AND upper(m.card ->> 'reference') = upper($3) ORDER BY m.created_at DESC LIMIT 1`, tenant, doc, reference))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &m, err
}

// RecordSentTx keeps the chat app's id of a conversation's message told
// to a person's phone (by the keyed hash of their address), so their
// reply quoting it there goes into the conversation.
func RecordSentTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel string, addrHash []byte, id string, link, pair uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO link_chat_sent (tenant_id, channel, address_hash, message_id, link_id, pair_id) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT DO NOTHING`, tenant, channel, addrHash, id, link, pair)
	return err
}

// MessageTx is one message of a conversation, by its pair id.
func MessageTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID) (Message, error) {
	return scanMessage(tx.QueryRow(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.link_id = $2 AND m.pair_id = $3`, tenant, link, pair))
}

// SentTx is the conversation's message a chat app's message to this
// address was, in the business in scope: its link and id; ok false when
// it was none.
func SentTx(ctx context.Context, tx pgx.Tx, channel string, addrHash []byte, id string) (uuid.UUID, uuid.UUID, bool, error) {
	var link, pair uuid.UUID
	err := tx.QueryRow(ctx, `SELECT link_id, pair_id FROM link_chat_sent WHERE channel = $1 AND address_hash = $2 AND message_id = $3`, channel, addrHash, id).Scan(&link, &pair)
	if errors.Is(err, pgx.ErrNoRows) {
		return link, pair, false, nil
	}
	return link, pair, err == nil, err
}

// AttachmentTx is this side's copy of a message's attachment, by the
// message's id, in the business in scope's conversation with a link; a
// message deleted for this side has none to give.
func AttachmentTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID) (Attachment, error) {
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT attachment FROM link_messages WHERE tenant_id = $1 AND link_id = $2 AND pair_id = $3 AND hidden_at IS NULL`, tenant, link, pair).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && raw == nil) {
		return Attachment{}, fmt.Errorf("%w: no such file", ErrNotFound)
	}
	if err != nil {
		return Attachment{}, err
	}
	var a struct {
		Attachment
		Path        string `json:"path"`
		PreviewPath string `json:"preview_path"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return Attachment{}, err
	}
	a.Attachment.Path, a.Attachment.PreviewPath = a.Path, a.PreviewPath
	return a.Attachment, nil
}

// SetFileFactsTx keeps what was learnt of this side's copy of a message's
// file once it was looked at after sending (a PDF's pages and picture),
// and where its picture is, so the message reads as changed in the live
// stream and the app's sync. A message hidden for this side is left.
func SetFileFactsTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID, f media.Facts, previewPath string) error {
	set := f.Map(nil)
	if previewPath != "" {
		set["preview_path"] = previewPath
	}
	raw, err := json.Marshal(set)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE link_messages SET attachment = attachment || $4::jsonb
		WHERE tenant_id = $1 AND link_id = $2 AND pair_id = $3 AND attachment IS NOT NULL AND hidden_at IS NULL`, tenant, link, pair, raw)
	return err
}

// PreviewImageTx is where this side keeps the picture of a message's link
// preview, for the business in scope.
func PreviewImageTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID) (PreviewImage, error) {
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT preview->'image' FROM link_messages WHERE tenant_id = $1 AND link_id = $2 AND pair_id = $3 AND hidden_at IS NULL`, tenant, link, pair).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && raw == nil) {
		return PreviewImage{}, fmt.Errorf("%w: no such picture", ErrNotFound)
	}
	if err != nil {
		return PreviewImage{}, err
	}
	var img PreviewImage
	if err := json.Unmarshal(raw, &img); err != nil {
		return img, err
	}
	if img.Path == "" {
		return img, fmt.Errorf("%w: no such picture", ErrNotFound)
	}
	return img, nil
}

// HideTx deletes a message for the business in scope: its own copy is
// hidden from its view, the other side's copy stays (each side keeps the
// record of the trade). A document's card is never hidden.
func HideTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID) error {
	var kind string
	err := tx.QueryRow(ctx, `UPDATE link_messages SET hidden_at = COALESCE(hidden_at, now()) WHERE tenant_id = $1 AND link_id = $2 AND pair_id = $3
		RETURNING kind`, tenant, link, pair).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: no such message", ErrNotFound)
	}
	if err != nil {
		return err
	}
	if kind == "card" {
		return fmt.Errorf("%w: a document's card stays in the conversation", ErrInvalid)
	}
	return nil
}

// ForwardableTx is a message of the business in scope's conversation
// with a link that can be forwarded: its words, this side's copy of its
// file, and its preview. A card is not forwarded (its document is this
// business's).
func ForwardableTx(ctx context.Context, tx pgx.Tx, tenant, link, pair uuid.UUID) (Message, *Attachment, error) {
	m, err := scanMessage(tx.QueryRow(ctx, `SELECT `+messageCols+messageFrom+` WHERE m.tenant_id = $1 AND m.link_id = $2 AND m.pair_id = $3 AND m.hidden_at IS NULL`, tenant, link, pair))
	if errors.Is(err, pgx.ErrNoRows) {
		return m, nil, fmt.Errorf("%w: no such message", ErrNotFound)
	}
	if err != nil {
		return m, nil, err
	}
	if m.Kind == "card" {
		return m, nil, fmt.Errorf("%w: a document's card is not forwarded; open the document instead", ErrInvalid)
	}
	if m.Attachment == nil {
		return m, nil, nil
	}
	a, err := AttachmentTx(ctx, tx, tenant, link, pair)
	if err != nil {
		return m, nil, err
	}
	return m, &a, nil
}

// TypingTx says the business in scope is typing in its conversation with
// a link, for a few seconds (not through the door: no words, not
// audited).
func TypingTx(ctx context.Context, tx pgx.Tx, link uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT taskiem_link_typing($1)`, link)
	return err
}

// TypingOfTx reports whether the other side of a link is typing now.
func TypingOfTx(ctx context.Context, tx pgx.Tx, link uuid.UUID) (bool, error) {
	var typing bool
	err := tx.QueryRow(ctx, `SELECT taskiem_link_typing_of($1)`, link).Scan(&typing)
	return typing, err
}

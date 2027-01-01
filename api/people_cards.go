package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/peoplechats"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Businesses inside people chats (people-chatting §10.1) and money between
// people (§11 A). A product, a business, an order or a delivery is shared
// as a card carrying only what is needed to show it and open it; opening it
// reads the live data through the doors as the person opening it (an order
// only when it is theirs, else only what was shared). A "your share" card
// carries an amount, what it is for and the payer's bank account as they
// typed or saved it, never checked by Taskiem, which moves no money; either
// side marks it paid.

// payoutAccount is a person's own bank account for being paid back, and
// "Your bank account" on You (docs/spec/personal-money.md §10.2), where
// Withdraw sends their wallet's money.
type payoutAccount struct {
	Bank          string `json:"bank"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	// BankCode is the bank's code in Taskiem wallet's list of banks
	// (GET /v1/me/wallet/banks): given, the bank finds the account's name.
	BankCode string `json:"bank_code,omitempty"`
	// checked: the name is the bank's, found for this bank and number
	// (sealed with it; never sent on a share card).
	checked bool
	// changedAt: when the person last changed (or removed) a bank account
	// the bank had named, after their first (person_bank_changes); nil
	// for the first one ever.
	changedAt *time.Time
}

// youBankCooling is how long after a change of "Your bank account" no
// withdrawal reaches it: time for the person to see the push and act if
// someone else changed it.
const youBankCooling = 24 * time.Hour

// withdrawFrom is when withdrawals reach the account, while that is still
// to come; nil once they can.
func (a *payoutAccount) withdrawFrom() *time.Time {
	if a == nil || a.changedAt == nil {
		return nil
	}
	t := a.changedAt.Add(youBankCooling)
	if !time.Now().Before(t) {
		return nil
	}
	return &t
}

// payoutSealed is what is sealed: the account and whether the bank named it.
type payoutSealed struct {
	payoutAccount
	Checked bool `json:"checked"`
}

var nubanOnly = regexp.MustCompile(`^[0-9]{10}$`)

var bankCodeOnly = regexp.MustCompile(`^[0-9A-Za-z]{3,6}$`)

func (a *payoutAccount) check() error {
	a.Bank, a.AccountName, a.BankCode = strings.TrimSpace(a.Bank), strings.TrimSpace(a.AccountName), strings.TrimSpace(a.BankCode)
	a.AccountNumber = strings.NewReplacer(" ", "", "-", "").Replace(a.AccountNumber)
	if a.Bank == "" || len([]rune(a.Bank)) > 80 || a.AccountName == "" || len([]rune(a.AccountName)) > 120 || !nubanOnly.MatchString(a.AccountNumber) ||
		a.BankCode != "" && !bankCodeOnly.MatchString(a.BankCode) {
		return customerSendErr{http.StatusBadRequest, "A bank account is the bank's name, a 10-digit account number and the name on the account."}
	}
	return nil
}

// peopleCard is a card in a people chat.
type peopleCard struct {
	// Type: product, business, order, delivery, split ("your share"), basket
	// or saved (a saved thing shared).
	Type  string `json:"type"`
	Title string `json:"title"`
	// Saved is the saved thing shared, as it was when sent.
	Saved *saved.Card `json:"saved,omitempty"`
	// The business shared, or the business of the product, order or
	// delivery.
	BusinessID *uuid.UUID `json:"business_id,omitempty"`
	Business   string     `json:"business,omitempty"`
	Area       string     `json:"area,omitempty"`
	// A product: its id, and its price when shared.
	ItemID    string `json:"item_id,omitempty"`
	PriceKobo *int64 `json:"price_kobo,omitempty"`
	// An order or a delivery: its reference and state when shared, and a
	// delivery's progress then.
	Reference string            `json:"reference,omitempty"`
	State     string            `json:"state,omitempty"`
	Delivery  *deliveryProgress `json:"delivery,omitempty"`
	// A share: how much, what for, and the account to pay it to, as the
	// one who paid typed or saved it.
	AmountKobo *int64         `json:"amount_kobo,omitempty"`
	What       string         `json:"what,omitempty"`
	PayTo      *payoutAccount `json:"pay_to,omitempty"`
	// A share marked paid (by either side), and whether by you.
	Paid     bool       `json:"paid,omitempty"`
	PaidAt   *time.Time `json:"paid_at,omitempty"`
	PaidByMe *bool      `json:"paid_by_me,omitempty"`
	// PaidBy is who else in the group marked it, by the name the reader
	// sees them by there. Never kept: set as messages are read.
	PaidBy string `json:"paid_by,omitempty"`
	// A shared basket of ordering together (5b C): made by the server
	// when someone starts one; opening it reads the basket live.
	BasketID *uuid.UUID `json:"basket_id,omitempty"`
	// A share sent from a basket (5b C2, "I'll pay all"): who it is for,
	// as the sender named them (in a group, one card per member).
	ForID *uuid.UUID `json:"for_id,omitempty"`
	For   string     `json:"for,omitempty"`
	// PayFromWallet: a share card sent to the reader, not paid, theirs
	// to pay (in a group: naming them, or no one), that their Taskiem
	// wallet can pay (opened, not on hold or closed): POST
	// /v1/me/payments {share}. Whether the sender has a wallet is not
	// said. Never kept: set as messages are read.
	PayFromWallet bool `json:"pay_from_wallet,omitempty"`
}

// shareWalletPayable says whether card, read by person (mine: they sent
// it), is a share they may pay from a wallet.
func shareWalletPayable(card *peopleCard, mine bool, person uuid.UUID) bool {
	return card != nil && card.Type == "split" && !mine && !card.Paid && card.AmountKobo != nil && *card.AmountKobo >= 100 &&
		(card.ForID == nil || *card.ForID == person)
}

// cardRequest is a card to share.
type cardRequest struct {
	Type       string         `json:"type"`
	BusinessID *uuid.UUID     `json:"business_id"`
	ItemID     string         `json:"item_id"`
	Reference  string         `json:"reference"`
	AmountKobo int64          `json:"amount_kobo"`
	What       string         `json:"what"`
	PayTo      *payoutAccount `json:"pay_to"`
	// Saved is one of the sender's own saved things (type saved; saved
	// objects S1): shared as a copy of it now (saved_share.go).
	Saved *savedShare `json:"saved"`
}

// enterCardTx goes through the card door into a business, as the person.
func enterCardTx(ctx context.Context, tx pgx.Tx, person, business uuid.UUID, what string) error {
	_, err := tx.Exec(ctx, `SELECT taskiem_people_card_enter($1, $2, $3)`, person, business, what)
	return doorErr(err)
}

// productTx is one product of a business's published shop, through the
// card door.
func (s *Server) productTx(ctx context.Context, tx pgx.Tx, person, business uuid.UUID, item string) (shopItem, chatlinks.Card, error) {
	if err := enterCardTx(ctx, tx, person, business, "product"); err != nil {
		return shopItem{}, chatlinks.Card{}, err
	}
	card, err := chatlinks.CardTx(ctx, tx, business, s.previewDomain(), time.Now())
	if err != nil {
		return shopItem{}, card, err
	}
	shop, err := theirShopTx(ctx, tx, business, card.Name)
	if err != nil {
		return shopItem{}, card, err
	}
	for _, it := range shop.Items {
		if it.ID == item {
			return it, card, nil
		}
	}
	return shopItem{}, card, customerSendErr{http.StatusNotFound, "This product is not in their shop now."}
}

// orderOfTx is one of the person's own orders (Orders on You's row), or
// nil when it is not theirs.
func (s *Server) orderOfTx(ctx context.Context, tx pgx.Tx, person, business uuid.UUID, ref string) (*personOrder, error) {
	list, err := s.personOrdersTx(ctx, tx, person, &business, &ref, nil, nil, 1)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

// deliveryOfTx is the rider's progress on one of the person's orders,
// through the order door.
func (s *Server) deliveryOfTx(ctx context.Context, tx pgx.Tx, person, business uuid.UUID, ref string) (*deliveryProgress, error) {
	if err := s.enterOrderTx(ctx, tx, person, business, ref, "customer.order_detail"); err != nil {
		return nil, err
	}
	if s.Orders == nil {
		return nil, nil
	}
	o, err := s.Orders.GetOrder(ctx, tx, business, ref)
	if errors.Is(err, storefront.ErrNoOrder) {
		return nil, errDoorNone
	}
	if err != nil || o.Fulfilment != "delivery" {
		return nil, err
	}
	return deliveryProgressTx(ctx, tx, business, o.ID)
}

func orderTitle(o personOrder) string {
	if o.Kind == "booking" {
		return "Booking " + o.Reference
	}
	return "Order " + o.Reference
}

// makeCard makes the card the person shares, from what they can see
// themself: a product of a business's published shop, a business that
// shows itself, one of their own orders, its delivery, or a share.
func (s *Server) makeCard(ctx context.Context, person uuid.UUID, in cardRequest) (*peopleCard, error) {
	c := &peopleCard{Type: in.Type}
	needBusiness := func() error {
		if in.BusinessID == nil {
			return customerSendErr{http.StatusBadRequest, "business_id is required for this card"}
		}
		b := *in.BusinessID
		c.BusinessID = &b
		return nil
	}
	switch in.Type {
	case "product":
		if err := needBusiness(); err != nil {
			return nil, err
		}
		if in.ItemID == "" || len(in.ItemID) > 100 {
			return nil, customerSendErr{http.StatusBadRequest, "item_id is required for a product card"}
		}
		err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			it, card, err := s.productTx(ctx, tx, person, *in.BusinessID, in.ItemID)
			if err != nil {
				return err
			}
			c.ItemID, c.Title, c.PriceKobo, c.Business, c.Area = it.ID, it.Name, it.PriceKobo, card.Name, card.Area
			return nil
		})
		return c, err
	case "business":
		if err := needBusiness(); err != nil {
			return nil, err
		}
		err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			if err := enterCardTx(ctx, tx, person, *in.BusinessID, "business"); err != nil {
				return err
			}
			card, err := chatlinks.CardTx(ctx, tx, *in.BusinessID, s.previewDomain(), time.Now())
			c.Title, c.Business, c.Area = card.Name, card.Name, card.Area
			return err
		})
		return c, err
	case "order", "delivery":
		if err := needBusiness(); err != nil {
			return nil, err
		}
		if in.Reference == "" || len(in.Reference) > 80 {
			return nil, customerSendErr{http.StatusBadRequest, "reference is required for an order or delivery card"}
		}
		err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			o, err := s.orderOfTx(ctx, tx, person, *in.BusinessID, in.Reference)
			if err != nil {
				return err
			}
			if o == nil {
				return customerSendErr{http.StatusNotFound, "Only your own orders can be shared."}
			}
			c.Business, c.Reference, c.State, c.Title = o.Business, o.Reference, o.State, orderTitle(*o)
			if in.Type == "order" {
				return nil
			}
			if o.Earlier {
				return errOrderEarlier
			}
			if c.Delivery, err = s.deliveryOfTx(ctx, tx, person, *in.BusinessID, in.Reference); err != nil {
				return err
			}
			if c.Delivery == nil {
				return customerSendErr{http.StatusConflict, "No rider has this order yet: share the order instead."}
			}
			c.Title = "Delivery of " + strings.ToLower(orderTitle(*o)[:1]) + orderTitle(*o)[1:]
			return nil
		})
		return c, err
	case "split":
		in.What = strings.TrimSpace(in.What)
		if in.AmountKobo < 100 || in.AmountKobo > 100_000_000_000 {
			return nil, customerSendErr{http.StatusBadRequest, "amount_kobo is from ₦1 to ₦1,000,000,000"}
		}
		if in.What == "" || len([]rune(in.What)) > 120 {
			return nil, customerSendErr{http.StatusBadRequest, "what it is for is required (up to 120 characters)"}
		}
		amount := in.AmountKobo
		c.AmountKobo, c.What = &amount, in.What
		c.Title = "Your share: " + storefront.FormatNaira(amount)
		if in.PayTo != nil {
			if err := in.PayTo.check(); err != nil {
				return nil, err
			}
			c.PayTo = in.PayTo
			return c, nil
		}
		err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			a, err := s.payoutAccountTx(ctx, tx, person)
			if err != nil {
				return err
			}
			if a == nil {
				return customerSendErr{http.StatusBadRequest, "Add the bank account to be paid to (pay_to), or save yours first."}
			}
			c.PayTo = a
			return nil
		})
		return c, err
	}
	return nil, customerSendErr{http.StatusBadRequest, "a card's type is product, business, order, delivery or split"}
}

// liveCard is what a card shows when opened now.
type liveCard struct {
	// Yours: an order or a delivery that is the person's own, read live;
	// otherwise only what was shared is shown (live is null).
	Yours bool `json:"yours"`
	// A product as its shop has it now, or a business as it shows itself.
	Product  *shopItem       `json:"product,omitempty"`
	Business *chatlinks.Card `json:"business,omitempty"`
	// An order of the person's own, as Orders on You has it.
	Order *personOrder `json:"order,omitempty"`
	// Its rider's progress now.
	Delivery *deliveryProgress `json:"delivery,omitempty"`
	// A basket as it is now, for someone who reaches it.
	Basket *basketOut `json:"basket,omitempty"`
}

// openPeopleCard is GET /v1/me/people/{id}/messages/{message}/card: the
// card as shared, and as it is now when the person opening it may see it:
// a product's current price, a business's card, an order only when it is
// theirs. 403 blocked when the business blocked them.
func (s *Server) openPeopleCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var card *peopleCard
	err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		c, err := peopleCopyTx(ctx, tx, person, chi.URLParam(r, "id"), false)
		if err != nil {
			return err
		}
		m, err := ownMessageTx(ctx, tx, person, c, chi.URLParam(r, "message"))
		if err != nil {
			return err
		}
		if m.Kind != "card" || m.Deleted {
			return errDoorNone
		}
		key, err := s.keys().KeyTx(ctx, tx, person, false)
		if err != nil {
			return err
		}
		v, _ := m.view(key, person)
		card = v.Card
		return nil
	})
	if err == nil && card == nil {
		err = errDoorNone
	}
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	s.answerCard(w, r, person, card)
}

// answerCard answers a card as shared, and as it is now when the person
// opening it may see it (a people chat's or a group's).
func (s *Server) answerCard(w http.ResponseWriter, r *http.Request, person uuid.UUID, card *peopleCard) {
	ctx := r.Context()
	var err error
	live := liveCard{}
	// Each look at a business through a door is in its audit chain:
	// limited per person, as looks at orders are.
	if card.BusinessID != nil && !s.orderLookAllowed(w, person) {
		return
	}
	switch card.Type {
	case "product":
		err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			it, _, err := s.productTx(ctx, tx, person, *card.BusinessID, card.ItemID)
			var se customerSendErr
			if errors.As(err, &se) && se.code == http.StatusNotFound {
				return nil // no longer sold: what was shared only
			}
			if err == nil {
				live.Product = &it
			}
			return err
		})
	case "business":
		err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			if err := enterCardTx(ctx, tx, person, *card.BusinessID, "business"); err != nil {
				return err
			}
			b, err := chatlinks.CardTx(ctx, tx, *card.BusinessID, s.previewDomain(), time.Now())
			live.Business = &b
			return err
		})
	case "basket":
		if card.BasketID != nil {
			var b basketOut
			b, err = s.basketView(ctx, person, *card.BasketID)
			if err == nil {
				live.Basket = &b
			}
		}
	case "order", "delivery":
		err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
			o, err := s.orderOfTx(ctx, tx, person, *card.BusinessID, card.Reference)
			if err != nil || o == nil {
				return err // not theirs: what was shared only
			}
			live.Yours, live.Order = true, o
			if card.Type == "delivery" && !o.Earlier {
				live.Delivery, err = s.deliveryOfTx(ctx, tx, person, *card.BusinessID, card.Reference)
			}
			return err
		})
	}
	if errors.Is(err, errDoorNone) {
		err = nil // the business no longer shows itself: what was shared only
	}
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"card": card, "live": live})
}

// markSplitPaid is POST /v1/me/people/{id}/messages/{message}/paid
// {paid}: either side marks a share paid (or not yet); both copies show
// it. Taskiem moves no money and checks no payment.
func (s *Server) markSplitPaid(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var in struct {
		Paid bool `json:"paid"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out peopleMessage
	err = s.peopleTx(ctx, person, func(tx pgx.Tx) error {
		c, err := peopleCopyTx(ctx, tx, person, chi.URLParam(r, "id"), true)
		if err != nil {
			return err
		}
		m, err := ownMessageTx(ctx, tx, person, c, chi.URLParam(r, "message"))
		if err != nil {
			return err
		}
		if err := splitPaidTx(ctx, tx, person, c, m, in.Paid); err != nil {
			return err
		}
		row, err := ownMessageTx(ctx, tx, person, c, m.ID.String())
		if err != nil {
			return err
		}
		key, err := s.keys().KeyTx(ctx, tx, person, false)
		if err != nil {
			return err
		}
		ticks, err := s.readTicksTx(ctx, tx, person, c.Peer)
		if err != nil {
			return err
		}
		out, _ = row.view(key, person)
		out = hideRead(out, ticks)
		return nil
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// splitPaidTx marks share card m of the person's copy c paid (or not yet),
// by the person: their copy, and the other's once the chat is no longer a
// request on either side and no block stands between them. Mark as paid,
// and a share paid from the person's wallet (you_pays.go).
func splitPaidTx(ctx context.Context, tx pgx.Tx, person uuid.UUID, c peopleCopy, m peopleRow, paid bool) error {
	if m.cardType == nil || *m.cardType != "split" || m.Deleted {
		return customerSendErr{http.StatusConflict, "Only a share card is marked paid."}
	}
	// Both copies show it: not from a suspended person.
	if err := notSuspendedTx(ctx, tx, person); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE people_messages SET paid_at = CASE WHEN $3 THEN now() END, paid_by_me = CASE WHEN $3 THEN true END
		WHERE person_id = $1 AND id = $2`, person, m.ID, paid); err != nil {
		return err
	}
	// The other's copy shows it only once the chat is no longer a
	// request on either side and no block stands between them: a
	// request's sender learns nothing of the recipient (as with read
	// marks and reactions).
	if c.RequestAt == nil && !c.Blocked {
		peer, ok, err := reachIfDeliveredTx(ctx, tx, c, m)
		if err != nil {
			return err
		}
		if ok {
			theyBlocked, err := theyBlockedTx(ctx, tx, peer, person)
			if err != nil {
				return err
			}
			var theirRequest bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM people_chats WHERE person_id = $1 AND conversation_id = $2 AND request_at IS NOT NULL)`,
				peer, c.Conversation).Scan(&theirRequest); err != nil {
				return err
			}
			if !theyBlocked && !theirRequest {
				if _, err := tx.Exec(ctx, `UPDATE people_messages SET paid_at = CASE WHEN $4 THEN now() END, paid_by_me = CASE WHEN $4 THEN false END
					WHERE person_id = $1 AND conversation_id = $2 AND id = $3`, peer, c.Conversation, m.ID, paid); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// payoutAccountTx is the person's saved account, opened; nil without one.
func (s *Server) payoutAccountTx(ctx context.Context, tx pgx.Tx, person uuid.UUID) (*payoutAccount, error) {
	var sealed []byte
	err := tx.QueryRow(ctx, `SELECT sealed FROM person_payout_accounts WHERE person_id = $1`, person).Scan(&sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	key, err := s.keys().KeyTx(ctx, tx, person, false)
	if err != nil {
		return nil, err
	}
	raw, err := peoplechats.Open(key, person, "payout", sealed)
	if err != nil {
		return nil, err
	}
	var a payoutSealed
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	out := a.payoutAccount
	out.checked = a.Checked && out.BankCode != ""
	if err := tx.QueryRow(ctx, `SELECT changed_at FROM person_bank_changes WHERE person_id = $1`, person).Scan(&out.changedAt); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return &out, nil
}

// payoutWords say what Taskiem does with the account: withdrawals go to
// it once the bank named it; otherwise only friends paying back use it.
func payoutWords(a *payoutAccount) string {
	if a != nil && a.checked {
		return "The bank says this account is " + a.AccountName + "'s. Withdrawals from your Taskiem wallet go here, and friends can pay you back here."
	}
	return "Taskiem does not check this account and moves no money: friends pay you with their own bank app."
}

// getPayoutAccount is GET /v1/me/payout-account: the bank account the
// person saved for being paid back and for withdrawals ({account: null}
// without one), and whether the bank named it (checked).
func (s *Server) getPayoutAccount(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var a *payoutAccount
	err = db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
		a, err = s.payoutAccountTx(r.Context(), tx, person)
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"account": a, "checked": a != nil && a.checked, "words": payoutWords(a), "withdraw_from": a.withdrawFrom()})
}

// payoutProtected is whether the person's bank account is guarded: a
// bank account the bank named was saved once (person_bank_changes), or one
// is saved now. Changing or removing it then needs the PIN or a passkey,
// starts 24 hours before withdrawals reach the new one, is audited and is
// pushed to the person.
func payoutProtected(ctx context.Context, tx pgx.Tx, person uuid.UUID, cur *payoutAccount) (bool, error) {
	if cur != nil && cur.checked {
		return true, nil
	}
	var ever bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM person_bank_changes WHERE person_id = $1)`, person).Scan(&ever)
	return ever, err
}

// personAuditTx records a change on the person's own side in the
// platform's chain, as deleting the account is.
func personAuditTx(ctx context.Context, tx pgx.Tx, person uuid.UUID, action string, detail map[string]any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_scope', $1, true)`, db.Scope(ops.PlatformChain)); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'person', $2, $3, $2, $4)`, ops.PlatformChain, person.String(), action, raw)
	return err
}

// nameWords are a name's words, folded (case and tone marks let go):
// "ADE, TOLU" and "Tolu Adé" share both.
func nameWords(name string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(lang.Fold(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) >= 2 {
			out[w] = true
		}
	}
	return out
}

// namesMeet reports whether a bank's name for an account shares a word
// with any of the person's names (any order, any case).
func namesMeet(bank string, names ...string) bool {
	b := nameWords(bank)
	for _, n := range names {
		for w := range nameWords(n) {
			if b[w] {
				return true
			}
		}
	}
	return false
}

// bankDailyChecks is how many accounts one person may have the bank name
// in a day (and 20 a minute, platformCall's): each is a name enquiry at
// iswallet on Taskiem's key.
const bankDailyChecks = 30

// payoutPut is PUT /v1/me/payout-account's body.
type payoutPut struct {
	payoutAccount
	youProofIn
}

// putPayoutAccount is PUT /v1/me/payout-account {bank, account_number,
// account_name, bank_code?, pin? | passkey?}: saved on the person's side,
// sealed under their key. With bank_code (from GET /v1/me/wallet/banks),
// the bank's name is the list's and the bank finds the account's name,
// which is kept instead of the one typed (checked): only such an account
// takes withdrawals (docs/spec/personal-money.md §10.2). Where Taskiem
// cannot ask banks, it is kept as typed, unchecked.
//
// The first bank account the bank names is saved with no more than the
// session's proof: nothing is at stake yet. Once one was, changing or
// removing it needs the PIN or a passkey asked for you.bank_account (403
// step_up otherwise), and withdrawals reach the new one 24 hours later;
// each change is audited and pushed to the person. With a wallet, an
// account in another name is refused (409 not_your_name): the bank's name
// must share a word with the wallet's or the person's. 400 no_such_bank,
// no_such_account (only when the bank says so); 429 slow_down (too many
// lookups); 502 provider for any other failure.
func (s *Server) putPayoutAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var req payoutPut
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	in := req.payoutAccount
	typed, typedBank := strings.TrimSpace(in.AccountName), strings.TrimSpace(in.Bank)
	if strings.TrimSpace(in.BankCode) != "" {
		if typed == "" {
			in.AccountName = "-" // the bank names it below
		}
		if typedBank == "" {
			in.Bank = "-" // the list of banks names it below
		}
	}
	if err := in.check(); err != nil {
		s.personFail(w, r, err)
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	var cur *payoutAccount
	var guarded bool
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		if cur, err = s.payoutAccountTx(ctx, tx, person); err != nil {
			return err
		}
		guarded, err = payoutProtected(ctx, tx, person, cur)
		return err
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	with := ""
	if guarded {
		var ok bool
		if with, ok = s.youProof(w, r, youBankOp, 0, req.youProofIn, func(action string, detail map[string]any) error {
			return db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error { return personAuditTx(ctx, tx, person, action, detail) })
		}); !ok {
			return
		}
	}
	if in.BankCode != "" {
		bank, err := s.bankFromList(ctx, person, in.BankCode)
		if err == nil {
			if !s.limiter("you-names-day:"+person.String(), 24*time.Hour/bankDailyChecks, bankDailyChecks).Allow() {
				s.payFail(w, r, refusePay(http.StatusTooManyRequests, "slow_down", "Too many bank accounts looked up today: try again tomorrow."))
				return
			}
			var name string
			if name, err = s.bankNameOf(ctx, in.BankCode, in.AccountNumber); err == nil {
				in.Bank, in.AccountName, in.checked = bank, name, true
			}
		}
		switch {
		case errors.Is(err, errNoBanks):
			// Kept as typed: nobody here can ask the bank.
			if typed == "" || typedBank == "" {
				s.personFail(w, r, customerSendErr{http.StatusBadRequest, "Type the bank's name and the name on the account."})
				return
			}
			in.Bank, in.AccountName = typedBank, typed
		case err != nil:
			s.payFail(w, r, err)
			return
		}
	}
	if in.checked {
		// With a wallet, withdrawals go only to an account in the
		// person's name: the bank's name shares a word with theirs.
		mine, err := s.youNames(ctx, person)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if mine != nil && !namesMeet(in.AccountName, mine...) {
			s.payFail(w, r, refusePay(http.StatusConflict, "not_your_name", "This account is in another name: withdrawals go only to an account in your name."))
			return
		}
	}
	same := cur != nil && cur.checked && in.checked && cur.BankCode == in.BankCode && cur.AccountNumber == in.AccountNumber
	err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		key, err := s.keys().KeyTx(ctx, tx, person, true)
		if err != nil {
			return err
		}
		raw, _ := json.Marshal(payoutSealed{payoutAccount: in, Checked: in.checked})
		sealed, err := peoplechats.Seal(key, person, "payout", raw)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO person_payout_accounts (person_id, sealed) VALUES ($1, $2)
			ON CONFLICT (person_id) DO UPDATE SET sealed = EXCLUDED.sealed, updated_at = now()`, person, sealed); err != nil {
			return err
		}
		switch {
		case guarded && !same:
			// A change: withdrawals reach the new account 24 hours from now.
			if _, err := tx.Exec(ctx, `INSERT INTO person_bank_changes (person_id, changed_at) VALUES ($1, now())
				ON CONFLICT (person_id) DO UPDATE SET changed_at = now()`, person); err != nil {
				return err
			}
		case !guarded && in.checked:
			// The first bank account the bank named: at once.
			if _, err := tx.Exec(ctx, `INSERT INTO person_bank_changes (person_id) VALUES ($1) ON CONFLICT (person_id) DO NOTHING`, person); err != nil {
				return err
			}
		}
		if !guarded && !in.checked {
			return nil // a share card's account only: nothing at stake
		}
		detail := map[string]any{"bank": in.Bank, "last4": last4(in.AccountNumber), "checked": in.checked, "first": !guarded}
		if with != "" {
			detail["confirmed_with"] = with
		}
		if in, err = s.payoutAccountRead(ctx, tx, person, in); err != nil {
			return err
		}
		return personAuditTx(ctx, tx, person, "you.bank_account.change", detail)
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if guarded && !same {
		s.tellBankChange(ctx, person, "Your bank account changed to "+in.Bank+" ••"+last4(in.AccountNumber)+
			". Withdrawals reach it in 24 hours. If you did not change it, change your PIN and write to Taskiem's support.")
		s.tellAccount(ctx, person, subjectAccount, "account.told.bank_changed", "bank", whatsapp.SafeText(in.Bank), "account", "••"+last4(in.AccountNumber))
	}
	writeJSON(w, http.StatusOK, map[string]any{"account": in, "checked": in.checked, "words": payoutWords(&in), "withdraw_from": in.withdrawFrom()})
}

// payoutAccountRead is in with what the database now says of its
// changes (the time withdrawals reach it from).
func (s *Server) payoutAccountRead(ctx context.Context, tx pgx.Tx, person uuid.UUID, in payoutAccount) (payoutAccount, error) {
	err := tx.QueryRow(ctx, `SELECT changed_at FROM person_bank_changes WHERE person_id = $1`, person).Scan(&in.changedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return in, err
}

// youNames are the names an account for withdrawals may be in: the
// wallet's and the person's own; nil while they have no wallet.
func (s *Server) youNames(ctx context.Context, person uuid.UUID) ([]string, error) {
	space, err := s.moneySpaceOf(ctx, person)
	if err != nil || space == uuid.Nil {
		return nil, err
	}
	var m *receiveMoney
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		var err error
		m, err = loadReceiveMoney(ctx, tx, space)
		return err
	}); err != nil || m == nil {
		return nil, err
	}
	var name string
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, person).Scan(&name)
	}); err != nil {
		return nil, err
	}
	return []string{deref(m.AccountName), name}, nil
}

// tellBankChange pushes a change of the person's bank account to their
// devices: always, whatever they turned off. Their linked chats and email
// are told too (tellAccount, as every change of how the account pays).
func (s *Server) tellBankChange(ctx context.Context, person uuid.UUID, words string) {
	if _, err := s.PersonPusher().PushPerson(context.WithoutCancel(ctx), person, chatlinks.PersonPush{Title: "Your bank account", Body: words, Link: "/you/settings/payout",
		Tag: "bank-account"}); err != nil {
		s.Logger.Warn("you: pushing a bank account change", "err", err)
	}
}

// last4 is an account number's last four digits.
func last4(n string) string {
	if len(n) < 4 {
		return n
	}
	return n[len(n)-4:]
}

// deletePayoutAccount is DELETE /v1/me/payout-account {pin? | passkey?}:
// once a bank account the bank named was saved, removing it needs the PIN
// or a passkey asked for you.bank_account, is audited and pushed, and
// counts as a change (the next account waits 24 hours for withdrawals).
func (s *Server) deletePayoutAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var proof youProofIn
	if err := decodeOptional(r, &proof); err != nil {
		s.fail(w, r, err)
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	var cur *payoutAccount
	var guarded bool
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		if cur, err = s.payoutAccountTx(ctx, tx, person); err != nil {
			return err
		}
		guarded, err = payoutProtected(ctx, tx, person, cur)
		return err
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	with := ""
	if guarded && cur != nil {
		var ok bool
		if with, ok = s.youProof(w, r, youBankOp, 0, proof, func(action string, detail map[string]any) error {
			return db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error { return personAuditTx(ctx, tx, person, action, detail) })
		}); !ok {
			return
		}
	}
	err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM person_payout_accounts WHERE person_id = $1`, person)
		if err != nil || !guarded || tag.RowsAffected() == 0 {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE person_bank_changes SET changed_at = now() WHERE person_id = $1`, person); err != nil {
			return err
		}
		return personAuditTx(ctx, tx, person, "you.bank_account.remove", map[string]any{"bank": cur.Bank, "last4": last4(cur.AccountNumber), "confirmed_with": with})
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if guarded && cur != nil {
		s.tellBankChange(ctx, person, "Your bank account "+cur.Bank+" ••"+last4(cur.AccountNumber)+" was removed. If you did not remove it, change your PIN and write to Taskiem's support.")
		s.tellAccount(ctx, person, subjectAccount, "account.told.bank_removed", "bank", whatsapp.SafeText(cur.Bank), "account", "••"+last4(cur.AccountNumber))
	}
	w.WriteHeader(http.StatusNoContent)
}

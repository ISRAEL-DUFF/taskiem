package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Paying a business and friends from the wallet (docs/spec/personal-money.md
// §10.1, phase 5; "As built: phase 5 (server)"). POST /v1/me/payments takes
// what is paid instead of a payee: a business's order ({order:
// {business_id, reference}}), its invoice ({invoice: {chat_id,
// invoice_id}}), or a friend's share card ({share: {chat_id | group_id,
// message_id}}). The payment is prepared for exactly what is due, to:
//
//   - the other side's Taskiem wallet, wallet to wallet (free, at once),
//     when it has one: the business's, or the friend's (their money
//     space's, active);
//   - else, for an order or an invoice, the collection account its pay
//     link would use (the one-time account number the business's provider
//     gives for it), so the business's matching counts it exactly; for a
//     share, the friend's own bank account ("Your bank account", only once
//     the bank named it);
//   - else nothing: refused in plain words, the pay link or share card
//     staying for paying another way.
//
// It is then a payment on You like any other (confirmed with the PIN, the
// fingerprint or a passkey, every limit, a proved device, its key,
// Cancel, Try again, the receipt, its end told). What it pays is kept
// beside it (you_pays, 01010): one target is paid from a wallet once (at
// most one payment on its way or paid per target, whoever pays), it is
// checked again as it is confirmed (cancelled with why when what is due,
// or where it goes, changed), and once paid its target is settled once:
// the business's line of money in counted towards the order or invoice
// (wallet to wallet: matched, so it is neither counted again nor left as
// a leak), a share card marked paid with a line in the chat.

// youPaysOrder is an order of the person's: its business and reference.
type youPaysOrder struct {
	BusinessID uuid.UUID `json:"business_id"`
	Reference  string    `json:"reference"`
}

// youPaysInvoice is an invoice to the person, from the business they chat
// with (chat_id: their chat with it).
type youPaysInvoice struct {
	ChatID    uuid.UUID `json:"chat_id"`
	InvoiceID uuid.UUID `json:"invoice_id"`
}

// youPaysShare is a share card the person was sent: in a people chat
// (their copy's id) or a group.
type youPaysShare struct {
	ChatID    *uuid.UUID `json:"chat_id"`
	GroupID   *uuid.UUID `json:"group_id"`
	MessageID uuid.UUID  `json:"message_id"`
}

// youPaysReq is what a payment on You pays, instead of a payee: one of an
// order, an invoice or a share card.
type youPaysReq struct {
	Order   *youPaysOrder   `json:"order,omitempty"`
	Invoice *youPaysInvoice `json:"invoice,omitempty"`
	Share   *youPaysShare   `json:"share,omitempty"`
}

func (q youPaysReq) given() int {
	n := 0
	for _, b := range []bool{q.Order != nil, q.Invoice != nil, q.Share != nil} {
		if b {
			n++
		}
	}
	return n
}

// paymentPays is what a payment pays, as the API shows it (Payment.pays).
type paymentPays struct {
	Kind       string     `json:"kind"`
	Title      string     `json:"title"`
	BusinessID *uuid.UUID `json:"business_id,omitempty"`
	Reference  string     `json:"reference"`
	ChatID     *uuid.UUID `json:"chat_id,omitempty"`
	GroupID    *uuid.UUID `json:"group_id,omitempty"`
	// Settled: once paid, its order or invoice counted it, or its share
	// card is marked paid.
	Settled bool `json:"settled"`
}

// paysCol is a payment's paymentPays, as paymentCols reads it.
const paysCol = `(SELECT jsonb_build_object('kind', y.kind, 'title', y.title, 'business_id', y.business_id, 'reference', y.reference,
	'chat_id', y.chat_id, 'group_id', y.group_id, 'settled', y.settled_at IS NOT NULL) FROM you_pays y WHERE y.payment_id = payments.id)`

// youPaysTarget is what is paid, read now: how much is due, and where it
// goes.
type youPaysTarget struct {
	kind      string
	key       string
	business  *uuid.UUID
	reference string
	chat      *uuid.UUID
	group     *uuid.UUID
	friend    *uuid.UUID
	title     string
	note      string
	amount    int64
	number    string
	bank      string
	wallet    bool
}

// The refusals of paying from the wallet, with their codes.
var (
	errPaysNotFound   = refusePay(http.StatusNotFound, "not_found", "Nothing like that is yours to pay.")
	errPaysOne        = refusePay(http.StatusBadRequest, "pays", "Pay one thing: an order, an invoice or a share card.")
	errPaysClosed     = refusePay(http.StatusConflict, "closed", "This order is closed.")
	errPaysPaid       = refusePay(http.StatusConflict, "already_paid", "This is paid already: nothing is due on it.")
	errPaysBusy       = refusePay(http.StatusConflict, "being_paid", "This is being paid from a Taskiem wallet already. Wait for it to finish.")
	errPaysNoAccount  = refusePay(http.StatusConflict, "no_account", "They have no Taskiem wallet or account number to pay into from your wallet. Pay on their pay page instead.")
	errPaysOwnShare   = refusePay(http.StatusConflict, "own_share", "This is your own share card: the others pay it.")
	errPaysOtherShare = refusePay(http.StatusForbidden, "not_your_share", "This share is for someone else in the group.")
)

// youPaysErr reads the doors' refusals (the order and chat doors, people
// chats) as a payment's.
func youPaysErr(err error) error {
	var se customerSendErr
	var pr payRefused
	switch {
	case err == nil, errors.As(err, &pr):
		return err
	case errors.Is(err, errDoorNone), errors.Is(err, pgx.ErrNoRows), errors.Is(err, storefront.ErrNoOrder), errors.Is(err, invoicing.ErrNotFound):
		return errPaysNotFound
	case errors.Is(err, errDoorBlocked):
		return refusePay(http.StatusForbidden, "blocked", "This business is not taking messages from you.")
	case errors.Is(err, errDoorOff):
		return refusePay(http.StatusConflict, "area_off", "This business has turned this off for now. Ask them in the chat.")
	case errors.Is(err, errOrderEarlier):
		return refusePay(http.StatusConflict, "earlier", "This order was made with your number before it was on your account, so it cannot be paid here. Chat with the business about it.")
	case errors.As(err, &se):
		return refusePay(se.code, "refused", se.msg)
	}
	return err
}

// youPaysResolve reads what req pays, as the person may see it: how much
// is due and where it goes. With issue, an order's or invoice's
// collection account is asked for when there is none open (preparing);
// without, only one open now is read (checking again as it is
// confirmed). noWallet goes by bank even where the other side has a
// wallet.
func (s *Server) youPaysResolve(ctx context.Context, person uuid.UUID, req youPaysReq, issue, noWallet bool) (youPaysTarget, error) {
	var t youPaysTarget
	var err error
	switch {
	case req.given() != 1:
		return t, errPaysOne
	case req.Order != nil:
		t, err = s.youPaysOrderOf(ctx, person, *req.Order, issue, noWallet)
	case req.Invoice != nil:
		t, err = s.youPaysInvoiceOf(ctx, person, *req.Invoice, issue, noWallet)
	default:
		t, err = s.youPaysShareOf(ctx, person, *req.Share, noWallet)
	}
	return t, youPaysErr(err)
}

// youPaysWalletOf is the Taskiem wallet tenant holds, while tenant is active:
// its own account number and bank; ok false without one.
func (s *Server) youPaysWalletOf(ctx context.Context, tenant uuid.UUID) (number, bank string, ok bool, err error) {
	err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var n, b *string
		e := tx.QueryRow(ctx, `SELECT r.account_number, r.bank_name FROM receive_money r JOIN tenants t ON t.id = r.tenant_id
			WHERE r.tenant_id = $1 AND t.status = 'active' AND r.account_number IS NOT NULL`, tenant).Scan(&n, &b)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		number, bank, ok = *n, deref(b), *n != "" && deref(b) != ""
		return nil
	})
	return number, bank, ok, err
}

// youWalletReady says whether the person's own wallet can pay now: opened
// (its number issued), not on hold or closed. Its limits are not
// checked here: they are as a payment is prepared and confirmed.
func (s *Server) youWalletReady(ctx context.Context, person uuid.UUID) bool {
	space, err := s.moneySpaceOf(ctx, person)
	if err != nil || space == uuid.Nil {
		return false
	}
	_, _, ok, err := s.youPaysWalletOf(ctx, space)
	return err == nil && ok
}

// youPaysOrderOf is one of the person's orders, through its door
// (customer.pay), as its pay link would be: what it asks now, to the
// business's wallet or the order's one-time account number.
func (s *Server) youPaysOrderOf(ctx context.Context, person uuid.UUID, in youPaysOrder, issue, noWallet bool) (youPaysTarget, error) {
	ref := strings.TrimSpace(in.Reference)
	if s.Orders == nil || in.BusinessID == uuid.Nil || ref == "" || len(ref) > 80 {
		return youPaysTarget{}, errDoorNone
	}
	business := in.BusinessID
	t := youPaysTarget{kind: "order", key: "order:" + business.String() + ":" + ref, business: &business, reference: ref}
	var ord storefront.Order
	name := ""
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		list, err := s.personOrdersTx(ctx, tx, person, &business, &ref, nil, nil, 1)
		if err != nil {
			return err
		}
		if len(list) == 1 {
			if list[0].Earlier {
				return errOrderEarlier
			}
			name = list[0].Business
		}
		if err := s.enterOrderTx(ctx, tx, person, business, ref, "customer.pay"); err != nil {
			return err
		}
		ord, err = s.Orders.GetOrder(ctx, tx, business, ref)
		return err
	})
	if err != nil {
		return t, err
	}
	// As its pay link (payLinkTx), each refusal with its code.
	switch {
	case ord.PaidInShares && slices.Contains(storefront.PayableStatuses, ord.Status):
		return t, refusePay(http.StatusConflict, "not_payable", "Each pays their own share of this order: pay from the basket in your chat or group.")
	case ord.Status == "price_changed":
		return t, refusePay(http.StatusConflict, "not_payable", "This order waits for you to confirm a new price. Ask them in the chat.")
	case !slices.Contains(storefront.PayableStatuses, ord.Status):
		return t, errPaysClosed
	case ord.BalanceKobo() <= 0:
		return t, errPaysPaid
	case ord.Payment == "none":
		return t, refusePay(http.StatusConflict, "not_payable", "They take payment for this outside the app. Ask them how to pay.")
	case !ord.PayableNow():
		return t, refusePay(http.StatusConflict, "not_payable", "You pay once they accept your order. They will tell you in the chat.")
	case ord.AskedKobo() <= 0 && ord.PaidAt != nil && ord.PayToKobo == nil:
		// What it asked was paid; any rest is asked later, as a step.
		return t, errPaysPaid
	case ord.AskedKobo() <= 0:
		return t, refusePay(http.StatusConflict, "not_payable", "Nothing is asked on this order now: they will say when the rest is due.")
	}
	t.amount = ord.AskedKobo()
	if name == "" {
		name = "them"
	}
	what := "Order " + ref
	if ord.Kind == "booking" {
		what = "Booking " + ref
	}
	// Its words wherever the payment is shown (its confirm, Transactions,
	// the receipt): the order and whose it is, never "Other".
	t.title = clipRunes(what+" from "+name, 200)
	t.note = clipRunes(t.title, 80)
	return t, s.youPaysCollect(ctx, &t, noWallet, func() (string, string, bool, error) {
		return s.youOrderAccount(ctx, business, ord, issue)
	})
}

// youOrderAccount is the one-time account number an order is paid into by
// transfer (docs/spec/iswallet-account-numbers.md N3), asked for when
// issue and none is open; ok false when the business gives none.
func (s *Server) youOrderAccount(ctx context.Context, business uuid.UUID, ord storefront.Order, issue bool) (string, string, bool, error) {
	read := func() (storefront.DoorAccount, bool, error) {
		var a storefront.DoorAccount
		var ok bool
		err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
			var err error
			a, ok, err = storefront.OpenDoorAccount(ctx, tx, business, ord.ID, time.Now())
			return err
		})
		return a, ok && a.Number != "" && a.Bank != "" && a.AmountKobo == ord.AskedKobo(), err
	}
	a, ok, err := read()
	if err != nil || ok || !issue || ord.Status != "awaiting_payment" || s.Orders.IssueTransfer == nil {
		return a.Number, a.Bank, ok, err
	}
	if err := s.Orders.TransferRequested(ctx, business, ord.ID); err != nil {
		s.warn("you: an order's account number for paying from a wallet", "business", business, "err", err)
		return "", "", false, nil
	}
	a, ok, err = read()
	return a.Number, a.Bank, ok, err
}

// youPaysInvoiceOf is an invoice to the person from the business of their
// chat (customer.pay), for what is due: to the business's wallet or the
// invoice's one-time account number.
func (s *Server) youPaysInvoiceOf(ctx context.Context, person uuid.UUID, in youPaysInvoice, issue, noWallet bool) (youPaysTarget, error) {
	if s.Invoices == nil || in.ChatID == uuid.Nil || in.InvoiceID == uuid.Nil {
		return youPaysTarget{}, errDoorNone
	}
	chat := in.ChatID
	t := youPaysTarget{kind: "invoice", reference: in.InvoiceID.String(), chat: &chat}
	var x invoicing.Invoice
	var business uuid.UUID
	name := ""
	err := s.doorOnce(ctx, person, chat.String(), "customer.pay", map[string]any{"invoice": in.InvoiceID.String(), "from": "wallet"}, func(tx pgx.Tx, c personChat) error {
		var err error
		business, name = c.Business, c.Name
		x, err = s.customerInvoiceTx(ctx, tx, c, person, in.InvoiceID.String())
		return err
	})
	if err != nil {
		return t, err
	}
	t.business, t.key = &business, "invoice:"+business.String()+":"+x.ID.String()
	switch {
	case x.Currency != "" && !strings.EqualFold(x.Currency, moneylog.Naira):
		return t, refusePay(http.StatusConflict, "other_currency", "This invoice is in "+strings.ToUpper(x.Currency)+": your wallet pays naira only. Pay on the invoice's page.")
	case x.Status == "paid" || x.DueKobo <= 0 && x.Status != "void":
		return t, errPaysPaid
	case !x.Payable():
		return t, refusePay(http.StatusConflict, "closed", "This invoice was cancelled: nothing is due on it.")
	}
	t.amount = x.DueKobo
	if name == "" {
		name = "them"
	}
	t.title = clipRunes("Invoice "+x.Number+" from "+name, 200)
	t.note = clipRunes(t.title, 80)
	return t, s.youPaysCollect(ctx, &t, noWallet, func() (string, string, bool, error) {
		return s.youInvoiceAccount(ctx, business, x, issue)
	})
}

// youInvoiceAccount is the invoice's open one-time account number for
// what is due, asked for when issue and none is open.
func (s *Server) youInvoiceAccount(ctx context.Context, business uuid.UUID, x invoicing.Invoice, issue bool) (string, string, bool, error) {
	read := func() (customerTransfer, error) {
		var out customerTransfer
		err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
			cur, err := s.Invoices.Get(ctx, tx, business, x.ID.String())
			if err != nil {
				return err
			}
			out, err = customerTransferOf(ctx, tx, cur)
			return err
		})
		return out, err
	}
	a, err := read()
	ok := func(a customerTransfer) bool {
		return a.State == "open" && a.AccountNumber != "" && a.BankName != "" && a.AmountKobo == x.DueKobo
	}
	if err != nil || ok(a) || !issue {
		return a.AccountNumber, a.BankName, err == nil && ok(a), err
	}
	if _, err := s.Invoices.IssueFor(ctx, business, x.ID, "transfer", 0, 0); err != nil {
		if !errors.Is(err, invoicing.ErrNoRail) {
			s.warn("you: an invoice's account number for paying from a wallet", "business", business, "err", err)
		}
		return "", "", false, nil
	}
	if a, err = read(); err != nil {
		return "", "", false, err
	}
	return a.AccountNumber, a.BankName, ok(a), nil
}

// youPaysCollect sets where an order's or invoice's payment goes: the
// business's Taskiem wallet, or the collection account account gives.
func (s *Server) youPaysCollect(ctx context.Context, t *youPaysTarget, noWallet bool, account func() (string, string, bool, error)) error {
	if !noWallet {
		number, bank, ok, err := s.youPaysWalletOf(ctx, *t.business)
		if err != nil {
			return err
		}
		if ok {
			t.number, t.bank, t.wallet = number, bank, true
			return nil
		}
	}
	number, bank, ok, err := account()
	if err != nil {
		return err
	}
	if !ok {
		return errPaysNoAccount
	}
	t.number, t.bank = number, bank
	return nil
}

// youPaysShareOf is a share card the person was sent, in a people chat
// (accepted, not blocked) or a group they are in (theirs to pay when it
// names them, or names no one): to the friend's wallet, or their bank
// account the bank named.
func (s *Server) youPaysShareOf(ctx context.Context, person uuid.UUID, in youPaysShare, noWallet bool) (youPaysTarget, error) {
	if (in.ChatID == nil) == (in.GroupID == nil) || in.MessageID == uuid.Nil {
		return youPaysTarget{}, refusePay(http.StatusBadRequest, "share", "Say which share card to pay: its chat or group, and the card.")
	}
	t := youPaysTarget{kind: "share", reference: in.MessageID.String(), chat: in.ChatID, group: in.GroupID}
	var card *peopleCard
	var friend uuid.UUID
	err := s.peopleTx(ctx, person, func(tx pgx.Tx) error {
		if in.GroupID != nil {
			g, err := groupTx(ctx, tx, person, in.GroupID.String(), false)
			if err != nil {
				return err
			}
			if !g.current() {
				return errDoorNone
			}
			m, err := s.groupOneMessageTx(ctx, tx, person, g.ID, in.MessageID)
			if err != nil {
				return err
			}
			if m.Card == nil || m.Card.Type != "split" || m.SenderID == nil || m.Deleted {
				return refusePay(http.StatusConflict, "not_a_share", "Only a share card is paid this way.")
			}
			if m.Mine {
				return errPaysOwnShare
			}
			if m.Card.ForID != nil && *m.Card.ForID != person {
				return errPaysOtherShare
			}
			card, friend = m.Card, *m.SenderID
			t.key = "share:" + g.ID.String() + ":" + m.ID.String()
			return nil
		}
		c, err := peopleCopyTx(ctx, tx, person, in.ChatID.String(), false)
		if err != nil {
			return err
		}
		row, err := ownMessageTx(ctx, tx, person, c, in.MessageID.String())
		if err != nil {
			return err
		}
		if row.cardType == nil || *row.cardType != "split" || row.Deleted {
			return refusePay(http.StatusConflict, "not_a_share", "Only a share card is paid this way.")
		}
		if row.Mine {
			return errPaysOwnShare
		}
		switch {
		case c.Peer == nil:
			return errDoorNone
		case c.Blocked:
			return refusePay(http.StatusConflict, "blocked", "You blocked them. Unblock them to pay their share.")
		case c.RequestAt != nil:
			return refusePay(http.StatusConflict, "not_accepted", "Accept their message request before you pay them.")
		}
		key, err := s.keys().KeyTx(ctx, tx, person, false)
		if err != nil {
			return err
		}
		m, _ := row.view(key, person)
		card, friend = m.Card, *c.Peer
		t.key = "share:" + c.Conversation.String() + ":" + row.ID.String()
		return nil
	})
	if err != nil {
		return t, err
	}
	if card == nil || card.AmountKobo == nil || *card.AmountKobo < 100 {
		return t, refusePay(http.StatusConflict, "not_a_share", "Only a share card is paid this way.")
	}
	if card.Paid {
		return t, errPaysPaid
	}
	t.friend, t.amount = &friend, *card.AmountKobo
	// "Your share: the cake": the payer's own words for it.
	t.title = "Your share"
	if what := strings.TrimSpace(card.What); what != "" {
		t.title = clipRunes("Your share: "+what, 200)
	}
	t.note = clipRunes(t.title, 80)
	// Their Taskiem wallet, else their bank account the bank named.
	if !noWallet {
		space, err := s.moneySpaceOf(ctx, friend)
		if err != nil {
			return t, err
		}
		if space != uuid.Nil {
			number, bank, ok, err := s.youPaysWalletOf(ctx, space)
			if err != nil {
				return t, err
			}
			if ok {
				t.number, t.bank, t.wallet = number, bank, true
				return t, nil
			}
		}
	}
	var a *payoutAccount
	if err := s.peopleTx(ctx, friend, func(tx pgx.Tx) error {
		var err error
		a, err = s.payoutAccountTx(ctx, tx, friend)
		return err
	}); err != nil {
		return t, err
	}
	if a == nil || !a.checked {
		return t, refusePay(http.StatusConflict, "no_way", "They have no Taskiem wallet or bank account to be paid into from yours. Pay them from your bank app with the account on the card.")
	}
	t.number, t.bank = a.AccountNumber, a.Bank
	return t, nil
}

// youPaysBusyTx says whether a target is on its way (live) or paid from
// any wallet: "" when neither.
func youPaysBusyTx(ctx context.Context, tx pgx.Tx, key string) (string, error) {
	var state *string
	err := tx.QueryRow(ctx, `SELECT taskiem_you_pays_busy($1)`, key).Scan(&state)
	return deref(state), err
}

// youPaysPrepare prepares a payment from the person's wallet (p, as the
// owner of their money space) of what req pays: exactly what is due,
// refused when asked (amount, when given) is not that; where it goes as
// youPaysResolve says, by bank when the other side's wallet cannot be paid
// wallet to wallet from here.
func (s *Server) youPaysPrepare(ctx context.Context, p *Principal, req youPaysReq, asked int64, from, where string) (payment, error) {
	t, err := s.youPaysResolve(ctx, p.UserID, req, true, false)
	if err != nil {
		return payment{}, err
	}
	if asked != 0 && asked != t.amount {
		return payment{}, refusePay(http.StatusConflict, "amount_changed", fmt.Sprintf("It is %s now: look again before you pay.", invoicing.Naira(t.amount)))
	}
	var busy string
	if err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		var err error
		busy, err = youPaysBusyTx(ctx, tx, t.key)
		return err
	}); err != nil {
		return payment{}, err
	}
	switch busy {
	case "paid":
		return payment{}, errPaysPaid
	case "live":
		return payment{}, errPaysBusy
	}
	pi := payIn{AccountNumber: t.number, BankName: t.bank, AmountKobo: t.amount, Purpose: "other", PurposeNote: t.note, From: from, Where: where}
	x, err := s.preparePayment(ctx, p.TenantID, p.UserID, true, pi, p.Actor())
	if err == nil && t.wallet && x.Route != "wallet" {
		// Their wallet is not one this wallet pays wallet to wallet (another
		// mode): let it go, and pay as if they had none.
		if e := s.youPaysDrop(ctx, p.TenantID, x.ID, "Their Taskiem wallet cannot be paid from yours: paid by bank instead."); e != nil {
			return payment{}, e
		}
		if t, err = s.youPaysResolve(ctx, p.UserID, req, true, true); err != nil {
			return payment{}, err
		}
		pi.AccountNumber, pi.BankName = t.number, t.bank
		x, err = s.preparePayment(ctx, p.TenantID, p.UserID, true, pi, p.Actor())
	}
	if err != nil {
		return payment{}, err
	}
	prepared := x.ID
	err = s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO you_pays (payment_id, tenant_id, person_id, kind, target, business_id, reference, chat_id, group_id, friend_id, to_wallet, title, amount_kobo)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
			x.ID, p.TenantID, p.UserID, t.kind, t.key, t.business, t.reference, t.chat, t.group, t.friend, x.Route == "wallet", t.title, t.amount); err != nil {
			return err
		}
		var err error
		x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, x.ID))
		return err
	})
	if err != nil {
		// Never left to be confirmed as a payment that pays nothing.
		if e := s.youPaysDrop(context.WithoutCancel(ctx), p.TenantID, prepared, "It could not be prepared: try again."); e != nil {
			err = errors.Join(err, e)
		}
	}
	return x, err
}

// youPaysDrop cancels a prepared payment, with why.
func (s *Server) youPaysDrop(ctx context.Context, tenant, id uuid.UUID, why string) error {
	return s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', reason = $2, finished_at = now() WHERE id = $1 AND status = 'prepared'`, id, why)
		return err
	})
}

// youPaysRow is a payment's target as kept.
type youPaysRow struct {
	payment   uuid.UUID
	person    uuid.UUID
	kind      string
	business  *uuid.UUID
	reference string
	chat      *uuid.UUID
	group     *uuid.UUID
	toWallet  bool
	state     string
	settled   bool
	payoutRef *string
	amount    int64
	tries     int
}

const youPaysRowCols = `y.payment_id, y.person_id, y.kind, y.business_id, y.reference, y.chat_id, y.group_id, y.to_wallet, y.state, y.settled_at IS NOT NULL, p.payout_ref, y.amount_kobo`

func scanYouPays(row pgx.Row) (*youPaysRow, error) {
	var y youPaysRow
	err := row.Scan(&y.payment, &y.person, &y.kind, &y.business, &y.reference, &y.chat, &y.group, &y.toWallet, &y.state, &y.settled, &y.payoutRef, &y.amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &y, err
}

// youPaysOfTx is payment id's target, if it pays one.
func youPaysOfTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*youPaysRow, error) {
	return scanYouPays(tx.QueryRow(ctx, `SELECT `+youPaysRowCols+` FROM you_pays y JOIN payments p ON p.id = y.payment_id WHERE y.payment_id = $1`, id))
}

// req is the request that reads the row's target again.
func (y youPaysRow) req() youPaysReq {
	switch y.kind {
	case "order":
		return youPaysReq{Order: &youPaysOrder{BusinessID: idOf(y.business), Reference: y.reference}}
	case "invoice":
		id, _ := uuid.Parse(y.reference)
		return youPaysReq{Invoice: &youPaysInvoice{ChatID: idOf(y.chat), InvoiceID: id}}
	}
	id, _ := uuid.Parse(y.reference)
	return youPaysReq{Share: &youPaysShare{ChatID: y.chat, GroupID: y.group, MessageID: id}}
}

// youPaysFresh checks, as a payment on You that pays an order, an invoice
// or a share card is confirmed, that it still pays what is due where it
// was prepared to go: else it is cancelled, with why, and refused (409
// changed; already_paid, closed and the others as preparing says them). A
// payment that pays nothing goes on as it was.
func (s *Server) youPaysFresh(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			h(w, r)
			return
		}
		p := principalFrom(ctx)
		var y *youPaysRow
		var x payment
		var number string
		if err := s.tx(r, func(tx pgx.Tx) error {
			if y, err = youPaysOfTx(ctx, tx, id); err != nil || y == nil {
				return err
			}
			if x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id)); err != nil {
				return err
			}
			v, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.sealed)
			number = fmt.Sprint(v)
			return err
		}); err != nil {
			s.payFail(w, r, err)
			return
		}
		if y == nil || x.Status != "prepared" {
			h(w, r)
			return
		}
		t, err := s.youPaysResolve(ctx, p.UserID, y.req(), false, !y.toWallet)
		var pr payRefused
		switch {
		case errors.As(err, &pr) && pr.code == "not_found":
			// No longer theirs (left the group, the card deleted): let go.
			err = refusePay(http.StatusConflict, "changed", "This is no longer yours to pay: nothing was sent.")
		case errors.As(err, &pr) && pr.code == "no_account":
			err = refusePay(http.StatusConflict, "changed", "The account number for this has expired: start again to pay it.")
		case err != nil:
		case t.amount != x.AmountKobo:
			err = refusePay(http.StatusConflict, "changed", fmt.Sprintf("It is %s now, not %s: nothing was sent. Start again to pay it.", invoicing.Naira(t.amount), invoicing.Naira(x.AmountKobo)))
		case t.number != number || t.wallet != y.toWallet:
			err = refusePay(http.StatusConflict, "changed", "Where it is paid changed since you looked: nothing was sent. Start again to pay it.")
		}
		if err != nil {
			if errors.As(err, &pr) {
				if e := s.youPaysDrop(ctx, p.TenantID, id, pr.msg); e != nil {
					s.fail(w, r, e)
					return
				}
			}
			s.payFail(w, r, err)
			return
		}
		h(w, r)
	}
}

// youPaysUnique reads err from claiming a payment (confirmCheckTx): the
// one payment of a target on its way or paid already (you_pays_one_live)
// is refused, 409 being_paid.
func youPaysUnique(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "you_pays_one_live" {
		return errPaysBusy
	}
	return err
}

// youPaysAgain is Try again on a payment of an order, an invoice or a
// share card on You: prepared again from what it pays now (not from the
// account it went to, which may have changed), checked as it was; any
// other payment is the business's Try again.
func (s *Server) youPaysAgain(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			h(w, r)
			return
		}
		p := principalFrom(ctx)
		var y *youPaysRow
		var x payment
		if err := s.tx(r, func(tx pgx.Tx) error {
			if y, err = youPaysOfTx(ctx, tx, id); err != nil || y == nil {
				return err
			}
			x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id))
			return err
		}); err != nil {
			s.payFail(w, r, err)
			return
		}
		if y == nil {
			h(w, r)
			return
		}
		if x.Status != "failed" && x.Status != "reversed" {
			s.payFail(w, r, refusePay(http.StatusConflict, "not_failed", "Only a payment that did not reach them is tried again."))
			return
		}
		nx, err := s.youPaysPrepare(ctx, p, y.req(), 0, x.StartedFrom, deref(x.diaryWhere))
		if err != nil {
			s.payFail(w, r, err)
			return
		}
		if err := s.tx(r, func(tx pgx.Tx) error {
			return auditTx(r, tx, "payment.prepare", nx.ID.String(), map[string]any{"amount_kobo": nx.AmountKobo, "purpose": nx.Purpose, "again_of": id, "pays": y.kind})
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"payment": nx})
	}
}

// Settling what a wallet paid, once it is paid: the order or invoice
// counts the business's line of money in (wallet to wallet; by bank the
// business's matching counts the money into its collection account, as
// for any payment into it), the share card is marked paid. Done as the
// payment ends paid (Finish), as the line is written
// (walletTransferIn), and by a sweep for what could not be done then
// (SettleYouPays, every 15 seconds with the money pushes), each once.

// youPaysHoldFor is the longest a transfer's line waits for its payment's
// end to be recorded (youPaysHold), before it is written all the same
// (and counted by the sweep).
const youPaysHoldFor = 2 * time.Minute

// youPaysEvery is how long a target that could not be settled waits,
// doubled each time, up to a day.
const youPaysEvery = 15 * time.Second

// SettleYouPays settles the paid targets due, every money space's, and
// answers how many were settled.
func (s *Server) SettleYouPays(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_you_pays_due(100)`)
	if err != nil {
		return 0, err
	}
	spaces, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (uuid.UUID, error) {
		var t, u uuid.UUID
		return t, row.Scan(&t, &u)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, space := range spaces {
		k, err := s.settleYouPaysOf(ctx, space)
		n += k
		errs = append(errs, err)
	}
	return n, errors.Join(errs...)
}

// settleYouPaysOf settles the money space's paid targets due.
func (s *Server) settleYouPaysOf(ctx context.Context, space uuid.UUID) (int, error) {
	var list []youPaysRow
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+youPaysRowCols+`, y.tries FROM you_pays y JOIN payments p ON p.id = y.payment_id
			WHERE y.tenant_id = $1 AND y.state = 'paid' AND y.settled_at IS NULL AND y.next_at <= now() ORDER BY y.created_at LIMIT 20`, space)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (youPaysRow, error) {
			var y youPaysRow
			var tries int
			err := row.Scan(&y.payment, &y.person, &y.kind, &y.business, &y.reference, &y.chat, &y.group, &y.toWallet, &y.state, &y.settled, &y.payoutRef, &y.amount, &tries)
			y.tries = tries
			return y, err
		})
		return err
	}); err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, y := range list {
		outcome, err := s.settleYouPay(ctx, space, y)
		if err == nil && outcome == "" {
			err = errors.New("not settled yet")
		}
		if err != nil {
			wait := youPaysEvery << min(y.tries, 13)
			if e := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE you_pays SET tries = tries + 1, next_at = now() + $2::interval WHERE payment_id = $1 AND settled_at IS NULL`,
					y.payment, min(wait, 24*time.Hour).String())
				return err
			}); e != nil {
				err = errors.Join(err, e)
			}
			if outcome == "" && y.tries < 3 {
				continue // the line is still to come: not an error yet
			}
			s.warn("you: settling what a wallet paid; tried again later", "payment", y.payment, "err", err)
			errs = append(errs, err)
			continue
		}
		if err := youPaysSettled(ctx, s, space, y.payment, outcome); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

// youPaysSettled marks a target settled, once.
func youPaysSettled(ctx context.Context, s *Server, space, payment uuid.UUID, outcome string) error {
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE you_pays SET settled_at = now(), outcome = $2 WHERE payment_id = $1 AND settled_at IS NULL`, payment, outcome)
		return err
	})
}

// settleYouPay settles one paid target: its outcome, or "" when it cannot
// be yet (the business's line is still to be written).
func (s *Server) settleYouPay(ctx context.Context, space uuid.UUID, y youPaysRow) (string, error) {
	switch {
	case y.kind == "share":
		return s.settleYouShare(ctx, space, y)
	case !y.toWallet:
		// Paid into its collection account: the business's provider tells
		// of it, and its matching counts it exactly (by the account).
		return "by_bank", nil
	case y.payoutRef == nil || y.business == nil:
		return "", nil
	}
	// The business's line, written by the transfers' sweep (with the
	// count, walletTransferIn): write it now if it is not yet.
	ref := moneylog.WalletTransferRef(*y.payoutRef)
	entry, err := s.youPaysEntry(ctx, *y.business, ref)
	if err != nil {
		return "", err
	}
	if entry == nil {
		if _, err := s.walletTransfersInOf(ctx, space); err != nil {
			return "", err
		}
		if done, err := s.youPaysIsSettled(ctx, space, y.payment); err != nil || done {
			return "", err
		}
		if entry, err = s.youPaysEntry(ctx, *y.business, ref); err != nil || entry == nil {
			return "", err
		}
	}
	return s.youPaysCount(ctx, *y.business, y, *entry)
}

// youPaysEntry is the business's line of money in by its reference.
func (s *Server) youPaysEntry(ctx context.Context, business uuid.UUID, ref string) (*uuid.UUID, error) {
	var id *uuid.UUID
	err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		e := tx.QueryRow(ctx, `SELECT id FROM money_entries WHERE tenant_id = $1 AND channel = $2 AND direction = 'in' AND reference = $3 ORDER BY created_at LIMIT 1`,
			business, runtime.WalletTransferChannel, ref).Scan(&id)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		return e
	})
	return id, err
}

// youPaysIsSettled says whether payment's target was settled meanwhile.
func (s *Server) youPaysIsSettled(ctx context.Context, space, payment uuid.UUID) (bool, error) {
	var done bool
	err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT settled_at IS NOT NULL FROM you_pays WHERE payment_id = $1`, payment).Scan(&done)
	})
	return done, err
}

// youPaysCount counts the business's line (entry) towards the order or
// invoice a wallet paid, in the business's scope, and runs what being
// paid does after it commits.
func (s *Server) youPaysCount(ctx context.Context, business uuid.UUID, y youPaysRow, entry uuid.UUID) (string, error) {
	var after func(context.Context) error
	var outcome string
	err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		var err error
		after, outcome, err = s.youPaysCountTx(ctx, tx, business, y, entry)
		return err
	})
	if err != nil {
		return "", err
	}
	if after != nil {
		if err := after(ctx); err != nil {
			s.warn("you: an order or invoice paid from a wallet, after", "business", business, "err", err)
		}
	}
	return outcome, nil
}

// youPaysCountTx counts entry towards y's order or invoice in tx (the
// business's scope), as matching counts an exact payment: once (the same
// entry again is no more), and matched, so matching neither counts it
// again nor leaves it unmatched. In a savepoint: an order or invoice that
// can no longer take it (paid meanwhile by its pay link, cancelled) leaves
// the line for a person in the business's To match (not_counted), as any
// payment it cannot take.
func (s *Server) youPaysCountTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, y youPaysRow, entry uuid.UUID) (func(context.Context) error, string, error) {
	var amount int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(amount_kobo, 0) FROM money_entries WHERE tenant_id = $1 AND id = $2`, business, entry).Scan(&amount); err != nil {
		return nil, "", err
	}
	if amount <= 0 {
		return nil, "not_counted", nil
	}
	sp, err := tx.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = sp.Rollback(ctx) }()
	by := "system:" + runtime.WalletTransferChannel
	reasons := []string{"paid from the customer's Taskiem wallet"}
	var after func(context.Context) error
	refused := false
	switch y.kind {
	case "order":
		if s.Orders == nil {
			return nil, "not_counted", nil
		}
		c, err := s.Orders.CountPayment(ctx, sp, business, y.reference, storefront.PaymentIn{EntryID: &entry, AmountKobo: amount, How: "exact", By: by, Reasons: reasons})
		switch {
		case errors.Is(err, storefront.ErrDecision), errors.Is(err, storefront.ErrInvalid), errors.Is(err, pgx.ErrNoRows):
			refused = true
		case err != nil:
			return nil, "", err
		default:
			after = func(ctx context.Context) error { return s.Orders.Paid(ctx, business, c) }
		}
	case "invoice":
		if s.Invoices == nil {
			return nil, "not_counted", nil
		}
		k, err := s.Invoices.CountPayment(ctx, sp, business, y.reference, invoicing.PaymentIn{AmountKobo: amount, PaymentID: entry.String(), EntryID: &entry,
			Connection: runtime.WalletTransferChannel, How: "exact", By: by, Reasons: reasons})
		switch {
		case errors.Is(err, invoicing.ErrState), errors.Is(err, invoicing.ErrInvalid), errors.Is(err, invoicing.ErrNotFound):
			refused = true
		case err != nil:
			return nil, "", err
		case k.Became:
			x := k.Invoice
			after = func(ctx context.Context) error { return s.Invoices.Paid(ctx, business, x) }
		}
	default:
		return nil, "", fmt.Errorf("you: %s is not counted by a business", y.kind)
	}
	if refused {
		s.warn("you: an order or invoice did not take what a wallet paid; left for the business to match", "business", business, "kind", y.kind)
		return nil, "not_counted", nil
	}
	// All of it counted: matched. What an invoice did not take (paid
	// meanwhile in part) waits for a person, as matching leaves it.
	var left int64
	if err := sp.QueryRow(ctx, `SELECT COALESCE(taskiem_money_entry_left($1), 0)`, entry).Scan(&left); err != nil {
		return nil, "", err
	}
	if left <= 0 {
		if err := matching.MatchedTx(ctx, sp, business, entry); err != nil {
			return nil, "", err
		}
	}
	if err := sp.Commit(ctx); err != nil {
		return nil, "", err
	}
	return after, "counted", nil
}

// youPaysOnLine counts a transfer's line just written in the business's
// money log (walletTransferIn), when the transfer paid an order or an
// invoice from a wallet on You: in the same transaction, so the line is
// never seen unmatched. payer's payment is found by the transfer's id.
func (s *Server) youPaysOnLine(ctx context.Context, payer uuid.UUID, transfer string) (*youPaysRow, error) {
	var y *youPaysRow
	err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
		var err error
		y, err = scanYouPays(tx.QueryRow(ctx, `SELECT `+youPaysRowCols+` FROM you_pays y JOIN payments p ON p.id = y.payment_id
			WHERE y.tenant_id = $1 AND p.payout_ref = $2 AND y.kind IN ('order', 'invoice') AND y.to_wallet AND y.settled_at IS NULL`, payer, transfer))
		return err
	})
	return y, err
}

// youPaysHold says whether payer's transfers' lines wait a moment: a
// payment of an order or invoice wallet to wallet is on its way and its
// transfer is not known by its id yet (its end is being recorded), so
// its line is written once it can be counted with it.
func (s *Server) youPaysHold(ctx context.Context, tx pgx.Tx, payer uuid.UUID) (bool, error) {
	var hold bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM you_pays y JOIN payments p ON p.id = y.payment_id
		WHERE y.tenant_id = $1 AND y.state = 'live' AND y.to_wallet AND y.kind IN ('order', 'invoice') AND p.payout_ref IS NULL)`, payer).Scan(&hold)
	return hold, err
}

// settleYouShare marks a share card paid from a wallet (as either side's
// Mark as paid does, by the payer) and says so in the chat, from the
// payer: the friend's copy shows it, and they are pushed as for any
// message. A card gone (deleted, the payer no longer in the group) is not
// marked: the payment stands, with its receipt.
func (s *Server) settleYouShare(ctx context.Context, space uuid.UUID, y youPaysRow) (string, error) {
	msg, perr := uuid.Parse(y.reference)
	if perr != nil {
		return "not_marked", nil //nolint:nilerr // a reference that is no card's: nothing to mark
	}
	marked := false
	err := s.peopleTx(ctx, y.person, func(tx pgx.Tx) error {
		marked = false
		if y.group != nil {
			g, err := groupTx(ctx, tx, y.person, y.group.String(), true)
			if err != nil {
				return err
			}
			m, err := groupMessageTx(ctx, tx, y.person, g.ID, msg.String())
			if err != nil {
				return err
			}
			if m.cardType == nil || *m.cardType != "split" || m.deletedAt != nil {
				return nil
			}
			_, err = tx.Exec(ctx, `UPDATE group_messages SET paid_at = COALESCE(paid_at, now()), paid_by = COALESCE(paid_by, $3::uuid) WHERE group_id = $1 AND id = $2`, g.ID, m.id, y.person)
			marked = err == nil
			return err
		}
		c, err := peopleCopyTx(ctx, tx, y.person, idOf(y.chat).String(), true)
		if err != nil {
			return err
		}
		m, err := ownMessageTx(ctx, tx, y.person, c, msg.String())
		if err != nil {
			return err
		}
		if m.cardType == nil || *m.cardType != "split" || m.Deleted {
			return nil
		}
		marked = true
		return splitPaidTx(ctx, tx, y.person, c, m, true)
	})
	var se customerSendErr
	if errors.Is(err, errDoorNone) || errors.Is(err, pgx.ErrNoRows) || errors.As(err, &se) {
		// Gone, or no longer the payer's to mark (left the group, held
		// by Taskiem's moderators): the payment stands, with its receipt.
		return "not_marked", nil
	}
	if err != nil {
		return "", err
	}
	if !marked {
		return "not_marked", nil
	}
	// The line in the chat, in the payer's words, once (settled once).
	l := s.chooseLang(ctx, space, webAddr(y.person), "").Tag
	line := tr(l, "you.pays.share_line", "amount", invoicing.Naira(y.amount))
	d := peopleDraft{kind: "text", body: line, replyTo: &msg, clientID: "pays-" + y.payment.String()}
	if y.group != nil {
		_, _, err = s.groupSend(ctx, y.person, y.group.String(), d, nil)
	} else {
		_, _, err = s.peopleSend(ctx, y.person, idOf(y.chat).String(), d)
	}
	if err != nil {
		// Marked all the same: the line is what could not go (a limit, a
		// block since).
		s.warn("you: the line for a share paid from a wallet", "payment", y.payment, "err", err)
	}
	return "marked", nil
}

// youPaysChatWords read "pay my share", "pay my share to @tolu" and "pay
// order 1234" in the person's Taskiem chat on You (lang.MatchYouPay, in
// any of the word lists' languages): the share card or order meant is
// found, and its payment is prepared as a card to check and pay.
func (s *Server) youPaysChatWords(ctx context.Context, c *chat, text string) (bool, error) {
	ask, arg, ok := lang.MatchYouPay(text, c.lang.Match())
	if !ok || c.p == nil || c.p.UserID == uuid.Nil {
		return false, nil
	}
	if !s.youWalletReady(ctx, c.p.UserID) {
		return true, c.say(ctx, s, c.t("you.chat.no_wallet"))
	}
	var req youPaysReq
	var err error
	if ask == lang.YouPayShare {
		req, err = s.youShareFor(ctx, c.p.UserID, arg)
	} else {
		req, err = s.youOrderFor(ctx, c.p.UserID, arg)
	}
	if err != nil {
		var pr payRefused
		if errors.As(err, &pr) {
			return true, c.say(ctx, s, pr.msg)
		}
		return true, err
	}
	p := *c.p
	p.Roles = []string{"owner"}
	x, err := s.youPaysPrepare(ctx, &p, req, 0, "chat", "taskiem")
	var pr payRefused
	if errors.As(err, &pr) {
		return true, c.say(ctx, s, c.t("wa.pay.not", "reason", pr.msg))
	}
	if err != nil {
		return true, err
	}
	if err := s.tenantTx(ctx, c.tenant.ID, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "payment.prepare", x.ID.String(), map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "pays": req.kind()})
	}); err != nil {
		return true, err
	}
	if c.cards() {
		if ok, err := s.sayPayReady(ctx, c, x); ok || err != nil {
			return true, err
		}
	}
	return true, c.say(ctx, s, s.payPreparedWords(c, x))
}

// kind is what req pays, in a word.
func (q youPaysReq) kind() string {
	switch {
	case q.Order != nil:
		return "order"
	case q.Invoice != nil:
		return "invoice"
	}
	return "share"
}

// youShareFor finds the share card "pay my share" means: the newest one
// sent to the person, not paid, from the one named (their name as the
// person sees them, or a word of it; an @ before it is let go), in a
// people chat or a group.
func (s *Server) youShareFor(ctx context.Context, person uuid.UUID, who string) (youPaysReq, error) {
	who = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(who), "@")))
	type found struct {
		chat, group *uuid.UUID
		message     uuid.UUID
		from        uuid.UUID
		name        string
		at          time.Time
	}
	var list []found
	err := s.peopleTx(ctx, person, func(tx pgx.Tx) error {
		list = nil
		rows, err := tx.Query(ctx, `SELECT m.chat_id, m.id, m.created_at, c.peer_id FROM people_messages m
			JOIN people_chats c ON c.id = m.chat_id AND c.person_id = m.person_id
			WHERE m.person_id = $1 AND m.card_type = 'split' AND NOT m.mine AND m.paid_at IS NULL AND m.deleted_at IS NULL
			  AND c.request_at IS NULL AND c.peer_id IS NOT NULL AND m.created_at > now() - interval '60 days'
			ORDER BY m.created_at DESC LIMIT 30`, person)
		if err != nil {
			return err
		}
		chats, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (found, error) {
			var f found
			var chat uuid.UUID
			err := row.Scan(&chat, &f.message, &f.at, &f.from)
			f.chat = &chat
			return f, err
		})
		if err != nil {
			return err
		}
		list = append(list, chats...)
		rows, err = tx.Query(ctx, `SELECT x.group_id, x.id, x.created_at, x.sender_id FROM group_messages x
			JOIN group_members gm ON gm.group_id = x.group_id AND gm.person_id = $1 AND gm.left_at IS NULL
			WHERE x.card_type = 'split' AND x.sender_id IS NOT NULL AND x.sender_id <> $1 AND x.paid_at IS NULL AND x.deleted_at IS NULL
			  AND x.created_at > now() - interval '60 days'
			ORDER BY x.created_at DESC LIMIT 30`, person)
		if err != nil {
			return err
		}
		groups, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (found, error) {
			var f found
			var group uuid.UUID
			err := row.Scan(&group, &f.message, &f.at, &f.from)
			f.group = &group
			return f, err
		})
		if err != nil {
			return err
		}
		list = append(list, groups...)
		ids := make([]uuid.UUID, 0, len(list))
		for _, f := range list {
			ids = append(ids, f.from)
		}
		names, err := peopleNamesTx(ctx, tx, ids)
		for i := range list {
			list[i].name = names.name[list[i].from]
		}
		return err
	})
	if err != nil {
		return youPaysReq{}, err
	}
	slices.SortStableFunc(list, func(a, b found) int { return b.at.Compare(a.at) })
	for _, f := range list {
		if who != "" && !nameHas(f.name, who) {
			continue
		}
		return youPaysReq{Share: &youPaysShare{ChatID: f.chat, GroupID: f.group, MessageID: f.message}}, nil
	}
	if who != "" {
		return youPaysReq{}, refusePay(http.StatusNotFound, "not_found", "No share card from "+who+" is waiting for you to pay.")
	}
	return youPaysReq{}, refusePay(http.StatusNotFound, "not_found", "No share card is waiting for you to pay.")
}

// nameHas says whether a person's name has who: all of it, or one of its
// words.
func nameHas(name, who string) bool {
	name = strings.ToLower(name)
	if name == who || strings.Contains(name, who) && len(who) >= 3 {
		return true
	}
	return slices.Contains(strings.Fields(name), who)
}

// youOrderFor finds the order "pay order 1234" means: the person's own
// order whose reference is it, or ends with it, that has something due.
func (s *Server) youOrderFor(ctx context.Context, person uuid.UUID, ref string) (youPaysReq, error) {
	ref = strings.ToUpper(strings.Trim(strings.TrimSpace(ref), "#."))
	if ref == "" {
		return youPaysReq{}, refusePay(http.StatusBadRequest, "not_found", "Say which order: its number, like \"pay order 7KQ2\".")
	}
	var list []personOrder
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		list, err = s.personOrdersTx(ctx, tx, person, nil, nil, nil, nil, 100)
		return err
	})
	if err != nil {
		return youPaysReq{}, err
	}
	var pick *personOrder
	for i, o := range list {
		r := strings.ToUpper(o.Reference)
		if o.Earlier || r != ref && !strings.HasSuffix(r, ref) {
			continue
		}
		if pick == nil || o.Pay && !pick.Pay {
			pick = &list[i]
		}
	}
	if pick == nil {
		return youPaysReq{}, refusePay(http.StatusNotFound, "not_found", "None of your orders is "+ref+".")
	}
	return youPaysReq{Order: &youPaysOrder{BusinessID: pick.BusinessID, Reference: pick.Reference}}, nil
}

// idOf is *id, or uuid.Nil.
func idOf(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return *id
}

// markSharesPayable sets pay_from_wallet on the share cards of n messages
// (card(i): the card of the i-th, and whether the reader sent it) that
// the reader's wallet can pay; their wallet is read once, only when there
// is one.
func (s *Server) markSharesPayable(ctx context.Context, person uuid.UUID, n int, card func(i int) (*peopleCard, bool)) {
	ready := -1
	for i := range n {
		c, mine := card(i)
		if !shareWalletPayable(c, mine, person) {
			continue
		}
		if ready < 0 {
			ready = 0
			if s.youWalletReady(ctx, person) {
				ready = 1
			}
		}
		c.PayFromWallet = ready == 1
	}
}

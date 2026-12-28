package api

// Orders to other businesses in the Taskiem chat, drawn as a slip
// (docs/spec/business-links.md §16.13, "In the Taskiem chat"): one just
// written, with its answers, until it is sent; one a seller accepted, to
// pay; and which of several businesses was meant. A message keeps only
// which orders it is about (migration 01900): the slip is read as they
// stand each time, so one order says the same in every place it shows.
//
// An answer given on the slip (POST /v1/taskiem-chat, on) is no message of
// the person's: the slip turns to what became of it, and only what it does
// not show is said.

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
)

// What a slip asks.
const (
	purchaseConfirm = "confirm" // orders just written: send them?
	purchasePay     = "pay"     // an order accepted: pay for it
	purchaseWhich   = "which"   // which of several businesses?
)

// TaskiemPurchase is the slip a message is drawn as.
type TaskiemPurchase struct {
	Kind string `json:"kind"`
	// Answer sends the orders while they wait for it, sent as reply with on
	// the message's id: as it is, or with how they are paid after a colon
	// (now, later, or one for each order, in their order: "now,later").
	Answer string                 `json:"answer,omitempty"`
	Orders []TaskiemPurchaseOrder `json:"orders,omitempty"`
	// Shops are the businesses to pick from (which), pressed by their ids
	// while the question waits.
	Shops []TaskiemPurchaseShop `json:"shops,omitempty"`
}

// TaskiemPurchaseShop is one of several businesses of a name.
type TaskiemPurchaseShop struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	Area string `json:"area,omitempty"`
}

// TaskiemPurchaseOrder is an order on a slip.
type TaskiemPurchaseOrder struct {
	// Order is the order as GET /v1/stock/purchases/{id} gives it.
	Order stock.Purchase `json:"order"`
	// State: drafted (its answer waited for, or not sent), sent, to_pay,
	// paid, declined or cancelled.
	State string `json:"state"`
	// Link is the business on Taskiem it is to; Connected, with it, and
	// Category and Area what one not connected is known by.
	Link      *uuid.UUID `json:"business_link,omitempty"`
	Connected bool       `json:"connected"`
	Category  string     `json:"category,omitempty"`
	Area      string     `json:"area,omitempty"`
	// DeliverTo is where it is delivered, when the business said where.
	DeliverTo string `json:"deliver_to,omitempty"`
	// OrderedBy is who else wrote it; Reorder: a ready-made tool did.
	OrderedBy string `json:"ordered_by,omitempty"`
	Reorder   bool   `json:"reorder,omitempty"`
	// MayPay: the person may pay for it; else Asked are those who can.
	MayPay bool     `json:"may_pay"`
	Asked  []string `json:"asked,omitempty"`
}

type purchaseSentKey struct{}

// purchaseSent marks a send that is a slip about orders: the Taskiem chat
// keeps which.
func purchaseSent(ctx context.Context, kind string, ids ...uuid.UUID) context.Context {
	return context.WithValue(ctx, purchaseSentKey{}, historyAbout{PurchaseKind: kind, PurchaseIDs: ids})
}

// sentAbout is what a message being sent is about, as its sender marked it.
func sentAbout(ctx context.Context) historyAbout {
	if a, ok := ctx.Value(purchaseSentKey{}).(historyAbout); ok {
		return a
	}
	a, _ := ctx.Value(approvalSentKey{}).(historyAbout)
	return a
}

// attachPurchaseSlips draws the messages about orders as slips of the
// orders as they stand now. The live buttons are on the messages already:
// one with a Yes still waits for its answer.
func (s *Server) attachPurchaseSlips(ctx context.Context, tx pgx.Tx, p *Principal, msgs []TaskiemMessage) error {
	read := map[uuid.UUID]*TaskiemPurchaseOrder{}
	var asked []string
	askedRead := false
	for i := range msgs {
		m := &msgs[i]
		if m.purchaseKind == nil {
			continue
		}
		slip := TaskiemPurchase{Kind: *m.purchaseKind}
		if slip.Kind == purchaseWhich {
			for _, b := range m.Buttons {
				if b.ID != "" && !strings.HasPrefix(b.ID, shopPickPrefix) {
					continue // Cancel
				}
				name, area, _ := strings.Cut(b.Title, shopTitleSep)
				if b.ID == "" && area == "" {
					continue
				}
				slip.Shops = append(slip.Shops, TaskiemPurchaseShop{ID: b.ID, Name: name, Area: area})
			}
			if len(slip.Shops) > 0 {
				m.Purchase = &slip
			}
			continue
		}
		for _, id := range m.purchaseIDs {
			o, ok := read[id]
			if !ok {
				var err error
				if o, err = s.slipOrderTx(ctx, tx, p, id); err != nil {
					return err
				}
				if o != nil && !o.MayPay {
					if !askedRead {
						st, err := billPaySettingsTx(ctx, tx)
						if err != nil {
							return err
						}
						if asked, err = billApproverNamesTx(ctx, tx, p.TenantID, st); err != nil {
							return err
						}
						askedRead = true
					}
					o.Asked = asked
				}
				read[id] = o
			}
			if o != nil {
				slip.Orders = append(slip.Orders, *o)
			}
		}
		if len(slip.Orders) == 0 {
			continue // erased, or not to be read: the words stand
		}
		if slip.Kind == purchaseConfirm {
			for _, b := range m.Buttons {
				if tok, ok := strings.CutPrefix(b.ID, yesPrefix); ok {
					ask, _, _ := strings.Cut(tok, ":")
					slip.Answer = yesPrefix + ask
					break
				}
			}
		}
		m.Purchase = &slip
	}
	return nil
}

// slipOrderTx reads an order for its slip; nil when it is no more.
func (s *Server) slipOrderTx(ctx context.Context, tx pgx.Tx, p *Principal, id uuid.UUID) (*TaskiemPurchaseOrder, error) {
	x, err := stock.PurchaseTx(ctx, tx, p.TenantID, id, false)
	if errors.Is(err, stock.ErrNoPurchase) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := stock.WaysTx(ctx, tx, p.TenantID, &x); err != nil {
		return nil, err
	}
	o := TaskiemPurchaseOrder{Order: x, State: purchaseState(x), MayPay: p.Can(PermInvoiceManage)}
	if o.Link, err = purchaseLinkTx(ctx, tx, p.TenantID, id); err != nil {
		return nil, err
	}
	if o.Link != nil {
		switch f, err := links.AboutTx(ctx, tx, p.TenantID, *o.Link); {
		case errors.Is(err, links.ErrNotFound):
		case err != nil:
			return nil, err
		default:
			o.Connected, o.Category, o.Area = f.Connected, f.Category, f.Area
		}
		if x.Fulfilment == nil || *x.Fulfilment != "pickup" {
			d, _, err := links.PurchaseDeliverToTx(ctx, tx, s.Vault, p.TenantID, id)
			if err != nil {
				return nil, err
			}
			o.DeliverTo = d.Address
		}
	}
	if by, err := uuid.Parse(x.DraftedBy); err == nil {
		if by != p.UserID {
			var name string
			if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, by).Scan(&name); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			o.OrderedBy = firstWord(name)
		}
	} else {
		o.Reorder = strings.HasPrefix(x.DraftedBy, "workflow:")
	}
	return &o, nil
}

// purchaseState is where an order stands, as its slip says it.
func purchaseState(x stock.Purchase) string {
	seller := deref(x.SellerStatus)
	switch {
	case seller == "declined":
		return "declined"
	case x.Status == stock.Cancelled:
		return "cancelled"
	case x.Status == stock.Drafted:
		return "drafted"
	case x.Pay != nil && x.Pay.PaidAt != nil:
		return "paid"
	case x.Pay != nil && seller == links.OrderToPay:
		return "to_pay"
	}
	return "sent"
}

// slipAgain is the message a slip was answered on, as it stands now.
func (s *Server) slipAgain(ctx context.Context, p *Principal, id uuid.UUID) ([]TaskiemMessage, error) {
	var out []TaskiemMessage
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+taskiemCols+` FROM chat_history
			WHERE tenant_id = $1 AND user_id = $2 AND expires_at > now() AND id = $3`, p.TenantID, p.UserID, id)
		if err != nil {
			return err
		}
		out, err = s.taskiemRowsTx(ctx, tx, p, rows)
		return err
	})
	return out, err
}

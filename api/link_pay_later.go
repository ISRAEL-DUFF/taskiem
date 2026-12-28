package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Pay later is something a seller gives a linked business
// (docs/spec/business-links.md, §16.11, the third step; engine/links,
// paylater.go): who has it, up to how much, and the one switch that accepts
// every business's orders.

// linkTradeOut is how the business trades with a linked business's orders,
// and what that business owes it now.
type linkTradeOut struct {
	links.Trade
	NeedsLimit bool   `json:"needs_limit"`
	OwedKobo   int64  `json:"owed_kobo"`
	LeftKobo   *int64 `json:"left_kobo"`
}

func linkTradeTx(ctx context.Context, tx pgx.Tx, seller, id uuid.UUID) (linkTradeOut, error) {
	var out linkTradeOut
	l, err := links.GetTx(ctx, tx, id)
	if err != nil {
		return out, err
	}
	if out.Trade, err = links.TradeTx(ctx, tx, seller, id); err != nil {
		return out, err
	}
	out.NeedsLimit = out.Trade.NeedsLimit()
	if out.OwedKobo, err = links.OpenBalanceTx(ctx, tx, seller, l.Business, id); err != nil {
		return out, err
	}
	if out.PayLater && out.CreditLimitKobo != nil {
		left := max(*out.CreditLimitKobo-out.OwedKobo, 0)
		out.LeftKobo = &left
	}
	return out, nil
}

// putLinkTrade is PUT /v1/links/{id}/trade: how the business trades with
// this linked business's orders: when it raises their invoice (accepted or
// delivered), and whether it lets them pay later, up to a limit or with
// none. A PUT changes only what it names. Setting terms or a limit lets them
// pay later, as it did before there was a choice.
func (s *Server) putLinkTrade(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		InvoiceAt  *string `json:"invoice_at"`
		AutoAccept *bool   `json:"auto_accept"`
		PayLater   *bool   `json:"pay_later"`
		NoLimit    *bool   `json:"no_limit"`
		// Terms and the limit (L5): a number sets them, null clears them,
		// absent leaves them.
		TermsDays       json.RawMessage `json:"terms_days"`
		CreditLimitKobo json.RawMessage `json:"credit_limit_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var was, t links.Trade
	var out linkTradeOut
	var link links.Link
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if link, err = links.GetTx(r.Context(), tx, id); err != nil {
			return err
		}
		if was, err = links.TradeTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		t = was
		if in.InvoiceAt != nil {
			t.InvoiceAt = *in.InvoiceAt
		}
		if in.AutoAccept != nil {
			t.AutoAccept = *in.AutoAccept
		}
		if len(in.TermsDays) > 0 {
			t.TermsDays = nil
			if string(in.TermsDays) != "null" {
				if err := json.Unmarshal(in.TermsDays, &t.TermsDays); err != nil {
					return fmt.Errorf("%w: terms_days is a number of days", links.ErrInvalid)
				}
			}
		}
		if len(in.CreditLimitKobo) > 0 {
			t.CreditLimitKobo = nil
			if string(in.CreditLimitKobo) != "null" {
				if err := json.Unmarshal(in.CreditLimitKobo, &t.CreditLimitKobo); err != nil {
					return fmt.Errorf("%w: credit_limit_kobo is an amount in kobo", links.ErrInvalid)
				}
				if in.NoLimit == nil {
					t.NoLimit = false
				}
			}
		}
		if in.NoLimit != nil {
			if t.NoLimit = *in.NoLimit; t.NoLimit && len(in.CreditLimitKobo) == 0 {
				t.CreditLimitKobo = nil
			}
		}
		switch {
		case in.PayLater != nil:
			t.PayLater = *in.PayLater
		case t.TermsDays != nil && len(in.TermsDays) > 0, t.CreditLimitKobo != nil && len(in.CreditLimitKobo) > 0, in.NoLimit != nil && t.NoLimit:
			t.PayLater = true
		}
		if in.PayLater != nil && t.NeedsLimit() {
			return fmt.Errorf("%w: choose a limit, or no limit", links.ErrInvalid)
		}
		if err := links.SetTradeTx(r.Context(), tx, p.TenantID, id, t, p.Actor()); err != nil {
			return err
		}
		if err := auditTx(r, tx, "link.trade_settings", id.String(), map[string]any{"invoice_at": t.InvoiceAt, "auto_accept": t.AutoAccept, "pay_later": t.PayLater,
			"no_limit": t.NoLimit, "terms_days": t.TermsDays, "credit_limit_kobo": t.CreditLimitKobo}); err != nil {
			return err
		}
		out, err = linkTradeTx(r.Context(), tx, p.TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	// The buyer sees its terms and limit (with its prices).
	s.mirrorPrices(r.Context(), p.TenantID, []uuid.UUID{id})
	s.payLaterSaid(r.Context(), p.TenantID, link, was, t)
	writeJSON(w, http.StatusOK, out)
}

// payLaterSaid writes a small line into both sides' conversation when a
// business is let pay later, on other terms, or no longer.
func (s *Server) payLaterSaid(ctx context.Context, seller uuid.UUID, link links.Link, was, now links.Trade) {
	terms := func(t links.Trade) string {
		var parts []string
		switch {
		case t.CreditLimitKobo != nil:
			parts = append(parts, "up to "+storefront.FormatNaira(*t.CreditLimitKobo))
		case t.NoLimit:
			parts = append(parts, "no limit")
		}
		if t.TermsDays != nil {
			switch *t.TermsDays {
			case 0:
				parts = append(parts, "to pay the same day")
			case 1:
				parts = append(parts, "1 day to pay")
			default:
				parts = append(parts, strconv.Itoa(*t.TermsDays)+" days to pay")
			}
		}
		if len(parts) == 0 {
			return ""
		}
		return ": " + strings.Join(parts, ", ")
	}
	if was.PayLater == now.PayLater && (!now.PayLater || terms(was) == terms(now)) {
		return
	}
	var name string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, seller).Scan(&name)
	}); err != nil {
		s.warn("links: who lets a business pay later", "tenant", seller, "err", err)
		return
	}
	mine, theirs := "You let "+link.Name+" pay later"+terms(now), name+" lets you pay later"+terms(now)
	if !now.PayLater {
		mine, theirs = link.Name+" no longer pays later. They pay as soon as you accept", name+" no longer lets you pay later. You pay as soon as they accept"
	}
	for tenant, line := range map[uuid.UUID]string{seller: mine, link.Business: theirs} {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := links.DiaryTx(ctx, tx, tenant, link.ID, line, links.Sender{})
			return err
		}); err != nil {
			s.warn("links: the line of who may pay later", "tenant", tenant, "err", err)
		}
	}
}

// listPayLater is GET /v1/pay-later: the linked businesses that may pay
// later, with each one's limit, days to pay and what it owes, and those that
// pay as soon as they are accepted, to let another.
func (s *Server) listPayLater(w http.ResponseWriter, r *http.Request) {
	later, now := []links.Payer{}, []links.PaysNow{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		later, now, err = links.PayersTx(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"later": later, "now": now})
}

// --- one switch for every order ---

// oneSwitchKey is the alert's, for Later.
const oneSwitchKey = "one_switch"

// someOf names the first of a list, and how many more: "Rivers Foods and 2
// more".
func someOf(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	}
	return names[0] + " and " + strconv.Itoa(len(names)-1) + " more"
}

func possessive(names []string) string { return someOf(names) + "'s" }

// oneSwitchLine is what a seller who accepts a business's orders by
// themselves is told before one switch does it for every business.
func oneSwitchLine(x links.OwnSwitch) string {
	day := x.Until.In(storefront.Lagos).Format("2 January")
	line := "You accept " + possessive(x.Names) + " orders by themselves today. From " + day + ", one switch in Orders settings does it for every business."
	if !x.MainOn {
		line += " Turn it on to keep it that way."
	}
	if len(x.NeedLimit) > 0 {
		also := ""
		if !x.MainOn {
			also = " too"
		}
		line += " Set a limit for " + someOf(x.NeedLimit) + also + ", or choose No limit, or their orders wait for you."
	}
	return line
}

// oneSwitchAlerts is the note in the Taskiem chat of those who run the
// orders, while a business's own switch still works and there is something
// left to do.
func (s *Server) oneSwitchAlerts(ctx context.Context, p *Principal) ([]chatAlert, error) {
	if !p.Can(PermStorefrontManage) {
		return nil, nil
	}
	var x *links.OwnSwitch
	err := db0(ctx, s, p.TenantID, func(tx pgx.Tx) error {
		var err error
		x, err = links.OwnSwitchTx(ctx, tx, p.TenantID)
		return err
	})
	if err != nil || x == nil || x.Done() {
		return nil, err
	}
	return []chatAlert{{Key: oneSwitchKey, Kind: oneSwitchKey, At: x.Until.Add(-ownSwitchFor), Title: "One switch for every order", Line: oneSwitchLine(*x)}}, nil
}

// ownSwitchFor is how long a business's own switch worked on from when its
// seller was told (migration 01880).
const ownSwitchFor = 7 * 24 * time.Hour

// tellOneSwitch is the worker's: the seller is told of the one switch, once.
func (s *Server) tellOneSwitch(ctx context.Context, seller uuid.UUID) error {
	var x *links.OwnSwitch
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		if x, err = links.OwnSwitchTx(ctx, tx, seller); err != nil {
			return err
		}
		return links.Undue(ctx, tx, seller, "switch", seller)
	}); err != nil || x == nil || x.Done() {
		return err
	}
	s.tellHolders(ctx, seller, []string{PermStorefrontManage}, "orders:one_switch", "/orders/settings", func(l lang.Tag) (string, string) {
		args := []string{"who", whatsapp.SafeText(someOf(x.Names)), "day", x.Until.In(storefront.Lagos).Format("2 Jan")}
		body := tr(l, "order.link.one_switch", args...)
		if len(x.NeedLimit) > 0 {
			body += " " + tr(l, "order.link.one_switch_limit", "who", whatsapp.SafeText(someOf(x.NeedLimit)))
		}
		return tr(l, "order.link.one_switch_title"), body
	})
	return nil
}

// --- what did not come of an order paid later ---

// missingLaterTx takes what was billed and did not come off the invoice of
// an order that was not paid before it went, in the seller's scope: first
// off what is still owed; what was paid of it already goes back to the
// buyer's wallet. It answers the invoice, and whether that made it paid.
func (s *Server) missingLaterTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o links.Order, actor string) (x invoicing.Invoice, became bool, err error) {
	if o.InvoiceID == nil || o.Delivery != nil || o.Status != links.OrderDelivered || s.Invoices == nil {
		return x, false, nil // billed later, for what came
	}
	owed, err := links.MissingLeftTx(ctx, tx, o)
	if err != nil || owed <= 0 {
		return x, false, err
	}
	if x, err = s.Invoices.Get(ctx, tx, seller, o.InvoiceID.String()); err != nil || x.Status == "void" || x.Status == "draft" {
		return x, false, err
	}
	if off := min(owed, x.TotalKobo-x.PaidKobo); off > 0 {
		if x, became, err = lessMissingTx(ctx, tx, s.Invoices, seller, x.ID, o.ID, off, actor); err != nil {
			return x, false, err
		}
		if err := links.MissingOffTx(ctx, tx, o.ID, off); err != nil {
			return x, false, err
		}
		owed -= off
	}
	return x, became, links.GiveBackTx(ctx, tx, seller, o, owed)
}

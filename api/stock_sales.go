package api

import (
	"context"
	"errors"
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
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Sales (docs/spec/stock.md §5, K2): the web's and the API's door to
// recording a sale and reading a day's, the evening total sent in chat,
// and the sales in the morning's money summary. Chat's door is
// whatsapp_stock.go.

// saleItem is a line of a sale asked for: an item by its row id, how
// many, and its price (the catalogue's when nil).
type saleItem struct {
	ItemID    string `json:"item_id"`
	Quantity  int64  `json:"quantity"`
	PriceKobo *int64 `json:"price_kobo"`
}

// errNoPrice: an item with no price, in a sale with no amount.
var errNoPrice = errors.New("stock: an item has no price")

// saleLines prices a sale's lines from the catalogue's items: names and
// units from the table, prices as given or the item's. With no amount,
// every line needs a price.
func saleLines(items []stock.Item, asked []saleItem, amount *int64) ([]stock.SaleLine, error) {
	byID := make(map[string]stock.Item, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}
	lines := make([]stock.SaleLine, 0, len(asked))
	for _, a := range asked {
		it, ok := byID[a.ItemID]
		if !ok {
			return nil, errNoItem
		}
		// A material is counted, not sold (what a business buys §4.5), as
		// chat's sold and stock@1 refuse it.
		if it.Material {
			return nil, fmt.Errorf("%w: %s is only counted, not sold: count it out with an adjustment", errBadRequest, it.Name)
		}
		price := int64(0)
		switch {
		case a.PriceKobo != nil:
			price = *a.PriceKobo
		case it.PriceKobo != nil:
			price = *it.PriceKobo
		case amount == nil:
			return nil, fmt.Errorf("%w: %s", errNoPrice, it.Name)
		}
		lines = append(lines, stock.SaleLine{ItemID: it.ID, Item: it.Name, Quantity: a.Quantity, Unit: it.SaleUnit(), PriceKobo: price, CostKobo: it.CostKobo})
	}
	return lines, nil
}

// recordSale is POST /v1/stock/sales, with an Idempotency-Key: items, the
// amount (their prices when absent), and how it was paid; entry_id gives a
// terminal's sale its items.
func (s *Server) recordSale(w http.ResponseWriter, r *http.Request) {
	if !s.Stock.Ready() {
		writeErr(w, http.StatusServiceUnavailable, "stock is not available on this platform")
		return
	}
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Lines      []saleItem `json:"lines"`
		AmountKobo *int64     `json:"amount_kobo"`
		PaidHow    string     `json:"paid_how"`
		Note       string     `json:"note"`
		EntryID    *uuid.UUID `json:"entry_id"`
		// Via is where the sale is made: "counter" from the Sell screen,
		// else it is the web's.
		Via string `json:"via"`
		// TenderedKobo is what the buyer gave, for cash.
		TenderedKobo *int64 `json:"tendered_kobo"`
		// Customer is who owes for a sale on credit.
		Customer *saleCustomer `json:"customer"`
		// ExpectKobo is the total the seller's screen showed: a sale that
		// comes to another amount (a price changed since the screen read
		// the list) is refused, 409 prices_changed, and nothing recorded.
		ExpectKobo *int64 `json:"expect_kobo"`
		// Offline: the phone made the sale with no connection, at SoldAt,
		// and sends it now (the counter §8). It stands at the prices the
		// phone showed: a line's price that is no longer the listed one is
		// taken without sale.price, audited, and told to the owner in the
		// morning. Not for credit, an amount of its own, or a terminal's
		// sale given its items.
		Offline bool       `json:"offline"`
		SoldAt  *time.Time `json:"sold_at"`
		// InChat: the Sell sheet was opened from the Taskiem chat; the
		// sale stays there as its card (stock_sale_card.go).
		InChat bool `json:"in_chat"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	switch in.Via {
	case "":
		in.Via = stock.ViaWeb
		if in.InChat {
			in.Via = stock.ViaChat // the Taskiem chat's Sell sheet
		}
	case stock.ViaCounter, stock.ViaWeb:
	default:
		s.fail(w, r, fmt.Errorf("%w: via is counter or web", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	// Sent before (the answer was lost, or a phone's queue sent it twice):
	// answered with the sale as it was recorded, before today's items,
	// prices or clock are asked. A price changed or an item removed since
	// must not refuse a sale that is already made.
	if was, ok, err := s.Stock.SaleByKey(r.Context(), p.TenantID, "api-"+key); err != nil {
		s.stockFail(w, r, err)
		return
	} else if ok {
		asked := make([]stock.SaleLine, 0, len(in.Lines))
		for _, l := range in.Lines {
			asked = append(asked, stock.SaleLine{ItemID: l.ItemID, Quantity: l.Quantity})
		}
		if !sameSale(was, asked, in.PaidHow) {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "That was sent before as another sale. Send this one with a new Idempotency-Key.", "code": "key_used",
				"sale": was})
			return
		}
		// The first try's audit may not have been written: again, from the
		// sale as it stands.
		if err := s.tx(r, func(tx pgx.Tx) error {
			detail := map[string]any{"sale_id": was.ID, "amount_kobo": was.AmountKobo, "paid_how": was.PaidHow, "via": was.Via}
			var changes []priceChange
			for _, l := range was.Lines {
				if l.ListedKobo != nil {
					changes = append(changes, priceChange{Item: l.Item, ListedKobo: *l.ListedKobo, SoldKobo: l.PriceKobo})
				}
			}
			if len(changes) > 0 {
				detail["price_changes"] = changes
			}
			if was.Offline {
				detail["offline"] = true
			}
			return auditTx(r, tx, "stock.sale", was.Reference, detail)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"sale": was, "left": s.saleLeft(r.Context(), p.TenantID, was.Lines)})
		return
	}
	var soldAt time.Time
	if in.Offline {
		switch {
		case in.Via != stock.ViaCounter:
			err = fmt.Errorf("%w: only a sale made at the counter is sent as made offline", errBadRequest)
		case in.PaidHow == stock.Credit || in.Customer != nil:
			err = fmt.Errorf("%w: a sale on credit needs a connection", errBadRequest)
		case in.AmountKobo != nil || in.EntryID != nil:
			err = fmt.Errorf("%w: a sale made offline is its lines at their prices, with no amount of its own", errBadRequest)
		case in.SoldAt == nil || in.SoldAt.After(time.Now().Add(5*time.Minute)) || time.Since(*in.SoldAt) > offlineSaleDays*24*time.Hour:
			err = fmt.Errorf("%w: sold_at is when the sale was made, within the last %d days", errBadRequest, offlineSaleDays)
		}
		for _, l := range in.Lines {
			if err == nil && l.PriceKobo == nil {
				err = fmt.Errorf("%w: a sale made offline gives each line the price the phone showed", errBadRequest)
			}
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		soldAt = *in.SoldAt
	} else if in.SoldAt != nil {
		s.fail(w, r, fmt.Errorf("%w: sold_at is for a sale made offline", errBadRequest))
		return
	}
	_, items, err := s.stockItems(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	lines, err := saleLines(items, in.Lines, in.AmountKobo)
	if errors.Is(err, errNoPrice) {
		s.fail(w, r, fmt.Errorf("%w: %s has no price: give the amount", errBadRequest, strings.TrimPrefix(err.Error(), errNoPrice.Error()+": ")))
		return
	}
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	// A price other than the listed one is for those who may (§5.4). A
	// terminal's sale given its items is for the money that came.
	changes := priceChanges(items, lines, in.AmountKobo)
	if len(changes) > 0 && in.EntryID == nil && !in.Offline && !p.Can(PermSalePrice) {
		s.fail(w, r, fmt.Errorf("%w: only a manager can change a price: sell at the listed price, or ask a manager", errForbidden))
		return
	}
	if in.ExpectKobo != nil && !in.Offline {
		comes := int64(0)
		for _, l := range lines {
			comes += l.PriceKobo * l.Quantity
		}
		if in.AmountKobo != nil {
			comes = *in.AmountKobo
		}
		if comes != *in.ExpectKobo {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "A price changed since this sale was started. Check the total, then take payment again.", "code": "prices_changed",
				"amount_kobo": comes})
			return
		}
	}
	sale := stock.SaleIn{Lines: lines, AmountKobo: in.AmountKobo, PaidHow: in.PaidHow, Note: in.Note,
		Actor: p.Actor(), Key: "api-" + key, Entry: in.EntryID, Via: in.Via, TenderedKobo: in.TenderedKobo, Offline: in.Offline, SoldAt: soldAt}
	if in.PaidHow == stock.Credit {
		if err := s.creditFromAPI(r, p, key, in.Customer, &sale); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	x, err := s.Stock.RecordSale(r.Context(), p.TenantID, sale, s.moneyLog())
	if errors.Is(err, invoicing.ErrNotFound) {
		s.fail(w, r, fmt.Errorf("%w: no such customer", errBadRequest))
		return
	}
	if errors.Is(err, invoicing.ErrInvalid) {
		s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "invoicing: invalid: ")))
		return
	}
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	// The key again is the same sale again. A key sent with other items or
	// another way of paying is not answered with the first sale as if this
	// one were recorded.
	if x.Replayed && !sameSale(x, lines, in.PaidHow) {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "That was sent before as another sale. Send this one with a new Idempotency-Key.", "code": "key_used",
			"sale": x})
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		detail := map[string]any{"sale_id": x.ID, "amount_kobo": x.AmountKobo, "paid_how": x.PaidHow, "via": x.Via}
		// On a retry too: the first try's audit may not have been written.
		if len(changes) > 0 {
			detail["price_changes"] = changes
		}
		if x.Offline {
			detail["offline"] = true
		}
		return auditTx(r, tx, "stock.sale", x.Reference, detail)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	left := s.saleLeft(r.Context(), p.TenantID, x.Lines)
	switch {
	case x.Replayed:
	case in.InChat:
		s.saleCard(r.Context(), p, x, left)
	default:
		s.diaryChange(r.Context(), p, saleWords(x.Lines, x.AmountKobo, x.PaidHow))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"sale": x, "left": left})
}

// offlineSaleDays is how old a sale made offline may be when its phone
// sends it: a phone away for a long weekend, not one found in a drawer.
const offlineSaleDays = 14

// saleCustomer is who owes for a sale on credit: a customer of the book by
// their key (as GET /v1/counter/customers answers), or someone new by
// name, with a phone when there is one.
type saleCustomer struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// priceChange is a price sold that is not the listed one, for the audit
// log: a line's, or (Item "") the sale's amount against its lines.
type priceChange struct {
	Item       string `json:"item,omitempty"`
	ListedKobo int64  `json:"listed_kobo"`
	SoldKobo   int64  `json:"sold_kobo"`
}

// priceChanges finds where a sale leaves the catalogue's prices: a line
// sold at another price than its item's (the listed price is then kept on
// the line), and an amount that is not its lines' total. An item with no
// listed price has none to leave.
func priceChanges(items []stock.Item, lines []stock.SaleLine, amount *int64) []priceChange {
	byID := make(map[string]stock.Item, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}
	var out []priceChange
	var total int64
	// open: a line with no price of its own, listed or given, whose money
	// is what the amount leaves over the others.
	open := false
	for i := range lines {
		l := &lines[i]
		it := byID[l.ItemID]
		total += l.PriceKobo * l.Quantity
		if it.PriceKobo == nil {
			open = open || l.PriceKobo == 0
			continue
		}
		if l.PriceKobo != *it.PriceKobo {
			listed := *it.PriceKobo
			l.ListedKobo = &listed
			out = append(out, priceChange{Item: l.Item, ListedKobo: listed, SoldKobo: l.PriceKobo})
		}
	}
	// The amount is the lines' total. With a line whose money it sets, it
	// is more than the others come to: never a way to sell the priced
	// lines for less.
	if amount != nil && (*amount < total || (*amount != total && !open) || (*amount == total && open)) {
		out = append(out, priceChange{ListedKobo: total, SoldKobo: *amount})
	}
	return out
}

// sameSale says whether a sale recorded under a key is the one asked for
// now: the same items, as many of each, paid the same way.
func sameSale(x stock.CounterSale, lines []stock.SaleLine, paidHow string) bool {
	if x.PaidHow != paidHow {
		return false
	}
	count := func(ls []stock.SaleLine) map[string]int64 {
		m := map[string]int64{}
		for _, l := range ls {
			m[l.ItemID] += l.Quantity
		}
		return m
	}
	was, now := count(x.Lines), count(lines)
	if len(was) != len(now) {
		return false
	}
	for id, n := range was {
		if now[id] != n {
			return false
		}
	}
	return true
}

// mayCredit says whether p may sell on credit: those who manage invoices,
// and those who sell where the owner lets them (stock settings).
func (s *Server) mayCredit(r *http.Request, p *Principal) (bool, error) {
	if p.Can(PermInvoiceManage) {
		return true, nil
	}
	if !p.Can(PermTableEdit) {
		return false, nil
	}
	var set stock.Settings
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		set, err = stock.SettingsTx(r.Context(), tx, p.TenantID)
		return err
	})
	return set.CashierCredit, err
}

// creditFromAPI makes a sale on credit's debt: the customer's notebook
// line, written in the sale's transaction as chat's is.
func (s *Server) creditFromAPI(r *http.Request, p *Principal, key string, c *saleCustomer, sale *stock.SaleIn) error {
	if s.Invoices == nil {
		return fmt.Errorf("%w: selling on credit is not available on this platform", errConflict)
	}
	ok, err := s.mayCredit(r, p)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: only a manager can sell on credit here", errForbidden)
	}
	if c == nil || (c.Key == "" && strings.TrimSpace(c.Name) == "") {
		return fmt.Errorf("%w: a sale on credit names the customer: their key, or a name", errBadRequest)
	}
	phone := ""
	if c.Key == "" && strings.TrimSpace(c.Phone) != "" {
		if phone, err = sender.NormalisePhone(strings.TrimSpace(c.Phone), s.smsCountries()); err != nil {
			return fmt.Errorf("%w: the phone number is a Nigerian mobile number, like 0803 123 4567", errBadRequest)
		}
	}
	tenant, actor := p.TenantID, p.Actor()
	sale.OnCredit = func(ctx context.Context, tx pgx.Tx, lines []stock.SaleLine, amount int64) (uuid.UUID, error) {
		var cust invoicing.BookCustomer
		var err error
		switch {
		case c.Key == "":
			cust, err = s.Invoices.NewBookCustomer(ctx, tx, tenant, c.Name, phone, actor)
		case strings.HasPrefix(c.Key, invoicing.SentRefPrefix):
			cust, err = s.Invoices.AdoptCustomer(ctx, tx, tenant, strings.TrimPrefix(c.Key, invoicing.SentRefPrefix), actor)
		default:
			cust, err = s.Invoices.BookCustomerByKey(ctx, tx, tenant, c.Key)
		}
		if err != nil {
			return uuid.Nil, err
		}
		inv, err := s.Invoices.RecordCredit(ctx, tx, tenant, "sale:api-"+key, cust, creditDraft(lines, amount), actor)
		return inv.ID, err
	}
	return nil
}

// saleWords is a sale's diary line: "Sold 2 Rice 50kg, 1 Garri: ₦160,000
// (cash)".
func saleWords(lines []stock.SaleLine, amount int64, how string) string {
	var parts []string
	for _, l := range lines {
		parts = append(parts, fmt.Sprintf("%d %s", l.Quantity, l.Item))
	}
	words := "Sold " + strings.Join(parts, ", ") + ": " + naira(amount)
	if how != "" {
		words += " (" + strings.ReplaceAll(how, "pos", "POS") + ")"
	}
	return words
}

// lagosDay reads ?day=2026-10-29, today in Lagos when absent.
func lagosDay(v string) (time.Time, error) {
	if v == "" {
		now := time.Now().In(storefront.Lagos)
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos), nil
	}
	return time.ParseInLocation("2006-01-02", v, storefront.Lagos)
}

// getSales is GET /v1/stock/sales?day=: a day's sales added up, with the
// terminal's sales that have no items.
func (s *Server) getSales(w http.ResponseWriter, r *http.Request) {
	day, err := lagosDay(r.URL.Query().Get("day"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "day is a date like 2026-10-29")
		return
	}
	var out struct {
		stock.Day
		// ByVoice: the sales recorded by voice, each its voice command
		// (docs/spec/voice.md §14: *by voice*, and Play).
		ByVoice map[string]uuid.UUID `json:"by_voice"`
	}
	out.ByVoice = map[string]uuid.UUID{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		tenant := principalFrom(r.Context()).TenantID
		if out.Day, err = stock.DayTx(r.Context(), tx, tenant, day); err != nil {
			return err
		}
		ids := make([]uuid.UUID, 0, len(out.Sales))
		for _, x := range out.Sales {
			ids = append(ids, x.ID)
		}
		if len(ids) == 0 {
			return nil
		}
		rows, err := tx.Query(r.Context(), `SELECT made_id, id FROM voice_commands WHERE tenant_id = $1 AND made_kind = 'sale' AND made_id = ANY ($2)`, tenant, ids)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sale, cmd uuid.UUID
			if err := rows.Scan(&sale, &cmd); err != nil {
				return err
			}
			out.ByVoice[sale.String()] = cmd
		}
		return rows.Err()
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// --- in chat: the evening total and the morning's line ---

// salesStale is how long a queued evening total may wait.
const salesStale = 12 * time.Hour

// salesBy says a day's takings by how they were paid, the ways with none
// left out: "cash ₦45,000 · transfer ₦12,000".
func salesBy(l lang.Tag, d stock.Day) string {
	var parts []string
	for _, how := range []string{stock.Cash, stock.Transfer, stock.POS, stock.Credit} {
		if d.ByHow[how] > 0 {
			parts = append(parts, tr(l, "sales.by_"+how)+" "+storefront.FormatNaira(d.ByHow[how]))
		}
	}
	return strings.Join(parts, " · ")
}

// EveningText is the evening total in words: the total, by how paid, what
// sold most, what waits for its money, the terminal's sales with no items,
// and what is low now.
func EveningText(l lang.Tag, d stock.Day, low []stock.Item) string {
	lines := []string{tr(l, "sales.evening.title", "total", storefront.FormatNaira(d.TotalKobo), "count", strconv.Itoa(d.Count))}
	if by := salesBy(l, d); by != "" {
		lines = append(lines, by)
	}
	if len(d.Top) > 0 {
		var top []string
		for _, t := range d.Top[:min(3, len(d.Top))] {
			top = append(top, (stock.Item{Unit: t.Unit}).Quantity(t.Quantity)+" "+whatsapp.SafeText(t.Item))
		}
		lines = append(lines, tr(l, "sales.evening.top", "list", strings.Join(top, ", ")))
	}
	if d.Waiting > 0 {
		lines = append(lines, tr(l, "sales.evening.waiting", "count", strconv.Itoa(d.Waiting)))
	}
	if len(d.Unsold) > 0 {
		var sum int64
		for _, u := range d.Unsold {
			sum += u.AmountKobo
		}
		lines = append(lines, tr(l, "sales.evening.unsold", "count", strconv.Itoa(len(d.Unsold)), "amount", storefront.FormatNaira(sum)))
	}
	if len(low) > 0 {
		var names []string
		for _, it := range low[:min(5, len(low))] {
			names = append(names, whatsapp.SafeText(it.Name)+" ("+it.Quantity(*it.Stock)+")")
		}
		lines = append(lines, tr(l, "sales.evening.low", "list", strings.Join(names, ", ")))
	}
	return strings.Join(lines, "\n")
}

// sendSalesEveningItem sends a queued evening total (stock.OutboxEvening)
// to its person, written from the day's sales now; outside WhatsApp's
// 24-hour window as the alert template. Dropped when the person no longer
// gets the money summary, or it waited too long.
func (s *Server) sendSalesEveningItem(ctx context.Context, it whatsapp.OutboxItem) error {
	if it.Digest == nil || it.User == uuid.Nil {
		return fmt.Errorf("%w: incomplete", whatsapp.ErrNothingToSend)
	}
	var business string
	var d stock.Day
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		var period, sentAt time.Time
		if err := tx.QueryRow(ctx, `SELECT period, sent_at FROM money_digests WHERE id = $1 AND kind = $2`, *it.Digest, stock.EveningKind).Scan(&period, &sentAt); err != nil {
			return err
		}
		if time.Since(sentAt) > salesStale {
			return fmt.Errorf("%w: the evening total waited too long", whatsapp.ErrNothingToSend)
		}
		ok, err := moneydigest.Gets(ctx, tx, it.Tenant, it.User, moneydigest.Daily)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%w: the person no longer gets the money summary", whatsapp.ErrNothingToSend)
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, it.Tenant).Scan(&business); err != nil {
			return err
		}
		d, err = stock.DayTx(ctx, tx, it.Tenant, time.Date(period.Year(), period.Month(), period.Day(), 12, 0, 0, 0, storefront.Lagos))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: the evening total is gone", whatsapp.ErrNothingToSend)
	}
	if err != nil {
		return err
	}
	low, _ := s.lowItems(ctx, it.Tenant)
	ch, addr, err := s.chatAddrOf(ctx, it.Channel, it.Tenant, it.User)
	if err != nil {
		return err
	}
	l := s.chooseLang(ctx, it.Tenant, addr, "").Tag
	text := ch.Prefix(business) + EveningText(l, d, low)
	title := tr(l, "sales.evening.title", "total", storefront.FormatNaira(d.TotalKobo), "count", strconv.Itoa(d.Count))
	link := "-"
	if s.PublicURL != "" {
		link = s.PublicURL + "/storefront/stock"
	}
	alert := whatsapp.TplAlert
	_, err = ch.Send(ctx, addr, whatsapp.Message{Text: text, Template: &alert, Vars: map[string]string{"tenant": business, "title": whatsapp.SafeText(title), "link": link},
		Tenant: it.Tenant})
	if errors.Is(err, telegram.ErrBlocked) {
		return fmt.Errorf("%w: %w", whatsapp.ErrNothingToSend, err)
	}
	return err
}

// salesDailyLine is the sales recorded on a day, for the morning's money
// summary; "" when there were none.
func salesDailyLine(l lang.Tag, d stock.Day) string {
	if d.Count == 0 {
		return ""
	}
	line := tr(l, "money.daily.sales", "total", storefront.FormatNaira(d.TotalKobo), "count", strconv.Itoa(d.Count), "by", salesBy(l, d))
	// Sold with no connection at a price that had changed by the time the
	// phone sent it: the sale stands, and the owner is told.
	if d.OfflinePriced > 0 {
		line += "\n" + tr(l, "money.daily.offline_prices", "count", strconv.Itoa(d.OfflinePriced), "total", storefront.FormatNaira(d.OfflinePricedKobo))
	}
	return line
}

// lowDailyLine is the items at or below their reorder level, each with
// how many to order, for the morning's money summary; "" when none is
// low, or the catalogue cannot be read now.
func (s *Server) lowDailyLine(ctx context.Context, l lang.Tag, tenant uuid.UUID) string {
	if !s.Stock.Ready() {
		return ""
	}
	low, err := s.lowItems(ctx, tenant)
	if err != nil || len(low) == 0 {
		return ""
	}
	names := make([]string, 0, 5)
	for _, it := range low[:min(5, len(low))] {
		names = append(names, tr(l, "money.daily.low_item", "name", whatsapp.SafeText(it.Name), "count", it.Quantity(*it.Stock), "order", it.Quantity(it.Suggest())))
	}
	if len(low) > 5 {
		names = append(names, tr(l, "money.daily.low_more", "count", strconv.Itoa(len(low)-5)))
	}
	return tr(l, "money.daily.low", "list", strings.Join(names, "; "))
}

// lowSeen is a business's low items as read at.
type lowSeen struct {
	at  time.Time
	low []stock.Item
}

// lowFresh is how long a business's low items are reused: the evening
// total and the morning summary go to each person who gets them, read
// once for all of them.
const lowFresh = 5 * time.Minute

// lowItems is a business's items at or below their reorder level, read
// from the catalogue at most once in lowFresh.
func (s *Server) lowItems(ctx context.Context, tenant uuid.UUID) ([]stock.Item, error) {
	if v, ok := s.stockLow.Get(tenant); ok && time.Since(v.at) < lowFresh {
		return v.low, nil
	}
	_, items, err := s.stockItems(ctx, tenant)
	if err != nil {
		return nil, err
	}
	low := stock.Low(items)
	s.stockLow.Put(tenant, lowSeen{at: time.Now(), low: low})
	return low, nil
}

package stock

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Sales (docs/spec/stock.md §5, K2): items sold at the counter, recorded by
// chat, voice note or the web. A sale moves stock and money together: the
// sale, a movement per item (reason sale) and, for cash, a takings entry
// in the money log, in one transaction. A sale paid by transfer or on the
// terminal waits for its money, which is matched to it once (MatchSales).
// A sale on credit moves no money: what the customer owes is a notebook
// debt (an invoice of kind credit) made in the same transaction by
// SaleIn.OnCredit, and the customer's payments count towards it.

// How a sale was paid.
const (
	Cash     = "cash"
	Transfer = "transfer"
	POS      = "pos"
	Credit   = "credit"
)

// SaleLine is one item of a sale.
type SaleLine struct {
	ItemID    string `json:"item_id"`
	Item      string `json:"item"`
	Quantity  int64  `json:"quantity"`
	Unit      string `json:"unit,omitempty"`
	PriceKobo int64  `json:"price_kobo"`
	LineKobo  int64  `json:"line_kobo"`
	// CostKobo is the item's cost price when sold, kept on its movement
	// (K4).
	CostKobo *int64 `json:"cost_kobo,omitempty"`
	// ListedKobo is the catalogue's price when the line was sold at
	// another (the counter §5.4): absent when sold at the listed price.
	ListedKobo *int64 `json:"listed_kobo,omitempty"`
}

// Where a sale was made (the counter §5.3).
const (
	ViaCounter  = "counter"
	ViaChat     = "chat"
	ViaVoice    = "voice"
	ViaWeb      = "web"
	ViaWorkflow = "workflow"
)

// SaleIn is a sale to record. AmountKobo nil prices it from its lines.
// Entry names a terminal's sale the owner gives its items to (POS only).
type SaleIn struct {
	Lines      []SaleLine
	AmountKobo *int64
	PaidHow    string
	Note       string
	Actor      string
	Key        string
	SoldAt     time.Time
	Entry      *uuid.UUID
	// Via is where the sale was made: one of the Via words, or "" for a
	// sale that says none.
	Via string
	// TenderedKobo is what the buyer gave for a cash sale, the amount or
	// more: the change is the difference.
	TenderedKobo *int64
	// Offline: made on a phone with no connection and sent later (the
	// counter §8). SoldAt is then when it was made.
	Offline bool
	// OnCredit records what the customer owes for a sale on credit, in
	// the sale's transaction, and answers its invoice: required with
	// PaidHow credit, which writes no money.
	OnCredit func(ctx context.Context, tx pgx.Tx, lines []SaleLine, amountKobo int64) (uuid.UUID, error)
}

// CounterSale is a recorded sale.
type CounterSale struct {
	// Replayed: the key named a sale recorded before, answered again.
	Replayed   bool       `json:"-"`
	ID         uuid.UUID  `json:"id"`
	Reference  string     `json:"reference"`
	Lines      []SaleLine `json:"lines"`
	AmountKobo int64      `json:"amount_kobo"`
	PaidHow    string     `json:"paid_how"`
	// Via is where it was made (counter, chat, voice, web, workflow); ""
	// for a sale recorded before sales said.
	Via string `json:"via,omitempty"`
	// TenderedKobo is what the buyer gave for a cash sale, when the seller
	// said: the change is this less the amount.
	TenderedKobo *int64 `json:"tendered_kobo,omitempty"`
	// Offline: made on a phone with no connection and sent later, at the
	// prices the phone showed.
	Offline bool `json:"offline,omitempty"`
	// Status is recorded (cash), waiting (its money not yet seen),
	// matched, credit, or explained: recorded from money in explained as
	// a sale with no invoice (EntryID is that money; the explanation
	// counts it).
	Status     string     `json:"status"`
	EntryID    *uuid.UUID `json:"entry_id,omitempty"`
	MatchedHow string     `json:"matched_how,omitempty"`
	Note       string     `json:"note,omitempty"`
	Actor      string     `json:"by"`
	SoldAt     time.Time  `json:"sold_at"`
	// Short is the items sold beyond the stock there was, once its
	// movements landed.
	Short []string `json:"short,omitempty"`
	// InvoiceID is a sale on credit's: what the customer owes for it.
	InvoiceID *uuid.UUID `json:"invoice_id,omitempty"`
	// UndoneAt and UndoneBy: an explained sale undone with its
	// explanation, its stock given back.
	UndoneAt *time.Time `json:"undone_at,omitempty"`
	UndoneBy string     `json:"undone_by,omitempty"`
}

var (
	// ErrSaleInvalid refuses a sale that cannot be recorded, in plain words.
	ErrSaleInvalid = errors.New("stock: invalid sale")
	// ErrEntryTaken: the terminal's sale already counts for a sale, an
	// invoice or an order.
	ErrEntryTaken = errors.New("stock: that money counts for something else already")
)

// MaxSaleLines bounds a sale's lines.
const MaxSaleLines = 50

func (in *SaleIn) check() error {
	if len(in.Lines) == 0 || len(in.Lines) > MaxSaleLines {
		return fmt.Errorf("%w: a sale has 1 to %d items", ErrSaleInvalid, MaxSaleLines)
	}
	switch in.PaidHow {
	case Cash, Transfer, POS:
	case Credit:
		if in.OnCredit == nil {
			return fmt.Errorf("%w: a sale on credit names who owes for it", ErrSaleInvalid)
		}
	default:
		return fmt.Errorf("%w: paid in cash, by transfer or on the terminal (pos)", ErrSaleInvalid)
	}
	if in.Entry != nil && in.PaidHow != POS {
		return fmt.Errorf("%w: only a terminal's sale is given its items", ErrSaleInvalid)
	}
	var total int64
	each := map[string]int64{}
	for i := range in.Lines {
		l := &in.Lines[i]
		l.Item = strings.TrimSpace(l.Item)
		if l.ItemID == "" || l.Item == "" || l.Quantity <= 0 || l.Quantity > MaxDelta || l.PriceKobo < 0 || l.PriceKobo > 1e10 {
			return fmt.Errorf("%w: each item is sold at least once, at a price of 0 or more", ErrSaleInvalid)
		}
		if each[l.ItemID] += l.Quantity; each[l.ItemID] > MaxDelta {
			return fmt.Errorf("%w: at most %d of an item in a sale", ErrSaleInvalid, MaxDelta)
		}
		// A line's money as given stands when its price for one is that
		// money to the nearest kobo ("3 bread" for ₦1,000, ₦333.33 each);
		// else it is the price times how many.
		if d := l.LineKobo - l.PriceKobo*l.Quantity; l.LineKobo <= 0 || d >= l.Quantity || -d >= l.Quantity {
			l.LineKobo = l.PriceKobo * l.Quantity
		}
		total += l.LineKobo
	}
	if in.AmountKobo == nil {
		in.AmountKobo = &total
	}
	if *in.AmountKobo < 0 || *in.AmountKobo > 1e11 {
		return fmt.Errorf("%w: the amount", ErrSaleInvalid)
	}
	if *in.AmountKobo == 0 {
		return fmt.Errorf("%w: a sale has an amount; something given away is an adjustment", ErrSaleInvalid)
	}
	switch in.Via {
	case "", ViaCounter, ViaChat, ViaVoice, ViaWeb, ViaWorkflow:
	default:
		return fmt.Errorf("%w: via is counter, chat, voice, web or workflow", ErrSaleInvalid)
	}
	if in.TenderedKobo != nil {
		if in.PaidHow != Cash {
			return fmt.Errorf("%w: only a cash sale says what the buyer gave", ErrSaleInvalid)
		}
		if *in.TenderedKobo < *in.AmountKobo || *in.TenderedKobo > 1e11 {
			return fmt.Errorf("%w: what the buyer gave is the amount or more", ErrSaleInvalid)
		}
	}
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > 200 {
		return fmt.Errorf("%w: the note is up to 200 characters", ErrSaleInvalid)
	}
	if in.Actor == "" || in.Key == "" {
		return fmt.Errorf("%w: who sold it, and an idempotency key", ErrSaleInvalid)
	}
	in.Key = FitKey(in.Key)
	if in.SoldAt.IsZero() {
		in.SoldAt = time.Now()
	}
	return nil
}

// saleCols are a sale's columns; an explained sale's money is its
// explanation's (money_entry_reasons.sale_id).
const saleCols = `id, reference, lines, amount_kobo, paid_how, status,
	COALESCE(entry_id, (SELECT r.entry_id FROM money_entry_reasons r WHERE r.sale_id = stock_sales.id)), COALESCE(matched_how, ''), COALESCE(note, ''),
	actor, sold_at, invoice_id, undone_at, COALESCE(undone_by, ''), COALESCE(via, ''), tendered_kobo, offline`

func scanSale(r pgx.Row) (CounterSale, error) {
	var x CounterSale
	var lines []byte
	err := r.Scan(&x.ID, &x.Reference, &lines, &x.AmountKobo, &x.PaidHow, &x.Status, &x.EntryID, &x.MatchedHow, &x.Note, &x.Actor, &x.SoldAt, &x.InvoiceID,
		&x.UndoneAt, &x.UndoneBy, &x.Via, &x.TenderedKobo, &x.Offline)
	if err == nil {
		err = json.Unmarshal(lines, &x.Lines)
	}
	return x, err
}

// saleReference is a new sale's reference: S- and six of the
// storefront's unambiguous letters and digits.
func saleReference() string { return reference("S") }

// reference is a fresh reference with a prefix: S-7QX4KD, P-K2M9PA.
func reference(prefix string) string {
	const alphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return prefix + "-" + string(b)
}

// SaleWords says a sale's items in a few words: "3 bags Rice, 1 Indomie".
func SaleWords(lines []SaleLine) string {
	parts := make([]string, len(lines))
	for i, l := range lines {
		parts[i] = (Item{Unit: l.Unit}).Quantity(l.Quantity) + " " + l.Item
	}
	return strings.Join(parts, ", ")
}

// RecordSale records a sale, its movements and, for cash, its takings
// entry in log, in one transaction; then sends the movements and, for a
// sale waiting for its money, looks for it. The same key again answers the
// sale it made.
func (s *Stock) RecordSale(ctx context.Context, tenant uuid.UUID, in SaleIn, log *moneylog.Log) (CounterSale, error) {
	if err := in.check(); err != nil {
		return CounterSale{}, err
	}
	var x CounterSale
	fresh := false
	record := func(tx pgx.Tx) error {
		fresh = false
		var err error
		x, err = scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND key = $2`, tenant, in.Key))
		if err == nil {
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		fresh = true
		status := "waiting"
		var entry *uuid.UUID
		matchedHow := ""
		if in.PaidHow == Cash {
			id, _, err := log.RecordTx(ctx, tx, tenant, moneylog.Entry{Direction: "in", Kind: "cash", Status: "settled", Channel: "cash",
				Reference: "sale:" + in.Key, AmountKobo: in.AmountKobo, OccurredAt: &in.SoldAt, Source: "entered",
				Description: cut("Sale: "+SaleWords(in.Lines), 300), EnteredBy: in.Actor})
			if err != nil {
				return err
			}
			// The takings are the sale's: the invoice matcher never offers
			// them for an invoice or order (taskiem_money_entry_counted
			// counts them too, 00265).
			if _, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state) VALUES ($1, $2, 'matched')
				ON CONFLICT (entry_id) DO UPDATE SET state = 'matched', considered_at = now()`, id, tenant); err != nil {
				return err
			}
			status, entry = "recorded", &id
		}
		if in.Entry != nil {
			if err := takeEntry(ctx, tx, tenant, *in.Entry, *in.AmountKobo, POS); err != nil {
				return err
			}
			entry, status, matchedHow = in.Entry, "matched", "owner"
		}
		var invoice *uuid.UUID
		if in.PaidHow == Credit {
			id, err := in.OnCredit(ctx, tx, in.Lines, *in.AmountKobo)
			if err != nil {
				return err
			}
			status, invoice = Credit, &id
		}
		x, err = writeSaleTx(ctx, tx, tenant, &in, status, entry, matchedHow, invoice)
		return err
	}
	err := s.inTx(ctx, tenant, record)
	// The same key at the same moment: the other request's sale was not
	// there to read, and its key (or its takings' reference) refused this
	// one's. It is there now: read again and answer it, as a later retry
	// would be answered.
	var clash *pgconn.PgError
	if errors.As(err, &clash) && clash.Code == "23505" {
		err = s.inTx(ctx, tenant, record)
	}
	if err != nil {
		return CounterSale{}, err
	}
	if !fresh {
		x.Replayed = true
		return s.withShort(ctx, tenant, x)
	}
	if x.Status == "waiting" {
		if _, err := s.MatchSales(ctx, tenant); err != nil {
			return x, err
		}
		if got, err := s.GetSale(ctx, tenant, x.ID); err == nil {
			x = got
		}
	}
	return s.withShort(ctx, tenant, x)
}

// writeSaleTx writes a sale, in tx, with its status and the money it
// names, and moves its items' stock: one movement per item.
func writeSaleTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in *SaleIn, status string, entry *uuid.UUID, matchedHow string, invoice *uuid.UUID) (CounterSale, error) {
	var x CounterSale
	lines, _ := json.Marshal(in.Lines)
	for attempt := 0; ; attempt++ {
		sp, err := tx.Begin(ctx)
		if err != nil {
			return x, err
		}
		ref := saleReference()
		x, err = scanSale(sp.QueryRow(ctx, `INSERT INTO stock_sales (id, tenant_id, reference, lines, amount_kobo, paid_how, status, entry_id, matched_how, matched_at,
					note, actor, key, sold_at, invoice_id, via, tendered_kobo, offline)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), CASE WHEN $9 = '' THEN NULL ELSE now() END, NULLIF($10, ''), $11, $12, $13, $14, NULLIF($15, ''), $16, $17)
				RETURNING `+saleCols, uuid.Must(uuid.NewV7()), tenant, ref, lines, *in.AmountKobo, in.PaidHow, status, entry, matchedHow, in.Note, in.Actor,
			in.Key, in.SoldAt, invoice, in.Via, in.TenderedKobo, in.Offline))
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" && strings.Contains(pe.ConstraintName, "reference") && attempt < 5 {
			_ = sp.Rollback(ctx)
			continue
		}
		if err != nil {
			_ = sp.Rollback(ctx)
			return x, err
		}
		if err := sp.Commit(ctx); err != nil {
			return x, err
		}
		break
	}
	// One movement per item: an item on two lines ("2 rice, 3 rice")
	// moves by both.
	var order []string
	each := map[string]*SaleLine{}
	for _, l := range x.Lines {
		if e := each[l.ItemID]; e != nil {
			e.Quantity += l.Quantity
			continue
		}
		l := l
		each[l.ItemID] = &l
		order = append(order, l.ItemID)
	}
	for _, id := range order {
		l := each[id]
		d := -l.Quantity
		// A product counted by no stock item moves nothing.
		if _, err := RecordTx(ctx, tx, tenant, Move{ItemID: l.ItemID, Item: l.Item, Reason: Sale, Delta: &d, Reference: x.Reference, Actor: in.Actor,
			Key: "sale:" + x.ID.String() + ":" + l.ItemID, CostKobo: l.CostKobo}); err != nil && !errors.Is(err, ErrNotCounted) {
			return x, err
		}
	}
	return x, nil
}

// withShort adds the items sold beyond the stock there was.
func (s *Stock) withShort(ctx context.Context, tenant uuid.UUID, x CounterSale) (CounterSale, error) {
	err := s.inTx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT item FROM stock_movements WHERE tenant_id = $1 AND key LIKE $2 AND short > 0 ORDER BY item`,
			tenant, "sale:"+x.ID.String()+":%")
		if err != nil {
			return err
		}
		x.Short, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return x, err
}

// GetSale reads one sale.
func (s *Stock) GetSale(ctx context.Context, tenant, id uuid.UUID) (CounterSale, error) {
	var x CounterSale
	err := s.inTx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		x, err = scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id))
		return err
	})
	return x, err
}

// SaleByKey reads the sale recorded under a key, when there is one: a
// request sent again is answered with it before anything about today's
// items or prices is asked.
func (s *Stock) SaleByKey(ctx context.Context, tenant uuid.UUID, key string) (CounterSale, bool, error) {
	var x CounterSale
	err := s.inTx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		x, err = scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND key = $2`, tenant, key))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return x, false, nil
	}
	if err != nil {
		return x, false, err
	}
	x.Replayed = true
	x, err = s.withShort(ctx, tenant, x)
	return x, err == nil, err
}

// SalesTx lists a business's sales between from and to, newest first;
// sales undone are left out.
func SalesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time) ([]CounterSale, error) {
	rows, err := tx.Query(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND sold_at >= $2 AND sold_at < $3 AND undone_at IS NULL
		ORDER BY sold_at DESC, id DESC LIMIT 500`,
		tenant, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (CounterSale, error) { return scanSale(r) })
}

// countableSQL is what an entry counts for: what the payer sent
// (moneylog.CountableKobo).
const countableSQL = `(COALESCE(e.amount_kobo, 0) + CASE WHEN e.net THEN COALESCE(e.fee_kobo, 0) ELSE 0 END)`

// kindsFor is the entry kinds a sale's money comes as.
func kindsFor(paidHow string) []string {
	if paidHow == POS {
		return []string{"pos_sale"}
	}
	return []string{"payment", "account_credit", "statement"}
}

// freeSQL says an entry counts for nothing yet: no sale, invoice or order,
// and nobody said what it was (an explanation not undone).
const freeSQL = `NOT EXISTS (SELECT 1 FROM stock_sales x WHERE x.entry_id = e.id)
	AND NOT EXISTS (SELECT 1 FROM money_entry_reasons y WHERE y.entry_id = e.id AND y.undoes IS NULL
	                AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id))
	AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments p WHERE p.entry_id = e.id AND p.undoes IS NULL
	                AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id))
	AND NOT EXISTS (SELECT 1 FROM storefront_order_payments p WHERE p.entry_id = e.id AND p.undoes IS NULL
	                AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id))`

// takeEntry checks a terminal's sale may be given to a sale: money in,
// settled, of the kind, the amount, and counting for nothing yet.
func takeEntry(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, amount int64, paidHow string) error {
	if err := moneylog.LockEntry(ctx, tx, entry); err != nil {
		return err
	}
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2 AND e.direction = 'in' AND e.status = 'settled'
		AND e.kind = ANY ($3) AND `+countableSQL+` = $4 AND `+freeSQL+`)`, tenant, entry, kindsFor(paidHow), amount).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return ErrEntryTaken
	}
	return matchedTx(ctx, tx, tenant, entry)
}

// entryFree takes an entry's lock (the one invoices and orders count it
// under, moneylog.LockEntry) and says nothing counts it yet: no sale,
// invoice or order.
func entryFree(ctx context.Context, tx pgx.Tx, entry uuid.UUID) (bool, error) {
	if err := moneylog.LockEntry(ctx, tx, entry); err != nil {
		return false, err
	}
	var free bool
	err := tx.QueryRow(ctx, `SELECT taskiem_money_entry_counted($1) = 0`, entry).Scan(&free)
	return free, err
}

// matchedTx marks an entry a sale took as matched, and closes what the
// invoice matcher offered it for, so it is neither offered again nor
// confirmed from an old offer.
func matchedTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) error {
	if _, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state) VALUES ($1, $2, 'matched')
		ON CONFLICT (entry_id) DO UPDATE SET state = 'matched', considered_at = now()`, entry, tenant); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE money_suggestions SET status = 'closed', decided_at = now()
		WHERE tenant_id = $1 AND entry_id = $2 AND status = 'open'`, tenant, entry)
	return err
}

// MatchWindow is how far from the sale its money may be: the money a rail
// reports for a counter sale comes within hours.
const MatchWindow = 12 * time.Hour

// MatchSales matches a business's sales waiting for their money to the
// money the rails reported: a transfer in, or a terminal's sale, of the
// sale's amount, counting for nothing yet, within MatchWindow of the sale;
// the one naming the sale's reference first, else the nearest in time.
// Each entry counts for one sale. It answers how many it matched.
func (s *Stock) MatchSales(ctx context.Context, tenant uuid.UUID) (int, error) {
	n := 0
	err := s.inTx(ctx, tenant, func(tx pgx.Tx) error {
		n = 0
		rows, err := tx.Query(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND status = 'waiting' AND undone_at IS NULL ORDER BY sold_at, id FOR UPDATE SKIP LOCKED`, tenant)
		if err != nil {
			return err
		}
		waiting, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (CounterSale, error) { return scanSale(r) })
		if err != nil {
			return err
		}
		for _, x := range waiting {
			var entry uuid.UUID
			var how string
			err := tx.QueryRow(ctx, `SELECT e.id, CASE WHEN position(lower($6) IN lower(e.reference || ' ' || COALESCE(e.description, '') || ' ' || COALESCE(e.note, ''))) > 0
					THEN 'reference' ELSE 'amount' END
				FROM money_entries e WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.status = 'settled' AND e.kind = ANY ($2)
				  AND `+countableSQL+` = $3 AND COALESCE(e.occurred_at, e.recorded_at) BETWEEN $4 AND $5 AND `+freeSQL+`
				ORDER BY (position(lower($6) IN lower(e.reference || ' ' || COALESCE(e.description, '') || ' ' || COALESCE(e.note, ''))) > 0) DESC,
				  abs(extract(epoch FROM COALESCE(e.occurred_at, e.recorded_at) - $7)), e.id
				LIMIT 1 FOR UPDATE OF e SKIP LOCKED`,
				tenant, kindsFor(x.PaidHow), x.AmountKobo, x.SoldAt.Add(-MatchWindow), x.SoldAt.Add(MatchWindow), x.Reference, x.SoldAt).Scan(&entry, &how)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			sp, err := tx.Begin(ctx)
			if err != nil {
				return err
			}
			// Under the lock invoices and orders count it under: nothing
			// counts it yet.
			free, err := entryFree(ctx, sp, entry)
			if err != nil || !free {
				_ = sp.Rollback(ctx)
				if err != nil {
					return err
				}
				continue
			}
			_, err = sp.Exec(ctx, `UPDATE stock_sales SET status = 'matched', entry_id = $3, matched_how = $4, matched_at = now() WHERE tenant_id = $1 AND id = $2 AND undone_at IS NULL`,
				tenant, x.ID, entry, how)
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23505" {
				_ = sp.Rollback(ctx) // the entry went to another sale meanwhile
				continue
			}
			if err != nil {
				_ = sp.Rollback(ctx)
				return err
			}
			if err := matchedTx(ctx, sp, tenant, entry); err != nil {
				_ = sp.Rollback(ctx)
				return err
			}
			if err := sp.Commit(ctx); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

// Unsold is a terminal's sale with no sale recorded for it: money with no
// items, listed in the evening for the owner to say what was sold.
type Unsold struct {
	EntryID    uuid.UUID `json:"entry_id"`
	AmountKobo int64     `json:"amount_kobo"`
	Channel    string    `json:"channel"`
	At         time.Time `json:"at"`
}

// UnsoldTx lists the terminal's sales between from and to that count for
// no sale (nor an invoice or order).
func UnsoldTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time) ([]Unsold, error) {
	rows, err := tx.Query(ctx, `SELECT e.id, `+countableSQL+`, e.channel, COALESCE(e.occurred_at, e.recorded_at) FROM money_entries e
		WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.status = 'settled' AND e.kind = 'pos_sale'
		  AND COALESCE(e.occurred_at, e.recorded_at) >= $2 AND COALESCE(e.occurred_at, e.recorded_at) < $3 AND `+freeSQL+`
		ORDER BY COALESCE(e.occurred_at, e.recorded_at), e.id LIMIT 200`, tenant, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Unsold, error) {
		var u Unsold
		return u, r.Scan(&u.EntryID, &u.AmountKobo, &u.Channel, &u.At)
	})
}

// Day is a day's sales added up: the total, by how paid, how many sales,
// the top items, and the terminal's sales with no items.
type Day struct {
	Day       string           `json:"day"`
	TotalKobo int64            `json:"total_kobo"`
	ByHow     map[string]int64 `json:"by_how"`
	// ByVia is the total by where the sales were made (counter, chat,
	// voice, web, workflow); sales that say none are left out.
	ByVia map[string]int64 `json:"by_via"`
	// OfflinePriced is the sales made offline that the phone sent on this
	// day at a price that was no longer the listed one, and what they came to:
	// for the owner to look at (the counter §8).
	OfflinePriced     int   `json:"offline_priced"`
	OfflinePricedKobo int64 `json:"offline_priced_kobo"`
	Count             int   `json:"count"`
	// Waiting is the sales by transfer or on the terminal whose money is
	// not yet seen.
	Waiting int           `json:"waiting"`
	Top     []TopItem     `json:"top"`
	Unsold  []Unsold      `json:"unsold"`
	Sales   []CounterSale `json:"sales"`
	Low     []LowSince    `json:"low,omitempty"`
}

// TopItem is an item's sales on a day.
type TopItem struct {
	Item      string `json:"item"`
	Unit      string `json:"unit,omitempty"`
	Quantity  int64  `json:"quantity"`
	TotalKobo int64  `json:"total_kobo"`
}

// LowSince is an item that went at or below its reorder level that day.
type LowSince struct {
	Item  string `json:"item"`
	Count int64  `json:"count"`
}

// DayTx adds up a business's sales on the Lagos day day.
func DayTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, day time.Time) (Day, error) {
	from := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, storefront.Lagos)
	to := from.AddDate(0, 0, 1)
	d := Day{Day: from.Format("2006-01-02"), ByHow: map[string]int64{Cash: 0, Transfer: 0, POS: 0}, ByVia: map[string]int64{}, Top: []TopItem{}}
	var err error
	if d.Sales, err = SalesTx(ctx, tx, tenant, from, to); err != nil {
		return d, err
	}
	// Sales made offline are counted on the day the phone sent them, not
	// the day they were made: one sent days late is still told to the
	// owner, the morning after it came.
	if err = tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(amount_kobo), 0) FROM stock_sales s
		WHERE s.tenant_id = $1 AND s.offline AND s.created_at >= $2 AND s.created_at < $3 AND s.undone_at IS NULL
		  AND EXISTS (SELECT 1 FROM jsonb_array_elements(s.lines) l WHERE l ? 'listed_kobo')`,
		tenant, from, to).Scan(&d.OfflinePriced, &d.OfflinePricedKobo); err != nil {
		return d, err
	}
	top := map[string]*TopItem{}
	var order []string
	for _, x := range d.Sales {
		d.TotalKobo += x.AmountKobo
		d.ByHow[x.PaidHow] += x.AmountKobo
		if x.Via != "" {
			d.ByVia[x.Via] += x.AmountKobo
		}
		d.Count++
		if x.Status == "waiting" {
			d.Waiting++
		}
		for _, l := range x.Lines {
			t := top[l.ItemID]
			if t == nil {
				t = &TopItem{Item: l.Item, Unit: l.Unit}
				top[l.ItemID] = t
				order = append(order, l.ItemID)
			}
			t.Quantity += l.Quantity
			t.TotalKobo += l.LineKobo
		}
	}
	for _, id := range order {
		d.Top = append(d.Top, *top[id])
	}
	sortTop(d.Top)
	if len(d.Top) > 5 {
		d.Top = d.Top[:5]
	}
	if d.Unsold, err = UnsoldTx(ctx, tx, tenant, from, to); err != nil {
		return d, err
	}
	if d.Sales == nil {
		d.Sales = []CounterSale{}
	}
	if d.Unsold == nil {
		d.Unsold = []Unsold{}
	}
	return d, nil
}

func sortTop(t []TopItem) {
	for i := 1; i < len(t); i++ {
		for j := i; j > 0 && (t[j].TotalKobo > t[j-1].TotalKobo || t[j].TotalKobo == t[j-1].TotalKobo && t[j].Quantity > t[j-1].Quantity); j-- {
			t[j], t[j-1] = t[j-1], t[j]
		}
	}
}

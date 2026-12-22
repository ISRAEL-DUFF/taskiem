package links

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Accepting an order (docs/spec/business-links.md §7.1).
//
// An order is accepted by one function, AcceptTx, and by the two buyer's
// steps that accept what the seller's side put to it (AcceptChangeTx,
// ConfirmProposedTx). Each needs a Leave: the word that the order may be
// accepted now, in this transaction. A Leave to accept is made in two
// places only:
//
//   - PersonTx, for a person at the seller deciding in the app or in
//     chat. The caller applies the person's rules (who may accept what,
//     the floor) before it asks.
//   - UnattendedTx, for every acceptance with no person at the seller: on
//     arrival, by the hourly credit work, by a workflow run, and by the
//     buyer taking a change or a draft the seller's side made.
//
// So a new path that accepts cannot skip the checks: without a Leave it
// does not compile, and a Leave for another order or transaction is
// refused.
//
// The order itself is moved by the storefront order's own decision
// (accept, decline, cancel, complete), which for a linked order takes a
// storefront.TradeLeave for that decision. Only this package makes one
// (tradeLeave), and only from the Leave AcceptTx and DecideTx answer once
// their rules have passed: so no decision moves a linked order beside
// them. A decision made at the storefront with none brought asks
// TradeGate, which takes the same steps.

// tradeLeave makes the storefront's leave for a decision on a linked
// order. The storefront gives its maker once, here.
var tradeLeave = storefront.TradeLeaves()

// Way is how an order is accepted with no person at the seller.
type Way string

const (
	// BySystem: Taskiem itself, when the order arrives or when the hourly
	// credit work finds it within the limit again. The link must accept
	// by itself now.
	BySystem Way = "system"
	// ByRun: a workflow run in prod, of the version prod runs now. That
	// the seller put the workflow in prod stands in for the link's own
	// switch; nothing else is loosened.
	ByRun Way = "run"
	// ByBuyer: the buyer, taking the seller's change or confirming the
	// order the seller drafted for it.
	ByBuyer Way = "buyer"
)

// Ask is who asks to accept with no person at the seller.
type Ask struct {
	Way Way
	// Run is the run that accepts (ByRun).
	Run uuid.UUID
	// Table is the seller's catalogue table as read a moment ago, for a
	// line priced by the catalogue (ReadTablePrices, pricesStand). With
	// none, such a line's price cannot be said to stand: the refusal
	// names the items to read (WaitsError.Table), and whoever asks reads
	// them and asks again.
	Table *TablePrices
}

// Leave is the word that an order may be accepted now (from PersonTx or
// UnattendedTx), or that the storefront order's own decision may move it
// now (from AcceptTx or DecideTx). Its zero value allows nothing.
type Leave struct {
	order  uuid.UUID
	tx     pgx.Tx
	person bool
	// accept: the leave to accept (AcceptTx asks it).
	accept bool
	// decision: the storefront order's decision the leave carries.
	decision string
}

// LeaveFor reports whether the leave is for this order in this
// transaction.
func (l Leave) LeaveFor(tx pgx.Tx, order uuid.UUID) bool {
	return l.order != uuid.Nil && l.order == order && l.tx != nil && l.tx == tx
}

// Decision is the storefront order's decision the leave carries
// (DecideAccept and the rest): "" when the step moves nothing there.
func (l Leave) Decision() string { return l.decision }

// Trade is the leave as the storefront order's own decision takes it
// (storefront.Orders.DecideTradeTx). A leave that carries no decision
// gives one that allows nothing.
func (l Leave) Trade() storefront.TradeLeave {
	if l.order == uuid.Nil || l.tx == nil || l.decision == "" {
		return storefront.TradeLeave{}
	}
	return tradeLeave(l.tx, l.order, l.decision)
}

// decides is the leave AcceptTx and DecideTx answer for a decision.
func decides(tx pgx.Tx, order uuid.UUID, decision string) Leave {
	if decision == "" {
		return Leave{}
	}
	return Leave{order: order, tx: tx, decision: decision}
}

// Why an order waits for a person (WaitsError.Why).
const (
	WaitsLink        = "link"         // the link is not active
	WaitsOffer       = "offer"        // a price the buyer offered
	WaitsUnpriced    = "unpriced"     // a line the seller's side did not price
	WaitsPrices      = "prices"       // the seller's prices moved
	WaitsCatalogue   = "catalogue"    // the copy of the catalogue is behind, or could not be read
	WaitsLapsed      = "lapsed"       // the offer, change or deal lapsed
	WaitsCredit      = "credit"       // past the buyer's credit limit
	WaitsNotAlone    = "auto_accept"  // the link does not accept by itself
	WaitsProposal    = "proposal"     // not at the price the buyer proposed
	WaitsStock       = "stock"        // more than the seller has left
	WaitsWorkflow    = "workflow"     // not a run in prod of the version prod runs
	waitsNotReceived = "not_received" // not waiting to be accepted
)

// ErrWaits is an order not accepted with no person at the seller: it
// waits for one. It is an ErrState too.
var ErrWaits = errors.New("links: the order waits for a person")

// WaitsError says why an order is not accepted with no person at the
// seller, in plain words.
type WaitsError struct {
	Why   string
	Words string
	// Seller and Order name the order, for the caller to note why it
	// waits once its own transaction is undone.
	Seller, Order uuid.UUID
	// Withdrawn: the change the system made no longer stands; the caller
	// withdraws it (WithdrawChangeTx), so the order waits for a person.
	Withdrawn bool
	// Table names the seller's items whose prices must be read from the
	// seller's catalogue table before the order can be accepted
	// (WaitsCatalogue): the caller reads them (ReadTablePrices, outside
	// any transaction) and asks again with what it read. Empty when
	// reading again would not help.
	Table []string
}

func (e *WaitsError) Error() string { return ErrState.Error() + ": " + e.Words }

// Is makes a WaitsError an ErrWaits and an ErrState.
func (e *WaitsError) Is(target error) bool { return target == ErrWaits || target == ErrState }

func waits(o Order, seller uuid.UUID, why, format string, args ...any) *WaitsError {
	return &WaitsError{Why: why, Words: fmt.Sprintf(format, args...) + "; it waits for a person on the order's page", Seller: seller, Order: o.ID}
}

// PersonTx is the person's door: the leave for a person at the seller
// (in the app, by an API key of the business, in chat) to accept an order
// of the business in scope. The caller has applied the person's own
// rules. Taskiem itself and a workflow run are no person: they ask
// UnattendedTx.
func PersonTx(ctx context.Context, tx pgx.Tx, ref string, by Actor) (Leave, error) {
	if by.Type == "" || by.Type == "system" || by.ID == "" {
		return Leave{}, fmt.Errorf("%w: only a person accepts an order this way", ErrState)
	}
	o, err := GetOrderTx(ctx, tx, ref, true)
	if err != nil {
		return Leave{}, err
	}
	return Leave{order: o.ID, tx: tx, person: true, accept: true}, nil
}

// UnattendedTx answers whether an order of the seller in scope may be
// accepted now with no person at the seller, and gives the leave to. It
// locks the order and holds the link's credit lock (LockCreditTx) until
// tx ends, so the acceptance it allows is counted by the next check, and
// the link itself as it is (LockLinkTx), so it is not ended or set not
// to accept by itself between the check and the accept.
//
// It requires all of:
//
//  1. the link is active: not ended, not blocked by either side;
//  2. the seller's side priced every line: no offer, no line the buyer
//     priced, no line without a price;
//  3. the seller's list or catalogue still gives those prices, on the
//     same terms; a catalogue's price is read from the seller's table
//     for this accept (Ask.Table), not only from Taskiem's copy of it;
//  4. any offer, change or deal on the order has not lapsed;
//  5. the buyer's balance with this order is within its credit limit,
//     counting every order accepted until now;
//  6. the link accepts by itself now (BySystem, and ByBuyer for a change
//     the system made); a run instead is running in prod, of the version
//     of its workflow that prod runs now (ByRun);
//  7. where the seller counts an item, the order asks for no more than
//     is left.
//
// A change a person at the seller made, and an order the seller drafted
// for the buyer, are the seller's own standing offer: the buyer takes
// them while the link is active (1), in time (4) and within its credit
// (5).
//
// A refusal is a *WaitsError: the order waits for a person.
func UnattendedTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, ref string, ask Ask) (Leave, error) {
	o, err := GetOrderTx(ctx, tx, ref, true)
	if err != nil {
		return Leave{}, err
	}
	return unattended(ctx, tx, seller, o, ask)
}

// unattended is UnattendedTx for an order read and locked already.
func unattended(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order, ask Ask) (Leave, error) {
	none := Leave{}
	if o.Delivery != nil {
		return none, fmt.Errorf("%w: %s is a delivery, not an order", ErrState, o.Reference)
	}
	if err := LockCreditTx(ctx, tx, seller, o.LinkID); err != nil {
		return none, err
	}
	// The link as it is now, held until tx ends: one being ended, or set
	// not to accept by itself, at this moment is waited for and then read
	// (LockLinkTx). The order was read before the wait, so whether the
	// link accepts by itself is read again.
	if err := LockLinkTx(ctx, tx, o.LinkID, true); err != nil {
		return none, err
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT auto_accept FROM trade_settings WHERE tenant_id = $1 AND link_id = $2), false)`,
		seller, o.LinkID).Scan(&o.AutoAccept); err != nil {
		return none, err
	}
	// What is to be accepted: the order's lines, or the seller's change.
	lines, full, fromSystem := o.Lines, true, true
	switch {
	case ask.Way == ByBuyer && o.Status == OrderChanged && o.Change != nil:
		lines = nil
		for _, l := range o.Change {
			if l.Quantity > 0 {
				lines = append(lines, l)
			}
		}
		fromSystem = o.ChangeBySystem()
		full = fromSystem
	case ask.Way == ByBuyer && o.Status == OrderProposed:
		full, fromSystem = false, false
	case ask.Way != ByBuyer && o.Status == OrderReceived:
	default:
		return none, &WaitsError{Why: waitsNotReceived, Words: fmt.Sprintf("%s is %s", o.Reference, o.Status), Seller: seller, Order: o.ID}
	}
	refuse := func(why, format string, args ...any) (Leave, error) {
		w := waits(o, seller, why, format, args...)
		w.Withdrawn = ask.Way == ByBuyer && o.Status == OrderChanged && fromSystem
		return none, w
	}
	// 1. The link.
	ok, err := active(ctx, tx, o.LinkID)
	if err != nil {
		return none, err
	}
	if !ok {
		return refuse(WaitsLink, "the link with %s has ended or is blocked", o.BuyerName)
	}
	// 4. In time.
	if o.DealUntil != nil && time.Now().After(*o.DealUntil) && (IsOffer(o.Lines) || o.Status == OrderChanged) {
		if o.Status == OrderChanged {
			return refuse(WaitsLapsed, "the answer to %s has lapsed", o.Reference)
		}
		return refuse(WaitsLapsed, "the offer on %s has lapsed", o.Reference)
	}
	if full {
		// 2. Priced by the seller's side. A change the system made is the
		// order's own lines at the seller's prices, nothing else.
		if IsOffer(o.Lines) {
			return refuse(WaitsOffer, "%s is an offer at the buyer's price", o.Reference)
		}
		if !SellerPriced(o.Lines) {
			return refuse(WaitsUnpriced, "%s has a line your prices did not price", o.Reference)
		}
		if o.Status == OrderChanged && !sameLines(o.Lines, o.Change) {
			return refuse(WaitsPrices, "the answer to %s is not your prices now", o.Reference)
		}
		// 3. The prices stand.
		stand, fresh, need, err := pricesStand(ctx, tx, seller, o, ask.Table)
		if err != nil {
			return none, err
		}
		if !fresh {
			w := waits(o, seller, WaitsCatalogue, "your catalogue could not be read to check the prices of %s", o.Reference)
			// Not withdrawn while reading the table may yet answer.
			w.Withdrawn = len(need) == 0 && ask.Way == ByBuyer && o.Status == OrderChanged && fromSystem
			w.Table = need
			return none, w
		}
		if !stand {
			return refuse(WaitsPrices, "your prices for %s have moved", o.Reference)
		}
		// 6. Who lets it be accepted with no person.
		switch ask.Way {
		case ByRun:
			live, err := runLive(ctx, tx, seller, ask.Run)
			if err != nil {
				return none, err
			}
			if !live {
				return refuse(WaitsWorkflow, "only a run in prod, of the version of a workflow that prod runs now, accepts %s", o.Reference)
			}
		default:
			// A change a run made passed this check as the run's when it
			// was made: the buyer takes it without the link's switch.
			if !o.AutoAccept && !(ask.Way == ByBuyer && o.changeByRun()) {
				return refuse(WaitsNotAlone, "orders from %s are not accepted by themselves", o.BuyerName)
			}
		}
		// 7. Enough left.
		short, err := shortOf(ctx, tx, seller, o.ID, lines)
		if errors.Is(err, errNoCount) {
			return refuse(WaitsStock, "what you have left could not be counted for %s", o.Reference)
		}
		if err != nil {
			return none, err
		}
		if short != "" {
			return refuse(WaitsStock, "%s asks for more %s than you have left", o.Reference, short)
		}
	}
	// 5. Credit, under the link's lock.
	limit, balance, err := creditOf(ctx, tx, seller, o)
	if err != nil {
		return none, err
	}
	if limit != nil && balance+linesTotal(lines) > *limit {
		return refuse(WaitsCredit, "%s takes %s past the credit limit you set", o.Reference, o.BuyerName)
	}
	// Taskiem itself accepts only at the price the buyer proposed: at
	// another, the order goes back to the buyer as the seller's change.
	// Checked last, so this refusal alone says all else holds.
	if ask.Way == BySystem && !AsProposed(o.Lines) {
		return refuse(WaitsProposal, "%s is not at the price %s proposed", o.Reference, o.BuyerName)
	}
	return Leave{order: o.ID, tx: tx, accept: true}, nil
}

// TradeGate is the linked orders' side asked about a decision on a
// linked business's order made through the storefront's own decision
// with no leave brought (storefront.Orders.TradeGate). It takes the
// linked orders' own step for the decision, by its rules for the order's
// status and for who decides:
//
//   - a workflow's storefront step ("workflow:<run>") is no person: its
//     accept is checked as an order accepted by itself is (UnattendedTx),
//     and every decision of its is a run's in prod, of the version prod
//     runs now (runLive). A run that is none decides nothing;
//   - the rider who delivered the order completes it;
//   - anyone else decides on the Trade orders page, where the person's
//     own rules are applied.
//
// settled not empty: the step answered the decision itself and the
// storefront order stays as it is (an accept at a price the buyer did not
// propose is put to the buyer as a change).
//
// read is what TradePrepare read for the decision before its
// transaction: the seller's catalogue table, for an accept.
func TradeGate(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, decision, actor string, read any) (storefront.TradeLeave, string, error) {
	table, _ := read.(*TablePrices)
	return tradeGate(ctx, tx, table, tenant, order, decision, actor)
}

// TradePrepare reads what a decision on a linked business's order at the
// storefront needs from outside the database, before the deciding
// transaction (storefront.Orders.TradePrepare): for a workflow's accept
// of an order the catalogue priced, the seller's catalogue table as it
// is now. Anything else needs nothing. What it answers is given to
// TradeGate.
//
// pool reads the order; live is asked for the reader of the seller's
// table at each decision (nil, or answering nil: nothing is read, and
// such an accept waits).
func TradePrepare(pool *pgxpool.Pool, live func() storefront.Live) func(ctx context.Context, tenant uuid.UUID, reference, decision, actor string) any {
	return func(ctx context.Context, tenant uuid.UUID, reference, decision, actor string) any {
		if pool == nil || live == nil || decision != DecideAccept || !strings.HasPrefix(actor, "workflow:") {
			return nil
		}
		reader := live()
		if reader == nil {
			return nil
		}
		var ids []string
		err := db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var raw []byte
			err := tx.QueryRow(ctx, `SELECT o.lines FROM link_orders o JOIN storefront_orders s ON s.id = o.order_id
				WHERE s.tenant_id = $1 AND s.reference = $2 AND s.kind = 'trade' AND s.status = 'received'`, tenant, reference).Scan(&raw)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			var lines []OrderLine
			if err := json.Unmarshal(raw, &lines); err != nil {
				return err
			}
			ids = CatalogueItems(lines)
			return nil
		})
		if err != nil || len(ids) == 0 {
			return nil // nothing read: the gate says what it needs
		}
		return ReadTablePrices(ctx, reader, tenant, ids)
	}
}

func tradeGate(ctx context.Context, tx pgx.Tx, table *TablePrices, tenant, order uuid.UUID, decision, actor string) (storefront.TradeLeave, string, error) {
	none := storefront.TradeLeave{}
	page := fmt.Errorf("%w: a linked business's order is decided on the Trade orders page", storefront.ErrDecision)
	refused := func(err error) (storefront.TradeLeave, string, error) {
		var w *WaitsError
		switch {
		case errors.As(err, &w):
			return none, "", fmt.Errorf("%w: %s", storefront.ErrDecision, w.Words)
		case errors.Is(err, ErrState):
			return none, "", fmt.Errorf("%w: %s", storefront.ErrDecision, strings.TrimPrefix(err.Error(), ErrState.Error()+": "))
		case errors.Is(err, ErrInvalid):
			return none, "", fmt.Errorf("%w: %s", storefront.ErrDecision, strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": "))
		}
		return none, "", err
	}
	var by Actor
	var run uuid.UUID
	kind, id, _ := strings.Cut(actor, ":")
	who, err := uuid.Parse(id)
	switch {
	case err != nil || who == uuid.Nil:
		return none, "", page
	case kind == "workflow":
		by, run = Actor{Type: "system", ID: actor}, who
	case kind == "rider" && decision == DecideComplete:
		var delivered bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM deliveries WHERE tenant_id = $1 AND order_id = $2 AND rider_id = $3 AND status = 'delivered')`,
			tenant, order, who).Scan(&delivered); err != nil {
			return none, "", err
		}
		if !delivered {
			return none, "", page
		}
		by = Actor{Type: "rider", ID: id}
	default:
		return none, "", page
	}
	var o Order
	var leave Leave
	switch decision {
	case DecideAccept:
		if run == uuid.Nil {
			return none, "", page
		}
		may, err := UnattendedTx(ctx, tx, tenant, order.String(), Ask{Way: ByRun, Run: run, Table: table})
		if err != nil {
			return refused(err)
		}
		if o, leave, err = AcceptTx(ctx, tx, tenant, may, by); err != nil {
			return refused(err)
		}
	case DecideDecline, DecideCancel, DecideComplete:
		step := map[string]string{DecideDecline: StepDecline, DecideCancel: StepCancel, DecideComplete: StepDelivered}[decision]
		if o, leave, err = DecideTx(ctx, tx, tenant, order.String(), step, StepIn{}, by); err != nil {
			return refused(err)
		}
	default:
		return none, "", page
	}
	if leave.Decision() != decision {
		return none, o.Status, nil
	}
	return leave.Trade(), "", nil
}

// ChangeBySystem reports whether the change on the order is one Taskiem
// made itself ("Our prices"), not a person at the seller. A change made
// before who made it was kept is told by its note.
func (o Order) ChangeBySystem() bool {
	if o.ChangeBy == "" {
		return o.SellerNote == SystemChangeNote
	}
	return strings.HasPrefix(o.ChangeBy, "system:")
}

// changeByRun reports whether the change on the order is one a workflow
// run made: its accept at prices the buyer did not propose.
func (o Order) changeByRun() bool { return strings.HasPrefix(o.ChangeBy, "system:workflow:") }

// SystemChangeNote is the word on a change Taskiem makes itself: the
// order at the seller's own prices.
const SystemChangeNote = "Our prices"

// sameLines reports whether a change is the order's own lines: the same
// quantities at the same prices.
func sameLines(lines, change []OrderLine) bool {
	if len(lines) != len(change) {
		return false
	}
	for i := range lines {
		if lines[i].Quantity != change[i].Quantity || lines[i].PriceKobo != change[i].PriceKobo {
			return false
		}
	}
	return true
}

// creditOf is the limit the seller in scope set for an order's link (nil:
// none) and what the buyer owes now.
func creditOf(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order) (*int64, int64, error) {
	var limit *int64
	err := tx.QueryRow(ctx, `SELECT credit_limit_kobo FROM trade_settings WHERE tenant_id = $1 AND link_id = $2`, seller, o.LinkID).Scan(&limit)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, err
	}
	if limit == nil {
		return nil, 0, nil
	}
	balance, err := OpenBalanceTx(ctx, tx, seller, o.Buyer, o.LinkID)
	return limit, balance, err
}

// runLive reports whether a run is the seller's own, in prod and not
// ended, of the version of its workflow that prod runs now. A run in
// another environment, of a version that was only published or that prod
// no longer runs, or one that has ended, decides nothing on a linked
// order: what acts on real orders with no person is what the seller put
// in prod, by its own rules for what reaches prod.
func runLive(ctx context.Context, tx pgx.Tx, seller, run uuid.UUID) (bool, error) {
	if run == uuid.Nil {
		return false, nil
	}
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM runs r
		JOIN deployments d ON d.tenant_id = r.tenant_id AND d.workflow_id = r.workflow_id AND d.environment = r.environment AND d.version = r.version
		WHERE r.id = $1 AND r.tenant_id = $2 AND r.environment = 'prod' AND r.ended_at IS NULL)`, run, seller).Scan(&ok)
	return ok, err
}

// decidesFor applies who may take a seller's step on a linked order as
// no person: Taskiem itself, the rider who delivered it (TradeGate), or
// a run that is live in prod (runLive). A person's own rules are the
// caller's.
func decidesFor(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o Order, by Actor) error {
	if by.Type == "" || by.ID == "" {
		return fmt.Errorf("%w: no one to take the step on %s", ErrState, o.Reference)
	}
	id, isRun := strings.CutPrefix(by.ID, "workflow:")
	if !isRun {
		return nil
	}
	run, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("%w: only a run in prod, of the version of a workflow that prod runs now, decides %s", ErrState, o.Reference)
	}
	live, err := runLive(ctx, tx, seller, run)
	if err != nil {
		return err
	}
	if !live {
		return fmt.Errorf("%w: only a run in prod, of the version of a workflow that prod runs now, decides %s; it waits for a person on the order's page", ErrState, o.Reference)
	}
	return nil
}

// lockStockTx makes the weighing of the seller's stock against orders
// accepted with no person one at a time until tx ends: an order accepted
// a moment ago, its stock not yet lowered, is on the list the next check
// reads (DueStockTx).
func lockStockTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem link stock ' || $1::text, 0))`, seller)
	return err
}

// shortOf names an item the seller counts that lines ask for more of
// than is left ("" when there is enough of each). Each line is weighed
// against the stock item that counts its product (product_stock), by
// what one sale uses of it: two products counted by one stock item draw
// on the one count. What is left is the stock item's own count, less
// what orders accepted a moment ago still have to take (their stock not
// yet lowered), and less what an order from the seller's own shop accepted
// a moment ago is about to take. A product no stock item counts is not
// weighed. A seller whose business is not active has no count to answer
// with: errNoCount.
func shortOf(ctx context.Context, tx pgx.Tx, seller, order uuid.UUID, lines []OrderLine) (string, error) {
	qty := map[string]int64{}
	var ids []string
	for _, l := range lines {
		if l.ItemID == "" || l.Quantity < 1 {
			continue
		}
		if _, ok := qty[l.ItemID]; !ok {
			ids = append(ids, l.ItemID)
		}
		qty[l.ItemID] += l.Quantity
	}
	if len(ids) == 0 {
		return "", nil
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, seller).Scan(&status); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if status != "active" {
		return "", errNoCount
	}
	if err := lockStockTx(ctx, tx, seller); err != nil {
		return "", err
	}
	// What this order takes of each stock item, and what is there.
	type counted struct {
		name       string
		want, left int64
	}
	items := map[uuid.UUID]*counted{}
	var stockItems []uuid.UUID
	rows, err := tx.Query(ctx, `SELECT p.product_id, p.stock_item_id, p.uses, i.count, i.name FROM product_stock p
		JOIN stock_items i ON i.tenant_id = p.tenant_id AND i.id = p.stock_item_id
		WHERE p.tenant_id = $1 AND p.product_id = ANY ($2) ORDER BY p.product_id`, seller, ids)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var product, name string
		var id uuid.UUID
		var uses, count int64
		if err := rows.Scan(&product, &id, &uses, &count, &name); err != nil {
			rows.Close()
			return "", err
		}
		c := items[id]
		if c == nil {
			c = &counted{name: name, left: max(count, 0)}
			items[id] = c
			stockItems = append(stockItems, id)
		}
		c.want += qty[product] * uses
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "", nil // it counts none of them
	}
	rows, err = tx.Query(ctx, `SELECT p.stock_item_id, COALESCE(sum(GREATEST(COALESCE((l->>'quantity')::bigint, 0), 0) * p.uses), 0)::bigint
		FROM link_orders_due d
		JOIN link_orders o ON o.order_id = d.object_id
		CROSS JOIN LATERAL jsonb_array_elements(o.lines) l
		JOIN product_stock p ON p.tenant_id = d.tenant_id AND p.product_id = l->>'item_id'
		WHERE d.tenant_id = $1 AND d.kind = 'stock' AND d.object_id <> $2 AND p.stock_item_id = ANY ($3)
		GROUP BY p.stock_item_id`, seller, order, stockItems)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var id uuid.UUID
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return "", err
		}
		if c := items[id]; c != nil {
			c.left -= n
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	// An order from the seller's own shop, its chat or its app, accepted
	// a moment ago: its stock is lowered once its accept commits
	// (storefront.Orders.LowerStock), by a movement keyed on the order
	// and the product (stock.OrderLines). Until that movement is there,
	// what it is about to take is not left.
	rows, err = tx.Query(ctx, `SELECT p.stock_item_id, COALESCE(sum(GREATEST(COALESCE((l->>'quantity')::bigint, 0), 0) * p.uses), 0)::bigint
		FROM storefront_orders s
		CROSS JOIN LATERAL jsonb_array_elements(s.basket) l
		JOIN product_stock p ON p.tenant_id = s.tenant_id AND p.product_id = l->>'id'
		WHERE s.tenant_id = $1 AND s.status IN ('accepted', 'paid') AND s.kind IN ('order', 'chat', 'app')
		  AND s.created_at > now() - interval '1 day' AND s.decided_at > now() - $3 * interval '1 second'
		  AND p.stock_item_id = ANY ($2)
		  AND NOT EXISTS (SELECT 1 FROM stock_movements m WHERE m.tenant_id = s.tenant_id AND m.key = 'order:' || s.id::text || ':' || (l->>'id'))
		GROUP BY p.stock_item_id`, seller, stockItems, int64(stockToLowerFor/time.Second))
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var id uuid.UUID
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return "", err
		}
		if c := items[id]; c != nil {
			c.left -= n
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	for _, id := range stockItems {
		if c := items[id]; c.want > c.left {
			return c.name, nil
		}
	}
	return "", nil
}

// stockToLowerFor is how long after a shop order is accepted its stock
// is counted as about to go while no movement has lowered it: lowering
// follows the accept at once, and is tried again when it fails. Past it,
// an order with no movement took nothing (its product was not counted
// when it was accepted), and is not held against what is left.
const stockToLowerFor = 15 * time.Minute

// errNoCount is a seller whose stock cannot be counted now.
var errNoCount = errors.New("links: the seller's stock cannot be counted now")

// WithdrawChangeTx withdraws the change Taskiem made itself on an order
// of the seller in scope, once it no longer stands: the order is new
// again and waits for a person, with a word to the buyer on why. A
// change a person made, or an order answered since, is left alone. It
// reports whether it withdrew one.
func WithdrawChangeTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, ref, note string) (bool, error) {
	o, err := GetOrderTx(ctx, tx, ref, true)
	if err != nil {
		return false, err
	}
	if o.Status != OrderChanged || !o.ChangeBySystem() {
		return false, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE link_orders SET change = NULL, change_by = NULL, seller_note = NULLIF($2, ''), deal_until = NULL, updated_at = now()
		WHERE order_id = $1`, o.ID, note); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'received', updated_at = now() WHERE id = $1 AND status = 'changed'`, o.ID); err != nil {
		return false, err
	}
	return true, orderAudit(ctx, tx, seller, "trade_order.change_withdrawn", o.Reference, o.ID, Actor{Type: "system", ID: "link-orders"})
}

// LinkActiveTx reports whether the business in scope's link is active.
func LinkActiveTx(ctx context.Context, tx pgx.Tx, link uuid.UUID) (bool, error) {
	return active(ctx, tx, link)
}

// UnholdEndedTx takes off the hourly credit work every order of a link of
// the seller in scope: the link has ended or is blocked, so none of them
// is accepted by itself again. They wait for a person at the seller.
func UnholdEndedTx(ctx context.Context, tx pgx.Tx, seller, link uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM link_orders_due d USING link_orders o
		WHERE d.tenant_id = $1 AND d.kind = 'credit' AND o.order_id = d.object_id AND o.tenant_id = $1 AND o.link_id = $2`, seller, link)
	return err
}

// buyersWords says a refusal to the buyer, whose step it refused: the
// gate's own words are the seller's.
func buyersWords(err error, o Order) error {
	var w *WaitsError
	if !errors.As(err, &w) {
		return err
	}
	out := *w
	switch w.Why {
	case WaitsLink:
		out.Words = "the link with this supplier has ended"
	case WaitsCredit:
		out.Words = fmt.Sprintf("%s takes you past the credit limit this supplier set; pay a bill, or ask them to accept it", o.Reference)
	case WaitsLapsed:
		out.Words = fmt.Sprintf("their answer on %s has lapsed; ask them to answer again", o.Reference)
		if w.Withdrawn {
			out.Words = fmt.Sprintf("their answer on %s has lapsed; someone there will look at the order", o.Reference)
		}
	case waitsNotReceived:
		out.Words = fmt.Sprintf("%s is %s", o.Reference, o.Status)
	default:
		out.Words = fmt.Sprintf("their answer on %s no longer stands; someone there will look at the order", o.Reference)
	}
	return &out
}

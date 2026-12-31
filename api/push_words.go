package api

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The words a phone's notification says of an order, a bill and an
// approval (docs/spec/chat-push.md, "What a phone shows"): who and how much
// first, what it is about under it, and no order or bill number, which its
// page shows. The bell and the chat apps keep their own words, with it.

type pushLookKey struct{}

// withLook is ctx telling people (tellPeopleSent) with a phone's
// notification drawn as l.
func withLook(ctx context.Context, l push.Look) context.Context {
	return context.WithValue(ctx, pushLookKey{}, &l)
}

func lookOfCtx(ctx context.Context) *push.Look {
	l, _ := ctx.Value(pushLookKey{}).(*push.Look)
	return l
}

// businessFace is the face of a business linked to the one told.
func businessFace(id uuid.UUID) string { return "business:" + id.String() }

// dotted joins what is there of the parts with a dot between.
func dotted(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

// orderPushWords are an order between businesses as a phone says it, by the
// message it is told with (order.link.*). {what} is its total and items,
// {note} the words told with it.
var orderPushWords = map[string][2]string{
	// To the seller.
	"ordered":                 {"New order from {from}", "{what}{pays}"},
	"auto_accepted":           {"New order from {from}", "{what}. Accepted by itself."},
	"auto_accepted_to_pay":    {"New order from {from}", "{what}. Accepted by itself: they pay next."},
	"offered":                 {"{from} offers a price", "{note}"},
	"countered":               {"{from} answers your price", "{note}"},
	"change_accepted":         {"{from} accepted your change", "{what}"},
	"confirmed":               {"{from} confirmed their order", "{what}"},
	"confirmed_to_pay":        {"{from} confirmed their order", "{what}. They pay next."},
	"cancelled_by_buyer":      {"{from} cancelled their order", "{what}"},
	"cancelled_to_pay":        {"{from} cancelled their order", "They had not paid. What you kept for it is back in your stock."},
	"cancel_asked":            {"{from} asks to cancel their order", "{what}"},
	"received":                {"{from} got all of their order", "{what}"},
	"short":                   {"{from} says not all of their order came", "They counted {note}"},
	"paid_seller":             {"{amount} received", "From {from}, for order {reference}"},
	"unpaid":                  {"{from} did not pay in time", "Their order is cancelled. What you kept for it is back in your stock."},
	"refund_due_seller":       {"{from} paid for a cancelled order", "Their {amount} is going back to them."},
	"refunded_seller":         {"{amount} went back to {from}", "For their cancelled order"},
	"refunded_missing_seller": {"{amount} went back to {from}", "For what did not come of their order"},
	"refund_short":            {"Add {short} to refund {from}", "{amount} goes back to them. Once it is in your wallet, it goes by itself."},
	"refund_short_missing":    {"Add {short} to refund {from}", "{amount} goes back to them for what did not come. Once it is in your wallet, it goes by itself."},
	"refund_to_send":          {"Send {amount} back to {from}", "Taskiem can't send it from your wallet. Send it yourself, then mark the order refunded."},
	"refund_to_send_missing":  {"Send {amount} back to {from}", "For what did not come. Taskiem can't send it from your wallet: send it yourself, then mark the order refunded."},
	// To the buyer.
	"proposed":                 {"{from} drafted an order for you", "{what}"},
	"accept":                   {"{from} accepted your order", "{what}"},
	"decline":                  {"{from} declined your order", "{note|what}"},
	"change":                   {"{from} asks to change your order", "{note|what}"},
	"seller_countered":         {"{from} answers your offer", "{note|what}"},
	"ready":                    {"Your order is ready", "From {from}{. note}"},
	"dispatched":               {"Your order is on its way", "From {from}{. note}"},
	"delivered":                {"{from} delivered your order", "{note|what}"},
	"cancel":                   {"{from} cancelled your order", "{note|what}"},
	"cancel_paid":              {"{from} cancelled your order", "{amount} is coming back to you{. note}"},
	"cancel_agreed":            {"{from} cancelled your order", "As you asked"},
	"cancel_agreed_paid":       {"{from} cancelled your order", "As you asked. {amount} is coming back to you."},
	"keep":                     {"{from} is keeping your order", "{note|what}"},
	"agree":                    {"{from} agreed your count", "{what}"},
	"to_pay":                   {"Pay {from} {amount}", "They accepted your order. Pay by {by}, or it cancels itself."},
	"to_pay_asked":             {"{from} accepted your order", "{names} is asked to pay {amount}, by {by}"},
	"paid":                     {"{from} is preparing your order", "They have your {amount}"},
	"unpaid_buyer":             {"Your order was not paid in time", "The one from {from} is cancelled. Nobody owes anything."},
	"refund_due":               {"Your {amount} is coming back", "{from} had cancelled the order you paid for"},
	"refunded":                 {"{amount} is back in your wallet", "From {from}, for a cancelled order"},
	"refunded_missing":         {"{amount} is back in your wallet", "From {from}, for what did not come"},
	"refunded_by_hand":         {"{from} sent back {amount}", "Tell them if it has not come."},
	"refunded_missing_by_hand": {"{from} sent back {amount}", "For what did not come. Tell them if it has not come."},
	"refund_by_hand":           {"{from} will send back {amount}", "Give them an account to send it to."},
	"refund_by_hand_missing":   {"{from} will send back {amount}", "For what did not come. Give them an account to send it to."},
}

// orderPush is what an order's notification is about.
type orderPush struct {
	from, what, note, amount, by, short, names, reference string
	// missing: what is said of money coming back for what did not come.
	missing string
	// paysNow: a new order they pay for once it is accepted.
	paysNow bool
	face    uuid.UUID
	link    string
}

// orderLook draws the notification of an order's message (words, its
// order.link.* key); false for one with no words of its own here.
func orderLook(words string, x orderPush) (push.Look, bool) {
	w, ok := orderPushWords[strings.TrimPrefix(words, "order.link.")]
	if !ok {
		return push.Look{}, false
	}
	pays, note, or := "", "", x.note
	if x.paysNow {
		pays = ". They pay once you accept."
	}
	if x.note != "" {
		note = ". " + x.note
	} else {
		or = x.what
	}
	fill := strings.NewReplacer("{from}", x.from, "{what}", x.what, "{note}", x.note, "{note|what}", or, "{. note}", note, "{pays}", pays,
		"{amount}", x.amount, "{by}", x.by, "{short}", x.short, "{names}", x.names, "{reference}", x.reference)
	l := push.Look{Title: fill.Replace(w[0]), Body: fill.Replace(w[1]), Who: x.from, Face: businessFace(x.face), Sign: push.SignOrder,
		Buttons: []push.Button{{Label: "See order", Link: x.link}}, More: x.missing}
	if strings.HasSuffix(words, ".to_pay") {
		l.Buttons[0].Label = "Pay" // its page has the ways to
	}
	return l, true
}

// orderWhat says an order between businesses: "₦84,000 · 3 Basket of
// tomatoes, 2 Bag of onions"; "" when it cannot be read.
func (s *Server) orderWhat(ctx context.Context, seller, order uuid.UUID) string {
	var o links.Order
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, err = links.GetOrderTx(ctx, tx, order.String(), false)
		return err
	}); err != nil || len(o.Lines) == 0 {
		return ""
	}
	return dotted(storefront.FormatNaira(orderTotal(o.Lines)+o.DeliveryKobo), linesWords(o.Lines, s.sizeParents(ctx, seller)))
}

// billLook draws the notification of a bill that came in.
func billLook(b links.Mirror) push.Look {
	link := "/bills/" + url.PathEscape(b.Reference)
	due := ""
	if d, err := time.Parse(time.DateOnly, b.DueOn); err == nil {
		due = "due " + d.Format("Monday, 2 January")
	}
	return push.Look{Title: b.SupplierName + " sent a bill", Body: dotted(invoicing.Naira(b.AmountKobo-b.PaidKobo), due), Who: b.SupplierName,
		Face: businessFace(b.Supplier), Sign: push.SignBill, Buttons: billButtons(link)}
}

// billButtons open a bill, its Pay pressed or not: nothing is paid from
// the notification itself.
func billButtons(link string) []push.Button {
	return []push.Button{{Label: "Pay", Link: link + "?pay=1"}, {Label: "See bill", Link: link}}
}

// approvalLookTx draws the notification of an approval that waits:
// "Approve ₦350,000?", "Pay a supplier · asked by Ada Obi".
func approvalLookTx(ctx context.Context, tx pgx.Tx, t approvalTarget, name, link string) (*push.Look, error) {
	var subject []byte
	var asked string
	if err := tx.QueryRow(ctx, `SELECT a.subject, COALESCE((SELECT u.name FROM users u WHERE u.id::text = taskiem_actor_human(r.started_by)), '')
		FROM approvals a JOIN runs r ON r.id = a.run_id WHERE a.run_id = $1 AND a.step_id = $2`, t.run, t.step).Scan(&subject, &asked); err != nil {
		return nil, err
	}
	title := "Something to approve"
	if n := subjectKobo(subject); n > 0 {
		title = "Approve " + invoicing.Naira(n) + "?"
	}
	if asked != "" {
		asked = "asked by " + asked
	}
	return &push.Look{Title: title, Body: dotted(name, asked), Sign: push.SignApprove, Buttons: []push.Button{{Label: "Look at it", Link: link}}}, nil
}

// subjectKobo is the money an approval is for, 0 when its details do not
// say it as one amount in kobo.
func subjectKobo(subject []byte) int64 {
	var m map[string]json.RawMessage
	if json.Unmarshal(subject, &m) != nil {
		return 0
	}
	for _, k := range []string{"amount_kobo", "total_kobo"} {
		var n int64
		if json.Unmarshal(m[k], &n) == nil && n > 0 {
			return n
		}
	}
	var naira float64
	if json.Unmarshal(m["amount_naira"], &naira) == nil && naira > 0 && naira < 1e13 {
		return int64(math.Round(naira * 100))
	}
	return 0
}

// billNoticeLook draws what a linked business says of a bill or an invoice.
func billNoticeLook(n links.Notice, from uuid.UUID, link string) push.Look {
	amount := ""
	if n.AmountKobo != nil {
		amount = invoicing.Naira(*n.AmountKobo)
	}
	l := push.Look{Body: n.Note, Who: n.From, Face: businessFace(from), Sign: push.SignBill, Buttons: []push.Button{{Label: "Look at it", Link: link}}}
	switch n.Kind {
	case "declared":
		l.Title, l.Body = n.From+" says it paid "+amount, "It counts when the money reaches you."
	case "queried":
		l.Title = n.From + " asks about an invoice"
	case "resolved":
		l.Title = n.From + " answered your question on a bill"
	default:
		l.Title = n.From + " says what a payment was for"
		if amount != "" {
			l.Body = dotted(amount, n.Note)
		}
	}
	return l
}

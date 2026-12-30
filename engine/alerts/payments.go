package alerts

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/receipts"
)

// How a payment ended, for who made it: its run finishes whether the money
// went or not, so "Your run finished" would say it was paid when the owner
// refused it or the bank did. A list is told once, when its last row ends.

// errToldLater: a row of a list whose other rows are still to end.
var errToldLater = errors.New("alerts: told when the rest of the list ends")

// paymentEnded says how the payment run pays ended.
func paymentEnded(ctx context.Context, tx pgx.Tx, run uuid.UUID) (title, body string, paid bool, err error) {
	var payee, status, reason, decider string
	var amount int64
	var receipt bool
	var batch *uuid.UUID
	err = tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(p.account_name, ''), p.payee_title), p.status, COALESCE(p.reason, ''), p.amount_kobo, p.send_receipt, p.batch_id,
			COALESCE((SELECT u.name FROM approval_decisions d JOIN users u ON u.id = d.user_id WHERE d.run_id = p.run_id AND d.decision = 'rejected' ORDER BY d.decided_at DESC LIMIT 1), '')
		FROM payments p WHERE p.run_id = $1`, run).Scan(&payee, &status, &reason, &amount, &receipt, &batch, &decider)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	if batch != nil {
		return batchEnded(ctx, tx, *batch)
	}
	what := payee + " " + receipts.Naira(amount)
	switch status {
	case "paid":
		if receipt {
			return "Paid " + what, "You asked to send them a receipt: open this payment and send it from there.", true, nil
		}
		return "Paid " + what, "The bank confirmed it.", true, nil
	case "rejected":
		return "Refused, not paid: " + what, refusedWords(decider, reason), false, nil
	case "failed", "reversed":
		return "Not paid: " + what, sentence(reason, "The bank did not say why.") + " Any money taken is returned to your balance.", false, nil
	case "unknown":
		return "Not sure yet: " + what, "The bank has not said whether it was paid. Do not pay it again until you know.", false, nil
	}
	return "", "", false, nil
}

// batchEnded says how a list of payments ended, once no row of it is
// still to end (errToldLater before).
func batchEnded(ctx context.Context, tx pgx.Tx, batch uuid.UUID) (title, body string, paid bool, err error) {
	var name string
	var open, all, went int
	var kobo int64
	var not []string
	if err := tx.QueryRow(ctx, `SELECT b.title, count(*) FILTER (WHERE p.status IN ('prepared', 'sending', 'waiting_ok')),
			count(*) FILTER (WHERE p.status <> 'cancelled'), count(*) FILTER (WHERE p.status = 'paid'), COALESCE(sum(p.amount_kobo) FILTER (WHERE p.status = 'paid'), 0),
			COALESCE(array_agg(COALESCE(NULLIF(p.account_name, ''), p.payee_title) || CASE p.status WHEN 'rejected' THEN ' (refused' WHEN 'unknown' THEN ' (not sure yet' ELSE ' (not paid' END
				|| COALESCE(': ' || rtrim(NULLIF(p.reason, ''), '. '), '') || ')' ORDER BY p.created_at, p.id) FILTER (WHERE p.status IN ('failed', 'rejected', 'reversed', 'unknown')), '{}')
		FROM payments p JOIN payment_batches b ON b.id = p.batch_id WHERE p.batch_id = $1 GROUP BY b.title`, batch).Scan(&name, &open, &all, &went, &kobo, &not); err != nil {
		return "", "", false, err
	}
	if open > 0 {
		return "", "", false, errToldLater
	}
	list := "Your list"
	if name != "" {
		list += " " + name
	}
	if len(not) == 0 {
		return fmt.Sprintf("%s: all %d paid, %s", list, went, receipts.Naira(kobo)), "The bank confirmed every one.", true, nil
	}
	const most = 5
	who := strings.Join(not[:min(len(not), most)], "; ")
	if len(not) > most {
		who += fmt.Sprintf("; and %d more", len(not)-most)
	}
	return fmt.Sprintf("%s: %d of %d paid, %s", list, went, all, receipts.Naira(kobo)), "Not paid: " + who + ".", false, nil
}

// billPaymentEnded says how a payment of a linked supplier's bill ended.
func billPaymentEnded(ctx context.Context, tx pgx.Tx, run uuid.UUID) (title, body string, paid bool, err error) {
	var supplier, reference, status, decider, comment string
	var amount int64
	err = tx.QueryRow(ctx, `SELECT b.supplier_name, b.reference, p.status, p.amount_kobo, COALESCE(d.name, ''), COALESCE(d.comment, '')
		FROM bill_payments p JOIN bills b ON b.id = p.bill_id
		LEFT JOIN LATERAL (SELECT u.name, d.comment FROM approval_decisions d JOIN users u ON u.id = d.user_id WHERE d.run_id = p.run_id AND d.decision = 'rejected'
			ORDER BY d.decided_at DESC LIMIT 1) d ON true
		WHERE p.run_id = $1`, run).Scan(&supplier, &reference, &status, &amount, &decider, &comment)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	what := supplier + " " + receipts.Naira(amount) + " (" + reference + ")"
	switch status {
	case "paid":
		return "Paid " + what, "The bank confirmed it.", true, nil
	case "rejected":
		if decider == "" {
			// Nobody answered in time.
			return "Not approved, not paid: " + what, "Nobody approved it in time. The bill is still to pay: ask again.", false, nil
		}
		return "Refused, not paid: " + what, refusedWords(decider, comment), false, nil
	case "failed":
		return "Not paid: " + what, "The payment did not go through and the bill is still to pay. Check that the balance covers the amount and the fee, then pay it again.", false, nil
	case "unknown":
		return "Not sure yet: " + what, "The bank has not said whether it was paid. Do not pay it again until you know.", false, nil
	}
	return "", "", false, nil
}

// paymentPage is where a payment run's payment is, and the notice group of
// a list (told once however many of its rows end together).
func paymentPage(ctx context.Context, tx pgx.Tx, run uuid.UUID, template string) (page, group string, err error) {
	switch template {
	case "pay-linked-bill":
		return "/bills", "", nil
	case "pay-person":
	default:
		return "", "", nil
	}
	var id uuid.UUID
	var batch *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id, batch_id FROM payments WHERE run_id = $1`, run).Scan(&id, &batch); err != nil {
		return "", "", err
	}
	if batch != nil {
		return "/payments/batches/" + batch.String(), "payment_batch:" + batch.String(), nil
	}
	return "/payments/" + id.String(), "", nil
}

// refusedWords say who refused a payment, and what they wrote.
func refusedWords(who, comment string) string {
	if who == "" {
		return sentence(comment, "Nobody approved it in time. Nothing was paid.")
	}
	if comment = strings.TrimSpace(comment); comment == "" {
		return who + " refused it. Nothing was paid."
	}
	return who + " refused it: " + sentence(comment, "")
}

// sentence is s ending as a sentence does, or other when it is empty.
func sentence(s, other string) string {
	if s = strings.TrimSpace(s); s == "" {
		return other
	}
	return strings.TrimRight(s, ". ") + "."
}

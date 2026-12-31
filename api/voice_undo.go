package api

// Undo on a record made by voice (docs/spec/voice.md §6, §7): the record's
// own undo, from its command. A sale is marked undone (its stock back, its
// takings reversed, a credit sale's debt voided); money entered is
// reversed; a debt is voided; a payment received is taken off the debts
// it paid and reversed; a stock change is put back by an adjustment. A
// record once paid against, matched or sent on is changed as any record
// is, not undone. The command stays, Undone, with its recording: it is
// why the record was undone.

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

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/stock"
)

// voiceUndoKinds are the records a voice command's Undo puts back.
var voiceUndoKinds = map[string]bool{"sale": true, "money": true, "debt": true, "debt_payment": true, "stock": true, "invoice": true,
	"school_payment": true}

// voiceUndoPerm is the right to undo each kind: the one that makes it.
var voiceUndoPerm = map[string]string{"sale": PermTableEdit, "stock": PermTableEdit, "money": PermInvoiceManage, "debt": PermInvoiceManage,
	"debt_payment": PermInvoiceManage, "invoice": PermInvoiceManage, "school_payment": PermSchoolManage}

// voiceUndoStates are the states a command's record is undone from: made
// (recorded, sent), or an invoice made and held, or not sent, or a reading
// that made a record and then failed or asked more (unsorted).
var voiceUndoStates = []string{"recorded", "sent", "held", "dont_send", "unsorted"}

// voiceCanUndoTx reports whether the record a command made can still be
// undone.
func (s *Server) voiceCanUndoTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, kind string, id uuid.UUID) (bool, error) {
	if kind == "sale" || kind == "stock" {
		// Counted since: the count has it already, and putting it back
		// would make the count wrong (VT4).
		if item, err := stock.CountedSinceTx(ctx, tx, tenant, id); err != nil || item != "" {
			return false, err
		}
	}
	switch kind {
	case "sale":
		_, can, err := stock.SaleUndoneTx(ctx, tx, tenant, id)
		if err != nil || !can {
			return false, err
		}
		var invoice, entry *uuid.UUID
		var status string
		if err := tx.QueryRow(ctx, `SELECT invoice_id, entry_id, status FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&invoice, &entry, &status); err != nil {
			return false, err
		}
		// A cash sale's takings are reversed with it: not once they were
		// changed since (Undo would be refused).
		if status == "recorded" && entry != nil {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2 AND e.source = 'entered' AND e.corrects IS NULL
				AND NOT EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = e.id))`, tenant, *entry).Scan(&ok); err != nil || !ok {
				return false, err
			}
		}
		if invoice == nil {
			return true, nil
		}
		if part, err := salePartPaid(ctx, tx, tenant, *invoice); err != nil {
			return false, err
		} else if part != nil {
			// The part paid with the sale goes with it, when nothing else
			// was paid since.
			x, err := s.Invoices.Get(ctx, tx, tenant, invoice.String())
			if err != nil || x.Status == "void" || x.Status == "paid" || x.PaidKobo != part.kobo {
				return false, err
			}
			return voiceEntryUndoable(ctx, tx, tenant, part.entry, true)
		}
		return s.voiceDebtUndoable(ctx, tx, tenant, *invoice)
	case "money":
		return voiceMoneyUndoable(ctx, tx, tenant, id)
	case "debt_payment":
		return voiceEntryUndoable(ctx, tx, tenant, id, true)
	case "debt":
		return s.voiceDebtUndoable(ctx, tx, tenant, id)
	case "invoice":
		// Not sent yet, nothing paid: an invoice sent is changed as any is.
		x, err := s.Invoices.Get(ctx, tx, tenant, id.String())
		if errors.Is(err, invoicing.ErrNotFound) {
			return false, nil
		}
		return err == nil && x.Status == "draft" && x.PaidKobo == 0, err
	case "stock":
		done, err := stock.MovementUndoneTx(ctx, tx, tenant, id)
		return !done, err
	case "school_payment":
		// Only while it waits for its second person (chat_school_words.go).
		return schoolPaymentUndoable(ctx, tx, tenant, id)
	}
	return false, nil
}

// voiceGoneTx reports whether the record a command made is already gone:
// undone, voided or corrected where it is kept, or no longer there. A
// reading again then has nothing to undo first.
func (s *Server) voiceGoneTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, kind string, id uuid.UUID) (bool, error) {
	switch kind {
	case "sale":
		var undone bool
		err := tx.QueryRow(ctx, `SELECT undone_at IS NOT NULL FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&undone)
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		return undone, err
	case "money", "debt_payment":
		var gone bool
		err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2)
			OR EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = $2)`, tenant, id).Scan(&gone)
		return gone, err
	case "debt", "invoice":
		x, err := s.Invoices.Get(ctx, tx, tenant, id.String())
		if errors.Is(err, invoicing.ErrNotFound) {
			return true, nil
		}
		return err == nil && x.Status == "void", err
	case "stock":
		return stock.MovementUndoneTx(ctx, tx, tenant, id)
	}
	return false, nil
}

// voiceDebtUndoable: a debt nothing has been paid on yet, not void.
func (s *Server) voiceDebtUndoable(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (bool, error) {
	x, err := s.Invoices.Get(ctx, tx, tenant, id.String())
	if errors.Is(err, invoicing.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return x.Status != "void" && x.Status != "paid" && x.PaidKobo == 0, nil
}

// voiceSaidAs is SQL for the reason money e was given as it was recorded
// (r): "sold 3 bags of rice for 90,000" where no stock is kept is money in
// for a sale. One given later, made a sale of stock, or sent back since, is
// not.
const voiceSaidAs = `r.tenant_id = e.tenant_id AND r.entry_id = e.id AND r.undoes IS NULL
	AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = r.id)
	AND r.sent_back_at IS NULL AND r.created_at < e.recorded_at + interval '1 minute'
	AND NOT EXISTS (SELECT 1 FROM stock_sales x WHERE x.tenant_id = e.tenant_id AND x.entry_id = e.id)`

// voiceMoneyUndoable: money entered and not changed since, that counts for
// nothing but what it was said to be as it was recorded.
func voiceMoneyUndoable(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (bool, error) {
	if ok, err := voiceEntryUndoable(ctx, tx, tenant, id, false); err != nil || ok {
		return ok, err
	}
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2 AND e.source = 'entered' AND e.corrects IS NULL
		AND NOT EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = e.id)
		AND NOT EXISTS (SELECT 1 FROM money_entry_customers m WHERE m.entry_id = e.id)
		AND taskiem_money_entry_counted(e.id) = (SELECT coalesce(sum(r.amount_kobo), 0) FROM money_entry_reasons r WHERE `+voiceSaidAs+`))`, tenant, id).Scan(&ok)
	return ok, err
}

// voiceEntryUndoable: money entered and not changed since; unless counted
// (a payment of debts, which Undo takes off them), counting for nothing.
func voiceEntryUndoable(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, counted bool) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2 AND e.source = 'entered' AND e.corrects IS NULL
		AND NOT EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = e.id)
		AND ($3 OR taskiem_money_entry_counted(e.id) = 0 AND NOT EXISTS (SELECT 1 FROM money_entry_customers m WHERE m.entry_id = e.id)))`,
		tenant, id, counted).Scan(&ok)
	if err != nil || !ok || !counted {
		return ok, err
	}
	// A payment of debts: none of it left over as the customer's credit
	// spent on another debt since (theirs, or a sibling's where a school
	// shares family credit), nor counted by hand to something else.
	var others bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM storefront_order_payments p WHERE p.tenant_id = $1 AND p.entry_id = $2 AND p.undoes IS NULL
		AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id))
		OR EXISTS (SELECT 1 FROM stock_sales x WHERE x.tenant_id = $1 AND x.entry_id = $2)
		OR EXISTS (SELECT 1 FROM customer_invoice_payments p WHERE p.tenant_id = $1 AND p.entry_id = $2 AND p.undoes IS NULL
		  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
		  AND (p.by = 'system:credit' OR p.created_at > (SELECT min(f.created_at) FROM customer_invoice_payments f WHERE f.tenant_id = $1 AND f.entry_id = $2)))`,
		tenant, id).Scan(&others)
	return !others, err
}

// saidByMistake is why a record a voice command made was undone.
const saidByMistake = "Undone: said by voice by mistake"

// voiceUndoTx undoes the record a command made, or a sale however it was
// recorded, in tx; why is kept with it.
func (s *Server) voiceUndoTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, kind string, id uuid.UUID, by, why string) error {
	can, err := s.voiceCanUndoTx(ctx, tx, tenant, kind, id)
	if err != nil {
		return err
	}
	if !can {
		return fmt.Errorf("%w: it was paid, matched, sent, counted or changed since; change it where it is kept", errConflict)
	}
	switch kind {
	case "sale":
		x, err := stock.UndoSaleTx(ctx, tx, tenant, id, by, s.moneyLog())
		if err != nil {
			return err
		}
		if x.InvoiceID != nil {
			part, err := salePartPaid(ctx, tx, tenant, *x.InvoiceID)
			if err != nil {
				return err
			}
			if part != nil {
				if err := s.debtPaymentUndoTx(ctx, tx, tenant, part.entry, by); err != nil {
					return err
				}
			}
			_, err = s.Invoices.Void(ctx, tx, tenant, x.InvoiceID.String(), why, by)
			return err
		}
		return err
	case "money":
		rows, err := tx.Query(ctx, `SELECT r.id FROM money_entries e JOIN money_entry_reasons r ON `+voiceSaidAs+` WHERE e.tenant_id = $1 AND e.id = $2`, tenant, id)
		if err != nil {
			return err
		}
		as, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, r := range as {
			if _, err := matching.UndoExplanationTx(ctx, tx, tenant, r, by, time.Now()); err != nil {
				return err
			}
		}
		_, err = s.moneyLog().UndoEnteredTx(ctx, tx, tenant, id, by, false)
		return err
	case "debt", "invoice":
		_, err := s.Invoices.Void(ctx, tx, tenant, id.String(), why, by)
		return err
	case "debt_payment":
		return s.debtPaymentUndoTx(ctx, tx, tenant, id, by)
	case "stock":
		return stock.UndoMovementTx(ctx, tx, tenant, id, by, why)
	case "school_payment":
		return schoolPaymentWithdrawTx(ctx, tx, tenant, id, by)
	}
	return fmt.Errorf("%w: nothing it made can be undone", errConflict)
}

// debtPaymentUndoTx takes a payment of debts off them, and out of the money.
func (s *Server) debtPaymentUndoTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string) error {
	rows, err := tx.Query(ctx, `SELECT p.invoice_id, p.id FROM customer_invoice_payments p
		WHERE p.tenant_id = $1 AND p.entry_id = $2 AND p.undoes IS NULL
		  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id) ORDER BY p.created_at`, tenant, id)
	if err != nil {
		return err
	}
	type paid struct{ invoice, payment uuid.UUID }
	parts, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (paid, error) {
		var p paid
		return p, r.Scan(&p.invoice, &p.payment)
	})
	if err != nil {
		return err
	}
	for _, p := range parts {
		if _, err := s.Invoices.UndoPayment(ctx, tx, tenant, p.invoice.String(), p.payment, by); err != nil {
			return err
		}
	}
	_, err = s.moneyLog().UndoEnteredTx(ctx, tx, tenant, id, by, true)
	return err
}

// salePartKey starts the reference of what was paid of a sale on credit
// when it was sold.
const salePartKey = "salepart:"

type salePart struct {
	entry uuid.UUID
	kobo  int64
}

// salePartPaid is what was paid of a sale's debt with the sale, still
// counted for it; nil for none.
func salePartPaid(ctx context.Context, tx pgx.Tx, tenant, invoice uuid.UUID) (*salePart, error) {
	var p salePart
	err := tx.QueryRow(ctx, `SELECT p.entry_id, p.amount_kobo FROM customer_invoice_payments p JOIN money_entries e ON e.tenant_id = p.tenant_id AND e.id = p.entry_id
		WHERE p.tenant_id = $1 AND p.invoice_id = $2 AND p.undoes IS NULL AND e.reference LIKE $3
		  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id) LIMIT 1`, tenant, invoice, salePartKey+"%").Scan(&p.entry, &p.kobo)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

// voiceUndoErr says why a record could not be undone, as a refusal (409).
func voiceUndoErr(err error) error {
	switch {
	case errors.Is(err, stock.ErrNotUndoable), errors.Is(err, moneylog.ErrNotUndoable):
		reason := err.Error()
		if i := strings.Index(reason, ": "); i >= 0 {
			reason = reason[i+2:]
		}
		return fmt.Errorf("%w: %s", errConflict, reason)
	case errors.Is(err, invoicing.ErrState):
		return fmt.Errorf("%w: the debt was paid since; change it where it is kept", errConflict)
	}
	return err
}

// voiceUndo is POST /v1/voice/commands/{id}/undo: the record it made put
// back; the command is Undone, its recording kept.
func (s *Server) voiceUndo(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := s.voiceSortable(r, tx, id, voiceUndoStates...); err != nil {
			return err
		}
		var kind *string
		var made *uuid.UUID
		if err := tx.QueryRow(r.Context(), `SELECT made_kind, made_id FROM voice_commands WHERE tenant_id = $1 AND id = $2`, p.TenantID, id).Scan(&kind, &made); err != nil {
			return err
		}
		if kind == nil || made == nil || !voiceUndoKinds[*kind] {
			return fmt.Errorf("%w: nothing it made can be undone here; change it where it is kept", errConflict)
		}
		if !p.Can(voiceUndoPerm[*kind]) {
			return fmt.Errorf("%w: your role can't undo this: ask someone who manages the business", errForbidden)
		}
		// Why it can't be, said as it is, not every reason there may be.
		if why, err := s.voiceWhyNotTx(r.Context(), tx, p.TenantID, voiceLast{id: id, state: "recorded", kind: *kind, made: made}, false); err != nil {
			return err
		} else if why != "" {
			return fmt.Errorf("%w: %s", errConflict, strings.ReplaceAll(why, " by voice", ""))
		}
		if err := voiceUndoErr(s.voiceUndoTx(r.Context(), tx, p.TenantID, *kind, *made, p.Actor(), saidByMistake)); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'undone', sorted_by = $3, sorted_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2 AND state = ANY ($4)`, p.TenantID, id, p.UserID, voiceUndoStates)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("%w: it changed meanwhile: look at it again", errConflict)
		}
		if err := s.voiceSayUndoneTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		return auditTx(r, tx, "voice.undo", id.String(), map[string]any{"made_kind": *kind, "made_id": made.String()})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceSayUndoneTx has an undone command's line say so: "Undone: 2 bags
// Rice, ₦90,000 in cash", not "Recorded" as it was.
func (s *Server) voiceSayUndoneTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) error {
	said, err := s.voiceSaidTx(ctx, tx, tenant, id)
	if err != nil {
		return err
	}
	line := voiceLineLead.ReplaceAllString(said.Line, "")
	if line == "" {
		line = "what this made is taken back"
	}
	said.Line, said.Reason, said.Question, said.Choices = "Undone: "+line, "", "", nil
	return s.voiceSetSaidTx(ctx, tx, tenant, id, said)
}

// voiceWithUndo sets can_undo on the commands that made a record still
// undoable.
func (s *Server) voiceWithUndo(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, vs []VoiceCommand) error {
	if err := voiceWithPaymentsTx(ctx, tx, vs); err != nil {
		return err
	}
	for i := range vs {
		v := &vs[i]
		if v.MadeID == nil || !voiceUndoKinds[v.MadeKind] || !slices.Contains(voiceUndoStates, v.State) {
			continue
		}
		can, err := s.voiceCanUndoTx(ctx, tx, tenant, v.MadeKind, *v.MadeID)
		if err != nil {
			return err
		}
		v.CanUndo = can
	}
	return nil
}

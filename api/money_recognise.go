package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/saved"
)

// Money in recognised on its own (docs/spec/money-in-not-for-an-invoice.md
// §4, §8.4, phase 4): the switch "Recognise my own money", the bank
// accounts that are ours, the payers' standing rules and the business's
// words for Other. Reading needs invoice.read; the switch, an account
// marked as ours and stopping a rule need an owner as well as
// invoice.manage (Q5: they decide future money); hiding words needs
// invoice.manage.

func (s *Server) moneyRecogniseRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/money/settings", s.getMoneyInSettings)
	r.With(manage, s.tenantWide).Put("/money/settings", s.putMoneyInSettings)
	r.With(read).Get("/money/own-accounts", s.listOwnAccounts)
	r.With(manage, s.tenantWide).Put("/money/own-accounts/{id}", s.markOwnAccount)
	r.With(read).Get("/money/in-rules", s.listInRules)
	r.With(manage, s.tenantWide).Delete("/money/in-rules/{id}", s.stopInRule)
	r.With(read).Get("/money/words", s.listMoneyWords)
	r.With(manage, s.tenantWide).Put("/money/words", s.hideMoneyWords)
}

// ownerOnly answers 403 for anyone but an owner of the business.
func ownerOnly(w http.ResponseWriter, r *http.Request, what string) bool {
	if principalFrom(r.Context()).HasRole("owner") {
		return true
	}
	writeErr(w, http.StatusForbidden, "Only an owner can "+what+".")
	return false
}

// moneyInSettings is GET and PUT /v1/money/settings.
type moneyInSettings struct {
	// Recognise is "Recognise my own money" (on by default).
	Recognise bool `json:"recognise"`
	// ShowMatchedFromKobo: money that matched an invoice or order by
	// itself shows in the Taskiem chat from this amount (₦50,000 to
	// start); money that needs an answer always shows
	// (chat_money_in_card.go).
	ShowMatchedFromKobo int64 `json:"show_matched_from_kobo"`
}

func (s *Server) getMoneyInSettings(w http.ResponseWriter, r *http.Request) {
	var out moneyInSettings
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		tenant := principalFrom(r.Context()).TenantID
		if out.Recognise, err = matching.RecogniseOn(r.Context(), tx, tenant); err != nil {
			return err
		}
		out.ShowMatchedFromKobo, err = ShowMatchedFrom(r.Context(), tx, tenant)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// putMoneyInSettings serves PUT /v1/money/settings {"recognise": bool,
// "show_matched_from_kobo": int}, either or both: owners only. Audited
// (money.recognise, money.show_matched_from).
func (s *Server) putMoneyInSettings(w http.ResponseWriter, r *http.Request) {
	if !ownerOnly(w, r, "change the money settings") {
		return
	}
	var req struct {
		Recognise           *bool  `json:"recognise"`
		ShowMatchedFromKobo *int64 `json:"show_matched_from_kobo"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Recognise == nil && req.ShowMatchedFromKobo == nil {
		writeErr(w, http.StatusBadRequest, "Say whether to recognise the business's own money (recognise true or false), or from what amount to show money that matched by itself (show_matched_from_kobo).")
		return
	}
	if v := req.ShowMatchedFromKobo; v != nil && (*v < 0 || *v > 100_000_000_000) {
		writeErr(w, http.StatusBadRequest, "The amount to show money that matched by itself from is ₦0 to ₦1,000,000,000.")
		return
	}
	p := principalFrom(r.Context())
	var out moneyInSettings
	if err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		if req.Recognise != nil {
			if err := matching.SetRecognise(ctx, tx, p.TenantID, *req.Recognise, p.Actor(), time.Now()); err != nil {
				return err
			}
			if err := auditTx(r, tx, "money.recognise", "money_in_settings", map[string]any{"recognise": *req.Recognise}); err != nil {
				return err
			}
		}
		if v := req.ShowMatchedFromKobo; v != nil {
			if _, err := tx.Exec(ctx, `INSERT INTO money_in_settings (tenant_id, show_matched_from_kobo, updated_by, updated_at) VALUES ($1, $2, $3, now())
				ON CONFLICT (tenant_id) DO UPDATE SET show_matched_from_kobo = $2, updated_by = $3, updated_at = now()`, p.TenantID, *v, p.Actor()); err != nil {
				return err
			}
			if err := auditTx(r, tx, "money.show_matched_from", "money_in_settings", map[string]any{"show_matched_from_kobo": *v}); err != nil {
				return err
			}
		}
		var err error
		if out.Recognise, err = matching.RecogniseOn(ctx, tx, p.TenantID); err != nil {
			return err
		}
		out.ShowMatchedFromKobo, err = ShowMatchedFrom(ctx, tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ownAccount is a business's saved bank account, ours or not.
type ownAccount struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Title string    `json:"title"`
	// Bank and Account are the bank's name and the number masked
	// ("GTBank ••6789" is bank_name and account).
	BankName string `json:"bank_name"`
	Account  string `json:"account"`
	// Ours is "This is our account": money from it is From our own
	// account, and payouts to it are paired with its statement's lines.
	Ours         bool       `json:"ours"`
	MarkedBy     string     `json:"marked_by,omitempty"`
	MarkedByName string     `json:"marked_by_name,omitempty"`
	MarkedAt     *time.Time `json:"marked_at,omitempty"`
}

// withdrawalAccount is the account the business withdraws to: always ours.
type withdrawalAccount struct {
	BankName string `json:"bank_name"`
	Account  string `json:"account"`
}

const ownAccountCols = `id, name, title, COALESCE(details->>'bank_name', ''), hint, ours, COALESCE(ours_by, ''), ours_at`

func scanOwnAccount(row pgx.Row) (ownAccount, error) {
	var a ownAccount
	var hint string
	err := row.Scan(&a.ID, &a.Name, &a.Title, &a.BankName, &hint, &a.Ours, &a.MarkedBy, &a.MarkedAt)
	// The hint is the bank's short name and the masked number.
	if i := lastSpace(hint); i >= 0 {
		a.Account = hint[i+1:]
	} else {
		a.Account = hint
	}
	if !a.Ours {
		a.MarkedBy, a.MarkedAt = "", nil
	}
	return a, err
}

func lastSpace(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ' ' {
			return i
		}
	}
	return -1
}

// listOwnAccounts serves GET /v1/money/own-accounts: the account the
// business withdraws to (ours by itself), and its saved bank accounts,
// each saying whether it is ours. Numbers masked.
func (s *Server) listOwnAccounts(w http.ResponseWriter, r *http.Request) {
	tenant := principalFrom(r.Context()).TenantID
	var withdrawal *withdrawalAccount
	list := []ownAccount{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var bank, number *string
		err := tx.QueryRow(r.Context(), `SELECT payout_bank_name, payout_account_number FROM receive_money WHERE tenant_id = $1`, tenant).Scan(&bank, &number)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if number != nil && *number != "" {
			withdrawal = &withdrawalAccount{BankName: deref(bank), Account: saved.Masked(*number)}
		}
		rows, err := tx.Query(r.Context(), `SELECT `+ownAccountCols+` FROM saved_objects WHERE tenant_id = $1 AND kind = 'bank_account' AND archived_at IS NULL
			ORDER BY ours DESC, title, id LIMIT 200`, tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			a, err := scanOwnAccount(rows)
			if err != nil {
				return err
			}
			list = append(list, a)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		// Names only once the rows are read: one connection runs one
		// query at a time.
		for i := range list {
			if list[i].MarkedBy != "" {
				list[i].MarkedByName = matching.ActorName(r.Context(), tx, tenant, list[i].MarkedBy)
			}
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"withdrawal": withdrawal, "accounts": list})
}

// markOwnAccount serves PUT /v1/money/own-accounts/{id} {"ours": bool}:
// "This is our account" on a saved bank account of the business, or not.
// Owners only; audited (money.own_account). New money from it is
// recognised from then on; money already in To match is only offered.
func (s *Server) markOwnAccount(w http.ResponseWriter, r *http.Request) {
	if !ownerOnly(w, r, "say which accounts are the business's own") {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var req struct {
		Ours *bool `json:"ours"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Ours == nil {
		writeErr(w, http.StatusBadRequest, "Say whether this is the business's own account: ours true or false.")
		return
	}
	p := principalFrom(r.Context())
	var a ownAccount
	err = s.tx(r, func(tx pgx.Tx) error {
		row := tx.QueryRow(r.Context(), `UPDATE saved_objects SET ours = $3, ours_by = CASE WHEN $3 THEN $4 END, ours_at = CASE WHEN $3 THEN now() END
			WHERE tenant_id = $1 AND id = $2 AND kind = 'bank_account' AND archived_at IS NULL RETURNING `+ownAccountCols, p.TenantID, id, *req.Ours, p.Actor())
		var err error
		if a, err = scanOwnAccount(row); err != nil {
			return err
		}
		if a.MarkedBy != "" {
			a.MarkedByName = matching.ActorName(r.Context(), tx, p.TenantID, a.MarkedBy)
		}
		action := "marked"
		if !*req.Ours {
			action = "unmarked"
		}
		return auditTx(r, tx, "money.own_account", id.String(), map[string]any{"action": action})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "No such saved bank account.")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// maskRule masks a rule's payer, as payers are shown unless revealed.
func maskRule(x *matching.InRule) {
	if x.Payer != pii.Erased {
		x.Payer = maskName(x.Payer)
	}
}

// listInRules serves GET /v1/money/in-rules: the payers' standing rules,
// newest first, each with how many payments it marked; stopped ones too
// with stopped=true. Payers masked unless reveal=true (pii.reveal).
func (s *Server) listInRules(w http.ResponseWriter, r *http.Request) {
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	stopped := r.URL.Query().Get("stopped") == "true"
	tenant := principalFrom(r.Context()).TenantID
	var list []matching.InRule
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if list, err = s.matcher().RulesTx(r.Context(), tx, tenant, stopped); err != nil || !reveal {
			return err
		}
		return auditTx(r, tx, "pii.reveal", "money_in_rules", nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !reveal {
		for i := range list {
			maskRule(&list[i])
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": list, "revealed": reveal})
}

// stopInRule serves DELETE /v1/money/in-rules/{id}: the rule stops
// marking money (what it marked stays, each with its Undo). Owners only;
// audited (money.in_rule).
func (s *Server) stopInRule(w http.ResponseWriter, r *http.Request) {
	if !ownerOnly(w, r, "stop treating a payer's money the same way every time") {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	p := principalFrom(r.Context())
	var x matching.InRule
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.matcher().StopRuleTx(r.Context(), tx, p.TenantID, id, p.Actor(), time.Now()); err != nil {
			return err
		}
		return auditTx(r, tx, "money.in_rule", id.String(), map[string]any{"action": "stopped", "reason": x.Reason, "by": x.By})
	})
	if explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	maskRule(&x)
	writeJSON(w, http.StatusOK, x)
}

// listMoneyWords serves GET /v1/money/words: the business's own words for
// Other, hidden ones too, most used first.
func (s *Server) listMoneyWords(w http.ResponseWriter, r *http.Request) {
	var list []matching.Word
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = matching.AllWords(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"words": list})
}

// hideMoneyWords serves PUT /v1/money/words {"words", "hidden"}: words
// hidden from the quick choices, or shown again. Audited (money.words).
func (s *Server) hideMoneyWords(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Words  string `json:"words"`
		Hidden *bool  `json:"hidden"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Hidden == nil {
		writeErr(w, http.StatusBadRequest, "Say whether to hide the words: hidden true or false.")
		return
	}
	var out matching.Word
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = matching.HideWords(r.Context(), tx, principalFrom(r.Context()).TenantID, req.Words, *req.Hidden); err != nil {
			return err
		}
		return auditTx(r, tx, "money.words", "money_in_words", map[string]any{"hidden": *req.Hidden})
	})
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

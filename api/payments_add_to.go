package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// "Add this account to @adeyemi?" (docs/spec/saved-smart-objects.md §13
// phase 4, "As built: phase 4", "Phase 4 review fixes"): once a payment
// to an account not saved is paid, and the bank's checked name for it
// names the person of one saved thing or Smarto of the payer's own (the
// business's for those who pay and manage its saved things; the person's
// own on You), the payment's card offers to add the account to
// it: a Smarto gains it as a part labelled by its bank (@adeyemi-opay); a
// single saved thing is grouped with it into a Smarto under its name, as
// grouping on a taken name does (§5.1). No is remembered for that thing
// and that account. Nothing new is shown: the account is the payer's own
// payment's, masked.

// addToOffer is the offer on a payment.
type addToOffer struct {
	Payment uuid.UUID         `json:"payment"`
	Into    savedSuggestThing `json:"into"`
	// Smart: Into is a Smarto already, and the account is added to it;
	// else the two are grouped under Into's name.
	Smart bool `json:"smart"`
	// Label and NewName: what the account is called in it ("Opay",
	// adeyemi-opay); HolderName: what Into is called once grouped
	// (adeyemi-gtb), for a single thing.
	Label      string `json:"label"`
	NewName    string `json:"new_name"`
	HolderName string `json:"holder_name,omitempty"`
	// Words and Sub say it: "Add this account to @adeyemi?", "As
	// @adeyemi-opay, beside Adeyemi's other things."
	Words string `json:"words"`
	Sub   string `json:"sub"`
}

// addToFound is an offer with what doing it needs.
type addToFound struct {
	offer addToOffer
	owner savedOwner
	x     payment
	// number is the account paid, in full (opened for the matching and
	// the saving, never shown); account its bank's code and last four.
	number  string
	account string
	// group is the group offer for the account under Into's name
	// (groupOfferTx): the names each takes.
	group map[string]any
}

// errAddToGone: the offer is not offered any more (answered, saved since,
// the payment no longer paid).
var errAddToGone = errors.New("payments: the add-to offer is gone")

// addToOwner is whose saved things a payment's account may be added to:
// the person's own on You; the business's for one who may pay and manage
// its saved things, and who prepared the payment or is an owner.
func addToOwner(p *Principal, x payment) (savedOwner, bool) {
	switch {
	case p == nil || p.UserID == uuid.Nil:
		return savedOwner{}, false
	case p.you:
		return savedOwner{person: p.UserID, by: p.UserID}, true
	case p.Can(PermMoneyPay) && p.Can(PermSavedManage) && (isOwnerOf(p) || x.PreparedBy == p.Actor()):
		return savedOwner{tenant: p.TenantID, by: p.UserID}, true
	}
	return savedOwner{}, false
}

// addToPaidOK says whether a payment is one to offer for: a transfer
// paid (never while it is on its way: it may fail) to a bank account
// typed or read, whose name the bank checked. Not a saved account, a
// rider, staff member or owner's own; not an order, invoice or share
// paid from the wallet on You (their one-time accounts are nobody's to
// keep), nor a wallet-to-wallet payment.
func addToPaidOK(x payment) bool {
	return (x.Kind == "" || x.Kind == "transfer") && x.SavedID == nil && x.RiderID == nil && x.StaffID == nil && !x.Personal &&
		x.Pays == nil && x.Route != "wallet" && x.toWallet == nil &&
		x.Status == "paid" && len(x.sealed) > 0 && x.AccountName != nil && strings.TrimSpace(*x.AccountName) != ""
}

// addToFind is the offer on payment id for p, nil for none; pgx.ErrNoRows
// when the payment is not one p may see.
func (s *Server) addToFind(ctx context.Context, p *Principal, id uuid.UUID) (*addToFound, error) {
	var f addToFound
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if f.x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND (NOT personal OR $2)`,
			id, slices.Contains(p.Roles, "owner"))); err != nil {
			return err
		}
		if !addToPaidOK(f.x) {
			return nil
		}
		v, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, f.x.sealed)
		f.number = fmt.Sprint(v)
		return err
	})
	if err != nil || !addToPaidOK(f.x) || f.number == "" {
		return nil, err
	}
	o, ok := addToOwner(p, f.x)
	if !ok {
		return nil, nil
	}
	f.owner = o
	f.account = f.x.bankCode + ":" + saved.Last4(f.number)
	found := false
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		var err error
		found, err = s.addToOfferTx(ctx, tx, &f)
		return err
	})
	if err != nil || !found {
		return nil, err
	}
	return &f, nil
}

// sameBank says whether a saved account's details are at the payment's
// bank: by code when both have one from the same list, else by name.
func sameBank(d map[string]any, x payment) bool {
	str := func(k string) string { v, _ := d[k].(string); return v }
	if code := str("bank_code"); code != "" && x.bankCode != "" && str("code_from") == x.provider {
		return code == x.bankCode
	}
	a, b := strings.ToLower(strings.TrimSpace(str("bank_name"))), strings.ToLower(strings.TrimSpace(x.BankName))
	if a == b {
		return a != "" || str("bank_code") == x.bankCode
	}
	ba := understanding.BankIn(a)
	return ba != "" && ba == understanding.BankIn(b)
}

// addToOfferTx reads the offer on f's payment in the owner's scope: false
// when there is none. Matched on the bank's checked name only (the founder's
// word, 6 December 2026): never the name it was typed or said by.
func (s *Server) addToOfferTx(ctx context.Context, tx pgx.Tx, f *addToFound) (bool, error) {
	o := f.owner
	// Saved already, under any name: the same number at the same bank
	// (one number at another bank is another account). Accounts kept in
	// a made-up kind's fields are not counted: they are a detail of
	// something else, not an account saved to pay by name.
	where, owner := ownerWhere(o)
	rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND kind = $2 AND details->>'last4' = $3`, owner, saved.KindBankAccount, saved.Last4(f.number))
	if err != nil {
		return false, err
	}
	same, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedRow, error) { return scanSaved(r) })
	if err != nil {
		return false, err
	}
	for _, x := range same {
		if !sameBank(x.Details, f.x) {
			continue
		}
		n, err := s.openSaved(ctx, tx, o, x.ID, x.Sealed)
		if err != nil {
			return false, err
		}
		if n == f.number {
			return false, nil
		}
	}
	things, byID, err := suggestThingsTx(ctx, tx, o)
	if err != nil {
		return false, err
	}
	var smarts, loose []saved.Thing
	for _, t := range things {
		if t.Kind != saved.KindSmart && (t.PartOf || !saved.Groupable(t.Kind)) {
			continue
		}
		if !saved.SamePerson(saved.Whose(t.Title, t.Name), *f.x.AccountName) {
			continue
		}
		if t.Kind == saved.KindSmart {
			smarts = append(smarts, t)
		} else {
			loose = append(loose, t)
		}
	}
	// One Smarto of theirs; else the one thing. Two that fit as well are
	// not guessed between (the Saved page offers to group them).
	var into *saved.Thing
	switch {
	case len(smarts) == 1:
		into = &smarts[0]
	case len(smarts) == 0 && len(loose) == 1:
		into = &loose[0]
	default:
		return false, nil
	}
	if into.Kind == saved.KindSmart {
		banks := 0
		for _, k := range into.PartKinds {
			if k == saved.KindBankAccount {
				banks++
			}
		}
		if banks >= saved.MaxPartsOfKind || len(into.PartKinds) >= saved.MaxParts {
			return false, nil
		}
	}
	no, err := s.addToSaidNoTx(ctx, tx, f, into.ID)
	if err != nil || no {
		return false, err
	}
	title := f.addTitle()
	offer, err := groupOfferTx(ctx, tx, o, into.Name, savedIn{Kind: saved.KindBankAccount, Title: &title, BankName: &f.x.BankName})
	if err != nil || offer == nil {
		return false, err
	}
	f.group = offer
	iid, _ := uuid.Parse(into.ID)
	f.offer = addToOffer{Payment: f.x.ID, Into: savedSuggestThing{ID: iid, Name: into.Name, Title: into.Title, Kind: into.Kind, Hint: byID[into.ID].hint},
		Smart: into.Kind == saved.KindSmart, Label: offer["new_label"].(string), NewName: offer["new_name"].(string)}
	f.offer.Words = "Add this account to @" + into.Name + "?"
	if f.offer.Smart {
		f.offer.Sub = "As @" + f.offer.NewName + ", beside " + into.Title + "'s other things."
	} else {
		f.offer.HolderName, _ = offer["holder_name"].(string)
		f.offer.Sub = "Both go under @" + into.Name + ": this account as @" + f.offer.NewName + ", the one saved now as @" + f.offer.HolderName + "."
	}
	return true, nil
}

// addToSaidNoTx says whether the owner said No to adding this account to
// the thing, to a Smarto it is in, or to a part of it (a No said to
// @musa stays once @musa is grouped). Each No holds the full number,
// sealed; a No from before holds only the bank's code and last four.
func (s *Server) addToSaidNoTx(ctx context.Context, tx pgx.Tx, f *addToFound, into string) (bool, error) {
	rows, err := tx.Query(ctx, `SELECT id, sealed FROM saved_dismissals WHERE what = 'add_account' AND account = $2
		AND (a = $1 OR a IN (SELECT part_id FROM saved_parts WHERE smart_id = $1) OR a IN (SELECT smart_id FROM saved_parts WHERE part_id = $1))`, into, f.account)
	if err != nil {
		return false, err
	}
	type no struct {
		id     uuid.UUID
		sealed map[string]any
	}
	nos, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (no, error) {
		var n no
		err := r.Scan(&n.id, &n.sealed)
		return n, err
	})
	if err != nil {
		return false, err
	}
	for _, n := range nos {
		if len(n.sealed) == 0 {
			return true, nil
		}
		num, err := s.openSaved(ctx, tx, f.owner, n.id, n.sealed)
		if err != nil {
			return false, err
		}
		if num == f.number {
			return true, nil
		}
	}
	return false, nil
}

// addTitle is the account's title once saved: the bank's checked name.
func (f addToFound) addTitle() string {
	t := strings.TrimSpace(*f.x.AccountName)
	if len([]rune(t)) > saved.MaxTitle {
		t = string([]rune(t)[:saved.MaxTitle])
	}
	return t
}

// addToDo answers the offer on payment id for p, all of it in one
// transaction under the owner's lock with the offer read again inside
// (two answers at once: the second is errAddToGone). Yes saves the
// account (a business's checked with its bank first, outside) and groups
// it; the Smarto with its parts, the account saved and its check's
// problem. No remembers it, the number sealed.
func (s *Server) addToDo(ctx context.Context, who savedWho, p *Principal, id uuid.UUID, yes bool) (*addToFound, savedView, savedRow, savedProblem, error) {
	f, err := s.addToFind(ctx, p, id)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && f == nil {
		return nil, savedView{}, savedRow{}, savedProblem{}, errAddToGone
	}
	if err != nil {
		return nil, savedView{}, savedRow{}, savedProblem{}, err
	}
	was := f.offer
	var acct saved.BankAccount
	var check *savedCheckResult
	var problem savedProblem
	if yes {
		in := savedIn{Kind: saved.KindBankAccount, BankName: &f.x.BankName, AccountNumber: &f.number}
		if f.x.bankCode != "" {
			code, from := f.x.bankCode, f.x.provider
			in.BankCode, in.CodeFrom = &code, &from
		}
		if acct, err = in.account(saved.BankAccount{}); err != nil {
			return f, savedView{}, savedRow{}, problem, err
		}
		if acct, err = s.settleBank(ctx, f.owner, acct); err != nil {
			return f, savedView{}, savedRow{}, problem, err
		}
		if check, problem, err = s.checkSavedAccountOf(ctx, f.owner, acct); err != nil {
			return f, savedView{}, savedRow{}, problem, err
		}
	}
	var v savedView
	var x savedRow
	o := f.owner
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		if err := lockSavedTx(ctx, tx, o); err != nil {
			return err
		}
		// Read again under the lock: answered, saved or grouped since.
		ok, err := s.addToOfferTx(ctx, tx, f)
		if err != nil {
			return err
		}
		if !ok || f.offer.Into.ID != was.Into.ID || f.offer.NewName != was.NewName {
			return errAddToGone
		}
		if !yes {
			did := uuid.Must(uuid.NewV7())
			sealed, err := s.sealSaved(ctx, tx, o, did, f.number)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO saved_dismissals (id, what, a, account, sealed, created_by) VALUES ($1, 'add_account', $2, $3, $4, $5)`,
				did, f.offer.Into.ID, f.account, sealed, nullable(o.by)); err != nil {
				return err
			}
			if o.mine() {
				return nil
			}
			return savedEventBy(ctx, tx, who, o, f.offer.Into.ID, "add_account_declined", map[string]any{"payment": f.x.ID.String()})
		}
		if x, err = s.insertSavedAccountTx(ctx, tx, who, o, uuid.Must(uuid.NewV7()), f.offer.NewName, f.addTitle(), acct, check, problem); err != nil {
			return err
		}
		if v, err = s.groupWithTx(ctx, tx, who, o, f.offer.Into.Name, f.group, x); err != nil {
			return err
		}
		// Where it came from, in the business's audit.
		if o.mine() {
			return nil
		}
		return savedEventBy(ctx, tx, who, o, x.ID, "added_from_payment", map[string]any{"payment": f.x.ID.String(), "into": f.offer.Into.Name})
	})
	return f, v, x, problem, err
}

// getAddToSaved is GET /v1/payments/{id}/add-to-saved and
// /v1/me/payments/{id}/add-to-saved: {offer}, {} for none.
func (s *Server) getAddToSaved(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	f, err := s.addToFind(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	out := map[string]any{}
	if f != nil {
		out["offer"] = f.offer
	}
	writeJSON(w, http.StatusOK, out)
}

// answerAddToSaved is POST /v1/payments/{id}/add-to-saved and
// /v1/me/payments/{id}/add-to-saved {answer: yes | no}: yes 201 {saved:
// the Smarto with its parts, added: the account saved}; no 204, not
// offered again for that account. 409 when it is not offered any more.
func (s *Server) answerAddToSaved(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Answer string `json:"answer"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Answer != "yes" && in.Answer != "no" {
		writeErr(w, http.StatusBadRequest, "Answer yes or no.")
		return
	}
	f, v, x, problem, err := s.addToDo(r.Context(), savedWhoOf(r), principalFrom(r.Context()), id, in.Answer == "yes")
	if errors.Is(err, errAddToGone) || errors.Is(err, errNothingNamed) {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "That is not offered any more: look again.", "code": "changed"})
		return
	}
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	if in.Answer == "no" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	out := map[string]any{"saved": v, "added": x.view(f.owner, true)}
	if problem.Words != "" {
		out["check_problem"] = problem.Words
	}
	writeJSON(w, http.StatusCreated, out)
}

// addToPrefix starts the offer's buttons in a chat: addto:yes:<payment>.
const addToPrefix = "addto:"

// addToButtons are the offer's Yes and No.
func addToButtons(l lang.Tag, payment uuid.UUID) []whatsapp.Button {
	return []whatsapp.Button{
		{ID: addToPrefix + "yes:" + payment.String(), Title: tr(l, "button.yes")},
		{ID: addToPrefix + "no:" + payment.String(), Title: tr(l, "button.no")},
	}
}

// addToForChat is the offer on a payment for the person told of it in a
// chat app; nil for none, or when it cannot be read just now (the
// payment's page offers it too).
func (s *Server) addToForChat(ctx context.Context, tenant, user, payment uuid.UUID) *addToOffer {
	p, err := s.principalOf(ctx, tenant, user)
	if err != nil {
		return nil
	}
	f, err := s.addToFind(ctx, p, payment)
	if err != nil {
		s.Logger.Warn("payments: the add-to offer", "payment", payment, "err", err)
		return nil
	}
	if f == nil {
		return nil
	}
	return &f.offer
}

// waAddToReply answers the offer's buttons in a chat; false when reply is
// none of them.
func (s *Server) waAddToReply(ctx context.Context, c *chat, reply string) (bool, error) {
	rest, ok := strings.CutPrefix(reply, addToPrefix)
	if !ok {
		return false, nil
	}
	answer, raw, _ := strings.Cut(rest, ":")
	id, err := uuid.Parse(raw)
	if err != nil || c.p == nil || (answer != "yes" && answer != "no") {
		return true, nil //nolint:nilerr // a button not ours to read: nothing to do
	}
	f, _, _, _, err := s.addToDo(ctx, savedWho{p: c.p, where: c.ch.Name()}, c.p, id, answer == "yes")
	if errors.Is(err, errAddToGone) || errors.Is(err, errNothingNamed) {
		return true, c.say(ctx, s, c.t("wa.pay.add_to.gone"))
	}
	if err != nil {
		if words, ok := smartWords(err); ok {
			return true, c.say(ctx, s, words)
		}
		if errors.Is(err, saved.ErrInvalid) {
			return true, c.say(ctx, s, saved.Plain(err))
		}
		return true, err
	}
	if answer == "no" {
		return true, c.say(ctx, s, c.t("wa.pay.add_to.no"))
	}
	return true, c.say(ctx, s, c.t("wa.pay.add_to.done", "name", f.offer.Into.Name, "new_name", f.offer.NewName))
}

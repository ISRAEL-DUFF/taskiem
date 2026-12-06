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
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// "Add this account to @adeyemi?" (docs/spec/saved-smart-objects.md §13
// phase 4, "As built: phase 4"): once a payment to an account not saved
// has gone (sending or paid), and the bank's name for it, or the name it
// was paid by, names the person of one saved thing or Smarto of the
// payer's own (the business's for those who manage its saved things; the
// person's own on You), the payment's card offers to add the account to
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
	offer   addToOffer
	owner   savedOwner
	x       payment
	number  string
	account string
}

// addToOwner is whose saved things a payment's account may be added to:
// the person's own on You; the business's for one who manages them.
func addToOwner(p *Principal) (savedOwner, bool) {
	switch {
	case p == nil || p.UserID == uuid.Nil:
		return savedOwner{}, false
	case p.you:
		return savedOwner{person: p.UserID, by: p.UserID}, true
	case p.Can(PermSavedManage):
		return savedOwner{tenant: p.TenantID, by: p.UserID}, true
	}
	return savedOwner{}, false
}

// addToPaidOK says whether a payment is one to offer for: to an account
// typed or read (not saved, no rider, staff member or owner's own), gone
// to the bank.
func addToPaidOK(x payment) bool {
	return (x.Kind == "" || x.Kind == "transfer") && x.SavedID == nil && x.RiderID == nil && x.StaffID == nil && !x.Personal &&
		(x.Status == "sending" || x.Status == "paid") && len(x.sealed) > 0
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
	o, ok := addToOwner(p)
	if !ok {
		return nil, nil
	}
	f.owner = o
	f.account = f.x.bankCode + ":" + saved.Last4(f.number)
	paidTo := []string{}
	if f.x.AccountName != nil {
		paidTo = append(paidTo, *f.x.AccountName)
	}
	if t := strings.TrimSpace(f.x.Payee); t != "" && !strings.HasPrefix(t, "Account ") {
		paidTo = append(paidTo, t)
	}
	var into *saved.Thing
	var hint string
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		// Saved already, under any name: nothing to add.
		where, owner := ownerWhere(o)
		rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND kind = $2 AND details->>'last4' = $3`, owner, saved.KindBankAccount, saved.Last4(f.number))
		if err != nil {
			return err
		}
		same, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedRow, error) { return scanSaved(r) })
		if err != nil {
			return err
		}
		for _, x := range same {
			n, err := s.openSaved(ctx, tx, o, x.ID, x.Sealed)
			if err != nil {
				return err
			}
			if n == f.number {
				return nil
			}
		}
		things, byID, err := suggestThingsTx(ctx, tx, o)
		if err != nil {
			return err
		}
		var smarts, loose []saved.Thing
		for _, t := range things {
			if t.Kind != saved.KindSmart && (t.PartOf || !saved.Groupable(t.Kind)) {
				continue
			}
			key := saved.Whose(t.Title, t.Name)
			match := false
			for _, w := range paidTo {
				match = match || saved.SamePerson(key, w)
			}
			if !match {
				continue
			}
			if t.Kind == saved.KindSmart {
				smarts = append(smarts, t)
			} else {
				loose = append(loose, t)
			}
		}
		// One Smarto of theirs; else the one thing. Two that fit as well
		// are not guessed between (the Saved page offers to group them).
		switch {
		case len(smarts) == 1:
			into = &smarts[0]
		case len(smarts) == 0 && len(loose) == 1:
			into = &loose[0]
		default:
			return nil
		}
		if into.Kind == saved.KindSmart {
			banks := 0
			for _, k := range into.PartKinds {
				if k == saved.KindBankAccount {
					banks++
				}
			}
			if banks >= saved.MaxPartsOfKind || len(into.PartKinds) >= saved.MaxParts {
				into = nil
				return nil
			}
		}
		hint = byID[into.ID].hint
		var no bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM saved_dismissals WHERE what = 'add_account' AND a = $1 AND account = $2)`, into.ID, f.account).Scan(&no); err != nil {
			return err
		}
		if no {
			into = nil
		}
		return nil
	})
	if err != nil || into == nil {
		return nil, err
	}
	title := f.addTitle()
	offer, err := s.groupOffer(ctx, o, into.Name, savedIn{Kind: saved.KindBankAccount, Title: &title, BankName: &f.x.BankName})
	if err != nil || offer == nil {
		return nil, err
	}
	iid, _ := uuid.Parse(into.ID)
	f.offer = addToOffer{Payment: f.x.ID, Into: savedSuggestThing{ID: iid, Name: into.Name, Title: into.Title, Kind: into.Kind, Hint: hint},
		Smart: into.Kind == saved.KindSmart, Label: offer["new_label"].(string), NewName: offer["new_name"].(string)}
	f.offer.Words = "Add this account to @" + into.Name + "?"
	if f.offer.Smart {
		f.offer.Sub = "As @" + f.offer.NewName + ", beside " + into.Title + "'s other things."
	} else {
		f.offer.HolderName, _ = offer["holder_name"].(string)
		f.offer.Sub = "Both go under @" + into.Name + ": this account as @" + f.offer.NewName + ", the one saved now as @" + f.offer.HolderName + "."
	}
	return &f, nil
}

// addTitle is the account's title once saved: the bank's name for it,
// else the name it was paid by.
func (f addToFound) addTitle() string {
	if f.x.AccountName != nil && strings.TrimSpace(*f.x.AccountName) != "" {
		return strings.TrimSpace(*f.x.AccountName)
	}
	return strings.TrimSpace(f.x.Payee)
}

// addToDo answers the offer: yes adds the account (the Smarto with its
// parts, and the account saved); no remembers it. Nothing for no offer.
func (s *Server) addToDo(ctx context.Context, who savedWho, f *addToFound, yes bool) (savedView, savedRow, error) {
	if !yes {
		err := s.savedTx(ctx, f.owner, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO saved_dismissals (what, a, account, created_by) VALUES ('add_account', $1, $2, $3) ON CONFLICT DO NOTHING`,
				f.offer.Into.ID, f.account, nullable(f.owner.by))
			if err != nil || f.owner.mine() {
				return err
			}
			return savedEventBy(ctx, tx, who, f.owner, f.offer.Into.ID, "add_account_declined", map[string]any{"payment": f.x.ID.String()})
		})
		return savedView{}, savedRow{}, err
	}
	title := f.addTitle()
	if len([]rune(title)) > saved.MaxTitle {
		title = string([]rune(title)[:saved.MaxTitle])
	}
	in := savedIn{Kind: saved.KindBankAccount, Title: &title, BankName: &f.x.BankName, AccountNumber: &f.number}
	if f.x.bankCode != "" {
		code, from := f.x.bankCode, f.x.provider
		in.BankCode, in.CodeFrom = &code, &from
	}
	v, x, _, err := s.groupUnder(ctx, who, f.owner, f.offer.Into.Name, in)
	if err != nil {
		return v, x, err
	}
	// Where it came from, in the business's audit.
	if !f.owner.mine() {
		err = s.savedTx(ctx, f.owner, func(tx pgx.Tx) error {
			return savedEventBy(ctx, tx, who, f.owner, x.ID, "added_from_payment", map[string]any{"payment": f.x.ID.String(), "into": f.offer.Into.Name})
		})
	}
	return v, x, err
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
	f, err := s.addToFind(r.Context(), principalFrom(r.Context()), id)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if f == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "That is not offered any more: look again.", "code": "changed"})
		return
	}
	v, x, err := s.addToDo(r.Context(), savedWhoOf(r), f, in.Answer == "yes")
	if errors.Is(err, errNothingNamed) {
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
	writeJSON(w, http.StatusCreated, map[string]any{"saved": v, "added": x.view(f.owner, true)})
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
	f, err := s.addToFind(ctx, c.p, id)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && f == nil {
		return true, c.say(ctx, s, c.t("wa.pay.add_to.gone"))
	}
	if err != nil {
		return true, err
	}
	if _, _, err := s.addToDo(ctx, savedWho{p: c.p, where: c.ch.Name()}, f, answer == "yes"); err != nil {
		if words, ok := smartWords(err); ok {
			return true, c.say(ctx, s, words)
		}
		if errors.Is(err, saved.ErrInvalid) {
			return true, c.say(ctx, s, saved.Plain(err))
		}
		if errors.Is(err, errNothingNamed) {
			return true, c.say(ctx, s, c.t("wa.pay.add_to.gone"))
		}
		return true, err
	}
	if answer == "no" {
		return true, c.say(ctx, s, c.t("wa.pay.add_to.no"))
	}
	return true, c.say(ctx, s, c.t("wa.pay.add_to.done", "name", f.offer.Into.Name, "new_name", f.offer.NewName))
}

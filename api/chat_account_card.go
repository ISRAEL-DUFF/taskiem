package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/text/unicode/norm"

	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/saved"
)

// The account card of the Taskiem chat (decided with the founder on 10
// December 2026): account details sent alone (payments_pasted.go), their
// name checked with the bank, are a card in the business's Taskiem chat on
// the web and in the app, instead of the words WhatsApp and Telegram keep
// ("That is FRANCIS OBI's account (GTBank ••6789). To pay, send how much
// and what for …"). The card shows the bank's name for the account, the
// bank and the number's last four, with Pay (the Pay sheet filled with the
// account: GET /v1/taskiem-chat/accounts/{id}) and "Save as @francis"
// (POST /v1/taskiem-chat/accounts/{id}/save, as POST /v1/saved keeps an
// account); saved, the card says so, with how to pay by its name.
//
// The account number is never on the card as the chat shows it: the card
// keeps it sealed as the business's saved accounts keep theirs (the PII
// store, category account_number), inside the history row (itself sealed
// under its member), and the history gives the card without it. Only the
// card's own person opens it, through the two routes.

// accountCard is the account card as the history keeps it.
type accountCard struct {
	// Name is the bank's name for the account (checked with the bank).
	Name string `json:"name"`
	// Bank is the bank's short name (GTBank), Account the number masked
	// (••6789).
	Bank    string `json:"bank"`
	Account string `json:"account"`
	// SaveAs is the name offered for Save as: the holder's first name,
	// made free of the business's saved things when the card was made.
	SaveAs string `json:"save_as"`
	// State is read or saved; SavedName the @name it was saved under.
	State     string `json:"state"`
	SavedName string `json:"saved_name,omitempty"`
	// SavingSince, while a Save is under way: a second Save meanwhile is
	// refused rather than saving the account twice (saveAccountCard).
	SavingSince *time.Time `json:"saving_since,omitempty"`
	// Kept, never shown: the bank as the message gave it, its code, and
	// the number sealed (pii, account_number).
	BankName string         `json:"bank_name,omitempty"`
	BankCode string         `json:"bank_code,omitempty"`
	CodeFrom string         `json:"code_from,omitempty"`
	Sealed   map[string]any `json:"sealed,omitempty"`
}

// accountCardView is the card as the chat shows it: no bank code, no
// sealed number.
type accountCardView struct {
	Name      string `json:"name"`
	Bank      string `json:"bank"`
	Account   string `json:"account"`
	SaveAs    string `json:"save_as"`
	State     string `json:"state"`
	SavedName string `json:"saved_name,omitempty"`
}

func (c accountCard) view() accountCardView {
	return accountCardView{Name: c.Name, Bank: c.Bank, Account: c.Account, SaveAs: c.SaveAs, State: c.State, SavedName: c.SavedName}
}

// accountCardShown is a history row's text as the chat gives it: an
// account card without what it keeps (chat_history.go).
func accountCardShown(kind, text string) string {
	if kind != "account_read" {
		return text
	}
	var c accountCard
	if json.Unmarshal([]byte(text), &c) != nil {
		return text
	}
	b, _ := json.Marshal(c.view())
	return string(b)
}

// sayAccountCard shows the account read from a message as a card in the
// business's Taskiem chat; false, having shown nothing, when the card
// could not be kept (the caller then says the words).
func (s *Server) sayAccountCard(ctx context.Context, c *chat, acct saved.BankAccount, name, saveAs string) (bool, error) {
	card := accountCard{Name: name, Bank: saved.ShortBank(acct.BankName), Account: saved.Masked(acct.AccountNumber), SaveAs: saveAs, State: "read",
		BankName: acct.BankName, BankCode: acct.BankCode, CodeFrom: acct.CodeFrom}
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		card.Sealed, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "account_number", acct.AccountNumber)
		return err
	}); err != nil {
		return false, err
	}
	b, _ := json.Marshal(card)
	id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, "web", false, "account_read", string(b), nil)
	if id == uuid.Nil {
		return false, nil
	}
	if c.note != "" {
		note := c.note
		c.note = ""
		if err := s.waSay(ctx, c.ch, c.addr, c.tenant.Name, note); err != nil {
			return true, err
		}
	}
	if live := liveOf(ctx); live != nil && live.user == c.p.UserID {
		shown, _ := json.Marshal(card.view())
		live.add(TaskiemMessage{ID: id, Channel: "web", Kind: "account_read", Text: string(shown), CreatedAt: time.Now().UTC()})
	}
	return true, nil
}

// nameTitles are words before a name that are not the name: "Mr", "Chief".
var nameTitles = map[string]bool{"mr": true, "mrs": true, "ms": true, "miss": true, "dr": true, "chief": true, "alhaji": true, "alhaja": true,
	"engr": true, "prof": true, "pastor": true, "rev": true, "barr": true, "hon": true, "sir": true, "madam": true, "mallam": true, "mal": true}

// holderWords are a holder's name's words, small letters, titles left out.
func holderWords(holder string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(holder, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		w = strings.ToLower(w)
		if len(out) == 0 && nameTitles[strings.TrimSuffix(w, ".")] {
			continue
		}
		out = append(out, w)
	}
	return out
}

// accountSaveName is the name an account is offered under in Saved: the
// holder's first name ("FRANCIS OBI": francis); when the business has it
// already, the first name and the surname's initial (francis-o), then a
// number (francis2 …); "payee" when the name gives none. taken says
// whether a name is used.
func accountSaveName(holder string, taken func(string) bool) string {
	words := holderWords(holder)
	first := ""
	if len(words) > 0 {
		// Accents off, as Saved makes a name from a title ("Ọlá": ola).
		if n := saved.NameFor(words[0]); n != "" && strings.Trim(n, "0123456789-") != "" {
			first = n
		}
	}
	if first == "" {
		first = "payee"
	}
	if taken == nil || !taken(first) {
		return first
	}
	if len(words) > 1 {
		if i := initialOf(words[len(words)-1]); i != "" {
			if n, err := saved.Name(first + "-" + i); err == nil && !taken(n) {
				return n
			}
		}
	}
	for i := 2; i < 100; i++ {
		if n, err := saved.Name(first + strconv.Itoa(i)); err == nil && !taken(n) {
			return n
		}
	}
	return first
}

// initialOf is a word's first letter or digit, accents off ("Ìfẹ́": i);
// "" when it has none in ASCII.
func initialOf(word string) string {
	for _, r := range norm.NFD.String(strings.ToLower(word)) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return string(r)
		}
		if !unicode.Is(unicode.Mn, r) {
			return ""
		}
	}
	return ""
}

// savedNamesTx are the names the owner's saved things use.
func savedNamesTx(ctx context.Context, tx pgx.Tx, o savedOwner) (map[string]bool, error) {
	where, who := ownerWhere(o)
	rows, err := tx.Query(ctx, `SELECT name FROM saved_objects WHERE `+where, who)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out, nil
}

// --- the routes (chat_history.go taskiemChatRoutes) ---

// accountCardOf is the person's own account card id, locked when lock, and
// its number opened.
func (s *Server) accountCardOf(ctx context.Context, tx pgx.Tx, p *Principal, id uuid.UUID, lock bool) (accountCard, string, error) {
	var card accountCard
	q := `SELECT body FROM chat_history WHERE id = $1 AND tenant_id = $2 AND user_id = $3 AND kind = 'account_read' AND expires_at > now()`
	if lock {
		q += ` FOR UPDATE`
	}
	var env map[string]any
	if err := tx.QueryRow(ctx, q, id, p.TenantID, p.UserID).Scan(&env); err != nil {
		return card, "", err
	}
	v, err := openText(ctx, s.Store.PII, tx, p.TenantID, env)
	if errors.Is(err, pii.ErrErased) {
		return card, "", pgx.ErrNoRows
	}
	if err != nil {
		return card, "", err
	}
	if text, _ := v.(string); json.Unmarshal([]byte(text), &card) != nil || len(card.Sealed) == 0 {
		return card, "", pgx.ErrNoRows // not a card
	}
	n, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, card.Sealed)
	if errors.Is(err, pii.ErrErased) {
		return card, "", pgx.ErrNoRows
	}
	if err != nil {
		return card, "", err
	}
	number, _ := n.(string)
	return card, number, nil
}

func accountCardID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, pgx.ErrNoRows
	}
	return id, nil
}

// getAccountCard serves GET /v1/taskiem-chat/accounts/{id}: the person's
// own account card's account, for the Pay sheet to be filled with (as
// POST /v1/payments/read answers): the number, the bank and its code, and
// the bank's name for it. Nothing is paid.
func (s *Server) getAccountCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	id, err := accountCardID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var card accountCard
	var number string
	if err := s.tx(r, func(tx pgx.Tx) error {
		card, number, err = s.accountCardOf(ctx, tx, p, id, false)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	out := map[string]any{"found": true, "account_number": number, "bank_name": card.BankName, "name": card.Name}
	if card.BankCode != "" {
		out["bank_code"] = card.BankCode
	}
	if card.SavedName != "" {
		out["payee"] = card.SavedName
	}
	writeJSON(w, http.StatusOK, out)
}

// errAccountSaved answers a second Save.
var errAccountSaved = fmt.Errorf("%w: that account is saved already", errConflict)

// accountSaveClaim is how long a Save under way holds the card: past it
// (the server stopped part way), the card may be saved again.
const accountSaveClaim = time.Minute

// claimAccountCard marks the card as being saved, or refuses: saved
// already, or a Save of it under way. undo hands it back after a failed
// save.
func (s *Server) claimAccountCard(ctx context.Context, tx pgx.Tx, p *Principal, id uuid.UUID, undo bool) (accountCard, string, error) {
	card, number, err := s.accountCardOf(ctx, tx, p, id, true)
	if err != nil {
		return card, number, err
	}
	if undo {
		card.SavingSince = nil
	} else {
		if card.State == "saved" || card.SavingSince != nil && time.Since(*card.SavingSince) < accountSaveClaim {
			return card, number, errAccountSaved
		}
		now := time.Now().UTC()
		card.SavingSince = &now
	}
	b, _ := json.Marshal(card)
	sealed, err := s.sealMemberText(ctx, tx, p.TenantID, p.UserID, string(b))
	if err != nil {
		return card, number, err
	}
	_, err = tx.Exec(ctx, `UPDATE chat_history SET body = $2 WHERE id = $1 AND tenant_id = $3`, id, sealed, p.TenantID)
	return card, number, err
}

// saveAccountCard serves POST /v1/taskiem-chat/accounts/{id}/save {name}:
// the person's own account card's account kept in the business's saved
// things under name, as POST /v1/saved keeps one (the bank checks the
// name; 409 when the name is taken), once; the card then says it is saved.
func (s *Server) saveAccountCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil {
		s.fail(w, r, errForbidden)
		return
	}
	id, err := accountCardID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	o, err := savedOwnerOf(r, false)
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	var card accountCard
	var number string
	// Claimed first, under the row's lock: a second tap waits, then finds
	// it saved (or being saved) rather than saving it again.
	if err := s.tx(r, func(tx pgx.Tx) error {
		card, number, err = s.claimAccountCard(ctx, tx, p, id, false)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	kept := false
	defer func() {
		if kept {
			return
		}
		if err := s.tx(r, func(tx pgx.Tx) error {
			_, _, err := s.claimAccountCard(ctx, tx, p, id, true)
			return err
		}); err != nil {
			s.Logger.Warn("chat: the account card's save", "tenant", p.TenantID, "err", err)
		}
	}()
	title := strings.TrimSpace(card.Name)
	if title == "" {
		title = card.Bank + " " + card.Account
	}
	bank, code, from := card.BankName, card.BankCode, card.CodeFrom
	sv := savedIn{Name: &in.Name, Title: &title, Kind: saved.KindBankAccount, BankName: &bank, AccountNumber: &number}
	if code != "" && from != "" {
		sv.BankCode, sv.CodeFrom = &code, &from
	}
	x, problem, err := s.addSavedNew(ctx, savedWhoOf(r), o, sv)
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		now, _, err := s.accountCardOf(ctx, tx, p, id, true)
		if err != nil {
			return err
		}
		now.State, now.SavedName, now.SavingSince = "saved", x.Name, nil
		card = now
		b, _ := json.Marshal(now)
		sealed, err := s.sealMemberText(ctx, tx, p.TenantID, p.UserID, string(b))
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE chat_history SET body = $2 WHERE id = $1 AND tenant_id = $3`, id, sealed, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	kept = true
	out := map[string]any{"card": card.view(), "saved": x.view(o, true)}
	if problem.Words != "" {
		out["check_problem"] = problem.Words
	}
	writeJSON(w, http.StatusOK, out)
}

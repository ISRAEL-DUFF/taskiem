package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/understanding"
)

// Paying from a message (paying people, phase 2): account details in a
// message ("0123456789 GTBank Chidi Okeke", "Acct: 0123456789, Access,
// send 45k") are read for a payment by the understanding engine
// (engine/understanding, docs/spec/understanding.md): the number, the bank
// and its code in the payments account's list (or the banks it can be
// at), the amount when the words say one, the name they give and what it
// is for; how sure the reading is and what it lacks; and whether the
// business paid that account before, so a chip already paid says so. When
// the rules are unsure of a message that looks like a payment, the model
// may be asked (masked and redacted, within the plan's AI and the
// business's budget), and its answer is checked again by the rules.
// Nothing is prepared: the Pay sheet opens filled in, and the person
// confirms.

type payReading struct {
	Found         bool       `json:"found"`
	AccountNumber string     `json:"account_number,omitempty"`
	BankName      string     `json:"bank_name,omitempty"`
	BankCode      string     `json:"bank_code,omitempty"`
	AmountKobo    int64      `json:"amount_kobo,omitempty"`
	Name          string     `json:"name,omitempty"`
	Likely        []bankItem `json:"likely,omitempty"`
	// Purpose is what the message says the payment is for ("rent").
	Purpose string `json:"purpose,omitempty"`
	// PayFor is the Pay sheet's choice of what it is for that Purpose
	// names ("stock bought" for "for stock"), when it names one.
	PayFor string `json:"pay_for,omitempty"`
	// Confidence is how sure the reading is (0 to 1); Missing the needed
	// values it lacks (bank); Unsure those read with doubt (a misspelt bank
	// as close to two); ReadBy "rules" or "rules+model".
	Confidence float64  `json:"confidence,omitempty"`
	Missing    []string `json:"missing,omitempty"`
	Unsure     []string `json:"unsure,omitempty"`
	ReadBy     string   `json:"read_by,omitempty"`
	// Paid: the business's last payment to this account, when it made one.
	Paid *payReadPaid `json:"paid,omitempty"`
	// Payee: the business's saved account with this number, by its name
	// (staff pay saved accounts only).
	Payee string `json:"payee,omitempty"`
}

type payReadPaid struct {
	ID         uuid.UUID `json:"id"`
	AmountKobo int64     `json:"amount_kobo"`
	Status     string    `json:"status"`
	At         time.Time `json:"at"`
}

// readPayment is POST /v1/payments/read {text}: what a message says to pay.
func (s *Server) readPayment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in struct {
		Text string `json:"text"`
		// From is "photo" for text the phone read from a photo: letters
		// read in place of digits are put right first.
		From string `json:"from"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.limiter("pay-read:"+principalFrom(ctx).Actor(), time.Minute/30, 30).Allow() {
		s.payFail(w, r, refusePay(http.StatusTooManyRequests, "too_many", "Too many messages read just now: wait a minute."))
		return
	}
	in.Text = understanding.Cut(in.Text)
	seen := in.Text
	// After the limit and the cut: only what is read is put right.
	if in.From == "photo" {
		in.Text = saved.PhotoText(in.Text)
	}
	p := principalFrom(ctx)
	tenant := p.TenantID
	an := understanding.Read(in.Text, understanding.Options{})
	rd := an.Fill(understanding.PayAccount)
	if !rd.Found && !rd.AskModel {
		writeJSON(w, http.StatusOK, payReading{})
		return
	}
	// The payments account's banks: read again with them, so a bank only
	// it lists is found and the bank read carries its code.
	var rl *invoicing.Rail
	var banks []map[string]any
	if x, err := s.payRail(ctx, tenant); err == nil && x != nil {
		rl = x
		if b, err := s.savedBanks(ctx, tenant, *rl); err == nil {
			banks = b
			var listed []understanding.ListedBank
			for _, it := range bankItems(b) {
				listed = append(listed, understanding.ListedBank{Name: it.Name, Code: it.Code})
			}
			an = understanding.Read(in.Text, understanding.Options{Banks: listed})
			rd = an.Fill(understanding.PayAccount)
		}
	}
	if rd.AskModel {
		rd = s.payReadModel(ctx, p, an, rd)
	}
	number := rd.Get("account_number")
	if !rd.Found || number == "" {
		writeJSON(w, http.StatusOK, payReading{})
		return
	}
	bank := rd.Values["bank"]
	out := payReading{Found: true, AccountNumber: number, BankName: bank.Value, AmountKobo: rd.Values["amount"].Kobo, Name: rd.Get("name"),
		Purpose: rd.Get("purpose"), Confidence: rd.Confidence, Missing: rd.Missing, Unsure: rd.Unsure, ReadBy: rd.By}
	// A wallet's account read from the phone written beside it ("Palmpay
	// 08031234567"): likely, not sure, so the sheet asks to check it.
	// So is a photo's whose digits were written apart, or read as letters.
	if (rd.Values["account_number"].How == "wallet" || in.From == "photo" && saved.PhotoGuessed(seen, number)) && !slices.Contains(out.Unsure, "account_number") {
		out.Unsure = append(slices.Clone(out.Unsure), "account_number")
	}
	// The Pay sheet's "What is it for?", when the words name one of its
	// choices ("for stock" is stock bought); never "other" by itself.
	if out.Purpose != "" {
		if p, _, _ := readPurpose(out.Purpose); p != "other" {
			out.PayFor = paymentPurposeWords(p)
		}
	}
	if bank.Listed != "" {
		out.BankName, out.BankCode = bank.Listed, bank.Code
	}
	if rl != nil && banks != nil {
		if items, err := s.rankBanks(ctx, tenant, banks, number); err == nil {
			if out.BankName != "" && out.BankCode == "" {
				if m, ok := matchBank(items, out.BankName); ok {
					out.BankName, out.BankCode = m.Name, m.Code
				}
			}
			if out.BankCode == "" {
				// A bank in doubt: the banks it may be, first.
				for _, other := range bank.Others {
					if m, ok := matchBank(items, other); ok && len(out.Likely) < 5 {
						m.Likely = true
						out.Likely = append(out.Likely, m)
					}
				}
				for _, it := range items {
					if it.Likely && len(out.Likely) < 5 && !slices.ContainsFunc(out.Likely, func(x bankItem) bool { return x.Code == it.Code }) {
						out.Likely = append(out.Likely, it)
					}
				}
			}
		}
	}
	// Saved already: the business's saved account with this number (a few
	// times an hour for those who may not see saved numbers).
	o := savedOwner{tenant: tenant, by: principalFrom(ctx).UserID}
	if err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		if !s.mayMatchSaved(principalFrom(ctx)) {
			return nil
		}
		where, who := ownerWhere(o)
		rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND kind = $2 AND details->>'last4' = $3`, who, saved.KindBankAccount, saved.Last4(number))
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedRow, error) { return scanSaved(r) })
		if err != nil {
			return err
		}
		for _, x := range list {
			n, err := s.openSaved(ctx, tx, o, x.ID, x.Sealed)
			if err != nil {
				return err
			}
			if n == number {
				out.Payee = x.Name
				return nil
			}
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// Paid before: the newest payment to this number (by its last four,
	// then opened to be sure).
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// An owner's own payments are theirs to see; one waiting for the
		// owner's OK is not paid.
		rows, err := tx.Query(ctx, `SELECT id, amount_kobo, status, COALESCE(confirmed_at, created_at), account_sealed FROM payments
			WHERE tenant_id = $1 AND last4 = $2 AND status IN ('sending', 'paid', 'unknown') AND (NOT personal OR $3)
			ORDER BY created_at DESC LIMIT 20`, tenant, saved.Last4(number), slices.Contains(principalFrom(ctx).Roles, "owner"))
		if err != nil {
			return err
		}
		type row struct {
			p      payReadPaid
			sealed map[string]any
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.p.ID, &x.p.AmountKobo, &x.p.Status, &x.p.At, &x.sealed)
		})
		if err != nil {
			return err
		}
		for _, x := range list {
			v, err := s.Store.PII.OpenTx(ctx, tx, tenant, x.sealed)
			if err != nil {
				return err
			}
			if strings.TrimSpace(toString(v)) == number {
				p := x.p
				out.Paid = &p
				return nil
			}
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func toString(v any) string {
	s, _ := v.(string)
	return s
}

// payDigitRun is a run of digits, maybe spaced or dashed.
var payDigitRun = regexp.MustCompile(`\d(?:[\s-]?\d){5,15}`)

// wholeDigitRuns are the runs of digits in s (payDigitRun) that are not
// stuck to a letter or to more digits on either side: "0123 456 789",
// never "2611305566" of "FT2611305566".
func wholeDigitRuns(s string) []string {
	var out []string
	for _, m := range payDigitRun.FindAllStringIndex(s, -1) {
		before, _ := utf8.DecodeLastRuneInString(s[:m[0]])
		after, _ := utf8.DecodeRuneInString(s[m[1]:])
		if m[0] > 0 && (unicode.IsLetter(before) || unicode.IsDigit(before)) || m[1] < len(s) && (unicode.IsLetter(after) || unicode.IsDigit(after)) {
			continue
		}
		out = append(out, s[m[0]:m[1]])
	}
	return out
}

// readPayAmount is the amount a message says to pay, in kobo (0: none, or
// not clear which), as the understanding engine reads it: the account
// number (however it was spaced) and phone numbers set aside; one amount
// said as money, or the one after pay, send or transfer.
func readPayAmount(text, number string) int64 {
	return understanding.AmountIn(text, number)
}

// payReadModelPerHour bounds how many messages one person has the model
// read an hour.
const payReadModelPerHour = 20

// payReadModel asks the model about a message the rules are unsure of,
// within the plan's AI feature, the business's budget and the person's
// hourly limit, and keeps what its answer, checked by the rules, adds.
// The rules' reading stands whenever the model cannot be asked or answers
// nothing usable. The call is recorded without the words.
func (s *Server) payReadModel(ctx context.Context, p *Principal, an *understanding.Analysis, rd understanding.Reading) understanding.Reading {
	model := s.chatModel()
	if model == nil || s.Billing.Require(ctx, p.TenantID, billing.FeatureAI) != nil {
		return rd
	}
	if limit, used, err := s.aiBudget(ctx, p.TenantID); err != nil || limit > 0 && used >= limit {
		return rd
	}
	if !s.limiter("pay-read-model:"+p.Actor(), time.Hour/payReadModelPerHour, payReadModelPerHour).Allow() {
		return rd
	}
	req, _ := an.ModelRequest(understanding.PayAccount, 0)
	release, err := s.reserveAI(ctx, p.TenantID, "understanding", req.Estimate(), chatAIReservation)
	if err != nil {
		return rd
	}
	defer release()
	ask, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	got, resp, err := (&understanding.Helper{Provider: model}).Ask(ask, an, understanding.PayAccount, rd)
	outcome, errText := "valid", ""
	switch {
	case errors.Is(err, understanding.ErrUnusable):
		outcome = "unparseable"
	case err != nil:
		outcome, errText = "error", err.Error()
	case len(got.Refused) > 0:
		outcome = "refused"
	case got.By == rd.By:
		outcome = "unknown"
	}
	s.recordModelCallFor(ctx, p.TenantID, p.Actor(), "understanding", "understanding", model, resp, outcome, errText)
	if err != nil {
		if !errors.Is(err, understanding.ErrUnusable) && !errors.Is(err, ai.ErrNotConfigured) && !errors.Is(err, context.Canceled) {
			s.Logger.Warn("payments: asking the model about a message", "err", err)
		}
		return rd
	}
	return got
}

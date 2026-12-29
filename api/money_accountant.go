package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	netmail "net/mail"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/moneyreport"
)

// Your accountant, in Money's settings (the weekly money card, decided
// with the founder on 10 December 2026): a name and an email, saved once
// per business, with the files to send them: the statement (the money
// log as a PDF), the money log, the invoices and the accounting journal
// (CSV), the first three by default. Send to my accountant (the weekly
// card's button) emails the chosen files of a period to that address as
// attachments, made as GET /v1/money/exports makes them: customers'
// names are never in them (the invoices export without reveal; the log
// and the statement never name a payer). Nothing is sent without a press.
//
// Reading and sending need invoice.read, as the exports do; saving needs
// invoice.manage, as Money's other settings. Sends are limited per person
// (a few a minute) and per business (moneyAccountantDaily a day), and
// each is kept (money_accountant_sends) and audited.

// accountantFiles are the files that can be sent, in the order they are
// listed and attached.
var accountantFiles = []string{"statement", "log", "invoices", "journal"}

// accountantDefault are the files chosen before any are saved.
var accountantDefault = []string{"statement", "log", "invoices"}

// moneyAccountantDaily is how many times a business may email its
// accountant in a day.
const moneyAccountantDaily = 10

// moneyAccountantDays is the longest period one send carries.
const moneyAccountantDays = 31

// moneyAccountant is GET and PUT /v1/money/accountant.
type moneyAccountant struct {
	Name  string   `json:"name"`
	Email string   `json:"email"`
	Files []string `json:"files"`
	// Saved says a name and an email were saved (false: none yet, and
	// Files the defaults).
	Saved bool `json:"saved"`
}

func (s *Server) moneyAccountantRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/money/accountant", s.getMoneyAccountant)
	r.With(manage, s.tenantWide).Put("/money/accountant", s.putMoneyAccountant)
	r.With(manage, s.tenantWide).Delete("/money/accountant", s.deleteMoneyAccountant)
	r.With(read).Post("/money/accountant/send", s.sendMoneyAccountant)
}

func accountantOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (moneyAccountant, error) {
	out := moneyAccountant{Files: accountantDefault}
	err := tx.QueryRow(ctx, `SELECT name, email, files FROM money_accountants WHERE tenant_id = $1`, tenant).Scan(&out.Name, &out.Email, &out.Files)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	out.Saved = err == nil
	return out, err
}

func (s *Server) getMoneyAccountant(w http.ResponseWriter, r *http.Request) {
	var out moneyAccountant
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		out, err = accountantOf(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// cleanAccountant checks what is saved: a name, an email that is one
// address, and at least one of the files (each once, in their order).
func cleanAccountant(in moneyAccountant) (moneyAccountant, error) {
	out := moneyAccountant{Name: strings.Join(strings.Fields(in.Name), " "), Email: strings.TrimSpace(in.Email), Saved: true}
	if out.Name == "" || len([]rune(out.Name)) > 100 {
		return out, fmt.Errorf("%w: write your accountant's name (at most 100 characters)", errBadRequest)
	}
	a, err := netmail.ParseAddress(out.Email)
	at := strings.LastIndex(out.Email, "@")
	if err != nil || a.Address != out.Email || len(out.Email) > 254 || at < 1 || !strings.Contains(out.Email[at+1:], ".") {
		return out, fmt.Errorf("%w: write your accountant's email, like bola@example.com", errBadRequest)
	}
	for _, f := range in.Files {
		if !slices.Contains(accountantFiles, f) {
			return out, fmt.Errorf("%w: the files are statement, log, invoices and journal", errBadRequest)
		}
	}
	for _, f := range accountantFiles {
		if slices.Contains(in.Files, f) {
			out.Files = append(out.Files, f)
		}
	}
	if len(out.Files) == 0 {
		return out, fmt.Errorf("%w: choose at least one file to send", errBadRequest)
	}
	return out, nil
}

// putMoneyAccountant serves PUT /v1/money/accountant {name, email, files}.
// Audited (money.accountant), with the email's domain only.
func (s *Server) putMoneyAccountant(w http.ResponseWriter, r *http.Request) {
	var in moneyAccountant
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := cleanAccountant(in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO money_accountants (tenant_id, name, email, files, updated_by) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (tenant_id) DO UPDATE SET name = excluded.name, email = excluded.email, files = excluded.files, updated_by = excluded.updated_by, updated_at = now()`,
			p.TenantID, out.Name, out.Email, out.Files, nilUser(p.UserID)); err != nil {
			return err
		}
		return auditTx(r, tx, "money.accountant", "money", map[string]any{"email_domain": emailDomain(out.Email), "files": out.Files})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// deleteMoneyAccountant serves DELETE /v1/money/accountant: none is saved
// any more, so nothing can be sent. What was sent before stays kept. Audited.
func (s *Server) deleteMoneyAccountant(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM money_accountants WHERE tenant_id = $1`, p.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "money.accountant_removed", "money", nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// nilUser is a person's id, or nil for a key with no person.
func nilUser(u uuid.UUID) *uuid.UUID {
	if u == uuid.Nil {
		return nil
	}
	return &u
}

// accountantFileWords is a file as the email lists it.
var accountantFileWords = map[string]string{
	"statement": "Statement (PDF)", "log": "Money log (CSV)", "invoices": "Invoices (CSV)", "journal": "Accounting journal (CSV)",
}

// accountantAttachment makes one of the files of a period, as GET
// /v1/money/exports makes it, never with customers' names.
func accountantAttachment(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, kind string, from, to time.Time) (alerts.Attachment, error) {
	stem := fmt.Sprintf("%s-to-%s", from.Format("2006-01-02"), to.AddDate(0, 0, -1).Format("2006-01-02"))
	var buf bytes.Buffer
	switch kind {
	case "statement":
		f := moneyreport.Filter{From: &from, To: &to}
		business, totals, rows, err := statementOf(ctx, tx, tenant, f)
		if err != nil {
			return alerts.Attachment{}, err
		}
		out, err := renderMoneyStatement(business, nil, from, to, moneyreport.Filter{}, totals, rows, time.Now())
		return alerts.Attachment{Name: "statement-" + stem + ".pdf", Type: "application/pdf", Data: out}, err
	case "log":
		if err := moneyreport.ExportLogOf(ctx, tx, tenant, from, to, moneyreport.Filter{}, &buf); err != nil {
			return alerts.Attachment{}, err
		}
	case "invoices":
		if err := moneyreport.ExportInvoices(ctx, tx, tenant, from, to, nil, &buf); err != nil {
			return alerts.Attachment{}, err
		}
	case "journal":
		if err := moneyreport.ExportJournal(ctx, tx, tenant, from, to, &buf); err != nil {
			return alerts.Attachment{}, err
		}
	default:
		return alerts.Attachment{}, fmt.Errorf("%w: no such file", errBadRequest)
	}
	return alerts.Attachment{Name: kind + "-" + stem + ".csv", Type: "text/csv; charset=utf-8", Data: buf.Bytes()}, nil
}

// accountantSendIn is POST /v1/money/accountant/send's body: the period
// (Lagos days, to inclusive), the weekly card's week.
type accountantSendIn struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// accountantSent is what a send answers: who it went to, the files, and
// the diary line the Taskiem chat shows.
type accountantSent struct {
	Name     string           `json:"name"`
	Email    string           `json:"email"`
	Files    []string         `json:"files"`
	Messages []TaskiemMessage `json:"messages"`
}

// accountantEmail is the email's subject and words.
func accountantEmail(business, sender, accountant string, from, to time.Time, files []string) (string, string) {
	last := to.AddDate(0, 0, -1)
	period := weekWords(from, last) + " " + last.Format("2006")
	var b strings.Builder
	fmt.Fprintf(&b, "Hello %s,\n\n", accountant)
	who := business
	if sender != "" {
		who = sender + " of " + business
	}
	fmt.Fprintf(&b, "%s sent you the business's money for %s, attached:\n\n", who, period)
	for _, f := range files {
		fmt.Fprintf(&b, "- %s\n", accountantFileWords[f])
	}
	b.WriteString("\nCustomers' names are left out of the invoices. The bank's own words on a payment may still name who paid. Times are Lagos time.\n")
	if sender != "" {
		fmt.Fprintf(&b, "\nReply to this email to answer %s.\n", sender)
	}
	b.WriteString("\nSent with Taskiem.\n")
	return fmt.Sprintf("%s: money for %s", business, period), b.String()
}

// sendMoneyAccountant serves POST /v1/money/accountant/send {from, to}:
// the saved accountant's chosen files of the period, emailed as
// attachments from Taskiem's address in the business's name, with
// Reply-To the person who sent them. Kept and audited
// (money.accountant_sent); the Taskiem chat gets the diary line "Sent the
// week's money to <name>".
func (s *Server) sendMoneyAccountant(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil {
		s.fail(w, r, errNoPerson)
		return
	}
	var in accountantSendIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	from, err1 := moneyreport.ParseDay(in.From)
	last, err2 := moneyreport.ParseDay(in.To)
	if err1 != nil || err2 != nil || last.Before(from) {
		s.fail(w, r, fmt.Errorf("%w: from and to are days like 2026-12-01, to on or after from", errBadRequest))
		return
	}
	to := last.AddDate(0, 0, 1)
	if to.Sub(from) > moneyAccountantDays*24*time.Hour {
		s.fail(w, r, fmt.Errorf("%w: send at most %d days at a time", errBadRequest, moneyAccountantDays))
		return
	}
	if s.Alerts == nil || s.Alerts.Mailer == nil || s.Alerts.From == "" {
		s.fail(w, r, fmt.Errorf("%w: Taskiem cannot send email yet", errConflict))
		return
	}
	if !s.limiter("money-accountant:"+p.UserID.String(), 20*time.Second, 3).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Wait a moment before sending again.")
		return
	}
	var acc moneyAccountant
	var business, sender, senderEmail string
	var files []alerts.Attachment
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if acc, err = accountantOf(ctx, tx, p.TenantID); err != nil {
			return err
		}
		if !acc.Saved {
			return fmt.Errorf("%w: save your accountant's name and email first", errConflict)
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM money_accountant_sends WHERE tenant_id = $1 AND sent_at > now() - interval '1 day'`, p.TenantID).Scan(&n); err != nil {
			return err
		}
		if n >= moneyAccountantDaily {
			return errAccountantDaily
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&business); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(name, ''), COALESCE(email, '') FROM users WHERE id = $1`, p.UserID).Scan(&sender, &senderEmail); err != nil {
			return err
		}
		for _, f := range acc.Files {
			a, err := accountantAttachment(ctx, tx, p.TenantID, f, from, to)
			if err != nil {
				return err
			}
			files = append(files, a)
		}
		return nil
	}); err != nil {
		if errors.Is(err, errAccountantDaily) {
			writeErr(w, http.StatusTooManyRequests, fmt.Sprintf("Your business emailed its accountant %d times today. Try again tomorrow.", moneyAccountantDaily))
			return
		}
		s.fail(w, r, badFilter(err))
		return
	}
	subject, body := accountantEmail(business, sender, acc.Name, from, to, acc.Files)
	fromAddr := (&netmail.Address{Name: business + " via Taskiem", Address: alerts.Address(s.Alerts.From)}).String()
	to2 := (&netmail.Address{Name: acc.Name, Address: acc.Email}).String()
	id := uuid.Must(uuid.NewV7())
	msg := alerts.BuildEmailWith(alerts.Mail{From: fromAddr, To: []string{to2}, ReplyTo: senderEmail, Subject: subject, Body: body, ID: "accountant-" + id.String(), Files: files})
	if err := s.Alerts.Mailer.Send(ctx, alerts.Address(s.Alerts.From), []string{acc.Email}, msg); err != nil {
		s.Logger.Warn("money: emailing the accountant", "tenant", p.TenantID, "err", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "The email could not be sent. Try again in a moment.", "code": "provider"})
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO money_accountant_sends (id, tenant_id, user_id, email, period_from, period_to, files) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			id, p.TenantID, p.UserID, acc.Email, from.Format("2006-01-02"), last.Format("2006-01-02"), acc.Files); err != nil {
			return err
		}
		return auditTx(r, tx, "money.accountant_sent", "money", map[string]any{"email_domain": emailDomain(acc.Email), "files": acc.Files,
			"from": from.Format("2006-01-02"), "to": last.Format("2006-01-02")})
	}); err != nil {
		// Sent: what is kept of it failing does not unsay it.
		s.Logger.Warn("money: keeping an email to the accountant", "tenant", p.TenantID, "err", err)
	}
	out := accountantSent{Name: acc.Name, Email: acc.Email, Files: acc.Files, Messages: []TaskiemMessage{}}
	words := "Sent the week's money to " + acc.Name
	if did := s.keepHistory(ctx, p.TenantID, p.UserID, "web", false, "diary", words, nil); did != uuid.Nil {
		out.Messages = append(out.Messages, TaskiemMessage{ID: did, Channel: "web", Kind: "diary", Text: words, CreatedAt: time.Now().UTC()})
	}
	writeJSON(w, http.StatusOK, out)
}

// errAccountantDaily is a business past its sends for the day.
var errAccountantDaily = errors.New("money: the accountant was emailed enough today")

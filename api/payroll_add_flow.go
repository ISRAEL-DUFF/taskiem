package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The WhatsApp Add someone form (taskiem_payroll_add, engine/whatsapp's
// flows_payroll.go): "add musa to payroll" in a WhatsApp thread, where
// Flows are set up, sends the form, filled in from the staff member when
// there is one. The data endpoint answers each screen: the person and
// their pay checked as Team checks them, then the bank and the account
// number checked and named by the bank, then Save adds them to Payrolla
// through addEmployee, as the person the form was sent to, who must
// still be allowed (payroll.prepare), with the form's token as its key.
// What was typed waits sealed in the Flow's row between screens and is
// forgotten on Save; the chat's history says only "Sent the form", and
// the thread is then told "Added Musa Bello — Access Bank ••2222".

// payrollAddState is what the form has taken so far, sealed in its row.
type payrollAddState struct {
	Person      *whatsapp.AddPerson `json:"person,omitempty"`
	BankCode    string              `json:"bank_code,omitempty"`
	Account     string              `json:"account,omitempty"`
	AccountName string              `json:"account_name,omitempty"`
}

// waSendPayrollAddFlow sends the Add someone form, when Flows are set up;
// false leaves it to the link.
func (s *Server) waSendPayrollAddFlow(ctx context.Context, c *chat, staff, name string) (bool, error) {
	if c.wa == nil || c.wa.Config.FlowKey == nil {
		return false, nil
	}
	title := c.t("payroll.staff.add_title", "name", name)
	form := whatsapp.AddPersonForm(title, s.payrollAddPrefill(ctx, c.tenant.ID, c.p, staff, name), "")
	tok, hash := whatsapp.NewFlowToken(c.tenant.ID)
	raw, _ := json.Marshal(map[string]any{"title": title, "staff": staff, "name": name})
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		// One form at a time: an earlier one, and what it holds, goes.
		if _, err := tx.Exec(ctx, `DELETE FROM whatsapp_flows WHERE tenant_id = $1 AND user_id = $2 AND kind = 'payroll_add'`, c.tenant.ID, c.p.UserID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO whatsapp_flows (token_hash, tenant_id, kind, number, phone_number_id, user_id, data, expires_at)
			VALUES ($1, $2, 'payroll_add', $3, $4, $5, $6, now() + $7::interval)`, hash, c.tenant.ID, c.addr, c.wa.Config.PhoneNumberID, c.p.UserID, raw, waPendingTTL.String())
		return err
	}); err != nil {
		return false, err
	}
	_, err := c.wa.Client.SendFlow(ctx, c.addr, whatsapp.FlowMessage{Flow: whatsapp.FlowPayrollAdd, Token: tok, CTA: c.t("payroll.staff.add_cta"),
		Screen: whatsapp.ScreenAddPerson, Data: form,
		Body: c.wa.Prefix(c.tenant.Name) + c.t("payroll.staff.add_flow", "name", whatsapp.SafeText(name), "cta", c.t("payroll.staff.add_cta"))})
	if err != nil {
		// Not delivered (the Flow not published, an old app, the window):
		// the link instead.
		s.Logger.Warn("whatsapp: sending the Add someone form", "err", err)
		s.waDropFlow(ctx, c.tenant.ID, hex.EncodeToString(hash))
		return false, nil
	}
	return true, nil
}

// payrollAddPrefill is the PERSON screen as it opens: from the staff
// member (their name, email and chat number), or the name said split in
// two; today as the start date; pension taken.
func (s *Server) payrollAddPrefill(ctx context.Context, tenant uuid.UUID, p *Principal, staff, name string) whatsapp.AddPerson {
	v := whatsapp.AddPerson{Start: time.Now().In(lagos()).Format("2006-01-02"), Pensionable: true}
	full := name
	if user, err := uuid.Parse(staff); err == nil {
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			people, err := staffPeopleTx(ctx, tx, p, user, func(n string) string { return n })
			if err == nil && len(people) == 1 {
				full, v.Email, v.Phone = people[0].Name, emailOrNone(people[0].Email), people[0].Phone
			}
			return err
		})
	}
	words := strings.Fields(full)
	if len(words) > 1 {
		v.First, v.Last = strings.Join(words[:len(words)-1], " "), words[len(words)-1]
	} else {
		v.First = strings.TrimSpace(full)
	}
	return v
}

// addInOf is the PERSON screen as the Add someone form's body: the pay
// read in naira ("300000", "300,000", "300k"). A problem in words when
// an amount cannot be read.
func addInOf(v whatsapp.AddPerson) (addEmployeeIn, string) {
	in := addEmployeeIn{FirstName: v.First, LastName: v.Last, Phone: v.Phone, Email: v.Email, StartDate: v.Start, Department: v.Department}
	gross, ok := payrollAmount(v.Gross)
	if !ok {
		return in, "Give their monthly pay."
	}
	pay := &teamPayIn{GrossKobo: gross, Pensionable: &v.Pensionable}
	for _, part := range []struct {
		dst *int64
		v   string
	}{{&pay.BasicKobo, v.Basic}, {&pay.HousingKobo, v.Housing}, {&pay.TransportKobo, v.Transport}} {
		if strings.TrimSpace(part.v) == "" {
			continue
		}
		k, ok := payrollAmount(part.v)
		if !ok {
			return in, "Basic, housing and transport are amounts, like 150,000."
		}
		*part.dst = k
	}
	in.Pay = pay
	return in, ""
}

// formRefusal is a refusal's words for a form.
func formRefusal(err error) string {
	var pr payRefused
	if errors.As(err, &pr) {
		return pr.msg
	}
	return "Something went wrong; try again."
}

// payrollAddState opens what the form has taken so far.
func (s *Server) payrollAddStateOf(ctx context.Context, row flowRow) (payrollAddState, error) {
	var st payrollAddState
	env, _ := row.data["sealed"].(map[string]any)
	if env == nil {
		return st, nil
	}
	var v any
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{row.tenant}, func(tx pgx.Tx) error {
		var err error
		v, err = s.Store.PII.OpenTx(ctx, tx, row.tenant, env)
		return err
	}); err != nil {
		return st, err
	}
	text, _ := v.(string)
	return st, json.Unmarshal([]byte(text), &st)
}

// keepPayrollAddState seals what the form has taken in its row.
func (s *Server) keepPayrollAddState(ctx context.Context, row flowRow, st payrollAddState) error {
	raw, _ := json.Marshal(st)
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{row.tenant}, func(tx pgx.Tx) error {
		env, err := s.Store.PII.SealTx(ctx, tx, row.tenant, "account_number", string(raw))
		if err != nil {
			return err
		}
		data := map[string]any{"title": row.data["title"], "staff": row.data["staff"], "name": row.data["name"], "sealed": env}
		b, _ := json.Marshal(data)
		_, err = tx.Exec(ctx, `UPDATE whatsapp_flows SET data = $3, updated_at = now() WHERE token_hash = $1 AND tenant_id = $2 AND status = 'open'`, row.hash, row.tenant, b)
		return err
	})
}

// payrollBankOptions are the banks as the form's list.
func payrollBankOptions() []whatsapp.FlowOption {
	banks := payrollBankList()
	out := make([]whatsapp.FlowOption, len(banks))
	for i, b := range banks {
		out[i] = whatsapp.FlowOption{ID: b.Code, Title: b.Name}
	}
	return out
}

// addPayWords is a pay line: "₦300,000 a month from 1 December 2026".
func addPayWords(in addEmployeeIn) string {
	return invoicing.Naira(in.Pay.GrossKobo) + " a month from " + payDateWords(in.StartDate)
}

// waFlowPayrollAdd answers the Add someone form's screens.
func (s *Server) waFlowPayrollAdd(ctx context.Context, row flowRow, req whatsapp.FlowRequest) any {
	title, _ := row.data["title"].(string)
	staff, _ := row.data["staff"].(string)
	name, _ := row.data["name"].(string)
	person := func(v whatsapp.AddPerson, problem string) any {
		return flowScreen(whatsapp.ScreenAddPerson, whatsapp.AddPersonForm(title, v, problem))
	}
	if row.user == nil {
		return person(whatsapp.AddPerson{}, "This form is no longer valid.")
	}
	p, err := s.principalOf(ctx, row.tenant, *row.user)
	if err != nil || !p.Can(PermPayrollPrepare) {
		const m = "You can no longer add people to payroll in this business."
		if err := s.setFlow(ctx, row, "refused", map[string]any{"outcome": m}); err != nil {
			s.Logger.Error("whatsapp: closing the Add someone form", "err", err)
		}
		return person(whatsapp.AddPerson{}, m)
	}
	st, err := s.payrollAddStateOf(ctx, row)
	if err != nil {
		s.Logger.Error("whatsapp: reading the Add someone form", "err", err)
		return person(whatsapp.AddPerson{}, "Something went wrong; try again.")
	}
	if req.Action != "data_exchange" {
		if st.Person != nil {
			return person(*st.Person, "")
		}
		return person(s.payrollAddPrefill(ctx, row.tenant, p, staff, name), "")
	}
	bankScreen := func(in addEmployeeIn, bank, problem string) any {
		who := strings.TrimSpace(in.FirstName+" "+in.LastName) + " · " + addPayWords(in)
		return flowScreen(whatsapp.ScreenAddBank, whatsapp.AddBankForm(title, who, payrollBankOptions(), bank, problem))
	}
	switch req.Screen {
	case whatsapp.ScreenAddPerson:
		v := whatsapp.AddPersonValues(req.Data)
		in, problem := addInOf(v)
		if problem == "" {
			if _, err := in.person(); err != nil {
				problem = formRefusal(err)
			}
		}
		if problem != "" {
			return person(v, problem)
		}
		st.Person = &v
		if err := s.keepPayrollAddState(ctx, row, st); err != nil {
			s.Logger.Error("whatsapp: keeping the Add someone form", "err", err)
			return person(v, "Something went wrong; try again.")
		}
		return bankScreen(in, st.BankCode, "")
	case whatsapp.ScreenAddBank, whatsapp.ScreenAddConfirm:
	default:
		return person(whatsapp.AddPerson{}, "")
	}
	if st.Person == nil {
		return person(s.payrollAddPrefill(ctx, row.tenant, p, staff, name), "Start again: the person's details were lost.")
	}
	in, _ := addInOf(*st.Person)
	if req.Screen == whatsapp.ScreenAddBank {
		code, acct := whatsapp.AddBankValues(req.Data)
		b, err := bankIn{BankCode: code, AccountNumber: acct}.clean()
		if err != nil {
			return bankScreen(in, code, formRefusal(err))
		}
		accountName, checked, err := s.payrollAccountName(ctx, row.tenant, b)
		var pr payRefused
		switch {
		case errors.As(err, &pr):
			return bankScreen(in, code, pr.msg)
		case err != nil:
			// The bank could not be asked now: Payrolla checks it on saving.
			// Not logged with its error, which could name the account.
			s.Logger.Warn("whatsapp: an account's name not checked in the Add someone form")
			checked = false
		}
		st.BankCode, st.Account, st.AccountName = b.BankCode, b.AccountNumber, ""
		if checked {
			st.AccountName = accountName
		}
		if err := s.keepPayrollAddState(ctx, row, st); err != nil {
			s.Logger.Error("whatsapp: keeping the Add someone form", "err", err)
			return bankScreen(in, code, "Something went wrong; try again.")
		}
		return flowScreen(whatsapp.ScreenAddConfirm, payrollAddConfirm(title, in, st, ""))
	}
	// Save.
	if st.BankCode == "" || st.Account == "" {
		return bankScreen(in, "", "Choose the bank and type the 10-digit account number.")
	}
	in.Bank = &bankIn{BankCode: st.BankCode, AccountNumber: st.Account}
	if u, err := uuid.Parse(staff); err == nil {
		in.StaffUser = &u
	}
	in.Key = payrollAddFlowKey(row.hash, in)
	r, _ := http.NewRequestWithContext(context.WithValue(ctx, ctxKey{}, p), http.MethodPost, "/", nil)
	e, err := s.addEmployee(r, in, map[string]any{"via": "whatsapp_flow"})
	var had alreadyInPayrolla
	switch {
	case errors.As(err, &had):
		m := whatsapp.SafeText(strings.TrimSpace(in.FirstName+" "+in.LastName)) + " is already in Payrolla."
		// Nothing more to do in the form: it closes, and the chat hears
		// why when it does (waFlowCompleted), as for one added.
		if err := s.setFlow(ctx, row, "refused", map[string]any{"outcome": m}); err != nil {
			s.Logger.Error("whatsapp: closing the Add someone form", "err", err)
		}
		return flowDone(req.FlowToken)
	case err != nil:
		var pr payRefused
		if !errors.As(err, &pr) {
			s.Logger.Error("whatsapp: adding someone to payroll", "err", err)
		}
		return flowScreen(whatsapp.ScreenAddConfirm, payrollAddConfirm(title, in, st, formRefusal(err)))
	}
	// Added: what was typed is forgotten; the chat hears the words when
	// the form closes (waFlowCompleted).
	words := payrollAddedWords(s.chooseLang(ctx, row.tenant, row.number, "").Tag, e)
	if err := s.setFlow(ctx, row, "done", map[string]any{"outcome": words}); err != nil {
		s.Logger.Error("whatsapp: closing the Add someone form", "err", err)
	}
	return flowDone(req.FlowToken)
}

// payrollAddFlowKey is a Save's key to Payrolla: the form's, with what is
// sent, so the same Save sent again (its answer lost) adds once, and a
// Save corrected after a refusal is a write of its own rather than the
// refused one's key reused with another body. The body is hashed with
// the form's token, never kept.
func payrollAddFlowKey(form []byte, in addEmployeeIn) string {
	ne, _ := in.clean()
	if in.StaffUser != nil {
		ne.ExternalRef = payrolla.StaffRef(*in.StaffUser)
	}
	body, _ := json.Marshal(ne)
	mac := hmac.New(sha256.New, form)
	mac.Write(body)
	return "wa-flow:" + hex.EncodeToString(form) + ":" + hex.EncodeToString(mac.Sum(nil)[:8])
}

// payrollAddConfirm is the CONFIRM screen: the bank's name for the
// account (or that Payrolla names it on saving), the bank, its last four
// digits and the pay.
func payrollAddConfirm(title string, in addEmployeeIn, st payrollAddState, problem string) map[string]any {
	name := st.AccountName
	if name == "" {
		name = "Checked when you save"
	}
	line := bankName(st.BankCode) + " ••" + saved.Last4(st.Account) + " · " + strings.TrimSpace(in.FirstName+" "+in.LastName) + " · " + addPayWords(in)
	if st.AccountName == "" {
		line += ". " + payrollCheckedLater
	}
	return whatsapp.AddConfirmForm(title, name, line, problem)
}

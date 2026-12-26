package whatsapp

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// The Add someone form (docs/spec/chat-pay-people.md, "As built: adding
// someone from the chat"): taskiem_payroll_add, three screens, each
// answered by Taskiem's Flows endpoint, so the person sees what the bank
// says before anything is saved:
//
//   - PERSON: first and last names, phone, email, the start date, the
//     department, the monthly pay, and optionally its split into basic,
//     housing and transport, and whether pension is taken; Continue
//     sends them to be checked;
//   - BANK: the bank (a list) and the 10-digit account number; Check the
//     account sends them, and the endpoint asks the bank for the
//     account's name;
//   - CONFIRM: the bank's name for the account, large, with the bank, the
//     last four digits and the pay; Save adds them to Payrolla.
//
// The account number is typed only here (decision 0058, point 4): never a
// chat message. The endpoint keeps what was typed sealed in the Flow's
// row until Save, and forgets it then.
const (
	FlowPayrollAdd   = "taskiem_payroll_add"
	ScreenAddPerson  = "PERSON"
	ScreenAddBank    = "BANK"
	ScreenAddConfirm = "CONFIRM"
)

// AddPerson is the PERSON screen's fields, as typed.
type AddPerson struct {
	First       string `json:"first"`
	Last        string `json:"last"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Start       string `json:"start"`
	Department  string `json:"department"`
	Gross       string `json:"gross"`
	Basic       string `json:"basic"`
	Housing     string `json:"housing"`
	Transport   string `json:"transport"`
	Pensionable bool   `json:"pensionable"`
}

// AddPersonForm is the PERSON screen's data: its title, the fields as
// typed so far (or filled from a staff member), and a problem at the top.
func AddPersonForm(title string, v AddPerson, problem string) map[string]any {
	return map[string]any{"title": clip(title, 80), "first": clip(v.First, 80), "last": clip(v.Last, 80), "phone": clip(v.Phone, 20), "email": clip(v.Email, 254),
		"start": v.Start, "department": clip(v.Department, 80), "gross": v.Gross, "basic": v.Basic, "housing": v.Housing, "transport": v.Transport,
		"pensionable": v.Pensionable, "error": clip(problem, 200), "has_error": problem != ""}
}

// formText is a submitted field as text: a string, a number or a bool.
func formText(form map[string]any, key string) string {
	switch v := form[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

// flowDate reads a DatePicker's answer: YYYY-MM-DD, or (older clients)
// milliseconds since 1970, as a day in Lagos.
func flowDate(s string) string {
	if s == "" {
		return ""
	}
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil && ms > 0 {
		lagos := time.FixedZone("WAT", 3600)
		return time.UnixMilli(ms).In(lagos).Format("2006-01-02")
	}
	return s
}

// AddPersonValues reads a submitted PERSON screen.
func AddPersonValues(form map[string]any) AddPerson {
	v := AddPerson{First: formText(form, "first"), Last: formText(form, "last"), Phone: formText(form, "phone"), Email: formText(form, "email"),
		Start: flowDate(formText(form, "start")), Department: formText(form, "department"), Gross: formText(form, "gross"), Basic: formText(form, "basic"),
		Housing: formText(form, "housing"), Transport: formText(form, "transport")}
	switch p := form["pensionable"].(type) {
	case bool:
		v.Pensionable = p
	case string:
		v.Pensionable = p == "true"
	}
	return v
}

// AddBankForm is the BANK screen's data: who it is for, the banks, the
// bank chosen so far and a problem at the top.
func AddBankForm(title, who string, banks []FlowOption, bank, problem string) map[string]any {
	if len(banks) > maxFlowOptions {
		banks = banks[:maxFlowOptions]
	}
	if bank == "" && len(banks) > 0 {
		bank = banks[0].ID
	}
	return map[string]any{"title": clip(title, 80), "who": clip(who, 200), "banks": banks, "bank": bank, "error": clip(problem, 200), "has_error": problem != ""}
}

// AddBankValues reads a submitted BANK screen: the bank's code and the
// account number.
func AddBankValues(form map[string]any) (string, string) {
	return formText(form, "bank"), formText(form, "account")
}

// AddConfirmForm is the CONFIRM screen's data: the bank's name for the
// account (or that Payrolla checks it on saving), a line with the bank,
// the last four digits and the pay, and a problem at the top.
func AddConfirmForm(title, accountName, line, problem string) map[string]any {
	return map[string]any{"title": clip(title, 80), "account_name": clip(accountName, 120), "line": clip(line, 400), "error": clip(problem, 300), "has_error": problem != ""}
}

// PayrollAddFlowJSON is the taskiem_payroll_add Flow as submitted to Meta.
func PayrollAddFlowJSON() []byte {
	data := func(sample map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range sample {
			out[k] = example(v)
		}
		return out
	}
	heading := func() []any {
		return []any{
			map[string]any{"type": "TextHeading", "text": dyn("title")},
			map[string]any{"type": "TextBody", "text": dyn("error"), "visible": dyn("has_error"), "font-weight": "bold"},
		}
	}
	text := func(name, label, kind string, required bool, extra map[string]any) map[string]any {
		c := map[string]any{"type": "TextInput", "name": name, "label": label, "input-type": kind, "required": required, "init-value": dyn(name)}
		for k, v := range extra {
			c[k] = v
		}
		return c
	}
	person := heading()
	person = append(person,
		text("first", "First name", "text", true, map[string]any{"max-chars": "80"}),
		text("last", "Last name", "text", true, map[string]any{"max-chars": "80"}),
		text("phone", "Phone", "phone", false, map[string]any{"helper-text": "A phone or an email is needed, for their payslip."}),
		text("email", "Email", "email", false, nil),
		map[string]any{"type": "DatePicker", "name": "start", "label": "Start date", "required": true, "init-value": dyn("start")},
		text("department", "Department", "text", false, map[string]any{"max-chars": "80"}),
		text("gross", "Monthly pay (₦)", "number", true, nil),
		map[string]any{"type": "TextBody", "text": "Split the pay into basic, housing and transport if you like. Leave them empty otherwise."},
		text("basic", "Basic (₦)", "number", false, nil),
		text("housing", "Housing (₦)", "number", false, nil),
		text("transport", "Transport (₦)", "number", false, nil),
		map[string]any{"type": "OptIn", "name": "pensionable", "label": "Pension is taken from this pay", "init-value": dyn("pensionable")},
	)
	payload := map[string]any{}
	for _, k := range []string{"first", "last", "phone", "email", "start", "department", "gross", "basic", "housing", "transport", "pensionable"} {
		payload[k] = "${form." + k + "}"
	}
	person = append(person, map[string]any{"type": "Footer", "label": "Continue", "on-click-action": map[string]any{"name": "data_exchange", "payload": payload}})

	bank := heading()
	bank = append(bank,
		map[string]any{"type": "TextBody", "text": dyn("who")},
		map[string]any{"type": "Dropdown", "name": "bank", "label": "Bank", "required": true, "data-source": dyn("banks"), "init-value": dyn("bank")},
		map[string]any{"type": "TextInput", "name": "account", "label": "Account number", "input-type": "number", "required": true, "min-chars": "10", "max-chars": "10",
			"helper-text": "10 digits. Typed only here, never in the chat."},
		map[string]any{"type": "Footer", "label": "Check the account", "on-click-action": map[string]any{"name": "data_exchange",
			"payload": map[string]any{"bank": "${form.bank}", "account": "${form.account}"}}},
	)

	confirm := heading()
	confirm = append(confirm,
		map[string]any{"type": "TextCaption", "text": "The bank's name for this account"},
		map[string]any{"type": "TextSubheading", "text": dyn("account_name")},
		map[string]any{"type": "TextBody", "text": dyn("line")},
		map[string]any{"type": "Footer", "label": "Save", "on-click-action": map[string]any{"name": "data_exchange", "payload": map[string]any{"save": "yes"}}},
	)
	bankSample := AddBankForm("Add Musa Bello to payroll", "Musa Bello · ₦300,000 a month", []FlowOption{{ID: "044", Title: "Access Bank"}}, "044", "")
	screen := func(id, title string, terminal bool, sample map[string]any, children []any) map[string]any {
		return map[string]any{"id": id, "title": title, "terminal": terminal, "data": data(sample), "layout": map[string]any{"type": "SingleColumnLayout", "children": children}}
	}
	out, _ := json.MarshalIndent(map[string]any{
		"version": FlowJSONVersion, "data_api_version": FlowDataAPIVersion,
		"routing_model": map[string]any{ScreenAddPerson: []any{ScreenAddBank}, ScreenAddBank: []any{ScreenAddConfirm}, ScreenAddConfirm: []any{}},
		"screens": []any{
			screen(ScreenAddPerson, "Add to payroll", false, AddPersonForm("Add Musa Bello to payroll", AddPerson{First: "Musa", Last: "Bello", Start: "2026-12-01", Pensionable: true}, ""), person),
			screen(ScreenAddBank, "Salary account", false, bankSample, bank),
			screen(ScreenAddConfirm, "Check and save", true, AddConfirmForm("Add Musa Bello to payroll", "MUSA BELLO", "Access Bank ••2222 · ₦300,000 a month from 1 December 2026", ""), confirm),
		},
	}, "", "  ")
	return append(out, '\n')
}

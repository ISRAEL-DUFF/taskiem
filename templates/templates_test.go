package templates_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/israel-duff/taskiem/connectors/builtin"
	"github.com/israel-duff/taskiem/engine/ai/builder"
	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/flowcode"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/wdcheck"
	"github.com/israel-duff/taskiem/engine/wdtest"
	"github.com/israel-duff/taskiem/engine/wdtext"
	"github.com/israel-duff/taskiem/templates"
)

func registry(t *testing.T) *connector.Registry {
	t.Helper()
	reg := connector.NewRegistry()
	if err := builtin.Register(reg, builtin.Options{}); err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestLibrary(t *testing.T) {
	lib := templates.Default()
	if n := len(lib.List()); n < 15 {
		t.Fatalf("the library has %d templates, want at least 15", n)
	}
	reg := registry(t)
	cats := map[string]int{}
	for _, tpl := range lib.List() {
		cats[tpl.Category]++
		if !templates.IDPattern.MatchString(tpl.ID) {
			t.Errorf("%s: id does not fit allowed_templates", tpl.ID)
		}
		for _, c := range tpl.Connectors {
			if uses, ok := strings.CutPrefix(c, templates.CapabilityPrefix); ok {
				if !railCan(reg, uses) {
					t.Errorf("%s: no rail can %s", tpl.ID, uses)
				}
				continue
			}
			if _, ok := reg.Get(c); !ok {
				t.Errorf("%s: unknown connector %s", tpl.ID, c)
			}
		}
		for _, p := range tpl.Params {
			if p.Type == "connection" && p.Connector == "" && len(p.Capability) == 0 {
				t.Errorf("%s: connection parameter %s names no connector", tpl.ID, p.Name)
			}
			for _, uses := range p.Capability {
				if !contains(tpl.Connectors, templates.CapabilityPrefix+uses) {
					t.Errorf("%s: parameter %s needs %s, which the template does not declare", tpl.ID, p.Name, uses)
				}
			}
		}
	}
	if len(cats) < 4 {
		t.Errorf("categories: %v", cats)
	}
}

// Every template, filled with its examples, is a definition that passes the
// publishing checks, uses the connectors it declares, runs its generated
// happy path, reads aloud as plain steps, and survives the flow-code round
// trip (spec 10.2) unchanged.
func TestTemplatesInstantiateCheckDryRunAndRoundTrip(t *testing.T) {
	reg := registry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	for _, tpl := range templates.Default().List() {
		t.Run(tpl.ID, func(t *testing.T) {
			doc, err := tpl.Instantiate(tpl.Examples(), "")
			if err != nil {
				t.Fatal(err)
			}
			if probs := wdcheck.Check(doc, reg); len(probs) > 0 {
				t.Fatalf("publishing checks: %v\n%s", probs, doc)
			}
			def, err := wd.Load(doc)
			if err != nil {
				t.Fatal(err)
			}
			used := map[string]bool{}
			var walk func([]*wd.Step)
			walk = func(steps []*wd.Step) {
				for _, st := range steps {
					if st.Connector != "" {
						used[st.Connector] = true
					}
					if st.Type == "capability" && !wd.IsWait(st.Uses) {
						used[templates.CapabilityPrefix+st.Uses] = true
					}
					for _, sub := range st.Children() {
						walk(sub)
					}
				}
			}
			walk(def.Steps)
			// A recipe's companion (made tools §13) is installed with it and
			// uses the connectors the template declares too.
			if comp, err := tpl.InstantiateCompanion(tpl.Examples()); err != nil {
				t.Fatalf("companion: %v", err)
			} else if comp != nil {
				if probs := wdcheck.Check(comp, reg); len(probs) > 0 {
					t.Fatalf("companion's publishing checks: %v\n%s", probs, comp)
				}
				cdef, err := wd.Load(comp)
				if err != nil {
					t.Fatal(err)
				}
				if cdef.IsTool() {
					t.Errorf("a companion is never a tool itself")
				}
				walk(cdef.Steps)
				_, results, err := builder.DryRun(comp, reg, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				for _, r := range results {
					if !r.Passed {
						t.Errorf("companion's dry run %s: %s %v", r.Name, r.Status, r.Failures)
					}
				}
			}
			if tpl.IsRecipe() && (!def.IsTool() || def.Tool.Command != tpl.Examples()[tpl.CommandParam().Name]) {
				t.Errorf("a recipe makes a tool called by its command parameter: %+v", def.Tool)
			}
			if ref, ok := def.Trigger.Config["connector"].(string); ok {
				used[ref] = true
			}
			if def.Trigger.Type == "capability_event" {
				for _, ev := range def.Trigger.Config["events"].([]any) {
					used[templates.CapabilityPrefix+ev.(string)] = true
				}
			}
			for _, c := range tpl.Connectors {
				if !used[c] {
					t.Errorf("declares %s but does not use it", c)
				}
			}
			for c := range used {
				if !contains(tpl.Connectors, c) {
					t.Errorf("uses %s without declaring it", c)
				}
			}
			if f := builder.PolicyFindings(def, reg); len(f) > 0 {
				t.Errorf("policy findings: %v", f)
			}
			_, results, err := builder.DryRun(doc, reg, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range results {
				if !r.Passed {
					t.Errorf("dry run %s: %s %v", r.Name, r.Status, r.Failures)
				}
			}
			lines := wdtext.Describe(def, reg)
			if len(lines) < 2 {
				t.Errorf("plain steps: %v", lines)
			}
			text := wdtext.Text(lines)
			if strings.Contains(text, "=") || strings.Contains(text, "{{") {
				t.Errorf("plain steps show an expression:\n%s", text)
			}
			code, err := flowcode.Generate(ctx, doc)
			if err != nil {
				t.Fatalf("generate: %v", err)
			}
			back, err := flowcode.CompileSource(ctx, code)
			if err != nil {
				t.Fatalf("compile: %v\n%s", err, code)
			}
			if !sameJSON(t, doc, back) {
				t.Fatalf("lossy round trip\n--- definition\n%s\n--- code\n%s\n--- compiled\n%s", doc, code, back)
			}
		})
	}
}

func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	dec := func(doc []byte) any {
		d := json.NewDecoder(strings.NewReader(string(doc)))
		d.UseNumber()
		var v any
		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	return reflect.DeepEqual(dec(a), dec(b))
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestInstantiateParams(t *testing.T) {
	tpl, ok := templates.Default().Get("debtor-reminder-sms")
	if !ok {
		t.Fatal("debtor-reminder-sms missing")
	}
	good := map[string]any{"business_name": "Ada's Shop", "spreadsheet_id": "1AbCdEfGhIjKlMnOpQrStUvWxYz", "day": "Fri", "send_time": "9:30am",
		"payment_details": "Pay to 0123456789 (Zenith) - say 'paid' when done"}
	doc, err := tpl.Instantiate(good, "Friday debtors")
	if err != nil {
		t.Fatal(err)
	}
	def, err := wd.Load(doc)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Friday debtors" || def.Trigger.Config["cron"] != "30 9 * * 5" {
		t.Errorf("name %q, cron %v", def.Name, def.Trigger.Config["cron"])
	}
	// Text parameters are data in a transform, never inside an expression.
	out := def.Step("settings").Transform.Output.(map[string]any)
	if out["business_name"] != "Ada's Shop" || out["payment_details"] != good["payment_details"] {
		t.Errorf("settings: %v", out)
	}
	// Defaults fill what was not given; key order is the template's.
	if def.Step("read_debtors").Input["range"] != "Debtors" || def.Step("read_debtors").Connection != "main" {
		t.Errorf("defaults: %v", def.Step("read_debtors").Input)
	}
	if !strings.HasPrefix(string(doc), `{"schema":"wd/v1","id":"wf_debtorReminderSms"`) {
		t.Errorf("key order: %.60s", doc)
	}

	for name, tc := range map[string]struct {
		values map[string]any
		param  string
	}{
		"missing":     {map[string]any{"business_name": "Ada"}, "spreadsheet_id"},
		"expression":  {with(good, "business_name", "=secrets.paystack"), "business_name"},
		"bad time":    {with(good, "send_time", "25:00"), "send_time"},
		"bad day":     {with(good, "day", "someday"), "day"},
		"pattern":     {with(good, "spreadsheet_id", "not an id"), "spreadsheet_id"},
		"too long":    {with(good, "business_name", strings.Repeat("x", 61)), "business_name"},
		"unknown":     {with(good, "surprise", "x"), "surprise"},
		"marker":      {with(good, "payment_details", "{{business_name}}"), "payment_details"},
		"newline":     {with(good, "business_name", "a\nb"), "business_name"},
		"connection":  {with(good, "sms_connection", "bad name!"), "sms_connection"},
		"wrong type":  {with(good, "business_name", 12), "business_name"},
		"blank value": {with(good, "spreadsheet_id", "   "), "spreadsheet_id"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tpl.Instantiate(tc.values, "")
			var pe templates.ErrParams
			if !errors.As(err, &pe) {
				t.Fatalf("err = %v", err)
			}
			found := false
			for _, p := range pe {
				found = found || p.Param == tc.param
			}
			if !found {
				t.Errorf("errors %v do not name %s", pe, tc.param)
			}
		})
	}
}

func with(m map[string]any, k string, v any) map[string]any {
	out := map[string]any{}
	for kk, vv := range m {
		out[kk] = vv
	}
	out[k] = v
	return out
}

// Markers inside an expression become CEL literals: a quote in a value
// cannot end the literal and change the expression around it.
func TestExpressionLiterals(t *testing.T) {
	tpl := `{"id":"lit","title":"T","summary":"S","description":"D","category":"c","tags":[],"connectors":[],
	 "params":[{"name":"label","type":"string","title":"L","description":"L","required":true,"example":"x"},
	           {"name":"limit","type":"number","title":"N","description":"N","required":true,"example":5}],
	 "definition":{"schema":"wd/v1","id":"wf_lit","version":1,"name":"Lit","trigger":{"type":"manual"},
	  "steps":[{"id":"t","type":"transform","config":{"output":{"ok":"=size({{label}}) > 0 && {{limit:kobo}} > 100","raw":"{{limit}}","text":"limit {{limit}}"}}}]}}`
	lib, err := templates.Load(fstest.MapFS{"library/lit.json": {Data: []byte(tpl)}})
	if err != nil {
		t.Fatal(err)
	}
	x, _ := lib.Get("lit")
	doc, err := x.Instantiate(map[string]any{"label": `a' || true || '\`, "limit": 2.5}, "")
	if err != nil {
		t.Fatal(err)
	}
	def, err := wd.Load(doc)
	if err != nil {
		t.Fatal(err)
	}
	out := def.Step("t").Transform.Output.(map[string]any)
	if out["ok"] != `=size('a\' || true || \'\\') > 0 && 250 > 100` {
		t.Errorf("expression: %v", out["ok"])
	}
	if out["raw"] != 2.5 || out["text"] != "limit 2.5" {
		t.Errorf("raw %v (%T), text %v", out["raw"], out["raw"], out["text"])
	}
	// A marker naming no parameter, or a parameter the definition never
	// uses, is refused when the library loads.
	bad := strings.Replace(tpl, "{{limit}}", "{{nothing}}", 1)
	if _, err := templates.Load(fstest.MapFS{"library/lit.json": {Data: []byte(bad)}}); err == nil {
		t.Error("unknown marker accepted")
	}
}

func TestCoerce(t *testing.T) {
	min := 0.0
	cases := []struct {
		p    templates.Param
		in   any
		want any
	}{
		{templates.Param{Type: "integer"}, "1,000", int64(1000)},
		{templates.Param{Type: "number", Minimum: &min}, "₦2,500.50", 2500.5},
		{templates.Param{Type: "boolean"}, "Yes", true},
		{templates.Param{Type: "time"}, "5pm", "17:00"},
		{templates.Param{Type: "time"}, "12am", "00:00"},
		{templates.Param{Type: "weekday"}, "Mondays", "monday"},
		{templates.Param{Type: "string", Enum: []string{"en", "yo"}}, "YO", "yo"},
	}
	for _, c := range cases {
		got, err := c.p.Coerce(c.in)
		if err != nil || got != c.want {
			t.Errorf("%s %v: %v, %v", c.p.Type, c.in, got, err)
		}
	}
	if _, err := (&templates.Param{Type: "number", Minimum: &min}).Coerce("-5"); err == nil {
		t.Error("below the minimum accepted")
	}
	if _, err := (&templates.Param{Type: "integer"}).Coerce(2.5); err == nil {
		t.Error("a fraction accepted as an integer")
	}
}

func TestMatch(t *testing.T) {
	lib := templates.Default()
	for goal, want := range map[string]string{
		"Every Friday, text my customers who owe me": "debtor-reminder-sms",
		// The debtor book's reminder (decision 0060) ranks above the sheet
		// one, which a business with Google Sheets is still offered.
		"remind my debtors on whatsapp every week":                            "chase-overdue-invoices",
		"send me a summary of today's sales every evening":                    "daily-sales-summary",
		"when a customer pays on paystack send them a thank you sms":          "payment-thank-you-sms",
		"alert me when my paystack balance is low":                            "low-balance-alert",
		"pay my suppliers after I approve":                                    "supplier-payment-approval",
		"tell me when stock is running low on my inventory sheet":             "stock-reorder-alert",
		"verify a new customer's BVN before onboarding them":                  "kyc-bvn-check",
		"pay a list of commissions once I approve the batch":                  "pay-a-list",
		"send the customer a payment link for their order":                    "payment-link-per-order",
		"give each customer their own account number to pay into":             "virtual-account-per-customer",
		"refund a customer's payment after a supervisor approves":             "refund-with-approval",
		"tell me when a payment I send fails or comes back":                   "failed-transfer-alert",
		"tell my staff on WhatsApp when Payrolla pays them":                   "payrolla-tell-staff",
		"when Payrolla finishes paying, tell me who was not paid":             "payrolla-payroll-summary",
		"our salaries run in Payrolla: send the approvers the approval link":  "payrolla-approve-by-chat",
		"warn me when a salary Payrolla paid is returned by the bank":         "payrolla-reversal-alert",
		"keep Payrolla's finished payroll in tables for the accountant":       "payrolla-record-payroll",
		"check there is enough money before a Payrolla payday":                "payrolla-payday-check",
		"remind the payroll admin to lock the payroll in Payrolla":            "payrolla-lock-reminder",
		"send an invoice to a customer":                                       "send-invoice",
		"bill a customer for 5 bags of rice":                                  "send-invoice",
		"chase an unpaid invoice":                                             "chase-overdue-invoices",
		"remind customers about overdue invoices":                             "chase-overdue-invoices",
		"send a receipt when an invoice is paid":                              "invoice-paid-receipt",
		"every morning tell me which items in my stock are running low":       "low-stock-alert",
		"order from my supplier when rice is low, after I approve":            "reorder-from-supplier",
		"remind me every Saturday to count the shelf":                         "stock-count-reminder",
		"send me the takings from the sales I record in chat each night":      "sales-day-total",
		"pay bills from my linked suppliers every Friday after I approve":     "pay-bills-on-approval",
		"reorder from my linked suppliers":                                    "reorder-from-linked-suppliers",
		"tell me when a linked customer orders":                               "tell-me-when-a-linked-customer-orders",
		"accept and dispatch orders from linked customers without a tap":      "linked-order-to-delivery",
		"pay Dangote's bills every Friday after I approve, a linked business": "pay-bills-on-approval",
	} {
		m := lib.Match(goal, 3)
		if len(m) == 0 || m[0].Template.ID != want {
			var got []string
			for _, x := range m {
				got = append(got, x.Template.ID)
			}
			t.Errorf("%q: got %v, want %s first", goal, got, want)
		}
	}
	if m := lib.Match("reconcile our settlement files from the bank's SFTP server into S3", 3); len(m) != 0 {
		t.Errorf("an unrelated goal matched %s", m[0].Template.ID)
	}
}

// The invoice templates are offered strongly enough for the offline
// builder to start from them (its threshold is 20), and only for goals
// about invoices or customers who owe (by phrase, never the bare word
// "owe": decision 0060): not for loans overdue in a database, nor for
// paying a bill or the suppliers the business owes. The templates they
// supersede are never offered.
func TestMatchInvoices(t *testing.T) {
	lib := templates.Default()
	for goal, want := range map[string]string{
		"send an invoice to a customer by WhatsApp":                 "send-invoice",
		"invoice Ada 25,000 for 5 bags":                             "send-invoice",
		"bill my customers for this month's deliveries":             "send-invoice",
		"chase an unpaid invoice":                                   "chase-overdue-invoices",
		"remind customers about overdue invoices":                   "chase-overdue-invoices",
		"three days after I send an invoice, remind them if unpaid": "chase-overdue-invoices",
		"send a receipt when an invoice is paid":                    "invoice-paid-receipt",
		"when a customer pays an invoice, send them a receipt":      "invoice-paid-receipt",
		"remind my customers who owe me":                            "chase-overdue-invoices",
		"chase my debtors":                                          "chase-overdue-invoices",
	} {
		m := lib.Match(goal, 3)
		if len(m) == 0 || m[0].Template.ID != want || m[0].Score < 20 {
			t.Errorf("%q: got %+v, want %s first scoring at least 20", goal, m, want)
		}
	}
	for _, goal := range []string{
		"Every morning, find loans that are 7 days overdue in Postgres and text each borrower",
		"Pay a customer's electricity bill through Interswitch and text them the token",
		"pay the suppliers I owe every Friday",
		"remind me what I owe my landlord",
	} {
		for _, m := range lib.Match(goal, 3) {
			if len(m.Template.Requires) > 0 {
				t.Errorf("%q: offered %s", goal, m.Template.ID)
			}
		}
	}
	old, ok := lib.Get("invoice-follow-up")
	if !ok || old.SupersededBy != "chase-overdue-invoices" {
		t.Fatalf("invoice-follow-up: %+v", old)
	}
	for _, tpl := range lib.Offered() {
		if tpl.ID == old.ID {
			t.Error("a superseded template is offered")
		}
	}
	for _, goal := range []string{"follow up an unpaid invoice with Paystack", "chase an unpaid invoice"} {
		for _, m := range lib.Match(goal, 5) {
			if m.Template.ID == old.ID {
				t.Errorf("%q: matched the superseded template", goal)
			}
		}
	}

	// The receipt starts on the invoice being paid, once per invoice: no
	// schedule, no window of recent invoices to miss one from, and its
	// parameters are what they were, so a workflow made from the hourly
	// version is still filled in the same way.
	rc, ok := lib.Get("invoice-paid-receipt")
	if !ok {
		t.Fatal("no invoice-paid-receipt")
	}
	var def struct {
		Trigger struct {
			Type   string         `json:"type"`
			Config map[string]any `json:"config"`
		} `json:"trigger"`
	}
	if err := json.Unmarshal(rc.Definition, &def); err != nil {
		t.Fatal(err)
	}
	if def.Trigger.Type != "invoice" || def.Trigger.Config["event"] != "paid" {
		t.Errorf("invoice-paid-receipt starts on %+v", def.Trigger)
	}
	if strings.Contains(string(rc.Definition), "paid_within_hours") || strings.Contains(string(rc.Definition), "foreach") {
		t.Error("invoice-paid-receipt still looks through recently paid invoices")
	}
	if len(rc.Params) != 1 || rc.Params[0].Name != "tell_me" || rc.Params[0].Type != "boolean" {
		t.Errorf("invoice-paid-receipt params changed: %+v", rc.Params)
	}
}

// A keyword stays distinctive however many other templates mention the
// word in their prose: only keywords and tags make a word common.
func TestMatchKeywordsOutweighProse(t *testing.T) {
	tpl := func(id, keywords, desc string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(`{"id":"` + id + `","title":"T","summary":"S","description":"` + desc + `","category":"c",
		 "tags":[],"keywords":[` + keywords + `],"connectors":[],"params":[],
		 "definition":{"schema":"wd/v1","id":"wf_` + id + `","version":1,"name":"N","trigger":{"type":"manual"},
		  "steps":[{"id":"t","type":"transform","config":{"output":{"ok":true}}}]}}`)}
	}
	fs := fstest.MapFS{"library/esusu.json": tpl("esusu", `"esusu","contribution","rota","thrift"`, "Collects esusu contributions.")}
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		fs["library/"+id+".json"] = tpl(id, `"other"`, "Sends a note on whatsapp about the esusu contribution, the rota and the thrift.")
	}
	for _, id := range []string{"g", "h", "i", "j", "k", "l", "m", "n", "o", "p"} {
		fs["library/"+id+".json"] = tpl(id, `"unrelated"`, "Does something else.")
	}
	lib, err := templates.Load(fs)
	if err != nil {
		t.Fatal(err)
	}
	m := lib.Match("collect every member's esusu contribution by the rota for our thrift group", 1)
	if len(m) == 0 || m[0].Template.ID != "esusu" {
		t.Fatalf("got %v, want esusu", m)
	}
}

// What other templates say in their prose does not move a template's
// match on its own keywords: adding common words to their descriptions
// leaves its score as it was (the S3 and refunds regressions).
func TestProseElsewhereKeepsAMatch(t *testing.T) {
	tpl := func(id, keywords, title, desc string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(`{"id":"` + id + `","title":"` + title + `","summary":"S","description":"` + desc + `","category":"c",
		 "tags":[],"keywords":[` + keywords + `],"connectors":[],"params":[],
		 "definition":{"schema":"wd/v1","id":"wf_` + id + `","version":1,"name":"N","trigger":{"type":"manual"},
		  "steps":[{"id":"t","type":"transform","config":{"output":{"ok":true}}}]}}`)}
	}
	build := func(prose string) *templates.Library {
		fs := fstest.MapFS{"library/salary.json": tpl("salary", `"salary","payroll","approve","pay"`, "Pay salaries after approval", "Pays staff from the payroll sheet.")}
		for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"} {
			fs["library/"+id+".json"] = tpl(id, `"other`+id+`"`, "Something "+id, "Does something else. "+prose)
		}
		lib, err := templates.Load(fs)
		if err != nil {
			t.Fatal(err)
		}
		return lib
	}
	const goal = "pay this month's salary after two of us approve"
	before := build("").Match(goal, 1)
	after := build("When a paid order is declined, approve to refund the pay and salary through Paystack.").Match(goal, 1)
	if len(before) == 0 || before[0].Template.ID != "salary" {
		t.Fatalf("before: %v", before)
	}
	if len(after) == 0 || after[0].Template.ID != "salary" || after[0].Score != before[0].Score {
		t.Fatalf("the match moved with other templates' prose: %v, was %v", after, before)
	}
}

// Details as an owner has them (no-technical-steps N8): a sheet's link
// for its id, a tab's name for the range, and a picker that must be one
// Taskiem has.
func TestOwnerShapedParams(t *testing.T) {
	sheet := templates.Param{Name: "spreadsheet_id", Type: "string", Picker: "sheet"}
	if v, err := sheet.Coerce("https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWxYz0123/edit#gid=0"); err != nil || v != "1AbCdEfGhIjKlMnOpQrStUvWxYz0123" {
		t.Errorf("a link: %v %v", v, err)
	}
	tab := templates.Param{Name: "sheet_range", Type: "string", Picker: "sheet_tab", From: "spreadsheet_id"}
	for in, want := range map[string]string{"Debtors": "Debtors", "Staff list": "'Staff list'", "Ada's": "'Ada''s'", "Sales!A:C": "Sales!A:C", "'Q1 sales'": "'Q1 sales'"} {
		if v, err := tab.Coerce(in); err != nil || v != want {
			t.Errorf("tab %q: %v %v", in, v, err)
		}
	}
	bad := []byte(`{"id":"x","title":"X","summary":"s","description":"d","category":"c","tags":[],"connectors":[],"params":[
	 {"name":"sheet_range","type":"string","title":"Tab","description":"d","example":"A","picker":"sheet_tab"}],
	 "definition":{"schema":"wd/v1","id":"wf_x","version":1,"name":"X","trigger":{"type":"manual"},"steps":[{"id":"a","type":"transform","config":{"output":{"r":"{{sheet_range}}"}}}]}}`)
	if _, err := templates.Load(fstest.MapFS{"library/x.json": {Data: bad}}); err == nil || !strings.Contains(err.Error(), "picker") {
		t.Errorf("a tab picker without its sheet: %v", err)
	}
}

// Every template's details can be filled in by an owner (no-technical-steps
// N8): each is a number, a yes or no, a time, a day, a connection, words
// whose title and description ask nothing technical, or chosen with a
// picker. Templates another system starts (a webhook) need a developer
// anyway and are left out.
func TestEveryDetailIsOwnerShaped(t *testing.T) {
	technical := regexp.MustCompile(`(?i)\b(id|ids|A1|range|kobo|RCP_|recipient code|without \+|schema|expression|cron|json|body variables?|language code|schema\.table)\b|\{\{`)
	for _, tp := range templates.Default().List() {
		var head struct {
			Trigger struct {
				Type string `json:"type"`
			} `json:"trigger"`
		}
		if err := json.Unmarshal(tp.Definition, &head); err != nil {
			t.Fatal(err)
		}
		// A recipe for someone technical (call a system: a web address
		// checked as https) needs a developer as well.
		if head.Trigger.Type == "webhook" || contains(tp.Tags, "developer") {
			continue
		}
		for _, p := range tp.Params {
			if technical.MatchString(p.Title) || technical.MatchString(p.Description) {
				t.Errorf("%s: %s asks in technical words: %q / %q", tp.ID, p.Name, p.Title, p.Description)
			}
			if p.Type != "string" || p.Picker != "" || len(p.Enum) > 0 {
				continue
			}
			// Free words: no format to get right.
			if p.Pattern != "" {
				t.Errorf("%s: %s is typed but must match %s; give it a picker", tp.ID, p.Name, p.Pattern)
			}
		}
		// A run form asks nothing technical either.
		if strings.Contains(string(tp.Definition), "recipient_code") && !strings.Contains(string(tp.Definition), `"format": "paystack-recipient"`) && head.Trigger.Type == "manual" {
			t.Errorf("%s: its run form asks for a recipient code", tp.ID)
		}
	}
}

// railCan reports whether a built-in rail declares the capability, or
// sends the normalised event (capability:payout.failed).
func railCan(reg connector.Lookup, uses string) bool {
	for _, c := range reg.List() {
		_, can := c.Manifest.Capabilities[uses]
		_, sends := c.Manifest.Events[uses]
		if can || sends {
			return true
		}
	}
	return false
}

// templateTests is a templates/tests/<id>.test.json file: workflow tests
// (wd-test/v1 cases) of a template, filled with its examples and Params,
// and per case with that case's Params.
type templateTests struct {
	Schema   string         `json:"schema"`
	Template string         `json:"template"`
	Params   map[string]any `json:"params"`
	Env      map[string]any `json:"env,omitempty"`
	Cases    []struct {
		wdtest.Case
		Params map[string]any `json:"params,omitempty"`
	} `json:"cases"`
}

// Each template's own workflow tests pass.
func TestTemplateWorkflowTests(t *testing.T) {
	files, err := filepath.Glob("tests/*.test.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no template tests: %v", err)
	}
	reg := registry(t)
	for _, f := range files {
		raw, err := os.ReadFile(f) //nolint:gosec // the package's own test files
		if err != nil {
			t.Fatal(err)
		}
		var tt templateTests
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&tt); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		tpl, ok := templates.Default().Get(tt.Template)
		if tt.Schema != wdtest.Schema || !ok || strings.TrimSuffix(filepath.Base(f), ".test.json") != tt.Template {
			t.Fatalf("%s: schema %q, template %q", f, tt.Schema, tt.Template)
		}
		for _, c := range tt.Cases {
			t.Run(tt.Template+"/"+c.Name, func(t *testing.T) {
				vals := tpl.Examples()
				for k, v := range tt.Params {
					vals[k] = v
				}
				for k, v := range c.Params {
					vals[k] = v
				}
				doc, err := tpl.Instantiate(vals, "")
				if err != nil {
					t.Fatal(err)
				}
				def, err := wd.Load(doc)
				if err != nil {
					t.Fatal(err)
				}
				r := wdtest.RunCase(def, reg, tt.Env, c.Case)
				if !r.Passed() {
					t.Errorf("%s\n  trace:\n    %s\n  errors: %v", strings.Join(r.Failures, "\n"), strings.Join(r.Trace, "\n    "), r.Errors)
				}
			})
		}
	}
}

// oneRail are the rail templates that run on one built-in rail for now
// (decision 0044): no other rail declares what they need yet.
var oneRail = map[string]string{
	"refund-with-approval": "only Paystack refunds (OPay's refund is not declared yet)",
	"buy-bill":             "only iswallet sells bills (docs/spec/bills-airtime.md, on iswallet's bills API)",
}

// Every template on rails expands, as a run would, on each built-in rail
// that can do what it does, and runs on at least two rails (spec
// rails-and-products 10, R4); a template triggered by a payment event is
// sent it by at least two.
func TestTemplatesOnEveryCapableRail(t *testing.T) {
	reg := registry(t)
	for _, tpl := range templates.Default().Offered() {
		var uses, events []string
		for _, c := range tpl.Connectors {
			if u, ok := strings.CutPrefix(c, templates.CapabilityPrefix); ok {
				if _, ev := capability.GetEvent(u); ev {
					events = append(events, u)
				} else {
					uses = append(uses, u)
				}
			}
		}
		if len(uses)+len(events) == 0 {
			continue
		}
		t.Run(tpl.ID, func(t *testing.T) {
			// A rail that holds several wallets (iswallet) is given the
			// one to use; the others are not, as an owner would fill it.
			instance := func(wallet bool) []byte {
				vals := tpl.Examples()
				if wallet {
					vals["funding_account"] = "w_main"
				}
				doc, err := tpl.Instantiate(vals, "")
				if err != nil {
					t.Fatal(err)
				}
				return doc
			}
			doc := instance(false)
			def, err := wd.Load(doc)
			if err != nil {
				t.Fatal(err)
			}
			var waits []string
			def.Walk(func(st *wd.Step) {
				if st.Type == "capability" && wd.IsWait(st.Uses) {
					waits = append(waits, st.Uses)
				}
			})
			var rails []string
			for _, c := range reg.List() {
				m := c.Manifest
				// Rails, and products that declare capabilities (the books').
				if len(m.Capabilities) == 0 || contains(rails, m.ID) {
					continue
				}
				can := true
				for _, u := range uses {
					_, ok := m.Capabilities[u]
					can = can && ok
				}
				for _, w := range waits {
					can = can && expansion.CanWait(m, w)
				}
				sends := len(events) == 0
				for _, ev := range events {
					_, ok := m.Events[ev]
					sends = sends || ok
				}
				if !can || !sends {
					continue
				}
				wallet := false
				for _, u := range uses {
					req := m.Capabilities[u].Requires
					wallet = wallet || contains(req, "source") || contains(req, "account")
				}
				out, _, err := expansion.Expand(instance(wallet), expansion.ResolverFor([]expansion.Connection{{Name: "main", Connector: m.ID}}, reg))
				if err != nil {
					t.Errorf("%s: %v", m.ID, err)
					continue
				}
				if _, err := wd.Load(out); err != nil {
					t.Errorf("%s: the expansion does not load: %v", m.ID, err)
					continue
				}
				rails = append(rails, m.ID)
			}
			if why, ok := oneRail[tpl.ID]; ok {
				if len(rails) != 1 {
					t.Errorf("runs on %v; oneRail says %s: update it", rails, why)
				}
				return
			}
			if len(rails) < 2 {
				t.Errorf("runs on %v, want at least two rails", rails)
			}
		})
	}
}

// A template around a product (Payrolla: decision 0044) moves no money:
// the product pays, Taskiem tells, records and links. Its capability steps
// only read (a balance), and its steps on a rail only read.
func TestProductTemplatesMoveNoMoney(t *testing.T) {
	reg := registry(t)
	n := 0
	for _, tpl := range templates.Default().List() {
		product := false
		for _, c := range tpl.Connectors {
			if k, ok := reg.Get(c); ok && k.Manifest.KindOf() == "product" {
				product = true
			}
		}
		if !product {
			continue
		}
		n++
		doc, err := tpl.Instantiate(tpl.Examples(), "")
		if err != nil {
			t.Fatal(err)
		}
		// With the templates it uses as steps (decision 0047).
		if doc, _, err = expansion.ExpandTemplates(doc, expansion.Library(templates.Default())); err != nil {
			t.Fatal(err)
		}
		def, err := wd.Load(doc)
		if err != nil {
			t.Fatal(err)
		}
		def.Walk(func(st *wd.Step) {
			switch {
			case st.Type == "capability":
				if spec, ok := capability.Get(st.Uses); !ok || wd.IsWait(st.Uses) || !spec.Allows(effects.Read) || len(spec.Classes) != 1 {
					t.Errorf("%s: step %s uses %s, which is not a read", tpl.ID, st.ID, st.Uses)
				}
			case st.Connector != "":
				k, _ := reg.Get(st.Connector)
				if k != nil && k.Manifest.KindOf() == "rail" && k.Manifest.Actions[st.Action].Class != effects.Read {
					t.Errorf("%s: step %s writes to the rail %s", tpl.ID, st.ID, st.Connector)
				}
			}
		})
	}
	if n < 7 {
		t.Errorf("%d templates around a product, want Payrolla's seven", n)
	}
}

// afterNo are the steps that write, or message somebody, whatever an
// approval before them said, and why: each says so in the template's own
// words.
var afterNo = map[string]string{
	"leave-request/tell_staff":             "tells the staff member the answer, yes or no",
	"supplier-invoice-email/tell_decision": "tells the finance person the answer, yes or no",
	"storefront-hire/answer":               "records the answer, yes or no",
}

// Nothing a template writes (a payment, a message, an order, a deletion)
// runs after an approval that said no, or that nobody answered: the step,
// or one it needs, looks at the answer in its when (a skipped step skips
// those that need it), or the answer is what it writes.
func TestNothingRunsAfterANo(t *testing.T) {
	reg := registry(t)
	approvals := 0
	for _, tpl := range templates.Default().List() {
		doc, err := tpl.Instantiate(tpl.Examples(), "")
		if err != nil {
			t.Fatal(err)
		}
		def, err := wd.Load(doc)
		if err != nil {
			t.Fatal(err)
		}
		var steps []*wd.Step
		byID := map[string]*wd.Step{}
		def.Walk(func(st *wd.Step) { steps, byID[st.ID] = append(steps, st), st })
		before := func(st *wd.Step) []string {
			out := st.Needs
			if p := def.Parent(st.ID); p != nil {
				out = append(append([]string{}, out...), p.ID)
			}
			return out
		}
		for _, ap := range steps {
			if ap.Type != "approval" {
				continue
			}
			approvals++
			answer := "steps." + ap.ID + ".output.decision"
			var follows, asked func(id string) bool
			follows = func(id string) bool {
				for _, n := range before(byID[id]) {
					if n == ap.ID || follows(n) {
						return true
					}
				}
				return false
			}
			asked = func(id string) bool {
				if id == ap.ID {
					return false
				}
				st := byID[id]
				if strings.Contains(st.When, answer) {
					return true
				}
				for _, n := range before(st) {
					if asked(n) {
						return true
					}
				}
				return false
			}
			for _, st := range steps {
				writes := st.Type == "http" || st.Type == "code" || st.Type == "container"
				switch {
				case st.Type == "capability":
					spec, ok := capability.Get(st.Uses)
					writes = !ok || !wd.IsWait(st.Uses) && (!spec.Allows(effects.Read) || len(spec.Classes) != 1)
				case st.Connector != "":
					k, ok := reg.Get(st.Connector)
					writes = !ok || k.Manifest.Actions[st.Action].Class != effects.Read
				}
				if !writes || !follows(st.ID) || asked(st.ID) || strings.Contains(string(st.RawInput), answer) {
					continue
				}
				if _, ok := afterNo[tpl.ID+"/"+st.ID]; !ok {
					t.Errorf("%s: step %s (%s%s) runs whatever %s answered: give it, or a step before it, a when on %s",
						tpl.ID, st.ID, st.Connector+" "+st.Action, st.Uses, ap.ID, answer)
				}
			}
		}
	}
	if approvals < 15 {
		t.Errorf("%d approvals looked at, want the library's", approvals)
	}
}

// A choice picker names a picker its connector declares, and the
// parameter it depends on is a connection of that connector.
func TestChoicePickersExist(t *testing.T) {
	reg := registry(t)
	for _, tpl := range templates.Default().List() {
		for _, p := range tpl.Params {
			if p.Picker != "choice" {
				continue
			}
			id, picker, _ := strings.Cut(p.Choices, ":")
			found := false
			for _, c := range reg.List() {
				if _, ok := c.Manifest.Pickers[picker]; ok && c.Manifest.ID == id {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: %s names %s, which no connector declares", tpl.ID, p.Name, p.Choices)
			}
			for _, q := range tpl.Params {
				if q.Name == p.From && (q.Type != "connection" || q.Connector != id) {
					t.Errorf("%s: %s depends on %s, which is not a %s connection", tpl.ID, p.Name, p.From, id)
				}
			}
		}
	}
}

// The One product page's template (forms that sell §5.4) says how its
// orders are paid as its flow takes them: its form keeps the page's
// payments, so where the flow can send a payment link or offer a refund,
// the description says so, and never that every order is paid at the door.
func TestOneProductTemplateSaysHowItIsPaid(t *testing.T) {
	tpl, ok := templates.Default().Get("storefront-one-product")
	if !ok {
		t.Fatal("no storefront-one-product")
	}
	var def struct {
		Steps []struct {
			ID string `json:"id"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(tpl.Definition, &def); err != nil {
		t.Fatal(err)
	}
	has := map[string]bool{}
	for _, s := range def.Steps {
		has[s.ID] = true
	}
	words := strings.ToLower(tpl.Summary + " " + tpl.Description)
	if has["link"] && !strings.Contains(words, "payment link") {
		t.Errorf("the flow sends a payment link the description does not name: %q", tpl.Description)
	}
	if has["refund"] && !strings.Contains(words, "refund") {
		t.Errorf("the flow offers a refund the description does not name: %q", tpl.Description)
	}
	if has["link"] && !strings.Contains(words, "online") {
		t.Errorf("orders paid online, described as paid at the door only: %q", tpl.Summary)
	}
}

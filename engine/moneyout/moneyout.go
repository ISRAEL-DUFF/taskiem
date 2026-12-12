// Package moneyout says which steps send a business's money out, and what
// an approval must have shown before one is sent (security audit, findings
// PAY-1, AUTHZ-2): the rule the worker holds every such step to
// (engine/runtime), and the publish check that tells an author of it
// first (engine/wdcheck, api).
//
// It fails closed. A write on a payments connector sends money out unless
// it is known not to (it only collects, or sets up collecting); so does a
// capability that pays or refunds, and an action outside the payments
// connectors known to spend the business's balance.
package moneyout

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/wd"
)

// collects are the capabilities whose actions bring money in or set that
// up: an action that stands only for these sends none out.
var collects = []string{"collect_link", "collect_transfer", "collect_push", "virtual_account"}

// noPayout are the write actions of the payments connectors Taskiem ships
// that send no money out and stand for no capability: they ask a customer
// to pay, make an account to be paid into, or keep a record at the
// provider. A payments write not named here, and not standing only for a
// collecting capability, is taken to send money out.
var noPayout = map[string]bool{
	"breet/generate_address":          true,
	"iswallet/issue_virtual_accounts": true,
	"iswallet/create_wallet":          true,
	"lenco/create_virtual_account":    true,
	"moniepointpos/request_payment":   true,
	"mpesa/stk_push":                  true,
	"mpesa/register_c2b_urls":         true,
	"mtnmomo/request_to_pay":          true,
	"opay/create_cashier_payment":     true,
	"opay/close_payment":              true,
	"opaybusiness/request_payment":    true,
	"paystack/create_recipient":       true,
	"remita/generate_invoice":         true,
	"remita/cancel_invoice":           true,
}

// spends are actions outside the payments connectors that spend the
// business's money all the same (airtime from its balance).
var spends = map[string]bool{
	"africastalking/send_airtime": true,
}

// Capability reports whether a capability sends money out: one that pays
// (a bank account, a wallet, a phone, a bill, a list) or refunds. A
// capability this build does not know, named as one that pays, counts.
func Capability(uses string) bool {
	if uses == "refund" || uses == "pay_many" || strings.HasPrefix(uses, "pay_") {
		return true
	}
	spec, ok := capability.Get(uses)
	return ok && spec.IsPayout()
}

// Action reports whether an action of the connector with manifest m sends
// money out, or may.
func Action(m *connector.Manifest, action string) bool {
	if m == nil {
		return false
	}
	if spends[m.ID+"/"+action] {
		return true
	}
	if m.Category != "payments" {
		return false
	}
	a, ok := m.Actions[action]
	if ok && !a.Class.IsWrite() {
		return false
	}
	if noPayout[m.ID+"/"+action] {
		return false
	}
	// What the rail itself says the action stands for.
	var stands []string
	for name, cm := range m.Capabilities {
		if cm.Action == action || slices.ContainsFunc(cm.Steps, func(s connector.CapabilityStep) bool { return s.Action == action }) {
			stands = append(stands, name)
		}
	}
	if len(stands) == 0 {
		return true
	}
	return slices.ContainsFunc(stands, func(name string) bool { return !slices.Contains(collects, name) })
}

// Step reports whether a step of a definition, as written or as expanded,
// sends money out. A connector Taskiem cannot find counts only when the
// step is marked as a paying capability's.
func Step(st *wd.Step, reg connector.Lookup) bool {
	switch st.Type {
	case "capability":
		return Capability(st.Uses)
	case "connector":
		if st.Capability != nil && Capability(st.Capability.Uses) {
			// The composite's earlier calls (a saved recipient) send none.
			if c, ok := reg.Get(st.Connector); ok {
				return Action(c.Manifest, st.Action)
			}
			return true
		}
		c, ok := reg.Get(st.Connector)
		if !ok {
			return false
		}
		if Action(c.Manifest, st.Action) {
			return true
		}
		return st.Compensate != nil && Action(c.Manifest, st.Compensate.Action)
	}
	return false
}

// Steps are the ids of a definition's steps that send money out.
func Steps(def *wd.Definition, reg connector.Lookup) []string {
	var out []string
	def.Walk(func(st *wd.Step) {
		if Step(st, reg) {
			out = append(out, st.ID)
		}
	})
	return out
}

// Behind are the approval steps a step sits behind: those it needs, or
// that a step it needs does, or that a step enclosing it does, nearest
// first. A step runs only after each of them was decided; whether one was
// approved is the run's to say.
func Behind(def *wd.Definition, id string) []string {
	var out []string
	seen := map[string]bool{}
	var visit func(id string)
	visit = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		st := def.Step(id)
		if st == nil {
			return
		}
		for _, n := range st.Needs {
			if s := def.Step(n); s != nil && s.Type == "approval" && !slices.Contains(out, n) {
				out = append(out, n)
			}
			visit(n)
		}
		if par := def.Parent(id); par != nil {
			visit(par.ID)
		}
	}
	visit(id)
	return out
}

// bound are, for each paying capability, the inputs an approval is bound
// to: the amount, and where the money goes.
var bound = map[string][]string{
	"pay_bank":         {"amount_kobo", "bank_code", "account_number"},
	"pay_wallet":       {"amount_kobo", "wallet_id"},
	"pay_mobile_money": {"amount_kobo", "msisdn"},
	"pay_bill":         {"amount_kobo", "biller_id", "customer"},
	"refund":           {"payment_id", "amount_kobo"},
}

// Facts are what a step about to send money out sends: the values an
// approver must have been shown, and the amount where Taskiem can read
// one (Known).
type Facts struct {
	// Values are the amounts and destinations, each said with its field.
	Values []Value
	// Kobo is the money sent, when Known.
	Kobo  int64
	Known bool
}

// Value is one value a paying step sends.
type Value struct {
	Field string
	V     any
}

// FactsOf reads what a paying step sends. For a capability's step
// (uses not ""), from its capability input: the amount and the
// destination. For a rail's own action, from its input as authored and
// as resolved: every value the run gave it (an expression's), since which
// of them is the amount or the account is the rail's own business; the
// values its author wrote in were published by an owner with a passkey.
func FactsOf(uses string, authored, resolved map[string]any) Facts {
	var f Facts
	if uses == "pay_many" {
		items, _ := resolved["items"].([]any)
		f.Known = len(items) > 0
		for i, it := range items {
			m, _ := it.(map[string]any)
			kobo, ok := wholeNumber(m["amount_kobo"])
			if !ok {
				f.Known = false
			}
			f.Kobo += kobo
			for _, k := range []string{"amount_kobo", "bank_code", "account_number"} {
				f.Values = append(f.Values, Value{Field: fmt.Sprintf("items[%d].%s", i, k), V: m[k]})
			}
		}
		return f
	}
	if fields, ok := bound[uses]; ok {
		for _, k := range fields {
			v, has := resolved[k]
			if !has && uses == "refund" && k == "amount_kobo" {
				continue // the whole payment
			}
			f.Values = append(f.Values, Value{Field: k, V: v})
		}
		if kobo, ok := wholeNumber(resolved["amount_kobo"]); ok {
			f.Kobo, f.Known = kobo, true
		}
		return f
	}
	// A rail's own action (or a capability this build has no list for).
	leaves(authored, resolved, "", false, &f.Values)
	return f
}

// leaves collects the resolved values at the places the authored input
// gave an expression (or under one), and at places it did not write at
// all. A value written into the definition is left out.
func leaves(authored, resolved any, path string, run bool, out *[]Value) {
	run = run || authored == nil || expr.IsExpr(authored)
	switch r := resolved.(type) {
	case map[string]any:
		am, _ := authored.(map[string]any)
		for _, k := range sortedKeys(r) {
			leaves(am[k], r[k], join(path, k), run && am == nil, out)
		}
	case []any:
		al, _ := authored.([]any)
		for i, v := range r {
			var a any
			if i < len(al) {
				a = al[i]
			}
			leaves(a, v, fmt.Sprintf("%s[%d]", path, i), run && al == nil, out)
		}
	case nil:
	default:
		if run {
			*out = append(*out, Value{Field: path, V: resolved})
		}
	}
}

func join(path, k string) string {
	if path == "" {
		return k
	}
	return path + "." + k
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Shown reports the first of the facts' values an approval's subject (what
// its approvers were shown) does not carry, or "" when it carries each.
// A number is carried as itself, or as naira for an amount in kobo; a
// text as itself.
func Shown(subject map[string]any, f Facts) string {
	var have []any
	collect(subject, &have)
	for _, v := range f.Values {
		if !slices.ContainsFunc(have, func(h any) bool { return same(h, v.V, strings.HasSuffix(v.Field, "kobo")) }) {
			return v.Field
		}
	}
	return ""
}

func collect(v any, out *[]any) {
	switch x := v.(type) {
	case map[string]any:
		for _, e := range x {
			collect(e, out)
		}
	case []any:
		for _, e := range x {
			collect(e, out)
		}
	case nil:
	default:
		*out = append(*out, x)
	}
}

// same reports whether a shown value is the value sent.
func same(shown, sent any, kobo bool) bool {
	if a, ok := number(sent); ok {
		b, ok := number(shown)
		if !ok {
			return false
		}
		return a == b || kobo && math.Round(b*100) == a
	}
	a, ok := sent.(string)
	if !ok {
		return sent != nil && fmt.Sprint(shown) == fmt.Sprint(sent)
	}
	b, ok := shown.(string)
	return ok && a != "" && a == b
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint64:
		return float64(x), true
	case float64:
		return x, true
	case jsonNumber:
		f, err := x.Float64()
		return f, err == nil
	}
	return 0, false
}

type jsonNumber interface{ Float64() (float64, error) }

func wholeNumber(v any) (int64, bool) {
	f, ok := number(v)
	if !ok || f != math.Trunc(f) || f <= 0 {
		return 0, false
	}
	return int64(f), true
}

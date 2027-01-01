package api

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Invoices from chat (decision 0045, T3): "invoice Ada 25,000 for 5 bags
// of rice" asks for Ada's phone number or email, shows the invoice and
// sends it on Yes. Members with invoice.manage only. The customer's name
// and address wait sealed in the session, as a run's inputs do.

// chatInvoice is an invoice being made in chat.
type chatInvoice struct {
	Name       map[string]any `json:"name"` // sealed
	AmountKobo int64          `json:"amount_kobo"`
	For        string         `json:"for,omitempty"`
	Contact    map[string]any `json:"contact,omitempty"` // sealed
	Email      bool           `json:"email,omitempty"`
	// LinkKey and LinkName are the linked business the invoice is for
	// (customer key link:<id>): it goes into their bills, with no phone or
	// email asked. Pick is the linked businesses the name could mean, while
	// the person says which.
	LinkKey  string       `json:"link_key,omitempty"`
	LinkName string       `json:"link_name,omitempty"`
	Pick     []linkedPick `json:"pick,omitempty"`
	// Saved: the customer came from a saved person (@acme), so saving them
	// is not offered after.
	Saved bool `json:"saved,omitempty"`
	// Place is the customer's address from the saved person (sealed),
	// printed on the invoice (build plan H6).
	Place map[string]any `json:"place,omitempty"`
	// Lines are the invoice's lines when several were said (VC3,
	// invoice_lines.go); AmountKobo is then their total, For their words.
	Lines []invoicing.Line `json:"lines,omitempty"`
	// DueOn and DueTime are when it is due, when its words said ("by
	// Friday 5pm": chat_debtors.go debtDue).
	DueOn   string `json:"due_on,omitempty"`
	DueTime string `json:"due_time,omitempty"`
}

// linkedPick is a linked business an invoice's customer name could mean.
type linkedPick struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// linkedCustomersNamed lists the linked businesses, active and buying from
// us, that a customer name typed in chat could mean: the one whose name is
// the same, else those whose names have every word of it.
func (s *Server) linkedCustomersNamed(ctx context.Context, c *chat, name string) ([]linkedPick, error) {
	var list []links.Link
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		list, _, err = links.ListTx(ctx, tx)
		return err
	}); err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(name))
	if len(words) == 0 {
		return nil, nil
	}
	var all, exact []linkedPick
	for _, l := range list {
		if l.State != links.Active || l.Role != links.RoleCustomer && l.Role != links.RoleBoth {
			continue
		}
		lower := strings.ToLower(l.Name)
		if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(lower, w) }) {
			p := linkedPick{Key: "link:" + l.Business.String(), Name: l.Name}
			all = append(all, p)
			if strings.EqualFold(strings.TrimSpace(l.Name), strings.TrimSpace(name)) {
				exact = append(exact, p)
			}
		}
	}
	if len(exact) == 1 {
		return exact, nil
	}
	return all, nil
}

var invoiceAmount = regexp.MustCompile(`^(?i)(?:₦|n|ngn)?\s*(\d{1,3}(?:,\d{3})+|\d+)(?:\.(\d{1,2}))?(k)?$`)

// moneyInName is a word of a customer's name that is an amount of money:
// "5,000", "₦500".
var moneyInName = regexp.MustCompile(`^(?i)(?:(?:₦|n|ngn)?\d{1,3}(?:,\d{3})+(?:\.\d{1,2})?|₦\d+(?:\.\d{1,2})?k?)[.,]?$`)

// nameThenPhone is a customer's name with their phone number after it.
var nameThenPhone = regexp.MustCompile(`^(.*\pL.*?)[\s,:]+(\+?\d(?:[\s-]?\d){9,14})$`)

// parseInvoiceCommand reads "invoice <name> <amount> [for <what>]" (or
// "bill …"): the customer's name as typed, the amount in kobo, and what
// it is for.
func parseInvoiceCommand(text string) (name string, kobo int64, what string, ok bool) {
	fields := strings.Fields(text)
	if len(fields) < 3 {
		return "", 0, "", false
	}
	switch strings.ToLower(fields[0]) {
	case "invoice", "bill":
	default:
		return "", 0, "", false
	}
	return parseInvoiceArgs(fields[1:], nil)
}

// parseInvoiceArgs reads what follows the command word: "<name> <amount>
// [for <what>]", "for" being English's or one of forWords (another
// language's, folded: engine/lang ForWords).
func parseInvoiceArgs(rest, forWords []string) (name string, kobo int64, what string, ok bool) {
	for i := range rest {
		if isForWord(rest[i], forWords) && i+1 < len(rest) {
			what = strings.Join(rest[i+1:], " ")
			rest = rest[:i]
			break
		}
	}
	// "25,000 by Friday": when it is due, said after the amount.
	for i := 1; i < len(rest); i++ {
		if w := strings.ToLower(rest[i]); (w == "by" || w == "due") && (invoiceAmount.MatchString(rest[i-1]) || strings.EqualFold(rest[i-1], "naira")) {
			what = strings.TrimSpace(what + " " + strings.Join(rest[i:], " "))
			rest = rest[:i]
			break
		}
	}
	rest = invoiceOrder(rest)
	if len(rest) < 2 {
		return "", 0, "", false
	}
	m := invoiceAmount.FindStringSubmatch(rest[len(rest)-1])
	if m == nil {
		return "", 0, "", false
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(m[1], ",", ""), 10, 64)
	if err != nil {
		return "", 0, "", false
	}
	kobo = n * 100
	if m[2] != "" {
		frac := m[2]
		if len(frac) == 1 {
			frac += "0"
		}
		k, _ := strconv.ParseInt(frac, 10, 64)
		kobo += k
	}
	if m[3] != "" {
		kobo *= 1000
	}
	name = strings.Join(rest[:len(rest)-1], " ")
	if name == "" || kobo < 100 || kobo > invoicing.MaxTotalKobo {
		return "", 0, "", false
	}
	// An amount in the name ("Zainab cake 5,000 and delivery 1,500"): a list
	// of items that could not be read, never a customer's name.
	if slices.ContainsFunc(rest[:len(rest)-1], func(w string) bool { return moneyInName.MatchString(w) }) {
		return "", 0, "", false
	}
	return name, kobo, strings.TrimSpace(what), true
}

// invoiceOrder puts an invoice's words as "<name> <amount>", as people
// write them otherwise (the tester's, chat-understanding-plan.md): "to
// ispend 1500", "ispend 1500 naira", "of 1500 naira to ispend".
func invoiceOrder(rest []string) []string {
	isAmount := func(w string) bool { return invoiceAmount.MatchString(w) }
	isNaira := func(w string) bool {
		switch strings.ToLower(strings.Trim(w, ".,")) {
		case "naira", "ngn":
			return true
		}
		return false
	}
	out := slices.Clone(rest)
	if len(out) > 0 && strings.EqualFold(out[0], "of") {
		out = out[1:]
	}
	// "<amount> [naira] to <name>".
	for i, w := range out {
		if !strings.EqualFold(w, "to") || i == 0 || i == len(out)-1 {
			continue
		}
		before := out[:i]
		if len(before) == 2 && isNaira(before[1]) {
			before = before[:1]
		}
		if len(before) == 1 && isAmount(before[0]) {
			return append(slices.Clone(out[i+1:]), before[0])
		}
	}
	if len(out) > 0 && strings.EqualFold(out[0], "to") {
		out = out[1:]
	}
	if n := len(out); n >= 3 && isNaira(out[n-1]) && isAmount(out[n-2]) {
		out = out[:n-1]
	}
	return out
}

// isForWord is "for", or one of forWords typed with or without accents.
func isForWord(w string, forWords []string) bool {
	return strings.EqualFold(w, "for") || slices.Contains(forWords, lang.Fold(w))
}

// waInvoiceCommand starts an invoice from an idle chat; false when the
// text is not an invoice command.
func (s *Server) waInvoiceCommand(ctx context.Context, c *chat, text, cmd string) (bool, error) {
	// The word itself: "invoices", "invoiced?" are not the command.
	if first, _, _ := strings.Cut(cmd, " "); first != "invoice" && !strings.HasPrefix(cmd, "bill ") {
		return false, nil
	}
	if s.Invoices == nil {
		return false, nil
	}
	if !c.p.Can(PermInvoiceManage) {
		return true, c.say(ctx, s, c.t("wa.invoice.denied", "org", c.tenant.Name))
	}
	said, due := invoiceLinesDue(text)
	if name, lines, ok := parseInvoiceLines(said); ok {
		// Several lines, or one with how many and its price each (VC3).
		if due != "" {
			// When it is due, said after the last: read, or asked again,
			// never left out unsaid.
			if _, on, _ := s.debtDue(ctx, c, due); on == "" {
				return true, c.say(ctx, s, c.t("wa.invoice.due_unclear", "words", whatsapp.SafeText(due)))
			}
		}
		name, lines = s.invoiceNameFromBook(ctx, c, name, lines)
		lines = s.invoiceLinesAsProducts(ctx, c.tenant.ID, lines)
		var total int64
		for _, l := range lines {
			total += l.Quantity * l.UnitKobo
		}
		return true, s.waInvoiceBegin(ctx, c, name, total, invoiceLinesWords(lines), due, lines, true)
	}
	name, kobo, what, ok := parseInvoiceCommand(text)
	return true, s.waInvoiceStart(ctx, c, name, kobo, what, ok)
}

// waInvoiceWords starts an invoice from another language's command words
// (engine/lang intents/<tag>.json): "ìwé owó Ada 25,000 fún ìrẹsì";
// false when invoices are off.
func (s *Server) waInvoiceWords(ctx context.Context, c *chat, m lang.Match) (bool, error) {
	if s.Invoices == nil {
		return false, nil
	}
	if !c.p.Can(PermInvoiceManage) {
		return true, c.say(ctx, s, c.t("wa.invoice.denied", "org", c.tenant.Name))
	}
	name, kobo, what, ok := parseInvoiceArgs(strings.Fields(m.Arg), lang.ForWords(m.Language))
	return true, s.waInvoiceStart(ctx, c, name, kobo, what, ok)
}

// waInvoiceStart asks for the customer's address of an invoice command
// read (ok), or says how to write one.
func (s *Server) waInvoiceStart(ctx context.Context, c *chat, name string, kobo int64, what string, ok bool) error {
	return s.waInvoiceBegin(ctx, c, name, kobo, what, "", nil, ok)
}

// waInvoiceBegin is an invoice's start: one amount, or its lines, with
// when they are due as said after them ("by Friday"; "" for not said).
func (s *Server) waInvoiceBegin(ctx context.Context, c *chat, name string, kobo int64, what, due string, lines []invoicing.Line, ok bool) error {
	if !ok {
		return c.say(ctx, s, c.t("wa.invoice.how"))
	}
	// "invoice @acme 250k": a saved person, its name and its email or
	// phone (saved objects S2, §6.3).
	if strings.HasPrefix(name, "@") {
		if done, err := s.waInvoiceSaved(ctx, c, strings.TrimPrefix(name, "@"), kobo, what); done || err != nil {
			return err
		}
		name = strings.TrimPrefix(name, "@")
	}
	// "invoice Chidi 0803 123 4567 25,000": where it goes, said with the
	// name, is not asked again.
	phone := ""
	if m := nameThenPhone.FindStringSubmatch(name); m != nil {
		if p, err := sender.NormalisePhone(m[2], s.smsCountries()); err == nil {
			name, phone = m[1], p
		}
	}
	inv := &chatInvoice{AmountKobo: kobo, For: what, Lines: lines}
	if lines == nil {
		inv.For, inv.DueOn, inv.DueTime = s.debtDue(ctx, c, what)
	} else if due != "" {
		_, inv.DueOn, inv.DueTime = s.debtDue(ctx, c, due)
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		var err error
		if inv.Name, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "name", sender.CleanName(name)); err != nil || phone == "" {
			return err
		}
		inv.Contact, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "phone", phone)
		return err
	}); err != nil {
		return err
	}
	if phone != "" {
		return s.waInvoiceConfirm(ctx, c, inv, sender.CleanName(name), phone)
	}
	// A business the owner is linked with, who buys from them, is invoiced
	// as a bill in its own account: no phone or email to ask.
	linked, err := s.linkedCustomersNamed(ctx, c, name)
	if err != nil {
		return err
	}
	switch {
	case len(linked) == 1:
		inv.LinkKey, inv.LinkName = linked[0].Key, linked[0].Name
		return s.waInvoiceConfirmLinked(ctx, c, inv)
	case len(linked) > 1:
		inv.Pick = linked[:min(len(linked), 8)]
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Invoice: inv}, waPendingTTL); err != nil {
			return err
		}
		var list []string
		for i, p := range inv.Pick {
			list = append(list, fmt.Sprintf("%d. %s", i+1, whatsapp.SafeText(p.Name)))
		}
		return c.say(ctx, s, c.t("wa.invoice.pick_linked", "name", whatsapp.SafeText(sender.CleanName(name)), "list", strings.Join(list, "\n")))
	}
	// A customer already invoiced by that very name (the tester's ispend,
	// chat-understanding-plan.md): to their email or phone, read back for
	// Yes, nothing asked.
	if done, err := s.waInvoiceKnown(ctx, c, inv, name); done || err != nil {
		return err
	}
	if err := s.saveSession(ctx, c, stateCollecting, chatData{Invoice: inv}, waPendingTTL); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.invoice.contact", "name", whatsapp.SafeText(sender.CleanName(name))))
}

// invoiceDraft is the invoice a chat's draws up: its lines when several
// were said, else one line of its amount and what it is for.
func invoiceDraft(cust invoicing.Customer, inv *chatInvoice) invoicing.Draft {
	if len(inv.Lines) > 0 {
		return invoicing.Draft{Customer: cust, Lines: inv.Lines, DueOn: inv.DueOn, DueTime: inv.DueTime}
	}
	return invoicing.Draft{Customer: cust, AmountKobo: inv.AmountKobo, Description: inv.For, DueOn: inv.DueOn, DueTime: inv.DueTime}
}

// waInvoiceKnown readies an invoice to the one customer known by the name
// itself, with an email or a phone, and asks Yes; false when there is no
// such customer, or more than one (their address is asked, as before).
func (s *Server) waInvoiceKnown(ctx context.Context, c *chat, inv *chatInvoice, name string) (bool, error) {
	if s.Invoices == nil {
		return false, nil
	}
	found, best, err := s.waFindDebtor(ctx, c, sender.CleanName(name))
	if err != nil || !takeOne(found, best, true) {
		return false, err
	}
	f := found[0]
	addr, isEmail := f.Email, f.Email != ""
	if addr == "" {
		addr = f.Phone
	}
	if addr == "" {
		return false, nil
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		cat := "phone"
		if isEmail {
			cat = "email"
		}
		var err error
		if inv.Name, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "name", f.Name); err != nil {
			return err
		}
		inv.Contact, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, cat, addr)
		return err
	}); err != nil {
		return true, err
	}
	inv.Email = isEmail
	return true, s.waInvoiceConfirm(ctx, c, inv, f.Name, addr)
}

// waInvoiceConfirmLinked shows an invoice for a linked business and waits
// for Yes.
func (s *Server) waInvoiceConfirmLinked(ctx context.Context, c *chat, inv *chatInvoice) error {
	inv.Pick = nil
	if err := s.saveSession(ctx, c, stateConfirming, chatData{Invoice: inv, Nonce: uuid.NewString()}, waPendingTTL); err != nil {
		return err
	}
	what := inv.For
	if what == "" {
		what = c.t("wa.invoice.amount_due")
	}
	return c.say(ctx, s, c.t("wa.invoice.confirm_linked", "name", whatsapp.SafeText(inv.LinkName), "amount", invoicing.Naira(inv.AmountKobo),
		"for", whatsapp.SafeText(what))+invoiceDue(c, inv), confirmButtons(c)...)
}

// waInvoiceConfirm shows an invoice to a customer's address and waits for
// Yes.
func (s *Server) waInvoiceConfirm(ctx context.Context, c *chat, inv *chatInvoice, name, addr string) error {
	data := chatData{Invoice: inv, Nonce: uuid.NewString()}
	if err := s.saveSession(ctx, c, stateConfirming, data, waPendingTTL); err != nil {
		return err
	}
	what := inv.For
	if what == "" {
		what = c.t("wa.invoice.amount_due")
	}
	return c.say(ctx, s, c.t("wa.invoice.confirm", "name", whatsapp.SafeText(name), "to", maskAddress(addr), "amount", invoicing.Naira(inv.AmountKobo),
		"for", whatsapp.SafeText(what))+invoiceDue(c, inv), confirmButtons(c)...)
}

// invoiceDue is when an invoice is due as its read-back says it, " Due Fri
// 25 Dec, 5:00 pm."; "" when none was said.
func invoiceDue(c *chat, inv *chatInvoice) string {
	if inv.DueOn == "" {
		return ""
	}
	return " " + c.t("wa.debt.due_on", "date", dueDate(c, inv.DueOn, inv.DueTime))
}

// waInvoiceSaved starts an invoice to a saved person: its title as the
// customer's name, its email (else its phone) where it goes. The
// business's own saved thing is taken over one's own of the same name;
// one's own gives the business only the copy on the invoice (§5.3). A
// thing of another kind says it cannot be invoiced; one with no email or
// phone asks for one, as a typed name does. A name nothing is saved by is
// said, unless a customer has that very name (read as them); false also
// when the words after the @ are no saved thing's name at all (read as a
// typed name).
func (s *Server) waInvoiceSaved(ctx context.Context, c *chat, typed string, kobo int64, what string) (bool, error) {
	name, err := saved.Name(typed)
	if err != nil {
		return false, nil //nolint:nilerr // not a saved thing's name: a typed one
	}
	got, err := s.savedFind(ctx, c, name)
	if err != nil {
		return true, err
	}
	if first, rest, ok := strings.Cut(strings.TrimSpace(typed), " "); len(got) == 0 && ok {
		// "invoice @ade bookings 50k": one of a Smarto's own.
		if n, err := saved.Name(first); err == nil {
			found, err := s.savedFind(ctx, c, n)
			if err != nil {
				return true, err
			}
			ids, err := s.smartCalled(ctx, c, found, saved.NeedPerson, rest)
			if err != nil {
				return true, err
			}
			if len(ids) > 0 {
				name, got = n, found
			}
			if len(ids) == 1 && c.smartChoice == uuid.Nil {
				c.smartChoice = ids[0]
			}
		}
	}
	if len(got) == 0 {
		// Nothing saved by it, but a customer by that very name ("an
		// invoice of 1500 naira to @iSpend", the tester's): them.
		if found, best, err := s.waFindDebtor(ctx, c, typed); err != nil || takeOne(found, best, true) {
			return false, err
		}
		return true, c.say(ctx, s, c.t("wa.saved.share_none", "name", name))
	}
	one, ok, err := s.savedPickOne(ctx, c, chatSavedPick{Kind: "invoice", Name: name, Kobo: kobo, What: what}, got)
	if !ok || err != nil {
		return true, err
	}
	// An invoice goes to an email first: one with an email is meant before
	// one with only a phone; which of two is asked, unless the message says
	// ("to @ade bookings").
	c.smartPrefer = func(p saved.Part) bool { v, _ := p.Details["email"].(string); return v != "" }
	defer func() { c.smartPrefer = nil }()
	if one, ok, err = s.smartFor(ctx, c, one, saved.NeedPerson, what+"\n"+c.in.Text+"\n"+c.engineText, chatSavedPick{Kind: "invoice", Name: name, Kobo: kobo, What: what}); !ok || err != nil {
		return true, err
	}
	x := one.row
	if x.Kind != saved.KindPerson {
		return true, c.say(ctx, s, c.t("wa.invoice.saved_kind", "name", x.Name, "kind", savedKindWords(x)))
	}
	str := func(k string) string { v, _ := x.Details[k].(string); return v }
	addr, isEmail := str("email"), true
	if addr == "" {
		addr, isEmail = str("phone"), false
	}
	inv := &chatInvoice{AmountKobo: kobo, Saved: true}
	inv.For, inv.DueOn, inv.DueTime = s.debtDue(ctx, c, what)
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		var err error
		if inv.Name, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "name", sender.CleanName(x.Title)); err != nil {
			return err
		}
		// Where they are, from the saved person's (or business's) place:
		// printed on the invoice.
		if place := strings.TrimSpace(str("address")); place != "" {
			if inv.Place, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, "address", truncRunes(place, invoicing.MaxAddress)); err != nil {
				return err
			}
		}
		if addr == "" {
			return nil
		}
		cat := "phone"
		if isEmail {
			cat = "email"
		}
		inv.Contact, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, cat, addr)
		return err
	}); err != nil {
		return true, err
	}
	if addr == "" {
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Invoice: inv}, waPendingTTL); err != nil {
			return true, err
		}
		return true, c.say(ctx, s, c.t("wa.invoice.contact", "name", whatsapp.SafeText(x.Title)))
	}
	inv.Email = isEmail
	return true, s.waInvoiceConfirm(ctx, c, inv, x.Title, addr)
}

// savedKindWords is what a saved thing is, as a sentence names it: "a
// place", "a bank account", "a car".
func savedKindWords(x savedRow) string {
	switch x.Kind {
	case saved.KindCustom:
		if x.KindName != "" {
			return "a " + strings.ToLower(x.KindName)
		}
		return "one of your own kinds"
	case saved.KindBankAccount:
		return "a bank account"
	case saved.KindPerson:
		return "a person"
	case saved.KindPlace:
		return "a place"
	case saved.KindText:
		return "a text"
	case saved.KindFile:
		return "a photo or document"
	case saved.KindProviderAccount:
		return "an account with a provider"
	case saved.KindSmart:
		// Its parts' labels: "a group of GTB, MTN, home".
		if x.Hint != "" {
			return "a group of " + strings.ReplaceAll(x.Hint, " · ", ", ")
		}
		return "a group of saved things"
	}
	return "a saved thing"
}

// waInvoiceReply takes the customer's address, then Yes or No.
func (s *Server) waInvoiceReply(ctx context.Context, c *chat, text, cmd string) error {
	inv := c.data.Invoice
	name, err := s.openString(ctx, c, inv.Name)
	if err != nil {
		return err
	}
	if c.state == stateCollecting {
		// Which linked business was meant, by its number.
		if n, err := strconv.Atoi(strings.TrimSpace(text)); len(inv.Pick) > 0 && err == nil && n >= 1 && n <= len(inv.Pick) {
			inv.LinkKey, inv.LinkName = inv.Pick[n-1].Key, inv.Pick[n-1].Name
			return s.waInvoiceConfirmLinked(ctx, c, inv)
		}
		inv.Pick = nil // an address typed instead: someone else
		addr, isEmail := "", false
		if e, err := sender.NormaliseEmail(strings.TrimSpace(text)); err == nil && strings.Contains(text, "@") {
			addr, isEmail = e, true
		} else if p, err := sender.NormalisePhone(strings.TrimSpace(text), s.smsCountries()); err == nil {
			addr = p
		}
		if addr == "" {
			switch strings.Trim(cmd, ".!") {
			case "no", "n", "stop", "never mind", "nevermind", "leave it":
				// Not going on with it, not a wrong number.
				if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
					return err
				}
				return c.say(ctx, s, c.t("wa.invoice.not_sent"))
			}
			return c.say(ctx, s, c.t("wa.invoice.contact_again", "name", whatsapp.SafeText(name)))
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			cat := "phone"
			if isEmail {
				cat = "email"
			}
			var err error
			inv.Contact, err = s.Store.PII.SealTx(ctx, tx, c.tenant.ID, cat, addr)
			return err
		}); err != nil {
			return err
		}
		inv.Email = isEmail
		return s.waInvoiceConfirm(ctx, c, inv, name, addr)
	}
	switch cmd {
	case "yes", "y", "send", "confirm":
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.invoice.not_sent"))
	default:
		return c.say(ctx, s, c.t("wa.invoice.confirm_reminder"), confirmButtons(c)...)
	}
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.invoice.denied", "org", c.tenant.Name))
	}
	var cust invoicing.Customer
	var addr string
	if inv.LinkKey != "" {
		// A linked business: its bills, with no address.
		name, cust = inv.LinkName, invoicing.Customer{Name: inv.LinkName, Key: inv.LinkKey}
	} else {
		var err error
		addr, err = s.openString(ctx, c, inv.Contact)
		if err != nil {
			return err
		}
		cust = invoicing.Customer{Name: name, Phone: addr}
		if inv.Email {
			cust = invoicing.Customer{Name: name, Email: addr}
		}
		if inv.Place != nil {
			if cust.Address, err = s.openString(ctx, c, inv.Place); err != nil {
				return err
			}
		}
	}
	svc := invoicing.Service{Invoices: s.Invoices}
	actor := "user:" + c.p.UserID.String()
	x, err := svc.CreateOnce(ctx, c.tenant.ID, "chat:"+c.data.Nonce, invoiceDraft(cust, inv), actor)
	if errors.Is(err, invoicing.ErrInvalid) {
		_ = s.saveSession(ctx, c, stateIdle, chatData{}, 0)
		return c.say(ctx, s, c.t("wa.invoice.refused", "reason", plainInvoiceError(err)))
	}
	if err != nil {
		return err
	}
	if c.made != nil {
		c.made("invoice", x.ID)
	}
	if c.holdSend {
		// Made, not sent: Send on the voice command sends it (D12).
		// The voice command says what was made (voiceHeldLine).
		return s.saveSession(ctx, c, stateIdle, chatData{}, 0)
	}
	sent, err := s.Invoices.Send(ctx, c.tenant.ID, x.Number, actor, "chat:"+c.data.Nonce)
	if err != nil {
		return err
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if inv.LinkKey != "" {
		return c.say(ctx, s, c.t("wa.invoice.sent_linked", "number", x.Number, "name", whatsapp.SafeText(name), "amount", invoicing.Naira(x.TotalKobo)))
	}
	if len(sent.Queued) == 0 {
		return c.say(ctx, s, c.t("wa.invoice.saved_not_sent", "number", x.Number))
	}
	said := c.t("wa.invoice.sent", "number", x.Number, "name", whatsapp.SafeText(name), "amount", invoicing.Naira(x.TotalKobo))
	// A customer typed, not saved: offered as @name for next time (saved
	// objects S3's saving after an action, first for invoices).
	if !inv.Saved && addr != "" {
		if offered, err := s.offerSaveCustomer(ctx, c, x.CustomerID(), name, addr, inv.Email, said); offered || err != nil {
			return err
		}
	}
	return c.say(ctx, s, said)
}

func (s *Server) openString(ctx context.Context, c *chat, env map[string]any) (string, error) {
	var out string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		v, err := s.Store.PII.OpenTx(ctx, tx, c.tenant.ID, env)
		if errors.Is(err, pii.ErrErased) {
			return nil
		}
		out, _ = v.(string)
		return err
	})
	return out, err
}

// maskAddress shows enough of a phone or email to recognise it.
func maskAddress(a string) string {
	if at := strings.IndexByte(a, '@'); at > 0 {
		return a[:1] + "•••" + a[at:]
	}
	if len(a) > 4 {
		return "•••" + a[len(a)-4:]
	}
	return a
}

// smsCountries are the calling codes SMS may go to: the deployment's, or
// Nigeria's.
func (s *Server) smsCountries() []string {
	if s.Invoices != nil && s.Invoices.Messages != nil && len(s.Invoices.Messages.Countries) > 0 {
		return s.Invoices.Messages.Countries
	}
	return []string{"234"}
}

// truncRunes is s cut to n characters at most.
func truncRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

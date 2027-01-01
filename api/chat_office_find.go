package api

// What was read of one's staff, payroll, lists, saved things, automations,
// account or a page (chat_office_said.go), made the chat's own command for
// the one meant; or a question, when it is not sure which; or what is said
// back, with the page it is done on (docs/spec/voice.md §46, VT7).

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// chatPage is a page of Taskiem as people call it, and who may open it.
type chatPage struct {
	key, path, title string
	names            []string
	may              func(*Server, *chat, areas.State) bool
}

func anyPerm(ps ...string) func(*Server, *chat, areas.State) bool {
	return func(_ *Server, c *chat, _ areas.State) bool { return slices.ContainsFunc(ps, c.p.Can) }
}

// mayApprovals: those who decide approvals, those with a business role a
// step may name and those who work the shop's orders among them.
func mayApprovals(_ *Server, c *chat, _ areas.State) bool {
	return c.p.mayDecideAny() || c.p.Can(PermWorkflowPublish)
}

func pageOwner(_ *Server, c *chat, _ areas.State) bool { return isOwner(c.p) }

// officePages are the pages opened by name, with the rights their place in
// the menu asks for (web/src/App.tsx).
var officePages = []chatPage{
	{"home", "/home", "Home", []string{"home", "today", "main", "start", "homepage"}, anyone},
	{"chat", "/chat", "Chat", []string{"chat", "chats", "messages", "inbox"}, anyone},
	{"tasks", "/tasks", "Tasks", []string{"tasks", "task", "staff tasks", "to do", "to do list"}, anyone},
	{"approvals", "/approvals", "Approvals", []string{"approvals", "approval"}, mayApprovals},
	{"orders", "/storefront/orders", "Orders", []string{"orders", "order", "order list"}, permIn(PermOrders+"|"+PermStorefrontManage, areas.Orders)},
	{"bookings", "/storefront/bookings", "Bookings", []string{"bookings", "booking", "appointments", "calendar", "diary"}, permIn(PermStorefrontManage, areas.Storefront)},
	{"riders", "/storefront/riders", "Riders", []string{"riders", "rider"}, permIn(PermOrders+"|"+PermStorefrontManage, areas.Orders)},
	{"deliveries", "/storefront/deliveries", "Deliveries", []string{"deliveries", "delivery"}, permIn(PermOrders+"|"+PermStorefrontManage, areas.Orders)},
	{"stock", "/storefront/stock", "Stock", []string{"stock", "stocks", "inventory", "store room"}, permIn(PermStorefrontManage, areas.Stock)},
	{"suppliers", "/storefront/suppliers", "Suppliers", []string{"suppliers", "supplier"}, permIn(PermStorefrontManage, areas.Stock)},
	{"pricelists", "/storefront/price-lists", "Price lists", []string{"price lists", "price list"}, permIn(PermStorefrontManage, areas.Links)},
	{"storefront", "/storefront", "Storefront", []string{"storefront", "online shop", "shop", "store", "online store", "shop settings", "website", "catalogue", "products", "product"}, permIn(PermStorefrontManage, areas.Storefront)},
	{"money", "/money", "Money", []string{"money", "sales", "cash", "finances", "finance", "accounts", "books", "expenses", "spending"}, permIn(PermInvoiceRead, areas.Money)},
	{"owed", "/money/owed", "Debtors", []string{"debts", "who owes you", "who owes me", "who owes us", "debt book", "credit"}, permIn(PermInvoiceRead, areas.Money)},
	{"transactions", "/money/transactions", "Transactions", []string{"transactions", "transaction history"}, permIn(PermInvoiceRead, areas.Money)},
	{"wallet", "/money/wallet", "Wallet", []string{"wallet", "balance", "business wallet"}, permIn(PermInvoiceRead, areas.Money)},
	{"invoices", "/invoices", "Invoices", []string{"invoices", "invoice"}, permIn(PermInvoiceRead, areas.Money)},
	{"bills", "/bills", "Bills", []string{"bills", "bill"}, permIn(PermInvoiceRead, areas.Money)},
	{"payments", "/payments", "Pay people", []string{"payments", "payment", "pay people", "transfers"}, perm(PermMoneyPay)},
	{"payroll", "/payroll", "Payroll", []string{"payroll", "salaries", "salary", "wages"}, perm(PermPayrollSee)},
	{"payrollteam", "/payroll/team", "People on payroll", []string{"payroll team", "payroll staff"}, perm(PermPayrollTeam)},
	{"mypay", "/payroll/me", "My pay", []string{"my pay", "pay", "payslip", "payslips", "salary account"}, anyone},
	{"staff", "/staff", "Staff", []string{"staff", "team", "workers", "employees", "people", "staff list"}, perm(PermMemberManage)},
	{"members", "/members", "Members & keys", []string{"members", "members and keys", "access", "roles", "permissions"}, perm(PermMemberManage)},
	{"keys", "/members", "Members & keys", []string{"api keys", "api key", "keys"}, perm(PermMemberManage)},
	{"lists", "/tables", "Tables", []string{"tables", "lists", "table", "list", "customers", "customer list"}, perm(PermTableRead)},
	{"automations", "/workflows", "Workflows", []string{"automations", "automation", "workflows", "workflow", "flows"}, perm(PermWorkflowRead)},
	{"dashboard", "/dashboard", "Dashboard", []string{"dashboard", "dashboards"}, perm(PermRunRead)},
	{"runs", "/runs", "Activity", []string{"runs", "activity", "history", "logs"}, perm(PermRunRead)},
	{"forms", "/forms", "Forms", []string{"forms", "form"}, perm(PermWorkflowRead)},
	{"templates", "/templates", "Templates", []string{"templates", "template"}, anyone},
	{"pages", "/pages", "Pages", []string{"pages", "screens"}, anyone},
	{"connections", "/connections", "Connections", []string{"connections", "integrations", "apps"}, perm(PermConnectionManage)},
	{"saved", "/settings/saved", "Saved", []string{"saved", "saved things", "saved accounts", "payees", "beneficiaries", "reminders"}, anyone},
	{"billing", "/settings/billing", "Billing", []string{"billing", "subscription", "plan", "plans"}, perm(access.BillingManage)},
	{"areas", "/settings/areas", "What your business uses", []string{"what my business uses", "what we use", "areas", "features"}, pageOwner},
	{"banks", "/settings/payments", "Payments settings", []string{"payment settings", "payments settings", "bank account", "bank accounts", "bank details"},
		func(_ *Server, c *chat, _ areas.State) bool { return c.p.Can(PermInvoiceRead) || isOwner(c.p) }},
	{"notifications", "/settings/notifications", "Notifications", []string{"notifications", "notification settings", "alerts"}, anyone},
	{"voicesettings", "/settings/voice", "Voice settings", []string{"voice settings", "voice setting"}, anyone},
	{"voice", "/voice", "Voice", []string{"voice", "voice commands", "voice notes", "what i said"}, anyone},
	{"links", "/settings/links", "Linked businesses", []string{"linked businesses", "links", "linked business"}, permIn(PermLinkManage, areas.Links)},
	{"settings", "/settings", "Settings", []string{"settings", "setting", "setup"}, anyPerm(PermSecretManage, PermWorkflowRead)},
	{"account", "/account", "Your account", []string{"account", "my account", "profile", "my profile", "security"}, anyone},
	{"reports", "/reports", "Reports", []string{"reports", "report"}, perm(PermAuditRead)},
	{"schools", "/schools", "Schools", []string{"schools", "school", "students", "student"}, permIn(PermSchoolRead, areas.Schools)},
	{"fees", "/schools/debtors", "School debtors", []string{"school debtors", "fees owed", "school fees"}, permIn(PermSchoolRead, areas.Schools)},
	{"clearance", "/schools/clearance", "Clearance", []string{"clearance", "exam clearance", "clearance list"}, permIn(PermSchoolRead, areas.Schools)},
	{"results", "/schools/results", "Results", []string{"results", "report cards"}, permIn(PermSchoolRead, areas.Schools)},
	{"desk", "/desk", "Desk", []string{"desk", "call desk"}, func(_ *Server, c *chat, on areas.State) bool {
		return on.On(areas.Ecommerce) && c.p.Can(access.DeskWork+"|"+access.DeskManage)
	}},
}

func pageByKey(key string) chatPage {
	return officePages[max(0, slices.IndexFunc(officePages, func(p chatPage) bool { return p.key == key }))]
}

// tellAt says something with the page it is done on.
func (s *Server) tellAt(ctx context.Context, c *chat, page, action, tell string) namedOut {
	out := namedOut{Tell: tell, Action: action}
	if p := pageByKey(page); page != "" && p.may(s, c, s.chatAreas(ctx, c)) {
		out.Open = &p
	}
	return out
}

// officeKept are typed commands that do as they always did.
var officeKept = []*regexp.Regexp{payrollShowWords, payrollMonthWords, payrollApproveWords, payrollLockWords, payrollRejectWords, payrollPrepareWords, payrollAddWords, payrollEndWords,
	payrollPayWords, payrollMoveWords, payrollBankWords, payrollMineWords, payrollBonusWords, payrollGiveWords, payrollDeductWord, payrollLeaveWords, payrollBackWords,
	inviteRe, regexp.MustCompile(`(?i)^\s*invite\b`), runAutoRe, savedSaveWords, officeRemindCmd, addColumnRe}

// officeWords reads a sentence of the office; false when it is none, and
// is read as before.
func (s *Server) officeWords(ctx context.Context, c *chat, text string, said bool) (namedOut, bool, error) {
	no := namedOut{}
	if c.p == nil || c.tenant.ID == uuid.Nil || c.p.you || c.p.UserID == uuid.Nil {
		return no, false, nil
	}
	if !said && slices.ContainsFunc(officeKept, func(re *regexp.Regexp) bool { return re.MatchString(text) }) {
		return no, false, nil
	}
	if said {
		return s.officeWide(ctx, c, text)
	}
	n, ok := readOffice(text)
	if !ok {
		return no, false, nil
	}
	out, ok, err := s.officeOut(ctx, c, text, n, said)
	if ok && !said && out.Cmd != "" && matchKey(out.Cmd) == matchKey(text) {
		return no, false, nil // the chat's own command
	}
	return out, ok, err
}

// officeWide is what a sentence said aloud is found to be, of all it may
// be.
func (s *Server) officeWide(ctx context.Context, c *chat, text string) (namedOut, bool, error) {
	world := s.everydayWorldOf(ctx, c)
	for _, n := range readOfficeWide(text, func(part string) bool { return officeAside(part, world) }) {
		if out, ok, err := s.officeOut(ctx, c, text, n, true); ok || err != nil {
			return out, ok, err
		}
	}
	return namedOut{}, false, nil
}

// officeAside reports whether a part of what was said is only by the way:
// with no figure in it, and nothing to be done or recorded.
func officeAside(part string, world everydayWorld) bool {
	if loFig.MatchString(part) || loEach.MatchString(part) || loWhen.MatchString(part+" 1234567") && !loWhen.MatchString(part) {
		return false
	}
	if _, ok := everyday(part, world); ok {
		return false
	}
	if _, ok := readNamed(part); ok {
		return false
	}
	if n, ok := readShop(part); ok && n.Do != linkedTell {
		return false
	}
	n, ok := readOffice(part)
	return !ok || !n.Sure
}

var autoByName = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:run|start)\s+(.+?)[\s.!]*$`)

func (s *Server) officeOut(ctx context.Context, c *chat, text string, n officeSaid, said bool) (namedOut, bool, error) {
	no := namedOut{}
	on := s.chatAreas(ctx, c)
	switch n.Do {
	case officeSay:
		if n.Action == "pay.payroll" {
			// "run payroll", where an automation is called that.
			if m := autoByName.FindStringSubmatch(text); m != nil {
				if out, ok, err := s.autoOut(ctx, c, officeSaid{Do: officeRun, What: m[1]}, said); err != nil || ok && out.Cmd != "" {
					return out, ok, err
				}
			}
		}
		return s.officeSays(ctx, c, on, n, said)
	case officeTask:
		return s.taskWordsOut(ctx, c, n)
	case officeRemind:
		return s.remindOut(c, n), true, nil
	case officeStop, officeDone:
		return s.taskFound(ctx, c, n)
	case officeInvite, officeHow:
		return s.inviteOut(ctx, c, n, said)
	case officeHandover:
		a, _ := chatActionByID("sales.handover")
		if !s.mayAct(c, on, a) {
			return no, false, nil
		}
		out := namedOut{Tell: c.t("wa.office.handover"), Action: a.ID, Open: &chatPage{path: "/chat?with=taskiem&tool=handover", title: "Hand over"}}
		if n.Who != "" {
			out.Tell = c.t("wa.office.handover_to", "name", whatsapp.SafeText(n.Who))
		}
		return out, true, nil
	case officeWhoIn, officeWhoPaid:
		return s.teamAsked(ctx, c, on, n)
	case officeSaveWhat:
		return namedOut{
			Ask: c.t("wa.office.save_what", "name", whatsapp.SafeText(n.Who), "what", n.Field), More: true,
			Kind: "waiting", Action: "saved.add",
		}, true, nil
	case officePay:
		if !n.Sure {
			if hit, err := s.onTeam(ctx, c, n.Who); err != nil || !hit {
				return no, false, err
			}
		}
		if out, off := s.payrollOff(ctx, c, n.Who); off {
			return out, true, nil
		}
		if n.Kobo > 0 && strings.HasPrefix(n.Say, "add ") {
			// Pay is put in on the form, with the bank account.
			n.Say = "add " + n.Who + " to payroll"
		}
		return namedOut{Cmd: n.Say, Kind: "waiting", Action: "pay.payroll"}, true, nil
	case officeListNew:
		if !c.p.Can(PermTableEdit) {
			return namedOut{
				Tell:   c.t("wa.tablemake.denied", "org", c.tenant.Name),
				Action: "lists.new",
			}, true, nil
		}
		return namedOut{Cmd: strings.TrimSpace("new list " + n.What), Kind: "waiting", Action: "lists.new"}, true, nil
	case officeListAdd:
		return s.listAddOut(ctx, c, n)
	case officeListSee:
		return s.listSeeOut(ctx, c, n)
	case officeDetail, officeExpires, officeShare:
		return s.savedOut(ctx, c, n, said)
	case officeSave:
		return s.saveOut(c, n), true, nil
	case officeRun, officeEnd:
		return s.autoOut(ctx, c, n, said)
	case officeRan:
		list, err := s.autosOf(ctx, c)
		list = autosLike(list, n.What)
		if len(list) == 0 {
			return no, false, err
		}
		if len(list) == 1 {
			return namedOut{Cmd: "did " + list[0].Name + " run?", Kind: "read", Action: autoStatus}, true, nil
		}
		return namedOut{Cmd: "status", Kind: "read", Action: autoStatus}, true, nil
	case officeBuild:
		if !said {
			return no, false, nil // typed, the builder reads it itself
		}
		if _, ok := waBuildGoal(n.What, normalizeCommand(n.What)); !ok {
			n.What = "automate " + n.What
		}
		return namedOut{Cmd: n.What, Kind: "waiting", Action: "auto.build"}, true, nil
	case officeLink:
		if a, _ := chatActionByID("money.invoice"); !s.mayAct(c, on, a) {
			return no, false, nil
		}
		if n.Who == "" {
			return namedOut{
				Ask: c.t("wa.office.link_who", "amount", naira(n.Kobo)), More: true,
				Action: "money.invoice",
			}, true, nil
		}
		return namedOut{Cmd: "invoice " + n.Who + " " + saidNaira(n.Kobo), Kind: "waiting", Action: "money.invoice"}, true, nil
	case officeRefund:
		return s.refundOut(ctx, c, on, n, said)
	case officeMessage:
		return s.messageOut(ctx, c, n)
	case officePage:
		p := pageByKey(n.Page)
		if !p.may(s, c, on) {
			return namedOut{Tell: c.t("wa.office.page_denied", "page", p.title, "org", c.tenant.Name)}, true, nil
		}
		return namedOut{Tell: c.t("wa.office.page", "page", p.title), Open: &p}, true, nil
	case officeNever:
		if !said {
			return no, false, nil
		}
		p := pageByKey(n.Page)
		if !p.may(s, c, on) {
			return namedOut{Tell: c.t("wa.office.page_denied", "page", p.title, "org", c.tenant.Name)}, true, nil
		}
		return namedOut{Tell: c.t("wa.office.never", "page", p.title), Open: &p}, true, nil
	case officeSignIn:
		if !said {
			return no, false, nil
		}
		return namedOut{Tell: c.t("wa.office.sign_in")}, true, nil
	case officeSwitch:
		if !said {
			return namedOut{Cmd: "switch", Kind: "read", Action: "account.switch"}, true, nil
		}
		// A voice command is of the business open in the app, and changes
		// no other chat's.
		names := make([]string, 0, len(c.tenants))
		for _, t := range c.tenants {
			names = append(names, "• "+whatsapp.SafeText(t.Name))
		}
		out := namedOut{Action: "account.switch"}
		if out.Tell = c.t("wa.office.one_business", "org", c.tenant.Name); len(names) > 1 {
			out.Tell = c.t("wa.office.switch", "org", c.tenant.Name, "list", strings.Join(names, "\n"))
		}
		return out, true, nil
	case officeLang:
		out := namedOut{Cmd: "language " + n.What, Kind: "waiting", Action: "account.lang"}
		if info, ok := lang.Find(n.What); ok && !slices.Contains(c.lang.On, info.Tag) {
			out = namedOut{
				Tell:   c.t("lang.unavailable", "name", upperFirst(n.What), "languages", langNames(c.lang.On)),
				Action: "account.lang",
			}
		}
		return out, true, nil
	case officeAll:
		if !c.p.Can(PermOrders) {
			return no, false, nil
		}
		return namedOut{Ask: c.t("wa.office.message_all")}, true, nil
	case officeHuman:
		if said { // the question is typed, in Help
			return namedOut{Tell: c.t("support.voice"), Open: &chatPage{path: "/you/help", title: "Help"}}, true, nil
		}
		return namedOut{Cmd: "talk to a person"}, true, nil // chat_support.go
	case officeCan:
		if !said {
			return no, false, nil // the menu
		}
		return namedOut{Tell: s.officeCan(ctx, c, on)}, true, nil
	}
	return no, false, nil
}

// officeSays is a command whole, for those who may use it.
func (s *Server) officeSays(ctx context.Context, c *chat, on areas.State, n officeSaid, said bool) (namedOut, bool, error) {
	out := namedOut{Cmd: n.Say, Kind: n.Kind, Action: n.Action}
	switch {
	case n.Action == "pay.payroll":
		if off, is := s.payrollOff(ctx, c, ""); is {
			return off, true, nil
		}
	case n.Action == "pay.list" || n.Action == "pay.payees":
		if !c.p.Can(PermMoneyPay) {
			return namedOut{}, false, nil
		}
	case n.Action == "staff.approvals":
		if !c.p.mayDecideAny() {
			return namedOut{Tell: c.t("wa.office.page_denied", "page", "Approvals", "org", c.tenant.Name)}, true, nil
		}
	case n.Say == "clock in" || n.Say == "clock out" || n.Say == "who is in":
		// "I'm at work", typed to the chat, may be only talk.
		if !said && n.Say != "who is in" {
			return namedOut{}, false, nil
		}
	}
	return out, true, nil
}

// payrollOff is what is said where payroll cannot be used: not theirs to
// see, or not connected.
func (s *Server) payrollOff(ctx context.Context, c *chat, who string) (namedOut, bool) {
	if !c.p.Can(PermPayrollSee) {
		return namedOut{
			Tell:   c.t("payroll.not_allowed"),
			Action: "pay.payroll",
		}, true
	}
	conn, err := s.payrollaConnection(ctx, c.tenant.ID)
	if err != nil || conn != nil && conn.Status == "active" {
		return namedOut{}, false
	}
	tell := c.t("wa.office.payroll_off")
	if who != "" {
		tell = c.t("wa.office.payroll_off_who", "name", whatsapp.SafeText(who))
	}
	return s.tellAt(ctx, c, "payroll", "pay.payroll", tell), true
}

// --- people and tasks ---

type teamOne struct {
	ID   uuid.UUID
	Name string
}

// teamOf are the business's people, and the roles they hold.
func (s *Server) teamOf(ctx context.Context, c *chat) (people []teamOne, roles []string, err error) {
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT u.id, u.name FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $1 AND u.name <> '' ORDER BY u.name`, c.tenant.ID)
		if err != nil {
			return err
		}
		if people, err = pgx.CollectRows(rows, pgx.RowToStructByPos[teamOne]); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT DISTINCT role FROM memberships WHERE tenant_id = $1`, c.tenant.ID)
		if err != nil {
			return err
		}
		roles, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return people, roles, err
}

// teamNamed are those of the business a name said is of; sure when it is
// their name and not one near it.
func teamNamed(people []teamOne, who string) (found []teamOne, sure bool) {
	best := 0
	for _, p := range people {
		switch n := namedScore(who, p.Name); {
		case n == 0 || n < best:
		case n > best:
			best, found = n, []teamOne{p}
		default:
			found = append(found, p)
		}
	}
	return found, best == 3
}

// onTeam reports whether a name is one of the business's people, said as it
// is.
func (s *Server) onTeam(ctx context.Context, c *chat, who string) (bool, error) {
	people, _, err := s.teamOf(ctx, c)
	hit, sure := teamNamed(people, who)
	return sure && len(hit) > 0, err
}

// teamAsked answers whether one of the staff has come, or was paid, with
// all of them.
func (s *Server) teamAsked(ctx context.Context, c *chat, on areas.State, n officeSaid) (namedOut, bool, error) {
	if hit, err := s.onTeam(ctx, c, n.Who); err != nil || !hit {
		return namedOut{}, false, err
	}
	say := officeSaid{Do: officeSay, Say: "who is in", Kind: "read", Sure: true}
	if n.Do == officeWhoPaid {
		say.Say, say.Action = "payments made this week", "pay.list"
	}
	return s.officeSays(ctx, c, on, say, true)
}

const taskNotYours = "Only those who run the business give tasks."

// taskWordsOut is something for one of the staff to do, as "@Tunde sweep
// the shop by …" has it.
func (s *Server) taskWordsOut(ctx context.Context, c *chat, n officeSaid) (namedOut, bool, error) {
	people, roles, err := s.teamOf(ctx, c)
	if err != nil {
		return namedOut{}, false, err
	}
	now := s.chatNow(c)
	in, ok := parseTaskWords(n.What, now)
	if !ok {
		return namedOut{}, false, nil
	}
	cmd := in.What
	if w := (saidWhen{Due: in.DueAt, Repeat: in.Repeat}); w.Due != nil {
		cmd += " by " + w.cmd()
	} else if w.Repeat != nil {
		cmd += " " + w.cmd()
	}
	if in.Photo {
		cmd += ", with a photo"
	}
	out := namedOut{Kind: "waiting", Action: "staff.give"}
	if role, any := strings.CutPrefix(n.Who, "any "); any {
		role = staffRole(officeRole(role))
		if !slices.Contains(roles, role) {
			return namedOut{}, false, nil
		}
		if !c.p.Can(taskGive) {
			return namedOut{Tell: taskNotYours}, true, nil
		}
		out.Cmd = "@any " + strings.ReplaceAll(role, "_", " ") + " " + cmd
		return out, true, nil
	}
	hit, sure := teamNamed(people, n.Who)
	if len(hit) == 0 && !n.Sure || !sure && !n.Sure {
		return namedOut{}, false, nil
	}
	if len(hit) == 0 {
		// A customer, or a business traded with, is no one to give a task.
		if to, names, err := s.shareRecipient(ctx, c, n.Who); err != nil || to != nil || len(names) > 0 {
			return namedOut{}, false, err
		}
	}
	if !c.p.Can(taskGive) {
		return namedOut{Tell: taskNotYours}, true, nil
	}
	if len(hit) == 1 && sure {
		out.Cmd = "@" + hit[0].Name + " " + cmd
		return out, true, nil
	}
	who, what := whatsapp.SafeText(n.Who), whatsapp.SafeText(in.What)
	switch {
	case sure:
		out.Ask = c.t("wa.office.task_which", "name", who, "what", what)
	default:
		out.Ask = c.t("wa.office.task_nobody", "name", who, "what", what)
	}
	if len(hit) == 0 {
		hit = slices.DeleteFunc(people, func(p teamOne) bool { return p.ID == c.p.UserID })
	}
	if len(hit) == 0 {
		out.Ask = c.t("wa.office.task_alone", "name", who, "what", what) // no one but them
	}
	for _, p := range hit[:min(len(hit), namedAsked)] {
		out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(p.Name), "tell " + p.Name + " to " + cmd})
	}
	return out, true, nil
}

var remindLead = regexp.MustCompile(`(?i)^(?:to|that|about|of|for|say|on)\s+`)

// remindOut is a reminder to oneself: when it is, or a question.
func (s *Server) remindOut(c *chat, n officeSaid) namedOut {
	out := namedOut{Kind: "waiting"}
	now := s.chatNow(c)
	if rest, ok := strings.CutPrefix(n.What, remindFromTap+" "); ok {
		// Tapped: an hour from the tap, not from when it was said.
		now, n.What = s.staffNow(), "in one hour "+rest
	}
	if loMonthly.MatchString(n.What) {
		out.Ask, out.More = c.t("wa.office.remind_monthly", "what", whatsapp.SafeText(notMonthly(n.What))), true
		return out
	}
	// A bare hour is one, of a reminder: "by 4".
	what, w, ok := takeWhen(loByNum.ReplaceAllString(loClock(n.What), "at $1"), now, remindDayAt)
	what = loRemind.ReplaceAllString(strings.Trim(what, " ,.:;"), "")
	what = strings.Trim(remindLead.ReplaceAllString(what, ""), " ,.:;")
	if what == "" {
		out.Ask, out.More = c.t("wa.office.remind_what"), true
		return out
	}
	if w.said() {
		out.Cmd = "remind me " + w.cmd() + ": " + what
		return out
	}
	shown := whatsapp.SafeText(what)
	out.Ask, out.More = c.t("wa.office.remind_when", "what", shown), true
	if !ok {
		out.Ask, out.More = c.t("wa.office.remind_past", "what", shown), false
	}
	add := func(id, when string) {
		out.Choices = append(out.Choices, namedChoice{c.t(id), "remind me " + when + " to " + what})
	}
	add("wa.office.in_an_hour", remindFromTap)
	if now.In(lagos()).Hour() < 17 {
		add("wa.office.this_evening", "this evening")
	}
	add("wa.office.tomorrow_morning", "tomorrow morning")
	return out
}

// remindFromTap is "In an hour", as its button says it.
const remindFromTap = "one hour from now"

// remindDayAt is the hour of a reminder for a day alone.
const remindDayAt = 9

// taskStem is a word as it is, whatever is done with it: sweeping, swept
// floors.
func taskStem(w string) string {
	for _, end := range []string{"ing", "ed", "es", "s", "e"} {
		if t, ok := strings.CutSuffix(w, end); ok && len(t) >= 3 {
			if n := len(t); n > 3 && t[n-1] == t[n-2] {
				t = t[:n-1]
			}
			return t
		}
	}
	return w
}

var taskSmall = map[string]bool{"the": true, "a": true, "an": true, "my": true, "our": true, "to": true, "of": true, "it": true, "all": true, "and": true, "me": true, "with": true}

// taskLike reports whether the words said are of what is to be done: every
// one of them that says something is in it.
func taskLike(said, what string) bool {
	has := map[string]bool{}
	for _, w := range strings.Fields(matchKey(what)) {
		has[taskStem(w)] = true
	}
	n := 0
	for _, w := range strings.Fields(matchKey(said)) {
		if taskSmall[w] || len(w) == 1 {
			continue
		}
		if !has[taskStem(w)] {
			return false
		}
		n++
	}
	return n > 0
}

// taskFound is one of one's own tasks said to be done, or a reminder said
// to be stopped.
func (s *Server) taskFound(ctx context.Context, c *chat, n officeSaid) (namedOut, bool, error) {
	var what []string
	cmd, ask := "task done: ", "wa.office.done_which"
	if n.Do == officeStop {
		cmd, ask = "stop reminder: ", "wa.office.stop_which"
		list, err := s.selfReminders(ctx, c)
		if err != nil {
			return namedOut{}, false, err
		}
		for _, r := range list {
			what = append(what, r.What)
		}
	} else {
		list, err := s.myOpenTasks(ctx, c)
		if err != nil {
			return namedOut{}, false, err
		}
		for _, t := range list {
			what = append(what, t.What)
		}
	}
	var hit []string
	for _, w := range what {
		if taskLike(n.What, w) && !slices.Contains(hit, w) {
			hit = append(hit, w)
		}
	}
	out := namedOut{Kind: "waiting"}
	if n.Do == officeDone {
		out.Action = "staff.mine"
	}
	switch {
	case len(hit) == 1:
		out.Cmd = cmd + hit[0]
	case len(hit) > 1:
		out.Ask = c.t(ask)
		for _, w := range hit[:min(len(hit), namedAsked)] {
			out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(w), cmd + w})
		}
	case !n.Sure:
		return namedOut{}, false, nil
	case n.Do == officeStop:
		out.Tell = c.t("wa.office.stop_none", "what", whatsapp.SafeText(n.What))
	default:
		out.Tell = c.t("wa.office.done_none", "what", whatsapp.SafeText(n.What))
	}
	return out, true, nil
}

// inviteOut is someone to be brought in: asked for what is missing.
func (s *Server) inviteOut(ctx context.Context, c *chat, n officeSaid, said bool) (namedOut, bool, error) {
	if !c.p.Can(PermMemberManage) {
		return namedOut{Tell: c.t("invite.denied", "org", c.tenant.Name)}, true, nil
	}
	if n.Do == officeHow || n.Who == "" && n.Phone == "" {
		return s.tellAt(ctx, c, "staff", "", c.t("wa.office.how_invite")), true, nil
	}
	if n.Role == "owner" || n.Role == "admin" {
		if !said {
			return namedOut{}, false, nil
		}
		return s.tellAt(ctx, c, "staff", "", c.t("wa.office.never", "page", "Staff")), true, nil
	}
	who := strings.TrimSpace(n.Who + " " + n.Phone)
	if n.Phone == "" {
		people, _, err := s.teamOf(ctx, c)
		if err != nil {
			return namedOut{}, false, err
		}
		if _, on := teamNamed(people, n.Who); on {
			// Already here: what they may do is changed on the page.
			return s.tellAt(ctx, c, "staff", "", c.t("wa.office.on_team", "name", whatsapp.SafeText(n.Who))), true, nil
		}
	}
	out := namedOut{Kind: "waiting"}
	name := whatsapp.SafeText(n.Who)
	if name == "" {
		name = whatsapp.SafeText(n.Phone)
	}
	switch {
	case n.Role == "":
		out.Ask = c.t("wa.office.invite_role", "name", name)
		for _, r := range []string{"cashier", "shift manager", "sales", "viewer"} {
			out.Choices = append(out.Choices, namedChoice{upperFirst(r), "add " + who + " as " + r})
		}
	case n.Phone == "":
		out.Ask, out.More = c.t("wa.office.invite_phone", "name", name), true
	default:
		out.Cmd = "add " + who + " as " + n.Role
	}
	return out, true, nil
}

// --- lists ---

// pageItemRe is "item VIP ticket 5000", as "add item …" says it.
var pageItemRe = regexp.MustCompile(`(?i)^(?:item|dish)\s+\S.*\d`)

// listAddOut is an entry for one of the lists kept.
func (s *Server) listAddOut(ctx context.Context, c *chat, n officeSaid) (namedOut, bool, error) {
	// "add a column town to customers", said aloud: a column, never an entry.
	if m := addColumnRe.FindStringSubmatch("add " + strings.TrimSpace(n.Who) + " to " + strings.TrimSpace(n.What)); m != nil {
		return namedOut{Cmd: "add column " + m[1] + " to " + m[2], Kind: "waiting", Action: "lists.add"}, true, nil
	}
	// "add item VIP ticket 5000 to Events", with a page of that name: an
	// item of the page, never an entry of the table behind it.
	if pageItemRe.MatchString(strings.TrimSpace(n.Who)) {
		if _, list, ok, err := s.chatFronts(ctx, c); err == nil && ok {
			for _, f := range list {
				if _, has := frontList(f); has && f.Slug != "" && matchKey(f.Name) == matchKey(n.What) {
					return namedOut{}, false, nil
				}
			}
		}
	}
	if _, err := s.tables(); err != nil {
		return namedOut{}, false, nil //nolint:nilerr // no lists here
	}
	tables, err := s.waListTables(ctx, c.tenant.ID)
	if err != nil {
		return namedOut{}, false, err
	}
	tables = slices.DeleteFunc(tables, func(t datatables.Table) bool { return t.Kept() })
	hit := matchTables(tables, n.What)
	if len(hit) == 0 && !n.Sure {
		return namedOut{}, false, nil
	}
	if !c.p.Can(PermTableEdit) {
		return namedOut{
			Tell:   c.t("wa.table.denied_edit", "org", c.tenant.Name),
			Action: "lists.add",
		}, true, nil
	}
	out := namedOut{Kind: "waiting", Action: "lists.add"}
	if len(hit) == 1 {
		out.Cmd = "add to " + tableTitle(hit[0]) + ": " + n.Who
		return out, true, nil
	}
	who, list := whatsapp.SafeText(n.Who), whatsapp.SafeText(n.What)
	if out.Ask = c.t("wa.office.list_which", "name", who); len(hit) == 0 {
		out.Ask, hit = c.t("wa.office.list_none", "name", who, "list", list), tables
	}
	for _, t := range hit[:min(len(hit), namedAsked-1)] {
		out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(tableTitle(t)), "add " + n.Who + " to the " + tableTitle(t) + " list"})
	}
	out.Choices = append(out.Choices, namedChoice{c.t("wa.office.list_new", "list", upperFirst(list)), "make a list of " + n.What})
	return out, true, nil
}

// listSeeOut is one of the lists to look at, on its page.
func (s *Server) listSeeOut(ctx context.Context, c *chat, n officeSaid) (namedOut, bool, error) {
	if _, err := s.tables(); err != nil || !c.p.Can(PermTableRead) {
		return namedOut{}, false, nil //nolint:nilerr // no lists here
	}
	tables, err := s.waListTables(ctx, c.tenant.ID)
	if err != nil {
		return namedOut{}, false, err
	}
	hit := matchTables(slices.DeleteFunc(tables, func(t datatables.Table) bool { return t.Kept() }), n.What)
	if len(hit) == 0 || len(matchKey(n.What)) < 4 {
		return namedOut{}, false, nil
	}
	name := whatsapp.SafeText(upperFirst(strings.ReplaceAll(tableTitle(hit[0]), "_", " ")))
	say := c.t("wa.office.list_see", "list", name)
	return s.tellAt(ctx, c, "lists", "lists.all", say), true, nil
}

// --- things kept in Saved ---

// savedAll are the saved things the person may see here: their own, and
// the business's.
func (s *Server) savedAll(ctx context.Context, c *chat) ([]savedRow, error) {
	var all []savedRow
	owners := []savedOwner{{tenant: c.tenant.ID, by: c.p.UserID}}
	if !ownAppChat(c) {
		owners = append([]savedOwner{{person: c.p.UserID, by: c.p.UserID}}, owners...)
	}
	for _, o := range owners {
		if err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
			where, owner := ownerWhere(o)
			rows, err := tx.Query(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` ORDER BY name LIMIT 500`, owner)
			if err != nil {
				return err
			}
			list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (savedRow, error) { return scanSaved(r) })
			all = append(all, list...)
			return err
		}); err != nil {
			return nil, err
		}
	}
	return all, nil
}

// savedCalled are those a name said is of: each word of it in the thing's
// name or title. For "my account number", every bank account kept.
func savedCalled(all []savedRow, who, field string) []savedRow {
	var out []savedRow
	for _, x := range all {
		if slices.ContainsFunc(out, func(o savedRow) bool { return o.Name == x.Name }) {
			continue
		}
		if who == "" {
			if field == "account number" && x.Kind == saved.KindBankAccount || field == "address" && x.Kind == saved.KindPlace {
				out = append(out, x)
			}
			continue
		}
		of := strings.Fields(matchKey(x.Name + " " + x.Title + " " + x.KindName))
		if !slices.ContainsFunc(strings.Fields(matchKey(who)), func(w string) bool { return !slices.Contains(of, w) }) {
			out = append(out, x)
		}
	}
	return out
}

// savedOut is a detail asked for, or a saved thing to share, by the words
// it goes by.
func (s *Server) savedOut(ctx context.Context, c *chat, n officeSaid, said bool) (namedOut, bool, error) {
	all, err := s.savedAll(ctx, c)
	if err != nil {
		return namedOut{}, false, err
	}
	who := n.Who
	if n.Do != officeDetail {
		who = n.What
	}
	out := namedOut{Kind: "read", Action: "saved.ask"}
	cmd := func(x savedRow) string { return "what is @" + x.Name + "'s " + n.Field }
	switch n.Do {
	case officeShare:
		out.Kind, out.Action = "held", "saved.share"
		cmd = func(x savedRow) string { return "share @" + x.Name + "'s " + n.Field + " with " + n.Who }
	case officeExpires:
		cmd = func(x savedRow) string { return "when does @" + x.Name + " expire" }
	}
	hit := savedCalled(all, who, n.Field)
	if len(hit) == 0 && n.Do == officeShare && who != "" {
		hit = savedCalled(all, who+" "+n.Field, n.Field)
	}
	if len(hit) == 1 {
		if !said && n.Do == officeDetail && matchKey(hit[0].Name) == matchKey(who) {
			return namedOut{}, false, nil // by its own name, the question is Saved's
		}
		out.Cmd = cmd(hit[0])
		return out, true, nil
	}
	label := n.Field
	if who != "" {
		label = whatsapp.SafeText(who) + "'s " + n.Field
	}
	if len(hit) > 1 {
		out.Ask = c.t("wa.office.saved_which", "what", label)
		if n.Do == officeExpires {
			out.Ask = c.t("wa.office.saved_which", "what", whatsapp.SafeText(who))
		}
		for _, x := range hit[:min(len(hit), namedAsked)] {
			say := cmd(x)
			title := x.Title
			if title == "" {
				title = x.Name
			}
			// By its words, as a sentence the reader knows.
			switch n.Do {
			case officeDetail:
				say = "what is " + strings.ReplaceAll(x.Name, "-", " ") + "'s " + n.Field
			case officeExpires:
				say = "when does my " + strings.ReplaceAll(x.Name, "-", " ") + " expire"
			case officeShare:
				say = "share " + strings.ReplaceAll(x.Name, "-", " ") + "'s " + n.Field + " with " + n.Who
			}
			out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(title), say})
		}
		return out, true, nil
	}
	if !n.Sure {
		// "give me Tunde number": of one of the staff, a detail of theirs.
		if is, err := s.onTeam(ctx, c, who); n.Do != officeDetail || !said || err != nil || !is {
			return namedOut{}, false, err
		}
	}
	if n.Do == officeDetail && n.Field == "phone number" && who != "" {
		if tell, ok, err := s.phoneKnown(ctx, c, who); ok || err != nil {
			return namedOut{Tell: tell, Action: "saved.ask"}, ok, err
		}
	}
	switch {
	case n.Do == officeShare:
		return s.tellAt(ctx, c, "saved", out.Action, c.t("wa.office.share_none", "what", label, "to", whatsapp.SafeText(n.Who))), true, nil
	case n.Do == officeExpires:
		return s.tellAt(ctx, c, "saved", out.Action, c.t("wa.office.saved_none", "what", whatsapp.SafeText(n.What))), true, nil
	case who == "" && n.Field == "account number":
		return s.tellAt(ctx, c, "banks", out.Action, c.t("wa.office.no_account")), true, nil
	}
	return s.tellAt(ctx, c, "saved", out.Action, c.t("wa.office.saved_none", "what", label)), true, nil
}

// phoneKnown is the number of a customer who has written, for those who
// see customers' chats.
func (s *Server) phoneKnown(ctx context.Context, c *chat, who string) (string, bool, error) {
	if !c.p.Can(PermOrders) {
		return "", false, nil
	}
	// Every one of that name: two may be called Bisi.
	var tell []string
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		threads, _, err := s.customerThreadsWith(ctx, tx, c.tenant.ID, "", nil, 500, true)
		for _, v := range threads {
			if v.Phone != "" && namedScore(who, v.Name) == 3 {
				if one := c.t("wa.office.phone_of", "name", whatsapp.SafeText(v.Name), "phone", v.Phone); !slices.Contains(tell, one) && len(tell) < namedAsked {
					tell = append(tell, one)
				}
			}
		}
		return err
	})
	return strings.Join(tell, "\n"), len(tell) > 0, err
}

// saveOut is something to keep: its name asked for when none was said.
func (s *Server) saveOut(c *chat, n officeSaid) namedOut {
	out := namedOut{Kind: "waiting", Action: "saved.add"}
	name := n.Who
	if name == "my" {
		name = map[string]string{"account number": "my account", "phone number": "my phone", "address": "my address", "email": "my email", "meter number": "my meter"}[n.Field]
		if name == "" {
			name = "my " + n.Field
		}
	}
	if name == "" {
		out.Ask, out.More = c.t("wa.office.save_name", "what", whatsapp.SafeText(n.What)), true
		return out
	}
	out.Cmd = saveNamed(name, n.What)
	return out
}

// saveNamed is the chat's own command to keep something by a name.
func saveNamed(name, what string) string {
	name = strings.ReplaceAll(matchKey(name), " ", "-")
	if r := []rune(name); len(r) > 32 {
		name = strings.Trim(string(r[:32]), "-")
	}
	return "save " + name + ": " + what
}

// --- automations ---

// autoStatus is the action automations are shown by.
const autoStatus = "auto.status"

type autoOne struct {
	ID       uuid.UUID
	Name     string
	Deployed bool
}

func (s *Server) autosOf(ctx context.Context, c *chat) ([]autoOne, error) {
	var out []autoOne
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT w.id, w.name, EXISTS (SELECT 1 FROM deployments d WHERE d.workflow_id = w.id AND d.environment = 'prod') FROM workflows w ORDER BY w.name LIMIT 500`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[autoOne])
		return err
	})
	return out, err
}

var autoSmall = map[string]bool{"the": true, "my": true, "our": true, "a": true, "automation": true, "workflow": true, "flow": true, "for": true, "of": true, "to": true}

// autoLike reports whether the words are an automation's name, one or
// many: "the salary reminder" is "Salary reminders". Whole, when nothing
// of its name is left out.
func autoLike(said, name string) (is, whole bool) {
	stems := func(s string) []string {
		var out []string
		for _, w := range strings.Fields(matchKey(s)) {
			if !autoSmall[w] {
				out = append(out, strings.TrimSuffix(w, "s"))
			}
		}
		return out
	}
	a, b := stems(said), stems(name)
	if len(a) == 0 || slices.ContainsFunc(a, func(w string) bool { return !slices.Contains(b, w) }) {
		return false, false
	}
	return true, len(a) >= len(b)
}

// autosLike are the automations the words name: those named whole, when
// any is.
func autosLike(list []autoOne, said string) []autoOne {
	var hit, whole []autoOne
	for _, a := range list {
		is, all := autoLike(said, a.Name)
		if is {
			hit = append(hit, a)
		}
		if all {
			whole = append(whole, a)
		}
	}
	if len(whole) > 0 {
		return whole
	}
	return hit
}

// oneToCancel is one booking or order to call off, not named.
var oneToCancel = regexp.MustCompile(`(?i)^(?:an?|one|this|that)\s+(booking|appointment|reservation|order)$`)

// formOn is the button of a form that is on and hands what it takes to an
// automation, "" when none does: stopped, it would leave customers sending
// what nobody is asked to accept.
func (s *Server) formOn(ctx context.Context, c *chat, wf uuid.UUID) (string, error) {
	form := ""
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		acts, err := storefront.Actions(ctx, tx, c.tenant.ID)
		if errors.Is(err, storefront.ErrNotFound) {
			return nil
		}
		for _, a := range acts {
			if a.Enabled && a.Workflow != nil && *a.Workflow == wf {
				form = a.Label
				return nil
			}
		}
		return err
	})
	return form, err
}

// autoOut is an automation to run or to stop, by its name.
func (s *Server) autoOut(ctx context.Context, c *chat, n officeSaid, said bool) (namedOut, bool, error) {
	if m := oneToCancel.FindStringSubmatch(n.What); n.Do == officeEnd && !n.Sure && m != nil {
		// One of them, not the automation that handles them all.
		list, how := "bookings", "cancel booking AD-7QX4KD"
		if strings.HasPrefix(strings.ToLower(m[1]), "order") {
			list, how = "orders", "cancel order AD-7QX4KD"
		}
		return s.tellAt(ctx, c, "", "", c.t("wa.office.cancel_which", "list", list, "how", how)), true, nil
	}
	list, err := s.autosOf(ctx, c)
	if err != nil {
		return namedOut{}, false, err
	}
	if n.Do != officeRun {
		list = slices.DeleteFunc(list, func(a autoOne) bool { return !a.Deployed })
	}
	hit := autosLike(list, n.What)
	out := namedOut{Kind: "held", Action: "auto.run"}
	cmd, ask, none := "run ", "wa.office.run_which", "wa.office.run_none"
	if n.Do == officeEnd {
		out = namedOut{Kind: "waiting", Action: "auto.status"}
		cmd, ask, none = stopAutoSay, "wa.office.end_which", "wa.office.end_none"
		if len(hit) > 0 && !c.p.Can(PermWorkflowPublish) {
			return s.tellAt(ctx, c, "automations", autoStatus, c.t("wa.office.end_denied", "org", c.tenant.Name)), true, nil
		}
	}
	switch {
	case len(hit) == 0 && !n.Sure:
		return namedOut{}, false, nil // "stop the music"
	case len(hit) == 0:
		return s.tellAt(ctx, c, "automations", autoStatus, c.t(none, "name", whatsapp.SafeText(n.What))), true, nil
	case len(hit) == 1 && (said || n.Do == officeRun):
		out.Cmd = cmd + hit[0].Name
		return out, true, nil
	case len(hit) == 1:
		// A form on the page uses it: it is not stopped, and why.
		if form, err := s.formOn(ctx, c, hit[0].ID); err != nil {
			return namedOut{}, false, err
		} else if form != "" {
			return s.tellAt(ctx, c, "", "", c.t("wa.office.end_form", "name", whatsapp.SafeText(hit[0].Name), "form", whatsapp.SafeText(form))+s.linkLine(c, "/storefront")), true, nil
		}
		// Typed, it is asked first.
		out.Ask = c.t("wa.office.end_ask", "name", whatsapp.SafeText(hit[0].Name))
		out.Choices = []namedChoice{{c.t("wa.office.end_yes"), cmd + hit[0].Name}}
		return out, true, nil
	}
	out.Ask = c.t(ask)
	for _, a := range hit[:min(len(hit), namedAsked)] {
		out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(a.Name), cmd + a.Name})
	}
	return out, true, nil
}

// --- customers ---

// refundOut is money back to a customer: on the order it was paid for,
// and all of it.
func (s *Server) refundOut(ctx context.Context, c *chat, on areas.State, n officeSaid, said bool) (namedOut, bool, error) {
	if !on.On(areas.Storefront) || !c.p.Can(PermOrders+"|"+PermStorefrontManage) {
		return namedOut{}, false, nil
	}
	who, amount := whatsapp.SafeText(n.Who), naira(n.Kobo)
	of, ok, err := s.named(ctx, c, "refund "+n.Who+"'s order", said)
	if err != nil {
		return namedOut{}, false, err
	}
	if ok && of.Cmd != "" {
		return namedOut{
			Ask:     c.t("wa.office.refund_whole", "name", who, "amount", amount, "order", of.About),
			Choices: []namedChoice{{c.t("wa.office.refund_yes"), "refund " + n.Who + "'s order"}},
			Action:  "orders.refund",
		}, true, nil
	}
	return namedOut{
		Ask:    c.t("wa.office.refund_which", "name", who, "amount", amount),
		Action: "orders.refund",
	}, true, nil
}

// messageOut is words to one customer, shown before they are sent.
func (s *Server) messageOut(ctx context.Context, c *chat, n officeSaid) (namedOut, bool, error) {
	if !c.p.Can(PermOrders) || c.p.Environment != "" {
		if !n.Sure {
			return namedOut{}, false, nil
		}
		return namedOut{Tell: c.t("wa.office.message_denied", "org", c.tenant.Name)}, true, nil
	}
	to, names, err := s.customersNamed(ctx, c, n.Who)
	if err != nil {
		return namedOut{}, false, err
	}
	what := whatsapp.SafeText(n.What)
	if to != nil {
		return namedOut{Cmd: "message customer " + to.Name + ": " + n.What, Kind: "held"}, true, nil
	}
	if len(names) > 1 {
		out := namedOut{Ask: c.t("wa.office.message_which", "text", what)}
		for _, x := range names[:min(len(names), namedAsked)] {
			out.Choices = append(out.Choices, namedChoice{whatsapp.SafeText(x), "send " + x + " a message saying " + n.What})
		}
		return out, true, nil
	}
	if !n.Sure {
		return namedOut{}, false, nil
	}
	return namedOut{Ask: c.t("wa.office.message_nobody", "name", whatsapp.SafeText(n.Who), "text", what)}, true, nil
}

// customersNamed is the one customer with a conversation here that a name
// is of, or the names of all it may be.
func (s *Server) customersNamed(ctx context.Context, c *chat, who string) (*customerChatView, []string, error) {
	var hit []customerChatView
	best := 1
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		threads, _, err := s.customerThreadsWith(ctx, tx, c.tenant.ID, "", nil, 500, true)
		for _, v := range threads {
			n := namedScore(who, v.Name)
			if strings.EqualFold(strings.TrimSpace(v.Name), strings.TrimSpace(who)) {
				n = 4
			}
			switch {
			case n < best:
			case n > best:
				best, hit = n, []customerChatView{v}
			default:
				hit = append(hit, v)
			}
		}
		return err
	})
	if err != nil || len(hit) == 0 {
		return nil, nil, err
	}
	if len(hit) == 1 && best >= 3 {
		return &hit[0], nil, nil
	}
	names := make([]string, 0, len(hit))
	for _, v := range hit {
		names = append(names, v.Name)
	}
	if len(names) == 1 {
		names = append(names, "") // near it, and not it: asked
		return nil, slices.DeleteFunc(names, func(x string) bool { return x == "" }), nil
	}
	return nil, names, nil
}

// --- what can be said ---

// officeCan is five things this person can say in this business, with its
// own product and staff names.
func (s *Server) officeCan(ctx context.Context, c *chat, on areas.State) string {
	item, staff := "bags of rice", "Tunde"
	if s.Stock.Ready() && on.On(areas.Stock) && c.p.Can(PermStorefrontManage) {
		if list, err := s.productList(ctx, c); err == nil && len(list) > 0 {
			item = strings.ToLower(whatsapp.SafeText(list[0].Name))
		}
	}
	if people, _, err := s.teamOf(ctx, c); err == nil {
		for _, p := range people {
			if p.ID != c.p.UserID {
				staff = whatsapp.SafeText(strings.Fields(p.Name)[0])
				break
			}
		}
	}
	var lines []string
	for _, x := range []struct{ action, say string }{
		{"sales.sell", "Sold two " + item + ", 6,500 cash"},
		{"school.balance", "How much does Ada Obi owe?"},
		{"owe.add", "Bisi owes me 5,000"},
		{"orders.open", "Any new orders?"},
		{"bookings.today", "Who is coming today?"},
		{"sales.today", "How much did I make today?"},
		{"owe.list", "Who owes me money?"},
		{"stock.low", "What is running low?"},
		{"staff.give", "Tell " + staff + " to count the stock by 6pm"},
		{"pay.payroll", "Who is on payroll?"},
		{"lists.all", "Show my lists"},
		{"staff.mine", "What are my tasks?"},
		{"", "Remind me tomorrow at 10 to call Bisi"},
		{"", "I'm at work"},
	} {
		if x.action != "" {
			if a, ok := chatActionByID(x.action); !ok || !s.mayAct(c, on, a) {
				continue
			}
		}
		if lines = append(lines, "• “"+x.say+"”"); len(lines) == 5 {
			break
		}
	}
	return c.t("wa.office.can", "org", c.tenant.Name) + "\n" + strings.Join(lines, "\n")
}

// waPayrollTeam answers "payroll team": who is on it, by name.
func (s *Server) waPayrollTeam(ctx context.Context, c *chat) error {
	if !c.p.Can(PermPayrollTeam) {
		// As the page: a role that only approves is not shown the team.
		return c.say(ctx, s, c.t("payroll.not_allowed"))
	}
	cl, conn, ok, err := s.payrollConnFor(ctx, c)
	if !ok {
		return err
	}
	emps, _, err := s.payrollTeamPeople(ctx, cl)
	if err != nil {
		return s.sayTeamRefused(ctx, c, conn, err)
	}
	emps = slices.DeleteFunc(emps, func(e payrolla.Employee) bool { return e.Status == "TERMINATED" })
	if len(emps) == 0 {
		return c.say(ctx, s, c.t("wa.office.payroll_empty")+s.linkLine(c, "/payroll/team"))
	}
	lines := []string{c.t("wa.office.payroll_team", "count", strconv.Itoa(len(emps)))}
	const most = 6
	for _, e := range emps[:min(len(emps), most)] {
		lines = append(lines, "• "+whatsapp.SafeText(e.Name()))
	}
	if more := len(emps) - most; more > 0 {
		lines = append(lines, c.t("wa.office.and_more", "count", strconv.Itoa(more)))
	}
	schoolSee(c, "page", pageQuery(pageByKey("payrollteam")))
	return c.say(ctx, s, strings.Join(lines, "\n")+s.linkLine(c, "/payroll/team"))
}

// linkLine is a page's address on a line of its own, "" where there is
// none.
func (s *Server) linkLine(c *chat, path string) string {
	if l := s.waLink(c, path); l != "" {
		return "\n" + strings.TrimSpace(l)
	}
	return ""
}

var paidOutCmd = regexp.MustCompile(`(?i)^payments made (today|yesterday|this week|this month|last week|last month)$`)

// waPaidOut answers "payments made this week": to whom, and how much, of
// what has been paid; and what still waits.
func (s *Server) waPaidOut(ctx context.Context, c *chat, when string) error {
	if !c.p.Can(PermMoneyPay) {
		return c.say(ctx, s, c.t("wa.office.page_denied", "page", "Pay people", "org", c.tenant.Name))
	}
	when = strings.ToLower(when)
	from, to := paidOutSpan(when, s.now())
	type row struct {
		Who    string
		Kobo   int64
		Status string
	}
	var rows []row
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		r, err := tx.Query(ctx, `SELECT payee_title, sum(amount_kobo)::bigint, CASE WHEN status = 'paid' THEN 'paid' ELSE 'waiting' END AS st FROM payments
			WHERE tenant_id = $1 AND (NOT personal OR $4) AND status IN ('paid', 'sending', 'waiting_ok')
			  AND COALESCE(CASE WHEN status = 'paid' THEN finished_at END, created_at) >= $2 AND COALESCE(CASE WHEN status = 'paid' THEN finished_at END, created_at) < $3
			GROUP BY payee_title, st ORDER BY 2 DESC`, c.tenant.ID, from, to, slices.Contains(c.p.Roles, "owner"))
		if err != nil {
			return err
		}
		rows, err = pgx.CollectRows(r, pgx.RowToStructByPos[row])
		return err
	})
	if err != nil {
		return err
	}
	schoolSee(c, "page", pageQuery(pageByKey("payments")))
	var total, waiting int64
	var lines []string
	for _, x := range rows {
		if x.Status != "paid" {
			waiting += x.Kobo
			continue
		}
		total += x.Kobo
		if len(lines) < 5 {
			lines = append(lines, "• "+whatsapp.SafeText(x.Who)+": "+naira(x.Kobo))
		}
	}
	head := c.t("wa.office.paid_out", "amount", naira(total), "when", when)
	if total == 0 {
		head = c.t("wa.office.paid_none", "when", when)
	}
	if waiting > 0 {
		lines = append(lines, c.t("wa.office.paid_waiting", "amount", naira(waiting)))
	}
	return c.say(ctx, s, strings.Join(append([]string{head}, lines...), "\n")+s.linkLine(c, "/payments"))
}

// paidOutSpan is the days a word for them means, from Monday for a week.
func paidOutSpan(when string, now time.Time) (from, to time.Time) {
	now = now.In(lagos())
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, lagos())
	monday := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, lagos())
	switch when {
	case "today":
		return today, today.AddDate(0, 0, 1)
	case "yesterday":
		return today.AddDate(0, 0, -1), today
	case "last week":
		return monday.AddDate(0, 0, -7), monday
	case "this month":
		return first, first.AddDate(0, 1, 0)
	case "last month":
		return first.AddDate(0, -1, 0), first
	}
	return monday, monday.AddDate(0, 0, 7)
}

// waPayees answers "my payees": the accounts the business pays, by name.
func (s *Server) waPayees(ctx context.Context, c *chat) error {
	if !c.p.Can(PermMoneyPay) {
		return c.say(ctx, s, c.t("wa.office.page_denied", "page", "Saved", "org", c.tenant.Name))
	}
	all, err := s.savedAll(ctx, c)
	if err != nil {
		return err
	}
	all = slices.DeleteFunc(all, func(x savedRow) bool { return x.Kind != saved.KindBankAccount })
	schoolSee(c, "page", pageQuery(pageByKey("saved")))
	if len(all) == 0 {
		return c.say(ctx, s, c.t("wa.office.payees_none")+s.linkLine(c, "/settings/saved"))
	}
	lines := []string{c.t("wa.office.payees", "count", strconv.Itoa(len(all)))}
	for _, x := range all[:min(len(all), 7)] {
		title := x.Title
		if title == "" {
			title = x.Name
		}
		lines = append(lines, "• "+whatsapp.SafeText(title)+", "+x.Hint)
	}
	return c.say(ctx, s, strings.Join(lines, "\n")+s.linkLine(c, "/settings/saved"))
}

// waVoiceMinutes answers "voice minutes": what the business has used of its
// month and has left, and what the person has of their day.
func (s *Server) waVoiceMinutes(ctx context.Context, c *chat) error {
	var u voiceUse
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		u, err = voiceUseTx(ctx, tx, c.tenant.ID, c.p.UserID)
		return err
	}); err != nil {
		return err
	}
	limit, err := s.voiceMonthLimit(ctx, c.tenant.ID)
	if err != nil {
		return err
	}
	used := (u.monthSeconds + 59) / 60
	line, today := c.t("wa.office.minutes_free", "used", strconv.Itoa(used)), max(0, (voiceDaySeconds-u.todaySeconds)/60)
	if limit > 0 {
		left := max(0, (limit*60-u.monthSeconds)/60)
		line = c.t("wa.office.minutes", "used", strconv.Itoa(used), "limit", strconv.Itoa(limit), "left", strconv.Itoa(left))
		// The day has no more than the month has left.
		today = min(today, left)
	}
	if today > 0 || limit <= 0 || limit*60 > u.monthSeconds {
		line += "\n" + c.t("wa.office.minutes_day", "left", strconv.Itoa(today))
	}
	schoolSee(c, "page", pageQuery(pageByKey("voicesettings")))
	return c.say(ctx, s, line)
}

// Package access is Taskiem's permissions and built-in roles (spec 13.3):
// the one table of which built-in role holds which permission. The API
// checks requests against it, and engine packages that decide who gets
// something (the money summaries' recipients, engine/moneydigest) read it
// here, so there is no second copy to keep equal.
//
// Any other membership role is either a custom role (a tenant's named set
// of these permissions, in the roles table) or a business role, which
// carries no permission and only qualifies its holder for approvals that
// name it.
package access

import "slices"

// Permissions.
const (
	WorkflowRead     = "workflow.read"
	WorkflowEdit     = "workflow.edit"
	WorkflowPublish  = "workflow.publish"
	RunRead          = "run.read"
	RunStart         = "run.start"
	RunCancel        = "run.cancel"
	RunResolve       = "run.resolve"
	ApprovalDecide   = "approval.decide"
	PIIReveal        = "pii.reveal"
	PIIErase         = "pii.erase"
	SecretManage     = "secret.manage"
	ConnectionManage = "connection.manage"
	MemberManage     = "member.manage"
	AuditRead        = "audit.read"
	GitManage        = "git.manage"
	PolicyManage     = "policy.manage"
	ConnectorManage  = "connector.manage"
	RoleManage       = "role.manage"
	SCIM             = "scim.provision" // an identity provider's key
	AlertManage      = "alert.manage"
	// Data tables (decision 0033): reading a table's rows, and creating
	// and changing tables and rows.
	TableRead = "table.read"
	TableEdit = "table.edit"
	// Storefronts and hosted forms (decisions 0036, 0037): the public
	// pages and the websites allowed to embed them.
	StorefrontManage = "storefront.manage"
	// FormLinks mints one-time links to a link form (forms 8.4).
	FormLinks = "form.links"
	// BillingManage manages the subscription (docs/billing.md).
	BillingManage = "billing.manage"
	// InvoiceRead lists and reads the business's invoices to its
	// customers (decision 0045).
	InvoiceRead = "invoice.read"
	// InvoiceManage creates, sends and voids them, changes their settings
	// and undoes a wrong payment.
	InvoiceManage = "invoice.manage"
	// KeyManage manages the tenant's encryption keys (docs/byok.md).
	KeyManage = "key.manage"
	// PartnerRead and PartnerManage are the partner API's (docs/partners.md).
	PartnerRead   = "partner.read"
	PartnerManage = "partner.manage"
	// The Schools area (decision 0046; docs/schools.md): seeing students,
	// fees and clearance; changing them; approving what needs a second
	// person; and the gate screen only.
	SchoolRead    = "school.read"
	SchoolManage  = "school.manage"
	SchoolApprove = "school.approve"
	SchoolGate    = "school.gate"
	// Results (docs/spec/school-results.md 11): setting results up and
	// bringing scores in (an exam officer's); checking, approving and
	// publishing them (the head's). A subject or class teacher needs
	// neither: their assignment in a class lets them do their part.
	SchoolResultsManage  = "school.results.manage"
	SchoolResultsApprove = "school.results.approve"
	// LinkManage requests, accepts, declines, blocks and ends links with
	// other businesses on Taskiem (decision 0061; docs/spec/business-links.md).
	LinkManage = "link.manage"
	// ChatTrade writes in the conversations with linked businesses (their
	// messages are readable by every member).
	ChatTrade = "chat.trade"
	// OrderHandle is working the shop's orders (chat tools phase 5, a
	// cashier's or shift manager's): seeing them, accepting or declining,
	// readying and sending them out, and offering them to riders; not the
	// storefront's settings, prices, refunds or riders' pay
	// (StorefrontManage).
	OrderHandle = "order.handle"
	// SavedManage adds, changes and removes the business's saved things
	// (docs/spec/saved-objects.md §5.2): its saved accounts, and later its
	// places, texts and the rest. Everyone in the business uses them.
	SavedManage = "saved.manage"
	// MoneyPay pays people from the business's payments account (P1;
	// docs/spec/chat-pay-people.md): each payment confirmed with a passkey,
	// within the limits the owner sets for the role (pay_limits); over them,
	// the owner's OK. The owner's alone unless given to a role.
	MoneyPay = "money.pay"
	// PayrollRead sees the business's payroll as Payrolla keeps it (P4a;
	// payroll is Payrolla's): its runs, each person's net pay and whether
	// it arrived, and links staff to Payrolla's employees. The owner's
	// alone unless given to a role: it shows what people earn.
	PayrollRead = "payroll.read"
	// PayrollApprove approves, rejects, locks and pays the payroll as the
	// person's linked Payrolla user, each step that commits money with
	// Payrolla's own code (P4b; decision 0074), and links the person to
	// their Payrolla user (P4b-1). Payrolla's role must allow it too. The
	// owner's alone unless given to a role.
	PayrollApprove = "payroll.approve"
	// PayrollPrepare prepares the payroll in Payrolla as Taskiem: adds,
	// changes and ends employees and their pay, asks for a salary account
	// change (P4b-2); prepares a run, adds a bonus or a deduction, leaves
	// someone out, recalculates and cancels before approval (P4b-3). It
	// comes with seeing the payroll. The owner's alone unless given to a
	// role.
	PayrollPrepare = "payroll.prepare"
	// PageEdit makes and changes the business's pages as drafts, and pins
	// them; PagePublish shows a draft to those its roles let open it
	// (decision 0072; docs/spec/pages.md §12). Opening a page needs neither:
	// the page's roles say who may.
	PageEdit    = "page.edit"
	PagePublish = "page.publish"
	// AppEdit makes and changes the business's app, the /name it answers to
	// in people's own Taskiem chat, as a draft, tries it and sees what was
	// asked of it; AppPublish shows it to people, pauses and closes it, and
	// keeps the key its requests are signed with, each new key with a
	// passkey (decision 0101; docs/spec/business-apps.md §17.3).
	AppEdit    = "app.edit"
	AppPublish = "app.publish"
	// AppAnswer is what the company's own system holds, on a key made for
	// it: the answers it promised for later, and nothing else.
	AppAnswer = "app.answer"
	// DeskWork answers the orders the desk gave to the person, and opens
	// those buyers' details; DeskManage sees every order on the desk, gives
	// and takes orders back, and keeps the desk's settings (E-commerce;
	// docs/spec/ecommerce.md §12.3, decision 0075).
	DeskWork   = "desk.work"
	DeskManage = "desk.manage"
)

// All are every permission, in the order the role editor lists them.
var All = []string{WorkflowRead, WorkflowEdit, WorkflowPublish, RunRead, RunStart, RunCancel,
	RunResolve, ApprovalDecide, PIIReveal, PIIErase, SecretManage, ConnectionManage, MemberManage, AuditRead, GitManage, PolicyManage, ConnectorManage, RoleManage, SCIM, AlertManage,
	TableRead, TableEdit, StorefrontManage, FormLinks,
	BillingManage, InvoiceRead, InvoiceManage, KeyManage, PartnerRead, PartnerManage,
	SchoolRead, SchoolManage, SchoolApprove, SchoolGate, SchoolResultsManage, SchoolResultsApprove, LinkManage, ChatTrade, OrderHandle, SavedManage, MoneyPay, PayrollRead, PayrollPrepare, PayrollApprove, PageEdit, PagePublish, DeskWork, DeskManage, AppEdit, AppPublish, AppAnswer}

// Descriptions say what each permission lets a person do, for the role
// editor.
var Descriptions = map[string]string{
	WorkflowRead:         "See workflows and their versions",
	WorkflowEdit:         "Create and edit workflow drafts",
	WorkflowPublish:      "Publish workflow versions",
	RunRead:              "See runs and their history",
	RunStart:             "Start runs",
	RunCancel:            "Cancel runs",
	RunResolve:           "Resolve steps that need reconciliation",
	ApprovalDecide:       "Decide approvals for roles held",
	PIIReveal:            "Reveal sealed personal data (audited)",
	PIIErase:             "Erase a person's data",
	SecretManage:         "Manage secrets, variables and egress",
	ConnectionManage:     "Manage connections and acknowledge contract drift",
	MemberManage:         "Manage members and API keys",
	AuditRead:            "Read the audit log and reports",
	GitManage:            "Connect environments to Git",
	PolicyManage:         "Manage approval policies",
	ConnectorManage:      "Upload the tenant's own connectors",
	RoleManage:           "Manage custom roles",
	AlertManage:          "Manage alert channels and rules",
	StorefrontManage:     "Manage the storefront, hosted forms and the websites allowed to embed them",
	SCIM:                 "Provision members over SCIM (for an identity provider's key)",
	BillingManage:        "Manage the subscription: plans, payments, invoices and cancellation",
	InvoiceRead:          "See the invoices sent to customers",
	InvoiceManage:        "Create, send and void invoices to customers, and change their settings",
	KeyManage:            "Manage encryption keys: rotate the tenant key, bring your own key (customer KMS), check and replace its credentials",
	PartnerRead:          "Partner API: see sub-tenants, their workflows, runs and usage, embed apps and webhook deliveries (audited in both tenants)",
	PartnerManage:        "Partner API: create and suspend sub-tenants, invite their people, install workflow packages, manage embed apps, mint and revoke end-user tokens",
	SchoolRead:           "Schools: see students, families, classes and terms, fees, payments, debtors and clearance",
	SchoolManage:         "Schools: add and change students, families, classes, sessions and terms; import students; promote classes",
	SchoolApprove:        "Schools: approve cash postings and discounts above the thresholds, decide payment plans, override clearance",
	SchoolGate:           "Schools: the gate screen only (cleared or see the bursar, never an amount)",
	SchoolResultsManage:  "Schools results: set them up (assessments, grades, subjects and teachers), bring in score sheets, comments and attendance",
	SchoolResultsApprove: "Schools results: check, approve and publish a class's results, approve corrections after publishing, the head's comments",
	LinkManage:           "Link with other businesses on Taskiem: ask, accept, decline, block and end links (audited in both businesses)",
	ChatTrade:            "Write to linked businesses in their conversations, as the business",
	OrderHandle:          "Work the orders: see them, accept or decline, ready and send them out, and offer them to riders (not the storefront's settings, prices or refunds)",
	SavedManage:          "Manage saved things: add, change and remove the business's saved accounts (changing an account number needs a passkey)",
	MoneyPay:             "Pay people from the business's payments account, each payment with a passkey, within the limits the owner sets (over them, the owner's OK)",
	PayrollRead:          "See the payroll from Payrolla: each run, what each person is paid and whether it arrived (it shows what people earn)",
	PayrollPrepare:       "Prepare payroll: add and change staff and pay, prepare runs",
	PayrollApprove:       "Approve and pay the payroll in Taskiem as their own Payrolla account, linked once with a code Payrolla sends them",
	PageEdit:             "Make and change the business's pages as drafts, and pin them to the menu",
	PagePublish:          "Publish pages: show a page to the people allowed to open it",
	AppEdit:              "Make and change the business's app (the /name people type in their own Taskiem chat) as a draft, try it, and see what people asked it",
	AppPublish:           "Publish, pause and close the business's app, and keep the key its requests are signed with",
	AppAnswer:            "Business app: send the answers your system promised for later, look at the payments made in your app, and send them back to who paid (for the key your own system uses)",
	DeskWork:             "E-commerce: answer the orders the desk gave to them, and see those buyers' details (not other people's orders, costs or profit)",
	DeskManage:           "E-commerce: see every order on the desk, give an order to someone or take it back, and change the desk's settings",
}

// Gate is the built-in role of the person at the school gate: the gate
// screen and nothing else (docs/spec/schools.md 12.3).
const Gate = "gate"

// Sales is the built-in role of a sales person: the orders the desk gave
// them and nothing else (docs/spec/ecommerce.md §12.3).
const Sales = "sales"

// DeskManager is the role E-commerce offers to add: every order on the
// desk, giving them out, and the orders themselves. It is stored as a
// custom role but comes with the area, so it needs no plan with custom
// roles and does not count as one while its permissions are these.
const DeskManager = "desk_manager"

// DeskManagerPermissions are what DeskManager holds as it is added.
var DeskManagerPermissions = []string{DeskManage, DeskWork, OrderHandle}

// Roles are the built-in roles and their permissions. The owner holds
// every permission.
var Roles = map[string][]string{
	"owner": All,
	"admin": {WorkflowRead, WorkflowEdit, WorkflowPublish, RunRead, RunStart, RunCancel, RunResolve, SecretManage, ConnectionManage, MemberManage, AuditRead, GitManage, PolicyManage,
		ConnectorManage, RoleManage, SCIM, AlertManage, TableRead, TableEdit, StorefrontManage, FormLinks, InvoiceRead, InvoiceManage, SchoolRead, SchoolManage, SchoolResultsManage, LinkManage, ChatTrade,
		OrderHandle, SavedManage, PageEdit, PagePublish, DeskWork, DeskManage, AppEdit, AppPublish, AppAnswer},
	// Staff who work from chat (chat tools phase 5): a cashier sells, keeps
	// the stock and works the orders; a shift manager also takes payments,
	// writes to linked businesses and hands the shift over.
	"cashier":       {TableRead, TableEdit, OrderHandle, InvoiceRead},
	"shift_manager": {RunRead, TableRead, TableEdit, OrderHandle, InvoiceRead, InvoiceManage, ChatTrade},
	"builder":       {WorkflowRead, WorkflowEdit, RunRead, RunStart, TableRead, TableEdit},
	"operator":      {WorkflowRead, RunRead, RunStart, RunCancel, RunResolve, TableRead, InvoiceRead, InvoiceManage, SchoolRead, SchoolManage, SchoolResultsManage, ChatTrade, DeskWork},
	"approver":      {WorkflowRead, RunRead, ApprovalDecide},
	"auditor":       {WorkflowRead, RunRead, AuditRead, TableRead, InvoiceRead, SchoolRead},
	"viewer":        {WorkflowRead, RunRead, TableRead, InvoiceRead, SchoolRead},
	Gate:            {SchoolGate},
	Sales:           {DeskWork},
}

// Builtin reports whether role is a built-in role.
func Builtin(role string) bool {
	_, ok := Roles[role]
	return ok
}

// Holding are the built-in roles holding perm, sorted.
func Holding(perm string) []string {
	var out []string
	for r, perms := range Roles {
		if slices.Contains(perms, perm) {
			out = append(out, r)
		}
	}
	slices.Sort(out)
	return out
}

// BuiltinNames are the built-in roles' names, sorted.
func BuiltinNames() []string {
	out := make([]string, 0, len(Roles))
	for r := range Roles {
		out = append(out, r)
	}
	slices.Sort(out)
	return out
}

// GateOnly reports whether a set of permissions is a gate session's: the
// gate screen and nothing else. The server refuses such a session every
// route but signing out and reading who it is.
func GateOnly(perms map[string]bool) bool {
	if !perms[SchoolGate] {
		return false
	}
	for p, ok := range perms {
		if ok && p != SchoolGate {
			return false
		}
	}
	return true
}

// SalesOnly reports whether a set of permissions is a sales person's: the
// orders the desk gave them and nothing else. The server refuses such a
// session every route but the desk's, signing out and reading who it is.
func SalesOnly(perms map[string]bool) bool {
	if !perms[DeskWork] {
		return false
	}
	for p, ok := range perms {
		if ok && p != DeskWork {
			return false
		}
	}
	return true
}

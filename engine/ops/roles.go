package ops

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Role is what one of Taskiem's staff is there to do (decision 0078,
// docs/operator-console.md#roles). An operator has any number of them, and
// may do what any one allows.
type Role string

// The roles, as migration 01930 has them.
const (
	Owner     Role = "owner"
	Support   Role = "support"
	Finance   Role = "finance"
	Moderator Role = "moderator"
	Engineer  Role = "engineer"
	Content   Role = "content"
	ReadOnly  Role = "read_only"
)

// Roles is every role, in the order they are shown.
var Roles = []Role{Owner, Support, Finance, Moderator, Engineer, Content, ReadOnly}

// Permission is one thing the console lets someone see or do.
type Permission string

// The permissions. A permission is given to roles in grants, below.
const (
	// Signed is any operator's: who they are, signing out, their passkey.
	Signed Permission = "signed"
	// Home is the platform's totals, and what waits for the person: each
	// thing on that list needs its own permission (api/ops_home.go).
	Home Permission = "home"
	// ConnectorsView is the connector review queue, and reviewing from it.
	// It is also the reviewer list's, whatever their roles, and the
	// database lets nobody else decide.
	ConnectorsView Permission = "connectors.view"
	// ConnectorsManage is verifying and suspending publishers, and revoking
	// a connector's version.
	ConnectorsManage Permission = "connectors.manage"
	StatusView       Permission = "status.view"
	StatusManage     Permission = "status.manage"
	// HealthView is how Taskiem itself runs: its jobs, queues and backups
	// (api/ops_health.go), voice, and whether money is recorded. HealthManage is
	// why one fails, and putting it right.
	HealthView   Permission = "health.view"
	HealthManage Permission = "health.manage"
	// CostsView is what Taskiem pays for AI, voice notes and messages
	// (api/ops_costs.go), CostsManage saying what they cost.
	CostsView       Permission = "costs.view"
	CostsManage     Permission = "costs.manage"
	BusinessView    Permission = "business.view"
	BusinessSuspend Permission = "business.suspend"
	// BusinessClose is closing one for good, or opening it again (decision
	// 0090): asked for by those who may ask to suspend one.
	BusinessClose Permission = "business.close"
	// BusinessSuspendAsk is asking someone who may (api/ops_requests.go).
	BusinessSuspendAsk Permission = "business.suspend.ask"
	// Revenue is what businesses pay Taskiem: its invoices to them.
	Revenue Permission = "revenue.view"
	// BillingManage is cancelling one of them, giving credit for one that was
	// paid (api/ops_credits.go), saying who they are
	// from, and a month with its VAT for the accountant (api/ops_months.go);
	// BillingRemind sending one again (api/ops_invoices.go).
	BillingManage Permission = "billing.manage"
	BillingRemind Permission = "billing.remind"
	// RefundAsk is asking to send a business a payment back, Refund saying
	// yes to it (api/ops_refunds.go).
	RefundAsk Permission = "refund.ask"
	Refund    Permission = "refund"
	// PersonView is finding a person, and opening their account saying why.
	PersonView Permission = "person.view"
	// PersonHelp is unlocking someone's sign-in codes, sending the links they
	// may ask for themselves to their own email, and testing notifications.
	PersonHelp Permission = "person.help"
	// AccountLock is locking someone's account at once, asking for it to be
	// unlocked, stopping a recovery, and removing their payment PIN.
	// AccountRecover is agreeing to unlock or recover one (decisions 0088,
	// 0089).
	AccountLock    Permission = "account.lock"
	AccountRecover Permission = "account.recover"
	// DataRequests is what people asked about their own data: answering it,
	// deleting an account for its person (which takes two), and saying that
	// a number unused for long is still theirs.
	DataRequests Permission = "data.requests"
	// CaseView is reading support cases and staff's notes, CaseManage
	// answering them, and writing notes.
	CaseView   Permission = "case.view"
	CaseManage Permission = "case.manage"
	// WorkView is looking at a business's orders, runs, connections and
	// messages: how each stands, never what is in it. WorkHelp is reminding
	// the business of them, sending a message again, and helping with its own
	// domains and forms.
	WorkView Permission = "work.view"
	WorkHelp Permission = "work.help"
	// BusinessInside is asking a business's owner to look inside one part of
	// it, and looking once they said yes (decision 0084).
	BusinessInside Permission = "business.inside"
	// TrialExtend is giving a trial more days, PlanChange giving a plan free
	// or changing the one a business is on.
	TrialExtend Permission = "trial.extend"
	PlanChange  Permission = "plan.change"
	// LimitRaise is raising a limit a little, until a date, and asking for
	// more; LimitApprove agreeing to that.
	LimitRaise   Permission = "limit.raise"
	LimitApprove Permission = "limit.approve"
	// MoneyAlarms is what is wrong with money: alarms, and payments stuck on
	// their way out of people's own wallets.
	MoneyAlarms Permission = "money.alarms"
	// WalletView is how a business's wallet does, WalletHelp asking for its
	// account number again and reading missed payments back. They cover
	// airtime and bills, and riders' pay, too.
	WalletView Permission = "wallet.view"
	WalletHelp Permission = "wallet.help"
	// PayoutsHold is putting payments out on hold, and approving that they
	// are turned back on.
	PayoutsHold Permission = "payouts.hold"
	// AccountFreeze is freezing a bank account, so nothing is paid to it.
	AccountFreeze Permission = "account.freeze"
	// Keys is finding whose a leaked API key is, and turning it off.
	Keys Permission = "keys"
	// Trust is reviews, reports, forms, badges, people's safety and field
	// agents.
	Trust       Permission = "trust"
	Lawful      Permission = "lawful"
	FeaturedRow Permission = "featured"
	// GrowthView is how many trials pay, which parts of Taskiem are used, and
	// how many businesses go quiet: counts. Which ones needs BusinessView.
	GrowthView Permission = "growth.view"
	// Announce is telling everyone something in the app: writing it, saying
	// yes to another's, and taking one down (api/announcements.go).
	Announce Permission = "announce"
	// Translate is sending out what Taskiem says in a language, and loading
	// what a native speaker checked (api/ops_translations.go).
	Translate Permission = "translate"
	// Templates is how much each ready workflow is used, and taking a broken
	// one down (api/ops_workflow_templates.go).
	Templates Permission = "templates"
	// Legal is publishing the terms and the privacy notice (api/legal.go).
	Legal     Permission = "legal"
	AuditView Permission = "audit"
	// Holidays is the list of public holidays, PayoutReads how asking payment
	// companies for payouts and terminals' sales goes.
	Holidays    Permission = "holidays"
	PayoutReads Permission = "payouts.reads"
	// AppVersions is which versions of the phone app are used, and the lowest
	// one served.
	AppVersions Permission = "app.versions"
	// Partners is who may put Taskiem in an app of their own, and what each may.
	Partners Permission = "partners"
	// ModerationFigures is how much the review queues take, and how fast.
	ModerationFigures Permission = "moderation.figures"
	// Website is the waiting list, and what people write from Taskiem's website.
	Website Permission = "website"
	// AuditMoney is searching the record of money changes only (MoneyActions).
	AuditMoney Permission = "audit.money"
	// Staff is who works here and what they may do: inviting, roles, turning
	// off.
	Staff Permission = "staff"
)

// grants is who has each permission besides Owners, who have every one.
var grants = map[Permission][]Role{
	Signed:             Roles,
	Home:               Roles,
	DataRequests:       {Support},
	ConnectorsView:     {Moderator},
	ConnectorsManage:   {Moderator},
	StatusView:         {Support, Finance, Moderator, Engineer},
	StatusManage:       {Engineer},
	HealthView:         {Support, Finance, Moderator, Engineer},
	HealthManage:       {Engineer},
	CostsView:          {Finance, Engineer},
	CostsManage:        {Finance},
	BusinessView:       {Support, Finance, Moderator, Engineer},
	BusinessSuspend:    {Moderator},
	BusinessSuspendAsk: {Support, Finance},
	Revenue:            {Support, Finance},
	BillingManage:      {Finance},
	BillingRemind:      {Support, Finance},
	RefundAsk:          {Support, Finance},
	Refund:             {Finance},
	PersonView:         {Support, Finance, Moderator},
	PersonHelp:         {Support},
	AccountLock:        {Support, Moderator},
	AccountRecover:     {},
	BusinessClose:      {},
	CaseView:           {Support, Finance, Moderator, Engineer},
	CaseManage:         {Support, Finance},
	WorkView:           {Support, Finance, Moderator, Engineer},
	WorkHelp:           {Support, Engineer},
	BusinessInside:     {Support, Engineer},
	TrialExtend:        {Support, Finance},
	PlanChange:         {Finance},
	LimitRaise:         {Support, Engineer},
	LimitApprove:       {Engineer},
	MoneyAlarms:        {Finance},
	WalletView:         {Support, Finance},
	WalletHelp:         {Support, Finance},
	PayoutsHold:        {Finance},
	AccountFreeze:      {Support, Finance},
	Keys:               {Engineer},
	Trust:              {Moderator},
	Lawful:             {},
	FeaturedRow:        {Content},
	Announce:           {Content},
	Translate:          {Content},
	Templates:          {Content, Engineer},
	Legal:              {},
	GrowthView:         {Support, Content},
	Holidays:           {Finance},
	PayoutReads:        {Finance},
	AppVersions:        {Engineer},
	Partners:           {},
	ModerationFigures:  {},
	Website:            {Content},
	AuditView:          {},
	AuditMoney:         {Finance},
	Staff:              {},
}

// MoneyActions is how the platform chain's money changes begin: what
// Finance may search of it. A new action that moves or settles money starts
// with one of these.
var MoneyActions = []string{"money.", "payment.", "ops.plan.", "ops.wallet.", "ops.payouts.", "ops.purchase.", "ops.rider_pay.", "ops.price.", "ops.invoice.", "ops.refund.", "ops.credit.", "ops.month."}

// Can reports whether someone with these roles may do p. A permission not
// in grants, or none at all, is Owners' only.
func Can(roles []Role, p Permission) bool {
	if slices.Contains(roles, Owner) {
		return true
	}
	return slices.ContainsFunc(grants[p], func(r Role) bool { return slices.Contains(roles, r) })
}

// Permissions is everything someone with these roles may do, sorted.
func Permissions(roles []Role) []Permission {
	var out []Permission
	for p := range grants {
		if Can(roles, p) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// ParseRoles reads roles as they are typed ("support,finance"), each once,
// in the order they are shown.
func ParseRoles(s string) ([]Role, error) {
	want := map[Role]bool{}
	for _, f := range strings.Split(s, ",") {
		r := Role(strings.ReplaceAll(strings.ToLower(strings.TrimSpace(f)), "-", "_"))
		if !slices.Contains(Roles, r) {
			return nil, fmt.Errorf("%q is not a role: use %s", strings.TrimSpace(f), RoleList())
		}
		want[r] = true
	}
	return slices.DeleteFunc(slices.Clone(Roles), func(r Role) bool { return !want[r] }), nil
}

// RoleList is every role's name, for a message.
func RoleList() string {
	names := make([]string, len(Roles))
	for i, r := range Roles {
		names[i] = string(r)
	}
	return strings.Join(names, ", ")
}

// ErrRoleNeeded is an operator made with nothing said of what they may do.
var ErrRoleNeeded = errors.New("say what they may do with a role: " + RoleList())

func roleNeeded(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "22023" {
		return ErrRoleNeeded
	}
	return err
}

// SetRoles replaces an active operator's roles (the CLI's way: the console
// asks a second Owner). It holds from their next request.
func SetRoles(ctx context.Context, pool *pgxpool.Pool, email string, roles []Role, by string) error {
	return inChain(ctx, pool, func(tx pgx.Tx) error { return SetRolesTx(ctx, tx, email, nil, roles, by, nil) })
}

// SetRolesTx is SetRoles in a transaction scoped to PlatformChain. With
// expect, it is ErrRolesChanged when they have others by now. more is added
// to the audit entry.
func SetRolesTx(ctx context.Context, tx pgx.Tx, email string, expect, roles []Role, by string, more map[string]any) error {
	if len(roles) == 0 {
		return ErrRoleNeeded
	}
	var id uuid.UUID
	var was []Role
	if err := tx.QueryRow(ctx, `SELECT id, was FROM taskiem_ops_operator_roles($1, $2)`, email, roles).Scan(&id, &was); err != nil {
		return notFound(err)
	}
	if expect != nil && !slices.Equal(expect, was) {
		return ErrRolesChanged
	}
	detail := map[string]any{"operator": id, "was": was, "roles": roles}
	maps.Copy(detail, more)
	return AuditTx(ctx, tx, by, "operator.roles", strings.ToLower(strings.TrimSpace(email)), detail)
}

// ErrRolesChanged is a change of roles asked for when they were others.
var ErrRolesChanged = errors.New("their roles have changed since this was asked for")

// InviteTx adds someone to the staff, or brings back one who was turned
// off, with nothing that signed them in before, and returns a one-time
// token for their passkey (EnrolURL).
func InviteTx(ctx context.Context, tx pgx.Tx, email, name string, roles []Role, by string, more map[string]any) (string, error) {
	if len(roles) == 0 {
		return "", ErrRoleNeeded
	}
	var id uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_staff_invite($1, $2, $3, $4)`, email, name, by, roles).Scan(&id); err != nil {
		return "", err
	}
	detail := map[string]any{"operator": id, "roles": roles}
	maps.Copy(detail, more)
	if err := AuditTx(ctx, tx, by, "operator.add", email, detail); err != nil {
		return "", err
	}
	return EnrolTx(ctx, tx, email, EnrolTTL, by)
}

// OffTx turns someone off for the Owner by, never themselves: their
// sessions and unused links end with it. It returns their email.
func OffTx(ctx context.Context, tx pgx.Tx, id, by uuid.UUID, actor, reason string) (string, error) {
	var email string
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_staff_off($1, $2)`, id, by).Scan(&email); err != nil {
		return "", err
	}
	return email, AuditTx(ctx, tx, actor, "operator.disable", email, map[string]any{"operator": id, "reason": reason})
}

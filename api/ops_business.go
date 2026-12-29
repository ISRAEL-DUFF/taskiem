package api

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/ops"
	phones "github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/totals"
)

// A business's page in the operator console, and finding it
// (docs/operator-console.md#one-business). Staff see states, times,
// counts, sums and its owners' names; never what is in a message, an order
// or a run, a customer's or a pupil's name, or an account number.

// opsFind is what someone typed to find a business, as each thing it could
// be. Only a name may be part of one.
type opsFind struct {
	hosts, slugs []string
	phone        string // digits, with the country's
	account      string
}

// opsTyped reads what someone typed as a number, in every way people write
// one: 0803…, +234…, 234… and wa.me links as WhatsApp gives it, brackets, and
// the invisible marks that come with a pasted one. digits is empty when it
// is not only a number; phone is as Taskiem keeps one, empty when it is none.
func opsTyped(q string) (digits, phone string) {
	number := q
	for _, link := range []string{"https://wa.me/", "http://wa.me/", "wa.me/"} {
		if len(q) > len(link) && strings.EqualFold(q[:len(link)], link) {
			number, _, _ = strings.Cut(q[len(link):], "?")
		}
	}
	other := false
	digits = strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9' || r == '+':
			return r
		case !unicode.IsSpace(r) && !unicode.Is(unicode.Cf, r) && !unicode.Is(unicode.Pd, r) && !strings.ContainsRune("().", r):
			other = true
		}
		return -1
	}, number)
	if other {
		return "", ""
	}
	if len(digits) == 13 && strings.HasPrefix(digits, phones.DefaultCountry) {
		digits = "+" + digits
	}
	if n, err := phones.Normalise(digits); err == nil {
		phone = n
	}
	return digits, phone
}

func parseOpsFind(q string, shopHosts []string) opsFind {
	f := opsFind{hosts: []string{}, slugs: []string{}}
	q = strings.TrimSpace(q)
	digits, number := opsTyped(q)
	f.phone = strings.TrimPrefix(number, "+")
	if len(digits) == 10 && digits[0] != '+' {
		f.account = digits
	}
	if q == "" || strings.Contains(q, "@") || strings.ContainsFunc(q, unicode.IsSpace) {
		return f // a name, or an email: no address
	}
	addr := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(q), "https://"), "http://")
	host := addr
	if i := strings.IndexAny(addr, "/?#:"); i >= 0 {
		host = addr[:i]
	}
	if !strings.Contains(host, ".") {
		if host == strings.ToLower(q) {
			f.slugs = append(f.slugs, host)
		}
		return f
	}
	bare := strings.TrimPrefix(strings.TrimSuffix(host, "."), "www.")
	f.hosts = append(f.hosts, bare, "www."+bare)
	// A page's address at Taskiem. The first word of any other address says
	// nothing: adafoods.example is not whoever took the page "adafoods".
	for _, h := range shopHosts {
		if slug, ok := strings.CutSuffix(bare, "."+strings.ToLower(h)); ok && slug != "" && !strings.Contains(slug, ".") {
			f.slugs = append(f.slugs, slug)
		}
	}
	return f
}

// opsBusinessFilters are the lists a page can link to.
var opsBusinessFilters = []string{"", "suspended", "unpaid", "trial", "ending", "stuck", "closed"}

type opsFoundRow struct {
	opsTenantRow
	// Found is what matched: name, id, page, website, whatsapp or account;
	// empty when nothing was searched for. website_claimed is one it gave and
	// has not proven, or no longer does.
	Found string `json:"found"`
}

func (s *Server) opsFindBusinesses(ctx context.Context, q, filter string, limit, offset int) ([]opsFoundRow, error) {
	f := parseOpsFind(q, s.PublicHosts)
	rows, err := s.Store.Pool.Query(ctx, `SELECT id, name, parent_id, status, created_at, plan_id, subscription_status, pool, kind, found
		FROM taskiem_ops_find_businesses($1, $2, $3, $4, $5, $6, $7, $8)`, strings.TrimSpace(q), f.hosts, f.slugs, f.phone, f.account, filter, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (x opsFoundRow, err error) {
		return x, r.Scan(&x.ID, &x.Name, &x.Parent, &x.Status, &x.CreatedAt, &x.Plan, &x.Subscription, &x.Pool, &x.Kind, &x.Found)
	})
}

func (s *Server) opsTenants(w http.ResponseWriter, r *http.Request) {
	// The list pages: limit defaults to 50 (up to 200), offset to 0. One row
	// more than the limit is read to know whether "load more" has anything.
	// A limit of 0 must not reach the database: it clamps up to 1, which once
	// showed only the newest tenant.
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 {
		limit = 50
	}
	limit = min(limit, 200)
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	filter := r.URL.Query().Get("filter")
	if !slices.Contains(opsBusinessFilters, filter) {
		writeErr(w, http.StatusBadRequest, "filter is suspended, unpaid, trial, ending or stuck")
		return
	}
	out, err := s.opsFindBusinesses(r.Context(), r.URL.Query().Get("q"), filter, limit+1, offset)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	more := len(out) > limit
	if more {
		out = out[:limit]
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenants": nonNil(out), "has_more": more})
}

// opsWaiting is things waiting, and since when the oldest has.
type opsWaiting struct {
	Count  int64      `json:"count"`
	Oldest *time.Time `json:"oldest"`
}

// opsPeriod is 30 days, today included, and the 30 before.
type opsPeriod struct {
	Now    totals.Figures `json:"now"`
	Before totals.Figures `json:"before"`
}

type opsSelling struct {
	Page     *opsShop    `json:"page"` // null: never made one
	Fronts   []string    `json:"fronts"`
	Items    int64       `json:"items"`
	Services int64       `json:"services"`
	Codes    int64       `json:"discount_codes"`
	Places   int64       `json:"places"`
	Websites []opsDomain `json:"websites"`
	// ToAccept is orders and bookings nobody has answered.
	ToAccept opsWaiting `json:"to_accept"`
}

type opsShop struct {
	Address     string     `json:"address"`
	URL         string     `json:"url"` // where it is live; empty when it is not
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	Paused      *string    `json:"paused"` // why it takes no orders, in Taskiem's words
	ReopenAt    *time.Time `json:"reopen_at"`
	SyncedAt    *time.Time `json:"catalogue_synced_at"`
	SyncFailed  bool       `json:"catalogue_failed"`
}

type opsDomain struct {
	Host         string     `json:"host"`
	VerifiedAt   *time.Time `json:"verified_at"`
	FailingSince *time.Time `json:"failing_since"`
}

type opsMoney struct {
	Wallet *opsWallet `json:"wallet"` // null: none asked for
	// BankSetAt is when the account customers are told to pay changed last.
	BankSetAt       *time.Time `json:"bank_set_at"`
	Withdrawals     opsWaiting `json:"withdrawals_waiting"`
	WithdrawalsFail int64      `json:"withdrawals_failed"` // in 30 days
	PaymentsUnknown opsWaiting `json:"payments_unknown"`   // sent, and the bank has not said
	PaymentsFailed  int64      `json:"payments_failed"`
	// Invoices and credit sales still owed, as its own list of who owes it.
	InvoicesOpen     int64 `json:"invoices_open"`
	InvoicesOverdue  int64 `json:"invoices_overdue"`
	InvoicesDisputed int64 `json:"invoices_disputed"`
}

type opsWallet struct {
	Mode      string    `json:"mode"`
	HasNumber bool      `json:"has_number"`
	Problem   bool      `json:"problem"` // the bank refused to give it one
	Tier      *string   `json:"tier"`
	CreatedAt time.Time `json:"created_at"`
}

type opsSchools struct {
	Pupils  int64   `json:"pupils"`
	Classes int64   `json:"classes"`
	Term    *string `json:"term"`
	TermEnd *string `json:"term_ends"`
	Behind  int64   `json:"behind"` // instalments missed, in 30 days
}

type opsAutomation struct {
	Workflows int64 `json:"workflows"`
	Live      int64 `json:"live"`
	// Runs that started in 7 days.
	Runs      int64            `json:"runs"`
	Failed    int64            `json:"failed"`
	Check     opsWaiting       `json:"to_check"` // stopped because an effect may or may not have happened
	Approvals opsWaiting       `json:"approvals"`
	Services  []opsConnection  `json:"connections"`
	Refused   []opsRefusedCall `json:"refused"`
}

// opsConnection is how many connections to a service are in a state.
type opsConnection struct {
	Service string `json:"service"`
	Status  string `json:"status"`
	Count   int64  `json:"count"`
}

// opsRefusedCall is calls that started nothing, in 7 days.
type opsRefusedCall struct {
	Reason string    `json:"reason"`
	Hits   int64     `json:"hits"`
	LastAt time.Time `json:"last_at"`
}

type opsChannels struct {
	WhatsApp []opsNumber `json:"whatsapp"`
	// Messages to customers in 30 days, and staff's that could not be sent.
	Sent     int64 `json:"sent"`
	Failed   int64 `json:"failed"`
	StaffNot int64 `json:"staff_failed"`
	// Invoices, receipts and other notices to people outside, not sent.
	NoticesNot int64 `json:"notices_failed"`
	Sites      int64 `json:"sites"`
	SitesBad   int64 `json:"sites_failing"`
	Emails     int64 `json:"email_addresses"`
	EmailOff   int64 `json:"email_addresses_stopped"`
	USSD       int64 `json:"ussd"`
}

type opsNumber struct {
	Status string    `json:"status"`
	OwnApp bool      `json:"own_app"`
	Since  time.Time `json:"since"`
}

type opsTeam struct {
	Owners   []opsOwner `json:"owners"`
	Roles    []opsRoleN `json:"roles"`
	Invited  int64      `json:"invited"`
	Riders   int64      `json:"riders"`
	LastSeen *time.Time `json:"last_seen"` // anyone's, signed in here
}

type opsOwner struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Status string    `json:"status"`
}

type opsRoleN struct {
	Role  string `json:"role"` // empty: the roles it made itself
	Count int64  `json:"count"`
}

// opsBill is an invoice of Taskiem's to the business.
type opsBill struct {
	ID        uuid.UUID  `json:"id"`
	Number    string     `json:"number"`
	Kind      string     `json:"kind"`
	Plan      string     `json:"plan"`
	Status    string     `json:"status"`
	TotalKobo int64      `json:"total_kobo"`
	IssuedAt  time.Time  `json:"issued_at"`
	DueAt     time.Time  `json:"due_at"`
	PaidAt    *time.Time `json:"paid_at"`
}

type opsCards struct {
	Period     opsPeriod     `json:"period"`
	Selling    opsSelling    `json:"selling"`
	Money      opsMoney      `json:"money"`
	Schools    *opsSchools   `json:"schools"` // null: not a school
	Automation opsAutomation `json:"automation"`
	Channels   opsChannels   `json:"channels"`
	Team       opsTeam       `json:"team"`
	Bills      []opsBill     `json:"bills"` // null without ops.Revenue
}

// one reads a single row into fields.
type opsOne struct {
	into []any
	sql  string
}

func opsBusinessCards(ctx context.Context, tx pgx.Tx, id uuid.UUID, on areas.State, roles []ops.Role, previewDomain string, now time.Time) (*opsCards, error) {
	c := &opsCards{Period: opsPeriod{Now: totals.Figures{}, Before: totals.Figures{}}}
	today := now.In(storefront.Lagos)
	end := time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, storefront.Lagos)
	mid := end.AddDate(0, 0, -30)
	days, err := totals.Business(ctx, tx, id, mid.AddDate(0, 0, -30), end)
	if err != nil {
		return nil, err
	}
	for d, f := range days {
		into := c.Period.Now
		if d < mid.Format("2006-01-02") {
			into = c.Period.Before
		}
		for k, v := range f {
			into[k] += v
		}
	}

	var shop opsShop
	var status *string
	se, m, a, ch, t := &c.Selling, &c.Money, &c.Automation, &c.Channels, &c.Team
	var wallet opsWallet
	var mode *string
	var made *time.Time
	for _, q := range []opsOne{
		{[]any{&shop.Address, &status, &shop.PublishedAt, &shop.Paused, &shop.ReopenAt, &shop.SyncedAt, &shop.SyncFailed},
			`SELECT COALESCE(max(COALESCE(published_slug, slug)), ''), max(status), max(published_at), max(orders_paused), max(reopen_at), max(catalogue_synced_at),
			COALESCE(bool_or(catalogue_error IS NOT NULL AND catalogue_error <> ''), false) FROM storefronts WHERE tenant_id = $1`},
		{[]any{&se.Items, &se.Services, &se.Codes, &se.Places}, `SELECT (SELECT count(*) FROM storefront_catalogue WHERE storefront_id = (SELECT id FROM storefronts WHERE tenant_id = $1)),
			(SELECT count(*) FROM storefront_services WHERE storefront_id = (SELECT id FROM storefronts WHERE tenant_id = $1)),
			(SELECT count(*) FROM discount_codes WHERE tenant_id = $1 AND active AND (last_day IS NULL OR last_day >= (now() AT TIME ZONE 'Africa/Lagos')::date)),
			(SELECT count(*) FROM business_places WHERE tenant_id = $1 AND retired_at IS NULL)`},
		{[]any{&se.ToAccept.Count, &se.ToAccept.Oldest}, `SELECT count(*), min(created_at) FROM storefront_orders WHERE tenant_id = $1 AND stage = 'to_accept'`},

		{[]any{&mode, &wallet.HasNumber, &wallet.Problem, &wallet.Tier, &made}, `SELECT max(mode), COALESCE(bool_or(account_number IS NOT NULL), false),
			COALESCE(bool_or(account_problem IS NOT NULL), false), max(tier), max(created_at) FROM receive_money WHERE tenant_id = $1`},
		{[]any{&m.BankSetAt}, `SELECT max(set_at) FROM business_bank_accounts WHERE tenant_id = $1`},
		{[]any{&m.PaymentsUnknown.Count, &m.PaymentsUnknown.Oldest, &m.PaymentsFailed}, `SELECT count(*) FILTER (WHERE status = 'unknown'), min(created_at) FILTER (WHERE status = 'unknown'),
			count(*) FILTER (WHERE status IN ('failed', 'reversed') AND created_at >= now() - interval '30 days') FROM payments WHERE tenant_id = $1 AND NOT personal`},
		{[]any{&m.InvoicesOpen, &m.InvoicesOverdue, &m.InvoicesDisputed}, `SELECT count(*) FILTER (WHERE status IN ('recorded', 'sent', 'part_paid', 'overdue')), count(*) FILTER (WHERE status = 'overdue'),
			count(*) FILTER (WHERE disputed AND status IN ('recorded', 'sent', 'part_paid', 'overdue')) FROM customer_invoices WHERE tenant_id = $1`},

		{[]any{&a.Workflows, &a.Live}, `SELECT count(*), count(*) FILTER (WHERE active_version IS NOT NULL) FROM workflows WHERE tenant_id = $1`},
		{[]any{&a.Runs, &a.Failed}, `SELECT count(*), count(*) FILTER (WHERE status = 'failed') FROM runs WHERE tenant_id = $1 AND started_at >= now() - interval '7 days'`},
		{[]any{&a.Check.Count, &a.Check.Oldest}, `SELECT count(*), min(started_at) FROM runs WHERE tenant_id = $1 AND status NOT IN ('completed', 'failed', 'cancelled') AND status = 'needs_reconciliation'`},
		{[]any{&a.Approvals.Count, &a.Approvals.Oldest}, `SELECT count(*), min(requested_at) FROM approvals WHERE tenant_id = $1 AND status = 'open'`},

		{[]any{&ch.Sent, &ch.Failed}, `SELECT count(*), count(*) FILTER (WHERE delivery = 'failed') FROM customer_messages WHERE tenant_id = $1 AND mine AND created_at >= now() - interval '30 days'`},
		// A notice with no member is to someone outside: an invoice, a receipt.
		{[]any{&ch.StaffNot, &ch.NoticesNot}, `SELECT count(*) FILTER (WHERE user_id IS NOT NULL AND kind <> 'payee_paid'), count(*) FILTER (WHERE user_id IS NULL OR kind = 'payee_paid')
			FROM whatsapp_outbox WHERE tenant_id = $1 AND status = 'dead' AND finished_at >= now() - interval '30 days'`},
		{[]any{&ch.Sites, &ch.SitesBad}, `SELECT count(*) FILTER (WHERE verified_at IS NOT NULL), count(*) FILTER (WHERE verified_at IS NOT NULL AND failing_since IS NOT NULL) FROM embed_sites WHERE tenant_id = $1`},
		{[]any{&ch.Emails, &ch.EmailOff}, `SELECT count(*) FILTER (WHERE status = 'live'), count(*) FILTER (WHERE status = 'suspended') FROM email_endpoints WHERE tenant_id = $1`},
		{[]any{&ch.USSD}, `SELECT count(*) FROM ussd_channels WHERE tenant_id = $1 AND status = 'active'`},

		{[]any{&t.Invited, &t.Riders, &t.LastSeen}, `SELECT (SELECT count(*) FROM member_invitations WHERE tenant_id = $1),
			(SELECT count(*) FROM riders WHERE tenant_id = $1 AND active AND retired_at IS NULL),
			(SELECT max(COALESCE(s.last_used_at, s.created_at)) FROM memberships m JOIN sessions s ON s.user_id = m.user_id AND s.tenant_id = m.tenant_id WHERE m.tenant_id = $1)`},
	} {
		if err := tx.QueryRow(ctx, q.sql, id).Scan(q.into...); err != nil {
			return nil, err
		}
	}
	if status != nil {
		shop.Status = *status
		if shop.Status == "published" {
			sf, err := storefront.Get(ctx, tx, id)
			if err != nil {
				return nil, err
			}
			shop.URL = sf.URL(previewDomain)
		}
		se.Page = &shop
	}
	if mode != nil {
		wallet.Mode, wallet.CreatedAt = *mode, *made
		m.Wallet = &wallet
	}
	// A withdrawal is each payout at its latest status.
	if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'pending'), min(at) FILTER (WHERE status = 'pending'),
		count(*) FILTER (WHERE status IN ('failed', 'reversed') AND at >= now() - interval '30 days')
		FROM (`+moneylog.WalletPayoutsSQL+`) p`, id, moneylog.WalletChannel).Scan(&m.Withdrawals.Count, &m.Withdrawals.Oldest, &m.WithdrawalsFail); err != nil {
		return nil, err
	}

	if on.On(areas.Schools) {
		x := &opsSchools{}
		if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM school_students WHERE tenant_id = $1 AND status = 'active'),
			(SELECT count(*) FROM school_classes WHERE tenant_id = $1 AND deleted_at IS NULL),
			(SELECT max(name) FROM school_terms WHERE tenant_id = $1 AND current), (SELECT max(ends_on)::text FROM school_terms WHERE tenant_id = $1 AND current),
			(SELECT count(*) FROM school_plan_arrears WHERE tenant_id = $1 AND marked_at >= now() - interval '30 days')`, id).Scan(&x.Pupils, &x.Classes, &x.Term, &x.TermEnd, &x.Behind); err != nil {
			return nil, err
		}
		c.Schools = x
	}

	if se.Fronts, err = opsList[string](ctx, tx, `SELECT kind FROM storefront_fronts WHERE tenant_id = $1 AND enabled ORDER BY position, id LIMIT 50`, id); err != nil {
		return nil, err
	}
	if se.Websites, err = opsRows[opsDomain](ctx, tx, `SELECT host, verified_at, failing_since FROM storefront_domains WHERE tenant_id = $1 ORDER BY is_primary DESC, host LIMIT 20`, id); err != nil {
		return nil, err
	}
	if a.Services, err = opsRows[opsConnection](ctx, tx, `SELECT connector, status, count(*) FROM connections WHERE tenant_id = $1 GROUP BY 1, 2 ORDER BY status = 'active', 1, 2 LIMIT 100`, id); err != nil {
		return nil, err
	}
	if a.Refused, err = opsRows[opsRefusedCall](ctx, tx, `SELECT reason, sum(hits)::bigint, max(last_at) FROM ingest_refusals WHERE tenant_id = $1 AND day > (now() AT TIME ZONE 'UTC')::date - 7
		GROUP BY 1 ORDER BY 2 DESC LIMIT 20`, id); err != nil {
		return nil, err
	}
	if ch.WhatsApp, err = opsRows[opsNumber](ctx, tx, `SELECT status, own_app, created_at FROM whatsapp_numbers WHERE tenant_id = $1 ORDER BY created_at LIMIT 20`, id); err != nil {
		return nil, err
	}
	if t.Owners, err = opsRows[opsOwner](ctx, tx, `SELECT u.id, u.name, u.status FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $1 AND m.role = 'owner' ORDER BY m.created_at, u.id LIMIT 20`, id); err != nil {
		return nil, err
	}
	if t.Roles, err = opsRows[opsRoleN](ctx, tx, `SELECT role, count(*) FROM memberships WHERE tenant_id = $1 GROUP BY 1 ORDER BY 2 DESC, 1`, id); err != nil {
		return nil, err
	}
	// A role the business made has a name of its choosing: only how many.
	named, others := t.Roles[:0], int64(0)
	for _, x := range t.Roles {
		if access.Builtin(x.Role) {
			named = append(named, x)
		} else {
			others += x.Count
		}
	}
	if t.Roles = named; others > 0 {
		t.Roles = append(t.Roles, opsRoleN{Role: "", Count: others})
	}
	if ops.Can(roles, ops.Revenue) {
		if c.Bills, err = opsRows[opsBill](ctx, tx, `SELECT id, number, kind, plan_id, status, total_kobo, issued_at, due_at, paid_at FROM invoices WHERE tenant_id = $1 ORDER BY issued_at DESC LIMIT 12`, id); err != nil {
			return nil, err
		}
	} else {
		delete(c.Period.Now, totals.RevenueKobo)
		delete(c.Period.Before, totals.RevenueKobo)
	}
	return c, nil
}

func opsRows[T any](ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]T, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	return nonNil(out), err
}

func opsList[T any](ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]T, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[T])
	return nonNil(out), err
}

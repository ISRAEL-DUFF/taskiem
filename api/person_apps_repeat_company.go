package api

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// What the company's own screens ask about repeated payments
// (docs/spec/business-apps.md §14.5): who pays, what each answered to a new
// price, asking for one, and keeping the old one after all.

// appKnown is what a person lets a company see of who they are.
type appKnown struct {
	Name, Phone string
	Business    bool
}

// appKnownTx are the names and phones of those who pay a company again and
// again, by the id it knows them by, each only where they let it see that:
// of these customers, or, with like, of all whose name or phone holds it.
func appKnownTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customers []string, like string) (map[string]appKnown, error) {
	out := map[string]appKnown{}
	lives, err := appVersions(ctx, tx, tenant, `state = 'live'`)
	if err != nil || len(lives) == 0 || like == "" && len(customers) == 0 {
		return out, err
	}
	var name, phone *string
	if like != "" {
		name, customers = &like, nil
		if d := phoneDigits(like); len(d) >= 3 {
			phone = &d
		}
	}
	rows, err := tx.Query(ctx, `SELECT customer_id, COALESCE(name, ''), COALESCE(phone, ''), business FROM taskiem_app_known($1, $2, $3, $4, $5)`, tenant, customers, lives[0].Doc.Sees, name, phone)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var k appKnown
		if err := rows.Scan(&id, &k.Name, &k.Phone, &k.Business); err != nil {
			return nil, err
		}
		out[id] = k
	}
	return out, rows.Err()
}

func (o *bizAgreementOut) knownAs(k appKnown) {
	o.Name, o.Phone, o.Business = k.Name, k.Phone, k.Business
}

// phoneDigits are the digits of a phone, or a part of one, as it is typed
// here: 0803 412 is 803412, which +234803412… holds too. Empty when it holds
// a letter.
func phoneDigits(v string) string {
	if strings.ContainsFunc(v, unicode.IsLetter) {
		return ""
	}
	d := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, v)
	return strings.TrimPrefix(d, "0")
}

// bizPlanOut is how a plan stands: how many pay, and a new price that was
// asked for.
type bizPlanOut struct {
	Plan string `json:"plan"`
	// For is what the last of them agreed it is for.
	For    string `json:"for"`
	Paying int    `json:"paying"`
	// AmountKobo is what each of them pays; left out when they do not all pay
	// the same.
	AmountKobo int64           `json:"amount_kobo,omitempty"`
	Every      string          `json:"every"`
	By         string          `json:"by"`
	Price      *bizPlanPricing `json:"price,omitempty"`
}

// bizPlanPricing is a new price of a plan, and what people answered.
type bizPlanPricing struct {
	AmountKobo int64 `json:"amount_kobo"`
	// WasKobo is what those asked pay now.
	WasKobo int64  `json:"was_kobo"`
	From    string `json:"from"`
	Why     string `json:"why,omitempty"`
	// Lower needs no answer.
	Lower   bool `json:"lower,omitempty"`
	Agreed  int  `json:"agreed"`
	Waiting int  `json:"waiting"`
	No      int  `json:"no"`
}

// bizPlansTx are the plans that people pay now. Of a plan with more than one
// new price asked for (one person's own besides), the one most were asked.
func bizPlansTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]bizPlanOut, error) {
	rows, err := tx.Query(ctx, `SELECT g.plan, (array_agg(g.what_for ORDER BY g.id DESC))[1], count(*)::int, CASE WHEN min(g.amount_kobo) = max(g.amount_kobo) THEN min(g.amount_kobo) ELSE 0 END,
			(array_agg(g.every ORDER BY g.id DESC))[1], (array_agg(g.starts ORDER BY g.id DESC))[1]
		FROM app_agreements g WHERE g.tenant_id = $1 AND g.state = 'active' AND g.plan <> '' GROUP BY g.plan ORDER BY count(*) DESC, g.plan`, tenant)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (bizPlanOut, error) {
		var p bizPlanOut
		err := r.Scan(&p.Plan, &p.For, &p.Paying, &p.AmountKobo, &p.Every, &p.By)
		return p, err
	})
	if err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT DISTINCT ON (x.plan) x.plan, x.price_kobo, x.price_from, x.was, x.why, x.yes, x.waiting, x.no FROM (
			SELECT g.plan, g.price_kobo, g.price_from, mode() WITHIN GROUP (ORDER BY g.amount_kobo) AS was, COALESCE(max(g.price_why), '') AS why, count(*) AS n,
				(count(*) FILTER (WHERE g.price_ok))::int AS yes, (count(*) FILTER (WHERE g.price_ok IS NULL))::int AS waiting, (count(*) FILTER (WHERE NOT g.price_ok))::int AS no
			FROM app_agreements g WHERE g.tenant_id = $1 AND g.state = 'active' AND g.plan <> '' AND g.price_kobo IS NOT NULL GROUP BY g.plan, g.price_kobo, g.price_from) x
		ORDER BY x.plan, x.n DESC, x.price_from DESC`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var plan string
		var from time.Time
		var x bizPlanPricing
		if err := rows.Scan(&plan, &x.AmountKobo, &from, &x.WasKobo, &x.Why, &x.Agreed, &x.Waiting, &x.No); err != nil {
			return nil, err
		}
		x.From, x.Lower = dayOut(from), x.AmountKobo <= x.WasKobo
		if i := slices.IndexFunc(out, func(p bizPlanOut) bool { return p.Plan == plan }); i >= 0 {
			out[i].Price = &x
		}
	}
	return out, rows.Err()
}

// bizNotPaid: the last payment of it that came due was not made.
const bizNotPaid = `(g.state = 'active' AND COALESCE((SELECT d.state IN ('unpaid', 'missed') FROM app_agreement_payments d
	WHERE d.agreement_id = g.id AND d.state NOT IN ('planned', 'cancelled') ORDER BY d.seq DESC, d.created_at DESC LIMIT 1), false))`

// businessAgreements is GET /v1/app/agreements: the newest first, 50 at a
// time (before: the last one's number). status=active, unpaid (of those, the
// last payment was not made) or ended for those only; plan for one plan's;
// answer=waiting, agreed or no for what was answered to that plan's new
// price; q for a name or phone they let the company see, or its own number.
func (s *Server) businessAgreements(w http.ResponseWriter, r *http.Request) {
	ctx, tenant, query := r.Context(), principalFrom(r.Context()).TenantID, r.URL.Query()
	before, status, plan, answer, q := uuid.Max, query.Get("status"), query.Get("plan"), query.Get("answer"), strings.TrimSpace(query.Get("q"))
	bad := func(msg string) { writeErr(w, http.StatusBadRequest, msg) }
	if v := query.Get("before"); v != "" {
		id, ok := bizapps.ParseAgreementID(v)
		if !ok {
			bad("before is a repeated payment's number")
			return
		}
		before = id
	}
	switch {
	case !slices.Contains([]string{"", "active", "unpaid", "ended"}, status):
		bad("status is active, unpaid or ended")
		return
	case !slices.Contains([]string{"", "waiting", "agreed", "no"}, answer):
		bad("answer is waiting, agreed or no")
		return
	case answer != "" && plan == "":
		bad("answer is about one plan's new price: name the plan")
		return
	case len([]rune(q)) > 80:
		bad("q is part of a name, a phone or your own number, in up to 80 letters")
		return
	}
	out, more := []bizAgreementOut{}, false
	var active, unpaid, ended int
	plans := []bizPlanOut{}
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if plans, err = bizPlansTx(ctx, tx, tenant); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE g.state = 'active'), count(*) FILTER (WHERE `+bizNotPaid+`), count(*) FILTER (WHERE g.state = 'ended') FROM app_agreements g WHERE g.tenant_id = $1 AND g.state IN ('active', 'ended')`, tenant).Scan(&active, &unpaid, &ended); err != nil {
			return err
		}
		cond, args := `g.tenant_id = $1 AND g.id < $2 AND g.state IN ('active', 'ended')`, []any{tenant, before}
		and := func(c string, arg any) {
			args = append(args, arg)
			cond += " AND " + strings.ReplaceAll(c, "$?", "$"+strconv.Itoa(len(args)))
		}
		switch status {
		case "unpaid":
			cond += " AND " + bizNotPaid
		case "active", "ended":
			and(`g.state = $?`, status)
		}
		if plan != "" {
			and(`g.plan = $?`, plan)
		}
		if answer != "" {
			i := slices.IndexFunc(plans, func(p bizPlanOut) bool { return p.Plan == plan && p.Price != nil })
			if i < 0 {
				return nil // no new price is asked for
			}
			and(`g.state = 'active' AND g.price_kobo = $?`, plans[i].Price.AmountKobo)
			and(`g.price_from = $?::date`, plans[i].Price.From)
			cond += map[string]string{"waiting": ` AND g.price_ok IS NULL`, "agreed": ` AND g.price_ok`, "no": ` AND NOT g.price_ok`}[answer]
		}
		if q != "" {
			found, err := appKnownTx(ctx, tx, tenant, nil, q)
			if err != nil {
				return err
			}
			ids := []string{}
			for id := range found {
				ids = append(ids, id)
			}
			id, _ := bizapps.ParseAgreementID(q)
			args = append(args, ids, q, id)
			n := len(args)
			cond += fmt.Sprintf(` AND (g.customer_id = ANY ($%d) OR position(lower($%d) IN lower(g.ref)) > 0 OR g.customer_id = $%d OR g.id = $%d)`, n-2, n-1, n-1, n)
		}
		rows, err := tx.Query(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE `+cond+` ORDER BY g.id DESC LIMIT 51`, args...)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (agreementRow, error) { return scanAgreement(r) })
		if err != nil {
			return err
		}
		more = len(list) > 50
		list = list[:min(len(list), 50)]
		ids := make([]string, 0, len(list))
		for i := range list {
			ids = append(ids, list[i].Customer)
		}
		known, err := appKnownTx(ctx, tx, tenant, ids, "")
		if err != nil {
			return err
		}
		for i := range list {
			o, err := bizAgreementTx(ctx, tx, &list[i], false)
			if err != nil {
				return err
			}
			o.knownAs(known[o.Customer])
			out = append(out, o)
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agreements": out, "more": more, "active": active, "unpaid": unpaid, "ended": ended, "plans": nonNil(plans)})
}

// Who a new price is for.
const (
	priceNow     = "now"     // those who pay now
	priceJoiners = "joiners" // who joins from now on
	priceBoth    = "both"
)

// appPriceIn asks for a new price.
type appPriceIn struct {
	Plan       string `json:"plan"`
	Agreement  string `json:"agreement"`
	AmountKobo int64  `json:"amount_kobo"`
	From       string `json:"from"`
	Why        string `json:"why"`
	Who        string `json:"who"`
}

// priceAgreements is POST /v1/app/agreements/price {plan | agreement,
// amount_kobo, from, why, who}: a new price, for everyone on a plan or for
// one person, from a day at least a week ahead. A higher one needs each
// person's yes; a lower one does not. who=both changes the plan itself too,
// for who joins from now on, and joiners that alone.
func (s *Server) priceAgreements(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	tenant := p.TenantID
	var in appPriceIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	bad := func(msg string) { writeErr(w, http.StatusUnprocessableEntity, msg) }
	in.Who = cmp.Or(in.Who, priceNow)
	from, err := time.Parse(time.DateOnly, in.From)
	why, ok := bizapps.CleanWhy(in.Why)
	now := s.appNow()
	switch {
	case (in.Plan == "") == (in.Agreement == ""):
		bad("Name a plan, for everyone on it, or one agreement.")
		return
	case in.Who != priceNow && in.Who != priceJoiners && in.Who != priceBoth:
		bad("who is now, joiners or both.")
		return
	case in.Who != priceNow && in.Plan == "":
		bad("People who join see a plan's price. Name the plan.")
		return
	case in.AmountKobo < bizapps.MinPayKobo || in.AmountKobo > bizapps.MaxPayKobo:
		bad("amount_kobo is a whole number of kobo, from 100 (₦1).")
		return
	case in.Who != priceJoiners && err != nil:
		bad("from is the day the new price starts, as 2027-05-15.")
		return
	case in.Who != priceJoiners && from.Before(dayOf(now).AddDate(0, 0, bizapps.RepeatPriceNotice)):
		bad("Start the new price at least " + strconv.Itoa(bizapps.RepeatPriceNotice) + " days from now, so people can read of it first.")
		return
	case !ok:
		bad("why is why the price changes, in up to 60 letters.")
		return
	case in.Who != priceNow && !p.Can(PermAppPublish):
		writeErr(w, http.StatusForbidden, "Only someone who may publish your app can change the price people who join see.")
		return
	}
	asked, lower, version := 0, 0, 0
	var doc *bizapps.Document
	err = s.tx(r, func(tx pgx.Tx) error {
		if in.Who != priceNow {
			var err error
			if version, doc, err = s.planPriceTx(ctx, tx, p, in.Plan, in.AmountKobo); err != nil {
				return err
			}
		}
		if in.Who != priceJoiners {
			cond, arg, err := pricedCond(ctx, tx, tenant, in.Plan, in.Agreement)
			if err != nil {
				return err
			}
			// The price they have: one agreed to and not started is theirs too,
			// and is replaced. The round tells each of them.
			rows, err := tx.Query(ctx, `UPDATE app_agreements g SET price_kobo = $3, price_from = $4, price_why = NULLIF($5, ''), price_ok = CASE WHEN $3 <= g.amount_kobo THEN true END, price_told_at = NULL, say_kept = false, look_at = now()
				WHERE g.tenant_id = $1 AND `+cond+` AND g.state = 'active' AND g.ends_on >= $4 AND ($3 <> g.amount_kobo OR g.price_kobo IS NOT NULL)
					AND (g.price_kobo, g.price_from) IS DISTINCT FROM ($3, $4) RETURNING g.price_ok IS TRUE`, tenant, arg, in.AmountKobo, from, why)
			if err != nil {
				return err
			}
			list, err := pgx.CollectRows(rows, pgx.RowTo[bool])
			if err != nil {
				return err
			}
			for _, l := range list {
				if l {
					lower++
				} else {
					asked++
				}
			}
		}
		raw, _ := json.Marshal(in)
		var detail map[string]any
		_ = json.Unmarshal(raw, &detail)
		if version > 0 {
			detail["version"] = version
		}
		return auditTx(r, tx, "app.agreement_price", "app", detail)
	})
	if err != nil {
		s.bizFail(w, r, err)
		return
	}
	if version > 0 {
		s.background(ctx, "app to git", func(ctx context.Context) { s.proposeAppToGit(ctx, tenant, version, doc, p.Actor()) })
	}
	writeJSON(w, http.StatusOK, map[string]any{"asked": asked, "lower": lower, "joiners": in.Who != priceNow})
}

// pricedCond names the agreements a price is about, in SQL whose $2 is arg:
// those on a plan, or one that still goes.
func pricedCond(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, plan, number string) (cond string, arg any, err error) {
	if number == "" {
		return `g.plan = $2`, plan, nil
	}
	g, err := companyAgreement(ctx, tx, tenant, number, "")
	if err != nil {
		return "", nil, err
	}
	if g.State != "active" {
		return "", nil, customerSendErr{http.StatusConflict, "This has ended, so its price cannot change."}
	}
	return `g.id = $2`, g.ID, nil
}

// planPriceTx changes what a plan costs who joins from now on, and nothing
// else of the app: a version like the live one but for that amount answers
// from now, and the draft has it too, whatever else it holds. Nothing in it
// is for Taskiem's people to look at.
func (s *Server) planPriceTx(ctx context.Context, tx pgx.Tx, p *Principal, plan string, kobo int64) (int, *bizapps.Document, error) {
	no := func(msg string) (int, *bizapps.Document, error) {
		return 0, nil, customerSendErr{http.StatusConflict, msg}
	}
	a, err := loadBusinessApp(ctx, tx, p.TenantID, true)
	if err != nil {
		return 0, nil, err
	}
	if path, repo, err := appInGit(ctx, tx, p.TenantID); err != nil {
		return 0, nil, err
	} else if path != "" {
		return no("Your app is kept in Git. Change the plan in " + path + " in " + repo + " for people who join.")
	}
	vs, err := appVersions(ctx, tx, p.TenantID, `state IN ('live', 'waiting', 'some')`)
	if err != nil {
		return 0, nil, err
	}
	i := slices.IndexFunc(vs, func(v appVersionRow) bool { return v.State == "live" })
	switch {
	case a.Status == "closed":
		return no("This app is closed.")
	case i < 0:
		return no("Your app is not live yet: change the plan itself.")
	case len(vs) > 1:
		return no("Another version of your app is waiting, or is with some people first. Finish that, then change the price for people who join.")
	}
	live := vs[i]
	set := func(d *bizapps.Document) (found, changed bool) {
		for j := range d.Plans {
			if x := &d.Plans[j]; x.Name == plan {
				found, changed = true, x.AmountKobo != kobo
				was := invoicing.Naira(x.AmountKobo)
				x.AmountKobo = kobo
				for n := range d.Commands {
					if c := &d.Commands[n]; c.Plan == plan {
						c.About = repriced(c.About, was, invoicing.Naira(kobo))
					}
				}
			}
		}
		return found, changed
	}
	found, changed := set(live.Doc)
	if !found {
		return no("People who join are not offered this plan any more.")
	}
	draft, err := bizapps.Parse(a.Draft)
	if err != nil {
		return 0, nil, err
	}
	if _, other := set(draft); other {
		raw, _ := json.Marshal(draft)
		if _, err := tx.Exec(ctx, `UPDATE business_apps SET draft = $2, draft_rev = draft_rev + 1, updated_at = now(), updated_by = $3 WHERE tenant_id = $1`, p.TenantID, raw, p.Actor()); err != nil {
			return 0, nil, err
		}
	}
	if !changed {
		return 0, nil, nil
	}
	if probs := live.Doc.Problems(); len(probs) > 0 {
		return no(probs[0].Message)
	}
	raw, _ := json.Marshal(live.Doc)
	tried, _ := json.Marshal(nonNil(live.Tried))
	version := 0
	if err := tx.QueryRow(ctx, `INSERT INTO business_app_versions (tenant_id, version, document, links, state, why, tried, published_by)
		SELECT $1, COALESCE(max(version), 0) + 1, $2, $3, 'waiting', '{}', $4, $5 FROM business_app_versions WHERE tenant_id = $1 RETURNING version`,
		p.TenantID, raw, nonNil(live.Links), tried, p.Actor()).Scan(&version); err != nil {
		return 0, nil, err
	}
	return version, live.Doc, appGoLiveTx(ctx, tx, p.TenantID, version, p.Actor())
}

// repriced is what a command says it does, with the plan's price in it as it
// is now: "₦15,000 every month" is not left to say the old one.
func repriced(about, was, now string) string {
	at := strings.Index(about, was)
	if at < 0 {
		return about
	}
	if rest := about[at+len(was):]; len(rest) > 1 && (rest[0] == ',' || rest[0] == '.') && rest[1] >= '0' && rest[1] <= '9' || rest != "" && rest[0] >= '0' && rest[0] <= '9' {
		return about // a longer amount that starts the same
	} else {
		return about[:at] + now + rest
	}
}

// keepAgreementPrice is POST /v1/app/agreements/price/keep {plan |
// agreement}: a higher price that was asked for and has not started is taken
// back, whatever was answered to it, and who was told of it is told that they
// pay as before. A lower one was promised, and stays.
func (s *Server) keepAgreementPrice(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	var in struct {
		Plan      string `json:"plan"`
		Agreement string `json:"agreement"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if (in.Plan == "") == (in.Agreement == "") {
		writeErr(w, http.StatusUnprocessableEntity, "Name a plan, for everyone on it, or one agreement.")
		return
	}
	// The first day whose price has not started at this hour.
	now := s.appNow()
	first := dayOf(now)
	if !now.Before(dayAt(first, repeatHour)) {
		first = first.AddDate(0, 0, 1)
	}
	kept := []uuid.UUID{}
	err := s.tx(r, func(tx pgx.Tx) error {
		cond, arg, err := pricedCond(ctx, tx, tenant, in.Plan, in.Agreement)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `UPDATE app_agreements g SET say_kept = g.say_kept OR g.price_told_at IS NOT NULL, price_kobo = NULL, price_from = NULL, price_why = NULL, price_ok = NULL, price_told_at = NULL, look_at = now()
			WHERE g.tenant_id = $1 AND `+cond+` AND g.state = 'active' AND g.price_kobo > g.amount_kobo AND g.price_from >= $3 RETURNING g.id`, tenant, arg, first)
		if err != nil {
			return err
		}
		if kept, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
			return err
		}
		if len(kept) == 0 {
			return customerSendErr{http.StatusConflict, "No higher price is waiting to start, so there is nothing to take back."}
		}
		// A payment that waited for a yes does not any more.
		if _, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET next_at = now() WHERE agreement_id = ANY ($1) AND state = 'planned' AND closed_at IS NULL`, kept); err != nil {
			return err
		}
		return auditTx(r, tx, "app.agreement_price_kept", cmp.Or(in.Agreement, "app"), map[string]any{"plan": in.Plan, "people": len(kept)})
	})
	if err != nil {
		s.bizFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"kept": len(kept)})
}

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// What the desk made (docs/ecommerce.md, docs/spec/ecommerce.md §10 and
// §11): the Profit page, a sales person's own figures, the commission
// rules, and the sources with what was spent on them.

func (s *Server) deskProfitRoutes(r chi.Router) {
	work, manage := s.need(PermDesk), s.need(PermDeskManage)
	r.With(manage).Get("/desk/profit", s.getDeskProfit)
	r.With(work).Get("/desk/profit/mine", s.getDeskProfitMine)
	r.With(manage, s.need(PermInvoiceRead)).Get("/desk/commission", s.getDeskCommission)
	r.With(manage, s.need(PermInvoiceRead), s.tenantWide).Put("/desk/commission", s.putDeskCommission)
	r.With(manage).Get("/desk/sources", s.listDeskSources)
	r.With(manage, s.tenantWide).Post("/desk/sources", s.setDeskSource)
	// Removing a source drops what was spent on it: money, as entering it is.
	r.With(manage, s.need(PermInvoiceRead), s.tenantWide).Delete("/desk/sources/{word}", s.removeDeskSource)
	r.With(manage, s.need(PermInvoiceRead), s.tenantWide).Post("/desk/sources/{word}/spend", s.addDeskSpend)
	r.With(manage, s.need(PermInvoiceRead), s.tenantWide).Delete("/desk/sources/spend/{id}", s.removeDeskSpend)
	r.With(manage).Get("/desk/codes", s.listDeskCodes)
	r.With(manage, s.tenantWide).Post("/desk/codes", s.setDeskCode)
	r.With(manage, s.tenantWide).Delete("/desk/codes/{code}", s.removeDeskCode)
}

// deskNamesTx fills the names the desk does not keep: the people's, and
// the riders'.
func (s *Server) deskNamesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, p *desk.Profit) error {
	var ids []uuid.UUID
	for _, r := range p.People {
		if id, err := uuid.Parse(r.Key); err == nil {
			ids = append(ids, id)
		}
	}
	names := map[string]string{}
	if len(ids) > 0 {
		rows, err := tx.Query(ctx, `SELECT u.id::text, COALESCE(NULLIF(u.name, ''), u.email) FROM users u
			WHERE u.id = ANY ($2) AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = u.id)`, tenant, ids)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name string
			if err := rows.Scan(&id, &name); err != nil {
				return err
			}
			names[id] = name
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
	}
	for i, r := range p.People {
		p.People[i].Name = names[r.Key]
	}
	if len(p.Agents) > 0 && s.Riders != nil {
		list, err := s.Riders.ListTx(ctx, tx, tenant, riders.Filter{})
		if err != nil {
			return err
		}
		// One retired since keeps the row of what they delivered.
		gone, err := s.Riders.ListTx(ctx, tx, tenant, riders.Filter{Retired: true})
		if err != nil {
			return err
		}
		for _, x := range append(list, gone...) {
			names[x.ID.String()] = x.Name
		}
		for i, r := range p.Agents {
			p.Agents[i].Name = names[r.Key]
		}
	}
	return nil
}

// profitPeriod is the Profit page's period: the last 7, 30 or 90 days of
// the business's calendar, today among them, from the first day's
// midnight to now. Whole days, so the orders counted and the days'
// spending entered for them are the same days.
func (s *Server) profitPeriod(r *http.Request) (from, to time.Time, err error) {
	if _, to, err = s.agentPeriod(r); err != nil {
		return from, to, err
	}
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		days, _ = strconv.Atoi(v)
	}
	y, m, d := to.In(lagosTZ).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, lagosTZ).AddDate(0, 0, -(days - 1)), to, nil
}

// withoutCosts leaves a row its counts, rates and what the buyers paid:
// cost and profit, and what adverts brought for what they cost, are for
// those who may see the business's money.
func withoutCosts(f *desk.Figures) {
	f.GoodsKobo, f.DeliveryKobo, f.AdvertsKobo, f.CommissionKobo, f.MadeKobo = 0, 0, 0, 0, 0
	f.Ads = nil
}

// getDeskProfit is GET /v1/desk/profit?days=: what the desk made in the
// last 7, 30 or 90 days, in total and by product, sales person, state,
// agent and source, with the rates and why orders were cancelled and
// deliveries failed. Without invoice.read the costs, what was made and the
// advert figures are left out (costs false).
func (s *Server) getDeskProfit(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	from, to, err := s.profitPeriod(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var out desk.Profit
	var funnel desk.Funnel
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = desk.ProfitTx(r.Context(), tx, p.TenantID, from, to, lagosTZ); err != nil {
			return err
		}
		if err := s.deskNamesTx(r.Context(), tx, p.TenantID, &out); err != nil {
			return err
		}
		// From a visit to delivered (§10.5): counts only, no money.
		forms, err := deskFormIDsTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		funnel, err = desk.FunnelTx(r.Context(), tx, p.TenantID, from, to, lagosTZ, forms)
		return err
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	costs := p.Can(PermInvoiceRead)
	if !costs {
		withoutCosts(&out.Total)
		for _, rows := range [][]desk.Row{out.Products, out.People, out.States, out.Agents, out.Sources, out.Codes} {
			for i := range rows {
				withoutCosts(&rows[i].Figures)
			}
		}
		out.NoCost = 0
	}
	writeJSON(w, http.StatusOK, map[string]any{"profit": out, "costs": costs, "funnel": funnel})
}

// deskFormIDsTx are the ids of the order forms on the desk now, the shop's
// own form among them by its action's id.
func deskFormIDsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
	forms, err := deskFormsTx(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	var out []uuid.UUID
	for _, f := range forms {
		if !f.OnDesk {
			continue
		}
		if f.ActionID != nil {
			out = append(out, *f.ActionID)
			continue
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `SELECT a.id FROM storefront_actions a JOIN storefronts s ON s.id = a.storefront_id
			WHERE s.tenant_id = $1 AND a.tenant_id = $1 AND a.kind = 'order' AND a.builtin LIMIT 1`, tenant).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// getDeskProfitMine is GET /v1/desk/profit/mine?days=: a sales person's
// own orders, confirmed and delivered, and the commission they earned.
func (s *Server) getDeskProfitMine(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	from, to, err := s.profitPeriod(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	mine := map[string]any{"orders": 0, "confirmed": 0, "delivered": 0, "commission_kobo": int64(0)}
	if err := s.tx(r, func(tx pgx.Tx) error {
		out, err := desk.ProfitTx(r.Context(), tx, p.TenantID, from, to, lagosTZ)
		if err != nil {
			return err
		}
		for _, row := range out.People {
			if row.Key == p.UserID.String() {
				mine = map[string]any{"orders": row.Orders, "confirmed": row.Confirmed, "delivered": row.Delivered, "commission_kobo": row.CommissionKobo}
			}
		}
		return nil
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"from": from, "to": to, "mine": mine})
}

// getDeskCommission is GET /v1/desk/commission: the rules, and the people
// a rule can be for. What sales people earn is the business's money: it
// needs invoice.read, as setting it does.
func (s *Server) getDeskCommission(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	rules, people := []desk.Rule{}, []desk.Person{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if rules, err = desk.CommissionTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		people, err = desk.PeopleTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if rules == nil {
		rules = []desk.Rule{}
	}
	if people == nil {
		people = []desk.Person{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": rules, "people": people})
}

// putDeskCommission is PUT /v1/desk/commission {"rules": [...]}: the
// rules, replaced. A rule is for one person, or (user_id null) everyone
// else; an amount in kobo or hundredths of a percent of what the buyer
// paid, for each order delivered and paid.
func (s *Server) putDeskCommission(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Rules []desk.Rule `json:"rules"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		for _, rule := range in.Rules {
			if rule.User == nil {
				continue
			}
			var member bool
			if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2)`, p.TenantID, *rule.User).Scan(&member); err != nil {
				return err
			}
			if !member {
				return fmt.Errorf("%w: no such person", desk.ErrInvalid)
			}
		}
		if err := desk.SetCommissionTx(r.Context(), tx, p.TenantID, in.Rules, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.commission_set", "", map[string]any{"rules": len(in.Rules)})
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	if in.Rules == nil {
		in.Rules = []desk.Rule{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": in.Rules})
}

// deskLink is an order form's public address, for a source's link.
type deskLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// deskLinksTx are the addresses a source's word can be put on: the
// published page, and each of its fronts that is on.
func (s *Server) deskLinksTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]deskLink, error) {
	links := []deskLink{}
	sf, err := storefront.Get(ctx, tx, tenant)
	if errors.Is(err, storefront.ErrNotFound) {
		return links, nil
	}
	if err != nil {
		return nil, err
	}
	base := strings.TrimRight(sf.URL(s.previewDomain()), "/")
	if base == "" || sf.PublishedVersion == 0 {
		return links, nil
	}
	fronts, err := storefront.Fronts(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	for _, f := range fronts {
		if !f.Enabled {
			continue
		}
		if f.Slug == "" {
			links = append(links, deskLink{Label: "Your home page", URL: base})
			continue
		}
		links = append(links, deskLink{Label: f.Name, URL: base + "/" + f.Slug})
	}
	if len(links) == 0 {
		links = append(links, deskLink{Label: "Your home page", URL: base})
	}
	return links, nil
}

// listDeskSources is GET /v1/desk/sources: the sources, what was entered
// as spent on them in the last 90 days, and the addresses a source's word
// goes on (add ?src=<word>).
func (s *Server) listDeskSources(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var sources []desk.Source
	var spend []desk.Spend
	var links []deskLink
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if sources, spend, err = desk.SourcesTx(r.Context(), tx, p.TenantID, s.deskNow().AddDate(0, 0, -90)); err != nil {
			return err
		}
		links, err = s.deskLinksTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if sources == nil {
		sources = []desk.Source{}
	}
	if spend == nil || !p.Can(PermInvoiceRead) {
		spend = []desk.Spend{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sources": sources, "spend": spend, "links": links})
}

// setDeskSource is POST /v1/desk/sources {"name", "word"?, "marketer"?}:
// a source named, made when its word is new. The word is made from the
// name when none is given.
func (s *Server) setDeskSource(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Word     string `json:"word"`
		Name     string `json:"name"`
		Marketer bool   `json:"marketer"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out desk.Source
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = desk.SetSourceTx(r.Context(), tx, p.TenantID, strings.TrimSpace(in.Word), in.Name, in.Marketer, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.source_set", out.Word, map[string]any{"marketer": out.Marketer})
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"source": out})
}

// removeDeskSource is DELETE /v1/desk/sources/{word}: the source's name
// and its spending forgotten. Orders keep the word they came with.
func (s *Server) removeDeskSource(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	word := chi.URLParam(r, "word")
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := desk.RemoveSourceTx(r.Context(), tx, p.TenantID, word); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.source_removed", word, nil)
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// addDeskSpend is POST /v1/desk/sources/{word}/spend {"day",
// "whole_month"?, "amount_kobo"}: what was spent on a source on a day, or
// over the month the day is in. Said again for the same day, it replaces.
func (s *Server) addDeskSpend(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Day        string `json:"day"`
		WholeMonth bool   `json:"whole_month"`
		AmountKobo int64  `json:"amount_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	day, err := time.Parse("2006-01-02", in.Day)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: day is a date, as 2026-12-08", errBadRequest))
		return
	}
	var out desk.Spend
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = desk.SpendTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "word"), day, in.WholeMonth, in.AmountKobo, p.Actor(), s.deskNow()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.spend_entered", out.Word, map[string]any{"day": out.Day, "whole_month": out.WholeMonth, "amount_kobo": out.AmountKobo})
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"spend": out})
}

// removeDeskSpend is DELETE /v1/desk/sources/spend/{id}.
func (s *Server) removeDeskSpend(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := desk.RemoveSpendTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.spend_removed", id.String(), nil)
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// listDeskCodes is GET /v1/desk/codes: the business's discount codes with
// how many orders used each.
func (s *Server) listDeskCodes(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var codes []desk.Code
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		codes, err = desk.CodesTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if codes == nil {
		codes = []desk.Code{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"codes": codes})
}

// setDeskCode is POST /v1/desk/codes: a code made, or the one of that
// word changed (refused with "new": true, so adding a code never changes
// one). An order form asks for a code once it is set to take
// them (the form's options).
func (s *Server) setDeskCode(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		desk.Code
		New bool `json:"new"`
	}
	in.Active = true
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out desk.Code
	if err := s.tx(r, func(tx pgx.Tx) error {
		if in.New {
			if has, err := desk.HasCodeTx(r.Context(), tx, p.TenantID, in.Code.Code); err != nil {
				return err
			} else if has {
				return fmt.Errorf("%w: you have the code %s already. To change it, press Change on it in the list", errConflict, storefront.CleanCode(in.Code.Code))
			}
		}
		var err error
		if out, err = desk.SetCodeTx(r.Context(), tx, p.TenantID, in.Code, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.code_set", out.Code, map[string]any{"kind": out.Kind, "value": out.Value, "active": out.Active})
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": out})
}

// removeDeskCode is DELETE /v1/desk/codes/{code}.
func (s *Server) removeDeskCode(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	code := chi.URLParam(r, "code")
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := desk.RemoveCodeTx(r.Context(), tx, p.TenantID, code); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.code_removed", code, nil)
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

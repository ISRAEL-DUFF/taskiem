package api

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/costs"
	"github.com/israel-duff/taskiem/engine/ops"
)

// What Taskiem pays for AI, voice notes, texts and WhatsApp, by month, at
// the prices staff give (docs/operator-console.md#costs).

const (
	opsCostMonths     = 12 // shown, this one included
	opsCostBusinesses = 20
	opsPriceMax       = 1_000_000_000
	opsPriceDecimals  = 1e6
)

// opsCost is what some of it came to. Whole is false when a price is
// missing for part of it: Naira is then without that part.
type opsCost struct {
	Done   int64   `json:"done"`
	Failed int64   `json:"failed"`
	Units  int64   `json:"units"`  // tokens of every kind, seconds, parts of texts, or templates
	Output int64   `json:"output"` // of them, tokens an AI model wrote
	Naira  float64 `json:"naira"`
	Whole  bool    `json:"whole"`
}

func (c *opsCost) add(u costs.Used, naira float64, whole bool) {
	c.Done += u.Done
	c.Failed += u.Failed
	c.Units += u.Tokens()
	c.Output += u.Output
	c.Naira += naira
	c.Whole = c.Whole && whole
}

type opsCostThing struct {
	Kind    string `json:"kind"`
	Item    string `json:"item"`
	Country string `json:"country"`
	opsCost
}

type opsCostCode struct {
	Way     string `json:"way"`
	Country string `json:"country"`
	opsCost
}

type opsCostMonth struct {
	Month string             `json:"month"`
	Kinds map[string]float64 `json:"kinds"`
	Naira float64            `json:"naira"`
	Whole bool               `json:"whole"`
}

type opsCostUse struct {
	Kind string `json:"kind"`
	opsCost
}

type opsCostBusiness struct {
	Tenant uuid.UUID `json:"tenant_id"`
	Name   string    `json:"name"`
	opsCost
}

type opsPrice struct {
	Kind     string             `json:"kind"`
	Item     string             `json:"item"`
	Country  string             `json:"country"`
	From     string             `json:"from"`
	Currency string             `json:"currency"`
	Prices   map[string]float64 `json:"prices"`
	By       string             `json:"by"`
	At       time.Time          `json:"at"`
}

func (s *Server) opsCostRoutes(r chi.Router) {
	r.Get("/costs", s.opsCosts)
	r.Post("/costs/prices", s.opsPriceSet)
}

// opsCostToday is today in Lagos, as the database's dates are read.
func opsCostToday() time.Time { return dayInLagos(time.Now()) }

func costMonth(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// opsCostsTx is what was used since a day, and every price.
func opsCostsTx(ctx context.Context, tx pgx.Tx, from time.Time) ([]costs.Row, costs.Prices, error) {
	rows, err := opsRows[costs.Row](ctx, tx, `SELECT * FROM taskiem_ops_usage($1)`, from)
	if err != nil {
		return nil, nil, err
	}
	prices, err := opsRows[costs.Price](ctx, tx, `SELECT * FROM taskiem_ops_prices()`)
	return rows, prices, err
}

// opsCosts is GET /v1/ops/costs?month=2026-12.
func (s *Server) opsCosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	this := costMonth(opsCostToday())
	first := this.AddDate(0, 1-opsCostMonths, 0)
	month := this
	if q := r.URL.Query().Get("month"); q != "" {
		m, err := time.Parse("2006-01", q)
		if err != nil || m.Before(first) || m.After(this) {
			writeErr(w, http.StatusBadRequest, "month is one of the last 12, such as "+this.Format("2006-01"))
			return
		}
		month = m
	}
	next := month.AddDate(0, 1, 0)

	months := make([]opsCostMonth, opsCostMonths)
	for i := range months {
		months[i] = opsCostMonth{Month: this.AddDate(0, -i, 0).Format("2006-01"), Kinds: map[string]float64{}, Whole: true}
	}
	things, codes := map[[3]string]*opsCostThing{}, map[[2]string]*opsCostCode{}
	total, ai, own := opsCost{Whole: true}, opsCost{Whole: true}, opsCost{Whole: true}
	uses, businesses := map[string]*opsCostUse{}, map[uuid.UUID]*opsCostBusiness{}
	people := opsCost{Whole: true}
	var prices costs.Prices
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, ps, err := opsCostsTx(ctx, tx, first)
		if err != nil {
			return err
		}
		prices = ps
		for _, x := range rows {
			naira, whole := prices.Cost(x.Kind, x.Item, x.Country, x.Day, x.Used)
			m := costMonth(x.Day)
			if i := (this.Year()-m.Year())*12 + int(this.Month()) - int(m.Month()); i >= 0 && i < len(months) {
				months[i].Kinds[x.Kind] += naira
				months[i].Naira += naira
				months[i].Whole = months[i].Whole && whole
			}
			if !m.Equal(month) {
				continue
			}
			if x.Use == "code" {
				c := codes[[2]string{x.Kind, x.Country}]
				if c == nil {
					c = &opsCostCode{Way: x.Kind, Country: x.Country, opsCost: opsCost{Whole: true}}
					codes[[2]string{x.Kind, x.Country}] = c
				}
				c.add(x.Used, naira, whole)
			}
			if x.Kind == costs.Telegram {
				continue // free: only a way that codes go
			}
			total.Naira += naira
			total.Whole = total.Whole && whole
			t := things[[3]string{x.Kind, x.Item, x.Country}]
			if t == nil {
				t = &opsCostThing{Kind: x.Kind, Item: x.Item, Country: x.Country, opsCost: opsCost{Whole: true}}
				things[[3]string{x.Kind, x.Item, x.Country}] = t
			}
			t.add(x.Used, naira, whole)
			if x.Kind == costs.AI {
				ai.add(x.Used, naira, whole)
			}
		}
		// Whose the AI was. Between two changes of price a day costs as any
		// other, so each stretch is added up in the database.
		from, attributed := month, opsCost{Whole: true}
		for _, to := range append(prices.Changes(month, next), next) {
			list, err := opsRows[opsAIUse](ctx, tx, `SELECT * FROM taskiem_ops_ai_use($1, $2)`, from, to)
			if err != nil {
				return err
			}
			for _, x := range list {
				u := costs.Used{Done: x.Calls, Units: x.Input, Output: x.Output, CacheWrite: x.CacheWrite, CacheRead: x.CacheRead}
				naira, whole := prices.Cost(costs.AI, x.Item, "", from, u)
				attributed.add(u, naira, whole)
				if uses[x.Kind] == nil {
					uses[x.Kind] = &opsCostUse{Kind: x.Kind, opsCost: opsCost{Whole: true}}
				}
				uses[x.Kind].add(u, naira, whole)
				if x.Business == nil {
					people.add(u, naira, whole)
					continue
				}
				if businesses[x.Tenant] == nil {
					businesses[x.Tenant] = &opsCostBusiness{Tenant: x.Tenant, Name: *x.Business, opsCost: opsCost{Whole: true}}
				}
				businesses[x.Tenant].add(u, naira, whole)
			}
			from = to
		}
		own.Units, own.Output = max(ai.Units-attributed.Units, 0), max(ai.Output-attributed.Output, 0)
		own.Naira, own.Whole = max(ai.Naira-attributed.Naira, 0), ai.Whole
		return nil
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	top := byCost(businesses, func(b *opsCostBusiness) opsCost { return b.opsCost })
	count := len(top)
	writeJSON(w, http.StatusOK, map[string]any{
		"month": month.Format("2006-01"), "months": months, "today": opsCostToday().Format(time.DateOnly),
		"naira": total.Naira, "whole": total.Whole,
		"things": byCost(things, func(t *opsCostThing) opsCost { return t.opsCost }),
		"codes":  byCost(codes, func(c *opsCostCode) opsCost { return c.opsCost }),
		"uses":   byCost(uses, func(u *opsCostUse) opsCost { return u.opsCost }),
		// Whose AI it was: the businesses that used most, people's own spaces
		// together, and what was for nobody in particular.
		"businesses": top[:min(count, opsCostBusinesses)], "business_count": count, "people": people, "own": own,
		"prices": opsPrices(prices),
	})
}

type opsAIUse struct {
	Tenant                               uuid.UUID
	Business                             *string
	Kind, Item                           string
	Calls                                int64
	Input, Output, CacheWrite, CacheRead int64
}

// byCost lists what cost most first; at the same cost, what was used most.
func byCost[K comparable, T any](m map[K]*T, of func(*T) opsCost) []*T {
	out := slices.AppendSeq([]*T{}, maps.Values(m))
	slices.SortStableFunc(out, func(a, b *T) int {
		x, y := of(a), of(b)
		switch {
		case x.Naira != y.Naira:
			return cmpDesc(x.Naira, y.Naira)
		case x.Units != y.Units:
			return cmpDesc(x.Units, y.Units)
		}
		ka, _ := json.Marshal(a)
		kb, _ := json.Marshal(b)
		return strings.Compare(string(ka), string(kb))
	})
	return out
}

func cmpDesc[N int64 | float64](a, b N) int {
	if a > b {
		return -1
	}
	return 1
}

// opsPrices puts the parts of a price given together together.
func opsPrices(ps costs.Prices) []opsPrice {
	out := []opsPrice{}
	for _, p := range ps { // in order of kind, item, country and day
		from := p.From.Format(time.DateOnly)
		if n := len(out); n == 0 || out[n-1].Kind != p.Kind || out[n-1].Item != p.Item || out[n-1].Country != p.Country || out[n-1].From != from {
			out = append(out, opsPrice{Kind: p.Kind, Item: p.Item, Country: p.Country, From: from, Currency: p.Currency, Prices: map[string]float64{}, By: p.By, At: p.At})
		}
		out[len(out)-1].Prices[p.Part] = p.Price
	}
	return out
}

var opsCountryRE = regexp.MustCompile(`^[0-9]{0,3}$`)

// opsPriceSet is POST /v1/ops/costs/prices {kind, item, country, from,
// currency, prices, reason}: what something costs from a day on, in place of
// what was said for that day. No prices takes that day's away.
func (s *Server) opsPriceSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind     string             `json:"kind"`
		Item     string             `json:"item"`
		Country  string             `json:"country"`
		From     string             `json:"from"`
		Currency string             `json:"currency"`
		Prices   map[string]float64 `json:"prices"`
		Reason   string             `json:"reason"`
		StepUp   *opsStepUp         `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	bad := func(msg string) { writeErr(w, http.StatusUnprocessableEntity, msg) }
	from, err := time.Parse(time.DateOnly, req.From)
	today := opsCostToday()
	parts := costs.OtherPart
	switch req.Kind {
	case "rate":
		if req.Item != "USD" || req.Country != "" {
			bad("the rate is naira for one US dollar")
			return
		}
		req.Currency = "NGN"
	case costs.AI:
		parts = costs.AIParts
		if req.Country != "" {
			bad("an AI model costs the same in every country")
			return
		}
	case costs.Speech:
		if req.Country != "" {
			bad("voice notes cost the same in every country")
			return
		}
	case costs.SMS, costs.WhatsApp:
	default:
		bad("nothing of that kind has a price")
		return
	}
	switch {
	case err != nil || from.Before(today.AddDate(-5, 0, 0)) || from.After(today.AddDate(1, 0, 0)):
		bad("say the day the price begins, at most a year from now")
		return
	case req.Currency != "NGN" && req.Currency != "USD":
		bad("the price is in naira or in US dollars")
		return
	case !opsCountryRE.MatchString(req.Country):
		bad("a country is its calling code, such as 234")
		return
	}
	if len(req.Prices) > 0 {
		for _, p := range parts {
			v, ok := req.Prices[p]
			if !ok || len(req.Prices) != len(parts) {
				bad("give every part of the price; one that costs nothing is 0")
				return
			}
			if v < 0 || v > opsPriceMax || req.Kind == "rate" && v == 0 {
				bad("a price is a number from 0 up")
				return
			}
			if v > 0 && v < 1/opsPriceDecimals {
				bad("a price has at most 6 decimal places")
				return
			}
		}
	}
	reason, ok := opsReason(w, req.Reason)
	target := strings.Join([]string{req.Kind, req.Item, req.Country, req.From}, "/")
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.price.set", target) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, prices, err := opsCostsTx(ctx, tx, costMonth(today).AddDate(0, 1-opsCostMonths, 0))
		if err != nil {
			return err
		}
		known := req.Kind == "rate" ||
			slices.ContainsFunc(rows, func(x costs.Row) bool { return x.Kind == req.Kind && x.Item == req.Item }) ||
			slices.ContainsFunc(prices, func(p costs.Price) bool { return p.Kind == req.Kind && p.Item == req.Item })
		if !known {
			return refuse("nothing of that name was used in the last 12 months")
		}
		var before *opsPrice
		for _, p := range opsPrices(prices) {
			if p.Kind == req.Kind && p.Item == req.Item && p.Country == req.Country && p.From == req.From {
				before = &p
			}
		}
		if len(req.Prices) == 0 {
			req.Prices = map[string]float64{}
			if before == nil {
				return refuse("there is no price from that day")
			}
		}
		raw, _ := json.Marshal(req.Prices)
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_price_set($1, $2, $3, $4, $5, $6, $7)`, req.Kind, req.Item, req.Country, from, req.Currency, raw, o.Actor()); err != nil {
			return err
		}
		detail := map[string]any{"reason": reason, "currency": req.Currency, "prices": req.Prices}
		if before != nil {
			detail["before"] = map[string]any{"currency": before.Currency, "prices": before.Prices}
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.price.set", target, detail)
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// opsPricesMissing is how many things used this month have no price.
func (s *Server) opsPricesMissing(ctx context.Context) (int, error) {
	n := map[[3]string]bool{}
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, prices, err := opsCostsTx(ctx, tx, costMonth(opsCostToday()))
		for _, x := range rows {
			if _, whole := prices.Cost(x.Kind, x.Item, x.Country, x.Day, x.Used); !whole {
				n[[3]string{x.Kind, x.Item, x.Country}] = true
			}
		}
		return err
	})
	return len(n), err
}

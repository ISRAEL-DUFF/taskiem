package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/pii"
)

// Money in, told (docs/spec/personal-money.md §2, phase 1): a person has
// no digest or Today card, so money that lands in their wallet is pushed
// to their devices on You: "₦20,000 came in from Chidi Okeke". Once per
// deposit (money_in_told), whichever way the money log heard it (the
// webhook, or the look-back when one was lost), and only deposits of the
// last three days.

// moneyInEvery is how often the money spaces are looked at.
const moneyInEvery = 15 * time.Second

// runMoneyInPushes tells people of money in, until ctx ends.
func (s *Server) runMoneyInPushes(ctx context.Context) {
	tick := time.NewTicker(moneyInEvery)
	defer tick.Stop()
	for {
		if _, err := s.TellMoneyIn(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("you: telling money in", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// TellMoneyIn pushes each person whose wallet received money they were not
// told of yet, once a deposit, and answers how many deposits were told.
func (s *Server) TellMoneyIn(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id FROM taskiem_money_in_due(200)`)
	if err != nil {
		return 0, err
	}
	type due struct{ tenant, person uuid.UUID }
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var d due
		return d, row.Scan(&d.tenant, &d.person)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range list {
		k, err := s.tellMoneyInOf(ctx, d.tenant, d.person)
		n += k
		errs = append(errs, err)
	}
	return n, errors.Join(errs...)
}

// moneyInPush is one deposit's push.
type moneyInPush struct {
	amount int64
	payer  string
	// tag names the deposit on a device (each its own notification).
	tag string
}

// moneyInWords is a deposit's push: "₦20,000 came in from Chidi Okeke".
func moneyInWords(m moneyInPush) string {
	if m.payer != "" {
		return invoicing.Naira(m.amount) + " came in from " + m.payer
	}
	return invoicing.Naira(m.amount) + " came in to your wallet"
}

// tellMoneyInOf marks the money space's untold deposits told and pushes
// each to the person; a push that cannot be queued is not tried again.
func (s *Server) tellMoneyInOf(ctx context.Context, tenant, person uuid.UUID) (int, error) {
	var told []moneyInPush
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT e.channel || ':' || COALESCE(e.credit_id, e.reference), COALESCE(e.amount_kobo, 0), e.payer FROM money_entries e
			WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.status = 'settled' AND e.kind IN ('payment', 'account_credit')
			  AND e.recorded_at > now() - interval '3 days'
			  AND NOT EXISTS (SELECT 1 FROM money_in_told x WHERE x.tenant_id = e.tenant_id AND x.key = e.channel || ':' || COALESCE(e.credit_id, e.reference))
			ORDER BY e.recorded_at LIMIT 50`, tenant)
		if err != nil {
			return err
		}
		type entry struct {
			key    string
			amount int64
			payer  map[string]any
		}
		list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entry, error) {
			var e entry
			return e, row.Scan(&e.key, &e.amount, &e.payer)
		})
		if err != nil {
			return err
		}
		for _, e := range list {
			tag, err := tx.Exec(ctx, `INSERT INTO money_in_told (tenant_id, key) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tenant, e.key)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue // the same deposit twice in the log: told once
			}
			sum := sha256.Sum256([]byte(e.key))
			m := moneyInPush{amount: e.amount, tag: "money-in:" + hex.EncodeToString(sum[:8])}
			if e.payer != nil && s.Store.PII != nil {
				v, err := s.Store.PII.OpenTx(ctx, tx, tenant, e.payer)
				if err != nil && !errors.Is(err, pii.ErrErased) {
					return err
				}
				if o, ok := v.(map[string]any); ok {
					m.payer, _ = o["name"].(string)
				}
			}
			told = append(told, m)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, m := range told {
		if _, err := s.PersonPusher().PushPerson(ctx, person, chatlinks.PersonPush{Title: "Money in", Body: moneyInWords(m), Link: "/you/wallet", Tag: m.tag}); err != nil {
			s.Logger.Warn("you: pushing money in", "err", err)
		}
	}
	return len(told), nil
}

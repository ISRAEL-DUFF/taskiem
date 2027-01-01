package alerts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/notices"
)

// Kinds of the alerts owners get, with no rule set up, about a key that
// stops (KeysStopping).
const (
	APIKeyEnding    = "api_key_ending"
	APIKeyOwnerLeft = "api_key_owner_left"
)

// APIKeyWarning is how long before an API key ends its business is told.
const APIKeyWarning = 7 * 24 * time.Hour

// KeysStopping tells the owners, once each and with nothing set up, of an
// API key about to end, one that stopped because whoever made it left, and
// their own encryption key that Taskiem cannot use. A business with a
// key_health rule hears of the last from its rule.
func (a *Alerter) KeysStopping(ctx context.Context) error {
	rows, err := a.Pool.Query(ctx, `SELECT tenant_id, what, id, at, dedup FROM taskiem_keys_stopping($1, 200)`, a.now().Add(APIKeyWarning))
	if err != nil {
		return err
	}
	type stopping struct {
		Tenant uuid.UUID
		What   string
		ID     uuid.UUID
		At     time.Time
		Dedup  string
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[stopping])
	if err != nil {
		return err
	}
	var errs []error
	for _, k := range list {
		if err := db.InTenantTx(ctx, a.Pool, []uuid.UUID{k.Tenant}, func(tx pgx.Tx) error {
			q := `SELECT name FROM api_keys WHERE id = $1`
			if k.What == KeyHealth {
				q = `SELECT description FROM tenant_byok_keys WHERE id = $1`
			}
			var name string
			if err := tx.QueryRow(ctx, q, k.ID).Scan(&name); errors.Is(err, pgx.ErrNoRows) {
				return nil // Gone since it was found.
			} else if err != nil {
				return err
			}
			al := Alert{Kind: k.What, Dedup: k.Dedup, Group: k.ID.String(), Link: "/members"}
			const again = "Whatever uses it, such as your website or your accounts, stops with it. Make a new key under Members & keys, put it where this one is, then revoke this one."
			switch k.What {
			case APIKeyEnding:
				al.Title = fmt.Sprintf("Your API key “%s” ends on %s", name, k.At.In(lagos).Format("2 January 2006"))
				al.Body = again
			case APIKeyOwnerLeft:
				al.Title = fmt.Sprintf("Your API key “%s” has stopped working", name)
				al.Body = "Whoever made it is no longer in your business, and a key stops with its maker. " + again
			case KeyHealth:
				al.Title, al.Level, al.Link = "Your encryption key is unavailable", notices.Problem, "/settings/keys"
				al.Body = fmt.Sprintf("Taskiem cannot use %s since %s. Work that needs it is paused, not lost, and goes on by itself when the key works again. See Encryption keys, under Settings.", name, lagosTime(k.At))
			default:
				return nil
			}
			_, err := TellOwners(ctx, tx, k.Tenant, al)
			return err
		}); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: %w", k.Tenant, err))
		}
	}
	return errors.Join(errs...)
}

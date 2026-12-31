package storefront

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The page's trust states (storefronts spec 7.4; docs/moderation.md):
// in_review waits for a person before its first publish goes live;
// suspended is taken down by an operator, or by reports, until restored.

// ErrSuspended refuses changing a suspended page's state.
var ErrSuspended = errors.New("storefront: the page is suspended; reply to Taskiem's message to appeal")

// ErrNotInReview refuses deciding a page that is not waiting.
var ErrNotInReview = errors.New("storefront: the page is not waiting for review")

// Approve puts a page waiting for review live.
func Approve(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Storefront, error) {
	s, err := scan(tx.QueryRow(ctx, `UPDATE storefronts SET status = 'published', review_note = NULL, updated_at = now()
		WHERE tenant_id = $1 AND status = 'in_review' RETURNING `+cols, tenant))
	if errors.Is(err, ErrNotFound) {
		return Storefront{}, ErrNotInReview
	}
	return s, err
}

// Reject turns a page waiting for review back into a draft, saying why.
func Reject(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, note string) (Storefront, error) {
	s, err := scan(tx.QueryRow(ctx, `UPDATE storefronts SET status = 'draft', review_note = $2, updated_at = now()
		WHERE tenant_id = $1 AND status = 'in_review' RETURNING `+cols, tenant, strings.TrimSpace(note)))
	if errors.Is(err, ErrNotFound) {
		return Storefront{}, ErrNotInReview
	}
	return s, err
}

// ApproveTurnedDown puts a page turned down at its first check live after
// all, as an accepted appeal asks; false when it is not turned down (it
// was sent again, or is live).
func ApproveTurnedDown(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE storefronts SET status = 'published', review_note = NULL, updated_at = now()
		WHERE tenant_id = $1 AND status = 'draft' AND review_note IS NOT NULL AND published_version > 0`, tenant)
	return tag.RowsAffected() > 0, err
}

// Suspend takes a live page down: it says it is unavailable and its forms
// take nothing. ok is false when it was not live (or already suspended).
func Suspend(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reason, by string) (Storefront, bool, error) {
	s, err := scan(tx.QueryRow(ctx, `UPDATE storefronts SET status_before_suspension = status, status = 'suspended', suspended_reason = $2,
		suspended_at = now(), suspended_by = $3, updated_at = now()
		WHERE tenant_id = $1 AND status IN ('published', 'closed') RETURNING `+cols, tenant, strings.TrimSpace(reason), by))
	if errors.Is(err, ErrNotFound) {
		return Storefront{}, false, nil
	}
	return s, err == nil, err
}

// Restore lifts a suspension: the page is as it was (published or closed).
func Restore(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Storefront, error) {
	s, err := scan(tx.QueryRow(ctx, `UPDATE storefronts SET status = status_before_suspension, status_before_suspension = NULL, suspended_reason = NULL,
		suspended_at = NULL, suspended_by = NULL, updated_at = now()
		WHERE tenant_id = $1 AND status = 'suspended' RETURNING `+cols, tenant))
	if errors.Is(err, ErrNotFound) {
		return Storefront{}, ErrNotPublished
	}
	return s, err
}

// PausedUnpaid is why orders are paused when the business's Taskiem plan
// has been unpaid too long (runtime.OrdersAfterUnpaid). Unlike the plan's
// monthly limits, it closes every form of the page. The web reads it.
const PausedUnpaid = "unpaid"

// SetOrdersPaused records why orders and bookings are paused ("" lifts
// it). It reports whether that changed anything.
func SetOrdersPaused(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, why string) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE storefronts SET orders_paused = NULLIF($2, '') WHERE tenant_id = $1 AND orders_paused IS DISTINCT FROM NULLIF($2, '')`,
		tenant, why)
	return tag.RowsAffected() > 0, err
}

// StopPayOnOrder ends payment when ordering on a business's page, for one
// that is no longer verified (docs/moderation.md#verification): a form
// paid when ordering is paid after the business accepts, an order's
// commitment fee is dropped, and ticket and class forms, which are only
// ever paid at once, are turned off. The published page changes with
// them: a copy of its snapshot as the next version, never the owner's
// draft. It reports whether anything changed.
func StopPayOnOrder(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, actor string) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE storefront_actions SET enabled = enabled AND kind NOT IN ('tickets', 'class'),
		payment = CASE WHEN payment = 'at_order' AND kind NOT IN ('tickets', 'class') THEN 'after_accept' ELSE payment END,
		options = options - 'commitment_kobo', updated_at = now()
		WHERE tenant_id = $1 AND (enabled AND kind IN ('tickets', 'class') OR payment = 'at_order' AND kind NOT IN ('tickets', 'class')
			OR COALESCE((options->>'commitment_kobo')::bigint, 0) > 0)`, tenant)
	if err != nil {
		return false, err
	}
	changed := tag.RowsAffected() > 0
	s, err := Get(ctx, tx, tenant)
	if errors.Is(err, ErrNotFound) {
		return changed, nil
	}
	if err != nil || s.PublishedVersion == 0 {
		return changed, err
	}
	m, err := PublishedModel(ctx, tx, tenant)
	if err != nil {
		return false, err
	}
	page := false
	stop := func(list []PublicAction) []PublicAction {
		var out []PublicAction
		for _, a := range list {
			if a.Kind == "tickets" || a.Kind == "class" {
				page = true
				continue
			}
			if a.Payment == "at_order" {
				a.Payment, page = "after_accept", true
			}
			if a.CommitmentKobo > 0 {
				a.CommitmentKobo, page = 0, true
			}
			out = append(out, a)
		}
		return out
	}
	m.Actions = stop(m.Actions)
	for i := range m.Fronts {
		m.Fronts[i].Actions = stop(m.Fronts[i].Actions)
	}
	if !page {
		return changed, nil
	}
	// Whatever its state: a page closed, suspended or waiting comes back
	// as it now is.
	if m.Version, err = addSnapshot(ctx, tx, tenant, s.ID, m, actor); err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE storefronts SET published_version = $2, updated_at = now() WHERE tenant_id = $1`, tenant, m.Version)
	return err == nil, err
}

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Unwanted contact (docs/operator-console.md#stop-unwanted-contact): a
// business that many customers block after its offers, or that many
// businesses refuse to connect with, is stopped by itself; staff stop one,
// or let it go on again (migration 02230).

const (
	stopOffers = "offers"
	stopLinks  = "links"

	// Where in the app the owners look at each.
	offersPath = "/chat"
	linksPath  = "/settings/links"

	// Offers stop by themselves when this many people blocked the business
	// within a week of one, in 30 days, and they are at least one in
	// offerBlocksShare of those who got any.
	offerBlocks      = 5
	offerBlocksShare = 20
)

var errOffersStopped = customerSendErr{http.StatusConflict, "Taskiem has stopped your offers for now. Messages about their orders and bookings still go. To talk about it, write to Taskiem's support."}

// linksStopped is what a business that may not ask others is told, when it
// tries and when it is stopped.
const linksStopped = "you can't ask new businesses to connect for now, because many said no. The businesses you are connected to stay. To talk about it, write to Taskiem's support"

// tellLinksStopped records that a business was stopped by itself
// (links.UnwantedTx), and tells its owners.
func (s *Server) tellLinksStopped(ctx context.Context, tenant uuid.UUID) {
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		var why string
		if err := tx.QueryRow(ctx, `SELECT reason FROM taskiem_ops_stops($1) WHERE what = 'links'`, tenant).Scan(&why); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, "system", "ops.contact.stop", tenant.String()+"/"+stopLinks, map[string]any{"tenant": tenant, "what": stopLinks, "reason": why})
	}); err != nil {
		s.Logger.Error("links: recording that a business was stopped", "tenant", tenant, "err", err)
	}
	s.logStopped(ctx, tenant, stopLinks)
	s.tellOwnersAt(ctx, tenant, "You can't ask new businesses to connect for now",
		"Many businesses said no to your requests to connect, so you can't ask new ones for now. The businesses you are connected to stay."+s.writeToSupport(), linksPath)
}

// logStopped puts a stop that came by itself in the business's own log, as
// one of staff's is.
func (s *Server) logStopped(ctx context.Context, tenant uuid.UUID, what string) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'system', 'contact.stop', $2, '{"reason": "too many said no"}')`, tenant, what)
		return err
	}); err != nil {
		s.Logger.Error("a business's stop in its own log", "tenant", tenant, "what", what, "err", err)
	}
}

// offersStoppedTx is whether the business in scope may not send offers.
func offersStoppedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (stopped bool, err error) {
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM business_stops WHERE tenant_id = $1 AND what = 'offers' AND lifted_at IS NULL)`, tenant).Scan(&stopped)
	return stopped, err
}

// opsChats is how a business's chats with customers in the app go, in
// counts: never who, or what was written.
type opsChats struct {
	Customers int `json:"customers"`
	OffersYes int `json:"offers_yes"`
	// In 30 days: offers sent, how many people got any, and how many of
	// them blocked the business within a week of one.
	Offers       int `json:"offers"`
	OfferedTo    int `json:"offered_to"`
	BlockedAfter int `json:"blocked_after"`
	// Everyone who blocks it now, and whom it blocks.
	Blocked   int `json:"blocked"`
	BlockedBy int `json:"blocked_by_it"`
}

// opsChatsTx counts, the business in scope; offers from since on.
func opsChatsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, since time.Time) (opsChats, error) {
	var c opsChats
	err := tx.QueryRow(ctx, `WITH sent AS (
			SELECT m.conversation_id, m.created_at FROM customer_messages m WHERE m.tenant_id = $1 AND m.offer AND m.created_at > $2),
		got AS (SELECT s.conversation_id, count(*) AS n,
			bool_or(c.person_blocked_at > s.created_at AND c.person_blocked_at < s.created_at + interval '7 days') AS blocked
			FROM sent s JOIN customer_conversations c ON c.tenant_id = $1 AND c.id = s.conversation_id GROUP BY 1)
		SELECT (SELECT count(*) FROM customer_conversations WHERE tenant_id = $1 AND line = 'app'),
			(SELECT count(*) FROM customer_offer_consents WHERE tenant_id = $1 AND answer),
			(SELECT COALESCE(sum(n), 0) FROM got), (SELECT count(*) FROM got), (SELECT count(*) FROM got WHERE blocked),
			(SELECT count(*) FROM customer_conversations WHERE tenant_id = $1 AND line = 'app' AND person_blocked_at IS NOT NULL),
			(SELECT count(*) FROM customer_conversations WHERE tenant_id = $1 AND line = 'app' AND blocked_at IS NOT NULL)`, tenant, since).
		Scan(&c.Customers, &c.OffersYes, &c.Offers, &c.OfferedTo, &c.BlockedAfter, &c.Blocked, &c.BlockedBy)
	return c, err
}

// offersUnwanted looks, after someone blocked a business, whether too many
// did so for its offers, and stops them. What staff let go on again starts
// its count then.
func (s *Server) offersUnwanted(ctx context.Context, tenant uuid.UUID) {
	s.background(ctx, "a business's unwanted offers", func(ctx context.Context) {
		var c opsChats
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			since := time.Now().AddDate(0, 0, -30)
			var lifted *time.Time
			err := tx.QueryRow(ctx, `SELECT lifted_at FROM business_stops WHERE tenant_id = $1 AND what = 'offers'`, tenant).Scan(&lifted)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if err == nil && lifted == nil {
				return nil // stopped already
			}
			if lifted != nil && lifted.After(since) {
				since = *lifted
			}
			c, err = opsChatsTx(ctx, tx, tenant, since)
			return err
		}); err != nil {
			s.Logger.Error("offers: counting who blocked a business", "tenant", tenant, "err", err)
			return
		}
		if c.BlockedAfter < offerBlocks || c.BlockedAfter*offerBlocksShare < c.OfferedTo {
			return
		}
		why := fmt.Sprintf("%d of the %d people who got its offers in 30 days blocked it within a week", c.BlockedAfter, c.OfferedTo)
		var did bool
		if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `SELECT taskiem_ops_stop($1, 'offers', $2, 'system')`, tenant, why).Scan(&did); err != nil || !did {
				return err
			}
			return ops.AuditTx(ctx, tx, "system", "ops.contact.stop", tenant.String()+"/"+stopOffers, map[string]any{"tenant": tenant, "what": stopOffers, "reason": why})
		}); err != nil {
			s.Logger.Error("offers: stopping a business's", "tenant", tenant, "err", err)
			return
		}
		if did {
			s.logStopped(ctx, tenant, stopOffers)
			s.tellOwnersAt(ctx, tenant, "Your offers to customers are stopped",
				"Many customers blocked your business after getting an offer, so you can send none for now. Messages about their orders and bookings still go."+s.writeToSupport(), offersPath)
		}
	})
}

type opsStop struct {
	TenantID  uuid.UUID `json:"tenant_id"`
	Business  string    `json:"business"`
	What      string    `json:"what"`
	StoppedAt time.Time `json:"stopped_at"`
	StoppedBy string    `json:"stopped_by"`
	Reason    string    `json:"reason"`
}

func opsStopsTx(ctx context.Context, tx pgx.Tx, tenant *uuid.UUID) ([]opsStop, error) {
	return opsRows[opsStop](ctx, tx, `SELECT tenant_id, business, what, stopped_at, stopped_by, reason FROM taskiem_ops_stops($1)`, tenant)
}

// opsStops is GET /v1/ops/contact-stops: every business stopped now.
func (s *Server) opsStops(w http.ResponseWriter, r *http.Request) {
	var out []opsStop
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		out, err = opsStopsTx(r.Context(), tx, nil)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stops": out})
}

type opsLinkCounts struct {
	Active  int64 `json:"active"`
	Asked   int64 `json:"asked"`
	Refused int64 `json:"refused"`
}

// opsContact is GET /v1/ops/tenants/{id}/contact: how its chats with
// customers and its links to businesses go, in counts, and what is stopped.
func (s *Server) opsContact(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	ctx := r.Context()
	if _, err := s.opsBusinessRow(ctx, id); err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var links opsLinkCounts
	var chats opsChats
	var stops []opsStop
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		var err error
		if stops, err = opsStopsTx(ctx, tx, &id); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT active, asked, refused FROM taskiem_ops_links($1)`, id).Scan(&links.Active, &links.Asked, &links.Refused); err != nil {
			return err
		}
		if err := widen(id); err != nil {
			return err
		}
		chats, err = opsChatsTx(ctx, tx, id, time.Now().AddDate(0, 0, -30))
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": links, "chats": chats, "stops": stops})
}

// opsContactStop is POST /v1/ops/tenants/{id}/contact/{what}/{stop|allow}
// {reason}: a business's offers, or its requests to connect, stopped or let
// go on. The owners are told.
func (s *Server) opsContactStop(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	what, action := chi.URLParam(r, "what"), chi.URLParam(r, "action")
	if what != stopOffers && what != stopLinks || action != "stop" && action != "allow" {
		writeErr(w, http.StatusNotFound, "stop or allow offers or links")
		return
	}
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	target := id.String() + "/" + what
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.contact."+action, target) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if _, err := s.opsBusinessRow(ctx, id); err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		var did bool
		var err error
		if action == "stop" {
			err = tx.QueryRow(ctx, `SELECT taskiem_ops_stop($1, $2, $3, $4)`, id, what, reason, o.Actor()).Scan(&did)
		} else {
			err = tx.QueryRow(ctx, `SELECT taskiem_ops_unstop($1, $2, $3)`, id, what, o.Actor()).Scan(&did)
		}
		if err != nil {
			return err
		}
		if !did {
			return refuse("it is so already")
		}
		if err := widen(id); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, id, o.Actor(), "contact."+action, what, map[string]any{"reason": reason}); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.contact."+action, target, map[string]any{"tenant": id, "what": what, "reason": reason})
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	switch {
	case action == "stop" && what == stopOffers:
		s.tellOwnersAt(ctx, id, "Your offers to customers are stopped", "Taskiem stopped your offers to customers. Messages about their orders and bookings still go. Why: "+reason+s.writeToSupport(), offersPath)
	case action == "stop":
		s.tellOwnersAt(ctx, id, "You can't ask new businesses to connect for now", "Taskiem stopped your requests to connect with other businesses. The ones you are connected to stay. Why: "+reason+s.writeToSupport(), linksPath)
	case what == stopOffers:
		s.tellOwnersGood(ctx, id, "You can send offers again", "Taskiem looked at it: you can send offers to customers who agreed to them again.", offersPath)
	default:
		s.tellOwnersGood(ctx, id, "You can ask businesses to connect again", "Taskiem looked at it: you can ask other businesses to connect again.", linksPath)
	}
	w.WriteHeader(http.StatusNoContent)
}

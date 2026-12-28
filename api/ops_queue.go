package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/support"
)

// The review queues (docs/operator-console.md#review-queues): shop pages,
// public reports, reports of people and of businesses, held messages and
// appeals. Each is read a page at a time, what waits the oldest first; one
// of the staff takes an item so that two do not do the same work, and they
// can note on it what the next should know (migration 02220).

// queuePage is how many a page of a queue shows, and reviewLate how many
// support hours one may wait before it is late.
const (
	queuePage  = 50
	reviewLate = 4 * time.Hour
)

// opsHand is who handles an item, and whether it has waited too long.
type opsHand struct {
	TakenBy *string    `json:"taken_by"`
	TakenAt *time.Time `json:"taken_at"`
	Late    bool       `json:"late" db:"-"`
}

func (h *opsHand) wait(since time.Time, waits bool) {
	h.Late = waits && time.Now().After(support.Due(since, reviewLate))
}

// opsQueues are the lists, each with the state its items wait in.
var opsQueues = map[string]struct{ list, waits, what string }{
	"storefront": {"taskiem_ops_storefront_reviews", "pending", "review"},
	"page":       {"taskiem_ops_page_reports", "open", "report"},
	"person":     {"taskiem_ops_people_reports", "open", "report"},
	"customer":   {"taskiem_ops_customer_reports", "open", "report"},
	"held":       {"taskiem_ops_people_held", "held", "message"},
	"appeal":     {"taskiem_ops_people_appeals", "open", "appeal"},
}

// queueWho reads ?who=: everyone's (nil), the asker's own, or nobody's yet.
func queueWho(r *http.Request) *string {
	who := ""
	switch r.URL.Query().Get("who") {
	case "mine":
		who = operatorFrom(r.Context()).Actor()
	case "nobody":
	default:
		return nil
	}
	return &who
}

// pageParam reads ?page=, from 1.
func pageParam(r *http.Request) int {
	n, _ := strconv.Atoi(r.URL.Query().Get("page"))
	return min(max(n, 1), 10_000)
}

// opsQueueTx reads a page of a queue, and whether there is another.
func opsQueueTx[T any](r *http.Request, tx pgx.Tx, kind, state string) ([]T, bool, error) {
	rows, err := opsRows[T](r.Context(), tx, `SELECT * FROM `+opsQueues[kind].list+`($1, $2, NULL, $3, $4)`, state, queueWho(r), queuePage+1, (pageParam(r)-1)*queuePage)
	return rows[:min(len(rows), queuePage)], len(rows) > queuePage, err
}

// queueHasTx is whether a queue has an item in a state ("all" is any).
func queueHasTx(ctx context.Context, tx pgx.Tx, kind, state string, item uuid.UUID) (has bool, err error) {
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+opsQueues[kind].list+`($1, NULL, $2, 1, 0))`, state, item).Scan(&has)
	return has, err
}

// opsQueueItem reads {kind} and {id}.
func opsQueueItem(w http.ResponseWriter, r *http.Request) (string, uuid.UUID, bool) {
	kind := chi.URLParam(r, "kind")
	if _, ok := opsQueues[kind]; !ok {
		writeErr(w, http.StatusNotFound, "no such queue")
		return "", uuid.Nil, false
	}
	id, ok := opsID(w, r, "id", opsQueues[kind].what)
	return kind, id, ok
}

// opsReviewWork is GET /v1/ops/review-work/{kind}/{id}: whether it waits
// still, who handles it, and the staff's notes on it.
func (s *Server) opsReviewWork(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := opsQueueItem(w, r)
	if !ok {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	var hand opsHand
	var kept []sealedNote
	var waits bool
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		if waits, err = queueHasTx(ctx, tx, kind, opsQueues[kind].waits, id); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT taken_by, taken_at FROM taskiem_ops_review_work($1, $2)`, kind, id).Scan(&hand.TakenBy, &hand.TakenAt)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		kept, err = sealedNotesTx(ctx, tx, `SELECT id, at, written_by, $3 OR written_by = $4, box_id, sealed FROM taskiem_ops_review_notes($1, $2)`, kind, id,
			slices.Contains(o.Roles, ops.Owner), o.Actor())
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	notes, err := s.openNotes(ctx, kept)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"waits": waits, "taken_by": hand.TakenBy, "taken_at": hand.TakenAt, "mine": deref(hand.TakenBy) == o.Actor(), "notes": notes})
}

// opsReviewTake is POST /v1/ops/review-work/{kind}/{id}/{take|leave}: one
// of the staff takes an item, from another too, who is told; or puts back
// their own.
func (s *Server) opsReviewTake(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := opsQueueItem(w, r)
	if !ok {
		return
	}
	action := chi.URLParam(r, "action")
	if action != "take" && action != "leave" {
		writeErr(w, http.StatusNotFound, "the action is take or leave")
		return
	}
	var req struct {
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	target := kind + "/" + id.String()
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.review."+action, target) {
		return
	}
	ctx, o, q := r.Context(), operatorFrom(r.Context()), opsQueues[kind]
	var by, was *string
	if action == "take" {
		me := o.Actor()
		by = &me
	}
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if waits, err := queueHasTx(ctx, tx, kind, q.waits, id); err != nil {
			return err
		} else if !waits {
			return refuse("this %s is decided already, or gone", q.what)
		}
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_review_take($1, $2, $3)`, kind, id, by).Scan(&was); err != nil {
			return err
		}
		if action == "leave" && (was == nil || *was != o.Actor()) {
			return refuse("it is not yours to put back")
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.review."+action, target, map[string]any{"from": was})
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	if email, ok := strings.CutPrefix(deref(was), "operator:"); ok && action == "take" && *was != o.Actor() {
		s.mailStaff(ctx, []string{email}, "A "+q.what+" you had is with "+o.Name+" now",
			fmt.Sprintf("%s took over a %s you were handling. There is nothing more for you to do on it.", o.Name, q.what))
	}
	w.WriteHeader(http.StatusNoContent)
}

// opsReviewNoteAdd is POST /v1/ops/review-work/{kind}/{id}/note {text}.
func (s *Server) opsReviewNoteAdd(w http.ResponseWriter, r *http.Request) {
	kind, item, ok := opsQueueItem(w, r)
	if !ok {
		return
	}
	var req struct {
		Text   string     `json:"text"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	text, err := support.Text(req.Text, "the note", 1000)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	target := kind + "/" + item.String()
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.review.note", target) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	id, box, sealed, err := s.sealSupport(ctx, text)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if there, err := queueHasTx(ctx, tx, kind, "all", item); err != nil {
			return err
		} else if !there {
			return errOpsNotFound
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_review_note_add($1, $2, $3, $4, $5, $6)`, id, kind, item, box, sealed, o.Actor()); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.review.note", target, map[string]any{"note": id})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// opsReviewNoteRemove is POST /v1/ops/review-note/{id}/remove: one's own,
// or, for an Owner, anyone's.
func (s *Server) opsReviewNoteRemove(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "note")
	if !ok {
		return
	}
	var req struct {
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.review.note_remove", id.String()) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		var kind string
		var item uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT kind, item FROM taskiem_ops_review_note_remove($1, $2, $3)`, id, o.Actor(), slices.Contains(o.Roles, ops.Owner)).Scan(&kind, &item); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.review.note_remove", kind+"/"+item.String(), map[string]any{"note": id})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "that note is gone, or is someone else's")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- photos ---

type opsPhoto struct {
	ID         uuid.UUID       `json:"id"`
	TenantID   uuid.UUID       `json:"tenant_id"`
	Business   string          `json:"business"`
	URLs       json.RawMessage `json:"urls"`
	Moderation string          `json:"moderation"`
	Reason     *string         `json:"reason"`
	CreatedAt  time.Time       `json:"created_at"`
}

const opsPhotosSQL = `SELECT id, tenant_id, business, urls, moderation, reason, created_at FROM taskiem_ops_photos($1, $2, $3, $4)`

// opsPhotos is GET /v1/ops/photos?state=unreviewed|approved|rejected:
// businesses' photos, those nobody looked at yet the oldest first.
func (s *Server) opsPhotos(w http.ResponseWriter, r *http.Request) {
	state := statusParam(r, "unreviewed", "unreviewed", "approved", "rejected")
	var out []opsPhoto
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		out, err = opsRows[opsPhoto](r.Context(), tx, opsPhotosSQL, state, nil, queuePage+1, (pageParam(r)-1)*queuePage)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"photos": out[:min(len(out), queuePage)], "more": len(out) > queuePage})
}

// opsPhotosByID reads some of them; errOpsNotFound when one is gone.
func (s *Server) opsPhotosByID(ctx context.Context, ids ...uuid.UUID) ([]opsPhoto, error) {
	out := []opsPhoto{}
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		for _, id := range ids {
			got, err := opsRows[opsPhoto](ctx, tx, opsPhotosSQL, "", id, 1, 0)
			if err != nil {
				return err
			}
			if len(got) == 0 {
				return errOpsNotFound
			}
			out = append(out, got[0])
		}
		return nil
	})
	return out, err
}

func (s *Server) opsPhotoImage(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "photo")
	if !ok {
		return
	}
	got, err := s.opsPhotosByID(r.Context(), id)
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.sendTenantImage(w, r, got[0].TenantID, r.URL.Query().Get("src"))
}

// opsPhotoDecide is POST /v1/ops/photos/{id}/{reject|restore} {reason}: a
// photo is taken off everything the public sees, or may be used again. The
// owners are told either way.
func (s *Server) opsPhotoDecide(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "photo")
	if !ok {
		return
	}
	action := chi.URLParam(r, "action")
	if action != "reject" && action != "restore" {
		writeErr(w, http.StatusNotFound, "the action is reject or restore")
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
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.photo."+action, id.String()) {
		return
	}
	got, err := s.opsPhotosByID(r.Context(), id)
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	photo, actor := got[0], operatorFrom(r.Context()).Actor()
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		ctx := r.Context()
		if err := widen(photo.TenantID); err != nil {
			return err
		}
		if action == "reject" {
			if n, err := rejectPhotosTx(ctx, tx, photo.TenantID, []uuid.UUID{id}, reason, actor); err != nil {
				return err
			} else if n == 0 {
				return refuse("this photo is rejected already")
			}
		} else if tag, err := tx.Exec(ctx, `UPDATE storefront_media SET moderation = 'approved', moderation_reason = NULL WHERE tenant_id = $1 AND id = $2 AND moderation = 'rejected'`, photo.TenantID, id); err != nil {
			return err
		} else if tag.RowsAffected() == 0 {
			return refuse("this photo is not rejected")
		}
		detail := map[string]any{"reason": reason}
		if err := tenantAudit(r, tx, photo.TenantID, actor, "photo."+action, id.String(), detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "ops.photo."+action, id.String(), map[string]any{"reason": reason, "tenant": photo.TenantID})
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.photosChanged(r.Context(), photo.TenantID)
	if action == "reject" {
		s.tellOwners(r.Context(), photo.TenantID, "A photo of yours was taken down", "Taskiem took down one of your photos, and it no longer shows to customers. Please use another one. Why: "+reason)
	} else {
		s.tellOwnersGood(r.Context(), photo.TenantID, "A photo of yours is allowed again", "Taskiem looked again at a photo it had taken down. It shows with your items again. If it was your logo or cover photo, please choose it again.", "/storefront")
	}
	w.WriteHeader(http.StatusNoContent)
}

// opsPhotosSeen is POST /v1/ops/photos/seen {ids}: those on the page were
// looked at, and stay. The passkey is given for exactly those.
func (s *Server) opsPhotosSeen(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs    []uuid.UUID `json:"ids"`
		StepUp *opsStepUp  `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > queuePage {
		writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("name 1 to %d photos", queuePage))
		return
	}
	names := make([]string, len(req.IDs))
	for i, id := range req.IDs {
		names[i] = id.String()
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.photo.seen", strings.Join(names, ",")) {
		return
	}
	got, err := s.opsPhotosByID(r.Context(), req.IDs...)
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	// One order for everyone, so that two pages marked at once wait for
	// each other and do not lock each other out.
	slices.SortFunc(got, func(a, b opsPhoto) int { return bytes.Compare(a.ID[:], b.ID[:]) })
	var n int64
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		for _, p := range got {
			if err := widen(p.TenantID); err != nil {
				return err
			}
			tag, err := tx.Exec(r.Context(), `UPDATE storefront_media SET moderation = 'approved' WHERE tenant_id = $1 AND id = $2 AND moderation = 'unreviewed'`, p.TenantID, p.ID)
			if err != nil {
				return err
			}
			n += tag.RowsAffected()
		}
		return ops.AuditTx(r.Context(), tx, operatorFrom(r.Context()).Actor(), "ops.photo.seen", "photos", map[string]any{"photos": names, "marked": n})
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"marked": n})
}

// rejectPhotosTx refuses photos, the business in scope, and takes them off
// what keeps its own copy of their addresses: the published page's logo
// (storefront.RejectPhotos) and the look of its public pages. The
// catalogue's copy is made again after (photosChanged). It answers how many
// were not refused before.
func rejectPhotosTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []uuid.UUID, reason, actor string) (int64, error) {
	n, err := storefront.RejectPhotos(ctx, tx, tenant, ids, reason, actor)
	if err != nil {
		return 0, err
	}
	b, err := brandOf(ctx, tx, tenant)
	if err != nil {
		return 0, err
	}
	gone := func(id string) bool {
		u, err := uuid.Parse(id)
		return err == nil && slices.Contains(ids, u)
	}
	logo, cover := gone(b.Logo), gone(b.Cover)
	if !logo && !cover {
		return n, nil
	}
	if logo {
		b.Logo, b.LogoURLs = "", nil
	}
	if cover {
		b.Cover, b.CoverURLs = "", nil
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `UPDATE tenants SET brand = $2 WHERE id = $1`, tenant, raw)
	return n, err
}

// photosChanged makes the shop's copy of its items again, whose photos are
// kept by address. One that fails is made again within 15 minutes
// (RunStorefronts).
func (s *Server) photosChanged(ctx context.Context, tenant uuid.UUID) {
	s.background(ctx, "a shop's photos", func(ctx context.Context) {
		if err := s.SyncStorefront(ctx, tenant); err != nil && !errors.Is(err, storefront.ErrNotFound) {
			s.Logger.Warn("storefront: refreshing the catalogue after a photo", "tenant", tenant, "err", err)
		}
	})
}

package api

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Bills a group pays together on the live connection (people_live.go): a
// "together" event {together} each time one of the person's groups' bills
// changed, as they see it, sent when it differs from what was sent last.

type togetherLive struct {
	win  liveWindow
	seen map[liveSeen]struct{}
	sent map[uuid.UUID]string
}

// togetherChanged is a bill that changed, and its group.
type togetherChanged struct {
	ID, Group uuid.UUID
	At        time.Time
}

func newTogetherLive(since time.Time) *togetherLive {
	return &togetherLive{win: liveWindow{since}, seen: map[liveSeen]struct{}{}, sent: map[uuid.UUID]string{}}
}

// changedTx are the bills that changed since the last look (tx: the
// person's).
func (tl *togetherLive) changedTx(ctx context.Context, tx pgx.Tx) ([]togetherChanged, bool, error) {
	rows, err := tx.Query(ctx, `SELECT id, group_id, changed_at FROM taskiem_togethers_changed($1, $2)`, tl.win.since, liveBatch)
	if err != nil {
		return nil, false, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[togetherChanged])
	if err != nil {
		return nil, false, err
	}
	var out []togetherChanged
	var times []time.Time
	for _, c := range list {
		times = append(times, c.At)
		k := liveSeen{c.ID, c.At.UnixMicro()}
		if _, done := tl.seen[k]; done {
			continue
		}
		tl.seen[k] = struct{}{}
		out = append(out, c)
	}
	more := tl.win.slide(times, liveBatch)
	for k := range tl.seen {
		if time.UnixMicro(k.at).Before(tl.win.since) {
			delete(tl.seen, k)
		}
	}
	return out, more, nil
}

func (s *Server) togetherEvents(ctx context.Context, person uuid.UUID, tl *togetherLive, list []togetherChanged) []liveEvent {
	var out []liveEvent
	done := map[uuid.UUID]bool{}
	for _, c := range list {
		if done[c.ID] {
			continue
		}
		done[c.ID] = true
		v, err := s.togetherOf(ctx, person, c.Group.String(), c.ID.String())
		if errors.Is(err, errDoorNone) {
			delete(tl.sent, c.ID)
			continue
		}
		if err != nil {
			if ctx.Err() == nil {
				s.Logger.Warn("live connection: a bill paid together", "bill", c.ID, "err", err)
			}
			continue
		}
		raw := mustJSON(map[string]any{"together": v})
		if tl.sent[c.ID] == string(raw) {
			continue
		}
		tl.sent[c.ID] = string(raw)
		out = append(out, liveEvent{0, "together", raw})
	}
	return out
}

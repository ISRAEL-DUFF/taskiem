package ops

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Request is something one operator asks for and another approves
// (decision 0078, migration 01940).
type Request struct {
	ID            uuid.UUID       `json:"id"`
	Kind          string          `json:"kind"`
	Target        string          `json:"target"`
	TargetName    string          `json:"target_name"`
	Detail        json.RawMessage `json:"detail"`
	Reason        string          `json:"reason"`
	AskedBy       string          `json:"asked_by"`
	AskedByID     uuid.UUID       `json:"-"`
	AskedByActive bool            `json:"asked_by_active"`
	AskedByRoles  []Role          `json:"-"`
	AskedAt       time.Time       `json:"asked_at"`
	ExpiresAt     time.Time       `json:"expires_at"`
	State         string          `json:"state"` // waiting, approved, refused, withdrawn, lapsed
	DecidedBy     *string         `json:"decided_by"`
	DecidedAt     *time.Time      `json:"decided_at"`
	Note          string          `json:"note"`
}

// querier is a pool or a transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Requests lists requests: those waiting, oldest first, or those that are
// not, newest first; at most 300.
func Requests(ctx context.Context, q querier, waiting bool) ([]Request, error) {
	return requests(ctx, q, &waiting, nil)
}

// OneRequest is the request id, or ErrNotFound.
func OneRequest(ctx context.Context, q querier, id uuid.UUID) (Request, error) {
	list, err := requests(ctx, q, nil, &id)
	if err != nil {
		return Request{}, err
	}
	if len(list) == 0 {
		return Request{}, ErrNotFound
	}
	return list[0], nil
}

func requests(ctx context.Context, q querier, waiting *bool, id *uuid.UUID) ([]Request, error) {
	rows, err := q.Query(ctx, `SELECT id, kind, target, target_name, detail, reason, asked_by, asked_by_id, asked_by_active, asked_by_roles, asked_at, expires_at,
		state, decided_by, decided_at, note FROM taskiem_ops_requests($1, $2)`, waiting, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Request])
}

// AskTx records a request in the transaction, with its audit entry.
func AskTx(ctx context.Context, tx pgx.Tx, by uuid.UUID, actor string, q Request) (uuid.UUID, error) {
	var id uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_request_add($1, $2, $3, $4, $5, $6)`, q.Kind, q.Target, q.TargetName, q.Detail, q.Reason, by).Scan(&id); err != nil {
		return id, err
	}
	return id, AuditTx(ctx, tx, actor, "ops.request.ask", q.about(), map[string]any{"request": id, "kind": q.Kind, "detail": q.Detail, "reason": q.Reason})
}

// DecideTx marks a request approved, refused or withdrawn, does what do
// does, if anything, and adds the audit entry: all of it or none. The entry
// comes last, as everywhere else: the chain is the last thing locked.
func DecideTx(ctx context.Context, tx pgx.Tx, by uuid.UUID, actor string, q Request, state, note string, do func() error) error {
	if _, err := tx.Exec(ctx, `SELECT taskiem_ops_request_decide($1, $2, $3, $4)`, q.ID, state, by, note); err != nil {
		return err
	}
	if do != nil {
		if err := do(); err != nil {
			return err
		}
	}
	return AuditTx(ctx, tx, actor, "ops.request."+state, q.about(), map[string]any{"request": q.ID, "kind": q.Kind, "asked_by": q.AskedBy, "note": note})
}

// about is what the record names as the request's subject: the business
// itself when the target says which part of it too (<business>/<limit>).
func (q Request) about() string {
	if strings.HasPrefix(q.Kind, "business.") {
		id, _, _ := strings.Cut(q.Target, "/")
		return id
	}
	return q.Target
}

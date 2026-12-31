package ops

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// What staff look after themselves (docs/operator-console.md#your-account):
// their passkeys, and an Owner's recovery codes.

const (
	// IdleLock is how long a session goes unused before its person proves
	// their passkey again.
	IdleLock = 30 * time.Minute
	// RecoveryCodes is how many an Owner gets at a time.
	RecoveryCodes = 10
	// recoverTTL is how long someone back with a code has to make a passkey.
	recoverTTL = 30 * time.Minute
)

// ErrRecovery is a recovery code that is wrong, used, or not theirs.
var ErrRecovery = errors.New("that email and code do not go together, or the code was used already")

// Passkey is one of an operator's own, without its key.
type Passkey struct {
	ID         []byte     `json:"-"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	Synced     bool       `json:"synced"`
}

// Passkeys are those an operator can sign in with, the oldest first.
func Passkeys(ctx context.Context, pool *pgxpool.Pool, operator uuid.UUID) ([]Passkey, error) {
	rows, err := pool.Query(ctx, `SELECT id, name, created_at, last_used_at, synced FROM taskiem_ops_passkeys($1)`, operator)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Passkey])
}

// CodesLeft is how many of an operator's recovery codes are unused, and
// when they were made (nil: never).
func CodesLeft(ctx context.Context, pool *pgxpool.Pool, operator uuid.UUID) (n int64, made *time.Time, err error) {
	err = pool.QueryRow(ctx, `SELECT left_over, made_at FROM taskiem_ops_recovery_left($1)`, operator).Scan(&n, &made)
	return n, made, err
}

var codeText = base32.StdEncoding.WithPadding(base32.NoPadding)

// newCode is 80 random bits as a person copies them: ABCD-EFGH-IJKL-MNOP.
func newCode() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	c := codeText.EncodeToString(b)
	return c[:4] + "-" + c[4:8] + "-" + c[8:12] + "-" + c[12:]
}

// codeHash reads a code however it was typed. The letters 0, 1 and 8 are
// taken for are not in it as digits.
func codeHash(code string) []byte {
	code = strings.Map(func(r rune) rune {
		switch {
		case r == '0':
			return 'O'
		case r == '1':
			return 'I'
		case r == '8':
			return 'B'
		case r >= 'A' && r <= 'Z' || r >= '2' && r <= '7':
			return r
		}
		return -1
	}, strings.ToUpper(code))
	return HashToken("taskiem-ops-recovery:" + code)
}

// MakeCodesTx gives an Owner new recovery codes, which end the last ones.
// They are returned once and kept hashed.
func MakeCodesTx(ctx context.Context, tx pgx.Tx, operator uuid.UUID, email string) ([]string, error) {
	codes, hashes := make([]string, RecoveryCodes), make([][]byte, RecoveryCodes)
	for i := range codes {
		codes[i] = newCode()
		hashes[i] = codeHash(codes[i])
	}
	if _, err := tx.Exec(ctx, `SELECT taskiem_ops_recovery_make($1, $2)`, operator, hashes); err != nil {
		return nil, err
	}
	return codes, AuditTx(ctx, tx, "operator:"+email, "operator.recovery.make", email, map[string]any{"codes": len(codes)})
}

// Recover spends an Owner's recovery code for an enrolment token, good for
// one new passkey, or answers ErrRecovery.
func Recover(ctx context.Context, pool *pgxpool.Pool, email, code, ip string) (string, error) {
	email, err := CleanEmail(email)
	if err != nil {
		return "", ErrRecovery
	}
	var tok string
	err = inChain(ctx, pool, func(tx pgx.Tx) error {
		var id *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_recovery_use($1, $2)`, email, codeHash(code)).Scan(&id); err != nil {
			return err
		}
		if id == nil {
			return ErrRecovery
		}
		if err := AuditTx(ctx, tx, "operator:"+email, "operator.recovery.use", email, map[string]any{"ip": ip}); err != nil {
			return err
		}
		tok, err = EnrolTx(ctx, tx, email, recoverTTL, "operator:"+email)
		return err
	})
	return tok, err
}

// ResetStaffTx ends someone's lost passkeys and their sessions, for the
// Owner by, and returns their email and a token to make a new one.
func ResetStaffTx(ctx context.Context, tx pgx.Tx, id, by uuid.UUID, actor, reason string) (email, tok string, err error) {
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_staff_reset($1, $2)`, id, by).Scan(&email); err != nil {
		return "", "", err
	}
	if err := AuditTx(ctx, tx, actor, "operator.passkeys.reset", email, map[string]any{"operator": id, "reason": reason}); err != nil {
		return "", "", err
	}
	tok, err = EnrolTx(ctx, tx, email, EnrolTTL, actor)
	return email, tok, err
}

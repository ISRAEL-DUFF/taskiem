package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Staff find a person who wrote to Taskiem
// (docs/operator-console.md#find-a-person): by the whole of their phone
// number, email or id, so that nobody can be browsed. What is found is
// hidden (a masked number) until the staff member says why they open it.
// Both are recorded in the platform chain, in the transaction that reads.

// opsFindsAnHour is how many searches for people one staff member may make
// in an hour: more than anyone answering people needs, and too few to try
// numbers one after another.
const opsFindsAnHour = 60

const opsFindsBusyWords = "that is many people looked for in an hour: wait a while, or ask an Owner"

// opsFindsBusyTx reports whether o has looked for as many people as they
// may this hour. One search at a time for each of them, so that the count
// holds.
func opsFindsBusyTx(ctx context.Context, tx pgx.Tx, o *Operator) (bool, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem_ops_find:' || $1, 0))`, o.Actor()); err != nil {
		return false, err
	}
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND actor_id = $2 AND action = 'account.find' AND at > now() - interval '1 hour'`,
		ops.PlatformChain, o.Actor()).Scan(&n)
	return n >= opsFindsAnHour, err
}

// opsPersonFound is a person as a search shows them.
type opsPersonFound struct {
	ID         uuid.UUID `json:"id"`
	Found      string    `json:"found"`  // by: id, phone, email, whatsapp, telegram
	Status     string    `json:"status"` // active, disabled, deleted
	Phone      string    `json:"phone"`  // masked
	Email      string    `json:"email"`  // masked
	CreatedAt  time.Time `json:"created_at"`
	Businesses int       `json:"businesses"`
	Owns       int       `json:"owns"`
}

// opsFindPerson looks for a person. It is a POST so that a phone number or
// an email is never in an address or a log of them.
func (s *Server) opsFindPerson(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Who string `json:"who"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var number, email *string
	var id *uuid.UUID
	who := strings.TrimSpace(req.Who)
	if u, err := uuid.Parse(who); err == nil {
		id = &u
	} else if strings.Contains(who, "@") && len(who) <= 254 && !strings.ContainsRune(who, 0) {
		email = &who
	} else if _, n := opsTyped(who); n != "" {
		number = &n
	} else {
		writeErr(w, http.StatusUnprocessableEntity, "type the whole phone number, email or id")
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	found := []opsPersonFound{}
	busy := false
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		if busy, err = opsFindsBusyTx(ctx, tx, o); err != nil || busy {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT person_id, found, status, COALESCE(number, ''), email, created_at, businesses, owns FROM taskiem_ops_find_people($1, $2, $3)`, number, email, id)
		if err != nil {
			return err
		}
		if found, err = pgx.CollectRows(rows, pgx.RowToStructByPos[opsPersonFound]); err != nil {
			return err
		}
		// What was typed is not kept: it may be anyone's number.
		target, ids := "nobody", []uuid.UUID{}
		for _, p := range found {
			ids = append(ids, p.ID)
		}
		if len(ids) > 0 {
			target = ids[0].String()
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "account.find", target, map[string]any{"found": ids})
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if busy {
		writeErr(w, http.StatusTooManyRequests, opsFindsBusyWords)
		return
	}
	for i := range found {
		p := &found[i]
		if p.Email = realEmail(p.Email); p.Email != "" {
			p.Email = maskEmail(p.Email)
		}
		if p.Phone != "" {
			p.Phone = whatsapp.MaskNumber(p.Phone)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"people": nonNil(found)})
}

// realEmail is an account's email, empty when Taskiem made one up for an
// account without.
func realEmail(e string) string {
	if strings.HasSuffix(e, ".taskiem.invalid") {
		return ""
	}
	return e
}

// opsAccount is one person, for a staff member who says why. It is a POST,
// as the search is: a reason may hold a number too.
func (s *Server) opsAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "person")
	if !ok {
		return
	}
	var req struct {
		Why string `json:"why"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	why, ok := opsWhyOK(w, req.Why)
	if !ok {
		return
	}
	var raw json.RawMessage
	var devices []opsDevice
	var terms []opsTerms
	var locks []opsAccountLock
	var recoveries []opsRecovery
	var wallet map[string]any // Finance's
	money := ops.Can(operatorFrom(r.Context()).Roles, ops.MoneyAlarms)
	var bought []*opsPurchaseView // Support's and Finance's
	bills := ops.Can(operatorFrom(r.Context()).Roles, ops.WalletView)
	err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) (err error) {
		if err = tx.QueryRow(r.Context(), `SELECT taskiem_ops_person($1)`, id).Scan(&raw); err != nil {
			return err
		}
		if len(raw) == 0 {
			return errOpsNotFound
		}
		if devices, err = opsDevicesTx(r.Context(), tx, id); err != nil {
			return err
		}
		if terms, err = s.opsTermsTx(r.Context(), tx, id); err != nil {
			return err
		}
		if locks, err = opsLocksTx(r.Context(), tx, &id); err != nil {
			return err
		}
		if recoveries, err = opsRecoveriesTx(r.Context(), tx, &id); err != nil {
			return err
		}
		if money {
			if wallet, err = opsPersonWalletTx(r.Context(), tx, widen, id); err != nil {
				return err
			}
		}
		if bills {
			if bought, err = opsPersonPurchasesTx(r.Context(), tx, widen, id); err != nil {
				return err
			}
		}
		return ops.AuditTx(r.Context(), tx, operatorFrom(r.Context()).Actor(), "account.open", id.String(), map[string]any{"why": why})
	})
	if errors.Is(err, errOpsNotFound) {
		writeErr(w, http.StatusNotFound, "no such person")
		return
	}
	var p map[string]any
	if err == nil {
		err = json.Unmarshal(raw, &p)
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if e, _ := p["email"].(string); realEmail(e) == "" {
		p["email"], p["email_confirmed"] = "", false
	}
	if err := s.opsLocksAsked(r.Context(), locks); err != nil {
		s.fail(w, r, err)
		return
	}
	asked, err := s.opsRecoverAsked(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p["devices"], p["terms"], p["locks"] = devices, terms, nonNil(locks)
	p["recoveries"], p["recover_asked"] = nonNil(recoveries), asked
	if money {
		p["wallet"] = wallet
	}
	if bills {
		p["purchases"] = bought
	}
	// A password signs nobody in where every business they are in asks for
	// single sign-on, or in none.
	p["password_works"] = false
	if has, _ := p["password"].(bool); has {
		ok, err := s.passwordUsable(r.Context(), id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		p["password_works"] = ok
	}
	// The name of a role a business made is the business's own.
	list, _ := p["businesses"].([]any)
	for _, b := range list {
		b, _ := b.(map[string]any)
		names, _ := b["roles"].([]any)
		shown, own := []string{}, false
		for _, n := range names {
			if n, _ := n.(string); access.Builtin(n) {
				shown = append(shown, n)
			} else {
				own = true
			}
		}
		if own {
			shown = append(shown, "")
		}
		b["roles"] = shown
	}
	if at, _ := p["set_aside_at"].(string); at != "" {
		if t, err := time.Parse(time.RFC3339Nano, at); err == nil {
			p["set_aside_until"] = t.Add(setAsideFor)
		}
	}
	// Whether a code to their phone asks "Is this a new number for you?"
	// (reissued.go), which staff may answer for them.
	if p["number_asked"], err = s.asksNewNumber(r.Context(), id, nil); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"person": p, "at": time.Now()})
}

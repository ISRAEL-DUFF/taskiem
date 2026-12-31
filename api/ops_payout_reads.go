package api

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Payouts and terminals (docs/operator-console.md#payouts-and-terminals): how
// asking the payment companies for businesses' payouts, and for each POS
// terminal's sales, goes. Whose and what kind of fault: never an amount, a
// terminal's number, or what the company answered.

// opsReadsFail is how many reads in a row fail before it is told.
const opsReadsFail = 3

// opsPayoutRead is one business's connection that cannot be read.
type opsPayoutRead struct {
	TenantID  uuid.UUID  `json:"-"`
	Business  string     `json:"-"`
	Connector string     `json:"connector"`
	Account   string     `json:"account"`
	Failures  int        `json:"failures"`
	Said      *string    `json:"-"`
	LastOK    *time.Time `json:"last_ok_at"`
	LastRun   *time.Time `json:"last_run_at"`
	// Terminals is how many of its POS terminals are read, and Failing how
	// many of those cannot be.
	Terminals    int64         `json:"terminals"`
	Failing      int64         `json:"terminals_failing"`
	TerminalSaid *string       `json:"-"`
	Tenant       opsTenantRef  `json:"tenant" db:"-"`
	Fault        *opsFaultKind `json:"fault" db:"-"`
	TerminalWhy  *opsFaultKind `json:"terminal_fault" db:"-"`
}

type opsTenantRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// opsPayoutCompany is a payment company, and how many it is read for.
type opsPayoutCompany struct {
	Connector string     `json:"connector"`
	Read      int        `json:"read"`
	Failing   int        `json:"failing"`
	Terminals int64      `json:"terminals"`
	TermsFail int64      `json:"terminals_failing"`
	LastOK    *time.Time `json:"last_ok_at"`
}

// opsPayoutReads is GET /v1/ops/payout-reads.
func (s *Server) opsPayoutReads(w http.ResponseWriter, r *http.Request) {
	var list []opsPayoutRead
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		list, err = opsRows[opsPayoutRead](r.Context(), tx, `SELECT tenant_id, business, connector, account, failures, said, last_ok_at, last_run_at, terminals, terminals_failing, terminal_said FROM taskiem_ops_payout_reads()`)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	failing := []opsPayoutRead{}
	companies := []opsPayoutCompany{}
	at := map[string]int{}
	for _, x := range list {
		i, ok := at[x.Connector]
		if !ok {
			i, at[x.Connector] = len(companies), len(companies)
			companies = append(companies, opsPayoutCompany{Connector: x.Connector})
		}
		c := &companies[i]
		c.Read++
		c.Terminals += x.Terminals
		c.TermsFail += x.Failing
		if x.LastOK != nil && (c.LastOK == nil || x.LastOK.After(*c.LastOK)) {
			c.LastOK = x.LastOK
		}
		if x.Failures < opsReadsFail && x.Failing == 0 {
			continue
		}
		c.Failing++
		x.Tenant = opsTenantRef{x.TenantID, x.Business}
		if x.Failures >= opsReadsFail && x.Said != nil {
			x.Fault = readFault(*x.Said, x.Connector)
		}
		if x.TerminalSaid != nil {
			x.TerminalWhy = readFault(*x.TerminalSaid, x.Connector)
		}
		failing = append(failing, x)
	}
	writeJSON(w, http.StatusOK, map[string]any{"companies": companies, "failing": failing})
}

func readFault(said, connector string) *opsFaultKind {
	f := opsTextFault(said)
	if f != nil && f.Connector == "" {
		f.Connector = connector
	}
	return f
}

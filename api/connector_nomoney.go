package api

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/moneyout"
	"github.com/israel-duff/taskiem/engine/wasmconn"
)

// The owner's word that a connector moves no money (the founder's
// decision of 21 December 2026). A write of a connector Taskiem did not
// ship (a business's own, one from the catalogue) is taken to send money
// out, whatever category its manifest names: each run waits for an
// approval given with a passkey (moneyguard.go). An owner who knows the
// connector moves none says so here, with a passkey; its writes then send
// a key outward and no more (an owner publishes, no approval on each run).
//
// The mark is for the connector as it is: its hosts and its actions that
// write (moneyout.Digest). A version with another host or another write is
// not the one marked, and the mark holds again only once an owner gives it
// again. A connector that may reach a payment provider is never marked.

// stepUpOpNoMoney is the passkey step-up for marking a connector as moving
// no money, or taking the mark off; its target is
// "<tenant>/<connector>/<the digest's first half>/<mark|unmark>".
const stepUpOpNoMoney = "connector.no_money"

// noMoneyMark is what GET and PUT /v1/connectors/{id}/no-money answer.
type noMoneyMark struct {
	Connector string `json:"connector"`
	Name      string `json:"name"`
	// Marked: an owner marked it. Holds: the mark is for the connector as
	// it is now (false once its hosts or its writes changed).
	Marked   bool       `json:"marked"`
	Holds    bool       `json:"holds"`
	MarkedAt *time.Time `json:"marked_at,omitempty"`
	// CanMark is false for a connector that may reach a payment provider;
	// Reason says why, in plain words.
	CanMark bool   `json:"can_mark"`
	Reason  string `json:"reason,omitempty"`
	// Hosts and Writes are what the mark is given for.
	Hosts  []string `json:"hosts"`
	Writes []string `json:"writes"`
}

// outsideConnector finds a connector the business can use that Taskiem
// did not ship, by id.
func (s *Server) outsideConnector(r *http.Request, id string) (*connector.Manifest, error) {
	if connector.BuiltIn(id) {
		return nil, fmt.Errorf("%w: %s is one of Taskiem's own connectors: Taskiem already knows which of its actions send money out", errBadRequest, id)
	}
	reg, err := s.Registry.For(connector.ManifestsOnly(r.Context()), principalFrom(r.Context()).TenantID.String())
	if err != nil {
		return nil, err
	}
	// Of its majors, the newest: the one a new workflow would name.
	var found *connector.Connector
	for _, c := range reg.List() {
		if c.Manifest.ID == id && (found == nil || wasmconn.Newer(c.Manifest.Version, found.Manifest.Version)) {
			found = c
		}
	}
	if found == nil {
		return nil, fmt.Errorf("%w: no connector %s", errNotFound, id)
	}
	return found.Manifest, nil
}

func markOf(m *connector.Manifest, digest string, at *time.Time) noMoneyMark {
	out := noMoneyMark{Connector: m.ID, Name: m.Name, Marked: digest != "", MarkedAt: at, CanMark: true, Hosts: nonNil(m.Hosts()), Writes: []string{}}
	for name, a := range m.Actions {
		if a.Class.IsWrite() {
			out.Writes = append(out.Writes, name)
		}
	}
	slices.Sort(out.Writes)
	if h := moneyout.ReachesPayment(m); h != "" {
		out.CanMark = false
		out.Reason = m.Name + " may reach a payment provider (" + h + "), so its writes always wait for an approval."
		if strings.HasPrefix(h, "${") {
			out.Reason = m.Name + " may reach any host a connection names, so its writes always wait for an approval."
		}
	}
	out.Holds = out.Marked && out.CanMark && digest == moneyout.Digest(m)
	return out
}

func (s *Server) getNoMoney(w http.ResponseWriter, r *http.Request) {
	m, err := s.outsideConnector(r, chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var digest string
	var at *time.Time
	err = s.tx(r, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `SELECT digest, marked_at FROM connector_no_money WHERE connector = $1`, m.ID).Scan(&digest, &at)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, markOf(m, digest, at))
}

// putNoMoney is PUT /v1/connectors/{id}/no-money {marked, passkey}: an
// owner marks a connector as moving no money, or takes the mark off, with
// a passkey asked for that connector as it is.
func (s *Server) putNoMoney(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !ownerPerson(p) {
		notOwnerOut(w, p, "Only an owner says a connector moves no money, confirming with a passkey on the web or in the app.")
		return
	}
	var in struct {
		Marked bool `json:"marked"`
		stepUpProof
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.outsideConnector(r, chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if state := markOf(m, "", nil); in.Marked && !state.CanMark {
		writeJSON(w, http.StatusConflict, map[string]any{"code": "reaches_payment", "error": state.Reason})
		return
	}
	digest := moneyout.Digest(m)
	verb := map[bool]string{true: "mark", false: "unmark"}[in.Marked]
	// The digest's first half names the connector as it is, and keeps the
	// target short.
	target := fmt.Sprintf("%s/%s/%s/%s", p.TenantID, m.ID, digest[:32], verb)
	if in.Passkey == nil {
		var has bool
		if err := s.tx(r, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM webauthn_credentials WHERE user_id = $1)`, p.UserID).Scan(&has)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		msg, methods := "Confirm with your passkey.", []string{"passkey"}
		if !has {
			msg, methods = "Add a passkey under Account first: saying a connector moves no money needs one.", []string{}
		}
		writeJSON(w, http.StatusForbidden, map[string]any{"code": "owner_marks", "error": msg, "step_up": "required", "methods": methods,
			"operation": stepUpOpNoMoney, "target": target})
		return
	}
	// A passkey only: no authenticator code.
	method, ok := s.checkStepUp(w, r, stepUpProof{Passkey: in.Passkey}, stepUpScope(stepUpOpNoMoney, target))
	if !ok {
		return
	}
	if method != "passkey" {
		writeJSON(w, http.StatusForbidden, map[string]any{"code": "owner_marks", "error": "Confirm with your passkey.", "step_up": "required", "methods": []string{"passkey"},
			"operation": stepUpOpNoMoney, "target": target})
		return
	}
	var at *time.Time
	err = s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		if !in.Marked {
			if _, err := tx.Exec(ctx, `DELETE FROM connector_no_money WHERE tenant_id = $1 AND connector = $2`, p.TenantID, m.ID); err != nil {
				return err
			}
			return auditTx(r, tx, "connector.no_money.unmark", m.ID, map[string]any{"version": m.Version})
		}
		if err := tx.QueryRow(ctx, `INSERT INTO connector_no_money (tenant_id, connector, digest, marked_by) VALUES ($1, $2, $3, $4)
			ON CONFLICT (tenant_id, connector) DO UPDATE SET digest = EXCLUDED.digest, marked_by = EXCLUDED.marked_by, marked_at = now()
			RETURNING marked_at`, p.TenantID, m.ID, digest, p.UserID).Scan(&at); err != nil {
			return err
		}
		state := markOf(m, digest, at)
		return auditTx(r, tx, "connector.no_money.mark", m.ID, map[string]any{"version": m.Version, "digest": digest, "hosts": state.Hosts, "writes": state.Writes})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !in.Marked {
		digest = ""
	}
	writeJSON(w, http.StatusOK, markOf(m, digest, at))
}

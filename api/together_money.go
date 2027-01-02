package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// Pay together (docs/spec/pay-together.md): the group's money. A
// people's group has one money space of its own (group_money_spaces), a
// tenant of kind group, as a person's is personal. It holds one Taskiem
// wallet, with no account number. Nobody is a member of the money space, it is
// in no switcher, and there is no withdraw: money comes into it from its
// members' own wallets (together_pay.go) and goes back to the wallet it
// came from (together_back.go).
//
// It is off unless the server is told (TASKIEM_TOGETHER), and while
// iswallet's Compliance has not answered whether a group may hold money, it
// is for test wallets only: with live ones it stays off whatever it is
// told. Giving money back, and counting what is on its way in, never look at
// the switch: money that came in goes back with it off.

// togetherOwnerType is the kind of owner iswallet knows a group's wallet by:
// their kind for other people's money, kept apart at the bank. It opens with
// a name and an email, and no BVN (pay-together.md §3.2).
const togetherOwnerType = "client_end_user_business"

// A group's wallet is tried to be opened this often by one person: each try
// reaches iswallet.
const (
	togetherOpenPerHour = 5
	togetherOpenPerDay  = 15
)

// The refusals of a group's money.
var (
	errTogetherOff       = refusePay(http.StatusConflict, "not_available", "Paying together is not available here yet.")
	errTogetherNotOpen   = refusePay(http.StatusConflict, "not_open", "This group has no wallet yet: open it first.")
	errTogetherOnHold    = refusePay(http.StatusLocked, "on_hold", "This group's wallet is on hold. Write to Taskiem's support to know why.")
	errTogetherName      = refusePay(http.StatusBadRequest, "name", "Say what people's banks should show, like Unity House: 3 to 40 letters, numbers and spaces.")
	errTogetherNotOpened = refusePay(http.StatusBadRequest, "not_opened", "The bank did not open the group's wallet. Check the name and your email and try again; if it happens again, write to Taskiem's support.")
)

// togetherOn says whether groups can collect money here.
func (s *Server) togetherOn() bool { return s.TogetherMoney && s.receiveMode() == "test" }

// togetherFail answers a refusal of a group's money: a payment's (with its
// code), or the group's own.
func (s *Server) togetherFail(w http.ResponseWriter, r *http.Request, err error) {
	var pr payRefused
	if errors.As(err, &pr) {
		s.payFail(w, r, err)
		return
	}
	s.personFail(w, r, err)
}

// togetherRoutes are the routes of a group's money (groupRoutes).
func (s *Server) togetherRoutes(r chi.Router) {
	r.Get("/me/groups/{id}/money", s.getGroupMoney)
	r.Post("/me/groups/{id}/money", s.openGroupMoney)
	r.Get("/me/groups/{id}/units", s.getGroupUnits)
	r.Put("/me/groups/{id}/units", s.putGroupUnits)
	r.Put("/me/groups/{id}/units/mine", s.putMyUnits)
	r.Get("/me/groups/{id}/togethers", s.listTogethers)
	r.Post("/me/groups/{id}/togethers", s.askTogether)
	r.Get("/me/groups/{id}/togethers/{together}", s.getTogether)
	r.Post("/me/groups/{id}/togethers/{together}/cancel", s.cancelTogether)
	r.Post("/me/groups/{id}/togethers/{together}/yes", s.yesTogether)
	r.Post("/me/groups/{id}/togethers/{together}/choose", s.chooseTogether)
	r.Post("/me/groups/{id}/togethers/{together}/again", s.againTogether)
	r.Post("/me/groups/{id}/togethers/{together}/remind", s.remindTogether)
	r.Post("/me/groups/{id}/togethers/{together}/cant", s.cantTogether)
}

// groupSpaceTx is the money space of one of the person's groups (tx: theirs),
// uuid.Nil when it has none or is not theirs to see. Of one bill, together,
// someone who paid into it and left the group since still reaches it, and no
// other: member is then false.
func groupSpaceTx(ctx context.Context, tx pgx.Tx, group uuid.UUID, together *uuid.UUID) (space uuid.UUID, member bool, err error) {
	err = tx.QueryRow(ctx, `SELECT tenant_id, member FROM taskiem_group_money_space($1, $2)`, group, together).Scan(&space, &member)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return space, member, err
}

// groupMoneyTx runs fn in the scope of a group's money space and of the
// person at once, as moneySpace does for a person's.
func (s *Server) groupMoneyTx(ctx context.Context, person, space uuid.UUID, fn func(pgx.Tx) error) error {
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.person_scope', $1, true)`, person.String()); err != nil {
			return err
		}
		return fn(tx)
	})
}

// groupMoneyAuditTx writes what a person did with a group's money in its own
// chain: ids and amounts, never what the group or a bill is called.
func groupMoneyAuditTx(ctx context.Context, tx pgx.Tx, space, person uuid.UUID, action, target string, detail map[string]any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	kind, who := "user", person.String()
	if person == uuid.Nil {
		kind, who = "system", "together"
	}
	_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, $2, $3, $4, $5, $6)`, space, kind, who, action, target, raw)
	return err
}

// groupWallet is a group's wallet as its money space keeps it.
type groupWallet struct {
	Name   string
	Status string
	Wallet string
	Mode   string
	Tier   string
}

// groupWalletTx is the wallet of a group's money space (tx: in its scope);
// Wallet is "" before it is opened.
func groupWalletTx(ctx context.Context, tx pgx.Tx, space uuid.UUID) (groupWallet, error) {
	var w groupWallet
	err := tx.QueryRow(ctx, `SELECT t.name, t.status, COALESCE(r.wallet_id, ''), COALESCE(r.mode, ''), COALESCE(r.tier, '')
		FROM tenants t LEFT JOIN receive_money r ON r.tenant_id = t.id AND r.environment = 'prod' WHERE t.id = $1 AND t.kind = $2`, space, areas.TenantGroup).
		Scan(&w.Name, &w.Status, &w.Wallet, &w.Mode, &w.Tier)
	return w, err
}

// ready refuses a wallet that cannot take money now.
func (w groupWallet) ready(mode string) error {
	switch {
	case w.Wallet == "":
		return errTogetherNotOpen
	case w.Status != "active":
		return errTogetherOnHold
	case w.Mode != mode:
		return errTogetherOff
	}
	return nil
}

// groupMoneyView is a group's wallet as its members see it: never what is in
// it, which each bill says for itself.
type groupMoneyView struct {
	// Available: a group can collect money here.
	Available bool `json:"available"`
	// Open: the group's wallet is open, and Name what people's banks show.
	Open   bool   `json:"open"`
	OnHold bool   `json:"on_hold,omitempty"`
	Name   string `json:"name,omitempty"`
	// SuggestedName: the group's own name, to confirm, before it is open.
	SuggestedName string `json:"suggested_name,omitempty"`
	// Limits: what it can move at once and in a day, where known.
	Limits *tierLimits `json:"limits,omitempty"`
	// BankFeeKobo is what a bill that pays a bank account leaves for the
	// bank's fee, on top of its amount.
	BankFeeKobo int64 `json:"bank_fee_kobo"`
	// Test: no real money moves.
	Test bool `json:"test,omitempty"`
}

// getGroupMoney is GET /v1/me/groups/{id}/money.
func (s *Server) getGroupMoney(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, err := personOf(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := s.groupMoneyOf(ctx, person, chi.URLParam(r, "id"))
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) groupMoneyOf(ctx context.Context, person uuid.UUID, group string) (groupMoneyView, error) {
	out := groupMoneyView{Available: s.togetherOn(), BankFeeKobo: s.togetherFeeKobo()}
	var space uuid.UUID
	if err := s.peopleTx(ctx, person, func(tx pgx.Tx) error {
		g, err := groupTx(ctx, tx, person, group, false)
		if err != nil {
			return err
		}
		if !g.current() {
			return errGroupLeft
		}
		if space, _, err = groupSpaceTx(ctx, tx, g.ID, nil); err != nil {
			return err
		}
		key, err := s.keys().GroupKeyTx(ctx, tx, g.ID)
		if err != nil {
			return err
		}
		out.SuggestedName = togetherNameFrom(openGroupInfo(key, g.ID, g.sealed).Name)
		return nil
	}); err != nil || space == uuid.Nil {
		return out, err
	}
	err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		wl, err := groupWalletTx(ctx, tx, space)
		if err != nil || wl.Wallet == "" {
			return err
		}
		out.Open, out.Name, out.SuggestedName = true, wl.Name, ""
		out.OnHold, out.Test = wl.Status != "active", wl.Mode == "test"
		if l, ok := walletTiers[wl.Tier]; ok {
			out.Limits = &l
		}
		return nil
	})
	return out, err
}

// togetherNameFrom is a group's name as a bank can show it: its letters,
// digits and spaces, at most 40; "" when too little is left.
func togetherNameFrom(name string) string {
	var b strings.Builder
	for _, c := range name {
		if c == ' ' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			b.WriteRune(c)
		} else {
			b.WriteByte(' ')
		}
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if len(out) > 40 {
		out = strings.TrimSpace(out[:40])
	}
	if len(out) < 3 {
		return ""
	}
	return out
}

// goodEmail says whether an email can be one.
func goodEmail(v string) bool {
	return len(v) >= 3 && len(v) <= 254 && strings.Contains(v, "@") && !strings.ContainsAny(v, " \t\r\n")
}

// openGroupMoney is POST /v1/me/groups/{id}/money {name, email}: the group's
// wallet, opened once, by any member. name is what people's banks show, which
// the one opening it confirms (a group's own name is sealed, and is never
// written in the open by the server itself); email goes to iswallet and is
// kept nowhere. 200 with the wallet when it is open already.
func (s *Server) openGroupMoney(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.togetherOn() {
		s.payFail(w, r, errTogetherOff)
		return
	}
	group := chi.URLParam(r, "id")
	have, err := s.groupMoneyOf(ctx, p.UserID, group)
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	if have.Open {
		writeJSON(w, http.StatusOK, have)
		return
	}
	name, email := strings.Join(strings.Fields(req.Name), " "), strings.TrimSpace(req.Email)
	if name == "" || togetherNameFrom(name) != name {
		s.payFail(w, r, errTogetherName)
		return
	}
	if !goodEmail(email) {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "email", "Give your email, like ada@example.com."))
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	if !s.limiter("together-open-hour:"+p.UserID.String(), time.Hour/togetherOpenPerHour, togetherOpenPerHour).Allow() ||
		!s.limiter("together-open-day:"+p.UserID.String(), 24*time.Hour/togetherOpenPerDay, togetherOpenPerDay).Allow() {
		s.payFail(w, r, refusePay(http.StatusTooManyRequests, "slow_down", "Too many tries to open a group's wallet: try again in an hour, or tomorrow."))
		return
	}
	if err := s.makeGroupWallet(ctx, p.UserID, group, name, email); err != nil {
		s.togetherFail(w, r, err)
		return
	}
	if have, err = s.groupMoneyOf(ctx, p.UserID, group); err != nil {
		s.togetherFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, have)
}

// groupSpace is a group's money space, made now if it has none, named as its
// wallet will be; group is its id. Two members at once make one. person must
// be in the group, and the group open.
func (s *Server) groupSpace(ctx context.Context, person uuid.UUID, group, name string) (space, id uuid.UUID, err error) {
	tenant := uuid.Must(uuid.NewV7())
	err = s.groupMoneyTx(ctx, person, tenant, func(tx pgx.Tx) error {
		// The group's row held: one member at a time.
		g, err := groupTx(ctx, tx, person, group, true)
		if err != nil {
			return err
		}
		if err := g.changeable(); err != nil {
			return err
		}
		id = g.ID
		if space, _, err = groupSpaceTx(ctx, tx, g.ID, nil); err != nil || space != uuid.Nil {
			return err
		}
		for _, st := range []struct {
			q    string
			args []any
		}{
			{`INSERT INTO tenants (id, name, plan_id, kind) VALUES ($1, $2, $3, $4)`, []any{tenant, name, uuid.Nil, areas.TenantGroup}},
			{`INSERT INTO workspaces (id, tenant_id, name) VALUES ($1, $2, 'Default')`, []any{uuid.Must(uuid.NewV7()), tenant}},
			{`INSERT INTO environments (tenant_id, name) VALUES ($1, 'dev'), ($1, 'prod')`, []any{tenant}},
			{`INSERT INTO group_money_spaces (tenant_id, group_id, opened_by) VALUES ($1, $2, $3)`, []any{tenant, g.ID, person}},
		} {
			if _, err := tx.Exec(ctx, st.q, st.args...); err != nil {
				return err
			}
		}
		if err := groupMoneyAuditTx(ctx, tx, tenant, person, "tenant.create", tenant.String(), map[string]any{"kind": areas.TenantGroup}); err != nil {
			return err
		}
		space = tenant
		return areas.SaveAll(ctx, tx, tenant, areas.State{areas.Money: true}, "group")
	})
	return space, id, err
}

// makeGroupWallet opens the group's wallet at iswallet under Taskiem's own
// client, and keeps its connection and row in the group's money space, in one
// transaction. Asked again after an answer that never came, it is the same
// wallet.
func (s *Server) makeGroupWallet(ctx context.Context, person uuid.UUID, group, name, email string) error {
	mode := s.receiveMode()
	reg, err := s.Registry.For(ctx, "")
	if err != nil {
		return err
	}
	c, ok := connectorByID(reg, receiveConnector)
	if !ok || c.Actions["create_wallet"] == nil {
		return errTogetherOff
	}
	space, groupID, err := s.groupSpace(ctx, person, group, name)
	if err != nil {
		return err
	}
	keySpec := connector.DefaultKeySpec
	if spec := c.Manifest.Actions["create_wallet"]; spec.Idempotency != nil {
		keySpec = *spec.Idempotency
	}
	// The same request again is the same wallet; a corrected name or email a
	// new request (iswallet keeps one wallet per owner_ref regardless).
	asked := sha256.Sum256([]byte(strings.ToLower(email) + "\x00" + name))
	key, err := keySpec.Key(effects.KeyInput{TenantID: space.String(), Seed: "group-wallet:" + groupID.String() + ":" + hex.EncodeToString(asked[:8]), StepID: "create_wallet"})
	if err != nil {
		return err
	}
	in := map[string]any{"owner_type": togetherOwnerType, "owner_ref": "taskiem:group:" + groupID.String(), "currency": "NGN", "business_name": name, "email": email}
	out, err := s.runAction(ctx, space, c, s.platformKeys(mode), "create_wallet", "together.create_wallet", in, key)
	if err != nil {
		if effects.Classify(err) == effects.KindFatal {
			// Only the code: iswallet's text may repeat what it was sent.
			s.warn("together: iswallet did not open a group's wallet", "code", iswallet.ErrorCode(err))
			return errTogetherNotOpened
		}
		return refusePay(http.StatusBadGateway, "provider", "The bank did not answer whether it opened the group's wallet; asking again is safe.")
	}
	wallet, _ := out["wallet_id"].(string)
	if wallet == "" {
		return refusePay(http.StatusBadGateway, "provider", "The bank answered without a wallet; asking again is safe.")
	}
	tier := tierOf(out["tier"])
	return s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		// Two presses at once: the second finds the first's wallet.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('receive-money:' || $1::text))`, space); err != nil {
			return err
		}
		wl, err := groupWalletTx(ctx, tx, space)
		if err != nil || wl.Wallet != "" {
			return err
		}
		id, err := s.Vault.CreatePlatformConnectionTx(ctx, tx, space, "prod", receiveConnector, secrets.PlatformName, mode, wallet, map[string]string{"wallet_ids": wallet}, person.String())
		if err != nil {
			return err
		}
		// Random, so nobody can guess it and claim it first.
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		for _, st := range []struct {
			q    string
			args []any
		}{
			{`INSERT INTO receive_money (tenant_id, connection_id, mode, wallet_id, owner_type, account_reference, created_by, tier) VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''))`,
				[]any{space, id, mode, wallet, togetherOwnerType, "grp_" + hex.EncodeToString(b), person.String(), tier}},
			// Found by its id alone: it has no account number.
			{`INSERT INTO wallet_accounts (tenant_id, account_key, wallet_id, mode) VALUES ($1, NULL, $2, $3)`, []any{space, wallet, mode}},
			// Its credits are read back (the look-back) if a webhook is lost.
			{`INSERT INTO money_lookbacks (tenant_id, channel, account) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, []any{space, receiveChannel, wallet}},
			// Opened under the name last confirmed.
			{`UPDATE tenants SET name = $2 WHERE id = $1 AND name <> $2`, []any{space, name}},
		} {
			if _, err := tx.Exec(ctx, st.q, st.args...); err != nil {
				return err
			}
		}
		return groupMoneyAuditTx(ctx, tx, space, person, "together.wallet.open", receiveChannel, map[string]any{"mode": mode, "wallet_id": wallet, "tier": tier, "request_id": out["request_id"]})
	})
}

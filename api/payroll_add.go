package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// "Add musa to payroll" as a form inside the chat (docs/spec/chat-pay-people.md,
// "As built: adding someone from the chat"). A bank account is typed only
// in a form (decision 0058, point 4), so each channel opens one where the
// person already is, instead of a link to the web:
//
//   - the Taskiem chat on the web and in the app: a payroll_add card (the
//     staff member's id, or "new", and the name said) with Add to payroll,
//     which opens the Add someone form over the chat; saved, the card is
//     the done card ("Added Musa Bello — Access Bank ••2222"), keeping
//     only Payrolla's id for them and drawing the rest from Payrolla;
//   - WhatsApp: the taskiem_payroll_add Flow (payroll_add_flow.go), where
//     Flows are set up;
//   - Telegram: the same form as a Mini App, signed by Telegram for the
//     account that opened it (below);
//   - Slack, and WhatsApp without Flows: the link to Payroll → Team, as
//     before.
//
// Every way ends in addEmployee (payroll_team.go): who may is checked
// again, the form's key makes one Payrolla write, the audit says
// payroll.employee_add with how it came; the account number goes to
// Payrolla once and is kept nowhere, the chat's history, the audit and
// the logs included.

// payrollAddMsg is the Add someone card as the history keeps it.
type payrollAddMsg struct {
	// Staff is the staff member's user id, or "new".
	Staff string `json:"staff"`
	Name  string `json:"name"`
	// Employee is Payrolla's id for them, once added.
	Employee string `json:"employee,omitempty"`
}

// payrollAddForm opens the Add someone form for a staff member (staff,
// their user id) or someone new ("new"), the way the channel can.
func (s *Server) payrollAddForm(ctx context.Context, c *chat, staff, name string) error {
	switch {
	case c.cards():
		return s.sayPayrollAddCard(ctx, c, payrollAddMsg{Staff: staff, Name: name})
	case c.ch.Name() == "whatsapp":
		if sent, err := s.waSendPayrollAddFlow(ctx, c, staff, name); sent || err != nil {
			return err
		}
	case c.ch.Name() == "telegram" && s.Telegram != nil:
		return s.tgPayrollAddButton(ctx, c, staff, name)
	}
	if staff == "new" {
		return c.say(ctx, s, c.t("payroll.staff.add_new", "name", whatsapp.SafeText(name), "url", s.payrollURL("/payroll/team?add=new")))
	}
	return c.say(ctx, s, c.t("payroll.staff.add_form", "name", whatsapp.SafeText(name), "url", s.payrollURL("/payroll/team?add="+staff)))
}

// sayPayrollAddCard shows the Add someone card in the Taskiem chat.
func (s *Server) sayPayrollAddCard(ctx context.Context, c *chat, m payrollAddMsg) error {
	if c.note != "" {
		note := c.note
		c.note = ""
		if err := s.waSay(ctx, c.ch, c.addr, c.tenant.Name, note); err != nil {
			return err
		}
	}
	b, _ := json.Marshal(m)
	id := s.keepHistory(ctx, c.tenant.ID, c.p.UserID, "web", false, "payroll_add", string(b), nil)
	if live := liveOf(ctx); live != nil && live.user == c.p.UserID {
		if id == uuid.Nil {
			id = uuid.Must(uuid.NewV7())
		}
		live.add(TaskiemMessage{ID: id, Channel: "web", Kind: "payroll_add", Text: string(b), CreatedAt: time.Now().UTC()})
	}
	return nil
}

// payrollAddCardDone makes the person's Add someone card the done card:
// Payrolla's id for whom it added, nothing more.
func (s *Server) payrollAddCardDone(ctx context.Context, p *Principal, card uuid.UUID, employee string) {
	err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		var env map[string]any
		if err := tx.QueryRow(ctx, `SELECT body FROM chat_history WHERE id = $1 AND tenant_id = $2 AND user_id = $3 AND kind = 'payroll_add'`,
			card, p.TenantID, p.UserID).Scan(&env); err != nil {
			return err
		}
		v, err := openText(ctx, s.Store.PII, tx, p.TenantID, env)
		if err != nil {
			return err
		}
		var m payrollAddMsg
		if text, _ := v.(string); json.Unmarshal([]byte(text), &m) != nil {
			return pgx.ErrNoRows // not a card (erased): nothing to mark
		}
		m.Employee = employee
		b, _ := json.Marshal(m)
		sealed, err := s.sealMemberText(ctx, tx, p.TenantID, p.UserID, string(b))
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE chat_history SET body = $2 WHERE id = $1 AND tenant_id = $3`, card, sealed, p.TenantID)
		return err
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.Logger.Warn("payroll: the add card not marked done", "err", err)
	}
}

// payrollAddedWords is what the chat says once someone is added: their
// name and the account they are paid into, by its last four digits.
func payrollAddedWords(l lang.Tag, e payrolla.Employee) string {
	name := whatsapp.SafeText(e.Name())
	if e.Bank != nil && e.Bank.Last4 != "" {
		return tr(l, "payroll.staff.added", "name", name, "bank", bankName(e.Bank.BankCode), "last4", "••"+e.Bank.Last4)
	}
	return tr(l, "payroll.staff.added_plain", "name", name)
}

// --- Telegram: the Mini App ---

// miniAppInitDataAge is how old a Mini App's initData may be: it is
// signed when the form opens, and a form takes a while to fill in.
const miniAppInitDataAge = time.Hour

type miniAppKey struct{}

// miniAppFrom is the Telegram account a request came from through the
// Mini App, 0 for any other.
func miniAppFrom(ctx context.Context) int64 {
	id, _ := ctx.Value(miniAppKey{}).(int64)
	return id
}

// tgPayrollAddURL is the Mini App's page for a business, a staff member
// (or "new") and the name said.
func (s *Server) tgPayrollAddURL(tenant uuid.UUID, staff, name string) string {
	return s.payrollURL("/tg/payroll-add/"+tenant.String()) + "?" + url.Values{"add": {staff}, "name": {name}}.Encode()
}

// tgPayrollAddButton answers "add … to payroll" on Telegram: the Add
// someone form as a Mini App, opened inside the chat.
func (s *Server) tgPayrollAddButton(ctx context.Context, c *chat, staff, name string) error {
	_, err := c.ch.Send(ctx, c.addr, whatsapp.Message{Text: c.ch.Prefix(c.tenant.Name) + c.t("payroll.staff.add_mini_app", "name", whatsapp.SafeText(name)),
		Link: &whatsapp.LinkButton{Title: c.t("payroll.staff.add_cta"), URL: s.tgPayrollAddURL(c.tenant.ID, staff, name), WebApp: true}})
	return err
}

// tgMiniApp lets a Telegram Mini App call the routes under it: its
// initData (the X-Telegram-Init-Data header) must be signed for this bot
// and fresh, its account linked to a person, and that person a member of
// the business in the path who may add people to payroll; the request
// then goes on as theirs.
func (s *Server) tgMiniApp(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Telegram == nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		if !s.limiter("tg-mini-ip:"+limitIP(r), time.Minute, 60).Allow() {
			writeErr(w, http.StatusTooManyRequests, "too many tries: wait a minute")
			return
		}
		ctx := r.Context()
		refused := func(msg string) { s.fail(w, r, fmt.Errorf("%w: %s", errForbidden, msg)) }
		tenant, err := uuid.Parse(chi.URLParam(r, "tenant"))
		if err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
		id, err := telegram.VerifyInitData(s.Telegram.Config.BotToken, r.Header.Get("X-Telegram-Init-Data"), miniAppInitDataAge, time.Now())
		if err != nil {
			refused("open this form from the button in your Telegram chat with Taskiem")
			return
		}
		if !s.limiter("tg-mini:"+telegram.Address(id), time.Minute, 30).Allow() {
			writeErr(w, http.StatusTooManyRequests, "too many tries: wait a minute")
			return
		}
		user, err := s.Telegram.UserOf(ctx, id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if user == uuid.Nil {
			refused("this Telegram account is not linked to Taskiem")
			return
		}
		p, err := s.principalOf(ctx, tenant, user)
		if err != nil || !p.Can(PermPayrollPrepare) {
			refused("you can't add people to payroll in this business")
			return
		}
		p.AuthMethod = "telegram_mini_app"
		ctx = context.WithValue(context.WithValue(ctx, ctxKey{}, p), miniAppKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// tgMiniAppRoutes are the Add someone form's calls from the Mini App:
// what it opens with, the bank's name for an account, and saving.
func (s *Server) tgMiniAppRoutes(r chi.Router) {
	r.Use(s.tgMiniApp)
	r.Get("/add", s.tgPayrollAddOpen)
	r.Post("/name-check", s.payrollNameCheck)
	r.Post("/team", s.addPayrollEmployee)
}

// tgPayrollAddOpen is GET /v1/telegram/payroll/{tenant}/add?add=<staff
// id|new>: the business's name, the staff member to fill the form in
// from (none for someone new, or one already in Payrolla) and the banks.
func (s *Server) tgPayrollAddOpen(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	out := map[string]any{"banks": payrollBankList(), "staff": nil}
	var business string
	err := s.tx(r, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&business); err != nil {
			return err
		}
		user, err := uuid.Parse(r.URL.Query().Get("add"))
		if err != nil {
			return nil //nolint:nilerr // someone new
		}
		people, err := staffPeopleTx(ctx, tx, p, user, func(n string) string { return n })
		if err != nil || len(people) == 0 {
			return err
		}
		m := people[0]
		out["staff"] = teamStaff{UserID: m.UserID, Name: m.Name, Email: emailOrNone(m.Email), Phone: m.Phone}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out["business"] = business
	writeJSON(w, http.StatusOK, out)
}

// tgPayrollAdded tells the Telegram chat the Mini App was opened from
// that someone was added.
func (s *Server) tgPayrollAdded(ctx context.Context, p *Principal, account int64, e payrolla.Employee) {
	ctx = context.WithoutCancel(ctx)
	ch, err := s.chatChannelFor(ctx, "telegram", p.TenantID)
	if err != nil {
		return
	}
	var business string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&business)
	}); err != nil {
		return
	}
	addr := telegram.Address(account)
	l := s.chooseLang(ctx, p.TenantID, addr, "")
	if err := s.waSay(withChatTenant(ctx, p.TenantID), ch, addr, business, payrollAddedWords(l.Tag, e)); err != nil {
		s.Logger.Warn("payroll: telling Telegram someone was added", "err", err)
	}
}

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The services that carry messages (docs/operator-console.md#message-channels):
// whether each answers and takes what we send, the shared WhatsApp number's
// message templates, and businesses' own WhatsApp numbers, one of which can
// be switched off.

var errWANotStopped = refuse("this business's own WhatsApp number is not switched off")

type opsChannel struct {
	Channel string `json:"channel"`
	Label   string `json:"label"`
	Main    bool   `json:"main"`
	// State is ok, look, down, gone, off or quiet (engine/channelwatch).
	State string     `json:"state"`
	Since *time.Time `json:"since"`
	// Sending is that it answers, and refuses messages.
	Sending    bool       `json:"sending"`
	Note       string     `json:"note,omitempty"`
	Balance    *float64   `json:"balance,omitempty"`
	Currency   string     `json:"currency,omitempty"`
	BalanceLow bool       `json:"balance_low"`
	CheckedAt  *time.Time `json:"checked_at"`
	OKAt       *time.Time `json:"ok_at"`
	SentAt     *time.Time `json:"sent_at"`
	CameAt     *time.Time `json:"came_at"`
	OffAt      *time.Time `json:"off_at"`
	// What it answered, and who said it was taken off and why: for those
	// who put it right.
	Error  string  `json:"error,omitempty"`
	OffBy  *string `json:"off_by,omitempty"`
	OffWhy *string `json:"off_why,omitempty"`
}

// opsWANumber is a business's own WhatsApp number, as Meta sees it.
type opsWANumber struct {
	Tenant      uuid.UUID  `json:"tenant_id"`
	Business    string     `json:"business"`
	Number      string     `json:"number"`
	OwnApp      bool       `json:"own_app"`
	ConnectedAt *time.Time `json:"connected_at"` // nil: disconnected since it was stopped
	CheckedAt   *time.Time `json:"checked_at"`
	OKAt        *time.Time `json:"ok_at"`
	Error       *string    `json:"error"`
	Quality     *string    `json:"quality"`
	Status      *string    `json:"status"`
	Approved    int        `json:"approved"`
	Templates   int        `json:"templates"`
	Sent        int64      `json:"sent"` // templates this month
	StoppedAt   *time.Time `json:"stopped_at"`
	StoppedBy   *string    `json:"stopped_by"`
	StopReason  *string    `json:"stop_reason"`
	Asked       bool       `json:"asked"` // turning it on again waits for a second person
}

func (s *Server) opsChannelRoutes(r chi.Router) {
	r.Get("/health/channels", s.opsChannels)
	r.Post("/health/channels/{channel}/off", s.opsChannelOff)
	r.Get("/health/numbers", s.opsWANumbers)
	r.Post("/health/numbers/{id}/stop", s.opsWANumberStop)
	r.Get("/health/templates", s.opsTemplates)
	r.Post("/health/templates/check", s.opsTemplatesCheck)
	r.Post("/health/templates/{name}/submit", s.opsTemplateSubmit)
}

// opsChannels is GET /v1/ops/health/channels.
func (s *Server) opsChannels(w http.ResponseWriter, r *http.Request) {
	states, err := channelwatch.States(r.Context(), s.Store.Pool)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	why := ops.Can(operatorFrom(r.Context()).Roles, ops.HealthManage)
	out := []opsChannel{}
	for _, c := range states {
		o := opsChannel{Channel: c.Name, Label: c.Label, Main: c.Main, State: c.State, Since: c.Since, Sending: c.Sending, Note: c.Note, Balance: c.Balance,
			Currency: c.Currency, BalanceLow: c.BalanceLow, CheckedAt: c.CheckedAt, OKAt: c.OKAt, SentAt: c.SentAt, CameAt: c.CameAt, OffAt: c.OffAt}
		if why {
			o.Error, o.OffBy, o.OffWhy = c.Error, c.OffBy, c.OffWhy
		}
		out = append(out, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{"channels": out})
}

// opsChannelOff is POST /v1/ops/health/channels/{channel}/off {reason}: one
// that is gone because someone took it off the server is no alarm. One that
// is set up again is watched again by itself.
func (s *Server) opsChannelOff(w http.ResponseWriter, r *http.Request) {
	c, ok := channelwatch.Find(chi.URLParam(r, "channel"))
	if !ok {
		writeErr(w, http.StatusNotFound, "there is no such channel")
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.channel.off", c.Name)
	if !ok {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		off, err := channelwatch.TakenOff(ctx, tx, c.Name, o.Actor(), reason)
		if err != nil {
			return err
		}
		if !off {
			return refuse("only a channel that is no longer checked can be marked as taken off, and this one is checked")
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.channel.off", c.Name, map[string]any{"reason": reason})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// opsReasonFor reads {reason, step_up} for one operation on one target, and
// answers when either will not do.
func (s *Server) opsReasonFor(w http.ResponseWriter, r *http.Request, op, target string) (string, bool) {
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return "", false
	}
	reason, ok := opsReason(w, req.Reason)
	return reason, ok && s.checkOpsStepUp(w, r, req.StepUp, op, target)
}

// --- businesses' own WhatsApp numbers ---

func opsWANumbersTx(ctx context.Context, tx pgx.Tx) ([]opsWANumber, error) {
	return opsRows[opsWANumber](ctx, tx, `SELECT tenant_id, name, number, own_app, connected_at, checked_at, check_ok_at, check_error, quality, meta_status,
		approved, templates, sent, stopped_at, stopped_by, stop_reason, false FROM taskiem_ops_wa_numbers()`)
}

// opsWANumbers is GET /v1/ops/health/numbers.
func (s *Server) opsWANumbers(w http.ResponseWriter, r *http.Request) {
	var list []opsWANumber
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsWANumbersTx(r.Context(), tx)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	why := ops.Can(operatorFrom(r.Context()).Roles, ops.HealthManage)
	for i := range list {
		for _, q := range asked {
			list[i].Asked = list[i].Asked || q.Kind == "whatsapp.start" && q.Target == list[i].Tenant.String()
		}
		if !why {
			list[i].StoppedBy, list[i].StopReason = nil, nil
			if list[i].Error != nil {
				list[i].Error = new(string) // that there is one, not what it says
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"numbers": list})
}

// opsWANumberStop is POST /v1/ops/health/numbers/{id}/stop {reason}: the
// business's own number is switched off at once. Its messages go from
// Taskiem's shared number, as those of a business without one, and it can
// connect no number until this is lifted, which two people do.
func (s *Server) opsWANumberStop(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.whatsapp.stop", id.String())
	if !ok {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		var number *string
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_wa_number_stop($1, $2, $3)`, id, reason, o.Actor()).Scan(&number); err != nil {
			return err
		}
		if number == nil {
			return refuse("this business has no WhatsApp number of its own that is on")
		}
		return waNumberAudits(r, tx, widen, id, *number, "stop", map[string]any{"reason": reason})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.forgetWA()
	s.background(ctx, "a stopped WhatsApp number", func(ctx context.Context) {
		s.tellOwnersAt(ctx, id, "Your own WhatsApp number is switched off",
			"Taskiem switched it off. Messages go from Taskiem's number for now, and no number of your own can be connected."+s.writeToSupport(), "/channels")
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) forgetWA() {
	if s.WhatsApp != nil {
		s.WhatsApp.Forget() // other processes within 30 seconds
	}
}

// waNumberAudits writes it in the platform's log and in the business's own.
func waNumberAudits(r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, tenant uuid.UUID, number, what string, detail map[string]any) error {
	actor := operatorFrom(r.Context()).Actor()
	detail["number"] = whatsapp.MaskNumber(number)
	if err := widen(tenant); err != nil {
		return err
	}
	if err := tenantAudit(r, tx, tenant, actor, "whatsapp.number."+what, tenant.String(), detail); err != nil {
		return err
	}
	return ops.AuditTx(r.Context(), tx, actor, "ops.whatsapp."+what, tenant.String(), detail)
}

// opsWhatsAppStart lets a business have its own number again, with a second
// person's yes.
var opsWhatsAppStart = opsRequestKind{title: "Let a business use its own WhatsApp number again", ask: ops.HealthManage, approve: ops.HealthManage,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errNotFoundTenant
		}
		var list []opsWANumber
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			list, err = opsWANumbersTx(r.Context(), tx)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		for _, n := range list {
			if n.Tenant == id && n.StoppedAt != nil {
				return id.String(), n.Business, map[string]any{"tenant": id, "stopped_for": n.StopReason, "stopped_by": n.StoppedBy, "stopped_at": n.StoppedAt}, nil
			}
		}
		return "", "", nil, errWANotStopped
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		var number *string
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_wa_number_start($1)`, id).Scan(&number); err != nil {
			return nil, err
		}
		if number == nil {
			return nil, errWANotStopped
		}
		if err := waNumberAudits(r, tx, widen, id, *number, "start", map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID}); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.forgetWA()
			s.background(r.Context(), "a WhatsApp number that works again", func(ctx context.Context) {
				s.tellOwnersGood(ctx, id, "You can use your own WhatsApp number again", "Taskiem has switched it on. If you disconnected it, connect it again in Channels.", "/channels")
			})
		}, nil
	}}

// --- the shared number's message templates ---

type opsTemplateList struct {
	// Tracked is that Taskiem knows the number's account at Meta; without
	// it every template is sent as it is, and nothing can be submitted.
	Tracked   bool                      `json:"tracked"`
	WhatsApp  bool                      `json:"whatsapp"`
	Templates []whatsapp.TemplateStatus `json:"templates"`
}

func (s *Server) opsTemplateList(ctx context.Context) (opsTemplateList, error) {
	v := opsTemplateList{Templates: []whatsapp.TemplateStatus{}}
	if s.WhatsApp == nil {
		return v, nil
	}
	v.WhatsApp, v.Tracked = true, s.WhatsApp.WABA != ""
	list, err := s.WhatsApp.TemplateStatuses(ctx)
	if list != nil {
		v.Templates = list
	}
	return v, err
}

// opsTemplates is GET /v1/ops/health/templates.
func (s *Server) opsTemplates(w http.ResponseWriter, r *http.Request) {
	v, err := s.opsTemplateList(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// opsTemplatesCheck is POST /v1/ops/health/templates/check: asks Meta now,
// as Taskiem does by itself every hour. It changes nothing at Meta.
func (s *Server) opsTemplatesCheck(w http.ResponseWriter, r *http.Request) {
	if s.WhatsApp == nil {
		s.opsDataFail(w, r, refuse("WhatsApp is not set up on this Taskiem"))
		return
	}
	if _, err := s.WhatsApp.CheckTemplates(r.Context()); err != nil {
		s.opsMetaFail(w, r, err)
		return
	}
	s.opsTemplates(w, r)
}

// opsTemplateSubmit is POST /v1/ops/health/templates/{name}/submit {reason}:
// sends one to Meta for approval, or with "all" each not sent yet.
func (s *Server) opsTemplateSubmit(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	reason, ok := s.opsReasonFor(w, r, "ops.template.submit", name)
	if !ok {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	v, err := s.opsTemplateList(ctx)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !v.Tracked {
		s.opsDataFail(w, r, refuse("Taskiem does not know the WhatsApp number's account at Meta, so nothing can be submitted: set TASKIEM_WHATSAPP_WABA_ID on the server"))
		return
	}
	var names []string
	known := name == "all"
	for _, t := range v.Templates {
		if name != "all" && t.Name != name {
			continue
		}
		known = true
		if t.Status == whatsapp.TemplateNotSubmitted {
			names = append(names, t.Name)
		}
	}
	switch {
	case !known:
		writeErr(w, http.StatusNotFound, "there is no such template")
		return
	case len(names) == 0 && name == "all":
		s.opsDataFail(w, r, refuse("every template has been submitted already"))
		return
	case len(names) == 0:
		s.opsDataFail(w, r, refuse("Meta has this template already, and takes no second one of its name: change it in WhatsApp Manager"))
		return
	}
	var sent []string
	var failed error
names:
	for _, n := range names {
		_, err := s.WhatsApp.SubmitTemplate(ctx, n)
		var ge *whatsapp.GraphError
		switch {
		case err == nil:
			sent = append(sent, n)
			continue
		case failed == nil:
			failed = fmt.Errorf("%s: %w", n, err)
		}
		if !errors.As(err, &ge) || whatsapp.Fault(err) {
			break names // the next would fare no better
		}
	}
	if len(sent) > 0 {
		// Meta has them, whoever has gone away meanwhile.
		if err := s.opsTx(r.WithContext(context.WithoutCancel(ctx)), func(tx pgx.Tx, _ func(uuid.UUID) error) error {
			return ops.AuditTx(ctx, tx, o.Actor(), "ops.template.submit", name, map[string]any{"reason": reason, "templates": sent})
		}); err != nil {
			s.opsDBFail(w, r, err)
			return
		}
	}
	if failed != nil && len(sent) > 0 {
		s.Logger.Warn("whatsapp: templates", "err", failed)
		s.opsDataFail(w, r, refuse("%d of %d are submitted, and the others were not. The first that failed is %s", len(sent), len(names), metaWords(failed)))
		return
	}
	if failed != nil {
		s.opsMetaFail(w, r, failed)
		return
	}
	s.opsTemplates(w, r)
}

// metaWords is what Meta answered, without what surrounds it.
func metaWords(err error) string {
	name, _, _ := strings.Cut(err.Error(), ":")
	var ge *whatsapp.GraphError
	if errors.As(err, &ge) {
		return name + ": " + ge.Message
	}
	return name + ": Meta did not answer"
}

// opsMetaFail says what Meta answered.
func (s *Server) opsMetaFail(w http.ResponseWriter, r *http.Request, err error) {
	var ge *whatsapp.GraphError
	switch {
	case errors.Is(err, whatsapp.ErrNoWABA):
		s.opsDataFail(w, r, refuse("Taskiem does not know the WhatsApp number's account at Meta: set TASKIEM_WHATSAPP_WABA_ID on the server"))
	case errors.Is(err, whatsapp.ErrNoHost):
		s.opsDataFail(w, r, refuse("this Taskiem has no public address for the template's button: set TASKIEM_PUBLIC_URL and the form host on the server"))
	case errors.As(err, &ge):
		s.Logger.Warn("whatsapp: templates", "err", err)
		s.opsDataFail(w, r, refuse("Meta refused: %s", ge.Message))
	default:
		s.Logger.Warn("whatsapp: templates", "err", err)
		writeErr(w, http.StatusBadGateway, "Meta did not answer. Try again in a while.")
	}
}

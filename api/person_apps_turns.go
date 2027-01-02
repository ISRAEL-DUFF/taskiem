package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// Business apps, a two-way line (docs/spec/business-apps.md §9.2, §9.4 and
// §10.3; docs/contracts/app-v1.md, "More than one turn"): a company's
// system asks one more thing, asks for its own PIN, answers later, or has
// the person bring the account they have there. Each time the person adds
// something the same command is asked again, as its next turn, with a
// number of its own.

// appLinkEvery is how often one person may have a company send a code.
const appLinkEvery = 10 * time.Minute

// appAsked is one more thing a person was asked, and what they said.
type appAsked struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
	Ask   string `json:"ask"`
	Said  string `json:"said"`
}

// appNeeds is what a request waits for from the person: one of them. Kept
// sealed.
type appNeeds struct {
	Ask  *bizapps.Ask       `json:"ask,omitempty"`
	Pin  *bizapps.PinAsk    `json:"pin,omitempty"`
	Link bool               `json:"link,omitempty"`
	Code *bizapps.LinkReply `json:"code,omitempty"`
	// Then is the request asked again once the account is here.
	Then *uuid.UUID `json:"then,omitempty"`
	// Run is the number of what a workflow asks: the answer wakes it
	// (person_apps_steps.go).
	Run *uuid.UUID `json:"run,omitempty"`
}

// appAskOut is a question on a card.
type appAskOut struct {
	Text    string              `json:"text"`
	Name    string              `json:"name"`
	Choices []bizapps.AskChoice `json:"choices,omitempty"`
	Form    map[string]any      `json:"form,omitempty"`
}

func (a *appAskOut) inWords() []string {
	if a == nil {
		return nil
	}
	out := []string{a.Text}
	for _, c := range a.Choices {
		out = append(out, "- "+c.Label)
	}
	return append(out, "Update Taskiem to answer.")
}

// appPinOut is what the phone needs to ask for a company's PIN and lock it:
// the company's key, and the number of the turn it will go with.
type appPinOut struct {
	For       string          `json:"for,omitempty"`
	Pairs     []bizapps.Pair  `json:"pairs,omitempty"`
	Digits    int             `json:"digits"`
	Key       bizapps.PinKey  `json:"key"`
	KeyID     string          `json:"key_id"`
	Request   string          `json:"request"`
	Wrong     bool            `json:"wrong,omitempty"`
	TriesLeft *int            `json:"tries_left,omitempty"`
	Forgot    *bizapps.Forgot `json:"forgot,omitempty"`
}

// appCodeOut is what the sheet for a company's code says.
type appCodeOut struct {
	SentTo    string         `json:"sent_to,omitempty"`
	Digits    int            `json:"digits"`
	Pairs     []bizapps.Pair `json:"pairs,omitempty"`
	Wrong     bool           `json:"wrong,omitempty"`
	TriesLeft *int           `json:"tries_left,omitempty"`
}

// appCardTurn is where a request stands, for its cards: how often it was
// sent for real, and the turn since.
func appCardTurn(tries, turn int) int { return tries*1000 + max(turn, 1) }

// said is everything the person gave, on the form and on the way.
func (j *appJob) said() map[string]any {
	in := map[string]any{}
	maps.Copy(in, j.input)
	for _, a := range j.asked {
		in[a.Name] = a.Value
	}
	return in
}

func askedPairs(asked []appAsked) []bizapps.Pair {
	var out []bizapps.Pair
	for _, a := range asked {
		out = append(out, bizapps.Pair{Label: a.Ask, Value: a.Said})
	}
	return out
}

// openSealed opens a sealed value into out; false when it is gone.
func (s *Server) openSealed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env map[string]any, out any) bool {
	v := s.openAppBody(ctx, tx, tenant, env)
	if v == nil {
		return false
	}
	raw, _ := json.Marshal(v)
	return json.Unmarshal(raw, out) == nil
}

// appAskedSealed is what is kept, sealed, of what a person added on the way.
type appAskedSealed struct {
	Asked  []appAsked        `json:"asked"`
	Labels map[string]string `json:"labels,omitempty"`
	Count  int               `json:"count,omitempty"`
}

// openAppAsked puts on the job what the person added on the way.
func (s *Server) openAppAsked(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env map[string]any, j *appJob) {
	var out appAskedSealed
	s.openSealed(ctx, tx, tenant, env, &out)
	j.asked, j.labels, j.asks = out.Asked, out.Labels, max(out.Count, len(out.Asked))
}

// appTurnTooMany says why a reply that goes on may not; "" when it may.
func appTurnTooMany(j *appJob, r bizapps.Reply) string {
	switch {
	case r.Ask != nil && j.asks >= bizapps.MaxAsks:
		return fmt.Sprintf("it asked for more than %d things; put what a command always needs on its form", bizapps.MaxAsks)
	case r.Wait == nil && j.turn >= bizapps.MaxTurns:
		return fmt.Sprintf("it went on for more than %d turns", bizapps.MaxTurns)
	}
	return ""
}

// needApp keeps what a company's system needs before it can answer, and
// draws it.
func (s *Server) needApp(ctx context.Context, a *personApp, j *appJob, res bizapps.Result, card appCard) (appCard, error) {
	if res.Reply.Pay != nil {
		return s.askToPay(ctx, a, j, res, card)
	}
	if res.Reply.Agree != nil {
		return s.askToAgree(ctx, a, j, *res.Reply.Agree, res.Took, card)
	}
	r, state := res.Reply, "needs"
	need := appNeeds{Ask: r.Ask, Pin: r.Pin, Link: r.Link}
	var until *time.Time
	j.turn = max(j.turn, 1)
	card.State, card.Turn = "needs", appCardTurn(j.tries, j.turn)
	switch {
	case r.Wait != nil:
		at := r.Wait.Until(time.Now()).UTC()
		state, until = "waiting", &at
		card.View, card.State, card.Turn, card.Note, card.Stop, card.Until, card.Help = "waiting", "waiting", 0, r.Wait.Text, r.Wait.Stop, until, &a.Doc.Help
	case r.Ask != nil:
		card.View, card.Ask = "ask", &appAskOut{Text: r.Ask.Text, Name: r.Ask.Field.Name, Choices: r.Ask.Field.Choices, Form: r.Ask.Field.Form()}
	case r.Pin != nil:
		card.View, card.Pin = "pin", a.pinOut(j, r.Pin)
	default:
		card.View = "link"
	}
	err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error { return s.keepNeedTx(ctx, tx, a.Tenant, j, state, need, until, res.Took) })
	return card, err
}

func (s *Server) keepNeedTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, j *appJob, state string, need appNeeds, until *time.Time, took time.Duration) error {
	body, err := s.sealAppBody(ctx, tx, tenant, j.cust.ID, need)
	if err != nil {
		return err
	}
	// The app removed meanwhile: nobody waits for it.
	_, err = tx.Exec(ctx, `UPDATE app_requests r SET state = CASE WHEN g.gone THEN 'cancelled' ELSE $2 END, needs = CASE WHEN NOT g.gone THEN $3::jsonb END, needs_at = now(), wait_until = $4, turn = $5, took_ms = $6, trouble = NULL, why = NULL,
			ended_at = CASE WHEN g.gone THEN now() END
		FROM (SELECT r.person_id IS NULL OR EXISTS (SELECT 1 FROM app_customers c WHERE c.tenant_id = r.tenant_id AND c.customer_id = r.customer_id AND c.removed_at IS NOT NULL) AS gone FROM app_requests r WHERE r.id = $1) g
		WHERE r.id = $1 AND r.state <> 'cancelled'`,
		j.id, state, body, until, max(j.turn, 1), took.Milliseconds())
	return err
}

// pinOut is the screen for the company's own PIN. What it is for is said
// again after a wrong one, though the company's system says only that.
func (a *personApp) pinOut(j *appJob, p *bizapps.PinAsk) *appPinOut {
	out := &appPinOut{For: p.For, Pairs: p.Pairs, Digits: a.Doc.Pin.Digits, Key: a.Doc.Pin.Key, KeyID: a.Doc.Pin.Key.ID(), Forgot: a.Doc.Pin.Forgot,
		Request: bizapps.TurnID(j.id, false, max(j.turn, 1)+1), Wrong: p.Error != "", TriesLeft: p.TriesLeft}
	if len(out.Pairs) == 0 {
		out.Pairs = append(appPairs(j.fields, j.input, j.labels), askedPairs(j.asked)...)
	}
	return out
}

// resumeApp goes on with a request that needed something: give checks what
// the person gave and puts it on the job.
func (s *Server) resumeApp(ctx context.Context, who appWho, id string, give func(a *personApp, j *appJob, n appNeeds) error) (appCard, error) {
	req, a, err := s.myAppRequest(ctx, who.person, id)
	if err != nil {
		return appCard{}, err
	}
	card := newAppCard(a)
	if a.Status != "live" {
		return s.offApp(ctx, who.person, a, card), nil
	}
	if !s.appUseAllowed(who, a) {
		return card, errAppBusy
	}
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		return card, err
	}
	j := &appJob{id: req}
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.use", map[string]any{"reads": "true"}, func(tx pgx.Tx) error {
		var state, command string
		var version int
		var in, needs, asked map[string]any
		if err := tx.QueryRow(ctx, `SELECT `+appStateNow+`, command, version, tries, turn, reads, input, needs, asked FROM app_requests WHERE id = $1 AND person_id = $2 AND kind = 'command' FOR UPDATE`, req, who.person).
			Scan(&state, &command, &version, &j.tries, &j.turn, &j.reads, &in, &needs, &asked); err != nil {
			return err
		}
		c, ok := a.Doc.Command(command)
		card.Command, card.Title, card.Request, card.Reads = command, c.Label(), &req, j.reads
		switch {
		case state == "expired":
			return customerSendErr{http.StatusConflict, "That waited too long. Ask again."}
		case state != "needs":
			return customerSendErr{http.StatusConflict, "That was answered already."}
		case !ok || version != a.Version:
			// Nothing was done yet: a company asks before it does.
			return customerSendErr{http.StatusConflict, a.Doc.Name + " changed since. Ask again."}
		}
		var need appNeeds
		values, _ := s.openAppBody(ctx, tx, a.Tenant, in).(map[string]any)
		if values == nil || !s.openSealed(ctx, tx, a.Tenant, needs, &need) {
			return errAppRequestGone
		}
		reads := j.reads
		j.cmd, j.input, j.needed = c, values, needs
		s.openAppAsked(ctx, tx, a.Tenant, asked, j)
		if err := s.appFormTx(ctx, tx, a, j); errors.Is(err, errAppCommandGone) || err == nil && len(j.probs) > 0 {
			return customerSendErr{http.StatusConflict, a.Doc.Name + " changed since. Ask again."}
		} else if err != nil {
			return err
		}
		j.reads = reads
		if err := give(a, j, need); err != nil {
			return err
		}
		var err error
		if j.cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		if j.conn, err = loadAppConn(ctx, tx, a.Tenant); err != nil {
			return err
		}
		body, err := s.sealAppBody(ctx, tx, a.Tenant, j.cust.ID, appAskedSealed{Asked: nonNil(j.asked), Labels: j.labels, Count: j.asks})
		if err != nil {
			return err
		}
		j.turn++
		_, err = tx.Exec(ctx, `UPDATE app_requests SET state = 'working', needs = NULL, asked = $2, turn = $3, ended_at = now() WHERE id = $1`, req, body, j.turn)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return card, errAppRequestGone
	}
	if err != nil {
		return card, err
	}
	card.Values = j.input
	if j.stepAsk != nil {
		return s.resumeAppRun(ctx, a, j, card)
	}
	if !j.reads && j.tries == 0 {
		return s.previewApp(ctx, a, j, card)
	}
	card.State = "working"
	res, trouble, err := s.callApp(ctx, a, j, false)
	if err != nil {
		return card, err
	}
	return s.settleApp(ctx, a, j, res, trouble, card)
}

// answerAppRequest is POST /v1/me/app-requests/{id}/answer {value}: the one
// more thing the company's system asked for.
func (s *Server) answerAppRequest(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	var req struct {
		Value any `json:"value"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	card, err := s.answerApp(r.Context(), who, chi.URLParam(r, "id"), req.Value)
	s.saidApp(w, r, who, card, err)
}

func (s *Server) answerApp(ctx context.Context, who appWho, id string, value any) (appCard, error) {
	return s.resumeApp(ctx, who, id, func(_ *personApp, j *appJob, n appNeeds) error {
		if n.Ask == nil {
			return customerSendErr{http.StatusConflict, "It does not ask that now."}
		}
		if probs := n.Ask.Field.Problems(value); len(probs) > 0 {
			return customerSendErr{http.StatusUnprocessableEntity, strings.Join(probs, " ")}
		}
		j.asked = append(slices.DeleteFunc(j.asked, func(x appAsked) bool { return x.Name == n.Ask.Field.Name }),
			appAsked{Name: n.Ask.Field.Name, Value: value, Ask: n.Ask.Text, Said: cutRunes(n.Ask.Field.Said(value), 200)})
		j.asks++
		return nil
	})
}

// pinAppRequest is POST /v1/me/app-requests/{id}/pin {pin}: the company's
// own PIN, locked on the phone with the company's key for this turn alone.
// Taskiem cannot open it: it checks that it is locked, and for whom, and
// passes it on. It is written nowhere.
func (s *Server) pinAppRequest(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	var req struct {
		Pin string `json:"pin"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	card, err := s.pinApp(r.Context(), who, chi.URLParam(r, "id"), func(bizapps.PinKey, string) (string, error) { return req.Pin, nil })
	s.saidApp(w, r, who, card, err)
}

// pinApp goes on with a request that asked for the company's PIN. lock
// gives the PIN locked with the company's key for the request's number: a
// phone has locked it already; what was typed in WhatsApp's form is locked
// here, as it comes.
func (s *Server) pinApp(ctx context.Context, who appWho, id string, lock func(key bizapps.PinKey, number string) (string, error)) (appCard, error) {
	return s.resumeApp(ctx, who, id, func(a *personApp, j *appJob, n appNeeds) error {
		if err := pinTheirs(ctx, a); err != nil {
			return err
		}
		if n.Pin == nil || a.Doc.Pin == nil {
			return customerSendErr{http.StatusConflict, "It does not ask for a PIN now."}
		}
		number := bizapps.TurnID(j.id, false, j.turn+1)
		if n.Run != nil {
			number, j.stepAsk = bizapps.RequestID(*n.Run, false), n.Run
		}
		locked, err := lock(a.Doc.Pin.Key, number)
		if err != nil || bizapps.CheckPIN(locked, a.Doc.Pin.Key, number) != nil {
			return customerSendErr{http.StatusUnprocessableEntity, "That was not locked for " + a.Doc.Name + ". Enter your " + a.Doc.Name + " PIN again."}
		}
		j.pin = locked
		return nil
	})
}

// --- an account they already have ---

// appTie is the company's own number for a person, with the phone number
// they had when they brought it.
type appTie struct {
	Account string `json:"account"`
	Phone   string `json:"phone"`
}

// appTieTx is the company's own number for the person: "" when they brought
// none, or have another phone number now (numbers are given out again), or
// had their account recovered since; then the company is told, once.
func (s *Server) appTieTx(ctx context.Context, tx pgx.Tx, who appWho, a *personApp, cust bizapps.Customer, phone string) (string, error) {
	var env map[string]any
	var recovered bool
	if err := tx.QueryRow(ctx, `SELECT account, COALESCE(taskiem_person_recovered_at($1) > linked_at, false) FROM app_customers WHERE person_id = $1 AND tenant_id = $2`, who.person, a.Tenant).Scan(&env, &recovered); errors.Is(err, pgx.ErrNoRows) || err == nil && env == nil {
		return "", nil
	} else if err != nil {
		return "", err
	}
	var tie appTie
	if s.openSealed(ctx, tx, a.Tenant, env, &tie) && tie.Phone == phone && !recovered {
		return tie.Account, nil
	}
	if tag, err := tx.Exec(ctx, `UPDATE app_customers SET account = NULL, linked_at = NULL WHERE person_id = $1 AND tenant_id = $2 AND account IS NOT NULL`, who.person, a.Tenant); err != nil || tag.RowsAffected() == 0 {
		return "", err // let go by another request, which tells it
	}
	conn, err := loadAppConn(ctx, tx, a.Tenant)
	if err != nil {
		return "", err
	}
	s.tellApp(ctx, who.person, a, conn, bizapps.KindUnlinked, bizapps.Customer{ID: cust.ID, Account: tie.Account, Language: cust.Language})
	return "", nil
}

// linkMyApp is POST /v1/me/apps/{handle}/link {request}: the company's
// system finds the account this person has there and sends its own code to
// where it reaches them. request is the one it did not know them for,
// asked again when the account is here.
func (s *Server) linkMyApp(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	var req struct {
		Request *uuid.UUID `json:"request"`
	}
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	a, err := s.myAppOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	card, err := s.startAppLink(r.Context(), who, a, req.Request)
	s.saidApp(w, r, who, card, err)
}

func (s *Server) startAppLink(ctx context.Context, who appWho, a *personApp, then *uuid.UUID) (appCard, error) {
	card := newAppCard(a)
	switch {
	case a.Status != "live":
		return s.offApp(ctx, who.person, a, card), nil
	case pinTheirs(ctx, a) != nil:
		return card, pinTheirs(ctx, a)
	case !a.Doc.Accounts:
		return card, customerSendErr{http.StatusConflict, a.Doc.Name + " has no accounts to bring here."}
	case !s.limiter("app-link:"+who.person.String()+"/"+a.Tenant.String(), appLinkEvery, 4).Allow():
		return card, customerSendErr{http.StatusTooManyRequests, "Too many codes just now. Wait a few minutes."}
	}
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		return card, err
	}
	j := &appJob{id: uuid.Must(uuid.NewV7()), turn: 1}
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.use", map[string]any{"reads": "true"}, func(tx pgx.Tx) error {
		if then != nil {
			if err := s.linkFromTx(ctx, tx, who, a, *then, j); err != nil {
				return err
			}
		}
		var err error
		if j.cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		if j.conn, err = loadAppConn(ctx, tx, a.Tenant); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, command, state, reads, asked_by) VALUES ($1, $2, $3, $4, $5, 'link', $6, 'working', true, $7)`,
			j.id, a.Tenant, who.person, j.cust.ID, a.Version, j.cmd.Name, uuidOrNil(who.by))
		return err
	})
	if err != nil {
		return card, err
	}
	return s.linkTurn(ctx, who, a, j, then, bizapps.LinkStep{Step: bizapps.LinkStart}, nil, card)
}

// linkFromTx reads the request the company did not know the person for: what
// they gave in it may be what finds their account.
func (s *Server) linkFromTx(ctx context.Context, tx pgx.Tx, who appWho, a *personApp, id uuid.UUID, j *appJob) error {
	var command string
	var in, asked map[string]any
	err := tx.QueryRow(ctx, `SELECT command, input, asked FROM app_requests WHERE id = $1 AND person_id = $2 AND tenant_id = $3 AND kind = 'command'`, id, who.person, a.Tenant).Scan(&command, &in, &asked)
	if errors.Is(err, pgx.ErrNoRows) {
		return errAppRequestGone
	} else if err != nil {
		return err
	}
	j.cmd, _ = a.Doc.Command(command)
	j.input, _ = s.openAppBody(ctx, tx, a.Tenant, in).(map[string]any)
	s.openAppAsked(ctx, tx, a.Tenant, asked, j)
	return nil
}

// linkTurn sends one step of bringing an account and draws what came. was
// is what the sheet said before, to say again beside a wrong code.
func (s *Server) linkTurn(ctx context.Context, who appWho, a *personApp, j *appJob, then *uuid.UUID, step bizapps.LinkStep, was *bizapps.LinkReply, card appCard) (appCard, error) {
	card.Request, card.Reads, card.Title = &j.id, true, "Your "+a.Doc.Name+" account"
	j.reads = true
	q := bizapps.Request{Kind: bizapps.KindLink, Command: j.cmd.Name, Input: j.said(), Customer: j.cust, Channel: "app", Mode: bizapps.ModeLive, Link: &step}
	if j.turn > 1 {
		q.Turn, q.First = j.turn, bizapps.RequestID(j.id, false)
	}
	// Not asked twice by itself: a second code would undo the first.
	res, t, err := s.sendApp(ctx, a, j.conn, bizapps.Call{ID: bizapps.TurnID(j.id, false, j.turn), Timeout: bizapps.CommandTimeout, Request: q}, false)
	if err != nil {
		return card, err
	}
	l := res.Reply.Linked
	if t == nil && l != nil && l.Account == "" && j.turn >= bizapps.MaxTurns {
		t = &bizapps.Trouble{Kind: bizapps.Nonsense, Why: fmt.Sprintf("a code was tried %d times; answer sorry when there are none left", bizapps.MaxTurns-1)}
	}
	if t == nil && l != nil && l.Error != "" && was == nil {
		t = &bizapps.Trouble{Kind: bizapps.Nonsense, Why: "it said a code was wrong before there was one"}
	}
	if t != nil || l == nil {
		return s.settleApp(ctx, a, j, res, t, card)
	}
	ctx = context.WithoutCancel(ctx)
	if l.Account != "" {
		return s.keepAppTie(ctx, who, a, j, then, l.Account, res, card)
	}
	show := *l
	if l.Error != "" {
		show = *was
		show.Error, show.TriesLeft = l.Error, l.TriesLeft
	}
	card.View, card.State, card.Turn = "code", "needs", appCardTurn(0, j.turn)
	card.Code = &appCodeOut{SentTo: show.SentTo, Digits: show.Digits, Pairs: show.Pairs, Wrong: show.Error != "", TriesLeft: show.TriesLeft}
	err = s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		return s.keepNeedTx(ctx, tx, a.Tenant, j, "needs", appNeeds{Code: &show, Then: then}, nil, res.Took)
	})
	return card, err
}

// keepAppTie keeps the company's own number for the person, and goes back
// to what they first asked.
func (s *Server) keepAppTie(ctx context.Context, who appWho, a *personApp, j *appJob, then *uuid.UUID, account string, res bizapps.Result, card appCard) (appCard, error) {
	reply := bizapps.Reply{Answer: &bizapps.Answer{Type: bizapps.TypeText, Text: "Your " + a.Doc.Name + " account is here now."}}
	again := false
	err := s.appDoorTx(ctx, who.person, a.Tenant, "app.use", map[string]any{"customer": j.cust.ID, "linked": "true"}, func(tx pgx.Tx) error {
		var phone *string
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_phone_of($1)`, who.person).Scan(&phone); err != nil {
			return err
		}
		env, err := s.sealAppBody(ctx, tx, a.Tenant, j.cust.ID, appTie{Account: account, Phone: strOr(phone)})
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_customers SET account = $3, linked_at = now() WHERE person_id = $1 AND tenant_id = $2`, who.person, a.Tenant, env); err != nil {
			return err
		}
		if then != nil {
			// The one it did not know them for is over: nothing was done.
			tag, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'cancelled', needs = NULL, ended_at = now() WHERE id = $1 AND person_id = $2 AND state = 'needs'`, *then, who.person)
			if err != nil {
				return err
			}
			again = tag.RowsAffected() > 0
			if again {
				if err := s.linkFromTx(ctx, tx, who, a, *then, j); err != nil {
					return err
				}
			}
		}
		return s.keepAppAnswer(ctx, tx, a.Tenant, j, "done", reply, nil, res.Took)
	})
	if err != nil {
		return card, err
	}
	if again && j.cmd.Name != "" {
		return s.askApp(ctx, who, a, j.cmd.Name, j.input)
	}
	card.State = ""
	card.reply(reply)
	return card, nil
}

// codeAppRequest is POST /v1/me/app-requests/{id}/code {code}: the code the
// company sent, typed in Taskiem's sheet and passed on, kept nowhere.
func (s *Server) codeAppRequest(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	card, err := s.codeApp(r.Context(), who, chi.URLParam(r, "id"), strings.TrimSpace(req.Code))
	s.saidApp(w, r, who, card, err)
}

func (s *Server) codeApp(ctx context.Context, who appWho, id, code string) (appCard, error) {
	req, a, err := s.myAppRequest(ctx, who.person, id)
	if err != nil {
		return appCard{}, err
	}
	card := newAppCard(a)
	switch {
	case a.Status != "live":
		return s.offApp(ctx, who.person, a, card), nil
	case pinTheirs(ctx, a) != nil:
		return card, pinTheirs(ctx, a)
	case !bizapps.GoodCode(code):
		return card, customerSendErr{http.StatusUnprocessableEntity, "Type the code " + a.Doc.Name + " sent you."}
	case !s.appUseAllowed(who, a):
		return card, errAppBusy
	}
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		return card, err
	}
	j := &appJob{id: req}
	var need appNeeds
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.use", map[string]any{"reads": "true"}, func(tx pgx.Tx) error {
		var state string
		var env map[string]any
		if err := tx.QueryRow(ctx, `SELECT `+appStateNow+`, turn, needs FROM app_requests WHERE id = $1 AND person_id = $2 AND kind = 'link' FOR UPDATE`, req, who.person).Scan(&state, &j.turn, &env); err != nil {
			return err
		}
		switch {
		case state == "expired":
			return customerSendErr{http.StatusConflict, "That code waited too long. Ask for another."}
		case state != "needs":
			return customerSendErr{http.StatusConflict, "That was answered already."}
		case !s.openSealed(ctx, tx, a.Tenant, env, &need) || need.Code == nil:
			return errAppRequestGone
		}
		if need.Then != nil {
			if err := s.linkFromTx(ctx, tx, who, a, *need.Then, j); err != nil {
				return err
			}
		}
		var err error
		if j.cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		if j.conn, err = loadAppConn(ctx, tx, a.Tenant); err != nil {
			return err
		}
		j.turn++
		_, err = tx.Exec(ctx, `UPDATE app_requests SET state = 'working', turn = $2, ended_at = now() WHERE id = $1`, req, j.turn)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return card, errAppRequestGone
	}
	if err != nil {
		return card, err
	}
	return s.linkTurn(ctx, who, a, j, need.Then, bizapps.LinkStep{Step: bizapps.LinkCode, Code: code}, need.Code, card)
}

// --- an answer that comes later ---

// stopApp gives up on an answer that was to come later. The company is
// asked first: a rider already on the way is not stopped by saying so here.
func (s *Server) stopApp(ctx context.Context, who appWho, a *personApp, req uuid.UUID) error {
	var cust bizapps.Customer
	var conn *appConnRow
	var command string
	var turn int
	var reads bool
	if err := s.appDoorTx(ctx, who.person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT command, turn, reads FROM app_requests WHERE id = $1`, req).Scan(&command, &turn, &reads); err != nil {
			return err
		}
		var err error
		if cust.ID, err = s.Vault.CustomerID(ctx, tx, a.Tenant, who.person); err != nil {
			return err
		}
		cust.Language = string(who.lang)
		conn, err = loadAppConn(ctx, tx, a.Tenant)
		return err
	}); err != nil {
		return err
	}
	id := uuid.Must(uuid.NewV7())
	res, t, err := s.sendApp(ctx, a, conn, bizapps.Call{ID: bizapps.RequestID(id, false), Timeout: bizapps.CommandTimeout,
		Request: bizapps.Request{Kind: bizapps.KindStopped, Command: command, First: bizapps.TurnID(req, false, turn), Customer: cust, Channel: "app", Mode: bizapps.ModeLive}}, true)
	if err == nil && conn != nil {
		// The company sees it in its Activity, as all that is sent to it.
		if err := s.tenantTx(context.WithoutCancel(ctx), a.Tenant, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, command, state, reads, tries) VALUES ($1, $2, $3, $4, $5, $6, $7, 'working', true, 1)`,
				id, a.Tenant, who.person, cust.ID, a.Version, bizapps.KindStopped, command); err != nil {
				return err
			}
			end := "done"
			if t != nil {
				end = "trouble"
			} else if res.Reply.Sorry != nil {
				end = "sorry"
			}
			return s.keepAppAnswer(ctx, tx, a.Tenant, &appJob{id: id, cust: cust}, end, res.Reply, t, res.Took)
		}); err != nil {
			s.Logger.Warn("apps: keeping that a person stopped waiting", "err", err)
		}
	}
	switch {
	case err != nil:
		return err
	case t != nil && !reads:
		return customerSendErr{http.StatusConflict, a.Doc.Name + " did not answer, so it may still be doing this. Try again, or ask " + a.Doc.Name + " itself."}
	case t == nil && res.Reply.Sorry != nil:
		return customerSendErr{http.StatusConflict, a.Doc.Name + ": " + res.Reply.Sorry.Text}
	}
	return s.tenantTx(context.WithoutCancel(ctx), a.Tenant, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'cancelled', needs = NULL, ended_at = now() WHERE id = $1 AND state = 'waiting'`, req)
		if err == nil && tag.RowsAffected() == 0 {
			return customerSendErr{http.StatusConflict, a.Doc.Name + " answered just now."}
		}
		return err
	})
}

// answerAppLater is POST /v1/app/answers/{request}, from the company's own
// system: the answer it said would come. The same one twice is once.
func (s *Server) answerAppLater(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, bizapps.MaxResponse))
	if err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "An answer is at most 64 KB.")
		return
	}
	id, ok := bizapps.ParseRequestID(chi.URLParam(r, "request"))
	if !ok {
		writeErr(w, http.StatusNotFound, "No request of yours has that number.")
		return
	}
	var a personApp
	var person, space *uuid.UUID
	var who appWho
	card, fresh, paid, soon := appCard{}, false, false, false
	err = s.tx(r, func(tx pgx.Tx) error {
		var whose string
		if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT customer_id FROM app_requests WHERE id = $1 AND tenant_id = $2), '')`, id, tenant).Scan(&whose); err != nil {
			return err
		}
		v, err := liveAppTx(ctx, tx, tenant, whose)
		if err != nil {
			return err
		}
		a = *v
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_payments WHERE request_id = $1 AND tenant_id = $2 AND state = 'paid')`, id, tenant).Scan(&paid); err != nil {
			return err
		}
		// Of a stopped app, only that it has a payment is heard.
		if a.Status == "stopped" && !paid {
			return customerSendErr{http.StatusConflict, "Taskiem stopped your app, so nothing of it is shown."}
		}
		reply, err := bizapps.ReadReply(raw, a.Doc, a.Links)
		if err == nil && (!reply.Ends() || reply.Empty() || reply.Full != nil) {
			err = errors.New("a later answer is an answer or a sorry")
		}
		if err != nil {
			return customerSendErr{http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), "bizapps: ")}
		}
		var state, command, cust string
		var until *time.Time
		var env map[string]any
		var reads, lost bool
		if err := tx.QueryRow(ctx, `SELECT state, command, COALESCE(customer_id, ''), wait_until, answer, person_id, reads, `+appNotShown+`, `+appBeingShown+` FROM app_requests WHERE id = $1 AND tenant_id = $2 AND kind IN ('command', 'repeat') FOR UPDATE`, id, tenant).
			Scan(&state, &command, &cust, &until, &env, &person, &reads, &lost, &soon); err != nil {
			return err
		}
		// Of one that was paid, the card of the payment says it, and the
		// payment is answered for.
		again := false
		switch {
		case paid && state == "paying":
		case state == "cancelled" || person == nil:
			return customerSendErr{http.StatusConflict, "They stopped waiting, or removed your app."}
		case (state == "done" || state == "sorry") && (until != nil || paid):
			if was := s.openAppReply(ctx, tx, tenant, env); was != nil && string(was.Canonical()) == string(reply.Canonical()) {
				if soon = soon && lost && !paid; soon || !lost || paid {
					return nil
				}
				again = true // kept, and never put in their chat
				break
			}
			return customerSendErr{http.StatusConflict, "You answered this one already, and not the same way."}
		case state != "waiting":
			return customerSendErr{http.StatusConflict, "This request is not waiting for an answer. If you have only just said wait, try again in a few seconds."}
		case time.Since(*until) > appInputKept:
			return customerSendErr{http.StatusConflict, "This was too long ago."}
		}
		c, _ := a.Doc.Command(command)
		if c.Name == "" {
			c.Name = command
		}
		j := &appJob{id: id, cmd: c, cust: bizapps.Customer{ID: cust}}
		end := "done"
		if reply.Sorry != nil {
			end = "sorry"
		}
		soon = false
		if !again {
			if err := s.keepAppAnswer(ctx, tx, tenant, j, end, reply, nil, 0); err != nil {
				return err
			}
		}
		if paid {
			if _, err := tx.Exec(ctx, `UPDATE app_payments SET told_at = now(), why = NULL WHERE request_id = $1 AND tenant_id = $2 AND state = 'paid' AND told_at IS NULL`, id, tenant); err != nil {
				return err
			}
		}
		card = newAppCard(&a)
		card.Command, card.Title, card.Request, card.Reads = command, c.Label(), &id, reads
		card.reply(reply)
		fresh = true
		if err := tx.QueryRow(ctx, `SELECT taskiem_app_request_space($1, $2)`, tenant, id).Scan(&space); err != nil || space == nil {
			return err
		}
		who, err = s.appWhoAsked(ctx, tx, tenant, id, *person, *space)
		return err
	})
	var said customerSendErr
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeErr(w, http.StatusNotFound, "No request of yours has that number.")
		return
	case errors.As(err, &said):
		writeErr(w, said.code, said.msg)
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	if soon {
		notShownYet(w)
		return
	}
	if fresh && paid {
		s.background(ctx, "app answered for a payment", func(ctx context.Context) { s.appHeard(ctx, tenant) })
	}
	if fresh && space != nil {
		var m TaskiemMessage
		if !paid {
			var ok bool
			if m, ok = s.showAppCard(ctx, tenant, who, card); !ok {
				notShownYet(w)
				return
			}
		}
		// Other people see phones: never what it is about.
		s.background(ctx, "app answered", func(ctx context.Context) {
			s.tellAppReaders(ctx, tenant, who, a.Doc.Name+" answered you", a.Handle)
			if who.inside() {
				return // its people read it on Taskiem
			}
			if paid {
				s.chatRequestLater(ctx, who.person, tenant, id, "tg.app.answered")
			} else {
				s.chatLater(ctx, who, tenant, m, "tg.app.answered")
			}
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

// liveAppTx is a business's own app as it answers one of its people now, by
// the id its system knows them by: in the version they have.
func liveAppTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer string) (*personApp, error) {
	a := &personApp{Tenant: tenant}
	var doc []byte
	if err := tx.QueryRow(ctx, `SELECT CASE WHEN b.stopped_at IS NOT NULL THEN 'stopped' ELSE b.status END, b.closes_on, v.version, v.document, v.links FROM business_apps b
		LEFT JOIN app_customers c ON c.tenant_id = b.tenant_id AND c.customer_id = $2
		JOIN business_app_versions v ON v.tenant_id = b.tenant_id AND v.version = taskiem_app_version_of(b.tenant_id, b.live_version, b.some_version, b.some_share, c.person_id) WHERE b.tenant_id = $1`, tenant, customer).
		Scan(&a.Status, &a.ClosesOn, &a.Version, &doc, &a.Links); err != nil {
		return nil, err
	}
	d, err := bizapps.Parse(doc)
	if err != nil {
		return nil, err
	}
	a.Doc, a.Handle = d, d.Handle
	return a, nil
}

package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
)

// Business apps, two smaller things of phase A2 (docs/spec/business-apps.md
// §7.5 and §8.2): the choices of a form that only the company's system
// knows, read as the form is filled in; and a card of an app shared in a
// chat between people.
//
// A shared card is what the company put on a button of its own answer
// (bizapps.Share), sealed in the message as any card there is. Whoever
// presses it asks the app that command as themselves, after adding it: the
// company learns that they did, and nothing of the chat, of who shared it
// or of who else is there.

// --- choices ---

// appChoices is POST /v1/me/apps/{handle}/commands/{command}/choices/{field}
// {input}: what a field may be chosen from, with what is filled in so far.
func (s *Server) appChoices(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Input map[string]any `json:"input"`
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
	got, err := s.choicesOfApp(r.Context(), s.appWhoOf(r), a, chi.URLParam(r, "command"), chi.URLParam(r, "field"), req.Input)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// choicesOfApp asks a company's system what a field may be chosen from.
func (s *Server) choicesOfApp(ctx context.Context, who appWho, a *personApp, command, field string, input map[string]any) (*bizapps.Choices, error) {
	c, ok := a.Doc.Command(command)
	f, live := c.Live()[field]
	switch {
	case a.Status != "live":
		return nil, customerSendErr{http.StatusConflict, a.Doc.Name + " is not answering now."}
	case !ok || !live:
		return nil, customerSendErr{http.StatusConflict, a.Doc.Name + " changed since. Ask again."}
	case !s.appUseAllowed(who, a):
		return nil, errAppBusy
	}
	// Only what the form has, and no more than a form may hold.
	in, fields := map[string]any{}, c.Schema()["properties"].(map[string]any) //nolint:forcetypeassert // it has the field just found
	for k, v := range input {
		if _, has := fields[k]; has && k != f.Field {
			in[k] = v
		}
	}
	if raw, _ := json.Marshal(in); len(raw) > 8<<10 {
		return nil, customerSendErr{http.StatusBadRequest, "The form is too long."}
	}
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		return nil, err
	}
	var cust bizapps.Customer
	var conn *appConnRow
	if err := s.appDoorTx(ctx, who.person, a.Tenant, "app.use", map[string]any{"reads": "true"}, func(tx pgx.Tx) error {
		var err error
		if cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		conn, err = loadAppConn(ctx, tx, a.Tenant)
		return err
	}); err != nil {
		return nil, err
	}
	id := uuid.Must(uuid.NewV7())
	res, t, err := s.sendApp(ctx, a, conn, bizapps.Call{ID: bizapps.RequestID(id, false), Timeout: bizapps.ChoicesTimeout, Request: bizapps.Request{
		Kind: bizapps.KindChoices, Command: c.Name, Input: in, Customer: cust, Channel: "app", Mode: bizapps.ModeLive, Choices: &bizapps.ChoicesAsk{Name: f.List, Field: f.Field}}}, true)
	if err != nil {
		return nil, err
	}
	if t == nil && res.Reply.Empty() {
		t = &bizapps.Trouble{Kind: bizapps.Nonsense, Why: "it answered 204 to a request of kind choices; list them, or answer an empty list with empty"}
	}
	switch {
	case t != nil:
		// Kept for the company to put right: nothing of the person's is in it.
		if err := s.tenantTx(context.WithoutCancel(ctx), a.Tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, command, state, reads, trouble, why, took_ms, tries, ended_at) VALUES ($1, $2, $3, $4, $5, 'choices', $6, 'trouble', true, $7, $8, $9, 1, now())`,
				id, a.Tenant, who.person, cust.ID, a.Version, c.Name, t.Kind, cutRunes(t.Why, 500), res.Took.Milliseconds())
			return err
		}); err != nil {
			s.Logger.Warn("apps: keeping why there were no choices", "err", err)
		}
		return nil, customerSendErr{http.StatusServiceUnavailable, a.Doc.Name + " is not answering now. Try again."}
	case res.Reply.Sorry != nil:
		return nil, customerSendErr{http.StatusConflict, res.Reply.Sorry.Text}
	}
	return res.Reply.Listed, nil
}

// appLabels are the words of what was chosen from a company's own list, for
// the person to read what they said yes to. They come from the person's own
// phone and are shown to nobody else, so they are only cut to size.
func appLabels(c bizapps.Command, input map[string]any, said map[string]string) map[string]string {
	out := map[string]string{}
	for f := range c.Live() {
		if l := strings.Join(strings.Fields(said[f]), " "); l != "" && input[f] != nil {
			out[f] = cutRunes(l, 60)
		}
	}
	return out
}

// --- a card shared in a chat ---

// appShareCard is an app's card in a chat between people. Tenant and the
// values of its buttons are sealed in the message and told to nobody: view
// hides them, and pressing reads them from the message again.
type appShareCard struct {
	Tenant *uuid.UUID    `json:"tenant,omitempty"`
	Handle string        `json:"handle"`
	Name   string        `json:"name"`
	Colour string        `json:"colour,omitempty"`
	Share  bizapps.Share `json:"share"`
	// whole is the card as it was sealed, for the server alone.
	whole *appShareCard
}

// hideAppShare is a card as those in the chat are told it.
func hideAppShare(c *peopleCard) *peopleCard {
	if c == nil || c.App == nil || c.App.whole != nil {
		return c
	}
	out, app := *c, *c.App
	app.whole, app.Tenant, app.Share = c.App, nil, *c.App.Share.Known()
	out.App = &app
	return &out
}

// errAppShareForward: an invitation is its sender's to send again.
var errAppShareForward = customerSendErr{http.StatusConflict, "An app's card is not forwarded: share it from the app in your Taskiem chat."}

// appShareCardOf makes the card behind a Share button of an answer the
// person was given.
func (s *Server) appShareCardOf(ctx context.Context, person uuid.UUID, token string) (*peopleCard, error) {
	b, a, err := s.appButtonOf(ctx, person, token)
	if err != nil {
		return nil, err
	}
	if b.Share == nil {
		return nil, customerSendErr{http.StatusBadRequest, "That is not a card to share."}
	}
	if a.Status != "live" {
		return nil, customerSendErr{http.StatusConflict, a.Doc.Name + " is not answering now, so its card cannot be shared."}
	}
	t := a.Tenant
	return &peopleCard{Type: "app", Title: b.Share.Title, Business: a.Doc.Name,
		App: &appShareCard{Tenant: &t, Handle: a.Handle, Name: a.Doc.Name, Colour: a.Doc.Colour, Share: *b.Share}}, nil
}

// appButtonOf is the button behind a token, of an answer the person was
// given: with a command, or a card to share.
func (s *Server) appButtonOf(ctx context.Context, person uuid.UUID, token string) (*bizapps.Button, *personApp, error) {
	id, n, ok := strings.Cut(token, ".")
	at, err := strconv.Atoi(n)
	if !ok || err != nil {
		return nil, nil, errAppRequestGone
	}
	req, a, err := s.myAppRequest(ctx, person, id)
	if err != nil {
		return nil, nil, err
	}
	var b *bizapps.Button
	if err := s.appDoorTx(ctx, person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
		var env map[string]any
		if err := tx.QueryRow(ctx, `SELECT answer FROM app_requests WHERE id = $1 AND person_id = $2`, req, person).Scan(&env); err != nil {
			return err
		}
		if got := s.openAppReply(ctx, tx, a.Tenant, env); got != nil {
			if bs := got.Buttons(); at >= 0 && at < len(bs) && (bs[at].Command != "" || bs[at].Share != nil) {
				b = bs[at]
			}
		}
		return nil
	}); err != nil {
		return nil, nil, err
	}
	if b == nil {
		return nil, nil, errAppRequestGone
	}
	return b, a, nil
}

// pressAppShare is POST /v1/me/app-shares {chat | group, message, button}:
// a button of an app's card in a chat. The app is asked its command as the
// one who pressed, in their own Taskiem chat; one who has not added it is
// answered with the app, to add first and press again.
func (s *Server) pressAppShare(w http.ResponseWriter, r *http.Request) {
	ctx, who := r.Context(), s.appWhoOf(r)
	var in struct {
		Chat    string `json:"chat"`
		Group   string `json:"group"`
		Message string `json:"message"`
		Button  int    `json:"button"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if (in.Chat == "") == (in.Group == "") {
		writeErr(w, http.StatusBadRequest, "say which chat or group the card is in")
		return
	}
	var card *peopleCard
	var err error
	if in.Group != "" {
		card, err = s.groupCardOf(ctx, who.person, in.Group, in.Message)
	} else {
		card, err = s.peopleCardOf(ctx, who.person, in.Chat, in.Message)
	}
	if err == nil && (card == nil || card.App == nil || card.App.whole == nil || card.App.whole.Tenant == nil) {
		err = errDoorNone
	}
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	c := card.App.whole
	if in.Button < 0 || in.Button >= len(c.Share.Buttons) || c.Share.Buttons[in.Button].Command == "" {
		writeErr(w, http.StatusBadRequest, "That button starts nothing.")
		return
	}
	b := c.Share.Buttons[in.Button]
	apps, err := s.personApps(ctx, who.person)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if i := slices.IndexFunc(apps, func(a personApp) bool { return a.Tenant == *c.Tenant }); i >= 0 {
		out, err := s.askApp(ctx, who, &apps[i], b.Command, b.Input)
		s.saidApp(w, r, who, out, err)
		return
	}
	a, err := s.lookForApp(ctx, who.person, c.Handle)
	if err == nil && a.Tenant != *c.Tenant {
		err = errNoApp // the word is somebody else's now
	}
	var se customerSendErr
	if errors.As(err, &se) && se.code == http.StatusNotFound || err == nil && a.Status != "live" {
		err = customerSendErr{http.StatusConflict, c.Name + " is not on Taskiem now."}
	}
	if err == nil {
		err = a.notForMe(who.space)
	}
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"add": a.out()})
}

// peopleCardOf is a card in the person's copy of a chat, and groupCardOf
// one in a group they are in; errDoorNone when there is none.
func (s *Server) peopleCardOf(ctx context.Context, person uuid.UUID, chat, message string) (*peopleCard, error) {
	var card *peopleCard
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		c, err := peopleCopyTx(ctx, tx, person, chat, false)
		if err != nil {
			return err
		}
		m, err := ownMessageTx(ctx, tx, person, c, message)
		if err != nil {
			return err
		}
		if m.Kind != "card" || m.Deleted {
			return errDoorNone
		}
		key, err := s.keys().KeyTx(ctx, tx, person, false)
		if err != nil {
			return err
		}
		v, _ := m.view(key, person)
		card = v.Card
		return nil
	})
	if err == nil && card == nil {
		err = errDoorNone
	}
	return card, err
}

func (s *Server) groupCardOf(ctx context.Context, person uuid.UUID, group, message string) (*peopleCard, error) {
	var card *peopleCard
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		g, err := groupTx(ctx, tx, person, group, false)
		if err != nil {
			return err
		}
		m, err := groupMessageTx(ctx, tx, person, g.ID, message)
		if err != nil {
			return err
		}
		if m.kind != "card" || m.deletedAt != nil {
			return errDoorNone
		}
		key, err := s.keys().GroupKeyTx(ctx, tx, g.ID)
		if err != nil {
			return err
		}
		list, err := s.groupMessagesTx(ctx, tx, person, g.ID, key, []groupMsgRow{m})
		if err == nil {
			card = list[0].Card
		}
		return err
	})
	if err == nil && card == nil {
		err = errDoorNone
	}
	return card, err
}

// RetellAppRemovals tells companies that did not hear it that a person
// removed their app, for three days and under the same number.
func (s *Server) RetellAppRemovals(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, request_id, customer_id, language FROM taskiem_app_removals_untold(50)`)
	if err != nil {
		return 0, err
	}
	type gone struct {
		Tenant, Request uuid.UUID
		Customer, Lang  string
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[gone])
	if err != nil {
		return 0, err
	}
	// A few together: a company that is slow holds up nobody else's.
	errs, heard := make([]error, len(list)), make([]bool, len(list))
	lane := make(chan struct{}, 8)
	var all sync.WaitGroup
	for i, g := range list {
		all.Go(func() {
			lane <- struct{}{}
			defer func() { <-lane }()
			heard[i], errs[i] = s.retellAppRemoval(ctx, g.Tenant, g.Request, g.Customer, g.Lang)
		})
	}
	all.Wait()
	n := 0
	for _, h := range heard {
		if h {
			n++
		}
	}
	return n, errors.Join(errs...)
}

func (s *Server) retellAppRemoval(ctx context.Context, tenant, req uuid.UUID, customer, language string) (bool, error) {
	var a *personApp
	var conn *appConnRow
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		// Taken by counting it first, so that two servers do not both tell.
		tag, err := tx.Exec(ctx, `UPDATE app_requests SET tries = tries + 1, ended_at = now() WHERE id = $1 AND kind = 'removed' AND state = 'trouble' AND ended_at < now() - interval '9 minutes'`, req)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		if a, err = liveAppTx(ctx, tx, tenant, customer); err != nil {
			return err
		}
		conn, err = loadAppConn(ctx, tx, tenant)
		return err
	})
	if err != nil || a == nil || conn == nil || a.Doc.Connection == nil || !a.Doc.On.Removed {
		return false, err
	}
	res, t, err := s.sendApp(ctx, a, conn, bizapps.Call{ID: bizapps.RequestID(req, false), Timeout: bizapps.CommandTimeout,
		Request: bizapps.Request{Kind: bizapps.KindRemoved, Customer: bizapps.Customer{ID: customer, Language: cmp.Or(language, "en")}, Channel: "app", Mode: bizapps.ModeLive}}, true)
	if err != nil || t != nil {
		return false, err
	}
	return true, s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'done', trouble = NULL, why = NULL, took_ms = $2, ended_at = now() WHERE id = $1`, req, res.Took.Milliseconds())
		return err
	})
}

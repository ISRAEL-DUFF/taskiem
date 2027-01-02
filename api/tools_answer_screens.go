package api

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A tool's answer in the staff chat, in a business's own chat and in a
// message (docs/spec/workflow-app-screens.md, S4): its steps, people,
// progress and figures as they are, its photo, the longer answer it opens
// to, and its buttons that call or open a page. A phone not updated yet
// does not ask for them (drawsScreens) and is given the plain card. A card
// to share has no place here: the friend it is sent to presses its buttons
// in the business's app.

// answerPicture is an answer's photo as a phone is given it: what it shows,
// and the token that fetches it beside the answer.
type answerPicture struct {
	Token string `json:"token"`
	Words string `json:"words"`
}

// drawsScreens reports whether whoever asks for an answer draws every kind.
func drawsScreens(r *http.Request) bool { return r.URL.Query().Get("draws") == "screens" }

// answerScreens is answerOf for a place that draws every kind.
func (s *Server) answerScreens(ctx context.Context, tenant, id uuid.UUID, may func(startedBy, env string) bool, rows int) (madeAnswer, error) {
	a, err := s.answerAs(ctx, tenant, id, may, rows, false)
	if err != nil {
		return a, err
	}
	return a, s.screens(ctx, tenant, id, &a, rows, wd.ToolForMembers)
}

// customerScreens is customerAnswer for a place that draws every kind.
func (s *Server) customerScreens(ctx context.Context, tenant, run uuid.UUID, actor string, rows int) (madeAnswer, error) {
	a, err := s.customerScreen(ctx, tenant, run, actor, rows)
	if err == nil {
		err = s.screens(ctx, tenant, run, &a, rows, wd.ToolForCustomers)
	}
	a.Note = ""
	return a, err
}

// answerInWords is answerOf for a message: the same, its photo and longer
// answer left out, since a message shows neither.
func (s *Server) answerInWords(ctx context.Context, tenant, id uuid.UUID, may func(startedBy, env string) bool, rows int) (madeAnswer, error) {
	a, err := s.answerAs(ctx, tenant, id, may, rows, false)
	if err != nil {
		return a, err
	}
	a.Photo, a.Full = nil, nil
	return a, s.screens(ctx, tenant, id, &a, rows, wd.ToolForMembers)
}

// customerInWords is answerInWords for the customer who started the run.
func (s *Server) customerInWords(ctx context.Context, tenant, run uuid.UUID, actor string, rows int) (madeAnswer, error) {
	a, err := s.customerScreen(ctx, tenant, run, actor, rows)
	if err == nil {
		a.Photo, a.Full = nil, nil
		err = s.screens(ctx, tenant, run, &a, rows, wd.ToolForCustomers)
	}
	a.Note = ""
	return a, err
}

// screens readies a drawn answer for a place that draws every kind: what
// does not fit is a plain card, what is not the business's own is left out
// (and a member told why), its photos have their tokens and its buttons
// the pictures of the tools they open.
func (s *Server) screens(ctx context.Context, tenant, run uuid.UUID, a *madeAnswer, rows int, audience string) error {
	p, err := s.anyParts(ctx, tenant, *a)
	if err != nil {
		return err
	}
	note := a.fits(p)
	if f := a.Full; f != nil {
		f.Title = cmp.Or(f.Title, a.Title, a.name)
		if f.Held != "" {
			f.Sections = nil
		}
		var kept []madeAnswer
		for i := range f.Sections {
			x := &f.Sections[i]
			x.fits(p)
			if err := s.mintButtonsAt(ctx, tenant, a.env, run, x, rows, audience, "full/"+strconv.Itoa(i)+"/"); err != nil {
				return err
			}
			if x.shows() {
				kept = append(kept, *x)
			}
		}
		if f.Sections = kept; len(kept) == 0 {
			a.Full = nil
		}
	}
	for i, x := range a.pictured() {
		x.Picture = &answerPicture{Token: strconv.Itoa(i) + "." + photoMark(x.Photo.Link), Words: x.Photo.Words}
	}
	if a.audience != wd.ToolForCustomers {
		// Of a customers' tool, what its customer sees is said already.
		a.Note = sentences(append([]string{note}, p.notes...)...)
	}
	return s.buttonIcons(ctx, tenant, a, audience)
}

// fits makes of an answer, or of a part of a longer one, what the same
// answer in an app is: a screen that does not fit its plain card, its
// words kept as they are written, and no photo, page or number that is not
// the business's own to show. Why it is a plain card is what it says.
func (a *madeAnswer) fits(p *toolParts) string {
	for _, x := range a.left {
		p.leave(x)
	}
	note := a.Note
	if _, why := appScreen(*a, true, p.staff); why != "" {
		a.plainScreen()
		a.Steps, a.People, a.Progress, a.Tiles = nil, nil, nil, nil
		note = "Shown as a plain card: " + why + "."
	}
	own := func(bs []answerBtn) []answerBtn {
		var out []answerBtn
		for _, b := range bs {
			if b.Tool == "" {
				if b.Share != nil {
					if p.staff {
						p.leaveShare(b.Label)
					}
					continue
				}
				x := p.button(b)
				if x == nil {
					continue
				}
				b = answerBtn{Label: x.Label, Call: x.Call, Link: x.Link}
			}
			out = append(out, b)
		}
		return out
	}
	a.Buttons = own(a.Buttons)
	for i := range a.Rows {
		a.Rows[i].Actions = own(a.Rows[i].Actions)
	}
	if x := p.photo(*a); x != nil {
		a.Photo = &wd.DrawnPhoto{Link: x.Link, Words: x.Words}
	} else {
		a.Photo = nil
	}
	return note
}

// shows is whether a part of a longer answer has anything to show.
func (a *madeAnswer) shows() bool {
	return a.Text != "" || a.Title != "" || a.Ref != "" || a.Empty != "" || a.Amount != nil || a.Progress != nil || a.Photo != nil ||
		len(a.Lines)+len(a.Rows)+len(a.Steps)+len(a.People)+len(a.Tiles)+len(a.Buttons) > 0
}

// pictured are the answer and the parts of its longer one that have a
// photo, in the order their tokens count.
func (a *madeAnswer) pictured() []*madeAnswer {
	var out []*madeAnswer
	if a.Photo != nil {
		out = append(out, a)
	}
	if a.Full != nil {
		for i := range a.Full.Sections {
			if x := &a.Full.Sections[i]; x.Photo != nil {
				out = append(out, x)
			}
		}
	}
	return out
}

// buttonIcons gives each button the picture of the tool it opens.
func (s *Server) buttonIcons(ctx context.Context, tenant uuid.UUID, a *madeAnswer, audience string) error {
	var open []*answerBtn
	of := func(x *madeAnswer) {
		for i := range x.Buttons {
			open = append(open, &x.Buttons[i])
		}
		for i := range x.Rows {
			for j := range x.Rows[i].Actions {
				open = append(open, &x.Rows[i].Actions[j])
			}
		}
	}
	of(a)
	if a.Full != nil {
		for i := range a.Full.Sections {
			of(&a.Full.Sections[i])
		}
	}
	open = slices.DeleteFunc(open, func(b *answerBtn) bool { return b.Tool == "" })
	if len(open) == 0 {
		return nil
	}
	return db0(ctx, s, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT command, icon FROM workflow_tools WHERE environment = $1 AND audience = $2`, a.env, audience)
		if err != nil {
			return err
		}
		icons := map[string]string{}
		var command, icon string
		if _, err := pgx.ForEachRow(rows, []any{&command, &icon}, func() error { icons[command] = icon; return nil }); err != nil {
			return err
		}
		for _, b := range open {
			b.Icon = icons[b.Tool]
		}
		return nil
	})
}

// runAnswerPhoto is GET /v1/runs/{run}/answer/photos/{photo}: a photo of an
// answer, for whoever may see the answer.
func (s *Server) runAnswerPhoto(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	run, err := uuid.Parse(chi.URLParam(r, "run"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if !s.limiter("answer-photo:"+p.TenantID.String()+"/"+p.Actor(), 500*time.Millisecond, 40).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many tries just now. Try again in a while.")
		return
	}
	a, err := s.answerScreens(r.Context(), p.TenantID, run, p.readsAnswer, 0)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	img, err := s.answerPhoto(r.Context(), p.TenantID, a, chi.URLParam(r, "photo"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeAppPhoto(w, img, "private, max-age=604800, immutable")
}

// doorAnswerPhoto is GET /v1/me/chats/{id}/runs/{run}/answer/photos/{photo}:
// a photo of an answer the person was given in this chat.
func (s *Server) doorAnswerPhoto(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	person, business, run, ok := s.doorAnswerRun(w, r, "photo", 500*time.Millisecond, 40)
	if !ok {
		return
	}
	a, err := s.customerScreens(ctx, business, run, customerAppActor(person), 0)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	img, err := s.answerPhoto(ctx, business, a, chi.URLParam(r, "photo"))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeAppPhoto(w, img, "private, max-age=604800, immutable")
}

// answerPhoto is the photo of an answer a token names.
func (s *Server) answerPhoto(ctx context.Context, tenant uuid.UUID, a madeAnswer, token string) (media.LinkImage, error) {
	for _, x := range a.pictured() {
		if x.Picture == nil || x.Picture.Token != token {
			continue
		}
		var hosts []string
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			var err error
			hosts, err = provedHosts(ctx, tx, tenant)
			return err
		}); err != nil {
			return media.LinkImage{}, err
		}
		return s.businessPhoto(ctx, tenant, x.Photo.Link, hosts)
	}
	return media.LinkImage{}, pgx.ErrNoRows
}

// The marks of a step and of a person, in a message that has no drawing.
var (
	stepMarks   = map[string]string{"done": "✓", "now": "●", "next": "○"}
	personMarks = map[string]string{"done": "✓", "waiting": "○", "late": "!", "no": "✗"}
)

// screenLines are an answer's words, steps, people, progress and figures,
// a line of a message each.
func (a *madeAnswer) screenLines() []string {
	var out []string
	add := func(mark string, parts ...string) {
		if words := saidTogether(parts...); words != "" {
			out = append(out, strings.TrimSpace(mark+" "+words))
		}
	}
	add("", a.Text)
	for _, x := range a.Steps {
		add(stepMarks[x.State], x.Title, x.Sub)
	}
	for _, x := range a.People {
		turn := ""
		if x.Turn {
			turn = "Their turn"
		}
		add(cmp.Or(personMarks[x.State], "•"), x.Name, x.Word, turn, x.Sub)
	}
	if p := a.Progress; p != nil {
		add("", p.Value+" of "+p.Target, strconv.Itoa(p.Percent)+"%")
	}
	for _, x := range a.Tiles {
		add("", x.Label+": "+x.Value, x.Sub)
	}
	return out
}

// withReach is a message with the number to call and the page to open
// under it, before its link: what an answer's buttons that open no tool do,
// since a message's buttons only open tools. They are the business's own,
// so they are never masked as a person's number is.
func withReach(text, link string, bs []answerBtn) string {
	var out []string
	for _, b := range bs {
		if to := cmp.Or(b.Call, b.Link); to != "" {
			out = append(out, b.Label+": "+to)
		}
	}
	if len(out) == 0 {
		return text
	}
	reach := "\n\n" + strings.Join(out, "\n")
	if before, ok := strings.CutSuffix(text, link); ok && link != "" {
		return strings.TrimRight(before, "\n") + reach + "\n\n" + link
	}
	return text + reach
}

// reachable is whether any of an answer's buttons has a number or a page.
func reachable(bs []answerBtn) bool {
	return slices.ContainsFunc(bs, func(b answerBtn) bool { return b.Call != "" || b.Link != "" })
}

// saidTogether is the parts there are, a dot between them.
func saidTogether(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " · ")
}

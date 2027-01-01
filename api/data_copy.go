package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
)

// A copy of someone's own data, as a file (docs/runbooks/data-requests.md):
// they ask in Settings, with a fresh proof that it is them, and download a
// zip. It is made as it is downloaded, by asking the person's own pages of
// this same server as them, one after another: so it holds what they may
// see and nothing more, a new page's rules hold here too, and no copy is
// kept. Staff never see one, and cannot make one.

const (
	// dataCopyScope binds a passkey challenge to asking for one.
	dataCopyScope = "account.copy"
	// dataCopyTTL is how long the link given downloads it, again if the
	// network broke.
	dataCopyTTL = 30 * time.Minute
	// dataCopyADay is how many a person asks for in a day.
	dataCopyADay = 3
)

func (s *Server) dataCopyStart(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var req struct {
		Via string `json:"via"`
	}
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Via != "" && req.Via != "whatsapp" && req.Via != "sms" {
		writeErr(w, http.StatusBadRequest, "via is whatsapp or sms")
		return
	}
	s.proofCode(w, r, person, "copy", req.Via)
}

func (s *Server) dataCopyPasskeyOptions(w http.ResponseWriter, r *http.Request) {
	s.proofPasskeyOptions(w, r, dataCopyScope)
}

// askDataCopy is POST /v1/me/data-copy ({code? | credential? | password?}):
// 201 {url, expires_in}, the link that downloads it, for this person signed
// in. They are told on their devices, by email and in the chats linked to
// them, in case it was not them; by SMS when none of these reaches them.
func (s *Server) askDataCopy(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var req freshProof
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	if !s.limiter("data-copy:"+person.String(), time.Minute, 10).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many tries. Wait a moment and try again.")
		return
	}
	how, ok := s.provedNow(w, r, person, req, "copy", dataCopyScope)
	if !ok {
		return
	}
	ctx, token := r.Context(), newToken()
	var email *string
	var many bool
	own := ownContacts{Person: person}
	err = db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('data-copy:' || $1::text, 0))`, person); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) >= $2 FROM person_data_copies WHERE person_id = $1 AND asked_at > now() - interval '1 day'`, person, dataCopyADay).Scan(&many); err != nil || many {
			return err
		}
		// When they asked is kept a year, as the record that they were answered.
		if _, err := tx.Exec(ctx, `DELETE FROM person_data_copies WHERE person_id = $1 AND asked_at < now() - interval '1 year'`, person); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO person_data_copies (person_id, token_hash, how, expires_at) VALUES ($1, $2, $3, now() + $4::interval)`,
			person, hashToken(token), how, dataCopyTTL.String()); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1 AND email_verified_at IS NOT NULL`, person).Scan(&email); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return nil
	})
	if err == nil && !many {
		// In the platform's chain before the link is given.
		err = platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'person', $2, 'account.copy', $2, jsonb_build_object('how', $3::text, 'ip', $4::text))`, ops.PlatformChain, person.String(), how, clientIP(r))
			return err
		})
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if many {
		writeErr(w, http.StatusTooManyRequests, fmt.Sprintf("You asked for %d copies today. Ask again tomorrow.", dataCopyADay))
		return
	}
	s.background(ctx, "a copy of someone's data", func(ctx context.Context) {
		title, body := "A copy of your Taskiem data was asked for", "If it was not you, someone else can open your account: open the Taskiem chat on You and type \"sign out everywhere\""
		live := s.tellYou(ctx, person, title, body+".", "/you", "data-copy")
		if email != nil && realEmail(*email) != "" {
			own.Email = *email
		}
		if err := s.Store.Pool.QueryRow(ctx, `SELECT (SELECT number FROM taskiem_wa_binding($1)), (SELECT telegram_id FROM taskiem_tg_binding($1))`, person).Scan(&own.WhatsApp, &own.Telegram); err != nil {
			s.Logger.Warn("a copy of someone's data: their chats", "err", err)
		}
		if s.tellOwn(ctx, own, lang.EN, title, body+", and tell us"+s.writeTo()+".") == 0 && !live {
			s.textOwn(ctx, person, "A copy of your Taskiem data was asked for. If it was not you, sign in, open the Taskiem chat on You and type: sign out everywhere")
		}
	})
	writeJSON(w, http.StatusCreated, map[string]any{"url": "/v1/me/data-copy/" + token, "expires_in": int(dataCopyTTL.Seconds())})
}

// dataCopy is GET /v1/me/data-copy/{token}: the zip. What could not be read
// is said in its README, never left out in silence.
func (s *Server) dataCopy(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var good bool
	if err := db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM person_data_copies WHERE person_id = $1 AND token_hash = $2 AND expires_at > now())`,
			person, hashToken(chi.URLParam(r, "token"))).Scan(&good)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !good {
		writeErr(w, http.StatusNotFound, "This link has expired. Ask for a new copy in Settings.")
		return
	}
	if !s.limiter("data-copy-get:"+person.String(), 2*time.Minute, 5).Allow() {
		writeErr(w, http.StatusTooManyRequests, "Too many tries. Wait a moment and try again.")
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="taskiem-data-`+time.Now().In(lagos()).Format("2006-01-02")+`.zip"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	c := &dataCopier{ask: s.asThem(r), to: http.NewResponseController(w), zip: zip.NewWriter(w), ctx: r.Context(),
		signingIn: func() (out map[string]any, err error) {
			err = db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
				return tx.QueryRow(r.Context(), `SELECT taskiem_person_signing_in()`).Scan(&out)
			})
			return out, err
		}}
	c.all()
	if err := c.zip.Close(); err != nil || c.err != nil {
		s.Logger.Warn("a copy of someone's data was not downloaded whole", "err", errors.Join(c.err, err))
		// The headers are gone, so the only way to say it failed is to
		// break the connection: a file cut short must not look whole.
		panic(http.ErrAbortHandler)
	}
}

// asThem asks this server for one of the person's own pages, with their own
// session.
func (s *Server) asThem(r *http.Request) func(path string) (int, http.Header, []byte) {
	return func(path string) (int, http.Header, []byte) {
		// A fresh route: the one of this request is not theirs.
		ctx := context.WithValue(r.Context(), chi.RouteCtxKey, (*chi.Context)(nil))
		q, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		if err != nil {
			return 0, nil, nil
		}
		q.Header = r.Header.Clone()
		for _, h := range []string{"Range", "If-None-Match", "If-Modified-Since", "Accept", "Accept-Encoding"} {
			q.Header.Del(h)
		}
		q.Host, q.RemoteAddr, q.RequestURI = r.Host, r.RemoteAddr, path
		var out heldResponse
		s.handler.ServeHTTP(&out, q)
		if out.code == 0 {
			out.code = http.StatusOK
		}
		return out.code, out.Header(), out.body.Bytes()
	}
}

// heldResponse keeps an answer in memory: one page or one file at a time.
type heldResponse struct {
	code int
	head http.Header
	body bytes.Buffer
}

func (h *heldResponse) Header() http.Header {
	if h.head == nil {
		h.head = http.Header{}
	}
	return h.head
}

func (h *heldResponse) WriteHeader(code int) {
	if h.code == 0 {
		h.code = code
	}
}

func (h *heldResponse) Write(b []byte) (int, error) {
	h.WriteHeader(http.StatusOK)
	return h.body.Write(b)
}

type dataCopier struct {
	ask func(path string) (int, http.Header, []byte)
	to  *http.ResponseController
	zip *zip.Writer
	ctx context.Context
	// signingIn is how they sign in, which their own side has no page of.
	signingIn func() (map[string]any, error)
	missing   []string // what could not be read, in words
	latest    []string // of what there is more than its page gives
	index     []string // what there is: name, then title
	err       error    // the person's connection is gone
}

// read asks for one page of theirs. Nothing (404) is nothing; anything else
// but an answer is said in the README.
func (c *dataCopier) read(path, what string) map[string]any {
	code, _, body := c.get(path)
	if code == http.StatusNotFound {
		return nil
	}
	var out map[string]any
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if code != http.StatusOK || d.Decode(&out) != nil {
		c.missed(what)
		return nil
	}
	return out
}

func (c *dataCopier) get(path string) (int, http.Header, []byte) {
	for try := 0; ; try++ {
		if c.err == nil {
			c.err = c.ctx.Err()
		}
		if c.err != nil {
			return 0, nil, nil
		}
		// The server gives a request two minutes: this one goes on for as
		// long as it moves.
		_ = c.to.SetWriteDeadline(time.Now().Add(2 * time.Minute))
		code, head, body := c.ask(path)
		if code != http.StatusTooManyRequests || try == 5 {
			return code, head, body
		}
		select {
		case <-c.ctx.Done():
		case <-time.After(time.Duration(try+1) * time.Second):
		}
	}
}

func (c *dataCopier) missed(what string) {
	if !slices.Contains(c.missing, what) {
		c.missing = append(c.missing, what)
	}
}

// upTo is for a page that gives the latest most and says nothing of more:
// when it is full, the README says that older ones may not be here.
func (c *dataCopier) upTo(most int, what string) func(map[string]any, []any) string {
	return func(_ map[string]any, items []any) string {
		if said := fmt.Sprintf("%s (the latest %d)", what, most); len(items) >= most && !slices.Contains(c.latest, said) {
			c.latest = append(c.latest, said)
		}
		return ""
	}
}

func (c *dataCopier) file(name string, body []byte) {
	if c.err != nil {
		return
	}
	f, err := c.zip.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()})
	if err == nil {
		_, err = f.Write(body)
	}
	if err == nil {
		if err = c.zip.Flush(); err == nil {
			_ = c.to.Flush()
		}
	}
	c.err = err
}

// page writes one part, for a person (HTML) and for a program (JSON).
func (c *dataCopier) page(name, title string, v any) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		c.missed(title)
		return
	}
	c.file("data/"+name+".json", raw)
	var b strings.Builder
	b.WriteString(copyHead(title))
	copyHTML(&b, v, 0)
	b.WriteString("</body></html>\n")
	c.file("pages/"+name+".html", []byte(b.String()))
	c.index = append(c.index, name, title)
}

// list is a list of theirs, every page of it: key names it in the answer,
// and next says how the one after is asked for ("" at the end).
func (c *dataCopier) list(path, key, what string, next func(out map[string]any, items []any) string) []any {
	all := []any{}
	seen := map[string]bool{}
	for more := ""; ; {
		p := path
		if more != "" {
			p += map[bool]string{true: "&", false: "?"}[strings.Contains(path, "?")] + more
		}
		out := c.read(p, what)
		items, _ := out[key].([]any)
		if out == nil || c.err != nil {
			return all
		}
		all = append(all, items...)
		if more = next(out, items); more == "" || len(items) == 0 {
			return all
		}
		if seen[more] { // it would go round for ever
			c.missed(what + " (the oldest)")
			return all
		}
		seen[more] = true
	}
}

// byNext pages by a cursor the answer gives.
func byNext(param string) func(map[string]any, []any) string {
	return func(out map[string]any, _ []any) string {
		if n, _ := out["next"].(string); n != "" {
			return param + "=" + url.QueryEscape(n)
		}
		return ""
	}
}

// byFirst pages back through messages, which come oldest first, by what the
// first of them has in field.
func byFirst(field string) func(map[string]any, []any) string {
	return func(out map[string]any, items []any) string {
		if more, said := out["more"].(bool); said && !more || len(items) == 0 {
			return ""
		}
		first, _ := items[0].(map[string]any)
		return "before=" + url.QueryEscape(copyText(first, field))
	}
}

// byOffset pages by how many were given before.
func byOffset(out map[string]any, _ []any) string {
	if n := copyText(out, "next_offset"); n != "" {
		return "offset=" + n
	}
	return ""
}

func copyText(m map[string]any, k string) string {
	switch v := m[k].(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	}
	return ""
}

func once(map[string]any, []any) string { return "" }

// all is what a copy has, part by part.
func (c *dataCopier) all() {
	about := map[string]any{}
	for _, p := range []struct{ key, path, what string }{
		{"account", "/v1/me", "Your account"},
		{"businesses_you_are_in", "/v1/me/businesses", "The businesses you are in"},
		{"notifications", "/v1/me/notifications", "Your notification settings"},
		{"invitations", "/v1/me/invitations", "Your invitations"},
	} {
		if out := c.read(p.path, p.what); out != nil {
			about[p.key] = out
		}
	}
	// Not set up on every Taskiem, which answers 503.
	if code, _, body := c.get("/v1/me/link"); code == http.StatusOK {
		var link map[string]any
		_ = json.Unmarshal(body, &link)
		about["your_link"] = link
	} else if code != http.StatusServiceUnavailable && code != http.StatusNotFound {
		c.missed("Your link")
	}
	const signing = "How you sign in"
	if in, err := c.signingIn(); err != nil {
		c.missed(signing)
	} else {
		about["signing_in"] = in
	}
	c.page("account", "Your account", about)
	c.saveFile("/v1/me/photo", "files/your-photo", "Your photo")

	privacy := map[string]any{}
	for _, p := range []struct{ key, path, what string }{
		{"what_businesses_see", "/v1/me/privacy", "Your privacy page"},
		{"what_people_see", "/v1/me/privacy/people", "Your privacy towards people"},
		{"blocked", "/v1/me/people/blocked", "Whom you blocked"},
		{"standing", "/v1/me/standing", "What moderators decided about you"},
	} {
		if out := c.read(p.path, p.what); out != nil {
			privacy[p.key] = out
			switch p.key {
			case "blocked":
				people, _ := out["people"].([]any)
				c.upTo(500, p.what)(out, people)
			case "standing":
				actions, _ := out["actions"].([]any)
				c.upTo(50, p.what)(out, actions)
			}
		}
	}
	c.page("privacy", "Your privacy", privacy)
	c.page("addresses", "Your saved addresses", c.read("/v1/me/addresses", "Your saved addresses"))
	c.page("contacts", "Your contacts", c.read("/v1/me/contacts", "Your contacts"))

	const orders = "Your orders"
	mine := c.list("/v1/me/orders", "orders", orders, byNext("before"))
	for i, x := range mine {
		o, _ := x.(map[string]any)
		if whole := c.read("/v1/me/orders/"+url.PathEscape(copyText(o, "business_id"))+"/"+url.PathEscape(copyText(o, "reference")), orders); whole != nil {
			mine[i] = whole
		}
	}
	c.page("orders", orders, map[string]any{"orders": mine,
		"found_by_your_phone": c.list("/v1/me/storefront-orders?limit=200", "orders", orders, c.upTo(200, "Orders found by your phone"))})

	const saved = "What you saved"
	things := c.list("/v1/me/saved", "saved", saved, once)
	c.page("saved", saved, map[string]any{"saved": things, "kinds": c.read("/v1/me/saved-kinds", saved)})
	for _, x := range things {
		t, _ := x.(map[string]any)
		files, _ := t["files"].(map[string]any)
		for _, field := range sortedKeys(files) {
			id := copyText(t, "id")
			c.saveFile("/v1/me/saved/"+url.PathEscape(id)+"/file?field="+url.QueryEscape(field), "files/saved/"+safeName(copyText(t, "name"))+"-"+safeName(field)+"-"+short(id), "A file you saved")
		}
	}

	const money = "Your Taskiem wallet"
	wallet := map[string]any{"wallet": c.read("/v1/me/wallet", money), "limit": c.read("/v1/me/pay-limit", money),
		"where_people_pay_you": c.read("/v1/me/payout-account", money)}
	if own, _ := wallet["wallet"].(map[string]any); own["wallet"] != nil {
		wallet["money_in_and_out"] = c.list("/v1/me/transactions?limit=100", "entries", money, byNext("cursor"))
		wallet["payments"] = c.list("/v1/me/payments", "payments", money, byOffset)
	}
	c.page("wallet", money, wallet)

	const assistant = "Your chat with Taskiem"
	c.page("taskiem-chat", assistant, map[string]any{"messages": turned(c.list("/v1/me/taskiem-chat", "messages", assistant, byFirst("created_at")))})

	const help = "What you asked our support"
	cases := []any{}
	for _, x := range c.list("/v1/me/support", "cases", help, c.upTo(50, help)) {
		t, _ := x.(map[string]any)
		if one := c.read("/v1/me/support/"+url.PathEscape(copyText(t, "id")), help); one != nil {
			cases = append(cases, one)
		}
	}
	c.page("support", help, map[string]any{"cases": cases})

	c.chats("businesses", "Your chats with businesses", "/v1/me/chats", "chats", "name", c.upTo(200, "Your chats with businesses"))
	c.chats("people", "Your chats with people", "/v1/me/people", "chats", "name", byNext("before"))
	c.chats("groups", "Your groups", "/v1/me/groups", "groups", "name", byNext("before"))
	c.page("requests", "People who asked to chat", map[string]any{"requests": c.list("/v1/me/people/requests", "requests", "People who asked to chat", byNext("before")),
		"groups": map[string]any{"invites": c.list("/v1/me/groups/invites", "invites", "Your invites to groups", c.upTo(200, "Your invites to groups"))}})
	c.readme()
}

// chats is every chat of one kind, with its messages and their files.
func (c *dataCopier) chats(name, title, path, key, called string, next func(map[string]any, []any) string) {
	list := append(c.list(path, key, title, next), c.list(path+"?archived=1", key, title, next)...)
	seen := map[string]bool{}
	i := 0
	for _, x := range list {
		chat, _ := x.(map[string]any)
		id := copyText(chat, "id")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		i++
		who := copyText(chat, called)
		if p, ok := chat["person"].(map[string]any); ok && who == "" {
			who = copyText(p, "name")
		}
		if who == "" {
			who = "A chat"
		}
		at := path + "/" + url.PathEscape(id)
		messages := turned(c.list(at+"/messages", "messages", title, byFirst("id")))
		part := fmt.Sprintf("%s-%03d", name, i)
		c.page(part, title+": "+who, map[string]any{"chat": chat, "messages": messages})
		for _, y := range messages {
			m, _ := y.(map[string]any)
			if m["attachment"] != nil && m["attachment"] != false {
				c.saveFile(at+"/files/"+url.PathEscape(copyText(m, "id")), "files/"+part+"/"+short(copyText(m, "id")), "A file in "+title)
			}
		}
	}
}

// saveFile keeps one file of theirs, named by its type.
func (c *dataCopier) saveFile(path, name, what string) {
	code, head, body := c.get(path)
	switch {
	case code == http.StatusNotFound || code == http.StatusGone:
		return
	case code != http.StatusOK:
		c.missed(what)
		return
	}
	c.file(name+extOf(head.Get("Content-Type")), body)
}

func extOf(ctype string) string {
	ctype, _, _ = strings.Cut(ctype, ";")
	for t, ext := range map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "application/pdf": ".pdf", "audio/ogg": ".ogg", "audio/mp4": ".m4a",
		"audio/mpeg": ".mp3", "video/mp4": ".mp4", "text/csv": ".csv", "text/plain": ".txt",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": ".xlsx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document": ".docx"} {
		if ctype == t {
			return ext
		}
	}
	return ".bin"
}

func (c *dataCopier) readme() {
	var t, h strings.Builder
	h.WriteString(copyHead("Your Taskiem data"))
	fmt.Fprintf(&t, "Your Taskiem data, on %s.\n\nOpen index.html to read it. The folder data has the same for a program (JSON), and files has your photo and the files in your chats.\n\n",
		time.Now().In(lagos()).Format("2 January 2006"))
	h.WriteString("<ul>")
	for i := 0; i < len(c.index); i += 2 {
		fmt.Fprintf(&h, `<li><a href="pages/%s.html">%s</a></li>`, html.EscapeString(c.index[i]), html.EscapeString(c.index[i+1]))
	}
	h.WriteString("</ul>")
	notes := []string{
		"Account numbers and other secrets you saved are partly hidden here, as in the app. Open the app to see one whole.",
		"What a business keeps about you, such as its own record of your orders, is that business's: ask it.",
		"Notes our support staff keep about your account are not here. Write to us to ask for them.",
		"Keep this file somewhere safe: whoever has it can read all of it.",
	}
	if len(c.missing) > 0 {
		notes = append([]string{"This could not be read just now, so it is missing or not whole: " + strings.Join(c.missing, "; ") + ". Ask for another copy later."}, notes...)
	}
	if len(c.latest) > 0 {
		notes = append([]string{"There may be older ones than are here, as there are many: " + strings.Join(c.latest, "; ") + ". Write to us to ask for them."}, notes...)
	}
	for _, n := range notes {
		t.WriteString(n + "\n\n")
		h.WriteString("<p>" + html.EscapeString(n) + "</p>")
	}
	h.WriteString("</body></html>\n")
	c.file("README.txt", []byte(t.String()))
	c.file("index.html", []byte(h.String()))
}

func copyHead(title string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'"><title>` +
		html.EscapeString(title) + `</title><style>body{font:16px/1.5 system-ui,sans-serif;max-width:760px;margin:24px auto;padding:0 16px;color-scheme:light dark}dt{font-weight:600}dd{margin:0 0 6px 16px;white-space:pre-wrap;overflow-wrap:anywhere}li{margin-bottom:12px}</style></head><body><h1>` +
		html.EscapeString(title) + `</h1>`
}

// copyHTML writes anything a page answers so that a person can read it.
func copyHTML(b *strings.Builder, v any, deep int) {
	switch x := v.(type) {
	case map[string]any:
		if len(x) == 0 || deep > 12 {
			b.WriteString("None")
			return
		}
		b.WriteString("<dl>")
		for _, k := range sortedKeys(x) {
			y := x[k]
			if y == nil || y == "" || y == false || k == "movement" {
				continue // a movement's own number is in the data folder
			}
			if k == "settled" {
				k = "done"
			}
			name := strings.ReplaceAll(k, "_", " ")
			if n, ok := y.(json.Number); ok && strings.HasSuffix(name, " kobo") {
				if kobo, err := n.Int64(); err == nil {
					// Money as people write it, not as it is kept.
					name, y = strings.TrimSuffix(name, " kobo"), invoicing.Naira(kobo)
				}
			}
			b.WriteString("<dt>" + html.EscapeString(strings.ToUpper(name[:min(1, len(name))])+name[min(1, len(name)):]) + "</dt><dd>")
			copyHTML(b, y, deep+1)
			b.WriteString("</dd>")
		}
		b.WriteString("</dl>")
	case []any:
		if len(x) == 0 {
			b.WriteString("None")
			return
		}
		b.WriteString("<ul>")
		for _, y := range x {
			b.WriteString("<li>")
			copyHTML(b, y, deep+1)
			b.WriteString("</li>")
		}
		b.WriteString("</ul>")
	case bool:
		b.WriteString(map[bool]string{true: "Yes", false: "No"}[x])
	case string:
		if at, err := time.Parse(time.RFC3339, x); err == nil {
			x = at.In(lagos()).Format("2 Jan 2006, 15:04")
		}
		if x == "iswallet/taskiem" {
			x = "Taskiem wallet"
		}
		b.WriteString(html.EscapeString(x))
	case nil:
		b.WriteString("None")
	default:
		b.WriteString(html.EscapeString(fmt.Sprint(x)))
	}
}

// turned puts messages read backwards a page at a time in the order they
// were written.
func turned(list []any) []any {
	at := func(x any) string {
		m, _ := x.(map[string]any)
		return anyText(copyText(m, "created_at"), copyText(m, "at"), copyText(m, "sent_at"))
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, errA := time.Parse(time.RFC3339, at(list[i]))
		b, errB := time.Parse(time.RFC3339, at(list[j]))
		return errA == nil && errB == nil && a.Before(b)
	})
	return list
}

func anyText(of ...string) string {
	for _, s := range of {
		if s != "" {
			return s
		}
	}
	return ""
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func short(id string) string { return id[max(0, len(id)-12):] }

// safeName keeps a name of theirs to letters and digits, for a file's.
func safeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, s)
	return s[:min(40, len(s))]
}

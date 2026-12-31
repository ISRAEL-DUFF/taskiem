// Package whatsapptest is a fake WhatsApp Cloud API for tests: it accepts
// sends from the platform number (and tenants' own numbers, each with its
// token), records them, answers the calls made when a number is connected,
// and builds webhook deliveries and Flows requests as Meta would send them.
package whatsapptest

import (
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Sent is one message the fake accepted.
type Sent struct {
	From  string // the sending phone number id
	To    string
	Type  string // text, interactive, image or template
	Text  string // the body (an image's caption); a template rendered from the library
	Image string // an image's link
	// Picture is an uploaded picture it was sent with: over its buttons, or
	// alone with Text as its caption.
	Picture  []byte
	Template string
	Buttons  []whatsapp.Button // interactive reply buttons
	// A list message: its button's words and rows.
	ListButton string
	List       []whatsapp.ListRow
	// Link is a call-to-action button that opens a page.
	Link     *whatsapp.LinkButton
	Payloads []string // template quick-reply payloads
	// URLParams are the suffixes sent for a template's dynamic url buttons
	// (and the code of an authentication template's copy button).
	URLParams []string
	// A Flow (interactive type "flow").
	Flow       string
	FlowToken  string
	FlowScreen string
	FlowData   map[string]any
	FlowAction string
	// ReplyTo is the message a reply quotes (context.message_id).
	ReplyTo string
}

// Graph is the fake Graph API.
type Graph struct {
	*httptest.Server
	PhoneNumberID, Token string

	mu      sync.Mutex
	numbers map[string]string    // phone number id -> token
	display map[string]string    // phone number id -> display number
	health  map[string][2]string // status and quality, by phone number id
	keys    map[string]string    // phone number id -> Flows public key uploaded
	sent    []Sent
	// Fail, when set, answers a send with this Graph error code.
	Fail int
	// delay is how long a send takes to be answered.
	delay time.Duration
	// failTo answers sends to one number with a Graph error code.
	failTo map[string]int
	// media are uploaded recordings people "sent", by media id.
	media     map[string]fakeMedia
	downloads int
	// pictures are those uploaded to send (POST /{number}/media), by id;
	// NoUploads refuses them.
	pictures  map[string][]byte
	NoUploads bool
	// templates are each WhatsApp Business Account's templates by name,
	// as the Business Management API would list them. An account not
	// marked strict lists every library template as APPROVED unless a
	// test sets otherwise (as a deployment whose templates Meta approved).
	templates map[string]map[string]fakeTemplate
	strict    map[string]bool
	tplSeq    int
	// SubmitStatus is the status a submission answers (PENDING unless set).
	SubmitStatus string
	// Hosts are the deployment's addresses, for the url buttons of the
	// templates the fake lists as Meta holds them (their components).
	Hosts whatsapp.Hosts
}

// named finds a template in the library.
func (g *Graph) named(name string) (whatsapp.Template, bool) { return whatsapp.TemplateNamed(name) }

// fakeTemplate is a template as the fake account holds it.
type fakeTemplate struct {
	ID, Language, Status, Category, Reason string
	Def                                    map[string]any // the submission, when submitted through the fake
	// Components, when set, are the body and buttons Meta holds in place
	// of the submission's or the library's (SetTemplateMeta).
	Components []whatsapp.MetaComponent
}

// SetTemplateMeta makes an account hold a template under another
// category than the library's, or other words ("" and nil keep each; an
// empty, non-nil comps gives back the library's words): Meta may approve
// a template in a category of its choosing.
func (g *Graph) SetTemplateMeta(waba, name, category string, comps []whatsapp.MetaComponent) {
	g.mu.Lock()
	defer g.mu.Unlock()
	acct := g.account(waba)
	t, ok := acct[name]
	if !ok {
		g.tplSeq++
		t = fakeTemplate{ID: fmt.Sprintf("%d", 900000000000000+g.tplSeq), Language: "en", Status: "APPROVED"}
		if tpl, found := g.named(name); found {
			t.Category = tpl.Category
		}
	}
	if category != "" {
		t.Category = category
	}
	switch {
	case comps != nil && len(comps) == 0:
		t.Components = nil
	case comps != nil:
		t.Components = comps
	}
	acct[name] = t
}

// components are a template's body and buttons as the fake lists them:
// set by SetTemplateMeta, else as submitted, else the library's (nil
// when its url buttons have no address here).
func (g *Graph) components(name string, t fakeTemplate) []whatsapp.MetaComponent {
	if t.Components != nil {
		return t.Components
	}
	def := t.Def
	if def == nil {
		tpl, ok := g.named(name)
		if !ok {
			return nil
		}
		var err error
		if def, err = tpl.Submission(t.Language, g.Hosts); err != nil {
			return nil
		}
	}
	raw, _ := json.Marshal(def["components"])
	var out []whatsapp.MetaComponent
	_ = json.Unmarshal(raw, &out)
	return out
}

type fakeMedia struct {
	data []byte
	mime string
	size int64 // reported size; 0 reports the real one
}

// AddMedia makes a media id known, as if a person had sent that audio
// or photo;
// reportSize, when not 0, is the size the lookup claims.
func (g *Graph) AddMedia(id, mime string, data []byte, reportSize int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.media == nil {
		g.media = map[string]fakeMedia{}
	}
	g.media[id] = fakeMedia{data: data, mime: mime, size: reportSize}
}

// Downloads counts media downloads.
func (g *Graph) Downloads() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.downloads
}

// serveMedia answers media lookups and downloads, with any known token.
func (g *Graph) serveMedia(w http.ResponseWriter, r *http.Request, parts []string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	tokenOK := false
	for _, tok := range g.numbers {
		tokenOK = tokenOK || r.Header.Get("Authorization") == "Bearer "+tok
	}
	if len(parts) == 2 && parts[0] == "media-download" {
		m, ok := g.media[parts[1]]
		if !ok || !tokenOK {
			http.NotFound(w, r)
			return true
		}
		g.downloads++
		w.Header().Set("Content-Type", m.mime)
		_, _ = w.Write(m.data)
		return true
	}
	if len(parts) != 1 || r.Method != http.MethodGet {
		return false
	}
	m, ok := g.media[parts[0]]
	if !ok {
		return false
	}
	if !tokenOK {
		refuse(w, http.StatusUnauthorized, 190, "Invalid OAuth access token.")
		return true
	}
	size := m.size
	if size == 0 {
		size = int64(len(m.data))
	}
	sum := sha256.Sum256(m.data)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"messaging_product": "whatsapp", "url": g.URL + "/media-download/" + parts[0], "mime_type": m.mime,
		"sha256": hex.EncodeToString(sum[:]), "file_size": size, "id": parts[0]})
	return true
}

// serveUpload keeps a PNG to send, and answers its id.
func (g *Graph) serveUpload(w http.ResponseWriter, r *http.Request) {
	bad := func() { refuse(w, http.StatusBadRequest, 100, "Invalid parameter") }
	if r.ParseMultipartForm(6<<20) != nil || r.FormValue("messaging_product") != "whatsapp" || r.FormValue("type") != "image/png" { //nolint:gosec // a test fake
		bad()
		return
	}
	f, h, err := r.FormFile("file")
	if err != nil || h.Header.Get("Content-Type") != "image/png" || h.Size > 5<<20 {
		bad()
		return
	}
	raw, _ := io.ReadAll(f)
	if !strings.HasPrefix(string(raw), "\x89PNG") {
		bad()
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.NoUploads {
		bad()
		return
	}
	if g.pictures == nil {
		g.pictures = map[string][]byte{}
	}
	id := fmt.Sprintf("picture%d", len(g.pictures)+1)
	g.pictures[id] = raw
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"id":%q}`, id)
}

func (g *Graph) picture(id string) ([]byte, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	p, ok := g.pictures[id]
	return p, ok
}

// --- the Business Management API: templates ---

// SetTemplateStatus makes an account hold a library template with a
// status (APPROVED, PENDING, REJECTED, PAUSED, DISABLED) and a reason, as
// a poll would list it; "" forgets it (the account does not have it).
func (g *Graph) SetTemplateStatus(waba, name, status, reason string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	acct := g.account(waba)
	if status == "" {
		delete(acct, name)
		return
	}
	t := acct[name]
	if t.ID == "" {
		g.tplSeq++
		t.ID = fmt.Sprintf("%d", 900000000000000+g.tplSeq)
	}
	t.Language, t.Status, t.Reason = "en", status, reason
	if tpl, ok := g.named(name); ok {
		t.Category = tpl.Category
	}
	acct[name] = t
}

// StrictTemplates makes an account list only the templates set or
// submitted on it, instead of every library template as approved.
func (g *Graph) StrictTemplates(waba string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.account(waba)
	g.strict[waba] = true
}

// Template is a template's status and id in an account ("" when not held).
func (g *Graph) Template(waba, name string) (status, id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	t, ok := g.account(waba)[name]
	if !ok {
		return "", ""
	}
	return t.Status, t.ID
}

// Submitted lists the submissions an account received through the fake,
// by template name.
func (g *Graph) Submitted(waba string) map[string]map[string]any {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[string]map[string]any{}
	for name, t := range g.account(waba) {
		if t.Def != nil {
			out[name] = t.Def
		}
	}
	return out
}

// account is an account's templates (held under g.mu).
func (g *Graph) account(waba string) map[string]fakeTemplate {
	if g.templates == nil {
		g.templates, g.strict = map[string]map[string]fakeTemplate{}, map[string]bool{}
	}
	acct, ok := g.templates[waba]
	if !ok {
		acct = map[string]fakeTemplate{}
		g.templates[waba] = acct
	}
	return acct
}

// serveTemplates answers GET and POST /{waba}/message_templates.
func (g *Graph) serveTemplates(w http.ResponseWriter, r *http.Request, waba string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	acct := g.account(waba)
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		if !g.strict[waba] {
			for _, tpl := range whatsapp.AllTemplates {
				if _, ok := acct[tpl.Name]; !ok {
					g.tplSeq++
					acct[tpl.Name] = fakeTemplate{ID: fmt.Sprintf("%d", 900000000000000+g.tplSeq), Language: "en", Status: "APPROVED", Category: tpl.Category}
				}
			}
		}
		var data []map[string]any
		for name, t := range acct {
			row := map[string]any{"id": t.ID, "name": name, "language": t.Language, "status": t.Status, "category": t.Category}
			if c := g.components(name, t); c != nil {
				row["components"] = c
			}
			if t.Reason != "" {
				row["rejected_reason"] = t.Reason
			}
			data = append(data, row)
		}
		if data == nil {
			data = []map[string]any{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "paging": map[string]any{"cursors": map[string]any{"before": "a", "after": "b"}}})
	case http.MethodPost:
		var def map[string]any
		if err := json.NewDecoder(r.Body).Decode(&def); err != nil {
			refuse(w, http.StatusBadRequest, 100, "Invalid parameter")
			return
		}
		name, _ := def["name"].(string)
		lang, _ := def["language"].(string)
		cat, _ := def["category"].(string)
		comps, _ := def["components"].([]any)
		if name == "" || lang == "" || cat == "" || len(comps) == 0 {
			refuse(w, http.StatusBadRequest, 100, "Invalid parameter: name, language, category and components are required")
			return
		}
		if t, ok := acct[name]; ok && t.Status != "" {
			refuse(w, http.StatusBadRequest, 100, "Invalid parameter: a template with that name and language exists")
			return
		}
		for _, c := range comps {
			m, _ := c.(map[string]any)
			if m["type"] == "BODY" {
				text, _ := m["text"].(string)
				if n := variables(text); n > 0 {
					ex, _ := m["example"].(map[string]any)
					bt, _ := ex["body_text"].([]any)
					if len(bt) != 1 {
						refuse(w, http.StatusBadRequest, 100, "Invalid parameter: body variables need examples")
						return
					}
					if vals, _ := bt[0].([]any); len(vals) != n {
						refuse(w, http.StatusBadRequest, 100, "Invalid parameter: one example per body variable")
						return
					}
				}
			}
			if m["type"] == "BUTTONS" {
				bs, _ := m["buttons"].([]any)
				for _, b := range bs {
					bm, _ := b.(map[string]any)
					u, _ := bm["url"].(string)
					if bm["type"] == "URL" && (!strings.HasPrefix(u, "https://") || strings.HasSuffix(u, "{{1}}") && bm["example"] == nil) {
						refuse(w, http.StatusBadRequest, 100, "Invalid parameter: a url button needs an https url and, when dynamic, an example")
						return
					}
				}
			}
		}
		g.tplSeq++
		status := g.SubmitStatus
		if status == "" {
			status = "PENDING"
		}
		t := fakeTemplate{ID: fmt.Sprintf("%d", 900000000000000+g.tplSeq), Language: lang, Status: status, Category: cat, Def: def}
		acct[name] = t
		_ = json.NewEncoder(w).Encode(map[string]any{"id": t.ID, "status": t.Status, "category": cat})
	default:
		http.NotFound(w, r)
	}
}

// TemplateStatusDelivery builds a message_template_status_update webhook
// body for an account's template, as Meta would send it.
func TemplateStatusDelivery(waba, name, lang, id, event, reason string) []byte {
	value := map[string]any{"event": event, "message_template_id": id, "message_template_name": name, "message_template_language": lang, "reason": reason}
	if reason == "" {
		value["reason"] = "NONE"
	}
	body, _ := json.Marshal(map[string]any{"object": "whatsapp_business_account", "entry": []any{map[string]any{
		"id": waba, "time": 1759800000, "changes": []any{map[string]any{"field": "message_template_status_update", "value": value}}}}})
	return body
}

// SetFailTo makes sends to one number fail with a Graph error code (0:
// succeed), whatever the message.
func (g *Graph) SetFailTo(number string, code int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.failTo == nil {
		g.failTo = map[string]int{}
	}
	g.failTo[number] = code
}

// New starts a fake for the given phone number id and token.
func New(t testing.TB, phoneNumberID, token string) *Graph {
	g := &Graph{PhoneNumberID: phoneNumberID, Token: token, numbers: map[string]string{phoneNumberID: token},
		display: map[string]string{phoneNumberID: "+1 555-000-1111"}, keys: map[string]string{}}
	g.Server = httptest.NewServer(http.HandlerFunc(g.serve))
	t.Cleanup(g.Close)
	return g
}

// SetHealth is how the fake says a number is: its status and quality.
func (g *Graph) SetHealth(phoneNumberID, status, quality string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.health == nil {
		g.health = map[string][2]string{}
	}
	g.health[phoneNumberID] = [2]string{status, quality}
}

// Revoke ends a number's token: every call with it is refused.
func (g *Graph) Revoke(phoneNumberID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.numbers[phoneNumberID] = "another"
}

// AddNumber makes the fake know another phone number (a tenant's own).
func (g *Graph) AddNumber(phoneNumberID, token, display string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.numbers[phoneNumberID], g.display[phoneNumberID] = token, display
}

// FlowsKey is the Flows public key uploaded to a number ("" if none).
func (g *Graph) FlowsKey(phoneNumberID string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.keys[phoneNumberID]
}

// variables counts a body's variables, one used twice once.
func variables(text string) int {
	seen := map[string]bool{}
	for _, part := range strings.Split(text, "{{")[1:] {
		name, _, _ := strings.Cut(part, "}}")
		seen[name] = true
	}
	return len(seen)
}

func refuse(w http.ResponseWriter, status int, code int, msg string) {
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"error":{"message":%q,"code":%d,"fbtrace_id":"fake"}}`, msg, code)
}

func (g *Graph) serve(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) > 0 && strings.HasPrefix(parts[0], "v") && len(parts) > 1 {
		parts = parts[1:] // a version prefix in the base URL
	}
	if g.serveMedia(w, r, parts) {
		return
	}
	g.mu.Lock()
	token, known := g.numbers[parts[0]]
	anyToken := false
	for _, tok := range g.numbers {
		anyToken = anyToken || r.Header.Get("Authorization") == "Bearer "+tok
	}
	g.mu.Unlock()
	if len(parts) == 2 && parts[1] == "message_templates" && anyToken {
		g.serveTemplates(w, r, parts[0])
		return
	}
	if !known || r.Header.Get("Authorization") != "Bearer "+token {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid OAuth access token.","type":"OAuthException","code":190}}`))
		return
	}
	pnid := parts[0]
	switch {
	case r.Method == http.MethodGet && len(parts) == 1:
		g.mu.Lock()
		d, h := g.display[pnid], g.health[pnid]
		g.mu.Unlock()
		if h[0] == "" {
			h = [2]string{"CONNECTED", "GREEN"}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"display_phone_number":%q,"verified_name":"Fake","id":%q,"status":%q,"quality_rating":%q}`, d, pnid, h[0], h[1]) //nolint:gosec // a test fake answering JSON
		return
	case r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "whatsapp_business_encryption":
		if err := r.ParseForm(); err != nil || !strings.Contains(r.PostForm.Get("business_public_key"), "PUBLIC KEY") {
			refuse(w, http.StatusBadRequest, 100, "Invalid parameter")
			return
		}
		g.mu.Lock()
		g.keys[pnid] = r.PostForm.Get("business_public_key")
		g.mu.Unlock()
		_, _ = w.Write([]byte(`{"success":true}`))
		return
	case r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "media":
		g.serveUpload(w, r)
		return
	case r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "messages":
	default:
		http.NotFound(w, r)
		return
	}
	var m struct {
		To      string                `json:"to"`
		Type    string                `json:"type"`
		Text    struct{ Body string } `json:"text"`
		Context struct {
			MessageID string `json:"message_id"`
		} `json:"context"`
		Image struct {
			ID      string `json:"id"`
			Link    string `json:"link"`
			Caption string `json:"caption"`
		} `json:"image"`
		Interactive struct {
			Type   string `json:"type"`
			Header *struct {
				Type  string              `json:"type"`
				Image struct{ ID string } `json:"image"`
			} `json:"header"`
			Body   struct{ Text string } `json:"body"`
			Action struct {
				Name    string `json:"name"`
				Buttons []struct {
					Reply struct{ ID, Title string } `json:"reply"`
				} `json:"buttons"`
				Button   string `json:"button"`
				Sections []struct {
					Title string `json:"title"`
					Rows  []struct {
						ID          string `json:"id"`
						Title       string `json:"title"`
						Description string `json:"description"`
					} `json:"rows"`
				} `json:"sections"`
				Parameters struct {
					Version string `json:"flow_message_version"`
					Token   string `json:"flow_token"`
					Name    string `json:"flow_name"`
					Display string `json:"display_text"`
					URL     string `json:"url"`
					CTA     string `json:"flow_cta"`
					Action  string `json:"flow_action"`
					Payload struct {
						Screen string         `json:"screen"`
						Data   map[string]any `json:"data"`
					} `json:"flow_action_payload"`
				} `json:"parameters"`
			} `json:"action"`
		} `json:"interactive"`
		Template struct {
			Name       string `json:"name"`
			Components []struct {
				Type       string `json:"type"`
				SubType    string `json:"sub_type"`
				Parameters []struct {
					Type    string `json:"type"`
					Text    string `json:"text"`
					Payload string `json:"payload"`
				} `json:"parameters"`
			} `json:"components"`
		} `json:"template"`
	}
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	g.mu.Lock()
	fail, failTo, delay := g.Fail, g.failTo[m.To], g.delay
	g.mu.Unlock()
	if delay > 0 {
		time.Sleep(delay) // a slow Graph API
	}
	if failTo != 0 {
		refuse(w, http.StatusBadRequest, failTo, "refused by the fake")
		return
	}
	if fail != 0 && (fail != 131047 || m.Type != "template") {
		refuse(w, http.StatusBadRequest, fail, "refused by the fake")
		return
	}
	s := Sent{From: pnid, To: m.To, Type: m.Type, ReplyTo: m.Context.MessageID}
	switch m.Type {
	case "text":
		s.Text = m.Text.Body
	case "image":
		if m.Image.ID != "" {
			var ok bool
			if s.Picture, ok = g.picture(m.Image.ID); !ok || len([]rune(m.Image.Caption)) > 1024 {
				refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
				return
			}
			s.Text = m.Image.Caption
			break
		}
		if !strings.HasPrefix(m.Image.Link, "https://") || len([]rune(m.Image.Caption)) > 1024 {
			refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
			return
		}
		s.Image, s.Text = m.Image.Link, m.Image.Caption
	case "interactive":
		s.Text = m.Interactive.Body.Text
		if h := m.Interactive.Header; h != nil {
			// A picture goes over buttons or a link alone.
			var ok bool
			if s.Picture, ok = g.picture(h.Image.ID); !ok || h.Type != "image" || (m.Interactive.Type != "button" && m.Interactive.Type != "cta_url") {
				refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
				return
			}
		}
		if n := len(m.Interactive.Action.Buttons); m.Interactive.Type == "button" && (n == 0 || n > 3) {
			refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
			return
		}
		for _, b := range m.Interactive.Action.Buttons {
			s.Buttons = append(s.Buttons, whatsapp.Button{ID: b.Reply.ID, Title: b.Reply.Title})
		}
		if m.Interactive.Type == "list" {
			// WhatsApp's limits: a button of 20, ten rows, titles of 24, descriptions of 72.
			a := m.Interactive.Action
			if a.Button == "" || len([]rune(a.Button)) > 20 || len(a.Sections) == 0 || (len(a.Sections) > 1 && a.Sections[0].Title == "") {
				refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
				return
			}
			s.ListButton = a.Button
			for _, sec := range a.Sections {
				for _, r := range sec.Rows {
					if r.ID == "" || len([]rune(r.Title)) > 24 || len([]rune(r.Description)) > 72 {
						refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
						return
					}
					s.List = append(s.List, whatsapp.ListRow{ID: r.ID, Title: r.Title, Description: r.Description})
				}
			}
			if len(s.List) == 0 || len(s.List) > 10 {
				refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
				return
			}
		}
		if m.Interactive.Type == "cta_url" {
			p := m.Interactive.Action.Parameters
			if m.Interactive.Action.Name != "cta_url" || p.Display == "" || len([]rune(p.Display)) > 20 || !strings.HasPrefix(p.URL, "https://") {
				refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
				return
			}
			s.Link = &whatsapp.LinkButton{Title: p.Display, URL: p.URL}
		}
		if m.Interactive.Type == "flow" {
			p := m.Interactive.Action.Parameters
			if m.Interactive.Action.Name != "flow" || p.Version != "3" || p.Token == "" || p.Name == "" || p.CTA == "" || len(p.CTA) > 30 ||
				(p.Action != "navigate" && p.Action != "data_exchange") || (p.Action == "navigate" && (p.Payload.Screen == "" || len(p.Payload.Data) == 0)) {
				refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
				return
			}
			s.Flow, s.FlowToken, s.FlowScreen, s.FlowData, s.FlowAction = p.Name, p.Token, p.Payload.Screen, p.Payload.Data, p.Action
		}
	case "template":
		s.Template = m.Template.Name
		tpl, ok := g.named(m.Template.Name)
		if !ok {
			refuse(w, http.StatusBadRequest, 132001, "Template name does not exist in the translation")
			return
		}
		vars := map[string]string{}
		for _, c := range m.Template.Components {
			switch {
			case c.Type == "body":
				if len(c.Parameters) != len(tpl.Vars) {
					refuse(w, http.StatusBadRequest, 132000, "Number of parameters does not match the expected number of params")
					return
				}
				for i, p := range c.Parameters {
					if strings.ContainsAny(p.Text, "\n\t") || strings.Contains(p.Text, "     ") {
						refuse(w, http.StatusBadRequest, 132018, "Param text cannot have new-line/tab characters or more than 4 consecutive spaces")
						return
					}
					vars[tpl.Vars[i]] = p.Text
				}
			case c.Type == "button" && c.SubType == "quick_reply":
				for _, p := range c.Parameters {
					s.Payloads = append(s.Payloads, p.Payload)
				}
			case c.Type == "button" && c.SubType == "url":
				for _, p := range c.Parameters {
					if strings.ContainsAny(p.Text, "/?#") {
						refuse(w, http.StatusBadRequest, 131009, "Parameter value is not valid")
						return
					}
					s.URLParams = append(s.URLParams, p.Text)
				}
			}
		}
		s.Text = tpl.Render(vars)
	}
	g.mu.Lock()
	g.sent = append(g.sent, s)
	n := len(g.sent)
	g.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"messaging_product":"whatsapp","contacts":[{"input":%q,"wa_id":%q}],"messages":[{"id":"wamid.fake%d"}]}`, m.To, strings.TrimPrefix(m.To, "+"), n)
}

// SetFail makes sends fail with a Graph error code (0: succeed). 131047
// fails free-form messages only, as when the window has closed.
func (g *Graph) SetFail(code int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Fail = code
}

// SetDelay makes every send take d to be answered, as a slow Graph API.
func (g *Graph) SetDelay(d time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.delay = d
}

// Sent lists the messages to a number (all with "").
func (g *Graph) Sent(to string) []Sent {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []Sent
	for _, s := range g.sent {
		if to == "" || s.To == to {
			out = append(out, s)
		}
	}
	return out
}

// Last is the latest message to a number; it fails the test if none.
func (g *Graph) Last(t testing.TB, to string) Sent {
	t.Helper()
	s := g.Sent(to)
	if len(s) == 0 {
		t.Fatalf("nothing sent to %s", to)
	}
	return s[len(s)-1]
}

// Reset forgets what was sent.
func (g *Graph) Reset() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sent = nil
}

// Delivery builds a webhook body with one inbound message from a number
// (E.164) to the platform number. msg is the message object without from
// and id.
func Delivery(phoneNumberID, from, id string, msg map[string]any) []byte {
	msg["from"] = strings.TrimPrefix(from, "+")
	msg["id"] = id
	msg["timestamp"] = "1759800000"
	body, _ := json.Marshal(map[string]any{"object": "whatsapp_business_account", "entry": []any{map[string]any{
		"id": "WABA", "changes": []any{map[string]any{"field": "messages", "value": map[string]any{
			"messaging_product": "whatsapp",
			"metadata":          map[string]any{"display_phone_number": "15550001111", "phone_number_id": phoneNumberID},
			"contacts":          []any{map[string]any{"profile": map[string]any{"name": "Someone"}, "wa_id": strings.TrimPrefix(from, "+")}},
			"messages":          []any{msg},
		}}},
	}}})
	return body
}

// Audio is an inbound audio message; voice marks a voice note.
func Audio(mediaID, mime string, voice bool) map[string]any {
	return map[string]any{"type": "audio", "audio": map[string]any{"id": mediaID, "mime_type": mime, "voice": voice}}
}

// Image is an inbound photo (mediaID, as AddMedia made it known) with a
// caption.
func Image(mediaID, mime, caption string) map[string]any {
	img := map[string]any{"id": mediaID, "mime_type": mime}
	if caption != "" {
		img["caption"] = caption
	}
	return map[string]any{"type": "image", "image": img}
}

// Document is an inbound file (mediaID, as AddMedia made it known) with
// its file name and a caption.
func Document(mediaID, mime, filename, caption string) map[string]any {
	doc := map[string]any{"id": mediaID, "mime_type": mime, "filename": filename}
	if caption != "" {
		doc["caption"] = caption
	}
	return map[string]any{"type": "document", "document": doc}
}

// Location is an inbound shared location (WhatsApp's location message).
func Location(lat, lng float64) map[string]any {
	return map[string]any{"type": "location", "location": map[string]any{"latitude": lat, "longitude": lng}}
}

// Text is an inbound text message.
func Text(body string) map[string]any {
	return map[string]any{"type": "text", "text": map[string]any{"body": body}}
}

// ListReply is a row chosen from a list message.
func ListReply(id, title string) map[string]any {
	return map[string]any{"type": "interactive", "interactive": map[string]any{"type": "list_reply", "list_reply": map[string]any{"id": id, "title": title}}}
}

// ButtonReply is a tapped interactive reply button.
func ButtonReply(id, title string) map[string]any {
	return map[string]any{"type": "interactive", "interactive": map[string]any{"type": "button_reply", "button_reply": map[string]any{"id": id, "title": title}}}
}

// QuickReply is a tapped template quick-reply button.
func QuickReply(payload, text string) map[string]any {
	return map[string]any{"type": "button", "button": map[string]any{"payload": payload, "text": text}}
}

// FlowCompleted is the message WhatsApp sends when a person completes a
// Flow (interactive nfm_reply), carrying the flow token.
func FlowCompleted(token string) map[string]any {
	resp, _ := json.Marshal(map[string]any{"flow_token": token})
	return map[string]any{"type": "interactive", "context": map[string]any{"from": "15550001111", "id": "wamid.flow"},
		"interactive": map[string]any{"type": "nfm_reply", "nfm_reply": map[string]any{"name": "flow", "body": "Sent", "response_json": string(resp)}}}
}

// FlowRequest encrypts a Flows data endpoint request as the WhatsApp
// client does (version 3.0); open decrypts the endpoint's answer.
func FlowRequest(t testing.TB, pub *rsa.PublicKey, action, screen, token string, data map[string]any) (body []byte, open func([]byte) map[string]any) {
	t.Helper()
	req := map[string]any{"version": "3.0", "action": action, "flow_token": token}
	if screen != "" {
		req["screen"] = screen
	}
	if data != nil {
		req["data"] = data
	}
	body, dec, err := whatsapp.EncryptFlowRequest(pub, req)
	if err != nil {
		t.Fatal(err)
	}
	return body, func(resp []byte) map[string]any {
		t.Helper()
		plain, err := dec(resp)
		if err != nil {
			t.Fatalf("the endpoint's answer does not decrypt: %v (%q)", err, resp)
		}
		var out map[string]any
		if err := json.Unmarshal(plain, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
}

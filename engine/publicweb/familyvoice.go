package publicweb

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/voice"
)

// The family page's questions (docs/spec/voice.md §35, §36; V7): Ask by
// voice, and a box to type the same question, answered at once from the
// link's own children only, by the reader the school's WhatsApp answers
// use (schools.ReadFamilyAsk). A question records nothing.
//
// Only within the link: the children on it, while it lasts; 20 questions
// a day a link; a voice question up to 60 seconds, counted in the
// school's voice minutes; voice off (Settings › Voice, or the school's
// voice notes switch in Languages, which the function checks too) or used
// up, Ask by voice is hidden and the typed box stays. The recording is sent to the speech service
// and dropped: it is never stored, and neither it nor the words are
// logged.
//
// The public host stays narrow: it has the speech service (Speech, the
// same settings as the API's) and one database function more,
// taskiem_public_school_family_voice, which checks and counts a
// question; the answer is made here from what the page already reads.
// The audio never goes to the API (the inbox is one-way and drained every
// few seconds, too late for an answer the parent waits for).

const (
	// familyAskMaxSeconds is a question's length.
	familyAskMaxSeconds = 60
	// familyAskMaxBytes is a question's recording, at most.
	familyAskMaxBytes = 2 << 20
	// familyAskMaxText is a typed question, at most.
	familyAskMaxText = 200
	// familyAskTimeout is how long the speech service is waited for.
	familyAskTimeout = 30 * time.Second
)

// FamilyVoices checks and counts a family page's questions.
type FamilyVoices interface {
	// Question checks one question (kind voice or typed, of seconds) and,
	// with record, counts it: "ok", "expired", "off" (voice off or none
	// on the link), "over" (the school's month used up), "limited" (20
	// today), "" for a token nobody minted.
	Question(ctx context.Context, tokenHash []byte, kind string, seconds int, record bool) (string, error)
}

// DBFamilyVoices is FamilyVoices over the public role's function.
type DBFamilyVoices struct{ Pool *pgxpool.Pool }

// Question implements FamilyVoices.
func (d DBFamilyVoices) Question(ctx context.Context, h []byte, kind string, seconds int, record bool) (string, error) {
	var out *string
	if err := d.Pool.QueryRow(ctx, `SELECT taskiem_public_school_family_voice($1, $2, $3, $4)`, h, kind, seconds, record).Scan(&out); err != nil {
		return "", err
	}
	if out == nil {
		return "", nil
	}
	return *out, nil
}

// familyAsk is the page's question bar.
type familyAsk struct {
	Action string
	// Voice: Ask by voice is offered (shown by its script); Script is it.
	Voice  bool
	Script string
	// Names are whom it answers about: "Ada and Tolu".
	Names string
	// Answer is the answer to the question just asked; Error why there
	// is none.
	Answer *familyAnswerView
	Error  string
}

// familyAnswerView is an answer as the page shows it.
type familyAnswerView struct {
	Asked string        `json:"asked"`
	Lines []string      `json:"lines"`
	Link  *familyAction `json:"link,omitempty"`
	// Kind is what was asked: owe, result, when, other_child, or "".
	Kind string `json:"kind"`
}

// familyAction is the answer's one button.
type familyAction struct {
	URL   string `json:"url"`
	Label string `json:"label"`
}

// familyAskBar sets the page's question bar: the typed box always, Ask by
// voice where the speech service is here and the school's voice is on
// and left.
func (s *Server) familyAskBar(ctx context.Context, f *familyPageOf) {
	if len(f.d.Children) == 0 {
		return
	}
	a := &familyAsk{Action: f.d.Action, Names: schools.AskNames(f.askChildren())}
	if s.Speech != nil && s.FamilyVoice != nil {
		res, err := s.FamilyVoice.Question(ctx, schools.FamilyTokenHash(f.token), "voice", 0, false)
		if err == nil && res == "ok" {
			a.Voice, a.Script = true, assetNames["family-ask.js"]
		}
	}
	f.d.Ask = a
}

// askChildren are the link's children as the reader takes them: their
// open fees by term, account, invoice page and latest result, from the
// page's own data.
func (f familyPageOf) askChildren() []schools.AskChild {
	var out []schools.AskChild
	for _, st := range f.students {
		if st.Status != "active" {
			continue
		}
		c := schools.AskChild{ID: st.ID, Name: f.view.Names[st.ID.String()], Account: st.AccountNumber, Bank: st.BankName,
			AccountName: f.view.AccountNames[st.ID.String()]}
		if c.Name == "" {
			continue
		}
		for _, x := range f.invoices {
			if x.StudentID != st.ID || (x.Status != "sent" && x.Status != "part_paid" && x.Status != "overdue") {
				continue
			}
			owed := x.TotalKobo - x.PaidKobo
			if owed <= 0 {
				continue
			}
			c.Terms = append(c.Terms, schools.AskTerm{Term: x.Term, OwedKobo: owed, DueOn: x.DueOn})
			if c.Account == "" && c.PayLink == "" {
				c.PayLink = f.view.InvoiceLinks[x.ID.String()]
			}
		}
		if rs := f.view.Results[st.ID.String()]; len(rs) > 0 {
			c.Result = schools.AskResultOf(rs[0], "/s/"+f.token)
		}
		out = append(out, c)
	}
	return out
}

// familyAnswer answers a question from the link's children, with the one
// button the answer offers.
func (f familyPageOf) familyAnswer(asked string, now time.Time) *familyAnswerView {
	children := f.askChildren()
	a := schools.ReadFamilyAsk(asked, children, now)
	v := &familyAnswerView{Asked: asked, Lines: a.Lines, Kind: a.Kind}
	switch a.Kind {
	case schools.AskNone:
		v.Lines = []string{"I can answer how much is owed, when the fees are due and whether a result is out, for " + schools.AskNames(children) + ". For anything else, ask the school."}
	case schools.AskOther:
	case schools.AskResults:
		if len(a.Children) == 1 && a.Children[0].Result != nil && a.Children[0].Result.CardURL != "" {
			v.Link = &familyAction{URL: a.Children[0].Result.CardURL, Label: "See " + a.Children[0].FirstName() + "'s report card"}
		} else if len(a.Children) == 1 && a.Children[0].Result != nil && a.Children[0].Result.Since != "" {
			v.Link = &familyAction{URL: "/s/" + f.token + "?child=" + a.Children[0].ID.String() + "#fam-new-link", Label: "Get a new link"}
		}
	default:
		if len(a.Children) == 1 {
			c := a.Children[0]
			switch {
			case c.OwedKobo() > 0 && c.Account != "":
				v.Link = &familyAction{URL: "/s/" + f.token + "?child=" + c.ID.String() + "#fam-acct-h", Label: "Pay into " + c.FirstName() + "'s account"}
			case c.OwedKobo() > 0 && c.PayLink != "":
				v.Link = &familyAction{URL: c.PayLink, Label: "Pay " + c.FirstName() + "'s fees"}
			}
		}
	}
	// The reader's lines for the web: a card's link is the button.
	for i, l := range v.Lines {
		if j := strings.Index(l, " See "); j >= 0 && strings.Contains(l[j:], "/card/") {
			v.Lines[i] = l[:j]
		}
	}
	return v
}

// familyQuestionWords are a refusal's words, by the check's answer.
var familyQuestionWords = map[string]string{
	"limited": "That is the 20 questions this link takes today. Ask the school, or try again tomorrow.",
	"off":     "Asking by voice is not on here. Type the question instead.",
	"over":    "The school's voice is used up this month. Type the question instead.",
	"heard":   "Nothing was heard. Try again, closer to the phone, or type the question.",
	"failed":  "That could not be put in words just now. Type the question instead.",
	"long":    "A question is one minute at most.",
	"empty":   "Type a question first.",
}

// serveFamilyQuestion takes a question: POST /s/{token}/ask, typed (a
// form: q, child) or by voice (the recording as the body, from the page's
// script, answered as JSON).
func (s *Server) serveFamilyQuestion(w http.ResponseWriter, r *http.Request, token string) {
	ctx := r.Context()
	byVoice := strings.HasPrefix(r.Header.Get("Content-Type"), "audio/") || r.URL.Query().Get("voice") == "1"
	ip := formguard.HashIP(s.ipHashKey(), s.ClientIP(r), s.now())
	if s.Submissions != nil && !s.Submissions.Allow(hex.EncodeToString(ip[:])) {
		w.Header().Set("Retry-After", "60")
		if byVoice {
			writeAskJSON(w, http.StatusTooManyRequests, nil, "Too many requests from this connection. Please wait a few minutes and try again.")
			return
		}
		s.formNotice(w, r, http.StatusTooManyRequests, "Too many requests", [16]byte{}, "", "Too many requests from this connection. Please wait a few minutes and try again.")
		return
	}
	hash := schools.FamilyTokenHash(token)
	if byVoice {
		s.familyVoiceQuestion(w, r, token, hash)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "This could not be read. Please try again.", http.StatusBadRequest)
		return
	}
	f, ok := s.familyPage(w, r, token)
	if !ok {
		return
	}
	asked := clip(r.PostForm.Get("q"), familyAskMaxText)
	if f.d.Ask == nil {
		s.renderFamily(w, r, http.StatusOK, f)
		return
	}
	if asked == "" {
		f.d.Ask.Error = familyQuestionWords["empty"]
		s.renderFamily(w, r, http.StatusBadRequest, f)
		return
	}
	res, err := s.FamilyVoiceOr().Question(ctx, hash, "typed", 0, true)
	if err != nil {
		s.tryLater(w, r, "family page", err)
		return
	}
	switch res {
	case "ok":
		f.d.Ask.Answer = f.familyAnswer(asked, s.now())
		s.renderFamily(w, r, http.StatusOK, f)
	case "", "expired":
		http.Redirect(w, r, "/s/"+token, http.StatusSeeOther) //nolint:gosec // G710: a relative path; the token was checked against invoiceTokenRe
	default:
		f.d.Ask.Error = familyQuestionWords[res]
		s.renderFamily(w, r, http.StatusTooManyRequests, f)
	}
}

// FamilyVoiceOr is the question check, or one that lets every typed
// question through where none is set (a page with no database function:
// tests, a host without it).
func (s *Server) FamilyVoiceOr() FamilyVoices {
	if s.FamilyVoice != nil {
		return s.FamilyVoice
	}
	return typedOnly{}
}

type typedOnly struct{}

func (typedOnly) Question(_ context.Context, _ []byte, kind string, _ int, _ bool) (string, error) {
	if kind == "voice" {
		return "off", nil
	}
	return "ok", nil
}

// familyVoiceQuestion answers a question by voice as JSON: {asked, lines,
// link, kind} or {error}.
func (s *Server) familyVoiceQuestion(w http.ResponseWriter, r *http.Request, token string, hash []byte) {
	ctx := r.Context()
	if s.Speech == nil || s.FamilyVoice == nil {
		writeAskJSON(w, http.StatusConflict, nil, familyQuestionWords["off"])
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, familyAskMaxBytes))
	if err != nil || len(data) == 0 {
		writeAskJSON(w, http.StatusRequestEntityTooLarge, nil, familyQuestionWords["long"])
		return
	}
	defer clear(data)
	mime := media.AudioType(data)
	if mime == "" {
		writeAskJSON(w, http.StatusUnsupportedMediaType, nil, familyQuestionWords["failed"])
		return
	}
	dur, ok := voice.Duration(data, mime)
	if !ok {
		writeAskJSON(w, http.StatusBadRequest, nil, familyQuestionWords["failed"])
		return
	}
	if dur > familyAskMaxSeconds*time.Second+time.Second {
		writeAskJSON(w, http.StatusBadRequest, nil, familyQuestionWords["long"])
		return
	}
	seconds := min(familyAskMaxSeconds, int((dur+time.Second-1)/time.Second))
	// The page as the parent sees it, for the children and their figures.
	f, ok := s.familyPageQuiet(r, token)
	if !ok {
		writeAskJSON(w, http.StatusGone, nil, familyErrors["expired"])
		return
	}
	res, err := s.FamilyVoice.Question(ctx, hash, "voice", seconds, true)
	if err != nil {
		s.Logger.Warn("family page: a question by voice", "err", err)
		writeAskJSON(w, http.StatusServiceUnavailable, nil, familyQuestionWords["failed"])
		return
	}
	switch res {
	case "ok":
	case "", "expired":
		writeAskJSON(w, http.StatusGone, nil, familyErrors["expired"])
		return
	default:
		writeAskJSON(w, http.StatusTooManyRequests, nil, familyQuestionWords[res])
		return
	}
	// The children's first names help the service hear them; nothing else
	// of the family is sent.
	children := f.askChildren()
	var names []string
	for _, c := range children {
		names = append(names, c.FirstName())
	}
	audio := voice.Audio{Data: data, MimeType: mime, Prompt: strings.Join(names, ", ")}
	tctx, cancel := context.WithTimeout(ctx, familyAskTimeout)
	got, err := s.Speech.Transcribe(tctx, audio)
	cancel()
	if errors.Is(err, voice.ErrEmpty) || (err == nil && strings.TrimSpace(got.Text) == "") {
		writeAskJSON(w, http.StatusUnprocessableEntity, nil, familyQuestionWords["heard"])
		return
	}
	if err != nil {
		// The service's error only: never the words, never the sound.
		s.Logger.Warn("family page: transcribing a question", "provider", s.Speech.Name(), "err", err)
		writeAskJSON(w, http.StatusBadGateway, nil, familyQuestionWords["failed"])
		return
	}
	asked := clip(got.Text, familyAskMaxText)
	writeAskJSON(w, http.StatusOK, f.familyAnswer(asked, s.now()), "")
}

// familyPageQuiet reads the page's data with nothing written: false for a
// link that does not work.
func (s *Server) familyPageQuiet(r *http.Request, token string) (familyPageOf, bool) {
	rec := &discard{h: http.Header{}}
	f, ok := s.familyPage(rec, r, token)
	return f, ok
}

// discard is a ResponseWriter that keeps nothing.
type discard struct{ h http.Header }

func (d *discard) Header() http.Header         { return d.h }
func (d *discard) Write(b []byte) (int, error) { return len(b), nil }
func (d *discard) WriteHeader(int)             {}

func writeAskJSON(w http.ResponseWriter, status int, a *familyAnswerView, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if a != nil {
		_ = json.NewEncoder(w).Encode(a)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

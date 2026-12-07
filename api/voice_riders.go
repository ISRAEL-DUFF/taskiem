package api

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Riders by voice (docs/spec/voice.md §9.3, D12, §33; V6). A rider says
// their step and it goes through at once, the way their tap goes
// (dispatch.RiderSay, dispatch.PressSaid: riderStepTx and press), so the
// business's side, the customer's messages, the cards and the diary are
// the tap's, with "said by voice" on the business's card and its order.
//
// Who is a rider here:
//
//   - a rider business (one that delivers for others, or holds delivery
//     orders from businesses it is linked with) on its own microphone, in
//     the app and on the web (POST /v1/voice/commands), and in a voice
//     note to Taskiem from its owner: read against the delivery orders it
//     holds; where = "delivery <reference>" (a delivery's page) fixes the
//     delivery;
//   - a rider reached on WhatsApp or Telegram (a riders row by phone, or a
//     rider business's owner writing to a business's own number): their
//     voice note is put in words and read against their deliveries for
//     that business (for every business on Taskiem's own number), counted
//     in the business's voice allowance; the reply ends "Wrong one? Reply
//     WRONG and <business> is told."
//
// The words, English and Pidgin: picked up ("I don pick am", "got it"),
// on my way ("I dey come", "I dey go Yaba": before pickup it tells the
// business, after it nothing new is sent), at the door ("I don reach",
// "I'm outside"), delivered ("dropped", "I don deliver am", "handed
// over"), customer not home ("no one is answering", "customer no dey"),
// can't ("I can't take it", an offer), I'll take it (an offer), and cash
// ("collected 18,500", alone or with delivered). Which delivery: the
// reference said, else the area or the business said, else the only one
// at the step the word moves from; two or more are asked ("Which one did
// you deliver?", a tap each and Neither). Delivered where the business
// asks for a photo waits for it (ask photo): the step happens when the
// photo is sent the usual way (POST /v1/trade-orders/{id}/delivered).
// Cash that is what is due is recorded with Delivered; any other figure
// is asked (ask cash), nothing recorded until answered; short is told to
// the business. Nothing a rider says is undone: "Wrong one?" (POST
// /v1/voice/commands/{id}/wrong, WRONG on WhatsApp within 30 minutes)
// tells the business, which puts it right.
//
// The business's order shows the steps said by voice (said: the words,
// when, the step, who). Its recording is the rider's, kept in the rider's
// own business, and is not played to the business: a recording crossing
// from one business's storage to another's is left out on purpose.

const (
	// voiceRiderKind is what a rider's command made: a step on the
	// rider's delivery order (made_id).
	voiceRiderKind = "delivery_step"
	// voiceWrongApp is how long the app offers Wrong one? after a step;
	// voiceWrongChat how long WRONG on WhatsApp reaches back.
	voiceWrongApp  = 24 * time.Hour
	voiceWrongChat = 30 * time.Minute
)

// VoiceDelivery is a rider's delivery a command moved (or waits on): its
// reference, the business it is for, its area, the step said and who was
// told (the customer's first name, or the business).
type VoiceDelivery struct {
	Ref      string `json:"ref"`
	Business string `json:"business"`
	Area     string `json:"area,omitempty"`
	Step     string `json:"step"`
	Told     string `json:"told,omitempty"`
	// CashKobo: cash said with Delivered, recorded once the photo is sent.
	CashKobo int64 `json:"cash_kobo,omitempty"`
	// WrongAt: Wrong one? was sent.
	WrongAt *time.Time `json:"wrong_at,omitempty"`
}

// --- the words ---

// riderSaid is what a rider's words say: the action (a dispatch action,
// Coming or NotHome), cash said and whether short, the words without the
// cash (for the reference, the area, the business), and whether
// something like a reference was said.
type riderSaid struct {
	action   string
	cashKobo int64
	short    bool
	rest     string
	refLike  bool
}

var riderStepWords = []struct {
	action string
	re     *regexp.Regexp
}{
	{dispatch.NotHome, regexp.MustCompile(`\bnot\s+(?:at\s+)?home\b|\b(?:no\s*one|nobody|no\s+body)\s+(?:is\s+|dey\s+)?(?:answering|picking|at\s+home|home|there|for\s+house)\b` +
		`|\bcustomer\s+(?:no\s+dey|(?:is\s+)?not\s+(?:there|around|picking|answering|reachable)|isn'?t\s+(?:there|home|around|picking|answering))\b|\bnot\s+answering\b|\bno\s+dey\s+(?:house|home)\b|\bnobody\s+dey\b`)},
	{dispatch.Cant, regexp.MustCompile(`\b(?:can'?t|cannot|can\s+not)\s+(?:take|do|carry|make)\s+(?:it|this|that|am)\b|\bno\s+fit\s+(?:take|carry|do)\b`)},
	{dispatch.Accept, regexp.MustCompile(`\b(?:i'?ll|i\s+will)\s+take\s+it\b|\bi\s+go\s+(?:take|carry)\s+am\b|\baccept(?:ed)?\b`)},
	{dispatch.Delivered, regexp.MustCompile(`\bdelivered\b|\bdeliver\s+am\b|\bdropped(?:\s+(?:it|off|am))?\b|\bdon\s+(?:deliver|drop)\b|\bhanded\s+(?:it\s+)?over\b|\bgave\s+(?:it\s+)?to\s+(?:the\s+)?customer\b`)},
	{dispatch.Arrived, regexp.MustCompile(`\bat\s+the\s+(?:door|gate)\b|\bdon\s+reach\b|\b(?:i'?m|i\s+am|i\s+dey)\s+(?:outside|here|there)\b|\barrived\b|\bi(?:'ve|\s+have)?\s+reached\b`)},
	{dispatch.PickedUp, regexp.MustCompile(`\bpicked\s+(?:it\s+|am\s+)?up\b|\bpicked\s+(?:it|am)\b|\bdon\s+pick\b|\bgot\s+it\b|\bi\s+have\s+it\b|\bcollected\s+(?:it|the\s+(?:package|order|parcel|food|goods))\b`)},
	{dispatch.Coming, regexp.MustCompile(`\bon\s+my\s+way\b|\bdey\s+(?:come|go|road)\b|\b(?:i'?m|i\s+am)\s+coming\b|\bheading\s+(?:there|to|out)\b|\bon\s+the\s+way\b`)},
}

// riderCash is cash said: "collected 18,500", "received ₦18,500 cash",
// "I don collect 18500", "cash 18,500".
var riderCash = regexp.MustCompile(`(?:\b(?:collected|collect|received|receive|got|took)\b(?:\s+(?:the\s+)?cash(?:\s+of)?)?|\bcash(?:\s+of)?)\s*(?:₦|\bn|\bngn)?\s*(\d{1,3}(?:,\d{3})+|\d+(?:\.\d+)?)\s*(k\b|thousand\b)?(?:\s*naira)?(?:\s+(?:in\s+)?cash)?`)

// riderShort is cash said to be short of what is due.
var riderShort = regexp.MustCompile(`\bshort\b|\bno\s+reach\b|\bnot\s+(?:complete|enough|all)\b`)

// riderRefLike is a word with letters and figures in it: a reference.
var riderRefLike = regexp.MustCompile(`\b(?:tk[-\s]?)?[a-z]*\d[a-z0-9]*[a-z][a-z0-9]*\b|\b[a-z]+[a-z0-9]*\d[a-z0-9]*\b`)

// riderNorm is words as the rider words read them: lower case, the
// typographer's apostrophe plain.
func riderNorm(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.NewReplacer("’", "'", "‘", "'").Replace(s))), " ")
}

// readRiderWords reads a rider's words (numbers already figures); false
// when they say no step and no cash.
func readRiderWords(words string) (riderSaid, bool) {
	w := riderNorm(words)
	var rs riderSaid
	if m := riderCash.FindStringSubmatchIndex(w); m != nil {
		num := strings.ReplaceAll(w[m[2]:m[3]], ",", "")
		f, err := strconv.ParseFloat(num, 64)
		if err == nil && f > 0 {
			if m[4] >= 0 {
				f *= 1000
			}
			rs.cashKobo = int64(math.Round(f * 100))
		}
		w = strings.TrimSpace(w[:m[0]] + " " + w[m[1]:])
	}
	if riderShort.MatchString(w) && rs.cashKobo > 0 {
		rs.short = true
		w = riderShort.ReplaceAllString(w, " ")
	}
	for _, sw := range riderStepWords {
		if sw.re.MatchString(w) {
			rs.action = sw.action
			break
		}
	}
	if rs.action == "" {
		if rs.cashKobo == 0 {
			return rs, false
		}
		rs.action = dispatch.Cash
	}
	if rs.cashKobo > 0 && (rs.action == dispatch.Delivered || rs.action == dispatch.Arrived) {
		rs.action = dispatch.Cash
	}
	rs.rest = w
	for _, sw := range riderStepWords {
		w = sw.re.ReplaceAllString(w, " ")
	}
	rs.refLike = riderRefLike.MatchString(w)
	return rs, true
}

// riderCompact is words as letters and figures only, upper case: a
// reference spelled ("Q 7 R 8") reads as one.
func riderCompact(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// riderRefSaid reports whether ref (TK-Q7R8) is said in words: whole, or
// its part after the prefix.
func riderRefSaid(ref, words string) bool {
	c := riderCompact(words)
	whole := riderCompact(ref)
	if whole != "" && strings.Contains(c, whole) {
		return true
	}
	if _, tail, ok := strings.Cut(ref, "-"); ok {
		tail = riderCompact(tail)
		return len(tail) >= 4 && strings.Contains(c, tail)
	}
	return false
}

// --- which delivery ---

// riderJob is one of a rider's deliveries a word may be for: the rider
// business's order (linked) or the business's delivery (by phone).
type riderJob struct {
	tenant, delivery, order uuid.UUID
	ref, business, area     string
	// status, as dispatch names it: offered, accepted, picked_up,
	// arrived, delivered.
	status      string
	proof, door bool
}

// riderFrom are the statuses a word moves a delivery from, the first
// list preferred: Delivered is said at the door, else on the way.
func riderFrom(action string) [][]string {
	switch action {
	case dispatch.Accept, dispatch.Cant:
		return [][]string{{"offered"}}
	case dispatch.PickedUp:
		return [][]string{{"accepted"}}
	case dispatch.Coming:
		return [][]string{{"accepted"}, {"picked_up", "arrived"}}
	case dispatch.Arrived:
		return [][]string{{"picked_up"}, {"accepted"}}
	}
	return [][]string{{"arrived"}, {"picked_up"}}
}

// riderNone is the message for a word with no delivery it fits.
func riderNone(action string) string {
	switch action {
	case dispatch.Accept, dispatch.Cant:
		return "rider.voice.none_offer"
	case dispatch.PickedUp, dispatch.Coming:
		return "rider.voice.none_pickup"
	case dispatch.Arrived:
		return "rider.voice.none_on_way"
	}
	return "rider.voice.none_door"
}

// riderWhich is the question when more than one delivery fits.
func riderWhich(action string) string {
	switch action {
	case dispatch.Accept, dispatch.Cant:
		return "rider.voice.which_offer"
	case dispatch.PickedUp:
		return "rider.voice.which_picked_up"
	case dispatch.Coming:
		return "rider.voice.which_coming"
	case dispatch.Arrived:
		return "rider.voice.which_arrived"
	case dispatch.NotHome:
		return "rider.voice.which_not_home"
	}
	return "rider.voice.which_delivered"
}

// riderNamed reports whether words name a business ("Mama Put's", "the
// Ada one") or an area ("the Yaba one").
func riderNamed(name, words string) bool {
	name = riderNorm(strings.TrimSuffix(strings.TrimSuffix(name, "'s"), "’s"))
	if len(name) < 3 {
		return false
	}
	w := " " + strings.NewReplacer("'s", "", ",", " ", ".", " ").Replace(words) + " "
	if strings.Contains(w, " "+name+" ") {
		return true
	}
	// A business's first word ("Mama" of "Mama Put", "Ada" of "Ada
	// Stores"), when the name has more.
	if f := strings.Fields(name); len(f) > 1 && len(f[0]) >= 3 {
		return strings.Contains(w, " "+f[0]+" ")
	}
	return false
}

// riderPick is the delivery a word is for: the one whose reference was
// said (or the page's, fixed), else the area's or business's said, among
// those at the step it moves from; more than one (or a reference said
// that is none of them) is asked about; none, nothing fits.
func riderPick(jobs []riderJob, rs riderSaid, fixed string) (riderJob, []riderJob) {
	for _, j := range jobs {
		if fixed != "" && strings.EqualFold(j.ref, fixed) || fixed == "" && riderRefSaid(j.ref, rs.rest) {
			return j, nil
		}
	}
	var fits []riderJob
	for _, from := range riderFrom(rs.action) {
		for _, j := range jobs {
			if slices.Contains(from, j.status) {
				fits = append(fits, j)
			}
		}
		if len(fits) > 0 {
			break
		}
	}
	var named []riderJob
	for _, j := range fits {
		if riderNamed(j.area, rs.rest) || riderNamed(j.business, rs.rest) {
			named = append(named, j)
		}
	}
	if len(named) > 0 {
		fits = named
	}
	if len(fits) == 1 && (!rs.refLike || len(named) == 1) {
		return fits[0], nil
	}
	return riderJob{}, fits
}

// riderLinkedStatus is a rider business's delivery order's status as
// dispatch names it; "" for one no word moves.
func riderLinkedStatus(orderStatus string) string {
	switch orderStatus {
	case "received", "proposed":
		return "offered"
	case "accepted":
		return "accepted"
	case "dispatched", "on_the_way":
		return "picked_up"
	case links.OrderArrived:
		return "arrived"
	case "completed":
		return "delivered"
	}
	return ""
}

// riderLinkedJobs are a rider business's delivery orders still open.
func riderLinkedJobs(orders []links.Order) []riderJob {
	var out []riderJob
	for _, o := range orders {
		if o.Delivery == nil {
			continue
		}
		st := riderLinkedStatus(o.OrderStatus)
		if st == "" {
			continue
		}
		out = append(out, riderJob{order: o.ID, ref: o.Reference, business: o.BuyerName, area: o.Delivery.DropArea, status: st,
			proof: o.Delivery.ProofRequired, door: o.Delivery.DoorPayment})
	}
	return out
}

// riderIsTx reports whether the business in scope is a rider: it says it
// delivers, or holds delivery orders from a business.
func riderIsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	var is bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_orders WHERE tenant_id = $1 AND delivery_id IS NOT NULL)
		OR coalesce((SELECT delivers FROM business_profile WHERE tenant_id = $1), false)`, tenant).Scan(&is)
	return is, err
}

// --- the app's microphone (and a rider business's owner's voice note) ---

// voiceRider reads a command of a rider business as rider words; false
// when the words are none, or the business is no rider (read as any
// other command then).
func (s *Server) voiceRider(ctx context.Context, j voiceJob) (voiceEnd, bool) {
	if !s.Dispatch.Ready() || s.Store == nil {
		return voiceEnd{}, false
	}
	words := understanding.SpokenNumbers(j.words)
	rs, ok := readRiderWords(words)
	if !ok {
		return voiceEnd{}, false
	}
	var isRider bool
	var where, channel string
	var jobs []riderJob
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{j.tenant}, func(tx pgx.Tx) error {
		var err error
		if isRider, err = riderIsTx(ctx, tx, j.tenant); err != nil || !isRider {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT said_where, channel FROM voice_commands WHERE tenant_id = $1 AND id = $2`, j.tenant, j.id).Scan(&where, &channel); err != nil {
			return err
		}
		orders, err := links.ListOrdersTx(ctx, tx, true, 200)
		jobs = riderLinkedJobs(orders)
		return err
	})
	if err != nil {
		s.Logger.Warn("voice: reading a rider's words", "err", err)
		return voiceEnd{}, false
	}
	if !isRider {
		return voiceEnd{}, false
	}
	end := voiceEnd{words: j.words, action: "delivery." + rs.action}
	p, err := s.voicePrincipal(ctx, j)
	if err != nil || !p.Can(PermOrders) {
		end.state, end.line = "answered", "You can't move deliveries here: ask the owner"
		return end, true
	}
	l := s.chooseLang(ctx, j.tenant, webAddr(j.user), j.words)
	end.lang = l.Tag
	fixed := ""
	if ref, ok := strings.CutPrefix(strings.TrimSpace(where), "delivery "); ok {
		fixed = strings.TrimSpace(ref)
	}
	job, many := riderPick(jobs, rs, fixed)
	if job.order == uuid.Nil {
		if len(many) == 0 {
			end.state, end.line = "answered", tr(l.Tag, riderNone(rs.action))
			return end, true
		}
		// A rider's question: made_kind delivery_step, no delivery yet.
		end.state, end.madeKind = "unsorted", voiceRiderKind
		end.q = voiceQuestion{ask: "delivery", text: tr(l.Tag, riderWhich(rs.action))}
		end.reason = end.q.text
		for _, m := range many[:min(len(many), 6)] {
			label := m.ref
			if m.area != "" {
				label += " · " + m.area
			}
			end.q.choices = append(end.q.choices, VoiceChoice{Label: label, Value: m.ref})
		}
		end.q.choices = append(end.q.choices, VoiceChoice{Label: tr(l.Tag, "rider.voice.neither"), Value: "neither"})
		return end, true
	}
	end.madeKind, end.madeID = voiceRiderKind, &job.order
	dv := &VoiceDelivery{Ref: job.ref, Business: job.business, Area: job.area, Step: rs.action}
	end.delivery = dv
	end.answer = &VoiceAnswer{See: "delivery", SeeQuery: "ref=" + job.ref}
	delivering := rs.action == dispatch.Delivered || rs.action == dispatch.Cash
	// Delivered where the business asks for a photo waits for the photo,
	// the cash checked first: voice never skips proof.
	if delivering && job.proof && job.status != "delivered" {
		if job.door && !rs.short {
			due, err := s.Dispatch.RiderDue(ctx, j.tenant, job.order.String())
			if err != nil {
				return s.voiceRiderRefused(end, l.Tag, err), true
			}
			if due > 0 && rs.cashKobo != due {
				return s.voiceRiderCash(end, l.Tag, job.ref, due, rs.cashKobo), true
			}
			dv.CashKobo = rs.cashKobo
		}
		dv.Step = dispatch.Delivered
		end.state = "needs_photo"
		end.q = voiceQuestion{text: tr(l.Tag, "rider.voice.photo", "reference", job.ref)}
		end.reason = end.q.text
		return end, true
	}
	in := dispatch.SayIn{Action: rs.action, CashKobo: rs.cashKobo, Short: rs.short, AskCash: true,
		Said: dispatch.Said{Words: j.words, CommandID: &j.id, Channel: channel}}
	if in.Action == dispatch.Cash {
		in.Action = dispatch.Delivered
	}
	out, _, err := s.Dispatch.RiderSay(ctx, j.tenant, job.order.String(), in)
	var cd *dispatch.CashDiffers
	switch {
	case errors.As(err, &cd):
		return s.voiceRiderCash(end, l.Tag, job.ref, cd.DueKobo, cd.SaidKobo), true
	case err != nil:
		return s.voiceRiderRefused(end, l.Tag, err), true
	}
	end.state, end.line = voiceRiderLine(l.Tag, job.ref, out)
	dv.Step, dv.Told = voiceOr(out.Step, rs.action), out.Told
	if out.Step == dispatch.Accept || out.Step == dispatch.Cant || out.Step == dispatch.Coming || out.Step == dispatch.Short {
		dv.Told = out.Business
	}
	if dv.Step == dispatch.Cash {
		dv.Step = dispatch.Delivered
	}
	if out.Step != "" && p != nil {
		if diary := voiceRiderDiary(out, job.ref); diary != "" {
			s.diaryChange(ctx, p, diary)
		}
	}
	return end, true
}

// voiceRiderLine is a rider's word as the quiet line says it, and the
// state: recorded when it did something, answered when nothing new.
func voiceRiderLine(l lang.Tag, ref string, out dispatch.SayOut) (string, string) {
	told := voiceOr(out.Told, "the customer")
	switch out.Step {
	case dispatch.PickedUp:
		return "recorded", tr(l, "rider.voice.picked_up", "reference", ref, "told", told)
	case dispatch.Arrived:
		return "recorded", tr(l, "rider.voice.arrived", "reference", ref, "told", told)
	case dispatch.Delivered:
		return "recorded", tr(l, "rider.voice.delivered", "reference", ref, "told", told)
	case dispatch.Cash:
		return "recorded", tr(l, "rider.voice.cash", "reference", ref, "amount", storefront.FormatNaira(out.DueKobo), "told", told)
	case dispatch.NotHome:
		return "recorded", tr(l, "rider.voice.not_home", "reference", ref, "told", told, "business", out.Business)
	case dispatch.Coming:
		return "recorded", tr(l, "rider.voice.coming", "reference", ref, "business", out.Business)
	case dispatch.Accept:
		return "recorded", tr(l, "rider.voice.accept", "reference", ref, "business", out.Business)
	case dispatch.Cant:
		return "recorded", tr(l, "rider.voice.cant", "reference", ref, "business", out.Business)
	case dispatch.Short:
		return "recorded", tr(l, "rider.voice.short", "reference", ref, "amount", storefront.FormatNaira(out.CashKobo), "due", storefront.FormatNaira(out.DueKobo),
			"business", out.Business)
	}
	if out.OnWayAt != nil {
		return "answered", tr(l, "rider.voice.on_way_already", "told", told, "time", riderClock(*out.OnWayAt))
	}
	return "answered", tr(l, "rider.voice.already", "reference", ref)
}

// voiceRiderDiary is the rider business's diary line for a word.
func voiceRiderDiary(out dispatch.SayOut, ref string) string {
	switch out.Step {
	case dispatch.Coming:
		return fmt.Sprintf("On the way to pick up %s for %s (said by voice)", ref, out.Business)
	case dispatch.NotHome:
		return fmt.Sprintf("At the door with %s: customer not home (said by voice)", ref)
	case dispatch.Short:
		return fmt.Sprintf("Cash short for %s (said by voice)", ref)
	case dispatch.Cash:
		return deliveryStepWords(dispatch.Delivered, ref, out.Business) + " (said by voice)"
	}
	return deliveryStepWords(out.Step, ref, out.Business) + " (said by voice)"
}

// voiceRiderCash asks about cash said that is not what is due (or none
// said on an order paid at the door): all of it, short (when less was
// said), or typed.
func (s *Server) voiceRiderCash(end voiceEnd, l lang.Tag, ref string, due, said int64) voiceEnd {
	// Still the rider's delivery (made_kind delivery_step, made_id its
	// order): nothing is recorded until answered.
	end.state = "unsorted"
	if said > 0 {
		end.q = voiceQuestion{ask: "cash", text: tr(l, "rider.voice.cash_ask", "amount", storefront.FormatNaira(said), "reference", ref, "due", storefront.FormatNaira(due))}
	} else {
		end.q = voiceQuestion{ask: "cash", text: tr(l, "rider.voice.cash_ask_none", "reference", ref, "due", storefront.FormatNaira(due))}
	}
	end.reason = end.q.text
	end.q.choices = []VoiceChoice{{Label: tr(l, "rider.voice.cash_all", "due", storefront.FormatNaira(due)), Value: ref + " collected " + nairaWords(due)}}
	if said > 0 && said < due {
		end.q.choices = append(end.q.choices, VoiceChoice{Label: tr(l, "rider.voice.cash_short", "amount", storefront.FormatNaira(said)),
			Value: ref + " collected " + nairaWords(said) + " short"})
	}
	// Type it: the client opens typing and sends the amount as words.
	end.q.choices = append(end.q.choices, VoiceChoice{Label: tr(l, "rider.voice.cash_type"), Value: "type"})
	if end.delivery != nil {
		end.delivery.Step = dispatch.Delivered
	}
	return end
}

// voiceRiderRefused is a word dispatch refused, in its words.
func (s *Server) voiceRiderRefused(end voiceEnd, l lang.Tag, err error) voiceEnd {
	end.state = "answered"
	switch {
	case errors.Is(err, dispatch.ErrMove), errors.Is(err, storefront.ErrDecision):
		end.line = tr(l, "rider.refused", "reason", dispatchWords(err))
	case errors.Is(err, dispatch.ErrNoDelivery), errors.Is(err, links.ErrNotFound), errors.Is(err, links.ErrState):
		end.line = tr(l, "rider.no_delivery")
	default:
		s.Logger.Warn("voice: a rider's step", "err", err)
		end.state, end.reason = "unsorted", "Not done just now: try again, or tap the step"
		end.q = voiceQuestion{ask: "words", text: "I couldn't do that just now. Tell me again what you said?"}
	}
	return end
}

// voiceRiderAnswered is the words read again once a rider's question is
// answered: a delivery chosen, or the cash (a tap, or typed: the amount).
func (s *Server) voiceRiderAnswered(ctx context.Context, j voiceJob, ask, value, answer string) string {
	base := strings.TrimSpace(riderCash.ReplaceAllString(riderNorm(understanding.SpokenNumbers(j.words)), " "))
	base = strings.TrimSpace(riderShort.ReplaceAllString(base, " "))
	if strings.EqualFold(strings.TrimSpace(value), "type") {
		value = ""
	}
	if value != "" {
		return strings.TrimSpace(base + " " + value)
	}
	if ask == "cash" {
		amount := ""
		for _, en := range understanding.Read(understanding.SpokenNumbers(answer), understanding.Options{}).Entities {
			if en.Kind == understanding.KindAmount {
				if k, err := strconv.ParseInt(en.Value, 10, 64); err == nil && k > 0 {
					amount = nairaWords(k)
				}
				break
			}
		}
		if amount == "" {
			if k, ok := parseKobo(strings.TrimSpace(answer)); ok {
				amount = nairaWords(k)
			}
		}
		if amount != "" {
			ref := ""
			if dv := s.voiceDeliveryOf(ctx, j.tenant, j.id); dv != nil {
				ref = dv.Ref
			}
			return strings.TrimSpace(base + " " + ref + " collected " + amount)
		}
	}
	return strings.TrimSpace(base + " " + answer)
}

// voiceDeliveryOf is the delivery a command was about, as kept.
func (s *Server) voiceDeliveryOf(ctx context.Context, tenant, id uuid.UUID) *VoiceDelivery {
	var out *VoiceDelivery
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		said, err := s.voiceSaidTx(ctx, tx, tenant, id)
		out = said.Delivery
		return err
	})
	return out
}

// voiceWrongOpen reports whether Wrong one? may still be sent for v.
func voiceWrongOpen(v VoiceCommand) bool {
	if v.Delivery == nil || v.MadeKind != voiceRiderKind || v.State != "recorded" || v.Delivery.WrongAt != nil {
		return false
	}
	return time.Since(v.SaidAt) < voiceWrongApp
}

// voiceWrong is POST /v1/voice/commands/{id}/wrong: a rider's step said
// by voice was the wrong one. Nothing is undone (the customer was told at
// once): the business is told, and puts it right. Answers the command,
// wrong false, its line who was told.
func (s *Server) voiceWrong(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	v, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !v.CanSort {
		s.fail(w, r, fmt.Errorf("%w: only who said it, or who manages the business, says it was wrong", errForbidden))
		return
	}
	if !p.Can(PermOrders) {
		s.fail(w, r, fmt.Errorf("%w: saying a delivery's step was wrong needs %s", errForbidden, PermOrders))
		return
	}
	if !voiceWrongOpen(v) || v.MadeID == nil || !s.Dispatch.Ready() {
		s.fail(w, r, fmt.Errorf("%w: there is no step said by voice here to say was wrong", errConflict))
		return
	}
	out, err := s.Dispatch.RiderWrong(r.Context(), p.TenantID, v.MadeID.String(), id)
	if err != nil {
		s.fail(w, r, orderErr(err))
		return
	}
	l := s.chooseLang(r.Context(), p.TenantID, webAddr(v.By.ID), "").Tag
	err = s.tx(r, func(tx pgx.Tx) error {
		said, err := s.voiceSaidTx(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if said.Delivery == nil {
			said.Delivery = v.Delivery
		}
		now := time.Now()
		said.Delivery.WrongAt = &now
		said.Line = tr(l, "rider.voice.wrong_told", "business", out.Business)
		return s.voiceSetSaidTx(r.Context(), tx, p.TenantID, id, said)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, fmt.Sprintf("Told %s that %s's %q was wrong", out.Business, out.Reference, dispatch.StepWords(out.Step)))
	got, err := s.voiceGet(r, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// voiceRiderPhoto finishes the commands of a rider's order that wait for
// its photo, once the photo is sent (deliveryStep): the step is taken as
// said (with the cash said), kept as said by voice. ok false when none
// waits: the step is the tap's.
func (s *Server) voiceRiderPhoto(ctx context.Context, p *Principal, order uuid.UUID) (dispatch.SayOut, bool, error) {
	var out dispatch.SayOut
	type waiting struct {
		id    uuid.UUID
		words string
		ch    string
		dv    *VoiceDelivery
	}
	var list []waiting
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, words, channel FROM voice_commands WHERE tenant_id = $1 AND made_kind = $2 AND made_id = $3
			AND state = 'needs_photo' ORDER BY said_at`, p.TenantID, voiceRiderKind, order)
		if err != nil {
			return err
		}
		type row struct {
			id    uuid.UUID
			words map[string]any
			ch    string
		}
		got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.id, &x.words, &x.ch)
		})
		if err != nil {
			return err
		}
		for _, x := range got {
			wt := waiting{id: x.id, ch: x.ch}
			if x.words != nil {
				w, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.words)
				if err != nil && !errors.Is(err, pii.ErrErased) {
					return err
				}
				wt.words, _ = w.(string)
			}
			said, err := s.voiceSaidTx(ctx, tx, p.TenantID, x.id)
			if err != nil {
				return err
			}
			wt.dv = said.Delivery
			list = append(list, wt)
		}
		return nil
	})
	if err != nil || len(list) == 0 {
		return out, false, err
	}
	first := list[0]
	in := dispatch.SayIn{Action: dispatch.Delivered, Said: dispatch.Said{Words: first.words, CommandID: &first.id, Channel: first.ch}}
	if first.dv != nil {
		in.CashKobo = first.dv.CashKobo
	}
	out, _, err = s.Dispatch.RiderSay(ctx, p.TenantID, order.String(), in)
	if err != nil {
		return out, true, err
	}
	l := s.chooseLang(ctx, p.TenantID, webAddr(p.UserID), "").Tag
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		for i, wt := range list {
			said, err := s.voiceSaidTx(ctx, tx, p.TenantID, wt.id)
			if err != nil {
				return err
			}
			ref := ""
			if said.Delivery != nil {
				ref = said.Delivery.Ref
				said.Delivery.Step, said.Delivery.Told = dispatch.Delivered, out.Told
			}
			_, said.Line = voiceRiderLine(l, ref, out)
			if i > 0 {
				said.Line = tr(l, "rider.voice.already", "reference", ref)
			}
			said.Reason, said.Question, said.Choices = "", "", nil
			if err := s.voiceSetSaidTx(ctx, tx, p.TenantID, wt.id, said); err != nil {
				return err
			}
			state := "recorded"
			if i > 0 {
				state = "answered"
			}
			if _, err := tx.Exec(ctx, `UPDATE voice_commands SET state = $3, ask = NULL, sorted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 AND state = 'needs_photo'`,
				p.TenantID, wt.id, state); err != nil {
				return err
			}
		}
		return nil
	})
	return out, true, err
}

// --- what the rider and the business see ---

// RiderSaidLine is a step said by voice on a rider's own delivery order,
// from their commands: the words, when, the step, who said it, who was
// told, the command (to play), and whether Wrong one? was sent.
type RiderSaidLine struct {
	Words     string    `json:"words"`
	At        time.Time `json:"at"`
	Step      string    `json:"step"`
	CommandID uuid.UUID `json:"command_id"`
	By        string    `json:"by"`
	Told      string    `json:"told,omitempty"`
	Line      string    `json:"line,omitempty"`
	Playable  bool      `json:"playable"`
	// Wrong: Wrong one? may be sent for it (POST /v1/voice/commands/{id}/
	// wrong); WrongAt: it was sent.
	Wrong   bool       `json:"wrong"`
	WrongAt *time.Time `json:"wrong_at,omitempty"`
}

// riderSaidTx are the steps said by voice on one of the rider business's
// orders, oldest first.
func (s *Server) riderSaidTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) ([]RiderSaidLine, error) {
	rows, err := tx.Query(ctx, `SELECT `+voiceCols+` FROM voice_commands v LEFT JOIN users u ON u.id = v.user_id
		WHERE v.tenant_id = $1 AND v.made_kind = $2 AND v.made_id = $3 AND v.state IN ('recorded', 'answered', 'needs_photo') ORDER BY v.said_at, v.id`,
		tenant, voiceRiderKind, order)
	if err != nil {
		return nil, err
	}
	type row struct {
		v     VoiceCommand
		words map[string]any
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		v, w, err := scanVoice(r)
		return row{v, w}, err
	})
	if err != nil {
		return nil, err
	}
	out := []RiderSaidLine{}
	for _, x := range got {
		v := x.v
		if err := s.openVoice(ctx, tx, tenant, &v, x.words); err != nil {
			return nil, err
		}
		line := RiderSaidLine{Words: v.Words, At: v.SaidAt, CommandID: v.ID, By: v.By.Name, Line: v.Line, Playable: v.HasRecording}
		if v.Delivery != nil {
			line.Step, line.Told, line.Wrong, line.WrongAt = v.Delivery.Step, v.Delivery.Told, v.Wrong, v.Delivery.WrongAt
		}
		out = append(out, line)
	}
	return out, nil
}

// --- names ---

// riderStepNames are the step words sent with a rider's recording.
var riderStepNames = []string{"picked up", "on my way", "at the door", "delivered", "customer not home", "collected", "I don pick am", "I don reach", "I don deliver am"}

// riderSpeechHints are a rider business's words for the speech service:
// the businesses it delivers for, the references and areas it holds, and
// the step words. Never a customer's name.
func (s *Server) riderSpeechHints(ctx context.Context, tenant uuid.UUID) []string {
	var out []string
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		is, err := riderIsTx(ctx, tx, tenant)
		if err != nil || !is {
			return err
		}
		orders, err := links.ListOrdersTx(ctx, tx, true, 100)
		if err != nil {
			return err
		}
		out = riderHintsOf(riderLinkedJobs(orders))
		var buyers []string
		rows, err := tx.Query(ctx, `SELECT DISTINCT buyer_name FROM link_orders WHERE tenant_id = $1 AND delivery_id IS NOT NULL AND buyer_name <> '' LIMIT 30`, tenant)
		if err != nil {
			return err
		}
		if buyers, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		for _, b := range buyers {
			if !slices.Contains(out, b) {
				out = append([]string{b}, out...)
			}
		}
		if len(out) == 0 {
			out = append(out, riderStepNames...)
		}
		return nil
	})
	return out
}

// riderHintsOf are the businesses, references and areas of deliveries,
// then the step words.
func riderHintsOf(jobs []riderJob) []string {
	var out []string
	add := func(x string) {
		if x = strings.TrimSpace(x); x != "" && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	for _, j := range jobs {
		add(j.business)
	}
	for _, j := range jobs {
		add(j.ref)
		add(j.area)
	}
	for _, w := range riderStepNames {
		add(w)
	}
	return out
}

// riderPrompt is hints as a speech prompt, within its length.
func riderPrompt(hints []string) string {
	var b strings.Builder
	for _, h := range hints {
		if b.Len()+len(h)+2 > voicePromptMax {
			break
		}
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(h)
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String() + "."
}

// --- WhatsApp and Telegram: a rider's voice note to a business ---

// riderVoiceNote reads a voice note from a rider of the business (of any
// business, on Taskiem's own number) as their step words; false when the
// sender has no delivery or voice is not on for the business (the note
// is then read as any other).
func (s *Server) riderVoiceNote(ctx context.Context, ch chatChannel, wa *whatsapp.Platform, channel, addr string, in whatsapp.Inbound) (bool, error) {
	if !s.Dispatch.Ready() || in.Media == nil || in.Image != nil || in.Document != nil || s.Voice == nil || s.Voice.Provider == nil || s.Store == nil {
		return false, nil
	}
	phone := ""
	if channel == reach.WhatsApp {
		phone = addr
	}
	list, err := s.Dispatch.RiderDeliveries(ctx, phone, channel, addr)
	if err != nil {
		return false, err
	}
	own := ch.OwnTenant()
	list = slices.DeleteFunc(list, func(o dispatch.Open) bool { return own != uuid.Nil && o.Tenant != own })
	if len(list) == 0 {
		return false, nil
	}
	tenant := list[0].Tenant
	if own != uuid.Nil {
		tenant = own
	}
	tc, err := s.tenantChannel(ctx, tenant)
	if err != nil || !s.voiceOn(tc) {
		return false, err
	}
	var on bool
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		set, err := voiceSettingsTx(ctx, tx, tenant)
		on = set.On
		return err
	}); err != nil || !on {
		return false, err
	}
	l := s.chooseLang(ctx, tenant, addr, "").Tag
	say := func(id string, kv ...string) (bool, error) { return true, s.waSay(ctx, ch, addr, "", tr(l, id, kv...)) }
	if !s.limiter("rider-voice:"+addr, 30*time.Second, 10).Allow() {
		return say("voice.too_many")
	}
	data, _, _, err := s.fetchMedia(ctx, &chat{ch: ch, wa: wa, addr: addr, in: in}, in.Media, voiceMaxBytes)
	if errors.Is(err, whatsapp.ErrMediaTooLarge) {
		return say("voice.too_large")
	}
	if err != nil {
		s.Logger.Warn("dispatch: fetching a rider's voice note", "channel", channel, "err", err)
		return say("voice.failed")
	}
	mime, seconds, err := s.voiceMeasure(data, "")
	if err != nil {
		return say("voice.failed")
	}
	// Within the business's month (a rider has no day of their own here).
	limit, err := s.voiceMonthLimit(ctx, tenant)
	if err != nil {
		return true, err
	}
	var over bool
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		u, err := voiceUseTx(ctx, tx, tenant, uuid.Nil)
		over = limit > 0 && u.monthSeconds+seconds > limit*60
		return err
	}); err != nil {
		return true, err
	}
	if over {
		return say("rider.voice.over")
	}
	// The deliveries it may be for, with what the speech service is sent.
	var jobs []riderJob
	for _, o := range list {
		if o.Status == "declined" || o.Status == "passed" || o.Status == "withdrawn" || o.Status == "released" {
			continue
		}
		var v dispatch.View
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{o.Tenant}, func(tx pgx.Tx) error {
			var err error
			v, err = s.Dispatch.ViewTx(ctx, tx, o.Tenant, o.Delivery)
			return err
		}); err != nil {
			continue
		}
		jobs = append(jobs, riderJob{tenant: o.Tenant, delivery: o.Delivery, ref: v.Reference, business: v.Business, area: v.Area, status: o.Status, door: v.DueKobo > 0})
	}
	audio := voice.Audio{Data: data, MimeType: mime, Prompt: riderPrompt(riderHintsOf(jobs))}
	if info, ok := lang.Lookup(tc.Default); ok {
		audio.Language = info.Speech
	}
	tctx, cancel := context.WithTimeout(ctx, voiceTranscribeTimeout)
	got, terr := s.Voice.Provider.Transcribe(tctx, audio)
	cancel()
	clear(data)
	heard := func() {
		if err := s.Dispatch.Heard(ctx, tenant, channel, seconds); err != nil {
			s.Logger.Warn("dispatch: counting a rider's voice note", "err", err)
		}
	}
	words := strings.TrimSpace(got.Text)
	if terr != nil && !errors.Is(terr, voice.ErrEmpty) {
		s.Logger.Warn("dispatch: transcribing a rider's voice note", "provider", s.Voice.Provider.Name(), "err", terr)
		return say("voice.failed")
	}
	if words == "" {
		heard()
		return say("voice.empty")
	}
	l = s.chooseLang(ctx, tenant, addr, words).Tag
	rs, ok := readRiderWords(understanding.SpokenNumbers(words))
	if !ok {
		heard()
		return say("rider.voice.not_understood")
	}
	job, many := riderPick(jobs, rs, "")
	if job.delivery == uuid.Nil {
		heard()
		if len(many) == 0 {
			return say(riderNone(rs.action))
		}
		lines := []string{tr(l, riderWhich(rs.action))}
		for _, m := range many[:min(len(many), 6)] {
			line := m.ref
			if m.area != "" {
				line += " · " + whatsapp.SafeText(m.area)
			}
			if own == uuid.Nil {
				line += " · " + whatsapp.SafeText(m.business)
			}
			lines = append(lines, line)
		}
		return true, s.waSay(ctx, ch, addr, "", strings.Join(lines, "\n"))
	}
	in2 := dispatch.SayIn{Action: rs.action, CashKobo: rs.cashKobo, Short: rs.short,
		Said: dispatch.Said{Words: words, Channel: channel, Seconds: seconds}}
	if in2.Action == dispatch.Cash {
		in2.Action = dispatch.Delivered
	}
	out, err := s.Dispatch.PressSaid(ctx, job.tenant, job.delivery, in2)
	if out.SaidID == uuid.Nil {
		heard()
	}
	var cd *dispatch.CashDiffers
	switch {
	case errors.As(err, &cd):
		return say("rider.voice.cash_ask", "amount", storefront.FormatNaira(cd.SaidKobo), "reference", cd.Reference, "due", storefront.FormatNaira(cd.DueKobo))
	case errors.Is(err, dispatch.ErrMove), errors.Is(err, storefront.ErrDecision):
		return say("rider.refused", "reason", dispatchWords(err))
	case errors.Is(err, dispatch.ErrNoDelivery):
		return say("rider.no_delivery")
	case err != nil:
		return true, err
	}
	_, line := voiceRiderLine(l, job.ref, out)
	text := line
	if out.SaidID != uuid.Nil {
		text += "\n" + tr(l, "rider.voice.wrong_hint", "business", whatsapp.SafeText(out.Business))
	}
	if err := s.waSay(ctx, ch, addr, "", text); err != nil {
		return true, err
	}
	// What follows the step goes at once, not at the next tick.
	if err := s.waDrainOutbox(ctx, job.tenant); err != nil {
		s.Logger.Warn("dispatch: sending the next message", "err", err)
	}
	return true, nil
}

// riderWrongWord is WRONG from a rider: the step they said by voice last,
// within 30 minutes, was the wrong one; the business is told. false when
// the words are not WRONG, or the sender has no delivery.
func (s *Server) riderWrongWord(ctx context.Context, ch chatChannel, channel, addr, text string) (bool, error) {
	if !s.Dispatch.Ready() || normalizeCommand(text) != "wrong" {
		return false, nil
	}
	phone := ""
	if channel == reach.WhatsApp {
		phone = addr
	}
	list, err := s.Dispatch.RiderDeliveries(ctx, phone, channel, addr)
	if err != nil {
		return false, err
	}
	own := ch.OwnTenant()
	byTenant := map[uuid.UUID][]uuid.UUID{}
	var tenants []uuid.UUID
	for _, o := range list {
		if own != uuid.Nil && o.Tenant != own {
			continue
		}
		if _, ok := byTenant[o.Tenant]; !ok {
			tenants = append(tenants, o.Tenant)
		}
		byTenant[o.Tenant] = append(byTenant[o.Tenant], o.Delivery)
	}
	if len(tenants) == 0 {
		return false, nil
	}
	var best uuid.UUID
	var bestTenant uuid.UUID
	var bestAt time.Time
	for _, t := range tenants {
		id, at, ok, err := s.Dispatch.LastSaid(ctx, t, byTenant[t], voiceWrongChat)
		if err != nil {
			return true, err
		}
		if ok && at.After(bestAt) {
			best, bestTenant, bestAt = id, t, at
		}
	}
	l := s.chooseLang(ctx, tenants[0], addr, "").Tag
	if best == uuid.Nil {
		return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.voice.wrong_none"))
	}
	out, err := s.Dispatch.Wrong(ctx, bestTenant, best)
	if err != nil {
		return true, err
	}
	return true, s.waSay(ctx, ch, addr, "", tr(l, "rider.voice.wrong_told", "business", whatsapp.SafeText(out.Business)))
}

// orderSaidTx is what the riders of an order's deliveries said by voice,
// oldest first, as the business's order shows it.
func (s *Server) orderSaidTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) ([]dispatch.SaidLine, error) {
	if !s.Dispatch.Ready() {
		return nil, nil
	}
	list, err := s.Dispatch.ListTx(ctx, tx, tenant, dispatch.ListFilter{Order: &order})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	ids := make([]uuid.UUID, len(list))
	for i, x := range list {
		ids[i] = x.ID
	}
	m, err := s.Dispatch.SaidTx(ctx, tx, tenant, ids)
	if err != nil {
		return nil, err
	}
	var out []dispatch.SaidLine
	for _, lines := range m {
		out = append(out, lines...)
	}
	slices.SortFunc(out, func(a, b dispatch.SaidLine) int { return a.At.Compare(b.At) })
	return out, nil
}

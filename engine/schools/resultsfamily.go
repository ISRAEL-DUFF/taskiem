package schools

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Families and results (results step R7; docs/spec/school-results.md 10;
// docs/schools.md#results-and-families).
//
// Publishing a class tells each student's family, once, on the channels
// the family page's messages use (family.go): the result, with a fresh
// link to the family page, where its Results part shows the term and the
// report card; or, while the school holds results back (the set-up's
// Withhold) and the student is not cleared for the term (clearance.go),
// "<Name>'s First term result is ready. Please see the bursar to collect
// it.", with no score, grade or average, on the message or the page. Each
// is kept in school_result_notices.
//
// A held result goes by itself once the student is cleared: a payment
// counted (IssueReceipt), an override, a plan approved, the hourly
// chasing check (which catches anything else, such as a plan coming back
// into good standing), or the school turning withholding off. A family
// already sent a result keeps it whatever happens to the fees after.
//
// The family page is served by the public role, which opens nothing
// sealed. So each report card, when it is made, is also drawn as a PDF
// for the family (family_pdf), encrypted under a key of its own, which is
// sealed in the vault under the student (family_key). A link's view
// (FamilyView.Results) carries the key only for a result the family may
// see; the public host fetches the bytes through
// taskiem_public_school_family_card and opens them with that key.

// FamilyResult is one published term of a child's, as the family page
// shows it. A held one carries the term and nothing of the result.
type FamilyResult struct {
	TermID    uuid.UUID `json:"term_id"`
	Term      string    `json:"term"` // "First term 2026/2027"
	Class     string    `json:"class"`
	Published time.Time `json:"published"`
	Held      bool      `json:"held,omitempty"`
	CardID    uuid.UUID `json:"card_id,omitzero"`
	// Key opens the card's family copy (base64).
	Key       string   `json:"key,omitempty"`
	Average   *float64 `json:"average,omitempty"`
	Positions bool     `json:"positions,omitempty"`
	Position  int      `json:"position,omitempty"`
	Tied      bool     `json:"tied,omitempty"`
	Of        int      `json:"of,omitempty"`
	Passed    int      `json:"passed,omitempty"`
	Counted   int      `json:"counted,omitempty"`
	// Session is the session's figures at its last term (R8).
	Session *FamilySession `json:"session,omitempty"`
	// Since is what happened to it after the link that carries it was sent
	// (SinceCorrected or SinceReleased, "" for nothing): set by the page
	// that opens the link, never kept in it. What the link holds is then
	// out of date, and only a new link has the new card's key.
	Since string `json:"-"`
}

// What a family's older link does not know of a result.
const (
	SinceCorrected = "corrected"
	SinceReleased  = "released"
)

// FamilySession is a third term's session on the family page.
type FamilySession struct {
	Average  *float64 `json:"average"`
	Position int      `json:"position,omitempty"`
	Tied     bool     `json:"tied,omitempty"`
	Of       int      `json:"of,omitempty"`
}

// familyResultsMax is how many terms a child's Results part shows.
const familyResultsMax = 9

// --- a card's family copy ---

// SealFamilyPDF encrypts a card's family copy under a new key, bound to
// the card: the bytes and the key.
func SealFamilyPDF(card uuid.UUID, pdf []byte) ([]byte, []byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, nil, err
	}
	g, err := pdfCipher(key)
	if err != nil {
		return nil, nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return g.Seal(nonce, nonce, pdf, []byte("taskiem family card "+card.String())), key, nil
}

func pdfCipher(key []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// OpenFamilyPDF opens a card's family copy with the key from a family
// page's view (base64).
func OpenFamilyPDF(card uuid.UUID, key string, ct []byte) ([]byte, error) {
	k, err := base64.RawURLEncoding.DecodeString(key)
	if err != nil {
		return nil, err
	}
	g, err := pdfCipher(k)
	if err != nil {
		return nil, err
	}
	if len(ct) < g.NonceSize() {
		return nil, errors.New("schools: a short card copy")
	}
	return g.Open(nil, ct[:g.NonceSize()], ct[g.NonceSize():], []byte("taskiem family card "+card.String()))
}

// familyCopy draws a card for its family and seals it: the bytes, and the
// key sealed under the student's subject.
func (s *Schools) familyCopy(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, l cardLook, card uuid.UUID, d CardData, name, code, subject string) ([]byte, map[string]any, error) {
	raw, err := renderCards("Report card", l, []drawnCard{{data: d, name: name, code: code, made: s.now()}}, s.FamilyPageBase())
	if err != nil {
		return nil, nil, err
	}
	ct, key, err := SealFamilyPDF(card, raw)
	if err != nil {
		return nil, nil, err
	}
	env, err := s.Vault.SealUnderTx(ctx, tx, tenant, subject, "student", base64.RawURLEncoding.EncodeToString(key))
	if err != nil {
		return nil, nil, err
	}
	return ct, env, nil
}

// --- held or not ---

// heldBy is whether a student's published result for a term is held
// from their family now. What the family was told decides it: held until
// released, not held once sent or released. A result no family was told
// of yet (published before families were told) is held while the school
// withholds and the student is not cleared; a student the term's
// clearance does not know of is not held.
// The notice's state is read already ("" for none).
func (s *Schools) heldBy(ctx context.Context, tx pgx.Tx, tenant, student, term uuid.UUID, withhold bool, state string) (bool, error) {
	switch {
	case !withhold:
		return false, nil
	case state != "":
		return state == NoticeHeld, nil
	}
	c, err := s.Clearance(ctx, tx, tenant, student, term)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return c.Status != Cleared, nil
}

// familyResults are a child's published terms for a family page's view,
// newest first.
func (s *Schools) familyResults(ctx context.Context, tx pgx.Tx, tenant, student uuid.UUID, withhold bool) ([]FamilyResult, error) {
	rows, err := tx.Query(ctx, `SELECT c.id, c.term_id, c.card, c.family_key, r.published_at, coalesce(n.state, '')
		FROM school_report_cards c JOIN school_terms t ON t.id = c.term_id
		JOIN school_class_results r ON r.tenant_id = c.tenant_id AND r.term_id = c.term_id AND r.class_id = c.class_id AND r.state = 'published'
		LEFT JOIN school_result_notices n ON n.term_id = c.term_id AND n.student_id = c.student_id
		WHERE c.tenant_id = $1 AND c.student_id = $2 AND c.replaced_at IS NULL
		ORDER BY t.starts_on DESC, t.id LIMIT $3`, tenant, student, familyResultsMax)
	if err != nil {
		return nil, err
	}
	type kept struct {
		id, term  uuid.UUID
		card      []byte
		key       map[string]any
		published *time.Time
		state     string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (kept, error) {
		var k kept
		return k, r.Scan(&k.id, &k.term, &k.card, &k.key, &k.published, &k.state)
	})
	if err != nil {
		return nil, err
	}
	out := []FamilyResult{}
	for _, k := range list {
		var d CardData
		if err := json.Unmarshal(k.card, &d); err != nil {
			return nil, err
		}
		x := FamilyResult{TermID: k.term, Term: strings.TrimSpace(d.Term + " " + d.Session), Class: d.Class}
		if k.published != nil {
			x.Published = *k.published
		}
		held, err := s.heldBy(ctx, tx, tenant, student, k.term, withhold, k.state)
		if err != nil {
			return nil, err
		}
		if held {
			x.Held = true
			out = append(out, x)
			continue
		}
		x.Average, x.Positions, x.Passed, x.Counted = d.Average, d.Positions, d.Passed, d.Counted
		x.CardID = k.id
		if d.Positions {
			x.Position, x.Tied, x.Of = d.Position, d.Tied, d.Of
		}
		if y := d.Year; y != nil && y.Average != nil {
			x.Session = &FamilySession{Average: y.Average}
			if d.Positions {
				x.Session.Position, x.Session.Tied, x.Session.Of = y.Position, y.Tied, y.Of
			}
		}
		if k.key != nil {
			v, err := s.Vault.OpenTx(ctx, tx, tenant, k.key)
			switch {
			case errors.Is(err, pii.ErrErased):
			case err != nil:
				return nil, err
			default:
				if key, ok := v.(string); ok {
					x.Key = key
				}
			}
		}
		out = append(out, x)
	}
	return out, nil
}

// --- telling families ---

// Notice states.
const (
	NoticeSent     = "sent"
	NoticeHeld     = "held"
	NoticeReleased = "released"
)

// releasedWords is which words a released result goes with, by why it was:
// only fees paid are thanked for.
func releasedWords(reason string) string {
	switch reason {
	case ReasonPaid:
		return NoticeReleased
	case ReasonOverride, ReasonPlan:
		return wordsLet
	}
	return wordsUnheld
}

// wordsYear is a result message's words at a session's last term: the
// session's figures come with it (R8). Its notice is sent.
const wordsYear = "year"

// wordsLet is a held result's words when the school let it go though fees
// may still be owed (an override, a payment plan kept to): nothing says
// the fees are cleared.
const wordsLet = "let"

// wordsUnheld is a held result's words when it goes because the school
// stopped withholding: nothing was paid to thank them for.
const wordsUnheld = "unheld"

// resultWords are a result message's words, without the link.
func resultWords(kind, name, term string) string {
	switch kind {
	case wordsYear:
		return fmt.Sprintf("%s's %s result is ready, with the session's. See it and download the report card on your family page.", name, term)
	case NoticeHeld:
		return fmt.Sprintf("%s's %s result is ready. Please see the bursar to collect it. Your family page shows the fees.", name, term)
	case NoticeReleased:
		return fmt.Sprintf("%s's fees are cleared, thank you. The %s result is on your family page now.", name, term)
	case wordsUnheld:
		return fmt.Sprintf("%s's %s result is on your family page now.", name, term)
	case wordsLet:
		return fmt.Sprintf("The school has released %s's %s result. It is on your family page now, with any fees still owed.", name, term)
	case wordsLet + wordsYear:
		return fmt.Sprintf("The school has released %s's %s result, with the session's. It is on your family page now, with any fees still owed.", name, term)
	case NoticeReleased + wordsYear:
		return fmt.Sprintf("%s's fees are cleared, thank you. The %s result, with the session's, is on your family page now.", name, term)
	case wordsUnheld + wordsYear:
		return fmt.Sprintf("%s's %s result, with the session's, is on your family page now.", name, term)
	case "corrected":
		return fmt.Sprintf("%s's %s result was corrected. The new report card is on your family page.", name, term)
	}
	return fmt.Sprintf("%s's %s result is ready. See it and download the report card on your family page.", name, term)
}

// tellFamily sends one student's family a result message: the channels,
// and whether nobody was reached.
func (s *Schools) tellFamily(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, family *uuid.UUID, kind, key, name, term, by string) (map[string]int, bool, error) {
	if family == nil || s.FamilyPageBase() == "" {
		return map[string]int{}, true, nil
	}
	days, err := FamilyLinkDays(ctx, tx, tenant)
	if err != nil {
		return nil, false, err
	}
	words := resultWords(kind, name, term)
	sent, err := s.SendFamily(ctx, tx, tenant, *family, FamilyMessage{Purpose: "result", Key: key,
		Text: func(link string) string {
			return fmt.Sprintf("%s The link works for %d days: %s", words, days, link)
		},
		Short:    func(link string) string { return words + " " + link },
		Template: &whatsapp.TplFamilyLink,
		Vars:     func(link string) map[string]string { return FamilyLinkVars(words, days, link) }}, by)
	if err != nil {
		return nil, false, err
	}
	return sent.Channels, sent.Nobody, nil
}

// noticeTarget is a student with a current card in a published class.
type noticeTarget struct {
	student uuid.UUID
	family  *uuid.UUID
}

// toldFamilies are the families a step messaged, and whether anyone in
// each was reached.
type toldFamilies map[string]bool

func (f toldFamilies) note(x noticeTarget, reached bool) {
	key := "student " + x.student.String() // in no family: counted alone
	if x.family != nil {
		key = x.family.String()
	}
	f[key] = f[key] || reached
}

func (f toldFamilies) add(g toldFamilies) {
	for k, v := range g {
		f[k] = f[k] || v
	}
}

// counts are the families reached, and those not.
func (f toldFamilies) counts() (int, int) {
	n := 0
	for _, reached := range f {
		if reached {
			n++
		}
	}
	return n, len(f) - n
}

// tellClassFamilies tells the family of every student in a published
// class with a current card and no notice yet: the result, or "see the
// bursar" while it is held.
func (s *Schools) tellClassFamilies(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, by string) (toldFamilies, error) {
	setup, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	t, err := resultTerm(ctx, tx, tenant, &term)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT c.student_id, s.family_id FROM school_report_cards c JOIN school_students s ON s.id = c.student_id
		WHERE c.tenant_id = $1 AND c.term_id = $2 AND c.class_id = $3 AND c.replaced_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM school_result_notices n WHERE n.term_id = c.term_id AND n.student_id = c.student_id)
		ORDER BY c.made_at, c.id`, tenant, term, class)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (noticeTarget, error) {
		var x noticeTarget
		return x, r.Scan(&x.student, &x.family)
	})
	if err != nil {
		return nil, err
	}
	// Held: not cleared for the term; one the term's clearance does not
	// know of is not held (heldBy).
	held := map[uuid.UUID]bool{}
	if setup.Withhold && len(list) > 0 {
		l, err := s.TermClearance(ctx, tx, tenant, term, &class)
		if err != nil {
			return nil, err
		}
		for _, r := range l.Rows {
			held[r.StudentID] = r.Status != Cleared
		}
	}
	_, last, err := isLastTerm(ctx, tx, tenant, t)
	if err != nil {
		return nil, err
	}
	told := toldFamilies{}
	for _, x := range list {
		state := NoticeSent
		if setup.Withhold && held[x.student] {
			state = NoticeHeld
		}
		kind := state
		if state == NoticeSent && last {
			kind = wordsYear
		}
		name := s.studentName(ctx, tx, tenant, x.student)
		channels, nobody, err := s.tellFamily(ctx, tx, tenant, x.family, kind, "result:"+term.String()+":"+x.student.String()+":"+state, name, t.Label(), by)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_result_notices (tenant_id, term_id, student_id, class_id, family_id, state, channels, nobody, told_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (term_id, student_id) DO NOTHING`,
			tenant, term, x.student, class, x.family, state, channels, nobody, by); err != nil {
			return nil, err
		}
		told.note(x, !nobody)
	}
	return told, nil
}

// tellCorrected tells the families already sent a result whose child's own
// result a correction changed, of the cards it just made (makeCards): a
// card made again only for a classmate's sake is not theirs to hear of. A
// family nobody could be reached in is kept so, to be told by the hourly
// check (retellNobody): of the correction, or of the result itself when
// that never reached them either.
func (s *Schools) tellCorrected(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, made []cardDiff, by string) (toldFamilies, error) {
	t, err := resultTerm(ctx, tx, tenant, &term)
	if err != nil {
		return nil, err
	}
	ids := []uuid.UUID{}
	for _, x := range made {
		if x.own && !x.first {
			ids = append(ids, x.card.StudentID)
		}
	}
	rows, err := tx.Query(ctx, `SELECT c.id, c.student_id, s.family_id FROM school_report_cards c JOIN school_students s ON s.id = c.student_id
		JOIN school_result_notices n ON n.term_id = c.term_id AND n.student_id = c.student_id AND n.state IN ('sent', 'released')
		WHERE c.tenant_id = $1 AND c.term_id = $2 AND c.student_id = ANY($3) AND c.replaced_at IS NULL ORDER BY c.made_at, c.id`, tenant, term, ids)
	if err != nil {
		return nil, err
	}
	type corrected struct {
		card uuid.UUID
		noticeTarget
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (corrected, error) {
		var m corrected
		return m, r.Scan(&m.card, &m.student, &m.family)
	})
	if err != nil {
		return nil, err
	}
	told := toldFamilies{}
	for _, m := range list {
		channels, nobody, err := s.tellFamily(ctx, tx, tenant, m.family, "corrected", "result:"+term.String()+":"+m.student.String()+":corrected:"+m.card.String(),
			s.studentName(ctx, tx, tenant, m.student), t.Label(), by)
		if err != nil {
			return nil, err
		}
		if nobody {
			_, err = tx.Exec(ctx, `UPDATE school_result_notices SET corrected_at = now(), correction_untold = correction_untold OR NOT nobody,
				nobody = true, tries = 0, retried_at = now() WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`, tenant, term, m.student)
		} else {
			_, err = tx.Exec(ctx, `UPDATE school_result_notices SET corrected_at = now(), correction_untold = false, nobody = false, channels = $4
				WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`, tenant, term, m.student, channels)
		}
		if err != nil {
			return nil, err
		}
		told.note(m.noticeTarget, !nobody)
	}
	return told, nil
}

// releaseHeld sends each held result whose student is now cleared (or
// every held one, once the school no longer withholds), by itself: of one
// student, or of the whole school. It reports how many went.
func (s *Schools) releaseHeld(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, student *uuid.UUID, by string) (int, error) {
	q := `SELECT n.term_id, n.student_id, s.family_id FROM school_result_notices n JOIN school_students s ON s.id = n.student_id
		WHERE n.tenant_id = $1 AND n.state = 'held'`
	args := []any{tenant}
	if student != nil {
		q += ` AND n.student_id = $2`
		args = append(args, *student)
	}
	rows, err := tx.Query(ctx, q+` ORDER BY n.told_at, n.student_id`, args...)
	if err != nil {
		return 0, err
	}
	type held struct {
		term, student uuid.UUID
		family        *uuid.UUID
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (held, error) {
		var h held
		return h, r.Scan(&h.term, &h.student, &h.family)
	})
	if err != nil || len(list) == 0 {
		return 0, err
	}
	setup, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, h := range list {
		// Each in a savepoint of its own: one that fails is logged and
		// left for the next check, not holding up the rest (or failing
		// what called for the release).
		sp, err := tx.Begin(ctx)
		if err != nil {
			return n, err
		}
		went, err := s.releaseOne(ctx, sp, tenant, h.term, h.student, h.family, setup.Withhold, by)
		if err != nil {
			s.log().Warn("schools: releasing a held result", "student", h.student, "term", h.term, "err", err)
			if err := sp.Rollback(ctx); err != nil {
				return n, err
			}
			continue
		}
		if err := sp.Commit(ctx); err != nil {
			return n, err
		}
		if went {
			n++
		}
	}
	return n, nil
}

// HeldNow is how much is held for fees now: the results, the families they
// go to, and how many of those no message can reach.
type HeldNow struct {
	Results   int `json:"results"`
	Families  int `json:"families"`
	Unreached int `json:"unreached"`
}

// HeldNowOf counts what would go out were the school to stop withholding.
func (s *Schools) HeldNowOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (HeldNow, error) {
	rows, err := tx.Query(ctx, `SELECT n.student_id, s.family_id FROM school_result_notices n JOIN school_students s ON s.id = n.student_id
		WHERE n.tenant_id = $1 AND n.state = 'held'`, tenant)
	if err != nil {
		return HeldNow{}, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (noticeTarget, error) {
		var x noticeTarget
		return x, r.Scan(&x.student, &x.family)
	})
	if err != nil || len(list) == 0 {
		return HeldNow{}, err
	}
	ids := make([]uuid.UUID, len(list))
	for i, x := range list {
		ids[i] = x.student
	}
	nobody, err := s.unreachable(ctx, tx, tenant, ids)
	if err != nil {
		return HeldNow{}, err
	}
	told := toldFamilies{}
	for _, x := range list {
		told.note(x, !nobody[x.student])
	}
	out := HeldNow{Results: len(list)}
	out.Families, out.Unreached = told.counts()
	return out, nil
}

// releaseOne sends one held result, when its student is cleared or the
// school no longer withholds: whether it went.
func (s *Schools) releaseOne(ctx context.Context, tx pgx.Tx, tenant, term, student uuid.UUID, family *uuid.UUID, withhold bool, by string) (bool, error) {
	reason, kind := "not_held", wordsUnheld
	if withhold {
		c, err := s.Clearance(ctx, tx, tenant, student, term)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return false, err
		}
		if err == nil && c.Status != Cleared {
			return false, nil
		}
		if err == nil {
			reason, kind = c.Reason, releasedWords(c.Reason)
		}
	}
	t, err := resultTerm(ctx, tx, tenant, &term)
	if err != nil {
		return false, err
	}
	if t.last {
		kind += wordsYear // the session's figures come with it
	}
	// Claimed first, so two checks at once send it once.
	tag, err := tx.Exec(ctx, `UPDATE school_result_notices SET state = 'released', released_at = now(), released_reason = $4
		WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3 AND state = 'held'`, tenant, term, student, reason)
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	channels, nobody, err := s.tellFamily(ctx, tx, tenant, family, kind, "result:"+term.String()+":"+student.String()+":released",
		s.studentName(ctx, tx, tenant, student), t.Label(), by)
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE school_result_notices SET channels = $4, nobody = $5 WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`,
		tenant, term, student, channels, nobody)
	return err == nil, err
}

// releaseAfter is releaseHeld for one student after something that may
// clear them (a payment counted, an override, a plan approved), inside a
// savepoint: a release that fails is logged and left to the hourly check,
// never failing what cleared them.
func (s *Schools) releaseAfter(ctx context.Context, tx pgx.Tx, tenant, student uuid.UUID, by string) error {
	var has bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_result_notices WHERE tenant_id = $1 AND student_id = $2 AND state = 'held')`, tenant, student).Scan(&has); err != nil || !has {
		return err
	}
	sp, err := tx.Begin(ctx)
	if err != nil {
		return err
	}
	if _, err := s.releaseHeld(ctx, sp, tenant, &student, by); err != nil {
		s.log().Warn("schools: releasing a held result", "student", student, "err", err)
		return sp.Rollback(ctx)
	}
	return sp.Commit(ctx)
}

// --- what staff see ---

// FamilyNotice is what a student's family was told of a published term.
type FamilyNotice struct {
	StudentID uuid.UUID `json:"student_id"`
	Name      string    `json:"name"`
	// State is sent, held or released.
	State          string         `json:"state"`
	Channels       map[string]int `json:"channels"`
	Nobody         bool           `json:"nobody"`
	ToldAt         time.Time      `json:"told_at"`
	ReleasedAt     *time.Time     `json:"released_at"`
	ReleasedReason string         `json:"released_reason"`
	CorrectedAt    *time.Time     `json:"corrected_at"`
	// CorrectionUntold: the correction then reached nobody (the result
	// before it did). NoPhone, when nobody was reached: there is no
	// guardian with a phone; else the message itself could not be sent.
	CorrectionUntold bool `json:"correction_untold"`
	NoPhone          bool `json:"no_phone"`
	// While held: what is left to pay and the plan's state (for those who
	// see fees), and why the student is not cleared.
	BalanceKobo *int64 `json:"balance_kobo"`
	PlanState   string `json:"plan_state"`
	Reason      string `json:"reason"`
}

// ClassFamilies is what a published class's families were told.
type ClassFamilies struct {
	Withhold bool `json:"withhold"`
	Sent     int  `json:"sent"`
	Held     int  `json:"held"`
	Released int  `json:"released"`
	Nobody   int  `json:"nobody"`
	// Rows are the held, the released and those nobody could be reached
	// for, by name.
	Rows []FamilyNotice `json:"rows"`
}

// FamiliesPlan is what publishing an approved class would tell families.
type FamiliesPlan struct {
	Withhold bool     `json:"withhold"`
	Get      int      `json:"get"`
	Held     int      `json:"held"`
	Nobody   int      `json:"nobody"`
	Names    []string `json:"nobody_names"`
	// Families is how many families are messaged in all: Get and Held
	// count students, and brothers and sisters share a family.
	Families int `json:"families"`
}

// notices reads a class's (or one student's) notices.
func (s *Schools) notices(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, class, student *uuid.UUID, names map[uuid.UUID]string, fees bool) ([]FamilyNotice, error) {
	q := `SELECT student_id, state, channels, nobody, told_at, released_at, released_reason, corrected_at, correction_untold FROM school_result_notices WHERE tenant_id = $1 AND term_id = $2`
	args := []any{tenant, term}
	if class != nil {
		args = append(args, *class)
		q += fmt.Sprintf(` AND class_id = $%d`, len(args))
	}
	if student != nil {
		args = append(args, *student)
		q += fmt.Sprintf(` AND student_id = $%d`, len(args))
	}
	rows, err := tx.Query(ctx, q+` ORDER BY told_at, student_id`, args...)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (FamilyNotice, error) {
		var n FamilyNotice
		err := r.Scan(&n.StudentID, &n.State, &n.Channels, &n.Nobody, &n.ToldAt, &n.ReleasedAt, &n.ReleasedReason, &n.CorrectedAt, &n.CorrectionUntold)
		return n, err
	})
	if err != nil {
		return nil, err
	}
	untold := []uuid.UUID{}
	for _, n := range list {
		if n.Nobody {
			untold = append(untold, n.StudentID)
		}
	}
	noPhone, err := s.unreachable(ctx, tx, tenant, untold)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].NoPhone = list[i].Nobody && noPhone[list[i].StudentID]
	}
	// The held students' clearance: a class's at once, rather than one by
	// one.
	held := 0
	for _, n := range list {
		if n.State == NoticeHeld {
			held++
		}
	}
	var known map[uuid.UUID]Clearance
	if class != nil && held > 1 {
		l, err := s.TermClearance(ctx, tx, tenant, term, class)
		if err != nil {
			return nil, err
		}
		known = make(map[uuid.UUID]Clearance, len(l.Rows))
		for _, r := range l.Rows {
			known[r.StudentID] = r.Clearance
		}
	}
	for i := range list {
		n := &list[i]
		if n.Name = names[n.StudentID]; n.Name == "" {
			n.Name = s.studentName(ctx, tx, tenant, n.StudentID)
		}
		if n.Channels == nil {
			n.Channels = map[string]int{}
		}
		if n.State != NoticeHeld {
			continue
		}
		c, ok := known[n.StudentID]
		if !ok {
			// Not in the class's list (moved since): their own.
			var err error
			c, err = s.Clearance(ctx, tx, tenant, n.StudentID, term)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
		}
		n.Reason = c.Reason
		if fees {
			b := c.BalanceKobo
			n.BalanceKobo = &b
			if c.Plan != nil {
				n.PlanState = c.Plan.State
			}
		}
	}
	return list, nil
}

// classFamilies is what a published class's families were told.
func (s *Schools) classFamilies(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, fees bool) (*ClassFamilies, error) {
	setup, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	class := c.cs.ClassID
	list, err := s.notices(ctx, tx, tenant, c.term.ID, &class, nil, namesOf(c.students), fees)
	if err != nil {
		return nil, err
	}
	out := &ClassFamilies{Withhold: setup.Withhold, Rows: []FamilyNotice{}}
	for _, n := range list {
		switch n.State {
		case NoticeSent:
			out.Sent++
		case NoticeHeld:
			out.Held++
		case NoticeReleased:
			out.Released++
		}
		// A family sent the result but not told of its correction has it.
		if n.Nobody && !n.CorrectionUntold {
			out.Nobody++
		}
		if n.State != NoticeSent || n.Nobody {
			out.Rows = append(out.Rows, n)
		}
	}
	return out, nil
}

// familiesPlan is what publishing an approved class would tell families
// now: who gets the result, who is told to see the bursar, and who can't
// be reached (no family, or no guardian with a phone).
func (s *Schools) familiesPlan(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm) (*FamiliesPlan, error) {
	setup, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	out := &FamiliesPlan{Withhold: setup.Withhold, Names: []string{}}
	held := map[uuid.UUID]bool{}
	if setup.Withhold {
		class := c.cs.ClassID
		l, err := s.TermClearance(ctx, tx, tenant, c.term.ID, &class)
		if err != nil {
			return nil, err
		}
		for _, r := range l.Rows {
			held[r.StudentID] = r.Status != Cleared
		}
	}
	nobody, err := s.unreachable(ctx, tx, tenant, c.ids())
	if err != nil {
		return nil, err
	}
	taken := map[uuid.UUID]bool{}
	for _, st := range c.work.students {
		taken[st.StudentID] = st.Taken > 0
	}
	if out.Families, err = familiesOf(ctx, tx, tenant, c.ids(), func(id uuid.UUID) bool { return taken[id] && !nobody[id] }); err != nil {
		return nil, err
	}
	for _, st := range c.work.students {
		if st.Taken == 0 {
			continue // no card is made
		}
		switch {
		case nobody[st.StudentID]:
			out.Nobody++
			out.Names = append(out.Names, st.Name)
		case setup.Withhold && held[st.StudentID]:
			out.Held++
		default:
			out.Get++
		}
	}
	return out, nil
}

// familiesOf counts the families of the students counts says yes to.
func familiesOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, students []uuid.UUID, counts func(uuid.UUID) bool) (int, error) {
	rows, err := tx.Query(ctx, `SELECT id, family_id FROM school_students WHERE tenant_id = $1 AND id = ANY($2)`, tenant, students)
	if err != nil {
		return 0, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (noticeTarget, error) {
		var x noticeTarget
		return x, r.Scan(&x.student, &x.family)
	})
	if err != nil {
		return 0, err
	}
	f := toldFamilies{}
	for _, x := range list {
		if counts(x.student) {
			f.note(x, true)
		}
	}
	return len(f), nil
}

// familiesOfClasses is how many families publishing the classes would
// message: those of the students with a score, a guardian having a phone.
func (s *Schools) familiesOfClasses(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, classes []uuid.UUID) (int, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT e.student_id FROM school_enrollments e JOIN school_scores sc ON sc.term_id = e.term_id AND sc.student_id = e.student_id
		WHERE e.tenant_id = $1 AND e.term_id = $2 AND e.class_id = ANY($3)`, tenant, term, classes)
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	nobody, err := s.unreachable(ctx, tx, tenant, ids)
	if err != nil {
		return 0, err
	}
	return familiesOf(ctx, tx, tenant, ids, func(id uuid.UUID) bool { return !nobody[id] })
}

// unreachable are the students whose family no message can reach, as
// SendFamily finds it: no family, no guardian with a phone (or the
// guardians' details erased), or no family page to send.
func (s *Schools) unreachable(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, students []uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := tx.Query(ctx, `SELECT s.id, s.family_id, g.details FROM school_students s
		LEFT JOIN school_guardians g ON g.tenant_id = s.tenant_id AND g.family_id = s.family_id
		WHERE s.tenant_id = $1 AND s.id = ANY($2)`, tenant, students)
	if err != nil {
		return nil, err
	}
	type row struct {
		student uuid.UUID
		family  *uuid.UUID
		env     map[string]any
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.student, &x.family, &x.env)
	})
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]bool{}
	reached := map[uuid.UUID]bool{}
	for _, x := range list {
		if _, seen := out[x.student]; !seen {
			out[x.student] = true
		}
		if x.family == nil || x.env == nil || s.FamilyPageBase() == "" {
			continue
		}
		ok, seen := reached[*x.family]
		if !seen {
			// A guardian, of one family checked once however many
			// children it has.
			var d guardianSealed
			erased, err := s.open(ctx, tx, tenant, x.env, &d)
			if err != nil {
				return nil, err
			}
			ok = !erased && d.Phone != ""
			if ok {
				reached[*x.family] = true
			}
		}
		if ok {
			out[x.student] = false
		}
	}
	for id, v := range out {
		if !v {
			delete(out, id)
		}
	}
	return out, nil
}

// retellNobody tells again the families nobody could reach with a result
// (no guardian with a phone then, or messages over the allowance) once
// one can be: up to three tries, a day apart, within a month of the
// result. It reports how many reached someone.
func (s *Schools) retellNobody(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) (int, error) {
	rows, err := tx.Query(ctx, `SELECT n.term_id, n.student_id, s.family_id, n.state, n.released_reason, n.tries, n.correction_untold, COALESCE(extract(epoch FROM n.corrected_at)::bigint, 0)
		FROM school_result_notices n JOIN school_students s ON s.id = n.student_id
		WHERE n.tenant_id = $1 AND n.nobody AND n.tries < 3 AND s.family_id IS NOT NULL
		  AND greatest(n.told_at, n.corrected_at) > now() - interval '30 days' AND (n.retried_at IS NULL OR n.retried_at < now() - interval '1 day')
		ORDER BY n.told_at, n.student_id LIMIT 500`, tenant)
	if err != nil {
		return 0, err
	}
	type untold struct {
		term, student uuid.UUID
		family        *uuid.UUID
		state, reason string
		tries         int
		correction    bool
		corrected     int64
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (untold, error) {
		var x untold
		return x, r.Scan(&x.term, &x.student, &x.family, &x.state, &x.reason, &x.tries, &x.correction, &x.corrected)
	})
	if err != nil || len(list) == 0 {
		return 0, err
	}
	ids := make([]uuid.UUID, len(list))
	for i, x := range list {
		ids[i] = x.student
	}
	nobody, err := s.unreachable(ctx, tx, tenant, ids)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, x := range list {
		if nobody[x.student] {
			continue // still no one to tell: not a try
		}
		kind := x.state
		if x.state == NoticeReleased {
			kind = releasedWords(x.reason)
		}
		sp, err := tx.Begin(ctx)
		if err != nil {
			return n, err
		}
		reached, err := func() (bool, error) {
			t, err := resultTerm(ctx, sp, tenant, &x.term)
			if err != nil {
				return false, err
			}
			if _, last, err := isLastTerm(ctx, sp, tenant, t); err != nil {
				return false, err
			} else if last && x.state == NoticeSent {
				kind = wordsYear
			} else if last && x.state == NoticeReleased {
				kind += wordsYear
			}
			key := fmt.Sprintf("result:%s:%s:%s:again:%d", x.term, x.student, x.state, x.tries+1)
			if x.corrected > 0 {
				key = fmt.Sprintf("result:%s:%s:%s:corrected:%d:again:%d", x.term, x.student, x.state, x.corrected, x.tries+1)
			}
			if x.correction {
				kind = "corrected"
			}
			channels, none, err := s.tellFamily(ctx, sp, tenant, x.family, kind, key, s.studentName(ctx, sp, tenant, x.student), t.Label(), by)
			if err != nil {
				return false, err
			}
			_, err = sp.Exec(ctx, `UPDATE school_result_notices SET channels = $4, nobody = $5, correction_untold = correction_untold AND $5, tries = tries + 1, retried_at = now()
				WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`, tenant, x.term, x.student, channels, none)
			return !none, err
		}()
		if err != nil {
			s.log().Warn("schools: telling a family again", "student", x.student, "term", x.term, "err", err)
			if err := sp.Rollback(ctx); err != nil {
				return n, err
			}
			continue
		}
		if err := sp.Commit(ctx); err != nil {
			return n, err
		}
		if reached {
			n++
		}
	}
	return n, nil
}

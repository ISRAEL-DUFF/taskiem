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
}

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

// heldNow is whether a student's published result for a term is held
// from their family now: the school withholds, the family was not sent it
// already, and the student is not cleared for the term.
func (s *Schools) heldNow(ctx context.Context, tx pgx.Tx, tenant, student, term uuid.UUID, withhold bool) (bool, Clearance, error) {
	if !withhold {
		return false, Clearance{}, nil
	}
	var state string
	err := tx.QueryRow(ctx, `SELECT state FROM school_result_notices WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`, tenant, term, student).Scan(&state)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, Clearance{}, err
	}
	if state == "sent" || state == "released" {
		return false, Clearance{}, nil
	}
	c, err := s.Clearance(ctx, tx, tenant, student, term)
	if errors.Is(err, ErrNotFound) {
		return false, c, nil
	}
	if err != nil {
		return false, c, err
	}
	return c.Status != Cleared, c, nil
}

// familyResults are a child's published terms for a family page's view,
// newest first.
func (s *Schools) familyResults(ctx context.Context, tx pgx.Tx, tenant, student uuid.UUID, withhold bool) ([]FamilyResult, error) {
	rows, err := tx.Query(ctx, `SELECT c.id, c.term_id, c.card, c.family_key, r.published_at
		FROM school_report_cards c JOIN school_terms t ON t.id = c.term_id
		JOIN school_class_results r ON r.tenant_id = c.tenant_id AND r.term_id = c.term_id AND r.class_id = c.class_id AND r.state = 'published'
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
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (kept, error) {
		var k kept
		return k, r.Scan(&k.id, &k.term, &k.card, &k.key, &k.published)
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
		held, _, err := s.heldNow(ctx, tx, tenant, student, k.term, withhold)
		if err != nil {
			return nil, err
		}
		if held {
			x.Held = true
			out = append(out, x)
			continue
		}
		x.Average, x.Positions, x.Passed, x.Counted = d.Average, d.Positions, d.Passed, d.Counted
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
					x.CardID, x.Key = k.id, key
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

// resultWords are a result message's words, without the link.
// wordsYear is a result message's words at a session's last term: the
// session's figures come with it (R8). Its notice is sent.
const wordsYear = "year"

func resultWords(kind, name, term string) string {
	switch kind {
	case wordsYear:
		return fmt.Sprintf("%s's %s result is ready, with the session's. See it and download the report card on your family page.", name, term)
	case NoticeHeld:
		return fmt.Sprintf("%s's %s result is ready. Please see the bursar to collect it. Your family page shows the fees.", name, term)
	case NoticeReleased:
		return fmt.Sprintf("%s's fees are cleared, thank you. The %s result is on your family page now.", name, term)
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

// tellClassFamilies tells the family of every student in a published
// class with a current card and no notice yet: the result, or "see the
// bursar" while it is held.
func (s *Schools) tellClassFamilies(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, by string) error {
	setup, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return err
	}
	t, err := resultTerm(ctx, tx, tenant, &term)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT c.student_id, s.family_id FROM school_report_cards c JOIN school_students s ON s.id = c.student_id
		WHERE c.tenant_id = $1 AND c.term_id = $2 AND c.class_id = $3 AND c.replaced_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM school_result_notices n WHERE n.term_id = c.term_id AND n.student_id = c.student_id)
		ORDER BY c.made_at, c.id`, tenant, term, class)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (noticeTarget, error) {
		var x noticeTarget
		return x, r.Scan(&x.student, &x.family)
	})
	if err != nil {
		return err
	}
	cleared := map[uuid.UUID]bool{}
	if setup.Withhold && len(list) > 0 {
		l, err := s.TermClearance(ctx, tx, tenant, term, &class)
		if err != nil {
			return err
		}
		for _, r := range l.Rows {
			cleared[r.StudentID] = r.Status == Cleared
		}
	}
	_, last, err := isLastTerm(ctx, tx, tenant, t)
	if err != nil {
		return err
	}
	for _, x := range list {
		state := NoticeSent
		if setup.Withhold && !cleared[x.student] {
			state = NoticeHeld
		}
		kind := state
		if state == NoticeSent && last {
			kind = wordsYear
		}
		name := s.studentName(ctx, tx, tenant, x.student)
		channels, nobody, err := s.tellFamily(ctx, tx, tenant, x.family, kind, "result:"+term.String()+":"+x.student.String()+":"+state, name, t.Label(), by)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_result_notices (tenant_id, term_id, student_id, class_id, family_id, state, channels, nobody, told_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (term_id, student_id) DO NOTHING`,
			tenant, term, x.student, class, x.family, state, channels, nobody, by); err != nil {
			return err
		}
	}
	return nil
}

// tellCorrected tells the families already sent a result whose child's
// card a correction just made again (in this transaction).
func (s *Schools) tellCorrected(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, by string) error {
	t, err := resultTerm(ctx, tx, tenant, &term)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT c.id, c.student_id, s.family_id FROM school_report_cards c JOIN school_students s ON s.id = c.student_id
		JOIN school_result_notices n ON n.term_id = c.term_id AND n.student_id = c.student_id AND n.state IN ('sent', 'released')
		WHERE c.tenant_id = $1 AND c.term_id = $2 AND c.class_id = $3 AND c.replaced_at IS NULL AND c.reason = 'correction' AND c.made_at = now()`, tenant, term, class)
	if err != nil {
		return err
	}
	type made struct {
		card, student uuid.UUID
		family        *uuid.UUID
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (made, error) {
		var m made
		return m, r.Scan(&m.card, &m.student, &m.family)
	})
	if err != nil {
		return err
	}
	for _, m := range list {
		if _, _, err := s.tellFamily(ctx, tx, tenant, m.family, "corrected", "result:"+term.String()+":"+m.student.String()+":corrected:"+m.card.String(),
			s.studentName(ctx, tx, tenant, m.student), t.Label(), by); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE school_result_notices SET corrected_at = now() WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3`, tenant, term, m.student); err != nil {
			return err
		}
	}
	return nil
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
		reason := "not_held"
		if setup.Withhold {
			c, err := s.Clearance(ctx, tx, tenant, h.student, h.term)
			if err != nil && !errors.Is(err, ErrNotFound) {
				return n, err
			}
			if err == nil && c.Status != Cleared {
				continue
			}
			if err == nil {
				reason = c.Reason
			}
		}
		t, err := resultTerm(ctx, tx, tenant, &h.term)
		if err != nil {
			return n, err
		}
		channels, nobody, err := s.tellFamily(ctx, tx, tenant, h.family, NoticeReleased, "result:"+h.term.String()+":"+h.student.String()+":released",
			s.studentName(ctx, tx, tenant, h.student), t.Label(), by)
		if err != nil {
			return n, err
		}
		if _, err := tx.Exec(ctx, `UPDATE school_result_notices SET state = 'released', released_at = now(), released_reason = $4, channels = $5, nobody = $6
			WHERE tenant_id = $1 AND term_id = $2 AND student_id = $3 AND state = 'held'`, tenant, h.term, h.student, reason, channels, nobody); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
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
}

// notices reads a class's (or one student's) notices.
func (s *Schools) notices(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, class, student *uuid.UUID, names map[uuid.UUID]string, fees bool) ([]FamilyNotice, error) {
	q := `SELECT student_id, state, channels, nobody, told_at, released_at, released_reason, corrected_at FROM school_result_notices WHERE tenant_id = $1 AND term_id = $2`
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
		err := r.Scan(&n.StudentID, &n.State, &n.Channels, &n.Nobody, &n.ToldAt, &n.ReleasedAt, &n.ReleasedReason, &n.CorrectedAt)
		return n, err
	})
	if err != nil {
		return nil, err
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
		c, err := s.Clearance(ctx, tx, tenant, n.StudentID, term)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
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
		if n.Nobody {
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
	cleared := map[uuid.UUID]bool{}
	if setup.Withhold {
		class := c.cs.ClassID
		l, err := s.TermClearance(ctx, tx, tenant, c.term.ID, &class)
		if err != nil {
			return nil, err
		}
		for _, r := range l.Rows {
			cleared[r.StudentID] = r.Status == Cleared
		}
	}
	rows, err := tx.Query(ctx, `SELECT s.id FROM school_students s WHERE s.tenant_id = $1 AND s.id = ANY($2)
		AND (s.family_id IS NULL OR NOT EXISTS (SELECT 1 FROM school_guardians g WHERE g.tenant_id = s.tenant_id AND g.family_id = s.family_id))`, tenant, c.ids())
	if err != nil {
		return nil, err
	}
	unreached, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	nobody := map[uuid.UUID]bool{}
	for _, id := range unreached {
		nobody[id] = true
	}
	for _, st := range c.work.students {
		if st.Taken == 0 {
			continue // no card is made
		}
		switch {
		case nobody[st.StudentID]:
			out.Nobody++
			out.Names = append(out.Names, st.Name)
		case setup.Withhold && !cleared[st.StudentID]:
			out.Held++
		default:
			out.Get++
		}
	}
	return out, nil
}

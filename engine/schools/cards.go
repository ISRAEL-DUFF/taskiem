package schools

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // signatures and logos
	_ "image/png"
	"math/big"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/brand"
)

// Report cards (docs/spec/school-results.md 9; step R6).
//
// A card is made for each student of a class when it is published, and
// again for those a correction changes: what it shows is kept
// (school_report_cards.card) and the PDF is drawn from that whenever it is
// downloaded, so a card never changes after it is made. A card made again
// replaces the one before, which keeps its code: checking that code says
// it was replaced.
//
// Each card has a code of eight letters and digits (no 0, O, 1 or I),
// printed on it with a QR of the check page. The code is kept sealed under
// the student; what the public check shows (the student, class, term and
// average) is sealed under a key made from the code, so only someone
// holding the card can read it.

// RatingWords are what each rating from 1 to 5 means.
var RatingWords = []string{"", "Poor", "Fair", "Good", "Very good", "Excellent"}

// --- the school's card set-up ---

// CardSetup is what a school types for its report cards, with its look
// and next term's first day as the cards show them.
type CardSetup struct {
	Address   string     `json:"address"`
	HeadName  string     `json:"head_name"`
	HeadTitle string     `json:"head_title"`
	Signature bool       `json:"signature"`
	Look      CardLook   `json:"look"`
	NextTerm  string     `json:"next_term"` // "Monday 12 January 2027", or "" while the next term has no dates
	UpdatedAt *time.Time `json:"updated_at"`
}

// CardLook is the school's name, colour and logo, from its look.
type CardLook struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	Logo  bool   `json:"logo"`
	logo  uuid.UUID
}

// CardSetupIn is a save of the card set-up.
type CardSetupIn struct {
	Address   string `json:"address"`
	HeadName  string `json:"head_name"`
	HeadTitle string `json:"head_title"`
}

// Limits on what the set-up holds.
const (
	MaxCardAddress   = 200
	MaxHeadName      = 80
	MaxHeadTitle     = 60
	MaxSignatureSize = 300 << 10
)

func lookOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (CardLook, error) {
	var name string
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT name, brand FROM tenants WHERE id = $1`, tenant).Scan(&name, &raw); err != nil {
		return CardLook{}, err
	}
	var b brand.Brand
	_ = json.Unmarshal(raw, &b)
	l := CardLook{Name: name, Color: brand.Color(b.Color)}
	if id, err := uuid.Parse(b.Logo); err == nil {
		l.Logo, l.logo = true, id
	}
	return l, nil
}

// CardSetupOf is the school's card set-up.
func (s *Schools) CardSetupOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (CardSetup, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return CardSetup{}, err
	}
	var out CardSetup
	var updated time.Time
	err := tx.QueryRow(ctx, `SELECT address, head_name, head_title, signature IS NOT NULL, updated_at FROM school_results_card WHERE tenant_id = $1`, tenant).
		Scan(&out.Address, &out.HeadName, &out.HeadTitle, &out.Signature, &updated)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return out, err
	default:
		out.UpdatedAt = &updated
	}
	if out.Look, err = lookOf(ctx, tx, tenant); err != nil {
		return out, err
	}
	t, err := resultTerm(ctx, tx, tenant, nil)
	if err == nil {
		out.NextTerm, err = nextTermBegins(ctx, tx, tenant, t)
	} else if errors.Is(err, ErrState) {
		err = nil
	}
	return out, err
}

// SaveCardSetup saves the address and the head teacher's name and title.
func (s *Schools) SaveCardSetup(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in CardSetupIn, by string) (CardSetup, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return CardSetup{}, err
	}
	in.Address = strings.Join(strings.Fields(in.Address), " ")
	in.HeadName = strings.Join(strings.Fields(in.HeadName), " ")
	in.HeadTitle = strings.Join(strings.Fields(in.HeadTitle), " ")
	switch {
	case utf8.RuneCountInString(in.Address) > MaxCardAddress:
		return CardSetup{}, invalid("the address can be up to %d characters", MaxCardAddress)
	case utf8.RuneCountInString(in.HeadName) > MaxHeadName:
		return CardSetup{}, invalid("the head teacher's name can be up to %d characters", MaxHeadName)
	case utf8.RuneCountInString(in.HeadTitle) > MaxHeadTitle:
		return CardSetup{}, invalid("their title can be up to %d characters", MaxHeadTitle)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO school_results_card (tenant_id, address, head_name, head_title, updated_by) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id) DO UPDATE SET address = EXCLUDED.address, head_name = EXCLUDED.head_name, head_title = EXCLUDED.head_title,
			updated_by = EXCLUDED.updated_by, updated_at = now()`, tenant, in.Address, in.HeadName, in.HeadTitle, by); err != nil {
		return CardSetup{}, err
	}
	return s.CardSetupOf(ctx, tx, tenant)
}

// SetSignature keeps the head teacher's signature: a PNG or JPEG up to
// 300 KB that reads as an image.
func (s *Schools) SetSignature(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, data []byte, by string) (CardSetup, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return CardSetup{}, err
	}
	if len(data) == 0 {
		return CardSetup{}, invalid("choose a picture of the signature")
	}
	if len(data) > MaxSignatureSize {
		return CardSetup{}, invalid("the signature's picture can be up to 300 KB: crop it to the signature")
	}
	ctype := http.DetectContentType(data)
	if ctype != "image/png" && ctype != "image/jpeg" {
		return CardSetup{}, invalid("the signature must be a PNG or JPEG picture")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return CardSetup{}, invalid("the signature's picture does not open: save it again as a PNG or JPEG")
	}
	if cfg.Width > 3000 || cfg.Height > 3000 || cfg.Width < 20 || cfg.Height < 10 {
		return CardSetup{}, invalid("the signature's picture should be between 20 and 3000 pixels wide")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return CardSetup{}, invalid("the signature's picture does not open: save it again as a PNG or JPEG")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO school_results_card (tenant_id, signature, signature_type, updated_by) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id) DO UPDATE SET signature = EXCLUDED.signature, signature_type = EXCLUDED.signature_type, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		tenant, data, ctype, by); err != nil {
		return CardSetup{}, err
	}
	return s.CardSetupOf(ctx, tx, tenant)
}

// RemoveSignature takes the signature off the cards.
func (s *Schools) RemoveSignature(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) (CardSetup, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return CardSetup{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE school_results_card SET signature = NULL, signature_type = '', updated_by = $2, updated_at = now() WHERE tenant_id = $1`, tenant, by); err != nil {
		return CardSetup{}, err
	}
	return s.CardSetupOf(ctx, tx, tenant)
}

// Signature is the head teacher's signature as kept, and its type; nil
// when there is none.
func (s *Schools) Signature(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]byte, string, error) {
	var data []byte
	var ctype string
	err := tx.QueryRow(ctx, `SELECT signature, signature_type FROM school_results_card WHERE tenant_id = $1`, tenant).Scan(&data, &ctype)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	return data, ctype, err
}

// nextTermBegins is the first day of the term after t, as a card says it,
// or "" when there is none yet.
func nextTermBegins(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, t ResultTerm) (string, error) {
	var d time.Time
	err := tx.QueryRow(ctx, `SELECT starts_on FROM school_terms WHERE tenant_id = $1 AND starts_on > $2 ORDER BY starts_on LIMIT 1`, tenant, t.startsOn).Scan(&d)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return d.Format("Monday 2 January 2006"), nil
}

// --- what a card shows ---

// CardData is what one student's card shows, as kept when it is made:
// the student by id (their name is read when it is drawn).
type CardData struct {
	StudentID   uuid.UUID     `json:"student_id"`
	Admission   string        `json:"admission_number"`
	Class       string        `json:"class"`
	Term        string        `json:"term"`
	Session     string        `json:"session"`
	Assessments []Assessment  `json:"assessments"`
	Subjects    []CardSubject `json:"subjects"`
	Average     *float64      `json:"average"`
	Position    int           `json:"position"`
	Tied        bool          `json:"tied"`
	Of          int           `json:"of"`
	Passed      int           `json:"passed"`
	Counted     int           `json:"counted"`
	Positions   bool          `json:"positions"`
	DaysPresent *int          `json:"days_present"`
	DaysOpen    *int          `json:"days_open"`
	Ratings     []Rating      `json:"ratings"`
	Teacher     string        `json:"teacher_comment"`
	Head        string        `json:"head_comment"`
	HeadName    string        `json:"head_name"`
	HeadTitle   string        `json:"head_title"`
	NextTerm    string        `json:"next_term"`
	Scale       []Band        `json:"scale"`
	PassMark    int           `json:"pass_mark"`
	MissedExam  string        `json:"missed_exam"`
	// Year is the session's figures, on a card of the session's last term
	// (R8); absent on any other.
	Year *CardYear `json:"year,omitempty"`
}

// CardYear is the session on a third term's card: each term's average,
// the session average and the position in the class by it.
type CardYear struct {
	Terms    []string   `json:"terms"`
	Averages []*float64 `json:"averages"`
	Average  *float64   `json:"average"`
	Position int        `json:"position"`
	Tied     bool       `json:"tied"`
	Of       int        `json:"of"`
}

// CardSubject is one subject's line on a card, with the class's figures.
type CardSubject struct {
	Name     string     `json:"name"`
	Scores   []*float64 `json:"scores"`
	Total    float64    `json:"total"`
	Grade    string     `json:"grade"`
	Word     string     `json:"word"`
	Missed   bool       `json:"missed_exam"`
	Counted  bool       `json:"counted"`
	Average  *float64   `json:"class_average"`
	Highest  *float64   `json:"highest"`
	Lowest   *float64   `json:"lowest"`
	Position int        `json:"position"`
	// On a third term's card (R8): the subject's total each term (null:
	// not taken), whether each was left out of its session average, and
	// the session average.
	Terms          []*float64 `json:"terms,omitempty"`
	Left           []bool     `json:"left,omitempty"`
	SessionAverage *float64   `json:"session_average,omitempty"`
}

// cardFacts are what every card of a class shares: the set-up's words and
// next term's first day.
type cardFacts struct {
	headName, headTitle, nextTerm string
}

func (s *Schools) factsOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, t ResultTerm) (cardFacts, error) {
	var f cardFacts
	err := tx.QueryRow(ctx, `SELECT head_name, head_title FROM school_results_card WHERE tenant_id = $1`, tenant).Scan(&f.headName, &f.headTitle)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return f, err
	}
	f.nextTerm, err = nextTermBegins(ctx, tx, tenant, t)
	return f, err
}

// cardOf is one student's card from the class's worked-out term.
func cardOf(c classTerm, st StudentResult, rec storedRecord, daysOpen *int, f cardFacts, year *SessionResult) CardData {
	d := CardData{StudentID: st.StudentID, Admission: st.Admission, Class: c.cs.Class, Term: c.term.Name, Session: c.term.Session,
		Assessments: c.setup.Assessments, Subjects: []CardSubject{}, Average: st.Average, Position: st.Position, Tied: st.Tied, Of: c.work.ranked,
		Passed: st.Passed, Counted: st.Counted, Positions: c.setup.ShowPositions, DaysPresent: rec.daysPresent, DaysOpen: rec.daysOpen,
		Ratings: []Rating{}, Teacher: rec.comment, Head: rec.head, HeadName: f.headName, HeadTitle: f.headTitle, NextTerm: f.nextTerm,
		Scale: c.setup.Scale, PassMark: c.setup.PassMark, MissedExam: c.setup.MissedExam}
	if d.DaysOpen == nil {
		d.DaysOpen = daysOpen
	}
	for _, t := range c.setup.Ratings {
		if n, ok := rec.ratings[t]; ok {
			d.Ratings = append(d.Ratings, Rating{t, n})
		}
	}
	sums := map[uuid.UUID]SubjectSummary{}
	for _, sm := range c.work.subjects {
		sums[sm.SubjectID] = sm
	}
	for _, x := range st.Subjects {
		sm := sums[x.SubjectID]
		cs := CardSubject{Name: x.Name, Scores: x.Scores, Total: x.Total, Grade: x.Grade, Word: x.Word, Missed: x.MissedExam, Counted: x.Counted,
			Average: sm.Average, Highest: sm.Highest, Lowest: sm.Lowest, Position: x.Position}
		if x.MissedExam && !x.Counted {
			cs.Grade, cs.Word = "ABS", "Absent"
		}
		if !c.setup.ShowPositions {
			cs.Position = 0
		}
		if year != nil {
			for _, y := range year.Subjects {
				if y.SubjectID == x.SubjectID {
					cs.Terms, cs.SessionAverage = y.Totals, y.Average
					cs.Left = make([]bool, len(y.Totals))
					for i := range y.Totals {
						cs.Left[i] = y.Totals[i] != nil && !y.counted[i]
					}
				}
			}
		}
		d.Subjects = append(d.Subjects, cs)
	}
	if year != nil {
		d.Year = &CardYear{Terms: year.Terms, Averages: year.Averages, Average: year.Average, Position: year.Position, Tied: year.Tied, Of: year.Of}
	}
	return d
}

// cardsOf are a class's cards as they would be made now, by student, for
// every student with a score.
func (s *Schools) cardsOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm) ([]CardData, error) {
	recs, err := loadRecords(ctx, tx, tenant, c.term.ID, c.ids())
	if err != nil {
		return nil, err
	}
	f, err := s.factsOf(ctx, tx, tenant, c.term)
	if err != nil {
		return nil, err
	}
	open := classDaysOpen(recs)
	year, err := s.sessionOfClass(ctx, tx, tenant, c)
	if err != nil {
		return nil, err
	}
	out := []CardData{}
	for _, st := range c.work.students {
		if st.Taken == 0 {
			continue
		}
		var y *SessionResult
		if year != nil {
			y = year.each[st.StudentID]
		}
		out = append(out, cardOf(c, st, recs[st.StudentID], open, f, y))
	}
	return out, nil
}

// --- codes ---

const codeLetters = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// newCode is a card's code: eight of codeLetters.
func newCode() string {
	b := make([]byte, 8)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeLetters))))
		b[i] = codeLetters[n.Int64()]
	}
	return string(b)
}

// CardCode reads a code as typed ("7kq4-29xm", "7KQ4 29XM"): its eight
// letters and digits, upper case; ok is false when it can't be one.
func CardCode(typed string) (string, bool) {
	var b strings.Builder
	for _, r := range strings.ToUpper(typed) {
		switch {
		case r == ' ' || r == '-':
		case strings.ContainsRune(codeLetters, r):
			b.WriteRune(r)
		default:
			return "", false
		}
	}
	c := b.String()
	return c, len(c) == 8
}

// ShowCode is a code as printed: "7KQ4 29XM".
func ShowCode(code string) string {
	if len(code) != 8 {
		return code
	}
	return code[:4] + " " + code[4:]
}

// CardKey is the key a card's code is hashed with (CardCodeHash), made
// from TASKIEM_PUBLIC_KEY, which both the app and the public host hold.
func CardKey(master []byte) ([]byte, error) {
	return hkdf.Key(sha256.New, master, nil, "taskiem report card code", 32)
}

// CardCodeHash finds a card by its code. It is keyed (CardKey), so a copy
// of the database alone cannot be used to try every code and read the
// cards' checks.
func CardCodeHash(key []byte, code string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("taskiem report card " + code))
	return m.Sum(nil)
}

// CardCheck is what the public check of a card shows.
type CardCheck struct {
	School  string   `json:"school"`
	Student string   `json:"student"`
	Class   string   `json:"class"`
	Term    string   `json:"term"`
	Average *float64 `json:"average"`
	// SessionAverage is on a third term's card (R8).
	SessionAverage *float64  `json:"session_average,omitempty"`
	Published      time.Time `json:"published"`
}

func checkCipher(code string) (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, []byte(code), nil, "taskiem report card check", 32)
	if err != nil {
		return nil, err
	}
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// SealCardCheck seals what a card's check shows under its code, bound to
// the card.
func SealCardCheck(code string, card uuid.UUID, c CardCheck) ([]byte, error) {
	g, err := checkCipher(code)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(c)
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, raw, []byte(card.String())), nil
}

// OpenCardCheck opens what a card's check shows, with its code.
func OpenCardCheck(code string, card uuid.UUID, ct []byte) (CardCheck, error) {
	var c CardCheck
	g, err := checkCipher(code)
	if err != nil {
		return c, err
	}
	if len(ct) < g.NonceSize() {
		return c, errors.New("schools: a short card check")
	}
	raw, err := g.Open(nil, ct[:g.NonceSize()], ct[g.NonceSize():], []byte(card.String()))
	if err != nil {
		return c, fmt.Errorf("schools: a card check that does not open: %w", err)
	}
	return c, json.Unmarshal(raw, &c)
}

// --- making cards ---

// Why a card was made.
const (
	CardPublished  = "published"
	CardCorrection = "correction"
)

type keptCard struct {
	id   uuid.UUID
	card []byte
}

// cardDiff is a card to be made: for a student with none yet (first), or
// one whose current card shows something else. Own is whether the
// student's own result is what differs, not only their place in a subject
// a classmate moved in: their family is told of it then.
type cardDiff struct {
	card    CardData
	old     uuid.UUID // the current card, uuid.Nil for none
	first   bool
	own     bool
	subject string
}

// cardDiffs are the cards of a published class that differ from its
// current ones (all of them, on publishing).
func (s *Schools) cardDiffs(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm) ([]cardDiff, error) {
	cards, err := s.cardsOf(ctx, tx, tenant, c)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT student_id, id, card FROM school_report_cards WHERE tenant_id = $1 AND term_id = $2 AND replaced_at IS NULL`, tenant, c.term.ID)
	if err != nil {
		return nil, err
	}
	now := map[uuid.UUID]keptCard{}
	for rows.Next() {
		var st uuid.UUID
		var k keptCard
		if err := rows.Scan(&st, &k.id, &k.card); err != nil {
			rows.Close()
			return nil, err
		}
		now[st] = k
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Each code is sealed under its student's own subject, so erasing the
	// student erases it.
	subjects := map[uuid.UUID]string{}
	srows, err := tx.Query(ctx, `SELECT id, COALESCE(details->>'subject', '') FROM school_students WHERE tenant_id = $1 AND id = ANY($2)`, tenant, c.ids())
	if err != nil {
		return nil, err
	}
	for srows.Next() {
		var id uuid.UUID
		var sub string
		if err := srows.Scan(&id, &sub); err != nil {
			srows.Close()
			return nil, err
		}
		subjects[id] = sub
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		return nil, err
	}
	out := []cardDiff{}
	for _, d := range cards {
		old, had := now[d.StudentID]
		if had && sameCard(old.card, d) {
			continue
		}
		subject := subjects[d.StudentID]
		if subject == "" {
			continue // erased: no card
		}
		out = append(out, cardDiff{card: d, old: old.id, first: !had, own: !had || !sameOwnResult(old.card, d), subject: subject})
	}
	return out, nil
}

// makeCards makes the cards of a published class that differ from its
// current ones (cardDiffs): a new code each, the one before marked
// replaced. It answers those made.
func (s *Schools) makeCards(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c classTerm, reason, by string) ([]cardDiff, error) {
	made, err := s.cardDiffs(ctx, tx, tenant, c)
	if err != nil {
		return nil, err
	}
	names := namesOf(c.students)
	school, err := lookOf(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	var look *cardLook
	var kept []byte
	for _, x := range made {
		d, subject := x.card, x.subject
		raw, _ := json.Marshal(d)
		id, code := newID(), newCode()
		sealed, err := s.Vault.SealUnderTx(ctx, tx, tenant, subject, "student", code)
		if err != nil {
			return nil, err
		}
		check, err := SealCardCheck(code, id, CardCheck{School: school.Name, Student: names[d.StudentID], Class: d.Class, Term: d.Term + " " + d.Session,
			Average: d.Average, SessionAverage: yearAverage(d), Published: s.now()})
		if err != nil {
			return nil, err
		}
		// The family's copy (R7, resultsfamily.go), drawn now in the
		// school's look, for the family page.
		if look == nil {
			l, err := s.cardLookOf(ctx, tx, tenant)
			if err != nil {
				return nil, err
			}
			look = &l
			// The card keeps this look, to be printed in it again later.
			if kept, err = keepLook(ctx, tx, tenant, l); err != nil {
				return nil, err
			}
		}
		familyPDF, familyKey, err := s.familyCopy(ctx, tx, tenant, *look, id, d, names[d.StudentID], code, subject)
		if err != nil {
			return nil, err
		}
		if !x.first {
			if _, err := tx.Exec(ctx, `UPDATE school_report_cards SET replaced_at = now(), replaced_by = $3 WHERE tenant_id = $1 AND id = $2`, tenant, x.old, id); err != nil {
				return nil, err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_report_cards (id, tenant_id, term_id, class_id, student_id, code, code_hash, card, check_view, reason, made_by, family_pdf, family_key, look, code_keyed)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`, id, tenant, c.term.ID, c.cs.ClassID, d.StudentID, sealed, CardCodeHash(s.CardKey, code), raw, check, reason, by, familyPDF, familyKey, kept, len(s.CardKey) > 0); err != nil {
			return nil, err
		}
	}
	return made, nil
}

// sameCard is whether a kept card shows the same result for its student
// as d, so a correction remakes only the cards of the students whose own
// result it changed. Left out: what the set-up adds (the head teacher's
// name, next term's day), the class's own figures (each subject's
// average, highest and lowest, the days the school opened), the names of
// the class and term and the admission number, which are not the result
// and may be edited since, and the order the subjects are listed in.
func sameCard(kept []byte, d CardData) bool {
	var o CardData
	if json.Unmarshal(kept, &o) != nil {
		return false
	}
	o.HeadName, o.HeadTitle, o.NextTerm, o.DaysOpen = d.HeadName, d.HeadTitle, d.NextTerm, d.DaysOpen
	o.Class, o.Term, o.Session, o.Admission = d.Class, d.Term, d.Session, d.Admission
	a, b := own(o.Subjects), own(d.Subjects)
	if len(a) != len(b) {
		return false
	}
	o.Subjects, d.Subjects = nil, nil
	x, _ := json.Marshal(o)
	y, _ := json.Marshal(d)
	if !bytes.Equal(x, y) {
		return false
	}
	for i := range a {
		if !bytes.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}

// sameOwnResult is sameCard, but what only a classmate's scores can move
// is left out: the student's place in each subject, how many were ranked,
// and whether a place is tied. Their own scores, grades, averages and
// place in the class are compared, as are their days, comments and
// ratings.
func sameOwnResult(kept []byte, d CardData) bool {
	var o CardData
	if json.Unmarshal(kept, &o) != nil {
		return false
	}
	raw, err := json.Marshal(alone(o))
	return err == nil && sameCard(raw, alone(d))
}

func alone(d CardData) CardData {
	d.Of, d.Tied = 0, false
	if !d.Positions {
		d.Position = 0
	}
	d.Subjects = slices.Clone(d.Subjects)
	for i := range d.Subjects {
		d.Subjects[i].Position = 0
	}
	if d.Year != nil {
		y := *d.Year
		y.Of, y.Tied = 0, false
		if !d.Positions {
			y.Position = 0
		}
		d.Year = &y
	}
	return d
}

// own is each subject's own result on a card, without the class's
// figures, in the order of their names.
func own(list []CardSubject) [][]byte {
	out := make([][]byte, 0, len(list))
	for _, sb := range list {
		sb.Average, sb.Highest, sb.Lowest = nil, nil, nil
		raw, _ := json.Marshal(sb)
		out = append(out, raw)
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i], out[j]) < 0 })
	return out
}

// makeClassCards makes a published class's cards, worked out as one who
// sees the whole class.
func (s *Schools) makeClassCards(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, user uuid.UUID, reason, by string) ([]cardDiff, error) {
	c, err := s.workClass(ctx, tx, tenant, term, class, Viewer{UserID: user, Manage: true, Approve: true})
	if err != nil {
		return nil, err
	}
	return s.makeCards(ctx, tx, tenant, c, reason, by)
}

// rekeyMax is how many cards one pass of rekeyCards takes.
const rekeyMax = 500

// rekeyCards makes again, from the code sealed on each, the hashes of the
// cards made without the key (CardKey), which the public check does not
// find: up to rekeyMax a pass. A card whose student was erased has no
// code to make it from; it is left as it is and not taken again. It
// answers how many it took.
func (s *Schools) rekeyCards(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int, error) {
	if len(s.CardKey) == 0 {
		return 0, nil
	}
	rows, err := tx.Query(ctx, `SELECT id, code FROM school_report_cards WHERE tenant_id = $1 AND NOT code_keyed ORDER BY id LIMIT $2 FOR UPDATE SKIP LOCKED`, tenant, rekeyMax)
	if err != nil {
		return 0, err
	}
	type card struct {
		id  uuid.UUID
		env map[string]any
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (card, error) {
		var x card
		return x, r.Scan(&x.id, &x.env)
	})
	if err != nil {
		return 0, err
	}
	for _, x := range list {
		var code string
		erased, err := s.open(ctx, tx, tenant, x.env, &code)
		if err != nil {
			return 0, err
		}
		var hash []byte
		if !erased && code != "" {
			hash = CardCodeHash(s.CardKey, code)
		}
		if _, err := tx.Exec(ctx, `UPDATE school_report_cards SET code_hash = COALESCE($3, code_hash), code_keyed = true WHERE tenant_id = $1 AND id = $2`, tenant, x.id, hash); err != nil {
			return 0, err
		}
	}
	return len(list), nil
}

// --- reading cards ---

// CardRow is one card of a student's, as their page lists it.
type CardRow struct {
	ID         uuid.UUID  `json:"id"`
	Code       string     `json:"code"` // "7KQ4 29XM"
	Reason     string     `json:"reason"`
	MadeAt     time.Time  `json:"made_at"`
	ReplacedAt *time.Time `json:"replaced_at"`
	Average    *float64   `json:"average"`
	Position   int        `json:"position"`
	Of         int        `json:"of"`
	Current    bool       `json:"current"`
}

type storedCard struct {
	CardRow
	student uuid.UUID
	data    CardData
	code    string
	look    []byte
}

func (s *Schools) storedCards(ctx context.Context, tx pgx.Tx, tenant, term uuid.UUID, class, student *uuid.UUID, current bool) ([]storedCard, error) {
	rows, err := tx.Query(ctx, `SELECT id, student_id, code, card, reason, made_at, replaced_at, look FROM school_report_cards
		WHERE tenant_id = $1 AND term_id = $2 AND ($3::uuid IS NULL OR class_id = $3) AND ($4::uuid IS NULL OR student_id = $4) AND (NOT $5 OR replaced_at IS NULL)
		ORDER BY made_at DESC`, tenant, term, class, student, current)
	if err != nil {
		return nil, err
	}
	type row struct {
		k    storedCard
		code map[string]any
		card []byte
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.k.ID, &x.k.student, &x.code, &x.card, &x.k.Reason, &x.k.MadeAt, &x.k.ReplacedAt, &x.k.look)
	})
	if err != nil {
		return nil, err
	}
	out := make([]storedCard, 0, len(list))
	for _, x := range list {
		k := x.k
		if err := json.Unmarshal(x.card, &k.data); err != nil {
			return nil, err
		}
		var code string
		erased, err := s.open(ctx, tx, tenant, x.code, &code)
		if err != nil {
			return nil, err
		}
		if !erased {
			k.code = code
		}
		k.Code = ShowCode(k.code)
		k.Average, k.Position, k.Of, k.Current = k.data.Average, k.data.Position, k.data.Of, k.ReplacedAt == nil
		if !k.data.Positions {
			k.Position = 0
		}
		out = append(out, k)
	}
	return out, nil
}

// StudentCards are a student's cards for a term in a class, newest first,
// for those who see the class's whole result.
func (s *Schools) StudentCards(ctx context.Context, tx pgx.Tx, tenant, term, class, student uuid.UUID) ([]CardRow, error) {
	list, err := s.storedCards(ctx, tx, tenant, term, &class, &student, false)
	if err != nil {
		return nil, err
	}
	out := make([]CardRow, len(list))
	for i, k := range list {
		out[i] = k.CardRow
	}
	return out, nil
}

// ClassCards is how many cards a published class has.
type ClassCards struct {
	Made     int                  `json:"made"`     // current cards
	Remade   int                  `json:"remade"`   // of them, made again after a correction
	MadeAt   *time.Time           `json:"made_at"`  // when the first were made
	Students map[string]time.Time `json:"students"` // each current card's day, by student
}

func classCards(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID) (*ClassCards, error) {
	rows, err := tx.Query(ctx, `SELECT student_id, reason, made_at FROM school_report_cards WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3 AND replaced_at IS NULL`, tenant, term, class)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &ClassCards{Students: map[string]time.Time{}}
	for rows.Next() {
		var st uuid.UUID
		var reason string
		var at time.Time
		if err := rows.Scan(&st, &reason, &at); err != nil {
			return nil, err
		}
		out.Made++
		if reason == "correction" {
			out.Remade++
		}
		out.Students[st.String()] = at
		if out.MadeAt == nil || at.Before(*out.MadeAt) {
			out.MadeAt = &at
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out.Made == 0 {
		return nil, nil
	}
	return out, nil
}

// yearAverage is a third term card's session average; nil on any other.
func yearAverage(d CardData) *float64 {
	if d.Year == nil {
		return nil
	}
	return d.Year.Average
}

// ForgetCards lets go of what the report cards of the students sealed
// under these subjects hold outside the vault, when those students are
// erased: the public check's view, which their card's code would still
// open, and the family copy, whose key went with them. The cards stay,
// so the check can say a card was published, without whose.
func ForgetCards(ctx context.Context, tx pgx.Tx, subjects []string) (int, error) {
	tag, err := tx.Exec(ctx, `UPDATE school_report_cards SET check_view = ''::bytea, family_pdf = NULL, family_key = NULL
		WHERE code->>'subject' = ANY($1) AND (length(check_view) > 0 OR family_pdf IS NOT NULL OR family_key IS NOT NULL)`, subjects)
	return int(tag.RowsAffected()), err
}

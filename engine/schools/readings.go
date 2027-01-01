package schools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Score readings (docs/spec/voice.md §29, V4): one person reads one
// assessment of one subject of a class aloud, in parts. Each part's words
// fill the class's register (readings_words.go); a score over the
// column's top mark, and a name not in the class, are doubts to settle.
// Submit puts that one assessment in, for the students the reading has a
// score for, as an upload of its own kind (voice): other assessments and
// other students are untouched. It can be undone while nothing later
// changed those scores.
//
// Who: a reading is opened by whoever may upload that subject's sheet
// (its teacher, those who set results up), only while the class's sheets
// are open. Its reader adds parts; the reader, or those who set results
// up, settle, submit, undo or discard it; those who check results see it.

// Reading states.
const (
	ReadingDraft     = "draft"
	ReadingSubmitted = "submitted"
	ReadingUndone    = "undone"
)

// UploadVoice is a reading submitted, as an upload.
const UploadVoice = "voice"

// Reading refusal codes (409 with the code).
const (
	ReadingLocked   = "locked"
	ReadingDoubts   = "doubts"
	ReadingEmpty    = "empty"
	ReadingNotDraft = "not_draft"
	ReadingChanged  = "changed"
)

// ReadingRefusal refuses what a reading's state does not allow, with a
// code the apps act on.
type ReadingRefusal struct {
	Code string
	Msg  string
}

func (e *ReadingRefusal) Error() string { return e.Msg }

// Unwrap makes it an ErrState.
func (e *ReadingRefusal) Unwrap() error { return ErrState }

// ReadingBy is who reads.
type ReadingBy struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// ReadingPart is one part sent: its number, length and the words heard.
type ReadingPart struct {
	Seq     int    `json:"seq"`
	Seconds int    `json:"seconds"`
	Heard   string `json:"heard"`
}

// ReadingRow is one student of the register and what the reading has for
// them; Doubt when their score is over the top mark.
type ReadingRow struct {
	StudentID uuid.UUID `json:"student_id"`
	Name      string    `json:"name"`
	Value     *float64  `json:"value"`
	Absent    bool      `json:"absent"`
	Heard     string    `json:"heard"`
	Doubt     bool      `json:"doubt"`
}

// ReadingChoice is a likely answer to a doubt, as a tap.
type ReadingChoice struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ReadingDoubt is what the reading asks before it is submitted: a score
// over the top mark (over_max), or a name not one student of the class
// (name).
type ReadingDoubt struct {
	ID        string          `json:"id"`
	Kind      string          `json:"kind"`
	StudentID *uuid.UUID      `json:"student_id"`
	Title     string          `json:"title"`
	Sub       string          `json:"sub"`
	Value     *float64        `json:"value,omitempty"`
	Absent    bool            `json:"absent,omitempty"`
	Choices   []ReadingChoice `json:"choices"`
}

// Reading is a reading as the apps show it.
type Reading struct {
	ID            uuid.UUID      `json:"id"`
	TermID        uuid.UUID      `json:"term_id"`
	Term          string         `json:"term"`
	ClassID       uuid.UUID      `json:"class_id"`
	Class         string         `json:"class"`
	SubjectID     uuid.UUID      `json:"subject_id"`
	Subject       string         `json:"subject"`
	Assessment    string         `json:"assessment"`
	Max           int            `json:"max"`
	State         string         `json:"state"`
	SavedAt       time.Time      `json:"saved_at"`
	SubmittedAt   *time.Time     `json:"submitted_at"`
	UploadID      *uuid.UUID     `json:"upload_id"`
	By            ReadingBy      `json:"by"`
	Seconds       int            `json:"seconds"`
	Parts         []ReadingPart  `json:"parts"`
	Rows          []ReadingRow   `json:"rows"`
	NextStudentID *uuid.UUID     `json:"next_student_id"`
	Doubts        []ReadingDoubt `json:"doubts"`
	CanSubmit     bool           `json:"can_submit"`
	Scores        int            `json:"scores"`
}

// readingRec is a reading's row and everything it is read against.
type readingRec struct {
	id         uuid.UUID
	user       uuid.UUID
	state      string
	seconds    int
	uploadID   *uuid.UUID
	savedAt    time.Time
	submitted  *time.Time
	assessment Assessment
	f          sheetFor
	open       bool // the class's sheets are open
	body       readingBody
}

// readingAssessment is one of the term's assessments, by its name as
// written or typed ("ca2", "CA 2").
func readingAssessment(setup ResultsSetup, name string) (Assessment, error) {
	for _, a := range setup.Assessments {
		if squash(a.Name) == squash(name) {
			return a, nil
		}
	}
	var names []string
	for _, a := range setup.Assessments {
		names = append(names, a.Name)
	}
	return Assessment{}, invalid("the school's assessments are %s", strings.Join(names, ", "))
}

func sheetsOpen(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID) (bool, error) {
	a, err := approvalOf(ctx, tx, tenant, term, class, false)
	return !a.settled(), err
}

func lockedRefusal(class string) error {
	return &ReadingRefusal{Code: ReadingLocked, Msg: class + "'s sheets are closed: its results are approved or published"}
}

// OpenReading opens the person's draft reading of a subject's assessment
// for a class and term, or answers the one open.
func (s *Schools) OpenReading(ctx context.Context, tx pgx.Tx, tenant, termID, class, subject uuid.UUID, assessment string, v Viewer) (Reading, error) {
	if v.UserID == uuid.Nil {
		return Reading{}, ErrNotYours
	}
	f, err := s.sheetFor(ctx, tx, tenant, termID, class, &subject, v)
	if err != nil {
		return Reading{}, err
	}
	a, err := readingAssessment(f.setup, assessment)
	if err != nil {
		return Reading{}, err
	}
	if err := lockClass(ctx, tx, f.term.ID, class); err != nil {
		return Reading{}, err
	}
	open, err := sheetsOpen(ctx, tx, tenant, f.term.ID, class)
	if err != nil {
		return Reading{}, err
	}
	if !open {
		return Reading{}, lockedRefusal(f.class.Class)
	}
	var id uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM school_readings WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3 AND subject_id = $4 AND assessment = $5 AND user_id = $6 AND state = 'draft'`,
		tenant, f.term.ID, class, subject, a.Name, v.UserID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		id = newID()
		body, err := s.sealReading(ctx, tx, tenant, id, newReadingBody())
		if err != nil {
			return Reading{}, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_readings (id, tenant_id, term_id, class_id, subject_id, assessment, user_id, body) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			id, tenant, f.term.ID, class, subject, a.Name, v.UserID, body); err != nil {
			return Reading{}, err
		}
	} else if err != nil {
		return Reading{}, err
	}
	return s.ReadingOf(ctx, tx, tenant, id, v)
}

func (s *Schools) sealReading(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, b readingBody) (map[string]any, error) {
	env, err := s.Vault.SealTx(ctx, tx, tenant, "school_reading", id.String())
	if err != nil {
		return nil, err
	}
	subject, _ := env["subject"].(string)
	return s.Vault.SealUnderTx(ctx, tx, tenant, subject, "school_reading", b)
}

// loadReading reads a reading for the viewer: its reader, or those who
// set results up or check them (others: not found). forUpdate takes the
// reading and its class for the rest of the transaction.
func (s *Schools) loadReading(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, v Viewer, forUpdate bool) (readingRec, error) {
	var rec readingRec
	if err := need(ctx, tx, tenant); err != nil {
		return rec, err
	}
	q := `SELECT user_id, term_id, class_id, subject_id, assessment, state, body, seconds, upload_id, updated_at, submitted_at FROM school_readings WHERE tenant_id = $1 AND id = $2`
	if forUpdate {
		q += ` FOR UPDATE`
	}
	var term, class, subject uuid.UUID
	var assessment string
	var raw map[string]any
	err := tx.QueryRow(ctx, q, tenant, id).Scan(&rec.user, &term, &class, &subject, &assessment, &rec.state, &raw, &rec.seconds, &rec.uploadID, &rec.savedAt, &rec.submitted)
	if errors.Is(err, pgx.ErrNoRows) {
		return rec, ErrNotFound
	}
	if err != nil {
		return rec, err
	}
	if rec.user != v.UserID && !v.Manage && !v.Approve {
		return rec, ErrNotFound
	}
	rec.id = id
	// Read as its reader would: the subject is theirs (or they set up
	// results); the viewer's own rights are checked by each change.
	f, err := s.sheetFor(ctx, tx, tenant, term, class, &subject, Viewer{UserID: rec.user, Manage: true})
	if err != nil {
		return rec, err
	}
	rec.f = f
	if rec.assessment, err = readingAssessment(f.setup, assessment); err != nil {
		rec.assessment = Assessment{Name: assessment, Max: 100}
	}
	if forUpdate {
		if err := lockClass(ctx, tx, term, class); err != nil {
			return rec, err
		}
	}
	if rec.open, err = sheetsOpen(ctx, tx, tenant, term, class); err != nil {
		return rec, err
	}
	rec.body = newReadingBody()
	erased, err := s.open(ctx, tx, tenant, raw, &rec.body)
	if err != nil {
		return rec, err
	}
	if erased {
		rec.body = newReadingBody()
	}
	if rec.body.Rows == nil {
		rec.body.Rows = map[string]readingRowIn{}
	}
	if rec.body.Parts == nil {
		rec.body.Parts = map[string]string{}
	}
	if rec.body.Doubts == nil {
		rec.body.Doubts = []nameDoubt{}
	}
	return rec, nil
}

// mayChange: the reader, or those who set results up and may upload the
// subject's sheet.
func (rec readingRec) mayChange(v Viewer) bool {
	return v.UserID != uuid.Nil && (rec.user == v.UserID || v.Manage)
}

func (rec readingRec) draft() error {
	if rec.state != ReadingDraft {
		return &ReadingRefusal{Code: ReadingNotDraft, Msg: "this reading was submitted already: open a new one to read again"}
	}
	return nil
}

func (s *Schools) saveReading(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rec readingRec) error {
	body, err := s.sealReading(ctx, tx, tenant, rec.id, rec.body)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE school_readings SET body = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, rec.id, body)
	return err
}

// ReadingOf is a reading as the apps show it.
func (s *Schools) ReadingOf(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, v Viewer) (Reading, error) {
	rec, err := s.loadReading(ctx, tx, tenant, id, v, false)
	if err != nil {
		return Reading{}, err
	}
	return s.readingOut(ctx, tx, tenant, rec)
}

func (s *Schools) readingOut(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rec readingRec) (Reading, error) {
	f, a := rec.f, rec.assessment
	out := Reading{ID: rec.id, TermID: f.term.ID, Term: f.term.Label(), ClassID: f.class.ClassID, Class: f.class.Class, SubjectID: f.subject.SubjectID,
		Subject: f.subject.Name, Assessment: a.Name, Max: a.Max, State: rec.state, SavedAt: rec.savedAt, SubmittedAt: rec.submitted, UploadID: rec.uploadID,
		By: ReadingBy{ID: rec.user, Name: userName(ctx, tx, rec.user)}, Seconds: rec.seconds, Parts: []ReadingPart{}, Rows: []ReadingRow{}, Doubts: []ReadingDoubt{}}
	rows, err := tx.Query(ctx, `SELECT seq, seconds FROM school_reading_parts WHERE tenant_id = $1 AND reading_id = $2 ORDER BY seq`, tenant, rec.id)
	if err != nil {
		return out, err
	}
	out.Parts, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ReadingPart, error) {
		var p ReadingPart
		return p, r.Scan(&p.Seq, &p.Seconds)
	})
	if err != nil {
		return out, err
	}
	for i := range out.Parts {
		out.Parts[i].Heard = rec.body.Parts[strconv.Itoa(out.Parts[i].Seq)]
	}
	scored := map[uuid.UUID]bool{}
	last, lastAt := -1, 0
	for i, st := range f.students {
		r, ok := rec.body.Rows[st.ID.String()]
		row := ReadingRow{StudentID: st.ID, Name: st.Name}
		if ok && (r.Value != nil || r.Absent) {
			row.Value, row.Absent, row.Heard = r.Value, r.Absent, r.Heard
			if r.Absent {
				row.Value = nil
			}
			row.Doubt = row.Value != nil && *row.Value > float64(a.Max)+1e-9
			scored[st.ID] = true
			out.Scores++
			if row.Doubt {
				id := st.ID
				out.Doubts = append(out.Doubts, ReadingDoubt{ID: "max-" + st.ID.String(), Kind: "over_max", StudentID: &id,
					Title: fmt.Sprintf("%s: %s?", st.Name, fmtScore(*row.Value)),
					Sub:   fmt.Sprintf("%s is out of %d · heard “%s”", a.Name, a.Max, r.Heard), Choices: overChoices(*row.Value, a.Max)})
			}
			if r.Order > lastAt {
				last, lastAt = i, r.Order
			}
		}
		out.Rows = append(out.Rows, row)
	}
	// The next to say: the first after the last heard with no score yet.
	for i := last + 1; i < len(f.students); i++ {
		if !scored[f.students[i].ID] {
			id := f.students[i].ID
			out.NextStudentID = &id
			break
		}
	}
	// The names not placed, in the order heard.
	names := slices.Clone(rec.body.Doubts)
	slices.SortStableFunc(names, func(x, y nameDoubt) int { return x.Order - y.Order })
	maxOrder := 0
	for _, r := range rec.body.Rows {
		maxOrder = max(maxOrder, r.Order)
	}
	for _, d := range names {
		maxOrder = max(maxOrder, d.Order)
	}
	for _, d := range names {
		said := "ABS"
		if !d.Absent && d.Value != nil {
			said = fmtScore(*d.Value)
		}
		where := "heard after " + d.After
		switch {
		case d.Order == maxOrder:
			where = "heard last"
		case d.After == "":
			where = "heard first"
		}
		title := fmt.Sprintf("“%s”: not in %s", d.Name, f.class.Class)
		if len(d.Fits) > 1 {
			title = fmt.Sprintf("“%s”: %d in %s", d.Name, len(d.Fits), f.class.Class)
		}
		out.Doubts = append(out.Doubts, ReadingDoubt{ID: d.ID, Kind: "name", Title: title, Sub: where + " · " + said,
			Value: d.Value, Absent: d.Absent, Choices: nameChoices(d, f.students, scored)})
	}
	out.CanSubmit = rec.state == ReadingDraft && len(out.Doubts) == 0 && out.Scores > 0 && rec.open
	return out, nil
}

// ReadingPartIn is one part heard: its number, when it was said, its
// length, the words heard, and where its sound is kept.
type ReadingPartIn struct {
	Seq        int
	SaidAt     time.Time
	Seconds    int
	Words      string
	AudioPath  *string
	AudioType  *string
	AudioUntil *time.Time
}

// ReadingPartFor checks a part may be added to a reading by the viewer
// (its reader, while it is a draft), and whether that part is in already.
func (s *Schools) ReadingPartFor(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, seq int, v Viewer) (bool, error) {
	rec, err := s.loadReading(ctx, tx, tenant, id, v, false)
	if err != nil {
		return false, err
	}
	if rec.user != v.UserID {
		return false, ErrNotYours
	}
	var in bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_reading_parts WHERE tenant_id = $1 AND reading_id = $2 AND seq = $3)`, tenant, id, seq).Scan(&in); err != nil {
		return false, err
	}
	if in {
		return true, nil
	}
	return false, rec.draft()
}

// AddReadingPart merges one part's words into a draft and keeps the part.
// count is called once the part is known to be new (the reading taken),
// to count its seconds; added is false when the part was in already
// (nothing stored twice).
func (s *Schools) AddReadingPart(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, p ReadingPartIn, v Viewer, count func() error) (Reading, bool, error) {
	rec, err := s.loadReading(ctx, tx, tenant, id, v, true)
	if err != nil {
		return Reading{}, false, err
	}
	if rec.user != v.UserID {
		return Reading{}, false, ErrNotYours
	}
	var in bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_reading_parts WHERE tenant_id = $1 AND reading_id = $2 AND seq = $3)`, tenant, id, p.Seq).Scan(&in); err != nil {
		return Reading{}, false, err
	}
	if in {
		out, err := s.readingOut(ctx, tx, tenant, rec)
		return out, false, err
	}
	if err := rec.draft(); err != nil {
		return Reading{}, false, err
	}
	if p.Seq < 1 || p.Seq > 500 {
		return Reading{}, false, invalid("seq is the part's number, from 1")
	}
	if count != nil {
		if err := count(); err != nil {
			return Reading{}, false, err
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO school_reading_parts (tenant_id, reading_id, seq, seconds, said_at, audio_path, audio_type, audio_until) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		tenant, id, p.Seq, p.Seconds, p.SaidAt, p.AudioPath, p.AudioType, p.AudioUntil); err != nil {
		return Reading{}, false, err
	}
	rec.body.hear(p.Seq, p.Words, rec.f.students)
	if err := s.saveReading(ctx, tx, tenant, rec); err != nil {
		return Reading{}, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE school_readings SET seconds = seconds + $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, p.Seconds); err != nil {
		return Reading{}, false, err
	}
	rec.seconds += p.Seconds
	rec.savedAt = time.Now()
	out, err := s.readingOut(ctx, tx, tenant, rec)
	return out, true, err
}

// changeDraft loads a draft the viewer may change, applies change, saves
// it and answers it.
func (s *Schools) changeDraft(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, v Viewer, change func(rec *readingRec) error) (Reading, error) {
	rec, err := s.loadReading(ctx, tx, tenant, id, v, true)
	if err != nil {
		return Reading{}, err
	}
	if !rec.mayChange(v) {
		return Reading{}, ErrNotYours
	}
	if err := rec.draft(); err != nil {
		return Reading{}, err
	}
	if err := change(&rec); err != nil {
		return Reading{}, err
	}
	if err := s.saveReading(ctx, tx, tenant, rec); err != nil {
		return Reading{}, err
	}
	rec.savedAt = time.Now()
	return s.readingOut(ctx, tx, tenant, rec)
}

// RowSet types one student's score in a reading: a value, absent, or
// cleared.
type RowSet struct {
	Value  *float64 `json:"value"`
	Absent bool     `json:"absent"`
	Clear  bool     `json:"clear"`
}

func checkScore(v float64, a Assessment) error {
	switch {
	case math.IsNaN(v) || math.IsInf(v, 0) || v < 0:
		return invalid("a score can't be below 0")
	case v > float64(a.Max)+1e-9:
		return invalid("%s is out of %d", a.Name, a.Max)
	case math.Abs(math.Round(v*100)/100-v) > 1e-9:
		return invalid("a score has up to two decimal places")
	}
	return nil
}

// SetReadingRow types, marks absent or clears one student's score; a
// typed score settles their over-max doubt.
func (s *Schools) SetReadingRow(ctx context.Context, tx pgx.Tx, tenant, id, student uuid.UUID, in RowSet, v Viewer) (Reading, error) {
	return s.changeDraft(ctx, tx, tenant, id, v, func(rec *readingRec) error {
		if !slices.ContainsFunc(rec.f.students, func(st enrolledStudent) bool { return st.ID == student }) {
			return invalid("that student is not in %s this term", rec.f.class.Class)
		}
		n := 0
		for _, b := range []bool{in.Value != nil, in.Absent, in.Clear} {
			if b {
				n++
			}
		}
		if n != 1 {
			return invalid("give one of value, absent or clear")
		}
		key := student.String()
		switch {
		case in.Clear:
			delete(rec.body.Rows, key)
		case in.Absent:
			rec.body.Rows[key] = readingRowIn{Absent: true, Order: rec.body.Rows[key].Order}
		default:
			if err := checkScore(*in.Value, rec.assessment); err != nil {
				return err
			}
			rec.body.Rows[key] = readingRowIn{Value: round2(in.Value), Order: rec.body.Rows[key].Order}
		}
		return nil
	})
}

// SettleReadingDoubt answers a doubt: a name's with a student's id (the
// score goes to them) or "none" (dropped); an over-max one with the
// score as text.
func (s *Schools) SettleReadingDoubt(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, doubt, value string, v Viewer) (Reading, error) {
	return s.changeDraft(ctx, tx, tenant, id, v, func(rec *readingRec) error {
		value = strings.TrimSpace(value)
		if st, ok := strings.CutPrefix(doubt, "max-"); ok {
			r, ok := rec.body.Rows[st]
			if !ok || r.Value == nil || *r.Value <= float64(rec.assessment.Max)+1e-9 {
				return ErrNotFound
			}
			n, err := strconv.ParseFloat(strings.ReplaceAll(value, ",", "."), 64)
			if err != nil {
				return invalid("give the score as a number, such as 1.2")
			}
			if err := checkScore(n, rec.assessment); err != nil {
				return err
			}
			r.Value = round2(&n)
			rec.body.Rows[st] = r
			return nil
		}
		i := slices.IndexFunc(rec.body.Doubts, func(d nameDoubt) bool { return d.ID == doubt })
		if i < 0 {
			return ErrNotFound
		}
		d := rec.body.Doubts[i]
		if value != "none" {
			st, err := uuid.Parse(value)
			if err != nil || !slices.ContainsFunc(rec.f.students, func(x enrolledStudent) bool { return x.ID == st }) {
				return invalid("choose a student of %s, or none", rec.f.class.Class)
			}
			rec.body.Rows[st.String()] = readingRowIn{Value: d.Value, Absent: d.Absent, Heard: d.Heard, Order: d.Order}
		}
		rec.body.Doubts = slices.Delete(rec.body.Doubts, i, i+1)
		return nil
	})
}

// SubmitReading puts a reading's scores in: only that subject's
// assessment, only for the students it has a score for (a value or ABS),
// as an upload of kind voice; those who check results are told when it
// brings the class's last subject in.
func (s *Schools) SubmitReading(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, v Viewer, by string) (Reading, error) {
	rec, err := s.loadReading(ctx, tx, tenant, id, v, true)
	if err != nil {
		return Reading{}, err
	}
	if !rec.mayChange(v) {
		return Reading{}, ErrNotYours
	}
	if err := rec.draft(); err != nil {
		return Reading{}, err
	}
	// The reader may still upload the subject's sheet.
	if _, err := s.sheetFor(ctx, tx, tenant, rec.f.term.ID, rec.f.class.ClassID, &rec.f.subject.SubjectID, v); err != nil {
		return Reading{}, err
	}
	if !rec.open {
		return Reading{}, lockedRefusal(rec.f.class.Class)
	}
	now, err := s.readingOut(ctx, tx, tenant, rec)
	if err != nil {
		return Reading{}, err
	}
	switch {
	case len(now.Doubts) > 0:
		return Reading{}, &ReadingRefusal{Code: ReadingDoubts, Msg: fmt.Sprintf("settle the %d in doubt first", len(now.Doubts))}
	case now.Scores == 0:
		return Reading{}, &ReadingRefusal{Code: ReadingEmpty, Msg: "no score was read yet"}
	}
	f, a := rec.f, rec.assessment
	sub := f.subject.SubjectID
	var students []uuid.UUID
	vals := map[uuid.UUID]*float64{}
	for _, row := range now.Rows {
		if row.Value != nil || row.Absent {
			students = append(students, row.StudentID)
			vals[row.StudentID] = row.Value
		}
	}
	// What each had before, to say what changed and to undo it.
	rec.body.Before = map[string]scoreBefore{}
	rows, err := tx.Query(ctx, `SELECT student_id, value::float8 FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = $3 AND assessment = $4 AND student_id = ANY($5)`,
		tenant, f.term.ID, sub, a.Name, students)
	if err != nil {
		return Reading{}, err
	}
	for rows.Next() {
		var st uuid.UUID
		var val *float64
		if err := rows.Scan(&st, &val); err != nil {
			rows.Close()
			return Reading{}, err
		}
		rec.body.Before[st.String()] = scoreBefore{Had: true, Value: val}
	}
	if err := rows.Err(); err != nil {
		return Reading{}, err
	}
	changed := 0
	for _, st := range students {
		b, had := rec.body.Before[st.String()]
		if !had {
			rec.body.Before[st.String()] = scoreBefore{}
		}
		if !had || !sameScore(b.Value, vals[st]) {
			changed++
		}
	}
	before, err := subjectsIn(ctx, tx, tenant, f.term.ID, f.class.ClassID)
	if err != nil {
		return Reading{}, err
	}
	setup, _ := json.Marshal(f.setup)
	if _, err := tx.Exec(ctx, `INSERT INTO school_term_results_setup (tenant_id, term_id, setup) VALUES ($1, $2, $3) ON CONFLICT (term_id) DO NOTHING`, tenant, f.term.ID, setup); err != nil {
		return Reading{}, err
	}
	user, err := actorUser(ctx, tx, v.UserID, by)
	if err != nil {
		return Reading{}, err
	}
	changes, _ := json.Marshal([]SubjectChange{{Subject: f.subject.Name, Changed: changed, New: len(before) == 0 || !hasIn(before, sub)}})
	h := sha256.Sum256([]byte("reading:" + id.String()))
	upload := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO school_score_uploads (id, tenant_id, term_id, class_id, subject_id, file_name, file_hash, subjects, students, changes, uploaded_by_user, created_by, kind, note, reading_id, seconds)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, '', $14, $15)`,
		upload, tenant, f.term.ID, f.class.ClassID, sub, a.Name+", read aloud", hex.EncodeToString(h[:])[:32], []uuid.UUID{sub}, len(students), changes, user, by, UploadVoice, id, rec.seconds); err != nil {
		return Reading{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = $3 AND assessment = $4 AND student_id = ANY($5)`,
		tenant, f.term.ID, sub, a.Name, students); err != nil {
		return Reading{}, err
	}
	batch := &pgx.Batch{}
	for _, st := range students {
		batch.Queue(`INSERT INTO school_scores (tenant_id, term_id, student_id, subject_id, assessment, value, upload_id) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			tenant, f.term.ID, st, sub, a.Name, vals[st], upload)
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return Reading{}, err
	}
	if err := s.saveReading(ctx, tx, tenant, rec); err != nil {
		return Reading{}, err
	}
	if err := tx.QueryRow(ctx, `UPDATE school_readings SET state = 'submitted', upload_id = $3, submitted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 RETURNING submitted_at, updated_at`,
		tenant, id, upload).Scan(&rec.submitted, &rec.savedAt); err != nil {
		return Reading{}, err
	}
	rec.state, rec.uploadID = ReadingSubmitted, &upload
	if err := tellReady(ctx, tx, tenant, f, before, v.UserID, by); err != nil {
		return Reading{}, err
	}
	return s.readingOut(ctx, tx, tenant, rec)
}

func hasIn(in map[uuid.UUID]subjectIn, sub uuid.UUID) bool {
	_, ok := in[sub]
	return ok
}

// undoable refuses undoing a submitted reading the viewer may not undo
// (UndoReading): it must be submitted, the class's sheets open, the
// viewer still allowed to upload the subject's sheet (as Submit checks),
// and no later upload may have changed those scores. It answers the
// students it read.
func (s *Schools) undoable(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rec readingRec, v Viewer) ([]uuid.UUID, error) {
	if !rec.mayChange(v) {
		return nil, ErrNotYours
	}
	if rec.state != ReadingSubmitted || rec.uploadID == nil {
		return nil, &ReadingRefusal{Code: ReadingNotDraft, Msg: "only a submitted reading can be undone"}
	}
	if !rec.open {
		return nil, lockedRefusal(rec.f.class.Class)
	}
	// The viewer may still upload the subject's sheet.
	if _, err := s.sheetFor(ctx, tx, tenant, rec.f.term.ID, rec.f.class.ClassID, &rec.f.subject.SubjectID, v); err != nil {
		return nil, err
	}
	f, a := rec.f, rec.assessment
	var students []uuid.UUID
	for k := range rec.body.Before {
		if st, err := uuid.Parse(k); err == nil {
			students = append(students, st)
		}
	}
	var still int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = $3 AND assessment = $4 AND student_id = ANY($5) AND upload_id = $6`,
		tenant, f.term.ID, f.subject.SubjectID, a.Name, students, *rec.uploadID).Scan(&still); err != nil {
		return nil, err
	}
	if still != len(students) {
		return nil, &ReadingRefusal{Code: ReadingChanged, Msg: fmt.Sprintf("%s %s was changed since it was read aloud: change it there", f.subject.Name, a.Name)}
	}
	return students, nil
}

// UndoReading puts the assessment back as it was before the reading was
// submitted, for those students, as an edit ("Read aloud undone"); while
// the class's sheets are open and no later upload changed those scores.
func (s *Schools) UndoReading(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, v Viewer, by string) (Reading, error) {
	rec, err := s.loadReading(ctx, tx, tenant, id, v, true)
	if err != nil {
		return Reading{}, err
	}
	students, err := s.undoable(ctx, tx, tenant, rec, v)
	if err != nil {
		return Reading{}, err
	}
	f, a := rec.f, rec.assessment
	sub := f.subject.SubjectID
	user, err := actorUser(ctx, tx, v.UserID, by)
	if err != nil {
		return Reading{}, err
	}
	before, err := subjectsIn(ctx, tx, tenant, f.term.ID, f.class.ClassID)
	if err != nil {
		return Reading{}, err
	}
	changes, _ := json.Marshal([]SubjectChange{{Subject: f.subject.Name, Changed: len(students)}})
	h := sha256.Sum256([]byte("reading undone:" + id.String()))
	upload := newID()
	if _, err := tx.Exec(ctx, `INSERT INTO school_score_uploads (id, tenant_id, term_id, class_id, subject_id, file_name, file_hash, subjects, students, changes, uploaded_by_user, created_by, kind, note, reading_id)
		VALUES ($1, $2, $3, $4, $5, '', $6, $7, $8, $9, $10, $11, $12, 'Read aloud undone', $13)`,
		upload, tenant, f.term.ID, f.class.ClassID, sub, hex.EncodeToString(h[:])[:32], []uuid.UUID{sub}, len(students), changes, user, by, UploadEdit, id); err != nil {
		return Reading{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM school_scores WHERE tenant_id = $1 AND term_id = $2 AND subject_id = $3 AND assessment = $4 AND student_id = ANY($5)`,
		tenant, f.term.ID, sub, a.Name, students); err != nil {
		return Reading{}, err
	}
	batch := &pgx.Batch{}
	for _, st := range students {
		if b := rec.body.Before[st.String()]; b.Had {
			batch.Queue(`INSERT INTO school_scores (tenant_id, term_id, student_id, subject_id, assessment, value, upload_id) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				tenant, f.term.ID, st, sub, a.Name, b.Value, upload)
		}
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return Reading{}, err
	}
	if err := tx.QueryRow(ctx, `UPDATE school_readings SET state = 'undone', undone_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 RETURNING updated_at`,
		tenant, id).Scan(&rec.savedAt); err != nil {
		return Reading{}, err
	}
	rec.state = ReadingUndone
	if err := tellNotReady(ctx, tx, tenant, f, before, v.UserID); err != nil {
		return Reading{}, err
	}
	return s.readingOut(ctx, tx, tenant, rec)
}

// DiscardReading deletes a draft and its parts: the paths of the parts'
// sound, to delete from storage.
func (s *Schools) DiscardReading(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, v Viewer) ([]string, error) {
	rec, err := s.loadReading(ctx, tx, tenant, id, v, true)
	if err != nil {
		return nil, err
	}
	if !rec.mayChange(v) {
		return nil, ErrNotYours
	}
	if err := rec.draft(); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `DELETE FROM school_reading_parts WHERE tenant_id = $1 AND reading_id = $2 RETURNING audio_path`, tenant, id)
	if err != nil {
		return nil, err
	}
	paths, err := pgx.CollectRows(rows, pgx.RowTo[*string])
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM school_readings WHERE tenant_id = $1 AND id = $2`, tenant, id); err != nil {
		return nil, err
	}
	var out []string
	for _, p := range paths {
		if p != nil {
			out = append(out, *p)
		}
	}
	return out, nil
}

// ReadingAudio is where a part's sound is kept, and its type; nil once
// past the keeping time.
func (s *Schools) ReadingAudio(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, seq int, v Viewer) (*string, string, error) {
	if _, err := s.loadReading(ctx, tx, tenant, id, v, false); err != nil {
		return nil, "", err
	}
	var path, typ *string
	err := tx.QueryRow(ctx, `SELECT audio_path, audio_type FROM school_reading_parts WHERE tenant_id = $1 AND reading_id = $2 AND seq = $3`, tenant, id, seq).Scan(&path, &typ)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil || path == nil {
		return nil, "", err
	}
	t := ""
	if typ != nil {
		t = *typ
	}
	return path, t, nil
}

// SpeechWords are the school's own words a speech service is told to
// expect in a school's recordings (§29): its assessments, class names,
// subject names and fee names. Students', guardians' and families' names
// are never among them.
func SpeechWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	add := func(w string) {
		w = strings.TrimSpace(w)
		if k := strings.ToLower(w); w != "" && !seen[k] {
			seen[k] = true
			out = append(out, w)
		}
	}
	setup, err := resultsSetup(ctx, tx, tenant)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	for _, a := range setup.Assessments {
		add(a.Name)
	}
	rows, err := tx.Query(ctx, `SELECT w FROM (
			SELECT 1 AS k, class_order AS o, btrim(name || ' ' || arm) AS w FROM school_classes WHERE tenant_id = $1 AND deleted_at IS NULL
			UNION ALL SELECT 2, 0, name FROM school_subjects WHERE tenant_id = $1 AND deleted_at IS NULL
			UNION ALL SELECT DISTINCT 3, 0, name FROM school_fee_items WHERE tenant_id = $1
		) x ORDER BY k, o, w LIMIT 300`, tenant)
	if err != nil {
		return nil, err
	}
	words, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, w := range words {
		add(w)
	}
	return out, nil
}

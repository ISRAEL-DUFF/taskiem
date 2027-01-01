package schools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/notices"
)

// Results set up again (docs/spec/school-results.md 4): what this term is
// scored with once its first scores are in, and taking the school's set-up
// as it is now for it; a new session's subjects and teachers started from
// the last one's; what an approved class took, kept; and telling a person
// they were named a teacher.

// --- the set-up a term uses ---

// SetupDiffers is one thing the term is scored with that the school's
// set-up now says otherwise, in words. Keeps: it stays so for the term even
// when the rest is taken (assessments with scores in).
type SetupDiffers struct {
	What  string `json:"what"`
	Term  string `json:"term"`
	Now   string `json:"now"`
	Keeps bool   `json:"keeps"`
}

// SetupInUse is the current term's own set-up: kept since its first scores
// came in, so a change to the school's counts from the next term.
type SetupInUse struct {
	TermID  uuid.UUID      `json:"term_id"`
	Term    string         `json:"term"`
	Differs []SetupDiffers `json:"differs"`
	// MayUse: the school's set-up now may be taken for this term too; Why
	// says why not, when something differs.
	MayUse bool   `json:"may_use"`
	Why    string `json:"why"`
}

func setupWords(x ResultsSetup) map[string]string {
	var as, sc []string
	for _, a := range x.Assessments {
		as = append(as, fmt.Sprintf("%s %d", a.Name, a.Max))
	}
	for _, b := range x.Scale {
		sc = append(sc, strings.TrimSpace(fmt.Sprintf("%s %d to %d %s", b.Grade, b.From, b.To, b.Word)))
	}
	out := map[string]string{"Assessments": strings.Join(as, ", "), "Grades": strings.Join(sc, ", "), "Pass mark": fmt.Sprint(x.PassMark),
		"Positions": "not shown", "A missed exam": "left out of the average", "What teachers rate": strings.Join(x.Ratings, ", ")}
	if x.ShowPositions {
		out["Positions"] = "shown, ties as 1st, 2nd, 2nd, 4th"
		if x.Ties == TiesDense {
			out["Positions"] = "shown, ties as 1st, 2nd, 2nd, 3rd"
		}
	}
	if x.MissedExam == MissedExamCountZero {
		out["A missed exam"] = "counted as zero"
	}
	if out["What teachers rate"] == "" {
		out["What teachers rate"] = "nothing"
	}
	return out
}

// SetupThisTerm is the current term's own set-up, against the school's
// now; nil while the term has none (no scores yet: it uses the school's).
func (s *Schools) SetupThisTerm(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*SetupInUse, error) {
	t, err := resultTerm(ctx, tx, tenant, nil)
	if errors.Is(err, ErrState) {
		return nil, nil // no session yet
	}
	if err != nil {
		return nil, err
	}
	var kept bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_term_results_setup WHERE tenant_id = $1 AND term_id = $2)`, tenant, t.ID).Scan(&kept); err != nil || !kept {
		return nil, err
	}
	used, err := termSetup(ctx, tx, tenant, t.ID)
	if err != nil {
		return nil, err
	}
	now, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	var scored bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_scores WHERE tenant_id = $1 AND term_id = $2)`, tenant, t.ID).Scan(&scored); err != nil {
		return nil, err
	}
	out := &SetupInUse{TermID: t.ID, Term: t.Label(), Differs: []SetupDiffers{}}
	was, is := setupWords(used), setupWords(now)
	for _, what := range []string{"Assessments", "Grades", "Pass mark", "Positions", "A missed exam", "What teachers rate"} {
		if was[what] == is[what] {
			continue
		}
		d := SetupDiffers{What: what, Term: was[what], Now: is[what], Keeps: what == "Assessments" && scored}
		out.Differs = append(out.Differs, d)
		out.MayUse = out.MayUse || !d.Keeps
	}
	if len(out.Differs) == 0 {
		return out, nil
	}
	if !out.MayUse {
		out.Why = "Scores are in for this term's assessments already, so new ones count from the next term."
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT c.name, c.arm FROM school_class_results r JOIN school_classes c ON c.id = r.class_id
		WHERE r.tenant_id = $1 AND r.term_id = $2 AND r.state IN ('approved', 'published') ORDER BY c.class_order, lower(c.name), lower(c.arm)`, tenant, t.ID)
	if err != nil {
		return nil, err
	}
	settled, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (string, error) {
		var name, arm string
		err := r.Scan(&name, &arm)
		return Label(name, arm), err
	})
	if err != nil {
		return nil, err
	}
	if len(settled) > 0 {
		out.MayUse = false
		out.Why = "Results are approved or published already this term (" + few(settled) + "), so the change counts from the next term."
	}
	return out, nil
}

// few names up to three, then how many more.
func few(xs []string) string {
	if len(xs) > 4 {
		xs = append(slices.Clone(xs[:3]), fmt.Sprintf("%d more", len(xs)-3))
	}
	return andList(xs)
}

// UseSetupThisTerm takes the school's set-up as it is now for the current
// term too: only while no class of it is approved or published. The
// assessments stay as they are once scores are in for them.
func (s *Schools) UseSetupThisTerm(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*SetupInUse, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return nil, err
	}
	t, err := resultTerm(ctx, tx, tenant, nil)
	if err != nil {
		return nil, err
	}
	// Every class of the term, so none is approved meanwhile.
	rows, err := tx.Query(ctx, `SELECT DISTINCT class_id FROM school_enrollments WHERE tenant_id = $1 AND term_id = $2 ORDER BY class_id`, tenant, t.ID)
	if err != nil {
		return nil, err
	}
	classes, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	for _, c := range classes {
		if err := lockClass(ctx, tx, t.ID, c); err != nil {
			return nil, err
		}
	}
	x, err := s.SetupThisTerm(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	if x == nil || len(x.Differs) == 0 {
		return nil, refused("%s uses the school's set-up as it is already", t.Label())
	}
	if !x.MayUse {
		return nil, refused("%s", strings.ToLower(x.Why[:1])+strings.TrimSuffix(x.Why[1:], "."))
	}
	used, err := termSetup(ctx, tx, tenant, t.ID)
	if err != nil {
		return nil, err
	}
	now, err := resultsSetup(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	for _, d := range x.Differs {
		if d.Keeps {
			now.Assessments = used.Assessments
		}
	}
	raw, err := json.Marshal(now)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE school_term_results_setup SET setup = $3 WHERE tenant_id = $1 AND term_id = $2`, tenant, t.ID, raw); err != nil {
		return nil, err
	}
	return s.SetupThisTerm(ctx, tx, tenant)
}

// --- what an approved class took ---

// subjectsFor are a class's subjects for a term: what it takes this
// session or, once its results are approved, what they were approved with,
// whatever the class's list says since.
func (s *Schools) subjectsFor(ctx context.Context, tx pgx.Tx, tenant, class uuid.UUID, t ResultTerm) (ClassSubjects, error) {
	cs, err := s.ClassSubjectsOf(ctx, tx, tenant, class, &t.SessionID)
	if err != nil {
		return cs, err
	}
	var kept []uuid.UUID
	err = tx.QueryRow(ctx, `SELECT subjects FROM school_class_results WHERE tenant_id = $1 AND term_id = $2 AND class_id = $3 AND state IN ('approved', 'published')`,
		tenant, t.ID, class).Scan(&kept)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && kept == nil) {
		return cs, nil
	}
	if err != nil {
		return cs, err
	}
	have := map[uuid.UUID]ClassSubject{}
	for _, x := range cs.Subjects {
		have[x.SubjectID] = x
	}
	rows, err := tx.Query(ctx, `SELECT x.id, x.name, x.short_name FROM unnest($2::uuid[]) WITH ORDINALITY AS k(id, n) JOIN school_subjects x ON x.id = k.id AND x.tenant_id = $1 ORDER BY k.n`, tenant, kept)
	if err != nil {
		return cs, err
	}
	cs.Subjects, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ClassSubject, error) {
		var x ClassSubject
		if err := r.Scan(&x.SubjectID, &x.Name, &x.ShortName); err != nil {
			return x, err
		}
		x.Teacher = have[x.SubjectID].Teacher
		return x, nil
	})
	return cs, err
}

// subjectsMayChange refuses changing which subjects a class takes while
// its results of the session's latest term are approved (send them back
// first), and taking one off them once they are published. Teachers may
// change at any time. An earlier term keeps what it was approved with.
func subjectsMayChange(ctx context.Context, tx pgx.Tx, tenant, class, session uuid.UUID, before ClassSubjects, after []uuid.UUID) error {
	var gone []string
	for _, x := range before.Subjects {
		if !slices.Contains(after, x.SubjectID) {
			gone = append(gone, x.Name)
		}
	}
	added := len(after) > len(before.Subjects)-len(gone)
	if len(gone) == 0 && !added {
		return nil
	}
	var term uuid.UUID
	var name string
	err := tx.QueryRow(ctx, `SELECT id, name FROM school_terms WHERE tenant_id = $1 AND session_id = $2 ORDER BY current DESC, (started_at IS NOT NULL) DESC, starts_on DESC LIMIT 1`, tenant, session).Scan(&term, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := lockClass(ctx, tx, term, class); err != nil {
		return err
	}
	a, err := approvalOf(ctx, tx, tenant, term, class, false)
	if err != nil {
		return err
	}
	switch {
	case a == nil:
	case a.State == ResultApproved:
		return refused("%s's %s results are approved: send them back first, on the class's results page, then change its subjects. Its teachers can change now", before.Class, name)
	case a.State == ResultPublished && len(gone) > 0:
		return refused("%s's %s results are published with %s in them, so it can't be taken off the class this term. To change a score, ask for a correction on the class's results page", before.Class, name, andList(gone))
	}
	return nil
}

// --- telling teachers ---

// classChange is a class's subjects and teachers before and after a save.
type classChange struct{ before, after ClassSubjects }

// tellNamed tells each person newly named a class's teacher, or a
// subject's, in the bell: once for one save, whatever they were given, and
// never the person who saved it. Those taken off are told too
// (tellTakenOff).
func tellNamed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, changes []classChange, by string) error {
	self, err := personOf(ctx, tx, by)
	if err != nil {
		return err
	}
	type given struct {
		class    ClassSubjects
		teacher  bool // the class's
		subjects []string
	}
	got := map[uuid.UUID][]*given{}
	var order []uuid.UUID
	of := func(u uuid.UUID, c ClassSubjects) *given {
		if _, ok := got[u]; !ok {
			order = append(order, u)
		}
		if n := len(got[u]); n > 0 && got[u][n-1].class.ClassID == c.ClassID {
			return got[u][n-1]
		}
		got[u] = append(got[u], &given{class: c})
		return got[u][len(got[u])-1]
	}
	for _, x := range changes {
		if t := x.after.ClassTeacher; t != nil && (x.before.ClassTeacher == nil || x.before.ClassTeacher.UserID != t.UserID) {
			of(t.UserID, x.after).teacher = true
		}
		was := map[uuid.UUID]uuid.UUID{}
		for _, sub := range x.before.Subjects {
			if sub.Teacher != nil {
				was[sub.SubjectID] = sub.Teacher.UserID
			}
		}
		for _, sub := range x.after.Subjects {
			if t := sub.Teacher; t != nil && was[sub.SubjectID] != t.UserID {
				g := of(t.UserID, x.after)
				g.subjects = append(g.subjects, sub.Name)
			}
		}
	}
	for _, u := range order {
		if self != nil && *self == u {
			continue
		}
		var lines []string
		classTeacher, teaches := false, false
		for _, g := range got[u] {
			classTeacher, teaches = classTeacher || g.teacher, teaches || len(g.subjects) > 0
			line := "You teach " + few(g.subjects) + " in " + g.class.Class
			switch {
			case g.teacher && len(g.subjects) > 0:
				line = "You are " + g.class.Class + "'s class teacher, and teach " + few(g.subjects) + " there"
			case g.teacher:
				line = "You are " + g.class.Class + "'s class teacher"
			}
			lines = append(lines, line)
		}
		first := got[u][0].class
		n := notices.Notice{Kind: "school_teaching", Level: notices.Info, Title: lines[0], Link: "/schools/results", Group: "school_teaching:" + first.ClassID.String() + ":" + newID().String()}
		if len(lines) > 1 {
			n.Title = fmt.Sprintf("You were named a teacher in %d classes", len(lines))
			n.Body = strings.Join(lines, ". ") + ". "
		}
		n.Body += "For the " + first.Session + " session."
		if teaches {
			n.Body += " Bring in your scores under Results."
		}
		if classTeacher {
			n.Body += " A class teacher fills in the comments, days present and ratings there."
		}
		if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, n); err != nil {
			return err
		}
	}
	return tellTakenOff(ctx, tx, tenant, changes, self)
}

// tellTakenOff tells each person who was a class's teacher, or a
// subject's, and is not any more: once for one save, and never the person
// who saved it.
func tellTakenOff(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, changes []classChange, self *uuid.UUID) error {
	lost := map[uuid.UUID][]string{}
	var order []uuid.UUID
	off := func(u uuid.UUID, line string) {
		if self != nil && *self == u {
			return
		}
		if _, ok := lost[u]; !ok {
			order = append(order, u)
		}
		lost[u] = append(lost[u], line)
	}
	for _, x := range changes {
		if t := x.before.ClassTeacher; t != nil && (x.after.ClassTeacher == nil || x.after.ClassTeacher.UserID != t.UserID) {
			off(t.UserID, "You are no longer "+x.before.Class+"'s class teacher")
		}
		is := map[uuid.UUID]uuid.UUID{}
		for _, sub := range x.after.Subjects {
			if sub.Teacher != nil {
				is[sub.SubjectID] = sub.Teacher.UserID
			}
		}
		took := map[uuid.UUID][]string{}
		var who []uuid.UUID
		for _, sub := range x.before.Subjects {
			t := sub.Teacher
			if t == nil || is[sub.SubjectID] == t.UserID {
				continue
			}
			if _, ok := took[t.UserID]; !ok {
				who = append(who, t.UserID)
			}
			took[t.UserID] = append(took[t.UserID], sub.Name)
		}
		for _, u := range who {
			off(u, "You no longer teach "+few(took[u])+" in "+x.before.Class)
		}
	}
	if len(changes) == 0 {
		return nil
	}
	first := changes[0].before
	for _, u := range order {
		// Somebody who left the school is told nothing more.
		var here bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2)`, tenant, u).Scan(&here); err != nil {
			return err
		}
		if !here {
			continue
		}
		n := notices.Notice{Kind: "school_teaching", Level: notices.Info, Title: lost[u][0], Link: "/schools/results",
			Body: "For the " + first.Session + " session. Scores you brought in stay as they are.", Group: "school_teaching_off:" + first.ClassID.String() + ":" + newID().String()}
		if len(lost[u]) > 1 {
			n.Body = strings.Join(lost[u][1:], ". ") + ". " + n.Body
		}
		if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, n); err != nil {
			return err
		}
	}
	return nil
}

// --- a new session from the last ---

// LastSession is what a new session's classes may start from: the session
// before, and how many classes with nothing set now had subjects or a
// class teacher in it.
type LastSession struct {
	Session string `json:"session"`
	From    string `json:"from"`
	Classes int    `json:"classes"`
	to      uuid.UUID
	from    uuid.UUID
	ids     []uuid.UUID
}

// LastSessionOf is the last session the current one's classes may start
// from; nil when there is none, or every class is set already.
func (s *Schools) LastSessionOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*LastSession, error) {
	x := LastSession{}
	var err error
	if x.to, x.Session, err = sessionFor(ctx, tx, tenant, nil); err != nil {
		if errors.Is(err, ErrState) {
			return nil, nil // no session yet
		}
		return nil, err
	}
	err = tx.QueryRow(ctx, `SELECT ss.id, ss.label FROM school_sessions ss WHERE ss.tenant_id = $1 AND ss.label < $2
		AND EXISTS (SELECT 1 FROM school_class_subjects cs WHERE cs.session_id = ss.id) ORDER BY ss.label DESC LIMIT 1`, tenant, x.Session).Scan(&x.from, &x.From)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT c.id FROM school_classes c WHERE c.tenant_id = $1 AND c.deleted_at IS NULL
		AND EXISTS (SELECT 1 FROM school_class_subjects cs JOIN school_subjects x ON x.id = cs.subject_id AND x.deleted_at IS NULL WHERE cs.class_id = c.id AND cs.session_id = $2)
		AND NOT EXISTS (SELECT 1 FROM school_class_subjects cs WHERE cs.class_id = c.id AND cs.session_id = $3)
		ORDER BY c.class_order, lower(c.name), lower(c.arm)`, tenant, x.from, x.to)
	if err != nil {
		return nil, err
	}
	if x.ids, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil || len(x.ids) == 0 {
		return nil, err
	}
	x.Classes = len(x.ids)
	return &x, nil
}

// StartFromLast gives each class with no subjects this session the ones it
// took in the last, with their teachers and its class teacher where they
// are still members; a class teacher named already stays. Each teacher is
// told once.
func (s *Schools) StartFromLast(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) (LastSession, error) {
	if err := need(ctx, tx, tenant); err != nil {
		return LastSession{}, err
	}
	x, err := s.LastSessionOf(ctx, tx, tenant)
	if err != nil {
		return LastSession{}, err
	}
	if x == nil {
		return LastSession{}, refused("every class has its subjects for this session already, or had none in the last one")
	}
	var changes []classChange
	for _, class := range x.ids {
		before, err := s.ClassSubjectsOf(ctx, tx, tenant, class, &x.to)
		if err != nil {
			return *x, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_class_subjects (tenant_id, class_id, session_id, subject_id, teacher_user_id, position, created_by)
			SELECT cs.tenant_id, cs.class_id, $4, cs.subject_id, (SELECT m.user_id FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = cs.teacher_user_id LIMIT 1), cs.position, $5
			FROM school_class_subjects cs JOIN school_subjects x ON x.id = cs.subject_id AND x.deleted_at IS NULL
			WHERE cs.tenant_id = $1 AND cs.class_id = $2 AND cs.session_id = $3 ON CONFLICT DO NOTHING`, tenant, class, x.from, x.to, by); err != nil {
			return *x, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO school_class_teachers (tenant_id, class_id, session_id, user_id, created_by)
			SELECT ct.tenant_id, ct.class_id, $4, ct.user_id, $5 FROM school_class_teachers ct
			WHERE ct.tenant_id = $1 AND ct.class_id = $2 AND ct.session_id = $3 AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = ct.user_id)
			ON CONFLICT DO NOTHING`, tenant, class, x.from, x.to, by); err != nil {
			return *x, err
		}
		after, err := s.ClassSubjectsOf(ctx, tx, tenant, class, &x.to)
		if err != nil {
			return *x, err
		}
		changes = append(changes, classChange{before, after})
	}
	return *x, tellNamed(ctx, tx, tenant, changes, by)
}

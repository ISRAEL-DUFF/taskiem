package schools_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/xenibase"
	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/sender"
)

var ctx = context.Background()

type world struct {
	t   *testing.T
	env *rt.Env
	s   *schools.Schools
}

func newWorld(t *testing.T) *world {
	env := rt.New(t)
	inv := &invoicing.Invoices{Pool: env.DB.App, Vault: env.Vault, PageBase: "https://forms.test",
		Messages: &sender.Queue{Vault: env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	w := &world{t: t, env: env, s: &schools.Schools{Pool: env.DB.App, Vault: env.Vault, Invoices: inv}}
	w.in(func(tx pgx.Tx) error {
		_, err := schools.SetEnabled(ctx, tx, env.Tenant, true, "user:ada")
		return err
	})
	return w
}

func (w *world) in(fn func(pgx.Tx) error) {
	w.t.Helper()
	if err := w.try(fn); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) try(fn func(pgx.Tx) error) error {
	return db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, fn)
}

func (w *world) class(name, arm string, order int) schools.Class {
	w.t.Helper()
	var c schools.Class
	w.in(func(tx pgx.Tx) error {
		var err error
		c, err = w.s.AddClass(ctx, tx, w.env.Tenant, schools.ClassIn{Name: name, Arm: arm, Order: order}, "user:ada")
		return err
	})
	return c
}

func (w *world) count(q string, args ...any) int {
	w.t.Helper()
	var n int
	w.in(func(tx pgx.Tx) error { return tx.QueryRow(ctx, q, args...).Scan(&n) })
	return n
}

// Off, the area refuses everything; classes are unique by name and arm;
// a class with history is kept.
func TestClassesAndTheSwitch(t *testing.T) {
	w := newWorld(t)
	jss1a := w.class("JSS 1", "A", 7)
	if jss1a.Label != "JSS 1 A" {
		t.Fatalf("label %q", jss1a.Label)
	}
	err := w.try(func(tx pgx.Tx) error {
		_, err := w.s.AddClass(ctx, tx, w.env.Tenant, schools.ClassIn{Name: "jss 1", Arm: "a", Order: 7}, "user:ada")
		return err
	})
	if !errors.Is(err, schools.ErrState) {
		t.Fatalf("a second JSS 1 A: %v", err)
	}
	w.in(func(tx pgx.Tx) error {
		_, err := schools.SetEnabled(ctx, tx, w.env.Tenant, false, "user:ada")
		return err
	})
	if err := w.try(func(tx pgx.Tx) error { _, err := w.s.Classes(ctx, tx, w.env.Tenant); return err }); !errors.Is(err, schools.ErrOff) {
		t.Fatalf("off: %v", err)
	}
	w.in(func(tx pgx.Tx) error {
		_, err := schools.SetEnabled(ctx, tx, w.env.Tenant, true, "user:ada")
		return err
	})
	// Nothing was deleted while it was off.
	var list []schools.Class
	w.in(func(tx pgx.Tx) error { var err error; list, err = w.s.Classes(ctx, tx, w.env.Tenant); return err })
	if len(list) != 1 {
		t.Fatalf("classes %v", list)
	}
	typo := w.class("JSS 9", "", 9)
	w.in(func(tx pgx.Tx) error { _, err := w.s.RemoveClass(ctx, tx, w.env.Tenant, typo.ID); return err })
	w.in(func(tx pgx.Tx) error {
		_, err := w.s.AddStudent(ctx, tx, w.env.Tenant, schools.StudentIn{Name: "Ebube Eze", AdmissionNumber: "GCA/001", ClassID: jss1a.ID}, "user:ada")
		return err
	})
	if err := w.try(func(tx pgx.Tx) error { _, err := w.s.RemoveClass(ctx, tx, w.env.Tenant, jss1a.ID); return err }); !errors.Is(err, schools.ErrState) {
		t.Fatalf("removing a class with students: %v", err)
	}
}

// Starting a term enrols each active student once; the term before
// becomes past and read-only, with its enrollments.
func TestTermsAndEnrollments(t *testing.T) {
	w := newWorld(t)
	tn := w.env.Tenant
	jss1 := w.class("JSS 1", "", 7)
	jss2 := w.class("JSS 2", "", 8)
	var sess schools.Session
	var first, second schools.Term
	w.in(func(tx pgx.Tx) error {
		var err error
		if sess, err = w.s.AddSession(ctx, tx, tn, "2026/2027", "user:ada"); err != nil {
			return err
		}
		if first, err = w.s.AddTerm(ctx, tx, tn, sess.ID, schools.TermIn{Name: "First term", StartsOn: "2026-09-14", EndsOn: "2026-12-11", FeesDueOn: "2026-09-07"}, "user:ada"); err != nil {
			return err
		}
		second, err = w.s.AddTerm(ctx, tx, tn, sess.ID, schools.TermIn{Name: "Second term", StartsOn: "2027-01-11", EndsOn: "2027-04-02", FeesDueOn: "2027-01-04"}, "user:ada")
		return err
	})
	for _, bad := range []string{"2026/2028", "2026-2027"} {
		if err := w.try(func(tx pgx.Tx) error { _, err := w.s.AddSession(ctx, tx, tn, bad, "user:ada"); return err }); !errors.Is(err, schools.ErrInvalid) {
			t.Errorf("session %q: %v", bad, err)
		}
	}
	var a, b schools.StudentDetail
	w.in(func(tx pgx.Tx) error {
		var err error
		if a, err = w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Ebube Eze", AdmissionNumber: "GCA/001", ClassID: jss1.ID}, "user:ada"); err != nil {
			return err
		}
		if b, err = w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Chidi Eze", AdmissionNumber: "GCA/002", ClassID: jss2.ID}, "user:ada"); err != nil {
			return err
		}
		_, err = w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Gone", AdmissionNumber: "GCA/003", ClassID: jss2.ID}, "user:ada")
		return err
	})
	if err := w.try(func(tx pgx.Tx) error {
		_, err := w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Again", AdmissionNumber: "gca/001", ClassID: jss1.ID}, "user:ada")
		return err
	}); !errors.Is(err, schools.ErrState) {
		t.Fatalf("an admission number twice: %v", err)
	}
	w.in(func(tx pgx.Tx) error {
		st := schools.Withdrawn
		_, _, err := w.s.ChangeStudent(ctx, tx, tn, mustStudent(t, w, "GCA/003").ID, schools.StudentChange{Status: &st}, "user:ada")
		return err
	})
	var started schools.Started
	w.in(func(tx pgx.Tx) error {
		var err error
		started, err = w.s.StartTerm(ctx, tx, tn, first.ID, "user:ada")
		return err
	})
	if started.Enrolled != 2 || started.Term.State != schools.TermCurrent {
		t.Fatalf("started %+v", started)
	}
	// Again: nobody is enrolled twice.
	w.in(func(tx pgx.Tx) error {
		var err error
		started, err = w.s.StartTerm(ctx, tx, tn, first.ID, "user:ada")
		return err
	})
	if started.Enrolled != 0 || w.count(`SELECT count(*) FROM school_enrollments WHERE term_id = $1`, first.ID) != 2 {
		t.Fatalf("started again %+v", started)
	}
	// A student added while the term runs is enrolled at once; a class
	// change moves their enrollment.
	var c schools.StudentDetail
	w.in(func(tx pgx.Tx) error {
		var err error
		c, err = w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Ada Obi", AdmissionNumber: "GCA/004", ClassID: jss1.ID}, "user:ada")
		return err
	})
	if len(c.Enrollments) != 1 || c.Enrollments[0].Class != "JSS 1" {
		t.Fatalf("enrolled %+v", c.Enrollments)
	}
	var changed schools.Changed
	w.in(func(tx pgx.Tx) error {
		var err error
		c, changed, err = w.s.ChangeStudent(ctx, tx, tn, c.ID, schools.StudentChange{ClassID: &jss2.ID}, "user:ada")
		return err
	})
	if c.Enrollments[0].Class != "JSS 2" || changed["enrollment"] == nil {
		t.Fatalf("moved %+v %v", c.Enrollments, changed)
	}
	// The second term: the first becomes past and read-only.
	w.in(func(tx pgx.Tx) error {
		var err error
		started, err = w.s.StartTerm(ctx, tx, tn, second.ID, "user:ada")
		return err
	})
	if started.Previous == nil || started.Previous.ID != first.ID || started.Enrolled != 3 {
		t.Fatalf("second %+v", started)
	}
	err := w.try(func(tx pgx.Tx) error {
		_, _, err := w.s.ChangeTerm(ctx, tx, tn, first.ID, schools.TermIn{Name: "First", StartsOn: "2026-09-14", EndsOn: "2026-12-11", FeesDueOn: "2026-09-07"})
		return err
	})
	if !errors.Is(err, schools.ErrState) {
		t.Fatalf("changing a past term: %v", err)
	}
	if err := w.try(func(tx pgx.Tx) error { _, err := w.s.StartTerm(ctx, tx, tn, first.ID, "user:ada"); return err }); !errors.Is(err, schools.ErrState) {
		t.Fatalf("starting a past term: %v", err)
	}
	// The database refuses it too, whoever writes.
	for _, q := range []string{`UPDATE school_terms SET name = 'x' WHERE id = $1`, `UPDATE school_enrollments SET class_id = class_id WHERE term_id = $1`, `DELETE FROM school_enrollments WHERE term_id = $1`} {
		err := w.try(func(tx pgx.Tx) error { _, err := tx.Exec(ctx, q, first.ID); return err })
		if err == nil || !strings.Contains(err.Error(), "read-only") {
			t.Errorf("%s: %v", q, err)
		}
	}
	// A class change now leaves the first term's enrollment as it was.
	w.in(func(tx pgx.Tx) error {
		_, _, err := w.s.ChangeStudent(ctx, tx, tn, a.ID, schools.StudentChange{ClassID: &jss2.ID}, "user:ada")
		return err
	})
	if n := w.count(`SELECT count(*) FROM school_enrollments WHERE term_id = $1 AND student_id = $2 AND class_id = $3`, first.ID, a.ID, jss1.ID); n != 1 {
		t.Errorf("first term's enrollment changed")
	}
	_ = b
}

func mustStudent(t *testing.T, w *world, number string) schools.StudentDetail {
	t.Helper()
	var d schools.StudentDetail
	w.in(func(tx pgx.Tx) error { var err error; d, err = w.s.Student(ctx, tx, w.env.Tenant, number); return err })
	return d
}

// A guardian belongs to one family; their details are sealed.
func TestFamilies(t *testing.T) {
	w := newWorld(t)
	tn := w.env.Tenant
	jss1 := w.class("JSS 1", "", 7)
	var f schools.Family
	w.in(func(tx pgx.Tx) error {
		var err error
		f, err = w.s.AddFamily(ctx, tx, tn, []schools.GuardianIn{{Name: "Ngozi Eze", Phone: "0803 123 4567", Email: "ngozi@example.com", Relationship: "Mother"}}, "user:ada")
		return err
	})
	if len(f.Guardians) != 1 || f.Guardians[0].Phone != "+2348031234567" || f.Guardians[0].Name != "Ngozi Eze" {
		t.Fatalf("family %+v", f)
	}
	err := w.try(func(tx pgx.Tx) error {
		_, err := w.s.AddFamily(ctx, tx, tn, []schools.GuardianIn{{Name: "Ngozi", Phone: "+2348031234567"}}, "user:ada")
		return err
	})
	if !errors.Is(err, schools.ErrState) {
		t.Fatalf("a guardian in two families: %v", err)
	}
	w.in(func(tx pgx.Tx) error {
		_, err := w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Ebube Eze", AdmissionNumber: "GCA/001", ClassID: jss1.ID, FamilyID: &f.ID, DateOfBirth: "2014-02-03"}, "user:ada")
		return err
	})
	if n := w.count(`SELECT count(*) FROM school_guardians WHERE details::text LIKE '%Ngozi%' OR details::text LIKE '%8031234567%'`); n != 0 {
		t.Error("a guardian's details in the clear")
	}
	if n := w.count(`SELECT count(*) FROM school_students WHERE details::text LIKE '%Ebube%' OR details::text LIKE '%2014-02-03%'`); n != 0 {
		t.Error("a student's details in the clear")
	}
	d := mustStudent(t, w, "gca/001")
	if d.Name != "Ebube Eze" || d.DateOfBirth != "2014-02-03" || d.Family == nil || len(d.Family.Students) != 1 {
		t.Fatalf("student %+v", d)
	}
}

// An import with any bad line saves nothing and lists each line; a good
// one is shown first, then saved; uploading it again adds nobody.
func TestImport(t *testing.T) {
	w := newWorld(t)
	tn := w.env.Tenant
	w.class("JSS 1", "A", 7)
	w.class("JSS 2", "A", 8)
	bad := "Name,Admission number,Class,Guardian name,Phone,Email\n" +
		"Ebube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567,ngozi@example.com\n" +
		"Chidi Eze,GCA/002,JSS 3,Ngozi Eze,08031234567,\n" +
		",GCA/003,JSS 2 A,Musa Bello,0803,\n"
	err := w.try(func(tx pgx.Tx) error { _, err := w.s.Import(ctx, tx, tn, bad, "", "user:ada"); return err })
	var ie *schools.ImportError
	if !errors.As(err, &ie) || len(ie.Problems) != 2 || ie.Problems[0].Row != 3 || ie.Problems[1].Row != 4 || !strings.Contains(ie.Problems[0].Why, "JSS 3") {
		t.Fatalf("bad file: every kind of mistake at once: %v %+v", err, ie)
	}
	// The format is fine, the record is not: still each line and why.
	bad = strings.Replace(bad, ",GCA/003,JSS 2 A,Musa Bello,0803,", "Musa Bello,GCA/003,JSS 2 A,Musa Bello,08051112222,", 1)
	err = w.try(func(tx pgx.Tx) error { _, err := w.s.Import(ctx, tx, tn, bad, "", "user:ada"); return err })
	if !errors.As(err, &ie) || len(ie.Problems) != 1 || ie.Problems[0].Row != 3 || !strings.Contains(ie.Problems[0].Why, "JSS 3") {
		t.Fatalf("unknown class: %v %+v", err, ie)
	}
	if n := w.count(`SELECT count(*) FROM school_students`); n != 0 {
		t.Fatalf("%d students saved from a bad file", n)
	}
	good := "Name,Admission number,Class,Guardian name,Phone,Email,Relationship\n" +
		"Ebube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567,ngozi@example.com,Mother\n" +
		"Chidi Eze,GCA/002,jss2a,Ngozi Eze,+234 803 123 4567,,\n" +
		"Chidi Eze,GCA/002,JSS 2 A,Obi Eze,08098765432,,Father\n" +
		"Musa Bello,GCA/003,JSS 2 A,Aisha Bello,08051112222,,\n"
	var plan schools.ImportPlan
	w.in(func(tx pgx.Tx) error {
		var err error
		plan, err = w.s.Import(ctx, tx, tn, good, "", "user:ada")
		return err
	})
	if plan.Saved || plan.Added != 3 || len(plan.Families) != 2 || len(plan.Families[0].Guardians) != 2 || len(plan.Families[0].Students) != 2 {
		t.Fatalf("plan %+v", plan)
	}
	if n := w.count(`SELECT count(*) FROM school_students`); n != 0 {
		t.Fatal("the plan saved something")
	}
	if err := w.try(func(tx pgx.Tx) error {
		_, err := w.s.Import(ctx, tx, tn, good+"\n", plan.Hash+"x", "user:ada")
		return err
	}); !errors.Is(err, schools.ErrState) {
		t.Fatalf("another file's hash: %v", err)
	}
	w.in(func(tx pgx.Tx) error {
		var err error
		plan, err = w.s.Import(ctx, tx, tn, good, plan.Hash, "user:ada")
		return err
	})
	if !plan.Saved || w.count(`SELECT count(*) FROM school_students`) != 3 || w.count(`SELECT count(*) FROM school_families`) != 2 || w.count(`SELECT count(*) FROM school_guardians`) != 3 {
		t.Fatalf("saved %+v", plan)
	}
	// Again, with a class changed: updates, no one twice.
	again := strings.Replace(good, "Musa Bello,GCA/003,JSS 2 A", "Musa Bello,gca/003,JSS 1 A", 1)
	w.in(func(tx pgx.Tx) error {
		var err error
		plan, err = w.s.Import(ctx, tx, tn, again, "", "user:ada")
		return err
	})
	if plan.Added != 0 || plan.Updated != 3 || !plan.Families[1].Existing {
		t.Fatalf("re-upload plan %+v", plan)
	}
	w.in(func(tx pgx.Tx) error { _, err := w.s.Import(ctx, tx, tn, again, plan.Hash, "user:ada"); return err })
	if w.count(`SELECT count(*) FROM school_students`) != 3 || w.count(`SELECT count(*) FROM school_families`) != 2 || mustStudent(t, w, "GCA/003").Class != "JSS 1 A" {
		t.Fatal("re-upload duplicated or did not update")
	}
}

// A file never moves a child already in a family to another, never wipes
// what is saved with a blank or missing column, keeps a family to 6
// guardians, reads 3/4/2018 as the 3rd of April, and says how to save a
// file that is not a CSV.
func TestImportKeepsWhatIsSaved(t *testing.T) {
	w := newWorld(t)
	tn := w.env.Tenant
	w.class("JSS 1", "A", 7)
	take := func(csv string) (schools.ImportPlan, error) {
		var plan schools.ImportPlan
		err := w.try(func(tx pgx.Tx) error {
			var err error
			if plan, err = w.s.Import(ctx, tx, tn, csv, "", "user:ada"); err != nil {
				return err
			}
			plan, err = w.s.Import(ctx, tx, tn, csv, plan.Hash, "user:ada")
			return err
		})
		return plan, err
	}
	why := func(csv string) string {
		_, err := take(csv)
		var ie *schools.ImportError
		if !errors.As(err, &ie) {
			t.Fatalf("taken: %v", err)
		}
		out := ie.Message
		for _, p := range ie.Problems {
			out += "\n" + p.Why
		}
		return out
	}
	const head = "Name,Admission number,Class,Guardian name,Phone,Email,Relationship,Date of birth\n"
	if _, err := take(head + "Ebube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567,ngozi@example.com,Mother,3/4/2018\n" +
		"Musa Bello,GCA/003,JSS 1 A,Aisha Bello,08051112222,,,\n"); err != nil {
		t.Fatal(err)
	}
	if d := mustStudent(t, w, "GCA/001"); d.DateOfBirth != "2018-04-03" {
		t.Errorf("3/4/2018 read as %s", d.DateOfBirth)
	}
	// Musa's line with Ngozi's phone: he would leave his family for hers.
	got := why(head + "Musa Bello,GCA/003,JSS 1 A,Ngozi Eze,08031234567,,,\n")
	for _, want := range []string{"GCA/003 is in the family with the phone •••2222 (GCA/003)", "would move them to the family with the phone •••4567 (GCA/001)", "never moves a child"} {
		if !strings.Contains(got, want) {
			t.Errorf("a move said as %q, without %q", got, want)
		}
	}
	if d := mustStudent(t, w, "GCA/003"); d.Family == nil || d.Family.Guardians[0].Name != "Aisha Bello" {
		t.Fatalf("moved %+v", d.Family)
	}
	// Without the email, relationship and date of birth: they stay.
	if _, err := take("Name,Admission number,Class,Guardian name,Phone\nEbube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567\n"); err != nil {
		t.Fatal(err)
	}
	d := mustStudent(t, w, "GCA/001")
	if g := d.Family.Guardians[0]; g.Email != "ngozi@example.com" || g.Relationship != "Mother" || d.DateOfBirth != "2018-04-03" {
		t.Errorf("a missing column wiped %+v %s", g, d.DateOfBirth)
	}
	// Six more guardians would make seven.
	many := head
	for i := range 6 {
		many += fmt.Sprintf("Ebube Eze,GCA/001,JSS 1 A,Aunt %d,0803555000%d,,,\n", i, i)
	}
	if got := why(many + "Ebube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567,,,\n"); !strings.Contains(got, "would have 7 guardians") {
		t.Errorf("seven guardians: %q", got)
	}
	for file, want := range map[string]string{"PK\x03\x04\x14\x00": "not a CSV file", "Name;Admission number;Class;Guardian name;Phone\nA;B;C;D;E\n": "semicolons"} {
		if got := why(file); !strings.Contains(got, want) || !strings.Contains(got, "Save As") {
			t.Errorf("%q says %q", file, got)
		}
	}
}

// A guardian's details change one at a time, a new phone keeping their
// place in the family; a phone changed or a guardian removed ends the
// page links sent before, as the school's own button does; a family no
// child is in can be removed.
func TestGuardiansAndTheirLinks(t *testing.T) {
	w := newWorld(t)
	tn := w.env.Tenant
	jss1 := w.class("JSS 1", "", 7)
	var f schools.Family
	var kid schools.StudentDetail
	w.in(func(tx pgx.Tx) error {
		var err error
		if f, err = w.s.AddFamily(ctx, tx, tn, []schools.GuardianIn{{Name: "Ngozi Eze", Phone: "08031234567", Email: "ngozi@example.com", Relationship: "Mother"}, {Name: "Obi Eze", Phone: "08098765432"}}, "user:ada"); err != nil {
			return err
		}
		kid, err = w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Ebube Eze", AdmissionNumber: "GCA/001", ClassID: jss1.ID, FamilyID: &f.ID}, "user:ada")
		return err
	})
	working := func() int { return w.count(`SELECT count(*) FROM school_family_links WHERE expires_at > now()`) }
	mint := func() {
		w.in(func(tx pgx.Tx) error { _, err := w.s.FamilyLink(ctx, tx, tn, f.ID); return err })
		if working() != 1 {
			t.Fatalf("%d links work", working())
		}
	}
	change := func(g uuid.UUID, c schools.GuardianChange) error {
		return w.try(func(tx pgx.Tx) error {
			now, err := w.s.ChangeGuardian(ctx, tx, tn, f.ID, g, c, "user:ada")
			if err == nil {
				f = now
			}
			return err
		})
	}
	str := func(s string) *string { return &s }
	mint()
	if err := change(f.Guardians[0].ID, schools.GuardianChange{Relationship: str("Aunt")}); err != nil {
		t.Fatal(err)
	}
	if g := f.Guardians[0]; g.Relationship != "Aunt" || g.Name != "Ngozi Eze" || g.Email != "ngozi@example.com" || working() != 1 {
		t.Fatalf("a relationship changed %+v, %d links", g, working())
	}
	if err := change(f.Guardians[0].ID, schools.GuardianChange{Phone: str("08098765432")}); !errors.Is(err, schools.ErrState) {
		t.Fatalf("two guardians with one phone: %v", err)
	}
	if err := change(f.Guardians[0].ID, schools.GuardianChange{Phone: str("08030000001")}); err != nil {
		t.Fatal(err)
	}
	if g := f.Guardians[0]; g.Name != "Ngozi Eze" || g.Phone != "+2348030000001" || len(f.Guardians) != 2 || working() != 0 {
		t.Fatalf("a phone changed: %+v, %d links work", f.Guardians, working())
	}
	mint()
	w.in(func(tx pgx.Tx) error {
		var err error
		f, err = w.s.RemoveGuardian(ctx, tx, tn, f.ID, f.Guardians[1].ID)
		return err
	})
	if len(f.Guardians) != 1 || working() != 0 {
		t.Fatalf("removed: %+v, %d links work", f.Guardians, working())
	}
	mint()
	var n int
	w.in(func(tx pgx.Tx) error { var err error; n, err = w.s.StopFamilyLinks(ctx, tx, tn, f.ID); return err })
	if n != 1 || working() != 0 {
		t.Fatalf("stopped %d, %d work", n, working())
	}
	remove := func(id uuid.UUID) error {
		return w.try(func(tx pgx.Tx) error { return w.s.RemoveFamily(ctx, tx, tn, id) })
	}
	if err := remove(f.ID); !errors.Is(err, schools.ErrState) {
		t.Fatalf("a family with a child removed: %v", err)
	}
	was := f.ID
	w.in(func(tx pgx.Tx) error {
		other, err := w.s.AddFamily(ctx, tx, tn, []schools.GuardianIn{{Name: "Aunt", Phone: "08030000009"}}, "user:ada")
		if err != nil {
			return err
		}
		_, _, err = w.s.ChangeStudent(ctx, tx, tn, kid.ID, schools.StudentChange{FamilyID: &other.ID}, "user:ada")
		return err
	})
	// A student with no family gets one from a guardian's phone, once.
	w.in(func(tx pgx.Tx) error {
		lone, err := w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Lone", AdmissionNumber: "GCA/009", ClassID: jss1.ID}, "user:ada")
		if err != nil {
			return err
		}
		more := schools.StudentChange{Guardians: []schools.GuardianIn{{Name: "Uncle", Phone: "08030000010"}}}
		if lone, _, err = w.s.ChangeStudent(ctx, tx, tn, lone.ID, more, "user:ada"); err != nil {
			return err
		}
		if lone.Family == nil || lone.Family.Guardians[0].Phone != "+2348030000010" {
			t.Errorf("a family by hand: %+v", lone.Family)
		}
		if _, _, err := w.s.ChangeStudent(ctx, tx, tn, lone.ID, more, "user:ada"); !errors.Is(err, schools.ErrState) {
			t.Errorf("a second family: %v", err)
		}
		return nil
	})
	if err := remove(was); err != nil || w.count(`SELECT count(*) FROM school_families`) != 2 || w.count(`SELECT count(*) FROM school_guardians`) != 2 {
		t.Fatalf("an empty family: %v", err)
	}
}

// A session is promoted once: up a class, exceptions as chosen, the last
// class graduating.
func TestPromotion(t *testing.T) {
	w := newWorld(t)
	tn := w.env.Tenant
	j1a, j1b := w.class("JSS 1", "A", 7), w.class("JSS 1", "B", 7)
	j2a := w.class("JSS 2", "A", 8)
	ss3 := w.class("SS 3", "", 12)
	var sess schools.Session
	ids := map[string]uuid.UUID{}
	w.in(func(tx pgx.Tx) error {
		var err error
		if sess, err = w.s.AddSession(ctx, tx, tn, "2026/2027", "user:ada"); err != nil {
			return err
		}
		for n, c := range map[string]uuid.UUID{"A1": j1a.ID, "B1": j1b.ID, "R1": j1a.ID, "L1": j1b.ID, "S3": ss3.ID} {
			d, err := w.s.AddStudent(ctx, tx, tn, schools.StudentIn{Name: "Student " + n, AdmissionNumber: n, ClassID: c}, "user:ada")
			if err != nil {
				return err
			}
			ids[n] = d.ID
		}
		return nil
	})
	ex := map[uuid.UUID]string{ids["R1"]: schools.Repeat, ids["L1"]: schools.Leave}
	var p schools.Promotion
	// Not before the session's last term has started.
	var first, last schools.Term
	yes := true
	w.in(func(tx pgx.Tx) error {
		var err error
		if first, err = w.s.AddTerm(ctx, tx, tn, sess.ID, schools.TermIn{Name: "First term", StartsOn: "2026-09-14", EndsOn: "2026-12-11", FeesDueOn: "2026-09-07"}, "user:ada"); err != nil {
			return err
		}
		if last, err = w.s.AddTerm(ctx, tx, tn, sess.ID, schools.TermIn{Name: "Second term", StartsOn: "2027-01-11", EndsOn: "2027-04-02", FeesDueOn: "2027-01-04", EndsSession: &yes}, "user:ada"); err != nil {
			return err
		}
		_, err = w.s.StartTerm(ctx, tx, tn, first.ID, "user:ada")
		return err
	})
	w.in(func(tx pgx.Tx) error { var err error; p, err = w.s.Promotion(ctx, tx, tn, sess.ID, ex); return err })
	if !strings.Contains(p.NotYet, "last term of 2026/2027 has not started") {
		t.Fatalf("in the first term: %q", p.NotYet)
	}
	if err := w.try(func(tx pgx.Tx) error { _, err := w.s.Promote(ctx, tx, tn, sess.ID, ex, "user:ada"); return err }); !errors.Is(err, schools.ErrState) {
		t.Fatalf("promoted in the first term: %v", err)
	}
	w.in(func(tx pgx.Tx) error { _, err := w.s.StartTerm(ctx, tx, tn, last.ID, "user:ada"); return err })
	w.in(func(tx pgx.Tx) error { var err error; p, err = w.s.Promotion(ctx, tx, tn, sess.ID, ex); return err })
	if p.NotYet != "" {
		t.Fatalf("in the last term: %q", p.NotYet)
	}
	if p.Counts[schools.Promote] != 2 || p.Counts[schools.Graduate] != 1 || p.Counts[schools.Repeat] != 1 || p.Counts[schools.Leave] != 1 {
		t.Fatalf("plan %+v", p.Counts)
	}
	w.in(func(tx pgx.Tx) error {
		var err error
		p, err = w.s.Promote(ctx, tx, tn, sess.ID, ex, "user:ada")
		return err
	})
	for n, want := range map[string]string{"A1": "JSS 2 A", "B1": "JSS 2 A", "R1": "JSS 1 A", "L1": "JSS 1 B", "S3": "SS 3"} {
		if got := mustStudent(t, w, n).Class; got != want {
			t.Errorf("%s in %s, want %s", n, got, want)
		}
	}
	if mustStudent(t, w, "S3").Status != schools.Graduated || mustStudent(t, w, "L1").Status != schools.Withdrawn {
		t.Error("statuses")
	}
	if err := w.try(func(tx pgx.Tx) error { _, err := w.s.Promote(ctx, tx, tn, sess.ID, nil, "user:ada"); return err }); !errors.Is(err, schools.ErrState) {
		t.Fatalf("promoted twice: %v", err)
	}
	// Who moved can be read back, from and to which class.
	w.in(func(tx pgx.Tx) error { var err error; p, err = w.s.Promotion(ctx, tx, tn, sess.ID, nil); return err })
	if !p.Done || len(p.Students) != 5 || p.Students[0].AdmissionNumber != "A1" || p.Students[0].Name != "Student A1" || p.Students[0].Class != "JSS 1 A" || p.Students[0].Next != "JSS 2 A" {
		t.Fatalf("who moved: %+v", p.Students)
	}
	if n := w.count(`SELECT count(*) FROM school_promotions WHERE summary::text LIKE '%Student A1%'`); n != 0 {
		t.Error("a name in the promotion's record in the clear")
	}
	// The next session, the same day: not promoted without its own terms.
	var next schools.Session
	w.in(func(tx pgx.Tx) error {
		var err error
		next, err = w.s.AddSession(ctx, tx, tn, "2027/2028", "user:ada")
		return err
	})
	if err := w.try(func(tx pgx.Tx) error { _, err := w.s.Promote(ctx, tx, tn, next.ID, nil, "user:ada"); return err }); !errors.Is(err, schools.ErrState) {
		t.Fatalf("two promotions in a row: %v", err)
	}
	_ = j2a
}

// The kept copies follow the record: a student added, then changed, is
// one row with the latest; a class removed goes.
func TestMirror(t *testing.T) {
	w := newWorld(t)
	e := w.env
	x := xenibasetest.New(t)
	now := time.Now()
	x.Now = func() time.Time { return now }
	x.AddToken(xenibasetest.Token{Secret: "xb_platform", ID: "tok", Name: "platform", Scopes: []string{"read", "write", "admin"}, ExpiresAt: now.Add(10 * 365 * 24 * time.Hour)})
	if err := e.Registry.Register(xenibase.New(xenibase.Options{BaseURL: x.URL})); err != nil {
		t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO environments (tenant_id, name) VALUES ($1, 'prod')`, e.Tenant)
		return err
	})
	tables := &datatables.Service{Pool: e.DB.App, Vault: e.Vault, Egress: e.Egress,
		Platform: datatables.Platform{URL: x.URL, Token: "xb_platform", Org: x.OrgID, Region: "lagos"}, PollInterval: time.Millisecond}
	rows := &moneylog.XenibaseRows{Registry: e.Registry, Vault: e.Vault, Guard: e.Egress}
	m := &schools.Mirror{Schools: w.s, Tables: tables, Rows: rows, Logger: slog.New(slog.DiscardHandler)}
	j1 := w.class("JSS 1", "", 7)
	typo := w.class("JSS 9", "", 9)
	var st schools.StudentDetail
	w.in(func(tx pgx.Tx) error {
		var err error
		st, err = w.s.AddStudent(ctx, tx, e.Tenant, schools.StudentIn{Name: "Ebube Eze", AdmissionNumber: "GCA/001", ClassID: j1.ID}, "user:ada")
		return err
	})
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error {
		gone := schools.Withdrawn
		if _, _, err := w.s.ChangeStudent(ctx, tx, e.Tenant, st.ID, schools.StudentChange{Status: &gone}, "user:ada"); err != nil {
			return err
		}
		_, err := w.s.RemoveClass(ctx, tx, e.Tenant, typo.ID)
		return err
	})
	for range 2 {
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	got, err := rows.Call(ctx, e.Tenant, "read_rows", map[string]any{"table": schools.StudentsTable, "limit": 10}, "")
	if err != nil {
		t.Fatal(err)
	}
	list, _ := got["rows"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["status"] != "withdrawn" || list[0].(map[string]any)["name"] != "Ebube Eze" {
		t.Fatalf("students %v", list)
	}
	got, err = rows.Call(ctx, e.Tenant, "read_rows", map[string]any{"table": schools.ClassesTable, "limit": 10}, "")
	if err != nil {
		t.Fatal(err)
	}
	if list, _ := got["rows"].([]any); len(list) != 1 || list[0].(map[string]any)["label"] != "JSS 1" {
		t.Fatalf("classes %v", list)
	}
	if kept, err := datatables.IsKept(ctx, e.DB.App, e.Tenant, schools.StudentsTable); err != nil || kept != schools.KeptBy {
		t.Fatalf("kept %q %v", kept, err)
	}
	if n := w.count(`SELECT count(*) FROM school_students WHERE mirrored_at IS DISTINCT FROM updated_at`); n != 0 {
		t.Errorf("%d students not copied", n)
	}

	// A term's invoices: school_term_fees follows each as it is sent.
	var fam schools.Family
	var term schools.Term
	w.in(func(tx pgx.Tx) error {
		sess, err := w.s.AddSession(ctx, tx, e.Tenant, "2026/2027", "user:ada")
		if err != nil {
			return err
		}
		if term, err = w.s.AddTerm(ctx, tx, e.Tenant, sess.ID, schools.TermIn{Name: "First term", StartsOn: "2026-09-14", EndsOn: "2099-12-11", FeesDueOn: "2099-09-07"}, "user:ada"); err != nil {
			return err
		}
		if fam, err = w.s.AddFamily(ctx, tx, e.Tenant, []schools.GuardianIn{{Name: "Ngozi Eze", Phone: "08031234567"}}, "user:ada"); err != nil {
			return err
		}
		if _, err := w.s.AddStudent(ctx, tx, e.Tenant, schools.StudentIn{Name: "Chidi Eze", AdmissionNumber: "GCA/002", ClassID: j1.ID, FamilyID: &fam.ID}, "user:ada"); err != nil {
			return err
		}
		if _, err := w.s.StartTerm(ctx, tx, e.Tenant, term.ID, "user:ada"); err != nil {
			return err
		}
		if _, err := w.s.SetFees(ctx, tx, e.Tenant, term.ID, j1.ID, []schools.FeeItemIn{{Name: "Tuition", AmountKobo: 5_000_000}}, "user:ada"); err != nil {
			return err
		}
		_, err = w.s.InvoiceTerm(ctx, tx, e.Tenant, term.ID, "", false, "user:ada")
		return err
	})
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.s.SendTerm(ctx, e.Tenant, term.ID, "user:ada"); err != nil {
		t.Fatal(err)
	}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	got, err = rows.Call(ctx, e.Tenant, "read_rows", map[string]any{"table": schools.TermFeesTable, "limit": 10}, "")
	if err != nil {
		t.Fatal(err)
	}
	if list, _ := got["rows"].([]any); len(list) != 1 || list[0].(map[string]any)["status"] != "sent" || list[0].(map[string]any)["admission_number"] != "GCA/002" ||
		list[0].(map[string]any)["term"] != "First term 2026/2027" {
		t.Fatalf("term fees %v", list)
	}

	// Erasing a student reaches the kept copies of their name: the
	// student's row and their term fees are copied again as erased.
	var subj string
	if err := e.DB.Admin.QueryRow(ctx, `SELECT subject_id FROM school_students WHERE admission_number = 'GCA/002'`).Scan(&subj); err != nil {
		t.Fatal(err)
	}
	if err := e.Vault.Erase(ctx, e.Tenant, subj, "user:ada"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	for _, tbl := range []string{schools.StudentsTable, schools.TermFeesTable} {
		got, err = rows.Call(ctx, e.Tenant, "read_rows", map[string]any{"table": tbl, "limit": 10}, "")
		if err != nil {
			t.Fatal(err)
		}
		list, _ := got["rows"].([]any)
		for _, r := range list {
			row := r.(map[string]any)
			want := "Ebube Eze"
			if row["admission_number"] == "GCA/002" {
				want = schools.Erased
			}
			if row["name"] != want {
				t.Fatalf("%s after erasure: %v", tbl, list)
			}
		}
		if len(list) == 0 {
			t.Fatalf("%s: no rows", tbl)
		}
	}
}

// VF1 vf-bursar-cap: finding a student by a name said reads every
// student, not the first MaxListed: one past row 1,000 is found.
func TestAllStudentsPastTheListLimit(t *testing.T) {
	w := newWorld(t)
	tn := w.env.Tenant
	w.class("JSS 1", "A", 1)
	var csv strings.Builder
	csv.WriteString("Name,Admission number,Class,Guardian name,Phone,Email,Relationship\n")
	for i := 1; i <= schools.MaxListed+1; i++ {
		fmt.Fprintf(&csv, "Student %04d,GCA/%04d,JSS 1 A,Parent %04d,0803%07d,,\n", i, i, i, i)
	}
	w.in(func(tx pgx.Tx) error {
		plan, err := w.s.Import(ctx, tx, tn, csv.String(), "", "user:ada")
		if err != nil {
			return err
		}
		_, err = w.s.Import(ctx, tx, tn, csv.String(), plan.Hash, "user:ada")
		return err
	})
	w.in(func(tx pgx.Tx) error {
		all, err := w.s.AllStudents(ctx, tx, tn)
		if err != nil {
			return err
		}
		if len(all) != schools.MaxListed+1 || all[len(all)-1].Name != "Student 1001" {
			t.Fatalf("got %d students, the last %q", len(all), all[len(all)-1].Name)
		}
		// The list the bursar's words read before: cut at MaxListed.
		cut, total, err := w.s.Students(ctx, tx, tn, schools.Filter{Limit: schools.MaxListed})
		if err != nil {
			return err
		}
		if len(cut) != schools.MaxListed || total != schools.MaxListed+1 {
			t.Fatalf("the listing: %d of %d", len(cut), total)
		}
		return nil
	})
}

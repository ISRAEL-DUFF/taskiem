package api

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/schools"
)

// Results, step R1 (docs/spec/school-results.md 4, 11): the school's
// results set-up, its subjects, and each class's subjects and teachers.
// Setting them up is school.results.manage's; reading them is also the
// head's (school.results.approve) and anyone's who sees the school
// (school.read). Every change is audited. The Schools area being off
// refuses them all (409), as for the rest of the school.

const (
	PermSchoolResultsManage  = access.SchoolResultsManage
	PermSchoolResultsApprove = access.SchoolResultsApprove
)

// resultsRoles are the custom roles offered when a school first saves its
// results set-up: an exam officer brings scores in, a head teacher checks
// and publishes, and a teacher sees nothing of the school but what their
// classes and subjects let them do (later steps).
var resultsRoles = []struct {
	Name, Description string
	Permissions       []string
}{
	{"exam_officer", "Sets up results and brings in score sheets for every class", []string{PermSchoolRead, PermSchoolResultsManage}},
	{"head_teacher", "Checks, approves and publishes results; writes the head's comments", []string{PermSchoolRead, PermSchoolResultsManage, PermSchoolResultsApprove}},
	{"teacher", "Uploads the subjects and classes they teach; sees no fees or money", []string{}},
}

// ensureResultsRoles adds the results roles a tenant has none of yet (by
// name, as EnsureBursarRole does); it answers the names added.
func ensureResultsRoles(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) ([]string, error) {
	var added []string
	for _, r := range resultsRoles {
		var taken bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM roles WHERE name = $1) OR EXISTS (SELECT 1 FROM memberships WHERE role = $1)`, r.Name).Scan(&taken); err != nil {
			return nil, err
		}
		if taken {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO roles (tenant_id, name, description, permissions, created_by) VALUES ($1, $2, $3, $4, $5)`,
			tenant, r.Name, r.Description, r.Permissions, by); err != nil {
			return nil, err
		}
		added = append(added, r.Name)
	}
	return added, nil
}

func (s *Server) schoolResultsRoutes(r chi.Router) {
	see := s.need("school.results.manage|school.results.approve|school.read")
	manage := s.need(PermSchoolResultsManage)
	r.With(see).Get("/schools/results/setup", s.getResultsSetup)
	r.With(manage, s.tenantWide).Put("/schools/results/setup", s.putResultsSetup)
	r.With(see).Get("/schools/results/subjects", s.listSchoolSubjects)
	r.With(manage, s.tenantWide).Post("/schools/results/subjects", s.addSchoolSubject)
	r.With(manage, s.tenantWide).Put("/schools/results/subjects/{id}", s.changeSchoolSubject)
	r.With(manage, s.tenantWide).Delete("/schools/results/subjects/{id}", s.removeSchoolSubject)
	r.With(see).Get("/schools/results/classes/{id}/subjects", s.getClassSubjects)
	r.With(manage, s.tenantWide).Put("/schools/results/classes/{id}/subjects", s.putClassSubjects)
	r.With(manage).Get("/schools/results/staff", s.listResultsStaff)
}

// listResultsStaff lists the members who may be named teachers, for the
// set-up's pickers.
func (s *Server) listResultsStaff(w http.ResponseWriter, r *http.Request) {
	var list []schools.Teacher
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = s.schoolsSvc().Staff(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"staff": list})
}

func (s *Server) getResultsSetup(w http.ResponseWriter, r *http.Request) {
	var x schools.ResultsSetup
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.schoolsSvc().ResultsSetupOf(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"setup": x, "defaults": schools.DefaultResultsSetup()})
}

func (s *Server) putResultsSetup(w http.ResponseWriter, r *http.Request) {
	var in schools.ResultsSetup
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.ResultsSetup
	var roles []string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var first bool
		var err error
		if x, first, err = s.schoolsSvc().SaveResultsSetup(r.Context(), tx, p.TenantID, in, p.Actor()); err != nil {
			return schoolErr(err)
		}
		if first {
			if roles, err = ensureResultsRoles(r.Context(), tx, p.TenantID, p.Actor()); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "school.results.setup", p.TenantID.String(), map[string]any{"assessments": x.Assessments, "pass_mark": x.PassMark,
			"grades": len(x.Scale), "ratings": len(x.Ratings), "ties": x.Ties, "missed_exam": x.MissedExam, "withhold": x.Withhold, "roles_added": roles})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if roles == nil {
		roles = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"setup": x, "roles_added": roles})
}

func (s *Server) listSchoolSubjects(w http.ResponseWriter, r *http.Request) {
	var list []schools.Subject
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = s.schoolsSvc().Subjects(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subjects": list})
}

func (s *Server) addSchoolSubject(w http.ResponseWriter, r *http.Request) {
	var in schools.SubjectIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.Subject
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().AddSubject(r.Context(), tx, p.TenantID, in, p.Actor()); err != nil {
			return schoolErr(err)
		}
		return auditTx(r, tx, "school.subject.add", x.ID.String(), map[string]any{"subject": x.Name})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, x)
}

func (s *Server) changeSchoolSubject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in schools.SubjectIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.Subject
	if err := s.tx(r, func(tx pgx.Tx) error {
		before, after, err := s.schoolsSvc().ChangeSubject(r.Context(), tx, p.TenantID, id, in)
		if err != nil {
			return schoolErr(err)
		}
		x = after
		return auditTx(r, tx, "school.subject.change", id.String(), map[string]any{"from": before.Name, "to": after.Name})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) removeSchoolSubject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		x, err := s.schoolsSvc().RemoveSubject(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return schoolErr(err)
		}
		return auditTx(r, tx, "school.subject.remove", id.String(), map[string]any{"subject": x.Name})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sessionParam is ?session=<id>, or nil for the current session.
func sessionParam(r *http.Request) (*uuid.UUID, error) {
	v := r.URL.Query().Get("session")
	if v == "" {
		return nil, nil
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return nil, errBadRequest
	}
	return &id, nil
}

func (s *Server) getClassSubjects(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	session, err := sessionParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var x schools.ClassSubjects
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.schoolsSvc().ClassSubjectsOf(r.Context(), tx, principalFrom(r.Context()).TenantID, id, session)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) putClassSubjects(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	session, err := sessionParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in schools.ClassSubjectsIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.ClassSubjects
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().SetClassSubjects(r.Context(), tx, p.TenantID, id, session, in, p.Actor()); err != nil {
			return schoolErr(err)
		}
		names := make([]string, 0, len(x.Subjects))
		for _, sub := range x.Subjects {
			names = append(names, sub.Name)
		}
		var ct any
		if x.ClassTeacher != nil {
			ct = x.ClassTeacher.UserID
		}
		return auditTx(r, tx, "school.class.subjects", id.String(), map[string]any{"class": x.Class, "session": x.Session, "subjects": names, "class_teacher": ct})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	r.With(manage, s.tenantWide).Post("/schools/results/setup/this-term", s.useSetupThisTerm)
	r.With(see).Get("/schools/results/subjects", s.listSchoolSubjects)
	r.With(manage, s.tenantWide).Post("/schools/results/subjects/from-last-session", s.startFromLastSession)
	r.With(manage, s.tenantWide).Post("/schools/results/subjects", s.addSchoolSubject)
	r.With(manage, s.tenantWide).Put("/schools/results/subjects/{id}", s.changeSchoolSubject)
	r.With(manage, s.tenantWide).Delete("/schools/results/subjects/{id}", s.removeSchoolSubject)
	r.With(see).Get("/schools/results/classes/{id}/subjects", s.getClassSubjects)
	r.With(manage, s.tenantWide).Put("/schools/results/classes/{id}/subjects", s.putClassSubjects)
	r.With(manage).Get("/schools/results/staff", s.listResultsStaff)
	// Sheets (R2): those who set results up, and a class's own teachers
	// (who hold no permission of their own: the engine checks what they
	// teach).
	r.Get("/schools/results/classes", s.listResultsClasses)
	r.Get("/schools/results/terms/{term}/classes/{class}", s.getClassResult)
	r.Get("/schools/results/terms/{term}/classes/{class}/template", s.getResultsTemplate)
	// Worked-out results (R3): one student's term, for those who see the whole class.
	r.Get("/schools/results/terms/{term}/classes/{class}/students/{student}", s.getStudentTerm)
	r.With(s.tenantWide).Post("/schools/results/terms/{term}/classes/{class}/sheets", s.postResultsSheet)
	// Comments, attendance and ratings (R4): the class teacher and those
	// who set results up.
	r.Get("/schools/results/terms/{term}/classes/{class}/records", s.getClassRecords)
	r.With(s.tenantWide).Put("/schools/results/terms/{term}/classes/{class}/records", s.putClassRecords)
	r.With(s.tenantWide).Put("/schools/results/terms/{term}/students/{student}", s.putStudentRecord)
	// Checking, approving and publishing, and corrections after (R5): the
	// engine checks who may (approve for most; a subject's teacher may
	// change its scores before approving).
	s.schoolApprovalRoutes(r)
	// Report cards (R6).
	s.schoolCardRoutes(r)
	// Scores read aloud (voice V4, schools_readings.go): the engine checks
	// who may (as for a subject's sheet).
	s.schoolReadingRoutes(r)
}

// resultsViewer is who asks, as the results engine checks them.
func resultsViewer(r *http.Request) schools.Viewer {
	p := principalFrom(r.Context())
	return schools.Viewer{UserID: p.UserID, Manage: p.Can(PermSchoolResultsManage), Approve: p.Can(PermSchoolResultsApprove), Read: p.Can(PermSchoolRead)}
}

// resultsErr is schoolErr: a sheet or class not the person's is refused (403).
func resultsErr(err error) error { return schoolErr(err) }

func (s *Server) listResultsClasses(w http.ResponseWriter, r *http.Request) {
	term, err := queryID(r, "term")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var x schools.ResultsTerm
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.schoolsSvc().ResultsClasses(r.Context(), tx, principalFrom(r.Context()).TenantID, term, resultsViewer(r))
		return resultsErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// termClass reads the {term} and {class} of a sheet's path.
func termClass(r *http.Request) (uuid.UUID, uuid.UUID, error) {
	term, err := pathID(r, "term")
	if err != nil {
		return term, term, err
	}
	class, err := pathID(r, "class")
	return term, class, err
}

func (s *Server) getClassResult(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	switch r.URL.Query().Get("format") {
	case "":
	case "csv":
		var t schools.Template
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			t, err = s.schoolsSvc().ClassResultsCSV(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, resultsViewer(r))
			return resultsErr(err)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		sendFile(w, t)
		return
	default:
		s.fail(w, r, fmt.Errorf("%w: format is csv", errBadRequest))
		return
	}
	var x schools.ClassResult
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.schoolsSvc().ClassResultOf(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, resultsViewer(r))
		return resultsErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) getResultsTemplate(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	subject, err := queryID(r, "subject")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	format := r.URL.Query().Get("format")
	switch format {
	case "":
		format = "xlsx"
	case "xlsx", "csv":
	default:
		s.fail(w, r, fmt.Errorf("%w: format is xlsx or csv", errBadRequest))
		return
	}
	var t schools.Template
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		t, err = s.schoolsSvc().Template(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, subject, format, resultsViewer(r))
		return resultsErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	sendFile(w, t)
}

// sendFile answers a made file to download.
func sendFile(w http.ResponseWriter, t schools.Template) {
	w.Header().Set("Content-Type", t.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+t.Name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(t.Body)
}

func (s *Server) getStudentTerm(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	student, err := pathID(r, "student")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var x schools.StudentTerm
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.schoolsSvc().StudentTermOf(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, student, resultsViewer(r))
		return resultsErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) getClassRecords(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var x schools.ClassRecords
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.schoolsSvc().ClassRecordsOf(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, resultsViewer(r))
		return resultsErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// putClassRecords saves the whole-class page: {days_open?, students:
// [{student_id, days_present, comment, ratings}]}, the students changed.
func (s *Server) putClassRecords(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req schools.ClassRecordsEdit
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.SavedRecords
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().SaveClassRecords(r.Context(), tx, p.TenantID, term, class, req, resultsViewer(r), p.Actor()); err != nil {
			return resultsErr(err)
		}
		return auditTx(r, tx, "school.results.records", class.String(), map[string]any{"term": term, "class": x.Class, "students": x.Students, "days_open": req.DaysOpen})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// putStudentRecord saves one student's record: {days_present, days_open?,
// comment, ratings}.
func (s *Server) putStudentRecord(w http.ResponseWriter, r *http.Request) {
	term, err := pathID(r, "term")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	student, err := pathID(r, "student")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req struct {
		DaysPresent *int           `json:"days_present"`
		DaysOpen    *int           `json:"days_open"`
		Comment     string         `json:"comment"`
		Ratings     map[string]int `json:"ratings"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.SavedRecords
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		e := schools.RecordEdit{DaysPresent: req.DaysPresent, Comment: req.Comment, Ratings: req.Ratings}
		if x, err = s.schoolsSvc().SaveStudentRecord(r.Context(), tx, p.TenantID, term, student, e, req.DaysOpen, resultsViewer(r), p.Actor()); err != nil {
			return resultsErr(err)
		}
		if x.Students == 0 {
			return nil
		}
		return auditTx(r, tx, "school.results.record", student.String(), map[string]any{"term": term, "class": x.Class})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// postResultsSheet serves POST .../sheets: {file_name, file (base64),
// subject_id?, confirm?}. Without confirm it answers the plan; with the
// plan's hash it saves it. A sheet with anything it cannot take saves
// nothing and answers 422 sheet_unreadable with each problem.
func (s *Server) postResultsSheet(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req struct {
		FileName  string     `json:"file_name"`
		File      []byte     `json:"file"`
		SubjectID *uuid.UUID `json:"subject_id"`
		Confirm   string     `json:"confirm"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, schools.MaxSheetBytes*4/3+64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "The file is too big: up to 2 MB.", "code": "sheet_unreadable", "problems": []any{}, "total": 0})
			return
		}
		s.fail(w, r, errors.Join(errBadRequest, err))
		return
	}
	p := principalFrom(r.Context())
	var plan schools.SheetPlan
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if plan, err = s.schoolsSvc().Sheet(r.Context(), tx, p.TenantID, term, class, req.SubjectID, req.FileName, req.File, req.Confirm, resultsViewer(r), p.Actor()); err != nil {
			return err
		}
		if !plan.Saved {
			return nil
		}
		return auditTx(r, tx, "school.results.sheet", class.String(), map[string]any{"term": term, "class": plan.Class, "subject": plan.Subject,
			"subjects": plan.Subjects, "students": plan.Students, "changes": plan.Changes, "file": plan.FileName, "hash": plan.Hash})
	})
	var se *schools.SheetError
	if errors.As(err, &se) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": se.Message, "code": "sheet_unreadable", "problems": se.Problems, "total": se.Total})
		return
	}
	if err != nil {
		s.fail(w, r, resultsErr(err))
		return
	}
	writeJSON(w, http.StatusOK, plan)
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
	var held schools.HeldNow
	var term *schools.SetupInUse
	if err := s.tx(r, func(tx pgx.Tx) error {
		tenant := principalFrom(r.Context()).TenantID
		var err error
		if x, err = s.schoolsSvc().ResultsSetupOf(r.Context(), tx, tenant); err != nil {
			return schoolErr(err)
		}
		if held, err = s.schoolsSvc().HeldNowOf(r.Context(), tx, tenant); err != nil {
			return schoolErr(err)
		}
		term, err = s.schoolsSvc().SetupThisTerm(r.Context(), tx, tenant)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"setup": x, "defaults": schools.DefaultResultsSetup(), "held": held, "this_term": term})
}

// useSetupThisTerm takes the set-up as it is now for the current term too,
// while none of its classes is approved.
func (s *Server) useSetupThisTerm(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var term *schools.SetupInUse
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if term, err = s.schoolsSvc().UseSetupThisTerm(r.Context(), tx, p.TenantID); err != nil {
			return schoolErr(err)
		}
		return auditTx(r, tx, "school.results.setup_term", term.TermID.String(), map[string]any{"term": term.Term})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"this_term": term})
}

// startFromLastSession gives the classes with no subjects this session the
// ones, and the teachers, they had in the last.
func (s *Server) startFromLastSession(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var x schools.LastSession
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().StartFromLast(r.Context(), tx, p.TenantID, p.Actor()); err != nil {
			return schoolErr(err)
		}
		return auditTx(r, tx, "school.class.subjects_from_last", p.TenantID.String(), map[string]any{"session": x.Session, "from": x.From, "classes": x.Classes})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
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
	var term *schools.SetupInUse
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
		if term, err = s.schoolsSvc().SetupThisTerm(r.Context(), tx, p.TenantID); err != nil {
			return schoolErr(err)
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
	writeJSON(w, http.StatusOK, map[string]any{"setup": x, "roles_added": roles, "this_term": term})
}

func (s *Server) listSchoolSubjects(w http.ResponseWriter, r *http.Request) {
	var list []schools.Subject
	var last *schools.LastSession
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		tenant := principalFrom(r.Context()).TenantID
		if list, err = s.schoolsSvc().Subjects(r.Context(), tx, tenant); err != nil {
			return schoolErr(err)
		}
		last, err = s.schoolsSvc().LastSessionOf(r.Context(), tx, tenant)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subjects": list, "last_session": last})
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
func sessionParam(r *http.Request) (*uuid.UUID, error) { return queryID(r, "session") }

// queryID is an id in the query (?term=<id>), or nil when left out.
func queryID(r *http.Request, name string) (*uuid.UUID, error) {
	v := r.URL.Query().Get(name)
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

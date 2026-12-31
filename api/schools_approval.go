package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/schools"
)

// Results, step R5 (docs/spec/school-results.md 8): approving a class's
// results (the second-person rule), sending them back with why,
// publishing a class or every approved class, the head's comments, a score
// changed before approving, and corrections after publishing that a second
// person who approves results decides. Every change is audited.

func (s *Server) schoolApprovalRoutes(r chi.Router) {
	approve := s.need(PermSchoolResultsApprove)
	r.With(approve, s.tenantWide).Post("/schools/results/terms/{term}/classes/{class}/approve", s.approveClassResults)
	r.With(approve, s.tenantWide).Post("/schools/results/terms/{term}/classes/{class}/reopen", s.reopenClassResults)
	r.With(approve, s.tenantWide).Post("/schools/results/terms/{term}/classes/{class}/publish", s.publishClassResults)
	r.With(approve, s.tenantWide).Post("/schools/results/terms/{term}/publish", s.publishTermResults)
	r.With(approve, s.tenantWide).Put("/schools/results/terms/{term}/classes/{class}/head-comments", s.putHeadComments)
	r.With(s.tenantWide).Put("/schools/results/terms/{term}/students/{student}/scores", s.putStudentScores)
	r.With(s.need("school.results.manage|school.results.approve"), s.tenantWide).Post("/schools/results/terms/{term}/corrections", s.askCorrection)
	r.With(approve, s.tenantWide).Post("/schools/results/corrections/{id}", s.decideCorrection)
}

// classChecked serves approve, reopen and publish: do, then audit.
func (s *Server) classChecked(w http.ResponseWriter, r *http.Request, action string, reason *string,
	do func(tx pgx.Tx, term, class uuid.UUID, v schools.Viewer, by string) (schools.ClassChecked, error)) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.ClassChecked
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = do(tx, term, class, resultsViewer(r), p.Actor()); err != nil {
			return resultsErr(err)
		}
		detail := map[string]any{"term": term, "class": x.Class, "state": x.State}
		if reason != nil {
			detail["reason"] = *reason
		}
		if x.Comments > 0 {
			detail["head_comments_filled"] = x.Comments
		}
		return auditTx(r, tx, action, class.String(), detail)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) approveClassResults(w http.ResponseWriter, r *http.Request) {
	s.classChecked(w, r, "school.results.approve", nil, func(tx pgx.Tx, term, class uuid.UUID, v schools.Viewer, by string) (schools.ClassChecked, error) {
		return s.schoolsSvc().Approve(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, v, by)
	})
}

// reopenClassResults sends an approved class back: {reason}.
func (s *Server) reopenClassResults(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	s.classChecked(w, r, "school.results.reopen", &req.Reason, func(tx pgx.Tx, term, class uuid.UUID, v schools.Viewer, by string) (schools.ClassChecked, error) {
		return s.schoolsSvc().Reopen(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, req.Reason, v, by)
	})
}

func (s *Server) publishClassResults(w http.ResponseWriter, r *http.Request) {
	s.classChecked(w, r, "school.results.publish", nil, func(tx pgx.Tx, term, class uuid.UUID, v schools.Viewer, by string) (schools.ClassChecked, error) {
		return s.schoolsSvc().Publish(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, v, by)
	})
}

// publishTermResults publishes every approved class in a term.
func (s *Server) publishTermResults(w http.ResponseWriter, r *http.Request) {
	term, err := pathID(r, "term")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.PublishedTerm
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().PublishAll(r.Context(), tx, p.TenantID, term, resultsViewer(r), p.Actor()); err != nil {
			return resultsErr(err)
		}
		return auditTx(r, tx, "school.results.publish", term.String(), map[string]any{"term": x.Term.Label(), "classes": x.Classes})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// putHeadComments saves the head's comments: {students: [{student_id,
// comment}]}.
func (s *Server) putHeadComments(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req schools.HeadCommentsEdit
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.SavedRecords
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().SaveHeadComments(r.Context(), tx, p.TenantID, term, class, req, resultsViewer(r), p.Actor()); err != nil {
			return resultsErr(err)
		}
		if x.Students == 0 {
			return nil
		}
		return auditTx(r, tx, "school.results.head_comments", class.String(), map[string]any{"term": term, "class": x.Class, "students": x.Students})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// putStudentScores changes one subject's scores for a student before the
// class is approved: {subject_id, scores}.
func (s *Server) putStudentScores(w http.ResponseWriter, r *http.Request) {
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
	var req schools.ScoresEdit
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.ChangedScores
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().EditScores(r.Context(), tx, p.TenantID, term, student, req, resultsViewer(r), p.Actor()); err != nil {
			return resultsErr(err)
		}
		if !x.Changed {
			return nil
		}
		return auditTx(r, tx, "school.results.scores", student.String(), map[string]any{"term": term, "class": x.Class, "subject": req.SubjectID, "scores": req.Scores, "students": x.Summary.Students})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// askCorrection checks a correction to a published class and, with
// confirm, asks for it: {kind: score|sheet, class_id?, student_id?,
// subject_id?, scores?, file_name?, file?, reason, confirm?}. A sheet with
// anything it cannot take answers 422 sheet_unreadable, as an upload does.
func (s *Server) askCorrection(w http.ResponseWriter, r *http.Request) {
	term, err := pathID(r, "term")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req schools.CorrectionAsk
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
	var x schools.CorrectionPlan
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().AskCorrection(r.Context(), tx, p.TenantID, term, req, resultsViewer(r), p.Actor()); err != nil {
			return err
		}
		if x.Correction == nil {
			return nil
		}
		k := x.Correction
		return auditTx(r, tx, "school.results.correction.ask", k.ID.String(), map[string]any{"term": term, "class": x.Class, "kind": k.Kind,
			"student": req.StudentID, "subject": k.Subject, "file": k.FileName, "reason": k.Reason, "students": k.Summary.Students})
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
	writeJSON(w, http.StatusOK, x)
}

// decideCorrection approves or declines a correction: {decision:
// approve|decline, reason?}; or, with decision check, says what approving
// it would do and changes nothing.
func (s *Server) decideCorrection(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var req schools.CorrectionDecision
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x schools.Correction
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.schoolsSvc().DecideCorrection(r.Context(), tx, p.TenantID, id, req, resultsViewer(r), p.Actor()); err != nil {
			return resultsErr(err)
		}
		if req.Decision == "check" {
			return nil
		}
		return auditTx(r, tx, "school.results.correction."+x.State, id.String(), map[string]any{"class": x.ClassID, "kind": x.Kind,
			"subject": x.Subject, "reason": x.Reason, "decision_reason": x.DecisionReason, "students": x.Summary.Students})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, x)
}

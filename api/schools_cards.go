package api

import (
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/schools"
)

// Report cards (results step R6; docs/spec/school-results.md 9): the
// set-up's words and signature, a sample in the school's look, a class's
// preview before publishing, and the cards themselves, one student's or a
// class's (one PDF or a zip). Each download that shows names is in the
// audit log.

func (s *Server) schoolCardRoutes(r chi.Router) {
	see := s.need("school.results.manage|school.results.approve|school.read")
	manage := s.need(PermSchoolResultsManage)
	r.With(see).Get("/schools/results/cards/setup", s.getCardSetup)
	r.With(manage, s.tenantWide).Put("/schools/results/cards/setup", s.putCardSetup)
	r.With(see).Get("/schools/results/cards/signature", s.getCardSignature)
	r.With(manage, s.tenantWide).Put("/schools/results/cards/signature", s.putCardSignature)
	r.With(manage, s.tenantWide).Delete("/schools/results/cards/signature", s.deleteCardSignature)
	r.With(see).Get("/schools/results/cards/sample", s.getCardSample)
	// The engine checks the viewer sees the whole class.
	r.Get("/schools/results/terms/{term}/classes/{class}/report-cards", s.getClassCards)
	r.Get("/schools/results/terms/{term}/classes/{class}/report-cards/preview", s.getCardPreview)
	r.Get("/schools/results/terms/{term}/classes/{class}/students/{student}/report-card", s.getStudentCard)
}

func (s *Server) getCardSetup(w http.ResponseWriter, r *http.Request) {
	var out schools.CardSetup
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.schoolsSvc().CardSetupOf(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) putCardSetup(w http.ResponseWriter, r *http.Request) {
	var in schools.CardSetupIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var out schools.CardSetup
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = s.schoolsSvc().SaveCardSetup(r.Context(), tx, p.TenantID, in, p.Actor()); err != nil {
			return schoolErr(err)
		}
		return auditTx(r, tx, "school.results.cards.setup", "", nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// putCardSignature takes the signature's picture as the request's body.
func (s *Server) putCardSignature(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, schools.MaxSignatureSize+1))
	if err != nil {
		s.fail(w, r, schoolErr(schools.ErrInvalid))
		return
	}
	p := principalFrom(r.Context())
	var out schools.CardSetup
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = s.schoolsSvc().SetSignature(r.Context(), tx, p.TenantID, data, p.Actor()); err != nil {
			return schoolErr(err)
		}
		return auditTx(r, tx, "school.results.cards.signature", "", map[string]any{"bytes": len(data)})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) deleteCardSignature(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out schools.CardSetup
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = s.schoolsSvc().RemoveSignature(r.Context(), tx, p.TenantID, p.Actor()); err != nil {
			return schoolErr(err)
		}
		return auditTx(r, tx, "school.results.cards.signature.remove", "", nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getCardSignature(w http.ResponseWriter, r *http.Request) {
	var data []byte
	var ctype string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		data, ctype, err = s.schoolsSvc().Signature(r.Context(), tx, principalFrom(r.Context()).TenantID)
		if err == nil && data == nil {
			err = pgx.ErrNoRows
		}
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data) //nolint:gosec // a PNG or JPEG checked when kept, sent with its own type and nosniff
}

// sendCard sends a card's file: a PDF to open, or a zip to save.
func sendCard(w http.ResponseWriter, f schools.CardFile, zipped bool) {
	ctype, how := "application/pdf", "inline"
	if zipped {
		ctype, how = "application/zip", "attachment"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", how+`; filename="card.`+map[bool]string{false: "pdf", true: "zip"}[zipped]+`"; filename*=UTF-8''`+url.PathEscape(f.Name))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(f.Data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(f.Data) //nolint:gosec // a PDF or zip made here from the school's own record, sent with its type and nosniff
}

func (s *Server) getCardSample(w http.ResponseWriter, r *http.Request) {
	var f schools.CardFile
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		f, err = s.schoolsSvc().SampleCard(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return schoolErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	sendCard(w, f, false)
}

func (s *Server) getCardPreview(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var f schools.CardFile
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if f, err = s.schoolsSvc().PreviewCard(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, resultsViewer(r)); err != nil {
			return resultsErr(err)
		}
		return auditTx(r, tx, "school.results.cards.preview", class.String(), map[string]any{"term": term})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	sendCard(w, f, false)
}

func (s *Server) getClassCards(w http.ResponseWriter, r *http.Request) {
	term, class, err := termClass(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	format := r.URL.Query().Get("format")
	if format != "" && format != "pdf" && format != "zip" {
		s.fail(w, r, schoolErr(schools.ErrInvalid))
		return
	}
	zipped := format == "zip"
	var f schools.CardFile
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if f, err = s.schoolsSvc().ClassCardsPDF(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, zipped, resultsViewer(r)); err != nil {
			return resultsErr(err)
		}
		return auditTx(r, tx, "school.results.cards.class", class.String(), map[string]any{"term": term, "format": map[bool]string{false: "pdf", true: "zip"}[zipped]})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	sendCard(w, f, zipped)
}

func (s *Server) getStudentCard(w http.ResponseWriter, r *http.Request) {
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
	var card *uuid.UUID
	if c := r.URL.Query().Get("card"); c != "" {
		id, err := uuid.Parse(c)
		if err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
		card = &id
	}
	var f schools.CardFile
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if f, err = s.schoolsSvc().StudentCardPDF(r.Context(), tx, principalFrom(r.Context()).TenantID, term, class, student, card, resultsViewer(r)); err != nil {
			return resultsErr(err)
		}
		return auditTx(r, tx, "school.results.cards.student", student.String(), map[string]any{"term": term, "card": card})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	sendCard(w, f, false)
}

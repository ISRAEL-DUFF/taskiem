package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/content"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Translations in the operator console (docs/operator-console.md#translations):
// a sheet of what Taskiem says in a language goes out, a native speaker checks
// it, and it comes back in.

func (s *Server) opsTranslationRoutes(r chi.Router) {
	r.Get("/translations", s.opsTranslations)
	r.Get("/translations/{language}/sheet.xlsx", s.opsTranslationSheet)
	r.Post("/translations/{language}/check", s.opsTranslationCheck)
	r.Post("/translations/{language}/load", s.opsTranslationLoad)
	r.Post("/translations/loads/{id}/undo", s.opsTranslationUndo)
}

type opsLanguage struct {
	Tag      lang.Tag `json:"tag"`
	Name     string   `json:"name"`
	On       bool     `json:"on"` // for every business; one may turn it on for itself
	Texts    int      `json:"texts"`
	Reviewed int      `json:"reviewed"`
	Lists    int      `json:"lists"` // of the words people type
	Listed   int      `json:"lists_reviewed"`
	Changed  int      `json:"changed"` // reviewed, and their English changed since
}

type opsTranslationLoadRow struct {
	ID        uuid.UUID  `json:"id"`
	Language  string     `json:"language"`
	Reviewer  string     `json:"reviewer"`
	File      string     `json:"file"`
	By        string     `json:"by"`
	At        time.Time  `json:"at"`
	Agreed    int64      `json:"agreed"`
	Better    int64      `json:"better"`
	UndoneAt  *time.Time `json:"undone_at"`
	UndoneBy  *string    `json:"undone_by"`
	UndoneWhy *string    `json:"undone_why"`
}

// opsTranslations is GET /v1/ops/translations: how much of each language is
// reviewed, and the sheets that came back.
func (s *Server) opsTranslations(w http.ResponseWriter, r *http.Request) {
	langs := []opsLanguage{}
	for _, info := range lang.All() {
		if info.Tag == lang.EN {
			continue
		}
		rows, err := lang.Rows(info.Tag, s.Content.Checked())
		if err != nil {
			s.fail(w, r, err)
			return
		}
		l := opsLanguage{Tag: info.Tag, Name: info.English, On: s.Languages != nil && slices.Contains(s.Languages.Enabled, info.Tag)}
		for _, x := range rows {
			all, done := &l.Texts, &l.Reviewed
			if lang.IsList(x.ID) {
				all, done = &l.Lists, &l.Listed
			}
			*all++
			if x.Reviewed {
				*done++
			}
			if x.Changed {
				l.Changed++
			}
		}
		langs = append(langs, l)
	}
	var loads []opsTranslationLoadRow
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		loads, err = opsRows[opsTranslationLoadRow](r.Context(), tx, `SELECT * FROM taskiem_ops_translation_loads()`)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"languages": langs, "loads": loads})
}

// opsTranslated is the language a path names and its rows, or answers.
func (s *Server) opsTranslated(w http.ResponseWriter, r *http.Request) (lang.Info, []lang.Row, bool) {
	info, ok := lang.Lookup(lang.Tag(chi.URLParam(r, "language")))
	if !ok || info.Tag == lang.EN {
		writeErr(w, http.StatusNotFound, "Taskiem has no translation in this language")
		return info, nil, false
	}
	rows, err := lang.Rows(info.Tag, s.Content.Checked())
	if err != nil {
		s.fail(w, r, err)
		return info, nil, false
	}
	return info, rows, true
}

// opsTranslationSheet is GET /v1/ops/translations/{language}/sheet.xlsx: what
// is left to check, or everything with ?all=true.
func (s *Server) opsTranslationSheet(w http.ResponseWriter, r *http.Request) {
	info, rows, ok := s.opsTranslated(w, r)
	if !ok {
		return
	}
	name := info.English
	if r.URL.Query().Get("all") != "true" {
		rows = slices.DeleteFunc(rows, func(x lang.Row) bool { return x.Reviewed })
		name += " to check"
	}
	file, err := content.Sheet(info, rows)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s %s.xlsx"`, name, time.Now().In(lagos()).Format(time.DateOnly)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(file)
}

// opsSheet is a filled sheet as it is sent: its bytes in base64.
type opsSheet struct {
	Name     string     `json:"name"`
	File     string     `json:"file"`
	Reviewer string     `json:"reviewer,omitempty"`
	StepUp   *opsStepUp `json:"step_up,omitempty"`
}

func (s *Server) opsReadSheet(w http.ResponseWriter, r *http.Request) (lang.Info, *opsSheet, *content.Read, bool) {
	info, rows, ok := s.opsTranslated(w, r)
	if !ok {
		return info, nil, nil, false
	}
	var req opsSheet
	if err := decodeBody(r, &req); err != nil {
		if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
			writeErr(w, http.StatusRequestEntityTooLarge, "the file is larger than 3 MB: load it in parts")
			return info, nil, nil, false
		}
		s.fail(w, r, err)
		return info, nil, nil, false
	}
	req.Name = path.Base(strings.ReplaceAll(req.Name, `\`, "/"))
	data, err := base64.StdEncoding.DecodeString(req.File)
	if err != nil || len(data) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "choose the filled sheet")
		return info, nil, nil, false
	}
	read, err := content.ReadSheet(info.Tag, rows, req.Name, data)
	if errors.Is(err, datatables.ErrFile) {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return info, nil, nil, false
	}
	if err != nil {
		s.fail(w, r, err)
		return info, nil, nil, false
	}
	return info, &req, read, true
}

// opsTranslationCheck is POST /v1/ops/translations/{language}/check {name,
// file}: what loading it would do. It changes nothing.
func (s *Server) opsTranslationCheck(w http.ResponseWriter, r *http.Request) {
	if _, _, read, ok := s.opsReadSheet(w, r); ok {
		writeJSON(w, http.StatusOK, read)
	}
}

// opsTranslationLoad is POST /v1/ops/translations/{language}/load {name,
// file, reviewer}: uses every line of it that can be.
func (s *Server) opsTranslationLoad(w http.ResponseWriter, r *http.Request) {
	info, req, read, ok := s.opsReadSheet(w, r)
	if !ok {
		return
	}
	reviewer := strings.Join(strings.Fields(req.Reviewer), " ")
	if n := utf8.RuneCountInString(reviewer); n < 2 || n > 100 || !utf8.ValidString(reviewer) {
		writeErr(w, http.StatusUnprocessableEntity, "name the native speaker who checked it")
		return
	}
	if len(read.Entries) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "nothing in this sheet can be used yet")
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.translation.load", string(info.Tag)) {
		return
	}
	entries, err := json.Marshal(read.Entries)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_translation_load($1, $2, $3, $4, $5)`, info.Tag, reviewer, req.Name, actor, entries).Scan(&id); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "ops.translation.load", string(info.Tag),
			map[string]any{"load": id, "reviewer": reviewer, "agreed": read.Agreed, "better": read.Better})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.lookAtContent(ctx)
	writeJSON(w, http.StatusOK, read)
}

// lookAtContent uses what was just set here at once; other processes within
// half a minute.
func (s *Server) lookAtContent(ctx context.Context) {
	if s.Content == nil {
		return
	}
	if err := s.Content.Look(context.WithoutCancel(ctx)); err != nil {
		s.Logger.Warn("reading what staff set for everyone", "err", err)
	}
}

// opsTranslationUndo is POST /v1/ops/translations/loads/{id}/undo {reason}:
// what stood before the sheet stands again.
func (s *Server) opsTranslationUndo(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "sheet")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.translation.undo", id.String())
	if !ok {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		var language *string
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_translation_undo($1, $2, $3)`, id, reason, actor).Scan(&language); err != nil {
			return err
		}
		if language == nil {
			return fmt.Errorf("%w: it was taken back already", errConflict)
		}
		return ops.AuditTx(ctx, tx, actor, "ops.translation.undo", *language, map[string]any{"load": id, "reason": reason})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.lookAtContent(ctx)
	w.WriteHeader(http.StatusNoContent)
}

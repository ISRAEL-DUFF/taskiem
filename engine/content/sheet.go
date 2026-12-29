package content

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/workbook"
)

// The sheet a native speaker checks a language in (docs/languages.md): made
// here, filled in Excel or Google Sheets, and read back.

const (
	colID      = "Id"
	colWhere   = "Where it is sent"
	colEnglish = "English"
	colNow     = "What Taskiem says now"
	colRight   = "Right? (yes or no)"
	colBetter  = "Better words"
	colNotes   = "Notes"

	sheetRows = 6000
)

var columns = []string{colID, colWhere, colEnglish, colNow, colRight, colBetter, colNotes}

// Sheet is an Excel workbook of rows, for a native speaker of the language.
func Sheet(info lang.Info, rows []lang.Row) ([]byte, error) {
	head := make([]workbook.Cell, len(columns))
	for i, c := range columns {
		head[i] = workbook.Cell{Text: c, Style: workbook.Heading}
	}
	out := [][]workbook.Cell{
		{{Text: "What Taskiem says in " + info.English, Style: workbook.Title}},
		{{Text: "Read the English, then what Taskiem says now. Right: answer yes. Not right: write it better, the way people say it. Leave empty what you did not check. " +
			"Keep words in {curly brackets} and words to type between *stars* as they are. Save it as Excel (.xlsx).", Style: workbook.Note}},
		head,
	}
	for _, r := range rows {
		where := r.Where
		if r.Changed {
			where = "Checked before, and its English changed since. " + where
		}
		locked := func(s string) workbook.Cell { return workbook.Cell{Text: s, Style: workbook.LockedWords} }
		open := workbook.Cell{Style: workbook.Words}
		out = append(out, []workbook.Cell{locked(r.ID), locked(where), locked(r.English), locked(r.Text), open, open, open})
	}
	return workbook.Write(workbook.Sheet{Name: info.English, Rows: out, Widths: []float64{18, 34, 50, 50, 11, 50, 30}, Protect: true, Freeze: 3,
		Checks: []workbook.Check{{Ref: fmt.Sprintf("E4:E%d", len(out)+1), Choices: []string{"yes", "no"}, Message: "Answer yes or no, or leave it empty."}}})
}

// Entry is one text of a sheet that can be used.
type Entry struct {
	ID      string `json:"id"`
	Text    string `json:"text"`
	English string `json:"english"`
	Better  bool   `json:"better"` // written by the reviewer; else what is said now is right
}

// Line is one of a sheet's that cannot be used, and why.
type Line struct {
	Line int    `json:"line"` // as the file numbers it
	ID   string `json:"id"`
	What string `json:"what"`
}

// Read is what a filled sheet says.
type Read struct {
	Entries []Entry `json:"-"`
	Agreed  int     `json:"agreed"`
	Better  int     `json:"better"`
	Empty   int     `json:"empty"`
	// NotRight are those said to be wrong with nothing better written: they
	// stay to be checked.
	NotRight []Line `json:"not_right"`
	Faults   []Line `json:"faults"`
}

// plain is a cell as it is compared and kept: the ends trimmed, one kind of
// line end, one way to write each accented letter.
func plain(s string) string {
	return norm.NFC.String(strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"), "\u00a0", " ")))
}

// ReadSheet reads a filled sheet against what the language says now.
func ReadSheet(t lang.Tag, rows []lang.Row, name string, data []byte) (*Read, error) {
	kind := strings.TrimPrefix(strings.ToLower(path.Ext(name)), ".")
	if kind == "csv" && !utf8.Valid(data) {
		return nil, fmt.Errorf("%w: its accented letters were lost when it was saved: save it as Excel (.xlsx)", datatables.ErrFile)
	}
	recs, err := datatables.ReadRawFile(kind, data, sheetRows)
	if err != nil {
		if many := (datatables.TooManyRows{}); errors.As(err, &many) {
			return nil, fmt.Errorf("%w: it has more than %d rows", datatables.ErrFile, many.Limit)
		}
		return nil, err
	}
	at, start := map[string]int{}, 0
	for i, rec := range recs[:min(len(recs), 10)] {
		for j, c := range rec {
			if c = plain(strings.TrimPrefix(c, "\ufeff")); slices.Contains(columns, c) {
				at[c] = j
			}
		}
		if len(at) > 0 {
			start = i + 1
			break
		}
	}
	for _, c := range []string{colID, colEnglish, colNow, colRight, colBetter} {
		if _, ok := at[c]; !ok {
			return nil, fmt.Errorf("%w: it has no column “%s”: fill in the sheet downloaded here, and leave its headings", datatables.ErrFile, c)
		}
	}
	now := make(map[string]lang.Row, len(rows))
	for _, r := range rows {
		now[r.ID] = r
	}
	out, seen := &Read{NotRight: []Line{}, Faults: []Line{}}, map[string]bool{}
	var lists []lang.ListText
	line := map[string]int{}
	for i := start; i < len(recs); i++ {
		cell := func(c string) string {
			if j := at[c]; j < len(recs[i]) {
				return plain(recs[i][j])
			}
			return ""
		}
		id, right, better := cell(colID), strings.ToLower(strings.Trim(cell(colRight), " .!")), cell(colBetter)
		fault := func(format string, a ...any) {
			out.Faults = append(out.Faults, Line{i + 1, id, fmt.Sprintf(format, a...)})
		}
		if id == "" && right == "" && better == "" {
			continue
		}
		if right == "" && better == "" {
			out.Empty++
			continue
		}
		r, known := now[id]
		yes, no := slices.Contains([]string{"yes", "y", "true", "right", "correct", "ok"}, right), slices.Contains([]string{"no", "n", "false", "wrong"}, right)
		switch {
		case !known:
			fault("Taskiem no longer says this")
		case seen[id]:
			fault("it is in the sheet twice: only the first is used")
		case cell(colEnglish) != plain(r.English):
			fault("its English changed since the sheet was downloaded: check it again in a new sheet")
		case cell(colNow) != plain(r.Text):
			fault("what Taskiem says changed since the sheet was downloaded: check it again in a new sheet")
		case right != "" && !yes && !no:
			fault("the answer is “%s”: write yes or no", short(right))
		case yes && better != "" && better != plain(r.Text):
			fault("it says yes, and has better words too: leave one of them")
		case no && better == "":
			out.NotRight = append(out.NotRight, Line{i + 1, id, r.Text})
		case no && better == plain(r.Text):
			fault("it says no, but the better words are the same")
		default:
			e := Entry{ID: id, Text: r.Text, English: r.English}
			if better != "" && better != plain(r.Text) {
				e.Text, e.Better = ends(r.English, better), true
			}
			if what := lang.CheckText(t, id, e.Text); what != "" {
				fault("%s", what)
				break
			}
			out.Entries = append(out.Entries, e)
			line[id] = i + 1
			if lang.IsList(id) {
				lists = append(lists, lang.ListText{ID: id, Text: e.Text})
			}
		}
		seen[id] = true
	}
	// The word lists once more, as they would all stand with this sheet used.
	stands := map[string]string{}
	for _, r := range rows {
		if lang.IsList(r.ID) {
			stands[r.ID] = r.Text
		}
	}
	wrong := lang.CheckLists(t, stands, lists)
	out.Entries = slices.DeleteFunc(out.Entries, func(e Entry) bool {
		why := wrong[e.ID]
		if why != "" {
			out.Faults = append(out.Faults, Line{line[e.ID], e.ID, why})
		}
		return why != ""
	})
	slices.SortStableFunc(out.Faults, func(a, b Line) int { return a.Line - b.Line })
	for _, e := range out.Entries {
		if e.Better {
			out.Better++
		} else {
			out.Agreed++
		}
	}
	return out, nil
}

// ends gives text the spaces and lines the English starts and ends with,
// which a cell loses.
func ends(en, text string) string {
	core := strings.TrimSpace(en)
	if core == "" {
		return text
	}
	lead := en[:strings.IndexFunc(en, func(r rune) bool { return !unicode.IsSpace(r) })]
	return lead + text + strings.TrimPrefix(en[len(lead):], core)
}

func short(s string) string {
	if r := []rune(s); len(r) > 20 {
		return string(r[:20]) + "…"
	}
	return s
}

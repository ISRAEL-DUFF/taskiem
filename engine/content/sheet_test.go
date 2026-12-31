package content_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/content"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/workbook"
)

// fill answers a downloaded sheet as a person in Excel would, and saves it.
func fill(t *testing.T, file []byte, answers map[string][2]string) []byte {
	t.Helper()
	recs, err := datatables.ReadRawFile("xlsx", file, 9000)
	if err != nil {
		t.Fatal(err)
	}
	var out [][]workbook.Cell
	for _, rec := range recs {
		var row []workbook.Cell
		for _, c := range rec {
			row = append(row, workbook.Cell{Text: c})
		}
		if len(rec) > 0 {
			if a, ok := answers[rec[0]]; ok {
				for len(row) < 7 {
					row = append(row, workbook.Cell{})
				}
				row[4].Text, row[5].Text = a[0], a[1]
			}
		}
		out = append(out, row)
	}
	b, err := workbook.Write(workbook.Sheet{Name: "x", Rows: out})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestASheetGoesOutAndComesBack(t *testing.T) {
	info, _ := lang.Lookup(lang.YO)
	rows, err := lang.Rows(lang.YO, nil)
	if err != nil {
		t.Fatal(err)
	}
	file, err := content.Sheet(info, rows)
	if err != nil {
		t.Fatal(err)
	}
	// Every one of them right: the whole language is reviewed.
	all := map[string][2]string{}
	for _, r := range rows {
		all[r.ID] = [2]string{"Yes", ""}
	}
	read, err := content.ReadSheet(lang.YO, rows, "Yoruba.XLSX", fill(t, file, all))
	if err != nil || len(read.Faults) > 0 || read.Agreed != len(rows) || read.Better+read.Empty+len(read.NotRight) != 0 {
		t.Fatalf("all right: %d of %d, faults %v (%v)", read.Agreed, len(rows), read.Faults[:min(3, len(read.Faults))], err)
	}
	for _, e := range read.Entries {
		for _, r := range rows {
			if r.ID == e.ID && r.Text != e.Text {
				t.Fatalf("%s came back as %q, was %q", e.ID, e.Text, r.Text)
			}
		}
	}

	read, err = content.ReadSheet(lang.YO, rows, "yo.xlsx", fill(t, file, map[string][2]string{
		"menu.now_keep":  {"", "Tẹ́lẹ̀: {value}. Fi *same* ránṣẹ́."},
		"menu.same_word": {"no", ""},
		"button.approve": {"no", "Ọ̀rọ̀ tó gùn jù fún bọ́tìnì kan"},
		"button.cancel":  {"maybe", ""},
		"button.undo":    {"yes", "Dá padà báyìí"},
		"lang.switched":  {"y", ""},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if read.Agreed != 1 || read.Better != 1 || len(read.NotRight) != 1 || read.NotRight[0].ID != "menu.same_word" || read.Empty != len(rows)-6 {
		t.Errorf("read %+v", read)
	}
	said := ""
	for _, f := range read.Faults {
		said += f.ID + ": " + f.What + "\n"
	}
	for _, want := range []string{"button.approve: a button holds 20", "button.cancel: the answer is “maybe”", "button.undo: it says yes, and has better words"} {
		if !strings.Contains(said, want) {
			t.Errorf("no %q in\n%s", want, said)
		}
	}
	// Someone else's words went in since.
	later := append([]lang.Row(nil), rows...)
	for i := range later {
		if later[i].ID == "lang.switched" {
			later[i].Text += " o"
		}
	}
	if read, _ = content.ReadSheet(lang.YO, later, "yo.xlsx", fill(t, file, map[string][2]string{"lang.switched": {"yes", ""}})); len(read.Entries) != 0 || !strings.Contains(read.Faults[0].What, "changed since") {
		t.Errorf("an old sheet: %+v", read)
	}
}

// A word moves from one list to another in one sheet, and not in half of one.
func TestAWordMovesBetweenLists(t *testing.T) {
	info, _ := lang.Lookup(lang.YO)
	rows, err := lang.Rows(lang.YO, nil)
	if err != nil {
		t.Fatal(err)
	}
	file, err := content.Sheet(info, rows)
	if err != nil {
		t.Fatal(err)
	}
	const from, to = "words.phrases.help", "words.phrases.status"
	text := map[string]string{}
	for _, r := range rows {
		text[r.ID] = r.Text
	}
	word, rest, _ := strings.Cut(text[from], "\n")
	half := map[string][2]string{to: {"no", text[to] + "\n" + word}, "lang.switched": {"yes", ""}}
	read, err := content.ReadSheet(lang.YO, rows, "yo.xlsx", fill(t, file, half))
	if err != nil || len(read.Faults) != 1 || read.Faults[0].ID != to || read.Faults[0].Line < 2 || read.Better != 0 || read.Agreed != 1 || len(read.Entries) != 1 {
		t.Fatalf("half a move: %+v (%v)", read, err)
	}
	half[from] = [2]string{"no", rest}
	if read, err = content.ReadSheet(lang.YO, rows, "yo.xlsx", fill(t, file, half)); err != nil || len(read.Faults) != 0 || read.Better != 2 {
		t.Fatalf("a move: %+v (%v)", read, err)
	}
}

func TestSheetsThatAreNot(t *testing.T) {
	for name, c := range map[string]struct{ data, want string }{
		"yo.csv":  {"Id,English\na,b\n", "no column"},
		"yo2.csv": {"Id,English,\xe9\n", "accented letters"},
		"yo.docx": {"x", "only CSV and Excel"},
		"yo.xlsx": {"x", "cannot be read"},
	} {
		if _, err := content.ReadSheet(lang.YO, nil, name, []byte(c.data)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

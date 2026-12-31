// Package workbook is a small Excel (.xlsx) writer: schools' score sheets
// (docs/spec/school-results.md 5.1) and the translations a reviewer checks
// (docs/languages.md), with the standard library alone: an .xlsx is a zip of
// XML parts. It writes what they need and no more: text and numbers as inline
// cells, a few styles (a title, a bold grey heading, locked grey cells, open
// cells), column widths, a hidden column, a protected sheet (no password:
// protection here guards against slips, not people), and checks on cells so
// Excel itself warns as people type. Files are read back with
// engine/datatables.
package workbook

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// Style is a cell's look.
type Style int

const (
	Plain       Style = iota // open: may be typed in
	Title                    // bold, larger, locked
	Heading                  // bold on grey, locked
	Locked                   // grey, locked
	Note                     // grey text, locked
	Words                    // open, its words wrapped
	LockedWords              // grey, locked, its words wrapped
)

// Cell is a cell: Text, or Num when IsNum.
type Cell struct {
	Text  string
	Num   float64
	IsNum bool
	Style Style
}

// Check warns in Excel when a cell of Ref (a range such as "C4:C40") is
// not a number from Min to Max (whole numbers when Whole), or not one of
// Choices.
type Check struct {
	Ref      string
	Min, Max float64
	Whole    bool
	Message  string
	// Choices, when set, are the words a cell may have instead: Excel offers
	// them. None may have a comma or a quote in it.
	Choices []string
}

// Sheet is one sheet.
type Sheet struct {
	Name    string
	Rows    [][]Cell
	Widths  []float64 // by column, in characters; 0: Excel's own
	Hidden  []int     // columns hidden (0-based)
	Checks  []Check
	Protect bool
	Freeze  int // rows kept in view at the top (the heading)
}

// ColName is a column's letters: 0 is A, 26 is AA.
func ColName(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

func xmlText(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func (sh Sheet) xml() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	if sh.Freeze > 0 {
		fmt.Fprintf(&b, `<sheetViews><sheetView workbookViewId="0"><pane ySplit="%d" topLeftCell="A%d" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`, sh.Freeze, sh.Freeze+1)
	}
	hidden := map[int]bool{}
	for _, c := range sh.Hidden {
		hidden[c] = true
	}
	if len(sh.Widths) > 0 || len(hidden) > 0 {
		b.WriteString(`<cols>`)
		n := len(sh.Widths)
		for c := range hidden {
			n = max(n, c+1)
		}
		for c := 0; c < n; c++ {
			w := 10.0
			if c < len(sh.Widths) && sh.Widths[c] > 0 {
				w = sh.Widths[c]
			}
			h := ""
			if hidden[c] {
				h = ` hidden="1"`
			}
			fmt.Fprintf(&b, `<col min="%d" max="%d" width="%s" customWidth="1"%s/>`, c+1, c+1, strconv.FormatFloat(w, 'f', -1, 64), h)
		}
		b.WriteString(`</cols>`)
	}
	b.WriteString(`<sheetData>`)
	for r, row := range sh.Rows {
		fmt.Fprintf(&b, `<row r="%d">`, r+1)
		for c, cell := range row {
			ref := ColName(c) + strconv.Itoa(r+1)
			switch {
			case cell.IsNum:
				fmt.Fprintf(&b, `<c r="%s" s="%d"><v>%s</v></c>`, ref, cell.Style, strconv.FormatFloat(cell.Num, 'f', -1, 64))
			case cell.Text != "":
				fmt.Fprintf(&b, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, cell.Style, xmlText(cell.Text))
			default:
				fmt.Fprintf(&b, `<c r="%s" s="%d"/>`, ref, cell.Style)
			}
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData>`)
	if sh.Protect {
		// Columns and rows may still be widened; cells locked by style
		// cannot be typed in.
		b.WriteString(`<sheetProtection sheet="1" objects="1" scenarios="1" formatColumns="0" formatRows="0"/>`)
	}
	if len(sh.Checks) > 0 {
		fmt.Fprintf(&b, `<dataValidations count="%d">`, len(sh.Checks))
		for _, k := range sh.Checks {
			if len(k.Choices) > 0 {
				fmt.Fprintf(&b, `<dataValidation type="list" allowBlank="1" showErrorMessage="1" errorTitle="Check this answer" error="%s" sqref="%s"><formula1>"%s"</formula1></dataValidation>`,
					xmlAttr(k.Message), k.Ref, xmlText(strings.Join(k.Choices, ",")))
				continue
			}
			kind := "decimal"
			if k.Whole {
				kind = "whole"
			}
			fmt.Fprintf(&b, `<dataValidation type="%s" operator="between" allowBlank="1" showErrorMessage="1" errorTitle="Check this score" error="%s" sqref="%s"><formula1>%s</formula1><formula2>%s</formula2></dataValidation>`,
				kind, xmlAttr(k.Message), k.Ref, strconv.FormatFloat(k.Min, 'f', -1, 64), strconv.FormatFloat(k.Max, 'f', -1, 64))
		}
		b.WriteString(`</dataValidations>`)
	}
	b.WriteString(`</worksheet>`)
	return b.String()
}

func xmlAttr(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return strings.ReplaceAll(b.String(), `"`, "&#34;")
}

// The styles, in Style's order: fonts 0 plain, 1 bold, 2 title, 3 grey;
// fills 0 and 1 Excel's own, 2 light grey; cellXfs locked or not.
const styles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
	`<fonts count="4"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="14"/><name val="Calibri"/></font><font><sz val="10"/><color rgb="FF666666"/><name val="Calibri"/></font></fonts>` +
	`<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFEDEDED"/><bgColor indexed="64"/></patternFill></fill></fills>` +
	`<borders count="2"><border><left/><right/><top/><bottom/><diagonal/></border><border><left style="thin"><color rgb="FFD4D4D4"/></left><right style="thin"><color rgb="FFD4D4D4"/></right><top style="thin"><color rgb="FFD4D4D4"/></top><bottom style="thin"><color rgb="FFD4D4D4"/></bottom><diagonal/></border></borders>` +
	`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
	`<cellXfs count="7">` +
	`<xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyBorder="1" applyProtection="1"><protection locked="0"/></xf>` +
	`<xf numFmtId="0" fontId="2" fillId="0" borderId="0" xfId="0" applyFont="1"/>` +
	`<xf numFmtId="0" fontId="1" fillId="2" borderId="1" xfId="0" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1"><alignment wrapText="1" vertical="top"/></xf>` +
	`<xf numFmtId="0" fontId="0" fillId="2" borderId="1" xfId="0" applyFill="1" applyBorder="1"/>` +
	`<xf numFmtId="0" fontId="3" fillId="0" borderId="0" xfId="0" applyFont="1"/>` +
	`<xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyBorder="1" applyAlignment="1" applyProtection="1"><alignment wrapText="1" vertical="top"/><protection locked="0"/></xf>` +
	`<xf numFmtId="0" fontId="0" fillId="2" borderId="1" xfId="0" applyFill="1" applyBorder="1" applyAlignment="1"><alignment wrapText="1" vertical="top"/></xf>` +
	`</cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`

// Write writes the sheets as an .xlsx.
func Write(sheets ...Sheet) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	put := func(name, body string) error {
		w, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(body))
		return err
	}
	var types, rels, list strings.Builder
	for i, sh := range sheets {
		fmt.Fprintf(&types, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
		fmt.Fprintf(&list, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlAttr(sh.Name), i+1, i+1)
	}
	n := len(sheets)
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` + types.String() + `</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
			`<sheets>` + list.String() + `</sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			rels.String() + fmt.Sprintf(`<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, n+1) + `</Relationships>`},
		{"xl/styles.xml", styles},
	}
	for _, p := range parts {
		if err := put(p.name, p.body); err != nil {
			return nil, err
		}
	}
	for i, sh := range sheets {
		if err := put(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), sh.xml()); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Package csvsafe is the one guard every CSV export uses against formula
// injection (CSV injection): a text cell a spreadsheet would run as a
// formula is written with a leading apostrophe, which spreadsheets show
// as text and hide. It is for cells holding words that are not Taskiem's
// own (a name, a class, a reference, a description); amounts and dates
// Taskiem formats itself are left alone, so a number stays a number.
package csvsafe

import "strings"

// Start are the first characters a spreadsheet reads as a formula: the
// operators, and a tab or carriage return, which Excel strips before
// reading what follows.
const Start = "=+-@\t\r"

// Text guards one text cell: one that starts like a formula, and one
// that starts with apostrophes before a formula character. The second
// would run nothing, but it reads as a cell this guard wrote, and
// Unguard would take an apostrophe from it that was the cell's own.
// Guarding it too makes Unguard give back exactly what Text was given.
func Text(v string) string {
	if guarded(v) {
		return "'" + v
	}
	return v
}

// Unguard undoes Text on a cell read back in, so an export imports back
// unchanged: Unguard(Text(v)) is v for every v.
func Unguard(v string) string {
	if v != "" && v[0] == '\'' && guarded(v) {
		return v[1:]
	}
	return v
}

// guarded reports whether v, past any apostrophes it starts with, starts
// like a formula.
func guarded(v string) bool {
	v = strings.TrimLeft(v, "'")
	return v != "" && strings.ContainsRune(Start, rune(v[0]))
}

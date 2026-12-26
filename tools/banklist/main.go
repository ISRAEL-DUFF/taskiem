// Command banklist writes engine/understanding/data/banks_ng.json, the
// full list of Nigerian institutions a transfer can go to, from a
// payments provider's bank list (its list_banks answer, saved as JSON),
// and says what changed: banks added, gone or renamed.
//
//	go run ./tools/banklist -in list.json            # write the file
//	go run ./tools/banklist -in list.json -check     # only say what changed; exit 1 if anything did
//
// It accepts a list as {"banks": [...]}, {"data": [...]} or a bare array
// of {"code", "name"}. Names are tidied (spaces, known misspellings,
// names written all in capitals), codes are trimmed, the same bank listed
// twice under one code is kept once, and entries that are not a bank a
// person is paid into (the CBN's own accounts, eNaira, NIP's test bank)
// are left out. The engine's own directory (banks.go) is not touched: its
// entries name the codes they stand for.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

// File is banks_ng.json.
type File struct {
	About   string `json:"about"`
	Updated string `json:"updated"`
	Banks   []Bank `json:"banks"`
}

// Bank is one institution.
type Bank struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// left out: not a bank a person is paid into.
var leftOut = map[string]bool{"999001": true, "999999": true, "000028": true, "000033": true}

// fixes are misspellings in providers' lists, as whole words or parts.
var fixes = []struct{ re, to string }{
	{`(?i)\bmicorfinance\b`, "Microfinance"},
	{`(?i)\bmicro\s+finance\b`, "Microfinance"},
	{`(?i)\bmicrofinance\s+bak\b`, "Microfinance Bank"},
	{`(?i)\blimied\b`, "Limited"},
	{`(?i)\bchaterted\b`, "Chartered"},
	{`(?i)\bnigera\b`, "Nigeria"},
	{`(?i)\bnasarawamfb\b`, "Nasarawa MFB"},
	{`(?i)\bprisonsmicrofinance\b`, "Prisons Microfinance"},
	{`(?i)\bglobalmicrofinance\b`, "Global Microfinance"},
	{`(?i)\basosavings\b`, "ASO Savings"},
}

func main() {
	in := flag.String("in", "", "the provider's bank list, as JSON")
	out := flag.String("out", "engine/understanding/data/banks_ng.json", "the file to write")
	check := flag.Bool("check", false, "only say what changed; exit 1 if anything did")
	flag.Parse()
	if *in == "" {
		fmt.Fprintln(os.Stderr, "banklist: -in is needed")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*in)
	if err != nil {
		fail(err)
	}
	list, err := parse(raw)
	if err != nil {
		fail(err)
	}
	banks := Clean(list)
	var old File
	if b, err := os.ReadFile(*out); err == nil {
		_ = json.Unmarshal(b, &old)
	}
	changes := Diff(old.Banks, banks)
	for _, c := range changes {
		fmt.Println(c)
	}
	fmt.Printf("%d banks; %d changes\n", len(banks), len(changes))
	if *check {
		if len(changes) > 0 {
			os.Exit(1)
		}
		return
	}
	f := File{
		About:   "Every Nigerian institution a transfer can go to, from a payments provider's bank list; written by tools/banklist, do not edit by hand.",
		Updated: time.Now().Format(time.DateOnly),
		Banks:   banks,
	}
	if len(changes) == 0 && old.Updated != "" {
		f.Updated = old.Updated
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(f); err != nil {
		fail(err)
	}
	if err := os.WriteFile(*out, buf.Bytes(), 0o644); err != nil { //nolint:gosec // a data file kept in the repository
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "banklist:", err)
	os.Exit(1)
}

func parse(raw []byte) ([]Bank, error) {
	var wrapped struct {
		Banks []Bank `json:"banks"`
		Data  []Bank `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil {
		if len(wrapped.Banks) > 0 {
			return wrapped.Banks, nil
		}
		if len(wrapped.Data) > 0 {
			return wrapped.Data, nil
		}
	}
	var bare []Bank
	if err := json.Unmarshal(raw, &bare); err != nil {
		return nil, fmt.Errorf("not a bank list: %w", err)
	}
	return bare, nil
}

var spaces = regexp.MustCompile(`\s+`)

// small are the words of an all-capitals name written in lower case.
var small = map[string]bool{"and": true, "of": true, "for": true, "the": true}

// Clean tidies a list: names and codes trimmed and fixed, the left-out
// entries dropped, and one entry kept for a bank listed twice under one
// code; sorted by code, then name.
func Clean(list []Bank) []Bank {
	var out []Bank
	for _, b := range list {
		code := strings.TrimSpace(b.Code)
		name := TidyName(b.Name)
		if code == "" || name == "" || leftOut[code] {
			continue
		}
		dup := slices.ContainsFunc(out, func(o Bank) bool { return o.Code == code && key(o.Name) == key(name) })
		if !dup {
			out = append(out, Bank{Code: code, Name: name})
		}
	}
	slices.SortFunc(out, func(a, b Bank) int {
		if c := strings.Compare(a.Code, b.Code); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

// TidyName is a bank's name with its spaces made one, known misspellings
// put right, and, when it is written all in capitals, its long words in
// title case ("BRIDGEWAY MICROFINANCE BANK" is "Bridgeway Microfinance
// Bank"; "UBJ MFB" stays).
func TidyName(name string) string {
	name = strings.TrimSpace(spaces.ReplaceAllString(name, " "))
	for _, f := range fixes {
		name = regexp.MustCompile(f.re).ReplaceAllString(name, f.to)
	}
	if name != strings.ToUpper(name) {
		return name
	}
	words := strings.Fields(name)
	for i, w := range words {
		if small[strings.ToLower(w)] {
			words[i] = strings.ToLower(w)
			continue
		}
		if len(w) <= 3 {
			continue
		}
		parts := strings.Split(w, "-")
		for j, p := range parts {
			r := []rune(strings.ToLower(p))
			if len(r) > 0 {
				r[0] = unicode.ToUpper(r[0])
			}
			parts[j] = string(r)
		}
		words[i] = strings.Join(parts, "-")
	}
	return strings.Join(words, " ")
}

// key is a name for comparing: lower case, letters and digits, with
// "Bank", "MFB" and the like set aside.
func key(name string) string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		switch w {
		case "bank", "mfb", "microfinance", "plc", "limited", "ltd":
		default:
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// Diff says what changed from old to new, by code: banks added, gone and
// renamed.
func Diff(old, new []Bank) []string {
	byCode := func(l []Bank) map[string][]string {
		m := map[string][]string{}
		for _, b := range l {
			m[b.Code] = append(m[b.Code], b.Name)
		}
		return m
	}
	o, n := byCode(old), byCode(new)
	var out []string
	for _, b := range new {
		names, ok := o[b.Code]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("added   %s %s", b.Code, b.Name))
		case !slices.Contains(names, b.Name) && len(names) == 1 && len(n[b.Code]) == 1:
			out = append(out, fmt.Sprintf("renamed %s %s -> %s", b.Code, names[0], b.Name))
		case !slices.Contains(names, b.Name):
			out = append(out, fmt.Sprintf("added   %s %s", b.Code, b.Name))
		}
	}
	for _, b := range old {
		names, ok := n[b.Code]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("gone    %s %s", b.Code, b.Name))
		case !slices.Contains(names, b.Name) && (len(names) != 1 || len(o[b.Code]) != 1):
			out = append(out, fmt.Sprintf("gone    %s %s", b.Code, b.Name))
		}
	}
	return out
}

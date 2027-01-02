package bizapps

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// What a person filled in on a command's form that does not fit, in words
// they can do something about. The schema's own messages are for whoever
// writes the form.

// SecretField is the title of the first field that asks for a PIN, a
// password, a one-time code or the like; "" when none does. A workflow's
// form is held to it as a document's own is.
func SecretField(fields []whatsapp.Field) string {
	for _, f := range fields {
		if AsksSecret(strings.ReplaceAll(f.Name, "_", " ")) || AsksSecret(f.Title) || AsksSecret(f.Description) {
			return cmp.Or(f.Title, f.Name)
		}
	}
	return ""
}

// badFormat says what a date or an address that is not one should be; ""
// when it is one, or of a format nobody reads here.
func badFormat(format, v string) string {
	ok, want := true, ""
	switch format {
	case "date":
		_, err := time.Parse(time.DateOnly, v)
		ok, want = err == nil, "a date"
	case "date-time":
		_, err := time.Parse(time.RFC3339, v)
		ok, want = err == nil, "a date and a time"
	case "email":
		a, err := mail.ParseAddress(v)
		ok, want = err == nil && a.Address == v, "an email address, like name@example.com"
	case "uri":
		u, err := url.Parse(v)
		ok, want = err == nil && u.Scheme != "" && u.Host != "", "a whole web address, starting with https://"
	}
	if ok {
		return ""
	}
	return want
}

func propsOf(schema map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	ps, _ := schema["properties"].(map[string]any)
	for k, v := range ps {
		if p, ok := v.(map[string]any); ok {
			out[k] = p
		}
	}
	return out
}

// FormatProblems are the values that are not of their field's format,
// which the schema's check does not look at.
func FormatProblems(schema, input map[string]any) []string {
	var out []string
	props := propsOf(schema)
	for _, k := range slices.Sorted(maps.Keys(input)) {
		s, ok := input[k].(string)
		f, _ := props[k]["format"].(string)
		if ok && f != "" && s != "" {
			if want := badFormat(f, s); want != "" {
				out = append(out, "/"+k+": is not "+want)
			}
		}
	}
	return out
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	}
	return 0, false
}

func numberWords(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	whole, rest, frac := strings.Cut(s, ".")
	neg := strings.HasPrefix(whole, "-")
	whole = strings.TrimPrefix(whole, "-")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if neg {
		whole = "-" + whole
	}
	if frac {
		return whole + "." + rest
	}
	return whole
}

// Naira is an amount a person typed in naira, as it is read: ₦5,000.
func Naira(n float64) string { return invoicing.Naira(int64(math.Round(n * 100))) }

// inNaira reports whether a field is an amount of money.
func inNaira(p map[string]any) bool {
	x, _ := p["x-form"].(map[string]any)
	return x["unit"] == "naira"
}

func letters(n float64) string {
	if n == 1 {
		return "1 letter or number"
	}
	return numberWords(n) + " letters or numbers"
}

// InputWords say, field by field, what was filled in and does not fit; none
// for what is only missing, which the form shows by itself. problems are
// the checks' own words: when they found something no line here says, one
// line says that much.
func InputWords(schema, input map[string]any, problems []string) []string {
	if len(input) == 0 || len(problems) == 0 {
		return nil
	}
	props := propsOf(schema)
	var out []string
	unsaid := false
	for _, k := range slices.Sorted(maps.Keys(input)) {
		p, known := props[k]
		if !known {
			unsaid = unsaid || !strings.Contains(strings.Join(problems, " "), "missing")
			continue
		}
		title, _ := p["title"].(string)
		if w := wrongWith(p, input[k]); w != "" {
			out = append(out, cmp.Or(title, strings.ReplaceAll(k, "_", " "))+": "+w+".")
			continue
		}
		unsaid = unsaid || slices.ContainsFunc(problems, func(m string) bool { return strings.HasPrefix(m, "/"+k+":") })
	}
	if len(out) == 0 && unsaid {
		return []string{"Something here does not fit. Check what you filled in."}
	}
	return out
}

func wrongWith(p map[string]any, v any) string {
	limit := func(k string) (float64, bool) { return number(p[k]) }
	kind, _ := p["type"].(string)
	said := numberWords
	if inNaira(p) {
		said = Naira
	}
	switch kind {
	case "number", "integer":
		n, ok := number(v)
		if !ok {
			return "write a number"
		}
		if kind == "integer" && n != float64(int64(n)) {
			return "write a whole number"
		}
		if m, ok := limit("minimum"); ok && n < m {
			return "it must be " + said(m) + " or more"
		}
		if m, ok := limit("maximum"); ok && n > m {
			return "it must be " + said(m) + " or less"
		}
		if m, ok := limit("exclusiveMinimum"); ok && n <= m {
			return "it must be more than " + said(m)
		}
		if m, ok := limit("exclusiveMaximum"); ok && n >= m {
			return "it must be less than " + said(m)
		}
		if m, ok := limit("multipleOf"); ok && m > 0 {
			if q := n / m; q != float64(int64(q)) {
				return "it must be in steps of " + said(m)
			}
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return "choose yes or no"
		}
	case "string":
		s, ok := v.(string)
		if !ok {
			return "write it in words"
		}
		n := float64(utf8.RuneCountInString(s))
		if m, ok := limit("minLength"); ok && n < m {
			return "it needs at least " + letters(m)
		}
		if m, ok := limit("maxLength"); ok && n > m {
			return "it can have at most " + letters(m)
		}
		if f, _ := p["format"].(string); f != "" {
			if want := badFormat(f, s); want != "" {
				return "write " + want
			}
		}
		if re, _ := p["pattern"].(string); re != "" {
			if x, err := regexp.Compile(re); err == nil && !x.MatchString(s) {
				return "it is not written the way it should be"
			}
		}
	}
	if xs, ok := p["enum"].([]any); ok && !slices.ContainsFunc(xs, func(x any) bool { return fmt.Sprint(x) == fmt.Sprint(v) }) {
		return "choose one of the choices"
	}
	return ""
}

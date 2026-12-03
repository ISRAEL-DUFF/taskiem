package understanding

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Evaluation: a corpus of messages with the reading each must give
// (evals/understanding), scored per field by precision (of the values
// read, how many are right) and recall (of the values there, how many were
// read). The rules are held to Thresholds in go test; tools/aieval runs
// the same corpus through the model path too.

// Case is one message of the corpus.
type Case struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Want struct {
		Account    string `json:"account"`
		Bank       string `json:"bank"`
		Name       string `json:"name"`
		AmountKobo int64  `json:"amount_kobo"`
		// Purpose is what the payment is for, as written ("rent"): scored
		// only on the cases that give it ("" for a message that says none).
		Purpose *string `json:"purpose,omitempty"`
	} `json:"want"`
	Tags   []string `json:"tags"`
	Source string   `json:"source"`
	// Model is a recorded model answer, for the model path offline.
	Model json.RawMessage `json:"model,omitempty"`
}

// LoadCases reads a .jsonl corpus; lines starting with // are notes.
func LoadCases(path string) ([]Case, error) {
	f, err := os.Open(path) //nolint:gosec // a corpus the caller names
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []Case
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		var c Case
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		out = append(out, c)
	}
	return out, sc.Err()
}

// Fields are the fields scored. Purpose only on the cases that give it
// (Case.Scored).
var Fields = []string{"account_number", "bank", "name", "amount", "purpose"}

// Bar is a field's least precision and recall.
type Bar struct{ Precision, Recall float64 }

// Thresholds are what the rules must reach on the payments corpus: set
// from what they reach, a little under, so a change that makes reading
// worse fails.
var Thresholds = map[string]Bar{
	"account_number": {Precision: 1, Recall: 0.99},
	"bank":           {Precision: 0.99, Recall: 0.99},
	"name":           {Precision: 0.98, Recall: 0.97},
	"amount":         {Precision: 0.99, Recall: 0.99},
	"purpose":        {Precision: 0.9, Recall: 0.9},
}

// FieldScore counts one field's values.
type FieldScore struct {
	Right, Read, There int
}

// Precision is the share of values read that are right (1 with none read).
func (s FieldScore) Precision() float64 {
	if s.Read == 0 {
		return 1
	}
	return float64(s.Right) / float64(s.Read)
}

// Recall is the share of values there that were read right (1 with none).
func (s FieldScore) Recall() float64 {
	if s.There == 0 {
		return 1
	}
	return float64(s.Right) / float64(s.There)
}

// Miss is a field read wrong, or not read.
type Miss struct {
	ID, Field, Got, Want, Text string
}

// Scores are a corpus's results.
type Scores struct {
	Cases         int
	Fields        map[string]*FieldScore
	FalseAccounts int // messages with no account read as one
	Misses        []Miss
}

// Got is a reading's values as the corpus writes them.
func Got(r Reading) map[string]string {
	if !r.Found {
		return map[string]string{}
	}
	return map[string]string{"account_number": r.Get("account_number"), "bank": r.Get("bank"), "name": r.Get("name"), "amount": r.Get("amount"),
		"purpose": r.Get("purpose")}
}

// Want is a case's values as the corpus writes them.
func (c Case) Wanted() map[string]string {
	w := map[string]string{"account_number": c.Want.Account}
	if c.Want.Account != "" {
		w["bank"], w["name"] = c.Want.Bank, c.Want.Name
		if c.Want.AmountKobo > 0 {
			w["amount"] = strconv.FormatInt(c.Want.AmountKobo, 10)
		}
		if c.Want.Purpose != nil {
			w["purpose"] = *c.Want.Purpose
		}
	}
	return w
}

// Scored reports whether field f is scored on the case: every field, but
// what a payment is for only where the case says (Want.Purpose).
func (c Case) Scored(f string) bool {
	return f != "purpose" || c.Want.Purpose != nil
}

// same compares two values as people would: case and spacing aside.
func same(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}

// Score reads every case with read and scores the fields.
func Score(cases []Case, read func(Case) Reading) Scores {
	s := Scores{Fields: map[string]*FieldScore{}}
	for _, f := range Fields {
		s.Fields[f] = &FieldScore{}
	}
	for _, c := range cases {
		s.Cases++
		got, want := Got(read(c)), c.Wanted()
		if want["account_number"] == "" && got["account_number"] != "" {
			s.FalseAccounts++
		}
		for _, f := range Fields {
			if !c.Scored(f) {
				continue
			}
			g, w := got[f], want[f]
			fs := s.Fields[f]
			if g != "" {
				fs.Read++
			}
			if w != "" {
				fs.There++
			}
			if g != "" && same(g, w) {
				fs.Right++
			} else if g != "" || w != "" {
				s.Misses = append(s.Misses, Miss{c.ID, f, g, w, c.Text})
			}
		}
	}
	return s
}

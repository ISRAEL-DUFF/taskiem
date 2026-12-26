// Command voicesheet writes a sheet for a native speaker to check what
// voice knows of a language (docs/languages.md): the numbers, the words and
// what each is taken to mean, the sentences voice is tested on, and what
// Taskiem says back. It is a CSV, which a spreadsheet opens.
//
//	go run ./tools/voicesheet yo > yo.csv
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// means are the word lists' tags in plain words.
var means = map[string]string{ //nolint:gosec // words of three languages, no credential
	"sold": "I or we sold", "bought": "he, she or they bought (from me)", "i_bought": "I or we bought", "spent": "I or we spent; it cost me",
	"i_paid": "I or we paid, or gave", "paid": "he or she paid", "sent_me": "he or she sent or gave me money", "i_got": "I or we received",
	"got": "goods came in", "restocked": "add to the stock", "took": "he or she took goods", "owes_me": "he or she OWES ME (never: I owe)", "i_owe": "I or we OWE someone (never: owes me)",
	"spoilt": "spoilt, lost, broken or stolen", "left": "is left, remains", "counted": "I or we counted the stock", "not": "not: it did not happen", "not_paid": "has not paid yet",
	"will": "will, wants to: it has not happened yet", "if": "if", "nearly": "nearly, almost", "doubt": "may be a not, may be another word: Taskiem asks",
	"he": "he, she or it; or a not", "does": "the bare verb, which says neither yes nor no alone", "asks": "starts a question", "how_much": "how much; what", "how_many": "how many", "who": "who",
	"who_owes_me": "who owes me?", "whom_i_owe": "whom do I owe?", "price": "the price; how much is", "money_in": "money that came in",
	"each": "each, for one", "in_all": "in all, the total", "cash": "cash", "transfer": "a bank transfer", "pos": "a card machine (POS)", "credit": "on credit, not paid for", "money": "money", "debt": "a debt",
	"sales": "sales", "spending": "what was spent", "fees": "school fees", "to": "to (someone)", "for": "for (something)", "from": "from (someone)", "and": "and",
	"someone": "a customer, not named", "parent": "father of, mother of", "today": "today", "yesterday": "yesterday", "this_week": "this week", "this_month": "this month",
	"undo": "cancel the last thing", "hello": "a greeting or thanks: nothing to do", "filler": "a small word that changes nothing", "naira": "naira",
	"other": "makes it something else (sent to someone, last week): Taskiem asks", "back": "given back: goods are no longer sold, money is paid", "said": "he or she said that: only what they say",
	"half": "half of", "day": "a day of the week, or another day than today and yesterday: Taskiem asks",
}

func main() {
	if len(os.Args) != 2 || !slices.Contains([]string{"yo", "ha", "ig"}, os.Args[1]) {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/voicesheet yo|ha|ig > sheet.csv")
		os.Exit(2)
	}
	if err := sheet(".", os.Args[1], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func sheet(root, l string, to io.Writer) error {
	// The mark that tells a spreadsheet the letters are UTF-8.
	if _, err := io.WriteString(to, "\ufeff"); err != nil {
		return err
	}
	w := csv.NewWriter(to)
	row := func(part, words, meaning, doubt string) {
		_ = w.Write([]string{part, words, meaning, doubt, "", "", ""})
	}
	_ = w.Write([]string{"Part", "Words", "Taskiem takes it to mean", "What the writer was not sure of", "Right? (yes or no)", "How people really say it", "Other ways to say it"})

	var list struct {
		Numbers struct {
			Words map[string]int64    `json:"words"`
			Units map[string]int64    `json:"units"`
			Tens  map[string]int64    `json:"tens"`
			Parts map[string][]string `json:"parts"`
		} `json:"numbers"`
		Units  map[string][]string `json:"units"`
		Things map[string][]string `json:"things"`
		Words  map[string][]string `json:"words"`
	}
	b, err := os.ReadFile(filepath.Join(root, "engine/understanding/tongues/words", l+".json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &list); err != nil {
		return err
	}
	// The sentences first: they matter most, and show the words in use.
	for _, f := range []string{l + ".jsonl", "languages-more.jsonl"} {
		h, err := os.Open(filepath.Join(root, "evals/voice", f))
		if err != nil {
			return err
		}
		sc := bufio.NewScanner(h)
		for sc.Scan() {
			var c struct{ Language, Say, Means, Doubt string }
			if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
				_ = h.Close()
				return fmt.Errorf("%s: %w", f, err)
			}
			if c.Language == "" || c.Language == l {
				row("Sentence", c.Say, c.Means, c.Doubt)
			}
		}
		_ = h.Close()
		if err := sc.Err(); err != nil {
			return err
		}
	}
	byValue := func(m map[string]int64) []string {
		return slices.SortedFunc(maps.Keys(m), func(a, b string) int {
			if m[a] != m[b] {
				return int(m[a] - m[b])
			}
			return strings.Compare(a, b)
		})
	}
	for _, k := range byValue(list.Numbers.Words) {
		row("Number", k, strconv.FormatInt(list.Numbers.Words[k], 10), "")
	}
	for _, k := range slices.Sorted(maps.Keys(list.Numbers.Parts)) {
		row("Number", strings.Join(list.Numbers.Parts[k], " / "), k, "")
	}
	for _, k := range slices.Sorted(maps.Keys(list.Words)) {
		m := means[k]
		if m == "" {
			return fmt.Errorf("the tag %q has no meaning in plain words here", k)
		}
		for _, x := range list.Words[k] {
			row("Word", strings.TrimPrefix(x, "="), m, "")
		}
	}
	for _, g := range []struct {
		part string
		m    map[string][]string
	}{{"Measure", list.Units}, {"Thing", list.Things}} {
		for _, k := range slices.Sorted(maps.Keys(g.m)) {
			for _, x := range g.m[k] {
				row(g.part, x, k, "")
			}
		}
	}
	// What voice says back in the chat.
	type message struct{ Text string }
	read := func(l string) (map[string]message, error) {
		var c struct {
			Messages map[string]message `json:"messages"`
		}
		b, err := os.ReadFile(filepath.Join(root, "engine/lang/messages", l+".json"))
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(b, &c)
		return c.Messages, err
	}
	en, err := read("en")
	if err != nil {
		return err
	}
	there, err := read(l)
	if err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(en)) {
		if strings.HasPrefix(id, "voice.") {
			row("Taskiem says", there[id].Text, en[id].Text, "")
		}
	}
	w.Flush()
	return w.Error()
}

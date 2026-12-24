package invoicing

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Finding a customer by what is typed (docs/spec/app-finishing-touches.md,
// item 2): the picker's search and its "Did you mean…?". Names are
// compared folded (SearchForm), word by word in any order, a shorter or a
// longer form of a name ("Xenos" and "Xenos cloud technologies") and small
// typos found, so that one customer is not made two.

// Name scores, best first. A name scoring 0 is not a match.
const (
	scoreExact     = 100 // the name, as typed
	scoreStarts    = 90  // the name starts with what was typed (typing it)
	scoreWords     = 80  // every word typed starts a word of the name, in any order
	scoreShorter   = 70  // the name is a shorter form of what was typed ("Xenos" for "Xenos cloud tech")
	scoreHolds     = 60  // the name holds what was typed
	scoreTypos     = 50  // every word typed is a word of the name, but for a small typo
	scoreSomeWords = 30  // a long word typed is a word of the name (some of the rest differ)
)

// ScoreExact is NameScore for the name itself; ScoreSure for a name the
// words typed start, each a word of it ("ada" for Ada Obi): one such match
// may be taken where the name is read back before anything is done.
const (
	ScoreExact = scoreExact
	ScoreSure  = scoreWords
)

// NameScore says how well a customer's name matches what was typed: 0 for
// not at all, else one of the scores above.
func NameScore(typed, name string) int {
	q, n := SearchForm(typed), SearchForm(name)
	if q == "" || n == "" {
		return 0
	}
	if q == n {
		return scoreExact
	}
	if strings.HasPrefix(n, q) {
		return scoreStarts
	}
	qw, nw := strings.Fields(q), strings.Fields(n)
	if allStart(qw, nw) {
		return scoreWords
	}
	if allStart(nw, qw) {
		return scoreShorter
	}
	if strings.Contains(n, q) {
		return scoreHolds
	}
	if len(q) < 3 {
		return 0
	}
	near := 0
	long := false
	for _, a := range qw {
		for _, b := range nw {
			if closeWords(a, b) {
				near++
				long = long || len([]rune(a)) >= 4
				break
			}
		}
	}
	switch {
	case near == len(qw):
		return scoreTypos
	case long && near*2 >= len(qw):
		return scoreSomeWords
	}
	return 0
}

// allStart is every word of a starting a word of b, each its own.
func allStart(a, b []string) bool {
	if len(a) == 0 || len(a) > len(b) {
		return false
	}
	used := make([]bool, len(b))
	for _, x := range a {
		found := false
		for i, y := range b {
			if !used[i] && strings.HasPrefix(y, x) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// closeWords is a word typed and a word of a name the same but for a typo:
// one letter off in a word of 4 to 7 letters, two in a longer one; or the
// typed word a start of it with as few off.
func closeWords(typed, word string) bool {
	a, b := []rune(typed), []rune(word)
	allowed := 0
	switch {
	case len(a) >= 8:
		allowed = 2
	case len(a) >= 4:
		allowed = 1
	}
	if allowed == 0 {
		return string(a) == string(b)
	}
	if editDistance(a, b) <= allowed {
		return true
	}
	// Typing a longer word: compare with as much of it as was typed.
	if len(b) > len(a) && editDistance(a, b[:len(a)]) <= allowed {
		return true
	}
	return false
}

// editDistance counts the letters added, dropped, changed or swapped
// between a and b (Damerau-Levenshtein, the optimal-string-alignment form).
func editDistance(a, b []rune) int {
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(a)][len(b)]
}

// CustomerMatch is a customer found by what was typed: who they are, what
// they owe (as a Debtor; nothing when they owe nothing) and how well the
// name matched.
type CustomerMatch struct {
	Debtor
	Score int `json:"score"`
}

// CustomerSearch is what a search found: the matches, best first, and
// whether one is the name exactly (else the picker asks "Did you mean…?").
type CustomerSearch struct {
	Matches []CustomerMatch `json:"matches"`
	Exact   bool            `json:"exact"`
}

// searchLimit caps the matches a search answers.
const searchLimit = 8

// invoiceLookLimit caps the customers of invoices (not in the book) whose
// names one search opens, the most recent first.
const invoiceLookLimit = 300

// SearchCustomers finds the customers whose names match what was typed:
// the book's, and the customers of invoices sent or recorded that the book
// does not keep (a phone's or an email's), each once; best first,
// then those who owe the most.
func (s *Invoices) SearchCustomers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, typed string) (CustomerSearch, error) {
	if SearchForm(typed) == "" {
		return CustomerSearch{}, nil
	}
	type found struct {
		customer string
		score    int
		bookID   uuid.UUID
		cust     Customer
	}
	var hits []found
	// The book keeps a search form of each name: compared without opening.
	rows, err := tx.Query(ctx, `SELECT id, customer_id, search FROM invoice_customers WHERE tenant_id = $1 AND merged_into IS NULL`, tenant)
	if err != nil {
		return CustomerSearch{}, err
	}
	type bookRow struct {
		id               uuid.UUID
		customer, search string
	}
	book, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (bookRow, error) {
		var x bookRow
		return x, r.Scan(&x.id, &x.customer, &x.search)
	})
	if err != nil {
		return CustomerSearch{}, err
	}
	inBook := make(map[string]bool, len(book))
	for _, b := range book {
		inBook[b.customer] = true
		if sc := NameScore(typed, b.search); sc > 0 {
			hits = append(hits, found{customer: b.customer, score: sc, bookID: b.id})
		}
	}
	// The customers of invoices the book doesn't keep: their names are
	// opened to be compared, never kept in a searchable form.
	others, err := s.invoiceCustomers(ctx, tx, tenant)
	if err != nil {
		return CustomerSearch{}, err
	}
	for _, o := range others {
		if inBook[o.customer] {
			continue
		}
		if sc := NameScore(typed, o.cust.Name); sc > 0 {
			hits = append(hits, found{customer: o.customer, score: sc, cust: o.cust})
		}
	}
	if len(hits) == 0 {
		return CustomerSearch{Matches: []CustomerMatch{}}, nil
	}
	ids := make([]string, 0, len(hits))
	for _, h := range hits {
		ids = append(ids, h.customer)
	}
	owing, err := s.owingOf(ctx, tx, tenant, ids)
	if err != nil {
		return CustomerSearch{}, err
	}
	records, err := s.bookRecords(ctx, tx, tenant, ids)
	if err != nil {
		return CustomerSearch{}, err
	}
	out := CustomerSearch{Matches: make([]CustomerMatch, 0, len(hits))}
	for _, h := range hits {
		m := CustomerMatch{Debtor: owing[h.customer], Score: h.score}
		m.CustomerID = h.customer
		if b, ok := records[h.customer]; ok {
			m.Name, m.Phone, m.Email, m.Book = b.Name, b.Phone, b.Email, b.Key
		} else {
			m.Name, m.Phone, m.Email = strings.Join(strings.Fields(h.cust.Name), " "), h.cust.Phone, h.cust.Email
		}
		if m.CreditKobo, err = CreditOf(ctx, tx, tenant, h.customer); err != nil {
			return CustomerSearch{}, err
		}
		out.Exact = out.Exact || h.score == scoreExact
		out.Matches = append(out.Matches, m)
	}
	slices.SortStableFunc(out.Matches, func(a, b CustomerMatch) int {
		switch {
		case a.Score != b.Score:
			return b.Score - a.Score
		case a.OwedKobo != b.OwedKobo:
			if a.OwedKobo > b.OwedKobo {
				return -1
			}
			return 1
		}
		return strings.Compare(SearchForm(a.Name), SearchForm(b.Name))
	})
	if len(out.Matches) > searchLimit {
		out.Matches = out.Matches[:searchLimit]
	}
	return out, nil
}

// CustomerNames are the names of the business's customers, at most
// limit: the book's first, the most recent first (in their search form, as
// kept); then, while there is room, those of invoices sent to a phone or an
// email the book does not keep, those who owe first, then the most recent
// (opened, never stored in a searchable form). The chat knows them by name
// ("invoice ispend 1500", chat-understanding-plan.md). Each read is capped
// by what is left of limit, so a large book costs no more than limit rows
// and at most limit names opened.
func (s *Invoices) CustomerNames(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]string, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `SELECT search FROM invoice_customers WHERE tenant_id = $1 AND search <> '' AND search <> '(erased)'
		AND merged_into IS NULL ORDER BY created_at DESC LIMIT $2`, tenant, limit)
	if err != nil {
		return nil, err
	}
	book, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	add := func(n string) {
		n = strings.Join(strings.Fields(n), " ")
		if k := SearchForm(n); n != "" && !seen[k] && len(out) < limit {
			seen[k] = true
			out = append(out, n)
		}
	}
	for _, n := range book {
		add(n)
	}
	if len(out) >= limit {
		return out, nil
	}
	rows, err = tx.Query(ctx, `WITH last AS (
		SELECT DISTINCT ON (customer_id) customer_id, customer, COALESCE(sent_at, recorded_at, created_at) AS at FROM customer_invoices
		WHERE tenant_id = $1 AND status NOT IN ('draft', 'void') AND customer_id NOT LIKE 'key:%'
		-- An invoice a merge moved keeps the name it was sent with: the
		-- one merged away, not a name of the customer it now counts as.
		AND id NOT IN (SELECT (inv->>'id')::uuid FROM customer_merges m, jsonb_array_elements(m.moved->'invoices') inv
			WHERE m.tenant_id = $1 AND m.undone_at IS NULL)
		ORDER BY customer_id, COALESCE(sent_at, recorded_at, created_at) DESC, id),
	owes AS (SELECT DISTINCT customer_id FROM customer_invoices WHERE tenant_id = $1 AND status IN `+openStatuses+`)
	SELECT last.customer FROM last LEFT JOIN owes o ON o.customer_id = last.customer_id
	WHERE NOT EXISTS (SELECT 1 FROM invoice_customers b WHERE b.tenant_id = $1 AND b.customer_id = last.customer_id AND b.merged_into IS NULL)
	ORDER BY o.customer_id IS NOT NULL DESC, last.at DESC, last.customer_id LIMIT $2`, tenant, limit-len(out))
	if err != nil {
		return nil, err
	}
	sealed, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return nil, err
	}
	for _, env := range sealed {
		v, err := s.openSealed(ctx, tx, tenant, env)
		if err != nil {
			return nil, err
		}
		raw, _ := json.Marshal(v)
		var c Customer
		if v != nil && json.Unmarshal(raw, &c) == nil {
			add(c.Name)
		}
	}
	return out, nil
}

type invoiceCustomer struct {
	customer string
	cust     Customer
}

// invoiceCustomers opens the customers of invoices sent or recorded (not
// drafts or void ones), each once with their latest invoice's name, the
// most recent first: every one who still owes, and of the rest at most
// invoiceLookLimit. A key's customer (a school's student, a linked
// business) is who their key says, not a customer of the debt book, and
// is left out; the book's own are searched from the book.
func (s *Invoices) invoiceCustomers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]invoiceCustomer, error) {
	// Everyone who still owes, however long ago they were invoiced; of
	// the rest, the most recent invoiceLookLimit.
	rows, err := tx.Query(ctx, `WITH last AS (
		SELECT DISTINCT ON (customer_id) customer_id, customer, COALESCE(sent_at, recorded_at, created_at) AS at FROM customer_invoices
		WHERE tenant_id = $1 AND status NOT IN ('draft', 'void') AND customer_id NOT LIKE 'key:%'
		ORDER BY customer_id, COALESCE(sent_at, recorded_at, created_at) DESC, id),
	owes AS (SELECT DISTINCT customer_id FROM customer_invoices WHERE tenant_id = $1 AND status IN `+openStatuses+`),
	ranked AS (SELECT last.customer_id, last.customer, last.at, o.customer_id IS NOT NULL AS owing,
		row_number() OVER (ORDER BY last.at DESC, last.customer_id) AS n
		FROM last LEFT JOIN owes o ON o.customer_id = last.customer_id)
	SELECT customer_id, customer FROM ranked WHERE owing OR n <= $2 ORDER BY at DESC, customer_id`, tenant, invoiceLookLimit)
	if err != nil {
		return nil, err
	}
	type sealed struct {
		customer string
		env      []byte
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (sealed, error) {
		var x sealed
		return x, r.Scan(&x.customer, &x.env)
	})
	if err != nil {
		return nil, err
	}
	out := make([]invoiceCustomer, 0, len(got))
	for _, x := range got {
		v, err := s.openSealed(ctx, tx, tenant, x.env)
		if err != nil {
			return nil, err
		}
		raw, _ := json.Marshal(v)
		var c Customer
		if v == nil || json.Unmarshal(raw, &c) != nil || strings.TrimSpace(c.Name) == "" {
			continue
		}
		out = append(out, invoiceCustomer{customer: x.customer, cust: c})
	}
	return out, nil
}

// owingOf is what each of the customers given owes, as on the list
// (Debtors): those who owe nothing are not in the answer.
func (s *Invoices) owingOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customerIDs []string) (map[string]Debtor, error) {
	rows, err := tx.Query(ctx, `SELECT customer_id, sum(total_kobo - paid_kobo)::bigint, count(*)::int, COALESCE(to_char((array_agg(due_on ORDER BY due_on NULLS LAST, due_time NULLS LAST))[1], 'YYYY-MM-DD'), ''),
		COALESCE(to_char((array_agg(due_time ORDER BY due_on NULLS LAST, due_time NULLS LAST))[1], 'HH24:MI'), '')
		FROM customer_invoices WHERE tenant_id = $1 AND customer_id = ANY ($2) AND status IN `+openStatuses+`
		GROUP BY customer_id HAVING sum(total_kobo - paid_kobo) > 0`, tenant, customerIDs)
	if err != nil {
		return nil, err
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Debtor, error) {
		var d Debtor
		return d, r.Scan(&d.CustomerID, &d.OwedKobo, &d.Open, &d.OldestDue, &d.OldestTime)
	})
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make(map[string]Debtor, len(got))
	for _, d := range got {
		d.lateBy(now)
		out[d.CustomerID] = d
	}
	return out, nil
}

// MergeSuggestion is two customers who may be one, to put to the owner
// ("Xenos and Xenos cloud technologies may be the same customer"): why,
// "name", "phone" or "email".
type MergeSuggestion struct {
	A   Debtor `json:"a"`
	B   Debtor `json:"b"`
	Why string `json:"why"`
}

// mergeSuggestLimit caps the suggestions one list carries.
const mergeSuggestLimit = 3

// minMergeName is the fewest letters of the shorter name for names alone
// to suggest a merge: "Ada" and "Ada Obi" may well be two people.
const minMergeName = 4

// SuggestMerges finds customers on a list who may be one: the same phone
// or email, or a name that is the other's, a start of it or a shorter form
// of it; at most mergeSuggestLimit, in the list's order.
func SuggestMerges(list []Debtor) []MergeSuggestion {
	var out []MergeSuggestion
	for i := 0; i < len(list) && len(out) < mergeSuggestLimit; i++ {
		for j := i + 1; j < len(list) && len(out) < mergeSuggestLimit; j++ {
			a, b := list[i], list[j]
			// Only customers a merge takes (MergeCustomers): never a
			// student or a linked business.
			if a.CustomerID == b.CustomerID || !mergeable(a.CustomerID) || !mergeable(b.CustomerID) {
				continue
			}
			if why := sameCustomer(a, b); why != "" {
				out = append(out, MergeSuggestion{A: a, B: b, Why: why})
			}
		}
	}
	return out
}

func sameCustomer(a, b Debtor) string {
	switch {
	case a.Phone != "" && a.Phone == b.Phone:
		return "phone"
	case a.Email != "" && strings.EqualFold(a.Email, b.Email):
		return "email"
	}
	short, long := SearchForm(a.Name), SearchForm(b.Name)
	if len([]rune(short)) > len([]rune(long)) {
		short, long = long, short
	}
	if len([]rune(short)) < minMergeName {
		return ""
	}
	if sc := NameScore(short, long); sc >= scoreWords {
		return "name"
	}
	return ""
}

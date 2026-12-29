package moneylog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// Pairing a statement line with a transfer entered by hand (decision
// 0060; docs/spec/no-sheet-needed.md §6.4, R5e; migration 00275). A
// transfer a person said went into an account Taskiem does not read
// ("Ada paid 2,000 transfer" into gtbank/shop) is entered at once, kind
// statement and source entered, under that account's channel. The bank's
// statement of that account carries the same money later, and is the
// record of it (an expense written down on that account, and the money out
// its statement shows, are one too): a line on that channel of the same amount and
// within PairDays of the entry is recorded correcting it (one movement,
// counted once, and never matched again), when exactly one entry fits.
// When several fit, or one alone of another amount near one line alone,
// the line waits (money_statement_waiting), out of the log, for a person
// to say Same money or Different money (Decide). So does money out of the
// amount of an expense written down as cash, the form's own choice when
// no account is named. A line paired or decided wrongly is asked about
// again (AskAgainTx). An entry no statement confirms stays as the
// person's word.

// PairDays is how far apart, in Lagos days, a statement line and the
// transfer entered by hand it confirms may be.
const PairDays = 3

// ErrNoWaiting is a waiting line that does not exist or was decided.
var ErrNoWaiting = errors.New("moneylog: no such line waiting")

// linePlan is what an import does with one line.
type linePlan struct {
	skip     bool        // in the log already, or waiting, or twice in the file
	confirms uuid.UUID   // the entry it is recorded as the bank's confirmation of
	ask      []uuid.UUID // the entries a person picks from
}

// pair plans each line of an import: skipped, paired, asked about, or
// (the zero plan) recorded as money of its own.
func (l *Log) pair(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel string, entries []Entry) ([]linePlan, error) {
	plans := make([]linePlan, len(entries))
	seen := map[string]bool{}
	times := map[string]int{}
	taken := map[uuid.UUID]bool{} // paired or asked about in this import
	var plain []int
	for i, e := range entries {
		// A bank with no references writes two payments of a day, of one
		// amount and in the same words, as two lines alike: the second is
		// money of its own, and skipped when the same days come again.
		base := e.Key()
		if times[base]++; e.words && times[base] > 1 {
			base = fmt.Sprintf("%s|line%d", base, times[base])
		}
		key, exists, err := freeKey(ctx, tx, tenant, base)
		if err != nil {
			return nil, err
		}
		entries[i].key = key
		if exists || seen[key] {
			plans[i].skip = true
			continue
		}
		seen[key] = true
		if e.AmountKobo == nil || e.OccurredAt == nil {
			continue
		}
		same, err := entered(ctx, tx, tenant, e.Direction, channel, *e.OccurredAt, e.AmountKobo, taken)
		if err != nil {
			return nil, err
		}
		ask := false
		if e.Direction == "out" && len(same) == 0 {
			// Written down as cash, and of this amount: a person says.
			if same, err = entered(ctx, tx, tenant, "out", "cash", *e.OccurredAt, e.AmountKobo, taken); err != nil {
				return nil, err
			}
			ask = true
		}
		switch {
		case len(same) == 0 && e.Direction == "in":
			plain = append(plain, i)
		case len(same) == 0:
		case len(same) == 1 && !ask:
			plans[i].confirms = same[0]
			taken[same[0]] = true
		default:
			plans[i].ask = same
			for _, id := range same {
				taken[id] = true
			}
		}
	}
	// One line alone near one entry alone, of another amount: asked about.
	near := map[uuid.UUID][]int{}
	lineNear := map[int][]uuid.UUID{}
	for _, i := range plain {
		e := entries[i]
		list, err := entered(ctx, tx, tenant, "in", channel, *e.OccurredAt, nil, taken)
		if err != nil {
			return nil, err
		}
		lineNear[i] = list
		for _, id := range list {
			near[id] = append(near[id], i)
		}
	}
	for _, i := range plain {
		if list := lineNear[i]; len(list) == 1 && len(near[list[0]]) == 1 {
			plans[i].ask = list
		}
	}
	return plans, nil
}

// freeKey is the key a line is recorded under: its own, or, when the same
// line was in the log and was taken out (UndoEnteredTx, UndoUploadTx), a
// key of its own again, so the right file can follow a wrong one. taken:
// the line is in the log, or waits (again: AskAgainTx).
func freeKey(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, base string) (key string, taken bool, err error) {
	for n := 0; ; n++ {
		if key = base; n > 0 {
			key = fmt.Sprintf("%s|again%d", base, n)
		}
		var found, out bool
		if err := tx.QueryRow(ctx, `SELECT count(*) > 0, COALESCE(bool_and(x.out), false) FROM (
				SELECT EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = e.id AND c.status = 'reversed' AND c.source = 'entered') AS out
				  FROM money_entries e WHERE e.tenant_id = $1 AND (e.entry_key = $2 OR starts_with(e.entry_key, $2 || '|asked') AND e.corrects IS NULL)
				UNION ALL
				SELECT w.decision IS NOT DISTINCT FROM 'removed' OR w.entry_id IS NOT NULL AS out FROM money_statement_waiting w
				 WHERE w.tenant_id = $1 AND (w.entry_key = $2 OR starts_with(w.entry_key, $2 || '|asked'))) x`,
			tenant, key).Scan(&found, &out); err != nil || !found || !out {
			return key, found, err
		}
	}
}

// asEntered is whether money a person entered (e) stands as they wrote it:
// nothing came after it, or a statement line that confirmed it was found
// to be other money (AskAgainTx).
const asEntered = `COALESCE((SELECT c.source = 'entered' AND c.status = 'settled' FROM money_entries c WHERE c.tenant_id = e.tenant_id AND c.corrects = e.id
	ORDER BY c.recorded_at DESC, c.id DESC LIMIT 1), true)`

// entered lists the transfers (money in) or expenses (out) entered by hand
// on channel within PairDays of when, of amount when given, that no
// statement line confirms and no waiting line names, leaving out those in
// taken.
func entered(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, direction, channel string, when time.Time, amount *int64, taken map[uuid.UUID]bool) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT e.id FROM money_entries e
		WHERE e.tenant_id = $1 AND e.channel = $2 AND e.direction = $6 AND e.kind = CASE $6 WHEN 'in' THEN 'statement' ELSE 'expense' END AND e.source = 'entered' AND e.status = 'settled'
		  AND e.corrects IS NULL AND ($3::bigint IS NULL OR e.amount_kobo = $3)
		  AND abs((COALESCE(e.occurred_at, e.recorded_at) AT TIME ZONE 'Africa/Lagos')::date - ($4::timestamptz AT TIME ZONE 'Africa/Lagos')::date) <= $5
		  AND `+asEntered+`
		  AND NOT EXISTS (SELECT 1 FROM money_statement_waiting w WHERE w.tenant_id = $1 AND w.decision IS NULL AND e.id = ANY (w.candidates))
		ORDER BY COALESCE(e.occurred_at, e.recorded_at), e.id LIMIT 20`, tenant, channel, amount, when, PairDays, direction)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	out := ids[:0]
	for _, id := range ids {
		if !taken[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

// confirm records a statement line as the bank's confirmation of an entry
// entered by hand: correcting it, and matched already, since the entry
// was counted when it was entered.
func (l *Log) confirm(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, e *Entry, entry uuid.UUID) error {
	e.Corrects = &entry
	if e.Direction == "out" {
		// The expense stays one, under its label and in the person's own
		// words, now on the bank's account.
		e.key, e.Kind = e.Key(), "expense"
		e.Note, e.Description = clip("On the statement: "+e.Description, 300), ""
	}
	id, fresh, err := l.RecordTx(ctx, tx, tenant, *e)
	if err != nil || !fresh {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, considered_at) VALUES ($1, $2, 'matched', $3) ON CONFLICT (entry_id) DO NOTHING`,
		id, tenant, l.now())
	return err
}

// waitLine is a waiting line's own words, kept until it is decided.
type waitLine struct {
	OccurredAt  time.Time `json:"occurred_at"`
	Direction   string    `json:"direction,omitempty"` // out; "" is in
	AmountKobo  int64     `json:"amount_kobo"`
	Reference   string    `json:"reference"`
	Description string    `json:"description,omitempty"`
}

func (w waitLine) direction() string {
	if w.Direction == "" {
		return "in"
	}
	return w.Direction
}

// wait keeps a line for a person to decide, once.
func (l *Log) wait(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel, by string, e Entry, candidates []uuid.UUID) error {
	raw, _ := json.Marshal(waitLine{OccurredAt: *e.OccurredAt, Direction: e.Direction, AmountKobo: *e.AmountKobo, Reference: e.Reference, Description: clip(e.Description, 300)})
	_, err := tx.Exec(ctx, `INSERT INTO money_statement_waiting (id, tenant_id, channel, entry_key, line, candidates, uploaded_by, upload_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id, entry_key) DO NOTHING`, uuid.New(), tenant, channel, e.Key(), raw, candidates, by, e.UploadID)
	return err
}

// Candidate is a transfer entered by hand a waiting line may confirm.
type Candidate struct {
	EntryID     uuid.UUID `json:"entry_id"`
	AmountKobo  int64     `json:"amount_kobo"`
	OccurredAt  time.Time `json:"occurred_at"`
	Description string    `json:"description,omitempty"`
	EnteredBy   string    `json:"entered_by,omitempty"`
	Channel     string    `json:"channel,omitempty"`
}

// Waiting is a statement line that waits for a person: is it the money a
// transfer entered by hand already counts (Same money), or money of its
// own (Different money)?
type Waiting struct {
	ID          uuid.UUID   `json:"id"`
	Channel     string      `json:"channel"`
	Direction   string      `json:"direction"`
	OccurredAt  time.Time   `json:"occurred_at"`
	AmountKobo  int64       `json:"amount_kobo"`
	Description string      `json:"description,omitempty"`
	Candidates  []Candidate `json:"candidates"`
	CreatedAt   time.Time   `json:"created_at"`
}

// WaitingLines lists the lines waiting for a person, by upload, then by
// the line's date.
func WaitingLines(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Waiting, error) {
	rows, err := tx.Query(ctx, `SELECT id, channel, line, candidates, created_at FROM money_statement_waiting
		WHERE tenant_id = $1 AND decision IS NULL ORDER BY created_at, (line->>'occurred_at')::timestamptz, id LIMIT $2`, tenant, limit)
	if err != nil {
		return nil, err
	}
	type raw struct {
		w     Waiting
		line  waitLine
		cands []uuid.UUID
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var x raw
		var line []byte
		err := r.Scan(&x.w.ID, &x.w.Channel, &line, &x.cands, &x.w.CreatedAt)
		_ = json.Unmarshal(line, &x.line)
		return x, err
	})
	if err != nil {
		return nil, err
	}
	out := make([]Waiting, 0, len(list))
	for _, x := range list {
		w := x.w
		w.OccurredAt, w.AmountKobo, w.Description, w.Direction = x.line.OccurredAt, x.line.AmountKobo, x.line.Description, x.line.direction()
		rows, err := tx.Query(ctx, `SELECT id, COALESCE(amount_kobo, 0), COALESCE(occurred_at, recorded_at), COALESCE(description, ''), COALESCE(entered_by, ''), channel
			FROM money_entries WHERE tenant_id = $1 AND id = ANY ($2) ORDER BY COALESCE(occurred_at, recorded_at), id`, tenant, x.cands)
		if err != nil {
			return nil, err
		}
		if w.Candidates, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Candidate, error) {
			var c Candidate
			return c, r.Scan(&c.EntryID, &c.AmountKobo, &c.OccurredAt, &c.Description, &c.EnteredBy, &c.Channel)
		}); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, nil
}

// Decide records a waiting line: with same, as the bank's confirmation of
// entry (one of its candidates, not confirmed by another line since);
// without, as money of its own, which matching then looks at. It answers
// the line's entry in the log.
func (l *Log) Decide(ctx context.Context, tenant, id uuid.UUID, same bool, entry uuid.UUID, by string) (uuid.UUID, error) {
	var out uuid.UUID
	err := db.InTenantTx(ctx, l.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var channel, key string
		var raw []byte
		var cands []uuid.UUID
		var upload *uuid.UUID
		err := tx.QueryRow(ctx, `SELECT channel, entry_key, line, candidates, upload_id FROM money_statement_waiting WHERE tenant_id = $1 AND id = $2 AND decision IS NULL FOR UPDATE`,
			tenant, id).Scan(&channel, &key, &raw, &cands, &upload)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoWaiting
		}
		if err != nil {
			return err
		}
		var line waitLine
		if err := json.Unmarshal(raw, &line); err != nil {
			return err
		}
		amount, when := line.AmountKobo, line.OccurredAt
		e := Entry{Direction: line.direction(), Kind: "statement", Status: "settled", Channel: channel, Reference: line.Reference, AmountKobo: &amount,
			OccurredAt: &when, Source: "upload", Description: line.Description, EnteredBy: by, UploadID: upload, key: key}
		decision := "different"
		if same {
			decision = "same"
			ok := false
			for _, c := range cands {
				ok = ok || c == entry
			}
			if !ok {
				return fmt.Errorf("%w: that transfer is not one this line may be", ErrInvalid)
			}
			var confirmed bool
			if err := tx.QueryRow(ctx, `SELECT NOT `+asEntered+` FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2`, tenant, entry).Scan(&confirmed); err != nil {
				return err
			}
			if confirmed {
				return fmt.Errorf("%w: another statement line already confirms that transfer", ErrInvalid)
			}
			if err := l.confirm(ctx, tx, tenant, &e, entry); err != nil {
				return err
			}
		} else if _, _, err := l.RecordTx(ctx, tx, tenant, e); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT id FROM money_entries WHERE tenant_id = $1 AND entry_key = $2`, tenant, key).Scan(&out); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE money_statement_waiting SET decision = $3, entry_id = $4, decided_by = $5, decided_at = $6 WHERE tenant_id = $1 AND id = $2`,
			tenant, id, decision, out, by, l.now())
		return err
	})
	return out, err
}

// askedSQL is whether money (e, a movement's first entry) was decided by a
// statement line that may be asked about again (AskAgainTx): money a
// person entered that a line now confirms, or a line someone said was
// money of its own ($1 the tenant).
const askedSQL = `e.corrects IS NULL AND (
	e.source = 'entered' AND COALESCE((SELECT c.source = 'upload' AND c.status = 'settled' FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = e.id
	  ORDER BY c.recorded_at DESC, c.id DESC LIMIT 1), false)
	OR EXISTS (SELECT 1 FROM money_statement_waiting w WHERE w.tenant_id = $1 AND w.entry_id = e.id AND w.decision = 'different') AND ` + removableSQL + `)`

// Asked reports whether AskAgainTx takes the entry.
func Asked(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (ok bool, err error) {
	err = tx.QueryRow(ctx, `SELECT COALESCE((SELECT `+askedSQL+` FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2), false)`, tenant, entry).Scan(&ok)
	return ok, err
}

// AskAgainTx takes back what was decided about a statement line, by a
// person or by Taskiem: the line waits again for Same money or Different
// money (Decide). entry is the money the line was said to be, which stands
// again as it was written down, or the line itself, said to be money of
// its own, which is taken out (unsay as in RemoveTx). Refused
// (ErrNotUndoable) for any other money, and for a line of its own that
// counts for something.
func (l *Log) AskAgainTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string, unsay func(entry uuid.UUID) error) error {
	if err := LockEntry(ctx, tx, entry); err != nil {
		return err
	}
	ok, err := Asked(ctx, tx, tenant, entry)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: no statement line was matched to that money, or it counts for an invoice, an order or a sale; undo that first", ErrNotUndoable)
	}
	// The line, and what it was matched to.
	type written struct {
		id        uuid.UUID
		e         Entry
		note, key string
	}
	read := func(where string) (w written, err error) {
		err = tx.QueryRow(ctx, `SELECT e.id, e.direction, e.kind, e.amount_kobo, e.channel, e.reference, COALESCE(e.occurred_at, e.recorded_at), COALESCE(e.description, ''),
				COALESCE(e.vendor, ''), COALESCE(e.category, ''), e.label_id, e.upload_id, COALESCE(e.note, ''), e.entry_key
			FROM money_entries e WHERE e.tenant_id = $1 AND `+where+` ORDER BY e.recorded_at DESC, e.id DESC LIMIT 1`, tenant, entry).
			Scan(&w.id, &w.e.Direction, &w.e.Kind, &w.e.AmountKobo, &w.e.Channel, &w.e.Reference, &w.e.OccurredAt, &w.e.Description,
				&w.e.Vendor, &w.e.Category, &w.e.LabelID, &w.e.UploadID, &w.note, &w.key)
		return w, err
	}
	was, err := read(`e.id = $2`)
	if err != nil {
		return err
	}
	line, err := read(`e.corrects = $2 AND e.source = 'upload' AND e.entry_key NOT LIKE '%|label%'`)
	paired := err == nil
	if errors.Is(err, pgx.ErrNoRows) {
		line, err = was, nil
	}
	if err != nil {
		return err
	}
	if paired {
		if line.e.Direction == "out" && line.e.Description == "" {
			line.e.Description = strings.TrimPrefix(line.note, "On the statement: ")
		}
		back := was.e
		back.Status, back.Source, back.EnteredBy, back.Corrects = "settled", "entered", by, &entry
		back.Note, back.key = "A statement line was other money", line.key+"|other"
		id, _, err := l.RecordTx(ctx, tx, tenant, back)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, considered_at) VALUES ($1, $2, 'matched', $3) ON CONFLICT (entry_id) DO NOTHING`,
			id, tenant, l.now()); err != nil {
			return err
		}
	} else if err := l.RemoveTx(ctx, tx, tenant, entry, by, unsay); err != nil {
		return err
	}
	// What it may be: the money it was matched to, and any of its amount.
	may := []uuid.UUID{}
	if paired {
		may = append(may, entry)
	}
	taken := map[uuid.UUID]bool{entry: true}
	channels := []string{line.e.Channel}
	if line.e.Direction == "out" {
		channels = append(channels, "cash")
	}
	for _, c := range channels {
		more, err := entered(ctx, tx, tenant, line.e.Direction, c, *line.e.OccurredAt, line.e.AmountKobo, taken)
		if err != nil {
			return err
		}
		may = append(may, more...)
	}
	if !paired {
		// Those it was asked about, that still stand as written.
		rows, err := tx.Query(ctx, `SELECT e.id FROM money_entries e WHERE e.tenant_id = $1 AND `+asEntered+`
			AND e.id IN (SELECT unnest(w.candidates) FROM money_statement_waiting w WHERE w.tenant_id = $1 AND w.entry_id = $2)
			AND NOT e.id = ANY ($3) ORDER BY e.id`, tenant, entry, may)
		if err != nil {
			return err
		}
		more, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		may = append(may, more...)
	}
	if len(may) == 0 {
		return fmt.Errorf("%w: the money it may be the same as is no longer as it was written down", ErrNotUndoable)
	}
	if len(may) > 20 {
		may = may[:20]
	}
	again := line.e
	for n := 1; ; n++ {
		again.key = fmt.Sprintf("%s|asked%d", line.key, n)
		var there bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_statement_waiting WHERE tenant_id = $1 AND entry_key = $2)`, tenant, again.key).Scan(&there); err != nil {
			return err
		}
		if !there {
			break
		}
	}
	return l.wait(ctx, tx, tenant, again.Channel, by, again, may)
}

// CanLabel reports whether LabelTx takes the money (movement, its first
// entry): an expense a person wrote down, that counts.
func CanLabel(ctx context.Context, tx pgx.Tx, tenant, movement uuid.UUID) (ok bool, err error) {
	err = tx.QueryRow(ctx, `SELECT COALESCE((SELECT e.kind = 'expense' AND e.status = 'settled' AND EXISTS (SELECT 1 FROM money_entries f WHERE f.id = $2 AND starts_with(f.reference, 'entered:'))
		FROM money_entries e WHERE e.tenant_id = $1 AND COALESCE(e.corrects, e.id) = $2 ORDER BY e.recorded_at DESC, e.id DESC LIMIT 1), false)`, tenant, movement).Scan(&ok)
	return ok, err
}

// LabelTx gives an expense its label, or another: a later entry of the
// same movement, as its last one was but for the label, so the log keeps
// both. entry is any entry of it. Refused (ErrNotUndoable) for money that is
// not an expense, and for one that no longer counts.
func (l *Log) LabelTx(ctx context.Context, tx pgx.Tx, tenant, entry, label uuid.UUID, name, by string) error {
	var movement uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT COALESCE(corrects, id) FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, entry).Scan(&movement); err != nil {
		return err
	}
	if err := LockEntry(ctx, tx, movement); err != nil {
		return err
	}
	var e Entry
	var key, first string
	var had *uuid.UUID
	var n int
	if err := tx.QueryRow(ctx, `SELECT e.direction, e.kind, e.status, COALESCE(e.amount_kobo, f.amount_kobo), e.channel, e.reference, COALESCE(e.occurred_at, f.occurred_at, f.recorded_at),
			COALESCE(e.description, ''), COALESCE(e.vendor, ''), COALESCE(e.note, ''), e.source, COALESCE(e.entered_by, ''), e.label_id, e.upload_id, f.entry_key, f.reference,
			(SELECT count(*) FROM money_entries c WHERE c.tenant_id = $1 AND c.corrects = $2)::int
		FROM money_entries e JOIN money_entries f ON f.tenant_id = $1 AND f.id = $2
		WHERE e.tenant_id = $1 AND COALESCE(e.corrects, e.id) = $2 ORDER BY e.recorded_at DESC, e.id DESC LIMIT 1`, tenant, movement).
		Scan(&e.Direction, &e.Kind, &e.Status, &e.AmountKobo, &e.Channel, &e.Reference, &e.OccurredAt, &e.Description, &e.Vendor, &e.Note, &e.Source, &e.EnteredBy,
			&had, &e.UploadID, &key, &first, &n); err != nil {
		return err
	}
	if e.Kind == "expense" && !strings.HasPrefix(first, "entered:") {
		return fmt.Errorf("%w: this expense came with what was bought, so its labels are those of the order's lines", ErrNotUndoable)
	}
	if e.Kind != "expense" {
		return fmt.Errorf("%w: only an expense takes a label", ErrNotUndoable)
	}
	if e.Status != "settled" {
		return fmt.Errorf("%w: this expense was taken out, so it has no label", ErrNotUndoable)
	}
	if had != nil && *had == label {
		return nil
	}
	e.LabelID, e.Category, e.Corrects = &label, name, &movement
	e.key = fmt.Sprintf("%s|label%d", key, n+1)
	_, _, err := l.RecordTx(ctx, tx, tenant, e)
	return err
}

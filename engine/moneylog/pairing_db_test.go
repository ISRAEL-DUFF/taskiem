package moneylog_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/moneylog"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// A statement line confirms a transfer entered by hand (decision 0060,
// R5e): the one entry of the same amount on the same account within
// three days pairs at once, counted once and never matched again; two
// such entries, or one of another amount near one line alone, wait for a
// person, out of the log and not imported twice; Same money and Different
// money record the line; lines far off or on another account are money of
// their own.
func TestStatementPairsEnteredTransfers(t *testing.T) {
	e := rt.New(t)
	log := &moneylog.Log{Pool: e.DB.App, PII: e.Vault}
	lagos, _ := time.LoadLocation("Africa/Lagos")
	day := func(d int) *time.Time {
		t := time.Date(2026, 10, d, 12, 0, 0, 0, lagos)
		return &t
	}
	enter := func(ref string, kobo int64, d int) uuid.UUID {
		t.Helper()
		id, _, err := log.Record(ctx, e.Tenant, moneylog.Entry{Direction: "in", Kind: "statement", Status: "settled", Channel: "gtbank/shop",
			Reference: "chat:" + ref, Source: "entered", AmountKobo: &kobo, OccurredAt: day(d), Description: "Paid by Ada", EnteredBy: "user:owner"})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	ada := enter("a", 200000, 20)    // the bank shows it two days later: pairs
	bola1 := enter("b1", 500000, 20) // two of 5,000 the same day: asked
	bola2 := enter("b2", 500000, 20) //
	chidi := enter("c", 300000, 25)  // the bank shows 2,950 (a fee?): asked
	_ = enter("d", 100000, 1)        // far from every line: stays as entered
	cols := moneylog.CommonColumns
	csv := "date,description,amount,reference\n" +
		"22/10/2026,TRF ADA,2000,FT1\n" + // pairs with ada
		"21/10/2026,TRF BOLA,5000,FT2\n" + // two candidates
		"26/10/2026,TRF CHIDI,2950,FT3\n" + // one near, another amount
		"10/10/2026,TRF EMEKA,2000,FT4\n" + // nothing near: money of its own
		"22/10/2026,Charges,-50,FT5\n"
	lines, err := moneylog.ParseStatement(strings.NewReader(csv), cols)
	if err != nil {
		t.Fatal(err)
	}
	got, err := log.ImportStatement(ctx, e.Tenant, "gtbank/shop", "user:owner", cols, lines)
	if err != nil || counts(got) != (moneylog.Imported{Added: 2, Paired: 1, Waiting: 2, InLines: 4, OutLines: 1, InKobo: 1_195_000, OutKobo: 5_000}) {
		t.Fatalf("import: %+v %v", got, err)
	}
	// Again: nothing twice, the waiting lines included.
	if again, err := log.ImportStatement(ctx, e.Tenant, "gtbank/shop", "user:owner", cols, lines); err != nil || counts(again) != (moneylog.Imported{Skipped: 5, InLines: 4, OutLines: 1, InKobo: 1_195_000, OutKobo: 5_000}) {
		t.Fatalf("again: %+v %v", again, err)
	}
	// The paired line corrects ada's entry and is matched already; the
	// one of its own waits for matching.
	var corrects *uuid.UUID
	var state *string
	if err := e.DB.Admin.QueryRow(ctx, `SELECT e.corrects, s.state FROM money_entries e LEFT JOIN money_match_state s ON s.entry_id = e.id
		WHERE e.tenant_id = $1 AND e.reference = 'FT1'`, e.Tenant).Scan(&corrects, &state); err != nil || corrects == nil || *corrects != ada || state == nil || *state != "matched" {
		t.Errorf("paired: %v %v %v", corrects, state, err)
	}
	if err := e.DB.Admin.QueryRow(ctx, `SELECT s.state FROM money_entries e LEFT JOIN money_match_state s ON s.entry_id = e.id
		WHERE e.tenant_id = $1 AND e.reference = 'FT4'`, e.Tenant).Scan(&state); err != nil || state != nil {
		t.Errorf("own money: %v %v", state, err)
	}

	var waiting []moneylog.Waiting
	in := func(fn func(pgx.Tx) error) {
		t.Helper()
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, fn); err != nil {
			t.Fatal(err)
		}
	}
	in(func(tx pgx.Tx) error {
		var err error
		waiting, err = moneylog.WaitingLines(ctx, tx, e.Tenant, 10)
		return err
	})
	if len(waiting) != 2 || waiting[0].AmountKobo != 500000 || len(waiting[0].Candidates) != 2 || waiting[1].AmountKobo != 295000 ||
		len(waiting[1].Candidates) != 1 || waiting[1].Candidates[0].EntryID != chidi || waiting[1].Candidates[0].Description != "Paid by Ada" {
		t.Fatalf("waiting: %+v", waiting)
	}

	// Same money: only one of its candidates.
	if _, err := log.Decide(ctx, e.Tenant, waiting[0].ID, true, chidi, "user:owner"); !errors.Is(err, moneylog.ErrInvalid) {
		t.Errorf("not a candidate: %v", err)
	}
	id, err := log.Decide(ctx, e.Tenant, waiting[0].ID, true, bola2, "user:owner")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.DB.Admin.QueryRow(ctx, `SELECT corrects FROM money_entries WHERE id = $1`, id).Scan(&corrects); err != nil || corrects == nil || *corrects != bola2 {
		t.Errorf("same money: %v %v", corrects, err)
	}
	if _, err := log.Decide(ctx, e.Tenant, waiting[0].ID, false, uuid.Nil, "user:owner"); !errors.Is(err, moneylog.ErrNoWaiting) {
		t.Errorf("decided twice: %v", err)
	}
	// Different money: its own, for matching.
	if id, err = log.Decide(ctx, e.Tenant, waiting[1].ID, false, uuid.Nil, "user:owner"); err != nil {
		t.Fatal(err)
	}
	if err := e.DB.Admin.QueryRow(ctx, `SELECT corrects FROM money_entries WHERE id = $1`, id).Scan(&corrects); err != nil || corrects != nil {
		t.Errorf("different money: %v %v", corrects, err)
	}
	in(func(tx pgx.Tx) error {
		waiting, err = moneylog.WaitingLines(ctx, tx, e.Tenant, 10)
		return err
	})
	if len(waiting) != 0 {
		t.Errorf("still waiting: %+v", waiting)
	}
	// bola1 is still the person's word; a later line of 5,000 pairs with it.
	more, _ := moneylog.ParseStatement(strings.NewReader("date,description,amount,reference\n23/10/2026,TRF BOLA,5000,FT6\n"), cols)
	if got, err := log.ImportStatement(ctx, e.Tenant, "gtbank/shop", "user:owner", cols, more); err != nil || lineCounts(got) != (moneylog.Imported{Paired: 1}) {
		t.Fatalf("later: %+v %v", got, err)
	}
	if err := e.DB.Admin.QueryRow(ctx, `SELECT corrects FROM money_entries WHERE tenant_id = $1 AND reference = 'FT6'`, e.Tenant).Scan(&corrects); err != nil || corrects == nil || *corrects != bola1 {
		t.Errorf("later pairs: %v %v", corrects, err)
	}
	// On another account nothing pairs.
	other, _ := moneylog.ParseStatement(strings.NewReader("date,description,amount,reference\n20/10/2026,TRF,2000,FT7\n"), cols)
	if got, err := log.ImportStatement(ctx, e.Tenant, "access/main", "user:owner", cols, other); err != nil || lineCounts(got) != (moneylog.Imported{Added: 1}) {
		t.Fatalf("other account: %+v %v", got, err)
	}
}

// counts is what an upload came to, without its id (a new one each time).
func counts(x moneylog.Imported) moneylog.Imported {
	x.UploadID = uuid.Nil
	return x
}

// lineCounts is what became of an upload's lines alone.
func lineCounts(x moneylog.Imported) moneylog.Imported {
	return moneylog.Imported{Added: x.Added, Skipped: x.Skipped, Paired: x.Paired, Waiting: x.Waiting}
}

// Money out pairs with an expense written down on that account, and waits
// for a person when it was written down as cash; two payments of a day
// alike in every word are both added; a pair or an answer that was wrong is
// asked about again; and the same lines under another account's name are
// said.
func TestStatementPairsExpensesAndAsksAgain(t *testing.T) {
	e := rt.New(t)
	log := &moneylog.Log{Pool: e.DB.App, PII: e.Vault}
	in := func(fn func(pgx.Tx) error) error { return db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, fn) }
	enter := func(x moneylog.Entered) uuid.UUID {
		t.Helper()
		id, _, err := log.Enter(ctx, e.Tenant, "user:owner", x)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	lagos, _ := time.LoadLocation("Africa/Lagos")
	when := time.Date(2026, 10, 20, 12, 0, 0, 0, lagos)
	rent := enter(moneylog.Entered{Kind: "expense", AmountKobo: 30_000_000, Description: "Shop rent", Channel: "gtbank/current", When: when, Key: "rent"})
	diesel := enter(moneylog.Entered{Kind: "expense", AmountKobo: 1_200_000, Description: "Diesel", When: when, Key: "diesel"})
	cols := moneylog.CommonColumns
	upload := func(channel, csv string) moneylog.Imported {
		t.Helper()
		lines, err := moneylog.ParseStatement(strings.NewReader("date,description,amount,reference\n"+csv), cols)
		if err != nil {
			t.Fatal(err)
		}
		got, err := log.ImportStatement(ctx, e.Tenant, channel, "user:owner", cols, lines)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	file := "21/10/2026,TRF TO LANDLORD,-300000,\n21/10/2026,POS TOTAL,-12000,\n21/10/2026,TRF FROM BOLA,12500,\n21/10/2026,TRF FROM BOLA,12500,\n"
	if got := lineCounts(upload("gtbank/current", file)); got != (moneylog.Imported{Added: 2, Paired: 1, Waiting: 1}) {
		t.Fatalf("uploaded: %+v", got)
	}
	if got := lineCounts(upload("gtbank/current", file)); got != (moneylog.Imported{Skipped: 4}) {
		t.Fatalf("again: %+v", got)
	}
	// What the movements come to: kind, direction and amount settled.
	sums := func() (in, out int64) {
		t.Helper()
		if err := e.DB.Admin.QueryRow(ctx, `WITH m AS (SELECT DISTINCT ON (COALESCE(corrects, id)) * FROM money_entries WHERE tenant_id = $1 ORDER BY COALESCE(corrects, id), recorded_at DESC, id DESC)
			SELECT COALESCE(sum(amount_kobo) FILTER (WHERE direction = 'in'), 0)::bigint, COALESCE(sum(amount_kobo) FILTER (WHERE direction = 'out'), 0)::bigint FROM m WHERE status = 'settled'`, e.Tenant).Scan(&in, &out); err != nil {
			t.Fatal(err)
		}
		return in, out
	}
	if i, o := sums(); i != 2_500_000 || o != 31_200_000 {
		t.Fatalf("in %d, out %d", i, o)
	}
	waits := func(n int) []moneylog.Waiting {
		t.Helper()
		var list []moneylog.Waiting
		if err := in(func(tx pgx.Tx) (err error) { list, err = moneylog.WaitingLines(ctx, tx, e.Tenant, 10); return err }); err != nil || len(list) != n {
			t.Fatalf("waiting: %+v %v", list, err)
		}
		return list
	}
	w := waits(1)
	if w[0].Direction != "out" || len(w[0].Candidates) != 1 || w[0].Candidates[0].EntryID != diesel || w[0].Candidates[0].Channel != "cash" {
		t.Fatalf("waiting: %+v", w)
	}
	again := func(id uuid.UUID) error {
		return in(func(tx pgx.Tx) error {
			return log.AskAgainTx(ctx, tx, e.Tenant, id, "user:owner", func(uuid.UUID) error { return nil })
		})
	}
	if err := again(diesel); !errors.Is(err, moneylog.ErrNotUndoable) {
		t.Fatalf("nothing decided: %v", err)
	}
	// Different money, then the same after all, then different again.
	own, err := log.Decide(ctx, e.Tenant, w[0].ID, false, uuid.Nil, "user:owner")
	if err != nil {
		t.Fatal(err)
	}
	if _, o := sums(); o != 32_400_000 {
		t.Fatalf("different: out %d", o)
	}
	if err := again(own); err != nil {
		t.Fatal(err)
	}
	if w = waits(1); len(w[0].Candidates) != 1 || w[0].Candidates[0].EntryID != diesel {
		t.Fatalf("asked again: %+v", w)
	}
	if got := lineCounts(upload("gtbank/current", file)); got != (moneylog.Imported{Skipped: 4}) {
		t.Fatalf("while asked again: %+v", got)
	}
	if _, err := log.Decide(ctx, e.Tenant, w[0].ID, true, diesel, "user:owner"); err != nil {
		t.Fatal(err)
	}
	if _, o := sums(); o != 31_200_000 {
		t.Fatalf("same: out %d", o)
	}
	var kind, channel string
	if err := e.DB.Admin.QueryRow(ctx, `SELECT kind, channel FROM money_entries WHERE corrects = $1 ORDER BY recorded_at DESC LIMIT 1`, diesel).Scan(&kind, &channel); err != nil || kind != "expense" || channel != "gtbank/current" {
		t.Fatalf("the expense: %s %s %v", kind, channel, err)
	}
	for range 2 {
		if err := again(diesel); err != nil {
			t.Fatal(err)
		}
		if w = waits(1); w[0].Description != "POS TOTAL" {
			t.Fatalf("the line's words: %+v", w)
		}
		if _, err := log.Decide(ctx, e.Tenant, w[0].ID, true, diesel, "user:owner"); err != nil {
			t.Fatal(err)
		}
	}
	// The rent's pair was wrong: it stands as written, and can be taken out.
	if err := again(rent); err != nil {
		t.Fatal(err)
	}
	if _, err := log.Decide(ctx, e.Tenant, waits(1)[0].ID, false, uuid.Nil, "user:owner"); err != nil {
		t.Fatal(err)
	}
	if _, o := sums(); o != 61_200_000 {
		t.Fatalf("rent and another: out %d", o)
	}
	if err := in(func(tx pgx.Tx) error {
		return log.RemoveTx(ctx, tx, e.Tenant, rent, "user:owner", func(uuid.UUID) error { return nil })
	}); err != nil {
		t.Fatal(err)
	}
	if _, o := sums(); o != 31_200_000 {
		t.Fatalf("rent taken out: out %d", o)
	}
	// The same account under another name.
	if got := upload("gtb/main", file); got.AlsoIn != "gtbank/current" || got.AlsoLines < 3 {
		t.Fatalf("another name: %+v", got)
	}
}

package api_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// V5 review 4: two recordings typed by voice at once cannot both pass the
// business's month. With 60 seconds left, two of 40 seconds sent together:
// one is put in words, the other is refused over the month, and only its
// seconds count.
func TestVoiceTypeTwoAtOnce(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Greenfield", "head@twice.test")
	teacher := addMember(t, w, owner, "tunde", "viewer")
	tenant := tenantID(t, owner)
	// Each waits, a moment, for the other to reach the speech service too:
	// both would, were the allowance checked apart from the count.
	var mu sync.Mutex
	arrived := 0
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		mu.Lock()
		arrived++
		mu.Unlock()
		for deadline := time.Now().Add(1500 * time.Millisecond); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			both := arrived >= 2
			mu.Unlock()
			if both {
				break
			}
		}
		return voice.Transcript{Text: "Well done"}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}
	if err := w.env.Store.SetLimits(ctx, tenant, map[string]any{"voice_minutes_monthly": 1}, "test"); err != nil {
		t.Fatal(err)
	}
	w.env.Store.ForgetLimits(tenant)

	type result struct {
		code int
		got  map[string]any
	}
	out := make(chan result, 2)
	for i, c := range []*client{owner, teacher} {
		go func() {
			code, got := c.typeByVoice(t, voice.TestOgg(40, 70+i), "audio/ogg", "")
			out <- result{code, got}
		}()
	}
	ok, over := 0, 0
	for range 2 {
		r := <-out
		switch {
		case r.code == 200:
			ok++
		case r.code == 429 && r.got["error"] == "over_month":
			over++
		default:
			t.Fatalf("typed: %d %v", r.code, r.got)
		}
	}
	if ok != 1 || over != 1 {
		t.Fatalf("two at once: %d put in words, %d over the month", ok, over)
	}
	var seconds int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT coalesce(sum(seconds), 0) FROM voice_answers_heard WHERE tenant_id = $1`, tenant).Scan(&seconds); err != nil || seconds != 40 {
		t.Fatalf("counted: %d %v", seconds, err)
	}
}

// V4 review 3: a new keeping time moves the time of a class's marks said
// by voice still kept, from when each part was heard.
func TestVoiceKeepDaysMovesReadingParts(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Greenfield", "head@keep.test")
	tenant := tenantID(t, owner)
	reading := uuid.New()
	heard := time.Now().Add(-48 * time.Hour).UTC().Truncate(time.Second)
	// A reading and its part, without the term, class and subject it
	// belongs to (their foreign keys not checked for this).
	tx, err := w.env.DB.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO school_readings (id, tenant_id, term_id, class_id, subject_id, assessment, user_id, body)
		VALUES ($1, $2, gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), 'CA1', gen_random_uuid(), '{"$pii": 1}')`, reading, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO school_reading_parts (tenant_id, reading_id, seq, seconds, said_at, heard_at, audio_path, audio_type, audio_until)
		VALUES ($2, $1, 1, 5, $3, $3, 'files/part.ogg', 'audio/ogg', $3::timestamptz + interval '90 days')`, reading, tenant, heard); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	until := func() time.Time {
		t.Helper()
		var u time.Time
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT audio_until FROM school_reading_parts WHERE reading_id = $1`, reading).Scan(&u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"keep_days": 30})
	if got, want := until(), heard.AddDate(0, 0, 30); !got.Equal(want) {
		t.Fatalf("kept until %v, want %v", got, want)
	}
	owner.must(200, "PUT", "/v1/voice/settings", map[string]any{"keep_days": 365})
	if got, want := until(), heard.AddDate(0, 0, 365); !got.Equal(want) {
		t.Fatalf("kept until %v, want %v", got, want)
	}
}

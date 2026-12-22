package runtime_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// The model reads for a business's customers within bounds counted in
// the database: so many of one conversation's messages a day, so many
// tokens a day for all the business's customers (calls still running
// counted by what they reserved), and the month's budget.
func TestCustomerAIBounds(t *testing.T) {
	e := rt.New(t)
	conversation := func(subject string) uuid.UUID {
		t.Helper()
		id := uuid.Must(uuid.NewV7())
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO customer_conversations (id, tenant_id, phone_number_id, subject_id, who) VALUES ($1, $2, 'pn1', $3, '{}')`,
			id, e.Tenant, subject); err != nil {
			t.Fatal(err)
		}
		return id
	}
	reserve := func(conv uuid.UUID, monthly, daily, estimate int64) (func(), string) {
		t.Helper()
		release, held, err := runtime.ReserveCustomerAI(ctx, e.DB.App, nil, e.Tenant, conv, "order_read", monthly, daily, estimate, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return release, held
	}
	spend := func(kind string, tokens int) {
		t.Helper()
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO ai_interactions (id, tenant_id, round, kind, actor, provider, model, system_digest, messages, outcome, total_tokens)
			VALUES ($1, $2, 1, $3, 'system:orders', 'fake', 'fake', 'd', '[]', 'valid', $4)`, uuid.Must(uuid.NewV7()), e.Tenant, kind, tokens); err != nil {
			t.Fatal(err)
		}
	}

	// One conversation: so many reads a day, then none, whatever is left
	// of the business's budgets. Another conversation is not held by it.
	a, b := conversation("a"), conversation("b")
	for i := range runtime.CustomerAIReadsPerDay {
		release, held := reserve(a, 0, 0, 10)
		if held != "" {
			t.Fatalf("read %d of a conversation was held by %q", i+1, held)
		}
		release()
	}
	if _, held := reserve(a, 0, 0, 10); held != runtime.CustomerAIHeldConversation {
		t.Errorf("a conversation past its reads for the day: held by %q", held)
	}
	if release, held := reserve(b, 0, 0, 10); held != "" {
		t.Errorf("another conversation: held by %q", held)
	} else {
		release()
	}
	// The count is the day's: yesterday's does not hold today's.
	if _, err := e.DB.Admin.Exec(ctx, `UPDATE customer_ai_reads SET day = day - 1 WHERE conversation_id = $1`, a); err != nil {
		t.Fatal(err)
	}
	if release, held := reserve(a, 0, 0, 10); held != "" {
		t.Errorf("a conversation the day after: held by %q", held)
	} else {
		release()
	}

	// The day's ceiling counts what was spent on customers today and
	// what calls still running have reserved; a call held back reserves
	// nothing and is not counted against its conversation.
	c := conversation("c")
	running, held := reserve(c, 0, 1000, 600)
	if held != "" {
		t.Fatalf("the first call of the day: held by %q", held)
	}
	second, held := reserve(c, 0, 1000, 600) // 600 reserved is under 1,000
	if held != "" {
		t.Fatalf("a second call under the ceiling: held by %q", held)
	}
	if _, held := reserve(c, 0, 1000, 600); held != runtime.CustomerAIHeldDay { // 1,200 reserved
		t.Errorf("calls running at once past the day's ceiling: held by %q", held)
	}
	running()
	second()
	spend("order_read", 400)
	spend("understand", 5000) // the business's own people's: not the customers'
	if release, held := reserve(c, 0, 1000, 600); held != "" {
		t.Errorf("400 of 1,000 spent on customers: held by %q", held)
	} else {
		release()
	}
	spend("order_read", 600)
	if _, held := reserve(c, 0, 1000, 600); held != runtime.CustomerAIHeldDay {
		t.Errorf("the day's ceiling spent: held by %q", held)
	}
	var reads int
	if err := e.DB.Admin.QueryRow(ctx, `SELECT reads FROM customer_ai_reads WHERE conversation_id = $1`, c).Scan(&reads); err != nil || reads != 3 {
		t.Errorf("reads counted against the conversation: %d %v", reads, err)
	}
	// No ceiling for the day: the month's budget still holds.
	if _, held := reserve(c, 6000, 0, 600); held != runtime.CustomerAIHeldMonth {
		t.Errorf("the month's budget spent: held by %q", held)
	}
	if release, held := reserve(c, 7000, 0, 600); held != "" {
		t.Errorf("under the month's budget: held by %q", held)
	} else {
		release()
	}
}

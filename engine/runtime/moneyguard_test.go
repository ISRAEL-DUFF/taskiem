package runtime_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// payApproved is a payment behind an approval that shows what is sent.
const payApproved = `{"id":"ok","type":"approval","config":{"role":"officer","subject":{"amount":"=trigger.amount","id":"=run.id + ':pay'"}}},
  {"id":"pay","type":"connector","connector":"fakepay@1","action":"transfer","needs":["ok"],"when":"=steps.ok.output.decision == 'approved'",
   "input":{"amount":"=trigger.amount","logical_id":"=run.id + ':pay'"}}`

func paid(e *rt.Env, ref runtime.RunRef) int { return e.Provider.Executions(ref.ID.String() + ":pay") }

// stepFailure is the message step failed with in a run, or "".
func stepFailure(t *testing.T, e *rt.Env, ref runtime.RunRef, step string) string {
	t.Helper()
	for _, ev := range events(t, e, ref) {
		if ev.Type == history.StepFailed && ev.StepID == step {
			return string(ev.Payload)
		}
	}
	return ""
}

// A workflow of the business's own with a paying step and no approval
// sends nothing, whoever or whatever started it (findings PAY-1, AUTHZ-2):
// the worker refuses the step before anything leaves.
func TestPayingStepWithNoApprovalIsNotSent(t *testing.T) {
	e := rt.New(t)
	wf := e.PublishOwn(t, wfDoc(payOne, ""))
	for _, startedBy := range []string{"user:" + uuid.NewString(), "key:" + uuid.NewString(), "schedule", "webhook"} {
		ref, _, err := e.Store.StartRun(ctx, runtime.StartRequest{TenantID: e.Tenant, WorkflowID: wf, Version: 1, Environment: "prod",
			Trigger: map[string]any{"amount": 5000}, StartedBy: startedBy})
		if err != nil {
			t.Fatal(err)
		}
		e.Drain(t)
		if n := paid(e, ref); n != 0 {
			t.Fatalf("started by %s: the transfer was sent %d times with no approval", startedBy, n)
		}
		if st := e.Status(t, ref); st != "failed" {
			t.Errorf("started by %s: the run is %s", startedBy, st)
		}
		if why := stepFailure(t, e, ref, "pay"); !strings.Contains(why, "no approval comes before it") {
			t.Errorf("started by %s: the step failed with %q", startedBy, why)
		}
	}
}

// The same step in a workflow Taskiem keeps is sent: its own steps hold
// the payment to a confirmed one.
func TestPayingStepOfAManagedWorkflowIsSent(t *testing.T) {
	e := rt.New(t)
	ref := e.Start(t, e.Publish(t, wfDoc(payOne, "")), map[string]any{"amount": 5000})
	e.Drain(t)
	if n := paid(e, ref); n != 1 || e.Status(t, ref) != "completed" {
		t.Fatalf("a managed workflow's payment: sent %d times, run %s", n, e.Status(t, ref))
	}
}

// Behind an approval the payment waits, and is sent only once an owner,
// or someone who may pay that much, approved it with a passkey, having
// been shown what is sent.
func TestPayingStepWaitsForAnApprovalWithAPasskey(t *testing.T) {
	e := rt.New(t)
	owner := member(t, e, "owner")
	officer := member(t, e, "officer")
	payer := payerMember(t, e, 1000000)
	wf := e.PublishOwn(t, wfDoc(payApproved, ""))
	start := func(amount int) runtime.RunRef {
		t.Helper()
		ref := e.Start(t, wf, map[string]any{"amount": amount})
		e.Drain(t)
		if st := e.Status(t, ref); st != "waiting" || paid(e, ref) != 0 {
			t.Fatalf("before the approval: run %s, sent %d times", st, paid(e, ref))
		}
		return ref
	}
	vote := func(ref runtime.RunRef, who uuid.UUID, stepUp string, roles ...string) error {
		t.Helper()
		_, err := e.Store.VoteApproval(ctx, ref, "ok", runtime.Vote{UserID: who, Roles: roles, Decision: "approved", Channel: "web", StepUp: stepUp})
		e.Drain(t)
		return err
	}

	// A vote with no passkey is not taken, whatever the approval's policy says.
	ref := start(5000)
	var need *runtime.StepUpError
	if err := vote(ref, owner, "", "owner"); !errors.As(err, &need) || need.Method != runtime.StepUpPasskey {
		t.Fatalf("a vote with no passkey: %v", err)
	}
	if err := vote(ref, owner, runtime.StepUpTOTP, "owner"); !errors.As(err, &need) {
		t.Fatalf("a vote with an authenticator code: %v", err)
	}
	// The owner's, with a passkey: sent, once.
	if err := vote(ref, owner, runtime.StepUpPasskey, "owner"); err != nil {
		t.Fatal(err)
	}
	if n := paid(e, ref); n != 1 || e.Status(t, ref) != "completed" {
		t.Fatalf("approved by the owner with a passkey: sent %d times, run %s", n, e.Status(t, ref))
	}

	// Someone who may not pay approves with a passkey: nothing is sent.
	ref = start(5000)
	if err := vote(ref, officer, runtime.StepUpPasskey, "officer"); err != nil {
		t.Fatal(err)
	}
	if n := paid(e, ref); n != 0 || !strings.Contains(stepFailure(t, e, ref, "pay"), "may pay that much") {
		t.Fatalf("approved by someone who may not pay: sent %d times, %s", n, stepFailure(t, e, ref, "pay"))
	}

	// So does someone who may pay, where Taskiem cannot read the amount
	// (a rail's own action): that is the owner's alone.
	ref = start(5000)
	if err := vote(ref, payer, runtime.StepUpPasskey, "officer", "payer"); err != nil {
		t.Fatal(err)
	}
	if n := paid(e, ref); n != 0 {
		t.Fatalf("an amount Taskiem cannot read, approved by staff: sent %d times", n)
	}

	// Declined: nothing is sent.
	ref = start(5000)
	if _, err := e.Store.VoteApproval(ctx, ref, "ok", runtime.Vote{UserID: owner, Roles: []string{"owner"}, Decision: "rejected", Channel: "web", StepUp: runtime.StepUpPasskey}); err != nil {
		t.Fatal(err)
	}
	e.Drain(t)
	if n := paid(e, ref); n != 0 {
		t.Fatalf("declined: sent %d times", n)
	}
}

// An approval that did not show its approver what is sent does not allow
// it: the passkey is given for an amount and a destination (PAY-10).
func TestApprovalMustShowWhatIsPaid(t *testing.T) {
	e := rt.New(t)
	owner := member(t, e, "owner")
	for name, steps := range map[string]string{
		"another amount":                    strings.Replace(payApproved, `"subject":{"amount":"=trigger.amount"`, `"subject":{"amount":"=trigger.shown"`, 1),
		"no destination":                    strings.Replace(payApproved, `,"id":"=run.id + ':pay'"}}}`, `}}}`, 1),
		"an approval that is not before it": strings.Replace(payApproved, `"needs":["ok"],"when":"=steps.ok.output.decision == 'approved'",`, ``, 1),
	} {
		wf := e.PublishOwn(t, wfDoc(steps, ""))
		ref := e.Start(t, wf, map[string]any{"amount": 900000, "shown": 9})
		e.Drain(t)
		if e.Status(t, ref) == "waiting" {
			if _, err := e.Store.VoteApproval(ctx, ref, "ok", runtime.Vote{UserID: owner, Roles: []string{"owner"}, Decision: "approved", Channel: "web", StepUp: runtime.StepUpPasskey}); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			e.Drain(t)
		}
		if n := paid(e, ref); n != 0 {
			t.Errorf("%s: the transfer was sent %d times", name, n)
		}
	}
}

// Taskiem's own wallet (a platform connection) pays only from a workflow
// Taskiem keeps: approved or not, a workflow of the business's own is
// refused it.
func TestPlatformWalletPaysOnlyFromManagedWorkflows(t *testing.T) {
	e := rt.New(t)
	owner := member(t, e, "owner")
	inTenant(t, e, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, platform)
		VALUES ($1, $2, 'prod', 'fakepay', 'taskiem', 'none', 'active', 'taskiem')`, uuid.Must(uuid.NewV7()), e.Tenant)
	onWallet := strings.Replace(payApproved, `"action":"transfer",`, `"action":"transfer","connection":"taskiem",`, 1)
	ref := e.Start(t, e.PublishOwn(t, wfDoc(onWallet, "")), map[string]any{"amount": 5000})
	e.Drain(t)
	if _, err := e.Store.VoteApproval(ctx, ref, "ok", runtime.Vote{UserID: owner, Roles: []string{"owner"}, Decision: "approved", Channel: "web", StepUp: runtime.StepUpPasskey}); err != nil {
		t.Fatal(err)
	}
	e.Drain(t)
	if n := paid(e, ref); n != 0 || !strings.Contains(stepFailure(t, e, ref, "pay"), "Taskiem wallet") {
		t.Fatalf("a workflow of the business's own paid from the Taskiem wallet: sent %d times, %s", n, stepFailure(t, e, ref, "pay"))
	}
	ref = e.Start(t, e.Publish(t, wfDoc(strings.Replace(payOne, `"action":"transfer",`, `"action":"transfer","connection":"taskiem",`, 1), "")), map[string]any{"amount": 5000})
	e.Drain(t)
	if n := paid(e, ref); n != 1 {
		t.Fatalf("a managed workflow on the Taskiem wallet: sent %d times: %s", n, stepFailure(t, e, ref, "pay"))
	}
}

// payerMember adds an officer who may pay (money.pay through the payer
// role) up to oneKobo in one payment.
func payerMember(t *testing.T, e *rt.Env, oneKobo int) uuid.UUID {
	t.Helper()
	inTenant(t, e, `INSERT INTO roles (tenant_id, name, permissions, created_by) VALUES ($1, 'payer', '{money.pay}', 'test')`, e.Tenant)
	inTenant(t, e, `INSERT INTO pay_limits (tenant_id, role, one_kobo, day_kobo, updated_by) VALUES ($1, 'payer', $2, $2, 'test')`, e.Tenant, oneKobo)
	return member(t, e, "officer", "payer")
}

// payBankApproved pays a bank account (the pay_bank capability) behind an
// approval that shows the amount in naira and the account.
const payBankApproved = `{"schema":"wd/v1","id":"wf_pay","version":1,"name":"Pay","trigger":{"type":"manual"},
  "inputs":{"schema":{"type":"object","properties":{"kobo":{"type":"integer"},"account":{"type":"string","x-pii":"account_number"},"name":{"type":"string"}}}},
  "steps":[
  {"id":"ok","type":"approval","config":{"role":"officer","subject":{"amount_naira":"=double(trigger.body.kobo) / 100.0","bank":"058","account":"=trigger.body.account"}}},
  {"id":"pay","type":"capability","uses":"pay_bank","connection":"rail","needs":["ok"],"when":"=steps.ok.output.decision == 'approved'",
   "input":{"amount_kobo":"=trigger.body.kobo","bank_code":"058","account_number":"=trigger.body.account","account_name":"=trigger.body.name","narration":"Rent"}}
]}`

// Staff who may pay approve a payment up to their limit for one payment,
// read from the capability's own amount; the account, personal data sealed
// in the run, is compared as it was shown.
func TestStaffApproveAPaymentWithinTheirLimit(t *testing.T) {
	e := rt.New(t)
	r := newRail(t, e, "testrail", "Test Rail")
	connect(t, e, "rail", "testrail")
	payer := payerMember(t, e, 500000)
	wf := e.PublishOwn(t, payBankApproved)
	run := func(kobo int) runtime.RunRef {
		t.Helper()
		ref := e.Start(t, wf, map[string]any{"type": "manual", "body": map[string]any{"kobo": kobo, "account": "0123456789", "name": "Bola Ade"}})
		e.Drain(t)
		if _, err := e.Store.VoteApproval(ctx, ref, "ok", runtime.Vote{UserID: payer, Roles: []string{"officer", "payer"}, Decision: "approved", Channel: "web", StepUp: runtime.StepUpPasskey}); err != nil {
			t.Fatal(err)
		}
		e.Drain(t)
		return ref
	}
	sent := func() int {
		r.mu.Lock()
		defer r.mu.Unlock()
		return len(r.asked)
	}
	ref := run(500000)
	if sent() != 1 {
		t.Fatalf("within the payer's limit: sent %d times: %s", sent(), stepFailure(t, e, ref, "pay"))
	}
	ref = run(500001)
	if sent() != 1 || !strings.Contains(stepFailure(t, e, ref, "pay"), "may pay that much") {
		t.Fatalf("over the payer's limit: sent %d times: %s", sent(), stepFailure(t, e, ref, "pay"))
	}
}

// A workflow Taskiem keeps pays on its own word, so no workflow of the
// business's own runs it as a subflow with a body it wrote.
func TestManagedWorkflowIsNotRunByAnotherWorkflow(t *testing.T) {
	e := rt.New(t)
	child := e.Publish(t, `{"schema":"wd/v1","id":"wf_c","version":1,"name":"Pay one person","trigger":{"type":"subflow"},"steps":[
	  {"id":"pay","type":"connector","connector":"fakepay@1","action":"transfer","input":{"amount":"=trigger.body.amount","logical_id":"sub-pay"}}]}`)
	sub := `{"id":"sub","type":"subflow","config":{"workflow":"` + child.String() + `"},"input":{"amount":5000}}`
	ref := e.Start(t, e.PublishOwn(t, wfDoc(sub, "")), map[string]any{})
	e.Drain(t)
	if n := e.Provider.Executions("sub-pay"); n != 0 || !strings.Contains(stepFailure(t, e, ref, "sub"), "another workflow does not run it") {
		t.Fatalf("a workflow of the business's own ran a managed one: sent %d times, %s", n, stepFailure(t, e, ref, "sub"))
	}
	// One Taskiem keeps may.
	ref = e.Start(t, e.Publish(t, wfDoc(sub, "")), map[string]any{})
	e.Drain(t)
	if n := e.Provider.Executions("sub-pay"); n != 1 {
		t.Fatalf("a managed workflow ran a managed one: sent %d times, %s", n, stepFailure(t, e, ref, "sub"))
	}
}

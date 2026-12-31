package forms_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/decide"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/wd"
)

type fakeScanner struct{ bad string }

func (f fakeScanner) Scan(_ context.Context, data []byte) (string, error) {
	if f.bad != "" && bytes.Contains(data, []byte(f.bad)) {
		return "Eicar-Test-Signature", nil
	}
	return "", nil
}

type fakeFiles struct {
	mu    sync.Mutex
	files map[string][]byte
}

func (f *fakeFiles) PutFile(_ context.Context, _ uuid.UUID, data []byte) (media.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := "files/" + uuid.NewString() + ".pdf"
	f.files[p] = data
	return media.File{Path: p, Type: "application/pdf", Size: int64(len(data))}, nil
}

func (f *fakeFiles) Delete(_ context.Context, _ uuid.UUID, bucket string, paths []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range paths {
		if bucket == media.PrivateBucket {
			delete(f.files, p)
		}
	}
	return nil
}

func (f *fakeFiles) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.files)
}

func (f *fakeFiles) has(path string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.files[path]
	return ok
}

func (f *fakeFiles) SignURL(_ context.Context, _ uuid.UUID, path string, ttl time.Duration) (string, time.Time, error) {
	return "https://storage.test/" + path + "?sig=1", time.Now().Add(ttl), nil
}

type world struct {
	t   *testing.T
	env *rt.Env
	svc *forms.Service
}

func newWorld(t *testing.T) *world {
	env := rt.New(t)
	keys, err := forms.NewKeys(bytes.Repeat([]byte{5}, 32))
	if err != nil {
		t.Fatal(err)
	}
	svc := &forms.Service{Pool: env.DB.App, Vault: env.Vault, Keys: keys, Files: &fakeFiles{files: map[string][]byte{}}, Scanner: fakeScanner{bad: "EICAR"},
		Messages: &sender.Queue{Vault: env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)},
		Start:    env.Store.Start, Signal: env.Store.DeliverSignalOnce, Retention: env.Store.Retention, FormHost: "forms.shops.test", AppURL: "https://app.test"}
	return &world{t: t, env: env, svc: svc}
}

func (w *world) in(fn func(pgx.Tx) error) {
	w.t.Helper()
	if err := db.InTenantTx(context.Background(), w.env.DB.App, []uuid.UUID{w.env.Tenant}, fn); err != nil {
		w.t.Fatal(err)
	}
}

// deploy publishes a definition and registers its trigger as deploying does.
func (w *world) deploy(doc string) uuid.UUID {
	w.t.Helper()
	wf := w.env.Publish(w.t, doc)
	def, err := wd.Load([]byte(doc))
	if err != nil {
		w.t.Fatal(err)
	}
	w.in(func(tx pgx.Tx) error {
		return ingest.SyncEnvironments(context.Background(), tx, w.env.Tenant, wf, []string{"prod"}, 1, def, w.env.Registry, time.Now())
	})
	return wf
}

// submit writes a sealed submission as the form host does.
func (w *world) submit(endpoint, request *uuid.UUID, sub forms.Submission, files ...[]byte) (string, error) {
	w.t.Helper()
	ref := "F-" + strings.ToUpper(uuid.NewString()[:8])
	sub.Submitted = time.Now()
	payload, err := w.svc.Keys.Seal(forms.SubmissionAAD(ref), sub)
	if err != nil {
		w.t.Fatal(err)
	}
	idem := sha256.Sum256([]byte(ref))
	hash := sha256.Sum256([]byte("status-" + ref))
	ctx := context.Background()
	pub := w.env.DB.PublicPool(w.t, 1)
	tx, err := pub.Begin(ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var inbox *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_public_form_submit($1, $2, NULL, NULL, $3, $4, $5, $6)`, endpoint, request, ref, idem[:], hash[:], payload).Scan(&inbox); err != nil {
		return "", err
	}
	if inbox == nil {
		return "", errors.New("closed")
	}
	n := map[string]int{}
	for i, f := range files {
		field := sub.Files[i].Field
		sealed, _ := w.svc.Keys.SealBytes(forms.UploadAAD(ref, field, n[field]), f)
		n[field]++
		if _, err := tx.Exec(ctx, `SELECT taskiem_public_form_upload($1, $2, $3)`, *inbox, field, sealed); err != nil {
			return "", err
		}
	}
	return ref, tx.Commit(ctx)
}

func (w *world) drain() {
	w.t.Helper()
	time.Sleep(2100 * time.Millisecond) // the inbox waits 2 s for a submission's files
	if err := w.svc.Drain(context.Background()); err != nil {
		w.t.Fatal(err)
	}
	w.env.Drain(w.t)
}

const intake = `{"schema":"wd/v1","id":"wf_intake","version":1,"name":"Intake",
 "trigger":{"type":"form","config":{"title":"Apply","access":"public"}},
 "inputs":{"schema":{"type":"object","required":["full_name","phone"],"properties":{
  "full_name":{"type":"string","maxLength":100},"phone":{"type":"string","x-pii":"phone"},"payslip":{"type":"string","format":"file","x-form":{"accept":["application/pdf"]}}}}},
 "steps":[{"id":"note","type":"transform","config":{"output":{"who":"=trigger.body.full_name","kind":"=trigger.form.respondent.kind","file":"=has(trigger.body.payslip) ? trigger.body.payslip.name : ''"}}}]}`

func TestFormTriggerStartsARun(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wf := w.deploy(intake)
	var endpoint uuid.UUID
	var public string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id, public_id FROM form_endpoints WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&endpoint, &public); err != nil {
		t.Fatal(err)
	}
	// The form host reads the live form by its public id.
	var page map[string]any
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_form($1)`, public).Scan(&page); err != nil || page["open"] != true || page["business"] == "" {
		t.Fatalf("public form: %v %v", page, err)
	}

	ref, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"full_name": "Bola Ade", "phone": "+2348031234567"},
		Respondent: forms.Respondent{Kind: "anonymous"}, Channel: "direct",
		Files: []forms.FileMeta{{Field: "payslip", Name: "payslip.pdf", Type: "application/pdf", Size: 9}}}, []byte("%PDF-1.4 x"))
	if err != nil {
		t.Fatal(err)
	}
	w.drain()
	var status, answers string
	var run *uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, answers::text, run_id FROM form_submissions WHERE reference = $1`, ref).Scan(&status, &answers, &run); err != nil {
		t.Fatal(err)
	}
	if status != "started" || run == nil || strings.Contains(answers, "8031234567") || !strings.Contains(answers, "Bola Ade") {
		t.Fatalf("submission: %s %s %v", status, answers, run)
	}
	var out []byte
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payload FROM run_events WHERE run_id = $1 AND type = 'StepCompleted' AND step_id = 'note'`, *run).Scan(&out); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte(`"who": "Bola Ade"`)) || !bytes.Contains(out, []byte(`"kind": "anonymous"`)) || !bytes.Contains(out, []byte(`"file": "payslip.pdf"`)) {
		t.Fatalf("the run read: %s", out)
	}
	var files int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_files`).Scan(&files)
	if files != 1 {
		t.Fatalf("files: %d", files)
	}

	// A file that fails the scan refuses the submission; nothing starts.
	bad, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"full_name": "Eve", "phone": "+2348031234568"}, Respondent: forms.Respondent{Kind: "anonymous"},
		Files: []forms.FileMeta{{Field: "payslip", Name: "x.pdf", Type: "application/pdf", Size: 5}}}, []byte("EICAR"))
	if err != nil {
		t.Fatal(err)
	}
	w.drain()
	var note string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, COALESCE(note, '') FROM form_submissions WHERE reference = $1`, bad).Scan(&status, &note); err != nil || status != "refused" || !strings.Contains(note, "malware") {
		t.Fatalf("infected: %s %q %v", status, note, err)
	}

	// The workflow's message reaches the status link.
	if _, err := w.svc.Respond(ctx, w.env.Tenant, *run, "With our credit team"); err != nil {
		t.Fatal(err)
	}
	var msg string
	h := sha256.Sum256([]byte("status-" + ref))
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT message FROM taskiem_public_form_status($1, $2)`, ref, h[:]).Scan(&msg); err != nil || msg != "With our credit team" {
		t.Fatalf("status: %q %v", msg, err)
	}

	// Paused, it takes nothing.
	w.in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE form_endpoints SET status = 'paused' WHERE id = $1`, endpoint)
		return err
	})
	if _, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"full_name": "Late"}}); err == nil || err.Error() != "closed" {
		t.Fatalf("paused: %v", err)
	}
}

const askFlow = `{"schema":"wd/v1","id":"wf_ask","version":1,"name":"Ask","trigger":{"type":"manual"},
 "inputs":{"schema":{"type":"object","properties":{"phone":{"type":"string","x-pii":"phone"},"name":{"type":"string","x-pii":"name"}}}},
 "steps":[{"id":"ask","type":"form","config":{"title":"Confirm your bank","to":{"phone":"=trigger.body.phone"},"via":["sms"],"verify":true,
   "schema":{"type":"object","required":["bank"],"properties":{"bank":{"type":"string"},"account_number":{"type":"string","x-pii":"account_number"}}},
   "prefill":{"name":"=trigger.body.name"},"remind":["1h"]}},
  {"id":"got","type":"transform","needs":["ask"],"config":{"output":{"bank":"=steps.ask.output.bank","who":"=steps.ask.output.respondent.kind"}}}]}`

func TestFormStepLinkAndAnswer(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wf := w.env.Publish(t, askFlow)
	run := w.env.Start(t, wf, map[string]any{"body": map[string]any{"phone": "+2348031234567", "name": "Bola Ade"}})
	w.env.Drain(t)
	req := uuid.MustParse(decide.FormRequestID(run.ID.String(), "ask"))

	// The link goes by SMS, with the token the form host looks up.
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	token := w.svc.Keys.RequestToken(req.String())
	var view map[string]any
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_form_request($1)`, forms.TokenHash(token)).Scan(&view); err != nil || view["status"] != "pending" {
		t.Fatalf("request view: %v %v", view, err)
	}
	var v forms.RequestView
	raw, _ := json.Marshal(view["public_view"])
	var b64 string
	_ = json.Unmarshal(raw, &b64)
	sealed, _ := decodeB64(b64)
	if err := w.svc.Keys.Open(forms.RequestViewAAD(req.String()), sealed, &v); err != nil || v.Prefill["name"] != "Bola Ade" || v.Hint != "•••4567" || v.Channel != "sms" {
		t.Fatalf("public view: %+v %v", v, err)
	}
	var queued int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE dedup_key LIKE 'form:%:link:sms'`).Scan(&queued)
	if queued != 1 {
		t.Fatalf("links queued: %d", queued)
	}
	// A reminder an hour on; not before.
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	w.svc.Now = func() time.Time { return time.Now().Add(61 * time.Minute) }
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE dedup_key LIKE 'form:%'`).Scan(&queued)
	if queued != 2 {
		t.Fatalf("with the reminder: %d", queued)
	}
	w.svc.Now = nil

	// A code for the request goes to its recipient.
	code := w.svc.Keys.CodeHash(req.String(), "123456")
	payload, _ := w.svc.Keys.Seal(forms.CodeAAD(req.String()), forms.CodeRequest{Code: "123456"})
	var ok bool
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_form_code($1, NULL, $2, $3)`, req, code, payload).Scan(&ok); err != nil || !ok {
		t.Fatalf("code: %v %v", ok, err)
	}
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE purpose = 'code'`).Scan(&queued)
	if queued != 1 {
		t.Fatalf("codes: %d", queued)
	}
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_form_code_check($1, NULL, $2)`, req, code).Scan(&ok); err != nil || !ok {
		t.Fatalf("code check: %v %v", ok, err)
	}

	// The answer completes the step; a second is refused.
	ref, err := w.submit(nil, &req, forms.Submission{Answers: map[string]any{"bank": "GTBank", "account_number": "0123456789"},
		Respondent: forms.Respondent{Kind: "request", Phone: "+2348031234567"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.submit(nil, &req, forms.Submission{Answers: map[string]any{"bank": "Zenith"}}); err == nil {
		t.Fatal("answered twice")
	} else if pe := (*pgconn.PgError)(nil); !errors.As(err, &pe) {
		t.Fatalf("second answer: %v", err)
	}
	w.drain()
	if st := w.env.Status(t, run); st != "completed" {
		t.Fatalf("run: %s", st)
	}
	var out []byte
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT payload FROM run_events WHERE run_id = $1 AND type = 'StepCompleted' AND step_id = 'got'`, run.ID).Scan(&out)
	if !bytes.Contains(out, []byte(`"bank": "GTBank"`)) || !bytes.Contains(out, []byte(`"who": "request"`)) {
		t.Fatalf("the run read: %s", out)
	}
	var status string
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM form_requests WHERE id = $1`, req).Scan(&status)
	var answers string
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT answers::text FROM form_submissions WHERE reference = $1`, ref).Scan(&answers)
	if status != "answered" || strings.Contains(answers, "0123456789") {
		t.Fatalf("after: %s %s", status, answers)
	}
}

// A tenant's older requests waiting for a reminder that is not due yet do
// not hold back a newer request's first link: the batch takes only what is
// due now, unsent requests first.
func TestFormLinksNotStarvedByPendingReminders(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wf := w.env.Publish(t, askFlow)
	run := w.env.Start(t, wf, map[string]any{"body": map[string]any{"phone": "+2348031234567", "name": "Bola Ade"}})
	w.env.Drain(t)
	req := uuid.MustParse(decide.FormRequestID(run.ID.String(), "ask"))
	// Sixty older requests, already sent, their one-hour reminder not due.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO form_requests (id, tenant_id, run_id, step_id, environment, recipient, title, schema, prefill, via, verify, remind, sent_at, expires_at, created_at)
		SELECT gen_random_uuid(), tenant_id, run_id, step_id || g, environment, recipient, title, schema, prefill, via, verify, remind, now(), expires_at, now() - interval '1 hour' + g * interval '1 second'
		FROM form_requests, generate_series(1, 60) g WHERE id = $1`, req); err != nil {
		t.Fatal(err)
	}
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	var sent *time.Time
	var queued int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT sent_at FROM form_requests WHERE id = $1`, req).Scan(&sent)
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE dedup_key = $1`, "form:"+req.String()+":link:sms").Scan(&queued)
	if sent == nil || queued != 1 {
		t.Fatalf("the newer request's link: sent_at=%v queued=%d", sent, queued)
	}
	// When the reminders fall due, every one of them goes, over the ticks.
	w.svc.Now = func() time.Time { return time.Now().Add(61 * time.Minute) }
	for i := 0; i < 3; i++ {
		if err := w.svc.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var left int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_requests WHERE status = 'pending' AND reminders_sent < cardinality(remind)`).Scan(&left)
	if left != 0 {
		t.Fatalf("reminders not sent: %d", left)
	}
}

// A submission and its files go with the run's data when retention purges
// the run, and with the respondent when they are erased: the rows, and the
// stored bytes after the api's deletion pass (docs/spec/forms.md).
func TestFormDataFollowsRetentionAndErasure(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wf := w.deploy(intake)
	var endpoint uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM form_endpoints WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&endpoint); err != nil {
		t.Fatal(err)
	}
	files := w.svc.Files.(*fakeFiles)
	send := func(phone string) (ref string, run, file uuid.UUID, key string) {
		t.Helper()
		ref, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"full_name": "Ada Obi", "phone": phone},
			Respondent: forms.Respondent{Kind: "anonymous"}, Channel: "direct",
			Files: []forms.FileMeta{{Field: "payslip", Name: "Ada_Obi_NIN.pdf", Type: "application/pdf", Size: 10}}}, []byte("%PDF-1.4 x"))
		if err != nil {
			t.Fatal(err)
		}
		w.drain()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT s.run_id, f.id, f.storage_key FROM form_submissions s JOIN form_files f ON f.submission_id = s.id
			WHERE s.reference = $1`, ref).Scan(&run, &file, &key); err != nil {
			t.Fatal(err)
		}
		if !files.has(key) {
			t.Fatalf("stored: %s", key)
		}
		return ref, run, file, key
	}
	gone := func(what, ref string, file uuid.UUID, key string) {
		t.Helper()
		var subs, rows int
		_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_submissions WHERE reference = $1`, ref).Scan(&subs)
		_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_files WHERE id = $1`, file).Scan(&rows)
		if subs != 0 || rows != 0 {
			t.Fatalf("%s: submissions=%d files=%d left", what, subs, rows)
		}
		if _, err := w.svc.FileURL(ctx, w.env.Tenant, file.String(), time.Minute); !errors.Is(err, forms.ErrNoRequest) {
			t.Fatalf("%s: file url: %v", what, err)
		}
		if err := w.svc.DrainDeletions(ctx); err != nil {
			t.Fatal(err)
		}
		if files.has(key) {
			t.Fatalf("%s: the stored file is still there", what)
		}
		var queued int
		_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_file_deletions`).Scan(&queued)
		if queued != 0 {
			t.Fatalf("%s: %d deletions still queued", what, queued)
		}
	}

	// Retention: the run's purge takes its submission and files.
	ref, run, file, key := send("+2348031234567")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE runs SET retain_until = now() - interval '1 second' WHERE id = $1`, run); err != nil {
		t.Fatal(err)
	}
	var purged bool
	w.in(func(tx pgx.Tx) error { return tx.QueryRow(ctx, `SELECT taskiem_purge_run($1)`, run).Scan(&purged) })
	if !purged {
		t.Fatal("not purged")
	}
	gone("retention", ref, file, key)

	// Erasure: erasing the respondent's phone takes them too; another
	// respondent's submission stays.
	ref, _, file, key = send("+2348031234568")
	other, _, otherFile, otherKey := send("+2348031234569")
	subj, err := w.env.Vault.SubjectFor(ctx, w.env.Tenant, "phone", "+2348031234568")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.env.Vault.Erase(ctx, w.env.Tenant, subj, "user:test"); err != nil {
		t.Fatal(err)
	}
	gone("erasure", ref, file, key)
	var left int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_submissions s JOIN form_files f ON f.submission_id = s.id WHERE s.reference = $1 AND f.id = $2`, other, otherFile).Scan(&left)
	if left != 1 || !files.has(otherKey) {
		t.Fatalf("another respondent's submission went too: %d %v", left, files.has(otherKey))
	}
	// The erased respondent can submit again, as someone new.
	send("+2348031234568")
}

// A submission that starts no run (refused, or not started at a plan
// limit) has no run whose retention would delete it: it carries its own
// retain_until, set as its run's would be, and goes when that passes.
// Files stored before a refusal are removed from storage at once.
func TestRunlessSubmissionsFollowRetention(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wf := w.deploy(intake)
	var endpoint uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM form_endpoints WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&endpoint); err != nil {
		t.Fatal(err)
	}
	files := w.svc.Files.(*fakeFiles)
	payslip := []forms.FileMeta{{Field: "payslip", Name: "Ada_Obi_NIN.pdf", Type: "application/pdf", Size: 10}}
	row := func(ref string) (status string, run *uuid.UUID, until *time.Time) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, run_id, retain_until FROM form_submissions WHERE reference = $1`, ref).Scan(&status, &run, &until); err != nil {
			t.Fatal(err)
		}
		return status, run, until
	}
	kept := func(what string, until *time.Time) {
		t.Helper()
		if until == nil || time.Until(*until) < runtime.DefaultRetention-time.Hour || time.Until(*until) > runtime.DefaultRetention+time.Hour {
			t.Fatalf("%s: retain_until %v, want the run's retention (%v) from now", what, until, runtime.DefaultRetention)
		}
	}

	// Refused after its file was stored (full_name is required): the file
	// is removed, and the refusal is kept as long as a run would be.
	refused, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"phone": "+2348031234567"},
		Respondent: forms.Respondent{Kind: "anonymous"}, Channel: "direct", Files: payslip}, []byte("%PDF-1.4 x"))
	if err != nil {
		t.Fatal(err)
	}
	w.drain()
	status, run, until := row(refused)
	if status != "refused" || run != nil {
		t.Fatalf("refused: %s %v", status, run)
	}
	kept("refused", until)
	if err := w.svc.DrainDeletions(ctx); err != nil {
		t.Fatal(err)
	}
	if n := files.count(); n != 0 {
		t.Fatalf("a refused submission's file stayed in storage (%d files)", n)
	}

	// Not started at a plan limit: answers and file are kept, as long as
	// its run would have been.
	start := w.svc.Start
	w.svc.Start = func(context.Context, runtime.StartRequest) (runtime.Started, error) {
		return runtime.Started{}, &runtime.LimitError{Limit: "runs_per_day", Code: "quota_exceeded", Message: "quota"}
	}
	held, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"full_name": "Ada Obi", "phone": "+2348031234568"},
		Respondent: forms.Respondent{Kind: "anonymous"}, Channel: "direct", Files: payslip}, []byte("%PDF-1.4 y"))
	if err != nil {
		t.Fatal(err)
	}
	w.drain()
	w.svc.Start = start
	status, run, until = row(held)
	if status != "received" || run != nil {
		t.Fatalf("not started: %s %v", status, run)
	}
	kept("not started", until)
	var key string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT f.storage_key FROM form_files f JOIN form_submissions s ON s.id = f.submission_id WHERE s.reference = $1`, held).Scan(&key); err != nil {
		t.Fatal(err)
	}

	// A submission whose run started goes with its run, not on its own.
	started, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"full_name": "Ada Obi", "phone": "+2348031234569"},
		Respondent: forms.Respondent{Kind: "anonymous"}, Channel: "direct"})
	if err != nil {
		t.Fatal(err)
	}
	w.drain()
	if _, run, until := row(started); run == nil || until != nil {
		t.Fatalf("started: run %v retain_until %v", run, until)
	}

	// Past their retention, both go, with the stored file.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE form_submissions SET retain_until = now() - interval '1 second' WHERE reference = ANY ($1)`, []string{refused, held}); err != nil {
		t.Fatal(err)
	}
	if err := w.svc.DrainDeletions(ctx); err != nil {
		t.Fatal(err)
	}
	var left int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_submissions WHERE reference = ANY ($1)`, []string{refused, held}).Scan(&left)
	if left != 0 {
		t.Fatalf("%d run-less submissions outlived their retention", left)
	}
	if files.has(key) {
		t.Fatal("the not-started submission's file is still stored")
	}
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM form_submissions WHERE reference = $1`, started).Scan(&left)
	if left != 1 {
		t.Fatal("a started submission went before its run")
	}
}

// A form over its own submission limit is recorded by the form host (as
// taskiem_public): it is guarded for an hour, the form host learns so, and
// its owners get one alert per guard (forms 7.3, F68b).
func TestTrippedFormIsGuardedAndAlerted(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wf := w.deploy(intake)
	var endpoint uuid.UUID
	var public string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id, public_id FROM form_endpoints WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&endpoint, &public); err != nil {
		t.Fatal(err)
	}
	pub := w.env.DB.PublicPool(t, 1)
	guarded := func() bool {
		t.Helper()
		var g bool
		if err := pub.QueryRow(ctx, `SELECT COALESCE((taskiem_public_form($1)->>'guarded')::boolean, false)`, public).Scan(&g); err != nil {
			t.Fatal(err)
		}
		return g
	}
	if guarded() {
		t.Fatal("guarded before any trip")
	}
	for range 2 {
		if _, err := pub.Exec(ctx, `SELECT taskiem_public_form_tripped($1)`, endpoint); err != nil {
			t.Fatal(err)
		}
	}
	if !guarded() {
		t.Fatal("not guarded after a trip")
	}
	alertsOf := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = $2`, w.env.Tenant, forms.AlertFormGuarded).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for range 2 {
		if err := w.svc.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n := alertsOf(); n != 1 {
		t.Fatalf("%d alerts for one guard, want 1", n)
	}
	// An hour later the guard is over; another trip is a new guard, and a
	// new alert.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE form_endpoints SET guarded_until = now() - interval '1 second', guarded_since = now() - interval '2 hours' WHERE id = $1`, endpoint); err != nil {
		t.Fatal(err)
	}
	if guarded() {
		t.Fatal("still guarded after the hour")
	}
	if _, err := pub.Exec(ctx, `SELECT taskiem_public_form_tripped($1)`, endpoint); err != nil {
		t.Fatal(err)
	}
	if err := w.svc.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if n := alertsOf(); n != 2 {
		t.Fatalf("%d alerts after a second guard, want 2", n)
	}
}

// decodeB64 reads Postgres's base64 (with its line breaks).
func decodeB64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(strings.ReplaceAll(s, "\n", ""))
}

const pagedForm = `{"schema":"wd/v1","id":"wf_loan","version":1,"name":"Loan",
 "trigger":{"type":"form","config":{"title":"Loan","pages":[{"fields":["employed"]},{"fields":["employer"],"show_if":"answers.employed == true"}]}},
 "inputs":{"schema":{"type":"object","required":["employed","employer"],"properties":{"employed":{"type":"boolean"},"employer":{"type":"string"}}}},
 "steps":[{"id":"n","type":"transform","config":{"output":{"x":1}}}]}`

// A required field on a page its condition hides is not asked, so not
// required; an answer to it is dropped.
func TestHiddenPagesAreNotRequired(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wf := w.deploy(pagedForm)
	var endpoint uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM form_endpoints WHERE workflow_id = $1`, wf).Scan(&endpoint); err != nil {
		t.Fatal(err)
	}
	ref, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"employed": false, "employer": "sneaked in"}, Respondent: forms.Respondent{Kind: "anonymous"}})
	if err != nil {
		t.Fatal(err)
	}
	refused, err := w.submit(&endpoint, nil, forms.Submission{Answers: map[string]any{"employed": true}, Respondent: forms.Respondent{Kind: "anonymous"}})
	if err != nil {
		t.Fatal(err)
	}
	w.drain()
	var status, answers string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, answers::text FROM form_submissions WHERE reference = $1`, ref).Scan(&status, &answers); err != nil || status != "started" || strings.Contains(answers, "sneaked") {
		t.Fatalf("hidden page: %s %s %v", status, answers, err)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM form_submissions WHERE reference = $1`, refused).Scan(&status); err != nil || status != "refused" {
		t.Fatalf("shown page, not answered: %s %v", status, err)
	}
}

// A form step that asked nobody says why, on the request and to the owner
// once; texts used up are tried again; staff asked are reminded.
func TestFormStepNotSentAndReminded(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	ask := func(name, to string, body map[string]any) uuid.UUID {
		t.Helper()
		wf := w.env.Publish(t, `{"schema":"wd/v1","id":"wf_`+name+`","version":1,"name":"Ask `+name+`","trigger":{"type":"manual"},
			"steps":[{"id":"ask","type":"form","config":{"title":"Your size","to":`+to+`,"schema":{"type":"object","properties":{"size":{"type":"string"}}},"remind":["1h"]}}]}`)
		run := w.env.Start(t, wf, map[string]any{"body": body})
		w.env.Drain(t)
		return uuid.MustParse(decide.FormRequestID(run.ID.String(), "ask"))
	}
	tick := func() {
		t.Helper()
		if err := w.svc.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	note := func(id uuid.UUID) (n string, sent bool) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT COALESCE(note, ''), sent_at IS NOT NULL FROM form_requests WHERE id = $1`, id).Scan(&n, &sent); err != nil {
			t.Fatal(err)
		}
		return n, sent
	}
	count := func(kind, like string) (n int) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE tenant_id = $1 AND kind = $2 AND title LIKE $3`, w.env.Tenant, kind, like).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	bad := ask("bad", `{"phone":"=trigger.body.phone"}`, map[string]any{"phone": "12"})
	tick()
	if n, sent := note(bad); !sent || !strings.Contains(n, "the phone number is not one Taskiem can send a text to") || strings.Contains(n, "12") {
		t.Fatalf("a wrong number: %q %v", n, sent)
	}
	if n := count(forms.AlertFormUnsent, "Nobody was asked: Your size"); n != 1 {
		t.Fatalf("owners told %d times", n)
	}

	// The month's texts used up: said, told once, and sent once there are more.
	q := w.svc.Messages
	allowed := int64(1)
	q.Allowance = func(context.Context, uuid.UUID) (int64, error) { return allowed, nil }
	first := ask("first", `{"phone":"=trigger.body.phone"}`, map[string]any{"phone": "+2348031234567"})
	tick()
	if n, sent := note(first); n != "" || !sent {
		t.Fatalf("the first text: %q %v", n, sent)
	}
	late := ask("late", `{"phone":"=trigger.body.phone"}`, map[string]any{"phone": "+2348031234568"})
	tick()
	tick()
	if n, sent := note(late); sent || n != "The link could not be sent: this month's text messages are used up." {
		t.Fatalf("texts used up: %q %v", n, sent)
	}
	if n := count(forms.AlertFormUnsent, "Nobody was asked: Your size"); n != 2 {
		t.Fatalf("owners told %d times", n)
	}
	allowed = 5
	tick()
	if n, sent := note(late); n != "" || !sent {
		t.Fatalf("with more texts: %q %v", n, sent)
	}

	// Staff asked by role are told, and reminded once an hour on.
	ask("staff", `{"role":"approver"}`, nil)
	tick()
	tick()
	if n := count(forms.AlertFormRequest, "%To fill in: Your size"); n != 1 {
		t.Fatalf("asked %d times", n)
	}
	w.svc.Now = func() time.Time { return time.Now().Add(61 * time.Minute) }
	tick()
	tick()
	if n := count(forms.AlertFormRequest, "Reminder, to fill in: Your size"); n != 1 {
		t.Fatalf("reminded %d times", n)
	}
}

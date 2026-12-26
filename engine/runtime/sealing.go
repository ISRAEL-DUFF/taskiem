package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/wd"
)

// triggerPaths are the trigger fields the WD's inputs schema marks as PII.
// The inputs schema describes trigger.body.
func triggerPaths(def *wd.Definition) []pii.Path {
	var out []pii.Path
	if def.Trigger.Type == "email" {
		out = append(out, emailPaths...)
	}
	if def.Trigger.Type == "invoice" {
		out = append(out, invoicePaths...)
	}
	schema, types := def.InputsSchema()
	if schema == nil {
		return out
	}
	for _, p := range pii.SchemaPaths(schema, types) {
		out = append(out, pii.Path{Segments: append([]string{"trigger", "body"}, p.Segments...), Category: p.Category})
	}
	return out
}

// deviceLocationsOwned gives the trigger's location device inputs (a
// tool's top-level location inputs, wd.DeviceInputs) their owner; every
// other path, another location the inputs declare included, is left as
// it is.
func deviceLocationsOwned(def *wd.Definition, paths []pii.Path, by *pii.Owner) []pii.Path {
	locs := map[string]bool{}
	for name, kind := range wd.DeviceInputs(def) {
		if kind == wd.DeviceLocation {
			locs[name] = true
		}
	}
	if len(locs) == 0 {
		return paths
	}
	out := make([]pii.Path, len(paths))
	for i, p := range paths {
		if p.Category == pii.CategoryLocation && len(p.Segments) == 4 && p.Segments[0] == "trigger" && p.Segments[1] == "body" && locs[p.Segments[2]] {
			p.By = by
		}
		out[i] = p
	}
	return out
}

// invoicePaths are an invoice trigger's personal parts (docs/invoices.md):
// the customer, as the invoice keeps them sealed, and the page link, which
// opens the invoice to whoever holds it.
var invoicePaths = []pii.Path{
	{Segments: []string{"trigger", "body", "customer", "name"}, Category: "name"},
	{Segments: []string{"trigger", "body", "customer", "phone"}, Category: "phone"},
	{Segments: []string{"trigger", "body", "customer", "email"}, Category: "email"},
	{Segments: []string{"trigger", "body", "link"}, Category: "other"},
	// The payment event's receipt link opens the receipt's verification
	// page to whoever holds it (docs/schools.md#receipts).
	{Segments: []string{"trigger", "body", "receipt", "link"}, Category: "other"},
	// The payment event's family page link opens the family's fees to
	// whoever holds it (docs/schools.md#the-family-page).
	{Segments: []string{"trigger", "body", "family_link"}, Category: "other"},
}

// emailPaths are an email trigger's personal parts (decision 0038): who
// sent the message and to whom, and what it says, which is sealed under
// its sender.
var emailPaths = func() []pii.Path {
	var out []pii.Path
	add := func(cat string, segs ...string) {
		out = append(out, pii.Path{Segments: append([]string{"trigger", "body"}, segs...), Category: cat})
	}
	add("email", "from", "address")
	add("name", "from", "name")
	for _, list := range []string{"to", "cc", "reply_to"} {
		add("email", list, "*", "address")
		add("name", list, "*", "name")
	}
	add("email", "forwarded_by")
	// What the message says is its sender's: sealed under them (F62b).
	sender := []string{"trigger", "body", "from", "address"}
	for _, segs := range [][]string{{"subject"}, {"text"}, {"latest"}, {"html"}, {"attachments", "*", "name"}, {"skipped", "*", "name"}} {
		out = append(out, pii.Path{Segments: append([]string{"trigger", "body"}, segs...), Category: "other", Owner: sender, OwnerCategory: "email"})
	}
	return out
}()

// sealPayload marshals payload with declared paths and tainted values
// sealed, and a data table step's rows (rows; nil for any other payload)
// column by column, with the run's cipher (runCipher).
func (s *Store) sealPayload(ctx context.Context, tx pgx.Tx, c pii.Cipher, tenant uuid.UUID, payload any, paths []pii.Path, taint pii.Taint, rows *tableStep) (any, error) {
	if c == nil || payload == nil {
		return payload, nil
	}
	v, err := jsonRoundTrip(payload)
	if err != nil {
		return nil, err
	}
	if v, paths, err = sealTableRows(ctx, c, tx, tenant, v, rows, paths, taint); err != nil {
		return nil, err
	}
	if v, err = pii.Seal(ctx, c, tx, tenant, v, paths, taint); err != nil {
		return nil, err
	}
	return pii.SealDetected(ctx, c, tx, tenant, v, taint)
}

// runCipher is the cipher a run seals with: in a run started by a
// customer's message (StartRequest.Customer), free text and names are
// sealed under that customer, so erasing them erases what they said and
// what was made from it (decision 0078 P2).
func (s *Store) runCipher(ctx context.Context, tx pgx.Tx, run uuid.UUID) (pii.Cipher, error) {
	if s.PII == nil {
		return nil, nil
	}
	var subject *string
	if err := tx.QueryRow(ctx, `SELECT customer_subject FROM runs WHERE id = $1`, run).Scan(&subject); err != nil {
		return nil, err
	}
	if subject == nil {
		return s.PII, nil
	}
	return pii.Under(s.PII, *subject), nil
}

// signalCipher is the cipher a signal appended to a run is sealed with:
// the run's (runCipher); outside a customer's run, a value of a person
// erased who has not come back is kept as erased rather than refusing the
// delivery (pii.Received), as a customer's run does (pii.Under).
func (s *Store) signalCipher(ctx context.Context, tx pgx.Tx, run uuid.UUID) (pii.Cipher, error) {
	c, err := s.runCipher(ctx, tx, run)
	if err != nil || c == nil || pii.CustomerOf(c) != "" {
		return c, err
	}
	return pii.Received(c), nil
}

// sealSignal seals a signal's payload (raw JSON) before it is kept, in a
// run's history or the signals buffer: the places the caller declares
// personal (DeliverSignalPII), what the detectors recognise. Every inbound
// chat message is a signal (its correlation is the sender), so none is
// kept in the clear, or past its sender's erasure.
func (s *Store) sealSignal(ctx context.Context, tx pgx.Tx, c pii.Cipher, tenant uuid.UUID, raw []byte, paths []pii.Path) ([]byte, error) {
	if c == nil || len(raw) == 0 {
		return raw, nil
	}
	v, err := expr.DecodeJSON(raw)
	if err != nil {
		return nil, err
	}
	sealed, err := s.sealPayload(ctx, tx, c, tenant, v, paths, pii.Taint{}, nil)
	if err != nil {
		return nil, err
	}
	return json.Marshal(sealed)
}

// resealSignal is a buffered signal's payload (sealed as received) as the
// run that takes it keeps it: opened, and sealed again with the run's
// cipher, so in a customer's run their words are under them.
func (s *Store) resealSignal(ctx context.Context, tx pgx.Tx, ref RunRef, event string, payload []byte) (map[string]any, error) {
	if s.PII == nil || len(payload) == 0 {
		return signalPayload(event, payload), nil
	}
	v, err := expr.DecodeJSON(payload)
	if err != nil {
		return nil, err
	}
	taint := pii.Taint{}
	opened, err := pii.Open(ctx, s.PII, tx, ref.TenantID, v, taint)
	if err != nil {
		return nil, err
	}
	c, err := s.signalCipher(ctx, tx, ref.ID)
	if err != nil {
		return nil, err
	}
	sealed, err := s.sealPayload(ctx, tx, c, ref.TenantID, opened, nil, taint, nil)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(sealed)
	if err != nil {
		return nil, err
	}
	return signalPayload(event, raw), nil
}

// stringPaths are the places of every string in v, as paths under prefix
// of category cat (an array's items as "*"): in a customer's run, the text
// an AI step answered and a child run is given are sealed whole, under
// the customer, whatever they hold.
func stringPaths(v any, prefix []string, cat string) []pii.Path {
	var out []pii.Path
	seen := map[string]bool{}
	var walk func(v any, segs []string)
	walk = func(v any, segs []string) {
		switch t := v.(type) {
		case map[string]any:
			if pii.IsEnvelope(t) {
				return
			}
			for k, x := range t {
				walk(x, append(append([]string{}, segs...), k))
			}
		case []any:
			for _, x := range t {
				walk(x, append(append([]string{}, segs...), "*"))
			}
		case string:
			key := strings.Join(segs, "\x00")
			if t != "" && !seen[key] {
				seen[key] = true
				out = append(out, pii.Path{Segments: segs, Category: cat})
			}
		}
	}
	walk(v, prefix)
	return out
}

// tableStep is a xenibase@1 step whose rows may be sealed column by
// column (datatables.StepRows): its connection, the run's environment,
// its action and resolved input, and whether its output is being sealed
// (or its input).
type tableStep struct {
	connection, env, action string
	input                   any
	output                  bool
}

// tableRows is the tableStep of a scheduled connector step, nil for any
// other. A capability step keeps its rail's declarations.
func tableRows(p history.ScheduledPayload, env string, output bool) *tableStep {
	id, _, _ := strings.Cut(p.Connector, "@")
	if id != datatables.Connector || p.Capability != nil {
		return nil
	}
	return &tableStep{connection: p.Connection, env: env, action: p.Action, input: p.Input, output: output}
}

// sealTableRows seals a data table step's rows column by column in v (a
// payload as JSON values, with its input or output at the top): only the
// table's personal columns, and fields its definition does not name. The
// declared paths of the places it sealed are dropped from paths. A place
// it could not seal so (rows that are not records, or more values than
// are sealed one by one) keeps its declared path, which seals it whole,
// as does every step StepRows leaves to the connector's declaration.
func sealTableRows(ctx context.Context, c pii.Cipher, tx pgx.Tx, tenant uuid.UUID, v any, ts *tableStep, paths []pii.Path, taint pii.Taint) (any, []pii.Path, error) {
	if c == nil || ts == nil {
		return v, paths, nil
	}
	places, ok, err := datatables.StepRows(ctx, tx, ts.connection, ts.env, ts.action, ts.input, ts.output)
	if err != nil || !ok {
		return v, paths, err
	}
	root := "input"
	if ts.output {
		root = "output"
	}
	for _, pl := range places {
		segs := append([]string{root}, pl.Segments...)
		out, done, err := pii.SealFields(ctx, c, tx, tenant, v, segs, pl.Personal, "other", taint)
		if err != nil {
			return nil, nil, err
		}
		if !done {
			continue
		}
		v = out
		paths = slices.DeleteFunc(slices.Clone(paths), func(p pii.Path) bool { return slices.Equal(p.Segments, segs) })
	}
	return v, paths, nil
}

// redactText masks personal data in the free text of a worker result:
// a failure's message and a code step's log lines. Values the run already
// holds as personal data (its sealed inputs and earlier outputs, in taint)
// are masked where they appear exactly (S22); then the pattern masks catch
// what looks like an email, phone number, BVN, NIN or card.
func redactText(v any, taint pii.Taint) {
	m, ok := v.(map[string]any)
	if !ok {
		return
	}
	if e, ok := m["error"].(map[string]any); ok {
		if msg, ok := e["message"].(string); ok {
			e["message"] = pii.Redact(taint.RedactText(msg))
		}
	}
	if logs, ok := m["logs"].([]any); ok {
		for i, l := range logs {
			if s, ok := l.(string); ok {
				logs[i] = pii.Redact(taint.RedactText(s))
			}
		}
	}
}

// connectorPIIPaths are the input fields a connector action declares as PII.
func (s *Store) connectorPIIPaths(ctx context.Context, tenant uuid.UUID, p history.ScheduledPayload) ([]pii.Path, error) {
	if s.Registry == nil || p.Connector == "" {
		return nil, nil
	}
	reg, err := s.Registry.For(ctx, tenant.String())
	if err != nil {
		return nil, err // never write a payload whose personal fields are unknown
	}
	c, ok := reg.Get(p.Connector)
	if !ok {
		return nil, nil
	}
	var out []pii.Path
	for _, f := range c.Manifest.Actions[p.Action].PII {
		if _, isOutput := connector.OutputPIIPath(f.Field); isOutput {
			continue // sealed when the result is written (outputPIIPaths)
		}
		out = append(out, pii.Path{Segments: append([]string{"input"}, connector.InputPIIPath(f.Field)...), Category: piiCategory(f.Category)})
	}
	if p.Capability != nil {
		out = append(out, capabilityInputPaths(p.Capability.Uses)...)
	}
	return out, nil
}

// outputPIIPaths are the output places a connector action declares as PII,
// as they sit in a StepCompleted payload.
func outputPIIPaths(c *connector.Connector, action string) []pii.Path {
	if c == nil {
		return nil
	}
	var out []pii.Path
	for _, f := range c.Manifest.Actions[action].PII {
		if segs, ok := connector.OutputPIIPath(f.Field); ok {
			out = append(out, pii.Path{Segments: append([]string{"output"}, segs...), Category: piiCategory(f.Category)})
		}
	}
	return out
}

func piiCategory(c string) string {
	if c == "" {
		return "other"
	}
	return c
}

// openHistory decrypts sealed values for decide and the worker, inside the
// transaction, and returns the personal values seen.
func (s *Store) openHistory(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, hist []history.Event) ([]history.Event, pii.Taint, error) {
	return s.openHistoryInto(ctx, tx, tenant, hist, pii.Taint{})
}

// openHistoryInto is openHistory adding what it opens to taint.
func (s *Store) openHistoryInto(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, hist []history.Event, taint pii.Taint) ([]history.Event, pii.Taint, error) {
	if s.PII == nil {
		return hist, taint, nil
	}
	out := make([]history.Event, len(hist))
	for i, e := range hist {
		out[i] = e
		if !bytes.Contains(e.Payload, []byte(`"$pii"`)) {
			continue
		}
		v, err := expr.DecodeJSON(e.Payload)
		if err != nil {
			return nil, nil, err
		}
		opened, err := pii.Open(ctx, s.PII, tx, tenant, v, taint)
		if err != nil {
			return nil, nil, err
		}
		raw, err := json.Marshal(opened)
		if err != nil {
			return nil, nil, err
		}
		out[i].Payload = raw
	}
	return out, taint, nil
}

// OpenedHistory returns a run's history with personal data decrypted, for
// replay checks and for callers holding pii.reveal.
func (s *Store) OpenedHistory(ctx context.Context, ref RunRef) ([]history.Event, error) {
	var h []history.Event
	err := dbTx(ctx, s, ref.TenantID, func(tx pgx.Tx) error {
		raw, err := History(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		h, _, err = s.openHistory(ctx, tx, ref.TenantID, raw)
		return err
	})
	return h, err
}

// OpenedHistoryWithTaint is OpenedHistory also returning the personal
// values it opened, so a caller (the repair service) can make sure none of
// them leaves in text derived from the history.
func (s *Store) OpenedHistoryWithTaint(ctx context.Context, ref RunRef) ([]history.Event, pii.Taint, error) {
	var h []history.Event
	var taint pii.Taint
	err := dbTx(ctx, s, ref.TenantID, func(tx pgx.Tx) error {
		raw, err := History(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		h, taint, err = s.openHistory(ctx, tx, ref.TenantID, raw)
		return err
	})
	return h, taint, err
}

// aiTextPaths are the texts in an ai step's question that contain a known
// personal value (decision 0050): the prompt, or an input string built
// from personal data, sealed whole in history. The model sees them with
// the personal data masked.
func aiTextPaths(p history.ScheduledPayload, taint pii.Taint) []pii.Path {
	if p.Queue != "ai" {
		return nil
	}
	var out []pii.Path
	var walk func(v any, segs []string)
	walk = func(v any, segs []string) {
		switch t := v.(type) {
		case map[string]any:
			for k, x := range t {
				walk(x, append(append([]string{}, segs...), k))
			}
		case string:
			if _, whole := taint["s:"+t]; whole {
				return // sealed as the value it is
			}
			if cat, ok := taint.Within(t); ok {
				out = append(out, pii.Path{Segments: segs, Category: cat})
			}
		}
	}
	walk(p.Input, []string{"input"})
	return out
}

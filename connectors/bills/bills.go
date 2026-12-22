// Package bills is the bills platform connector (docs/spec/business-links.md
// §6.2): what the pay-linked-bill workflow records about a bill's payment,
// on every path it can end on (paid, failed, rejected, or unknown when the
// bank never said).
// Like the riders connector it acts on Taskiem's own records, for the
// tenant of the run calling it (connector.CallerFrom), never one named in
// its input, and only on the payment that run was started to pay.
package bills

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/links"
)

//go:embed manifest.yaml
var manifest []byte

// Ops is what the action calls.
type Ops interface {
	CheckBillPayment(ctx context.Context, tenant, run, payment uuid.UUID, in links.BillPaymentCheck) (links.BillPayment, error)
	// FinishBillPaymentOfRun records how the payment the run was started
	// to pay went; a payment that is not the run's is not found.
	FinishBillPaymentOfRun(ctx context.Context, tenant, run, payment uuid.UUID, status, accountName string) (links.BillPayment, error)
}

// New returns the connector; ops nil makes the action fail plainly.
//
// Its writes act in prod alone (connector.ProdOnly): the bills are the
// business's real ones, whatever environment a run is in.
func New(ops Ops) *connector.Connector {
	m := connector.MustParse(manifest)
	a := &actions{ops: ops}
	return connector.ProdOnly(&connector.Connector{Manifest: m, Actions: map[string]connector.Action{
		"finish_bill_payment": connector.ActionFunc(a.finish),
		"check":               connector.ActionFunc(a.check),
	}})
}

type actions struct{ ops Ops }

func (a *actions) finish(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ok := connector.CallerFrom(ctx)
	if !ok {
		return connector.Response{}, fmt.Errorf("bills actions run only in a workflow run: %w", effects.ErrFatal)
	}
	if a.ops == nil {
		return connector.Response{}, fmt.Errorf("bills are not available on this deployment: %w", effects.ErrFatal)
	}
	id, err := uuid.Parse(fmt.Sprint(req.Input["payment_id"]))
	if err != nil {
		return connector.Response{}, fmt.Errorf("payment_id is a bill payment's id: %w", effects.ErrFatal)
	}
	status, _ := req.Input["status"].(string)
	name, _ := req.Input["account_name"].(string)
	p, err := a.ops.FinishBillPaymentOfRun(ctx, c.Tenant, c.Run, id, status, name)
	switch {
	case errors.Is(err, links.ErrNotFound):
		return connector.Response{}, fmt.Errorf("no such payment of a bill for this run to record: %w", effects.ErrFatal)
	case errors.Is(err, links.ErrInvalid):
		return connector.Response{}, fmt.Errorf("%s: %w", err.Error(), effects.ErrFatal)
	case err != nil:
		return connector.Response{}, err
	}
	return connector.Response{Output: map[string]any{"payment_id": p.ID.String(), "status": p.Status, "bill": p.Reference}}, nil
}

// check holds the run to the bill payment it names, before it is approved
// or paid (security audit, finding PAY-4).
func (a *actions) check(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ok := connector.CallerFrom(ctx)
	if !ok {
		return connector.Response{}, fmt.Errorf("bills actions run only in a workflow run: %w", effects.ErrFatal)
	}
	if a.ops == nil {
		return connector.Response{}, fmt.Errorf("bills are not available on this deployment: %w", effects.ErrFatal)
	}
	id, err := uuid.Parse(fmt.Sprint(req.Input["payment_id"]))
	if err != nil {
		return connector.Response{}, fmt.Errorf("payment_id is a bill payment's id: %w", effects.ErrFatal)
	}
	in := links.BillPaymentCheck{}
	switch n := req.Input["amount_kobo"].(type) {
	case int:
		in.AmountKobo = int64(n)
	case int64:
		in.AmountKobo = n
	case float64:
		if n == float64(int64(n)) {
			in.AmountKobo = int64(n)
		}
	case json.Number:
		in.AmountKobo, _ = n.Int64()
	}
	in.BankCode, _ = req.Input["bank_code"].(string)
	in.AccountNumber, _ = req.Input["account_number"].(string)
	in.Token, _ = req.Input["token"].(string)
	p, err := a.ops.CheckBillPayment(ctx, c.Tenant, c.Run, id, in)
	switch {
	case errors.Is(err, links.ErrNotFound):
		return connector.Response{}, fmt.Errorf("no such payment of a bill: %w", effects.ErrFatal)
	case errors.Is(err, links.ErrInvalid):
		return connector.Response{}, fmt.Errorf("%s: %w", err.Error(), effects.ErrFatal)
	case err != nil:
		return connector.Response{}, err
	}
	return connector.Response{Output: map[string]any{"payment_id": p.ID.String(), "status": p.Status, "bill": p.Reference}}, nil
}

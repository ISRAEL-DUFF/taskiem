package connector

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"
)

// Remote trigger registration (decision 0021). A trigger whose manifest
// says registration: remote is set up at the provider by Taskiem: when a
// workflow using it is deployed, the connector's Registrar creates the
// provider's subscription (a webhook pointed at Taskiem's ingest URL),
// updates it on a redeploy, and deletes it when the workflow leaves the
// environment. The engine (engine/remote) records the intent before every
// call and reconciles until the provider agrees; the connector only speaks
// the provider's API.

// RemoteSpec is the subscription Taskiem wants the provider to hold.
type RemoteSpec struct {
	// Name tags the subscription as Taskiem's and is unique to it, so it
	// can be found again when Taskiem crashed between creating it and
	// recording its id. Providers keep it as the subscription's name or
	// description.
	Name string
	// URL is where the provider delivers: Taskiem's ingest URL for this
	// subscription.
	URL string
	// Events are the events the workflow subscribes to (empty: all the
	// trigger sends).
	Events []string
	// Options are the workflow's trigger options, checked against the
	// manifest trigger's options schema.
	Options map[string]any
}

// RemoteState is what the provider holds.
type RemoteState struct {
	ID   string // the provider's id for the subscription
	Name string
	// Secret is the signing secret, when the provider just returned one
	// (on create or rotation); empty otherwise. Taskiem keeps it in the
	// vault and never shows it.
	Secret string
	// Status is the provider's view, mapped to one of RemoteHealthy,
	// RemoteFailing, RemotePaused or RemoteBroken; empty when unknown.
	Status string
	Reason string
	// ExpiresAt is when the provider lets the subscription lapse unless it
	// is renewed (Zoho CRM's watches); zero when it never does. Taskiem
	// applies the subscription again (Update) before then, so Update must
	// renew it.
	ExpiresAt time.Time
}

// Remote statuses. RemoteMissing is Taskiem's: the provider no longer has
// the subscription.
const (
	RemoteHealthy = "healthy"
	RemoteFailing = "failing"
	RemotePaused  = "paused"
	RemoteBroken  = "broken"
	RemoteMissing = "missing"
)

// RemoteCall is what a Registrar gets for one call: the connection's
// credentials and an egress-guarded client.
type RemoteCall struct {
	Credentials map[string]string
	HTTP        *http.Client
	// Rotate stores credentials a connector refreshes (Zoho's access
	// tokens), as Request.Rotate does for actions; nil where they cannot
	// be stored.
	Rotate func(ctx context.Context, fn RotateFunc) (map[string]string, error)
}

// Request is the call as an action's request, for registrars that share
// an action's client.
func (c RemoteCall) Request() Request {
	return Request{Credentials: c.Credentials, HTTP: c.HTTP, Rotate: c.Rotate}
}

// Registrar manages a trigger's subscriptions at the provider. Errors wrap
// the effects sentinels, as action errors do; ErrNotFound means the
// provider has no such subscription.
type Registrar interface {
	// Create makes the subscription and returns it with its secret.
	Create(ctx context.Context, c RemoteCall, spec RemoteSpec) (RemoteState, error)
	// Update makes an existing subscription match spec and repairs it
	// (resumes a paused one, reinstalls a broken one) where the provider
	// allows. ErrNotFound: it is gone, create it again.
	Update(ctx context.Context, c RemoteCall, id string, spec RemoteSpec) (RemoteState, error)
	// Get reads it. ErrNotFound: it is gone.
	Get(ctx context.Context, c RemoteCall, id string) (RemoteState, error)
	// Find looks a subscription up by its Name; ok is false when there is none.
	Find(ctx context.Context, c RemoteCall, name string) (st RemoteState, ok bool, err error)
	// RotateSecret replaces its signing secret and returns the new one
	// (for a subscription Taskiem found but whose secret it never saw).
	RotateSecret(ctx context.Context, c RemoteCall, id string) (string, error)
	// Delete removes it. A subscription already gone is not an error.
	Delete(ctx context.Context, c RemoteCall, id string) error
}

// EventCall is what an Enricher gets: the workflow's trigger options, and
// Connect, which loads the connection's credentials (a recorded secret
// read) and an egress-guarded client for its hosts, for an enricher that
// has to call the provider.
type EventCall struct {
	Options map[string]any
	Connect func() (map[string]string, *http.Client, error)
}

// Enricher completes a verified delivery before the runs it starts are
// recorded (a provider that leaves large records out, for example). It
// returns the body the run sees. A retryable or unknown-outcome error
// refuses the delivery so the provider sends it again; a fatal one is the
// connector's to describe in the body it returns instead.
type Enricher func(ctx context.Context, c EventCall, body any) (any, error)

// Confirmer confirms a delivery with the provider itself before anything
// is delivered: the trigger's own signal, the rail's normalised event (and
// so the money log, an invoice or an order marked paid) and the runs it
// starts. It is for triggers whose verify scheme signs nothing (a fixed
// header or token: whoever knows it can write any body), where the
// provider's own record, read with the connection's key, is the proof. It
// returns the body as that record confirms it. ErrUnconfirmed refuses the
// delivery (401): the provider has no such record, or its record says
// something else. Any other error asks the provider to send it again (503).
type Confirmer func(ctx context.Context, c EventCall, body any) (any, error)

// ErrUnconfirmed is a delivery the provider's own record does not bear out.
var ErrUnconfirmed = errors.New("not confirmed by the provider")

// SignsNothing reports whether a verify scheme proves only that the
// sender knows a fixed value, binding neither the body nor the time: a
// rail's money events heard through such a trigger need a Confirmer.
func SignsNothing(scheme string) bool {
	return slices.Contains([]string{"header_secret", "bearer", "body_token", "query_secret", "path_secret"}, scheme)
}

// Keyer gives a verified delivery's dedup key from what only the
// connector can read (a notification encrypted to the business), in place
// of the manifest's dedup expression: a provider that re-signs a retry
// sends another envelope for the same event, so a key read from the
// envelope would take the retry for news. An empty key leaves the
// manifest's; an error refuses the delivery (503) so the provider sends
// it again.
type Keyer func(ctx context.Context, c EventCall, body any) (string, error)

package moneyout

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/wd"
)

// A step reaches outside with what the business holds in one of two ways
// (the founder's decision of 21 December 2026):
//
//   - it sends a credential outward (Credential): an http step that
//     writes with a secret or a connection, a container step given a
//     secret or let out to any host, a write of a connector Taskiem did
//     not ship that an owner marked as moving no money. An owner
//     publishes it, with a passkey; it runs with no approval;
//   - it sends money out, or may (Money): what Action and Capability say,
//     such an http or container step whose host is a payment provider's,
//     and a write of a connector Taskiem did not ship that no owner
//     marked. An owner publishes it, with a passkey, and
//     each run waits for an approval given with one.
//
// Classify is the one rule. The publish check (api) asks it of the step
// as written; the worker (engine/runtime) asks it again of what the run is
// about to send, so the two cannot disagree, and a version published
// before the rule is still held to it. An http step's address that is an
// expression is not known as written: it is published as one that sends a
// credential outward, and the run, which knows the address, decides
// whether it pays (the founder's decision of 22 December 2026). Unsettled
// names such a step, so an approval before it is voted with a passkey.

// Tier is how a step reaches outside with what the business holds.
type Tier int

const (
	// None: the step sends no credential outward and no money out.
	None Tier = iota
	// Credential: the step sends a credential outward.
	Credential
	// Money: the step sends money out, or may.
	Money
)

// Scope is what a business has said and set that the rule reads.
type Scope struct {
	// NoMoney are the connectors an owner marked as moving no money, each
	// with the digest (Digest) of the connector as it was when marked.
	NoMoney map[string]string
	// Egress is the business's allow-list of outside hosts, where the step
	// runs; EgressKnown says it was read. Not known, a container that
	// declares no hosts may reach anything.
	Egress      []string
	EgressKnown bool
}

// scoped is a Lookup that carries a business's Scope, so every reader of
// the rule that is handed the business's connectors is handed its marks.
type scoped struct {
	connector.Lookup
	sc Scope
}

// In is reg with sc: the rule asked of it reads the business's marks and
// allow-list. A Lookup without one has no marks and no known allow-list,
// which holds a step to the stricter answer.
func In(reg connector.Lookup, sc Scope) connector.Lookup {
	if s, ok := reg.(scoped); ok {
		reg = s.Lookup
	}
	return scoped{Lookup: reg, sc: sc}
}

func scopeOf(reg connector.Lookup) Scope {
	if s, ok := reg.(scoped); ok {
		return s.sc
	}
	return Scope{}
}

// Sent is what a run is about to send for a step, where it knows more
// than the definition: the connector version the run holds and the action
// (a compensation's is not the step's), an http step's address once its
// expressions were worked out. The publish check has none.
type Sent struct {
	Manifest *connector.Manifest
	Action   string
	// URL is the http step's address as it will be called. URLHidden says
	// the run does not know it yet (it is read from a secret when sent).
	URL       string
	URLHidden bool
}

// Classify is the tier of a step: as written (sent nil), or as a run is
// about to send it.
func Classify(st *wd.Step, reg connector.Lookup, sent *Sent) Tier {
	if st == nil {
		return None
	}
	sc := scopeOf(reg)
	if sent != nil && sent.Manifest != nil {
		return connectorTier(sent.Manifest, sent.Action, sc)
	}
	switch st.Type {
	case "capability":
		if Capability(st.Uses) {
			return Money
		}
	case "connector":
		c, ok := reg.Get(st.Connector)
		if !ok {
			// A connector Taskiem cannot find: a paying capability's step
			// counts, and so does any step of a connector it did not ship.
			id, _, _ := strings.Cut(st.Connector, "@")
			if st.Capability != nil && Capability(st.Capability.Uses) || !connector.BuiltIn(id) {
				return Money
			}
			return None
		}
		tier := connectorTier(c.Manifest, st.Action, sc)
		if st.Compensate != nil {
			tier = max(tier, connectorTier(c.Manifest, st.Compensate.Action, sc))
		}
		return tier
	case "http":
		return httpTier(st, sent)
	case "container":
		return containerTier(st, sc)
	}
	return None
}

// connectorTier is the tier of one action of a connector.
func connectorTier(m *connector.Manifest, action string, sc Scope) Tier {
	if Action(m, action) {
		return Money
	}
	if connector.BuiltIn(m.ID) {
		return None
	}
	// A connector Taskiem did not ship: what its write does is its
	// author's to say, whatever category the manifest names.
	if a, ok := m.Actions[action]; ok && !a.Class.IsWrite() {
		return None
	}
	if Marked(m, sc) {
		return Credential
	}
	return Money
}

// Marked reports whether an owner's mark that a connector moves no money
// holds for the connector as it is: marked, unchanged in its hosts and
// write actions since, and reaching no payment provider.
func Marked(m *connector.Manifest, sc Scope) bool {
	d, ok := sc.NoMoney[m.ID]
	return ok && d == Digest(m) && ReachesPayment(m) == ""
}

// ReachesPayment is a host of a connector that is a payment provider's,
// or may be one, or "": such a connector is not marked as moving no money.
func ReachesPayment(m *connector.Manifest) string {
	for _, h := range m.Hosts() {
		if strings.HasPrefix(h, "${connection.") {
			// A host a connection names: any the connector allows.
			if len(m.ConnectionHosts) == 0 {
				return h
			}
			continue
		}
		if MayReachPayment(h) {
			return h
		}
	}
	for _, h := range m.ConnectionHosts {
		if MayReachPayment(h) {
			return h
		}
	}
	return ""
}

// Digest names a connector by what an owner's mark is given for: the
// hosts it may reach and its actions that write. A version with another
// host or another write has another digest, and the mark no longer holds.
func Digest(m *connector.Manifest) string {
	var writes []string
	for name, a := range m.Actions {
		if a.Class.IsWrite() {
			writes = append(writes, name)
		}
	}
	slices.Sort(writes)
	hosts := m.Hosts()
	slices.Sort(hosts)
	conn := slices.Clone(m.ConnectionHosts)
	slices.Sort(conn)
	raw, _ := json.Marshal(map[string]any{"id": m.ID, "hosts": hosts, "connection_hosts": conn, "writes": writes})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

var exprs = expr.MustNew()

// HTTPAuthored is an http step's request as its author wrote it.
func HTTPAuthored(c *wd.HTTPConfig) map[string]any {
	cfg := map[string]any{"method": c.Method, "url": c.URL}
	if c.Headers != nil {
		cfg["headers"] = c.Headers
	}
	if c.Query != nil {
		cfg["query"] = c.Query
	}
	if c.Body != nil {
		cfg["body"] = c.Body
	}
	if c.IdempotencyHeader != "" {
		cfg["idempotency_header"] = c.IdempotencyHeader
	}
	return cfg
}

// readMethods are the http methods that only read.
var readMethods = []string{"GET", "HEAD"}

// httpTier is the tier of an http step. One that only reads, or carries
// no secret and no connection, is None. One that writes with either sends
// a credential outward; to a payment provider it may be a payment. As
// written, an address that is an expression is not known, and the run
// decides; an address that cannot be read at all is held as one that pays.
func httpTier(st *wd.Step, sent *Sent) Tier {
	if st.HTTP == nil {
		return None
	}
	// A request that carries a body, or says it writes, is no read
	// whatever its method.
	if slices.Contains(readMethods, st.HTTP.Method) && st.HTTP.Body == nil && !strings.Contains(st.HTTP.Class, "write") {
		return None
	}
	if st.Connection == "" && len(exprs.SecretPaths(HTTPAuthored(st.HTTP))) == 0 {
		return None
	}
	var host string
	switch {
	case sent != nil && sent.URLHidden:
	case sent != nil:
		host = hostOf(sent.URL)
	case expr.IsExpr(st.HTTP.URL):
		return Credential
	default:
		host = hostOf(st.HTTP.URL)
	}
	if host == "" || PaymentHost(host) {
		return Money
	}
	return Credential
}

// Unsettled reports whether st is an http step that sends a credential
// outward to an address not known as written: the run decides whether it
// pays.
func Unsettled(st *wd.Step) bool {
	return st != nil && st.Type == "http" && st.HTTP != nil && expr.IsExpr(st.HTTP.URL) && httpTier(st, nil) != None
}

// containerTier is the tier of a container step. One given no secret, no
// connection and no way out is None. Any other sends a credential outward
// (or can, with what its image holds); one that may reach a payment
// provider may pay. The hosts it may reach are those it declares, or the
// business's allow-list when it declares none.
func containerTier(st *wd.Step, sc Scope) Tier {
	c := st.Container
	if c == nil {
		return None
	}
	out := c.Network == "egress"
	if !out && len(c.Secrets) == 0 && st.Connection == "" {
		return None
	}
	if !out {
		return Credential
	}
	hosts := c.Hosts
	if len(hosts) == 0 {
		if !sc.EgressKnown {
			return Money
		}
		hosts = sc.Egress
	}
	if slices.ContainsFunc(hosts, MayReachPayment) {
		return Money
	}
	return Credential
}

// Found is a step the rule holds, with its tier.
type Found struct {
	ID   string
	Tier Tier
}

// Held are the steps of a definition that send a credential outward or
// money out, as written.
func Held(def *wd.Definition, reg connector.Lookup) []Found {
	var out []Found
	def.Walk(func(st *wd.Step) {
		if t := Classify(st, reg, nil); t != None {
			out = append(out, Found{ID: st.ID, Tier: t})
		}
	})
	return out
}

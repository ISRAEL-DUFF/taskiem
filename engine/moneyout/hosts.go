package moneyout

import (
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
)

// paymentDomains are the registrable domains of the payment providers
// Taskiem knows: a request that writes there with one of the business's
// keys can be a payment. Each stands for itself and every host under it.
// The hosts of Taskiem's own payments connectors are all here (a test
// reads their manifests), with the providers a business is most likely to
// hold a key for.
var paymentDomains = []string{
	// Taskiem's own payments connectors, and airtime bought from a balance.
	"paystack.co", "flutterwave.com", "monnify.com", "moniepoint.com", "lenco.co", "breet.io",
	"interswitchng.com", "opaycheckout.com", "opayweb.com", "getanchor.co", "remita.net",
	"systemspecsng.com", "remitademo.net", "safaricom.co.ke", "mtn.com", "synledger.name.ng", "ispend.name.ng",
	"africastalking.com",
	// The same providers' other addresses, and others.
	"paystack.com", "flutterwave.cloud", "ravepay.co", "lenco.ng", "breet.app",
	"korapay.com", "korahq.com", "squadco.com", "interswitchgroup.com", "interswitch.com", "quickteller.com",
	"opayapi.com", "opay-inc.com", "opaynigeria.com", "palmpay.com", "palmpay-inc.com", "palmpay.app",
	"stripe.com", "wise.com", "transferwise.com",
}

var (
	moreMu   sync.RWMutex
	morePaid []string
)

// AlsoPaymentHost adds a host to the payment providers' for this process,
// and returns what takes it off again: for a deployment that knows another
// provider, and for a test whose provider listens on a local address. It
// only ever adds: nothing takes a host off the list above.
func AlsoPaymentHost(host string) (remove func()) {
	host = cleanHost(host)
	moreMu.Lock()
	morePaid = append(morePaid, host)
	moreMu.Unlock()
	return func() {
		moreMu.Lock()
		defer moreMu.Unlock()
		if i := slices.Index(morePaid, host); i >= 0 {
			morePaid = slices.Delete(morePaid, i, i+1)
		}
	}
}

func paymentList() []string {
	moreMu.RLock()
	defer moreMu.RUnlock()
	return append(slices.Clone(paymentDomains), morePaid...)
}

func cleanHost(h string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(h), "."))
}

// PaymentHost reports whether host is a payment provider's: one of the
// domains known, or a host under one. An address given as a number on the
// open internet names nobody, so it is held as one: whose it is cannot be
// read. One on the machine or a private network is not.
func PaymentHost(host string) bool {
	host = cleanHost(host)
	if host == "" {
		return false
	}
	if ip, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil {
		ip = ip.Unmap()
		if !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()) {
			return true
		}
	}
	for _, d := range paymentList() {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// MayReachPayment reports whether an allow-list entry (a host, or
// "*.domain" for every host under one) lets a step reach a payment
// provider. An entry that is no host at all (a placeholder, an address
// with a scheme) may: what it stands for is not known.
func MayReachPayment(entry string) bool {
	entry = cleanHost(entry)
	suffix, wild := strings.CutPrefix(entry, "*.")
	if !wild {
		if entry == "" || strings.ContainsAny(entry, "${}/*: ") {
			return true
		}
		return PaymentHost(entry)
	}
	if suffix == "" || strings.ContainsAny(suffix, "${}/*: ") {
		return true
	}
	for _, d := range paymentList() {
		// Hosts under the entry's domain and hosts of the provider overlap
		// when one domain is the other, or lies under it.
		if suffix == d || strings.HasSuffix(suffix, "."+d) || strings.HasSuffix(d, "."+suffix) {
			return true
		}
	}
	return false
}

// hostOf is the host a written address names, or "" when it names none
// that can be read.
func hostOf(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	return cleanHost(u.Hostname())
}

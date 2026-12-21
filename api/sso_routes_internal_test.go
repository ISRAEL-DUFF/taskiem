package api

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// TestSSOPersonRoutesAreListed walks the router. Every route about the
// person (/v1/me, /v1/auth, and a field agent's own work under /v1/agent)
// is one of three things, and a route added
// later fails here until someone says which:
//
//   - a door before signing in, which no session reaches (beforeSignIn);
//   - one of the few a single sign-on session may reach (ssoMayReach,
//     which must say the same as ssoAllowed, each with its reason);
//   - refused to a single sign-on session, as every other one is.
func TestSSOPersonRoutesAreListed(t *testing.T) {
	// The doors before signing in: registered outside the authenticated
	// group, so no session is asked for.
	beforeSignIn := map[string]bool{}
	for _, r := range []string{
		"POST /v1/auth/login", "POST /v1/auth/passkey/options", "POST /v1/auth/passkey", "POST /v1/auth/password/forgot", "POST /v1/auth/password/reset",
		"POST /v1/auth/chat/start", "POST /v1/auth/chat/verify", "POST /v1/auth/chat/link/peek", "POST /v1/auth/chat/link",
		"POST /v1/auth/phone/start", "POST /v1/auth/phone/verify", "POST /v1/auth/phone/create",
		"POST /v1/auth/invitation/options", "POST /v1/auth/invitation/accept", "POST /v1/auth/email/confirm",
		"POST /v1/auth/sso/discover", "GET /v1/auth/sso/{id}/start", "GET /v1/auth/sso/oidc/callback", "POST /v1/auth/sso/saml/acs", "GET /v1/auth/sso/saml/{id}/metadata",
	} {
		beforeSignIn[r] = true
	}
	// What a business-only session needs, and why.
	ssoMayReach := map[string]string{
		"GET /v1/me":                       "who the session is",
		"GET /v1/me/businesses":            "the switcher, which shows the business it is in",
		"POST /v1/me/switch":               "answers for itself: a single sign-on session moves nowhere (switch.go)",
		"POST /v1/me/terms":                "agreeing to the terms before working",
		"POST /v1/auth/logout":             "signing out",
		"GET /v1/me/notification-settings": "how they hear from this business",
		"PUT /v1/me/notification-settings": "how they hear from this business",
		"POST /v1/me/step-up/options":      "step-up for this business's approvals and publishing",
		"POST /v1/me/passkeys/options":     "the second way a business may require; asks a proof of the person's own (proveFactor)",
		"POST /v1/me/passkeys":             "the second way a business may require; spends the challenge that proof gave",
		"POST /v1/me/totp":                 "this business's authenticator; asks a proof of the person's own (proveFactor)",
		"POST /v1/me/totp/confirm":         "this business's authenticator",
		"DELETE /v1/me/totp":               "this business's authenticator; asks its current code",
		"POST /v1/me/email/verify":         "the emailed link is the authority",
		"POST /v1/me/email/verify/resend":  "sends that link again, to the account's own address only",
	}
	for r := range ssoAllowed {
		if ssoMayReach[r] == "" {
			t.Errorf("ssoAllowed lets a single sign-on session reach %s, which this test does not list with a reason", r)
		}
	}
	for r := range ssoMayReach {
		if !ssoAllowed[r] {
			t.Errorf("this test lists %s, which ssoAllowed does not allow: remove it", r)
		}
	}

	registered := map[string]bool{}
	var unsaid []string
	err := chi.Walk((&Server{AllowSignup: true, Ingest: http.NotFoundHandler(), Static: http.NotFoundHandler()}).Handler().(chi.Routes),
		func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
			route = strings.TrimSuffix(route, "/")
			if route != "/v1/me" && !strings.HasPrefix(route, "/v1/me/") && !strings.HasPrefix(route, "/v1/auth/") && route != "/v1/agent" && !strings.HasPrefix(route, "/v1/agent/") {
				return nil
			}
			name := method + " " + route
			registered[name] = true
			// The route as a request would spell it.
			path := route
			for strings.Contains(path, "{") {
				i, j := strings.Index(path, "{"), strings.Index(path, "}")
				path = path[:i] + "x" + path[j+1:]
			}
			switch {
			case beforeSignIn[name], ssoMayReach[name] != "":
				if beforeSignIn[name] && ssoMayReach[name] != "" {
					t.Errorf("%s is listed twice", name)
				}
			case !ssoRefused(method, path):
				unsaid = append(unsaid, name)
			}
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(unsaid)
	for _, r := range unsaid {
		t.Errorf("%s is about the person, and is neither refused to a single sign-on session nor listed as one it may reach", r)
	}
	for r := range beforeSignIn {
		if !registered[r] {
			t.Errorf("this test lists %s as a door before signing in, which is not a route: remove it", r)
		}
	}
	for r := range ssoMayReach {
		if !registered[r] {
			t.Errorf("this test lists %s, which is not a route: remove it", r)
		}
	}

	// The rule is the address: the PIN's second address, the person's
	// phones and code sign-in are shut with no list naming them.
	for _, r := range [][2]string{{"DELETE", "/v1/me/whatsapp/pin"}, {"PUT", "/v1/me/chat-signin"}, {"GET", "/v1/me/devices"}, {"DELETE", "/v1/me/devices/x"},
		{"GET", "/v1/me/passkeys"}, {"GET", "/v1/me/whatsapp"}, {"DELETE", "/v1/me/telegram"}, {"GET", "/v1/me/slack"}, {"GET", "/v1/me/a-route-added-later"},
		{"POST", "/v1/auth/second-proof/password"}, {"GET", "/v1/people/x"}, {"POST", "/v1/discover/search"},
		{"GET", "/v1/agent/me"}, {"GET", "/v1/agent/sessions"}, {"POST", "/v1/agent/sessions/x/end"}, {"GET", "/v1/agent/a-route-added-later"}} {
		if !ssoRefused(r[0], r[1]) {
			t.Errorf("%s %s is open to a single sign-on session", r[0], r[1])
		}
	}
	for _, r := range [][2]string{{"GET", "/v1/workflows"}, {"GET", "/v1/members"}, {"GET", "/v1/me/"}, {"GET", "/v1/agent-visits"}, {"POST", "/v1/agent-visits"}} {
		if ssoRefused(r[0], r[1]) {
			t.Errorf("%s %s is shut to a single sign-on session", r[0], r[1])
		}
	}
}

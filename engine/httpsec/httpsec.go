// Package httpsec sets the security headers every Taskiem HTTP listener
// sends: the API and console, and the edge that receives webhooks.
package httpsec

import (
	"net/http"
	"strings"
)

// CSP is the Content-Security-Policy sent with every response.
const CSP = "default-src 'self'; script-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

// OCRCSP is CSP for the browser's photo reader (/ocr/ in the web app):
// its worker compiles WebAssembly, which a worker may do only under its
// own response's policy ('wasm-unsafe-eval'; still no eval). The app's
// pages are not given it.
const OCRCSP = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

// AppCSP is CSP that may also frame frames, origins like
// https://forms.example.com: the public host's previews of a look (N13).
func AppCSP(frames []string) string {
	if len(frames) == 0 {
		return CSP
	}
	return CSP + "; frame-src 'self' " + strings.Join(frames, " ")
}

// Set writes the security headers to h.
func Set(h http.Header) {
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", CSP)
}

// SetTelegram lets Telegram on the web show a page of ours inside a chat
// (/tg/, a Mini App), in its own frame; the rest of Set's policy stands.
// Such a page has no session: Telegram's signature is its only authority.
func SetTelegram(h http.Header) {
	h.Del("X-Frame-Options")
	h.Set("Content-Security-Policy", strings.Replace(CSP, "frame-ancestors 'none'", "frame-ancestors https://web.telegram.org", 1))
}

// AnswerCSP is the Content-Security-Policy of answers from the hooks
// path, whose text a workflow or a connector may have chosen: a browser
// that opens one gets a sandboxed document with its own empty origin, so
// it runs no script, loads nothing, reads no cookie of this origin, and
// cannot be framed.
const AnswerCSP = "sandbox; default-src 'none'; frame-ancestors 'none'"

// SetAnswer writes the headers of an answer from the hooks path: Set's,
// with AnswerCSP in place of the application's policy.
func SetAnswer(h http.Header) {
	Set(h)
	h.Set("Content-Security-Policy", AnswerCSP)
}

// Headers is middleware that sets the security headers on every response.
func Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Set(w.Header())
		next.ServeHTTP(w, r)
	})
}

// FrameCSP is the Content-Security-Policy of the embedded builder's frame
// page (docs/embedding.md#iframe-mode): the one page that may be framed,
// and only by ancestors, an embed app's allowed origins. Scripts and API
// calls stay on the page's own origin; images, styles and fonts may come
// from the https URLs of the app's branding tokens. With no ancestors no
// one may frame it.
func FrameCSP(ancestors []string) string {
	fa := "'none'"
	if len(ancestors) > 0 {
		fa = strings.Join(ancestors, " ")
	}
	return "default-src 'none'; script-src 'self'; connect-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline' https:; " +
		"font-src 'self' data: https:; base-uri 'none'; form-action 'none'; frame-ancestors " + fa
}

// SetFrame writes the frame page's headers over Set's: frame-ancestors
// names the allowed origins, and X-Frame-Options, which cannot name them,
// is left out (browsers that know frame-ancestors ignore it anyway).
func SetFrame(h http.Header, ancestors []string) {
	h.Del("X-Frame-Options")
	h.Set("Content-Security-Policy", FrameCSP(ancestors))
}

// PublicCSP is the Content-Security-Policy of public pages: storefronts
// and hosted forms (docs/spec/storefronts.md 8.3). No inline script or
// style, scripts and styles only from the page's own origin, images also
// from https (photos in object storage or a CDN), and nothing may frame it.
const PublicCSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: https:; font-src 'self'; connect-src 'self'; " +
	"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

// SetPublic writes a public page's headers: Set's, with the public policy,
// a browsing context of its own, and no access to the camera, microphone
// or payment APIs. Location is the page's own, never a frame's: an order
// form offers "use my location" for the rider's map pin (dispatch D2),
// asked by the browser and never required.
func SetPublic(h http.Header) {
	Set(h)
	h.Set("Content-Security-Policy", PublicCSP)
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(self), payment=(), usb=()")
}

// SetPublicCamera lets a public page use the camera itself: only a form
// step's one-time page that asks a code, scanned at the person's tap where
// the browser has a barcode reader (device fields, build-plan-gaps H3).
// The rest of the public policy is unchanged.
func SetPublicCamera(h http.Header) {
	h.Set("Permissions-Policy", "camera=(self), microphone=(), geolocation=(self), payment=(), usb=()")
}

// SetPublicMicrophone lets a public page use the microphone itself: only
// a school family's page, whose Ask by voice records a question at the
// parent's tap (docs/spec/voice.md §36). The rest of the public policy is
// unchanged.
func SetPublicMicrophone(h http.Header) {
	h.Set("Permissions-Policy", "camera=(), microphone=(self), geolocation=(self), payment=(), usb=()")
}

// PublicEmbedCSP is PublicCSP for a public /embed/ page: framed only by
// ancestors, the organisation's verified websites (docs/embed-sites.md).
// With none, nobody may frame it.
func PublicEmbedCSP(ancestors []string) string {
	fa := "'none'"
	if len(ancestors) > 0 {
		fa = strings.Join(ancestors, " ")
	}
	return strings.Replace(PublicCSP, "frame-ancestors 'none'", "frame-ancestors "+fa, 1)
}

// SetPublicEmbed writes an /embed/ page's headers over SetPublic's. With
// ancestors, X-Frame-Options (which cannot name them) is left out.
func SetPublicEmbed(h http.Header, ancestors []string) {
	h.Set("Content-Security-Policy", PublicEmbedCSP(ancestors))
	if len(ancestors) > 0 {
		h.Del("X-Frame-Options")
	}
}

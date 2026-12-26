package publicweb

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/israel-duff/taskiem/engine/httpsec"
)

// embedNoticeData is the page a frame shows on a website that is not one
// of the organisation's verified sites (docs/embed-sites.md#on-a-website-not-yet-proven).
type embedNoticeData struct {
	pageData
	// Open is the page itself, outside the frame, opened in a new tab.
	Open string
	// Site is the framing website's origin, when the browser said it.
	Site string
}

// embedRefused reports whether an /embed/ page view would be refused by
// its frame-ancestors, so a short notice is served in its place instead
// of the browser's own error. It is the case only for a frame (the
// browser's Sec-Fetch-Dest) shown on a page whose origin (Referer) is not
// one of origins, or, with no origin sent, when there are none at all. A
// frame of a verified site that sends no Referer gets the page as before.
func embedRefused(r *http.Request, origins []string) (site string, refused bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return "", false
	}
	if d := r.Header.Get("Sec-Fetch-Dest"); d != "iframe" && d != "frame" {
		return "", false
	}
	site = refererOrigin(r.Referer())
	if site == "" {
		return "", len(origins) == 0
	}
	return site, !slices.Contains(origins, site)
}

// refererOrigin is a Referer's origin (scheme://host[:port], lower case),
// "" for none or one that is not http(s).
func refererOrigin(ref string) string {
	u, err := url.Parse(ref)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

// serveEmbedNotice answers a frame on a website that is not verified: a
// page with nothing to press but a link that opens the form in a new tab,
// so it may be framed anywhere (no clickjacking to fear), and the steps
// for the owner. host is the page's own host, already looked up. The
// form itself stays framed by verified sites only.
func (s *Server) serveEmbedNotice(w http.ResponseWriter, r *http.Request, host, site string) {
	h := w.Header()
	h.Set("Content-Security-Policy", httpsec.PublicEmbedCSP([]string{"*"}))
	h.Del("X-Frame-Options")
	open := "https://" + host + strings.TrimPrefix(r.URL.RequestURI(), "/embed")
	s.renderPrivate(w, r, http.StatusOK, "embednotice.html", embedNoticeData{
		pageData: pageData{Title: "This form can't show here yet", Lang: "en"},
		Open:     open,
		Site:     site,
	})
}

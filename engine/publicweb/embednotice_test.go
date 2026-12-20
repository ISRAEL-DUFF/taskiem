package publicweb

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// A frame on a website that is not verified gets a short notice it may
// show, not the browser's refusal; the form itself is still framed by
// verified sites only.
func TestEmbedNoticeOnAWebsiteNotProven(t *testing.T) {
	withSites, noSites := uuid.New(), uuid.New()
	s, _ := newServer(&fakeHosts{sites: map[string]Site{
		"ada.shops.test":  {Tenant: withSites, Kind: "storefront"},
		"bola.shops.test": {Tenant: noSites, Kind: "storefront"},
	}})
	s.Origins = func(_ context.Context, tenant uuid.UUID) ([]string, error) {
		if tenant == withSites {
			return []string{"https://adakitchen.ng"}, nil
		}
		return nil, nil
	}
	h := s.Handler()
	notice := func(t *testing.T, host, ref, site string) {
		t.Helper()
		hdr := []string{"Sec-Fetch-Dest", "iframe"}
		if ref != "" {
			hdr = append(hdr, "Referer", ref)
		}
		w := get(h, "GET", host, "/embed/order?item=x", hdr...)
		body := w.Body.String()
		csp := w.Header().Get("Content-Security-Policy")
		if w.Code != 200 || !strings.Contains(body, "This form can&#39;t show here yet") || !strings.Contains(csp, "frame-ancestors *") ||
			w.Header().Get("X-Frame-Options") != "" || !strings.Contains(body, `href="https://`+host+`/order?item=x" target="_blank"`) {
			t.Fatalf("%s from %q: %d %q %q", host, ref, w.Code, csp, body)
		}
		if site != "" && !strings.Contains(body, "prove "+site+" is yours") {
			t.Fatalf("the notice should name %s: %s", site, body)
		}
		if strings.Contains(body, "<form") || strings.Contains(body, "<script") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("the notice must have nothing to press but its link, and not be kept: %v %s", w.Header(), body)
		}
		if !strings.Contains(w.Header().Get("Vary"), "Referer") {
			t.Fatalf("Vary: %v", w.Header())
		}
	}
	notice(t, "bola.shops.test", "https://bola.example/shop", "https://bola.example")
	notice(t, "bola.shops.test", "", "")
	notice(t, "ada.shops.test", "https://www.adakitchen.ng/", "https://www.adakitchen.ng")

	form := func(host string, hdr ...string) string {
		return get(h, "GET", host, "/embed/order", hdr...).Header().Get("Content-Security-Policy")
	}
	// The verified site, a frame that says no site, and a visit in a tab
	// get the page as before: framed by the verified sites only.
	for _, hdr := range [][]string{
		{"Sec-Fetch-Dest", "iframe", "Referer", "https://adakitchen.ng/order"},
		{"Sec-Fetch-Dest", "iframe"},
		{"Sec-Fetch-Dest", "document", "Referer", "https://elsewhere.example/"},
		nil,
	} {
		if csp := form("ada.shops.test", hdr...); !strings.Contains(csp, "frame-ancestors https://adakitchen.ng") {
			t.Fatalf("%v: %q", hdr, csp)
		}
	}
	if csp := form("bola.shops.test", "Sec-Fetch-Dest", "document"); !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("no sites, in a tab: %q", csp)
	}
	// A form sent is never answered with the notice.
	if w := get(h, "POST", "bola.shops.test", "/embed/order", "Sec-Fetch-Dest", "iframe"); strings.Contains(w.Body.String(), "can&#39;t show here") {
		t.Fatal("a POST got the notice")
	}
}

func TestHostedFormEmbedNotice(t *testing.T) {
	e := newFormHost(t)
	e.add("embed0000002", `{"title":"E"}`, `{"type":"object","properties":{"x":{"type":"string"}}}`)
	w := get(e.h, "GET", formHost, "/embed/f/embed0000002", "Sec-Fetch-Dest", "iframe", "Referer", "https://bola.example/")
	if !strings.Contains(w.Body.String(), `href="https://`+formHost+`/f/embed0000002"`) || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors *") {
		t.Fatalf("notice: %v %s", w.Header(), w.Body.String())
	}
	w = get(e.h, "GET", formHost, "/embed/f/embed0000002", "Sec-Fetch-Dest", "iframe", "Referer", "https://ada.example/page")
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors https://ada.example") || strings.Contains(w.Body.String(), "can&#39;t show here") {
		t.Fatalf("verified site: %v", w.Header())
	}
}

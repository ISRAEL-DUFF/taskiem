package publicweb

import (
	"bytes"
	"context"
	"regexp"
)

// A business's page framed on its own website (docs/embed-sites.md): the
// same pages as at the top level, served under /embed, the only addresses a
// website may frame. Their links are made for the top level, so each is
// turned as the page is written: one to a page of the shop stays in the
// frame, under /embed, and one that leads out of it (WhatsApp, a map, the
// report form) opens in a new tab, since those pages refuse to be framed.

type embedKey struct{}

// embedded marks a request for a storefront's page as framed.
func embedded(ctx context.Context) context.Context { return context.WithValue(ctx, embedKey{}, true) }

func isEmbedded(ctx context.Context) bool { v, _ := ctx.Value(embedKey{}).(bool); return v }

var (
	// linkTag is a tag that leads somewhere, or names the order its page's
	// bag goes to. html/template escapes a > in a value.
	linkTag  = regexp.MustCompile(`<(?:a|form|script)\b[^>]*>`)
	linkAttr = regexp.MustCompile(`( (?:href|action|data-cart-order)=")([^"]*)"`)
	// staysOut are the shop's own pages that are not served in a frame.
	staysOut = regexp.MustCompile(`^/(?:report|qr\.png)(?:[?#]|$)`)
)

// embedLinks turns a framed page's links.
func embedLinks(page []byte) []byte {
	return linkTag.ReplaceAllFunc(page, func(tag []byte) []byte {
		out := false
		tag = linkAttr.ReplaceAllFunc(tag, func(attr []byte) []byte {
			m := linkAttr.FindSubmatch(attr)
			to := m[2]
			switch {
			case bytes.HasPrefix(to, []byte("https://")), bytes.HasPrefix(to, []byte("http://")), staysOut.Match(to):
				out = true
				return attr
			case !bytes.HasPrefix(to, []byte("/")), bytes.HasPrefix(to, []byte("//")), bytes.HasPrefix(to, []byte("/_")),
				bytes.Equal(to, []byte("/embed")), bytes.HasPrefix(to, []byte("/embed/")):
				return attr // a place on the page, a phone number, or in the frame already
			case bytes.Equal(to, []byte("/")):
				to = nil
			case bytes.HasPrefix(to, []byte("/?")), bytes.HasPrefix(to, []byte("/#")):
				to = to[1:]
			}
			return []byte(string(m[1]) + "/embed" + string(to) + `"`)
		})
		if out && !bytes.Contains(tag, []byte(` target="`)) && !bytes.HasPrefix(tag, []byte("<script")) {
			tag = append(tag[:len(tag)-1:len(tag)-1], []byte(` target="_blank" rel="noopener noreferrer">`)...)
		}
		return tag
	})
}

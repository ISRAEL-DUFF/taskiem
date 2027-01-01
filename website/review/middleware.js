// The lock on the review sites (README.md): a page opens only for someone who
// came by a link with the review code, or who types it. Only the code's SHA-256
// is here, never the code: this repository is public, and the code is long and
// random, so it cannot be worked back from it.
const CODE = 'b936954569e793e0b30562f34117bbf8c085143cd3697e171d4f9d9f654b0ad6';
// The two review sites: a link from one to the other (/go/help, /go/website) takes the code along.
const SITES = { '/go/website': 'https://taskiem-website-review.vercel.app/', '/go/help': 'https://taskiem-help-review.vercel.app/' };
const KEPT = 60 * 60 * 24 * 60; // sixty days, in seconds

const hash = async s => [...new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(s)))].map(b => b.toString(16).padStart(2, '0')).join('');
const clean = s => (s ?? '').trim().toLowerCase();

const ask = wrong => `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex"><title>Taskiem, for reviewers</title>
<style>body{margin:0;min-height:100svh;display:grid;place-items:center;background:#0d3b2e;color:#fff;font:400 17px/1.5 system-ui,sans-serif}main{width:min(25rem,calc(100vw - 48px))}h1{font-size:30px;line-height:1.15;letter-spacing:-.02em;font-weight:600;margin:0 0 12px}p{color:#d3e2da;margin:0 0 26px}label{display:block;margin-bottom:8px}input,button{box-sizing:border-box;width:100%;min-height:52px;border:0;border-radius:26px;font:inherit;padding:0 22px}input{background:#ffffff1f;color:#fff}button{margin-top:14px;background:#c8f169;color:#0d3b2e;font-weight:600;cursor:pointer}:focus-visible{outline:3px solid #c8f169;outline-offset:3px}.no{color:#ffd0c4;margin:12px 0 0}</style></head>
<body><main><h1>A private preview</h1><p>This page is not public yet. Open it with the full link you were sent, or type the review code.</p><form method="get"><label for="k">Review code</label><input id="k" name="key" autocomplete="off" autocapitalize="none" spellcheck="false" required>${wrong ? '<p class="no" role="alert">That is not the code. Check it against the message you were sent.</p>' : ''}<button>Open the preview</button></form></main></body></html>`;

export const config = { matcher: '/(.*)' };

export default async function gate(request) {
  const url = new URL(request.url), given = url.searchParams.get('key');
  if (given !== null && await hash(clean(given)) === CODE) {
    url.searchParams.delete('key');
    return new Response(null, { status: 302, headers: {
      location: url.pathname + url.search,
      'set-cookie': `review=${clean(given)}; Path=/; Max-Age=${KEPT}; HttpOnly; Secure; SameSite=Lax`,
      'cache-control': 'no-store',
    } });
  }
  const kept = request.headers.get('cookie')?.match(/(?:^|;\s*)review=([^;]+)/)?.[1];
  if (kept && await hash(kept) === CODE) {
    const other = SITES[url.pathname];
    if (other) return new Response(null, { status: 302, headers: { location: `${other}?key=${kept}`, 'cache-control': 'no-store', 'referrer-policy': 'no-referrer' } });
    return new Response(null, { headers: { 'x-middleware-next': '1' } }); // go on to the page, as next() of @vercel/functions answers
  }
  return new Response(ask(given !== null), { status: 401, headers: { 'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store', 'x-robots-tag': 'noindex', 'referrer-policy': 'no-referrer' } });
}

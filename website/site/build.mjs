// Taskiem's website (taskiem.ng): the pages in pages/, built into a static
// site in dist/ for Vercel.
//
//   node website/site/build.mjs [--whatsapp 2348000000000] [--app https://app.example.ng] [--email hello@example.ng]
//
// Each page in pages/ starts with <!--page {"title","description","path"}-->,
// then its own <style>, {{HEADER}}, its <main>, {{FOOTER}} and its <script>.
// The build wraps it in a full document, fills in the shared parts and the
// repository's facts (prices from deploy/plans.yaml and the services that
// have a logo, read by the docs generator: go run ./tools/docsite -data),
// points the buttons at WhatsApp or the app, and writes dist/.
import { readFile, writeFile, mkdir, rm, copyFile, readdir, mkdtemp } from "node:fs/promises";
import { execFileSync } from "node:child_process";
import { fileURLToPath, URL } from "node:url";
import { tmpdir } from "node:os";
import path from "node:path";

const here = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(here, "../..");
const dist = path.join(here, "dist");
const brand = path.join(repo, "docs/brand/relay");

const arg = (name) => {
  const i = process.argv.indexOf(`--${name}`);
  return i > 0 ? process.argv[i + 1] || "" : "";
};
const whatsapp = arg("whatsapp").replace(/[^0-9]/g, "");
const app = arg("app").replace(/\/$/, "");
// The company behind Taskiem (Taskiem is the product's name), exactly as on its
// registration and on Meta's business verification: the name in capitals, the
// RC number, the address as spelt there ("Cres"), and the one phone number
// registered with Meta. The site shows no other phone number. Shown as text in
// the footer and on the contact page; each is left off while empty.
const COMPANY = {
  name: "ISPEND DIGITAL SERVICES LIMITED",
  rc: "RC 9602954",
  address: "Plot 437, Kusa Jisalo Cres, Garki Town, FCT, Nigeria",
  phone: "+234 813 564 5485",
  email: "taskiemautomation@gmail.com",
};
const email = (COMPANY.email || arg("email")).trim();
const tel = COMPANY.phone.replace(/[^0-9+]/g, "").replace(/^0/, "+234");
const legalName = COMPANY.rc ? `${COMPANY.name} (${COMPANY.rc})` : COMPANY.name;
const factsFile = arg("facts"); // for working offline: a file written earlier by docsite -data

// Taskiem's own forms (made in Taskiem's own business), embedded from its form host:
// each is given as the form's link, https://<form host>/f/<id> or its
// /embed/f/<id> address, and
// each is left off while empty (the contact page then keeps its email form,
// and there is no /waitlist page).
const embedForm = (name) => {
  const u = arg(name).trim();
  if (!u) return null;
  let x;
  try { x = new URL(u); } catch { throw new Error(`--${name}: not an address: ${u}`); }
  const local = x.protocol === "http:" && ["localhost", "127.0.0.1"].includes(x.hostname); // a form host on this machine, for trying the site
  // The form's Link (/f/<id>) is taken as well as its embed address (/embed/f/<id>).
  const id = x.pathname.replace(/\/+$/, "").match(/^(?:\/embed)?\/f\/([A-Za-z0-9_-]+)$/);
  if ((x.protocol !== "https:" && !local) || !id) throw new Error(`--${name}: give the form's link, https://…/f/<id> or https://…/embed/f/<id>, not ${u}`);
  return { src: `${x.origin}/embed/f/${id[1]}`, page: `${x.origin}/f/${id[1]}`, origin: x.origin };
};
const contactForm = embedForm("contact-form");
const waitlistForm = embedForm("waitlist-form");
// The proof that this site may embed the forms (docs/embed-sites.md): served at
// /.well-known/taskiem-site.txt, one value a line (staging's and production's).
const siteVerify = arg("site-verify").split(/[\s,]+/).filter(Boolean);
for (const v of siteVerify) if (!/^taskiem-site-verify=[A-Za-z0-9_-]+$/.test(v)) throw new Error(`--site-verify: not a taskiem-site-verify= value: ${v}`);

// Where the buttons go. The "start" buttons lead to the app's sign-up, or
// while the app is not open to everyone, to the waiting list; without
// either, to the contact page. The chat buttons lead to WhatsApp, else the
// app's sign-up, else the contact page.
const signup = app ? `${app}/signup?start=business` : "/contact";
const waiting = !app && waitlistForm;
const startWords = waiting ? "Join the waiting list" : "Start free";
const go = { chat: whatsapp ? `https://wa.me/${whatsapp}?text=hi` : signup, web: waiting ? "/waitlist" : signup };
// The waiting list is told which page a visitor came from (the form's hidden source).
const webFrom = (path) => (waiting ? `/waitlist?from=${path}` : go.web);

// ---------- the repository's facts ----------
let facts;
if (factsFile) {
  facts = JSON.parse(await readFile(factsFile, "utf8"));
} else {
  const tmp = await mkdtemp(path.join(tmpdir(), "taskiem-site-"));
  const f = path.join(tmp, "website.json");
  execFileSync("go", ["run", "./tools/docsite", "-data", f], { cwd: repo, stdio: "inherit" });
  facts = JSON.parse(await readFile(f, "utf8"));
}
const esc = (s) => String(s).replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");

// ---------- the brand ----------
const svg = async (f) => (await readFile(path.join(brand, f), "utf8")).trim();
const MARK = await svg("mark.svg"), MARKREV = await svg("mark-reversed.svg"), WORD = await svg("wordmark.svg"), WORDREV = await svg("wordmark-reversed.svg");

// ---------- the blog ----------
// One file per article in blog/: a <!--post {...}--> line (title, description,
// date, topic, author; "draft": true keeps it off the site), then its words.
// An article is about the owner's problem; Taskiem comes last, in <aside class="us">,
// and says only what the product does today (README, "The blog").
const drafts = process.argv.includes("--drafts");
const day = (d) => new Date(`${d}T12:00:00Z`).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });
const posts = [];
for (const f of (await readdir(path.join(here, "blog"))).filter((f) => f.endsWith(".html"))) {
  const src = await readFile(path.join(here, "blog", f), "utf8");
  const m = src.match(/^<!--post (\{.*?\})-->\n/);
  if (!m) throw new Error(`blog/${f}: no <!--post {...}--> line`);
  const p = JSON.parse(m[1]);
  for (const k of ["title", "description", "date", "topic", "author"]) if (!p[k]) throw new Error(`blog/${f}: no ${k}`);
  if (p.draft && !drafts) continue;
  if (p.soon && !drafts) throw new Error(`blog/${f}: "soon" has no words yet; it can only be a draft`);
  const art = src.match(/<!--art (\w+)-->([\s\S]*?)<!--\/art-->\n?/);
  if (!art) throw new Error(`blog/${f}: no <!--art ground-->…<!--/art--> picture`);
  const words = src.slice(m[0].length).replace(art[0], "");
  posts.push({ ...p, art: `<div class="art g-${art[1]}" aria-hidden="true"><div>${art[2]}</div></div>`, path: `/blog/${f.slice(0, -5)}`, words, minutes: Math.max(1, Math.round(words.replace(/<[^>]*>/g, " ").split(/\s+/).length / 220)) });
}
posts.sort((a, b) => b.date.localeCompare(a.date) || a.title.localeCompare(b.title));

// ---------- shared parts ----------
const NAV = [["What it does", "/#control"], ["Voice", "/#voice"], ["Inventory", "/inventory"], ["E-commerce", "/ecommerce"], ["Trade", "/#trade"], ["Your page", "/storefront"], ["Schools", "/schools"], ["Pricing", "/pricing"]];
const header = (current) => `<header class="top">
  <div class="wrap">
    <div class="bar">
      <a class="logo" href="/" aria-label="Taskiem home"><span class="mk">${MARK}</span><span class="wm wm-std">${WORD}</span><span class="wm wm-rev">${WORDREV}</span></a>
      <nav class="nav" id="nav" aria-label="Main">
        ${NAV.map(([t, h]) => `<a href="${h}"${h === current ? ' aria-current="page"' : ""}>${t}</a>`).join("\n        ")}
      </nav>
      <a class="btn btn-main mag" href="${webFrom(current)}">${startWords}</a>
      <button class="theme" id="theme" type="button" aria-label="Switch light or dark">
        <svg class="sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="4.5"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>
        <svg class="moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5Z"/></svg>
      </button>
      <button class="menu" id="menu" type="button" aria-label="Menu" aria-expanded="false" aria-controls="nav"><i></i><i></i><i></i></button>
    </div>
  </div>
</header>`;
const legal = app ? `<a href="/privacy">Privacy</a><a href="/delete-account">Delete your account</a>` : "";
const footer = `<footer class="foot">
  <div class="wrap">
    <div class="foot-top">
      <div class="foot-brand">
        <a href="/" aria-label="Taskiem home"><span class="mk">${MARKREV}</span><span class="wm">${WORDREV}</span></a>
        <p>Business workflow automation Nigerian businesses can trust with their money, from the corner shop to the regulated lender.</p>
      </div>
      <nav class="foot-cols" aria-label="Footer">
        <div><p class="label">Product</p><a href="/#control">What it does</a><a href="/#voice">Voice</a><a href="/#pay">Pay and bills</a><a href="/#you">For you</a><a href="/#trade">Trade</a><a href="/storefront">Your page</a><a href="/pricing">Pricing</a></div>
        <div><p class="label">Features</p><a href="/inventory">Inventory</a><a href="/ecommerce">E-commerce</a><a href="/security">Security</a><a href="/tables">Your records</a><a href="/schools">Schools</a></div>
        <div><p class="label">Company</p><a href="/partners">For fintechs</a><a href="/about">About</a>${posts.length ? `<a href="/blog">Blog</a>` : ""}<a href="/contact">Contact</a>${legal}</div>
      </nav>
    </div>
    <div class="foot-co">
      <p><b>${COMPANY.name}</b>${COMPANY.rc ? ` · ${COMPANY.rc}` : ""}</p>
      ${[COMPANY.address && `<p>${esc(COMPANY.address)}</p>`, (email || tel) && `<p>${[email && `<a href="mailto:${esc(email)}">${esc(email)}</a>`, tel && `<a href="tel:${tel}">${esc(COMPANY.phone)}</a>`].filter(Boolean).join(" · ")}</p>`].filter(Boolean).join("\n      ")}
    </div>
    <div class="foot-bottom">
      <p>Taskiem is a product of ${legalName}</p>
      <p>© ${new Date().getFullYear()} ${COMPANY.name}</p>
    </div>
  </div>
</footer>`;

// ---------- pricing, from deploy/plans.yaml ----------
const P = facts.Pricing;
const CHECK = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>';
const SUB = { starter: "For one trader or one shop.", growth: "For a business with staff, customers and more to chase.", enterprise: "For lenders, payroll companies and banks." };
const plans = P.Plans.map((p, k) => {
  const feat = p.Name === P.TrialPlan;
  const btn = p.Contact || p.ID === "enterprise"
    ? `<a class="btn btn-alt btn-big mag" href="/contact">Talk to us</a>`
    : `<a class="btn ${feat ? "btn-lime" : "btn-main"} btn-big mag" href="${webFrom("/pricing")}">${waiting ? startWords : `Start ${P.TrialDays} days free`}${feat ? ' <span class="arr">→</span>' : ""}</a>`;
  const pre = p.ID === "enterprise" ? "from " : "";
  return `        <article class="plan${feat ? " feat" : ""}" style="--k:${k}">
          ${feat ? `<span class="badge">Your ${P.TrialDays} free days are on this plan</span>` : ""}
          <h3>${esc(p.Name)}</h3>
          <p class="psub">${esc(SUB[p.ID] || "")}</p>
          <p class="price"><span class="pre">${pre}</span><b class="amt num" data-m="${esc(p.Monthly)}" data-y="${esc(p.Annual)}">${esc(p.Monthly)}</b> <span class="per">a month</span></p>
          ${btn}
          <ul class="inc">${p.Includes.map((x) => `<li><i>${CHECK}</i>${esc(x)}</li>`).join("")}</ul>
        </article>`;
}).join("\n");
const compare = `<thead><tr><th scope="col">What is included</th>${P.Plans.map((p) => `<th scope="col"${p.Name === P.TrialPlan ? ' class="f"' : ""}>${esc(p.Name)}</th>`).join("")}</tr></thead><tbody>${P.Compare.map((r) =>
  `<tr><th scope="row">${esc(r.Label)}</th>${r.Cells.map((v) => (v === "Yes" ? `<td class="yes">${CHECK}</td>` : v === "—" ? '<td class="no">—</td>' : `<td class="num">${esc(v)}</td>`)).join("")}</tr>`).join("")}</tbody>`;

// ---------- the services with a logo ----------
const ids = new Set();
for (const g of facts.Connectors || []) for (const c of g.Items || []) ids.add(c.ID);
const order = JSON.parse(await readFile(path.join(here, "logos/order.json"), "utf8"));
const has = (id) => ids.has(id) || (id === "zoho" && [...ids].some((x) => x.startsWith("zoho")));
const logos = order.filter(([id]) => has(id))
  .map(([id, name, ext]) => `<span class="lg" title="${esc(name)}"><img src="/logos/${id}.${ext}" alt="${esc(name)}" width="40" height="40" loading="lazy"></span>`).join("");

// ---------- the contact page's ways in ----------
const ways = [
  whatsapp && `<a class="way" href="${go.chat}"><span class="way-ic">WA</span><b>WhatsApp</b><span>Message Taskiem</span><em>Chat with Taskiem →</em></a>`,
  tel && `<a class="way" href="tel:${tel}"><span class="way-ic">☎</span><b>Phone</b><span>${esc(COMPANY.phone)}</span><em>Call us →</em></a>`,
  email && `<a class="way" href="mailto:${esc(email)}"><span class="way-ic">@</span><b>Email</b><span>${esc(email)}</span><em>Write to us →</em></a>`,
  app && `<a class="way" href="${signup}"><span class="way-ic">↗</span><b>Start on the web</b><span>${esc(app.replace(/^https?:\/\//, ""))}</span><em>Open the app →</em></a>`,
  COMPANY.address && `<div class="way"><span class="way-ic">⌂</span><b>Office</b><span>${esc(COMPANY.address)}</span><em>${legalName}</em></div>`,
].filter(Boolean).join("\n") || `<p class="way-none">Taskiem's WhatsApp number and email go here once they are switched on. In the meantime, use the form.</p>`;

// ---------- Taskiem's forms, framed ----------
// The frame's address is set by site.js, which adds the page it came from as
// the form's hidden source; it fits the frame to the form's height
// (form:height) and brings the thank-you into view (form:submitted). Without
// JavaScript, or if the form host refuses to be framed, the form's own page
// is a link away.
const embed = (f, title, source) => `<div class="tform">
        <div class="tform-box"><iframe class="tform-frame" title="${esc(title)}" data-src="${esc(f.src)}" data-origin="${esc(f.origin)}" data-source="${esc(source)}" height="640"></iframe></div>
        <p class="tform-alt">Form not showing? <a href="${esc(f.page)}?source=${encodeURIComponent(source)}" rel="noopener">Open it on its own page</a>.</p>
      </div>`;

// ---------- pages ----------
// The address visitors are on: taskiem.ng redirects here, and search engines are given one address.
const SITE = "https://www.taskiem.ng";
const page = (meta, own, body) => `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>${esc(meta.title)}</title>
<meta name="description" content="${esc(meta.description)}">
<link rel="canonical" href="${SITE}${meta.path}">
<meta property="og:type" content="${meta.post ? "article" : "website"}">
<meta property="og:site_name" content="Taskiem">
<meta property="og:title" content="${esc(meta.title)}">
<meta property="og:description" content="${esc(meta.description)}">
<meta property="og:url" content="${SITE}${meta.path}">
<meta property="og:image" content="${SITE}/img/og.png">
<meta name="twitter:card" content="summary_large_image">
<meta name="theme-color" content="#0d3b2e">
<link rel="icon" href="/img/mark-small.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="/img/avatar.svg">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Inter+Tight:wght@500;600;700;800&family=JetBrains+Mono:wght@500;700&display=swap">
<link rel="stylesheet" href="/style.css">
${meta.ld ? `<script type="application/ld+json">${JSON.stringify(meta.ld).replaceAll("<", "\\u003c")}</script>
` : ""}${own}
<script>window.va = window.va || function () { (window.vaq = window.vaq || []).push(arguments); };</script>
<script defer src="/_vercel/insights/script.js"></script>
</head>
<body>
${body}
<script src="/site.js"></script>
</body>
</html>
`;

await rm(dist, { recursive: true, force: true });
await mkdir(path.join(dist, "img"), { recursive: true });
await mkdir(path.join(dist, "logos"), { recursive: true });
for (const f of ["mark.svg", "mark-small.svg", "mark-reversed.svg", "wordmark.svg", "wordmark-reversed.svg", "avatar.svg", "og.png"]) {
  await copyFile(path.join(brand, f), path.join(dist, "img", f));
}
for (const f of await readdir(path.join(here, "logos"))) if (!f.endsWith(".json")) await copyFile(path.join(here, "logos", f), path.join(dist, "logos", f));
await copyFile(path.join(here, "assets/style.css"), path.join(dist, "style.css"));
await copyFile(path.join(here, "assets/site.js"), path.join(dist, "site.js"));

for (const f of (await readdir(path.join(here, "pages"))).filter((f) => f.endsWith(".html"))) {
  if (f === "waitlist.html" && !waiting) continue; // no waiting list: no page for it
  const src = await readFile(path.join(here, "pages", f), "utf8");
  const m = src.match(/^<!--page (\{.*?\})-->\n/);
  if (!m) throw new Error(`${f}: no <!--page {...}--> line`);
  const meta = JSON.parse(m[1]);
  let rest = src.slice(m[0].length);
  let own = "";
  const st = rest.match(/^<style>\n[\s\S]*?\n<\/style>\n/);
  if (st) { own = st[0].trim(); rest = rest.slice(st[0].length); }
  let body = rest
    .replace("{{HEADER}}", header(meta.path))
    .replace("{{FOOTER}}", footer)
    .replaceAll("{{MARK}}", MARK).replaceAll("{{WORD}}", WORD).replaceAll("{{WORDREV}}", WORDREV)
    .replace("{{LOGOS}}", logos)
    .replace("{{PLANS}}", plans)
    .replace("{{COMPARE}}", compare)
    .replaceAll("{{VAT}}", String(P.VATPercent))
    .replaceAll("{{TRIAL}}", String(P.TrialDays))
    .replaceAll("{{CONNECTORS}}", String(facts.ConnectorCount))
    .replace("{{WAYS}}", ways)
    .replaceAll("{{EMAIL}}", esc(email))
    .replace("{{WAITLIST_FORM}}", waiting ? embed(waitlistForm, "Join the Taskiem waiting list", "/waitlist") : "");
  // The contact page's email form gives way to Taskiem's own contact form.
  if (contactForm) body = body.replace(/<!--mailform-->[\s\S]*?<!--\/mailform-->/, embed(contactForm, "Write to Taskiem", "/contact"));
  if (waiting) body = body.replace(/(data-go="web">)(Start free|Start on the web)/g, `$1${startWords}`);
  body = body.replace(/href="\/contact" data-go="(chat|web)"/g, (_, k) => `href="${k === "web" ? webFrom(meta.path) : go[k]}"`);
  const left = body.match(/\{\{[A-Z]+\}\}/);
  if (left) throw new Error(`${f}: ${left[0]} was not filled`);
  await writeFile(path.join(dist, f), page(meta, own, body));
  console.log(`dist/${f}`);
}

// ---------- the blog's pages ----------
if (posts.length) await mkdir(path.join(dist, "blog"), { recursive: true });
const by = (p) => `<span>${esc(p.author)}</span><time datetime="${p.date}">${day(p.date)}</time><span>${p.minutes} minute read</span>`;
const card = (p) => `<li class="${p.soon ? "soon" : ""}"><${p.soon ? "div" : `a href="${p.path}"`}>${p.art}<small>${esc(p.topic)}</small><b>${esc(p.card || p.title)}</b><span>${esc(p.description)}</span>${p.soon ? "<em>Being written</em>" : ""}</${p.soon ? "div" : "a"}></li>`;
const face = (n) => esc(n.split(" ").map((w) => w[0]).join("").slice(0, 2));
for (const p of posts.filter((x) => !x.soon)) {
  const join = `<a class="btn btn-lime btn-big mag" href="${webFrom(p.path)}">${startWords} <span class="arr">→</span></a>`;
  const more = posts.filter((x) => x !== p).sort((a, b) => (b.topic === p.topic) - (a.topic === p.topic)).slice(0, 3);
  const share = `https://wa.me/?text=${encodeURIComponent(`${p.title}\n${SITE}${p.path}`)}`;
  const ld = { "@context": "https://schema.org", "@type": "BlogPosting", headline: p.title, description: p.description, datePublished: p.date, dateModified: p.updated || p.date, author: { "@type": "Person", name: p.author }, publisher: { "@type": "Organization", name: "Taskiem", url: SITE }, mainEntityOfPage: SITE + p.path };
  await writeFile(path.join(dist, `${p.path.slice(1)}.html`), page({ title: `${p.title} · Taskiem`, description: p.description, path: p.path, post: true, ld }, "", `${header("/blog")}
<main><i class="read" id="read" aria-hidden="true"></i>
  <article>
    <header class="hero phero posth"><div class="hero-bleed" id="hero"><div class="wrap"><div class="hero-panel"><div class="hero-copy"><p class="label"><a href="/blog">Blog</a> · ${esc(p.topic)}</p><h1>${esc(p.title)}</h1><p class="lede">${esc(p.description)}</p><p class="by"><i>${face(p.author)}</i><span><b>${esc(p.author)}</b><time datetime="${p.date}">${day(p.date)}</time> · ${p.minutes} minute read</span></p></div>${p.art}</div></div></div></header>
    <div class="prose">${p.words.replace("{{JOIN}}", join)}
<p class="share"><b>Know someone who needs this?</b><a class="btn btn-main" href="${share}">Send it on WhatsApp</a></p></div>
  </article>
  ${more.length ? `<section class="wrap more"><h2 class="h2">Read next</h2><ul class="posts">${more.map(card).join("")}</ul></section>` : ""}
</main>
${footer}`));
  console.log(`dist${p.path}.html`);
}
if (posts.length) {
  const [lead, ...rest] = [...posts].sort((a, b) => !!a.soon - !!b.soon);
  await writeFile(path.join(dist, "blog.html"), page({ title: "Blog · Taskiem", description: "Plain, useful writing for people who run a business in Nigeria: getting paid, stock, staff, selling on WhatsApp and running a school.", path: "/blog" }, "", `${header("/blog")}
<main>
  <section class="hero phero blogh"><div class="hero-bleed" id="hero"><div class="wrap"><h1>For people who <em>run a business.</em></h1><p class="lede">Getting paid, stock, staff and selling in the chat. Plain advice you can use today.</p>
    <a class="top1" href="${lead.path}">${lead.art}<div><small>${esc(lead.topic)}</small><b>${esc(lead.title)}</b><span>${esc(lead.description)}</span><p class="by"><i>${face(lead.author)}</i><span><b>${esc(lead.author)}</b>${day(lead.date)} · ${lead.minutes} minute read</span></p></div></a></div></div></section>
  ${rest.length ? `<section class="wrap more"><ul class="posts">${rest.map(card).join("")}<li><div class="next"><b>What should we write about next?</b><span>Tell us what is giving you trouble in your business. The best questions become articles.</span><a class="btn btn-main" href="/contact">Ask us</a></div></li></ul></section>` : ""}
</main>
${footer}`));
}

// For search engines: every page of the site, and where the list is.
const listed = [...(await readdir(dist)).filter((f) => f.endsWith(".html") && f !== "404.html").map((f) => (f === "index.html" ? "/" : `/${f.slice(0, -5)}`)).sort().map((u) => [u]), ...posts.filter((p) => !p.soon).map((p) => [p.path, p.updated || p.date])];
await writeFile(path.join(dist, "sitemap.xml"), `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${listed.map(([u, d]) => `<url><loc>${SITE}${u}</loc>${d ? `<lastmod>${d}</lastmod>` : ""}</url>`).join("\n")}\n</urlset>\n`);
await writeFile(path.join(dist, "robots.txt"), `User-agent: *\nAllow: /\n\nSitemap: ${SITE}/sitemap.xml\n`);

// Clean addresses (/pricing, not pricing.html). The privacy notice and account
// deletion live in the app; Google Play keeps these two addresses.
const vercel = JSON.parse(await readFile(path.join(here, "vercel.json"), "utf8"));
vercel.redirects = [
  ...(app ? ["/privacy", "/delete-account"].map((p) => ({ source: p, destination: `${app}${p}`, permanent: false })) : []),
  // Pages the previous site had and this one does not.
  { source: "/how-it-works", destination: "/#control", permanent: true },
  { source: "/templates", destination: "/#build", permanent: true },
  { source: "/integrations", destination: "/#trade", permanent: true },
  { source: "/integrations/:id", destination: "/#trade", permanent: true },
];
await writeFile(path.join(dist, "vercel.json"), JSON.stringify(vercel, null, 2) + "\n");

// The proof that this site may frame Taskiem's forms (docs/embed-sites.md).
if (siteVerify.length) {
  await mkdir(path.join(dist, ".well-known"), { recursive: true });
  await writeFile(path.join(dist, ".well-known", "taskiem-site.txt"), siteVerify.join("\n") + "\n");
}
console.log("dist/vercel.json");

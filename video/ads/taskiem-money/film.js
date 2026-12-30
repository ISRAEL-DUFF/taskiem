// The pictures of the film: window.seek(scene, t) and window.cover(), timed from the narration (timeline.json).
// Made of the story film's parts (../taskiem-story/kit.js), and drawn with its render.mjs: FILM=../taskiem-money.
import { THREE, TALL, fit, W, H, D2R, R, cam, start, stage, look, at, cl, lerp, soft, span, up, glide, Phone, Card, D, Line, bead, glow, floor, mark, slab, face, pic, canvasTex, RoundedBoxGeometry } from "../taskiem-story/kit.js";

const T = window.TL, SC = Object.fromEntries(T.scenes.map((s) => [s.id, s])), V = THREE.Vector3, V3 = (x, y, z) => new V(x, y, z);
const ui = document.getElementById("ui"), dip = document.getElementById("dip"), BG = ["hand", "path", "pine", "night"].map((k) => [k, document.getElementById(k)]);
let used = new Set();
const pool = {};
function el(key, cls, html, x, y, a, tf = "") {
  const e = (pool[key] ??= ui.appendChild(Object.assign(document.createElement("div"), { className: cls }))); used.add(key);
  if (e._h !== html) { e.innerHTML = html; e._h = html; }
  e.style.display = a > 0.003 ? "block" : "none"; e.style.opacity = a; e.style.left = x + "px"; e.style.top = y + "px"; e.style.transform = tf; return e;
}
/** A headline: each line comes up from behind an edge; it goes as it came. */
function head(key, x, y, size, lines, t, a, b = 1e9, o = {}) {
  const live = t > a && t < b + 0.6; if (!live) return;
  const e = el(key, "h " + (o.cls || ""), lines.map((l) => `<span class="m"><span>${l}</span></span>`).join(""), x, y, 1, o.center ? "translateX(-50%)" : ""); e.style.fontSize = size + "px"; e.style.textAlign = o.center ? "center" : "left";
  [...e.children].forEach((m, i) => { const at0 = Array.isArray(a) ? a[i] : a + i * (o.gap ?? 0.14), u = up(t, at0, 0.95), g = 1 - soft(span(t, b, 0.45)); m.firstChild.style.transform = `translateY(${(1 - u) * 112}%)`; m.style.opacity = g * cl(u * 3); });
}
function para(key, x, y, html, t, a, b = 1e9, o = {}) { const u = up(t, a, 0.9) * (1 - soft(span(t, b, 0.4))); if (t > a) { const e = el(key, "p " + (o.cls || ""), html, x, y + (1 - up(t, a, 0.9)) * 22, u, o.center ? "translateX(-50%)" : ""); e.style.fontSize = (o.size || 34) + "px"; e.style.textAlign = o.center ? "center" : "left"; } }
const bg = (m) => BG.forEach(([k, e]) => { e.style.opacity = m[k] ?? 0; e.style.display = m[k] ? "block" : "none"; });
/** The left of the picture darkened, under the words; and the foot of it. */
function side(c, a, foot = 0) { if (TALL) { el("side", "", "", 0, 0, a).style.cssText += `width:1080px;height:1920px;z-index:-1;background:linear-gradient(180deg,${c}f0 0,${c}d0 20%,${c}00 31%)`; return; } const e = el("side", "", "", 0, 0, Math.max(a, foot)); e.style.cssText += `width:1920px;height:1080px;z-index:-1;background:linear-gradient(90deg,${c}e6 0,${c}b8 26%,${c}00 50%)${foot ? `,linear-gradient(0deg,${c}f0 0,${c}a0 9%,${c}00 17%)` : ""}`; }
const show = (o, v) => { o.visible = v; return o; };
function ring() { const c = Object.assign(document.createElement("canvas"), { width: 128, height: 128 }), g = c.getContext("2d"); g.fillStyle = "rgba(200,241,105,.34)"; g.beginPath(); g.arc(64, 64, 58, 0, 7); g.fill(); g.lineWidth = 5; g.strokeStyle = "rgba(120,170,40,.95)"; g.stroke(); return new THREE.Mesh(new THREE.PlaneGeometry(1, 1), new THREE.MeshBasicMaterial({ map: canvasTex(c), transparent: true, toneMapped: false, depthWrite: false })); }
function press(ph, x, y, t, a) { ph.ring ??= ph.add((ph.r0 = ring())) && ph.r0; const u = span(t, a - 0.32, 0.8), on = t > a - 0.32 && u < 1; show(ph.ring, on); if (on) { ph.ring.position.set((x / 390 - 0.5) * 0.944, (0.5 - y / 844) * 2.043, 0.046); ph.ring.scale.setScalar(0.17 * (u < 0.4 ? lerp(1.5, 0.92, soft(u / 0.4)) : lerp(0.92, 1.35, soft((u - 0.4) / 0.6)))); ph.ring.material.opacity = u < 0.4 ? soft(u / 0.4) : 1 - soft((u - 0.4) / 0.6); } }

const K = {}; // what each scene builds, once
const scene = {};
const breathe = (t) => [Math.sin(t * 0.55) * 0.045, Math.sin(t * 0.43 + 1) * 0.03];
/** The phone of a scene: at the right; upright, in the middle under the words, or lower. */
const place = (ph, x, inn, t, ry, low = 0) => (TALL ? ph.put(0, -0.5 - low - (1 - inn) * 2.8 + Math.sin(t * 0.7) * 0.012, 0, ry * 0.35, 1.14) : ph.put(x + (1 - inn) * 1.6, -0.02 + Math.sin(t * 0.7) * 0.012, 0, ry, 1.12));
/** Upright, the words of a scene stand over its phone. */
function words(key, x, y, ls, t, a, b, size = 88, o = {}) { if (TALL && !o.center) { x = 92; y = o.y || 284; } head(key, x, y, size, ls, t, a, b, o); }
/** A label at a place in the 3D. */
function tag(key, html, p, a, on = false, dy = 0) { const [x, y] = at(p.x, p.y, p.z), e = el(key, "tag", html, x, y - 31 + dy, a, "translateX(-50%)"); e.className = "tag" + (on ? " on" : ""); const h = e.offsetWidth / 2 + 28; e.style.left = cl(x, h, W - h) + "px"; }
/** The shop darkened under the words: at the left, or upright at the top. */
function under(a) { const e = el("under", "", "", 0, 0, a); e.style.cssText += `width:${W}px;height:${H}px;z-index:-1;background:${fit("linear-gradient(90deg,#0b0805 0,#0b0805f2 30%,#0b080500 56%)", "linear-gradient(180deg,#0b0805fa 0,#0b0805f0 25%,#0b080500 40%)")}`; }
function top(a) { const e = el("top", "", "", 0, 0, a); e.style.cssText += `width:${W}px;height:${H}px;z-index:-1;background:linear-gradient(180deg,#0b0805e0 0,#0b0805a0 18%,#0b080500 38%)`; }
const naira = (n) => "₦" + Math.round(n).toLocaleString("en-US");

// ---------------------------------------------------------------- the things on the counter
const M = (color, roughness = 0.5, metalness = 0, o = {}) => new THREE.MeshStandardMaterial({ color, roughness, metalness, ...o });
const mesh = (g, m, x = 0, y = 0, z = 0) => { const a = new THREE.Mesh(g, m); a.position.set(x, y, z); a.castShadow = a.receiveShadow = true; return a; };
const box = (w, h, d, r, m, x, y, z) => mesh(new RoundedBoxGeometry(w, h, d, 4, Math.min(r, w / 2.01, h / 2.01, d / 2.01)), m, x, y, z);
/** A drawn thing that takes the room's light, as paper does. */
function lit(c, rough = 0.85) { c.material.dispose(); c.material = new THREE.MeshStandardMaterial({ map: c.t, roughness: rough, side: THREE.DoubleSide, transparent: true }); c.castShadow = c.receiveShadow = true; return c; }

/** A card terminal with a screen: plain, no maker's name. */
function touch() {
  const g = new THREE.Group(), body = M(0x2c3331, 0.5, 0.02), dark = M(0x101312, 0.3, 0.3);
  g.add(mesh(slab(0.98, 2.0, 0.15, 0.24, 0.035), body), box(0.9, 0.5, 0.36, 0.1, body, 0, 0.72, -0.2), box(0.7, 0.035, 0.1, 0.015, dark, 0, 0.985, -0.12));
  const glass = mesh(face(0.88, 1.5, 0.07), dark, 0, 0.14, 0.121); g.add(glass);
  g.screen = new Card(0.8, 1.36, (c, w, h, u) => {
    D.round(c, 0, 0, w, h, 26, "#0c1512"); D.text(c, "Counter 1", 34, 62, 32, "#8fa79b"); D.text(c, u < 0.5 ? "18:58" : "14:10", w - 34, 62, 32, "#8fa79b", { a: "right" });
    if (u < 0.5) { D.text(c, "Sales today", w / 2, 250, 36, "#a9bfb4", { a: "center" }); D.text(c, "₦186,500", w / 2, 342, 82, "#fff", { a: "center", f: "geo", w: 500 }); D.text(c, "14 sales", w / 2, 404, 34, "#a9bfb4", { a: "center" }); D.round(c, 34, h - 150, w - 68, 96, 24, "#1d2b26"); D.text(c, "New sale", w / 2, h - 90, 36, "#dfe9e4", { a: "center", w: 500 }); }
    else { c.fillStyle = "#1f8f5a"; c.beginPath(); c.arc(w / 2, 216, 66, 0, 7); c.fill(); c.strokeStyle = "#fff"; c.lineWidth = 12; c.lineCap = c.lineJoin = "round"; c.beginPath(); c.moveTo(w / 2 - 28, 218); c.lineTo(w / 2 - 8, 240); c.lineTo(w / 2 + 30, 194); c.stroke(); D.text(c, "Approved", w / 2, 348, 44, "#8fe0b4", { a: "center", w: 600 }); D.text(c, "₦10,000", w / 2, 436, 84, "#fff", { a: "center", f: "geo", w: 500 }); D.text(c, "Card · 14:10", w / 2, 500, 32, "#a9bfb4", { a: "center" }); }
  }, { r: 0.05, px: 520 }); g.screen.position.set(0, 0.14, 0.126); g.add(g.screen);
  for (const [x, c] of [[-0.26, 0x9b3a34], [0, 0x9c8431], [0.26, 0x2f7d55]]) g.add(box(0.2, 0.12, 0.05, 0.03, M(c, 0.5), x, -0.79, 0.125));
  // the receipt it prints
  g.slip = lit(new Card(0.62, 0.95, (c, w, h) => { D.round(c, 0, 0, w, h, 4, "#fdfbf4"); D.text(c, "HALIMA STORES", w / 2, 60, 28, "#2a2a26", { a: "center", f: "mono", w: 700 }); [["Card sale", ""], ["Terminal", "Counter 1"], ["Time", "14:10"], ["AMOUNT", "10,000.00"]].forEach(([a, b], i) => { D.text(c, a, 18, 132 + i * 46, 23, "#3a3a34", { f: "mono", w: i === 3 ? 700 : 400 }); D.text(c, b, w - 18, 132 + i * 46, 23, "#3a3a34", { a: "right", f: "mono", w: i === 3 ? 700 : 400 }); }); D.text(c, "APPROVED", w / 2, 344, 34, "#2a2a26", { a: "center", f: "mono", w: 700 }); }, { curl: 0.18, px: 420 }));
  g.slip.position.set(0, 1.4, -0.14); if (!TALL) g.add(g.slip); g.h = 2.0; return g;
}
/** The older kind, with keys. */
function keyed() {
  const g = new THREE.Group(), body = M(0xcfd3cd, 0.55, 0.05), dark = M(0x171b1a, 0.4, 0.2), key = M(0x39403d, 0.6);
  g.add(mesh(slab(1.0, 2.0, 0.17, 0.28, 0.045), body), box(0.92, 0.46, 0.4, 0.12, body, 0, 0.74, -0.2), box(0.7, 0.035, 0.1, 0.015, dark, 0, 0.975, -0.12), mesh(face(0.84, 0.78, 0.06), dark, 0, 0.42, 0.141));
  g.screen = new Card(0.74, 0.66, (c, w, h, u) => { D.round(c, 0, 0, w, h, 14, "#b9cbbb"); D.text(c, "COUNTER 2", 24, 52, 28, "#1f2c24", { f: "mono", w: 700 }); D.text(c, "18:58", w - 24, 52, 28, "#1f2c24", { f: "mono", a: "right" }); D.text(c, "TOTAL TODAY", w / 2, 142, 30, "#1f2c24", { f: "mono", a: "center" }); D.text(c, "₦139,200", w / 2, 222, 70, "#131c17", { f: "mono", w: 700, a: "center" }); D.text(c, "11 transactions", w / 2, 290, 28, "#1f2c24", { f: "mono", a: "center" }); }, { r: 0.03, px: 520 }); g.screen.position.set(0, 0.42, 0.146); g.add(g.screen);
  const kc = new Card(0.8, 0.98, (c, w, h) => { const s = "123456789*0#"; [...s].forEach((d, i) => D.text(c, d, w * (0.5 + ((i % 3) - 1) * 0.325), h * (0.222 + Math.floor(i / 3) * 0.2), 38, "#eef2ee", { a: "center", w: 600 })); }, { px: 420 });
  for (let i = 0; i < 12; i++) g.add(box(0.21, 0.14, 0.06, 0.03, key, ((i % 3) - 1) * 0.26, -0.115 - Math.floor(i / 3) * 0.196, 0.155));
  for (const [x, c] of [[-0.26, 0xa33b33], [0, 0xb59a38], [0.26, 0x2f7d55]]) g.add(box(0.21, 0.12, 0.06, 0.03, M(c, 0.5), x, -0.89, 0.155));
  kc.position.set(0, -0.42, 0.188); g.add(kc); g.keys = kc; g.h = 2.0; return g;
}
const NOTE = { 1000: ["#8b5a3a", "#caa27f"], 500: ["#3f6d74", "#9fc3c0"], 200: ["#3c7a55", "#a9cfae"] };
/** A bundle of notes, drawn plainly: an amount and lines, not a copy of any. */
function bundle(v, n = 1) {
  const g = new THREE.Group(), [a, b] = NOTE[v]; g.add(box(1.0, 0.09 * n, 0.46, 0.012, M(b, 0.9), 0, 0.045 * n, 0));
  const c = lit(new Card(1.0, 0.46, (x, w, h) => { D.round(x, 0, 0, w, h, 8, b); x.strokeStyle = a; x.lineWidth = 3; x.strokeRect(14, 14, w - 28, h - 28); x.globalAlpha = 0.35; for (let i = 0; i < 9; i++) { x.beginPath(); x.ellipse(w / 2, h / 2, 120 - i * 12, 74 - i * 7, 0, 0, 7); x.stroke(); } x.globalAlpha = 1; D.text(x, "₦" + v, 34, 66, 42, a, { w: 700 }); D.text(x, "₦" + v, w - 34, h - 34, 42, a, { w: 700, a: "right" }); }, { r: 0.012, px: 420 }), 0.95); c.rotation.x = -Math.PI / 2; c.position.y = 0.09 * n + 0.003; g.add(c); return g;
}
function drawer() {
  const g = new THREE.Group(), m = M(0x3a4440, 0.45, 0.55), inn = M(0x141a18, 0.8), W0 = 3.5, D0 = 1.5;
  g.add(box(W0, 0.62, 1.7, 0.05, m, 0, 0.31, -1.05)); // the case
  const t = new THREE.Group(); g.tray = t; g.add(t); t.add(box(W0 - 0.16, 0.05, D0, 0.02, inn, 0, 0.1, 0), box(W0 - 0.1, 0.5, 0.08, 0.03, m, 0, 0.28, D0 / 2), box(0.06, 0.34, D0, 0.02, m, -(W0 - 0.16) / 2, 0.25, 0), box(0.06, 0.34, D0, 0.02, m, (W0 - 0.16) / 2, 0.25, 0));
  for (const x of [-0.56, 0.56]) t.add(box(0.035, 0.24, D0 - 0.1, 0.01, m, x, 0.22, 0));
  [[1000, -1.1, 2], [500, 0, 3], [200, 1.1, 2]].forEach(([v, x, n], i) => { const b = bundle(v, n); b.position.set(x, 0.13, -0.18 + (i % 2) * 0.1); b.rotation.y = [0.03, -0.04, 0.05][i]; t.add(b); });
  const lock = mesh(new THREE.CylinderGeometry(0.07, 0.07, 0.05, 24), M(0xc3cbc6, 0.3, 1), 0, 0.32, D0 / 2 + 0.05); lock.rotation.x = Math.PI / 2; t.add(lock); return g;
}
const HAND = "#1d3a7a", RED = "#b3261e";
function leaf(dir, draw) { // one page of an open book, rising to the spine
  const w = 1.5, h = 2.05, c = new Card(w, h, draw, { px: 400 }); c.geometry.dispose(); const g = new THREE.PlaneGeometry(w, h, 30, 1), p = g.attributes.position; for (let i = 0; i < p.count; i++) { const d = (dir > 0 ? p.getX(i) + w / 2 : w / 2 - p.getX(i)); p.setZ(i, 0.13 * Math.exp(-d * 3.2) * (1 - Math.exp(-d * 26)) + 0.035 * Math.sin(Math.PI * d / w)); } g.computeVertexNormals(); c.geometry = g; lit(c); c.rotation.x = -Math.PI / 2; c.position.set(dir * w / 2, 0.075, 0); return c;
}
const ruled = (g, w, h) => { D.round(g, 0, 0, w, h, 0, "#f6efdc"); g.fillStyle = "#c5d2da"; for (let y = 118; y < h - 20; y += 66) g.fillRect(0, y, w, 2); };
/** The sums as she writes them. What each machine and paper says does add up to ₦531,300; what the day made is ₦433,000. */
const SUMS = [["OPay", "186,500"], ["Moniepoint", "139,200"], ["Alerts", "183,300"], ["Drawer", "22,300"]];
function book() {
  const g = new THREE.Group(); g.add(box(3.12, 0.07, 2.16, 0.02, M(0x23493c, 0.7), 0, 0.035, 0));
  g.left = leaf(-1, (c, w, h) => { ruled(c, w, h); D.text(c, "Friday", 60, 100, 62, HAND, { f: "hand", w: 600 }); [["Indomie, 2 ctn", "19,600"], ["Milk, 1 pack", "4,500"], ["Mama Bisi", "12,000"], ["Rice, 1 bag", "61,000"], ["Sugar", "3,200"], ["Iya Sade (owes)", "8,000"], ["Oil, 5 litres", "11,400"], ["??", "10,000"], ["Soap, 1 ctn", "7,800"]].forEach(([a, b], i) => { D.text(c, a, 60, 172 + i * 66, 50, HAND, { f: "hand", w: 600 }); D.text(c, b, w - 50, 172 + i * 66, 50, HAND, { f: "hand", w: 600, a: "right" }); }); });
  g.right = leaf(1, (c, w, h, u) => { // 0–1 the list, 1–2 the first total, 2–3 crossed out and the second, 3–4 the question
    ruled(c, w, h); const put = (s, x, y, k, col = HAND, size = 60, a = "left") => k > 0 && D.text(c, s.slice(0, Math.ceil(s.length * cl(k))), x, y, size, col, { f: "hand", w: 600, a });
    SUMS.forEach(([a, b], i) => { const k = u * 4 - i; put(a, 60, 172 + i * 66, k * 2); put(b, 330, 172 + i * 66, k * 2 - 1); });
    const line = (x0, y0, x1, y1, k, col) => { if (k <= 0) return; c.strokeStyle = col; c.lineWidth = 6; c.lineCap = "round"; c.beginPath(); c.moveTo(x0, y0); c.lineTo(lerp(x0, x1, cl(k)), lerp(y0, y1, cl(k))); c.stroke(); };
    line(300, 392, 548, 388, (u - 1) * 5, HAND); put("513,300", 330, 448, (u - 1.25) * 2.4, HAND, 66);
    line(318, 440, 520, 418, (u - 2) * 6, RED); put("531,300", 330, 536, (u - 2.25) * 2.4, HAND, 66);
    if (u > 3) { const k = cl((u - 3) * 1.8); c.strokeStyle = RED; c.lineWidth = 6; c.beginPath(); c.ellipse(424, 516, 142, 48, -0.05, -1.2, -1.2 + k * 6.5); c.stroke(); put("??", 88, 540, (u - 3.5) * 3, RED, 96); }
  });
  g.add(g.left, g.right);
  const pen = new THREE.Group(); pen.add(mesh(new THREE.CylinderGeometry(0.045, 0.045, 1.25, 20), M(0x1d3a7a, 0.35, 0.1), 0, 0.68, 0), mesh(new THREE.ConeGeometry(0.045, 0.14, 20).rotateX(Math.PI), M(0xc3cbc6, 0.3, 1), 0, -0.01, 0)); g.pen = pen; g.add(pen); return g;
}
/** Where the pen's point is on the right page for u, as book() writes. */
function nib(u) { const X = (px) => px / 400, Z = (py) => py / 400 - 2.05 / 2; if (u < 1) { const i = Math.min(3, Math.floor(u * 4)), k = u * 4 - i; return [X(k < 0.5 ? 60 + k * 2 * 180 : 330 + (k - 0.5) * 2 * 170), Z(165 + i * 66)]; } if (u < 2) { const k = cl((u - 1.25) * 2.4); return [X(u < 1.2 ? 300 + (u - 1) * 5 * 248 : 330 + k * 180), Z(u < 1.2 ? 390 : 442)]; } if (u < 3) { const k = cl((u - 2.25) * 2.4); return [X(u < 2.17 ? 318 + (u - 2) * 6 * 202 : 330 + k * 180), Z(u < 2.17 ? 430 : 530)]; } const a = -1.2 + cl((u - 3) * 1.8) * 6.5; return u < 3.56 ? [X(424 + 142 * Math.cos(a)), Z(516 + 48 * Math.sin(a))] : [X(88 + cl((u - 3.5) * 3) * 70), Z(530)]; }

const ALERTS = [["₦60,000", "11:20"], ["₦98,300", "08:10"], ["₦25,000", "15:42"]];
const alert = ([a, at0]) => (g, w, h) => { D.round(g, 0, 0, w, h, 44, "#fffdf6"); D.round(g, 32, 32, 88, 88, 24, "#0f4c81"); D.text(g, "₦", 76, 94, 50, "#fff", { a: "center", w: 600 }); D.text(g, "Bank alert", 148, 68, 34, "#1b1712", { w: 600 }); D.text(g, at0, w - 36, 66, 30, "#8a7f6c", { a: "right" }); D.text(g, "Credit: " + a, 148, 114, 36, "#1b1712"); };
const night = (g, w, h, u) => { const l = g.createLinearGradient(0, 0, w * 0.4, h); l.addColorStop(0, "#1c3b34"); l.addColorStop(1, "#0a1614"); D.round(g, 0, 0, w, h, 70, l); D.text(g, "18:58", w / 2, h * 0.2, 150, "#fff", { a: "center", f: "geo", w: 500 }); D.text(g, "Friday 27 November", w / 2, h * 0.245, 34, "#cfe0d8", { a: "center" }); };

const ON = { A: fit([-6.5, 0.1], [-1.85, -3.0]), B: fit([-3.6, 0.1], [0, -3.2]), P: fit([-0.7, 0.25], [1.85, -3.0]), C: fit([2.9, 0.1], [0, 0.1]), N: fit([7.1, 0.35], [0, 3.1]) }, TILT = fit(0.72, 0.86);
const SAID = [["Did the money enter?", "09:14"], ["Has it entered?", "11:40"], ["I have sent it", "13:05"], ["Please check your phone", "15:20"], ["Did the money enter?", "17:32"]];
/** Her shop: the counter, what is on it, the shelves behind. day: 1 at noon, 0 at closing time. */
function shop() {
  return (K.shop ??= (() => {
    R.shadowMap.enabled = true; R.shadowMap.type = THREE.PCFSoftShadowMap;
    const w = new THREE.Scene(); w.environment = stage().environment; w.fog = new THREE.Fog(0x0e0b08, 15, 42);
    const spot = new THREE.SpotLight(0xffc98a, 900, 60, 0.95, 0.9, 1.9); spot.position.set(fit(0.5, 0.5), fit(10.5, 14), fit(5, 5)); spot.target.position.set(0, 0, 0); spot.castShadow = true; spot.shadow.mapSize.set(2048, 2048); spot.shadow.radius = 6; spot.shadow.bias = -0.0004; spot.shadow.camera.near = 3; spot.shadow.camera.far = 30; w.add(spot, spot.target);
    const sun = new THREE.DirectionalLight(0xfff4e0, 1); sun.position.set(-5, 8, 9); w.add(sun);
    const top = M(0x5a3a22, 0.42, 0.05), cw = fit(24, 8.6), cd = fit(5.4, 11); w.add(box(cw, 0.3, cd, 0.06, top, 0, -0.15, fit(-0.2, 0.2)), box(cw - 0.4, 6, cd - 0.5, 0.05, M(0x2a1b10, 0.8), 0, -3.3, fit(-0.2, 0.2)));
    // grain in the wood
    const grain = new Card(cw, cd, (g, a, b) => { g.clearRect(0, 0, a, b); for (let i = 0; i < 260; i++) { const y = (i * 97.3) % b, x = (i * 331.7) % a; g.fillStyle = i % 3 ? "rgba(20,10,4,.16)" : "rgba(255,200,140,.05)"; g.fillRect(x, y, 260 + (i * 53) % 700, 1 + (i % 3)); } }, { px: 110, r: 0.06 }); lit(grain, 0.5); grain.castShadow = false; grain.rotation.x = -Math.PI / 2; grain.position.set(0, 0.003, fit(-0.2, 0.2)); w.add(grain);
    // shelves
    const back = 0, far = fit(-5.6, -9.0), sh = new THREE.Scene(), wall = mesh(new THREE.PlaneGeometry(60, 30), M(0x2b2219, 0.95), 0, 4, -1.3); sh.add(wall); sh.environment = w.environment; sh.environmentIntensity = 0.5; const sl = new THREE.DirectionalLight(0xffe2b8, 2.2); sl.position.set(3, 7, 9); sh.add(sl);
    const rnd = ((s) => () => ((s = Math.sin(s * 127.1 + 311.7) * 43758.5453), (s -= Math.floor(s))))(7), cols = [0x8f3b2e, 0xb98a2f, 0x2f6b52, 0x35586f, 0xd8cdb4, 0x7a4a2a, 0x9a5c67, 0x4d7a3d, 0xc7792f];
    for (const y of [0.2, 2.35, 4.5, 6.65]) { sh.add(box(30, 0.12, 1.5, 0.03, M(0x3a2817, 0.7), 0, y, back)); for (let x = -14; x < 14;) { const kind = rnd(), s = 0.32 + rnd() * 0.5, tall = 0.6 + rnd() * 1.05, c = M(cols[Math.floor(rnd() * cols.length)], 0.6), n = 1 + Math.floor(rnd() * 4); for (let i = 0; i < n; i++) { const m = kind < 0.45 ? mesh(new THREE.CylinderGeometry(s / 2, s / 2, tall * 0.8, 20), c, x + s / 2, y + 0.06 + tall * 0.4, back + 0.2) : box(s, tall, 0.6, 0.03, c, x + s / 2, y + 0.06 + tall / 2, back + 0.15); sh.add(m); if (kind < 0.45 || rnd() > 0.4) sh.add(kind < 0.45 ? mesh(new THREE.CylinderGeometry(s / 2 + 0.004, s / 2 + 0.004, tall * 0.34, 20), M(0xe9dfc9, 0.7), x + s / 2, y + 0.06 + tall * 0.42, back + 0.2) : box(s * 0.8, tall * 0.3, 0.02, 0.005, M(0xe9dfc9, 0.7), x + s / 2, y + 0.06 + tall * 0.6, back + 0.46)); x += s + 0.05; } x += rnd() * 0.5; } }
    // drawn once, out of focus, and stood behind the counter
    const oc = new THREE.OrthographicCamera(-14, 14, 8.6, -0.4, 0.1, 40); oc.position.set(0, 0, 12); R.setPixelRatio(1); R.setSize(2352, 756, false); R.render(sh, oc); const bc = Object.assign(document.createElement("canvas"), { width: 2352, height: 756 }), bg2 = bc.getContext("2d"); bg2.filter = "blur(9px)"; bg2.drawImage(R.domElement, 0, 0); R.setPixelRatio(window.SS || 2); R.setSize(W, H, false);
    const shelves = new THREE.Mesh(new THREE.PlaneGeometry(28 * 1.15, 9 * 1.15), new THREE.MeshBasicMaterial({ map: canvasTex(bc), toneMapped: false, fog: false })); shelves.position.set(0, 4.1 * 1.15, far); w.add(shelves);
    // the lamp over the counter
    const lamp = new THREE.Group(); lamp.add(mesh(new THREE.ConeGeometry(0.62, 0.5, 40, 1, true), M(0x1c4a3a, 0.4, 0.4, { side: THREE.DoubleSide }), 0, 0.2, 0), mesh(new THREE.CylinderGeometry(0.015, 0.015, 6, 8), M(0x111111), 0, 3.4, 0)); const bulb = new THREE.Mesh(new THREE.SphereGeometry(0.17, 20, 14), new THREE.MeshBasicMaterial({ color: 0xffe6b8, toneMapped: false })); lamp.add(bulb); lamp.traverse((o) => { o.castShadow = false; }); lamp.position.set(fit(0.6, 0), fit(6.3, 9.6), fit(-2.2, -5)); const halo = glow("255,190,110"); halo.scale.setScalar(6); halo.position.copy(lamp.position); w.add(lamp, halo);
    // what is on the counter
    const A = touch(), B = keyed(), P = new Phone(), C = drawer(), N = book(), set = (o, [x, z], h) => { const g = new THREE.Group(); g.position.set(x, 0, z); const st = box(h ? 0.8 : 0.5, 0.5, 0.9, 0.08, M(0x15201c, 0.6, 0.2), 0, 0.22, -0.5); if (h) g.add(st); o.rotation.x = h ? -TILT : 0; if (h) o.position.y = h / 2 * Math.cos(TILT) + 0.16; g.add(o); w.add(g); return g; };
    const gA = set(A, ON.A, 2.0), gB = set(B, ON.B, 2.0), gP = set(P, ON.P, 2.105), gC = set(C, ON.C), gN = set(N, ON.N); gA.rotation.y = 0.12; gB.rotation.y = 0.05; gN.rotation.y = fit(-0.1, -0.05); gC.rotation.y = fit(-0.05, 0);
    P.traverse((o) => { if (o.isMesh && o.material.isMeshStandardMaterial) o.castShadow = true; });
    const lock = new Card(0.944, 2.043, night, { r: 0.128, px: 620 }); lock.position.z = 0.056; P.add(lock);
    const al = ALERTS.map((a) => { const c = new Card(1.24, 0.38, alert(a), { r: 0.1, thick: 0.03, edge: 0xb9ab8c, px: 520 }); w.add(c); return c; });
    const say = SAID.map(([s, at0]) => { const n = 0.5 + s.length * 0.088, c = new Card(n, 0.74, (g, a, b) => { D.round(g, 0, 0, a, b - 26, 74, "#ffffff"); g.fillStyle = "#fff"; g.beginPath(); g.moveTo(96, b - 40); g.lineTo(84, b); g.lineTo(150, b - 34); g.fill(); D.text(g, s, a / 2, 116, 76, "#101613", { a: "center", w: 500 }); D.text(g, at0, a / 2, 178, 38, "#6b7a72", { a: "center" }); }, { r: 0.0, px: 440 }); w.add(c); return c; });
    return { w, spot, sun, lamp, halo, bulb, A, B, P, C, N, gA, gB, gP, gC, gN, lock, al, say, shelves };
  })());
}
function air(k, day, dim = 1) { // the light of the hour
  k.w.environmentIntensity = lerp(0.16, 0.62, day) * dim; k.sun.intensity = lerp(0.12, 2.3, day) * dim; k.spot.intensity = lerp(620, 260, day) * dim; k.halo.material.opacity = lerp(0.62, 0.25, day) * cl(dim); k.bulb.material.color.setRGB(1 * dim, 0.9 * dim, 0.72 * dim);
  k.shelves.material.color.setRGB(lerp(0.40, 0.92, day) * dim, lerp(0.34, 0.9, day) * dim, lerp(0.28, 0.86, day) * dim);
  k.w.fog.color.setHex(0x0e0b08).lerp(new THREE.Color(0x6b5a45), day * 0.55); k.w.fog.near = fit(15, 26); k.w.fog.far = fit(42, 60);
}
const topOf = (g, h) => V3(g.position.x, h, g.position.z);
const HOPS = ["opay", "monie", "alerts", "drawer", "book"], SPOTS = ["A", "B", "P", "C", "N"];
/** The camera at the i-th thing on the counter (which may lie between two). */
function stop(i) {
  const NEAR = fit([6.0, 6.0, 6.0, 8.4, 7.6], [9.0, 9.0, 9.0, 15.2, 13.6]), OFF = fit([1.2, 1.2, 1.0, 1.55, 1.3], [0, 0, 0, 0, 0]), UPS = fit([0.55, 0.55, 0.62, 0.62, 0.95], [0.62, 0.62, 0.62, 0.9, 1.0]), LIFT = fit([0.75, 0.75, 0.85, 0.3, 0.1], [1.2, 1.2, 1.35, 0.9, 0.9]);
  const at0 = (k) => { const [x, z] = ON[SPOTS[k]], d = NEAR[k], a = UPS[k]; const l = V3(x - OFF[k], LIFT[k], z); return [l.clone().add(V3(0, Math.sin(a) * d, Math.cos(a) * d)), l]; };
  const n = cl(i, 0, 4), a = Math.floor(n), b = Math.min(4, a + 1), u = n - a, [p, l] = at0(a), [q, m] = at0(b); p.lerp(q, u); l.lerp(m, u); p.z += Math.sin(Math.PI * u) * 0.9; return [p, l];
}
const WIDE = () => fit([V3(0.9, 5.6, 20.2), V3(0.9, 2.55, 0)], [V3(0, 17.5, 21.5), V3(0, 1.2, -0.1)]);
function go(...w) { const p = new THREE.Vector3(), l = new THREE.Vector3(); let n = 0; for (const [[a, b], u] of w) { if (!n) { p.copy(a); l.copy(b); n = 1; } else { p.lerp(a, u); l.lerp(b, u); } } return [p, l]; }

scene.shop = async (s, t) => {
  const v = s.v, k = shop(), day = 1 - glide(t, v.close[0] - 1.5, 2.6), [bx, by] = breathe(t);
  home(k); air(k, day); k.A.screen.set(0); k.lock.set(0);
  // people ask, all day
  const Q = fit([[-5.6, 3.1, 0.6], [-1.7, 3.55, 0], [-4.2, 4.75, -0.6], [0.6, 2.85, 1.0], [-3.0, 3.0, 4.4]], [[-0.75, 3.5, 0], [0.75, 4.45, -0.4], [-0.7, 5.4, -0.8], [0.6, 6.35, -1.2], [0, 2.9, 3.2]]), when = [0.35, 1.25, 2.15, 2.95, v.ask[1] - 1.05], off = glide(t, v.close[0] - 1.1, 1.0);
  k.say.forEach((c, n) => { const a = up(t, when[n], 0.8), [x, y, z] = Q[n], big = n === 4 ? 1.1 : 0.98, back = n < 4 ? 1 - 0.55 * up(t, when[4], 0.8) : 1; c.put(x + fit(0, 0), y - (1 - a) * 0.5 + Math.sin(t * 0.8 + n * 1.9) * 0.04 + off * 0.9, z, 0, big * (0.7 + 0.3 * a), fit(-0.12, -0.5)); c.lit(back); c.fade(cl(a * 2) * (1 - off)); });
  // then along the counter, one thing at a time
  const f = HOPS.reduce((i, h, n) => (n ? i + glide(t, v[h][0] - 1.0, 1.35) : 0), 0), first = glide(t, v.opay[0] - 1.9, 2.0), wide = glide(t, v.close[0] - 1.6, 2.4), near0 = fit([V3(-3.0, 4.6, 13.6), V3(-3.0, 2.55, 0)], [V3(0, 7.5, 17.5), V3(0, 3.4, 0)]);
  const sum = glide(t, v.adds[0] - 1.2, 1.6), over = fit([V3(ON.N[0] - 1.25, 5.9, ON.N[1] + 4.4), V3(ON.N[0] - 1.25, 0.1, ON.N[1] + 0.12)], [V3(ON.N[0] + 0.75, 9.4, ON.N[1] + 4.2), V3(ON.N[0] + 0.75, 0.9, ON.N[1] - 0.35)]);
  const [p, l] = go([near0, 1], [WIDE(), wide], [stop(f), first], [over, sum]); p.z -= 0.06 * t * (1 - wide); const slow = soft(span(t, v.close[0] - 0.4, 7.5)) * (1 - first); p.z += fit(1.7, 2.4) * (1 - slow) * wide * (1 - first); p.y += fit(1.9, 2.2) * (1 - slow) * wide * (1 - first); p.x += fit(2.2, 0.9) * (1 - slow) * wide * (1 - first); look(p.x + bx, p.y + by, p.z, l.x + bx * 0.4, l.y, l.z);
  // the alerts come out of her phone
  k.al.forEach((c, n) => { const a = up(t, v.alerts[0] + 0.1 + n * 0.42, 0.9), [x, z] = ON.P; c.put(x + fit([0.2, -0.3, 0.05], [0.12, -0.12, 0.1])[n], fit(0.92, 0.85) + n * 0.44 - (1 - a) * 0.5 + Math.sin(t * 0.9 + n * 2) * 0.015, z + 0.75 - n * 0.32, 0, 0.6 + 0.4 * a, -0.42).fade(cl(a * 2)); });
  k.C.tray.position.z = lerp(-1.0, 0.42, up(t, v.drawer[0] - 0.35, 1.0));
  // she adds it up, and again
  const u = t < v.adds[0] - 0.1 ? 0.999 * span(t, v.book[0] - 0.35, 2.5) : t < v.again[0] - 0.15 ? 1 + 0.98 * span(t, v.adds[0] - 0.1, 1.7) : t < v.agree[0] - 0.1 ? 2 + 0.98 * span(t, v.again[0] - 0.15, 1.9) : 3 + 0.999 * span(t, v.agree[0] - 0.1, 1.5);
  write(k, u, t, glide(t, v.agree[0] + 1.35, 0.8));
  bg({ hand: 1 }); R.render(k.w, cam);
  under(first); top(up(t, v.much[0] - 0.4, 0.8) * (1 - first));
  head("much", W / 2, fit(98, 212), fit(104, 92), fit(["How much did we make today?"], ["How much did we", "make today?"]), t, v.much[0], v.opay[0] - 1.25, { center: true });
  const say = (key, a, b, ls, sub, h) => { words(key, 130, 330, ls, t, v[h][0] - 0.05, b, fit(92, 92)); if (sub) para(key + "p", fit(134, 96), fit(330, 284) + ls.length * fit(102, 102) + 22, sub, t, v[h][0] + 0.45, b, { size: fit(38, 40), cls: "warm" }); };
  const nx = (h) => v[h][0] - 0.95; say("s0", 0, nx("monie"), ["One machine", "says one thing."], "OPay, Counter 1: ₦186,500", "opay"); say("s1", 0, nx("alerts"), ["Another says", "another."], "Moniepoint, Counter 2: ₦139,200", "monie"); say("s2", 0, nx("drawer"), ["Alerts on", "her phone."], "Three of them: ₦183,300", "alerts"); say("s3", 0, nx("book"), ["Cash in", "the drawer."], "₦22,300, if she counted right", "drawer"); say("s4", 0, v.adds[0] - 0.7, ["And the", "notebook."], "", "book");
  words("s5", 130, 330, ["She adds it up."], t, v.adds[0] - 0.05, v.again[0] - 0.45, fit(92, 96)); words("s6", 130, 330, ["She adds it up", "again."], t, v.again[0] - 0.05, v.agree[0] - 0.45, fit(92, 96)); words("s7", 130, 330, ["It doesn’t", "agree."], t, v.agree[0] - 0.05, 1e9, fit(120, 124));
};
function write(k, u, t, rest = 0) { k.N.right.set(Math.round(u * 60) / 60); const [x, z] = nib(u); k.N.pen.position.set(lerp(x + 0.02, 1.0, rest), 0.13 + Math.abs(Math.sin(t * 17)) * 0.012 * (1 - rest) + 0.3 * Math.sin(Math.PI * rest), lerp(z, 1.18, rest)); k.N.pen.rotation.set(0.62, 0, -0.62); }
/** Everything where it stands at closing time. */
function home(k) { if (k.P.ring) show(k.P.ring, false); k.P.position.set(0, 2.105 / 2 * Math.cos(TILT) + 0.16, 0); k.P.rotation.set(-TILT, 0, 0); k.P.scale.setScalar(1); k.P.lit(1); show(k.lock, true); k.gP.children[0].visible = true; k.al.forEach((c) => c.fade(0)); k.say.forEach((c) => c.fade(0)); k.C.tray.position.z = 0.42; write(k, 3.999, 0, 1); k.w.fog.near = fit(15, 26); [...(k.beams || []), ...(k.beads || [])].forEach((b) => show(b, false)); if (k.online) k.online.fade(0); if (k.pool) k.pool.material.opacity = 0; }

const CH = { empty: 0, c: [18, 54, 90], tap: 126, type: 138, send: 205, yes: 253, end: 318 };
scene.one = async (s, t) => {
  const v = s.v, k = shop(), [bx, by] = breathe(t);
  if (!k.beams) {
    k.beams = Array.from({ length: 4 }, () => new Line(0.028, 0.6)); k.beads = Array.from({ length: 8 }, () => bead(0.06)); k.pool = glow(); k.online = new Card(2.5, 0.92, (g, w, h) => { D.round(g, 0, 0, w, h, 74, "#ffffff"); D.round(g, 44, 74, 236, 236, 64, "#0f4a39"); g.save(); g.translate(162, 192); g.strokeStyle = "#c8f169"; g.lineWidth = 13; g.beginPath(); g.arc(0, 0, 74, 0, 7); g.moveTo(-74, 0); g.lineTo(74, 0); g.ellipse(0, 0, 32, 74, 0, -Math.PI / 2, Math.PI * 1.5); g.stroke(); g.restore(); D.text(g, "Online payments", 324, 178, 82, "#101613", { f: "geo", w: 500 }); D.text(g, "Paystack", 326, 260, 58, "#5b6a62"); }, { r: 0.18, thick: 0.1, edge: 0xb9c7bf, px: 420 }); k.w.add(...k.beams, ...k.beads, k.pool, k.online);
  }
  home(k); air(k, 0, lerp(1, 0.62, glide(t, v.connects[0] - 0.8, 1.6)));
  const rise = glide(t, v.connects[0] - 0.5, 1.9), close = glide(t, v.cash[0] - 0.75, 1.8), UP = fit(V3(0.9, 4.2, 1.0), V3(0, 6.65, 0.6)), SZ = fit(2.35, 1.9), face0 = fit(-0.28, -0.62);
  // her phone rises over the counter
  k.P.position.copy(V3(0, 2.105 / 2 * Math.cos(TILT) + 0.16, 0).lerp(UP.clone().sub(k.gP.position), rise)); k.P.position.y += Math.sin(t * 0.8) * 0.02 * rise; k.P.rotation.set(lerp(-TILT, face0 * (1 - close * fit(0.75, 0.6)), rise), fit(-0.14, -0.04) * close + Math.sin(Math.PI * rise) * 0.5, 0); k.P.scale.setScalar(lerp(1, SZ, rise)); show(k.lock, rise < 0.42); show(k.gP.children[0], rise < 0.05);
  const w0 = WIDE(), far = fit([V3(0.9, 5.9, 21.4), V3(0.9, 3.05, 0)], [V3(0, 19.1, 24.0), V3(0, 4.7, 0)]), fr = fit([V3(UP.x - 2.85, UP.y + 0.9, UP.z + 11.5), V3(UP.x - 2.85, UP.y - 0.02, UP.z)], [V3(0, UP.y + 3.9, UP.z + 12.0), V3(0, UP.y + 0.72, UP.z)]);
  const [p, l] = go([w0, 1], [far, glide(t, v.connects[0] - 0.9, 2.2)], [fr, close]); look(p.x + bx * 2, p.y + by * 2, p.z, l.x, l.y, l.z);
  // the figures stand apart, each over its own thing
  const TAG = [["gA", 2.35, "OPay", "₦186,500"], ["gB", 2.35, "Moniepoint", "₦139,200"], ["gP", 2.35, "Alerts", "₦183,300"], ["gC", 1.55, "Drawer", "₦22,300"], ["gN", 1.25, "Notebook", "₦531,300?"]], gone = glide(t, v.connects[0] - 0.75, 0.7);
  // each connected thing's light runs into the phone
  const from = [topOf(k.gA, 1.5), topOf(k.gB, 1.5), fit(V3(5.8, 5.0, 0.2), V3(1.85, 4.0, 1.8)), topOf(k.gC, 0.7).add(V3(0, 0, 0.5))], tt = [v.c1[0] + 0.15, v.c2[0] + 0.15, v.c3[0] + 0.25, v.cash[0] - 0.2], to = [V3(-0.42, -0.35, 0), V3(-0.3, -0.75, 0), V3(0.42, 0.2, 0), V3(0.28, -0.75, 0)].map((q) => q.multiplyScalar(SZ).add(V3(0, 0, -0.15)).applyEuler(k.P.rotation).add(k.P.position).add(k.gP.position));
  const on = up(t, v.c3[0] - 0.35, 0.9); k.online.put(from[2].x + fit(1.22, -0.2) + (1 - on) * 1.2, from[2].y + Math.sin(t * 0.7) * 0.03, from[2].z, fit(-0.12, 0), fit(1, 0.84), fit(-0.12, -0.5)).fade(on * (TALL ? 1 - close : 1));
  k.beams.forEach((b, n) => { const u = glide(t, tt[n], 0.95), a = n === 2 && TALL ? from[n].clone().add(V3(-0.2, 0.1, -0.6)) : from[n], z = to[n], m = a.clone().lerp(z, 0.5).add(V3(0, fit([1.0, 0.5, 0.2, -0.3], [0.8, 1.2, 0, 0])[n], 0.3)); b.along([a, m, z], false).lit(0, u, u > 0 ? 1 - 0.6 * close : 0, 0); show(b, u > 0.001); });
  k.beads.forEach((b, n) => { const i = n % 4, r = ((t - tt[i] - 1.0) * 0.55 + Math.floor(n / 4) * 0.5) % 1, live = t > tt[i] + 1.0 + (Math.floor(n / 4) ? 0.9 : 0); show(b, live && r > 0 && close < 0.95); if (live && r > 0) { b.position.copy(k.beams[i].point(soft(r))); b.halo.material.opacity = 0.8 * (1 - close); } });
  k.pool.position.copy(UP).add(V3(0, 0, -0.8)); k.pool.scale.setScalar(fit(9, 11)); k.pool.material.opacity = 0.34 * rise * (0.6 + 0.4 * Math.max(...tt.map((x) => Math.sin(Math.PI * span(t, x + 0.6, 0.9)))));
  const w = t - (v.types[0] - 1.05); await k.P.show("chat", t < v.c1[0] ? 0 : t < v.c2[0] ? CH.c[0] + cl(t - v.c1[0] - 0.5, 0, 1.1) * 30 : t < v.c3[0] ? CH.c[1] + cl(t - v.c2[0] - 0.5, 0, 1.1) * 30 : w < 0 ? CH.c[2] + cl(t - v.c3[0] - 0.6, 0, 1.1) * 30 : Math.min(CH.end, CH.tap + w * 30));
  const f = CH.tap + w * 30; press(k.P, 151, 785, f / 30, (CH.tap + 6) / 30); if (f > 180) press(k.P, 359, 785, f / 30, (CH.send + 6) / 30); if (f > 232) press(k.P, 292, 479, f / 30, (CH.yes + 6) / 30);
  bg({ hand: 1, path: rise * 0.6 }); R.render(k.w, cam);
  TAG.forEach(([g, h, a, b], n) => { const o = k[g]; tag("t" + n, `<small>${a}</small>${b}`, topOf(o, h), up(t, v.every[0] + 0.1 + n * 0.2, 0.7) * (1 - gone), false, n === 1 ? fit(-76, -84) : 0); });
  [["gA", fit(2.3, 0), "OPay"], ["gB", fit(2.3, 0), "Moniepoint"]].forEach(([g, h, a], n) => tag("c" + n, a, topOf(k[g], h), up(t, tt[n] - 0.15, 0.6) * (1 - close), true, fit(0, 62)));
  side("#0a0d0a", close, 0); top(0.9 * up(t, v.every[0] + 0.7, 0.8) * (1 - gone));
  words("o1", W / 2, fit(84, 212), ["Everywhere."], t, v.every[0] + 1.0, v.nobody[0] - 0.4, fit(104, 104), { center: true }); words("o2", W / 2, fit(84, 212), ["In no one place."], t, v.nobody[0], v.connects[0] - 0.75, fit(104, 104), { center: true });
  words("o3", 130, 92, fit(["So she", "<b>connects them.</b>"], ["So she", "<b>connects them.</b>"]), t, v.connects[0], v.cash[0] - 0.75, fit(84, 100), { y: 212 });
  words("o4", 130, 330, ["And the cash?"], t, v.cash[0], v.types[0] - 0.3, 96); words("o5", 130, 330, ["She just", "<b>types it.</b>"], t, v.types[0] - 0.05, 1e9, 104);
};

// ---------------------------------------------------------------- one page
const KIND = [["Counter 1", "OPay", 186500, "#1f8f5a"], ["Counter 2", "Moniepoint", 119200, "#8bc53f"], ["Online", "Paystack", 85000, "#a9d3b8"], ["Cash", "Typed in", 42300, "#8b9a91"]];
const row = ([a, b, n, c]) => (g, w, h, u) => { D.round(g, 0, 0, w, h, 50, "#ffffff"); D.round(g, 36, 44, 16, h - 88, 8, c); D.text(g, a, 84, h / 2 - 4, 46, "#101613", { w: 600 }); D.text(g, b, 84, h / 2 + 48, 34, "#5b6a62"); D.text(g, naira(n), w - 44, h / 2 + 24, 66, "#101613", { a: "right", f: "geo", w: 500 }); };
const DAY = { from: 39, stop: 69, down: 69, moved: 93, end: 122 };
scene.day = async (s, t) => {
  const v = s.v, k = (K.day ??= (() => { const w = stage(), ph = new Phone(), c = KIND.map((x) => new Card(1.86, 0.44, row(x), { r: 0.12, thick: 0.05, edge: 0xb9c7bf, px: 440 })), l = KIND.map(() => new Line(0.008, 0.22)), b = KIND.map(() => bead(0.024)), g = glow(); w.add(g, ph, ...c, ...l, ...b); return { w, ph, c, l, b, g }; })());
  look(Math.sin(t * 0.4) * 0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.2), go0 = glide(t, v.total[0] - 0.9, 1.1), fr = v.from[0] - 0.1; place(k.ph, 1.24, inn, t, -0.24 + Math.sin(t * 0.4) * 0.04, fit(0, 0.42) * (1 - go0)); await k.ph.show("day", t < fr ? 0 : 15 + cl(t - fr, 0, 1.75) * 30);
  const LAG = [0.05, 0.5, 1.35, 2.25];
  k.c.forEach((c, n) => { const a = up(t, v.each[0] + LAG[n], 0.8), z = glide(t, v.total[0] - 0.9 + n * 0.09, 0.85), x0 = fit(-0.86, [-0.42, 0.42][n % 2]), y0 = fit(0.15 - n * 0.385, 0.76 - Math.floor(n / 2) * 0.25), sc = fit(0.8, 0.43); c.put(lerp(x0 - (1 - a) * fit(0.5, 0), fit(1.0, 0), z), lerp(y0 - (1 - a) * fit(0, 0.3), fit(0.35, 0.05), z) + Math.sin(t * 0.8 + n) * 0.008, lerp(0.15, 0.1, z) + Math.sin(Math.PI * z) * 0.3, fit(0.12, 0), sc * lerp(1, 0.25, z)).fade(cl(a * 2) * (1 - span(z, 0.72, 0.28)));
    const u = glide(t, v.each[0] + LAG[n] + 0.35, 0.8) * (1 - go0); if (TALL) { show(k.l[n], false); show(k.b[n], false); return; } k.l[n].along([V3(x0 + 0.78, y0, 0.1), V3(0.22, y0 * 0.8 + 0.02, 0.05), V3(0.78, y0 * 0.55 + 0.05, -0.05)], false).lit(0, u, u > 0 ? 1 : 0, 0); const r = ((t - v.each[0] - LAG[n]) * 0.9) % 1; show(k.b[n], u > 0.95 && go0 < 0.05); show(k.l[n], u > 0.06); k.b[n].position.copy(k.l[n].point(r)); });
  k.g.position.set(fit(1.2, 0), 0.1, -0.7); k.g.scale.setScalar(5); k.g.material.opacity = 0.12 + 0.4 * Math.sin(Math.PI * span(t, v.total[0] - 0.2, 1.6));
  bg({ pine: 1 }); R.render(k.w, cam);
  words("d1", 130, fit(150, 0), ["Now it’s", "<b>one page.</b>"].slice(0), t, v.page[0], v.total[0] - 0.8, fit(96, 96), { y: 212 });
  const u = span(t, v.total[0] - 0.05, 1.7); if (t > v.total[0] - 0.1) { const e = el("tot", "num", naira(433000 * soft(u) ** 0.8), fit(124, 88), fit(330, 226), up(t, v.total[0] - 0.1, 0.6)); e.style.fontSize = fit(188, 176) + "px"; } para("totp", fit(134, 96), fit(560, 430), "Halima Stores, today", t, v.total[0] + 0.6, 1e9, { size: fit(40, 40) });
  if (!TALL) para("fromp", 134, 640, "<span class='lime'>And where it came from.</span>", t, v.from[0], 1e9, { size: 48 });
};

// ---------------------------------------------------------------- not everything is a sale
const chip = (a, b0, big, o = {}) => (g, w, h, u) => { const b = u > 0.5 && o.then ? o.then : b0; D.round(g, 0, 0, w, h, 46, o.lime ? "#c8f169" : o.dark ? "#17604a" : "#ffffff"); const ink = o.dark ? "#fff" : "#101613", q = o.dark ? "#b5d0c2" : o.lime ? "#3b5a2a" : "#5b6a62"; D.text(g, a, 46, 80, 37, q, { w: 500 }); D.text(g, big, 44, 172, 84, ink, { f: "geo", w: 500 }); D.text(g, b, 46, 232, 35, q); if (u > 0) { const x = w - 62, y = 66; g.globalAlpha = u; g.fillStyle = "#0d3b2e"; g.beginPath(); g.arc(x, y, 32 * (0.6 + 0.4 * u), 0, 7); g.fill(); g.strokeStyle = "#c8f169"; g.lineWidth = 7; g.lineCap = g.lineJoin = "round"; g.beginPath(); g.moveTo(x - 13, y + 1); g.lineTo(x - 3, y + 11); g.lineTo(x + 14, y - 9); g.stroke(); g.globalAlpha = 1; } };
const BANK = "M3 10l9-6 9 6M5 10v8M10 10v8M14 10v8M19 10v8M3 20h18";
scene.not = async (s, t) => {
  const v = s.v, k = (K.not ??= (() => { const w = stage({ key: 2.6 }), ph = new Phone(), m = keyed(), n = bundle(1000, 2), l = new Line(0.012, 0.3), b = bead(0.036), bank = new Card(0.7, 0.7, (g, a, h) => { D.round(g, 0, 0, a, h, 70, "#17604a"); g.save(); g.translate(a * 0.2, h * 0.17); g.scale(a * 0.6 / 24, a * 0.6 / 24); g.strokeStyle = "#c8f169"; g.lineWidth = 1.7; g.lineCap = g.lineJoin = "round"; g.stroke(new Path2D(BANK)); g.restore(); }, { r: 0.166, thick: 0.08, edge: 0x2a6d55 }), y = new Card(1.32, 0.64, chip("Yesterday’s sales", "Counted yesterday", "₦100,000"), { r: 0.11, thick: 0.05, edge: 0xb9c7bf }); w.add(ph, m, n, l, b, bank, y); return { w, ph, m, n, l, b, bank, y }; })());
  look(Math.sin(t * 0.4) * -0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.2), turn = v.sends[0] - 0.75, z = glide(t, turn, 1.0), pay = v.sends[0] + 0.2, q = v.draws[0]; place(k.ph, 1.3, inn, t, -0.24 + Math.sin(t * 0.4) * 0.04, fit(0, 0.3));
  if (t < turn + 0.35) await k.ph.show("day", DAY.down + cl(t - v.knows[0] - 0.4, 0, 1.75) * 30); else await k.ph.show("payout", 0); if (Math.abs(t - turn - 0.35) < 0.35) k.ph.lit(0.35 + 0.65 * soft(cl(Math.abs(t - turn - 0.35) / 0.35))); else k.ph.lit(1);
  // cash handed over the counter
  const a = up(t, q - 0.55, 1.1), out0 = glide(t, q + 1.2, 1.2), X = fit(-1.35, -0.42), Y = fit(-0.38, 0.62), sm = fit(0.5, 0.24), off = z; k.m.position.set(X - off * 3.4 - (1 - a) * 1.2, Y + Math.sin(t * 0.8) * 0.012, fit(0, 0.5)); k.m.rotation.set(-0.35, 0.34, 0); k.m.scale.setScalar(sm * cl(a * 3)); show(k.m, a > 0.01 && off < 0.99);
  k.n.position.set(X + fit(0.62, 0.3) + out0 * fit(0.32, 0.34) - off * 3.4, Y - fit(0.28, 0.12) + Math.sin(t * 0.8 + 1) * 0.012, fit(0.35, 0.62)); k.n.rotation.set(0.95, 0.2 - out0 * 0.35, 0); k.n.scale.setScalar(fit(0.6, 0.34) * cl(out0 * 4)); show(k.n, out0 > 0.01 && off < 0.99);
  // the same money, arriving
  const b = up(t, pay - 0.5, 0.9), f = glide(t, pay + 0.55, 1.9), L = fit([V3(-1.7, -0.45, 0.1), V3(-0.7, -0.2, 0.1), V3(0.18, -0.45, 0.1)], [V3(-0.62, 0.64, 0.5), V3(0.05, 0.73, 0.5), V3(0.66, 0.64, 0.5)]);
  k.y.put(L[0].x + fit(0.24, 0.16), L[0].y - (1 - b) * 0.4, L[0].z + 0.02, fit(0.12, 0), fit(0.72, 0.5)).fade(cl(b * 2)); k.bank.put(L[2].x + fit(0.0, 0.02), L[2].y - (1 - b) * 0.4, L[2].z + 0.02, fit(0.06, 0), fit(0.66, 0.5) * (1 + 0.08 * Math.sin(Math.PI * span(t, pay + 2.3, 0.6)))).fade(cl(b * 2));
  k.l.along([V3(L[0].x + fit(0.7, 0.46), L[0].y, 0.05 + fit(0, 0.4)), V3((L[0].x + L[2].x) / 2 + 0.2, L[1].y, 0.08 + fit(0, 0.4)), L[2].clone().add(V3(0, 0, -0.06))], false).lit(0, f, cl(b * 2), 0.16); show(k.b, f > 0.02 && f < 0.985); k.b.position.copy(k.l.point(f)).add(V3(0, 0, 0.06));
  bg({ pine: 1 }); R.render(k.w, cam); 
  words("n0", 130, 200, ["It knows what is", "<b>not a sale.</b>"], t, v.knows[0], q - 0.55, fit(92, 96), { y: 212 }); words("n1", 130, 200, ["Cash she", "gave out."], t, q, v.income[0] - 0.35, fit(96, 96), { y: 212 }); words("n2", 130, 200, ["Not income."], t, v.income[0], turn - 0.1, fit(96, 104), { y: 212 });
  words("n3", 130, 170, ["Yesterday’s sales", "reach the bank."], t, v.sends[0], v.new[0] - 0.4, fit(84, 88), { y: 212 }); words("n4", 130, 170, ["Not new money."], t, v.new[0], v.same[0] - 0.35, fit(92, 96), { y: 212 }); words("n5", 130, 170, ["The same money,", "<b>arriving.</b>"], t, v.same[0], 1e9, fit(92, 96), { y: 212 });
  // what the day made does not move
  const e = el("still", "p", `Money in today &nbsp;<span class="num" style="color:#fff;font-size:1.45em">₦433,000</span>`, fit(134, 96), fit(960, 1660), up(t, v.draws[0] - 0.2, 0.8)); e.style.fontSize = "36px"; if (TALL) e.style.display = "none";
};

// ---------------------------------------------------------------- what each payment was for
const MA = { auto: 12, ask: 54, yes: 96, end: 164 };
scene.what = async (s, t) => {
  const v = s.v, k = (K.what ??= (() => { const w = stage(), ph = new Phone(), c = [["Money in", "11:20, by transfer", "₦60,000", 1], ["Invoice INV-0118", "Its own account number", "₦60,000", 0, "Paid"], ["Money in", "15:42, by transfer", "₦25,000", 1], ["Invoice INV-0121", "Not paid yet", "₦25,000", 0, "Paid"]].map(([a, b, n, lime, then]) => new Card(1.32, 0.64, chip(a, b, n, { lime, then }), { r: 0.11, thick: 0.05, edge: lime ? 0x8fb542 : 0xb9c7bf })), g = glow(); w.add(ph, ...c, g); return { w, ph, c, g }; })());
  look(Math.sin(t * 0.4) * 0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.2), yes = v.yes[0] + 0.1, m0 = v.matched[0] + 0.05, m1 = yes + 0.55; place(k.ph, 1.24, inn, t, -0.24 + Math.sin(t * 0.4) * 0.04, fit(0, 0.36));
  await k.ph.show("match", t < v.own[0] ? 0 : t < v.unsure[0] ? MA.auto + cl(t - m0 + 0.3, 0, 1.35) * 30 : t < yes ? MA.ask + cl(t - v.asks[0] + 0.1, 0, 1.35) * 30 : MA.yes + cl(t - yes, 0, 2.25) * 30); press(k.ph, 247, 527, t, yes + 0.2);
  const Y = fit(-0.42, 0.66), sc = fit(0.88, 0.62), x0 = fit(-1.36, -0.435), x1 = fit(-0.18, 0.435);
  const pair = (p, q, a, m, b) => { const i = up(t, a, 1.0), j = up(t, a + 0.35, 1.0), c = glide(t, m - 0.45, 0.7), o = glide(t, b, 0.8), nr = lerp(0.07, 0, c) * fit(1, 0.4); p.put(x0 - nr - o * fit(2.2, 1.6), Y - (1 - i) * 0.5, fit(0.1, 0.5), fit(0.1, 0.03), sc).fade(cl(i * 2) * (1 - o)); q.put(x1 + nr - o * fit(2.2, 1.6), Y - (1 - j) * 0.5, fit(0.1, 0.5), fit(0.1, -0.03), sc).fade(cl(j * 2) * (1 - o)); const k0 = Math.round(up(t, m + 0.1, 0.5) * 12) / 12; p.set(k0); q.set(k0); return c * (1 - o); };
  const c0 = pair(k.c[0], k.c[1], v.own[0] - 0.4, m0, v.unsure[0] - 0.95), c1 = pair(k.c[2], k.c[3], v.unsure[0] - 0.3, m1, 1e9), m = t < v.unsure[0] - 0.5 ? m0 : m1;
  k.g.position.set(fit(-0.83, 0), Y, fit(-0.3, 0.3)); k.g.scale.setScalar(fit(4.2, 2.6)); k.g.material.opacity = 0.5 * Math.sin(Math.PI * span(t, m, 1.3)) + 0.14 * Math.max(c0, c1);
  bg({ pine: 1 }); R.render(k.w, cam); 
  words("w0", 130, 230, ["Then, the", "harder question."], t, v.then[0], v.for[0] - 0.3, fit(96, 96), { y: 212 }); words("w1", 130, 230, ["What was each", "payment <b>for?</b>"], t, v.for[0], v.own[0] - 0.45, fit(96, 96), { y: 212 }); words("w2", 130, 200, ["Its own", "account number."], t, v.own[0] + 1.3, v.matched[0] - 0.25, fit(92, 92), { y: 212 }); words("w3", 130, 200, ["<b>Matched.</b>"], t, v.matched[0], v.unsure[0] - 0.5, fit(120, 120), { y: 212 });
  words("w4", 130, 200, ["Not sure", "about this one?"], t, v.unsure[0], v.asks[0] - 0.3, fit(96, 96), { y: 212 }); words("w4b", 130, 200, ["<b>It asks.</b>"], t, v.asks[0], v.is[0] - 0.3, fit(120, 120), { y: 212 }); words("w5", 130, 200, ["“Is it for this?”"], t, v.is[0], v.yes[0] - 0.25, fit(92, 92), { y: 212 }); words("w6", 130, 200, ["“Yes.”"], t, v.yes[0], v.paid[0] - 0.12, fit(120, 120), { y: 212 }); words("w7", 130, 200, ["And the invoice", "<b>is paid.</b>"], t, v.paid[0] + 0.1, 1e9, fit(96, 96), { y: 212 });
  if (t > v.unsure[0] - 0.1 && t < m1 + 0.2) { const [x, y] = at((x0 + x1) / 2, Y, 0.3), e = el("q", "h", "?", x, y - 62, up(t, v.unsure[0] + 0.7, 0.6) * (1 - glide(t, m1 - 0.35, 0.5)), "translateX(-50%)"); e.style.cssText += "width:112px;height:112px;line-height:112px;text-align:center;border-radius:50%;background:#0f4a39;color:#c8f169;font-size:72px;box-shadow:0 14px 40px #0007"; }
};

// ---------------------------------------------------------------- the one that did not arrive
const SA = { tap: 36, sure: 69, tap2: 93, ask: 108, copy: 150, end: 203 };
const letter = (g, w, h) => { D.round(g, 0, 0, w, h, 40, "#d9fdd3"); ["Hello OPay. A sale of ₦10,000 on", "terminal 2033ABCD at 14:10 on", "27 November 2026, reference", "233414100931, is approved on", "your record. It has not reached", "our account with you."].forEach((x, i) => D.text(g, x, 40, 76 + i * 50, 34, "#101613")); };
scene.gone = async (s, t) => {
  const v = s.v, k = (K.gone ??= (() => { const w = stage({ env: 0.8, key: 2 }), ph = new Phone(), m = touch(), l = new Line(0.014, 0.34), b = bead(0.045), slip = new Card(1.32, 0.64, chip("Counter 1", "Card, 14:10", "₦10,000", { lime: 1 }), { r: 0.11, thick: 0.05, edge: 0x8fb542 }), acc = new Card(1.4, 0.64, chip("Her account", "Waiting…", "₦ –", { dark: 1 }), { r: 0.11, thick: 0.05, edge: 0x2a6d55 }), msg = new Card(1.5, 0.82, letter, { r: 0.095, thick: 0.03, edge: 0x9fc79a }); w.add(ph, m, l, b, slip, acc, msg); return { w, ph, m, l, b, slip, acc, msg }; })());
  look(Math.sin(t * 0.4) * -0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  // from the machine towards her account; it stops on the way
  const a = up(t, 0.15, 1.2), off = glide(t, v.taps[0] - 1.05, 1.1), run = glide(t, v.approved[0] + 0.9, 2.0) * 0.62, lost = glide(t, v.never[0] + 0.55, 1.0), P0 = fit([V3(-1.55, -0.42, 0), V3(1.42, -0.42, 0)], [V3(0, 0.3, 0), V3(0, -1.0, 0)]);
  k.m.position.set(P0[0].x + fit(0.02, 0) - off * fit(3.2, 0), P0[0].y + fit(0.05, 0.1) - (1 - a) * 2 + off * fit(0, 3.2) + Math.sin(t * 0.7) * 0.012, 0); k.m.rotation.set(fit(-0.12, -0.3), fit(0.36, 0.12) + (1 - a) * 0.6, 0); k.m.scale.setScalar(fit(0.92, 0.5)); show(k.m, off < 0.99); k.m.screen.set(1); show(k.m.slip, false);
  k.acc.put(P0[1].x + off * fit(3, 0), P0[1].y - off * fit(0, 2.4), 0, fit(-0.16, 0), fit(0.82, 0.86)).fade(up(t, v.ten[0] + 0.3, 0.9) * (1 - off)); k.acc.lit(lerp(1, 0.55, lost));
  const L = fit([V3(-1.06, -0.42, -0.1), V3(0.98, -0.42, -0.1)], [V3(0, -0.05, -0.1), V3(0, -0.74, -0.1)]); k.l.along(L, false).lit(0, run, (1 - off) * up(t, v.approved[0] + 0.4, 0.6) * lerp(1, 0.32, lost), 0.14);
  const q = k.l.point(run); show(k.b, run > 0.01 && lost < 0.98 && off < 0.5); k.b.position.copy(q); k.b.scale.setScalar(1 - lost); k.b.halo.material.opacity = 1 - lost;
  k.slip.put(q.x, q.y + fit(0.42, 0) - lost * 0.12, 0.25, 0, fit(0.62, 0.52)).fade(up(t, v.approved[0] + 0.7, 0.6) * (1 - lost * 0.72) * (1 - off)); k.slip.lit(1 - lost * 0.45); if (TALL) k.slip.position.x = 0;
  // she says so
  const inn = up(t, v.taps[0] - 0.75, 1.2), tp = v.taps[0] + 0.75, ok = v.ready[0] - 0.95, sent = v.send[0] + 0.25, lk = v.late[0] - 0.85; show(k.ph, inn > 0.001);
  if (inn > 0.001) { place(k.ph, 1.24, inn, t, -0.24 + Math.sin(t * 0.4) * 0.04, fit(0, 0.22)); const w = t < tp ? 0 : t < ok ? SA.tap + cl(t - tp, 0, 1.75) * 30 : t < sent - 0.55 ? SA.tap2 + cl(t - ok, 0, 1.85) * 30 : SA.copy + cl(t - sent + 0.55, 0, 1.7) * 30; if (t < lk) await k.ph.show("sale", w); else await k.ph.show("leaks", 0); k.ph.lit(Math.abs(t - lk) < 0.35 ? 0.35 + 0.65 * soft(Math.abs(t - lk) / 0.35) : 1); press(k.ph, 122, 654, t, tp + 0.2); if (t > tp + 1) press(k.ph, 195, 728, t, ok + 0.2); if (t > ok + 1.5) press(k.ph, 195, 611, t, sent - 0.35); }
  const fl = glide(t, sent, 1.25), pop = up(t, sent - 0.1, 0.4), x = fit(1.0, 0); k.msg.put(lerp(x, fit(-1.18, 0), fl), lerp(-0.05, fit(-0.5, 0.58), fl) + Math.sin(Math.PI * fl) * 0.06, lerp(0.15, 0.5, fl), fit(0.16, 0) * fl, lerp(0.42, fit(0.94, 0.6), fl)).fade(pop * (1 - glide(t, v.late[0] - 1.0, 0.7)));
  bg({ pine: glide(t, v.taps[0] - 1.2, 1.4), path: 1 }); R.render(k.w, cam); 
  words("g1", W / 2, fit(112, 212), fit(["₦10,000, at ten past two."], ["₦10,000,", "at ten past two."]), t, v.ten[0], v.approved[0] - 0.35, fit(96, 100), { center: true }); words("g2", W / 2, fit(112, 212), ["“Approved.”"], t, v.approved[0] + 0.4, v.never[0] - 0.25, fit(112, 112), { center: true }); words("g3", W / 2, fit(112, 212), fit(["It never reached her account."], ["It never reached", "her account."]), t, v.never[0], v.taps[0] - 0.95, fit(96, 100), { center: true });
  words("g4", 130, 230, ["“I didn’t", "get this.”"], t, v.taps[0] + 0.5, v.ready[0] - 0.4, fit(104, 100), { y: 212 }); words("g5", 130, 230, ["The message to", "OPay is <b>ready.</b>"], t, v.ready[0], v.send[0] - 0.35, fit(88, 92), { y: 212 });
  [["The terminal", "Counter 1", "term"], ["The time", "14:10", "time"], ["The reference", "233414100931", "ref"]].forEach(([a0, b0, h], n) => { const u = up(t, v[h][0] - 0.05, 0.7) * (1 - glide(t, v.send[0] - 0.4, 0.5)); if (TALL) { const e = el("gr" + n, "pill", `<span>${a0.replace("The ", "")}</span>&nbsp; ${b0}`, 92, 448 + n * 80, u); e.style.cssText += "height:70px;line-height:70px;font-size:32px;padding:0 30px"; return; } const e = el("gr" + n, "row", `${a0}<b>${b0}</b>`, 134, 500 + n * 112 + (1 - u) * 22, u); e.style.display = u > 0.003 ? "flex" : "none"; });
  words("g6", 130, 230, ["She just", "<b>sends it.</b>"], t, v.send[0], v.late[0] - 0.75, fit(104, 100), { y: 212 });
  words("g7", 130, 230, ["A payout", "that is late."], t, v.late[0], v.charge[0] - 0.35, fit(100, 96), { y: 212 }); para("g7p", fit(134, 96), fit(470, 444), "₦64,000 was due on 25 November.", t, v.late[0] + 0.45, v.charge[0] - 0.35, { size: fit(40, 40) }); para("g8p", fit(134, 96), fit(470, 444), "₦950 taken, where ₦700 was agreed.", t, v.charge[0] + 0.45, v.watches[0] - 0.3, { size: fit(40, 40) }); words("g8", 130, 230, ["A charge higher", "than you agreed."], t, v.charge[0], v.watches[0] - 0.3, fit(92, 92), { y: 212 }); words("g9", 130, 230, ["Taskiem", "<b>watches for those.</b>"], t, v.watches[0], 1e9, fit(88, 92), { y: 212 });
};

// ---------------------------------------------------------------- she locks the shop
function front() { // the shop from the street: the shutter, and the light behind it
  return (K.front ??= (() => {
    const w = new THREE.Scene(); w.environment = stage().environment; w.environmentIntensity = 0.22; w.fog = new THREE.Fog(0x060d0e, 14, 34);
    const wall = M(0x24413a, 0.9), OW = fit(6.4, 4.6), OH = 5.2, st = 0.26; w.add(box(20, 14, 0.5, 0.02, wall, -(10 + OW / 2), 3, 0), box(20, 14, 0.5, 0.02, wall, 10 + OW / 2, 3, 0), box(30, 8, 0.5, 0.02, wall, 0, OH + 4, 0), box(40, 0.3, 14, 0.02, M(0x1b1f1e, 0.85), 0, -0.15, 5));
    const sign = lit(new Card(fit(5.6, 4.2), 0.86, (g, a, b) => { D.round(g, 0, 0, a, b, 30, "#123f32"); D.text(g, "Halima Stores", a / 2, b * 0.68, 150, "#f6efdc", { a: "center", f: "geo", w: 500 }); }, { r: 0.08, px: 300 }), 0.6); sign.position.set(0, OH + 0.75, 0.28); sign.castShadow = false; w.add(sign);
    const slats = new THREE.Group(), m = M(0x7f8f89, 0.42, 0.75); for (let i = 0; i < OH / st; i++) { const c = mesh(new THREE.CylinderGeometry(st * 0.62, st * 0.62, OW - 0.04, 14, 1, false, 0, Math.PI), m, 0, st / 2 + i * st, -0.09); c.rotation.set(0, 0, Math.PI / 2); c.scale.z = 0.35; c.rotation.x = 0; slats.add(c); const q = box(OW - 0.04, st * 0.9, 0.05, 0.02, m, 0, st / 2 + i * st, -0.02); slats.add(q); } const bar = box(OW - 0.02, 0.2, 0.2, 0.03, M(0x55625d, 0.4, 0.8), 0, 0.1, 0.05); slats.add(bar); w.add(slats);
    const inside = pic(canvasTex((() => { const c = Object.assign(document.createElement("canvas"), { width: 64, height: 256 }), g = c.getContext("2d"), l = g.createLinearGradient(0, 0, 0, 256); l.addColorStop(0, "#6b3f17"); l.addColorStop(0.5, "#d08a3f"); l.addColorStop(1, "#8a5524"); g.fillStyle = l; g.fillRect(0, 0, 64, 256); return c; })())), back = new THREE.Mesh(new THREE.PlaneGeometry(OW, OH), inside); back.position.set(0, OH / 2, -2.4); w.add(back);
    const shelf = M(0x2a1a0c, 0.9); for (const y of [1.9, 3.3]) w.add(box(OW, 0.1, 0.5, 0.02, shelf, 0, y, -2)); for (let i = 0; i < 26; i++) { const a = ((i * 73) % 100) / 100, h = 0.4 + a * 0.7; w.add(box(0.28 + a * 0.2, h, 0.3, 0.03, shelf, -OW / 2 + 0.3 + (i % 13) * (OW - 0.6) / 12, (i < 13 ? 1.95 : 3.35) + h / 2, -1.95)); } w.add(box(OW, 1.0, 0.8, 0.03, shelf, 0, 0.5, -1.4));
    const warm = new THREE.PointLight(0xffb566, 60, 16, 1.6); warm.position.set(0, 1.5, -0.6); const moon = new THREE.DirectionalLight(0x9fc8d8, 0.55); moon.position.set(-4, 8, 9); const lampS = new THREE.SpotLight(0xffd9a0, 120, 20, 0.7, 1, 1.7); lampS.position.set(fit(3.4, 1.5), 9, 5); lampS.target.position.set(fit(1, 0), 1, 0); const signL = new THREE.PointLight(0xffe0b0, fit(26, 40), 9, 1.6); signL.position.set(0, OH + 2.0, 2.4); w.add(warm, moon, lampS, lampS.target, signL);
    const spill = glow("255,180,100"); spill.position.set(0, 0.1, 0.7); spill.scale.set(9, 1.6, 1); w.add(spill);
    // the padlock
    const pl = new THREE.Group(), brass = M(0xc79a3e, 0.28, 0.9); pl.add(box(0.5, 0.42, 0.18, 0.05, brass, 0, 0, 0)); const bow = mesh(new THREE.TorusGeometry(0.15, 0.036, 14, 40, Math.PI), M(0xd5dcd8, 0.2, 1), 0, 0.2, 0); pl.bow = bow; pl.add(bow, mesh(new THREE.CylinderGeometry(0.035, 0.035, 0.02, 20).rotateX(Math.PI / 2), M(0x2a2114, 0.6), 0, -0.03, 0.091)); w.add(pl);
    return { w, slats, warm, spill, pl, OH, inside, lampS };
  })());
}
scene.home = async (s, t) => {
  const v = s.v, cut = v.locks[0] - 1.0;
  if (t < cut) {
    const k = shop(), [bx, by] = breathe(t); home(k); air(k, 0); show(k.lock, false); await k.P.show("day", 0); k.C.tray.position.z = -1.0;
    const near = glide(t, v.count[0] - 0.6, 3.0), [p, l] = go([fit([V3(ON.P[0] - 0.5, 4.2, 11.0), V3(ON.P[0] - 0.5, 1.9, 0)], [V3(0.6, 9.5, 14.0), V3(0.9, 2.6, -2)]), 1], [stop(2), near]); if (!TALL) { p.z -= near * 0.5; } look(p.x + bx, p.y + by, p.z, l.x, l.y, l.z);
    const c = k.say[4], a = up(t, v.tonight[1] - 1.35, 0.8), o = glide(t, v.count[0] - 0.5, 0.7); c.put(ON.P[0] + fit(0.9, -0.55), fit(3.55, 4.1) + Math.sin(t * 0.8) * 0.03 - (1 - a) * 0.4 + o * 0.4, fit(0.6, -2.4), 0, fit(1.0, 1.0) * (0.7 + 0.3 * a), fit(-0.1, -0.4)).fade(cl(a * 2) * (1 - o));
    bg({ hand: 1 }); R.render(k.w, cam); under(glide(t, v.count[0] - 0.8, 1.2));
    words("h1", 130, 330, ["Halima doesn’t", "count again."], t, v.count[0], v.looks[0] - 0.3, fit(92, 96)); words("h2", 130, 330, ["<b>She looks.</b>"], t, v.looks[0], cut - 0.3, fit(124, 124)); if (t > v.looks[0] + 0.4) para("h2p", fit(134, 96), fit(480, 440), "₦433,000. All of it, in one place.", t, v.looks[0] + 0.5, cut - 0.3, { size: 40, cls: "warm" });
    return;
  }
  const k = front(), q = t - cut, down = 1 - Math.pow(1 - span(t, cut + 0.25, 1.75), 1.6), drop = span(t, cut + 0.25, 1.75) >= 1 ? 0.05 * Math.exp(-(t - cut - 2.0) * 9) * Math.abs(Math.sin((t - cut - 2.0) * 22)) : 0, y = lerp(k.OH - 0.55, 0, down) + drop, near = glide(t, cut + 1.9, 2.2);
  look(lerp(fit(1.2, 0.3), fit(0.6, 0), near), lerp(3.0, 1.7, near), lerp(fit(14.5, 22), fit(8.6, 13), near), lerp(0, fit(0.2, 0), near), lerp(fit(2.9, 3.0), fit(1.35, 1.9), near), 0);
  k.slats.position.y = y; k.slats.children.forEach((c) => { c.visible = c.position.y + y < k.OH + 0.3; }); const off = glide(t, v.locks[1] + 0.35, 0.7); k.warm.intensity = 60 * (1 - off) * lerp(0.35, 1, 1 - down); k.spill.material.opacity = 0.75 * (1 - off) * lerp(1, 0.65, down); k.inside.color.setScalar(lerp(1, 0.15, off));
  const a = up(t, cut + 2.0, 0.6), sn = span(t, v.locks[1] - 0.05, 0.16); k.pl.position.set(0, 0.24 - (1 - a) * 0.4, 0.26); k.pl.scale.setScalar(0.9 * cl(a * 2)); k.pl.bow.position.y = lerp(0.3, 0.2, sn); k.pl.bow.rotation.y = lerp(0.5, 0, sn); show(k.pl, a > 0.01);
  bg({ night: 1 }); R.render(k.w, cam); top(up(t, v.goes[0] - 0.3, 0.9)); words("h3", fit(130, 92), 120, fit(["And goes home."], ["And goes home."]), t, v.goes[0], 1e9, fit(104, 104), { y: 226 });
};

scene.end = async (s, t) => {
  const v = s.v, k = (K.end ??= (() => { const w = stage(), m = mark(), g = glow("165,236,196"), l = Array.from({ length: 4 }, () => new Line(0.014, 0.4)), b = l.map(() => bead(0.03)); w.add(g, m, ...l, ...b); return { w, m, g, l, b }; })());
  look(0, 0, fit(6.2, 7.2), 0, 0, 0); const on = up(t, v.start[0] - 0.95, 1.7), Y = fit(0.46, 0.6);
  // four lights, one place
  const F = fit([[-3.2, 1.5], [-3.2, -1.3], [3.2, 1.5], [3.2, -1.3]], [[-1.1, 1.75], [-1.1, -0.9], [1.1, 1.75], [1.1, -0.9]]); k.l.forEach((l, n) => { const u = glide(t, 0.05 + n * 0.12, 1.15), z = glide(t, 0.7 + n * 0.1, 1.0), [x, y] = F[n]; l.along([V3(x, y, -0.6), V3(x * 0.45, lerp(y, Y, 0.72), -0.4), V3(0, Y, -0.35)], false).lit(z, u, z < 0.995 ? 1 : 0, 0); show(k.b[n], u > 0.01 && u < 0.99); k.b[n].position.copy(l.point(u)); });
  show(k.m, on > 0.001); k.m.position.set(0, Y + Math.sin(t * 0.9) * 0.018, 0); k.m.scale.setScalar(0.52 * lerp(0.4, 1, on)); k.m.rotation.set(0.1 + Math.sin(t * 0.6) * 0.04, lerp(-2.4, -0.22, on) + Math.sin(t * 0.45) * 0.12, 0);
  k.g.position.set(0, 0.3, -1.6); k.g.scale.setScalar(6.5); k.g.material.opacity = 0.12 + on * 0.18; bg({ pine: 1 }); R.render(k.w, cam);
  words("e3", W / 2, fit(640, 1010), ["Start with Taskiem"], t, v.start[0] - 0.05, 1e9, fit(118, 100), { center: true }); const u = up(t, v.start[0] + 0.7, 0.9); el("url", "cta", "taskiem.ng", W / 2, fit(828, 1190) + (1 - u) * 24, u, "translateX(-50%)");
};

const DIP = { shop: [0.9, 0.35], one: [0.45, 0.45], day: [0.4, 0], not: [0, 0], what: [0, 0], gone: [0, 0.4], home: [0.5, 0.5], end: [0.4, 0.9] };
const LEAVES = ["day", "not", "what"]; // the ground stays, and what stands on it goes softly
window.seek = async (id, t) => {
  used = new Set(); const s = SC[id], fall = id === "home" ? t - s.v.locks[0] + 0.8 : -1; await scene[id](s, t);
  const [a, b] = DIP[id], cut = id === "home" ? s.v.locks[0] - 1.0 : -9, d = Math.max(a ? 1 - soft(span(t, 0, a)) : 0, b ? soft(span(t, s.dur - b, b - 1 / 30)) : 0, 1 - soft(cl(Math.abs(t - cut) / 0.4))); dip.style.opacity = d;
  const o = LEAVES.includes(id) ? 1 - soft(span(t, s.dur - 0.45, 0.45 - 1 / 30)) : 1; small.canvas.style.opacity = o; document.getElementById("ui").style.opacity = o;
  for (const k in pool) if (!used.has(k)) pool[k].style.display = "none";
  small.clearRect(0, 0, W, H); small.drawImage(R.domElement, 0, 0, W, H);
  if (fall > 0 && fall < 1.95) { for (let n = 1; n < 6; n++) { await scene[id](s, t + n * 0.8 / 6 / 30); small.globalAlpha = 1 / (n + 1); small.drawImage(R.domElement, 0, 0, W, H); } small.globalAlpha = 1; } // the shutter falls fast: blurred, as a camera would see it
};
/** The film's cover. */
window.cover = async () => {
  const v = SC.one.v, k = shop(); await window.seek("one", v.c3[1] + 0.9); for (const k in pool) pool[k].style.display = "none"; dip.style.opacity = 0;
  await k.P.show("day", 0); const c = fit([V3(-1.7, 5.4, 17.4), V3(-1.7, 3.1, 0)], [V3(0, 17.9, 19.5), V3(0, 6.7, 0)]); show(k.online, TALL); show(k.beams[2], TALL); show(k.beads[2], false); show(k.beads[6], false); look(...c[0], ...c[1]); R.render(k.w, cam); small.clearRect(0, 0, W, H); small.drawImage(R.domElement, 0, 0, W, H);
  TALL ? top(1) : under(1); head("cv", fit(112, 88), fit(230, 300), fit(132, 132), fit(["Did the", "money", "<b>enter?</b>"], ["Did the money", "<b>enter?</b>"]), 9, 0);
  const e = el("brand", "", window.WORDMARK, fit(118, 94), fit(912, 200), 1); e.firstElementChild.style.cssText = "height:64px;width:auto;display:block";
};
Object.assign(document.getElementById("gl"), { width: W, height: H });
const small = document.getElementById("gl").getContext("2d"); small.imageSmoothingQuality = "medium"; // the 3D is drawn twice as large, and made small here
window.ready = (async () => { start(document.createElement("canvas")); await Promise.all(["500 40px Geologica", "400 40px Inter", "500 40px Inter", "600 40px Inter", "700 40px Inter", "600 40px Caveat"].map((f) => document.fonts.load(f, "Aa₦0—’"))); })();

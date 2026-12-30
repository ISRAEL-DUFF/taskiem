// The pictures of the film: window.seek(scene, t) and window.cover(), timed from the narration (timeline.json).
// Made of the story film's parts (../taskiem-story/kit.js), and drawn with its render.mjs: FILM=../taskiem-results.
import CLASS from "./figures/class.json";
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
  const live = t > (Array.isArray(a) ? a[0] : a) && t < b + 0.6; if (!live) return;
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

// Soft shadows, and cheaply: only where five looks at the shadow disagree (its edge) are all seventeen taken.
{ const C = THREE.ShaderChunk, a = "shadow = (\n\t\t\t\ttexture2DCompare( shadowMap, shadowCoord.xy + vec2( dx0, dy0 )", i = C.shadowmap_pars_fragment.indexOf(a), end = ") * ( 1.0 / 17.0 );", j = C.shadowmap_pars_fragment.indexOf(end, i) + end.length; if (i < 0) throw new Error("three's shadows have changed"); const c = (x, y) => `texture2DCompare( shadowMap, shadowCoord.xy + vec2( ${x}, ${y} ), shadowCoord.z )`;
  C.shadowmap_pars_fragment = C.shadowmap_pars_fragment.slice(0, i) + `float five = ${c("dx0", "dy0")} + ${c("dx1", "dy0")} + ${c("dx0", "dy1")} + ${c("dx1", "dy1")} + ${c("0.0", "0.0")}; if ( five < 0.5 ) shadow = 0.0; else if ( five < 4.5 ) { ` + C.shadowmap_pars_fragment.slice(i, j) + " }" + C.shadowmap_pars_fragment.slice(j); }
/** Paper and wood are lit by the lamp and a little of the room; only what shines shows the studio. */
const matt = (w) => { const env = w.environment; const shine = new Set(); w.environment = null; w.traverse((o) => { const m = o.material; if (m && m.isMeshStandardMaterial && m.roughness <= 0.4) { m.envMap = env; m.envMapIntensity = 0.3; shine.add(m); } }); return shine; };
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
function under(a) { const e = el("under", "", "", 0, 0, a); e.style.cssText += `width:${W}px;height:${H}px;z-index:-1;background:${fit("linear-gradient(90deg,#080a0c 0,#080a0cf8 36%,#080a0cb0 44%,#080a0c00 62%)", "linear-gradient(180deg,#080a0cfa 0,#080a0cf0 27%,#080a0c00 43%)")}`; }
function top(a) { const e = el("top", "", "", 0, 0, a); e.style.cssText += `width:${W}px;height:${H}px;z-index:-1;background:linear-gradient(180deg,#080a0ce0 0,#080a0ca0 18%,#080a0c00 38%)`; }


const go = (...w) => { const p = new V(), l = new V(); let n = 0; for (const [[a, b], u] of w) { if (!n) { p.copy(a); l.copy(b); n = 1; } else { p.lerp(a, u); l.lerp(b, u); } } return [p, l]; };
const eye = ([p, l], t, k = 1) => { const [bx, by] = breathe(t); look(p.x + bx * k, p.y + by * k, p.z, l.x + bx * 0.4 * k, l.y, l.z); };

// ---------------------------------------------------------------- the marks, from the app's own sums (figures/class.json)
const KIDS = [...CLASS.students].sort((a, b) => (a.name < b.name ? -1 : 1)).map((s) => { const m = s.subjects.find((x) => x.name === "Mathematics"); return { name: s.name, sc: m.scores, total: m.total, student: s }; });
const TOBI = KIDS.findIndex((k) => k.name === "Tobi Adeyemi"), rank = (list) => list.map((x) => 1 + list.filter((y) => y > x).length);
const RIGHT = KIDS.map((k) => k.total), WRONG = RIGHT.map((n, i) => (i === TOBI ? 48 : n)), WPOS = rank(WRONG), nth = (n) => n + (n % 100 > 10 && n % 100 < 14 ? "th" : ["th", "st", "nd", "rd"][n % 10] || "th");

// ---------------------------------------------------------------- the things on the table (a phone's width is 1, so a sheet of A4 is 2.8 by 3.96)
const M = (color, roughness = 0.5, metalness = 0, o = {}) => new THREE.MeshStandardMaterial({ color, roughness, metalness, ...o });
const mesh = (g, m, x = 0, y = 0, z = 0) => { const a = new THREE.Mesh(g, m); a.position.set(x, y, z); a.castShadow = a.receiveShadow = true; return a; };
const box = (w, h, d, r, m, x, y, z) => mesh(new RoundedBoxGeometry(w, h, d, 4, Math.min(r, w / 2.01, h / 2.01, d / 2.01)), m, x, y, z);
const cyl = (a, b, h, m, x, y, z, n = 40) => mesh(new THREE.CylinderGeometry(a, b, h, n), m, x, y, z);
/** A drawn thing that takes the room's light, as paper does. */
function lit(c, rough = 0.85) { c.material.dispose(); c.material = new THREE.MeshStandardMaterial({ map: c.t, roughness: rough, side: THREE.DoubleSide, transparent: true }); c.castShadow = c.receiveShadow = true; return c; }
const seeded = (s) => () => ((s = Math.sin(s * 127.1 + 311.7) * 43758.5453), (s -= Math.floor(s)));
const HAND = "#17409a", RED = "#c4101c", hand = (g, s, x, y, size, col = HAND, a = "left") => D.text(g, s, x, y, size, col, { f: "hand", w: 600, a });
const wire = (g, col, w, f) => { g.strokeStyle = col; g.lineWidth = w; g.lineCap = g.lineJoin = "round"; g.beginPath(); f(g); g.stroke(); };

/** One child's script, marked in red: u is how much of the red circle at the top is drawn. */
const SUM = [["1.", "3x + 7 = 22", "3x = 15,  x = 5"], ["2.", "Area of a circle, r = 7 cm", "22/7 × 7 × 7 = 154 cm²"], ["3.", "15% of 2,400", "15/100 × 2,400 = 360"], ["4.", "Simplify 5a + 3b – 2a", "3a + 3b"], ["5.", "Mean of 4, 6, 8, 10", "28 ÷ 4 = 7"]];
function script(who, mark, no = 4) {
  return lit(new Card(2.8, 3.96, (g, w, h, u) => {
    D.round(g, 0, 0, w, h, 0, "#fbf8ee"); g.fillStyle = "#c9d6df"; for (let y = 330; y < h - 60; y += 62) g.fillRect(0, y, w, 2); g.fillStyle = "#e3a9a3"; g.fillRect(132, 0, 2, h);
    D.text(g, "BRIGHT HILL ACADEMY", 160, 82, 32, "#2a2f33", { w: 700, ls: 1 }); D.text(g, "First term examination · Mathematics · JSS 2A", 160, 126, 27, "#4a5258"); D.text(g, "Name:", 160, 200, 30, "#4a5258"); hand(g, who, 252, 202, 56);
    SUM.forEach(([n, q, a], i) => { const y = 322 + i * 248; hand(g, n, 76, y, 50); hand(g, q, 160, y, 50); const ok = i !== no; hand(g, ok ? a : a.replace("= 360", "= 240"), 160, y + 62, 54);   // the one marked wrong is wrong
      wire(g, RED, 7, (c) => { const x = w - 210, z = y + 34; if (ok) { c.moveTo(x, z); c.lineTo(x + 24, z + 30); c.lineTo(x + 82, z - 52); } else { c.moveTo(x, z - 30); c.lineTo(x + 58, z + 28); c.moveTo(x + 58, z - 30); c.lineTo(x, z + 28); } }); });
    const cx = w - 170, cy = 150; if (u > 0) { const k = cl(u * 2.2); hand(g, mark.slice(0, Math.ceil(mark.length * k)), cx - 6, cy + 14, 92, RED, "center"); hand(g, "70", cx + 4, cy + 84, 58, RED, "center"); wire(g, RED, 5, (c) => { c.moveTo(cx - 44, cy + 32); c.lineTo(cx + 44, cy + 28); }); }
    if (u > 0.45) wire(g, RED, 8, (c) => c.ellipse(cx, cy + 22, 112, 104, -0.2, -2, -2 + cl((u - 0.45) / 0.5) * 6.7));
  }, { r: 0.004, px: 400 }));
}
/** A pile of marked scripts, no two lying quite the same. */
function pile(n = 40) {
  const g = new THREE.Group(), r = seeded(5), T0 = 0.026, tones = [0xf4efe2, 0xeae4d4, 0xf8f5ea, 0xe4ded0]; for (let i = 0; i < n; i++) { const b = mesh(new THREE.BoxGeometry(2.8, T0 * 0.82, 3.96), M(tones[Math.floor(r() * 4)], 0.95), (r() - 0.5) * 0.14, T0 * (i + 0.5), (r() - 0.5) * 0.16); b.rotation.y = (r() - 0.5) * 0.075; g.add(b); } g.h = T0 * n; return g;
}
/** A pen lying, or writing: its point is at the group's origin. */
function pen(color) {
  const g = new THREE.Group(), m = M(color, 0.32, 0.05); g.add(cyl(0.058, 0.058, 1.5, m, 0, 0.98, 0, 24), mesh(new THREE.ConeGeometry(0.056, 0.2, 24).rotateX(Math.PI), M(0xd8d3c4, 0.4), 0, 0.13, 0), mesh(new THREE.ConeGeometry(0.018, 0.06, 12).rotateX(Math.PI), M(0xc3cbc6, 0.3, 1), 0, 0.03, 0), cyl(0.066, 0.066, 0.12, M(color, 0.3), 0, 1.76, 0, 24)); return g;
}
/** The pen writes at x, z (its height over the table y), or rests where it is put. */
function writeAt(p, x, y, z, t, on = 1) { p.position.set(x + Math.sin(t * 19) * 0.012 * on, y + Math.abs(Math.sin(t * 15)) * 0.02 * on, z + Math.cos(t * 23) * 0.01 * on); p.rotation.set(0.95, 0, -0.5); }
function lie(p, x, z, a = 0.4) { p.position.set(x, 0.07, z); p.rotation.set(0, a, Math.PI / 2 * -1); }
/** A plain calculator: its screen shows what is set. */
function calc() {
  const g = new THREE.Group(), body = M(0x2b3236, 0.55, 0.05), key = M(0xd9dad3, 0.6), dark = M(0x4b545a, 0.6), op = M(0xc7792f, 0.55); g.add(box(1.12, 0.16, 2.0, 0.07, body, 0, 0.1, 0), box(0.94, 0.03, 0.46, 0.02, M(0x111618, 0.3), 0, 0.185, -0.66));
  g.screen = new Card(0.86, 0.38, (c, w, h, u) => { D.round(c, 0, 0, w, h, 10, "#b7c6ae"); const [a, b] = String(u || "|0").split("|"); D.text(c, a, 18, 52, 38, "#3d4a3a", { f: "mono" }); D.text(c, b, w - 20, h - 26, 104, "#141c14", { f: "mono", w: 700, a: "right" }); }, { r: 0.015, px: 560 }); lit(g.screen, 0.5); g.screen.material.emissive = new THREE.Color(0xffffff); g.screen.material.emissiveMap = g.screen.t; g.screen.material.emissiveIntensity = 0.12; g.screen.rotation.x = -Math.PI / 2; g.screen.position.set(0, 0.204, -0.66); g.add(g.screen);
  g.keys = []; const L = "789÷456×123-0.=+"; [...L].forEach((s, i) => { const x = ((i % 4) - 1.5) * 0.25, z = -0.2 + Math.floor(i / 4) * 0.29, k = box(0.2, 0.09, 0.22, 0.03, "÷×-+".includes(s) ? dark : s === "=" ? op : key, x, 0.2, z); g.keys.push(k); g.add(k); });
  const kc = lit(new Card(1.0, 1.16, (c, w, h) => [...L].forEach((s, i) => D.text(c, s, w / 2 + ((i % 4) - 1.5) * 0.25 * 420, h / 2 + (-0.2 + Math.floor(i / 4) * 0.29 - 0.235) * 420 + 20, 54, "÷×-+=".includes(s) ? "#fff" : "#22292c", { a: "center", w: 600 })), { px: 420, r: 0.01 }), 0.6); kc.castShadow = false; kc.rotation.x = -Math.PI / 2; kc.position.set(0, 0.249, 0.235); g.add(kc); return g;
}
/** The mark book, open: twenty children on each page. set("rows|places|ring|cross"): how many rows are written (and how far the next), how many places, the red ring round Tobi's total, the red line through the places. */
const LW = 2.35, LH = 3.1, PX = 460, COLS = [484, 566, 648, 744, 866, 996], ROW0 = 176, ROWH = 61.5;
const CELL = [0.12, 0.3, 0.48, 0.66, 0.84, 1];
function bookPage(dir) {
  const draw = (g, w, h, u) => {
    const [rows, places, ringed, cross] = String(u || "0|0|0|0").split("|").map(Number); D.round(g, 0, 0, w, h, 0, "#f7f1df"); g.fillStyle = "#b9c9d2"; for (let i = 0; i <= 20; i++) g.fillRect(30, ROW0 + 16 + (i - 1) * ROWH, w - 60, 2); g.fillStyle = "#e0aaa4"; for (const x of [440, 526, 606, 690, 800, 930]) g.fillRect(x, 96, 2, h - 150);
    D.text(g, "JSS 2A · Mathematics", 64, 66, 32, "#59503c", { w: 600 }); ["1st", "2nd", "3rd", "Exam", "Total", "Place"].forEach((s, i) => D.text(g, s, COLS[i], 122, 25, "#7a6f58", { a: "center", w: 600 }));
    for (let i = 0; i < 20; i++) {
      const n = i + (dir > 0 ? 20 : 0), k = KIDS[n], y = ROW0 + i * ROWH, done = cl(rows - n); hand(g, k.name, 64, y, 46); const vals = [...k.sc, n === TOBI ? 48 : k.total];
      vals.forEach((s, c) => { if (done > CELL[c]) hand(g, String(s), COLS[c], y, c === 4 ? 52 : 48, HAND, "center"); });
      const p = WPOS[n], on = ORDER.indexOf(n) < places; if (on) hand(g, nth(p), COLS[5], y, 46, HAND, "center");
      if (n === TOBI && ringed > 0) wire(g, RED, 6, (c) => c.ellipse(COLS[4], y - 15, 58, 33, -0.06, -1.4, -1.4 + ringed * 6.7));
    }
    if (cross > 0) wire(g, RED, 8, (c) => { const x = COLS[5], a = ROW0 - 40, b = ROW0 + 19.4 * ROWH; for (let i = 0; i <= 60 * cl(cross); i++) { const v = i / 60; c[i ? "lineTo" : "moveTo"](x + Math.sin(v * 26) * 40, lerp(a, b, v)); } });
  };
  const c = new Card(LW, LH, draw, { px: PX }); c.geometry.dispose(); const g = new THREE.PlaneGeometry(LW, LH, 30, 1), p = g.attributes.position; for (let i = 0; i < p.count; i++) { const d = dir > 0 ? p.getX(i) + LW / 2 : LW / 2 - p.getX(i); p.setZ(i, 0.14 * Math.exp(-d * 3) * (1 - Math.exp(-d * 24)) + 0.03 * Math.sin(Math.PI * d / LW)); } g.computeVertexNormals(); c.geometry = g; lit(c); c.rotation.x = -Math.PI / 2; c.position.set(dir * LW / 2, 0.1, 0); return c;
}
const ORDER = KIDS.map((_, i) => i).sort((a, b) => WPOS[a] - WPOS[b] || a - b); // who the places are written for, one after another
function book() { const g = new THREE.Group(); g.add(box(LW * 2 + 0.12, 0.09, LH + 0.12, 0.03, M(0x6e2f2a, 0.7), 0, 0.045, 0), box(LW * 2 - 0.04, 0.04, LH - 0.02, 0.01, M(0xe9e2cc, 0.95), 0, 0.085, 0)); g.L = bookPage(-1); g.R = bookPage(1); g.add(g.L, g.R); g.write = (r, p = 0, q = 0, x = 0) => { const s = [Math.round(r * 50) / 50, Math.floor(p), Math.round(q * 40) / 40, Math.round(x * 60) / 60].join("|"); g.L.set(s); g.R.set(s); }; return g; }
/** Where a row's column is on the table, from the book's middle. */
const cellAt = (n, c) => [(n < 20 ? -LW : 0) + COLS[c] / PX, (ROW0 - 14 + (n % 20) * ROWH) / PX - LH / 2];

/** The room behind the table, drawn once, out of focus. */
function room(kind) {
  const c = Object.assign(document.createElement("canvas"), { width: 2400, height: 1100 }), g = c.getContext("2d"), lin = (x0, y0, x1, y1, ...s) => { const l = g.createLinearGradient(x0, y0, x1, y1); s.forEach(([a, b]) => l.addColorStop(a, b)); return l; }, R0 = (x, y, w, h, r, f) => D.round(g, x, y, w, h, r, f);
  if (kind === "kitchen") {
    g.fillStyle = lin(0, 0, 0, 1100, [0, "#1b2a2f"], [1, "#2b3d40"]); g.fillRect(0, 0, 2400, 1100);
    g.fillStyle = "#35494b"; for (let y = 640; y < 1100; y += 74) for (let x = (y / 74) % 2 ? 0 : -60; x < 2400; x += 124) R0(x, y, 116, 66, 5, (x + y) % 5 < 2 ? "#3a5052" : "#324648"); // tiles
    R0(1450, 60, 560, 520, 10, "#0d1a28"); g.fillStyle = lin(0, 70, 0, 570, [0, "#1d3d63"], [0.7, "#35608a"], [1, "#50779a"]); g.fillRect(1474, 84, 512, 472); g.fillStyle = "#e8f0f6"; g.beginPath(); g.arc(1850, 190, 34, 0, 7); g.fill(); g.fillStyle = "#0d1a28"; g.fillRect(1722, 84, 16, 472); g.fillRect(1474, 312, 512, 14); g.fillStyle = "#0a1520"; for (let i = 0; i < 9; i++) { g.beginPath(); g.arc(1500 + i * 62, 560, 40 + (i * 37) % 36, 0, 7); g.fill(); } g.fillStyle = "#33494a"; g.fillRect(1440, 556, 580, 60);
    for (const [x, d] of [[1390, 1], [1960, -1]]) { g.fillStyle = lin(x, 0, x + 130, 0, [0, "#7c4a35"], [0.3, "#a3674a"], [0.55, "#744330"], [0.8, "#9c6146"], [1, "#6b3d2c"]); g.beginPath(); g.moveTo(x, 40); g.lineTo(x + 130, 40); g.lineTo(x + 130 - (d < 0 ? 0 : 26), 600); g.lineTo(x + (d < 0 ? 26 : 0), 600); g.fill(); }
    g.fillStyle = "#57402b"; g.fillRect(120, 330, 1080, 24); g.fillRect(120, 90, 1080, 22); // shelves, with plates, jars and pots on them
    const r = seeded(11), col = ["#b98a2f", "#8f3b2e", "#d8cdb4", "#4f7a68", "#c7792f", "#8c98a0", "#5a7f95"]; for (const y of [330, 90]) for (let x = 150; x < 1130;) { const k = r(), w = 54 + r() * 70, h = 70 + r() * 110; g.fillStyle = col[Math.floor(r() * 7)]; if (k < 0.3) { g.beginPath(); g.arc(x + 58, y - 58, 58, 0, 7); g.fill(); g.fillStyle = "#0003"; g.beginPath(); g.arc(x + 58, y - 58, 36, 0, 7); g.fill(); x += 126; } else { R0(x, y - Math.min(h, y - 6), w, Math.min(h, y - 6), 12, g.fillStyle); g.fillStyle = "#fff3"; g.fillRect(x + 8, y - h * 0.55, w - 16, h * 0.24); x += w + 14; } }
    R0(2080, 120, 330, 980, 22, "#8c9698"); g.fillStyle = "#6b7577"; g.fillRect(2080, 470, 330, 8); R0(2110, 330, 14, 110, 6, "#525c5e"); R0(2110, 510, 14, 200, 6, "#525c5e"); // the fridge
    g.fillStyle = "#4a3524"; g.fillRect(0, 800, 2060, 300); g.fillStyle = "#c9c2ae"; g.fillRect(0, 780, 2060, 26); R0(260, 640, 230, 146, 40, "#9aa3a5"); R0(330, 610, 90, 34, 14, "#3a4244"); R0(640, 690, 330, 94, 12, "#3b4446"); g.fillStyle = "#b9b0a0"; g.beginPath(); g.ellipse(1190, 740, 100, 44, 0, 0, 7); g.fill(); for (const [x, q] of [[1140, "#c7792f"], [1190, "#b5382c"], [1240, "#d9a63a"]]) { g.fillStyle = q; g.beginPath(); g.arc(x, 708, 34, 0, 7); g.fill(); }
  } else {
    g.fillStyle = lin(0, 0, 0, 1100, [0, "#141d26"], [1, "#1d2831"]); g.fillRect(0, 0, 2400, 1100);
    R0(330, 130, 520, 470, 8, "#0a141d"); g.fillStyle = lin(0, 130, 0, 600, [0, "#1b3a60"], [1, "#4a7093"]); g.fillRect(350, 150, 480, 430); g.fillStyle = "#0a141d"; g.fillRect(584, 150, 12, 430); g.fillRect(350, 350, 480, 12); g.fillStyle = "#0b1721"; for (let i = 0; i < 8; i++) R0(340 + i * 64, 470 + (i * 53) % 60, 70, 120, 4, "#0b1721"); g.fillStyle = "#ffd58a"; for (const [x, y] of [[380, 505], [520, 498], [652, 520], [770, 492]]) g.fillRect(x, y, 16, 20);
    R0(1180, 220, 270, 200, 8, "#4b3a28"); R0(1200, 240, 230, 160, 4, "#8b7a5c"); R0(1010, 700, 520, 400, 12, "#26313a"); R0(1050, 560, 440, 200, 40, "#34424c"); // a picture, a sofa's back
  }
  const o = Object.assign(document.createElement("canvas"), { width: 2400, height: 1100 }), q = o.getContext("2d"); q.filter = "blur(11px)"; q.drawImage(c, -20, -10, 2440, 1120); return new THREE.Mesh(new THREE.PlaneGeometry(44, 20.2), new THREE.MeshBasicMaterial({ map: canvasTex(o), toneMapped: false, fog: false }));
}
/** A table's top, with the grain in it. */
function top3(w, d, color, grainA, r) { const g = new THREE.Group(); g.add(box(w, 0.34, d, 0.1, M(color, 0.48, 0.02), 0, -0.17, 0)); const c = new Card(w - 0.1, d - 0.1, (x, a, b) => { const n = seeded(r); for (let i = 0; i < 420; i++) { x.fillStyle = i % 3 ? grainA : "rgba(255,214,160,.05)"; x.fillRect(n() * a - 200, n() * b, 260 + n() * 900, 1 + n() * 2.4); } x.fillStyle = "rgba(20,10,4,.4)"; for (let y = b / 5; y < b - 4; y += b / 5) x.fillRect(0, y, a, 2); }, { px: 110, r: 0.08 }); lit(c, 0.55); c.castShadow = false; c.rotation.x = -Math.PI / 2; c.position.y = 0.004; g.add(c); return g; }

// where everything lies; wide it is a table's length, upright it goes away from us
const ON = { book: fit([-3.9, 0.9], [-0.1, -0.5]), page: fit([1.75, 1.0], [-1.0, 4.0]), calc: fit([-0.6, 1.5], [1.55, 3.0]), phone: fit([4.1, 1.9], [1.75, 5.6]), pile: fit([5.7, -1.7], [-1.35, -5.0]), mug: fit([3.1, -2.4], [2.5, -2.6]), lamp: fit([-3.4, -3.4], [2.5, -5.4]) };
const HEAD3 = fit(V3(-0.9, 5.0, -1.5), V3(1.0, 6.2, -2.6));
function kitchen() {
  return (K.kitchen ??= (() => {
    R.shadowMap.enabled = true; R.shadowMap.type = THREE.PCFShadowMap;
    const w = new THREE.Scene(); w.environment = stage().environment; w.fog = new THREE.Fog(0x0a0f12, 18, 60);
    w.add(top3(fit(25, 9.4), fit(10.4, 17), 0x8a5a32, "rgba(48,24,8,.17)", 3)); const wall = room("kitchen"); wall.position.set(fit(0.5, 0.4), fit(6.4, 9.5), fit(-9.5, -13)); wall.scale.setScalar(fit(0.88, 1.15)); w.add(wall);
    // the lamp, and its light
    const L = new THREE.Group(), en = M(0x1c5c46, 0.35, 0.25), steel = M(0xb9b4a6, 0.3, 0.9), [lx, lz] = ON.lamp, A = V3(lx, 0.2, lz), B = V3(lx - fit(0.9, -0.5), 3.6, lz - 0.2), C = HEAD3.clone().add(V3(0, 0.55, 0)), rod = (a, b, r) => { const m = mesh(new THREE.CylinderGeometry(r, r, a.distanceTo(b), 14), steel); m.position.copy(a).lerp(b, 0.5); m.quaternion.setFromUnitVectors(V3(0, 1, 0), b.clone().sub(a).normalize()); return m; };
    L.add(cyl(0.85, 0.92, 0.18, en, lx, 0.09, lz), rod(A, B, 0.055), rod(B, C, 0.055), mesh(new THREE.SphereGeometry(0.13, 20, 14), steel, B.x, B.y, B.z)); const shade = new THREE.Group(); shade.add(mesh(new THREE.CylinderGeometry(0.3, 0.98, 0.95, 48, 1, true), M(0x1c5c46, 0.35, 0.25, { side: THREE.DoubleSide }), 0, 0.12, 0), cyl(0.3, 0.3, 0.12, en, 0, 0.62, 0)); const inner = new THREE.Mesh(new THREE.CylinderGeometry(0.28, 0.955, 0.93, 48, 1, true), new THREE.MeshBasicMaterial({ color: 0xffd9a0, side: THREE.BackSide, toneMapped: false })); inner.position.y = 0.11; const bulb = new THREE.Mesh(new THREE.SphereGeometry(0.24, 24, 16), new THREE.MeshBasicMaterial({ color: 0xfff0cf, toneMapped: false })); bulb.position.y = -0.12; shade.add(inner, bulb); shade.position.copy(HEAD3); shade.rotation.set(-0.16, 0, 0.12); shade.traverse((o) => { o.castShadow = false; }); L.add(shade); w.add(L);
    const spot = new THREE.SpotLight(0xffd0a0, 420, 60, 1.12, 0.85, 1.75); spot.position.copy(HEAD3).add(V3(0, 0.1, 0)); spot.target.position.set(fit(0.2, -0.1), 0, fit(1.3, 1.6)); spot.castShadow = true; spot.shadow.mapSize.set(2048, 2048); spot.shadow.radius = 3.2; spot.shadow.bias = -0.0005; spot.shadow.camera.near = 0.5; spot.shadow.camera.far = 30; w.add(spot, spot.target);
    const moon = new THREE.DirectionalLight(0x8fb6e0, 0.5); moon.position.set(6, 7, -6); moon.castShadow = false; w.add(moon); const front = new THREE.DirectionalLight(0xffe6c8, 0.25); front.position.set(-3, 6, 9); w.add(front);
    const halo = glow("255,190,110"); halo.position.copy(HEAD3).add(V3(0, -0.2, 0.2)); halo.scale.setScalar(7); w.add(halo);
    const put = (o, [x, z], a = 0) => { o.position.set(x, 0, z); o.rotation.y = a; w.add(o); return o; };
    const pl = put(pile(39), ON.pile, -0.12), last = script("Zainab Yusuf", "60", 9), chidi = script("Chidi Okafor", "47", 2), bk = put(book(), ON.book, fit(0.05, 0.03)), ca = put(calc(), ON.calc, -0.12), red = pen(0xc0271d), blue = pen(0x1d3a7a), P = new Phone(); w.add(last, chidi, red, blue, P);
    P.traverse((o) => { if (o.isMesh && o.material.isMeshStandardMaterial) o.castShadow = true; });
    const mug = put(new THREE.Group(), ON.mug, 0.6), clay = M(0xd9d2c0, 0.45); mug.add(mesh(new THREE.LatheGeometry([[0, 0.02], [0.42, 0.02], [0.52, 0.1], [0.54, 1.2], [0.5, 1.22], [0.48, 0.2], [0, 0.16]].map(([a, b]) => new THREE.Vector2(a, b)), 48), clay), cyl(0.48, 0.48, 0.02, M(0x4a2712, 0.2), 0, 0.98, 0), (() => { const h = mesh(new THREE.TorusGeometry(0.3, 0.075, 14, 32), clay, 0.6, 0.62, 0); return h; })());
    const lock = new Card(0.944, 2.043, (g, a, b) => { const l = g.createLinearGradient(0, 0, a * 0.4, b); l.addColorStop(0, "#1c3b34"); l.addColorStop(1, "#0a1614"); D.round(g, 0, 0, a, b, 70, l); D.text(g, "23:04", a / 2, b * 0.2, 150, "#fff", { a: "center", f: "geo", w: 500 }); D.text(g, "Wednesday 9 December", a / 2, b * 0.245, 34, "#cfe0d8", { a: "center" }); }, { r: 0.128, px: 620 }); lock.position.z = 0.056; P.add(lock);
    const beads = Array.from({ length: 8 }, () => bead(0.05)); w.add(...beads);
    const amb = new THREE.HemisphereLight(0xaebfc4, 0x4a3626, 0.3); w.add(amb); const shine = matt(w);
    return { w, amb, shine, wall, spot, moon, front, halo, inner, bulb, shade, pl, last, chidi, bk, ca, red, blue, P, lock, beads };
  })());
}
/** on: the lamp; dim: the room, darker behind a phone. */
function light(k, on = 1, dim = 1) {
  k.spot.intensity = 340 * on * dim; k.halo.material.opacity = 0.62 * on * (0.4 + 0.6 * dim); k.inner.material.color.setRGB(lerp(0.05, 1, on), lerp(0.08, 0.82, on), lerp(0.08, 0.55, on)); k.bulb.material.color.setRGB(lerp(0.12, 1, on), lerp(0.14, 0.93, on), lerp(0.16, 0.78, on)); k.amb.intensity = lerp(0.12, 0.3, on) * dim; k.shine.forEach((m) => { m.envMapIntensity = lerp(0.05, 0.3, on) * dim; }); k.moon.intensity = lerp(0.95, 0.4, on) * dim; k.front.intensity = 0.3 * on * dim; const b = lerp(0.34, 0.55, on) * dim; k.wall.material.color.setRGB(b * lerp(0.8, 1, on), b, b * lerp(1.25, 0.95, on));
}
/** Everything where it lies when the marking is done. */
function rest(k, o = {}) {
  k.last.position.set(ON.pile[0], k.pl.h + 0.02, ON.pile[1]); k.last.rotation.set(-Math.PI / 2, 0, -0.1); k.last.set(1); k.chidi.set(1); show(k.chidi, !!o.chidi); k.chidi.position.set(ON.page[0], 0.02, ON.page[1]); k.chidi.rotation.set(-Math.PI / 2, 0, 0.07);
  lie(k.red, ON.page[0] + fit(0.9, 0.5), ON.page[1] + fit(1.5, 1.9), 0.5); show(k.blue, false); k.bk.write(o.rows ?? 0, 0, 0, 0); k.ca.position.set(ON.calc[0], 0, ON.calc[1]); k.ca.rotation.set(0, -0.12, 0); k.ca.scale.setScalar(1); k.ca.screen.set("|0"); k.P.position.set(ON.phone[0], 0.045, ON.phone[1]); k.P.rotation.set(-Math.PI / 2, 0, 0.16); k.P.scale.setScalar(1); k.P.lit(0.75); k.lock.lit(0.5); show(k.lock, true); if (k.P.ring) show(k.P.ring, false); k.beads.forEach((b) => show(b, false));
}
/** The camera at a place on the table: how near, how steep; off: the place stands right of the middle, clear of the words. */
const near = ([x, z], d, up0, off = fit(1.1, 0), lift = fit(0, 0.8), y = 0) => { const l = V3(x - off, y + lift, z); return [l.clone().add(V3(0, Math.sin(up0) * d, Math.cos(up0) * d)), l]; };
const WIDE = () => fit([V3(0.4, 6.4, 19.0), V3(0.4, 2.35, 0)], [V3(0, 17.5, 22.5), V3(0, 2.6, -0.8)]);

scene.table = async (s, t) => {
  const v = s.v, k = kitchen(); rest(k); light(k, 1);
  // the last one of the forty: the red circle, and onto the pile
  const c0 = v.marked[0] - 0.35, u = 0.999 * span(t, c0, 1.5), fly = glide(t, c0 + 1.85, 1.25), p0 = V3(ON.page[0], 0.02, ON.page[1]), p1 = V3(ON.pile[0], k.pl.h + 0.02, ON.pile[1]); k.last.set(Math.round(u * 50) / 50); k.last.position.copy(p0.clone().lerp(p1, fly)); k.last.position.y += Math.sin(Math.PI * fly) * 1.5; k.last.rotation.set(-Math.PI / 2 + Math.sin(Math.PI * fly) * 0.35, 0, lerp(0.06, -0.1, fly));
  const wr = span(t, c0 - 0.35, 0.35) * (1 - span(t, c0 + 1.5, 0.35)), a = -2 + cl((u - 0.45) / 0.5) * 6.7, cx = u < 0.45 ? -0.14 + (u / 0.45) * 0.28 : 0.28 * Math.cos(a), cz = u < 0.45 ? 0.02 + 0.1 * Math.sin(u * 40) : 0.26 * Math.sin(a) + 0.05, X = ON.page[0] + 1.4 - 0.425 + cx, Z = ON.page[1] - 1.98 + 0.375 + cz;
  if (wr > 0) { const q = k.red; lie(q, ON.page[0] + fit(0.9, 0.5), ON.page[1] + fit(1.5, 1.9), 0.5); const a0 = q.position.clone(), qa = q.quaternion.clone(); writeAt(q, X, 0.05, Z, t, u > 0.01 && u < 0.98 ? 1 : 0); q.position.lerp(a0, 1 - soft(wr)); q.quaternion.slerp(qa, 1 - soft(wr)); q.position.y += Math.sin(Math.PI * soft(wr)) * 0.5; }
  const first = fit([V3(-0.2, 4.4, 13.2), V3(-0.2, 3.0, 0)], [V3(0.2, 10.5, 19.0), V3(0.2, 4.4, -2)]), pileC = near(ON.pile, fit(8.2, 14.5), fit(0.44, 0.5), fit(1.7, -0.5), fit(0.7, 1.6)), penC = near([ON.page[0] + fit(1.65, 0.9), ON.page[1] + fit(1.0, 0.8)], fit(6.4, 10.0), fit(0.66, 0.72), fit(1.75, 0)), markC = near([ON.page[0] + 0.6, ON.page[1] - 0.8], fit(6.2, 11.8), fit(0.85, 0.85), fit(1.85, 0.6)), bookC = near([ON.book[0] + fit(0, 0), ON.book[1]], fit(9.4, 18.2), fit(0.78, 0.86), fit(1.5, 0), fit(0, 1.0));
  const c = go([first, 1], [pileC, glide(t, v.forty[0] - 1.15, 1.6)], [penC, glide(t, v.pen[0] - 1.0, 1.4)], [markC, glide(t, v.marked[0] - 1.05, 1.3)], [WIDE(), glide(t, c0 + 1.6, 1.7)], [bookC, glide(t, v.now[0] + 0.1, 2.6)]); c[0].z -= 0.10 * Math.min(t, 3); eye(c, t);
  bg({ night: 1 }); R.render(k.w, cam); under(fit(1 - 0.3 * Math.max(1 - glide(t, v.forty[0] - 1.15, 1.6), glide(t, c0 + 1.6, 1.7) * (1 - glide(t, v.now[0] + 0.1, 2.6))), 1));
  const y = fit(330, 0), sz = fit(104, 104); words("a0", 130, y, ["Eleven", "at night."], t, v.eleven[0] - 0.05, v.forty[0] - 0.45, sz); words("a1", 130, y, ["Forty", "scripts."], t, v.forty[0] - 0.05, v.pen[0] - 0.45, sz); words("a2", 130, y, ["One red pen."], t, v.pen[0] - 0.05, v.marked[0] - 0.6, sz); words("a3", 130, y, ["Miss Ife has marked", "every one of them."], t, v.marked[0], v.now[0] - 0.3, fit(76, 90)); words("a4", 130, y, ["And now, the part", "<b>nobody sees.</b>"], t, [v.now[0], v.now[0] + 1.05], 1e9, fit(84, 96));
};

// ---------------------------------------------------------------- the sums, by hand
const SAY4 = ["First test", "Second test", "Third test", "Exam"];
scene.sums = async (s, t) => {
  const v = s.v, k = kitchen(); rest(k); light(k, 1);
  // how many rows are written: Aisha's marks as they are said, then Amaka, then Bala, then all of them
  const hs = ["t1", "t2", "t3", "t4"].map((h) => v[h][0] + 0.25), one = t < v.write[0] ? hs.reduce((n, h, i) => (t > h ? CELL[i] + 0.01 : n), 0) : t < v.write[0] + 0.3 ? CELL[3] + 0.01 : 1;
  let rows = one; if (t > v.next[0] - 0.1) rows = 1 + 0.999 * span(t, v.next[0] - 0.1, 1.35); if (t > v.more[0] - 0.1) rows = 2 + 0.999 * span(t, v.more[0] - 0.1, 0.95); if (t > v.times[0] - 0.05) rows = 3 + 37 * Math.pow(span(t, v.times[0] - 0.05, 2.35), 1.35);
  let pl = 0; if (t > v.first[0] + 1.05) pl = 1; if (t > v.second[0] + 0.45) pl = 2; if (t > v.second[1]) pl = 2 + 38 * span(t, v.second[1], 1.0); const ringed = span(t, v.wrong[0] + 0.75, 0.7), cross = span(t, v.again[0] + 0.05, 1.0); k.bk.write(rows, pl, ringed, cross);
  // the calculator, on the page that is still empty; it moves off as she gets there
  const n0 = Math.min(39, Math.floor(rows)), kd = KIDS[n0], off = glide(t, v.times[0] - 0.4, 0.9), typed = t < v.add[0] - 0.15 ? "|0" : t < v.next[0] ? (() => { const seq = [["9", "9"], ["9+", "9"], ["9+9", "9"], ["9+9+", "9"], ["9+9+9", "9"], ["9+9+9+", "6"], ["9+9+9+61", "61"], ["9+9+9+61", "88"]], i = Math.min(7, Math.floor((t - v.add[0] + 0.15) / 0.125)); return seq[i].join("|"); })() : t < v.wrong[0] - 0.4 ? (() => { const f = rows - n0, sums = kd.sc.join("+"); return f < 0.7 ? sums.slice(0, Math.ceil(sums.length * f / 0.7)) + "|" : sums + "|" + kd.total; })() : "8+9+9+58|84";
  k.ca.screen.set(typed); const cb = V3(ON.book[0] + LW * 0.5 + fit(-0.64, -0.55), 0.13, ON.book[1] - 0.35), ch = V3(...fit([ON.book[0] + LW + 1.0, 0, ON.book[1] + 0.2], [ON.book[0] + 1.25, 0, ON.book[1] + 2.9])); k.ca.position.copy(cb.lerp(ch, off)); k.ca.position.y += Math.sin(Math.PI * off) * 0.4; k.ca.rotation.y = lerp(0.06, -0.1, off); k.ca.scale.setScalar(lerp(0.84, 1, off)); const busy = t > v.add[0] - 0.15 && t < v.times[1] + 1.2; k.ca.keys.forEach((q, i) => { q.position.y = 0.2 - (busy && Math.floor(t * 9.1) % 16 === (i * 7) % 16 ? 0.03 : 0); });
  // the pen goes where the last thing was written
  const rot = k.bk.rotation.y, place3 = (n, c) => { const [x, z] = cellAt(n, c); return V3(ON.book[0] + x * Math.cos(rot) + z * Math.sin(rot), 0.14, ON.book[1] - x * Math.sin(rot) + z * Math.cos(rot)); }; let at0;
  if (t < v.next[0] - 0.1) at0 = place3(0, t > v.write[0] - 0.2 ? 4 : Math.max(0, hs.filter((h) => t > h - 0.18).length - 1)); else if (rows < 40) at0 = place3(n0, Math.min(4, CELL.findIndex((c) => c > rows - n0))); else at0 = place3(ORDER[cl(Math.ceil(pl), 0, 39)], 5); if (ringed > 0) { const a = -1.4 + ringed * 6.7; at0 = place3(TOBI, 4).add(V3(0.126 * Math.cos(a), 0, 0.07 * Math.sin(a))); } if (cross > 0) at0 = place3(20, 5).add(V3(0.08 * Math.sin(cross * 26), 0, lerp(-0.08, 19.4 * ROWH / PX, cross)));
  const wet = ringed > 0 ? k.red : k.blue; show(k.blue, ringed <= 0); if (ringed > 0) show(k.red, true); writeAt(wet, at0.x, at0.y, at0.z, t, 1);
  // near the first row, then the two pages, then Tobi's row
  const [ax, az] = [place3(0, 3).x, place3(2, 3).z], A = near([ON.book[0] + fit(0, -0.55), az + fit(0.5, 0.3)], fit(6.7, 13.2), fit(1.02, 1.05), fit(1.72, 0.1), fit(0, 0.9)), B = near([ON.book[0] + fit(0.4, 0), ON.book[1]], fit(9.6, 18.2), fit(1.0, 1.0), fit(1.75, 0), fit(0, 1.1)), b0 = place3(ORDER[0], 4), F = near([b0.x + 0.1, b0.z + 0.3], fit(6.0, 11.4), 1.02, fit(1.75, 0.78), fit(0, 0.9)), tb = place3(TOBI, 3), Q = near([tb.x + 0.15, tb.z - 0.25], fit(5.2, 9.8), fit(0.98, 1.0), fit(1.62, 0.5), fit(0, 1.0));
  const c = go([A, 1], [B, glide(t, v.times[0] - 0.7, 1.9)], [F, glide(t, v.first[0] - 0.6, 1.5)], [Q, glide(t, v.wrong[0] - 0.75, 1.4)], [B, glide(t, v.again[0] - 0.5, 1.5)]); eye(c, t, 0.6);
  bg({ night: 1 }); R.render(k.w, cam); under(1);
  // her marks, as they are said
  const gone = glide(t, v.next[0] - 0.55, 0.45), y0 = fit(300, 226), gap = fit(92, 76); SAY4.forEach((l, i) => { const h = v["t" + (i + 1)][0], a = up(t, h - 0.05, 0.6) * (1 - gone); if (a <= 0.003) return; const e = el("m" + i, "row", `${l}<b>${KIDS[0].sc[i]}</b>`, fit(134, 92), y0 + i * gap + (1 - up(t, h - 0.05, 0.6)) * 18, a); e.style.cssText += `width:${fit(540, 896)}px;display:flex;padding:${fit(20, 14)}px 0;font-size:${fit(38, 38)}px`; });
  const w = up(t, v.write[0] - 0.05, 0.6) * (1 - gone); if (w > 0.003) { const e = el("m4", "row", `Aisha Bello<b class="lime">88</b>`, fit(134, 92), y0 + 4 * gap, w); e.style.cssText += `width:${fit(540, 896)}px;display:flex;padding:${fit(20, 14)}px 0;font-size:${fit(38, 38)}px`; e.querySelector("b").style.fontSize = "72px"; }
  const y = fit(330, 0), sz = fit(100, 104); words("b1", 130, y, ["Then", "the next child."], t, v.next[0], v.more[0] - 0.35, fit(92, 100)); words("b2", 130, y, ["And the next."], t, v.more[0], v.times[0] - 0.35, fit(92, 104)); words("b3", 130, y, ["<b>Forty times.</b>"], t, v.times[0], v.first[0] - 0.4, fit(104, 120)); words("b4", 130, y, ["Then, who", "came first?"], t, v.first[0], v.second[0] - 0.35, sz); words("b5", 130, y, ["Who came", "second?"], t, v.second[0], v.wrong[0] - 0.5, sz); words("b6", 130, y, ["And if one", "number is wrong…"], t, v.wrong[0], v.again[0] - 0.35, fit(80, 100)); para("b6p", fit(134, 96), fit(545, 520), "8 + 9 + 9 + 58 is 84. She wrote 48.", t, v.wrong[0] + 0.8, v.again[0] - 0.35, { size: fit(36, 42), cls: "warm" }); words("b7", 130, y, ["she starts", "<b>again.</b>"], t, v.again[0], 1e9, fit(108, 120));
};

// ---------------------------------------------------------------- she reads them out
const FR = { read: 2.7, open: 1.4, last: 27.69, done: 35.13 }; // seconds in the phone's film
const HEARD = [["Aisha Bello,", "sixty-one.", 0, 1.33], ["Amaka Nwosu,", "fifty-five.", 3.62, 1.35], ["Bala Musa,", "forty-nine.", 6.93, 1.1], ["Bisi Alade,", "sixty-three.", 9.97, 1.1], ["Chidi Okafor,", "seventy-four.", 13.01, 1.2], ["Daniel Etim,", "thirty-eight.", 16.13, 1.1]], LAST2 = [["Tobi Adeyemi,", "fifty-eight.", 0, 1.3], ["Zainab Yusuf,", "sixty.", 3.09, 1.25]];
const UP3 = fit(V3(0.9, 4.0, 1.2), V3(0, 6.3, 0.8)), SZ = fit(2.35, 1.95);
/** Her phone, lifted off the table towards us. */
function lift(k, rise, t) { const a = V3(ON.phone[0], 0.045, ON.phone[1]), tx = fit(-0.06, -0.55); k.P.position.copy(a.lerp(UP3, rise)); k.P.position.y += Math.sin(Math.PI * rise) * 0.5 + Math.sin(t * 0.8) * 0.02 * rise; k.P.rotation.set(lerp(-Math.PI / 2, tx, rise), fit(-0.13, -0.03) * rise + Math.sin(Math.PI * rise) * 0.3, lerp(0.16, 0, rise)); k.P.scale.setScalar(lerp(1, SZ, rise)); k.P.lit(lerp(0.75, 1, rise)); show(k.lock, rise < 0.4); }
const HELD = (d = 0) => fit([V3(UP3.x - 2.75, UP3.y + 0.55, UP3.z + 11.6 - d), V3(UP3.x - 2.75, UP3.y - 0.02, UP3.z)], [V3(0, UP3.y + 3.6, UP3.z + 12.6 - d), V3(0, UP3.y + 0.78, UP3.z)]);
const RISEN = (t, a) => glide(t, a, 1.9);
/** What the light behind her words does: a soft dark at the left, or upright at the top. */
const dark = (a) => side("#080a0c", a, 0);
function reading(t, v) { // the phone's film, second by second
  if (t < v.read1[0] - 2.7) return 0; if (t < v.read1[1] + 2.0) return FR.read + (t - v.read1[0]); const a = v.read1[1] + 2.0, f0 = FR.read + a - v.read1[0], b = v.read2[0] - 0.66; if (t < b) return lerp(f0, 27.03, (t - a) / (b - a)); return FR.last + (t - v.read2[0]);
}
scene.reads = async (s, t) => {
  const v = s.v, k = kitchen(), rise = RISEN(t, v.term[0] + 0.55); rest(k); light(k, 1, lerp(1, 0.6, rise)); lift(k, rise, t); show(k.red, true);
  const f = reading(t, v); await k.P.show("read", Math.min(1463, f * 30)); press(k.P, 209, 578, f, FR.open + 0.05); if (f > 34) press(k.P, 271, 774, f, FR.done + 0.05);
  const slow = soft(span(t, v.read1[0], 18)) * 1.0 * (1 - glide(t, v.names[0] - 0.4, 1.6)); eye(go([WIDE(), 1], [HELD(slow), glide(t, v.term[0] + 0.35, 2.3)]), t, 1);
  // each thing she says goes into the phone as a light
  const says = [...HEARD.map((h) => [v.read1[0] + h[2] + h[3], h]), ...LAST2.map((h) => [v.read2[0] + h[2] + h[3], h])]; k.beads.forEach((b, i) => { const u = span(t, says[i][0] + 0.55, 0.9); show(b, !TALL && u > 0 && u < 1); /* upright it would cross the names */ if (u > 0 && u < 1) { const e = io3(u), a = fit(V3(UP3.x - 3.1, UP3.y - 0.35, UP3.z + 1.2), V3(-0.9, UP3.y + 3.0, UP3.z + 0.8)), z = V3(UP3.x + fit(-0.3, 0), UP3.y - fit(1.7, 1.5), UP3.z + 0.25); b.position.copy(a).lerp(z, e); b.position.y += Math.sin(Math.PI * e) * 0.35; b.scale.setScalar(Math.sin(Math.PI * Math.min(u * 1.6, 1) * 0.5 + (u > 0.85 ? (u - 0.85) * 10 : 0))); } });
  bg({ night: 1 }); R.render(k.w, cam); const d0 = glide(t, v.term[0] - 0.3, 0.8); dark(d0);
  words("c1", 130, 330, ["This term, she", "picks up <b>her phone.</b>"], t, v.term[0], v.reads[0] - 0.3, fit(80, 96)); words("c2", 130, 330, ["And she <b>reads.</b>"], t, v.reads[0], v.read1[0] - 0.45, fit(100, 110));
  const quote = (key, h, a, b) => { head(key, fit(130, 92), fit(362, 262), fit(84, 92), [`“${h[0]}`], t, a, b); head(key + "s", fit(130, 92), fit(362, 262) + fit(108, 112), fit(104, 116), [`<b>${h[1].replace(".", ".”")}</b>`], t, a + h[3], b); };
  HEARD.forEach((h, i) => { const a = v.read1[0] + h[2] - 0.05; quote("q" + i, h, a, i < 5 ? v.read1[0] + HEARD[i + 1][2] - 0.5 : v.names[0] - 0.5); }); LAST2.forEach((h, i) => { const a = v.read2[0] + h[2] - 0.05; quote("z" + i, h, a, i ? v.read2[0] + 5.93 - 0.5 : v.read2[0] + LAST2[1][2] - 0.5); });
  const who = up(t, v.read1[0] + 0.1, 0.8) * (1 - glide(t, v.names[0] - 0.6, 0.4)) + up(t, v.read2[0], 0.6) * (1 - glide(t, v.read2[0] + 5.4, 0.4)); if (who > 0) para("ife", fit(134, 96), fit(300, 206), "Miss Ife", 9, 0, 1e9, { size: fit(34, 36), cls: "warm" }), (pool.ife.style.opacity = cl(who));
  words("c3", 130, 330, ["Each name she says,", "<b>it finds.</b>"], t, v.names[0], v.goes[0] - 0.2, fit(80, 96)); words("c4", 130, 330, ["Each score", "<b>goes in.</b>"], t, v.goes[0], v.read2[0] - 0.4, fit(100, 110)); words("c5", 130, 330, ["<b>“Done.”</b>"], t, v.read2[0] + 5.88, 1e9, fit(120, 128));
};
const io3 = (u) => (u < 0.5 ? 4 * u * u * u : 1 - Math.pow(-2 * u + 2, 3) / 2);

// ---------------------------------------------------------------- it asks
scene.asks = async (s, t) => {
  const v = s.v, k = kitchen(), down = glide(t, v.script[0] - 0.75, 1.35) * (1 - glide(t, v.fortyseven[1] - 0.1, 1.3)); rest(k, { chidi: true }); light(k, 1, lerp(0.6, 1, down)); lift(k, 1, t); k.P.position.y += down * 5.5; k.P.position.z -= down * 1.0; show(k.lock, false);
  const back = v.fortyseven[1] + 0.75, sub = v.until[1] - 0.25, f2 = t < v.script[1] ? Math.min(35.58 + t, 38.2) : t < sub - 0.7 ? Math.min(43.2, Math.max(39.75, 39.75 + (t - back) * 1.4)) : Math.min(47.2, 43.7 + (t - sub + 0.7)); // she types it, and then submits
  await k.P.show("read", f2 * 30); if (f2 > 41 && f2 < 43) press(k.P, 195, 712, f2, 42.05); if (f2 > 43) press(k.P, 195, 778, f2, 44.45);
  const sc = near([ON.page[0] + 0.45, ON.page[1] - 0.85], fit(5.6, 11.4), fit(0.92, 0.95), fit(1.5, 0.42), fit(0, 0.8)); eye(go([HELD(0), 1], [sc, down]), t, 1);
  bg({ night: 1 }); R.render(k.w, cam); dark(1); if (down > 0.02) under(down);
  words("d1", 130, 330, ["But this one is", "<b>seventy-four.</b>"], t, v.but[0], v.over[0] - 0.25, fit(84, 100)); words("d2", 130, 330, ["The exam is over", "<b>seventy.</b>"], t, v.over[0], v.asks[0] - 0.25, fit(84, 100)); words("d3", 130, 330, ["So, it", "<b>asks her.</b>"], t, v.asks[0], v.script[0] - 0.55, fit(110, 116)); words("d4", 130, 330, ["She checks", "the script."], t, v.script[0], v.fortyseven[0] - 0.3, fit(96, 104)); words("d5", 130, 330, ["<b>Forty-seven.</b>"], t, v.fortyseven[0], v.until[0] - 0.5, fit(104, 112)); words("d6", 130, 330, ["Nothing goes in,", "until <b>she says so.</b>"], t, [v.until[0], v.until[0] + 1.15], 1e9, fit(80, 96));
};

// ---------------------------------------------------------------- the other teachers
const SUBJ = [["Agricultural Science", "Mr Danjuma", "Sheet"], ["Basic Science", "Mrs Eze", "Sheet"], ["Basic Technology", "Mr Bassey", "Typed in"], ["Civic Education", "Mrs Lawal", "Sheet"], ["Computer Studies", "Mr Okoro", "Sheet"], ["English Language", "Mr Coker", "Sheet"], ["Home Economics", "Mrs Peters", "Read aloud"], ["Mathematics", "Miss Ife", "Read aloud"], ["Social Studies", "Mrs Lawal", "Typed in"]];
/** One subject's scores, as its teacher sent them. */
const sheetCard = (i) => new Card(1.5, 1.72, (g, w, h) => { D.round(g, 0, 0, w, h, 40, "#ffffff"); D.round(g, 0, 0, w, 132, 40, i === 7 ? "#c8f169" : "#e6efe9"); g.fillStyle = i === 7 ? "#c8f169" : "#e6efe9"; g.fillRect(0, 80, w, 52); D.text(g, SUBJ[i][0], 34, 62, 40, "#0d3b2e", { f: "geo", w: 500 }); D.text(g, `${SUBJ[i][1]} · ${SUBJ[i][2]}`, 34, 106, 27, "#3c5a4c"); ["CA1", "CA2", "CA3", "Exam"].forEach((c, j) => D.text(g, c, 366 + j * 76, 178, 23, "#7b8a82", { a: "center", w: 600 })); KIDS.slice(0, 9).forEach((q, r) => { const y = 226 + r * 53, m = q.student.subjects[i].scores; g.fillStyle = "#e9eeeb"; g.fillRect(30, y + 16, w - 60, 2); D.text(g, q.name, 34, y, 28, "#101613"); m.forEach((n, j) => D.text(g, String(n), 366 + j * 76, y, 28, "#101613", { a: "center", w: j === 3 ? 600 : 400 })); }); }, { r: 0.09, thick: 0.04, edge: 0xb9c7bf, px: 420 });
function results() { return (K.results ??= (() => { const w = stage({ key: 1.2 }), c = SUBJ.map((_, i) => sheetCard(i)), g = glow(), l = new Line(0.012, 0.3), b = broad(), q = calc(); w.add(g, ...c, l, b, q); q.traverse((o) => { o.castShadow = false; }); const key = new THREE.DirectionalLight(0xfff0d8, 1.2); key.position.set(3, 5, 5); w.add(key); return { w, c, g, l, b, q }; })()); }
/** The one page, small beside the words, as "comes together" leaves it. */
const WAIT = (o) => fit([1.24, 0, 0.3, -0.12, 0.18 + 0.27 * o], [0, -0.5, 0.3, 0, 0.3 + 0.36 * o]);
scene.others = async (s, t) => {
  const v = s.v, k = results(); show(k.l, false); show(k.q, false); look(Math.sin(t * 0.4) * 0.06, 0.05, fit(6.6, 9.4), 0, 0, 0);
  const all = v.each[0] + 2.1, g3 = glide(t, v.each[0] - 0.35, 1.4), IN = [[0, 0.1], [1, 0.32], [2, 0.54], [3, 0.2], [4, 0.44], [5, -9], [6, 0.66], [7, -99], [8, 0.8]], merge = glide(t, all, 1.15);
  k.c.forEach((c, i) => { // three rows of three; hers was there first, then English and Science come large
    const col = i % 3, rw = Math.floor(i / 3), G0 = fit(V3(0.36 + col * 0.86, 0.94 - rw * 0.94, 0), V3((col - 1) * 0.79, 0.44 - rw * 0.88, 0)), z = fit(0.51, 0.485); let a, big = 0, from = V3(4, 0, 0), B0 = G0;
    if (i === 7) { a = up(t, 0.1, 1.0); big = 1; B0 = fit(V3(0.3, -0.12, 0), V3(-0.5, -0.55, 0)); from = V3(0, -3, 0); } else if (i === 5) { a = up(t, v.english[0] - 0.25, 1.1); big = 1; B0 = fit(V3(0.98, 0.16, 0.45), V3(0.15, -0.1, 0.4)); from = V3(3.4, 1.4, 1); } else if (i === 1) { a = up(t, v.science[0] - 0.25, 1.1); big = 1; B0 = fit(V3(1.46, -0.16, 0.85), V3(0.38, -0.78, 0.9)); from = V3(3.4, -1.6, 1); } else { a = up(t, v.each[0] + IN[i][1] + 0.1, 1.0); from = V3((col - 1) * 2.5 + 1, i % 2 ? 3 : -3.4, 1.5); }
    const p = B0.clone().lerp(G0, big ? g3 : 1), sz = lerp(big ? fit(1.0, 0.86) : z, z, big ? g3 : 1), C0 = fit(V3(1.4, 0, 0), V3(0, -0.45, 0)); p.add(from.multiplyScalar(1 - a)); p.lerp(C0, merge); p.z += Math.sin(Math.PI * merge) * (0.4 + (i % 3) * 0.2) - merge * i * 0.012; p.y += Math.sin(t * 0.8 + i * 1.7) * 0.012;
    c.put(p.x, p.y, p.z, fit(-0.14, 0) * (1 - merge) + (1 - a) * 0.8, sz * lerp(1, 0.86, merge), 0, (1 - a) * 0.4 + (big ? (1 - g3) * [0, 0.04, 0, 0, 0, -0.03, 0, 0.03][i] : 0)).fade(cl(a * 2) * (1 - glide(t, all + 0.95, 0.5))); });
  const o = up(t, all + 0.75, 1.0); show(k.b, o > 0.01); k.b.set("0|0|0|0"); k.b.put(...WAIT(o)); k.b.fade(cl(o * 2)).lit(1); // and what comes of it: one page
  k.g.position.set(fit(1.4, 0), 0, -0.9); k.g.scale.setScalar(6); k.g.material.opacity = 0.12 + 0.5 * Math.sin(Math.PI * span(t, all + 0.6, 1.8)) + 0.12 * merge; bg({ pine: 1 }); R.render(k.w, cam);
  words("e1", 130, 330, ["And she’s not", "the only one."], t, v.only[0], v.english[0] - 0.3, fit(92, 100)); words("e2", 130, 330, ["English", "<b>sends a sheet.</b>"], t, v.english[0], v.science[0] - 0.28, fit(92, 104)); words("e3", 130, 330, ["Science", "<b>sends a sheet.</b>"], t, v.science[0], v.each[0] - 0.3, fit(92, 104)); words("e4", 130, 330, ["Each teacher brings", "their own subject."], t, v.each[0], all - 0.1, fit(72, 92)); words("e5", 130, 330, ["And it all", "<b>comes together.</b>"], t, all + 0.15, 1e9, fit(88, 104));
};

// ---------------------------------------------------------------- the sums, done
const TOP = [...CLASS.students].sort((a, b) => a.position - b.position).slice(0, 9), ALPHA = [...TOP].sort((a, b) => (a.name < b.name ? -1 : 1)), SHORT = ["Agric", "B. Sci", "B. Tech", "Civic", "Comp", "Eng", "H. Ec", "Maths", "Social"], letter = (n) => (n >= 70 ? "A" : n >= 60 ? "B" : n >= 50 ? "C" : n >= 45 ? "D" : n >= 40 ? "E" : "F");
/** The class's results, filled in as they are said. set([totals, grades, averages, places]) each 0 → 1. */
function broad() {
  const w0 = fit(4.9, 2.62), h0 = fit(2.72, 3.5); return new Card(w0, h0, (g, w, h, u) => {
    const [a, b, c, d] = String(u || "0|0|0|0").split("|").map(Number), PEN = "#101613", soft0 = "#6b7a72", RH = fit(97, 126), Y0 = fit(232, 268); D.round(g, 0, 0, w, h, 54, "#ffffff"); D.text(g, "JSS 2A", 56, 88, 54, PEN, { f: "geo", w: 500 }); D.text(g, "First term 2026/2027 · 40 students", fit(256, 56), fit(86, 136), 32, soft0);
    const X = fit(SHORT.map((_, i) => 470 + i * 126), []), XT = fit([1640, 1790, 1960], [560, 0, 830, 1010]), hd = fit(156, 194); if (!TALL) SHORT.forEach((q, i) => D.text(g, q, X[i], hd, 27, soft0, { a: "center", w: 600 })); const H0 = (q, x, k) => { g.globalAlpha = cl(k * 3); D.text(g, q, x, hd, 27, "#0f4a39", { a: "center", w: 700 }); g.globalAlpha = 1; };
    H0("Total", fit(XT[0], 520), a); if (TALL) H0("Grades", 675, b); H0("Average", fit(XT[1], 840), c); H0("Place", fit(XT[2], 1010), d);
    ALPHA.forEach((q, i) => { const e = soft(cl((d - 0.25) / 0.75)), y = Y0 + lerp(i, q.position - 1, e) * RH, one = q.position === 1; if (one && d > 0) { g.globalAlpha = cl(d * 1.6); D.round(g, 26, y - RH * 0.56, w - 52, RH * 0.84, 24, "#dff5a8"); g.globalAlpha = 1; } g.fillStyle = "#e6ece8"; if (e < 0.02 || e > 0.98) g.fillRect(40, y + RH * 0.34, w - 80, 2); D.text(g, q.name, 56, y, fit(34, 38), PEN, { w: 600 });
      const go0 = (k) => cl(k * 1.9 - i * 0.1), num = (v0, k) => String(Math.round(v0 * soft(k)));
      if (!TALL) q.subjects.forEach((m, j) => { const k = go0(b); D.text(g, String(m.total), X[j] - (k > 0 ? 14 : 0), y, 34, PEN, { a: "center" }); if (k > 0) { g.globalAlpha = k; D.text(g, letter(m.total), X[j] + 28, y, 27, "#1f8f5a", { a: "center", w: 700 }); g.globalAlpha = 1; } });
      const k1 = go0(a), k3 = go0(c); if (k1 > 0) D.text(g, num(q.total, k1), fit(XT[0], 520), y, 38, PEN, { a: "center", w: 600 }); if (TALL && go0(b) > 0) { g.globalAlpha = go0(b); D.text(g, q.grades.slice(0, 2).map((z) => z.grade + " " + z.n).join("  "), 675, y, 32, "#1f8f5a", { a: "center", w: 700 }); g.globalAlpha = 1; } if (k3 > 0) D.text(g, (q.average * soft(k3)).toFixed(1), fit(XT[1], 840), y, 40, PEN, { a: "center", f: "geo", w: 500 }); if (d > 0.1) { g.globalAlpha = cl((d - 0.1) * 3); D.text(g, nth(q.position), fit(XT[2], 1010), y, 38, one ? "#0d3b2e" : PEN, { a: "center", w: 700 }); g.globalAlpha = 1; } });
  }, { r: 0.13, thick: 0.07, edge: 0xb9c7bf, px: 420 });
}
scene.done = async (s, t) => {
  const v = s.v, k = results(), q = Math.round; k.c.forEach((c) => c.fade(0)); show(k.l, false); const a = glide(t, 0, 0.95), z = glide(t, v.nobody[0] - 0.75, 1.3), r = (h, d) => q(span(t, v[h][0] - 0.05, d) * 60) / 60;
  look(Math.sin(t * 0.4) * 0.08, 0.05, fit(lerp(6.6, 7.0, a), 9.4), 0, 0, 0); show(k.b, true); k.b.set([r("totals", 1.1), r("grades", 1.0), r("averages", 1.1), r("who", 1.4)].join("|")); const from = WAIT(1), to = [0, fit(-0.24, -0.42) + z * fit(0.12, 0.05) + Math.sin(t * 0.7) * 0.012 * a, -z * 3.2, Math.sin(t * 0.35) * 0.05 * a, fit(0.95, 0.87)]; k.b.put(...from.map((x, i) => lerp(x, to[i], a))).fade(1); k.b.lit(lerp(1, 0.2, z));
  // the calculator, that nobody touched
  const c = up(t, v.nobody[0] - 0.3, 1.2); show(k.q, c > 0.01); k.q.screen.set("|0"); k.q.position.set(fit(0, 0), fit(-0.62, -0.8) - (1 - c) * 2.4 + Math.sin(t * 0.8) * 0.02, 1.0); k.q.rotation.set(1.0, 0, 0.1 - (1 - c) * 0.4 + Math.sin(t * 0.5) * 0.03); k.q.rotation.order = "ZXY"; k.q.scale.setScalar(fit(0.92, 0.98));
  k.g.position.set(0, -0.2, -1.6); k.g.scale.setScalar(9); k.g.material.opacity = 0.12 + 0.34 * Math.sin(Math.PI * span(t, v.who[0], 1.8)); bg({ pine: 1 }); R.render(k.w, cam);
  const y = fit(62, 214), sz = fit(92, 104); [["totals", "<b>Totals.</b>", "grades"], ["grades", "<b>Grades.</b>", "averages"], ["averages", "<b>Averages.</b>", "who"], ["who", "Who <b>came first.</b>", "nobody"]].forEach(([h, l, n]) => words("f" + h, W / 2, y, [l], t, v[h][0] - 0.05, v[n][0] - (h === "who" ? 0.4 : 0.3), sz, { center: true })); words("f9", W / 2, fit(110, 250), fit(["Nobody touched a calculator."], ["Nobody touched", "a calculator."]), t, v.nobody[0], 1e9, fit(92, 104), { center: true });
};

// ---------------------------------------------------------------- the head
const flag = (a, b, c) => (g, w, h) => { D.round(g, 0, 0, w, h, 50, "#ffffff"); g.save(); g.translate(48, 50); g.scale(3.2, 3.2); wire(g, "#b45309", 2, (x) => { x.moveTo(12, 3); x.lineTo(22, 21); x.lineTo(2, 21); x.closePath(); x.moveTo(12, 9); x.lineTo(12, 14.5); x.moveTo(12, 17.4); x.lineTo(12, 17.6); }); g.restore(); D.text(g, a, 150, 88, 44, "#101613", { w: 600 }); D.text(g, b, 150, 140, 32, "#5b6a62"); D.text(g, c, w - 44, 104, 34, "#b45309", { a: "right", w: 600 }); };
const NOTE = "Well done, Tobi. Your Mathematics is a joy to see.";
scene.head = async (s, t) => {
  const v = s.v, k = (K.head ??= (() => { const w = stage({ key: 2.0 }), ph = new Phone(), a = new Card(2.1, 0.44, flag("Basic Technology", "24 of 40 failed", "Most failed"), { r: 0.12, thick: 0.05, edge: 0xb9c7bf }), b = new Card(2.1, 0.44, flag("Ngozi Udeh", "Missed the Civic Education exam", "Absent"), { r: 0.12, thick: 0.05, edge: 0xb9c7bf }), n = new Card(2.24, 1.02, (g, x, h, u) => { D.round(g, 0, 0, x, h, 22, "#fbf6e6"); D.text(g, "For Tobi Adeyemi", 48, 74, 30, "#8a7f6c", { w: 500 }); D.write(g, [["Well done, Tobi. Your"], ["Mathematics is a joy to see."]], u, (q, l) => hand(g, q, 48, l[0][0] === "W" ? 188 : 282, 80, HAND)); if (u >= 1) D.text(g, "Mrs Fashola", 48, 374, 30, "#8a7f6c"); }, { r: 0.05, thick: 0.02, edge: 0xcfc6ac }), r = Array.from({ length: 40 }, () => new THREE.Mesh(face(0.5, 0.707, 0.01), pic(cardTex(), { color: 0xe9ece8 }))), g = glow(); w.add(g, ph, a, b, n, ...r); return { w, ph, a, b, n, r, g }; })());
  look(Math.sin(t * 0.4) * 0.08, 0.05, fit(5.6, 7.7), 0, 0, 0); const inn = up(t, 0, 1.2); place(k.ph, 1.24, inn, t, -0.24 + Math.sin(t * 0.4) * 0.04, 0);
  const jump = v.word[0] - 0.35, w0 = v.word[0] + 0.15, back = v.approves[1] + 0.95; // the parts of the phone's film: [from, its seconds, how fast]
  const S0 = [[-9, 2.3, 0], [0.3, 2.3, 1], [v.stands[0] - 0.2, 4.5, 1], [jump, 15.0, 1.6], [w0 + 1.1, 17.3, 1.6], [w0 + 3.25, 20.75, 1.7], [v.approves[0] - 0.55, 23.3, 1], [v.approves[0] + 0.55, 26.05, 1], [back, 29.0, 1.7], [v.publishes[0] - 0.35, 30.25, 1.3], [v.publishes[0] + 0.95, 32.2, 1]]; let j = 0; S0.forEach((x, i) => { if (t >= x[0]) j = i; }); const nxt = S0[j + 1], f = Math.min(S0[j][1] + (t - S0[j][0]) * S0[j][2], j === 1 ? 4.3 : j === 2 ? 5.75 : 35.6); void nxt;
  await k.ph.show("head", f * 30); const dipAt = [jump, back].reduce((m, x) => Math.min(m, Math.abs(t - x)), 9); k.ph.lit(dipAt < 0.22 ? 0.4 + 0.6 * soft(dipAt / 0.22) : 1); for (const [x, y, a] of [[195, 778, 22.5], [195, 712, 26.4], [195, 778, 30.6], [195, 728, 32.4]]) if (Math.abs(f - a) < 0.7) press(k.ph, x, y, f, a + 0.05);
  const off = glide(t, jump - 0.35, 0.8), X = fit(-1.1, 0), Y = fit(-0.36, -1.32); [[k.a, v.stands[0] + 0.35, 0], [k.b, v.missed[0] + 0.05, 1]].forEach(([c, a0, i]) => { const a = up(t, a0, 0.9); c.put(X - (1 - a) * 0.6 - off * 0.5, Y - i * fit(0.45, 0) + Math.sin(t * 0.8 + i) * 0.01, 0.35 + (TALL ? i * 0.12 : 0), fit(0.1, 0), fit(0.8, 0.86)).fade(cl(a * 2) * (1 - off) * (TALL && !i ? 1 - up(t, v.missed[0] - 0.1, 0.5) : 1)); });
  const n = up(t, v.word[0] + 0.5, 1.0), no = glide(t, v.approves[0] - 0.7, 0.8), typed = cl((f - 17.36) / 3.3); k.n.set(j >= 5 ? 1 : j < 3 ? 0 : Math.round(typed * 50) / 50); k.n.put(fit(-1.08, 0) - (1 - n) * 0.5 - no * 0.6, fit(-0.52, -1.34) + Math.sin(t * 0.8) * 0.012, 0.4, fit(0.1, 0), fit(0.78, 0.78), 0, 0.03).fade(cl(n * 2) * (1 - no));
  // published: a card for every child
  const p0 = v.publishes[1] + 0.35, rnd = seeded(9); k.r.forEach((c, i) => { const a = rnd(), b = rnd(), u = span(t, p0 + i * 0.022, 1.7), e = 1 - Math.pow(1 - u, 2.2); show(c, u > 0 && u < 1); c.position.set(fit(1.24, 0) + fit(-0.6 - a * 3.6, (a - 0.5) * 3.2) * e, fit(0.1, -0.4) + (b - 0.42) * fit(3.0, 4.6) * e + Math.sin(e * 3) * 0.2, 0.3 + e * (1.4 + rnd() * 2.0)); c.rotation.set((b - 0.5) * 0.8 * e, (a - 0.5) * 1.4 * e, (rnd() - 0.5) * 1.1 * e); c.scale.setScalar(0.25 + 0.75 * e); c.material.opacity = cl(u * 6) * (1 - soft(span(u, 0.72, 0.28))); });
  k.g.position.set(fit(1.24, 0), 0, -0.7); k.g.scale.setScalar(5); k.g.material.opacity = 0.12 + 0.5 * Math.sin(Math.PI * span(t, p0 - 0.2, 1.7)); bg({ pine: 1 }); R.render(k.w, cam);
  words("g1", 130, 230, ["The head", "still checks."], t, v.head[0], v.stands[0] - 0.3, fit(100, 104), { y: 212 }); words("g2", 130, 230, ["What", "<b>stands out?</b>"], t, v.stands[0], v.missed[0] - 0.28, fit(100, 104), { y: 212 }); words("g3", 130, 230, ["Who missed", "<b>the exam?</b>"], t, v.missed[0], v.word[0] - 0.4, fit(100, 104), { y: 212 }); words("g4", 130, 230, ["And a word", "for <b>each child.</b>"], t, v.word[0], v.approves[0] - 0.45, fit(92, 100), { y: 212 }); words("g5", 130, 330, ["Then she", "<b>approves.</b>"], t, v.approves[0], v.publishes[0] - 0.5, fit(112, 116), { y: 212 }); words("g6", 130, 330, ["And she", "<b>publishes.</b>"], t, v.publishes[0], p0 + 0.1, fit(112, 116), { y: 212 });
};

// ---------------------------------------------------------------- the report card, and its code
let cardMap; const cardTex = () => (cardMap ??= new THREE.TextureLoader().load(window.SCREENS + "/card.png", (x) => { x.colorSpace = THREE.SRGBColorSpace; x.anisotropy = 8; }));
/** The card as paper, a little curved, taking the light. */
function paperCard() { const w = 1.7, h = w * 3508 / 2481, g = new THREE.PlaneGeometry(w, h, 24, 24), p = g.attributes.position; for (let i = 0; i < p.count; i++) p.setZ(i, 0.05 * Math.cos(p.getX(i) * 1.6) + 0.02 * Math.sin(p.getY(i) * 1.4)); g.computeVertexNormals(); const m = new THREE.Mesh(g, new THREE.MeshStandardMaterial({ map: cardTex(), roughness: 0.75, side: THREE.DoubleSide, envMapIntensity: 0.5 })); m.h = h; return m; }
scene.card = async (s, t) => {
  const v = s.v, k = (K.card ??= (() => { const w = stage({ key: 3.4, env: 1.0 }), c = paperCard(), ph = new Phone(), g = glow(), l = new Line(0.01, 0.26), b = bead(0.03); w.add(g, c, ph, l, b); return { w, c, ph, g, l, b }; })());
  const h = k.c.h, X = fit(0.95, 0), a = up(t, 0, 1.3), z = glide(t, v.code[0] - 0.85, 1.7), ph = up(t, v.code[0] + 0.75, 1.1); k.c.position.set(X, Math.sin(t * 0.6) * 0.012, 0); k.c.rotation.set(-0.04, fit(-0.2, -0.05) + (1 - a) * 0.8 + Math.sin(t * 0.5) * 0.03, 0.015);
  const crest = fit([V3(X - 0.55, 0.62, 2.7), V3(X - 0.95, 0.66, 0)], [V3(-0.22, 1.42, 4.9), V3(-0.22, 1.32, 0)]), whole = fit([V3(0.1, 0, 5.9), V3(-0.02, 0, 0)], [V3(0, 0.55, 8.7), V3(0, 0.46, 0)]), foot = fit([V3(0.17, -0.82, 3.35), V3(0.14, -0.78, 0)], [V3(-0.22, -0.55, 5.3), V3(-0.25, -0.58, 0)]); eye(go([crest, 1], [whole, glide(t, v.card[0] + 0.15, 2.7)], [foot, z]), t, 0.5);
  await k.ph.show("check"); show(k.ph, ph > 0.01); k.ph.put(fit(1.0, 0.1) + (1 - ph) * 1.6, fit(-0.76, -0.8), 0.3, fit(-0.16, -0.08), fit(0.58, 0.6)); const q = V3(X - 0.68, -1.02, 0.12), e = V3(fit(0.67, -0.18), fit(-0.86, -0.72), fit(0.5, 0.34)), u = glide(t, v.code[0] + 0.55, 1.0); k.l.along([q, q.clone().lerp(e, 0.5).add(V3(0, 0.12, 0.2)), e], false).lit(0, u, u > 0 ? 1 - glide(t, v.code[0] + 2.1, 0.8) * 0.5 : 0, 0); show(k.l, u > 0.01); show(k.b, u > 0.01 && u < 0.99); k.b.position.copy(k.l.point(u)); k.b.halo.material.opacity = 0.3; k.b.halo.scale.setScalar(0.4);
  k.g.position.set(X, 0, -0.9); k.g.scale.setScalar(6); k.g.material.opacity = 0.16; bg({ pine: 1 }); R.render(k.w, cam); if (TALL) top(0.85); else el("lft", "", "", 0, 0, 1).style.cssText += "width:1920px;height:1080px;z-index:-1;background:linear-gradient(90deg,#0a2a22f0 0,#0a2a22c0 30%,#0a2a2200 52%)";
  words("h1", 130, 330, ["Every child gets", "a report card,"], t, v.card[0], v.code[0] - 0.4, fit(84, 100), { y: 200 }); words("h1b", 130, 330 + 190, ["<b>in the school’s name.</b>"], t, v.card[0] + 1.55, v.code[0] - 0.4, fit(60, 76), { y: 424 }); words("h2", 130, 330, ["With a <b>code</b> on it."], t, v.code[0], v.code[0] + 1.05, fit(84, 100), { y: 200 }); words("h3", 130, 330, ["So anybody can", "check <b>it’s real.</b>"], t, v.code[0] + 1.2, 1e9, fit(84, 100), { y: 200 });
};

// ---------------------------------------------------------------- Tobi's house
const SMS = ["Tobi's First term result is ready.", "See it and download the report", "card on your family page."];
function house() {
  return (K.house ??= (() => {
    R.shadowMap.enabled = true; const w = new THREE.Scene(); w.environment = stage().environment; w.fog = new THREE.Fog(0x080d12, 14, 40); const wall = room("house"); wall.position.set(fit(1, 0.3), fit(5.2, 8.5), -9); wall.scale.setScalar(fit(0.82, 1.05)); w.add(wall);
    const T3 = top3(fit(8.4, 5.2), fit(5.0, 6.4), 0x5b3a24, "rgba(20,8,2,.22)", 8); w.add(T3); const leg = M(0x3a2415, 0.7); w.add(new THREE.Mesh(new THREE.PlaneGeometry(60, 40).rotateX(-Math.PI / 2), M(0x18130f, 0.8)).translateY(-6)); T3.children[0].receiveShadow = true;
    const chair = () => { const g = new THREE.Group(), m = M(0x6b4327, 0.6); g.add(box(2.7, 0.24, 2.6, 0.1, m, 0, -1.5, 0), box(0.24, 6.0, 0.24, 0.08, m, -1.2, -0.2, -1.2), box(0.24, 6.0, 0.24, 0.08, m, 1.2, -0.2, -1.2), box(2.5, 0.5, 0.18, 0.08, m, 0, 2.4, -1.2), box(2.5, 0.34, 0.16, 0.08, m, 0, 1.5, -1.2), box(2.5, 0.34, 0.16, 0.08, m, 0, 0.7, -1.2)); return g; }; // its back stands above the table
    const A = chair(), B = chair(); A.position.set(fit(-2.0, -1.25), 0, fit(-3.3, -4.2)); A.rotation.y = 0.08; B.position.set(fit(2.0, 1.35), 0, fit(-3.3, -4.2)); w.add(A, B);
    // the door, and the light that comes through it
    const door = new THREE.Mesh(new THREE.PlaneGeometry(1, 11), new THREE.MeshBasicMaterial({ color: 0xffcf8e, toneMapped: false, transparent: true, fog: false })); door.position.set(fit(5.6, 3.3), 3.2, -8.6); w.add(door); const dg = glow("255,190,110"); dg.position.set(fit(5.6, 3.3), 3.4, -8.2); w.add(dg);
    const warm = new THREE.SpotLight(0xffbf78, 0, 60, 0.5, 0.7, 1.4); warm.position.set(fit(8, 5.5), 7, -9); warm.target.position.set(0, 0, 0.5); warm.castShadow = true; warm.shadow.mapSize.set(2048, 2048); warm.shadow.radius = 3.5; warm.shadow.bias = -0.0006; w.add(warm, warm.target);
    const moon = new THREE.DirectionalLight(0x8fb6e0, 0.7); moon.position.set(-6, 7, -4); w.add(moon); const P = new Phone(), pg = new THREE.PointLight(0xcfeaff, 0, 9, 1.6), gl = glow("190,225,255"); w.add(P, pg, gl);
    const lock = new Card(0.944, 2.043, (g, a, b) => { const l = g.createLinearGradient(0, 0, a * 0.4, b); l.addColorStop(0, "#2a4f63"); l.addColorStop(1, "#0f1f2b"); D.round(g, 0, 0, a, b, 70, l); D.text(g, "19:42", a / 2, b * 0.19, 150, "#fff", { a: "center", f: "geo", w: 500 }); D.text(g, "Friday 11 December", a / 2, b * 0.235, 34, "#d3e2ea", { a: "center" }); D.round(g, 24, 440, a - 48, 262, 40, "#f7faf9"); D.round(g, 48, 468, 60, 60, 16, "#1f4e8c"); D.text(g, "B", 78, 512, 40, "#fff", { a: "center", w: 700 }); D.text(g, "Bright Hill Academy", 126, 510, 30, "#101613", { w: 700 }); D.text(g, "now", a - 50, 508, 24, "#6b7a72", { a: "right" }); SMS.forEach((x, i) => D.text(g, x, 50, 572 + i * 42, 30, "#26302b")); }, { r: 0.128, px: 620 }); lock.position.z = 0.056; P.add(lock);
    w.add(new THREE.HemisphereLight(0x8fa9c4, 0x2a2018, 0.13)); matt(w);
    return { w, wall, A, B, door, dg, warm, moon, P, pg, gl, lock };
  })());
}
scene.home = async (s, t) => {
  const v = s.v, k = house(), on0 = v.town[0] + 1.5, on = up(t, on0, 0.35), call = glide(t, v.calls[0] - 0.75, 1.6), rise = glide(t, v.queue[0] - 0.6, 1.9) * (1 - call), open = glide(t, v.calls[1] - 0.15, 1.5), pull = glide(t, v.calls[1] + 0.35, 1.5);
  k.wall.material.color.setRGB(0.6, 0.66, 0.78).multiplyScalar(lerp(1, 0.6, rise)); k.moon.intensity = 0.8;
  const base = V3(fit(0.3, 0), 0.045, fit(0.6, 1.0)), H3 = fit(V3(0.9, 3.4, 1.0), V3(0, 4.7, 1.0)); k.P.position.copy(base.lerp(H3, rise)); k.P.position.y += Math.sin(Math.PI * rise) * 0.4 + Math.sin(t * 0.8) * 0.02 * rise; k.P.rotation.set(lerp(-Math.PI / 2, fit(-0.06, -0.5), rise), fit(-0.13, -0.03) * rise, lerp(-0.12, 0, rise)); k.P.scale.setScalar(lerp(1, SZ, rise));
  const F = v.father[0], show2 = t > F - 0.9; show(k.lock, !show2); k.lock.lit(on); k.P.lit(on);
  if (t < F + 1.35) await k.P.show("family", cl((t - F + 0.55) / 1.25) * 40); else await k.P.show("pdf", cl((t - v.twice[0] + 0.25) / 1.5) * 60); const d = Math.min(Math.abs(t - F + 0.9), Math.abs(t - F - 1.35)); if (d < 0.22) { k.P.lit(0.45 + 0.55 * soft(d / 0.22)); k.lock.lit(0.45 + 0.55 * soft(d / 0.22)); } if (t > F) press(k.P, 195, 551, t, F + 1.15);
  k.pg.position.copy(k.P.position).add(V3(0, lerp(0.7, 0, rise), lerp(0, 1.0, rise))); k.pg.intensity = 16 * on * lerp(1, 0.5, rise) * (1 + 0.5 * Math.sin(Math.PI * span(t, on0, 0.9))); k.gl.position.copy(k.P.position).add(V3(0, 0, -0.3)); k.gl.scale.setScalar(lerp(5, 9, rise)); k.gl.material.opacity = 0.3 * on * lerp(1, 0.6, rise);
  k.door.scale.x = Math.max(0.001, open * fit(3.0, 2.2)); k.door.material.opacity = open; k.dg.scale.setScalar(12); k.dg.material.opacity = 0.42 * open; k.warm.intensity = 900 * open; k.B.position.z = fit(-3.3, -4.2) - pull * 0.9; k.B.rotation.y = -0.1 - pull * 0.42;
  const wide = fit([V3(-1.9, 5.0, 15.5), V3(-1.9, 1.9, 0)], [V3(0, 12.0, 21.0), V3(0, 2.8, 0)]), low = fit([V3(-1.5, 3.8, 11.4), V3(-1.5, 1.25, 0)], [V3(0, 9.0, 14.5), V3(0, 2.0, 0)]), held = fit([V3(H3.x - 2.75, H3.y + 0.55, H3.z + 11.6), V3(H3.x - 2.75, H3.y - 0.02, H3.z)], [V3(0, H3.y + 3.4, H3.z + 12.6), V3(0, H3.y + 0.78, H3.z)]), close = fit([V3(H3.x - 1.95, H3.y + 1.0, H3.z + 8.4), V3(H3.x - 1.95, H3.y + 0.62, H3.z)], [V3(0, H3.y + 2.9, H3.z + 9.6), V3(0, H3.y + 0.95, H3.z)]);
  const c = go([wide, 1], [low, soft(span(t, 0, 4.8)) * 0.8], [held, glide(t, v.queue[0] - 0.8, 2.1)], [close, glide(t, v.twice[0] - 0.4, 1.8)], [wide, glide(t, v.calls[0] - 0.9, 1.9)]); c[0].z -= 1.2 * soft(span(t, v.calls[0] + 0.6, 3.4)); eye(c, t);
  bg({ night: 1 }); R.render(k.w, cam); dark(lerp(0.75, 1, rise)); if (TALL) top(1);
  const y = 330; words("i1", 130, y, ["And across town…"], t, v.town[0], on0 - 0.12, fit(92, 104)); words("i2", 130, y, ["a phone", "<b>lights up.</b>"], t, on0 - 0.02, v.queue[0] - 0.55, fit(104, 112)); words("i3", 130, y, ["No queue", "at the school."], t, v.queue[0], v.here[0] - 0.3, fit(92, 104)); words("i4", 130, y, ["Tobi’s result", "<b>is here.</b>"], t, v.here[0], v.father[0] - 0.45, fit(96, 104)); words("i5", 130, y, ["His father", "reads it."], t, v.father[0], v.twice[0] - 0.4, fit(100, 108)); words("i6", 130, y, ["Then he reads it", "<b>again.</b>"], t, v.twice[0], v.calls[0] - 0.7, fit(80, 100)); words("i7", 130, y, ["Then he calls", "<b>his name.</b>"], t, v.calls[0], 1e9, fit(92, 104));
};

// ---------------------------------------------------------------- the lamp goes off
const CUT = () => SC.end.v.start[0] - 1.15;
scene.end = async (s, t) => {
  const v = s.v, cut = CUT();
  if (t < cut) {
    const k = kitchen(), off = span(t, v.lamp[0] + 0.55, 0.09), glim = 1 - off + 0.10 * Math.exp(-Math.max(0, t - v.lamp[0] - 0.64) * 5) * off; rest(k); light(k, glim); show(k.P, true); k.lock.lit(0.0); k.P.lit(0.05); const c = go([fit([V3(0.4, 5.6, 16.6), V3(0.4, 2.6, 0)], [V3(0, 15.5, 21.0), V3(0, 3.4, -0.8)]), 1]); c[0].z += 0.28 * t; eye(c, t, 0.6);
    bg({ night: 1 }); R.render(k.w, cam); top(1); if (!TALL) under(0.55); words("j1", 130, 330, ["And Miss Ife?"], t, v.ife[0], v.lamp[0] - 0.3, fit(104, 112)); words("j2", 130, 330, ["The lamp is off."], t, v.lamp[0], v.asleep[0] - 0.35, fit(96, 112)); words("j3", 130, 330, ["She’s <b>asleep.</b>"], t, v.asleep[0], 1e9, fit(112, 120)); return;
  }
  const k = (K.end ??= (() => { const w = stage(), m = mark(), g = glow("165,236,196"); w.add(g, m); return { w, m, g }; })()); look(0, 0, fit(6.2, 7.2), 0, 0, 0); const on = up(t, v.start[0] - 0.95, 1.7), Y = fit(0.46, 0.6);
  show(k.m, on > 0.001); k.m.position.set(0, Y + Math.sin(t * 0.9) * 0.018, 0); k.m.scale.setScalar(0.52 * lerp(0.4, 1, on)); k.m.rotation.set(0.1 + Math.sin(t * 0.6) * 0.04, lerp(-2.4, -0.22, on) + Math.sin(t * 0.45) * 0.12, 0); k.g.position.set(0, 0.3, -1.6); k.g.scale.setScalar(6.5); k.g.material.opacity = 0.12 + on * 0.18; bg({ pine: 1 }); R.render(k.w, cam);
  words("j9", W / 2, fit(640, 1010), ["Start with Taskiem"], t, v.start[0] - 0.05, 1e9, fit(118, 100), { center: true }); const u = up(t, v.start[0] + 0.7, 0.9); el("url", "cta", "taskiem.ng", W / 2, fit(828, 1190) + (1 - u) * 24, u, "translateX(-50%)");
};

const DIP = { table: [1.0, 0], sums: [0, 0.45], reads: [0.45, 0], asks: [0, 0.4], others: [0.4, 0], done: [0, 0], head: [0, 0], card: [0, 0.45], home: [0.7, 0.45], end: [0.6, 0.9] };
const LEAVES = ["done", "head"]; // the ground stays, and what stands on it goes softly
window.seek = async (id, t) => {
  used = new Set(); const s = SC[id], fine = id === "table" || id === "sums" ? 1.5 : window.SS || 2; if (R.getPixelRatio() !== fine) { R.setPixelRatio(fine); R.setSize(W, H, false); } await scene[id](s, t);
  const [a, b] = DIP[id], cut = id === "end" ? CUT() : -9, d = Math.max(a ? 1 - soft(span(t, 0, a)) : 0, b ? soft(span(t, s.dur - b, b - 1 / 30)) : 0, 1 - soft(cl(Math.abs(t - cut) / 0.4))); dip.style.opacity = d;
  const o = LEAVES.includes(id) ? 1 - soft(span(t, s.dur - 0.45, 0.45 - 1 / 30)) : id === "card" ? soft(span(t, -0.03, 0.42)) : 1; /* the report card comes softly onto the same ground */ small.canvas.style.opacity = o; ui.style.opacity = o;
  for (const k in pool) if (!used.has(k)) pool[k].style.display = "none";
  small.clearRect(0, 0, W, H); small.drawImage(R.domElement, 0, 0, W, H);
};
/** The film's cover. */
window.cover = async () => {
  const s = SC.reads, k = kitchen(); await window.seek("reads", s.v.read2[0] + 5.0); for (const n in pool) pool[n].style.display = "none"; dip.style.opacity = 0; k.beads.forEach((b) => show(b, false));
  light(k, 1, 1); await k.P.show("read", 34.4 * 30); k.P.position.copy(fit(V3(1.55, 3.55, 1.2), V3(0.2, 4.9, 0.6))); k.P.scale.setScalar(fit(2.05, 1.95)); const c = fit([V3(-0.6, 5.0, 15.8), V3(-0.6, 3.1, 0)], [V3(0, 15.0, 19.5), V3(0, 5.6, 0)]); look(...c[0], ...c[1]); R.render(k.w, cam); small.clearRect(0, 0, W, H); small.drawImage(R.domElement, 0, 0, W, H);
  TALL ? top(1) : under(1); head("cv", fit(112, 88), fit(210, 290), fit(120, 124), fit(["Forty scripts.", "One red pen.", "<b>One phone.</b>"], ["Forty scripts.", "One red pen.", "<b>One phone.</b>"]), 9, 0);
  const e = el("brand", "", window.WORDMARK, fit(118, 94), fit(912, 190), 1); e.firstElementChild.style.cssText = "height:64px;width:auto;display:block";
};
Object.assign(document.getElementById("gl"), { width: W, height: H });
const small = document.getElementById("gl").getContext("2d"); small.imageSmoothingQuality = "medium"; // the 3D is drawn twice as large, and made small here
window.ready = (async () => { start(document.createElement("canvas")); await Promise.all(["500 40px Geologica", "400 40px Inter", "500 40px Inter", "600 40px Inter", "700 40px Inter", "600 40px Caveat"].map((f) => document.fonts.load(f, "Aa₦0—’"))); await new Promise((ok) => { const i = new Image(); i.onload = ok; i.src = window.SCREENS + "/card.png"; }); cardTex(); await new Promise((ok) => setTimeout(ok, 400)); })();

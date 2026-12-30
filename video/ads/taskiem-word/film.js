// The pictures of the film: window.seek(scene, t) and window.cover(), timed from the narration (timeline.json).
// Made of the story film's parts (../taskiem-story/kit.js), and drawn with its render.mjs: FILM=../taskiem-word.
// The canvas is the real web builder's: its cards are pictures of its own (screens.py), each on a slab where it
// stands there (figures/graph.json), joined by its own lines.
import GRAPH from "./figures/graph.json";
import MANY from "./figures/many.json";
import CUES from "./figures/cues.json"; // where each thing happens in the phones' films
import { THREE, TALL, fit, W, H, D2R, R, cam, start, stage, look, at, cl, lerp, soft, span, up, glide, Phone, Card, D, Line, bead, glow, mark, slab, face, pic, rrect, canvasTex, radial, RoundedBoxGeometry } from "../taskiem-story/kit.js";

const T = window.TL, SC = Object.fromEntries(T.scenes.map((s) => [s.id, s])), V = THREE.Vector3, V3 = (x, y, z) => new V(x, y, z);
const ui = document.getElementById("ui"), dip = document.getElementById("dip"), BG = ["hand", "path", "pine", "night"].map((k) => [k, document.getElementById(k)]);
let used = new Set();
const pool = {}, K = {}, scene = {}; // K: what each scene builds, once
function el(key, cls, html, x, y, a, tf = "") {
  const e = (pool[key] ??= ui.appendChild(Object.assign(document.createElement("div"), { className: cls }))); used.add(key);
  if (e._h !== html) { e.innerHTML = html; e._h = html; }
  e.style.display = a > 0.003 ? "block" : "none"; e.style.opacity = a; e.style.left = x + "px"; e.style.top = y + "px"; e.style.transform = tf; return e;
}
/** A headline: each line comes up from behind an edge; it goes as it came. */
function head(key, x, y, size, lines, t, a, b = 1e9, o = {}) {
  if (!(t > (Array.isArray(a) ? a[0] : a) && t < b + 0.6)) return;
  const e = el(key, "h " + (o.cls || ""), lines.map((l) => `<span class="m"><span>${l}</span></span>`).join(""), x, y, 1, o.center ? "translateX(-50%)" : ""); e.style.fontSize = size + "px"; e.style.textAlign = o.center ? "center" : "left";
  [...e.children].forEach((m, i) => { const at0 = Array.isArray(a) ? a[i] : a + i * (o.gap ?? 0.14), u = up(t, at0, 0.95), g = 1 - soft(span(t, b, 0.4)); m.firstChild.style.transform = `translateY(${(1 - u) * 112}%)`; m.style.opacity = g * cl(u * 3); });
}
const bg = (m) => BG.forEach(([k, e]) => { e.style.opacity = m[k] ?? 0; e.style.display = m[k] ? "block" : "none"; });
const show = (o, v) => { o.visible = v; return o; };
const breathe = (t) => [Math.sin(t * 0.55) * 0.045, Math.sin(t * 0.43 + 1) * 0.03];
/** The camera: from the first place towards each next one, as far as its u. */
const go = (...w) => { const p = new V(), l = new V(); w.forEach(([[a, b], u], i) => { if (!i) { p.copy(a); l.copy(b); } else { p.lerp(a, u); l.lerp(b, u); } }); return [p, l]; };
/** Light on the canvas's ground, where the camera looks. */
const lightAt = (B, [, l], a = 0.34) => { B.spot.position.set(l.x - fit(0.2, 0), l.y + fit(0.7, -0.9), 0.024); B.spot.scale.set(11, 6.5, 1); B.spot.material.opacity = a; show(B.spot, a > 0.01); B.pool.material.opacity *= 1 - a / 0.34; show(B.pool, B.pool.material.opacity > 0.01); };
const CAMAT = new V(), out3 = (u) => 1 - (1 - u) ** 3;
const eye = ([p, l], t, k = 1) => { CAMAT.copy(l); const [bx, by] = breathe(t); look(p.x + bx * k, p.y + by * k, p.z, l.x + bx * 0.4 * k, l.y, l.z); };
/** The words: at the left foot of a wide picture; upright, at the top. */
function say(key, ls, t, a, b, o = {}) { head(key, fit(o.x ?? 124, 88), fit(o.y ?? 1080 - 96 - ls.length * (o.size ?? 84) * 1.13, o.ty ?? 262), fit(o.size ?? 84, o.tsize ?? 96), ls, t, a, b, o); }
/** The picture darkened under the words. */
function shade(k, a) {
  const c = "#040b09", e = el("shade-" + k, "", "", 0, 0, a), g = { foot: `linear-gradient(0deg,${c} 0,${c}e0 16%,${c}00 42%)`, top: `linear-gradient(180deg,${c} 0,${c}e6 22%,${c}00 40%)`, left: `linear-gradient(90deg,${c}f4 0,${c}e0 32%,${c}00 55%)`, under: `linear-gradient(0deg,${c} 0,${c} 25%,${c}00 34%)` }[k];
  e.style.cssText += `width:${W}px;height:${H}px;z-index:-1;background:${g}`;
}
/** Behind two lines of words at the foot, where the picture has words of its own. */
const under = (a) => shade("under", a);
const words = (a = 1) => shade(fit("foot", "top"), a);

// Soft shadows, and cheaply: only where five looks at the shadow disagree (its edge) are all seventeen taken.
{ const C = THREE.ShaderChunk, a = "shadow = (\n\t\t\t\ttexture2DCompare( shadowMap, shadowCoord.xy + vec2( dx0, dy0 )", i = C.shadowmap_pars_fragment.indexOf(a), end = ") * ( 1.0 / 17.0 );", j = C.shadowmap_pars_fragment.indexOf(end, i) + end.length; if (i < 0) throw new Error("three's shadows have changed"); const c = (x, y) => `texture2DCompare( shadowMap, shadowCoord.xy + vec2( ${x}, ${y} ), shadowCoord.z )`;
  C.shadowmap_pars_fragment = C.shadowmap_pars_fragment.slice(0, i) + `float five = ${c("dx0", "dy0")} + ${c("dx1", "dy0")} + ${c("dx0", "dy1")} + ${c("dx1", "dy1")} + ${c("0.0", "0.0")}; if ( five < 0.5 ) shadow = 0.0; else if ( five < 4.5 ) { ` + C.shadowmap_pars_fragment.slice(i, j) + " }" + C.shadowmap_pars_fragment.slice(j); }

// ---------------------------------------------------------------- pictures, once
const TEX = {}, NAMES = ["shell.jpg", "live.jpg", "rule.png", "asks.png", "tested.png", "pick.png", "code.png", "use-off.png", "use-on.png", ...Array.from({ length: 11 }, (_, i) => `use-w${i}.png`), "label-Yes.png", "label-No.png", ...GRAPH.a.nodes.map((n) => `m-${file(n.id)}.png`), ...Object.entries(MANY).flatMap(([k, g]) => g.nodes.map((n) => `${k}-${file(n.id)}.png`))];
function file(id) { return id === "__trigger" ? "_trigger" : id.replace(/[^\w-]/g, "_"); }
async function load() {
  await Promise.all(NAMES.map((n) => new Promise((ok, no) => { const i = new Image(); i.onload = () => { const t = new THREE.Texture(i); t.colorSpace = THREE.SRGBColorSpace; t.anisotropy = 16; t.needsUpdate = true; TEX[n] = t; ok(); }; i.onerror = () => no(new Error("no picture " + n)); i.src = `${window.SCREENS}/web/${n}`; })));
}
const M = (color, roughness = 0.5, metalness = 0, o = {}) => new THREE.MeshStandardMaterial({ color, roughness, metalness, ...o });
const mesh = (g, m, x = 0, y = 0, z = 0) => { const a = new THREE.Mesh(g, m); a.position.set(x, y, z); return a; };
const box = (w, h, d, r, m, x, y, z) => mesh(new RoundedBoxGeometry(w, h, d, 5, Math.min(r, w / 2.01, h / 2.01, d / 2.01)), m, x, y, z);
/** Light lying on a wall or a ground. */
function pool3(c) { const m = new THREE.Mesh(new THREE.PlaneGeometry(1, 1), new THREE.MeshBasicMaterial({ map: radial([[0, `rgba(${c},.9)`], [0.35, `rgba(${c},.42)`], [0.7, `rgba(${c},.1)`], [1, `rgba(${c},0)`]]), blending: THREE.AdditiveBlending, depthWrite: false, transparent: true, toneMapped: false })); m.renderOrder = 1; return m; }
/** A soft-edged rounded patch: a shadow under a card, or the light round one. */
const softs = {};
function patch(w, h, spread, add) {
  const k = [w, h, spread].map((n) => n.toFixed(2)).join();
  softs[k] ??= (() => { const px = 90, c = Object.assign(document.createElement("canvas"), { width: (w + spread * 4) * px, height: (h + spread * 4) * px }), g = c.getContext("2d"); g.filter = `blur(${spread * px * 0.72}px)`; g.fillStyle = "#fff"; g.beginPath(); g.roundRect(spread * 2 * px, spread * 2 * px, w * px, h * px, 0.14 * px); g.fill(); return canvasTex(c); })();
  return new THREE.Mesh(new THREE.PlaneGeometry(w + spread * 4, h + spread * 4), new THREE.MeshBasicMaterial({ map: softs[k], color: add ? 0xc8f169 : 0x000000, transparent: true, opacity: 0, depthWrite: false, toneMapped: false, blending: add ? THREE.AdditiveBlending : THREE.NormalBlending }));
}
/** A picture on a slab. */
class Tile extends THREE.Group {
  constructor(tex, w, h, r, o = {}) {
    super(); const d = o.d ?? 0.1; this.w = w; this.h = h;
    this.halo = patch(w, h, o.spread ?? 0.28, true); this.halo.position.z = -d - 0.004; this.shade = patch(w, h, 0.16, false); this.add(this.halo, this.shade); this.halo.renderOrder = 1;
    this.slab = new THREE.Mesh(slab(w + 0.014, h + 0.014, r + 0.007, d, 0.014), new THREE.MeshStandardMaterial({ color: o.edge ?? 0x39443c, metalness: 0.65, roughness: 0.32, transparent: true, envMapIntensity: 1.1 })); this.slab.position.z = -d / 2 - 0.002; this.add(this.slab);
    this.face = new THREE.Mesh(face(w, h, r), pic(tex)); this.face.renderOrder = 2; this.add(this.face); this.d = d;
  }
  tex(t) { this.face.material.map = t; return this; }
  /** a: how much of it is there; g: how much light round it. */
  is(a, g = 0, lit = 1) { lit *= this.lum ?? LIT; this.visible = a > 0.003; this.face.material.opacity = a; this.slab.material.opacity = a; this.halo.material.opacity = g * a * 0.75; this.shade.material.opacity = 0.7 * a; this.face.material.color.setScalar(lit); return this; }
}

// ---------------------------------------------------------------- the canvas
const U = 0.01, X = (x) => (x - 684) * U, Y = (y) => -(y + 2.75) * U, up0 = 0.26, LIT = 1.3; // canvas units → the 3D; a card's face stands this far off the ground
function points(d, z = 0.05) { // an arrow's own path
  const n = d.replace(/([MLQ])/g, " $1 ").trim().split(/[\s,]+/), out = []; let i = 0, x = 0, y = 0;
  const push = (a, b) => { const p = V3(X(a), Y(b), z); if (!out.length || out[out.length - 1].distanceTo(p) > 0.004) out.push(p); };
  while (i < n.length) { const c = n[i++]; if (c === "M" || c === "L") { x = +n[i++]; y = +n[i++]; push(x, y); } else if (c === "Q") { const a = +n[i++], b = +n[i++], e = +n[i++], f = +n[i++]; for (let k = 1; k <= 6; k++) { const u = k / 6; push((1 - u) ** 2 * x + 2 * u * (1 - u) * a + u * u * e, (1 - u) ** 2 * y + 2 * u * (1 - u) * b + u * u * f); } x = e; y = f; } }
  return out;
}
const TRI = (() => { const s = new THREE.Shape(); s.moveTo(0.06, 0); s.lineTo(-0.05, 0.05); s.lineTo(-0.05, -0.05); return new THREE.ShapeGeometry(s); })();
class Arrow extends THREE.Group {
  constructor(pts) { super(); this.line = new Line(0.012, 0.2).along(pts, false); this.tip = new THREE.Mesh(TRI, new THREE.MeshBasicMaterial({ color: 0xd9f79a, transparent: true, toneMapped: false })); this.tip.position.copy(pts[pts.length - 1]).add(V3(0.0, 0, 0.004)); this.run = new Line(0.018, 0.42).along(pts, false); this.run.position.z = 0.006; this.add(this.line, this.tip, this.run); }
  /** u: how much is drawn; k: how bright it stays. */
  drawn(u, k = 0.55) { this.line.lit(0, u, u > 0 ? k : 0, 0); show(this.tip, u > 0.97); this.tip.material.opacity = k; this.run.lit(0, 0, 0); return this; }
  lights(from, to) { this.run.lit(from, to, to > from ? 1 : 0, 0); }
}
function tick(r = 0.13) {
  const c = Object.assign(document.createElement("canvas"), { width: 128, height: 128 }), g = c.getContext("2d"); g.fillStyle = "#4bd18f"; g.beginPath(); g.arc(64, 64, 62, 0, 7); g.fill(); g.strokeStyle = "#0a1f16"; g.lineWidth = 12; g.lineCap = g.lineJoin = "round"; g.beginPath(); g.moveTo(38, 66); g.lineTo(56, 84); g.lineTo(91, 47); g.stroke();
  const o = new THREE.Group(), b = new THREE.Mesh(new THREE.CylinderGeometry(r, r, 0.05, 40).rotateX(Math.PI / 2), M(0x2f9a66, 0.35, 0.3)), f = new THREE.Mesh(new THREE.CircleGeometry(r * 0.98, 40), pic(canvasTex(c))); f.position.z = 0.027; const h = glow("75,220,150"); h.scale.setScalar(r * 7); o.halo = h; o.add(b, f, h); return o;
}
/** The builder's window with the workflow on it. */
function board() {
  const g = new THREE.Group(), B = { g, card: {}, arrow: {}, tick: {} };
  B.shell = new Tile(TEX["shell.jpg"], 18, 10.125, 0.16, { d: 0.2, edge: 0x4c5a50, spread: 0.6 }); g.add(B.shell); B.shell.lum = 1; /* always whole, so it hides at once what is behind it */ B.shell.face.material.transparent = B.shell.slab.material.transparent = false; B.shell.shade.visible = false; TEX["shell.jpg"].anisotropy = 4; for (const o of [B.shell.halo, B.shell.shade, B.shell.slab]) o.renderOrder = 0; B.shell.face.renderOrder = -1; B.pool = pool3("40,130,95"); B.pool.position.set(0, 0, 0.02); B.pool.scale.set(17.5, 7, 1); B.pool.material.opacity = 0.3; g.add(B.pool);
  for (const n of GRAPH.a.nodes) { const id = file(n.id), empty = id.startsWith("empty"), c = new Tile(TEX[`m-${id}.png`], 2.4, 0.62, 0.135, { d: 0.2, edge: id === "_trigger" ? 0x2f9f74 : 0x7d9184 }); c.home = V3(X(n.x + 120), Y(n.y + 31), empty ? 0.02 : up0); if (empty) { c.remove(c.slab, c.shade); } B.card[empty ? "empty" : id] = c; g.add(c); }
  for (const e of GRAPH.a.edges) { const k = { "__trigger:->check": "a", "check:p0->ask": "yes", "check:p1->empty:check/default": "no", "ask:->save": "b", "save:->tell": "c" }[e.id]; B.arrow[k] = new Arrow(points(e.d)); g.add(B.arrow[k]); }
  // the way of a No: past the empty place, and on to the next step
  B.past = new Line(0.018, 0.42).along([V3(X(596), Y(90), 0.05), V3(X(720), Y(90), 0.05), V3(X(846), Y(90), 0.05), V3(X(864), Y(86), 0.05), V3(X(870), Y(72), 0.05), V3(X(870), Y(50), 0.05), V3(X(874), Y(35), 0.05), V3(X(897), Y(31), 0.05)], false); g.add(B.past);
  for (const l of GRAPH.a.labels.filter((l) => l.w)) { const m = new THREE.Mesh(new THREE.PlaneGeometry(l.w * U, l.h * U), pic(TEX[`label-${l.text}.png`])); m.position.set(X(l.x + l.w / 2 - 0), Y(l.y + l.h / 2), 0.075); m.renderOrder = 4; B[l.text] = m; g.add(m); }
  for (const id of ["_trigger", "check", "ask", "save", "tell"]) { const k = tick(); B.tick[id] = k; B.card[id].add(k); k.position.set(1.16, 0.28, 0.05); }
  B.bead = bead(0.045); B.spot = pool3("46,150,108"); g.add(B.bead, B.spot); return B;
}
/** As it stands built: every card home, every arrow drawn, nothing running. */
function rest(B, o = {}) {
  B.shell.is(1, o.halo ?? 0.25); B.pool.material.opacity = 0.38 * B.shell.lum; for (const k in B.card) B.card[k].is(1, 0), B.card[k].position.copy(B.card[k].home), B.card[k].rotation.set(0, 0, 0), B.card[k].scale.setScalar(1);
  for (const k in B.arrow) B.arrow[k].drawn(1, 0.42); B.past.lit(0, 0, 0); for (const k in B.tick) show(B.tick[k], false); B.Yes.material.opacity = B.No.material.opacity = 1; show(B.Yes, true); show(B.No, true); show(B.bead, false); B.spot.material.opacity = 0; show(B.spot, false); show(B.pool, true);
}
/** A run: [step, when the light reaches it, when it leaves]; yes or no is the way it takes. */
function run(B, t, list, way, o = {}) {
  const legs = { check: ["a"], ask: ["yes"], save: way === "no" ? ["no", "past"] : ["b"], tell: ["c"] };
  if (way === "no") B.card.empty.is(1 - 0.92 * soft(span(t, list[1][2] + 0.15, 0.4)));
  list.forEach(([id, a, b], i) => {
    const on = span(t, a - 0.05, 0.25), off = soft(span(t, b, 0.8)), c = B.card[id]; if (t > a - 0.1) c.is(1, on * (1 - 0.72 * off) * (o.pulse?.(id, t) ?? 1)); const k = B.tick[id];
    if (i && !(o.wait === id) && t > b - 0.12) { show(k, true); const s = up(t, b - 0.12, 0.5); k.scale.setScalar(Math.max(0.001, s * (1 + 0.5 * Math.sin(Math.PI * span(t, b - 0.12, 0.35))))); k.halo.material.opacity = 0.7 * (1 - soft(span(t, b, 1.1))) + 0.12; }
    if (!i) return; const from = list[i - 1][2], u = span(t, from, a - from), L = legs[id].map((n) => (n === "past" ? { p: (v) => B.past.point(v), lit: (x, y) => B.past.lit(x, y, y > x ? 1 : 0, 0) } : { p: (v) => B.arrow[n].line.point(v), lit: (x, y) => B.arrow[n].lights(x, y) })); if (t < from) return;
    const e = soft(u) * L.length; L.forEach((l, j) => { const v = cl(e - j); l.lit(0, v); if (e >= j && e < j + 1 && u < 1) { show(B.bead, true); B.bead.position.copy(l.p(v)); B.bead.position.z = 0.12; } });
  });
}
/** Things drifting in the dark, for depth. */
function dust(w, n, spread, zs, color = "150,230,180") { const r = ((s) => () => ((s = Math.sin(s * 127.1 + 311.7) * 43758.5453), (s -= Math.floor(s))))(7), l = []; for (let i = 0; i < n; i++) { const g = glow(color); g.userData = [(r() - 0.5) * spread[0], (r() - 0.5) * spread[1], lerp(zs[0], zs[1], r()), r() * 6.28, 0.04 + r() * 0.12]; g.material.opacity = 0.1 + r() * 0.25; w.add(g); l.push(g); } return (t, cx = 0, cy = 0) => l.forEach((g) => { const [x, y, z, p, s] = g.userData; g.position.set(cx + x + Math.sin(t * 0.2 + p) * 0.3, cy + y + Math.cos(t * 0.16 + p) * 0.3, z); g.scale.setScalar(s * 2.4); }); }

// ---------------------------------------------------------------- the key a word makes
function key(word, o = {}) {
  const g = new THREE.Group(), w = o.w ?? 2.5, h = o.h ?? 0.78, d = 0.36, lime = o.lime ?? true;
  g.body = box(w, h, d, 0.13, new THREE.MeshPhysicalMaterial({ color: lime ? 0xb4e34a : 0x17342a, roughness: 0.36, clearcoat: 0.9, clearcoatRoughness: 0.2, envMapIntensity: lime ? 0.42 : 1.2, emissive: lime ? 0xa6dd2c : 0x0b2a20, emissiveIntensity: lime ? 0.2 : 0.6, transparent: true }), 0, 0, -d / 2);
  g.face = new Card(w * 0.94, h * 0.9, (c, a, b) => { if (o.icon) { const k = b * 0.34; c.save(); c.translate(a / 2 - k / 2, b * 0.17); c.scale(k / 24, k / 24); c.strokeStyle = o.dim ? "#8fb7a3" : "#d6ecdf"; c.lineWidth = 1.7; c.lineCap = c.lineJoin = "round"; c.stroke(new Path2D(o.icon)); c.restore(); D.text(c, word, a / 2, b * 0.8, b * 0.17, "#cfe3d8", { a: "center", f: "geo", w: 500 }); } else D.text(c, word, a / 2, b * 0.64, Math.min(b * 0.46, a / (word.length * 0.63)), lime ? "#0d3b2e" : "#dff3e6", { a: "center", f: "geo", w: 600 }); }, { r: 0.1 }); g.face.position.z = 0.004;
  g.halo = patch(w, h, 0.4, true); g.halo.position.z = -d - 0.02; g.add(g.halo, g.body, g.face); g.glow = (u) => { g.halo.material.opacity = u; return g; }; g.fade = (a) => { show(g, a > 0.003); g.body.material.opacity = a; g.face.material.opacity = a; return g; }; return g;
}
const ICON = {
  Invoice: "M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z M14 2v6h6 M8 13h8 M8 17h5", Stock: "M21 8v8a2 2 0 0 1-1 1.7l-7 4a2 2 0 0 1-2 0l-7-4A2 2 0 0 1 3 16V8a2 2 0 0 1 1-1.7l7-4a2 2 0 0 1 2 0l7 4A2 2 0 0 1 21 8z M3.3 7 12 12l8.7-5 M12 22V12",
  Payroll: "M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2 M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8 M22 21v-2a4 4 0 0 0-3-3.9 M16 3.1a4 4 0 0 1 0 7.8", Orders: "M6 2 3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4z M3 6h18 M16 10a4 4 0 0 1-8 0", Delivery: "M1 3h15v13H1z M16 8h4l3 3v5h-7z M5.5 21a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5 M18.5 21a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5",
  Leave: "M8 2v4 M16 2v4 M3 10h18 M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z", Receipt: "M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1z M8 8h8 M8 12h8 M8 16h5", Wallet: "M20 7H5a2 2 0 0 1 0-4h13v4 M3 5v14a2 2 0 0 0 2 2h15a1 1 0 0 0 1-1V8a1 1 0 0 0-1-1 M17 14h.01",
};
/** The keys an app comes with, on their plate, and the place with none. */
function keys() {
  return (K.keys ??= (() => {
    const w = stage({ key: 1.1 }), g = new THREE.Group(); w.add(g); const plate = box(9.6, 6.6, 0.5, 0.34, new THREE.MeshPhysicalMaterial({ color: 0x0a1c16, roughness: 0.55, metalness: 0.2, clearcoat: 0.4, envMapIntensity: 0.7 }), 0, 0, -0.55); g.add(plate);
    const all = [], names = ["Invoice", "Stock", "Payroll", "Orders", null, "Delivery", "Leave", "Receipt", "Wallet"]; const at0 = (i) => V3(((i % 3) - 1) * 3.0, (1 - Math.floor(i / 3)) * 2.02, 0.1);
    names.forEach((n, i) => { if (!n) return; const k = key(n, { w: 2.62, h: 1.68, lime: false, icon: ICON[n], dim: 1 }); k.position.copy(at0(i)); g.add(k); all.push(k); });
    const slot = new Card(2.62, 1.68, (c, a, b) => { c.strokeStyle = "#c8f169"; c.lineWidth = 9; c.setLineDash([34, 24]); c.lineCap = "round"; c.beginPath(); c.roundRect(12, 12, a - 24, b - 24, 56); c.stroke(); }, { r: 0.1 }); slot.position.copy(at0(4)).setZ(-0.28); g.add(slot); const gl = glow("200,241,105", { depth: false }); gl.position.copy(at0(4)).setZ(-0.1); g.add(gl);
    const mine = key("/my-expense", { w: 2.62, h: 1.68 }); mine.position.copy(at0(4)); g.add(mine); return { w, g, all, slot, gl, mine, at0, dust: dust(w, 26, [16, 10], [-6, 3]) };
  })());
}

// ---------------------------------------------------------------- 1. the calls
const CALL = (g, a, b, u) => { // the phone's own call screen: 1 ringing, 2 speaking
  const l = g.createLinearGradient(0, 0, a * 0.5, b); l.addColorStop(0, "#23463a"); l.addColorStop(1, "#0a1512"); D.round(g, 0, 0, a, b, 128 * a / 944, l); const c = a / 2; D.round(g, c - 122, 260, 244, 244, 122, "#d9b48a"); D.text(g, "D", c, 428, 130, "#4a2c10", { a: "center", f: "geo", w: 600 });
  D.text(g, "Dayo", c, 640, 112, "#fff", { a: "center", f: "geo", w: 500 }); D.text(g, u === 2 ? "00:07" : "Workshop · calling…", c, 716, 44, "#b9d2c5", { a: "center" });
  const y = b - 330, pt = "M5 4h3.4l1.7 4.3-2.1 1.3a11 11 0 0 0 5.4 5.4l1.3-2.1 4.3 1.7V18a2 2 0 0 1-2.2 2A15.6 15.6 0 0 1 3 6.2 2 2 0 0 1 5 4z"; const btn = (x, col, rot) => { D.round(g, x - 92, y - 92, 184, 184, 92, col); g.save(); g.translate(x, y); g.rotate(rot); g.scale(4.1, 4.1); g.translate(-11.5, -12); g.fillStyle = "#fff"; g.fill(new Path2D(pt)); g.restore(); };
  if (u === 2) btn(c, "#e2453c", 2.36); else { btn(c - 210, "#e2453c", 2.36); btn(c + 210, "#35b566", 0); D.text(g, "Decline", c - 210, y + 150, 36, "#b9d2c5", { a: "center" }); D.text(g, "Accept", c + 210, y + 150, 36, "#b9d2c5", { a: "center" }); }
};
function callPhone(w) { const P = new Phone(), c = new Card(0.944, 0.944 * 2532 / 1170, CALL, { px: 860, r: 0.128 }); c.position.z = 0.0412; P.add(c); P.lit(0); w.add(P); P.call = (u, l = 1) => { if (u) c.set(u); c.fade(u ? 1 : 0); c.lit(l); return P; }; return P; }
const HAND = "#1c3f94";
function press3() { // the workshop at night: the press turning, the sheets, the tins of ink, the bench
  return (K.press ??= (() => {
    R.shadowMap.enabled = true; const w = stage({ env: 0.35, key: 0.25, fog: [0x070d0c, 13, 30] });
    const bench = box(26, 0.5, 13, 0.1, M(0x2b2a26, 0.62, 0.25), 0, -0.25, 0); w.add(bench); const steel = new THREE.MeshStandardMaterial({ color: 0x9aa6a2, metalness: 1, roughness: 0.26 }), dark = M(0x24302c, 0.42, 0.5), P = new THREE.Group(); P.position.set(fit(2.5, 0), 0, -3.4); w.add(P);
    P.add(box(0.5, 4.4, 2.8, 0.12, dark, -3.9, 2.2, 0), box(0.5, 4.4, 2.8, 0.12, dark, 3.9, 2.2, 0), box(8.3, 0.34, 0.6, 0.1, dark, 0, 4.2, -0.6)); const rolls = [[0.72, 1.35, 0.5, 0], [0.5, 2.55, 0.35, 1], [0.38, 3.4, 0.1, 2], [0.62, 1.15, -0.85, 1]].map(([r, y, z, c]) => { const m = new THREE.Mesh(new THREE.CylinderGeometry(r, r, 7.3, 56).rotateZ(Math.PI / 2), c === 0 ? steel : c === 1 ? M(0x17201d, 0.35, 0.2) : new THREE.MeshPhysicalMaterial({ color: 0x9fd62e, roughness: 0.25, clearcoat: 1 })); m.position.set(0, y, z); P.add(m); return m; });
    for (const x of [-3.62, 3.62]) for (const [r, y, z] of [[0.72, 1.35, 0.5], [0.5, 2.55, 0.35]]) P.add(mesh(new THREE.CylinderGeometry(r * 1.12, r * 1.12, 0.12, 28).rotateZ(Math.PI / 2), steel, x, y, z));
    // the web of printed sheets, coming over the roller and down towards us
    const c = Object.assign(document.createElement("canvas"), { width: 1400, height: 1024 }), g = c.getContext("2d"); g.fillStyle = "#f3efe3"; g.fillRect(0, 0, 1400, 1024); for (let i = 0; i < 4; i++) for (let j = 0; j < 2; j++) { const x = 30 + i * 342, y = 26 + j * 512; g.fillStyle = ["#0f6b4f", "#e2a13a", "#c8452f", "#2c5fa8"][(i + j * 2) % 4]; g.fillRect(x, y, 312, 300); g.fillStyle = "#f3efe3"; g.beginPath(); g.arc(x + 156, y + 150, 84, 0, 7); g.fill(); g.fillStyle = "#33302a"; g.fillRect(x, y + 326, 250, 26); g.fillStyle = "#9a9486"; for (let k = 0; k < 4; k++) g.fillRect(x, y + 372 + k * 26, 300 - (k % 2) * 60, 10); }
    const t = canvasTex(c); t.wrapS = t.wrapT = THREE.RepeatWrapping; t.repeat.set(1, 1.5); const path = new THREE.CatmullRomCurve3([V3(0, 2.05, -0.25), V3(0, 2.06, 0.35), V3(0, 1.95, 0.9), V3(0, 1.4, 1.27), V3(0, 0.7, 1.75), V3(0, 0.2, 2.6), V3(0, 0.07, 4.2)]), pg = new THREE.PlaneGeometry(6.2, 1, 1, 60), q = pg.attributes.position; for (let i = 0; i < q.count; i++) { const v = path.getPointAt(0.5 - q.getY(i)); q.setXYZ(i, q.getX(i), v.y, v.z); } pg.computeVertexNormals(); const web = new THREE.Mesh(pg, new THREE.MeshStandardMaterial({ map: t, roughness: 0.8, side: THREE.DoubleSide })); P.add(web);
    const tins = [[0x1aa5d8, -1.0], [0xd6307e, 0.05], [0xf0c419, 1.1]].map(([col, x], i) => { const o = new THREE.Group(); o.add(mesh(new THREE.CylinderGeometry(0.46, 0.46, 0.7, 48), steel, 0, 0.35, 0), mesh(new THREE.CylinderGeometry(0.4, 0.4, 0.03, 48), new THREE.MeshPhysicalMaterial({ color: col, roughness: 0.08, clearcoat: 1 }), 0, 0.68, 0), mesh(new THREE.CylinderGeometry(0.465, 0.465, 0.34, 48, 1, true), M(col, 0.5), 0, 0.33, 0)); o.position.set(fit(4.6, 1.7) + x * fit(1, 0.55) * 1.1, 0, fit(1.6, -0.6) + (i % 2) * 0.5); w.add(o); return o; });
    // the book for writing it down, with nothing written
    const book = new Card(3.0, 3.9, (g, a, b) => { D.round(g, 0, 0, a, b, 16, "#f6f1e2"); D.text(g, "Money out", 110, 150, 104, HAND, { f: "hand", w: 600 }); g.fillStyle = "#c4513f"; g.fillRect(a * 0.64, 200, 3, b - 240); g.fillStyle = "#b9c8d2"; for (let y = 300; y < b - 40; y += 92) g.fillRect(40, y, a - 80, 3); D.text(g, "What for", 110, 262, 42, "#5f6a70", { w: 500 }); D.text(g, "How much", a * 0.67, 262, 42, "#5f6a70", { w: 500 }); }, { px: 460, r: 0.03 }); const bm = new THREE.MeshStandardMaterial({ map: book.t, roughness: 0.85 }); book.material = bm; const B = new THREE.Group(); B.add(book, box(3.1, 4.0, 0.14, 0.05, M(0x5a2f22, 0.6), 0, 0, -0.08)); B.rotation.x = -Math.PI / 2; B.rotation.z = 0.16; B.position.set(fit(-2.9, -1.35), 0.16, fit(1.9, 2.3)); w.add(B);
    const pen = new THREE.Group(); pen.add(mesh(new THREE.CylinderGeometry(0.07, 0.07, 2.3, 20), M(0x1b3f8f, 0.25)), mesh(new THREE.CylinderGeometry(0.07, 0.01, 0.22, 20), steel, 0, -1.26, 0), mesh(new THREE.CylinderGeometry(0.076, 0.076, 0.6, 20), M(0x132c66, 0.3), 0, 1.0, 0)); pen.rotation.set(Math.PI / 2, 0, -0.5); pen.position.set(fit(-0.95, 0.4), 0.09, fit(2.6, 3.4)); w.add(pen);
    const lamp = new THREE.SpotLight(0xffe0b0, 520, 40, 0.62, 0.75, 1.7); lamp.position.set(fit(-3.5, -3), 10, 5.5); lamp.target.position.set(fit(0.2, 0), 0, 0); lamp.castShadow = true; lamp.shadow.mapSize.set(2048, 2048); lamp.shadow.bias = -0.0005; lamp.shadow.radius = 5; w.add(lamp, lamp.target); const rim = new THREE.SpotLight(0x7fd8b4, 260, 40, 0.8, 0.9, 1.7); rim.position.set(9, 6.5, -8); rim.target = P; w.add(rim, new THREE.HemisphereLight(0x8fb6a8, 0x1a1410, 0.22));
    const ph = callPhone(w), pg2 = new THREE.PointLight(0xbdf0d8, 0, 7, 1.7), gl = glow("150,235,195"); w.add(pg2, gl); w.traverse((o) => { if (o.isMesh && o.parent !== ph && !o.material.isMeshBasicMaterial) o.castShadow = o.receiveShadow = true; }); return { w, P, rolls, t, B, pen, lamp, rim, ph, pg: pg2, gl, tins };
  })());
}
function car() { // the road at night, over a wheel
  return (K.car ??= (() => {
    const w = stage({ env: 0.3, key: 0.2 }), wheel = new THREE.Group(), rub = M(0x14191a, 0.55, 0.1); wheel.add(new THREE.Mesh(new THREE.TorusGeometry(2.5, 0.2, 24, 90), rub), box(1.5, 1.05, 0.3, 0.3, rub, 0, -0.1, -0.12), box(4.6, 0.36, 0.16, 0.08, rub, 0, 0.05, -0.16), box(0.4, 2.3, 0.16, 0.08, rub, 0, -1.2, -0.16)); wheel.position.set(fit(-1.2, 0.1), fit(-1.9, -3.2), 0.4); wheel.rotation.x = -0.35; w.add(wheel, box(24, 2.4, 2, 0.5, M(0x0c1112, 0.7), 0, -3.2, -1.2));
    const ph = callPhone(w), gl = glow("150,235,195"), rim = new THREE.PointLight(0xffb36a, 0, 30, 1.4), pl = new THREE.PointLight(0xbdf0d8, 14, 9, 1.6); rim.position.set(0, 2, 3); w.add(gl, rim, pl); const ls = Array.from({ length: 46 }, (_, i) => { const s = glow(["255,190,110", "255,90,70", "235,240,255"][i % 3]); s.userData = [i % 2 ? 1 : -1, (i * 0.618) % 1, (i * 0.377) % 1]; w.add(s); return s; }); return { w, wheel, ph, gl, rim, pl, ls };
  })());
}
scene.calls = async (s, t) => {
  const v = s.v, drive = t > v.driving[0] - 0.45 && t < v.yes[0] - 0.45;
  if (drive) {
    const k = car(), u = t - v.driving[0] + 0.45, ring = Math.sin(t * 74) * 0.012 * (Math.sin(t * 5.2) > -0.3); k.ph.call(1).put(fit(1.75, 0.35), fit(0.1, -0.45) + ring, 1.0, fit(-0.28, -0.12), 1.5, 0, ring); k.gl.position.set(k.ph.position.x, 0.1, 0.4); k.gl.scale.setScalar(6); k.gl.material.opacity = 0.34; k.pl.position.set(k.ph.position.x - 1, 0.2, 2.4); k.wheel.rotation.z = Math.sin(t * 1.6) * 0.09;
    k.ls.forEach((g) => { const [sd, p, q] = g.userData, z = (p + u * 0.33) % 1, d = lerp(-60, -3, z * z); g.position.set(sd * lerp(3.2, 6.5, q), sd > 0 ? lerp(0.4, 3.6, q) : lerp(0.1, 1.0, q), d); g.scale.setScalar(2.4 + 2.2 * z); g.material.opacity = 0.95 * soft(cl(z * 5)) * soft(cl((1 - z) * 4)); }); k.rim.intensity = 60 * Math.max(0, Math.sin(u * 3.1)) ** 4;
    look(0.0, fit(0.6, 0.9), fit(11.5, 14.5), 0, fit(-0.15, 0.2), 0); bg({ night: 1 }); R.render(k.w, cam); words(); say("a4", ["Sometimes", "she’s driving."], t, v.driving[0] - 0.05, v.yes[0] - 0.9); return;
  }
  const k = press3(), a = v.yes[0] - 0.45, state = t < 0.5 ? 0 : t < v.diesel[0] - 0.35 ? 1 : t < v.diesel[1] + 0.45 ? 2 : t < v.gen[0] - 0.35 ? 1 : t < v.gen[1] + 0.7 ? 2 : t < a ? 0 : t < v.yes[0] + 1.9 ? 2 : 0, ringing = state === 1 && Math.sin(t * 5.2) > -0.35, bz = ringing ? Math.sin(t * 82) : 0;
  k.rolls.forEach((r, i) => (r.rotation.x = t * 1.5 * (i % 2 ? -1 : 1) / (r.geometry.parameters.radiusTop || 1))); k.t.offset.y = t * 0.17; const rise = glide(t, 0.2, 1.5) * (1 - glide(t, v.yes[0] + 1.7, 1.3));
  k.ph.call(state || 1, state ? 1 : 0.03); k.ph.position.set(fit(1.35, 0.25), lerp(0.06, 1.9, rise) + Math.sin(t * 0.8) * 0.02 * rise, fit(2.7, 2.6)); k.ph.rotation.set(lerp(-Math.PI / 2, -0.24, rise), bz * 0.012 - 0.12 * rise, bz * 0.02 - 0.05 * (1 - rise)); k.ph.scale.setScalar(1.45); k.pg.position.copy(k.ph.position).add(V3(0, 0.3, 1)); k.pg.intensity = state ? 12 : 0; k.gl.position.copy(k.ph.position).add(V3(0, 0, -0.35)); k.gl.scale.setScalar(6.5); k.gl.material.opacity = state ? 0.26 + 0.1 * (ringing ? 1 : 0) : 0;
  const wide = fit([V3(0.9, 5.4, 15.6), V3(0.9, 1.35, 0)], [V3(0, 8.6, 19.5), V3(0, 2.6, 0)]), near = fit([V3(0.55, 3.5, 11.0), V3(0.35, 1.55, 1.5)], [V3(0.2, 5.0, 14.4), V3(0.2, 2.6, 1.5)]), page = fit([V3(-1.3, 7.2, 7.6), V3(-1.2, 0.1, 2.4)], [V3(-1.2, 12.6, 10.6), V3(-1.2, 1.7, 2.0)]);
  eye(go([wide, 1], [near, glide(t, 0.6, 4.6)], [page, glide(t, v.yes[0] + 1.6, 2.4)]), t); k.lamp.intensity = lerp(430, 620, glide(t, v.yes[0] + 1.6, 2)); bg({ night: 1 }); R.render(k.w, cam); words();
  say("a1", ["Dayo needs money.", "He calls Kemi."], t, v.needs[0] + 0.1, v.diesel[0] - 0.5); say("a2", ["“Madam, <b>diesel.</b>”"], t, v.diesel[0] - 0.05, v.gen[0] - 0.5); say("a3", ["“Madam, the", "<b>generator.</b>”"], t, v.gen[0] - 0.05, v.driving[0] - 0.8); say("a5", ["Sometimes", "she says yes…"], t, v.yes[0], v.yes[0] + 1.6); say("a6", ["and nobody", "<b>writes it down.</b>"], t, v.yes[0] + 1.95, 1e9);
};

// ---------------------------------------------------------------- 2. no button for that
scene.missing = async (s, t) => {
  const v = s.v, k = keys(); k.N ??= [["Under ₦50,000", "Just buy it."], ["Over ₦50,000", "Ask me first."]].map(([a, b], i) => { const c = new Card(3.3, 2.3, (g, w, h, u) => { D.round(g, 0, 0, w, h, 26, i ? "#f7d774" : "#f8f1dd"); g.fillStyle = "#0000000d"; g.fillRect(0, 0, w, 66); D.write(g, [[a], [b]], u, (s2, l) => { const first = l[0] === a; D.text(g, s2, w / 2 - (first ? 520 : 490) * w / 1386, first ? h * 0.44 : h * 0.76, first ? 170 * w / 1386 : 190 * w / 1386, first ? "#3b3a35" : i ? "#a02318" : "#14563f", { f: "hand", w: 600 }); }); }, { px: 420, r: 0.05, thick: 0.05, edge: i ? 0xb99b3c : 0xb9b29c }); k.w.add(c); return c; });
  const turn = glide(t, v.button[0] - 0.8, 1.5), into = glide(t, v.builds[0] + 0.55, 1.9), B = v.button[0];
  [["under", -1], ["over", 1]].forEach(([p, sd], i) => { const a = v[p][0] - 0.55, u = up(t, a, 1.1), c = k.N[i]; c.set(cl((t - v[p][0]) / 1.7)); c.fade(cl(u * 2) * (1 - soft(span(turn, 0.1, 0.6)))); c.put(fit(sd * 2.0, sd * 0.28), fit(0.55 + (1 - u) * 1.6, (i ? -1.75 : 1.0) + (1 - u) * 1.6) + Math.sin(t * 0.7 + i) * 0.03, 3.4 + (1 - u) * 1.4, -sd * 0.14 + (1 - u) * 0.6, 1, -0.06, sd * -0.035 + (1 - u) * 0.3); });
  k.all.forEach((q, i) => { const u = up(t, B - 0.55 + i * 0.07, 0.9), h = k.at0(i < 4 ? i : i + 1); q.position.copy(h).setZ(h.z + (1 - u) * 2.2); q.fade(cl(u * 1.6)); q.glow(0); }); show(k.g, turn > 0.001); k.g.position.set(0, lerp(-1.5, 0, turn), 0); k.g.rotation.set(-0.42 + 0.3 * into, lerp(0.5, 0.16, soft(span(t, B - 0.8, 4.5))), 0.03);
  // other people's rules, all round
  k.others ??= [["Credit?", "Ask me first."], ["Discount over", "10%: call me."], ["Count the", "crates twice."], ["No cash", "after 6 pm."], ["New stock:", "take a photo."], ["Sign before", "you load."], ["Refund: two", "must agree."], ["Late delivery?", "Tell them early."]].map(([a, b], i) => { const col = ["#f8f1dd", "#f7d774", "#d9efe0", "#f4c9b8"][i % 4], c = new Card(2.5, 1.75, (g, w, h) => { D.round(g, 0, 0, w, h, 18, col); g.fillStyle = "#0000000d"; g.fillRect(0, 0, w, 46); D.text(g, a, w * 0.1, h * 0.47, h * 0.24, "#3b3a35", { f: "hand", w: 600 }); D.text(g, b, w * 0.1, h * 0.78, h * 0.24, i % 2 ? "#a02318" : "#17409a", { f: "hand", w: 600 }); }, { px: 300, r: 0.04, thick: 0.04, edge: 0xa49b80 }); k.w.add(c); return c; });
  k.others.forEach((c, i) => { const [x, y, z, r0] = fit([[-3.75, 2.15, 0, 0.09], [3.85, 2.05, 0.4, -0.07], [-5.0, -0.3, -1.6, -0.06], [5.1, -0.4, -1.2, 0.08], [-3.2, -2.6, 0.6, -0.05], [3.4, -2.55, 0.2, 0.06], [0.3, 2.95, -2.4, -0.03], [0.1, -3.1, -2.0, 0.03]], [[-1.7, 5.4, 0, 0.09], [1.75, 4.4, 1, -0.07], [-1.9, -1.4, -0.6, -0.06], [1.9, -2.2, 0.6, 0.08], [-1.5, -4.3, 0.6, -0.05], [1.7, -5.2, 0.2, 0.06], [0.2, 7.0, -2.4, -0.03], [0.1, -6.9, -1.0, 0.03]])[i], a = 0.15 + i * 0.22, u = up(t, a, 1.3), g = soft(span(t, v.under[0] - 0.95 + (i % 4) * 0.05, 0.6)); c.fade(cl(u * 1.6) * (1 - g)); c.lit(lerp(0.62, 0.95, cl((z + 2.4) / 3))); if (c.visible) c.put(x * (1 + 0.5 * g) * lerp(1.25, 1, u), y * (1 + 0.5 * g) + Math.sin(t * 0.6 + i * 1.7) * 0.07 - (1 - u) * 0.9, z - (1 - u) * 5 + t * 0.09, -x * 0.03 + Math.sin(t * 0.5 + i) * 0.05, 1, 0, r0 + Math.sin(t * 0.4 + i * 2) * 0.02); });
  const p = 0.5 + 0.5 * Math.sin(t * 4.2); k.slot.fade(up(t, B + 0.55, 0.6) * lerp(0.7, 1, p)); k.gl.material.opacity = up(t, B + 0.55, 0.6) * lerp(0.16, 0.34, p) + into * 0.6; k.gl.scale.setScalar(3.4 + into * 9); show(k.mine, false); k.dust(t);
  const far = fit([V3(0, 0.3, 14.5), V3(0, -0.35, 0)], [V3(0, 0.6, 23.0), V3(0, 1.5, 0)]), grid = fit([V3(0.0, 0.2, 20.0), V3(0, -0.55, 0)], [V3(0, 0.4, 42), V3(0, 1.9, 0)]), inn = [V3(0, 0, 2.1), V3(0, 0, 0)];
  eye(go([far, 1], [grid, turn], [inn, into * into]), t, 1 - into); bg({ path: 1 }); R.render(k.w, cam); words((1 - into) * soft(span(t, v.under[0] - 1.0, 0.7))); dipTo(soft(span(t, s.dur - 0.5, 0.45)));
  const gone = v.under[0] - 0.85; head("b1", W / 2, fit(400, 700), fit(92, 88), ["Every business", "has something like this."], t, v.every[0], v.small[0] - 0.4, { center: true }); head("b2", W / 2, fit(400, 700), fit(92, 88), ["A small process,", "with its <b>own rules.</b>"], t, v.small[0], gone, { center: true });
  say("b3", ["Every business has its own rules."], t, v.under[0] + 0.1, B - 0.9, { size: 60, tsize: 58 }); say("b4", ["No app comes with", "<b>a button for that.</b>"], t, B, v.builds[0] - 0.35); say("b5", ["So Kemi", "<b>builds one.</b>"], t, v.builds[0], v.builds[0] + 1.35);
};

// ---------------------------------------------------------------- 3 and 4. the canvas, and its test
function canvas() { return (K.canvas ??= (() => { const w = stage({ key: 1.3 }), B = board(); w.add(B.g); const P = (tex, wd, r, o) => { const i = TEX[tex].image, p = new Tile(TEX[tex], wd, wd * i.height / i.width, r, { d: 0.09, edge: 0x5d7a4a, ...o }); w.add(p); return p; }; return { w, B, asks: P("asks.png", 2.5, 0.12), rule: P("rule.png", 3.5, 0.1), pick: P("pick.png", 2.9, 0.16), code: P("code.png", 3.6, 0.12), tested: P("tested.png", 5.6, 0.2, { edge: 0x2f9a66 }), dust: dust(w, 34, [24, 13], [-5, 3.5]) }; })()); }
const HOME = (id) => K.canvas.B.card[id].home;
scene.canvas = async (s, t) => {
  const v = s.v, k = canvas(), B = k.B; rest(B); const LAND = { _trigger: v.starts[0], check: v.question[0], ask: v.ask[0], empty: v.ask[0] + 0.3, save: v.save[0], tell: v.tell[0] };
  for (const id in LAND) { const a = LAND[id] - 0.3, u = up(t, a, 1.0), c = B.card[id], hit = Math.exp(-Math.max(0, t - a - 0.45) * 2.6) * span(t, a + 0.25, 0.2); c.is(cl(span(t, a, 0.35)), id === "empty" ? 0 : hit); c.position.copy(c.home).add(V3(0, (1 - u) * 0.9, (1 - u) * 3.0)); c.rotation.set((1 - u) * -0.7, (1 - u) * 0.35, 0); }
  const dr = { a: LAND.check, yes: LAND.ask, no: LAND.empty, b: LAND.save, c: LAND.tell }; for (const n in dr) { const u = glide(t, dr[n] - 0.05, 0.75); B.arrow[n].drawn(u, lerp(1, 0.42, soft(span(t, dr[n] + 0.8, 0.9)))); } B.Yes.material.opacity = soft(span(t, LAND.ask + 0.2, 0.3)); B.No.material.opacity = soft(span(t, LAND.empty + 0.2, 0.3));
  // "joins them up": the light goes through what she made
  { const a = v.picks[0] + 0.55; [["_trigger", null], ["check", "a"], ["ask", "yes"], ["save", "b"], ["tell", "c"]].forEach(([id, w], i) => { const g = a + i * 0.42, u = span(t, g - 0.4, 0.42); if (t > g - 0.05) B.card[id].is(1, Math.exp(-Math.max(0, t - g) * 1.7) * span(t, g - 0.05, 0.15)); if (w && u > 0) B.arrow[w].lights(soft(span(t, g + 0.25, 0.5)), soft(u)); }); }
  // what each one is asked, on a pane of its own under the card
  const pane = (p, card, a, b, dx, dy, r = -0.02) => { const u = up(t, a, 0.9), g = soft(span(t, b, 0.45)); p.is(cl(u * 1.6) * (1 - g), 0.35); p.position.set(HOME(card).x + dx, HOME(card).y + dy - (1 - u) * 0.5, 0.62 + (1 - u) * 0.8 + Math.sin(t * 0.9) * 0.015); p.rotation.set(0.05 + r, 0, 0); p.scale.setScalar(fit(1, 0.86)); };
  pane(k.asks, "_trigger", v.starts[0] + 1.75, v.question[0] - 0.62, fit(3.15, 0), fit(-0.2, -1.25)); pane(k.rule, "check", v.isit[0] - 0.1, v.ask[0] - 0.78, fit(3.5, 0), fit(-0.15, -1.55));
  { const a = v.picks[0] - 0.1, u = up(t, a, 1.0), g = soft(span(t, v.nocode[0] - 0.15, 0.5)), x = fit(6.6, HOME("tell").x), y = fit(-0.15, -2.55); k.pick.is(cl(u * 1.6) * (1 - g), 0.35); k.pick.position.set(x + (1 - u) * fit(1.6, 0), y - (1 - u) * fit(0, 1.2), fit(2.4, 0.9)); k.pick.rotation.set(0, fit(-0.3, 0), 0); k.pick.scale.setScalar(fit(1.02, 0.98)); }
  { const a = v.code[0] - 0.05, u = up(t, a, 1.0); k.code.is(cl(u * 1.6), 0.6); const sc = fit(2.0, 0.82); k.code.scale.setScalar(sc); k.code.position.set(fit(2.2, HOME("tell").x), fit(1.95, -1.5) - (1 - u) * 0.8, fit(1.6, 0.9)); k.code.rotation.set(0.03, fit(-0.12, 0), 0); } k.tested.is(0);
  // the camera goes along with the work
  const by = (id, d = 8.4) => { const h = HOME(id); return fit([V3(h.x - 1.9, h.y - 1.9, d + 0.6), V3(h.x + 1.25, h.y - 0.78, 0)], [V3(h.x + 0.35, h.y - 0.5, 12.9), V3(h.x, h.y + 0.32, 0)]); }, all = fit([V3(-4.6, -3.2, 22.6), V3(0.3, -0.75, 0)], [V3(-9.2, 1.0, 20.0), V3(-0.4, 1.0, 0)]), whole = fit([V3(-1.6, -1.2, 25.4), V3(0, -0.85, 0)], [V3(0, 0.6, 46), V3(0, 2.3, 0)]), low = fit([V3(-13.5, -7.5, 13.5), V3(-1.5, 0.6, 0)], [V3(-13, -7, 30), V3(-1.0, 3.2, 0)]);
  const two = fit([V3(-1.6, -2.4, 11.4), V3(1.35, -0.85, 0)], [V3(0.2, -0.3, 15.4), V3(0.05, 0.55, 0)]);
  eye(go([low, 1], [whole, out3(span(t, 0, 3.6))], [by("_trigger"), glide(t, v.builder[1] - 0.3, 2.0)], [by("check"), glide(t, v.question[0] - 0.5, 1.5)], [two, glide(t, v.ask[0] - 0.6, 1.5)], [by("save", 9.4), glide(t, v.save[0] - 0.5, 1.2)], [by("tell", 9.4), glide(t, v.tell[0] - 0.4, 1.2)], [fit(all, by("tell")), glide(t, v.picks[0] - 0.55, 1.9)], [fit(all, all), glide(t, v.nocode[0] - 0.6, 1.5) * fit(1, 1)], [fit(all, by("tell")), fit(0, glide(t, v.code[0] - 0.6, 1.4))]), t); lightAt(B, [0, CAMAT], 0.34 * glide(t, v.builder[1] - 0.3, 1.8));
  k.dust(t); bg({ path: 1 }); R.render(k.w, cam); words(); dipTo(1 - soft(span(t, 0, 0.6)));
  say("c1", ["This is Taskiem’s", "<b>workflow builder.</b>"], t, v.builder[0], v.starts[0] - 0.6); say("c2", ["First, <b>what starts it,</b>", "and what it asks for."], t, v.starts[0], v.question[0] - 0.4, { tsize: 88 }); say("c3", ["Then, <b>a question.</b>"], t, v.question[0], v.isit[0] - 0.28); say("c4", ["Is it over", "<b>₦50,000?</b>"], t, v.isit[0], v.ask[0] - 0.4); say("c5", ["If yes,", "<b>ask the owner.</b>"], t, v.ask[0], v.save[0] - 0.4); say("c6", ["Then, <b>save it.</b>"], t, v.save[0], v.tell[0] - 0.4); say("c7", ["Then, tell", "<b>the accountant.</b>"], t, v.tell[0], v.picks[0] - 0.4);
  say("c8", ["She picks each step,", "and <b>joins them up.</b>"], t, v.picks[0], v.nocode[0] - 0.3, { tsize: 92 }); say("c9", ["<b>No code.</b>"], t, v.nocode[0], v.code[0] - 0.35, { size: 120, tsize: 132 }); say("c10", ["If you do write code,", "there’s <b>a step for that too.</b>"], t, v.code[0], 1e9, { size: 76, tsize: 74 });
};
scene.test = async (s, t) => {
  const v = s.v, k = canvas(), B = k.B, g0 = v.tests[0] + 1.75; rest(B); for (const p of [k.asks, k.rule, k.pick, k.code]) p.is(0);
  run(B, t, [["_trigger", g0, g0 + 0.5], ["check", g0 + 1.15, g0 + 1.6], ["save", g0 + 2.9, g0 + 3.2], ["tell", g0 + 3.75, g0 + 4.1]], "no"); B.card.ask.is(lerp(1, 0.45, soft(span(t, g0 + 1.7, 0.5))), 0);
  const u = up(t, v.sent[0] - 0.35, 0.9); k.tested.is(cl(u * 1.5), 0.5); k.tested.position.set(fit(-0.4, 3.2), fit(1.75, -1.75) + (1 - u) * 0.7, 1.0); k.tested.scale.setScalar(fit(1.5, 0.82));
  const a = fit([V3(-6.0, -2.6, 13.0), V3(-2.7, -1.0, 0)], [V3(-4.6, -0.3, 15.5), V3(-4.6, 0.8, 0)]), b = fit([V3(0.4, -2.6, 13.4), V3(3.0, -1.0, 0)], [V3(3.4, -0.3, 15.5), V3(3.4, 0.8, 0)]), all = fit([V3(-2.6, -3.0, 21.4), V3(0, -0.85, 0)], [V3(3.2, -0.6, 21), V3(3.2, 0.8, 0)]);
  eye(go([a, 1], [b, glide(t, g0 + 0.7, 2.9)], [all, glide(t, v.sent[0] - 0.7, 1.8)]), t); lightAt(B, [0, CAMAT]); k.dust(t); bg({ path: 1 }); R.render(k.w, cam); words();
  say("d1", ["Before anyone uses it,", "she <b>tests it.</b>"], t, v.tests[0], v.tick[0] - 0.4, { tsize: 88 }); say("d2", ["Every step that runs", "<b>gets a tick.</b>"], t, v.tick[0], v.sent[0] - 0.4, { tsize: 92 }); say("d3", ["Nothing is sent.", "<b>No money moves.</b>"], t, [v.sent[0], v.money[0]], 1e9);
};

// ---------------------------------------------------------------- 5. it is given a word
scene.word = async (s, t) => {
  const v = s.v, k = (K.word ??= (() => { const w = stage({ key: 1.3 }), p = new Tile(TEX["use-off.png"], 6.4, 6.4 * 1530 / 2688, 0.16, { d: 0.14, edge: 0x5d7a4a, spread: 0.5 }), h = new Tile(TEX["shell.jpg"].clone(), 6.4, 6.4 * 60 / 560, 0.14, { d: 0.12, edge: 0x5d7a4a }); for (const o of [h]) { const m = o.face.material.map; m.repeat.set(560 / 1600, 60 / 900); m.offset.set(1 - 560 / 1600, 1 - 60 / 900); } const l = new Tile(TEX["live.jpg"].clone(), 6.4, 6.4 * 60 / 560, 0.14, { d: 0.12, edge: 0x9fd62e }); const m = l.face.material.map; m.repeat.set(560 / 1600, 60 / 900); m.offset.set(56 / 1600, 1 - 60 / 900); w.add(p, h, l); h.lum = l.lum = 1; const r = ring(); w.add(r); return { w, p, h, l, r, dust: dust(w, 30, [14, 9], [-6, 2]) }; })());
  const cut = v.publish[0] + 1.25;
  if (t > cut) { // the place that had none
    const q = keys(), a = t - cut; for (const n of [...(q.N ?? []), ...(q.others ?? [])]) n.fade(0); show(q.g, true); q.all.forEach((x, i) => { x.position.copy(q.at0(i < 4 ? i : i + 1)); x.fade(1).glow(0); }); const d = cl(a / 0.75), z = (1 - d * d) * 6, hit = Math.exp(-Math.max(0, a - 0.75) * 3.2) * (a > 0.75 ? 1 : 0); show(q.mine, true); q.mine.position.copy(q.at0(4)).setZ(0.1 + z - 0.1 * hit); q.mine.rotation.x = (1 - d) * 0.8; q.mine.glow(0.35 + hit * 0.65); q.slot.fade(1); q.gl.material.opacity = 0.12 + 0.4 * hit; q.gl.scale.setScalar(5 + 7 * (1 - Math.exp(-Math.max(0, a - 0.75) * 4))); q.g.position.set(0, 0, 0); q.g.rotation.set(-0.42, lerp(0.22, 0.06, soft(cl(a / 2.4))), 0.03); q.dust(t);
    eye(go([fit([V3(0, 0.1, 15), V3(0, -0.45, 0)], [V3(0, 0.2, 30), V3(0, 1.3, 0)]), 1], [fit([V3(0, 0.2, 17.5), V3(0, -0.6, 0)], [V3(0, 0.4, 36), V3(0, 1.7, 0)]), soft(cl(a / 2.4))]), t, 0.5); bg({ path: 1 }); R.render(q.w, cam); words(0.9); say("e6", ["Now <b>there’s a button.</b>"], t, cut + 0.75, 1e9, { tsize: 82 }); dipTo(1 - soft(span(a, 0, 0.3))); return;
  }
  const sw = v.switch[0] + 1.25, ty = v.mine[0] - 0.05, n = t < sw ? "use-off.png" : t < v.word[0] ? "use-w0.png" : `use-w${Math.round(cl((t - ty) / 1.15) * 10)}.png`, inn = up(t, 0.1, 1.2), pub = glide(t, v.publish[0] - 0.75, 0.9);
  k.p.tex(TEX[n]).is(cl(inn * 1.4) * (1 - pub), 0.3 + 0.5 * Math.exp(-Math.max(0, t - sw) * 2.4) * (t > sw)); k.p.position.set(0, (1 - inn) * -1.2 + pub * 1.4, -pub * 1.5); k.p.rotation.set(-0.06, lerp(-0.34, -0.1, soft(span(t, 0, 5))), 0);
  const hit = v.publish[0] + 0.3, live = t > hit + 0.08; k.h.is(live ? 0 : pub, 0.35); k.l.is(live ? 1 : 0, 0.5 + 0.5 * Math.exp(-Math.max(0, t - hit) * 3)); for (const o of [k.h, k.l]) { o.position.set(0, 0.1 - (1 - pub) * 1.6, 0.2); o.rotation.set(-0.05, -0.08, 0); } k.l.position.x = fit(0, 3.0);
  { const at0 = t < v.word[0] - 0.8 ? [sw - 0.05, (k.p.updateMatrixWorld(), k.p.localToWorld(V3((182 / 2688 - 0.5) * 6.4, (0.5 - 273 / 1530) * 6.4 * 1530 / 2688, 0.03)))] : [hit, V3(2.56, 0.12, 0.42)], u = span(t, at0[0] - 0.4, 0.85); show(k.r, u > 0 && u < 1 && !(TALL && live)); k.r.position.copy(at0[1]); k.r.scale.setScalar((t < v.word[0] ? 0.3 : 0.42) * (u < 0.45 ? lerp(1.5, 0.92, soft(u / 0.45)) : lerp(0.92, 1.4, soft((u - 0.45) / 0.55)))); k.r.material.opacity = u < 0.45 ? soft(u / 0.45) : 1 - soft((u - 0.45) / 0.55); }
  const a = fit([V3(-0.4, 0.5, 8.4), V3(-0.75, -0.05, 0)], [V3(-1.0, 0.0, 15.6), V3(-1.35, 0.85, 0)]), sws = fit([V3(-1.7, 1.2, 5.2), V3(-1.55, 0.86, 0)], [V3(-1.6, 0.6, 12.2), V3(-1.7, 1.1, 0)]), w1 = fit([V3(-1.0, -0.6, 6.6), V3(-1.05, -0.95, 0)], [V3(-1.6, -0.8, 12.2), V3(-1.7, 0.1, 0)]), pb = fit([V3(0.5, 0.0, 9.0), V3(0.3, -0.5, 0)], [V3(1.6, 0.0, 14.5), V3(1.55, 0.6, 0)]);
  eye(go([a, 1], [sws, glide(t, v.switch[0] - 0.3, 1.6)], [w1, glide(t, v.word[0] - 0.5, 1.4)], [pb, pub]), t, 0.6); k.dust(t); bg({ path: 1 }); R.render(k.w, cam); words(); if (!TALL) under(glide(t, sw - 0.2, 0.5) * (1 - glide(t, v.word[0] - 0.15, 0.4))); dipTo(soft(span(t, cut - 0.22, 0.2)));
  say("e1", ["Now, <b>the best part.</b>"], t, v.best[0], v.switch[0] - 0.4); say("e2", ["She switches on:", "<b>use it from chat.</b>"], t, v.switch[0], v.word[0] - 0.4); say("e3", ["And she <b>gives it a word.</b>"], t, v.word[0], v.mine[0] - 0.35, { tsize: 80 }); say("e4", ["<b>/my-expense</b>"], t, v.mine[0], v.publish[0] - 0.4, { size: 104, tsize: 120 }); say("e5", ["<b>Publish.</b>"], t, v.publish[0] - 0.05, cut - 0.35, { size: 120, tsize: 132 });
};
function ring() { const c = Object.assign(document.createElement("canvas"), { width: 128, height: 128 }), g = c.getContext("2d"); g.fillStyle = "rgba(200,241,105,.34)"; g.beginPath(); g.arc(64, 64, 58, 0, 7); g.fill(); g.lineWidth = 5; g.strokeStyle = "rgba(200,241,105,.95)"; g.stroke(); const m = new THREE.Mesh(new THREE.PlaneGeometry(1, 1), new THREE.MeshBasicMaterial({ map: canvasTex(c), transparent: true, toneMapped: false, depthWrite: false, depthTest: false })); m.renderOrder = 9; return m; }
function press(ph, x, y, t, a) { ph.ring ??= ph.add((ph.r0 = ring())) && ph.r0; const u = span(t, a - 0.32, 0.8), on = t > a - 0.32 && u < 1; show(ph.ring, on); if (on) { ph.ring.position.set((x / 390 - 0.5) * 0.944, (0.5 - y / 844) * 2.043, 0.046); ph.ring.scale.setScalar(0.17 * (u < 0.4 ? lerp(1.5, 0.92, soft(u / 0.4)) : lerp(0.92, 1.35, soft((u - 0.4) / 0.6)))); ph.ring.material.opacity = u < 0.4 ? soft(u / 0.4) : 1 - soft((u - 0.4) / 0.6); } }
/** The app's film at its own speed between marks: [[when here, which second of it]…]. */
const warp = (t, m) => { if (t <= m[0][0]) return m[0][1]; for (let i = 1; i < m.length; i++) if (t < m[i][0]) return lerp(m[i - 1][1], m[i][1], (t - m[i - 1][0]) / (m[i][0] - m[i - 1][0])); return m[m.length - 1][1]; };

// ---------------------------------------------------------------- 6 to 8. the phones, and the canvas behind them
function phones() { return (K.phones ??= (() => { const w = stage({ key: 1.3 }), B = board(), P = new Phone(), gl = glow("150,235,195"); w.add(B.g, P, gl); const note = new Card(3.3, 0.92, (g, a, b) => { D.round(g, 0, 0, a, b, 44, "#f7faf9"); D.round(g, 34, b / 2 - 62, 124, 124, 32, "#0d3b2e"); D.text(g, "t.", 96, b / 2 + 26, 84, "#c8f169", { a: "center", f: "geo", w: 600 }); D.text(g, "To the accountant", 196, b * 0.4, 38, "#5b6a62", { w: 500 }); D.text(g, "₦4,500 for Diesel is saved", 196, b * 0.64, 50, "#101613", { w: 600 }); D.text(g, "in Expenses.", 196, b * 0.84, 50, "#101613", { w: 600 }); }, { r: 0.1, thick: 0.06, edge: 0xb9c8c0 }); w.add(note); return { w, B, P, gl, note, dust: dust(w, 34, [24, 13], [-4, 4]) }; })()); }
/** Where the phone stands: forward, or gone to the side while the canvas works (away 1). */
function stand(k, t, inn, away, ry = -0.2) { const l = lerp(0.4, 1, away); for (const id in k.B.card) k.B.card[id].lum = LIT * l; k.B.shell.lum = l; const z = fit(5.2, 5.0), y = fit(0.1, -0.42); k.P.put(fit(lerp(2.35, 5.4, away), lerp(0, 0, away)) + (1 - inn) * fit(2.2, 0), y - (1 - inn) * fit(0.3, 3.2) - away * fit(0.4, 5.2) + Math.sin(t * 0.7) * 0.02, z + away * 1.0, fit(ry, ry * 0.3), fit(1.95, 2.0)); show(k.P, inn > 0.001 && away < 0.999); k.gl.position.copy(k.P.position).add(V3(0, 0, -0.6)); k.gl.scale.setScalar(9); k.gl.material.opacity = 0.28 * inn * (1 - away); if (k.P.ring) show(k.P.ring, false); }
const FRONT = fit([V3(0, 0, 16.2), V3(0, 0, 0)], [V3(0, 0.55, 19.4), V3(0, 0.55, 0)]);
const NEAR = (low) => fit([V3(1.05, low ? -0.5 : 0.62, 12.6), V3(1.05, low ? -0.5 : 0.62, 0)], [V3(0, low ? 0.5 : 0.74, low ? 18.4 : 15.4), V3(0, low ? 0.5 : 0.74, 0)]);
const over = (id, d) => { const h = K.phones.B.card[id].home; return fit([V3(h.x - 3.0, h.y - 2.2, (d ?? 11.4) - 0.6), V3(h.x + 0.2, h.y - 0.8, 0)], [V3(h.x, h.y - 0.2, (d ?? 11.4) + 3.0), V3(h.x, h.y + 0.5, 0)]); };
scene.small = async (s, t) => {
  const v = s.v, k = phones(), c = CUES.small, B = k.B; k.note.fade(0);
  const f = warp(t, [[0, 0], [v.tool[0] + 0.2, c.tap - 0.1], [v.tool[0] + 1.35, c.tile - 0.03], [v.slash1[0] - 0.01, c.tile + 0.2], /* the keyboard only changes its keys: its way down and up is stepped over */ [v.slash1[0], c.tile + 0.92], [v.slash1[1] - 0.1, c.words], [v.small1[0] + 0.1, c.words + 0.05], [v.small1[1] - 0.15, c.send], [v.small1[1] + 0.1, c.send + 0.2], [v.taps[0] - 0.2, c.sheet + 0.2], [v.taps[0] + 0.05, c.next], [v.taps[0] + 0.75, c.yes + 0.1], [v.taps[0] + 1.45, c.go], [v.straight[0] + 0.6, c.go + 0.15], [v.saved[0] - 0.4, c.ran], [v.saved[0] + 0.7, c.ran + 1.4]]); await k.P.show("small", f * 30);
  const go1 = v.straight[0] - 0.35, away = glide(t, go1 - 0.3, 1.2) * (1 - glide(t, v.saved[0] - 0.75, 1.1)), inn = up(t, 0.05, 1.2); stand(k, t, inn, away); rest(B);
  const n = v.straight[0]; run(B, t, [["_trigger", n - 0.15, n + 0.25], ["check", n + 0.75, n + 1.25], ["save", n + 2.5, n + 2.8], ["tell", n + 3.2, n + 3.5]], "no");
  const e = up(t, v.knows[0] - 0.25, 0.9); k.note.fade(cl(e * 1.5)); press(k.P, 322, 790, t, v.taps[0] + 1.45); k.note.put(fit(-2.0, 0), fit(-0.55, -1.3) + (1 - e) * -0.6, fit(4.6, 6.6), fit(0.18, 0), fit(1.25, 0.9), 0, 0);
  eye(go([FRONT, 1], [NEAR(1), glide(t, v.small1[1] - 0.1, 1.4)], [over("check", 13.4), away], [over("save", 13.4), away * glide(t, n + 1.35, 1.5)], [NEAR(0), glide(t, v.saved[0] - 0.75, 1.1) * (1 - glide(t, v.knows[0] - 0.55, 1.1))], [FRONT, glide(t, v.knows[0] - 0.55, 1.1)]), t); lightAt(B, [0, CAMAT], 0.34 * away); k.dust(t); bg({ path: 1 }); R.render(k.w, cam); if (!TALL) shade("left", (1 - away) * (1 - 0.85 * e)); words(fit(away, 1));
  const o = { y: 330, size: 92 }; say("f1", ["On Dayo’s phone,", "<b>a new tool.</b>"], t, v.tool[0], v.slash1[0] - 0.4, o); say("f2", ["<b>/my-expense</b>"], t, v.slash1[0], v.taps[0] - 0.4, { ...o, size: 104, tsize: 112 }); head("f3", fit(124, 88), fit(486, 404), fit(70, 64), ["Diesel.", "₦4,500."], t, [v.small1[0], v.small1[0] + 0.75], v.taps[0] - 0.4); say("f4", ["He checks it,", "and <b>taps yes.</b>"], t, v.taps[0], v.straight[0] - 0.55, o); say("f5", ["Not over ₦50,000…", "<b>straight through.</b>"], t, [n, n + 1.7], v.saved[0] - 0.5); say("f6", ["<b>Saved.</b>"], t, v.saved[0], v.knows[0] - 0.3, { ...o, size: 124, tsize: 132 }); say("f7", ["And the accountant", "<b>knows.</b>"], t, v.knows[0], 1e9, { y: 210, size: 88 });
};
scene.big = async (s, t) => {
  const v = s.v, k = phones(), c = CUES.big, B = k.B; k.note.fade(0);
  const f = warp(t, [[0, 0], [v.week[1], c.tap - 0.1], [v.slash2[0] - 0.1, c.slash], [v.slash2[0] + 0.33, c.tile + 0.2], [v.slash2[0] + 0.34, c.tile + 0.92], [v.slash2[1], c.words], [v.big[0], c.words + 0.05], [v.big[1] - 0.2, c.send], [v.big[1] + 0.15, c.send + 0.35], [v.same[0] - 0.35, c.next], [v.same[0] + 0.05, c.yes], [v.same[0] + 0.5, c.go], [v.road[0] + 0.6, c.go + 0.15], [v.waits[0] - 0.4, c.ran], [v.waits[0] + 1.2, c.ran + 1.5]]); await k.P.show("big", f * 30);
  const away = glide(t, v.road[0] - 0.55, 1.1) * (1 - glide(t, v.waits[0] - 0.7, 1.1)), inn = 1, off1 = glide(t, s.dur - 0.75, 0.75); /* his phone goes; hers comes */ stand(k, t, inn, Math.max(away, off1)); rest(B); const n = v.road[0], stop = v.stops[0] + 0.1;
  run(B, t, [["_trigger", n - 0.75, n - 0.45], ["check", n - 0.1, n + 0.35], ["ask", stop, 1e6]], "yes", { wait: "ask", pulse: (id, u) => (id === "ask" ? 0.62 + 0.38 * Math.cos((u - stop) * 4.4) : 1) });
  // the power goes: a stutter, then the screen's light alone
  const p = v.week[0] + 1.1, off = t > p && t < v.slash2[0] + 0.2 ? (Math.sin((t - p) * 41) > 0.2 - (t - p) * 1.6 ? 1 : 0.25) * (1 - soft(span(t, v.slash2[0] - 0.4, 0.6))) : 0; const l = 1 - off * 0.85; for (const id in B.card) B.card[id].face.material.color.multiplyScalar(l); B.shell.face.material.color.multiplyScalar(l); B.pool.material.opacity *= l; for (const a in B.arrow) B.arrow[a].line.lit(0, 1, 0.42 * l, 0);
  press(k.P, 322, 790, t, v.same[0] + 0.5); const amber = away > 0.5 && t > stop; B.card.ask.halo.material.color.set(amber || t > stop ? 0xf2b05c : 0xc8f169);
  eye(go([FRONT, 1], [NEAR(1), glide(t, v.big[1] - 0.2, 1.3)], [over("check", 12.4), away], [over("ask", 10.6), away * glide(t, v.stops[0] - 0.75, 1.1)], [NEAR(0), glide(t, v.waits[0] - 0.7, 1.1)]), t); lightAt(B, [0, CAMAT], 0.34 * away); k.dust(t); bg({ path: 1 }); R.render(k.w, cam); if (!TALL) shade("left", 1 - away); words(fit(away, 1)); B.card.ask.halo.material.color.set(0xc8f169);
  const o = { y: 330, size: 92 }; say("g1", ["Next week, the generator", "<b>breaks down.</b>"], t, v.week[0], v.slash2[0] - 0.4, { ...o, size: 74, tsize: 78 }); say("g2", ["<b>/my-expense</b>"], t, v.slash2[0], v.same[0] - 0.4, { ...o, size: 104, tsize: 112 }); head("g3", fit(124, 88), fit(486, 404), fit(70, 64), ["Generator repair.", "₦85,000."], t, [v.big[0], v.big[0] + 1.0], v.same[0] - 0.4); say("g4", ["Same word."], t, v.same[0], v.road[0] - 0.3, o); say("g5", ["<b>Different road.</b>"], t, v.road[0], v.stops[0] - 0.35); say("g6", ["This time,", "<b>it stops.</b>"], t, v.stops[0], v.waits[0] - 0.45); say("g7", ["And <b>it waits.</b>"], t, v.waits[0], s.dur - 0.6, { ...o, size: 104 });
};
scene.kemi = async (s, t) => {
  const v = s.v, k = phones(), c = CUES.kemi, d = CUES.big, B = k.B; k.note.fade(0); const back = v.carries[1] - 0.15, tap = v.approves[0] + 0.35;
  if (t < back - 0.5) await k.P.show("kemi", 30 * warp(t, [[0, 0.1], [v.sees[0] + 0.5, c.approve - 0.25], [v.sees[0] + 1.6, c.sheet + 0.3], [tap - 0.1, c.go - 0.02], [tap + 1.3, c.done + 0.1]])); else await k.P.show("big", d.end * 30);
  const away = glide(t, v.carries[0] - 0.55, 1.1) * (1 - glide(t, back - 0.35, 1.1)), inn = up(t, 0.05, 1.1); stand(k, t, inn, away); rest(B); const n = v.carries[0];
  run(B, t, [["_trigger", -9, -8], ["check", -7, -6], ["ask", -5, n - 0.05], ["save", n + 0.75, n + 1.2], ["tell", n + 1.85, n + 2.3]], "yes", { pulse: (id, u) => (id === "ask" && u < n - 0.1 ? 0.62 + 0.38 * Math.cos(u * 4.4) : 1) }); B.card.ask.halo.material.color.set(t < n - 0.1 ? 0xf2b05c : 0xc8f169);
  press(k.P, 195, 712, t, tap); eye(go([NEAR(0), 1], [NEAR(1), glide(t, v.sees[0] + 0.45, 1.2)], [over("ask", 11.4), away], [over("save", 12.6), away * glide(t, n + 0.25, 1.4)], [NEAR(0), glide(t, back - 0.35, 1.1)]), t); lightAt(B, [0, CAMAT], 0.34 * away); k.dust(t); bg({ path: 1 }); R.render(k.w, cam); if (!TALL) shade("left", 1 - away); words(fit(away, 1)); B.card.ask.halo.material.color.set(0xc8f169);
  const o = { y: 330, size: 92 }; say("h1", ["Kemi sees", "what it’s for,", "<b>and how much.</b>"], t, [v.sees[0], v.sees[0] + 0.7, v.sees[0] + 1.35], v.approves[0] - 0.4, { ...o, tsize: 84, ty: 230 }); say("h2", ["<b>She approves.</b>"], t, v.approves[0], v.carries[0] - 0.4, { ...o, size: 96 }); say("h3", ["And it carries on,", "from exactly <b>where it stopped.</b>"], t, v.carries[0], back - 0.3, { size: 78, tsize: 66 }); say("h4", ["Asked. Approved.", "<b>Written down.</b>"], t, back + 0.5, 1e9, o);
};

// ---------------------------------------------------------------- 9. many
function little(name) { // another real workflow, on a pane of its own
  const G = MANY[name], g = new THREE.Group(), x1 = Math.max(...G.nodes.map((n) => n.x + n.w)), y0 = Math.min(...G.nodes.map((n) => n.y)), y1 = Math.max(...G.nodes.map((n) => n.y + n.h)), cx = x1 / 2, cy = (y0 + y1) / 2, w = x1 * U + 1.1, h = Math.max(2.5, (y1 - y0) * U + 1.1), P = (x, y, z) => V3((x - cx) * U, -(y - cy) * U, z);
  const dots = Object.assign(document.createElement("canvas"), { width: Math.round(w * 120), height: Math.round(h * 120) }), c = dots.getContext("2d"); c.fillStyle = "#0e100e"; c.fillRect(0, 0, dots.width, dots.height); c.fillStyle = "#23281f"; for (let y = 14; y < dots.height; y += 26) for (let x = 14; x < dots.width; x += 26) c.fillRect(x, y, 2.4, 2.4);
  const pane = new Tile(canvasTex(dots), w, h, 0.16, { d: 0.14, edge: 0x4c5a50, spread: 0.4 }); g.add(pane); const cards = [], arrows = [];
  for (const n of G.nodes) { const c2 = new Tile(TEX[`${name}-${file(n.id)}.png`], n.w * U, n.h * U, Math.min(0.135, n.h * U * 0.3), { d: 0.09, edge: n.id === "__trigger" ? 0x1f7a58 : 0x3e4a42 }); if (n.id.startsWith("empty")) c2.remove(c2.slab, c2.shade); c2.position.copy(P(n.x + n.w / 2, n.y + n.h / 2, n.id.startsWith("empty") ? 0.02 : 0.13)); c2.id0 = n.id; g.add(c2); cards.push(c2); }
  for (const e of G.edges) { const a = new Arrow(points(e.d).map((p) => p.add(V3((684 - cx) * U, (2.75 + cy) * U, 0)))); g.add(a); arrows.push(a); }
  /** a: there; r: how far its light has run (0–1), from what starts it. */
  g.is = (a, r = 0, l = 1) => { show(g, a > 0.003); pane.is(a, 0.2 + 0.3 * (r > 0 && r < 1), l); const X0 = -x1 * U / 2, f = X0 + r * (x1 * U + 1.5); cards.forEach((q) => { const on = r > 0 ? soft(cl((f - q.position.x + q.w / 2) / 0.6)) * lerp(1, 0.3, cl((f - q.position.x - q.w) / 3)) : 0; q.is(a, on, l); }); arrows.forEach((q) => { q.drawn(a > 0.4 ? 1 : 0, 0.42 * a); if (r > 0) { const b = q.line.curve.getPointAt(0).x, e = q.line.curve.getPointAt(1).x; q.lights(0, cl((f - b) / Math.max(0.05, e - b))); } }); return g; }; g.w = w; g.h = h; return g;
}
function wall() { return (K.many ??= (() => { const w = stage({ key: 1.3 }), L = {}, KEY = {}; for (const n of Object.keys(MANY)) { L[n] = little(n); w.add(L[n]); } for (const n of ["my-expense", "restock", "damage", "visit"]) { KEY[n] = key("/" + n, { w: 3.5, h: 1.05 }); w.add(KEY[n]); } const B = board(); w.add(B.g); return { w, L, KEY, B, dust: dust(w, 60, [60, 34], [-10, 6]) }; })()); }
// where each stands: a wall of them, the first in the middle
const SPOT = fit({ mine: [0, 0], restock: [-16.0, 8.4], damage: [0, 8.9], visit: [13.8, 8.4], pay: [-16.6, -8.2], order: [-1.6, -8.8], form: [12.4, -8.2], monday: [15.4, 0] }, { mine: [0, 0], restock: [0, 10.0], damage: [0, 15.6], visit: [0, 21.2], pay: [0, -9.6], order: [0, -14.8], form: [0, -20.0], monday: [0, -25.0] });
const TELL = { restock: "/restock", damage: "/damage", visit: "/visit" };
scene.many = async (s, t) => {
  const v = s.v, k = wall(), B = k.B; rest(B, { halo: 0.35 }); B.g.position.set(...SPOT.mine, 0); const when = { restock: v.w1[0], damage: v.w2[0], visit: v.w3[0], pay: v.pay[0], order: v.order[0], form: v.form[0], monday: v.monday[0] };
  for (const n in k.L) { const g = k.L[n], a = v.many[0] + 0.1 + Object.keys(when).indexOf(n) * 0.1, u = up(t, a, 1.2), [x, y] = SPOT[n]; g.position.set(x, y, (1 - u) * -9); g.rotation.set(0, 0, 0); const r = cl((t - when[n] - (TELL[n] ? 0.0 : 0.35)) / (TELL[n] ? 1.9 : 1.9)); g.is(cl(u * 1.5), t > when[n] ? r : 0); }
  const kk = (n, a) => { const q = k.KEY[n], [x, y] = SPOT[n === "my-expense" ? "mine" : n], u = cl((t - a) / 0.5), hit = Math.exp(-Math.max(0, t - a - 0.5) * 2.6) * (t > a + 0.5), h = n === "my-expense" ? 0 : k.L[n].h; q.fade(cl(u * 3)); q.position.set(TALL && n !== "my-expense" ? x - k.L[n].w / 2 + 2.6 : x, y + (n === "my-expense" ? fit(-1.9, -1.75) : -h / 2 - 0.15), 0.8 + (1 - u * u) * 5); q.rotation.set(-0.2, 0, 0); q.scale.setScalar(n === "my-expense" ? fit(1.25, 0.95) : fit(1.15, 1)); q.glow(0.4 + 0.6 * hit); };
  kk("my-expense", v.one[0] - 0.35); for (const n in TELL) kk(n, when[n] - 0.35);
  const to = (n, d, dy = 0) => { const [x, y] = SPOT[n]; return fit([V3(x - 0.8, y - 0.4, d), V3(x, y - 1.6 - dy, 0)], [V3(x + 1.0, y - 0.6, d * 1.62), V3(x, y + 1.3, 0)]); }; const side = (n) => { const g = k.L[n], y = SPOT[n][1], x = SPOT[n][0] + fit(0.8, Math.min(3.0, g.w - 5)) * soft(span(t, when[n] + (TELL[n] ? 0.35 : 0.7), 2.2)); return fit([V3(x - 1.2, y - 0.5, 19), V3(x, y - 1.5, 0)], [V3(x - g.w / 2 + 1.4, y - 0.3, 19.5), V3(x - g.w / 2 + 2.45, y + 1.1, 0)]); };
  const one = fit([V3(0, -0.6, 16.5), V3(0, -1.6, 0)], [V3(-2, -0.5, 25), V3(-1.0, 1.0, 0)]), all = fit([V3(0, 0, 60), V3(0, -3.0, 0)], [V3(0, -2, 92), V3(0, 5.0, 0)]);
  const c = [[one, 1], [all, glide(t, v.many[0] - 0.4, 1.8)]]; for (const n of ["restock", "damage", "visit"]) c.push([fit(to(n, 21.5), side(n)), glide(t, when[n] - 0.75, 0.75)]); c.push([all, glide(t, v.some[0] - 0.4, 1.9)]); for (const n of ["pay", "order", "form", "monday"]) c.push([side(n), glide(t, when[n] - 0.8, 1.5)]);
  eye(go(...c), t); k.dust(t); bg({ path: 1 }); R.render(k.w, cam); words();
  say("i1", ["That was", "<b>one word.</b>"], t, v.one[0], v.many[0] - 0.35, { size: 96, tsize: 112 }); say("i2", ["Your business", "<b>has many.</b>"], t, v.many[0], v.w1[0] - 0.4, { size: 96, tsize: 108 }); say("i3", ["<b>/restock</b>"], t, v.w1[0] - 0.05, v.w2[0] - 0.35, { size: 110, tsize: 132 }); say("i4", ["<b>/damage</b>"], t, v.w2[0] - 0.05, v.w3[0] - 0.35, { size: 110, tsize: 132 }); say("i5", ["<b>/visit</b>"], t, v.w3[0] - 0.05, v.some[0] - 0.45, { size: 110, tsize: 132 });
  say("i6", ["And some don’t need", "<b>a word at all.</b>"], t, v.some[0], v.pay[0] - 0.4, { tsize: 92 }); say("i7", ["They start when", "<b>a payment comes in.</b>"], t, v.pay[0], v.order[0] - 0.4, { tsize: 88 }); say("i8", ["When <b>an order</b>", "<b>arrives.</b>"], t, v.order[0], v.form[0] - 0.4); say("i9", ["When someone", "<b>fills in a form.</b>"], t, v.form[0], v.monday[0] - 0.4); say("i10", ["Or every Monday,", "<b>at nine.</b>"], t, v.monday[0], 1e9);
};

// ---------------------------------------------------------------- 10. the end
const CUT = () => SC.end.v.start[0] - 1.05;
scene.end = async (s, t) => {
  const v = s.v, cut = CUT();
  if (t < cut) {
    const k = wall(), B = k.B, q = (K.hands ??= [0, 1, 2].map(() => { const p = new Phone(); k.w.add(p); return p; })); rest(B, { halo: 0.35 }); for (const n in k.L) { const [x, y] = SPOT[n]; k.L[n].position.set(x, y, 0); k.L[n].is(1, ((t * 0.32 + Math.abs(x + y) * 0.07) % 1.25)); }
    for (const n in k.KEY) k.KEY[n].fade(0); const g = k.KEY["my-expense"], a = v.give[0] - 0.4, u = cl((t - a) / 0.55), hit = Math.exp(-Math.max(0, t - a - 0.55) * 2.6) * (t > a + 0.55), leave = glide(t, v.hands[0] - 0.35, 1.0); g.fade(cl(u * 3) * (1 - soft(cl(leave * 1.6)))); g.position.set(0, fit(-1.9, -1.75) - leave * 0.6, 0.8 + (1 - u * u) * 5 + leave * 3); g.rotation.set(-0.2, 0, 0); g.scale.setScalar(fit(1.25, 0.95)); g.glow(0.4 + 0.6 * hit);
    const n = v.once[0]; run(B, t, [["_trigger", n - 0.3, n], ["check", n + 0.3, n + 0.5], ["ask", n + 0.8, n + 1.0], ["save", n + 1.3, n + 1.5], ["tell", n + 1.8, n + 2.1]], "yes");
    for (let i = 0; i < 3; i++) { const o = [1, 0, 2][i], w = up(t, v.hands[0] - 0.1 + o * 0.2, 1.1), sd = i - 1; await q[i].show("small", (CUES.small.tile + 0.05) * 30); show(q[i], w > 0.001); q[i].put(sd * fit(3.1, 1.28), fit(-0.2, -0.55) - (1 - w) * 5 - Math.abs(sd) * fit(0.12, 0.32) + Math.sin(t * 0.8 + i) * 0.03, fit(6.4, 6.4) - Math.abs(sd) * fit(0.8, 1.2), -sd * fit(0.24, 0.12), fit(1.72, 1.5)); }
    const all = fit([V3(0, 0, 58), V3(0, -3.0, 0)], [V3(0, -2, 88), V3(0, 5.0, 0)]), one = fit([V3(0, -0.4, 21), V3(0, -1.3, 0)], [V3(-1.0, -0.3, 29), V3(-0.3, 1.5, 0)]), near = fit([V3(0, -0.4, 17.5), V3(0, -0.62, 0)], [V3(0, 0.55, 21), V3(0, 0.55, 0)]);
    eye(go([all, 1], [one, glide(t, v.know[0] + 1.0, 2.2)], [near, glide(t, v.hands[0] - 0.4, 1.4)]), t); k.dust(t); bg({ path: 1 }); R.render(k.w, cam); words();
    say("j1", ["You know how", "<b>your business works.</b>"], t, v.know[0], v.once[0] - 0.4, { tsize: 92 }); say("j2", ["Build it once."], t, v.once[0], v.give[0] - 0.3, { size: 100, tsize: 112 }); say("j3", ["<b>Give it a word.</b>"], t, v.give[0], v.hands[0] - 0.35, { size: 100, tsize: 112 }); say("j4", fit(["Put it in <b>your whole team’s hands.</b>"], ["Put it in your", "<b>whole team’s hands.</b>"]), t, v.hands[0], 1e9, { size: 72, tsize: 88 }); return;
  }
  const k = (K.end ??= (() => { const w = stage(), m = mark(), g = glow("165,236,196"); w.add(g, m); return { w, m, g }; })()); look(0, 0, fit(6.2, 7.2), 0, 0, 0); const on = up(t, v.start[0] - 0.95, 1.7), y = fit(0.46, 0.6);
  show(k.m, on > 0.001); k.m.position.set(0, y + Math.sin(t * 0.9) * 0.018, 0); k.m.scale.setScalar(0.52 * lerp(0.4, 1, on)); k.m.rotation.set(0.1 + Math.sin(t * 0.6) * 0.04, lerp(-2.4, -0.22, on) + Math.sin(t * 0.45) * 0.12, 0); k.g.position.set(0, 0.3, -1.6); k.g.scale.setScalar(6.5); k.g.material.opacity = 0.12 + on * 0.18; bg({ pine: 1 }); R.render(k.w, cam);
  head("j9", W / 2, fit(640, 1010), fit(118, 100), ["Start with Taskiem"], t, v.start[0] - 0.05, 1e9, { center: true }); const u = up(t, v.start[0] + 0.7, 0.9); el("url", "cta", "taskiem.ng", W / 2, fit(828, 1190) + (1 - u) * 24, u, "translateX(-50%)");
};

let dark = 0; const dipTo = (a) => (dark = Math.max(dark, a));
const DIP = { calls: [0.9, 0.35], missing: [0.35, 0], canvas: [0, 0], test: [0, 0.35], word: [0.35, 0.3], small: [0.35, 0.3], big: [0.35, 0], kemi: [0.0, 0.35], many: [0.35, 0], end: [0, 0.9] };
const CUTS = { calls: (v) => [v.driving[0] - 0.45, v.yes[0] - 0.45], end: () => [CUT()] };
window.seek = async (id, t) => {
  used = new Set(); dark = 0; const s = SC[id], fine = window.SS || 1.5; if (R.getPixelRatio() !== fine) { R.setPixelRatio(fine); R.setSize(W, H, false); } await scene[id](s, t);
  const [a, b] = DIP[id], cut = Math.max(0, ...(CUTS[id]?.(s.v) ?? []).map((c) => 1 - soft(cl(Math.abs(t - c) / 0.28)))); dip.style.opacity = Math.max(dark, a ? 1 - soft(span(t, 0, a)) : 0, b ? soft(span(t, s.dur - b, b - 1 / 30)) : 0, cut);
  for (const k in pool) if (!used.has(k)) pool[k].style.display = "none";
  small.clearRect(0, 0, W, H); small.drawImage(R.domElement, 0, 0, W, H);
};
/** The film's cover. */
window.cover = async () => {
  const k = phones(), B = k.B; used = new Set(); for (const n in pool) pool[n].style.display = "none"; dip.style.opacity = 0; rest(B, { halo: 0.5 }); k.note.fade(0); run(B, 5, [["_trigger", 0, 1], ["check", 1.5, 2], ["ask", 2.5, 3], ["save", 3.5, 4], ["tell", 4.5, 6]], "yes"); show(B.bead, false);
  const q = (k.cover ??= key("/my-expense", { w: 4.4, h: 1.25 })); k.w.add(q); show(q, true); q.position.copy(fit(V3(-2.35, -0.98, 3.4), V3(0, 1.12, 4.2))); q.rotation.set(-0.22, fit(0.24, 0.0), fit(0.03, -0.05)); q.scale.setScalar(fit(1.12, 0.78)); q.glow(1); await k.P.show("big", CUES.big.end * 30); stand(k, 0, 1, 0, -0.24); B.g.position.y = fit(-0.4, 0); k.P.position.copy(fit(V3(3.3, 0.0, 5.0), V3(0, -1.95, 5.0))); k.gl.position.copy(k.P.position).setZ(4); look(...fit([0, 0, 16.2, 0, 0, 0], [0, 0.55, 19.4, 0, 0.55, 0])); k.dust(3); bg({ path: 1 }); R.render(k.w, cam); show(q, false); small.clearRect(0, 0, W, H); small.drawImage(R.domElement, 0, 0, W, H);
  shade(fit("left", "top"), fit(0.2, 1)); head("cv", fit(116, 88), fit(196, 300), fit(126, 128), ["Build it once.", "<b>Give it a word.</b>"], 9, 0); const e = el("brand", "", window.WORDMARK, fit(120, 92), fit(930, 180), 1); e.firstElementChild.style.cssText = "height:64px;width:auto;display:block";
};
Object.assign(document.getElementById("gl"), { width: W, height: H });
const small = document.getElementById("gl").getContext("2d"); small.imageSmoothingQuality = "medium"; // the 3D is drawn twice as large, and made small here
window.ready = (async () => { cam.near = 0.8; cam.updateProjectionMatrix(); /* far shots: what lies flat on a ground must not flicker with it */ start(document.createElement("canvas")); R.sortObjects = true; await Promise.all(["500 40px Geologica", "600 40px Geologica", "400 40px Inter", "500 40px Inter", "600 40px Inter", "700 40px Inter", "600 40px Caveat"].map((f) => document.fonts.load(f, "Aa₦0—’"))); await load(); })();

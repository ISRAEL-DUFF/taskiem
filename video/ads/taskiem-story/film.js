// The pictures of the film: window.seek(scene, t) and window.cover(name), timed from the narration (timeline.json, which render.mjs gives it).
import { THREE, TALL, fit, W, H, LIME, D2R, R, cam, HALF, start, stage, look, at, cl, lerp, soft, io, out, span, up, glide, pad, Phone, Card, D, Line, bead, glow, floor, mark, picture, pic, face, canvasTex, RoundedBoxGeometry } from "./kit.js";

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

/** A soft ring on a phone's screen where it is pressed. x, y: the app's points. */
function ring() { const c = Object.assign(document.createElement("canvas"), { width: 128, height: 128 }), g = c.getContext("2d"); g.fillStyle = "rgba(200,241,105,.34)"; g.beginPath(); g.arc(64, 64, 58, 0, 7); g.fill(); g.lineWidth = 5; g.strokeStyle = "rgba(120,170,40,.95)"; g.stroke(); return new THREE.Mesh(new THREE.PlaneGeometry(1, 1), new THREE.MeshBasicMaterial({ map: canvasTex(c), transparent: true, toneMapped: false, depthWrite: false })); }
function press(ph, x, y, t, a) { ph.ring ??= ph.add((ph.r0 = ring())) && ph.r0; const u = span(t, a - 0.32, 0.8), on = t > a - 0.32 && u < 1; show(ph.ring, on); if (on) { ph.ring.position.set((x / 390 - 0.5) * 0.944, (0.5 - y / 844) * 2.043, 0.046); ph.ring.scale.setScalar(0.17 * (u < 0.4 ? lerp(1.5, 0.92, soft(u / 0.4)) : lerp(0.92, 1.35, soft((u - 0.4) / 0.6)))); ph.ring.material.opacity = u < 0.4 ? soft(u / 0.4) : 1 - soft((u - 0.4) / 0.6); } }
/** The mirror of a thing in the floor: the same pieces and pictures, upside down. */
const plain = (o) => { const c = o.isMesh ? new THREE.Mesh(o.geometry, o.material) : new THREE.Group(); o.children.forEach((k) => c.add(plain(k))); return c; };
const follow = (o, c) => { c.position.copy(o.position); c.rotation.copy(o.rotation); c.scale.copy(o.scale); c.visible = o.visible; c.children.forEach((k, i) => follow(o.children[i], k)); };
function mirrored(o) { const m = new THREE.Group(), c = plain(o); m.scale.y = -1; m.add(c); m.userData = { of: o, c }; return m; }
const reflect = (m) => follow(m.userData.of, m.userData.c);

// ---------------------------------------------------------------- one sale, by hand and on Taskiem: seven places, side by side
const N = 7, FLOOR_Y = 0, HAND = "#1d3a7a";
const JOBS = [["Read it.", "08:12"], ["Write|it down.", "08:14"], ["Type|the invoice.", "08:19"], ["Wait for|the alert.", "08:31"], ["Send|the receipt.", "08:36"], ["Cross it off|the book.", "08:40"], ["Call the rider.", "08:45"]];
const lines = (g, w, h, from, step, col) => { g.fillStyle = col; for (let y = from; y < h - 10; y += step) g.fillRect(0, y, w, 2); };
const PAPER = [
  [1.4, 0.68, (g, w, h) => { D.round(g, 0, 0, w, h, 54, "#fffdf6"); D.text(g, "Nneka", 48, 74, 36, "#8a5a2b", { w: 600 }); D.text(g, "Good morning! I want the", 48, 134, 40, "#1b1712"); D.text(g, "gold one, size 12. Please", 48, 188, 40, "#1b1712"); D.text(g, "deliver to Surulere.", 48, 242, 40, "#1b1712"); }, { r: 0.12 }],
  [1.14, 1.5, (g, w, h, u) => { D.round(g, 0, 0, w, h, 14, "#fbf5e3"); lines(g, w, h, 116, 66, "#c9d4dc"); g.fillStyle = "#e2aaa0"; g.fillRect(78, 0, 3, h); D.write(g, [["Saturday", 96, 104], ["Nneka", 96, 236], ["Gold Ankara", 96, 302], ["Size 12", 96, 368], ["28,000 + 2,000", 96, 434], ["Surulere", 96, 500], ["Total  30,000", 96, 566]], u, (s, l, now) => { D.text(g, s, l[1], l[2], 60, HAND, { f: "hand", w: 600 }); }); }, { curl: 0.24 }],
  [1.14, 1.5, (g, w, h, u) => { D.round(g, 0, 0, w, h, 8, "#fffefa"); D.write(g, [["INVOICE", 44, 100, 58], ["No: 0231", 44, 160, 32], ["To: Nneka Eze", 44, 206, 32], ["1 dress", 44, 316, 34], ["28,000", 0, 316, 34, 1], ["Delivery", 44, 366, 34], ["2,000", 0, 366, 34, 1], ["TOTAL", 44, 462, 42], ["30,000", 0, 462, 42, 1]], u, (s, l, now) => { D.text(g, s + (now ? "▏" : ""), l[4] ? w - 44 : l[1], l[2], l[3], "#26221b", { f: "mono", w: l[3] > 40 ? 700 : 400, a: l[4] ? "right" : "left" }); }); g.fillStyle = "#d8d0bf"; for (const y of [262, 404]) g.fillRect(44, y, w - 88, 2); }, { curl: 0.2 }],
  [1.34, 0.56, (g, w, h, u) => { const s = soft(cl((u - 0.72) * 5)); g.setLineDash([16, 14]); g.lineWidth = 4; g.strokeStyle = `rgba(217,199,168,${0.6 * (1 - s)})`; g.beginPath(); g.roundRect(6, 6, w - 12, h - 12, 50); g.stroke(); g.setLineDash([]); g.globalAlpha = 1 - s; D.text(g, "Has it entered?", w / 2, h / 2 + 2, 46, "#d9c7a8", { a: "center" }); D.text(g, "·".repeat(1 + (Math.floor(u * 16) % 3)), w / 2, h / 2 + 62, 80, "#d9c7a8", { a: "center" }); g.globalAlpha = s; D.round(g, 0, 0, w, h, 54, "#fffdf6"); D.round(g, 40, 40, 108, 108, 28, "#0f4c81"); D.text(g, "₦", 94, 116, 62, "#fff", { a: "center", w: 600 }); D.text(g, "Bank alert", 178, 84, 40, "#1b1712", { w: 600 }); D.text(g, "Credit: ₦30,000", 178, 138, 42, "#1b1712"); D.text(g, "From NNEKA EZE", 178, 190, 36, "#6d6252"); g.globalAlpha = 1; }, { r: 0.12 }],
  [1.3, 1.06, (g, w, h, u) => { D.round(g, 0, 0, w, h, 8, "#f7e6e2"); D.text(g, "RECEIPT", 40, 80, 46, "#8c2f25", { w: 700 }); D.text(g, "No. 0042", w - 40, 78, 36, "#8c2f25", { a: "right", w: 600 }); g.fillStyle = "#d3a49c"; for (const y of [176, 252, 328]) g.fillRect(40, y, w - 80, 2.5); D.write(g, [["From:  Nneka", 40, 164], ["Thirty thousand naira", 40, 240], ["Gold dress, size 12", 40, 316], ["₦30,000", 40, 404]], u, (s, l) => D.text(g, s, l[1], l[2], 60, HAND, { f: "hand", w: 600 })); }, { curl: 0.16 }],
  [1.3, 1.4, (g, w, h, u) => { D.round(g, 0, 0, w, h, 12, "#f3efdf"); g.fillStyle = "#cfd8c9"; for (let y = 92; y < h; y += 72) g.fillRect(0, y, w, 2); g.fillRect(w - 196, 0, 2, h); D.text(g, "STOCK BOOK", 32, 64, 36, "#4f6b46", { w: 700 }); D.text(g, "Left", w - 98, 64, 34, "#4f6b46", { w: 600, a: "center" }); [["Lace blouse", "18"], ["Adire kaftan", "9"], ["Gold dress, 12", "12"], ["Aso-ebi set", "22"]].forEach((r, i) => { D.text(g, r[0], 32, 152 + i * 72, 60, HAND, { f: "hand", w: 600 }); D.text(g, r[1], i === 2 ? w - 138 : w - 98, 152 + i * 72, 60, HAND, { f: "hand", w: 600, a: "center" }); }); const s = cl(u * 2); if (s > 0) { g.strokeStyle = "#b3261e"; g.lineWidth = 6; g.lineCap = "round"; g.beginPath(); g.moveTo(w - 176, 288); g.lineTo(lerp(w - 176, w - 100, s), lerp(288, 270, s)); g.stroke(); } if (u > 0.55) D.text(g, "11".slice(0, u > 0.75 ? 2 : 1), w - 80, 296, 60, "#b3261e", { f: "hand", w: 600 }); }, { curl: 0.2 }],
  [1.0, 1.34, (g, w, h, u) => { D.round(g, 0, 0, w, h, 60, "#22201b"); D.text(g, "Calling…", w / 2, 104, 36, "#cbbfa8", { a: "center" }); D.text(g, "Emeka, rider", w / 2, 164, 46, "#fff", { a: "center", w: 600 }); for (let i = 0; i < 3; i++) { const k = (u * 3 + i / 3) % 1; g.strokeStyle = `rgba(242,176,92,${0.7 * (1 - k)})`; g.lineWidth = 4; g.beginPath(); g.arc(w / 2, 320, 62 + k * 80, 0, 7); g.stroke(); } g.fillStyle = "#4a4336"; g.beginPath(); g.arc(w / 2, 320, 62, 0, 7); g.fill(); D.text(g, "EM", w / 2, 338, 48, "#fff", { a: "center", w: 600 }); g.fillStyle = "#c4453a"; g.beginPath(); g.arc(w / 2, 484, 42, 0, 7); g.fill(); D.round(g, w / 2 - 22, 478, 44, 13, 6, "#fff"); }, { r: 0.14 }],
];
const papers = () => PAPER.map(([w, h, f, o]) => new Card(w, h, f, { ...o, px: 420 }));
// Upright, the seven stand in a grid seen from above, two, three and two, in the order the light goes through them.
const GRID = [[-0.78, -1], [0.78, -1], [1.5, 0], [0, 0], [-1.5, 0], [-0.78, 1], [0.78, 1]], LEAN = fit(0, -0.62);
const PATH = (i) => V3(i * fit(1.04, 1.25), 0, i * 1.95), ROW = (i) => (TALL ? V3(GRID[i][0], 0, GRID[i][1] * 2.75) : V3((i - 3) * 1.44, 0, 0));
const FAR = () => fit([V3(0, 2.0, 13.2), V3(0, 0.95, 0)], [V3(0, 17.5, 12.9), V3(0, 1.4, -0.6)]); // where all seven are seen from
const spot = (i, u) => PATH(i).lerp(ROW(i), u);
function where(i, back, o = {}) { // the camera at station i (which may lie between two), and drawn back to see them all
  const p = PATH(Math.max(0, i)), e = i < 0 ? i : 0, a = TALL ? V3(p.x + e, 1.95, p.z + 7.7 + (o.near || 0)) : V3(p.x - 1.02 + e, 1.6, p.z + 6.2), l = TALL ? V3(p.x + e, 1.59 + (o.lift || 0), p.z) : V3(p.x - 1.02 + e, 1.0, p.z);
  const [fa, fl] = FAR(); a.lerp(fa, back); l.lerp(fl, back); return [a, l];
}
function walk(t, marks) { // which station the camera is at: it leaves a little before each is named
  let i = marks[0][1]; for (let k = 1; k < marks.length; k++) i += (marks[k][1] - marks[k - 1][1]) * glide(t, marks[k][0], marks[k][2] || 1.25); return i;
}
/** The phone of a scene: at the right; upright, in the middle under the words, or lower. */
const place = (ph, x, inn, t, ry, low = 0) => (TALL ? ph.put(0, -0.5 - low - (1 - inn) * 2.8 + Math.sin(t * 0.7) * 0.012, 0, ry * 0.35, 1.14) : ph.put(x + (1 - inn) * 1.6, -0.02 + Math.sin(t * 0.7) * 0.012, 0, ry, 1.12));
const breathe = (t) => [Math.sin(t * 0.55) * 0.045, Math.sin(t * 0.43 + 1) * 0.03];

const K = {}; // what each scene builds, once
const scene = {};
const HANDS = ["read", "write", "type", "wait", "send", "cross", "call"];

scene.hand = (s, t) => {
  const v = s.v, k = (K.hand ??= (() => {
    const w = stage({ fog: [0x0e0c09, 7, 24] }), p = papers(), m = p.map(mirrored), f = floor(0x0c0a07, 0.8); w.add(...p, ...m, f);
    // forty times: each paper again and again, behind
    const many = p.map((c, i) => { const q = new THREE.InstancedMesh(c.geometry, c.material, 39); q.frustumCulled = false; w.add(q); return q; }), lamp = glow("255,196,120"); w.add(lamp); return { w, p, m, f, many, lamp };
  })());
  const all = glide(t, v.seven[0] - fit(1.0, 1.55), fit(2.4, 2.2)), rows = span(t, v.forty[0] + 0.15, 3.6), high = glide(t, v.forty[0] - 0.4, 4.2);
  const i = walk(t, [[0, -0.55], [0.1, 0, 2.6], ...HANDS.slice(1).map((h, n) => [v[h][0] - 0.75, n + 1])]);
  const [a, l] = where(i, all, { near: -0.9, lift: -0.12 }), [bx, by] = breathe(t);
  a.lerp(fit(V3(0, 5.6, 11.4), V3(0, 13.5, 14.5)), high); l.lerp(fit(V3(0, 0.1, -6.5), V3(0, 1.4, -8)), high); k.w.fog.near = lerp(7, fit(13, 22), all); k.w.fog.far = lerp(20, fit(46, 58), all); look(a.x + bx, a.y + by, a.z, l.x, l.y, l.z);
  k.p.forEach((c, n) => {
    const p = spot(n, all), a0 = n === 0 ? v.sat[0] + 1.7 : v[HANDS[n]][0], u = n === 0 ? span(t, a0, 1.0) : n === 3 ? span(t, a0, v.wait[1] - a0 + 0.9) : span(t, a0, v[HANDS[n]][1] - a0 + 0.25);
    c.set(n === 6 ? Math.max(0, t - a0) * 0.35 % 40 : Math.round(u * 60) / 60);
    const h = c.h / 2 + 0.12, on = lerp(n > i ? cl(1.15 - (n - i) * 1.35) : cl(1.3 - (i - n) * 0.85, 0.07, 1), 1, all);
    c.put(p.x + (n === 0 ? -0.1 : 0) * (1 - all), lerp(Math.max(h, 1.12), h, all) + Math.sin(t * 0.8 + n * 1.3) * 0.02, p.z, fit(-0.16, -0.1 * (1 - all)) + Math.sin(t * 0.5 + n) * 0.05 * (1 - all), lerp(1, 0.86, all), lerp(-0.03, fit(-0.03, LEAN), all), [0.03, -0.025, 0.02, -0.02, 0.035, -0.02, 0.015][n]).lit(on); c.visible = n < i + 0.85 || all > 0;
    if (n === 0) c.fade(up(t, a0 - 0.5, 0.7));
    reflect(k.m[n]);
  });
  const o = new THREE.Object3D();
  k.many.forEach((q, n) => { show(q, rows > 0); if (!q.visible) return; const c = k.p[n]; for (let r = 0; r < 39; r++) { const b = span(rows * 41 - r, 0, 2.2), e = out(b); if (TALL) { const m = r * 7 + n; o.position.set(((m % 5) - 2) * 1.5 + (Math.floor(m / 5) % 2 ? 0.4 : -0.35), c.h / 2 + 0.12 + (1 - e) * 0.9, -4.9 - Math.floor(m / 5) * 1.75); } else o.position.set((n - 3) * 1.44, c.h / 2 + 0.12 + (1 - e) * 0.9, -(r + 1) * 1.35); o.rotation.set(fit(-0.03, LEAN * 0.8), -0.1, ((n * 7 + r * 3) % 5 - 2) * 0.012); o.scale.setScalar(b > 0 ? 0.86 * e : 0.0001); o.updateMatrix(); q.setMatrixAt(r, o.matrix); } q.instanceMatrix.needsUpdate = true; });
  k.f.position.set(lerp(PATH(cl(i, 0, 6)).x, 0, all), 0, lerp(PATH(cl(i, 0, 6)).z, 0, all) - 1); k.lamp.position.set(lerp(PATH(cl(i, 0, 6)).x, 0, all) + 0.1, 1.2, lerp(PATH(cl(i, 0, 6)).z, 0, all) - 1.4); k.lamp.scale.setScalar(lerp(4.6, 9, all)); k.lamp.material.opacity = 0.34 * (1 - high * 0.6);
  bg({ hand: 1 }); R.render(k.w, cam);
  side("#0b0a08", up(t, v.read[0], 0.8) * (1 - all));
  // the words
  head("sat", fit(132, 92), fit(330, 284), fit(84, 100), ["Saturday", "morning."], t, 0.7, v.sat[1] + 0.1);
  JOBS.forEach(([w, clock], n) => {
    const a0 = v[HANDS[n]][0], b0 = n < 6 ? v[HANDS[n + 1]][0] - 0.75 : v.seven[0] - fit(1.0, 1.6);
    para("c" + n, fit(134, 96), fit(286, 214), `<span class="num" style="color:#fff">${n + 1}</span> <span style="opacity:.55">of 7</span><span style="margin-left:34px">${clock}</span>`, t, a0 - 0.1, b0, { cls: "warm", size: fit(32, 40) });
    head("j" + n, fit(130, 92), fit(344, 284), fit(90, 104), w.split("|"), t, a0, b0);
  });
  head("seven", W / 2, fit(104, 212), 92, fit(["One sale. Seven small jobs."], ["One sale.", "Seven small jobs."]), t, v.seven[0], v.forty[0] - 0.35, { center: true });
  const n40 = 1 + Math.min(39, Math.floor(rows * 41));
  if (t > v.forty[0]) { const d = el("d40", "", "", 0, 0, up(t, v.forty[0] - 0.2, 1.2)); d.style.cssText += `width:${W}px;height:${H}px;z-index:-1;background:linear-gradient(180deg,#0b0a08 0,#0b0a08e8 20%,#0b0a0800 ${fit(40, 34)}%)`; const e = el("n40", "num", `${n40}<span style="color:#d9c7a8;font-size:.42em;letter-spacing:-.02em;margin-left:.25em">${n40 > 1 ? "times today" : "time today"}</span>`, W / 2, fit(96, 222), up(t, v.forty[0], 0.6), "translateX(-50%)"); e.style.fontSize = fit(150, 170) + "px"; }
};

const STEPS = ["Message", "Order", "Bill", "Money", "Receipt", "Stock", "Rider"], SALES = ["wants", "accepted", "bill", "money", "receipt", "stock", "rider"];
const SAY = [["A message<br>comes in", "Nneka wants the<br>gold dress, size 12."], ["The order<br>is accepted", "By itself, the moment<br>it comes in."], ["The bill<br>goes out", "₦30,000, and the<br>account to pay into."], ["Her money<br>is matched", "₦30,000 from Nneka,<br>for order ZA-1042."], ["She gets<br>her receipt", "Paid in full,<br>and sent for you."], ["The stock<br>goes down", "Gold dress, size 12:<br>from 12 to 11."], ["The rider<br>is on the way", "Emeka has it,<br>going to Surulere."]];
/** What each of the seven phones shows, w seconds after its step begins. */
const SHOWS = [
  (p, w) => p.show("nneka", 18 + cl(w + 0.4, 0, 1.8) * 30), (p, w) => p.show(w < 0.45 ? "orders-a" : "orders-b", 0),
  (p, w) => p.show("nneka", 126 + cl(w, 0, 4.6) * 30 + (w > 0 ? 24 : 0)), (p, w) => p.show("matched", 0), (p, w) => p.show("nneka", 432 + cl(w + 0.2, 0, 1.9) * 30),
  (p, w) => p.show(w < 0.75 ? "stock-12" : "stock-11", 0), (p, w) => p.show("nneka", 398 + cl(w - 0.1, 0, 1.1) * 30),
];
function track(u) { // the line on the floor, in front of the phones; it comes from far left and goes on
  const pts = []; for (let i = 0; i < N; i++) pts.push(spot(i, u).add(V3(0, 0.012, 0.42)));
  const d = pts[1].clone().sub(pts[0]).normalize(), e = pts[6].clone().sub(pts[5]).normalize(); return [pts[0].clone().addScaledVector(d, lerp(-3.4, -9, u)), ...pts, pts[6].clone().addScaledVector(e, 9)];
}
function onLine(line, p) { let best = 0, d = 1e9; for (let i = 0; i <= 400; i++) { const q = line.curve.getPointAt(i / 400).distanceToSquared(p); if (q < d) { d = q; best = i / 400; } } return best; }
function saleWorld() { return (K.sale ??= (() => { const w = stage({ fog: [0x06140f, 7.5, 22] }), ph = Array.from({ length: N }, () => new Phone()), pm = ph.map(mirrored), f = floor(0x050f0b, 0.84), line = new Line(0.013, 0.7), dot = bead(0.045), pool = glow("120,220,150"), pp = papers(); pool.material.opacity = 0.2; pp.forEach((c, i) => c.set(i === 6 ? 0.4 : 1)); w.add(...ph, ...pm, ...pp, f, line, dot, pool); return { w, ph, pm, f, line, dot, pool, pp }; })()); }

scene.sale = async (s, t) => {
  const v = s.v, k = saleWorld(), row = 1 - glide(t, v.wants[0] - 1.5, 2.0) + glide(t, v.you[0] - fit(1.3, 1.8), fit(2.4, 2.2));
  const i = walk(t, [[0, 0], ...SALES.slice(1).map((h, n) => [v[h][0] - 1.0, n + 1, 1.35])]);
  k.w.fog.near = lerp(fit(7.5, 8.5), fit(14, 24), row); k.w.fog.far = lerp(22, fit(40, 60), row); const [a, l] = where(i, row, { lift: K.lift }), [bx, by] = breathe(t); look(a.x + bx, a.y + by, a.z, l.x, l.y, l.z);
  k.line.along(track(row));
  // the light: along the row as the papers turn over; then back at the start, and on with each step
  const home = (n) => onLine(k.line, spot(n, row).add(V3(0, 0.012, 0.42))), sweep = v.same[0] + 0.1, sw = span(t, sweep, 2.6);
  let to; if (t < v.wants[0] - 1.5) to = lerp(0.1, 0.94, soft(sw)); else { const hs = [0, 1, 2, 3, 4, 5, 6].map(home); to = lerp(0, hs[0], glide(t, v.wants[0] - 1.1, 1.1)); SALES.slice(1).forEach((h, n) => (to += (hs[n + 1] - hs[n]) * glide(t, v[h][0] - 0.95, 1.1))); to += (1 - to) * glide(t, v.rider[1] + 0.6, 2.6); }
  k.line.lit(0, to, t < v.wants[0] - 1.5 ? 1 - glide(t, v.wants[0] - 2.3, 0.8) * 0.999 : up(t, v.wants[0] - 1.1, 0.5));
  const dp = k.line.point(to); k.dot.position.copy(dp).setY(0.05); show(k.dot, k.line.visible && to < 0.999); k.dot.halo.material.opacity = 0.8 + 0.2 * Math.sin(t * 5);
  k.f.position.set(lerp(PATH(i).x, 0, row), 0, lerp(PATH(i).z, 0, row) - 1); k.pool.position.set(dp.x, 0.03, dp.z + 0.2); k.pool.scale.set(4.4, 1.0, 1); show(k.pool, k.dot.visible);
  const xs = (n) => home(n);
  await Promise.all(k.ph.map(async (p, n) => {
    const c = k.pp[n], q = spot(n, row), w = t - v[SALES[n]][0], began = t > v.wants[0] - 1.5;
    const flip = began ? 1 : glide(t, sweep + 2.6 * inv(cl((xs(n) - 0.1) / 0.84)) - 0.15, 0.7), on = began ? lerp(n > i ? cl(1.15 - (n - i) * 1.35) : cl(1.2 - (i - n) * 0.55, 0.22, 1), 1, row > 0.5 && t > v.rider[0] ? row : 0) : 0.25 + 0.75 * flip;
    const gone = span(t, v.wants[0] - 1.5, 0.95), wait = n >= i + 0.85 && t < v.rider[1]; show(p, flip > 0.5 && !(began && wait && gone >= 1)); show(c, flip <= 0.5);
    const y = 1.17 + Math.sin(t * 0.8 + n) * 0.012, ry = fit(-0.2, -0.12) * (1 - row) + Math.sin(t * 0.45 + n) * 0.03;
    p.put(q.x, y, q.z - (began && wait ? 22 * gone * gone : 0), ry + (flip < 1 ? (1 - flip) * Math.PI : 0), 1, LEAN * row); c.put(q.x, c.h / 2 + 0.12, q.z, flip * Math.PI, 0.86, LEAN * row); c.lit(0.8 + 0.4 * flip);
    p.lit(began && wait ? 1 - 0.8 * gone : on); await SHOWS[n](p, began && !(wait && gone < 1) ? w : n === 0 ? -9 : 9);
    if (n === 2) press(p, 82, 504, t, v.bill[0] + 0.55 + 2.2 / 30);
    reflect(k.pm[n]);
  }));
  bg({ path: 1 }); R.render(k.w, cam);
  const ba = up(t, v.wants[0] - 0.8, 0.8) * (1 - glide(t, v.you[0] - 1.2, 0.6)); side("#06140f", ba, ba);
  head("same", W / 2, fit(100, 212), 92, fit(["The same sale, on <b>Taskiem</b>"], ["The same sale,", "on <b>Taskiem</b>"]), t, v.same[0], v.wants[0] - 1.5, { center: true });
  SAY.forEach(([h, p], n) => { const a0 = v[SALES[n]][0] - 0.1, b0 = n < 6 ? v[SALES[n + 1]][0] - 0.95 : v.you[0] - fit(1.2, 1.8); head("s" + n, fit(130, 92), fit(270, 286), fit(92, 96), h.split("<br>"), t, a0, b0); para("sp" + n, fit(134, 96), fit(498, 516), fit(p, p.replace("<br>", " ")), t, a0 + 0.35, b0); });
  const e = el("bar", "bar", STEPS.map((x) => `<i>${x}<u></u></i>`).join(""), fit(132, 90), fit(984, 206), ba); e.style.display = ba > 0.003 ? "flex" : "none";
  [...e.children].forEach((c, n) => { const u = glide(t, v[SALES[n]][0] - 0.5, 0.9); c.lastChild.style.width = u * 100 + "%"; c.style.color = u > 0.5 ? "#fff" : "#7f9a8d"; });
  head("you", W / 2, fit(92, 212), fit(92, 110), ["And you?"], t, v.you[0], v.busy[0] - 0.2, { center: true });
  head("busy", W / 2, fit(92, 212), 92, fit(["You were with another customer."], ["You were with", "another customer."]), t, v.busy[0], 1e9, { center: true });
};
const inv = (y) => { let a = 0, b = 1; for (let i = 0; i < 24; i++) { const m = (a + b) / 2; soft(m) < y ? (a = m) : (b = m); } return a; };

// ---------------------------------------------------------------- underneath: the workflow
const ICON = { bag: "M6 8h12l-1 12H7zM9 8a3 3 0 0 1 6 0", bill: "M6 3h12v18l-3-2-3 2-3-2-3 2zM9 8h6M9 12h6", paid: "M4 12a8 8 0 1 0 16 0a8 8 0 1 0-16 0M8.5 12l2.5 2.5 4.5-5", receipt: "M6 3h12v18l-3-2-3 2-3-2-3 2zM9 11l2 2 4-4", stock: "M4 8l8-4 8 4v8l-8 4-8-4zM4 8l8 4 8-4M12 12v8", rider: "M6 17m-3 0a3 3 0 1 0 6 0a3 3 0 1 0-6 0M18 17m-3 0a3 3 0 1 0 6 0a3 3 0 1 0-6 0M6 17l4-7h5l3 7M13 7h3" };
const STEP = [["When", "An order", "comes in", "bag"], ["Then", "Send", "the bill", "bill"], ["When", "The bill", "is paid", "paid"], ["Then", "Send", "the receipt", "receipt"], ["Then", "Update", "the stock", "stock"], ["Then", "Find", "a rider", "rider"]];
const step = ([k, a, b, ic]) => (g, w, h, u) => {
  const when = k === "When", bgd = g.createLinearGradient(0, 0, w * 0.7, h), mixc = u; // u: how far it is lit
  bgd.addColorStop(0, when ? "#d9fb86" : "#22795c"); bgd.addColorStop(1, when ? "#b4e04f" : "#0f4535"); g.globalAlpha = 1; D.round(g, 0, 0, w, h, 78, "#0b2c22"); g.globalAlpha = 0.18 + 0.82 * mixc; D.round(g, 0, 0, w, h, 78, bgd); g.globalAlpha = 1;
  g.lineWidth = 5; g.strokeStyle = when ? `rgba(240,255,200,${0.25 + 0.5 * u})` : `rgba(200,241,105,${0.12 + 0.6 * u})`; g.beginPath(); g.roundRect(3, 3, w - 6, h - 6, 76); g.stroke();
  const ink = when && u > 0.5 ? "#0d3b2e" : "#fff", soft2 = when && u > 0.5 ? "#2d5a35" : "#b5d0c2"; g.globalAlpha = 0.35 + 0.65 * u;
  D.text(g, k, 62, 112, 44, soft2, { w: 500 }); g.save(); g.translate(w - 138, 54); g.scale(3.3, 3.3); g.strokeStyle = when && u > 0.5 ? "#0d3b2e" : "#c8f169"; g.lineWidth = 1.7; g.lineCap = g.lineJoin = "round"; g.stroke(new Path2D(ICON[ic])); g.restore();
  D.text(g, a, 60, h - 152, 86, ink, { f: "geo", w: 500 }); D.text(g, b, 60, h - 62, 86, ink, { f: "geo", w: 500 }); g.globalAlpha = 1;
};
function chain() { // the six steps and the light between them
  const g = new THREE.Group(), tiles = STEP.map((x) => new Card(1.62, 1.16, step(x), { r: 0.185, thick: 0.13, px: 400 })), X = (i) => (TALL ? [-1, 1, 1, -1, -1, 1][i] * 1.02 : (i - 2.5) * 2.08), Y = (i) => (TALL ? (1 - (i >> 1)) * 1.72 + (i % 2 ? -0.07 : 0.07) : i % 2 ? -0.16 : 0.16), links = [];
  tiles.forEach((c, i) => { c.home = V3(X(i), Y(i), 0); g.add(c); if (i) { const l = new Line(0.026, 0.42), a = V3(X(i - 1) + 0.8, Y(i - 1), -0.06), b = V3(X(i) - 0.8, Y(i), -0.06); if (TALL) { const x0 = X(i - 1), x1 = X(i), y0 = Y(i - 1), y1 = Y(i), z = -0.06, d = Math.sign(x1 - x0); l.along(d ? [V3(x0 + d * 0.8, y0, z), V3(x0 + d * 0.92, y0, z), V3(x1 - d * 0.92, y1, z), V3(x1 - d * 0.8, y1, z)] : [V3(x0, y0 - 0.57, z), V3(x1, y1 + 0.57, z)], false); } else l.along([a, a.clone().add(V3(0.13, 0, 0)), b.clone().add(V3(-0.13, 0, 0)), b], false); links.push(l); g.add(l); } });
  const beads = Array.from({ length: 9 }, () => bead(0.042)); beads.forEach((b) => g.add(b)); Object.assign(g, { tiles, links, beads }); return g;
}
/** Where a run is, 0–5, along the chain. */
function along(k, u) { const i = Math.min(4, Math.floor(u)), a = k.tiles[i].home, b = k.tiles[i + 1].home; return a.clone().lerp(b, soft(u - i)).setZ(-0.075); }

scene.under = async (s, t) => {
  const v = s.v, k = saleWorld(), q = (K.under ??= (() => { const c = chain(); k.w.add(c); const drops = STEP.map(() => new Line(0.01, 0.2)); drops.forEach((d) => k.w.add(d)); const ph = new Phone(); k.w.add(ph); return { c, drops, ph }; })());
  const DEEP = fit(-2.75, -6.4), down = glide(t, v.look[0] - 0.5, 2.6), whole = glide(t, v.flow[0] - 1.3, 2.2), once = glide(t, v.once[0] - 0.9, 1.7) * (1 - glide(t, v.every[0] - 0.7, 1.5));
  // along the steps, two at a time
  const f = walk(t, [[0, 0.5], [v.w2[0] - 0.8, 2.5, 1.5], [v.w3[0] - 0.7, 4.45, 1.4]]), x = (f - 2.5) * 2.08, [bx, by] = breathe(t);
  const [a, l] = FAR(); if (TALL) { const y = DEEP + 1.72 - (f - 0.5) / 2 * 1.72 * (3.44 / 3.397); a.lerp(V3(0, y + 0.3, 14.6), down); l.lerp(V3(0, y, 0), down); a.lerp(V3(0, DEEP + 1.25, 19), whole); l.lerp(V3(0, DEEP + 0.97, 0), whole); a.lerp(V3(0, DEEP - 0.6, 17), once); l.lerp(V3(0, DEEP - 1.2, 0), once); } else { a.lerp(V3(x * 0.96, DEEP + 0.35, 6.6), down); l.lerp(V3(x, DEEP, 0), down); a.lerp(V3(0, DEEP + 0.35, 16), whole); l.lerp(V3(0, DEEP - 0.12, 0), whole); a.lerp(V3(0, DEEP - 1.2, 15), once); l.lerp(V3(0, DEEP - 1.75, 0), once); } look(a.x + bx, a.y + by, a.z, l.x, l.y, l.z);
  k.w.fog.near = fit(14, 24); k.w.fog.far = fit(40, 60); k.line.along(track(1)).lit(0, 1, 1); show(k.dot, false); show(k.pool, false); k.pp.forEach((c) => show(c, false)); const away = lerp(1, 0.2, down) * (1 - once * 0.6);
  await Promise.all(k.ph.map(async (p, n) => { const o = ROW(n); show(p, true).put(o.x, 1.17 + Math.sin(t * 0.8 + n) * 0.012, o.z, Math.sin(t * 0.45 + n) * 0.03, 1, LEAN).lit(lerp(1, 0.32, down)); if (p.ring) show(p.ring, false); await SHOWS[n](p, 9); reflect(k.pm[n]); show(k.pm[n], down < 0.16); }));
  // the floor closes over what it mirrors, then clears to show what is under it
  k.f.material.opacity = down < 0.16 ? lerp(0.84, 1, down / 0.16) : 1 - soft(cl((down - 0.16) / 0.34)); show(k.f, down < 0.5);
  // the steps light up as they are said; afterwards the light goes round and round
  const lights = [v.w1[0] + 0.1, v.w1[0] + 1.45, v.w2[0] + 0.1, v.w2[0] + 1.35, v.w3[0] + 0.35, v.w3[0] + 1.65];
  q.c.position.y = DEEP;
  q.c.tiles.forEach((c, n) => { const on = up(t, lights[n], 0.7), seen = up(t, v.look[0] + 0.1 + n * 0.12, 1.0); c.set(Math.round(on * 40) / 40); const h = c.home; c.put(h.x, h.y + (1 - seen) * -0.5 + Math.sin(t * 0.7 + n) * 0.018, 0, Math.sin(t * 0.5 + n * 0.8) * 0.05, 1 + 0.05 * Math.sin(Math.PI * span(t, lights[n], 0.6)), 0.0); c.fade(seen * (1 - once * fit(0.45, 0.9))); });
  q.c.links.forEach((c, n) => { const u = glide(t, lights[n + 1] - 0.6, 0.65); c.lit(0, u, up(t, v.look[0] + 0.6, 0.8) * (1 - once * fit(0.55, 0.9)), 0.22); });
  q.drops.forEach((d, n) => { const h = q.c.tiles[n].home; if (TALL && n > 1) return void show(d, false); d.along([V3(h.x, 0.02, fit(0.42, 0)), V3(h.x, DEEP + h.y + 0.62, 0.0)], false).lit(0, down, 0.5 * down * (1 - once * 0.7) * (1 - fit(0, whole)), 0); });
  const loop0 = v.w3[1] + 0.8; q.c.beads.forEach((b, n) => {
    let u = -1; if (n === 0 && t < loop0) { for (let j = 0; j < 5; j++) { const g = span(t, lights[j + 1] - 0.62, 0.66); if (g > 0 && g < 1) u = j + inv(g); } } // one at a time while it is explained
    else if (t >= loop0) { const fast = t > v.every[0] - 0.3 ? 1.5 : 1, r = ((t - loop0) * 0.9 + n * 0.62) ; u = (r * 1) % 5.6; if (n > (fast > 1 ? 8 : 3)) u = -1; if (u > 5) u = -1; }
    show(b, u >= 0 && once < 0.9); if (u >= 0) { b.position.copy(along(q.c, u)); b.halo.material.opacity = 0.9 * (1 - once); }
  });
  // the owner's one choice
  show(q.ph, once > 0.002); if (once > 0.002) { const z = 5.4; q.ph.put(fit(a.x + 2.1 + (1 - once) * 3, 0), lerp(l.y, a.y, z / fit(15, 17)) - fit(0.04, 0.78 + (1 - once) * 5), z, fit(-0.24, -0.1 + Math.sin(t * 0.5) * 0.04), 1.72).lit(1); const w = t - v.once[0]; await q.ph.show("settings", 12 + cl(w - 0.35, 0, 4.9) * 30); press(q.ph, 347, 396, t, v.once[0] + 0.35 + 1.3); }
  bg({ path: 1 - 0.55 * whole, pine: 0 }); BG[1][1].style.opacity = 1; R.render(k.w, cam); k.f.material.opacity = 0.84; show(k.f, true);
  head("what", W / 2, fit(92, 212), fit(92, 100), fit(["What just happened?"], ["What just", "happened?"]), t, v.what[0], v.look[0] - 0.25, { center: true });
  head("flow", W / 2, fit(776, 212), 116, fit(["It’s called a <b>workflow</b>"], ["It’s called", "a <b>workflow</b>"]), t, v.flow[0], v.is[0] + 0.55, { center: true });
  head("is", W / 2, fit(776, 212), 116, fit(["What Taskiem really is"], ["What Taskiem", "really is"]), t, v.is[0] + 0.95, v.once[0] - 0.9, { center: true });
  head("once", fit(130, 92), fit(436, 212), fit(100, 88), fit(["You decide", "how your", "business works.", "<b>Once.</b>"], ["You decide how", "your business works.", "<b>Once.</b>"]), t, v.once[0], v.every[0] - 0.65, { gap: fit(0.42, 0.62) });
  if (t > v.every[0] - 0.2) { const u = span(t, v.every[0] - 0.1, 3.4), n = 1 + Math.floor(39 * soft(u)); head("every", W / 2, fit(760, 212), 112, fit(["Taskiem does it. <b>Every time.</b>"], ["Taskiem does it.", "<b>Every time.</b>"]), t, v.every[0], 1e9, { center: true }); const e = el("e40", "p", `<span class="num" style="color:#fff;font-size:1.5em">${n}</span>&nbsp; ${n > 1 ? "sales" : "sale"} today, and the same steps each time`, W / 2, fit(924, 494), up(t, v.every[0] + 0.3, 0.7), "translateX(-50%)"); e.style.fontSize = "36px"; }
};

// ---------------------------------------------------------------- the other businesses
const KIND = [["Fashion", "Zuri Atelier", "orders-b", 0], ["Gadgets", "Techline Gadgets", "phones-money", 0], ["Wholesale", "Gwarzo Distributors", "owing", 0], ["Food", "Ada’s Kitchen", "kitchen", 30]];
scene.kinds = async (s, t) => {
  const v = s.v, k = (K.kinds ??= (() => { const w = stage({ env: 1 }), ph = KIND.map(() => new Phone()); w.add(...ph); return { w, ph }; })());
  look(Math.sin(t * 0.5) * 0.15, fit(0.12, 0), fit(7.7, 11.9), 0, fit(0.02, 0), 0);
  await Promise.all(k.ph.map((p, n) => { const u = up(t, 0.1 + n * 0.16, 1.3), x = (n - 1.5) * 1.62; if (TALL) { p.put((n % 2 ? 1 : -1) * 0.7, (n < 2 ? 1.14 : -1.36) - (1 - u) * 3.4 + Math.sin(t * 0.8 + n) * 0.02, 0, (n % 2 ? -1 : 1) * 0.1 + (1 - u) * 0.8, 1).lit(1); return p.show(KIND[n][2], KIND[n][3]); } p.put(x, -0.28 - (1 - u) * 2.6 + Math.sin(t * 0.8 + n) * 0.02, -Math.abs(n - 1.5) * 0.22, -(n - 1.5) * 0.17 + (1 - u) * 0.8, 1.08).lit(1); return p.show(KIND[n][2], KIND[n][3]); }));
  bg({ pine: 1 }); R.render(k.w, cam);
  KIND.forEach(([a, b], n) => { const p = k.ph[n].position, [x, y] = at(p.x, fit(1.08, p.y + 1.02), p.z), u = up(t, 0.5 + n * 0.16, 0.9); const e = el("k" + n, "h", a, x, y - fit(84, 86) + (1 - u) * 20, u, "translateX(-50%)"); e.style.fontSize = fit(54, 50) + "px"; });
};

/** Upright, the words of a scene stand over its phone. */
function words(key, x, y, ls, t, a, b, size = 88, o = {}) { if (TALL && !o.center) { x = 92; y = o.y || 284; } head(key, x, y, size, ls, t, a, b, o); }
/** The business's name, over its scene. */
const whose = (name, t, b = 1e9) => para("whose", fit(134, 96), fit(250, 220), `<span class="lime">●</span>&nbsp; ${name}`, t, 0.35, b, { size: 32 });
const slip = (title, sub, big, o = {}) => (g, w, h, u) => { D.round(g, 0, 0, w, h, 46, o.lime ? "#c8f169" : "#ffffff"); const ink = "#101613", q = o.lime ? "#3b5a2a" : "#5b6a62"; D.text(g, title, 48, 84, 38, q, { w: 500 }); D.text(g, big, 46, 176, 84, ink, { f: "geo", w: 500 }); D.text(g, sub, 48, 236, 36, q); if (u > 0) { const x = w - 62, y = 66; g.globalAlpha = u; g.fillStyle = "#0d3b2e"; g.beginPath(); g.arc(x, y, 32 * (0.6 + 0.4 * u), 0, 7); g.fill(); g.strokeStyle = "#c8f169"; g.lineWidth = 7; g.lineCap = g.lineJoin = "round"; g.beginPath(); g.moveTo(x - 13, y + 1); g.lineTo(x - 3, y + 11); g.lineTo(x + 14, y - 9); g.stroke(); g.globalAlpha = 1; } };

scene.phones = async (s, t) => {
  const v = s.v, k = (K.phones ??= (() => { const w = stage(), ph = new Phone(), inv = new Card(1.32, 0.66, slip("Invoice INV-0014", "Okoro & Sons, 4 phones", "₦1,200,000"), { r: 0.11, thick: 0.05, edge: 0xb9c7bf }), pay = new Card(1.32, 0.66, slip("Money in", "From Okoro & Sons", "₦1,200,000", { lime: 1 }), { r: 0.11, thick: 0.05, edge: 0x8fb542 }), g = glow(), l = new Line(0.012, 0.3); w.add(ph, inv, pay, g, l); return { w, ph, inv, pay, g, l }; })());
  look(Math.sin(t * 0.4) * 0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.3), wait = v.real[0], m = v.match[0] + 0.55, then = v.then[0] + 0.55;
  place(k.ph, 1.18, inn, t, -0.24 + Math.sin(t * 0.4) * 0.04); await k.ph.show("phones", t < v.sent[0] + 0.1 ? cl(t, 0, 0.95) * 30 : t < then ? 31 + cl(t - v.sent[0] - 0.1, 0, 1.9) * 30 : 90 + cl(t - then, 0, 2.55) * 30);
  // the invoice waits; the money comes in, and settles on it
  const a = up(t, wait - 0.3, 1.0), b = glide(t, v.real[0] + 0.7, 1.0), c = glide(t, m - 0.5, 0.75), go = glide(t, then - 0.15, 0.9), gone = 1 - go;
  const Y = fit(-0.5, -1.02), near = lerp(0.07, 0, c), fly = span(go, 0.62, 0.38);
  k.inv.put(lerp(fit(-1.42, -0.435) - near * fit(1, 0.35), fit(0.7, -0.1), go), Y - (1 - a) * 0.4 + fit(0, go * 0.45), lerp(fit(0.1, 0.5), 0.5, go), fit(0.1, 0.03) * gone, lerp(fit(0.88, 0.625), 0.3, go)).fade(a * (1 - fly)); k.pay.put(lerp(fit(-0.24, 0.435) + near * fit(1, 0.35), fit(0.85, 0.1), go), Y - (1 - b) * 1.7 + fit(0, go * 0.45), lerp(fit(0.1, 0.5), 0.55, go), fit(0.1, -0.03) * gone + (1 - b) * 0.3, lerp(fit(0.88, 0.625), 0.3, go)).fade(cl(b * 3) * (1 - fly));
  const tick = up(t, m + 0.2, 0.5); k.inv.set(Math.round(tick * 12) / 12); k.pay.set(Math.round(tick * 12) / 12);
  k.g.position.set(fit(-0.83, 0), Y, fit(-0.3, 0.3)); k.g.scale.setScalar(fit(4.2, 2.6)); k.g.material.opacity = 0.5 * Math.sin(Math.PI * span(t, m, 1.3)) + 0.14 * c * gone;
  k.l.along(fit([V3(-1.42, Y - 0.38, 0.12), V3(-0.24, Y - 0.38, 0.12)], [V3(-0.7, Y - 0.27, 0.52), V3(0.7, Y - 0.27, 0.52)]), false).lit(0, glide(t, m, 0.8), c * (1 - cl(go * 4)), 0);
  bg({ pine: 1 }); R.render(k.w, cam); whose("Techline Gadgets", t);
  words("p1", 130, 320, ["“I have sent", "the money”"], t, v.sent[0], v.sent[0] + 1.35, 96); words("p2", 130, 320, ["…is not", "the money."], t, v.sent[0] + 1.75, wait - 0.45, 96);
  words("p3", 130, 312, ["It waits for the", "<b>real payment.</b>"], t, wait, v.then[0] - 0.1, 76); words("p4", 130, 312, ["Only then,", "<b>the receipt.</b>"], t, v.then[0] + 0.1, 1e9, 96);
};

const SMS = [["Sadiq Stores", "INV-0231", "₦480,000"], ["Iya Bose Provisions", "INV-0244", "₦215,000"], ["Kano Road Mini Mart", "INV-0252", "₦360,000"]];
const sms = ([who, inv0, due]) => (g, w, h) => { D.round(g, 0, 0, w, h, 50, "#ffffff"); D.text(g, "To " + who, 44, 74, 36, "#5b6a62", { w: 500 }); D.text(g, "SMS", w - 44, 74, 30, "#8b9a91", { a: "right", w: 500 }); ["A reminder that invoice " + inv0, `is overdue: ${due} is still due.`].forEach((s, i) => D.text(g, s, 44, 138 + i * 50, 34, "#101613")); D.text(g, "See it and pay", 44, 250, 34, "#1f7a4d", { w: 600 }); };
scene.bulk = async (s, t) => {
  const v = s.v, k = (K.bulk ??= (() => { const w = stage(), ph = new Phone(), c = SMS.map((x) => new Card(1.5, 0.71, sms(x), { r: 0.12, thick: 0.04, edge: 0xb9c7bf })), l = SMS.map(() => new Line(0.009, 0.24)); w.add(ph, ...c, ...l); return { w, ph, c, l }; })());
  look(Math.sin(t * 0.4) * -0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.3), send = v.late[0] + 1.9; place(k.ph, 1.3, inn, t, -0.26 + Math.sin(t * 0.4) * 0.04, glide(t, send - 0.4, 1.2) * 1.2).lit(1); await k.ph.show("owing", 0);
  const Y = fit([0.78, 0.0, -0.78], [1.06, 0.47, -0.12]);
  k.c.forEach((c, n) => { const u = glide(t, send + n * 0.42, 1.0), y0 = [0.18, -0.1, -0.34][n]; if (TALL) { const y1 = [-0.86, -1.1, -1.32][n]; c.put(lerp(0, [-0.12, 0.1, -0.06][n], u), lerp(y1, Y[n], u) + Math.sin(t * 0.8 + n * 2) * 0.012 * u, lerp(0.1, 0.3, u), 0.05 - u * 0.02, lerp(0.3, 0.76, u)).fade(cl(u * 3 - 0.2)); return void show(k.l[n], false); } c.put(lerp(1.05, [-0.96, -1.06, -0.96][n], u), lerp(y0, Y[n], u) + Math.sin(t * 0.8 + n * 2) * 0.012 * u, lerp(0.05, 0.3, u), lerp(-0.26, 0.16, u), lerp(0.3, 0.96, u)).fade(cl(u * 3 - 0.2)); k.l[n].along([V3(0.78, y0, 0.05), V3(0.2, lerp(y0, Y[n], 0.6), 0.1), V3(-0.4, Y[n], 0.1)], false).lit(0, u, cl(u * 3) * (1 - 0.6 * span(t, send + n * 0.42 + 1.1, 1)), 0); });
  bg({ pine: 1 }); R.render(k.w, cam); whose("Gwarzo Distributors", t, v.late[0] - 0.4);
  words("b1", 130, 320, ["Your money", "is outside."], t, v.out[0], v.late[0] - 0.4, 96); words("b2", 130, 320, fit(["Every day,", "it checks", "<b>who is late.</b>"], ["Every day, it checks", "<b>who is late.</b>"]), t, v.late[0], send - 0.35, fit(96, 90));
};

function sack() { const g = new THREE.Group(), m = new THREE.MeshStandardMaterial({ color: 0xe9dcc0, roughness: 0.85 }), b = new THREE.Mesh(new RoundedBoxGeometry(0.62, 0.24, 0.4, 5, 0.1), m), c = new Card(0.34, 0.15, (x, w, h) => { D.text(x, "RICE", w / 2, 34, 38, "#1f6b4c", { a: "center", w: 800 }); D.text(x, "25kg", w / 2, 57, 21, "#1f6b4c", { a: "center", w: 600 }); }, { r: 0.02 }); c.position.z = 0.206; g.add(b, c); g.m = m; g.c = c; return g; }
scene.kitchen = async (s, t) => {
  const v = s.v, k = (K.kitchen ??= (() => { const w = stage({ key: 2.4 }), ph = new Phone(), b = Array.from({ length: 12 }, sack), l = new Line(0.008, 0.26); w.add(ph, ...b, l); const bs = new THREE.Mesh(new RoundedBoxGeometry(2.3, 0.05, 0.62, 3, 0.02), new THREE.MeshStandardMaterial({ color: 0x1a5a45, metalness: 0.4, roughness: 0.4 })); bs.position.set(fit(-0.9, 0), fit(-1.0, -0.25), 0); if (TALL) bs.scale.x = 0.8; w.add(bs); return { w, ph, b, l, bs }; })());
  look(Math.sin(t * 0.4) * 0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.3), tap = v.yes[0] + 0.55, low1 = glide(t, v.sees[0] - 0.4, 1.2), LIFT = fit(0, 0.36 * low1), Z = fit(1, 0.86); place(k.ph, 1.24, fit(inn, 1), t, -0.24 + Math.sin(t * 0.4) * 0.04, 1.02 - 0.36 * low1 + (1 - inn) * 0.7).lit(lerp(0.5, 1, glide(t, v.sees[0], 0.8))); await k.ph.show("kitchen", t < tap ? cl(t, 0, 2.6) * 30 : 78 + cl(t - tap, 0, 3.9) * 30); press(k.ph, 266, 369, t, tap);
  // twelve bags; the day eats them; twenty more are on the way once the owner says yes
  k.b.forEach((g, n) => { const r = Math.floor(n / 3), c = n % 3, x = fit(-1.6, -0.58) + c * fit(0.7, 0.58) + (r % 2 ? 0.03 : -0.03), y = fit(-0.85, -0.118) + r * 0.25 * Z + LIFT, off = 11 - n, a = up(t, 0.15 + n * 0.05, 0.8), e = n >= 4 ? span(t, v.rice[0] + 0.35 + off * 0.27, 0.45) : 0; g.position.set(x - soft(e) * 0.25, y + (1 - a) * 0.8 + soft(e) * 0.12, soft(e) * 0.5); g.scale.setScalar(Z); g.rotation.y = ((n * 5) % 3 - 1) * 0.05; const o = cl(a * 2) * (1 - e); show(g, o > 0.01); g.m.transparent = o < 1; g.m.opacity = o; g.c.material.opacity = o; });
  if (TALL) k.bs.position.y = -0.25 + LIFT;
  const low = up(t, v.sees[0], 0.9); k.l.along(fit([V3(-2.0, -0.34, 0.24), V3(0.2, -0.34, 0.24)], [V3(-0.84, 0.31 + LIFT, 0.24), V3(0.84, 0.31 + LIFT, 0.24)]), false).lit(0, low, low, 0);
  bg({ pine: 1 }); R.render(k.w, cam); whose("Ada’s Kitchen", t);
  words("r1", 130, 320, ["The rice always finishes", "on your busiest day."], t, v.rice[0], v.sees[0] - 0.35, 72); words("r2", 130, 320, ["Taskiem sees it coming,", "and <b>prepares the order.</b>"], t, v.sees[0], v.yes[0] - 0.35, 72); words("r3", 130, 320, ["You only", "say <b>yes.</b>"], t, v.yes[0], 1e9, 100);
  const [x, y] = fit(() => at(-2.0, -0.34, 0.24), () => at(-0.84, 0.31 + LIFT, 0.24))(); const e = el("low", "k", "Reorder here", x, y - 48, low * 0.95); e.style.color = "#c8f169";
};

const PARTS = [["Account", "GTBank ••2290", "M3 10l9-6 9 6M5 10v8M10 10v8M14 10v8M19 10v8M3 20h18"], ["Phone", "MTN ••7712", "M6 3h3l2 5-2.5 1.5a11 11 0 0 0 5 5L15 12l5 2v3a2 2 0 0 1-2 2A15 15 0 0 1 4 5a2 2 0 0 1 2-2z"], ["Address", "Km 4, Ofada Road", "M12 21s-6-5.6-6-10a6 6 0 0 1 12 0c0 4.4-6 10-6 10zM14.2 11a2.2 2.2 0 1 1-4.4 0a2.2 2.2 0 1 1 4.4 0z"]];
scene.smarto = async (s, t) => {
  const v = s.v, k = (K.smarto ??= (() => {
    const w = stage(), ph = new Phone(), name = new Card(1.5, 0.52, (g, w0, h) => { D.round(g, 0, 0, w0, h, h / 2, "#c8f169"); D.text(g, "@bayo", w0 / 2, h * 0.68, 128, "#0d3b2e", { f: "geo", w: 500, a: "center" }); }, { r: 0.255, thick: 0.1, edge: 0x7fa534 });
    const c = PARTS.map(([a, b, ic]) => new Card(0.98, 0.5, (g, w0, h, u) => { D.round(g, 0, 0, w0, h, 46, u ? "#ffffff" : "#17604a"); g.save(); g.translate(34, 34); g.scale(2.3, 2.3); g.strokeStyle = u ? "#1f7a4d" : "#c8f169"; g.lineWidth = 1.8; g.lineCap = g.lineJoin = "round"; g.stroke(new Path2D(ic)); g.restore(); D.text(g, a, 106, 74, 34, u ? "#5b6a62" : "#b5d0c2"); D.text(g, b, 36, 154, 38, u ? "#101613" : "#fff", { w: 600 }); }, { r: 0.11, thick: 0.05, edge: 0x2a6d55 })), l = PARTS.map(() => new Line(0.009, 0.24)); w.add(ph, name, ...c, ...l); return { w, ph, name, c, l };
  })());
  look(Math.sin(t * 0.4) * -0.08, 0.05, fit(5.6, 7.7), 0, 0, 0);
  const type = v.pay[0] + 0.1, send = type + 2.75; place(k.ph, 1.3, 1, t, -0.24 + Math.sin(t * 0.4) * 0.04, -0.2 + 1.1 * glide(t, v.name[0] - 0.75, 1.1)).lit(1); await k.ph.show("smarto", t < type ? 66 : t < send ? 72 + (t - type) * 30 : Math.min(268, 149 + (t - send) * 30));
  const a = up(t, v.name[0], 0.9), b = (n) => glide(t, v.smarto[0] - 0.9 + n * 0.14, 0.9), pick = glide(t, v.smarto[0] + 0.9, 0.5);
  if (TALL) {
    k.name.put(0, 0.63 - (1 - a) * 0.4 + Math.sin(t * 0.8) * 0.012, 0.3, (1 - a) * 0.6, 0.72).fade(cl(a * 2));
    k.c.forEach((c, n) => { const u = b(n), x = (n - 1) * 0.58; c.set(n === 0 && pick > 0.5 ? 1 : 0); c.put(x * u, lerp(0.63, 0.1, u) + Math.sin(t * 0.8 + n) * 0.008, 0.2 + (n === 0 ? pick * 0.12 : 0), 0, lerp(0.3, 0.57, u)).fade(cl(u * 2)); k.l[n].along([V3(0, 0.45, 0.18), V3(x * 0.6, 0.34, 0.18), V3(x, 0.24, 0.18)], false).lit(0, u, u, 0); });
  } else k.name.put(-0.98, -0.18 - (1 - a) * 0.4 + Math.sin(t * 0.8) * 0.012, 0.3, 0.16 + (1 - a) * 0.6, 1).fade(cl(a * 2));
  if (!TALL) k.c.forEach((c, n) => { const u = b(n), x = -1.6 + n * 0.88; c.set(n === 0 && pick > 0.5 ? 1 : 0); c.put(lerp(-0.98, x, u), lerp(-0.18, -0.88, u) + Math.sin(t * 0.8 + n) * 0.01, 0.2 + (n === 0 ? pick * 0.18 : 0), 0.12, lerp(0.35, 0.84, u)).fade(cl(u * 2)); k.l[n].along([V3(-0.98, -0.45, 0.18), V3(lerp(-0.98, x, 0.6), -0.56, 0.18), V3(x, -0.67, 0.18)], false).lit(0, u, u, 0); });
  bg({ pine: 1 }); R.render(k.w, cam); whose("Ada’s Kitchen", t);
  words("m1", 130, 306, ["Just use their name."], t, v.name[0] - 0.05, 1e9, 80); para("m2", fit(134, 96), fit(424, 392), "A name that remembers. We call it <span class='lime'>Smarto</span>.", t, v.smarto[0]);
};

// ---------------------------------------------------------------- still the boss; at night; everything else; the end
scene.boss = async (s, t) => {
  const v = s.v, k = (K.boss ??= (() => { const w = stage(), ph = new Phone(), l = new Line(0.012, 0.5), g = glow(), d = bead(0.04); w.add(ph, l, g, d); return { w, ph, l, g, d }; })());
  look(Math.sin(t * 0.4) * 0.06, 0.02, fit(5.4, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.2), open = v.big[0] + 0.9, yes = v.nothing[1] + 0.35, thru = glide(t, yes + 0.75, 1.5);
  k.ph.put(0, fit(-0.02, -0.62) - (1 - inn) * 2.6, 0, 0.05 + Math.sin(t * 0.5) * 0.05, fit(1.14, 1.02)).lit(1); await k.ph.show("boss", t < open ? 2 + cl(t, 0, 1.2) * 30 : t < yes ? 45 + cl(t - open, 0, 2.6) * 30 : 135 + cl(t - yes, 0, 1.6) * 30); press(k.ph, 253, 383, t, open); press2(k.ph, t, open, yes);
  const come = glide(t, v.big[0] - 0.5, 1.3), y = fit(0.32, 0.64), end = fit(3.6, 1.9); k.l.along([V3(-end, y, -0.2), V3(end, y, -0.2)], false).lit(0, lerp(come * fit(0.3, 0.5), 1, thru), 1, 0.16);
  const px = lerp(lerp(-end, fit(-1.36, 0), come), fit(3.2, 1.9), thru); k.g.position.set(px, y, -0.25); k.g.scale.setScalar(2.6 + 0.2 * Math.sin(t * 3)); k.g.material.opacity = 0.55 * come; k.d.position.set(px, y, -0.2); show(k.d, false);
  bg({ pine: 1 }); R.render(k.w, cam);
  const [sx, sy] = at(px, y, -0.2), ok = t > yes + 0.8; el("pill", "pill", ok ? `<b>₦450,000</b><span>approved</span>` : `<b>₦450,000</b><span>waiting for you</span>`, sx, sy - 46, come * (1 - span(thru, 0.86, 0.14)) * (!TALL && Math.abs(sx - 960) < 420 && thru > 0 ? cl((Math.abs(sx - 960) - 330) / 60) : 1), "translateX(-50%)");
  words("o1", 130, 150, ["You are still", "<b>the boss.</b>"], t, v.boss[0], v.nothing[0] - 0.3, fit(84, 100), { y: 226 }); words("o2", 130, 640, fit(["Nothing moves", "until you", "<b>approve it.</b>"], ["Nothing moves until", "you <b>approve it.</b>"]), t, v.nothing[0], 1e9, fit(74, 88), { y: 226 });
};
function press2(ph, t, a, b) { if (t > a + 0.6) press(ph, 195, 712, t, b); }

scene.night = async (s, t) => {
  const v = s.v, k = (K.night ??= (() => { const w = stage({ key: 1 }), a = new Phone(), b = new Phone(), g = glow("120,190,220"); w.add(a, b, g); return { w, a, b, g }; })());
  look(Math.sin(t * 0.35) * 0.1, 0.04, fit(5.6, 7.7), 0, 0, 0);
  const inn = up(t, 0, 1.4), sw = glide(t, v.add[0] - 0.55, 1.1); await Promise.all([k.a.show("night", 0), k.b.show("leaks", 0)]);
  if (TALL) { const y = lerp(-0.47, -0.8, glide(t, v.there[0] - 0.4, 1.1)) + Math.sin(t * 0.6) * 0.012; k.a.put(-1.5 * sw, y - (1 - inn) * 0.6, 0, -0.08 + sw * 0.5, 1.12).lit(lerp(1, 0.4, sw) * inn); k.b.put(1.5 * (1 - sw), y, 0, -0.08 - (1 - sw) * 0.5, 1.12).lit(sw); show(k.b, sw > 0.01); }
  else { k.a.put(lerp(1.02, 1.62, sw) + (1 - inn) * 1.4, -0.02 + Math.sin(t * 0.6) * 0.012, lerp(0.1, -0.6, sw), lerp(-0.2, -0.42, sw), 1.12).lit(lerp(1, 0.55, sw) * inn); k.b.put(lerp(2.6, 0.92, sw), -0.02 + Math.sin(t * 0.6 + 1) * 0.012, lerp(-0.4, 0.2, sw), lerp(-0.7, -0.16, sw), 1.12).lit(sw); show(k.b, sw > 0.01); }
  k.g.position.set(fit(1.1, 0), 0.3, -1.6); k.g.scale.setScalar(6); k.g.material.opacity = 0.2;
  bg({ night: 1 }); R.render(k.w, cam);
  words("n0", 130, 330, ["At night…"], t, v.night[0], v.where[0] - 0.5, 100); words("n1", 130, 330, ["Where did the", "money go?"], t, v.where[0], v.there[0] - 0.3, 100); words("n2", 130, 236, ["It’s all there."], t, v.there[0], 1e9, 100, { y: 226 });
  [["What came in", "₦412,800", "in", "#fff"], ["What went out", "₦136,500", "went", "#fff"], ["What doesn’t add up", "₦19,700", "add", "#ffb65c"]].forEach(([a, b, q, c], n) => { const u = up(t, v[q][0], 0.8); const e = el("nr" + n, "row", `${a}<b style="color:${c}">${b}</b>`, fit(134, 92), fit(420, 372) + n * fit(118, 114) + (1 - u) * 24, u); e.style.display = u > 0.003 ? "flex" : "none"; });
};

const WALL = [["team", "Your staff"], ["payroll", "Your pay day"], ["bookings", "Your bookings"], ["school", "Your school"], ["wallet", "Even your own wallet"]], REST = ["today", "tasks", "bookings", "smarto-one", "invoices", "places", "transactions", "riders", "payroll", "team", "wallet", "bookings", "school", "today", "invoices", "school", "tasks", "riders", "transactions", "smarto-one", "places", "today", "wallet", "team"];
scene.wall = async (s, t) => {
  const v = s.v, marks = ["staff", "payday", "book", "school", "wallet"].map((q) => v[q][0]), k = (K.wall ??= (() => { const w = stage({ fog: [0x0a2c22, 8, 17] }), hero = WALL.map(() => new Phone()), rest = REST.map(() => new Phone()), g = new THREE.Group(); g.add(...rest); w.add(...hero, g); return { w, hero, rest, g }; })());
  const all = glide(t, v.one[0] - 0.7, 2.2); look(0, lerp(0.1, 0.0, all), lerp(fit(5.8, 7.7), fit(9.4, 13.5), all), 0, 0, 0);
  await Promise.all([...k.hero.map((p, n) => p.show("wall/" + WALL[n][0])), ...k.rest.map((p, n) => p.show("wall/" + REST[n]))]);
  if (TALL) { k.w.fog.near = lerp(8, 13, all); k.w.fog.far = lerp(17, 24, all); }
  // the wall lies back and drifts; one phone at a time stands up out of it
  k.g.rotation.set(-0.62 + all * 0.24, 0.0, 0.3 - all * 0.12); k.g.position.set(0.4, -0.2, -2.6 + all * 0.5);
  k.rest.forEach((p, n) => { const c = n % 6, r = Math.floor(n / 6); p.put((c - 2.5) * 1.2, (r - 1.5) * 2.28 + (c % 2 ? 0.62 : 0) + t * 0.05 * (c % 2 ? 1 : -1), 0, 0, 1).lit(lerp(0.42, fit(0.95, 0.62), all)); });
  k.hero.forEach((p, n) => { const a = marks[n] - 0.42, b = n < 4 ? marks[n + 1] - 0.42 : v.one[0] - 0.6, i = fit(up(t, a, 0.85), glide(t, a, 0.7)), o = glide(t, b, 0.7); show(p, i > 0 && o < 1); p.put(fit(1.05 + (1 - i) * 0.5 - o * 0.4, (1 - i - o) * 1.75), fit((1 - i) * -2.3 + o * 2.6, -0.5) + Math.sin(t) * 0.01, fit(0.5 - (1 - i) * 1.2 - o * 0.6, 0.5), fit(-0.22 + (1 - i) * -0.5 + o * 0.4, -0.08 - (1 - i - o) * 0.45), 1.02, fit((1 - i) * -0.5, 0), fit(0.03, 0.015)).lit(1); });
  bg({ pine: 1 }); R.render(k.w, cam);
  el("shade", "", "", 0, 0, 1 - all * 0.55).style.cssText += `width:${W}px;height:${H}px;background:${fit("linear-gradient(90deg,#08261d 0,#08261dd0 30%,#08261d00 62%)", "linear-gradient(180deg,#08261d 0,#08261de0 22%,#08261d00 42%)")};z-index:-1`;
  WALL.forEach(([, w], n) => words("w" + n, 130, 460, [w], t, marks[n] - 0.05, n < 4 ? marks[n + 1] - 0.5 : v.one[0] - 0.55, 96));
  if (all > 0) { const e = el("veil", "", "", 0, 0, all * 0.5); e.style.cssText += `width:${W}px;height:${H}px;background:radial-gradient(${fit("60% 50%", "90% 34%")} at 50% 50%,#04140f 0,#04140fcc 45%,#04140f40 100%)`; }
  words("one", W / 2, fit(462, 800), fit(["It’s all in <b>one place.</b>"], ["It’s all in", "<b>one place.</b>"]), t, v.one[0], 1e9, 128, { center: true });
};

const TALK = [["Good morning! Is the gold one ready?", 0], ["Please bring 2 for my sister", 0], ["Thank you, I have seen the receipt", 0], ["Yes, it is on the way to you", 1], ["You are welcome", 1], ["Do you have it in size 14?", 0]];
scene.end = async (s, t) => {
  const v = s.v, k = (K.end ??= (() => {
    const w = stage(), m = mark(), g = glow("165,236,196"), b = TALK.map(([x, mine]) => { const n = 0.32 + x.length * 0.052; return new Card(n, 0.34, (q, w0, h) => { D.round(q, 0, 0, w0, h, 58, mine ? "#d9fdd3" : "#ffffff"); D.text(q, x, w0 / 2, h / 2 + 16, 45, "#101613", { a: "center" }); }, { r: 0.138 }); }); w.add(g, m, ...b); return { w, m, g, b };
  })());
  look(0, 0, fit(6.2, 7.2), 0, 0, 0);
  const off = glide(t, v.start[0] - 1.35, 1.3), on = up(t, v.start[0] - 0.9, 1.7), POS = fit([[-1.5, 0.92], [1.5, 0.74], [-1.45, -0.8], [1.5, -0.98], [0.1, -1.12], [0.2, 1.14]], [[-0.16, 1.08], [0.24, 0.8], [-0.14, -0.42], [0.2, -0.72], [0.36, -1.14], [-0.26, 0.52]]);
  k.b.forEach((c, n) => { const a = up(t, 0.25 + n * 0.28, 1.0), [x, y] = POS[n]; c.put(x * (1 + off * 0.5), y + (1 - a) * -0.3 + Math.sin(t * 0.6 + n * 1.7) * 0.03, [0.2, -0.3, -0.1, 0.3, -0.5, -0.6][n], x * -0.07, fit(0.76, 0.62), 0, Math.sin(t * 0.4 + n) * 0.012).fade(cl(a * 1.5) * (1 - off)); });
  show(k.m, on > 0.001); k.m.put?.(); k.m.position.set(0, fit(0.46, 0.6) + Math.sin(t * 0.9) * 0.018, 0); k.m.scale.setScalar(0.52 * lerp(0.7, 1, on)); k.m.rotation.set(0.1 + Math.sin(t * 0.6) * 0.04, lerp(-2.4, -0.22, on) + Math.sin(t * 0.45) * 0.12, 0);
  k.g.position.set(0, 0.3, -1.6); k.g.scale.setScalar(6.5); k.g.material.opacity = 0.16 + on * 0.16;
  bg({ pine: 1 }); R.render(k.w, cam);
  words("e1", W / 2, fit(438, 836), ["Your customers are", "still in your chats."], t, v.chats[0], v.head[0] - 0.4, fit(104, 96), { center: true }); words("e2", W / 2, fit(438, 836), ["The work is no longer", "<b>on your head.</b>"], t, v.head[0] + 0.1, v.start[0] - 1.3, fit(104, 92), { center: true });
  if (t > v.start[0] - 0.1) { words("e3", W / 2, fit(640, 1010), ["Start with Taskiem"], t, v.start[0] - 0.05, 1e9, fit(118, 100), { center: true }); const u = up(t, v.start[0] + 0.7, 0.9); el("url", "cta", "taskiem.ng", W / 2, fit(828, 1190) + (1 - u) * 24, u, "translateX(-50%)"); }
};

const DIP = { hand: [0.9, 0.5], sale: [0.6, 0], under: [0, 0.4], kinds: [0.4, 0], phones: [0, 0], bulk: [0, 0], kitchen: [0, 0], smarto: [0, 0], boss: [0, 0], night: [0.5, 0.4], wall: [0.4, 0], end: [0.35, 0.9] };
const LEAVES = ["kinds", "phones", "bulk", "smarto"]; // the ground stays, and what stands on it goes softly
window.seek = async (id, t) => {
  used = new Set(); const s = SC[id]; await scene[id](s, t);
  const [a, b] = DIP[id], d = Math.max(a ? 1 - soft(span(t, 0, a)) : 0, b ? soft(span(t, s.dur - b, b - 1 / 30)) : 0); dip.style.opacity = d;
  const o = LEAVES.includes(id) ? 1 - soft(span(t, s.dur - 0.45, 0.45 - 1 / 30)) : 1; small.canvas.style.opacity = o; document.getElementById("ui").style.opacity = o;
  for (const k in pool) if (!used.has(k)) pool[k].style.display = "none";
  small.clearRect(0, 0, W, H); small.drawImage(R.domElement, 0, 0, W, H);
};
/** The film's cover. */
window.cover = async () => {
  if (TALL) K.lift = 0.3;
  await window.seek("sale", SC.sale.v.receipt[0] + 1.75); for (const k in pool) if (k !== "side") pool[k].style.display = "none";
  if (TALL) K.lift = 0;
  head("cv", fit(112, 88), fit(270, 330), fit(122, 124), ["One sale.", "Seven jobs.", "<b>All done.</b>"], 9, 0);
  const e = el("brand", "", window.WORDMARK, fit(118, 94), fit(912, 226), 1); e.firstElementChild.style.cssText = "height:64px;width:auto;display:block";
};
Object.assign(document.getElementById("gl"), { width: W, height: H });
const small = document.getElementById("gl").getContext("2d"); small.imageSmoothingQuality = "medium"; // the 3D is drawn twice as large, and made small here
window.ready = (async () => { start(document.createElement("canvas")); await Promise.all(["500 40px Geologica", "400 40px Inter", "500 40px Inter", "600 40px Inter", "700 40px Inter", "600 40px Caveat"].map((f) => document.fonts.load(f, "Aa₦0—’"))); })();

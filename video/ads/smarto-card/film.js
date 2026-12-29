// The pictures of the film: window.seek(scene, t) and window.cover(name), from timeline.json (render.mjs gives it).
import { THREE, C, KINDS, KIND, D2R, R, start, camera, stage, mat, own, mesh, box, cyl, ball, group, rrect, face, draw, print, font, icon, tile, slot, word, car, palm, bush, house, person, thing, cl, lerp, io, out, soft, back, span, up, pop, px, py } from "./kit.js";

const T = window.TL, SC = Object.fromEntries(T.scenes.map((s) => [s.id, s])), V3 = THREE.Vector3;
const ui = document.querySelector("#ui"), el = (c, h = "") => { const e = document.createElement("div"); e.className = c; e.innerHTML = h; ui.append(e); return e; };
start(document.querySelector("#gl"));
const cam = camera();

// ---- the ground behind everything: deep pine, a soft light in it; again over the phone's top, under the title
const BG = (alpha) => new THREE.ShaderMaterial({
  transparent: alpha, depthTest: false, depthWrite: false, uniforms: { c: { value: new THREE.Vector2(0.5, 0.45) }, n: { value: 0 }, y: { value: 0.715 }, f: { value: 0 } },
  vertexShader: "varying vec2 v;void main(){v=uv;gl_Position=vec4(position.xy,0.,1.);}",
  fragmentShader: `varying vec2 v;uniform vec2 c;uniform float n,y,f;
  float h(vec2 p){return fract(sin(dot(p,vec2(12.99,78.23)))*43758.5);}
  void main(){vec2 d=(v-c)*vec2(.95,1.15);float g=exp(-dot(d,d)*3.2);vec3 a=mix(vec3(.030,.140,.104),vec3(.105,.400,.290),g),b=mix(vec3(.018,.050,.078),vec3(.075,.190,.230),g);
  vec3 q=mix(a,b,n)+(h(gl_FragCoord.xy)-.5)*.008;float o=${alpha ? "smoothstep(y-.030,y+.006,v.y)" : "1."};${alpha ? "if(f>0.)o=f;" : ""}gl_FragColor=vec4(q,o);}`,
});
const quad = (m) => { const s = new THREE.Scene(), q = new THREE.Mesh(new THREE.PlaneGeometry(2, 2), m); q.frustumCulled = false; s.add(q); return s; };
const bgM = BG(false), veilM = BG(true), fadeM = BG(true), bg = quad(bgM), veil = quad(veilM), fade = quad(fadeM);
const ground = (cx, cy, night = 0) => { for (const m of [bgM, veilM, fadeM]) { m.uniforms.c.value.set(cx, cy); m.uniforms.n.value = night; } };

// ---- words over the picture
const headEl = [el("head"), el("head")], stepEl = el("", "<i></i><span></span>"), ruler = document.createElement("canvas").getContext("2d"), sizes = new Map();
stepEl.id = "step";
const plain = (l) => l.replace(/[*]|<.*?>/g, "");
function headSize(h) {
  const k = h.lines.join("|");
  if (!sizes.has(k)) { ruler.font = '800 100px "DM Sans"'; sizes.set(k, Math.min(h.max || (h.lines.length > 1 ? (h.k ? 76 : 92) : 104), (936 / Math.max(...h.lines.map((l) => ruler.measureText(plain(l)).width))) * 102)); }
  return sizes.get(k);
}
function heads(s, t, mid) {
  const on = (s.heads || []).filter((h) => t >= h.a && t < h.b + 0.22);
  headEl.forEach((e, i) => {
    const h = on[i]; e.style.display = h ? "" : "none"; if (!h) return;
    const z = headSize(h), H = (h.k ? 60 : 0) + h.lines.length * z * 1.1, o = 1 - soft(span(t, h.b, 0.22)), key = JSON.stringify(h);
    if (e.dataset.k !== key) { e.dataset.k = key; e.innerHTML = (h.k ? `<div class="k">${h.k}</div>` : "") + h.lines.map((l) => `<div class="l" style="font-size:${z}px">${l.replace(/\*(.+?)\*/g, "<b>$1</b>")}</div>`).join(""); e.classList.toggle("typed", !!h.k); }
    e.style.top = (mid ?? 258) - H / 2 + "px"; e.style.opacity = o;
    [...e.children].forEach((c, j) => { const u = up(t, h.a + (h.a > 0 ? 0.17 : 0.05) + j * 0.09, 0.55); c.style.opacity = cl(u * 1.6); c.style.transform = `translateY(${(1 - u) * 46}px)`; });
  });
}
const pool = {}; let used = new Set();
/** A label in its place over the picture, by name. */
function note(id, cls, html, x, y, o = 1, z = 1) { const e = (pool[id] ||= el(cls)); used.add(id); if (e.dataset.h !== html) { e.dataset.h = html; e.innerHTML = html; } e.style.display = o > 0.01 ? "" : "none"; e.style.opacity = o; e.style.left = x + "px"; e.style.top = y + "px"; e.style.scale = z; e.style.transformOrigin = "50% 100%"; return e; }
const at2 = (v, c = cam) => { const p = v.clone().project(c); return [(p.x * 0.5 + 0.5) * 1080, (0.5 - p.y * 0.5) * 1920]; };

// ---- the phone: a solid body, the real app on its glass
const ph = {}, P = 0.01;
function buildPhone() {
  const s = (ph.s = stage(14, { env: 0.55, key: 2.2, from: [-10, 16, 24] })), w = 390, h = 844, b = 13;
  const shape = rrect((w + 2 * b) * P, (h + 2 * b) * P, 62 * P), g = new THREE.ExtrudeGeometry(shape, { depth: 0.2, bevelEnabled: true, bevelThickness: 0.07, bevelSize: 0.05, bevelSegments: 6, curveSegments: 24 }); g.translate(0, 0, -0.27);
  ph.pivot = new THREE.Group(); ph.in = new THREE.Group(); ph.pivot.add(ph.in); s.add(ph.pivot);
  ph.in.add(mesh(g, own("#20463a", 0.28, { metalness: 0.75 })), mesh(face((w + 2 * b) * P, (h + 2 * b) * P, 61 * P), own("#050a08", 0.12), 0, 0, 0.004));
  for (const [x, y, l] of [[1, 1.6, 0.9], [-1, 2.1, 0.55], [-1, 1.4, 0.55]]) ph.in.add(box(0.07, l, 0.12, 0.03, own("#2c5a4b", 0.3, { metalness: 0.7 }), x * (w / 2 + b + 5) * P, y, -0.13));
  ph.c = document.createElement("canvas"); ph.c.width = 1170; ph.c.height = 2532; ph.x = ph.c.getContext("2d");
  ph.t = new THREE.CanvasTexture(ph.c); ph.t.colorSpace = THREE.SRGBColorSpace; ph.t.anisotropy = 8;
  const scr = new THREE.Mesh(face(w * P, h * P, 50 * P), new THREE.MeshBasicMaterial({ map: ph.t, toneMapped: false })); scr.position.z = 0.012; ph.in.add(scr);
  const shine = new THREE.Mesh(face(w * P, h * P, 50 * P), new THREE.MeshBasicMaterial({ map: draw(3.9, 8.44, (x, W, H) => { const q = x.createLinearGradient(0, H * 0.2, W, H * 0.62); q.addColorStop(0.3, "rgba(255,255,255,0)"); q.addColorStop(0.45, "rgba(255,255,255,.55)"); q.addColorStop(0.52, "rgba(255,255,255,.2)"); q.addColorStop(0.62, "rgba(255,255,255,0)"); x.fillStyle = q; x.fillRect(0, 0, W, H); }, 100), transparent: true, opacity: 0, toneMapped: false, depthWrite: false })); shine.position.z = 0.02; ph.in.add(shine); ph.shine = shine;
  const wall = new THREE.Mesh(new THREE.PlaneGeometry(60, 60), new THREE.ShadowMaterial({ opacity: 0.42, color: "#03140e" })); wall.position.z = -2.2; wall.receiveShadow = true; s.add(wall);
  // far tiles, out of focus, drifting
  ph.far = KINDS.concat(KINDS).map((k, i) => { const m = new THREE.Mesh(new THREE.PlaneGeometry(1, 1), new THREE.MeshBasicMaterial({ transparent: true, depthWrite: false, toneMapped: false, opacity: 0.2, map: draw(2, 2, (x) => { x.filter = "blur(16px)"; x.fillStyle = KIND[k].c; x.beginPath(); x.roundRect(50, 62, 100, 76, 22); x.fill(); }, 100) })); m.position.set([-6.8, 6.6, -6.2, 6.9, -7, 6.3, -6.5, 7.1][i], 5 - i * 2.1, -8); m.scale.setScalar(4.6 + (i % 3)); s.add(m); return m; });
  // the row over it
  const d = (ph.d = stage(8, { env: 0.5, key: 2.3, hemi: 0.9, from: [-5, 12, 18] })); ph.row = {};
  const back = new THREE.Mesh(new THREE.PlaneGeometry(30, 30), new THREE.ShadowMaterial({ opacity: 0.3, color: "#03140e" })); back.position.z = -0.35; back.receiveShadow = true; d.add(back); ph.back = back;
  KINDS.forEach((k, i) => { const x = px(181.5 + i * 239), r = (ph.row[k] = { x, slot: slot(k), wide: tile(k, 0, "wide"), one: tile(k, 0, "slim"), two: tile(k, 1, "slim"), f1: tile(k, 0, "slim"), f2: tile(k, 1, "slim") }); for (const n of ["slot", "wide", "one", "two", "f1", "f2"]) d.add(r[n]); });
  ph.ring = new THREE.Mesh(new THREE.RingGeometry(0.93, 1, 64), new THREE.MeshBasicMaterial({ color: C.coral, transparent: true, toneMapped: false, depthWrite: false })); d.add(ph.ring);
}
const ROWY = py(468);
const track = (c, t) => { if (t <= c[0][0]) return c[0].slice(1); for (let i = 0; i < c.length - 1; i++) if (t < c[i + 1][0]) { const u = io(cl((t - c[i][0]) / Math.max(1e-6, c[i + 1][0] - c[i][0]))); return c[i].slice(1).map((v, j) => lerp(v, c[i + 1][j + 1], u)); } return c.at(-1).slice(1); };
const pics = new Map(), pic = async (f, i) => { const u = `${window.SCREENS}/${f.clip}/${String(Math.min(Math.max(i, 60), f.last)).padStart(5, "0")}.jpg`; if (!pics.has(u)) { const m = new Image(); m.src = u; pics.set(u, m.decode().then(() => m)); if (pics.size > 6) pics.delete(pics.keys().next().value); } return pics.get(u); };
const frameOf = (f, t) => (f.hold ? f.f0 : f.f0 + Math.floor((t - f.a) * T.fps + 1e-3));

async function screen(s, t) {
  const x = ph.x, i = Math.max(0, s.foot.findIndex((f) => t < f.b)), f = t >= s.foot.at(-1).b ? s.foot.at(-1) : s.foot[i], b = s.foot[s.foot.indexOf(f) - 1];
  x.globalAlpha = 1; x.drawImage(await pic(f, frameOf(f, t)), 0, 0, 1170, 2532);
  if (b && t - f.a < 0.24) { const e = b.hold ? b.f0 : b.f0 + Math.round((b.b - b.a) * T.fps) - 1; if (Math.abs(e - f.f0) > 3) { x.globalAlpha = 1 - soft((t - f.a) / 0.24); x.drawImage(await pic(b, e), 0, 0, 1170, 2532); x.globalAlpha = 1; } }
  x.save(); x.scale(3, 3);
  // the rest of the screen, softer
  const [y0, y1, a] = s.focus.length ? track(s.focus, t) : [0, 0, 0];
  if (a > 0.01) { const g = x.createLinearGradient(0, 0, 0, 844), q = (v) => cl(v / 844), c = (o) => `rgba(12,50,38,${0.2 * a * o})`; g.addColorStop(0, c(1)); g.addColorStop(q(y0 - 24), c(1)); g.addColorStop(q(y0), c(0)); g.addColorStop(q(y1), c(0)); g.addColorStop(q(y1 + 24), c(1)); g.addColorStop(1, c(1)); x.fillStyle = g; x.fillRect(0, 0, 390, 844); }
  // the pen
  for (const m of s.marks) {
    if (t < m.a || t > m.b) continue;
    const u = io(span(t, m.a, 0.55)), o = 1 - soft(span(t, m.b - 0.25, 0.25));
    x.globalAlpha = o; x.strokeStyle = C.coral; x.lineCap = x.lineJoin = "round"; x.lineWidth = 3; x.beginPath();
    if (m.style === "line") for (let i = 0; i <= 24 * u; i++) { const v = i / 24, X = m.x - 3 + v * (m.w + 6), Y = m.y + m.h + 1.5 + Math.sin(v * 5) * 1.1; i ? x.lineTo(X, Y) : x.moveTo(X, Y); }
    else { const cx = m.x + m.w / 2, cy = m.y + m.h / 2, rx = m.w / 2 + 10, ry = m.h / 2 + 4.5, n = 64; for (let i = 0; i <= n * u; i++) { const v = i / n, w = -2.2 + v * Math.PI * 2.14, k = 1 + (v - 0.5) * 0.09, e = 0.55, c = Math.cos(w), d = Math.sin(w), X = cx + Math.sign(c) * Math.pow(Math.abs(c), e) * rx * k, Y = cy + Math.sign(d) * Math.pow(Math.abs(d), e) * ry * k; i ? x.lineTo(X, Y) : x.moveTo(X, Y); } }
    x.stroke();
  }
  // a finger
  for (const c of s.taps) { const v = t - c.t; if (v < -0.14 || v > 0.5) continue; const dn = v < 0 ? 1 + v / 0.14 : 1 - soft(cl((v - 0.08) / 0.2)); x.globalAlpha = 0.3 * dn; x.fillStyle = "#0b3527"; x.beginPath(); x.arc(c.x, c.y, 21 - 3 * dn, 0, 7); x.fill(); if (v > 0) { x.globalAlpha = 0.6 * (1 - v / 0.5); x.strokeStyle = C.coral; x.lineWidth = 2.6; x.beginPath(); x.arc(c.x, c.y, 18 + 26 * out(v / 0.5), 0, 7); x.stroke(); } }
  x.restore(); ph.t.needsUpdate = true;
}
const show = (g, v) => (g.visible = v), glow = (g, v, c = "#ffffff") => { g.userData.body.emissive.set(c); g.userData.body.emissiveIntensity = v; };

async function phone(s, t) {
  if (!ph.s) buildPhone();
  ground(0.5, 0.42); await screen(s, t);
  let [z, x, y, cy, rx, ry] = track(s.cam, t), inn = up(t, 0, 0.9), go = soft(span(t, s.dur - 0.4, 0.4));
  let kx = 0, ky = 0; // the glass gives a little under the finger
  for (const c of s.taps) { const v = t - c.t; if (v > -0.12 && v < 0.6) { const w = v < 0 ? 1 + v / 0.12 : Math.exp(-v * 9) * Math.cos(v * 16); kx += ((c.y - y) / 420) * 2.4 * w; ky += ((c.x - 195) / 195) * 2.4 * w; } }
  ph.pivot.position.set((1 - inn) * 5 - go * 0.6, py(cy) - (1 - inn) * 3 + Math.sin(t * 0.9) * 0.03, (1 - inn) * -8 - go * 1.5);
  ph.pivot.rotation.set((rx + Math.sin(t * 0.7) * 0.7 + kx) * D2R, (ry + Math.sin(t * 0.5 + 1) * 1.1 + ky - (1 - inn) * 38 + go * 16) * D2R, ((1 - inn) * 9 + Math.sin(t * 0.6) * 0.25) * D2R);
  ph.pivot.scale.setScalar(z); ph.in.position.set(-(x - 195) * P, -(422 - y) * P, 0);
  ph.shine.material.opacity = cl(Math.abs(ry + (1 - inn) * -38 + go * 16) / 40) * 0.35; ph.shine.material.map.offset.x = ry / 60;
  ph.far.forEach((m, i) => { m.position.x += 0; m.rotation.z = Math.sin(t * 0.2 + i) * 0.4; m.position.y = 5.5 - i * 2.1 + Math.sin(t * 0.35 + i * 1.7) * 0.5; });
  ph.s.updateMatrixWorld(true);
  R.clear(); R.render(bg, cam); R.clearDepth(); R.render(ph.s, cam); R.clearDepth(); R.render(veil, cam); R.clearDepth();
  // the row: what his Smarto holds
  show(ph.ring, false);
  KINDS.forEach((k, i) => {
    const r = ph.row[k], h1 = s.have[k] ?? 1e6, h2 = s.have2 ? s.have2[k] : 1e6, enter = pop(t, 0.12 + i * 0.07, 0.6), has1 = t >= h1, has2 = t >= h2, L = s.lit && s.lit.k === k && t >= s.lit.a ? s.lit : null, pr = s.pair && s.pair.k === k ? up(t, s.pair.a, 0.5) * (1 - (s.lit ? up(t, s.lit.a, 0.4) : 0)) : 0;
    const other = (s.lit && s.lit.k !== k && t >= s.lit.a ? up(t, s.lit.a, 0.5) : s.pair && s.pair.k !== k ? up(t, s.pair.a, 0.5) : 0) * (1 - go), drop = other * 0.12;
    const fl = s.fly.find((f) => f.k === k && t >= f.t - 0.02 && t < f.t + f.dur + 0.55), gone = fl && !fl.up;
    const put = (g, on, y, e = 1) => { show(g, on); if (!on) return; g.position.set(r.x, ROWY + y - drop, (1 - e) * 2 + pr * 0.45); g.rotation.set((1 - e) * -1.4 + Math.sin(t * 1.1 + i) * 0.02, Math.sin(t * 0.8 + i * 1.3) * 0.06 + pr * Math.sin(t * 5 + (g === r.two ? Math.PI : 0)) * 0.22, 0); g.scale.setScalar(Math.max(0.001, enter * e * (1 + pr * 0.13 * (1 + Math.sin(t * 5 + (g === r.two ? Math.PI : 0)))))); };
    put(r.slot, !has1, 0); r.slot.position.z = -0.1;
    const split = has2 ? up(t, h2, 0.45) : 0, just = has1 ? cl((t - h1) / 0.35) : 0;
    put(r.wide, has1 && split < 0.35, 0, h1 > 0 ? 1 + 0.14 * Math.sin(just * Math.PI) * (just < 1) : 1); r.wide.scale.y *= 1 - split;
    put(r.one, has1 && split >= 0.35, 0.34); put(r.two, has2 && split >= 0.35, -0.34, back(cl((t - h2) / 0.45)));
    for (const g of [r.wide, r.one, r.two]) { const me = L && (g === r.two ? L.two : !L.two); glow(g, me ? 0.16 * (1 - go) : 0, "#fff3c8"); const o = 1 - other * 0.62 - (L && !me && has2 ? 0.55 * up(t, L.a, 0.4) : 0); g.userData.body.color.set(KIND[k].c).multiplyScalar(o); g.userData.print.opacity = 0.35 + 0.65 * o; if (me) g.position.z += 0.5 * up(t, L.a, 0.4); }
    // a part on its way: into the words it is used in, or up from what she put in
    show(r.f1, false); show(r.f2, false);
    if (fl) {
      const g = fl.two ? r.f2 : r.f1, u = cl((t - fl.t) / fl.dur), home = new V3(r.x, ROWY + (s.have2 && has2 ? (fl.two ? -0.34 : 0.34) : 0), 0.5), away = ph.in.localToWorld(new V3((fl.x - 195) * P, (422 - fl.y) * P, 0.1));
      const a = fl.up ? away : home, b = fl.up ? home : away, e = io(u), p = a.clone().lerp(b, e), arc = Math.sin(e * Math.PI);
      p.z += arc * 7; p.x += arc * (r.x > 0 ? -0.9 : 0.9); p.y += arc * 0.5;
      g.position.copy(p); g.rotation.set(arc * -0.5, e * Math.PI * 2 * (r.x > 0 ? -1 : 1), arc * 0.16); g.scale.setScalar(Math.max(0.001, fl.up ? lerp(0.2, 1, up(u, 0, 0.35)) * (1 + arc * 0.75) : lerp(1, 0.86, e) * (1 + arc * 0.75) * (1 - soft(cl((t - fl.t - fl.dur) / 0.16))))); show(g, u < 1 || (!fl.up && t < fl.t + fl.dur + 0.16)); glow(g, 0.1, "#fff3c8"); ph.back.visible = arc < 0.05;
      const w = cl((t - fl.t - fl.dur) / 0.5); if (w > 0 && w < 1) { show(ph.ring, true); ph.ring.position.copy(fl.up ? new V3(r.x, ROWY, 0.3) : away.clone().setZ(away.z + 0.15)); ph.ring.scale.set(1.2 + 1.5 * out(w), 0.45 + 0.8 * out(w), 1); ph.ring.material.opacity = 0.5 * (1 - w); ph.ring.material.color.set(fl.up ? C.lime : C.coral); }
      if (gone && u < 1) { const h = has2 && split >= 0.35 ? (fl.two ? r.two : r.one) : r.wide; h.scale.multiplyScalar(0.001 + (u < 0.04 ? 1 : 0)); } else if (gone) { const h = has2 && split >= 0.35 ? (fl.two ? r.two : r.one) : r.wide; h.scale.multiplyScalar(Math.max(0.001, back(cl((t - fl.t - fl.dur) / 0.5)))); }
    } else if (i === 0) ph.back.visible = true;
    for (const g of [r.slot, r.wide, r.one, r.two]) g.position.y += go * 0; 
  });
  R.render(ph.d, cam);
  stepEl.style.display = ""; stepEl.children[0].textContent = s.step[0]; stepEl.children[1].textContent = s.step[1]; stepEl.style.opacity = up(t, 0.05, 0.4) * (1 - go);
  heads(s, t);
}

// ---- the little world: a guest house at the end of a busy road
const W = {};
function world() {
  const s = (W.s = stage(17, { env: 0.4, key: 2.7, hemi: 0.7, from: [-14, 22, 16] })), g = (W.g = new THREE.Group()); s.add(g);
  g.add(box(13, 1.2, 40, 0.7, "#2f8a5e", 0, -0.62, -6), box(12.2, 0.6, 39.2, 0.3, "#1c5a42", 0, -1.4, -6));
  g.add(box(4.8, 0.06, 33, 0.02, "#46544e", 0, 0, -1.8), box(0.5, 0.12, 33, 0.05, "#e3d6b4", -2.62, 0.02, -1.8), box(0.5, 0.12, 33, 0.05, "#e3d6b4", 2.62, 0.02, -1.8));
  for (let i = 0; i < 15; i++) g.add(box(0.13, 0.02, 1.0, 0.01, "#f4ecd2", 0, 0.045, 13.4 - i * 2.2));
  W.h1 = house("Ade’s Guest House"); W.h1.position.set(0, 0, -19.4); g.add(W.h1);
  g.add(box(6.6, 0.1, 5, 0.04, "#d9c79c", 0, 0.0, -16.6));
  W.h2 = house("Ade’s, Oshodi", { wall: "#cfe3f2", roof: "#2f6f8f", door: "#c8583a" }); g.add(W.h2);
  const r = [[-4.7, 6.4], [5.1, 3.4], [-4.9, 2.4], [4.9, -1], [-4.6, -5.6], [4.7, -9], [-5, -13.5], [5, -15.5], [-5.2, -20], [5.2, -21]];
  W.palms = r.map(([x, z], i) => { const p = palm(3 + (i % 3) * 0.6, i * 1.7); p.position.set(x, 0, z); g.add(p); return p; });
  r.forEach(([x, z], i) => { const b = bush(0.7 + (i % 3) * 0.2, i % 2 ? "#4aa56c" : "#37935c"); b.position.set(x * 0.86 + (x > 0 ? 0.5 : -0.5), 0, z - 2.1); g.add(b); });
  const cs = ["#e9e4d6", "#d9553c", "#4f86c6", "#f2f0e8", "#7a8f88", "#b0503a", "#d8d2c2"];
  W.cars = []; for (let i = 0; i < 14; i++) { const lane = i % 2 ? 1 : -1, n = i >> 1, bus = i === 3 || i === 8, c = car(bus ? "#f5b82e" : cs[(i * 3) % 7], { bus }); c.position.set(lane * 1.18, 0.02, 9.4 - n * 3.75 - (lane > 0 ? 1.5 : 0)); g.add(c); W.cars.push(c); }
  W.ade = car("#c8f169"); W.ade.position.set(-1.18, 0.02, 9.4); g.remove(W.cars[0]); g.add(W.ade); W.cars[0] = W.ade;
  const pole = new THREE.Group(); pole.add(cyl(0.08, 0.1, 3.2, "#33423c", 0, 1.6, 0), box(0.5, 1.2, 0.36, 0.12, "#22302b", 0, 3.4, 0)); W.red = own("#ff4a36", 0.4, { emissive: "#ff3b28", emissiveIntensity: 1.6 }); pole.add(ball(0.17, W.red, 0, 3.72, 0.16), ball(0.17, "#4b4a22", 0, 3.38, 0.16), ball(0.17, "#1f4a2f", 0, 3.04, 0.16)); pole.position.set(3.1, 0, -11.6); g.add(pole); W.pole = pole;
  // a clock beside the road
  const k = (W.clock = new THREE.Group()), rim = cyl(1.75, 1.75, 0.4, own(C.coral, 0.4), 0, 0, 0, 64), f = cyl(1.5, 1.5, 0.42, "#fffaf0", 0, 0, 0.02, 64); rim.rotation.x = f.rotation.x = Math.PI / 2; k.add(rim, f);
  for (let i = 0; i < 12; i++) { const q = box(0.09, i % 3 ? 0.18 : 0.34, 0.05, 0.02, "#0b3527", Math.sin((i * Math.PI) / 6) * 1.24, Math.cos((i * Math.PI) / 6) * 1.24, 0.25); q.rotation.z = (-i * Math.PI) / 6; k.add(q); }
  W.hh = group(box(0.16, 0.85, 0.08, 0.04, "#0b3527", 0, 0.36, 0.28)); W.mh = group(box(0.11, 1.2, 0.08, 0.04, C.coral, 0, 0.52, 0.34)); k.add(W.hh, W.mh, cyl(0.12, 0.12, 0.7, "#0b3527", 0, 0, 0.05).rotateX(Math.PI / 2)); g.add(k);
  W.guests = [["#d9553c", "#4f86c6"], ["#aebdf5", "#c8583a"], ["#f7bd52", "#1f7a55"], ["#8fdcb6", "#6b4a12"]].map(([c, b], i) => { const p = person(c, { bag: b, hat: i === 1 ? "wrap" : i === 2 ? "cap" : "", hatC: i === 1 ? "#d9553c" : "#fdf6e6", skin: ["#7a4a2c", "#8c5a38", "#5e3820", "#9a6642"][i] }); g.add(p); return p; });
  W.ts = stage(13); W.tiles = KINDS.map((k) => { const x = tile(k, 1, "big"); W.ts.add(x); return x; });
  W.cam = camera(); W.cam.fov = 26; W.cam.updateProjectionMatrix();
}
const pose = (c, a, b, u) => { const L = (i) => a[i].map((v, j) => lerp(v, b[i][j], u)); c.position.set(...L(0)); c.lookAt(...L(1)); c.updateMatrixWorld(); };
const NEAR = [[2.2, 7.2, 4.5], [0, 4.6, -19.4]], ROAD = [[4.6, 17.5, 38], [-0.1, 4.4, 1.2]], DUSK = [[-3.4, 7.2, 9.5], [0, 4.0, -18.2]], TWOH = [[0.5, 8.5, 22], [0, 6.4, -18.4]];
function light(n) { const { key, hemi } = W.s.userData; key.intensity = lerp(2.7, 0.75, n); key.color.set(n ? "#ffb27a" : "#fff0d2"); if (n < 1 && n > 0) key.color.lerpColors(new THREE.Color("#fff0d2"), new THREE.Color("#ff9a62"), n); hemi.intensity = lerp(0.7, 0.55, n); hemi.color.set("#e8fff2").lerp(new THREE.Color("#8fb0ff"), n); W.s.environmentIntensity = lerp(0.4, 0.2, n); W.h1.userData.lit(n); W.h2.userData.lit(n); }
function little(t, o) {
  if (!W.s) world();
  W.palms.forEach((p, i) => (p.userData.top.rotation.z = Math.sin(t * 1.2 + i) * 0.05)); show(W.h2, !!o.two); show(W.clock, false); W.guests.forEach((g) => show(g, false)); W.tiles.forEach((g) => show(g, false)); W.cars.forEach((c, i) => show(c, !!o.cars)); show(W.pole, !o.two);
}
const finish3d = (s, c = cam) => { R.clear(); R.render(bg, c); R.clearDepth(); R.render(s, c); };

const scene = {
  phone,
  road(s, t) {
    little(t, { cars: 1 }); ground(0.5, 0.42); light(0); W.h1.position.set(0, 0, -19.4); W.h1.scale.setScalar(1);
    const u = io(span(t, s.at[1] - 0.9, 2.2)); const v = soft(span(t, 0, s.at[1])); pose(W.cam, [[lerp(-5.5, 2.2, v), lerp(5.4, 7.2, v), lerp(-1.5, 4.5, v)], [0, lerp(5.0, 4.6, v), -19.4]], ROAD, u); W.cam.position.x += Math.sin(t * 0.25) * 0.5 * u; W.cam.updateMatrixWorld();
    W.cars.forEach((c, i) => { c.position.z = 9.4 - (i >> 1) * 3.75 - (i % 2 ? 1.5 : 0) - Math.max(0, Math.sin(t * 0.9 - (i >> 1) * 0.5 + 2)) * 0.25; c.rotation.x = Math.sin(t * 9 + i) * 0.002; });
    const q = pop(t, s.at[2] - 0.1, 0.8); show(W.clock, q > 0); W.clock.position.set(3.0, 3.7 + Math.sin(t * 1.4) * 0.08, 12.2); W.clock.scale.setScalar(Math.max(0.001, q * 0.72)); W.clock.lookAt(W.cam.position); const h = lerp(3.4, 6, io(span(t, s.at[2], 1.6))); W.hh.rotation.z = (-h * Math.PI) / 6; W.mh.rotation.z = -h * Math.PI * 2;
    finish3d(W.s, W.cam);
    const [x, y] = at2(new V3(W.ade.position.x, 1.6, W.ade.position.z), W.cam), p = pop(t, s.at[1] + 0.5, 0.6); note("ade", "pin", "Ade", x, y - 14, cl(p * 2), Math.max(0.01, p)); heads(s, t);
  },
  dusk(s, t) {
    little(t, {}); const n = 0.82 + 0.18 * soft(span(t, 0, 2)); ground(0.5, 0.36, 1); light(n); W.h1.position.set(0, 0, -19.4); W.h1.scale.setScalar(1); show(W.ade, true); W.ade.position.set(3.9, 0.02, -13.6); W.ade.rotation.y = 0.5;
    pose(W.cam, DUSK, [[2.2, 5.8, 5.6], [0, 3.7, -18.4]], soft(span(t, 0, s.dur)));
    W.guests.forEach((g, i) => { show(g, true); const u = soft(span(t, 0.1 + i * 0.25, 2.8)); g.position.set([-1.7, -0.6, 0.7, 1.8][i] * lerp(1.3, 1, u), 0.05 + Math.abs(Math.sin(u * 14 + i)) * 0.14 * (u < 1) + (u === 1 ? Math.max(0, Math.sin(t * 5 + i * 1.6)) * 0.06 : 0), lerp(-7.5, -15.2 + (i % 2) * 0.7, u)); g.rotation.y = lerp(Math.PI, i < 2 ? 0.25 : -0.25, soft(span(t, 2.5 + i * 0.2, 0.7))); g.scale.setScalar(0.8); });
    finish3d(W.s, W.cam); W.ade.rotation.y = 0;
    ["Money", "Airtime", "Rice", "Invoice"].forEach((x, i) => { const p = pop(t, s.at[0] + 0.3 + i * 0.3, 0.5); note("tick" + i, "pin tick", `<span style="color:#1f7a55">✓</span> ${x}`, 300 + (i % 2) * 480, 1640 + (i >> 1) * 112, cl(p * 2), Math.max(0.01, p)); }); heads(s, t);
  },
  houses(s, t) {
    little(t, { two: 1 }); ground(0.5, 0.42); light(0); const u = io(span(t, s.at[0] - 0.7, 1.6)); W.h1.position.set(lerp(0, -3.05, u), 0, -19.4); W.h1.scale.setScalar(lerp(1, 0.94, u)); const q = pop(t, s.at[0], 1.1); show(W.h2, q > 0); W.h2.position.set(3.05, -0.1, -18.7); W.h2.scale.set(0.94, Math.max(0.001, 0.94 * q), 0.94);
    pose(W.cam, [[2.5, 6.5, 8], [0, 3, -19.4]], TWOH, u); W.cam.position.x += Math.sin(t * 0.3) * 0.6; W.cam.updateMatrixWorld();
    const same = io(span(t, s.voice.at(-1)[1] + 0.2, 1.4));
    finish3d(W.s, W.cam); const from = at2(new V3(3.05, 4, -18), W.cam);
    W.tiles.forEach((g, i) => {
      const e = pop(t, s.at[i + 1], 0.75), u = cl(e); show(g, e > 0); if (e <= 0) return;
      const home = new V3((i % 2 ? 1 : -1) * 2.0, py(520 + (i >> 1) * 250), 0);
      g.position.set(px(from[0]), py(from[1]), -4).lerp(home, u); g.position.z += Math.sin(u * Math.PI) * 5; g.position.y += Math.sin(t * 1.3 + i) * 0.06;
      g.rotation.set(0, (1 - u) * 6 + Math.sin(t * 0.9 + i) * 0.08, 0); g.scale.setScalar(Math.max(0.001, e * 0.9));
      if (same > 0) { g.position.lerp(new V3(0, py(690) + i * 0.12, i * 0.6), same); g.rotation.z = same * (i - 1.5) * 0.13; g.scale.multiplyScalar(1 + same * 0.45); }
    });
    R.clearDepth(); R.render(W.ts, cam); const p = pop(t, s.voice.at(-1)[1] + 1.2, 0.6); note("same", "pin", "Ade", 540, 470, cl(p * 2), Math.max(0.01, p) * 1.3); heads(s, t);
  },
  needs(s, t) {
    if (!N.s) needs(); ground(0.5, 0.45); const go = soft(span(t, s.at[0] - 0.8, 0.8));
    N.ade.position.set(-2.3, lerp(-3.4, 0.0, go) - (1 - up(t, 0.1, 0.8)) * 10, 0); N.bisi.position.set(2.3, lerp(-3.4, 0.0, go) - (1 - up(t, 0.35, 0.8)) * 10, 0); for (const [p, r] of [[N.ade, 0.42], [N.bisi, -0.42]]) { p.rotation.y = r + Math.sin(t * 1.3 + r) * 0.06; p.scale.setScalar(lerp(2.9, 1.5, go)); p.userData.arm.rotation.z = 0.28; }
    N.dots.forEach((d, i) => { const w = (t * 1.5 + i * 0.2) % 1; d.position.set(lerp(-1.1, 1.1, i / 4), lerp(2.0, 2.7, go) + Math.sin(i / 4 * Math.PI) * 0.45, 0.6); d.scale.setScalar((0.55 + 0.6 * Math.max(0, Math.sin(w * Math.PI))) * up(t, 0.8 + i * 0.06) * lerp(1, 0.6, go)); });
    N.things.forEach((g, i) => { const e = pop(t, s.at[i], 0.75), x = i % 2 ? 2.45 : -2.45, y = i < 2 ? -3.3 : -7.2; g.position.set(x, y, 0); g.scale.setScalar(Math.max(0.001, e)); show(g, e > 0); g.userData.t.rotation.y = Math.sin(t * 0.8 + i) * 0.28 + (1 - cl(span(t, s.at[i], 1))) * 4; });
    finish3d(N.s);
    note("nA", "pin", "Ade", px2(-2.3), lerp(560, 545, go), up(t, 0.5)); note("nB", "pin", "Bisi", px2(2.3), lerp(540, 535, go), up(t, 0.8));
    [["Money", "for groceries"], ["Airtime", ""], ["Rice", "for the guests"], ["Her invoice", "to pay her"]].forEach(([a, b], i) => note("need" + i, "lab", a + (b ? `<small>${b}</small>` : ""), i % 2 ? 785 : 295, i < 2 ? 1330 : 1722, up(t, s.at[i] + 0.15))); heads(s, t);
  },
  scatter(s, t) {
    if (!B.s) bubbles(); ground(0.5, 0.45); const f = s.lose;
    B.all.forEach((g, i) => { const q = g.userData, e = q.key != null ? pop(t, s.at[q.key], 0.8) : up(t, 0.1 + i * 0.05, 1); show(g, e > 0.01); const l = io(span(t, f + (i % 5) * 0.07, 1.25)), a = l * 5 + i;
      g.position.set(q.x + Math.sin(t * 0.6 + i * 1.7) * 0.18, q.y + Math.sin(t * 0.8 + i) * 0.16, q.z - (1 - Math.min(1, e)) * (q.key != null ? 9 : 5)); if (l > 0) { g.position.lerp(new V3(0, -1.2, 1), l); g.position.x += Math.sin(a) * Math.sin(l * Math.PI) * 3; g.position.y += Math.cos(a) * Math.sin(l * Math.PI) * 2; }
      g.rotation.set(Math.sin(t * 0.7 + i) * 0.08, Math.sin(t * 0.5 + i * 2) * 0.16 + l * 6, q.r + l * 2); g.scale.setScalar(Math.max(0.001, Math.min(1.1, e) * q.s * (1 - l * 0.97))); });
    const n = pop(t, f + 1.15, 0.8); show(B.ade, n > 0); B.ade.scale.setScalar(Math.max(0.001, n)); B.ade.rotation.y = (1 - cl(span(t, f + 1.1, 1.1))) * 5 + Math.sin(t) * 0.18; B.ade.rotation.x = Math.sin(t * 0.8) * 0.06;
    finish3d(B.s); heads(s, t);
  },
  reveal(s, t) {
    if (!K.s) book(); ground(0.5, 0.5); const a = s.at[0];
    letters(t, a, py(640), 1); const o = pop(t, a + 0.45, 1.1), r = [0, 1, 2, 3].map((i) => pop(t, a + 1.1 + i * 0.16, 0.7)); setBook(t, io(span(t, a + 0.75, 0.9)), r, { y: py(1330), s: 0.92 * Math.max(0.001, up(t, 0.1, 0.8)), ry: lerp(-0.7, 0, up(t, 0.1, 1.6)) });
    finish3d(K.s); heads(s, t);
  },
  remember(s, t) {
    if (!K.s) book(); ground(0.5, 0.5); show(K.word, false); setBook(t, io(span(t, 0.5, 1.0)), s.at.map((x) => pop(t, x, 0.7)), { y: py(1180), s: 1.02 * up(t, 0, 0.7), ry: lerp(-0.6, 0, up(t, 0, 1.8)) }); finish3d(K.s); heads(s, t);
  },
  which(s, t) {
    if (!Q.s) which(); ground(0.5, 0.45); const a = s.at[0];
    Q.pairs.forEach(([l, r], i) => { [l, r].forEach((g, j) => { const e = pop(t, 0.1 + i * 0.12 + j * 0.06, 0.8), w = Math.sin(t * 2.6 + i * 0.4 + j * Math.PI); g.position.set((j ? 1 : -1) * 3.0, 3.6 - i * 2.9, w * 0.5 * (t > a - 1 ? 1 : 0.3)); g.rotation.set(0.04, (j ? -0.22 : 0.22) + w * 0.14 + (1 - Math.min(1, e)) * 4, 0); g.scale.setScalar(Math.max(0.001, e * (0.92 + 0.05 * w))); glow(g, Math.max(0, w) * 0.12, "#fff3c8"); }); });
    const q = pop(t, a, 0.7); show(Q.q, q > 0); Q.q.scale.setScalar(Math.max(0.001, q)); Q.q.position.set(0, py(1250), 3.2); Q.q.rotation.y = Math.sin(t * 1.8) * 0.5 + (1 - cl(span(t, a, 0.9))) * 5; finish3d(Q.s); heads(s, t);
  },
  recap(s, t) {
    const r = (RC[s.id] ||= recap(s)); ground(0.5, 0.45);
    r.rows.forEach((g, i) => { const c = s.cards[i], u = back(span(t, c.t, 0.75)); show(g, t > c.t); g.rotation.set((1 - Math.min(1, u)) * -1.9 + Math.sin(t * 0.9 + i) * 0.012, Math.sin(t * 0.6 + i * 0.8) * 0.045, 0); g.position.set(0, py(560 + i * 236) + (1 - Math.min(1, u)) * 0.8, (1 - Math.min(1, u)) * 3 + Math.sin(t * 0.7 + i) * 0.05); });
    finish3d(r.s); heads(s, t);
  },
  end(s, t) {
    if (!K.s) book(); ground(0.5, 0.62); K.book.visible = false; letters(t, 0.1, py(640), 0.98);
    ring(t, 0.35, 580); finish3d(K.s);
    const [a, b] = s.at, u = up(t, a), v = up(t, b - 0.05); const e = note("big", "big", s.lines.join("<br>"), 0, 1010 + (1 - u) * 50, u); e.style.fontSize = "92px"; const c = note("cta", "cta", "<span>Start with Taskiem</span><p>taskiem.ng</p>", 0, 1290 + (1 - v) * 50, v); note("wm", "cta wm", window.WORDMARK, 0, 1610, up(t, b + 0.4));
  },
};
const px2 = (x) => 540 + x * 100;
// the room of each
const N = {}, B = {}, K = {}, Q = {}, RC = {};
const wallOf = (s, z = -2.5, o = 0.4) => { const w = new THREE.Mesh(new THREE.PlaneGeometry(80, 80), new THREE.ShadowMaterial({ opacity: o, color: "#03140e" })); w.position.z = z; w.receiveShadow = true; s.add(w); };
function needs() {
  N.s = stage(13); wallOf(N.s); N.ade = person("#4f86c6", { hat: "cap", hatC: "#fdf6e6" }); N.bisi = person("#d9553c", { hat: "wrap", apron: 1, skin: "#8c5a38" }); N.s.add(N.ade, N.bisi);
  N.dots = [0, 1, 2, 3, 4].map(() => { const b = ball(0.15, own(C.lime, 0.4)); N.s.add(b); return b; });
  N.things = Object.values(thing).map((f) => { const g = new THREE.Group(), t = f(), base = cyl(1.75, 1.85, 0.3, "#1f6a4c", 0, -0.2, 0, 64), top = cyl(1.68, 1.68, 0.06, "#2f8a5e", 0, -0.04, 0, 64); g.add(base, top, t); g.rotation.x = 0.32; g.userData.t = t; N.s.add(g); return g; }); N.things[0].userData.t.scale.setScalar(0.98);
}
function bubbles() {
  B.s = stage(13); wallOf(B.s, -5, 0.3); B.all = [];
  const add = (txt, sub, mine, w, h, o) => { const g = new THREE.Group(), c = mine ? "#d6f5c4" : "#fdf8ec"; g.add(box(w, h, 0.34, 0.32, own(c, 0.55)), box(0.5, 0.5, 0.3, 0.08, own(c, 0.55), (mine ? 1 : -1) * (w / 2 - 0.35), -h / 2 + 0.12, 0)); g.children[1].rotation.z = Math.PI / 4;
    const p = print(w, h, (x, W, H) => { font(x, 700, o.key != null ? 44 : 36, "#0b3527"); const L = txt.split("|"); L.forEach((l, i) => x.fillText(l, 34, H / 2 + (i - (L.length - 1) / 2) * 52 - (sub ? 18 : 0))); if (sub) { font(x, 500, 27, "#5c7a6c"); x.fillText(sub, 34, H - 34); } }, { scale: 180 }); p.position.z = 0.176; g.add(p); g.userData = o; B.s.add(g); B.all.push(g); };
  add("GTBank|0123455432", "chat, in March", 0, 4.9, 2.3, { key: 0, x: -2.1, y: 3.0, z: 1.8, r: 0.05, s: 1.06 }); add("12 Allen Avenue,|Ikeja", "another chat, in June", 1, 5.2, 2.3, { key: 1, x: 1.9, y: -0.6, z: 2, r: -0.05, s: 1.06 }); add("His email … ?", "", 0, 4.6, 1.5, { key: 2, x: -1.6, y: -4.1, z: 2.2, r: 0.04, s: 1.1 });
  [["Good morning", 0, 3.4, 3.4, 4.6], ["Which bank again?", 1, 4.2, -2.6, 0.9], ["Scroll up, it’s there", 0, 4.6, 3.2, 1.7], ["Please, resend it", 1, 4.1, -3.6, -1.7], ["Ok, thank you", 0, 3.4, 3.6, -3.3], ["I sent it last month", 1, 4.6, 2.4, -6.2], ["No, the other one", 0, 4.2, -3.2, -6.9]].forEach(([x, m, w, X, Y], i) => add(x, "", m, w, 1.05, { x: X, y: Y, z: -3 - (i % 3), r: (i % 2 ? 1 : -1) * 0.07, s: 0.86 }));
  const g = (B.ade = new THREE.Group()), p = print(6.4, 2.7, (x, W, H) => { font(x, 800, 150, "#0b3527", "center"); x.fillText("Ade", W / 2, H / 2 + 8); }); p.position.z = 0.29; g.add(box(6.4, 2.7, 0.56, 0.5, own(C.lime, 0.4)), p); g.position.set(0, -1.2, 1.5); B.s.add(g);
}
function book() {
  K.s = stage(13); wallOf(K.s, -4.5, 0.35); K.word = word("Smarto", 1, C.cream, 0.7); K.fit = 9.3 / K.word.userData.w; K.s.remove(K.word); K.word = word("Smarto", K.fit, C.cream, 0.8); K.s.add(K.word);
  const g = (K.book = new THREE.Group()), w = 9.0, h = 7.0; g.add(box(w + 0.3, h + 0.3, 0.34, 0.3, own(C.lime, 0.45), 0, 0, -0.42)); for (let i = 0; i < 3; i++) g.add(box(w - i * 0.03, h - i * 0.03, 0.09, 0.04, i % 2 ? "#f1e6cb" : "#fdf6e6", 0, 0, -0.22 + i * 0.09));
  const p = print(w, h, (x, W, H) => { font(x, 800, 78, "#0b3527"); x.fillText("Ade", 52, 74); font(x, 700, 34, "#5c7a6c", "right"); x.fillText("@ade", W - 52, 80); x.fillStyle = "#d8c9a4"; x.fillRect(48, 126, W - 96, 3); }); p.position.z = 0.01; g.add(p); K.page = p; K.anyone = print(w, h, (x, W, H) => { font(x, 800, 66, "#0b3527"); x.fillText("Your customer", 52, 74); x.fillStyle = "#d8c9a4"; x.fillRect(48, 126, W - 96, 3); }); K.anyone.position.z = 0.01; K.anyone.visible = false; g.add(K.anyone); K.more = KINDS.map((k) => { const m = tile(k, 1, "big"); m.visible = false; g.add(m); return m; });
  const c = (K.cover = new THREE.Group()), cb = group(box(w + 0.3, h + 0.3, 0.26, 0.12, own(C.lime, 0.45), 0, -(h + 0.3) / 2, 0.1)), cp = print(w, h, (x, W, H) => { font(x, 900, 178, "#0b3527", "center"); x.fillText("Smarto", W / 2, H / 2 - 24); font(x, 600, 42, "#2f6a45", "center"); x.fillText("one name, everything on it", W / 2, H / 2 + 96); x.strokeStyle = "#0b352733"; x.lineWidth = 4; x.beginPath(); x.roundRect(28, 28, W - 56, H - 56, 34); x.stroke(); }); cp.position.set(0, -(h + 0.3) / 2, 0.236); cb.add(cp); c.add(cb); c.position.set(0, (h + 0.3) / 2, 0.05); g.add(c);
  for (const x of [-2.6, 2.6]) { const r = cyl(0.16, 0.16, 0.9, own("#fdf6e6", 0.35), x, (h + 0.3) / 2, -0.06); r.rotation.z = Math.PI / 2; g.add(r); }
  K.tiles = KINDS.map((k) => { const x = tile(k, 0, "big"); g.add(x); return x; }); K.s.add(g);
  K.ring = KINDS.map((k) => { const x = tile(k, 0, "big"); K.s.add(x); return x; });
}
function setBook(t, open, rise, o) {
  K.book.visible = true; K.ring.forEach((g) => show(g, false)); K.book.position.set(0, o.y, 0); K.book.scale.setScalar(Math.max(0.001, o.s)); K.book.rotation.set(-0.16 + Math.sin(t * 0.7) * 0.02, o.ry + Math.sin(t * 0.55) * 0.07, 0); K.cover.rotation.x = -open * 4.45; K.cover.visible = true;
  K.tiles.forEach((g, i) => { const e = rise[i]; show(g, e > 0.01); g.position.set((i % 2 ? 1 : -1) * 2.08, 0.62 - (i >> 1) * 2.68, 0.25 + e * 0.35 + Math.sin(t * 1.4 + i * 1.3) * 0.08); g.rotation.set((1 - Math.min(1, e)) * -1.5, Math.sin(t * 0.9 + i) * 0.05, 0); g.scale.setScalar(Math.max(0.001, e)); });
}
function letters(t, a, y, k) { show(K.word, true); K.word.position.set(0, y, 0); K.word.scale.setScalar(k); K.word.children.forEach((l, i) => { const e = pop(t, a + i * 0.07, 0.8); show(l, e > 0.01); l.position.y = (1 - Math.min(1, e)) * 3 + Math.sin(t * 1.5 + i * 0.7) * 0.05; l.rotation.set((1 - Math.min(1, e)) * -2, Math.sin(t * 0.8 + i * 0.5) * 0.14, 0); l.scale.setScalar(Math.max(0.001, e)); }); }
function ring(t, a, y, r = 4.7, s = 0.46) { K.ring.forEach((g, i) => { const e = pop(t, a + i * 0.12, 0.9), w = (i * Math.PI) / 2 + 0.6 + t * 0.42; show(g, e > 0.01); g.position.set(Math.cos(w) * r * Math.min(1, e), py(y) + 0.75 + Math.sin(w) * 2.9 * Math.min(1, e), Math.sin(w) * -2.6 - 0.6); g.rotation.set(0.05, -Math.cos(w) * 0.5, Math.sin(t + i) * 0.05); g.scale.setScalar(Math.max(0.001, e * s)); }); }
function which() { Q.s = stage(13); wallOf(Q.s, -3); Q.pairs = KINDS.map((k) => [0, 1].map((n) => { const g = tile(k, n, "big"); Q.s.add(g); return g; })); Q.q = word("?", 4.4, C.coral, 0.9); Q.q.children[0].position.y = -1.5; Q.s.add(Q.q); }
function recap(s) {
  const r = { s: stage(13) }; wallOf(r.s, -2); r.rows = s.cards.map((c, i) => { const g = new THREE.Group(), col = [C.lime, ...KINDS.map((k) => KIND[k].c)][i] || C.sand; g.add(box(9.36, 2.05, 0.3, 0.3, own("#fdf6e6", 0.6)), box(0.5, 2.05, 0.34, 0.2, own(col, 0.5), -4.5, 0, 0));
    const p = print(9.36, 2.05, (x, W, H) => { font(x, 700, 34, "#4a7560"); x.fillText(c.a, 64, 56); const parts = c.p.split(/<u>|<\/u>/); let z = 54; const wide = () => { x.font = `700 ${z}px "DM Sans"`; return parts.reduce((n, q) => n + x.measureText(q).width, 0); }; while (wide() > W - 120) z--; let X = 64; parts.forEach((q, j) => { x.font = `700 ${z}px "DM Sans"`; const w = x.measureText(q).width; if (j % 2) { x.fillStyle = "#c8f169"; x.beginPath(); x.roundRect(X - 8, 132 - z * 0.62, w + 16, z * 1.24, 14); x.fill(); } font(x, 700, z, "#0b3527"); x.fillText(q, X, 132); X += w; }); }, { scale: 180 }); p.position.z = 0.156; g.add(p); r.s.add(g); return g; });
  return r;
}

window.ready = document.fonts.load('800 40px "DM Sans"', "Smarto₦•").then(() => document.fonts.ready);
window.seek = async (id, t) => {
  const s = SC[id]; used = new Set(); stepEl.style.display = "none"; headEl.forEach((e) => (e.style.display = "none")); cam.position.set(0, 0, 40); cam.updateMatrixWorld();
  await scene[s.kind](s, t);
  const f = Math.max(1 - soft(span(t, 0, 0.22)), soft(span(t, s.dur - 0.22, 0.2))); if (f > 0.004) { fadeM.uniforms.f.value = f; R.clearDepth(); R.render(fade, cam); }
  for (const k in pool) if (!used.has(k)) pool[k].style.display = "none";
  ui.style.opacity = 1 - f; R.getContext().finish();
};
/** The covers: Smarto, its card open, and what it is about. */
window.cover = async (w) => {
  const c = { full: ["One name.", "Everything on it."], one: ["Part 1", "One name does it"], two: ["Part 2", "When there are two"] }[w]; used = new Set(); stepEl.style.display = "none"; headEl.forEach((e) => (e.style.display = "none"));
  if (!K.s) book(); ground(0.5, 0.55); cam.position.set(0, 0, 40); cam.updateMatrixWorld(); letters(9, 0, py(430), 1.04); setBook(1.2, 1, [1, 1, 1, 1], { y: py(1010), s: 0.94, ry: -0.2 });
  show(K.page, false); show(K.anyone, true);
  if (w === "two") K.tiles.forEach((g, i) => { const m = K.more[i]; show(m, true); g.scale.setScalar(0.84); m.scale.setScalar(0.84); m.position.copy(g.position).add(new V3(0.34, -0.3, 0.75)); g.position.x -= 0.22; g.position.y += 0.22; m.rotation.z = -0.05; });
  finish3d(K.s); const b = note("big", "big", `${c[0]}<br><b>${c[1]}</b>`, 0, 1470, 1); b.style.fontSize = "104px"; for (const k in pool) if (!used.has(k)) pool[k].style.display = "none"; ui.style.opacity = 1; R.getContext().finish();
};

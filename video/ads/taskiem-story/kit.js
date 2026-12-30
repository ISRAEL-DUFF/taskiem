// The story film's 3D parts: the studio, the phones, paper, cards, light. One unit is a phone's width.
import * as THREE from "three";
import { RoundedBoxGeometry } from "three/examples/jsm/geometries/RoundedBoxGeometry.js";
export { THREE, RoundedBoxGeometry };
/** The film is wide, or tall for phones (TALL=1 node render.mjs …): fit(what is wide, what is tall). */
export const TALL = !!window.TALL, fit = (wide, tall) => (TALL ? tall : wide);
export const W = fit(1920, 1080), H = fit(1080, 1920), LIME = 0xc8f169, D2R = Math.PI / 180;
export const cl = (v, a = 0, b = 1) => Math.min(b, Math.max(a, v)), lerp = (a, b, u) => a + (b - a) * u;
export const soft = (u) => u * u * (3 - 2 * u), io = (u) => (u < 0.5 ? 4 * u * u * u : 1 - Math.pow(-2 * u + 2, 3) / 2), out = (u) => 1 - Math.pow(1 - u, 4);
export const span = (t, a, d) => cl((t - a) / d);
/** 0 → 1 from a, over d seconds: up settles, glide starts and ends softly. */
export const up = (t, a, d = 0.9) => out(span(t, a, d)), glide = (t, a, d = 1.2) => io(span(t, a, d));
export const pad = (n) => String(n).padStart(5, "0");

export let R;
export const cam = new THREE.PerspectiveCamera(26, W / H, 0.1, 120);
export const HALF = Math.tan(13 * D2R); // half the view's height, at 1 unit away
let env;
export function start(canvas) {
  R = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true, preserveDrawingBuffer: true });
  // Drawn at twice the size, so every edge is smooth.
  R.setPixelRatio(window.SS || 2); R.setSize(W, H, false); R.setClearColor(0, 0);
  R.toneMapping = THREE.ACESFilmicToneMapping; R.toneMappingExposure = 1.05;
  // The studio: a dark room with long soft lights, which is what the titanium shows.
  const s = new THREE.Scene(), wall = new THREE.Mesh(new THREE.BoxGeometry(20, 12, 20), new THREE.MeshBasicMaterial({ color: 0x0b1512, side: THREE.BackSide }));
  s.add(wall);
  for (const [w, h, x, y, z, c, k] of [[3, 7, -7, 2, 5, 0xffffff, 9], [1.2, 8, 8, 1, 3, 0xe9fff4, 11], [9, 1.6, 0, 5.6, 2, 0xffffff, 6], [6, 3, 2, 3, -8, 0x9fe8c4, 2.2], [8, 0.8, 0, -4.6, 6, 0xc8f169, 0.9]]) {
    const m = new THREE.Mesh(new THREE.PlaneGeometry(w, h), new THREE.MeshBasicMaterial({ color: new THREE.Color(c).multiplyScalar(k), side: THREE.DoubleSide }));
    m.position.set(x, y, z); m.lookAt(0, 0, 0); s.add(m);
  }
  env = new THREE.PMREMGenerator(R).fromScene(s, 0.03).texture;
}
export function stage(o = {}) {
  const s = new THREE.Scene(); s.environment = env; s.environmentIntensity = o.env ?? 1;
  if (o.fog) s.fog = new THREE.Fog(o.fog[0], o.fog[1], o.fog[2]);
  const k = new THREE.DirectionalLight(0xffffff, o.key ?? 1.6); k.position.set(-3, 4, 6); s.add(k);
  return s;
}
/** Where the camera stands and looks. */
export function look(x, y, z, tx, ty, tz, roll = 0) { cam.position.set(x, y, z); cam.up.set(Math.sin(roll), Math.cos(roll), 0); cam.lookAt(tx, ty, tz); cam.updateMatrixWorld(); }
const v3 = new THREE.Vector3();
/** A place in the 3D, in the picture's pixels. */
export function at(x, y, z) { v3.set(x, y, z).project(cam); return [(v3.x * 0.5 + 0.5) * W, (0.5 - v3.y * 0.5) * H]; }

export function rrect(w, h, r) {
  const s = new THREE.Shape(), x = -w / 2, y = -h / 2;
  s.moveTo(x + r, y); s.lineTo(x + w - r, y); s.absarc(x + w - r, y + r, r, -Math.PI / 2, 0); s.lineTo(x + w, y + h - r); s.absarc(x + w - r, y + h - r, r, 0, Math.PI / 2);
  s.lineTo(x + r, y + h); s.absarc(x + r, y + h - r, r, Math.PI / 2, Math.PI); s.lineTo(x, y + r); s.absarc(x + r, y + r, r, Math.PI, Math.PI * 1.5); return s;
}
export function face(w, h, r) { // a rounded flat piece, its picture edge to edge
  const g = new THREE.ShapeGeometry(rrect(w, h, r), 14), p = g.attributes.position, u = g.attributes.uv;
  for (let i = 0; i < p.count; i++) u.setXY(i, p.getX(i) / w + 0.5, p.getY(i) / h + 0.5);
  return g;
}
export const slab = (w, h, r, d, b) => { const g = new THREE.ExtrudeGeometry(rrect(w - 2 * b, h - 2 * b, r - b), { depth: d - 2 * b, bevelEnabled: true, bevelThickness: b, bevelSize: b, bevelSegments: 5, curveSegments: 18 }); g.translate(0, 0, -d / 2 + b); return g; };
/** Pictures: lit by themselves, never tone-mapped; read a touch sharper. */
export function pic(map, o = {}) {
  const m = new THREE.MeshBasicMaterial({ map, toneMapped: false, transparent: true, ...o });
  m.onBeforeCompile = (s) => { s.fragmentShader = s.fragmentShader.replace("#include <map_fragment>", "vec4 sampledDiffuseColor = texture2D( map, vMapUv, -0.3 ); diffuseColor *= sampledDiffuseColor;"); };
  return m;
}
export function canvasTex(c) { const t = new THREE.CanvasTexture(c); t.colorSpace = THREE.SRGBColorSpace; t.anisotropy = 8; return t; }

// ---- the phones
const files = new Map();
export function picture(path) {
  if (!files.has(path)) {
    if (files.size > 50) files.delete(files.keys().next().value);
    files.set(path, new Promise((ok, no) => { const i = new Image(); i.onload = () => i.decode().then(() => ok(i), no); i.onerror = () => no(new Error("no picture " + path)); i.src = window.SCREENS + "/" + path; }));
  }
  return files.get(path);
}
const PW = 1, PH = 2.105, SW = 0.944, SH = SW * 2532 / 1170;
let parts;
export class Phone extends THREE.Group {
  constructor() {
    super();
    parts ??= {
      body: slab(PW, PH, 0.163, 0.078, 0.014), glass: face(PW - 0.022, PH - 0.022, 0.152), screen: face(SW, SH, 0.128), key: new RoundedBoxGeometry(0.012, 0.2, 0.03, 3, 0.006),
      metal: new THREE.MeshStandardMaterial({ color: 0xc3cbc6, metalness: 1, roughness: 0.3 }), black: new THREE.MeshBasicMaterial({ color: 0x030504, toneMapped: false }),
      sheen: new THREE.MeshBasicMaterial({ map: canvasTex(sheen()), transparent: true, opacity: 0.1, blending: THREE.AdditiveBlending, depthWrite: false, toneMapped: false }),
    };
    this.tex = new THREE.Texture(); this.tex.colorSpace = THREE.SRGBColorSpace; this.tex.anisotropy = 8;
    this.mat = pic(this.tex);
    const add = (g, m, z = 0) => { const a = new THREE.Mesh(g, m); a.position.z = z; this.add(a); return a; };
    this.metal = parts.metal.clone(); add(parts.body, this.metal); add(parts.glass, parts.black, 0.0395); this.screen = add(parts.screen, this.mat, 0.0403); add(parts.screen, parts.sheen, 0.0409);
    for (const [x, y, k] of [[-0.503, 0.42, 1], [-0.503, 0.17, 1], [0.503, 0.32, 1.5]]) { const b = add(parts.key, this.metal); b.position.set(x, y, 0); b.scale.y = k; }
    this.path = "";
  }
  /** Shows a picture of a film ("nneka", 40) or of the wall ("wall/team"). */
  async show(name, n) {
    const p = n === undefined ? name + ".jpg" : `${name}/${pad(Math.max(0, Math.round(n)))}.jpg`;
    if (p === this.path) return this;
    this.path = p; this.tex.image = await picture(p); this.tex.needsUpdate = true; return this;
  }
  /** How bright: 1 as it is, 0 asleep. */
  lit(u) { this.mat.color.setScalar(u); this.metal.envMapIntensity = 0.06 + 0.94 * u; return this; }
  put(x, y, z, ry = 0, s = 1, rx = 0, rz = 0) { this.position.set(x, y, z); this.rotation.set(rx, ry, rz); this.scale.setScalar(s); return this; }
}
function sheen() { const c = Object.assign(document.createElement("canvas"), { width: 128, height: 256 }), g = c.getContext("2d"), l = g.createLinearGradient(0, 0, 128, 190); l.addColorStop(0, "#fff"); l.addColorStop(0.42, "#777"); l.addColorStop(0.43, "#111"); l.addColorStop(1, "#000"); g.fillStyle = l; g.fillRect(0, 0, 128, 256); return c; }

// ---- cards and paper, drawn
const SANS = "Inter, sans-serif", GEO = "Geologica, sans-serif";
export class Card extends THREE.Mesh {
  /** w × h units; draw(g, w, h, u) in px pixels a unit, again whenever u changes. r: corner; thick: a slab under it. */
  constructor(w, h, draw, o = {}) {
    const k = o.px || 420, c = Object.assign(document.createElement("canvas"), { width: Math.round(w * k), height: Math.round(h * k) }), t = canvasTex(c);
    super(o.curl ? curled(w, h, o.curl) : face(w, h, o.r ?? 0.05), pic(t, { side: o.curl ? THREE.DoubleSide : THREE.FrontSide }));
    Object.assign(this, { c, t, draw, w, h, u: undefined });
    if (o.thick) { const m = new THREE.Mesh(slab(w + 0.012, h + 0.012, (o.r ?? 0.05) + 0.006, o.thick, 0.008), new THREE.MeshStandardMaterial({ color: o.edge ?? 0x1c4a3a, metalness: 0.25, roughness: 0.4, transparent: true })); m.position.z = -o.thick / 2 - 0.002; this.add(m); this.slab = m; }
    this.set(0);
  }
  set(u) { if (u === this.u) return this; this.u = u; const g = this.c.getContext("2d"); g.clearRect(0, 0, this.c.width, this.c.height); g.textBaseline = "alphabetic"; g.textAlign = "left"; g.letterSpacing = "0px"; this.draw(g, this.c.width, this.c.height, u); this.t.needsUpdate = true; return this; }
  put(x, y, z, ry = 0, s = 1, rx = 0, rz = 0) { this.position.set(x, y, z); this.rotation.set(rx, ry, rz); this.scale.setScalar(s); return this; }
  lit(u) { this.material.color.setScalar(u); if (this.slab) this.slab.material.envMapIntensity = u; return this; }
  fade(u) { this.material.opacity = u; this.visible = u > 0.003; if (this.slab) { this.slab.material.opacity = u; } return this; }
}
function curled(w, h, k) { const g = new THREE.PlaneGeometry(w, h, 1, 28), p = g.attributes.position; for (let i = 0; i < p.count; i++) p.setZ(i, Math.pow(p.getY(i) / h, 2) * k); return g; }
export const D = { // drawing helpers
  round(g, x, y, w, h, r, fill) { g.beginPath(); g.roundRect(x, y, w, h, r); g.fillStyle = fill; g.fill(); },
  text(g, s, x, y, size, color, o = {}) { g.font = `${o.w || 400} ${size}px ${o.f === "geo" ? GEO : o.f === "hand" ? "Caveat, cursive" : o.f === "mono" ? "ui-monospace, Menlo, 'DejaVu Sans Mono', monospace" : SANS}`; g.letterSpacing = (o.ls ?? (o.f === "geo" ? -0.03 * size : 0)) + "px"; g.fillStyle = color; g.textAlign = o.a || "left"; g.fillText(s, x, y); g.letterSpacing = "0px"; },
  /** Lines written by hand (or typed), as far as u. */
  write(g, lines, u, one) { let n = u * lines.reduce((a, l) => a + l[0].length, 0); for (const l of lines) { const k = cl(Math.round(n), 0, l[0].length); if (k > 0) one(l[0].slice(0, k), l, k < l[0].length); n -= l[0].length; } },
};

// ---- light
export function radial(stops, size = 256) { const c = Object.assign(document.createElement("canvas"), { width: size, height: size }), g = c.getContext("2d"), l = g.createRadialGradient(size / 2, size / 2, 0, size / 2, size / 2, size / 2); stops.forEach(([a, b]) => l.addColorStop(a, b)); g.fillStyle = l; g.fillRect(0, 0, size, size); return canvasTex(c); }
export function glow(color = "200,241,105", o = {}) {
  const s = new THREE.Sprite(new THREE.SpriteMaterial({ map: radial([[0, `rgba(${color},1)`], [0.12, `rgba(${color},.62)`], [0.38, `rgba(${color},.16)`], [1, `rgba(${color},0)`]]), blending: THREE.AdditiveBlending, depthWrite: false, depthTest: o.depth ?? true, transparent: true, toneMapped: false, fog: false }));
  s.renderOrder = 5; return s;
}
/** A bead of light, with its glow. */
export function bead(r = 0.035) {
  const g = new THREE.Group(), b = new THREE.Mesh(new THREE.SphereGeometry(r, 20, 14), new THREE.MeshBasicMaterial({ color: 0xf6ffdc, toneMapped: false, fog: false })), h = glow(); h.scale.setScalar(r * 22); g.add(b, h); g.halo = h; return g;
}
/** A line of light along points: lit as far as `to` (0–1), from `from`. */
export class Line extends THREE.Group {
  constructor(r = 0.011, wide = 0.42) {
    super();
    const make = (add, body) => new THREE.ShaderMaterial({ transparent: true, depthWrite: false, blending: add ? THREE.AdditiveBlending : THREE.NormalBlending, side: THREE.DoubleSide, uniforms: { a: { value: 0 }, b: { value: 1 }, k: { value: 1 }, dim: { value: 0.12 } },
      vertexShader: "varying vec2 v; varying float d; void main(){ v=uv; vec4 p=modelViewMatrix*vec4(position,1.); d=-p.z; gl_Position=projectionMatrix*p; }", fragmentShader: `varying vec2 v; varying float d; uniform float a,b,k,dim; void main(){ float on=smoothstep(a-.002,a+.002,v.x)*(1.-smoothstep(b-.002,b+.002,v.x)); ${body} }` });
    this.core = new THREE.Mesh(new THREE.BufferGeometry(), make(false, "gl_FragColor=vec4(mix(vec3(.55,.75,.6),vec3(.89,1.,.62),on), k*mix(dim,1.,on));"));
    this.halo = new THREE.Mesh(new THREE.BufferGeometry(), make(true, "float e=abs(v.y-.5)*2.; float tail=.35+.65*smoothstep(b-.18,b,v.x); tail*=smoothstep(a-.002,a+.035,v.x)*(1.-smoothstep(b-.012,b+.002,v.x)); gl_FragColor=vec4(vec3(.78,.95,.41),pow(1.-e,2.6)*on*k*.5*tail);"));
    this.halo.renderOrder = 2; this.core.renderOrder = 3; this.add(this.core, this.halo); this.r = r; this.wide = wide; this.key = "";
  }
  /** flat: its glow lies on the floor; else it stands up. */
  along(pts, flat = true) {
    const key = pts.map((p) => p.toArray().map((n) => n.toFixed(4)).join()).join(";"); if (key === this.key) return this; this.key = key;
    this.curve = pts.length > 2 ? new THREE.CatmullRomCurve3(pts, false, "centripetal") : new THREE.LineCurve3(pts[0], pts[1]);
    this.core.geometry.dispose(); this.core.geometry = new THREE.TubeGeometry(this.curve, 160, this.r, 8);
    const n = 160, pos = [], uv = [], ix = [], p = new THREE.Vector3(), q = new THREE.Vector3(), w = this.wide / 2;
    for (let i = 0; i <= n; i++) { this.curve.getPointAt(i / n, p); this.curve.getTangentAt(i / n, q); const sx = flat ? -q.z : -q.y, sy = flat ? 0 : q.x, sz = flat ? q.x : 0; for (const s of [-1, 1]) { pos.push(p.x + sx * w * s, p.y + sy * w * s, p.z + sz * w * s); uv.push(i / n, s < 0 ? 0 : 1); } if (i < n) { const a = i * 2; ix.push(a, a + 1, a + 2, a + 1, a + 3, a + 2); } }
    const g = new THREE.BufferGeometry(); g.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3)); g.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2)); g.setIndex(ix); this.halo.geometry.dispose(); this.halo.geometry = g; return this;
  }
  lit(from, to, k = 1, dim = 0.12) { for (const m of [this.core, this.halo]) { m.material.uniforms.a.value = from; m.material.uniforms.b.value = to; m.material.uniforms.k.value = k; m.material.uniforms.dim.value = dim; } this.visible = k > 0.003; return this; }
  point(u) { return this.curve.getPointAt(cl(u)); }
}
/** The floor: dark glass over what is mirrored under it, a pool of light on it. */
export function floor(color = 0x050f0b, alpha = 0.86) {
  const c = Object.assign(document.createElement("canvas"), { width: 512, height: 512 }), g = c.getContext("2d"), l = g.createRadialGradient(256, 256, 0, 256, 256, 256); l.addColorStop(0, "#fff"); l.addColorStop(0.3, "#fff"); l.addColorStop(0.62, "#555"); l.addColorStop(1, "#000"); g.fillStyle = l; g.fillRect(0, 0, 512, 512);
  const m = new THREE.Mesh(new THREE.PlaneGeometry(60, 60), new THREE.MeshBasicMaterial({ color, transparent: true, opacity: alpha, alphaMap: new THREE.CanvasTexture(c), depthWrite: false, toneMapped: false, fog: false }));
  m.rotation.x = -Math.PI / 2; m.renderOrder = 1; return m;
}
/** The app's own mark, in the round. */
export function mark() {
  const g = new THREE.Group(), P = (x, y) => new THREE.Vector2((x - 50) / 50, (50 - y) / 50);
  const ex = (s, d, b) => new THREE.ExtrudeGeometry(s, { depth: d, bevelEnabled: true, bevelThickness: b, bevelSize: b, bevelOffset: -b, bevelSegments: 6, curveSegments: 40 });
  const tile = new THREE.Mesh(ex(rrect(2, 2, 0.52), 0.24, 0.05), new THREE.MeshPhysicalMaterial({ color: 0x0f4a39, roughness: 0.38, clearcoat: 1, clearcoatRoughness: 0.12, envMapIntensity: 0.8 })); tile.position.z = -0.29; g.add(tile);
  const lime = new THREE.MeshPhysicalMaterial({ color: 0x9fd62e, roughness: 0.4, clearcoat: 0.5, envMapIntensity: 0.6, emissive: 0x9fdf1c, emissiveIntensity: 0.32 });
  const stroke = (pts, w) => { // a line with round ends, as one shape
    const L = [], Rr = [], n = pts.length; pts.forEach((p, i) => { const d = pts[Math.min(n - 1, i + 1)].clone().sub(pts[Math.max(0, i - 1)]).normalize(); L.push(new THREE.Vector2(p.x - d.y * w / 2, p.y + d.x * w / 2)); Rr.push(new THREE.Vector2(p.x + d.y * w / 2, p.y - d.x * w / 2)); });
    const capAt = (p, a) => Array.from({ length: 13 }, (_, i) => { const q = a - Math.PI * (i + 1) / 14; return new THREE.Vector2(p.x + Math.cos(q) * w / 2, p.y + Math.sin(q) * w / 2); }), ang = (a, b) => Math.atan2(b.y - a.y, b.x - a.x);
    return new THREE.Shape([...L, ...capAt(pts[n - 1], ang(pts[n - 2], pts[n - 1]) + Math.PI / 2), ...Rr.reverse(), ...capAt(pts[0], ang(pts[0], pts[1]) - Math.PI / 2)]);
  };
  const t = [P(42, 22), P(42, 40), P(42, 58)], a = P(42, 58), b = P(42, 74), c = P(58, 74); for (let i = 1; i <= 20; i++) { const u = i / 20; t.push(new THREE.Vector2((1 - u) ** 2 * a.x + 2 * u * (1 - u) * b.x + u * u * c.x, (1 - u) ** 2 * a.y + 2 * u * (1 - u) * b.y + u * u * c.y)); } t.push(P(64, 74));
  g.cross = new THREE.Mesh(ex(stroke([P(27, 40), P(61, 40)], 0.22), 0.05, 0.018), lime); g.stem = new THREE.Mesh(ex(stroke(t, 0.22), 0.05, 0.018), lime);
  const d = new THREE.Shape(); d.absarc(0, 0, 0.14, 0, Math.PI * 2); g.dot = new THREE.Mesh(ex(d, 0.05, 0.018), new THREE.MeshPhysicalMaterial({ color: 0xffffff, roughness: 0.3, clearcoat: 0.6, emissive: 0xffffff, emissiveIntensity: 0.5 })); g.dot.position.set(P(78, 74).x, P(78, 74).y, 0);
  g.add(g.cross, g.stem, g.dot); return g;
}

// The film's 3D parts: colours, light, clay shapes, tiles, letters, houses, cars. One unit is 100 pixels at z = 0.
import * as THREE from "three";
import { RoundedBoxGeometry } from "three/examples/jsm/geometries/RoundedBoxGeometry.js";
import { RoomEnvironment } from "three/examples/jsm/environments/RoomEnvironment.js";
import { TextGeometry } from "three/examples/jsm/geometries/TextGeometry.js";
import { Font } from "three/examples/jsm/loaders/FontLoader.js";
import LETTERS from "./letters.json";
export { THREE };
export const cl = (v, a = 0, b = 1) => Math.min(b, Math.max(a, v)), lerp = (a, b, u) => a + (b - a) * u;
export const io = (u) => (u < 0.5 ? 4 * u * u * u : 1 - Math.pow(-2 * u + 2, 3) / 2), out = (u) => 1 - Math.pow(1 - u, 4), soft = (u) => u * u * (3 - 2 * u);
export const back = (u) => 1 + 2.4 * Math.pow(u - 1, 3) + 1.4 * Math.pow(u - 1, 2); // a little past, then home
export const span = (t, a, d) => cl((t - a) / d), up = (t, a, d = 0.7) => out(span(t, a, d)), pop = (t, a, d = 0.6) => (t <= a ? 0 : back(span(t, a, d)));
export const D2R = Math.PI / 180, px = (x) => (x - 540) / 100, py = (y) => (960 - y) / 100;
export const C = { pine: "#0c3226", pine2: "#17573f", ink: "#0b3527", cream: "#fdf6e6", lime: "#c8f169", sand: "#f0dcae", mint: "#8fdcb6", blue: "#aebdf5", amber: "#f7bd52", coral: "#f2683c" };
export const KINDS = ["account", "phone", "email", "address"];
export const KIND = {
  account: { c: "#f3dda9", i: "#6b4a12", what: "Account", icon: "M3 10l9-6 9 6M5 10v8M10 10v8M14 10v8M19 10v8M3 20h18", one: ["GTB", "••5432"], two: ["Opay", "••4410"] },
  phone: { c: "#93dfba", i: "#0b4a33", what: "Phone", icon: "M6 3h3l2 5-2.5 1.5a11 11 0 0 0 5 5L15 12l5 2v3a2 2 0 0 1-2 2A15 15 0 0 1 4 5a2 2 0 0 1 2-2z", one: ["MTN", "••4567"], two: ["Glo", "••8890"] },
  email: { c: "#b3c1f7", i: "#23357e", what: "Email", icon: "M4 6h16v12H4zM4 7l8 6 8-6", one: ["Email", "a•••@oluwaseun"], two: ["Bookings", "b•••@adelodge"] },
  address: { c: "#f8c45f", i: "#6e3d05", what: "Address", icon: "M12 21s-6-5.6-6-10a6 6 0 0 1 12 0c0 4.4-6 10-6 10zM14.2 11a2.2 2.2 0 1 1-4.4 0a2.2 2.2 0 1 1 4.4 0z", one: ["Ikeja", "12 Allen Avenue"], two: ["Oshodi", "3 Market Road"] },
};

export let R;
export function start(canvas) {
  R = new THREE.WebGLRenderer({ canvas, antialias: true, preserveDrawingBuffer: true });
  R.setPixelRatio(1); R.setSize(1080, 1920, false);
  R.shadowMap.enabled = true; R.shadowMap.type = THREE.PCFSoftShadowMap;
  R.toneMapping = THREE.NeutralToneMapping; R.toneMappingExposure = 1; R.autoClear = false;
  const p = new THREE.PMREMGenerator(R);
  start.env = p.fromScene(new RoomEnvironment(), 0.04).texture;
}
export const camera = () => { const c = new THREE.PerspectiveCamera(2 * Math.atan(9.6 / 40) / D2R, 1080 / 1920, 1, 200); c.position.z = 40; return c; };

/** A stage: its light, warm from the upper left, soft shadows. size: half the width the shadow covers. */
export function stage(size = 12, o = {}) {
  const s = new THREE.Scene();
  s.environment = start.env; s.environmentIntensity = o.env ?? 0.42;
  const key = new THREE.DirectionalLight("#fff0d2", o.key ?? 2.5), hemi = new THREE.HemisphereLight("#e8fff2", "#0b3a2a", o.hemi ?? 0.75);
  key.position.set(...(o.from || [-9, 15, 22])); key.castShadow = true; key.shadow.mapSize.set(2048, 2048); key.shadow.radius = 5; key.shadow.bias = -0.0004; key.shadow.normalBias = 0.03;
  Object.assign(key.shadow.camera, { left: -size, right: size, top: size, bottom: -size, near: 1, far: 90 });
  s.add(key, key.target, hemi);
  s.userData = { key, hemi };
  return s;
}
const mats = new Map();
export function mat(color, rough = 0.62, o = {}) {
  const k = color + rough + JSON.stringify(o);
  if (!mats.has(k)) mats.set(k, new THREE.MeshStandardMaterial({ color, roughness: rough, ...o }));
  return mats.get(k);
}
export const own = (color, rough = 0.6, o = {}) => new THREE.MeshStandardMaterial({ color, roughness: rough, ...o });
export function mesh(g, m, x = 0, y = 0, z = 0, shadow = true) { const a = new THREE.Mesh(g, m); a.position.set(x, y, z); a.castShadow = a.receiveShadow = shadow; return a; }
export const box = (w, h, d, r, m, x = 0, y = 0, z = 0) => mesh(new RoundedBoxGeometry(w, h, d, 4, Math.min(r, w / 2.01, h / 2.01, d / 2.01)), typeof m === "string" ? mat(m) : m, x, y, z);
export const cyl = (r1, r2, h, m, x = 0, y = 0, z = 0, n = 32) => mesh(new THREE.CylinderGeometry(r1, r2, h, n), typeof m === "string" ? mat(m) : m, x, y, z);
export const ball = (r, m, x = 0, y = 0, z = 0) => mesh(new THREE.SphereGeometry(r, 32, 24), typeof m === "string" ? mat(m) : m, x, y, z);
export const group = (...a) => { const g = new THREE.Group(); g.add(...a); return g; };

export function rrect(w, h, r) {
  const s = new THREE.Shape(), x = -w / 2, y = -h / 2;
  s.moveTo(x + r, y); s.lineTo(x + w - r, y); s.absarc(x + w - r, y + r, r, -Math.PI / 2, 0); s.lineTo(x + w, y + h - r); s.absarc(x + w - r, y + h - r, r, 0, Math.PI / 2);
  s.lineTo(x + r, y + h); s.absarc(x + r, y + h - r, r, Math.PI / 2, Math.PI); s.lineTo(x, y + r); s.absarc(x + r, y + r, r, Math.PI, 1.5 * Math.PI);
  return s;
}
/** A flat rounded face whose picture fills it. */
export function face(w, h, r) {
  const g = new THREE.ShapeGeometry(rrect(w, h, r), 16), p = g.attributes.position, u = g.attributes.uv;
  for (let i = 0; i < p.count; i++) u.setXY(i, p.getX(i) / w + 0.5, p.getY(i) / h + 0.5);
  return g;
}
export function draw(w, h, fn, scale = 200) {
  const c = document.createElement("canvas"); c.width = Math.round(w * scale); c.height = Math.round(h * scale);
  const x = c.getContext("2d"); x.scale(scale / 100, scale / 100); fn(x, w * 100, h * 100);
  const t = new THREE.CanvasTexture(c); t.colorSpace = THREE.SRGBColorSpace; t.anisotropy = 8;
  return t;
}
/** Words and lines printed on a surface: lit with it. */
export function print(w, h, fn, o = {}) {
  const m = mesh(new THREE.PlaneGeometry(w, h), new THREE.MeshStandardMaterial({ map: draw(w, h, fn, o.scale), transparent: true, roughness: 0.7, polygonOffset: true, polygonOffsetFactor: -2, ...(o.m || {}) }), 0, 0, 0, false);
  m.receiveShadow = true;
  return m;
}
export const font = (x, weight, size, color, align = "left") => { x.font = `${weight} ${size}px "DM Sans"`; x.fillStyle = color; x.textAlign = align; x.textBaseline = "middle"; };
export function icon(x, k, cx, cy, size, color, w = 1.9) {
  x.save(); x.translate(cx - size / 2, cy - size / 2); x.scale(size / 24, size / 24);
  x.strokeStyle = color; x.lineWidth = w; x.lineCap = x.lineJoin = "round"; x.stroke(new Path2D(KIND[k]?.icon || k)); x.restore();
}

/** A part of a Smarto as a solid tile. look: "slim" (one line), "wide" (in the row over the phone) or "big". */
export function tile(k, two = 0, look = "wide") {
  const [w, h, d, r] = { slim: [2.2, 0.62, 0.2, 0.17], wide: [2.2, 1.28, 0.26, 0.26], big: [3.9, 2.5, 0.42, 0.44] }[look], q = KIND[k], [a, b] = two ? q.two : q.one;
  const g = group(box(w, h, d, r, own(q.c, 0.5)));
  const p = print(w, h, (x, W, H) => {
    if (look === "slim") { icon(x, k, 34, H / 2, 32, q.i, 2.3); font(x, 700, a.length > 7 ? 28 : 31, q.i); x.fillText(a, 60, H / 2 + 1); }
    else if (look === "wide") { icon(x, k, 42, 40, 42, q.i, 2.2); font(x, 800, 32, q.i); x.fillText(q.what, 24, 92); }
    else { icon(x, k, 66, 66, 76, q.i, 2); font(x, 800, 52, q.i); x.fillText(a, 32, 152); font(x, 600, 32, q.i); x.globalAlpha = 0.8; x.fillText(b, 34, 204); }
  }, { scale: look === "big" ? 220 : 260 });
  p.position.z = d / 2 + 0.006;
  g.add(p); g.userData = { body: g.children[0].material, print: p.material };
  return g;
}
/** An empty place for a tile. */
export function slot(k) {
  const m = print(2.2, 1.28, (x, W, H) => {
    x.strokeStyle = "#bfe0cd"; x.globalAlpha = 0.55; x.lineWidth = 3; x.setLineDash([9, 8]); x.beginPath(); x.roundRect(4, 4, W - 8, H - 8, 24); x.stroke(); x.setLineDash([]);
    icon(x, k, 42, 40, 42, "#bfe0cd", 2); font(x, 700, 30, "#bfe0cd"); x.fillText(KIND[k].what, 24, 92);
  }, { m: { emissive: "#9fd0b5", emissiveIntensity: 0.25 } });
  return m;
}

const FONT = new Font(LETTERS);
/** Solid letters, each its own piece (children), centred together. */
export function word(text, size, color, depth = 0.55, gap = 0) {
  const g = new THREE.Group(), m = own(color, 0.38);
  let x = 0;
  for (const ch of text) {
    const geo = new TextGeometry(ch, { font: FONT, size, depth, curveSegments: 14, bevelEnabled: true, bevelThickness: 0.07 * size / 2, bevelSize: 0.03 * size / 2, bevelSegments: 5 });
    const adv = (FONT.data.glyphs[ch].ha * size) / FONT.data.resolution, a = mesh(geo, m);
    geo.translate(-adv / 2, 0, -depth / 2); a.position.x = x + adv / 2; x += adv + gap; g.add(a);
  }
  for (const a of g.children) { a.position.x -= x / 2; a.userData.x = a.position.x; }
  g.userData.w = x;
  return g;
}

// ---- the little world
const tread = mat("#1a2622", 0.9);
export function car(color, o = {}) {
  const g = new THREE.Group(), body = own(color, 0.32), dark = mat("#123229", 0.15, { metalness: 0.2 });
  if (o.bus) {
    g.add(box(1.5, 1.35, 3.1, 0.24, body, 0, 1.0, 0), box(1.53, 0.09, 3.12, 0.02, "#22302b", 0, 0.78, 0), box(1.53, 0.09, 3.12, 0.02, "#22302b", 0, 0.62, 0), box(1.52, 0.42, 2.6, 0.08, dark, 0, 1.28, 0), box(1.26, 0.5, 3.13, 0.08, dark, 0, 1.28, 0), box(1.2, 0.12, 2.3, 0.05, "#e2a91d", 0, 1.72, 0));
  } else {
    g.add(box(1.36, 0.52, 2.7, 0.22, body, 0, 0.55, 0), box(1.16, 0.54, 1.45, 0.22, body, 0, 0.98, 0.1), box(1.18, 0.32, 1.2, 0.08, dark, 0, 1.0, 0.1), box(0.96, 0.32, 1.48, 0.1, dark, 0, 1.0, 0.1));
  }
  const L = o.bus ? 1.56 : 1.34, W = o.bus ? 0.5 : 0.46, y = o.bus ? 0.62 : 0.6;
  for (const x of [-W, W]) {
    g.add(box(0.24, 0.13, 0.06, 0.03, own("#ff5a45", 0.4, { emissive: "#ff3b28", emissiveIntensity: 0.9 }), x, y, L), box(0.24, 0.13, 0.06, 0.03, own("#fff3cf", 0.4, { emissive: "#ffe9ad", emissiveIntensity: 0.7 }), x, y, -L));
    for (const z of [-0.88, 0.88]) { const w = cyl(0.27, 0.27, 0.2, tread, x * 1.36, 0.27, z); w.rotation.z = Math.PI / 2; const c = cyl(0.12, 0.12, 0.22, "#c9d3cc", x * 1.36, 0.27, z); c.rotation.z = Math.PI / 2; g.add(w, c); }
  }
  return g;
}
export function palm(h = 3, seed = 1) {
  const g = new THREE.Group(), top = new THREE.Group();
  for (let i = 0; i < 7; i++) g.add(cyl(0.11 - i * 0.006, 0.15 - i * 0.006, h / 7 + 0.03, i % 2 ? "#8f6540" : "#7e5735", Math.sin((i / 7) * 1.3) * 0.32, (h / 7) * (i + 0.5), 0, 14));
  for (let i = 0; i < 9; i++) {
    const a = new THREE.Group(), n = 5; let p = a;
    for (let j = 0; j < n; j++) { const l = box(0.36, 0.055, 0.34 - Math.abs(j - 1.6) * 0.07, 0.027, i % 2 ? "#3f9f64" : "#2f8a55", 0.16, 0, 0), q = new THREE.Group(); q.position.x = j ? 0.31 : 0; q.rotation.z = j ? -0.33 : 0.42; q.add(l); p.add(q); p = q; }
    a.rotation.y = (i / 9) * Math.PI * 2 + seed; top.add(a);
  }
  top.position.set(Math.sin(1.2) * 0.33, h, 0); g.add(top); g.userData.top = top;
  return g;
}
export const bush = (s = 1, c = "#3a9660") => { const g = group(ball(0.42, c, 0, 0.3, 0), ball(0.32, c, 0.4, 0.22, 0.08), ball(0.3, c, -0.38, 0.2, 0.1)); g.scale.setScalar(s); return g; };
/** The guest house: two floors, a hipped roof, a balcony, a sign. Its windows light up (userData.lit). */
export function house(name, o = {}) {
  const g = new THREE.Group(), wall = o.wall || "#f6e7c8", roof = o.roof || "#c8583a", trim = "#fffaf0", win = own("#7fb0a4", 0.2, { emissive: "#ffc65c", emissiveIntensity: 0 });
  g.add(box(5.3, 0.22, 3.5, 0.08, "#dcc9a0", 0, 0.11, 0), box(4.7, 1.75, 2.9, 0.1, wall, 0, 1.05, 0), box(4.9, 0.16, 3.1, 0.06, trim, 0, 1.98, 0), box(4.5, 1.6, 2.7, 0.1, wall, 0, 2.82, 0), box(5.1, 0.16, 3.3, 0.07, trim, 0, 3.66, 0));
  const r = new THREE.Mesh(new THREE.CylinderGeometry(0.42, 3.72, 1.35, 4, 1), own(roof, 0.7, { flatShading: true })); r.rotation.y = Math.PI / 4; r.scale.set(1, 1, 1); const rg = group(r); rg.scale.set(0.99, 1, 0.64); rg.position.y = 4.4; r.castShadow = r.receiveShadow = true; g.add(rg);
  const w = (x, y, z, W = 0.62, H = 0.78) => g.add(box(W + 0.16, H + 0.16, 0.1, 0.04, trim, x, y, z), box(W, H, 0.12, 0.03, win, x, y, z + 0.02), box(0.05, H, 0.15, 0.01, trim, x, y, z + 0.02), box(W + 0.24, 0.08, 0.2, 0.03, trim, x, y - H / 2 - 0.08, z + 0.06));
  for (const x of [-1.65, 1.65]) { w(x, 1.15, 1.45); w(x, 2.85, 1.35); }
  w(0, 2.9, 1.35, 0.9, 1.05);
  g.add(box(2.1, 0.1, 0.8, 0.04, trim, 0, 2.13, 1.75)); for (let i = 0; i < 9; i++) g.add(box(0.05, 0.42, 0.05, 0.02, trim, -0.96 + i * 0.24, 2.38, 2.1)); g.add(box(2.1, 0.07, 0.09, 0.03, trim, 0, 2.62, 2.1));
  for (const x of [-0.92, 0.92]) g.add(cyl(0.09, 0.09, 1.9, trim, x, 1.12, 2.05, 20));
  const door = own(o.door || "#1f7a55", 0.45); g.add(box(1.0, 1.42, 0.12, 0.04, trim, 0, 0.92, 1.45), box(0.82, 1.3, 0.14, 0.03, door, 0, 0.88, 1.47), ball(0.045, "#f2c14e", 0.28, 0.86, 1.56), box(1.5, 0.14, 0.7, 0.05, "#e9d9b4", 0, 0.2, 1.95), box(1.9, 0.1, 1.0, 0.05, "#e9d9b4", 0, 0.08, 2.1));
  const lamp = new THREE.PointLight("#ffbf5e", 0, 9, 1.6); lamp.position.set(0, 1.7, 3); g.add(lamp);
  const sg = group(box(3.5, 0.78, 0.14, 0.12, "#0f4735")), sp = print(3.5, 0.78, (x, W, H) => { font(x, 800, 34, "#fdf6e6", "center"); x.fillText(name, W / 2, H / 2 + 2); }, { m: { emissive: "#fff", emissiveIntensity: 0 } }); sp.position.z = 0.08; sg.add(sp); sg.position.set(0, 3.72, 1.78); g.add(sg);
  g.userData = { lit: (v) => { win.emissiveIntensity = v * 1.6; lamp.intensity = v * 26; sp.material.emissiveIntensity = v * 0.1; }, sign: sg };
  return g;
}
/** A clay person; hat: "cap" or "wrap". */
export function person(cloth, o = {}) {
  const g = new THREE.Group(), skin = mat(o.skin || "#7a4a2c", 0.6);
  g.add(mesh(new THREE.CapsuleGeometry(0.42, 0.72, 10, 28), own(cloth, 0.65), 0, 0.82, 0), ball(0.36, skin, 0, 1.86, 0), cyl(0.13, 0.15, 0.2, skin, 0, 1.52, 0));
  for (const x of [-0.12, 0.12]) g.add(ball(0.04, "#1d1410", x, 1.9, 0.34));
  const mouth = mesh(new THREE.TorusGeometry(0.09, 0.018, 8, 20, Math.PI), mat("#3a1d12"), 0, 1.78, 0.335); mouth.rotation.z = Math.PI; g.add(mouth);
  for (const x of [-1, 1]) { const a = mesh(new THREE.CapsuleGeometry(0.12, 0.5, 8, 16), own(cloth, 0.65), x * 0.48, 1.0, 0.06); a.rotation.z = x * 0.28; g.add(a, ball(0.12, skin, x * 0.6, 0.66, 0.08)); if (x > 0) g.userData.arm = a; }
  if (o.hat === "cap") { const c = cyl(0.33, 0.37, 0.3, own(o.hatC || "#c8583a", 0.7), 0.02, 2.15, -0.02); c.rotation.z = -0.12; g.add(c); }
  if (o.hat === "wrap") { const c = ball(0.41, own(o.hatC || "#f2a93b", 0.6), 0, 2.06, -0.06); c.scale.set(1, 0.72, 1); const k = ball(0.2, c.material, 0.2, 2.38, -0.02); k.scale.set(1.3, 0.8, 0.8); g.add(c, k); }
  if (o.apron) g.add(box(0.56, 0.74, 0.2, 0.09, "#fdf6e6", 0, 0.78, 0.33));
  if (o.bag) g.add(box(0.42, 0.5, 0.2, 0.06, o.bag, 0.78, 0.36, 0.1), mesh(new THREE.TorusGeometry(0.1, 0.022, 8, 20), mat("#22302b"), 0.78, 0.64, 0.1));
  return g;
}
/** The four things Ade needs. */
export const thing = {
  money() { const g = new THREE.Group(); for (let i = 0; i < 5; i++) { const n = box(2.1, 0.13, 1.1, 0.05, i % 2 ? "#4fae7a" : "#63c08c", Math.sin(i * 2.1) * 0.06, 0.08 + i * 0.145, 0); n.rotation.y = Math.sin(i * 3.3) * 0.07; g.add(n); }
    const f = print(1.9, 0.95, (x, W, H) => { x.strokeStyle = "#0d5a3a"; x.lineWidth = 5; x.strokeRect(8, 8, W - 16, H - 16); x.beginPath(); x.arc(W / 2, H / 2, 30, 0, 7); x.stroke(); font(x, 800, 40, "#0d5a3a", "center"); x.fillText("₦", W / 2, H / 2 + 2); }); f.rotation.x = -Math.PI / 2; f.position.y = 0.745; g.add(f);
    for (let i = 0; i < 3; i++) g.add(cyl(0.34, 0.34, 0.12, own("#f2b93b", 0.3, { metalness: 0.35 }), 1.2, 0.07 + i * 0.13, 0.72, 40)); return g; },
  airtime() { const g = new THREE.Group(), b = box(1.05, 1.9, 0.2, 0.18, "#22302b", -0.3, 1.0, 0); g.add(b, box(0.92, 1.66, 0.04, 0.02, own("#9fe3c0", 0.4, { emissive: "#58c592", emissiveIntensity: 0.35 }), -0.3, 1.02, 0.1));
    [0.34, 0.6, 0.9, 1.24].forEach((h, i) => g.add(box(0.2, h, 0.2, 0.06, i < 3 ? "#c8f169" : "#e8f7c4", 0.52 + i * 0.28, h / 2 + 0.05, 0.15))); return g; },
  rice() { const g = new THREE.Group(); for (const [x, z, r] of [[-0.5, -0.15, 0.1], [0.55, 0.1, -0.12]]) { const s = new THREE.Group(), b = box(1.05, 1.42, 0.72, 0.3, "#f4e3bd", 0, 0.72, 0), t = cyl(0.36, 0.2, 0.26, "#eed7a6", 0, 1.5, 0), k = mesh(new THREE.TorusGeometry(0.2, 0.05, 10, 24), mat("#c8583a"), 0, 1.4, 0); k.rotation.x = Math.PI / 2;
      const p = print(0.9, 0.7, (c, W, H) => { font(c, 900, 32, "#a5432a", "center"); c.fillText("RICE", W / 2, H / 2 - 8); c.fillRect(18, H - 20, W - 36, 5); }); p.position.set(0, 0.72, 0.366); s.add(b, t, k, p); s.position.set(x, 0, z); s.rotation.y = r; g.add(s); } return g; },
  invoice() { const g = new THREE.Group(), b = box(1.5, 2.0, 0.09, 0.04, "#fffaf0", 0, 1.05, 0), p = print(1.5, 2.0, (x, W, H) => { font(x, 800, 25, "#0b3527"); x.fillText("INVOICE", 18, 30); x.fillStyle = "#b9cbbf"; for (let i = 0; i < 4; i++) { x.fillRect(18, 58 + i * 21, 74 - (i % 2) * 18, 7); x.fillRect(W - 48, 58 + i * 21, 30, 7); } x.fillStyle = "#1f7a55"; x.fillRect(18, 150, W - 36, 3); font(x, 800, 25, "#1f7a55", "right"); x.fillText("₦50,000", W - 18, 174); }); p.position.set(0, 1.05, 0.05); const s = group(b, p); s.rotation.x = -0.16; g.add(s, box(1.7, 0.12, 0.6, 0.05, "#c8583a", 0, 0.06, -0.08)); return g; },
};

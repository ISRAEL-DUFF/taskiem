// The 3D parts of the page: the phones (a drifting wall in the hero, then one
// phone at a time through the day) and the mark at the close. Built into
// ../stage.js by `node build.mjs`.
import * as T from 'three';

const W = 1, H = 2.105, R = 0.163;
const clamp = (x, a = 0, b = 1) => Math.min(b, Math.max(a, x));
const mix = (a, b, t) => a + (b - a) * t;
const ss = (a, b, x) => { x = clamp((x - a) / (b - a)); return x * x * (3 - 2 * x); };

function rounded(w, h, q) {
  const s = new T.Shape(), x = -w / 2, y = -h / 2, P = Math.PI;
  s.moveTo(x + q, y); s.lineTo(x + w - q, y); s.absarc(x + w - q, y + q, q, -P / 2, 0);
  s.lineTo(x + w, y + h - q); s.absarc(x + w - q, y + h - q, q, 0, P / 2);
  s.lineTo(x + q, y + h); s.absarc(x + q, y + h - q, q, P / 2, P);
  s.lineTo(x, y + q); s.absarc(x + q, y + q, q, P, P * 1.5);
  return s;
}

function makeRenderer(canvas) {
  const r = new T.WebGLRenderer({ canvas, antialias: true, alpha: true, powerPreference: 'high-performance' });
  r.toneMapping = T.ACESFilmicToneMapping; r.toneMappingExposure = 1.05;
  return r;
}

// Soft boxes around the scene, seen only in the metal and the glass.
function studio(r) {
  const s = new T.Scene(); s.background = new T.Color(0x0a1410);
  const box = (x, y, z, w, h, c, k) => {
    const m = new T.Mesh(new T.PlaneGeometry(w, h), new T.MeshBasicMaterial({ color: new T.Color(c).multiplyScalar(k), side: T.DoubleSide }));
    m.position.set(x, y, z); m.lookAt(0, 0, 0); s.add(m);
  };
  box(-6, 3, 4, 2.2, 9, 0xffffff, 9); box(7, 2, 1, 1.4, 9, 0xe9ffe0, 10); box(0, 8, 0, 8, 3, 0xffffff, 5);
  box(3, -6, 5, 9, 2, 0xbfe8d2, 1.6); box(-3, 1, -7, 3, 8, 0xdff5c0, 4); box(-9, 0, 0, 6, 8, 0xffffff, 2.2); box(9, 0, -1, 6, 8, 0xffffff, 2.2);
  return new T.PMREMGenerator(r).fromScene(s, 0.03).texture;
}

function phoneKit() {
  const body = new T.ExtrudeGeometry(rounded(W - 0.03, H - 0.03, R - 0.015), { depth: 0.07, bevelEnabled: true, bevelThickness: 0.017, bevelSize: 0.015, bevelSegments: 5, curveSegments: 22 });
  body.translate(0, 0, -0.052);
  const glass = new T.ShapeGeometry(rounded(W - 0.024, H - 0.024, R - 0.012), 22);
  const sw = W - 0.068, sh = sw * 844 / 390, screen = new T.ShapeGeometry(rounded(sw, sh, R - 0.034), 22);
  const p = screen.attributes.position, u = screen.attributes.uv;
  for (let i = 0; i < p.count; i++) u.setXY(i, p.getX(i) / sw + 0.5, p.getY(i) / sh + 0.5);
  const buttons = [[-0.505, 0.52, 0.1], [-0.505, 0.33, 0.17], [-0.505, 0.12, 0.17], [0.505, 0.28, 0.27]].map(([x, y, h]) => { const g = new T.BoxGeometry(0.012, h, 0.026); g.translate(x, y, -0.016); return g; });
  return () => {
    const g = new T.Group(), mats = [], M = m => { m.transparent = true; mats.push(m); return m; };
    const metal = M(new T.MeshStandardMaterial({ color: 0xc3ccc6, metalness: 1, roughness: 0.3 }));
    g.add(new T.Mesh(body, metal)); for (const b of buttons) g.add(new T.Mesh(b, metal));
    const add = (geo, m, z) => { const x = new T.Mesh(geo, m); x.position.z = z; g.add(x); return m; };
    add(glass, M(new T.MeshBasicMaterial({ color: 0x020403, toneMapped: false })), 0.0372);
    const face = add(screen, M(new T.MeshBasicMaterial({ color: 0x0d3b2e, toneMapped: false })), 0.0384);
    const sheen = add(glass, new T.MeshStandardMaterial({ color: 0, roughness: 0.12, transparent: true, blending: T.AdditiveBlending, depthWrite: false, envMapIntensity: 0.16 }), 0.0396);
    g.userData = { mats, metal, face, sheen, on: 0 };
    return g;
  };
}

// Several of the app's screens played on one phone, with the taps.
// frames: [{src, tap: [x, y], how, hold}] in the app's own 390 by 844 points.
function film(frames, ready) {
  const c = document.createElement('canvas'); c.width = 780; c.height = 1688;
  const x = c.getContext('2d'), im = frames.map(f => { const i = new Image(); i.src = f.src; return i; });
  const t = new T.CanvasTexture(c); t.colorSpace = T.SRGBColorSpace; t.anisotropy = 8;
  let n = 0, at = 0, drawn = -1;
  Promise.all(im.map(i => i.decode())).then(() => { x.drawImage(im[0], 0, 0, 780, 1688); t.needsUpdate = true; ready(t); }).catch(() => {});
  const ease = p => 1 - Math.pow(1 - p, 3.2);
  return {
    reset() { n = 0; at = 0; drawn = -1; },
    tick(dt) {
      if (!im[0].complete) return;
      at += dt;
      const f = frames[n], hold = f.hold || 1.1, tapping = f.tap ? at - hold : -1, go = f.tap ? hold + 0.62 : hold, len = f.how === 'fade' ? 0.28 : 0.6;
      if (at < hold && drawn === n) return;
      const p = clamp((at - go) / len), next = im[(n + 1) % im.length];
      if (p <= 0) {
        x.drawImage(im[n], 0, 0, 780, 1688);
        if (tapping > 0) {
          const k = clamp(tapping / 0.62), r = mix(92, 40, clamp(k * 2.2)) + Math.max(0, k - 0.6) * 90;
          x.globalAlpha = (k < 0.6 ? clamp(k * 3) : 1 - (k - 0.6) / 0.4) * 0.5; x.fillStyle = f.lime ? '#c8f169' : '#101613';
          x.beginPath(); x.arc(f.tap[0] * 2, f.tap[1] * 2, r, 0, 7); x.fill(); x.globalAlpha = 1;
        }
      } else {
        const e = ease(p);
        if (f.how === 'push') { x.drawImage(im[n], -200 * e, 0, 780, 1688); x.fillStyle = `rgba(0,0,0,${0.18 * e})`; x.fillRect(0, 0, 780, 1688); x.drawImage(next, 780 * (1 - e), 0, 780, 1688); }
        else if (f.how === 'pop') { x.drawImage(next, -200 * (1 - e), 0, 780, 1688); x.drawImage(im[n], 780 * e, 0, 780, 1688); }
        else { x.drawImage(im[n], 0, 0, 780, 1688); x.globalAlpha = e; x.drawImage(next, 0, f.how === 'up' ? 60 * (1 - e) : 0, 780, 1688); x.globalAlpha = 1; }
        if (p >= 1) { n = (n + 1) % im.length; at = 0; }
      }
      drawn = p >= 1 || tapping > 0 ? -1 : n; t.needsUpdate = true;
    },
  };
}

// day: the phones of the day in order, each {src} or {frames}; more: the
// other screens on the hero's wall. at() says where the reader is: 0 at the
// hero, 1 to day.length at each moment.
export function phones(canvas, { day, more, at, still }) {
  const r = makeRenderer(canvas), scene = new T.Scene(), cam = new T.PerspectiveCamera(26, 1, 0.1, 60);
  scene.environment = studio(r);
  const make = phoneKit(), ld = new T.TextureLoader(), all = [...day, ...more], films = [];
  const list = all.map((s, i) => {
    const g = make(), u = g.userData, put = t => { u.face.map = t; u.on = 1; u.face.needsUpdate = true; dirty = 1; go(); };
    u.src = () => s.frames ? films.push([i, film(s.frames, put)]) : ld.load(s.src, t => { t.colorSpace = T.SRGBColorSpace; t.anisotropy = r.capabilities.getMaxAnisotropy(); put(t); });
    scene.add(g); return g;
  });
  // The wall: four columns; the day's phones sit where they are seen first.
  const COLS = 4, ROWS = Math.ceil(all.length / COLS), PX = 1.2, PY = 2.32, SPAN = ROWS * PY;
  const wall = new T.Object3D(), slot = new T.Object3D(); wall.add(slot); scene.add(wall);
  const order = [1, 6, 4, 2, 9, 0, 3, 5, 7, 8, 10, 11, 12, 13, 14, 15];
  let w = 0, h = 0, pos = 0, mx = 0, my = 0, tx = 0, ty = 0, seen = true, raf = 0, last = 0, t = 0, dirty = 1, wasFilm = false;
  const size = () => { const b = canvas.getBoundingClientRect(); if (!b.width) return; w = b.width; h = b.height; r.setPixelRatio(Math.min(devicePixelRatio || 1, 2)); r.setSize(w, h, false); cam.aspect = w / h; cam.updateProjectionMatrix(); dirty = 1; go(); };
  const wp = new T.Vector3(), wq = new T.Quaternion(), dp = new T.Vector3(), dq = new T.Quaternion(), eu = new T.Euler();
  function frame(now) {
    raf = 0; if (!seen || !w) return;
    const dt = Math.min(0.1, (now - (last || now - 16)) / 1000); last = now; if (!still) t += dt;
    const f = k => 1 - Math.exp(-dt * k), target = at();
    pos = still ? Math.round(target) : pos + (target - pos) * f(8); if (Math.abs(target - pos) < 0.0004) pos = target;
    mx += (tx - mx) * f(3); my += (ty - my) * f(3);
    const wide = w > 900 && w / h > 1.05, e = ss(0, 1, pos), ch = Math.max(0, pos - 1);
    cam.position.set(0, 0, wide ? 5.6 : 6.9); cam.lookAt(0, 0, 0);
    const vh = 2 * Math.tan(cam.fov * Math.PI / 360) * cam.position.z, vw = vh * cam.aspect;
    const k = wide ? 0.66 : 0.5;
    wall.position.set(wide ? vw * 0.285 : vw * 0.12, wide ? -0.02 : -vh * 0.34, -0.5 - e * 1.2);
    wall.rotation.set(-0.72 - my * 0.03, 0.3 + mx * 0.05, 0.42); wall.scale.setScalar(k);
    list.forEach((g, i) => {
      const u = g.userData, o = order[i] ?? i, col = o % COLS, row = Math.floor(o / COLS), dir = col % 2 ? -1 : 1;
      let y = (row - (ROWS - 1) / 2) * PY + (col % 2) * PY * 0.42 + dir * t * 0.085;
      y = ((y + SPAN / 2) % SPAN + SPAN) % SPAN - SPAN / 2;
      slot.position.set((col - (COLS - 1) / 2) * PX, y, 0); slot.updateWorldMatrix(true, false);
      slot.getWorldPosition(wp); slot.getWorldQuaternion(wq);
      let edge = 1 - ss(SPAN / 2 - 0.75, SPAN / 2 - 0.05, Math.abs(y)), alpha, dim = mix(0.74, 1, edge), sc = k, shine = 0.03;
      if (i < day.length) {
        const d = i - ch, a = Math.abs(d), sg = Math.sign(d), s1 = wide ? 1 : Math.min(1, vh * 0.475 / H), lift = ss(0.05, 0.95, e);
        dp.set(wide ? vw * 0.2 : 0, (wide ? -vh * 0.012 : vh * 0.155) - sg * Math.pow(Math.min(a, 1.3), 1.25) * vh * 1.16 + Math.sin(t * 0.7 + i) * 0.016, -Math.min(a, 1) * 0.6);
        dq.setFromEuler(eu.set(0.03 - my * 0.05, (wide ? -0.34 : -0.2) + d * 1.1 + mx * 0.12, wide ? 0.035 : 0.014));
        wp.lerp(dp, lift); wq.slerp(dq, lift); sc = mix(k, s1, lift);
        const day1 = 1 - ss(0.92, 1.05, a); shine = mix(0.03, 0.16, lift); alpha = i === 0 ? mix(edge, day1, lift) : pos < 1 ? mix(edge * (1 - ss(0.1, 0.55, e)), day1, ss(0.8, 1, e)) : day1; dim = mix(dim, 1, lift);
      } else { alpha = edge * (1 - ss(0.1, 0.6, e)); wp.z -= e * 0.8; }
      g.position.copy(wp); g.quaternion.copy(wq); g.scale.setScalar(sc);
      g.visible = alpha > 0.004; for (const m of u.mats) m.opacity = alpha; u.sheen.opacity = alpha; u.sheen.envMapIntensity = shine;
      u.face.color.setScalar(u.on ? dim : 0.1); u.metal.color.setHex(0xc3ccc6).multiplyScalar(dim);
      g.renderOrder = i < day.length ? 100 - Math.abs(i - ch) : o;
    });
    for (const [i, x] of films) { const on = pos > 0.6 && Math.abs(i - ch) < 0.5; if (on && !wasFilm) x.reset(); wasFilm = on; if (on && !still) x.tick(dt); }
    r.render(scene, cam); if (!still || dirty) { dirty = 0; go(); }
  }
  const go = () => { if (!raf && seen) raf = requestAnimationFrame(frame); };
  new ResizeObserver(size).observe(canvas); size();
  list.forEach((g, i) => setTimeout(g.userData.src, i * 40));
  new IntersectionObserver(x => { seen = x[0].isIntersecting; last = 0; go(); }).observe(canvas);
  addEventListener('scroll', go, { passive: true });
  if (!still && matchMedia('(hover:hover)').matches) addEventListener('pointermove', v => { tx = v.clientX / innerWidth * 2 - 1; ty = v.clientY / innerHeight * 2 - 1; }, { passive: true });
  return { go };
}

// A line of width q along points, as a shape with round ends.
function stroke(pts, q) {
  const L = [], Rr = [], n = pts.length;
  pts.forEach((p, i) => { const a = pts[Math.max(0, i - 1)], b = pts[Math.min(n - 1, i + 1)], d = b.clone().sub(a).normalize(); L.push(new T.Vector2(p.x - d.y * q / 2, p.y + d.x * q / 2)); Rr.push(new T.Vector2(p.x + d.y * q / 2, p.y - d.x * q / 2)); });
  const cap = (c, from) => Array.from({ length: 13 }, (_, i) => { const a = from - Math.PI * (i + 1) / 14; return new T.Vector2(c.x + Math.cos(a) * q / 2, c.y + Math.sin(a) * q / 2); });
  const ang = (a, b) => Math.atan2(b.y - a.y, b.x - a.x);
  return new T.Shape([...L, ...cap(pts[n - 1], ang(pts[n - 2], pts[n - 1]) + Math.PI / 2), ...Rr.reverse(), ...cap(pts[0], ang(pts[0], pts[1]) - Math.PI / 2)]);
}

// A rounded square with no point twice, so its bevel is clean.
function square(a, q) {
  const p = [], n = 24;
  [[1, 1, 0], [-1, 1, 1], [-1, -1, 2], [1, -1, 3]].forEach(([x, y, k]) => { for (let i = 0; i <= n; i++) { const t = (k + i / n) * Math.PI / 2; p.push(new T.Vector2(x * (a - q) + Math.cos(t) * q, y * (a - q) + Math.sin(t) * q)); } });
  return new T.Shape(p);
}

// The brand's own mark (docs/brand/relay), as a solid tile.
export function mark(canvas, { still }) {
  const r = makeRenderer(canvas), scene = new T.Scene(), cam = new T.PerspectiveCamera(24, 1, 0.1, 40); scene.environment = studio(r); cam.position.z = 6.2;
  const g = new T.Group(), v = (x, y) => new T.Vector2((x - 50) / 50, (50 - y) / 50), ext = (s, d, b) => new T.ExtrudeGeometry(s, { depth: d, bevelEnabled: true, bevelThickness: b, bevelSize: b, bevelOffset: -b, bevelSegments: 6, curveSegments: 40 });
  const tile = new T.Mesh(ext(square(1, 0.52), 0.24, 0.05), new T.MeshPhysicalMaterial({ color: 0x0f4a39, roughness: 0.38, clearcoat: 1, clearcoatRoughness: 0.12, envMapIntensity: 0.8 })); tile.position.z = -0.29; g.add(tile);
  const lime = new T.MeshPhysicalMaterial({ color: 0x9fd62e, roughness: 0.4, clearcoat: 0.5, envMapIntensity: 0.6, emissive: 0x9fe01c, emissiveIntensity: 0.32 });
  const stem = [v(42, 22), v(42, 40), v(42, 58)]; for (let i = 1; i <= 20; i++) { const t = i / 20, a = v(42, 58), b = v(42, 74), c = v(58, 74); stem.push(new T.Vector2((1 - t) ** 2 * a.x + 2 * t * (1 - t) * b.x + t * t * c.x, (1 - t) ** 2 * a.y + 2 * t * (1 - t) * b.y + t * t * c.y)); } stem.push(v(64, 74));
  for (const s of [stroke([v(27, 40), v(61, 40)], 0.22), stroke(stem, 0.22)]) g.add(new T.Mesh(ext(s, 0.05, 0.018), lime));
  const c = new T.Shape(); c.absarc(v(78, 74).x, v(78, 74).y, 0.14, 0, Math.PI * 2); g.add(new T.Mesh(ext(c, 0.05, 0.018), new T.MeshPhysicalMaterial({ color: 0xffffff, roughness: 0.3, clearcoat: 0.6, emissive: 0xffffff, emissiveIntensity: 0.5 })));
  scene.add(g); const sun = new T.DirectionalLight(0xffffff, 2.6); sun.position.set(-2.5, 3.5, 5); scene.add(sun, new T.AmbientLight(0xbfe8d2, 1.1));
  let w = 0, seen = false, raf = 0, last = 0, t = 0, mx = 0, tx = 0, my = 0, ty = 0;
  const size = () => { const b = canvas.getBoundingClientRect(); if (!b.width) return; w = b.width; r.setPixelRatio(Math.min(devicePixelRatio || 1, 2)); r.setSize(b.width, b.height, false); cam.aspect = b.width / b.height; cam.updateProjectionMatrix(); go(); };
  function frame(now) { raf = 0; if (!seen || !w) return; const dt = Math.min(0.1, (now - (last || now - 16)) / 1000); last = now; if (!still) t += dt; const f = 1 - Math.exp(-dt * 3); mx += (tx - mx) * f; my += (ty - my) * f;
    const b = canvas.getBoundingClientRect(), p = clamp((innerHeight - b.top) / (innerHeight + b.height)); g.rotation.set(0.12 + Math.sin(t * 0.5) * 0.05 + my * 0.12, mix(-1.5, 0.42, ss(0.05, 0.6, p)) + Math.sin(t * 0.4) * 0.16 - 0.5 + mx * 0.25, 0); g.position.y = Math.sin(t * 0.8) * 0.03; r.render(scene, cam); if (!still) go(); }
  const go = () => { if (!raf && seen) raf = requestAnimationFrame(frame); };
  new ResizeObserver(size).observe(canvas); size(); new IntersectionObserver(x => { seen = x[0].isIntersecting; last = 0; go(); }).observe(canvas); addEventListener('scroll', go, { passive: true });
  if (!still) addEventListener('pointermove', e => { tx = e.clientX / innerWidth * 2 - 1; ty = e.clientY / innerHeight * 2 - 1; }, { passive: true });
}

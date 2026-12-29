// The 3D parts of the page: the stage (an arc of phones at the opening, then one
// for each chapter), the chats, the path a sale takes, the gate a payment waits
// at, the school's gate, the report card, the wall of phones, the vault, the record
// that breaks when it is changed, the scraps that gather into a phone, the drum of
// promises, the letter that folds into its envelope, and the mark. Built into ../stage.js by `node build.mjs`.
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

// A material takes its own envMapIntensity only when the light is set on it,
// not when it comes from the scene.
function phoneKit(env) {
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
    const sheen = add(glass, new T.MeshStandardMaterial({ color: 0, roughness: 0.12, transparent: true, blending: T.AdditiveBlending, depthWrite: false, envMap: env, envMapIntensity: 0.16 }), 0.0396);
    g.userData = { mats, metal, face, sheen, on: 0 };
    return g;
  };
}

// Several of the app's screens played on one phone, with the taps.
// frames: [{src, tap: [x, y], how, hold}] in the app's own 390 by 844 points.
// With end, it stops on the last one and calls it, in place of starting again.
function film(frames, ready, end) {
  const c = document.createElement('canvas'); c.width = 780; c.height = 1688;
  const x = c.getContext('2d'), im = frames.map(f => { const i = new Image(); i.src = f.src; return i; });
  const t = new T.CanvasTexture(c); t.colorSpace = T.SRGBColorSpace; t.anisotropy = 8;
  let n = 0, at = 0, drawn = -1;
  Promise.all(im.map(i => i.decode())).then(() => { x.drawImage(im[0], 0, 0, 780, 1688); t.needsUpdate = true; ready(t); }).catch(() => {});
  const ease = p => 1 - Math.pow(1 - p, 3.2);
  return {
    reset() { n = 0; at = 0; drawn = -1; },
    get on() { return n; },
    last() { n = im.length - 1; at = 0; Promise.all(im.map(i => i.decode())).then(() => { x.drawImage(im[n], 0, 0, 780, 1688); t.needsUpdate = true; ready(t); }).catch(() => {}); },
    tick(dt) {
      if (!im[0].complete) return;
      at += dt;
      const f = frames[n], hold = f.hold || 1.1, tapping = f.tap ? at - hold : -1, go = f.tap ? hold + 0.62 : hold, len = f.how === 'fade' ? 0.28 : 0.6;
      if (at < hold && drawn === n) return;
      if (end && n === im.length - 1 && drawn === n) { end(); return; }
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
        // a page read further down: all but the status bar moves up, by one screen
        else if (f.how === 'roll') { x.drawImage(im[n], 0, 0, 780, 1688); x.save(); x.beginPath(); x.rect(0, 108, 780, 1580); x.clip(); x.drawImage(im[n], 0, -1580 * e, 780, 1688); x.beginPath(); x.rect(0, 1688 - 1580 * e, 780, 1580 * e); x.clip(); x.drawImage(next, 0, 1580 * (1 - e), 780, 1688); x.restore(); }
        else { x.drawImage(im[n], 0, 0, 780, 1688); x.globalAlpha = e; x.drawImage(next, 0, f.how === 'up' ? 60 * (1 - e) : 0, 780, 1688); x.globalAlpha = 1; }
        if (p >= 1) { n = (n + 1) % im.length; at = 0; }
      }
      drawn = p >= 1 || tapping > 0 ? -1 : n; t.needsUpdate = true;
    },
  };
}

// What every canvas of phones shares: the renderer, the light, the camera, a
// loader that keeps pictures small on small screens, and a loop that runs only
// while the canvas is on the screen.
function set(canvas, still, draw) {
  const r = makeRenderer(canvas), scene = new T.Scene(), cam = new T.PerspectiveCamera(26, 1, 0.1, 60), ld = new T.ImageLoader(), small = innerWidth <= 900;
  scene.environment = studio(r);
  const o = { r, scene, cam, w: 0, h: 0, t: 0, mx: 0, my: 0, dt: 0, wide: true, vw: 1, vh: 1 };
  let tx = 0, ty = 0, seen = false, raf = 0, last = 0, again = 0;
  o.ease = k => 1 - Math.exp(-o.dt * k);
  o.view = z => { cam.position.set(0, 0, z); cam.lookAt(0, 0, 0); o.vh = 2 * Math.tan(cam.fov * Math.PI / 360) * z; o.vw = o.vh * cam.aspect; };
  o.go = () => { again = 1; if (!raf && seen) raf = requestAnimationFrame(frame); };
  o.put = (g, map) => { const u = g.userData; u.face.map = map; u.on = 1; u.face.needsUpdate = true; o.go(); };
  o.load = (g, src) => ld.load(src, im => {
    let from = im; if (small) { from = document.createElement('canvas'); from.width = 640; from.height = 1385; from.getContext('2d').drawImage(im, 0, 0, 640, 1385); }
    const x = new T.CanvasTexture(from); x.colorSpace = T.SRGBColorSpace; x.anisotropy = r.capabilities.getMaxAnisotropy(); o.put(g, x);
  });
  o.show = (g, alpha, dim, shine) => {
    const u = g.userData; g.visible = alpha > 0.004; for (const m of u.mats) m.opacity = alpha;
    u.sheen.opacity = alpha; u.sheen.envMapIntensity = shine; u.face.color.setScalar(u.on ? dim : 0.1); u.metal.color.setHex(0xc3ccc6).multiplyScalar(dim);
  };
  const size = () => { const b = canvas.getBoundingClientRect(); if (!b.width) return; o.w = b.width; o.h = b.height; o.wide = o.w > 900 && o.w / o.h > 1.05; r.setPixelRatio(Math.min(devicePixelRatio || 1, 2)); r.setSize(o.w, o.h, false); cam.aspect = o.w / o.h; cam.updateProjectionMatrix(); o.go(); };
  function frame(now) {
    raf = 0; if (!seen || !o.w) return; again = 0;
    o.dt = Math.min(0.1, (now - (last || now - 16)) / 1000); last = now; if (!still) o.t += o.dt;
    o.mx += (tx - o.mx) * o.ease(3); o.my += (ty - o.my) * o.ease(3);
    draw(o); r.render(scene, cam); if (!still || again) o.go();
  }
  o.start = () => {
    new ResizeObserver(size).observe(canvas); size();
    new IntersectionObserver(x => { seen = x[0].isIntersecting; last = 0; o.go(); }).observe(canvas);
    addEventListener('scroll', o.go, { passive: true });
    if (!still && matchMedia('(hover:hover)').matches) addEventListener('pointermove', v => { tx = v.clientX / innerWidth * 2 - 1; ty = v.clientY / innerHeight * 2 - 1; }, { passive: true });
  };
  return o;
}

// The help site's stage: an arc of phones at the opening that turns with the
// headline, then one phone for each chapter, travelling with the page.
// at() is 0 at the opening and 1 to N at each chapter; spin() counts headlines;
// under() is how far down the opening's words end, in pixels, and the phones hang
// from there on any screen; ready() is called once the first ones have a picture.
export function stage(canvas, { list, at, spin, under, ready, still }) {
  const N = list.length, films = []; let pos = 0, sp = 0;
  const o = set(canvas, still, () => {
    const target = at(), sT = spin(), { mx, my, wide, t } = o;
    pos = still ? Math.round(target) : pos + (target - pos) * o.ease(9); if (Math.abs(target - pos) < 0.0004) pos = target;
    sp += (sT - sp) * (still ? 1 : o.ease(3.6));
    const e = ss(0, 1, pos), ch = Math.max(0, pos - 1); let q = ((sp % N) + N) % N; if (q > N / 2 && e > 0) q -= N; const k = e > 0 ? q * (1 - e) + ch : sp;
    o.view(wide ? mix(6.35, 5.55, e) : mix(8.3, 6.9, e)); const { vw, vh } = o;
    const gx = wide ? mix(0, vw * 0.21, Math.min(1, e * 2.2)) : 0, top = Math.min(0.8, under() / o.h + (wide ? 0.055 : 0.045)), g0 = vh * (0.5 - top) - H / 2 * (wide ? 1.03 : 1), gy = mix(g0, wide ? -vh * 0.015 : vh * 0.155, e), gs = wide ? 1 : mix(1, Math.min(1, vh * 0.475 / H), e);
    phones.forEach((g, i) => {
      const d = ((i - k) % N + N * 1.5) % N - N / 2, a = Math.abs(d), sg = Math.sign(d) || 1;
      const hx = sg * (1 - Math.pow(1 - Math.min(a, 3) / 3, 1.35)) * 3.35, cy = -sg * Math.pow(Math.min(a, 1.3), 1.25) * vh * 1.14;
      g.position.set(gx + hx * (1 - e) * (1 + e * 1.5), gy + mix(-a * 0.02, cy, e) + Math.sin(t * 0.7 + i * 1.9) * 0.018, mix(-a * 0.8, -Math.min(a, 1) * 0.7, e));
      g.rotation.set(mix(-0.1, 0.03, e) - my * 0.05, mix(-d * 0.24, -0.34 + d * 1.15, e) + mx * 0.11, mix(-d * 0.012, 0.035 * (wide ? 1 : 0.4), e)); g.scale.setScalar(gs);
      o.show(g, mix(1 - ss(2.3, 2.95, a), 1 - ss(0.9, 1.05, a), Math.min(1, e * 2.2)), mix(1 - Math.min(a, 3) * 0.23, 1, e), mix(0.4, 0.16, e)); g.renderOrder = -a;
    });
    for (const [i, x] of films) { const on = pos > 0.6 && Math.abs(i - ch) < 0.5; if (on && !x.was) x.reset(); x.was = on; if (on && !still) x.tick(o.dt); }
  });
  const put = o.put; let left = 2; o.put = (g, map) => { put(g, map); if (g.renderOrder >= -1.5 && !--left) ready(); };
  const make = phoneKit(o.scene.environment), phones = list.map((s, i) => { const g = make(); o.scene.add(g); setTimeout(() => s.frames ? films.push([i, film(s.frames, t => o.put(g, t))]) : o.load(g, s.src), i < 2 || i > N - 3 ? 0 : 350); return g; });
  o.start(); return o;
}

// The chats: one phone for each chat app, and the picked one comes forward and
// plays its conversation. pick() is the one in front; tell(i, n) says that phone
// i has reached message n, and done() that the conversation in front has ended.
export function chats(canvas, { list, pick, tell, done, still }) {
  const N = list.length; let k = pick(), was = -1, told = '';
  const o = set(canvas, still, () => {
    const { mx, my, wide, t } = o, now = pick(); let d0 = ((now - k) % N + N * 1.5) % N - N / 2; k += d0 * (still ? 1 : o.ease(4.2));
    o.view(wide ? 5.5 : 6); const { vw, vh } = o, x0 = wide ? -vw * 0.245 : 0, s = Math.min(1.06, vh * (wide ? 0.84 : 0.9) / H), out = wide ? Math.min(0.98, -0.47 * s - x0 - 0.01) : 0.8; // the words begin at the middle
    if (now !== was) { was = now; if (!still) films[now].reset(); told = ''; }
    phones.forEach((g, i) => {
      const d = ((i - k) % N + N * 1.5) % N - N / 2, a = Math.min(1, Math.abs(d)), sg = Math.sign(d) || 1, e = ss(0, 1, a);
      g.position.set(x0 + sg * Math.sin(a * Math.PI / 2) * out, Math.sin(t * 0.75 + i * 2.1) * 0.02 - e * 0.03, -e * 1.5);
      g.rotation.set(0.015 - my * 0.05, mix(0.2, sg * -0.3, e) + mx * 0.13, mix(-0.025, sg * -0.045, e)); g.scale.setScalar(s);
      o.show(g, 1, mix(1, 0.5, e), mix(0.18, 0.2, e)); g.renderOrder = -e;
    });
    if (still) return;
    if (Math.abs(d0) < 0.35) films[now].tick(o.dt);
    if (told !== now + ':' + films[now].on) { told = now + ':' + films[now].on; tell(now, films[now].on); }
  });
  const make = phoneKit(o.scene.environment), phones = list.map(() => { const g = make(); o.scene.add(g); return g; });
  const films = list.map((fr, i) => film(fr, t => o.put(phones[i], t), () => { if (pick() === i) done(); }));
  films.forEach((f, i) => { if (still || i !== k) f.last(); });
  o.start(); return o;
}

// The path: the app's screens as sheets of glass standing on a dark floor, one
// behind the other, and a line of light that runs from each to the next. The
// reader walks along it. at() is 0 at the first sheet and N - 1 at the last.
export function path(canvas, { list, at, still }) {
  const N = list.length, SH = 844 / 390, SEG = 90, GAP = 0.075; let k = 0;
  const x = (d, w) => w ? (d > 0 ? -0.62 * d + 0.05 * d * d : -d * 1.5) : (d > 0 ? 0.5 * d : -d * -0.9), z = d => d > 0 ? -1.75 * d : -d * 2.3;
  const soft = (stops, w, h, round) => { const c = document.createElement('canvas'); c.width = w; c.height = h; const g2 = c.getContext('2d'), g = round ? g2.createRadialGradient(w / 2, h / 2, 0, w / 2, h / 2, w / 2) : g2.createLinearGradient(0, 0, 0, h); stops.forEach(([a, b]) => g.addColorStop(a, b)); g2.fillStyle = g; g2.fillRect(0, 0, w, h); return new T.CanvasTexture(c); };
  const o = set(canvas, still, () => {
    const { mx, my, wide, cam } = o, to = at(); k = still ? Math.round(to) : k + (to - k) * o.ease(7);
    o.view(wide ? 5.7 : 7.6); const { vw, vh } = o, x0 = wide ? vw * 0.215 : 0, size = wide ? Math.min(1, vh * 0.7 / SH) : Math.min(1, vh * 0.41 / SH), floor = wide ? -vh * 0.345 : -vh * 0.135;
    cam.position.set(mx * 0.14, 0.3 - my * 0.06, cam.position.z); cam.lookAt(0, 0.02, 0);
    // The light runs ahead: it reaches the next sheet before the reader does.
    const near = Math.min(N - 1, Math.floor(k) + ss(0.05, 0.55, k - Math.floor(k))), lit = near - k;
    sheets.forEach((g, i) => {
      const d = i - k, u = g.userData, on = 1 - clamp(Math.abs(i - near) * 2.2), a = (1 - ss(2.6, 4.6, d)) * (1 - ss(0.18, 0.62, -d)), dim = mix(1, 0.3, ss(0, 1.6, d));
      g.position.set(x0 + x(d, wide), floor + GAP + size * SH / 2, z(d)); g.rotation.set(0, (wide ? -0.27 : -0.16) + (d > 0 ? Math.min(d, 2) * 0.2 : d * 0.5) + mx * 0.08, 0); g.scale.setScalar(size);
      g.visible = a > 0.004; u.edge.opacity = u.face.opacity = a; u.face.color.setScalar(u.on ? dim : 0.08); u.edge.color.setHex(0xb9c6be).lerp(LIME, on * 0.9).multiplyScalar(mix(dim, 1, on)); u.edge.emissive.copy(LIME).multiplyScalar(on * 0.55);
      u.back.opacity = a * 0.3; u.back.color.copy(u.face.color); g.renderOrder = -d;
    });
    const p = line.geometry.attributes.position, c = line.geometry.attributes.color, from = Math.max(-0.7, -k), till = N - 1 - k;
    for (let i = 0; i <= SEG; i++) {
      const d = mix(from, Math.min(till, 5.5), i / SEG), w = 0.011 + 0.004 * Math.max(0, d), far = (1 - ss(2.2, 5, d)) * ss(-0.7, -0.3, d), hot = d <= lit ? 1 : 0.13, v = far * hot;
      p.setXYZ(i * 2, x0 + x(d, wide) - w, floor, z(d) + 0.1); p.setXYZ(i * 2 + 1, x0 + x(d, wide) + w, floor, z(d) + 0.1);
      for (const j of [0, 1]) c.setXYZ(i * 2 + j, LIME.r * v, LIME.g * v, LIME.b * v);
    }
    p.needsUpdate = c.needsUpdate = true;
    spark.position.set(x0 + x(lit, wide), floor + 0.01, z(lit) + 0.12); spark.scale.setScalar(0.2 + Math.sin(o.t * 2.2) * 0.012);
    pool.position.set(x0 + x(lit, wide), floor - 0.004, z(lit)); pool.scale.set(4.4, 2.6, 1); pool.material.opacity = 0.3;
  });
  const LIME = new T.Color(0xc8f169), slab = new T.ExtrudeGeometry(rounded(0.99, SH - 0.01, 0.125), { depth: 0.03, bevelEnabled: true, bevelThickness: 0.008, bevelSize: 0.008, bevelSegments: 3, curveSegments: 20 }); slab.translate(0, 0, -0.038);
  const face = new T.ShapeGeometry(rounded(1, SH, 0.13), 20), fp = face.attributes.position, fu = face.attributes.uv; for (let i = 0; i < fp.count; i++) fu.setXY(i, fp.getX(i) + 0.5, fp.getY(i) / SH + 0.5);
  const fade = soft([[0, '#000'], [0.62, '#000'], [1, '#fff']], 4, 128), glow = (map, op) => new T.Mesh(new T.PlaneGeometry(1, 1), new T.MeshBasicMaterial({ map, transparent: true, opacity: op, blending: T.AdditiveBlending, depthWrite: false, toneMapped: false }));
  const sheets = list.map((src, i) => {
    const g = new T.Group(), edge = new T.MeshStandardMaterial({ metalness: 0.9, roughness: 0.28, transparent: true, emissive: 0 }), front = new T.MeshBasicMaterial({ transparent: true, toneMapped: false }), back = new T.MeshBasicMaterial({ transparent: true, toneMapped: false, alphaMap: fade, depthWrite: false, side: T.DoubleSide });
    const m = new T.Mesh(face, front), b = new T.Mesh(face, back); m.position.z = 0.0025; b.scale.y = -1; b.position.y = -SH - GAP * 2; g.add(new T.Mesh(slab, edge), m, b);
    g.userData = { edge, face: front, back, on: 0 }; o.scene.add(g); setTimeout(() => { o.load(g, src); }, i * 60); return g;
  });
  const put = o.put; o.put = (g, map) => { g.userData.back.map = map; g.userData.back.needsUpdate = true; put(g, map); };
  const geo = new T.BufferGeometry(), idx = []; geo.setAttribute('position', new T.BufferAttribute(new Float32Array((SEG + 1) * 6), 3)); geo.setAttribute('color', new T.BufferAttribute(new Float32Array((SEG + 1) * 6), 3));
  for (let i = 0; i < SEG; i++) idx.push(i * 2, i * 2 + 1, i * 2 + 2, i * 2 + 1, i * 2 + 3, i * 2 + 2); geo.setIndex(idx);
  const line = new T.Mesh(geo, new T.MeshBasicMaterial({ vertexColors: true, transparent: true, blending: T.AdditiveBlending, depthWrite: false, toneMapped: false, side: T.DoubleSide })); line.frustumCulled = false; o.scene.add(line);
  const spark = glow(soft([[0, '#fbffe9'], [0.1, '#d6f77f'], [0.26, '#4c651c'], [0.55, '#141c08'], [1, '#000']], 128, 128, 1), 1), pool = glow(soft([[0, '#7fae35'], [0.45, '#1c3a1c'], [1, '#000']], 128, 128, 1), 0.3); pool.rotation.x = -Math.PI / 2; o.scene.add(pool, spark);
  o.start(); return o;
}

// The gate: a payment comes along a line of light and stops at the phone. It goes
// on only when Approve is tapped, which is the frame numbered yes. words are the
// two sides of the tag it carries: while it waits, and once it has gone.
export function gate(canvas, { frames, yes, words, still }) {
  const LIME = new T.Color(0xc8f169), WAIT = new T.Color(0xf2fff4), SEG = 120; let go = 0, come = still ? 1 : 0, f = null, was = 0;
  const o = set(canvas, still, () => {
    const { mx, my, wide, t, dt } = o; o.view(5.9); const { vw, vh } = o, s = vh * (wide ? 0.88 : 0.93) / H, half = W * s / 2;
    if (!still && f) { f.tick(dt); const n = f.on; if (n < was) { go = 0; come = 0; } was = n; come = Math.min(1, come + dt / 1.5); if (n >= yes) go = Math.min(1, go + dt / 1.5); }
    const y = 0.02 * vh, stop = -half - (wide ? 0.68 : 0.1), end = wide ? half + 0.78 : vw / 2 + 0.4, x = go > 0 ? mix(stop, end, ss(0, 1, go)) : mix(-vw / 2 - 0.7, stop, 1 - Math.pow(1 - come, 3));
    phone.position.set(0, Math.sin(t * 0.7) * 0.012, 0); phone.rotation.set(-my * 0.05, Math.sin(t * 0.45) * 0.07 + mx * 0.16, 0); phone.scale.setScalar(s); o.show(phone, 1, 1, 0.16);
    const p = line.geometry.attributes.position, c = line.geometry.attributes.color, w = 0.0065;
    for (let i = 0; i <= SEG; i++) {
      const px = mix(-vw / 2 - 0.1, vw / 2 + 0.1, i / SEG), behind = px <= x, near = Math.exp(-Math.pow((px - x) * 2.2, 2)), v = (behind ? mix(0.5, 1, go) : 0.13) + near * 0.6, q = WAIT.clone().lerp(LIME, go > 0 ? 1 : 0.35);
      p.setXYZ(i * 2, px, y - w, -0.14); p.setXYZ(i * 2 + 1, px, y + w, -0.14); for (const j of [0, 1]) c.setXYZW(i * 2 + j, q.r, q.g, q.b, Math.min(1, v));
    }
    p.needsUpdate = c.needsUpdate = true;
    halo.position.set(x, y, -0.13); halo.scale.setScalar((wide ? 0.95 : 0.7) + Math.sin(t * 3) * 0.04); halo.material.opacity = 0.85;
    rim.position.set(0, 0, -0.5); rim.scale.set((wide ? 3.6 : 2) * s, (wide ? 2.3 : 2.1) * s, 1); rim.material.opacity = 0.34 + Math.sin(Math.min(1, go) * Math.PI) * 0.5;
    tag.visible = wide; tag.position.set(x, y, -0.12); const open = go > 0.5 ? 1 : 0; if (tag.userData.map !== open) { tag.userData.map = open; tag.material.map = maps[open]; tag.material.needsUpdate = true; }
  });
  const dab = stops => { const c = document.createElement('canvas'); c.width = c.height = 128; const g2 = c.getContext('2d'), g = g2.createRadialGradient(64, 64, 0, 64, 64, 64); stops.forEach(([a, b]) => g.addColorStop(a, b)); g2.fillStyle = g; g2.fillRect(0, 0, 128, 128); const m = new T.CanvasTexture(c); m.colorSpace = T.SRGBColorSpace; return m; };
  const glow = map => new T.Mesh(new T.PlaneGeometry(1, 1), new T.MeshBasicMaterial({ map, transparent: true, depthWrite: false, toneMapped: false }));
  const label = (txt, lime) => {
    const c = document.createElement('canvas'); c.width = 920; c.height = 176; const g = c.getContext('2d'), m = new T.CanvasTexture(c); m.colorSpace = T.SRGBColorSpace; m.anisotropy = 8;
    const draw = () => { g.clearRect(0, 0, 920, 176); g.fillStyle = lime ? '#c8f169' : '#ffffff'; g.textBaseline = 'middle'; g.textAlign = 'left'; g.font = '500 50px Inter, sans-serif'; const w2 = g.measureText(txt[1]).width; g.font = '600 62px Inter, sans-serif'; const w = g.measureText(txt[0]).width, all = w + 26 + w2, x0 = (920 - all) / 2; g.beginPath(); g.roundRect(x0 - 54, 8, all + 108, 160, 80); g.fill(); g.fillStyle = '#0d3b2e'; g.fillText(txt[0], x0, 92); g.fillStyle = lime ? '#0d3b2e' : '#5b675f'; g.font = '500 50px Inter, sans-serif'; g.fillText(txt[1], x0 + w + 26, 94); m.needsUpdate = true; o.go(); };
    draw(); document.fonts?.ready.then(draw); return m;
  };
  const geo = new T.BufferGeometry(), idx = []; geo.setAttribute('position', new T.BufferAttribute(new Float32Array((SEG + 1) * 6), 3)); geo.setAttribute('color', new T.BufferAttribute(new Float32Array((SEG + 1) * 8), 4));
  for (let i = 0; i < SEG; i++) idx.push(i * 2, i * 2 + 2, i * 2 + 1, i * 2 + 1, i * 2 + 2, i * 2 + 3); geo.setIndex(idx);
  const line = new T.Mesh(geo, new T.MeshBasicMaterial({ vertexColors: true, transparent: true, depthWrite: false, toneMapped: false, side: T.DoubleSide })); line.frustumCulled = false;
  const halo = glow(dab([[0, '#eaffb0'], [0.12, '#d2f580aa'], [0.4, '#c8f16938'], [1, '#c8f16900']])), rim = glow(dab([[0, '#a9e07a99'], [0.5, '#7ec26a3d'], [1, '#7ec26a00']]));
  const maps = [label(words[0], 0), label(words[1], 1)], tag = new T.Mesh(new T.PlaneGeometry(1.05, 0.2009), new T.MeshBasicMaterial({ map: maps[0], transparent: true, toneMapped: false })); tag.userData.map = 0;
  const phone = phoneKit(o.scene.environment)(); [rim, line, halo, tag, phone].forEach((m, i) => { m.renderOrder = i; o.scene.add(m); });
  if (still) o.load(phone, frames[yes - 1].src); else f = film(frames, t => o.put(phone, t));
  o.start(); return o;
}

// The school's gate: two leaves of bars with a light behind them, and the phone
// of the person who stands there. frames have a state each: 0 while a name is
// looked up, 1 to see the bursar, 2 cleared, when the gate opens. tell(state)
// says it as it changes.
export function door(canvas, { frames, tell, still }) {
  const HUE = [0x9fc9b0, 0xf2a24a, 0x9df08a].map(c => new T.Color(c)), hue = HUE[0].clone(), AX = 1.74; let open = 0, lit = 0, was = -1, f = null;
  const o = set(canvas, still, () => {
    const { mx, my, wide, t, dt } = o; o.view(6.4); const { vw, vh } = o;
    if (!still && f) f.tick(dt);
    const st = still ? 2 : frames[f.on].state; if (st !== was) { was = st; tell(st); }
    open += ((st === 2 ? 1 : 0) - open) * (still ? 1 : o.ease(st === 2 ? 1.9 : 3.4)); lit += ([0.34, 0.6, 1][st] - lit) * (still ? 1 : o.ease(3)); hue.lerp(HUE[st], still ? 1 : o.ease(4));
    const x0 = wide ? vw * 0.215 : 0, s = Math.min(0.98, vh * (wide ? 0.76 : 0.8) / H), floor = -vh * (wide ? 0.44 : 0.46);
    phone.position.set(x0, Math.sin(t * 0.7) * 0.014 - vh * (wide ? 0.012 : 0.03), 0.35); phone.rotation.set(0.01 - my * 0.05, -0.16 + Math.sin(t * 0.45) * 0.05 + mx * 0.16, 0.015); phone.scale.setScalar(s); o.show(phone, 1, 1, 0.16);
    gate.position.set(x0 * 1.24, floor * 1.2, -1.5); gate.rotation.y = -0.1 + mx * 0.05; gate.scale.setScalar(wide ? 1 : Math.min(1, vw * 0.88 / AX));
    leaves[0].rotation.y = open * 1.22; leaves[1].rotation.y = -open * 1.22;
    glow.position.set(x0 * 1.62, 0.05, -4.3); glow.scale.set(9.4 + open * 2.8, 6.8 + open * 1.6, 1); glow.material.color.copy(hue); glow.material.opacity = lit * 0.82;
    core.position.set(x0 * 1.6, 0.02, -4.2); core.scale.set(0.5 + open * 3.7, 5.6, 1); core.material.color.copy(hue).lerp(WHITE, 0.45); core.material.opacity = 0.16 + lit * 0.62;
    pool.position.set(x0 * 1.2, floor * 1.18, -1.1); pool.scale.set(4.2 + open * 1.8, 1, 2.4 + open * 1.5); pool.material.color.copy(hue); pool.material.opacity = lit * 0.5;
    back.position.set(x0 * 1.3, 1.1, -3.4); back.color.copy(hue); back.intensity = 26 * lit; side.position.set(x0 - 2.4, 1.6, 1.2); side.color.copy(hue); side.intensity = 9 * lit;
  });
  const WHITE = new T.Color(0xffffff);
  const dab = (stops, wide) => { const c = document.createElement('canvas'); c.width = c.height = 128; const g2 = c.getContext('2d'), g = wide ? g2.createLinearGradient(0, 0, 128, 0) : g2.createRadialGradient(64, 64, 0, 64, 64, 64); stops.forEach(([a, b]) => g.addColorStop(a, b)); g2.fillStyle = g; g2.fillRect(0, 0, 128, 128); if (wide) { const v = g2.createLinearGradient(0, 0, 0, 128); v.addColorStop(0, '#0000'); v.addColorStop(0.3, '#000'); v.addColorStop(0.75, '#000'); v.addColorStop(1, '#0000'); g2.globalCompositeOperation = 'destination-in'; g2.fillStyle = v; g2.fillRect(0, 0, 128, 128); } return new T.CanvasTexture(c); };
  const light = map => new T.Mesh(new T.PlaneGeometry(1, 1), new T.MeshBasicMaterial({ map, transparent: true, depthWrite: false, toneMapped: false }));
  const soft = dab([[0, '#fff'], [0.25, '#ffffffa8'], [0.6, '#ffffff2e'], [1, '#fff0']]), glow = light(soft), core = light(dab([[0, '#fff0'], [0.5, '#fff'], [1, '#fff0']], 1)), pool = light(soft); pool.geometry = new T.PlaneGeometry(1, 1).rotateX(-Math.PI / 2);
  const back = new T.PointLight(0xffffff, 20, 0, 1.6), side = new T.PointLight(0xffffff, 6, 0, 1.8);
  // The leaves: bars that climb towards the middle, two rails and a curved top.
  const iron = new T.MeshStandardMaterial({ color: 0x31463c, metalness: 0.92, roughness: 0.34 }), wallM = new T.MeshStandardMaterial({ color: 0x4d6a5c, metalness: 0, roughness: 0.85 }), tip = new T.MeshStandardMaterial({ color: 0xb8c4bc, metalness: 1, roughness: 0.25 });
  const top = u => 2.12 + 0.5 * Math.sin(u * Math.PI / 2), rod = (g, x, y, h, q) => { const m = new T.Mesh(new T.CylinderGeometry(q, q, h, 14), iron); m.position.set(x, y + h / 2, 0); g.add(m); return m; };
  const gate = new T.Group(), leaves = [1, -1].map(d => {
    const g = new T.Group(); g.position.x = -d * AX; const N = 7, W2 = AX - 0.03;
    for (let i = 0; i <= N; i++) { const u = i / N, edge = i === 0 || i === N; rod(g, d * u * W2, 0.06, top(u) + (edge ? 0 : 0.17), edge ? 0.036 : 0.02); if (!edge) { const b = new T.Mesh(new T.SphereGeometry(0.038, 18, 12), tip); b.position.set(d * u * W2, top(u) + 0.25, 0); g.add(b); } }
    for (const y of [0.24, 1.18]) { const r = rod(g, 0, 0, W2, 0.024); r.rotation.z = Math.PI / 2; r.position.set(d * W2 / 2, y, 0); }
    const arc = new T.CatmullRomCurve3(Array.from({ length: 13 }, (_, i) => new T.Vector3(d * i / 12 * W2, top(i / 12) + 0.05, 0))); g.add(new T.Mesh(new T.TubeGeometry(arc, 40, 0.028, 12), iron)); gate.add(g); return g;
  });
  for (const d of [-1, 1]) { const p = new T.Mesh(new T.BoxGeometry(0.2, 2.5, 0.2), wallM), c = new T.Mesh(new T.BoxGeometry(0.27, 0.05, 0.27), wallM); p.position.set(d * (AX + 0.14), 1.25, 0); c.position.set(d * (AX + 0.14), 2.525, 0); gate.add(p, c); }
  const phone = phoneKit(o.scene.environment)(); [glow, core, pool].forEach((m, i) => { m.renderOrder = -5 + i; }); phone.renderOrder = 5; o.scene.add(glow, core, pool, back, side, gate, phone);
  if (still) o.load(phone, frames.find(x => x.state === 2).src); else f = film(frames, t => o.put(phone, t));
  o.start(); return o;
}

// The report card: a sheet of paper that unrolls as the reader goes down the
// page, and moves up so that the part just opened stays in sight. at() is how
// much of it is open, from 0 to 1.
export function sheet(canvas, { src, at, still }) {
  const PW = 1.414, PH = 2, NX = 10, NY = 150, R0 = 0.085; let k = 0;
  const geo = new T.PlaneGeometry(PW, PH, NX, NY), pos = geo.attributes.position, col = new T.BufferAttribute(new Float32Array(pos.count * 3), 3); geo.setAttribute('color', col);
  const o = set(canvas, still, () => {
    const { mx, my, wide, t } = o, to = at(); k = still ? 1 : k + (to - k) * o.ease(6); o.view(5); const { vw, vh } = o;
    const u = Math.max(0.12, k) * PH, all = still ? Math.min(vw * 0.46 / PW, vh * 0.86 / PH) : wide ? Math.min(vw * 0.45 / PW, vh * 1.18 / PH) : vw * 0.9 / PW, room = vh * (wide ? 0.84 : 0.55), up = Math.max(0, u * all + (k > 0.985 ? 0 : R0 * all) - room);
    g.scale.setScalar(all); g.position.set(wide ? vw * 0.215 : 0, (still ? all * PH / 2 : vh * (wide ? 0.375 : 0.29)) + up, 0); g.rotation.set(0.03 - my * 0.04, (wide ? -0.2 : -0.08) + mx * 0.09, wide ? 0.022 : 0.012);
    for (let j = 0; j <= NY; j++) {
      const s = j / NY * PH; let y, z, c;
      if (s <= u) { y = -s; z = Math.sin(s * 2.4 + t * 0.5) * 0.012; const e = u - s, near = k > 0.985 ? 0 : Math.exp(-e / 0.09); c = 1 - near * 0.42; }
      else { const a = s - u, q = R0 * (1 - 0.32 * a / PH), h = a / (R0 * 0.86), z0 = Math.sin(u * 2.4 + t * 0.5) * 0.012; y = -u - Math.sin(h) * q; z = z0 + R0 - Math.cos(h) * q; c = 0.8 + 0.2 * Math.cos(h - 0.6 - Math.PI) - 0.05; }
      for (let i = 0; i <= NX; i++) { const n = j * (NX + 1) + i, x = (i / NX - 0.5) * PW; pos.setXYZ(n, x, y, z + (s <= u ? Math.pow(Math.abs(x), 2) * 0.03 : 0)); const e = clamp(c * (1 - 0.05 * (i / NX))); col.setXYZ(n, e, e, e); }
    }
    pos.needsUpdate = col.needsUpdate = true;
    shade.position.set(0.05, -u / 2 - 0.05, -0.14); shade.scale.set(PW * 1.42, u * 1.3 + 0.35, 1);
  });
  const face = new T.MeshBasicMaterial({ vertexColors: true, toneMapped: false }), plain = new T.MeshBasicMaterial({ vertexColors: true, toneMapped: false, side: T.BackSide, color: 0xf3f4ef });
  const c = document.createElement('canvas'); c.width = c.height = 128; const x = c.getContext('2d'); x.filter = 'blur(12px)'; x.fillStyle = '#04140e'; x.fillRect(24, 24, 80, 80);
  const shade = new T.Mesh(new T.PlaneGeometry(1, 1), new T.MeshBasicMaterial({ map: new T.CanvasTexture(c), transparent: true, opacity: 0.34, depthWrite: false, toneMapped: false })); shade.renderOrder = -1;
  const g = new T.Group(), front = new T.Mesh(geo, face), rear = new T.Mesh(geo, plain); front.frustumCulled = rear.frustumCulled = false; g.add(shade, front, rear); g.visible = false; o.scene.add(g);
  new T.TextureLoader().load(src, m => { m.colorSpace = T.SRGBColorSpace; m.anisotropy = o.r.capabilities.getMaxAnisotropy(); face.map = m; face.needsUpdate = true; g.visible = true; o.go(); });
  o.start(); return o;
}

// The wall: phones lying side by side in drifting columns, and the one that is
// picked rises out of it to face the reader. pick() is the index to raise, and
// at() is 0 as the wall comes into view and 1 as it leaves.
export function wall(canvas, { list, pick, at, still }) {
  const COLS = 4, ROWS = Math.ceil(list.length / COLS), PX = 1.17, PY = 2.27, SPAN = ROWS * PY;
  const board = new T.Object3D(), slot = new T.Object3D(); board.add(slot);
  const wp = new T.Vector3(), wq = new T.Quaternion(), dp = new T.Vector3(), dq = new T.Quaternion(), eu = new T.Euler(); let p = 0;
  // Where each phone lies: the ones that can rise are kept to the middle columns.
  const seat = list.map((_, i) => [5, 10, 2, 9, 14, 6, 1, 13, 0, 3, 4, 7, 8, 11, 12, 15][i] ?? i);
  const o = set(canvas, still, () => {
    const { mx, my, wide, t } = o, now = pick(); p = still ? 0.5 : p + (at() - p) * o.ease(5);
    o.view(wide ? 6 : 6.6); const { vw, vh } = o, k = wide ? 0.78 : 0.66;
    board.position.set(wide ? vw * 0.2 : 0, mix(-0.3, 0.3, p), -1.1); board.rotation.set(mix(-0.98, -0.56, p) - my * 0.04, 0.26 + mx * 0.06, 0.44); board.scale.setScalar(k); board.updateMatrixWorld();
    phones.forEach((g, i) => {
      const u = g.userData, c = seat[i] % COLS, dir = c % 2 ? -1 : 1; u.up += ((i === now ? 1 : 0) - u.up) * (still ? 1 : o.ease(i === now ? 3.2 : 4.2));
      let y = (Math.floor(seat[i] / COLS) - (ROWS - 1) / 2) * PY + (c % 2) * PY * 0.46 + dir * t * 0.07; y = ((y + SPAN / 2) % SPAN + SPAN) % SPAN - SPAN / 2;
      slot.position.set((c - (COLS - 1) / 2) * PX, y, 0); slot.updateWorldMatrix(true, false); slot.getWorldPosition(wp); slot.getWorldQuaternion(wq);
      const l = ss(0, 1, u.up), edge = 1 - ss(SPAN / 2 - 0.8, SPAN / 2 - 0.05, Math.abs(y)), s1 = wide ? Math.min(0.96, vh * 0.8 / H) : vh * 0.84 / H;
      dp.set(wide ? vw * 0.215 : 0, Math.sin(t * 0.8) * 0.02 - 0.01, 0.75); dq.setFromEuler(eu.set(0.02 - my * 0.06, -0.3 + mx * 0.16, 0.03));
      wp.lerp(dp, l); wp.z += Math.sin(l * Math.PI) * 0.35; wq.slerp(dq, l); g.position.copy(wp); g.quaternion.copy(wq); g.scale.setScalar(mix(k, s1 * (wide ? 0.87 : 0.88), l));
      o.show(g, mix(edge, 1, l), mix(0.42 * edge, 1, l), mix(0.1, 0.22, l)); g.renderOrder = l * 100 + wp.z;
    });
  });
  const make = phoneKit(o.scene.environment), phones = list.map((src, i) => { const g = make(); g.userData.up = 0; o.scene.add(g); setTimeout(() => o.load(g, src), i * 50); return g; });
  o.start(); return o;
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
// Two materials' worth of help for the parts that are not phones: a soft light,
// and words drawn on a plate.
const glowing = map => new T.Mesh(new T.PlaneGeometry(1, 1), new T.MeshBasicMaterial({ map, transparent: true, depthWrite: false, toneMapped: false }));
const softly = stops => { const c = document.createElement('canvas'); c.width = c.height = 128; const x = c.getContext('2d'), g = x.createRadialGradient(64, 64, 0, 64, 64, 64); stops.forEach(([a, b]) => g.addColorStop(a, b)); x.fillStyle = g; x.fillRect(0, 0, 128, 128); return new T.CanvasTexture(c); };

// The vault: a payment that needs two people. The door's bolts draw back in two
// halves, one for each yes, then the wheel turns and it swings open.
// tell(n) says how far it has got: 0 asked, 1 one yes, 2 both, 3 sent.
export function vault(canvas, { tell, still }) {
  const DARK = new T.Color(0x24352c), LIME = new T.Color(0xc8f169), LONG = [2.6, 2.6, 2.4, 5.2], N = 12; let n = still ? 3 : 0, at = 0, was = -1, a = 0, b = 0, turn = 0, open = 0;
  const o = set(canvas, still, () => {
    const { mx, my, wide, t, dt } = o; o.view(6.6); const { vw, vh } = o;
    if (!still) { at += dt; if (at > LONG[n]) { at = 0; n = (n + 1) % 4; } } if (n !== was) { was = n; tell(n); }
    const go = (v, to, k) => v + (to - v) * (still ? 1 : o.ease(k)); a = go(a, n > 0 ? 1 : 0, 4); b = go(b, n > 1 ? 1 : 0, 4); turn = go(turn, n > 2 ? 1 : 0, 2.2); open = go(open, n > 2 && (still || at > 0.55) ? 1 : 0, n > 2 ? 1.7 : 4);
    const s = wide ? Math.min(1, vh * 0.42 / 1.62, vw * 0.235 / 1.62) : Math.min(vw * 0.47, vh * 0.43) / 1.62;
    all.position.set(wide ? vw * 0.225 : 0, Math.sin(t * 0.6) * 0.012, 0); all.scale.setScalar(s); all.rotation.set(-0.02 - my * 0.06, (wide ? -0.3 : -0.16) + Math.sin(t * 0.35) * 0.05 + mx * 0.14, 0);
    hinge.rotation.y = -open * 1.32; wheel.rotation.z = -(a * 0.5 + b * 0.5 + turn * 2.4);
    bolts.forEach((m, i) => { const q = i % 2 ? b : a; m.position.x = mix(1.27, 1.03, q); });
    lamps.forEach((m, i) => { const q = i % 2 ? b : a; m.material.emissive.copy(DARK).lerp(LIME, q); m.material.emissiveIntensity = mix(0.25, 1, q); });
    inside.material.opacity = 0.25 + open * 0.75; beam.material.opacity = open * 0.75; beam.scale.setScalar(2.4 + open * 2.6);
    out.color.copy(LIME); out.intensity = open * 26; halo.material.opacity = 0.26 + (a + b) * 0.12 + open * 0.3; halo.position.copy(all.position).setZ(-1.6); halo.scale.setScalar(s * (5.4 + open * 1.4));
  });
  const all = new T.Group(), std = (color, metalness, roughness, k = 1) => new T.MeshStandardMaterial({ color, metalness, roughness, envMap: o.scene.environment, envMapIntensity: k });
  const steel = std(0xaab8af, 1, 0.3, 0.85), dark = std(0x173c2f, 0.55, 0.42, 0.7), satin = std(0x7f9187, 1, 0.42, 0.8);
  const turned = (pts, m) => { const g = new T.LatheGeometry(pts.map(p => new T.Vector2(p[0], p[1])), 128); g.rotateX(Math.PI / 2); m.side = T.DoubleSide; return new T.Mesh(g, m); };
  // the frame in the wall, its lamps, and what is behind the door
  all.add(turned([[1.24, -0.34], [1.24, 0.02], [1.3, 0.09], [1.56, 0.09], [1.62, 0.03], [1.62, -0.34]], dark), turned([[1.245, 0.05], [1.27, 0.095], [1.3, 0.1]], satin));
  const lamps = Array.from({ length: N }, (_, i) => { const m = new T.Mesh(new T.CapsuleGeometry(0.018, 0.2, 6, 12), new T.MeshStandardMaterial({ color: 0x101a15, roughness: 0.4, toneMapped: false })), q = (i + 0.5) / N * Math.PI * 2; m.position.set(Math.cos(q) * 1.45, Math.sin(q) * 1.45, 0.105); m.rotation.z = q; all.add(m); return m; });
  const inside = new T.Mesh(new T.CircleGeometry(1.24, 96), new T.MeshBasicMaterial({ map: softly([[0, '#fdfff2'], [0.6, '#f1fbc9'], [0.86, '#d3ee8d'], [1, '#8fc25a']]), transparent: true, toneMapped: false })); inside.position.z = -0.3; all.add(inside);
  const beam = glowing(softly([[0, '#f3ffd0'], [0.25, '#d8f58d88'], [0.6, '#c8f1692a'], [1, '#c8f16900']])), halo = glowing(softly([[0, '#7fc46d'], [0.4, '#4f9a5a80'], [1, '#2f7a4a00']])); beam.position.z = 0.02; beam.renderOrder = -1; halo.renderOrder = -9; all.add(beam);
  const out = new T.PointLight(0xc8f169, 0, 0, 1.6); out.position.set(0.2, 0, 0.5); all.add(out);
  // the door: turned steel, hung on the left
  const hinge = new T.Group(), door = new T.Group(); hinge.position.set(-1.3, 0, 0.02); door.position.x = 1.3; hinge.add(door); all.add(hinge);
  door.add(turned([[0, -0.24], [1.14, -0.24], [1.2, -0.16], [1.2, 0.05], [1.17, 0.09], [1.0, 0.09], [0.985, 0.075], [0.97, 0.075], [0.955, 0.09]], steel), turned([[0.955, 0.09], [0.93, 0.05], [0.66, 0.05], [0.64, 0.085]], dark), turned([[0.64, 0.085], [0.62, 0.12], [0.5, 0.13], [0.48, 0.115], [0.3, 0.115], [0.28, 0.14], [0, 0.14]], satin));
  const bolts = Array.from({ length: N }, (_, i) => { const g = new T.Group(); g.rotation.z = (i + 0.5) / N * Math.PI * 2; const m = new T.Mesh(new T.CylinderGeometry(0.052, 0.052, 0.4, 24).rotateZ(Math.PI / 2), steel), c = new T.Mesh(new T.BoxGeometry(0.16, 0.19, 0.09), satin); m.position.set(1.27, 0, 0.1); c.position.set(1.02, 0, 0.1); g.add(m, c); door.add(g); return m; });
  for (let i = 0; i < N * 2; i++) { const q = i / N / 2 * Math.PI * 2, m = new T.Mesh(new T.SphereGeometry(0.018, 12, 8), steel); m.position.set(Math.cos(q) * 0.795, Math.sin(q) * 0.795, 0.052); door.add(m); }
  const wheel = new T.Group(); wheel.position.z = 0.26; door.add(wheel); wheel.add(new T.Mesh(new T.TorusGeometry(0.4, 0.034, 20, 96), steel), new T.Mesh(new T.CylinderGeometry(0.12, 0.15, 0.2, 48).rotateX(Math.PI / 2), steel));
  for (let i = 0; i < 5; i++) { const g = new T.Group(); g.rotation.z = i / 5 * Math.PI * 2; const m = new T.Mesh(new T.CylinderGeometry(0.024, 0.03, 0.44, 18), steel), e = new T.Mesh(new T.SphereGeometry(0.052, 24, 16), steel); m.position.y = 0.3; e.position.y = 0.53; g.add(m, e); wheel.add(g); }
  const cap = new T.Mesh(new T.CircleGeometry(0.085, 48), new T.MeshBasicMaterial({ color: 0xc8f169, toneMapped: false })); cap.position.z = 0.102; wheel.add(cap);
  for (const y of [-0.5, 0.5]) { const m = new T.Mesh(new T.CylinderGeometry(0.075, 0.075, 0.42, 28), satin); m.position.set(-1.32, y, 0.09); all.add(m); const arm = new T.Mesh(new T.BoxGeometry(0.42, 0.13, 0.07), satin); arm.position.set(0.2, y, 0.1); hinge.add(arm); }
  const sun = new T.DirectionalLight(0xffffff, 1.5); sun.position.set(-3, 3, 5); o.scene.add(halo, all, sun);
  o.start(); return o;
}

// The record: plates joined by links. When one is changed (bad() is true), the
// links after it part, and every plate after it goes dark.
export function chain(canvas, { rows, at: hit, bad, still }) {
  const N = rows.length, PW = 1.3, PH = 0.98, GAP = 0.4; let cut = 0;
  const o = set(canvas, still, () => {
    const { mx, my, wide, t } = o; o.view(7); const { vw, vh } = o; cut += ((bad() ? 1 : 0) - cut) * (still ? 1 : o.ease(bad() ? 5 : 3.4));
    const step = (wide ? PW : PH) + GAP, long = (N - 1) * step + (wide ? PW : PH), s = wide ? Math.min(1.12, vw * 0.955 / long) : Math.min(vw * 0.7 / PW, vh * 0.95 / long);
    all.scale.setScalar(s); all.rotation.set(wide ? 0.1 - my * 0.05 : 0, (wide ? 0 : -0.2) + mx * 0.09, wide ? 0.012 : 0); all.position.y = wide ? 0.05 : 0;
    plates.forEach((g, i) => {
      const c = i - (N - 1) / 2, after = i > hit ? cut : 0, wave = Math.sin(t * 0.8 + i * 0.9) * 0.035;
      if (wide) { g.position.set(c * step + after * 0.16, wave - after * 0.1 * (i - hit), -c * c * 0.05); g.rotation.set(Math.sin(t * 0.6 + i) * 0.03, -c * 0.07 + Math.sin(t * 0.5 + i * 1.3) * 0.05, after * -0.05); }
      else { g.position.set(wave, -c * step - after * 0.12, 0); g.rotation.set(0, Math.sin(t * 0.5 + i * 1.3) * 0.09, after * 0.05); }
      const u = g.userData, off = i === hit ? cut : 0; u.good.opacity = 1 - off; u.changed.opacity = off; u.good.color.setScalar(1 - after * 0.62); u.body.color.setHex(0x14503c).lerp(AMBER, off).multiplyScalar(1 - after * 0.6);
    });
    links.forEach(([p, q], i) => {
      const A = plates[i].position, B = plates[i + 1].position, loose = i === hit ? cut : 0, dim = 1 - (i > hit ? cut * 0.55 : 0);
      [p, q].forEach((m, j) => {
        const k = j ? 0.68 : 0.32, e = (wide ? PW : PH) / 2, x = wide ? mix(A.x + e, B.x - e, k) : mix(A.x, B.x, k), y = wide ? mix(A.y, B.y, k) : mix(A.y - e, B.y + e, k);
        m.position.set(x + (j ? 0.06 : -0.02) * loose, y - loose * (j ? 0.34 : 0.03) * (wide ? 1 : 0.3), mix(A.z, B.z, k)); m.rotation.set(j ? Math.PI / 2 : 0.12, 0, (wide ? 0 : Math.PI / 2) - loose * (j ? 1.1 : 0.32), 'ZYX'); m.material.color.setHex(0xc9d3cd).lerp(AMBER, loose * 0.8).multiplyScalar(dim);
      });
    });
    warm.position.set(all.position.x + plates[hit].position.x * s, plates[hit].position.y * s, -0.7); warm.scale.set(3.6 * s, 2.8 * s, 1); warm.material.opacity = cut * 0.55;
  });
  const AMBER = new T.Color(0xf0913c), all = new T.Group();
  const words = (row, alert) => {
    const c = document.createElement('canvas'); c.width = 1040; c.height = 784; const g = c.getContext('2d'), m = new T.CanvasTexture(c); m.colorSpace = T.SRGBColorSpace; m.anisotropy = 8;
    const draw = () => {
      g.clearRect(0, 0, 1040, 784); g.beginPath(); g.roundRect(0, 0, 1040, 784, 92); const f = g.createLinearGradient(0, 0, 700, 784); f.addColorStop(0, alert ? '#ffb15e' : '#1c6b50'); f.addColorStop(1, alert ? '#e98a30' : '#0d3b2e'); g.fillStyle = f; g.fill();
      const ink = alert ? '#2a1503' : '#ffffff', soft = alert ? '#5a3208' : '#b5d0c2'; g.textBaseline = 'alphabetic'; g.fillStyle = soft; g.font = '500 62px Inter, sans-serif'; g.fillText(row[0], 112, 156); g.textAlign = 'right'; g.fillText(row[1], 940, 156); g.textAlign = 'left';
      g.fillStyle = ink; g.font = '500 106px Geologica, sans-serif'; row[2].forEach((l, i) => g.fillText(l, 112, 350 + i * 126));
      g.fillStyle = alert ? '#2a1503' : '#c8f169'; g.font = '500 60px ui-monospace, Menlo, monospace'; g.fillText(row[3], 112, 686); m.needsUpdate = true; o.go();
    };
    draw(); document.fonts?.ready.then(draw); return m;
  };
  const slab = new T.ExtrudeGeometry(rounded(PW, PH, 0.115), { depth: 0.07, bevelEnabled: true, bevelThickness: 0.012, bevelSize: 0.012, bevelOffset: -0.012, bevelSegments: 4, curveSegments: 20 }); slab.translate(0, 0, -0.085);
  const face = new T.PlaneGeometry(PW - 0.02, PH - 0.02), oval = new T.TorusGeometry(0.105, 0.03, 18, 56); oval.scale(1.3, 1, 1);
  const plates = rows.map((r, i) => {
    const g = new T.Group(), body = new T.MeshStandardMaterial({ color: 0x14503c, metalness: 0.55, roughness: 0.32, envMap: o.scene.environment, envMapIntensity: 0.9 }); g.add(new T.Mesh(slab, body));
    const lay = (map, z) => { const m = new T.MeshBasicMaterial({ map, transparent: true, toneMapped: false }), x = new T.Mesh(face, m); x.position.z = z; g.add(x); return m; };
    g.userData = { body, good: lay(words(r), 0.0005), changed: i === hit ? lay(words([...r.slice(0, 2), r[4], r[5]], 1), 0.001) : { opacity: 0 } }; all.add(g); return g;
  });
  const links = rows.slice(1).map(() => [0, 1].map(() => { const m = new T.Mesh(oval, new T.MeshStandardMaterial({ color: 0xc9d3cd, metalness: 1, roughness: 0.24, envMap: o.scene.environment, envMapIntensity: 0.9 })); all.add(m); return m; }));
  const warm = glowing(softly([[0, '#f0913c'], [0.4, '#f0913c55'], [1, '#f0913c00']])); warm.renderOrder = -5; o.scene.add(warm, all);
  o.start(); return o;
}

// What a business runs on today, scattered: chats, a bank alert, a voice note, a
// notebook, a sheet, a till slip. at() from 0 to 1 draws them in: around the
// words, then circling the place of the phone, then into it.
export function gather(canvas, { src, at, still }) {
  let p = at(), beat = 0;
  const o = set(canvas, still, () => {
    const { mx, my, wide, t } = o, to = at(); p += (to - p) * (still ? 1 : o.ease(7)); o.view(6.2); const { vw, vh } = o;
    const px = wide ? vw * 0.215 : 0, py = wide ? 0 : -vh * 0.17, ps = Math.min(1.02, vh * (wide ? 0.8 : 0.6) / H), ring = ss(0.05, 0.36, p); let hit = 0;
    scraps.forEach((g, i) => {
      const u = g.userData, q = ss(0.5 + i * 0.026, 0.72 + i * 0.026, p), a = u.a + t * 0.09 + p * 1.6 + q * 2.4, r = (1 - q) * (1 - q);
      const [sx, sy] = wide ? u.wide : u.thin, x0 = sx * vw, y0 = sy * vh, x1 = px + Math.cos(a) * (wide ? Math.min(1.12, vw * 0.21) : vw * 0.3) * r, y1 = py + Math.sin(a) * (wide ? 0.98 : vh * 0.19) * r;
      const s = (wide ? Math.min(0.76, vw / 6.9) : 0.47) * mix(1, 0.84, ring) * mix(1, 0.12, q);
      g.position.set(mix(x0, x1, ring) + mx * u.z * 0.05, mix(y0, y1, ring) + Math.sin(t * 0.6 + i * 1.7) * 0.03 - my * u.z * 0.04, mix(u.z * 0.35, Math.sin(a) * -0.5 + 0.2, ring)); g.scale.setScalar(s);
      g.rotation.set(Math.sin(t * 0.4 + i) * 0.07 - 0.04, u.ry * (1 - ring * 0.4) + Math.sin(t * 0.35 + i * 2) * 0.09 + q * 2.2, u.rz * (1 - ring * 0.5) + Math.sin(t * 0.5 + i) * 0.03);
      u.m.opacity = 1 - ss(0.82, 1, q); g.visible = q < 0.995; hit += Math.max(0, 1 - Math.abs(q - 0.9) * 9);
    });
    beat += (Math.min(1, hit) - beat) * (still ? 1 : o.ease(6)); const come = ss(0.4, 0.62, p);
    phone.position.set(px, py + (1 - come) * -vh * 0.95 + Math.sin(t * 0.7) * 0.015, -0.05); phone.rotation.set(0.02 - my * 0.05, (wide ? -0.24 : -0.08) + mx * 0.12 + (1 - come) * 0.7, 0.02); phone.scale.setScalar(ps * (1 + beat * 0.012)); o.show(phone, come, 1, 0.16);
    halo.position.set(px, py, -0.9); halo.scale.set((wide ? 4.4 : 2.7) + beat * 0.7, (wide ? 4.4 : 3) + beat * 0.7, 1); halo.material.opacity = ring * 0.22 + come * 0.28 + beat * 0.35;
  });
  const card = (w, h, draw, bend = 0) => {
    const k = 420, c = document.createElement('canvas'); c.width = w * k; c.height = h * k; const x = c.getContext('2d'), map = new T.CanvasTexture(c); map.colorSpace = T.SRGBColorSpace; map.anisotropy = 8;
    const go = () => { x.clearRect(0, 0, c.width, c.height); x.textBaseline = 'alphabetic'; x.textAlign = 'left'; draw(x, c.width, c.height); map.needsUpdate = true; o.go(); }; go(); document.fonts?.ready.then(go);
    const geo = new T.PlaneGeometry(w, h, 1, 24), v = geo.attributes.position; if (bend) for (let i = 0; i < v.count; i++) v.setZ(i, Math.pow(v.getY(i) / h, 2) * bend);
    const m = new T.MeshBasicMaterial({ map, transparent: true, side: T.DoubleSide, toneMapped: false, alphaTest: 0.02 }), g = new T.Mesh(geo, m); g.userData.m = m; return g;
  };
  const F = 'Inter, sans-serif', box = (x, w, h, r, fill, X = 0, Y = 0) => { x.beginPath(); x.roundRect(X, Y, w, h, r); x.fillStyle = fill; x.fill(); }, say = (x, t, X, Y, font, fill, al = 'left') => { x.font = font; x.fillStyle = fill; x.textAlign = al; x.fillText(t, X, Y); };
  const bubble = (lines, time, mine) => card(1.5, 0.3 + lines.length * 0.15, (x, w, h) => { box(x, w, h, 46, mine ? '#d9fdd3' : '#ffffff'); lines.forEach((l, i) => say(x, l, 40, 82 + i * 62, '400 45px ' + F, '#101613')); say(x, time, w - 36, h - 30, '400 30px ' + F, '#6b776f', 'right'); });
  const hand = '600 54px Caveat, cursive', items = [
    [bubble(['Good evening. Pls I need', '3 crates of Coke tomorrow'], '19:42', 0), [-0.35, 0.25], [-0.24, -0.12], 0.9, 0.3, -0.07],
    [card(1.55, 0.52, (x, w, h) => { box(x, w, h, 52, '#f4f6f4'); box(x, 104, 104, 28, '#0f4c81', 36, 36); say(x, '₦', 88, 110, '600 62px ' + F, '#fff', 'center'); say(x, 'Bank alert', 170, 78, '600 40px ' + F, '#101613'); say(x, 'now', w - 40, 78, '400 32px ' + F, '#6b776f', 'right'); say(x, 'Credit: ₦22,300.00', 170, 130, '400 42px ' + F, '#101613'); say(x, 'From TUNDE ADEYEMI', 170, 182, '400 36px ' + F, '#56625b'); }), [0.352, 0.25], [0.24, -0.08], 0.5, -0.32, 0.06],
    [card(1.4, 0.34, (x, w, h) => { box(x, w, h, 70, '#ffffff'); x.fillStyle = '#25a35a'; x.beginPath(); x.arc(72, h / 2, 42, 0, 7); x.fill(); x.fillStyle = '#fff'; x.beginPath(); x.moveTo(60, h / 2 - 20); x.lineTo(60, h / 2 + 20); x.lineTo(92, h / 2); x.fill(); for (let i = 0; i < 34; i++) { const a = 10 + Math.abs(Math.sin(i * 1.7) * Math.sin(i * 0.45 + 0.6)) * 66; box(x, 6, a, 3, i < 12 ? '#25a35a' : '#b9c4bd', 142 + i * 10.6, h / 2 - a / 2); } say(x, '0:14', w - 34, h / 2 + 12, '400 32px ' + F, '#6b776f', 'right'); }), [-0.37, -0.02], [-0.02, -0.29], 0.2, 0.26, 0.05],
    [card(1.16, 1.42, (x, w, h) => { box(x, w, h, 14, '#fbf7ea'); x.fillStyle = '#e7b3ab'; x.fillRect(82, 0, 3, h); for (let i = 0; i < 8; i++) { x.fillStyle = '#c9d6e2'; x.fillRect(0, 104 + i * 66, w, 2.500); } [['Mama Tunde', '4,500'], ['Musa', '12,000'], ['Bola', '3,200'], ['Rice 2 bags', '?'], ['Sister Ngozi', '7,000'], ['Total', '26,700?']].forEach((l, i) => { say(x, l[0], 102, 154 + i * 66, hand, '#1d3a7a'); say(x, l[1], w - 28, 154 + i * 66, hand, '#1d3a7a', 'right'); }); x.strokeStyle = '#1d3a7a'; x.lineWidth = 5; x.lineCap = 'round'; x.beginPath(); x.moveTo(96, 266); x.quadraticCurveTo(w / 2, 254, w - 20, 270); x.stroke(); }, 0.32), [-0.4, -0.3], [-0.3, -0.3], 0.75, 0.42, 0.11],
    [card(1.6, 0.9, (x, w, h) => { box(x, w, h, 18, '#ffffff'); box(x, w, 56, 18, '#e9eeea'); x.fillStyle = '#e9eeea'; x.fillRect(0, 30, w, 30); x.fillRect(0, 0, 62, h); x.fillStyle = '#d3dbd5'; for (let i = 1; i < 7; i++) x.fillRect(0, i * 56, w, 2); for (const c of [62, 290, 460, 600]) x.fillRect(c, 0, 2, h); ['A', 'B', 'C'].forEach((l, i) => say(x, l, [176, 375, 530][i], 40, '500 30px ' + F, '#6b776f', 'center')); [['Item', 'In', 'Left'], ['Coke', '48', '4'], ['Rice', '20', '#REF!'], ['Milo', '36', '11'], ['Garri', '15', ''], ['', '', '']].forEach((r, i) => { say(x, String(i + 1), 32, 97 + i * 56, '400 28px ' + F, '#6b776f', 'center'); r.forEach((v, j) => say(x, v, [80, 308, 478][j], 97 + i * 56, (i ? '400' : '600') + ' 32px ' + F, v === '#REF!' ? '#b3261e' : '#101613')); }); }), [0.12, -0.36], [0.08, -0.4], 0.1, -0.12, -0.05],
    [bubble(['Pls have you seen', 'my transfer?'], '20:05', 0), [0.36, -0.03], [0.05, -0.18], 0.8, -0.3, -0.06],
    [card(0.8, 1.3, (x, w, h) => { x.fillStyle = '#fdfdfb'; x.beginPath(); x.moveTo(0, 0); x.lineTo(w, 0); x.lineTo(w, h - 14); for (let i = 0; i <= 14; i++) x.lineTo(w - i * w / 14, h - (i % 2 ? 0 : 14)); x.fill(); const M = 'ui-monospace, Menlo, monospace'; say(x, 'POS SLIP', w / 2, 76, '600 38px ' + M, '#26302b', 'center'); [['AMOUNT', '15,000'], ['FEE', '75'], ['TIME', '18:31']].forEach((l, i) => { say(x, l[0], 30, 156 + i * 54, '400 32px ' + M, '#26302b'); say(x, l[1], w - 30, 156 + i * 54, '400 32px ' + M, '#26302b', 'right'); }); x.fillStyle = '#9aa69f'; for (let i = 0; i < 24; i++) x.fillRect(30 + i * 11.7, 306, 6, 2.500); say(x, 'APPROVED', w / 2, 366, '600 40px ' + M, '#26302b', 'center'); say(x, 'who was this?', w / 2, 456, '600 54px Caveat, cursive', '#b3261e', 'center'); }, 0.28), [0.4, -0.32], [0.36, -0.3], 0.6, -0.36, 0.1],
    [bubble(['Oga, abeg send', '₦5,000 for fuel'], '08:10', 0), [-0.15, -0.35], [-0.2, -0.46], 0.35, 0.16, 0.04]];
  const scraps = items.map(([g, wide, thin, z, ry, rz], i) => { Object.assign(g.userData, { wide, thin, z, ry, rz, a: i / items.length * Math.PI * 2 + 0.4 }); g.renderOrder = 2; o.scene.add(g); return g; });
  const phone = phoneKit(o.scene.environment)(), halo = glowing(softly([[0, '#a5ecc4'], [0.35, '#4fb88a70'], [1, '#2f8a6000']])); halo.renderOrder = -5; phone.renderOrder = 1; o.scene.add(halo, phone); o.load(phone, src);
  o.start(); return o;
}

// Six promises on the six sides of a steel drum. at() from 0 to 5 is the side in front.
export function drum(canvas, { sides, at, still }) {
  const wideNow = innerWidth > 900, WD = wideNow ? 5.1 : 1.72, SD = wideNow ? 1.62 : 1.5, AP = SD * Math.sqrt(3) / 2, STEP = Math.PI / 3; let r = at();
  const o = set(canvas, still, () => {
    const { mx, my, t } = o, to = at(); r += (to - r) * (still ? 1 : o.ease(8)); o.view(8.2); const { vw, vh } = o, front = (8.2 - AP) / 8.2, s = Math.min(vw * (wideNow ? 0.86 : 0.88) * front / WD, vh * 0.98 / (SD * 1.42));
    all.scale.setScalar(s); all.position.set(0, Math.sin(t * 0.6) * 0.012, (1 - s) * AP); all.rotation.set(-0.02 - my * 0.03, mx * 0.05 + Math.sin(t * 0.35) * 0.012, 0); roll.rotation.x = -r * STEP;
    faces.forEach((f, i) => { const c = Math.cos((i - r) * STEP); f.words.opacity = Math.pow(clamp(c), 2.2); f.skin.color.setScalar(0.34 + clamp(c) * 0.66); });
    halo.scale.set(WD * s * 1.5, SD * s * 2.7, 1); halo.position.z = -1.6;
  });
  const all = new T.Group(), roll = new T.Group(), std = (color, metalness, roughness, k) => new T.MeshStandardMaterial({ color, metalness, roughness, envMap: o.scene.environment, envMapIntensity: k }); all.add(roll);
  const steel = std(0xb4c1b8, 1, 0.28, 0.9), pc = document.createElement('canvas'), pg = Object.assign(pc, { width: 1024, height: 320 }).getContext('2d'), wash = pg.createLinearGradient(0, 0, 900, 320), shine = pg.createRadialGradient(860, 0, 0, 860, 0, 520), pine = new T.CanvasTexture(pc); pine.colorSpace = T.SRGBColorSpace;
  [[0, '#1f6f54'], [0.5, '#124a38'], [1, '#0b3327']].forEach(([a, b]) => wash.addColorStop(a, b)); [[0, '#7fe0b055'], [1, '#7fe0b000']].forEach(([a, b]) => shine.addColorStop(a, b)); for (const f of [wash, shine]) { pg.fillStyle = f; pg.fillRect(0, 0, 1024, 320); }
  const faces = sides.map((x, i) => {
    const g = new T.Group(); g.rotation.x = i * STEP; roll.add(g); const skin = new T.MeshBasicMaterial({ map: pine, toneMapped: false }), a = new T.Mesh(new T.PlaneGeometry(WD, SD - 0.03), skin); a.position.z = AP; g.add(a);
    const k = wideNow ? 420 : 560, c = document.createElement('canvas'); c.width = WD * k; c.height = SD * k; const y = c.getContext('2d'), map = new T.CanvasTexture(c); map.colorSpace = T.SRGBColorSpace; map.anisotropy = 8;
    const wrap = (txt, X, Y, lh, max) => { let l = ''; for (const w of txt.split(' ')) { if (l && y.measureText(l + ' ' + w).width > max) { y.fillText(l, X, Y); Y += lh; l = w; } else l = l ? l + ' ' + w : w; } y.fillText(l, X, Y); return Y + lh; };
    const go = () => {
      y.clearRect(0, 0, c.width, c.height); y.textBaseline = 'alphabetic'; const X = wideNow ? 150 : 76; y.fillStyle = '#ffffff'; y.font = `500 ${wideNow ? 160 : 122}px Geologica, sans-serif`; y.letterSpacing = wideNow ? '-6px' : '-4px';
      const n = wrap(x[0], X, wideNow ? 330 : 250, wideNow ? 180 : 124, c.width - X * 1.6); y.letterSpacing = '0px'; y.fillStyle = '#cfe3d7'; y.font = `400 ${wideNow ? 57 : 52}px Inter, sans-serif`; wrap(x[1], X, wideNow ? 446 : n + 16, wideNow ? 80 : 76, wideNow ? 1560 : c.width - X * 1.8); map.needsUpdate = true; o.go();
    }; go(); document.fonts?.ready.then(go);
    const words = new T.MeshBasicMaterial({ map, transparent: true, depthWrite: false, toneMapped: false }), b = new T.Mesh(new T.PlaneGeometry(WD, SD), words); b.position.z = AP + 0.004; g.add(b);
    const e = new T.Mesh(new T.CylinderGeometry(0.016, 0.016, WD + 0.05, 16).rotateZ(Math.PI / 2), steel); e.position.set(0, SD / 2, AP); g.add(e); return { words, skin };
  });
  for (const d of [-1, 1]) { const m = new T.Mesh(new T.CylinderGeometry(SD * 1.02, SD * 1.02, 0.06, 6).rotateZ(Math.PI / 2), steel); m.position.x = d * (WD / 2 + 0.03); m.rotation.x = Math.PI / 2; roll.add(m); const l = new T.Mesh(new T.CylinderGeometry(SD * 1.012, SD * 1.012, 0.007, 6).rotateZ(Math.PI / 2), new T.MeshBasicMaterial({ color: 0xc8f169, toneMapped: false })); l.position.x = d * (WD / 2 - 0.05); l.rotation.x = Math.PI / 2; roll.add(l); }
  const halo = glowing(softly([[0, '#5fae7a88'], [0.5, '#2f7a4a40'], [1, '#2f7a4a00']])); halo.renderOrder = -5; const sun = new T.DirectionalLight(0xffffff, 1.6); sun.position.set(-2, 4, 5); o.scene.add(halo, all, sun);
  o.start(); return o;
}

// A letter that shows what is being written, then folds in three, slides into an
// envelope and is sealed. read() gives its words, slot() the place for it on the
// canvas in pixels: {x, y, w, h}, its middle and its size. write() draws it again,
// send(true) folds it, send(false) opens it.
export function letter(canvas, { read, slot, still }) {
  const PW = 2.1, PH = 2.84, h = PH / 3, EW = 2.28, EH = 1.36; let q = 0, to = 0, blink = -1;
  const o = set(canvas, still, () => {
    const { mx, my, t, dt } = o; o.view(7); const { vw, vh } = o, b = slot(), u = vh / o.h;
    q = still ? (to ? 9 : 0) : clamp(q + (to ? dt : -dt * 2.4), 0, 2.4);
    const say = read(), on = say.caret && Math.floor(t * 1.9) % 2 === 0 ? 1 : 0; if (on !== blink) { blink = on; ink(say); }
    const f1 = ss(0, 0.55, q), f2 = ss(0.28, 0.82, q), come = ss(0.55, 1.1, q), lift = ss(0.6, 1, q), drop = ss(1.05, 1.5, q), shut = ss(1.48, 1.86, q), seal = ss(1.8, 2.1, q);
    const s0 = Math.min(b.h / PH, b.w / PW) * u * 0.93, s1 = Math.min(b.w * 0.94 / EW, b.h * 0.6 / EH) * u;
    all.position.set((b.x / o.w - 0.5) * vw, (0.5 - b.y / o.h) * vh + Math.sin(t * 0.7) * 0.014, 0); all.scale.setScalar(mix(s0, s1, ss(0.5, 1.1, q)));
    all.rotation.set(0.03 - my * 0.05, -0.2 + mx * 0.13 + Math.sin(t * 0.4) * 0.03 + come * 0.06, mix(0.018, -0.035, come));
    low.rotation.x = -f1 * Math.PI * 0.99; top.rotation.x = f2 * Math.PI * 0.985; low.position.z = f1 * 0.004; top.position.z = f2 * 0.012; lowM.color.setScalar(1 - Math.sin(f1 * Math.PI) * 0.22 - f1 * 0.1); topM.color.setScalar(1 - Math.sin(f2 * Math.PI) * 0.16);
    page.position.set(0, 1.3 * lift * (1 - drop) - 0.1 * drop, 0); page.scale.setScalar(1);
    env.visible = come > 0.002; env.position.y = (1 - come) * (o.wide ? -2.6 : -1.7); flap.rotation.x = -Math.PI * (1 - shut); flapM.color.setScalar(mix(0.62, 1.12, shut));
    wax.visible = seal > 0.01; wax.scale.setScalar(mix(1.9, 1, seal)); wax.position.z = 0.13 + (1 - seal) * 0.9; wax.rotation.z = (1 - seal) * -1.4;
    halo.scale.setScalar(4.6 + seal * 0.8); halo.material.opacity = 0.3 + Math.sin(clamp((q - 1.85) / 0.55) * Math.PI) * 0.4 + come * 0.1;
  });
  // the paper: what is written on it, and three panels that share it
  const c = document.createElement('canvas'), CW = c.width = 1050, CH = c.height = 1420, x = c.getContext('2d'), map = new T.CanvasTexture(c); map.colorSpace = T.SRGBColorSpace; map.anisotropy = 8;
  const F = 'Inter, sans-serif', big = innerWidth <= 900 ? 1.25 : 1;
  const lines = (txt, max) => txt.split('\n').flatMap(p => { const out = []; let l = ''; for (let w of p.split(' ')) { while (x.measureText(w).width > max) { let n = w.length; while (x.measureText(w.slice(0, n)).width > max) n--; if (l) { out.push(l); l = ''; } out.push(w.slice(0, n)); w = w.slice(n); } if (l && x.measureText(l + ' ' + w).width > max) { out.push(l); l = w; } else l = l ? l + ' ' + w : w; } out.push(l); return out; });
  function ink(d) {
    const g = x.createLinearGradient(0, 0, CW, CH); g.addColorStop(0, '#fdfefb'); g.addColorStop(1, '#eef3ec'); x.fillStyle = g; x.fillRect(0, 0, CW, CH);
    for (const y of [CH / 3, CH * 2 / 3]) { const f = x.createLinearGradient(0, y - 26, 0, y + 26); [[0, '#0d3b2e00'], [0.5, '#0d3b2e12'], [1, '#0d3b2e00']].forEach(([k, v]) => f.addColorStop(k, v)); x.fillStyle = f; x.fillRect(0, y - 26, CW, 52); }
    x.textBaseline = 'alphabetic'; x.textAlign = 'left'; x.fillStyle = '#0d3b2e'; x.font = `500 ${52 * big}px Geologica, sans-serif`; x.fillText('To Taskiem', 84, 142);
    x.fillStyle = '#6b776f'; x.font = `400 ${31 * big}px ${F}`; x.fillText(d.about, 84, 206); x.textAlign = 'right'; x.fillText(d.date, CW - 84, 138); x.textAlign = 'left'; x.fillStyle = '#d5ddd6'; x.fillRect(84, 250, CW - 168, 2);
    let px = 48 * big, l; const words = d.text || d.ghost, room = 780; for (; ; px -= 3) { x.font = `400 ${px}px ${F}`; l = lines(words, CW - 168); if (px <= 28 || l.length * px * 1.5 <= room) break; }
    const n = Math.floor(room / (px * 1.5)); if (l.length > n) l = l.slice(-n); x.fillStyle = d.text ? '#16211b' : '#9aa79f'; let y = 338; l.forEach((s, i) => { x.fillText(s, 84, y); if (i < l.length - 1) y += px * 1.5; });
    if (blink === 1) { x.fillStyle = '#2f9a5c'; x.fillRect(88 + (l.length ? x.measureText(l[l.length - 1]).width : 0), y - px * 0.82, 4, px * 1.02); }
    x.fillStyle = '#d5ddd6'; x.fillRect(84, CH - 206, CW - 168, 2); x.fillStyle = d.name ? '#123f31' : '#a9b5ad'; x.font = `600 ${74 * big}px Caveat, cursive`; const nm = d.name || 'Your name'; x.fillText(nm, 84, CH - 112, 560);
    x.fillStyle = '#6b776f'; x.font = `400 ${31 * big}px ${F}`; x.textAlign = 'right'; x.fillText(d.reply, CW - 84, CH - 116, 400); map.needsUpdate = true;
  }
  const all = new T.Group(), page = new T.Group(); all.add(page); const back = new T.MeshBasicMaterial({ color: 0xe6ede4, toneMapped: false });
  const panel = n => {
    const geo = new T.PlaneGeometry(PW, h), v = geo.attributes.uv; for (let i = 0; i < v.count; i++) v.setY(i, (v.getY(i) + n) / 3);
    const m = new T.MeshBasicMaterial({ map, toneMapped: false }), rear = new T.Mesh(new T.PlaneGeometry(PW, h), back.clone()); rear.rotation.y = Math.PI; return [new T.Mesh(geo, m), rear, m];
  };
  const hang = (n, y, z, d) => { const g = new T.Group(), [a, r, m] = panel(n); g.position.set(0, y, z); a.position.y = r.position.y = d * h / 2; g.add(a, r); page.add(g); return [g, m]; };
  const [mid, midR] = panel(1); page.add(mid, midR); const [low, lowM] = hang(0, -h / 2, 0.004, -1), [top, topM] = hang(2, h / 2, 0.012, 1);
  // the envelope
  const env = new T.Group(); all.add(env);
  const pc = document.createElement('canvas'); pc.width = 512; pc.height = 320; { const g = pc.getContext('2d'), a = g.createLinearGradient(0, 0, 430, 320); [[0, '#2a8465'], [0.5, '#17573f'], [1, '#0f3f30']].forEach(([k, v]) => a.addColorStop(k, v)); g.fillStyle = a; g.fillRect(0, 0, 512, 320); }
  const pine = new T.CanvasTexture(pc); pine.colorSpace = T.SRGBColorSpace;
  const cut = (pts, k, z, edge) => { // a sheet of the envelope, its corners softened, and the light along its edge
    const s = new T.Shape(), N = pts.length, near = (a, b, r) => { const d = Math.hypot(b[0] - a[0], b[1] - a[1]); return [a[0] + (b[0] - a[0]) * r / d, a[1] + (b[1] - a[1]) * r / d]; };
    pts.forEach((p, i) => { const r = p[2] ?? 0.05, a = near(p, pts[(i + N - 1) % N], r), b = near(p, pts[(i + 1) % N], r); i ? s.lineTo(...a) : s.moveTo(...a); s.quadraticCurveTo(p[0], p[1], ...b); }); s.closePath();
    const geo = new T.ShapeGeometry(s, 16), P = geo.attributes.position, U = geo.attributes.uv; for (let i = 0; i < P.count; i++) U.setXY(i, P.getX(i) / EW + 0.5, P.getY(i) / EH + 0.5);
    const m = new T.MeshBasicMaterial({ map: pine, side: T.DoubleSide, toneMapped: false }), g = new T.Mesh(geo, m); m.color.setScalar(k); g.position.z = z;
    if (edge) g.add(new T.LineLoop(new T.BufferGeometry().setFromPoints(s.getPoints(16).map(p => new T.Vector3(p.x, p.y, 0.002))), new T.LineBasicMaterial({ color: 0x9fe3c0, transparent: true, opacity: edge, toneMapped: false }))); return g;
  };
  const X = EW / 2, Y = EH / 2; env.add(cut([[-X, -Y], [X, -Y], [X, Y], [-X, Y]], 0.42, -0.03, 0.25), cut([[-X, -Y], [X, -Y], [X, Y, 0.02], [0, -0.06, 0.12], [-X, Y, 0.02]], 0.9, 0.07, 0.35));
  const flap = new T.Group(), fm = cut([[-X, 0, 0.02], [0, -0.86, 0.16], [X, 0, 0.02]], 1, 0.02, 0.5), flapM = fm.material; flap.position.set(0, Y, 0.07); flap.add(fm); env.add(flap);
  // the seal: lime, with the mark pressed into it
  const sc = document.createElement('canvas'); sc.width = sc.height = 300; { const g = sc.getContext('2d'); g.fillStyle = '#c8f169'; g.fillRect(0, 0, 300, 300); g.lineWidth = 5; g.strokeStyle = '#a9d24a'; g.beginPath(); g.arc(150, 150, 124, 0, 7); g.stroke(); g.setTransform(1.75, 0, 0, 1.75, 57, 66); g.strokeStyle = '#0d3b2e'; g.lineWidth = 11; g.lineCap = 'round'; g.stroke(new Path2D('M27 40H61M42 22V58Q42 74 58 74H64')); g.fillStyle = '#0d3b2e'; g.beginPath(); g.arc(78, 74, 7, 0, 7); g.fill(); }
  const st = new T.CanvasTexture(sc); st.colorSpace = T.SRGBColorSpace; st.anisotropy = 8; const wax = new T.Group(), disc = new T.Mesh(new T.CylinderGeometry(0.2, 0.215, 0.05, 64).rotateX(Math.PI / 2), new T.MeshBasicMaterial({ color: 0x8fb83a, toneMapped: false })), face = new T.Mesh(new T.CircleGeometry(0.2, 64), new T.MeshBasicMaterial({ map: st, toneMapped: false })); face.position.z = 0.026; wax.position.y = -0.1; wax.add(disc, face); env.add(wax);
  const halo = glowing(softly([[0, '#a5ecc4'], [0.35, '#4fb88a70'], [1, '#2f8a6000']])); halo.position.z = -1; halo.renderOrder = -5; all.add(halo); o.scene.add(all);
  o.write = () => { ink(read()); o.go(); }; o.send = v => { to = v ? 1 : 0; o.go(); };
  o.write(); document.fonts?.ready.then(o.write); o.start(); return o;
}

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

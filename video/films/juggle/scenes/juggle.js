// The juggle film's running count and staff badges (script.md). A scene says
// what she already has and what it gives her, in ms from its start:
//
//   window.juggle = { from: 1, have: ["sales"], get: [{ id: "accounts", at: 5900, left: true }], count: [[ms, n], …] }
//
// A badge swings in, is worn for a moment, and flies up to the rack; the
// count rolls as it lands.
(function () {
  const L = (d) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`;
  const JOBS = (window.JOBS = {
    sales: ["Salesperson", L('<path d="M5 8h14l-1 12H6zM9 8V6a3 3 0 0 1 6 0v2"/>'), "Sales"],
    accounts: ["Accountant", L('<rect x="5" y="3" width="14" height="18" rx="2"/><path d="M8.5 7h7M8.5 12h.01M12 12h.01M15.5 12h.01M8.5 16h.01M12 16h.01M15.5 16h.01"/>'), "Accounts"],
    stock: ["Stock manager", L('<path d="M3 7l9-4 9 4-9 4zM3 7v10l9 4 9-4V7M12 11v10"/>'), "Stock"],
    care: ["Customer service", L('<path d="M4 13v-1a8 8 0 0 1 16 0v1"/><rect x="3" y="13" width="4" height="6" rx="1.5"/><rect x="17" y="13" width="4" height="6" rx="1.5"/><path d="M19 19c0 1.5-2 2.5-5 2.5"/>'), "Customers"],
    marketing: ["Marketing", L('<path d="M4 10v4h3l8 4V6l-8 4zM18.5 9a4 4 0 0 1 0 6M8 14l1.5 5"/>'), "Marketing"],
    delivery: ["Deliveries", L('<circle cx="6" cy="17" r="3"/><circle cx="18" cy="17" r="3"/><path d="M9 17h5l3-7h-3M6 14l3-5h5"/>'), "Deliveries"],
    supplier: ["Supplier payments", L('<rect x="3" y="6" width="18" height="12" rx="2"/><circle cx="12" cy="12" r="2.6"/><path d="M6.5 9.5h.01M17.5 14.5h.01"/>'), "Suppliers"],
    owner: ["Business owner", L('<path d="M4 9l1.5-5h13L20 9M4 9v11h16V9M4 9a2.7 2.7 0 0 0 5.3 0 2.7 2.7 0 0 0 5.4 0A2.7 2.7 0 0 0 20 9M10 20v-6h4v6"/>'), ""],
  });
  const lime = (s) => s.replace("currentColor", "#c8f169");
  addEventListener("DOMContentLoaded", () => {
    const j = window.juggle || {};
    const stage = document.querySelector(".stage");
    const add = (html) => {
      const d = document.createElement("div");
      d.innerHTML = html;
      return stage.appendChild(d.firstElementChild);
    };
    const play = (el, frames, delay, duration, easing = "linear") => el.animate(frames, { delay, duration, easing, fill: "both" });
    if (j.count || j.from !== undefined) {
      const c = add(`<div class="count"><div class="n"></div><p>jobs<br>today</p></div>`);
      if (j.enter) play(c, [{ opacity: 0, transform: "translateY(-60px) scale(.8)" }, { opacity: 1, transform: "none" }], j.enter, 500, "cubic-bezier(.2,.9,.25,1.2)");
      const n = c.querySelector(".n");
      const steps = [[0, j.from ?? 0], ...(j.count || [])];
      steps.forEach(([at, v], i) => {
        const s = document.createElement("span");
        s.textContent = v;
        n.append(s);
        const next = steps[i + 1]?.[0];
        const quick = (ms) => Math.min(260, ms);
        if (i) play(s, [{ transform: "translateY(100%)" }, { transform: "none" }], at, quick((next ?? 1e9) - at), "cubic-bezier(.2,.8,.2,1.2)");
        if (next !== undefined) {
          const g = s.animate([{ transform: "translateY(-100%)" }], { delay: next, duration: quick(260), easing: "cubic-bezier(.2,.8,.2,1)", fill: "forwards" });
          g.id = "out";
        }
        if (i) play(n, [{ scale: 1 }, { scale: 1.16 }, { scale: 1 }], at, 260, "ease-out");
      });
      if (j.leave) c.animate([{ opacity: 0, transform: "translateY(-60px)" }], { delay: j.leave, duration: 400, fill: "forwards" });
    }
    const rack = add('<div class="rack"></div>');
    const hang = (id) => {
      const d = document.createElement("div");
      d.innerHTML = `<i>${lime(JOBS[id][1])}</i>${JOBS[id][0]}`;
      rack.append(d);
      return d;
    };
    (j.have || []).forEach((id, i) => {
      const d = hang(id);
      const off = j.drop?.[i];
      if (off !== undefined) d.animate([{ opacity: 0, transform: "translate(-40px,-70px) rotate(-14deg)" }], { delay: off, duration: 520, easing: "ease-in", fill: "forwards" });
    });
    const base = (j.have || []).length;
    (j.get || []).forEach((g, i) => {
      const worn = g.worn ?? 2000;
      const slot = hang(g.id);
      play(slot, [{ opacity: 0, transform: "scale(.3)" }, { opacity: 1, transform: "scale(1.12)", offset: 0.6 }, { opacity: 1, transform: "none" }], g.at + worn + 330, 320, "ease-out");
      if (g.small) return;
      const b = add(`<div class="badge ${g.left ? "left" : ""}"><div class="strap"></div><div class="tagcard"><div class="hd"><span>Staff</span><b>Job ${g.n ?? base + i + 1}</b></div><div class="face"></div><small>Ngozi</small><h2>${JOBS[g.id][0]}</h2></div></div>`);
      const tall = document.documentElement.className.match(/portrait|square/);
      play(b, tall
        ? [{ opacity: 0, transform: "scale(1.7) rotate(-9deg)" }, { opacity: 1, transform: "scale(.96) rotate(2deg)", offset: 0.3 }, { opacity: 1, transform: "scale(1) rotate(-2deg)", offset: 0.6 }, { opacity: 1, transform: "rotate(0deg)" }]
        : [{ opacity: 1, transform: "translateY(-900px) rotate(14deg)" }, { opacity: 1, transform: "translateY(18px) rotate(-7deg)", offset: 0.26 }, { opacity: 1, transform: "translateY(0) rotate(4.5deg)", offset: 0.5 }, { opacity: 1, transform: "translateY(0) rotate(-2.4deg)", offset: 0.74 }, { opacity: 1, transform: "none" }],
        // It swings in before its moment, to land on the stamp's sound.
        g.at - 440, 1300, "ease-in-out");
      if (g.keep) return;
      requestAnimationFrame(() => 0);
      const a = b.getBoundingClientRect(), r = slot.getBoundingClientRect();
      const box = [b.offsetLeft + b.offsetWidth / 2, b.offsetTop + b.offsetHeight / 2];
      const to = [rack.offsetLeft + slot.offsetLeft + 26, rack.offsetTop + slot.offsetTop + 26];
      const card = b.querySelector(".tagcard"), strap = b.querySelector(".strap");
      strap.animate([{ opacity: 0 }], { delay: g.at + worn - 80, duration: 120, fill: "forwards" });
      card.animate([{ transform: `translate(${to[0] - box[0]}px, ${to[1] - box[1]}px) scale(.1)`, opacity: 0.2 }], { delay: g.at + worn, duration: 420, easing: "cubic-bezier(.5,0,.6,1)", fill: "forwards" });
      card.animate([{ visibility: "hidden" }, { visibility: "hidden" }], { delay: g.at + worn + 420, duration: 1, fill: "forwards" });
      void a; void r;
    });
    // <div class="confetti" data-at="ms">: paper for a promotion nobody asked for.
    for (const c of document.querySelectorAll(".confetti")) {
      const at = Number(c.dataset.at), W = stage.offsetWidth, H = stage.offsetHeight;
      let s = 7;
      const r = () => ((s = (s * 16807) % 2147483647) / 2147483647);
      for (let i = 0; i < 90; i++) {
        const p = document.createElement("i");
        const w = 12 + r() * 16;
        p.style.cssText = `position:absolute;left:0;top:0;width:${w}px;height:${w * (0.4 + r() * 0.5)}px;border-radius:3px;background:${["#c8f169", "#0d3b2e", "#ffffff", "#f3b23c", "#e2603f"][i % 5]}`;
        c.append(p);
        const left = i % 2, x0 = left ? -30 : W + 30, y0 = H * 0.62, vx = (left ? 1 : -1) * (0.25 + r() * 0.55) * W, vy = -(0.7 + r() * 0.75) * H, spin = (r() - 0.5) * 1800, sway = r() * 6;
        const f = [];
        for (let k = 0; k <= 24; k++) {
          const t = k / 9, d = 1 - Math.exp(-1.7 * t);
          f.push({ transform: `translate(${x0 + vx * d + 22 * Math.sin(sway + t * 4)}px, ${y0 + vy * d * 0.75 + 0.16 * H * t * t}px) rotate(${spin * t * 0.4}deg) rotateX(${spin * t}deg)`, opacity: k === 0 ? 0 : 1 });
        }
        play(p, f, at + r() * 160, 2700);
      }
    }
  });
})();

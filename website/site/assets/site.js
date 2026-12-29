// What every page of taskiem.ng shares: the light/dark switch, the phone
// menu, the hero's light that follows the pointer, buttons that lean towards
// the pointer, and things below the fold that animate in when they arrive.
(() => {
  const root = document.documentElement;
  root.classList.add("js");
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const $ = (s, e = document) => e.querySelector(s);
  const $$ = (s, e = document) => [...e.querySelectorAll(s)];

  // light or dark: the reader's choice, remembered; light until they choose
  const isDark = () => (root.dataset.theme ? root.dataset.theme === "dark" : matchMedia("(prefers-color-scheme: dark)").matches);
  try { const t = localStorage.getItem("tk-theme"); if (t === "dark" || t === "light") root.dataset.theme = t; } catch { /* storage blocked: light until chosen */ }
  const theme = $("#theme");
  if (theme) theme.addEventListener("click", () => {
    const next = isDark() ? "light" : "dark";
    root.dataset.theme = next;
    try { localStorage.setItem("tk-theme", next); } catch { /* storage blocked: not remembered */ }
  });

  // the phone menu
  const menu = $("#menu"), nav = $("#nav");
  if (menu && nav) {
    const set = (open) => { nav.classList.toggle("open", open); menu.setAttribute("aria-expanded", open); };
    menu.addEventListener("click", () => set(!nav.classList.contains("open")));
    $$("a", nav).forEach((a) => a.addEventListener("click", () => set(false)));
    addEventListener("keydown", (e) => { if (e.key === "Escape") set(false); });
  }

  // the hero's light follows the pointer
  const hero = $("#hero");
  if (hero) hero.addEventListener("pointermove", (e) => {
    const r = hero.getBoundingClientRect();
    hero.style.setProperty("--mx", (((e.clientX - r.left) / r.width) * 100).toFixed(1) + "%");
    hero.style.setProperty("--my", (((e.clientY - r.top) / r.height) * 100).toFixed(1) + "%");
  });

  // buttons lean towards the pointer
  if (!reduce && matchMedia("(pointer: fine)").matches) {
    $$(".mag").forEach((b) => {
      b.addEventListener("pointermove", (e) => {
        const r = b.getBoundingClientRect();
        b.style.transform = `translate(${(e.clientX - r.left - r.width / 2) * 0.18}px, ${(e.clientY - r.top - r.height / 2) * 0.3}px)`;
      });
      b.addEventListener("pointerleave", () => { b.style.transform = ""; });
    });
  }

  // below the fold: [data-anim] plays when it arrives; [data-reveal] rises in.
  // Only what starts out of sight waits, so the page is never blank.
  if (reduce || !("IntersectionObserver" in window)) return;
  const io = new IntersectionObserver((es) => es.forEach((e) => {
    if (!e.isIntersecting) return;
    e.target.classList.add("go");
    e.target.dispatchEvent(new CustomEvent("arrive"));
    io.unobserve(e.target);
  }), { threshold: 0.3 });
  $$("[data-anim],[data-reveal]").forEach((el) => {
    if (el.getBoundingClientRect().top > innerHeight) { el.classList.add("wait"); io.observe(el); }
    else el.classList.add("go");
  });
})();

(() => {
  // Taskiem's own forms framed on the site (build.mjs embed): the frame's
  // address gets the page the visitor came from as the form's hidden source
  // (/waitlist?from=/pricing; only a plain path is passed on), the frame is
  // fitted to the form's height, and the thank-you is brought into view.
  // Only messages from the form's own host, from this frame, are heard.
  const frames = Array.from(document.querySelectorAll("iframe.tform-frame[data-src]"));
  if (!frames.length) return;
  const from = new window.URLSearchParams(window.location.search).get("from") || "";
  frames.forEach((f) => {
    const source = /^\/[a-z0-9/-]{0,60}$/.test(from) ? from : f.dataset.source || window.location.pathname;
    f.src = `${f.dataset.src}?source=${encodeURIComponent(source)}`;
  });
  addEventListener("message", (e) => {
    const f = frames.find((x) => x.contentWindow === e.source && x.dataset.origin === e.origin);
    const m = e.data;
    if (!f || !m || typeof m !== "object") return;
    if (m.type === "form:height" && Number.isFinite(m.height) && m.height > 0) f.style.height = `${Math.min(Math.ceil(m.height), 4000)}px`;
    if (m.type === "form:submitted") {
      f.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "start" });
      // A named event for Vercel Web Analytics, where the plan counts them.
      if (typeof window.va === "function") window.va("event", { name: f.title === "Write to Taskiem" ? "Contact form sent" : "Joined the waiting list" });
    }
  });
})();

(() => {
  // An article: how far it has been read, and its ticks kept on this device.
  const bar = document.getElementById("read"), prose = document.querySelector(".prose");
  if (!bar || !prose) return;
  const move = () => { const r = prose.getBoundingClientRect(); bar.style.setProperty("--r", Math.min(1, Math.max(0, (window.innerHeight - r.top) / r.height)).toFixed(4)); };
  addEventListener("scroll", move, { passive: true });
  move();
  prose.querySelectorAll(".todo input").forEach((i) => {
    const k = `tk-do${window.location.pathname}-${i.id}`;
    try { i.checked = localStorage.getItem(k) === "1"; } catch { /* storage blocked: starts unticked */ }
    i.addEventListener("change", () => { try { localStorage.setItem(k, i.checked ? "1" : "0"); } catch { /* not remembered */ } });
  });
})();

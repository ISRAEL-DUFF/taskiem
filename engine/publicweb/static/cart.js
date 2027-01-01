// The cart (decision 0077): what a buyer adds stays on the page they are
// on, kept in this browser, one cart for each order form of the business
// (the shop's, and each front's). + adds in place and turns into − n +;
// a note says it is in the bag; the bar and the drawer show the cart, and
// Checkout opens the order's details step with the cart in its address.
// The prices here are for showing: the server prices every order. A bag
// or details page fills the cart with what it shows (an old bag link
// too); a sent order empties it, and going back to it says it was sent.
(function () {
  "use strict";
  var d = document, w = window, K = "taskiem-cart", DAY = 864e5, has = Object.prototype.hasOwnProperty;
  function each(sel, fn, root) { var l = (root || d).querySelectorAll(sel); for (var j = 0; j < l.length; j++) fn(l[j]); }
  function el(tag, cls, text) { var x = d.createElement(tag); if (cls) x.className = cls; if (text != null) x.textContent = text; return x; }
  function int(v, dflt) { var n = parseInt(v, 10); return isNaN(n) ? dflt : n; }
  function naira(k) {
    var whole = String(Math.floor(k / 100)).replace(/\B(?=(\d{3})+(?!\d))/g, ","), frac = k % 100;
    return "₦" + whole + (frac ? "." + (frac < 10 ? "0" : "") + frac : "");
  }
  // An address on this site only, never //elsewhere.
  function local(h) { return /^\/(?![/\\])/.test(h || ""); }

  // The word of the link that brought them (?src=) goes with them to any
  // form they open on this visit, so the order counts for that link.
  var SRC = new URLSearchParams(w.location.search).get("src") || "";
  try { if (SRC) w.sessionStorage.setItem(K + "-src", SRC); else SRC = w.sessionStorage.getItem(K + "-src") || ""; } catch { /* storage off */ }
  d.addEventListener("click", function (ev) {
    var a = SRC && ev.target.closest && ev.target.closest("a[href]");
    if (!a || a.origin !== w.location.origin || !/\/a\/[^/]+$/.test(a.pathname) || /[?&]src=/.test(a.search)) return;
    a.search += (a.search ? "&" : "?") + "src=" + encodeURIComponent(SRC);
  }, true);

  // The order this page belongs to, and its words.
  var mark = d.querySelector("[data-cart-order]"), P = mark && mark.getAttribute("data-cart-order");
  if (!P) { var f0 = d.querySelector("form[data-cart]"); P = f0 && f0.getAttribute("action"); }
  P = P && local(P) ? P.split("?")[0] : "";
  function word(k, dflt) { return (mark && mark.getAttribute("data-cart-" + k)) || dflt; }
  var BAG = word("word", "bag"), YOUR = word("your", "Your " + BAG), MORE = word("more", "Keep shopping");

  // A copy of o without the keys gone says are gone.
  function without(o, gone) {
    var out = {};
    for (var k in o) if (has.call(o, k) && !gone(k)) out[k] = o[k];
    return out;
  }
  // The store: {o: {path: {l: [lines], t}}, s: {path: sent}, p: pending}.
  // A line is {k: key, id, n: name, c: choices, u: unit kobo, q, m: most,
  // i: photo, o: {group: choice}}.
  function load() {
    var v = null;
    try { v = JSON.parse(w.localStorage.getItem(K)); } catch { /* storage off */ }
    if (!v || typeof v !== "object") v = {};
    v.o = v.o || {}; v.s = v.s || {};
    v.o = without(v.o, function (p) { return !(v.o[p].t > Date.now() - 14 * DAY); });
    return v;
  }
  var S = load();
  function save() { try { w.localStorage.setItem(K, JSON.stringify(S)); } catch { /* storage off */ } }
  function lines(p) { return (S.o[p || P] && S.o[p || P].l) || []; }
  function setLines(l, p) {
    var k = p || P;
    if (l.length) S.o[k] = { l: l, t: Date.now() };
    else S.o = without(S.o, function (x) { return x === k; });
    save();
  }
  function count(l) { var n = 0; l.forEach(function (x) { n += x.q; }); return n; }
  function total(l) { var t = 0; l.forEach(function (x) { t += x.u * x.q; }); return t; }
  function same(a, c) {
    for (var k in a) if (has.call(a, k) && a[k] !== c[k]) return false;
    for (k in c) if (has.call(c, k) && a[k] !== c[k]) return false;
    return true;
  }
  function sig(l) { return l.map(function (x) { return x.k + ":" + x.q + ":" + JSON.stringify(x.o || {}); }).sort().join("|"); }
  // The details step's address with the cart in it, as the bag step sends it.
  function checkout(p) {
    var q = new URLSearchParams({ step: "details" });
    lines(p).forEach(function (x) {
      q.set("q." + x.k, x.q);
      for (var g in x.o) if (has.call(x.o, g)) q.set(g === "n" ? "n." + x.k : "o." + x.k + "." + g, x.o[g]);
    });
    return (p || P) + "?" + q;
  }

  function bagHref() { return checkout().replace("?step=details", "?step=bag"); }

  // Adding: the same item with the same choices adds to its line; other
  // choices are a line of their own, <id>~2 to ~9, as the server reads them.
  // A cart changed by hand is a new one, never the order already sent.
  function unsent() { S.s = without(S.s, function (x) { return x === P; }); }
  function add(x) {
    var l = lines(), key = "", k, y, i;
    unsent();
    for (i = 0; i < l.length && !key; i++) {
      y = l[i];
      if (y.id === x.id && same(y.o || {}, x.o || {})) { y.q = Math.min(y.m || 20, y.q + x.q); key = y.k; }
    }
    if (!key) {
      var taken = {};
      l.forEach(function (z) { taken[z.k] = 1; });
      for (k = 1; k <= 9 && !key; k++) if (!taken[y = k === 1 ? x.id : x.id + "~" + k]) key = y;
      if (!key) return false; // nine lines of it already
      x.k = key; x.q = Math.min(x.m || 20, x.q);
      l.push(x);
    }
    setLines(l);
    return true;
  }
  function change(key, by, to) {
    unsent();
    var l = lines().filter(function (x) {
      if (x.k !== key) return true;
      x.q = to != null ? to : Math.min(x.m || 20, x.q + by);
      return x.q > 0;
    });
    setLines(l);
    draw();
  }

  // A form that adds: a card's + or an item's page. Its quantity is
  // q.<id>, its choices o.<id>.<group>; its sizes, picked, name the line.
  function fromForm(f) {
    var x = { id: "", q: 0, o: {}, c: [] }, j, e, m, b = f.querySelector("[data-price]");
    for (j = 0; j < f.elements.length; j++) {
      e = f.elements[j];
      if (!e.name || (/radio|checkbox/.test(e.type) && !e.checked)) continue;
      if ((m = /^q\.([\w:-]+)$/.exec(e.name))) { x.id = m[1]; x.q = int(e.value, 0); x.m = int(e.getAttribute("max"), 0) || int(f.getAttribute("data-max"), 20); }
      // A group of any's ticks are one field, "0,2" (P7); a note is "n".
      else if ((m = /^o\.[\w:-]+\.(\d+)$/.exec(e.name))) { x.o[m[1]] = x.o[m[1]] ? x.o[m[1]] + "," + e.value : e.value; x.c.push(label(e)); }
      else if (/^n\./.test(e.name) && e.value.trim()) x.o.n = e.value.trim();
      else if (e.closest("[data-size-choice]")) x.c.push(e.value);
    }
    x.u = int(b ? b.getAttribute("data-price") : f.getAttribute("data-price"), 0);
    each("input[data-add]:checked", function (o) { x.u += int(o.getAttribute("data-add"), 0); }, f);
    x.n = f.getAttribute("data-name") || "";
    x.i = f.getAttribute("data-img") || "";
    x.c = x.c.join(", ");
    return x;
  }
  // A choice's name, without what it adds ("Large", not "Large +₦500").
  function label(e) { var s = e.parentNode.querySelector("span"), t = s && s.firstChild; return ((t && t.nodeType === 3 ? t.nodeValue : s && s.textContent) || e.value).replace(/\s*\(?\+₦.*$/, "").trim(); }

  // The note that says what was added, with a way to the bag.
  var toast, toastT;
  function say(text) {
    if (!toast) {
      toast = el("div", "cart-toast");
      toast.setAttribute("role", "status");
      toast.appendChild(el("span"));
      var v = el("button", "cart-toast-go", "View " + BAG);
      v.type = "button";
      v.addEventListener("click", function () { open(v); });
      toast.appendChild(v);
      d.body.appendChild(toast);
    }
    toast.firstChild.textContent = text;
    toast.classList.add("is-on");
    clearTimeout(toastT);
    toastT = setTimeout(function () { toast.classList.remove("is-on"); }, 4000);
  }

  // The drawer, over the page: closing it leaves the buyer where they were.
  var shade, drawer, list, foot, empty, opener;
  function build() {
    shade = el("div", "cart-shade"); shade.hidden = true;
    drawer = el("div", "cart-drawer"); drawer.hidden = true;
    drawer.setAttribute("role", "dialog"); drawer.setAttribute("aria-modal", "true"); drawer.setAttribute("aria-labelledby", "cart-h");
    var head = el("div", "cart-head"), h = el("h2", "cart-h", YOUR), x = el("button", "cart-x", "×");
    h.id = "cart-h"; x.type = "button"; x.setAttribute("aria-label", "Close");
    head.appendChild(h); head.appendChild(x);
    list = el("ul", "cart-lines");
    empty = el("div", "cart-empty");
    empty.appendChild(el("p", "", "Your " + BAG + " is empty."));
    foot = el("div", "cart-foot");
    foot.innerHTML = '<p class="cart-sub"><span>Subtotal</span> <strong></strong></p><p class="cart-note">Delivery or pickup, and how to pay, are chosen at checkout.</p><a class="btn btn-primary btn-brand btn-block cart-go">Checkout</a>';
    [empty, foot].forEach(function (z) {
      var m = el("button", "btn btn-block cart-more", MORE); m.type = "button";
      m.addEventListener("click", close);
      z.appendChild(m);
    });
    drawer.appendChild(head); drawer.appendChild(list); drawer.appendChild(empty); drawer.appendChild(foot);
    d.body.appendChild(shade); d.body.appendChild(drawer);
    x.addEventListener("click", close);
    shade.addEventListener("click", close);
    drawer.addEventListener("keydown", function (ev) {
      if (ev.key === "Escape") close();
      if (ev.key !== "Tab") return;
      // What can be reached now: the empty state's and the lines' hidden
      // parts are not.
      var f = [].filter.call(drawer.querySelectorAll("button, a[href], input"), function (e) { return e.offsetParent !== null; }), a = f[0], z = f[f.length - 1];
      if (ev.shiftKey && d.activeElement === a) { ev.preventDefault(); z.focus(); }
      else if (!ev.shiftKey && d.activeElement === z) { ev.preventDefault(); a.focus(); }
    });
  }
  function open(from) {
    if (!drawer) build();
    opener = from && from.focus ? from : d.activeElement;
    drawDrawer();
    shade.hidden = drawer.hidden = false;
    d.documentElement.classList.add("cart-open");
    if (toast) toast.classList.remove("is-on");
    drawer.querySelector(".cart-x").focus();
  }
  function close() {
    if (!drawer || drawer.hidden) return;
    shade.hidden = drawer.hidden = true;
    d.documentElement.classList.remove("cart-open");
    if (opener && opener.focus && d.contains(opener)) opener.focus();
  }
  function stepper(q, name, on) {
    var s = el("span", "cart-step"), m = el("button", "", "−"), n = el("b", "", String(q)), p = el("button", "", "+");
    m.type = p.type = "button";
    m.setAttribute("aria-label", "One fewer " + name);
    p.setAttribute("aria-label", "One more " + name);
    n.setAttribute("aria-live", "polite");
    m.addEventListener("click", function () { on(-1); });
    p.addEventListener("click", function () { on(1); });
    s.appendChild(m); s.appendChild(n); s.appendChild(p);
    return s;
  }
  function drawDrawer() {
    if (!drawer) return;
    // Focus stays on the same button of the same line (two lines of one
    // dish share their words), by its line and its role.
    var l = lines(), ae = d.activeElement, fk = ae && drawer.contains(ae) && ae.getAttribute("data-k"), fr = fk && ae.getAttribute("data-r");
    list.textContent = "";
    l.forEach(function (x) {
      var li = el("li", "cart-line"), t = el("div", "cart-text"), r = el("div", "cart-row"), rm = el("button", "cart-rm", "Remove");
      if (x.i && local(x.i) || /^https:\/\//.test(x.i)) { var im = el("img", "cart-thumb"); im.src = x.i; im.alt = ""; im.width = im.height = 64; li.appendChild(im); }
      t.appendChild(el("span", "cart-name", x.n));
      if (x.c) t.appendChild(el("span", "cart-opts", x.c));
      // The buyer's note tells two lines of one dish apart (P7).
      if (x.o && x.o.n) t.appendChild(el("span", "cart-opts", "Note: " + x.o.n));
      t.appendChild(el("span", "cart-unit", naira(x.u) + " each"));
      rm.type = "button"; rm.setAttribute("aria-label", "Remove " + x.n); rm.setAttribute("data-k", x.k); rm.setAttribute("data-r", "rm");
      rm.addEventListener("click", function () { change(x.k, 0, 0); var f = drawer.querySelector(".cart-x"); if (f) f.focus(); });
      var st = stepper(x.q, x.n, function (by) { change(x.k, by); }), bs = st.querySelectorAll("button");
      bs[0].setAttribute("data-k", x.k); bs[0].setAttribute("data-r", "m");
      bs[1].setAttribute("data-k", x.k); bs[1].setAttribute("data-r", "p");
      r.appendChild(st);
      r.appendChild(el("strong", "cart-amt", naira(x.u * x.q)));
      r.appendChild(rm);
      t.appendChild(r);
      li.appendChild(t);
      list.appendChild(li);
    });
    empty.hidden = l.length > 0;
    foot.hidden = list.hidden = !l.length;
    foot.querySelector("strong").textContent = naira(total(l));
    foot.querySelector(".cart-go").setAttribute("href", checkout());
    if (fk) {
      var b = [].filter.call(drawer.querySelectorAll("[data-k]"), function (e) { return e.getAttribute("data-k") === fk && e.getAttribute("data-r") === fr; })[0];
      if (b) b.focus();
      else { var x0 = drawer.querySelector(".cart-x"); if (x0) x0.focus(); }
    }
  }

  // The counts on the page, the bar, and each card's − n +.
  function draw() {
    var l = lines(), n = count(l), on = n > 0;
    each("[data-bag-n]", function (x) { x.textContent = n; });
    each("a[data-bag-link], a[data-cart-open]", function (x) {
      if (!x.hasAttribute("data-href")) x.setAttribute("data-href", x.getAttribute("href"));
      x.setAttribute("href", on ? bagHref() : x.getAttribute("data-href"));
    });
    each("[data-bag-items]", function (x) { x.textContent = n === 1 ? "item" : "items"; });
    each("[data-bag-t]", function (x) { x.textContent = naira(total(l)); });
    each("[data-bag-show]", function (x) { x.hidden = !on; });
    each("[data-bag-hide]", function (x) { x.hidden = on; });
    each("form[data-cart]:not([data-cart-page])", function (f) {
      var q = f.querySelector("input[name^='q.']"), id = q && q.name.slice(2), have = null, s = f.querySelector(".cart-step");
      l.forEach(function (x) { if (x.k === id) have = x; });
      f.classList.toggle("in-cart", !!have);
      if (!have) {
        if (!s) return;
        var back = s.contains(d.activeElement) && f.querySelector("[type=submit]");
        s.parentNode.removeChild(s);
        if (back) back.focus();
        return;
      }
      if (s) s.querySelector("b").textContent = have.q;
      else f.appendChild(stepper(have.q, have.n, function (by) { change(id, by); }));
    });
    drawDrawer();
  }

  function adder(f) {
    f.addEventListener("submit", function (ev) {
      if (!P) return;
      var x = fromForm(f);
      if (!x.id || x.q <= 0 || !x.n) return;
      ev.preventDefault();
      if (!add(x)) { say("You have nine kinds of " + x.n + " already."); return; }
      // The button pressed goes as the − n + takes its place: focus its +.
      var held = f.contains(d.activeElement);
      draw();
      var plus = held && f.querySelector(".cart-step button:last-child");
      if (plus && plus.offsetParent !== null) plus.focus();
      say(x.n + " is in your " + BAG);
      var pq = f.querySelector(".pdp-q input");
      if (pq) { pq.value = 1; pq.dispatchEvent(new w.Event("input", { bubbles: true })); }
    });
  }
  each("form[data-cart]", adder);

  // Order now, and the bag in the header: the cart when it has something,
  // else the menu.
  d.addEventListener("click", function (ev) {
    var a = ev.target.closest && ev.target.closest("a[href]");
    if (!a || !P || ev.defaultPrevented || ev.button || ev.metaKey || ev.ctrlKey || ev.shiftKey) return;
    if (a.getAttribute("href") !== P && !a.hasAttribute("data-cart-open") && !a.hasAttribute("data-bag-link")) return;
    var menu = d.querySelector("main section[id^='s'], .items");
    if (count(lines())) { ev.preventDefault(); open(a); return; }
    if (menu) { ev.preventDefault(); menu.scrollIntoView({ behavior: "smooth" }); }
    // No menu on this page: the link goes where it says, the order form.
  });

  // A bag or details page: the cart is what it shows. A details page whose
  // cart was just sent says so rather than filling the cart again.
  var sync = d.querySelector("[data-cart-sync]"), notices = [];
  function fromPage() {
    var l = [];
    each("[data-cart-line]", function (e) {
      var o = {}, k = e.getAttribute("data-key");
      new URLSearchParams(e.getAttribute("data-opts") || "").forEach(function (v, n) {
        var m = /^o\.[\w~:-]+\.(\d+)$/.exec(n);
        if (m) o[m[1]] = v;
        else if (/^n\./.test(n) && v) o.n = v;
      });
      l.push({ k: k, id: k.split("~")[0], n: e.getAttribute("data-name"), c: e.getAttribute("data-choices") || "", u: int(e.getAttribute("data-price"), 0), q: int(e.getAttribute("data-qty"), 0), m: int(e.getAttribute("data-max"), 20), i: e.getAttribute("data-img") || "", o: o });
    });
    return l;
  }
  function pageSent() {
    S = load();
    var sent = S.s[P], l = fromPage(), form = sync && sync.closest("form");
    notices.forEach(function (x) { x.parentNode.removeChild(x); });
    notices = [];
    // Just sent, these very lines: never put back in the cart, from the
    // bag page as from the details page (Back twice after sending); the
    // details page says so where its button was.
    if (sent && sent.at > Date.now() - DAY && sent.g === sig(l)) {
      if (!form || form.method !== "post") return true;
      // Said where each button was: the summary's on a wide screen, the
      // foot's on a phone.
      each("[type=submit]", function (b) {
        var n = el("p", "notice cart-sent");
        n.setAttribute("role", "status");
        n.appendChild(d.createTextNode("Already sent: " + sent.r + ". "));
        if (local(sent.h)) { var a = el("a", "", "See your order"); a.href = sent.h; n.appendChild(a); }
        b.parentNode.insertBefore(n, b);
        notices.push(n);
        b.classList.add("cart-gone");
      }, form);
      return true;
    }
    if (form) each("[type=submit]", function (b) { b.classList.remove("cart-gone"); }, form);
    return false;
  }
  // A bag page with nothing left in it (the items gone or sold out), or
  // a form sent without a cart: the cart is forgotten too, not left
  // looping to the empty page.
  if (d.querySelector("[data-bag-clear]:not([data-cart-ref])")) setLines([], P || w.location.pathname);
  // A bag or details page drawn again (a refusal, a change) is no send.
  if (sync && S.p) { S.p = null; save(); }
  if (P && sync && !pageSent()) setLines(fromPage());
  // Remove on the bag's own page takes the line out of the cart too.
  each(".bag-remove", function (r) {
    r.addEventListener("click", function () {
      var row = r.closest("[data-cart-line]");
      if (row) change(row.getAttribute("data-key"), 0, 0);
    });
  });

  // Sending: the cart waits to be emptied until the order's page shows.
  each("form[method=post][data-order]", function (f) {
    f.addEventListener("submit", function () {
      var l = sync ? fromPage() : [];
      if (!sync) each("input[name^='q.']", function (q) {
        var n = int(q.value, 0);
        if (n > 0) l.push({ k: q.name.slice(2), q: n, o: {} });
      }, f);
      S.p = { p: P, g: sig(l), at: Date.now() };
      save();
    });
  });
  var sentMark = d.querySelector("[data-cart-ref]");
  if (sentMark && S.p && S.p.at > Date.now() - 10 * 6e4 && local(S.p.p)) {
    S.s[S.p.p] = { r: sentMark.getAttribute("data-cart-ref"), h: w.location.pathname + w.location.search, g: S.p.g, at: Date.now() };
    var sent = S.p.p;
    S.o = without(S.o, function (x) { return x === sent; });
    S.p = null;
    save();
  }

  // Back to the shop by a link (an item's Back, the business's name):
  // where the buyer was on it, not its top (B11). Kept for the session.
  function ses() { try { return w.sessionStorage; } catch { return null; } }
  var SK = "taskiem-scroll:" + w.location.pathname, ss = ses();
  if (d.querySelector("[id^='s'] [data-cart], section[id^='s']")) {
    w.addEventListener("pagehide", function () { try { ss.setItem(SK, String(Math.round(w.scrollY))); } catch { /* storage off */ } });
    try {
      if (ss && ss.getItem("taskiem-back") === w.location.pathname && !w.location.hash) {
        var y = int(ss.getItem(SK), 0);
        if (y > 0) w.scrollTo(0, y);
      }
      if (ss) ss.removeItem("taskiem-back");
    } catch { /* storage off */ }
  }
  d.addEventListener("click", function (ev) {
    var a = ev.target.closest && ev.target.closest("a[href]");
    if (a && a.origin === w.location.origin && !a.hash && a.pathname !== w.location.pathname) {
      try { ss.setItem("taskiem-back", a.pathname); } catch { /* storage off */ }
    }
  }, true);

  w.addEventListener("pageshow", function (ev) { if (ev.persisted) { S = load(); if (sync) pageSent(); draw(); } });
  w.addEventListener("storage", function (ev) { if (ev.key === K) { S = load(); draw(); } });
  draw();

  // − and + beside a quantity, named for its item (data-stepper="<name>").
  function step(input, by) {
    var x = d.createElement("button"), name = input.getAttribute("data-stepper");
    x.type = "button"; x.className = "step"; x.textContent = by < 0 ? "−" : "+";
    x.setAttribute("aria-label", (by < 0 ? "One fewer" : "One more") + (name ? " " + name : ""));
    x.addEventListener("click", function () {
      var low = int(input.getAttribute("min"), 1), max = int(input.getAttribute("max"), 20) || 20;
      input.value = Math.max(low, Math.min(max, int(input.value, 0) + by));
      input.dispatchEvent(new w.Event("input", { bubbles: true }));
    });
    return x;
  }
  each("input[data-stepper]", function (e) {
    e.parentNode.insertBefore(step(e, -1), e);
    e.parentNode.insertBefore(step(e, 1), e.nextSibling);
  });
})();

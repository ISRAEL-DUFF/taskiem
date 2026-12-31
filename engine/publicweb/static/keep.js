// An order form that follows up a form left half-filled (forms-that-sell
// §6.1): once a valid phone or email is typed (the buyer need not leave
// the field), when what they are buying changes, and again when the page is
// hidden or left, it sends a keep with the contact and what is being
// bought, never anything else typed, and nothing once the form is sent.
// Without a script nothing is kept, and the form loses nothing.
(function () {
  "use strict";
  var el = document.querySelector("[data-keep]");
  var form = document.querySelector("form[method=post]");
  if (!el || !form) return;
  var url = el.getAttribute("data-keep");
  var token = el.getAttribute("data-keep-token");
  if (!url || !token) return;
  var sent = false;
  var last = "";
  // The host refuses a keep from a page younger than a person takes to
  // fill it in (formguard, 3 seconds), and says nothing: one that is ready
  // sooner (a phone filled in by the browser) waits for it.
  var opened = Date.now();
  var OLD = 4000;
  var timer = 0;
  function later(ms) {
    window.clearTimeout(timer);
    timer = window.setTimeout(keep, ms);
  }
  form.addEventListener("submit", function () { sent = true; });
  function phone(v) {
    v = v.replace(/[\s().-]/g, "");
    return /^(\+?234|0)[789][01]\d{8}$/.test(v) ? v : "";
  }
  function email(v) {
    return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v) ? v : "";
  }
  function value(name) {
    var f = form.querySelector("[name=\"" + name + "\"]");
    return f ? String(f.value || "").trim() : "";
  }
  function site() {
    if (window.parent === window) return "";
    var loc = window.location;
    if (loc.ancestorOrigins && loc.ancestorOrigins[0]) return loc.ancestorOrigins[0];
    try {
      return document.referrer ? new window.URL(document.referrer).origin : "";
    } catch {
      return "";
    }
  }
  function keep() {
    if (sent) return;
    var contact = phone(value("phone")) || email(value("email"));
    if (!contact) return;
    var young = OLD - (Date.now() - opened);
    if (young > 0) return later(young);
    var body = new window.URLSearchParams();
    body.set("keep", token);
    body.set("contact", contact);
    var hp = form.querySelector(".hp input");
    if (hp) body.set(hp.name, hp.value);
    var pkg = form.querySelector("input[name=pkg]:checked");
    if (pkg) body.set("pkg", pkg.value);
    var pz = value("pz");
    if (pz) body.set("pz", pz);
    var zone = value("zone");
    if (zone) body.set("zone", zone);
    var qty = form.querySelectorAll("input[name^=\"q.\"]");
    for (var i = 0; i < qty.length; i++) {
      if (parseInt(qty[i].value, 10) > 0) body.set(qty[i].name, qty[i].value);
    }
    // The form named WhatsApp (its line, or the box): said, so the
    // follow-up goes there only on that promise.
    if (el.hasAttribute("data-keep-wa")) body.set("named", "wa");
    var wa = form.querySelector("input[name=wa]");
    if (wa && wa.checked) body.set("wa", "1");
    var s = site();
    if (s) body.set("site", s);
    var text = body.toString();
    if (text === last) return;
    last = text;
    if (window.navigator.sendBeacon) {
      window.navigator.sendBeacon(url, new window.Blob([text], { type: "application/x-www-form-urlencoded" }));
    } else if (window.fetch) {
      window.fetch(url, { method: "POST", body: body, keepalive: true, credentials: "omit" });
    }
  }
  form.addEventListener("focusout", function (e) {
    var n = e.target && e.target.name;
    if (n === "phone" || n === "email") keep();
  });
  // Still in the field: a number is whole at its last digit; an email may
  // go on (a.co, a.com), so it waits longer.
  form.addEventListener("input", function (e) {
    var n = e.target && e.target.name;
    if (n === "phone") later(1000);
    else if (n === "email") later(5000);
  });
  form.addEventListener("change", keep);
  document.addEventListener("visibilitychange", function () {
    if (document.visibilityState === "hidden") keep();
  });
  window.addEventListener("pagehide", keep);
})();

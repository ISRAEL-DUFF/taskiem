// An order's live total, deposit and − + buttons: only shown, the server
// prices the order, and the form works without this script.
(function () {
  "use strict";
  var form = document.querySelector("form[data-order]");
  if (!form) return;
  var opened = Date.now();
  var inputs = form.querySelectorAll("input[data-price]");
  var zone = form.querySelector("select[name=zone]");
  // The most a line takes: its max, which may be 0 (none free), or 20.
  function most0(input) {
    var m = parseInt(input.getAttribute("max"), 10);
    return isNaN(m) ? 20 : m;
  }
  function naira(k) {
    var whole = String(Math.floor(k / 100)).replace(/\B(?=(\d{3})+(?!\d))/g, ",");
    var frac = k % 100;
    return "₦" + whole + (frac ? "." + (frac < 10 ? "0" : "") + frac : "");
  }
  function update() {
    var total = 0;
    for (var i = 0; i < inputs.length; i++) {
      var q = parseInt(inputs[i].value, 10);
      var p = parseInt(inputs[i].getAttribute("data-price"), 10);
      var most = most0(inputs[i]);
      // A choice's price adds to its line's, on the one-page form.
      var line = inputs[i].closest(".line"), picks = line ? line.querySelectorAll("select.opt") : [];
      for (var j = 0; j < picks.length; j++) {
        var o = picks[j].options[picks[j].selectedIndex];
        p += (o && parseInt(o.getAttribute("data-add"), 10)) || 0;
      }
      // Extras ticked in a group of any (P7).
      var ticks = line ? line.querySelectorAll("input.opt:checked") : [];
      for (j = 0; j < ticks.length; j++) p += parseInt(ticks[j].getAttribute("data-add"), 10) || 0;
      if (q > 0 && q <= most && p >= 0) total += q * p;
    }
    // A hire's lines are priced a day, for one set of days (P6b): the
    // total waits for both.
    var days = hireDays(), perDay = total;
    if (form.hasAttribute("data-hire")) total = days > 0 ? total * days : 0;
    // The area's fee, while delivery is chosen.
    var fee = 0;
    var how = form.querySelector("input[name=fulfilment]:checked");
    var opt = zone && zone.options[zone.selectedIndex];
    if (total > 0 && opt && opt.value && (!form.querySelector("input[name=fulfilment]") || (how && how.value === "delivery"))) {
      fee = parseInt(opt.getAttribute("data-fee"), 10) || 0;
    }
    // No deposit paying at the door; one is ₦1 or more and less than the
    // whole (as the server takes it). The button says what is paid now.
    // Paying when it arrives is for delivery only, as the server takes it:
    // with Pickup chosen it is paid now, whatever the hidden choice says.
    var ways = !!form.querySelector("input[name=fulfilment]"), delivering = !ways || !!(how && how.value === "delivery");
    var later = form.querySelector("input[name=pay]:checked"), off = !!(later && later.value === "on_delivery") && delivering;
    var split = form.querySelectorAll(".bag-split"), el = function (x) { return form.querySelector(x); };
    var pct = parseInt(form.getAttribute("data-deposit-pct"), 10) || 0, due = total + fee, part = Math.floor((due * pct + 99) / 100);
    var dep = el("[data-deposit]"), bal = el("[data-balance]"), all = function (x, fn) { var l = form.querySelectorAll(x); for (var k = 0; k < l.length; k++) fn(l[k]); };
    if (!(pct > 0 && pct < 100 && part >= 100 && part < due)) { off = off || pct > 0; part = due; }
    for (var s = 0; s < split.length; s++) split[s].hidden = off;
    if (dep && bal) { dep.textContent = naira(part); bal.textContent = naira(due - part); }
    all("[data-pay]", function (x) { x.textContent = naira(part); });
    var paysLater = !!(later && later.value === "on_delivery") && delivering;
    if (el("[data-pay-later]")) {
      all("[data-pay-later]", function (x) { x.hidden = !paysLater; });
      all("[data-pay-now]", function (x) { x.hidden = paysLater; });
    }
    var span = form.hasAttribute("data-hire") && days > 0 ? " for " + days + (days === 1 ? " day" : " days") : "";
    all("[data-total]", function (x) {
      x.textContent = total > 0 ? "Total: " + naira(total + fee) + span + (fee > 0 ? " with " + naira(fee) + " delivery" : "")
        : perDay > 0 ? naira(perDay) + " a day. Choose your days for the total." : "";
    });
    // Pickup or delivery: only the fields the way chosen needs (C4).
    if (form.querySelector("input[name=fulfilment]")) {
      all("[data-for]", function (x) { x.hidden = !how || how.value !== x.getAttribute("data-for"); });
    }
  }
  // A hire's days, first to last, both counted; 0 until both are chosen.
  function hireDays() {
    var a = form.querySelector("input[name=hire_from]"), b = form.querySelector("input[name=hire_to]");
    var d1 = a ? Date.parse(a.value) : NaN, d2 = b ? Date.parse(b.value) : NaN;
    return d2 >= d1 ? Math.round((d2 - d1) / 864e5) + 1 : 0;
  }
  // What is free of each item for the days chosen (F8): asked of the
  // form's page, and said on each line; the server still refuses more.
  var free = form.querySelector("[data-free]"), asked = "";
  function askFree() {
    var a = form.querySelector("input[name=hire_from]"), b = form.querySelector("input[name=hire_to]");
    if (!free || !window.fetch || !a || !b || hireDays() < 1) return;
    var q = "?free=1&from=" + encodeURIComponent(a.value) + "&to=" + encodeURIComponent(b.value);
    if (q === asked) return;
    asked = q;
    window.fetch(free.getAttribute("data-free") + q, { credentials: "same-origin" }).then(function (r) { return r.ok ? r.json() : null; }).then(function (got) {
      if (!got || !got.items || q !== asked) return;
      var lefts = form.querySelectorAll("[data-left]");
      for (var i = 0; i < lefts.length; i++) {
        var n = got.items[lefts[i].getAttribute("data-left")];
        if (typeof n !== "number") continue;
        lefts[i].textContent = n > 0 ? n + " free for those days" : "None free for those days";
        var input = lefts[i].closest(".line").querySelector("input[data-price]");
        if (input) {
          input.setAttribute("max", String(n));
          if ((parseInt(input.value, 10) || 0) > n) input.value = String(n);
        }
      }
      update();
    }, function () { asked = ""; });
  }
  function step(input, by, label) {
    var b = document.createElement("button");
    b.type = "button";
    b.className = "step";
    b.textContent = by < 0 ? "\u2212" : "+";
    b.setAttribute("aria-label", label);
    b.addEventListener("click", function () {
      var q = (parseInt(input.value, 10) || 0) + by;
      var most = most0(input);
      input.value = String(Math.max(0, Math.min(most, q)));
      update();
    });
    return b;
  }
  for (var i = 0; i < inputs.length; i++) {
    var input = inputs[i];
    if (input.type === "hidden") continue;
    var name = (form.querySelector('label[for="' + input.id + '"] .line-name') || {}).textContent || "";
    var box = document.createElement("span");
    box.className = "stepper";
    input.parentNode.insertBefore(box, input);
    box.appendChild(step(input, -1, "One fewer " + name));
    box.appendChild(input);
    box.appendChild(step(input, 1, "One more " + name));
  }
  // The map pin: the browser's location, if asked (the server makes it a link).
  var pin = form.querySelector("input[data-pin]");
  if (pin && window.navigator.geolocation) {
    var here = document.createElement("button");
    here.type = "button";
    here.className = "btn btn-small";
    here.textContent = "Use my location";
    here.addEventListener("click", function () {
      here.disabled = true;
      window.navigator.geolocation.getCurrentPosition(
        function (p) {
          pin.value = p.coords.latitude.toFixed(6) + "," + p.coords.longitude.toFixed(6);
          here.textContent = "Location added";
        },
        function () {
          here.disabled = false;
          here.textContent = "Location not available";
        },
        { timeout: 15000 }
      );
    });
    pin.parentNode.appendChild(here);
  }
  form.addEventListener("input", update);
  form.addEventListener("change", update);
  // A group of any takes up to its most: the rest are off once it is
  // reached (shopping plan P7). The server holds to it too.
  function most(root) {
    var gs = root.querySelectorAll("fieldset[data-most]");
    for (var g = 0; g < gs.length; g++) {
      var m = parseInt(gs[g].getAttribute("data-most"), 10) || 0, boxes = gs[g].querySelectorAll("input[type=checkbox]"), on = 0, b;
      for (b = 0; b < boxes.length; b++) if (boxes[b].checked) on++;
      for (b = 0; b < boxes.length; b++) boxes[b].disabled = m > 0 && on >= m && !boxes[b].checked;
    }
  }
  form.addEventListener("change", function () { most(form); });
  most(form);
  form.addEventListener("change", askFree);
  // Sent once on a slow connection; back on the page frees the button.
  if ((form.getAttribute("method") || "").toLowerCase() === "post") {
    var sends = form.querySelectorAll("button[type=submit]");
    form.addEventListener("submit", function (ev) {
      // Sent in the first seconds (autofill, one tap): it waits a moment
      // and goes by itself, rather than being refused as too fast (C8).
      var wait = opened + 3500 - Date.now();
      if (wait > 0 && form.requestSubmit) {
        ev.preventDefault();
        ev.stopImmediatePropagation();
        for (var i = 0; i < sends.length; i++) sends[i].disabled = true;
        setTimeout(function () { opened = 0; for (var i = 0; i < sends.length; i++) sends[i].disabled = false; form.requestSubmit(); }, wait);
        return;
      }
      setTimeout(function () { for (var i = 0; i < sends.length; i++) sends[i].disabled = true; }, 0);
    });
    window.addEventListener("pageshow", function () { for (var i = 0; i < sends.length; i++) sends[i].disabled = false; });
  }
  update();
})();

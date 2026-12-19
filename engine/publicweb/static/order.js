// An order's live total, deposit and − + buttons: only shown, the server
// prices the order, and the form works without this script.
(function () {
  "use strict";
  var form = document.querySelector("form[data-order]");
  if (!form) return;
  var opened = Date.now();
  var inputs = form.querySelectorAll("input[data-price]");
  var zone = form.querySelector("select[name=zone]");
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
      var most = parseInt(inputs[i].getAttribute("max"), 10) || 20;
      // A choice's price adds to its line's, on the one-page form.
      var line = inputs[i].closest(".line"), picks = line ? line.querySelectorAll("select.opt") : [];
      for (var j = 0; j < picks.length; j++) {
        var o = picks[j].options[picks[j].selectedIndex];
        p += (o && parseInt(o.getAttribute("data-add"), 10)) || 0;
      }
      if (q > 0 && q <= most && p >= 0) total += q * p;
    }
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
    all("[data-total]", function (x) { x.textContent = total > 0 ? "Total: " + naira(total + fee) + (fee > 0 ? " with " + naira(fee) + " delivery" : "") : ""; });
    // Pickup or delivery: only the fields the way chosen needs (C4).
    if (form.querySelector("input[name=fulfilment]")) {
      all("[data-for]", function (x) { x.hidden = !how || how.value !== x.getAttribute("data-for"); });
    }
  }
  function step(input, by, label) {
    var b = document.createElement("button");
    b.type = "button";
    b.className = "step";
    b.textContent = by < 0 ? "\u2212" : "+";
    b.setAttribute("aria-label", label);
    b.addEventListener("click", function () {
      var q = (parseInt(input.value, 10) || 0) + by;
      var most = parseInt(input.getAttribute("max"), 10) || 20;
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

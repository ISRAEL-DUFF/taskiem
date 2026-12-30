// The booking form's days without a page load, and the customer's details
// kept on this device for their next booking (shopping plan F17). Only
// shown: the server offers the times and checks the one sent, and the
// form works without this script.
(function () {
  "use strict";
  var KEY = "taskiem-me";
  var days = document.querySelector('nav[aria-label="Days"]');
  function swap(href) {
    if (!window.fetch || !window.DOMParser) { window.location.assign(href); return; }
    window.fetch(href, { credentials: "same-origin" }).then(function (r) { return r.ok ? r.text() : Promise.reject(r.status); }).then(function (html) {
      var doc = new window.DOMParser().parseFromString(html, "text/html");
      var nextDays = doc.querySelector('nav[aria-label="Days"]'), nextSlots = doc.querySelector("fieldset.slots"), slots = document.querySelector("fieldset.slots");
      if (!nextDays || !nextSlots || !slots || !days) { window.location.assign(href); return; }
      days.innerHTML = nextDays.innerHTML;
      slots.replaceWith(document.importNode(nextSlots, true));
      if (window.history.replaceState) window.history.replaceState(null, "", href);
      var first = document.querySelector('fieldset.slots input[type="radio"]');
      if (first) first.focus();
    }).catch(function () { window.location.assign(href); });
  }
  if (days) {
    days.addEventListener("click", function (ev) {
      var a = ev.target.closest ? ev.target.closest("a[href]") : null;
      if (!a || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.button) return;
      ev.preventDefault();
      swap(a.getAttribute("href"));
    });
  }
  // Their name, phone and email, kept in this browser only.
  var form = document.querySelector("form[method=post]");
  var fields = ["name", "phone", "email"];
  if (form && form.querySelector('input[name="name"]')) {
    var me = null;
    try { me = JSON.parse(window.localStorage.getItem(KEY) || "null"); } catch { me = null; }
    if (me) {
      fields.forEach(function (n) {
        var input = form.querySelector('input[name="' + n + '"]');
        if (input && !input.value && typeof me[n] === "string") input.value = me[n];
      });
    }
    form.addEventListener("submit", function () {
      var keep = {};
      fields.forEach(function (n) { var input = form.querySelector('input[name="' + n + '"]'); if (input) keep[n] = input.value; });
      try { window.localStorage.setItem(KEY, JSON.stringify(keep)); } catch { /* kept nowhere */ }
    });
  }
})();

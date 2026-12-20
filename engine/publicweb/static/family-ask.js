// Ask by voice on a family's fees page (docs/spec/voice.md §36): records
// a question at the parent's tap, one minute at most, sends it to the
// page's own /ask and shows the answer above. The recording is not kept
// here or on the server. Without this script (or a browser that cannot
// record) the bar stays hidden and the typed box asks the same question.
(function () {
  "use strict";
  var bar = document.querySelector("[data-ask-voice]");
  if (!bar || !window.MediaRecorder || !navigator.mediaDevices || !navigator.mediaDevices.getUserMedia || !window.fetch) return;
  var btn = bar.querySelector("[data-ask-record]");
  var state = bar.querySelector("[data-ask-state]");
  var out = document.querySelector("[data-ask-answer]");
  var url = bar.getAttribute("data-ask-voice");
  var rec = null, chunks = [], timer = null, stream = null;
  bar.hidden = false;

  function say(text) { state.textContent = text; }
  function stopStream() {
    if (stream) { stream.getTracks().forEach(function (t) { t.stop(); }); stream = null; }
  }
  function show(a) {
    out.textContent = "";
    var box = document.createElement("div");
    box.className = "notice fam-answer";
    if (a.asked) {
      var q = document.createElement("p");
      q.className = "hint";
      q.textContent = "You asked: “" + a.asked + "”";
      box.appendChild(q);
    }
    (a.lines || []).forEach(function (l) {
      var p = document.createElement("p");
      p.textContent = l;
      box.appendChild(p);
    });
    if (a.link && a.link.url) {
      var link = document.createElement("a");
      link.className = "btn btn-primary btn-block";
      link.href = a.link.url;
      link.textContent = a.link.label;
      box.appendChild(link);
    }
    out.appendChild(box);
  }
  function send(blob) {
    say("Putting your question in words…");
    btn.disabled = true;
    fetch(url, { method: "POST", body: blob, headers: { "Content-Type": blob.type || "audio/webm" }, credentials: "same-origin" })
      .then(function (r) { return r.json(); })
      .then(function (a) {
        if (a.error) { say(a.error); return; }
        show(a);
        say("Tap, ask your question, and tap again. One minute at most.");
      })
      .catch(function () { say("That could not be sent. Type the question instead."); })
      .then(function () { btn.disabled = false; });
  }
  function stop() {
    if (timer) { clearTimeout(timer); timer = null; }
    if (rec && rec.state !== "inactive") rec.stop();
    btn.setAttribute("aria-pressed", "false");
    btn.textContent = "Ask by voice";
  }
  btn.addEventListener("click", function () {
    if (rec && rec.state === "recording") { stop(); return; }
    navigator.mediaDevices.getUserMedia({ audio: true }).then(function (s) {
      stream = s;
      chunks = [];
      rec = new MediaRecorder(s);
      rec.ondataavailable = function (e) { if (e.data && e.data.size) chunks.push(e.data); };
      rec.onstop = function () {
        stopStream();
        var blob = new Blob(chunks, { type: rec.mimeType || "audio/webm" });
        chunks = [];
        if (blob.size) send(blob);
      };
      rec.start();
      btn.setAttribute("aria-pressed", "true");
      btn.textContent = "Stop and ask";
      say("Listening… tap again when you have asked.");
      timer = setTimeout(stop, 60000);
    }).catch(function () {
      say("The microphone could not be used. Type the question instead.");
    });
  });
})();

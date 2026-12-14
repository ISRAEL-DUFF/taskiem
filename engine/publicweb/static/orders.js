// A "Your orders" page's small help (orderslink.go): the code's resend
// counts down and comes back by itself, and six digits typed send the
// code. The page works without it: Send again is pressed after the
// minute, the code sent with its button.
(function () {
  var wait = document.querySelector('[data-wait]');
  if (wait) {
    var left = parseInt(wait.getAttribute('data-wait'), 10) || 0;
    var btn = document.getElementById('again');
    var tick = function () {
      if (left <= 0) {
        wait.textContent = '';
        if (btn) { btn.disabled = false; }
        return;
      }
      wait.textContent = 'in ' + Math.floor(left / 60) + ':' + ('0' + (left % 60)).slice(-2);
      left -= 1;
      setTimeout(tick, 1000);
    };
    tick();
  }
  var box = document.getElementById('code');
  if (box) {
    box.addEventListener('input', function () {
      var v = box.value.replace(/\D/g, '').slice(0, 6);
      if (v !== box.value) { box.value = v; }
      if (v.length === 6 && box.form && !box.form.dataset.sent) {
        box.form.dataset.sent = '1';
        box.form.submit();
      }
    });
  }
})();

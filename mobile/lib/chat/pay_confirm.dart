// How the phone app confirms a payment (docs/spec/chat-pay-people.md,
// "How a payment is confirmed in the app"): the fingerprint first, then
// the PIN, and only then the passkey. One chooser for every place the app
// sends a payment (the Pay sheet, a payment opened from the Payments page
// or a chat, a row of a list confirmed again), so each asks the same way
// and says the same words. The web keeps the passkey first.
//
//   - The fingerprint (lib/app/pay_key.dart) when this phone has the
//     person's pay key and the payment is one it may pay (up to ₦500,000,
//     not a changed account, not a row of a list); the server's challenge
//     says no for the rest (its limit today, the owner's OK), and the
//     chooser goes on to the next way with the reason.
//   - The PIN when the server offers it (`pin` among the methods of its
//     answer to a confirm with no proof, with `pin_limit_kobo`): the pad
//     is shown at once. A wrong PIN keeps the pad; a PIN that cannot pay
//     (locked, over its limit) goes on to the next way with its words.
//   - The passkey only when neither can: the one line why is on the
//     sheet before the passkey is asked for (the server's `pin_why` says
//     why the PIN cannot). A phone that cannot use a passkey, or a person
//     with none, is told to pay from the web, or less with the PIN.
//   - A code from the authenticator, where the server offers one.
//
// The person can still choose another way ("Use PIN instead"). Every
// proof is for this payment alone (its id), and "pay again" (the same
// payment in the last day) goes with whichever way pays.

import 'dart:async';

import 'pay_diary.dart' show bankNameCase;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../app/pay_key.dart';
import '../kit/forms.dart' show FormProblem, errorWords;
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/open_money.dart' show TkSending, showTkOpenSheet;
import '../kit/sheet.dart';
import '../screens/sign_in.dart' show CodeBoxes;
import '../screens/you_pin.dart' show pinDigits;
import '../theme/look.dart';
import 'approve.dart' show TkTextBox;
import 'pay_sheet.dart' show paymentName, paymentSentWords, paymentWhere, purposeWords;
import 'pin_pad.dart';
import 'words.dart' show naira;
import 'pay_from_wallet.dart' show youPaysTitle;

/// The ways the app confirms a payment, in the order it tries them.
enum PayWay { fingerprint, pin, passkey, code, none }

/// What the fingerprint may pay in one payment (api/payments_fingerprint.go).
const fingerprintOneKobo = 50000000;

/// What the PIN may pay in one payment (api/payments_pin.go).
const pinOneKobo = 10000000;

/// Said before the passkey of a list (payment_batches.go takes nothing
/// else).
const severalNeedPasskey = 'Paying several people at once needs your passkey.';

/// Said while it is not known whether a payment went.
const payNotKnown = 'It may have gone. Taskiem is asked again; it is never sent twice.';

/// The answer to a proof was lost (no answer, or the server failed): the
/// payment may have gone.
class _Lost implements Exception {
  const _Lost(this.why);
  final Object why;
}

/// How one payment is confirmed on this phone, and its state: the way
/// chosen, why, the PIN or code typed, what went wrong. A sheet listens to
/// it, shows [parts] and calls [pay] from its main button.
class PayConfirm extends ChangeNotifier {
  PayConfirm(this.auth, Payment payment, {this.revote = false}) : _p = payment, again = payment.again == true;

  final Auth auth;

  /// Sent already, and its run waits for the payer's own OK, which did not
  /// reach it: confirmed again (the server takes it from the payer).
  final bool revote;
  Payment _p;
  Payment get payment => _p;

  /// The same payment made in the last day: said yes to.
  bool again;
  String? againWords;

  PayWay way = PayWay.passkey;

  /// The one line why this way: before the passkey, or after the
  /// fingerprint or the PIN said no.
  String? why;

  /// What the server said of the payment with no proof: asked, the ways.
  bool _asked = false;
  bool? pinOffered;
  int? pinLimit;
  String? _pinWhy, _pinWords;
  bool _passkeyOnAccount = true;
  bool _codeOffered = false;

  /// This phone: its fingerprint key for the person, whether it can make
  /// one, whether it can use a passkey.
  String? fpKey;
  bool fpCan = false;
  bool _fpRefused = false;
  String? _fpWords;
  bool passkeyHere = true;

  /// The way the person picked ("Use PIN instead"); null: the order.
  PayWay? _picked;

  bool busy = false;

  /// A proof was sent for it (a fresh payment closed unpaid is let go only
  /// when not).
  bool tried = false;
  String? error;
  String errorTitle = 'Not paid';

  final pin = TextEditingController();
  final code = TextEditingController();

  /// The PIN sheet (pin_pad.dart), set by the screen that pays: the PIN
  /// is asked for only when Pay is tapped, as a bank app asks. Without
  /// it, the digits are typed in [pin] on the sheet.
  Future<PinOutcome> Function(PinAsk ask)? pinPad;

  /// "Forgot PIN?" on the PIN sheet: the PIN's own page.
  VoidCallback? onForgotPin;

  /// Told when a payment whose answer was lost turns out to have gone.
  ValueChanged<Payment>? onWent;

  /// A proof's answer was lost and what came of it is not known yet; the
  /// payment is read every few seconds until it is.
  bool get unknown => _maybe;
  bool _maybe = false;
  Timer? _check;

  bool _gone = false;

  void _changed() {
    if (!_gone) notifyListeners();
  }

  @override
  void dispose() {
    _gone = true;
    _check?.cancel();
    pin.dispose();
    code.dispose();
    super.dispose();
  }

  bool get _prepared => _p.status == 'prepared' || revote;
  bool get _listRow => _p.batchId != null;
  bool get _changedAccount => _p.changedAccount == true;

  /// The fingerprint may pay it, as far as the phone knows.
  bool get fingerprintFits => fpKey != null && !_fpRefused && _p.amountKobo <= fingerprintOneKobo && !_changedAccount && !_listRow;

  bool get _passkeyUsable => _passkeyOnAccount && passkeyHere;

  /// The digits typed for the way chosen, and whether Pay may go.
  bool get ready {
    if (busy) return false;
    return switch (way) {
      PayWay.pin => pinPad != null || pin.text.replaceAll(RegExp(r'\D'), '').length == pinDigits,
      PayWay.code => code.text.replaceAll(RegExp(r'\D'), '').length == 6,
      PayWay.none => false,
      _ => true,
    };
  }

  /// Another payment in its place (prepared again): asked afresh.
  void reset(Payment p) {
    _p = p;
    again = p.again == true;
    againWords = null;
    _asked = false;
    pinOffered = null;
    pinLimit = null;
    _pinWhy = _pinWords = null;
    _passkeyOnAccount = true;
    _codeOffered = false;
    _fpRefused = false;
    _fpWords = null;
    _picked = null;
    tried = false;
    _maybe = false;
    _check?.cancel();
    error = null;
    pin.clear();
    code.clear();
    _choose();
    _changed();
  }

  /// The payment as it is now (read again, or sent).
  void took(Payment p) {
    _p = p;
    _changed();
  }

  /// A failure of the sheet's own (cancelling, preparing again).
  void fail(String title, String? words) {
    errorTitle = title;
    error = words;
    _changed();
  }

  /// What the phone has, then (for a payment not sent yet) what the server
  /// offers, so the sheet opens on the way that will pay.
  Future<void> look() async {
    try {
      fpKey = await payKeyHere(auth);
      fpCan = await payKeys.available();
    } on Object {
      fpKey = null;
    }
    passkeyHere = await passkeys.available();
    _choose();
    _changed();
    if (!_prepared) return;
    try {
      final p = await _ask();
      if (p != null) _p = p;
    } on Object {
      // Asked again when Pay is tapped.
    }
    _choose();
    _changed();
  }

  /// The confirm with no proof: what stops the payment (the same payment
  /// again) and the ways the server takes for it. Never pays: a person's
  /// payment always takes a proof.
  Future<Payment?> _ask() async {
    try {
      return (await auth.api.confirmPayment(id: _p.id, body: ConfirmPaymentRequest(again: again ? true : null))).payment;
    } on ApiError catch (e) {
      final code = e.body['code'];
      if (code == 'pay_again') {
        again = true;
        againWords = e.message;
        return null;
      }
      if (e.status != 403 || e.body['step_up'] == null) rethrow;
      final methods = ((e.body['methods'] as List?) ?? const []).whereType<String>().toList();
      final limit = e.body['pin_limit_kobo'];
      _asked = true;
      pinOffered = methods.contains('pin');
      pinLimit = limit is num ? limit.toInt() : null;
      _passkeyOnAccount = methods.contains('passkey');
      _codeOffered = methods.contains('totp');
      final pw = e.body['pin_why'], words = e.body['pin_words'];
      if (pinOffered != true && pw is String) {
        _pinWhy = pw;
        _pinWords = words is String ? words : null;
      }
      return null;
    }
  }

  /// Whether [w] can be used for this payment now, as far as is known.
  bool _can(PayWay w) => switch (w) {
    PayWay.fingerprint => fingerprintFits,
    PayWay.pin => pinOffered == true,
    PayWay.passkey => _passkeyUsable,
    PayWay.code => _codeOffered,
    PayWay.none => true,
  };

  /// The way, in the order, unless the person picked one; and why.
  void _choose() {
    final picked = _picked;
    if (picked != null && _can(picked)) {
      way = picked;
      why = null;
      return;
    }
    _picked = null;
    if (fingerprintFits) {
      way = PayWay.fingerprint;
      why = null;
    } else if (pinOffered == true) {
      way = PayWay.pin;
      why = _fpWords == null ? null : 'Your fingerprint can’t pay this one now, so use your PIN.';
    } else if (!_asked && !_localPasskeyOnly) {
      // Not known yet: Pay asks first.
      way = PayWay.passkey;
      why = null;
    } else if (_passkeyUsable) {
      way = PayWay.passkey;
      why = passkeyWhy;
    } else if (_codeOffered) {
      way = PayWay.code;
      why = null;
    } else {
      way = PayWay.none;
      why = noPasskeyWords;
    }
  }

  /// What the phone knows makes it a passkey's, whatever the server says.
  bool get _localPasskeyOnly => _listRow || _changedAccount || _p.amountKobo > fingerprintOneKobo || (_p.amountKobo > pinOneKobo && !fingerprintFits && fpKey == null);

  /// Why the passkey, in one line.
  String get passkeyWhy {
    if (_listRow) return revote ? 'It was sent with others at once, so confirming it again needs your passkey.' : severalNeedPasskey;
    if (_changedAccount) return 'You changed this account’s details since you last paid it, so it needs your passkey.';
    final hasFp = fpKey != null;
    switch (_pinWhy) {
      case 'pin_passkey_only':
        return 'This one waits for the owner’s OK, so it needs your passkey.';
      case 'pin_locked':
        return _pinWords ?? 'Your PIN is locked for now, so it needs your passkey.';
      case 'no_pin':
        if (_fpWords != null) return 'Your fingerprint can’t pay this one and you have no PIN set, so it needs your passkey.';
        return 'You have no PIN set, so it needs your passkey.';
      case 'pin_limit':
        return hasFp || _p.amountKobo > fingerprintOneKobo
            ? 'This is above your PIN and fingerprint limits, so it needs your passkey.'
            : 'This is above your PIN’s limit, so it needs your passkey.';
    }
    if (_p.amountKobo > fingerprintOneKobo) return 'This is above your PIN and fingerprint limits, so it needs your passkey.';
    if (_p.amountKobo > pinOneKobo) {
      return hasFp ? 'This is above your PIN and fingerprint limits, so it needs your passkey.' : 'This is above your PIN’s limit, so it needs your passkey.';
    }
    final fp = _fpWords;
    if (fp != null) return '${fp.replaceAll(RegExp(r'\.$'), '')}, so it needs your passkey.';
    return 'Your PIN can’t pay this one, so it needs your passkey.';
  }

  /// On You with no passkey, most people's way there: what the PIN needs
  /// (its title and words) and the link to its page. Null otherwise.
  (String, String, String?)? get _youPinFirst {
    if (!auth.isYou || _passkeyOnAccount) return null;
    return switch (_pinWhy) {
      'no_pin' => ('Set a PIN first', 'You confirm what you pay with it.', 'Set a PIN'),
      'pin_locked' => ('Your PIN is locked', _pinWords ?? 'Wait a while, or change your PIN with a code to your phone.', 'Change your PIN'),
      'pin_limit' => ('Over your PIN’s limit', _pinWords ?? 'Pay less than ${naira(pinOneKobo)} with your PIN.', null),
      _ => ('This one needs a passkey', '${_changedAccount ? 'The account changed since you last paid it' : 'Your PIN cannot pay this one'}, and you have no passkey.', null),
    };
  }

  /// To the PIN's page; what can pay is asked again on the next Pay.
  void _toPin() {
    onForgotPin?.call();
    _asked = false;
    pinOffered = null;
    _pinWhy = _pinWords = null;
    _passkeyOnAccount = true;
    error = null;
    _choose();
    _changed();
  }

  /// When the passkey is needed and cannot be used here.
  String get noPasskeyWords {
    final how = _passkeyOnAccount ? 'This phone can’t use your passkey.' : 'You have no passkey yet: add one in Settings.';
    final plain = !_listRow && !_changedAccount && _pinWhy != 'pin_passkey_only' && _pinWhy != 'pin_locked';
    final tail = !plain
        ? ''
        : _pinWhy == 'no_pin'
        ? ', or set a PIN in Settings to pay up to ${naira(pinOneKobo)} with it'
        : (_pinWhy == 'pin_limit' || _p.amountKobo > pinOneKobo)
        ? ', or pay less than ${naira(pinOneKobo)} with your PIN'
        : '';
    return '$how Pay this one from the web with your passkey$tail.';
  }

  /// The person picks another way.
  void pick(PayWay w) {
    _picked = w;
    error = null;
    if (w != PayWay.pin) pin.clear();
    _choose();
    if (w == PayWay.passkey) why = null;
    _changed();
  }

  /// Pays with the way chosen; null when not paid yet (another step to
  /// show first: the PIN pad, why the passkey). Throws nothing: what went
  /// wrong is in [error].
  Future<Payment?> pay({bool? tellPayee, bool? sendReceipt}) async {
    final shown = why;
    _check?.cancel();
    busy = true;
    error = null;
    errorTitle = 'Not paid';
    _changed();
    try {
      if (way == PayWay.fingerprint) {
        final p = await _fingerprint(tellPayee: tellPayee, sendReceipt: sendReceipt);
        if (p != null) return p;
        // The fingerprint said no: the next way, shown first; the PIN's
        // sheet at once (Pay was tapped).
        if (!_asked) {
          final sent = await _ask();
          if (sent != null) return sent;
        }
        _choose();
        final pad = pinPad;
        if (way == PayWay.pin && pad != null) return await _payByPad(pad, tellPayee: tellPayee, sendReceipt: sendReceipt);
        return null;
      }
      if (!_asked) {
        final wasAgain = again;
        final sent = await _ask();
        if (sent != null) return sent;
        if (again && !wasAgain) return null;
        _choose();
        // A new step to show: why the passkey (the PIN's sheet opens now:
        // Pay was tapped).
        if (!(way == PayWay.passkey || (way == PayWay.pin && pinPad != null)) || why != shown) return null;
      }
      switch (way) {
        case PayWay.pin:
          final pad = pinPad;
          if (pad == null) {
            tried = true;
            return await _send(pin: pin.text.replaceAll(RegExp(r'\D'), ''), tellPayee: tellPayee, sendReceipt: sendReceipt);
          }
          return await _payByPad(pad, tellPayee: tellPayee, sendReceipt: sendReceipt);
        case PayWay.code:
          tried = true;
          return await _send(totp: code.text.replaceAll(RegExp(r'\D'), ''), tellPayee: tellPayee, sendReceipt: sendReceipt);
        case PayWay.passkey:
          if (why != shown) return null;
          final proof = await passkeyProof(auth, 'money.pay', 'payment:${_p.id}');
          tried = true;
          return await _send(passkey: proof, tellPayee: tellPayee, sendReceipt: sendReceipt);
        case PayWay.fingerprint:
        case PayWay.none:
          return null;
      }
    } on _Lost catch (e) {
      return await _settle(e.why);
    } on ApiError catch (e) {
      // Sent after all by the try whose answer was lost.
      if (_maybe && e.body['code'] == 'not_prepared') return await _settle(e);
      _refused(e);
      return null;
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: the payment waits.
      return null;
    } on Object catch (e) {
      error = errorWords(e);
      return null;
    } finally {
      busy = false;
      _changed();
    }
  }

  /// The PIN sheet slides in: the fourth digit sends it; a wrong PIN keeps
  /// the sheet with the tries left; a PIN that cannot pay closes it for
  /// the next way (its words on the screen). The fingerprint or passkey
  /// chosen on the sheet pays at once.
  Future<Payment?> _payByPad(Future<PinOutcome> Function(PinAsk ask) pad, {bool? tellPayee, bool? sendReceipt}) async {
    Payment? paid;
    Object? lost;
    final limit = pinLimit;
    final outcome = await pad(
      PinAsk(
        line: 'Pay ${naira(_p.amountKobo)} to ${bankNameCase(paymentName(_p))}',
        note: limit == null ? null : 'Your PIN pays up to ${naira(limit)} now.',
        fingerprint: _can(PayWay.fingerprint),
        passkey: _passkeyUsable,
        submit: (digits) async {
          try {
            tried = true;
            paid = await _send(pin: digits, tellPayee: tellPayee, sendReceipt: sendReceipt);
            return const PinOk();
          } on _Lost catch (e) {
            lost = e.why;
            return const PinStop();
          } on ApiError catch (e) {
            if (e.body['code'] == 'pin_wrong') return PinWrong(e.message);
            if (_maybe && e.body['code'] == 'not_prepared') {
              lost = e;
            } else {
              _refused(e);
            }
            return const PinStop();
          } on Object catch (e) {
            error = errorWords(e);
            return const PinStop();
          }
        },
      ),
    );
    switch (outcome) {
      case PinOutcome.done:
        return paid;
      case PinOutcome.fingerprint:
        pick(PayWay.fingerprint);
        return _fingerprint(tellPayee: tellPayee, sendReceipt: sendReceipt);
      case PinOutcome.passkey:
        pick(PayWay.passkey);
        final proof = await passkeyProof(auth, 'money.pay', 'payment:${_p.id}');
        tried = true;
        return await _send(passkey: proof, tellPayee: tellPayee, sendReceipt: sendReceipt);
      case PinOutcome.forgot:
        onForgotPin?.call();
        return null;
      case PinOutcome.cancelled:
        final why = lost;
        return why == null ? null : await _settle(why);
    }
  }

  Future<Payment> _send({Map<String, dynamic>? passkey, String? totp, String? pin, bool? tellPayee, bool? sendReceipt}) => _proved(() async => (await auth.api.confirmPayment(
    id: _p.id,
    body: ConfirmPaymentRequest(passkey: passkey, totp: totp, pin: pin, again: again ? true : null, tellPayee: tellPayee, sendReceipt: sendReceipt),
  )).payment);

  /// Sends a proof; an answer that leaves it unknown whether it paid is
  /// [_Lost], never a plain failure.
  Future<Payment> _proved(Future<Payment> Function() send) async {
    try {
      return await send();
    } on ApiError catch (e) {
      if (e.status >= 500) throw _Lost(e);
      rethrow;
    } on Offline catch (e) {
      throw _Lost(e);
    } on FormatException catch (e) {
      // Answered, in words this app could not read.
      throw _Lost(e);
    } on TypeError catch (e) {
      throw _Lost(e);
    }
  }

  /// The payment as it is now; null when it cannot be read.
  Future<Payment?> _read() async {
    try {
      return (await auth.api.getPayment(id: _p.id)).payment;
    } on Object {
      return null;
    }
  }

  bool _went(Payment p) => revote ? p.awaitsYourOk != true : p.status != 'prepared' && p.status != 'cancelled';

  /// After a proof whose answer was lost: the payment read as it stands,
  /// which is what is said. The payment when it went; null when it did not,
  /// or while that is not known (then asked again until it is). Pay again
  /// here is this same payment, which the server never sends twice.
  Future<Payment?> _settle(Object e) async {
    _maybe = true;
    final now = await _read();
    // Not answered in time, it may still be on its way there: "not gone"
    // is believed only once it has stayed so for a while.
    var waits = e is Offline && e.slow || e is ApiError && e.status == 504 ? 4 : 0;
    if (now != null && (_went(now) || waits == 0)) return _known(now, e);
    errorTitle = 'Not known yet';
    error = payNotKnown;
    _check?.cancel();
    if (_gone) return null;
    _check = Timer.periodic(const Duration(seconds: 3), (_) async {
      final p = await _read();
      if (p == null || _gone || busy || !_maybe) return;
      if (!_went(p) && waits-- > 0) return;
      _check?.cancel();
      final went = _known(p, e);
      _changed();
      if (went != null) onWent?.call(went);
    });
    return null;
  }

  Payment? _known(Payment p, Object e) {
    error = null;
    _p = p;
    if (_went(p)) {
      _maybe = false;
      return p;
    }
    if (revote || p.status == 'prepared') {
      errorTitle = 'Not paid';
      error = e is ApiError ? e.words : 'It has not gone. Pay again here: it is never sent twice.';
    }
    return null;
  }

  /// The fingerprint: the server's words for this payment signed after it.
  /// Null when it cannot pay this one (the reason kept for the next way).
  Future<Payment?> _fingerprint({bool? tellPayee, bool? sendReceipt}) async {
    try {
      tried = true;
      return await _proved(() => payByFingerprint(auth, _p, again: again, tellPayee: tellPayee, sendReceipt: sendReceipt));
    } on ApiError catch (e) {
      final code = e.body['code'];
      if (code == 'no_fingerprint' || code == 'fingerprint_limit' || code == 'fingerprint_passkey_only') {
        tried = false;
        _fpRefused = true;
        _fpWords = e.message.replaceAll(RegExp(r':?\s*(use|confirm) (it|this one) with your passkey\.?|:?\s*use your passkey for this one\.?', caseSensitive: false), '.').replaceAll('..', '.');
        if (code == 'no_fingerprint') {
          fpKey = null;
          await turnOffFingerprintHere(auth, server: false);
        }
        return null;
      }
      rethrow;
    } on FingerprintCancelled {
      tried = false;
      throw const PasskeyCancelled();
    } on FingerprintGone catch (e) {
      tried = false;
      fpKey = null;
      _fpRefused = true;
      errorTitle = 'Fingerprint is off';
      throw ApiError(0, {'error': e.message, 'code': 'fingerprint_gone'});
    } on FingerprintUnavailable catch (e) {
      tried = false;
      throw ApiError(0, {'error': e.message, 'code': 'fingerprint_unavailable'});
    }
  }

  void _refused(ApiError e) {
    final code = e.body['code'];
    if (code == 'pay_again') {
      again = true;
      againWords = e.message;
    } else if (code == 'pin_wrong') {
      // The pad stays, emptied, with the tries left.
      if (!_gone) pin.clear();
      error = e.message;
    } else if (code is String && (code.startsWith('pin_') || code == 'no_pin')) {
      // The PIN cannot pay this one: the next way, with its words.
      if (!_gone) pin.clear();
      pinOffered = false;
      _pinWhy = code;
      _pinWords = e.message;
      _picked = null;
      _choose();
      if (code == 'pin_locked') errorTitle = 'Your PIN is locked';
      error = way == PayWay.passkey || way == PayWay.none && _youPinFirst != null ? null : e.message;
      if (way == PayWay.passkey) why = code == 'pin_locked' ? e.message : passkeyWhy;
    } else if (code == 'fingerprint_gone') {
      error = e.message;
      _choose();
    } else if (e.status == 403 && e.body['step_up'] != null) {
      final methods = ((e.body['methods'] as List?) ?? const []).whereType<String>().toList();
      if (methods.contains('totp') && (!methods.contains('passkey') || way == PayWay.code)) way = PayWay.code;
      error = e.message;
    } else {
      error = e.message;
      // Paying an order, an invoice or a share from the wallet: refused
      // as it is confirmed (personal-money.md phase 5), titled plainly;
      // one changed, paid or closed meanwhile is cancelled by the server.
      final title = _p.pays == null ? null : youPaysTitle(code);
      if (title != null) errorTitle = title;
    }
    if (code == 'not_prepared' || code == 'ran_out' || (_p.pays != null && (code == 'changed' || code == 'already_paid' || code == 'closed'))) _reload();
  }

  Future<void> _reload() async {
    try {
      took((await auth.api.getPayment(id: _p.id)).payment);
    } on Object {
      // Shown as it was.
    }
  }

  /// The way's own parts for a sheet: the PIN pad or the code, why this
  /// way, what went wrong, and the links to the other ways.
  List<Widget> parts(BuildContext context, {VoidCallback? onTurnOnFingerprint}) {
    final look = TkLook.of(context);
    final out = <Widget>[];
    if (!_prepared) {
      if (error != null) out.add(_errorCallout(look));
      return out;
    }
    switch (way) {
      case PayWay.fingerprint:
        out.add(
          TkCallout(
            leading: TkSquare('b-lock', color: look.teal),
            title: 'Pays with your fingerprint',
            sub: 'Tap Pay, then touch the sensor or look at the phone.',
            color: look.teal,
          ),
        );
      case PayWay.pin when pinPad != null:
        // Asked on the PIN sheet when Pay is tapped: nothing here.
        break;
      case PayWay.pin:
        out.add(
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Your PIN',
                hint: pinLimit == null
                    ? 'Taskiem never asks for your PIN in a message.'
                    : 'Pays up to ${naira(pinLimit!)} now. Taskiem never asks for your PIN in a message.',
                field: false,
                child: CodeBoxes(key: const ValueKey('pay-pin'), controller: pin, length: pinDigits, obscure: true, hint: 'Your PIN'),
              ),
            ],
          ),
        );
      case PayWay.code:
        out.add(
          TkFormGroup(
            children: [
              TkKitField(
                label: 'A code from your authenticator app',
                hint: 'No passkey on this phone? Add one in Settings.',
                child: TkTextBox(controller: code, digits: 6),
              ),
            ],
          ),
        );
      case PayWay.passkey:
      case PayWay.none:
        break;
    }
    final w = why;
    if (w != null && way == PayWay.pin) {
      out.insert(0, TkCallout(leading: TkSquare('b-pin', color: look.orange), title: w, color: look.orange, subLines: 3));
    } else if (w != null && way == PayWay.passkey) {
      out.add(TkCallout(leading: TkSquare('b-key', color: look.violet), title: 'Needs your passkey', sub: w, subLines: 3, color: look.violet));
    } else if (way == PayWay.none && _youPinFirst != null) {
      final (title, words, link) = _youPinFirst!;
      out.add(TkCallout(leading: TkSquare('b-pin', color: look.orange), title: title, sub: words, subLines: 4, color: look.orange));
      if (link != null && onForgotPin != null) out.add(Center(child: TkLink(label: link, bold: true, onTap: _toPin)));
    } else if (w != null && way == PayWay.none) {
      out.add(TkCallout(leading: TkSquare('b-key', color: look.orange), title: 'Pay this one from the web', sub: w, subLines: 4, color: look.orange));
    }
    if (error != null) out.add(_errorCallout(look));
    if (!busy) {
      final links = <Widget>[
        if (way != PayWay.fingerprint && _can(PayWay.fingerprint)) TkLink(label: 'Use fingerprint instead', bold: true, onTap: () => pick(PayWay.fingerprint)),
        if (way != PayWay.pin && _can(PayWay.pin)) TkLink(label: 'Use PIN instead', bold: true, onTap: () => pick(PayWay.pin)),
        if (way != PayWay.passkey && _passkeyUsable && way != PayWay.none) TkLink(label: 'Use passkey instead', bold: true, onTap: () => pick(PayWay.passkey)),
        if (fpKey == null && fpCan && onTurnOnFingerprint != null && !_listRow && !_changedAccount && _p.amountKobo <= fingerprintOneKobo) TkLink(label: 'Pay by fingerprint from now on', bold: true, onTap: onTurnOnFingerprint),
      ];
      if (links.isNotEmpty) out.add(Center(child: Wrap(alignment: WrapAlignment.center, spacing: 20, runSpacing: 4, children: links)));
    }
    return out;
  }

  Widget _errorCallout(TkLook look) => TkCallout(leading: TkSquare('b-x', color: look.red), title: errorTitle, sub: error, subLines: 4, color: look.red);

  /// The main button's icon for the way.
  String? get actionIcon => switch (way) {
    PayWay.fingerprint => 'fingerprint',
    // The passkey's own key, as its note above: not the fingerprint's.
    PayWay.passkey => 'b-key',
    _ => null,
  };

  /// This phone's key turned on from the sheet: Pay uses it.
  Future<void> fingerprintOn() async {
    fpKey = await payKeyHere(auth);
    _fpRefused = false;
    _fpWords = null;
    _picked = null;
    error = null;
    _choose();
    _changed();
  }
}

/// A payment confirmed from a place with no Pay sheet of its own (a row
/// of a list whose own OK did not reach it): a small sheet with the same
/// chooser. The payment once sent, or null.
Future<Payment?> confirmPaymentInApp(BuildContext context, Auth auth, Payment p) =>
    showTkOpenSheet<Payment>(context, (_) => ConfirmPaymentSheet(auth: auth, payment: p));

/// The small sheet [confirmPaymentInApp] opens: who and how much, then
/// the chooser's parts and Confirm.

class ConfirmPaymentSheet extends StatefulWidget {
  const ConfirmPaymentSheet({super.key, required this.auth, required this.payment});
  final Auth auth;
  final Payment payment;

  @override
  State<ConfirmPaymentSheet> createState() => _ConfirmPaymentSheetState();
}

class _ConfirmPaymentSheetState extends State<ConfirmPaymentSheet> with TkSending {
  late final PayConfirm _c = PayConfirm(widget.auth, widget.payment, revote: widget.payment.status != 'prepared');
  bool _sent = false;

  @override
  void initState() {
    super.initState();
    _c.addListener(() => setState(() {}));
    _c.pin.addListener(() => setState(() {}));
    _c.code.addListener(() => setState(() {}));
    _c.look();
    // The PIN on its own sheet, only when Pay is tapped.
    _c.pinPad = (ask) => askPin(context, ask);
    _c.onForgotPin = () => openPinSettings(context, widget.auth);
    _c.onWent = _done;
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  /// Put away while it is confirmed, what came of it is still told
  /// ([keeping]): the payment to who opened this, a refusal as a toast.
  Future<void> _pay() async {
    final route = ModalRoute.of(context);
    try {
      final out = await keeping<Object>(() async {
        final p = await _c.pay();
        if (p != null) return p;
        final wrong = _c.error;
        if (wrong != null && !(mounted && (route?.isActive ?? true))) throw FormProblem('${_c.errorTitle}: $wrong');
        return false;
      }());
      if (out is Payment) await _done(out);
    } on FormProblem {
      // Said by who opened it.
    }
  }

  Future<void> _done(Payment p) async {
    if (!mounted) return;
    final route = ModalRoute.of(context);
    setState(() => _sent = true);
    await Future<void>.delayed(const Duration(milliseconds: 1200));
    if (mounted && (route?.isCurrent ?? true)) Navigator.of(context).pop(p);
  }

  @override
  Widget build(BuildContext context) {
    final p = widget.payment;
    final amount = naira(p.amountKobo);
    return TkFormSheet(
      title: 'Confirm it again',
      crumb: 'Pay',
      overlay: _sent ? TkSavedTick(words: paymentSentWords(_c.payment)) : null,
      action: _c.busy ? 'Confirming…' : 'Confirm $amount',
      actionIcon: _c.actionIcon,
      onAction: _c.ready ? _pay : null,
      second: 'Not now',
      onSecond: _c.busy ? null : () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(children: [TkLines([('To', paymentName(p)), ('Where', paymentWhere(p)), ('Amount', amount), ('What for', purposeWords(p))])]),
        ..._c.parts(context),
      ],
    );
  }
}

// The person's PIN (GET and PUT /v1/me/pin; docs/spec/transaction-pin.md):
// the one 4-digit PIN that approves on WhatsApp and pays up to ₦100,000
// (₦200,000 a day) in the Pay sheet's pad and WhatsApp's secure form. Set
// here, never in a message, and never shown: its digits are dots.
//
// Setting or changing it is confirmed by a code sent to the person's phone
// (POST /v1/me/pin/code), or by their passkey on this phone, or an
// authenticator code; whichever it is, the PIN pays at once.
//
// - At sign-up, a new account is offered "Set your PIN" once, with Not now
//   ([PinStepScreen]).
// - In Settings, the PIN's page ([PinScreen]): when it was set, whether it
//   is locked, Change PIN and Remove my PIN.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../app/phone.dart' show codeProblem;
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure;
import '../chat/words.dart' show clock, dayWords;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet, tkOnLine;
import '../kit/open_pay.dart' show TkPineCta;
import '../kit/open_settings.dart' show TkMiddleWords;
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'sign_in.dart' show CodeBoxes;
import 'test_code.dart';
import 'you.dart' show ChangeNumberScreen;

/// How many digits a PIN is.
const pinDigits = 4;

/// What the PIN is for, said under the boxes.
const pinUses = 'It approves on WhatsApp, and pays small amounts (up to ₦100,000, ₦200,000 a day) before your passkey is asked for. '
    'It can pay as soon as it is set. Taskiem never asks for it in a message.';

/// No phone to send a code to, and no passkey on this phone.
const pinNoWay = 'Add your phone number first: we send a code to it to check it is you.';

/// One digit repeated, or a run up or down (1234, 9876, 8901), as the
/// server refuses.
bool weakPin(String pin) {
  var same = true, up = true, down = true;
  for (var i = 1; i < pin.length; i++) {
    final d = pin.codeUnitAt(i) - pin.codeUnitAt(i - 1);
    same = same && d == 0;
    up = up && (d == 1 || d == -9);
    down = down && (d == -1 || d == 9);
  }
  return same || up || down;
}

/// What is wrong with the two entries, said before anything is sent.
String? pinProblem(String pin, String again) {
  if (!RegExp('^[0-9]{$pinDigits}\$').hasMatch(pin)) return 'Type the $pinDigits digits of your new PIN.';
  if (weakPin(pin)) return 'Choose a PIN that is not one digit repeated or a run like 1234.';
  if (again.length != pinDigits) return 'Type your new PIN again, to check it.';
  if (pin != again) return 'The two PINs are not the same. Type them again.';
  return null;
}

/// "today at 10:30", "tomorrow at 10:30", "Tue 14 Oct at 10:30".
String pinWhen(DateTime d, DateTime now) {
  final l = d.toLocal(), n = now.toLocal();
  final days = DateTime(l.year, l.month, l.day).difference(DateTime(n.year, n.month, n.day)).inHours ~/ 24;
  final day = switch (days) {
    0 => 'today',
    1 => 'tomorrow',
    -1 => 'yesterday',
    _ => dayWords(d, now),
  };
  return '$day at ${clock(d)}';
}

/// A failure that is not the server's answer, in a few words a person can
/// pass on: what kind of failure it was and its first words, so "could not
/// be read" says why (an answer the app could not read, the phone's
/// fingerprint chip refusing). Never the answer itself.
String whatWentWrong(Object e) {
  final words = e.toString().replaceAll(RegExp(r'\s+'), ' ').trim();
  final short = words.length > 120 ? '${words.substring(0, 120)}…' : words;
  return short.isEmpty ? '${e.runtimeType}' : short;
}

String _say(Object e) => switch (e) {
  ApiError() when e.has('code_wrong') || e.has('locked') || e.status == 429 => codeProblem(e),
  ApiError() => e.message,
  Offline() => 'You’re offline. Try again when you’re back online.',
  _ => 'Something went wrong (${whatWentWrong(e)}). Try again.',
};

/// How setting the PIN is confirmed here: a code to the phone first (what
/// everyone has), else the passkey on this phone ([byPasskey] when the
/// person chose it), else an authenticator code ([byApp] when chosen); null
/// when none can.
String? pinWay(MePin p, {required bool passkey, bool byPasskey = false, bool byApp = false}) {
  final ways = p.ways;
  if (byApp && ways.contains('totp')) return 'totp';
  final canPasskey = ways.contains('passkey') && passkey;
  if (ways.contains('code') && !(byPasskey && canPasskey)) return 'code';
  if (canPasskey) return 'passkey';
  if (ways.contains('totp')) return 'totp';
  return null;
}

/// The new PIN, typed twice as dots in four boxes, then confirmed: with a
/// code sent to the phone (Send me a code, then its six boxes), the
/// passkey on this phone, or an authenticator code. [onSaved] with the
/// PIN as the server has it once saved.
class PinForm extends StatefulWidget {
  const PinForm({super.key, required this.auth, required this.pin, required this.passkey, required this.onSaved, required this.first, this.hint = pinUses, this.onBusy});
  final Auth auth;
  final MePin pin;

  /// This phone can confirm with the person's passkey.
  final bool passkey;
  final ValueChanged<MePin> onSaved;

  /// No PIN is set yet: "Set your PIN", not "Save the new PIN".
  final bool first;
  final String hint;
  final ValueChanged<bool>? onBusy;

  @override
  State<PinForm> createState() => _PinFormState();
}

class _PinFormState extends State<PinForm> {
  final _pin = TextEditingController();
  final _again = TextEditingController();
  final _code = TextEditingController();
  final _totp = TextEditingController();
  String? _problem;
  bool _busy = false;
  bool _byPasskey = false;
  bool _byApp = false;

  /// Where the code went (masked), once sent.
  String? _sentTo;
  String? _sentVia;

  /// Staging's test mode: the code itself (TestCodeCallout).
  String? _testCode;

  @override
  void dispose() {
    _pin.dispose();
    _again.dispose();
    _code.dispose();
    _totp.dispose();
    super.dispose();
  }

  String? get _way => pinWay(widget.pin, passkey: widget.passkey, byPasskey: _byPasskey, byApp: _byApp);

  void _setBusy(bool b) {
    setState(() => _busy = b);
    widget.onBusy?.call(b);
  }

  bool _checked() {
    final problem = pinProblem(_pin.text, _again.text);
    setState(() => _problem = problem);
    if (problem != null && _pin.text != _again.text && _again.text.length == pinDigits) _again.clear();
    return problem == null;
  }

  Future<void> _sendCode() async {
    if (!_checked()) return;
    _setBusy(true);
    try {
      final r = await widget.auth.api.mePinCode(body: const MePinCodeRequest());
      if (!mounted) return;
      _code.clear();
      setState(() => (_sentTo = r.codeTo, _sentVia = r.sentVia, _testCode = r.testCode));
    } on Object catch (e) {
      if (mounted) setState(() => _problem = _say(e));
    }
    if (mounted) _setBusy(false);
  }

  Future<void> _save() async {
    if (!_checked()) return;
    final way = _way;
    _setBusy(true);
    try {
      final PutMePinRequest body;
      switch (way) {
        case 'passkey':
          body = PutMePinRequest(pin: _pin.text, passkey: await passkeyProof(widget.auth, 'account.reauth', 'pin.set'));
        case 'code':
          final code = _code.text.trim();
          if (code.length != 6) {
            setState(() => _problem = 'Type the 6-digit code we sent.');
            _setBusy(false);
            return;
          }
          body = PutMePinRequest(pin: _pin.text, code: code);
        default:
          final code = _totp.text.trim();
          if (code.length != 6) {
            setState(() => _problem = 'Type the 6-digit code from your authenticator app.');
            _setBusy(false);
            return;
          }
          body = PutMePinRequest(pin: _pin.text, totp: code);
      }
      final now = await widget.auth.api.putMePin(body: body);
      if (!mounted) return;
      _setBusy(false);
      widget.onSaved(now);
      return;
    } on PasskeyCancelled {
      // Put away: nothing to say.
    } on Object catch (e) {
      if (mounted) {
        if (e is ApiError && e.has('code_wrong')) _code.clear();
        setState(() {
          _problem = _say(e);
          // The PIN itself refused: back to it, to type another.
          if (e is ApiError && e.status == 400 && !e.has('code_wrong')) _sentTo = null;
        });
      }
    }
    if (mounted) _setBusy(false);
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final t = TkTheme.tokens(context);
    final way = _way;
    final sent = way == 'code' && _sentTo != null;
    final String action;
    if (way == 'code' && !sent) {
      action = 'Send me a code';
    } else if (way == 'passkey') {
      action = 'Confirm with your passkey and save';
    } else {
      action = widget.first ? 'Set your PIN' : 'Save the new PIN';
    }
    final hint = switch (way) {
      'code' => '${widget.hint} We send a code to ${widget.pin.codeTo ?? 'your phone'} to check it is you.',
      _ => widget.hint,
    };
    final ways = widget.pin.ways;
    void by({bool passkey = false, bool app = false}) => setState(() => (_byPasskey = passkey, _byApp = app, _problem = null, _sentTo = null));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (sent) ...[
          if (_testCode case final code?) TestCodeCallout(code: code, onFill: _busy ? null : () => setState(() => _code.text = code)),
          TkFormGroup(
            title: 'The code we sent',
            children: [
              Text('${sentToWords(_sentVia, _sentTo ?? 'your phone')}. It works for 10 minutes, for your PIN only.', style: tkText(size: 15, lineHeight: 1.45, color: t.muted)),
              CodeBoxes(key: const ValueKey('pin-code'), controller: _code, lined: true, hint: 'Code', onChanged: (_) => setState(() => _problem = null), onSubmitted: (_) => _save()),
            ],
          ),
        ] else
          TkFormGroup(
            children: [
              TkKitField(
                label: widget.first ? 'Your PIN' : 'New PIN',
                field: false,
                child: CodeBoxes(key: const ValueKey('pin-new'), controller: _pin, length: pinDigits, lined: true, obscure: true, hint: 'New PIN', onChanged: (_) => setState(() => (_problem = null, _sentTo = null))),
              ),
              TkKitField(
                label: 'The same PIN again',
                field: false,
                child: CodeBoxes(
                  key: const ValueKey('pin-again'),
                  controller: _again,
                  length: pinDigits,
                  lined: true,
                  obscure: true,
                  hint: 'New PIN again',
                  onChanged: (_) => setState(() => (_problem = null, _sentTo = null)),
                  onSubmitted: (_) => way == 'code' && !sent ? _sendCode() : _save(),
                ),
              ),
              Text(hint, style: tkText(size: 15, lineHeight: 1.45, color: t.muted)),
              if (way == 'totp') TkKitField(label: 'A code from your authenticator app', child: TkTextBox(key: const ValueKey('pin-totp'), controller: _totp, digits: 6)),
            ],
          ),
        if (_problem != null) ...[
          const SizedBox(height: 14),
          Semantics(
            liveRegion: true,
            child: TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Not saved', sub: _problem, subLines: 4, color: look.red),
          ),
        ],
        const SizedBox(height: 22),
        tkOnLine(TkCta(label: _busy ? (way == 'code' && !sent ? 'Sending…' : 'Saving…') : action, onTap: _busy ? null : (way == 'code' && !sent ? _sendCode : _save))),
        if (way == 'code' && !sent)
          Padding(
            padding: const EdgeInsets.only(top: 14, bottom: 4),
            child: Text('Your PIN is saved once you type the code.', textAlign: TextAlign.center, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
          )
        else
          const SizedBox(height: 6),
        if (sent) ...[
          TkMiddleWords('Send the code again', onTap: _busy ? null : _sendCode),
          TkMiddleWords('Choose another PIN', onTap: _busy ? null : () => setState(() => (_sentTo = null, _problem = null))),
        ],
        if (way != 'code' && ways.contains('code')) TkMiddleWords('Use a code to my phone instead', onTap: _busy ? null : by),
        if (way != 'passkey' && widget.passkey && ways.contains('passkey')) TkMiddleWords('Use my passkey instead', onTap: _busy ? null : () => by(passkey: true)),
        if (way != 'totp' && ways.contains('totp')) TkMiddleWords('Use my code app', onTap: _busy ? null : () => by(app: true)),
      ],
    );
  }
}

/// No way to confirm a PIN yet: a phone to add, right here; [onBack]
/// once its page is closed, to look again.
class _NoWay extends StatelessWidget {
  const _NoWay({required this.auth, required this.onBack});
  final Auth auth;
  final VoidCallback onBack;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          liveRegion: true,
          child: TkCallout(leading: TkSquare('b-phone', color: look.orange), title: 'Add your phone first', sub: pinNoWay, subLines: 4, color: look.orange),
        ),
        const SizedBox(height: 14),
        tkOnLine(
          TkCta(
            label: 'Add my phone',
            onTap: () async {
              await tkPush<void>(context, ChangeNumberScreen(auth: auth));
              onBack();
            },
          ),
        ),
      ],
    );
  }
}

/// The note that the old 6-digit PIN went.
class _Renew extends StatelessWidget {
  const _Renew();

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TkCallout(
      leading: TkSquare('b-key', color: look.orange),
      title: 'PINs are now 4 digits',
      sub: 'Your old PIN was removed. Set a new one to approve and pay with it.',
      subLines: 3,
      color: look.orange,
    );
  }
}

/// This phone can confirm with the person's passkey: not offered in the
/// app, where a passkey does not work yet; the code to the phone does.
Future<bool> _phonePasskey(Auth auth) async => false;

/// At sign-up, once the phone is proven: the PIN offered when there is
/// none (GET /v1/me/pin `set: false`), with Not now. Anything else (one
/// already set, the server not answering) goes straight on with [onDone].
class PinStepScreen extends StatefulWidget {
  const PinStepScreen({super.key, required this.auth, required this.onDone, this.now = DateTime.now});
  final Auth auth;
  final VoidCallback onDone;
  final DateTime Function() now;

  @override
  State<PinStepScreen> createState() => _PinStepScreenState();
}

class _PinStepScreenState extends State<PinStepScreen> {
  MePin? _pin;
  bool _passkey = false;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _check() async {
    try {
      final has = await _phonePasskey(widget.auth);
      final p = await widget.auth.api.getMePin();
      if (!mounted) return;
      if (p.set) return widget.onDone();
      setState(() => (_pin = p, _passkey = has));
    } on Object {
      if (mounted) widget.onDone();
    }
  }

  void _saved(MePin p) {
    showTkToast(context, 'Your PIN is set. It can pay now.');
    widget.onDone();
  }

  @override
  Widget build(BuildContext context) {
    // Nothing shown while the server is asked: for someone with a PIN, the
    // app opens as it always does.
    final p = _pin;
    if (p == null) return ColoredBox(color: TkLook.of(context).ground, child: const SizedBox.expand());
    final way = pinWay(p, passkey: _passkey);
    return TkOpen(
      child: TkPageScreen(
        title: 'Set your PIN',
        titleSize: 24,
        back: false,
        description: '4 digits of your own, for approving on WhatsApp and paying small amounts. You can set it later in Settings.',
        children: [
          if (way == null) _NoWay(auth: widget.auth, onBack: _check) else PinForm(auth: widget.auth, pin: p, passkey: _passkey, first: true, onSaved: _saved, onBusy: (b) => setState(() => _busy = b)),
          TkMiddleWords('Not now', onTap: _busy ? null : widget.onDone),
        ],
      ),
    );
  }
}

/// Settings › PIN: when it was set, whether it is locked; Set your PIN,
/// or Change PIN.
class PinScreen extends StatefulWidget {
  const PinScreen({super.key, required this.auth, this.now = DateTime.now, this.backLabel = 'Back to Settings'});
  final Auth auth;
  final DateTime Function() now;
  final String backLabel;

  @override
  State<PinScreen> createState() => _PinScreenState();
}

class _PinScreenState extends State<PinScreen> {
  MePin? _pin;
  String? _loadError;
  bool _changing = false;
  bool _busy = false;
  String? _error;

  /// This phone can confirm with the person's passkey.
  bool _passkey = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _loadError = null);
    final has = await _phonePasskey(widget.auth);
    try {
      final p = await widget.auth.api.getMePin();
      if (mounted) setState(() => (_pin = p, _passkey = has));
    } on Object catch (e) {
      if (mounted) setState(() => _loadError = _say(e));
    }
  }

  void _saved(MePin now) {
    final was = _pin?.set ?? false;
    showTkToast(context, '${was ? 'Your new PIN is saved.' : 'Your PIN is set.'} It can pay now.');
    setState(() => (_pin = now, _changing = false));
  }

  /// Removing it takes no proof: it only takes a way to approve and pay.
  Future<void> _remove() async {
    final yes = await askSure(context, title: 'Remove your PIN?', body: 'It will no longer approve on WhatsApp or pay. Setting one again takes a code to your phone.', ok: 'Remove PIN', danger: true, icon: 'b-lock', cancel: 'Keep it');
    if (!yes || !mounted) return;
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.api.deleteMePin();
      if (mounted) showTkToast(context, 'PIN removed');
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _error = _say(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final p = _pin;
    final now = widget.now();
    final set = p?.set == true;
    final locked = p?.lockedUntil != null && p!.lockedUntil!.isAfter(now) ? p.lockedUntil : null;
    final way = p == null ? null : pinWay(p, passkey: _passkey);
    return TkPageScreen(
      title: p != null && !set ? 'Set your PIN' : 'PIN',
      backLabel: widget.backLabel,
      description: pinUses,
      hero: !set
          ? null
          : _PinTop(
              set: p!.setAt == null ? '' : 'Set ${pinWhen(p.setAt!, now)}',
              locked: locked == null ? null : 'Locked until ${pinWhen(locked, now)}',
              onChange: _changing ? null : () => setState(() => (_changing = true, _error = null)),
            ),
      children: [
        if (p == null) ...[
          if (_loadError != null)
            TkCallout(
              leading: TkSquare('b-alert', color: look.red),
              title: 'Your PIN could not be read',
              sub: _loadError,
              color: look.red,
              under: true,
              button: 'Try again',
              onPressed: _load,
            )
          else
            const TkLoading(label: 'Loading your PIN…'),
        ] else if (!set) ...[
          if (p.renew == true) const _Renew(),
          if (way == null) _NoWay(auth: widget.auth, onBack: _load) else PinForm(auth: widget.auth, pin: p, passkey: _passkey, first: true, onSaved: _saved),
        ] else ...[
          if (_error != null)
            Semantics(
              liveRegion: true,
              child: TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Not done', sub: _error, subLines: 4, color: look.red),
            ),
          if (!_changing)
            TkSection(
              inset: 56,
              children: [
                // On the green the words are of the lock: what it pays is here.
                if (locked != null) const TkListRow(title: 'Pays', sub: _pays, icon: 'b-money'),
                TkListRow(title: 'Remove my PIN', icon: 'b-trash', danger: true, onTap: _busy ? null : _remove),
              ],
            )
          else ...[
            if (way == null)
              _NoWay(auth: widget.auth, onBack: _load)
            else
              PinForm(auth: widget.auth, pin: p, passkey: _passkey, first: false, onSaved: _saved, onBusy: (b) => setState(() => _busy = b)),
            TkMiddleWords('Cancel', quiet: true, onTap: _busy ? null : () => setState(() => (_changing = false, _error = null))),
          ],
          const TkQuiet('Your PIN is never shown, and Taskiem never asks for it in a message.'),
        ],
      ],
    );
  }
}

const _pays = 'Up to ₦100,000 a payment';

/// On the green: the PIN as four dots, when it was set, what it pays, or
/// until when it is locked; and Change PIN.
class _PinTop extends StatelessWidget {
  const _PinTop({required this.set, this.locked, this.onChange});
  final String set;
  final String? locked;

  /// None while it is being changed, under the green.
  final VoidCallback? onChange;

  @override
  Widget build(BuildContext context) {
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            spacing: 10,
            children: [
              Text(locked ?? 'Your PIN', style: locked == null ? small : small.merge(tkStandOut(TkPine.late))),
              if (set.isNotEmpty) Text(set, style: small),
            ],
          ),
          Padding(
            padding: const EdgeInsets.only(top: 18, bottom: 20),
            child: Semantics(
              label: locked == null ? 'Your PIN is set, and never shown' : 'Your PIN is locked',
              child: Row(
                children: [
                  for (var i = 0; i < pinDigits; i++)
                    Padding(
                      padding: const EdgeInsets.only(right: 16),
                      child: Container(width: 15, height: 15, decoration: BoxDecoration(color: locked == null ? TkPine.white : TkPine.soft.withValues(alpha: 0.45), shape: BoxShape.circle)),
                    ),
                ],
              ),
            ),
          ),
          Text(locked == null ? 'Pays up to ₦100,000 a payment, and approves on WhatsApp' : 'Too many wrong tries. Wait until then, or change it with a code to your phone.', style: small),
          if (onChange != null) TkPineCta(label: 'Change PIN', onTap: onChange),
        ],
      ),
    );
  }
}

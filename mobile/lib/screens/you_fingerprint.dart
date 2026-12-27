// Paying by fingerprint (docs/spec/fingerprint-key.md; lib/app/pay_key.dart):
// a key on this phone, behind its own fingerprint or face check, that pays
// up to ₦500,000 a payment and ₦1,000,000 a day, separate from the passkey
// and the PIN.
//
// - Settings › Fingerprint ([FingerprintScreen]): this phone on or off, what
//   it pays, and every phone the person turned it on for, each with Remove.
// - Turning it on ([FingerprintOnSheet], also offered on the Pay sheet)
//   makes the key, then proves it is the person as setting the PIN does:
//   the PIN, a passkey, a code to their phone, or an authenticator code.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../app/pay_key.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure;
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show TkSwitch;
import '../kit/icon.dart' show TkIcon;
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show showTkOpenSheet, tkOnLine;
import '../kit/open_pay.dart' show TkPineCta, TkPineFigure, TkPineSays, TkSheetFigure;
import '../kit/open_settings.dart' show TkMiddleWords;
import '../kit/sheet.dart' show TkCta, TkKitField, TkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'sign_in.dart' show CodeBoxes;
import 'test_code.dart';
import 'you_pin.dart' show PinScreen, pinDigits, whatWentWrong;

/// The PIN's length, as the PIN screen's (you_pin.dart).
const payPinLength = pinDigits;

/// What it is for, behind the page's (i).
const fingerprintUses = 'Pay with this phone’s fingerprint or face, without your passkey or PIN: up to ₦500,000 a payment and ₦1,000,000 a day. '
    'A list of payments, an account changed since it was last paid, and anything waiting for the owner’s OK still take your passkey. '
    'The key stays in this phone’s secure chip and never leaves it.';

String _say(Object e) => switch (e) {
  ApiError() => e.message,
  Offline() => 'You’re offline. Try again when you’re back online.',
  FingerprintUnavailable() => e.message,
  FingerprintGone() => e.message,
  _ => 'Something went wrong (${whatWentWrong(e)}). Try again.',
};

/// Opens [FingerprintOnSheet]; true once it is on.
Future<bool> turnOnFingerprintSheet(BuildContext context, Auth auth, {String crumb = 'Settings'}) async =>
    await showTkOpenSheet<bool>(context, (_) => FingerprintOnSheet(auth: auth, crumb: crumb)) == true;

/// Turning paying by fingerprint on for this phone: the limits, then one
/// way of proving it is the person.
class FingerprintOnSheet extends StatefulWidget {
  const FingerprintOnSheet({super.key, required this.auth, this.crumb = 'Settings'});
  final Auth auth;
  final String crumb;

  @override
  State<FingerprintOnSheet> createState() => _FingerprintOnSheetState();
}

class _FingerprintOnSheetState extends State<FingerprintOnSheet> {
  MeFingerprint? _me;
  List<String> _ways = const [];
  String? _way;
  final _pin = TextEditingController();
  final _code = TextEditingController();
  final _totp = TextEditingController();
  bool _sent = false;

  /// How the code went, and in staging's test mode the code itself.
  String? _sentVia, _testCode;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    for (final c in [_pin, _code, _totp]) {
      c.addListener(() => setState(() {}));
    }
    _load();
  }

  @override
  void dispose() {
    _pin.dispose();
    _code.dispose();
    _totp.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final me = await widget.auth.api.getMeFingerprint();
      // The PIN first: it is what people type on a phone; then a code to
      // the phone, then an authenticator. Never a passkey: it does not work
      // in the app yet, and turning the fingerprint on must not need one.
      final ways = [
        if (me.proofs.contains('pin')) 'pin',
        if (me.proofs.contains('code')) 'code',
        if (me.proofs.contains('totp')) 'totp',
      ];
      if (mounted) setState(() => (_me = me, _ways = ways, _way = ways.isEmpty ? null : ways.first));
    } on Object catch (e) {
      if (mounted) setState(() => _error = _say(e));
    }
  }

  Future<void> _sendCode() async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.api.fingerprintCode(body: const FingerprintCodeRequest());
      if (mounted) setState(() => (_sent = true, _sentVia = r.sentVia, _testCode = r.testCode));
    } on Object catch (e) {
      if (mounted) setState(() => _error = _say(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  bool get _ready => switch (_way) {
    'pin' => _pin.text.length == payPinLength,
    'code' => _sent && _code.text.length == 6,
    'totp' => _totp.text.trim().length == 6,
    'passkey' => true,
    _ => false,
  };

  Future<void> _on() async {
    setState(() => (_busy = true, _error = null));
    try {
      final proof = switch (_way) {
        'pin' => FingerprintProof(pin: _pin.text),
        'code' => FingerprintProof(code: _code.text),
        'totp' => FingerprintProof(totp: _totp.text.trim()),
        _ => FingerprintProof(passkey: await passkeyProof(widget.auth, 'account.reauth', 'fingerprint.add')),
      };
      await turnOnFingerprint(widget.auth, proof);
      if (!mounted) return;
      Navigator.of(context).pop(true);
      return;
    } on PasskeyCancelled {
      // Put away: nothing to say.
    } on FingerprintCancelled {
      // Put away: nothing to say.
    } on Object catch (e) {
      if (mounted) {
        setState(() {
          _error = _say(e);
          _pin.clear();
          if (e is ApiError && e.body['code_wrong'] == true) _code.clear();
        });
      }
    }
    if (mounted) setState(() => _busy = false);
  }

  static String _other(String way) => switch (way) {
    'pin' => 'Use my PIN instead',
    'passkey' => 'Use my passkey instead',
    'code' => 'Send a code to my phone instead',
    _ => 'Use my code app',
  };

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final me = _me;
    final soft = tkText(size: 15, lineHeight: 1.45, color: TkTheme.tokens(context).muted);
    final others = [for (final w in _ways) if (w != _way && !_busy) TkMiddleWords(_other(w), onTap: () => setState(() => (_way = w, _error = null)))];
    final on = TkCta(label: _busy ? 'Turning on…' : 'Turn it on', onTap: !_busy && _ready ? _on : null);
    return TkSheet(
      title: 'Pay by fingerprint',
      crumb: widget.crumb,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 4, 16, 16 + MediaQuery.paddingOf(context).bottom),
        children: [
          TkSheetFigure(
            'Up to ${naira(me?.oneKobo ?? 50000000)}',
            after: 'a payment',
            line: '${naira(me?.dayKobo ?? 100000000)} a day, on this phone only, after its fingerprint or face check. Bigger payments and lists still take your passkey.',
          ),
          const SizedBox(height: 22),
          if (_error != null) ...[
            Semantics(
              liveRegion: true,
              child: TkCallout(leading: TkSquare('b-alert', color: look.red), title: me == null ? 'This could not be read' : 'Not turned on', sub: _error, subLines: 4, color: look.red),
            ),
            const SizedBox(height: 18),
          ],
          if (me == null && _error == null) const TkLoading(rows: 1, label: 'Loading…'),
          if (me != null && _way == null) ...[
            TkCallout(
              leading: TkSquare('b-key', color: look.orange),
              title: 'Set your PIN first',
              sub: 'Turning it on is confirmed with your 4-digit PIN or a code to your phone.',
              subLines: 4,
              color: look.orange,
            ),
            const SizedBox(height: 20),
            tkOnLine(
              TkCta(
                label: 'Set my PIN',
                waits: false,
                onTap: () async {
                  await tkPush<void>(context, PinScreen(auth: widget.auth));
                  await _load();
                },
              ),
            ),
          ],
          if (_way == 'pin')
            TkFormGroup(
              children: [
                TkKitField(
                  label: 'Confirm it is you with your PIN',
                  field: false,
                  child: CodeBoxes(key: const ValueKey('fingerprint-pin'), controller: _pin, length: payPinLength, lined: true, obscure: true, hint: 'Your PIN'),
                ),
                on,
              ],
            ),
          if (_way == 'code' && _sent && _testCode != null) TestCodeCallout(code: _testCode!, onFill: _busy ? null : () => setState(() => _code.text = _testCode!)),
          if (_way == 'code')
            TkFormGroup(
              children: _sent
                  ? [
                      TkKitField(
                        label: 'The code sent to your phone',
                        hint: testModeVia(_sentVia) ? '${sentToWords(_sentVia, 'your phone')}. It works for 10 minutes.' : 'It works for 10 minutes.',
                        field: false,
                        child: CodeBoxes(key: const ValueKey('fingerprint-code'), controller: _code, lined: true),
                      ),
                      on,
                    ]
                  : [
                      Text('Confirm it is you with a code to your phone, by WhatsApp or by SMS. It works for 10 minutes.', style: soft),
                      TkCta(label: _busy ? 'Sending…' : 'Send the code', onTap: _busy ? null : _sendCode),
                    ],
            ),
          if (_way == 'totp')
            TkFormGroup(
              children: [
                TkKitField(label: 'Confirm it is you with a code from your authenticator app', child: TkTextBox(key: const ValueKey('fingerprint-totp'), controller: _totp, digits: 6)),
                on,
              ],
            ),
          const SizedBox(height: 6),
          if (_way == 'code' && _sent) TkMiddleWords('Send the code again', onTap: _busy ? null : _sendCode),
          ...others,
          // With a way to turn it on, the sheet's × is the way out.
          if (_way == null) TkMiddleWords('Not now', onTap: _busy ? null : () => Navigator.of(context).pop(false)),
        ],
      ),
    );
  }
}

/// Settings › Fingerprint: this phone on or off, what it pays, and the
/// phones it is on for.
class FingerprintScreen extends StatefulWidget {
  const FingerprintScreen({super.key, required this.auth, this.backLabel = 'Back to Settings', this.now = DateTime.now});
  final Auth auth;
  final String backLabel;
  final DateTime Function() now;

  @override
  State<FingerprintScreen> createState() => _FingerprintScreenState();
}

class _FingerprintScreenState extends State<FingerprintScreen> {
  MeFingerprint? _me;
  String? _here;
  bool _can = false;
  String? _loadError;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _loadError = null);
    try {
      final can = await payKeys.available();
      var here = await payKeyHere(widget.auth);
      final me = await widget.auth.api.getMeFingerprint();
      if (here != null && !me.devices.any((d) => d.id == here)) {
        // Removed from another phone or the web: off here too.
        await turnOffFingerprintHere(widget.auth, server: false);
        here = null;
      }
      if (mounted) setState(() => (_me = me, _here = here, _can = can));
    } on Object catch (e) {
      if (mounted) setState(() => _loadError = _say(e));
    }
  }

  Future<void> _toggle(bool on) async {
    if (on) {
      if (await turnOnFingerprintSheet(context, widget.auth) && mounted) showTkToast(context, 'Paying by fingerprint is on for this phone');
      await _load();
      return;
    }
    final yes = await askSure(context, title: 'Turn off paying by fingerprint?', body: 'This phone will pay with your passkey or PIN instead.', ok: 'Turn off', danger: true, icon: 'fingerprint', cancel: 'Keep it on');
    if (!yes || !mounted) return;
    await _run(() => turnOffFingerprintHere(widget.auth), 'Paying by fingerprint is off for this phone');
  }

  Future<void> _remove(FingerprintDevice d) async {
    if (d.id == _here) return _toggle(false);
    final yes = await askSure(context, title: 'Remove ${d.name}?', body: 'It will no longer pay by fingerprint.', ok: 'Remove phone', danger: true, icon: 'b-device', cancel: 'Keep it');
    if (!yes || !mounted) return;
    await _run(() => widget.auth.api.removeMeFingerprint(id: d.id), '${d.name} removed');
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => _busy = true);
    try {
      await f();
      if (mounted) showTkToast(context, done);
    } on Object catch (e) {
      if (mounted) showTkToast(context, _say(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
    await _load();
  }

  String _when(DateTime d) {
    final now = widget.now();
    final days = DateTime(now.year, now.month, now.day).difference(DateTime(d.toLocal().year, d.toLocal().month, d.toLocal().day)).inDays;
    return switch (days) {
      0 => 'today',
      1 => 'yesterday',
      < 7 => '$days days ago',
      _ => '${d.toLocal().day}/${d.toLocal().month}/${d.toLocal().year}',
    };
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final me = _me;
    final here = _here;
    final phones = me == null ? const <FingerprintDevice>[] : ([...me.devices]..sort((a, b) => (b.id == here ? 1 : 0) - (a.id == here ? 1 : 0)));
    return TkPageScreen(
      title: 'Fingerprint',
      backLabel: widget.backLabel,
      description: fingerprintUses,
      onRefresh: _load,
      hero: me == null
          ? null
          : here != null
          ? TkPineFigure(
              label: 'Left to pay today',
              end: 'of ${naira(me.dayKobo)}',
              figure: naira(me.leftTodayKobo),
              bottom: 16,
              children: [
                const SizedBox(height: 18),
                TkProgress(me.dayKobo == 0 ? 0 : (me.leftTodayKobo / me.dayKobo).clamp(0.0, 1.0), color: tkLookOpenPine.limeInk, semanticsLabel: 'Left to pay today'),
                Container(
                  margin: const EdgeInsets.only(top: 22),
                  padding: const EdgeInsets.only(top: 14, bottom: 8),
                  decoration: BoxDecoration(border: Border(top: BorderSide(color: TkPine.white.withValues(alpha: 0.18)))),
                  child: Row(
                    children: [
                      ExcludeSemantics(child: TkIcon('fingerprint', size: 24, color: tkLookOpenPine.limeInk)),
                      const SizedBox(width: 14),
                      Expanded(
                        child: ExcludeSemantics(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text('Pay with my fingerprint', style: tkText(size: 16.5, weight: 550, lineHeight: 1.3, color: TkPine.white)),
                              Text('On this phone', style: tkText(size: 14, lineHeight: 1.4, color: TkPine.soft)),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      TkSwitch(label: 'Pay with my fingerprint', on: true, onPine: true, onChanged: _busy ? null : _toggle),
                    ],
                  ),
                ),
              ],
            )
          : Padding(
              padding: const EdgeInsets.only(top: 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(padding: const EdgeInsets.only(left: 18), child: Align(alignment: Alignment.centerLeft, child: ExcludeSemantics(child: TkIcon('fingerprint', size: 42, stroke: 1.5, color: tkLookOpenPine.limeInk)))),
                  TkPineSays(
                    title: 'Pay by fingerprint or face',
                    sub: 'Up to ${naira(me.oneKobo)} a payment and ${naira(me.dayKobo)} a day, on this phone only. Bigger payments and lists still take your passkey.',
                    children: [TkPineCta(label: 'Turn it on', under: _can ? '' : 'Set up a fingerprint or face on this phone first', onTap: _busy || !_can ? null : () => _toggle(true))],
                  ),
                ],
              ),
            ),
      children: [
        if (me == null)
          if (_loadError != null)
            TkCallout(
              leading: TkSquare('b-alert', color: look.red),
              title: 'This could not be read',
              sub: _loadError,
              color: look.red,
              under: true,
              button: 'Try again',
              onPressed: _load,
            )
          else
            const TkLoading(label: 'Loading…')
        else ...[
          // Off, the limits are in the words on the green.
          if (here != null)
            TkSection(
              title: 'What it pays',
              inset: 56,
              children: [
                TkListRow(title: 'A payment', sub: 'Up to', icon: 'b-send', amountKobo: me.oneKobo),
                TkListRow(title: 'A day', sub: 'Up to', icon: 'b-calendar', amountKobo: me.dayKobo),
              ],
            )
          // On for another phone: what is left today is the person's, not a phone's.
          else if (phones.isNotEmpty)
            TkSection(
              title: 'What it pays',
              inset: 56,
              children: [TkListRow(title: 'Left to pay today', sub: 'From your other phones', icon: 'b-calendar', amountKobo: me.leftTodayKobo)],
            ),
          TkSection(
            title: 'Your phones',
            inset: 56,
            empty: 'None yet. Turn it on above, on each phone you pay from.',
            children: [
              for (final d in phones)
                TkListRow(
                  title: d.name,
                  sub: [
                    d.id == here ? 'This phone' : (d.platform == 'ios' ? 'iPhone' : 'Android'),
                    'turned on ${_when(d.createdAt)}',
                    if (d.lastUsedAt != null) 'paid ${_when(d.lastUsedAt!)}',
                  ].join(' · '),
                  // Three facts beside Remove, never cut.
                  subLines: 3,
                  icon: 'b-device',
                  // In words: Remove asks before it removes.
                  trailing: TkInWords(danger: true, size: 15, label: 'Remove', semantics: 'Remove ${d.name}', onTap: _busy ? null : () => _remove(d)),
                ),
            ],
          ),
          // What still takes the passkey is in About this page (fingerprintUses).
        ],
      ],
    );
  }
}
